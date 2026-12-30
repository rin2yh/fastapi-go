//go:build !arm64 && !amd64

package p80

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p79"
	"unsafe"
)

func Fn1721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bJ, eT, b, bK, aB, bL, a8, bM, a9, bN, ba, bO, bb, eU, eV, bc int32
	var bP, bd, bQ, be, bR, aC, eW, eX, eY, bf, eZ, e0, bS, bT, bg, bh int32
	var e1, bi, bj, af, ag, e2, e3, e4, e5, bU, e6, e7, e, bV, e8, e9 int32
	var bW, bk, fa, bX, fb, fc, p, fd, am, bY, fe, ff, bZ, b0, b1, fg int32
	var aD, fh, b2, fi, b3, b4, aE, fj, bl, aF, aG, aH, b5, aI, d, an int32
	var fk, ao, l, h, i, f, g, Q, c, fl, fm, b6, fn, bm, b7, bn int32
	var b8, b9, bo, bp, ca, cb, fo, fp, fq, cc, cd, ce, fr, cf, fs, cg int32
	var ft, fu, R, bq, fv, ch, ci, cj, fw, ck, fx, cl, fy, fz, x, cm int32
	var cn, co, cp, fA, fB, fC, fD, fE, fF, fG, ah, cq, cr, cs, ct, fH int32
	var fI, ap, cu, cv, cw, j, cx, cy, cz, fJ, cA, fK, cB, fL, fM, S int32
	var ai, cC, cD, cE, fN, cF, fO, cG, fP, fQ, y, cH, cI, cJ, cK, fR int32
	var fS, fT, fU, aJ, cL, cM, cN, cO, fV, cP, fW, cQ, fX, fY, k, cR int32
	var cS, cT, aK, fZ, f0, cU, cV, o, cW, cX, f1, f2, f3, f4, cY, cZ int32
	var c0, P, c1, c2, f5, f6, aL, c3, c4, c5, n, c6, c7, f7, c8, f8 int32
	var c9, f9, da, ga, aj, gb, db, gc, dc, gd, ge, T, dd, de, df, dg int32
	var dh, gf, aM, gg, aN, gh, gi, z, br, di, dj, dk, dl, dm, gj, gk int32
	var gl, gm, aq, dn, do, dp, dq, gn, gp, U, dr, ds, dt, du, dv, dw int32
	var gq, dx, gr, dy, gs, gt, A, dz, dA, dB, dC, dD, dE, gu, gv, gw int32
	var gx, aO, dF, dG, dH, dI, gy, dJ, gz, dK, gA, gB, B, dL, dM, dN int32
	var gC, dO, gD, dP, gE, gF, V, dQ, dR, dS, dT, dU, gG, dV, gH, dW int32
	var gI, gJ, C, bs, dX, dY, dZ, d0, d1, gK, gL, gM, gN, aP, d2, d3 int32
	var d4, d5, d6, d7, d8, d9, ea, aQ, aR, eb, ec, D, E, F, G, bt int32
	var bu, bv, bw, bx, by, ak, ar, as, at, au, av, aw, ax, ay, ed, ee int32
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, bz, bA, bB, bC, bD, bE, bF int32
	var bG, bH, bI, W, X, Y, Z, aa, ab, ac, ad, ae, al, ef, eg, eh int32
	var ei, ej, ek, el, em, en, eo, ep, eq, er, es, q, r, s, t, u int32
	var v, w, et, H, I, J, K, L, N, O, eu, ev, ew, ex, ey, ez int32
	var eA, eB, eC, eD, eE, eF, a1, eG, eH, a2, eI, eJ, a3, eK, eL, az int32
	var a4, gO, gP, gQ, a5, eM, eN, a6, eO, eP, a7, eQ, eR, eS, aA int32
	var gR, gS int64
	_, _ = eY, gQ
	bJ = 0
	eT = m.G0
	b = eT - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	bK = m.G1
	gR = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gS
	if l3 == bJ {
		goto J
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aB < 0 {
		goto f
	}
	if aB == 0 {
		goto J
	}
	bL = l1 + l2<<2
	switch l2 {
	case 0:
		goto au
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		goto av
	default:
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aC + 42159
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aC + 29034
	eW = m.G16
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = m.Env.PyErr_Format(m, eX, aC+105968, b)
	a = m.M
g:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a6 == 0 {
		goto m
	}
	eO = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eO {
		goto m
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eP
	if eP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
m:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a7 == 0 {
		goto n
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eQ {
		goto n
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = eR
	if eR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
n:
	eS = m.G1
	Fn1655(m, eS+42123, 40, eS+2352)
	a = m.M
	aA = 0
h:
	m.G0 = b + 96
	return aA
f:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a5 == 0 {
		goto g
	}
	eM = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eM {
		goto g
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eN
	if eN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	a4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a4 + 42159
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a4 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a4 + 29034
	gO = m.G16
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = m.Env.PyErr_Format(m, gP, a4+105968, b+32)
	a = m.M
	goto f
ax:
	az = ag + 2
	goto c
ay:
	az = ag + 3
	goto c
az:
	az = l2 + bh
	goto c
i:
	e6 = m.G5
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bV = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < bV {
		goto aA
	}
	e8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e8))) = bV + 1
aA:
	e9 = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[2])))
	bk = *(*int32)(unsafe.Add(a, uint32(e7)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(fa)+72))
	if bX == 0 {
		goto aB
	}
	fb = m.T0[bX].(func(*base.Module, int32, int32) int32)(m, bk, bW)
	a = m.M
	p = fb
aC:
	fd = m.G5
	if p != 0 {
		goto aD
	}
	am = 0
	q = fd
	r = 42
	s = am
	t = am
	u = am
	v = am
	w = am
a:
	et = m.G1
	Fn1655(m, et+42123, r, et+2352)
	a = m.M
	H = q
	I = 0
	J = s
	K = t
	L = u
	N = v
	O = w
d:
	if H == 0 {
		goto o
	}
	eu = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eu {
		goto o
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ev
	if ev != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
o:
	if O == 0 {
		goto p
	}
	ew = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ew {
		goto p
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ex
	if ex != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
p:
	if N == 0 {
		goto q
	}
	ey = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ey {
		goto q
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ez
	if ez != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
q:
	if L == 0 {
		goto r
	}
	eA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eA {
		goto r
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eB
	if eB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
r:
	if K == 0 {
		goto s
	}
	eC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eC {
		goto s
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eD
	if eD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
s:
	if J == 0 {
		goto t
	}
	eE = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eE {
		goto t
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eF
	if eF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
t:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a1 == 0 {
		goto u
	}
	eG = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eG {
		goto u
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eH
	if eH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
u:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a2 == 0 {
		goto v
	}
	eI = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eI {
		goto v
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = eJ
	if eJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
v:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a3 == 0 {
		aA = I
		goto h
	}
	eK = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eK {
		aA = I
		goto h
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eL
	if eL != 0 {
		aA = I
		goto h
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	aA = I
	goto h
M:
	bS = 3
	bT = l2 & bS
	if bT == bS {
		bj = l2
		goto aE
	}
	bg = b + 80 + l2<<2
	bh = 0
aF:
	e1 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if e1 == 0 {
		goto az
	}
	bi = bh + 1
	if bT^bi != 3 {
		bg = bg + 4
		bh = bi
		goto aF
	}
	bj = l2 + bi
aE:
	if uint32(l2) < 3 {
		goto i
	}
	af = b + 80 + bj<<2
	ag = bj
aG:
	e2 = *(*int32)(unsafe.Add(a, uint32(af)))
	if e2 == 0 {
		az = ag
		goto c
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(af+4)))
	if e3 != 0 {
		goto aH
	}
	az = ag + 1
	goto c
au:
	bf = 0
	eZ = m.G1
	e0 = Fn1701(m, l3, bL, b+64, bf, b+80, l2, aB, eZ+42159, bf)
	a = m.M
	if e0 < bf {
		goto f
	}
	goto M
J:
	if l2 != 3 {
		goto aw
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	bP = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bP {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = bP + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < bQ {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = bQ + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < bR {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = bR + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = be
	goto i
K:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	bO = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bO {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = bO + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ba
	bb = 0
	eU = m.G1
	eV = Fn1701(m, l3, bL, b+64, bb, b+80, l2, aB, eU+42159, bb)
	a = m.M
	if eV < bb {
		goto f
	}
	if 2 < uint32(l2) {
		goto i
	}
	goto M
L:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < bN {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = bN + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a9
	goto K
av:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bM {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bM + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a8
	goto L
aH:
	e4 = *(*int32)(unsafe.Add(a, uint32(af+8)))
	if e4 == 0 {
		goto ax
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(af+12)))
	if e5 == 0 {
		goto ay
	}
	bU = ag + 4
	if bU != 3 {
		af = af + 16
		ag = bU
		goto aG
	}
	goto i
aB:
	fc = m.Env.PyObject_GetAttr(m, bk, bW)
	a = m.M
	p = fc
	goto aC
aD:
	bY = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fe = m.G11
	if bY == fe {
		goto aO
	}
	ff = m.G13
	if bY != ff {
		goto aP
	}
aO:
	bZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if bZ <= 1073741823 {
		goto aQ
	}
	aI = 0
	d = p
	an = 0
w:
	fk = m.G5
	ao = 0
	l = ao
	h = ao
	i = ao
	f = ao
	g = fk
	Q = aI
	c = ao
aR:
	if an != 0 {
		goto aS
	}
	fl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fm = m.G11
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fl != fm {
		goto aT
	}
	if b6 <= Q {
		goto j
	}
	fn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(fn+Q<<2)))
	b7 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if b7 < 1073741824 {
		b9 = b7
		bo = bm
		goto N
	}
	bp = bm
O:
	j = bp
	cx = Q + 1
aU:
	if l == 0 {
		goto x
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cy {
		goto x
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cz
	if cz != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	fJ = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[3])))
	fK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(fK)+72))
	if cB == 0 {
		goto aV
	}
	fL = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, e, cA)
	a = m.M
	S = fL
aW:
	ai = 0
	if S != 0 {
		goto aX
	}
	aS = ai
	aT = j
	aU = g
	aV = 43
	aW = c
	aX = f
	aY = h
	aZ = i
	a0 = d
y:
	bz = 0
	bA = aS
	bB = aT
	bC = aU
	bD = aV
	bE = aW
	bF = aX
	bG = aY
	bH = aZ
	bI = a0
P:
	W = bz
	X = bA
	Y = bC
	Z = bD
	aa = bE
	ab = bF
	ac = bG
	ad = bH
	ae = bB
	al = bI
z:
	ef = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ef {
		goto Q
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eg
	if eg != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
Q:
	if W == 0 {
		goto A
	}
	eh = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eh {
		goto A
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ei
	if ei != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
A:
	if X == 0 {
		q = Y
		r = Z
		s = aa
		t = ab
		u = ac
		v = ad
		w = ae
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ej {
		q = Y
		r = Z
		s = aa
		t = ab
		u = ac
		v = ad
		w = ae
		goto a
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ek
	if ek != 0 {
		q = Y
		r = Z
		s = aa
		t = ab
		u = ac
		v = ad
		w = ae
		goto a
	}
	el = X
	em = Y
	en = Z
	eo = aa
	ep = ab
	eq = ac
	er = ad
	es = ae
aY:
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
	q = em
	r = en
	s = eo
	t = ep
	u = eq
	v = er
	w = es
	goto a
k:
	ed = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ed {
		goto R
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ee
	if ee != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
R:
	if ay != 0 {
		goto aZ
	}
	q = as
	r = at
	s = au
	t = av
	u = aw
	v = ax
	w = ar
	goto a
S:
	if 1073741823 < bl {
		aI = aF
		d = aG
		an = aH
		goto w
	}
	b5 = bl + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b5
	if b5 != 0 {
		aI = aF
		d = aG
		an = aH
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	aI = aF
	d = aG
	an = aH
	goto w
aP:
	fg = m.G5
	aD = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if aD != 0 {
		goto a0
	}
	b3 = fg
	b4 = 0
a1:
	aE = 0
	ak = p
	ar = aE
	as = b3
	at = 42
	au = 0
	av = aE
	aw = aE
	ax = aE
	ay = b4
	goto k
aQ:
	b0 = bZ + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = b0
	b1 = 0
	bl = b0
	aF = b1
	aG = p
	aH = b1
	goto S
a2:
	fj = *(*int32)(unsafe.Add(a, uint32(p)))
	bl = fj
	aF = -1
	aG = aD
	aH = b2
	goto S
a0:
	fh = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(fh)+112))
	fi = m.G5
	if b2 != 0 {
		goto a2
	}
	b3 = fi
	b4 = aD
	goto a1
B:
	H = g
	I = aJ
	J = c
	K = f
	L = h
	N = i
	O = j
	goto d
C:
	bz = bt
	bA = bu
	bB = j
	bC = bv
	bD = bw
	bE = bx
	bF = by
	bG = o
	bH = k
	bI = d
	goto P
b:
	bt = D
	bu = E
	bv = aj
	bw = F
	bx = G
	by = n
	goto C
T:
	D = 0
	E = eb
	F = ec
	G = c
	goto b
l:
	H = aj
	I = aQ
	J = aR
	K = n
	L = o
	N = k
	O = j
	goto d
U:
	aQ = aq
	aR = c
	goto l
D:
	aQ = aO
	aR = c
	goto l
V:
	D = 0
	E = d9
	F = ea
	G = B
	goto b
W:
	D = d6
	E = d7
	F = d8
	G = B
	goto b
a3:
	gG = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[3])))
	gH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(gH)+72))
	if dW == 0 {
		goto a4
	}
	gI = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, e, dV)
	a = m.M
	C = gI
a5:
	bs = 0
	dX = 56
	if C == bs {
		d9 = bs
		ea = dX
		goto V
	}
	dY = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+52))
	d0 = *(*int32)(unsafe.Add(a, uint32(dY)+56))
	if d0 == 0 {
		goto X
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	if d1 == 0 {
		goto X
	}
	gK = m.T0[d1].(func(*base.Module, int32, int32) int32)(m, C, B)
	a = m.M
	aP = gK
Y:
	if aP == 0 {
		d6 = C
		d7 = bs
		d8 = dX
		goto W
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d2 {
		goto Z
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d3
	if d3 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Z:
	d4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d4 {
		goto aa
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d5
	if d5 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aa:
	aQ = aP
	aR = B
	goto l
j:
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cd {
		goto ab
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ce
	if ce != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ab:
	fr = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[3])))
	fs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(fs)+72))
	if cg == 0 {
		goto a6
	}
	ft = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, e, cf)
	a = m.M
	R = ft
a7:
	if R != 0 {
		goto a8
	}
	q = g
	r = 57
	s = c
	t = f
	u = h
	v = i
	w = l
	goto a
aS:
	ca = m.T0[an].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if ca != 0 {
		j = ca
		cx = Q
		goto aU
	}
	cb = m.Env.PyErr_Occurred(m)
	a = m.M
	if cb == 0 {
		goto j
	}
	fo = m.G15
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = Fn1722(m, cb, fp)
	a = m.M
	if fq != 0 {
		goto a9
	}
	cc = 0
	W = cc
	X = cc
	Y = g
	Z = 42
	aa = c
	ab = f
	ac = h
	ad = i
	ae = l
	al = d
	goto z
N:
	*(*int32)(unsafe.Add(a, uint32(bo))) = b9 + 1
	bp = bo
	goto O
aT:
	if b6 <= Q {
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d+16+Q<<2)))
	b8 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < b8 {
		bp = bn
		goto O
	}
	b9 = b8
	bo = bn
	goto N
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
a6:
	fu = m.Env.PyObject_GetAttr(m, e, cf)
	a = m.M
	R = fu
	goto a7
a8:
	bq = 0
	fv = m.G5
	ch = m.Env.PySequence_Contains(m, R, fv)
	a = m.M
	if !(bq <= ch) {
		W = 0
		X = bq
		Y = g
		Z = 57
		aa = c
		ab = f
		ac = h
		ad = i
		ae = l
		al = R
		goto z
	}
	ci = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ci {
		goto ac
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cj
	if cj != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ac:
	if ch != 1 {
		goto ba
	}
	fw = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[3])))
	fx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(fx)+72))
	if cl == 0 {
		goto bb
	}
	fy = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, e, ck)
	a = m.M
	x = fy
bc:
	if x != 0 {
		goto bd
	}
	q = g
	r = 58
	s = c
	t = f
	u = h
	v = i
	w = l
	goto a
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cs
	ct = 59
	fH = m.G21
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	ap = Fn1654(m, fI, b+68, -2147483647)
	a = m.M
	if ap == cs {
		q = g
		r = ct
		s = c
		t = f
		u = h
		v = i
		w = l
		goto a
	}
	Fn1711(m, ap, 0)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cu {
		q = g
		r = ct
		s = c
		t = f
		u = h
		v = i
		w = l
		goto a
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cv
	cw = 59
	if cv == 0 {
		el = ap
		em = g
		en = cw
		eo = c
		ep = f
		eq = h
		er = i
		es = l
		goto aY
	}
	q = g
	r = cw
	s = c
	t = f
	u = h
	v = i
	w = l
	goto a
bb:
	fz = m.Env.PyObject_GetAttr(m, e, ck)
	a = m.M
	x = fz
	goto bc
bd:
	cm = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+52))
	co = *(*int32)(unsafe.Add(a, uint32(cm)+56))
	if co == 0 {
		goto ad
	}
	cp = *(*int32)(unsafe.Add(a, uint32(co)+4))
	if cp == 0 {
		goto ad
	}
	fA = m.G5
	fB = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, x, fA)
	a = m.M
	ah = fB
ae:
	if ah != 0 {
		goto be
	}
	W = 0
	X = bq
	Y = g
	Z = 58
	aa = c
	ab = f
	ac = h
	ad = i
	ae = l
	al = x
	goto z
ad:
	if cn == 0 {
		goto bf
	}
	fC = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	if fC != 0 {
		fD = m.G5
		fE = Fn1709(m, x, fD)
		a = m.M
		ah = fE
		goto ae
	}
bf:
	fF = m.G5
	fG = Fn1710(m, x, fF)
	a = m.M
	ah = fG
	goto ae
be:
	cq = *(*int32)(unsafe.Add(a, uint32(x)))
	if !(cq <= 1073741823) {
		H = g
		I = ah
		J = c
		K = f
		L = h
		N = i
		O = l
		goto d
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cr
	if cr != 0 {
		H = g
		I = ah
		J = c
		K = f
		L = h
		N = i
		O = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	H = g
	I = ah
	J = c
	K = f
	L = h
	N = i
	O = l
	goto d
aV:
	fM = m.Env.PyObject_GetAttr(m, e, cA)
	a = m.M
	S = fM
	goto aW
aX:
	cC = m.Env.PySequence_Contains(m, S, j)
	a = m.M
	if !(0 <= cC) {
		ak = S
		ar = j
		as = g
		at = 43
		au = c
		av = f
		aw = h
		ax = i
		ay = d
		goto k
	}
	cD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cD {
		goto af
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cE
	if cE != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
af:
	if cC != 1 {
		goto bg
	}
	fN = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[3])))
	fO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(fO)+72))
	if cG == 0 {
		goto bh
	}
	fP = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, e, cF)
	a = m.M
	y = fP
bi:
	if y != 0 {
		goto bj
	}
	aS = ai
	aT = j
	aU = g
	aV = 44
	aW = c
	aX = f
	aY = h
	aZ = i
	a0 = d
	goto y
bg:
	fV = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[4])))
	fW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(fW)+72))
	if cQ == 0 {
		goto bk
	}
	fX = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, j, cP)
	a = m.M
	k = fX
bl:
	if k != 0 {
		goto bm
	}
	aS = ai
	aT = j
	aU = g
	aV = 45
	aW = c
	aX = f
	aY = h
	aZ = i
	a0 = d
	goto y
bh:
	fQ = m.Env.PyObject_GetAttr(m, e, cF)
	a = m.M
	y = fQ
	goto bi
bj:
	cH = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+52))
	cJ = *(*int32)(unsafe.Add(a, uint32(cH)+56))
	if cJ == 0 {
		goto ag
	}
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	if cK == 0 {
		goto ag
	}
	fR = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, y, j)
	a = m.M
	aJ = fR
ah:
	if aJ != 0 {
		goto bn
	}
	ak = y
	ar = j
	as = g
	at = 44
	au = c
	av = f
	aw = h
	ax = i
	ay = d
	goto k
ag:
	if cI == 0 {
		goto bo
	}
	fS = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	if fS != 0 {
		fT = Fn1709(m, y, j)
		a = m.M
		aJ = fT
		goto ah
	}
bo:
	fU = Fn1710(m, y, j)
	a = m.M
	aJ = fU
	goto ah
bn:
	cL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cL {
		goto ai
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cM
	if cM != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ai:
	cN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cN {
		goto B
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cO
	if cO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto B
bk:
	fY = m.Env.PyObject_GetAttr(m, j, cP)
	a = m.M
	k = fY
	goto bl
bm:
	if i == 0 {
		goto E
	}
	cR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cR {
		goto E
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cS
	if cS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	cT = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[5])))
	fZ = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[6])))
	f0 = m.Env.PyObject_GetOptionalAttr(m, j, fZ, b+64)
	a = m.M
	if f0 != 0 {
		goto bp
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cU {
		o = aK
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cU + 1
	o = aK
aj:
	if h == 0 {
		goto F
	}
	cW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cW {
		goto F
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cX
	if cX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	f1 = m.G26
	if o == f1 {
		goto ak
	}
	f2 = m.G14
	if o == f2 {
		goto ak
	}
	f3 = m.G5
	if o != f3 {
		goto bq
	}
ak:
	f4 = m.G26
	c0 = base.B2i32(o == f4)
br:
	if c0 == 0 {
		goto bs
	}
	P = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if P != 0 {
		goto bt
	}
	bt = 0
	bu = ai
	bv = g
	bw = 47
	bx = c
	by = f
	goto C
bp:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cV != 0 {
		o = cV
		goto aj
	}
	bz = 0
	bA = ai
	bB = j
	bC = g
	bD = 46
	bE = c
	bF = f
	bG = h
	bH = k
	bI = d
	goto P
bq:
	cY = 0
	cZ = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if cY <= cZ {
		c0 = cZ
		goto br
	}
	bt = cY
	bu = 0
	bv = g
	bw = 47
	bx = c
	by = f
	goto C
e:
	if f == 0 {
		goto G
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c6 {
		goto G
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c7
	if c7 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	f7 = m.G5
	if g != f7 {
		aj = g
		goto H
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c8 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = c8 + 1
bu:
	f8 = m.G5
	c9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < c9 {
		aj = n
		goto H
	}
	f9 = m.G5
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(f9))) = da
	if da != 0 {
		aj = n
		goto H
	}
	ga = m.G5
	m.Env.X_Py_Dealloc(m, ga)
	a = m.M
	aj = n
H:
	gb = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[3])))
	gc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(gc)+72))
	if dc == 0 {
		goto bv
	}
	gd = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, e, db)
	a = m.M
	T = gd
bw:
	dd = 50
	if T == 0 {
		eb = ai
		ec = dd
		goto T
	}
	de = 0
	df = m.Env.PySequence_Contains(m, T, n)
	a = m.M
	if df < de {
		D = T
		E = de
		F = dd
		G = c
		goto b
	}
	dg = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dg {
		goto al
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dh
	if dh != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
al:
	gf = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[3])))
	gg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(gg)+72))
	if df != 1 {
		goto bx
	}
	if aN == 0 {
		goto by
	}
	gh = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, e, aM)
	a = m.M
	z = gh
bz:
	br = 0
	di = 51
	if z == br {
		eb = br
		ec = di
		goto T
	}
	dj = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+52))
	dl = *(*int32)(unsafe.Add(a, uint32(dj)+56))
	if dl == 0 {
		goto am
	}
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	if dm == 0 {
		goto am
	}
	gj = m.T0[dm].(func(*base.Module, int32, int32) int32)(m, z, n)
	a = m.M
	aq = gj
an:
	if aq == 0 {
		D = z
		E = br
		F = di
		G = c
		goto b
	}
	dn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dn {
		goto ao
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = do
	if do != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ao:
	dp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dp {
		goto U
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dq
	if dq != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aQ = aq
	aR = c
	goto l
bs:
	c5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c5 {
		n = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = c5 + 1
	n = k
	goto e
bt:
	c1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c1 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = c1 + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = o
	c2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c2 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = c2 + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = k
	f5 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[7])))
	aL = m.Env.PyUnicode_Join(m, f6, P)
	a = m.M
	if aL == 0 {
		ak = P
		ar = j
		as = g
		at = 47
		au = c
		av = f
		aw = o
		ax = k
		ay = d
		goto k
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c3 {
		n = aL
		goto e
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = c4
	if c4 != 0 {
		n = aL
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	n = aL
	goto e
bv:
	ge = m.Env.PyObject_GetAttr(m, e, db)
	a = m.M
	T = ge
	goto bw
bx:
	if aN == 0 {
		goto bC
	}
	gn = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, e, aM)
	a = m.M
	U = gn
bD:
	dr = 52
	if U != 0 {
		goto bE
	}
	ds = 0
	D = ds
	E = ds
	F = dr
	G = c
	goto b
by:
	gi = m.Env.PyObject_GetAttr(m, e, aM)
	a = m.M
	z = gi
	goto bz
am:
	if dk == 0 {
		goto bF
	}
	gk = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	if gk != 0 {
		gl = Fn1709(m, z, n)
		a = m.M
		aq = gl
		goto an
	}
bF:
	gm = Fn1710(m, z, n)
	a = m.M
	aq = gm
	goto an
bC:
	gp = m.Env.PyObject_GetAttr(m, e, aM)
	a = m.M
	U = gp
	goto bD
bE:
	dt = 0
	du = m.Env.PySequence_Contains(m, U, k)
	a = m.M
	if du < dt {
		D = dt
		E = U
		F = dr
		G = c
		goto b
	}
	dv = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dv {
		goto ap
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dw
	if dw != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ap:
	if du != 1 {
		goto bG
	}
	gq = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[3])))
	gr = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(gr)+72))
	if dy == 0 {
		goto bH
	}
	gs = m.T0[dy].(func(*base.Module, int32, int32) int32)(m, e, dx)
	a = m.M
	A = gs
bI:
	dz = 0
	dA = 53
	if A != 0 {
		goto bJ
	}
	D = dz
	E = 0
	F = dA
	G = c
	goto b
bG:
	gy = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[8])))
	gz = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(gz)+72))
	if dK == 0 {
		goto bK
	}
	gA = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, j, dJ)
	a = m.M
	B = gA
bL:
	dL = 0
	if B != 0 {
		goto bM
	}
	D = 0
	E = dL
	F = 54
	G = c
	goto b
bH:
	gt = m.Env.PyObject_GetAttr(m, e, dx)
	a = m.M
	A = gt
	goto bI
bJ:
	dB = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+52))
	dD = *(*int32)(unsafe.Add(a, uint32(dB)+56))
	if dD == 0 {
		goto aq
	}
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	if dE == 0 {
		goto aq
	}
	gu = m.T0[dE].(func(*base.Module, int32, int32) int32)(m, A, k)
	a = m.M
	aO = gu
ar:
	if aO == 0 {
		D = dz
		E = A
		F = dA
		G = c
		goto b
	}
	dF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dF {
		goto as
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dG
	if dG != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
as:
	dH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dH {
		goto D
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dI
	if dI != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto D
aq:
	if dC == 0 {
		goto bN
	}
	gv = *(*int32)(unsafe.Add(a, uint32(dC)+12))
	if gv != 0 {
		gw = Fn1709(m, A, k)
		a = m.M
		aO = gw
		goto ar
	}
bN:
	gx = Fn1710(m, A, k)
	a = m.M
	aO = gx
	goto ar
bK:
	gB = m.Env.PyObject_GetAttr(m, j, dJ)
	a = m.M
	B = gB
	goto bL
bM:
	if c == 0 {
		goto I
	}
	dM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dM {
		goto I
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dN
	if dN != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	gC = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[3])))
	gD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(gD)+72))
	if dP == 0 {
		goto bO
	}
	gE = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, e, dO)
	a = m.M
	V = gE
bP:
	dQ = 55
	if V == 0 {
		d9 = dL
		ea = dQ
		goto V
	}
	dR = 0
	dS = m.Env.PySequence_Contains(m, V, B)
	a = m.M
	if dS < dR {
		d6 = V
		d7 = dR
		d8 = dQ
		goto W
	}
	dT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dT {
		goto at
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dU
	if dU != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
at:
	if dS != 1 {
		l = j
		h = o
		i = k
		f = n
		g = aj
		Q = cx
		c = B
		goto aR
	}
	goto a3
bO:
	gF = m.Env.PyObject_GetAttr(m, e, dO)
	a = m.M
	V = gF
	goto bP
a4:
	gJ = m.Env.PyObject_GetAttr(m, e, dV)
	a = m.M
	C = gJ
	goto a5
X:
	if dZ == 0 {
		goto bQ
	}
	gL = *(*int32)(unsafe.Add(a, uint32(dZ)+12))
	if gL != 0 {
		gM = Fn1709(m, C, B)
		a = m.M
		aP = gM
		goto Y
	}
bQ:
	gN = Fn1710(m, C, B)
	a = m.M
	aP = gN
	goto Y
aZ:
	aS = 0
	aT = ar
	aU = as
	aV = at
	aW = au
	aX = av
	aY = aw
	aZ = ax
	a0 = ay
	goto y
}
func Fn2764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ce, fz, b, cf, aP, cg, bD, ch, bE, ci, bF, cj, bG, fA, fB, bH int32
	var ck, bI, cl, bJ, cm, aQ, fC, fD, fE, bK, fF, fG, cn, co, bL, bM int32
	var fH, bN, bO, Y, Z, fI, fJ, fK, fL, cp, q, aR, fM, n, cq, fN int32
	var fO, i, cr, cs, ct, cu, fP, cv, fQ, cw, fR, fS, C, cx, aj, cy int32
	var cz, cA, ak, fT, aa, cB, cC, fU, cD, fV, cE, fW, fX, ab, al, cF int32
	var cG, aS, bP, fY, fZ, f0, cH, cI, f1, f2, k, cJ, cK, cL, cM, cN int32
	var f3, f4, cO, cP, cQ, cR, cS, aT, aU, f5, cT, bQ, f6, bR, aV, aW int32
	var aX, cU, c, aY, am, bS, d, D, h, e, f7, f8, cV, f9, bT, cW int32
	var bU, cX, bV, cY, bW, cZ, c0, ga, gb, gc, c1, c2, c3, c4, c5, gd int32
	var ge, an, c6, c7, c8, c9, g, da, db, gf, gg, dc, dd, aZ, de, gh int32
	var df, bX, dg, dh, ao, gi, gj, gk, gl, bY, di, dj, dk, gm, gn, gp int32
	var a0, dl, bZ, dm, dn, b0, do, ap, aq, dp, dq, o, dr, ds, gq, b1 int32
	var s, ar, gr, gs, dt, du, dv, dw, dx, f, l, dy, dz, dA, gt, gu int32
	var dB, dC, a1, dD, gv, dE, b2, dF, dG, as, gw, gx, gy, gz, b3, dH int32
	var dI, gA, gB, gC, a2, dJ, b4, dK, dL, dM, b5, at, au, dN, dO, p int32
	var dP, dQ, gD, b6, t, av, gE, gF, dR, dS, dT, dU, dV, j, u, dW int32
	var dX, dY, dZ, d0, d1, gG, gH, ac, d2, d3, d4, d5, d6, d7, gI, d8 int32
	var gJ, d9, gK, gL, r, ea, eb, gM, gN, ec, E, ed, b7, ee, ef, eg int32
	var b8, b9, gO, eh, gP, ei, gQ, gR, F, ej, gS, ca, cb, cc, ek, el int32
	var em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, gT, ey, ez, gU int32
	var gV, gW, a3, eA, a4, eB, eC, eD, eE, eF, eG, eH, eI, eJ, gX, eK int32
	var eL, gY, gZ, g0, v, ad, ae, af, ag, ah, ai, eM, eN, aw, ax, ay int32
	var az, aA, aB, aC, a5, a6, a7, a8, a9, ba, bb, eO, eP, G, H, I int32
	var J, K, L, aD, bc, eQ, eR, eS, eT, eU, eV, eW, eX, eY, bd, be int32
	var bf, bg, bh, bi, bj, aE, aF, aG, aH, aI, aJ, aK, eZ, e0, N, O int32
	var P, Q, R, S, T, U, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa int32
	var fb, w, V, x, y, z, A, fc, cd, bk, bl, bm, bn, bo, bp, fd int32
	var fe, bq, br, W, bs, X, ff, fg, fh, fi, bt, bu, fj, bv, aL, B int32
	var fk, fl, bw, fm, fn, bx, fo, fp, by, fq, fr, aM, bz, g1, g2, g3 int32
	var bA, fs, ft, bB, fu, fv, bC, fw, fx, fy, aN, aO int32
	var g4, g5 int64
	_, _, _, _, _, _, _, _ = fE, gl, gp, gz, gC, gW, g0, g3
	ce = 0
	fz = m.G0
	b = fz - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 0
	cf = m.G1
	g4 = *(*int64)(unsafe.Add(a, uint32(cf)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(cf)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g5
	if l3 == ce {
		goto D
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aP < 0 {
		goto e
	}
	if aP == 0 {
		goto D
	}
	cg = l1 + l2<<2
	switch l2 {
	case 0:
		goto aw
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto ax
	default:
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 3
	aQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aQ + 43945
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aQ + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aQ + 29034
	fC = m.G16
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_Format(m, fD, aQ+105968, b+96)
	a = m.M
f:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bB == 0 {
		goto n
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < fu {
		goto n
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = fv
	if fv != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
n:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bC == 0 {
		goto o
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < fw {
		goto o
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = fx
	if fx != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
o:
	fy = m.G1
	Fn2583(m, fy+43923, 589, fy+2886)
	a = m.M
	aN = 0
	aO = b
g:
	m.G0 = aO + 192
	return aN
e:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bA == 0 {
		goto f
	}
	fs = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fs {
		goto f
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = ft
	if ft != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+144))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 3
	bz = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bz + 43945
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bz + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bz + 29034
	g1 = m.G16
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = m.Env.PyErr_Format(m, g2, bz+105968, b+128)
	a = m.M
	goto e
az:
	aM = Z + 2
	goto c
aA:
	aM = Z + 3
	goto c
aB:
	aM = l2 + bM
	goto c
h:
	q = *(*int32)(unsafe.Add(a, uint32(b)+180))
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aR {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aR + 1
	if aR == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aR + 2
G:
	fM = *(*int32)(unsafe.Add(a, uint32(b)+184))
	n = *(*int32)(unsafe.Add(a, uint32(b)+176))
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cq
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = q
	i = m.Env.PyObject_VectorcallMethod(m, fO, b+160, int32(-2147483647), cq)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cr {
		goto H
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cs
	if cs != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
H:
	if i != 0 {
		goto aC
	}
	bt = q
	bu = 596
p:
	fj = m.G1
	Fn2583(m, fj+43923, bu, fj+2886)
	a = m.M
	bv = bt
	aL = 0
	B = b
aD:
	fk = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fk {
		goto I
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = fl
	if fl != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
I:
	bw = *(*int32)(unsafe.Add(a, uint32(B)+176))
	if bw == 0 {
		goto q
	}
	fm = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fm {
		goto q
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = fn
	if fn != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
q:
	bx = *(*int32)(unsafe.Add(a, uint32(B)+180))
	if bx == 0 {
		goto r
	}
	fo = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fo {
		goto r
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = fp
	if fp != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
r:
	by = *(*int32)(unsafe.Add(a, uint32(B)+184))
	if by == 0 {
		aN = aL
		aO = B
		goto g
	}
	fq = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fq {
		aN = aL
		aO = B
		goto g
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = fr
	if fr != 0 {
		aN = aL
		aO = B
		goto g
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	aN = aL
	aO = B
	goto g
J:
	cn = 3
	co = l2 & cn
	if co == cn {
		bO = l2
		goto aE
	}
	bL = b + 176 + l2<<2
	bM = 0
aF:
	fH = *(*int32)(unsafe.Add(a, uint32(bL)))
	if fH == 0 {
		goto aB
	}
	bN = bM + 1
	if co^bN != 3 {
		bL = bL + 4
		bM = bN
		goto aF
	}
	bO = l2 + bN
aE:
	if uint32(l2) < 3 {
		goto h
	}
	Y = b + 176 + bO<<2
	Z = bO
aG:
	fI = *(*int32)(unsafe.Add(a, uint32(Y)))
	if fI == 0 {
		aM = Z
		goto c
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	if fJ != 0 {
		goto aH
	}
	aM = Z + 1
	goto c
aw:
	bK = 0
	fF = m.G1
	fG = Fn2685(m, l3, cg, b+160, bK, b+176, l2, aP, fF+43945, bK)
	a = m.M
	if fG < bK {
		goto e
	}
	goto J
D:
	if l2 != 3 {
		goto ay
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	ck = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ck {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = ck + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cl {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cl + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < cm {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cm + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bJ
	goto h
E:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)))
	cj = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cj {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cj + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bF
	bG = 0
	fA = m.G1
	fB = Fn2685(m, l3, cg, b+160, bG, b+176, l2, aP, fA+43945, bG)
	a = m.M
	if fB < bG {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto J
F:
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ci {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = ci + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bE
	goto E
ax:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ch {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = ch + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bD
	goto F
aH:
	fK = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	if fK == 0 {
		goto az
	}
	fL = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	if fL == 0 {
		goto aA
	}
	cp = Z + 4
	if cp != 3 {
		Y = Y + 16
		Z = cp
		goto aG
	}
	goto h
aC:
	ct = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ct {
		goto K
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cu
	if cu != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
K:
	fP = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[12])))
	fQ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(fQ)+72))
	if cw == 0 {
		goto aO
	}
	fR = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, n, cv)
	a = m.M
	C = fR
aP:
	if C == 0 {
		goto L
	}
	cx = m.Env.PyObject_Size(m, C)
	a = m.M
	if cx != -1 {
		goto aQ
	}
	aj = 0
	aE = aj
	aF = C
	aG = 597
	aH = aj
	aI = aj
	aJ = aj
	aK = aj
M:
	eZ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eZ {
		N = aE
		O = b
		P = aG
		Q = aH
		R = i
		S = aI
		T = aJ
		U = aK
		goto s
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = e0
	if e0 != 0 {
		N = aE
		O = b
		P = aG
		Q = aH
		R = i
		S = aI
		T = aJ
		U = aK
		goto s
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	N = aE
	O = b
	P = aG
	Q = aH
	R = i
	S = aI
	T = aJ
	U = aK
s:
	if U == 0 {
		goto t
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < e1 {
		goto t
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = e2
	if e2 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
t:
	if N == 0 {
		w = O
		V = P
		x = Q
		y = R
		z = S
		A = T
		goto a
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < e3 {
		w = O
		V = P
		x = Q
		y = R
		z = S
		A = T
		goto a
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = e4
	if e4 != 0 {
		w = O
		V = P
		x = Q
		y = R
		z = S
		A = T
		goto a
	}
	e5 = N
	e6 = O
	e7 = P
	e8 = Q
	e9 = R
	fa = S
	fb = T
aR:
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
	w = e6
	V = e7
	x = e8
	y = e9
	z = fa
	A = fb
a:
	fc = m.G1
	Fn2583(m, fc+43923, V, fc+2886)
	a = m.M
	cd = 0
	if z == cd {
		bq = cd
		br = w
		W = x
		bs = y
		X = A
		goto u
	}
	bk = cd
	bl = w
	bm = x
	bn = y
	bo = z
	bp = A
aS:
	fd = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fd {
		bq = bk
		br = bl
		W = bm
		bs = bn
		X = bp
		goto u
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fe
	if fe != 0 {
		bq = bk
		br = bl
		W = bm
		bs = bn
		X = bp
		goto u
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	bq = bk
	br = bl
	W = bm
	bs = bn
	X = bp
u:
	if W == 0 {
		goto v
	}
	ff = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ff {
		goto v
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fg
	if fg != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
v:
	if X == 0 {
		goto w
	}
	fh = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fh {
		goto w
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fi
	if fi != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
w:
	bv = bs
	aL = bq
	B = br
	goto aD
aO:
	fS = m.Env.PyObject_GetAttr(m, n, cv)
	a = m.M
	C = fS
	goto aP
L:
	bt = i
	bu = 597
	goto p
aQ:
	cy = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cy {
		goto N
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cz
	if cz != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
N:
	cA = 597
	ak = m.Env.PyLong_FromSsize_t(m, cx)
	a = m.M
	if ak == 0 {
		bt = i
		bu = cA
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ak
	fT = m.G41
	aa = Fn2575(m, fT, b+164, -2147483647)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cB {
		goto O
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cC
	if cC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
O:
	if aa == 0 {
		bt = i
		bu = cA
		goto p
	}
	fU = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[12])))
	fV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(fV)+72))
	if cE == 0 {
		goto aT
	}
	fW = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, n, cD)
	a = m.M
	ab = fW
aU:
	if ab != 0 {
		goto aV
	}
	al = 0
	a5 = al
	a6 = al
	a7 = 597
	a8 = aa
	a9 = al
	ba = al
	bb = al
aW:
	eO = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eO {
		G = a5
		H = a6
		I = a7
		J = a9
		K = ba
		L = bb
		goto d
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = eP
	if eP != 0 {
		G = a5
		H = a6
		I = a7
		J = a9
		K = ba
		L = bb
		goto d
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	G = a5
	H = a6
	I = a7
	J = a9
	K = ba
	L = bb
d:
	aD = 0
	if G == aD {
		bd = aD
		be = H
		bf = I
		bg = J
		bh = K
		bi = L
		bj = aD
		goto P
	}
	bc = G
	eQ = H
	eR = I
	eS = J
	eT = K
	eU = L
	eV = aD
	eW = aD
aX:
	eX = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eX {
		goto Q
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = eY
	if eY != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
Q:
	bd = eW
	be = eQ
	bf = eR
	bg = eS
	bh = eT
	bi = eU
	bj = eV
P:
	if be == 0 {
		N = bd
		O = b
		P = bf
		Q = bg
		R = i
		S = bh
		T = bi
		U = bj
		goto s
	}
	aE = bd
	aF = be
	aG = bf
	aH = bg
	aI = bh
	aJ = bi
	aK = bj
	goto M
aT:
	fX = m.Env.PyObject_GetAttr(m, n, cD)
	a = m.M
	ab = fX
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	cF = b + 164
	cG = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[13])))
	bP = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[14])))
	if bP != fY {
		goto aY
	}
	cH = 24
aZ:
	cI = *(*int32)(unsafe.Add(a, uint32(aS+cH)))
	if cI == 0 {
		goto R
	}
	f1 = m.T0[cI].(func(*base.Module, int32, int32, int32, int32) int32)(m, aS, cF, -2147483646, 0)
	a = m.M
	k = f1
a0:
	cJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cJ {
		goto S
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cK
	if cK != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
S:
	cL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cL {
		goto T
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cM
	if cM != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
T:
	if k == 0 {
		goto L
	}
	cN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f3 = m.G11
	if cN == f3 {
		goto a1
	}
	f4 = m.G13
	if cN != f4 {
		goto a2
	}
a1:
	cO = *(*int32)(unsafe.Add(a, uint32(k)))
	if cO <= 1073741823 {
		goto a3
	}
	c = k
	aY = 0
	am = 0
x:
	bS = 0
	d = bS
	D = aY
	h = bS
	e = bS
a4:
	if am != 0 {
		goto a5
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f8 = m.G11
	cV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f7 != f8 {
		goto a6
	}
	if cV <= D {
		goto i
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(f9+D<<2)))
	cW = *(*int32)(unsafe.Add(a, uint32(bT)))
	if cW < 1073741824 {
		bV = bT
		cY = cW
		goto U
	}
	bW = bT
V:
	g = bW
	da = D + 1
a7:
	db = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gf = m.G13
	if db == gf {
		goto a8
	}
	gg = m.G11
	if db != gg {
		goto a9
	}
	dc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dc != 2 {
		ao = dc
		goto W
	}
	dd = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < de {
		df = dd
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = de + 1
	gh = *(*int32)(unsafe.Add(a, uint32(g)+12))
	df = gh
ba:
	bX = *(*int32)(unsafe.Add(a, uint32(df)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(bX)))
	if dg <= 1073741823 {
		dn = dg
		b0 = bX
		do = aZ
		goto X
	}
	ap = bX
	aq = aZ
Y:
	dp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dp {
		f = ap
		l = aq
		goto j
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dq
	if dq == 0 {
		dv = g
		dw = ap
		dx = aq
		goto Z
	}
	f = ap
	l = aq
j:
	if h == 0 {
		goto y
	}
	dy = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dy {
		goto y
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dz
	if dz != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	dA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gt = m.G13
	if dA == gt {
		goto bb
	}
	gu = m.G11
	if dA != gu {
		goto bc
	}
	dB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dB != 2 {
		as = dB
		goto aa
	}
	dC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dD {
		dE = dC
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dD + 1
	gv = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dE = gv
bd:
	b2 = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(b2)))
	if dF <= 1073741823 {
		dL = dF
		dM = a1
		b5 = b2
		goto ab
	}
	at = a1
	au = b2
ac:
	dN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dN {
		j = at
		u = au
		goto k
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dO
	if dO == 0 {
		dT = at
		dU = f
		dV = au
		goto ad
	}
	j = at
	u = au
k:
	if d == 0 {
		goto z
	}
	dW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dW {
		goto z
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dX
	if dX != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	if e == 0 {
		goto A
	}
	dY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dY {
		goto A
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dZ
	if dZ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	d0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = d0 + 1
be:
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d1
	gG = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = j
	ac = m.Env.PyObject_VectorcallMethod(m, gH, b+160, int32(-2147483647), d1)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d2 {
		goto ae
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = d3
	if d3 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ae:
	if ac != 0 {
		goto bf
	}
	b8 = 598
	b9 = 0
af:
	bd = 0
	be = c
	bf = b8
	bg = j
	bh = l
	bi = u
	bj = b9
	goto P
R:
	f2 = m.Env.PyObject_VectorcallDict(m, aS, cF, int32(-2147483646), int32(0))
	a = m.M
	k = f2
	goto a0
aY:
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+85)))
	if fZ&8 == 0 {
		goto R
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(bP)+28))
	cH = f0
	goto aZ
l:
	if az == 0 {
		G = aw
		H = ax
		I = ay
		J = aA
		K = aB
		L = aC
		goto d
	}
	a5 = aw
	a6 = ax
	a7 = ay
	a8 = az
	a9 = aA
	ba = aB
	bb = aC
	goto aW
b:
	eM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eM {
		goto ag
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eN
	if eN != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ag:
	aw = 0
	ax = ad
	ay = ae
	az = ai
	aA = af
	aB = ag
	aC = ah
	goto l
ah:
	if 1073741823 < bR {
		c = aV
		aY = aW
		am = aX
		goto x
	}
	cU = bR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cU
	if cU != 0 {
		c = aV
		aY = aW
		am = aX
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	c = aV
	aY = aW
	am = aX
	goto x
a2:
	cR = 597
	cS = 0
	aT = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if aT != 0 {
		goto bg
	}
	aU = 0
	v = k
	ad = aU
	ae = cR
	af = aU
	ag = cS
	ah = aU
	ai = aU
	goto b
a3:
	cP = cO + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = cP
	cQ = 0
	bR = cP
	aV = k
	aW = cQ
	aX = cQ
	goto ah
bg:
	f5 = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(f5)+112))
	if cT == 0 {
		bQ = 0
		v = k
		ad = aT
		ae = cR
		af = bQ
		ag = cS
		ah = bQ
		ai = bQ
		goto b
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(k)))
	bR = f6
	aV = aT
	aW = -1
	aX = cT
	goto ah
ai:
	eG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eG {
		goto aj
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eH
	if eH != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aj:
	eI = 0
	eJ = 597
	gX = Fn2720(m)
	a = m.M
	if gX != 0 {
		aw = eI
		ax = c
		ay = eJ
		az = s
		aA = d
		aB = h
		aC = e
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eF
	eK = m.G1
	if s != 0 {
		goto bh
	}
	eL = 29034
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eK + eL
	gY = m.G34
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	g0 = m.Env.PyErr_Format(m, gZ, eK+55203, b+80)
	a = m.M
	aw = eI
	ax = c
	ay = eJ
	az = s
	aA = d
	aB = h
	aC = e
	goto l
ak:
	eD = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eD {
		goto al
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eE
	if eE != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
al:
	aw = eA
	ax = c
	ay = 597
	az = eC
	aA = d
	aB = eB
	aC = e
	goto l
m:
	eA = 0
	a4 = f
	eB = l
	eC = a3
	goto ak
am:
	ev = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ev {
		goto an
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ew
	if ew != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
an:
	ex = 597
	gT = Fn2720(m)
	a = m.M
	if gT == 0 {
		goto bj
	}
	G = t
	H = c
	I = ex
	J = d
	K = l
	L = e
	goto d
bk:
	ek = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ek {
		goto ao
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = el
	if el != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ao:
	em = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < em {
		goto ap
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = en
	if en != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ap:
	eo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eo {
		goto aq
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ep
	if ep != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aq:
	eq = m.G5
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < er {
		et = eq
		goto bl
	}
	es = m.G5
	*(*int32)(unsafe.Add(a, uint32(es))) = er + 1
	et = es
bl:
	bk = et
	bl = b
	bm = j
	bn = i
	bo = l
	bp = u
	goto aS
B:
	v = ca
	ad = c
	ae = cb
	af = j
	ag = l
	ah = u
	ai = cc
	goto b
bm:
	gO = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[12])))
	gP = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(gP)+72))
	if ei == 0 {
		goto bn
	}
	gQ = m.T0[ei].(func(*base.Module, int32, int32) int32)(m, n, eh)
	a = m.M
	F = gQ
bo:
	ej = 599
	if F != 0 {
		goto bp
	}
	ca = E
	cb = ej
	cc = 0
	goto B
bq:
	gI = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[15])))
	gJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(gJ)+72))
	if d9 == 0 {
		goto br
	}
	gK = m.T0[d9].(func(*base.Module, int32, int32) int32)(m, n, d8)
	a = m.M
	r = gK
bs:
	ea = 599
	if r != 0 {
		goto bt
	}
	b8 = ea
	b9 = 0
	goto af
i:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c2 {
		goto ar
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c3
	if c3 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = i
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c4
	c5 = 602
	gd = m.G21
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	an = Fn2575(m, ge, b+164, -2147483647)
	a = m.M
	if an == c4 {
		w = b
		V = c5
		x = d
		y = i
		z = h
		A = e
		goto a
	}
	c6 = 0
	Fn2618(m, an, c6, c6)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c7 {
		w = b
		V = c5
		x = d
		y = i
		z = h
		A = e
		goto a
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c8
	c9 = 602
	if c8 != 0 {
		w = b
		V = c9
		x = d
		y = i
		z = h
		A = e
		goto a
	}
	e5 = an
	e6 = b
	e7 = c9
	e8 = d
	e9 = i
	fa = h
	fb = e
	goto aR
a5:
	cZ = m.T0[am].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if cZ != 0 {
		g = cZ
		da = D
		goto a7
	}
	c0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c0 == 0 {
		goto i
	}
	ga = m.G15
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = Fn2607(m, c0, gb)
	a = m.M
	if gc != 0 {
		goto bu
	}
	c1 = 0
	aE = c1
	aF = c
	aG = 597
	aH = d
	aI = h
	aJ = e
	aK = c1
	goto M
U:
	*(*int32)(unsafe.Add(a, uint32(bV))) = cY + 1
	bW = bV
	goto V
a6:
	if cV <= D {
		goto i
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c+16+D<<2)))
	cX = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < cX {
		bW = bU
		goto V
	}
	bV = bU
	cY = cX
	goto U
bu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
Z:
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
	f = dw
	l = dx
	goto j
bv:
	dr = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dr {
		goto as
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ds
	if ds != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
as:
	gq = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(gq)+112))
	s = m.T0[b1].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if s != 0 {
		goto bw
	}
	eF = 0
	goto ai
at:
	v = g
	ad = c
	ae = 597
	af = d
	ag = h
	ah = e
	ai = 0
	goto b
a9:
	o = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if o != 0 {
		goto bv
	}
	goto at
X:
	*(*int32)(unsafe.Add(a, uint32(b0))) = dn + 1
	ap = b0
	aq = do
	goto Y
bx:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dl = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dl {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = dl + 1
by:
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	dm = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741824 <= dm {
		ap = bZ
		aq = a0
		goto Y
	}
	dn = dm
	b0 = bZ
	do = a0
	goto X
W:
	if ao < 3 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	gi = m.G1
	gj = m.G34
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = m.Env.PyErr_Format(m, gk, gi+106052, b+48)
	a = m.M
	goto at
a8:
	dh = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dh == 2 {
		goto bx
	}
	ao = dh
	goto W
bz:
	bY = 0
	di = 597
	if ao < bY {
		v = g
		ad = c
		ae = di
		af = d
		ag = h
		ah = e
		ai = bY
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	dj = m.G1
	if ao == 1 {
		goto bA
	}
	dk = 29034
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dj + dk
	gm = m.G34
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = m.Env.PyErr_Format(m, gn, dj+55203, b+64)
	a = m.M
	v = g
	ad = c
	ae = di
	af = d
	ag = h
	ah = e
	ai = bY
	goto b
bA:
	dk = 106588
	goto bB
bw:
	ar = m.T0[b1].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if ar == 0 {
		eF = 1
		goto ai
	}
	gr = m.T0[b1].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	gs = Fn2719(m, gr, 2)
	a = m.M
	if !(0 <= gs) {
		eA = o
		a4 = ar
		eB = h
		eC = s
		goto ak
	}
	dt = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dt {
		f = ar
		l = s
		goto j
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = du
	if du != 0 {
		f = ar
		l = s
		goto j
	}
	dv = o
	dw = ar
	dx = s
	goto Z
ad:
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
	j = dT
	u = dV
	goto k
bc:
	p = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if p != 0 {
		goto bC
	}
	a3 = 0
	goto m
ab:
	*(*int32)(unsafe.Add(a, uint32(b5))) = dL + 1
	at = dM
	au = b5
	goto ac
bD:
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dJ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dJ {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = dJ + 1
bE:
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	dK = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741824 <= dK {
		at = a2
		au = b4
		goto ac
	}
	dL = dK
	dM = a2
	b5 = b4
	goto ab
aa:
	if as < 3 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	gw = m.G1
	gx = m.G34
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = m.Env.PyErr_Format(m, gy, gw+106052, b)
	a = m.M
	a3 = 0
	goto m
bb:
	dG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dG == 2 {
		goto bD
	}
	as = dG
	goto aa
bF:
	b3 = 0
	if as < b3 {
		a3 = b3
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = as
	dH = m.G1
	if as == 1 {
		goto bG
	}
	dI = 29034
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dH + dI
	gA = m.G34
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = m.Env.PyErr_Format(m, gB, dH+55203, b+16)
	a = m.M
	a3 = b3
	goto m
bG:
	dI = 106588
	goto bH
bC:
	dP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dP {
		goto au
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dQ
	if dQ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
au:
	gD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(gD)+112))
	t = m.T0[b6].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if t == 0 {
		eu = 0
		goto am
	}
	av = m.T0[b6].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if av == 0 {
		eu = 1
		goto am
	}
	gE = m.T0[b6].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	gF = Fn2719(m, gE, 2)
	a = m.M
	if !(0 <= gF) {
		bc = t
		eQ = c
		eR = 597
		eS = d
		eT = l
		eU = e
		eV = av
		eW = p
		goto aX
	}
	dR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dR {
		j = t
		u = av
		goto k
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dS
	if dS != 0 {
		j = t
		u = av
		goto k
	}
	dT = t
	dU = p
	dV = av
	goto ad
bf:
	d4 = 0
	d5 = Fn2707(m, ac, i)
	a = m.M
	if !(d4 <= d5) {
		ca = ac
		cb = 598
		cc = d4
		goto B
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < d6 {
		goto av
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = d7
	if d7 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
av:
	if d5 == 0 {
		d = j
		D = da
		h = l
		e = u
		goto a4
	}
	goto bq
br:
	gL = m.Env.PyObject_GetAttr(m, n, d8)
	a = m.M
	r = gL
	goto bs
bt:
	eb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eb {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = eb + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fM
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = j
	gM = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = r
	ec = 0
	E = m.Env.PyObject_VectorcallMethod(m, gN, b+160, int32(-2147483645), ec)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ed {
		goto C
	}
	b7 = ed + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b7
	if b7 != 0 {
		ef = b7
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ee {
		goto C
	}
	ef = ee
bJ:
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eg
	if eg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	if E != 0 {
		goto bm
	}
	b8 = ea
	b9 = ec
	goto af
bn:
	gR = m.Env.PyObject_GetAttr(m, n, eh)
	a = m.M
	F = gR
	goto bo
bp:
	gS = m.Env.PyObject_SetItem(m, F, l, E)
	a = m.M
	if 0 <= gS {
		goto bk
	}
	ca = E
	cb = ej
	cc = F
	goto B
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eu
	ey = m.G1
	if t != 0 {
		goto bK
	}
	ez = 29034
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ey + ez
	gU = m.G34
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = m.Env.PyErr_Format(m, gV, ey+55203, b+32)
	a = m.M
	G = t
	H = c
	I = ex
	J = d
	K = l
	L = e
	goto d
bK:
	ez = 106588
	goto bL
bh:
	eL = 106588
	goto bi
}
func Fn3677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eo, b, bq, ep, aS, br, eq, er, h, bs, bt, bu, es, et, eu, ev int32
	var ew, bv, bw, aT, ex, ey, ez, eA, bx, eB, aU, eC, Z, by, bz, eD int32
	var eE, eF, bA, k, eG, bB, eH, bC, eI, eJ, l, eK, bD, eL, bE, eM int32
	var eN, O, bF, bG, eO, eP, aV, aW, bH, bI, bJ, bK, aa, P, bL, bM int32
	var bN, e, bO, bP, bQ, bR, bS, bT, Q, bU, eQ, eR, eS, eT, bV, bW int32
	var bX, bY, bZ, ab, au, b0, b1, av, eU, eV, eW, b2, F, b3, eX, b4 int32
	var eY, b5, eZ, e0, w, e1, b6, e2, b7, e3, e4, x, aX, b8, b9, ac int32
	var aY, c, ca, e5, aZ, e6, ad, cb, cc, cd, e7, e8, e9, a0, fa, a1 int32
	var ae, ce, cf, fb, a2, fc, af, cg, ch, ci, fd, fe, ff, a3, fg, a4 int32
	var ag, cj, ck, fh, a5, fi, ah, cl, cm, fj, fk, fl, cn, r, fm, co int32
	var fn, cp, fo, fp, y, cq, cr, fq, cs, fr, ct, fs, ft, R, cu, cv int32
	var fu, fv, a6, a7, cw, cx, cy, cz, cA, S, ai, cB, cC, f, cD, cE int32
	var cF, cG, cH, cI, a8, cJ, fw, fx, cK, cL, cM, aw, fy, cN, cO, g int32
	var a9, ax, G, B, fz, fA, cP, fB, ba, cQ, bb, cR, bc, cS, bd, cT int32
	var cU, fC, fD, fE, cV, cW, cX, j, cY, cZ, fF, fG, c0, fH, be, fI int32
	var aj, c1, c2, fJ, fK, fL, c3, z, fM, fN, ak, al, c4, c5, bf, bg int32
	var c6, c7, C, H, ay, az, c8, d, c9, da, db, dc, dd, fO, fP, fQ int32
	var fR, de, df, I, dg, dh, D, di, dj, dk, dl, dm, dn, do, bh, dp int32
	var s, t, i, fS, fT, fU, fV, E, fW, dq, fX, dr, fY, fZ, J, ds int32
	var dt, du, dv, dw, f0, f1, dx, dy, f2, bi, f3, am, dz, dA, f4, f5 int32
	var f6, dB, A, f7, dC, f8, dD, f9, ga, u, dE, dF, dG, dH, dI, dJ int32
	var gb, gc, gd, ge, v, dK, dL, gf, gg, bj, bk, dM, dN, dO, dP, T int32
	var dQ, an, dR, dS, dT, dU, dV, dW, dX, dY, K, U, V, W, X, Y int32
	var dZ, d0, aA, aB, aC, aD, aE, d1, d2, d3, d4, bl, bm, bn, bo, bp int32
	var aF, aG, ao, aH, aI, aJ, d5, d6, aK, aL, aM, aN, aO, d7, d8, L int32
	var N, d9, n, o, p, q, ea, ap, aq, ar, as, eb, ec, ed, ee, ef int32
	var eg, aP, eh, ei, aQ, ej, ek, aR, el, em, en, at int32
	var gh int64
	_, _, _ = ew, eA, eW
	eo = m.G0
	b = eo - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	bq = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ep
	gh = *(*int64)(unsafe.Add(a, uint32(bq)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gh
	if l3 == 0 {
		goto C
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aS < 0 {
		goto d
	}
	if aS == 0 {
		goto C
	}
	if l2 != 0 {
		goto D
	}
	br = 0
	eq = m.G1
	er = Fn3636(m, l3, l1+l2<<2, b+56, b+72, br, aS, eq+60154)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if er < br {
		goto aC
	}
	if h != 0 {
		goto aD
	}
	bt = b + 56
aE:
	bu = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(bt)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bu + 60154
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = et
	eu = m.G16
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_Format(m, ev, bu+96123, b+48)
	a = m.M
aC:
	if h == 0 {
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bv {
		goto d
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bw
	if bw != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aR == 0 {
		goto l
	}
	el = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < el {
		goto l
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = em
	if em != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
l:
	en = m.G1
	Fn3539(m, en+60135, 396, en+3459)
	a = m.M
	at = 0
i:
	m.G0 = b + 80
	return at
E:
	if ar == 0 {
		goto m
	}
	eb = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eb {
		goto m
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ec
	if ec != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
m:
	if as == 0 {
		goto n
	}
	ed = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ed {
		goto n
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ee
	if ee != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
n:
	if aq == 0 {
		goto o
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ef {
		goto o
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eg
	if eg != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
o:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aP == 0 {
		goto p
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eh {
		goto p
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ei
	if ei != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
p:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aQ == 0 {
		at = ap
		goto i
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ej {
		at = ap
		goto i
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ek
	if ek != 0 {
		at = ap
		goto i
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	at = ap
	goto i
a:
	ea = m.G1
	Fn3539(m, ea+60135, q, ea+3459)
	a = m.M
	ap = 0
	aq = n
	ar = o
	as = p
	goto E
b:
	d9 = 0
	n = L
	o = d9
	p = d9
	q = N
	goto a
F:
	L = 0
	N = 397
	goto b
G:
	d7 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < d7 {
		n = aL
		o = aM
		p = aN
		q = aO
		goto a
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = d8
	if d8 != 0 {
		n = aL
		o = aM
		p = aN
		q = aO
		goto a
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	n = aL
	o = aM
	p = aN
	q = aO
	goto a
q:
	d5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < d5 {
		goto H
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = d6
	if d6 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
H:
	if aF == 0 {
		n = aG
		o = aH
		p = aI
		q = aJ
		goto a
	}
	aK = aF
	aL = aG
	aM = aH
	aN = aI
	aO = aJ
	goto G
r:
	aF = 0
	aG = bl
	ao = bm
	aH = bn
	aI = bo
	aJ = bp
	goto q
I:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if b2 != 0 {
		goto aF
	}
	if 1073741823 < F {
		goto J
	}
	b3 = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b3
	if b3 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	eX = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[19])))
	eY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(eY)+72))
	if b5 == 0 {
		goto aG
	}
	eZ = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, h, b4)
	a = m.M
	w = eZ
aH:
	if w == 0 {
		L = Q
		N = bU
		goto b
	}
	e1 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[20])))
	e2 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(e2)+72))
	if b7 == 0 {
		goto aI
	}
	e3 = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, w, b6)
	a = m.M
	x = e3
aJ:
	if x != 0 {
		goto aK
	}
	aX = 0
	bl = aX
	bm = w
	bn = aX
	bo = aX
	bp = 397
	goto r
D:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = av + 60154
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = av + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = av + 29034
	eU = m.G16
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_Format(m, eV, av+105968, b+16)
	a = m.M
	goto d
aL:
	bx = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[21])))
	aU = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[22])))
	eC = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, eB, aU, eC)
	a = m.M
	if Z == 0 {
		goto aM
	}
	by = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < by {
		k = Z
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = by + 1
	k = Z
K:
	eG = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[19])))
	eH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(eH)+72))
	if bC == 0 {
		goto aN
	}
	eI = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, h, bB)
	a = m.M
	l = eI
aO:
	if l == 0 {
		goto L
	}
	eK = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[20])))
	eL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(eL)+72))
	if bE == 0 {
		goto aP
	}
	eM = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, l, bD)
	a = m.M
	O = eM
aQ:
	if O == 0 {
		goto L
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bF {
		goto M
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bG
	if bG != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	eO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eP = m.G32
	if eO == eP {
		goto aR
	}
	aa = k
	P = 0
	bL = b + 60
	bM = -2147483647
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	bN = 0
	e = Fn3535(m, aa, bL, bM, bN)
	a = m.M
	if P == bN {
		goto s
	}
	bO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bO {
		goto s
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bP
	if bP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
s:
	bQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bQ {
		goto N
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bR
	if bR != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
N:
	bS = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bS {
		goto O
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bT
	if bT != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
O:
	Q = 0
	bU = 397
	if e == Q {
		L = Q
		N = bU
		goto b
	}
	eQ = m.G26
	if e == eQ {
		goto P
	}
	eR = m.G14
	if e == eR {
		goto P
	}
	eS = m.G5
	if e != eS {
		goto aT
	}
P:
	eT = m.G26
	b2 = base.B2i32(e == eT)
	goto I
C:
	if l2 != 0 {
		goto D
	}
	aT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aT + 60154
	ex = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ex
	ey = m.G16
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_Format(m, ez, aT+96123, b)
	a = m.M
	goto d
aD:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bs != 0 {
		goto aL
	}
	bt = b + 56 | 4
	goto aE
aM:
	bz = m.Env.PyErr_Occurred(m)
	a = m.M
	if bz == 0 {
		goto aU
	}
	eD = m.G20
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_GivenExceptionMatches(m, bz, eE)
	a = m.M
	if eF == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aU:
	bA = Fn3542(m, aU)
	a = m.M
	if bA == 0 {
		goto F
	}
	k = bA
	goto K
aN:
	eJ = m.Env.PyObject_GetAttr(m, h, bB)
	a = m.M
	l = eJ
	goto aO
L:
	bY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bY {
		goto Q
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bZ
	if bZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	ab = 0
	au = 397
	if l == ab {
		L = ab
		N = au
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b0 {
		L = ab
		N = au
		goto b
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b1
	if b1 != 0 {
		L = ab
		N = au
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	L = ab
	N = au
	goto b
aP:
	eN = m.Env.PyObject_GetAttr(m, l, bD)
	a = m.M
	O = eN
	goto aQ
aR:
	aV = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bH {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bH + 1
aV:
	bI = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bI {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bI + 1
aW:
	bJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bJ {
		goto R
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bK
	if bK != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	aa = aV
	P = aW
	bL = b + 56
	bM = 2
	goto aS
aT:
	bV = 0
	bW = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if bV <= bW {
		b2 = bW
		goto I
	}
	bX = 0
	bl = bX
	bm = e
	bn = bV
	bo = bX
	bp = 397
	goto r
c:
	ca = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[21])))
	aZ = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[24])))
	e6 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, e5, aZ, e6)
	a = m.M
	if ad == 0 {
		goto aX
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ad)))
	if cb < 1073741824 {
		goto aY
	}
	if c != ad {
		goto t
	}
e:
	ck = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[21])))
	a5 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[25])))
	fi = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, fh, a5, fi)
	a = m.M
	if ah == 0 {
		goto aZ
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cl {
		r = ah
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cl + 1
	r = ah
S:
	fm = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[19])))
	fn = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(fn)+72))
	if cp == 0 {
		goto a0
	}
	fo = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, h, co)
	a = m.M
	y = fo
a1:
	cq = 399
	cr = 0
	if y != 0 {
		goto a2
	}
	bl = 0
	bm = r
	bn = c
	bo = cr
	bp = cq
	goto r
T:
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	c = aY
	goto c
aI:
	e4 = m.Env.PyObject_GetAttr(m, w, b6)
	a = m.M
	x = e4
	goto aJ
aF:
	if 1073741823 < F {
		c = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = F + 1
	if F == 1073741823 {
		c = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F == 0 {
		aY = e
		goto T
	}
	c = e
	goto c
aG:
	e0 = m.Env.PyObject_GetAttr(m, h, b4)
	a = m.M
	w = e0
	goto aH
aK:
	b8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b8 {
		goto U
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b9
	if b9 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
U:
	ac = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ac {
		c = x
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ac + 1
	if ac == 1073741823 {
		c = x
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ac
	if ac != 0 {
		c = x
		goto c
	}
	aY = x
	goto T
V:
	n = d3
	o = c
	p = 0
	q = d4
	goto a
j:
	d3 = Q
	d4 = 398
	goto V
W:
	d1 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < d1 {
		n = aA
		o = aB
		p = aD
		q = aE
		goto a
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = d2
	if d2 != 0 {
		n = aA
		o = aB
		p = aD
		q = aE
		goto a
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	n = aA
	o = aB
	p = aD
	q = aE
	goto a
f:
	dZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dZ {
		goto X
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = d0
	if d0 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
X:
	if W == 0 {
		n = U
		o = V
		p = X
		q = Y
		goto a
	}
	aA = U
	aB = V
	aC = W
	aD = X
	aE = Y
	goto W
g:
	fS = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[26])))
	if fT == 0 {
		goto Y
	}
	fU = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[27])))
	E = Fn3529(m, fV)
	a = m.M
	if E == 0 {
		goto Z
	}
	fW = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[28])))
	fX = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(fX)+72))
	if dr == 0 {
		goto a3
	}
	fY = m.T0[dr].(func(*base.Module, int32, int32) int32)(m, E, dq)
	a = m.M
	J = fY
a4:
	if J != 0 {
		goto a5
	}
	K = E
	U = s
	V = i
	W = 0
	X = t
	Y = 405
	goto f
u:
	dp = 0
	s = dp
	t = dp
	i = c
	goto g
t:
	cf = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[21])))
	a2 = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[29])))
	fc = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, fb, a2, fc)
	a = m.M
	if af == 0 {
		goto a6
	}
	cg = *(*int32)(unsafe.Add(a, uint32(af)))
	if cg < 1073741824 {
		goto a7
	}
	if c == af {
		goto e
	}
	goto u
aa:
	if 1073741823 < a1 {
		goto ab
	}
	ce = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ce
	if ce != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	if c != ae {
		goto t
	}
	goto e
aX:
	cd = m.Env.PyErr_Occurred(m)
	a = m.M
	if cd == 0 {
		goto a8
	}
	e7 = m.G20
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = m.Env.PyErr_GivenExceptionMatches(m, cd, e8)
	a = m.M
	if e9 == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a8:
	a0 = Fn3542(m, aZ)
	a = m.M
	if a0 == 0 {
		goto j
	}
	fa = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = fa
	ae = a0
	goto aa
aY:
	cc = cb + 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cc
	a1 = cc
	ae = ad
	goto aa
ab:
	if c == ae {
		goto e
	}
	goto t
ac:
	if 1073741823 < a4 {
		goto ad
	}
	cj = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cj
	if cj != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	if c != ag {
		goto u
	}
	goto e
a6:
	ci = m.Env.PyErr_Occurred(m)
	a = m.M
	if ci == 0 {
		goto a9
	}
	fd = m.G20
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = m.Env.PyErr_GivenExceptionMatches(m, ci, fe)
	a = m.M
	if ff == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a9:
	a3 = Fn3542(m, a2)
	a = m.M
	if a3 == 0 {
		goto j
	}
	fg = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = fg
	ag = a3
	goto ac
a7:
	ch = cg + 1
	*(*int32)(unsafe.Add(a, uint32(af))) = ch
	a4 = ch
	ag = af
	goto ac
ad:
	if c != ag {
		goto u
	}
	goto e
v:
	d3 = bh
	d4 = 399
	goto V
aZ:
	cm = m.Env.PyErr_Occurred(m)
	a = m.M
	if cm == 0 {
		goto ba
	}
	fj = m.G20
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = m.Env.PyErr_GivenExceptionMatches(m, cm, fk)
	a = m.M
	if fl == 0 {
		bh = Q
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	cn = Fn3542(m, a5)
	a = m.M
	if cn == 0 {
		bh = Q
		goto v
	}
	r = cn
	goto S
a0:
	fp = m.Env.PyObject_GetAttr(m, h, co)
	a = m.M
	y = fp
	goto a1
a2:
	fq = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[20])))
	fr = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(fr)+72))
	if ct == 0 {
		goto bb
	}
	fs = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, y, cs)
	a = m.M
	R = fs
bc:
	if R != 0 {
		goto bd
	}
	aF = y
	aG = 0
	ao = r
	aH = c
	aI = cr
	aJ = cq
	goto q
bb:
	ft = m.Env.PyObject_GetAttr(m, y, cs)
	a = m.M
	R = ft
	goto bc
bd:
	cu = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cu {
		goto ae
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cv
	if cv != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ae:
	fu = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fv = m.G32
	if fu == fv {
		goto be
	}
	cA = b + 60
	S = 0
	ai = r
	cB = -2147483647
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	cC = 0
	f = Fn3535(m, ai, cA, cB, cC)
	a = m.M
	if S == cC {
		goto w
	}
	cD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cD {
		goto w
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cE
	if cE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
w:
	cF = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cF {
		goto af
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cG
	if cG != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
af:
	cH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cH {
		goto ag
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cI
	if cI != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ag:
	a8 = 0
	if f == a8 {
		bh = a8
		goto v
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fw = m.G11
	if cJ == fw {
		goto bg
	}
	fx = m.G13
	if cJ != fx {
		goto bh
	}
bg:
	cK = 0
	cL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cL {
		g = f
		a9 = cK
		ax = cK
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cL + 1
	cM = 0
	g = f
	a9 = cM
	ax = cM
ah:
	G = a9
	B = 0
bi:
	if ax != 0 {
		goto bj
	}
	fz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fA = m.G11
	cP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fz != fA {
		goto bk
	}
	if cP <= G {
		goto k
	}
	fB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(fB+G<<2)))
	cQ = *(*int32)(unsafe.Add(a, uint32(ba)))
	if cQ < 1073741824 {
		bc = ba
		cS = cQ
		goto ai
	}
	bd = ba
aj:
	cX = G + 1
	j = bd
bl:
	if B == 0 {
		goto x
	}
	cY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cY {
		goto x
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cZ
	if cZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
x:
	fF = m.G5
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+4))
	if j == fG {
		G = cX
		B = j
		goto bi
	}
	c0 = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[21])))
	be = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[22])))
	fI = *(*int32)(unsafe.Add(a, uint32(be)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, fH, be, fI)
	a = m.M
	if aj == 0 {
		goto bm
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c1 {
		z = aj
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = c1 + 1
	z = aj
ak:
	fM = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fN = m.G32
	if fM == fN {
		goto bn
	}
	C = 0
	H = z
	ay = -2147483647
	az = b + 60
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	c8 = 0
	d = Fn3535(m, H, az, ay, c8)
	a = m.M
	if C == c8 {
		goto z
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c9 {
		goto z
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = da
	if da != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
z:
	db = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < db {
		goto al
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dc
	if dc != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
al:
	dd = 403
	if d == 0 {
		do = dd
		goto am
	}
	fO = m.G26
	if d == fO {
		goto an
	}
	fP = m.G14
	if d == fP {
		goto an
	}
	fQ = m.G5
	if d != fQ {
		goto bo
	}
an:
	fR = m.G26
	df = base.B2i32(d == fR)
bp:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if df != 0 {
		goto bq
	}
	if 1073741823 < I {
		goto ao
	}
	dg = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dg
	if dg != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ao:
	dh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dh {
		D = j
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = dh + 1
	D = j
h:
	di = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < di {
		goto ap
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dj
	if dj != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ap:
	dk = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dk {
		s = j
		t = f
		i = D
		goto g
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dl
	if dl != 0 {
		s = j
		t = f
		i = D
		goto g
	}
	dm = j
	dn = D
br:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	s = dm
	t = f
	i = dn
	goto g
be:
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cw {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = cw + 1
bs:
	cx = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cx {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cx + 1
bt:
	cy = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cy {
		goto aq
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cz
	if cz != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aq:
	cA = b + 56
	S = a7
	ai = a6
	cB = 2
	goto bf
bh:
	aw = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if aw == 0 {
		n = a8
		o = c
		p = f
		q = 400
		goto a
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(fy)+112))
	if cN != 0 {
		g = aw
		a9 = -1
		ax = cN
		goto ah
	}
	cO = 0
	K = aw
	U = cO
	V = c
	W = cO
	X = f
	Y = 400
	goto f
am:
	K = g
	U = j
	V = c
	W = 0
	X = f
	Y = do
	goto f
ar:
	do = 403
	goto am
k:
	cV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cV {
		goto bu
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cW
	if cW == 0 {
		dm = B
		dn = c
		goto br
	}
bu:
	s = B
	t = f
	i = c
	goto g
bj:
	cT = m.T0[ax].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if cT != 0 {
		cX = G
		j = cT
		goto bl
	}
	cU = m.Env.PyErr_Occurred(m)
	a = m.M
	if cU == 0 {
		goto k
	}
	fC = m.G15
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = Fn3563(m, cU, fD)
	a = m.M
	if fE != 0 {
		goto bv
	}
	K = g
	U = B
	V = c
	W = 0
	X = f
	Y = 400
	goto f
ai:
	*(*int32)(unsafe.Add(a, uint32(bc))) = cS + 1
	bd = bc
	goto aj
bk:
	if cP <= G {
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g+16+G<<2)))
	cR = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cR {
		bd = bb
		goto aj
	}
	bc = bb
	cS = cR
	goto ai
bv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
bm:
	c2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c2 == 0 {
		goto bw
	}
	fJ = m.G20
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_GivenExceptionMatches(m, c2, fK)
	a = m.M
	if fL == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bw:
	c3 = Fn3542(m, be)
	a = m.M
	if c3 == 0 {
		goto ar
	}
	z = c3
	goto ak
bn:
	ak = *(*int32)(unsafe.Add(a, uint32(z)+8))
	al = *(*int32)(unsafe.Add(a, uint32(z)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c4 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = c4 + 1
bx:
	c5 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c5 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = c5 + 1
by:
	bf = 2
	bg = b + 56
	c6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c6 {
		C = al
		H = ak
		ay = bf
		az = bg
		goto y
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c7
	if c7 != 0 {
		C = al
		H = ak
		ay = bf
		az = bg
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	C = al
	H = ak
	ay = bf
	az = bg
	goto y
bo:
	de = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= de {
		df = de
		goto bp
	}
	K = g
	U = j
	V = c
	W = d
	X = f
	Y = dd
	goto f
bq:
	if 1073741823 < I {
		D = d
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = I + 1
	if I == 1073741823 {
		D = d
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		D = d
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	D = d
	goto h
as:
	n = s
	o = i
	p = t
	q = dY
	goto a
Z:
	dY = 405
	goto as
Y:
	dy = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[21])))
	bi = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[27])))
	f3 = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, f2, bi, f3)
	a = m.M
	if am == 0 {
		goto bz
	}
	dz = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dz {
		A = am
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dz + 1
	A = am
at:
	f7 = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[30])))
	f8 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(f8)+72))
	if dD == 0 {
		goto bA
	}
	f9 = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, A, dC)
	a = m.M
	u = f9
bB:
	if u != 0 {
		goto bC
	}
	aA = s
	aB = i
	aC = A
	aD = t
	aE = 406
	goto W
a3:
	fZ = m.Env.PyObject_GetAttr(m, E, dq)
	a = m.M
	J = fZ
	goto a4
a5:
	ds = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ds {
		goto au
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dt
	if dt != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
au:
	du = m.Env.PyObject_IsSubclass(m, i, J)
	a = m.M
	if du == -1 {
		aF = 0
		aG = s
		ao = J
		aH = i
		aI = t
		aJ = 405
		goto q
	}
	dv = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dv {
		goto av
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dw
	if dw != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
av:
	if du != 0 {
		goto Y
	}
	f0 = m.G12
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	dx = 0
	Fn3574(m, f1, dx, dx)
	a = m.M
	goto Z
A:
	dY = 406
	goto as
bz:
	dA = m.Env.PyErr_Occurred(m)
	a = m.M
	if dA == 0 {
		goto bD
	}
	f4 = m.G20
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = m.Env.PyErr_GivenExceptionMatches(m, dA, f5)
	a = m.M
	if f6 == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bD:
	dB = Fn3542(m, bi)
	a = m.M
	if dB == 0 {
		goto A
	}
	A = dB
	goto at
bA:
	ga = m.Env.PyObject_GetAttr(m, A, dC)
	a = m.M
	u = ga
	goto bB
bC:
	dE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dE {
		goto aw
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dF
	if dF != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aw:
	dG = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+52))
	dI = *(*int32)(unsafe.Add(a, uint32(dG)+56))
	if dI == 0 {
		goto ax
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	if dJ == 0 {
		goto ax
	}
	gb = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, u, i)
	a = m.M
	v = gb
ay:
	if v != 0 {
		goto bE
	}
	aK = u
	aL = s
	aM = i
	aN = t
	aO = 406
	goto G
ax:
	if dH == 0 {
		goto bF
	}
	gc = *(*int32)(unsafe.Add(a, uint32(dH)+12))
	if gc != 0 {
		gd = Fn3547(m, u, i)
		a = m.M
		v = gd
		goto ay
	}
bF:
	ge = Fn3548(m, u, i)
	a = m.M
	v = ge
	goto ay
bE:
	dK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dK {
		goto az
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dL
	if dL != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
az:
	gf = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gg = m.G32
	if gf == gg {
		goto bG
	}
	T = 0
	dQ = b + 60
	an = v
	dR = -2147483647
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	dS = 0
	dT = Fn3535(m, an, dQ, dR, dS)
	a = m.M
	if T == dS {
		goto B
	}
	dU = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dU {
		goto B
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dV
	if dV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
B:
	dW = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dW {
		goto aA
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dX
	if dX != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aA:
	if dT == 0 {
		goto A
	}
	ap = dT
	aq = s
	ar = i
	as = t
	goto E
bG:
	bj = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dM {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dM + 1
bI:
	dN = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dN {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = dN + 1
bJ:
	dO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dO {
		goto aB
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dP
	if dP != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aB:
	T = bk
	dQ = b + 56
	an = bj
	dR = 2
	goto bH
}
func Fn5819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eB, b, bo, eC, bp, eD, eE, eF, bJ, eG, bK, eH, bL, bM, h, bN int32
	var bO, eI, eJ, eK, eL, bq, eM, eN, eO, eP, bP, aW, eQ, eR, eS, bQ int32
	var bR, bS, bT, eT, eU, eV, eW, ah, bU, ai, bV, bW, eX, eY, bX, bY int32
	var eZ, br, e0, at, bZ, b0, e1, e2, e3, b1, w, e4, e5, bs, bt, b2 int32
	var b3, b4, b5, y, b6, b7, I, e6, J, b8, i, b9, ca, cb, cc, cd int32
	var ce, cf, e7, bu, e8, au, cg, ch, e9, fa, fb, ci, r, cj, fc, bv int32
	var fd, av, ck, cl, fe, ff, fg, cm, K, fh, cn, fi, co, fj, fk, aj int32
	var ak, fl, fm, bw, bx, cp, cq, cr, cs, ct, aw, al, cu, c, cv, cw int32
	var cx, cy, cz, cA, cB, cC, aX, fn, cD, fo, cE, fp, fq, f, by, fr int32
	var cF, fs, cG, ft, fu, s, cH, ax, fv, fw, d, cI, bz, cJ, cK, cL int32
	var e, fx, fy, fz, fA, cM, cN, j, cO, fB, fC, fD, g, cP, fE, fF int32
	var fG, fH, cQ, fI, cR, fJ, fK, t, fL, fM, fN, fO, cS, cT, cU, cV int32
	var cW, fP, bA, fQ, ay, cX, cY, fR, fS, fT, cZ, u, fU, c0, fV, c1 int32
	var fW, fX, am, fY, fZ, bB, bC, c2, c3, c4, c5, az, an, c6, c7, ao int32
	var c8, c9, da, db, dc, dd, f0, f1, f2, de, df, f3, dg, f4, dh, f5 int32
	var f6, L, di, f7, bD, f8, aA, dj, dk, f9, ga, gb, dl, ap, dm, dn int32
	var do, dp, gc, gd, x, ge, dq, gf, dr, gg, gh, aq, ds, gi, gj, bE int32
	var bF, dt, du, dv, dw, aB, bG, dx, dy, ar, dz, dA, dB, dC, gk, gl int32
	var gm, dD, dE, dF, z, dG, gn, gp, gq, gr, dH, dI, dJ, aY, aC, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, dK, dL, a7, a8, a9, ba, bb, bc, bd int32
	var be, bf, dM, dN, aD, aE, aF, aG, aH, aI, aJ, aK, dO, dP, aL, A int32
	var B, C, D, E, F, G, H, dQ, dR, dS, bg, k, l, n, o, p int32
	var q, dT, aM, dU, N, O, P, Q, R, S, T, U, dV, dW, dX, dY int32
	var dZ, d0, d1, d2, d3, d4, V, W, X, as, Y, Z, aa, d5, bH, aN int32
	var aO, aP, aQ, aR, aS, aT, d6, d7, ab, ac, ad, ae, af, ag, d8, d9 int32
	var ea, eb, ec, ed, ee, ef, eg, eh, v, bh, ei, ej, bi, ek, el, bj int32
	var em, en, bk, eo, ep, bI, eq, gs, gt, gu, gv, gw, aU, er, es, bl int32
	var et, eu, bm, ev, ew, bn, ex, ey, ez, aV int32
	var eA, gx, gy int64
	_, _, _ = eP, eS, gw
	eB = m.G0
	b = eB - 112
	m.G0 = b
	eA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eA
	bo = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eC
	gx = *(*int64)(unsafe.Add(a, uint32(bo)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(bo)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gy
	if l3 == 0 {
		goto D
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bp < 0 {
		goto c
	}
	if bp == 0 {
		goto D
	}
	if l2 != 0 {
		goto E
	}
	eD = m.G1
	eE = Fn5793(m, l3, l1+l2<<2, b+80, b+64, 0, bp, eD+4062)
	a = m.M
	if -1 < eE {
		goto aw
	}
	eF = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aU = eF
ax:
	if aU == 0 {
		goto c
	}
	er = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < er {
		goto c
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = es
	if es != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
c:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bl == 0 {
		goto l
	}
	et = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < et {
		goto l
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = eu
	if eu != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
l:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bm == 0 {
		goto m
	}
	ev = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ev {
		goto m
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ew
	if ew != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
m:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bn == 0 {
		goto n
	}
	ex = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ex {
		goto n
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = ey
	if ey != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
n:
	ez = m.G1
	Fn5697(m, ez+4040, 223, ez+1906)
	a = m.M
	aV = 0
i:
	m.G0 = b + 112
	return aV
o:
	eq = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(bI)))
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eq + 4062
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gt
	gu = m.G16
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = m.Env.PyErr_Format(m, gv, eq+96123, b+48)
	a = m.M
	aU = h
	goto ax
b:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bh == 0 {
		goto p
	}
	ei = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ei {
		goto p
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = ej
	if ej != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
p:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bi == 0 {
		goto q
	}
	ek = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ek {
		goto q
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = el
	if el != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
q:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bj == 0 {
		goto r
	}
	em = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < em {
		goto r
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = en
	if en != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
r:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bk == 0 {
		aV = v
		goto i
	}
	eo = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eo {
		aV = v
		goto i
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = ep
	if ep != 0 {
		aV = v
		goto i
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	aV = v
	goto i
j:
	if ab == 0 {
		goto s
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < d8 {
		goto s
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = d9
	if d9 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
s:
	if af == 0 {
		goto t
	}
	ea = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ea {
		goto t
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eb
	if eb != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
t:
	if ad == 0 {
		goto u
	}
	ec = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ec {
		goto u
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ed
	if ed != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
u:
	if ag == 0 {
		goto v
	}
	ee = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ee {
		goto v
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ef
	if ef != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
v:
	if ae == 0 {
		v = ac
		goto b
	}
	eg = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eg {
		v = ac
		goto b
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eh
	if eh != 0 {
		v = ac
		goto b
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	v = ac
	goto b
w:
	d6 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < d6 {
		ab = aN
		ac = aO
		ad = aP
		ae = aQ
		af = aS
		ag = aT
		goto j
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = d7
	if d7 != 0 {
		ab = aN
		ac = aO
		ad = aP
		ae = aQ
		af = aS
		ag = aT
		goto j
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	ab = aN
	ac = aO
	ad = aP
	ae = aQ
	af = aS
	ag = aT
	goto j
d:
	d5 = m.G1
	Fn5697(m, d5+4040, as, d5+1906)
	a = m.M
	bH = 0
	if Y == bH {
		ab = V
		ac = bH
		ad = W
		ae = X
		af = Z
		ag = aa
		goto j
	}
	aN = V
	aO = bH
	aP = W
	aQ = X
	aR = Y
	aS = Z
	aT = aa
	goto w
F:
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
	V = dX
	W = dZ
	X = d0
	as = d1
	Y = d2
	Z = d3
	aa = d4
	goto d
g:
	dV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dV {
		V = N
		W = P
		X = Q
		as = R
		Y = S
		Z = T
		aa = U
		goto d
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dW
	if dW != 0 {
		V = N
		W = P
		X = Q
		as = R
		Y = S
		Z = T
		aa = U
		goto d
	}
	dX = N
	dY = O
	dZ = P
	d0 = Q
	d1 = R
	d2 = S
	d3 = T
	d4 = U
	goto F
h:
	dU = m.G1
	Fn5697(m, dU+4040, aM, dU+1906)
	a = m.M
	v = 0
	goto b
G:
	if bQ != 0 {
		goto ay
	}
	bR = m.G5
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < bS {
		v = bR
		goto b
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = bS + 1
	v = bT
	goto b
E:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	aW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aW + 4062
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aW + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aW + 29034
	eQ = m.G16
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = m.Env.PyErr_Format(m, eR, aW+105968, b+16)
	a = m.M
	goto c
az:
	bP = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= bP {
		bQ = bP
		goto G
	}
	aM = 232
	goto h
D:
	if l2 != 0 {
		goto E
	}
	bq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bq + 4062
	eM = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eM
	eN = m.G16
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = m.Env.PyErr_Format(m, eO, bq+96123, b)
	a = m.M
	goto c
aw:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bJ != 0 {
		bM = bJ
		goto aA
	}
	eG = m.G26
	bK = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < bK {
		goto aB
	}
	eH = m.G26
	*(*int32)(unsafe.Add(a, uint32(eH))) = bK + 1
aB:
	bL = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bL
	bM = bL
aA:
	h = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if h == 0 {
		bI = b + 80
		goto o
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bN == 0 {
		bI = b + 80 | 4
		goto o
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bO == 0 {
		bI = b + 80 | 8
		goto o
	}
	eI = m.G26
	if h == eI {
		goto H
	}
	eJ = m.G14
	if h == eJ {
		goto H
	}
	eK = m.G5
	if h != eK {
		goto az
	}
H:
	eL = m.G26
	bQ = base.B2i32(h == eL)
	goto G
ay:
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[35])))
	if eU == 0 {
		goto I
	}
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[36])))
	ah = Fn5692(m, eW)
	a = m.M
	if ah == 0 {
		goto J
	}
	bU = m.Env.PyObject_IsInstance(m, h, ah)
	a = m.M
	if bU != -1 {
		goto aC
	}
	ai = 0
	N = ai
	O = ah
	P = ai
	Q = ai
	R = 234
	S = ai
	T = ai
	U = ai
	goto g
I:
	bY = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[37])))
	br = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[38])))
	e0 = *(*int32)(unsafe.Add(a, uint32(br)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, eZ, br, e0)
	a = m.M
	if at == 0 {
		goto aD
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bZ {
		w = at
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bZ + 1
	w = at
K:
	e4 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	e5 = m.G32
	if e4 == e5 {
		goto aE
	}
	y = 0
	b6 = b + 80 | 4
	b7 = -2147483648
	I = w
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	e6 = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[39])))
	if J == 0 {
		goto aG
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b8 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = b8 + 1
aH:
	i = m.Env.PyObject_Vectorcall(m, I, b6, b7, J)
	a = m.M
	if y == 0 {
		goto x
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b9 {
		goto x
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ca
	if ca != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	cb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cb {
		goto L
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cc
	if cc != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
L:
	cd = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cd {
		goto M
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ce
	if ce != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
M:
	if i != 0 {
		goto aI
	}
	aM = 235
	goto h
J:
	aM = 234
	goto h
aC:
	bV = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bV {
		goto N
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bW
	if bW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
N:
	if bU != 0 {
		goto I
	}
	eX = m.G12
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	bX = 0
	Fn5730(m, eY, bX, bX)
	a = m.M
	goto J
aD:
	b0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b0 == 0 {
		goto O
	}
	e1 = m.G20
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = m.Env.PyErr_GivenExceptionMatches(m, b0, e2)
	a = m.M
	if e3 != 0 {
		goto aJ
	}
	aM = 235
	goto h
O:
	b1 = Fn5700(m, br)
	a = m.M
	if b1 != 0 {
		w = b1
		goto K
	}
	aM = 235
	goto h
aJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
aE:
	bs = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(w)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < b2 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = b2 + 1
aK:
	b3 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < b3 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = b3 + 1
aL:
	b4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b4 {
		goto P
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b5
	if b5 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
P:
	y = bt
	b6 = b + 80
	b7 = 1
	I = bs
	goto aF
a:
	dT = m.G1
	Fn5697(m, dT+4040, l, dT+1906)
	a = m.M
	aN = k
	aO = 0
	aP = n
	aQ = o
	aR = i
	aS = p
	aT = q
	goto w
Q:
	bg = 0
	k = bg
	l = 241
	n = bg
	o = dS
	p = bg
	q = bg
	goto a
R:
	dS = 0
	goto Q
e:
	dQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dQ {
		V = A
		W = C
		X = D
		as = E
		Y = F
		Z = G
		aa = H
		goto d
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dR
	if dR != 0 {
		V = A
		W = C
		X = D
		as = E
		Y = F
		Z = G
		aa = H
		goto d
	}
	dX = A
	dY = B
	dZ = C
	d0 = D
	d1 = E
	d2 = F
	d3 = G
	d4 = H
	goto F
S:
	aL = 0
	A = aL
	B = r
	C = aL
	D = aL
	E = 241
	F = i
	G = aL
	H = aL
	goto e
T:
	dP = 0
	k = c
	l = 243
	n = dP
	o = dO
	p = f
	q = dP
	goto a
y:
	k = c
	l = 249
	n = d
	o = g
	p = f
	q = e
	goto a
U:
	N = c
	O = L
	P = d
	Q = g
	R = 252
	S = i
	T = f
	U = e
	goto g
V:
	k = c
	l = 253
	n = d
	o = g
	p = f
	q = e
	goto a
W:
	aN = c
	aO = e
	aP = d
	aQ = g
	aR = i
	aS = f
	aT = e
	goto w
k:
	if aE == 0 {
		V = aD
		W = aF
		X = aG
		as = aH
		Y = aI
		Z = aJ
		aa = aK
		goto d
	}
	A = aD
	B = aE
	C = aF
	D = aG
	E = aH
	F = aI
	G = aJ
	H = aK
	goto e
X:
	dM = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < dM {
		aD = a7
		aE = a8
		aF = a9
		aG = ba
		aH = bb
		aI = bc
		aJ = bd
		aK = be
		goto k
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = dN
	if dN != 0 {
		aD = a7
		aE = a8
		aF = a9
		aG = ba
		aH = bb
		aI = bc
		aJ = bd
		aK = be
		goto k
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	aD = a7
	aE = a8
	aF = a9
	aG = ba
	aH = bb
	aI = bc
	aJ = bd
	aK = be
	goto k
z:
	dK = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dK {
		goto Y
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dL
	if dL != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
Y:
	if a6 == 0 {
		aD = aY
		aE = aZ
		aF = a0
		aG = a1
		aH = a2
		aI = a3
		aJ = a4
		aK = a5
		goto k
	}
	a7 = aY
	a8 = aZ
	a9 = a0
	ba = a1
	bb = a2
	bc = a3
	bd = a4
	be = a5
	bf = a6
	goto X
Z:
	if cO == 0 {
		goto aa
	}
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[40])))
	fD = m.Env.PyDict_SetItem(m, e, fC, d)
	a = m.M
	if 0 <= fD {
		goto aa
	}
	k = c
	l = 246
	n = d
	o = 0
	p = f
	q = e
	goto a
aG:
	cN = 235
	j = 0
	if y == j {
		a7 = j
		a8 = j
		a9 = j
		ba = j
		bb = cN
		bc = j
		bd = j
		be = j
		bf = I
		goto X
	}
	aY = j
	aC = y
	aZ = j
	a0 = j
	a1 = j
	a2 = cN
	a3 = j
	a4 = j
	a5 = j
	a6 = I
	goto z
aI:
	cf = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[37])))
	bu = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[41])))
	e8 = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, e7, bu, e8)
	a = m.M
	if au == 0 {
		goto aM
	}
	cg = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cg {
		r = au
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = cg + 1
	r = au
ab:
	cj = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[37])))
	bv = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[42])))
	fd = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, fc, bv, fd)
	a = m.M
	if av == 0 {
		goto aN
	}
	ck = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ck {
		K = av
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = ck + 1
	K = av
ac:
	fh = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[43])))
	fi = *(*int32)(unsafe.Add(a, uint32(h)+4))
	co = *(*int32)(unsafe.Add(a, uint32(fi)+72))
	if co == 0 {
		goto aO
	}
	fj = m.T0[co].(func(*base.Module, int32, int32) int32)(m, h, cn)
	a = m.M
	aj = fj
aP:
	if aj != 0 {
		goto aQ
	}
	ak = 0
	aY = ak
	aC = K
	aZ = r
	a0 = ak
	a1 = ak
	a2 = 241
	a3 = i
	a4 = ak
	a5 = ak
	a6 = ak
	goto z
aM:
	ch = m.Env.PyErr_Occurred(m)
	a = m.M
	if ch == 0 {
		goto aR
	}
	e9 = m.G20
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = m.Env.PyErr_GivenExceptionMatches(m, ch, fa)
	a = m.M
	if fb == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aR:
	ci = Fn5700(m, bu)
	a = m.M
	if ci == 0 {
		goto R
	}
	r = ci
	goto ab
aN:
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto aS
	}
	fe = m.G20
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.Env.PyErr_GivenExceptionMatches(m, cl, ff)
	a = m.M
	if fg == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	cm = Fn5700(m, bv)
	a = m.M
	if cm == 0 {
		goto S
	}
	K = cm
	goto ac
aO:
	fk = m.Env.PyObject_GetAttr(m, h, cn)
	a = m.M
	aj = fk
	goto aP
aQ:
	fl = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fm = m.G32
	if fl == fm {
		goto aT
	}
	ct = b + 84
	aw = r
	al = 0
	cu = -2147483646
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = al
	c = Fn5695(m, aw, ct, cu)
	a = m.M
	if al == 0 {
		goto A
	}
	cv = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cv {
		goto A
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cw
	if cw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
A:
	cx = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cx {
		goto ad
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cy
	if cy != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ad:
	cz = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cz {
		goto ae
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cA
	if cA != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ae:
	cB = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cB {
		goto af
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cC
	if cC != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
af:
	aX = 0
	if c == aX {
		dS = aX
		goto Q
	}
	fn = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[44])))
	fo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(fo)+72))
	if cE == 0 {
		goto aV
	}
	fp = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, c, cD)
	a = m.M
	f = fp
aW:
	if f != 0 {
		goto aX
	}
	by = 0
	k = c
	l = 242
	n = by
	o = aX
	p = by
	q = by
	goto a
aT:
	bw = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cp {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cp + 1
aY:
	cq = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cq {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cq + 1
aZ:
	cr = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cr {
		goto ag
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cs
	if cs != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ag:
	ct = b + 80
	aw = bw
	al = bx
	cu = 3
	goto aU
aV:
	fq = m.Env.PyObject_GetAttr(m, c, cD)
	a = m.M
	f = fq
	goto aW
aX:
	fr = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[43])))
	fs = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(fs)+72))
	if cG == 0 {
		goto a0
	}
	ft = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, h, cF)
	a = m.M
	s = ft
a1:
	if s == 0 {
		dO = aX
		goto T
	}
	cH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cH {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cH + 1
a2:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ax
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	d = m.Env.PyObject_VectorcallMethod(m, fw, b+80, int32(-2147483647), ax)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cI {
		goto B
	}
	bz = cI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bz
	if bz != 0 {
		cK = bz
		goto a3
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cJ {
		goto B
	}
	cK = cJ
a3:
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cL
	if cL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	if d == 0 {
		dO = ax
		goto T
	}
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto a4
	}
	k = c
	l = 244
	n = d
	o = ax
	p = f
	q = 0
	goto a
a0:
	fu = m.Env.PyObject_GetAttr(m, h, cF)
	a = m.M
	s = fu
	goto a1
a4:
	fx = m.G26
	if d == fx {
		goto ah
	}
	fy = m.G14
	if d == fy {
		goto ah
	}
	fz = m.G5
	if d != fz {
		goto a5
	}
ah:
	fA = m.G26
	cO = base.B2i32(d == fA)
	goto Z
a5:
	cM = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= cM {
		cO = cM
		goto Z
	}
	k = c
	l = 245
	n = d
	o = 0
	p = f
	q = e
	goto a
aa:
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == 0 {
		k = c
		l = 247
		n = d
		o = ax
		p = f
		q = e
		goto a
	}
	cP = 0
	fE = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[46])))
	fG = m.Env.PyDict_SetItem(m, g, fF, i)
	a = m.M
	if !(cP <= fG) {
		N = c
		O = g
		P = d
		Q = cP
		R = 247
		S = i
		T = f
		U = e
		goto g
	}
	fH = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[47])))
	fI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(fI)+72))
	if cR == 0 {
		goto a6
	}
	fJ = m.T0[cR].(func(*base.Module, int32, int32) int32)(m, c, cQ)
	a = m.M
	t = fJ
a7:
	if t != 0 {
		goto a8
	}
	k = c
	l = 248
	n = d
	o = g
	p = f
	q = e
	goto a
a6:
	fK = m.Env.PyObject_GetAttr(m, c, cQ)
	a = m.M
	t = fK
	goto a7
a8:
	fL = m.G26
	if t == fL {
		goto ai
	}
	fM = m.G14
	if t == fM {
		goto ai
	}
	fN = m.G5
	if t != fN {
		goto a9
	}
ai:
	fO = m.G26
	cT = base.B2i32(t == fO)
ba:
	cU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cU {
		goto aj
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cV
	if cV != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aj:
	if cT == 0 {
		goto bb
	}
	cW = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[37])))
	bA = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[48])))
	fQ = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, fP, bA, fQ)
	a = m.M
	if ay == 0 {
		goto bc
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cX {
		u = ay
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cX + 1
	u = ay
ak:
	fU = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[47])))
	fV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(fV)+72))
	if c1 == 0 {
		goto bd
	}
	fW = m.T0[c1].(func(*base.Module, int32, int32) int32)(m, c, c0)
	a = m.M
	am = fW
be:
	if am != 0 {
		goto bf
	}
	A = c
	B = u
	C = d
	D = g
	E = 250
	F = i
	G = f
	H = e
	goto e
a9:
	cS = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if 0 <= cS {
		cT = cS
		goto ba
	}
	N = c
	O = t
	P = d
	Q = g
	R = 248
	S = i
	T = f
	U = e
	goto g
f:
	z = m.Env.PyDict_New(m)
	a = m.M
	if z != 0 {
		goto bg
	}
	k = c
	l = 254
	n = d
	o = g
	p = f
	q = e
	goto a
al:
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
	goto f
bb:
	f3 = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[49])))
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(f4)+72))
	if dh == 0 {
		goto bh
	}
	f5 = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, c, dg)
	a = m.M
	L = f5
bi:
	if L != 0 {
		goto bj
	}
	k = c
	l = 252
	n = d
	o = g
	p = f
	q = e
	goto a
bc:
	cY = m.Env.PyErr_Occurred(m)
	a = m.M
	if cY == 0 {
		goto bk
	}
	fR = m.G20
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_GivenExceptionMatches(m, cY, fS)
	a = m.M
	if fT == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bk:
	cZ = Fn5700(m, bA)
	a = m.M
	if cZ == 0 {
		goto y
	}
	u = cZ
	goto ak
bd:
	fX = m.Env.PyObject_GetAttr(m, c, c0)
	a = m.M
	am = fX
	goto be
bf:
	fY = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fZ = m.G32
	if fY == fZ {
		goto bl
	}
	az = u
	an = 0
	c6 = -2147483647
	c7 = b + 84
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an
	ao = Fn5695(m, az, c7, c6)
	a = m.M
	if an == 0 {
		goto C
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c8 {
		goto C
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c9
	if c9 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
C:
	da = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < da {
		goto am
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = db
	if db != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
am:
	dc = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dc {
		goto an
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dd
	if dd != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
an:
	if ao == 0 {
		goto y
	}
	f0 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[50])))
	f2 = m.Env.PyDict_SetItem(m, g, f1, ao)
	a = m.M
	if 0 <= f2 {
		goto bn
	}
	N = c
	O = ao
	P = d
	Q = g
	R = 249
	S = i
	T = f
	U = e
	goto g
bl:
	bB = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(u)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < c2 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = c2 + 1
bo:
	c3 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < c3 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = c3 + 1
bp:
	c4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c4 {
		goto ao
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c5
	if c5 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ao:
	az = bB
	an = bC
	c6 = 2
	c7 = b + 80
	goto bm
bn:
	de = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < de {
		goto f
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = df
	if df == 0 {
		dF = ao
		goto al
	}
	goto f
bh:
	f6 = m.Env.PyObject_GetAttr(m, c, dg)
	a = m.M
	L = f6
	goto bi
bj:
	di = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[37])))
	bD = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[51])))
	f8 = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, f7, bD, f8)
	a = m.M
	if aA == 0 {
		goto bq
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dj {
		ap = aA
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = dj + 1
	ap = aA
ap:
	dm = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dm {
		goto aq
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dn
	if dn != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aq:
	do = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < do {
		goto ar
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dp
	if dp != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ar:
	if L == ap {
		goto f
	}
	gc = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[48])))
	x = Fn5692(m, gd)
	a = m.M
	if x == 0 {
		goto V
	}
	ge = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[49])))
	gf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(gf)+72))
	if dr == 0 {
		goto br
	}
	gg = m.T0[dr].(func(*base.Module, int32, int32) int32)(m, c, dq)
	a = m.M
	aq = gg
bs:
	if aq != 0 {
		goto bt
	}
	ds = 0
	aY = c
	aC = x
	aZ = ds
	a0 = d
	a1 = g
	a2 = 253
	a3 = i
	a4 = f
	a5 = e
	a6 = ds
	goto z
bq:
	dk = m.Env.PyErr_Occurred(m)
	a = m.M
	if dk == 0 {
		goto bu
	}
	f9 = m.G20
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = m.Env.PyErr_GivenExceptionMatches(m, dk, ga)
	a = m.M
	if gb == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bu:
	dl = Fn5700(m, bD)
	a = m.M
	if dl == 0 {
		goto U
	}
	ap = dl
	goto ap
br:
	gh = m.Env.PyObject_GetAttr(m, c, dq)
	a = m.M
	aq = gh
	goto bs
bt:
	gi = *(*int32)(unsafe.Add(a, uint32(x)+4))
	gj = m.G32
	if gi == gj {
		goto bv
	}
	aB = x
	bG = 0
	dx = -2147483647
	dy = b + 84
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	ar = Fn5695(m, aB, dy, dx)
	a = m.M
	Fn5678(m, bG)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dz {
		goto as
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dA
	if dA != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
as:
	dB = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dB {
		goto at
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dC
	if dC != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
at:
	if ar == 0 {
		goto V
	}
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[49])))
	gm = m.Env.PyDict_SetItem(m, g, gl, ar)
	a = m.M
	if 0 <= gm {
		goto bx
	}
	A = c
	B = ar
	C = d
	D = g
	E = 253
	F = i
	G = f
	H = e
	goto e
bv:
	bE = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dt {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = dt + 1
by:
	du = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < du {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = du + 1
bz:
	dv = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dv {
		goto au
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dw
	if dw != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
au:
	aB = bE
	bG = bF
	dx = 2
	dy = b + 80
	goto bw
bx:
	dD = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dD {
		goto f
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dE
	if dE != 0 {
		goto f
	}
	dF = ar
	goto al
bg:
	dG = 254
	gn = m.Env.PyDict_SetItem(m, z, f, g)
	a = m.M
	if !(0 <= gn) {
		A = c
		B = z
		C = d
		D = g
		E = dG
		F = i
		G = f
		H = e
		goto e
	}
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[52])))
	gr = m.Env.PyDict_SetItem(m, e, gq, z)
	a = m.M
	if !(0 <= gr) {
		A = c
		B = z
		C = d
		D = g
		E = dG
		F = i
		G = f
		H = e
		goto e
	}
	dH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dH {
		goto av
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dI
	if dI != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
av:
	dJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dJ {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dJ + 1
	goto W
}
func Fn6706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bT, ez, b, eA, bj, bk, bU, bl, eB, eC, I, aS, eD, eE, eF, aT int32
	var bV, Y, Z, eG, eH, aU, i, bm, aV, eI, eJ, eK, bW, bX, bY, eL int32
	var bn, eM, an, bZ, b0, eN, eO, eP, b1, J, aW, b2, b3, b4, b5, eQ int32
	var bo, eR, ao, b6, b7, eS, eT, eU, b8, j, b9, ca, cb, cc, eV, eW int32
	var eX, eY, ap, cd, ce, aq, ar, eZ, bp, K, e0, cf, bq, cg, br, ch int32
	var e1, L, f, g, e, bs, ci, cj, e2, bt, e3, as, ck, cl, e4, e5 int32
	var e6, bu, bv, N, e7, cm, e8, cn, e9, fa, k, co, cp, cq, cr, cs int32
	var fb, fc, aa, at, ct, cu, bw, bx, cv, cw, aX, x, aY, O, cx, c int32
	var cy, cz, cA, cB, au, av, fd, fe, ff, cC, fg, fh, fi, cD, cE, fj int32
	var by, fk, aw, cF, cG, fl, fm, fn, cH, l, fo, cI, fp, cJ, fq, fr int32
	var n, aZ, cK, fs, ft, ab, ac, cL, cM, bz, bA, cN, cO, y, a0, a1 int32
	var P, cP, ad, cQ, cR, cS, cT, cU, cV, cW, cX, d, cY, cZ, ax, fu int32
	var fv, fw, c0, fx, fy, fz, bB, bC, c1, fA, fB, fC, fD, bD, c2, c3 int32
	var fE, ae, c4, c5, ay, z, c6, c7, az, fF, fG, fH, A, c8, c9, da int32
	var db, dc, dd, aA, aB, bE, bF, bG, af, ag, ah, ai, a2, de, df, o int32
	var p, q, Q, dg, a3, dh, di, dj, a4, dk, dl, dm, dn, fI, R, B int32
	var fJ, do, fK, fL, fM, fN, fO, bH, dp, bI, dq, fP, dr, bJ, ds, fQ int32
	var fR, bK, a5, fS, bL, fT, aC, dt, du, fU, fV, fW, dv, r, fX, fY int32
	var aD, aE, dw, dx, bM, bN, dy, dz, a6, a7, S, C, bO, aF, dA, dB int32
	var dC, dD, dE, dF, a8, dG, dH, dI, a9, dJ, dK, dL, ba, dM, dN, dO int32
	var bb, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, D, h, E, F int32
	var d0, fZ, bP, f0, aG, d1, d2, f1, f2, f3, bQ, aH, f4, d3, d4, d5 int32
	var G, d6, bc, d7, d8, d9, ea, eb, ec, bd, be, ed, ee, aI, aJ, bR int32
	var s, t, u, v, w, bf, ef, eg, aj, ak, al, am, aK, bg, eh, ei int32
	var bh, ej, ek, el, bS, aL, aM, aN, aO, aP, em, en, T, U, H, V int32
	var W, X, eo, ep, eq, er, es, et, eu, ev, bi, ew, ex, ey, aQ, aR int32
	var f5 int64
	_, _ = eF, eK
	bT = 0
	ez = m.G0
	b = ez - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bT
	eA = m.G1
	f5 = *(*int64)(unsafe.Add(a, uint32(eA)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f5
	if l3 == bT {
		goto U
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bj < 0 {
		goto a
	}
	if bj == 0 {
		goto U
	}
	switch l2 {
	case 0:
		goto V
	case 1:
		goto az
	default:
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aV = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aV + 5958
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aV + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aV + 106588
	eI = m.G16
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_Format(m, eJ, aV+105968, b)
	a = m.M
a:
	ey = m.G1
	Fn6231(m, ey+5942, 324, ey+2714)
	a = m.M
	aQ = 0
	aR = b
h:
	m.G0 = aR + 80
	return aQ
i:
	if V == 0 {
		goto n
	}
	eo = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eo {
		goto n
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ep
	if ep != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
n:
	if U == 0 {
		goto o
	}
	eq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eq {
		goto o
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = er
	if er != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
o:
	if W == 0 {
		goto p
	}
	es = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < es {
		goto p
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = et
	if et != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
p:
	if X == 0 {
		goto q
	}
	eu = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eu {
		goto q
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ev
	if ev != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
q:
	bi = *(*int32)(unsafe.Add(a, uint32(H)+52))
	if bi == 0 {
		aQ = T
		aR = H
		goto h
	}
	ew = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ew {
		aQ = T
		aR = H
		goto h
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = ex
	if ex != 0 {
		aQ = T
		aR = H
		goto h
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	aQ = T
	aR = H
	goto h
r:
	em = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < em {
		T = aL
		U = aM
		H = b
		V = aN
		W = aO
		X = aP
		goto i
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = en
	if en != 0 {
		T = aL
		U = aM
		H = b
		V = aN
		W = aO
		X = aP
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	T = aL
	U = aM
	H = b
	V = aN
	W = aO
	X = aP
	goto i
c:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bg == 0 {
		goto s
	}
	eh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eh {
		goto s
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = ei
	if ei != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
s:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bh == 0 {
		goto t
	}
	ej = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ej {
		goto t
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = ek
	if ek != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
t:
	el = m.G1
	Fn6231(m, el+5942, aK, el+2714)
	a = m.M
	bS = 0
	if i == bS {
		T = bS
		U = aj
		H = b
		V = ak
		W = al
		X = am
		goto i
	}
	aL = bS
	aM = aj
	aN = ak
	aO = al
	aP = am
	goto r
aB:
	bY = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[54])))
	bn = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[55])))
	eM = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, eL, bn, eM)
	a = m.M
	if an == 0 {
		goto aC
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bZ {
		J = an
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bZ + 1
	J = an
W:
	aW = 0
	b2 = m.Env.PySequence_Contains(m, J, i)
	a = m.M
	if aW <= b2 {
		goto aD
	}
	bd = J
	be = 328
aE:
	ed = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ed {
		aI = aW
		aJ = be
		goto j
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ee
	if ee != 0 {
		aI = aW
		aJ = be
		goto j
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	aI = aW
	aJ = be
j:
	bR = 0
	s = bR
	t = aI
	u = bR
	v = bR
	w = aJ
d:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bf == 0 {
		aj = s
		ak = t
		al = u
		am = v
		aK = w
		goto c
	}
	ef = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ef {
		aj = s
		ak = t
		al = u
		am = v
		aK = w
		goto c
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = eg
	if eg != 0 {
		aj = s
		ak = t
		al = u
		am = v
		aK = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	aj = s
	ak = t
	al = u
	am = v
	aK = w
	goto c
aF:
	if I == 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bW {
		goto a
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bX
	if bX != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto a
u:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[56])))
	aU = b + 60
	i = Fn6211(m, eH, aU, -2147483647, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Z
	if i != 0 {
		goto aB
	}
	bm = 0
	aj = bm
	ak = bm
	al = bm
	am = Z
	aK = 326
	goto c
U:
	if l2 != 1 {
		goto aA
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	bV = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bV {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bV + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aT
	Y = aT
	goto u
V:
	bl = 0
	eB = m.G1
	eC = Fn6662(m, l3, l1+l2<<2, b+56, bl, b+52, l2, bj, eB+5958, bl)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if eC < bl {
		goto aF
	}
	if l2 != 0 {
		Y = I
		goto u
	}
	if I != 0 {
		Y = I
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aS + 5958
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aS + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aS + 106588
	eD = m.G16
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_Format(m, eE, aS+105968, b+32)
	a = m.M
	goto a
az:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < bU {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = bU + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bk
	goto V
X:
	aI = 0
	aJ = 328
	goto j
aC:
	b0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b0 == 0 {
		goto aI
	}
	eN = m.G20
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = m.Env.PyErr_GivenExceptionMatches(m, b0, eO)
	a = m.M
	if eP == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	b1 = Fn6234(m, bn)
	a = m.M
	if b1 == 0 {
		goto X
	}
	J = b1
	goto W
aD:
	b3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b3 {
		goto Y
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b4
	if b4 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Y:
	if b2 != 1 {
		goto aJ
	}
	b5 = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[54])))
	bo = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[55])))
	eR = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, eQ, bo, eR)
	a = m.M
	if ao == 0 {
		goto aK
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < b6 {
		j = ao
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = b6 + 1
	j = ao
Z:
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+52))
	cb = *(*int32)(unsafe.Add(a, uint32(b9)+56))
	if cb == 0 {
		goto aa
	}
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	if cc == 0 {
		goto aa
	}
	eV = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, j, i)
	a = m.M
	ap = eV
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ap
	if ap != 0 {
		goto aL
	}
	bd = j
	be = 329
	goto aE
ac:
	aI = 0
	aJ = 329
	goto j
aJ:
	ar = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, uint32(ar)+92))
	bp = eZ
aM:
	K = *(*int32)(unsafe.Add(a, uint32(bp)))
	if K == 0 {
		goto aN
	}
	e0 = m.G5
	if K != e0 {
		goto aO
	}
aN:
	cf = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if cf != 0 {
		bp = cf
		goto aM
	}
	bq = 0
	L = bq
	f = bq
	g = bq
aP:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto aQ
	}
	bs = 0
	o = bs
	p = bs
	q = bs
	Q = 332
ad:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dg
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a3 == dg {
		goto v
	}
	dh = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dh {
		goto v
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = di
	if di != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
v:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dj
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if a4 == dj {
		goto w
	}
	dk = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dk {
		goto w
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = dl
	if dl != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
w:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(ar)+88))
	fI = m.G20
	if dn == dm {
		G = Q
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	B = *(*int32)(unsafe.Add(a, uint32(fI)))
	if R == B {
		goto x
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	do = *(*int32)(unsafe.Add(a, uint32(fJ)+84))
	if do&67108864 == 0 {
		goto aR
	}
	fK = Fn6707(m, R, B)
	a = m.M
	bK = fK
ae:
	if bK == 0 {
		G = Q
		goto e
	}
x:
	a5 = m.G1
	Fn6231(m, a5+5942, Q, a5+2714)
	a = m.M
	Fn6672(m, ar, b+72, b+76, b+68)
	a = m.M
	fS = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[54])))
	bL = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[57])))
	fT = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, fS, bL, fT)
	a = m.M
	if aC == 0 {
		goto aS
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dt {
		r = aC
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = dt + 1
	r = aC
af:
	fX = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fY = m.G32
	if fX == fY {
		goto aT
	}
	a6 = aU
	a7 = -2147483648
	S = r
	C = 0
y:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	aF = Fn6211(m, S, a6, a7, bO)
	a = m.M
	if C == bO {
		goto z
	}
	dA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dA {
		goto z
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dB
	if dB != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
z:
	dC = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dC {
		goto ag
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dD
	if dD != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ag:
	if aF == 0 {
		goto A
	}
	if e == 0 {
		goto B
	}
	dE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dE {
		goto B
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dF
	if dF != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a8 == 0 {
		goto C
	}
	dG = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < dG {
		goto C
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = dH
	if dH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
C:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dI
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a9 == dI {
		goto D
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dJ {
		goto D
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = dK
	if dK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
D:
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dL
	ba = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ba == dL {
		goto E
	}
	dM = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dM {
		goto E
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = dN
	if dN != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
E:
	dO = *(*int32)(unsafe.Add(a, uint32(ar)+92))
	bb = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = L
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dP
	if bb == dP {
		goto F
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dQ {
		goto F
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = dR
	if dR != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
F:
	if f == 0 {
		goto G
	}
	dS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dS {
		goto G
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dT
	if dT != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	if g != 0 {
		goto aU
	}
	D = o
	h = aF
	E = p
	F = q
b:
	d0 = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[54])))
	bP = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[55])))
	f0 = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, fZ, bP, f0)
	a = m.M
	if aG == 0 {
		goto aV
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d1 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = d1 + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aG
	aH = aG
aX:
	f4 = m.Env.PyObject_SetItem(m, aH, i, h)
	a = m.M
	if f4 < 0 {
		goto H
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < d3 {
		goto ah
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = d4
	if d4 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	d5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d5 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = d5 + 1
aY:
	aL = h
	aM = D
	aN = h
	aO = E
	aP = F
	goto r
aK:
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 == 0 {
		goto aZ
	}
	eS = m.G20
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = m.Env.PyErr_GivenExceptionMatches(m, b7, eT)
	a = m.M
	if eU == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	b8 = Fn6234(m, bo)
	a = m.M
	if b8 == 0 {
		goto ac
	}
	j = b8
	goto Z
aa:
	if ca == 0 {
		goto a0
	}
	eW = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	if eW != 0 {
		eX = Fn6235(m, j, i)
		a = m.M
		ap = eX
		goto ab
	}
a0:
	eY = Fn6236(m, j, i)
	a = m.M
	ap = eY
	goto ab
aL:
	cd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cd {
		goto ai
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ce
	if ce != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ai:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq
	aL = ap
	aM = aq
	aN = aq
	aO = aq
	aP = aq
	goto r
aO:
	cg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cg {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cg + 1
a1:
	br = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ch {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ch + 1
a2:
	e1 = m.Env.PyException_GetTraceback(m, K)
	a = m.M
	L = K
	f = br
	g = e1
	goto aP
e:
	d6 = *(*int32)(unsafe.Add(a, uint32(ar)+92))
	bc = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = L
	if bc == 0 {
		goto I
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < d7 {
		goto I
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = d8
	if d8 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
I:
	if f == 0 {
		goto J
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d9 {
		goto J
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ea
	if ea != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	if g == 0 {
		s = o
		t = e
		u = p
		v = q
		w = G
		goto d
	}
	eb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eb {
		s = o
		t = e
		u = p
		v = q
		w = G
		goto d
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ec
	if ec != 0 {
		s = o
		t = e
		u = p
		v = q
		w = G
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	s = o
	t = e
	u = p
	v = q
	w = G
	goto d
A:
	G = 341
	goto e
aj:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	D = dW
	h = dX
	E = dY
	F = dZ
	goto b
aQ:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ci
	cj = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[54])))
	bt = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[58])))
	e3 = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, e2, bt, e3)
	a = m.M
	if as == ci {
		goto a3
	}
	ck = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ck {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = ck + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	N = as
a5:
	e7 = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[59])))
	e8 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(e8)+72))
	if cn == 0 {
		goto a6
	}
	e9 = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, N, cm)
	a = m.M
	k = e9
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	co = 334
	if k != 0 {
		goto a8
	}
	cp = co
a9:
	cq = 0
	bE = cq
	bF = cp
	bG = cq
ak:
	af = bE
	ag = bF
	ah = bG
	ai = 0
f:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a2 == 0 {
		goto K
	}
	de = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < de {
		goto K
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = df
	if df != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
K:
	o = ah
	p = af
	q = ai
	Q = ag
	goto ad
a8:
	cr = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cr {
		goto al
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cs
	if cs != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	fb = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fc = m.G32
	if fb == fc {
		goto ba
	}
	aX = -2147483647
	x = 0
	aY = aU
	O = k
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	cx = 0
	c = Fn6211(m, O, aY, aX, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	if x == cx {
		goto M
	}
	cy = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cy {
		goto M
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cz
	if cz != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
M:
	cA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cA {
		goto am
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cB
	if cB != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
am:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = au
	if c == au {
		af = au
		ag = co
		ah = au
		ai = au
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if av < 1073741824 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	fd = m.G5
	if c != fd {
		goto N
	}
O:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cD
	cE = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[54])))
	by = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[58])))
	fk = *(*int32)(unsafe.Add(a, uint32(by)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, fj, by, fk)
	a = m.M
	if aw == cD {
		goto bc
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cF {
		l = aw
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = cF + 1
	l = aw
an:
	fo = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[60])))
	fp = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(fp)+72))
	if cJ == 0 {
		goto bd
	}
	fq = m.T0[cJ].(func(*base.Module, int32, int32) int32)(m, l, cI)
	a = m.M
	n = fq
be:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto bf
	}
	if 1073741823 < aZ {
		goto ao
	}
	cK = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cK
	if cK != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ao:
	fs = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ft = m.G32
	if fs == ft {
		goto bg
	}
	y = 0
	a0 = aU
	a1 = -2147483647
	P = n
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	cP = 0
	ad = Fn6211(m, P, a0, a1, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	if y == cP {
		goto Q
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cQ {
		goto Q
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cR
	if cR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Q:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cT {
		goto ap
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cU
	if cU != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ap:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cV
	cW = 336
	if ad == cV {
		aA = cS
		aB = cW
		goto g
	}
	cX = 0
	d = Fn6657(m, ad, 1, cX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	if d != 0 {
		goto bh
	}
	af = 0
	ag = cW
	ah = c
	ai = cX
	goto f
a3:
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto aq
	}
	e4 = m.G20
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = m.Env.PyErr_GivenExceptionMatches(m, cl, e5)
	a = m.M
	if e6 != 0 {
		goto bi
	}
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bu
	bE = bu
	bF = 334
	bG = bu
	goto ak
aq:
	bv = Fn6234(m, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bv
	if bv != 0 {
		N = bv
		goto a5
	}
	cp = 334
	goto a9
bi:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aq
a6:
	fa = m.Env.PyObject_GetAttr(m, N, cm)
	a = m.M
	k = fa
	goto a7
ba:
	aa = *(*int32)(unsafe.Add(a, uint32(k)+8))
	at = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ct {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = ct + 1
bj:
	cu = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cu {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cu + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	bw = 2
	bx = b + 56
	cv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cv {
		aX = bw
		x = at
		aY = bx
		O = aa
		goto L
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cw
	if cw != 0 {
		aX = bw
		x = at
		aY = bx
		O = aa
		goto L
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	aX = bw
	x = at
	aY = bx
	O = aa
	goto L
N:
	cC = 0
	fg = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[61])))
	fi = m.Env.PyObject_SetItem(m, e, fh, c)
	a = m.M
	if cC <= fi {
		goto O
	}
	o = c
	p = 0
	q = cC
	Q = 335
	goto ad
bb:
	*(*int32)(unsafe.Add(a, uint32(c))) = av + 1
	if av == 1073741823 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	fe = m.G5
	if c == fe {
		goto O
	}
	goto N
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	ff = m.G5
	if c == ff {
		goto O
	}
	goto N
g:
	bE = aA
	bF = aB
	bG = c
	goto ak
as:
	aA = 0
	aB = 336
	goto g
bc:
	cG = m.Env.PyErr_Occurred(m)
	a = m.M
	if cG == 0 {
		goto bl
	}
	fl = m.G20
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = m.Env.PyErr_GivenExceptionMatches(m, cG, fm)
	a = m.M
	if fn == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bl:
	cH = Fn6234(m, by)
	a = m.M
	if cH == 0 {
		goto as
	}
	l = cH
	goto an
bd:
	fr = m.Env.PyObject_GetAttr(m, l, cI)
	a = m.M
	n = fr
	goto be
k:
	fA = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[62])))
	fC = m.Env.PyObject_GetOptionalAttr(m, Y, fB, b+56)
	a = m.M
	if fC != 0 {
		goto bm
	}
	fD = m.G5
	bD = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741824 <= bD {
		goto bn
	}
	c2 = m.G5
	c3 = bD + 1
	*(*int32)(unsafe.Add(a, uint32(c2))) = c3
	if bD != 1073741823 {
		ay = c3
		z = c2
		goto at
	}
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	fE = m.G5
	A = fE
l:
	if f == 0 {
		goto R
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c8 {
		goto R
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c9
	if c9 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	if L == 0 {
		goto S
	}
	da = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < da {
		goto S
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = db
	if db != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
S:
	if g == 0 {
		D = c
		h = e
		E = d
		F = A
		goto b
	}
	dc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dc {
		D = c
		h = e
		E = d
		F = A
		goto b
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dd
	if dd == 0 {
		dW = c
		dX = e
		dY = d
		dZ = A
		goto aj
	}
	D = c
	h = e
	E = d
	F = A
	goto b
bf:
	bB = 336
	bC = 0
	if 1073741823 < aZ {
		aA = bC
		aB = bB
		goto g
	}
	c1 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c1
	if c1 != 0 {
		aA = bC
		aB = bB
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	aA = bC
	aB = bB
	goto g
bg:
	ab = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cL {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cL + 1
bo:
	cM = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cM {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cM + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	bz = 2
	bA = b + 56
	cN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cN {
		y = ab
		a0 = bA
		a1 = bz
		P = ac
		goto P
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cO
	if cO != 0 {
		y = ab
		a0 = bA
		a1 = bz
		P = ac
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	y = ab
	a0 = bA
	a1 = bz
	P = ac
	goto P
bh:
	cY = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cY {
		goto au
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cZ
	if cZ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if ax < 1073741824 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	fu = m.G5
	if d == fu {
		goto k
	}
av:
	c0 = 0
	fx = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[63])))
	fz = m.Env.PyObject_SetItem(m, e, fy, d)
	a = m.M
	if c0 <= fz {
		goto k
	}
	af = d
	ag = 337
	ah = c
	ai = c0
	goto f
bq:
	*(*int32)(unsafe.Add(a, uint32(d))) = ax + 1
	if ax == 1073741823 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	fv = m.G5
	if d == fv {
		goto k
	}
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	fw = m.G5
	if d == fw {
		goto k
	}
	goto av
br:
	af = d
	ag = 339
	ah = c
	ai = az
	goto f
T:
	fF = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[64])))
	fH = m.Env.PyObject_SetItem(m, e, fG, az)
	a = m.M
	if fH < 0 {
		goto br
	}
	A = az
	goto l
at:
	*(*int32)(unsafe.Add(a, uint32(z))) = ay + 1
	if 1073741822 < ay {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ay
	if ay != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	c6 = m.G5
	if z != c6 {
		az = z
		goto T
	}
	A = c6
	goto l
bm:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	if ae == 0 {
		af = d
		ag = 338
		ah = c
		ai = 0
		goto f
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if c4 < 1073741824 {
		ay = c4
		z = ae
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	c5 = m.G5
	if ae != c5 {
		az = ae
		goto T
	}
	A = c5
	goto l
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	c7 = m.G5
	if z == c7 {
		A = c7
		goto l
	}
	az = z
	goto T
aR:
	fL = *(*int32)(unsafe.Add(a, uint32(R)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+84))
	if -1 < fM {
		goto m
	}
	if -1 < do {
		goto m
	}
	fN = *(*int32)(unsafe.Add(a, uint32(R)+84))
	if fN&1073741824 == 0 {
		goto m
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(B)+87)))
	if fO&64 == 0 {
		goto m
	}
	bH = *(*int32)(unsafe.Add(a, uint32(R)+172))
	if bH == 0 {
		goto bs
	}
	dp = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	if dp < 1 {
		G = Q
		goto e
	}
	bI = bH + 16
	dq = dp
bt:
	fP = *(*int32)(unsafe.Add(a, uint32(bI)))
	if fP == B {
		goto x
	}
	dr = dq + -1
	if dr == 0 {
		G = Q
		goto e
	}
	bI = bI + 4
	dq = dr
	goto bt
m:
	fR = m.Env.PyErr_GivenExceptionMatches(m, R, B)
	a = m.M
	bK = fR
	goto ae
bs:
	bJ = R
bu:
	if bJ == 0 {
		goto bv
	}
	ds = *(*int32)(unsafe.Add(a, uint32(bJ)+128))
	if ds != B {
		bJ = ds
		goto bu
	}
	goto x
bv:
	fQ = m.G23
	bK = base.B2i32(B == fQ)
	goto ae
aS:
	du = m.Env.PyErr_Occurred(m)
	a = m.M
	if du == 0 {
		goto bw
	}
	fU = m.G20
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = m.Env.PyErr_GivenExceptionMatches(m, du, fV)
	a = m.M
	if fW == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bw:
	dv = Fn6234(m, bL)
	a = m.M
	if dv == 0 {
		goto A
	}
	r = dv
	goto af
aT:
	aD = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dw {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = dw + 1
bx:
	dx = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dx {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dx + 1
by:
	bM = 1
	bN = b + 56
	dy = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dy {
		a6 = bN
		a7 = bM
		S = aD
		C = aE
		goto y
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dz
	if dz != 0 {
		a6 = bN
		a7 = bM
		S = aD
		C = aE
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	a6 = bN
	a7 = bM
	S = aD
	C = aE
	goto y
aU:
	dU = *(*int32)(unsafe.Add(a, uint32(g)))
	if !(dU <= 1073741823) {
		D = o
		h = aF
		E = p
		F = q
		goto b
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dV
	if dV != 0 {
		D = o
		h = aF
		E = p
		F = q
		goto b
	}
	dW = o
	dX = aF
	dY = p
	dZ = q
	goto aj
H:
	s = D
	t = h
	u = E
	v = F
	w = 343
	goto d
aV:
	d2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d2 == 0 {
		goto ay
	}
	f1 = m.G20
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = m.Env.PyErr_GivenExceptionMatches(m, d2, f2)
	a = m.M
	if f3 != 0 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto H
ay:
	bQ = Fn6234(m, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bQ
	if bQ == 0 {
		goto H
	}
	aH = bQ
	goto aX
bz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
}
func Fn8079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dL, b, a0, dM, ad, a1, ax, a2, ay, a3, dN, dO, az, a4, aA, a5 int32
	var ae, dP, dQ, dR, dS, dT, a6, aB, aC, a7, dU, a8, a9, aD, L, N int32
	var dV, dW, dX, dY, ba, f, g, af, dZ, bb, d0, d1, d2, aE, bc, d3 int32
	var d4, bd, d5, be, bf, bg, bh, E, bi, bj, d6, d7, aF, aG, bk, bl int32
	var d8, ag, ah, V, aH, aI, bm, bn, aJ, h, bo, bp, aK, i, j, d9 int32
	var ea, eb, ec, ed, aL, bq, ee, br, aM, bs, ef, bt, bu, eg, aN, eh int32
	var aO, bv, ei, aP, ej, ek, aQ, bw, aR, bx, by, el, ai, bz, bA, bB int32
	var bC, bD, bE, k, em, en, bF, aS, bG, aT, bH, bI, bJ, bK, eo, bL int32
	var e, bM, bN, bO, n, bP, bQ, O, bR, bS, bT, bU, bV, ep, eq, er int32
	var es, t, et, eu, bW, bX, bY, ev, ew, bZ, b0, ex, aU, ey, W, b1 int32
	var b2, ez, eA, eB, b3, o, b4, b5, b6, b7, eC, eD, eE, eF, F, b8 int32
	var eG, eH, aj, aV, b9, ca, cb, cc, cd, ce, X, cf, eI, ak, cg, ch int32
	var ci, cj, ck, cl, al, cm, cn, l, co, cp, cq, cr, cs, eJ, eK, eL int32
	var eM, u, eN, eO, ct, cu, cv, cw, cx, cy, cz, eP, eQ, eR, eS, v int32
	var eT, eU, cA, cB, cC, cD, cE, cF, cG, eV, eW, eX, eY, d, w, cH int32
	var cI, cJ, cK, eZ, e0, e1, e2, c, cL, e3, am, e4, e5, e6, cM, e7 int32
	var cN, cO, e8, e9, fa, fb, cP, cQ, fc, cR, cS, fd, cT, fe, cU, ff int32
	var cV, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, aW, fq, cW, fr, cX int32
	var cY, cZ, fs, c0, c1, ft, fu, c2, fv, c3, c4, fw, fx, c5, fy, c6 int32
	var c7, c8, fz, fA, c9, da, fB, db, fC, dc, fD, dd, fE, fF, fG, fH int32
	var fI, fJ, fK, fL, fM, fN, p, an, fO, de, fP, ao, aX, ap, df, q int32
	var dg, dh, di, fQ, dj, dk, P, Q, R, r, s, x, y, z, A, B int32
	var dl, dm, G, H, I, J, K, aq, dn, do, Y, Z, C, aa, D, ar int32
	var dp, dq, dr, ds, dt, du, dv, S, T, U, dw, dx, dy, dz, as, dA int32
	var dB, at, dC, dD, ab, au, fR, fS, fT, av, dE, dF, aw, dG, dH, dI int32
	var ac int32
	var fU int64
	var fV, fW, dJ, aY, fX, dK, aZ, fY float64
	_, _, _, _, _ = dR, d2, fo, fM, fT
	dL = m.G0
	b = dL - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	a0 = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dM
	fU = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fU
	if l3 == 0 {
		goto L
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto g
	}
	if ad == 0 {
		goto L
	}
	a1 = l1 + l2<<2
	switch l2 {
	case 0:
		goto aw
	case 1:
		goto M
	case 2:
		goto ax
	default:
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ae + 63072
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae + 29034
	dP = m.G16
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_Format(m, dQ, ae+105968, b+48)
	a = m.M
h:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aw == 0 {
		goto q
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dG {
		goto q
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dH
	if dH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
q:
	dI = m.G1
	Fn8011(m, dI+63058, 103, dI+1882)
	a = m.M
	ac = 0
i:
	m.G0 = b + 144
	return ac
g:
	av = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if av == 0 {
		goto h
	}
	dE = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dE {
		goto h
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dF
	if dF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = au + 63072
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = au + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = au + 29034
	fR = m.G16
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_Format(m, fS, au+105968, b+80)
	a = m.M
	goto g
az:
	ab = L + 2
	goto e
aA:
	ab = L + 3
	goto e
j:
	f = *(*int32)(unsafe.Add(a, uint32(b)+104))
	g = *(*int32)(unsafe.Add(a, uint32(b)+108))
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = af
	dZ = m.G5
	if g != dZ {
		goto aB
	}
	bb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bb + 21148
	d0 = m.G4
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = m.Env.PyErr_Format(m, d1, bb+106228, b)
	a = m.M
	aE = 0
	G = af
	H = aE
	I = aE
	J = 104
	K = aE
r:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aq == 0 {
		Y = G
		Z = H
		C = I
		aa = J
		D = K
		goto k
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dn {
		Y = G
		Z = H
		C = I
		aa = J
		D = K
		goto k
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = do
	if do != 0 {
		Y = G
		Z = H
		C = I
		aa = J
		D = K
		goto k
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	Y = G
	Z = H
	C = I
	aa = J
	D = K
k:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ar == 0 {
		goto s
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dp {
		goto s
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dq
	if dq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
s:
	if D == 0 {
		goto t
	}
	dr = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dr {
		goto t
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ds
	if ds != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
t:
	if C == 0 {
		goto u
	}
	dt = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dt {
		goto u
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = du
	if du != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
u:
	dv = m.G1
	Fn8011(m, dv+63058, aa, dv+1882)
	a = m.M
	S = Y
	T = 0
	U = Z
N:
	if S == 0 {
		goto v
	}
	dw = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dw {
		goto v
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dx
	if dx != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
v:
	if U == 0 {
		goto w
	}
	dy = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dy {
		goto w
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dz
	if dz != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
w:
	as = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if as == 0 {
		goto x
	}
	dA = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dA {
		goto x
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dB
	if dB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
x:
	at = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if at == 0 {
		ac = T
		goto i
	}
	dC = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dC {
		ac = T
		goto i
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dD
	if dD != 0 {
		ac = T
		goto i
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	ac = T
	goto i
O:
	a6 = (2 - l2) & 3
	if a6 == 0 {
		aD = l2
		goto aC
	}
	aB = l2
	aC = b + 104 + l2<<2
	a7 = a6
aD:
	dU = *(*int32)(unsafe.Add(a, uint32(aC)))
	if dU == 0 {
		ab = aB
		goto e
	}
	a8 = aB + 1
	a9 = a7 + -1
	if a9 != 0 {
		aB = a8
		aC = aC + 4
		a7 = a9
		goto aD
	}
	aD = a8
aC:
	if uint32(l2+1) < 3 {
		goto j
	}
	L = aD
	N = b + 104 + aD<<2
aE:
	dV = *(*int32)(unsafe.Add(a, uint32(N)))
	if dV == 0 {
		ab = L
		goto e
	}
	dW = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if dW != 0 {
		goto aF
	}
	ab = L + 1
	goto e
aw:
	dS = m.G1
	dT = Fn8058(m, l3, a1, b+112, b+104, l2, ad, dS+63072)
	a = m.M
	if dT < 0 {
		goto g
	}
	goto O
L:
	if l2 != 2 {
		goto ay
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a4 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a4 + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a5 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a5 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	goto j
M:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a3 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a3 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ay
	dN = m.G1
	dO = Fn8058(m, l3, a1, b+112, b+104, l2, ad, dN+63072)
	a = m.M
	if dO < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto O
ax:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a2 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a2 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax
	goto M
aF:
	dX = *(*int32)(unsafe.Add(a, uint32(N+8)))
	if dX == 0 {
		goto az
	}
	dY = *(*int32)(unsafe.Add(a, uint32(N+12)))
	if dY == 0 {
		goto aA
	}
	ba = L + 4
	if ba != 2 {
		L = ba
		N = N + 16
		goto aE
	}
	goto j
aB:
	bc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d3 = m.G9
	d4 = m.G1
	if bc == d3 {
		goto aK
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[67])))
	d5 = m.G10
	if bc != d5 {
		goto aL
	}
aK:
	be = m.Env.PyDict_Size(m, g)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	if bf <= 1073741823 {
		goto aM
	}
	V = g
	aH = be
	aI = 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = V
	if V != 0 {
		h = V
		bo = aH
		bp = aI
		goto Q
	}
	bm = 104
	bn = 0
aN:
	aJ = 0
	Y = aJ
	Z = aJ
	C = aJ
	aa = bm
	D = bn
	goto k
Q:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aK
	i = aK
	j = aK
l:
	if bp == 0 {
		goto aO
	}
	d9 = m.Env.PyDict_Size(m, h)
	a = m.M
	if bo == d9 {
		goto aP
	}
	ea = m.G1
	eb = m.G6
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	m.Env.PyErr_SetString(m, ec, ea+48930)
	a = m.M
	ai = -1
y:
	bz = 0
	switch ai + 1 {
	case 0:
		x = i
		y = j
		z = bz
		A = 104
		B = bz
		goto f
	case 1:
		goto z
	default:
	}
R:
	e = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if i == 0 {
		goto A
	}
	bM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bM {
		goto A
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bN
	if bN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bO
	n = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if j == bO {
		goto B
	}
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bP {
		goto B
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bQ
	if bQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = O
	bR = m.Env.PySequence_Contains(m, f, e)
	a = m.M
	if O <= bR {
		goto aQ
	}
	r = O
	s = 106
a:
	x = e
	y = n
	z = r
	A = s
	B = 0
f:
	dl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dl {
		G = x
		H = y
		I = z
		J = A
		K = B
		goto r
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dm
	if dm != 0 {
		G = x
		H = y
		I = z
		J = A
		K = B
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	G = x
	H = y
	I = z
	J = A
	K = B
	goto r
S:
	h = E
	bo = 0
	bp = bh
	goto Q
aL:
	if bd == 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	bh = 0
	E = m.Env.PyObject_VectorcallMethod(m, bd, b+112, int32(-2147483647), bh)
	a = m.M
	if E != 0 {
		goto aS
	}
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bi
	bm = 104
	bn = bi
	goto aN
aM:
	bg = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bf + bg
	V = g
	aH = be
	aI = bg
	goto P
m:
	V = ag
	aH = ah
	aI = 0
	goto P
aR:
	d8 = m.Env.PyObject_GetIter(m, g)
	a = m.M
	ag = d8
	ah = 0
	goto m
aS:
	bj = *(*int32)(unsafe.Add(a, uint32(E)+4))
	d6 = m.G13
	if bj == d6 {
		goto S
	}
	d7 = m.G11
	if bj == d7 {
		goto S
	}
	aF = m.Env.PyObject_GetIter(m, E)
	a = m.M
	aG = 0
	bk = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bk {
		ag = aF
		ah = aG
		goto m
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bl
	if bl != 0 {
		ag = aF
		ah = aG
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	ag = aF
	ah = aG
	goto m
T:
	r = O
	s = 110
	goto a
aT:
	x = e
	y = n
	z = P
	A = Q
	B = R
	goto f
n:
	em = *(*int32)(unsafe.Add(a, uint32(k)+4))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(em)+87)))
	if en&4 == 0 {
		goto aU
	}
	bF = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if bF != 2 {
		goto aV
	}
	aS = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bG {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bG + 1
aW:
	aT = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bH = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bH {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bH + 1
aX:
	bI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bI {
		goto U
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bJ
	if bJ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aS
	goto R
z:
	bA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bA {
		goto V
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bB
	if bB != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
V:
	bC = m.G5
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < bD {
		S = i
		T = bC
		U = j
		goto N
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = bD + 1
	S = i
	T = bE
	U = j
	goto N
aO:
	bu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eg = m.G13
	if bu != eg {
		goto aY
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+136))
	eh = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if eh <= aN {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aN + 1
	aO = *(*int32)(unsafe.Add(a, uint32(h+16+aN<<2)))
	bv = *(*int32)(unsafe.Add(a, uint32(aO)))
	if bv < 1073741824 {
		aR = aO
		bx = bv
		goto W
	}
	k = aO
	goto n
aP:
	ed = m.Env.PyDict_Next(m, h, b+136, b+112, b+140)
	a = m.M
	if ed == 0 {
		ai = 0
		goto y
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bq = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bq {
		br = aL
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bq + 1
	ee = *(*int32)(unsafe.Add(a, uint32(b)+112))
	br = ee
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = br
	aM = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bs = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bs {
		bt = aM
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bs + 1
	ef = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bt = ef
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bt
	ai = 1
	goto y
a1:
	by = m.Env.PyIter_Next(m, h)
	a = m.M
	if by != 0 {
		k = by
		goto n
	}
	el = Fn8080(m)
	a = m.M
	ai = el
	goto y
W:
	*(*int32)(unsafe.Add(a, uint32(aR))) = bx + 1
	k = aR
	goto n
aY:
	ei = m.G11
	if bu != ei {
		goto a1
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ej = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ej <= aP {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aP + 1
	ek = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(ek+aP<<2)))
	bw = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741824 <= bw {
		k = aQ
		goto n
	}
	aR = aQ
	bx = bw
	goto W
aU:
	eo = Fn8082(m, k, b+132, b+128)
	a = m.M
	if eo == 0 {
		goto R
	}
	bL = 0
	x = i
	y = j
	z = bL
	A = 104
	B = bL
	goto f
aV:
	bK = 0
	if bF < bK {
		goto a2
	}
	Fn8081(m, k)
	a = m.M
a2:
	x = i
	y = j
	z = bK
	A = 104
	B = 0
	goto f
aQ:
	if bR != 1 {
		goto C
	}
	bS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+52))
	bU = *(*int32)(unsafe.Add(a, uint32(bS)+56))
	if bU == 0 {
		goto X
	}
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	if bV == 0 {
		goto X
	}
	ep = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, f, e)
	a = m.M
	t = ep
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = t
	if t != 0 {
		goto a3
	}
	r = O
	s = 107
	goto a
c:
	goto aT
Z:
	i = e
	j = n
	goto l
C:
	l = 0
	co = m.Env.PySequence_Contains(m, f, e)
	a = m.M
	if l <= co {
		goto a4
	}
	r = l
	s = 112
	goto a
X:
	if bT == 0 {
		goto a5
	}
	eq = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	if eq != 0 {
		er = Fn8083(m, f, e)
		a = m.M
		t = er
		goto Y
	}
a5:
	es = Fn8084(m, f, e)
	a = m.M
	t = es
	goto Y
a3:
	et = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(et)+84))
	bW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bW {
		goto aa
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bX
	if bX != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aa:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bY
	if eu&536870912 == bY {
		goto C
	}
	ev = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(ev)+87)))
	if ew&32 == 0 {
		goto C
	}
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bZ
	b0 = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[68])))
	aU = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[69])))
	ey = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, ex, aU, ey)
	a = m.M
	if W == bZ {
		goto a6
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b1 {
		o = W
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = b1 + 1
	o = W
ab:
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+52))
	b6 = *(*int32)(unsafe.Add(a, uint32(b4)+56))
	if b6 == 0 {
		goto ac
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	if b7 == 0 {
		goto ac
	}
	eC = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, f, e)
	a = m.M
	F = eC
ad:
	b8 = 110
	if F == 0 {
		P = O
		Q = b8
		R = o
		goto c
	}
	eG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eH = m.G32
	if eG == eH {
		goto a7
	}
	cd = 0
	ce = -2147483646
	X = o
	cf = b + 116
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cd
	eI = Fn8038(m, X, cf, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eI
	ak = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ak == 0 {
		goto D
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cg {
		goto D
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ch
	if ch != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	ci = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ci {
		goto ae
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cj
	if cj != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ae:
	ck = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ck {
		goto af
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cl
	if cl != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
af:
	al = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if al != 0 {
		goto a9
	}
	r = 0
	s = b8
	goto a
a6:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto ba
	}
	ez = m.G20
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = m.Env.PyErr_GivenExceptionMatches(m, b2, eA)
	a = m.M
	if eB == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	b3 = Fn8013(m, aU)
	a = m.M
	if b3 == 0 {
		goto T
	}
	o = b3
	goto ab
ac:
	if b5 == 0 {
		goto bb
	}
	eD = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	if eD != 0 {
		eE = Fn8083(m, f, e)
		a = m.M
		F = eE
		goto ad
	}
bb:
	eF = Fn8084(m, f, e)
	a = m.M
	F = eF
	goto ad
a7:
	aj = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aj
	aV = *(*int32)(unsafe.Add(a, uint32(o)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < b9 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = b9 + 1
bc:
	ca = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ca {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = ca + 1
bd:
	cb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cb {
		goto ag
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cc
	if cc != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ag:
	cd = aj
	ce = 3
	X = aV
	cf = b + 112
	goto a8
a9:
	cm = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cm {
		goto ah
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cn
	if cn != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	goto Z
a4:
	if co != 1 {
		goto E
	}
	cp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+52))
	cr = *(*int32)(unsafe.Add(a, uint32(cp)+56))
	if cr == 0 {
		goto ai
	}
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	if cs == 0 {
		goto ai
	}
	eJ = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, f, e)
	a = m.M
	u = eJ
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = u
	if u != 0 {
		goto be
	}
	r = l
	s = 113
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	dg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dg {
		goto ak
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dh
	if dh != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ak:
	di = 0
	fQ = m.Env.PyObject_SetItem(m, f, e, q)
	a = m.M
	if di <= fQ {
		goto bf
	}
	x = e
	y = n
	z = q
	A = w
	B = di
	goto f
al:
	if 1073741823 < aX {
		q = ap
		goto d
	}
	df = aX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = df
	if df != 0 {
		q = ap
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	q = ap
	goto d
F:
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	aX = ao
	ap = d
	goto al
E:
	de = 0
	fP = m.Env.PyObject_SetItem(m, f, e, n)
	a = m.M
	if de <= fP {
		i = e
		j = n
		goto l
	}
	r = de
	s = 118
	goto a
ai:
	if cq == 0 {
		goto bg
	}
	eK = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	if eK != 0 {
		eL = Fn8083(m, f, e)
		a = m.M
		u = eL
		goto aj
	}
bg:
	eM = Fn8084(m, f, e)
	a = m.M
	u = eM
	goto aj
be:
	eN = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+84))
	ct = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ct {
		goto am
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cu
	if cu != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
am:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cv
	if eO&33554432 == cv {
		goto E
	}
	cw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+52))
	cy = *(*int32)(unsafe.Add(a, uint32(cw)+56))
	if cy == 0 {
		goto an
	}
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	if cz == 0 {
		goto an
	}
	eP = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, g, e)
	a = m.M
	v = eP
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = v
	if v != 0 {
		goto bh
	}
	r = l
	s = 114
	goto a
an:
	if cx == 0 {
		goto bi
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	if eQ != 0 {
		eR = Fn8083(m, g, e)
		a = m.M
		v = eR
		goto ao
	}
bi:
	eS = Fn8084(m, g, e)
	a = m.M
	v = eS
	goto ao
bh:
	eT = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+84))
	cA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cA {
		goto ap
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cB
	if cB != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ap:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cC
	if eU&33554432 == cC {
		goto E
	}
	cD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+52))
	cF = *(*int32)(unsafe.Add(a, uint32(cD)+56))
	if cF == 0 {
		goto aq
	}
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	if cG == 0 {
		goto aq
	}
	eV = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, f, e)
	a = m.M
	d = eV
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	w = 116
	if d == 0 {
		r = l
		s = w
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+52))
	cJ = *(*int32)(unsafe.Add(a, uint32(cH)+56))
	if cJ == 0 {
		goto as
	}
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	if cK == 0 {
		goto as
	}
	eZ = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, g, e)
	a = m.M
	c = eZ
at:
	if c == 0 {
		r = l
		s = w
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e3 = m.G25
	if cL != e3 {
		goto bj
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e4 = m.G25
	if am != e4 {
		goto bk
	}
	fV = *(*float64)(unsafe.Add(a, uint32(c)+8))
	fW = *(*float64)(unsafe.Add(a, uint32(d)+8))
	e5 = m.Env.PyFloat_FromDouble(m, base.F64_add(fV, fW))
	a = m.M
	p = e5
b:
	if p == 0 {
		P = l
		Q = w
		R = c
		goto c
	}
	an = p
G:
	fO = *(*int32)(unsafe.Add(a, uint32(d)))
	aX = fO
	ap = an
	goto al
aq:
	if cE == 0 {
		goto bl
	}
	eW = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	if eW != 0 {
		eX = Fn8083(m, f, e)
		a = m.M
		d = eX
		goto ar
	}
bl:
	eY = Fn8084(m, f, e)
	a = m.M
	d = eY
	goto ar
as:
	if cI == 0 {
		goto bm
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	if e0 != 0 {
		e1 = Fn8083(m, g, e)
		a = m.M
		c = e1
		goto at
	}
bm:
	e2 = Fn8084(m, g, e)
	a = m.M
	c = e2
	goto at
bj:
	fp = m.G27
	if cL != fp {
		goto bn
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fq = m.G27
	if aW != fq {
		goto bo
	}
	cW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(cW) {
		goto bp
	}
	fr = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cX = fr * (1 - cW&3)
	if cX != 0 {
		goto bq
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c)))
	if cY < 1073741824 {
		c8 = cY
		goto au
	}
	an = c
	goto G
bk:
	e6 = m.G27
	if am != e6 {
		goto br
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(cM) {
		goto bs
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cN = e7 * (1 - cM&3)
	if cN != 0 {
		goto bt
	}
	cO = *(*int32)(unsafe.Add(a, uint32(d)))
	if cO <= 1073741823 {
		goto bu
	}
	q = d
	goto d
br:
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(am)+87)))
	if fa&1 == 0 {
		goto H
	}
	fb = m.G25
	cP = *(*int32)(unsafe.Add(a, uint32(fb)+48))
	if cP == 0 {
		goto H
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	if cQ == 0 {
		goto H
	}
	fc = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	p = fc
	goto b
I:
	fX = *(*float64)(unsafe.Add(a, uint32(d)+8))
	e9 = m.Env.PyFloat_FromDouble(m, base.F64_add(aY, fX))
	a = m.M
	p = e9
	goto b
bt:
	aY = base.F64_convert_i32_s(cN)
	goto I
bs:
	dJ = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(dJ, float64(-1)) != 0 {
		aY = dJ
		goto I
	}
	e8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e8 != 0 {
		P = l
		Q = w
		R = c
		goto c
	}
	aY = float64(-1)
	goto I
bu:
	ao = cO + 1
	goto F
H:
	cR = *(*int32)(unsafe.Add(a, uint32(am)+48))
	if cR == 0 {
		goto o
	}
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	if cS == 0 {
		goto o
	}
	fd = m.G39
	cT = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	if fd != cT {
		p = cT
		goto b
	}
	fe = m.G39
	cU = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < cU {
		goto o
	}
	ff = m.G39
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = cV
	if cV != 0 {
		goto o
	}
	fg = m.G39
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 43
	fh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+12))
	fj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fk
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fi
	fl = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 112
	fm = m.G16
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = m.Env.PyErr_Format(m, fn, fl+106368, b+16)
	a = m.M
	P = l
	Q = w
	R = c
	goto c
bn:
	fN = m.Env.PyNumber_Add(m, d, c)
	a = m.M
	p = fN
	goto b
J:
	c9 = *(*int32)(unsafe.Add(a, uint32(aW)+48))
	if c9 == 0 {
		goto p
	}
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	if da == 0 {
		goto p
	}
	fB = m.G39
	db = m.T0[da].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	if fB != db {
		p = db
		goto b
	}
	fC = m.G39
	dc = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < dc {
		goto p
	}
	fD = m.G39
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(fD))) = dd
	if dd != 0 {
		goto p
	}
	fE = m.G39
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 43
	fF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+12))
	fH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fI
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fG
	fJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 112
	fK = m.G16
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_Format(m, fL, fJ+106368, b+32)
	a = m.M
	P = l
	Q = w
	R = c
	goto c
K:
	fY = *(*float64)(unsafe.Add(a, uint32(c)+8))
	fA = m.Env.PyFloat_FromDouble(m, base.F64_add(aZ, fY))
	a = m.M
	p = fA
	goto b
bv:
	aZ = base.F64_convert_i32_s(c6)
	goto K
bw:
	dK = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(dK, float64(-1)) != 0 {
		aZ = dK
		goto K
	}
	fz = m.Env.PyErr_Occurred(m)
	a = m.M
	if fz != 0 {
		P = l
		Q = w
		R = c
		goto c
	}
	aZ = float64(-1)
	goto K
au:
	*(*int32)(unsafe.Add(a, uint32(c))) = c8 + 1
	an = c
	goto G
bo:
	fx = m.G25
	if aW != fx {
		goto J
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(c5) {
		goto bw
	}
	fy = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c6 = fy * (1 - c5&3)
	if c6 != 0 {
		goto bv
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= c7 {
		an = c
		goto G
	}
	c8 = c7
	goto au
av:
	fv = m.G27
	c3 = *(*int32)(unsafe.Add(a, uint32(fv)+48))
	if c3 == 0 {
		goto J
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if c4 == 0 {
		goto J
	}
	fw = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	p = fw
	goto b
bp:
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if fu&1 == 0 {
		goto av
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if c2 <= 1073741823 {
		goto bx
	}
	q = d
	goto d
bq:
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(cZ) {
		goto av
	}
	fs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c0 = fs * (1 - cZ&3)
	if c0 != 0 {
		goto by
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if c1 <= 1073741823 {
		goto bz
	}
	q = d
	goto d
by:
	ft = m.Env.PyLong_FromSsize_t(m, c0+cX)
	a = m.M
	p = ft
	goto b
bz:
	ao = c1 + 1
	goto F
bx:
	ao = c2 + 1
	goto F
bf:
	dj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dj {
		i = e
		j = n
		goto l
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dk
	if dk != 0 {
		i = e
		j = n
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto Z
}
func Fn8458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eK, b, bM, eL, aB, bN, a6, bO, a7, bP, eM, eN, a8, bQ, a9, bR int32
	var aC, eO, eP, eQ, eR, eS, bS, ba, bb, bT, eT, bU, bV, bc, R, S int32
	var eU, eV, eW, eX, bW, n, bX, s, bY, d, bZ, b0, eY, bd, eZ, ag int32
	var b1, b2, e0, e1, e2, b3, o, e3, b4, e4, b5, e5, e6, i, aD, b6 int32
	var b7, e7, e8, aE, y, b8, be, b9, ca, cb, cc, cd, ce, e9, bf, fa int32
	var ah, cf, cg, fb, fc, fd, ch, t, fe, ff, bg, bh, ci, cj, ck, cl int32
	var T, ai, cm, cn, c, co, cp, cq, cr, bi, cs, fg, bj, fh, aj, ct int32
	var cu, fi, fj, fk, cv, u, fl, cw, fm, cx, fn, fo, C, cy, cz, cA int32
	var fp, bk, fq, ak, cB, cC, fr, fs, ft, cD, U, cE, cF, cG, cH, aF int32
	var fu, fv, cI, cJ, aG, fw, cK, g, cL, bl, j, v, fx, fy, cM, fz int32
	var bm, cN, bn, cO, cP, bo, bp, cQ, cR, fA, fB, fC, cS, cT, h, aH int32
	var cU, cV, cW, fD, fE, al, am, cX, cY, bq, br, cZ, c0, z, aI, D int32
	var aJ, p, c1, c2, c3, c4, c5, c6, fF, fG, fH, fI, c7, c8, c9, da int32
	var db, dc, aK, dd, fJ, fK, de, an, df, fL, fM, dg, dh, aL, fN, di int32
	var e, dj, bs, k, w, fO, fP, dk, fQ, bt, dl, bu, dm, dn, bv, bw int32
	var do, dp, fR, fS, fT, dq, dr, f, aM, ds, dt, du, dv, fU, bx, fV int32
	var ao, dw, dx, fW, fX, fY, dy, x, fZ, dz, f0, dA, f1, f2, l, aN int32
	var dB, dC, dD, f3, f4, ap, dE, by, dF, dG, dH, f5, f6, aq, ar, dI int32
	var dJ, bz, bA, dK, dL, A, aO, E, aP, q, dM, dN, dO, dP, dQ, dR int32
	var dS, f7, f8, f9, ga, dT, dU, dV, dW, dX, dY, aQ, dZ, gb, gc, d0 int32
	var d1, V, d2, d3, d4, d5, d6, d7, d8, as, at, au, av, bB, bC, bD int32
	var d9, ea, eb, ec, ed, ee, W, X, F, Y, Z, aa, ef, eg, aR, aS int32
	var aT, aU, aV, eh, ei, G, H, I, J, ej, ek, el, em, en, eo, ep int32
	var eq, er, aw, ax, bE, es, ab, ac, ad, ae, K, af, et, gd, bF, bG int32
	var bH, bI, bJ, bK, bL, eu, aW, aX, aY, aZ, a0, ev, ew, L, N, O int32
	var P, ex, ey, B, r, Q, ez, eA, a1, eB, eC, a2, eD, eE, ay, a3 int32
	var ge, gf, gg, a4, eF, eG, a5, eH, eI, eJ, az, aA int32
	var gh int64
	_, _ = eQ, gg
	eK = m.G0
	b = eK - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	bM = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eL
	gh = *(*int64)(unsafe.Add(a, uint32(bM)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gh
	if l3 == 0 {
		goto F
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aB < 0 {
		goto f
	}
	if aB == 0 {
		goto F
	}
	bN = l1 + l2<<2
	switch l2 {
	case 0:
		goto at
	case 1:
		goto G
	case 2:
		goto au
	default:
	}
av:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aC + 40974
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aC + 29034
	eO = m.G16
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_Format(m, eP, aC+105968, b)
	a = m.M
g:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a5 == 0 {
		goto n
	}
	eH = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eH {
		goto n
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eI
	if eI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
n:
	eJ = m.G1
	Fn8377(m, eJ+40966, 53, eJ+2696)
	a = m.M
	az = 0
	aA = b
h:
	m.G0 = aA + 80
	return az
f:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a4 == 0 {
		goto g
	}
	eF = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eF {
		goto g
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eG
	if eG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	goto g
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	a3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a3 + 40974
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a3 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a3 + 29034
	ge = m.G16
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = m.Env.PyErr_Format(m, gf, a3+105968, b+32)
	a = m.M
	goto f
aw:
	ay = R + 2
	goto a
ax:
	ay = R + 3
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bX {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bX + 1
ay:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bY = 0
	d = m.Env.PyList_New(m, bY)
	a = m.M
	if d != 0 {
		goto az
	}
	bZ = m.G1
	Fn8377(m, bZ+40966, 55, bZ+2696)
	a = m.M
	B = bY
	r = b
	Q = n
j:
	ez = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ez {
		goto H
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eA
	if eA != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
H:
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+72))
	if a1 == 0 {
		goto o
	}
	eB = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eB {
		goto o
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eC
	if eC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
o:
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+76))
	if a2 == 0 {
		az = B
		aA = r
		goto h
	}
	eD = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eD {
		az = B
		aA = r
		goto h
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = eE
	if eE != 0 {
		az = B
		aA = r
		goto h
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	az = B
	aA = r
	goto h
I:
	bS = (2 - l2) & 3
	if bS == 0 {
		bc = l2
		goto aA
	}
	ba = l2
	bb = b + 72 + l2<<2
	bT = bS
aB:
	eT = *(*int32)(unsafe.Add(a, uint32(bb)))
	if eT == 0 {
		ay = ba
		goto a
	}
	bU = ba + 1
	bV = bT + -1
	if bV != 0 {
		ba = bU
		bb = bb + 4
		bT = bV
		goto aB
	}
	bc = bU
aA:
	if uint32(l2+1) < 3 {
		goto i
	}
	R = bc
	S = b + 72 + bc<<2
aC:
	eU = *(*int32)(unsafe.Add(a, uint32(S)))
	if eU == 0 {
		ay = R
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(S+4)))
	if eV != 0 {
		goto aD
	}
	ay = R + 1
	goto a
at:
	eR = m.G1
	eS = Fn8452(m, l3, bN, b+56, b+72, l2, aB, eR+40974)
	a = m.M
	if eS < 0 {
		goto f
	}
	goto I
F:
	if l2 != 2 {
		goto av
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bQ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bQ {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bQ + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < bR {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = bR + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a9
	goto i
G:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bP = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bP {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bP + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a7
	eM = m.G1
	eN = Fn8452(m, l3, bN, b+56, b+72, l2, aB, eM+40974)
	a = m.M
	if eN < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto I
au:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bO {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bO + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a6
	goto G
aD:
	eW = *(*int32)(unsafe.Add(a, uint32(S+8)))
	if eW == 0 {
		goto aw
	}
	eX = *(*int32)(unsafe.Add(a, uint32(S+12)))
	if eX == 0 {
		goto ax
	}
	bW = R + 4
	if bW != 2 {
		R = bW
		S = S + 16
		goto aC
	}
	goto i
az:
	b0 = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[72])))
	bd = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[73])))
	eZ = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, eY, bd, eZ)
	a = m.M
	if ag == 0 {
		goto aI
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < b1 {
		o = ag
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = b1 + 1
	o = ag
J:
	e3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[74])))
	e4 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(e4)+72))
	if b5 == 0 {
		goto aJ
	}
	e5 = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, o, b4)
	a = m.M
	i = e5
aK:
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if i == 0 {
		goto aL
	}
	if 1073741823 < aD {
		goto K
	}
	b6 = aD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b6
	if b6 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	b7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b7 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = b7 + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	e7 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	aE = 0
	y = m.Env.PyObject_VectorcallMethod(m, e8, b+56, int32(-2147483646), aE)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b8 {
		goto p
	}
	be = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = be
	if be != 0 {
		ca = be
		goto aN
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b9 {
		goto p
	}
	ca = b9
aN:
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cb
	if cb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	if y == 0 {
		es = aE
		goto L
	}
	cc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cc {
		goto M
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cd
	if cd != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	ce = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[72])))
	bf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[76])))
	fa = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, e9, bf, fa)
	a = m.M
	if ah == 0 {
		goto aO
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cf {
		t = ah
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cf + 1
	t = ah
N:
	fe = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ff = m.G32
	if fe == ff {
		goto aP
	}
	T = 0
	ai = t
	cm = b + 60
	cn = -2147483647
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	c = Fn8376(m, ai, cm, cn)
	a = m.M
	if T == 0 {
		goto q
	}
	co = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < co {
		goto q
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cp
	if cp != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
q:
	cq = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cq {
		goto O
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cr
	if cr != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
O:
	bi = 0
	if c == bi {
		bE = bi
		goto r
	}
	cs = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[72])))
	bj = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[73])))
	fh = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, fg, bj, fh)
	a = m.M
	if aj == 0 {
		goto aR
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ct {
		u = aj
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = ct + 1
	u = aj
P:
	fl = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[74])))
	fm = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(fm)+72))
	if cx == 0 {
		goto aS
	}
	fn = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, u, cw)
	a = m.M
	C = fn
aT:
	if C != 0 {
		goto aU
	}
	bC = u
	bD = 58
Q:
	d9 = 0
	ea = d9
	eb = bC
	ec = d9
	ed = bD
aV:
	ee = 0
	W = ea
	X = ee
	F = eb
	Y = ec
	Z = ed
	aa = ee
k:
	ef = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ef {
		goto R
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eg
	if eg != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
R:
	if Y == 0 {
		G = W
		H = X
		I = Z
		J = aa
		goto s
	}
	aR = W
	aS = X
	aT = Y
	aU = Z
	aV = aa
aW:
	eh = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eh {
		G = aR
		H = aS
		I = aU
		J = aV
		goto s
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ei
	if ei != 0 {
		G = aR
		H = aS
		I = aU
		J = aV
		goto s
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	G = aR
	H = aS
	I = aU
	J = aV
s:
	if J == 0 {
		goto t
	}
	ej = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ej {
		goto t
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ek
	if ek != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
t:
	if H == 0 {
		aw = G
		ax = I
		goto b
	}
	el = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < el {
		aw = G
		ax = I
		goto b
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = em
	if em != 0 {
		ab = G
		ac = c
		ad = b
		ae = y
		K = d
		af = I
		goto c
	}
	en = G
	eo = H
	ep = c
	eq = y
	er = I
aX:
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
	ab = en
	ac = ep
	ad = b
	ae = eq
	K = d
	af = er
c:
	et = m.G1
	Fn8377(m, et+40966, af, et+2696)
	a = m.M
	gd = *(*int32)(unsafe.Add(a, uint32(K)))
	bF = ab
	bG = ac
	bH = 0
	bI = ad
	bJ = ae
	bK = K
	bL = gd
aY:
	if 1073741823 < bL {
		goto S
	}
	eu = bL + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = eu
	if eu != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
S:
	if bG == 0 {
		L = bF
		N = bH
		O = bI
		P = bJ
		goto u
	}
	aW = bF
	aX = bG
	aY = bH
	aZ = bI
	a0 = bJ
aZ:
	ev = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ev {
		L = aW
		N = aY
		O = aZ
		P = a0
		goto u
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ew
	if ew != 0 {
		L = aW
		N = aY
		O = aZ
		P = a0
		goto u
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	L = aW
	N = aY
	O = aZ
	P = a0
u:
	if L == 0 {
		B = N
		r = O
		Q = P
		goto j
	}
	ex = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ex {
		B = N
		r = O
		Q = P
		goto j
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ey
	if ey != 0 {
		B = N
		r = O
		Q = P
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	B = N
	r = O
	Q = P
	goto j
L:
	ab = es
	ac = 0
	ad = b
	ae = n
	K = d
	af = 56
	goto c
v:
	es = 0
	goto L
aI:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto a0
	}
	e0 = m.G20
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_GivenExceptionMatches(m, b2, e1)
	a = m.M
	if e2 == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a0:
	b3 = Fn8383(m, bd)
	a = m.M
	if b3 == 0 {
		goto v
	}
	o = b3
	goto J
aJ:
	e6 = m.Env.PyObject_GetAttr(m, o, b4)
	a = m.M
	i = e6
	goto aK
r:
	ab = bE
	ac = 0
	ad = b
	ae = y
	K = d
	af = 57
	goto c
b:
	ab = aw
	ac = c
	ad = b
	ae = y
	K = d
	af = ax
	goto c
T:
	aw = bi
	ax = 58
	goto b
U:
	bB = 0
	aR = bB
	aS = bB
	aT = C
	aU = 58
	aV = bB
	goto aW
a1:
	bC = aG
	bD = 60
	goto Q
d:
	ea = as
	eb = at
	ec = au
	ed = av
	goto aV
V:
	as = d6
	at = d7
	au = 0
	av = d8
	goto d
a2:
	bC = aL
	bD = 64
	goto Q
W:
	d5 = 0
	W = f
	X = d5
	F = e
	Y = d5
	Z = d4
	aa = c
	goto k
X:
	d4 = 65
	goto W
e:
	d2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if d2 <= 1073741823 {
		goto a3
	}
	aW = V
	aX = c
	aY = d
	aZ = b
	a0 = y
	goto aZ
Y:
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
	V = d0
	goto e
a4:
	fL = m.G11
	if aF == fL {
		goto a5
	}
	fM = m.G13
	if aF != fM {
		goto a6
	}
a5:
	dg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dg {
		dh = 0
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = dg + 1
	dh = 0
a7:
	e = s
	dj = 0
	bs = dh
a8:
	k = 0
	w = dj
w:
	if bs != 0 {
		goto a9
	}
	fO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fP = m.G11
	dk = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fO != fP {
		goto ba
	}
	if dk <= w {
		goto l
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(fQ+w<<2)))
	dl = *(*int32)(unsafe.Add(a, uint32(bt)))
	if dl < 1073741824 {
		dn = dl
		bv = bt
		goto Z
	}
	bw = bt
aa:
	f = bw
	aM = w + 1
bb:
	if k == 0 {
		goto x
	}
	ds = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ds {
		goto x
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dt
	if dt != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	du = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < du {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = du + 1
bc:
	dv = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[72])))
	bx = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[73])))
	fV = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, fU, bx, fV)
	a = m.M
	if ao == 0 {
		goto bd
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dw {
		x = ao
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dw + 1
	x = ao
ab:
	fZ = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[74])))
	f0 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(f0)+72))
	if dA == 0 {
		goto be
	}
	f1 = m.T0[dA].(func(*base.Module, int32, int32) int32)(m, x, dz)
	a = m.M
	l = f1
bf:
	aN = 65
	if l != 0 {
		goto bg
	}
	W = f
	X = x
	F = e
	Y = 0
	Z = aN
	aa = c
	goto k
aL:
	if 1073741823 < aD {
		goto v
	}
	de = aD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = de
	an = 0
	df = 56
	if de == an {
		en = an
		eo = o
		ep = an
		eq = n
		er = df
		goto aX
	}
	ab = an
	ac = an
	ad = b
	ae = n
	K = d
	af = df
	goto c
aO:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto bh
	}
	fb = m.G20
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = m.Env.PyErr_GivenExceptionMatches(m, cg, fc)
	a = m.M
	if fd == 0 {
		bE = aE
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bh:
	ch = Fn8383(m, bf)
	a = m.M
	if ch == 0 {
		bE = aE
		goto r
	}
	t = ch
	goto N
aP:
	bg = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ci {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = ci + 1
bi:
	cj = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cj {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cj + 1
bj:
	ck = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ck {
		goto ac
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cl
	if cl != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ac:
	T = bh
	ai = bg
	cm = b + 56
	cn = 2
	goto aQ
aR:
	cu = m.Env.PyErr_Occurred(m)
	a = m.M
	if cu == 0 {
		goto bk
	}
	fi = m.G20
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = m.Env.PyErr_GivenExceptionMatches(m, cu, fj)
	a = m.M
	if fk == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bk:
	cv = Fn8383(m, bj)
	a = m.M
	if cv == 0 {
		goto T
	}
	u = cv
	goto P
aS:
	fo = m.Env.PyObject_GetAttr(m, u, cw)
	a = m.M
	C = fo
	goto aT
aU:
	cy = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cy {
		goto ad
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cz
	if cz != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ad:
	cA = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[72])))
	bk = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[77])))
	fq = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, fp, bk, fq)
	a = m.M
	if ak == 0 {
		goto bl
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cB {
		U = ak
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cB + 1
	U = ak
ae:
	cE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cE {
		goto af
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cF
	if cF != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
af:
	cG = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cG {
		goto ag
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cH
	if cH != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ag:
	aF = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if C != U {
		goto a4
	}
	fu = m.G11
	if aF == fu {
		goto bm
	}
	fv = m.G13
	if aF != fv {
		goto bn
	}
bm:
	cI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cI {
		cJ = 0
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cI + 1
	cJ = 0
bo:
	g = s
	cL = 0
	bl = cJ
bp:
	j = 0
	v = cL
y:
	if bl != 0 {
		goto bq
	}
	fx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fy = m.G11
	cM = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fx != fy {
		goto br
	}
	if cM <= v {
		goto m
	}
	fz = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(fz+v<<2)))
	cN = *(*int32)(unsafe.Add(a, uint32(bm)))
	if cN < 1073741824 {
		cP = cN
		bo = bm
		goto ah
	}
	bp = bm
ai:
	h = bp
	aH = v + 1
bs:
	if j == 0 {
		goto z
	}
	cU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cU {
		goto z
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cV
	if cV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	cW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cW {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cW + 1
bt:
	fD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fE = m.G32
	if fD == fE {
		goto bu
	}
	z = 0
	aI = -2147483647
	D = c
	aJ = b + 60
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	p = Fn8376(m, D, aJ, aI)
	a = m.M
	if z == 0 {
		goto B
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c1 {
		goto B
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c2
	if c2 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
B:
	c3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c3 {
		goto aj
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = c4
	if c4 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aj:
	c5 = 61
	c6 = 0
	if p != 0 {
		goto bv
	}
	as = h
	at = g
	au = c6
	av = c5
	goto d
bl:
	cC = m.Env.PyErr_Occurred(m)
	a = m.M
	if cC == 0 {
		goto bw
	}
	fr = m.G20
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = m.Env.PyErr_GivenExceptionMatches(m, cC, fs)
	a = m.M
	if ft == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bw:
	cD = Fn8383(m, bk)
	a = m.M
	if cD == 0 {
		goto U
	}
	U = cD
	goto ae
bn:
	aG = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if aG == 0 {
		aw = 0
		ax = 60
		goto b
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(fw)+112))
	if cK == 0 {
		goto a1
	}
	g = aG
	cL = -1
	bl = cK
	goto bp
bx:
	as = h
	at = g
	au = c6
	av = 62
	goto d
m:
	cS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cS {
		V = j
		goto e
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cT
	if cT == 0 {
		d0 = j
		d1 = g
		goto Y
	}
	V = j
	goto e
bq:
	cQ = m.T0[bl].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if cQ != 0 {
		h = cQ
		aH = v
		goto bs
	}
	cR = m.Env.PyErr_Occurred(m)
	a = m.M
	if cR == 0 {
		goto m
	}
	fA = m.G15
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = Fn8398(m, cR, fB)
	a = m.M
	if fC != 0 {
		goto by
	}
	d6 = j
	d7 = g
	d8 = 60
	goto V
ah:
	*(*int32)(unsafe.Add(a, uint32(bo))) = cP + 1
	bp = bo
	goto ai
br:
	if cM <= v {
		goto m
	}
	bn = *(*int32)(unsafe.Add(a, uint32(g+16+v<<2)))
	cO = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cO {
		bp = bn
		goto ai
	}
	cP = cO
	bo = bn
	goto ah
by:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
bu:
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cX {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cX + 1
bz:
	cY = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cY {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = cY + 1
bA:
	bq = 2
	br = b + 56
	cZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cZ {
		z = am
		aI = bq
		D = al
		aJ = br
		goto A
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c0
	if c0 != 0 {
		z = am
		aI = bq
		D = al
		aJ = br
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	z = am
	aI = bq
	D = al
	aJ = br
	goto A
bv:
	fF = m.G26
	if p == fF {
		goto ak
	}
	fG = m.G14
	if p == fG {
		goto ak
	}
	fH = m.G5
	if p != fH {
		goto bB
	}
ak:
	fI = m.G26
	c9 = base.B2i32(p == fI)
bC:
	da = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < da {
		goto al
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = db
	if db != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
al:
	if c9 == 0 {
		j = h
		v = aH
		goto y
	}
	dc = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dc <= aK {
		goto am
	}
	if aK <= dc>>1 {
		goto am
	}
	dd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dd {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dd + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aK + 1
	fJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(fJ+aK<<2))) = h
	j = h
	v = aH
	goto y
bB:
	c7 = 0
	c8 = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if c7 <= c8 {
		c9 = c8
		goto bC
	}
	W = h
	X = 0
	F = g
	Y = p
	Z = c5
	aa = c7
	goto k
am:
	fK = m.Env.PyList_Append(m, d, h)
	a = m.M
	if fK != -1 {
		j = h
		v = aH
		goto y
	}
	goto bx
a6:
	aL = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if aL == 0 {
		aw = 0
		ax = 64
		goto b
	}
	fN = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	di = *(*int32)(unsafe.Add(a, uint32(fN)+112))
	if di == 0 {
		goto a2
	}
	e = aL
	dj = -1
	bs = di
	goto a8
bE:
	as = f
	at = e
	au = dS
	av = 66
	goto d
l:
	dq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dq {
		V = k
		goto e
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dr
	if dr != 0 {
		V = k
		goto e
	}
	d0 = k
	d1 = e
	goto Y
a9:
	do = m.T0[bs].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if do != 0 {
		f = do
		aM = w
		goto bb
	}
	dp = m.Env.PyErr_Occurred(m)
	a = m.M
	if dp == 0 {
		goto l
	}
	fR = m.G15
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = Fn8398(m, dp, fS)
	a = m.M
	if fT != 0 {
		goto bF
	}
	d6 = k
	d7 = e
	d8 = 64
	goto V
Z:
	*(*int32)(unsafe.Add(a, uint32(bv))) = dn + 1
	bw = bv
	goto aa
ba:
	if dk <= w {
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(e+16+w<<2)))
	dm = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dm {
		bw = bu
		goto aa
	}
	dn = dm
	bv = bu
	goto Z
bF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
bd:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx == 0 {
		goto bG
	}
	fW = m.G20
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = m.Env.PyErr_GivenExceptionMatches(m, dx, fX)
	a = m.M
	if fY == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bG:
	dy = Fn8383(m, bx)
	a = m.M
	if dy == 0 {
		goto X
	}
	x = dy
	goto ab
be:
	f2 = m.Env.PyObject_GetAttr(m, x, dz)
	a = m.M
	l = f2
	goto bf
bg:
	dB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dB {
		goto an
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dC
	if dC != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
an:
	dD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dD {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = dD + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	ap = m.Env.PyObject_VectorcallMethod(m, f4, b+56, int32(-2147483646), int32(0))
	a = m.M
	dE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dE {
		goto C
	}
	by = dE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = by
	if by != 0 {
		dG = by
		goto bI
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	dF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dF {
		goto C
	}
	dG = dF
bI:
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dH
	if dH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	if ap == 0 {
		d4 = aN
		goto W
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f6 = m.G32
	if f5 == f6 {
		goto bJ
	}
	A = 0
	aO = -2147483647
	E = c
	aP = b + 60
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	q = Fn8376(m, E, aP, aO)
	a = m.M
	if A == 0 {
		goto E
	}
	dM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dM {
		goto E
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dN
	if dN != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
E:
	dO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dO {
		goto ao
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dP
	if dP != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ao:
	dQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dQ {
		goto ap
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dR
	if dR != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ap:
	dS = 0
	if q != 0 {
		goto bK
	}
	as = f
	at = e
	au = dS
	av = aN
	goto d
bJ:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dI {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = dI + 1
bL:
	dJ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dJ {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dJ + 1
bM:
	bz = 2
	bA = b + 56
	dK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dK {
		A = ar
		aO = bz
		E = aq
		aP = bA
		goto D
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dL
	if dL != 0 {
		A = ar
		aO = bz
		E = aq
		aP = bA
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	A = ar
	aO = bz
	E = aq
	aP = bA
	goto D
bK:
	f7 = m.G26
	if q == f7 {
		goto aq
	}
	f8 = m.G14
	if q == f8 {
		goto aq
	}
	f9 = m.G5
	if q != f9 {
		goto bN
	}
aq:
	ga = m.G26
	dV = base.B2i32(q == ga)
bO:
	dW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dW {
		goto ar
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dX
	if dX != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ar:
	if dV == 0 {
		k = f
		w = aM
		goto w
	}
	dY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dY <= aQ {
		goto as
	}
	if aQ <= dY>>1 {
		goto as
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dZ {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dZ + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aQ + 1
	gb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(gb+aQ<<2))) = f
	k = f
	w = aM
	goto w
bN:
	dT = 0
	dU = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if dT <= dU {
		dV = dU
		goto bO
	}
	W = f
	X = 0
	F = e
	Y = q
	Z = aN
	aa = dT
	goto k
as:
	gc = m.Env.PyList_Append(m, d, f)
	a = m.M
	if gc != -1 {
		k = f
		w = aM
		goto w
	}
	goto bE
a3:
	d3 = d2 + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = d3
	bF = V
	bG = c
	bH = d
	bI = b
	bJ = y
	bK = d
	bL = d3
	goto aY
}
func Fn9048(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, K, s, L, N, O, j, P, Q, R, t, S, T, U, V, W int32
	var u, X, g, k, v, l, w, Y, x, y, z, h, Z, A, n, o int32
	var p, aa, ab, q, B, ac, r, ad, ae, af, C, ag, ah, ai, aj, ak int32
	var al, am, D, an, ao, ap, E, aq, ar, F, as, at, au, av, aw, ax int32
	var G, ay, az, aA, aB, aC, aD, aE, aF, i, aG, H, I, aH, aI, c int32
	var J, b int32
	var aJ, aK, d, e float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = m.G25
	if f != K {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = m.G25
	if s != L {
		goto j
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	N = m.G26
	if base.F64_ge(aK, aJ) == 0 {
		goto b
	}
	b = N
a:
	return b
d:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
	return c
f:
	aI = m.G14
	c = aI
	goto d
g:
	aH = m.G26
	if -1 < I {
		c = aH
		goto d
	}
	goto f
e:
	aG = m.G26
	if i == 0 {
		c = aG
		goto d
	}
	if g&2 != 0 {
		goto k
	}
	H = i
l:
	I = H
	goto g
b:
	aF = m.G14
	return aF
m:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = aD - aE
	goto e
c:
	aC = m.Env.PyObject_RichCompare(m, l0, l1, int32(5))
	a = m.M
	b = aC
	goto a
i:
	V = m.G27
	if f != V {
		goto n
	}
	W = m.G26
	if l0 == l1 {
		b = W
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G27
	if u != X {
		goto o
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g != k {
		goto p
	}
	h = int32(uint32(g) >> 3)
q:
	Z = m.G26
	if h == 0 {
		c = Z
		goto d
	}
	if h == 1 {
		goto m
	}
	A = h<<2 + 8
	n = l0 + A
	o = l1 + A
	p = h
r:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	q = aa - ab
	if uint32(p) < 2 {
		i = q
		goto e
	}
	B = -4
	if q == 0 {
		n = n + B
		o = o + B
		p = p + -1
		goto r
	}
	i = q
	goto e
j:
	O = m.G27
	if s != O {
		goto c
	}
	d = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(j) {
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = m.G26
	if base.F64_ge(d, base.F64_convert_i32_s(P*(1-j&3))) == 0 {
		goto b
	}
	b = Q
	goto a
s:
	if uint64(base.I64_reinterpret_f64(d)<<1) < 18437736874454810624 {
		goto t
	}
	R = m.G26
	if base.F64_ge(d, float64(0)) == 0 {
		goto b
	}
	b = R
	goto a
t:
	t = j & 3
	if base.F64_ge(d, float64(0)) == 0 {
		goto u
	}
	S = m.G26
	if 1 < uint32(t) {
		b = S
		goto a
	}
	if base.F64_lt(d, float64(1.073741824e+09)) != 0 {
		goto b
	}
v:
	U = m.Env.PyObject_RichCompare(m, l0, l1, int32(5))
	a = m.M
	return U
u:
	if t == 0 {
		goto b
	}
	T = m.G26
	if base.F64_gt(d, float64(-1.073741824e+09)) != 0 {
		b = T
		goto a
	}
	goto v
n:
	aj = m.G33
	if f != aj {
		goto w
	}
	ak = m.G26
	if l0 == l1 {
		b = ak
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = m.G33
	if al != am {
		goto c
	}
	D = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if D != -1 {
		goto h
	}
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto h
	}
	return 0
o:
	ac = m.G25
	if u != ac {
		goto c
	}
	e = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(r) {
		goto x
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ae = m.G26
	if base.F64_le(e, base.F64_convert_i32_s(ad*(1-r&3))) != 0 {
		b = ae
		goto a
	}
	goto b
p:
	v = 3
	l = g & v
	w = k & v
	if uint32(w) < uint32(l) {
		goto f
	}
	Y = m.G26
	if uint32(l) < uint32(w) {
		c = Y
		goto d
	}
	x = 3
	y = int32(uint32(g) >> (uint(x) % 32))
	z = (y - int32(uint32(k)>>(uint(x)%32))) * (1 - l)
	if z != 0 {
		I = z
		goto g
	}
	h = y
	goto q
x:
	if uint64(base.I64_reinterpret_f64(e)<<1) < 18437736874454810624 {
		goto y
	}
	af = m.G26
	if base.F64_le(e, float64(0)) == 0 {
		goto b
	}
	b = af
	goto a
y:
	C = r & 3
	if base.F64_ge(e, float64(0)) == 0 {
		goto z
	}
	if 1 < uint32(C) {
		goto b
	}
	ag = m.G26
	if base.F64_lt(e, float64(1.073741824e+09)) != 0 {
		b = ag
		goto a
	}
A:
	ai = m.Env.PyObject_RichCompare(m, l0, l1, int32(5))
	a = m.M
	return ai
z:
	ah = m.G26
	if C == 0 {
		b = ah
		goto a
	}
	if base.F64_gt(e, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto A
w:
	aq = m.G42
	if f != aq {
		goto B
	}
	ar = m.G26
	if l0 == l1 {
		b = ar
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = m.G42
	if F != as {
		goto C
	}
	at = Fn9050(m, l0, l1)
	a = m.M
	return at
h:
	ao = m.G14
	ap = m.G26
	if -1 < D {
		goto D
	}
	E = ao
E:
	return E
D:
	E = ap
	goto E
B:
	aw = m.G38
	if f != aw {
		goto c
	}
	ax = m.G26
	if l0 == l1 {
		b = ax
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = m.G38
	if G != ay {
		goto F
	}
	az = Fn9052(m, l0, l1)
	a = m.M
	return az
C:
	au = m.G38
	if F != au {
		goto c
	}
	av = Fn9051(m, l0, l1)
	a = m.M
	return av
F:
	aA = m.G42
	if G != aA {
		goto c
	}
	aB = Fn9053(m, l0, l1)
	a = m.M
	return aB
k:
	H = 0 - i
	goto l
}
func Fn9096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bz, d6, b, bA, aV, aW, bB, aX, bC, aY, bD, aZ, d7, d8, d9, ea int32
	var bE, eb, ec, ed, a0, ee, a1, bF, bG, a2, bH, a3, bI, ef, bJ, eg int32
	var eh, aa, ei, bK, bL, ej, ek, el, c, v, a4, em, bM, en, bN, eo int32
	var bO, ep, eq, w, bP, bQ, er, a5, es, et, eu, ev, O, al, am, bR int32
	var bS, an, ew, a6, x, ex, bT, a7, bU, a8, bV, ey, P, Q, R, ez int32
	var bW, eA, bX, eB, eC, d, eD, eE, eF, bY, bZ, b0, b1, b2, b3, b4 int32
	var eG, b5, eH, b6, eI, a9, b7, ba, eJ, b8, eK, eL, y, ao, eM, ap int32
	var eN, eO, eP, b9, g, ca, cb, eQ, cc, eR, cd, eS, eT, z, eU, aq int32
	var eV, eW, eX, ce, j, cf, cg, bb, eY, eZ, e0, ch, e1, e2, ci, cj int32
	var ck, cl, cm, ar, cn, co, cp, cq, bc, e3, e4, S, bd, e5, cr, cs int32
	var ct, e6, A, be, bf, as, cu, e7, bg, e8, ab, cv, cw, e9, fa, fb int32
	var cx, bh, ac, fc, fd, e, cy, cz, cA, cB, bi, cC, cD, bj, bk, bl int32
	var cE, fe, bm, ff, ad, cF, cG, cH, fg, fh, fi, cI, at, cJ, fj, ae int32
	var bn, cK, cL, fk, fl, cM, k, cN, cO, cP, cQ, au, fm, bo, B, fn int32
	var cR, bp, cS, bq, cT, fo, T, U, V, fp, cU, fq, cV, fr, fs, C int32
	var ft, cW, cX, cY, cZ, c0, c1, c2, c3, c4, f, c5, c6, av, fu, fv int32
	var fw, br, c7, bs, fx, c8, fy, fz, D, aw, fA, ax, fB, fC, fD, c9 int32
	var h, da, db, fE, dc, fF, dd, fG, fH, E, fI, ay, fJ, fK, fL, de int32
	var l, df, dg, bt, fM, fN, fO, dh, fP, fQ, di, dj, dk, dl, dm, az int32
	var dn, do, dp, dq, bu, fR, fS, W, bv, fT, dr, ds, dt, du, aA, bw int32
	var aB, aC, aD, aE, dv, dw, dx, dy, aF, bx, aG, aH, aI, aJ, F, G int32
	var H, I, J, aK, dz, dA, n, o, p, q, r, s, aL, dB, dC, X int32
	var Y, Z, af, t, u, aM, dD, dE, aN, dF, dG, dH, dI, dJ, dK, dL int32
	var by, ag, ah, ai, aj, dM, dN, K, L, N, dO, dP, dQ, dR, i, aO int32
	var dS, dT, aP, dU, dV, aQ, dW, dX, dY, aR, fU, fV, fW, aS, dZ, d0 int32
	var aT, d1, d2, aU, d3, d4, d5, ak int32
	var fX, fY int64
	_, _, _ = ei, el, fW
	bz = 0
	d6 = m.G0
	b = d6 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bA = m.G1
	fX = *(*int64)(unsafe.Add(a, uint32(bA)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(bA)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fY
	if l3 == bz {
		goto F
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aV < 0 {
		goto m
	}
	if aV == 0 {
		goto F
	}
	switch l2 {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto an
	default:
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 86805
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa + 29034
	ei = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ap
	}
	bK = aa + 7696
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bK
	if l2 < 2 {
		goto ar
	}
	bL = 3
as:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bL
	ej = m.G16
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_Format(m, ek, aa+105968, b)
	a = m.M
d:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aT == 0 {
		goto n
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < d1 {
		goto n
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = d2
	if d2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
n:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aU == 0 {
		goto o
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < d3 {
		goto o
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = d4
	if d4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
o:
	d5 = m.G1
	Fn8790(m, d5+86646, 1153, d5+1770)
	a = m.M
	ak = 0
e:
	m.G0 = b + 128
	return ak
m:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aS == 0 {
		goto d
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dZ {
		goto d
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = d0
	if d0 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	goto d
J:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = dY
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aR + 86805
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aR + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aR + 29034
	fU = m.G16
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = m.Env.PyErr_Format(m, fV, aR+105968, b+32)
	a = m.M
	goto m
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a4
	em = m.G5
	if v != em {
		goto at
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bM {
		i = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bM + 1
	i = c
c:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aO == 0 {
		goto p
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dS {
		goto p
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dT
	if dT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
p:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aP == 0 {
		goto q
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dU {
		goto q
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dV
	if dV != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
q:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aQ == 0 {
		ak = i
		goto e
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dW {
		ak = i
		goto e
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dX
	if dX != 0 {
		ak = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	ak = i
	goto e
F:
	switch l2 + -2 {
	case 0:
		bG = 1
		goto K
	case 1:
		goto au
	default:
		goto ao
	}
G:
	aZ = 0
	d7 = m.G1
	d8 = Fn8950(m, l3, l1+l2<<2, b+80, aZ, b+56, l2, aV, d7+86805, aZ)
	a = m.M
	if d8 < aZ {
		goto m
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if d9 != 0 {
		goto av
	}
	ea = m.G5
	bE = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < bE {
		goto aw
	}
	eb = m.G5
	*(*int32)(unsafe.Add(a, uint32(eb))) = bE + 1
aw:
	ec = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ec
av:
	if 1 < uint32(l2) {
		goto b
	}
	ed = *(*int32)(unsafe.Add(a, uint32(b+56+l2<<2)))
	if ed == 0 {
		dY = l2
		goto J
	}
	a0 = l2 + 1
	if a0 == 2 {
		goto b
	}
	ee = *(*int32)(unsafe.Add(a, uint32(b+56+a0<<2)))
	if ee == 0 {
		dY = a0
		goto J
	}
	goto b
H:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	bD = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bD {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bD + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aY
	goto G
I:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bC {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bC + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aX
	goto H
an:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bB {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bB + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	goto I
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bH {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bH + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bI {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bI + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a3
	if bG == 0 {
		goto b
	}
	ef = m.G5
	bJ = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < bJ {
		goto aC
	}
	eg = m.G5
	*(*int32)(unsafe.Add(a, uint32(eg))) = bJ + 1
aC:
	eh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eh
	goto b
au:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bF {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bF + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1
	bG = 0
	goto K
ap:
	bK = aa + 8377
	goto aq
ar:
	bL = 2
	goto as
at:
	en = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[80])))
	eo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(eo)+72))
	if bO == 0 {
		goto aE
	}
	ep = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, c, bN)
	a = m.M
	w = ep
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = w
	if w != 0 {
		goto aG
	}
	be = 0
	bf = 1156
L:
	as = 0
	n = be
	o = as
	p = as
	q = bf
	r = as
	s = as
f:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aL == 0 {
		X = n
		Y = o
		Z = p
		af = q
		t = r
		u = s
		goto g
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dB {
		X = n
		Y = o
		Z = p
		af = q
		t = r
		u = s
		goto g
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dC
	if dC != 0 {
		X = n
		Y = o
		Z = p
		af = q
		t = r
		u = s
		goto g
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	X = n
	Y = o
	Z = p
	af = q
	t = r
	u = s
g:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aM == 0 {
		goto r
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dD {
		goto r
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dE
	if dE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
r:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aN == 0 {
		goto s
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dF {
		goto s
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dG
	if dG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
s:
	if t == 0 {
		goto t
	}
	dH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dH {
		goto t
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dI
	if dI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	if u == 0 {
		goto u
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dJ {
		goto u
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dK
	if dK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	dL = m.G1
	Fn8790(m, dL+86646, af, dL+1770)
	a = m.M
	by = 0
	if X == by {
		K = by
		L = Y
		N = Z
		goto v
	}
	ag = X
	ah = by
	ai = Y
	aj = Z
M:
	dM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dM {
		K = ah
		L = ai
		N = aj
		goto v
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dN
	if dN != 0 {
		K = ah
		L = ai
		N = aj
		goto v
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	K = ah
	L = ai
	N = aj
v:
	if N == 0 {
		goto w
	}
	dO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dO {
		goto w
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dP
	if dP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
w:
	if L == 0 {
		i = K
		goto c
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dQ {
		i = K
		goto c
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dR
	if dR != 0 {
		i = K
		goto c
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	i = K
	goto c
aE:
	eq = m.Env.PyObject_GetAttr(m, c, bN)
	a = m.M
	w = eq
	goto aF
h:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aK == 0 {
		n = d
		o = F
		p = G
		q = H
		r = I
		s = J
		goto f
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dz {
		n = d
		o = F
		p = G
		q = H
		r = I
		s = J
		goto f
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dA
	if dA != 0 {
		n = d
		o = F
		p = G
		q = H
		r = I
		s = J
		goto f
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	n = d
	o = F
	p = G
	q = H
	r = I
	s = J
	goto f
i:
	Fn8781(m, an, Q, P, R)
	a = m.M
	F = 0
	G = aG
	H = aH
	I = aI
	J = aJ
	goto h
j:
	bx = 0
	aG = bx
	aH = aF
	aI = bx
	aJ = bx
	goto i
x:
	dy = 0
	aG = dy
	aH = 1164
	aI = g
	aJ = dy
	goto i
aH:
	cu = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[81])))
	bg = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[82])))
	e8 = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, e7, bg, e8)
	a = m.M
	if ab == 0 {
		goto aI
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cv {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cv + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ab
	ac = ab
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	fc = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	e = m.Env.PyObject_VectorcallMethod(m, fd, b+80, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	cy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cy {
		goto N
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cz
	if cz != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	cA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cA {
		goto O
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cB
	if cB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
O:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bi
	cC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cC {
		goto P
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cD
	if cD != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	if e != 0 {
		goto aL
	}
	bj = 1167
	bk = bi
Q:
	bl = 0
	F = bl
	G = bl
	H = bj
	I = bk
	J = bl
	goto h
aG:
	bP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bP {
		goto R
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bQ
	if bQ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
R:
	er = m.G5
	if w != er {
		goto aM
	}
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a5
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = et
	eu = m.G16
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	O = Fn8778(m, ev, b+84, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = O
	if O != 0 {
		goto aN
	}
	al = 0
	X = al
	Y = al
	Z = al
	af = 1157
	t = a5
	u = al
	goto g
aM:
	an = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ew = *(*int32)(unsafe.Add(a, uint32(an)+92))
	a6 = ew
aO:
	x = *(*int32)(unsafe.Add(a, uint32(a6)))
	if x == 0 {
		goto aP
	}
	ex = m.G5
	if x != ex {
		goto aQ
	}
aP:
	bT = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	if bT != 0 {
		a6 = bT
		goto aO
	}
	a7 = 0
	P = a7
	Q = a7
	R = a7
aR:
	ez = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[85])))
	eA = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(eA)+72))
	if bX == 0 {
		goto aS
	}
	eB = m.T0[bX].(func(*base.Module, int32, int32) int32)(m, v, bW)
	a = m.M
	d = eB
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if d != 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	eD = m.G4
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = Fn8780(m, an, eE)
	a = m.M
	if eF != 0 {
		goto aV
	}
	aF = 1160
	goto j
aN:
	am = 0
	Fn8823(m, O, am, am, am)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bR {
		goto S
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bS
	if bS != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	be = am
	bf = 1157
	goto L
aQ:
	bU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bU {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bU + 1
aW:
	a8 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bV {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bV + 1
aX:
	ey = m.Env.PyException_GetTraceback(m, x)
	a = m.M
	P = x
	Q = a8
	R = ey
	goto aR
aS:
	eC = m.Env.PyObject_GetAttr(m, v, bW)
	a = m.M
	d = eC
	goto aT
T:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = A
	if A != 0 {
		goto aH
	}
	be = d
	bf = 1167
	goto L
aY:
	e6 = m.Env.PyObject_GetAttr(m, c, b5)
	a = m.M
	A = e6
	goto T
aV:
	a9 = m.G1
	Fn8790(m, a9+86646, 1160, a9+1770)
	a = m.M
	Fn9001(m, an, b+124, b+120, b+116)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[86])))
	ba = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(eJ)+72))
	if b8 == 0 {
		goto aZ
	}
	eK = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, ba, b7)
	a = m.M
	y = eK
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	ao = 1163
	if y == 0 {
		aF = ao
		goto j
	}
	eM = m.G1
	ap = m.Env.PyObject_Repr(m, y)
	a = m.M
	if ap == 0 {
		aF = ao
		goto j
	}
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[87])))
	eO = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	eP = m.G33
	if eO == eP {
		g = ap
		goto a1
	}
	b9 = Fn9012(m, ap, eN)
	a = m.M
	if b9 == 0 {
		aF = ao
		goto j
	}
	g = b9
a1:
	ca = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ca {
		goto U
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cb
	if cb != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
U:
	eQ = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[80])))
	eR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(eR)+72))
	if cd == 0 {
		goto a2
	}
	eS = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, c, cc)
	a = m.M
	z = eS
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = z
	if z == 0 {
		goto x
	}
	eU = m.G1
	aq = m.Env.PyObject_Repr(m, z)
	a = m.M
	if aq == 0 {
		goto x
	}
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[87])))
	eW = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	eX = m.G33
	if eW == eX {
		j = aq
		goto a4
	}
	ce = Fn9012(m, aq, eV)
	a = m.M
	if ce == 0 {
		goto x
	}
	j = ce
a4:
	cf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cf {
		goto V
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cg
	if cg != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
V:
	bb = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	ch = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	e1 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	e2 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cj = 25
	ck = 31
	cl = 2
	cm = 7
	ar = Fn9004(m, b+80, 5, e1+e2+56, ci<<(uint(cj)%32)>>(uint(ck)%32)+int32(uint32(ci)>>(uint(cl)%32))&cm|(ch<<(uint(cj)%32)>>(uint(ck)%32)+int32(uint32(ch)>>(uint(cl)%32))&cm))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ar
	if ar != 0 {
		goto a5
	}
	aG = 0
	aH = ao
	aI = g
	aJ = j
	goto i
aU:
	if Q == 0 {
		goto y
	}
	bY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bY {
		goto y
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bZ
	if bZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
y:
	if P == 0 {
		goto z
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b0 {
		goto z
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b1
	if b1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
z:
	if R == 0 {
		goto A
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b2 {
		goto A
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b3
	if b3 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b4 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b4 + 1
a6:
	eG = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[80])))
	eH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(eH)+72))
	if b6 == 0 {
		goto aY
	}
	eI = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, c, b5)
	a = m.M
	A = eI
	goto T
aZ:
	eL = m.Env.PyObject_GetAttr(m, ba, b7)
	a = m.M
	y = eL
	goto a0
a2:
	eT = m.Env.PyObject_GetAttr(m, c, cc)
	a = m.M
	z = eT
	goto a3
a5:
	cn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cn {
		goto W
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = co
	if co != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
W:
	cp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cp {
		goto X
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cq
	if cq != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	e3 = m.G16
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	S = Fn8778(m, e4, b+76, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = S
	if S == bc {
		ct = bc
		goto a7
	}
	bd = 0
	e5 = m.G5
	Fn8823(m, S, bd, bd, e5)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cr {
		goto Y
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cs
	if cs != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	ct = bd
a7:
	aG = ar
	aH = 1166
	aI = ct
	aJ = 0
	goto i
aL:
	cE = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[81])))
	bm = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[82])))
	ff = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, fe, bm, ff)
	a = m.M
	if ad == 0 {
		goto a8
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if cF < 1073741824 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if e == ad {
		goto B
	}
	f = e
a:
	c5 = 0
	c6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if c6 <= 1073741823 {
		goto ba
	}
	ag = d
	ah = f
	ai = f
	aj = c5
	goto M
aI:
	cw = m.Env.PyErr_Occurred(m)
	a = m.M
	if cw == 0 {
		goto Z
	}
	e9 = m.G20
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = m.Env.PyErr_GivenExceptionMatches(m, cw, fa)
	a = m.M
	if fb != 0 {
		goto bb
	}
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cx
	bj = 1167
	bk = cx
	goto Q
Z:
	bh = Fn8788(m, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bh
	if bh != 0 {
		ac = bh
		goto aK
	}
	bj = 1167
	bk = 0
	goto Q
bb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
aa:
	dx = 0
	F = e
	G = dx
	H = dv
	I = dw
	J = dx
	goto h
k:
	Fn8781(m, au, U, T, V)
	a = m.M
	F = k
	G = aB
	H = aC
	I = aD
	J = aE
	goto h
l:
	bw = 0
	aB = bw
	aC = aA
	aD = bw
	aE = bw
	goto k
C:
	du = 0
	aB = du
	aC = 1175
	aD = du
	aE = h
	goto k
ba:
	*(*int32)(unsafe.Add(a, uint32(f))) = c6 + 1
	ag = d
	ah = f
	ai = f
	aj = c5
	goto M
ab:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = av
	Fn8749(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = av
	fu = m.G16
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = Fn8780(m, au, fv)
	a = m.M
	if fw != 0 {
		goto bc
	}
	aA = 1171
	goto l
B:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	cL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cL {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cL + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	fk = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	cM = 0
	k = m.Env.PyObject_VectorcallMethod(m, fl, b+80, int32(-2147483646), cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cN {
		goto ac
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cO
	if cO != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	if k != 0 {
		goto be
	}
	dv = 1169
	dw = cM
	goto aa
ad:
	if 1073741823 < bn {
		goto ae
	}
	cK = bn + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cK
	if cK != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if e == ae {
		goto B
	}
	f = e
	goto a
a8:
	cH = m.Env.PyErr_Occurred(m)
	a = m.M
	if cH == 0 {
		goto af
	}
	fg = m.G20
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = m.Env.PyErr_GivenExceptionMatches(m, cH, fh)
	a = m.M
	if fi != 0 {
		goto bf
	}
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cI
	cJ = cI
bg:
	dv = 1168
	dw = cJ
	goto aa
a9:
	cG = cF + 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cG
	ae = ad
	bn = cG
	goto ad
bh:
	fj = *(*int32)(unsafe.Add(a, uint32(at)))
	ae = at
	bn = fj
	goto ad
af:
	at = Fn8788(m, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = at
	if at != 0 {
		goto bh
	}
	cJ = bi
	goto bg
bf:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto af
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if e == ae {
		goto B
	}
	f = e
	goto a
be:
	cP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cP {
		goto ag
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cQ
	if cQ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ag:
	au = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fm = *(*int32)(unsafe.Add(a, uint32(au)+92))
	bo = fm
bi:
	B = *(*int32)(unsafe.Add(a, uint32(bo)))
	if B == 0 {
		goto bj
	}
	fn = m.G5
	if B != fn {
		goto bk
	}
bj:
	cR = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	if cR != 0 {
		bo = cR
		goto bi
	}
	bp = 0
	T = bp
	U = bp
	V = bp
bl:
	fp = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[80])))
	fq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(fq)+72))
	if cV == 0 {
		goto bm
	}
	fr = m.T0[cV].(func(*base.Module, int32, int32) int32)(m, c, cU)
	a = m.M
	C = fr
bn:
	if C == 0 {
		goto ab
	}
	ft = m.Env.PyObject_SetItem(m, d, C, k)
	a = m.M
	if ft < 0 {
		goto ab
	}
	cW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cW {
		goto ah
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cX
	if cX != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ah:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cY
	if U == cY {
		goto D
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cZ {
		goto D
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = c0
	if c0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
D:
	if T == 0 {
		goto E
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c1 {
		goto E
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c2
	if c2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
E:
	if V == 0 {
		f = k
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c3 {
		f = k
		goto a
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = c4
	if c4 != 0 {
		f = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	f = k
	goto a
bk:
	cS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cS {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cS + 1
bo:
	bq = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cT {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cT + 1
bp:
	fo = m.Env.PyException_GetTraceback(m, B)
	a = m.M
	T = B
	U = bq
	V = fo
	goto bl
bm:
	fs = m.Env.PyObject_GetAttr(m, c, cU)
	a = m.M
	C = fs
	goto bn
bc:
	br = m.G1
	Fn8790(m, br+86646, 1171, br+1770)
	a = m.M
	Fn9001(m, au, b+116, b+112, b+124)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[86])))
	bs = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(fx)+72))
	if c8 == 0 {
		goto bq
	}
	fy = m.T0[c8].(func(*base.Module, int32, int32) int32)(m, bs, c7)
	a = m.M
	D = fy
br:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	aw = 1174
	if D == 0 {
		aA = aw
		goto l
	}
	fA = m.G1
	ax = m.Env.PyObject_Repr(m, D)
	a = m.M
	if ax == 0 {
		aA = aw
		goto l
	}
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[87])))
	fC = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	fD = m.G33
	if fC == fD {
		h = ax
		goto bs
	}
	c9 = Fn9012(m, ax, fB)
	a = m.M
	if c9 == 0 {
		aA = aw
		goto l
	}
	h = c9
bs:
	da = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < da {
		goto ai
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = db
	if db != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ai:
	fE = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[80])))
	fF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(fF)+72))
	if dd == 0 {
		goto bt
	}
	fG = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, c, dc)
	a = m.M
	E = fG
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = E
	if E == 0 {
		goto C
	}
	fI = m.G1
	ay = m.Env.PyObject_Repr(m, E)
	a = m.M
	if ay == 0 {
		goto C
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[87])))
	fK = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	fL = m.G33
	if fK == fL {
		l = ay
		goto bv
	}
	de = Fn9012(m, ay, fJ)
	a = m.M
	if de == 0 {
		goto C
	}
	l = de
bv:
	df = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < df {
		goto aj
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dg
	if dg != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aj:
	bt = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fO
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	dh = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	fP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	fQ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	di = *(*int32)(unsafe.Add(a, uint32(l)+16))
	dj = 25
	dk = 31
	dl = 2
	dm = 7
	az = Fn9004(m, b+80, 5, fP+fQ+93, di<<(uint(dj)%32)>>(uint(dk)%32)+int32(uint32(di)>>(uint(dl)%32))&dm|(dh<<(uint(dj)%32)>>(uint(dk)%32)+int32(uint32(dh)>>(uint(dl)%32))&dm))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = az
	if az != 0 {
		goto bw
	}
	aB = 0
	aC = aw
	aD = l
	aE = h
	goto k
bq:
	fz = m.Env.PyObject_GetAttr(m, bs, c7)
	a = m.M
	D = fz
	goto br
bt:
	fH = m.Env.PyObject_GetAttr(m, c, dc)
	a = m.M
	E = fH
	goto bu
bw:
	dn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dn {
		goto ak
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = do
	if do != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ak:
	dp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dp {
		goto al
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dq
	if dq != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = az
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bu
	fR = m.G16
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	W = Fn8778(m, fS, b+76, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = W
	if W == bu {
		dt = bu
		goto bx
	}
	bv = 0
	fT = m.G5
	Fn8823(m, W, bv, bv, fT)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dr {
		goto am
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ds
	if ds != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	dt = bv
bx:
	aB = az
	aC = 1177
	aD = dt
	aE = 0
	goto k
}
func Fn12083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dP, b, ba, dQ, aa, bb, aB, bc, aC, bd, dR, dS, aD, be, aE, bf int32
	var ab, dT, dU, dV, dW, dX, bg, aF, aG, bh, dY, bi, bj, aH, z, A int32
	var dZ, d0, d1, d2, bk, aI, c, B, d3, d4, d5, d6, bl, bm, bn, aJ int32
	var bo, d7, d8, o, d9, ea, aK, aL, bp, bq, br, bs, I, bt, bu, aM int32
	var eb, ec, C, bv, bw, ac, bx, by, bz, bA, ed, ee, bB, e, bC, bD int32
	var bE, ef, eg, g, aN, eh, aO, ei, bF, ej, ek, el, em, u, en, eo int32
	var ad, aP, bG, bH, bI, bJ, J, bK, aQ, bL, D, bM, bN, bO, bP, bQ int32
	var aR, bR, bS, K, ep, aS, v, eq, bT, aT, bU, aU, bV, er, aV, h int32
	var i, bW, bX, es, et, bY, eu, bZ, ev, ew, E, b0, b1, ae, aW, ex int32
	var ey, ez, b2, b3, eA, eB, w, b4, b5, b6, eC, eD, b7, L, b8, eE int32
	var b9, eF, ca, cb, aX, cc, af, cd, ce, cf, cg, ch, ci, eG, cj, eH int32
	var ck, eI, aY, cl, eJ, ag, x, p, eK, cm, eL, eM, eN, eO, eP, aZ int32
	var cn, a0, co, eQ, cp, a1, cq, eR, eS, a2, cr, F, cs, ct, eT, a3 int32
	var eU, N, cu, cv, eV, eW, eX, cw, d, eY, ah, ai, eZ, e0, e1, cx int32
	var f, e2, aj, e3, e4, e5, cy, q, e6, e7, cz, e8, e9, cA, cB, cC int32
	var cD, cE, O, cF, cG, cH, cI, fa, fb, a4, a5, cJ, cK, cL, cM, G int32
	var cN, P, cO, Q, cP, cQ, cR, cS, cT, cU, R, fc, cV, cW, ak, cX int32
	var j, k, l, S, al, cY, cZ, c0, c1, c2, c3, c4, n, a6, fd, c5 int32
	var c6, a7, c7, T, c8, a8, c9, U, V, da, db, dc, dd, am, de, df int32
	var dg, dh, di, dj, H, an, ao, fe, ff, ap, dk, dl, dm, dn, do, dp int32
	var a9, r, dq, aq, dr, ds, dt, du, dv, dw, y, W, X, ar, dx, dy int32
	var as, at, au, dz, dA, av, dB, dC, dD, s, t, dE, dF, aw, dG, dH int32
	var ax, dI, dJ, Y, ay, fg, fh, fi, az, dK, dL, aA, dM, dN, dO, Z int32
	var fj int64
	_, _, _ = dV, ff, fi
	dP = m.G0
	b = dP - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ba = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dQ
	fj = *(*int64)(unsafe.Add(a, uint32(ba)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fj
	if l3 == 0 {
		goto L
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto d
	}
	if aa == 0 {
		goto L
	}
	bb = l1 + l2<<2
	switch l2 {
	case 0:
		goto ao
	case 1:
		goto M
	case 2:
		goto ap
	default:
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 58140
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab + 29034
	dT = m.G16
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_Format(m, dU, ab+105968, b)
	a = m.M
e:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aA == 0 {
		goto n
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dM {
		goto n
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dN
	if dN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
n:
	dO = m.G1
	Fn11719(m, dO+58122, 1179, dO+1278)
	a = m.M
	Z = 0
f:
	m.G0 = b + 112
	return Z
d:
	az = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if az == 0 {
		goto e
	}
	dK = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dK {
		goto e
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dL
	if dL != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ay + 58140
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ay + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ay + 29034
	fg = m.G16
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = m.Env.PyErr_Format(m, fh, ay+105968, b+32)
	a = m.M
	goto d
ar:
	Y = z + 2
	goto b
as:
	Y = z + 3
	goto b
g:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	d3 = m.G26
	if c == d3 {
		goto N
	}
	d4 = m.G14
	if c == d4 {
		goto N
	}
	d5 = m.G5
	if c != d5 {
		goto at
	}
N:
	d6 = m.G26
	bn = base.B2i32(c == d6)
au:
	if bn != 0 {
		goto av
	}
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aJ
	bo = 1194
	d7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[96])))
	o = Fn11714(m, d8)
	a = m.M
	if o == aJ {
		W = aJ
		X = bo
		goto h
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ea = m.G32
	if d9 == ea {
		goto aw
	}
	I = o
	bt = -2147483647
	bu = b + 92
	aM = 0
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aM
	eb = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ec
	C = Fn11712(m, I, bu, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	Fn11678(m, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	bv = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bv {
		goto O
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bw
	if bw != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
O:
	if C != 0 {
		goto ay
	}
	W = 0
	X = bo
h:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ar == 0 {
		goto o
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dx {
		goto o
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dy
	if dy != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
o:
	as = W
	at = X
p:
	au = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if au == 0 {
		goto q
	}
	dz = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dz {
		goto q
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dA
	if dA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
q:
	av = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if av == 0 {
		goto r
	}
	dB = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dB {
		goto r
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dC
	if dC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
r:
	dD = m.G1
	Fn11719(m, dD+58122, at, dD+1278)
	a = m.M
	s = as
	t = 0
i:
	if s == 0 {
		goto s
	}
	dE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dE {
		goto s
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dF
	if dF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aw == 0 {
		goto t
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dG {
		goto t
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dH
	if dH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
t:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ax == 0 {
		Z = t
		goto f
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dI {
		Z = t
		goto f
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dJ
	if dJ != 0 {
		Z = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	Z = t
	goto f
P:
	bg = (2 - l2) & 3
	if bg == 0 {
		aH = l2
		goto az
	}
	aF = l2
	aG = b + 56 + l2<<2
	bh = bg
aA:
	dY = *(*int32)(unsafe.Add(a, uint32(aG)))
	if dY == 0 {
		Y = aF
		goto b
	}
	bi = aF + 1
	bj = bh + -1
	if bj != 0 {
		aF = bi
		aG = aG + 4
		bh = bj
		goto aA
	}
	aH = bi
az:
	if uint32(l2+1) < 3 {
		goto g
	}
	z = aH
	A = b + 56 + aH<<2
aB:
	dZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if dZ == 0 {
		Y = z
		goto b
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if d0 != 0 {
		goto aC
	}
	Y = z + 1
	goto b
ao:
	dW = m.G1
	dX = Fn11904(m, l3, bb, b+88, b+56, l2, aa, dW+58140)
	a = m.M
	if dX < 0 {
		goto d
	}
	goto P
L:
	if l2 != 2 {
		goto aq
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < be {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = be + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bf {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bf + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE
	goto g
M:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	bd = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bd {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bd + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aC
	dR = m.G1
	dS = Fn11904(m, l3, bb, b+88, b+56, l2, aa, dR+58140)
	a = m.M
	if dS < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto P
ap:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bc {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bc + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB
	goto M
aC:
	d1 = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if d1 == 0 {
		goto ar
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if d2 == 0 {
		goto as
	}
	bk = z + 4
	if bk != 2 {
		z = bk
		A = A + 16
		goto aB
	}
	goto g
at:
	bl = 0
	bm = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if bl <= bm {
		bn = bm
		goto au
	}
	W = bl
	X = 1193
	goto h
av:
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bz {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bz + 1
aH:
	bA = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	bB = 0
	e = m.Env.PyObject_VectorcallMethod(m, ee, b+88, int32(-2147483646), bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		goto Q
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bD
	if bD != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	if e != 0 {
		goto aI
	}
	W = bB
	X = 1196
	goto h
aw:
	aK = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bp {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bp + 1
aJ:
	bq = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bq {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bq + 1
aK:
	br = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < br {
		goto R
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bs
	if bs != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
R:
	I = aK
	bt = 2
	bu = b + 88
	aM = aL
	goto ax
ay:
	ac = 0
	Fn11753(m, C, ac, ac, ac)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bx {
		goto S
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = by
	if by != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	as = ac
	at = 1194
	goto p
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	bE = m.Env.PyObject_Size(m, e)
	a = m.M
	if bE == 4 {
		goto aL
	}
	if bE == -1 {
		as = e
		at = 1197
		goto p
	}
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[96])))
	g = Fn11714(m, eg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	aN = 1198
	if g == 0 {
		y = aN
		goto a
	}
	eh = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[100])))
	ei = m.G5
	if aO == ei {
		goto aM
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(bF)+84))
	ek = m.G33
	if bF == ek {
		goto T
	}
	if ej&268435456 == 0 {
		goto T
	}
aM:
	el = m.Env.PyNumber_Remainder(m, aO, c)
	a = m.M
	u = el
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	if u == 0 {
		y = aN
		goto a
	}
	en = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eo = m.G32
	if en == eo {
		goto aO
	}
	J = g
	bK = b + 92
	aQ = 0
	bL = -2147483647
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
	D = Fn11712(m, J, bK, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	Fn11678(m, aQ)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bM {
		goto U
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bN
	if bN != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bO {
		goto V
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bP
	if bP != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
V:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bQ
	if D == bQ {
		y = aN
		goto a
	}
	aR = 0
	Fn11753(m, D, aR, aR, aR)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bR {
		goto W
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bS
	if bS != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	as = e
	at = 1198
	goto p
a:
	W = e
	X = y
	goto h
aL:
	K = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ep = *(*int32)(unsafe.Add(a, uint32(K)+92))
	aS = ep
aQ:
	v = *(*int32)(unsafe.Add(a, uint32(aS)))
	if v == 0 {
		goto aR
	}
	eq = m.G5
	if v != eq {
		goto aS
	}
aR:
	bT = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if bT != 0 {
		aS = bT
		goto aQ
	}
	aT = 0
	aV = aT
	h = aT
	i = aT
aT:
	bW = m.G27
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < bX {
		goto aU
	}
	es = m.G27
	*(*int32)(unsafe.Add(a, uint32(es))) = bX + 1
aU:
	et = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[101])))
	eu = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(eu)+72))
	if bZ == 0 {
		goto aV
	}
	ev = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, aI, bY)
	a = m.M
	E = ev
aW:
	if E == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	b0 = b + 92
	b1 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[102])))
	aW = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[103])))
	if aW != ex {
		goto aX
	}
	b2 = 24
aY:
	b3 = *(*int32)(unsafe.Add(a, uint32(ae+b2)))
	if b3 == 0 {
		goto Y
	}
	eA = m.T0[b3].(func(*base.Module, int32, int32, int32, int32) int32)(m, ae, b0, -2147483646, 0)
	a = m.M
	w = eA
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	b4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b4 {
		goto Z
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b5
	if b5 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Z:
	if w == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	b6 = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[105])))
	b7 = m.G27
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b7
	L = m.Env.PyObject_VectorcallMethod(m, eD, b+88, int32(-2147483645), int32(0))
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < b8 {
		goto aa
	}
	eE = m.G27
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = b9
	if b9 != 0 {
		goto aa
	}
	eF = m.G27
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	ca = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ca {
		goto ab
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cb
	if cb != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ab:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aX
	if L == aX {
		goto j
	}
	cc = *(*int32)(unsafe.Add(a, uint32(K)+92))
	af = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = aV
	if af == 0 {
		goto u
	}
	cd = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cd {
		goto u
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ce
	if ce != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
u:
	if h == 0 {
		goto v
	}
	cf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cf {
		goto v
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cg
	if cg != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if i == 0 {
		s = e
		t = L
		goto i
	}
	ch = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ch {
		s = e
		t = L
		goto i
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ci
	if ci != 0 {
		s = e
		t = L
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	s = e
	t = L
	goto i
T:
	em = m.Env.PyUnicode_Format(m, aO, c)
	a = m.M
	u = em
	goto aN
aO:
	ad = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bG {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bG + 1
a0:
	bH = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bH {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bH + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ad
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bI {
		goto ac
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bJ
	if bJ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ac:
	J = ad
	bK = b + 88
	aQ = aP
	bL = 2
	goto aP
aS:
	bU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bU {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bU + 1
a2:
	aU = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bV {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bV + 1
a3:
	er = m.Env.PyException_GetTraceback(m, v)
	a = m.M
	aV = v
	h = aU
	i = er
	goto aT
aV:
	ew = m.Env.PyObject_GetAttr(m, aI, bY)
	a = m.M
	E = ew
	goto aW
j:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aY
	cl = *(*int32)(unsafe.Add(a, uint32(K)+88))
	eJ = m.G34
	ag = 1201
	if cl == aY {
		r = ag
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	p = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if x == p {
		goto w
	}
	eK = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(eK)+84))
	if cm&67108864 == 0 {
		goto a4
	}
	eL = Fn11916(m, x, p)
	a = m.M
	a2 = eL
ad:
	if a2 == 0 {
		r = ag
		goto k
	}
w:
	cr = m.G1
	Fn11719(m, cr+58122, 1201, cr+1278)
	a = m.M
	Fn11917(m, K, b+108, b+100, b+104)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cs = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cs {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = cs + 1
a5:
	ct = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[106])))
	a3 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[96])))
	eU = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, eT, a3, eU)
	a = m.M
	if N == 0 {
		goto a6
	}
	cu = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cu {
		d = N
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cu + 1
	d = N
ae:
	eY = m.G1
	ah = 0
	ai = m.Env.PyObject_Str(m, F)
	a = m.M
	if ai != 0 {
		goto a7
	}
	j = 0
	k = d
	l = ah
c:
	S = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = al
	if k == al {
		goto x
	}
	cY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cY {
		goto x
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cZ
	if cZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	if j == 0 {
		goto y
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c0 {
		goto y
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c1
	if c1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	if l == 0 {
		goto z
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c2 {
		goto z
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c3
	if c3 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	c4 = *(*int32)(unsafe.Add(a, uint32(S)+92))
	n = *(*int32)(unsafe.Add(a, uint32(c4)))
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(c4))) = a6
	if n == a6 {
		goto a8
	}
	fd = m.G5
	if n != fd {
		goto a9
	}
a8:
	if n == 0 {
		goto A
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c5 {
		goto A
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c6
	if c6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	c9 = 0
	U = c9
	V = c9
	da = a6
ba:
	Fn11917(m, S, b+84, b+80, b+76)
	a = m.M
	db = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < db {
		goto af
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dc
	if dc != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
af:
	dd = *(*int32)(unsafe.Add(a, uint32(S)+92))
	am = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = da
	if am == 0 {
		goto B
	}
	de = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < de {
		goto B
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = df
	if df != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
B:
	if V == 0 {
		goto C
	}
	dg = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dg {
		goto C
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dh
	if dh != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
C:
	if U == 0 {
		goto D
	}
	di = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < di {
		goto D
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dj
	if dj != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
D:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	an = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ao == 0 {
		goto ag
	}
	fe = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	if fe == H {
		goto ag
	}
	ff = m.Env.PyException_SetTraceback(m, ao, H)
	a = m.M
ag:
	ap = *(*int32)(unsafe.Add(a, uint32(S)+88))
	*(*int32)(unsafe.Add(a, uint32(S)+88)) = ao
	if ap == 0 {
		goto E
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dk {
		goto E
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dl
	if dl != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
E:
	if an == 0 {
		goto F
	}
	dm = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dm {
		goto F
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dn
	if dn != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
F:
	if H == 0 {
		goto G
	}
	do = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < do {
		goto G
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dp
	if dp != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
G:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a9
	r = 1203
k:
	dq = *(*int32)(unsafe.Add(a, uint32(K)+92))
	aq = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = aV
	if aq == 0 {
		goto H
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dr {
		goto H
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ds
	if ds != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
H:
	if h == 0 {
		goto I
	}
	dt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dt {
		goto I
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = du
	if du != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	if i == 0 {
		y = r
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dv {
		y = r
		goto a
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dw
	if dw != 0 {
		y = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	y = r
	goto a
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	eG = m.G27
	cj = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < cj {
		goto j
	}
	eH = m.G27
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = ck
	if ck != 0 {
		goto j
	}
	eI = m.G27
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
	goto j
Y:
	eB = m.Env.PyObject_VectorcallDict(m, ae, b0, int32(-2147483646), int32(0))
	a = m.M
	w = eB
	goto aZ
aX:
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+85)))
	if ey&8 == 0 {
		goto Y
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aW)+28))
	b2 = ez
	goto aY
a4:
	eM = *(*int32)(unsafe.Add(a, uint32(x)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+84))
	if -1 < eN {
		goto l
	}
	if -1 < cm {
		goto l
	}
	eO = *(*int32)(unsafe.Add(a, uint32(x)+84))
	if eO&1073741824 == 0 {
		goto l
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if eP&64 == 0 {
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(x)+172))
	if aZ == 0 {
		goto bb
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	if cn < 1 {
		r = ag
		goto k
	}
	a0 = aZ + 16
	co = cn
bc:
	eQ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if eQ == p {
		goto w
	}
	cp = co + -1
	if cp == 0 {
		r = ag
		goto k
	}
	a0 = a0 + 4
	co = cp
	goto bc
l:
	eS = m.Env.PyErr_GivenExceptionMatches(m, x, p)
	a = m.M
	a2 = eS
	goto ad
bb:
	a1 = x
bd:
	if a1 == 0 {
		goto be
	}
	cq = *(*int32)(unsafe.Add(a, uint32(a1)+128))
	if cq != p {
		a1 = cq
		goto bd
	}
	goto w
be:
	eR = m.G23
	a2 = base.B2i32(p == eR)
	goto ad
m:
	cX = 0
	j = ak
	k = cX
	l = cX
	goto c
J:
	ak = 0
	goto m
a6:
	cv = m.Env.PyErr_Occurred(m)
	a = m.M
	if cv == 0 {
		goto bf
	}
	eV = m.G20
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = m.Env.PyErr_GivenExceptionMatches(m, cv, eW)
	a = m.M
	if eX == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bf:
	cw = Fn11726(m, a3)
	a = m.M
	if cw == 0 {
		goto J
	}
	d = cw
	goto ae
a7:
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[107])))
	e0 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	e1 = m.G33
	if e0 == e1 {
		f = ai
		goto ah
	}
	cx = Fn11905(m, ai, eZ)
	a = m.M
	if cx != 0 {
		f = cx
		goto ah
	}
	j = 0
	k = d
	l = ah
	goto c
ah:
	e2 = m.G1
	aj = m.Env.PyObject_Repr(m, c)
	a = m.M
	if aj == 0 {
		j = f
		k = d
		l = ah
		goto c
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[107])))
	e4 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	e5 = m.G33
	if e4 == e5 {
		q = aj
		goto bg
	}
	cy = Fn11905(m, aj, e3)
	a = m.M
	if cy == 0 {
		j = f
		k = d
		l = ah
		goto c
	}
	q = cy
bg:
	e6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e7
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	cz = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = q
	e8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	e9 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cB = 25
	cC = 31
	cD = 2
	cE = 7
	O = Fn11948(m, b+88, 3, e8+e9+4, cA<<(uint(cB)%32)>>(uint(cC)%32)+int32(uint32(cA)>>(uint(cD)%32))&cE|(cz<<(uint(cB)%32)>>(uint(cC)%32)+int32(uint32(cz)>>(uint(cD)%32))&cE))
	a = m.M
	if O == 0 {
		j = f
		k = d
		l = q
		goto c
	}
	cF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cF {
		goto ai
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cG
	if cG != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ai:
	cH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cH {
		goto aj
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cI
	if cI != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aj:
	fa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fb = m.G32
	if fa == fb {
		goto bh
	}
	G = 0
	cN = -2147483647
	P = d
	cO = b + 72
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	Q = Fn11712(m, P, cO, cN)
	a = m.M
	if G == 0 {
		goto K
	}
	cP = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cP {
		goto K
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cQ
	if cQ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
K:
	cR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cR {
		goto ak
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cS
	if cS != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ak:
	cT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cT {
		goto al
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cU
	if cU != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
al:
	if Q == 0 {
		goto J
	}
	R = 0
	fc = m.G5
	Fn11753(m, Q, R, R, fc)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cV {
		ak = R
		goto m
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cW
	if cW != 0 {
		ak = R
		goto m
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	ak = R
	goto m
bh:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cJ {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cJ + 1
bj:
	cK = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < cK {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = cK + 1
bk:
	cL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cL {
		goto am
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cM
	if cM != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
am:
	G = a5
	cN = 2
	P = a4
	cO = b + 68
	goto bi
a9:
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < c7 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = c7 + 1
bl:
	T = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if T != 0 {
		goto bm
	}
	a8 = 0
an:
	U = a8
	V = a7
	da = n
	goto ba
bm:
	c8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c8 {
		a8 = T
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = c8 + 1
	a8 = T
	goto an
}
func Fn12126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bq, ev, b, ew, aW, aX, br, ex, ey, K, aC, ez, eA, eB, aD, bs int32
	var c, bt, eC, aY, eD, ae, bu, aE, eE, eF, eG, bv, bw, bx, eH, eI int32
	var eJ, by, L, bz, bA, bB, eK, bC, eL, bD, eM, eN, l, eO, eP, bE int32
	var bF, bG, eQ, aZ, aF, bH, bI, eR, a0, eS, af, bJ, bK, eT, eU, eV int32
	var bL, N, bM, bN, bO, bP, eW, bQ, eX, bR, eY, eZ, n, e0, e1, bS int32
	var bT, bU, e2, a1, aG, bV, bW, e3, bX, e4, bY, e5, e6, T, e7, e8 int32
	var bZ, b0, b1, b2, b3, a2, a3, a4, aH, b4, b5, e, b6, e9, fa, a5 int32
	var f, b7, b8, b9, fb, a6, fc, ca, fd, fe, ff, fg, d, cb, h, aI int32
	var fh, a7, cc, cd, ce, a8, cf, fi, cg, ch, ci, cj, a9, y, fj, ba int32
	var fk, ck, cl, fl, aJ, cm, bb, bc, aK, fm, aL, cn, bd, co, cp, fn int32
	var cq, cr, cs, G, fo, be, fp, bf, ct, cu, aM, cv, cw, cx, aN, fq int32
	var fr, g, cy, cz, cA, cB, fs, bg, ft, ag, cC, cD, fu, fv, fw, cE int32
	var O, cF, cG, cH, fx, fy, fz, i, cI, fA, cJ, fB, cK, fC, fD, j int32
	var cL, fE, cM, cN, cO, aO, fF, fG, cP, cQ, fH, fI, fJ, fK, fL, cR int32
	var fM, cS, fN, fO, r, fP, fQ, fR, fS, cT, cU, cV, cW, cX, fT, fU int32
	var fV, o, cY, fW, cZ, fX, c0, fY, fZ, P, bh, f0, aP, f1, f2, f3 int32
	var c1, H, c2, c3, f4, f5, c4, f6, f7, c5, c6, c7, c8, c9, aQ, da int32
	var db, dc, dd, de, df, k, dg, f8, bi, f9, ah, dh, di, ga, gb, gc int32
	var dj, Q, dk, dl, dm, dn, gd, ge, gf, p, do, gg, dp, gh, dq, gi int32
	var gj, q, dr, ds, gk, dt, du, dv, aR, gl, gm, dw, gn, gp, gq, gr int32
	var dx, R, gs, gt, I, dy, dz, dA, dB, gu, gv, dC, gw, gx, dD, dE int32
	var dF, dG, dH, bj, dI, dJ, dK, dL, bk, bl, bm, bn, bo, bp, S, gy int32
	var gz, J, dM, dN, dO, dP, gA, gB, dQ, gC, gD, dR, dS, dT, dU, dV int32
	var aS, dW, dX, dY, dZ, U, V, d0, d1, d2, d3, d4, d5, aT, d6, d7 int32
	var d8, d9, ea, eb, ec, z, A, x, B, C, D, E, F, ed, ee, W int32
	var X, Y, Z, aa, ab, ac, ef, eg, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, eh, ei, au, aU, s, t, u, v, w, ej, av, ad int32
	var aw, ax, ay, az, ek, el, em, en, eo, ep, eq, er, aV, es, et, eu int32
	var aA, aB int32
	var gE int64
	_, _ = eB, eG
	bq = 0
	ev = m.G0
	b = ev - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bq
	ew = m.G1
	gE = *(*int64)(unsafe.Add(a, uint32(ew)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gE
	if l3 == bq {
		goto y
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aW < 0 {
		goto d
	}
	if aW == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto ar
	default:
	}
as:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aE + 58055
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aE + 106588
	eE = m.G16
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = m.Env.PyErr_Format(m, eF, aE+105968, b)
	a = m.M
d:
	eu = m.G1
	Fn11719(m, eu+57990, 1861, eu+1278)
	a = m.M
	aA = b
	aB = 0
g:
	m.G0 = aA + 80
	return aB
A:
	if ay == 0 {
		goto j
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ek {
		goto j
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = el
	if el != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
j:
	if az == 0 {
		goto k
	}
	em = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < em {
		goto k
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = en
	if en != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
k:
	if aw == 0 {
		goto l
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eo {
		goto l
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ep
	if ep != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
l:
	if av == 0 {
		goto m
	}
	eq = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eq {
		goto m
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = er
	if er != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
m:
	aV = *(*int32)(unsafe.Add(a, uint32(ad)+60))
	if aV == 0 {
		aA = ad
		aB = ax
		goto g
	}
	es = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < es {
		aA = ad
		aB = ax
		goto g
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = et
	if et != 0 {
		aA = ad
		aB = ax
		goto g
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	aA = ad
	aB = ax
	goto g
a:
	ej = m.G1
	Fn11719(m, ej+57990, u, ej+1278)
	a = m.M
	av = s
	ad = b
	aw = t
	ax = 0
	ay = v
	az = w
	goto A
f:
	aU = 0
	s = aU
	t = aU
	u = au
	v = aU
	w = aU
	goto a
B:
	au = 1868
	goto f
n:
	bz = m.Env.PyObject_IsInstance(m, c, L)
	a = m.M
	if bz != -1 {
		goto at
	}
	d4 = L
	d5 = 1868
au:
	aT = 0
	d6 = aT
	d7 = d4
	d8 = aT
	d9 = d5
	ea = aT
	eb = aT
av:
	ec = 0
	z = ec
	A = d6
	x = d7
	B = d8
	C = ec
	D = d9
	E = ea
	F = eb
c:
	ed = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ed {
		goto C
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ee
	if ee != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
C:
	if z == 0 {
		ai = A
		aj = B
		ak = C
		al = D
		am = E
		an = F
		goto o
	}
	W = z
	X = A
	Y = B
	Z = C
	aa = D
	ab = E
	ac = F
p:
	ef = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ef {
		ai = X
		aj = Y
		ak = Z
		al = aa
		am = ab
		an = ac
		goto o
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eg
	if eg != 0 {
		ai = X
		aj = Y
		ak = Z
		al = aa
		am = ab
		an = ac
		goto o
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	ai = X
	aj = Y
	ak = Z
	al = aa
	am = ab
	an = ac
o:
	if ak == 0 {
		s = ai
		t = aj
		u = al
		v = am
		w = an
		goto a
	}
	ao = ai
	ap = aj
	aq = ak
	ar = al
	as = am
	at = an
D:
	eh = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eh {
		s = ao
		t = ap
		u = ar
		v = as
		w = at
		goto a
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ei
	if ei != 0 {
		s = ao
		t = ap
		u = ar
		v = as
		w = at
		goto a
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	s = ao
	t = ap
	u = ar
	v = as
	w = at
	goto a
aw:
	bx = m.Env.PyErr_Occurred(m)
	a = m.M
	if bx == 0 {
		goto ax
	}
	eH = m.G20
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_GivenExceptionMatches(m, bx, eI)
	a = m.M
	if eJ == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ax:
	by = Fn11726(m, aY)
	a = m.M
	if by == 0 {
		goto B
	}
	L = by
	goto n
ay:
	if K == 0 {
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bv {
		goto d
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bw
	if bw != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto d
q:
	bt = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[106])))
	aY = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[110])))
	eD = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, eC, aY, eD)
	a = m.M
	if ae == 0 {
		goto aw
	}
	bu = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bu {
		L = ae
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bu + 1
	L = ae
	goto n
y:
	if l2 != 1 {
		goto as
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bs {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bs + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aD
	c = aD
	goto q
z:
	ex = m.G1
	ey = Fn11904(m, l3, l1+l2<<2, b+64, b+60, l2, aW, ex+58055)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ey < 0 {
		goto ay
	}
	if l2 != 0 {
		c = K
		goto q
	}
	if K != 0 {
		c = K
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aC + 58055
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aC + 106588
	ez = m.G16
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = m.Env.PyErr_Format(m, eA, aC+105968, b+32)
	a = m.M
	goto d
ar:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < br {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = br + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aX
	goto z
at:
	bA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bA {
		goto E
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bB
	if bB != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
E:
	if bz == 0 {
		goto aB
	}
	eK = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[111])))
	eL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(eL)+72))
	if bD == 0 {
		goto aC
	}
	eM = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, c, bC)
	a = m.M
	l = eM
aD:
	if l != 0 {
		goto aE
	}
	au = 1869
	goto f
b:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b6 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b6 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	a5 = 0
	f = m.Env.PyObject_VectorcallMethod(m, fa, b+64, int32(-2147483646), a5)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b7 {
		goto F
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b8
	if b8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	if f != 0 {
		goto aG
	}
	b9 = 0
	s = b9
	t = a5
	u = 1875
	v = e
	w = b9
	goto a
G:
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	e = b5
	goto b
aB:
	bI = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[106])))
	a0 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[113])))
	eS = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, eR, a0, eS)
	a = m.M
	if af == 0 {
		goto aH
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bJ {
		N = af
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bJ + 1
	N = af
H:
	bM = 0
	bN = m.Env.PyObject_IsInstance(m, c, N)
	a = m.M
	if bN != -1 {
		goto aI
	}
	a2 = N
	a3 = bM
	a4 = 1870
I:
	aH = 0
	W = a2
	X = aH
	Y = aH
	Z = a3
	aa = a4
	ab = aH
	ac = aH
	goto p
aC:
	eN = m.Env.PyObject_GetAttr(m, c, bC)
	a = m.M
	l = eN
	goto aD
aE:
	eO = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eP = m.G33
	if eO != eP {
		goto aJ
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l)))
	if bE <= 1073741823 {
		goto aK
	}
	e = l
	goto b
J:
	if 1073741823 < aZ {
		e = aF
		goto b
	}
	bH = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bH
	if bH != 0 {
		e = aF
		goto b
	}
	b4 = l
	b5 = aF
	goto G
aJ:
	bG = m.Env.PyObject_Str(m, l)
	a = m.M
	if bG != 0 {
		goto aL
	}
	d4 = l
	d5 = 1869
	goto au
aK:
	bF = bE + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = bF
	aZ = bF
	aF = l
	goto J
aL:
	eQ = *(*int32)(unsafe.Add(a, uint32(l)))
	aZ = eQ
	aF = bG
	goto J
K:
	au = 1870
	goto f
aH:
	bK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bK == 0 {
		goto aM
	}
	eT = m.G20
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = m.Env.PyErr_GivenExceptionMatches(m, bK, eU)
	a = m.M
	if eV == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aM:
	bL = Fn11726(m, a0)
	a = m.M
	if bL == 0 {
		goto K
	}
	N = bL
	goto H
aI:
	bO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bO {
		goto L
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bP
	if bP != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
L:
	if bN == 0 {
		goto aN
	}
	eW = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[114])))
	eX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(eX)+72))
	if bR == 0 {
		goto aO
	}
	eY = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, c, bQ)
	a = m.M
	n = eY
aP:
	if n != 0 {
		goto aQ
	}
	au = 1871
	goto f
aN:
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bW + 1
aR:
	e3 = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[115])))
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(e4)+72))
	if bY == 0 {
		goto aS
	}
	e5 = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, c, bX)
	a = m.M
	T = e5
aT:
	if T != 0 {
		goto aU
	}
	a2 = c
	a3 = bM
	a4 = 1873
	goto I
aO:
	eZ = m.Env.PyObject_GetAttr(m, c, bQ)
	a = m.M
	n = eZ
	goto aP
aQ:
	e0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e1 = m.G33
	if e0 != e1 {
		goto aV
	}
	bS = *(*int32)(unsafe.Add(a, uint32(n)))
	if bS <= 1073741823 {
		goto aW
	}
	e = n
	goto b
M:
	if 1073741823 < a1 {
		e = aG
		goto b
	}
	bV = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bV
	if bV == 0 {
		b4 = n
		b5 = aG
		goto G
	}
	e = aG
	goto b
aV:
	bU = m.Env.PyObject_Str(m, n)
	a = m.M
	if bU != 0 {
		goto aX
	}
	a2 = n
	a3 = 0
	a4 = 1871
	goto I
aW:
	bT = bS + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = bT
	a1 = bT
	aG = n
	goto M
aX:
	e2 = *(*int32)(unsafe.Add(a, uint32(n)))
	a1 = e2
	aG = bU
	goto M
aS:
	e6 = m.Env.PyObject_GetAttr(m, c, bX)
	a = m.M
	T = e6
	goto aT
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	e7 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bZ = m.Env.PyObject_VectorcallMethod(m, e8, b+64, int32(-2147483646), int32(0))
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b0 {
		goto N
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b1
	if b1 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	b2 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b2 {
		goto O
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b3
	if b3 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
O:
	if bZ != 0 {
		e = bZ
		goto b
	}
	au = 1873
	goto f
aG:
	fb = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[117])))
	fc = m.G5
	if a6 == fc {
		goto aY
	}
	ca = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(ca)+84))
	fe = m.G33
	if ca == fe {
		goto P
	}
	if fd&268435456 == 0 {
		goto P
	}
aY:
	ff = m.Env.PyNumber_Remainder(m, a6, f)
	a = m.M
	d = ff
aZ:
	if d != 0 {
		goto a0
	}
	s = 0
	t = a5
	u = 1876
	v = e
	w = f
	goto a
P:
	fg = m.Env.PyUnicode_Format(m, a6, f)
	a = m.M
	d = fg
	goto aZ
a0:
	cb = 0
	h = m.Env.PyList_New(m, cb)
	a = m.M
	if h == 0 {
		s = cb
		t = d
		u = 1877
		v = e
		w = f
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < aI {
		goto a1
	}
	fh = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[107])))
	cc = *(*int32)(unsafe.Add(a, uint32(a7)))
	if cc < 1073741824 {
		cj = cc
		a9 = a7
		goto Q
	}
	y = a7
r:
	fj = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ba < fj {
		goto a2
	}
	fk = m.Env.PyList_Append(m, h, y)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ck {
		goto R
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cl
	if cl != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
R:
	if fk == 0 {
		goto S
	}
	cw = y
	cx = 1877
a3:
	d0 = 0
	d1 = h
	d2 = cw
	d3 = cx
a4:
	z = 0
	A = d0
	x = d1
	B = d
	C = d2
	D = d3
	E = e
	F = f
	goto c
T:
	d6 = 0
	d7 = h
	d8 = d
	d9 = 1877
	ea = e
	eb = f
	goto av
Q:
	*(*int32)(unsafe.Add(a, uint32(a9))) = cj + 1
	y = a9
	goto r
a1:
	if uint32(aI) < 5 {
		goto a5
	}
	cd = 4
	if aI < cd {
		goto a6
	}
	ce = cd
a7:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if a8&32 == 0 {
		goto a8
	}
	if a8&64 != 0 {
		goto a9
	}
	cf = 28
ba:
	cg = d + cf
bb:
	ch = m.Env.PyUnicode_FromKindAndData(m, int32(uint32(a8)>>2)&7, cg, ce)
	a = m.M
	if ch != 0 {
		y = ch
		goto r
	}
	goto T
a5:
	ci = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ci {
		y = d
		goto r
	}
	cj = ci
	a9 = d
	goto Q
a6:
	ce = aI
	goto a7
a8:
	fi = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cg = fi
	goto bb
a9:
	cf = 20
	goto ba
bc:
	aN = 0
	fq = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[118])))
	g = m.Env.PyUnicode_Join(m, fr, h)
	a = m.M
	if g != 0 {
		goto bd
	}
	cy = 0
	z = aN
	A = cy
	x = h
	B = d
	C = cy
	D = cv
	E = e
	F = f
	goto c
S:
	aJ = 8
	cm = 0
	bb = -4
be:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aK = cm + 4
	if aK < bc {
		goto bf
	}
	fm = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[107])))
	cn = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cn {
		G = aL
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cn + 1
	G = aL
U:
	fo = *(*int32)(unsafe.Add(a, uint32(h)+16))
	be = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fo <= be {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = be + 1
	fp = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(fp+be<<2))) = G
	aM = 0
s:
	cv = 1877
	if aM != 0 {
		cw = G
		cx = cv
		goto a3
	}
	if 27 < uint32(aK) {
		goto bc
	}
	aJ = aJ + 4
	cm = aK
	bb = bb + -4
	goto be
a2:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ba + 1
	fl = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(fl+ba<<2))) = y
	goto S
bf:
	bd = *(*int32)(unsafe.Add(a, uint32(d)+16))
	co = int32(uint32(bd)>>2) & 7
	if bd&32 == 0 {
		goto bh
	}
	if bd&64 != 0 {
		goto bi
	}
	cp = 28
bj:
	cq = d + cp
bk:
	if bc < aJ {
		goto bl
	}
	cr = aJ
bm:
	cs = m.Env.PyUnicode_FromKindAndData(m, co, cq+co*aK, cr+bb)
	a = m.M
	if cs == 0 {
		goto T
	}
	G = cs
	goto U
bh:
	fn = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cq = fn
	goto bk
bi:
	cp = 20
	goto bj
bl:
	cr = bc
	goto bm
bg:
	bf = m.Env.PyList_Append(m, h, G)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ct {
		aM = bf
		goto s
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cu
	if cu != 0 {
		aM = bf
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	aM = bf
	goto s
bd:
	cz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cz {
		goto V
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cA
	if cA != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
V:
	cB = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[106])))
	bg = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[119])))
	ft = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, fs, bg, ft)
	a = m.M
	if ag == 0 {
		goto bn
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cC {
		O = ag
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cC + 1
	O = ag
W:
	cF = m.Env.PyObject_IsInstance(m, c, O)
	a = m.M
	if cF != -1 {
		goto bo
	}
	ao = g
	ap = d
	aq = O
	ar = 1878
	as = e
	at = f
	goto D
X:
	s = g
	t = d
	u = 1878
	v = e
	w = f
	goto a
bn:
	cD = m.Env.PyErr_Occurred(m)
	a = m.M
	if cD == 0 {
		goto bp
	}
	fu = m.G20
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = m.Env.PyErr_GivenExceptionMatches(m, cD, fv)
	a = m.M
	if fw == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bp:
	cE = Fn11726(m, bg)
	a = m.M
	if cE == 0 {
		goto X
	}
	O = cE
	goto W
bo:
	cG = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cG {
		goto Y
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cH
	if cH != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Y:
	if cF == 0 {
		goto bq
	}
	fx = m.G5
	if g != fx {
		i = g
		goto br
	}
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[120])))
	i = fz
br:
	cI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cI {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cI + 1
bs:
	fA = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[121])))
	fB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(fB)+72))
	if cK == 0 {
		goto bt
	}
	fC = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, c, cJ)
	a = m.M
	j = fC
bu:
	if j != 0 {
		goto bv
	}
	ao = g
	ap = d
	aq = i
	ar = 1879
	as = e
	at = f
	goto D
e:
	av = U
	ad = b
	aw = d
	ax = V
	ay = e
	az = f
	goto A
bw:
	dW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dW {
		goto Z
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dX
	if dX != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Z:
	dY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dY {
		U = g
		V = aS
		goto e
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dZ
	if dZ != 0 {
		U = g
		V = aS
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	U = g
	V = aS
	goto e
aa:
	z = aN
	A = g
	x = j
	B = d
	C = i
	D = 1879
	E = e
	F = f
	goto c
h:
	gy = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[122])))
	J = m.Env.PyObject_Format(m, S, gz)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dM {
		goto ab
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dN
	if dN != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ab:
	if J == 0 {
		goto aa
	}
	dO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dO {
		goto ac
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dP
	if dP != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ac:
	gA = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gB
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	dQ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	gC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	gD = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(J)+16))
	dS = 25
	dT = 31
	dU = 2
	dV = 7
	aS = Fn11948(m, b+64, 3, gC+gD+1, dR<<(uint(dS)%32)>>(uint(dT)%32)+int32(uint32(dR)>>(uint(dU)%32))&dV|(dQ<<(uint(dS)%32)>>(uint(dT)%32)+int32(uint32(dQ)>>(uint(dU)%32))&dV))
	a = m.M
	if aS != 0 {
		goto bw
	}
	W = J
	X = g
	Y = d
	Z = i
	aa = 1879
	ab = e
	ac = f
	goto p
t:
	z = aN
	A = g
	x = bn
	B = d
	C = bo
	D = bp
	E = e
	F = f
	goto c
bq:
	fL = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[124])))
	fM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(fM)+72))
	if cS == 0 {
		goto bx
	}
	fN = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, c, cR)
	a = m.M
	r = fN
by:
	if r != 0 {
		goto bz
	}
	s = g
	t = d
	u = 1880
	v = e
	w = f
	goto a
bt:
	fD = m.Env.PyObject_GetAttr(m, c, cJ)
	a = m.M
	j = fD
	goto bu
bv:
	cL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+87)))
	if fE&1 == 0 {
		goto bA
	}
	cM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cM {
		S = j
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cM + 1
	S = j
	goto h
bA:
	cN = *(*int32)(unsafe.Add(a, uint32(cL)+48))
	if cN == 0 {
		goto u
	}
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+64))
	if cO == 0 {
		goto u
	}
	aO = m.T0[cO].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if aO == 0 {
		goto u
	}
	fF = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	fG = m.G27
	if fF == fG {
		S = aO
		goto h
	}
	cP = Fn12030(m, aO)
	a = m.M
	if cP != 0 {
		S = cP
		goto h
	}
	goto aa
u:
	cQ = 1879
	fH = m.Env.PyErr_Occurred(m)
	a = m.M
	if fH != 0 {
		bn = j
		bo = i
		bp = cQ
		goto t
	}
	fI = m.G1
	fJ = m.G16
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	m.Env.PyErr_SetString(m, fK, fI+76872)
	a = m.M
	bn = j
	bo = i
	bp = cQ
	goto t
bx:
	fO = m.Env.PyObject_GetAttr(m, c, cR)
	a = m.M
	r = fO
	goto by
bz:
	fP = m.G26
	if r == fP {
		goto ad
	}
	fQ = m.G14
	if r == fQ {
		goto ad
	}
	fR = m.G5
	if r != fR {
		goto bB
	}
ad:
	fS = m.G26
	cV = base.B2i32(r == fS)
bC:
	cW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cW {
		goto ae
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cX
	if cX != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ae:
	if cV != 0 {
		goto bD
	}
	k = g
v:
	dg = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[106])))
	bi = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[113])))
	f9 = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, f8, bi, f9)
	a = m.M
	if ah == 0 {
		goto bE
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dh {
		Q = ah
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = dh + 1
	Q = ah
af:
	dk = 0
	dl = m.Env.PyObject_IsInstance(m, c, Q)
	a = m.M
	if dl != -1 {
		goto bF
	}
	bk = Q
	bl = dk
	bm = 1882
ag:
	W = bk
	X = k
	Y = d
	Z = bl
	aa = bm
	ab = e
	ac = f
	goto p
bB:
	cT = 0
	cU = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if cT <= cU {
		cV = cU
		goto bC
	}
	d0 = g
	d1 = r
	d2 = cT
	d3 = 1880
	goto a4
ah:
	z = P
	A = g
	x = o
	B = d
	C = 0
	D = bh
	E = e
	F = f
	goto c
bD:
	fT = m.G5
	if g != fT {
		o = g
		goto bG
	}
	fU = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[120])))
	o = fV
bG:
	cY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cY {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cY + 1
bH:
	fW = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[124])))
	fX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(fX)+72))
	if c0 == 0 {
		goto bI
	}
	fY = m.T0[c0].(func(*base.Module, int32, int32) int32)(m, c, cZ)
	a = m.M
	P = fY
bJ:
	bh = 1881
	if P != 0 {
		goto bK
	}
	z = aN
	A = g
	x = o
	B = d
	C = 0
	D = bh
	E = e
	F = f
	goto c
bI:
	fZ = m.Env.PyObject_GetAttr(m, c, cZ)
	a = m.M
	P = fZ
	goto bJ
bK:
	f0 = m.G1
	aP = m.Env.PyObject_Str(m, P)
	a = m.M
	if aP == 0 {
		goto ah
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[107])))
	f2 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	f3 = m.G33
	if f2 == f3 {
		H = aP
		goto bL
	}
	c1 = Fn11905(m, aP, f1)
	a = m.M
	if c1 == 0 {
		goto ah
	}
	H = c1
bL:
	c2 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c2 {
		goto ai
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = c3
	if c3 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ai:
	f4 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	c4 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	f6 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	f7 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	c6 = 25
	c7 = 31
	c8 = 2
	c9 = 7
	aQ = Fn11948(m, b+64, 3, f6+f7+1, c5<<(uint(c6)%32)>>(uint(c7)%32)+int32(uint32(c5)>>(uint(c8)%32))&c9|(c4<<(uint(c6)%32)>>(uint(c7)%32)+int32(uint32(c4)>>(uint(c8)%32))&c9))
	a = m.M
	if aQ == 0 {
		bn = o
		bo = H
		bp = bh
		goto t
	}
	da = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < da {
		goto aj
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = db
	if db != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aj:
	dc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dc {
		goto ak
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dd
	if dd != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ak:
	de = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < de {
		k = aQ
		goto v
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = df
	if df != 0 {
		k = aQ
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = aQ
	goto v
al:
	s = k
	t = d
	u = 1882
	v = e
	w = f
	goto a
bE:
	di = m.Env.PyErr_Occurred(m)
	a = m.M
	if di == 0 {
		goto bM
	}
	ga = m.G20
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = m.Env.PyErr_GivenExceptionMatches(m, di, gb)
	a = m.M
	if gc == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bM:
	dj = Fn11726(m, bi)
	a = m.M
	if dj == 0 {
		goto al
	}
	Q = dj
	goto af
bF:
	dm = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dm {
		goto am
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dn
	if dn != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
am:
	if dl == 0 {
		goto bN
	}
	gd = m.G5
	if k != gd {
		p = k
		goto bO
	}
	ge = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[120])))
	p = gf
bO:
	do = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < do {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = do + 1
bP:
	gg = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[121])))
	gh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(gh)+72))
	if dq == 0 {
		goto bQ
	}
	gi = m.T0[dq].(func(*base.Module, int32, int32) int32)(m, c, dp)
	a = m.M
	q = gi
bR:
	dr = 1883
	if q == 0 {
		bk = p
		bl = dk
		bm = dr
		goto ag
	}
	ds = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(ds)+87)))
	if gk&1 == 0 {
		goto bS
	}
	dt = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dt {
		R = q
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = dt + 1
	R = q
w:
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[122])))
	I = m.Env.PyObject_Format(m, R, gt)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dy {
		goto an
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dz
	if dz != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
an:
	if I == 0 {
		goto i
	}
	dA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dA {
		goto ao
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dB
	if dB != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ao:
	gu = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gv
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	dC = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	gw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	gx = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(I)+16))
	dE = 25
	dF = 31
	dG = 2
	dH = 7
	bj = Fn11948(m, b+64, 3, gw+gx+1, dD<<(uint(dE)%32)>>(uint(dF)%32)+int32(uint32(dD)>>(uint(dG)%32))&dH|(dC<<(uint(dE)%32)>>(uint(dF)%32)+int32(uint32(dC)>>(uint(dG)%32))&dH))
	a = m.M
	if bj == 0 {
		z = p
		A = k
		x = I
		B = d
		C = 0
		D = 1883
		E = e
		F = f
		goto c
	}
	dI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dI {
		goto ap
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dJ
	if dJ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ap:
	dK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dK {
		goto aq
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dL
	if dL != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	U = k
	V = bj
	goto e
i:
	bk = p
	bl = q
	bm = dr
	goto ag
bN:
	dx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dx {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dx + 1
bT:
	U = k
	V = k
	goto e
bQ:
	gj = m.Env.PyObject_GetAttr(m, c, dp)
	a = m.M
	q = gj
	goto bR
bS:
	du = *(*int32)(unsafe.Add(a, uint32(ds)+48))
	if du == 0 {
		goto x
	}
	dv = *(*int32)(unsafe.Add(a, uint32(du)+64))
	if dv == 0 {
		goto x
	}
	aR = m.T0[dv].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if aR == 0 {
		goto x
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	gm = m.G27
	if gl == gm {
		R = aR
		goto w
	}
	dw = Fn12030(m, aR)
	a = m.M
	if dw != 0 {
		R = dw
		goto w
	}
	goto i
x:
	gn = m.Env.PyErr_Occurred(m)
	a = m.M
	if gn != 0 {
		goto i
	}
	gp = m.G1
	gq = m.G16
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	m.Env.PyErr_SetString(m, gr, gp+76872)
	a = m.M
	goto i
aq:
	U = k
	V = bj
	goto e
}
func Fn12380(m *base.Module, l0 int32) int32 {
	a := m.M
	var I, dM, b, dN, bh, dO, dP, dQ, bi, bj, al, y, bk, bl, bm, bn int32
	var bo, bp, aF, dR, dS, dT, dU, aG, bq, aH, br, dV, aI, dW, aJ, dX int32
	var bs, aK, bt, bu, aL, bv, bw, aM, d, ac, bx, by, aN, dY, dZ, W int32
	var am, J, d0, d1, bz, bA, d2, bB, bC, aO, ad, d3, d4, aP, an, aQ int32
	var aR, ao, ap, aS, aq, aT, aU, d5, d6, bD, bE, ar, d7, as, bF, bG int32
	var d8, bH, bI, d9, aV, bJ, ea, bK, eb, bL, bM, bN, aW, ec, ed, ee int32
	var bO, K, ef, bP, eg, bQ, eh, bR, ei, bS, ej, bT, ek, bU, X, el int32
	var em, bV, ae, bW, bX, bY, bZ, en, eo, b0, ep, eq, er, es, b1, aX int32
	var et, eu, ev, ew, b2, b3, aY, ex, ey, b4, b5, ez, eA, p, aZ, b6 int32
	var eB, b7, eC, b8, eD, a0, eE, eF, z, at, b9, ca, eG, eH, eI, cb int32
	var cc, af, cd, eJ, a1, eK, Y, ce, eL, eM, Z, cf, eN, eO, eP, a2 int32
	var cg, eQ, eR, eS, ch, ci, cj, ck, au, eT, eU, eV, av, eW, eX, eY int32
	var eZ, cl, cm, e0, e1, e2, e3, e4, e5, a3, L, e6, cn, co, cp, e7 int32
	var e8, e9, cq, cr, a4, fa, fb, q, cs, fc, ct, fd, cu, fe, ff, e int32
	var cv, cw, cx, fg, fh, r, cy, fi, cz, fj, cA, fk, fl, A, cB, cC int32
	var fm, fn, s, fo, cD, fp, cE, fq, fr, N, cF, cG, t, cH, cI, cJ int32
	var cK, cL, cM, a5, fs, ft, B, fu, cN, fv, cO, fw, fx, O, cP, cQ int32
	var ag, cR, cS, cT, cU, a6, fy, fz, aa, cV, cW, cX, cY, cZ, c0, c1 int32
	var fA, fB, fC, c2, c3, a7, ah, fD, fE, fF, fG, P, c4, fH, c5, c6 int32
	var fI, fJ, fK, c7, c8, aw, ax, fL, fM, c, fN, fO, fP, fQ, c9, da int32
	var db, dc, Q, dd, fR, fS, n, ai, a8, o, a9, de, fT, fU, fV, df int32
	var dg, ab, dh, di, fW, fX, fY, dj, dk, ba, bb, fZ, f0, f1, bc, ay int32
	var az, aA, aB, R, S, T, U, V, dl, dm, C, D, u, dn, bd, do int32
	var dp, dq, dr, ds, f2, f3, f4, be, dt, du, dv, E, f, g, v, w int32
	var x, dw, h, i, j, k, l, aC, dx, dy, aj, F, G, ak, H, aD int32
	var dz, dA, dB, dC, dD, dE, dF, dG, f5, dH, f6, f7, bf, dI, aE, f8 int32
	var dJ, dK, f9, ga, gb, gc, gd, ge, dL, bg int32
	_, _ = dV, fH
	I = 0
	dM = m.G0
	b = dM - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = I
	dN = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[126])))
	if bh == I {
		goto W
	}
	if bh == l0 {
		bg = I
		goto r
	}
	dO = m.G1
	dP = m.G6
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	m.Env.PyErr_SetString(m, dQ, dO+102767)
	a = m.M
	bg = -1
r:
	m.G0 = b + 272
	return bg
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bi {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bi + 1
X:
	bj = m.G1
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[126]))) = l0
	al = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[127]))) = al
	y = 1
	if al == 0 {
		E = y
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bk {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bk + 1
Y:
	bl = m.G1
	bm = m.Env.PyImport_AddModuleRef(m, bl+20925)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[128]))) = bm
	if bm == 0 {
		E = y
		goto c
	}
	bn = m.G1
	bo = m.Env.PyImport_AddModuleRef(m, bn+68172)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[129]))) = bo
	if bo == 0 {
		E = y
		goto c
	}
	bp = 0
	aF = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[126])))
	dS = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[128])))
	dT = m.Env.PyObject_SetAttrString(m, dR, aF+87779, dS)
	a = m.M
	if dT < bp {
		f = bp
		g = y
		goto a
	}
	dU = m.G7
	aG = *(*int32)(unsafe.Add(a, uint32(dU)))
	if aG&-65536 == 51314688 {
		goto s
	}
	bq = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(aG) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(aG)>>(uint(bq)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aH + 41921
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aH + 57446
	br = b + 64
	dV = m.Env.PyOS_snprintf(m, br, int32(200), aH+78798, b+bq)
	a = m.M
	aI = 0
	dW = m.Env.PyErr_WarnEx(m, aI, br, int32(1))
	a = m.M
	if aI <= dW {
		goto s
	}
	v = aI
	w = 0
	x = 1
d:
	dw = 0
	h = v
	i = w
	j = dw
	k = x
	l = dw
g:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aC == 0 {
		aj = h
		F = i
		G = j
		ak = k
		H = l
		goto i
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dx {
		aj = h
		F = i
		G = j
		ak = k
		H = l
		goto i
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dy
	if dy != 0 {
		aj = h
		F = i
		G = j
		ak = k
		H = l
		goto i
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	aj = h
	F = i
	G = j
	ak = k
	H = l
i:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aD == 0 {
		goto k
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dz {
		goto k
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dA
	if dA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
k:
	if F == 0 {
		goto l
	}
	dB = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dB {
		goto l
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dC
	if dC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	if G == 0 {
		goto m
	}
	dD = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dD {
		goto m
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dE
	if dE != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	if H == 0 {
		goto n
	}
	dF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dF {
		goto n
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dG
	if dG != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
n:
	f5 = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[126])))
	if dH == 0 {
		goto Z
	}
	f6 = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[127])))
	if aj^1|base.B2i32(f7 == 0) != 0 {
		aE = dH
		goto aa
	}
	bf = m.G1
	Fn12389(m, bf+41916, ak, bf+2304)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[126])))
	if dI == 0 {
		goto e
	}
	aE = dI
aa:
	f8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[126]))) = 0
	dJ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dJ {
		goto e
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dK
	if dK != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
e:
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[126])))
	if ge != 0 {
		goto ab
	}
	dL = -1
ac:
	bg = dL
	goto r
a:
	v = f
	w = 0
	x = g
	goto d
c:
	f = 0
	g = E
	goto a
s:
	aJ = 0
	dX = m.G1
	bs = m.Env.PyTuple_New(m, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[130]))) = bs
	if bs == aJ {
		f = aJ
		g = y
		goto a
	}
	aK = 0
	bt = m.G1
	bu = m.Env.PyBytes_FromStringAndSize(m, bt+106588, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[131]))) = bu
	if bu == aK {
		f = aK
		g = y
		goto a
	}
	aL = 0
	bv = m.G1
	bw = m.Env.PyUnicode_FromStringAndSize(m, bv+106588, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[132]))) = bw
	if bw == aL {
		f = aL
		g = y
		goto a
	}
	aM = 0
	d = m.Env.PyBytes_FromStringAndSize(m, aM, int32(1262))
	a = m.M
	if d == aM {
		f = aM
		g = y
		goto a
	}
	ac = d + 16
	bx = 0
	by = bx
	aN = bx
ad:
	dY = m.G1
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(dY+701920+aN))))
	W = by
	am = dZ | 65280
	J = aN + 1
ae:
	if am&1 == 0 {
		goto af
	}
	d0 = m.G1
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(d0+701920+J))))
	*(*uint8)(unsafe.Add(a, uint32(ac+W))) = uint8(d1)
	bz = 1
	ao = W + bz
	ap = J + bz
ag:
	if 1262 <= uint32(ao) {
		goto ah
	}
	if am&512 == 0 {
		by = ao
		aN = ap
		goto ad
	}
	W = ao
	am = int32(uint32(am) >> 1)
	J = ap
	goto ae
ah:
	if ap != 911 {
		goto ai
	}
	aS = 0
	aq = aS
	aT = aS
	aU = aS
aj:
	d5 = m.G1
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(d5+701584+aq))))
	bD = d6 & 63
	bE = 0
	ar = m.Env.PyUnicode_DecodeUTF8(m, ac+aT, bD, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	if ar == bE {
		as = ar
		goto t
	}
	if uint32(aU) < 14 {
		as = ar
		goto t
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	as = d7
t:
	if as != 0 {
		goto ak
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bF {
		goto o
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bG
	if bG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	f = 0
	g = 1
	goto a
af:
	bA = J + 2
	d2 = m.G1
	bB = d2 + 701920 + J
	bC = int32(*(*int8)(unsafe.Add(a, uint32(bB))))
	aO = bC & 255
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(bB+1))))
	if bC <= -1 {
		goto al
	}
	aP = bA
	an = ad
	aQ = aO
u:
	aR = an + 3
	if aR == 0 {
		goto am
	}
	base.MemoryCopy(m, ac+W, ac+(W-(aQ+an))+-3, aR)
am:
	ao = aR + W
	ap = aP
	goto ag
al:
	if !(base.I32_extend8_s(ad) < 0) {
		aP = bA
		an = ad & 31
		aQ = ad<<2&384 + aO
		goto u
	}
	d3 = m.G1
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(d3+701920+J+2))))
	aP = J + 3
	an = d4
	aQ = ad<<7&16256 + aO
	goto u
v:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = 0
	g = dv
	goto a
ai:
	f2 = m.G1
	f3 = m.G6
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	m.Env.PyErr_SetString(m, f4, f2+77302)
	a = m.M
	be = 1
	dt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dt {
		f = 0
		g = be
		goto a
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = du
	if du != 0 {
		f = 0
		g = be
		goto a
	}
	dv = be
	goto v
an:
	d9 = m.G1
	aV = ac + bH
	bJ = m.Env.PyBytes_FromStringAndSize(m, aV, int32(102))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[133]))) = bJ
	if bJ == 0 {
		goto p
	}
	ea = m.G1
	bK = m.Env.PyBytes_FromStringAndSize(m, aV+102, int32(23))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[134]))) = bK
	if bK == 0 {
		goto p
	}
	eb = m.G1
	bL = m.Env.PyBytes_FromStringAndSize(m, aV+125, int32(438))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[135]))) = bL
	if bL == 0 {
		goto p
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bM {
		goto w
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bN
	if bN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	aW = 104
ao:
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec+1027876+aW)))
	ee = m.Env.PyObject_Hash(m, ed)
	a = m.M
	if ee == -1 {
		goto o
	}
	bO = aW + 4
	if bO != 440 {
		aW = bO
		goto ao
	}
	K = 1
	ef = m.G1
	bP = m.Env.PyLong_FromLong(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[136]))) = bP
	if bP == 0 {
		E = K
		goto c
	}
	eg = m.G1
	bQ = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[137]))) = bQ
	if bQ == 0 {
		E = K
		goto c
	}
	eh = m.G1
	bR = m.Env.PyLong_FromLong(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[138]))) = bR
	if bR == 0 {
		E = K
		goto c
	}
	ei = m.G1
	bS = m.Env.PyLong_FromLong(m, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[139]))) = bS
	if bS == 0 {
		E = K
		goto c
	}
	ej = m.G1
	bT = m.Env.PyLong_FromLong(m, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[140]))) = bT
	if bT == 0 {
		E = K
		goto c
	}
	ek = m.G1
	bU = m.Env.PyLong_FromLong(m, int32(9))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[141]))) = bU
	X = 0
	if bU == X {
		dr = X
		ds = K
		goto x
	}
	el = m.Env.PyErr_Occurred(m)
	a = m.M
	if el != 0 {
		u = X
		goto b
	}
	em = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = em
	bV = 1
	ae = m.Env.PyTuple_Pack(m, bV, b)
	a = m.M
	if ae == 0 {
		goto ap
	}
	bW = m.G1
	bX = Fn12381(m, 0, bW+901488, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[142]))) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bY {
		b0 = bX
		goto aq
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bZ
	if bZ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ar:
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[142])))
	b0 = eo
aq:
	if b0 != 0 {
		goto y
	}
ap:
	ep = m.Env.PyErr_Occurred(m)
	a = m.M
	if ep == 0 {
		goto y
	}
	v = bV
	w = X
	x = 1
	goto d
ak:
	d8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(d8+1027876+aq+104))) = as
	bH = aT + bD
	bI = aU + 1
	if bI != 81 {
		aq = aq + 4
		aT = bH
		aU = bI
		goto aj
	}
	goto an
x:
	v = 0
	w = dr
	x = ds
	goto d
p:
	bd = 1
	do = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < do {
		f = 0
		g = bd
		goto a
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dp
	dq = 0
	if dp == dq {
		dv = bd
		goto v
	}
	dr = dq
	ds = bd
	goto x
b:
	dn = 1
	v = dn
	w = u
	x = dn
	goto d
y:
	eq = m.Env.PyErr_Occurred(m)
	a = m.M
	if eq != 0 {
		u = X
		goto b
	}
	er = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[143])))
	if es == 0 {
		goto as
	}
	b1 = 0
	aX = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[126])))
	eu = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[144])))
	ev = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[145])))
	ew = m.Env.PyObject_SetAttr(m, et, eu, ev)
	a = m.M
	if !(b1 <= ew) {
		b2 = 1
		b3 = 0
		h = b2
		i = b3
		j = b1
		k = b2
		l = b3
		goto g
	}
as:
	aY = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aY == 0 {
		u = X
		goto b
	}
	ex = m.G1
	ey = m.Env.PyDict_GetItemString(m, aY, ex+41921)
	a = m.M
	if ey != 0 {
		goto at
	}
	b4 = 0
	b5 = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[126])))
	eA = m.Env.PyDict_SetItemString(m, aY, b5+41921, ez)
	a = m.M
	if eA < b4 {
		u = b4
		goto b
	}
at:
	p = m.G1
	aZ = m.G9
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[146]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[147]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[148]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[149]))) = p + 1028300
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[150]))) = p + 1028252
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[151]))) = p + 1028180
	b6 = 0
	eB = Fn12382(m)
	a = m.M
	if eB < b6 {
		u = b6
		goto b
	}
	b7 = 0
	eC = Fn12383(m)
	a = m.M
	if eC < b7 {
		u = b7
		goto b
	}
	b8 = 0
	eD = Fn12384(m)
	a = m.M
	if eD < b8 {
		u = b8
		goto b
	}
	a0 = 0
	eE = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[152])))
	z = Fn12385(m, eF, a0, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	at = 1
	if z == 0 {
		v = at
		w = a0
		x = 3
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	b9 = 0
	ca = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[127])))
	eH = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[152])))
	eI = m.Env.PyDict_SetItem(m, eG, eH, z)
	a = m.M
	if b9 <= eI {
		goto au
	}
	ay = b9
	az = 0
	aA = 3
	aB = z
q:
	R = ay
	S = az
	T = aA
	U = 0
	V = aB
j:
	dl = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dl {
		h = at
		i = R
		j = S
		k = T
		l = U
		goto g
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dm
	if dm != 0 {
		h = at
		i = R
		j = S
		k = T
		l = U
		goto g
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	h = at
	i = R
	j = S
	k = T
	l = U
	goto g
f:
	v = 1
	w = C
	x = D
	goto d
au:
	cb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cb {
		goto z
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cc
	if cc != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
z:
	af = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn12386(m, af, b+60, b+52, b+48)
	a = m.M
	cd = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eJ
	a1 = 0
	eK = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[154])))
	Y = Fn12385(m, eK, b+64, 1)
	a = m.M
	if Y == a1 {
		a2 = a1
		goto A
	}
	ce = 0
	eL = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[153])))
	Z = Fn12387(m, Y, eM)
	a = m.M
	if Z == ce {
		a2 = ce
		goto A
	}
	cf = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[127])))
	eO = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[155])))
	eP = m.Env.PyDict_SetItem(m, eN, eO, Z)
	a = m.M
	if 0 <= eP {
		goto av
	}
	a2 = Z
A:
	Fn12379(m, Y)
	a = m.M
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cg
	Fn12379(m, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cg
	eQ = m.G3
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = Fn12388(m, af, eR)
	a = m.M
	if eS != 0 {
		goto aw
	}
	ba = 5
	bb = a1
ax:
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn12391(m, af, fZ, f0, f1)
	a = m.M
	bc = 0
	if bb == bc {
		C = bc
		D = ba
		goto f
	}
	ay = bc
	az = 0
	aA = ba
	aB = bb
	goto q
B:
	e5 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[153])))
	L = m.Env.PyList_New(m, int32(1))
	a = m.M
	if L == 0 {
		goto ay
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	*(*int32)(unsafe.Add(a, uint32(e6))) = a3
	cn = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cn {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cn + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = L
	co = 0
	cp = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[127])))
	e8 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[156])))
	e9 = m.Env.PyDict_SetItem(m, e7, e8, L)
	a = m.M
	if co <= e9 {
		goto aA
	}
	v = 1
	w = co
	x = 9
	goto d
aw:
	av = m.G1
	Fn12389(m, av+41921, 5, av+2304)
	a = m.M
	Fn12390(m, af, b+56, b+44, b+40)
	a = m.M
	eW = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[127])))
	eX = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[155])))
	eY = m.G5
	eZ = m.Env.PyDict_SetItem(m, eW, eX, eY)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if 0 <= eZ {
		goto aB
	}
	ba = 7
	bb = cl
	goto ax
av:
	ch = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ch {
		goto C
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ci
	if ci != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	cj = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cj {
		goto D
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ck
	if ck != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
D:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = au
	eT = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn12379(m, eT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = au
	eU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn12379(m, eU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = au
	eV = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn12379(m, eV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = au
	goto B
aB:
	Fn12379(m, cl)
	a = m.M
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cm
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn12379(m, e0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cm
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn12379(m, e1)
	a = m.M
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn12391(m, af, e2, e3, e4)
	a = m.M
	goto B
E:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if dc != 0 {
		goto aC
	}
	if 1073741823 < Q {
		goto F
	}
	dd = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dd
	if dd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	fR = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[157])))
	n = Fn12392(m, fS)
	a = m.M
	if n == 0 {
		C = aw
		D = ax
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	if ai < 1073741824 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	o = n
h:
	a9 = 0
	de = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[127])))
	fU = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[153])))
	fV = m.Env.PyDict_SetItem(m, fT, fU, o)
	a = m.M
	if fV < a9 {
		C = a9
		D = ax
		goto f
	}
	df = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < df {
		goto G
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dg
	if dg != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	ab = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ab
	if ab == 0 {
		u = a9
		goto b
	}
	dh = 0
	di = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[127])))
	fX = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[158])))
	fY = m.Env.PyDict_SetItem(m, fW, fX, ab)
	a = m.M
	if fY < dh {
		u = dh
		goto b
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dj {
		goto e
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dk
	if dk != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto e
ay:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = db
	v = 1
	w = db
	x = 9
	goto d
aA:
	cq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cq {
		goto H
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cr
	if cr != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
H:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a4
	fa = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[152])))
	q = Fn12392(m, fb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	if q == 0 {
		cs = 0
		aj = 1
		F = cs
		G = cs
		ak = 11
		H = a4
		goto i
	}
	fc = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[159])))
	fd = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(fd)+72))
	if cu == 0 {
		goto aE
	}
	fe = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, q, ct)
	a = m.M
	e = fe
aF:
	if e != 0 {
		goto aG
	}
	cv = 0
	ay = cv
	az = cv
	aA = 11
	aB = q
	goto q
aE:
	ff = m.Env.PyObject_GetAttr(m, q, ct)
	a = m.M
	e = ff
	goto aF
aG:
	cw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cw {
		goto I
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cx
	if cx != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
I:
	fg = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[152])))
	r = Fn12392(m, fh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	if r == 0 {
		cy = 0
		h = 1
		i = e
		j = cy
		k = 13
		l = cy
		goto g
	}
	fi = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[160])))
	fj = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(fj)+72))
	if cA == 0 {
		goto aH
	}
	fk = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, r, cz)
	a = m.M
	A = fk
aI:
	if A != 0 {
		goto aJ
	}
	ay = e
	az = 0
	aA = 13
	aB = r
	goto q
aH:
	fl = m.Env.PyObject_GetAttr(m, r, cz)
	a = m.M
	A = fl
	goto aI
aJ:
	cB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cB {
		goto J
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cC
	if cC != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
J:
	fm = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[152])))
	s = Fn12392(m, fn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	if s != 0 {
		goto aK
	}
	cH = 0
aL:
	h = 1
	i = e
	j = A
	k = 13
	l = cH
	goto g
aM:
	cI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cI {
		goto K
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cJ
	if cJ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
K:
	cK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cK {
		goto L
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cL
	if cL != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
L:
	cM = 0
	a5 = 13
	fs = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[152])))
	B = Fn12392(m, ft)
	a = m.M
	if B != 0 {
		goto aN
	}
	R = e
	S = 0
	T = a5
	U = cM
	V = t
	goto j
aK:
	fo = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[161])))
	fp = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(fp)+72))
	if cE == 0 {
		goto aO
	}
	fq = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, s, cD)
	a = m.M
	N = fq
aP:
	if N != 0 {
		goto aQ
	}
	R = e
	S = A
	T = 13
	U = 0
	V = s
	goto j
aO:
	fr = m.Env.PyObject_GetAttr(m, s, cD)
	a = m.M
	N = fr
	goto aP
aQ:
	cF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cF {
		goto M
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cG
	if cG != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
M:
	t = Fn12393(m, A, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	if t != 0 {
		goto aM
	}
	cH = N
	goto aL
aN:
	fu = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[162])))
	fv = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(fv)+72))
	if cO == 0 {
		goto aR
	}
	fw = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, B, cN)
	a = m.M
	O = fw
aS:
	if O != 0 {
		goto aT
	}
	R = e
	S = 0
	T = a5
	U = B
	V = t
	goto j
aR:
	fx = m.Env.PyObject_GetAttr(m, B, cN)
	a = m.M
	O = fx
	goto aS
aT:
	cP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cP {
		goto N
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cQ
	if cQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
N:
	ag = Fn12393(m, t, O)
	a = m.M
	if ag == 0 {
		R = e
		S = O
		T = a5
		U = cM
		V = t
		goto j
	}
	cR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cR {
		goto O
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cS
	if cS != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	cT = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cT {
		goto P
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cU
	if cU != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
P:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a6
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fz
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	aa = Fn12394(m, e, b+68, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aa
	Fn12379(m, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a6
	cV = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cV {
		goto Q
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cW
	if cW != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
Q:
	cX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cX {
		goto R
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cY
	if cY != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
R:
	cZ = 11
	if aa == 0 {
		C = 0
		D = cZ
		goto f
	}
	c0 = 0
	c1 = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[127])))
	fB = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[164])))
	fC = m.Env.PyDict_SetItem(m, fA, fB, aa)
	a = m.M
	if fC < c0 {
		C = c0
		D = cZ
		goto f
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c2 {
		goto S
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = c3
	if c3 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
S:
	a7 = 0
	ah = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[157])))
	fE = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[165])))
	fF = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[127])))
	fG = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[166])))
	P = Fn12395(m, ah+901472, fD, a7, fE, fF, fG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	c4 = 15
	if P == a7 {
		C = a7
		D = c4
		goto f
	}
	fH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	c5 = 0
	c6 = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[127])))
	fJ = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[157])))
	fK = m.Env.PyDict_SetItem(m, fI, fJ, P)
	a = m.M
	if fK < c5 {
		C = c5
		D = c4
		goto f
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c7 {
		goto T
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = c8
	if c8 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
T:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aw
	ax = 74
	fL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[155])))
	c = Fn12392(m, fM)
	a = m.M
	if c == aw {
		C = aw
		D = ax
		goto f
	}
	fN = m.G26
	if c == fN {
		goto U
	}
	fO = m.G14
	if c == fO {
		goto U
	}
	fP = m.G5
	if c != fP {
		goto aU
	}
U:
	fQ = m.G26
	dc = base.B2i32(c == fQ)
	goto E
aU:
	c9 = 0
	da = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if c9 <= da {
		dc = da
		goto E
	}
	h = 1
	i = c
	j = c9
	k = ax
	l = 0
	goto g
V:
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	o = a8
	goto h
aD:
	*(*int32)(unsafe.Add(a, uint32(n))) = ai + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	if ai == 1073741823 {
		o = n
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ai
	if ai != 0 {
		o = n
		goto h
	}
	a8 = n
	goto V
aC:
	if !(Q < 1073741824) {
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
		o = c
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	if Q == 1073741823 {
		o = c
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q == 0 {
		a8 = c
		goto V
	}
	o = c
	goto h
Z:
	f9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f9 != 0 {
		goto e
	}
	ga = m.G1
	gb = m.G3
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	m.Env.PyErr_SetString(m, gc, ga+41916)
	a = m.M
	goto e
ab:
	dL = 0
	goto ac
}
