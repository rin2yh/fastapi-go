//go:build !arm64 && !amd64

package p55

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p54"
	"unsafe"
)

func Fn1119(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eM, b, bw, eN, aC, bx, aU, by, aV, bz, eO, eP, aW, bA, aX, bB int32
	var aD, eQ, eR, eS, eT, eU, bC, aY, aZ, bD, eV, bE, bF, a0, F, G int32
	var eW, eX, eY, eZ, bG, bH, f, bI, e0, a1, e1, Y, bJ, bK, e2, e3 int32
	var e4, bL, u, e5, e6, a2, a3, bM, bN, bO, bP, H, bQ, Z, bR, bS int32
	var I, bT, bU, bV, bW, e7, bX, e8, a4, e9, aa, bY, bZ, fa, fb, fc int32
	var b0, v, fd, fe, a5, a6, b1, b2, b3, b4, ab, J, b5, b6, b7, h int32
	var b8, b9, ca, cb, cc, ff, fg, cd, ce, cf, cg, ch, aE, fh, ci, fi int32
	var a7, aF, aG, aH, cj, aI, d, ac, aJ, e, g, fj, fk, ck, fl, a8 int32
	var cl, a9, cm, cn, ba, bb, co, cp, fm, fn, fo, ad, cq, cr, c, z int32
	var cs, ct, cu, fp, bc, fq, ae, cv, cw, fr, fs, ft, cx, i, cy, fu int32
	var bd, fv, af, cz, cA, fw, fx, fy, cB, ag, cC, fz, be, fA, ah, cD int32
	var cE, fB, fC, fD, cF, aK, cG, A, cH, fE, fF, bf, bg, cI, cJ, cK int32
	var cL, ai, cM, K, cN, cO, j, cP, cQ, cR, cS, cT, cU, bh, fG, fH int32
	var fI, fJ, cV, cW, cX, cY, aj, cZ, c0, fK, fL, aL, c1, c2, c3, c4 int32
	var c5, fM, bi, fN, ak, c6, c7, fO, fP, fQ, c8, k, c9, fR, bj, fS int32
	var al, da, db, fT, fU, fV, dc, L, fW, fX, bk, bl, dd, de, df, dg int32
	var am, dh, N, di, dj, l, dk, dl, dm, dn, do, dp, dq, fY, fZ, f0 int32
	var f1, dr, ds, f2, bm, f3, an, dt, du, f4, f5, f6, dv, w, f7, f8 int32
	var bn, bo, dw, dx, dy, dz, O, dA, dB, B, f9, C, dC, aM, dD, dE int32
	var dF, dG, dH, dI, dJ, dK, dL, bp, dM, dN, dO, dP, dQ, dR, ga, bq int32
	var gb, ao, dS, dT, gc, gd, ge, dU, x, gf, gg, br, bs, dV, dW, dX int32
	var dY, dZ, D, d0, P, gh, E, d1, aN, d2, d3, d4, d5, d6, d7, d8 int32
	var d9, ea, bt, eb, ec, ed, ap, ee, Q, aq, ar, as, ef, eg, bu, aO int32
	var R, S, T, U, at, au, av, aw, ax, bv, n, o, p, q, r, y int32
	var s, t, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, ay, az int32
	var et, eu, ev, ew, ex, ey, V, W, X, ez, eA, eB, eC, aP, eD, eE int32
	var aQ, eF, eG, aA, aR, gi, gj, gk, aS, eH, eI, aT, eJ, eK, eL, aB int32
	var gl int64
	_, _ = eS, gk
	eM = m.G0
	b = eM - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bw = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eN
	gl = *(*int64)(unsafe.Add(a, uint32(bw)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gl
	if l3 == 0 {
		goto F
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aC < 0 {
		goto g
	}
	if aC == 0 {
		goto F
	}
	bx = l1 + l2<<2
	switch l2 {
	case 0:
		goto aE
	case 1:
		goto G
	case 2:
		goto aF
	default:
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aD + 42395
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD + 24961
	eQ = m.G10
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = m.Env.PyErr_Format(m, eR, aD+94797, b)
	a = m.M
h:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aT == 0 {
		goto m
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eJ {
		goto m
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eK
	if eK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
m:
	eL = m.G1
	Fn969(m, eL+42376, 509, eL+4316)
	a = m.M
	aB = 0
i:
	m.G0 = b + 80
	return aB
g:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aS == 0 {
		goto h
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eH {
		goto h
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eI
	if eI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aR + 42395
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aR + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aR + 24961
	gi = m.G10
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = m.Env.PyErr_Format(m, gj, aR+94797, b+32)
	a = m.M
	goto g
aH:
	aA = F + 2
	goto d
aI:
	aA = F + 3
	goto d
j:
	bH = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	e0 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[2])))
	a1 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[3])))
	e1 = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, e0, a1, e1)
	a = m.M
	if Y == 0 {
		goto aJ
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bJ {
		u = Y
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bJ + 1
	u = Y
H:
	e5 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	e6 = m.G21
	if e5 == e6 {
		goto aK
	}
	H = 0
	bQ = b + 68
	Z = u
	bR = -2147483647
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	bS = 0
	I = Fn965(m, Z, bQ, bR, bS)
	a = m.M
	if H == bS {
		goto n
	}
	bT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bT {
		goto n
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bU
	if bU != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
n:
	bV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bV {
		goto I
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bW
	if bW != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
I:
	if I == 0 {
		goto o
	}
	e7 = m.G5
	if I != e7 {
		goto aM
	}
	ap = 0
p:
	ee = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ee {
		V = ap
		W = f
		X = I
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ee + 1
	V = ap
	W = f
	X = I
J:
	if X == 0 {
		goto q
	}
	ez = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ez {
		goto q
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eA
	if eA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
q:
	if V == 0 {
		goto r
	}
	eB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eB {
		goto r
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eC
	if eC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
r:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aP == 0 {
		goto s
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eD {
		goto s
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eE
	if eE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
s:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aQ == 0 {
		aB = W
		goto i
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eF {
		aB = W
		goto i
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eG
	if eG != 0 {
		aB = W
		goto i
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	aB = W
	goto i
K:
	bC = (2 - l2) & 3
	if bC == 0 {
		a0 = l2
		goto aN
	}
	aY = l2
	aZ = b + 56 + l2<<2
	bD = bC
aO:
	eV = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if eV == 0 {
		aA = aY
		goto d
	}
	bE = aY + 1
	bF = bD + -1
	if bF != 0 {
		aY = bE
		aZ = aZ + 4
		bD = bF
		goto aO
	}
	a0 = bE
aN:
	if uint32(l2+1) < 3 {
		goto j
	}
	F = a0
	G = b + 56 + a0<<2
aP:
	eW = *(*int32)(unsafe.Add(a, uint32(G)))
	if eW == 0 {
		aA = F
		goto d
	}
	eX = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if eX != 0 {
		goto aQ
	}
	aA = F + 1
	goto d
aE:
	eT = m.G1
	eU = Fn1066(m, l3, bx, b+64, b+56, l2, aC, eT+42395)
	a = m.M
	if eU < 0 {
		goto g
	}
	goto K
F:
	if l2 != 2 {
		goto aG
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bA {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bA + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bB {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bB + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aX
	goto j
G:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bz {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bz + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aV
	eO = m.G1
	eP = Fn1066(m, l3, bx, b+64, b+56, l2, aC, eO+42395)
	a = m.M
	if eP < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto K
aF:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	by = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < by {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = by + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aU
	goto G
aQ:
	eY = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if eY == 0 {
		goto aH
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(G+12)))
	if eZ == 0 {
		goto aI
	}
	bG = F + 4
	if bG != 2 {
		F = bG
		G = G + 16
		goto aP
	}
	goto j
L:
	ey = m.G1
	Fn969(m, ey+42376, ex, ey+4316)
	a = m.M
	V = ev
	W = 0
	X = ew
	goto J
M:
	ev = 0
	ew = et
	ex = eu
	goto L
o:
	et = 0
	eu = 512
	goto M
aJ:
	bK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bK == 0 {
		goto aV
	}
	e2 = m.G15
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = m.Env.PyErr_GivenExceptionMatches(m, bK, e3)
	a = m.M
	if e4 == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aV:
	bL = Fn972(m, a1)
	a = m.M
	if bL == 0 {
		goto o
	}
	u = bL
	goto H
aK:
	a2 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bM {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bM + 1
aW:
	bN = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bN {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bN + 1
aX:
	bO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bO {
		goto N
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bP
	if bP != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
N:
	H = a3
	bQ = b + 64
	Z = a2
	bR = 2
	goto aL
t:
	et = I
	eu = 514
	goto M
e:
	ev = ay
	ew = I
	ex = az
	goto L
a:
	eh = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eh {
		goto O
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ei
	if ei != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
O:
	if t == 0 {
		goto u
	}
	ej = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ej {
		goto u
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ek
	if ek != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	if n == 0 {
		goto v
	}
	el = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < el {
		goto v
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = em
	if em != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	if r == 0 {
		goto w
	}
	en = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < en {
		goto w
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eo
	if eo != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	if q == 0 {
		goto x
	}
	ep = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ep {
		goto x
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eq
	if eq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	if o == 0 {
		ay = p
		az = s
		goto e
	}
	er = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < er {
		ay = p
		az = s
		goto e
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = es
	if es != 0 {
		ay = p
		az = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	ay = p
	az = s
	goto e
f:
	bv = 0
	n = bv
	o = at
	p = au
	q = av
	r = bv
	y = aw
	s = ax
	t = bv
	goto a
c:
	at = R
	au = S
	av = 0
	aw = T
	ax = U
	goto f
P:
	R = 0
	S = c
	T = d
	U = 515
	goto c
Q:
	aO = 0
	n = i
	o = aO
	p = c
	q = aO
	r = aO
	y = d
	s = 515
	t = aO
	goto a
R:
	bu = 0
	n = i
	o = bu
	p = c
	q = bu
	r = ag
	y = d
	s = 515
	t = bu
	goto a
k:
	ef = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ef {
		goto S
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eg
	if eg != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
S:
	if ar == 0 {
		ay = aq
		az = as
		goto e
	}
	R = 0
	S = aq
	T = ar
	U = as
	goto c
T:
	at = 0
	au = c
	av = aj
	aw = d
	ax = 518
	goto f
U:
	at = k
	au = c
	av = aj
	aw = d
	ax = 518
	goto f
V:
	R = dq
	S = c
	T = d
	U = 519
	goto c
aM:
	bX = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[2])))
	a4 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[4])))
	e9 = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, e8, a4, e9)
	a = m.M
	if aa == 0 {
		goto aY
	}
	bY = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bY {
		v = aa
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bY + 1
	v = aa
W:
	fd = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fe = m.G21
	if fd == fe {
		goto aZ
	}
	ab = v
	J = 0
	b5 = b + 68
	b6 = -2147483647
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	b7 = 0
	h = Fn965(m, ab, b5, b6, b7)
	a = m.M
	if J == b7 {
		goto y
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b8 {
		goto y
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b9
	if b9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
y:
	ca = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ca {
		goto X
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cb
	if cb != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
X:
	if h == 0 {
		goto t
	}
	cc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ff = m.G30
	if cc == ff {
		goto a1
	}
	fg = m.G31
	if cc != fg {
		goto a2
	}
a1:
	cd = *(*int32)(unsafe.Add(a, uint32(h)))
	if cd <= 1073741823 {
		goto a3
	}
	aI = 0
	d = h
	ac = 0
z:
	aJ = b + 68
	e = 0
	g = aI
b:
	if ac != 0 {
		goto a4
	}
	fj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fk = m.G30
	ck = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fj != fk {
		goto a5
	}
	if ck <= g {
		goto l
	}
	fl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(fl+g<<2)))
	cl = *(*int32)(unsafe.Add(a, uint32(a8)))
	if cl < 1073741824 {
		cn = cl
		ba = a8
		goto Y
	}
	bb = a8
Z:
	c = bb
	z = g + 1
a6:
	if e == 0 {
		goto A
	}
	cs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cs {
		goto A
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ct
	if ct != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	cu = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[2])))
	bc = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[5])))
	fq = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, fp, bc, fq)
	a = m.M
	if ae == 0 {
		goto a7
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cv {
		i = ae
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cv + 1
	i = ae
aa:
	cy = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[2])))
	bd = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[6])))
	fv = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, fu, bd, fv)
	a = m.M
	if af == 0 {
		goto a8
	}
	cz = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cz {
		ag = af
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cz + 1
	ag = af
ab:
	cC = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[2])))
	be = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[7])))
	fA = *(*int32)(unsafe.Add(a, uint32(be)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, fz, be, fA)
	a = m.M
	if ah == 0 {
		goto a9
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cD {
		aK = ah
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cD + 1
	aK = ah
ac:
	cG = 515
	A = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if A != 0 {
		goto ba
	}
	cH = 0
	n = i
	o = cH
	p = c
	q = aK
	r = ag
	y = d
	s = cG
	t = cH
	goto a
aY:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto bb
	}
	fa = m.G15
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = m.Env.PyErr_GivenExceptionMatches(m, bZ, fb)
	a = m.M
	if fc == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bb:
	b0 = Fn972(m, a4)
	a = m.M
	if b0 == 0 {
		goto t
	}
	v = b0
	goto W
aZ:
	a5 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < b1 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = b1 + 1
bc:
	b2 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < b2 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = b2 + 1
bd:
	b3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b3 {
		goto ad
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b4
	if b4 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ad:
	ab = a5
	J = a6
	b5 = b + 64
	b6 = 2
	goto a0
ae:
	if 1073741823 < a7 {
		aI = aF
		d = aG
		ac = aH
		goto z
	}
	cj = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cj
	if cj != 0 {
		aI = aF
		d = aG
		ac = aH
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aI = aF
	d = aG
	ac = aH
	goto z
a2:
	cg = 514
	ch = 0
	aE = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if aE != 0 {
		goto be
	}
	Q = h
	aq = ch
	ar = 0
	as = cg
	goto k
a3:
	ce = cd + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ce
	cf = 0
	a7 = ce
	aF = cf
	aG = h
	aH = cf
	goto ae
be:
	fh = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(fh)+112))
	if ci == 0 {
		Q = h
		aq = ch
		ar = aE
		as = cg
		goto k
	}
	fi = *(*int32)(unsafe.Add(a, uint32(h)))
	a7 = fi
	aF = -1
	aG = aE
	aH = ci
	goto ae
l:
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cq {
		ap = e
		goto p
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cr
	if cr != 0 {
		ap = e
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ap = e
	goto p
a4:
	co = m.T0[ac].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if co != 0 {
		c = co
		z = g
		goto a6
	}
	cp = m.Env.PyErr_Occurred(m)
	a = m.M
	if cp == 0 {
		goto l
	}
	fm = m.G25
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = Fn993(m, cp, fn)
	a = m.M
	if fo != 0 {
		goto bf
	}
	ad = 0
	n = ad
	o = ad
	p = e
	q = ad
	r = ad
	y = d
	s = 514
	t = ad
	goto a
Y:
	*(*int32)(unsafe.Add(a, uint32(ba))) = cn + 1
	bb = ba
	goto Z
a5:
	if ck <= g {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d+16+g<<2)))
	cm = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cm {
		bb = a9
		goto Z
	}
	cn = cm
	ba = a9
	goto Y
bf:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
a7:
	cw = m.Env.PyErr_Occurred(m)
	a = m.M
	if cw == 0 {
		goto bg
	}
	fr = m.G15
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = m.Env.PyErr_GivenExceptionMatches(m, cw, fs)
	a = m.M
	if ft == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	cx = Fn972(m, bc)
	a = m.M
	if cx == 0 {
		goto P
	}
	i = cx
	goto aa
a8:
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA == 0 {
		goto bh
	}
	fw = m.G15
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = m.Env.PyErr_GivenExceptionMatches(m, cA, fx)
	a = m.M
	if fy == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bh:
	cB = Fn972(m, bd)
	a = m.M
	if cB == 0 {
		goto Q
	}
	ag = cB
	goto ab
a9:
	cE = m.Env.PyErr_Occurred(m)
	a = m.M
	if cE == 0 {
		goto bi
	}
	fB = m.G15
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = m.Env.PyErr_GivenExceptionMatches(m, cE, fC)
	a = m.M
	if fD == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bi:
	cF = Fn972(m, be)
	a = m.M
	if cF == 0 {
		goto R
	}
	aK = cF
	goto ac
ba:
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = aK
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = ag
	fE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fF = m.G21
	if fE == fF {
		goto bj
	}
	ai = i
	cM = -2147483646
	K = 0
	cN = aJ
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	cO = 0
	j = Fn965(m, ai, cN, cM, cO)
	a = m.M
	if K == cO {
		goto B
	}
	cP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cP {
		goto B
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cQ
	if cQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
B:
	cR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cR {
		goto af
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cS
	if cS != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
af:
	cT = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cT {
		goto ag
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cU
	if cU != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ag:
	bh = 0
	if j == bh {
		R = bh
		S = c
		T = d
		U = cG
		goto c
	}
	fG = m.G12
	if j == fG {
		goto ah
	}
	fH = m.G11
	if j == fH {
		goto ah
	}
	fI = m.G5
	if j != fI {
		goto bl
	}
ah:
	fJ = m.G12
	cW = base.B2i32(j == fJ)
bm:
	cX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cX {
		goto ai
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cY
	if cY != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ai:
	if cW == 0 {
		goto bn
	}
	aj = 0
	cZ = m.Env.PySequence_Contains(m, f, c)
	a = m.M
	if aj <= cZ {
		goto bo
	}
	at = 0
	au = c
	av = aj
	aw = d
	ax = 516
	goto f
bj:
	bf = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cI {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cI + 1
bp:
	cJ = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cJ {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cJ + 1
bq:
	cK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cK {
		goto aj
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cL
	if cL != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aj:
	ai = bf
	cM = 3
	K = bg
	cN = b + 64
	goto bk
bl:
	cV = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= cV {
		cW = cV
		goto bm
	}
	Q = j
	aq = c
	ar = d
	as = 515
	goto k
ak:
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
	e = c
	g = z
	goto b
al:
	dP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dP {
		goto am
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dQ
	if dQ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
am:
	if dO == 0 {
		e = c
		g = z
		goto b
	}
	dR = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[2])))
	bq = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[8])))
	gb = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, ga, bq, gb)
	a = m.M
	if ao == 0 {
		goto br
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dS {
		x = ao
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dS + 1
	x = ao
an:
	gf = *(*int32)(unsafe.Add(a, uint32(x)+4))
	gg = m.G21
	if gf == gg {
		goto bs
	}
	dZ = -2147483647
	D = 0
	d0 = aJ
	P = x
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	gh = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[9])))
	if E == 0 {
		d9 = D
		ea = P
		goto bu
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d1 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = d1 + 1
bv:
	aN = m.Env.PyObject_Vectorcall(m, P, d0, dZ, E)
	a = m.M
	if D == 0 {
		goto C
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d2 {
		goto C
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = d3
	if d3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
C:
	d4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d4 {
		goto ao
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d5
	if d5 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ao:
	d6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d6 {
		goto ap
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d7
	if d7 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ap:
	if aN != 0 {
		goto bw
	}
	d8 = 0
	d9 = d8
	ea = d8
bu:
	bt = 0
	n = bt
	o = d9
	p = c
	q = bt
	r = bt
	y = d
	s = 519
	t = ea
	goto a
bn:
	ds = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[2])))
	bm = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[10])))
	f3 = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, f2, bm, f3)
	a = m.M
	if an == 0 {
		goto bx
	}
	dt = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dt {
		w = an
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dt + 1
	w = an
aq:
	f7 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	f8 = m.G21
	if f7 == f8 {
		goto by
	}
	O = w
	dA = -2147483647
	dB = aJ
	B = 0
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	f9 = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[9])))
	if C == 0 {
		dK = O
		dL = B
		goto bA
	}
	dC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dC {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = dC + 1
bB:
	aM = m.Env.PyObject_Vectorcall(m, O, dB, dA, C)
	a = m.M
	if B == 0 {
		goto D
	}
	dD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dD {
		goto D
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dE
	if dE != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
D:
	dF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dF {
		goto ar
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dG
	if dG != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ar:
	dH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dH {
		goto as
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dI
	if dI != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
as:
	if aM != 0 {
		goto bC
	}
	dJ = 0
	dK = dJ
	dL = dJ
bA:
	bp = 0
	n = dK
	o = bp
	p = c
	q = bp
	r = bp
	y = d
	s = 521
	t = dL
	goto a
bo:
	if cZ != 0 {
		e = c
		g = z
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c0 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = c0 + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	aL = m.Env.PyObject_VectorcallMethod(m, fL, b+64, int32(-2147483646), int32(0))
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c1 {
		goto at
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c2
	if c2 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
at:
	if aL == 0 {
		at = 0
		au = c
		av = aj
		aw = d
		ax = 517
		goto f
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < c3 {
		goto au
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = c4
	if c4 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
au:
	c5 = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[2])))
	bi = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[5])))
	fN = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, fM, bi, fN)
	a = m.M
	if ak == 0 {
		goto bE
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c6 {
		k = ak
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = c6 + 1
	k = ak
av:
	c9 = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[2])))
	bj = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[6])))
	fS = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, fR, bj, fS)
	a = m.M
	if al == 0 {
		goto bF
	}
	da = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < da {
		L = al
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = da + 1
	L = al
aw:
	fW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fX = m.G21
	if fW == fX {
		goto bG
	}
	am = k
	dh = -2147483646
	N = 0
	di = aJ
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	dj = 0
	l = Fn965(m, am, di, dh, dj)
	a = m.M
	if N == dj {
		goto E
	}
	dk = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dk {
		goto E
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dl
	if dl != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
E:
	dm = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dm {
		goto ax
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dn
	if dn != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ax:
	do = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < do {
		goto ay
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dp
	if dp != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ay:
	dq = 0
	if l != 0 {
		goto bI
	}
	R = dq
	S = c
	T = d
	U = 518
	goto c
bE:
	c7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c7 == 0 {
		goto bJ
	}
	fO = m.G15
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = m.Env.PyErr_GivenExceptionMatches(m, c7, fP)
	a = m.M
	if fQ == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bJ:
	c8 = Fn972(m, bi)
	a = m.M
	if c8 == 0 {
		goto T
	}
	k = c8
	goto av
bF:
	db = m.Env.PyErr_Occurred(m)
	a = m.M
	if db == 0 {
		goto bK
	}
	fT = m.G15
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = m.Env.PyErr_GivenExceptionMatches(m, db, fU)
	a = m.M
	if fV == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bK:
	dc = Fn972(m, bj)
	a = m.M
	if dc == 0 {
		goto U
	}
	L = dc
	goto aw
bG:
	bk = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dd {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = dd + 1
bL:
	de = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < de {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = de + 1
bM:
	df = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < df {
		goto az
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dg
	if dg != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
az:
	am = bk
	dh = 3
	N = bl
	di = b + 64
	goto bH
bI:
	fY = m.G12
	if l == fY {
		goto aA
	}
	fZ = m.G11
	if l == fZ {
		goto aA
	}
	f0 = m.G5
	if l != f0 {
		goto bN
	}
aA:
	f1 = m.G12
	dO = base.B2i32(l == f1)
	goto al
bN:
	dr = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= dr {
		dO = dr
		goto al
	}
	Q = l
	aq = c
	ar = d
	as = 518
	goto k
aB:
	R = bh
	S = c
	T = d
	U = 521
	goto c
bx:
	du = m.Env.PyErr_Occurred(m)
	a = m.M
	if du == 0 {
		goto bO
	}
	f4 = m.G15
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = m.Env.PyErr_GivenExceptionMatches(m, du, f5)
	a = m.M
	if f6 == 0 {
		goto aB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bO:
	dv = Fn972(m, bm)
	a = m.M
	if dv == 0 {
		goto aB
	}
	w = dv
	goto aq
by:
	bn = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dw {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = dw + 1
bP:
	dx = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < dx {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = dx + 1
bQ:
	dy = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dy {
		goto aC
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dz
	if dz != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aC:
	O = bn
	dA = 2
	dB = b + 64
	B = bo
	goto bz
bC:
	dM = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dM {
		e = c
		g = z
		goto b
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dN
	if dN != 0 {
		e = c
		g = z
		goto b
	}
	ed = aM
	goto ak
br:
	dT = m.Env.PyErr_Occurred(m)
	a = m.M
	if dT == 0 {
		goto bR
	}
	gc = m.G15
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = m.Env.PyErr_GivenExceptionMatches(m, dT, gd)
	a = m.M
	if ge == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bR:
	dU = Fn972(m, bq)
	a = m.M
	if dU == 0 {
		goto V
	}
	x = dU
	goto an
bs:
	br = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dV {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = dV + 1
bS:
	dW = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < dW {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = dW + 1
bT:
	dX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dX {
		goto aD
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dY
	if dY != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aD:
	dZ = 2
	D = bs
	d0 = b + 64
	P = br
	goto bt
bw:
	eb = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eb {
		e = c
		g = z
		goto b
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ec
	if ec != 0 {
		e = c
		g = z
		goto b
	}
	ed = aN
	goto ak
}
func Fn2175(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var fR, c, b, fS, fT, cn, fU, fV, fW, co, ab, cp, fX, fY, cq, cr int32
	var aT, fZ, cs, ct, aU, by, aV, bz, bA, cu, cv, cw, bB, f0, f1, d int32
	var H, ac, cx, p, f2, f3, cy, f4, bC, cz, bD, cA, cB, bE, bF, cC int32
	var cD, f5, f6, f7, cE, cF, cG, f8, bG, f9, ad, cH, cI, ga, gb, gc int32
	var cJ, q, gd, ge, ae, af, cK, cL, bH, bI, cM, cN, I, D, aW, aX int32
	var gf, gg, cO, h, cP, cQ, cR, cS, cT, gh, gi, cU, cV, cW, cX, cY int32
	var aY, gj, cZ, gk, bJ, aZ, a0, a1, c0, ag, c1, a2, c2, c3, c4, gl int32
	var bK, gm, ah, c5, c6, gn, gp, gq, c7, r, gr, gs, bL, bM, c8, c9 int32
	var da, db, N, ai, dc, dd, gt, de, i, df, dg, dh, di, s, J, dj int32
	var gu, gv, dk, dl, dm, a3, bN, gw, dn, gx, bO, a4, a5, a6, do, e int32
	var a7, O, t, gy, gz, dp, gA, bP, dq, bQ, dr, ds, bR, bS, dt, du int32
	var gB, gC, gD, dv, dw, f, aj, dx, gE, gF, dy, dz, a8, dA, gG, dB int32
	var bT, dC, dD, ak, gH, gI, gJ, gK, bU, dE, dF, gL, gM, gN, a9, dG int32
	var bV, dH, bW, dI, dJ, al, am, dK, dL, j, dM, dN, gO, bX, E, an int32
	var dO, gP, gQ, dP, dQ, dR, dS, dT, ao, ap, ba, dU, dV, bb, dW, dX int32
	var gR, gS, gT, dY, gU, bY, gV, aq, dZ, d0, gW, gX, gY, d1, u, gZ int32
	var g0, bZ, b0, d2, d3, d4, d5, K, P, d6, d7, g1, g2, g3, g4, L int32
	var d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, bc, ej, ek, el, g5 int32
	var b1, g6, ar, em, g7, en, eo, g8, g9, ha, b2, hb, as, b3, ep, eq int32
	var at, b4, er, hc, es, b5, et, hd, eu, b6, ev, he, ew, bd, ex, ey int32
	var v, Q, au, F, R, hf, hg, ez, hh, b7, eA, b8, eB, eC, b9, ca int32
	var eD, eE, hi, hj, hk, S, eF, eG, eH, eI, eJ, g, w, eK, eL, eM int32
	var hl, hm, eN, eO, be, eP, hn, eQ, cb, eR, eS, av, ho, hp, hq, hr int32
	var cc, eT, eU, eV, hs, ht, hu, bf, eW, cd, eX, eY, ce, eZ, aw, ax int32
	var e0, e1, k, e2, e3, hv, cf, G, ay, e4, hw, hx, e5, e6, e7, e8 int32
	var e9, az, aA, bg, fa, fb, bh, fc, fd, aB, cg, fe, hy, ff, ch, fg int32
	var hz, fh, hA, fi, hB, hC, bi, fj, fk, fl, fm, fn, fo, fp, hD, fq int32
	var fr, hE, hF, hG, fs, ft, fu, bj, bk, bl, bm, fv, T, U, V, W int32
	var ci, fw, fx, fy, cj, hH, fz, fA, hI, hJ, hK, X, Y, Z, aa, fB int32
	var aC, aD, aE, fC, ck, cl, cm, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, bn, bo, bp, bq, br, bs, bt, fD, fE, x, y, z int32
	var A, B, C, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, l, n, o int32
	var hL, fP, fQ, aS, bu, bv, bw, bx int32
	_, _, _, _, _, _ = gK, gN, hr, hu, hG, hK
	fR = m.G0
	c = fR - 112
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fS = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch fS {
	case 0:
		goto aE
	case 1:
		goto aF
	case 2:
		goto aG
	default:
		bw = c
		bx = 0
	}
q:
	m.G0 = bw + 112
	return bx
h:
	*(*int32)(unsafe.Add(a, uint32(aS)+56)) = -1
	Fn1817(m, aS)
	a = m.M
	bw = bu
	bx = bv
	goto q
a:
	hL = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if hL != 0 {
		goto aH
	}
	aS = l
	bu = n
	bv = 0
	goto h
b:
	if A == 0 {
		goto r
	}
	fF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fF {
		goto r
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fG
	if fG != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
r:
	if y == 0 {
		goto s
	}
	fH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fH {
		goto s
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fI
	if fI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	if C == 0 {
		goto t
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fJ {
		goto t
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fK
	if fK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
t:
	if x == 0 {
		goto u
	}
	fL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fL {
		goto u
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fM
	if fM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
u:
	if B == 0 {
		l = l0
		n = c
		o = z
		goto a
	}
	fN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fN {
		l = l0
		n = c
		o = z
		goto a
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fO
	if fO != 0 {
		l = l0
		n = c
		o = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	l = l0
	n = c
	o = z
	goto a
L:
	fD = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fD {
		x = bn
		y = bo
		z = bp
		A = br
		B = bs
		C = bt
		goto b
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fE
	if fE != 0 {
		x = bn
		y = bo
		z = bp
		A = br
		B = bs
		C = bt
		goto b
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	x = bn
	y = bo
	z = bp
	A = br
	B = bs
	C = bt
	goto b
i:
	if aO == 0 {
		x = aL
		y = aM
		z = aN
		A = aP
		B = aQ
		C = aR
		goto b
	}
	bn = aL
	bo = aM
	bp = aN
	bq = aO
	br = aP
	bs = aQ
	bt = aR
	goto L
e:
	aL = aF
	aM = aG
	aN = aH
	aO = aI
	aP = 0
	aQ = aJ
	aR = aK
	goto i
v:
	cm = 0
	aF = cm
	aG = cm
	aH = ck
	aI = d
	aJ = cl
	aK = cm
	goto e
M:
	ck = 1223
	cl = 0
	goto v
f:
	fC = 0
	aL = fC
	aM = fC
	aN = J
	aO = d
	aP = aC
	aQ = aD
	aR = aE
	goto i
c:
	fB = 0
	aF = fB
	aG = fB
	aH = X
	aI = Y
	aJ = Z
	aK = aa
	goto e
N:
	fx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fx {
		goto O
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fy
	if fy != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	cj = 0
	hH = Fn2077(m)
	a = m.M
	if hH == cj {
		goto aI
	}
	aF = 0
	aG = E
	aH = J
	aI = d
	aJ = cj
	aK = e
	goto e
P:
	X = 1225
	Y = d
	Z = s
	aa = e
	goto c
Q:
	X = 1226
	Y = d
	Z = 0
	aa = e
	goto c
d:
	ci = 0
	bn = ci
	bo = T
	bp = U
	bq = V
	br = W
	bs = ci
	bt = ci
	goto L
j:
	fv = 0
	x = fv
	y = bj
	z = bk
	A = bl
	B = fv
	C = bm
	goto b
R:
	fu = 0
	bj = fu
	bk = fs
	bl = ft
	bm = fu
	goto j
S:
	eM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hl = m.G31
	if eM == hl {
		goto aJ
	}
	hm = m.G30
	if eM != hm {
		goto aK
	}
	eN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if eN != 2 {
		av = eN
		goto T
	}
	eO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	be = *(*int32)(unsafe.Add(a, uint32(eO)))
	eP = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < eP {
		eQ = eO
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = eP + 1
	hn = *(*int32)(unsafe.Add(a, uint32(g)+12))
	eQ = hn
aL:
	cb = *(*int32)(unsafe.Add(a, uint32(eQ)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(cb)))
	if eR <= 1073741823 {
		eY = eR
		ce = cb
		eZ = be
		goto U
	}
	aw = cb
	ax = be
V:
	e0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < e0 {
		az = aw
		aA = ax
		goto k
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = e1
	if e1 == 0 {
		e7 = aw
		e8 = g
		e9 = ax
		goto W
	}
	az = aw
	aA = ax
k:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aA
	if bg == 0 {
		goto w
	}
	fa = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fa {
		goto w
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fb
	if fb != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
w:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = az
	if bh == 0 {
		goto x
	}
	fc = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fc {
		goto x
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fd
	if fd != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
x:
	aB = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if aB != 0 {
		goto aM
	}
	fs = 1231
	ft = w
	goto R
l:
	eF = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eF {
		goto X
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eG
	if eG != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
X:
	eH = m.G5
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < eI {
		aS = l0
		bu = c
		bv = eH
		goto h
	}
	eJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eI + 1
	aS = l0
	bu = c
	bv = eJ
	goto h
aN:
	eD = m.T0[Q].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if eD != 0 {
		g = eD
		w = v
		eK = Q
		eL = au
		goto S
	}
	eE = m.Env.PyErr_Occurred(m)
	a = m.M
	if eE == 0 {
		S = v
		goto l
	}
	hi = m.G25
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = Fn1841(m, eE, hj)
	a = m.M
	if hk != 0 {
		goto aO
	}
	fs = 1230
	ft = v
	goto R
Y:
	hf = *(*int32)(unsafe.Add(a, uint32(F)+4))
	hg = m.G30
	ez = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if hf != hg {
		goto aP
	}
	if ez <= R {
		S = F
		goto l
	}
	hh = *(*int32)(unsafe.Add(a, uint32(F)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(hh+R<<2)))
	eA = *(*int32)(unsafe.Add(a, uint32(b7)))
	if eA < 1073741824 {
		eC = eA
		b9 = b7
		goto Z
	}
	ca = b7
aa:
	g = ca
	w = F
	eK = 0
	eL = R + 1
	goto S
m:
	if Q != 0 {
		goto aN
	}
	F = v
	R = au
	goto Y
g:
	cx = c + 100
	p = ac
y:
	if H != 0 {
		goto aQ
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f3 = m.G30
	cy = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f2 != f3 {
		goto aR
	}
	if cy <= p {
		goto n
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(f4+p<<2)))
	cz = *(*int32)(unsafe.Add(a, uint32(bC)))
	if cz < 1073741824 {
		cB = cz
		bE = bC
		goto ab
	}
	bF = bC
ac:
	ag = p + 1
	c1 = bF
aS:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c1
	if a2 == 0 {
		goto z
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < c2 {
		goto z
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = c3
	if c3 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
z:
	c4 = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[12])))
	bK = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[13])))
	gm = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, gl, bK, gm)
	a = m.M
	if ah == 0 {
		goto aT
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c5 {
		r = ah
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = c5 + 1
	r = ah
ad:
	gr = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gs = m.G21
	if gr == gs {
		goto aU
	}
	N = 0
	ai = r
	dc = -2147483647
	dd = cx
aV:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = N
	gt = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = gt
	de = 0
	i = Fn1802(m, ai, dd, dc, de)
	a = m.M
	if N == de {
		goto A
	}
	df = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < df {
		goto A
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dg
	if dg != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
A:
	dh = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dh {
		goto ae
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = di
	if di != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ae:
	s = 0
	J = 1223
	if i == s {
		ck = J
		cl = s
		goto v
	}
	dj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gu = m.G30
	if dj == gu {
		goto aW
	}
	gv = m.G31
	if dj != gv {
		goto aX
	}
aW:
	dk = *(*int32)(unsafe.Add(a, uint32(i)))
	if dk <= 1073741823 {
		goto aY
	}
	e = i
	a7 = 0
	O = 0
B:
	t = a7
C:
	if O != 0 {
		goto aZ
	}
	gy = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gz = m.G30
	dp = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if gy != gz {
		goto a0
	}
	if dp <= t {
		goto o
	}
	gA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(gA+t<<2)))
	dq = *(*int32)(unsafe.Add(a, uint32(bP)))
	if dq < 1073741824 {
		ds = dq
		bR = bP
		goto af
	}
	bS = bP
ag:
	f = bS
	aj = t + 1
a1:
	dx = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gE = m.G31
	if dx == gE {
		goto a2
	}
	gF = m.G30
	if dx != gF {
		goto a3
	}
	dy = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dy != 2 {
		ak = dy
		goto ah
	}
	dz = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < dA {
		dB = dz
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = dA + 1
	gG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dB = gG
a4:
	bT = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(bT)))
	if dC <= 1073741823 {
		bW = bT
		dI = a8
		dJ = dC
		goto ai
	}
	al = bT
	am = a8
aj:
	dK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dK {
		ao = al
		ap = am
		goto p
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dL
	if dL == 0 {
		dR = al
		dS = am
		dT = f
		goto ak
	}
	ao = al
	ap = am
p:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap
	if ba == 0 {
		goto D
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dU {
		goto D
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = dV
	if dV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
D:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ao
	if bb == 0 {
		goto E
	}
	dW = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dW {
		goto E
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = dX
	if dX != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
E:
	gR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	gS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gT = m.Env.PySet_Add(m, gR, gS)
	a = m.M
	if gT != -1 {
		goto a5
	}
	X = 1224
	Y = d
	Z = s
	aa = e
	goto c
aG:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bB
	if l2 == bB {
		goto a6
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	v = cw
	Q = f0
	au = f1
	goto m
aF:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = by
	aV = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = by
	if l2 != 0 {
		goto a7
	}
	X = 1227
	Y = aU
	Z = by
	aa = aV
	goto c
aE:
	fT = m.G5
	if l2 == fT {
		goto a8
	}
	cn = 1216
	if l2 == 0 {
		l = l0
		n = c
		o = cn
		goto a
	}
	fU = m.G1
	fV = m.G10
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	m.Env.PyErr_SetString(m, fW, fU+32934)
	a = m.M
	l = l0
	n = c
	o = cn
	goto a
a8:
	co = m.Env.PySet_New(m, int32(0))
	a = m.M
	if co == 0 {
		l = l0
		n = c
		o = 1220
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = co
	ab = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	fX = m.G30
	if cp == fX {
		goto a9
	}
	fY = m.G31
	if cp != fY {
		goto ba
	}
a9:
	cq = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cq {
		cr = 0
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cq + 1
	cr = 0
bb:
	d = ab
	H = cr
	ac = 0
	goto g
ba:
	aT = m.Env.PyObject_GetIter(m, ab)
	a = m.M
	if aT == 0 {
		l = l0
		n = c
		o = 1222
		goto a
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(fZ)+112))
	if cs != 0 {
		d = aT
		H = cs
		ac = -1
		goto g
	}
	ct = 0
	T = ct
	U = 1222
	V = aT
	W = ct
	goto d
a7:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cu = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cu {
		d = aU
		H = bz
		ac = bA
		goto g
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = cv
	if cv != 0 {
		d = aU
		H = bz
		ac = bA
		goto g
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	d = aU
	H = bz
	ac = bA
	goto g
a6:
	bj = bB
	bk = 1231
	bl = cw
	bm = 0
	goto j
bc:
	at = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if at != 0 {
		goto bd
	}
	X = 1227
	Y = d
	Z = 0
	aa = e
	goto c
n:
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cE {
		goto al
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cF
	if cF != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
al:
	cG = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[12])))
	bG = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[14])))
	f9 = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, f8, bG, f9)
	a = m.M
	if ad == 0 {
		goto be
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cH {
		q = ad
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cH + 1
	q = ad
am:
	gd = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ge = m.G21
	if gd == ge {
		goto bf
	}
	I = q
	D = 0
	aW = -2147483646
	aX = cx
F:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = D
	gf = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = gg
	cO = 0
	h = Fn1802(m, I, aX, aW, cO)
	a = m.M
	if D == cO {
		goto G
	}
	cP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cP {
		goto G
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cQ
	if cQ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	cR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cR {
		goto an
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cS
	if cS != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
an:
	if h != 0 {
		goto bg
	}
	l = l0
	n = c
	o = 1230
	goto a
aQ:
	cC = m.T0[H].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if cC != 0 {
		ag = p
		c1 = cC
		goto aS
	}
	cD = m.Env.PyErr_Occurred(m)
	a = m.M
	if cD == 0 {
		goto n
	}
	f5 = m.G25
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = Fn1841(m, cD, f6)
	a = m.M
	if f7 != 0 {
		goto bh
	}
	ck = 1222
	cl = 0
	goto v
ab:
	*(*int32)(unsafe.Add(a, uint32(bE))) = cB + 1
	bF = bE
	goto ac
aR:
	if cy <= p {
		goto n
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d+16+p<<2)))
	cA = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cA {
		bF = bD
		goto ac
	}
	cB = cA
	bE = bD
	goto ab
bh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
be:
	cI = m.Env.PyErr_Occurred(m)
	a = m.M
	if cI == 0 {
		goto ao
	}
	ga = m.G15
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = m.Env.PyErr_GivenExceptionMatches(m, cI, gb)
	a = m.M
	if gc != 0 {
		goto bi
	}
	l = l0
	n = c
	o = 1230
	goto a
ao:
	cJ = Fn1813(m, bG)
	a = m.M
	if cJ != 0 {
		q = cJ
		goto am
	}
	l = l0
	n = c
	o = 1230
	goto a
bi:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ao
bf:
	ae = *(*int32)(unsafe.Add(a, uint32(q)+8))
	af = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cK {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cK + 1
bj:
	cL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cL {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cL + 1
bk:
	bH = 3
	bI = c + 96
	cM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cM {
		I = ae
		D = af
		aW = bH
		aX = bI
		goto F
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cN
	if cN != 0 {
		I = ae
		D = af
		aW = bH
		aX = bI
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	I = ae
	D = af
	aW = bH
	aX = bI
	goto F
bg:
	cT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gh = m.G30
	if cT == gh {
		goto bl
	}
	gi = m.G31
	if cT != gi {
		goto bm
	}
bl:
	cU = *(*int32)(unsafe.Add(a, uint32(h)))
	if cU <= 1073741823 {
		goto bn
	}
	F = h
	R = 0
	goto Y
ap:
	if 1073741823 < bJ {
		v = aZ
		Q = a0
		au = a1
		goto m
	}
	c0 = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c0
	if c0 != 0 {
		v = aZ
		Q = a0
		au = a1
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	v = aZ
	Q = a0
	au = a1
	goto m
bm:
	cX = 1230
	cY = 0
	aY = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if aY != 0 {
		goto bo
	}
	T = cY
	U = cX
	V = h
	W = 0
	goto d
bn:
	cV = cU + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = cV
	cW = 0
	bJ = cV
	aZ = h
	a0 = cW
	a1 = cW
	goto ap
bo:
	gj = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(gj)+112))
	if cZ == 0 {
		T = cY
		U = cX
		V = h
		W = aY
		goto d
	}
	gk = *(*int32)(unsafe.Add(a, uint32(h)))
	bJ = gk
	aZ = aY
	a0 = cZ
	a1 = -1
	goto ap
aT:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto bp
	}
	gn = m.G15
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = m.Env.PyErr_GivenExceptionMatches(m, c6, gp)
	a = m.M
	if gq == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bp:
	c7 = Fn1813(m, bK)
	a = m.M
	if c7 == 0 {
		goto M
	}
	r = c7
	goto ad
aU:
	bL = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(r)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < c8 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = c8 + 1
bq:
	c9 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < c9 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = c9 + 1
br:
	da = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < da {
		goto aq
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = db
	if db != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aq:
	N = bM
	ai = bL
	dc = 2
	dd = c + 96
	goto aV
ar:
	if 1073741823 < bO {
		e = a4
		a7 = a5
		O = a6
		goto B
	}
	do = bO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = do
	if do != 0 {
		e = a4
		a7 = a5
		O = a6
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = a4
	a7 = a5
	O = a6
	goto B
aX:
	a3 = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if a3 != 0 {
		goto bs
	}
	bN = 0
	aL = bN
	aM = bN
	aN = J
	aO = d
	aP = i
	aQ = s
	aR = bN
	goto i
aY:
	dl = dk + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = dl
	dm = 0
	bO = dl
	a4 = i
	a5 = dm
	a6 = dm
	goto ar
bs:
	gw = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(gw)+112))
	if dn == 0 {
		aC = i
		aD = s
		aE = a3
		goto f
	}
	gx = *(*int32)(unsafe.Add(a, uint32(i)))
	bO = gx
	a4 = a3
	a5 = -1
	a6 = dn
	goto ar
o:
	dv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dv {
		p = ag
		goto y
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dw
	if dw != 0 {
		p = ag
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	p = ag
	goto y
aZ:
	dt = m.T0[O].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if dt != 0 {
		f = dt
		aj = t
		goto a1
	}
	du = m.Env.PyErr_Occurred(m)
	a = m.M
	if du == 0 {
		goto o
	}
	gB = m.G25
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = Fn1841(m, du, gC)
	a = m.M
	if gD == 0 {
		X = J
		Y = d
		Z = s
		aa = e
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
af:
	*(*int32)(unsafe.Add(a, uint32(bR))) = ds + 1
	bS = bR
	goto ag
a0:
	if dp <= t {
		goto o
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e+16+t<<2)))
	dr = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < dr {
		bS = bQ
		goto ag
	}
	ds = dr
	bR = bQ
	goto af
ak:
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
	ao = dR
	ap = dS
	goto p
a3:
	j = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if j == 0 {
		aC = f
		aD = s
		aE = e
		goto f
	}
	dM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dM {
		goto as
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dN
	if dN != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
as:
	gO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(gO)+112))
	E = m.T0[bX].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if E != 0 {
		goto bt
	}
	fw = 0
	goto N
ai:
	*(*int32)(unsafe.Add(a, uint32(bW))) = dJ + 1
	al = bW
	am = dI
	goto aj
bu:
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dG = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dG {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = dG + 1
bv:
	bV = *(*int32)(unsafe.Add(a, uint32(f)+20))
	dH = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741824 <= dH {
		al = bV
		am = a9
		goto aj
	}
	bW = bV
	dI = a9
	dJ = dH
	goto ai
ah:
	if ak < 3 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 2
	gH = m.G1
	gI = m.G24
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = m.Env.PyErr_Format(m, gJ, gH+94881, c)
	a = m.M
	aC = f
	aD = s
	aE = e
	goto f
a2:
	dD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dD == 2 {
		goto bu
	}
	ak = dD
	goto ah
bw:
	bU = 0
	if ak < bU {
		aC = f
		aD = bU
		aE = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ak
	dE = m.G1
	if ak == 1 {
		goto bx
	}
	dF = 24961
by:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dE + dF
	gL = m.G24
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = m.Env.PyErr_Format(m, gM, dE+48057, c+16)
	a = m.M
	aC = f
	aD = bU
	aE = e
	goto f
bx:
	dF = 95378
	goto by
bt:
	an = m.T0[bX].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if an == 0 {
		fw = 1
		goto N
	}
	dO = 0
	gP = m.T0[bX].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	gQ = Fn2080(m, gP, 2)
	a = m.M
	if !(dO <= gQ) {
		aL = an
		aM = E
		aN = J
		aO = d
		aP = dO
		aQ = j
		aR = e
		goto i
	}
	dP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dP {
		ao = an
		ap = E
		goto p
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dQ
	if dQ != 0 {
		ao = an
		ap = E
		goto p
	}
	dR = an
	dS = E
	dT = j
	goto ak
a5:
	dY = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[12])))
	bY = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[15])))
	gV = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, gU, bY, gV)
	a = m.M
	if aq == 0 {
		goto bz
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dZ {
		u = aq
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dZ + 1
	u = aq
at:
	gZ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	g0 = m.G21
	if gZ == g0 {
		goto bA
	}
	K = 0
	P = u
	d6 = -2147483646
	d7 = c + 96 | 4
bB:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = K
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = g3
	g4 = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[16])))
	if L == 0 {
		eh = K
		ei = P
		goto bC
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d8 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = d8 + 1
bD:
	d9 = m.Env.PyObject_Vectorcall(m, P, d7, d6, L)
	a = m.M
	if K == 0 {
		goto H
	}
	ea = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ea {
		goto H
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eb
	if eb != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
H:
	ec = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ec {
		goto au
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ed
	if ed != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
au:
	ee = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ee {
		goto av
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ef
	if ef != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
av:
	if d9 != 0 {
		goto bE
	}
	eg = 0
	eh = eg
	ei = eg
bC:
	aF = eh
	aG = ei
	aH = 1225
	aI = d
	aJ = 0
	aK = e
	goto e
bz:
	d0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d0 == 0 {
		goto bF
	}
	gW = m.G15
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = m.Env.PyErr_GivenExceptionMatches(m, d0, gX)
	a = m.M
	if gY == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	d1 = Fn1813(m, bY)
	a = m.M
	if d1 == 0 {
		goto P
	}
	u = d1
	goto at
bA:
	bZ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < d2 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = d2 + 1
bG:
	d3 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < d3 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = d3 + 1
bH:
	d4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d4 {
		goto aw
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d5
	if d5 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aw:
	K = b0
	P = bZ
	d6 = 3
	d7 = c + 96
	goto bB
bE:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d9
	if bc == 0 {
		goto I
	}
	ej = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ej {
		goto I
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ek
	if ek != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
I:
	el = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[12])))
	b1 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[17])))
	g6 = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, g5, b1, g6)
	a = m.M
	if ar == 0 {
		goto bI
	}
	em = *(*int32)(unsafe.Add(a, uint32(ar)))
	if em < 1073741824 {
		goto bJ
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if g7 == ar {
		t = aj
		goto C
	}
ax:
	goto bc
ay:
	ep = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if 1073741823 < b3 {
		goto az
	}
	eq = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eq
	if eq != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	if ep == as {
		t = aj
		goto C
	}
	goto ax
bI:
	eo = m.Env.PyErr_Occurred(m)
	a = m.M
	if eo == 0 {
		goto bK
	}
	g8 = m.G15
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = m.Env.PyErr_GivenExceptionMatches(m, eo, g9)
	a = m.M
	if ha == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bK:
	b2 = Fn1813(m, b1)
	a = m.M
	if b2 == 0 {
		goto Q
	}
	hb = *(*int32)(unsafe.Add(a, uint32(b2)))
	as = b2
	b3 = hb
	goto ay
bJ:
	en = em + 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = en
	as = ar
	b3 = en
	goto ay
az:
	if ep == as {
		t = aj
		goto C
	}
	goto ax
bd:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	er = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < er {
		es = b4
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = er + 1
	hc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	es = hc
bL:
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = es
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	et = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < et {
		eu = b5
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = et + 1
	hd = *(*int32)(unsafe.Add(a, uint32(b)+36))
	eu = hd
bM:
	*(*int32)(unsafe.Add(a, uint32(at)+20)) = eu
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ev = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ev {
		ew = b6
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = ev + 1
	he = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ew = he
bN:
	*(*int32)(unsafe.Add(a, uint32(at)+24)) = ew
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aj
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bd == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ex = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ex {
		goto J
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ey
	if ey != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bw = c
	bx = at
	goto q
Z:
	*(*int32)(unsafe.Add(a, uint32(b9))) = eC + 1
	ca = b9
	goto aa
aP:
	if ez <= R {
		S = F
		goto l
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(F+R<<2+16)))
	eB = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < eB {
		ca = b8
		goto aa
	}
	eC = eB
	b9 = b8
	goto Z
aO:
	m.Env.PyErr_Clear(m)
	a = m.M
	S = v
	goto l
aA:
	fm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fm {
		goto aB
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fn
	if fn != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aB:
	fo = 1230
	fp = 0
	hD = Fn2077(m)
	a = m.M
	if hD != 0 {
		bj = fp
		bk = fo
		bl = w
		bm = G
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = fl
	fq = m.G1
	if G != 0 {
		goto bO
	}
	fr = 24961
bP:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = fq + fr
	hE = m.G24
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = m.Env.PyErr_Format(m, hF, fq+48057, c+80)
	a = m.M
	bj = fp
	bk = fo
	bl = w
	bm = G
	goto j
W:
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
	az = e7
	aA = e9
	goto k
bQ:
	e2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < e2 {
		goto aC
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = e3
	if e3 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aC:
	hv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(hv)+112))
	G = m.T0[cf].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if G != 0 {
		goto bR
	}
	fl = 0
	goto aA
aD:
	T = 0
	U = 1230
	V = g
	W = w
	goto d
aK:
	k = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if k != 0 {
		goto bQ
	}
	goto aD
U:
	*(*int32)(unsafe.Add(a, uint32(ce))) = eY + 1
	aw = ce
	ax = eZ
	goto V
bS:
	bf = *(*int32)(unsafe.Add(a, uint32(g)+16))
	eW = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eW {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = eW + 1
bT:
	cd = *(*int32)(unsafe.Add(a, uint32(g)+20))
	eX = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741824 <= eX {
		aw = cd
		ax = bf
		goto V
	}
	eY = eX
	ce = cd
	eZ = bf
	goto U
T:
	if av < 3 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 2
	ho = m.G1
	hp = m.G24
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = m.Env.PyErr_Format(m, hq, ho+94881, c+48)
	a = m.M
	goto aD
aJ:
	eS = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if eS == 2 {
		goto bS
	}
	av = eS
	goto T
bU:
	cc = 0
	eT = 1230
	if av < cc {
		T = cc
		U = eT
		V = g
		W = w
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = av
	eU = m.G1
	if av == 1 {
		goto bV
	}
	eV = 24961
bW:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = eU + eV
	hs = m.G24
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = m.Env.PyErr_Format(m, ht, eU+48057, c+64)
	a = m.M
	T = cc
	U = eT
	V = g
	W = w
	goto d
bV:
	eV = 95378
	goto bW
bR:
	ay = m.T0[cf].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if ay == 0 {
		fl = 1
		goto aA
	}
	e4 = 0
	hw = m.T0[cf].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	hx = Fn2080(m, hw, 2)
	a = m.M
	if !(e4 <= hx) {
		x = e4
		y = ay
		z = 1230
		A = w
		B = k
		C = G
		goto b
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e5 {
		az = ay
		aA = G
		goto k
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e6
	if e6 != 0 {
		az = ay
		aA = G
		goto k
	}
	e7 = ay
	e8 = k
	e9 = G
	goto W
aM:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+28))
	fe = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < fe {
		ff = cg
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = fe + 1
	hy = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ff = hy
bX:
	*(*int32)(unsafe.Add(a, uint32(aB)+16)) = ff
	ch = *(*int32)(unsafe.Add(a, uint32(b)+36))
	fg = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < fg {
		fh = ch
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = fg + 1
	hz = *(*int32)(unsafe.Add(a, uint32(b)+36))
	fh = hz
bY:
	*(*int32)(unsafe.Add(a, uint32(aB)+20)) = fh
	hA = m.G5
	fi = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < fi {
		goto bZ
	}
	hB = m.G5
	*(*int32)(unsafe.Add(a, uint32(hB))) = fi + 1
bZ:
	hC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB)+24)) = hC
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eK
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eL
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bi == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	fj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fj {
		goto K
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fk
	if fk != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	bw = c
	bx = aB
	goto q
bO:
	fr = 95378
	goto bP
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = fw
	fz = m.G1
	if E != 0 {
		goto b0
	}
	fA = 24961
b1:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = fz + fA
	hI = m.G24
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	hK = m.Env.PyErr_Format(m, hJ, fz+48057, c+32)
	a = m.M
	aF = 0
	aG = E
	aH = J
	aI = d
	aJ = cj
	aK = e
	goto e
b0:
	fA = 95378
	goto b1
aH:
	fP = 0
	Fn2095(m, fP)
	a = m.M
	fQ = m.G1
	Fn1806(m, fQ+18335, o, fQ+2056)
	a = m.M
	aS = l
	bu = n
	bv = fP
	goto h
}
func Fn3990(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bA, ed, b, a8, a9, bB, ee, ef, W, eg, bC, eh, bD, ba, bE, ei int32
	var bF, ej, bG, bb, bH, ek, bI, el, bJ, bc, bK, em, bL, en, bM, bd int32
	var bN, eo, bO, ep, bP, eq, s, er, bQ, es, bR, et, bS, eu, bT, ev int32
	var X, ar, ew, ex, ey, bU, bV, as, bW, bX, at, bY, bZ, au, b0, b1 int32
	var av, b2, b3, b4, aw, ax, n, o, p, b5, c, b6, ez, b7, eA, be int32
	var eB, af, b8, b9, eC, eD, eE, ca, w, eF, eG, bf, bg, cb, cc, cd int32
	var ce, cf, ag, Y, cg, k, ch, ci, cj, ck, cl, eH, eI, cm, cn, co int32
	var cp, bh, ay, eJ, cq, eK, bi, az, aA, aB, cr, e, aC, ah, q, x int32
	var eL, eM, cs, eN, bj, ct, bk, cu, bl, cv, bm, cw, cx, eO, eP, eQ int32
	var cy, cz, f, aD, cA, cB, bn, eR, cC, eS, eT, eU, eV, eW, eX, eY int32
	var eZ, e0, e1, e2, aE, R, e3, e4, y, cD, cE, cF, aF, cG, e5, e6 int32
	var cH, cI, i, e7, bo, e8, cJ, e9, fa, fb, fc, fd, fe, ff, fg, fh int32
	var fi, fj, aG, S, fk, fl, z, cK, cL, cM, aH, cN, fm, fn, cO, cP int32
	var fo, cQ, fp, bp, fq, ai, cR, cS, fr, fs, ft, cT, A, fu, fv, bq int32
	var br, cU, cV, cW, cX, Z, aj, cY, cZ, l, c0, c1, c2, c3, c4, fw int32
	var fx, c5, c6, c7, aI, fy, c8, fz, aJ, bs, aK, aL, c9, g, aM, ak int32
	var r, B, fA, fB, da, fC, bt, db, bu, dc, bv, dd, bw, de, df, fD int32
	var fE, fF, dg, dh, h, aN, di, dj, bx, fG, dk, fH, fI, fJ, fK, fL int32
	var fM, fN, fO, fP, fQ, fR, aO, dl, T, dm, fS, fT, C, dn, do, dp int32
	var aP, dq, fU, fV, dr, ds, d, fW, by, fX, dt, fY, fZ, f0, f1, f2 int32
	var f3, f4, f5, f6, f7, f8, aQ, U, f9, ga, D, du, dv, dw, dx, aR int32
	var dy, gb, gc, dz, dA, gd, bz, ge, dB, gf, gg, gh, gi, gj, gk, gl int32
	var gm, gn, gp, gq, aS, V, gr, gs, E, dC, dD, dE, aT, dF, gt, gu int32
	var dG, dH, dI, aU, gv, aV, dJ, dK, gw, gx, gy, al, dL, gz, aW, dM int32
	var gA, gB, gC, gD, aa, aX, dN, dO, aY, aZ, a0, dP, t, F, G, H int32
	var I, dQ, dR, ab, ac, ad, ae, dS, dT, am, an, ao, J, K, L, dU int32
	var dV, u, v, dW, a1, a2, dX, N, O, P, dY, dZ, d0, d1, j, Q int32
	var a3, d2, d3, a4, d4, d5, a5, d6, d7, a6, d8, d9, a7, ea, eb, ap int32
	var aq int32
	var ec, gE, gF, gG int64
	_ = ey
	bA = 0
	ed = m.G0
	b = ed - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bA
	ec = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ec
	a8 = m.G1
	gE = *(*int64)(unsafe.Add(a, uint32(a8)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(a8)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(a8)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gG
	if l3 == bA {
		goto J
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a9 <= -1 {
		goto c
	}
	if a9 == 0 {
		goto J
	}
	if l2 != 0 {
		goto K
	}
	bB = 0
	ee = m.G1
	ef = Fn3980(m, l3, l1+l2<<2, b+32, b+64, bB, a9, ee+8110)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ef < bB {
		goto ay
	}
	if W != 0 {
		ba = W
		goto az
	}
	eg = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < bC {
		goto aA
	}
	eh = m.G5
	*(*int32)(unsafe.Add(a, uint32(eh))) = bC + 1
aA:
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bD
	ba = bD
az:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bE != 0 {
		bb = bE
		goto aB
	}
	ei = m.G5
	bF = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < bF {
		goto aC
	}
	ej = m.G5
	*(*int32)(unsafe.Add(a, uint32(ej))) = bF + 1
aC:
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bG
	bb = bG
aB:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bH != 0 {
		bc = bH
		goto aD
	}
	ek = m.G5
	bI = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < bI {
		goto aE
	}
	el = m.G5
	*(*int32)(unsafe.Add(a, uint32(el))) = bI + 1
aE:
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bJ
	bc = bJ
aD:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bK != 0 {
		bd = bK
		goto aF
	}
	em = m.G5
	bL = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < bL {
		goto aG
	}
	en = m.G5
	*(*int32)(unsafe.Add(a, uint32(en))) = bL + 1
aG:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bM
	bd = bM
aF:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bN != 0 {
		aw = bN
		ax = ba
		n = bb
		o = bc
		p = bd
		goto L
	}
	eo = m.G5
	bO = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < bO {
		goto aH
	}
	ep = m.G5
	*(*int32)(unsafe.Add(a, uint32(ep))) = bO + 1
aH:
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bP
	aw = bP
	ax = ba
	n = bb
	o = bc
	p = bd
L:
	b5 = 0
	c = m.Env.PyList_New(m, b5)
	a = m.M
	if c != 0 {
		goto aI
	}
	b6 = m.G1
	Fn3940(m, b6+8098, 212, b6+3124)
	a = m.M
	j = b
	Q = 0
e:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+64))
	if a3 == 0 {
		goto q
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < d2 {
		goto q
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = d3
	if d3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
q:
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+68))
	if a4 == 0 {
		goto r
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < d4 {
		goto r
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = d5
	if d5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
r:
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+72))
	if a5 == 0 {
		goto s
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < d6 {
		goto s
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = d7
	if d7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
s:
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+76))
	if a6 == 0 {
		goto t
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < d8 {
		goto t
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = d9
	if d9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
t:
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+80))
	if a7 == 0 {
		ap = j
		aq = Q
		goto f
	}
	ea = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ea {
		ap = j
		aq = Q
		goto f
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = eb
	if eb != 0 {
		ap = j
		aq = Q
		goto f
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	ap = j
	aq = Q
f:
	m.G0 = ap + 96
	return aq
c:
	as = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if as == 0 {
		goto u
	}
	bW = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bW {
		goto u
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = bX
	if bX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
u:
	at = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if at == 0 {
		goto v
	}
	bY = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bY {
		goto v
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = bZ
	if bZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
v:
	au = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if au == 0 {
		goto w
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < b0 {
		goto w
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = b1
	if b1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
w:
	av = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if av == 0 {
		goto x
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < b2 {
		goto x
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = b3
	if b3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
x:
	b4 = m.G1
	Fn3940(m, b4+8098, 165, b4+3124)
	a = m.M
	ap = b
	aq = 0
	goto f
ay:
	if W == 0 {
		goto c
	}
	bU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bU {
		goto c
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bV
	if bV != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto c
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ar + 8110
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar + 24961
	ew = m.G10
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_Format(m, ex, ar+94797, b)
	a = m.M
	goto c
J:
	if l2 != 0 {
		goto K
	}
	eq = m.G5
	s = *(*int32)(unsafe.Add(a, uint32(eq)))
	if s < 1073741824 {
		goto aJ
	}
	er = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = er
aK:
	es = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = es
aL:
	et = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = et
aM:
	eu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eu
M:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	aw = X
	ax = X
	n = X
	o = X
	p = X
	goto L
aN:
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = s + 4
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bT
	if 1073741819 < s {
		goto M
	}
	ev = m.G5
	*(*int32)(unsafe.Add(a, uint32(ev))) = s + 5
	goto M
aO:
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = s + 3
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bS
	if s != 1073741821 {
		goto aN
	}
	goto aM
aP:
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = s + 2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bR
	if s < 1073741822 {
		goto aO
	}
	goto aL
aJ:
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bQ))) = s + 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bQ
	if s != 1073741823 {
		goto aP
	}
	goto aK
aI:
	ez = m.G5
	if aw == ez {
		i = b5
		goto g
	}
	b7 = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[21])))
	be = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[22])))
	eB = *(*int32)(unsafe.Add(a, uint32(be)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, eA, be, eB)
	a = m.M
	if af == 0 {
		goto aQ
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b8 {
		w = af
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = b8 + 1
	w = af
N:
	eF = *(*int32)(unsafe.Add(a, uint32(w)+4))
	eG = m.G21
	if eF == eG {
		goto aR
	}
	cf = b + 36
	ag = w
	Y = 0
	cg = -2147483647
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y
	k = Fn3939(m, ag, cf, cg)
	a = m.M
	if Y == 0 {
		goto y
	}
	ch = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ch {
		goto y
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ci
	if ci != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
y:
	cj = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cj {
		goto O
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ck
	if ck != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
O:
	if k == 0 {
		goto z
	}
	cl = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eH = m.G30
	if cl == eH {
		goto aT
	}
	eI = m.G31
	if cl != eI {
		goto aU
	}
aT:
	cm = *(*int32)(unsafe.Add(a, uint32(k)))
	if cm <= 1073741823 {
		goto aV
	}
	e = k
	aC = 0
	ah = 0
A:
	q = 0
	x = aC
B:
	if ah != 0 {
		goto aW
	}
	eL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eM = m.G30
	cs = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if eL != eM {
		goto aX
	}
	if cs <= x {
		goto h
	}
	eN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(eN+x<<2)))
	ct = *(*int32)(unsafe.Add(a, uint32(bj)))
	if ct < 1073741824 {
		bl = bj
		cv = ct
		goto P
	}
	bm = bj
Q:
	f = bm
	aD = x + 1
aY:
	if q == 0 {
		goto C
	}
	cA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cA {
		goto C
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cB
	if cB != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	bn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eR = m.G20
	if bn != eR {
		goto aZ
	}
	cC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cC {
		R = f
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cC + 1
	R = f
R:
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[23])))
	y = m.Env.PyUnicode_Concat(m, e4, R)
	a = m.M
	if y != 0 {
		goto a0
	}
	t = R
	F = 0
	G = f
	H = e
	I = 216
b:
	dQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dQ {
		goto S
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dR
	if dR != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
S:
	if F == 0 {
		am = G
		an = H
		ao = I
		goto D
	}
	ab = F
	ac = G
	ad = H
	ae = I
E:
	dS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dS {
		am = ac
		an = ad
		ao = ae
		goto D
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dT
	if dT != 0 {
		am = ac
		an = ad
		ao = ae
		goto D
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	am = ac
	an = ad
	ao = ae
D:
	if an == 0 {
		u = am
		v = ao
		goto a
	}
	J = am
	K = an
	L = ao
d:
	dU = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dU {
		u = J
		v = L
		goto a
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dV
	if dV != 0 {
		u = J
		v = L
		goto a
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	u = J
	v = L
a:
	dW = m.G1
	Fn3940(m, dW+8098, v, dW+3124)
	a = m.M
	N = b
	O = 0
	P = u
i:
	dY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dY {
		goto T
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dZ
	if dZ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	if P == 0 {
		j = N
		Q = O
		goto e
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d0 {
		j = N
		Q = O
		goto e
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d1
	if d1 != 0 {
		j = N
		Q = O
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	j = N
	Q = O
	goto e
j:
	dX = m.G1
	Fn3940(m, dX+8098, a1, dX+3124)
	a = m.M
	N = b
	O = 0
	P = a2
	goto i
z:
	a1 = 215
	a2 = 0
	goto j
k:
	dP = 0
	t = aY
	F = dP
	G = aZ
	H = dP
	I = a0
	goto b
g:
	e7 = m.G5
	if n == e7 {
		goto l
	}
	bo = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e8 = m.G20
	if bo != e8 {
		goto a1
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cJ {
		S = n
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cJ + 1
	S = n
U:
	fk = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[24])))
	z = m.Env.PyUnicode_Concat(m, fl, S)
	a = m.M
	if z != 0 {
		goto a2
	}
	J = i
	K = S
	L = 219
	goto d
aQ:
	b9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b9 == 0 {
		goto a3
	}
	eC = m.G15
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_GivenExceptionMatches(m, b9, eD)
	a = m.M
	if eE == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	ca = Fn3942(m, be)
	a = m.M
	if ca == 0 {
		goto z
	}
	w = ca
	goto N
aR:
	bf = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cb {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cb + 1
a4:
	cc = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cc {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cc + 1
a5:
	cd = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cd {
		goto V
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ce
	if ce != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
V:
	cf = b + 32
	ag = bf
	Y = bg
	cg = 2
	goto aS
W:
	if 1073741823 < bi {
		e = az
		aC = aA
		ah = aB
		goto A
	}
	cr = bi + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cr
	if cr != 0 {
		e = az
		aC = aA
		ah = aB
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = az
	aC = aA
	ah = aB
	goto A
aU:
	cp = 215
	bh = 0
	ay = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if ay == bh {
		aY = k
		aZ = bh
		a0 = cp
		goto k
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(eJ)+112))
	if cq != 0 {
		goto a6
	}
	t = k
	F = 0
	G = bh
	H = ay
	I = cp
	goto b
aV:
	cn = cm + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = cn
	co = 0
	bi = cn
	az = k
	aA = co
	aB = co
	goto W
a6:
	eK = *(*int32)(unsafe.Add(a, uint32(k)))
	bi = eK
	az = ay
	aA = -1
	aB = cq
	goto W
h:
	cy = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cy {
		i = q
		goto g
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cz
	if cz != 0 {
		i = q
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = q
	goto g
aW:
	cw = m.T0[ah].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if cw != 0 {
		f = cw
		aD = x
		goto aY
	}
	cx = m.Env.PyErr_Occurred(m)
	a = m.M
	if cx == 0 {
		goto h
	}
	eO = m.G25
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = Fn3991(m, cx, eP)
	a = m.M
	if eQ != 0 {
		goto a7
	}
	J = q
	K = e
	L = 215
	goto d
P:
	*(*int32)(unsafe.Add(a, uint32(bl))) = cv + 1
	bm = bl
	goto Q
aX:
	if cs <= x {
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e+16+x<<2)))
	cu = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cu {
		bm = bk
		goto Q
	}
	bl = bk
	cv = cu
	goto P
a7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
aZ:
	eS = m.G34
	if bn != eS {
		goto a8
	}
	eT = m.G34
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+44))
	eV = m.T0[eU].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	aE = eV
X:
	if aE != 0 {
		R = aE
		goto R
	}
	J = f
	K = e
	L = 216
	goto d
a8:
	eW = m.G33
	if bn == eW {
		eX = m.G33
		eY = *(*int32)(unsafe.Add(a, uint32(eX)+44))
		eZ = m.T0[eY].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		aE = eZ
		goto X
	}
	e0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[25])))
	e2 = m.Env.PyObject_Format(m, f, e1)
	a = m.M
	aE = e2
	goto X
a0:
	cD = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cD {
		goto Y
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cE
	if cE != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Y:
	cF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cF <= aF {
		goto Z
	}
	if aF <= cF>>1 {
		goto Z
	}
	cG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cG {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = cG + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aF + 1
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(e5+aF<<2))) = y
ba:
	cH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cH {
		q = f
		x = aD
		goto B
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cI
	if cI != 0 {
		q = f
		x = aD
		goto B
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	q = f
	x = aD
	goto B
Z:
	e6 = m.Env.PyList_Append(m, c, y)
	a = m.M
	if e6 != -1 {
		goto ba
	}
	ab = y
	ac = f
	ad = e
	ae = 216
	goto E
l:
	fo = m.G5
	if ax == fo {
		d = i
		goto m
	}
	cQ = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[21])))
	bp = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[22])))
	fq = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, fp, bp, fq)
	a = m.M
	if ai == 0 {
		goto bb
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cR {
		A = ai
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cR + 1
	A = ai
aa:
	fu = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fv = m.G21
	if fu == fv {
		goto bc
	}
	Z = 0
	aj = A
	cY = b + 36
	cZ = -2147483647
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z
	l = Fn3939(m, aj, cY, cZ)
	a = m.M
	if Z == 0 {
		goto F
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c0 {
		goto F
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c1
	if c1 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
F:
	c2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c2 {
		goto ab
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c3
	if c3 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ab:
	if l != 0 {
		goto be
	}
	u = i
	v = 222
	goto a
a1:
	e9 = m.G34
	if bo != e9 {
		goto bf
	}
	fa = m.G34
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+44))
	fc = m.T0[fb].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	aG = fc
ac:
	if aG != 0 {
		S = aG
		goto U
	}
	u = i
	v = 219
	goto a
bf:
	fd = m.G33
	if bo == fd {
		fe = m.G33
		ff = *(*int32)(unsafe.Add(a, uint32(fe)+44))
		fg = m.T0[ff].(func(*base.Module, int32) int32)(m, n)
		a = m.M
		aG = fg
		goto ac
	}
	fh = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[25])))
	fj = m.Env.PyObject_Format(m, n, fi)
	a = m.M
	aG = fj
	goto ac
a2:
	cK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cK {
		goto ad
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cL
	if cL != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ad:
	cM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cM <= aH {
		goto ae
	}
	if aH <= cM>>1 {
		goto ae
	}
	cN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cN {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cN + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aH + 1
	fm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(fm+aH<<2))) = z
bh:
	cO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cO {
		goto l
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cP
	if cP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto l
ae:
	fn = m.Env.PyList_Append(m, c, z)
	a = m.M
	if fn != -1 {
		goto bh
	}
	ab = z
	ac = i
	ad = 0
	ae = 219
	goto E
m:
	fW = m.G5
	if o == fW {
		goto n
	}
	by = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fX = m.G20
	if by != fX {
		goto bi
	}
	dt = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dt {
		U = o
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = dt + 1
	U = o
af:
	f9 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[26])))
	D = m.Env.PyUnicode_Concat(m, ga, U)
	a = m.M
	if D != 0 {
		goto bj
	}
	du = 0
	t = U
	F = du
	G = d
	H = du
	I = 226
	goto b
bb:
	cS = m.Env.PyErr_Occurred(m)
	a = m.M
	if cS == 0 {
		goto ag
	}
	fr = m.G15
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = m.Env.PyErr_GivenExceptionMatches(m, cS, fs)
	a = m.M
	if ft != 0 {
		goto bk
	}
	u = i
	v = 222
	goto a
ag:
	cT = Fn3942(m, bp)
	a = m.M
	if cT != 0 {
		A = cT
		goto aa
	}
	u = i
	v = 222
	goto a
bk:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
bc:
	bq = *(*int32)(unsafe.Add(a, uint32(A)+8))
	br = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cU {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cU + 1
bl:
	cV = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cV {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cV + 1
bm:
	cW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cW {
		goto ah
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cX
	if cX != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ah:
	Z = br
	aj = bq
	cY = b + 32
	cZ = 2
	goto bd
be:
	c4 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fw = m.G30
	if c4 == fw {
		goto bn
	}
	fx = m.G31
	if c4 != fx {
		goto bo
	}
bn:
	c5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if c5 <= 1073741823 {
		goto bp
	}
	g = l
	aM = 0
	ak = 0
G:
	r = i
	B = aM
H:
	if ak != 0 {
		goto bq
	}
	fA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fB = m.G30
	da = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fA != fB {
		goto br
	}
	if da <= B {
		goto o
	}
	fC = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(fC+B<<2)))
	db = *(*int32)(unsafe.Add(a, uint32(bt)))
	if db < 1073741824 {
		bv = bt
		dd = db
		goto ai
	}
	bw = bt
aj:
	h = bw
	aN = B + 1
bs:
	if r == 0 {
		goto I
	}
	di = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < di {
		goto I
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dj
	if dj != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
I:
	bx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fG = m.G20
	if bx != fG {
		goto bt
	}
	dk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dk {
		T = h
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dk + 1
	T = h
ak:
	dm = 223
	fS = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[27])))
	C = m.Env.PyUnicode_Concat(m, fT, T)
	a = m.M
	if C != 0 {
		goto bu
	}
	t = g
	F = T
	G = h
	H = 0
	I = dm
	goto b
al:
	if 1073741823 < bs {
		g = aJ
		aM = aK
		ak = aL
		goto G
	}
	c9 = bs + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c9
	if c9 != 0 {
		g = aJ
		aM = aK
		ak = aL
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	g = aJ
	aM = aK
	ak = aL
	goto G
bo:
	aI = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if aI != 0 {
		goto bv
	}
	ab = l
	ac = i
	ad = 0
	ae = 222
	goto E
bp:
	c6 = c5 + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = c6
	c7 = 0
	aJ = l
	bs = c6
	aK = c7
	aL = c7
	goto al
bv:
	fy = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(fy)+112))
	if c8 == 0 {
		t = aI
		F = l
		G = i
		H = 0
		I = 222
		goto b
	}
	fz = *(*int32)(unsafe.Add(a, uint32(l)))
	aJ = aI
	bs = fz
	aK = -1
	aL = c8
	goto al
o:
	dg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dg {
		d = r
		goto m
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dh
	if dh != 0 {
		d = r
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = r
	goto m
bq:
	de = m.T0[ak].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if de != 0 {
		h = de
		aN = B
		goto bs
	}
	df = m.Env.PyErr_Occurred(m)
	a = m.M
	if df == 0 {
		goto o
	}
	fD = m.G25
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = Fn3991(m, df, fE)
	a = m.M
	if fF != 0 {
		goto bw
	}
	aY = g
	aZ = r
	a0 = 222
	goto k
ai:
	*(*int32)(unsafe.Add(a, uint32(bv))) = dd + 1
	bw = bv
	goto aj
br:
	if da <= B {
		goto o
	}
	bu = *(*int32)(unsafe.Add(a, uint32(g+16+B<<2)))
	dc = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dc {
		bw = bu
		goto aj
	}
	bv = bu
	dd = dc
	goto ai
bw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
bt:
	fH = m.G34
	if bx != fH {
		goto bx
	}
	fI = m.G34
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+44))
	fK = m.T0[fJ].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	aO = fK
am:
	if aO != 0 {
		T = aO
		goto ak
	}
	dl = 0
	t = g
	F = dl
	G = h
	H = dl
	I = 223
	goto b
bx:
	fL = m.G33
	if bx == fL {
		fM = m.G33
		fN = *(*int32)(unsafe.Add(a, uint32(fM)+44))
		fO = m.T0[fN].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		aO = fO
		goto am
	}
	fP = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[25])))
	fR = m.Env.PyObject_Format(m, h, fQ)
	a = m.M
	aO = fR
	goto am
bu:
	dn = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dn {
		goto an
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = do
	if do != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
an:
	dp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dp <= aP {
		goto ao
	}
	if aP <= dp>>1 {
		goto ao
	}
	dq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dq {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = dq + 1
by:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aP + 1
	fU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(fU+aP<<2))) = C
bz:
	dr = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dr {
		r = h
		B = aN
		goto H
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ds
	if ds != 0 {
		r = h
		B = aN
		goto H
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	r = h
	B = aN
	goto H
ao:
	fV = m.Env.PyList_Append(m, c, C)
	a = m.M
	if fV != -1 {
		goto bz
	}
	t = g
	F = 0
	G = h
	H = C
	I = dm
	goto b
n:
	gd = m.G5
	if p == gd {
		goto p
	}
	bz = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ge = m.G20
	if bz != ge {
		goto bA
	}
	dB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dB {
		V = p
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = dB + 1
	V = p
ap:
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[28])))
	E = m.Env.PyUnicode_Concat(m, gs, V)
	a = m.M
	if E != 0 {
		goto bB
	}
	J = d
	K = V
	L = 229
	goto d
bi:
	fY = m.G34
	if by != fY {
		goto bC
	}
	fZ = m.G34
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+44))
	f1 = m.T0[f0].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	aQ = f1
aq:
	if aQ != 0 {
		U = aQ
		goto af
	}
	u = d
	v = 226
	goto a
bC:
	f2 = m.G33
	if by == f2 {
		f3 = m.G33
		f4 = *(*int32)(unsafe.Add(a, uint32(f3)+44))
		f5 = m.T0[f4].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		aQ = f5
		goto aq
	}
	f6 = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[25])))
	f8 = m.Env.PyObject_Format(m, o, f7)
	a = m.M
	aQ = f8
	goto aq
bj:
	dv = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dv {
		goto ar
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dw
	if dw != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ar:
	dx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dx <= aR {
		goto as
	}
	if aR <= dx>>1 {
		goto as
	}
	dy = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dy {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = dy + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aR + 1
	gb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gb+aR<<2))) = D
bE:
	dz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dz {
		goto n
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dA
	if dA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto n
as:
	gc = m.Env.PyList_Append(m, c, D)
	a = m.M
	if gc != -1 {
		goto bE
	}
	J = d
	K = D
	L = 226
	goto d
p:
	dI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gv = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[29])))
	if dI <= aU {
		goto at
	}
	if aU <= dI>>1 {
		goto at
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dJ {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = dJ + 1
bF:
	dK = aU + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dK
	gw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gw+aU<<2))) = aV
	al = dK
bG:
	dL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gz = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[29])))
	if dL <= al {
		goto au
	}
	if al <= dL>>1 {
		goto au
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dM {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = dM + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = al + 1
	gA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gA+al<<2))) = aW
bI:
	gC = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[30])))
	aa = m.Env.PyUnicode_Join(m, gD, c)
	a = m.M
	if aa != 0 {
		goto bJ
	}
	a1 = 233
	a2 = d
	goto j
bA:
	gf = m.G34
	if bz != gf {
		goto bK
	}
	gg = m.G34
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+44))
	gi = m.T0[gh].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	aS = gi
av:
	if aS != 0 {
		V = aS
		goto ap
	}
	u = d
	v = 229
	goto a
bK:
	gj = m.G33
	if bz == gj {
		gk = m.G33
		gl = *(*int32)(unsafe.Add(a, uint32(gk)+44))
		gm = m.T0[gl].(func(*base.Module, int32) int32)(m, p)
		a = m.M
		aS = gm
		goto av
	}
	gn = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[25])))
	gq = m.Env.PyObject_Format(m, p, gp)
	a = m.M
	aS = gq
	goto av
bB:
	dC = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dC {
		goto aw
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dD
	if dD != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aw:
	dE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dE <= aT {
		goto ax
	}
	if aT <= dE>>1 {
		goto ax
	}
	dF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dF {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = dF + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aT + 1
	gt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gt+aT<<2))) = E
bM:
	dG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dG {
		goto p
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dH
	if dH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto p
ax:
	gu = m.Env.PyList_Append(m, c, E)
	a = m.M
	if gu != -1 {
		goto bM
	}
	aY = E
	aZ = d
	a0 = 229
	goto k
at:
	gx = m.Env.PyList_Append(m, c, aV)
	a = m.M
	if gx == -1 {
		a1 = 231
		a2 = d
		goto j
	}
	gy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	al = gy
	goto bG
au:
	gB = m.Env.PyList_Append(m, c, aW)
	a = m.M
	if gB != -1 {
		goto bI
	}
	a1 = 232
	a2 = d
	goto j
bJ:
	aX = m.Env.PyUnicode_AsUTF8String(m, aa)
	a = m.M
	if aX == 0 {
		aY = aa
		aZ = d
		a0 = 233
		goto k
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dN {
		N = b
		O = aX
		P = d
		goto i
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dO
	if dO != 0 {
		N = b
		O = aX
		P = d
		goto i
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	N = b
	O = aX
	P = d
	goto i
}
func Fn4826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eQ, b, bF, eR, aF, bG, a7, bH, a8, bI, eS, eT, a9, bJ, ba, bK int32
	var aG, eU, eV, eW, eX, eY, bL, bb, bc, bM, eZ, bN, bO, bd, N, O int32
	var e0, e1, e2, e3, bP, e4, G, P, e5, e6, e7, bQ, bR, bS, e8, e9 int32
	var r, bT, bU, bV, bW, fa, fb, fc, bX, bY, aH, s, bZ, b0, b1, e int32
	var b2, b3, j, b4, be, fd, b5, ac, fe, f, b6, b7, ff, b8, fg, b9 int32
	var fh, fi, c, fj, ca, fk, cb, fl, fm, d, cc, cd, fn, fo, Q, bf int32
	var ce, cf, cg, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB int32
	var fC, fD, fE, fF, fG, ch, ci, fH, R, ad, cj, fI, fJ, ck, cl, cm int32
	var aI, fK, cn, co, i, aJ, bg, ae, h, l, p, fL, fM, cp, fN, bh int32
	var cq, bi, cr, bj, cs, bk, ct, cu, fO, fP, fQ, cv, cw, cx, fR, fS int32
	var af, ag, cy, cz, bl, bm, cA, cB, t, H, aK, aL, fT, fU, aM, cC int32
	var cD, cE, cF, cG, cH, cI, cJ, bn, fV, cK, cL, ah, fW, ai, cM, cN int32
	var fX, fY, aj, ak, cO, cP, bo, bp, cQ, cR, I, u, aN, aO, aP, cS int32
	var cT, cU, cV, cW, cX, cY, cZ, c0, fZ, f0, al, f1, f2, f3, n, c1 int32
	var c2, f4, f5, f6, c3, c4, c5, c6, c7, c8, c9, da, f7, f8, f9, ga int32
	var gb, bq, br, bs, g, aQ, db, dc, dd, gc, gd, am, an, de, df, bt int32
	var bu, dg, dh, J, v, aR, aS, ge, gf, aT, di, dj, dk, dl, dm, dn int32
	var do, dp, dq, bv, gg, bw, gh, ao, gi, ap, dr, ds, gj, gk, aq, ar int32
	var dt, du, bx, by, dv, dw, K, w, aU, aV, aW, dx, dy, dz, dA, dB int32
	var dC, dD, dE, dF, dG, gl, gm, as, at, dH, dI, bz, bA, dJ, dK, L int32
	var x, aX, aY, gn, gp, aZ, dL, dM, dN, dO, dP, dQ, dR, dS, gq, gr int32
	var S, bB, dT, dU, dV, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC int32
	var gD, gE, bC, dW, dX, gF, T, au, dY, dZ, d0, a0, d1, d2, d3, d4 int32
	var d5, y, o, z, A, k, B, C, D, E, F, d6, d7, d8, d9, bD int32
	var bE, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, a1, U, V int32
	var W, X, Y, Z, aa, ab, em, av, aw, ax, ay, az, aA, aB, aC, en int32
	var eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, q int32
	var a2, eD, eE, a3, eF, eG, aD, a4, gG, gH, gI, a5, eH, eI, a6, eJ int32
	var eK, eL, aE int32
	var gJ, gK, gL, eM, eN, gM, gN, eO, eP int64
	var gO, gP float64
	_, _, _, _, _, _ = eW, fB, fG, gb, gE, gI
	eQ = m.G0
	b = eQ - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	bF = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eR
	gJ = *(*int64)(unsafe.Add(a, uint32(bF)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gJ
	if l3 == 0 {
		goto M
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aF < 0 {
		goto g
	}
	if aF == 0 {
		goto M
	}
	bG = l1 + l2<<2
	switch l2 {
	case 0:
		goto av
	case 1:
		goto N
	case 2:
		goto aw
	default:
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aG + 14157
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aG + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aG + 24961
	eU = m.G10
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_Format(m, eV, aG+94797, b+64)
	a = m.M
h:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if a6 == 0 {
		goto l
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eJ {
		goto l
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eK
	if eK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
l:
	eL = m.G1
	Fn4721(m, eL+14149, 186, eL+3023)
	a = m.M
	aE = 0
i:
	m.G0 = b + 144
	return aE
g:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a5 == 0 {
		goto h
	}
	eH = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eH {
		goto h
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eI
	if eI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	goto h
b:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 2
	a4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a4 + 14157
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a4 + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a4 + 24961
	gG = m.G10
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = m.Env.PyErr_Format(m, gH, a4+94797, b+96)
	a = m.M
	goto g
ay:
	aD = N + 2
	goto b
az:
	aD = N + 3
	goto b
j:
	e4 = m.G12
	G = *(*int32)(unsafe.Add(a, uint32(b)+120))
	P = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if e4 == P {
		goto O
	}
	e5 = m.G11
	if P == e5 {
		goto O
	}
	e6 = m.G5
	if P != e6 {
		goto aA
	}
O:
	e7 = m.G12
	bS = base.B2i32(P == e7)
aB:
	if bS != 0 {
		goto aC
	}
	e8 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[33])))
	r = m.Env.PyUnicode_Join(m, e9, G)
	a = m.M
	if r != 0 {
		goto aD
	}
	bT = 0
	bU = 188
aE:
	bV = 0
	ei = bV
	ej = bT
	ek = bU
	el = bV
aF:
	a1 = 0
	U = a1
	V = a1
	W = a1
	X = a1
	Y = ei
	Z = ej
	aa = ek
	ab = el
c:
	em = m.G1
	Fn4721(m, em+14149, aa, em+3023)
	a = m.M
	av = U
	aw = V
	ax = 0
	ay = W
	az = X
	aA = Y
	aB = Z
	aC = ab
aG:
	if aB == 0 {
		goto m
	}
	en = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < en {
		goto m
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eo
	if eo != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
m:
	if az == 0 {
		goto n
	}
	ep = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ep {
		goto n
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eq
	if eq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
n:
	if aC == 0 {
		goto o
	}
	er = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < er {
		goto o
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = es
	if es != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
o:
	if aA == 0 {
		goto p
	}
	et = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < et {
		goto p
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eu
	if eu != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
p:
	if av == 0 {
		goto q
	}
	ev = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ev {
		goto q
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ew
	if ew != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
q:
	if ay == 0 {
		goto r
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ex {
		goto r
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ey
	if ey != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
r:
	if aw == 0 {
		q = ax
		goto d
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ez {
		q = ax
		goto d
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eA
	if eA != 0 {
		q = ax
		goto d
	}
	eB = aw
	eC = ax
aH:
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
	q = eC
d:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a2 == 0 {
		goto s
	}
	eD = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eD {
		goto s
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = eE
	if eE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
s:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if a3 == 0 {
		aE = q
		goto i
	}
	eF = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eF {
		aE = q
		goto i
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eG
	if eG != 0 {
		aE = q
		goto i
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	aE = q
	goto i
P:
	bL = (2 - l2) & 3
	if bL == 0 {
		bd = l2
		goto aI
	}
	bb = l2
	bc = b + 120 + l2<<2
	bM = bL
aJ:
	eZ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if eZ == 0 {
		aD = bb
		goto b
	}
	bN = bb + 1
	bO = bM + -1
	if bO != 0 {
		bb = bN
		bc = bc + 4
		bM = bO
		goto aJ
	}
	bd = bN
aI:
	if uint32(l2+1) < 3 {
		goto j
	}
	N = bd
	O = b + 120 + bd<<2
aK:
	e0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if e0 == 0 {
		aD = N
		goto b
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if e1 != 0 {
		goto aL
	}
	aD = N + 1
	goto b
av:
	eX = m.G1
	eY = Fn4796(m, l3, bG, b+128, b+120, l2, aF, eX+14157)
	a = m.M
	if eY < 0 {
		goto g
	}
	goto P
M:
	if l2 != 2 {
		goto ax
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bJ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < bJ {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = bJ + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bK {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = bK + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ba
	goto j
N:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bI {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bI + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a8
	eS = m.G1
	eT = Fn4796(m, l3, bG, b+128, b+120, l2, aF, eS+14157)
	a = m.M
	if eT < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto P
aw:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bH {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bH + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a7
	goto N
aL:
	e2 = *(*int32)(unsafe.Add(a, uint32(O+8)))
	if e2 == 0 {
		goto ay
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(O+12)))
	if e3 == 0 {
		goto az
	}
	bP = N + 4
	if bP != 2 {
		N = bP
		O = O + 16
		goto aK
	}
	goto j
Q:
	ei = b1
	ej = eg
	ek = eh
	el = 0
	goto aF
R:
	eg = e
	eh = 190
	goto Q
S:
	U = eb
	V = ec
	W = 0
	X = j
	Y = ed
	Z = e
	aa = ee
	ab = ef
	goto c
t:
	ea = 0
	eb = ea
	ec = ea
	ed = b1
	ee = bD
	ef = bE
	goto S
T:
	bD = 191
	bE = 0
	goto t
a:
	d6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d6 {
		goto U
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d7
	if d7 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
U:
	if k == 0 {
		goto u
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d8 {
		goto u
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d9
	if d9 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	U = y
	V = E
	W = F
	X = A
	Y = z
	Z = B
	aa = C
	ab = D
	goto c
aC:
	b1 = 0
	e = m.Env.PyObject_GetIter(m, P)
	a = m.M
	if e != 0 {
		goto aQ
	}
	eg = 0
	eh = 189
	goto Q
aD:
	bW = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fb
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = r
	fc = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bX = 7
	bY = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aH = Fn4821(m, b+128, fc+bX, bY<<25>>31+int32(uint32(bY)>>2)&bX)
	a = m.M
	if aH != 0 {
		goto aR
	}
	s = 0
	y = s
	o = r
	z = s
	A = s
	k = s
	B = s
	C = 188
	D = s
	E = s
	F = s
	goto a
aA:
	bQ = 0
	bR = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	if bQ <= bR {
		bS = bR
		goto aB
	}
	bT = bQ
	bU = 187
	goto aE
aR:
	bZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bZ {
		q = aH
		goto d
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b0
	if b0 != 0 {
		q = aH
		goto d
	}
	eB = r
	eC = aH
	goto aH
aQ:
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+112))
	if b3 == 0 {
		goto aS
	}
	j = m.T0[b3].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if j != 0 {
		goto aT
	}
	Fn4827(m)
	a = m.M
	goto R
V:
	d4 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < d4 {
		goto W
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = d5
	if d5 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
W:
	U = d
	V = 0
	W = d3
	X = d1
	Y = d0
	Z = e
	aa = d2
	ab = f
	goto c
v:
	cj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fI = m.G30
	if cj == fI {
		goto aU
	}
	fJ = m.G31
	if cj != fJ {
		goto aV
	}
aU:
	ck = 0
	cl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cl {
		i = e
		aJ = ck
		bg = ck
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cl + 1
	cm = 0
	i = e
	aJ = cm
	bg = cm
X:
	ae = b + 132
	h = ad
	l = j
	p = bg
w:
	if aJ != 0 {
		goto aW
	}
	fL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fM = m.G30
	cp = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if fL != fM {
		goto aX
	}
	if cp <= p {
		goto k
	}
	fN = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(fN+p<<2)))
	cq = *(*int32)(unsafe.Add(a, uint32(bh)))
	if cq < 1073741824 {
		bj = bh
		cs = cq
		goto Y
	}
	bk = bh
Z:
	g = bk
	aQ = p + 1
aY:
	db = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < db {
		goto aa
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dc
	if dc != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aa:
	dd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dd {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dd + 1
aZ:
	gc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gd = m.G21
	if gc == gd {
		goto a0
	}
	J = c
	v = 0
	aR = -2147483647
	aS = ae
x:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = v
	ge = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gf
	aT = Fn4720(m, J, aS, aR)
	a = m.M
	if v == 0 {
		goto y
	}
	di = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < di {
		goto y
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dj
	if dj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	dk = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dk {
		goto ab
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dl
	if dl != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ab:
	dm = 0
	if aT != 0 {
		goto a1
	}
	y = d
	o = i
	z = c
	A = g
	k = 0
	B = e
	C = 202
	D = f
	E = dm
	F = h
	goto a
e:
	if R != 0 {
		ad = R
		goto v
	}
	eb = d
	ec = 0
	ed = c
	ee = 193
	ef = f
	goto S
a2:
	ch = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if cf != 0 {
		goto a3
	}
	ci = ch
a4:
	fH = m.Env.PyLong_FromLong(m, ci+1)
	a = m.M
	R = fH
	goto e
ac:
	fC = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fC
	fD = m.G1
	fE = m.G10
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_Format(m, fF, fD+58379, b+16)
	a = m.M
	bD = 191
	bE = 0
	goto t
aS:
	fx = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = fx
	fy = m.G1
	fz = m.G10
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = m.Env.PyErr_Format(m, fA, fy+32630, b)
	a = m.M
	goto R
aT:
	b4 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	be = *(*int32)(unsafe.Add(a, uint32(b4)+56))
	if be == 0 {
		goto ac
	}
	fd = *(*int32)(unsafe.Add(a, uint32(be)+4))
	if fd == 0 {
		goto ac
	}
	b5 = m.G5
	ac = m.Env.PySlice_New(m, b5, j, b5)
	a = m.M
	if ac == 0 {
		goto T
	}
	fe = *(*int32)(unsafe.Add(a, uint32(be)+4))
	f = m.T0[fe].(func(*base.Module, int32, int32) int32)(m, G, ac)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b6 {
		goto ad
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b7
	if b7 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ad:
	if f == 0 {
		goto T
	}
	ff = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[37])))
	fg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(fg)+72))
	if b9 == 0 {
		goto a5
	}
	fh = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, f, b8)
	a = m.M
	c = fh
a6:
	if c != 0 {
		goto a7
	}
	bD = 192
	bE = f
	goto t
a5:
	fi = m.Env.PyObject_GetAttr(m, f, b8)
	a = m.M
	c = fi
	goto a6
a7:
	fj = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[38])))
	fk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(fk)+72))
	if cb == 0 {
		goto a8
	}
	fl = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, f, ca)
	a = m.M
	d = fl
a9:
	if d != 0 {
		goto ba
	}
	cc = 0
	d0 = cc
	a0 = c
	d1 = j
	d2 = 192
	d3 = cc
	goto V
a8:
	fm = m.Env.PyObject_GetAttr(m, f, ca)
	a = m.M
	d = fm
	goto a9
ba:
	cd = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fn = m.G34
	fo = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[39])))
	if cd != fn {
		goto bb
	}
	bf = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bf&1 == 0 {
		goto bc
	}
	ce = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ce {
		ad = Q
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ce + 1
	ad = Q
	goto v
bb:
	fu = m.G33
	if cd != fu {
		goto bd
	}
	gO = *(*float64)(unsafe.Add(a, uint32(j)+8))
	fv = m.Env.PyFloat_FromDouble(m, base.F64_add(gO, float64(1)))
	a = m.M
	R = fv
	goto e
bc:
	cf = bf & 2
	cg = int32(uint32(bf) >> 3)
	if cg == 1 {
		goto a2
	}
	if cg != 2 {
		goto be
	}
	gK = int64(*(*uint32)(unsafe.Add(a, uint32(j)+16)))
	gL = int64(*(*uint32)(unsafe.Add(a, uint32(j)+12)))
	eM = gK<<30 | gL
	if cf != 0 {
		goto bf
	}
	eN = eM
bg:
	fp = m.Env.PyLong_FromLongLong(m, eN+1)
	a = m.M
	R = fp
	goto e
be:
	fq = m.G34
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+48))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = m.T0[fs].(func(*base.Module, int32, int32) int32)(m, j, Q)
	a = m.M
	R = ft
	goto e
bf:
	eN = 0 - eM
	goto bg
bd:
	fw = m.Env.PyNumber_Add(m, j, Q)
	a = m.M
	R = fw
	goto e
a3:
	ci = 0 - ch
	goto a4
aV:
	aI = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if aI == 0 {
		U = d
		V = 0
		W = ad
		X = j
		Y = c
		Z = e
		aa = 194
		ab = f
		goto c
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(fK)+112))
	if cn != 0 {
		i = aI
		aJ = cn
		bg = -1
		goto X
	}
	co = 0
	y = d
	o = aI
	z = c
	A = j
	k = co
	B = e
	C = 194
	D = f
	E = co
	F = ad
	goto a
z:
	U = d
	V = br
	W = h
	X = l
	Y = c
	Z = e
	aa = bs
	ab = f
	goto c
A:
	av = d
	aw = al
	ax = c5
	ay = h
	az = l
	aA = c
	aB = e
	aC = f
	goto aG
B:
	d0 = c
	a0 = d
	d1 = l
	d2 = bq
	d3 = h
	goto V
ae:
	f7 = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f7
	f8 = m.G1
	f9 = m.G10
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = m.Env.PyErr_Format(m, ga, f8+58379, b+48)
	a = m.M
	bq = 207
	goto B
bh:
	c9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c9 {
		goto A
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = da
	if da != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto A
af:
	y = d
	o = c6
	z = c
	A = l
	k = 0
	B = e
	C = c7
	D = f
	E = c8
	F = h
	goto a
k:
	cv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cv {
		goto ag
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cw
	if cw != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ag:
	cx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cx {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cx + 1
bi:
	fR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fS = m.G21
	if fR == fS {
		goto bj
	}
	t = 0
	H = c
	aK = -2147483647
	aL = ae
C:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = t
	fT = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fU
	aM = Fn4720(m, H, aL, aK)
	a = m.M
	if t == 0 {
		goto D
	}
	cC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cC {
		goto D
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cD
	if cD != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	cE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cE {
		goto ah
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cF
	if cF != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ah:
	if aM != 0 {
		goto bk
	}
	br = 0
	bs = 206
	goto z
aW:
	ct = m.T0[aJ].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if ct != 0 {
		g = ct
		aQ = p
		goto aY
	}
	cu = m.Env.PyErr_Occurred(m)
	a = m.M
	if cu == 0 {
		goto k
	}
	fO = m.G25
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = Fn4742(m, cu, fP)
	a = m.M
	if fQ != 0 {
		goto bl
	}
	c6 = i
	c7 = 194
	c8 = 0
	goto af
Y:
	*(*int32)(unsafe.Add(a, uint32(bj))) = cs + 1
	bk = bj
	goto Z
aX:
	if cp <= p {
		goto k
	}
	bi = *(*int32)(unsafe.Add(a, uint32(i+16+p<<2)))
	cr = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cr {
		bk = bi
		goto Z
	}
	bj = bi
	cs = cr
	goto Y
bl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
bj:
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cy {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cy + 1
bm:
	cz = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cz {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cz + 1
bn:
	bl = 2
	bm = b + 128
	cA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cA {
		t = ag
		H = af
		aK = bl
		aL = bm
		goto C
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cB
	if cB != 0 {
		t = ag
		H = af
		aK = bl
		aL = bm
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	t = ag
	H = af
	aK = bl
	aL = bm
	goto C
bk:
	cG = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cG {
		goto ai
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = cH
	if cH != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ai:
	cI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cI {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cI + 1
bo:
	cJ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(cJ)+56))
	if bn == 0 {
		goto ae
	}
	fV = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	if fV == 0 {
		goto ae
	}
	cK = 207
	cL = m.G5
	ah = m.Env.PySlice_New(m, h, cL, cL)
	a = m.M
	if ah == 0 {
		bq = cK
		goto B
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	ai = m.T0[fW].(func(*base.Module, int32, int32) int32)(m, G, ah)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cM {
		goto aj
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cN
	if cN != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aj:
	if ai == 0 {
		bq = cK
		goto B
	}
	fX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fY = m.G21
	if fX == fY {
		goto bp
	}
	I = d
	u = 0
	aN = -2147483647
	aO = ae
E:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = u
	aP = Fn4720(m, I, aO, aN)
	a = m.M
	if u == 0 {
		goto F
	}
	cS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cS {
		goto F
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cT
	if cT != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	cU = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cU {
		goto ak
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cV
	if cV != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ak:
	cW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cW {
		goto al
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cX
	if cX != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
al:
	cY = 0
	if aP != 0 {
		goto bq
	}
	br = cY
	bs = 207
	goto z
bp:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cO {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cO + 1
br:
	cP = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cP {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cP + 1
bs:
	bo = 2
	bp = b + 128
	cQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cQ {
		I = aj
		u = ak
		aN = bo
		aO = bp
		goto E
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cR
	if cR != 0 {
		I = aj
		u = ak
		aN = bo
		aO = bp
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	I = aj
	u = ak
	aN = bo
	aO = bp
	goto E
bq:
	cZ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cZ {
		goto am
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = c0
	if c0 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
am:
	fZ = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[33])))
	al = m.Env.PyUnicode_Join(m, f0, f)
	a = m.M
	if al == 0 {
		br = cY
		bs = 208
		goto z
	}
	f1 = m.G5
	if al != f1 {
		n = al
		goto bt
	}
	f2 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[41])))
	n = f3
bt:
	c1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c1 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = c1 + 1
bu:
	c2 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = n
	f6 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c3 = 7
	c4 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	c5 = Fn4821(m, b+128, f6+c3, c4<<25>>31+int32(uint32(c4)>>2)&c3)
	a = m.M
	if c5 != 0 {
		goto bh
	}
	c6 = n
	c7 = 209
	c8 = al
	goto af
a0:
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	de = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < de {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = de + 1
bv:
	df = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < df {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = df + 1
bw:
	bt = 2
	bu = b + 128
	dg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dg {
		J = am
		v = an
		aR = bt
		aS = bu
		goto x
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dh
	if dh != 0 {
		J = am
		v = an
		aR = bt
		aS = bu
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	J = am
	v = an
	aR = bt
	aS = bu
	goto x
a1:
	dn = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dn {
		goto an
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = do
	if do != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
an:
	dp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dp {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dp + 1
bx:
	dq = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(dq)+56))
	if bv == 0 {
		goto ao
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	if gg == 0 {
		goto ao
	}
	bw = 203
	gh = m.G5
	ao = m.Env.PySlice_New(m, h, g, gh)
	a = m.M
	if ao == 0 {
		bC = bw
		goto G
	}
	gi = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	ap = m.T0[gi].(func(*base.Module, int32, int32) int32)(m, G, ao)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dr {
		goto ap
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ds
	if ds != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ap:
	if ap == 0 {
		bC = bw
		goto G
	}
	gj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gk = m.G21
	if gj == gk {
		goto by
	}
	K = d
	w = 0
	aU = -2147483647
	aV = ae
H:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = w
	aW = Fn4720(m, K, aV, aU)
	a = m.M
	if w == 0 {
		goto I
	}
	dx = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dx {
		goto I
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dy
	if dy != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
I:
	dz = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dz {
		goto aq
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dA
	if dA != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aq:
	dB = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dB {
		goto ar
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dC
	if dC != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ar:
	if aW != 0 {
		goto bz
	}
	dD = 0
	y = d
	o = i
	z = c
	A = g
	k = dD
	B = e
	C = bw
	D = f
	E = dD
	F = h
	goto a
J:
	dY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dY {
		h = au
		l = g
		p = aQ
		goto w
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dZ
	if dZ != 0 {
		h = au
		l = g
		p = aQ
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	h = au
	l = g
	p = aQ
	goto w
f:
	if T != 0 {
		au = T
		goto J
	}
	y = d
	o = i
	z = c
	A = g
	k = 0
	B = e
	C = 205
	D = f
	E = dP
	F = h
	goto a
bA:
	dW = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if dU != 0 {
		goto bB
	}
	dX = dW
bC:
	gF = m.Env.PyLong_FromLong(m, dX+1)
	a = m.M
	T = gF
	goto f
G:
	y = d
	o = i
	z = c
	A = g
	k = d
	B = e
	C = bC
	D = f
	E = dm
	F = h
	goto a
ao:
	gA = *(*int32)(unsafe.Add(a, uint32(dq)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gA
	gB = m.G1
	gC = m.G10
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_Format(m, gD, gB+58379, b+32)
	a = m.M
	bC = 203
	goto G
by:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dt {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = dt + 1
bD:
	du = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < du {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = du + 1
bE:
	bx = 2
	by = b + 128
	dv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dv {
		K = aq
		w = ar
		aU = bx
		aV = by
		goto H
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dw
	if dw != 0 {
		K = aq
		w = ar
		aU = bx
		aV = by
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	K = aq
	w = ar
	aU = bx
	aV = by
	goto H
bz:
	dE = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dE {
		goto as
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = dF
	if dF != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
as:
	dG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dG {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dG + 1
bF:
	gl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gm = m.G21
	if gl == gm {
		goto bG
	}
	L = c
	x = 0
	aX = -2147483647
	aY = ae
K:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = x
	gn = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gp
	aZ = Fn4720(m, L, aY, aX)
	a = m.M
	if x == 0 {
		goto L
	}
	dL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dL {
		goto L
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dM
	if dM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
L:
	dN = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dN {
		goto at
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dO
	if dO != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
at:
	dP = 0
	if aZ != 0 {
		goto bH
	}
	y = d
	o = i
	z = c
	A = g
	k = 0
	B = e
	C = 204
	D = f
	E = dP
	F = h
	goto a
bG:
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dH {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = dH + 1
bI:
	dI = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dI {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dI + 1
bJ:
	bz = 2
	bA = b + 128
	dJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dJ {
		L = as
		x = at
		aX = bz
		aY = bA
		goto K
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dK
	if dK != 0 {
		L = as
		x = at
		aX = bz
		aY = bA
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	L = as
	x = at
	aX = bz
	aY = bA
	goto K
bH:
	dQ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dQ {
		goto au
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dR
	if dR != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
au:
	dS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gq = m.G34
	gr = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[39])))
	if dS != gq {
		goto bK
	}
	bB = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bB&1 == 0 {
		goto bL
	}
	dT = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dT {
		au = S
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = dT + 1
	au = S
	goto J
bK:
	gx = m.G33
	if dS != gx {
		goto bM
	}
	gP = *(*float64)(unsafe.Add(a, uint32(g)+8))
	gy = m.Env.PyFloat_FromDouble(m, base.F64_add(gP, float64(1)))
	a = m.M
	T = gy
	goto f
bL:
	dU = bB & 2
	dV = int32(uint32(bB) >> 3)
	if dV == 1 {
		goto bA
	}
	if dV != 2 {
		goto bN
	}
	gM = int64(*(*uint32)(unsafe.Add(a, uint32(g)+16)))
	gN = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	eO = gM<<30 | gN
	if dU != 0 {
		goto bO
	}
	eP = eO
bP:
	gs = m.Env.PyLong_FromLongLong(m, eP+1)
	a = m.M
	T = gs
	goto f
bN:
	gt = m.G34
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+48))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = m.T0[gv].(func(*base.Module, int32, int32) int32)(m, g, S)
	a = m.M
	T = gw
	goto f
bO:
	eP = 0 - eO
	goto bP
bM:
	gz = m.Env.PyNumber_Add(m, g, S)
	a = m.M
	T = gz
	goto f
bB:
	dX = 0 - dW
	goto bC
}
func Fn4979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ck, fb, b, cl, aV, cm, br, cn, bs, co, bt, cp, fc, fd, bu, cq int32
	var bv, cr, bw, cs, aW, fe, ff, fg, fh, fi, ct, cu, bx, by, fj, bz int32
	var bA, I, J, fk, fl, fm, fn, cv, fo, g, k, cw, B, cx, fp, fq int32
	var fr, cy, fs, cz, bB, cA, ft, fu, K, bC, cB, cC, cD, fv, fw, fx int32
	var fy, fz, fA, fB, fC, fD, fE, fF, cE, fG, fH, w, fI, fJ, cF, cG int32
	var cH, cI, fK, L, cJ, z, fL, aX, bD, bE, cK, d, fM, fN, cL, cM int32
	var f, cN, cO, C, fO, fP, fQ, cP, fR, cQ, fS, fT, cR, D, i, N int32
	var cS, cT, cU, cV, bF, e, cW, cX, fU, bG, fV, Y, cY, cZ, fW, fX int32
	var fY, c0, x, fZ, f0, bH, bI, c1, c2, c3, c4, Z, O, c5, c6, h int32
	var c7, c8, c9, da, db, f1, f2, dc, dd, aY, de, f3, df, bJ, dg, dh int32
	var aa, f4, f5, f6, f7, bK, di, dj, dk, f8, f9, ga, aZ, dl, bL, dm int32
	var dn, bM, do, ab, ac, dp, dq, o, dr, ds, gb, bN, E, ad, dt, gc int32
	var gd, du, dv, dw, dx, dy, dz, j, c, ge, gf, dA, dB, F, dC, dD int32
	var dE, n, dF, gg, gh, P, bO, dG, dH, dI, gi, gj, gk, gl, gm, gn int32
	var gp, gq, dJ, dK, gr, Q, l, gs, gt, dL, gu, a0, bP, dM, dN, dO int32
	var dP, dQ, ae, dR, bQ, bR, bS, gv, gw, bT, dS, gx, gy, gz, gA, bU int32
	var dT, gB, gC, bV, G, dU, dV, dW, dX, gD, gE, gF, dY, bW, dZ, d0 int32
	var d1, d2, gG, gH, gI, gJ, gK, gL, d3, bX, d4, d5, gM, af, gN, bY int32
	var a1, d6, ag, d7, gO, gP, R, bZ, d8, d9, ea, gQ, gR, gS, gT, gU int32
	var gV, gW, gX, eb, ec, gY, S, b0, ed, ee, T, U, ah, ef, eg, eh int32
	var ei, ej, ek, el, gZ, em, en, g0, g1, g2, b1, b2, b3, eo, b4, V int32
	var b5, W, b6, b7, ai, a2, aj, ep, eq, y, g3, er, g4, g5, g6, b8 int32
	var es, g7, g8, et, a3, a4, X, a5, a6, a7, a8, a9, ba, bb, bc, eu int32
	var ev, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, ew, ex, au, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, ey, ez, bd, be, bf, bg, H int32
	var bh, bi, bj, eA, eB, p, q, r, s, t, u, v, eC, aM, aN, aO int32
	var aP, aQ, aR, aS, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO int32
	var A, bk, eP, eQ, bl, eR, eS, bm, eT, eU, aT, bn, g9, ha, hb, bo int32
	var eV, eW, bp, eX, eY, bq, eZ, e0, e1, aU int32
	var hc, hd, he, hf, e2, e3, hg, hh, e4, e5, hi, hj, e6, cj, e7, e8 int64
	var hk, hl, e9, fa int64
	var hm, hn, ho, hp float64
	_, _, _, _, _ = fg, f7, ga, g2, hb
	ck = 0
	fb = m.G0
	b = fb - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	cl = m.G1
	hc = *(*int64)(unsafe.Add(a, uint32(cl)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(cl)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hd
	if l3 == ck {
		goto J
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aV < 0 {
		goto g
	}
	if aV == 0 {
		goto J
	}
	cm = l1 + l2<<2
	switch l2 {
	case 0:
		goto aw
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		goto ax
	default:
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	aW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aW + 21587
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aW + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aW + 24961
	fe = m.G10
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.Env.PyErr_Format(m, ff, aW+94797, b+48)
	a = m.M
h:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bp == 0 {
		goto o
	}
	eX = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < eX {
		goto o
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = eY
	if eY != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
o:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bq == 0 {
		goto p
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < eZ {
		goto p
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = e0
	if e0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
p:
	e1 = m.G1
	Fn4859(m, e1+21577, 102, e1+1878)
	a = m.M
	aU = 0
i:
	m.G0 = b + 144
	return aU
g:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bo == 0 {
		goto h
	}
	eV = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < eV {
		goto h
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = eW
	if eW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	bn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bn + 21587
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bn + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bn + 24961
	g9 = m.G10
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = m.Env.PyErr_Format(m, ha, bn+94797, b+80)
	a = m.M
	goto g
az:
	aT = J + 2
	goto c
aA:
	aT = J + 3
	goto c
aB:
	aT = l2 + by
	goto c
j:
	fo = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(b)+120))
	k = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cw = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[45])))
	if k == cw {
		goto aC
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cx = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fp = m.G34
	if cx != fp {
		goto aD
	}
	fq = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bB = fq & 1
M:
	if bB == 0 {
		goto aE
	}
aC:
	cA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ft = m.G34
	fu = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[46])))
	if cA != ft {
		goto aF
	}
	bC = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bC&1 == 0 {
		goto aG
	}
	cB = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cB {
		a2 = K
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cB + 1
	a2 = K
N:
	aj = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if aj != 0 {
		goto aH
	}
	ep = a2
	eq = 120
aI:
	y = 0
	a3 = y
	a4 = y
	X = ep
	a5 = y
	a6 = y
	a7 = y
	a8 = y
	a9 = eq
	ba = y
	bb = y
	bc = y
q:
	eu = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eu {
		goto O
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ev
	if ev != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
O:
	b9 = a3
	ca = a4
	cb = a5
	cc = bc
	cd = a6
	ce = a7
	cf = a8
	cg = a9
	ch = ba
	ci = bb
aJ:
	if cb == 0 {
		au = b9
		av = ca
		aw = cc
		ax = cd
		ay = ce
		az = cf
		aA = cg
		aB = ch
		aC = ci
		goto r
	}
	ak = b9
	al = ca
	am = cb
	an = cc
	ao = cd
	ap = ce
	aq = cf
	ar = cg
	as = ch
	at = ci
P:
	ew = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ew {
		au = ak
		av = al
		aw = an
		ax = ao
		ay = ap
		az = aq
		aA = ar
		aB = as
		aC = at
		goto r
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ex
	if ex != 0 {
		au = ak
		av = al
		aw = an
		ax = ao
		ay = ap
		az = aq
		aA = ar
		aB = as
		aC = at
		goto r
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	au = ak
	av = al
	aw = an
	ax = ao
	ay = ap
	az = aq
	aA = ar
	aB = as
	aC = at
r:
	if au == 0 {
		bd = av
		be = aw
		bf = ax
		bg = ay
		H = az
		bh = aA
		bi = aB
		bj = aC
		goto s
	}
	aD = au
	aE = av
	aF = aw
	aG = ax
	aH = ay
	aI = az
	aJ = aA
	aK = aB
	aL = aC
Q:
	ey = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ey {
		bd = aE
		be = aF
		bf = aG
		bg = aH
		H = aI
		bh = aJ
		bi = aK
		bj = aL
		goto s
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ez
	if ez != 0 {
		bd = aE
		be = aF
		bf = aG
		bg = aH
		H = aI
		bh = aJ
		bi = aK
		bj = aL
		goto s
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	bd = aE
	be = aF
	bf = aG
	bg = aH
	H = aI
	bh = aJ
	bi = aK
	bj = aL
s:
	if H == 0 {
		goto t
	}
	eA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eA {
		goto t
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eB
	if eB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
t:
	p = bd
	q = bi
	r = be
	s = bf
	t = bg
	u = bh
	v = bj
a:
	eC = m.G1
	Fn4859(m, eC+21577, u, eC+1878)
	a = m.M
	aM = 0
	aN = p
	aO = q
	aP = r
	aQ = s
	aR = t
	aS = v
aK:
	if aN == 0 {
		goto u
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eD {
		goto u
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eE
	if eE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
u:
	if aR == 0 {
		goto v
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eF {
		goto v
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eG
	if eG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
v:
	if aS == 0 {
		goto w
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eH {
		goto w
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eI
	if eI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
w:
	if aQ == 0 {
		goto x
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eJ {
		goto x
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eK
	if eK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
x:
	if aO == 0 {
		goto y
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eL {
		goto y
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eM
	if eM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
y:
	if aP == 0 {
		A = aM
		goto k
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eN {
		A = aM
		goto k
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eO
	if eO != 0 {
		A = aM
		goto k
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	A = aM
k:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bk == 0 {
		goto z
	}
	eP = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eP {
		goto z
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = eQ
	if eQ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
z:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bl == 0 {
		goto A
	}
	eR = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < eR {
		goto A
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = eS
	if eS != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
A:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bm == 0 {
		aU = A
		goto i
	}
	eT = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < eT {
		aU = A
		goto i
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = eU
	if eU != 0 {
		aU = A
		goto i
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	aU = A
	goto i
R:
	ct = 3
	cu = l2 & ct
	if cu == ct {
		bA = l2
		goto aL
	}
	bx = b + 112 + l2<<2
	by = 0
aM:
	fj = *(*int32)(unsafe.Add(a, uint32(bx)))
	if fj == 0 {
		goto aB
	}
	bz = by + 1
	if cu^bz != 3 {
		bx = bx + 4
		by = bz
		goto aM
	}
	bA = l2 + bz
aL:
	if uint32(l2) < 3 {
		goto j
	}
	I = b + 112 + bA<<2
	J = bA
aN:
	fk = *(*int32)(unsafe.Add(a, uint32(I)))
	if fk == 0 {
		aT = J
		goto c
	}
	fl = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if fl != 0 {
		goto aO
	}
	aT = J + 1
	goto c
aw:
	fh = m.G1
	fi = Fn4959(m, l3, cm, b+128, b+112, l2, aV, fh+21587)
	a = m.M
	if fi < 0 {
		goto g
	}
	goto R
J:
	if l2 != 3 {
		goto ay
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l1)))
	cq = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cq {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cq + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cr {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cr + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cs {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cs + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bw
	goto j
K:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	cp = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cp {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cp + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bt
	fc = m.G1
	fd = Fn4959(m, l3, cm, b+128, b+112, l2, aV, fc+21587)
	a = m.M
	if fd < 0 {
		goto g
	}
	if 2 < uint32(l2) {
		goto j
	}
	goto R
L:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	co = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < co {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = co + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bs
	goto K
ax:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cn {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cn + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = br
	goto L
aO:
	fm = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if fm == 0 {
		goto az
	}
	fn = *(*int32)(unsafe.Add(a, uint32(I+12)))
	if fn == 0 {
		goto aA
	}
	cv = J + 4
	if cv != 3 {
		I = I + 16
		J = cv
		goto aN
	}
	goto j
aH:
	g3 = m.G11
	er = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741823 < er {
		goto aV
	}
	g4 = m.G11
	*(*int32)(unsafe.Add(a, uint32(g4))) = er + 1
aV:
	g5 = m.G11
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = g5
	g6 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[45])))
	es = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < es {
		et = b8
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = es + 1
	g7 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[45])))
	et = g8
aW:
	*(*int32)(unsafe.Add(a, uint32(aj)+24)) = a2
	*(*int32)(unsafe.Add(a, uint32(aj)+20)) = et
	A = aj
	goto k
B:
	ai = 0
	p = ai
	q = ai
	r = b6
	s = ai
	t = ai
	u = b7
	v = ai
	goto a
d:
	if W != 0 {
		a2 = W
		goto N
	}
	b6 = 0
	b7 = 120
	goto B
l:
	fM = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fN = m.G20
	if fM != fN {
		goto aX
	}
	cL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cL {
		f = B
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cL + 1
	f = B
S:
	cN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cN == -1 {
		goto C
	}
	cO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cO == -1 {
		goto C
	}
	C = m.Env.PyLong_FromSsize_t(m, cN-cO)
	a = m.M
	if C == 0 {
		goto C
	}
	fO = m.G5
	if d == fO {
		goto T
	}
	fP = m.G5
	if f == fP {
		goto T
	}
	fQ = m.G12
	if f == d {
		D = fQ
		goto D
	}
	cP = m.Env.PyUnicode_Compare(m, f, d)
	a = m.M
	if cP != -1 {
		goto U
	}
	fR = m.Env.PyErr_Occurred(m)
	a = m.M
	if fR == 0 {
		goto U
	}
aY:
	V = 0
	ak = V
	al = d
	am = C
	an = V
	ao = V
	ap = f
	aq = V
	ar = 125
	as = V
	at = V
	goto P
V:
	if 1073741823 < bE {
		d = aX
		goto l
	}
	cK = bE + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = cK
	if cK != 0 {
		d = aX
		goto l
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	d = aX
	goto l
E:
	cJ = m.Env.PyObject_Str(m, L)
	a = m.M
	if cJ != 0 {
		goto aZ
	}
	z = 0
	ak = z
	al = z
	am = L
	an = z
	ao = z
	ap = z
	aq = z
	ar = 124
	as = z
	at = z
	goto P
a0:
	cH = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if cC != 0 {
		goto a1
	}
	cI = 0 - cH
a2:
	fK = m.Env.PyLong_FromLong(m, cI+1)
	a = m.M
	W = fK
	goto d
aE:
	fD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fE = m.G34
	if fD != fE {
		goto a3
	}
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if fF&2 != 0 {
		goto a4
	}
	cE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cE {
		L = k
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cE + 1
	L = k
	goto E
aD:
	fr = m.G33
	if cx == fr {
		hm = *(*float64)(unsafe.Add(a, uint32(k)+8))
		bB = base.F64_eq(hm, float64(0))
		goto M
	}
	cy = 0
	fs = m.Env.PyObject_RichCompare(m, k, cw, int32(2))
	a = m.M
	cz = Fn4966(m, fs)
	a = m.M
	if cy <= cz {
		bB = cz
		goto M
	}
	b6 = cy
	b7 = 119
	goto B
aF:
	fA = m.G33
	if cA != fA {
		goto a5
	}
	hn = *(*float64)(unsafe.Add(a, uint32(g)+8))
	fB = m.Env.PyFloat_FromDouble(m, base.F64_sub(float64(1), hn))
	a = m.M
	W = fB
	goto d
aG:
	cC = bC & 2
	cD = int32(uint32(bC) >> 3)
	if cD == 1 {
		goto a0
	}
	if cD != 2 {
		goto a6
	}
	he = int64(*(*uint32)(unsafe.Add(a, uint32(g)+16)))
	hf = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	e2 = he<<30 | hf
	if cC != 0 {
		goto a7
	}
	e3 = 0 - e2
a8:
	fv = m.Env.PyLong_FromLongLong(m, e3+1)
	a = m.M
	W = fv
	goto d
a6:
	fw = m.G34
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+48))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+4))
	fz = m.T0[fy].(func(*base.Module, int32, int32) int32)(m, K, g)
	a = m.M
	W = fz
	goto d
a7:
	e3 = e2
	goto a8
a5:
	fC = m.Env.PyNumber_Subtract(m, K, g)
	a = m.M
	W = fC
	goto d
W:
	if w != 0 {
		goto a9
	}
	b6 = 0
	b7 = 124
	goto B
a3:
	fH = m.Env.PyNumber_Absolute(m, k)
	a = m.M
	w = fH
	goto W
a4:
	fG = Fn4961(m, k)
	a = m.M
	w = fG
	goto W
a9:
	fI = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fJ = m.G20
	if fI != fJ {
		L = w
		goto E
	}
	cF = *(*int32)(unsafe.Add(a, uint32(w)))
	if !(cF <= 1073741823) {
		d = w
		goto l
	}
	cG = cF + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = cG
	aX = w
	bD = w
	bE = cG
	goto V
a1:
	cI = cH
	goto a2
aZ:
	fL = *(*int32)(unsafe.Add(a, uint32(L)))
	aX = cJ
	bD = L
	bE = fL
	goto V
aX:
	cM = m.Env.PyObject_Str(m, B)
	a = m.M
	if cM != 0 {
		f = cM
		goto S
	}
	ep = d
	eq = 124
	goto aI
C:
	b5 = 0
	p = d
	q = b5
	r = 0
	s = b5
	t = f
	u = 125
	v = b5
	goto a
D:
	i = Fn4980(m, C, D)
	a = m.M
	if i != 0 {
		goto ba
	}
	N = 0
	a3 = N
	a4 = d
	X = D
	a5 = C
	a6 = N
	a7 = f
	a8 = N
	a9 = 125
	ba = N
	bb = N
	bc = N
	goto q
U:
	fS = m.G11
	fT = m.G12
	if cP < 1 {
		goto bb
	}
	cR = fS
bc:
	D = cR
	goto D
T:
	cQ = m.Env.PyObject_RichCompare(m, f, d, int32(1))
	a = m.M
	if cQ == 0 {
		goto aY
	}
	D = cQ
	goto D
bb:
	cR = fT
	goto bc
ba:
	cS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cS {
		goto X
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cT
	if cT != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
X:
	cU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cU {
		goto Y
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cV
	if cV != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Y:
	bF = 0
	e = Fn4981(m, i, g)
	a = m.M
	if e == 0 {
		cW = 0
		p = d
		q = cW
		r = bF
		s = cW
		t = f
		u = 129
		v = i
		goto a
	}
	cX = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[47])))
	bG = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[48])))
	fV = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, fU, bG, fV)
	a = m.M
	if Y == 0 {
		goto bd
	}
	cY = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cY {
		x = Y
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cY + 1
	x = Y
Z:
	fZ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	f0 = m.G21
	if fZ == f0 {
		goto be
	}
	Z = x
	O = 0
	c5 = b + 128 | 4
	c6 = -2147483645
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = O
	h = Fn4845(m, Z, c5, c6)
	a = m.M
	if O == 0 {
		goto F
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < c7 {
		goto F
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = c8
	if c8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
F:
	c9 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c9 {
		goto aa
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = da
	if da != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aa:
	if h != 0 {
		goto bg
	}
	b4 = 0
ab:
	p = d
	q = 0
	r = b4
	s = e
	t = f
	u = 130
	v = i
	goto a
bd:
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ == 0 {
		goto bh
	}
	fW = m.G15
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = m.Env.PyErr_GivenExceptionMatches(m, cZ, fX)
	a = m.M
	if fY == 0 {
		b4 = bF
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bh:
	c0 = Fn4855(m, bG)
	a = m.M
	if c0 == 0 {
		b4 = bF
		goto ab
	}
	x = c0
	goto Z
be:
	bH = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(x)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < c1 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = c1 + 1
bi:
	c2 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < c2 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = c2 + 1
bj:
	c3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c3 {
		goto ac
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c4
	if c4 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ac:
	Z = bH
	O = bI
	c5 = b + 128
	c6 = 4
	goto bf
bg:
	db = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f1 = m.G31
	if db == f1 {
		goto bk
	}
	f2 = m.G30
	if db != f2 {
		goto bl
	}
	dc = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dc != 2 {
		aa = dc
		goto ad
	}
	dd = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < de {
		df = dd
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = de + 1
	f3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	df = f3
bm:
	bJ = *(*int32)(unsafe.Add(a, uint32(df)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if dg <= 1073741823 {
		dn = aY
		bM = bJ
		do = dg
		goto ae
	}
	ab = aY
	ac = bJ
af:
	dp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dp {
		j = ab
		c = ac
		goto m
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dq
	if dq == 0 {
		dx = h
		dy = ab
		dz = ac
		goto ag
	}
	j = ab
	c = ac
m:
	ge = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gf = m.G20
	if ge != gf {
		goto bn
	}
	dA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dA {
		F = c
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dA + 1
	F = c
ah:
	dC = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if dC == -1 {
		ei = F
		goto ai
	}
	dD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dD {
		goto aj
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dE
	if dE != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aj:
	n = m.Env.PyLong_FromSsize_t(m, dC)
	a = m.M
	if n != 0 {
		goto bo
	}
	p = d
	q = j
	r = c
	s = e
	t = f
	u = 134
	v = i
	goto a
G:
	eo = 0
	aD = h
	aE = d
	aF = eo
	aG = e
	aH = f
	aI = eo
	aJ = b2
	aK = b3
	aL = i
	goto Q
ak:
	ek = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ek {
		goto al
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = el
	if el != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
al:
	gZ = Fn4858(m)
	a = m.M
	if gZ != 0 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ej
	em = m.G1
	if E != 0 {
		goto bq
	}
	en = 24961
br:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = em + en
	g0 = m.G24
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = m.Env.PyErr_Format(m, g1, em+48057, b+32)
	a = m.M
bp:
	b1 = 0
	b9 = b1
	ca = d
	cb = E
	cc = b1
	cd = e
	ce = f
	cf = b1
	cg = 130
	ch = 0
	ci = i
	goto aJ
ag:
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
	j = dy
	c = dz
	goto m
bs:
	dr = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dr {
		goto am
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ds
	if ds != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
am:
	gb = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(gb)+112))
	E = m.T0[bN].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if E != 0 {
		goto bt
	}
	ej = 0
	goto ak
an:
	b2 = 130
	b3 = 0
	goto G
bl:
	o = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if o != 0 {
		goto bs
	}
	goto an
ae:
	*(*int32)(unsafe.Add(a, uint32(bM))) = do + 1
	ab = dn
	ac = bM
	goto af
bu:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dl = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dl {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dl + 1
bv:
	bL = *(*int32)(unsafe.Add(a, uint32(h)+20))
	dm = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741824 <= dm {
		ab = aZ
		ac = bL
		goto af
	}
	dn = aZ
	bM = bL
	do = dm
	goto ae
ad:
	if aa < 3 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	f4 = m.G1
	f5 = m.G24
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = m.Env.PyErr_Format(m, f6, f4+94881, b)
	a = m.M
	goto an
bk:
	dh = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dh == 2 {
		goto bu
	}
	aa = dh
	goto ad
bw:
	bK = 0
	di = 130
	if aa < bK {
		b2 = di
		b3 = bK
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aa
	dj = m.G1
	if aa == 1 {
		goto bx
	}
	dk = 24961
by:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dj + dk
	f8 = m.G24
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = m.Env.PyErr_Format(m, f9, dj+48057, b+16)
	a = m.M
	b2 = di
	b3 = bK
	goto G
bx:
	dk = 95378
	goto by
bt:
	ad = m.T0[bN].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if ad == 0 {
		ej = 1
		goto ak
	}
	dt = 0
	gc = m.T0[bN].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	gd = Fn4853(m, gc, 2)
	a = m.M
	if !(dt <= gd) {
		du = 0
		a3 = du
		a4 = d
		X = ad
		a5 = E
		a6 = e
		a7 = f
		a8 = o
		a9 = 130
		ba = dt
		bb = i
		bc = du
		goto q
	}
	dv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dv {
		j = E
		c = ad
		goto m
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dw
	if dw != 0 {
		j = E
		c = ad
		goto m
	}
	dx = o
	dy = E
	dz = ad
	goto ag
bn:
	dB = m.Env.PyObject_Str(m, c)
	a = m.M
	if dB != 0 {
		F = dB
		goto ah
	}
	p = d
	q = j
	r = c
	s = e
	t = f
	u = 134
	v = i
	goto a
ai:
	aD = ei
	aE = d
	aF = c
	aG = e
	aH = f
	aI = 0
	aJ = 134
	aK = j
	aL = i
	goto Q
bo:
	dF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gg = m.G34
	gh = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[46])))
	if dF != gg {
		goto bz
	}
	bO = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bO&1 == 0 {
		goto bA
	}
	dG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dG {
		l = P
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = dG + 1
	l = P
ao:
	gs = m.G5
	if n != gs {
		goto bB
	}
	gt = m.G5
	if l != gt {
		goto ap
	}
	G = 1
b:
	dU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dU {
		goto aq
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dV
	if dV != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aq:
	dW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dW {
		goto ar
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dX
	if dX != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ar:
	if G == 0 {
		T = c
		U = e
		goto bC
	}
	gD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gE = m.G34
	gF = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[49])))
	if gD != gE {
		goto bD
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bW&1 == 0 {
		goto bE
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if dZ <= 1073741823 {
		goto bF
	}
	ag = c
H:
	d7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gO = m.G34
	gP = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[46])))
	if d7 != gO {
		goto bG
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bZ&1 == 0 {
		goto bH
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < d8 {
		b0 = R
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = d8 + 1
	b0 = R
as:
	ed = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ed {
		goto at
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ee
	if ee != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
at:
	T = ag
	U = b0
bC:
	ah = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if ah != 0 {
		goto bI
	}
	p = d
	q = j
	r = T
	s = U
	t = f
	u = 138
	v = i
	goto a
e:
	if Q == 0 {
		ei = n
		goto ai
	}
	l = Q
	goto ao
bJ:
	dJ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if dH != 0 {
		goto bK
	}
	dK = dJ
bL:
	gr = m.Env.PyLong_FromLong(m, dK+1)
	a = m.M
	Q = gr
	goto e
bz:
	gn = m.G33
	if dF != gn {
		goto bM
	}
	ho = *(*float64)(unsafe.Add(a, uint32(g)+8))
	gp = m.Env.PyFloat_FromDouble(m, base.F64_add(ho, float64(1)))
	a = m.M
	Q = gp
	goto e
bA:
	dH = bO & 2
	dI = int32(uint32(bO) >> 3)
	if dI == 1 {
		goto bJ
	}
	if dI != 2 {
		goto bN
	}
	hg = int64(*(*uint32)(unsafe.Add(a, uint32(g)+16)))
	hh = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	e4 = hg<<30 | hh
	if dH != 0 {
		goto bO
	}
	e5 = e4
bP:
	gi = m.Env.PyLong_FromLongLong(m, e5+1)
	a = m.M
	Q = gi
	goto e
bN:
	gj = m.G34
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+48))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = m.T0[gl].(func(*base.Module, int32, int32) int32)(m, g, P)
	a = m.M
	Q = gm
	goto e
bO:
	e5 = 0 - e4
	goto bP
bM:
	gq = m.Env.PyNumber_Add(m, g, P)
	a = m.M
	Q = gq
	goto e
bK:
	dK = 0 - dJ
	goto bL
I:
	G = base.B2i32(bV == 0)
	goto b
bQ:
	gB = *(*int32)(unsafe.Add(a, uint32(n)+12))
	gC = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bV = gB - gC
	goto I
au:
	dT = 0
	if dT <= bU {
		G = bU
		goto b
	}
	a3 = n
	a4 = d
	X = l
	a5 = 0
	a6 = e
	a7 = f
	a8 = dT
	a9 = 134
	ba = j
	bb = i
	bc = c
	goto q
ap:
	gz = m.Env.PyObject_RichCompare(m, n, l, int32(2))
	a = m.M
	gA = Fn4966(m, gz)
	a = m.M
	bU = gA
	goto au
bB:
	if n == l {
		G = 1
		goto b
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gu = m.G34
	if dL != gu {
		goto bR
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if a0 != bP {
		goto bS
	}
	ae = int32(uint32(a0) >> 3)
bT:
	if ae == 0 {
		G = 1
		goto b
	}
	if ae == 1 {
		goto bQ
	}
	dR = ae<<2 + 8
	bQ = ae
	bR = n + dR
	bS = l + dR
bU:
	gv = *(*int32)(unsafe.Add(a, uint32(bR)))
	gw = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = gv - gw
	if uint32(bQ) < 2 {
		bV = bT
		goto I
	}
	dS = -4
	if bT == 0 {
		bQ = bQ + -1
		bR = bR + dS
		bS = bS + dS
		goto bU
	}
	bV = bT
	goto I
bR:
	gx = m.G33
	if dL != gx {
		goto ap
	}
	gy = Fn4982(m, n, l)
	a = m.M
	bU = gy
	goto au
bS:
	dM = 3
	dN = a0 & dM
	if dN != bP&dM {
		G = 0
		goto b
	}
	dO = 0
	dP = 3
	dQ = int32(uint32(a0) >> (uint(dP) % 32))
	if base.B2i32(dQ-int32(uint32(bP)>>(uint(dP)%32)) != dO)&base.B2i32(dN != 1) != 0 {
		G = dO
		goto b
	}
	ae = dQ
	goto bT
av:
	if 1073741823 < bY {
		ag = a1
		goto H
	}
	d6 = bY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d6
	if d6 != 0 {
		ag = a1
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ag = a1
	goto H
n:
	if af != 0 {
		goto bV
	}
	p = d
	q = j
	r = c
	s = e
	t = f
	u = 135
	v = i
	goto a
bW:
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d1 != 0 {
		goto bX
	}
	bX = d3
bY:
	d4 = 10
	d5 = base.I32_div_s(bX, d4)
	gM = m.Env.PyLong_FromLong(m, d5-base.B2i32(bX < d5*d4))
	a = m.M
	af = gM
	goto n
bD:
	gL = m.Env.PyNumber_InPlaceFloorDivide(m, c, dY)
	a = m.M
	af = gL
	goto n
bE:
	d1 = bW & 2
	d2 = int32(uint32(bW) >> 3)
	if d2 == 1 {
		goto bW
	}
	if d2 != 2 {
		goto bZ
	}
	hi = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	hj = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	e6 = hi<<30 | hj
	if d1 != 0 {
		goto b0
	}
	cj = e6
b1:
	e7 = 10
	e8 = base.I64_div_s(cj, e7)
	gG = m.Env.PyLong_FromLongLong(m, e8-base.I64_extend_i32_u(base.B2i32(cj < e8*e7)))
	a = m.M
	af = gG
	goto n
bF:
	d0 = dZ + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = d0
	bY = d0
	a1 = c
	goto av
bZ:
	gH = m.G34
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+48))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+116))
	gK = m.T0[gJ].(func(*base.Module, int32, int32) int32)(m, c, dY)
	a = m.M
	af = gK
	goto n
b0:
	cj = 0 - e6
	goto b1
bX:
	bX = 0 - d3
	goto bY
bV:
	gN = *(*int32)(unsafe.Add(a, uint32(c)))
	bY = gN
	a1 = af
	goto av
f:
	if S != 0 {
		b0 = S
		goto as
	}
	p = d
	q = j
	r = ag
	s = e
	t = f
	u = 136
	v = i
	goto a
b2:
	eb = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if d9 != 0 {
		goto b3
	}
	ec = eb
b4:
	gY = m.Env.PyLong_FromLong(m, ec+1)
	a = m.M
	S = gY
	goto f
bG:
	gV = m.G33
	if d7 != gV {
		goto b5
	}
	hp = *(*float64)(unsafe.Add(a, uint32(e)+8))
	gW = m.Env.PyFloat_FromDouble(m, base.F64_add(hp, float64(1)))
	a = m.M
	S = gW
	goto f
bH:
	d9 = bZ & 2
	ea = int32(uint32(bZ) >> 3)
	if ea == 1 {
		goto b2
	}
	if ea != 2 {
		goto b6
	}
	hk = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	hl = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	e9 = hk<<30 | hl
	if d9 != 0 {
		goto b7
	}
	fa = e9
b8:
	gQ = m.Env.PyLong_FromLongLong(m, fa+1)
	a = m.M
	S = gQ
	goto f
b6:
	gR = m.G34
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+48))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.T0[gT].(func(*base.Module, int32, int32) int32)(m, e, R)
	a = m.M
	S = gU
	goto f
b7:
	fa = 0 - e9
	goto b8
b5:
	gX = m.Env.PyNumber_InPlaceAdd(m, e, R)
	a = m.M
	S = gX
	goto f
b3:
	ec = 0 - eb
	goto b4
bI:
	ef = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ef {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ef + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = j
	eg = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eg {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = eg + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(ah)+20)) = T
	eh = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eh {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = eh + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(ah)+24)) = U
	aM = ah
	aN = d
	aO = j
	aP = T
	aQ = U
	aR = f
	aS = i
	goto aK
bq:
	en = 95378
	goto br
}
func Fn5373(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fd, b, ch, fe, aQ, ci, bo, cj, bp, ck, bq, ff, fg, br, cl, bs int32
	var cm, aR, fh, fi, fj, bt, fk, fl, cn, bu, bv, co, fm, cp, cq, bw int32
	var H, I, fn, fo, fp, fq, cr, h, fr, fs, cs, ft, fu, aS, fv, fw int32
	var W, bx, ct, cu, e, cv, cw, cx, J, fx, fy, X, K, cy, cz, fz int32
	var fA, Y, cA, cB, aT, by, cC, cD, cE, fB, fC, cF, cG, aU, cH, fD int32
	var bz, aV, cI, fE, bA, aW, cJ, fF, cK, aX, cL, cM, Z, fG, fH, fI int32
	var fJ, cN, cO, cP, fK, fL, fM, aY, cQ, aZ, cR, a0, cS, a1, cT, j int32
	var fN, fO, aa, ab, bB, fP, cU, ac, fQ, a2, fR, bC, cV, fS, fT, bD int32
	var cW, cX, a3, a4, ad, ae, cY, cZ, fU, fV, fW, fX, fY, c0, l, i int32
	var c1, c, k, f, d, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, bE int32
	var f9, ga, c2, gb, gc, af, ag, c3, c4, c5, gd, ge, gf, gg, c6, c7 int32
	var c8, L, c9, gh, bF, gi, ah, da, db, gj, gk, gl, dc, N, dd, de int32
	var df, dg, bG, gm, gn, dh, gp, gq, ai, aj, di, dj, dk, dl, dm, dn int32
	var gr, bH, gs, ak, do, dp, gt, gu, gv, dq, r, gw, gx, bI, bJ, dr int32
	var ds, dt, du, al, dv, dw, O, g, dx, dy, dz, dA, dB, gy, gz, dC int32
	var dD, a5, dE, gA, dF, bK, dG, dH, am, gB, gC, gD, gE, bL, dI, dJ int32
	var dK, gF, gG, gH, a6, dL, bM, dM, dN, dO, bN, an, ao, dP, dQ, n int32
	var dR, dS, gI, bO, w, ap, dT, gJ, gK, dU, dV, dW, dX, dY, o, p int32
	var gL, gM, dZ, d0, d1, gN, a7, bP, d2, s, gO, gP, a8, gQ, d3, gR int32
	var d4, gS, gT, gU, a9, d5, d6, d7, t, gV, gW, d8, gX, d9, gY, ea int32
	var gZ, q, g0, eb, g1, ec, g2, g3, ed, g4, ee, g5, ef, g6, g7, eg int32
	var g8, eh, g9, ei, ha, hb, ej, hc, ek, hd, el, he, hf, em, hg, en int32
	var hh, eo, hi, hj, ep, hk, eq, hl, er, hm, hn, es, et, eu, ev, ew int32
	var y, z, ex, ey, ez, eA, eB, ho, eC, eD, hp, hq, hr, bQ, bR, eE int32
	var bS, A, B, P, Q, R, S, T, U, eF, eG, bT, bU, bV, bW, bX int32
	var aq, bY, bZ, b0, b1, eH, eI, b2, b3, b4, b5, b6, b7, b8, b9, ca int32
	var ba, bb, bc, bd, be, bf, bg, bh, bi, eJ, eK, ar, as, at, au, av int32
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, eL, eM, C, D, E int32
	var F, u, v, V, eN, eO, eP, eQ, eR, G, cb, aH, cc, cd, ce, cf int32
	var cg, eS, eT, aI, aJ, aK, aL, aM, aN, eU, eV, eW, eX, eY, eZ, e0 int32
	var e1, e2, e3, x, bj, e4, e5, bk, e6, e7, aO, bl, hs, ht, hu, bm int32
	var e8, e9, bn, fa, fb, fc, aP int32
	var hv int64
	_, _, _, _, _, _, _, _ = fj, fJ, fM, fY, gE, gH, hr, hu
	fd = m.G0
	b = fd - 176
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 0
	ch = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fe
	hv = *(*int64)(unsafe.Add(a, uint32(ch)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hv
	if l3 == 0 {
		goto H
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aQ < 0 {
		goto i
	}
	if aQ == 0 {
		goto H
	}
	ci = l1 + l2<<2
	switch l2 {
	case 0:
		goto ar
	case 1:
		goto I
	case 2:
		goto as
	default:
	}
at:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 2
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aR + 82996
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aR + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aR + 24961
	fh = m.G10
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = m.Env.PyErr_Format(m, fi, aR+94797, b+96)
	a = m.M
j:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bn == 0 {
		goto p
	}
	fa = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fa {
		goto p
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fb
	if fb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
p:
	fc = m.G1
	Fn5134(m, fc+82978, 404, fc+2003)
	a = m.M
	aP = 0
k:
	m.G0 = b + 176
	return aP
i:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bm == 0 {
		goto j
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < e8 {
		goto j
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = e9
	if e9 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	goto j
f:
	*(*int32)(unsafe.Add(a, uint32(b+144))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 2
	bl = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bl + 82996
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bl + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bl + 24961
	hs = m.G10
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = m.Env.PyErr_Format(m, ht, bl+94797, b+128)
	a = m.M
	goto i
au:
	aO = H + 2
	goto f
av:
	aO = H + 3
	goto f
l:
	h = *(*int32)(unsafe.Add(a, uint32(b)+172))
	fr = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(fr)+87)))
	if fs&4 != 0 {
		goto aw
	}
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cs
	ft = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fu
	aS = 406
	fv = m.G10
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	W = Fn5122(m, fw, b+156, -2147483647)
	a = m.M
	if W == cs {
		i = aS
		goto a
	}
	bx = 0
	Fn5167(m, W, bx, bx, bx)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ct {
		i = aS
		goto a
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cu
	if cu != 0 {
		i = aS
		goto a
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	i = aS
a:
	c1 = m.G1
	Fn5134(m, c1+82978, i, c1+2003)
	a = m.M
	x = 0
m:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bj == 0 {
		goto q
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < e4 {
		goto q
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = e5
	if e5 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
q:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bk == 0 {
		aP = x
		goto k
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < e6 {
		aP = x
		goto k
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = e7
	if e7 != 0 {
		aP = x
		goto k
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	aP = x
	goto k
J:
	cn = (2 - l2) & 3
	if cn == 0 {
		bw = l2
		goto ax
	}
	bu = l2
	bv = b + 168 + l2<<2
	co = cn
ay:
	fm = *(*int32)(unsafe.Add(a, uint32(bv)))
	if fm == 0 {
		aO = bu
		goto f
	}
	cp = bu + 1
	cq = co + -1
	if cq != 0 {
		bu = cp
		bv = bv + 4
		co = cq
		goto ay
	}
	bw = cp
ax:
	if uint32(l2+1) < 3 {
		goto l
	}
	H = bw
	I = b + 168 + bw<<2
az:
	fn = *(*int32)(unsafe.Add(a, uint32(I)))
	if fn == 0 {
		aO = H
		goto f
	}
	fo = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if fo != 0 {
		goto aA
	}
	aO = H + 1
	goto f
ar:
	bt = 0
	fk = m.G1
	fl = Fn5294(m, l3, ci, b+152, bt, b+168, l2, aQ, fk+82996, bt)
	a = m.M
	if fl < bt {
		goto i
	}
	goto J
H:
	if l2 != 2 {
		goto at
	}
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	cl = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cl {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cl + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cm {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cm + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bs
	goto l
I:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	ck = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ck {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = ck + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bp
	bq = 0
	ff = m.G1
	fg = Fn5294(m, l3, ci, b+152, bq, b+168, l2, aQ, ff+82996, bq)
	a = m.M
	if fg < bq {
		goto i
	}
	if 1 < uint32(l2) {
		goto l
	}
	goto J
as:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cj {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cj + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bo
	goto I
aA:
	fp = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if fp == 0 {
		goto au
	}
	fq = *(*int32)(unsafe.Add(a, uint32(I+12)))
	if fq == 0 {
		goto av
	}
	cr = H + 4
	if cr != 2 {
		H = cr
		I = I + 16
		goto az
	}
	goto l
K:
	if aI == 0 {
		goto r
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eU {
		goto r
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eV
	if eV != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
r:
	if aK == 0 {
		goto s
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eW {
		goto s
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eX
	if eX != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
s:
	if aJ == 0 {
		goto t
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eY {
		goto t
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eZ
	if eZ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
t:
	if aL == 0 {
		goto u
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < e0 {
		goto u
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = e1
	if e1 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
u:
	if aM == 0 {
		x = aN
		goto m
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < e2 {
		x = aN
		goto m
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = e3
	if e3 != 0 {
		x = aN
		goto m
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	x = aN
	goto m
v:
	eS = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eS {
		goto L
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eT
	if eT != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
L:
	aI = cb
	aJ = cc
	aK = cd
	aL = ce
	aM = cg
	aN = cf
	goto K
b:
	if u == 0 {
		goto w
	}
	eN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eN {
		goto w
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eO
	if eO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
w:
	if v == 0 {
		goto x
	}
	eP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eP {
		goto x
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eQ
	if eQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
x:
	eR = m.G1
	Fn5134(m, eR+82978, V, eR+2003)
	a = m.M
	G = 0
	if D == G {
		aI = C
		aJ = E
		aK = F
		aL = G
		aM = G
		aN = G
		goto K
	}
	cb = C
	aH = D
	cc = E
	cd = F
	ce = G
	cf = G
	cg = G
	goto v
y:
	eL = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eL {
		C = az
		D = aA
		E = aB
		F = aC
		u = aD
		v = aE
		V = aG
		goto b
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eM
	if eM != 0 {
		C = az
		D = aA
		E = aB
		F = aC
		u = aD
		v = aE
		V = aG
		goto b
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	C = az
	D = aA
	E = aB
	F = aC
	u = aD
	v = aE
	V = aG
	goto b
n:
	if ax == 0 {
		C = ar
		D = as
		E = at
		F = au
		u = av
		v = aw
		V = ay
		goto b
	}
	az = ar
	aA = as
	aB = at
	aC = au
	aD = av
	aE = aw
	aF = ax
	aG = ay
	goto y
M:
	eJ = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eJ {
		ar = ba
		as = bb
		at = bc
		au = bd
		av = be
		aw = bf
		ax = bh
		ay = bi
		goto n
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = eK
	if eK != 0 {
		ar = ba
		as = bb
		at = bc
		au = bd
		av = be
		aw = bf
		ax = bh
		ay = bi
		goto n
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	ar = ba
	as = bb
	at = bc
	au = bd
	av = be
	aw = bf
	ax = bh
	ay = bi
	goto n
N:
	if b8 == 0 {
		ar = b2
		as = b3
		at = b4
		au = b5
		av = b6
		aw = b7
		ax = b9
		ay = ca
		goto n
	}
	ba = b2
	bb = b3
	bc = b4
	bd = b5
	be = b6
	bf = b7
	bg = b8
	bh = b9
	bi = ca
	goto M
z:
	eH = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eH {
		goto O
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eI
	if eI != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
O:
	b2 = bZ
	b3 = bT
	b4 = b1
	b5 = b0
	b6 = bU
	b7 = bX
	b8 = bV
	b9 = bY
	ca = bW
	goto N
g:
	fZ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+64))
	if f0 == 0 {
		goto A
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(f1)+87)))
	if f2&4 == 0 {
		goto A
	}
	f3 = m.G5
	if d == f3 {
		goto aF
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(f4)+87)))
	if f5&32 == 0 {
		goto A
	}
aF:
	f6 = m.G5
	if f == f6 {
		goto P
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(f7)+87)))
	if f8&32 != 0 {
		goto P
	}
A:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bE
	f9 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ga
	c2 = 413
	gb = m.G10
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	af = Fn5122(m, gc, b+156, -2147483647)
	a = m.M
	if af == bE {
		A = bE
		B = c2
		goto c
	}
	ag = 0
	Fn5167(m, af, ag, ag, ag)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < c3 {
		A = ag
		B = c2
		goto c
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = c4
	c5 = 413
	if c4 == 0 {
		dl = c5
		dm = af
		goto Q
	}
	A = ag
	B = c5
c:
	P = c
	Q = f
	R = d
	S = A
	T = B
	U = 0
h:
	eF = m.G1
	Fn5134(m, eF+82978, T, eF+2003)
	a = m.M
	cb = P
	aH = k
	cc = Q
	cd = R
	ce = S
	cf = 0
	cg = U
	goto v
aw:
	e = *(*int32)(unsafe.Add(a, uint32(b)+168))
	cv = m.Env.PyObject_Size(m, h)
	a = m.M
	if cv == 4 {
		goto aG
	}
	if cv != -1 {
		goto aH
	}
	i = 407
	goto a
aG:
	cE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fB = m.G31
	if cE == fB {
		goto aI
	}
	fC = m.G30
	if cE != fC {
		goto aJ
	}
	cF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cF != 4 {
		Z = cF
		goto R
	}
	cG = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cH {
		bz = cG
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cH + 1
	fD = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bz = fD
aK:
	aV = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cI {
		bA = bz
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cI + 1
	fE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bA = fE
aL:
	aW = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cJ {
		cK = bA
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cJ + 1
	fF = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cK = fF
aM:
	aX = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cL {
		c = aV
		k = aU
		f = aX
		d = aW
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cL + 1
	c = aV
	k = aU
	f = aX
	d = aW
	goto g
aH:
	cw = 408
	cx = m.Env.PyObject_Size(m, h)
	a = m.M
	if cx == -1 {
		i = cw
		goto a
	}
	J = Fn5370(m, cx)
	a = m.M
	if J == 0 {
		i = cw
		goto a
	}
	fx = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[54])))
	X = m.Env.PyUnicode_Concat(m, fy, J)
	a = m.M
	if X == 0 {
		K = 0
		az = K
		aA = K
		aB = K
		aC = K
		aD = K
		aE = K
		aF = J
		aG = 408
		goto y
	}
	cy = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cy {
		goto S
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cz
	if cz != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = X
	fz = m.G10
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	Y = Fn5122(m, fA, b+156, -2147483647)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cA {
		goto T
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cB
	if cB != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
T:
	aT = 408
	if Y == 0 {
		i = aT
		goto a
	}
	by = 0
	Fn5167(m, Y, by, by, by)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cC {
		i = aT
		goto a
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cD
	if cD != 0 {
		i = aT
		goto a
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	i = aT
	goto a
aJ:
	j = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if j != 0 {
		goto aN
	}
	i = 409
	goto a
aO:
	aY = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cQ {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cQ + 1
aP:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cR = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cR {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cR + 1
aQ:
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cS = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cS {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = cS + 1
aR:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cT = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cT {
		c = aZ
		k = aY
		f = a1
		d = a0
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = cT + 1
	c = aZ
	k = aY
	f = a1
	d = a0
	goto g
R:
	if Z < 5 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 4
	fG = m.G1
	fH = m.G24
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = m.Env.PyErr_Format(m, fI, fG+94881, b+48)
	a = m.M
	i = 409
	goto a
aI:
	cM = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cM == 4 {
		goto aO
	}
	Z = cM
	goto R
aS:
	cN = 409
	if Z < 0 {
		i = cN
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	cO = m.G1
	if Z == 1 {
		goto aT
	}
	cP = 24961
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cO + cP
	fK = m.G24
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_Format(m, fL, cO+48057, b+64)
	a = m.M
	i = cN
	goto a
aT:
	cP = 95378
	goto aU
aN:
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(fO)+112))
	ab = m.T0[aa].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if ab != 0 {
		goto aV
	}
	bB = 0
	a3 = fN + 24961
	a4 = bB
	ad = bB
	ae = bB
B:
	cY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cY {
		goto U
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cZ
	if cZ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
U:
	fU = Fn5329(m)
	a = m.M
	if fU != 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a3
	fV = m.G1
	fW = m.G24
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = m.Env.PyErr_Format(m, fX, fV+48057, b+80)
	a = m.M
aW:
	c0 = 409
	l = 0
	if ab == l {
		b2 = l
		b3 = l
		b4 = l
		b5 = l
		b6 = ad
		b7 = l
		b8 = ae
		b9 = l
		ca = c0
		goto N
	}
	bT = l
	bU = ad
	bV = ae
	bW = c0
	bX = l
	aq = ab
	bY = l
	bZ = l
	b0 = l
	b1 = l
	goto z
aV:
	fP = m.G1
	cU = 0
	ac = m.T0[aa].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if ac == 0 {
		a3 = fP + 95378
		a4 = 1
		ad = 0
		ae = cU
		goto B
	}
	fQ = m.G1
	a2 = m.T0[aa].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if a2 == 0 {
		a3 = fQ + 24961
		a4 = 2
		ad = ac
		ae = cU
		goto B
	}
	fR = m.G1
	bC = m.T0[aa].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if bC == 0 {
		a3 = fR + 24961
		a4 = 3
		ad = ac
		ae = a2
		goto B
	}
	cV = 0
	fS = m.T0[aa].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	fT = Fn5327(m, fS, 4)
	a = m.M
	if !(cV <= fT) {
		bD = 0
		bT = cV
		bU = ac
		bV = a2
		bW = 409
		bX = j
		aq = ab
		bY = bC
		bZ = bD
		b0 = bD
		b1 = bD
		goto z
	}
	cW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cW {
		goto V
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cX
	if cX != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
V:
	c = ac
	k = ab
	f = bC
	d = a2
	goto g
W:
	eG = 0
	az = c
	aA = k
	aB = f
	aC = d
	aD = eG
	aE = eG
	aF = L
	aG = 415
	goto y
C:
	A = 0
	B = bS
	goto c
X:
	dn = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[55])))
	bH = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[56])))
	gs = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, gr, bH, gs)
	a = m.M
	if ak == 0 {
		goto aX
	}
	do = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < do {
		r = ak
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = do + 1
	r = ak
Y:
	gw = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gx = m.G21
	if gw == gx {
		goto aY
	}
	al = r
	dv = b + 156
	dw = -2147483647
	O = 0
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = O
	g = Fn5122(m, al, dv, dw)
	a = m.M
	if O == 0 {
		goto D
	}
	dx = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dx {
		goto D
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dy
	if dy != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
D:
	dz = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dz {
		goto Z
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dA
	if dA != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
Z:
	if g == 0 {
		goto E
	}
	dB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gy = m.G31
	if dB == gy {
		goto a0
	}
	gz = m.G30
	if dB != gz {
		goto a1
	}
	dC = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dC != 2 {
		am = dC
		goto aa
	}
	dD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(dD)))
	dE = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dE {
		dF = dD
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = dE + 1
	gA = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dF = gA
a2:
	bK = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(bK)))
	if dG <= 1073741823 {
		dN = a5
		dO = dG
		bN = bK
		goto ab
	}
	an = a5
	ao = bK
ac:
	dP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dP {
		o = an
		p = ao
		goto o
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dQ
	if dQ == 0 {
		dW = an
		dX = g
		dY = ao
		goto ad
	}
	o = an
	p = ao
o:
	gL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gM = m.G31
	if gL != gM {
		goto a3
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if dZ <= 1073741823 {
		goto a4
	}
	s = c
F:
	gO = m.G5
	if d != gO {
		goto a5
	}
	gP = m.G5
	a8 = m.Env.PyDict_New(m)
	a = m.M
	if a8 != 0 {
		goto a6
	}
	P = s
	Q = f
	R = gP
	S = o
	T = 421
	U = p
	goto h
Q:
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
	bS = dl
	goto C
P:
	gd = m.G12
	if c == gd {
		goto ae
	}
	ge = m.G11
	if c == ge {
		goto ae
	}
	gf = m.G5
	if c != gf {
		goto a7
	}
ae:
	gg = m.G12
	c8 = base.B2i32(c == gg)
a8:
	if c8 == 0 {
		goto X
	}
	L = Fn5331(m, c, -1, 1)
	a = m.M
	if L != 0 {
		goto a9
	}
	bS = 415
	goto C
a7:
	c6 = 0
	c7 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if c6 <= c7 {
		c8 = c7
		goto a8
	}
	P = c
	Q = f
	R = d
	S = c6
	T = 415
	U = 0
	goto h
a9:
	c9 = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[55])))
	bF = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[57])))
	gi = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, gh, bF, gi)
	a = m.M
	if ah == 0 {
		goto ba
	}
	da = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < da {
		N = ah
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = da + 1
	N = ah
af:
	dd = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dd {
		goto ag
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = de
	if de != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ag:
	df = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < df {
		goto ah
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dg
	if dg != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ah:
	if L != N {
		goto X
	}
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bG
	gm = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gn
	dh = 416
	gp = m.G10
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	ai = Fn5122(m, gq, b+156, -2147483647)
	a = m.M
	if ai == bG {
		A = bG
		B = dh
		goto c
	}
	aj = 0
	Fn5167(m, ai, aj, aj, aj)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < di {
		A = aj
		B = dh
		goto c
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dj
	dk = 416
	if dj != 0 {
		A = aj
		B = dk
		goto c
	}
	dl = dk
	dm = ai
	goto Q
ba:
	db = m.Env.PyErr_Occurred(m)
	a = m.M
	if db == 0 {
		goto bb
	}
	gj = m.G15
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = m.Env.PyErr_GivenExceptionMatches(m, db, gk)
	a = m.M
	if gl == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bb:
	dc = Fn5132(m, bF)
	a = m.M
	if dc == 0 {
		goto W
	}
	N = dc
	goto af
E:
	bS = 417
	goto C
aX:
	dp = m.Env.PyErr_Occurred(m)
	a = m.M
	if dp == 0 {
		goto bc
	}
	gt = m.G15
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = m.Env.PyErr_GivenExceptionMatches(m, dp, gu)
	a = m.M
	if gv == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bc:
	dq = Fn5132(m, bH)
	a = m.M
	if dq == 0 {
		goto E
	}
	r = dq
	goto Y
aY:
	bI = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < dr {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dr + 1
bd:
	ds = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ds {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = ds + 1
be:
	dt = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dt {
		goto ai
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = du
	if du != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ai:
	al = bI
	dv = b + 152
	dw = 2
	O = bJ
	goto aZ
G:
	eE = 0
	ba = c
	bb = k
	bc = f
	bd = d
	be = bQ
	bf = eE
	bg = g
	bh = eE
	bi = bR
	goto M
aj:
	ey = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ey {
		goto ak
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ez
	if ez != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ak:
	eA = 0
	eB = 417
	ho = Fn5329(m)
	a = m.M
	if ho != 0 {
		C = c
		D = k
		E = f
		F = d
		u = w
		v = eA
		V = eB
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ex
	eC = m.G1
	if w != 0 {
		goto bf
	}
	eD = 24961
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eC + eD
	hp = m.G24
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = m.Env.PyErr_Format(m, hq, eC+48057, b+32)
	a = m.M
	C = c
	D = k
	E = f
	F = d
	u = w
	v = eA
	V = eB
	goto b
ad:
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
	o = dW
	p = dY
	goto o
bh:
	dR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dR {
		goto al
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dS
	if dS != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
al:
	gI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(gI)+112))
	w = m.T0[bO].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if w != 0 {
		goto bi
	}
	ex = 0
	goto aj
am:
	bQ = 0
	bR = 417
	goto G
a1:
	n = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if n != 0 {
		goto bh
	}
	goto am
ab:
	*(*int32)(unsafe.Add(a, uint32(bN))) = dO + 1
	an = dN
	ao = bN
	goto ac
bj:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dL = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dL {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = dL + 1
bk:
	bM = *(*int32)(unsafe.Add(a, uint32(g)+20))
	dM = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741824 <= dM {
		an = a6
		ao = bM
		goto ac
	}
	dN = a6
	dO = dM
	bN = bM
	goto ab
aa:
	if am < 3 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	gB = m.G1
	gC = m.G24
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_Format(m, gD, gB+94881, b)
	a = m.M
	goto am
a0:
	dH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dH == 2 {
		goto bj
	}
	am = dH
	goto aa
bl:
	bL = 0
	dI = 417
	if am < bL {
		bQ = bL
		bR = dI
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = am
	dJ = m.G1
	if am == 1 {
		goto bm
	}
	dK = 24961
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dJ + dK
	gF = m.G24
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = m.Env.PyErr_Format(m, gG, dJ+48057, b+16)
	a = m.M
	bQ = bL
	bR = dI
	goto G
bm:
	dK = 95378
	goto bn
bi:
	ap = m.T0[bO].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if ap == 0 {
		ex = 1
		goto aj
	}
	dT = 0
	gJ = m.T0[bO].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	gK = Fn5327(m, gJ, 2)
	a = m.M
	if !(dT <= gK) {
		bT = k
		bU = w
		bV = 0
		bW = 417
		bX = dT
		aq = n
		bY = ap
		bZ = c
		b0 = d
		b1 = f
		goto z
	}
	dU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dU {
		o = w
		p = ap
		goto o
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dV
	if dV != 0 {
		o = w
		p = ap
		goto o
	}
	dW = w
	dX = n
	dY = ap
	goto ad
an:
	if 1073741823 < bP {
		s = a7
		goto F
	}
	d2 = bP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d2
	if d2 != 0 {
		s = a7
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	s = a7
	goto F
a3:
	d1 = m.Env.PySequence_Tuple(m, c)
	a = m.M
	if d1 != 0 {
		goto bo
	}
	P = c
	Q = f
	R = d
	S = o
	T = 419
	U = p
	goto h
a4:
	d0 = dZ + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = d0
	a7 = c
	bP = d0
	goto an
bo:
	gN = *(*int32)(unsafe.Add(a, uint32(c)))
	a7 = d1
	bP = gN
	goto an
d:
	gV = m.G5
	if f != gV {
		q = f
		goto ao
	}
	gW = m.G5
	d8 = m.Env.PyDict_New(m)
	a = m.M
	if d8 != 0 {
		goto bp
	}
	y = gW
	z = 425
e:
	P = s
	Q = y
	R = t
	S = o
	T = z
	U = p
	goto h
ap:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	t = d7
	goto d
a5:
	gS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gT = m.G9
	if gS != gT {
		goto bq
	}
	t = d
	goto d
a6:
	gQ = m.G5
	d3 = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < d3 {
		t = a8
		goto d
	}
	gR = m.G5
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(gR))) = d4
	if d4 == 0 {
		d7 = a8
		goto ap
	}
	t = a8
	goto d
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	gU = m.G9
	a9 = Fn5122(m, gU, b+156, -2147483647)
	a = m.M
	if a9 == 0 {
		P = s
		Q = f
		R = d
		S = o
		T = 423
		U = p
		goto h
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d5 {
		t = a9
		goto d
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d6
	if d6 != 0 {
		t = a9
		goto d
	}
	d7 = a9
	goto ap
ao:
	g0 = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[59])))
	g1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(g1)+76))
	if ec == 0 {
		goto br
	}
	g2 = m.T0[ec].(func(*base.Module, int32, int32, int32) int32)(m, e, eb, q)
	a = m.M
	ed = g2
bs:
	if 0 <= ed {
		goto bt
	}
	y = q
	z = 427
	goto e
bp:
	gX = m.G5
	d9 = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < d9 {
		goto aq
	}
	gY = m.G5
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(gY))) = ea
	if ea != 0 {
		goto aq
	}
	gZ = m.G5
	m.Env.X_Py_Dealloc(m, gZ)
	a = m.M
aq:
	q = d8
	goto ao
br:
	g3 = m.Env.PyObject_SetAttr(m, e, eb, q)
	a = m.M
	ed = g3
	goto bs
bt:
	g4 = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[60])))
	g5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(g5)+76))
	if ef == 0 {
		goto bu
	}
	g6 = m.T0[ef].(func(*base.Module, int32, int32, int32) int32)(m, e, ee, k)
	a = m.M
	eg = g6
bv:
	if 0 <= eg {
		goto bw
	}
	y = q
	z = 428
	goto e
bu:
	g7 = m.Env.PyObject_SetAttr(m, e, ee, k)
	a = m.M
	eg = g7
	goto bv
bw:
	g8 = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[61])))
	g9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(g9)+76))
	if ei == 0 {
		goto bx
	}
	ha = m.T0[ei].(func(*base.Module, int32, int32, int32) int32)(m, e, eh, s)
	a = m.M
	ej = ha
by:
	if 0 <= ej {
		goto bz
	}
	y = q
	z = 429
	goto e
bx:
	hb = m.Env.PyObject_SetAttr(m, e, eh, s)
	a = m.M
	ej = hb
	goto by
bz:
	hc = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[62])))
	hd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	el = *(*int32)(unsafe.Add(a, uint32(hd)+76))
	if el == 0 {
		goto bA
	}
	he = m.T0[el].(func(*base.Module, int32, int32, int32) int32)(m, e, ek, t)
	a = m.M
	em = he
bB:
	if 0 <= em {
		goto bC
	}
	y = q
	z = 430
	goto e
bA:
	hf = m.Env.PyObject_SetAttr(m, e, ek, t)
	a = m.M
	em = hf
	goto bB
bC:
	hg = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[63])))
	hh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(hh)+76))
	if eo == 0 {
		goto bD
	}
	hi = m.T0[eo].(func(*base.Module, int32, int32, int32) int32)(m, e, en, o)
	a = m.M
	ep = hi
bE:
	if 0 <= ep {
		goto bF
	}
	y = q
	z = 431
	goto e
bD:
	hj = m.Env.PyObject_SetAttr(m, e, en, o)
	a = m.M
	ep = hj
	goto bE
bF:
	hk = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[64])))
	hl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	er = *(*int32)(unsafe.Add(a, uint32(hl)+76))
	if er == 0 {
		goto bG
	}
	hm = m.T0[er].(func(*base.Module, int32, int32, int32) int32)(m, e, eq, p)
	a = m.M
	es = hm
bH:
	if 0 <= es {
		goto bI
	}
	y = q
	z = 432
	goto e
bG:
	hn = m.Env.PyObject_SetAttr(m, e, eq, p)
	a = m.M
	es = hn
	goto bH
bI:
	et = m.G5
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < eu {
		ew = et
		goto bJ
	}
	ev = m.G5
	*(*int32)(unsafe.Add(a, uint32(ev))) = eu + 1
	ew = ev
bJ:
	cb = s
	aH = k
	cc = q
	cd = t
	ce = o
	cf = ew
	cg = p
	goto v
bf:
	eD = 95378
	goto bg
}
func Fn6085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fr, b, aU, fs, aq, bL, aV, bM, aW, bN, aX, bO, aY, bP, ft, fu int32
	var aZ, bQ, a0, bR, a1, bS, a2, bT, ar, fv, fw, fx, fy, fz, bU, bV int32
	var a3, bW, a4, fA, bX, bY, a5, L, N, fB, fC, fD, fE, bZ, b0, b1 int32
	var O, a6, a7, e, fF, a8, fG, R, b2, b3, fH, fI, fJ, b4, n, fK int32
	var fL, fM, fN, b5, b6, a9, b7, b8, b9, ca, fO, ba, fP, S, cb, cc int32
	var fQ, fR, fS, cd, A, fT, fU, fV, ce, cf, cg, ch, y, fW, bb, J int32
	var fX, ci, bc, cj, bd, ck, fY, as, h, i, cl, fZ, f0, at, cm, cn int32
	var co, cp, f1, cq, f2, cr, au, cs, ct, cu, cv, f3, cw, f4, cx, f5 int32
	var B, cy, T, cz, U, cA, c, o, cB, f6, be, f7, V, cC, cD, f8 int32
	var f9, ga, cE, C, gb, cF, gc, cG, gd, ge, f, cH, cI, gf, gg, gh int32
	var gi, cJ, gj, cK, bf, cL, bg, bh, cM, cN, bi, cO, gk, W, cP, bj int32
	var bk, cQ, gl, cR, bl, P, gm, gn, gp, av, bm, cS, bn, cT, gq, cU int32
	var bo, cV, gr, cW, X, bp, gs, aw, cX, cY, gt, gu, ax, cZ, c0, c1 int32
	var c2, c3, c4, bq, ay, c5, c6, c7, c8, az, c9, da, db, dc, dd, de int32
	var df, gv, br, gw, Y, dg, dh, gx, gy, gz, di, p, gA, gB, gC, gD int32
	var dj, dk, dl, dm, dn, gE, gF, z, gG, bs, K, gH, do, bt, dp, bu int32
	var dq, gI, aA, j, k, dr, gJ, gK, aB, ds, dt, du, dv, gL, dw, gM int32
	var dx, aC, dy, dz, dA, dB, gN, dC, gO, dD, gP, D, dE, Z, dF, aa int32
	var dG, q, d, dH, gQ, bv, gR, ab, dI, dJ, gS, gT, gU, dK, E, gV int32
	var dL, gW, dM, gX, gY, g, dN, dO, gZ, g0, g1, g2, dP, g3, dQ, bw int32
	var dR, bx, by, dS, dT, bz, dU, g4, ac, dV, bA, bB, dW, g5, dX, bC int32
	var Q, g6, g7, g8, aD, bD, dY, bE, dZ, g9, d0, bF, d1, ha, d2, ad int32
	var bG, hb, aE, d3, d4, hc, hd, aF, d5, d6, d7, d8, d9, ea, bH, aG int32
	var eb, ec, ed, ee, aH, ef, eg, eh, ei, ej, ek, el, he, hf, aI, em int32
	var en, eo, ep, eq, er, es, et, eu, ev, ew, ae, af, ag, ah, ai, ex int32
	var aJ, ey, ez, eA, eB, bI, eC, eD, bJ, eE, eF, eG, eH, aj, ak, al int32
	var am, an, eI, aK, eJ, eK, eL, eM, bK, eN, eO, eP, eQ, eR, eS, eT int32
	var eU, eV, eW, r, s, t, u, v, w, eX, eY, eZ, e0, F, G, H int32
	var I, e1, e2, e3, e4, e5, e6, x, e7, e8, hg, l, aL, e9, fa, aM int32
	var fb, fc, aN, fd, fe, aO, ff, fg, ao, aP, hh, hi, hj, aQ, fh, fi int32
	var aR, fj, fk, aS, fl, fm, aT, fn, fo, fp, ap int32
	var fq, hk, hl int64
	_, _, _, _ = fx, gu, hd, hj
	fr = m.G0
	b = fr - 112
	m.G0 = b
	fq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fq
	aU = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fs
	hk = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hl
	if l3 == 0 {
		goto ab
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto n
	}
	if aq == 0 {
		goto ab
	}
	bL = l1 + l2<<2
	switch l2 {
	case 0:
		goto aR
	case 1:
		goto ac
	case 2:
		goto ad
	case 3:
		goto ae
	case 4:
		goto aS
	default:
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ar + 10376
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar + 24961
	fv = m.G10
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_Format(m, fw, ar+94797, b)
	a = m.M
o:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aR == 0 {
		goto s
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fj {
		goto s
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fk
	if fk != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
s:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aS == 0 {
		goto t
	}
	fl = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fl {
		goto t
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fm
	if fm != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
t:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aT == 0 {
		goto u
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fn {
		goto u
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fo
	if fo != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
u:
	fp = m.G1
	Fn5971(m, fp+10366, 110, fp+3376)
	a = m.M
	ap = 0
p:
	m.G0 = b + 112
	return ap
n:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aQ == 0 {
		goto o
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fh {
		goto o
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fi
	if fi != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	goto o
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	aP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aP + 10376
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aP + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aP + 24961
	hh = m.G10
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = m.Env.PyErr_Format(m, hi, aP+94797, b+32)
	a = m.M
	goto n
aU:
	ao = N + 2
	goto e
aV:
	ao = N + 3
	goto e
q:
	b1 = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	e = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fF = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[68])))
	a8 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[69])))
	fG = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, fF, a8, fG)
	a = m.M
	if R == 0 {
		goto aW
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b2 {
		n = R
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = b2 + 1
	n = R
af:
	fK = m.G12
	if n == fK {
		goto ag
	}
	fL = m.G11
	if n == fL {
		goto ag
	}
	fM = m.G5
	if n != fM {
		goto aX
	}
ag:
	fN = m.G12
	b7 = base.B2i32(n == fN)
aY:
	b8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b8 {
		goto ah
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b9
	if b9 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ah:
	if b7 == 0 {
		goto f
	}
	ca = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[68])))
	ba = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[70])))
	fP = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, fO, ba, fP)
	a = m.M
	if S == 0 {
		goto aZ
	}
	cb = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cb {
		A = S
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cb + 1
	A = S
ai:
	fT = *(*int32)(unsafe.Add(a, uint32(O)+4))
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(fT)+87)))
	if fU&16 != 0 {
		goto a0
	}
	fV = m.Env.PyObject_IsInstance(m, O, A)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ce {
		goto aj
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cf
	if cf != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aj:
	if fV != 0 {
		goto r
	}
f:
	df = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[68])))
	br = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[71])))
	gw = *(*int32)(unsafe.Add(a, uint32(br)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, gv, br, gw)
	a = m.M
	if Y == 0 {
		goto a1
	}
	dg = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dg {
		p = Y
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = dg + 1
	p = Y
ak:
	gA = m.G12
	if p == gA {
		goto al
	}
	gB = m.G11
	if p == gB {
		goto al
	}
	gC = m.G5
	if p != gC {
		goto a2
	}
al:
	gD = m.G12
	dl = base.B2i32(p == gD)
a3:
	dm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dm {
		goto am
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dn
	if dn != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
am:
	if dl == 0 {
		goto d
	}
	gE = *(*int32)(unsafe.Add(a, uint32(O)+4))
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(gE)+87)))
	if gF&16 == 0 {
		goto d
	}
	z = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gG = *(*int32)(unsafe.Add(a, uint32(z)+92))
	bs = gG
a4:
	K = *(*int32)(unsafe.Add(a, uint32(bs)))
	if K == 0 {
		goto a5
	}
	gH = m.G5
	if K != gH {
		goto a6
	}
a5:
	do = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if do != 0 {
		bs = do
		goto a4
	}
	bt = 0
	aA = bt
	j = bt
	k = bt
a7:
	dr = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dr {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dr + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	gJ = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	aB = m.Env.PyObject_VectorcallMethod(m, gK, b+64, int32(-2147483644), int32(0))
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ds {
		goto an
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dt
	if dt != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
an:
	if aB == 0 {
		goto a9
	}
	du = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < du {
		goto ao
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dv
	if dv != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ao:
	gL = m.G5
	dw = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < dw {
		goto ba
	}
	gM = m.G5
	*(*int32)(unsafe.Add(a, uint32(gM))) = dw + 1
ba:
	dx = *(*int32)(unsafe.Add(a, uint32(z)+92))
	aC = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = aA
	if aC == 0 {
		goto v
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dy {
		goto v
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dz
	if dz != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
v:
	if k == 0 {
		goto w
	}
	dA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dA {
		goto w
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dB
	if dB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	gN = m.G5
	if j == 0 {
		l = gN
		goto b
	}
	dC = *(*int32)(unsafe.Add(a, uint32(j)))
	gO = m.G5
	if 1073741823 < dC {
		l = gO
		goto b
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dD
	gP = m.G5
	if dD == 0 {
		e8 = j
		goto ap
	}
	l = gP
b:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aL == 0 {
		goto x
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < e9 {
		goto x
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fa
	if fa != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
x:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aM == 0 {
		goto y
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fb {
		goto y
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fc
	if fc != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
y:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aN == 0 {
		goto z
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fd {
		goto z
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fe
	if fe != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
z:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aO == 0 {
		ap = l
		goto p
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ff {
		ap = l
		goto p
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fg
	if fg != 0 {
		ap = l
		goto p
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	ap = l
	goto p
aq:
	bU = 0
	bV = (bU - l2) & 3
	if bV == bU {
		a5 = l2
		goto bb
	}
	a3 = b + 96 + l2<<2
	bW = bV
	a4 = l2
bc:
	fA = *(*int32)(unsafe.Add(a, uint32(a3)))
	if fA == 0 {
		ao = a4
		goto e
	}
	bX = a4 + 1
	bY = bW + -1
	if bY != 0 {
		a3 = a3 + 4
		bW = bY
		a4 = bX
		goto bc
	}
	a5 = bX
bb:
	if uint32(l2+-1) < 3 {
		goto q
	}
	L = b + 96 + a5<<2
	N = a5
bd:
	fB = *(*int32)(unsafe.Add(a, uint32(L)))
	if fB == 0 {
		ao = N
		goto e
	}
	fC = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if fC != 0 {
		goto be
	}
	ao = N + 1
	goto e
aR:
	fy = m.G1
	fz = Fn6072(m, l3, bL, b+64, b+96, l2, aq, fy+10376)
	a = m.M
	if fz < 0 {
		goto n
	}
	goto aq
ab:
	if l2 != 4 {
		goto aT
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bQ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bQ {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bQ + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bR {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bR + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bS {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bS + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bT {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bT + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a2
	goto q
ac:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	bP = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bP {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bP + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aY
	ft = m.G1
	fu = Fn6072(m, l3, bL, b+64, b+96, l2, aq, ft+10376)
	a = m.M
	if fu < 0 {
		goto n
	}
	if 3 < uint32(l2) {
		goto q
	}
	goto aq
ad:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bO {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bO + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aX
	goto ac
ae:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bN {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bN + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aW
	goto ad
aS:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bM {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bM + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aV
	goto ae
be:
	fD = *(*int32)(unsafe.Add(a, uint32(L+8)))
	if fD == 0 {
		goto aU
	}
	fE = *(*int32)(unsafe.Add(a, uint32(L+12)))
	if fE == 0 {
		goto aV
	}
	bZ = 4
	b0 = N + bZ
	if b0 != bZ {
		L = L + 16
		N = b0
		goto bd
	}
	goto q
ap:
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
	hg = m.G5
	l = hg
	goto b
a:
	e7 = m.G1
	Fn5971(m, e7+10366, x, e7+3376)
	a = m.M
	l = 0
	goto b
aW:
	b3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b3 == 0 {
		goto ar
	}
	fH = m.G15
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = m.Env.PyErr_GivenExceptionMatches(m, b3, fI)
	a = m.M
	if fJ != 0 {
		goto bn
	}
	x = 111
	goto a
ar:
	b4 = Fn5983(m, a8)
	a = m.M
	if b4 != 0 {
		n = b4
		goto af
	}
	x = 111
	goto a
bn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ar
g:
	if G == 0 {
		goto A
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < e1 {
		goto A
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e2
	if e2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
A:
	if H == 0 {
		goto B
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < e3 {
		goto B
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = e4
	if e4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
B:
	if I == 0 {
		x = F
		goto a
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e5 {
		x = F
		goto a
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = e6
	if e6 != 0 {
		x = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	x = F
	goto a
c:
	if r == 0 {
		goto C
	}
	eX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eX {
		goto C
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eY
	if eY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	if u == 0 {
		F = s
		G = t
		H = v
		I = w
		goto g
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eZ {
		F = s
		G = t
		H = v
		I = w
		goto g
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = e0
	if e0 != 0 {
		F = s
		G = t
		H = v
		I = w
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	F = s
	G = t
	H = v
	I = w
	goto g
aX:
	b5 = 0
	b6 = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if b5 <= b6 {
		b7 = b6
		goto aY
	}
	a9 = 0
	r = n
	s = 111
	t = a9
	u = b5
	v = a9
	w = a9
	goto c
as:
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
	r = eQ
	s = eR
	t = eS
	u = eT
	v = eU
	w = eV
	goto c
at:
	eI = *(*int32)(unsafe.Add(a, uint32(y)+92))
	aK = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = as
	if aK == 0 {
		goto D
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eJ {
		goto D
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eK
	if eK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
D:
	if i == 0 {
		goto E
	}
	eL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eL {
		goto E
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eM
	if eM != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	bK = 0
	if h == bK {
		r = aj
		s = ak
		t = al
		u = am
		v = an
		w = bK
		goto c
	}
	eN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eN {
		r = aj
		s = ak
		t = al
		u = am
		v = an
		w = bK
		goto c
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eO
	eP = 0
	if eO != 0 {
		r = aj
		s = ak
		t = al
		u = am
		v = an
		w = eP
		goto c
	}
	eQ = aj
	eR = ak
	eS = al
	eT = am
	eU = an
	eV = eP
	eW = h
	goto as
au:
	aj = eE
	ak = eF
	al = eG
	am = eH
	an = 0
	goto at
av:
	eE = c
	eF = 115
	eG = o
	eH = B
	goto au
aZ:
	cc = m.Env.PyErr_Occurred(m)
	a = m.M
	if cc == 0 {
		goto aw
	}
	fQ = m.G15
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = m.Env.PyErr_GivenExceptionMatches(m, cc, fR)
	a = m.M
	if fS != 0 {
		goto bo
	}
	x = 111
	goto a
aw:
	cd = Fn5983(m, ba)
	a = m.M
	if cd != 0 {
		A = cd
		goto ai
	}
	x = 111
	goto a
bo:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aw
r:
	y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fW = *(*int32)(unsafe.Add(a, uint32(y)+92))
	bb = fW
bp:
	J = *(*int32)(unsafe.Add(a, uint32(bb)))
	if J == 0 {
		goto bq
	}
	fX = m.G5
	if J != fX {
		goto br
	}
bq:
	ci = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if ci != 0 {
		bb = ci
		goto bp
	}
	bc = 0
	as = bc
	h = bc
	i = bc
bs:
	cl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cl {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cl + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	fZ = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	at = m.Env.PyObject_VectorcallMethod(m, f0, b+64, int32(-2147483644), int32(0))
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cm {
		goto ax
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cn
	if cn != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ax:
	if at == 0 {
		goto bu
	}
	co = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < co {
		goto ay
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cp
	if cp != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ay:
	f1 = m.G5
	cq = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < cq {
		goto bv
	}
	f2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f2))) = cq + 1
bv:
	cr = *(*int32)(unsafe.Add(a, uint32(y)+92))
	au = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = as
	if au == 0 {
		goto F
	}
	cs = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cs {
		goto F
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ct
	if ct != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
F:
	if i == 0 {
		goto G
	}
	cu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cu {
		goto G
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cv
	if cv != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	f3 = m.G5
	if h == 0 {
		l = f3
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(h)))
	f4 = m.G5
	if 1073741823 < cw {
		l = f4
		goto b
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cx
	f5 = m.G5
	if cx != 0 {
		l = f5
		goto b
	}
	e8 = h
	goto ap
a0:
	cg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cg {
		goto r
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ch
	if ch != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto r
br:
	cj = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cj {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cj + 1
bw:
	bd = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ck {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = ck + 1
bx:
	fY = m.Env.PyException_GetTraceback(m, J)
	a = m.M
	as = J
	h = fY
	i = bd
	goto bs
bu:
	B = *(*int32)(unsafe.Add(a, uint32(y)+88))
	*(*int32)(unsafe.Add(a, uint32(y)+88)) = 0
	if B != 0 {
		goto by
	}
	cy = 0
	c = cy
	o = cy
H:
	cB = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[68])))
	be = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[69])))
	f7 = *(*int32)(unsafe.Add(a, uint32(be)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, f6, be, f7)
	a = m.M
	if V == 0 {
		goto bz
	}
	cC = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cC {
		C = V
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cC + 1
	C = V
az:
	gb = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[74])))
	gc = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(gc)+72))
	if cG == 0 {
		goto bA
	}
	gd = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, C, cF)
	a = m.M
	f = gd
bB:
	if f != 0 {
		goto bC
	}
	aj = c
	ak = 115
	al = o
	am = B
	an = C
	goto at
by:
	T = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cz {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cz + 1
bD:
	U = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if U == 0 {
		c = T
		o = 0
		goto H
	}
	cA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cA {
		c = T
		o = U
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cA + 1
	c = T
	o = U
	goto H
bz:
	cD = m.Env.PyErr_Occurred(m)
	a = m.M
	if cD == 0 {
		goto bE
	}
	f8 = m.G15
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = m.Env.PyErr_GivenExceptionMatches(m, cD, f9)
	a = m.M
	if ga == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bE:
	cE = Fn5983(m, be)
	a = m.M
	if cE == 0 {
		goto av
	}
	C = cE
	goto az
bA:
	ge = m.Env.PyObject_GetAttr(m, C, cF)
	a = m.M
	f = ge
	goto bB
bC:
	cH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cH {
		goto aA
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cI
	if cI != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aA:
	if c == f {
		aw = 1
		goto I
	}
	gf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+84))
	if -1 < gg {
		goto J
	}
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if gh&64 == 0 {
		goto J
	}
	gi = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(gi)+84))
	if -1 < cJ {
		goto aB
	}
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if gj&64 == 0 {
		goto aB
	}
	cK = 1
	if c == f {
		W = cK
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if bf == 0 {
		goto bF
	}
	cL = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	if 1 <= cL {
		goto bG
	}
	cP = 0
bH:
	aw = cP
I:
	cX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cX {
		goto aC
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cY
	if cY != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aC:
	if B == 0 {
		goto aD
	}
	gt = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if gt == o {
		goto aD
	}
	gu = m.Env.PyException_SetTraceback(m, B, o)
	a = m.M
aD:
	ax = *(*int32)(unsafe.Add(a, uint32(y)+88))
	*(*int32)(unsafe.Add(a, uint32(y)+88)) = B
	if ax == 0 {
		goto K
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cZ {
		goto K
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = c0
	if c0 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
K:
	if c == 0 {
		goto L
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c1 {
		goto L
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c2
	if c2 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	if o == 0 {
		goto M
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c3 {
		goto M
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c4
	if c4 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
M:
	if aw != 0 {
		goto bI
	}
	bq = 0
	eE = bq
	eF = 113
	eG = bq
	eH = bq
	goto au
J:
	gs = m.Env.PyErr_GivenExceptionMatches(m, c, f)
	a = m.M
	aw = gs
	goto I
aB:
	if cJ&67108864 == 0 {
		goto J
	}
	bj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= bj {
		goto bJ
	}
	bp = 0
aE:
	aw = bp
	goto I
h:
	cP = W
	goto bH
bF:
	bi = c
bK:
	if bi == 0 {
		goto bL
	}
	cO = *(*int32)(unsafe.Add(a, uint32(bi)+128))
	if cO != f {
		bi = cO
		goto bK
	}
	W = cK
	goto h
bG:
	bg = bf + 16
	bh = cL + -1
bM:
	cM = *(*int32)(unsafe.Add(a, uint32(bg)))
	cN = base.B2i32(cM == f)
	if cM == f {
		W = cN
		goto h
	}
	if bh != 0 {
		bg = bg + 4
		bh = bh + -1
		goto bM
	}
	W = cN
	goto h
bL:
	gk = m.G18
	W = base.B2i32(f == gk)
	goto h
bJ:
	bk = f + 16
	cQ = bj
bN:
	gl = *(*int32)(unsafe.Add(a, uint32(bk)))
	if c == gl {
		goto bO
	}
	cR = cQ + -1
	if cR != 0 {
		bk = bk + 4
		cQ = cR
		goto bN
	}
	bl = 0
bP:
	P = *(*int32)(unsafe.Add(a, uint32(f+16+bl<<2)))
	gm = *(*int32)(unsafe.Add(a, uint32(P)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+84))
	if -1 < gn {
		goto i
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(P)+87)))
	if gp&64 == 0 {
		goto i
	}
	av = 1
	if c == P {
		X = av
		goto j
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if bm == 0 {
		goto bQ
	}
	cS = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	if cS < 1 {
		goto i
	}
	bn = bm + 16
	cT = cS
bR:
	gq = *(*int32)(unsafe.Add(a, uint32(bn)))
	if gq == P {
		X = av
		goto j
	}
	cU = cT + -1
	if cU == 0 {
		goto i
	}
	bn = bn + 4
	cT = cU
	goto bR
bO:
	bp = 1
	goto aE
j:
	bp = X
	goto aE
bS:
	X = 0
	goto j
i:
	cW = bl + 1
	if cW != bj {
		bl = cW
		goto bP
	}
	goto bS
bQ:
	bo = c
bT:
	if bo == 0 {
		goto bU
	}
	cV = *(*int32)(unsafe.Add(a, uint32(bo)+128))
	if cV != P {
		bo = cV
		goto bT
	}
	X = av
	goto j
bU:
	gr = m.G18
	if P == gr {
		X = av
		goto j
	}
	goto i
bI:
	ay = *(*int32)(unsafe.Add(a, uint32(y)+88))
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(y)+88)) = c5
	if ay == c5 {
		goto N
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c6 {
		goto N
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = c7
	if c7 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
N:
	c8 = *(*int32)(unsafe.Add(a, uint32(y)+92))
	az = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = as
	if az == 0 {
		goto O
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < c9 {
		goto O
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = da
	if da != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
O:
	if i == 0 {
		goto P
	}
	db = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < db {
		goto P
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dc
	if dc != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	if h == 0 {
		goto f
	}
	dd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dd {
		goto f
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = de
	if de != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto f
a1:
	dh = m.Env.PyErr_Occurred(m)
	a = m.M
	if dh == 0 {
		goto aF
	}
	gx = m.G15
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = m.Env.PyErr_GivenExceptionMatches(m, dh, gy)
	a = m.M
	if gz != 0 {
		goto bV
	}
	x = 117
	goto a
aF:
	di = Fn5983(m, br)
	a = m.M
	if di != 0 {
		p = di
		goto ak
	}
	x = 117
	goto a
bV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
a2:
	dj = 0
	dk = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if dj <= dk {
		dl = dk
		goto a3
	}
	F = 117
	G = p
	H = dj
	I = 0
	goto g
aG:
	ex = *(*int32)(unsafe.Add(a, uint32(z)+92))
	aJ = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = aA
	if aJ == 0 {
		goto Q
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ey {
		goto Q
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ez
	if ez != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
Q:
	if k == 0 {
		goto R
	}
	eA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eA {
		goto R
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eB
	if eB != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	bI = 0
	if j == bI {
		r = ae
		s = af
		t = ag
		u = ah
		v = bI
		w = ai
		goto c
	}
	eC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eC {
		r = ae
		s = af
		t = ag
		u = ah
		v = bI
		w = ai
		goto c
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eD
	bJ = 0
	if eD == bJ {
		eQ = ae
		eR = af
		eS = ag
		eT = ah
		eU = bJ
		eV = ai
		eW = j
		goto as
	}
	r = ae
	s = af
	t = ag
	u = ah
	v = bJ
	w = ai
	goto c
aH:
	ae = et
	af = eu
	ag = ev
	ah = ew
	ai = 0
	goto aG
aI:
	et = q
	eu = 121
	ev = d
	ew = D
	goto aH
d:
	el = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < el {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = el + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	he = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	aI = m.Env.PyObject_VectorcallMethod(m, hf, b+64, int32(-2147483644), int32(0))
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < em {
		goto aJ
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = en
	if en != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aJ:
	if aI != 0 {
		goto bX
	}
	x = 123
	goto a
a6:
	dp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dp {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = dp + 1
bY:
	bu = *(*int32)(unsafe.Add(a, uint32(K)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dq {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dq + 1
bZ:
	gI = m.Env.PyException_GetTraceback(m, K)
	a = m.M
	aA = K
	j = gI
	k = bu
	goto a7
a9:
	D = *(*int32)(unsafe.Add(a, uint32(z)+88))
	*(*int32)(unsafe.Add(a, uint32(z)+88)) = 0
	if D != 0 {
		goto b0
	}
	dE = 0
	q = dE
	d = dE
S:
	dH = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[68])))
	bv = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[71])))
	gR = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, gQ, bv, gR)
	a = m.M
	if ab == 0 {
		goto b1
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dI {
		E = ab
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dI + 1
	E = ab
aK:
	gV = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[76])))
	gW = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(gW)+72))
	if dM == 0 {
		goto b2
	}
	gX = m.T0[dM].(func(*base.Module, int32, int32) int32)(m, E, dL)
	a = m.M
	g = gX
b3:
	if g != 0 {
		goto b4
	}
	ae = q
	af = 121
	ag = d
	ah = D
	ai = E
	goto aG
b0:
	Z = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dF {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = dF + 1
b5:
	aa = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if aa == 0 {
		q = 0
		d = Z
		goto S
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dG {
		q = aa
		d = Z
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = dG + 1
	q = aa
	d = Z
	goto S
b1:
	dJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dJ == 0 {
		goto b6
	}
	gS = m.G15
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_GivenExceptionMatches(m, dJ, gT)
	a = m.M
	if gU == 0 {
		goto aI
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b6:
	dK = Fn5983(m, bv)
	a = m.M
	if dK == 0 {
		goto aI
	}
	E = dK
	goto aK
b2:
	gY = m.Env.PyObject_GetAttr(m, E, dL)
	a = m.M
	g = gY
	goto b3
b4:
	dN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dN {
		goto aL
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dO
	if dO != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aL:
	if d == g {
		aE = 1
		goto T
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+84))
	if -1 < g0 {
		goto U
	}
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if g1&64 == 0 {
		goto U
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(g2)+84))
	if -1 < dP {
		goto aM
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if g3&64 == 0 {
		goto aM
	}
	dQ = 1
	if d == g {
		ac = dQ
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if bw == 0 {
		goto b7
	}
	dR = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	if 1 <= dR {
		goto b8
	}
	dV = 0
b9:
	aE = dV
T:
	d3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d3 {
		goto aN
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d4
	if d4 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aN:
	if D == 0 {
		goto aO
	}
	hc = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if hc == q {
		goto aO
	}
	hd = m.Env.PyException_SetTraceback(m, D, q)
	a = m.M
aO:
	aF = *(*int32)(unsafe.Add(a, uint32(z)+88))
	*(*int32)(unsafe.Add(a, uint32(z)+88)) = D
	if aF == 0 {
		goto V
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < d5 {
		goto V
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = d6
	if d6 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
V:
	if d == 0 {
		goto W
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d7 {
		goto W
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d8
	if d8 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	if q == 0 {
		goto X
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < d9 {
		goto X
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ea
	if ea != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
X:
	if aE != 0 {
		goto ca
	}
	bH = 0
	et = bH
	eu = 119
	ev = bH
	ew = bH
	goto aH
U:
	hb = m.Env.PyErr_GivenExceptionMatches(m, d, g)
	a = m.M
	aE = hb
	goto T
aM:
	if dP&67108864 == 0 {
		goto U
	}
	bA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 <= bA {
		goto cb
	}
	bG = 0
aP:
	aE = bG
	goto T
k:
	dV = ac
	goto b9
b7:
	bz = d
cc:
	if bz == 0 {
		goto cd
	}
	dU = *(*int32)(unsafe.Add(a, uint32(bz)+128))
	if dU != g {
		bz = dU
		goto cc
	}
	ac = dQ
	goto k
b8:
	bx = bw + 16
	by = dR + -1
ce:
	dS = *(*int32)(unsafe.Add(a, uint32(bx)))
	dT = base.B2i32(dS == g)
	if dS == g {
		ac = dT
		goto k
	}
	if by != 0 {
		bx = bx + 4
		by = by + -1
		goto ce
	}
	ac = dT
	goto k
cd:
	g4 = m.G18
	ac = base.B2i32(g == g4)
	goto k
cb:
	bB = g + 16
	dW = bA
cf:
	g5 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if d == g5 {
		goto cg
	}
	dX = dW + -1
	if dX != 0 {
		bB = bB + 4
		dW = dX
		goto cf
	}
	bC = 0
ch:
	Q = *(*int32)(unsafe.Add(a, uint32(g+16+bC<<2)))
	g6 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+84))
	if -1 < g7 {
		goto l
	}
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+87)))
	if g8&64 == 0 {
		goto l
	}
	aD = 1
	if d == Q {
		ad = aD
		goto m
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if bD == 0 {
		goto ci
	}
	dY = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	if dY < 1 {
		goto l
	}
	bE = bD + 16
	dZ = dY
cj:
	g9 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if g9 == Q {
		ad = aD
		goto m
	}
	d0 = dZ + -1
	if d0 == 0 {
		goto l
	}
	bE = bE + 4
	dZ = d0
	goto cj
cg:
	bG = 1
	goto aP
m:
	bG = ad
	goto aP
ck:
	ad = 0
	goto m
l:
	d2 = bC + 1
	if d2 != bA {
		bC = d2
		goto ch
	}
	goto ck
ci:
	bF = d
cl:
	if bF == 0 {
		goto cm
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(bF)+128))
	if d1 != Q {
		bF = d1
		goto cl
	}
	ad = aD
	goto m
cm:
	ha = m.G18
	if Q == ha {
		ad = aD
		goto m
	}
	goto l
ca:
	aG = *(*int32)(unsafe.Add(a, uint32(z)+88))
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(z)+88)) = eb
	if aG == eb {
		goto Y
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ec {
		goto Y
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ed
	if ed != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
Y:
	ee = *(*int32)(unsafe.Add(a, uint32(z)+92))
	aH = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = aA
	if aH == 0 {
		goto Z
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ef {
		goto Z
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eg
	if eg != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
Z:
	if k == 0 {
		goto aa
	}
	eh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eh {
		goto aa
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ei
	if ei != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aa:
	if j == 0 {
		goto d
	}
	ej = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ej {
		goto d
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ek
	if ek != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto d
bX:
	eo = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eo {
		goto aQ
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ep
	if ep != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aQ:
	eq = m.G5
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < er {
		l = eq
		goto b
	}
	es = m.G5
	*(*int32)(unsafe.Add(a, uint32(es))) = er + 1
	l = es
	goto b
}
func Fn6505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eC, b, aJ, eD, aK, aL, bf, aM, bg, aN, bh, aO, bi, aP, eE, eF int32
	var bj, eG, bk, eH, bl, aj, bm, eI, bn, eJ, bo, ak, eK, aQ, eL, aR int32
	var al, bp, bq, am, br, aS, aT, aU, bs, aV, bt, eM, bu, eN, bv, aW int32
	var eO, bw, eP, bx, O, eQ, by, bz, eR, eS, eT, g, P, eU, bA, eV int32
	var c, eW, bB, eX, eY, j, eZ, e0, e1, e2, bC, bD, bE, bF, bG, an int32
	var e3, e4, bH, e5, e6, Q, ao, bI, bJ, bK, bL, bM, e7, e8, bN, f int32
	var bO, bP, bQ, e9, fa, bR, bS, ap, bT, fb, bU, aX, bV, bW, R, fc int32
	var fd, fe, ff, aY, bX, bY, bZ, fg, fh, fi, aq, b0, aZ, b1, b2, b3 int32
	var a0, S, T, b4, b5, h, b6, b7, fj, a1, y, U, b8, fk, fl, b9 int32
	var ca, cb, cc, cd, p, k, fm, ce, fn, cf, fo, fp, cg, ch, ci, cj int32
	var fq, ck, fr, cl, fs, ft, cm, cn, co, cp, fu, fv, fw, fx, cq, cr int32
	var cs, ct, a2, fy, fz, z, cu, cv, fA, cw, fB, cx, fC, fD, cy, cz int32
	var cA, cB, fE, cC, fF, cD, fG, fH, l, cE, cF, a3, fI, fJ, ar, cG int32
	var a4, cH, cI, cJ, cK, cL, cM, fK, cN, fL, cO, fM, fN, n, cP, as int32
	var cQ, fO, cR, cS, V, fP, fQ, cT, cU, cV, cW, A, cX, fR, W, fS int32
	var fT, fU, fV, fW, t, cY, cZ, c0, c1, fX, fY, a5, fZ, f0, f1, X int32
	var at, c2, a6, c3, c4, f2, f3, c5, q, c6, c7, c8, c9, f4, f5, f6 int32
	var f7, da, db, dc, dd, de, f8, df, f9, dg, ga, gb, o, a7, dh, di int32
	var gc, gd, dj, r, dk, a8, dl, dm, dn, do, dp, ge, gf, dq, i, dr int32
	var a9, ds, dt, du, gg, dv, au, gh, gi, gj, dw, s, gk, dx, gl, dy int32
	var gm, gn, B, dz, dA, gp, gq, gr, x, dB, dC, gs, gt, dD, gu, gv int32
	var dE, dF, dG, dH, dI, C, dJ, dK, dL, dM, gw, dN, gx, dO, gy, gz int32
	var D, dP, gA, gB, gC, dQ, dR, dS, dT, av, dU, dV, dW, dX, dY, dZ int32
	var d0, gD, d1, d2, gE, gF, gG, u, v, w, d3, N, aw, ax, ay, az int32
	var d4, d5, ba, bb, bc, bd, be, E, F, G, H, I, d6, d7, Y, Z int32
	var aa, ab, ac, ad, ae, af, d8, d9, J, K, L, ea, eb, ec, ed, ee int32
	var d, e, ef, ag, ah, eg, eh, aA, ei, ej, aB, ek, el, aC, em, en int32
	var aD, eo, ep, eq, aE, gH, gI, gJ, aF, er, es, aG, et, eu, aH, ev int32
	var ew, aI, ex, ey, ez, ai int32
	var eA, gK, gL, eB int64
	_, _, _, _, _, _, _, _ = eQ, eT, ff, fi, fP, f3, gG, gJ
	eC = m.G0
	b = eC - 160
	m.G0 = b
	eA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eA
	aJ = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eD
	gK = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gL
	if l3 == 0 {
		goto z
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aK < 0 {
		goto m
	}
	if aK == 0 {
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
		goto D
	case 4:
		goto ak
	default:
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 45980
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 24961
	eQ = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto am
	}
	by = O + 7248
an:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = by
	if l2 < 2 {
		goto ao
	}
	bz = 4
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bz
	eR = m.G10
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = m.Env.PyErr_Format(m, eS, O+94797, b)
	a = m.M
f:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aG == 0 {
		goto n
	}
	et = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < et {
		goto n
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eu
	if eu != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
n:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aH == 0 {
		goto o
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ev {
		goto o
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ew
	if ew != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
o:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aI == 0 {
		goto p
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ex {
		goto p
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ey
	if ey != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
p:
	ez = m.G1
	Fn6298(m, ez+45953, 941, ez+1266)
	a = m.M
	ai = 0
g:
	m.G0 = b + 160
	return ai
m:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aF == 0 {
		goto f
	}
	er = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < er {
		goto f
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = es
	if es != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	goto f
E:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aE + 45980
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aE + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aE + 24961
	gH = m.G10
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	gJ = m.Env.PyErr_Format(m, gI, aE+94797, b+80)
	a = m.M
	goto m
c:
	eU = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[80])))
	eV = *(*int32)(unsafe.Add(a, uint32(b)+148))
	c = *(*int32)(unsafe.Add(a, uint32(b)+144))
	eW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(eW)+72))
	if bB == 0 {
		goto aq
	}
	eX = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, c, bA)
	a = m.M
	j = eX
ar:
	if j != 0 {
		goto as
	}
	d = 963
	e = 0
a:
	ef = m.G1
	Fn6298(m, ef+45953, d, ef+1266)
	a = m.M
	ag = e
	ah = 0
at:
	if ag == 0 {
		goto q
	}
	eg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eg {
		goto q
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eh
	if eh != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
q:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aA == 0 {
		goto r
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ei {
		goto r
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ej
	if ej != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
r:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aB == 0 {
		goto s
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ek {
		goto s
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = el
	if el != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
s:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aC == 0 {
		goto t
	}
	em = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < em {
		goto t
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = en
	if en != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
t:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aD == 0 {
		ai = ah
		goto g
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eo {
		ai = ah
		goto g
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ep
	if ep != 0 {
		ai = ah
		goto g
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	ai = ah
	goto g
z:
	aR = 0
	switch l2 + -2 {
	case 0:
		aS = aR
		aT = aR
		goto F
	case 1:
		bq = aR
		goto G
	case 2:
		goto au
	default:
		goto al
	}
A:
	aP = 0
	eE = m.G1
	eF = Fn6398(m, l3, l1+l2<<2, b+112, aP, b+144, l2, aK, eE+45980, aP)
	a = m.M
	if eF < aP {
		goto m
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bj != 0 {
		aj = bj
		goto av
	}
	eG = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < bk {
		goto aw
	}
	eH = m.G5
	*(*int32)(unsafe.Add(a, uint32(eH))) = bk + 1
aw:
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bl
	aj = bl
av:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bm != 0 {
		ak = bm
		goto ax
	}
	eI = m.G5
	bn = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < bn {
		goto ay
	}
	eJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(eJ))) = bn + 1
ay:
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bo
	ak = bo
ax:
	if 1 < uint32(l2) {
		g = ak
		P = aj
		goto c
	}
	eK = *(*int32)(unsafe.Add(a, uint32(b+144+l2<<2)))
	if eK == 0 {
		eq = l2
		goto E
	}
	aQ = l2 + 1
	if aQ == 2 {
		g = ak
		P = aj
		goto c
	}
	eL = *(*int32)(unsafe.Add(a, uint32(b+144+aQ<<2)))
	if eL == 0 {
		eq = aQ
		goto E
	}
	g = ak
	P = aj
	goto c
B:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bi {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bi + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aO
	goto A
C:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bh {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bh + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aN
	goto B
D:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bg {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bg + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aM
	goto C
ak:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bf {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bf + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aL
	goto D
F:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bs {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bs + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bt {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bt + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aV
	if aT != 0 {
		aW = aT
		goto aF
	}
	eM = m.G5
	bu = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < bu {
		goto aG
	}
	eN = m.G5
	*(*int32)(unsafe.Add(a, uint32(eN))) = bu + 1
aG:
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bv
	aW = bv
aF:
	if aS != 0 {
		g = aS
		P = aW
		goto c
	}
	eO = m.G5
	bw = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < bw {
		goto aH
	}
	eP = m.G5
	*(*int32)(unsafe.Add(a, uint32(eP))) = bw + 1
aH:
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bx
	g = bx
	P = aW
	goto c
G:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	br = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < br {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = br + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = am
	aS = bq
	aT = am
	goto F
au:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bp {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bp + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = al
	bq = al
	goto G
am:
	by = O + 7675
	goto an
ao:
	bz = 2
	goto ap
aq:
	eY = m.Env.PyObject_GetAttr(m, c, bA)
	a = m.M
	j = eY
	goto ar
as:
	eZ = m.G12
	if j == eZ {
		goto H
	}
	e0 = m.G11
	if j == e0 {
		goto H
	}
	e1 = m.G5
	if j != e1 {
		goto aK
	}
H:
	e2 = m.G12
	bE = base.B2i32(j == e2)
aL:
	bF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bF {
		goto I
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bG
	if bG != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	if bE == 0 {
		goto aM
	}
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = an
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e4
	bH = 964
	e5 = m.G6
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	Q = Fn6282(m, e6, b+116, -2147483647, an)
	a = m.M
	if Q == an {
		d = bH
		e = an
		goto a
	}
	ao = 0
	Fn6335(m, Q, ao, ao, ao)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bI {
		d = bH
		e = ao
		goto a
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bJ
	bK = 0
	bL = 964
	if bJ != 0 {
		d = bL
		e = bK
		goto a
	}
	ec = bL
	ed = bK
	ee = Q
aN:
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
	d = ec
	e = ed
	goto a
h:
	if L == 0 {
		d = J
		e = K
		goto a
	}
	ea = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ea {
		d = J
		e = K
		goto a
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eb
	if eb != 0 {
		d = J
		e = K
		goto a
	}
	ec = J
	ed = K
	ee = L
	goto aN
u:
	d8 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < d8 {
		J = ac
		K = ad
		L = af
		goto h
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = d9
	if d9 != 0 {
		J = ac
		K = ad
		L = af
		goto h
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	J = ac
	K = ad
	L = af
	goto h
i:
	if aa == 0 {
		J = Y
		K = Z
		L = ab
		goto h
	}
	ac = Y
	ad = Z
	ae = aa
	af = ab
	goto u
d:
	d6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < d6 {
		Y = E
		Z = F
		aa = H
		ab = I
		goto i
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = d7
	if d7 != 0 {
		Y = E
		Z = F
		aa = H
		ab = I
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	Y = E
	Z = F
	aa = H
	ab = I
	goto i
J:
	be = 0
	if bc == be {
		Y = ba
		Z = bb
		aa = bd
		ab = be
		goto i
	}
	E = ba
	F = bb
	G = bc
	H = bd
	I = be
	goto d
j:
	d4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d4 {
		goto K
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d5
	if d5 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
K:
	ba = aw
	bb = ay
	bc = ax
	bd = az
	goto J
b:
	d3 = 0
	N = u
	aw = v
	ax = d3
	ay = w
	az = d3
	goto j
aK:
	bC = 0
	bD = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if bC <= bD {
		bE = bD
		goto aL
	}
	u = j
	v = 963
	w = bC
	goto b
aM:
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bM {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bM + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eV
	e7 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	bN = 0
	f = m.Env.PyObject_VectorcallMethod(m, e8, b+112, int32(-2147483645), bN)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bO {
		goto L
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	if bP != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	if f == 0 {
		d = 966
		e = bN
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e9 = m.G31
	if bQ == e9 {
		goto aP
	}
	fa = m.G30
	if bQ != fa {
		goto aQ
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bR != 2 {
		R = bR
		goto M
	}
	bS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bT {
		bU = bS
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bT + 1
	fb = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bU = fb
aR:
	aX = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(aX)))
	if bV <= 1073741823 {
		b2 = bV
		b3 = ap
		a0 = aX
		goto N
	}
	S = ap
	T = aX
O:
	b4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b4 {
		p = S
		k = T
		goto k
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b5
	if b5 == 0 {
		cb = f
		cc = S
		cd = T
		goto P
	}
	p = S
	k = T
k:
	fm = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[82])))
	fn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(fn)+76))
	if cf == 0 {
		goto aS
	}
	fo = m.T0[cf].(func(*base.Module, int32, int32, int32) int32)(m, c, ce, p)
	a = m.M
	cg = fo
aT:
	ch = 0
	if ch <= cg {
		goto aU
	}
	E = 966
	F = 0
	G = p
	H = k
	I = ch
	goto d
Q:
	dZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dZ {
		goto R
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d0
	if d0 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
R:
	gD = Fn6302(m)
	a = m.M
	if gD != 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dY
	d1 = m.G1
	if y != 0 {
		goto aW
	}
	d2 = 24961
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d1 + d2
	gE = m.G24
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = m.Env.PyErr_Format(m, gF, d1+48057, b+64)
	a = m.M
aV:
	ba = 966
	bb = 0
	bc = y
	bd = 0
	goto J
P:
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	p = cc
	k = cd
	goto k
aY:
	b6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b6 {
		goto S
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b7
	if b7 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
S:
	fj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(fj)+112))
	y = m.T0[a1].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if y != 0 {
		goto aZ
	}
	dY = 0
	goto Q
T:
	u = f
	v = 966
	w = 0
	goto b
aQ:
	h = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if h != 0 {
		goto aY
	}
	goto T
N:
	*(*int32)(unsafe.Add(a, uint32(a0))) = b2 + 1
	S = b3
	T = a0
	goto O
a0:
	aq = *(*int32)(unsafe.Add(a, uint32(f)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < b0 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = b0 + 1
a1:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	b1 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741824 <= b1 {
		S = aq
		T = aZ
		goto O
	}
	b2 = b1
	b3 = aq
	a0 = aZ
	goto N
M:
	if R < 3 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	fc = m.G1
	fd = m.G24
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = m.Env.PyErr_Format(m, fe, fc+94881, b+32)
	a = m.M
	goto T
aP:
	bW = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bW == 2 {
		goto a0
	}
	R = bW
	goto M
a2:
	aY = 0
	bX = 966
	if R < aY {
		u = f
		v = bX
		w = aY
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R
	bY = m.G1
	if R == 1 {
		goto a3
	}
	bZ = 24961
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bY + bZ
	fg = m.G24
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = m.Env.PyErr_Format(m, fh, bY+48057, b+48)
	a = m.M
	u = f
	v = bX
	w = aY
	goto b
a3:
	bZ = 95378
	goto a4
aZ:
	U = m.T0[a1].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if U == 0 {
		dY = 1
		goto Q
	}
	b8 = 0
	fk = m.T0[a1].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	fl = Fn6396(m, fk, 2)
	a = m.M
	if !(b8 <= fl) {
		E = 966
		F = b8
		G = y
		H = U
		I = h
		goto d
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b9 {
		p = y
		k = U
		goto k
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ca
	if ca != 0 {
		p = y
		k = U
		goto k
	}
	cb = h
	cc = y
	cd = U
	goto P
aS:
	fp = m.Env.PyObject_SetAttr(m, c, ce, p)
	a = m.M
	cg = fp
	goto aT
aU:
	ci = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ci {
		goto U
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cj
	if cj != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
U:
	fq = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[83])))
	fr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(fr)+76))
	if cl == 0 {
		goto a5
	}
	fs = m.T0[cl].(func(*base.Module, int32, int32, int32) int32)(m, c, ck, k)
	a = m.M
	cm = fs
a6:
	cn = 0
	if cn <= cm {
		goto a7
	}
	ac = 966
	ad = cn
	ae = k
	af = 0
	goto u
a5:
	ft = m.Env.PyObject_SetAttr(m, c, ck, k)
	a = m.M
	cm = ft
	goto a6
a7:
	co = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < co {
		goto V
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cp
	if cp != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	fu = m.G12
	if g == fu {
		goto W
	}
	fv = m.G11
	if g == fv {
		goto W
	}
	fw = m.G5
	if g != fw {
		goto a8
	}
W:
	fx = m.G12
	cs = base.B2i32(g == fx)
a9:
	if cs == 0 {
		goto ba
	}
	ct = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ct {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ct + 1
bb:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a2
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	z = m.Env.PyObject_VectorcallMethod(m, fz, b+112, int32(-2147483647), a2)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cu {
		goto X
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cv
	if cv != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
X:
	if z != 0 {
		goto bc
	}
	d = 968
	e = a2
	goto a
a8:
	cq = 0
	cr = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if cq <= cr {
		cs = cr
		goto a9
	}
	d = 967
	e = cq
	goto a
e:
	fK = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[84])))
	fL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(fL)+72))
	if cO == 0 {
		goto bd
	}
	fM = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, c, cN)
	a = m.M
	n = fM
be:
	if n != 0 {
		goto bf
	}
	d = 972
	e = 0
	goto a
Y:
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
	goto e
ba:
	fE = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[84])))
	fF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(fF)+72))
	if cD == 0 {
		goto bg
	}
	fG = m.T0[cD].(func(*base.Module, int32, int32) int32)(m, c, cC)
	a = m.M
	l = fG
bh:
	cE = 970
	if l != 0 {
		goto bi
	}
	d = cE
	e = 0
	goto a
bc:
	fA = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[84])))
	fB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(fB)+76))
	if cx == 0 {
		goto bj
	}
	fC = m.T0[cx].(func(*base.Module, int32, int32, int32) int32)(m, c, cw, z)
	a = m.M
	cy = fC
bk:
	cz = 0
	if cz <= cy {
		goto bl
	}
	u = z
	v = 968
	w = cz
	goto b
bj:
	fD = m.Env.PyObject_SetAttr(m, c, cw, z)
	a = m.M
	cy = fD
	goto bk
bl:
	cA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cA {
		goto e
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cB
	if cB == 0 {
		cM = z
		goto Y
	}
	goto e
bg:
	fH = m.Env.PyObject_GetAttr(m, c, cC)
	a = m.M
	l = fH
	goto bh
bi:
	cF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cF {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cF + 1
bm:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a3
	fI = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l
	ar = m.Env.PyObject_VectorcallMethod(m, fJ, b+112, int32(-2147483647), a3)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cG {
		goto v
	}
	a4 = cG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a4
	if a4 != 0 {
		cI = a4
		goto bn
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cH {
		goto v
	}
	cI = cH
bn:
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cJ
	if cJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	if ar == 0 {
		d = cE
		e = a3
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cK {
		goto e
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cL
	if cL != 0 {
		goto e
	}
	cM = ar
	goto Y
bd:
	fN = m.Env.PyObject_GetAttr(m, c, cN)
	a = m.M
	n = fN
	goto be
bf:
	cP = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[88])))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[89])))
	if cQ < 1 {
		goto Z
	}
	fO = *(*int32)(unsafe.Add(a, uint32(as)+16))
	if fO != 16 {
		goto Z
	}
	cR = m.G1
	cS = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[89]))) = cS
	V = *(*int32)(unsafe.Add(a, uint32(cR+882980+cS<<2)+2780))
	eB = 0
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = eB
	*(*int64)(unsafe.Add(a, uint32(V))) = eB
	fP = m.Env.PyObject_Init(m, V, as)
	a = m.M
	m.Env.PyObject_GC_Track(m, V)
	a = m.M
	A = V
bo:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = n
	cX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cX {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cX + 1
bp:
	fR = m.G2
	W = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[90])))
	fT = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[91])))
	fU = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[92])))
	fV = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[93])))
	fW = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[94])))
	t = Fn6507(m, fS, fR+3398, fT, A, fU, fV, fW)
	a = m.M
	if t == 0 {
		X = A
		goto w
	}
	cY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cY {
		goto aa
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cZ
	if cZ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aa:
	c0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c0 {
		goto ab
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c1
	if c1 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ab:
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(t)+60)))
	fY = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+60)) = uint8(fY)
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a5
	if fX == a5 {
		goto bq
	}
	fZ = m.G1
	f0 = m.G24
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	m.Env.PyErr_SetString(m, f1, fZ+49784)
	a = m.M
	c6 = a5
br:
	c7 = 0
	E = 972
	F = c7
	G = t
	H = c6
	I = c7
	goto d
bs:
	c8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c8 {
		goto ac
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c9
	if c9 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ac:
	f4 = m.G12
	if q == f4 {
		goto ad
	}
	f5 = m.G11
	if q == f5 {
		goto ad
	}
	f6 = m.G5
	if q != f6 {
		goto bt
	}
ad:
	f7 = m.G12
	dc = base.B2i32(q == f7)
bu:
	dd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dd {
		goto ae
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = de
	if de != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ae:
	if dc != 0 {
		av = 0
		goto l
	}
	f8 = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[82])))
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(f9)+72))
	if dg == 0 {
		goto bv
	}
	ga = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, c, df)
	a = m.M
	o = ga
bw:
	a7 = 973
	if o != 0 {
		goto bx
	}
	d = a7
	e = 0
	goto a
bq:
	f2 = m.G5
	f3 = Fn6320(m, t, f2, b+112)
	a = m.M
	c5 = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+60)) = uint8(c5)
	q = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if q != 0 {
		goto bs
	}
	c6 = c5
	goto br
w:
	at = 972
	c2 = m.G1
	Fn6298(m, c2+30736, at, c2+1266)
	a = m.M
	a6 = 0
	c3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < c3 {
		u = n
		v = at
		w = a6
		goto b
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = c4
	if c4 != 0 {
		u = n
		v = at
		w = a6
		goto b
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	u = n
	v = at
	w = a6
	goto b
Z:
	fQ = *(*int32)(unsafe.Add(a, uint32(as)+152))
	cT = m.T0[fQ].(func(*base.Module, int32, int32) int32)(m, as, 0)
	a = m.M
	if cT != 0 {
		A = cT
		goto bo
	}
	cU = m.G5
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < cV {
		X = cU
		goto w
	}
	cW = m.G5
	*(*int32)(unsafe.Add(a, uint32(cW))) = cV + 1
	X = cW
	goto w
bt:
	da = 0
	db = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if da <= db {
		dc = db
		goto bu
	}
	u = q
	v = 972
	w = da
	goto b
l:
	dU = m.G5
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < dV {
		dX = dU
		goto by
	}
	dW = m.G5
	*(*int32)(unsafe.Add(a, uint32(dW))) = dV + 1
	dX = dW
by:
	ag = av
	ah = dX
	goto at
bv:
	gb = m.Env.PyObject_GetAttr(m, c, df)
	a = m.M
	o = gb
	goto bw
bx:
	dh = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dh {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = dh + 1
bz:
	di = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	dj = 0
	r = m.Env.PyObject_VectorcallMethod(m, gd, b+112, int32(-2147483646), dj)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dk {
		goto x
	}
	a8 = dk + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a8
	if a8 != 0 {
		dm = a8
		goto bA
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dl {
		goto x
	}
	dm = dl
bA:
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dn
	if dn != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	if r == 0 {
		d = a7
		e = dj
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < do {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = do + 1
bB:
	dp = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	dq = 0
	i = m.Env.PyObject_VectorcallMethod(m, gf, b+112, int32(-2147483646), dq)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dr {
		goto y
	}
	a9 = dr + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a9
	if a9 != 0 {
		dt = a9
		goto bC
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ds {
		goto y
	}
	dt = ds
bC:
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = du
	if du != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	if i == 0 {
		d = a7
		e = dq
		goto a
	}
	gg = m.G1
	dv = 975
	au = m.Env.PyObject_Str(m, i)
	a = m.M
	if au == 0 {
		d = dv
		e = i
		goto a
	}
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[99])))
	gi = *(*int32)(unsafe.Add(a, uint32(au)+4))
	gj = m.G20
	if gi == gj {
		s = au
		goto af
	}
	dw = Fn6400(m, au, gh)
	a = m.M
	if dw != 0 {
		s = dw
		goto af
	}
	d = dv
	e = i
	goto a
af:
	gk = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[83])))
	gl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(gl)+72))
	if dy == 0 {
		goto bD
	}
	gm = m.T0[dy].(func(*base.Module, int32, int32) int32)(m, c, dx)
	a = m.M
	B = gm
bE:
	dz = 0
	dA = 975
	if B != 0 {
		goto bF
	}
	N = s
	aw = dA
	ax = 0
	ay = i
	az = dz
	goto j
bD:
	gn = m.Env.PyObject_GetAttr(m, c, dx)
	a = m.M
	B = gn
	goto bE
bF:
	gp = m.G1
	gq = Fn6508(m, B)
	a = m.M
	gr = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[100])))
	x = Fn6400(m, gq, gr)
	a = m.M
	if x == 0 {
		N = s
		aw = dA
		ax = 0
		ay = i
		az = B
		goto j
	}
	dB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dB {
		goto ag
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dC
	if dC != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ag:
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gt
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	dD = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = x
	gu = *(*int32)(unsafe.Add(a, uint32(s)+8))
	gv = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(x)+16))
	dF = 25
	dG = 31
	dH = 2
	dI = 7
	C = Fn6401(m, b+112, 3, gu+gv+1, dE<<(uint(dF)%32)>>(uint(dG)%32)+int32(uint32(dE)>>(uint(dH)%32))&dI|(dD<<(uint(dF)%32)>>(uint(dG)%32)+int32(uint32(dD)>>(uint(dH)%32))&dI))
	a = m.M
	if C == 0 {
		N = s
		aw = 974
		ax = x
		ay = i
		az = dz
		goto j
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dJ {
		goto ah
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dK
	if dK != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ah:
	dL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dL {
		goto ai
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dM
	if dM != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ai:
	gw = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[84])))
	gx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(gx)+72))
	if dO == 0 {
		goto bG
	}
	gy = m.T0[dO].(func(*base.Module, int32, int32) int32)(m, c, dN)
	a = m.M
	D = gy
bH:
	if D != 0 {
		goto bI
	}
	ac = 974
	ad = i
	ae = C
	af = 0
	goto u
bG:
	gz = m.Env.PyObject_GetAttr(m, c, dN)
	a = m.M
	D = gz
	goto bH
bI:
	dP = 0
	gA = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[102])))
	gC = m.Env.PyObject_SetItem(m, D, gB, C)
	a = m.M
	if !(dP <= gC) {
		E = 974
		F = i
		G = D
		H = C
		I = dP
		goto d
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dQ {
		goto aj
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dR
	if dR != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aj:
	dS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dS {
		av = i
		goto l
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dT
	if dT != 0 {
		av = i
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	av = i
	goto l
aW:
	d2 = 95378
	goto aX
}
func Fn6531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bV, b, ap, bW, H, aq, W, ar, X, as, Y, bX, bY, Z, at, aa int32
	var au, I, bZ, b0, b1, ab, b2, b3, av, ac, ad, aw, b4, ax, ay, ae int32
	var q, r, b5, b6, b7, b8, az, aA, aB, b9, af, ca, A, aC, aD, cb int32
	var cc, cd, aE, h, ce, aF, cf, aG, cg, ch, i, ag, aH, aI, ci, cj int32
	var ah, ai, aJ, aK, aL, aM, s, aN, B, aO, aP, c, aQ, aR, aS, aT int32
	var ck, cl, cm, cn, aU, aV, co, cp, d, cq, aW, aj, J, cr, cs, ct int32
	var aX, e, cu, aY, cv, aZ, cw, cx, k, a0, t, a1, a2, cy, K, cz int32
	var cA, cB, a3, j, a4, a5, ak, cC, cD, cE, a6, cF, cG, a7, a8, a9 int32
	var ba, bb, C, bc, bd, be, bf, cH, cI, al, am, bg, bh, bi, bj, an int32
	var bk, bl, D, E, bm, bn, bo, bp, bq, ao, br, bs, bt, bu, bv, bw int32
	var bx, u, v, w, x, by, bz, L, N, O, P, Q, bA, bB, l, n int32
	var o, p, bC, bD, bE, bF, bG, bH, bI, f, g, bJ, y, z, bK, bL int32
	var R, bM, bN, S, bO, bP, F, T, cJ, cK, cL, U, bQ, bR, V, bS int32
	var bT, bU, G int32
	var cM int64
	_, _ = b1, cL
	bV = m.G0
	b = bV - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ap = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bW
	cM = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cM
	if l3 == 0 {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto d
	}
	if H == 0 {
		goto o
	}
	aq = l1 + l2<<2
	switch l2 {
	case 0:
		goto H
	case 1:
		goto p
	case 2:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 48875
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 24961
	bZ = m.G10
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, I+94797, b)
	a = m.M
e:
	V = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if V == 0 {
		goto h
	}
	bS = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bS {
		goto h
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bT
	if bT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
h:
	bU = m.G1
	Fn6298(m, bU+48848, 1338, bU+1266)
	a = m.M
	G = 0
f:
	m.G0 = b + 112
	return G
d:
	U = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if U == 0 {
		goto e
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bQ {
		goto e
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bR
	if bR != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 48875
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 24961
	cJ = m.G10
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, T+94797, b+32)
	a = m.M
	goto d
K:
	F = q + 2
	goto b
L:
	F = q + 3
	goto b
g:
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	b9 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[105])))
	af = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[106])))
	ca = *(*int32)(unsafe.Add(a, uint32(af)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, b9, af, ca)
	a = m.M
	if A == 0 {
		goto M
	}
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aC {
		h = A
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aC + 1
	h = A
q:
	ce = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[107])))
	cf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if aG == 0 {
		goto N
	}
	cg = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, h, aF)
	a = m.M
	i = cg
O:
	if i != 0 {
		goto P
	}
	ag = 0
	L = h
	N = ag
	O = ag
	P = 1341
	Q = ag
Q:
	bA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bA {
		l = N
		n = O
		o = P
		p = Q
		goto i
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bB
	if bB != 0 {
		l = N
		n = O
		o = P
		p = Q
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	l = N
	n = O
	o = P
	p = Q
i:
	if p == 0 {
		goto j
	}
	bC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bC {
		goto j
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bD
	if bD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	if l == 0 {
		f = n
		g = o
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bE {
		f = n
		g = o
		goto a
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bF
	if bF != 0 {
		f = n
		g = o
		goto a
	}
	bG = l
	bH = n
	bI = o
R:
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	f = bH
	g = bI
a:
	bJ = m.G1
	Fn6298(m, bJ+48848, g, bJ+1266)
	a = m.M
	y = 0
	z = f
r:
	if z == 0 {
		goto k
	}
	bK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bK {
		goto k
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bL
	if bL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R == 0 {
		goto l
	}
	bM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bM {
		goto l
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bN
	if bN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
l:
	S = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if S == 0 {
		G = y
		goto f
	}
	bO = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bO {
		G = y
		goto f
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bP
	if bP != 0 {
		G = y
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	G = y
	goto f
s:
	av = (2 - l2) & 3
	if av == 0 {
		ae = l2
		goto S
	}
	ac = l2
	ad = b + 64 + l2<<2
	aw = av
T:
	b4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if b4 == 0 {
		F = ac
		goto b
	}
	ax = ac + 1
	ay = aw + -1
	if ay != 0 {
		ac = ax
		ad = ad + 4
		aw = ay
		goto T
	}
	ae = ax
S:
	if uint32(l2+1) < 3 {
		goto g
	}
	q = ae
	r = b + 64 + ae<<2
U:
	b5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if b5 == 0 {
		F = q
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if b6 != 0 {
		goto V
	}
	F = q + 1
	goto b
H:
	ab = 0
	b2 = m.G1
	b3 = Fn6398(m, l3, aq, b+80, ab, b+64, l2, H, b2+48875, ab)
	a = m.M
	if b3 < ab {
		goto d
	}
	goto s
o:
	if l2 != 2 {
		goto J
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < at {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = at + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < au {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = au + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	goto g
p:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < as {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = as + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	Y = 0
	bX = m.G1
	bY = Fn6398(m, l3, aq, b+80, Y, b+64, l2, H, bX+48875, Y)
	a = m.M
	if bY < Y {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto s
I:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ar {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ar + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	goto p
V:
	b7 = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if b7 == 0 {
		goto K
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if b8 == 0 {
		goto L
	}
	az = q + 4
	if az != 2 {
		q = az
		r = r + 16
		goto U
	}
	goto g
m:
	f = 0
	g = 1341
	goto a
M:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto aa
	}
	cb = m.G15
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_GivenExceptionMatches(m, aD, cc)
	a = m.M
	if cd == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	aE = Fn6301(m, af)
	a = m.M
	if aE == 0 {
		goto m
	}
	h = aE
	goto q
N:
	ch = m.Env.PyObject_GetAttr(m, h, aF)
	a = m.M
	i = ch
	goto O
P:
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aH {
		goto t
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aI
	if aI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	ci = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cj = m.G21
	if ci == cj {
		goto ab
	}
	s = 0
	aN = b + 84
	B = i
	aO = -2147483647
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	aP = 0
	c = Fn6282(m, B, aN, aO, aP)
	a = m.M
	if s == aP {
		goto n
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aQ {
		goto n
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aR
	if aR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aS {
		goto u
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aT
	if aT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
u:
	if c == 0 {
		goto m
	}
	ck = m.G12
	if c == ck {
		goto v
	}
	cl = m.G11
	if c == cl {
		goto v
	}
	cm = m.G5
	if c != cm {
		goto ad
	}
v:
	cn = m.G12
	aV = base.B2i32(c == cn)
ae:
	if aV == 0 {
		goto af
	}
	co = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[108])))
	d = Fn6279(m, cp)
	a = m.M
	if d != 0 {
		goto ag
	}
	f = c
	g = 1343
	goto a
ab:
	ah = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aJ {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aJ + 1
ah:
	aK = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aK {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aK + 1
ai:
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aL {
		goto w
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aM
	if aM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	s = ai
	aN = b + 80
	B = ah
	aO = 2
	goto ac
ad:
	aU = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aU {
		aV = aU
		goto ae
	}
	f = c
	g = 1342
	goto a
c:
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < by {
		goto x
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bz
	if bz != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	if u == 0 {
		l = v
		n = c
		o = w
		p = x
		goto i
	}
	L = u
	N = v
	O = c
	P = w
	Q = x
	goto Q
y:
	bx = 0
	u = bx
	v = bx
	w = aW
	x = aj
	goto c
z:
	u = e
	v = t
	w = 1344
	x = 0
	goto c
af:
	bu = m.G5
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < bv {
		y = bu
		z = c
		goto r
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = bv + 1
	y = bw
	z = c
	goto r
ag:
	cq = m.G1
	aW = 1343
	aj = 0
	J = m.Env.PyObject_Repr(m, aB)
	a = m.M
	if J == aj {
		goto y
	}
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[99])))
	cs = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ct = m.G20
	if cs == ct {
		e = J
		goto aj
	}
	aX = Fn6400(m, J, cr)
	a = m.M
	if aX == 0 {
		goto y
	}
	e = aX
aj:
	cu = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[109])))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cv)+72))
	if aZ == 0 {
		goto ak
	}
	cw = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, c, aY)
	a = m.M
	k = cw
al:
	if k != 0 {
		goto am
	}
	u = e
	v = 0
	w = 1344
	x = aj
	goto c
ak:
	cx = m.Env.PyObject_GetAttr(m, c, aY)
	a = m.M
	k = cx
	goto al
am:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	a0 = 0
	t = Fn6282(m, k, b+80|4, -2147483648, a0)
	a = m.M
	if t == 0 {
		u = e
		v = a0
		w = 1344
		x = k
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a1 {
		goto A
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a2
	if a2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	cy = m.G1
	K = m.Env.PyObject_Repr(m, t)
	a = m.M
	if K == 0 {
		goto z
	}
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[99])))
	cA = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cB = m.G20
	if cA == cB {
		j = K
		goto an
	}
	a3 = Fn6400(m, K, cz)
	a = m.M
	if a3 == 0 {
		goto z
	}
	j = a3
an:
	a4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a4 {
		goto B
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a5
	if a5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
B:
	ak = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	cF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	a8 = 25
	a9 = 31
	ba = 2
	bb = 7
	C = Fn6401(m, b+80, 5, cF+cG+56, a7<<(uint(a8)%32)>>(uint(a9)%32)+int32(uint32(a7)>>(uint(ba)%32))&bb|(a6<<(uint(a8)%32)>>(uint(a9)%32)+int32(uint32(a6)>>(uint(ba)%32))&bb))
	a = m.M
	if C == 0 {
		u = e
		v = 0
		w = aW
		x = j
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bc {
		goto C
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bd
	if bd != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	be = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < be {
		goto D
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bf
	if bf != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	cH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cI = m.G21
	if cH == cI {
		goto ao
	}
	an = 0
	bk = -2147483647
	bl = b + 76
	D = d
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	E = Fn6282(m, D, bl, bk, 0)
	a = m.M
	Fn6265(m, an)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bm {
		goto E
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bn
	if bn != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
E:
	bo = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bo {
		goto F
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bp
	if bp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
F:
	bq = 1343
	if E == 0 {
		f = c
		g = bq
		goto a
	}
	ao = 0
	Fn6335(m, E, ao, ao, ao)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < br {
		f = c
		g = bq
		goto a
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bs
	bt = 1343
	if bs != 0 {
		f = c
		g = bt
		goto a
	}
	bG = E
	bH = c
	bI = bt
	goto R
ao:
	al = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bg {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bg + 1
aq:
	bh = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bh {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bh + 1
ar:
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bi {
		goto G
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bj
	if bj != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	an = am
	bk = 2
	bl = b + 72
	D = al
	goto ap
}
func Fn7925(m *base.Module, l0 int32) int32 {
	a := m.M
	var eg, h, eh, bm, ei, ej, ek, bn, bo, aB, aS, bp, bq, br, bs, bt int32
	var bu, aT, el, em, en, eo, aU, bv, aV, bw, ep, bx, aW, eq, by, er int32
	var bz, bA, bB, bC, bD, bE, bF, aX, q, X, bG, bH, aY, es, et, R int32
	var aC, I, eu, ev, bI, bJ, ew, bK, bL, aZ, Y, ex, ey, a0, aD, a1 int32
	var a2, aE, aF, a3, aG, a4, a5, ez, eA, bM, bN, aH, eB, aI, bO, bP int32
	var eC, bQ, bR, eD, z, bS, eE, bT, eF, bU, eG, bV, eH, bW, eI, bX int32
	var eJ, bY, eK, bZ, b0, b1, a6, b2, eL, eM, eN, b3, a7, eO, b4, eP int32
	var b5, Z, b6, b7, b8, b9, eQ, eR, ca, eS, eT, eU, eV, a8, eW, eX int32
	var eY, eZ, a9, e0, e1, cb, e2, e3, e4, e5, e6, e7, S, e8, e9, T int32
	var cc, fa, fb, fc, cd, ce, ba, fd, bb, fe, ff, J, cf, fg, cg, U int32
	var ch, ci, cj, bc, fh, fi, fj, ck, cl, cm, cn, fk, co, i, cp, aJ int32
	var c, cq, cr, cs, d, ct, bd, cu, fl, fm, b, cv, fn, fo, cw, cx int32
	var cy, e, cz, aa, fp, fq, fr, fs, A, ft, fu, fv, fw, cA, fx, fy int32
	var cB, cC, cD, cE, cF, ab, fz, fA, fB, fC, B, fD, fE, fF, fG, cG int32
	var fH, fI, cH, cI, cJ, cK, cL, ac, fJ, fK, fL, fM, C, fN, fO, fP int32
	var fQ, cM, fR, fS, cN, cO, cP, cQ, cR, ad, fT, fU, fV, fW, D, fX int32
	var fY, fZ, f0, cS, f1, f2, cT, cU, cV, cW, cX, ae, f3, f4, f5, f6 int32
	var E, f7, f8, f9, ga, cY, gb, gc, cZ, c0, c1, c2, c3, af, gd, ge int32
	var gf, gg, x, gh, gi, gj, gk, gl, c4, gm, gn, c5, c6, c7, c8, c9 int32
	var ag, gp, gq, gr, gs, F, gt, gu, gv, gw, da, gx, gy, db, dc, dd int32
	var de, aK, be, gz, gA, V, ah, gB, gC, gD, gE, K, gF, gG, L, df int32
	var dg, dh, di, gH, gI, gJ, dj, gK, gL, dk, dl, dm, dn, do, ai, gM int32
	var gN, gO, gP, G, gQ, gR, gS, gT, dp, gU, gV, dq, dr, ds, dt, du int32
	var aj, gW, gX, gY, gZ, y, g0, g1, bf, dv, g2, g3, g4, dw, g5, g6 int32
	var dx, dy, dz, dA, g7, g8, H, g9, dB, dC, dD, dE, ha, hb, hc, dF int32
	var dG, dH, dI, dJ, dK, dL, dM, W, dN, dO, hd, he, hf, dP, dQ, dR int32
	var j, k, l, n, o, ak, al, am, an, ao, ap, r, s, p, t, u int32
	var v, w, dS, dT, aq, ar, as, at, au, av, dU, dV, aw, ax, ay, az int32
	var aA, aL, aM, aN, aO, aP, dW, dX, N, O, P, Q, dY, dZ, d0, d1 int32
	var aQ, d2, d3, d4, bg, bh, d5, d6, hg, hh, hi, bi, bj, d7, d8, d9 int32
	var ea, f, g, hj, eb, hk, hl, bk, ec, aR, hm, ed, ee, hn, ho, hp int32
	var hq, hr, hs, ef, bl int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = ep, ft, fD, fN, fX, f7, gh, gi, gt, gF, gG, gQ, g0, g9
	eg = m.G0
	h = eg - 256
	m.G0 = h
	eh = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[113])))
	if bm == 0 {
		goto Q
	}
	if bm != l0 {
		goto R
	}
	bl = 0
l:
	m.G0 = h + 256
	return bl
Q:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bn {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bn + 1
S:
	bo = m.G1
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[113]))) = l0
	aB = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[114]))) = aB
	aS = 0
	if aB != 0 {
		goto T
	}
	f = aS
	g = 1
a:
	hj = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[113])))
	if eb == 0 {
		goto U
	}
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[114])))
	if f^1|base.B2i32(hl == 0) != 0 {
		aR = eb
		goto V
	}
	bk = m.G1
	Fn7941(m, bk+6896, g, bk+1111)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[113])))
	if ec == 0 {
		goto e
	}
	aR = ec
V:
	hm = m.G1
	*(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[113]))) = 0
	ed = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ed {
		goto e
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ee
	if ee != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
e:
	hr = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[113])))
	if hs != 0 {
		goto W
	}
	ef = -1
X:
	bl = ef
	goto l
R:
	ei = m.G1
	ej = m.G6
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	m.Env.PyErr_SetString(m, ek, ei+87591)
	a = m.M
	bl = -1
	goto l
T:
	bp = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bp {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bp + 1
Y:
	bq = m.G1
	br = m.Env.PyImport_AddModuleRef(m, bq+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[115]))) = br
	if br == 0 {
		f = aS
		g = 1
		goto a
	}
	bs = m.G1
	bt = m.Env.PyImport_AddModuleRef(m, bs+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[116]))) = bt
	if bt == 0 {
		f = aS
		g = 1
		goto a
	}
	bu = 0
	aT = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[113])))
	em = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[115])))
	en = m.Env.PyObject_SetAttrString(m, el, aT+76223, em)
	a = m.M
	if !(bu <= en) {
		f = bu
		g = 1
		goto a
	}
	eo = m.G7
	aU = *(*int32)(unsafe.Add(a, uint32(eo)))
	if aU&-65536 == 51314688 {
		goto Z
	}
	bv = 16
	*(*int32)(unsafe.Add(a, uint32(h+32))) = int32(uint32(aU) >> 24)
	*(*int32)(unsafe.Add(a, uint32(h+36))) = int32(uint32(aU)>>(uint(bv)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 64424509443
	aV = m.G1
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aV + 6901
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = aV + 49329
	bw = h + 48
	ep = m.Env.PyOS_snprintf(m, bw, int32(200), aV+66380, h+bv)
	a = m.M
	bx = 1
	aW = 0
	eq = m.Env.PyErr_WarnEx(m, aW, bw, bx)
	a = m.M
	if eq < aW {
		f = aW
		g = bx
		goto a
	}
Z:
	by = 0
	er = m.G1
	bz = m.Env.PyTuple_New(m, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[117]))) = bz
	if bz == 0 {
		f = by
		g = 1
		goto a
	}
	bA = 0
	bB = m.G1
	bC = m.Env.PyBytes_FromStringAndSize(m, bB+95378, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[118]))) = bC
	if bC == 0 {
		f = bA
		g = 1
		goto a
	}
	bD = 0
	bE = m.G1
	bF = m.Env.PyUnicode_FromStringAndSize(m, bE+95378, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[119]))) = bF
	if bF == 0 {
		f = bD
		g = 1
		goto a
	}
	aX = 0
	q = m.Env.PyBytes_FromStringAndSize(m, aX, int32(1930))
	a = m.M
	if q == aX {
		f = aX
		g = 1
		goto a
	}
	X = q + 16
	bG = 0
	bH = bG
	aY = bG
aa:
	es = m.G1
	et = int32(*(*uint8)(unsafe.Add(a, uint32(es+416848+aY))))
	R = bH
	aC = et | 65280
	I = aY + 1
ab:
	if aC&1 == 0 {
		goto ac
	}
	eu = m.G1
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(eu+416848+I))))
	*(*uint8)(unsafe.Add(a, uint32(X+R))) = uint8(ev)
	bI = 1
	aE = R + bI
	aF = I + bI
ad:
	if 1930 <= uint32(aE) {
		goto ae
	}
	if aC&512 == 0 {
		bH = aE
		aY = aF
		goto aa
	}
	R = aE
	aC = int32(uint32(aC) >> 1)
	I = aF
	goto ab
ae:
	if aF != 1162 {
		goto af
	}
	a3 = 0
	aG = a3
	a4 = a3
	a5 = a3
ag:
	ez = m.G1
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(ez+416608+aG))))
	bM = eA & 2047
	bN = 0
	aH = m.Env.PyUnicode_DecodeUTF8(m, X+a4, bM, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = aH
	if aH == bN {
		aI = aH
		goto m
	}
	if uint32(a5) < 6 {
		aI = aH
		goto m
	}
	m.Env.PyUnicode_InternInPlace(m, h+48)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(h)+48))
	aI = eB
m:
	if aI != 0 {
		goto ah
	}
	bO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bO {
		goto n
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bP
	if bP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	f = 0
	g = 1
	goto a
ac:
	bJ = I + 2
	ew = m.G1
	bK = ew + 416848 + I
	bL = int32(*(*int8)(unsafe.Add(a, uint32(bK))))
	aZ = bL & 255
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(bK+1))))
	if bL <= -1 {
		goto ai
	}
	a0 = bJ
	aD = Y
	a1 = aZ
o:
	a2 = aD + 3
	if a2 == 0 {
		goto aj
	}
	base.MemoryCopy(m, X+R, X+(R-(a1+aD))+-3, a2)
aj:
	aE = a2 + R
	aF = a0
	goto ad
ai:
	if !(base.I32_extend8_s(Y) < 0) {
		a0 = bJ
		aD = Y & 31
		a1 = Y<<2&384 + aZ
		goto o
	}
	ex = m.G1
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(ex+416848+I+2))))
	a0 = I + 3
	aD = ey
	a1 = Y<<7&16256 + aZ
	goto o
p:
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	f = d9
	g = ea
	goto a
af:
	hg = m.G1
	hh = m.G6
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	m.Env.PyErr_SetString(m, hi, hg+64509)
	a = m.M
	bi = 0
	bj = 1
	d7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < d7 {
		f = bi
		g = bj
		goto a
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = d8
	if d8 != 0 {
		f = bi
		g = bj
		goto a
	}
	d9 = bi
	ea = bj
	goto p
ak:
	eD = m.G1
	z = X + bQ
	bS = m.Env.PyBytes_FromStringAndSize(m, z, int32(15))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[120]))) = bS
	if bS == 0 {
		goto f
	}
	eE = m.G1
	bT = m.Env.PyBytes_FromStringAndSize(m, z+15, int32(21))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[121]))) = bT
	if bT == 0 {
		goto f
	}
	eF = m.G1
	bU = m.Env.PyBytes_FromStringAndSize(m, z+36, int32(19))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[122]))) = bU
	if bU == 0 {
		goto f
	}
	eG = m.G1
	bV = m.Env.PyBytes_FromStringAndSize(m, z+55, int32(19))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[123]))) = bV
	if bV == 0 {
		goto f
	}
	eH = m.G1
	bW = m.Env.PyBytes_FromStringAndSize(m, z+74, int32(23))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[124]))) = bW
	if bW == 0 {
		goto f
	}
	eI = m.G1
	bX = m.Env.PyBytes_FromStringAndSize(m, z+97, int32(13))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[125]))) = bX
	if bX == 0 {
		goto f
	}
	eJ = m.G1
	bY = m.Env.PyBytes_FromStringAndSize(m, z+110, int32(15))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[126]))) = bY
	if bY == 0 {
		goto f
	}
	eK = m.G1
	bZ = m.Env.PyBytes_FromStringAndSize(m, z+125, int32(41))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[127]))) = bZ
	if bZ == 0 {
		goto f
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b0 {
		goto q
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b1
	if b1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	a6 = 128
al:
	b2 = 1
	eL = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(eL+896948+a6)))
	eN = m.Env.PyObject_Hash(m, eM)
	a = m.M
	if eN == -1 {
		goto am
	}
	b3 = a6 + 4
	if b3 == 400 {
		goto an
	}
	a6 = b3
	goto al
ah:
	eC = m.G1
	*(*int32)(unsafe.Add(a, uint32(eC+896948+aG+128))) = aI
	bQ = a4 + bM
	bR = a5 + 1
	if bR != 60 {
		aG = aG + 4
		a4 = bQ
		a5 = bR
		goto ag
	}
	goto ak
f:
	bg = 0
	bh = 1
	d5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < d5 {
		f = bg
		g = bh
		goto a
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = d6
	if d6 == 0 {
		d9 = bg
		ea = bh
		goto p
	}
	f = bg
	g = bh
	goto a
an:
	a7 = 0
	eO = m.G1
	b4 = m.Env.PyLong_FromLong(m, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[128]))) = b4
	if b4 == a7 {
		f = a7
		g = b2
		goto a
	}
	eP = m.G8
	*(*int32)(unsafe.Add(a, uint32(h))) = eP
	b5 = 1
	Z = m.Env.PyTuple_Pack(m, b5, h)
	a = m.M
	if Z == 0 {
		goto ao
	}
	b6 = m.G1
	b7 = Fn7926(m, 0, b6+755232, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[129]))) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b8 {
		ca = b7
		goto ap
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b9
	if b9 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aq:
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[129])))
	ca = eR
ap:
	if ca != 0 {
		goto r
	}
ao:
	eS = m.Env.PyErr_Occurred(m)
	a = m.M
	if eS == 0 {
		goto r
	}
	f = 1
	g = b5
	goto a
am:
	f = 0
	g = b2
	goto a
r:
	eT = m.Env.PyErr_Occurred(m)
	a = m.M
	if eT != 0 {
		goto d
	}
	eU = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[130])))
	if eV == 0 {
		goto ar
	}
	a8 = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[113])))
	eX = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[131])))
	eY = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[132])))
	eZ = m.Env.PyObject_SetAttr(m, eW, eX, eY)
	a = m.M
	if eZ < 0 {
		goto d
	}
ar:
	a9 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if a9 == 0 {
		goto d
	}
	e0 = m.G1
	e1 = m.Env.PyDict_GetItemString(m, a9, e0+6901)
	a = m.M
	if e1 != 0 {
		goto as
	}
	cb = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[113])))
	e3 = m.Env.PyDict_SetItemString(m, a9, cb+6901, e2)
	a = m.M
	if e3 < 0 {
		goto d
	}
as:
	e4 = Fn7927(m)
	a = m.M
	if e4 < 0 {
		goto d
	}
	e5 = Fn7928(m)
	a = m.M
	if e5 < 0 {
		goto d
	}
	e6 = Fn7929(m)
	a = m.M
	if e6 < 0 {
		goto d
	}
	e7 = Fn7930(m)
	a = m.M
	if e7 < 0 {
		goto d
	}
	S = 0
	e8 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[133])))
	T = Fn7931(m, e9, S, S, S, S)
	a = m.M
	if T == S {
		goto d
	}
	cc = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[114])))
	fb = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[133])))
	fc = m.Env.PyDict_SetItem(m, fa, fb, T)
	a = m.M
	if 0 <= fc {
		goto at
	}
	ch = 1
	ci = T
au:
	cj = 0
	j = ch
	k = ci
	l = S
	n = cj
	o = cj
b:
	ak = 0
	al = j
	am = k
	an = l
	ao = n
	ap = o
g:
	r = ak
	s = al
	p = am
	t = an
	u = ao
	v = ap
	w = 0
c:
	dS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dS {
		goto s
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dT
	if dT != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	if t == 0 {
		aw = r
		ax = s
		ay = u
		az = v
		aA = w
		goto h
	}
	aq = r
	ar = s
	as = t
	at = u
	au = v
	av = w
t:
	dU = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dU {
		aw = aq
		ax = ar
		ay = at
		az = au
		aA = av
		goto h
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dV
	if dV != 0 {
		aw = aq
		ax = ar
		ay = at
		az = au
		aA = av
		goto h
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	aw = aq
	ax = ar
	ay = at
	az = au
	aA = av
h:
	if az == 0 {
		N = aw
		O = ax
		P = ay
		Q = aA
		goto i
	}
	aL = aw
	aM = ax
	aN = ay
	aO = az
	aP = aA
av:
	dW = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dW {
		N = aL
		O = aM
		P = aN
		Q = aP
		goto i
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dX
	if dX != 0 {
		N = aL
		O = aM
		P = aN
		Q = aP
		goto i
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	N = aL
	O = aM
	P = aN
	Q = aP
i:
	if P == 0 {
		goto j
	}
	dY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dY {
		goto j
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dZ
	if dZ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
j:
	if N == 0 {
		goto k
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d0 {
		goto k
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d1
	if d1 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
k:
	aQ = 1
	if Q == 0 {
		f = aQ
		g = O
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < d2 {
		f = aQ
		g = O
		goto a
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = d3
	if d3 != 0 {
		f = aQ
		g = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	f = aQ
	g = O
	goto a
d:
	d4 = 1
	f = d4
	g = d4
	goto a
aw:
	bc = 0
	fh = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[114])))
	fj = m.Env.PyDict_SetItem(m, fi, cg, U)
	a = m.M
	if bc <= fj {
		goto ax
	}
	j = cf
	k = J
	l = U
	n = bc
	o = 0
	goto b
at:
	cd = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cd {
		goto u
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ce
	if ce != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
u:
	ba = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = fd
	bb = 1
	fe = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[135])))
	ff = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[136])))
	J = Fn7931(m, fe, h+48, bb, ff, bb)
	a = m.M
	if J == 0 {
		f = bb
		g = 3
		goto a
	}
	cf = 3
	fg = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[134])))
	U = Fn7932(m, J, cg)
	a = m.M
	if U != 0 {
		goto aw
	}
	ch = cf
	ci = J
	goto au
ax:
	ck = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ck {
		goto v
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cl
	if cl != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
v:
	cm = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cm {
		goto w
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cn
	if cn != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
w:
	fk = m.G20
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = fk
	co = 1
	i = m.Env.PyTuple_FromArray(m, h+48, co)
	a = m.M
	if i == 0 {
		f = co
		g = 7
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cp {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cp + 1
ay:
	aJ = 7
	c = Fn7933(m, i)
	a = m.M
	if c == 0 {
		j = aJ
		k = i
		l = i
		n = bc
		o = 0
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cq {
		goto x
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cr
	if cr != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	cs = 0
	d = Fn7934(m, c)
	a = m.M
	if d == 0 {
		ct = 0
		ak = cs
		al = aJ
		am = i
		an = ct
		ao = ct
		ap = c
		goto g
	}
	bd = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[137])))
	fl = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[138])))
	fm = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[139])))
	b = Fn7935(m, d, c, cu, cu, fl, fm)
	a = m.M
	if b == 0 {
		ak = cs
		al = aJ
		am = i
		an = d
		ao = 0
		ap = c
		goto g
	}
	if c == i {
		goto az
	}
	cv = 0
	fn = m.G1
	fo = m.Env.PyDict_SetItemString(m, b, fn+76538, i)
	a = m.M
	if fo < cv {
		ak = cv
		al = aJ
		am = i
		an = d
		ao = b
		ap = c
		goto g
	}
az:
	cw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cw {
		goto y
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cx
	if cx != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	cy = 0
	e = m.Env.PyList_New(m, cy)
	a = m.M
	if e == 0 {
		aq = cy
		ar = 7
		as = d
		at = b
		au = c
		av = 0
		goto t
	}
	cz = 67
	aa = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[140])))
	fq = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[138])))
	fr = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[114])))
	fs = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[141])))
	A = Fn7936(m, aa+755072, fp, fq, fr, fs)
	a = m.M
	if A == 0 {
		j = cz
		k = e
		l = d
		n = b
		o = c
		goto b
	}
	ft = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	fu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fv = m.G9
	fw = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[142])))
	if fu != fv {
		goto aA
	}
	fx = m.Env.PyDict_SetItem(m, b, cA, A)
	a = m.M
	cB = fx
aB:
	cC = 0
	if cB < cC {
		r = A
		s = cz
		p = e
		t = d
		u = b
		v = c
		w = cC
		goto c
	}
	cD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cD {
		goto z
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cE
	if cE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	cF = 70
	ab = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[143])))
	fA = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[138])))
	fB = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[114])))
	fC = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[144])))
	B = Fn7936(m, ab+755088, fz, fA, fB, fC)
	a = m.M
	if B == 0 {
		j = cF
		k = e
		l = d
		n = b
		o = c
		goto b
	}
	fD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	fE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fF = m.G9
	fG = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[145])))
	if fE != fF {
		goto aC
	}
	fH = m.Env.PyDict_SetItem(m, b, cG, B)
	a = m.M
	cH = fH
aD:
	cI = 0
	if cH < cI {
		r = B
		s = cF
		p = e
		t = d
		u = b
		v = c
		w = cI
		goto c
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cJ {
		goto A
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cK
	if cK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	cL = 73
	ac = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[146])))
	fK = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[138])))
	fL = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[114])))
	fM = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[147])))
	C = Fn7936(m, ac+755104, fJ, fK, fL, fM)
	a = m.M
	if C == 0 {
		j = cL
		k = e
		l = d
		n = b
		o = c
		goto b
	}
	fN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	fO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fP = m.G9
	fQ = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[148])))
	if fO != fP {
		goto aE
	}
	fR = m.Env.PyDict_SetItem(m, b, cM, C)
	a = m.M
	cN = fR
aF:
	cO = 0
	if cN < cO {
		r = C
		s = cL
		p = e
		t = d
		u = b
		v = c
		w = cO
		goto c
	}
	cP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cP {
		goto B
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cQ
	if cQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
B:
	cR = 76
	ad = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[149])))
	fU = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[138])))
	fV = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[114])))
	fW = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[150])))
	D = Fn7936(m, ad+755120, fT, fU, fV, fW)
	a = m.M
	if D == 0 {
		j = cR
		k = e
		l = d
		n = b
		o = c
		goto b
	}
	fX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	fY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fZ = m.G9
	f0 = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[151])))
	if fY != fZ {
		goto aG
	}
	f1 = m.Env.PyDict_SetItem(m, b, cS, D)
	a = m.M
	cT = f1
aH:
	cU = 0
	if cT < cU {
		r = D
		s = cR
		p = e
		t = d
		u = b
		v = c
		w = cU
		goto c
	}
	cV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cV {
		goto C
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cW
	if cW != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
C:
	cX = 79
	ae = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[152])))
	f4 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[138])))
	f5 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[114])))
	f6 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[153])))
	E = Fn7936(m, ae+755136, f3, f4, f5, f6)
	a = m.M
	if E == 0 {
		j = cX
		k = e
		l = d
		n = b
		o = c
		goto b
	}
	f7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f9 = m.G9
	ga = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[154])))
	if f8 != f9 {
		goto aI
	}
	gb = m.Env.PyDict_SetItem(m, b, cY, E)
	a = m.M
	cZ = gb
aJ:
	c0 = 0
	if cZ < c0 {
		r = E
		s = cX
		p = e
		t = d
		u = b
		v = c
		w = c0
		goto c
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c1 {
		goto D
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c2
	if c2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
D:
	c3 = 82
	af = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[155])))
	ge = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[138])))
	gf = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[114])))
	gg = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[156])))
	x = Fn7936(m, af+755152, gd, ge, gf, gg)
	a = m.M
	if x == 0 {
		j = c3
		k = e
		l = d
		n = b
		o = c
		goto b
	}
	gh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	gi = m.Env.PyList_Append(m, e, x)
	a = m.M
	gj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gk = m.G9
	gl = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[157])))
	if gj != gk {
		goto aK
	}
	gm = m.Env.PyDict_SetItem(m, b, c4, x)
	a = m.M
	c5 = gm
aL:
	c6 = 0
	if c5 < c6 {
		r = x
		s = c3
		p = e
		t = d
		u = b
		v = c
		w = c6
		goto c
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c7 {
		goto E
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c8
	if c8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
E:
	c9 = 85
	ag = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[158])))
	gq = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[138])))
	gr = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[114])))
	gs = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[159])))
	F = Fn7936(m, ag+755168, gp, gq, gr, gs)
	a = m.M
	if F == 0 {
		j = c9
		k = e
		l = d
		n = b
		o = c
		goto b
	}
	gt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	gu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gv = m.G9
	gw = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[160])))
	if gu != gv {
		goto aM
	}
	gx = m.Env.PyDict_SetItem(m, b, da, F)
	a = m.M
	db = gx
aN:
	dc = 0
	if db < dc {
		r = F
		s = c9
		p = e
		t = d
		u = b
		v = c
		w = dc
		goto c
	}
	dd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dd {
		goto F
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = de
	if de != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
F:
	aK = 90
	be = 0
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[134])))
	V = Fn7937(m, gA)
	a = m.M
	if V == be {
		ak = be
		al = aK
		am = e
		an = d
		ao = b
		ap = c
		goto g
	}
	ah = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[161])))
	gC = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[138])))
	gD = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[114])))
	gE = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[162])))
	K = Fn7936(m, ah+755184, gB, gC, gD, gE)
	a = m.M
	if K == 0 {
		r = be
		s = aK
		p = e
		t = d
		u = b
		v = c
		w = V
		goto c
	}
	gF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	gG = m.Env.PyList_Append(m, e, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = 0
	L = Fn7938(m, V, h+52, -2147483647)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < df {
		goto G
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dg
	if dg != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
G:
	dh = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dh {
		goto H
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = di
	if di != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
H:
	if L == 0 {
		j = aK
		k = e
		l = d
		n = b
		o = c
		goto b
	}
	gH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gI = m.G9
	gJ = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[163])))
	if gH != gI {
		goto aO
	}
	gK = m.Env.PyDict_SetItem(m, b, dj, L)
	a = m.M
	dk = gK
aP:
	dl = 0
	if dk < dl {
		r = L
		s = aK
		p = e
		t = d
		u = b
		v = c
		w = dl
		goto c
	}
	dm = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dm {
		goto I
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dn
	if dn != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
I:
	do = 94
	ai = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[164])))
	gN = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[138])))
	gO = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[114])))
	gP = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[165])))
	G = Fn7936(m, ai+755200, gM, gN, gO, gP)
	a = m.M
	if G == 0 {
		j = do
		k = e
		l = d
		n = b
		o = c
		goto b
	}
	gQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	gR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gS = m.G9
	gT = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[166])))
	if gR != gS {
		goto aQ
	}
	gU = m.Env.PyDict_SetItem(m, b, dp, G)
	a = m.M
	dq = gU
aR:
	dr = 0
	if dq < dr {
		r = G
		s = do
		p = e
		t = d
		u = b
		v = c
		w = dr
		goto c
	}
	ds = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ds {
		goto J
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dt
	if dt != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
J:
	du = 97
	aj = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[167])))
	gX = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[138])))
	gY = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[114])))
	gZ = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[168])))
	y = Fn7936(m, aj+755216, gW, gX, gY, gZ)
	a = m.M
	if y == 0 {
		j = du
		k = e
		l = d
		n = b
		o = c
		goto b
	}
	g0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, y)
	a = m.M
	g1 = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(y)+64)) = bf
	dv = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < dv {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = dv + 1
aS:
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g3 = m.G9
	g4 = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[170])))
	if g2 != g3 {
		goto aT
	}
	g5 = m.Env.PyDict_SetItem(m, b, dw, y)
	a = m.M
	dx = g5
aU:
	dy = 0
	if dx < dy {
		r = y
		s = du
		p = e
		t = d
		u = b
		v = c
		w = dy
		goto c
	}
	dz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dz {
		goto K
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dA
	if dA != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
K:
	g7 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[137])))
	H = Fn7939(m, d, g8, c, b)
	a = m.M
	if H != 0 {
		goto aV
	}
	j = 7
	k = e
	l = d
	n = b
	o = c
	goto b
aA:
	fy = m.Env.PyObject_SetItem(m, b, cA, A)
	a = m.M
	cB = fy
	goto aB
aC:
	fI = m.Env.PyObject_SetItem(m, b, cG, B)
	a = m.M
	cH = fI
	goto aD
aE:
	fS = m.Env.PyObject_SetItem(m, b, cM, C)
	a = m.M
	cN = fS
	goto aF
aG:
	f2 = m.Env.PyObject_SetItem(m, b, cS, D)
	a = m.M
	cT = f2
	goto aH
aI:
	gc = m.Env.PyObject_SetItem(m, b, cY, E)
	a = m.M
	cZ = gc
	goto aJ
aK:
	gn = m.Env.PyObject_SetItem(m, b, c4, x)
	a = m.M
	c5 = gn
	goto aL
aM:
	gy = m.Env.PyObject_SetItem(m, b, da, F)
	a = m.M
	db = gy
	goto aN
aO:
	gL = m.Env.PyObject_SetItem(m, b, dj, L)
	a = m.M
	dk = gL
	goto aP
aQ:
	gV = m.Env.PyObject_SetItem(m, b, dp, G)
	a = m.M
	dq = gV
	goto aR
aT:
	g6 = m.Env.PyObject_SetItem(m, b, dw, y)
	a = m.M
	dx = g6
	goto aU
aV:
	g9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	Fn7940(m, e, H)
	a = m.M
	dB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dB {
		goto L
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dC
	if dC != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	dD = 0
	dE = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[114])))
	hb = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[137])))
	hc = m.Env.PyDict_SetItem(m, ha, hb, H)
	a = m.M
	if !(dD <= hc) {
		aq = H
		ar = 7
		as = d
		at = b
		au = c
		av = dD
		goto t
	}
	dF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dF {
		goto M
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dG
	if dG != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
M:
	dH = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dH {
		goto N
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dI
	if dI != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
N:
	dJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dJ {
		goto O
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dK
	if dK != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	dL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dL {
		goto P
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dM
	if dM != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
P:
	W = m.Env.PyDict_New(m)
	a = m.M
	if W == 0 {
		goto d
	}
	dN = 0
	dO = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[114])))
	he = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[171])))
	hf = m.Env.PyDict_SetItem(m, hd, he, W)
	a = m.M
	if !(dN <= hf) {
		dP = 0
		aL = dP
		aM = 1
		aN = dP
		aO = W
		aP = dN
		goto av
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dQ {
		goto e
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dR
	if dR != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto e
U:
	hn = m.Env.PyErr_Occurred(m)
	a = m.M
	if hn != 0 {
		goto e
	}
	ho = m.G1
	hp = m.G3
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	m.Env.PyErr_SetString(m, hq, ho+6896)
	a = m.M
	goto e
W:
	ef = 0
	goto X
}
func Fn10062(m *base.Module) int32 {
	a := m.M
	var aQ, b, V, c, W, S, aR, aS, aT, aU, X, y, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, Y, z, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, Z, K, bf, bg, bh, bi, bj, aa, n, bk, bl, bm, bn, bo int32
	var bp, bq, br, bs, bt, bu, ab, J, bv, bw, bx, by, bz, ac, F, bA int32
	var bB, bC, bD, bE, bF, bG, bH, ad, L, bI, bJ, bK, bL, bM, ae, N int32
	var bN, bO, bP, bQ, bR, af, O, bS, bT, bU, bV, bW, ag, d, bX, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, ah, D, cb, cc int32
	var cd, ce, cf, cg, ch, ci, cj, ai, A, ck, cl, cm, cn, co, cp, cq int32
	var cr, cs, ct, aj, B, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, ak int32
	var o, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, al, p, cP, cQ int32
	var cR, cS, cT, cU, cV, cW, cX, cY, cZ, am, C, c0, c1, c2, c3, c4 int32
	var c5, c6, c7, c8, c9, an, q, da, db, dc, dd, de, df, dg, dh, di int32
	var dj, dk, ao, r, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, ap int32
	var G, dw, dx, dy, dz, dA, dB, dC, dD, aq, H, dE, dF, dG, dH, dI int32
	var dJ, dK, dL, ar, s, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW int32
	var as, t, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, at, e, d8 int32
	var d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, au, f, ek, el, em int32
	var en, eo, ep, eq, er, es, et, eu, ev, av, u, ew, ex, ey, ez, eA int32
	var eB, eC, eD, eE, eF, eG, aw, g, eH, eI, eJ, eK, eL, eM, eN, eO int32
	var eP, eQ, eR, eS, ax, h, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2 int32
	var e3, e4, ay, v, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, az int32
	var w, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, aA, x, fr, fs int32
	var ft, fu, fv, fw, fx, fy, fz, fA, fB, aB, i, fC, fD, fE, fF, fG int32
	var fH, fI, fJ, fK, fL, fM, fN, aC, j, fO, fP, fQ, fR, fS, fT, fU int32
	var fV, fW, fX, fY, fZ, aD, k, f0, f1, f2, f3, f4, f5, f6, f7, f8 int32
	var f9, ga, gb, aE, l, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm int32
	var gn, aF, E, gp, gq, gr, gs, gt, gu, gv, gw, gx, aG, I, gy, gz int32
	var aH, gA, gB, gC, gD, gE, aI, P, gF, gG, gH, gI, gJ, aJ, Q, gK int32
	var gL, gM, gN, gO, aK, aL, aM, T, aN, U, aO, aP, R int32
	var gP int64
	aQ = m.G0
	b = aQ - 208
	m.G0 = b
	V = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		R = V
		goto b
	}
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = W
	S = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[173])))
	aT = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[174])))
	aU = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[175])))
	X = Fn10077(m, b+156, b+160, aS, aT, aU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[176]))) = X
	if X == W {
		goto a
	}
	y = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[173])))
	a3 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[184])))
	a4 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[185])))
	Y = Fn10077(m, b+152, b+160, a2, a3, a4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[186]))) = Y
	if Y == 0 {
		goto a
	}
	z = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[173])))
	bd = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[184])))
	be = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[188])))
	Z = Fn10077(m, b+148, b+160, bc, bd, be, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[189]))) = Z
	if Z == 0 {
		goto a
	}
	K = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[173])))
	bi = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[191])))
	bj = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[192])))
	aa = Fn10077(m, b+144, b+160, bh, bi, bj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[193]))) = aa
	if aa == 0 {
		goto a
	}
	n = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[173])))
	bs = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[184])))
	bt = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[195])))
	bu = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bu
	ab = Fn10077(m, b+140, b+160, br, bs, bt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[197]))) = ab
	if ab == 0 {
		goto a
	}
	J = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bw
	gP = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[194])))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = base.I64_rotl(gP, int64(32))
	bx = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[173])))
	by = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[199])))
	bz = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[200])))
	ac = Fn10077(m, b+136, b+160, bx, by, bz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[201]))) = ac
	if ac == 0 {
		goto a
	}
	F = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[173])))
	bG = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[191])))
	bH = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[203])))
	ad = Fn10077(m, b+132, b+160, bF, bG, bH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[204]))) = ad
	if ad == 0 {
		goto a
	}
	L = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[173])))
	bL = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[178])))
	bM = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[206])))
	ae = Fn10077(m, b+128, b+160, bK, bL, bM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[207]))) = ae
	if ae == 0 {
		goto a
	}
	N = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[173])))
	bQ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[179])))
	bR = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[209])))
	af = Fn10077(m, b+124, b+160, bP, bQ, bR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[210]))) = af
	if af == 0 {
		goto a
	}
	O = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[173])))
	bV = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[180])))
	bW = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[212])))
	ag = Fn10077(m, b+120, b+160, bU, bV, bW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[213]))) = ag
	if ag == 0 {
		goto a
	}
	d = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[173])))
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[223])))
	ca = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[224])))
	ah = Fn10077(m, b+116, b+160, b8, b9, ca, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[225]))) = ah
	if ah == 0 {
		goto a
	}
	D = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[173])))
	ci = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[229])))
	cj = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[230])))
	ai = Fn10077(m, b+112, b+160, ch, ci, cj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[231]))) = ai
	if ai == 0 {
		goto a
	}
	A = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[173])))
	cs = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[234])))
	ct = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[235])))
	aj = Fn10077(m, b+108, b+160, cr, cs, ct, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[236]))) = aj
	if aj == 0 {
		goto a
	}
	B = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[173])))
	cC = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[238])))
	cD = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[235])))
	ak = Fn10077(m, b+104, b+160, cB, cC, cD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[239]))) = ak
	if ak == 0 {
		goto a
	}
	o = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[173])))
	cM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[241])))
	cN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[242])))
	cO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cO
	al = Fn10077(m, b+100, b+160, cL, cM, cN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[244]))) = al
	if al == 0 {
		goto a
	}
	p = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[173])))
	cX = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[246])))
	cY = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[247])))
	cZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cZ
	am = Fn10077(m, b+96, b+160, cW, cX, cY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[249]))) = am
	if am == 0 {
		goto a
	}
	C = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[173])))
	c8 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[251])))
	c9 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[252])))
	an = Fn10077(m, b+92, b+160, c7, c8, c9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[253]))) = an
	if an == 0 {
		goto a
	}
	q = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = da
	db = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = de
	df = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[173])))
	di = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[254])))
	dj = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[242])))
	dk = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dk
	ao = Fn10077(m, b+88, b+160, dh, di, dj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[256]))) = ao
	if ao == 0 {
		goto a
	}
	r = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[173])))
	dt = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[257])))
	du = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[242])))
	dv = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dv
	ap = Fn10077(m, b+84, b+160, ds, dt, du, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[259]))) = ap
	if ap == 0 {
		goto a
	}
	G = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[173])))
	dC = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[191])))
	dD = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[261])))
	aq = Fn10077(m, b+80, b+160, dB, dC, dD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[262]))) = aq
	if aq == 0 {
		goto a
	}
	H = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[173])))
	dK = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[199])))
	dL = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[267])))
	ar = Fn10077(m, b+76, b+160, dJ, dK, dL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[268]))) = ar
	if ar == 0 {
		goto a
	}
	s = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[173])))
	dU = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[234])))
	dV = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[270])))
	dW = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dW
	as = Fn10077(m, b+72, b+160, dT, dU, dV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[272]))) = as
	if as == 0 {
		goto a
	}
	t = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[173])))
	d5 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[238])))
	d6 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[273])))
	d7 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d7
	at = Fn10077(m, b+68, b+160, d4, d5, d6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[275]))) = at
	if at == 0 {
		goto a
	}
	e = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[173])))
	eh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[241])))
	ei = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[276])))
	ej = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ej
	au = Fn10077(m, b+64, b+160, eg, eh, ei, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[278]))) = au
	if au == 0 {
		goto a
	}
	f = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = el
	em = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = em
	en = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = er
	es = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[173])))
	et = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[246])))
	eu = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[279])))
	ev = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ev
	av = Fn10077(m, b+60, b+160, es, et, eu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[281]))) = av
	if av == 0 {
		goto a
	}
	u = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[173])))
	eE = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[251])))
	eF = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[282])))
	eG = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eG
	aw = Fn10077(m, b+56, b+160, eD, eE, eF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[284]))) = aw
	if aw == 0 {
		goto a
	}
	g = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[173])))
	eQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[254])))
	eR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[285])))
	eS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eS
	ax = Fn10077(m, b+52, b+160, eP, eQ, eR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[287]))) = ax
	if ax == 0 {
		goto a
	}
	h = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[173])))
	e2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[257])))
	e3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[288])))
	e4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e4
	ay = Fn10077(m, b+48, b+160, e1, e2, e3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[290]))) = ay
	if ay == 0 {
		goto a
	}
	v = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[173])))
	fd = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[234])))
	fe = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[291])))
	ff = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ff
	az = Fn10077(m, b+44, b+160, fc, fd, fe, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[293]))) = az
	if az == 0 {
		goto a
	}
	w = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[173])))
	fo = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[251])))
	fp = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[294])))
	fq = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fq
	aA = Fn10077(m, b+40, b+160, fn, fo, fp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[296]))) = aA
	if aA == 0 {
		goto a
	}
	x = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[173])))
	fz = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[238])))
	fA = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[297])))
	fB = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fB
	aB = Fn10077(m, b+36, b+160, fy, fz, fA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[299]))) = aB
	if aB == 0 {
		goto a
	}
	i = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[173])))
	fL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[241])))
	fM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[300])))
	fN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fN
	aC = Fn10077(m, b+32, b+160, fK, fL, fM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[302]))) = aC
	if aC == 0 {
		goto a
	}
	j = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[173])))
	fX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[246])))
	fY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[303])))
	fZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fZ
	aD = Fn10077(m, b+28, b+160, fW, fX, fY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[305]))) = aD
	if aD == 0 {
		goto a
	}
	k = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[173])))
	f9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[254])))
	ga = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[306])))
	gb = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gb
	aE = Fn10077(m, b+24, b+160, f8, f9, ga, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[308]))) = aE
	if aE == 0 {
		goto a
	}
	l = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[173])))
	gl = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[257])))
	gm = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[309])))
	gn = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gn
	aF = Fn10077(m, b+20, b+160, gk, gl, gm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[311]))) = aF
	if aF == 0 {
		goto a
	}
	E = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[173])))
	gw = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[184])))
	gx = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[313])))
	aG = Fn10077(m, b+16, b+160, gv, gw, gx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[314]))) = aG
	if aG == 0 {
		goto a
	}
	I = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gz
	aH = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aH
	gA = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[173])))
	gD = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[318])))
	gE = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[319])))
	aI = Fn10077(m, b+12, b+160, gC, gD, gE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[320]))) = aI
	if aI == 0 {
		goto a
	}
	P = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[173])))
	gI = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[322])))
	gJ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[323])))
	aJ = Fn10077(m, b+8, b+160, gH, gI, gJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[324]))) = aJ
	if aJ == 0 {
		goto a
	}
	Q = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[173])))
	gN = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[326])))
	gO = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[327])))
	aK = Fn10077(m, b+4, b+160, gM, gN, gO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[328]))) = aK
	if aK == 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		R = 0
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	T = 0
	if aM == T {
		aP = T
		goto c
	}
	R = T
b:
	m.G0 = b + 208
	return R
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	R = aP
	goto b
a:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		R = V
		goto b
	}
	U = -1
	aO = aN + U
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		R = U
		goto b
	}
	aP = U
	goto c
}
