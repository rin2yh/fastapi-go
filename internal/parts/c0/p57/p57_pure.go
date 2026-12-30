//go:build !arm64 && !amd64

package p57

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p56"
	"unsafe"
)

func Fn6786(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ai, fh, b, c, fi, fj, bC, fk, fl, fm, bD, bE, fn, a2, fo, aj int32
	var bF, bG, fp, fq, fr, a3, a4, a5, bH, bI, bJ, bK, bL, fs, ft, bM int32
	var fu, a6, a7, a8, bN, bO, bP, D, fv, fw, aA, aB, bQ, bR, bS, bT int32
	var bU, ak, Y, bV, bW, Z, bX, bY, bZ, b0, b1, a9, fx, b2, b3, O int32
	var fy, b4, b5, b6, E, b7, fz, b8, b9, P, ba, ca, cb, bb, fA, F int32
	var bc, fB, aC, bd, cc, cd, ce, cf, al, cg, ch, ci, cj, fC, aD, ck int32
	var cl, cm, cn, am, co, cp, cq, fD, fE, fF, aE, cr, cs, be, an, d int32
	var ct, cu, fG, bf, Q, fH, cv, bg, cw, bh, cx, fI, g, h, i, bi int32
	var cy, cz, fJ, fK, fL, fM, G, cA, fN, fO, fP, bj, fQ, cB, fR, fS int32
	var fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, ao, e, f4, f5, f6 int32
	var aa, f7, f8, r, cC, cD, cE, cF, cG, ap, cH, f9, ga, cI, cJ, cK int32
	var cL, cM, cN, cO, bk, gb, j, R, cP, cQ, gc, aF, aG, bl, A, bm int32
	var cR, gd, cS, cT, bn, ge, aq, bo, cU, gf, cV, cW, gg, cX, aH, aI int32
	var bp, cY, gh, cZ, c0, gi, c1, gj, gk, gl, c2, c3, c4, gm, gn, S int32
	var bq, c5, c6, gp, gq, c7, c8, c9, da, db, dc, gr, br, gs, ar, dd int32
	var de, gt, gu, gv, df, bs, H, gw, gx, ab, as, dg, dh, bt, bu, di int32
	var dj, T, I, aJ, aK, dk, J, dl, dm, dn, do, bv, dp, gy, dq, gz int32
	var dr, gA, gB, ds, dt, du, dv, dw, dx, gC, dy, K, dz, gD, gE, gF int32
	var dA, gG, gH, gI, dB, at, dC, dD, dE, dF, U, dG, bw, gJ, gK, ac int32
	var dH, dI, dJ, dK, dL, dM, aL, dN, dO, bx, dP, dQ, au, av, aw, ax int32
	var dR, dS, dT, dU, dV, dW, aM, s, t, u, v, w, x, aN, dX, dY int32
	var dZ, d0, d1, d2, d3, d4, d5, p, l, n, k, o, y, d6, aO, d7 int32
	var d8, d9, aP, ea, eb, ec, ed, ee, ef, gL, gM, gN, ad, gO, eg, gP int32
	var gQ, gR, eh, gS, gT, gU, gV, V, ei, ej, ek, el, em, en, eo, gW int32
	var ep, gX, gY, eq, gZ, z, L, ay, ae, N, g0, g1, g2, g3, g4, by int32
	var er, es, g5, g6, g7, g8, bz, B, af, C, et, aQ, eu, ev, ew, ex int32
	var aR, ey, ez, aS, eA, eB, eC, aT, eD, eE, eF, aU, eG, eH, eI, aV int32
	var eJ, eK, eL, eM, eN, eO, eP, eQ, eR, q, g9, eS, ha, eT, hb, hc int32
	var hd, eU, he, hf, hg, hh, W, eV, eW, eX, eY, eZ, e0, e1, hi, aW int32
	var e2, e3, bA, bB, e4, ag, X, e5, e6, hj, f, aX, e7, e8, aY, e9 int32
	var fa, aZ, fb, fc, hk, fd, az, a0, ah, hl, fe, ff int32
	var fg, a1 int64
	_, _, _ = fL, fP, gF
	ai = 0
	fh = m.G0
	b = fh - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ai
	fi = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch fi {
	case 0:
		goto aC
	case 1:
		goto aD
	case 2:
		goto aE
	case 3:
		goto aF
	case 4:
		goto aG
	default:
		fe = b
		ff = ai
	}
aH:
	m.G0 = fe + 64
	return ff
f:
	hl = *(*int32)(unsafe.Add(a, uint32(ah)+60))
	fe = ah
	ff = hl
	goto aH
i:
	*(*int32)(unsafe.Add(a, uint32(az)+56)) = -1
	Fn6566(m, az)
	a = m.M
	ah = a0
	goto f
a:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aX == 0 {
		goto m
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < e7 {
		goto m
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = e8
	if e8 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
m:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aY == 0 {
		goto n
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < e9 {
		goto n
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fa
	if fa != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
n:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aZ == 0 {
		goto o
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fb {
		goto o
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fc
	if fc != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
o:
	hk = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if hk == 0 {
		az = l0
		a0 = b
		goto i
	}
	fd = m.G1
	Fn6730(m)
	a = m.M
	Fn6553(m, fd+57147, f, fd+2799)
	a = m.M
	az = l0
	a0 = b
	goto i
g:
	e5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(X)+60)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < e6 {
		az = ag
		a0 = X
		goto i
	}
	hj = m.G5
	*(*int32)(unsafe.Add(a, uint32(hj))) = e6 + 1
	az = ag
	a0 = X
	goto i
O:
	if 1073741823 < bB {
		ag = l0
		X = b
		goto g
	}
	e4 = bB + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = e4
	if e4 != 0 {
		ag = l0
		X = b
		goto g
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	ag = l0
	X = b
	goto g
c:
	if q == 0 {
		ag = l0
		X = b
		goto g
	}
	g9 = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[0])))
	ha = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(ha)+64))
	if eT != 0 {
		goto aI
	}
	hb = m.Env.PyObject_Call(m, q, eS, int32(0))
	a = m.M
	W = hb
P:
	eV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eV {
		goto Q
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eW
	if eW != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Q:
	eX = 629
	if W == 0 {
		f = eX
		goto a
	}
	eY = Fn6729(m, l0, W, b+60)
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eZ {
		goto R
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = e0
	if e0 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
R:
	if eY == 1 {
		goto aJ
	}
	if eY != 0 {
		f = eX
		goto a
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	hi = *(*int32)(unsafe.Add(a, uint32(e1)))
	bA = e1
	bB = hi
	goto O
S:
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
	q = eQ
	goto c
aK:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aS == 0 {
		goto p
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eA {
		goto p
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eB
	if eB != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
p:
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eC
	aT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aT == eC {
		goto q
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eD {
		goto q
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eE
	if eE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
q:
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eF
	aU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aU == eF {
		goto r
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eG {
		goto r
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eH
	if eH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
r:
	eI = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aV = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = ay
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eJ
	if aV == eJ {
		goto s
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eK {
		goto s
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eL
	if eL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
s:
	if L == 0 {
		goto t
	}
	eM = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eM {
		goto t
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eN
	if eN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
t:
	if N == 0 {
		q = ae
		goto c
	}
	eO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eO {
		q = ae
		goto c
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eP
	if eP != 0 {
		q = ae
		goto c
	}
	eQ = ae
	eR = N
	goto S
e:
	et = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aQ = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(et))) = af
	if aQ == 0 {
		goto u
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eu {
		goto u
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ev
	if ev != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
u:
	if B == 0 {
		goto v
	}
	ew = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ew {
		goto v
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ex
	if ex != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
v:
	aR = 629
	if C == 0 {
		f = aR
		goto a
	}
	ey = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ey {
		f = aR
		goto a
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ez
	if ez != 0 {
		f = aR
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	f = aR
	goto a
w:
	g0 = m.G31
	if z == g0 {
		goto T
	}
	g1 = m.G30
	if z == g1 {
		goto T
	}
	g2 = m.G5
	if z != g2 {
		goto aL
	}
T:
	g3 = m.G31
	by = base.B2i32(z == g3)
aM:
	er = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < er {
		goto U
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = es
	if es != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
U:
	if by < 0 {
		B = L
		af = ay
		C = N
		goto e
	}
	if by != 0 {
		goto aK
	}
	g5 = m.Env.PyThreadState_Get(m)
	a = m.M
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn6583(m, g5, g6, g7, g8)
	a = m.M
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bz
	B = L
	af = ay
	C = N
	goto e
b:
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d6
	aO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aO == d6 {
		goto x
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < d7 {
		goto x
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = d8
	if d8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
x:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d9
	aP = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aP == d9 {
		goto y
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ea {
		goto y
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eb
	if eb != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
y:
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ec
	if p == ec {
		goto z
	}
	ed = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ed {
		goto z
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ee
	if ee != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
z:
	ef = m.G1
	Fn6553(m, ef+57107, y, ef+2799)
	a = m.M
	Fn6713(m, l1, b+48, b+56, b+52)
	a = m.M
	gL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gN
	ad = m.Env.PyTuple_FromArray(m, b+36, int32(3))
	a = m.M
	if ad == 0 {
		B = l
		af = n
		C = o
		goto e
	}
	gO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(gO)+64))
	if eg != 0 {
		goto aN
	}
	gP = m.Env.PyObject_Call(m, k, ad, int32(0))
	a = m.M
	V = gP
V:
	ei = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ei {
		goto W
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ej
	if ej != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
W:
	ek = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ek {
		goto X
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = el
	if el != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
X:
	if V == 0 {
		B = l
		af = n
		C = o
		goto e
	}
	em = Fn6729(m, l0, V, b+60)
	a = m.M
	en = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < en {
		goto Y
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eo
	if eo != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
Y:
	if em == 1 {
		goto aO
	}
	if em != 0 {
		B = l
		af = n
		C = o
		goto e
	}
	gW = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ep
	z = gW
	L = l
	ay = n
	ae = ep
	N = o
	goto w
Z:
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
	p = dZ
	l = d0
	n = d1
	k = d2
	o = d3
	y = d4
	goto b
d:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aN == 0 {
		p = s
		l = t
		n = u
		k = v
		o = w
		y = x
		goto b
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dX {
		p = s
		l = t
		n = u
		k = v
		o = w
		y = x
		goto b
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dY
	if dY != 0 {
		p = s
		l = t
		n = u
		k = v
		o = w
		y = x
		goto b
	}
	dZ = s
	d0 = t
	d1 = u
	d2 = v
	d3 = w
	d4 = x
	d5 = aN
	goto Z
j:
	s = aM
	t = g
	u = h
	v = d
	w = i
	x = 631
	goto d
aa:
	aM = 0
	goto j
ab:
	if au == 0 {
		goto A
	}
	dR = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dR {
		goto A
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dS
	if dS != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
A:
	if av == 0 {
		goto B
	}
	dT = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dT {
		goto B
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dU
	if dU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
B:
	if ax == 0 {
		q = aw
		goto c
	}
	dV = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dV {
		q = aw
		goto c
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dW
	if dW == 0 {
		eQ = aw
		eR = ax
		goto S
	}
	q = aw
	goto c
ac:
	K = *(*int32)(unsafe.Add(a, uint32(dy)+20))
	if K != 0 {
		goto aP
	}
	dz = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dz + 76004
	gD = m.G15
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = m.Env.PyErr_Format(m, gE, dz+77819, b+32)
	a = m.M
	s = 0
	t = g
	u = h
	v = d
	w = i
	x = 633
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	c7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c7 {
		goto ad
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c8
	if c8 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ad:
	c9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c9 {
		goto ae
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = da
	if da != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ae:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = db
	dc = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[1])))
	br = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[2])))
	gs = *(*int32)(unsafe.Add(a, uint32(br)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, gr, br, gs)
	a = m.M
	if ar == db {
		goto aQ
	}
	dd = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dd {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = dd + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar
	H = ar
aS:
	gw = *(*int32)(unsafe.Add(a, uint32(H)+4))
	gx = m.G43
	if gw == gx {
		goto aT
	}
	T = H
	I = 0
	aJ = -2147483648
	aK = b + 40
C:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dk
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I
	J = Fn6546(m, T, aK, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J
	if I == dk {
		goto D
	}
	dl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dl {
		goto D
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dm
	if dm != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
D:
	dn = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dn {
		goto af
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = do
	if do != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
af:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bv
	dp = 631
	if J == bv {
		s = bv
		t = g
		u = h
		v = d
		w = i
		x = dp
		goto d
	}
	gy = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[3])))
	gz = *(*int32)(unsafe.Add(a, uint32(J)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(gz)+76))
	if dr == 0 {
		goto aU
	}
	gA = m.T0[dr].(func(*base.Module, int32, int32, int32) int32)(m, J, dq, j)
	a = m.M
	ds = gA
aV:
	dt = 0
	if ds < dt {
		s = dt
		t = g
		u = h
		v = d
		w = i
		x = dp
		goto d
	}
	du = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < du {
		goto ag
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dv
	if dv != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	dw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dw {
		goto ah
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dx
	if dx != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	gC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dy = gC
	goto ac
aW:
	gp = m.G4
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	m.Env.PyErr_SetObject(m, gq, b3)
	a = m.M
	f = a9
	goto a
h:
	bq = 629
	c5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c5 {
		f = bq
		goto a
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = c6
	if c6 != 0 {
		f = bq
		goto a
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	f = bq
	goto a
aX:
	gm = m.G4
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	m.Env.PyErr_SetObject(m, gn, b9)
	a = m.M
	S = E
	goto h
E:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	ct = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ct {
		goto ai
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cu
	if cu != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	fG = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bf = fG
aY:
	Q = *(*int32)(unsafe.Add(a, uint32(bf)))
	if Q == 0 {
		goto aZ
	}
	fH = m.G5
	if Q != fH {
		goto a0
	}
aZ:
	cv = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if cv != 0 {
		bf = cv
		goto aY
	}
	bg = 0
	g = bg
	h = bg
	i = bg
a1:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = be
	bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(bi)+28))
	if cy != 0 {
		goto a2
	}
	cz = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cz + 80475
	fJ = m.G15
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_Format(m, fK, cz+77819, b)
	a = m.M
	s = 0
	t = g
	u = h
	v = d
	w = i
	x = 630
	goto d
aj:
	fv = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fw = m.G43
	if fv == fw {
		goto a3
	}
	bU = b + 40
	ak = D
	Y = 0
	bV = -2147483648
a4:
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y
	Z = Fn6546(m, ak, bU, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	if Y == bW {
		goto F
	}
	bX = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bX {
		goto F
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bY
	if bY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bZ {
		goto ak
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = b0
	if b0 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ak:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b1
	a9 = 629
	if Z == b1 {
		f = a9
		goto a
	}
	fx = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[4])))
	O = m.Env.X_PyType_Lookup(m, b2, b3)
	a = m.M
	if O == 0 {
		goto aW
	}
	fy = *(*int32)(unsafe.Add(a, uint32(O)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(fy)+136))
	if b4 != 0 {
		goto a5
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b5 {
		E = O
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = b5 + 1
	E = O
al:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b7
	fz = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[5])))
	P = m.Env.X_PyType_Lookup(m, b8, b9)
	a = m.M
	if P == b7 {
		goto aX
	}
	ba = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(ba)+136))
	if ca != 0 {
		goto a6
	}
	cb = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cb {
		F = P
		bc = ba
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cb + 1
	F = P
	bc = ba
am:
	fB = m.G43
	if bc == fB {
		goto a7
	}
	al = F
	cg = 0
	ch = b + 40
	ci = -2147483648
a8:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cg
	fC = Fn6546(m, al, ch, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fC
	aD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aD == cj {
		goto G
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ck {
		goto G
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cl
	if cl != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	cm = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cm {
		goto an
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cn
	if cn != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
an:
	am = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if am == 0 {
		S = E
		goto h
	}
	co = Fn6729(m, l0, am, b+60)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cp {
		goto ao
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cq
	if cq != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	if co == 1 {
		goto a9
	}
	if co != 0 {
		S = E
		goto h
	}
	fD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	fE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	be = fD
	an = fE
	d = E
	goto E
aG:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	if l2 != 0 {
		goto ba
	}
	f = 629
	goto a
aF:
	fs = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ft = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a1
	bM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fu = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a1
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = a1
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ft
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fs
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fu
	if l2 == 0 {
		B = a7
		af = a6
		C = a8
		goto e
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bN {
		z = l2
		L = a7
		ay = a6
		ae = bM
		N = a8
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bN + 1
	z = l2
	L = a7
	ay = a6
	ae = bM
	N = a8
	goto w
aE:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fg = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = fg
	bK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = fg
	if l2 != 0 {
		au = bI
		av = bL
		aw = bJ
		ax = bK
		goto ab
	}
	s = 0
	t = bI
	u = bL
	v = bJ
	w = bK
	x = 634
	goto d
aD:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a5
	if l2 == 0 {
		S = a4
		goto h
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bH {
		be = l2
		an = a5
		d = a4
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bH + 1
	be = l2
	an = a5
	d = a4
	goto E
aC:
	fj = m.G5
	if l2 == fj {
		goto bb
	}
	bC = 628
	if l2 == 0 {
		f = bC
		goto a
	}
	fk = m.G1
	fl = m.G10
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	m.Env.PyErr_SetString(m, fm, fk+79133)
	a = m.M
	f = bC
	goto a
bb:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bD
	bE = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[1])))
	a2 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[6])))
	fo = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, fn, a2, fo)
	a = m.M
	if aj == bD {
		goto bc
	}
	bF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bF {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bF + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj
	D = aj
	goto aj
bc:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto ap
	}
	fp = m.G11
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = m.Env.PyErr_GivenExceptionMatches(m, bG, fq)
	a = m.M
	if fr != 0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	f = 629
	goto a
ap:
	a3 = Fn6556(m, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a3
	if a3 != 0 {
		D = a3
		goto aj
	}
	f = 629
	goto a
be:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ap
ba:
	bO = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bO {
		ag = l0
		X = b
		goto g
	}
	bP = bO + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = bP
	bA = l2
	bB = bP
	goto O
a3:
	aA = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bQ {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bQ + 1
bf:
	bR = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bR {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bR + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB
	bS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bS {
		goto aq
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bT
	if bT != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aq:
	bU = b + 36
	ak = aB
	Y = aA
	bV = 1
	goto a4
a5:
	b6 = m.T0[b4].(func(*base.Module, int32, int32, int32) int32)(m, O, Z, b2)
	a = m.M
	if b6 == 0 {
		f = a9
		goto a
	}
	E = b6
	goto al
a6:
	bb = m.T0[ca].(func(*base.Module, int32, int32, int32) int32)(m, P, Z, b8)
	a = m.M
	if bb == 0 {
		S = E
		goto h
	}
	fA = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	F = bb
	bc = fA
	goto am
a7:
	aC = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aC
	bd = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cc {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cc + 1
bh:
	cd = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cd {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cd + 1
bi:
	ce = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ce {
		goto ar
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cf
	if cf != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ar:
	al = bd
	cg = aC
	ch = b + 36
	ci = 1
	goto a8
a9:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = E
	fF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fF
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aE == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cr = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cr {
		goto H
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cs
	if cs != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ah = b
	goto f
a0:
	cw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cw {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cw + 1
bj:
	bh = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cx {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cx + 1
bk:
	fI = m.Env.PyException_GetTraceback(m, Q)
	a = m.M
	g = bh
	h = Q
	i = fI
	goto a1
a2:
	fM = m.G5
	if cy != fM {
		dy = bi
		goto ac
	}
	G = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	if G == 0 {
		cA = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = cA + 87187
		fN = m.G15
		fO = *(*int32)(unsafe.Add(a, uint32(fN)))
		fP = m.Env.PyErr_Format(m, fO, cA+77819, b+16)
		a = m.M
		aM = 0
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, uint32(G)+4))
	fQ = m.G17
	if bj != fQ {
		goto bl
	}
	cB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cB {
		e = G
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cB + 1
	fR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+8))
	ao = fS
I:
	if ao == 0 {
		goto aa
	}
	e = ao
bm:
	f4 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[7])))
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f6
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	aa = Fn6546(m, f5, b+40, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	if aa != 0 {
		goto bn
	}
	p = e
	l = g
	n = h
	k = d
	o = i
	y = 631
	goto b
bl:
	fT = m.G36
	if bj == fT {
		fU = m.G36
		fV = *(*int32)(unsafe.Add(a, uint32(fU)+44))
		fW = m.T0[fV].(func(*base.Module, int32) int32)(m, G)
		a = m.M
		ao = fW
		goto I
	}
	fX = m.G35
	if bj == fX {
		fY = m.G35
		fZ = *(*int32)(unsafe.Add(a, uint32(fY)+44))
		f0 = m.T0[fZ].(func(*base.Module, int32) int32)(m, G)
		a = m.M
		ao = f0
		goto I
	}
	f1 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[8])))
	f3 = m.Env.PyObject_Format(m, G, f2)
	a = m.M
	ao = f3
	goto I
bn:
	f7 = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[9])))
	r = m.Env.PyObject_Format(m, aa, f8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r
	if r == 0 {
		aM = e
		goto j
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cC {
		goto as
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cD
	if cD != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	cE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cF = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cG = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[10])))
	cH = 631
	f9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ga = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cI = f9 + ga + 8
	cJ = 25
	cK = 31
	cL = 2
	cM = 7
	cN = cF<<(uint(cJ)%32)>>(uint(cK)%32) + int32(uint32(cF)>>(uint(cL)%32))&cM | (cE<<(uint(cJ)%32)>>(uint(cK)%32) + int32(uint32(cE)>>(uint(cL)%32))&cM)
	cO = 4
	if cN < cO {
		goto bo
	}
	bk = cO
bp:
	gb = *(*int32)(unsafe.Add(a, uint32(cG+400560+bk<<2)))
	j = m.Env.PyUnicode_New(m, cI, gb)
	a = m.M
	if j == 0 {
		p = e
		l = g
		n = h
		k = d
		o = i
		y = cH
		goto b
	}
	R = bk >> 1
	cP = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if cP&32 == 0 {
		goto bq
	}
	if cP&64 != 0 {
		goto br
	}
	cQ = 28
bs:
	aF = j + cQ
bt:
	aG = int32(base.Ui32(int32(2147483647)) >> (uint(R) % 32))
	if aG < cI {
		goto l
	}
	bl = int32(1) << (uint(R) % 32)
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if A == 0 {
		goto J
	}
	if aG < A {
		goto l
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if bm&32 == 0 {
		goto bu
	}
	if bm&64 != 0 {
		goto bv
	}
	cR = 28
bw:
	cS = e + cR
bx:
	if int32(uint32(bm)>>2)&7 != bl {
		goto by
	}
	cT = A << (uint(R) % 32)
	if cT == 0 {
		goto J
	}
	base.MemoryCopy(m, aF, cS, cT)
J:
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if aq == 0 {
		aH = A
		goto at
	}
	if aG-aq < A {
		goto l
	}
	bo = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	if bo&32 == 0 {
		goto bz
	}
	if bo&64 != 0 {
		goto bA
	}
	cU = 28
bB:
	cV = ap + cU
bC:
	if int32(uint32(bo)>>2)&7 == bl {
		goto bD
	}
	cW = 0
	gg = m.Env.PyUnicode_CopyCharacters(m, j, A, ap, cW, aq)
	a = m.M
	if cW <= gg {
		goto K
	}
L:
	c2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c2 {
		p = e
		l = g
		n = h
		k = d
		o = i
		y = cH
		goto b
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c3
	c4 = 631
	if c3 != 0 {
		p = e
		l = g
		n = h
		k = d
		o = i
		y = c4
		goto b
	}
	dZ = e
	d0 = g
	d1 = h
	d2 = d
	d3 = i
	d4 = c4
	d5 = j
	goto Z
bo:
	bk = cN
	goto bp
bq:
	gc = *(*int32)(unsafe.Add(a, uint32(j)+28))
	aF = gc
	goto bt
br:
	cQ = 20
	goto bs
l:
	gj = m.G1
	gk = m.G44
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	m.Env.PyErr_SetString(m, gl, gj+63804)
	a = m.M
	goto L
bu:
	gd = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cS = gd
	goto bx
bv:
	cR = 20
	goto bw
by:
	bn = 0
	ge = m.Env.PyUnicode_CopyCharacters(m, j, bn, e, bn, A)
	a = m.M
	if ge < bn {
		goto L
	}
	goto J
at:
	aI = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if aI == 0 {
		goto k
	}
	if aG-aI < aH {
		goto l
	}
	bp = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if bp&32 == 0 {
		goto bE
	}
	if bp&64 != 0 {
		goto bF
	}
	cY = 28
bG:
	cZ = r + cY
bH:
	if int32(uint32(bp)>>2)&7 == bl {
		goto bI
	}
	c0 = 0
	gi = m.Env.PyUnicode_CopyCharacters(m, j, aH, r, c0, aI)
	a = m.M
	if gi < c0 {
		goto L
	}
	goto k
bz:
	gf = *(*int32)(unsafe.Add(a, uint32(ap)+28))
	cV = gf
	goto bC
bA:
	cU = 20
	goto bB
K:
	aH = aq + A
	goto at
bD:
	cX = aq << (uint(R) % 32)
	if cX == 0 {
		goto K
	}
	base.MemoryCopy(m, int32(int64(aF)+int64(A<<(uint(R)%32))), cV, cX)
	goto K
bE:
	gh = *(*int32)(unsafe.Add(a, uint32(r)+28))
	cZ = gh
	goto bH
bF:
	cY = 20
	goto bG
bI:
	c1 = aI << (uint(R) % 32)
	if c1 == 0 {
		goto k
	}
	base.MemoryCopy(m, int32(int64(aF)+int64(aH<<(uint(R)%32))), cZ, c1)
	goto k
aQ:
	de = m.Env.PyErr_Occurred(m)
	a = m.M
	if de == 0 {
		goto au
	}
	gt = m.G11
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = m.Env.PyErr_GivenExceptionMatches(m, de, gu)
	a = m.M
	if gv != 0 {
		goto bJ
	}
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = df
	aM = df
	goto j
au:
	bs = Fn6556(m, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bs
	if bs == 0 {
		goto aa
	}
	H = bs
	goto aS
bJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto au
aT:
	ab = *(*int32)(unsafe.Add(a, uint32(H)+8))
	as = *(*int32)(unsafe.Add(a, uint32(H)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dg {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dg + 1
bK:
	dh = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dh {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dh + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
	bt = 1
	bu = b + 36
	di = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < di {
		T = ab
		I = as
		aJ = bt
		aK = bu
		goto C
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dj
	if dj != 0 {
		T = ab
		I = as
		aJ = bt
		aK = bu
		goto C
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	T = ab
	I = as
	aJ = bt
	aK = bu
	goto C
aU:
	gB = m.Env.PyObject_SetAttr(m, J, dq, j)
	a = m.M
	ds = gB
	goto aV
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	dA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dA {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = dA + 1
bM:
	gG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gG
	gH = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K
	dB = 0
	at = m.Env.PyObject_VectorcallMethod(m, gI, b+36, int32(-2147483646), dB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = at
	dC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dC {
		goto av
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dD
	if dD != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
av:
	if at == 0 {
		p = dB
		l = g
		n = h
		k = d
		o = i
		y = 633
		goto b
	}
	dE = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dE {
		goto aw
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dF
	if dF != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aw:
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	dG = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dG {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = dG + 1
bN:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bw
	gJ = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U
	ac = m.Env.PyObject_VectorcallMethod(m, gK, b+36, int32(-2147483647), bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac
	dH = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dH {
		goto ax
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dI
	if dI != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	if ac == 0 {
		p = bw
		l = g
		n = h
		k = d
		o = i
		y = 634
		goto b
	}
	dJ = Fn6729(m, l0, ac, b+60)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dK {
		goto ay
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dL
	if dL != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ay:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dM
	if dJ == 1 {
		goto bO
	}
	if dJ != 0 {
		s = dM
		t = g
		u = h
		v = d
		w = i
		x = 634
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+60))
	dP = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dP {
		goto az
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = dQ
	if dQ != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	au = g
	av = h
	aw = d
	ax = i
	goto ab
bO:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aL == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dN = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dN {
		goto M
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dO
	if dO != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	ah = b
	goto f
aN:
	gQ = m.G1
	gR = m.Env.Py_EnterRecursiveCall(m, gQ+19531)
	a = m.M
	if gR != 0 {
		goto aA
	}
	eh = m.T0[eg].(func(*base.Module, int32, int32, int32) int32)(m, k, ad, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eh != 0 {
		V = eh
		goto V
	}
	gS = m.Env.PyErr_Occurred(m)
	a = m.M
	if gS != 0 {
		goto aA
	}
	gT = m.G1
	gU = m.G12
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	m.Env.PyErr_SetString(m, gV, gT+56327)
	a = m.M
aA:
	V = 0
	goto V
aO:
	gX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = gY
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = eq
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = eq
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = gZ
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	ah = b
	goto f
aL:
	g4 = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	by = g4
	goto aM
aI:
	hc = m.G1
	hd = m.Env.Py_EnterRecursiveCall(m, hc+19531)
	a = m.M
	if hd != 0 {
		goto aB
	}
	eU = m.T0[eT].(func(*base.Module, int32, int32, int32) int32)(m, q, eS, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eU != 0 {
		W = eU
		goto P
	}
	he = m.Env.PyErr_Occurred(m)
	a = m.M
	if he != 0 {
		goto aB
	}
	hf = m.G1
	hg = m.G12
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	m.Env.PyErr_SetString(m, hh, hf+56327)
	a = m.M
aB:
	W = 0
	goto P
aJ:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aW == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	e2 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < e2 {
		goto N
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = e3
	if e3 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	ah = b
	goto f
}
func Fn7754(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, e4, b, c, e5, e6, bN, e7, e8, e9, fa, bO, a0, fb, bP, fc int32
	var fd, B, fe, ff, fg, fh, bQ, a1, a2, a3, bR, a4, a5, a6, bS, ay int32
	var az, aA, bT, bU, bV, aB, fi, fj, ad, a7, bW, bX, bY, bZ, b0, b1 int32
	var b2, a8, ae, af, ag, fk, b3, a9, fl, b4, fm, fn, I, b5, b6, b7 int32
	var f, p, b8, fo, fp, b9, fq, ca, cb, fr, fs, ft, fu, cc, cd, fv int32
	var fw, ce, fx, cf, fy, cg, fz, fA, fB, fC, fD, ch, ci, fE, cj, ck int32
	var fF, cl, ba, fG, cm, cn, fH, fI, co, cp, fJ, cq, fK, cr, fL, cs int32
	var fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, J, ct, cu, cv int32
	var aC, cw, cx, cy, fY, D, fZ, K, cz, f0, bb, f1, cA, E, f2, f3 int32
	var f4, f5, f6, aD, cB, cC, f7, ah, bc, cD, bd, cE, cF, cG, cH, ai int32
	var cI, be, bf, bg, f8, f9, bh, cJ, ga, gb, aj, gc, cK, cL, cM, cN int32
	var cO, cP, cQ, gd, cR, bi, ge, cS, gf, gg, y, cT, cU, gh, gi, gj int32
	var ak, cV, bj, cW, cX, cY, cZ, c0, c1, gk, gl, al, c2, aE, c3, gm int32
	var bk, Q, gn, c4, bl, gp, c5, bm, gq, c6, gr, gs, L, c7, bn, gt int32
	var gu, c8, c9, am, gv, da, db, dc, dd, de, df, gw, dg, bo, gx, dh int32
	var gy, gz, N, di, bp, gA, gB, dj, dk, an, gC, gD, dl, dm, dn, do int32
	var dp, gE, gF, dq, gG, dr, bq, ds, gH, r, s, t, gI, dt, br, gJ int32
	var du, gK, gL, C, aF, dv, gM, bs, gN, ao, dw, dx, gO, gP, gQ, bt int32
	var ap, dy, dz, dA, dB, dC, dD, gR, aG, aq, gS, aH, gT, gU, z, dE int32
	var dF, gV, gW, gX, V, dG, bu, dH, dI, dJ, dK, dL, dM, dN, aI, dO int32
	var dP, dQ, gY, gZ, A, dR, dS, dT, g0, g1, W, dU, bv, dV, dW, dX int32
	var dY, dZ, d0, d1, aJ, d2, d3, g2, d4, g3, g4, g5, g6, g7, g8, g9 int32
	var ha, hb, hc, d5, d6, u, v, w, x, aK, d7, d8, R, X, F, G int32
	var aL, d9, ea, O, bw, eb, Y, ec, Z, ed, H, g, ee, hd, bx, he int32
	var ar, ef, eg, hf, hg, hh, eh, o, hi, hj, hk, hl, ei, hm, ej, by int32
	var ek, bz, bA, el, em, bB, en, hn, as, eo, bC, bD, ep, ho, eq, bE int32
	var aa, hp, hq, hr, aM, bF, er, bG, es, hs, et, bH, eu, ht, ev, at int32
	var bI, hu, aN, ew, ex, hv, hw, aO, ey, ez, eA, eB, eC, eD, aP, eE int32
	var bJ, eF, hx, hy, au, eG, hz, eH, eI, av, eJ, bK, eK, eL, S, hA int32
	var hB, hC, hD, hE, hF, P, T, eM, aQ, eN, eO, eP, eQ, eR, eS, h int32
	var i, d, j, eT, aR, aS, aT, aU, aV, eU, eV, k, l, e, n, aW int32
	var eW, eX, ab, aw, U, ax, aX, eY, eZ, hG, e0, aY, bL, aZ, hH, e1 int32
	var e2 int32
	var e3, bM, hI, ac float64
	_, _, _, _ = fU, g7, hc, hw
	q = 0
	e4 = m.G0
	b = e4 - 96
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch e5 {
	case 0:
		goto aB
	case 1:
		goto aC
	case 2:
		goto aD
	default:
		e1 = b
		e2 = q
	}
aE:
	m.G0 = e1 + 96
	return e2
q:
	hH = *(*int32)(unsafe.Add(a, uint32(aZ)+92))
	e1 = aZ
	e2 = hH
	goto aE
r:
	*(*int32)(unsafe.Add(a, uint32(aY)+56)) = -1
	Fn7624(m, aY)
	a = m.M
	aZ = bL
	goto q
h:
	aX = *(*int32)(unsafe.Add(a, uint32(U)+80))
	if aX == 0 {
		goto s
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eY {
		goto s
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eZ
	if eZ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
s:
	hG = *(*int32)(unsafe.Add(a, uint32(aw)+88))
	if hG == 0 {
		aY = ab
		bL = U
		goto r
	}
	e0 = m.G1
	Fn7742(m)
	a = m.M
	Fn7613(m, e0+3246, ax, e0+2708)
	a = m.M
	aY = ab
	bL = U
	goto r
b:
	aW = *(*int32)(unsafe.Add(a, uint32(e)+84))
	if aW == 0 {
		ab = k
		aw = l
		U = e
		ax = n
		goto h
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eW {
		ab = k
		aw = l
		U = e
		ax = n
		goto h
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eX
	if eX != 0 {
		ab = k
		aw = l
		U = e
		ax = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	ab = k
	aw = l
	U = e
	ax = n
	goto h
U:
	eU = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eU {
		k = aR
		l = aS
		e = aT
		n = aV
		goto b
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eV
	if eV != 0 {
		k = aR
		l = aS
		e = aT
		n = aV
		goto b
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	k = aR
	l = aS
	e = aT
	n = aV
	goto b
a:
	eT = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if eT == 0 {
		k = h
		l = i
		e = d
		n = j
		goto b
	}
	aR = h
	aS = i
	aT = d
	aU = eT
	aV = j
	goto U
e:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aL == 0 {
		goto t
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < d9 {
		goto t
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ea
	if ea != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
t:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	if O != 0 {
		goto aF
	}
	eb = 0
	H = eb
	g = eb
u:
	ee = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[13])))
	bx = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[14])))
	he = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, hd, bx, he)
	a = m.M
	if ar == 0 {
		goto aG
	}
	ef = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ef {
		o = ar
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = ef + 1
	o = ar
V:
	if g == o {
		aN = 1
		goto v
	}
	hi = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+84))
	if -1 < hj {
		goto w
	}
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if hk&64 == 0 {
		goto w
	}
	hl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(hl)+84))
	if -1 < ei {
		goto W
	}
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if hm&64 == 0 {
		goto W
	}
	ej = 1
	if g == o {
		as = ej
		goto i
	}
	by = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if by == 0 {
		goto aH
	}
	ek = *(*int32)(unsafe.Add(a, uint32(by)+8))
	if 1 <= ek {
		goto aI
	}
	eo = 0
aJ:
	aN = eo
v:
	ew = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ew {
		goto X
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ex
	if ex != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
X:
	if O == 0 {
		goto Y
	}
	hv = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if hv == H {
		goto Y
	}
	hw = m.Env.PyException_SetTraceback(m, O, H)
	a = m.M
Y:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = O
	if aO == 0 {
		goto x
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ey {
		goto x
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ez
	if ez != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
x:
	if g == 0 {
		goto y
	}
	eA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eA {
		goto y
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eB
	if eB != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	if H == 0 {
		goto z
	}
	eC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eC {
		goto z
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eD
	if eD != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
z:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aP
	if aN == aP {
		P = l1
		T = R
		goto A
	}
	eE = m.G1
	Fn7613(m, eE+3197, R, eE+2708)
	a = m.M
	Fn7744(m, l1, b+80, b+88, b+84)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	eF = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < eF {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = eF + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bJ
	hx = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[15])))
	au = Fn7604(m, hy)
	a = m.M
	if au == 0 {
		goto B
	}
	eG = 0
	hz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn7645(m, au, eG, eG, hz)
	a = m.M
	eH = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eH {
		goto B
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eI
	if eI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
B:
	av = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eJ
	Fn7588(m, eJ)
	a = m.M
	Fn7756(m, av, b+64, b+60, b+56)
	a = m.M
	Fn7744(m, av, b+76, b+72, b+68)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eK = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < eK {
		goto Z
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = eL
	if eL != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
Z:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = S
	hA = *(*int32)(unsafe.Add(a, uint32(b)+64))
	hB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	hC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn7757(m, av, hA, hB, hC)
	a = m.M
	hD = *(*int32)(unsafe.Add(a, uint32(b)+76))
	hE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	hF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn7640(m, av, hD, hE, hF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	P = av
	T = 121
A:
	eM = *(*int32)(unsafe.Add(a, uint32(P)+92))
	aQ = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = X
	if aQ == 0 {
		goto C
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eN {
		goto C
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eO
	if eO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
C:
	if F == 0 {
		goto D
	}
	eP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eP {
		goto D
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eQ
	if eQ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
D:
	if G == 0 {
		h = l0
		i = P
		d = b
		j = T
		goto a
	}
	eR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eR {
		h = l0
		i = P
		d = b
		j = T
		goto a
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eS
	if eS != 0 {
		h = l0
		i = P
		d = b
		j = T
		goto a
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	h = l0
	i = P
	d = b
	j = T
	goto a
c:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aK == 0 {
		R = u
		X = v
		F = w
		G = x
		goto e
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < d7 {
		R = u
		X = v
		F = w
		G = x
		goto e
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = d8
	if d8 != 0 {
		R = u
		X = v
		F = w
		G = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	R = u
	X = v
	F = w
	G = x
	goto e
aa:
	b2 = l2
	a8 = bY
	ae = bZ
	af = b0
	ag = b1
ab:
	switch a8 {
	case 0:
		goto aL
	default:
	}
	gc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b2
	Fn7588(m, gc)
	a = m.M
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cK
	if af == cK {
		goto E
	}
	cL = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cL {
		goto E
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cM
	if cM != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
E:
	if ae == 0 {
		goto F
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cN {
		goto F
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cO
	if cO != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
F:
	if ag == 0 {
		goto G
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cP {
		goto G
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cQ
	if cQ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
G:
	gd = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[16])))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ge = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(ge)+72))
	if cS == 0 {
		goto aM
	}
	gf = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, bi, cR)
	a = m.M
	y = gf
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	cT = 123
	if y == 0 {
		h = l0
		i = l1
		d = b
		j = cT
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cU {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = cU + 1
aO:
	gh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gh
	gi = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y
	ak = m.Env.PyObject_VectorcallMethod(m, gj, b+48, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	cV = *(*int32)(unsafe.Add(a, uint32(y)))
	if cV < 1073741824 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
H:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cZ
	if ak == cZ {
		h = l0
		i = l1
		d = b
		j = cT
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c0 {
		goto ac
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = c1
	if c1 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	a8 = 0
	goto ab
ad:
	bU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bU {
		goto ae
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bV
	if bV != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ae:
	if bT == 0 {
		goto aQ
	}
	aB = 106
	fi = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[18])))
	ad = Fn7604(m, fj)
	a = m.M
	if ad == 0 {
		k = l0
		l = l1
		e = b
		n = aB
		goto b
	}
	a7 = 0
	Fn7645(m, ad, a7, a7, a7)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bW {
		k = l0
		l = l1
		e = b
		n = aB
		goto b
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bX
	if bX != 0 {
		k = l0
		l = l1
		e = b
		n = aB
		goto b
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	k = l0
	l = l1
	e = b
	n = aB
	goto b
l:
	bY = 1
	bZ = ay
	b0 = az
	b1 = aA
	goto aa
aD:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	if l2 != 0 {
		goto aR
	}
	u = 119
	v = a4
	w = a5
	x = a6
	goto c
aC:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	if l2 != 0 {
		goto aS
	}
	u = 117
	v = a1
	w = a2
	x = a3
	goto c
aB:
	e6 = m.G5
	if l2 == e6 {
		goto aT
	}
	bN = 94
	if l2 == 0 {
		h = l0
		i = l1
		d = b
		j = bN
		goto a
	}
	e7 = m.G1
	e8 = m.G10
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	m.Env.PyErr_SetString(m, e9, e7+79133)
	a = m.M
	h = l0
	i = l1
	d = b
	j = bN
	goto a
aT:
	fa = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[19])))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fb = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(fb)+72))
	if bP == 0 {
		goto aU
	}
	fc = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, a0, bO)
	a = m.M
	B = fc
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	if B != 0 {
		goto aW
	}
	k = l0
	l = l1
	e = b
	n = 105
	goto b
aU:
	fd = m.Env.PyObject_GetAttr(m, a0, bO)
	a = m.M
	B = fd
	goto aV
aW:
	fe = m.G31
	if B == fe {
		goto af
	}
	ff = m.G30
	if B == ff {
		goto af
	}
	fg = m.G5
	if B != fg {
		goto aX
	}
af:
	fh = m.G31
	bT = base.B2i32(B == fh)
	goto ad
aX:
	bQ = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if 0 <= bQ {
		bT = bQ
		goto ad
	}
	h = l0
	i = l1
	d = b
	j = 105
	goto a
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l2
	bR = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bR {
		ay = a1
		az = a2
		aA = a3
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bR + 1
	ay = a1
	az = a2
	aA = a3
	goto l
aR:
	bS = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bS {
		ay = a4
		az = a5
		aA = a6
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bS + 1
	ay = a4
	az = a5
	aA = a6
	goto l
aQ:
	bY = 0
	bZ = q
	b0 = q
	b1 = q
	goto aa
I:
	d5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d5 {
		u = aF
		v = r
		w = s
		x = t
		goto c
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d6
	if d6 != 0 {
		u = aF
		v = r
		w = s
		x = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	u = aF
	v = r
	w = s
	x = t
	goto c
ag:
	g8 = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = g8
	g9 = m.G1
	ha = m.G10
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = m.Env.PyErr_Format(m, hb, g9+82676, b)
	a = m.M
	k = l0
	l = l1
	e = b
	n = 111
	goto b
ah:
	g3 = *(*int32)(unsafe.Add(a, uint32(di)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g3
	g4 = m.G1
	g5 = m.G10
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = m.Env.PyErr_Format(m, g6, g4+50570, b+16)
	a = m.M
	h = l0
	i = l1
	d = b
	j = 112
	goto a
ai:
	gI = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[20])))
	br = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gJ = *(*int32)(unsafe.Add(a, uint32(br)+4))
	du = *(*int32)(unsafe.Add(a, uint32(gJ)+72))
	if du == 0 {
		goto aY
	}
	gK = m.T0[du].(func(*base.Module, int32, int32) int32)(m, br, dt)
	a = m.M
	C = gK
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	aF = 116
	if C == 0 {
		u = aF
		v = r
		w = s
		x = t
		goto c
	}
	dv = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[13])))
	bs = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[21])))
	gN = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, gM, bs, gN)
	a = m.M
	if ao == 0 {
		goto a0
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dw {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dw + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao
	ap = ao
a2:
	dy = m.Env.PyObject_IsInstance(m, C, ap)
	a = m.M
	if dy == -1 {
		goto I
	}
	dz = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dz {
		goto aj
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dA
	if dA != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	dB = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dB {
		goto ak
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dC
	if dC != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ak:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dD
	gR = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[20])))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gS = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(gS)+72))
	if dy == dD {
		goto a3
	}
	if aH == 0 {
		goto a4
	}
	gT = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, aq, aG)
	a = m.M
	z = gT
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	dE = 117
	if z == 0 {
		u = dE
		v = r
		w = s
		x = t
		goto c
	}
	dF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dF {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = dF + 1
a6:
	gV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gV
	gW = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z
	V = m.Env.PyObject_VectorcallMethod(m, gX, b+48, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V
	dG = *(*int32)(unsafe.Add(a, uint32(z)))
	if dG < 1073741824 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
J:
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dK
	if V == dK {
		u = dE
		v = r
		w = s
		x = t
		goto c
	}
	dL = Fn7741(m, l0, V, b+92)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dM {
		goto al
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dN
	if dN != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
al:
	if dL == 1 {
		goto a8
	}
	if dL == 0 {
		goto a9
	}
	R = 117
	X = r
	F = s
	G = t
	goto e
ba:
	dr = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dr {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = dr + 1
bb:
	bq = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ds {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = ds + 1
bc:
	gH = m.Env.PyException_GetTraceback(m, Q)
	a = m.M
	r = Q
	s = bq
	t = gH
	goto ai
d:
	gp = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[16])))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gq = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(gq)+72))
	if c6 == 0 {
		goto bd
	}
	gr = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, bm, c5)
	a = m.M
	L = gr
be:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	if L != 0 {
		goto bf
	}
	h = l0
	i = l1
	d = b
	j = 111
	goto a
j:
	gm = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bk = gm
bg:
	Q = *(*int32)(unsafe.Add(a, uint32(bk)))
	if Q == 0 {
		goto bh
	}
	gn = m.G5
	if Q != gn {
		goto ba
	}
bh:
	c4 = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	if c4 != 0 {
		bk = c4
		goto bg
	}
	bl = 0
	r = bl
	s = bl
	t = bl
	goto ai
am:
	if c3 != 0 {
		goto d
	}
	goto j
m:
	c3 = base.B2i32(aE < 1)
	goto am
K:
	if al == 0 {
		goto d
	}
	if ah&2 != 0 {
		goto bi
	}
	c2 = al
bj:
	aE = c2
	goto m
bk:
	gk = *(*int32)(unsafe.Add(a, uint32(K)+12))
	gl = *(*int32)(unsafe.Add(a, uint32(D)+12))
	al = gk - gl
	goto K
aL:
	fk = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[16])))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fl = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(fl)+72))
	if b4 == 0 {
		goto bl
	}
	fm = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, a9, b3)
	a = m.M
	I = fm
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	if I != 0 {
		goto bn
	}
	k = l0
	l = l1
	e = b
	n = 109
	goto b
bl:
	fn = m.Env.PyObject_GetAttr(m, a9, b3)
	a = m.M
	I = fn
	goto bm
bn:
	b5 = m.Env.PyObject_Size(m, I)
	a = m.M
	if b5 == -1 {
		aR = l0
		aS = l1
		aT = b
		aU = I
		aV = 109
		goto U
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b6 {
		goto an
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b7
	if b7 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
an:
	f = m.Env.PyLong_FromSsize_t(m, b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	if f == 0 {
		k = l0
		l = l1
		e = b
		n = 109
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fo = m.G35
	if b8 != fo {
		goto bo
	}
	fp = m.G5
	if f == fp {
		goto bp
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(b9) {
		goto bq
	}
	fq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ca = fq * (1 - b9&3)
	if ca != 0 {
		goto br
	}
	cb = *(*int32)(unsafe.Add(a, uint32(p)))
	if cb < 1073741824 {
		ba = cb
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	ct = p
bs:
	cu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cu {
		goto ao
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cv
	if cv != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ao:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ct
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cw
	if aC == cw {
		goto N
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cx {
		goto N
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cy
	if cy != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	fY = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[23])))
	fZ = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if D == fZ {
		goto ap
	}
	if K == D {
		goto d
	}
	cz = *(*int32)(unsafe.Add(a, uint32(K)+4))
	f0 = m.G35
	if cz != f0 {
		goto bt
	}
	ac = *(*float64)(unsafe.Add(a, uint32(K)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if 15 < uint32(bb) {
		goto bu
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if base.F64_le(ac, base.F64_convert_i32_s(f1*(1-bb&3))) != 0 {
		goto d
	}
	goto j
n:
	if 0 <= aj {
		c3 = aj
		goto am
	}
	h = l0
	i = l1
	d = b
	j = 110
	goto a
ap:
	ga = m.Env.PyObject_RichCompare(m, K, D, int32(1))
	a = m.M
	gb = Fn7605(m, ga)
	a = m.M
	aj = gb
	goto n
bt:
	f7 = m.G36
	if cz != f7 {
		goto ap
	}
	ah = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if ah != bc {
		goto bv
	}
	ai = int32(uint32(ah) >> 3)
bw:
	if ai == 0 {
		goto d
	}
	if ai == 1 {
		goto bk
	}
	cI = ai<<2 + 8
	be = ai
	bf = K + cI
	bg = D + cI
bx:
	f8 = *(*int32)(unsafe.Add(a, uint32(bf)))
	f9 = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = f8 - f9
	if uint32(be) < 2 {
		al = bh
		goto K
	}
	cJ = -4
	if bh == 0 {
		be = be + -1
		bf = bf + cJ
		bg = bg + cJ
		goto bx
	}
	al = bh
	goto K
bu:
	if uint64(base.I64_reinterpret_f64(ac)<<1) < 18437736874454810624 {
		goto by
	}
	if base.F64_le(ac, float64(0)) == 0 {
		goto j
	}
	goto d
bz:
	h = l0
	i = l1
	d = b
	j = 109
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	if J == 0 {
		goto bz
	}
	ct = J
	goto bs
bA:
	fW = *(*int32)(unsafe.Add(a, uint32(p)+12))
	fX = m.Env.PyLong_FromSsize_t(m, fW*(1-ch&3)-cj)
	a = m.M
	J = fX
	goto f
bB:
	fV = m.Env.PyNumber_Subtract(m, p, f)
	a = m.M
	J = fV
	goto f
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	h = l0
	i = l1
	d = b
	j = 109
	goto a
P:
	fI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	co = *(*int32)(unsafe.Add(a, uint32(fI)+48))
	if co == 0 {
		goto o
	}
	cp = *(*int32)(unsafe.Add(a, uint32(co)+4))
	if cp == 0 {
		goto o
	}
	fJ = m.G41
	cq = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, p, f)
	a = m.M
	if fJ != cq {
		J = cq
		goto f
	}
	fK = m.G41
	cr = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < cr {
		goto o
	}
	fL = m.G41
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = cs
	if cs != 0 {
		goto o
	}
	fM = m.G41
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 45
	fN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+12))
	fP = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fQ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fO
	fR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 48
	fS = m.G10
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_Format(m, fT, fR+125184, b+32)
	a = m.M
	goto O
aq:
	fG = m.G36
	cm = *(*int32)(unsafe.Add(a, uint32(fG)+48))
	if cm == 0 {
		goto P
	}
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	if cn == 0 {
		goto P
	}
	fH = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, p, f)
	a = m.M
	J = fH
	goto f
L:
	*(*int32)(unsafe.Add(a, uint32(p))) = ba + 1
	goto M
bo:
	fC = m.G36
	if b8 != fC {
		goto bB
	}
	fD = m.G5
	if f == fD {
		goto P
	}
	ch = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 15 < uint32(ch) {
		goto bC
	}
	ci = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(ci) {
		goto aq
	}
	fE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cj = fE * (1 - ci&3)
	if cj != 0 {
		goto bA
	}
	ck = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741824 <= ck {
		goto M
	}
	ba = ck
	goto L
bp:
	ft = m.G5
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(fu)+48))
	if cc == 0 {
		goto p
	}
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	if cd == 0 {
		goto p
	}
	fv = m.G41
	fw = m.G5
	ce = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, p, fw)
	a = m.M
	if fv != ce {
		J = ce
		goto f
	}
	fx = m.G41
	cf = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < cf {
		goto p
	}
	fy = m.G41
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(fy))) = cg
	if cg != 0 {
		goto p
	}
	fz = m.G41
	m.Env.X_Py_Dealloc(m, fz)
	a = m.M
p:
	fA = m.G1
	fB = m.G5
	Fn7755(m, p, fB, fA+124778)
	a = m.M
	goto O
Q:
	hI = *(*float64)(unsafe.Add(a, uint32(p)+8))
	fs = m.Env.PyFloat_FromDouble(m, base.F64_sub(hI, bM))
	a = m.M
	J = fs
	goto f
bq:
	e3 = m.Env.PyLong_AsDouble(m, f)
	a = m.M
	if base.F64_ne(e3, float64(-1)) != 0 {
		bM = e3
		goto Q
	}
	fr = m.Env.PyErr_Occurred(m)
	a = m.M
	if fr != 0 {
		goto O
	}
	bM = float64(-1)
	goto Q
br:
	bM = base.F64_convert_i32_s(ca)
	goto Q
bC:
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if fF&1 == 0 {
		goto aq
	}
	cl = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741824 <= cl {
		goto M
	}
	ba = cl
	goto L
by:
	cA = bb & 3
	if base.F64_ge(ac, float64(0)) == 0 {
		goto bD
	}
	if 1 < uint32(cA) {
		goto j
	}
	if base.F64_lt(ac, float64(1.073741824e+09)) != 0 {
		goto d
	}
bE:
	E = m.Env.PyObject_RichCompare(m, K, D, int32(1))
	a = m.M
	if E != 0 {
		goto bF
	}
	h = l0
	i = l1
	d = b
	j = 110
	goto a
bD:
	if cA == 0 {
		goto d
	}
	if base.F64_gt(ac, float64(-1.073741824e+09)) != 0 {
		goto j
	}
	goto bE
bF:
	f2 = m.G31
	if E == f2 {
		goto ar
	}
	f3 = m.G30
	if E == f3 {
		goto ar
	}
	f4 = m.G5
	if E != f4 {
		goto bG
	}
ar:
	f5 = m.G31
	aD = base.B2i32(E == f5)
bH:
	cB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cB {
		aj = aD
		goto n
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cC
	if cC != 0 {
		aj = aD
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	aj = aD
	goto n
bG:
	f6 = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	aD = f6
	goto bH
bv:
	cD = 3
	bd = ah & cD
	cE = bc & cD
	if uint32(cE) < uint32(bd) {
		aE = -1
		goto m
	}
	if uint32(bd) < uint32(cE) {
		aE = 1
		goto m
	}
	cF = 3
	cG = int32(uint32(ah) >> (uint(cF) % 32))
	cH = (cG - int32(uint32(bc)>>(uint(cF)%32))) * (1 - bd)
	if cH != 0 {
		aE = cH
		goto m
	}
	ai = cG
	goto bw
aM:
	gg = m.Env.PyObject_GetAttr(m, bi, cR)
	a = m.M
	y = gg
	goto aN
aP:
	bj = cV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bj
	if bj == 0 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	cX = bj
bJ:
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cY
	if cY != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto H
bI:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	cW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cW {
		goto H
	}
	cX = cW
	goto bJ
bi:
	c2 = 0 - al
	goto bj
bd:
	gs = m.Env.PyObject_GetAttr(m, bm, c5)
	a = m.M
	L = gs
	goto be
bf:
	c7 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(c7)+56))
	if bn == 0 {
		goto ag
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	if gt == 0 {
		goto ag
	}
	gu = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c8 = 111
	c9 = m.G5
	am = m.Env.PySlice_New(m, c9, gu, c9)
	a = m.M
	if am == 0 {
		k = l0
		l = l1
		e = b
		n = c8
		goto b
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	da = m.T0[gv].(func(*base.Module, int32, int32) int32)(m, L, am)
	a = m.M
	db = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < db {
		goto as
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dc
	if dc != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
as:
	if da == 0 {
		k = l0
		l = l1
		e = b
		n = c8
		goto b
	}
	dd = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dd {
		goto at
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = de
	if de != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = da
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = df
	gw = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[16])))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gx = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(gx)+72))
	if dh == df {
		goto bK
	}
	gy = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, bo, dg)
	a = m.M
	N = gy
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	if N != 0 {
		goto bM
	}
	k = l0
	l = l1
	e = b
	n = 112
	goto b
bK:
	gz = m.Env.PyObject_GetAttr(m, bo, dg)
	a = m.M
	N = gz
	goto bL
bM:
	di = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(di)+56))
	if bp == 0 {
		goto ah
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	if gA == 0 {
		goto ah
	}
	gB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dj = 112
	dk = m.G5
	an = m.Env.PySlice_New(m, dk, gB, dk)
	a = m.M
	if an == 0 {
		h = l0
		i = l1
		d = b
		j = dj
		goto a
	}
	gC = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	gD = m.T0[gC].(func(*base.Module, int32, int32, int32) int32)(m, N, an, 0)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dl {
		goto au
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dm
	if dm != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
au:
	if gD < 0 {
		h = l0
		i = l1
		d = b
		j = dj
		goto a
	}
	dn = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dn {
		goto av
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = do
	if do != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
av:
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dp
	gE = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gE
	gF = m.G37
	dq = Fn7610(m, gF, b+52, -2147483647)
	a = m.M
	Fn7588(m, dp)
	a = m.M
	if dq == 0 {
		ab = l0
		aw = l1
		U = b
		ax = 113
		goto h
	}
	gG = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dq
	Fn7588(m, gG)
	a = m.M
	aY = l0
	bL = b
	goto r
aY:
	gL = m.Env.PyObject_GetAttr(m, br, dt)
	a = m.M
	C = gL
	goto aZ
a0:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx == 0 {
		goto aw
	}
	gO = m.G11
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = m.Env.PyErr_GivenExceptionMatches(m, dx, gP)
	a = m.M
	if gQ != 0 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto I
aw:
	bt = Fn7616(m, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bt
	if bt == 0 {
		goto I
	}
	ap = bt
	goto a2
bN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aw
ax:
	b2 = d4
	a8 = 1
	ae = r
	af = s
	ag = t
	goto ab
a3:
	if aH == 0 {
		goto bO
	}
	gY = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, aq, aG)
	a = m.M
	A = gY
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	dR = 119
	if A == 0 {
		u = dR
		v = r
		w = s
		x = t
		goto c
	}
	dS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dS {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = dS + 1
bQ:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dT
	g0 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A
	W = m.Env.PyObject_VectorcallMethod(m, g1, b+48, int32(-2147483647), dT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = W
	dU = *(*int32)(unsafe.Add(a, uint32(A)))
	if dU < 1073741824 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
R:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dY
	if W == dY {
		u = dR
		v = r
		w = s
		x = t
		goto c
	}
	dZ = Fn7741(m, l0, W, b+92)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d0 {
		goto ay
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = d1
	if d1 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ay:
	if dZ == 1 {
		goto bS
	}
	if dZ == 0 {
		goto bT
	}
	R = 119
	X = r
	F = s
	G = t
	goto e
a4:
	gU = m.Env.PyObject_GetAttr(m, aq, aG)
	a = m.M
	z = gU
	goto a5
a7:
	bu = dG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bu
	if bu == 0 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	dI = bu
bV:
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dJ
	if dJ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto J
bU:
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	dH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dH {
		goto J
	}
	dI = dH
	goto bV
a9:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dQ
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	d4 = dQ
	goto ax
a8:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = s
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aI == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dO = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dO {
		goto S
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dP
	if dP != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aZ = b
	goto q
bO:
	gZ = m.Env.PyObject_GetAttr(m, aq, aG)
	a = m.M
	A = gZ
	goto bP
bR:
	bv = dU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bv
	if bv == 0 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	dW = bv
bX:
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dX
	if dX != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto R
bW:
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	dV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dV {
		goto R
	}
	dW = dV
	goto bX
bT:
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	d4 = g2
	goto ax
bS:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = s
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aJ == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	d2 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < d2 {
		goto T
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d3
	if d3 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	aZ = b
	goto q
aF:
	Y = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	ec = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ec {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ec + 1
bY:
	Z = *(*int32)(unsafe.Add(a, uint32(O)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	if Z == 0 {
		H = 0
		g = Y
		goto u
	}
	ed = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ed {
		H = Z
		g = Y
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ed + 1
	H = Z
	g = Y
	goto u
aG:
	eg = m.Env.PyErr_Occurred(m)
	a = m.M
	if eg == 0 {
		goto az
	}
	hf = m.G11
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = m.Env.PyErr_GivenExceptionMatches(m, eg, hg)
	a = m.M
	if hh != 0 {
		goto bZ
	}
	P = l1
	T = 120
	goto A
az:
	eh = Fn7616(m, bx)
	a = m.M
	if eh != 0 {
		o = eh
		goto V
	}
	P = l1
	T = 120
	goto A
bZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto az
w:
	hu = m.Env.PyErr_GivenExceptionMatches(m, g, o)
	a = m.M
	aN = hu
	goto v
W:
	if ei&67108864 == 0 {
		goto w
	}
	bC = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 1 <= bC {
		goto b0
	}
	bI = 0
aA:
	aN = bI
	goto v
i:
	eo = as
	goto aJ
aH:
	bB = g
b1:
	if bB == 0 {
		goto b2
	}
	en = *(*int32)(unsafe.Add(a, uint32(bB)+128))
	if en != o {
		bB = en
		goto b1
	}
	as = ej
	goto i
aI:
	bz = by + 16
	bA = ek + -1
b3:
	el = *(*int32)(unsafe.Add(a, uint32(bz)))
	em = base.B2i32(el == o)
	if el == o {
		as = em
		goto i
	}
	if bA != 0 {
		bz = bz + 4
		bA = bA + -1
		goto b3
	}
	as = em
	goto i
b2:
	hn = m.G14
	as = base.B2i32(o == hn)
	goto i
b0:
	bD = o + 16
	ep = bC
b4:
	ho = *(*int32)(unsafe.Add(a, uint32(bD)))
	if g == ho {
		goto b5
	}
	eq = ep + -1
	if eq != 0 {
		bD = bD + 4
		ep = eq
		goto b4
	}
	bE = 0
b6:
	aa = *(*int32)(unsafe.Add(a, uint32(o+16+bE<<2)))
	hp = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+84))
	if -1 < hq {
		goto g
	}
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+87)))
	if hr&64 == 0 {
		goto g
	}
	aM = 1
	if g == aa {
		at = aM
		goto k
	}
	bF = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if bF == 0 {
		goto b7
	}
	er = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	if er < 1 {
		goto g
	}
	bG = bF + 16
	es = er
b8:
	hs = *(*int32)(unsafe.Add(a, uint32(bG)))
	if hs == aa {
		at = aM
		goto k
	}
	et = es + -1
	if et == 0 {
		goto g
	}
	bG = bG + 4
	es = et
	goto b8
b5:
	bI = 1
	goto aA
k:
	bI = at
	goto aA
b9:
	at = 0
	goto k
g:
	ev = bE + 1
	if ev != bC {
		bE = ev
		goto b6
	}
	goto b9
b7:
	bH = g
ca:
	if bH == 0 {
		goto cb
	}
	eu = *(*int32)(unsafe.Add(a, uint32(bH)+128))
	if eu != aa {
		bH = eu
		goto ca
	}
	at = aM
	goto k
cb:
	ht = m.G14
	if aa == ht {
		at = aM
		goto k
	}
	goto g
	goto g
}
func Fn9677(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, dO, b, c, dP, dQ, aC, a4, dR, dS, dT, a5, dU, aD, dV, K int32
	var aE, a6, a7, dW, dX, dY, a8, af, dZ, ag, L, a9, d0, ah, d1, d2 int32
	var d3, d4, N, aF, ba, bb, bc, bd, d5, aG, d6, O, be, bf, d7, d8 int32
	var d9, bg, aH, bh, ea, eb, r, ec, bi, ed, bj, ee, ef, s, bk, bl int32
	var bm, eg, bn, bo, bp, bq, eh, ei, ai, ej, ek, el, br, em, en, eo int32
	var ep, eq, bs, er, bt, h, bu, bv, aI, es, et, bw, bx, t, P, by int32
	var bz, eu, ev, Q, bA, ew, ex, ey, aJ, E, bB, aK, ez, eA, aL, bC int32
	var bD, bE, bF, eB, aM, eC, R, bG, bH, eD, eE, eF, bI, aN, u, eG int32
	var bJ, eH, bK, eI, eJ, i, bL, bM, eK, eL, aj, aO, bN, bO, bP, bQ int32
	var S, v, bR, bS, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, n, bT int32
	var bU, bV, bW, bX, bY, bZ, b0, b1, b2, eW, w, b3, aP, eX, eY, T int32
	var b4, b5, b6, b7, U, eZ, e0, e1, e2, b8, b9, ca, aQ, e3, e4, cb int32
	var e5, o, e6, e7, p, cc, cd, ce, aR, cf, cg, e8, e9, fa, fb, fc int32
	var fd, fe, x, ff, fg, ch, fh, ci, fi, fj, k, fk, fl, fm, fn, cj int32
	var ck, cl, fo, cm, aS, fp, cn, fq, fr, j, co, cp, fs, aT, ft, fu int32
	var V, cq, cr, cs, ct, cu, ak, cv, al, fv, fw, W, cw, cx, y, cy int32
	var fx, fy, fz, cz, X, cA, cB, cC, cD, Y, cE, fA, cF, aU, fB, cG int32
	var fC, fD, z, cH, fE, fF, fG, aV, aW, cI, cJ, cK, Z, cL, fH, cM int32
	var aX, fI, cN, fJ, fK, A, cO, fL, fM, aY, aZ, cP, cQ, cR, fN, cS int32
	var a0, cT, cU, fO, aa, cV, cW, cX, am, cY, cZ, c0, an, c1, c2, c3 int32
	var fP, c4, a1, fQ, c5, fR, fS, ao, q, fT, fU, fV, c6, ap, c7, c8 int32
	var fW, fX, aq, c9, da, ar, db, dc, fY, fZ, as, dd, de, at, df, dg int32
	var f0, f1, au, dh, di, f2, dj, f3, a2, f4, dk, dl, f5, f6, f7, f8 int32
	var a3, ab, f9, ga, gb, gc, gd, ge, B, dm, gf, gg, gh, dn, ac, do int32
	var dp, F, gi, gj, G, dq, dr, ds, av, dt, du, H, gk, gl, I, dv int32
	var dw, ad, gm, gn, J, dx, dy, dz, dA, aw, dB, dC, d, e, ax, dD int32
	var dE, f, g, dF, ay, az, aA, dG, dH, C, D, dI, dJ, ae, aB, dK int32
	var dL, gp, dM, gq, dN int32
	l = 0
	dO = m.G0
	b = dO - 80
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dP {
	case 0:
		goto af
	case 1:
		goto ag
	default:
		dN = l
	}
ah:
	m.G0 = b + 80
	return dN
n:
	gq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	dN = gq
	goto ah
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9221(m, l0)
	a = m.M
	goto n
d:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aB == 0 {
		goto i
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dK {
		goto i
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dL
	if dL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
i:
	gp = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if gp == 0 {
		goto h
	}
	dM = m.G1
	Fn9526(m)
	a = m.M
	Fn9193(m, dM+25900, ae, dM+967)
	a = m.M
	goto h
e:
	if C == 0 {
		ae = D
		goto d
	}
	dI = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dI {
		ae = D
		goto d
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dJ
	if dJ != 0 {
		ae = D
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	ae = D
	goto d
o:
	dG = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dG {
		C = az
		D = aA
		goto e
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dH
	if dH != 0 {
		C = az
		D = aA
		goto e
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	C = az
	D = aA
	goto e
b:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dF == 0 {
		C = f
		D = g
		goto e
	}
	ay = dF
	az = f
	aA = g
	goto o
a:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ax == 0 {
		f = d
		g = e
		goto b
	}
	dD = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dD {
		f = d
		g = e
		goto b
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dE
	if dE != 0 {
		f = d
		g = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	f = d
	g = e
	goto b
p:
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[36])))
	I = m.Env.PyUnicode_Concat(m, gl, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	if I != 0 {
		goto ai
	}
	d = H
	e = 1341
	goto a
q:
	dm = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gg
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	gh = *(*int32)(unsafe.Add(a, uint32(B)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(B)+16))
	ac = Fn9547(m, b, 3, gh+42, dn<<25>>31+int32(uint32(dn)>>2)&7)
	a = m.M
	if ac != 0 {
		goto aj
	}
	d = 0
	e = 1346
	goto a
ak:
	gc = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ge
	Fn9231(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto n
al:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ao
	goto h
r:
	q = 0
	Fn9145(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	Fn9145(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	Fn9145(m, q)
	a = m.M
	Fn9145(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	fT = m.G70
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = Fn9192(m, l1, fU)
	a = m.M
	if fV != 0 {
		goto am
	}
	ab = 1376
f:
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ga = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gb = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn9195(m, l1, f9, ga, gb)
	a = m.M
	d = q
	e = ab
	goto a
s:
	if aa == 0 {
		goto j
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cV {
		goto j
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cW
	if cW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
j:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cX
	am = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if am == cX {
		goto k
	}
	cY = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cY {
		goto k
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cZ
	if cZ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
k:
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c0
	an = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if an == c0 {
		goto l
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c1 {
		goto l
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c2
	if c2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
l:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c3
	fP = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[39])))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	fQ = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(fQ)+72))
	if c5 == c3 {
		goto an
	}
	fR = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, a1, c4)
	a = m.M
	ao = fR
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	if ao != 0 {
		goto al
	}
	f = 0
	g = 1384
	goto b
t:
	ec = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[26])))
	ed = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(ed)+72))
	if bj == 0 {
		goto ap
	}
	ee = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, r, bi)
	a = m.M
	s = ee
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	if s != 0 {
		goto ar
	}
	d = 0
	e = 1339
	goto a
ag:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 0
	ea = *(*int32)(unsafe.Add(a, uint32(c)+76))
	eb = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ea
	if l2 != 0 {
		aa = bh
		goto s
	}
	goto r
af:
	dQ = m.G5
	if l2 == dQ {
		goto as
	}
	aC = 0
	a4 = 1326
	if l2 == aC {
		d = aC
		e = a4
		goto a
	}
	dR = m.G1
	dS = m.G10
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	m.Env.PyErr_SetString(m, dT, dR+79133)
	a = m.M
	d = aC
	e = a4
	goto a
as:
	a5 = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[24])))
	aD = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[25])))
	dV = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dU, aD, dV)
	a = m.M
	if K == 0 {
		goto at
	}
	aE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aE {
		ag = aE
		L = K
		goto u
	}
	a6 = aE + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = a6
	ag = a6
	L = K
u:
	if 1073741823 < ag {
		goto v
	}
	a9 = ag + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a9
	if a9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
v:
	d0 = m.G5
	if L != d0 {
		goto au
	}
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	d1 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d2
	d3 = m.G6
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	N = Fn9203(m, d4, b+4, -2147483647, ah)
	a = m.M
	Fn9145(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	if N != 0 {
		goto av
	}
	ae = 1337
	goto d
at:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto w
	}
	dW = m.G11
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = m.Env.PyErr_GivenExceptionMatches(m, a7, dX)
	a = m.M
	if dY != 0 {
		goto aw
	}
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a8
	f = a8
	g = 1336
	goto b
w:
	af = Fn9213(m, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	if af != 0 {
		goto ax
	}
	f = 0
	g = 1336
	goto b
aw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
ax:
	dZ = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = dZ
	L = af
	goto u
au:
	bd = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[24])))
	aG = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[25])))
	d6 = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, d5, aG, d6)
	a = m.M
	if O == 0 {
		goto ay
	}
	be = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < be {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = be + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	r = O
	goto t
av:
	aF = 0
	Fn9242(m, N, aF, aF, aF)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ba {
		goto x
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bb
	if bb != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
x:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	f = bc
	g = 1337
	goto b
ay:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto y
	}
	d7 = m.G11
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_GivenExceptionMatches(m, bf, d8)
	a = m.M
	if d9 != 0 {
		goto aA
	}
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bg
	f = bg
	g = 1339
	goto b
y:
	aH = Fn9213(m, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH
	if aH != 0 {
		r = aH
		goto t
	}
	f = 0
	g = 1339
	goto b
aA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
ap:
	ef = m.Env.PyObject_GetAttr(m, r, bi)
	a = m.M
	s = ef
	goto aq
ar:
	bk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bk {
		goto z
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bl
	if bl != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bm
	eg = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bn = m.Env.PyObject_IsInstance(m, eg, s)
	a = m.M
	if bn == -1 {
		f = bm
		g = 1339
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bo {
		goto A
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bp
	if bp != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
A:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bq
	if bn != 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	eh = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ai = m.Env.PyObject_Repr(m, ei)
	a = m.M
	if ai != 0 {
		goto aC
	}
	f = bq
	g = 1342
	goto b
aB:
	em = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(c)+60))
	eo = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[27])))
	ep = m.Env.PyObject_GetOptionalAttr(m, en, eo, b)
	a = m.M
	if ep != 0 {
		goto aD
	}
	eq = m.G30
	bs = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < bs {
		goto aE
	}
	er = m.G30
	*(*int32)(unsafe.Add(a, uint32(er))) = bs + 1
aE:
	bt = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bt
	t = bt
	P = 0
g:
	by = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < by {
		goto B
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bz
	if bz != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if P != 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(c)+60))
	Q = m.Env.PyObject_Repr(m, ev)
	a = m.M
	if Q != 0 {
		goto aG
	}
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bA
	f = bA
	g = 1346
	goto b
aC:
	ej = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[41])))
	ek = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	el = m.G17
	if ek == el {
		H = ai
		goto p
	}
	br = Fn9546(m, ai, ej)
	a = m.M
	if br != 0 {
		H = br
		goto p
	}
	d = 0
	e = 1342
	goto a
aD:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	bu = 1344
	if h == 0 {
		d = 0
		e = bu
		goto a
	}
	bv = m.G31
	aI = base.B2i32(h == bv)
	if h == bv {
		t = h
		P = aI
		goto g
	}
	es = m.G30
	if h == es {
		t = h
		P = aI
		goto g
	}
	et = m.G5
	if h == et {
		t = h
		P = aI
		goto g
	}
	bw = 0
	bx = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if bx < bw {
		d = bw
		e = bu
		goto a
	}
	t = h
	P = bx
	goto g
aF:
	E = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bB {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bB + 1
aH:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aK
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	aL = m.Env.PyObject_VectorcallMethod(m, eA, b, int32(-2147483647), aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aL
	bC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bC {
		goto C
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bD
	if bD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
C:
	if aL != 0 {
		goto aI
	}
	d = aK
	e = 1348
	goto a
aG:
	ew = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[41])))
	ex = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ey = m.G17
	if ex == ey {
		*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
		B = Q
		goto q
	}
	aJ = Fn9546(m, Q, ew)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	if aJ != 0 {
		B = aJ
		goto q
	}
	f = 0
	g = 1346
	goto b
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aL
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bE
	bF = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[24])))
	aM = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[29])))
	eC = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, eB, aM, eC)
	a = m.M
	if R == bE {
		goto aJ
	}
	bG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bG {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bG + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	u = R
aL:
	eG = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[30])))
	eH = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(eH)+72))
	if bK == 0 {
		goto aM
	}
	eI = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, u, bJ)
	a = m.M
	i = eI
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	if i != 0 {
		goto aO
	}
	f = 0
	g = 1349
	goto b
aJ:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto D
	}
	eD = m.G11
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_GivenExceptionMatches(m, bH, eE)
	a = m.M
	if eF != 0 {
		goto aP
	}
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bI
	d = bI
	e = 1349
	goto a
D:
	aN = Fn9213(m, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aN
	if aN != 0 {
		u = aN
		goto aL
	}
	d = 0
	e = 1349
	goto a
aP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
aM:
	eJ = m.Env.PyObject_GetAttr(m, u, bJ)
	a = m.M
	i = eJ
	goto aN
aO:
	bL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bL {
		goto E
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bM
	if bM != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
E:
	eK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eL = m.G43
	if eK == eL {
		goto aQ
	}
	S = i
	v = 0
	bR = b | 4
	bS = -2147483642
aR:
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	eM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eN = *(*int32)(unsafe.Add(a, uint32(c)+32))
	eO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eP = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	eR = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eS
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eO
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eN
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eQ
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eM
	eT = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eU
	eV = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	if n == 0 {
		b2 = v
		goto aS
	}
	bT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bT {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bT + 1
aT:
	bU = m.Env.PyObject_Vectorcall(m, S, bR, bS, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bU
	if v == 0 {
		goto m
	}
	bV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bV {
		goto m
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bW
	if bW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	bX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bX {
		goto F
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bY
	if bY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
F:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b0 {
		goto G
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b1
	if b1 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	if bU != 0 {
		goto aU
	}
	b2 = bZ
aS:
	d = b2
	e = 1349
	goto a
aQ:
	aj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bN {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bN + 1
aV:
	bO = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bO {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bO + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	bP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bP {
		goto H
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bQ
	if bQ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	S = aj
	v = aO
	bR = b
	bS = 7
	goto aR
aU:
	eW = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = eW
	w = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	b3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b3 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = b3 + 1
aX:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aP
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	T = m.Env.PyObject_VectorcallMethod(m, eY, b, int32(-2147483647), aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	b4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b4 {
		goto I
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b5
	if b5 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	if T == 0 {
		f = aP
		g = 1358
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b6 {
		goto J
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b7
	if b7 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(c)+36))
	eZ = m.G31
	if U == eZ {
		goto K
	}
	e0 = m.G30
	if U == e0 {
		goto K
	}
	e1 = m.G5
	if U != e1 {
		goto aY
	}
K:
	e2 = m.G31
	ca = base.B2i32(U == e2)
aZ:
	if ca == 0 {
		goto c
	}
	aQ = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[43])))
	cb = 1
	e5 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[44])))
	o = Fn9190(m, e4, b, cb, e5, cb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	if o != 0 {
		goto a0
	}
	d = 0
	e = 1362
	goto a
aY:
	b8 = 0
	b9 = m.Env.PyObject_IsTrue(m, U)
	a = m.M
	if b8 <= b9 {
		ca = b9
		goto aZ
	}
	d = b8
	e = 1361
	goto a
c:
	y = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	cy = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cy {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = cy + 1
a1:
	fx = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fx
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	cz = 0
	X = m.Env.PyObject_VectorcallMethod(m, fz, b, int32(-2147483646), cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	cA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cA {
		goto L
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cB
	if cB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	if X != 0 {
		goto a2
	}
	d = cz
	e = 1371
	goto a
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	e6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[42])))
	p = Fn9196(m, o, e7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	if p == 0 {
		ay = o
		az = 0
		aA = 1362
		goto o
	}
	cc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cc {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cc + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	cd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cd {
		goto M
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ce
	if ce != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
M:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	cf = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cf {
		goto N
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cg
	if cg != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fa = m.Env.PyObject_IsInstance(m, e8, e9)
	a = m.M
	switch fa + 1 {
	case 0:
		d = aR
		e = 1363
		goto a
	case 1:
		goto c
	default:
	}
	fb = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fd = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[45])))
	fe = m.G5
	x = Fn9498(m, fc, fd, fe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	if x == 0 {
		d = aR
		e = 1364
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	ff = m.G5
	if x == ff {
		goto c
	}
	fg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[46])))
	fh = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(fh)+72))
	if ci == 0 {
		goto a4
	}
	fi = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, x, ch)
	a = m.M
	k = fi
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	if k != 0 {
		goto a6
	}
	d = 0
	e = 1366
	goto a
a4:
	fj = m.Env.PyObject_GetAttr(m, x, ch)
	a = m.M
	k = fj
	goto a5
a6:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	fk = m.G31
	if k == fk {
		goto O
	}
	fl = m.G30
	if k == fl {
		goto O
	}
	fm = m.G5
	if k != fm {
		goto a7
	}
O:
	fn = m.G31
	cl = base.B2i32(k == fn)
a8:
	if cl == 0 {
		goto c
	}
	fo = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[47])))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+44))
	fp = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(fp)+72))
	if cn == 0 {
		goto a9
	}
	fq = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, aS, cm)
	a = m.M
	j = fq
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	co = 1368
	if j != 0 {
		goto bb
	}
	d = 0
	e = co
	goto a
a7:
	cj = 0
	ck = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if cj <= ck {
		cl = ck
		goto a8
	}
	d = cj
	e = 1367
	goto a
a9:
	fr = m.Env.PyObject_GetAttr(m, aS, cm)
	a = m.M
	j = fr
	goto ba
bb:
	cp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cp {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cp + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	fs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fs
	aT = 0
	ft = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[48])))
	V = m.Env.PyObject_VectorcallMethod(m, fu, b, int32(-2147483646), aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	Fn9145(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	cq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cq {
		goto P
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cr
	if cr != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cs
	if V == cs {
		d = aT
		e = co
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ct {
		goto Q
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cu
	if cu != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
Q:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cv {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cv + 1
bd:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[49])))
	W = m.Env.PyObject_VectorcallMethod(m, fw, b, int32(-2147483647), al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	Fn9145(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	if W == 0 {
		d = al
		e = 1369
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cw {
		goto c
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cx
	if cx != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto c
a2:
	cC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cC {
		goto R
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cD
	if cD != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	cE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cE {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cE + 1
be:
	fA = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[34])))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+44))
	fB = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(fB)+72))
	if cG == 0 {
		goto bf
	}
	fC = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, aU, cF)
	a = m.M
	z = fC
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	cH = 1372
	if z != 0 {
		goto bh
	}
	f = 0
	g = cH
	goto b
bf:
	fD = m.Env.PyObject_GetAttr(m, aU, cF)
	a = m.M
	z = fD
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	fE = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fE
	fF = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	aV = 0
	aW = m.Env.PyObject_VectorcallMethod(m, fG, b, int32(-2147483645), aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aW
	Fn9145(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aV
	cI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cI {
		goto S
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cJ
	if cJ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
S:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cK
	if aW == cK {
		f = aV
		g = cH
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	cL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cL {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cL + 1
bi:
	fH = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[50])))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+60))
	fI = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(fI)+72))
	if cN == 0 {
		goto bj
	}
	fJ = m.T0[cN].(func(*base.Module, int32, int32) int32)(m, aX, cM)
	a = m.M
	A = fJ
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	cO = 1373
	if A != 0 {
		goto bl
	}
	d = 0
	e = cO
	goto a
bj:
	fK = m.Env.PyObject_GetAttr(m, aX, cM)
	a = m.M
	A = fK
	goto bk
bl:
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	fL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	aY = 0
	aZ = m.Env.PyObject_VectorcallMethod(m, fM, b, int32(-2147483646), aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aZ
	Fn9145(m, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
	cP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cP {
		goto T
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cQ
	if cQ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
T:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cR
	if aZ == cR {
		d = aY
		e = cO
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	Fn9191(m, l1, b+60, b+56, b+52)
	a = m.M
	fN = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cS = Fn9534(m, l0, fN, b+76)
	a = m.M
	if cS == 1 {
		goto ak
	}
	if cS != 0 {
		goto r
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cT = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cT {
		goto U
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = cU
	if cU != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	fO = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aa = fO
	goto s
an:
	fS = m.Env.PyObject_GetAttr(m, a1, c4)
	a = m.M
	ao = fS
	goto ao
am:
	c6 = m.G1
	Fn9193(m, c6+25866, 1376, c6+967)
	a = m.M
	Fn9194(m, l1, b+68, b+64, b+72)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(c)+60))
	c7 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c7 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = c7 + 1
bm:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c8
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	fW = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[51])))
	aq = m.Env.PyObject_VectorcallMethod(m, fX, b, int32(-2147483647), c8)
	a = m.M
	Fn9145(m, ap)
	a = m.M
	if aq == 0 {
		ab = 1378
		goto f
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c9 {
		goto V
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = da
	if da != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
V:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+16))
	db = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < db {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = db + 1
bn:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dc
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	fY = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[52])))
	as = m.Env.PyObject_VectorcallMethod(m, fZ, b, int32(-2147483647), dc)
	a = m.M
	Fn9145(m, ar)
	a = m.M
	if as == 0 {
		ab = 1379
		goto f
	}
	dd = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dd {
		goto W
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = de
	if de != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
W:
	at = *(*int32)(unsafe.Add(a, uint32(c)+24))
	df = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < df {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = df + 1
bo:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dg
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	f0 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[52])))
	au = m.Env.PyObject_VectorcallMethod(m, f1, b, int32(-2147483647), dg)
	a = m.M
	Fn9145(m, at)
	a = m.M
	if au == 0 {
		ab = 1380
		goto f
	}
	dh = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dh {
		goto X
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = di
	if di != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
X:
	f2 = m.G5
	dj = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < dj {
		goto bp
	}
	f3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f3))) = dj + 1
bp:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	f4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = f4
	dk = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dk {
		goto Y
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = dl
	if dl != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
Y:
	f5 = m.Env.PyThreadState_Get(m)
	a = m.M
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn9238(m, f5, f6, f7, f8)
	a = m.M
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	ab = 1382
	goto f
aj:
	do = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < do {
		goto Z
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dp
	if dp != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Z:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac
	gi = m.G10
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	G = Fn9203(m, gj, b+48, -2147483647, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	Fn9145(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	dq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dq {
		goto aa
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dr
	if dr != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aa:
	ds = 1345
	if G == 0 {
		d = F
		e = ds
		goto a
	}
	av = 0
	Fn9242(m, G, av, av, av)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dt {
		goto ab
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = du
	if du != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	d = av
	e = ds
	goto a
ai:
	dv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dv {
		goto ac
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dw
	if dw != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ac:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	gm = m.G10
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	J = Fn9203(m, gn, b+4, -2147483647, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	Fn9145(m, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	dx = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dx {
		goto ad
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dy
	if dy != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ad:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dz
	dA = 1340
	if J == dz {
		d = ad
		e = dA
		goto a
	}
	aw = 0
	Fn9242(m, J, aw, aw, aw)
	a = m.M
	dB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dB {
		goto ae
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dC
	if dC != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	d = aw
	e = dA
	goto a
}
func Fn9699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bl, eo, b, aG, ab, bm, aH, bn, aI, bo, aJ, bp, aK, bq, aL, br int32
	var aM, ep, eq, aN, bs, aO, bt, aP, bu, aQ, bv, aR, bw, ac, er, es int32
	var et, aS, eu, ev, bx, aT, by, aU, ew, bz, bA, aV, E, F, ex, ey int32
	var ez, eA, bB, aW, aX, bC, aY, c, bD, eB, eC, bE, eD, aZ, eE, O int32
	var bF, bG, eF, eG, eH, bH, bI, n, eI, eJ, a0, a1, bJ, bK, bL, bM int32
	var bN, P, G, bO, bP, e, bQ, bR, bS, bT, a2, eK, bU, bV, eL, eM int32
	var eN, eO, eP, eQ, eR, eS, eT, eU, eV, ad, eW, a3, ae, bW, y, eX int32
	var eY, o, bX, bY, bZ, af, b0, eZ, e0, b1, b2, b3, e1, b4, e2, a4 int32
	var e3, Q, b5, b6, e4, e5, e6, b7, p, e7, b8, e8, b9, e9, fa, C int32
	var ca, cb, cc, cd, ce, cf, fb, ag, fc, j, cg, ch, fd, fe, ff, ci int32
	var cj, ck, fg, fh, fi, cl, q, fj, fk, a5, a6, cm, cn, co, cp, cq int32
	var H, R, cr, cs, f, ct, cu, cv, cw, a7, fl, cx, cy, fm, fn, fo int32
	var fp, fq, fr, fs, ft, fu, fv, fw, ah, fx, a8, ai, cz, z, fy, fz int32
	var r, cA, cB, cC, aj, cD, fA, fB, cE, cF, s, fC, fD, a9, ba, cG int32
	var cH, cI, cJ, cK, I, S, cL, cM, g, cN, cO, cP, cQ, bb, fE, cR int32
	var cS, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, ak, fQ, bc, al int32
	var cT, A, fR, fS, t, cU, cV, cW, am, cX, fT, fU, cY, cZ, fV, c0 int32
	var fW, bd, fX, T, c1, c2, fY, fZ, f0, c3, u, f1, f2, be, bf, c4 int32
	var c5, c6, c7, c8, J, U, c9, da, h, db, dc, dd, de, bg, f3, df int32
	var dg, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, an, gf, bh, ao int32
	var dh, B, gg, gh, v, di, dj, dk, ap, dl, gi, gj, dm, dn, do, dp int32
	var gk, bi, gl, V, dq, dr, gm, gn, gp, ds, w, gq, dt, gr, du, gs int32
	var gt, i, dv, dw, gu, gv, W, gw, gx, bj, bk, dx, dy, dz, dA, X int32
	var K, dB, dC, dD, aq, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO int32
	var dP, dQ, dR, ar, as, dS, dT, L, N, dU, dV, k, l, dW, dX, at int32
	var au, x, dY, d, dZ, Y, d0, d1, D, av, d2, d3, aw, d4, d5, ax int32
	var d6, d7, ay, d8, d9, az, ea, eb, Z, aA, gy, gz, gA, aB, ec, ed int32
	var aC, ee, ef, aD, eg, eh, aE, ei, ej, aF, ek, el, em, aa int32
	var en, gB, gC, gD int64
	_, _ = et, gA
	bl = 0
	eo = m.G0
	b = eo - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bl
	en = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = en
	aG = m.G1
	gB = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gD
	if l3 == bl {
		goto G
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < 0 {
		goto f
	}
	if ab == 0 {
		goto G
	}
	bm = l1 + l2<<2
	switch l2 {
	case 0:
		goto aH
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto J
	case 4:
		goto K
	case 5:
		goto aI
	default:
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac + 23427
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac + 30796
	er = m.G10
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = m.Env.PyErr_Format(m, es, ac+124823, b)
	a = m.M
g:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aC == 0 {
		goto m
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ee {
		goto m
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ef
	if ef != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
m:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aD == 0 {
		goto n
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eg {
		goto n
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eh
	if eh != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
n:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aE == 0 {
		goto o
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ei {
		goto o
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ej
	if ej != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
o:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aF == 0 {
		goto p
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ek {
		goto p
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = el
	if el != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
p:
	em = m.G1
	Fn9193(m, em+23393, 1746, em+967)
	a = m.M
	aa = 0
h:
	m.G0 = b + 128
	return aa
f:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aB == 0 {
		goto g
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ec {
		goto g
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ed
	if ed != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aA + 23427
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aA + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aA + 30796
	gy = m.G10
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = m.Env.PyErr_Format(m, gz, aA+124823, b+32)
	a = m.M
	goto f
aK:
	Z = F + 2
	goto e
aL:
	Z = F + 3
	goto e
i:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = m.Env.PyList_New(m, int32(1))
	a = m.M
	if c == 0 {
		goto aM
	}
	bD = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bD {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bD + 1
aN:
	eB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(eB))) = aY
	eC = m.G5
	if bC == eC {
		goto j
	}
	bE = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[24])))
	aZ = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[56])))
	eE = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, eD, aZ, eE)
	a = m.M
	if O == 0 {
		goto aO
	}
	bF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bF {
		n = O
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bF + 1
	n = O
L:
	eI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eJ = m.G43
	if eI == eJ {
		goto aP
	}
	bN = b + 68
	P = n
	G = 0
	bO = -2147483647
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	bP = 0
	e = Fn9203(m, P, bN, bO, bP)
	a = m.M
	if G == bP {
		goto q
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bQ {
		goto q
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bR
	if bR != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
q:
	bS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bS {
		goto M
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bT
	if bT != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
M:
	if e == 0 {
		goto r
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eK = m.G17
	if a2 != eK {
		goto aR
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	if bU <= 1073741823 {
		goto aS
	}
	y = e
s:
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[57])))
	o = m.Env.PyUnicode_Concat(m, eY, y)
	a = m.M
	if o != 0 {
		goto aT
	}
	k = y
	l = 1749
c:
	dW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dW {
		x = l
		goto b
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dX
	if dX != 0 {
		x = l
		goto b
	}
	at = k
	au = l
t:
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	x = au
b:
	dY = m.G1
	Fn9193(m, dY+23393, x, dY+967)
	a = m.M
aU:
	Y = 0
N:
	d0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d0 {
		D = Y
		goto u
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d1
	if d1 != 0 {
		D = Y
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	D = Y
u:
	av = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if av == 0 {
		goto v
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < d2 {
		goto v
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = d3
	if d3 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
v:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aw == 0 {
		goto w
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d4 {
		goto w
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d5
	if d5 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
w:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ax == 0 {
		goto x
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < d6 {
		goto x
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = d7
	if d7 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
x:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ay == 0 {
		goto y
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < d8 {
		goto y
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = d9
	if d9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
y:
	az = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if az == 0 {
		aa = D
		goto h
	}
	ea = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ea {
		aa = D
		goto h
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eb
	if eb != 0 {
		aa = D
		goto h
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	aa = D
	goto h
O:
	bx = (1 - l2) & 3
	if bx == 0 {
		aV = l2
		goto aV
	}
	aT = b + 96 + l2<<2
	by = bx
	aU = l2
aW:
	ew = *(*int32)(unsafe.Add(a, uint32(aT)))
	if ew == 0 {
		Z = aU
		goto e
	}
	bz = aU + 1
	bA = by + -1
	if bA != 0 {
		aT = aT + 4
		by = bA
		aU = bz
		goto aW
	}
	aV = bz
aV:
	if uint32(l2+-2) < 3 {
		goto i
	}
	E = b + 96 + aV<<2
	F = aV
aX:
	ex = *(*int32)(unsafe.Add(a, uint32(E)))
	if ex == 0 {
		Z = F
		goto e
	}
	ey = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if ey != 0 {
		goto aY
	}
	Z = F + 1
	goto e
aH:
	aS = 0
	eu = m.G1
	ev = Fn9492(m, l3, bm, b+64, aS, b+96, l2, ab, eu+23427, aS)
	a = m.M
	if ev < aS {
		goto f
	}
	goto O
G:
	if l2 != 5 {
		goto aJ
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bs {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bs + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bt {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bt + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bu {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bu + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bv {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bv + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bw {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bw + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aR
	goto i
H:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < br {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = br + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aL
	aM = 0
	ep = m.G1
	eq = Fn9492(m, l3, bm, b+64, aM, b+96, l2, ab, ep+23427, aM)
	a = m.M
	if eq < aM {
		goto f
	}
	if 4 < uint32(l2) {
		goto i
	}
	goto O
I:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bq {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bq + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aK
	goto H
J:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bp {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bp + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aJ
	goto I
K:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bo {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bo + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aI
	goto J
aI:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bn {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bn + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aH
	goto K
aY:
	ez = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if ez == 0 {
		goto aK
	}
	eA = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if eA == 0 {
		goto aL
	}
	bB = F + 4
	if bB != 5 {
		E = E + 16
		F = bB
		goto aX
	}
	goto i
a:
	dZ = m.G1
	Fn9193(m, dZ+23393, d, dZ+967)
	a = m.M
	goto aU
r:
	d = 1749
	goto a
k:
	dU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dU {
		x = N
		goto b
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dV
	if dV == 0 {
		at = L
		au = N
		goto t
	}
	x = N
	goto b
j:
	e1 = m.G5
	if aX == e1 {
		goto l
	}
	b4 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[24])))
	a4 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[58])))
	e3 = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, e2, a4, e3)
	a = m.M
	if Q == 0 {
		goto a9
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b5 {
		p = Q
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = b5 + 1
	p = Q
P:
	e7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[59])))
	e8 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(e8)+72))
	if b9 == 0 {
		goto ba
	}
	e9 = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, p, b8)
	a = m.M
	C = e9
bb:
	if C != 0 {
		goto bc
	}
	L = p
	N = 1750
	goto k
aM:
	bI = m.G1
	Fn9193(m, bI+23393, 1747, bI+967)
	a = m.M
	D = 0
	goto u
aO:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto bd
	}
	eF = m.G11
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_GivenExceptionMatches(m, bG, eG)
	a = m.M
	if eH == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bd:
	bH = Fn9213(m, aZ)
	a = m.M
	if bH != 0 {
		n = bH
		goto L
	}
	goto r
aP:
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bJ {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bJ + 1
be:
	bK = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bK {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bK + 1
bf:
	bL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bL {
		goto Q
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bM
	if bM != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Q:
	bN = b + 64
	P = a0
	G = a1
	bO = 2
	goto aQ
R:
	b2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b2 {
		goto j
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b3
	if b3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto j
S:
	L = b1
	N = 1749
	goto k
T:
	if 1073741823 < a3 {
		y = ae
		goto s
	}
	bW = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bW
	if bW != 0 {
		y = ae
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	y = ae
	goto s
aR:
	eL = m.G36
	if a2 != eL {
		goto bg
	}
	eM = m.G36
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+44))
	eO = m.T0[eN].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	ad = eO
U:
	if ad == 0 {
		b1 = e
		goto S
	}
	eW = *(*int32)(unsafe.Add(a, uint32(e)))
	a3 = eW
	ae = ad
	goto T
aS:
	bV = bU + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bV
	a3 = bV
	ae = e
	goto T
bg:
	eP = m.G35
	if a2 == eP {
		eQ = m.G35
		eR = *(*int32)(unsafe.Add(a, uint32(eQ)+44))
		eS = m.T0[eR].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		ad = eS
		goto U
	}
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[41])))
	eV = m.Env.PyObject_Format(m, e, eU)
	a = m.M
	ad = eV
	goto U
aT:
	bX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bX {
		goto V
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bY
	if bY != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
V:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bZ <= af {
		goto W
	}
	if af <= bZ>>1 {
		goto W
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b0 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = b0 + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = af + 1
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(eZ+af<<2))) = o
	goto R
W:
	e0 = m.Env.PyList_Append(m, c, o)
	a = m.M
	if e0 != -1 {
		goto R
	}
	b1 = o
	goto S
X:
	dS = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dS {
		x = as
		goto b
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dT
	if dT == 0 {
		at = ar
		au = as
		goto t
	}
	x = as
	goto b
d:
	dp = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[24])))
	bi = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[60])))
	gl = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, gk, bi, gl)
	a = m.M
	if V == 0 {
		goto bi
	}
	dq = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dq {
		w = V
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = dq + 1
	w = V
Y:
	gq = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[61])))
	gr = *(*int32)(unsafe.Add(a, uint32(w)+4))
	du = *(*int32)(unsafe.Add(a, uint32(gr)+72))
	if du == 0 {
		goto bj
	}
	gs = m.T0[du].(func(*base.Module, int32, int32) int32)(m, w, dt)
	a = m.M
	i = gs
bk:
	if i != 0 {
		goto bl
	}
	L = w
	N = 1757
	goto k
Z:
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
	goto d
l:
	fV = m.G5
	if aW == fV {
		goto d
	}
	c0 = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[24])))
	bd = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[56])))
	fX = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, fW, bd, fX)
	a = m.M
	if T == 0 {
		goto bm
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c1 {
		u = T
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = c1 + 1
	u = T
aa:
	f1 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	f2 = m.G43
	if f1 == f2 {
		goto bn
	}
	c8 = b + 68
	J = 0
	U = u
	c9 = -2147483647
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	da = 0
	h = Fn9203(m, U, c8, c9, da)
	a = m.M
	if J == da {
		goto z
	}
	db = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < db {
		goto z
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dc
	if dc != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
z:
	dd = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dd {
		goto ab
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = de
	if de != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ab:
	if h != 0 {
		goto bp
	}
	d = 1756
	goto a
a9:
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 == 0 {
		goto ac
	}
	e4 = m.G11
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = m.Env.PyErr_GivenExceptionMatches(m, b6, e5)
	a = m.M
	if e6 != 0 {
		goto bq
	}
	d = 1750
	goto a
ac:
	b7 = Fn9213(m, a4)
	a = m.M
	if b7 != 0 {
		p = b7
		goto P
	}
	d = 1750
	goto a
bq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ac
ba:
	fa = m.Env.PyObject_GetAttr(m, p, b8)
	a = m.M
	C = fa
	goto bb
bc:
	ca = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ca {
		goto ad
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cb
	if cb != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ad:
	cc = Fn9500(m, aW, C)
	a = m.M
	if !(0 <= cc) {
		k = C
		l = 1750
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cd {
		goto ae
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ce
	if ce != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ae:
	cf = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[24])))
	ag = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[56])))
	fc = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, fb, ag, fc)
	a = m.M
	if cc == 0 {
		goto br
	}
	if j == 0 {
		goto bs
	}
	cg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cg {
		s = j
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cg + 1
	s = j
af:
	fC = *(*int32)(unsafe.Add(a, uint32(s)+4))
	fD = m.G43
	if fC == fD {
		goto bt
	}
	cK = b + 68
	I = 0
	S = s
	cL = -2147483647
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	cM = 0
	g = Fn9203(m, S, cK, cL, cM)
	a = m.M
	if I == cM {
		goto A
	}
	cN = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cN {
		goto A
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cO
	if cO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
A:
	cP = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cP {
		goto ag
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cQ
	if cQ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ag:
	if g != 0 {
		goto bv
	}
	d = 1751
	goto a
br:
	if j == 0 {
		goto bw
	}
	cj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cj {
		q = j
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cj + 1
	q = j
ah:
	fj = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fk = m.G43
	if fj == fk {
		goto bx
	}
	cq = b + 68
	H = 0
	R = q
	cr = -2147483647
by:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	cs = 0
	f = Fn9203(m, R, cq, cr, cs)
	a = m.M
	if H == cs {
		goto B
	}
	ct = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ct {
		goto B
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cu
	if cu != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
B:
	cv = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cv {
		goto ai
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cw
	if cw != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ai:
	if f != 0 {
		goto bz
	}
	d = 1754
	goto a
bs:
	ch = m.Env.PyErr_Occurred(m)
	a = m.M
	if ch == 0 {
		goto aj
	}
	fd = m.G11
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = m.Env.PyErr_GivenExceptionMatches(m, ch, fe)
	a = m.M
	if ff != 0 {
		goto bA
	}
	d = 1751
	goto a
aj:
	ci = Fn9213(m, ag)
	a = m.M
	if ci != 0 {
		s = ci
		goto af
	}
	d = 1751
	goto a
bA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
bw:
	ck = m.Env.PyErr_Occurred(m)
	a = m.M
	if ck == 0 {
		goto ak
	}
	fg = m.G11
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = m.Env.PyErr_GivenExceptionMatches(m, ck, fh)
	a = m.M
	if fi != 0 {
		goto bB
	}
	d = 1754
	goto a
ak:
	cl = Fn9213(m, ag)
	a = m.M
	if cl != 0 {
		q = cl
		goto ah
	}
	d = 1754
	goto a
bB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
bx:
	a5 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cm {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cm + 1
bC:
	cn = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cn {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cn + 1
bD:
	co = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < co {
		goto al
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cp
	if cp != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
al:
	cq = b + 64
	H = a6
	R = a5
	cr = 2
	goto by
bz:
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fl = m.G17
	if a7 != fl {
		goto bE
	}
	cx = *(*int32)(unsafe.Add(a, uint32(f)))
	if cx <= 1073741823 {
		goto bF
	}
	z = f
C:
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[62])))
	r = m.Env.PyUnicode_Concat(m, fz, z)
	a = m.M
	if r != 0 {
		goto bG
	}
	L = z
	N = 1754
	goto k
am:
	if 1073741823 < a8 {
		z = ai
		goto C
	}
	cz = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cz
	if cz != 0 {
		z = ai
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	z = ai
	goto C
bE:
	fm = m.G36
	if a7 != fm {
		goto bH
	}
	fn = m.G36
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+44))
	fp = m.T0[fo].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	ah = fp
an:
	if ah != 0 {
		goto bI
	}
	k = f
	l = 1754
	goto c
bF:
	cy = cx + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cy
	a8 = cy
	ai = f
	goto am
bH:
	fq = m.G35
	if a7 == fq {
		fr = m.G35
		fs = *(*int32)(unsafe.Add(a, uint32(fr)+44))
		ft = m.T0[fs].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		ah = ft
		goto an
	}
	fu = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[41])))
	fw = m.Env.PyObject_Format(m, f, fv)
	a = m.M
	ah = fw
	goto an
bI:
	fx = *(*int32)(unsafe.Add(a, uint32(f)))
	a8 = fx
	ai = ah
	goto am
bG:
	cA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cA {
		goto ao
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cB
	if cB != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ao:
	cC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cC <= aj {
		goto ap
	}
	if aj <= cC>>1 {
		goto ap
	}
	cD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cD {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = cD + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aj + 1
	fA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(fA+aj<<2))) = r
bK:
	cE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cE {
		goto l
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cF
	if cF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto l
ap:
	fB = m.Env.PyList_Append(m, c, r)
	a = m.M
	if fB != -1 {
		goto bK
	}
	k = r
	l = 1754
	goto c
bt:
	a9 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cG {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cG + 1
bL:
	cH = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cH {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cH + 1
bM:
	cI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cI {
		goto aq
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cJ
	if cJ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aq:
	cK = b + 64
	I = ba
	S = a9
	cL = 2
	goto bu
bv:
	bb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fE = m.G17
	if bb != fE {
		goto bN
	}
	cR = *(*int32)(unsafe.Add(a, uint32(g)))
	if cR <= 1073741823 {
		goto bO
	}
	A = g
D:
	fR = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[63])))
	t = m.Env.PyUnicode_Concat(m, fS, A)
	a = m.M
	if t != 0 {
		goto bP
	}
	ar = A
	as = 1751
	goto X
ar:
	if 1073741823 < bc {
		A = al
		goto D
	}
	cT = bc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cT
	if cT != 0 {
		A = al
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	A = al
	goto D
bN:
	fF = m.G36
	if bb != fF {
		goto bQ
	}
	fG = m.G36
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+44))
	fI = m.T0[fH].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	ak = fI
as:
	if ak != 0 {
		goto bR
	}
	k = g
	l = 1751
	goto c
bO:
	cS = cR + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cS
	bc = cS
	al = g
	goto ar
bQ:
	fJ = m.G35
	if bb == fJ {
		fK = m.G35
		fL = *(*int32)(unsafe.Add(a, uint32(fK)+44))
		fM = m.T0[fL].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		ak = fM
		goto as
	}
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[41])))
	fP = m.Env.PyObject_Format(m, g, fO)
	a = m.M
	ak = fP
	goto as
bR:
	fQ = *(*int32)(unsafe.Add(a, uint32(g)))
	bc = fQ
	al = ak
	goto ar
bP:
	cU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cU {
		goto at
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cV
	if cV != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
at:
	cW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cW <= am {
		goto au
	}
	if am <= cW>>1 {
		goto au
	}
	cX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cX {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cX + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = am + 1
	fT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(fT+am<<2))) = t
bT:
	cY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cY {
		goto d
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cZ
	if cZ != 0 {
		goto d
	}
	do = t
	goto Z
au:
	fU = m.Env.PyList_Append(m, c, t)
	a = m.M
	if fU != -1 {
		goto bT
	}
	k = t
	l = 1751
	goto c
bm:
	c2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c2 == 0 {
		goto av
	}
	fY = m.G11
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = m.Env.PyErr_GivenExceptionMatches(m, c2, fZ)
	a = m.M
	if f0 != 0 {
		goto bU
	}
	d = 1756
	goto a
av:
	c3 = Fn9213(m, bd)
	a = m.M
	if c3 != 0 {
		u = c3
		goto aa
	}
	d = 1756
	goto a
bU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto av
bn:
	be = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(u)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < c4 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = c4 + 1
bV:
	c5 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < c5 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = c5 + 1
bW:
	c6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c6 {
		goto aw
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c7
	if c7 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aw:
	c8 = b + 64
	J = bf
	U = be
	c9 = 2
	goto bo
bp:
	bg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f3 = m.G17
	if bg != f3 {
		goto bX
	}
	df = *(*int32)(unsafe.Add(a, uint32(h)))
	if df <= 1073741823 {
		goto bY
	}
	B = h
E:
	gg = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[64])))
	v = m.Env.PyUnicode_Concat(m, gh, B)
	a = m.M
	if v != 0 {
		goto bZ
	}
	ar = B
	as = 1756
	goto X
ax:
	if 1073741823 < bh {
		B = ao
		goto E
	}
	dh = bh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dh
	if dh != 0 {
		B = ao
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	B = ao
	goto E
bX:
	f4 = m.G36
	if bg != f4 {
		goto b0
	}
	f5 = m.G36
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+44))
	f7 = m.T0[f6].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	an = f7
ay:
	if an != 0 {
		goto b1
	}
	k = h
	l = 1756
	goto c
bY:
	dg = df + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = dg
	bh = dg
	ao = h
	goto ax
b0:
	f8 = m.G35
	if bg == f8 {
		f9 = m.G35
		ga = *(*int32)(unsafe.Add(a, uint32(f9)+44))
		gb = m.T0[ga].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		an = gb
		goto ay
	}
	gc = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[41])))
	ge = m.Env.PyObject_Format(m, h, gd)
	a = m.M
	an = ge
	goto ay
b1:
	gf = *(*int32)(unsafe.Add(a, uint32(h)))
	bh = gf
	ao = an
	goto ax
bZ:
	di = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < di {
		goto az
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dj
	if dj != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
az:
	dk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dk <= ap {
		goto aA
	}
	if ap <= dk>>1 {
		goto aA
	}
	dl = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dl {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = dl + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ap + 1
	gi = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gi+ap<<2))) = v
b3:
	dm = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dm {
		goto d
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dn
	if dn != 0 {
		goto d
	}
	do = v
	goto Z
aA:
	gj = m.Env.PyList_Append(m, c, v)
	a = m.M
	if gj != -1 {
		goto b3
	}
	k = v
	l = 1756
	goto c
bi:
	dr = m.Env.PyErr_Occurred(m)
	a = m.M
	if dr == 0 {
		goto aB
	}
	gm = m.G11
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = m.Env.PyErr_GivenExceptionMatches(m, dr, gn)
	a = m.M
	if gp != 0 {
		goto b4
	}
	d = 1757
	goto a
aB:
	ds = Fn9213(m, bi)
	a = m.M
	if ds != 0 {
		w = ds
		goto Y
	}
	d = 1757
	goto a
b4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aB
bj:
	gt = m.Env.PyObject_GetAttr(m, w, dt)
	a = m.M
	i = gt
	goto bk
bl:
	dv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dv {
		goto aC
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dw
	if dw != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aC:
	gu = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[65])))
	W = m.Env.PyUnicode_Join(m, gv, c)
	a = m.M
	if W == 0 {
		goto b5
	}
	gw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gx = m.G43
	if gw == gx {
		goto b6
	}
	X = i
	K = 0
	dB = b + 68
	dC = -2147483647
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	dD = 0
	aq = Fn9203(m, X, dB, dC, dD)
	a = m.M
	if K == dD {
		goto F
	}
	dE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dE {
		goto F
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dF
	if dF != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
F:
	dG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dG {
		goto aD
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dH
	if dH != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aD:
	dI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dI {
		goto aE
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dJ
	if dJ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aE:
	if aq != 0 {
		goto b8
	}
	d = 1757
	goto a
b5:
	dP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dP {
		x = 1757
		goto b
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dQ
	dR = 1757
	if dQ != 0 {
		x = dR
		goto b
	}
	at = i
	au = dR
	goto t
b6:
	bj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dx {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dx + 1
b9:
	dy = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dy {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = dy + 1
ca:
	dz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dz {
		goto aF
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dA
	if dA != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aF:
	X = bj
	K = bk
	dB = b + 64
	dC = 2
	goto b7
b8:
	dK = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dK {
		goto aG
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dL
	if dL != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aG:
	dM = m.G5
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < dN {
		Y = dM
		goto N
	}
	dO = m.G5
	*(*int32)(unsafe.Add(a, uint32(dO))) = dN + 1
	Y = dO
	goto N
}
func Fn9961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bo, d9, c, ea, a4, a5, bp, a6, eb, ec, T, ax, ed, ee, ef, ay int32
	var bq, d, eg, br, eh, bs, ei, az, ej, ek, el, bt, bu, em, E, bv int32
	var en, bw, eo, bx, ep, eq, aA, by, bz, bA, b, er, es, bB, et, bC int32
	var eu, ev, s, ew, ex, ey, ez, bD, bE, bF, bG, bH, bI, aB, eA, aC int32
	var bJ, eB, eC, eD, bK, eE, bL, eF, eG, ad, bM, bN, eH, eI, bO, eJ int32
	var bP, eK, eL, h, a7, eM, bQ, bR, eN, eO, eP, eQ, eR, eS, eT, eU int32
	var eV, eW, eX, aD, eY, aE, a8, bS, L, eZ, e0, F, bT, bU, bV, aF int32
	var bW, e1, e2, bX, bY, e3, bZ, e4, b0, e5, e6, ae, b1, b2, e7, e8 int32
	var aG, e9, b3, fa, fb, i, a9, fc, b4, b5, fd, fe, ff, fg, fh, fi int32
	var fj, fk, fl, fm, fn, aH, fo, aI, ba, b6, N, fp, fq, G, b7, b8 int32
	var b9, aJ, ca, fr, fs, cb, cc, ft, cd, fu, fv, af, ce, cf, cg, ag int32
	var ch, fw, fx, aK, ci, fy, fz, fA, aL, cj, fB, fC, fD, ck, fE, cl int32
	var fF, fG, t, cm, cn, co, fH, fI, aM, f, cp, bb, cq, cr, cs, u int32
	var v, ct, fJ, fK, cu, fL, cv, fM, fN, j, bc, fO, cw, cx, fP, fQ int32
	var fR, fS, fT, fU, fV, fW, fX, fY, fZ, aN, f0, bd, aO, cy, O, f1 int32
	var f2, H, cz, cA, cB, cC, aP, cD, f3, f4, cE, cF, f5, cG, f6, cH int32
	var f7, f8, w, cI, cJ, cK, f9, ga, be, e, cL, bf, cM, cN, cO, gb int32
	var cP, gc, cQ, gd, ge, x, cR, cS, cT, gf, gg, g, cU, bg, cV, cW int32
	var cX, gh, gi, cY, gj, cZ, gk, gl, k, bh, gm, c0, c1, gn, gp, gq int32
	var gr, gs, gt, gu, gv, gw, gx, gy, aQ, gz, bi, aR, c2, P, gA, gB int32
	var I, c3, c4, c5, aS, c6, gC, gD, gE, gF, c7, gG, c8, gH, gI, l int32
	var bj, gJ, c9, da, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, aT int32
	var gV, bk, aU, db, Q, gW, gX, J, dc, dd, de, aV, df, gY, gZ, dg int32
	var dh, g0, g1, di, g2, dj, g3, g4, n, bl, g5, dk, dl, g6, g7, g8 int32
	var g9, ha, hb, hc, hd, he, hf, hg, aW, hh, bm, aX, dm, R, hi, hj int32
	var K, dn, do, dp, aY, dq, hk, hl, dr, ds, dt, du, dv, hm, U, dw int32
	var hn, ho, ar, hp, hq, as, dx, dy, dz, dA, dB, hr, dC, dD, hs, ht int32
	var hu, hv, V, W, X, Y, dE, dF, o, p, q, r, dG, dH, dI, dJ int32
	var dK, aZ, a0, a1, a2, dL, y, z, A, B, C, D, dM, dN, at, au int32
	var dO, dP, dQ, ah, dR, dS, dT, dU, dV, dW, av, ai, aj, ak, al, dX int32
	var bn, am, an, ao, ap, aq, dY, dZ, Z, aa, ab, ac, d0, d1, d2, d3 int32
	var d4, d5, S, a3, d6, d7, d8, aw int32
	var hw int64
	_, _, _ = ef, el, hv
	bo = 0
	d9 = m.G0
	c = d9 - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bo
	ea = m.G1
	hw = *(*int64)(unsafe.Add(a, uint32(ea)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = hw
	if l3 == bo {
		goto D
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a4 < 0 {
		goto e
	}
	if a4 == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto av
	default:
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(c+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = az + 108023
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = az + 3254
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = az + 125401
	ej = m.G10
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_Format(m, ek, az+124823, c+16)
	a = m.M
e:
	d8 = m.G1
	Fn9822(m, d8+106623, 58, d8+1085)
	a = m.M
	aw = 0
h:
	m.G0 = c + 80
	return aw
F:
	if E != 0 {
		goto ax
	}
	bv = m.G1
	Fn9822(m, bv+106623, 59, bv+1085)
	a = m.M
	S = 0
i:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if a3 == 0 {
		aw = S
		goto h
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < d6 {
		aw = S
		goto h
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = d7
	if d7 != 0 {
		aw = S
		goto h
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	aw = S
	goto h
ay:
	em = m.Env.PyObject_GetAttr(m, d, br)
	a = m.M
	E = em
	goto F
az:
	if T == 0 {
		goto e
	}
	bt = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bt {
		goto e
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bu
	if bu != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto e
n:
	eg = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[67])))
	eh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(eh)+72))
	if bs == 0 {
		goto ay
	}
	ei = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, d, br)
	a = m.M
	E = ei
	goto F
D:
	if l2 != 1 {
		goto aw
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bq {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bq + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ay
	d = ay
	goto n
E:
	a6 = 0
	eb = m.G1
	ec = Fn9933(m, l3, l1+l2<<2, c+72, a6, c+68, l2, a4, eb+108023, a6)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if ec < a6 {
		goto az
	}
	if l2 != 0 {
		d = T
		goto n
	}
	if T != 0 {
		d = T
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 1
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ax + 108023
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ax + 3254
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ax + 125401
	ed = m.G10
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_Format(m, ee, ax+124823, c+48)
	a = m.M
	goto e
av:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bp = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bp {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bp + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = a5
	goto E
ax:
	en = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[68])))
	eo = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(eo)+72))
	if bx == 0 {
		goto aC
	}
	ep = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, E, bw)
	a = m.M
	aA = ep
aD:
	if aA != 0 {
		goto aE
	}
	by = 0
	aZ = 59
	a0 = by
	a1 = E
	a2 = by
o:
	dL = 0
	y = aZ
	z = a0
	A = a1
	B = dL
	C = a2
	D = dL
c:
	dM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dM {
		av = y
		ai = z
		aj = B
		ak = C
		al = D
		goto j
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dN
	if dN == 0 {
		dR = y
		dS = z
		dT = A
		dU = B
		dV = C
		dW = D
		goto G
	}
	av = y
	ai = z
	aj = B
	ak = C
	al = D
j:
	dX = m.G1
	Fn9822(m, dX+106623, av, dX+1085)
	a = m.M
	bn = 0
	if ai == bn {
		Z = aj
		aa = ak
		ab = al
		ac = bn
		goto p
	}
	am = ai
	an = aj
	ao = ak
	ap = al
	aq = bn
q:
	dY = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dY {
		Z = an
		aa = ao
		ab = ap
		ac = aq
		goto p
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dZ
	if dZ != 0 {
		Z = an
		aa = ao
		ab = ap
		ac = aq
		goto p
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	Z = an
	aa = ao
	ab = ap
	ac = aq
p:
	if Z == 0 {
		goto r
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < d0 {
		goto r
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = d1
	if d1 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
r:
	if ab == 0 {
		goto s
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < d2 {
		goto s
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = d3
	if d3 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
s:
	if aa == 0 {
		S = ac
		goto i
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d4 {
		S = ac
		goto i
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = d5
	if d5 != 0 {
		S = ac
		goto i
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	S = ac
	goto i
aC:
	eq = m.Env.PyObject_GetAttr(m, E, bw)
	a = m.M
	aA = eq
	goto aD
G:
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
	av = dR
	ai = dS
	aj = dU
	ak = dV
	al = dW
	goto j
t:
	dO = *(*int32)(unsafe.Add(a, uint32(au)))
	if dO <= 1073741823 {
		goto aF
	}
	dP = 0
	av = at
	ai = b
	aj = dP
	ak = 0
	al = dP
	goto j
aE:
	bz = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bz {
		goto H
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bA
	if bA != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
H:
	b = m.Env.PyList_New(m, int32(1))
	a = m.M
	if b == 0 {
		at = 59
		au = aA
		goto t
	}
	er = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(er))) = aA
	es = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[69])))
	et = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(et)+72))
	if bC == 0 {
		goto aG
	}
	eu = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, d, bB)
	a = m.M
	s = eu
aH:
	if s != 0 {
		goto aI
	}
	u = 0
	v = 60
b:
	ct = 0
	o = ct
	p = u
	q = ct
	r = v
a:
	dG = m.G1
	Fn9822(m, dG+106623, r, dG+1085)
	a = m.M
	am = b
	an = o
	ao = p
	ap = q
	aq = 0
	goto q
aG:
	ev = m.Env.PyObject_GetAttr(m, d, bB)
	a = m.M
	s = ev
	goto aH
I:
	aZ = 63
	a0 = b
	a1 = dK
	a2 = 0
	goto o
J:
	aZ = 65
	a0 = b
	a1 = dJ
	a2 = 0
	goto o
K:
	dI = 0
	y = 73
	z = b
	A = dH
	B = f
	C = dI
	D = dI
	goto c
aJ:
	fJ = m.G5
	if f == fJ {
		goto k
	}
	fK = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[76])))
	fL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(fL)+72))
	if cv == 0 {
		goto aK
	}
	fM = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, f, cu)
	a = m.M
	j = fM
aL:
	if j != 0 {
		goto aM
	}
	o = f
	p = aM
	q = 0
	r = 73
	goto a
aI:
	ew = m.G31
	if s == ew {
		goto L
	}
	ex = m.G30
	if s == ex {
		goto L
	}
	ey = m.G5
	if s != ey {
		goto aN
	}
L:
	ez = m.G31
	bF = base.B2i32(s == ez)
aO:
	bG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bG {
		goto M
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bH
	if bH != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
M:
	if bF == 0 {
		goto N
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eA = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[77])))
	if bI <= aB {
		goto O
	}
	if aB <= bI>>1 {
		goto O
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bJ {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bJ + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB + 1
	eB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(eB+aB<<2))) = aC
N:
	eD = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[70])))
	eE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(eE)+72))
	if bL == 0 {
		goto aQ
	}
	eF = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, d, bK)
	a = m.M
	ad = eF
aR:
	if ad != 0 {
		goto aS
	}
	u = 0
	v = 62
	goto b
aN:
	bD = 0
	bE = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if bD <= bE {
		bF = bE
		goto aO
	}
	aZ = 60
	a0 = b
	a1 = s
	a2 = bD
	goto o
O:
	eC = m.Env.PyList_Append(m, b, aC)
	a = m.M
	if eC != -1 {
		goto N
	}
	u = 0
	v = 61
	goto b
aQ:
	eG = m.Env.PyObject_GetAttr(m, d, bK)
	a = m.M
	ad = eG
	goto aR
aS:
	bM = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bM {
		goto P
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bN
	if bN != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
P:
	eH = m.G5
	if ad == eH {
		goto l
	}
	eI = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[70])))
	eJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(eJ)+72))
	if bP == 0 {
		goto aT
	}
	eK = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, d, bO)
	a = m.M
	h = eK
aU:
	if h != 0 {
		goto aV
	}
	u = 0
	v = 63
	goto b
l:
	e3 = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[71])))
	e4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(e4)+72))
	if b0 == 0 {
		goto aW
	}
	e5 = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, d, bZ)
	a = m.M
	ae = e5
aX:
	if ae != 0 {
		goto aY
	}
	u = 0
	v = 64
	goto b
aT:
	eL = m.Env.PyObject_GetAttr(m, d, bO)
	a = m.M
	h = eL
	goto aU
aV:
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eM = m.G17
	if a7 != eM {
		goto aZ
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if bQ <= 1073741823 {
		goto a0
	}
	L = h
u:
	eZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[78])))
	F = m.Env.PyUnicode_Concat(m, e0, L)
	a = m.M
	if F != 0 {
		goto a1
	}
	at = 63
	au = L
	goto t
Q:
	if 1073741823 < a8 {
		L = aE
		goto u
	}
	bS = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bS
	if bS != 0 {
		L = aE
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	L = aE
	goto u
aZ:
	eN = m.G36
	if a7 != eN {
		goto a2
	}
	eO = m.G36
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+44))
	eQ = m.T0[eP].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	aD = eQ
R:
	if aD == 0 {
		dK = h
		goto I
	}
	eY = *(*int32)(unsafe.Add(a, uint32(h)))
	aE = aD
	a8 = eY
	goto Q
a0:
	bR = bQ + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bR
	aE = h
	a8 = bR
	goto Q
a2:
	eR = m.G35
	if a7 == eR {
		eS = m.G35
		eT = *(*int32)(unsafe.Add(a, uint32(eS)+44))
		eU = m.T0[eT].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		aD = eU
		goto R
	}
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[79])))
	eX = m.Env.PyObject_Format(m, h, eW)
	a = m.M
	aD = eX
	goto R
a1:
	bT = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bT {
		goto S
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bU
	if bU != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
S:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bV <= aF {
		goto T
	}
	if aF <= bV>>1 {
		goto T
	}
	bW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bW {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bW + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aF + 1
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(e1+aF<<2))) = F
a4:
	bX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bX {
		goto l
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bY
	if bY != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto l
T:
	e2 = m.Env.PyList_Append(m, b, F)
	a = m.M
	if e2 == -1 {
		dK = F
		goto I
	}
	goto a4
aW:
	e6 = m.Env.PyObject_GetAttr(m, d, bZ)
	a = m.M
	ae = e6
	goto aX
aY:
	b1 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b1 {
		goto U
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = b2
	if b2 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
U:
	e7 = m.G5
	e8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(e8)+72))
	if ae == e7 {
		goto a5
	}
	e9 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[71])))
	if aG == 0 {
		goto a6
	}
	fa = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, d, b3)
	a = m.M
	i = fa
a7:
	if i != 0 {
		goto a8
	}
	u = 0
	v = 65
	goto b
d:
	fD = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[73])))
	fE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(fE)+72))
	if cl == 0 {
		goto a9
	}
	fF = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, d, ck)
	a = m.M
	t = fF
ba:
	cm = 71
	if t != 0 {
		goto bb
	}
	u = 0
	v = cm
	goto b
a5:
	ft = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[70])))
	if aG == 0 {
		goto bc
	}
	fu = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, d, cd)
	a = m.M
	af = fu
bd:
	if af != 0 {
		goto be
	}
	u = 0
	v = 66
	goto b
a6:
	fb = m.Env.PyObject_GetAttr(m, d, b3)
	a = m.M
	i = fb
	goto a7
a8:
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fc = m.G17
	if a9 != fc {
		goto bf
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if b4 <= 1073741823 {
		goto bg
	}
	N = i
v:
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[80])))
	G = m.Env.PyUnicode_Concat(m, fq, N)
	a = m.M
	if G != 0 {
		goto bh
	}
	at = 65
	au = N
	goto t
V:
	if 1073741823 < ba {
		N = aI
		goto v
	}
	b6 = ba + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b6
	if b6 != 0 {
		N = aI
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	N = aI
	goto v
bf:
	fd = m.G36
	if a9 != fd {
		goto bi
	}
	fe = m.G36
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+44))
	fg = m.T0[ff].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	aH = fg
W:
	if aH == 0 {
		dJ = i
		goto J
	}
	fo = *(*int32)(unsafe.Add(a, uint32(i)))
	aI = aH
	ba = fo
	goto V
bg:
	b5 = b4 + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = b5
	aI = i
	ba = b5
	goto V
bi:
	fh = m.G35
	if a9 == fh {
		fi = m.G35
		fj = *(*int32)(unsafe.Add(a, uint32(fi)+44))
		fk = m.T0[fj].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		aH = fk
		goto W
	}
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[79])))
	fn = m.Env.PyObject_Format(m, i, fm)
	a = m.M
	aH = fn
	goto W
bh:
	b7 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b7 {
		goto X
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b8
	if b8 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
X:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if b9 <= aJ {
		goto Y
	}
	if aJ <= b9>>1 {
		goto Y
	}
	ca = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ca {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ca + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aJ + 1
	fr = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(fr+aJ<<2))) = G
bk:
	cb = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cb {
		goto d
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cc
	if cc != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto d
Y:
	fs = m.Env.PyList_Append(m, b, G)
	a = m.M
	if fs == -1 {
		dJ = G
		goto J
	}
	goto bk
bc:
	fv = m.Env.PyObject_GetAttr(m, d, cd)
	a = m.M
	af = fv
	goto bd
be:
	ce = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ce {
		goto Z
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cf
	if cf != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
Z:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ch = base.B2i32(ag < cg) & base.B2i32(cg>>1 < ag)
	fw = m.G5
	if af == fw {
		goto bl
	}
	fx = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[81])))
	if ch == 0 {
		goto bm
	}
	ci = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ci {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = ci + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag + 1
	fy = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(fy+ag<<2))) = aK
	goto d
bl:
	fA = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[72])))
	if ch == 0 {
		goto bo
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cj {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cj + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag + 1
	fB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(fB+ag<<2))) = aL
	goto d
bm:
	fz = m.Env.PyList_Append(m, b, aK)
	a = m.M
	if fz != -1 {
		goto d
	}
	u = 0
	v = 67
	goto b
bo:
	fC = m.Env.PyList_Append(m, b, aL)
	a = m.M
	if fC != -1 {
		goto d
	}
	u = 0
	v = 69
	goto b
a9:
	fG = m.Env.PyObject_GetAttr(m, d, ck)
	a = m.M
	t = fG
	goto ba
bb:
	cn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cn {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cn + 1
bq:
	co = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = t
	aM = 0
	f = m.Env.PyObject_VectorcallMethod(m, fI, c+72, int32(-2147483646), aM)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cp {
		goto w
	}
	bb = cp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bb
	if bb != 0 {
		cr = bb
		goto br
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cq {
		goto w
	}
	cr = cq
br:
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cs
	if cs != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	if f != 0 {
		goto aJ
	}
	u = aM
	v = cm
	goto b
g:
	dE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dE {
		o = f
		p = V
		q = W
		r = X
		goto a
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dF
	if dF != 0 {
		o = f
		p = V
		q = W
		r = X
		goto a
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	o = f
	p = V
	q = W
	r = X
	goto a
k:
	f5 = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[73])))
	f6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(f6)+72))
	if cH == 0 {
		goto bs
	}
	f7 = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, d, cG)
	a = m.M
	w = f7
bt:
	cI = 75
	if w != 0 {
		goto bu
	}
	o = f
	p = aM
	q = 0
	r = cI
	goto a
aK:
	fN = m.Env.PyObject_GetAttr(m, f, cu)
	a = m.M
	j = fN
	goto aL
aM:
	bc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fO = m.G17
	if bc != fO {
		goto bv
	}
	cw = *(*int32)(unsafe.Add(a, uint32(j)))
	if cw <= 1073741823 {
		goto bw
	}
	O = j
x:
	f1 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[82])))
	H = m.Env.PyUnicode_Concat(m, f2, O)
	a = m.M
	if H != 0 {
		goto bx
	}
	cz = 0
	V = cz
	W = cz
	X = 73
	Y = O
	goto g
aa:
	if 1073741823 < bd {
		O = aO
		goto x
	}
	cy = bd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cy
	if cy != 0 {
		O = aO
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	O = aO
	goto x
bv:
	fP = m.G36
	if bc != fP {
		goto by
	}
	fQ = m.G36
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+44))
	fS = m.T0[fR].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	aN = fS
ab:
	if aN == 0 {
		dH = j
		goto K
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(j)))
	bd = f0
	aO = aN
	goto aa
bw:
	cx = cw + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = cx
	bd = cx
	aO = j
	goto aa
by:
	fT = m.G35
	if bc == fT {
		fU = m.G35
		fV = *(*int32)(unsafe.Add(a, uint32(fU)+44))
		fW = m.T0[fV].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		aN = fW
		goto ab
	}
	fX = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[79])))
	fZ = m.Env.PyObject_Format(m, j, fY)
	a = m.M
	aN = fZ
	goto ab
bx:
	cA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cA {
		goto ac
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cB
	if cB != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ac:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cC <= aP {
		goto ad
	}
	if aP <= cC>>1 {
		goto ad
	}
	cD = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cD {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = cD + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aP + 1
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(f3+aP<<2))) = H
bA:
	cE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cE {
		goto k
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cF
	if cF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto k
ad:
	f4 = m.Env.PyList_Append(m, b, H)
	a = m.M
	if f4 == -1 {
		dH = H
		goto K
	}
	goto bA
bs:
	f8 = m.Env.PyObject_GetAttr(m, d, cG)
	a = m.M
	w = f8
	goto bt
bu:
	cJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cJ {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cJ + 1
bB:
	cK = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = w
	be = 0
	e = m.Env.PyObject_VectorcallMethod(m, ga, c+72, int32(-2147483646), be)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cL {
		goto y
	}
	bf = cL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bf
	if bf != 0 {
		cN = bf
		goto bC
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cM {
		goto y
	}
	cN = cM
bC:
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cO
	if cO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	if e == 0 {
		o = f
		p = be
		q = 0
		r = cI
		goto a
	}
	gb = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[73])))
	gc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(gc)+72))
	if cQ == 0 {
		goto bD
	}
	gd = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, d, cP)
	a = m.M
	x = gd
bE:
	cR = 76
	if x == 0 {
		o = f
		p = be
		q = e
		r = cR
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cS {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cS + 1
bF:
	cT = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = x
	g = m.Env.PyObject_VectorcallMethod(m, gg, c+72, int32(-2147483646), int32(0))
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cU {
		goto z
	}
	bg = cU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bg
	if bg != 0 {
		cW = bg
		goto bG
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cV {
		goto z
	}
	cW = cV
bG:
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cX
	if cX != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
z:
	if g != 0 {
		goto bH
	}
	o = f
	p = 0
	q = e
	r = cR
	goto a
bD:
	ge = m.Env.PyObject_GetAttr(m, d, cP)
	a = m.M
	x = ge
	goto bE
bH:
	gh = m.G5
	if e == gh {
		goto ae
	}
	if g != e {
		goto ae
	}
	gi = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[76])))
	gj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(gj)+72))
	if cZ == 0 {
		goto bI
	}
	gk = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, e, cY)
	a = m.M
	k = gk
bJ:
	if k != 0 {
		goto bK
	}
	o = f
	p = g
	q = e
	r = 78
	goto a
f:
	hm = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[85])))
	dw = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dw {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = dw + 1
bL:
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[86])))
	ar = m.Env.PyUnicode_Join(m, ho, b)
	a = m.M
	if ar != 0 {
		goto bM
	}
	V = g
	W = e
	X = 85
	Y = U
	goto g
af:
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
	goto f
ag:
	dt = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dt {
		goto f
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = du
	if du != 0 {
		goto f
	}
	dv = I
	goto af
ae:
	gE = m.G5
	if e == gE {
		goto m
	}
	gF = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[76])))
	gG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(gG)+72))
	if c8 == 0 {
		goto bN
	}
	gH = m.T0[c8].(func(*base.Module, int32, int32) int32)(m, e, c7)
	a = m.M
	l = gH
bO:
	if l != 0 {
		goto bP
	}
	o = f
	p = g
	q = e
	r = 81
	goto a
bI:
	gl = m.Env.PyObject_GetAttr(m, e, cY)
	a = m.M
	k = gl
	goto bJ
bK:
	bh = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gm = m.G17
	if bh != gm {
		goto bQ
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if c0 <= 1073741823 {
		goto bR
	}
	P = k
A:
	gA = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[87])))
	I = m.Env.PyUnicode_Concat(m, gB, P)
	a = m.M
	if I != 0 {
		goto bS
	}
	V = g
	W = e
	X = 78
	Y = P
	goto g
ah:
	if 1073741823 < bi {
		P = aR
		goto A
	}
	c2 = bi + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c2
	if c2 != 0 {
		P = aR
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	P = aR
	goto A
bQ:
	gn = m.G36
	if bh != gn {
		goto bT
	}
	gp = m.G36
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+44))
	gr = m.T0[gq].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	aQ = gr
ai:
	if aQ != 0 {
		goto bU
	}
	y = 78
	z = b
	A = k
	B = f
	C = g
	D = e
	goto c
bR:
	c1 = c0 + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = c1
	bi = c1
	aR = k
	goto ah
bT:
	gs = m.G35
	if bh == gs {
		gt = m.G35
		gu = *(*int32)(unsafe.Add(a, uint32(gt)+44))
		gv = m.T0[gu].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		aQ = gv
		goto ai
	}
	gw = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[79])))
	gy = m.Env.PyObject_Format(m, k, gx)
	a = m.M
	aQ = gy
	goto ai
bU:
	gz = *(*int32)(unsafe.Add(a, uint32(k)))
	bi = gz
	aR = aQ
	goto ah
bS:
	c3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c3 {
		goto aj
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = c4
	if c4 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aj:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c5 <= aS {
		goto ak
	}
	if aS <= c5>>1 {
		goto ak
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c6 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = c6 + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aS + 1
	gC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(gC+aS<<2))) = I
	goto ag
ak:
	gD = m.Env.PyList_Append(m, b, I)
	a = m.M
	if gD != -1 {
		goto ag
	}
	y = 78
	z = b
	A = I
	B = f
	C = g
	D = e
	goto c
m:
	g0 = m.G5
	if g == g0 {
		goto f
	}
	g1 = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[76])))
	g2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(g2)+72))
	if dj == 0 {
		goto bW
	}
	g3 = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, g, di)
	a = m.M
	n = g3
bX:
	if n != 0 {
		goto bY
	}
	o = f
	p = g
	q = e
	r = 83
	goto a
bN:
	gI = m.Env.PyObject_GetAttr(m, e, c7)
	a = m.M
	l = gI
	goto bO
bP:
	bj = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gJ = m.G17
	if bj != gJ {
		goto bZ
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if c9 <= 1073741823 {
		goto b0
	}
	Q = l
B:
	gW = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[88])))
	J = m.Env.PyUnicode_Concat(m, gX, Q)
	a = m.M
	if J != 0 {
		goto b1
	}
	V = g
	W = e
	X = 81
	Y = Q
	goto g
al:
	if 1073741823 < bk {
		Q = aU
		goto B
	}
	db = bk + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = db
	if db != 0 {
		Q = aU
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	Q = aU
	goto B
bZ:
	gK = m.G36
	if bj != gK {
		goto b2
	}
	gL = m.G36
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+44))
	gN = m.T0[gM].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	aT = gN
am:
	if aT != 0 {
		goto b3
	}
	y = 81
	z = b
	A = l
	B = f
	C = g
	D = e
	goto c
b0:
	da = c9 + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = da
	bk = da
	aU = l
	goto al
b2:
	gO = m.G35
	if bj == gO {
		gP = m.G35
		gQ = *(*int32)(unsafe.Add(a, uint32(gP)+44))
		gR = m.T0[gQ].(func(*base.Module, int32) int32)(m, l)
		a = m.M
		aT = gR
		goto am
	}
	gS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[79])))
	gU = m.Env.PyObject_Format(m, l, gT)
	a = m.M
	aT = gU
	goto am
b3:
	gV = *(*int32)(unsafe.Add(a, uint32(l)))
	bk = gV
	aU = aT
	goto al
b1:
	dc = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dc {
		goto an
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dd
	if dd != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
an:
	de = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if de <= aV {
		goto ao
	}
	if aV <= de>>1 {
		goto ao
	}
	df = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < df {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = df + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aV + 1
	gY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(gY+aV<<2))) = J
b5:
	dg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dg {
		goto m
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dh
	if dh != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto m
ao:
	gZ = m.Env.PyList_Append(m, b, J)
	a = m.M
	if gZ != -1 {
		goto b5
	}
	y = 81
	z = b
	A = J
	B = f
	C = g
	D = e
	goto c
bW:
	g4 = m.Env.PyObject_GetAttr(m, g, di)
	a = m.M
	n = g4
	goto bX
bY:
	bl = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g5 = m.G17
	if bl != g5 {
		goto b6
	}
	dk = *(*int32)(unsafe.Add(a, uint32(n)))
	if dk <= 1073741823 {
		goto b7
	}
	R = n
C:
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[89])))
	K = m.Env.PyUnicode_Concat(m, hj, R)
	a = m.M
	if K != 0 {
		goto b8
	}
	V = g
	W = e
	X = 83
	Y = R
	goto g
ap:
	if 1073741823 < bm {
		R = aX
		goto C
	}
	dm = bm + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dm
	if dm != 0 {
		R = aX
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	R = aX
	goto C
b6:
	g6 = m.G36
	if bl != g6 {
		goto b9
	}
	g7 = m.G36
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+44))
	g9 = m.T0[g8].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	aW = g9
aq:
	if aW != 0 {
		goto ca
	}
	y = 83
	z = b
	A = n
	B = f
	C = g
	D = e
	goto c
b7:
	dl = dk + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = dl
	bm = dl
	aX = n
	goto ap
b9:
	ha = m.G35
	if bl == ha {
		hb = m.G35
		hc = *(*int32)(unsafe.Add(a, uint32(hb)+44))
		hd = m.T0[hc].(func(*base.Module, int32) int32)(m, n)
		a = m.M
		aW = hd
		goto aq
	}
	he = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[79])))
	hg = m.Env.PyObject_Format(m, n, hf)
	a = m.M
	aW = hg
	goto aq
ca:
	hh = *(*int32)(unsafe.Add(a, uint32(n)))
	bm = hh
	aX = aW
	goto ap
b8:
	dn = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dn {
		goto ar
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = do
	if do != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ar:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if dp <= aY {
		goto as
	}
	if aY <= dp>>1 {
		goto as
	}
	dq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dq {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = dq + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aY + 1
	hk = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(hk+aY<<2))) = K
cc:
	dr = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dr {
		goto f
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ds
	if ds == 0 {
		dv = K
		goto af
	}
	goto f
as:
	hl = m.Env.PyList_Append(m, b, K)
	a = m.M
	if hl != -1 {
		goto cc
	}
	y = 83
	z = b
	A = K
	B = f
	C = g
	D = e
	goto c
bM:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ar
	hp = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = U
	as = m.Env.PyObject_VectorcallMethod(m, hq, c+72, int32(-2147483646), int32(0))
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dx {
		goto at
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dy
	if dy != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
at:
	dz = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dz {
		goto au
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dA
	if dA != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
au:
	if as == 0 {
		o = f
		p = g
		q = e
		r = 85
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(as)+4))
	hr = m.G17
	if dB == hr {
		am = b
		an = f
		ao = g
		ap = e
		aq = as
		goto q
	}
	dC = m.G5
	if as == dC {
		am = b
		an = f
		ao = g
		ap = e
		aq = dC
		goto q
	}
	dD = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = dD + 30862
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = hs
	ht = m.G10
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = m.Env.PyErr_Format(m, hu, dD+30561, c)
	a = m.M
	y = 85
	z = b
	A = as
	B = f
	C = g
	D = e
	goto c
aF:
	dQ = dO + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dQ
	ah = 0
	if dQ != 0 {
		av = at
		ai = b
		aj = ah
		ak = ah
		al = ah
		goto j
	}
	dR = at
	dS = b
	dT = au
	dU = ah
	dV = ah
	dW = ah
	goto G
}
func Fn11242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ck, fZ, b, cl, cm, t, by, f0, bz, bA, cn, bB, co, bC, cp, cq int32
	var cr, f1, f2, cs, f3, ct, f4, cu, aU, cv, cw, bD, bE, f5, bF, bG int32
	var H, I, f6, f7, f8, f9, cx, bH, cy, bI, cz, bJ, cA, ga, cB, gb int32
	var cC, aV, g, cD, gc, bK, cE, gd, ge, aW, cF, cG, aX, gf, gg, gh int32
	var cH, cI, cJ, gi, bL, gj, ae, cK, cL, gk, gl, gm, cM, p, gn, cN int32
	var gp, cO, gq, gr, q, v, cP, cQ, gs, gt, bM, bN, cR, cS, cT, cU int32
	var J, w, cV, cW, gu, x, cX, c, cY, cZ, c0, c1, c2, c3, c4, c5 int32
	var c6, y, gv, c7, gw, c8, gx, gy, n, bO, c9, da, bP, gz, gA, o int32
	var db, bQ, dc, dd, de, df, gB, gC, aY, h, dg, bR, dh, di, dj, gD int32
	var gE, dk, gF, dl, gG, gH, d, gI, dm, dn, gJ, bS, gK, af, do, dp int32
	var gL, gM, gN, gO, gP, dq, r, gQ, dr, gR, ds, gS, gT, z, gU, bT int32
	var dt, du, gV, A, aZ, gW, dv, gX, gY, dw, gZ, g0, a0, dx, dy, dz int32
	var dA, dB, dC, dD, dE, g1, bU, dF, dG, B, g2, dH, g3, dI, g4, g5 int32
	var i, g6, dJ, g7, dK, g8, g9, e, K, dL, ha, hb, dM, dN, a1, dO int32
	var hc, dP, bV, dQ, dR, ag, hd, he, hf, hg, bW, dS, dT, dU, hh, hi int32
	var hj, a2, dV, bX, dW, dX, bY, dY, ah, ai, dZ, d0, l, d1, d2, hk int32
	var bZ, u, aj, d3, hl, hm, d4, d5, d6, d7, d8, d9, f, k, hn, ea int32
	var ho, eb, hp, hq, j, ec, ed, hr, b0, hs, ak, ee, ef, ht, hu, hv int32
	var eg, s, hw, eh, hx, ei, hy, hz, C, ej, ek, el, L, em, en, D int32
	var eo, ep, hA, hB, a3, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA int32
	var eB, eC, hC, hD, a4, eD, eE, eF, eG, eH, eI, eJ, eK, b1, b2, b3 int32
	var al, am, an, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, hE, eV, eW int32
	var hF, hG, hH, ao, eX, b4, b5, eY, ap, aq, ar, as, at, au, av, E int32
	var eZ, e0, e1, a5, e2, e3, N, O, P, e4, e5, e6, e7, e8, e9, fa int32
	var b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, a6, a7, a8, a9, ba, bb int32
	var bc, bd, be, bf, fb, fc, aw, ax, ay, az, aA, aB, aC, aD, aE, Q int32
	var R, S, T, U, V, W, X, Y, fd, fe, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, bg, bh, bi, bj, bk, bl, bm, bn, ff, fg, aN, aO, aP, aQ int32
	var bo, aR, F, fh, fi, fj, fk, cg, fl, fm, fn, hI, ch, fo, fp, ci int32
	var fq, fr, fs, ft, Z, aa, ab, ac, ad, fu, fv, fw, fx, fy, fz, fA int32
	var fB, cj, fC, G, bp, fD, fE, bq, fF, fG, br, fH, fI, bs, fJ, fK int32
	var fL, fM, aS, bt, hJ, hK, hL, bu, fN, fO, bv, fP, fQ, bw, fR, fS int32
	var bx, fT, fU, fV, fW, fX, aT int32
	var fY, hM, hN int64
	_, _, _, _, _ = gh, hg, hj, hH, hL
	ck = 0
	fZ = m.G0
	b = fZ - 160
	m.G0 = b
	fY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fY
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fY
	cl = 3
	if cl < l2 {
		goto ax
	}
	cm = cl
ay:
	t = m.Env.PyTuple_FromArray(m, l1+12, cm+-3)
	a = m.M
	if t == 0 {
		aT = ck
		goto d
	}
	by = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = f0
	hM = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hN
	if l3 == 0 {
		goto E
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bz < 0 {
		goto F
	}
	if bz == 0 {
		goto E
	}
	switch l2 {
	case 0:
		goto az
	case 1:
		goto aA
	case 2:
		goto aB
	default:
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cn {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cn + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bA
aB:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	co = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < co {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = co + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bB
aA:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)))
	cp = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cp {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cp + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bC
az:
	cq = 3
	if l2 < cq {
		goto aF
	}
	cr = cq
aG:
	f1 = m.G1
	f2 = Fn11199(m, l3, l1+l2<<2, b+128, b+112, cr, bz, f1+37152)
	a = m.M
	if f2 < 0 {
		goto F
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cs != 0 {
		aU = cs
		goto aH
	}
	f3 = m.G5
	ct = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < ct {
		goto aI
	}
	f4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f4))) = ct + 1
aI:
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cu
	aU = cu
aH:
	if 2 < l2 {
		aV = aU
		goto e
	}
	cv = 3
	cw = l2 & cv
	if cw == cv {
		bG = l2
		goto aJ
	}
	bD = b + 112 + l2<<2
	bE = 0
aK:
	f5 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if f5 == 0 {
		goto aL
	}
	bF = bE + 1
	if cw^bF != 3 {
		bD = bD + 4
		bE = bF
		goto aK
	}
	bG = l2 + bF
aJ:
	if uint32(l2) < 3 {
		aV = aU
		goto e
	}
	H = bG
	I = b + 112 + bG<<2
aM:
	f6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if f6 == 0 {
		aS = H
		goto f
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if f7 != 0 {
		goto aN
	}
	aS = H + 1
f:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	bt = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bt + 37152
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bt + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bt + 30796
	hJ = m.G10
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hL = m.Env.PyErr_Format(m, hK, bt+124823, b+80)
	a = m.M
F:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bu == 0 {
		goto g
	}
	fN = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fN {
		goto g
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = fO
	if fO != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
g:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bv == 0 {
		goto j
	}
	fP = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fP {
		goto j
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = fQ
	if fQ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
j:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bw == 0 {
		goto k
	}
	fR = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fR {
		goto k
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = fS
	if fS != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
k:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bx == 0 {
		goto l
	}
	fT = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fT {
		goto l
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = fU
	if fU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
l:
	fV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741824 <= fV {
		goto G
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fW
	if fW != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
G:
	fX = m.G1
	Fn11032(m, fX+37106, 315, fX+933)
	a = m.M
	aT = ck
d:
	m.G0 = b + 160
	return aT
ax:
	cm = l2
	goto ay
aO:
	aS = H + 2
	goto f
aP:
	aS = H + 3
	goto f
aL:
	aS = l2 + bE
	goto f
a:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bp == 0 {
		goto m
	}
	fD = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fD {
		goto m
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fE
	if fE != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
m:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bq == 0 {
		goto n
	}
	fF = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fF {
		goto n
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fG
	if fG != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
n:
	br = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if br == 0 {
		goto o
	}
	fH = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fH {
		goto o
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fI
	if fI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
o:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bs == 0 {
		goto p
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fJ {
		goto p
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fK
	if fK != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
p:
	fL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741824 <= fL {
		aT = G
		goto d
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fM
	if fM != 0 {
		aT = G
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	aT = G
	goto d
q:
	fC = m.G1
	Fn11032(m, fC+37106, cj, fC+933)
	a = m.M
	G = 0
	goto a
aQ:
	cH = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cH {
		goto H
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = cI
	if cI != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
H:
	cJ = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[94])))
	bL = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[95])))
	gj = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, gi, bL, gj)
	a = m.M
	if ae == 0 {
		goto aR
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cK {
		p = ae
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cK + 1
	p = ae
I:
	gn = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[96])))
	gp = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(gp)+72))
	if cO == 0 {
		goto aS
	}
	gq = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, p, cN)
	a = m.M
	q = gq
aT:
	if q != 0 {
		goto aU
	}
	v = 0
	Q = v
	R = v
	S = p
	T = v
	U = v
	V = v
	W = 317
	X = v
	Y = v
r:
	fd = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fd {
		aF = Q
		aG = R
		aH = T
		aI = U
		aJ = V
		aK = W
		aL = X
		aM = Y
		goto s
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fe
	if fe != 0 {
		aF = Q
		aG = R
		aH = T
		aI = U
		aJ = V
		aK = W
		aL = X
		aM = Y
		goto s
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	aF = Q
	aG = R
	aH = T
	aI = U
	aJ = V
	aK = W
	aL = X
	aM = Y
s:
	if aF == 0 {
		aN = aG
		aO = aH
		aP = aI
		aQ = aJ
		bo = aK
		aR = aL
		F = aM
		goto t
	}
	bg = aF
	bh = aG
	bi = aH
	bj = aI
	bk = aJ
	bl = aK
	bm = aL
	bn = aM
aV:
	ff = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ff {
		aN = bh
		aO = bi
		aP = bj
		aQ = bk
		bo = bl
		aR = bm
		F = bn
		goto t
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fg
	if fg != 0 {
		aN = bh
		aO = bi
		aP = bj
		aQ = bk
		bo = bl
		aR = bm
		F = bn
		goto t
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	aN = bh
	aO = bi
	aP = bj
	aQ = bk
	bo = bl
	aR = bm
	F = bn
t:
	if F == 0 {
		goto u
	}
	fh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fh {
		goto u
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fi
	if fi != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
u:
	fj = m.G1
	Fn11032(m, fj+37106, bo, fj+933)
	a = m.M
	if aO == 0 {
		goto aW
	}
	fk = aQ
	cg = aO
	fl = aP
	fm = aN
	fn = aR
aX:
	hI = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = hI
	fo = 0
	fp = fk
	ci = cg
	fq = fl
	fr = fm
	fs = fn
aY:
	if 1073741823 < ch {
		goto J
	}
	ft = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = ft
	if ft != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
J:
	Z = fr
	aa = fo
	ab = fq
	ac = fp
	ad = fs
K:
	if ab == 0 {
		goto v
	}
	fu = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fu {
		goto v
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fv
	if fv != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
v:
	if ac == 0 {
		goto w
	}
	fw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fw {
		goto w
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fx
	if fx != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
w:
	if ad == 0 {
		goto x
	}
	fy = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fy {
		goto x
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fz
	if fz != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
x:
	if Z == 0 {
		G = aa
		goto a
	}
	fA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fA {
		G = aa
		goto a
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fB
	if fB != 0 {
		G = aa
		goto a
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	G = aa
	goto a
aZ:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aX + 37152
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aX + 30796
	gf = m.G10
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = m.Env.PyErr_Format(m, gg, aX+124823, b)
	a = m.M
	goto g
e:
	g = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cD {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cD + 1
a0:
	gc = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cE
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = g
	aW = m.Env.PyObject_VectorcallMethod(m, ge, b+128, int32(-2147483647), cE)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cF {
		goto L
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cG
	if cG != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	if aW != 0 {
		goto aQ
	}
	cj = 316
	goto q
E:
	if l2 < 3 {
		goto aZ
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	cy = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cy {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cy + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cz {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cz + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < cA {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cA + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bJ
	ga = m.G5
	cB = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < cB {
		goto a4
	}
	gb = m.G5
	*(*int32)(unsafe.Add(a, uint32(gb))) = cB + 1
a4:
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cC
	aV = cC
	goto e
aF:
	cr = l2
	goto aG
aN:
	f8 = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if f8 == 0 {
		goto aO
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(I+12)))
	if f9 == 0 {
		goto aP
	}
	cx = H + 4
	if cx != 3 {
		H = cx
		I = I + 16
		goto aM
	}
	aV = aU
	goto e
aR:
	cL = m.Env.PyErr_Occurred(m)
	a = m.M
	if cL == 0 {
		goto M
	}
	gk = m.G11
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = m.Env.PyErr_GivenExceptionMatches(m, cL, gl)
	a = m.M
	if gm != 0 {
		goto a5
	}
	cj = 317
	goto q
M:
	cM = Fn11053(m, bL)
	a = m.M
	if cM != 0 {
		p = cM
		goto I
	}
	cj = 317
	goto q
a5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aS:
	gr = m.Env.PyObject_GetAttr(m, p, cN)
	a = m.M
	q = gr
	goto aT
aW:
	Z = aN
	aa = 0
	ab = aP
	ac = aQ
	ad = aR
	goto K
aU:
	cP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cP {
		goto N
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cQ
	if cQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
N:
	gs = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gt = m.G43
	if gs == gt {
		goto a6
	}
	J = q
	w = 0
	cV = b + 128 | 4
	cW = -2147483645
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gc
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = w
	gu = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[98])))
	if x == 0 {
		c5 = J
		c6 = w
		goto a8
	}
	cX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cX {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cX + 1
a9:
	c = m.Env.PyObject_Vectorcall(m, J, cV, cW, x)
	a = m.M
	if w == 0 {
		goto y
	}
	cY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cY {
		goto y
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cZ
	if cZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	c0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c0 {
		goto O
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c1
	if c1 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
O:
	c2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c2 {
		goto P
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c3
	if c3 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
P:
	if c != 0 {
		goto ba
	}
	c4 = 0
	c5 = c4
	c6 = c4
a8:
	y = 0
	b6 = c5
	b7 = y
	b8 = y
	b9 = c6
	ca = y
	cb = y
	cc = y
	cd = 317
	ce = y
	cf = y
bb:
	if b9 == 0 {
		aw = b6
		ax = b7
		ay = b8
		az = ca
		aA = cb
		aB = cc
		aC = cd
		aD = ce
		aE = cf
		goto z
	}
	a6 = b6
	a7 = b7
	a8 = b8
	a9 = b9
	ba = ca
	bb = cb
	bc = cc
	bd = cd
	be = ce
	bf = cf
bc:
	fb = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fb {
		aw = a6
		ax = a7
		ay = a8
		az = ba
		aA = bb
		aB = bc
		aC = bd
		aD = be
		aE = bf
		goto z
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fc
	if fc != 0 {
		aw = a6
		ax = a7
		ay = a8
		az = ba
		aA = bb
		aB = bc
		aC = bd
		aD = be
		aE = bf
		goto z
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	aw = a6
	ax = a7
	ay = a8
	az = ba
	aA = bb
	aB = bc
	aC = bd
	aD = be
	aE = bf
z:
	if ay == 0 {
		aF = aw
		aG = ax
		aH = az
		aI = aA
		aJ = aB
		aK = aC
		aL = aD
		aM = aE
		goto s
	}
	Q = aw
	R = ax
	S = ay
	T = az
	U = aA
	V = aB
	W = aC
	X = aD
	Y = aE
	goto r
a6:
	bM = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < cR {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cR + 1
bd:
	cS = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < cS {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = cS + 1
be:
	cT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cT {
		goto Q
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cU
	if cU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Q:
	J = bM
	w = bN
	cV = b + 128
	cW = 4
	goto a7
ba:
	gv = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[99])))
	gw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(gw)+72))
	if c8 == 0 {
		goto bf
	}
	gx = m.T0[c8].(func(*base.Module, int32, int32) int32)(m, g, c7)
	a = m.M
	n = gx
bg:
	bO = 318
	if n != 0 {
		goto bh
	}
	c9 = 0
	N = c9
	O = c9
	P = bO
b:
	e4 = 0
	e5 = N
	e6 = O
	e7 = P
	e8 = e4
	e9 = e4
bi:
	fa = m.G1
	Fn11032(m, fa+37106, e7, fa+933)
	a = m.M
	fk = e5
	cg = c
	fl = e6
	fm = e8
	fn = e9
	goto aX
bf:
	gy = m.Env.PyObject_GetAttr(m, g, c7)
	a = m.M
	n = gy
	goto bg
bh:
	da = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < da {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = da + 1
bj:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bP
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = n
	o = m.Env.PyObject_VectorcallMethod(m, gA, b+128, int32(-2147483647), bP)
	a = m.M
	db = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < db {
		goto A
	}
	bQ = db + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bQ
	if bQ != 0 {
		dd = bQ
		goto bk
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dc {
		goto A
	}
	dd = dc
bk:
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = de
	if de != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	if o == 0 {
		N = 0
		O = bP
		P = bO
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < df {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = df + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bK
	gB = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = o
	aY = 0
	h = m.Env.PyObject_VectorcallMethod(m, gC, b+128, int32(-2147483646), aY)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dg {
		goto B
	}
	bR = dg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bR
	if bR != 0 {
		di = bR
		goto bm
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	dh = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dh {
		goto B
	}
	di = dh
bm:
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dj
	if dj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	if h == 0 {
		N = aY
		O = 0
		P = bO
		goto b
	}
	gD = m.G5
	if h != gD {
		goto bn
	}
	gE = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[99])))
	gF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(gF)+72))
	if dl == 0 {
		goto bo
	}
	gG = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, g, dk)
	a = m.M
	d = gG
bp:
	gI = m.G5
	if d == 0 {
		e2 = aY
		e3 = gI
		goto R
	}
	dm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dm {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dm + 1
bq:
	dn = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[94])))
	bS = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[102])))
	gK = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, gJ, bS, gK)
	a = m.M
	if af == 0 {
		goto br
	}
	do = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < do {
		r = af
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = do + 1
	r = af
S:
	gQ = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[103])))
	gR = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(gR)+72))
	if ds == 0 {
		goto bs
	}
	gS = m.T0[ds].(func(*base.Module, int32, int32) int32)(m, r, dr)
	a = m.M
	z = gS
bt:
	gU = m.G5
	if z != 0 {
		goto bu
	}
	bT = 0
	Q = d
	R = bT
	S = d
	T = c
	U = gU
	V = bT
	W = 320
	X = bT
	Y = r
	goto r
R:
	N = e2
	O = e3
	P = 320
	goto b
T:
	a5 = 0
	Q = d
	R = a5
	S = d
	T = c
	U = e1
	V = a5
	W = 320
	X = a5
	Y = a5
	goto r
c:
	eZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eZ {
		goto U
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = e0
	if e0 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
U:
	b6 = 0
	b7 = ap
	b8 = aq
	b9 = ar
	ca = c
	cb = h
	cc = as
	cd = at
	ce = au
	cf = av
	goto bb
C:
	eY = 0
	bg = e
	bh = eY
	bi = c
	bj = h
	bk = i
	bl = b4
	bm = eY
	bn = b5
	goto aV
V:
	eT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eT {
		goto W
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eU
	if eU != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
W:
	hE = Fn11214(m)
	a = m.M
	if hE != 0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eS
	eV = m.G1
	if u != 0 {
		goto bw
	}
	eW = 30796
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eV + eW
	hF = m.G25
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = m.Env.PyErr_Format(m, hG, eV+60307, b+64)
	a = m.M
bv:
	ao = 0
	eX = 323
	if u != 0 {
		ap = ao
		aq = ao
		ar = ao
		as = i
		at = eX
		au = ao
		av = ao
		E = u
		goto c
	}
	N = i
	O = h
	P = eX
	goto b
X:
	e5 = i
	e6 = h
	e7 = eR
	e8 = f
	e9 = k
	goto bi
Y:
	eR = 324
	goto X
Z:
	ap = f
	aq = eP
	ar = 0
	as = i
	at = eQ
	au = k
	av = j
	E = j
	goto c
aa:
	eP = 0
	eQ = 324
	goto Z
ab:
	ap = f
	aq = 0
	ar = eN
	as = i
	at = eO
	au = k
	av = j
	E = j
	goto c
h:
	eL = *(*int32)(unsafe.Add(a, uint32(c)))
	if eL <= 1073741823 {
		goto by
	}
	Z = an
	aa = c
	ab = h
	ac = al
	ad = am
	goto K
D:
	al = b1
	am = b3
	an = b2
	goto h
ac:
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
	b1 = eI
	b2 = eJ
	b3 = eK
	goto D
bn:
	g2 = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[95])))
	g3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(g3)+72))
	if dI == 0 {
		goto bz
	}
	g4 = m.T0[dI].(func(*base.Module, int32, int32) int32)(m, h, dH)
	a = m.M
	i = g4
bA:
	if i != 0 {
		goto bB
	}
	N = aY
	O = h
	P = 323
	goto b
bo:
	gH = m.Env.PyObject_GetAttr(m, g, dk)
	a = m.M
	d = gH
	goto bp
br:
	dp = m.Env.PyErr_Occurred(m)
	a = m.M
	if dp == 0 {
		goto bC
	}
	gL = m.G11
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = m.G5
	gO = m.Env.PyErr_GivenExceptionMatches(m, dp, gM)
	a = m.M
	if gO == 0 {
		e1 = gN
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bC:
	gP = m.G5
	dq = Fn11053(m, bS)
	a = m.M
	if dq == 0 {
		e1 = gP
		goto T
	}
	r = dq
	goto S
bs:
	gT = m.Env.PyObject_GetAttr(m, r, dr)
	a = m.M
	z = gT
	goto bt
bu:
	dt = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dt {
		goto ad
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = du
	if du != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ad:
	gV = m.G5
	A = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if A == 0 {
		aZ = 0
		a6 = d
		a7 = aZ
		a8 = d
		a9 = z
		ba = c
		bb = gV
		bc = aZ
		bd = 321
		be = aZ
		bf = aZ
		goto bc
	}
	gW = m.G5
	dv = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < dv {
		goto bD
	}
	gX = m.G5
	*(*int32)(unsafe.Add(a, uint32(gX))) = dv + 1
bD:
	gY = m.G5
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = gY
	dw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dw {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dw + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bK
	gZ = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	a0 = m.Env.PyObject_VectorcallMethod(m, g0, b+128, int32(-2147483644), int32(0))
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dx {
		goto ae
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dy
	if dy != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ae:
	dz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dz {
		goto af
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dA
	if dA != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
af:
	dB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dB {
		goto ag
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dC
	if dC != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ag:
	dD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dD {
		goto ah
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dE
	if dE != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ah:
	g1 = m.G5
	if a0 == 0 {
		e2 = 0
		e3 = g1
		goto R
	}
	bU = 0
	dF = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dF {
		al = bU
		am = bU
		an = bU
		goto h
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = dG
	B = 0
	if dG == B {
		eH = a0
		eI = B
		eJ = B
		eK = B
		goto ac
	}
	al = B
	am = B
	an = B
	goto h
bz:
	g5 = m.Env.PyObject_GetAttr(m, h, dH)
	a = m.M
	i = g5
	goto bA
bB:
	g6 = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[105])))
	g7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(g7)+72))
	if dK == 0 {
		goto bF
	}
	g8 = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, h, dJ)
	a = m.M
	e = g8
bG:
	if e != 0 {
		goto bH
	}
	K = 0
	ap = K
	aq = K
	ar = K
	as = K
	at = 323
	au = K
	av = K
	E = i
	goto c
bF:
	g9 = m.Env.PyObject_GetAttr(m, h, dJ)
	a = m.M
	e = g9
	goto bG
bH:
	dL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ha = m.G21
	if dL == ha {
		goto bI
	}
	hb = m.G20
	if dL != hb {
		goto bJ
	}
	dM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dM != 2 {
		ag = dM
		goto ai
	}
	dN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dO {
		dP = dN
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dO + 1
	hc = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dP = hc
bK:
	bV = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(bV)))
	if dQ <= 1073741823 {
		dX = dQ
		bY = bV
		dY = a1
		goto aj
	}
	ah = bV
	ai = a1
ak:
	dZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dZ {
		f = ah
		k = ai
		goto i
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = d0
	if d0 == 0 {
		d7 = e
		d8 = ah
		d9 = ai
		goto al
	}
	f = ah
	k = ai
i:
	hn = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[99])))
	ho = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(ho)+72))
	if eb == 0 {
		goto bL
	}
	hp = m.T0[eb].(func(*base.Module, int32, int32) int32)(m, g, ea)
	a = m.M
	j = hp
bM:
	if j == 0 {
		goto Y
	}
	ec = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ec {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ec + 1
bN:
	ed = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[94])))
	b0 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[102])))
	hs = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, hr, b0, hs)
	a = m.M
	if ak == 0 {
		goto bO
	}
	ee = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ee {
		s = ak
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = ee + 1
	s = ak
am:
	hw = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[103])))
	hx = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(hx)+72))
	if ei == 0 {
		goto bP
	}
	hy = m.T0[ei].(func(*base.Module, int32, int32) int32)(m, s, eh)
	a = m.M
	C = hy
bQ:
	ej = 324
	if C == 0 {
		eN = s
		eO = ej
		goto ab
	}
	ek = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ek {
		goto an
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = el
	if el != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
an:
	L = Fn11240(m, i, C)
	a = m.M
	if L != 0 {
		goto bR
	}
	eP = C
	eQ = ej
	goto Z
al:
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
	f = d8
	k = d9
	goto i
bS:
	d1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d1 {
		goto ao
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = d2
	if d2 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ao:
	hk = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(hk)+112))
	u = m.T0[bZ].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if u != 0 {
		goto bT
	}
	eS = 0
	goto V
ap:
	b4 = 323
	b5 = 0
	goto C
bJ:
	l = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if l != 0 {
		goto bS
	}
	goto ap
aj:
	*(*int32)(unsafe.Add(a, uint32(bY))) = dX + 1
	ah = bY
	ai = dY
	goto ak
bU:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dV = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dV {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = dV + 1
bV:
	bX = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dW = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741824 <= dW {
		ah = bX
		ai = a2
		goto ak
	}
	dX = dW
	bY = bX
	dY = a2
	goto aj
ai:
	if ag < 3 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	hd = m.G1
	he = m.G25
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = m.Env.PyErr_Format(m, hf, hd+124907, b+32)
	a = m.M
	goto ap
bI:
	dR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dR == 2 {
		goto bU
	}
	ag = dR
	goto ai
bW:
	bW = 0
	dS = 323
	if ag < bW {
		b4 = dS
		b5 = bW
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag
	dT = m.G1
	if ag == 1 {
		goto bX
	}
	dU = 30796
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dT + dU
	hh = m.G25
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = m.Env.PyErr_Format(m, hi, dT+60307, b+48)
	a = m.M
	b4 = dS
	b5 = bW
	goto C
bX:
	dU = 125401
	goto bY
bT:
	aj = m.T0[bZ].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if aj == 0 {
		eS = 1
		goto V
	}
	d3 = 0
	hl = m.T0[bZ].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	hm = Fn11213(m, hl, 2)
	a = m.M
	if !(d3 <= hm) {
		d4 = 0
		ap = d4
		aq = d4
		ar = l
		as = i
		at = 323
		au = d3
		av = aj
		E = u
		goto c
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d5 {
		f = aj
		k = u
		goto i
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d6
	if d6 != 0 {
		f = aj
		k = u
		goto i
	}
	d7 = l
	d8 = aj
	d9 = u
	goto al
bL:
	hq = m.Env.PyObject_GetAttr(m, g, ea)
	a = m.M
	j = hq
	goto bM
bO:
	ef = m.Env.PyErr_Occurred(m)
	a = m.M
	if ef == 0 {
		goto bZ
	}
	ht = m.G11
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = m.Env.PyErr_GivenExceptionMatches(m, ef, hu)
	a = m.M
	if hv == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bZ:
	eg = Fn11053(m, b0)
	a = m.M
	if eg == 0 {
		goto aa
	}
	s = eg
	goto am
bP:
	hz = m.Env.PyObject_GetAttr(m, s, eh)
	a = m.M
	C = hz
	goto bQ
bR:
	em = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < em {
		goto aq
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = en
	if en != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aq:
	D = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if D == 0 {
		eN = L
		eO = 325
		goto ab
	}
	eo = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eo {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = eo + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = k
	ep = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ep {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ep + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bK
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = j
	a3 = m.Env.PyObject_VectorcallMethod(m, hB, b+128, int32(-2147483644), int32(0))
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eq {
		goto ar
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = er
	if er != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ar:
	es = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < es {
		goto as
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = et
	if et != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
as:
	eu = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eu {
		goto at
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ev
	if ev != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
at:
	ew = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ew {
		goto au
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ex
	if ex != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
au:
	if a3 == 0 {
		goto Y
	}
	ey = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ey {
		goto av
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = ez
	if ez != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
av:
	eA = m.G5
	if f == eA {
		b1 = i
		b2 = eA
		b3 = k
		goto D
	}
	eB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eB {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eB + 1
b2:
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eC
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = f
	a4 = m.Env.PyObject_VectorcallMethod(m, hD, b+128, int32(-2147483647), eC)
	a = m.M
	eD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eD {
		goto aw
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eE
	if eE != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aw:
	if a4 == 0 {
		eR = 327
		goto X
	}
	eF = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eF {
		b1 = i
		b2 = f
		b3 = k
		goto D
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eG
	if eG != 0 {
		al = i
		am = k
		an = f
		goto h
	}
	eH = a4
	eI = i
	eJ = f
	eK = k
	goto ac
by:
	eM = eL + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = eM
	ch = eM
	fo = c
	fp = al
	ci = c
	fq = h
	fr = an
	fs = am
	goto aY
bw:
	eW = 125401
	goto bx
}
func Fn11303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ev, b, E, ew, aG, aH, a9, aI, ba, aJ, bb, aK, bc, aL, bd, aM int32
	var be, aN, bf, aO, bg, ex, ey, bh, ez, bi, eA, bj, u, bk, eB, bl int32
	var eC, bm, v, bn, eD, bo, eE, bp, w, bq, eF, br, eG, bs, x, eH int32
	var aP, eI, aQ, eJ, aR, eK, aS, bt, aT, bu, aU, bv, aV, bw, aW, bx int32
	var aX, by, aY, bz, aZ, bA, bB, eL, bC, eM, bD, a0, bE, eN, bF, eO int32
	var bG, a1, bH, eP, bI, eQ, bJ, a2, bK, eR, bL, eS, bM, F, eT, bN int32
	var bO, eU, eV, eW, p, q, j, r, eX, bP, eY, eZ, e0, c, e1, bQ int32
	var e2, e3, e4, e5, bR, bS, s, e6, e7, e8, bT, bU, bV, Z, a3, e9 int32
	var fa, fb, bW, bX, fc, fd, e, bY, bZ, b0, b1, fe, ff, aa, b2, a4 int32
	var b3, b4, b5, b6, b7, fg, b8, fh, b9, fi, fj, fk, fl, ca, fm, cb int32
	var fn, cc, fo, fp, fq, fr, cd, ce, fs, a5, ft, G, cf, cg, fu, fv int32
	var fw, ch, f, fx, fy, fz, fA, ci, cj, ck, cl, fB, ab, fC, cm, fD int32
	var fE, k, fF, cn, fG, co, fH, fI, cp, cq, cr, fJ, cs, fK, fL, l int32
	var fM, ct, fN, cu, fO, fP, cv, cw, cx, cy, cz, fQ, a6, fR, H, cA int32
	var cB, fS, fT, fU, cC, h, fV, cD, fW, cE, fX, fY, g, cF, cG, cH int32
	var fZ, cI, f0, cJ, f1, f2, y, f3, f4, a7, a8, cK, cL, cM, cN, I int32
	var z, cO, cP, ac, cQ, cR, cS, cT, cU, cV, cW, cX, cY, f5, cZ, f6 int32
	var c0, f7, f8, i, f9, c1, ga, c2, gb, gc, A, c3, c4, c5, gd, ge int32
	var ad, c6, c7, c8, c9, da, db, dc, gf, dd, gg, de, gh, gi, n, df int32
	var dg, gj, dh, gk, di, gl, gm, t, gn, dj, gp, dk, gq, gr, B, gs int32
	var gt, ae, dl, dm, dn, do, dp, dq, dr, ds, dt, du, gu, dv, gv, gw int32
	var o, gx, dw, gy, dx, gz, gA, C, dy, dz, gB, gC, gD, af, dA, dB int32
	var dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, ag, ah, J, ai, aj int32
	var dN, dO, K, L, N, O, dP, dQ, P, Q, R, ak, al, am, dR, dS int32
	var S, T, U, V, dT, dU, W, X, dV, dW, d, dX, D, an, dY, dZ int32
	var ao, d0, d1, ap, d2, d3, aq, d4, d5, ar, d6, d7, as, d8, d9, at int32
	var ea, eb, au, ec, ed, av, aw, gE, gF, gG, ax, ee, ef, ay, eg, eh int32
	var az, ei, ej, aA, ek, el, aB, em, en, aC, eo, ep, aD, eq, er, aE int32
	var es, et, eu, Y int32
	var aF, gH, gI, gJ, gK int64
	_, _, _ = eT, eW, gG
	ev = m.G0
	b = ev - 144
	m.G0 = b
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aF
	E = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ew
	gH = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gK
	if l3 == 0 {
		goto B
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aG < 0 {
		goto h
	}
	if aG == 0 {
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
		goto H
	case 6:
		goto I
	case 7:
		goto J
	case 8:
		goto au
	default:
	}
av:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 30796
	eT = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto aw
	}
	bN = F + 6360
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bN
	if l2 < 4 {
		goto ay
	}
	bO = 8
az:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bO
	eU = m.G10
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_Format(m, eV, F+124823, b)
	a = m.M
d:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ay == 0 {
		goto i
	}
	eg = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eg {
		goto i
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eh
	if eh != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
i:
	az = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if az == 0 {
		goto j
	}
	ei = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ei {
		goto j
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ej
	if ej != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
j:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aA == 0 {
		goto k
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ek {
		goto k
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = el
	if el != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aB == 0 {
		goto l
	}
	em = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < em {
		goto l
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = en
	if en != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
l:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aC == 0 {
		goto m
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eo {
		goto m
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ep
	if ep != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
m:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aD == 0 {
		goto n
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eq {
		goto n
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = er
	if er != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
n:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aE == 0 {
		goto o
	}
	es = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < es {
		goto o
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = et
	if et != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
o:
	eu = m.G1
	Fn11032(m, eu+100333, 944, eu+933)
	a = m.M
	Y = 0
e:
	m.G0 = b + 144
	return Y
h:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ax == 0 {
		goto d
	}
	ee = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ee {
		goto d
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ef
	if ef != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aw + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aw + 30796
	gE = m.G10
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = m.Env.PyErr_Format(m, gF, aw+124823, b+32)
	a = m.M
	goto h
b:
	eX = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[113])))
	eY = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(e1)+76))
	if bQ == 0 {
		goto aA
	}
	e2 = m.G5
	e3 = m.T0[bQ].(func(*base.Module, int32, int32, int32) int32)(m, c, bP, e2)
	a = m.M
	bR = e3
aB:
	bS = 0
	if bS <= bR {
		goto aC
	}
	d = 946
a:
	dX = m.G1
	Fn11032(m, dX+100333, d, dX+933)
	a = m.M
	D = bS
K:
	an = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if an == 0 {
		goto p
	}
	dY = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dY {
		goto p
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dZ
	if dZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
p:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ao == 0 {
		goto q
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < d0 {
		goto q
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = d1
	if d1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
q:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ap == 0 {
		goto r
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < d2 {
		goto r
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = d3
	if d3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
r:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aq == 0 {
		goto s
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < d4 {
		goto s
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = d5
	if d5 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
s:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ar == 0 {
		goto t
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < d6 {
		goto t
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = d7
	if d7 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
t:
	as = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if as == 0 {
		goto u
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < d8 {
		goto u
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = d9
	if d9 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
u:
	at = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if at == 0 {
		goto v
	}
	ea = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ea {
		goto v
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eb
	if eb != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
v:
	au = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if au == 0 {
		Y = D
		goto e
	}
	ec = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ec {
		Y = D
		goto e
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ed
	if ed != 0 {
		Y = D
		goto e
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	Y = D
	goto e
B:
	switch l2 + -4 {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto N
	case 3:
		goto O
	case 4:
		goto aD
	default:
		goto av
	}
C:
	ex = m.G1
	ey = Fn11199(m, l3, l1+l2<<2, b+64, b+112, l2, aG, ex+104311)
	a = m.M
	if ey < 0 {
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bh != 0 {
		u = bh
		goto aE
	}
	ez = m.G5
	bi = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < bi {
		goto aF
	}
	eA = m.G5
	*(*int32)(unsafe.Add(a, uint32(eA))) = bi + 1
aF:
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bj
	u = bj
aE:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bk != 0 {
		v = bk
		goto aG
	}
	eB = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < bl {
		goto aH
	}
	eC = m.G5
	*(*int32)(unsafe.Add(a, uint32(eC))) = bl + 1
aH:
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bm
	v = bm
aG:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bn != 0 {
		w = bn
		goto aI
	}
	eD = m.G5
	bo = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < bo {
		goto aJ
	}
	eE = m.G5
	*(*int32)(unsafe.Add(a, uint32(eE))) = bo + 1
aJ:
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bp
	w = bp
aI:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bq != 0 {
		x = bq
		goto aK
	}
	eF = m.G5
	br = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < br {
		goto aL
	}
	eG = m.G5
	*(*int32)(unsafe.Add(a, uint32(eG))) = br + 1
aL:
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bs
	x = bs
aK:
	if 3 < uint32(l2) {
		p = v
		q = w
		j = u
		r = x
		goto b
	}
	eH = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if eH != 0 {
		goto aM
	}
	av = l2
	goto f
D:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bg {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bg + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aO
	goto C
E:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bf {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bf + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aN
	goto D
F:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	be = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < be {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = be + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aM
	goto E
G:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bd {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bd + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aL
	goto F
H:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bc {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bc + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aK
	goto G
I:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bb {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bb + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aJ
	goto H
J:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ba {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = ba + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aI
	goto I
au:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	a9 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < a9 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = a9 + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aH
	goto J
aM:
	aP = l2 + 1
	if aP == 4 {
		p = v
		q = w
		j = u
		r = x
		goto b
	}
	eI = *(*int32)(unsafe.Add(a, uint32(b+112+aP<<2)))
	if eI == 0 {
		av = aP
		goto f
	}
	aQ = l2 + 2
	if aQ == 4 {
		p = v
		q = w
		j = u
		r = x
		goto b
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(b+112+aQ<<2)))
	if eJ == 0 {
		av = aQ
		goto f
	}
	aR = l2 + 3
	if aR == 4 {
		p = v
		q = w
		j = u
		r = x
		goto b
	}
	eK = *(*int32)(unsafe.Add(a, uint32(b+112+aR<<2)))
	if eK == 0 {
		av = aR
		goto f
	}
	p = v
	q = w
	j = u
	r = x
	goto b
L:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bx {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bx + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	by = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < by {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = by + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bz {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bz + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bA {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bA + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aZ
	bB = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bB != 0 {
		a0 = bB
		goto aZ
	}
	eL = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < bC {
		goto a0
	}
	eM = m.G5
	*(*int32)(unsafe.Add(a, uint32(eM))) = bC + 1
a0:
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bD
	a0 = bD
aZ:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bE != 0 {
		a1 = bE
		goto a1
	}
	eN = m.G5
	bF = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < bF {
		goto a2
	}
	eO = m.G5
	*(*int32)(unsafe.Add(a, uint32(eO))) = bF + 1
a2:
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bG
	a1 = bG
a1:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bH != 0 {
		a2 = bH
		goto a3
	}
	eP = m.G5
	bI = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < bI {
		goto a4
	}
	eQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(eQ))) = bI + 1
a4:
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bJ
	a2 = bJ
a3:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bK != 0 {
		p = a1
		q = a2
		j = a0
		r = bK
		goto b
	}
	eR = m.G5
	bL = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < bL {
		goto a5
	}
	eS = m.G5
	*(*int32)(unsafe.Add(a, uint32(eS))) = bL + 1
a5:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bM
	p = a1
	q = a2
	j = a0
	r = bM
	goto b
M:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bw {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bw + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aV
	goto L
N:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bv = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bv {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bv + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aU
	goto M
O:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bu {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bu + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aT
	goto N
aD:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bt = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bt {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bt + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aS
	goto O
aw:
	bN = F + 7330
	goto ax
ay:
	bO = 4
	goto az
aA:
	e4 = m.G5
	e5 = m.Env.PyObject_SetAttr(m, c, bP, e4)
	a = m.M
	bR = e5
	goto aB
aC:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s == 0 {
		e6 = m.G1
		e7 = m.G6
		e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
		m.Env.PyErr_SetString(m, e8, e6+55529)
		a = m.M
		d = 947
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bT {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bT + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bU = b + 68
	bV = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[114])))
	a3 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[115])))
	if a3 != e9 {
		goto bb
	}
	bW = 24
bc:
	bX = *(*int32)(unsafe.Add(a, uint32(Z+bW)))
	if bX == 0 {
		goto P
	}
	fc = m.T0[bX].(func(*base.Module, int32, int32, int32, int32) int32)(m, Z, bU, -2147483646, 0)
	a = m.M
	e = fc
bd:
	bY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bY {
		goto Q
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bZ
	if bZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Q:
	b0 = 947
	if e == 0 {
		d = b0
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b1 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b1 + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eY
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eZ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e0
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	aa = m.Env.PyObject_VectorcallMethod(m, ff, b+64, int32(-2147483641), int32(0))
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b2 {
		goto w
	}
	a4 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		b4 = a4
		goto bf
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b3 {
		goto w
	}
	b4 = b3
bf:
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b5
	if b5 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	if aa == 0 {
		d = b0
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b6 {
		goto R
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b7
	if b7 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
R:
	fg = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[117])))
	fh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(fh)+76))
	if b9 == 0 {
		goto bg
	}
	fi = m.G30
	fj = m.T0[b9].(func(*base.Module, int32, int32, int32) int32)(m, c, b8, fi)
	a = m.M
	ca = fj
bh:
	if 0 <= ca {
		goto bi
	}
	d = 948
	goto a
P:
	fd = m.Env.PyObject_VectorcallDict(m, Z, bU, int32(-2147483646), int32(0))
	a = m.M
	e = fd
	goto bd
bb:
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+85)))
	if fa&8 == 0 {
		goto P
	}
	fb = *(*int32)(unsafe.Add(a, uint32(a3)+28))
	bW = fb
	goto bc
bg:
	fk = m.G30
	fl = m.Env.PyObject_SetAttr(m, c, b8, fk)
	a = m.M
	ca = fl
	goto bh
bi:
	fm = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[118])))
	fn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(fn)+76))
	if cc == 0 {
		goto bj
	}
	fo = m.G5
	fp = m.T0[cc].(func(*base.Module, int32, int32, int32) int32)(m, c, cb, fo)
	a = m.M
	cd = fp
bk:
	if 0 <= cd {
		goto bl
	}
	d = 949
	goto a
bj:
	fq = m.G5
	fr = m.Env.PyObject_SetAttr(m, c, cb, fq)
	a = m.M
	cd = fr
	goto bk
bl:
	ce = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[94])))
	a5 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[119])))
	ft = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, fs, a5, ft)
	a = m.M
	if G == 0 {
		goto bm
	}
	cf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cf {
		f = G
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cf + 1
	f = G
S:
	fx = m.G31
	if f == fx {
		goto T
	}
	fy = m.G30
	if f == fy {
		goto T
	}
	fz = m.G5
	if f != fz {
		goto bn
	}
T:
	fA = m.G31
	cj = base.B2i32(f == fA)
bo:
	ck = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ck {
		goto U
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cl
	if cl != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
U:
	fB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(fB)+72))
	if cj == 0 {
		goto bp
	}
	fC = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[120])))
	if ab == 0 {
		goto bq
	}
	fD = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, c, cm)
	a = m.M
	k = fD
br:
	if k != 0 {
		goto bs
	}
	d = 951
	goto a
bm:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto V
	}
	fu = m.G11
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = m.Env.PyErr_GivenExceptionMatches(m, cg, fv)
	a = m.M
	if fw != 0 {
		goto bt
	}
	d = 950
	goto a
V:
	ch = Fn11053(m, a5)
	a = m.M
	if ch != 0 {
		f = ch
		goto S
	}
	d = 950
	goto a
bt:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
x:
	dV = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dV {
		d = W
		goto a
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dW
	if dW != 0 {
		d = W
		goto a
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	d = W
	goto a
bn:
	ci = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= ci {
		cj = ci
		goto bo
	}
	W = 950
	X = f
	goto x
c:
	cz = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[94])))
	a6 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[121])))
	fR = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, fQ, a6, fR)
	a = m.M
	if H == 0 {
		goto bu
	}
	cA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cA {
		h = H
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = cA + 1
	h = H
W:
	fV = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[122])))
	fW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(fW)+72))
	if cE == 0 {
		goto bv
	}
	fX = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, h, cD)
	a = m.M
	g = fX
bw:
	if g != 0 {
		goto bx
	}
	cF = 0
	dJ = 957
	dK = h
	dL = cF
	dM = cF
by:
	ag = 0
	ah = dJ
	J = dK
	ai = dL
	aj = dM
X:
	dN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dN {
		goto Y
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dO
	if dO != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Y:
	if ai == 0 {
		P = ag
		Q = ah
		R = aj
		goto y
	}
	K = ag
	L = ah
	N = ai
	O = aj
Z:
	dP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dP {
		P = K
		Q = L
		R = O
		goto y
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dQ
	if dQ != 0 {
		P = K
		Q = L
		R = O
		goto y
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	P = K
	Q = L
	R = O
y:
	if R == 0 {
		S = P
		T = Q
		goto z
	}
	ak = P
	al = Q
	am = R
bz:
	dR = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dR {
		S = ak
		T = al
		goto z
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dS
	if dS != 0 {
		S = ak
		T = al
		goto z
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	S = ak
	T = al
z:
	if S == 0 {
		d = T
		goto a
	}
	U = S
	V = T
aa:
	dT = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dT {
		d = V
		goto a
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dU
	if dU != 0 {
		d = V
		goto a
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	d = V
	goto a
ab:
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
	goto c
bp:
	fJ = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[123])))
	if ab == 0 {
		goto bA
	}
	fK = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, c, cs)
	a = m.M
	l = fK
bB:
	if l != 0 {
		goto bC
	}
	d = 953
	goto a
bq:
	fE = m.Env.PyObject_GetAttr(m, c, cm)
	a = m.M
	k = fE
	goto br
bs:
	fF = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[124])))
	fG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	co = *(*int32)(unsafe.Add(a, uint32(fG)+76))
	if co == 0 {
		goto bD
	}
	fH = m.T0[co].(func(*base.Module, int32, int32, int32) int32)(m, c, cn, k)
	a = m.M
	cp = fH
bE:
	if 0 <= cp {
		goto bF
	}
	W = 951
	X = k
	goto x
bD:
	fI = m.Env.PyObject_SetAttr(m, c, cn, k)
	a = m.M
	cp = fI
	goto bE
bF:
	cq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cq {
		goto c
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cr
	if cr == 0 {
		cy = k
		goto ab
	}
	goto c
bA:
	fL = m.Env.PyObject_GetAttr(m, c, cs)
	a = m.M
	l = fL
	goto bB
bC:
	fM = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[124])))
	fN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(fN)+76))
	if cu == 0 {
		goto bG
	}
	fO = m.T0[cu].(func(*base.Module, int32, int32, int32) int32)(m, c, ct, l)
	a = m.M
	cv = fO
bH:
	if 0 <= cv {
		goto bI
	}
	W = 953
	X = l
	goto x
bG:
	fP = m.Env.PyObject_SetAttr(m, c, ct, l)
	a = m.M
	cv = fP
	goto bH
bI:
	cw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cw {
		goto c
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cx
	if cx != 0 {
		goto c
	}
	cy = l
	goto ab
bu:
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB == 0 {
		goto ac
	}
	fS = m.G11
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_GivenExceptionMatches(m, cB, fT)
	a = m.M
	if fU != 0 {
		goto bJ
	}
	d = 957
	goto a
ac:
	cC = Fn11053(m, a6)
	a = m.M
	if cC != 0 {
		h = cC
		goto W
	}
	d = 957
	goto a
bJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ac
bv:
	fY = m.Env.PyObject_GetAttr(m, h, cD)
	a = m.M
	g = fY
	goto bw
bx:
	cG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cG {
		goto ad
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cH
	if cH != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ad:
	fZ = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[125])))
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(f0)+72))
	if cJ == 0 {
		goto bK
	}
	f1 = m.T0[cJ].(func(*base.Module, int32, int32) int32)(m, c, cI)
	a = m.M
	y = f1
bL:
	if y != 0 {
		goto bM
	}
	U = g
	V = 957
	goto aa
bK:
	f2 = m.Env.PyObject_GetAttr(m, c, cI)
	a = m.M
	y = f2
	goto bL
bM:
	f3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f4 = m.G43
	if f3 == f4 {
		goto bN
	}
	I = g
	z = 0
	cO = b + 68
	cP = -2147483647
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	ac = Fn11037(m, I, cO, cP)
	a = m.M
	if z == 0 {
		goto A
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cQ {
		goto A
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cR
	if cR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	cS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cS {
		goto ae
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cT
	if cT != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ae:
	cU = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cU {
		goto af
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cV
	if cV != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
af:
	if ac != 0 {
		goto bP
	}
	d = 957
	goto a
bN:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cK {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cK + 1
bQ:
	cL = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cL {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = cL + 1
bR:
	cM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cM {
		goto ag
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cN
	if cN != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ag:
	I = a7
	z = a8
	cO = b + 64
	cP = 2
	goto bO
bP:
	cW = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cW {
		goto ah
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cX
	if cX != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ah:
	cY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cY {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cY + 1
bS:
	f5 = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[126])))
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(f6)+72))
	if c0 == 0 {
		goto bT
	}
	f7 = m.T0[c0].(func(*base.Module, int32, int32) int32)(m, c, cZ)
	a = m.M
	i = f7
bU:
	if i != 0 {
		goto bV
	}
	U = c
	V = 959
	goto aa
bT:
	f8 = m.Env.PyObject_GetAttr(m, c, cZ)
	a = m.M
	i = f8
	goto bU
bV:
	f9 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[127])))
	ga = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(ga)+72))
	if c2 == 0 {
		goto bW
	}
	gb = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, i, c1)
	a = m.M
	A = gb
bX:
	if A != 0 {
		goto bY
	}
	c3 = 0
	ag = c
	ah = 959
	J = i
	ai = c3
	aj = c3
	goto X
bW:
	gc = m.Env.PyObject_GetAttr(m, i, c1)
	a = m.M
	A = gc
	goto bX
bY:
	c4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c4 {
		goto ai
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c5
	if c5 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[128])))
	ad = m.Env.PyObject_VectorcallMethod(m, ge, b+64, int32(-2147483645), int32(0))
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c6 {
		goto aj
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c7
	if c7 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aj:
	c8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c8 {
		goto ak
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c9
	if c9 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ak:
	if ad == 0 {
		d = 959
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < da {
		goto al
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = db
	if db != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
al:
	dc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dc {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dc + 1
bZ:
	gf = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[129])))
	gg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	de = *(*int32)(unsafe.Add(a, uint32(gg)+72))
	if de == 0 {
		goto b0
	}
	gh = m.T0[de].(func(*base.Module, int32, int32) int32)(m, c, dd)
	a = m.M
	n = gh
b1:
	df = 0
	dg = 961
	if n != 0 {
		goto b2
	}
	K = 0
	L = dg
	N = c
	O = df
	goto Z
b0:
	gi = m.Env.PyObject_GetAttr(m, c, dd)
	a = m.M
	n = gi
	goto b1
b2:
	gj = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[130])))
	gk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	di = *(*int32)(unsafe.Add(a, uint32(gk)+72))
	if di == 0 {
		goto b3
	}
	gl = m.T0[di].(func(*base.Module, int32, int32) int32)(m, c, dh)
	a = m.M
	t = gl
b4:
	if t != 0 {
		goto b5
	}
	K = n
	L = dg
	N = c
	O = df
	goto Z
b3:
	gm = m.Env.PyObject_GetAttr(m, c, dh)
	a = m.M
	t = gm
	goto b4
b5:
	gn = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[131])))
	gp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(gp)+72))
	if dk == 0 {
		goto b6
	}
	gq = m.T0[dk].(func(*base.Module, int32, int32) int32)(m, c, dj)
	a = m.M
	B = gq
b7:
	if B != 0 {
		goto b8
	}
	ag = n
	ah = 961
	J = t
	ai = c
	aj = 0
	goto X
b6:
	gr = m.Env.PyObject_GetAttr(m, c, dj)
	a = m.M
	B = gr
	goto b7
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ae = m.Env.PyObject_VectorcallMethod(m, gt, b+64, int32(-2147483644), int32(0))
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dl {
		goto am
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dm
	if dm != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
am:
	dn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dn {
		goto an
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = do
	if do != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
an:
	dp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dp {
		goto ao
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dq
	if dq != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ao:
	dr = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dr {
		goto ap
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ds
	if ds != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ap:
	if ae == 0 {
		d = 961
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dt {
		goto aq
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = du
	if du != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aq:
	gu = m.G5
	if j == gu {
		goto g
	}
	dv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dv {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dv + 1
b9:
	gv = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[132])))
	o = Fn11036(m, gw)
	a = m.M
	if o != 0 {
		goto ca
	}
	ak = 0
	al = 964
	am = c
	goto bz
g:
	dG = m.G5
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < dH {
		D = dG
		goto K
	}
	dI = m.G5
	*(*int32)(unsafe.Add(a, uint32(dI))) = dH + 1
	D = dI
	goto K
ca:
	gx = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[133])))
	gy = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(gy)+72))
	if dx == 0 {
		goto cb
	}
	gz = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, o, dw)
	a = m.M
	C = gz
cc:
	if C != 0 {
		goto cd
	}
	dJ = 964
	dK = o
	dL = 0
	dM = c
	goto by
cb:
	gA = m.Env.PyObject_GetAttr(m, o, dw)
	a = m.M
	C = gA
	goto cc
cd:
	dy = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dy {
		goto ar
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dz
	if dz != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ar:
	gB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gB
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	gC = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	af = m.Env.PyObject_VectorcallMethod(m, gD, b+64, int32(-2147483644), int32(0))
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dA {
		goto as
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dB
	if dB != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
as:
	dC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dC {
		goto at
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dD
	if dD != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
at:
	if af == 0 {
		d = 964
		goto a
	}
	dE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dE {
		goto g
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dF
	if dF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto g
}
func Fn12157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eW, b, bh, eX, aI, aJ, bi, aK, bj, aL, eY, eZ, bk, e0, bl, e1 int32
	var bm, aM, e2, ae, e3, e4, e5, af, bn, bo, ag, bp, aN, aO, bq, e6 int32
	var br, e7, bs, g, c, aP, aQ, bt, bu, bv, e8, aR, bw, e9, fa, n int32
	var bx, by, A, fb, bz, bA, bB, fc, fd, fe, ah, bC, bD, bE, ff, fg int32
	var fh, fi, bF, bG, bH, bI, fj, fk, u, fl, bJ, fm, bK, fn, fo, i int32
	var bL, bM, fp, aS, bN, ai, fq, fr, fs, bO, o, ft, aT, aU, aj, fu int32
	var fv, fw, bP, v, bQ, fx, fy, bR, fz, fA, bS, bT, bU, bV, bW, P int32
	var bX, bY, bZ, b0, fB, fC, aV, aW, b1, b2, b3, b4, aX, Q, b5, b6 int32
	var R, b7, b8, b9, ca, ak, aY, cb, cc, fD, cd, fE, ce, fF, fG, l int32
	var fH, fI, fJ, fK, cf, cg, ch, ci, cj, fL, aZ, fM, S, ck, cl, fN int32
	var fO, fP, cm, q, fQ, cn, fR, co, fS, fT, w, cp, cq, cr, cs, ct int32
	var cu, cv, fU, fV, al, cw, cx, cy, cz, T, fW, cA, fX, cB, fY, fZ int32
	var f0, f1, cC, h, f2, cD, f3, cE, f4, f5, f6, f7, cF, cG, f8, a0 int32
	var f9, U, cH, cI, ga, gb, gc, cJ, j, gd, cK, ge, cL, gf, gg, B int32
	var gh, gi, a1, a2, cM, cN, cO, cP, V, C, cQ, cR, cS, am, cT, cU int32
	var cV, cW, cX, cY, cZ, c0, c1, gj, gk, an, c2, c3, c4, c5, c6, gl int32
	var a3, gm, W, c7, c8, gn, gp, gq, c9, D, da, r, a4, gr, db, dc int32
	var a5, dd, X, de, a6, df, dg, dh, di, s, t, a7, dj, gs, a8, gt int32
	var Y, dk, dl, gu, gv, gw, dm, p, gx, dn, gy, do, gz, gA, E, gB int32
	var gC, a9, ba, dp, dq, dr, ds, Z, F, dt, du, dv, ao, dw, dx, dy int32
	var dz, dA, dB, dC, dD, gD, dE, gE, dF, dG, dH, ap, dI, dJ, dK, dL int32
	var dM, dN, G, aq, ar, gF, gG, as, dO, dP, dQ, dR, dS, dT, bb, gH int32
	var dU, dV, at, dW, dX, dY, dZ, d0, d1, au, d2, d3, d4, av, d5, d6 int32
	var d7, aw, d8, d9, ax, ay, az, aA, aB, aC, ea, eb, k, gI, ec, gJ int32
	var ed, gK, gL, H, gM, gN, bc, bd, ee, ef, eg, eh, aa, I, ei, ej int32
	var ek, aD, el, em, en, eo, ep, eq, er, es, gO, et, gP, eu, ev, ew int32
	var ex, be, ey, ez, eA, eB, eC, eD, eE, ab, ac, J, eF, eG, K, L int32
	var N, eH, eI, x, y, eJ, eK, eL, eM, eN, e, d, f, eO, gQ, bf int32
	var bg, aE, aF, eP, z, O, eQ, eR, aG, eS, eT, aH, eU, eV, ad int32
	var gR int64
	_, _, _, _ = e5, fb, fe, gG
	eW = m.G0
	b = eW - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bh = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eX
	gR = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gR
	if l3 == 0 {
		goto G
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aI < 0 {
		goto j
	}
	if aI == 0 {
		goto G
	}
	switch l2 {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto aE
	default:
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 44659
	fb = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aG
	}
	bz = A + 6360
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bz
	if l2 < 1 {
		goto aI
	}
	bA = 2
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bA
	if l2 < 1 {
		goto aK
	}
	bB = A + 30796
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bB
	fc = m.G10
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_Format(m, fd, A+124823, b)
	a = m.M
b:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ah == 0 {
		goto k
	}
	bC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bC {
		goto k
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bD
	if bD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
k:
	bE = m.G1
	Fn11952(m, bE+44640, 275, bE+1743)
	a = m.M
	ad = 0
c:
	m.G0 = b + 112
	return ad
d:
	eQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eQ {
		goto J
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eR
	if eR != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
J:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aG == 0 {
		goto l
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eS {
		goto l
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eT
	if eT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
l:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aH == 0 {
		ad = z
		goto c
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eU {
		ad = z
		goto c
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eV
	if eV != 0 {
		ad = z
		goto c
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	ad = z
	goto c
K:
	if 1073741823 < bf {
		z = aE
		O = aF
		goto d
	}
	eP = bf + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = eP
	if eP != 0 {
		z = aE
		O = aF
		goto d
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	z = aE
	O = aF
	goto d
a:
	eO = m.G1
	Fn11952(m, eO+44640, e, eO+1743)
	a = m.M
	gQ = *(*int32)(unsafe.Add(a, uint32(d)))
	bf = gQ
	bg = d
	aE = 0
	aF = f
	goto K
aM:
	ff = m.G31
	if n == ff {
		goto L
	}
	fg = m.G30
	if n == fg {
		goto L
	}
	fh = m.G5
	if n != fh {
		goto aN
	}
L:
	fi = m.G31
	bG = base.B2i32(n == fi)
aO:
	bH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bH {
		goto M
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bI
	if bI != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	if bG == 0 {
		goto aP
	}
	fj = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[143])))
	u = Fn11939(m, fk)
	a = m.M
	if u != 0 {
		goto aQ
	}
	e = 277
	d = c
	f = g
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		bu = aQ
		goto aR
	}
	bt = aQ + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bt
	bu = bt
aR:
	bv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bv {
		aR = bu
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bv + 1
	e8 = *(*int32)(unsafe.Add(a, uint32(c)))
	aR = e8
aS:
	if 1073741823 < aR {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aR + 1
aT:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bw
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	n = m.Env.PyObject_VectorcallMethod(m, fa, b+96, int32(-2147483647), bw)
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
	if n != 0 {
		goto aM
	}
	e = 276
	d = c
	f = g
	goto a
G:
	switch l2 + -1 {
	case 0:
		aN = 0
		goto O
	case 1:
		goto aU
	default:
		goto aF
	}
j:
	af = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if af == 0 {
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bn {
		goto b
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bo
	if bo != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto b
H:
	aL = 0
	eY = m.G1
	eZ = Fn12121(m, l3, l1+l2<<2, b+96, aL, b+64, l2, aI, eY+44659, aL)
	a = m.M
	if eZ < aL {
		goto j
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bk != 0 {
		aM = bk
		goto aV
	}
	e0 = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < bl {
		goto aW
	}
	e1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e1))) = bl + 1
aW:
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bm
	aM = bm
aV:
	if l2 != 0 {
		g = aM
		goto e
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if e2 != 0 {
		g = aM
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae + 44659
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ae + 125401
	e3 = m.G10
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = m.Env.PyErr_Format(m, e4, ae+124823, b+32)
	a = m.M
	goto j
I:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bj {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bj + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	goto H
aE:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bi {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bi + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	goto I
O:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bq {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bq + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	if aN != 0 {
		g = aN
		goto e
	}
	e6 = m.G5
	br = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < br {
		goto a0
	}
	e7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e7))) = br + 1
a0:
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bs
	g = bs
	goto e
aU:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bp {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bp + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	aN = ag
	goto O
aG:
	bz = A + 7330
	goto aH
aI:
	bA = 1
	goto aJ
aK:
	bB = A + 125401
	goto aL
P:
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
	e = eL
	d = c
	f = eN
	goto a
f:
	if y == 0 {
		e = x
		d = c
		f = g
		goto a
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eJ {
		e = x
		d = c
		f = g
		goto a
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eK
	if eK != 0 {
		e = x
		d = c
		f = g
		goto a
	}
	eL = x
	eM = y
	eN = g
	goto P
g:
	eH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eH {
		x = K
		y = L
		goto f
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eI
	if eI != 0 {
		x = K
		y = L
		goto f
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	x = K
	y = L
	goto f
h:
	eF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eF {
		goto Q
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eG
	if eG != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Q:
	if i == 0 {
		x = ab
		y = ac
		goto f
	}
	K = ab
	L = ac
	N = i
	goto g
R:
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
	e = eC
	d = c
	f = eE
	goto a
m:
	gI = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[141])))
	gJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(gJ)+72))
	if ed == 0 {
		goto a2
	}
	gK = m.T0[ed].(func(*base.Module, int32, int32) int32)(m, c, ec)
	a = m.M
	H = gK
a3:
	if H == 0 {
		goto a4
	}
	gM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gN = m.G43
	if gM == gN {
		goto a5
	}
	aa = k
	I = 0
	ei = b + 100
	ej = -2147483646
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	ek = 0
	aD = Fn11940(m, aa, ei, ej, ek)
	a = m.M
	if I == ek {
		goto n
	}
	el = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < el {
		goto n
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = em
	if em != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	en = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < en {
		goto S
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eo
	if eo != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
S:
	ep = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ep {
		goto T
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eq
	if eq != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
T:
	if aD != 0 {
		goto a7
	}
	e = 289
	d = c
	f = h
	goto a
U:
	ea = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ea {
		e = aA
		d = c
		f = aC
		goto a
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eb
	if eb == 0 {
		eC = aA
		eD = aB
		eE = aC
		goto R
	}
	e = aA
	d = c
	f = aC
	goto a
o:
	if ay == 0 {
		e = ax
		d = c
		f = az
		goto a
	}
	aA = ax
	aB = ay
	aC = az
	goto U
aN:
	bF = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= bF {
		bG = bF
		goto aO
	}
	ax = 276
	ay = n
	az = g
	goto o
aP:
	fD = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[137])))
	fE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(fE)+72))
	if ce == 0 {
		goto a8
	}
	fF = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, c, cd)
	a = m.M
	l = fF
a9:
	if l != 0 {
		goto ba
	}
	e = 279
	d = c
	f = g
	goto a
aQ:
	fl = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[144])))
	fm = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(fm)+72))
	if bK == 0 {
		goto bb
	}
	fn = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, u, bJ)
	a = m.M
	i = fn
bc:
	if i != 0 {
		goto bd
	}
	ab = 277
	ac = 0
	J = u
	goto h
bb:
	fo = m.Env.PyObject_GetAttr(m, u, bJ)
	a = m.M
	i = fo
	goto bc
bd:
	bL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bL {
		goto V
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bM
	if bM != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
V:
	fp = m.G1
	aS = 0
	bN = 278
	ai = m.Env.PyObject_Repr(m, c)
	a = m.M
	if ai == aS {
		K = bN
		L = aS
		N = i
		goto g
	}
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[145])))
	fr = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	fs = m.G17
	if fr == fs {
		o = ai
		goto be
	}
	bO = Fn12131(m, ai, fq)
	a = m.M
	if bO == 0 {
		K = bN
		L = aS
		N = i
		goto g
	}
	o = bO
be:
	ft = m.G1
	aT = 0
	aU = 278
	aj = m.Env.PyObject_Repr(m, g)
	a = m.M
	if aj == aT {
		ab = aU
		ac = aT
		J = o
		goto h
	}
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[145])))
	fv = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	fw = m.G17
	if fv == fw {
		v = aj
		goto bf
	}
	bP = Fn12131(m, aj, fu)
	a = m.M
	if bP == 0 {
		ab = aU
		ac = aT
		J = o
		goto h
	}
	v = bP
bf:
	bQ = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fy
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = o
	bR = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	fz = *(*int32)(unsafe.Add(a, uint32(o)+8))
	fA = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bT = 25
	bU = 31
	bV = 2
	bW = 7
	P = Fn12158(m, b+96, 4, fz+fA+26, bS<<(uint(bT)%32)>>(uint(bU)%32)+int32(uint32(bS)>>(uint(bV)%32))&bW|(bR<<(uint(bT)%32)>>(uint(bU)%32)+int32(uint32(bR)>>(uint(bV)%32))&bW))
	a = m.M
	if P == 0 {
		ab = aU
		ac = v
		J = o
		goto h
	}
	bX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bX {
		goto W
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bY
	if bY != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
W:
	bZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bZ {
		goto X
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b0
	if b0 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
X:
	fB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fC = m.G43
	if fB == fC {
		goto bg
	}
	aX = 0
	Q = i
	b5 = b + 80
	b6 = -2147483647
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = P
	R = Fn11940(m, Q, b5, b6, 0)
	a = m.M
	Fn11915(m, aX)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b7 {
		goto Y
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b8
	if b8 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
Y:
	b9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b9 {
		goto Z
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ca
	if ca != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Z:
	ak = 277
	if R == 0 {
		e = ak
		d = c
		f = g
		goto a
	}
	aY = 0
	Fn11986(m, R, aY, aY, aY)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cb {
		e = ak
		d = c
		f = g
		goto a
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cc
	if cc != 0 {
		e = ak
		d = c
		f = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	e = ak
	d = c
	f = g
	goto a
bg:
	aV = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < b1 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = b1 + 1
bi:
	b2 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < b2 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = b2 + 1
bj:
	b3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b3 {
		goto aa
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b4
	if b4 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aa:
	aX = aW
	Q = aV
	b5 = b + 76
	b6 = 2
	goto bh
a8:
	fG = m.Env.PyObject_GetAttr(m, c, cd)
	a = m.M
	l = fG
	goto a9
ba:
	fH = m.G31
	if l == fH {
		goto ab
	}
	fI = m.G30
	if l == fI {
		goto ab
	}
	fJ = m.G5
	if l != fJ {
		goto bk
	}
ab:
	fK = m.G31
	cg = base.B2i32(l == fK)
bl:
	ch = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ch {
		goto ac
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ci
	if ci != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ac:
	if cg == 0 {
		h = g
		goto ad
	}
	cj = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[139])))
	aZ = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[143])))
	fM = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, fL, aZ, fM)
	a = m.M
	if S == 0 {
		goto bm
	}
	ck = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ck {
		q = S
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ck + 1
	q = S
ae:
	fQ = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[148])))
	fR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	co = *(*int32)(unsafe.Add(a, uint32(fR)+72))
	if co == 0 {
		goto bn
	}
	fS = m.T0[co].(func(*base.Module, int32, int32) int32)(m, q, cn)
	a = m.M
	w = fS
bo:
	if w != 0 {
		goto bp
	}
	aA = 280
	aB = q
	aC = g
	goto U
bk:
	cf = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= cf {
		cg = cf
		goto bl
	}
	ax = 279
	ay = l
	az = g
	goto o
p:
	gd = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[141])))
	ge = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(ge)+72))
	if cL == 0 {
		goto bq
	}
	gf = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, c, cK)
	a = m.M
	B = gf
br:
	if B == 0 {
		goto bs
	}
	gh = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gi = m.G43
	if gh == gi {
		goto bt
	}
	V = j
	C = 0
	cQ = b + 100
	cR = -2147483646
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	cS = 0
	am = Fn11940(m, V, cQ, cR, cS)
	a = m.M
	if C == cS {
		goto q
	}
	cT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cT {
		goto q
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cU
	if cU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	cV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cV {
		goto af
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cW
	if cW != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
af:
	cX = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cX {
		goto ag
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cY
	if cY != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ag:
	if am != 0 {
		goto bv
	}
	e = 285
	d = c
	f = h
	goto a
bw:
	e = 282
	d = c
	f = T
	goto a
ad:
	f2 = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[138])))
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(f3)+76))
	if cE == 0 {
		goto bx
	}
	f4 = m.G5
	f5 = m.T0[cE].(func(*base.Module, int32, int32, int32) int32)(m, c, cD, f4)
	a = m.M
	cF = f5
by:
	if 0 <= cF {
		goto bz
	}
	e = 283
	d = c
	f = h
	goto a
bm:
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto ah
	}
	fN = m.G11
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = m.Env.PyErr_GivenExceptionMatches(m, cl, fO)
	a = m.M
	if fP != 0 {
		goto bA
	}
	e = 280
	d = c
	f = g
	goto a
ah:
	cm = Fn11955(m, aZ)
	a = m.M
	if cm != 0 {
		q = cm
		goto ae
	}
	e = 280
	d = c
	f = g
	goto a
bA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
bn:
	fT = m.Env.PyObject_GetAttr(m, q, cn)
	a = m.M
	w = fT
	goto bo
bp:
	cp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cp {
		goto ai
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cq
	if cq != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ai:
	cr = m.Env.PyObject_IsInstance(m, g, w)
	a = m.M
	if cr == -1 {
		K = 280
		L = 0
		N = w
		goto g
	}
	cs = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cs {
		goto aj
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ct
	if ct != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aj:
	if cr == 0 {
		goto bB
	}
	T = g
r:
	fW = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[137])))
	fX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(fX)+76))
	if cB == 0 {
		goto bC
	}
	fY = m.G30
	fZ = m.T0[cB].(func(*base.Module, int32, int32, int32) int32)(m, c, cA, fY)
	a = m.M
	cC = fZ
bD:
	if cC < 0 {
		goto bw
	}
	h = T
	goto ad
bB:
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cu {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cu + 1
bE:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cv
	fU = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	al = m.Env.PyObject_VectorcallMethod(m, fV, b+96, int32(-2147483647), cv)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cw {
		goto ak
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cx
	if cx != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ak:
	if al == 0 {
		e = 281
		d = c
		f = g
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cy {
		T = al
		goto r
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cz
	if cz != 0 {
		T = al
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	T = al
	goto r
bC:
	f0 = m.G30
	f1 = m.Env.PyObject_SetAttr(m, c, cA, f0)
	a = m.M
	cC = f1
	goto bD
bx:
	f6 = m.G5
	f7 = m.Env.PyObject_SetAttr(m, c, cD, f6)
	a = m.M
	cF = f7
	goto by
bz:
	cG = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[139])))
	a0 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[140])))
	f9 = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, f8, a0, f9)
	a = m.M
	if U == 0 {
		goto bF
	}
	cH = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cH {
		j = U
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cH + 1
	j = U
	goto p
bF:
	cI = m.Env.PyErr_Occurred(m)
	a = m.M
	if cI == 0 {
		goto al
	}
	ga = m.G11
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = m.Env.PyErr_GivenExceptionMatches(m, cI, gb)
	a = m.M
	if gc != 0 {
		goto bG
	}
	e = 285
	d = c
	f = h
	goto a
al:
	cJ = Fn11955(m, a0)
	a = m.M
	if cJ != 0 {
		j = cJ
		goto p
	}
	e = 285
	d = c
	f = h
	goto a
bG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto al
bq:
	gg = m.Env.PyObject_GetAttr(m, c, cK)
	a = m.M
	B = gg
	goto br
am:
	Fn12132(m, D, b+92, b+88, b+84)
	a = m.M
	dj = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[139])))
	a8 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[150])))
	gt = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, gs, a8, gt)
	a = m.M
	if Y == 0 {
		goto bH
	}
	dk = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dk {
		p = Y
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = dk + 1
	p = Y
an:
	gx = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[141])))
	gy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	do = *(*int32)(unsafe.Add(a, uint32(gy)+72))
	if do == 0 {
		goto bI
	}
	gz = m.T0[do].(func(*base.Module, int32, int32) int32)(m, c, dn)
	a = m.M
	E = gz
bJ:
	if E == 0 {
		dU = p
		goto ao
	}
	gB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gC = m.G43
	if gB == gC {
		goto bK
	}
	Z = p
	F = 0
	dt = b + 100
	du = -2147483646
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	dv = 0
	ao = Fn11940(m, Z, dt, du, dv)
	a = m.M
	if F == dv {
		goto s
	}
	dw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dw {
		goto s
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dx
	if dx != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
s:
	dy = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dy {
		goto ap
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dz
	if dz != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ap:
	dA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dA {
		goto aq
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dB
	if dB != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aq:
	if ao == 0 {
		goto t
	}
	dC = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dC {
		goto ar
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dD
	if dD != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ar:
	gD = m.G5
	dE = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < dE {
		goto bM
	}
	gE = m.G5
	*(*int32)(unsafe.Add(a, uint32(gE))) = dE + 1
bM:
	dF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dF {
		goto as
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dG
	if dG != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
as:
	dH = *(*int32)(unsafe.Add(a, uint32(D)+92))
	ap = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = a7
	if ap == 0 {
		goto u
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dI {
		goto u
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dJ
	if dJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
u:
	if t == 0 {
		goto v
	}
	dK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dK {
		goto v
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dL
	if dL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
v:
	if s == 0 {
		goto w
	}
	dM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dM {
		goto w
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dN
	if dN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	G = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ar == 0 {
		goto at
	}
	gF = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	if gF == G {
		goto at
	}
	gG = m.Env.PyException_SetTraceback(m, ar, G)
	a = m.M
at:
	as = *(*int32)(unsafe.Add(a, uint32(D)+88))
	*(*int32)(unsafe.Add(a, uint32(D)+88)) = ar
	if as == 0 {
		goto x
	}
	dO = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dO {
		goto x
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dP
	if dP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
x:
	if aq == 0 {
		goto y
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dQ {
		goto y
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dR
	if dR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
y:
	if G == 0 {
		goto z
	}
	dS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dS {
		goto z
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dT
	if dT != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
z:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bb
	gH = m.G5
	e = 287
	d = gH
	f = h
	goto a
i:
	di = 0
	s = di
	t = di
	a7 = a4
	goto am
bs:
	df = *(*int32)(unsafe.Add(a, uint32(j)))
	if df <= 1073741823 {
		goto bN
	}
	e = 285
	d = c
	f = h
	goto a
bt:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cM {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = cM + 1
bO:
	cN = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cN {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = cN + 1
bP:
	cO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cO {
		goto au
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cP
	if cP != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
au:
	V = a1
	C = a2
	cQ = b + 96
	cR = 3
	goto bu
bv:
	cZ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cZ {
		goto av
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c0
	if c0 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
av:
	c1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c1 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c1 + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	gj = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	an = m.Env.PyObject_VectorcallMethod(m, gk, b+96, int32(-2147483646), int32(0))
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c2 {
		goto aw
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c3
	if c3 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aw:
	if an == 0 {
		goto bR
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c4 {
		goto ax
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c5
	if c5 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ax:
	c6 = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[139])))
	a3 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[150])))
	gm = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, gl, a3, gm)
	a = m.M
	if W == 0 {
		goto bS
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < c7 {
		k = W
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = c7 + 1
	k = W
	goto m
bR:
	D = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(D)+92))
	r = *(*int32)(unsafe.Add(a, uint32(da)))
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(da))) = a4
	if r == a4 {
		goto bT
	}
	gr = m.G5
	if r != gr {
		goto bU
	}
bT:
	if r == 0 {
		goto i
	}
	db = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < db {
		goto i
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dc
	if dc != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto i
bS:
	c8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c8 == 0 {
		goto ay
	}
	gn = m.G11
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = m.Env.PyErr_GivenExceptionMatches(m, c8, gp)
	a = m.M
	if gq != 0 {
		goto bV
	}
	e = 289
	d = c
	f = h
	goto a
ay:
	c9 = Fn11955(m, a3)
	a = m.M
	if c9 != 0 {
		k = c9
		goto m
	}
	e = 289
	d = c
	f = h
	goto a
bV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
bU:
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dd {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = dd + 1
bW:
	X = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if X != 0 {
		goto bX
	}
	a6 = 0
az:
	s = a6
	t = a5
	a7 = r
	goto am
bX:
	de = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < de {
		a6 = X
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = de + 1
	a6 = X
	goto az
bN:
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dg
	dh = 285
	if dg != 0 {
		e = dh
		d = c
		f = h
		goto a
	}
	eL = dh
	eM = j
	eN = h
	goto P
ao:
	dV = *(*int32)(unsafe.Add(a, uint32(D)+92))
	at = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = a7
	if at == 0 {
		goto A
	}
	dW = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dW {
		goto A
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dX
	if dX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
A:
	if t == 0 {
		goto B
	}
	dY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dY {
		goto B
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dZ
	if dZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
B:
	if s == 0 {
		goto C
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d0 {
		goto C
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d1
	if d1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	au = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if au == 0 {
		goto D
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < d2 {
		goto D
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = d3
	if d3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
D:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d4
	av = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if av == d4 {
		goto E
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < d5 {
		goto E
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = d6
	if d6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
E:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d7
	aw = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aw == d7 {
		goto F
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d8 {
		goto F
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d9
	if d9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	ax = 289
	ay = dU
	az = h
	goto o
t:
	dU = 0
	goto ao
bH:
	dl = m.Env.PyErr_Occurred(m)
	a = m.M
	if dl == 0 {
		goto bY
	}
	gu = m.G11
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = m.Env.PyErr_GivenExceptionMatches(m, dl, gv)
	a = m.M
	if gw == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bY:
	dm = Fn11955(m, a8)
	a = m.M
	if dm == 0 {
		goto t
	}
	p = dm
	goto an
bI:
	gA = m.Env.PyObject_GetAttr(m, c, dn)
	a = m.M
	E = gA
	goto bJ
bK:
	a9 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dp {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = dp + 1
bZ:
	dq = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dq {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = dq + 1
b0:
	dr = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dr {
		goto aA
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ds
	if ds != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aA:
	Z = a9
	F = ba
	dt = b + 96
	du = 3
	goto bL
a2:
	gL = m.Env.PyObject_GetAttr(m, c, ec)
	a = m.M
	H = gL
	goto a3
a4:
	ez = *(*int32)(unsafe.Add(a, uint32(k)))
	if ez <= 1073741823 {
		goto b1
	}
	e = 289
	d = c
	f = h
	goto a
a5:
	bc = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ee {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = ee + 1
b2:
	ef = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ef {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = ef + 1
b3:
	eg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eg {
		goto aB
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eh
	if eh != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aB:
	aa = bc
	I = bd
	ei = b + 96
	ej = 3
	goto a6
a7:
	er = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < er {
		goto aC
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = es
	if es != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aC:
	gO = m.G5
	et = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < et {
		goto b4
	}
	gP = m.G5
	*(*int32)(unsafe.Add(a, uint32(gP))) = et + 1
b4:
	eu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eu {
		goto aD
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ev
	if ev != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aD:
	ew = m.G5
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < ex {
		z = ew
		O = h
		goto d
	}
	be = m.G5
	ey = ex + 1
	*(*int32)(unsafe.Add(a, uint32(be))) = ey
	bf = ey
	bg = be
	aE = be
	aF = h
	goto K
b1:
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eA
	eB = 289
	if eA != 0 {
		e = eB
		d = c
		f = h
		goto a
	}
	eC = eB
	eD = k
	eE = h
	goto R
}
func Fn12949(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aN, cD, b, al, J, aO, am, aP, an, aQ, ao, aR, ap, aS, aq, aT int32
	var ar, cE, cF, as, aU, at, aV, au, aW, av, aX, aw, aY, K, cG, cH int32
	var cI, ax, cJ, cK, aZ, ay, a0, az, cL, a1, a2, aA, q, r, cM, cN int32
	var cO, cP, a3, cQ, cR, s, a4, t, aB, cS, cT, c, a5, a6, a7, cU int32
	var cV, a8, a9, L, ba, cW, bb, aC, bc, bd, w, cX, cY, cZ, c0, aD int32
	var be, bf, bg, c1, c2, c3, N, bh, aE, bi, aF, bj, bk, x, y, bl int32
	var bm, d, bn, bo, c4, aG, g, z, bp, c5, c6, bq, br, bs, bt, bu int32
	var e, f, h, bv, bw, bx, c7, c8, by, bz, l, n, bA, bB, bC, bD int32
	var c9, bE, aH, da, db, bF, aI, bG, dc, dd, de, df, bH, bI, O, bJ int32
	var bK, bL, bM, bN, bO, bP, aJ, P, Q, bQ, bR, bS, dg, bT, bU, dh int32
	var di, dj, R, A, B, C, D, E, F, bV, bW, aK, aL, bX, S, T int32
	var U, V, W, bY, bZ, b0, b1, b2, b3, b4, b5, b6, u, i, v, G int32
	var j, b7, b8, b9, ca, cb, aM, X, Y, Z, cc, cd, o, p, ce, cf int32
	var cg, k, aa, ch, ci, ab, cj, ck, ac, cl, cm, ad, cn, co, ae, cp int32
	var cq, H, af, dk, dl, dm, ag, cr, cs, ah, ct, cu, ai, cv, cw, aj int32
	var cx, cy, ak, cz, cA, cB, I int32
	var cC, dn, do, dp int64
	_, _, _, _, _ = cI, c0, c3, dj, dm
	aN = 0
	cD = m.G0
	b = cD - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aN
	cC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cC
	al = m.G1
	dn = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dp
	if l3 == aN {
		goto w
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto c
	}
	if J == 0 {
		goto w
	}
	aO = l1 + l2<<2
	switch l2 {
	case 0:
		goto W
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto A
	case 5:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 5
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K + 3498
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K + 30796
	cG = m.G10
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_Format(m, cH, K+124823, b+48)
	a = m.M
d:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ah == 0 {
		goto j
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ct {
		goto j
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cu
	if cu != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
j:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ai == 0 {
		goto k
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cv {
		goto k
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cw
	if cw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
k:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aj == 0 {
		goto l
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cx {
		goto l
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cy
	if cy != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
l:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ak == 0 {
		goto m
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cz {
		goto m
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cA
	if cA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
m:
	cB = m.G1
	Fn12702(m, cB+3456, 990, cB+903)
	a = m.M
	I = 0
e:
	m.G0 = b + 176
	return I
c:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ag == 0 {
		goto d
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cr {
		goto d
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cs
	if cs != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 5
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af + 3498
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = af + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = af + 30796
	dk = m.G10
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_Format(m, dl, af+124823, b+80)
	a = m.M
	goto c
Z:
	H = r + 2
	goto a
aa:
	H = r + 3
	goto a
f:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+148))
	s = *(*int32)(unsafe.Add(a, uint32(b)+144))
	a4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a4 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = a4 + 1
ab:
	t = *(*int32)(unsafe.Add(a, uint32(b)+160))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cR
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	c = m.Env.PyObject_VectorcallMethod(m, cT, b+112, int32(-2147483645), int32(0))
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a5 {
		goto B
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a6
	if a6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	if c == 0 {
		goto C
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cU = m.G21
	if a7 == cU {
		goto ac
	}
	cV = m.G20
	if a7 != cV {
		goto ad
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a8 != 2 {
		w = a8
		goto D
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ba {
		bb = a9
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ba + 1
	cW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bb = cW
ae:
	aC = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(aC)))
	if bc <= 1073741823 {
		aF = aC
		bj = L
		bk = bc
		goto E
	}
	x = aC
	y = L
F:
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		e = x
		f = y
		goto g
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm == 0 {
		bs = c
		bt = x
		bu = y
		goto G
	}
	e = x
	f = y
g:
	h = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if h != 0 {
		goto af
	}
	bv = m.G1
	Fn12702(m, bv+3456, 992, bv+903)
	a = m.M
	aJ = 0
H:
	X = aJ
	Y = f
	Z = e
ag:
	cc = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cc {
		o = X
		p = Z
		goto n
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cd
	if cd != 0 {
		o = X
		p = Z
		goto n
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	o = X
	p = Z
n:
	if p == 0 {
		k = o
		goto h
	}
	ce = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ce {
		k = o
		goto h
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cf
	if cf != 0 {
		k = o
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	k = o
h:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aa == 0 {
		goto o
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ch {
		goto o
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ci
	if ci != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
o:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ab == 0 {
		goto p
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cj {
		goto p
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ck
	if ck != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
p:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ac == 0 {
		goto q
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cl {
		goto q
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cm
	if cm != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
q:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ad == 0 {
		goto r
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cn {
		goto r
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = co
	if co != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
r:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ae == 0 {
		I = k
		goto e
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cp {
		I = k
		goto e
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cq
	if cq != 0 {
		I = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	I = k
	goto e
I:
	aZ = (1 - l2) & 3
	if aZ == 0 {
		aA = l2
		goto ah
	}
	ay = b + 144 + l2<<2
	a0 = aZ
	az = l2
ai:
	cL = *(*int32)(unsafe.Add(a, uint32(ay)))
	if cL == 0 {
		H = az
		goto a
	}
	a1 = az + 1
	a2 = a0 + -1
	if a2 != 0 {
		ay = ay + 4
		a0 = a2
		az = a1
		goto ai
	}
	aA = a1
ah:
	if uint32(l2+-2) < 3 {
		goto f
	}
	q = b + 144 + aA<<2
	r = aA
aj:
	cM = *(*int32)(unsafe.Add(a, uint32(q)))
	if cM == 0 {
		H = r
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if cN != 0 {
		goto ak
	}
	H = r + 1
	goto a
W:
	ax = 0
	cJ = m.G1
	cK = Fn12822(m, l3, aO, b+112, ax, b+144, l2, J, cJ+3498, ax)
	a = m.M
	if cK < ax {
		goto c
	}
	goto I
w:
	if l2 != 5 {
		goto Y
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aU {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aU + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aV {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aV + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aW {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aW + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aX {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aX + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aY {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aY + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aw
	goto f
x:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aT {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aT + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aq
	ar = 0
	cE = m.G1
	cF = Fn12822(m, l3, aO, b+112, ar, b+144, l2, J, cE+3498, ar)
	a = m.M
	if cF < ar {
		goto c
	}
	if 4 < uint32(l2) {
		goto f
	}
	goto I
y:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aS {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aS + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ap
	goto x
z:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aR {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aR + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ao
	goto y
A:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aQ {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aQ + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = an
	goto z
X:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aP {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aP + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = am
	goto A
ak:
	cO = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if cO == 0 {
		goto Z
	}
	cP = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if cP == 0 {
		goto aa
	}
	a3 = r + 4
	if a3 != 5 {
		q = q + 16
		r = a3
		goto aj
	}
	goto f
C:
	cg = m.G1
	Fn12702(m, cg+3456, 991, cg+903)
	a = m.M
	k = 0
	goto h
b:
	if i == 0 {
		goto s
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b7 {
		goto s
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b8
	if b8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	if j == 0 {
		goto t
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b9 {
		goto t
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ca
	if ca != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	cb = m.G1
	Fn12702(m, cb+3456, G, cb+903)
	a = m.M
	aM = 0
	if u == aM {
		o = aM
		p = v
		goto n
	}
	X = aM
	Y = u
	Z = v
	goto ag
J:
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	u = b2
	i = b3
	v = b4
	G = b5
	j = b6
	goto b
K:
	bY = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bY {
		u = T
		i = U
		v = V
		G = W
		j = 0
		goto b
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bZ
	b0 = 0
	if bZ != 0 {
		u = T
		i = U
		v = V
		G = W
		j = b0
		goto b
	}
	b1 = S
	b2 = T
	b3 = U
	b4 = V
	b5 = W
	b6 = b0
	goto J
u:
	bX = 0
	S = c
	T = aK
	U = bX
	V = bX
	W = aL
	goto K
v:
	bV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bV {
		u = B
		i = C
		v = D
		G = E
		j = F
		goto b
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bW
	if bW != 0 {
		u = B
		i = C
		v = D
		G = E
		j = F
		goto b
	}
	b1 = A
	b2 = B
	b3 = C
	b4 = D
	b5 = E
	b6 = F
	goto J
L:
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bR {
		goto M
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bS
	if bS != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	dg = Fn12861(m)
	a = m.M
	if dg != 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bQ
	bT = m.G1
	if g != 0 {
		goto aw
	}
	bU = 30796
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bT + bU
	dh = m.G25
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, bT+60307, b+32)
	a = m.M
av:
	if g == 0 {
		goto C
	}
	R = 0
	A = g
	B = R
	C = R
	D = R
	E = 991
	F = R
	goto v
G:
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	e = bt
	f = bu
	goto g
ay:
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		goto N
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bo
	if bo != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(c4)+112))
	g = m.T0[aG].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if g != 0 {
		goto az
	}
	bQ = 0
	goto L
O:
	aK = 0
	aL = 991
	goto u
ad:
	d = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if d != 0 {
		goto ay
	}
	goto O
E:
	*(*int32)(unsafe.Add(a, uint32(aF))) = bk + 1
	x = aF
	y = bj
	goto F
aA:
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bh {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bh + 1
aB:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741824 <= bi {
		x = aE
		y = N
		goto F
	}
	aF = aE
	bj = N
	bk = bi
	goto E
D:
	if w < 3 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	cX = m.G1
	cY = m.G25
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_Format(m, cZ, cX+124907, b)
	a = m.M
	goto O
ac:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bd == 2 {
		goto aA
	}
	w = bd
	goto D
aC:
	aD = 0
	be = 991
	if w < aD {
		aK = aD
		aL = be
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	bf = m.G1
	if w == 1 {
		goto aD
	}
	bg = 30796
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bf + bg
	c1 = m.G25
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_Format(m, c2, bf+60307, b+16)
	a = m.M
	aK = aD
	aL = be
	goto u
aD:
	bg = 125401
	goto aE
az:
	z = m.T0[aG].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if z == 0 {
		bQ = 1
		goto L
	}
	bp = 0
	c5 = m.T0[aG].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c6 = Fn12864(m, c5)
	a = m.M
	if !(bp <= c6) {
		A = g
		B = 0
		C = z
		D = bp
		E = 991
		F = d
		goto v
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bq {
		e = z
		f = g
		goto g
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = br
	if br != 0 {
		e = z
		f = g
		goto g
	}
	bs = d
	bt = z
	bu = g
	goto G
i:
	A = n
	B = f
	C = P
	D = e
	E = Q
	F = 0
	goto v
af:
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bw {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bw + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = f
	bx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bx {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bx + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = e
	c7 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c8 = m.G21
	if c7 != c8 {
		goto aH
	}
	by = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < by {
		l = t
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = by + 1
	l = t
P:
	n = m.Env.PyNumber_Add(m, h, l)
	a = m.M
	if n == 0 {
		bF = l
		goto Q
	}
	bA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bA {
		goto R
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bB
	if bB != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
R:
	bC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bC {
		goto S
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bD
	if bD != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
S:
	c9 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(c9)+64))
	if bE == 0 {
		goto aI
	}
	aH = 992
	da = m.G1
	db = m.Env.Py_EnterRecursiveCall(m, da+19531)
	a = m.M
	if db == 0 {
		goto aJ
	}
	P = 0
	Q = aH
	goto i
T:
	bJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bJ {
		goto U
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bK
	if bK != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
U:
	bL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bL {
		goto V
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bM
	if bM != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
V:
	bN = m.G5
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < bO {
		aJ = bN
		goto H
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = bO + 1
	aJ = bP
	goto H
aI:
	bH = 0
	bI = m.Env.PyObject_Call(m, aB, n, bH)
	a = m.M
	if bI != 0 {
		O = bI
		goto T
	}
	P = bH
	Q = 992
	goto i
aJ:
	aI = 0
	bG = m.T0[bE].(func(*base.Module, int32, int32, int32) int32)(m, aB, n, aI)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bG != 0 {
		O = bG
		goto T
	}
	dc = m.Env.PyErr_Occurred(m)
	a = m.M
	if dc != 0 {
		P = aI
		Q = aH
		goto i
	}
	dd = m.G1
	de = m.G12
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	m.Env.PyErr_SetString(m, df, dd+56327)
	a = m.M
	P = aI
	Q = aH
	goto i
Q:
	S = h
	T = f
	U = bF
	V = e
	W = 992
	goto K
aH:
	bz = m.Env.PySequence_Tuple(m, t)
	a = m.M
	if bz != 0 {
		l = bz
		goto P
	}
	bF = 0
	goto Q
aw:
	bU = 125401
	goto ax
}
func Fn13668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var br, eU, b, eV, aT, aU, bs, eW, bt, eX, G, aq, eY, eZ, e0, ar int32
	var bu, c, as, e1, bv, e2, bw, e3, at, e4, e5, e6, bx, by, e7, j int32
	var aV, e8, bz, bA, H, e9, bB, bC, bD, d, bE, fa, bF, bG, I, aW int32
	var bH, bI, aX, fb, aY, C, fc, au, aZ, bJ, bK, bL, bM, bN, ab, bO int32
	var bP, bQ, fd, av, bR, bS, bT, bU, aw, bV, bW, bX, bY, ac, fe, a0 int32
	var J, ff, bZ, a1, b0, a2, b1, fg, ax, g, h, fh, b2, fi, b3, fj int32
	var fk, v, b4, fl, a3, fm, ad, b5, b6, fn, fo, fp, a4, fq, fr, b7 int32
	var b8, fs, ft, b9, ca, cb, ae, cc, cd, ce, cf, cg, ch, ci, cj, fu int32
	var a5, fv, af, ck, cl, fw, fx, fy, cm, a6, fz, cn, fA, co, fB, fC int32
	var w, cp, fD, a7, fE, ag, cq, cr, fF, fG, fH, a8, ah, cs, ct, cu int32
	var cv, cw, cx, ay, cy, fI, a9, fJ, ai, cz, cA, fK, fL, fM, cB, ba int32
	var bb, fN, fO, D, fP, cC, fQ, cD, fR, fS, p, cE, cF, bc, fT, fU int32
	var R, fV, cG, fW, cH, fX, fY, K, fZ, f0, az, bd, cI, cJ, cK, cL int32
	var be, aj, cM, cN, f1, f2, ak, cO, cP, cQ, cR, cS, cT, cU, bf, cV int32
	var cW, aA, f3, f4, f5, f6, S, cX, bg, cY, cZ, T, f7, c0, f8, c1 int32
	var f9, ga, c2, c3, c4, c5, bh, bi, c6, U, gb, c7, gc, c8, gd, ge int32
	var c9, aB, da, db, gf, dc, gg, dd, gh, gi, k, de, df, gj, gk, dg int32
	var dh, di, dj, aC, gl, dk, gm, bj, aD, aE, aF, dl, i, aG, al, q int32
	var x, gn, gp, dm, gq, bk, dn, bl, do, bm, dp, aH, bn, dq, gr, gs int32
	var gt, dr, ds, bo, dt, l, aI, du, dv, dw, gu, gv, am, dx, dy, dz int32
	var dA, dB, bp, dC, V, an, dD, aJ, dE, dF, dG, dH, dI, dJ, gw, dK int32
	var gx, dL, gy, gz, gA, dM, gB, gC, gD, gE, W, dN, dO, gF, dP, dQ int32
	var dR, dS, dT, r, s, t, dU, dV, e, f, L, N, O, aK, dW, dX int32
	var n, y, X, dY, aL, dZ, d0, d1, aM, d2, d3, d4, d5, d6, d7, z int32
	var Y, Z, aa, gG, d8, gH, gI, gJ, d9, gK, gL, gM, gN, o, ea, eb int32
	var ec, ed, gO, gP, gQ, gR, gS, bq, ee, ef, gT, aN, P, eg, aO, eh int32
	var ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, aP, ew int32
	var ex, ey, ez, eA, eB, eC, eD, eE, eF, E, F, eG, eH, eI, eJ, Q int32
	var aQ, eK, eL, aR, eM, eN, eO, A, B, u, eP, eQ, aS, eR, eS, eT int32
	var ao, ap int32
	var gU int64
	_, _ = e0, e6
	br = 0
	eU = m.G0
	b = eU - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = br
	eV = m.G1
	gU = *(*int64)(unsafe.Add(a, uint32(eV)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gU
	if l3 == br {
		goto K
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aT < 0 {
		goto c
	}
	if aT == 0 {
		goto K
	}
	switch l2 {
	case 0:
		goto L
	case 1:
		goto aB
	default:
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = at + 56677
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = at + 125401
	e4 = m.G10
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = m.Env.PyErr_Format(m, e5, at+124823, b)
	a = m.M
c:
	eT = m.G1
	Fn13461(m, eT+56645, 495, eT+2597)
	a = m.M
	ao = 0
	ap = b
h:
	m.G0 = ap + 96
	return ao
M:
	aV = 0
	if j == aV {
		Q = aV
		goto d
	}
	e8 = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[156])))
	H = m.Env.X_PyType_Lookup(m, bz, bA)
	a = m.M
	if H == 0 {
		goto aD
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(e9)+136))
	if bB != 0 {
		goto aE
	}
	bC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bC {
		d = H
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bC + 1
	d = H
N:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bE
	fa = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[157])))
	I = m.Env.X_PyType_Lookup(m, bF, bG)
	a = m.M
	if I == bE {
		goto aF
	}
	aW = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(aW)+136))
	if bH != 0 {
		goto aG
	}
	bI = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bI {
		aY = aW
		C = I
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bI + 1
	aY = aW
	C = I
O:
	fc = m.G43
	if aY == fc {
		goto aH
	}
	bN = 0
	ab = C
	bO = b + 68
	bP = -2147483648
aI:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bN
	fd = Fn13451(m, ab, bO, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fd
	av = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if av == bQ {
		goto k
	}
	bR = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bR {
		goto k
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = bS
	if bS != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bT {
		goto P
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bU
	if bU != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
P:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aw == 0 {
		goto l
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bV {
		goto Q
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = bW
	if bW != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bX {
		goto R
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bY
	if bY != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
R:
	ac = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	a0 = fe
aJ:
	J = *(*int32)(unsafe.Add(a, uint32(a0)))
	if J == 0 {
		goto aK
	}
	ff = m.G5
	if J != ff {
		goto aL
	}
aK:
	bZ = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if bZ != 0 {
		a0 = bZ
		goto aJ
	}
	a1 = 0
	ax = a1
	g = a1
	h = a1
aM:
	fh = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[158])))
	fi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(fi)+72))
	if b3 == 0 {
		goto aN
	}
	fj = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, c, b2)
	a = m.M
	v = fj
aO:
	if v != 0 {
		goto aP
	}
	e = 0
	f = 520
a:
	L = e
	N = 0
	O = f
m:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aK == 0 {
		n = L
		y = N
		X = O
		goto e
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dW {
		n = L
		y = N
		X = O
		goto e
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dX
	if dX != 0 {
		n = L
		y = N
		X = O
		goto e
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	n = L
	y = N
	X = O
e:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dY
	aL = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aL == dY {
		goto n
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dZ {
		goto n
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = d0
	if d0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
n:
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d1
	aM = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aM == d1 {
		goto o
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d2 {
		goto o
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = d3
	if d3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
o:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d4
	if y == d4 {
		goto p
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d5 {
		goto p
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d6
	if d6 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
p:
	d7 = m.G1
	Fn13461(m, d7+56645, X, d7+2597)
	a = m.M
	Fn13593(m, ac, b+92, b+88, b+84)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	Y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	aa = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if aa == 0 {
		P = z
		goto q
	}
	gG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(gG)+64))
	if d8 != 0 {
		goto aQ
	}
	gH = m.Env.PyObject_Call(m, d, aa, int32(0))
	a = m.M
	o = gH
S:
	ea = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ea {
		goto T
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eb
	if eb != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
T:
	ec = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ec {
		goto U
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ed
	if ed != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
U:
	if o == 0 {
		P = z
		goto q
	}
	gO = m.G31
	if o == gO {
		goto V
	}
	gP = m.G30
	if o == gP {
		goto V
	}
	gQ = m.G5
	if o != gQ {
		goto aR
	}
V:
	gR = m.G31
	bq = base.B2i32(o == gR)
aS:
	ee = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ee {
		goto W
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ef
	if ef != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
W:
	if bq < 0 {
		P = z
		goto q
	}
	if bq != 0 {
		goto aT
	}
	gT = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn13485(m, gT, z, Y, Z)
	a = m.M
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aN
	P = aN
q:
	eg = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	aO = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ax
	if aO == 0 {
		goto r
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eh {
		goto r
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ei
	if ei != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
r:
	if g == 0 {
		goto s
	}
	ej = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ej {
		goto s
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ek
	if ek != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	if h == 0 {
		E = n
		F = P
		goto i
	}
	el = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < el {
		E = n
		F = P
		goto i
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = em
	if em != 0 {
		E = n
		F = P
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	E = n
	F = P
i:
	if F == 0 {
		Q = E
		goto d
	}
	eG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eG {
		Q = E
		goto d
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eH
	if eH != 0 {
		Q = E
		goto d
	}
	eI = E
	eJ = F
aU:
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
	Q = eI
d:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aQ == 0 {
		goto t
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eK {
		goto t
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eL
	if eL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
t:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aR == 0 {
		goto u
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eM {
		goto u
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eN
	if eN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
u:
	eO = m.G1
	Fn13461(m, eO+56645, 519, eO+2597)
	a = m.M
	A = Q
	B = 0
	u = b
f:
	if A == 0 {
		goto v
	}
	eP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eP {
		goto v
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eQ
	if eQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	aS = *(*int32)(unsafe.Add(a, uint32(u)+60))
	if aS == 0 {
		ao = B
		ap = u
		goto h
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eR {
		ao = B
		ap = u
		goto h
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eS
	if eS != 0 {
		ao = B
		ap = u
		goto h
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	ao = B
	ap = u
	goto h
aV:
	e7 = m.Env.PyObject_GetAttr(m, c, bv)
	a = m.M
	j = e7
	goto M
aW:
	if G == 0 {
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bx {
		goto c
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = by
	if by != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto c
w:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	e1 = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[159])))
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(e2)+72))
	if bw == as {
		goto aV
	}
	e3 = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, c, bv)
	a = m.M
	j = e3
	goto M
K:
	if l2 != 1 {
		goto aC
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bu {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bu + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar
	c = ar
	goto w
L:
	eW = m.G1
	bt = 0
	eX = Fn13583(m, l3, l1+l2<<2, b+64, b+60, l2, aT, eW+56677, bt)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if eX < bt {
		goto aW
	}
	if l2 != 0 {
		c = G
		goto w
	}
	if G != 0 {
		c = G
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aq + 56677
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aq + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aq + 125401
	eY = m.G10
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = m.Env.PyErr_Format(m, eZ, aq+124823, b+32)
	a = m.M
	goto c
aB:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bs {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bs + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aU
	goto L
b:
	dU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dU {
		e = r
		f = t
		goto a
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dV
	if dV != 0 {
		e = r
		f = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	e = r
	f = t
	goto a
X:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dT
	r = dT
	s = dR
	t = dS
	goto b
Y:
	cc = 0
	cd = Fn13609(m, v, ae)
	a = m.M
	if cc <= cd {
		goto aZ
	}
	r = cc
	s = v
	t = 520
	goto b
g:
	b9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b9 {
		Q = aV
		goto d
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ca
	cb = 0
	if ca != 0 {
		Q = cb
		goto d
	}
	eI = cb
	eJ = j
	goto aU
aD:
	fs = m.G4
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	m.Env.PyErr_SetObject(m, ft, bA)
	a = m.M
	goto g
aE:
	bD = m.T0[bB].(func(*base.Module, int32, int32, int32) int32)(m, H, j, bz)
	a = m.M
	if bD == 0 {
		goto g
	}
	d = bD
	goto N
l:
	b7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b7 {
		goto g
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b8
	if b8 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto g
aF:
	fq = m.G4
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	m.Env.PyErr_SetObject(m, fr, bG)
	a = m.M
	goto l
aG:
	aX = m.T0[bH].(func(*base.Module, int32, int32, int32) int32)(m, I, j, bF)
	a = m.M
	if aX == 0 {
		goto l
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	aY = fb
	C = aX
	goto O
aH:
	au = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = au
	aZ = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bJ {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bJ + 1
a0:
	bK = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bK {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bK + 1
a1:
	bL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bL {
		goto Z
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bM
	if bM != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Z:
	bN = au
	ab = aZ
	bO = b + 64
	bP = 1
	goto aI
aL:
	b0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = b0 + 1
a2:
	a2 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < b1 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = b1 + 1
a3:
	fg = m.Env.PyException_GetTraceback(m, J)
	a = m.M
	ax = J
	g = a2
	h = fg
	goto aM
aN:
	fk = m.Env.PyObject_GetAttr(m, c, b2)
	a = m.M
	v = fk
	goto aO
aP:
	b4 = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[160])))
	a3 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[161])))
	fm = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, fl, a3, fm)
	a = m.M
	if ad == 0 {
		goto a4
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b5 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = b5 + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ad
	ae = ad
	goto Y
a4:
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 == 0 {
		goto aa
	}
	fn = m.G11
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = m.Env.PyErr_GivenExceptionMatches(m, b6, fo)
	a = m.M
	if fp != 0 {
		goto a6
	}
	dR = v
	dS = 520
	goto X
aa:
	a4 = Fn13464(m, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a4
	if a4 != 0 {
		ae = a4
		goto Y
	}
	r = 0
	s = v
	t = 520
	goto b
a6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
aZ:
	ce = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ce {
		goto ab
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cf
	if cf != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ab:
	cg = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cg {
		goto ac
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ch
	if ch != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ac:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ci
	if cd == ci {
		goto a7
	}
	cj = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[160])))
	a5 = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[162])))
	fv = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, fu, a5, fv)
	a = m.M
	if af == 0 {
		goto a8
	}
	ck = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ck {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = ck + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = af
	U = af
ba:
	gb = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[158])))
	gc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(gc)+76))
	if c8 == 0 {
		goto bb
	}
	gd = m.T0[c8].(func(*base.Module, int32, int32, int32) int32)(m, c, c7, U)
	a = m.M
	c9 = gd
bc:
	aB = 0
	if aB <= c9 {
		goto bd
	}
	e = aB
	f = 521
	goto a
x:
	dD = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	aJ = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = ax
	if aJ == 0 {
		goto y
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dE {
		goto y
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dF
	if dF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
y:
	if g == 0 {
		goto z
	}
	dG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dG {
		goto z
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dH
	if dH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	if h == 0 {
		goto A
	}
	dI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dI {
		goto A
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dJ
	if dJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	gw = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[163])))
	gx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(gx)+64))
	if dL != 0 {
		goto be
	}
	gy = m.Env.PyObject_Call(m, d, dK, int32(0))
	a = m.M
	W = gy
ad:
	dN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dN {
		goto ae
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dO
	if dO != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ae:
	if W != 0 {
		goto bf
	}
	gF = *(*int32)(unsafe.Add(a, uint32(b)+92))
	E = V
	F = gF
	goto i
af:
	*(*int32)(unsafe.Add(a, uint32(bp))) = dC + 1
	V = dB
	an = bp
	goto x
a7:
	fz = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[158])))
	fA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	co = *(*int32)(unsafe.Add(a, uint32(fA)+72))
	if co == 0 {
		goto bg
	}
	fB = m.T0[co].(func(*base.Module, int32, int32) int32)(m, c, cn)
	a = m.M
	w = fB
bh:
	if w != 0 {
		goto bi
	}
	e = 0
	f = 527
	goto a
a8:
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto ag
	}
	fw = m.G11
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = m.Env.PyErr_GivenExceptionMatches(m, cl, fx)
	a = m.M
	if fy != 0 {
		goto bj
	}
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cm
	e = cm
	f = 521
	goto a
ag:
	a6 = Fn13464(m, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a6
	if a6 != 0 {
		U = a6
		goto ba
	}
	e = 0
	f = 521
	goto a
bj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
bg:
	fC = m.Env.PyObject_GetAttr(m, c, cn)
	a = m.M
	w = fC
	goto bh
bi:
	cp = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[160])))
	a7 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[164])))
	fE = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, fD, a7, fE)
	a = m.M
	if ag == 0 {
		goto bk
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cq {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cq + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ag
	ah = ag
bm:
	cs = 0
	ct = Fn13609(m, w, ah)
	a = m.M
	if cs <= ct {
		goto bn
	}
	r = cs
	s = w
	t = 527
	goto b
bk:
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto ah
	}
	fF = m.G11
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_GivenExceptionMatches(m, cr, fG)
	a = m.M
	if fH != 0 {
		goto bo
	}
	dR = w
	dS = 527
	goto X
ah:
	a8 = Fn13464(m, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a8
	if a8 != 0 {
		ah = a8
		goto bm
	}
	r = 0
	s = w
	t = 527
	goto b
bo:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
bn:
	cu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cu {
		goto ai
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cv
	if cv != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ai:
	cw = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cw {
		goto aj
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cx
	if cx != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aj:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ay
	if ct == ay {
		goto bp
	}
	cy = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[160])))
	a9 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[165])))
	fJ = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, fI, a9, fJ)
	a = m.M
	if ai == 0 {
		goto bq
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cz {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cz + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ai
	T = ai
bs:
	f7 = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[158])))
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(f8)+76))
	if c1 == 0 {
		goto bt
	}
	f9 = m.T0[c1].(func(*base.Module, int32, int32, int32) int32)(m, c, c0, T)
	a = m.M
	c2 = f9
bu:
	c3 = 0
	if c3 <= c2 {
		goto bv
	}
	e = c3
	f = 528
	goto a
bp:
	bb = 531
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[166])))
	D = Fn13450(m, fO)
	a = m.M
	if D == 0 {
		e = ay
		f = bb
		goto a
	}
	fP = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[167])))
	fQ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(fQ)+72))
	if cD == 0 {
		goto bw
	}
	fR = m.T0[cD].(func(*base.Module, int32, int32) int32)(m, D, cC)
	a = m.M
	p = fR
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	if p == 0 {
		L = ay
		N = D
		O = bb
		goto m
	}
	cE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cE {
		goto ak
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cF
	if cF != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bc
	fT = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[168])))
	R = Fn13451(m, fU, b+68, -2147483647)
	a = m.M
	if R != 0 {
		goto by
	}
	n = bc
	y = 0
	X = 532
	goto e
bq:
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA == 0 {
		goto al
	}
	fK = m.G11
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_GivenExceptionMatches(m, cA, fL)
	a = m.M
	if fM != 0 {
		goto bz
	}
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cB
	e = cB
	f = 528
	goto a
al:
	ba = Fn13464(m, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ba
	if ba != 0 {
		T = ba
		goto bs
	}
	e = 0
	f = 528
	goto a
bz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto al
bw:
	fS = m.Env.PyObject_GetAttr(m, D, cC)
	a = m.M
	p = fS
	goto bx
by:
	fV = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[158])))
	fW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(fW)+72))
	if cH == 0 {
		goto bA
	}
	fX = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, c, cG)
	a = m.M
	K = fX
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	if K != 0 {
		goto bC
	}
	n = bc
	y = R
	X = 533
	goto e
bA:
	fY = m.Env.PyObject_GetAttr(m, c, cG)
	a = m.M
	K = fY
	goto bB
bC:
	fZ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f0 = m.G43
	if fZ == f0 {
		goto bD
	}
	be = 0
	aj = p
	cM = -2147483645
	cN = b + 64 | 4
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	f1 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	ak = Fn13451(m, aj, cN, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ak
	Fn13432(m, be)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cO {
		goto am
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cP
	if cP != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
am:
	cQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cQ {
		goto an
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cR
	if cR != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
an:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cT {
		goto ao
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cU
	if cU != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ao:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bf
	if ak == bf {
		L = cS
		N = bf
		O = bb
		goto m
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cV {
		goto ap
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cW
	if cW != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ap:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f4
	f5 = m.G6
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	S = Fn13451(m, f6, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = S
	cX = 534
	if S == aA {
		e = aA
		f = cX
		goto a
	}
	bg = 0
	Fn13495(m, S, bg, bg)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cY {
		goto aq
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cZ
	if cZ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	e = bg
	f = cX
	goto a
bD:
	az = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cI {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cI + 1
bF:
	cJ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cJ {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cJ + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = az
	cK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cK {
		goto ar
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cL
	if cL != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ar:
	be = bd
	aj = az
	cM = 4
	cN = b + 64
	goto bE
bt:
	ga = m.Env.PyObject_SetAttr(m, c, c0, T)
	a = m.M
	c2 = ga
	goto bu
bv:
	c4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c4 {
		goto as
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c5
	if c5 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
as:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bh
	bi = m.G31
	c6 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if c6 < 1073741824 {
		dB = bh
		bp = bi
		dC = c6
		goto af
	}
	V = bh
	an = bi
	goto x
bb:
	ge = m.Env.PyObject_SetAttr(m, c, c7, U)
	a = m.M
	c9 = ge
	goto bc
bd:
	da = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < da {
		goto at
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = db
	if db != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
at:
	gf = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[171])))
	gg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(gg)+72))
	if dd == 0 {
		goto bH
	}
	gh = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, c, dc)
	a = m.M
	k = gh
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	de = 522
	if k == 0 {
		e = aB
		f = de
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gj = m.G20
	if df == gj {
		goto bJ
	}
	gk = m.G21
	if df != gk {
		goto bK
	}
bJ:
	dg = *(*int32)(unsafe.Add(a, uint32(k)))
	if dg <= 1073741823 {
		goto bL
	}
	i = k
	aG = 0
	al = 0
B:
	q = 0
	x = aG
C:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if al != 0 {
		goto bM
	}
	gn = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gp = m.G20
	dm = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if gn != gp {
		goto bN
	}
	if dm <= x {
		goto j
	}
	gq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(gq+x<<2)))
	dn = *(*int32)(unsafe.Add(a, uint32(bk)))
	if dn < 1073741824 {
		bm = bk
		dp = dn
		goto au
	}
	aH = bk
av:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aH
	l = aH
	aI = x + 1
bO:
	if q == 0 {
		goto D
	}
	du = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < du {
		goto D
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dv
	if dv != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	dw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dw {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = dw + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	gu = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	am = m.Env.PyObject_VectorcallMethod(m, gv, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = am
	dx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dx {
		goto aw
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dy
	if dy != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aw:
	if am != 0 {
		goto bQ
	}
	r = l
	s = i
	t = 523
	goto b
bH:
	gi = m.Env.PyObject_GetAttr(m, c, dc)
	a = m.M
	k = gi
	goto bI
ax:
	if 1073741823 < bj {
		i = aD
		aG = aE
		al = aF
		goto B
	}
	dl = bj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dl
	if dl != 0 {
		i = aD
		aG = aE
		al = aF
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	i = aD
	aG = aE
	al = aF
	goto B
bK:
	dj = 0
	aC = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if aC == dj {
		L = aB
		N = dj
		O = de
		goto m
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(gl)+112))
	if dk != 0 {
		goto bR
	}
	r = 0
	s = aC
	t = 522
	goto b
bL:
	dh = dg + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = dh
	di = 0
	bj = dh
	aD = k
	aE = di
	aF = di
	goto ax
bR:
	gm = *(*int32)(unsafe.Add(a, uint32(k)))
	bj = gm
	aD = aC
	aE = -1
	aF = dk
	goto ax
j:
	dr = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dr {
		goto ay
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ds
	if ds != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ay:
	bo = m.G30
	dt = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741824 <= dt {
		V = q
		an = bo
		goto x
	}
	dB = q
	bp = bo
	dC = dt
	goto af
bM:
	bn = m.T0[al].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bn
	if bn != 0 {
		l = bn
		aI = x
		goto bO
	}
	dq = m.Env.PyErr_Occurred(m)
	a = m.M
	if dq == 0 {
		goto j
	}
	gr = m.G22
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	gt = Fn13484(m, dq, gs)
	a = m.M
	if gt != 0 {
		goto bS
	}
	r = q
	s = i
	t = 522
	goto b
au:
	*(*int32)(unsafe.Add(a, uint32(bm))) = dp + 1
	aH = bm
	goto av
bN:
	if dm <= x {
		goto j
	}
	bl = *(*int32)(unsafe.Add(a, uint32(i+16+x<<2)))
	do = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < do {
		aH = bl
		goto av
	}
	bm = bl
	dp = do
	goto au
bS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
bQ:
	dz = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dz {
		q = l
		x = aI
		goto C
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dA
	if dA != 0 {
		q = l
		x = aI
		goto C
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	q = l
	x = aI
	goto C
be:
	gz = m.G1
	gA = m.Env.Py_EnterRecursiveCall(m, gz+19531)
	a = m.M
	if gA != 0 {
		goto az
	}
	dM = m.T0[dL].(func(*base.Module, int32, int32, int32) int32)(m, d, dK, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dM != 0 {
		W = dM
		goto ad
	}
	gB = m.Env.PyErr_Occurred(m)
	a = m.M
	if gB != 0 {
		goto az
	}
	gC = m.G1
	gD = m.G12
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	m.Env.PyErr_SetString(m, gE, gC+56327)
	a = m.M
az:
	W = 0
	goto ad
bf:
	dP = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dP {
		A = V
		B = an
		u = b
		goto f
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dQ
	if dQ != 0 {
		A = V
		B = an
		u = b
		goto f
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	A = V
	B = an
	u = b
	goto f
aT:
	if z == 0 {
		goto E
	}
	en = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < en {
		goto E
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eo
	if eo != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
E:
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ep
	if Y == ep {
		goto F
	}
	eq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eq {
		goto F
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = er
	if er != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
F:
	es = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = es
	if Z == es {
		goto G
	}
	et = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < et {
		goto G
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eu
	if eu != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
G:
	ev = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	aP = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ax
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ew
	if aP == ew {
		goto H
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ex {
		goto H
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ey
	if ey != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
H:
	if g == 0 {
		goto I
	}
	ez = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ez {
		goto I
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eA
	if eA != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	if h == 0 {
		goto J
	}
	eB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eB {
		goto J
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eC
	if eC != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	eD = m.G5
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < eE {
		A = n
		B = eD
		u = b
		goto f
	}
	eF = m.G5
	*(*int32)(unsafe.Add(a, uint32(eF))) = eE + 1
	A = n
	B = eF
	u = b
	goto f
aQ:
	gI = m.G1
	gJ = m.Env.Py_EnterRecursiveCall(m, gI+19531)
	a = m.M
	if gJ != 0 {
		goto aA
	}
	d9 = m.T0[d8].(func(*base.Module, int32, int32, int32) int32)(m, d, aa, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if d9 != 0 {
		o = d9
		goto S
	}
	gK = m.Env.PyErr_Occurred(m)
	a = m.M
	if gK != 0 {
		goto aA
	}
	gL = m.G1
	gM = m.G12
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	m.Env.PyErr_SetString(m, gN, gL+56327)
	a = m.M
aA:
	o = 0
	goto S
aR:
	gS = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	bq = gS
	goto aS
}
