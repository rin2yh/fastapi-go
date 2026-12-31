//go:build !arm64 && !amd64

package p81

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p80"
	"unsafe"
)

func Fn1725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aC + 42420
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aC + 29282
	eW = m.G16
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = m.Env.PyErr_Format(m, eX, aC+107279, b)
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
	Fn1659(m, eS+42384, 40, eS+2352)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a4 + 42420
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a4 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a4 + 29282
	gO = m.G16
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = m.Env.PyErr_Format(m, gP, a4+107279, b+32)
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
	Fn1659(m, et+42384, r, et+2352)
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
	e0 = Fn1705(m, l3, bL, b+64, bf, b+80, l2, aB, eZ+42420, bf)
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
	eV = Fn1705(m, l3, bL, b+64, bb, b+80, l2, aB, eU+42420, bb)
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
	fq = Fn1726(m, cb, fp)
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
	ap = Fn1658(m, fI, b+68, -2147483647)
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
	Fn1715(m, ap, 0)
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
		fE = Fn1713(m, x, fD)
		a = m.M
		ah = fE
		goto ae
	}
bf:
	fF = m.G5
	fG = Fn1714(m, x, fF)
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
		fT = Fn1713(m, y, j)
		a = m.M
		aJ = fT
		goto ah
	}
bo:
	fU = Fn1714(m, y, j)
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
		gl = Fn1713(m, z, n)
		a = m.M
		aq = gl
		goto an
	}
bF:
	gm = Fn1714(m, z, n)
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
		gw = Fn1713(m, A, k)
		a = m.M
		aO = gw
		goto ar
	}
bN:
	gx = Fn1714(m, A, k)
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
		gM = Fn1713(m, C, B)
		a = m.M
		aP = gM
		goto Y
	}
bQ:
	gN = Fn1714(m, C, B)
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
func Fn3691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ep = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ep
	gh = *(*int64)(unsafe.Add(a, uint32(bq)+uint32(_consts[10])))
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
	er = Fn3650(m, l3, l1+l2<<2, b+56, b+72, br, aS, eq+61209)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bu + 61209
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = et
	eu = m.G16
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_Format(m, ev, bu+97391, b+48)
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
	Fn3552(m, en+61190, 396, en+3459)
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
	Fn3552(m, ea+61190, q, ea+3459)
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
	b4 = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[11])))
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
	b6 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[12])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = av + 61209
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = av + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = av + 29282
	eU = m.G16
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_Format(m, eV, av+107279, b+16)
	a = m.M
	goto d
aL:
	bx = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[13])))
	aU = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[14])))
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
	bB = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[11])))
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
	bD = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[12])))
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
	e = Fn3548(m, aa, bL, bM, bN)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aT + 61209
	ex = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ex
	ey = m.G16
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_Format(m, ez, aT+97391, b)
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
	bA = Fn3555(m, aU)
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
	e5 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[13])))
	aZ = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[16])))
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
	fh = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[13])))
	a5 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[17])))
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
	co = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[11])))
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
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[18])))
	if fT == 0 {
		goto Y
	}
	fU = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[19])))
	E = Fn3542(m, fV)
	a = m.M
	if E == 0 {
		goto Z
	}
	fW = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[20])))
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
	fb = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[13])))
	a2 = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[21])))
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
	a0 = Fn3555(m, aZ)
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
	a3 = Fn3555(m, a2)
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
	cn = Fn3555(m, a5)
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
	cs = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[12])))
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
	f = Fn3548(m, ai, cA, cB, cC)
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
	fH = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[13])))
	be = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[14])))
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
	d = Fn3548(m, H, az, ay, c8)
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
	fE = Fn3576(m, cU, fD)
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
	c3 = Fn3555(m, be)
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
	f2 = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[13])))
	bi = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[19])))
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
	dC = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[22])))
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
	Fn3587(m, f1, dx, dx)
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
	dB = Fn3555(m, bi)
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
		gd = Fn3560(m, u, i)
		a = m.M
		v = gd
		goto ay
	}
bF:
	ge = Fn3561(m, u, i)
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
	dT = Fn3548(m, an, dQ, dR, dS)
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
func Fn6596(m *base.Module, l0 int32) {
	a := m.M
	var aA, aB, aC, aD, aE, aF, aG, b, B, C, c, D, E, d, F, G int32
	var e, H, I, f, J, K, g, L, N, h, O, P, i, Q, R, j int32
	var S, T, k, U, V, l, W, X, n, Y, Z, o, aa, ab, p, ac int32
	var ad, q, ae, af, r, ag, ah, s, ai, aj, t, ak, al, u, am, an int32
	var v, ao, ap, w, aq, ar, x, as, at, y, au, av, z, aw, ax, aH int32
	var ay, A, aI, az, aJ int32
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+196))
	if aB == 0 {
		goto a
	}
	aC = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if aC != 0 {
		goto a
	}
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+24))
	if aF != aD+3486 {
		goto a
	}
	aG = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if aG != 0 {
		goto z
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto e
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto f
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto g
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		goto h
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if i == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		goto i
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	if R != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto j
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if k == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < U {
		goto k
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = V
	if V != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		goto l
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if o == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto n
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if p == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if q == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto p
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if r == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if s == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if t == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ak {
		goto s
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = al
	if al != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if u == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < am {
		goto t
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = an
	if an != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if v == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ao {
		goto u
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ap
	if ap != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if w == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aq {
		goto v
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ar
	if ar != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if x == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	as = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < as {
		goto w
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = at
	if at != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if y == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < au {
		goto x
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = av
	if av != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if z == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aw {
		goto y
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ax
	if ax != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	aH = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[23])))
	if 7 < A {
		goto A
	}
	aI = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	if aI != 112 {
		goto A
	}
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[23]))) = A + 1
	*(*int32)(unsafe.Add(a, uint32(az+965924+A<<2)+uint32(_consts[24]))) = l0
	return
z:
	return
A:
	aJ = *(*int32)(unsafe.Add(a, uint32(ay)+160))
	m.T0[aJ].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto z
}
func Fn8465(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aY, d1, b, f, d2, d3, aZ, d4, d5, d6, a0, d7, as, d8, O, a1 int32
	var a2, d9, ea, eb, a3, a4, x, ec, a5, ed, a6, ee, ef, y, a7, a8 int32
	var eg, eh, at, au, a9, ba, bb, bc, bd, H, P, be, av, C, bf, bg int32
	var bh, bi, ei, bj, aw, ej, bk, ek, el, bl, bm, bn, bo, I, bp, bq int32
	var em, en, Q, br, bs, bt, bu, bv, bw, eo, ah, bx, by, d, bz, ep int32
	var eq, bA, bB, ai, bC, er, bD, ax, bE, bF, R, es, et, eu, ev, bG int32
	var bH, bI, ew, ex, ey, aj, bJ, ay, bK, bL, bM, az, S, T, bN, bO int32
	var g, bP, bQ, ez, aA, t, D, eA, eB, bR, bS, bT, bU, bV, U, V int32
	var bW, eC, aB, eD, W, bX, bY, eE, eF, eG, bZ, aC, b0, b1, n, E int32
	var b2, eH, eI, eJ, eK, eL, eM, aD, aE, b3, b4, b5, b6, J, b7, X int32
	var b8, b9, eN, eO, ca, ak, cb, cc, cd, ce, cf, cg, ch, ci, Y, eP int32
	var eQ, eR, eS, cj, ck, eT, cl, cm, eU, eV, cn, aF, eW, co, eX, eY int32
	var o, aG, cp, cq, eZ, e0, Z, cr, aH, cs, ct, cu, cv, cw, cx, aI int32
	var cy, cz, e1, cA, aJ, e2, cB, e3, e4, i, e5, e6, e7, cC, cD, cE int32
	var e8, aK, z, cF, aa, p, e9, cG, cH, aL, fa, aM, cI, al, cJ, cK int32
	var K, cL, cM, fb, fc, am, cN, cO, cP, cQ, cR, cS, fd, cT, cU, cV int32
	var fe, aN, ff, ab, cW, cX, fg, fh, fi, cY, A, fj, cZ, fk, c0, fl int32
	var fm, e, c1, c2, fn, c3, aO, fo, c4, fp, fq, j, c5, fr, fs, c6 int32
	var c7, c8, ft, an, aP, c9, h, k, ac, fu, fv, fw, fx, fy, da, fz int32
	var fA, db, fB, fC, fD, fE, dc, ad, dd, de, df, dg, dh, di, dj, dk int32
	var dl, ao, dm, dn, aQ, do, dp, aR, dq, fF, B, fG, fH, aS, aT, dr int32
	var ds, dt, du, ae, L, dv, dw, aU, af, dx, dy, dz, dA, dB, dC, dD int32
	var dE, aV, dF, dG, dH, dI, fI, ap, dJ, dK, dL, dM, dN, dO, fJ, dP int32
	var dQ, fK, fL, fM, aW, aX, dR, l, q, r, s, dS, dT, u, v, w int32
	var dU, dV, F, G, aq, ar, dW, dX, c, fN, dY, ag, N, fO, dZ, d0 int32
	_, _, _ = ev, ey, fM
	aY = 0
	d1 = m.G0
	b = d1 - 80
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aY
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch d2 {
	case 0:
		goto as
	case 1:
		goto at
	case 2:
		goto au
	case 3:
		goto av
	case 4:
		goto aw
	default:
		dZ = b
		d0 = aY
	}
ax:
	m.G0 = dZ + 80
	return d0
e:
	fO = *(*int32)(unsafe.Add(a, uint32(N)+76))
	dZ = N
	d0 = fO
	goto ax
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8178(m, l0)
	a = m.M
	N = ag
	goto e
a:
	fN = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if fN == 0 {
		ag = b
		goto f
	}
	Fn8430(m, 0)
	a = m.M
	dY = m.G1
	Fn8167(m, dY+50855, c, dY+1010)
	a = m.M
	ag = b
	goto f
v:
	dW = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dW {
		c = aq
		goto a
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dX
	if dX != 0 {
		c = aq
		goto a
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	c = aq
	goto a
d:
	if G == 0 {
		c = F
		goto a
	}
	aq = F
	ar = G
	goto v
c:
	dU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dU {
		F = v
		G = w
		goto d
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dV
	if dV != 0 {
		F = v
		G = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	F = v
	G = w
	goto d
b:
	dS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dS {
		goto w
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dT
	if dT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	if q == 0 {
		F = r
		G = s
		goto d
	}
	u = q
	v = r
	w = s
	goto c
j:
	dR = 0
	l = aW
	q = dR
	r = aX
	s = dR
	goto b
x:
	dM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dM {
		goto y
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dN
	if dN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	dO = 250
	fJ = Fn8439(m)
	a = m.M
	if fJ != 0 {
		F = dO
		G = t
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dL
	dP = m.G1
	if t != 0 {
		goto ay
	}
	dQ = 29282
az:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dP + dQ
	fK = m.G34
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_Format(m, fL, dP+56102, b+32)
	a = m.M
	F = dO
	G = t
	goto d
aA:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ap == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dJ {
		goto k
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dK
	if dK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	N = b
	goto e
g:
	dH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < dI {
		ag = b
		goto f
	}
	fI = m.G5
	*(*int32)(unsafe.Add(a, uint32(fI))) = dI + 1
	ag = b
	goto f
z:
	aR = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dq = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dq {
		B = aR
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = dq + 1
	fF = *(*int32)(unsafe.Add(a, uint32(f)+16))
	B = fF
aB:
	fG = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fH = m.G32
	if fG == fH {
		goto aC
	}
	ae = B
	L = 0
	dv = b + 52
	dw = -2147483648
aD:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = L
	af = Fn8160(m, ae, dv, dw, aU)
	a = m.M
	if L == aU {
		goto l
	}
	dx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dx {
		goto l
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dy
	if dy != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
l:
	dz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dz {
		goto A
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dA
	if dA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
A:
	dB = 258
	if af == 0 {
		c = dB
		goto a
	}
	dC = Fn8429(m, l0, af, b+76)
	a = m.M
	dD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dD {
		goto B
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dE
	if dE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
B:
	if dC == 1 {
		goto aA
	}
	if dC != 0 {
		c = dB
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+76))
	dF = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dF {
		goto g
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = dG
	if dG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	goto g
C:
	if i != 0 {
		goto aE
	}
	c = 255
	goto a
aF:
	e4 = m.Env.PyObject_GetAttr(m, aJ, cA)
	a = m.M
	i = e4
	goto C
aG:
	Fn8189(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	N = b
	goto e
D:
	e1 = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[25])))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	e2 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(e2)+72))
	if cB == 0 {
		goto aF
	}
	e3 = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, aJ, cA)
	a = m.M
	i = e3
	goto C
m:
	bz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ep = m.G13
	if bz == ep {
		goto aH
	}
	eq = m.G11
	if bz != eq {
		goto aI
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bA != 2 {
		R = bA
		goto E
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bC {
		bD = bB
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bC + 1
	er = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bD = er
aJ:
	ax = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bE <= 1073741823 {
		bL = bE
		bM = ai
		az = ax
		goto F
	}
	S = ai
	T = ax
G:
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bN {
		U = S
		V = T
		goto h
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bO
	if bO == 0 {
		bT = d
		bU = S
		bV = T
		goto H
	}
	U = S
	V = T
h:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = U
	bW = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[26])))
	aB = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[27])))
	eD = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, eC, aB, eD)
	a = m.M
	if W == 0 {
		goto aK
	}
	bX = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bX {
		n = W
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bX + 1
	n = W
I:
	E = m.Env.PyDict_New(m)
	a = m.M
	if E != 0 {
		goto aL
	}
	aq = 251
	ar = n
	goto v
n:
	ec = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[28])))
	ed = *(*int32)(unsafe.Add(a, uint32(x)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(ed)+72))
	if a6 == 0 {
		goto aM
	}
	ee = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, x, a5)
	a = m.M
	y = ee
aN:
	if y != 0 {
		goto aO
	}
	u = x
	v = 249
	w = 0
	goto c
aw:
	if l2 != 0 {
		goto g
	}
	c = 258
	goto a
av:
	if l2 != 0 {
		goto z
	}
	c = 257
	goto a
au:
	if l2 != 0 {
		goto D
	}
	c = 254
	goto a
at:
	if l2 != 0 {
		goto aP
	}
	c = 250
	goto a
as:
	d3 = m.G5
	if l2 == d3 {
		goto aQ
	}
	aZ = 248
	if l2 == 0 {
		c = aZ
		goto a
	}
	d4 = m.G1
	d5 = m.G16
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	m.Env.PyErr_SetString(m, d6, d4+68829)
	a = m.M
	c = aZ
	goto a
aQ:
	a0 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[26])))
	as = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[29])))
	d8 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, d7, as, d8)
	a = m.M
	if O == 0 {
		goto aR
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a1 {
		x = O
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = a1 + 1
	x = O
	goto n
aR:
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto J
	}
	d9 = m.G20
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_GivenExceptionMatches(m, a2, ea)
	a = m.M
	if eb != 0 {
		goto aS
	}
	c = 249
	goto a
J:
	a3 = Fn8170(m, as)
	a = m.M
	if a3 != 0 {
		x = a3
		goto n
	}
	c = 249
	goto a
aS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
aP:
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < a4 {
		d = l2
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = a4 + 1
	d = l2
	goto m
aM:
	ef = m.Env.PyObject_GetAttr(m, x, a5)
	a = m.M
	y = ef
	goto aN
aO:
	a7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a7 {
		goto K
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a8
	if a8 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
K:
	eg = *(*int32)(unsafe.Add(a, uint32(y)+4))
	eh = m.G32
	if eg == eh {
		goto aT
	}
	bd = b + 52
	H = 0
	P = y
	be = -2147483648
aU:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H
	C = Fn8160(m, P, bd, be, av)
	a = m.M
	if H == av {
		goto o
	}
	bf = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bf {
		goto o
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bg
	if bg != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
o:
	bh = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bh {
		goto L
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bi
	if bi != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
L:
	if C != 0 {
		goto aV
	}
	c = 249
	goto a
aT:
	at = *(*int32)(unsafe.Add(a, uint32(y)+8))
	au = *(*int32)(unsafe.Add(a, uint32(y)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a9 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a9 + 1
aW:
	ba = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ba {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = ba + 1
aX:
	bb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bb {
		goto M
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bc
	if bc != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
M:
	bd = b + 48
	H = au
	P = at
	be = 1
	goto aU
aV:
	ei = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[30])))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ej = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(ej)+76))
	if bk == 0 {
		goto aY
	}
	ek = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, aw, bj, C)
	a = m.M
	bl = ek
aZ:
	bm = 0
	if bm <= bl {
		goto a0
	}
	l = C
	q = bm
	r = 249
	s = 0
	goto b
aY:
	el = m.Env.PyObject_SetAttr(m, aw, bj, C)
	a = m.M
	bl = el
	goto aZ
a0:
	bn = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bn {
		goto N
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bo
	if bo != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
N:
	I = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bp {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bp + 1
a1:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bq
	em = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	Q = m.Env.PyObject_VectorcallMethod(m, en, b+48, int32(-2147483647), bq)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < br {
		goto O
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bs
	if bs != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
O:
	bt = 250
	if Q == 0 {
		c = bt
		goto a
	}
	bu = Fn8429(m, l0, Q, b+76)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bv {
		goto P
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bw
	if bw != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
P:
	if bu == 1 {
		goto a2
	}
	if bu != 0 {
		c = bt
		goto a
	}
	eo = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	d = eo
	goto m
a2:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ah == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bx = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bx {
		goto p
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = by
	if by != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	N = b
	goto e
a3:
	aC = 250
	b0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b0 {
		u = g
		v = aC
		w = t
		goto c
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b1
	if b1 != 0 {
		u = g
		v = aC
		w = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	u = g
	v = aC
	w = t
	goto c
H:
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	U = bU
	V = bV
	goto h
a4:
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bP {
		goto Q
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bQ
	if bQ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Q:
	ez = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(ez)+112))
	t = m.T0[aA].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if t != 0 {
		goto a5
	}
	dL = 0
	goto x
R:
	aW = d
	aX = 250
	goto j
aI:
	g = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if g != 0 {
		goto a4
	}
	goto R
F:
	*(*int32)(unsafe.Add(a, uint32(az))) = bL + 1
	S = bM
	T = az
	goto G
a6:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bJ {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bJ + 1
a7:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bK = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741824 <= bK {
		S = aj
		T = ay
		goto G
	}
	bL = bK
	bM = aj
	az = ay
	goto F
E:
	if R < 3 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	es = m.G1
	et = m.G34
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = m.Env.PyErr_Format(m, eu, es+107363, b)
	a = m.M
	goto R
aH:
	bF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bF == 2 {
		goto a6
	}
	R = bF
	goto E
a8:
	bG = 0
	if R < bG {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R
	bH = m.G1
	if R == 1 {
		goto ba
	}
	bI = 29282
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bH + bI
	ew = m.G34
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_Format(m, ex, bH+56102, b+16)
	a = m.M
a9:
	l = d
	q = bG
	r = 250
	s = 0
	goto b
ba:
	bI = 107899
	goto bb
a5:
	D = m.T0[aA].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if D == 0 {
		dL = 1
		goto x
	}
	eA = m.T0[aA].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	eB = Fn8436(m, eA, 2)
	a = m.M
	if eB < 0 {
		goto a3
	}
	bR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bR {
		U = t
		V = D
		goto h
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bS
	if bS != 0 {
		U = t
		V = D
		goto h
	}
	bT = g
	bU = t
	bV = D
	goto H
aK:
	bY = m.Env.PyErr_Occurred(m)
	a = m.M
	if bY == 0 {
		goto S
	}
	eE = m.G20
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = m.Env.PyErr_GivenExceptionMatches(m, bY, eF)
	a = m.M
	if eG != 0 {
		goto bc
	}
	c = 251
	goto a
S:
	bZ = Fn8170(m, aB)
	a = m.M
	if bZ != 0 {
		n = bZ
		goto I
	}
	c = 251
	goto a
bc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
aL:
	b2 = 0
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[32])))
	eJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	eK = m.Env.PyDict_SetItem(m, E, eI, eJ)
	a = m.M
	if !(b2 <= eK) {
		u = E
		v = 251
		w = n
		goto c
	}
	eL = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eM = m.G32
	if eL == eM {
		goto bd
	}
	J = b2
	b7 = -2147483645
	X = n
	b8 = b + 48 | 4
be:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	b9 = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eO
	ca = 0
	ak = Fn8160(m, X, b8, b7, ca)
	a = m.M
	if J == ca {
		goto q
	}
	cb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cb {
		goto q
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cc
	if cc != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
q:
	cd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cd {
		goto T
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ce
	if ce != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
T:
	cf = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cf {
		goto U
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cg
	if cg != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
U:
	if ak != 0 {
		goto bf
	}
	c = 251
	goto a
bd:
	aD = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(n)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < b3 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = b3 + 1
bg:
	b4 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < b4 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = b4 + 1
bh:
	b5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b5 {
		goto V
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b6
	if b6 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
V:
	J = aE
	b7 = 4
	X = aD
	b8 = b + 48
	goto be
bf:
	ch = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ch {
		goto W
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ci
	if ci != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
W:
	Y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	eP = m.G26
	if Y == eP {
		goto X
	}
	eQ = m.G14
	if Y == eQ {
		goto X
	}
	eR = m.G5
	if Y != eR {
		goto bi
	}
X:
	eS = m.G26
	ck = base.B2i32(Y == eS)
bj:
	if ck == 0 {
		goto bk
	}
	eT = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < cm {
		goto bl
	}
	eU = m.G5
	*(*int32)(unsafe.Add(a, uint32(eU))) = cm + 1
bl:
	Fn8127(m, eT)
	a = m.M
	ag = b
	goto f
bi:
	cj = m.Env.PyObject_IsTrue(m, Y)
	a = m.M
	if 0 <= cj {
		ck = cj
		goto bj
	}
	c = 252
	goto a
bk:
	eV = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[30])))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	co = *(*int32)(unsafe.Add(a, uint32(eW)+72))
	if co == 0 {
		goto bm
	}
	eX = m.T0[co].(func(*base.Module, int32, int32) int32)(m, aF, cn)
	a = m.M
	o = eX
bn:
	aG = 254
	if o == 0 {
		c = aG
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cp {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cp + 1
bo:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cq
	eZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o
	Z = m.Env.PyObject_VectorcallMethod(m, e0, b+48, int32(-2147483647), cq)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cr {
		goto r
	}
	aH = cr + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aH
	if aH != 0 {
		ct = aH
		goto bp
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cs {
		goto r
	}
	ct = cs
bp:
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cu
	if cu != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	if Z == 0 {
		c = aG
		goto a
	}
	cv = Fn8429(m, l0, Z, b+76)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cw {
		goto Y
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cx
	if cx != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
Y:
	if cv == 1 {
		goto aG
	}
	if cv != 0 {
		c = aG
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cy = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cy {
		goto Z
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = cz
	if cz != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto D
bm:
	eY = m.Env.PyObject_GetAttr(m, aF, cn)
	a = m.M
	o = eY
	goto bn
aE:
	e5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e6 = m.G11
	if e5 != e6 {
		goto aa
	}
	e7 = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, i)
	a = m.M
	if e7 == 0 {
		goto aa
	}
	cC = *(*int32)(unsafe.Add(a, uint32(i)))
	if cC <= 1073741823 {
		goto bq
	}
	p = i
i:
	e9 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if e9 < 1 {
		goto ab
	}
	cG = 0
	cH = cG
	aL = cG
br:
	fa = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(fa+aL)))
	cI = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cI {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cI + 1
bs:
	al = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aM
	if al == 0 {
		goto s
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cJ {
		goto s
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cK
	if cK != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
s:
	K = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cL {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cL + 1
bt:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cM
	fb = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K
	am = m.Env.PyObject_VectorcallMethod(m, fc, b+48, int32(-2147483647), cM)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cN {
		goto ac
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cO
	if cO != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ac:
	if am != 0 {
		goto bu
	}
	cP = 0
	l = p
	q = cP
	r = 256
	s = cP
	goto b
ad:
	if 1073741823 < aK {
		goto ae
	}
	cF = aK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cF
	if cF != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ae:
	aa = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aa {
		p = z
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aa + 1
	if aa == 1073741823 {
		p = z
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aa
	if aa != 0 {
		p = z
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	p = z
	goto i
aa:
	cE = m.Env.PySequence_List(m, i)
	a = m.M
	if cE != 0 {
		goto bv
	}
	aW = i
	aX = 255
	goto j
bq:
	cD = cC + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = cD
	aK = cD
	z = i
	goto ad
bv:
	e8 = *(*int32)(unsafe.Add(a, uint32(i)))
	aK = e8
	z = cE
	goto ad
ab:
	cT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cT {
		goto af
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cU
	if cU != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
af:
	cV = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[26])))
	aN = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[29])))
	ff = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, fe, aN, ff)
	a = m.M
	if ab == 0 {
		goto bw
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cW {
		A = ab
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cW + 1
	A = ab
ag:
	fj = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[37])))
	fk = *(*int32)(unsafe.Add(a, uint32(A)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(fk)+72))
	if c0 == 0 {
		goto bx
	}
	fl = m.T0[c0].(func(*base.Module, int32, int32) int32)(m, A, cZ)
	a = m.M
	e = fl
by:
	if e != 0 {
		goto bz
	}
	aW = A
	aX = 257
	goto j
bu:
	cQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cQ {
		goto ah
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cR
	if cR != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ah:
	cS = cH + 1
	fd = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if cS < fd {
		cH = cS
		aL = aL + 4
		goto br
	}
	goto ab
bw:
	cX = m.Env.PyErr_Occurred(m)
	a = m.M
	if cX == 0 {
		goto ai
	}
	fg = m.G20
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = m.Env.PyErr_GivenExceptionMatches(m, cX, fh)
	a = m.M
	if fi != 0 {
		goto bA
	}
	c = 257
	goto a
ai:
	cY = Fn8170(m, aN)
	a = m.M
	if cY != 0 {
		A = cY
		goto ag
	}
	c = 257
	goto a
bA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ai
bx:
	fm = m.Env.PyObject_GetAttr(m, A, cZ)
	a = m.M
	e = fm
	goto by
bz:
	c1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c1 {
		goto aj
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c2
	if c2 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aj:
	fn = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[25])))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+12))
	fo = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(fo)+72))
	if c4 == 0 {
		goto bB
	}
	fp = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, aO, c3)
	a = m.M
	j = fp
bC:
	c5 = 257
	if j != 0 {
		goto bD
	}
	u = e
	v = c5
	w = 0
	goto c
bB:
	fq = m.Env.PyObject_GetAttr(m, aO, c3)
	a = m.M
	j = fq
	goto bC
bD:
	fr = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fs = m.G13
	if fr != fs {
		goto bE
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if c6 <= 1073741823 {
		goto bF
	}
	h = j
t:
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		u = e
		v = c5
		w = h
		goto c
	}
	ac = 257
	fu = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[38])))
	fw = m.G26
	fx = m.Env.PyDict_SetItem(m, k, fv, fw)
	a = m.M
	if fx < 0 {
		l = k
		q = e
		r = ac
		s = h
		goto b
	}
	fy = *(*int32)(unsafe.Add(a, uint32(e)+4))
	da = *(*int32)(unsafe.Add(a, uint32(fy)+64))
	if da == 0 {
		goto bG
	}
	fz = m.G1
	fA = m.Env.Py_EnterRecursiveCall(m, fz+14230)
	a = m.M
	if fA != 0 {
		l = k
		q = e
		r = ac
		s = h
		goto b
	}
	db = m.T0[da].(func(*base.Module, int32, int32, int32) int32)(m, e, h, k)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if db != 0 {
		ad = db
		goto ak
	}
	fB = m.Env.PyErr_Occurred(m)
	a = m.M
	if fB != 0 {
		l = k
		q = e
		r = ac
		s = h
		goto b
	}
	fC = m.G1
	fD = m.G24
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	m.Env.PyErr_SetString(m, fE, fC+53532)
	a = m.M
	l = k
	q = e
	r = ac
	s = h
	goto b
al:
	if 1073741823 < aP {
		h = an
		goto t
	}
	c9 = aP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c9
	if c9 != 0 {
		h = an
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	h = an
	goto t
bE:
	c8 = m.Env.PySequence_Tuple(m, j)
	a = m.M
	if c8 != 0 {
		goto bH
	}
	l = j
	q = e
	r = 257
	s = 0
	goto b
bF:
	c7 = c6 + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = c7
	an = j
	aP = c7
	goto al
bH:
	ft = *(*int32)(unsafe.Add(a, uint32(j)))
	an = c8
	aP = ft
	goto al
ak:
	dd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dd {
		goto am
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = de
	if de != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
am:
	df = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < df {
		goto an
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dg
	if dg != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
an:
	dh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dh {
		goto ao
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = di
	if di != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ao:
	dj = Fn8429(m, l0, ad, b+76)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dk {
		goto ap
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dl
	if dl != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ap:
	if dj == 1 {
		goto bI
	}
	if dj == 0 {
		goto bJ
	}
	c = 257
	goto a
bG:
	dc = m.Env.PyObject_Call(m, e, h, k)
	a = m.M
	if dc == 0 {
		l = k
		q = e
		r = ac
		s = h
		goto b
	}
	ad = dc
	goto ak
bJ:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	do = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < do {
		goto aq
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dp
	if dp != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto z
bI:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ao == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dm = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dm {
		goto u
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dn
	if dn != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	N = b
	goto e
aC:
	aS = *(*int32)(unsafe.Add(a, uint32(B)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(B)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dr {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = dr + 1
bK:
	ds = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ds {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = ds + 1
bL:
	dt = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dt {
		goto ar
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = du
	if du != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ar:
	ae = aS
	L = aT
	dv = b + 48
	dw = 1
	goto aD
ay:
	dQ = 107899
	goto az
}
func Fn8470(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a3, d8, b, d, d9, ea, a4, eb, ec, ed, ee, ef, a5, eg, az, eh int32
	var K, a6, a7, ei, ej, ek, a8, a9, o, ba, bb, z, bc, bd, el, em int32
	var be, bf, bg, aA, bh, bi, bj, en, aB, eo, L, bk, bl, ep, eq, er int32
	var bm, es, et, eu, ev, ew, f, bn, ex, aC, ey, N, bo, bp, ez, eA int32
	var eB, bq, j, eC, br, eD, bs, eE, eF, k, bt, aD, bu, bv, eG, eH int32
	var aE, aF, bw, bx, by, bz, A, u, bA, bB, eI, eJ, eK, v, bC, O int32
	var bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, eL, eM, aG, aH, bN, bO int32
	var bP, bQ, B, P, bR, bS, eN, eO, bT, Q, bU, bV, bW, bX, bY, bZ int32
	var b0, b1, b2, b3, eP, ak, b4, b5, e, b6, eQ, eR, b7, b8, al, b9 int32
	var eS, ca, aI, cb, cc, R, eT, eU, eV, eW, cd, ce, cf, eX, eY, eZ int32
	var am, cg, aJ, ch, ci, cj, aK, S, T, ck, cl, g, cm, cn, e0, aL int32
	var w, U, co, e1, e2, cp, cq, cr, cs, ct, i, V, cu, cv, e3, e4 int32
	var p, cw, cx, cy, cz, cA, e5, e6, e7, q, e8, cB, e9, cC, fa, fb int32
	var h, cD, cE, aM, cF, fc, fd, cG, fe, ff, fg, r, aN, cH, cI, aO int32
	var an, cJ, cK, fh, cL, fi, C, ao, cM, cN, fj, aP, fk, W, fl, fm int32
	var aQ, aR, cO, cP, cQ, cR, aS, X, cS, cT, Y, cU, cV, cW, cX, cY int32
	var cZ, c0, c1, fn, c2, c3, fo, c4, fp, fq, c5, fr, c6, c7, fs, aT int32
	var ft, Z, c8, c9, fu, fv, fw, da, x, y, db, dc, l, fx, fy, aU int32
	var aV, dd, de, df, dg, aa, dh, D, di, fz, fA, fB, dj, s, dk, dl int32
	var dm, dn, do, dp, dq, fC, ap, aW, dr, fD, ds, dt, du, ab, fE, fF int32
	var fG, fH, dv, dw, fI, fJ, t, fK, dx, fL, dy, fM, fN, n, dz, dA int32
	var fO, fP, aX, aY, dB, dC, dD, dE, ac, aZ, dF, dG, fQ, dH, dI, dJ int32
	var dK, dL, dM, a0, fR, E, F, G, H, I, dN, dO, dP, dQ, dR, fS int32
	var dS, dT, fT, fU, fV, ad, ae, af, ag, aq, dU, dV, ar, as, J, at int32
	var au, av, aw, dW, dX, ah, a1, a2, ai, aj, dY, dZ, d0, d1, d2, d3 int32
	var ax, ay, d4, d5, c, fW, d6, fX, d7 int32
	_, _, _, _ = ew, eW, eZ, fV
	a3 = 0
	d8 = m.G0
	b = d8 - 96
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a3
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch d9 {
	case 0:
		goto am
	case 1:
		goto an
	default:
		d7 = a3
	}
ao:
	m.G0 = b + 96
	return d7
u:
	fX = *(*int32)(unsafe.Add(a, uint32(b)+92))
	d7 = fX
	goto ao
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8178(m, l0)
	a = m.M
	goto u
a:
	fW = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if fW == 0 {
		goto b
	}
	Fn8430(m, 0)
	a = m.M
	d6 = m.G1
	Fn8167(m, d6+47241, c, d6+1010)
	a = m.M
	goto b
v:
	d4 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < d4 {
		c = ax
		goto a
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = d5
	if d5 != 0 {
		c = ax
		goto a
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	c = ax
	goto a
w:
	if aj == 0 {
		goto i
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dY {
		goto i
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dZ
	if dZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
i:
	if ai == 0 {
		goto j
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < d0 {
		goto j
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = d1
	if d1 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
j:
	if ah == 0 {
		goto k
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < d2 {
		goto k
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = d3
	if d3 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
k:
	if a2 == 0 {
		c = a1
		goto a
	}
	ax = a1
	ay = a2
	goto v
d:
	dW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dW {
		goto x
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dX
	if dX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
x:
	ah = as
	a1 = at
	a2 = au
	ai = av
	aj = aw
	goto w
y:
	ar = 0
	as = ar
	J = dU
	at = dV
	au = ar
	av = ar
	aw = ar
	goto d
z:
	dU = f
	dV = 289
	goto y
e:
	aq = 0
	if ad != 0 {
		as = aq
		J = ad
		at = ae
		au = af
		av = aq
		aw = ag
		goto d
	}
	ah = aq
	a1 = ae
	a2 = af
	ai = aq
	aj = ag
	goto w
A:
	dQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dQ {
		goto B
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dR
	if dR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	fS = Fn8439(m)
	a = m.M
	if fS != 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dP
	dS = m.G1
	if w != 0 {
		goto aq
	}
	dT = 29282
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dS + dT
	fT = m.G34
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = m.Env.PyErr_Format(m, fU, dS+56102, b+48)
	a = m.M
ap:
	ad = w
	ae = 289
	af = 0
	ag = 0
	goto e
f:
	dN = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dN {
		ad = E
		ae = F
		af = G
		ag = I
		goto e
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dO
	if dO != 0 {
		ad = E
		ae = F
		af = G
		ag = I
		goto e
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	ad = E
	ae = F
	af = G
	ag = I
	goto e
l:
	fx = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fy = m.G32
	if fx == fy {
		goto as
	}
	aa = l
	dh = b + 64 | 4
	D = 0
	di = -2147483645
at:
	fz = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fz
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	fA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fB
	dj = 0
	s = Fn8160(m, aa, dh, di, dj)
	a = m.M
	if D == dj {
		goto m
	}
	dk = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dk {
		goto m
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dl
	if dl != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	dm = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dm {
		goto C
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dn
	if dn != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
C:
	if s != 0 {
		goto au
	}
	c = 294
	goto a
c:
	db = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < db {
		c = y
		goto a
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dc
	if dc != 0 {
		c = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	c = y
	goto a
av:
	c7 = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[26])))
	aT = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[43])))
	ft = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, fs, aT, ft)
	a = m.M
	if Z == 0 {
		goto aw
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c8 {
		l = Z
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = c8 + 1
	l = Z
	goto l
ax:
	an = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cJ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cJ {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cJ + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	cK = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fh
	cL = 0
	fi = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[45])))
	C = m.Env.PyObject_VectorcallMethod(m, fi, b+64, int32(-2147483646), cL)
	a = m.M
	Fn8127(m, an)
	a = m.M
	if C != 0 {
		goto az
	}
	E = r
	F = aN
	G = 0
	H = h
	I = cL
	goto f
D:
	aO = 0
	E = aO
	F = cH
	G = aO
	H = cI
	I = aO
	goto f
n:
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eQ = m.G13
	if b6 == eQ {
		goto aA
	}
	eR = m.G11
	if b6 != eR {
		goto aB
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b7 != 2 {
		R = b7
		goto E
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	al = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < b9 {
		ca = b8
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = b9 + 1
	eS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ca = eS
aC:
	aI = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(aI)))
	if cb <= 1073741823 {
		ci = al
		cj = cb
		aK = aI
		goto F
	}
	S = al
	T = aI
G:
	ck = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ck {
		i = S
		V = T
		goto g
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cl
	if cl == 0 {
		cr = e
		cs = S
		ct = T
		goto H
	}
	i = S
	V = T
g:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = i
	cu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cu {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cu + 1
aD:
	cv = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	p = m.Env.PyObject_VectorcallMethod(m, e4, b+64, int32(-2147483646), int32(0))
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cw {
		goto I
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cx
	if cx != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	if p != 0 {
		goto aE
	}
	c = 290
	goto a
o:
	bn = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[26])))
	aC = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[40])))
	ey = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, ex, aC, ey)
	a = m.M
	if N == 0 {
		goto aF
	}
	bo = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bo {
		j = N
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bo + 1
	j = N
J:
	eC = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[41])))
	eD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(eD)+72))
	if bs == 0 {
		goto aG
	}
	eE = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, j, br)
	a = m.M
	k = eE
aH:
	bt = 289
	if k != 0 {
		goto aI
	}
	aD = 0
	as = j
	J = f
	at = bt
	au = aD
	av = aD
	aw = aD
	goto d
K:
	x = o
	y = 288
	goto c
aJ:
	es = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = es
	et = m.G1
	eu = m.G16
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_Format(m, ev, et+38654, b)
	a = m.M
	goto K
h:
	bj = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[26])))
	aB = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[39])))
	eo = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, en, aB, eo)
	a = m.M
	if L == 0 {
		goto aK
	}
	bk = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bk {
		f = L
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bk + 1
	f = L
	goto o
p:
	ba = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+112))
	if bb == 0 {
		goto aJ
	}
	z = m.T0[bb].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if z != 0 {
		goto aL
	}
	Fn8471(m)
	a = m.M
	goto K
an:
	if l2 != 0 {
		goto aM
	}
	c = 289
	goto a
am:
	ea = m.G5
	if l2 == ea {
		goto aN
	}
	a4 = 286
	if l2 == 0 {
		c = a4
		goto a
	}
	eb = m.G1
	ec = m.G16
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	m.Env.PyErr_SetString(m, ed, eb+68829)
	a = m.M
	c = a4
	goto a
aN:
	ee = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ef = m.G5
	if ee != ef {
		goto h
	}
	a5 = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[26])))
	az = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[47])))
	eh = *(*int32)(unsafe.Add(a, uint32(az)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, eg, az, eh)
	a = m.M
	if K == 0 {
		goto aO
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a6 {
		o = K
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a6 + 1
	o = K
	goto p
aO:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto L
	}
	ei = m.G20
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_GivenExceptionMatches(m, a7, ej)
	a = m.M
	if ek != 0 {
		goto aP
	}
	c = 288
	goto a
L:
	a8 = Fn8170(m, az)
	a = m.M
	if a8 != 0 {
		o = a8
		goto p
	}
	c = 288
	goto a
aP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
aM:
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < a9 {
		e = l2
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = a9 + 1
	e = l2
	goto n
aL:
	bc = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bc {
		goto M
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bd
	if bd != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
M:
	el = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[48])))
	be = Fn8472(m, z, em)
	a = m.M
	if be == 0 {
		cH = 288
		cI = z
		goto D
	}
	bf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bf {
		goto N
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bg
	if bg != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
N:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = be
	bh = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bh {
		goto h
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = bi
	if bi != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	goto h
aK:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto O
	}
	ep = m.G20
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_GivenExceptionMatches(m, bl, eq)
	a = m.M
	if er != 0 {
		goto aQ
	}
	c = 289
	goto a
O:
	bm = Fn8170(m, aB)
	a = m.M
	if bm != 0 {
		f = bm
		goto o
	}
	c = 289
	goto a
aQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
aF:
	bp = m.Env.PyErr_Occurred(m)
	a = m.M
	if bp == 0 {
		goto aR
	}
	ez = m.G20
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = m.Env.PyErr_GivenExceptionMatches(m, bp, eA)
	a = m.M
	if eB == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aR:
	bq = Fn8170(m, aC)
	a = m.M
	if bq == 0 {
		goto z
	}
	j = bq
	goto J
aG:
	eF = m.Env.PyObject_GetAttr(m, j, br)
	a = m.M
	k = eF
	goto aH
aI:
	bu = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bu {
		goto P
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bv
	if bv != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	eG = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eH = m.G32
	if eG == eH {
		goto aS
	}
	A = k
	u = 0
	bA = b + 68
	bB = -2147483647
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	eI = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eJ
	eK = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[42])))
	if v == 0 {
		bK = A
		bL = u
		goto aU
	}
	bC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bC {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bC + 1
aV:
	O = m.Env.PyObject_Vectorcall(m, A, bA, bB, v)
	a = m.M
	if u == 0 {
		goto q
	}
	bD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bD {
		goto q
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bE
	if bE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	bF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bF {
		goto Q
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bG
	if bG != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	bH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bH {
		goto R
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bI
	if bI != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
R:
	if O != 0 {
		goto aW
	}
	bJ = 0
	bK = bJ
	bL = bJ
aU:
	bM = 0
	as = bM
	J = f
	at = bt
	au = bK
	av = bL
	aw = bM
	goto d
aS:
	aE = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bw {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bw + 1
aX:
	bx = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bx {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bx + 1
aY:
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < by {
		goto S
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bz
	if bz != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
S:
	A = aE
	u = aF
	bA = b + 64
	bB = 2
	goto aT
aW:
	eL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eM = m.G32
	if eL == eM {
		goto aZ
	}
	B = 0
	P = f
	bR = b + 64 | 4
	bS = -2147483645
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	eN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eO
	bT = 0
	Q = Fn8160(m, P, bR, bS, bT)
	a = m.M
	if B == bT {
		goto r
	}
	bU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bU {
		goto r
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bV
	if bV != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	bW = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bW {
		goto T
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bX
	if bX != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
T:
	bY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bY {
		goto U
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bZ
	if bZ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
U:
	b0 = 289
	if Q == 0 {
		c = b0
		goto a
	}
	b1 = Fn8429(m, l0, Q, b+92)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b2 {
		goto V
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b3
	if b3 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
V:
	if b1 == 1 {
		goto a1
	}
	if b1 != 0 {
		c = b0
		goto a
	}
	eP = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	e = eP
	goto n
aZ:
	aG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bN {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bN + 1
a2:
	bO = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bO {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bO + 1
a3:
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bP {
		goto W
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bQ
	if bQ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
W:
	B = aH
	P = aG
	bR = b + 64
	bS = 4
	goto a0
a1:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ak == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < b4 {
		goto s
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = b5
	if b5 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto u
H:
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
	i = cs
	V = ct
	goto g
aB:
	g = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if g != 0 {
		goto a4
	}
	x = e
	y = 289
	goto c
F:
	*(*int32)(unsafe.Add(a, uint32(aK))) = cj + 1
	S = ci
	T = aK
	goto G
a5:
	am = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cg {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cg + 1
a6:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ch = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741824 <= ch {
		S = am
		T = aJ
		goto G
	}
	ci = am
	cj = ch
	aK = aJ
	goto F
E:
	if R < 3 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	eT = m.G1
	eU = m.G34
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_Format(m, eV, eT+107363, b+16)
	a = m.M
	x = e
	y = 289
	goto c
aA:
	cc = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cc == 2 {
		goto a5
	}
	R = cc
	goto E
a7:
	cd = 289
	if R < 0 {
		x = e
		y = cd
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R
	ce = m.G1
	if R == 1 {
		goto a8
	}
	cf = 29282
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ce + cf
	eX = m.G34
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = m.Env.PyErr_Format(m, eY, ce+56102, b+32)
	a = m.M
	x = e
	y = cd
	goto c
a8:
	cf = 107899
	goto a9
a4:
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cm {
		goto X
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cn
	if cn != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
X:
	e0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(e0)+112))
	w = m.T0[aL].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if w == 0 {
		dP = 0
		goto A
	}
	U = m.T0[aL].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if U == 0 {
		dP = 1
		goto A
	}
	co = 0
	e1 = m.T0[aL].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	e2 = Fn8436(m, e1, 2)
	a = m.M
	if !(co <= e2) {
		E = w
		F = 289
		G = co
		H = g
		I = U
		goto f
	}
	cp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cp {
		i = w
		V = U
		goto g
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cq
	if cq != 0 {
		i = w
		V = U
		goto g
	}
	cr = g
	cs = w
	ct = U
	goto H
aE:
	cy = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cy {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cy + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = p
	cz = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cz {
		goto Y
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cA
	if cA != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Y:
	e5 = m.G5
	if p == e5 {
		goto av
	}
	e6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[49])))
	q = Fn8159(m, e7)
	a = m.M
	if q == 0 {
		c = 291
		goto a
	}
	e8 = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[50])))
	e9 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(e9)+72))
	if cC == 0 {
		goto bb
	}
	fa = m.T0[cC].(func(*base.Module, int32, int32) int32)(m, q, cB)
	a = m.M
	h = fa
bc:
	if h != 0 {
		goto bd
	}
	dU = q
	dV = 291
	goto y
bb:
	fb = m.Env.PyObject_GetAttr(m, q, cB)
	a = m.M
	h = fb
	goto bc
bd:
	cD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cD {
		goto Z
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cE
	if cE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Z:
	aM = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cF = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	fc = m.G9
	fd = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[51])))
	if cF == fc {
		goto be
	}
	fe = m.G10
	if cF != fe {
		goto bf
	}
be:
	ff = Fn8438(m, aM, cG)
	a = m.M
	r = ff
bg:
	aN = 291
	if r != 0 {
		goto ax
	}
	cH = aN
	cI = h
	goto D
bf:
	fg = m.Env.PyObject_GetItem(m, aM, cG)
	a = m.M
	r = fg
	goto bg
az:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cM {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cM + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	cN = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fj
	aP = 0
	fk = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[45])))
	W = m.Env.PyObject_VectorcallMethod(m, fk, b+64, int32(-2147483646), aP)
	a = m.M
	Fn8127(m, ao)
	a = m.M
	if W == aP {
		E = r
		F = aN
		G = C
		H = h
		I = aP
		goto f
	}
	fl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fm = m.G32
	if fl == fm {
		goto bi
	}
	aS = 0
	X = h
	cS = b + 64 | 4
	cT = -2147483645
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	Y = Fn8160(m, X, cS, cT, 0)
	a = m.M
	Fn8127(m, aS)
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cU {
		goto aa
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cV
	if cV != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aa:
	cW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cW {
		goto ab
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cX
	if cX != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ab:
	cY = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cY {
		goto ac
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cZ
	if cZ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ac:
	c0 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < c0 {
		goto ad
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = c1
	if c1 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ad:
	if Y != 0 {
		goto bk
	}
	c = 291
	goto a
bi:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cO {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cO + 1
bl:
	cP = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cP {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cP + 1
bm:
	cQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cQ {
		goto ae
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cR
	if cR != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ae:
	aS = aR
	X = aQ
	cS = b + 64
	cT = 4
	goto bj
bk:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = Y
	fn = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[53])))
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fo = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(fo)+76))
	if c4 == 0 {
		goto bn
	}
	fp = m.T0[c4].(func(*base.Module, int32, int32, int32) int32)(m, Y, c2, c3)
	a = m.M
	c5 = fp
bo:
	if 0 <= c5 {
		goto bp
	}
	c = 292
	goto a
bn:
	fq = m.Env.PyObject_SetAttr(m, Y, c2, c3)
	a = m.M
	c5 = fq
	goto bo
bp:
	fr = *(*int32)(unsafe.Add(a, uint32(d)+16))
	c6 = 0
	Fn8201(m, fr, c6, c6)
	a = m.M
	c = 293
	goto a
aw:
	c9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c9 == 0 {
		goto af
	}
	fu = m.G20
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = m.Env.PyErr_GivenExceptionMatches(m, c9, fv)
	a = m.M
	if fw != 0 {
		goto bq
	}
	c = 294
	goto a
af:
	da = Fn8170(m, aT)
	a = m.M
	if da != 0 {
		l = da
		goto l
	}
	c = 294
	goto a
bq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto af
as:
	aU = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dd {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = dd + 1
br:
	de = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < de {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = de + 1
bs:
	df = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < df {
		goto ag
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dg
	if dg != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ag:
	aa = aU
	dh = b + 64
	D = aV
	di = 4
	goto at
au:
	do = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < do {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = do + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = s
	dp = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dp {
		goto ah
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dq
	if dq != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ah:
	fC = m.G5
	if s == fC {
		goto bu
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+36))
	dr = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dr {
		ds = aW
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = dr + 1
	fD = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ds = fD
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ds
	if ap == 0 {
		goto b
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dt {
		goto b
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = du
	if du != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto b
bu:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fE = m.G26
	if ab == fE {
		goto ai
	}
	fF = m.G14
	if ab == fF {
		goto ai
	}
	fG = m.G5
	if ab != fG {
		goto bw
	}
ai:
	fH = m.G26
	dw = base.B2i32(ab == fH)
bx:
	if dw == 0 {
		goto by
	}
	fI = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[40])))
	t = Fn8159(m, fJ)
	a = m.M
	if t != 0 {
		goto bz
	}
	c = 296
	goto a
bw:
	dv = m.Env.PyObject_IsTrue(m, ab)
	a = m.M
	if 0 <= dv {
		dw = dv
		goto bx
	}
	c = 296
	goto a
t:
	fR = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a0
	Fn8127(m, fR)
	a = m.M
	goto b
by:
	dK = m.G5
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < dL {
		a0 = dK
		goto t
	}
	dM = m.G5
	*(*int32)(unsafe.Add(a, uint32(dM))) = dL + 1
	a0 = dM
	goto t
bz:
	fK = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[54])))
	fL = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(fL)+72))
	if dy == 0 {
		goto bA
	}
	fM = m.T0[dy].(func(*base.Module, int32, int32) int32)(m, t, dx)
	a = m.M
	n = fM
bB:
	if n != 0 {
		goto bC
	}
	ax = 296
	ay = t
	goto v
bA:
	fN = m.Env.PyObject_GetAttr(m, t, dx)
	a = m.M
	n = fN
	goto bB
bC:
	dz = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dz {
		goto aj
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dA
	if dA != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aj:
	fO = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fP = m.G32
	if fO == fP {
		goto bD
	}
	ac = n
	aZ = 0
	dF = b + 68
	dG = -2147483647
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aZ
	fQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fQ
	dH = Fn8160(m, ac, dF, dG, 0)
	a = m.M
	Fn8127(m, aZ)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dI {
		goto ak
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dJ
	if dJ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ak:
	if dH != 0 {
		a0 = dH
		goto t
	}
	c = 296
	goto a
bD:
	aX = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < dB {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = dB + 1
bF:
	dC = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dC {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = dC + 1
bG:
	dD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dD {
		goto al
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dE
	if dE != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
al:
	ac = aX
	aZ = aY
	dF = b + 64
	dG = 2
	goto bE
aq:
	dT = 107899
	goto ar
}
func Fn8475(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, d8, b, g, d9, ea, bh, eb, ec, ed, bi, ee, aK, ef, O, bj int32
	var bk, eg, eh, ei, bl, bm, n, ej, bn, ek, bo, el, em, o, aL, bp int32
	var bq, en, eo, aM, aN, br, bs, bt, bu, P, bv, G, bw, aO, j, bx int32
	var by, bz, bA, bB, bC, bD, ep, eq, k, bE, aP, bF, bG, bH, bI, er int32
	var aQ, es, Q, bJ, bK, et, eu, ev, bL, A, ew, ex, bM, bN, bO, bP int32
	var bQ, bR, ey, aR, ez, R, bS, bT, eA, eB, eC, bU, f, aS, e, bV int32
	var S, eD, eE, eF, eG, bW, eH, aT, eI, T, bX, bY, eJ, eK, eL, bZ int32
	var p, eM, b0, eN, b1, eO, eP, q, b2, b3, b4, eQ, eR, aU, aV, b5 int32
	var b6, b7, b8, b9, U, H, ca, aW, I, cb, cc, cd, ce, cf, eS, eT int32
	var eU, cg, ch, ci, eV, aX, eW, V, cj, ck, eX, eY, eZ, cl, r, e0 int32
	var cm, e1, cn, e2, e3, s, co, cp, e4, e5, aY, aZ, cq, cr, cs, ct int32
	var cu, J, W, cv, a0, K, cw, cx, cy, cz, cA, e6, e7, e8, cB, cC int32
	var e9, fa, cD, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, a1 int32
	var a2, cE, cF, cG, cH, cI, a3, cJ, X, fn, fo, fp, fq, an, cK, cL int32
	var cM, cN, cO, cP, fr, fs, x, ft, cQ, fu, cR, fv, fw, h, cS, cT int32
	var cU, cV, cW, fx, fy, l, cX, a4, cY, cZ, c0, fz, fA, fB, fC, c1 int32
	var c2, c3, c4, c5, ao, c6, c7, fD, fE, ap, c8, c9, fF, da, fG, a5 int32
	var db, dc, fH, a6, fI, Y, dd, de, fJ, fK, fL, df, aq, y, fM, fN int32
	var z, fO, dg, fP, dh, fQ, fR, t, di, dj, fS, fT, a7, a8, dk, dl int32
	var dm, dn, do, Z, a9, dp, fU, fV, ar, dq, dr, as, fW, fX, fY, fZ int32
	var i, f0, f1, ds, dt, du, f2, f3, f4, f5, f6, f7, u, f8, dv, f9 int32
	var dw, ga, gb, v, dx, dy, gc, gd, ba, bb, dz, dA, dB, dC, aa, L int32
	var dD, dE, ge, gf, dF, at, dG, dH, dI, dJ, dK, dL, gg, bc, bd, dM int32
	var au, dN, dO, be, bf, bg, dP, ab, ac, ad, ae, af, ag, N, B, dQ int32
	var dR, dS, dT, av, aw, ax, ay, az, aA, dU, dV, ah, ai, aj, ak, al int32
	var aB, aC, aD, aE, aF, dW, dX, C, D, E, F, dY, dZ, d0, d1, am int32
	var aG, aH, d2, d3, aI, aJ, d4, d5, c, d, gh, d6, gi, d7 int32
	_ = fk
	w = 0
	d8 = m.G0
	b = d8 - 64
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch d9 {
	case 0:
		goto ap
	case 1:
		goto aq
	default:
		d7 = w
	}
ar:
	m.G0 = b + 64
	return d7
w:
	gi = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d7 = gi
	goto ar
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8178(m, l0)
	a = m.M
	goto w
a:
	gh = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if gh == 0 {
		goto h
	}
	Fn8430(m, 0)
	a = m.M
	d6 = m.G1
	Fn8167(m, d6+73032, d, d6+1010)
	a = m.M
	goto h
x:
	d4 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d4 {
		c = l1
		d = aJ
		goto a
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = d5
	if d5 != 0 {
		c = l1
		d = aJ
		goto a
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	c = l1
	d = aJ
	goto a
i:
	d2 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < d2 {
		goto y
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = d3
	if d3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
y:
	if aG == 0 {
		c = l1
		d = aH
		goto a
	}
	aI = aG
	aJ = aH
	goto x
z:
	am = k
	aG = 0
	aH = 300
	goto i
b:
	if E == 0 {
		goto j
	}
	dY = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dY {
		goto j
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dZ
	if dZ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	if F == 0 {
		c = C
		d = D
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < d0 {
		c = C
		d = D
		goto a
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = d1
	if d1 != 0 {
		c = C
		d = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	c = C
	d = D
	goto a
A:
	dW = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dW {
		C = aB
		D = aD
		E = aE
		F = aF
		goto b
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dX
	if dX != 0 {
		C = aB
		D = aD
		E = aE
		F = aF
		goto b
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	C = aB
	D = aD
	E = aE
	F = aF
	goto b
c:
	if ai == 0 {
		C = ah
		D = aj
		E = ak
		F = al
		goto b
	}
	aB = ah
	aC = ai
	aD = aj
	aE = ak
	aF = al
	goto A
B:
	dU = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dU {
		ah = av
		ai = aw
		aj = ay
		ak = az
		al = aA
		goto c
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dV
	if dV != 0 {
		ah = av
		ai = aw
		aj = ay
		ak = az
		al = aA
		goto c
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	ah = av
	ai = aw
	aj = ay
	ak = az
	al = aA
	goto c
d:
	dQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dQ {
		goto C
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dR
	if dR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
C:
	if B == 0 {
		goto k
	}
	dS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dS {
		goto k
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dT
	if dT != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	if ad == 0 {
		ah = ab
		ai = ac
		aj = ae
		ak = af
		al = ag
		goto c
	}
	av = ab
	aw = ac
	ax = ad
	ay = ae
	az = af
	aA = ag
	goto B
l:
	dP = 0
	ab = l1
	ac = be
	ad = bf
	ae = aS
	af = dP
	ag = dP
	N = f
	B = bg
	goto d
D:
	be = 0
	bf = dN
	bg = dO
	goto l
e:
	dN = au
	dO = e
	goto D
f:
	au = 0
	goto e
m:
	dM = 0
	ab = l1
	ac = dM
	ad = bc
	ae = aS
	af = bd
	ag = dM
	N = f
	B = e
	goto d
n:
	f8 = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[57])))
	f9 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(f9)+72))
	if dw == 0 {
		goto as
	}
	ga = m.T0[dw].(func(*base.Module, int32, int32) int32)(m, u, dv)
	a = m.M
	v = ga
at:
	if v != 0 {
		goto au
	}
	aI = u
	aJ = 307
	goto x
E:
	aq = 0
	y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aq
	Fn8424(m, y, b+44, b+40, b+36)
	a = m.M
	Fn8415(m, y, b+56, b+52, b+48)
	a = m.M
	fM = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[58])))
	z = Fn8159(m, fN)
	a = m.M
	if z == aq {
		as = aq
		goto F
	}
	fO = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[57])))
	fP = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(fP)+72))
	if dh == 0 {
		goto av
	}
	fQ = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, z, dg)
	a = m.M
	t = fQ
aw:
	if t != 0 {
		goto ax
	}
	as = z
F:
	fW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	fY = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn8418(m, y, fW, fX, fY)
	a = m.M
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn8127(m, fZ)
	a = m.M
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn8127(m, f0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn8127(m, f1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	ds = 307
	if as == i {
		c = y
		d = ds
		goto a
	}
	ab = y
	ac = i
	ad = i
	ae = ds
	af = i
	ag = i
	N = as
	B = aq
	goto d
o:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = db
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a5
	dc = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[26])))
	a6 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[58])))
	fI = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, fH, a6, fI)
	a = m.M
	if Y == db {
		goto ay
	}
	dd = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dd {
		u = Y
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = dd + 1
	u = Y
	goto n
p:
	ej = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[55])))
	ek = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(ek)+72))
	if bo == 0 {
		goto az
	}
	el = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, n, bn)
	a = m.M
	o = el
aA:
	if o != 0 {
		goto aB
	}
	aL = 0
	av = l1
	aw = aL
	ax = n
	ay = 300
	az = aL
	aA = aL
	goto B
aq:
	if l2 == 0 {
		goto E
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bm {
		a5 = l2
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bm + 1
	a5 = l2
	goto o
ap:
	ea = m.G5
	if l2 == ea {
		goto aC
	}
	bh = 299
	if l2 == 0 {
		c = l1
		d = bh
		goto a
	}
	eb = m.G1
	ec = m.G16
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	m.Env.PyErr_SetString(m, ed, eb+68829)
	a = m.M
	c = l1
	d = bh
	goto a
aC:
	bi = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[26])))
	aK = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[29])))
	ef = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, ee, aK, ef)
	a = m.M
	if O == 0 {
		goto aD
	}
	bj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bj {
		n = O
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bj + 1
	n = O
	goto p
aD:
	bk = m.Env.PyErr_Occurred(m)
	a = m.M
	if bk == 0 {
		goto G
	}
	eg = m.G20
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_GivenExceptionMatches(m, bk, eh)
	a = m.M
	if ei != 0 {
		goto aE
	}
	c = l1
	d = 300
	goto a
G:
	bl = Fn8170(m, aK)
	a = m.M
	if bl != 0 {
		n = bl
		goto p
	}
	c = l1
	d = 300
	goto a
aE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
az:
	em = m.Env.PyObject_GetAttr(m, n, bn)
	a = m.M
	o = em
	goto aA
aB:
	bp = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bp {
		goto H
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bq
	if bq != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	en = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eo = m.G32
	if en == eo {
		goto aF
	}
	P = o
	bv = b + 20
	G = 0
	bw = -2147483648
aG:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	j = Fn8160(m, P, bv, bw, aO)
	a = m.M
	if G == aO {
		goto q
	}
	bx = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bx {
		goto q
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = by
	if by != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
q:
	bz = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bz {
		goto I
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bA
	if bA != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
I:
	bB = 300
	if j == 0 {
		c = l1
		d = bB
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bC {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bC + 1
aH:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bD
	ep = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	k = m.Env.PyObject_VectorcallMethod(m, eq, b+16, int32(-2147483647), bD)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bE {
		goto r
	}
	aP = bE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aP
	if aP != 0 {
		bG = aP
		goto aI
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bF {
		goto r
	}
	bG = bF
aI:
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bH
	if bH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	if k == 0 {
		c = l1
		d = bB
		goto a
	}
	bI = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[26])))
	aQ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[58])))
	es = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, er, aQ, es)
	a = m.M
	if Q == 0 {
		goto aJ
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bJ {
		A = Q
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bJ + 1
	A = Q
J:
	ew = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ex = m.Env.PyObject_SetItem(m, A, ew, k)
	a = m.M
	if 0 <= ex {
		goto aK
	}
	am = k
	aG = A
	aH = 300
	goto i
aF:
	aM = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(o)+12))
	br = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < br {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = br + 1
aL:
	bs = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bs {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bs + 1
aM:
	bt = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bt {
		goto K
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bu
	if bu != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	P = aM
	bv = b + 16
	G = aN
	bw = 1
	goto aG
aJ:
	bK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bK == 0 {
		goto aN
	}
	et = m.G20
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = m.Env.PyErr_GivenExceptionMatches(m, bK, eu)
	a = m.M
	if ev == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	bL = Fn8170(m, aQ)
	a = m.M
	if bL == 0 {
		goto z
	}
	A = bL
	goto J
aK:
	bM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bM {
		goto L
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bN
	if bN != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
L:
	bO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bO {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bO + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = k
	bP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bP {
		goto M
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bQ
	if bQ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	bR = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[26])))
	aR = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[27])))
	ez = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, ey, aR, ez)
	a = m.M
	if R == 0 {
		goto aP
	}
	bS = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bS {
		f = R
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bS + 1
	f = R
N:
	aS = 301
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto aQ
	}
	bV = 0
	dN = bV
	dO = bV
	goto D
aP:
	bT = m.Env.PyErr_Occurred(m)
	a = m.M
	if bT == 0 {
		goto O
	}
	eA = m.G20
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_GivenExceptionMatches(m, bT, eB)
	a = m.M
	if eC != 0 {
		goto aR
	}
	c = l1
	d = 301
	goto a
O:
	bU = Fn8170(m, aR)
	a = m.M
	if bU != 0 {
		f = bU
		goto N
	}
	c = l1
	d = 301
	goto a
aR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
aQ:
	S = 0
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[59])))
	eF = *(*int32)(unsafe.Add(a, uint32(g)+16))
	eG = m.Env.PyDict_SetItem(m, e, eE, eF)
	a = m.M
	if eG < S {
		au = S
		goto e
	}
	bW = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[26])))
	aT = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[60])))
	eI = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, eH, aT, eI)
	a = m.M
	if T == 0 {
		goto aS
	}
	bX = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bX {
		p = T
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bX + 1
	p = T
P:
	eM = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[45])))
	eN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(eN)+72))
	if b1 == 0 {
		goto aT
	}
	eO = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, p, b0)
	a = m.M
	q = eO
aU:
	if q != 0 {
		goto aV
	}
	b2 = 0
	ab = l1
	ac = b2
	ad = S
	ae = aS
	af = b2
	ag = p
	N = f
	B = e
	goto d
aS:
	bY = m.Env.PyErr_Occurred(m)
	a = m.M
	if bY == 0 {
		goto aW
	}
	eJ = m.G20
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_GivenExceptionMatches(m, bY, eK)
	a = m.M
	if eL == 0 {
		au = S
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	bZ = Fn8170(m, aT)
	a = m.M
	if bZ == 0 {
		au = S
		goto e
	}
	p = bZ
	goto P
aT:
	eP = m.Env.PyObject_GetAttr(m, p, b0)
	a = m.M
	q = eP
	goto aU
aV:
	b3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b3 {
		goto Q
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b4
	if b4 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Q:
	eQ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eR = m.G32
	if eQ == eR {
		goto aX
	}
	b9 = b + 20
	U = q
	H = 0
	ca = -2147483648
aY:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	I = Fn8160(m, U, b9, ca, aW)
	a = m.M
	if H == aW {
		goto s
	}
	cb = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cb {
		goto s
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cc
	if cc != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
s:
	cd = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cd {
		goto R
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ce
	if ce != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
R:
	if I == 0 {
		goto f
	}
	cf = 0
	eS = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[61])))
	eU = m.Env.PyDict_SetItem(m, e, eT, I)
	a = m.M
	if eU < cf {
		bc = I
		bd = cf
		goto m
	}
	cg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cg {
		goto S
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ch
	if ch != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
S:
	ci = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[26])))
	aX = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[62])))
	eW = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, eV, aX, eW)
	a = m.M
	if V == 0 {
		goto aZ
	}
	cj = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cj {
		r = V
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cj + 1
	r = V
T:
	e0 = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[45])))
	e1 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(e1)+72))
	if cn == 0 {
		goto a0
	}
	e2 = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, r, cm)
	a = m.M
	s = e2
a1:
	if s != 0 {
		goto a2
	}
	bc = 0
	bd = r
	goto m
aX:
	aU = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(q)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < b5 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = b5 + 1
a3:
	b6 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < b6 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = b6 + 1
a4:
	b7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b7 {
		goto U
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b8
	if b8 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
U:
	b9 = b + 16
	U = aU
	H = aV
	ca = 1
	goto aY
aZ:
	ck = m.Env.PyErr_Occurred(m)
	a = m.M
	if ck == 0 {
		goto a5
	}
	eX = m.G20
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = m.Env.PyErr_GivenExceptionMatches(m, ck, eY)
	a = m.M
	if eZ == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a5:
	cl = Fn8170(m, aX)
	a = m.M
	if cl == 0 {
		goto f
	}
	r = cl
	goto T
a0:
	e3 = m.Env.PyObject_GetAttr(m, r, cm)
	a = m.M
	s = e3
	goto a1
a2:
	co = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < co {
		goto V
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cp
	if cp != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
V:
	e4 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e5 = m.G32
	if e4 == e5 {
		goto a6
	}
	cu = b + 20
	J = 0
	W = s
	cv = -2147483648
a7:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	K = Fn8160(m, W, cu, cv, a0)
	a = m.M
	if J == a0 {
		goto t
	}
	cw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cw {
		goto t
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cx
	if cx != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
t:
	cy = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cy {
		goto W
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cz
	if cz != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
W:
	if K == 0 {
		goto f
	}
	cA = 0
	e6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[63])))
	e8 = m.Env.PyDict_SetItem(m, e, e7, K)
	a = m.M
	if e8 < cA {
		bc = K
		bd = cA
		goto m
	}
	cB = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cB {
		goto X
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cC
	if cC != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
X:
	e9 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	fa = m.Env.PyDict_Update(m, e, e9)
	a = m.M
	if -1 < fa {
		goto a8
	}
	cD = 0
	fb = m.G4
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = m.Env.PyErr_ExceptionMatches(m, fc)
	a = m.M
	if fd != 0 {
		goto a9
	}
	be = e
	bf = 0
	bg = cD
	goto l
a6:
	aY = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cq {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cq + 1
ba:
	cr = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cr {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cr + 1
bb:
	cs = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cs {
		goto Y
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ct
	if ct != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Y:
	cu = b + 16
	J = aZ
	W = aY
	cv = 1
	goto a7
a8:
	fl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fm = m.G32
	if fl == fm {
		goto bc
	}
	cI = b + 16 | 4
	a3 = 0
	cJ = -2147483644
	X = f
bd:
	fn = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fn
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a3
	fo = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fp
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	fq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fq
	an = Fn8160(m, X, cI, cJ, 0)
	a = m.M
	Fn8127(m, a3)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cK {
		goto Z
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cL
	if cL != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Z:
	cM = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cM {
		goto aa
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cN
	if cN != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aa:
	if an != 0 {
		goto be
	}
	c = l1
	d = 301
	goto a
a9:
	fe = *(*int32)(unsafe.Add(a, uint32(g)+24))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = fg
	fh = m.G1
	fi = m.G16
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = m.Env.PyErr_Format(m, fj, fh+59551, b)
	a = m.M
	be = e
	bf = 0
	bg = cD
	goto l
bc:
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cE {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = cE + 1
bf:
	cF = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cF {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = cF + 1
bg:
	cG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cG {
		goto ab
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cH
	if cH != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ab:
	cI = b + 16
	a3 = a2
	cJ = 5
	X = a1
	goto bd
be:
	cO = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cO {
		goto ac
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cP
	if cP != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ac:
	fr = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[65])))
	x = Fn8159(m, fs)
	a = m.M
	if x == 0 {
		c = l1
		d = 302
		goto a
	}
	ft = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[30])))
	fu = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(fu)+72))
	if cR == 0 {
		goto bh
	}
	fv = m.T0[cR].(func(*base.Module, int32, int32) int32)(m, x, cQ)
	a = m.M
	h = fv
bi:
	if h != 0 {
		goto bj
	}
	cS = 0
	aB = l1
	aC = x
	aD = 302
	aE = cS
	aF = cS
	goto A
bh:
	fw = m.Env.PyObject_GetAttr(m, x, cQ)
	a = m.M
	h = fw
	goto bi
bj:
	cT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cT {
		goto ad
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cU
	if cU != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ad:
	cV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cV {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cV + 1
bk:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cW
	fx = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	l = m.Env.PyObject_VectorcallMethod(m, fy, b+16, int32(-2147483647), cW)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cX {
		goto u
	}
	a4 = cX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a4
	if a4 != 0 {
		cZ = a4
		goto bl
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cY {
		goto u
	}
	cZ = cY
bl:
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c0
	if c0 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	if l == 0 {
		c = l1
		d = 302
		goto a
	}
	fz = m.G26
	if l == fz {
		goto ae
	}
	fA = m.G14
	if l == fA {
		goto ae
	}
	fB = m.G5
	if l != fB {
		goto bm
	}
ae:
	fC = m.G26
	c3 = base.B2i32(l == fC)
bn:
	c4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c4 {
		goto af
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c5
	if c5 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
af:
	if c3 == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)+20))
	c6 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c6 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = c6 + 1
bo:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ao
	fD = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[36])))
	ap = m.Env.PyObject_VectorcallMethod(m, fE, b+16, int32(-2147483647), c7)
	a = m.M
	Fn8127(m, ao)
	a = m.M
	if ap != 0 {
		goto bp
	}
	c = l1
	d = 303
	goto a
bm:
	c1 = 0
	c2 = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if c1 <= c2 {
		c3 = c2
		goto bn
	}
	am = l
	aG = c1
	aH = 302
	goto i
g:
	fF = *(*int32)(unsafe.Add(a, uint32(g)+20))
	da = Fn8429(m, l0, fF, b+60)
	a = m.M
	if da == 1 {
		goto bq
	}
	if da != 0 {
		goto E
	}
	fG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	a5 = fG
	goto o
bp:
	c8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c8 {
		goto g
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c9
	if c9 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto g
bq:
	Fn8189(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto w
ay:
	de = m.Env.PyErr_Occurred(m)
	a = m.M
	if de == 0 {
		goto ag
	}
	fJ = m.G20
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_GivenExceptionMatches(m, de, fK)
	a = m.M
	if fL != 0 {
		goto br
	}
	c = l1
	d = 307
	goto a
ag:
	df = Fn8170(m, a6)
	a = m.M
	if df != 0 {
		u = df
		goto n
	}
	c = l1
	d = 307
	goto a
br:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
bs:
	dt = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dt {
		goto ah
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = du
	if du != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ah:
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn8418(m, y, f2, f3, f4)
	a = m.M
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn8196(m, y, f5, f6, f7)
	a = m.M
	c = y
	d = 305
	goto a
av:
	fR = m.Env.PyObject_GetAttr(m, z, dg)
	a = m.M
	t = fR
	goto aw
ax:
	di = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < di {
		goto ai
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dj
	if dj != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ai:
	fS = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fT = m.G32
	if fS == fT {
		goto bt
	}
	do = b + 20
	Z = t
	a9 = 0
	dp = -2147483646
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a9
	fU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fV
	ar = Fn8160(m, Z, do, dp, 0)
	a = m.M
	Fn8127(m, a9)
	a = m.M
	dq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dq {
		goto aj
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dr
	if dr != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aj:
	if ar != 0 {
		goto bs
	}
	as = 0
	goto F
bt:
	a7 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < dk {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = dk + 1
bv:
	dl = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < dl {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = dl + 1
bw:
	dm = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dm {
		goto ak
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dn
	if dn != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ak:
	do = b + 16
	Z = a7
	a9 = a8
	dp = 3
	goto bu
as:
	gb = m.Env.PyObject_GetAttr(m, u, dv)
	a = m.M
	v = gb
	goto at
au:
	dx = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dx {
		goto al
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dy
	if dy != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
al:
	gc = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gd = m.G32
	if gc == gd {
		goto bx
	}
	aa = v
	L = 0
	dD = b + 20
	dE = -2147483646
by:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	ge = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gf
	dF = 0
	at = Fn8160(m, aa, dD, dE, dF)
	a = m.M
	if L == dF {
		goto v
	}
	dG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dG {
		goto v
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dH
	if dH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
v:
	dI = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dI {
		goto am
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dJ
	if dJ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
am:
	if at != 0 {
		goto bz
	}
	c = l1
	d = 307
	goto a
bx:
	ba = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dz {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = dz + 1
bA:
	dA = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dA {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = dA + 1
bB:
	dB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dB {
		goto an
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dC
	if dC != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
an:
	aa = ba
	L = bb
	dD = b + 16
	dE = 3
	goto by
bz:
	dK = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dK {
		goto ao
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dL
	if dL != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ao:
	gg = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gg
	goto h
}
func Fn8620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eL = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eL
	gh = *(*int64)(unsafe.Add(a, uint32(bM)+uint32(_consts[68])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aC + 41235
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aC + 29282
	eO = m.G16
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_Format(m, eP, aC+107279, b)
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
	Fn8538(m, eJ+41227, 53, eJ+2696)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a3 + 41235
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a3 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a3 + 29282
	ge = m.G16
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = m.Env.PyErr_Format(m, gf, a3+107279, b+32)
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
	Fn8538(m, bZ+41227, 55, bZ+2696)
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
	eS = Fn8614(m, l3, bN, b+56, b+72, l2, aB, eR+41235)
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
	eN = Fn8614(m, l3, bN, b+56, b+72, l2, aB, eM+41235)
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
	eY = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[69])))
	bd = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[70])))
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
	b4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[71])))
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
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[72])))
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
	e9 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[69])))
	bf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[73])))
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
	c = Fn8537(m, ai, cm, cn)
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
	fg = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[69])))
	bj = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[70])))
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
	cw = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[71])))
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
	Fn8538(m, et+41227, af, et+2696)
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
	b3 = Fn8544(m, bd)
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
	fU = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[69])))
	bx = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[70])))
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
	dz = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[71])))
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
	ch = Fn8544(m, bf)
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
	cv = Fn8544(m, bj)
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
	fp = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[69])))
	bk = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[74])))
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
	p = Fn8537(m, D, aJ, aI)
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
	cD = Fn8544(m, bk)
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
	fC = Fn8559(m, cR, fB)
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
	fT = Fn8559(m, dp, fS)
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
	dy = Fn8544(m, bx)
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
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[72])))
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
	q = Fn8537(m, E, aP, aO)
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
func Fn10535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eh, b, aC, ei, ai, bb, aD, bc, aE, bd, aF, be, aG, bf, ej, ek int32
	var aH, bg, aI, bh, aJ, bi, aK, bj, aj, el, em, en, eo, ep, bk, bl int32
	var aL, bm, aM, eq, bn, bo, aN, B, C, er, es, et, eu, bp, bq, d int32
	var br, ak, al, e, bs, ev, ew, x, bt, bu, ex, bv, ey, bw, ez, eA int32
	var y, bx, by, bz, bA, bB, bC, bD, bE, bF, eB, eC, h, eD, bG, aO int32
	var am, eE, eF, eG, bH, D, eH, eI, P, bI, bJ, eJ, eK, aP, aQ, bK int32
	var bL, bM, bN, aR, bO, bP, Q, R, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var bY, bZ, eL, aS, eM, S, b0, b1, eN, eO, eP, b2, l, eQ, eR, aT int32
	var aU, b3, b4, b5, b6, b7, T, E, b8, i, b9, ca, cb, cc, eS, eT int32
	var eU, eV, cd, ce, cf, cg, ch, eW, eX, j, eY, ci, an, eZ, e0, e1 int32
	var cj, F, e2, e3, U, ck, cl, cm, e4, e5, aV, aW, cn, co, cp, cq int32
	var cr, cs, aX, V, W, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, e6 int32
	var aY, e7, X, cD, cE, e8, e9, fa, cF, n, fb, fc, aZ, a0, cG, cH int32
	var cI, cJ, cK, Y, G, cL, k, cM, cN, cO, cP, fd, fe, ff, fg, cQ int32
	var cR, cS, cT, cU, a1, fh, fi, f, fj, cV, ao, fk, fl, fm, cW, g int32
	var fn, ap, fo, fp, fq, cX, o, fr, a2, aq, fs, ft, fu, cY, p, cZ int32
	var fv, c0, c1, c2, fw, fx, fy, a3, a4, a5, a6, c3, Z, c4, c5, c6 int32
	var c7, c8, c9, fz, fA, a7, a8, da, db, dc, dd, a9, de, df, aa, ab int32
	var dg, dh, di, dj, dk, dl, dm, dn, fB, do, fC, dp, fD, fE, dq, fF int32
	var dr, fG, ds, fH, fI, dt, fJ, du, fK, dv, fL, fM, dw, dx, dy, dz int32
	var ba, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, H, I, J, K int32
	var L, N, dL, dM, z, ac, ad, ae, af, dN, dO, dP, q, r, s, t int32
	var A, dQ, dR, dS, dT, u, v, w, dU, dV, dW, dX, ar, as, c, dY int32
	var O, at, dZ, d0, au, d1, d2, av, d3, d4, aw, d5, d6, ag, ax, fN int32
	var fO, fP, ay, d7, d8, az, d9, ea, aA, eb, ec, aB, ed, ee, ef, ah int32
	var eg, fQ, fR int64
	_, _ = en, fP
	eh = m.G0
	b = eh - 128
	m.G0 = b
	eg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eg
	aC = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ei
	fQ = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fR
	if l3 == 0 {
		goto w
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto c
	}
	if ai == 0 {
		goto w
	}
	bb = l1 + l2<<2
	switch l2 {
	case 0:
		goto al
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto am
	default:
	}
an:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 13096
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj + 29282
	el = m.G16
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_Format(m, em, aj+107279, b)
	a = m.M
d:
	az = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if az == 0 {
		goto i
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < d9 {
		goto i
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ea
	if ea != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
i:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aA == 0 {
		goto j
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eb {
		goto j
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ec
	if ec != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
j:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aB == 0 {
		goto k
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ed {
		goto k
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ee
	if ee != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
k:
	ef = m.G1
	Fn10402(m, ef+13076, 354, ef+2132)
	a = m.M
	ah = 0
e:
	m.G0 = b + 128
	return ah
c:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ay == 0 {
		goto d
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < d7 {
		goto d
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = d8
	if d8 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ax + 13096
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ax + 29282
	fN = m.G16
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = m.Env.PyErr_Format(m, fO, ax+107279, b+32)
	a = m.M
	goto c
ao:
	ag = C + 2
	goto b
ap:
	ag = C + 3
	goto b
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)+68))
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < br {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = br + 1
aq:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+76))
	al = *(*int32)(unsafe.Add(a, uint32(b)+72))
	e = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bs
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	x = m.Env.PyObject_VectorcallMethod(m, ew, b+96, int32(-2147483647), bs)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bt {
		goto A
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bu
	if bu != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	if x != 0 {
		goto ar
	}
	c = 355
a:
	dY = m.G1
	Fn10402(m, dY+13076, c, dY+2132)
	a = m.M
	O = 0
B:
	at = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if at == 0 {
		goto l
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dZ {
		goto l
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = d0
	if d0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
l:
	au = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if au == 0 {
		goto m
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < d1 {
		goto m
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = d2
	if d2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
m:
	av = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if av == 0 {
		goto n
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < d3 {
		goto n
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = d4
	if d4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
n:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aw == 0 {
		ah = O
		goto e
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d5 {
		ah = O
		goto e
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d6
	if d6 != 0 {
		ah = O
		goto e
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	ah = O
	goto e
C:
	bk = 0
	bl = (bk - l2) & 3
	if bl == bk {
		aN = l2
		goto as
	}
	aL = b + 64 + l2<<2
	bm = bl
	aM = l2
at:
	eq = *(*int32)(unsafe.Add(a, uint32(aL)))
	if eq == 0 {
		ag = aM
		goto b
	}
	bn = aM + 1
	bo = bm + -1
	if bo != 0 {
		aL = aL + 4
		bm = bo
		aM = bn
		goto at
	}
	aN = bn
as:
	if uint32(l2+-1) < 3 {
		goto f
	}
	B = b + 64 + aN<<2
	C = aN
au:
	er = *(*int32)(unsafe.Add(a, uint32(B)))
	if er == 0 {
		ag = C
		goto b
	}
	es = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if es != 0 {
		goto av
	}
	ag = C + 1
	goto b
al:
	eo = m.G1
	ep = Fn10494(m, l3, bb, b+96, b+64, l2, ai, eo+13096)
	a = m.M
	if ep < 0 {
		goto c
	}
	goto C
w:
	if l2 != 4 {
		goto an
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bg {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bg + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bh {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bh + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bi {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bi + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bj {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bj + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aK
	goto f
x:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	bf = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bf {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bf + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aG
	ej = m.G1
	ek = Fn10494(m, l3, bb, b+96, b+64, l2, ai, ej+13096)
	a = m.M
	if ek < 0 {
		goto c
	}
	if 3 < uint32(l2) {
		goto f
	}
	goto C
y:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	be = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < be {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = be + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aF
	goto x
z:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bd {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bd + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	goto y
am:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bc {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bc + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD
	goto z
av:
	et = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if et == 0 {
		goto ao
	}
	eu = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if eu == 0 {
		goto ap
	}
	bp = 4
	bq = C + bp
	if bq != bp {
		B = B + 16
		C = bq
		goto au
	}
	goto f
ar:
	ex = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[79])))
	ey = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(ey)+72))
	if bw == 0 {
		goto aE
	}
	ez = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, e, bv)
	a = m.M
	y = ez
aF:
	bx = 355
	by = 0
	if y != 0 {
		goto aG
	}
	bz = 0
	dG = bz
	dH = x
	dI = bx
	dJ = by
	dK = bz
aH:
	H = 0
	I = dG
	J = dH
	K = dI
	L = dJ
	N = dK
o:
	dL = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dL {
		z = H
		ac = I
		ad = K
		ae = L
		af = N
		goto p
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dM
	if dM != 0 {
		z = H
		ac = I
		ad = K
		ae = L
		af = N
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	z = H
	ac = I
	ad = K
	ae = L
	af = N
p:
	if z == 0 {
		goto q
	}
	dN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dN {
		goto q
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dO
	if dO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	dP = 0
	if af == dP {
		u = ac
		v = ad
		w = ae
		goto g
	}
	q = dP
	r = ac
	s = ad
	t = ae
	A = af
h:
	dQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dQ {
		goto D
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dR
	if dR != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	if q == 0 {
		u = r
		v = s
		w = t
		goto g
	}
	dS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dS {
		u = r
		v = s
		w = t
		goto g
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dT
	if dT != 0 {
		u = r
		v = s
		w = t
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	u = r
	v = s
	w = t
g:
	if u == 0 {
		goto r
	}
	dU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dU {
		goto r
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dV
	if dV != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	if w == 0 {
		c = v
		goto a
	}
	dW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dW {
		c = v
		goto a
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dX
	if dX != 0 {
		c = v
		goto a
	}
	ar = v
	as = w
s:
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	c = ar
	goto a
aE:
	eA = m.Env.PyObject_GetAttr(m, e, bv)
	a = m.M
	y = eA
	goto aF
aG:
	bA = m.Env.PySequence_Contains(m, y, x)
	a = m.M
	if !(0 <= bA) {
		bB = 0
		H = y
		I = bB
		J = x
		K = bx
		L = by
		N = bB
		goto o
	}
	bC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bC {
		goto E
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bD
	if bD != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
E:
	bE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bE {
		goto F
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bF
	if bF != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
F:
	if bA != 1 {
		goto aI
	}
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[80])))
	h = Fn10392(m, eC)
	a = m.M
	if h != 0 {
		goto aJ
	}
	c = 356
	goto a
G:
	dF = 0
	q = dF
	r = aO
	s = bG
	t = dF
	A = h
	goto h
aI:
	bZ = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[81])))
	aS = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[82])))
	eM = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, eL, aS, eM)
	a = m.M
	if S == 0 {
		goto aK
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b0 {
		l = S
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = b0 + 1
	l = S
H:
	eQ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eR = m.G32
	if eQ == eR {
		goto aL
	}
	b7 = b + 100
	T = l
	E = 0
	b8 = -2147483647
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	i = Fn10394(m, T, b7, b8)
	a = m.M
	if E == 0 {
		goto t
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b9 {
		goto t
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ca
	if ca != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
t:
	cb = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cb {
		goto I
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cc
	if cc != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
I:
	if i != 0 {
		goto aN
	}
	c = 357
	goto a
aJ:
	eD = m.G1
	bG = 356
	aO = 0
	am = m.Env.PyObject_Repr(m, d)
	a = m.M
	if am == aO {
		goto G
	}
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[83])))
	eF = *(*int32)(unsafe.Add(a, uint32(am)+4))
	eG = m.G33
	if eF == eG {
		D = am
		goto aO
	}
	bH = Fn10512(m, am, eE)
	a = m.M
	if bH == 0 {
		goto G
	}
	D = bH
aO:
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[84])))
	P = m.Env.PyUnicode_Concat(m, eI, D)
	a = m.M
	if P == 0 {
		q = D
		r = aO
		s = bG
		t = 0
		A = h
		goto h
	}
	bI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bI {
		goto J
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bJ
	if bJ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
J:
	eJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eK = m.G32
	if eJ == eK {
		goto aP
	}
	aR = 0
	bO = -2147483647
	bP = b + 100
	Q = h
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	R = Fn10394(m, Q, bP, bO)
	a = m.M
	Fn10376(m, aR)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bQ {
		goto K
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bR
	if bR != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
K:
	bS = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bS {
		goto L
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bT
	if bT != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
L:
	bU = 356
	if R == 0 {
		c = bU
		goto a
	}
	bV = 0
	Fn10433(m, R, bV, bV)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bW {
		c = bU
		goto a
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bX
	bY = 356
	if bX != 0 {
		c = bY
		goto a
	}
	ar = bY
	as = R
	goto s
aP:
	aP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bK {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bK + 1
aR:
	bL = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bL {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bL + 1
aS:
	bM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bM {
		goto M
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bN
	if bN != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	aR = aQ
	bO = 2
	bP = b + 96
	Q = aP
	goto aQ
aK:
	b1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b1 == 0 {
		goto N
	}
	eN = m.G20
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = m.Env.PyErr_GivenExceptionMatches(m, b1, eO)
	a = m.M
	if eP != 0 {
		goto aT
	}
	c = 357
	goto a
N:
	b2 = Fn10395(m, aS)
	a = m.M
	if b2 != 0 {
		l = b2
		goto H
	}
	c = 357
	goto a
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
aL:
	aT = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < b3 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = b3 + 1
aU:
	b4 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < b4 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = b4 + 1
aV:
	b5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b5 {
		goto O
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b6
	if b6 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
O:
	b7 = b + 96
	T = aT
	E = aU
	b8 = 2
	goto aM
aN:
	eS = m.G26
	if i == eS {
		goto P
	}
	eT = m.G14
	if i == eT {
		goto P
	}
	eU = m.G5
	if i != eU {
		goto aW
	}
P:
	eV = m.G26
	cf = base.B2i32(i == eV)
aX:
	cg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cg {
		goto Q
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ch
	if ch != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Q:
	if cf != 0 {
		goto aY
	}
	eW = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[80])))
	j = Fn10392(m, eX)
	a = m.M
	if j != 0 {
		goto aZ
	}
	c = 358
	goto a
R:
	dE = 0
	z = dB
	ac = dE
	ad = dC
	ae = dE
	af = dD
	goto p
aW:
	cd = 0
	ce = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if cd <= ce {
		cf = ce
		goto aX
	}
	dB = i
	dC = 357
	dD = cd
	goto R
S:
	dA = 0
	q = ci
	r = dA
	s = 358
	t = dA
	A = j
	goto h
aY:
	cC = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[81])))
	aY = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[85])))
	e7 = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, e6, aY, e7)
	a = m.M
	if X == 0 {
		goto a0
	}
	cD = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cD {
		n = X
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cD + 1
	n = X
T:
	fb = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fc = m.G32
	if fb == fc {
		goto a1
	}
	cK = b + 96 | 4
	Y = n
	G = 0
	cL = -2147483645
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	k = Fn10394(m, Y, cK, cL)
	a = m.M
	if G == 0 {
		goto u
	}
	cM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cM {
		goto u
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cN
	if cN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
u:
	cO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cO {
		goto U
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cP
	if cP != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
U:
	if k != 0 {
		goto a3
	}
	c = 359
	goto a
aZ:
	eY = m.G1
	ci = 0
	an = m.Env.PyObject_Repr(m, d)
	a = m.M
	if an == ci {
		goto S
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[83])))
	e0 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	e1 = m.G33
	if e0 == e1 {
		F = an
		goto a4
	}
	cj = Fn10512(m, an, eZ)
	a = m.M
	if cj == 0 {
		goto S
	}
	F = cj
a4:
	e2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[86])))
	U = m.Env.PyUnicode_Concat(m, e3, F)
	a = m.M
	if U == 0 {
		ck = 0
		dG = ck
		dH = F
		dI = 358
		dJ = ck
		dK = j
		goto aH
	}
	cl = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cl {
		goto V
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cm
	if cm != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
V:
	e4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e5 = m.G32
	if e4 == e5 {
		goto a5
	}
	cr = -2147483647
	cs = b + 100
	aX = 0
	V = j
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	W = Fn10394(m, V, cs, cr)
	a = m.M
	Fn10376(m, aX)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ct {
		goto W
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cu
	if cu != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
W:
	cv = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cv {
		goto X
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cw
	if cw != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
X:
	cx = 358
	if W == 0 {
		c = cx
		goto a
	}
	cy = 0
	Fn10433(m, W, cy, cy)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cz {
		c = cx
		goto a
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cA
	cB = 358
	if cA == 0 {
		ar = cB
		as = W
		goto s
	}
	c = cB
	goto a
a5:
	aV = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cn {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cn + 1
a7:
	co = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < co {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = co + 1
a8:
	cp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cp {
		goto Y
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cq
	if cq != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Y:
	cr = 2
	cs = b + 96
	aX = aW
	V = aV
	goto a6
a0:
	cE = m.Env.PyErr_Occurred(m)
	a = m.M
	if cE == 0 {
		goto Z
	}
	e8 = m.G20
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.Env.PyErr_GivenExceptionMatches(m, cE, e9)
	a = m.M
	if fa != 0 {
		goto a9
	}
	c = 359
	goto a
Z:
	cF = Fn10395(m, aY)
	a = m.M
	if cF != 0 {
		n = cF
		goto T
	}
	c = 359
	goto a
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
a1:
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cG {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = cG + 1
ba:
	cH = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cH {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cH + 1
bb:
	cI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cI {
		goto aa
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cJ
	if cJ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aa:
	cK = b + 96
	Y = aZ
	G = a0
	cL = 4
	goto a2
a3:
	fd = m.G26
	if k == fd {
		goto ab
	}
	fe = m.G14
	if k == fe {
		goto ab
	}
	ff = m.G5
	if k != ff {
		goto bc
	}
ab:
	fg = m.G26
	cS = base.B2i32(k == fg)
bd:
	cT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cT {
		goto ac
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cU
	if cU != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ac:
	if cS == 0 {
		goto be
	}
	a1 = 360
	fh = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[80])))
	f = Fn10392(m, fi)
	a = m.M
	if f == 0 {
		c = a1
		goto a
	}
	fj = m.G1
	cV = 0
	ao = m.Env.PyObject_Repr(m, d)
	a = m.M
	if ao == cV {
		goto ad
	}
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[83])))
	fl = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	fm = m.G33
	if fl == fm {
		g = ao
		goto bf
	}
	cW = Fn10512(m, ao, fk)
	a = m.M
	if cW == 0 {
		goto ad
	}
	g = cW
bf:
	fn = m.G1
	ap = m.Env.PyObject_Repr(m, al)
	a = m.M
	if ap == 0 {
		ba = g
		goto v
	}
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[83])))
	fp = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	fq = m.G33
	if fp == fq {
		o = ap
		goto bg
	}
	cX = Fn10512(m, ap, fo)
	a = m.M
	if cX == 0 {
		ba = g
		goto v
	}
	o = cX
bg:
	fr = m.G1
	a2 = 0
	aq = m.Env.PyObject_Repr(m, ak)
	a = m.M
	if aq == a2 {
		goto ae
	}
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[83])))
	ft = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	fu = m.G33
	if ft == fu {
		p = aq
		goto bh
	}
	cY = Fn10512(m, aq, fs)
	a = m.M
	if cY == 0 {
		goto ae
	}
	p = cY
bh:
	cZ = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fv
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	c1 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o
	c2 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = p
	fw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	fx = *(*int32)(unsafe.Add(a, uint32(o)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a3 = 25
	a4 = 31
	a5 = 2
	a6 = 7
	c3 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	Z = Fn10513(m, b+96, 6, fw+fx+fy+48, c2<<(uint(a3)%32)>>(uint(a4)%32)+int32(uint32(c2)>>(uint(a5)%32))&a6|(c1<<(uint(a3)%32)>>(uint(a4)%32)+int32(uint32(c1)>>(uint(a5)%32))&a6)|(c3<<(uint(a3)%32)>>(uint(a4)%32)+int32(uint32(c3)>>(uint(a5)%32))&a6))
	a = m.M
	if Z != 0 {
		goto bi
	}
	H = a2
	I = g
	J = o
	K = 361
	L = p
	N = f
	goto o
bc:
	cQ = 0
	cR = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if cQ <= cR {
		cS = cR
		goto bd
	}
	dB = k
	dC = 359
	dD = cQ
	goto R
v:
	q = cV
	r = ba
	s = 361
	t = 0
	A = f
	goto h
ad:
	ba = 0
	goto v
ae:
	H = a2
	I = g
	J = o
	K = 361
	L = 0
	N = f
	goto o
be:
	fB = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[89])))
	fC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(fC)+76))
	if dp == 0 {
		goto bj
	}
	fD = m.T0[dp].(func(*base.Module, int32, int32, int32) int32)(m, e, do, d)
	a = m.M
	dq = fD
bk:
	if 0 <= dq {
		goto bl
	}
	c = 364
	goto a
bi:
	c4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c4 {
		goto af
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c5
	if c5 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
af:
	c6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c6 {
		goto ag
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c7
	if c7 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ag:
	c8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c8 {
		goto ah
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c9
	if c9 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ah:
	fz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fA = m.G32
	if fz == fA {
		goto bm
	}
	a9 = 0
	de = -2147483647
	df = b + 92
	aa = f
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Z
	ab = Fn10394(m, aa, df, de)
	a = m.M
	Fn10376(m, a9)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dg {
		goto ai
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dh
	if dh != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ai:
	di = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < di {
		goto aj
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dj
	if dj != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aj:
	if ab == 0 {
		c = a1
		goto a
	}
	dk = 0
	Fn10433(m, ab, dk, dk)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dl {
		c = a1
		goto a
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dm
	dn = 360
	if dm != 0 {
		c = dn
		goto a
	}
	ar = dn
	as = ab
	goto s
bm:
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	da = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < da {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = da + 1
bo:
	db = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < db {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = db + 1
bp:
	dc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dc {
		goto ak
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dd
	if dd != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ak:
	a9 = a8
	de = 2
	df = b + 88
	aa = a7
	goto bn
bj:
	fE = m.Env.PyObject_SetAttr(m, e, do, d)
	a = m.M
	dq = fE
	goto bk
bl:
	fF = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[90])))
	fG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(fG)+76))
	if ds == 0 {
		goto bq
	}
	fH = m.T0[ds].(func(*base.Module, int32, int32, int32) int32)(m, e, dr, al)
	a = m.M
	dt = fH
br:
	if 0 <= dt {
		goto bs
	}
	c = 365
	goto a
bq:
	fI = m.Env.PyObject_SetAttr(m, e, dr, al)
	a = m.M
	dt = fI
	goto br
bs:
	fJ = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[91])))
	fK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(fK)+76))
	if dv == 0 {
		goto bt
	}
	fL = m.T0[dv].(func(*base.Module, int32, int32, int32) int32)(m, e, du, ak)
	a = m.M
	dw = fL
bu:
	if 0 <= dw {
		goto bv
	}
	c = 366
	goto a
bt:
	fM = m.Env.PyObject_SetAttr(m, e, du, ak)
	a = m.M
	dw = fM
	goto bu
bv:
	dx = m.G5
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < dy {
		O = dx
		goto B
	}
	dz = m.G5
	*(*int32)(unsafe.Add(a, uint32(dz))) = dy + 1
	O = dz
	goto B
}
func Fn11351(m *base.Module, l0 int32) int32 {
	a := m.M
	var da, f, db, aO, dc, dd, de, aP, aQ, R, ab, aR, aS, aT, aU, aV int32
	var aW, ac, df, dg, dh, di, ad, aX, ae, aY, dj, aZ, af, dk, a0, dl int32
	var a1, a2, a3, a4, a5, a6, a7, ag, i, E, a8, a9, ah, dm, dn, y int32
	var S, t, do, dp, ba, bb, dq, bc, bd, ai, F, dr, ds, aj, T, ak int32
	var al, U, V, am, W, an, ao, dt, du, be, bf, X, dv, Y, bg, bh int32
	var dw, bi, bj, dx, n, bk, dy, bl, dz, bm, dA, bn, dB, bo, dC, bp int32
	var dD, bq, dE, br, bs, bt, ap, dF, dG, dH, bu, dI, dJ, bv, G, bw int32
	var bx, by, bz, dK, dL, bA, dM, dN, dO, dP, aq, dQ, dR, dS, dT, ar int32
	var dU, dV, bB, dW, dX, dY, dZ, d0, d1, d2, o, d3, d4, d5, z, bC int32
	var bD, d6, d7, d8, bE, bF, d9, ea, A, bG, bH, eb, ec, ed, bI, bJ int32
	var as, ee, ef, eg, b, eh, ei, bK, bL, bM, ej, ek, bN, bO, Z, at int32
	var H, el, em, en, eo, j, ep, eq, er, bP, es, et, bQ, eu, ev, ew int32
	var ex, ey, bR, ez, eA, bS, bT, bU, bV, au, I, eB, eC, eD, eE, p int32
	var eF, eG, eH, eI, bW, eJ, eK, bX, bY, bZ, av, aw, J, eL, eM, eN int32
	var eO, B, eP, b0, eQ, eR, u, b1, b2, eS, eT, eU, b3, eV, eW, b4 int32
	var b5, b6, ax, ay, K, eX, eY, eZ, e0, C, e1, b7, e2, e3, v, b8 int32
	var b9, e4, e5, e6, ca, e7, e8, cb, cc, cd, az, aA, L, e9, fa, fb int32
	var fc, D, fd, ce, fe, ff, w, cf, cg, fg, fh, fi, ch, fj, fk, ci int32
	var cj, ck, cl, aB, N, fl, fm, fn, fo, q, fp, fq, fr, fs, cm, ft int32
	var fu, cn, co, cp, cq, aC, O, fv, fw, fx, fy, r, fz, fA, fB, fC int32
	var cr, fD, fE, cs, ct, cu, aD, aE, P, fF, fG, fH, fI, k, fJ, fK int32
	var fL, aF, fM, cv, fN, fO, fP, fQ, fR, fS, cw, fT, fU, cx, cy, cz int32
	var cA, aG, Q, fV, fW, fX, fY, s, fZ, f0, f1, f2, cB, f3, f4, cC int32
	var cD, cE, cF, cG, f5, f6, x, f7, cH, f8, f9, ga, cI, cJ, cK, cL int32
	var l, cM, aH, cN, gb, gc, gd, cO, cP, ge, gf, gg, cQ, cR, gh, gi int32
	var gj, cS, cT, c, e, d, cU, cV, cW, cX, cY, aI, aJ, cZ, c0, gk int32
	var gl, gm, aK, aL, c1, c2, c3, c4, g, h, gn, c5, gp, gq, aM, c6 int32
	var aa, gr, c7, c8, gs, gt, gu, gv, gw, gx, c9, aN int32
	_, _, _, _, _, _, _, _, _, _, _ = dj, ep, eF, eP, e1, fd, fp, fz, fJ, fZ, f7
	da = m.G0
	f = da - 256
	m.G0 = f
	db = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[92])))
	if aO == 0 {
		goto D
	}
	if aO != l0 {
		goto E
	}
	aN = 0
g:
	m.G0 = f + 256
	return aN
D:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aP {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aP + 1
F:
	aQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[92]))) = l0
	R = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[93]))) = R
	ab = 0
	if R != 0 {
		goto G
	}
	g = ab
	h = 1
b:
	gn = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[92])))
	if c5 == 0 {
		goto H
	}
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[93])))
	if g^1|base.B2i32(gq == 0) != 0 {
		aa = c5
		goto I
	}
	aM = m.G1
	Fn11366(m, aM+6592, h, aM+896)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[92])))
	if c6 == 0 {
		goto d
	}
	aa = c6
I:
	gr = m.G1
	*(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[92]))) = 0
	c7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c7 {
		goto d
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = c8
	if c8 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
d:
	gw = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[92])))
	if gx != 0 {
		goto J
	}
	c9 = -1
K:
	aN = c9
	goto g
E:
	dc = m.G1
	dd = m.G6
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	m.Env.PyErr_SetString(m, de, dc+100623)
	a = m.M
	aN = -1
	goto g
G:
	aR = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aR {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aR + 1
L:
	aS = m.G1
	aT = m.Env.PyImport_AddModuleRef(m, aS+21141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[94]))) = aT
	if aT == 0 {
		g = ab
		h = 1
		goto b
	}
	aU = m.G1
	aV = m.Env.PyImport_AddModuleRef(m, aU+69297)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[95]))) = aV
	if aV == 0 {
		g = ab
		h = 1
		goto b
	}
	aW = 0
	ac = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[92])))
	dg = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[94])))
	dh = m.Env.PyObject_SetAttrString(m, df, ac+89047, dg)
	a = m.M
	if !(aW <= dh) {
		g = aW
		h = 1
		goto b
	}
	di = m.G7
	ad = *(*int32)(unsafe.Add(a, uint32(di)))
	if ad&-65536 == 51314688 {
		goto M
	}
	aX = 16
	*(*int32)(unsafe.Add(a, uint32(f+32))) = int32(uint32(ad) >> 24)
	*(*int32)(unsafe.Add(a, uint32(f+36))) = int32(uint32(ad)>>(uint(aX)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 64424509443
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ae + 6597
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = ae + 58501
	aY = f + 48
	dj = m.Env.PyOS_snprintf(m, aY, int32(200), ae+80033, f+aX)
	a = m.M
	aZ = 1
	af = 0
	dk = m.Env.PyErr_WarnEx(m, af, aY, aZ)
	a = m.M
	if dk < af {
		g = af
		h = aZ
		goto b
	}
M:
	a0 = 0
	dl = m.G1
	a1 = m.Env.PyTuple_New(m, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[96]))) = a1
	if a1 == 0 {
		g = a0
		h = 1
		goto b
	}
	a2 = 0
	a3 = m.G1
	a4 = m.Env.PyBytes_FromStringAndSize(m, a3+107899, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[97]))) = a4
	if a4 == 0 {
		g = a2
		h = 1
		goto b
	}
	a5 = 0
	a6 = m.G1
	a7 = m.Env.PyUnicode_FromStringAndSize(m, a6+107899, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[98]))) = a7
	if a7 == 0 {
		g = a5
		h = 1
		goto b
	}
	ag = 0
	i = m.Env.PyBytes_FromStringAndSize(m, ag, int32(2428))
	a = m.M
	if i == ag {
		g = ag
		h = 1
		goto b
	}
	E = i + 16
	a8 = 0
	a9 = a8
	ah = a8
N:
	dm = m.G1
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(dm+632784+ah))))
	y = a9
	S = dn | 65280
	t = ah + 1
O:
	if S&1 == 0 {
		goto P
	}
	do = m.G1
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(do+632784+t))))
	*(*uint8)(unsafe.Add(a, uint32(E+y))) = uint8(dp)
	ba = 1
	U = y + ba
	V = t + ba
Q:
	if 2428 <= uint32(U) {
		goto R
	}
	if S&512 == 0 {
		a9 = U
		ah = V
		goto N
	}
	y = U
	S = int32(uint32(S) >> 1)
	t = V
	goto O
R:
	if V != 1215 {
		goto S
	}
	am = 0
	W = am
	an = am
	ao = am
T:
	dt = m.G1
	du = int32(*(*uint16)(unsafe.Add(a, uint32(dt+632512+W))))
	be = du & 1023
	bf = 0
	X = m.Env.PyUnicode_DecodeUTF8(m, E+an, be, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = X
	if X == bf {
		Y = X
		goto h
	}
	if uint32(ao) < 11 {
		Y = X
		goto h
	}
	m.Env.PyUnicode_InternInPlace(m, f+48)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(f)+48))
	Y = dv
h:
	if Y != 0 {
		goto U
	}
	bg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bg {
		goto f
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bh
	if bh != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	g = 0
	h = 1
	goto b
P:
	bb = t + 2
	dq = m.G1
	bc = dq + 632784 + t
	bd = int32(*(*int8)(unsafe.Add(a, uint32(bc))))
	ai = bd & 255
	F = int32(*(*uint8)(unsafe.Add(a, uint32(bc+1))))
	if bd <= -1 {
		goto V
	}
	aj = bb
	T = F
	ak = ai
i:
	al = T + 3
	if al == 0 {
		goto W
	}
	base.MemoryCopy(m, E+y, E+(y-(ak+T))+-3, al)
W:
	U = al + y
	V = aj
	goto Q
V:
	if !(base.I32_extend8_s(F) < 0) {
		aj = bb
		T = F & 31
		ak = F<<2&384 + ai
		goto i
	}
	dr = m.G1
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(dr+632784+t+2))))
	aj = t + 3
	T = ds
	ak = F<<7&16256 + ai
	goto i
j:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	g = c3
	h = c4
	goto b
S:
	gk = m.G1
	gl = m.G6
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	m.Env.PyErr_SetString(m, gm, gk+78537)
	a = m.M
	aK = 0
	aL = 1
	c1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c1 {
		g = aK
		h = aL
		goto b
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c2
	if c2 != 0 {
		g = aK
		h = aL
		goto b
	}
	c3 = aK
	c4 = aL
	goto j
X:
	dx = m.G1
	n = E + bi
	bk = m.Env.PyBytes_FromStringAndSize(m, n, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[99]))) = bk
	if bk == 0 {
		goto e
	}
	dy = m.G1
	bl = m.Env.PyBytes_FromStringAndSize(m, n+7, int32(13))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[100]))) = bl
	if bl == 0 {
		goto e
	}
	dz = m.G1
	bm = m.Env.PyBytes_FromStringAndSize(m, n+20, int32(45))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[101]))) = bm
	if bm == 0 {
		goto e
	}
	dA = m.G1
	bn = m.Env.PyBytes_FromStringAndSize(m, n+65, int32(13))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[102]))) = bn
	if bn == 0 {
		goto e
	}
	dB = m.G1
	bo = m.Env.PyBytes_FromStringAndSize(m, n+78, int32(21))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[103]))) = bo
	if bo == 0 {
		goto e
	}
	dC = m.G1
	bp = m.Env.PyBytes_FromStringAndSize(m, n+99, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[104]))) = bp
	if bp == 0 {
		goto e
	}
	dD = m.G1
	bq = m.Env.PyBytes_FromStringAndSize(m, n+131, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[105]))) = bq
	if bq == 0 {
		goto e
	}
	dE = m.G1
	br = m.Env.PyBytes_FromStringAndSize(m, n+143, int32(25))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[106]))) = br
	if br == 0 {
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bs {
		goto k
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bt
	if bt != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	ap = 148
Y:
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF+1030116+ap)))
	dH = m.Env.PyObject_Hash(m, dG)
	a = m.M
	if dH == -1 {
		goto f
	}
	bu = ap + 4
	if bu != 440 {
		ap = bu
		goto Y
	}
	dI = m.Env.PyErr_Occurred(m)
	a = m.M
	if dI != 0 {
		goto c
	}
	dJ = m.G8
	*(*int32)(unsafe.Add(a, uint32(f))) = dJ
	bv = 1
	G = m.Env.PyTuple_Pack(m, bv, f)
	a = m.M
	if G == 0 {
		goto Z
	}
	bw = m.G1
	bx = Fn11352(m, 0, bw+892720, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[107]))) = bx
	by = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < by {
		bA = bx
		goto aa
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bz
	if bz != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ab:
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[107])))
	bA = dL
aa:
	if bA != 0 {
		goto l
	}
Z:
	dM = m.Env.PyErr_Occurred(m)
	a = m.M
	if dM == 0 {
		goto l
	}
	g = 1
	h = bv
	goto b
U:
	dw = m.G1
	*(*int32)(unsafe.Add(a, uint32(dw+1030116+W+148))) = Y
	bi = an + be
	bj = ao + 1
	if bj != 65 {
		W = W + 4
		an = bi
		ao = bj
		goto T
	}
	goto X
e:
	aI = 0
	aJ = 1
	cZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cZ {
		g = aI
		h = aJ
		goto b
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c0
	if c0 == 0 {
		c3 = aI
		c4 = aJ
		goto j
	}
	g = aI
	h = aJ
	goto b
c:
	cY = 1
	g = cY
	h = cY
	goto b
l:
	dN = m.Env.PyErr_Occurred(m)
	a = m.M
	if dN != 0 {
		goto c
	}
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[108])))
	if dP == 0 {
		goto ac
	}
	aq = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[92])))
	dR = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[109])))
	dS = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[110])))
	dT = m.Env.PyObject_SetAttr(m, dQ, dR, dS)
	a = m.M
	if dT < 0 {
		goto c
	}
ac:
	ar = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ar == 0 {
		goto c
	}
	dU = m.G1
	dV = m.Env.PyDict_GetItemString(m, ar, dU+6597)
	a = m.M
	if dV != 0 {
		goto ad
	}
	bB = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[92])))
	dX = m.Env.PyDict_SetItemString(m, ar, bB+6597, dW)
	a = m.M
	if dX < 0 {
		goto c
	}
ad:
	dY = Fn11353(m)
	a = m.M
	if dY < 0 {
		goto c
	}
	dZ = Fn11354(m)
	a = m.M
	if dZ < 0 {
		goto c
	}
	d0 = Fn11355(m)
	a = m.M
	if d0 < 0 {
		goto c
	}
	d1 = Fn11356(m)
	a = m.M
	if d1 < 0 {
		goto c
	}
	d2 = Fn11357(m)
	a = m.M
	if d2 < 0 {
		goto c
	}
	o = 1
	d3 = Fn11358(m)
	a = m.M
	if !(0 <= d3) {
		g = o
		h = 1
		goto b
	}
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[111])))
	z = Fn11359(m, d5)
	a = m.M
	if z == 0 {
		g = o
		h = 3
		goto b
	}
	bC = 0
	bD = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[93])))
	d7 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[111])))
	d8 = m.Env.PyDict_SetItem(m, d6, d7, z)
	a = m.M
	if bC <= d8 {
		goto ae
	}
	c = 3
	e = z
	d = bC
a:
	cU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cU {
		goto m
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cV
	if cV != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if d == 0 {
		g = o
		h = c
		goto b
	}
	cW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cW {
		g = o
		h = c
		goto b
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cX
	if cX != 0 {
		g = o
		h = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = o
	h = c
	goto b
ae:
	bE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bE {
		goto n
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bF
	if bF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[112])))
	A = Fn11359(m, ea)
	a = m.M
	if A == 0 {
		g = o
		h = 4
		goto b
	}
	bG = 0
	bH = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[93])))
	ec = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[112])))
	ed = m.Env.PyDict_SetItem(m, eb, ec, A)
	a = m.M
	if !(bG <= ed) {
		c = 4
		e = A
		d = bG
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bI {
		goto o
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bJ
	if bJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
o:
	as = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[113])))
	ef = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[114])))
	eg = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[115])))
	b = Fn11360(m, ee, ef, eg)
	a = m.M
	if b == 0 {
		g = o
		h = 8
		goto b
	}
	eh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ei = m.G9
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[116])))
	bM = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[117])))
	if eh != ei {
		goto af
	}
	ej = m.Env.PyDict_SetItem(m, b, bM, bL)
	a = m.M
	bN = ej
ag:
	bO = 0
	if bO <= bN {
		goto ah
	}
	c = 42
	e = b
	d = bO
	goto a
af:
	ek = m.Env.PyObject_SetItem(m, b, bM, bL)
	a = m.M
	bN = ek
	goto ag
ah:
	Z = 44
	at = 0
	H = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[118])))
	em = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[114])))
	en = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[93])))
	eo = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[119])))
	j = Fn11361(m, H+892576, el, at, em, en, eo)
	a = m.M
	if j == at {
		c = Z
		e = b
		d = at
		goto a
	}
	ep = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, j)
	a = m.M
	eq = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[120])))
	bP = m.Env.PyObject_CallObject(m, er, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = bP
	if bP == 0 {
		c = Z
		e = b
		d = j
		goto a
	}
	es = m.G20
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = et
	bQ = m.Env.PyTuple_FromArray(m, f+48, int32(1))
	a = m.M
	if bQ == 0 {
		c = Z
		e = b
		d = j
		goto a
	}
	eu = *(*int32)(unsafe.Add(a, uint32(j)+56))
	*(*int32)(unsafe.Add(a, uint32(eu)+8)) = bQ
	ev = m.G2
	*(*int32)(unsafe.Add(a, uint32(j)+72)) = ev + 6489
	ew = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ex = m.G9
	ey = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[121])))
	if ew != ex {
		goto ai
	}
	ez = m.Env.PyDict_SetItem(m, b, bR, j)
	a = m.M
	bS = ez
aj:
	if 0 <= bS {
		goto ak
	}
	c = Z
	e = b
	d = j
	goto a
ai:
	eA = m.Env.PyObject_SetItem(m, b, bR, j)
	a = m.M
	bS = eA
	goto aj
ak:
	bT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bT {
		goto p
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bU
	if bU != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	bV = 47
	au = 0
	I = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[122])))
	eC = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[114])))
	eD = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[93])))
	eE = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[123])))
	p = Fn11361(m, I+892592, eB, au, eC, eD, eE)
	a = m.M
	if p == au {
		c = bV
		e = b
		d = au
		goto a
	}
	eF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, p)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eH = m.G9
	eI = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[124])))
	if eG != eH {
		goto al
	}
	eJ = m.Env.PyDict_SetItem(m, b, bW, p)
	a = m.M
	bX = eJ
am:
	if 0 <= bX {
		goto an
	}
	c = bV
	e = b
	d = p
	goto a
al:
	eK = m.Env.PyObject_SetItem(m, b, bW, p)
	a = m.M
	bX = eK
	goto am
an:
	bY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bY {
		goto q
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bZ
	if bZ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	av = 50
	aw = 0
	J = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[125])))
	eM = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[114])))
	eN = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[93])))
	eO = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[126])))
	B = Fn11361(m, J+892608, eL, aw, eM, eN, eO)
	a = m.M
	if B == aw {
		c = av
		e = b
		d = aw
		goto a
	}
	eP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = B
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = b0
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[127])))
	u = Fn11363(m, eR, f+52, -2147483647)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b1 {
		goto r
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b2
	if b2 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	if u == 0 {
		c = av
		e = b
		d = b0
		goto a
	}
	eS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eT = m.G9
	eU = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[128])))
	if eS != eT {
		goto ao
	}
	eV = m.Env.PyDict_SetItem(m, b, b3, u)
	a = m.M
	b4 = eV
ap:
	if 0 <= b4 {
		goto aq
	}
	c = av
	e = b
	d = u
	goto a
ao:
	eW = m.Env.PyObject_SetItem(m, b, b3, u)
	a = m.M
	b4 = eW
	goto ap
aq:
	b5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b5 {
		goto s
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b6
	if b6 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	ax = 54
	ay = 0
	K = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[129])))
	eY = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[114])))
	eZ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[93])))
	e0 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[130])))
	C = Fn11361(m, K+892624, eX, ay, eY, eZ, e0)
	a = m.M
	if C == ay {
		c = ax
		e = b
		d = ay
		goto a
	}
	e1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = C
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = b7
	e2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[127])))
	v = Fn11363(m, e3, f+52, -2147483647)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b8 {
		goto t
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b9
	if b9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
t:
	if v == 0 {
		c = ax
		e = b
		d = b7
		goto a
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e5 = m.G9
	e6 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[131])))
	if e4 != e5 {
		goto ar
	}
	e7 = m.Env.PyDict_SetItem(m, b, ca, v)
	a = m.M
	cb = e7
as:
	if 0 <= cb {
		goto at
	}
	c = ax
	e = b
	d = v
	goto a
ar:
	e8 = m.Env.PyObject_SetItem(m, b, ca, v)
	a = m.M
	cb = e8
	goto as
at:
	cc = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cc {
		goto u
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cd
	if cd != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	az = 58
	aA = 0
	L = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[132])))
	fa = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[114])))
	fb = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[93])))
	fc = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[133])))
	D = Fn11361(m, L+892640, e9, aA, fa, fb, fc)
	a = m.M
	if D == aA {
		c = az
		e = b
		d = aA
		goto a
	}
	fd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = D
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = ce
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[127])))
	w = Fn11363(m, ff, f+52, -2147483647)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cf {
		goto v
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cg
	if cg != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
v:
	if w == 0 {
		c = az
		e = b
		d = ce
		goto a
	}
	fg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fh = m.G9
	fi = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[134])))
	if fg != fh {
		goto au
	}
	fj = m.Env.PyDict_SetItem(m, b, ch, w)
	a = m.M
	ci = fj
av:
	if 0 <= ci {
		goto aw
	}
	c = az
	e = b
	d = w
	goto a
au:
	fk = m.Env.PyObject_SetItem(m, b, ch, w)
	a = m.M
	ci = fk
	goto av
aw:
	cj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cj {
		goto w
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ck
	if ck != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
w:
	cl = 62
	aB = 0
	N = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[135])))
	fm = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[114])))
	fn = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[93])))
	fo = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[136])))
	q = Fn11361(m, N+892656, fl, aB, fm, fn, fo)
	a = m.M
	if q == aB {
		c = cl
		e = b
		d = aB
		goto a
	}
	fp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, q)
	a = m.M
	fq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fr = m.G9
	fs = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[137])))
	if fq != fr {
		goto ax
	}
	ft = m.Env.PyDict_SetItem(m, b, cm, q)
	a = m.M
	cn = ft
ay:
	if 0 <= cn {
		goto az
	}
	c = cl
	e = b
	d = q
	goto a
ax:
	fu = m.Env.PyObject_SetItem(m, b, cm, q)
	a = m.M
	cn = fu
	goto ay
az:
	co = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < co {
		goto x
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cp
	if cp != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	cq = 69
	aC = 0
	O = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[138])))
	fw = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[114])))
	fx = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[93])))
	fy = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[139])))
	r = Fn11361(m, O+892672, fv, aC, fw, fx, fy)
	a = m.M
	if r == aC {
		c = cq
		e = b
		d = aC
		goto a
	}
	fz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, r)
	a = m.M
	fA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fB = m.G9
	fC = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[140])))
	if fA != fB {
		goto aA
	}
	fD = m.Env.PyDict_SetItem(m, b, cr, r)
	a = m.M
	cs = fD
aB:
	if 0 <= cs {
		goto aC
	}
	c = cq
	e = b
	d = r
	goto a
aA:
	fE = m.Env.PyObject_SetItem(m, b, cr, r)
	a = m.M
	cs = fE
	goto aB
aC:
	ct = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ct {
		goto y
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cu
	if cu != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	aD = 72
	aE = 0
	P = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[141])))
	fG = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[114])))
	fH = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[93])))
	fI = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[142])))
	k = Fn11361(m, P+892688, fF, aE, fG, fH, fI)
	a = m.M
	if k == aE {
		c = aD
		e = b
		d = aE
		goto a
	}
	fJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, k)
	a = m.M
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[120])))
	aF = m.Env.PyObject_CallObject(m, fL, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = aF
	if aF == 0 {
		c = aD
		e = b
		d = k
		goto a
	}
	fM = m.G58
	cv = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < cv {
		goto aD
	}
	fN = m.G58
	*(*int32)(unsafe.Add(a, uint32(fN))) = cv + 1
aD:
	fO = m.G58
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = fO
	fP = m.G2
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = fP + 6490
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fR = m.G9
	fS = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[143])))
	if fQ != fR {
		goto aE
	}
	fT = m.Env.PyDict_SetItem(m, b, cw, k)
	a = m.M
	cx = fT
aF:
	if 0 <= cx {
		goto aG
	}
	c = aD
	e = b
	d = k
	goto a
aE:
	fU = m.Env.PyObject_SetItem(m, b, cw, k)
	a = m.M
	cx = fU
	goto aF
aG:
	cy = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cy {
		goto z
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cz
	if cz != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	cA = 99
	aG = 0
	Q = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[144])))
	fW = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[114])))
	fX = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[93])))
	fY = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[145])))
	s = Fn11361(m, Q+892704, fV, aG, fW, fX, fY)
	a = m.M
	if s == aG {
		c = cA
		e = b
		d = aG
		goto a
	}
	fZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f1 = m.G9
	f2 = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[146])))
	if f0 != f1 {
		goto aH
	}
	f3 = m.Env.PyDict_SetItem(m, b, cB, s)
	a = m.M
	cC = f3
aI:
	if 0 <= cC {
		goto aJ
	}
	c = cA
	e = b
	d = s
	goto a
aH:
	f4 = m.Env.PyObject_SetItem(m, b, cB, s)
	a = m.M
	cC = f4
	goto aI
aJ:
	cD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cD {
		goto A
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cE
	if cE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
A:
	cF = 8
	cG = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[113])))
	f6 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[96])))
	x = Fn11365(m, f5, f6, b)
	a = m.M
	if x == 0 {
		c = cF
		e = b
		d = 0
		goto a
	}
	f7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	cH = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[93])))
	f9 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[113])))
	ga = m.Env.PyDict_SetItem(m, f8, f9, x)
	a = m.M
	if ga < 0 {
		c = cF
		e = b
		d = x
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cI {
		goto B
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cJ
	if cJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
B:
	cK = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cK {
		goto C
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cL
	if cL != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
C:
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		goto c
	}
	cM = 0
	aH = 1
	cN = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[147])))
	gc = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[148])))
	gd = m.Env.PyDict_SetItem(m, l, gb, gc)
	a = m.M
	if gd < cM {
		c = aH
		e = l
		d = cM
		goto a
	}
	cO = 0
	cP = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[149])))
	gf = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[150])))
	gg = m.Env.PyDict_SetItem(m, l, ge, gf)
	a = m.M
	if gg < cO {
		c = aH
		e = l
		d = cO
		goto a
	}
	cQ = 0
	cR = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[93])))
	gi = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[151])))
	gj = m.Env.PyDict_SetItem(m, gh, gi, l)
	a = m.M
	if gj < cQ {
		c = aH
		e = l
		d = cQ
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cS {
		goto d
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cT
	if cT != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
H:
	gs = m.Env.PyErr_Occurred(m)
	a = m.M
	if gs != 0 {
		goto d
	}
	gt = m.G1
	gu = m.G3
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	m.Env.PyErr_SetString(m, gv, gt+6592)
	a = m.M
	goto d
J:
	c9 = 0
	goto K
}
func Fn12255(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dQ = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dQ
	fj = *(*int64)(unsafe.Add(a, uint32(ba)+uint32(_consts[153])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 59195
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab + 29282
	dT = m.G16
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_Format(m, dU, ab+107279, b)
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
	Fn11890(m, dO+59177, 1179, dO+1278)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ay + 59195
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ay + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ay + 29282
	fg = m.G16
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = m.Env.PyErr_Format(m, fh, ay+107279, b+32)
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
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[154])))
	o = Fn11885(m, d8)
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
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ec
	C = Fn11883(m, I, bu, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	Fn11849(m, aM)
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
	Fn11890(m, dD+59177, at, dD+1278)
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
	dX = Fn12076(m, l3, bb, b+88, b+56, l2, aa, dW+59195)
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
	dS = Fn12076(m, l3, bb, b+88, b+56, l2, aa, dR+59195)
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
	ed = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[157])))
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
	Fn11924(m, C, ac, ac, ac)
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
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[154])))
	g = Fn11885(m, eg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	aN = 1198
	if g == 0 {
		y = aN
		goto a
	}
	eh = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[158])))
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
	D = Fn11883(m, J, bK, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	Fn11849(m, aQ)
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
	Fn11924(m, D, aR, aR, aR)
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
	bY = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[159])))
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
	ae = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[160])))
	aW = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[161])))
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
	eC = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[163])))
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
	eL = Fn12088(m, x, p)
	a = m.M
	a2 = eL
ad:
	if a2 == 0 {
		r = ag
		goto k
	}
w:
	cr = m.G1
	Fn11890(m, cr+59177, 1201, cr+1278)
	a = m.M
	Fn12089(m, K, b+108, b+100, b+104)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cs = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cs {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = cs + 1
a5:
	ct = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[164])))
	a3 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[154])))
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
	Fn12089(m, S, b+84, b+80, b+76)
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
	cw = Fn11897(m, a3)
	a = m.M
	if cw == 0 {
		goto J
	}
	d = cw
	goto ae
a7:
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[165])))
	e0 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	e1 = m.G33
	if e0 == e1 {
		f = ai
		goto ah
	}
	cx = Fn12077(m, ai, eZ)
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
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[165])))
	e4 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	e5 = m.G33
	if e4 == e5 {
		q = aj
		goto bg
	}
	cy = Fn12077(m, aj, e3)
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
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[166])))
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
	O = Fn12120(m, b+88, 3, e8+e9+4, cA<<(uint(cB)%32)>>(uint(cC)%32)+int32(uint32(cA)>>(uint(cD)%32))&cE|(cz<<(uint(cB)%32)>>(uint(cC)%32)+int32(uint32(cz)>>(uint(cD)%32))&cE))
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
	Q = Fn11883(m, P, cO, cN)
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
	Fn11924(m, Q, R, R, fc)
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
func Fn12298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	gE = *(*int64)(unsafe.Add(a, uint32(ew)+uint32(_consts[167])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aE + 59110
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aE + 107899
	eE = m.G16
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = m.Env.PyErr_Format(m, eF, aE+107279, b)
	a = m.M
d:
	eu = m.G1
	Fn11890(m, eu+59045, 1861, eu+1278)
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
	Fn11890(m, ej+59045, u, ej+1278)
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
	by = Fn11897(m, aY)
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
	eC = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[164])))
	aY = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[168])))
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
	ey = Fn12076(m, l3, l1+l2<<2, b+64, b+60, l2, aW, ex+59110)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aC + 59110
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aC + 107899
	ez = m.G16
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = m.Env.PyErr_Format(m, eA, aC+107279, b+32)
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
	bC = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[169])))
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
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[170])))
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
	eR = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[164])))
	a0 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[171])))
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
	bL = Fn11897(m, a0)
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
	bQ = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[172])))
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
	bX = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[173])))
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
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[174])))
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
	a6 = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[175])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[165])))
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
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[176])))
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
	aL = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[165])))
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
	fs = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[164])))
	bg = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[177])))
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
	cE = Fn11897(m, bg)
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
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[178])))
	i = fz
br:
	cI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cI {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cI + 1
bs:
	fA = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[179])))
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
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[180])))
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
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[181])))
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
	aS = Fn12120(m, b+64, 3, gC+gD+1, dR<<(uint(dS)%32)>>(uint(dT)%32)+int32(uint32(dR)>>(uint(dU)%32))&dV|(dQ<<(uint(dS)%32)>>(uint(dT)%32)+int32(uint32(dQ)>>(uint(dU)%32))&dV))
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
	cR = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[182])))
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
	cP = Fn12202(m, aO)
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
	m.Env.PyErr_SetString(m, fK, fI+78107)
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
	f8 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[164])))
	bi = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[171])))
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
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[178])))
	o = fV
bG:
	cY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cY {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cY + 1
bH:
	fW = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[182])))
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
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[165])))
	f2 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	f3 = m.G33
	if f2 == f3 {
		H = aP
		goto bL
	}
	c1 = Fn12077(m, aP, f1)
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
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[183])))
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
	aQ = Fn12120(m, b+64, 3, f6+f7+1, c5<<(uint(c6)%32)>>(uint(c7)%32)+int32(uint32(c5)>>(uint(c8)%32))&c9|(c4<<(uint(c6)%32)>>(uint(c7)%32)+int32(uint32(c4)>>(uint(c8)%32))&c9))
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
	dj = Fn11897(m, bi)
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
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[178])))
	p = gf
bO:
	do = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < do {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = do + 1
bP:
	gg = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[179])))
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
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[180])))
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
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[181])))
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
	bj = Fn12120(m, b+64, 3, gw+gx+1, dD<<(uint(dE)%32)>>(uint(dF)%32)+int32(uint32(dD)>>(uint(dG)%32))&dH|(dC<<(uint(dE)%32)>>(uint(dF)%32)+int32(uint32(dC)>>(uint(dG)%32))&dH))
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
	dw = Fn12202(m, aR)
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
	m.Env.PyErr_SetString(m, gr, gp+78107)
	a = m.M
	goto i
aq:
	U = k
	V = bj
	goto e
}
func Fn12552(m *base.Module, l0 int32) int32 {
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
	bh = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[184])))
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
	m.Env.PyErr_SetString(m, dQ, dO+104078)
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
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[184]))) = l0
	al = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[185]))) = al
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
	bm = m.Env.PyImport_AddModuleRef(m, bl+21141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[186]))) = bm
	if bm == 0 {
		E = y
		goto c
	}
	bn = m.G1
	bo = m.Env.PyImport_AddModuleRef(m, bn+69297)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[187]))) = bo
	if bo == 0 {
		E = y
		goto c
	}
	bp = 0
	aF = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[184])))
	dS = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[186])))
	dT = m.Env.PyObject_SetAttrString(m, dR, aF+89047, dS)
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aH + 42182
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aH + 58501
	br = b + 64
	dV = m.Env.PyOS_snprintf(m, br, int32(200), aH+80033, b+bq)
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
	dH = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[184])))
	if dH == 0 {
		goto Z
	}
	f6 = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[185])))
	if aj^1|base.B2i32(f7 == 0) != 0 {
		aE = dH
		goto aa
	}
	bf = m.G1
	Fn12561(m, bf+42177, ak, bf+2304)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[184])))
	if dI == 0 {
		goto e
	}
	aE = dI
aa:
	f8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[184]))) = 0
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
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[184])))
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
	*(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[188]))) = bs
	if bs == aJ {
		f = aJ
		g = y
		goto a
	}
	aK = 0
	bt = m.G1
	bu = m.Env.PyBytes_FromStringAndSize(m, bt+107899, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[189]))) = bu
	if bu == aK {
		f = aK
		g = y
		goto a
	}
	aL = 0
	bv = m.G1
	bw = m.Env.PyUnicode_FromStringAndSize(m, bv+107899, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[190]))) = bw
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
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(dY+707184+aN))))
	W = by
	am = dZ | 65280
	J = aN + 1
ae:
	if am&1 == 0 {
		goto af
	}
	d0 = m.G1
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(d0+707184+J))))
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
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(d5+706848+aq))))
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
	bB = d2 + 707184 + J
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
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(d3+707184+J+2))))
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
	m.Env.PyErr_SetString(m, f4, f2+78537)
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
	*(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[191]))) = bJ
	if bJ == 0 {
		goto p
	}
	ea = m.G1
	bK = m.Env.PyBytes_FromStringAndSize(m, aV+102, int32(23))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[192]))) = bK
	if bK == 0 {
		goto p
	}
	eb = m.G1
	bL = m.Env.PyBytes_FromStringAndSize(m, aV+125, int32(438))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[193]))) = bL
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
	ed = *(*int32)(unsafe.Add(a, uint32(ec+1039236+aW)))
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
	*(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[194]))) = bP
	if bP == 0 {
		E = K
		goto c
	}
	eg = m.G1
	bQ = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[195]))) = bQ
	if bQ == 0 {
		E = K
		goto c
	}
	eh = m.G1
	bR = m.Env.PyLong_FromLong(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[196]))) = bR
	if bR == 0 {
		E = K
		goto c
	}
	ei = m.G1
	bS = m.Env.PyLong_FromLong(m, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[197]))) = bS
	if bS == 0 {
		E = K
		goto c
	}
	ej = m.G1
	bT = m.Env.PyLong_FromLong(m, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[198]))) = bT
	if bT == 0 {
		E = K
		goto c
	}
	ek = m.G1
	bU = m.Env.PyLong_FromLong(m, int32(9))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[199]))) = bU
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
	bX = Fn12553(m, 0, bW+911152, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[200]))) = bX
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
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[200])))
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
	*(*int32)(unsafe.Add(a, uint32(d8+1039236+aq+104))) = as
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
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[201])))
	if es == 0 {
		goto as
	}
	b1 = 0
	aX = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[184])))
	eu = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[202])))
	ev = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[203])))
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
	ey = m.Env.PyDict_GetItemString(m, aY, ex+42182)
	a = m.M
	if ey != 0 {
		goto at
	}
	b4 = 0
	b5 = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[184])))
	eA = m.Env.PyDict_SetItemString(m, aY, b5+42182, ez)
	a = m.M
	if eA < b4 {
		u = b4
		goto b
	}
at:
	p = m.G1
	aZ = m.G9
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[204]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[205]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[206]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[207]))) = p + 1039660
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[208]))) = p + 1039612
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[209]))) = p + 1039540
	b6 = 0
	eB = Fn12554(m)
	a = m.M
	if eB < b6 {
		u = b6
		goto b
	}
	b7 = 0
	eC = Fn12555(m)
	a = m.M
	if eC < b7 {
		u = b7
		goto b
	}
	b8 = 0
	eD = Fn12556(m)
	a = m.M
	if eD < b8 {
		u = b8
		goto b
	}
	a0 = 0
	eE = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[210])))
	z = Fn12557(m, eF, a0, a0)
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
	eG = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[185])))
	eH = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[210])))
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
	Fn12558(m, af, b+60, b+52, b+48)
	a = m.M
	cd = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eJ
	a1 = 0
	eK = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[212])))
	Y = Fn12557(m, eK, b+64, 1)
	a = m.M
	if Y == a1 {
		a2 = a1
		goto A
	}
	ce = 0
	eL = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[211])))
	Z = Fn12559(m, Y, eM)
	a = m.M
	if Z == ce {
		a2 = ce
		goto A
	}
	cf = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[185])))
	eO = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[213])))
	eP = m.Env.PyDict_SetItem(m, eN, eO, Z)
	a = m.M
	if 0 <= eP {
		goto av
	}
	a2 = Z
A:
	Fn12551(m, Y)
	a = m.M
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cg
	Fn12551(m, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cg
	eQ = m.G3
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = Fn12560(m, af, eR)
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
	Fn12563(m, af, fZ, f0, f1)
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
	a3 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[211])))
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
	e7 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[185])))
	e8 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[214])))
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
	Fn12561(m, av+42182, 5, av+2304)
	a = m.M
	Fn12562(m, af, b+56, b+44, b+40)
	a = m.M
	eW = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[185])))
	eX = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[213])))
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
	Fn12551(m, eT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = au
	eU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn12551(m, eU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = au
	eV = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn12551(m, eV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = au
	goto B
aB:
	Fn12551(m, cl)
	a = m.M
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cm
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn12551(m, e0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cm
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn12551(m, e1)
	a = m.M
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn12563(m, af, e2, e3, e4)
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
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[215])))
	n = Fn12564(m, fS)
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
	fT = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[185])))
	fU = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[211])))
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
	fW = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[185])))
	fX = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[216])))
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
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[210])))
	q = Fn12564(m, fb)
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
	ct = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[217])))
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
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[210])))
	r = Fn12564(m, fh)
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
	cz = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[218])))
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
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[210])))
	s = Fn12564(m, fn)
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
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[210])))
	B = Fn12564(m, ft)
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
	cD = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[219])))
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
	t = Fn12565(m, A, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	if t != 0 {
		goto aM
	}
	cH = N
	goto aL
aN:
	fu = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[220])))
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
	ag = Fn12565(m, t, O)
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
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fz
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	aa = Fn12566(m, e, b+68, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aa
	Fn12551(m, a6)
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
	fA = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[185])))
	fB = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[222])))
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
	fD = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[215])))
	fE = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[223])))
	fF = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[185])))
	fG = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[224])))
	P = Fn12567(m, ah+911136, fD, a7, fE, fF, fG)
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
	fI = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[185])))
	fJ = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[215])))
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
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[213])))
	c = Fn12564(m, fM)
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
	m.Env.PyErr_SetString(m, gc, ga+42177)
	a = m.M
	goto e
ab:
	dL = 0
	goto ac
}
