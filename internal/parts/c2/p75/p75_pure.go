//go:build !arm64 && !amd64

package p75

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p74"
	"unsafe"
)

func Fn1112(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var eQ, b, d, eR, eS, bM, eT, eU, eV, eW, a2, bN, eX, eY, bO, eZ int32
	var a3, bP, e0, e1, p, bQ, e2, a4, e3, as, bR, bS, e4, e5, e6, bT int32
	var q, e7, e8, a5, a6, bU, bV, bW, bX, R, bY, af, bZ, e9, fa, fb int32
	var fc, S, b0, k, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, fd, fe int32
	var cb, cc, cd, ce, cf, aK, ff, cg, fg, a7, aL, aM, aN, ch, ci, cj int32
	var fh, fi, r, B, ag, at, aO, C, ah, fj, fk, ck, fl, a8, cl, a9 int32
	var cm, ba, cn, bb, co, cp, fm, fn, fo, ai, aj, cq, cr, cs, ct, cu int32
	var cv, cw, cx, h, l, cy, cz, aP, cA, cB, cC, aQ, cD, cE, cF, fp int32
	var fq, ak, bc, cG, cH, cI, fr, fs, ft, fu, fv, fw, fx, fy, cJ, cK int32
	var fz, al, f, cL, cM, c, au, fA, e, cN, fB, fC, bd, fD, cO, s int32
	var fE, fF, fG, fH, fI, aR, cP, cQ, fJ, cR, fK, av, be, cS, bf, cT int32
	var cU, cV, cW, aw, cX, bg, bh, bi, fL, fM, bj, cY, fN, bk, fO, cZ int32
	var t, fP, fQ, fR, fS, fT, aS, c0, c1, fU, fV, fW, c2, fX, fY, c3 int32
	var fZ, f0, f1, f2, f3, c4, f4, f5, f6, f7, u, f8, f9, ga, gb, gc int32
	var aT, c5, c6, bl, bm, D, c7, gd, ge, ax, c8, aU, T, gf, c9, gg int32
	var bn, gh, ay, da, db, gi, gj, gk, dc, v, gl, dd, gm, de, gn, gp int32
	var w, df, dg, dh, gq, gr, bo, bp, di, dj, dk, dl, dm, az, am, dn int32
	var gs, gt, aV, do, dp, dq, dr, ds, dt, gu, du, gv, dv, dw, dx, gw int32
	var dy, gx, i, gy, U, gz, dz, gA, gB, gC, aA, bq, dA, br, dB, dC int32
	var dD, dE, aB, dF, bs, bt, bu, gD, gE, bv, dG, gF, gG, bw, dH, gH int32
	var gI, aC, dI, aW, dJ, dK, aX, aY, gJ, dL, g, j, gK, gL, dM, gM int32
	var dN, dO, dP, gN, dQ, dR, gO, gP, dS, gQ, dT, dU, gR, gS, dV, dW int32
	var gT, dX, gU, dY, gV, dZ, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5 int32
	var g6, n, d0, d1, bx, d2, d3, aZ, g7, g8, d4, d5, g9, by, ha, aD int32
	var d6, d7, hb, hc, hd, d8, x, he, d9, hf, ea, hg, hh, y, eb, ec int32
	var ed, hi, hj, bz, bA, ee, ef, eg, eh, ei, an, aE, ej, hk, hl, a0 int32
	var ek, el, em, en, eo, ep, hm, eq, hn, er, es, et, ho, eu, hp, bB int32
	var ev, hq, ew, a1, ex, ey, hr, ez, bC, bD, eA, E, F, G, eB, eC int32
	var bE, bF, bG, bH, aF, aG, aH, aI, aJ, bI, H, I, J, K, L, N int32
	var O, P, Q, eD, eE, V, W, X, Y, Z, aa, ab, ac, eF, eG, eH int32
	var eI, eJ, eK, eL, eM, ad, ao, ae, ap, bJ, hs, eN, o, z, A, bK int32
	var bL int32
	var ht, hu, eO, eP int64
	var hv, hw, hx, aq, ar float64
	_ = g4
	eQ = m.G0
	b = eQ - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	eR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch eR {
	case 0:
		goto aw
	case 1:
		goto ax
	default:
		bK = b
		bL = 0
	}
K:
	m.G0 = bK + 32
	return bL
c:
	*(*int32)(unsafe.Add(a, uint32(o)+56)) = -1
	Fn1007(m, o)
	a = m.M
	bK = z
	bL = A
	goto K
h:
	bJ = 0
	hs = *(*int32)(unsafe.Add(a, uint32(ao)+88))
	if hs == bJ {
		o = ad
		z = ae
		A = bJ
		goto c
	}
	eN = m.G1
	Fn1108(m)
	a = m.M
	Fn996(m, eN+16005, ap, eN+4083)
	a = m.M
	o = ad
	z = ae
	A = bJ
	goto c
l:
	if X == 0 {
		goto u
	}
	eF = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eF {
		goto u
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eG
	if eG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
u:
	if aa == 0 {
		goto v
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eH {
		goto v
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eI
	if eI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
v:
	if ac == 0 {
		goto w
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eJ {
		goto w
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eK
	if eK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
w:
	if Z == 0 {
		ad = V
		ao = W
		ae = Y
		ap = ab
		goto h
	}
	eL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eL {
		ad = V
		ao = W
		ae = Y
		ap = ab
		goto h
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eM
	if eM != 0 {
		ad = V
		ao = W
		ae = Y
		ap = ab
		goto h
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	ad = V
	ao = W
	ae = Y
	ap = ab
	goto h
i:
	eD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eD {
		V = H
		W = I
		X = J
		Y = K
		Z = L
		aa = N
		ab = O
		ac = P
		goto l
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eE
	if eE != 0 {
		V = H
		W = I
		X = J
		Y = K
		Z = L
		aa = N
		ab = O
		ac = P
		goto l
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	V = H
	W = I
	X = J
	Y = K
	Z = L
	aa = N
	ab = O
	ac = P
	goto l
m:
	bI = 0
	if aJ == bI {
		V = l0
		W = l1
		X = aF
		Y = b
		Z = bI
		aa = aG
		ab = aH
		ac = aI
		goto l
	}
	H = l0
	I = l1
	J = aF
	K = b
	L = bI
	N = aG
	O = aH
	P = aI
	Q = aJ
	goto i
x:
	aF = 0
	aG = bE
	aH = bF
	aI = bG
	aJ = bH
	goto m
L:
	eC = 0
	bE = eC
	bF = 92
	bG = eC
	bH = p
	goto x
M:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cx
	if aP == 0 {
		goto y
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cA {
		goto y
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = cB
	if cB != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
y:
	cC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cC {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cC + 1
ay:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	if aQ == 0 {
		goto z
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cD {
		goto z
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cE
	if cE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
z:
	cF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fp = m.G26
	fq = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[0])))
	if cF != fp {
		goto az
	}
	bc = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bc&1 == 0 {
		goto aA
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cG {
		f = ak
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cG + 1
	f = ak
N:
	cL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cL {
		goto O
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cM
	if cM != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
O:
	c = *(*int32)(unsafe.Add(a, uint32(d)+16))
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fA = m.G10
	e = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if au != fA {
		goto aB
	}
	cN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fB = m.G10
	if cN != fB {
		goto aC
	}
	hw = *(*float64)(unsafe.Add(a, uint32(c)+8))
	hx = *(*float64)(unsafe.Add(a, uint32(e)+8))
	if base.F64_ge(hw, hx) == 0 {
		i = c
		goto b
	}
a:
	c9 = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[1])))
	bn = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[2])))
	gh = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, gg, bn, gh)
	a = m.M
	if ay == 0 {
		goto aD
	}
	da = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < da {
		v = ay
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = da + 1
	v = ay
P:
	gl = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[3])))
	gm = *(*int32)(unsafe.Add(a, uint32(v)+4))
	de = *(*int32)(unsafe.Add(a, uint32(gm)+72))
	if de == 0 {
		goto aE
	}
	gn = m.T0[de].(func(*base.Module, int32, int32) int32)(m, v, dd)
	a = m.M
	w = gn
aF:
	df = 94
	if w == 0 {
		bC = v
		bD = df
		goto A
	}
	dg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dg {
		goto Q
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dh
	if dh != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	gq = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gr = m.G12
	if gq == gr {
		goto aG
	}
	dm = b + 20
	az = w
	am = 0
	dn = -2147483647
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = am
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gt
	aV = Fn986(m, az, dm, dn)
	a = m.M
	if am == 0 {
		goto B
	}
	do = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < do {
		goto B
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dp
	if dp != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
B:
	dq = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dq {
		goto R
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dr
	if dr != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
R:
	if aV == 0 {
		ez = df
		goto S
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ds {
		goto T
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = dt
	if dt != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
T:
	gu = m.G5
	du = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < du {
		goto aI
	}
	gv = m.G5
	*(*int32)(unsafe.Add(a, uint32(gv))) = du + 1
aI:
	dv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dv {
		goto U
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dw
	if dw != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
U:
	dx = *(*int32)(unsafe.Add(a, uint32(l)))
	gw = m.G5
	if 1073741823 < dx {
		o = l0
		z = b
		A = gw
		goto c
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dy
	gx = m.G5
	if dy != 0 {
		o = l0
		z = b
		A = gx
		goto c
	}
aJ:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	hr = m.G5
	o = l0
	z = b
	A = hr
	goto c
n:
	cq = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cq {
		goto V
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cr
	if cr != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
V:
	cs = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cs {
		goto W
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ct
	if ct != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
W:
	cu = m.G5
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < cv {
		o = l0
		z = b
		A = cu
		goto c
	}
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(cw))) = cv + 1
	o = l0
	z = b
	A = cw
	goto c
aK:
	co = m.T0[ag].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if co == 0 {
		goto aL
	}
	cx = co
	h = B
	l = r
	cy = ag
	cz = at
	goto M
X:
	fj = *(*int32)(unsafe.Add(a, uint32(C)+4))
	fk = m.G14
	ck = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if fj != fk {
		goto aM
	}
	if ah < ck {
		goto aN
	}
	ai = C
	aj = aO
	goto n
o:
	if ag != 0 {
		goto aK
	}
	aO = B
	C = r
	ah = at
	goto X
ax:
	ci = *(*int32)(unsafe.Add(a, uint32(d)+44))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 0
	if l2 == 0 {
		goto aO
	}
	fh = *(*int32)(unsafe.Add(a, uint32(d)+52))
	fi = *(*int32)(unsafe.Add(a, uint32(d)+48))
	r = ci
	B = cj
	ag = fh
	at = fi
	goto o
aw:
	eS = m.G5
	if l2 == eS {
		goto aP
	}
	bM = 79
	if l2 == 0 {
		ad = l0
		ao = l1
		ae = b
		ap = bM
		goto h
	}
	eT = m.G1
	eU = m.G15
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	m.Env.PyErr_SetString(m, eV, eT+36591)
	a = m.M
	ad = l0
	ao = l1
	ae = b
	ap = bM
	goto h
aP:
	eW = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[5])))
	bN = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bN {
		bO = a2
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bN + 1
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[5])))
	bO = eY
aQ:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bO
	eZ = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[5])))
	bP = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bP {
		p = a3
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bP + 1
	e0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[5])))
	p = e1
aR:
	bQ = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[1])))
	a4 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[6])))
	e3 = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, e2, a4, e3)
	a = m.M
	if as == 0 {
		goto aS
	}
	bR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bR {
		q = as
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bR + 1
	q = as
Y:
	e7 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e8 = m.G12
	if e7 == e8 {
		goto aT
	}
	R = 0
	bY = -2147483646
	af = q
	bZ = b + 16 | 4
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R
	e9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fa = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fb
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e9
	fc = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[7])))
	if S == 0 {
		b8 = R
		b9 = af
		goto aV
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = b0 + 1
aW:
	k = m.Env.PyObject_Vectorcall(m, af, bZ, bY, S)
	a = m.M
	if R == 0 {
		goto C
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b1 {
		goto C
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b2
	if b2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
C:
	b3 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b3 {
		goto Z
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b4
	if b4 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Z:
	b5 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b5 {
		goto aa
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = b6
	if b6 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aa:
	if k != 0 {
		goto aX
	}
	b7 = 0
	b8 = b7
	b9 = b7
aV:
	aF = 0
	aG = b8
	aH = 92
	aI = b9
	aJ = p
	goto m
aS:
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS == 0 {
		goto aY
	}
	e4 = m.G22
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = m.Env.PyErr_GivenExceptionMatches(m, bS, e5)
	a = m.M
	if e6 == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	bT = Fn999(m, a4)
	a = m.M
	if bT == 0 {
		goto L
	}
	q = bT
	goto Y
aT:
	a5 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bU {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bU + 1
aZ:
	bV = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bV {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bV + 1
a0:
	bW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bW {
		goto ab
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bX
	if bX != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ab:
	R = a6
	bY = 3
	af = a5
	bZ = b + 16
	goto aU
aX:
	ca = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fd = m.G14
	if ca == fd {
		goto a1
	}
	fe = m.G13
	if ca != fe {
		goto a2
	}
a1:
	cb = *(*int32)(unsafe.Add(a, uint32(k)))
	if cb <= 1073741823 {
		goto a3
	}
	aO = p
	C = k
	ah = 0
	goto X
ac:
	if 1073741823 < a7 {
		r = aL
		B = p
		ag = aM
		at = aN
		goto o
	}
	ch = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ch
	if ch != 0 {
		r = aL
		B = p
		ag = aM
		at = aN
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	r = aL
	B = p
	ag = aM
	at = aN
	goto o
a2:
	ce = 0
	cf = 92
	aK = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if aK != 0 {
		goto a4
	}
	aF = k
	aG = ce
	aH = cf
	aI = 0
	aJ = p
	goto m
a3:
	cc = cb + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = cc
	cd = 0
	a7 = cc
	aL = k
	aM = cd
	aN = cd
	goto ac
a4:
	ff = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(ff)+112))
	if cg == 0 {
		aF = k
		aG = ce
		aH = cf
		aI = aK
		aJ = p
		goto m
	}
	fg = *(*int32)(unsafe.Add(a, uint32(k)))
	a7 = fg
	aL = aK
	aM = cg
	aN = -1
	goto ac
aO:
	bE = 0
	bF = 101
	bG = ci
	bH = cj
	goto x
D:
	cx = bb
	h = aO
	l = C
	cy = 0
	cz = ah + 1
	goto M
ad:
	*(*int32)(unsafe.Add(a, uint32(ba))) = cn + 1
	bb = ba
	goto D
aM:
	if ah < ck {
		goto a5
	}
	ai = C
	aj = aO
	goto n
aN:
	fl = *(*int32)(unsafe.Add(a, uint32(C)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(fl+ah<<2)))
	cl = *(*int32)(unsafe.Add(a, uint32(a8)))
	if cl < 1073741824 {
		ba = a8
		cn = cl
		goto ad
	}
	bb = a8
	goto D
a5:
	a9 = *(*int32)(unsafe.Add(a, uint32(C+ah<<2+16)))
	cm = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cm {
		bb = a9
		goto D
	}
	ba = a9
	cn = cm
	goto ad
aL:
	cp = m.Env.PyErr_Occurred(m)
	a = m.M
	if cp == 0 {
		ai = r
		aj = B
		goto n
	}
	fm = m.G25
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = Fn1018(m, cp, fn)
	a = m.M
	if fo == 0 {
		bE = 0
		bF = 92
		bG = r
		bH = B
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	ai = r
	aj = B
	goto n
e:
	eB = 0
	H = l0
	I = l1
	J = E
	K = b
	L = eB
	N = eB
	O = F
	P = l
	Q = G
	goto i
k:
	if al != 0 {
		f = al
		goto N
	}
	E = 0
	F = 92
	G = h
	goto e
a6:
	cJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if cH != 0 {
		goto a7
	}
	cK = cJ
a8:
	fz = m.Env.PyLong_FromLong(m, cK+1)
	a = m.M
	al = fz
	goto k
az:
	fw = m.G10
	if cF != fw {
		goto a9
	}
	hv = *(*float64)(unsafe.Add(a, uint32(h)+8))
	fx = m.Env.PyFloat_FromDouble(m, base.F64_add(hv, float64(1)))
	a = m.M
	al = fx
	goto k
aA:
	cH = bc & 2
	cI = int32(uint32(bc) >> 3)
	if cI == 1 {
		goto a6
	}
	if cI != 2 {
		goto ba
	}
	ht = int64(*(*uint32)(unsafe.Add(a, uint32(h)+16)))
	hu = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	eO = ht<<30 | hu
	if cH != 0 {
		goto bb
	}
	eP = eO
bc:
	fr = m.Env.PyLong_FromLongLong(m, eP+1)
	a = m.M
	al = fr
	goto k
ba:
	fs = m.G26
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+48))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.T0[fu].(func(*base.Module, int32, int32) int32)(m, h, ak)
	a = m.M
	al = fv
	goto k
bb:
	eP = 0 - eO
	goto bc
a9:
	fy = m.Env.PyNumber_Add(m, h, ak)
	a = m.M
	al = fy
	goto k
a7:
	cK = 0 - cJ
	goto a8
p:
	E = 0
	F = 93
	G = f
	goto e
A:
	eA = 0
	H = l0
	I = l1
	J = eA
	K = b
	L = eA
	N = bC
	O = bD
	P = l
	Q = f
	goto i
S:
	E = 0
	F = ez
	G = f
	goto e
b:
	gy = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[5])))
	gz = m.G5
	if U == gz {
		goto ae
	}
	if i == U {
		goto q
	}
	dz = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gA = m.G10
	if dz != gA {
		goto bd
	}
	gB = Fn1117(m, i, U)
	a = m.M
	bw = gB
be:
	dH = 0
	if dH <= bw {
		dJ = bw
		goto af
	}
	E = dH
	F = 97
	G = f
	goto e
f:
	if T != 0 {
		goto a
	}
	gf = *(*int32)(unsafe.Add(a, uint32(d)+16))
	i = gf
	goto b
r:
	T = int32(uint32(aU^-1) >> 31)
	goto f
E:
	if ax == 0 {
		goto a
	}
	if av&2 != 0 {
		goto bf
	}
	c8 = ax
bg:
	aU = c8
	goto r
bh:
	gd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ge = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ax = gd - ge
	goto E
g:
	c7 = 0
	if c7 <= D {
		T = D
		goto f
	}
	E = c7
	F = 93
	G = f
	goto e
F:
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	D = bm
	goto g
j:
	u = m.Env.PyObject_RichCompare(m, c, e, int32(5))
	a = m.M
	if u == 0 {
		goto p
	}
	f8 = m.G18
	if u == f8 {
		goto ag
	}
	f9 = m.G17
	if u == f9 {
		goto ag
	}
	ga = m.G5
	if u != ga {
		goto bi
	}
ag:
	gb = m.G18
	aT = base.B2i32(u == gb)
bj:
	c5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c5 {
		D = aT
		goto g
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c6
	if c6 != 0 {
		D = aT
		goto g
	}
	bl = u
	bm = aT
	goto F
aB:
	fJ = m.G26
	if au != fJ {
		goto bk
	}
	if c == e {
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fK = m.G26
	if cR != fK {
		goto bl
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	be = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if av != be {
		goto bm
	}
	aw = int32(uint32(av) >> 3)
bn:
	if aw == 0 {
		goto a
	}
	if aw == 1 {
		goto bh
	}
	cX = aw<<2 + 8
	bg = c + cX
	bh = aw
	bi = e + cX
bo:
	fL = *(*int32)(unsafe.Add(a, uint32(bg)))
	fM = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = fL - fM
	if uint32(bh) < 2 {
		ax = bj
		goto E
	}
	cY = -4
	if bj == 0 {
		bg = bg + cY
		bh = bh + -1
		bi = bi + cY
		goto bo
	}
	ax = bj
	goto E
aC:
	fC = m.G26
	if cN != fC {
		goto j
	}
	aq = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(bd) {
		goto bp
	}
	fD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if base.F64_ge(aq, base.F64_convert_i32_s(fD*(1-bd&3))) == 0 {
		i = c
		goto b
	}
	goto a
bp:
	if uint64(base.I64_reinterpret_f64(aq)<<1) < 18437736874454810624 {
		goto bq
	}
	if base.F64_ge(aq, float64(0)) == 0 {
		i = c
		goto b
	}
	goto a
bq:
	cO = bd & 3
	if base.F64_ge(aq, float64(0)) == 0 {
		goto br
	}
	if 1 < uint32(cO) {
		goto a
	}
	if base.F64_lt(aq, float64(1.073741824e+09)) != 0 {
		i = c
		goto b
	}
bs:
	s = m.Env.PyObject_RichCompare(m, c, e, int32(5))
	a = m.M
	if s == 0 {
		goto p
	}
	fE = m.G18
	if s == fE {
		goto ah
	}
	fF = m.G17
	if s == fF {
		goto ah
	}
	fG = m.G5
	if s != fG {
		goto bt
	}
ah:
	fH = m.G18
	aR = base.B2i32(s == fH)
bu:
	cP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cP {
		D = aR
		goto g
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cQ
	if cQ == 0 {
		bl = s
		bm = aR
		goto F
	}
	D = aR
	goto g
br:
	if cO == 0 {
		i = c
		goto b
	}
	if base.F64_gt(aq, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto bs
bt:
	fI = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	aR = fI
	goto bu
bk:
	fU = m.G27
	if au != fU {
		goto bv
	}
	if c == e {
		goto a
	}
	fV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fW = m.G27
	if fV != fW {
		goto j
	}
	c2 = m.Env.PyUnicode_Compare(m, c, e)
	a = m.M
	if c2 != -1 {
		goto bw
	}
	fX = m.Env.PyErr_Occurred(m)
	a = m.M
	if fX != 0 {
		goto p
	}
bw:
	T = int32(uint32(c2^-1) >> 31)
	goto f
bl:
	fN = m.G10
	if cR != fN {
		goto j
	}
	ar = *(*float64)(unsafe.Add(a, uint32(e)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(bk) {
		goto bx
	}
	fO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_le(ar, base.F64_convert_i32_s(fO*(1-bk&3))) != 0 {
		goto a
	}
	i = c
	goto b
bm:
	cS = 3
	bf = av & cS
	cT = be & cS
	if !(uint32(bf) <= uint32(cT)) {
		aU = -1
		goto r
	}
	if !(uint32(cT) <= uint32(bf)) {
		aU = 1
		goto r
	}
	cU = 3
	cV = int32(uint32(av) >> (uint(cU) % 32))
	cW = (cV - int32(uint32(be)>>(uint(cU)%32))) * (1 - bf)
	if cW != 0 {
		aU = cW
		goto r
	}
	aw = cV
	goto bn
bx:
	if uint64(base.I64_reinterpret_f64(ar)<<1) < 18437736874454810624 {
		goto by
	}
	if base.F64_le(ar, float64(0)) == 0 {
		i = c
		goto b
	}
	goto a
by:
	cZ = bk & 3
	if base.F64_ge(ar, float64(0)) == 0 {
		goto bz
	}
	if 1 < uint32(cZ) {
		i = c
		goto b
	}
	if base.F64_lt(ar, float64(1.073741824e+09)) != 0 {
		goto a
	}
bA:
	t = m.Env.PyObject_RichCompare(m, c, e, int32(5))
	a = m.M
	if t == 0 {
		goto p
	}
	fP = m.G18
	if t == fP {
		goto ai
	}
	fQ = m.G17
	if t == fQ {
		goto ai
	}
	fR = m.G5
	if t != fR {
		goto bB
	}
ai:
	fS = m.G18
	aS = base.B2i32(t == fS)
bC:
	c0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c0 {
		D = aS
		goto g
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c1
	if c1 == 0 {
		bl = t
		bm = aS
		goto F
	}
	D = aS
	goto g
bz:
	if cZ == 0 {
		goto a
	}
	if base.F64_gt(ar, float64(-1.073741824e+09)) != 0 {
		i = c
		goto b
	}
	goto bA
bB:
	fT = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	aS = fT
	goto bC
bv:
	fY = m.G31
	if au != fY {
		goto bD
	}
	if c == e {
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fZ = m.G31
	if c3 != fZ {
		goto bE
	}
	f0 = Fn1113(m, c, e)
	a = m.M
	T = f0
	goto f
bD:
	f3 = m.G32
	if au != f3 {
		goto j
	}
	if c == e {
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f4 = m.G32
	if c4 != f4 {
		goto bF
	}
	f5 = Fn1115(m, c, e)
	a = m.M
	T = f5
	goto f
bE:
	f1 = m.G32
	if c3 != f1 {
		goto j
	}
	f2 = Fn1114(m, c, e)
	a = m.M
	T = f2
	goto f
bF:
	f6 = m.G31
	if c4 != f6 {
		goto j
	}
	f7 = Fn1116(m, c, e)
	a = m.M
	T = f7
	goto f
bi:
	gc = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	aT = gc
	goto bj
bf:
	c8 = 0 - ax
	goto bg
aj:
	E = 0
	F = 94
	G = f
	goto e
aD:
	db = m.Env.PyErr_Occurred(m)
	a = m.M
	if db == 0 {
		goto bG
	}
	gi = m.G22
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = m.Env.PyErr_GivenExceptionMatches(m, db, gj)
	a = m.M
	if gk == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bG:
	dc = Fn999(m, bn)
	a = m.M
	if dc == 0 {
		goto aj
	}
	v = dc
	goto P
aE:
	gp = m.Env.PyObject_GetAttr(m, v, dd)
	a = m.M
	w = gp
	goto aF
aG:
	bo = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(w)+12))
	di = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < di {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = di + 1
bH:
	dj = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dj {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = dj + 1
bI:
	dk = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dk {
		goto ak
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dl
	if dl != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ak:
	dm = b + 16
	az = bo
	am = bp
	dn = 2
	goto aH
al:
	aX = 97
	aY = 0
	gJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dL = m.Env.PyObject_Size(m, gJ)
	a = m.M
	if dL == -1 {
		bC = aY
		bD = aX
		goto A
	}
	g = m.Env.PyLong_FromSsize_t(m, dL+dK)
	a = m.M
	if g == 0 {
		bC = aY
		bD = aX
		goto A
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+20))
	gK = m.G5
	if j == gK {
		goto bJ
	}
	gL = m.G5
	if g == gL {
		goto G
	}
	dM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 15 < uint32(dM) {
		goto bK
	}
	gM = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dN = gM * (1 - dM&3)
	if dN != 0 {
		goto bL
	}
	dO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dO {
		n = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dO + 1
	n = g
d:
	if n != 0 {
		goto bM
	}
	H = l0
	I = l1
	J = g
	K = b
	L = 0
	N = aY
	O = aX
	P = l
	Q = f
	goto i
q:
	dK = 0
	goto al
af:
	if dJ != 0 {
		dK = 1
		goto al
	}
	goto q
s:
	dJ = base.B2i32(0 < aW)
	goto af
H:
	if aC == 0 {
		goto q
	}
	if aA&2 != 0 {
		goto bN
	}
	dI = aC
bO:
	aW = dI
	goto s
bP:
	gH = *(*int32)(unsafe.Add(a, uint32(i)+12))
	gI = *(*int32)(unsafe.Add(a, uint32(U)+12))
	aC = gH - gI
	goto H
ae:
	gF = m.Env.PyObject_RichCompare(m, i, U, int32(4))
	a = m.M
	gG = Fn1097(m, gF)
	a = m.M
	bw = gG
	goto be
bd:
	gC = m.G26
	if dz != gC {
		goto ae
	}
	aA = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if aA != bq {
		goto bQ
	}
	aB = int32(uint32(aA) >> 3)
bR:
	if aB == 0 {
		goto q
	}
	if aB == 1 {
		goto bP
	}
	dF = aB<<2 + 8
	bs = i + dF
	bt = aB
	bu = U + dF
bS:
	gD = *(*int32)(unsafe.Add(a, uint32(bs)))
	gE = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = gD - gE
	if uint32(bt) < 2 {
		aC = bv
		goto H
	}
	dG = -4
	if bv == 0 {
		bs = bs + dG
		bt = bt + -1
		bu = bu + dG
		goto bS
	}
	aC = bv
	goto H
bQ:
	dA = 3
	br = aA & dA
	dB = bq & dA
	if !(uint32(br) <= uint32(dB)) {
		aW = -1
		goto s
	}
	if !(uint32(dB) <= uint32(br)) {
		aW = 1
		goto s
	}
	dC = 3
	dD = int32(uint32(aA) >> (uint(dC) % 32))
	dE = (dD - int32(uint32(bq)>>(uint(dC)%32))) * (1 - br)
	if dE != 0 {
		aW = dE
		goto s
	}
	aB = dD
	goto bR
bN:
	dI = 0 - aC
	goto bO
bJ:
	g5 = m.G5
	g6 = m.Env.PyNumber_InPlaceAdd(m, g5, g)
	a = m.M
	n = g6
	goto d
G:
	gS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(gS)+48))
	if dV == 0 {
		goto t
	}
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	if dW == 0 {
		goto t
	}
	gT = m.G33
	dX = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, j, g)
	a = m.M
	if gT != dX {
		n = dX
		goto d
	}
	gU = m.G33
	dY = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < dY {
		goto t
	}
	gV = m.G33
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(gV))) = dZ
	if dZ != 0 {
		goto t
	}
	gW = m.G33
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 15659
	gX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(gX)+12))
	gZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gY
	g1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 16
	g2 = m.G15
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_Format(m, g3, g1+125165, b)
	a = m.M
	H = l0
	I = l1
	J = g
	K = b
	L = 0
	N = aY
	O = aX
	P = l
	Q = f
	goto i
am:
	gQ = m.G26
	dT = *(*int32)(unsafe.Add(a, uint32(gQ)+48))
	if dT == 0 {
		goto G
	}
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	if dU == 0 {
		goto G
	}
	gR = m.T0[dU].(func(*base.Module, int32, int32) int32)(m, j, g)
	a = m.M
	n = gR
	goto d
bK:
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if gP&1 == 0 {
		goto am
	}
	dS = *(*int32)(unsafe.Add(a, uint32(j)))
	if dS <= 1073741823 {
		goto bT
	}
	n = j
	goto d
bL:
	dP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(dP) {
		goto am
	}
	gN = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dQ = gN * (1 - dP&3)
	if dQ != 0 {
		goto bU
	}
	dR = *(*int32)(unsafe.Add(a, uint32(j)))
	if dR <= 1073741823 {
		goto bV
	}
	n = j
	goto d
bU:
	gO = m.Env.PyLong_FromSsize_t(m, dQ+dN)
	a = m.M
	n = gO
	goto d
bV:
	*(*int32)(unsafe.Add(a, uint32(j))) = dR + 1
	n = j
	goto d
bT:
	*(*int32)(unsafe.Add(a, uint32(j))) = dS + 1
	n = j
	goto d
bM:
	d0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d0 {
		goto an
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d1
	if d1 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
an:
	bx = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = n
	d2 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < d2 {
		goto ao
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = d3
	if d3 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
ao:
	aZ = 0
	g7 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	g8 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	d4 = Fn1107(m, g7, g8)
	a = m.M
	if !(aZ <= d4) {
		E = aZ
		F = 98
		G = f
		goto e
	}
	if d4 == 0 {
		goto bW
	}
	d5 = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[1])))
	by = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[2])))
	ha = *(*int32)(unsafe.Add(a, uint32(by)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, g9, by, ha)
	a = m.M
	if aD == 0 {
		goto bX
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < d6 {
		x = aD
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = d6 + 1
	x = aD
ap:
	he = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[3])))
	hf = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(hf)+72))
	if ea == 0 {
		goto bY
	}
	hg = m.T0[ea].(func(*base.Module, int32, int32) int32)(m, x, d9)
	a = m.M
	y = hg
bZ:
	eb = 99
	if y != 0 {
		goto b0
	}
	H = l0
	I = l1
	J = aZ
	K = b
	L = x
	N = 0
	O = eb
	P = l
	Q = f
	goto i
aq:
	E = aZ
	F = 99
	G = f
	goto e
bW:
	bB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ev = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ev {
		ew = bB
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = ev + 1
	hq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ew = hq
b1:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = cy
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cz
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a1 == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ex = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ex {
		goto I
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ey
	if ey != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bK = b
	bL = ew
	goto K
bX:
	d7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d7 == 0 {
		goto b2
	}
	hb = m.G22
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = m.Env.PyErr_GivenExceptionMatches(m, d7, hc)
	a = m.M
	if hd == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b2:
	d8 = Fn999(m, by)
	a = m.M
	if d8 == 0 {
		goto aq
	}
	x = d8
	goto ap
bY:
	hh = m.Env.PyObject_GetAttr(m, x, d9)
	a = m.M
	y = hh
	goto bZ
b0:
	ec = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ec {
		goto ar
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ed
	if ed != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ar:
	hi = *(*int32)(unsafe.Add(a, uint32(y)+4))
	hj = m.G12
	if hi == hj {
		goto b3
	}
	ei = b + 20
	an = 0
	aE = y
	ej = -2147483647
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = an
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hl
	a0 = Fn986(m, aE, ei, ej)
	a = m.M
	if an == 0 {
		goto J
	}
	ek = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ek {
		goto J
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = el
	if el != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
J:
	em = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < em {
		goto as
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = en
	if en != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
as:
	if a0 == 0 {
		ez = eb
		goto S
	}
	eo = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eo {
		goto at
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ep
	if ep != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
at:
	hm = m.G5
	eq = *(*int32)(unsafe.Add(a, uint32(hm)))
	if 1073741823 < eq {
		goto b5
	}
	hn = m.G5
	*(*int32)(unsafe.Add(a, uint32(hn))) = eq + 1
b5:
	er = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < er {
		goto au
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = es
	if es != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
au:
	et = *(*int32)(unsafe.Add(a, uint32(l)))
	ho = m.G5
	if 1073741823 < et {
		o = l0
		z = b
		A = ho
		goto c
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eu
	hp = m.G5
	if eu == 0 {
		goto aJ
	}
	o = l0
	z = b
	A = hp
	goto c
b3:
	bz = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ee {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = ee + 1
b6:
	ef = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ef {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = ef + 1
b7:
	eg = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eg {
		goto av
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eh
	if eh != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
av:
	ei = b + 16
	an = bA
	aE = bz
	ej = 2
	goto b4
}
func Fn2433(m *base.Module) int32 {
	a := m.M
	var bp, b, an, c, w, bq, br, bs, bt, bu, bv, ao, x, bw, bx, by int32
	var bz, bA, bB, ap, y, bC, bD, bE, bF, bG, bH, aq, K, bI, bJ, bK int32
	var bL, bM, ar, z, bN, bO, bP, bQ, bR, bS, as, p, bT, bU, bV, bW int32
	var bX, bY, bZ, at, i, b0, b1, b2, b3, b4, b5, b6, b7, au, q, b8 int32
	var b9, ca, cb, cc, cd, ce, av, A, cf, cg, ch, ci, cj, ck, aw, L int32
	var cl, cm, cn, co, cp, ax, r, cq, cr, cs, ct, cu, cv, cw, ay, f int32
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, az, N, cG, cH, cI, cJ, cK int32
	var aA, s, cL, cM, cN, cO, cP, cQ, aB, O, cR, cS, cT, cU, cV, aC int32
	var P, cW, cX, cY, cZ, c0, aD, Q, c1, c2, c3, c4, c5, aE, j, c6 int32
	var c7, c8, c9, da, db, dc, dd, aF, B, de, df, dg, dh, di, dj, aG int32
	var C, dk, dl, dm, dn, do, dp, aH, R, dq, dr, ds, dt, du, aI, S int32
	var dv, dw, dx, dy, dz, aJ, k, dA, dB, dC, dD, dE, dF, dG, dH, aK int32
	var l, dI, dJ, dK, dL, dM, dN, dO, dP, aL, g, dQ, dR, dS, dT, dU int32
	var dV, dW, dX, dY, aM, n, dZ, d0, d1, d2, d3, d4, d5, d6, aN, D int32
	var d7, aO, d8, d9, ea, eb, aP, d, ec, ed, ee, ef, eg, eh, ei, ej int32
	var ek, el, em, en, aQ, T, eo, ep, eq, er, es, aR, U, et, eu, ev int32
	var ew, ex, aS, V, ey, ez, eA, eB, eC, aT, W, eD, eE, eF, eG, eH int32
	var aU, e, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, aV, X, eT int32
	var eU, eV, eW, eX, aW, Y, eY, eZ, e0, e1, e2, aX, Z, e3, e4, e5 int32
	var e6, e7, aY, aa, e8, e9, fa, fb, fc, aZ, ab, fd, fe, ff, fg, fh int32
	var a0, ac, fi, fj, fk, fl, fm, a1, ad, fn, fo, fp, fq, fr, a2, E int32
	var fs, ft, fu, fv, fw, fx, a3, F, fy, fz, fA, fB, fC, fD, a4, ae int32
	var fE, fF, fG, fH, fI, a5, G, fJ, fK, fL, fM, fN, fO, a6, af, fP int32
	var fQ, fR, fS, fT, a7, ag, fU, fV, fW, fX, fY, a8, H, fZ, f0, f1 int32
	var f2, f3, f4, a9, I, f5, f6, f7, f8, f9, ga, ba, t, gb, gc, gd int32
	var ge, gf, gg, gh, bb, o, gi, gj, gk, gl, gm, gn, gp, gq, bc, u int32
	var gr, gs, gt, gu, gv, gw, gx, bd, J, gy, gz, gA, gB, gC, gD, be int32
	var v, gE, gF, gG, gH, gI, gJ, gK, bf, h, gL, gM, gN, gO, gP, gQ int32
	var gR, gS, gT, bg, ah, gU, gV, gW, gX, gY, bh, ai, gZ, g0, g1, g2 int32
	var g3, bi, aj, g4, g5, g6, g7, g8, bj, bk, bl, al, bm, am, bn, bo int32
	var ak int32
	var g9 int64
	bp = m.G0
	b = bp - 272
	m.G0 = b
	an = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		ak = an
		goto b
	}
	w = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[12])))
	bu = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[13])))
	bv = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[14])))
	ao = Fn2452(m, b+236, b+240, bt, bu, bv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[15]))) = ao
	if ao == 0 {
		goto a
	}
	x = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[12])))
	bA = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[17])))
	bB = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[18])))
	ap = Fn2452(m, b+232, b+240, bz, bA, bB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[19]))) = ap
	if ap == 0 {
		goto a
	}
	y = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[12])))
	bG = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[23])))
	bH = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[24])))
	aq = Fn2452(m, b+228, b+240, bF, bG, bH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[25]))) = aq
	if aq == 0 {
		goto a
	}
	K = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[12])))
	bL = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[27])))
	bM = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[28])))
	ar = Fn2452(m, b+224, b+240, bK, bL, bM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[29]))) = ar
	if ar == 0 {
		goto a
	}
	z = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[12])))
	bR = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[32])))
	bS = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[33])))
	as = Fn2452(m, b+220, b+240, bQ, bR, bS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[34]))) = as
	if as == 0 {
		goto a
	}
	p = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[12])))
	bY = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[36])))
	bZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[37])))
	at = Fn2452(m, b+216, b+240, bX, bY, bZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[38]))) = at
	if at == 0 {
		goto a
	}
	i = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[12])))
	b6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[42])))
	b7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[43])))
	au = Fn2452(m, b+212, b+240, b5, b6, b7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[44]))) = au
	if au == 0 {
		goto a
	}
	q = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[12])))
	cd = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[47])))
	ce = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[48])))
	av = Fn2452(m, b+208, b+240, cc, cd, ce, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[49]))) = av
	if av == 0 {
		goto a
	}
	A = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[12])))
	cj = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[51])))
	ck = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[52])))
	aw = Fn2452(m, b+204, b+240, ci, cj, ck, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[53]))) = aw
	if aw == 0 {
		goto a
	}
	L = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[12])))
	co = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[55])))
	cp = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[56])))
	ax = Fn2452(m, b+200, b+240, cn, co, cp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[57]))) = ax
	if ax == 0 {
		goto a
	}
	r = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[12])))
	cv = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[61])))
	cw = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[62])))
	ay = Fn2452(m, b+196, b+240, cu, cv, cw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[63]))) = ay
	if ay == 0 {
		goto a
	}
	f = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[12])))
	cE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[67])))
	cF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[68])))
	az = Fn2452(m, b+192, b+240, cD, cE, cF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[69]))) = az
	if az == 0 {
		goto a
	}
	N = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[12])))
	cJ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[71])))
	cK = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[72])))
	aA = Fn2452(m, b+188, b+240, cI, cJ, cK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[73]))) = aA
	if aA == 0 {
		goto a
	}
	s = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cL
	g9 = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = g9
	cM = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[12])))
	cP = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[77])))
	cQ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[78])))
	aB = Fn2452(m, b+184, b+240, cO, cP, cQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[79]))) = aB
	if aB == 0 {
		goto a
	}
	O = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[12])))
	cU = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[82])))
	cV = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[83])))
	aC = Fn2452(m, b+180, b+240, cT, cU, cV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[84]))) = aC
	if aC == 0 {
		goto a
	}
	P = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[12])))
	cZ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[86])))
	c0 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[87])))
	aD = Fn2452(m, b+176, b+240, cY, cZ, c0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[88]))) = aD
	if aD == 0 {
		goto a
	}
	Q = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[12])))
	c4 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[90])))
	c5 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[91])))
	aE = Fn2452(m, b+172, b+240, c3, c4, c5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[92]))) = aE
	if aE == 0 {
		goto a
	}
	j = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = da
	db = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[12])))
	dc = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[95])))
	dd = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[96])))
	aF = Fn2452(m, b+168, b+240, db, dc, dd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[97]))) = aF
	if aF == 0 {
		goto a
	}
	B = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = de
	df = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[12])))
	di = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[100])))
	dj = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[101])))
	aG = Fn2452(m, b+164, b+240, dh, di, dj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[102]))) = aG
	if aG == 0 {
		goto a
	}
	C = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[12])))
	do = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[104])))
	dp = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[105])))
	aH = Fn2452(m, b+160, b+240, dn, do, dp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[106]))) = aH
	if aH == 0 {
		goto a
	}
	R = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[12])))
	dt = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[108])))
	du = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[109])))
	aI = Fn2452(m, b+156, b+240, ds, dt, du, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[110]))) = aI
	if aI == 0 {
		goto a
	}
	S = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[12])))
	dy = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[112])))
	dz = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[113])))
	aJ = Fn2452(m, b+152, b+240, dx, dy, dz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[114]))) = aJ
	if aJ == 0 {
		goto a
	}
	k = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[12])))
	dG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[117])))
	dH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[118])))
	aK = Fn2452(m, b+148, b+240, dF, dG, dH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[119]))) = aK
	if aK == 0 {
		goto a
	}
	l = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[12])))
	dO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[122])))
	dP = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[123])))
	aL = Fn2452(m, b+144, b+240, dN, dO, dP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[124]))) = aL
	if aL == 0 {
		goto a
	}
	g = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[12])))
	dX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[127])))
	dY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[128])))
	aM = Fn2452(m, b+140, b+240, dW, dX, dY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[129]))) = aM
	if aM == 0 {
		goto a
	}
	n = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[12])))
	d5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[131])))
	d6 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[132])))
	aN = Fn2452(m, b+136, b+240, d4, d5, d6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[133]))) = aN
	if aN == 0 {
		goto a
	}
	D = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = d7
	aO = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aO
	d8 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[12])))
	ea = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[135])))
	eb = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[136])))
	aP = Fn2452(m, b+132, b+240, d9, ea, eb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[137]))) = aP
	if aP == 0 {
		goto a
	}
	d = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	el = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[142])))
	em = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[143])))
	en = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = en
	aQ = Fn2452(m, b+128, b+240, ek, el, em, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[145]))) = aQ
	if aQ == 0 {
		goto a
	}
	T = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[12])))
	er = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[82])))
	es = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[147])))
	aR = Fn2452(m, b+124, b+240, eq, er, es, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[148]))) = aR
	if aR == 0 {
		goto a
	}
	U = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[12])))
	ew = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[150])))
	ex = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[151])))
	aS = Fn2452(m, b+120, b+240, ev, ew, ex, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[152]))) = aS
	if aS == 0 {
		goto a
	}
	V = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[12])))
	eB = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[154])))
	eC = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[155])))
	aT = Fn2452(m, b+116, b+240, eA, eB, eC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[156]))) = aT
	if aT == 0 {
		goto a
	}
	W = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[12])))
	eG = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[158])))
	eH = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[159])))
	aU = Fn2452(m, b+112, b+240, eF, eG, eH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[160]))) = aU
	if aU == 0 {
		goto a
	}
	e = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[12])))
	eQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[167])))
	eR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[168])))
	eS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eS
	aV = Fn2452(m, b+108, b+240, eP, eQ, eR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[170]))) = aV
	if aV == 0 {
		goto a
	}
	X = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[12])))
	eW = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[172])))
	eX = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[173])))
	aW = Fn2452(m, b+104, b+240, eV, eW, eX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[174]))) = aW
	if aW == 0 {
		goto a
	}
	Y = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[12])))
	e1 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[161])))
	e2 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[176])))
	aX = Fn2452(m, b+100, b+240, e0, e1, e2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[177]))) = aX
	if aX == 0 {
		goto a
	}
	Z = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[12])))
	e6 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[162])))
	e7 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[179])))
	aY = Fn2452(m, b+96, b+240, e5, e6, e7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[180]))) = aY
	if aY == 0 {
		goto a
	}
	aa = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[12])))
	fb = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[163])))
	fc = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[182])))
	aZ = Fn2452(m, b+92, b+240, fa, fb, fc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[183]))) = aZ
	if aZ == 0 {
		goto a
	}
	ab = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[12])))
	fg = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[164])))
	fh = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[185])))
	a0 = Fn2452(m, b+88, b+240, ff, fg, fh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[186]))) = a0
	if a0 == 0 {
		goto a
	}
	ac = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[12])))
	fl = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[165])))
	fm = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[185])))
	a1 = Fn2452(m, b+84, b+240, fk, fl, fm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[188]))) = a1
	if a1 == 0 {
		goto a
	}
	ad = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[12])))
	fq = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[166])))
	fr = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[176])))
	a2 = Fn2452(m, b+80, b+240, fp, fq, fr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[190]))) = a2
	if a2 == 0 {
		goto a
	}
	E = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[12])))
	fw = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[193])))
	fx = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[194])))
	a3 = Fn2452(m, b+76, b+240, fv, fw, fx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[195]))) = a3
	if a3 == 0 {
		goto a
	}
	F = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[12])))
	fC = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[197])))
	fD = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[198])))
	a4 = Fn2452(m, b+72, b+240, fB, fC, fD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[199]))) = a4
	if a4 == 0 {
		goto a
	}
	ae = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[12])))
	fH = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[117])))
	fI = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[201])))
	a5 = Fn2452(m, b+68, b+240, fG, fH, fI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[202]))) = a5
	if a5 == 0 {
		goto a
	}
	G = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[12])))
	fN = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[95])))
	fO = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[204])))
	a6 = Fn2452(m, b+64, b+240, fM, fN, fO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[205]))) = a6
	if a6 == 0 {
		goto a
	}
	af = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[12])))
	fS = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[27])))
	fT = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[207])))
	a7 = Fn2452(m, b+60, b+240, fR, fS, fT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[208]))) = a7
	if a7 == 0 {
		goto a
	}
	ag = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[12])))
	fX = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[55])))
	fY = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[210])))
	a8 = Fn2452(m, b+56, b+240, fW, fX, fY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[211]))) = a8
	if a8 == 0 {
		goto a
	}
	H = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[12])))
	f3 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[23])))
	f4 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[213])))
	a9 = Fn2452(m, b+52, b+240, f2, f3, f4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[214]))) = a9
	if a9 == 0 {
		goto a
	}
	I = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[12])))
	f9 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[32])))
	ga = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[216])))
	ba = Fn2452(m, b+48, b+240, f8, f9, ga, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[217]))) = ba
	if ba == 0 {
		goto a
	}
	t = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[12])))
	gg = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[36])))
	gh = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[219])))
	bb = Fn2452(m, b+44, b+240, gf, gg, gh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[220]))) = bb
	if bb == 0 {
		goto a
	}
	o = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[12])))
	gp = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[42])))
	gq = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[222])))
	bc = Fn2452(m, b+40, b+240, gn, gp, gq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[223]))) = bc
	if bc == 0 {
		goto a
	}
	u = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[12])))
	gw = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[47])))
	gx = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[225])))
	bd = Fn2452(m, b+36, b+240, gv, gw, gx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[226]))) = bd
	if bd == 0 {
		goto a
	}
	J = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[12])))
	gC = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[51])))
	gD = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[228])))
	be = Fn2452(m, b+32, b+240, gB, gC, gD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[229]))) = be
	if be == 0 {
		goto a
	}
	v = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[12])))
	gJ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[61])))
	gK = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[231])))
	bf = Fn2452(m, b+28, b+240, gI, gJ, gK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[232]))) = bf
	if bf == 0 {
		goto a
	}
	h = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[12])))
	gS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[67])))
	gT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[234])))
	bg = Fn2452(m, b+24, b+240, gR, gS, gT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[235]))) = bg
	if bg == 0 {
		goto a
	}
	ah = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[12])))
	gX = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[117])))
	gY = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[237])))
	bh = Fn2452(m, b+20, b+240, gW, gX, gY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[238]))) = bh
	if bh == 0 {
		goto a
	}
	ai = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[12])))
	g2 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[240])))
	g3 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[241])))
	bi = Fn2452(m, b+16, b+240, g1, g2, g3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[242]))) = bi
	if bi == 0 {
		goto a
	}
	aj = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[12])))
	g7 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[244])))
	g8 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[245])))
	bj = Fn2452(m, b+12, b+240, g6, g7, g8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[246]))) = bj
	if bj == 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bk {
		ak = 0
		goto b
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bl
	al = 0
	if bl == al {
		bo = al
		goto c
	}
	ak = al
b:
	m.G0 = b + 272
	return ak
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ak = bo
	goto b
a:
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bm {
		ak = an
		goto b
	}
	am = -1
	bn = bm + am
	*(*int32)(unsafe.Add(a, uint32(c))) = bn
	if bn != 0 {
		ak = am
		goto b
	}
	bo = am
	goto c
}
func Fn4097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, ad, b, z, q, r, A, s, B, t, C, u, ae, af, D, ag int32
	var E, ah, F, e, ai, v, aj, f, G, w, x, H, g, I, ak, J int32
	var al, K, c, am, L, N, an, ao, ap, h, aq, d, i, ar, as, y int32
	var O, P, Q, j, R, S, T, U, V, k, at, au, av, l, W, X int32
	var n, Y, Z, o, aa, ab, ac int32
	var aw, ax int64
	_, _, _ = am, ap, av
	p = 0
	ad = m.G0
	b = ad - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	z = m.G1
	aw = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	if l3 == p {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 45932
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + 27635
	am = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto r
	}
	L = c + 6745
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	if l2 < 2 {
		goto t
	}
	N = 3
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, c+124861, b)
	a = m.M
a:
	n = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if n == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Z
	if Z != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if o == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto e
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	ac = m.G1
	Fn3936(m, ac+45880, 408, ac+2454)
	a = m.M
f:
	m.G0 = b + 96
	return 0
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if l == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 45932
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 27635
	at = m.G15
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, k+124861, b+32)
	a = m.M
	goto c
n:
	ar = m.G44
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	y = 0
	Fn3969(m, as, y, y)
	a = m.M
	O = m.G1
	Fn3936(m, O+45880, 414, O+2454)
	a = m.M
	if d == y {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto g
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if j == 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < R {
		goto h
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = S
	if S != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto f
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	if U != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto f
b:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	d = aq
	i = h
	goto n
i:
	switch l2 + -2 {
	case 0:
		w = p
		goto o
	case 1:
		goto v
	default:
		goto q
	}
j:
	u = 0
	ae = m.G1
	af = Fn4020(m, l3, l1+l2<<2, b+64, u, b+80, l2, q, ae+45932, u)
	a = m.M
	if af < u {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if D != 0 {
		e = D
		goto w
	}
	ag = m.G17
	E = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < E {
		goto x
	}
	ah = m.G17
	*(*int32)(unsafe.Add(a, uint32(ah))) = E + 1
x:
	F = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	e = F
w:
	if 1 < uint32(l2) {
		h = e
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if ai == 0 {
		V = l2
		goto m
	}
	v = l2 + 1
	if v == 2 {
		h = e
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b+80+v<<2)))
	if aj == 0 {
		V = v
		goto m
	}
	h = e
	goto b
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	goto j
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto k
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	goto l
o:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	if w != 0 {
		d = g
		i = w
		goto n
	}
	ak = m.G17
	J = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < J {
		goto D
	}
	al = m.G17
	*(*int32)(unsafe.Add(a, uint32(al))) = J + 1
D:
	K = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	h = K
	goto b
v:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = G + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	w = f
	goto o
r:
	L = c + 7219
	goto s
t:
	N = 2
	goto u
}
func Fn5654(m *base.Module) int32 {
	a := m.M
	var cP, b, af, cQ, ag, ah, cR, ai, aj, ak, cS, al, am, cT, an, y int32
	var cU, cV, ao, q, cW, cX, cY, ap, aq, cZ, ar, as, c0, at, z, c1 int32
	var c2, au, A, c3, c4, av, k, c5, c6, c7, c8, aw, B, c9, da, ax int32
	var C, db, dc, ay, D, dd, de, az, aA, df, aB, E, dg, dh, aC, aD int32
	var di, aE, F, dj, aF, aG, dk, aH, G, dl, dm, aI, r, dn, do, dp int32
	var aJ, aK, dq, aL, aM, dr, aN, aO, ds, aP, H, dt, du, aQ, s, dv int32
	var dw, dx, aR, aS, dy, aT, aU, dz, aV, d, dA, dB, dC, dD, dE, dF int32
	var dG, aW, l, dH, dI, dJ, dK, aX, f, dL, dM, dN, dO, dP, dQ, aY int32
	var aZ, dR, a0, a1, dS, a2, g, dT, dU, dV, dW, dX, dY, a3, h, dZ int32
	var d0, d1, d2, d3, d4, a4, c, d5, d6, d7, d8, d9, ea, eb, a5, a6 int32
	var ec, a7, I, ed, ee, a8, J, ef, eg, a9, ba, eh, bb, bc, ei, bd int32
	var be, ej, bf, bg, ek, bh, i, el, em, en, eo, ep, eq, bi, bj, er int32
	var bk, bl, es, bm, bn, et, bo, K, eu, ev, bp, n, ew, ex, ey, ez int32
	var bq, br, eA, bs, L, eB, eC, bt, bu, eD, bv, t, eE, eF, eG, bw int32
	var N, eH, eI, bx, u, eJ, eK, eL, by, O, eM, eN, bz, bA, eO, bB int32
	var P, eP, eQ, bC, e, eR, eS, eT, eU, eV, eW, eX, bD, v, eY, eZ int32
	var e0, bE, bF, e1, bG, Q, e2, e3, bH, w, e4, e5, bI, bJ, e6, bK int32
	var bL, e7, bM, bN, e8, bO, o, e9, fa, fb, fc, bP, bQ, fd, bR, p int32
	var fe, ff, fg, fh, bS, fi, bT, fj, bU, x, fk, fl, fm, bV, R, fn int32
	var fo, bW, S, fp, fq, bX, T, fr, bY, U, fs, ft, bZ, b0, fu, b1 int32
	var fv, b2, fw, b3, V, fx, fy, b4, W, fz, fA, b5, b6, b7, b8, fB int32
	var b9, fC, ca, fD, cb, fE, cc, fF, cd, fG, ce, fH, cf, fI, cg, fJ int32
	var ch, fK, ci, fL, cj, fM, ck, fN, cl, fO, cm, fP, cn, fQ, co, fR int32
	var cp, fS, cq, fT, cr, fU, cs, fV, ct, fW, cu, fX, cv, fY, cw, fZ int32
	var cx, j, f0, f1, f2, f3, f4, f5, cy, cz, cA, f6, f7, cB, f8, f9 int32
	var cC, ga, gb, cD, X, gc, gd, cE, Y, ge, gf, cF, Z, gg, gh, cG int32
	var aa, gi, gj, cH, ab, gk, gl, cI, ac, gm, gn, cJ, ad, gp, gq, cK int32
	var ae, gr, gs, cL, cM, gt, cN, cO int32
	var gu, gv, gw, gx, gy, gz int64
	cP = m.G0
	b = cP - 48
	m.G0 = b
	af = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cQ
	ag = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[250]))) = ag
	if ag == 0 {
		goto a
	}
	ah = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[251])))
	ai = m.G5
	aj = m.Env.PySlice_New(m, ai, cR, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[252]))) = aj
	if aj == 0 {
		goto a
	}
	ak = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cS
	al = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[254]))) = al
	if al == 0 {
		goto a
	}
	am = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cT
	an = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[256]))) = an
	if an == 0 {
		goto a
	}
	y = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cV
	ao = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[259]))) = ao
	if ao == 0 {
		goto a
	}
	q = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cY
	ap = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[261]))) = ap
	if ap == 0 {
		goto a
	}
	aq = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cZ
	ar = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[263]))) = ar
	if ar == 0 {
		goto a
	}
	as = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c0
	at = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[264]))) = at
	if at == 0 {
		goto a
	}
	z = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c2
	au = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[267]))) = au
	if au == 0 {
		goto a
	}
	A = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c4
	av = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[269]))) = av
	if av == 0 {
		goto a
	}
	k = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c8
	aw = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[272]))) = aw
	if aw == 0 {
		goto a
	}
	B = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c9
	da = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = da
	ax = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[275]))) = ax
	if ax == 0 {
		goto a
	}
	C = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b))) = db
	dc = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dc
	ay = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[277]))) = ay
	if ay == 0 {
		goto a
	}
	D = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dd
	de = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = de
	az = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[280]))) = az
	if az == 0 {
		goto a
	}
	aA = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b))) = df
	aB = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[282]))) = aB
	if aB == 0 {
		goto a
	}
	E = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dh
	aC = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[285]))) = aC
	if aC == 0 {
		goto a
	}
	aD = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b))) = di
	aE = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[287]))) = aE
	if aE == 0 {
		goto a
	}
	F = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dj
	gu = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[289])))
	*(*int64)(unsafe.Add(a, uint32(b))) = gu
	aF = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[290]))) = aF
	if aF == 0 {
		goto a
	}
	aG = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dk
	aH = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[292]))) = aH
	if aH == 0 {
		goto a
	}
	G = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dm
	aI = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[294]))) = aI
	if aI == 0 {
		goto a
	}
	r = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dn
	do = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dp
	aJ = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[295]))) = aJ
	if aJ == 0 {
		goto a
	}
	aK = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dq
	aL = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[296]))) = aL
	if aL == 0 {
		goto a
	}
	aM = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dr
	aN = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[298]))) = aN
	if aN == 0 {
		goto a
	}
	aO = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ds
	aP = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[300]))) = aP
	if aP == 0 {
		goto a
	}
	H = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dt
	du = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = du
	aQ = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[303]))) = aQ
	if aQ == 0 {
		goto a
	}
	s = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dx
	aR = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[307]))) = aR
	if aR == 0 {
		goto a
	}
	aS = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dy
	aT = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[309]))) = aT
	if aT == 0 {
		goto a
	}
	aU = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dz
	aV = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[311]))) = aV
	if aV == 0 {
		goto a
	}
	d = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dG
	aW = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[317]))) = aW
	if aW == 0 {
		goto a
	}
	l = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dK
	aX = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[322]))) = aX
	if aX == 0 {
		goto a
	}
	f = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dQ
	aY = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[323]))) = aY
	if aY == 0 {
		goto a
	}
	aZ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dR
	a0 = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[325]))) = a0
	if a0 == 0 {
		goto a
	}
	a1 = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dS
	a2 = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[327]))) = a2
	if a2 == 0 {
		goto a
	}
	g = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dY
	a3 = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[332]))) = a3
	if a3 == 0 {
		goto a
	}
	h = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d4
	a4 = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[334]))) = a4
	if a4 == 0 {
		goto a
	}
	c = m.G1
	gv = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[335])))
	*(*int64)(unsafe.Add(a, uint32(b))) = gv
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eb
	a5 = m.Env.PyTuple_FromArray(m, b, int32(9))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[337]))) = a5
	if a5 == 0 {
		goto a
	}
	a6 = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ec
	a7 = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[339]))) = a7
	if a7 == 0 {
		goto a
	}
	I = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ee
	a8 = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[341]))) = a8
	if a8 == 0 {
		goto a
	}
	J = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eg
	a9 = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[344]))) = a9
	if a9 == 0 {
		goto a
	}
	ba = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eh
	bb = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[346]))) = bb
	if bb == 0 {
		goto a
	}
	bc = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ei
	bd = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[348]))) = bd
	if bd == 0 {
		goto a
	}
	be = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ej
	bf = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[349]))) = bf
	if bf == 0 {
		goto a
	}
	bg = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ek
	bh = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[351]))) = bh
	if bh == 0 {
		goto a
	}
	i = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b))) = el
	em = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = em
	en = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eq
	bi = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[354]))) = bi
	if bi == 0 {
		goto a
	}
	bj = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b))) = er
	bk = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[356]))) = bk
	if bk == 0 {
		goto a
	}
	bl = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b))) = es
	bm = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[358]))) = bm
	if bm == 0 {
		goto a
	}
	bn = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b))) = et
	bo = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[359]))) = bo
	if bo == 0 {
		goto a
	}
	K = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ev
	bp = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[362]))) = bp
	if bp == 0 {
		goto a
	}
	n = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ez
	bq = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[363]))) = bq
	if bq == 0 {
		goto a
	}
	br = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eA
	bs = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[365]))) = bs
	if bs == 0 {
		goto a
	}
	L = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eC
	bt = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[366]))) = bt
	if bt == 0 {
		goto a
	}
	bu = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eD
	bv = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[368]))) = bv
	if bv == 0 {
		goto a
	}
	t = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eG
	bw = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[369]))) = bw
	if bw == 0 {
		goto a
	}
	N = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eI
	bx = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[371]))) = bx
	if bx == 0 {
		goto a
	}
	u = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eL
	by = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[372]))) = by
	if by == 0 {
		goto a
	}
	O = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eN
	bz = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[373]))) = bz
	if bz == 0 {
		goto a
	}
	bA = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eO
	bB = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[375]))) = bB
	if bB == 0 {
		goto a
	}
	P = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eQ
	bC = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[377]))) = bC
	if bC == 0 {
		goto a
	}
	e = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eX
	bD = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[380]))) = bD
	if bD == 0 {
		goto a
	}
	v = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e0
	bE = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[384]))) = bE
	if bE == 0 {
		goto a
	}
	bF = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e1
	bG = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[385]))) = bG
	if bG == 0 {
		goto a
	}
	Q = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e3
	bH = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[386]))) = bH
	if bH == 0 {
		goto a
	}
	w = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e4
	gw = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[388])))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = gw
	e5 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e5
	bI = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[390]))) = bI
	if bI == 0 {
		goto a
	}
	bJ = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e6
	bK = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[391]))) = bK
	if bK == 0 {
		goto a
	}
	bL = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e7
	bM = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[392]))) = bM
	if bM == 0 {
		goto a
	}
	bN = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e8
	bO = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[394]))) = bO
	if bO == 0 {
		goto a
	}
	o = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fc
	bP = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[395]))) = bP
	if bP == 0 {
		goto a
	}
	bQ = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fd
	bR = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[397]))) = bR
	if bR == 0 {
		goto a
	}
	p = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fh
	bS = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[399]))) = bS
	if bS == 0 {
		goto a
	}
	fi = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fi
	bT = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fj
	bU = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[400]))) = bU
	if bU == 0 {
		goto a
	}
	x = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fm
	bV = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[401]))) = bV
	if bV == 0 {
		goto a
	}
	R = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fo
	bW = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[403]))) = bW
	if bW == 0 {
		goto a
	}
	S = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fq
	bX = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[405]))) = bX
	if bX == 0 {
		goto a
	}
	T = m.G1
	gx = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[406])))
	*(*int64)(unsafe.Add(a, uint32(b))) = gx
	fr = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fr
	bY = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[408]))) = bY
	if bY == 0 {
		goto a
	}
	U = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ft
	bZ = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[409]))) = bZ
	if bZ == 0 {
		goto a
	}
	b0 = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fu
	b1 = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[411]))) = b1
	if b1 == 0 {
		goto a
	}
	fv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fv
	b2 = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[412])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fw
	b3 = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[413]))) = b3
	if b3 == 0 {
		goto a
	}
	V = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fy
	b4 = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[414]))) = b4
	if b4 == 0 {
		goto a
	}
	W = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[415])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fA
	b5 = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[417]))) = b5
	if b5 == 0 {
		goto a
	}
	b6 = m.G1
	gy = *(*int64)(unsafe.Add(a, uint32(b6)+uint32(_consts[415])))
	*(*int64)(unsafe.Add(a, uint32(b))) = gy
	b7 = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[418]))) = b7
	if b7 == 0 {
		goto a
	}
	b8 = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fB
	b9 = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[420]))) = b9
	if b9 == 0 {
		goto a
	}
	fC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fC
	ca = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fD
	cb = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[421]))) = cb
	if cb == 0 {
		goto a
	}
	fE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fE
	cc = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fF
	cd = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[422]))) = cd
	if cd == 0 {
		goto a
	}
	fG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fG
	ce = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fH
	cf = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[423]))) = cf
	if cf == 0 {
		goto a
	}
	fI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fI
	cg = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fJ
	ch = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[424]))) = ch
	if ch == 0 {
		goto a
	}
	fK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fK
	ci = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[425])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fL
	cj = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[426]))) = cj
	if cj == 0 {
		goto a
	}
	fM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fM
	ck = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[427])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fN
	cl = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[428]))) = cl
	if cl == 0 {
		goto a
	}
	fO = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fO
	cm = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[429])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fP
	cn = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[430]))) = cn
	if cn == 0 {
		goto a
	}
	fQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fQ
	co = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fR
	cp = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[431]))) = cp
	if cp == 0 {
		goto a
	}
	fS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fS
	cq = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fT
	cr = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[432]))) = cr
	if cr == 0 {
		goto a
	}
	fU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fU
	cs = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fV
	ct = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[433]))) = ct
	if ct == 0 {
		goto a
	}
	fW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fW
	cu = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[434])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fX
	cv = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[435]))) = cv
	if cv == 0 {
		goto a
	}
	fY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fY
	cw = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fZ
	cx = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[436]))) = cx
	if cx == 0 {
		goto a
	}
	j = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[437])))
	*(*int32)(unsafe.Add(a, uint32(b))) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[438])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[439])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[440])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[441])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[442])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f5
	cy = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[443]))) = cy
	if cy == 0 {
		goto a
	}
	cz = m.G1
	gz = *(*int64)(unsafe.Add(a, uint32(cz)+uint32(_consts[444])))
	*(*int64)(unsafe.Add(a, uint32(b))) = gz
	cA = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[445]))) = cA
	if cA == 0 {
		goto a
	}
	f6 = m.G17
	*(*int32)(unsafe.Add(a, uint32(b))) = f6
	f7 = m.G1
	cB = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[446]))) = cB
	if cB == 0 {
		goto a
	}
	f8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = f8
	f9 = m.G1
	cC = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[447]))) = cC
	if cC == 0 {
		goto a
	}
	ga = m.G18
	*(*int32)(unsafe.Add(a, uint32(b))) = ga
	gb = m.G1
	cD = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[448]))) = cD
	if cD == 0 {
		goto a
	}
	X = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[449])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gd
	cE = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[451]))) = cE
	if cE == 0 {
		goto a
	}
	Y = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[452])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gf
	cF = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[453]))) = cF
	if cF == 0 {
		goto a
	}
	Z = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[454])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gh
	cG = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[455]))) = cG
	if cG == 0 {
		goto a
	}
	aa = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[456])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gj
	cH = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[457]))) = cH
	if cH == 0 {
		goto a
	}
	ab = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[449])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[458])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gl
	cI = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[459]))) = cI
	if cI == 0 {
		goto a
	}
	ac = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[452])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[458])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gn
	cJ = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[460]))) = cJ
	if cJ == 0 {
		goto a
	}
	ad = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[454])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[458])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gq
	cK = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[461]))) = cK
	if cK == 0 {
		goto a
	}
	ae = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[456])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[458])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gs
	cL = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[462]))) = cL
	if cL == 0 {
		goto a
	}
	cM = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[463])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gt
	cN = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[464]))) = cN
	if cN != 0 {
		cO = 0
		goto b
	}
a:
	cO = -1
b:
	m.G0 = b + 48
	return cO
}
func Fn6115(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var es, b, br, et, aw, bs, aS, bt, aT, bu, eu, ev, aU, bv, aV, bw int32
	var ax, ew, ex, ey, ez, eA, bx, aW, aX, by, eB, bz, bA, aY, ab, ac int32
	var eC, eD, eE, eF, bB, j, f, bC, A, eG, aZ, J, eH, bD, a0, bE int32
	var a1, bF, eI, B, g, h, bG, bH, eJ, eK, i, bI, bJ, eL, eM, eN int32
	var eO, eP, eQ, bK, bL, eR, ah, eS, a2, K, C, a3, a4, eT, bM, eU int32
	var eV, eW, eX, eY, a5, eZ, bN, a6, bO, e0, bP, a7, bQ, e1, e2, a8 int32
	var bR, e3, ay, bS, az, bT, bU, bV, aA, bW, bX, bY, bZ, a9, b0, b1 int32
	var b2, b3, b4, b5, e4, b6, e5, b7, e6, e7, ad, e8, b8, e9, fa, b9 int32
	var ca, cb, cc, cd, fb, ce, aB, cf, cg, ch, ci, cj, ck, cl, cm, cn int32
	var co, cp, cq, cr, cs, d, fc, ct, fd, cu, fe, ff, c, fg, aC, cv int32
	var ba, cw, cx, fh, fi, fj, fk, cy, cz, fl, bb, cA, cB, cC, cD, fm int32
	var bc, fn, ai, cE, cF, fo, fp, fq, fr, fs, cG, ft, cH, fu, cI, fv int32
	var fw, e, fx, bd, cJ, cK, fy, fz, fA, fB, cL, fC, be, cM, cN, cO int32
	var fD, fE, cP, u, cQ, cR, fF, cS, fG, bf, fH, aj, cT, cU, fI, fJ int32
	var fK, fL, fM, cV, cW, fN, bg, fO, ak, cX, cY, fP, fQ, fR, fS, fT int32
	var cZ, v, fU, c0, fV, c1, fW, fX, w, fY, c2, c3, fZ, f0, al, am int32
	var c4, c5, bh, bi, c6, c7, D, L, aD, aE, c8, c9, da, db, dc, dd int32
	var f1, bj, bk, bl, x, f2, de, f3, df, f4, f5, y, f6, dg, dh, f7 int32
	var f8, bm, bn, di, dj, dk, dl, ae, an, dm, dn, f9, ga, af, do, dp int32
	var dq, dr, gb, gc, gd, ge, ds, dt, du, bo, dv, bp, z, gf, dw, gg int32
	var dx, gh, gi, s, gj, dy, dz, dA, dB, dC, dD, gk, gl, gm, gn, N int32
	var gp, dE, dF, dG, gq, gr, dH, dI, dJ, dK, dL, gs, bq, ao, ap, aq int32
	var ar, gt, dM, dN, gu, dO, dP, O, P, Q, R, dQ, aF, dR, dS, dT int32
	var dU, dV, dW, S, aG, aH, aI, aJ, as, aK, aL, dX, dY, aM, T, ag int32
	var U, V, W, X, Y, Z, aa, dZ, d0, d1, d2, d3, d4, d5, d6, d7 int32
	var d8, d9, ea, k, l, n, o, p, q, r, gv, E, F, t, G, H int32
	var I, eb, ec, ed, ee, ef, eg, eh, ei, aN, ej, ek, aO, el, em, at int32
	var aP, gw, gx, gy, aQ, en, eo, aR, ep, eq, er, au, av int32
	var gz int64
	_, _ = ey, gy
	es = m.G0
	b = es - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	br = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[465])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = et
	gz = *(*int64)(unsafe.Add(a, uint32(br)+uint32(_consts[466])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gz
	if l3 == 0 {
		goto J
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aw < 0 {
		goto e
	}
	if aw == 0 {
		goto J
	}
	bs = l1 + l2<<2
	switch l2 {
	case 0:
		goto au
	case 1:
		goto K
	case 2:
		goto av
	default:
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ax + 78934
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ax + 27635
	ew = m.G15
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_Format(m, ex, ax+124861, b)
	a = m.M
f:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aR == 0 {
		goto l
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ep {
		goto l
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eq
	if eq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
l:
	er = m.G1
	Fn5700(m, er+78883, 2258, er+3818)
	a = m.M
	au = b
	av = 0
g:
	m.G0 = au + 80
	return av
e:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aQ == 0 {
		goto f
	}
	en = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < en {
		goto f
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eo
	if eo != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aP + 78934
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aP + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aP + 27635
	gw = m.G15
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = m.Env.PyErr_Format(m, gx, aP+124861, b+32)
	a = m.M
	goto e
ax:
	at = ab + 2
	goto c
ay:
	at = ab + 3
	goto c
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bC = b + 60
	A = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(A)+92))
	aZ = eG
az:
	J = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if J == 0 {
		goto aA
	}
	eH = m.G5
	if J != eH {
		goto aB
	}
aA:
	bD = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if bD != 0 {
		aZ = bD
		goto az
	}
	a0 = 0
	B = a0
	g = a0
	h = a0
aC:
	bG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bG {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bG + 1
aD:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bH
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[467])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	i = m.Env.PyObject_VectorcallMethod(m, eK, b+56, int32(-2147483647), bH)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bI {
		goto L
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bJ
	if bJ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	eL = m.G1
	if i == 0 {
		goto aE
	}
	eM = m.G18
	if i == eM {
		goto M
	}
	eN = m.G17
	if i == eN {
		goto M
	}
	eO = m.G5
	if i != eO {
		goto aF
	}
M:
	eP = m.G18
	b4 = base.B2i32(i == eP)
aG:
	if b4 == 0 {
		goto aH
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b5 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b5 + 1
aI:
	e4 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[468])))
	e5 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(e5)+72))
	if b7 == 0 {
		goto aJ
	}
	e6 = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, j, b6)
	a = m.M
	ad = e6
aK:
	e8 = m.G1
	b8 = 2266
	if ad != 0 {
		goto aL
	}
	O = i
	P = f
	Q = e8 + 3818
	R = b8
d:
	dQ = *(*int32)(unsafe.Add(a, uint32(A)+92))
	aF = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = B
	if aF == 0 {
		goto m
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dR {
		goto m
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dS
	if dS != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
m:
	if g == 0 {
		goto n
	}
	dT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dT {
		goto n
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dU
	if dU != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if h == 0 {
		goto o
	}
	dV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dV {
		goto o
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dW
	if dW != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	S = 0
	if P == S {
		k = S
		l = O
		n = b
		o = S
		p = S
		q = Q
		r = R
		goto a
	}
	aG = S
	aH = O
	aI = S
	aJ = S
	as = P
	aK = Q
	aL = R
N:
	dX = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dX {
		goto O
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dY
	if dY != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
O:
	aM = 0
	if aG == aM {
		k = aJ
		l = aH
		n = b
		o = aI
		p = aM
		q = aK
		r = aL
		goto a
	}
	T = aJ
	ag = aG
	U = aH
	V = b
	W = aI
	X = aM
	Y = aM
	Z = aK
	aa = aL
p:
	dZ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dZ {
		goto P
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = d0
	if d0 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
P:
	if X != 0 {
		goto aM
	}
	k = T
	l = U
	n = V
	o = W
	p = Y
	q = Z
	r = aa
a:
	gv = m.G1
	Fn5700(m, gv+78883, r, q)
	a = m.M
	E = k
	F = l
	t = n
	G = 0
	H = o
	I = p
i:
	if F == 0 {
		goto q
	}
	eb = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eb {
		goto q
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ec
	if ec != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
q:
	if I == 0 {
		goto r
	}
	ed = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ed {
		goto r
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ee
	if ee != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
r:
	if E == 0 {
		goto s
	}
	ef = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ef {
		goto s
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eg
	if eg != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
s:
	if H == 0 {
		goto t
	}
	eh = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eh {
		goto t
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ei
	if ei != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
t:
	aN = *(*int32)(unsafe.Add(a, uint32(t)+72))
	if aN == 0 {
		goto u
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ej {
		goto u
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ek
	if ek != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
u:
	aO = *(*int32)(unsafe.Add(a, uint32(t)+76))
	if aO == 0 {
		au = t
		av = G
		goto g
	}
	el = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < el {
		au = t
		av = G
		goto g
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = em
	if em != 0 {
		au = t
		av = G
		goto g
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	au = t
	av = G
	goto g
Q:
	bx = (2 - l2) & 3
	if bx == 0 {
		aY = l2
		goto aN
	}
	aW = l2
	aX = b + 72 + l2<<2
	by = bx
aO:
	eB = *(*int32)(unsafe.Add(a, uint32(aX)))
	if eB == 0 {
		at = aW
		goto c
	}
	bz = aW + 1
	bA = by + -1
	if bA != 0 {
		aW = bz
		aX = aX + 4
		by = bA
		goto aO
	}
	aY = bz
aN:
	if uint32(l2+1) < 3 {
		goto h
	}
	ab = aY
	ac = b + 72 + aY<<2
aP:
	eC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if eC == 0 {
		at = ab
		goto c
	}
	eD = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	if eD != 0 {
		goto aQ
	}
	at = ab + 1
	goto c
au:
	ez = m.G1
	eA = Fn5903(m, l3, bs, b+56, b+72, l2, aw, ez+78934)
	a = m.M
	if eA < 0 {
		goto e
	}
	goto Q
J:
	if l2 != 2 {
		goto aw
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bv {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bv + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bw {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bw + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aV
	goto h
K:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bu {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bu + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	eu = m.G1
	ev = Fn5903(m, l3, bs, b+56, b+72, l2, aw, eu+78934)
	a = m.M
	if ev < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto Q
av:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bt {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bt + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aS
	goto K
aQ:
	eE = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	if eE == 0 {
		goto ax
	}
	eF = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	if eF == 0 {
		goto ay
	}
	bB = ab + 4
	if bB != 2 {
		ab = bB
		ac = ac + 16
		goto aP
	}
	goto h
aB:
	bE = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bE {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bE + 1
aV:
	a1 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bF {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bF + 1
aW:
	eI = m.Env.PyException_GetTraceback(m, J)
	a = m.M
	B = J
	g = a1
	h = eI
	goto aC
R:
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
	k = d3
	l = d4
	n = d5
	o = d7
	p = d8
	q = d9
	r = ea
	goto a
j:
	dP = 0
	E = dP
	F = i
	t = b
	G = b9
	H = cj
	I = dP
	goto i
b:
	fc = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[469])))
	fd = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(fd)+72))
	if cu == 0 {
		goto aX
	}
	fe = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, j, ct)
	a = m.M
	c = fe
aY:
	fg = m.G1
	aC = 0
	if c != 0 {
		goto aZ
	}
	cv = 0
	k = cv
	l = d
	n = b
	o = cv
	p = aC
	q = fg + 3818
	r = 2268
	goto a
S:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	d = cs
	goto b
aE:
	eR = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(A)+88))
	eS = m.G4
	a2 = 0
	if ah != 0 {
		goto a0
	}
	b3 = eR + 3818
a1:
	O = 0
	P = a2
	Q = b3
	R = 2260
	goto d
aF:
	eQ = m.G1
	bK = 0
	bL = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if bK <= bL {
		b4 = bL
		goto aG
	}
	O = i
	P = bK
	Q = eQ + 3818
	R = 2265
	goto d
a0:
	K = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	C = *(*int32)(unsafe.Add(a, uint32(eS)))
	if K != C {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = 0
	az = ah
a3:
	bT = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bT {
		goto v
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = bU
	if bU != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
v:
	bV = *(*int32)(unsafe.Add(a, uint32(A)+92))
	aA = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = B
	if aA == 0 {
		goto w
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bW {
		goto w
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = bX
	if bX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
w:
	if g == 0 {
		goto x
	}
	bY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bY {
		goto x
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bZ
	if bZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	a9 = 0
	if h == a9 {
		d = a9
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b0 {
		d = a9
		goto b
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b1
	b2 = 0
	if b1 != 0 {
		d = b2
		goto b
	}
	cs = b2
	goto S
a2:
	if i != 0 {
		goto a4
	}
	a3 = 2260
a5:
	if i != 0 {
		goto a6
	}
	a4 = eL + 3818
a7:
	eT = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(eT)+84))
	if bM&67108864 == 0 {
		goto a8
	}
	eU = Fn6010(m, K, C)
	a = m.M
	a8 = eU
T:
	bR = 0
	if a8 == bR {
		O = bR
		P = a2
		Q = a4
		R = a3
		goto d
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(A)+88))
	ay = e3
U:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = bS
	if ay == bS {
		goto v
	}
	az = ay
	goto a3
a4:
	a3 = 0
	goto a5
a6:
	a4 = 0
	goto a7
a8:
	eV = *(*int32)(unsafe.Add(a, uint32(K)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+84))
	if -1 < eW {
		goto k
	}
	if -1 < bM {
		goto k
	}
	eX = *(*int32)(unsafe.Add(a, uint32(K)+84))
	if eX&1073741824 == 0 {
		goto k
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(C)+87)))
	if eY&64 == 0 {
		goto k
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(K)+172))
	if a5 == 0 {
		goto a9
	}
	eZ = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	if 1 <= bN {
		goto ba
	}
	b3 = eZ + 3818
	goto a1
k:
	e2 = m.Env.PyErr_GivenExceptionMatches(m, K, C)
	a = m.M
	a8 = e2
	goto T
a9:
	a7 = K
bb:
	if a7 == 0 {
		goto bc
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(a7)+128))
	if bQ != C {
		a7 = bQ
		goto bb
	}
	ay = ah
	goto U
ba:
	a6 = a5 + 16
	bO = bN
bd:
	e0 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if e0 == C {
		ay = ah
		goto U
	}
	bP = bO + -1
	if bP != 0 {
		a6 = a6 + 4
		bO = bP
		goto bd
	}
	O = 0
	P = a2
	Q = a4
	R = a3
	goto d
bc:
	e1 = m.G24
	a8 = base.B2i32(C == e1)
	goto T
aH:
	if g == 0 {
		goto y
	}
	cm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cm {
		goto y
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cn
	if cn != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	if B == 0 {
		goto z
	}
	co = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < co {
		goto z
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cp
	if cp != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
z:
	if h == 0 {
		d = i
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cq {
		d = i
		goto b
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cr
	if cr != 0 {
		d = i
		goto b
	}
	cs = i
	goto S
aJ:
	e7 = m.Env.PyObject_GetAttr(m, j, b6)
	a = m.M
	ad = e7
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	b9 = m.Env.PyObject_VectorcallMethod(m, fa, b+56, int32(-2147483646), int32(0))
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ca {
		goto V
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cb
	if cb != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
V:
	cc = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cc {
		goto W
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cd
	if cd != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
W:
	fb = m.G1
	if b9 == 0 {
		O = i
		P = 0
		Q = fb + 3818
		R = b8
		goto d
	}
	ce = *(*int32)(unsafe.Add(a, uint32(A)+92))
	aB = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = B
	if aB == 0 {
		goto A
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cf {
		goto A
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cg
	if cg != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
A:
	if g == 0 {
		goto B
	}
	ch = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ch {
		goto B
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ci
	if ci != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	cj = 0
	if h == cj {
		goto j
	}
	ck = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ck {
		goto j
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cl
	if cl != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto j
aX:
	ff = m.Env.PyObject_GetAttr(m, j, ct)
	a = m.M
	c = ff
	goto aY
aZ:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		cx = ba
		goto be
	}
	cw = ba + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cw
	cx = cw
be:
	fh = m.G18
	if c == fh {
		goto X
	}
	fi = m.G17
	if c == fi {
		goto X
	}
	fj = m.G5
	if c != fj {
		goto bf
	}
X:
	fk = m.G18
	bb = cx
	cA = base.B2i32(c != fk)
bg:
	if 1073741823 < bb {
		goto Y
	}
	cB = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cB
	if cB != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Y:
	if cA != 0 {
		goto bh
	}
	cC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cC {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cC + 1
bi:
	cD = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[471])))
	bc = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[472])))
	fn = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, fm, bc, fn)
	a = m.M
	if ai == 0 {
		goto bj
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cE {
		z = ai
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cE + 1
	z = ai
Z:
	gf = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[473])))
	gg = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(gg)+72))
	if dx == 0 {
		goto bk
	}
	gh = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, z, dw)
	a = m.M
	s = gh
bl:
	gj = m.G1
	if s != 0 {
		goto bm
	}
	aG = f
	aH = d
	aI = 0
	aJ = c
	as = z
	aK = gj + 3818
	aL = 2269
	goto N
C:
	gt = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if dM <= 1073741823 {
		goto bn
	}
	k = c
	l = d
	n = b
	o = ap
	p = aq
	q = gt + 3818
	r = ar
	goto a
bf:
	cy = 0
	cz = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if !(cy <= cz) {
		ao = c
		ap = cy
		aq = 0
		ar = 2268
		goto C
	}
	fl = *(*int32)(unsafe.Add(a, uint32(c)))
	bb = fl
	cA = base.B2i32(cz == 0)
	goto bg
aa:
	bp = 0
	T = c
	ag = f
	U = d
	V = b
	W = bp
	X = bp
	Y = bp
	Z = dv
	aa = 2269
	goto p
bh:
	ft = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[474])))
	fu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(fu)+72))
	if cI == 0 {
		goto bo
	}
	fv = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, j, cH)
	a = m.M
	e = fv
bp:
	fx = m.G1
	if e != 0 {
		goto bq
	}
	k = c
	l = d
	n = b
	o = 0
	p = aC
	q = fx + 3818
	r = 2271
	goto a
bj:
	cF = m.Env.PyErr_Occurred(m)
	a = m.M
	if cF == 0 {
		goto ab
	}
	fo = m.G1
	fp = m.G22
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = m.Env.PyErr_GivenExceptionMatches(m, cF, fq)
	a = m.M
	if fr != 0 {
		goto br
	}
	dv = fo + 3818
	goto aa
ab:
	fs = m.G1
	cG = Fn5703(m, bc)
	a = m.M
	if cG != 0 {
		z = cG
		goto Z
	}
	dv = fs + 3818
	goto aa
br:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ab
bo:
	fw = m.Env.PyObject_GetAttr(m, j, cH)
	a = m.M
	e = fw
	goto bp
bq:
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bd {
		cK = bd
		goto bs
	}
	cJ = bd + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = cJ
	cK = cJ
bs:
	fy = m.G18
	if e == fy {
		goto ac
	}
	fz = m.G17
	if e == fz {
		goto ac
	}
	fA = m.G5
	if e != fA {
		goto bt
	}
ac:
	fB = m.G18
	be = cK
	cM = base.B2i32(e != fB)
bu:
	if 1073741823 < be {
		goto ad
	}
	cN = be + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cN
	if cN != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ad:
	if cM != 0 {
		goto bv
	}
	cO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cO {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cO + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	fD = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	cP = 0
	u = m.Env.PyObject_VectorcallMethod(m, fE, b+56, int32(-2147483646), cP)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cQ {
		goto ae
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cR
	if cR != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ae:
	fF = m.G1
	if u != 0 {
		goto bx
	}
	k = c
	l = d
	n = b
	o = e
	p = cP
	q = fF + 3818
	r = 2272
	goto a
bt:
	cL = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if !(0 <= cL) {
		ao = e
		ap = e
		aq = 0
		ar = 2271
		goto C
	}
	fC = *(*int32)(unsafe.Add(a, uint32(e)))
	be = fC
	cM = base.B2i32(cL == 0)
	goto bu
D:
	k = c
	l = d
	n = b
	o = e
	p = u
	q = bo
	r = 2273
	goto a
E:
	f2 = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[475])))
	f3 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	df = *(*int32)(unsafe.Add(a, uint32(f3)+72))
	if df == 0 {
		goto by
	}
	f4 = m.T0[df].(func(*base.Module, int32, int32) int32)(m, x, de)
	a = m.M
	y = f4
bz:
	f6 = m.G1
	if y != 0 {
		goto bA
	}
	T = c
	ag = x
	U = d
	V = b
	W = e
	X = 0
	Y = u
	Z = f6 + 3818
	aa = 2273
	goto p
bv:
	cW = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[471])))
	bg = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[476])))
	fO = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, fN, bg, fO)
	a = m.M
	if ak == 0 {
		goto bB
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cX {
		v = ak
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cX + 1
	v = ak
af:
	fU = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[477])))
	fV = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(fV)+72))
	if c1 == 0 {
		goto bC
	}
	fW = m.T0[c1].(func(*base.Module, int32, int32) int32)(m, v, c0)
	a = m.M
	w = fW
bD:
	fY = m.G1
	if w != 0 {
		goto bE
	}
	aG = 0
	aH = d
	aI = e
	aJ = c
	as = v
	aK = fY + 3818
	aL = 2276
	goto N
bx:
	cS = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[471])))
	bf = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[476])))
	fH = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, fG, bf, fH)
	a = m.M
	if aj == 0 {
		goto bF
	}
	cT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cT {
		x = aj
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cT + 1
	x = aj
	goto E
bF:
	cU = m.Env.PyErr_Occurred(m)
	a = m.M
	if cU == 0 {
		goto ag
	}
	fI = m.G1
	fJ = m.G22
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_GivenExceptionMatches(m, cU, fK)
	a = m.M
	if fL != 0 {
		goto bG
	}
	bo = fI + 3818
	goto D
ag:
	fM = m.G1
	cV = Fn5703(m, bf)
	a = m.M
	if cV != 0 {
		x = cV
		goto E
	}
	bo = fM + 3818
	goto D
bG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
F:
	k = c
	l = d
	n = b
	o = e
	p = bk
	q = bl
	r = 2276
	goto a
bB:
	cY = m.Env.PyErr_Occurred(m)
	a = m.M
	if cY == 0 {
		goto ah
	}
	fP = m.G1
	fQ = m.G22
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = m.Env.PyErr_GivenExceptionMatches(m, cY, fR)
	a = m.M
	if fS != 0 {
		goto bH
	}
	bk = aC
	bl = fP + 3818
	goto F
ah:
	fT = m.G1
	cZ = Fn5703(m, bg)
	a = m.M
	if cZ != 0 {
		v = cZ
		goto af
	}
	bk = aC
	bl = fT + 3818
	goto F
bH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
bC:
	fX = m.Env.PyObject_GetAttr(m, v, c0)
	a = m.M
	w = fX
	goto bD
bE:
	c2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c2 {
		goto ai
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c3
	if c3 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ai:
	fZ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	f0 = m.G12
	if fZ == f0 {
		goto bI
	}
	D = 0
	L = w
	aD = -2147483648
	aE = bC
G:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	c9 = Fn5687(m, L, aE, aD)
	a = m.M
	if D == c8 {
		goto H
	}
	da = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < da {
		goto H
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = db
	if db != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
H:
	dc = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dc {
		goto aj
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dd
	if dd != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aj:
	f1 = m.G1
	bj = 0
	if c9 == bj {
		goto bJ
	}
	E = c
	F = d
	t = b
	G = c9
	H = e
	I = bj
	goto i
bI:
	al = *(*int32)(unsafe.Add(a, uint32(w)+8))
	am = *(*int32)(unsafe.Add(a, uint32(w)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c4 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = c4 + 1
bK:
	c5 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c5 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = c5 + 1
bL:
	bh = 1
	bi = b + 56
	c6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c6 {
		D = am
		L = al
		aD = bh
		aE = bi
		goto G
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c7
	if c7 != 0 {
		D = am
		L = al
		aD = bh
		aE = bi
		goto G
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	D = am
	L = al
	aD = bh
	aE = bi
	goto G
bJ:
	bk = bj
	bl = f1 + 3818
	goto F
by:
	f5 = m.Env.PyObject_GetAttr(m, x, de)
	a = m.M
	y = f5
	goto bz
bA:
	dg = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dg {
		goto ak
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dh
	if dh != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ak:
	f7 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	f8 = m.G12
	if f7 == f8 {
		goto bM
	}
	ae = 0
	an = y
	dm = -2147483647
	dn = bC
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ae
	f9 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[478])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ga
	af = Fn5687(m, an, dn, dm)
	a = m.M
	if ae == 0 {
		goto I
	}
	do = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < do {
		goto I
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dp
	if dp != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
I:
	dq = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dq {
		goto al
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dr
	if dr != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
al:
	gb = m.G1
	if af != 0 {
		goto bO
	}
	bo = gb + 3818
	goto D
bM:
	bm = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(y)+12))
	di = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < di {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = di + 1
bP:
	dj = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dj {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dj + 1
bQ:
	dk = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dk {
		goto am
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dl
	if dl != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
am:
	ae = bn
	an = bm
	dm = 2
	dn = b + 56
	goto bN
bO:
	gc = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[262])))
	ge = m.Env.PyObject_SetItem(m, u, gd, af)
	a = m.M
	if !(0 <= ge) {
		ao = af
		ap = e
		aq = u
		ar = 2273
		goto C
	}
	ds = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ds {
		goto an
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dt
	if dt != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
an:
	du = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < du {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = du + 1
bR:
	E = c
	F = d
	t = b
	G = u
	H = e
	I = u
	goto i
bk:
	gi = m.Env.PyObject_GetAttr(m, z, dw)
	a = m.M
	s = gi
	goto bl
bm:
	dy = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dy {
		goto ao
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dz
	if dz != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ao:
	dA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+52))
	dC = *(*int32)(unsafe.Add(a, uint32(dA)+56))
	if dC == 0 {
		goto ap
	}
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	if dD == 0 {
		goto ap
	}
	gk = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, s, c)
	a = m.M
	N = gk
aq:
	gp = m.G1
	if N != 0 {
		goto bS
	}
	dE = 0
	T = c
	ag = f
	U = d
	V = b
	W = dE
	X = s
	Y = dE
	Z = gp + 3818
	aa = 2269
	goto p
ap:
	if dB == 0 {
		goto bT
	}
	gl = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	if gl != 0 {
		gm = Fn5704(m, s, c)
		a = m.M
		N = gm
		goto aq
	}
bT:
	gn = Fn5705(m, s, c)
	a = m.M
	N = gn
	goto aq
bS:
	dF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dF {
		goto ar
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dG
	if dG != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	gq = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[479])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	dH = m.Env.PyObject_VectorcallMethod(m, gr, b+56, int32(-2147483646), int32(0))
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dI {
		goto as
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dJ
	if dJ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
as:
	dK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dK {
		goto at
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dL
	if dL != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
at:
	gs = m.G1
	bq = 0
	if dH != bq {
		E = c
		F = d
		t = b
		G = dH
		H = bq
		I = 0
		goto i
	}
	k = c
	l = d
	n = b
	o = bq
	p = 0
	q = gs + 3818
	r = 2269
	goto a
bn:
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dN
	gu = m.G1
	dO = gu + 3818
	if dN == 0 {
		d3 = c
		d4 = d
		d5 = b
		d6 = ao
		d7 = ap
		d8 = aq
		d9 = dO
		ea = ar
		goto R
	}
	k = c
	l = d
	n = b
	o = ap
	p = aq
	q = dO
	r = ar
	goto a
aM:
	d1 = *(*int32)(unsafe.Add(a, uint32(X)))
	if !(d1 <= 1073741823) {
		k = T
		l = U
		n = V
		o = W
		p = Y
		q = Z
		r = aa
		goto a
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = d2
	if d2 != 0 {
		k = T
		l = U
		n = V
		o = W
		p = Y
		q = Z
		r = aa
		goto a
	}
	d3 = T
	d4 = U
	d5 = V
	d6 = X
	d7 = W
	d8 = Y
	d9 = Z
	ea = aa
	goto R
}
func Fn6513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fQ, b, cs, fR, bL, bM, ct, bN, cu, fS, fT, cv, fU, cw, fV, cx int32
	var bO, fW, bh, fX, fY, fZ, bi, cy, cz, bj, cA, bP, bQ, cB, f0, cC int32
	var f1, cD, f, cE, bk, bR, cF, f2, cG, cH, aD, f3, T, f4, cI, cJ int32
	var cK, f5, f6, f7, bl, cL, cM, cN, f8, cO, cP, cQ, cR, cS, g, cT int32
	var cU, bS, f9, ga, gb, U, bm, gc, gd, t, cV, cW, cX, cY, cZ, ge int32
	var c0, c1, gf, bT, c2, gg, gh, c3, gi, gj, c4, bU, c5, c, gk, c6 int32
	var bV, gl, c7, gm, gn, h, bW, gp, c8, c9, gq, gr, gs, gt, gu, gv int32
	var gw, gx, gy, gz, gA, bn, gB, bX, bo, da, j, bY, gC, db, gD, gE int32
	var gF, gG, gH, gI, gJ, gK, gL, gM, gN, bp, aE, k, gO, dc, bZ, gP int32
	var dd, gQ, gR, i, de, bq, b0, gS, df, dg, gT, gU, gV, gW, gX, gY int32
	var gZ, g0, g1, g2, g3, br, b1, g4, bs, b2, dh, p, bt, g5, g6, g7 int32
	var g8, di, bu, g9, ha, hb, dj, b3, b4, b5, dk, e, dl, dm, dn, do int32
	var dp, dq, q, dr, ds, dt, hc, hd, he, du, dv, dw, hf, hg, hh, aF int32
	var hi, hj, hk, hl, d, aG, dx, hm, b6, hn, aH, dy, dz, ho, hp, hq int32
	var dA, l, b7, dB, aI, hr, hs, ht, hu, V, W, dC, dD, dE, dF, dG int32
	var dH, dI, dJ, dK, hv, hw, b8, b9, dL, dM, dN, dO, X, u, dP, dQ int32
	var dR, hx, v, dS, w, dT, dU, dV, dW, dX, dY, dZ, d0, ca, d1, d2 int32
	var d3, hy, d4, cb, hz, d5, hA, hB, d6, d7, d8, d9, ea, hC, cc, hD int32
	var aJ, eb, ec, hE, hF, hG, ed, n, ee, cd, aK, hH, hI, hJ, hK, Y int32
	var ef, Z, eg, eh, hL, hM, ce, cf, ei, ej, ek, el, x, aa, em, en int32
	var cg, hN, hO, y, eo, z, ep, eq, er, es, et, eu, ev, ew, ch, ex int32
	var ey, ez, hP, eA, ci, hQ, eB, hR, hS, eC, eD, eE, eF, eG, hT, cj int32
	var hU, aL, eH, eI, hV, hW, hX, eJ, o, eK, aM, hY, hZ, h0, h1, ab int32
	var ac, eL, eM, h2, h3, ck, cl, eN, eO, eP, eQ, eR, A, eS, ad, cm int32
	var h4, h5, B, eT, C, eU, eV, eW, eX, eY, eZ, e0, e1, cn, e2, e3 int32
	var e4, bv, bw, bx, by, bz, co, h6, e5, cp, h7, e6, h8, h9, e7, e8 int32
	var e9, fa, fb, fc, fd, fe, D, E, ff, fg, fh, fi, cq, fj, fk, fl int32
	var fm, fn, fo, fp, fq, F, G, H, I, J, K, L, N, O, fr, fs int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, ae, af, ag, ah, ai, aj, ak, al int32
	var ft, fu, aV, aW, aX, aY, aZ, a0, a1, am, an, ao, ap, aq, ar, as int32
	var fv, fw, a2, a3, a4, a5, a6, a7, at, au, av, aw, ax, ay, fx, fy int32
	var a8, a9, ba, bb, bc, bA, bB, bC, bD, bE, fz, fA, bd, be, bF, bf int32
	var fB, cr, az, aA, aB, aC, fC, fD, P, Q, R, fE, fF, bG, bH, bI int32
	var fG, S, r, s, fH, fI, fJ, fK, bJ, fL, fM, bK, fN, fO, bg int32
	var ia, fP int64
	_, _, _, _ = fZ, f3, f4, f7
	fQ = m.G0
	b = fQ - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	cs = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[480])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fR
	ia = *(*int64)(unsafe.Add(a, uint32(cs)+uint32(_consts[481])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ia
	if l3 == 0 {
		goto B
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bL < 0 {
		goto h
	}
	if bL == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto au
	default:
	}
av:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 21192
	f4 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aw
	}
	cI = T + 6745
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cI
	if l2 < 1 {
		goto ay
	}
	cJ = 2
az:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cJ
	if l2 < 1 {
		goto aA
	}
	cK = T + 27635
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cK
	f5 = m.G15
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = m.Env.PyErr_Format(m, f6, T+124861, b)
	a = m.M
c:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bl == 0 {
		goto i
	}
	cL = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cL {
		goto i
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = cM
	if cM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
i:
	cN = m.G1
	Fn6399(m, cN+21159, 201, cN+2793)
	a = m.M
	bg = 0
d:
	m.G0 = b + 128
	return bg
b:
	if r == 0 {
		goto j
	}
	fH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fH {
		goto j
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fI
	if fI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	fJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fJ {
		goto E
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fK
	if fK != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
E:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bJ == 0 {
		goto k
	}
	fL = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < fL {
		goto k
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fM
	if fM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
k:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bK == 0 {
		bg = s
		goto d
	}
	fN = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < fN {
		bg = s
		goto d
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = fO
	if fO != 0 {
		bg = s
		goto d
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	bg = s
	goto d
e:
	fG = m.G1
	Fn6399(m, fG+21159, bH, fG+2793)
	a = m.M
	S = bG
	r = bI
	s = 0
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bR
	cT = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < cT {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = cT + 1
aC:
	cU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cU {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cU + 1
aD:
	bS = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[484])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[485])))
	gb = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[486])))
	U = Fn6388(m, ga, b+96, 1, gb, 2)
	a = m.M
	if U != 0 {
		goto aE
	}
	bG = g
	bH = 208
	bI = f
	goto e
G:
	f8 = *(*int32)(unsafe.Add(a, uint32(bk)+152))
	cO = m.T0[f8].(func(*base.Module, int32, int32) int32)(m, bk, 0)
	a = m.M
	if cO != 0 {
		g = cO
		goto F
	}
	cP = 201
	cQ = m.G5
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < cR {
		bG = cQ
		bH = cP
		bI = f
		goto e
	}
	cS = m.G5
	*(*int32)(unsafe.Add(a, uint32(cS))) = cR + 1
	bG = cS
	bH = cP
	bI = f
	goto e
f:
	cE = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[482])))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[483])))
	if cF < 1 {
		goto G
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(bk)+16))
	if f2 != 16 {
		goto G
	}
	cG = m.G1
	cH = cF + -1
	*(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[483]))) = cH
	aD = *(*int32)(unsafe.Add(a, uint32(cG+1009796+cH<<2)+1196))
	fP = 0
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = fP
	*(*int64)(unsafe.Add(a, uint32(aD))) = fP
	f3 = m.Env.PyObject_Init(m, aD, bk)
	a = m.M
	m.Env.PyObject_GC_Track(m, aD)
	a = m.M
	g = aD
	goto F
B:
	switch l2 + -1 {
	case 0:
		bP = 0
		goto H
	case 1:
		goto aF
	default:
		goto av
	}
h:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bi == 0 {
		goto c
	}
	cy = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cy {
		goto c
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = cz
	if cz != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	goto c
C:
	fS = m.G1
	fT = Fn6483(m, l3, l1+l2<<2, b+96, b+56, l2, bL, fS+21192)
	a = m.M
	if fT < 0 {
		goto h
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cv != 0 {
		bO = cv
		goto aG
	}
	fU = m.G5
	cw = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < cw {
		goto aH
	}
	fV = m.G5
	*(*int32)(unsafe.Add(a, uint32(fV))) = cw + 1
aH:
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cx
	bO = cx
aG:
	if l2 != 0 {
		f = bO
		goto f
	}
	fW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if fW != 0 {
		f = bO
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	bh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bh + 21192
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bh + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bh + 125320
	fX = m.G15
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = m.Env.PyErr_Format(m, fY, bh+124861, b+32)
	a = m.M
	goto h
D:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)))
	cu = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < cu {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cu + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bN
	goto C
au:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < ct {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = ct + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bM
	goto D
H:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	cB = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < cB {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = cB + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bQ
	if bP != 0 {
		f = bP
		goto f
	}
	f0 = m.G5
	cC = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < cC {
		goto aL
	}
	f1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f1))) = cC + 1
aL:
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cD
	f = cD
	goto f
aF:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cA {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = cA + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bj
	bP = bj
	goto H
aw:
	cI = T + 7219
	goto ax
ay:
	cJ = 1
	goto az
aA:
	cK = T + 125320
	goto aB
aE:
	bm = 0
	gc = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[484])))
	t = Fn6389(m, U, gd)
	a = m.M
	if t != 0 {
		goto aN
	}
	fg = U
	fh = f
	fi = 208
aO:
	cq = 0
	fj = fg
	fk = fh
	fl = cq
	fm = bm
	fn = fi
	fo = cq
	fp = cq
aP:
	fq = 0
	F = fj
	G = fk
	H = fq
	I = fl
	J = fq
	K = fm
	L = fn
	N = fo
	O = fp
g:
	fr = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fr {
		aN = G
		aO = H
		aP = I
		aQ = J
		aR = K
		aS = L
		aT = N
		aU = O
		goto l
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fs
	if fs != 0 {
		aN = G
		aO = H
		aP = I
		aQ = J
		aR = K
		aS = L
		aT = N
		aU = O
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	aN = G
	aO = H
	aP = I
	aQ = J
	aR = K
	aS = L
	aT = N
	aU = O
l:
	if aQ == 0 {
		aV = aN
		aW = aO
		aX = aP
		aY = aR
		aZ = aS
		a0 = aT
		a1 = aU
		goto m
	}
	ae = aN
	af = aO
	ag = aP
	ah = aQ
	ai = aR
	aj = aS
	ak = aT
	al = aU
n:
	ft = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ft {
		aV = ae
		aW = af
		aX = ag
		aY = ai
		aZ = aj
		a0 = ak
		a1 = al
		goto m
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fu
	if fu != 0 {
		aV = ae
		aW = af
		aX = ag
		aY = ai
		aZ = aj
		a0 = ak
		a1 = al
		goto m
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	aV = ae
	aW = af
	aX = ag
	aY = ai
	aZ = aj
	a0 = ak
	a1 = al
m:
	if aW == 0 {
		a2 = aV
		a3 = aX
		a4 = aY
		a5 = aZ
		a6 = a0
		a7 = a1
		goto o
	}
	am = aV
	an = aW
	ao = aX
	ap = aY
	aq = aZ
	ar = a0
	as = a1
p:
	fv = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fv {
		a2 = am
		a3 = ao
		a4 = ap
		a5 = aq
		a6 = ar
		a7 = as
		goto o
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fw
	if fw != 0 {
		a2 = am
		a3 = ao
		a4 = ap
		a5 = aq
		a6 = ar
		a7 = as
		goto o
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	a2 = am
	a3 = ao
	a4 = ap
	a5 = aq
	a6 = ar
	a7 = as
o:
	if a3 == 0 {
		a8 = a2
		a9 = a4
		ba = a5
		bb = a6
		bc = a7
		goto q
	}
	at = a2
	au = a3
	av = a4
	aw = a5
	ax = a6
	ay = a7
r:
	fx = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fx {
		a8 = at
		a9 = av
		ba = aw
		bb = ax
		bc = ay
		goto q
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fy
	if fy != 0 {
		a8 = at
		a9 = av
		ba = aw
		bb = ax
		bc = ay
		goto q
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	a8 = at
	a9 = av
	ba = aw
	bb = ax
	bc = ay
q:
	if bb == 0 {
		bd = a8
		be = a9
		bF = ba
		bf = bc
		goto s
	}
	bA = a8
	bB = a9
	bC = ba
	bD = bb
	bE = bc
aQ:
	fz = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < fz {
		bd = bA
		be = bB
		bF = bC
		bf = bE
		goto s
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = fA
	if fA != 0 {
		bd = bA
		be = bB
		bF = bC
		bf = bE
		goto s
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	bd = bA
	be = bB
	bF = bC
	bf = bE
s:
	fB = m.G1
	Fn6399(m, fB+21159, bF, fB+2793)
	a = m.M
	cr = 0
	if bf == cr {
		P = bd
		Q = cr
		R = be
		goto t
	}
	az = bd
	aA = cr
	aB = be
	aC = bf
u:
	fC = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fC {
		P = az
		Q = aA
		R = aB
		goto t
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fD
	if fD != 0 {
		P = az
		Q = aA
		R = aB
		goto t
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	P = az
	Q = aA
	R = aB
t:
	if R == 0 {
		S = g
		r = P
		s = Q
		goto b
	}
	fE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fE {
		S = g
		r = P
		s = Q
		goto b
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fF
	if fF != 0 {
		S = g
		r = P
		s = Q
		goto b
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	S = g
	r = P
	s = Q
	goto b
aN:
	cV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cV {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cV + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = t
	cW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cW {
		goto I
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cX
	if cX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
I:
	cY = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cY {
		goto J
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cZ
	if cZ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
J:
	ge = m.G5
	if f == ge {
		goto aS
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c0 {
		c = f
		goto aT
	}
	c1 = c0 + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = c1
	c4 = f
	bU = c1
aU:
	if 1073741823 < bU {
		goto K
	}
	c5 = bU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c5
	if c5 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	c = c4
aT:
	gk = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[488])))
	bV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	gl = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(gl)+72))
	if c7 == 0 {
		goto aV
	}
	gm = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, bV, c6)
	a = m.M
	h = gm
aW:
	if h != 0 {
		goto aX
	}
	bG = g
	bH = 213
	bI = c
	goto e
aS:
	gf = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[487])))
	c2 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < c2 {
		c3 = bT
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = c2 + 1
	gg = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[487])))
	c3 = gh
aY:
	gi = m.G5
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	c4 = c3
	bU = gj
	goto aU
aV:
	gn = m.Env.PyObject_GetAttr(m, bV, c6)
	a = m.M
	h = gn
	goto aW
aX:
	bW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gp = m.G27
	if bW != gp {
		goto aZ
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if c8 <= 1073741823 {
		goto a0
	}
	j = h
v:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gC = m.G27
	if bY != gC {
		goto a1
	}
	db = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < db {
		k = c
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = db + 1
	k = c
L:
	gO = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[488])))
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	gP = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(gP)+72))
	if dd == 0 {
		goto a2
	}
	gQ = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, bZ, dc)
	a = m.M
	i = gQ
a3:
	de = 214
	if i != 0 {
		goto a4
	}
	bq = 0
	F = k
	G = c
	H = bq
	I = bq
	J = j
	K = bm
	L = de
	N = bq
	O = bq
	goto g
M:
	if 1073741823 < bX {
		j = bo
		goto v
	}
	da = bX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = da
	if da != 0 {
		j = bo
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = bo
	goto v
aZ:
	gq = m.G26
	if bW != gq {
		goto a5
	}
	gr = m.G26
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+44))
	gt = m.T0[gs].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	bn = gt
N:
	if bn != 0 {
		goto a6
	}
	fg = h
	fh = c
	fi = 213
	goto aO
a0:
	c9 = c8 + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = c9
	bX = c9
	bo = h
	goto M
a5:
	gu = m.G10
	if bW == gu {
		gv = m.G10
		gw = *(*int32)(unsafe.Add(a, uint32(gv)+44))
		gx = m.T0[gw].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		bn = gx
		goto N
	}
	gy = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[489])))
	gA = m.Env.PyObject_Format(m, h, gz)
	a = m.M
	bn = gA
	goto N
a6:
	gB = *(*int32)(unsafe.Add(a, uint32(h)))
	bX = gB
	bo = bn
	goto M
a1:
	gD = m.G26
	if bY != gD {
		goto a7
	}
	gE = m.G26
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+44))
	gG = m.T0[gF].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	bp = gG
O:
	if bp != 0 {
		k = bp
		goto L
	}
	aE = 0
	ae = c
	af = aE
	ag = aE
	ah = j
	ai = aE
	aj = 213
	ak = aE
	al = aE
	goto n
a7:
	gH = m.G10
	if bY == gH {
		gI = m.G10
		gJ = *(*int32)(unsafe.Add(a, uint32(gI)+44))
		gK = m.T0[gJ].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		bp = gK
		goto O
	}
	gL = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[489])))
	gN = m.Env.PyObject_Format(m, c, gM)
	a = m.M
	bp = gN
	goto O
a2:
	gR = m.Env.PyObject_GetAttr(m, bZ, dc)
	a = m.M
	i = gR
	goto a3
a4:
	b0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gS = m.G27
	if b0 != gS {
		goto a8
	}
	df = *(*int32)(unsafe.Add(a, uint32(i)))
	if df <= 1073741823 {
		goto a9
	}
	p = i
w:
	bt = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[490])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[491])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[492])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[493])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g8
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j
	di = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	bu = 7
	g9 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ha = *(*int32)(unsafe.Add(a, uint32(k)+8))
	hb = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(k)+16))
	b3 = 25
	b4 = 31
	b5 = 2
	dk = *(*int32)(unsafe.Add(a, uint32(p)+16))
	e = Fn6499(m, b+96, bu, g9+ha+hb+98, dj<<(uint(b3)%32)>>(uint(b4)%32)+int32(uint32(dj)>>(uint(b5)%32))&bu|(di<<(uint(b3)%32)>>(uint(b4)%32)+int32(uint32(di)>>(uint(b5)%32))&bu)|(dk<<(uint(b3)%32)>>(uint(b4)%32)+int32(uint32(dk)>>(uint(b5)%32))&bu))
	a = m.M
	if e != 0 {
		goto ba
	}
	dC = k
	dD = p
	dE = j
	dF = bm
	dG = 213
	dH = 0
bb:
	dI = 0
	F = dC
	G = c
	H = dI
	I = dD
	J = dE
	K = dF
	L = dG
	N = dI
	O = dH
	goto g
P:
	if 1073741823 < b2 {
		p = bs
		goto w
	}
	dh = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dh
	if dh != 0 {
		p = bs
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	p = bs
	goto w
a8:
	gT = m.G26
	if b0 != gT {
		goto bc
	}
	gU = m.G26
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+44))
	gW = m.T0[gV].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	br = gW
Q:
	if br != 0 {
		goto bd
	}
	b1 = 0
	F = k
	G = c
	H = i
	I = b1
	J = j
	K = bm
	L = de
	N = b1
	O = b1
	goto g
a9:
	dg = df + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = dg
	bs = i
	b2 = dg
	goto P
bc:
	gX = m.G10
	if b0 == gX {
		gY = m.G10
		gZ = *(*int32)(unsafe.Add(a, uint32(gY)+44))
		g0 = m.T0[gZ].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		br = g0
		goto Q
	}
	g1 = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[489])))
	g3 = m.Env.PyObject_Format(m, i, g2)
	a = m.M
	br = g3
	goto Q
bd:
	g4 = *(*int32)(unsafe.Add(a, uint32(i)))
	bs = br
	b2 = g4
	goto P
a:
	ff = m.G1
	Fn6399(m, ff+21159, D, ff+2793)
	a = m.M
	az = c
	aA = 0
	aB = E
	aC = e
	goto u
R:
	fe = 0
	am = c
	an = q
	ao = fe
	ap = fe
	aq = ds
	ar = dv
	as = e
	goto p
be:
	dJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dJ {
		goto S
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dK
	if dK != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
S:
	hv = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hw = m.G12
	if hv == hw {
		goto bf
	}
	X = l
	u = 0
	dP = b + 64 | 4
	dQ = -2147483647
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	dR = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[494])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hx
	v = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[495])))
	if v == 0 {
		d1 = X
		d2 = u
		d3 = W
		goto bh
	}
	dS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dS {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = dS + 1
bi:
	w = m.Env.PyObject_Vectorcall(m, X, dP, dQ, v)
	a = m.M
	if u == 0 {
		goto x
	}
	dT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dT {
		goto x
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dU
	if dU != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
x:
	dV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dV {
		goto T
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dW
	if dW != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
T:
	dX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dX {
		goto U
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dY
	if dY != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
U:
	dZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dZ {
		goto V
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = d0
	if d0 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
V:
	if w != 0 {
		goto bj
	}
	ca = 0
	d1 = ca
	d2 = ca
	d3 = ca
bh:
	bv = d1
	bw = d2
	bx = 0
	by = 225
	bz = d3
W:
	co = 0
	if bv == co {
		aN = c
		aO = bw
		aP = co
		aQ = bx
		aR = d
		aS = by
		aT = bz
		aU = e
		goto l
	}
	F = bv
	G = c
	H = bw
	I = co
	J = bx
	K = d
	L = by
	N = bz
	O = e
	goto g
ba:
	dl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dl {
		goto X
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dm
	if dm != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
X:
	dn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dn {
		goto Y
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = do
	if do != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Y:
	dp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dp {
		goto Z
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dq
	if dq != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Z:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		D = 217
		E = 0
		goto a
	}
	dr = 0
	ds = 217
	dt = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[496])))
	hd = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[497])))
	he = m.Env.PyDict_SetItem(m, q, hc, hd)
	a = m.M
	if !(dr <= he) {
		du = 0
		am = c
		an = q
		ao = du
		ap = dr
		aq = ds
		ar = du
		as = e
		goto p
	}
	dv = 0
	dw = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[498])))
	hg = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[499])))
	hh = m.Env.PyDict_SetItem(m, q, hf, hg)
	a = m.M
	if hh < dv {
		goto R
	}
	aF = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[500])))
	hj = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[501])))
	hk = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[502])))
	hl = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[503])))
	d = Fn6397(m, aF+864188, hi, g, hj, hk, hl)
	a = m.M
	if d == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = q
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aG + 1
	if aG == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aG
	if aG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	dx = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[502])))
	b6 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[504])))
	hn = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, hm, b6, hn)
	a = m.M
	if aH == 0 {
		goto bk
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dy {
		l = aH
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = dy + 1
	l = aH
aa:
	b7 = 0
	dB = 228
	aI = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[505])))
	hs = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[501])))
	ht = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[502])))
	hu = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[506])))
	V = Fn6397(m, aI+864204, hr, b7, hs, ht, hu)
	a = m.M
	if V != 0 {
		goto bl
	}
	fj = l
	fk = c
	fl = b7
	fm = d
	fn = dB
	fo = 0
	fp = e
	goto aP
bk:
	dz = m.Env.PyErr_Occurred(m)
	a = m.M
	if dz == 0 {
		goto ab
	}
	ho = m.G22
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = m.Env.PyErr_GivenExceptionMatches(m, dz, hp)
	a = m.M
	if hq != 0 {
		goto bm
	}
	D = 225
	E = d
	goto a
ab:
	dA = Fn6402(m, b6)
	a = m.M
	if dA != 0 {
		l = dA
		goto aa
	}
	D = 225
	E = d
	goto a
bm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ab
bl:
	W = Fn6514(m, d, V)
	a = m.M
	if W != 0 {
		goto be
	}
	dC = l
	dD = b7
	dE = V
	dF = d
	dG = dB
	dH = e
	goto bb
bf:
	b8 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < dL {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = dL + 1
bn:
	dM = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < dM {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = dM + 1
bo:
	dN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dN {
		goto ac
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dO
	if dO != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ac:
	X = b8
	u = b9
	dP = b + 64
	dQ = 2
	goto bg
bp:
	h6 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[507])))
	cp = *(*int32)(unsafe.Add(a, uint32(g)+8))
	h7 = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(h7)+76))
	if e6 == 0 {
		goto bq
	}
	h8 = m.T0[e6].(func(*base.Module, int32, int32, int32) int32)(m, cp, e5, C)
	a = m.M
	e7 = h8
br:
	e8 = 0
	if e8 <= e7 {
		goto bs
	}
	at = c
	au = C
	av = d
	aw = 236
	ax = e8
	ay = e
	goto r
bj:
	hy = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[508])))
	cb = *(*int32)(unsafe.Add(a, uint32(g)+8))
	hz = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(hz)+76))
	if d5 == 0 {
		goto bt
	}
	hA = m.T0[d5].(func(*base.Module, int32, int32, int32) int32)(m, cb, d4, w)
	a = m.M
	d6 = hA
bu:
	d7 = 0
	if d7 <= d6 {
		goto bv
	}
	at = c
	au = w
	av = d
	aw = 225
	ax = d7
	ay = e
	goto r
bt:
	hB = m.Env.PyObject_SetAttr(m, cb, d4, w)
	a = m.M
	d6 = hB
	goto bu
bv:
	d8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d8 {
		goto ad
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d9
	if d9 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ad:
	ea = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[502])))
	cc = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[509])))
	hD = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, hC, cc, hD)
	a = m.M
	if aJ == 0 {
		goto bw
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eb {
		n = aJ
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eb + 1
	n = aJ
ae:
	ee = 234
	cd = 0
	aK = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[505])))
	hI = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[501])))
	hJ = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[502])))
	hK = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[510])))
	Y = Fn6397(m, aK+864220, hH, cd, hI, hJ, hK)
	a = m.M
	if Y != 0 {
		goto bx
	}
	ef = 0
	ae = c
	af = ef
	ag = cd
	ah = n
	ai = d
	aj = ee
	ak = ef
	al = e
	goto n
bw:
	ec = m.Env.PyErr_Occurred(m)
	a = m.M
	if ec == 0 {
		goto af
	}
	hE = m.G22
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = m.Env.PyErr_GivenExceptionMatches(m, ec, hF)
	a = m.M
	if hG != 0 {
		goto by
	}
	D = 230
	E = d
	goto a
af:
	ed = Fn6402(m, cc)
	a = m.M
	if ed != 0 {
		n = ed
		goto ae
	}
	D = 230
	E = d
	goto a
by:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto af
bx:
	Z = Fn6514(m, d, Y)
	a = m.M
	if Z == 0 {
		ae = c
		af = 0
		ag = cd
		ah = n
		ai = d
		aj = ee
		ak = Y
		al = e
		goto n
	}
	eg = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eg {
		goto ag
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eh
	if eh != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ag:
	hL = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hM = m.G12
	if hL == hM {
		goto bz
	}
	x = 0
	aa = n
	em = b + 64 | 4
	en = -2147483647
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	cg = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[494])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[511])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hO
	y = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[512])))
	if y == 0 {
		ex = x
		ey = Z
		ez = aa
		goto bB
	}
	eo = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eo {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = eo + 1
bC:
	z = m.Env.PyObject_Vectorcall(m, aa, em, en, y)
	a = m.M
	if x == 0 {
		goto z
	}
	ep = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ep {
		goto z
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eq
	if eq != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
z:
	er = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < er {
		goto ah
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = es
	if es != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ah:
	et = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < et {
		goto ai
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eu
	if eu != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ai:
	ev = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ev {
		goto aj
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ew
	if ew != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aj:
	if z != 0 {
		goto bD
	}
	ch = 0
	ex = ch
	ey = ch
	ez = ch
bB:
	bv = ex
	bw = ey
	bx = ez
	by = 230
	bz = 0
	goto W
bz:
	ce = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < ei {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = ei + 1
bE:
	ej = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ej {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = ej + 1
bF:
	ek = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ek {
		goto ak
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = el
	if el != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ak:
	x = cf
	aa = ce
	em = b + 64
	en = 2
	goto bA
bD:
	hP = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[513])))
	ci = *(*int32)(unsafe.Add(a, uint32(g)+8))
	hQ = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(hQ)+76))
	if eB == 0 {
		goto bG
	}
	hR = m.T0[eB].(func(*base.Module, int32, int32, int32) int32)(m, ci, eA, z)
	a = m.M
	eC = hR
bH:
	eD = 0
	if eD <= eC {
		goto bI
	}
	at = c
	au = z
	av = d
	aw = 230
	ax = eD
	ay = e
	goto r
bG:
	hS = m.Env.PyObject_SetAttr(m, ci, eA, z)
	a = m.M
	eC = hS
	goto bH
bI:
	eE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eE {
		goto al
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eF
	if eF != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
al:
	eG = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[502])))
	cj = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[509])))
	hU = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, hT, cj, hU)
	a = m.M
	if aL == 0 {
		goto bJ
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eH {
		o = aL
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = eH + 1
	o = aL
am:
	eK = 0
	aM = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[505])))
	hZ = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[501])))
	h0 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[502])))
	h1 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[514])))
	ab = Fn6397(m, aM+864236, hY, eK, hZ, h0, h1)
	a = m.M
	if ab != 0 {
		goto bK
	}
	bA = c
	bB = d
	bC = 240
	bD = o
	bE = e
	goto aQ
bJ:
	eI = m.Env.PyErr_Occurred(m)
	a = m.M
	if eI == 0 {
		goto an
	}
	hV = m.G22
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = m.Env.PyErr_GivenExceptionMatches(m, eI, hW)
	a = m.M
	if hX != 0 {
		goto bL
	}
	D = 236
	E = d
	goto a
an:
	eJ = Fn6402(m, cj)
	a = m.M
	if eJ != 0 {
		o = eJ
		goto am
	}
	D = 236
	E = d
	goto a
bL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto an
bK:
	ac = Fn6514(m, d, ab)
	a = m.M
	if ac == 0 {
		am = c
		an = ab
		ao = eK
		ap = d
		aq = 240
		ar = o
		as = e
		goto p
	}
	eL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eL {
		goto ao
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eM
	if eM != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ao:
	h2 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	h3 = m.G12
	if h2 == h3 {
		goto bM
	}
	eR = b + 64 | 4
	A = 0
	eS = -2147483647
	ad = o
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	cm = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[494])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[515])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h5
	B = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[512])))
	if B == 0 {
		e2 = ac
		e3 = A
		e4 = ad
		goto bO
	}
	eT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eT {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = eT + 1
bP:
	C = m.Env.PyObject_Vectorcall(m, ad, eR, eS, B)
	a = m.M
	if A == 0 {
		goto A
	}
	eU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eU {
		goto A
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eV
	if eV != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
A:
	eW = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eW {
		goto ap
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eX
	if eX != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ap:
	eY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eY {
		goto aq
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eZ
	if eZ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aq:
	e0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < e0 {
		goto ar
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = e1
	if e1 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ar:
	if C != 0 {
		goto bp
	}
	cn = 0
	e2 = cn
	e3 = cn
	e4 = cn
bO:
	bv = e2
	bw = 0
	bx = e3
	by = 236
	bz = e4
	goto W
bM:
	ck = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(o)+12))
	eN = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < eN {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = eN + 1
bQ:
	eO = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < eO {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = eO + 1
bR:
	eP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eP {
		goto as
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eQ
	if eQ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
as:
	eR = b + 64
	A = cl
	eS = 2
	ad = ck
	goto bN
bq:
	h9 = m.Env.PyObject_SetAttr(m, cp, e5, C)
	a = m.M
	e7 = h9
	goto br
bs:
	e9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < e9 {
		goto at
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fa
	if fa != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
at:
	fb = m.G5
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < fc {
		az = c
		aA = fb
		aB = d
		aC = e
		goto u
	}
	fd = m.G5
	*(*int32)(unsafe.Add(a, uint32(fd))) = fc + 1
	az = c
	aA = fd
	aB = d
	aC = e
	goto u
}
func Fn9063(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eU, b, bD, eV, as, bE, aW, bF, aX, bG, eW, eX, aY, bH, aZ, bI int32
	var at, eY, eZ, e0, e1, e2, bJ, a0, a1, bK, e3, bL, bM, a2, L, N int32
	var e4, e5, e6, e7, bN, c, O, W, bO, e8, e9, bP, fa, fb, fc, l int32
	var bQ, bR, fd, fe, bS, bT, bU, bV, bW, au, bX, ff, bY, fg, a3, av int32
	var aw, ax, bZ, ay, g, X, a4, i, j, e, fh, fi, b0, fj, a5, b1 int32
	var a6, b2, b3, a7, az, a8, b4, fk, fl, fm, b5, b6, b7, b8, fn, fo int32
	var b9, fp, fq, fr, F, ca, fs, ft, cb, cc, cd, ce, cf, cg, h, y int32
	var ch, ci, z, fu, a9, G, fv, cj, ba, ck, bb, cl, fw, H, k, n int32
	var cm, fx, fy, aA, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy int32
	var A, bc, cz, P, cA, Q, cB, u, d, cC, fz, bd, fA, Y, cD, cE int32
	var fB, fC, fD, cF, f, fE, fF, fG, fH, cG, fI, cH, be, cI, bf, bg int32
	var cJ, cK, bh, cL, fJ, Z, cM, bi, bj, cN, fK, cO, bk, R, fL, fM int32
	var fN, aB, bl, cP, bm, cQ, fO, cR, bn, cS, fP, cT, aa, bo, fQ, aC int32
	var cU, cV, fR, fS, aD, cW, cX, cY, cZ, c0, c1, bp, c2, v, c3, c4 int32
	var fT, bq, fU, ab, c5, c6, fV, fW, fX, c7, t, c8, fY, fZ, c9, f0 int32
	var f1, f2, S, da, f3, f4, br, bs, db, dc, dd, de, ac, df, T, dg int32
	var o, dh, di, dj, dk, dl, dm, ad, dn, do, f5, dp, f6, dq, f7, f8 int32
	var w, aE, bt, dr, f9, ds, ga, dt, gb, gc, aF, I, du, gd, ge, U int32
	var dv, dw, dx, dy, dz, gf, dA, dB, dC, dD, dE, dF, bu, dG, dH, bv int32
	var dI, dJ, dK, aG, dL, dM, dN, aH, dO, dP, dQ, dR, dS, dT, dU, dV int32
	var dW, bw, bx, by, B, C, ae, af, D, E, ag, aI, dX, dY, dZ, d0 int32
	var d1, d2, d3, d4, d5, x, bz, gg, d6, d7, bA, d8, ah, d9, bB, ea int32
	var ai, eb, aj, ec, ed, ee, aJ, ef, eg, eh, ei, ej, ek, V, aK, aL int32
	var gh, gi, aM, el, em, en, eo, ep, eq, bC, J, K, er, aN, es, et int32
	var eu, ev, ew, ex, p, q, r, s, aO, ey, ez, eA, eB, ak, al, am int32
	var aP, eC, eD, aQ, eE, eF, eG, an, ao, ap, eH, eI, eJ, eK, aR, eL int32
	var eM, aS, eN, eO, aq, aT, gj, gk, gl, aU, eP, eQ, aV, eR, eS, eT int32
	var ar int32
	var gm int64
	_, _, _, _ = e0, fS, gi, gl
	eU = m.G0
	b = eU - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	bD = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[516])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eV
	gm = *(*int64)(unsafe.Add(a, uint32(bD)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gm
	if l3 == 0 {
		goto Y
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if as < 0 {
		goto h
	}
	if as == 0 {
		goto Y
	}
	bE = l1 + l2<<2
	switch l2 {
	case 0:
		goto aF
	case 1:
		goto Z
	case 2:
		goto aG
	default:
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = at + 77579
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = at + 27635
	eY = m.G15
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = m.Env.PyErr_Format(m, eZ, at+124861, b)
	a = m.M
i:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aV == 0 {
		goto o
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eR {
		goto o
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eS
	if eS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
o:
	eT = m.G1
	Fn8765(m, eT+77539, 2293, eT+3787)
	a = m.M
	ar = 0
j:
	m.G0 = b + 112
	return ar
h:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aU == 0 {
		goto i
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eP {
		goto i
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eQ
	if eQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	goto i
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aT + 77579
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aT + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aT + 27635
	gj = m.G15
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = m.Env.PyErr_Format(m, gk, aT+124861, b+32)
	a = m.M
	goto h
aI:
	aq = L + 2
	goto c
aJ:
	aq = L + 3
	goto c
k:
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	O = *(*int32)(unsafe.Add(a, uint32(b)+84))
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	bO = *(*int32)(unsafe.Add(a, uint32(O)+4))
	e8 = m.G16
	e9 = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[518])))
	if bO == e8 {
		goto aK
	}
	fa = m.G35
	if bO != fa {
		goto aL
	}
aK:
	fb = Fn8924(m, O, bP)
	a = m.M
	l = fb
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	if l != 0 {
		goto aN
	}
	bQ = 0
	ak = bQ
	al = bQ
	am = 2302
l:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aP == 0 {
		goto p
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eC {
		goto p
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eD
	if eD != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
p:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aQ == 0 {
		goto q
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eE {
		goto q
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eF
	if eF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
q:
	eG = m.G1
	Fn8765(m, eG+77539, am, eG+3787)
	a = m.M
	an = 0
	ao = ak
	ap = al
aO:
	if ao == 0 {
		goto r
	}
	eH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eH {
		goto r
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eI
	if eI != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
r:
	if ap == 0 {
		goto s
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eJ {
		goto s
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eK
	if eK != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
s:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aR == 0 {
		goto t
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eL {
		goto t
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eM
	if eM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
t:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aS == 0 {
		ar = an
		goto j
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eN {
		ar = an
		goto j
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eO
	if eO != 0 {
		ar = an
		goto j
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	ar = an
	goto j
aa:
	bJ = (2 - l2) & 3
	if bJ == 0 {
		a2 = l2
		goto aP
	}
	a0 = l2
	a1 = b + 80 + l2<<2
	bK = bJ
aQ:
	e3 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if e3 == 0 {
		aq = a0
		goto c
	}
	bL = a0 + 1
	bM = bK + -1
	if bM != 0 {
		a0 = bL
		a1 = a1 + 4
		bK = bM
		goto aQ
	}
	a2 = bL
aP:
	if uint32(l2+1) < 3 {
		goto k
	}
	L = a2
	N = b + 80 + a2<<2
aR:
	e4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if e4 == 0 {
		aq = L
		goto c
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if e5 != 0 {
		goto aS
	}
	aq = L + 1
	goto c
aF:
	e1 = m.G1
	e2 = Fn8903(m, l3, bE, b+64, b+80, l2, as, e1+77579)
	a = m.M
	if e2 < 0 {
		goto h
	}
	goto aa
Y:
	if l2 != 2 {
		goto aH
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	bH = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bH {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bH + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bI {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bI + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aZ
	goto k
Z:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bG = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bG {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bG + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aX
	eW = m.G1
	eX = Fn8903(m, l3, bE, b+64, b+80, l2, as, eW+77579)
	a = m.M
	if eX < 0 {
		goto h
	}
	if 1 < uint32(l2) {
		goto k
	}
	goto aa
aG:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bF {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bF + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aW
	goto Z
aS:
	e6 = *(*int32)(unsafe.Add(a, uint32(N+8)))
	if e6 == 0 {
		goto aI
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(N+12)))
	if e7 == 0 {
		goto aJ
	}
	bN = L + 4
	if bN != 2 {
		L = bN
		N = N + 16
		goto aR
	}
	goto k
aL:
	fc = m.Env.PyObject_GetItem(m, O, bP)
	a = m.M
	l = fc
	goto aM
aN:
	bR = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fd = m.G14
	if bR == fd {
		goto aX
	}
	fe = m.G13
	if bR != fe {
		goto aY
	}
aX:
	bS = *(*int32)(unsafe.Add(a, uint32(l)))
	if bS <= 1073741823 {
		goto aZ
	}
	ay = 0
	g = l
	X = 0
u:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a4
	i = a4
	j = ay
	e = a4
b:
	if X != 0 {
		goto a0
	}
	fh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fi = m.G14
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fh != fi {
		goto a1
	}
	if b0 <= j {
		goto m
	}
	fj = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(fj+j<<2)))
	b1 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if b1 < 1073741824 {
		b3 = b1
		a7 = a5
		goto ab
	}
	az = a5
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = az
	h = az
	y = j + 1
a2:
	if i == 0 {
		goto v
	}
	ch = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ch {
		goto v
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ci
	if ci != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	z = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fu = *(*int32)(unsafe.Add(a, uint32(z)+92))
	a9 = fu
a3:
	G = *(*int32)(unsafe.Add(a, uint32(a9)))
	if G == 0 {
		goto a4
	}
	fv = m.G5
	if G != fv {
		goto a5
	}
a4:
	cj = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if cj != 0 {
		a9 = cj
		goto a3
	}
	ba = 0
	H = ba
	k = ba
	n = ba
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	cm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cm {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cm + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	fx = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[519])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aA = m.Env.PyObject_VectorcallMethod(m, fy, b+64, int32(-2147483646), int32(0))
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cn {
		goto ad
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = co
	if co != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ad:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cp
	if aA == cp {
		goto a8
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cq {
		goto ae
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cr
	if cr != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ae:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cs
	if k == cs {
		goto w
	}
	ct = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ct {
		goto w
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cu
	if cu != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	if H == 0 {
		goto x
	}
	cv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cv {
		goto x
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cw
	if cw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
x:
	if n == 0 {
		i = h
		j = y
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cx {
		i = h
		j = y
		goto b
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cy
	if cy != 0 {
		i = h
		j = y
		goto b
	}
	dV = e
a9:
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	i = h
	j = y
	e = dV
	goto b
a:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aO == 0 {
		goto y
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ey {
		goto y
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ez
	if ez != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
y:
	if q == 0 {
		ak = p
		al = r
		am = s
		goto l
	}
	eA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eA {
		ak = p
		al = r
		am = s
		goto l
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eB
	if eB != 0 {
		ak = p
		al = r
		am = s
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	ak = p
	al = r
	am = s
	goto l
af:
	if 1073741823 < a3 {
		ay = av
		g = aw
		X = ax
		goto u
	}
	bZ = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bZ
	if bZ != 0 {
		ay = av
		g = aw
		X = ax
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	ay = av
	g = aw
	X = ax
	goto u
aY:
	bV = 0
	bW = 2302
	au = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if au != 0 {
		goto ba
	}
	bX = 0
	p = bX
	q = bX
	r = bV
	s = bW
	goto a
aZ:
	bT = bS + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = bT
	bU = 0
	a3 = bT
	av = bU
	aw = l
	ax = bU
	goto af
ba:
	ff = *(*int32)(unsafe.Add(a, uint32(au)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(ff)+112))
	if bY == 0 {
		p = 0
		q = au
		r = bV
		s = bW
		goto a
	}
	fg = *(*int32)(unsafe.Add(a, uint32(l)))
	a3 = fg
	av = -1
	aw = au
	ax = bY
	goto af
n:
	er = *(*int32)(unsafe.Add(a, uint32(z)+92))
	aN = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(er))) = H
	if aN == 0 {
		goto z
	}
	es = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < es {
		goto z
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = et
	if et != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
z:
	if k == 0 {
		goto A
	}
	eu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eu {
		goto A
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ev
	if ev != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	if n != 0 {
		goto bb
	}
	p = h
	q = g
	r = J
	s = K
	goto a
d:
	ag = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aI
	if D == aI {
		goto B
	}
	dX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dX {
		goto B
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dY
	if dY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
B:
	if E == 0 {
		goto C
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dZ {
		goto C
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d0
	if d0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
C:
	if B == 0 {
		goto D
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d1 {
		goto D
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d2
	if d2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
D:
	if C == 0 {
		goto E
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d3 {
		goto E
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d4
	if d4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
E:
	d5 = *(*int32)(unsafe.Add(a, uint32(ag)+92))
	x = *(*int32)(unsafe.Add(a, uint32(d5)))
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(d5))) = bz
	if x == bz {
		goto bc
	}
	gg = m.G5
	if x != gg {
		goto bd
	}
bc:
	if x == 0 {
		goto F
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < d6 {
		goto F
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d7
	if d7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
F:
	ea = 0
	ai = ea
	eb = bz
	aj = ea
be:
	Fn8918(m, ag, b+96, b+92, b+88)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ec {
		goto ag
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ed
	if ed != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ag:
	ee = *(*int32)(unsafe.Add(a, uint32(ag)+92))
	aJ = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eb
	if aJ == 0 {
		goto G
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ef {
		goto G
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eg
	if eg != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
G:
	if aj == 0 {
		goto H
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eh {
		goto H
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ei
	if ei != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
H:
	if ai == 0 {
		goto I
	}
	ej = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ej {
		goto I
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ek
	if ek != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
I:
	V = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aL == 0 {
		goto ah
	}
	gh = *(*int32)(unsafe.Add(a, uint32(aL)+20))
	if gh == V {
		goto ah
	}
	gi = m.Env.PyException_SetTraceback(m, aL, V)
	a = m.M
ah:
	aM = *(*int32)(unsafe.Add(a, uint32(ag)+88))
	*(*int32)(unsafe.Add(a, uint32(ag)+88)) = aL
	if aM == 0 {
		goto J
	}
	el = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < el {
		goto J
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = em
	if em != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
J:
	if aK == 0 {
		goto K
	}
	en = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < en {
		goto K
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eo
	if eo != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
K:
	if V == 0 {
		goto L
	}
	ep = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ep {
		goto L
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eq
	if eq != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
L:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bC
	J = ae
	K = af
	goto n
M:
	by = 0
	B = bw
	C = by
	ae = e
	af = bx
	D = by
	E = by
	goto d
ai:
	bw = 0
	bx = 2306
	goto M
bf:
	B = ad
	C = dW
	ae = o
	af = aE
	D = w
	E = 0
	goto d
m:
	b5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b5 {
		goto aj
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b6
	if b6 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b7 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b7 + 1
bg:
	b8 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	fn = m.G16
	fo = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[520])))
	if b8 == fn {
		goto bh
	}
	fp = m.G35
	if b8 != fp {
		goto bi
	}
bh:
	fq = Fn8924(m, O, b9)
	a = m.M
	F = fq
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	ca = 2309
	if F != 0 {
		goto bk
	}
	p = i
	q = 0
	r = e
	s = ca
	goto a
a0:
	a8 = m.T0[X].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a8
	if a8 != 0 {
		h = a8
		y = j
		goto a2
	}
	b4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b4 == 0 {
		goto m
	}
	fk = m.G25
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = Fn8789(m, b4, fl)
	a = m.M
	if fm != 0 {
		goto bl
	}
	p = i
	q = g
	r = e
	s = 2302
	goto a
ab:
	*(*int32)(unsafe.Add(a, uint32(a7))) = b3 + 1
	az = a7
	goto ac
a1:
	if b0 <= j {
		goto m
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g+16+j<<2)))
	b2 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < b2 {
		az = a6
		goto ac
	}
	b3 = b2
	a7 = a6
	goto ab
bl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
bi:
	fr = m.Env.PyObject_GetItem(m, O, b9)
	a = m.M
	F = fr
	goto bj
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	fs = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[519])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	cb = m.Env.PyObject_VectorcallMethod(m, ft, b+64, int32(-2147483646), int32(0))
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cc {
		goto ak
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cd
	if cd != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	ce = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ce {
		goto al
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cf
	if cf != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
al:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cg
	if cb != 0 {
		an = cb
		ao = i
		ap = e
		goto aO
	}
	p = i
	q = cg
	r = e
	s = ca
	goto a
a5:
	ck = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ck {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ck + 1
bm:
	bb = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cl {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cl + 1
bn:
	fw = m.Env.PyException_GetTraceback(m, G)
	a = m.M
	H = G
	k = bb
	n = fw
	goto a6
am:
	goto bf
a8:
	A = *(*int32)(unsafe.Add(a, uint32(z)+88))
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(z)+88)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	if A != 0 {
		goto bo
	}
	cz = 0
	u = cz
	d = cz
N:
	cC = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[521])))
	bd = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[522])))
	fA = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, fz, bd, fA)
	a = m.M
	if Y == 0 {
		goto bp
	}
	cD = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cD {
		f = Y
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cD + 1
	f = Y
an:
	if d == f {
		aC = 1
		goto O
	}
	fE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+84))
	if -1 < fF {
		goto P
	}
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if fG&64 == 0 {
		goto P
	}
	fH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(fH)+84))
	if -1 < cG {
		goto ao
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if fI&64 == 0 {
		goto ao
	}
	cH = 1
	if d == f {
		Z = cH
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if be == 0 {
		goto bq
	}
	cI = *(*int32)(unsafe.Add(a, uint32(be)+8))
	if 1 <= cI {
		goto br
	}
	cM = 0
bs:
	aC = cM
O:
	cU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cU {
		goto ap
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cV
	if cV != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ap:
	if A == 0 {
		goto aq
	}
	fR = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if fR == u {
		goto aq
	}
	fS = m.Env.PyException_SetTraceback(m, A, u)
	a = m.M
aq:
	aD = *(*int32)(unsafe.Add(a, uint32(z)+88))
	*(*int32)(unsafe.Add(a, uint32(z)+88)) = A
	if aD == 0 {
		goto Q
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cW {
		goto Q
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cX
	if cX != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
Q:
	if d == 0 {
		goto R
	}
	cY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cY {
		goto R
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cZ
	if cZ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
R:
	if u == 0 {
		goto S
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c0 {
		goto S
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c1
	if c1 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
S:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bp
	if aC != 0 {
		goto bt
	}
	J = e
	K = 2304
	goto n
bo:
	P = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P
	cA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cA {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cA + 1
bu:
	Q = *(*int32)(unsafe.Add(a, uint32(A)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	if Q == 0 {
		u = 0
		d = P
		goto N
	}
	cB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cB {
		u = Q
		d = P
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cB + 1
	u = Q
	d = P
	goto N
bp:
	cE = m.Env.PyErr_Occurred(m)
	a = m.M
	if cE == 0 {
		goto ar
	}
	fB = m.G22
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = m.Env.PyErr_GivenExceptionMatches(m, cE, fC)
	a = m.M
	if fD != 0 {
		goto bv
	}
	J = e
	K = 2305
	goto n
ar:
	cF = Fn8768(m, bd)
	a = m.M
	if cF != 0 {
		f = cF
		goto an
	}
	J = e
	K = 2305
	goto n
bv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ar
P:
	fQ = m.Env.PyErr_GivenExceptionMatches(m, d, f)
	a = m.M
	aC = fQ
	goto O
ao:
	if cG&67108864 == 0 {
		goto P
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= bi {
		goto bw
	}
	bo = 0
as:
	aC = bo
	goto O
e:
	cM = Z
	goto bs
bq:
	bh = d
bx:
	if bh == 0 {
		goto by
	}
	cL = *(*int32)(unsafe.Add(a, uint32(bh)+128))
	if cL != f {
		bh = cL
		goto bx
	}
	Z = cH
	goto e
br:
	bf = be + 16
	bg = cI + -1
bz:
	cJ = *(*int32)(unsafe.Add(a, uint32(bf)))
	cK = base.B2i32(cJ == f)
	if cJ == f {
		Z = cK
		goto e
	}
	if bg != 0 {
		bf = bf + 4
		bg = bg + -1
		goto bz
	}
	Z = cK
	goto e
by:
	fJ = m.G24
	Z = base.B2i32(f == fJ)
	goto e
bw:
	bj = f + 16
	cN = bi
bA:
	fK = *(*int32)(unsafe.Add(a, uint32(bj)))
	if d == fK {
		goto bB
	}
	cO = cN + -1
	if cO != 0 {
		bj = bj + 4
		cN = cO
		goto bA
	}
	bk = 0
bC:
	R = *(*int32)(unsafe.Add(a, uint32(f+16+bk<<2)))
	fL = *(*int32)(unsafe.Add(a, uint32(R)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+84))
	if -1 < fM {
		goto f
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(R)+87)))
	if fN&64 == 0 {
		goto f
	}
	aB = 1
	if d == R {
		aa = aB
		goto g
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if bl == 0 {
		goto bD
	}
	cP = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	if cP < 1 {
		goto f
	}
	bm = bl + 16
	cQ = cP
bE:
	fO = *(*int32)(unsafe.Add(a, uint32(bm)))
	if fO == R {
		aa = aB
		goto g
	}
	cR = cQ + -1
	if cR == 0 {
		goto f
	}
	bm = bm + 4
	cQ = cR
	goto bE
bB:
	bo = 1
	goto as
g:
	bo = aa
	goto as
bF:
	aa = 0
	goto g
f:
	cT = bk + 1
	if cT != bi {
		bk = cT
		goto bC
	}
	goto bF
bD:
	bn = d
bG:
	if bn == 0 {
		goto bH
	}
	cS = *(*int32)(unsafe.Add(a, uint32(bn)+128))
	if cS != R {
		bn = cS
		goto bG
	}
	aa = aB
	goto g
bH:
	fP = m.G24
	if R == fP {
		aa = aB
		goto g
	}
	goto f
bt:
	c2 = m.G1
	Fn8765(m, c2+77539, 2304, c2+3787)
	a = m.M
	Fn8918(m, z, b+100, b+104, b+108)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c3 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = c3 + 1
bI:
	c4 = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[521])))
	bq = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[523])))
	fU = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, fT, bq, fU)
	a = m.M
	if ab == 0 {
		goto bJ
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c5 {
		t = ab
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = c5 + 1
	t = ab
at:
	c8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fY = m.G16
	fZ = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[524])))
	if c8 == fY {
		goto bK
	}
	f0 = m.G35
	if c8 != f0 {
		goto bL
	}
bK:
	f1 = Fn8924(m, h, c9)
	a = m.M
	S = f1
bM:
	da = 2306
	if S == 0 {
		bw = t
		bx = da
		goto M
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	f4 = m.G12
	if f3 == f4 {
		goto bN
	}
	ac = t
	df = -2147483647
	T = 0
	dg = b + 68
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	o = Fn8758(m, ac, dg, df)
	a = m.M
	if T == 0 {
		goto T
	}
	dh = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dh {
		goto T
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = di
	if di != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
T:
	dj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dj {
		goto au
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dk
	if dk != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
au:
	dl = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dl {
		goto av
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dm
	if dm != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
av:
	ad = 0
	if o == ad {
		bw = ad
		bx = da
		goto M
	}
	if e == 0 {
		goto U
	}
	dn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dn {
		goto U
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = do
	if do != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
U:
	f5 = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[525])))
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(f6)+72))
	if dq == 0 {
		goto bP
	}
	f7 = m.T0[dq].(func(*base.Module, int32, int32) int32)(m, c, dp)
	a = m.M
	w = f7
bQ:
	aE = 2307
	if w != 0 {
		goto bR
	}
	bt = 0
	B = ad
	C = bt
	ae = o
	af = aE
	D = bt
	E = bt
	goto d
bJ:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto bS
	}
	fV = m.G22
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = m.Env.PyErr_GivenExceptionMatches(m, c6, fW)
	a = m.M
	if fX == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bS:
	c7 = Fn8768(m, bq)
	a = m.M
	if c7 == 0 {
		goto ai
	}
	t = c7
	goto at
bL:
	f2 = m.Env.PyObject_GetItem(m, h, c9)
	a = m.M
	S = f2
	goto bM
bN:
	br = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(t)+12))
	db = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < db {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = db + 1
bT:
	dc = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < dc {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = dc + 1
bU:
	dd = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dd {
		goto aw
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = de
	if de != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aw:
	ac = br
	df = 2
	T = bs
	dg = b + 64
	goto bO
bP:
	f8 = m.Env.PyObject_GetAttr(m, c, dp)
	a = m.M
	w = f8
	goto bQ
bR:
	dr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dr {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dr + 1
bV:
	f9 = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[526])))
	ga = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(ga)+72))
	if dt == 0 {
		goto bW
	}
	gb = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, c, ds)
	a = m.M
	aF = gb
bX:
	if aF == 0 {
		dW = c
		goto am
	}
	I = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if I != 0 {
		goto bY
	}
	B = ad
	C = c
	ae = o
	af = aE
	D = w
	E = aF
	goto d
bW:
	gc = m.Env.PyObject_GetAttr(m, c, ds)
	a = m.M
	aF = gc
	goto bX
bY:
	du = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < du {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = du + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[527])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	U = m.Env.PyObject_VectorcallMethod(m, ge, b+64, int32(-2147483646), int32(0))
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dv {
		goto ax
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dw
	if dw != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ax:
	dx = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dx {
		goto ay
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dy
	if dy != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ay:
	if U == 0 {
		dW = 0
		goto am
	}
	dz = 0
	gf = m.Env.PyObject_SetItem(m, w, U, v)
	a = m.M
	if !(dz <= gf) {
		B = U
		C = 0
		ae = o
		af = aE
		D = w
		E = dz
		goto d
	}
	dA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dA {
		goto az
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dB
	if dB != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
az:
	dC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dC {
		goto aA
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dD
	if dD != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aA:
	dE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dE {
		goto aB
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dF
	if dF != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aB:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+100))
	dG = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dG {
		goto aC
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = dH
	if dH != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bv = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dI = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dI {
		goto aD
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = dJ
	if dJ != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
aD:
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dK
	aG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aG == dK {
		goto V
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dL {
		goto V
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dM
	if dM != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
V:
	dN = *(*int32)(unsafe.Add(a, uint32(z)+92))
	aH = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = H
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dO
	if aH == dO {
		goto W
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dP {
		goto W
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dQ
	if dQ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
W:
	if k == 0 {
		goto X
	}
	dR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dR {
		goto X
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dS
	if dS != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
X:
	if n == 0 {
		i = h
		j = y
		e = o
		goto b
	}
	dT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dT {
		i = h
		j = y
		e = o
		goto b
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dU
	if dU != 0 {
		i = h
		j = y
		e = o
		goto b
	}
	dV = o
	goto a9
bd:
	bA = *(*int32)(unsafe.Add(a, uint32(x)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < d8 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = d8 + 1
b0:
	ah = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if ah != 0 {
		goto b1
	}
	bB = 0
aE:
	ai = bB
	eb = x
	aj = bA
	goto be
b1:
	d9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < d9 {
		bB = ah
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = d9 + 1
	bB = ah
	goto aE
bb:
	ew = *(*int32)(unsafe.Add(a, uint32(n)))
	if !(ew <= 1073741823) {
		p = h
		q = g
		r = J
		s = K
		goto a
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ex
	if ex != 0 {
		p = h
		q = g
		r = J
		s = K
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	p = h
	q = g
	r = J
	s = K
	goto a
}
func Fn9221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bG, ep, b, bH, ap, bI, aL, bJ, aM, bK, aN, bL, eq, er, aO, bM int32
	var aP, bN, aQ, bO, aq, es, et, eu, ev, ew, bP, bQ, aR, aS, ex, aT int32
	var aU, V, W, ey, ez, eA, eB, bR, v, bS, eC, aV, eD, eE, aW, aX int32
	var bT, bU, bV, bW, aa, X, bX, bY, f, bZ, b0, b1, b2, b3, b4, eF int32
	var eG, b5, eH, eI, eJ, k, b6, eK, ab, eL, eM, aY, eN, eO, eP, w int32
	var eQ, eR, eS, eT, eU, aZ, b7, b8, b9, ca, a0, eV, ac, cb, cc, cd int32
	var eW, eX, ce, eY, eZ, e0, a1, ar, cf, d, cg, e1, e2, ch, e3, e4 int32
	var e5, c, ad, a2, e6, ae, e7, e8, a3, e9, fa, fb, fc, ci, x, fd int32
	var fe, ff, fg, fh, a4, cj, ck, cl, cm, fi, af, fj, fk, a5, fl, fm int32
	var fn, cn, y, fo, fp, fq, fr, fs, a6, co, cp, cq, ft, ag, cr, cs int32
	var a7, fu, fv, s, a8, fw, ct, fx, fy, fz, fA, fB, fC, fD, fE, fF int32
	var fG, fH, as, z, cu, fI, fJ, fK, cv, cw, Y, cx, cy, fL, fM, a9 int32
	var ba, cz, cA, cB, cC, Z, cD, K, cE, cF, fN, L, cG, ah, cH, cI int32
	var cJ, cK, cL, cM, bb, cN, cO, ai, cP, cQ, cR, cS, cT, bc, bd, cU int32
	var cV, cW, fO, cX, fP, cY, fQ, fR, g, fS, cZ, fT, fU, fV, c0, fW int32
	var c1, fX, fY, c2, fZ, c3, c4, c5, c6, N, c7, f0, f1, be, bf, c8 int32
	var c9, f2, at, au, av, bg, bh, e, da, db, dc, dd, de, i, j, f3 int32
	var f4, bi, df, f5, bj, bk, dg, f6, dh, f7, bl, f8, bm, di, f9, bn int32
	var ga, gb, bo, dj, dk, bp, dl, bq, dm, dn, gc, gd, ge, aw, do, dp int32
	var dq, dr, ds, dt, du, gf, gg, gh, h, gi, gj, aj, ak, dv, al, dw int32
	var dx, dy, ax, gk, gl, gm, gn, gp, dz, dA, dB, gq, A, dC, dD, dE int32
	var gr, br, O, am, dF, gs, dG, dH, gt, gu, gv, gw, gx, bs, bt, bu int32
	var dI, dJ, t, u, dK, dL, dM, dN, gy, gz, gA, l, n, o, p, q int32
	var r, dO, dP, bv, bw, dQ, dR, dS, P, G, H, I, dT, dU, dV, dW int32
	var dX, dY, ay, bx, by, bz, bA, bB, bC, bD, dZ, d0, d1, bE, B, C int32
	var D, E, F, d2, gB, az, aA, bF, aB, aC, aD, d3, Q, R, S, T int32
	var U, d4, d5, d6, d7, d8, d9, ea, eb, J, aE, ec, ed, aF, ee, ef int32
	var aG, eg, eh, an, aH, gC, gD, gE, aI, ei, ej, aJ, ek, el, aK, em int32
	var en, eo, ao int32
	var gF, gG int64
	_, _, _, _, _, _ = eu, fV, gq, gv, gA, gE
	bG = 0
	ep = m.G0
	b = ep - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 0
	bH = m.G1
	gF = *(*int64)(unsafe.Add(a, uint32(bH)+uint32(_consts[528])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(bH)+uint32(_consts[529])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gG
	if l3 == bG {
		goto N
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ap < 0 {
		goto g
	}
	if ap == 0 {
		goto N
	}
	bI = l1 + l2<<2
	switch l2 {
	case 0:
		goto au
	case 1:
		goto O
	case 2:
		goto P
	case 3:
		goto av
	default:
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq + 109833
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aq + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq + 27635
	es = m.G15
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = m.Env.PyErr_Format(m, et, aq+124861, b+64)
	a = m.M
h:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aJ == 0 {
		goto t
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ek {
		goto t
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = el
	if el != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
t:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aK == 0 {
		goto u
	}
	em = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < em {
		goto u
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = en
	if en != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
u:
	eo = m.G1
	Fn9155(m, eo+107811, 142, eo+2093)
	a = m.M
	ao = 0
i:
	m.G0 = b + 176
	return ao
g:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aI == 0 {
		goto h
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ei {
		goto h
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ej
	if ej != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 3
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aH + 109833
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aH + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aH + 27635
	gC = m.G15
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_Format(m, gD, aH+124861, b+96)
	a = m.M
	goto g
ax:
	an = W + 2
	goto e
ay:
	an = W + 3
	goto e
az:
	an = l2 + aS
	goto e
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bS {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bS + 1
aA:
	eC = *(*int32)(unsafe.Add(a, uint32(b)+148))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+144))
	eD = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eE = m.G12
	if eD == eE {
		goto aB
	}
	aa = v
	X = 0
	bX = b + 132
	bY = -2147483647
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = X
	f = Fn9148(m, aa, bX, bY)
	a = m.M
	if X == 0 {
		goto v
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bZ {
		goto v
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b0
	if b0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
v:
	b1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b1 {
		goto Q
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b2
	if b2 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
Q:
	if f != 0 {
		goto aD
	}
	b3 = m.G1
	Fn9155(m, b3+107811, 143, b3+2093)
	a = m.M
	J = 0
k:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aE == 0 {
		goto w
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ec {
		goto w
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ed
	if ed != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
w:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aF == 0 {
		goto x
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ee {
		goto x
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ef
	if ef != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
x:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aG == 0 {
		ao = J
		goto i
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eg {
		ao = J
		goto i
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eh
	if eh != 0 {
		ao = J
		goto i
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	ao = J
	goto i
R:
	bP = 3
	bQ = l2 & bP
	if bQ == bP {
		aU = l2
		goto aE
	}
	aR = b + 144 + l2<<2
	aS = 0
aF:
	ex = *(*int32)(unsafe.Add(a, uint32(aR)))
	if ex == 0 {
		goto az
	}
	aT = aS + 1
	if bQ^aT != 3 {
		aR = aR + 4
		aS = aT
		goto aF
	}
	aU = l2 + aT
aE:
	if uint32(l2) < 3 {
		goto j
	}
	V = b + 144 + aU<<2
	W = aU
aG:
	ey = *(*int32)(unsafe.Add(a, uint32(V)))
	if ey == 0 {
		an = W
		goto e
	}
	ez = *(*int32)(unsafe.Add(a, uint32(V+4)))
	if ez != 0 {
		goto aH
	}
	an = W + 1
	goto e
au:
	ev = m.G1
	ew = Fn9212(m, l3, bI, b+128, b+144, l2, ap, ev+109833)
	a = m.M
	if ew < 0 {
		goto g
	}
	goto R
N:
	if l2 != 3 {
		goto aw
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	bM = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bM {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bM + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bN {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bN + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bO {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bO + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aQ
	goto j
O:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	bL = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bL {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bL + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aN
	eq = m.G1
	er = Fn9212(m, l3, bI, b+128, b+144, l2, ap, eq+109833)
	a = m.M
	if er < 0 {
		goto g
	}
	if 2 < uint32(l2) {
		goto j
	}
	goto R
P:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bK {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bK + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aM
	goto O
av:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bJ {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bJ + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aL
	goto P
aH:
	eA = *(*int32)(unsafe.Add(a, uint32(V+8)))
	if eA == 0 {
		goto ax
	}
	eB = *(*int32)(unsafe.Add(a, uint32(V+12)))
	if eB == 0 {
		goto ay
	}
	bR = W + 4
	if bR != 3 {
		V = V + 16
		W = bR
		goto aG
	}
	goto j
aB:
	aW = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bT {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bT + 1
aO:
	bU = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bU {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bU + 1
aP:
	bV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bV {
		goto S
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bW
	if bW != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
S:
	aa = aW
	X = aX
	bX = b + 128
	bY = 2
	goto aC
aD:
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eF = m.G16
	eG = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[530])))
	if b4 == eF {
		goto aQ
	}
	eH = m.G35
	if b4 != eH {
		goto aR
	}
aQ:
	eI = Fn9222(m, f, b5)
	a = m.M
	k = eI
aS:
	b6 = 148
	if k != 0 {
		goto aT
	}
	d0 = 0
	d1 = b6
aU:
	bE = 0
	B = d0
	C = bE
	D = bE
	E = d1
	F = bE
c:
	d2 = m.G1
	Fn9155(m, d2+107811, E, d2+2093)
	a = m.M
	gB = *(*int32)(unsafe.Add(a, uint32(f)))
	az = B
	aA = C
	bF = gB
	aB = D
	aC = 0
	aD = F
aV:
	if 1073741823 < bF {
		Q = az
		R = aA
		S = aB
		T = aC
		U = aD
		goto y
	}
	d3 = bF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d3
	if d3 != 0 {
		Q = az
		R = aA
		S = aB
		T = aC
		U = aD
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	Q = az
	R = aA
	S = aB
	T = aC
	U = aD
y:
	if Q == 0 {
		goto z
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < d4 {
		goto z
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = d5
	if d5 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
z:
	if R == 0 {
		goto A
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < d6 {
		goto A
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = d7
	if d7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
A:
	if S == 0 {
		goto B
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < d8 {
		goto B
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d9
	if d9 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
B:
	if U == 0 {
		J = T
		goto k
	}
	ea = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ea {
		J = T
		goto k
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eb
	if eb != 0 {
		J = T
		goto k
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	J = T
	goto k
aR:
	eJ = m.Env.PyObject_GetItem(m, f, b5)
	a = m.M
	k = eJ
	goto aS
aT:
	eK = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[531])))
	eL = m.G5
	if ab != eL {
		goto aW
	}
	eM = m.G5
	if k != eM {
		goto l
	}
	ac = 1
m:
	cb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cb {
		goto T
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cc
	if cc != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
T:
	if ac == 0 {
		goto aX
	}
	cd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eW = m.G16
	eX = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[532])))
	if cd == eW {
		goto aY
	}
	eY = m.G35
	if cd != eY {
		goto aZ
	}
aY:
	eZ = Fn9222(m, f, ce)
	a = m.M
	a1 = eZ
a0:
	ar = 0
	if a1 != 0 {
		d = a1
		goto C
	}
	B = ar
	C = ar
	D = ar
	E = b6
	F = ar
	goto c
D:
	dZ = 0
	B = d
	C = dZ
	D = dZ
	E = bD
	F = c
	goto c
E:
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	B = bx
	C = by
	D = bz
	E = bB
	F = bC
	goto c
f:
	dT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dT {
		goto U
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dU
	if dU != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
U:
	if G == 0 {
		goto F
	}
	dV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dV {
		goto F
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dW
	if dW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
F:
	if H == 0 {
		bD = I
		goto D
	}
	dX = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dX {
		bD = I
		goto D
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dY
	ay = 0
	if dY != 0 {
		B = d
		C = ay
		D = ay
		E = I
		F = c
		goto c
	}
	bx = d
	by = ay
	bz = ay
	bA = H
	bB = I
	bC = c
	goto E
V:
	dS = 0
	P = dQ
	G = dS
	H = dS
	I = dR
	goto f
G:
	B = d
	C = bv
	D = 0
	E = bw
	F = c
	goto c
a:
	dO = *(*int32)(unsafe.Add(a, uint32(o)))
	if dO <= 1073741823 {
		goto a1
	}
	B = p
	C = l
	D = n
	E = q
	F = r
	goto c
a2:
	eV = m.Env.PyUnicode_Equal(m, k, ab)
	a = m.M
	ac = base.B2i32(eV != 0)
	goto m
l:
	w = m.Env.PyObject_RichCompare(m, k, ab, int32(2))
	a = m.M
	if w != 0 {
		goto a3
	}
	ca = 0
a4:
	a0 = 0
	l = a0
	n = a0
	o = k
	p = ca
	q = 148
	r = a0
	goto a
aW:
	aY = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eN = m.G10
	if aY == eN {
		goto l
	}
	eO = m.G26
	if aY != eO {
		goto a5
	}
	if k != ab {
		goto l
	}
	ac = 1
	goto m
a5:
	eP = m.G27
	if aY != eP {
		goto l
	}
	if k != ab {
		goto a2
	}
	ac = 1
	goto m
a3:
	eQ = m.G18
	if w == eQ {
		goto W
	}
	eR = m.G17
	if w == eR {
		goto W
	}
	eS = m.G5
	if w != eS {
		goto a6
	}
W:
	eT = m.G18
	aZ = base.B2i32(w == eT)
a7:
	b7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b7 {
		goto X
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b8
	if b8 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
X:
	b9 = 0
	if b9 <= aZ {
		ac = aZ
		goto m
	}
	ca = b9
	goto a4
a6:
	eU = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	aZ = eU
	goto a7
C:
	cg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e1 = m.G16
	e2 = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[530])))
	if cg == e1 {
		goto a8
	}
	e3 = m.G35
	if cg != e3 {
		goto a9
	}
a8:
	e4 = Fn9222(m, d, ch)
	a = m.M
	c = e4
ba:
	if c != 0 {
		goto bb
	}
	d0 = d
	d1 = 149
	goto aU
aX:
	cf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cf {
		d = f
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cf + 1
	d = f
	goto C
aZ:
	e0 = m.Env.PyObject_GetItem(m, f, ce)
	a = m.M
	a1 = e0
	goto a0
a9:
	e5 = m.Env.PyObject_GetItem(m, d, ch)
	a = m.M
	c = e5
	goto ba
bb:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto n
	}
	a2 = ad + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if ad == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 2
	if 1073741821 < ad {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	e6 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[533])))
	e7 = m.G5
	if ae != e7 {
		goto bc
	}
	e8 = m.G5
	if c != e8 {
		goto o
	}
H:
	cU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cU {
		goto I
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cV
	if cV != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cW
	fO = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[534])))
	fP = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(fP)+72))
	if cY == cW {
		goto bd
	}
	fQ = m.T0[cY].(func(*base.Module, int32, int32) int32)(m, aV, cX)
	a = m.M
	g = fQ
be:
	if g != 0 {
		goto bf
	}
	bv = 0
	bw = 153
	goto G
J:
	l = bc
	n = 0
	o = c
	p = d
	q = bd
	r = c
	goto a
Y:
	bc = 0
	bd = cT
	goto J
Z:
	if cm == 0 {
		goto H
	}
	fi = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[535])))
	fj = m.G5
	if af != fj {
		goto bg
	}
	fk = m.G5
	if c != fk {
		goto p
	}
	ag = 0
q:
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cr {
		goto aa
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cs
	if cs != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	if ag == 0 {
		goto I
	}
	a7 = 150
	fu = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[536])))
	s = Fn9144(m, fv)
	a = m.M
	if s == 0 {
		bD = a7
		goto D
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fw = m.G27
	if a8 != fw {
		goto bh
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ct {
		z = c
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ct + 1
	z = c
ab:
	cu = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[537])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[538])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fJ
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = z
	fK = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cv = fK + 36
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(z)+16))
	Y = Fn9223(m, b+128, 3, cv, cw<<25>>31+int32(uint32(cw)>>2)&7)
	a = m.M
	if Y != 0 {
		goto bi
	}
	P = s
	G = z
	H = 0
	I = 151
	goto f
o:
	ci = 149
	x = m.Env.PyObject_RichCompare(m, c, ae, int32(3))
	a = m.M
	if x == 0 {
		cT = ci
		goto Y
	}
	fd = m.G18
	if x == fd {
		goto ac
	}
	fe = m.G17
	if x == fe {
		goto ac
	}
	ff = m.G5
	if x != ff {
		goto bj
	}
ac:
	fg = m.G18
	a4 = base.B2i32(x == fg)
bk:
	cj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cj {
		goto ad
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ck
	if ck != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ad:
	cl = 0
	if a4 < cl {
		bc = cl
		bd = ci
		goto J
	}
	cm = a4
	goto Z
bc:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e9 = m.G10
	if a3 == e9 {
		goto o
	}
	fa = m.G26
	if a3 != fa {
		goto bl
	}
	if c == ae {
		goto H
	}
	goto o
bl:
	fb = m.G27
	if a3 != fb {
		goto o
	}
	if c == ae {
		goto H
	}
	fc = m.Env.PyUnicode_Equal(m, c, ae)
	a = m.M
	cm = base.B2i32(fc == 0)
	goto Z
bj:
	fh = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	a4 = fh
	goto bk
bm:
	ft = m.Env.PyUnicode_Equal(m, c, af)
	a = m.M
	ag = base.B2i32(ft == 0)
	goto q
p:
	cn = 149
	y = m.Env.PyObject_RichCompare(m, c, af, int32(3))
	a = m.M
	if y == 0 {
		cT = cn
		goto Y
	}
	fo = m.G18
	if y == fo {
		goto ae
	}
	fp = m.G17
	if y == fp {
		goto ae
	}
	fq = m.G5
	if y != fq {
		goto bn
	}
ae:
	fr = m.G18
	a6 = base.B2i32(y == fr)
bo:
	co = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < co {
		goto af
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cp
	if cp != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
af:
	cq = 0
	if a6 < cq {
		bc = cq
		bd = cn
		goto J
	}
	ag = a6
	goto q
bg:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fl = m.G10
	if a5 == fl {
		goto p
	}
	fm = m.G26
	if a5 != fm {
		goto bp
	}
	if c != af {
		goto p
	}
	ag = 0
	goto q
bp:
	fn = m.G27
	if a5 != fn {
		goto p
	}
	if c != af {
		goto bm
	}
	ag = 0
	goto q
bn:
	fs = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	a6 = fs
	goto bo
bh:
	fx = m.G26
	if a8 != fx {
		goto bq
	}
	fy = m.G26
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+44))
	fA = m.T0[fz].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	as = fA
ag:
	if as != 0 {
		z = as
		goto ab
	}
	dQ = s
	dR = 151
	goto V
bq:
	fB = m.G10
	if a8 == fB {
		fC = m.G10
		fD = *(*int32)(unsafe.Add(a, uint32(fC)+44))
		fE = m.T0[fD].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		as = fE
		goto ag
	}
	fF = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[539])))
	fH = m.Env.PyObject_Format(m, c, fG)
	a = m.M
	as = fH
	goto ag
bi:
	cx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cx {
		goto ah
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cy
	if cy != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ah:
	fL = *(*int32)(unsafe.Add(a, uint32(s)+4))
	fM = m.G12
	if fL == fM {
		goto br
	}
	Z = s
	cD = b + 164
	K = 0
	cE = -2147483647
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = K
	cF = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[540])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fN
	L = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[541])))
	if L == 0 {
		goto bt
	}
	cG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cG {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cG + 1
bu:
	ah = m.Env.PyObject_Vectorcall(m, Z, cD, cE, L)
	a = m.M
	Fn9133(m, K)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cH {
		goto ai
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cI
	if cI != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ai:
	cJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cJ {
		goto aj
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cK
	if cK != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aj:
	cL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cL {
		goto ak
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cM
	if cM != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ak:
	bb = 0
	if ah == bb {
		bv = bb
		bw = a7
		goto G
	}
	Fn9224(m, ah, 0)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cN {
		bv = bb
		bw = a7
		goto G
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cO
	ai = 0
	cP = 150
	if cO == ai {
		bx = d
		by = ai
		bz = ai
		bA = ah
		bB = cP
		bC = c
		goto E
	}
	B = d
	C = ai
	D = ai
	E = cP
	F = c
	goto c
br:
	a9 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cz {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cz + 1
bv:
	cA = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cA {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cA + 1
bw:
	cB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cB {
		goto al
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cC
	if cC != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
al:
	Z = a9
	cD = b + 160
	K = ba
	cE = 2
	goto bs
bt:
	cQ = 0
	if K == cQ {
		goto K
	}
	cR = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cR {
		goto K
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cS
	if cS != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
K:
	P = Z
	G = cQ
	H = Y
	I = 150
	goto f
bd:
	fR = m.Env.PyObject_GetAttr(m, aV, cX)
	a = m.M
	g = fR
	goto be
bf:
	fS = m.G5
	if g == fS {
		cZ = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = cZ + 20102
		fT = m.G4
		fU = *(*int32)(unsafe.Add(a, uint32(fT)))
		fV = m.Env.PyErr_Format(m, fU, cZ+125025, b)
		a = m.M
		c0 = 0
		fW = m.G5
		P = fW
		G = c0
		H = c0
		I = 153
		goto f
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fX = m.G16
	fY = m.G1
	if c1 == fX {
		goto bx
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[542])))
	fZ = m.G35
	if c1 != fZ {
		goto by
	}
bx:
	c3 = m.Env.PyDict_Size(m, g)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if c4 <= 1073741823 {
		goto bz
	}
	av = g
	bg = 1
	bh = c3
am:
	if av != 0 {
		e = av
		da = bg
		db = bh
		goto an
	}
	dQ = g
	dR = 153
	goto V
an:
	dc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dc {
		goto ao
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dd
	if dd != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ao:
	de = 0
	i = de
	j = de
bA:
	if da == 0 {
		goto bB
	}
	f3 = m.Env.PyDict_Size(m, e)
	a = m.M
	if db != f3 {
		goto bC
	}
	f4 = m.Env.PyDict_Next(m, e, b+172, b+128, b+160)
	a = m.M
	if f4 == 0 {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+128))
	df = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < df {
		bj = bi
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = df + 1
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bj = f5
bD:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+160))
	dg = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dg {
		t = bk
		u = bj
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dg + 1
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	t = f6
	u = bj
d:
	if j == 0 {
		goto L
	}
	dK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dK {
		goto L
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dL
	if dL != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	if i == 0 {
		goto M
	}
	dM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dM {
		goto M
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dN
	if dN != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	gy = m.Env.PyObject_SetItem(m, d, u, t)
	a = m.M
	if 0 <= gy {
		i = t
		j = u
		goto bA
	}
	l = u
	n = t
	o = e
	p = d
	q = 154
	r = c
	goto a
ap:
	e = N
	da = 0
	db = 0
	goto an
by:
	if c2 == 0 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = g
	c6 = 0
	N = m.Env.PyObject_VectorcallMethod(m, c2, b+128, int32(-2147483647), c6)
	a = m.M
	if N != 0 {
		goto bF
	}
	P = g
	G = c6
	H = 0
	I = 153
	goto f
bz:
	c5 = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = c4 + c5
	av = g
	bg = c5
	bh = c3
	goto am
r:
	av = at
	bg = au
	bh = 0
	goto am
bE:
	f2 = m.Env.PyObject_GetIter(m, g)
	a = m.M
	at = f2
	au = 0
	goto r
bF:
	c7 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	f0 = m.G13
	if c7 == f0 {
		goto ap
	}
	f1 = m.G14
	if c7 == f1 {
		goto ap
	}
	be = m.Env.PyObject_GetIter(m, N)
	a = m.M
	bf = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c8 {
		at = be
		au = bf
		goto r
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c9
	if c9 != 0 {
		at = be
		au = bf
		goto r
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	at = be
	au = bf
	goto r
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	gz = m.G1
	gA = m.Env.PyErr_Format(m, dz, gz+124945, b+48)
	a = m.M
	l = j
	n = i
	o = e
	p = d
	q = ax
	r = c
	goto a
s:
	gi = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(gi)+87)))
	if gj&4 == 0 {
		goto bH
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aj != 2 {
		goto bI
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dv = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dv {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = dv + 1
bJ:
	al = *(*int32)(unsafe.Add(a, uint32(h)+20))
	dw = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dw {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dw + 1
bK:
	dx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dx {
		t = al
		u = ak
		goto d
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dy
	if dy != 0 {
		t = al
		u = ak
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	t = al
	u = ak
	goto d
bC:
	gf = m.G1
	gg = m.G6
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	m.Env.PyErr_SetString(m, gh, gf+48711)
	a = m.M
	l = j
	n = i
	o = e
	p = d
	q = 153
	r = c
	goto a
b:
	dr = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dr {
		goto aq
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ds
	if ds != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aq:
	dt = *(*int32)(unsafe.Add(a, uint32(f)))
	if dt <= 1073741823 {
		goto bL
	}
	Q = d
	R = j
	S = i
	T = f
	U = c
	goto y
bB:
	dh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f7 = m.G13
	if dh != f7 {
		goto bM
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+172))
	f8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f8 <= bl {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bl + 1
	bm = *(*int32)(unsafe.Add(a, uint32(e+16+bl<<2)))
	di = *(*int32)(unsafe.Add(a, uint32(bm)))
	if di < 1073741824 {
		dk = di
		bp = bm
		goto ar
	}
	h = bm
	goto s
bN:
	dl = m.Env.PyIter_Next(m, e)
	a = m.M
	if dl != 0 {
		h = dl
		goto s
	}
	bq = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(bq)+88))
	if dm == 0 {
		goto b
	}
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	if dn == 0 {
		goto b
	}
	gc = m.G25
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = Fn9218(m, dn, gd)
	a = m.M
	if ge != 0 {
		goto bO
	}
	l = j
	n = i
	o = e
	p = d
	q = 153
	r = c
	goto a
ar:
	*(*int32)(unsafe.Add(a, uint32(bp))) = dk + 1
	h = bp
	goto s
bM:
	f9 = m.G14
	if dh != f9 {
		goto bN
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ga = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ga <= bn {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bn + 1
	gb = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(gb+bn<<2)))
	dj = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741824 <= dj {
		h = bo
		goto s
	}
	dk = dj
	bp = bo
	goto ar
bO:
	aw = *(*int32)(unsafe.Add(a, uint32(bq)+88))
	do = 0
	*(*int32)(unsafe.Add(a, uint32(bq)+88)) = do
	if aw == do {
		goto b
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dp {
		goto b
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dq
	if dq != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	goto b
bL:
	du = dt + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = du
	az = d
	aA = j
	bF = du
	aB = i
	aC = f
	aD = c
	goto aV
bH:
	A = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if A != 0 {
		goto bP
	}
	dC = 0
	bs = dC
	bt = dC
	bu = h
as:
	Fn9133(m, A)
	a = m.M
	Fn9133(m, bt)
	a = m.M
	Fn9133(m, bs)
	a = m.M
	Fn9133(m, bu)
	a = m.M
	l = j
	n = i
	o = e
	p = d
	q = 153
	r = c
	goto a
bI:
	ax = 153
	if aj < 0 {
		l = j
		n = i
		o = e
		p = d
		q = ax
		r = c
		goto a
	}
	gk = m.G5
	if h == gk {
		gl = m.G1
		gm = m.G15
		gn = *(*int32)(unsafe.Add(a, uint32(gm)))
		m.Env.PyErr_SetString(m, gn, gl+65775)
		a = m.M
		l = j
		n = i
		o = e
		p = d
		q = ax
		r = c
		goto a
	}
	gp = m.G9
	dz = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1 < uint32(aj) {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj
	dA = m.G1
	if aj == 1 {
		goto bQ
	}
	dB = 27635
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dA + dB
	gq = m.Env.PyErr_Format(m, dz, dA+53039, b+32)
	a = m.M
	l = j
	n = i
	o = e
	p = d
	q = ax
	r = c
	goto a
bQ:
	dB = 125320
	goto bR
bS:
	dI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dI {
		t = am
		u = O
		goto d
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dJ
	if dJ != 0 {
		t = am
		u = O
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	t = am
	u = O
	goto d
bP:
	dD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dD {
		goto at
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dE
	if dE != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
at:
	gr = *(*int32)(unsafe.Add(a, uint32(A)+4))
	br = *(*int32)(unsafe.Add(a, uint32(gr)+112))
	O = m.T0[br].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if O != 0 {
		goto bT
	}
	dF = 0
bU:
	gs = Fn9225(m)
	a = m.M
	if gs != 0 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dF
	dG = m.G1
	if O != 0 {
		goto bW
	}
	dH = 27635
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dG + dH
	gt = m.G9
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = m.Env.PyErr_Format(m, gu, dG+53039, b+16)
	a = m.M
bV:
	bs = 0
	bt = O
	bu = 0
	goto as
bY:
	gw = m.T0[br].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	gx = Fn9226(m, gw, 2)
	a = m.M
	if gx == 0 {
		goto bS
	}
	bs = am
	bt = O
	bu = 0
	goto as
bT:
	am = m.T0[br].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if am != 0 {
		goto bY
	}
	dF = 1
	goto bU
bW:
	dH = 125320
	goto bX
a1:
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dP
	if dP != 0 {
		B = p
		C = l
		D = n
		E = q
		F = r
		goto c
	}
	bx = p
	by = l
	bz = n
	bA = o
	bB = q
	bC = r
	goto E
}
func Fn9787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var br, e5, b, Q, aO, bs, e6, e7, H, e8, bt, e9, bu, aP, bv, fa int32
	var bw, fb, bx, aQ, by, fc, bz, fd, bA, aR, bB, fe, bC, ff, bD, aS int32
	var bE, fg, bF, fh, bG, aT, bH, fi, bI, fj, bJ, aU, bK, fk, bL, fl int32
	var bM, aV, bN, fm, bO, fn, bP, aW, bQ, fo, bR, fp, bS, fq, c, fr int32
	var bT, fs, bU, ft, bV, fu, bW, fv, bX, fw, bY, fx, bZ, fy, b0, fz int32
	var h, ah, fA, fB, fC, b1, b2, ai, b3, b4, aj, b5, b6, ak, b7, b8 int32
	var al, b9, ca, am, cb, cc, an, cd, ce, ao, cf, cg, ap, ch, ci, cj int32
	var aq, ar, aX, aY, aZ, a0, as, a1, a2, ck, fD, a3, fE, R, cl, cm int32
	var fF, fG, fH, cn, g, co, fI, a4, fJ, S, cp, cq, fK, fL, fM, cr int32
	var d, fN, cs, fO, a5, fP, T, ct, cu, fQ, fR, fS, cv, j, fT, fU int32
	var a6, a7, cw, cx, cy, cz, I, U, cA, cB, cC, cD, cE, cF, cG, cH int32
	var cI, cJ, e, cK, fV, a8, fW, V, cL, cM, fX, fY, fZ, cN, k, f0 int32
	var cO, f1, cP, f2, f3, l, cQ, cR, cS, f4, f5, a9, ba, cT, cU, cV int32
	var cW, cX, t, J, cY, f6, u, cZ, i, c0, c1, c2, c3, c4, c5, c6 int32
	var c7, c8, f7, c9, f8, bb, f9, W, da, db, ga, gb, gc, dc, n, gd int32
	var dd, ge, de, gf, gg, o, df, at, dg, dh, gh, gi, bc, bd, di, dj int32
	var dk, dl, dm, K, X, dn, do, dp, dq, dr, ds, dt, du, dv, s, dw int32
	var gj, be, gk, Y, dx, dy, gl, gm, gn, dz, p, gp, dA, gq, dB, gr int32
	var gs, q, dC, dD, dE, gt, gu, bf, bg, dF, dG, dH, dI, dJ, L, dK int32
	var v, gv, w, dL, au, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, gw int32
	var dW, gx, bh, gy, Z, dX, dY, gz, gA, gB, dZ, r, gC, gD, bi, bj int32
	var d0, d1, d2, d3, d4, aa, N, d5, d6, d7, d8, d9, ea, eb, ec, ed int32
	var av, ee, f, ef, eg, eh, ei, ej, gE, gF, gG, gH, O, aw, ek, el int32
	var em, en, bk, bl, bm, bn, bo, bp, eo, ep, eq, er, bq, ab, ac, ad int32
	var ae, af, es, ax, ay, az, aA, aB, aC, aD, et, x, y, z, A, B int32
	var C, D, E, F, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF int32
	var eG, eH, eI, eJ, eK, eL, P, eM, G, aE, eN, eO, aF, eP, eQ, aG int32
	var eR, eS, aH, eT, eU, aI, eV, eW, aJ, eX, eY, aK, eZ, e0, aL, e1 int32
	var e2, aM, e3, e4, ag int32
	var aN, gI, gJ, gK, gL, gM int64
	_ = fC
	br = 0
	e5 = m.G0
	b = e5 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = br
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aN
	Q = m.G1
	gI = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[544])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[545])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[546])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[547])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gM
	if l3 == br {
		goto M
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aO <= -1 {
		goto a
	}
	if aO == 0 {
		goto M
	}
	if l2 != 0 {
		goto N
	}
	bs = 0
	e6 = m.G1
	e7 = Fn9762(m, l3, l1+l2<<2, b+32, b+80, bs, aO, e6+52267)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if e7 < bs {
		goto az
	}
	if H != 0 {
		aP = H
		goto aA
	}
	e8 = m.G5
	bt = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < bt {
		goto aB
	}
	e9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e9))) = bt + 1
aB:
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bu
	aP = bu
aA:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bv != 0 {
		aQ = bv
		goto aC
	}
	fa = m.G5
	bw = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < bw {
		goto aD
	}
	fb = m.G5
	*(*int32)(unsafe.Add(a, uint32(fb))) = bw + 1
aD:
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bx
	aQ = bx
aC:
	by = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if by != 0 {
		aR = by
		goto aE
	}
	fc = m.G5
	bz = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < bz {
		goto aF
	}
	fd = m.G5
	*(*int32)(unsafe.Add(a, uint32(fd))) = bz + 1
aF:
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bA
	aR = bA
aE:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bB != 0 {
		aS = bB
		goto aG
	}
	fe = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < bC {
		goto aH
	}
	ff = m.G5
	*(*int32)(unsafe.Add(a, uint32(ff))) = bC + 1
aH:
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bD
	aS = bD
aG:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bE != 0 {
		aT = bE
		goto aI
	}
	fg = m.G5
	bF = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < bF {
		goto aJ
	}
	fh = m.G5
	*(*int32)(unsafe.Add(a, uint32(fh))) = bF + 1
aJ:
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bG
	aT = bG
aI:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bH != 0 {
		aU = bH
		goto aK
	}
	fi = m.G5
	bI = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < bI {
		goto aL
	}
	fj = m.G5
	*(*int32)(unsafe.Add(a, uint32(fj))) = bI + 1
aL:
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bJ
	aU = bJ
aK:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bK != 0 {
		aV = bK
		goto aM
	}
	fk = m.G5
	bL = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < bL {
		goto aN
	}
	fl = m.G5
	*(*int32)(unsafe.Add(a, uint32(fl))) = bL + 1
aN:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bM
	aV = bM
aM:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bN != 0 {
		aW = bN
		goto aO
	}
	fm = m.G5
	bO = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < bO {
		goto aP
	}
	fn = m.G5
	*(*int32)(unsafe.Add(a, uint32(fn))) = bO + 1
aP:
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bP
	aW = bP
aO:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bQ != 0 {
		aq = bQ
		ar = aP
		aX = aQ
		aY = aR
		aZ = aS
		a0 = aT
		as = aU
		a1 = aV
		a2 = aW
		goto O
	}
	fo = m.G5
	bR = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < bR {
		goto aQ
	}
	fp = m.G5
	*(*int32)(unsafe.Add(a, uint32(fp))) = bR + 1
aQ:
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bS
	aq = bS
	ar = aP
	aX = aQ
	aY = aR
	aZ = aS
	a0 = aT
	as = aU
	a1 = aV
	a2 = aW
O:
	ck = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[548])))
	a3 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[549])))
	fE = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, fD, a3, fE)
	a = m.M
	if R == 0 {
		goto aR
	}
	cl = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cl {
		g = R
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cl + 1
	g = R
P:
	co = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[548])))
	a4 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[550])))
	fJ = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, fI, a4, fJ)
	a = m.M
	if S == 0 {
		goto aS
	}
	cp = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cp {
		d = S
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cp + 1
	d = S
Q:
	fN = m.G5
	if ar == fN {
		goto aT
	}
	cs = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[548])))
	a5 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[551])))
	fP = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, fO, a5, fP)
	a = m.M
	if T == 0 {
		goto aU
	}
	ct = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ct {
		j = T
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ct + 1
	j = T
R:
	fT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fU = m.G12
	if fT == fU {
		goto aV
	}
	I = 0
	U = j
	cA = b + 36
	cB = -2147483647
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I
	cC = Fn9643(m, U, cA, cB)
	a = m.M
	if I == 0 {
		goto e
	}
	cD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cD {
		goto e
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cE
	if cE != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
e:
	cF = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cF {
		goto S
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cG
	if cG != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
S:
	if cC == 0 {
		goto f
	}
	e = cC
T:
	cK = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[548])))
	a8 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[552])))
	fW = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, fV, a8, fW)
	a = m.M
	if V == 0 {
		goto aX
	}
	cL = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cL {
		k = V
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cL + 1
	k = V
U:
	f0 = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[553])))
	f1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(f1)+72))
	if cP == 0 {
		goto aY
	}
	f2 = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, k, cO)
	a = m.M
	l = f2
aZ:
	cQ = 1140
	if l != 0 {
		goto a0
	}
	ab = k
	ac = 0
	ad = cQ
	ae = d
	af = e
c:
	es = 0
	ax = ab
	ay = es
	az = ac
	aA = ad
	aB = ae
	aC = es
	aD = af
g:
	et = 0
	x = ax
	y = et
	z = ay
	A = az
	B = et
	C = aA
	D = aB
	E = aC
	F = aD
h:
	eu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eu {
		goto V
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ev
	if ev != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
V:
	if D == 0 {
		goto i
	}
	ew = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ew {
		goto i
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ex
	if ex != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	if F == 0 {
		goto j
	}
	ey = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ey {
		goto j
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ez
	if ez != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
j:
	if A == 0 {
		goto k
	}
	eA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eA {
		goto k
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eB
	if eB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	if x == 0 {
		goto l
	}
	eC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eC {
		goto l
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eD
	if eD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	if z == 0 {
		goto m
	}
	eE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eE {
		goto m
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eF
	if eF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	if E == 0 {
		goto n
	}
	eG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eG {
		goto n
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eH
	if eH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	if y == 0 {
		goto o
	}
	eI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eI {
		goto o
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eJ
	if eJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	if B == 0 {
		P = C
		goto b
	}
	eK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eK {
		P = C
		goto b
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eL
	if eL != 0 {
		P = C
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	P = C
b:
	eM = m.G1
	Fn9657(m, eM+52252, P, eM+2429)
	a = m.M
	G = 0
p:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aE == 0 {
		goto q
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eN {
		goto q
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eO
	if eO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
q:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aF == 0 {
		goto r
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eP {
		goto r
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eQ
	if eQ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
r:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aG == 0 {
		goto s
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eR {
		goto s
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eS
	if eS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
s:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aH == 0 {
		goto t
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eT {
		goto t
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eU
	if eU != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
t:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aI == 0 {
		goto u
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eV {
		goto u
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eW
	if eW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
u:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aJ == 0 {
		goto v
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eX {
		goto v
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eY
	if eY != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
v:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aK == 0 {
		goto w
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eZ {
		goto w
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = e0
	if e0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
w:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aL == 0 {
		goto x
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < e1 {
		goto x
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = e2
	if e2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
x:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aM == 0 {
		ag = G
		goto d
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < e3 {
		ag = G
		goto d
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = e4
	if e4 != 0 {
		ag = G
		goto d
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	ag = G
d:
	m.G0 = b + 128
	return ag
a:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ai == 0 {
		goto y
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < b3 {
		goto y
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = b4
	if b4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
y:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aj == 0 {
		goto z
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < b5 {
		goto z
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = b6
	if b6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
z:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ak == 0 {
		goto A
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < b7 {
		goto A
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = b8
	if b8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
A:
	al = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if al == 0 {
		goto B
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < b9 {
		goto B
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ca
	if ca != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
B:
	am = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if am == 0 {
		goto C
	}
	cb = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cb {
		goto C
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cc
	if cc != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
C:
	an = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if an == 0 {
		goto D
	}
	cd = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cd {
		goto D
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ce
	if ce != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
D:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ao == 0 {
		goto E
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cf {
		goto E
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cg
	if cg != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
E:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ap == 0 {
		goto F
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ch {
		goto F
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ci
	if ci != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
F:
	cj = m.G1
	Fn9657(m, cj+52252, 1053, cj+2429)
	a = m.M
	ag = 0
	goto d
az:
	if H == 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b1 {
		goto a
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b2
	if b2 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto a
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ah + 52267
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah + 27635
	fA = m.G15
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = m.Env.PyErr_Format(m, fB, ah+124861, b)
	a = m.M
	goto a
M:
	if l2 != 0 {
		goto N
	}
	fq = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(fq)))
	if c < 1073741824 {
		goto a1
	}
	fr = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fr
a2:
	fs = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fs
a3:
	ft = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ft
a4:
	fu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fu
a5:
	fv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fv
a6:
	fw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fw
a7:
	fx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fx
a8:
	fy = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fy
W:
	h = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	aq = h
	ar = h
	aX = h
	aY = h
	aZ = h
	a0 = h
	as = h
	a1 = h
	a2 = h
	goto O
a9:
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b0
	if 1073741815 < c {
		goto W
	}
	fz = m.G5
	*(*int32)(unsafe.Add(a, uint32(fz))) = c + 9
	goto W
ba:
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bZ))) = c + 7
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bZ
	if c != 1073741817 {
		goto a9
	}
	goto a8
bb:
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = c + 6
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bY
	if c < 1073741818 {
		goto ba
	}
	goto a7
bc:
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = c + 5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bX
	if c != 1073741819 {
		goto bb
	}
	goto a6
bd:
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = c + 4
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bW
	if c < 1073741820 {
		goto bc
	}
	goto a5
be:
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = c + 3
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bV
	if c != 1073741821 {
		goto bd
	}
	goto a4
bf:
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(bU))) = c + 2
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bU
	if c < 1073741822 {
		goto be
	}
	goto a3
a1:
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bT
	if c != 1073741823 {
		goto bf
	}
	goto a2
aR:
	cm = m.Env.PyErr_Occurred(m)
	a = m.M
	if cm == 0 {
		goto X
	}
	fF = m.G22
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_GivenExceptionMatches(m, cm, fG)
	a = m.M
	if fH != 0 {
		goto bg
	}
	P = 1137
	goto b
X:
	cn = Fn9660(m, a3)
	a = m.M
	if cn != 0 {
		g = cn
		goto P
	}
	P = 1137
	goto b
bg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
Y:
	bq = 0
	ab = bq
	ac = bq
	ad = eq
	ae = er
	af = bq
	goto c
Z:
	eq = 1138
	er = 0
	goto Y
aS:
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto bh
	}
	fK = m.G22
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_GivenExceptionMatches(m, cq, fL)
	a = m.M
	if fM == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bh:
	cr = Fn9660(m, a4)
	a = m.M
	if cr == 0 {
		goto Z
	}
	d = cr
	goto Q
f:
	eq = 1139
	er = d
	goto Y
aT:
	cH = m.G5
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < cI {
		e = cH
		goto T
	}
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cI + 1
	e = cJ
	goto T
aU:
	cu = m.Env.PyErr_Occurred(m)
	a = m.M
	if cu == 0 {
		goto bi
	}
	fQ = m.G22
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = m.Env.PyErr_GivenExceptionMatches(m, cu, fR)
	a = m.M
	if fS == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bi:
	cv = Fn9660(m, a5)
	a = m.M
	if cv == 0 {
		goto f
	}
	j = cv
	goto R
aV:
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cw {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = cw + 1
bj:
	cx = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cx {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cx + 1
bk:
	cy = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cy {
		goto aa
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cz
	if cz != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aa:
	I = a7
	U = a6
	cA = b + 32
	cB = 2
	goto aW
ab:
	ep = 0
	ab = ep
	ac = ep
	ad = 1140
	ae = d
	af = e
	goto c
aX:
	cM = m.Env.PyErr_Occurred(m)
	a = m.M
	if cM == 0 {
		goto bl
	}
	fX = m.G22
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = m.Env.PyErr_GivenExceptionMatches(m, cM, fY)
	a = m.M
	if fZ == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bl:
	cN = Fn9660(m, a8)
	a = m.M
	if cN == 0 {
		goto ab
	}
	k = cN
	goto U
aY:
	f3 = m.Env.PyObject_GetAttr(m, k, cO)
	a = m.M
	l = f3
	goto aZ
a0:
	cR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cR {
		goto ac
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cS
	if cS != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ac:
	f4 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f5 = m.G12
	if f4 == f5 {
		goto bm
	}
	cX = b + 32 | 4
	t = 0
	J = l
	cY = -2147483648
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	f6 = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[554])))
	if u == 0 {
		c7 = t
		c8 = J
		goto bo
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cZ {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cZ + 1
bp:
	i = m.Env.PyObject_Vectorcall(m, J, cX, cY, u)
	a = m.M
	if t == 0 {
		goto G
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c0 {
		goto G
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c1
	if c1 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
G:
	c2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c2 {
		goto ad
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c3
	if c3 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ad:
	c4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c4 {
		goto ae
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c5
	if c5 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ae:
	if i != 0 {
		goto bq
	}
	c6 = 0
	c7 = c6
	c8 = c6
bo:
	bk = c7
	bl = 0
	bm = cQ
	bn = d
	bo = c8
	bp = e
af:
	ax = 0
	ay = bk
	az = bl
	aA = bm
	aB = bn
	aC = bo
	aD = bp
	goto g
bm:
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cT {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cT + 1
br:
	cU = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cU {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cU + 1
bs:
	cV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cV {
		goto ag
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cW
	if cW != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ag:
	cX = b + 32
	t = ba
	J = a9
	cY = 1
	goto bn
ah:
	ab = 0
	ac = i
	ad = 1141
	ae = d
	af = e
	goto c
ai:
	eo = 0
	ax = eo
	ay = eo
	az = i
	aA = 1142
	aB = d
	aC = s
	aD = e
	goto g
bq:
	f7 = m.G5
	if as == f7 {
		goto bt
	}
	c9 = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[548])))
	bb = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[552])))
	f9 = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, f8, bb, f9)
	a = m.M
	if W == 0 {
		goto bu
	}
	da = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < da {
		n = W
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = da + 1
	n = W
aj:
	gd = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[555])))
	ge = *(*int32)(unsafe.Add(a, uint32(n)+4))
	de = *(*int32)(unsafe.Add(a, uint32(ge)+72))
	if de == 0 {
		goto bv
	}
	gf = m.T0[de].(func(*base.Module, int32, int32) int32)(m, n, dd)
	a = m.M
	o = gf
bw:
	df = 1141
	if o != 0 {
		goto bx
	}
	at = 0
	x = at
	y = n
	z = at
	A = i
	B = at
	C = df
	D = d
	E = at
	F = e
	goto h
H:
	dw = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[548])))
	be = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[556])))
	gk = *(*int32)(unsafe.Add(a, uint32(be)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, gj, be, gk)
	a = m.M
	if Y == 0 {
		goto by
	}
	dx = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dx {
		p = Y
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = dx + 1
	p = Y
ak:
	gp = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[557])))
	gq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(gq)+72))
	if dB == 0 {
		goto bz
	}
	gr = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, p, dA)
	a = m.M
	q = gr
bA:
	dC = 1142
	if q == 0 {
		bk = p
		bl = i
		bm = dC
		bn = d
		bo = s
		bp = e
		goto af
	}
	dD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dD {
		goto al
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dE
	if dE != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
al:
	gt = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gu = m.G12
	if gt == gu {
		goto bB
	}
	dJ = b + 36
	L = q
	dK = -2147483648
	v = 0
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	gv = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[558])))
	if w == 0 {
		dT = L
		dU = v
		goto bD
	}
	dL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dL {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = dL + 1
bE:
	au = m.Env.PyObject_Vectorcall(m, L, dJ, dK, w)
	a = m.M
	if v == 0 {
		goto I
	}
	dM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dM {
		goto I
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dN
	if dN != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
I:
	dO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dO {
		goto am
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dP
	if dP != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
am:
	dQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dQ {
		goto an
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dR
	if dR != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
an:
	if au != 0 {
		goto bF
	}
	dS = 0
	dT = dS
	dU = dS
bD:
	dV = 0
	x = dV
	y = dT
	z = dV
	A = i
	B = dU
	C = dC
	D = d
	E = s
	F = e
	goto h
bt:
	dt = m.G5
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < du {
		s = dt
		goto H
	}
	dv = m.G5
	*(*int32)(unsafe.Add(a, uint32(dv))) = du + 1
	s = dv
	goto H
bu:
	db = m.Env.PyErr_Occurred(m)
	a = m.M
	if db == 0 {
		goto bG
	}
	ga = m.G22
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = m.Env.PyErr_GivenExceptionMatches(m, db, gb)
	a = m.M
	if gc == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bG:
	dc = Fn9660(m, bb)
	a = m.M
	if dc == 0 {
		goto ah
	}
	n = dc
	goto aj
bv:
	gg = m.Env.PyObject_GetAttr(m, n, dd)
	a = m.M
	o = gg
	goto bw
bx:
	dg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dg {
		goto ao
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dh
	if dh != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ao:
	gh = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gi = m.G12
	if gh == gi {
		goto bH
	}
	dm = b + 36
	K = 0
	X = o
	dn = -2147483647
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K
	do = Fn9643(m, X, dm, dn)
	a = m.M
	if K == 0 {
		goto J
	}
	dp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dp {
		goto J
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dq
	if dq != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
J:
	dr = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dr {
		goto ap
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ds
	if ds != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ap:
	if do != 0 {
		s = do
		goto H
	}
	ab = 0
	ac = i
	ad = df
	ae = d
	af = e
	goto c
bH:
	bc = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(o)+12))
	di = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < di {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = di + 1
bJ:
	dj = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < dj {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = dj + 1
bK:
	dk = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dk {
		goto aq
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dl
	if dl != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aq:
	dm = b + 32
	K = bd
	X = bc
	dn = 2
	goto bI
by:
	dy = m.Env.PyErr_Occurred(m)
	a = m.M
	if dy == 0 {
		goto bL
	}
	gl = m.G22
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = m.Env.PyErr_GivenExceptionMatches(m, dy, gm)
	a = m.M
	if gn == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bL:
	dz = Fn9660(m, be)
	a = m.M
	if dz == 0 {
		goto ai
	}
	p = dz
	goto ak
bz:
	gs = m.Env.PyObject_GetAttr(m, p, dA)
	a = m.M
	q = gs
	goto bA
bB:
	bf = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dF = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < dF {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = dF + 1
bM:
	dG = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < dG {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = dG + 1
bN:
	dH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dH {
		goto ar
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dI
	if dI != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ar:
	dJ = b + 32
	L = bf
	dK = 1
	v = bg
	goto bC
bF:
	gw = m.G5
	if aq == gw {
		goto bO
	}
	dW = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[548])))
	bh = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[559])))
	gy = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, gx, bh, gy)
	a = m.M
	if Z == 0 {
		goto bP
	}
	dX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dX {
		r = Z
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = dX + 1
	r = Z
as:
	gC = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gD = m.G12
	if gC == gD {
		goto bQ
	}
	d4 = b + 36
	aa = r
	N = 0
	d5 = -2147483647
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N
	d6 = Fn9643(m, aa, d4, d5)
	a = m.M
	if N == 0 {
		goto K
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d7 {
		goto K
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d8
	if d8 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
K:
	d9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d9 {
		goto at
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ea
	if ea != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
at:
	if d6 == 0 {
		goto L
	}
	av = d6
au:
	ee = 1137
	f = m.Env.PyTuple_New(m, int32(6))
	a = m.M
	if f != 0 {
		goto bS
	}
	ef = 0
	x = au
	y = av
	z = ef
	A = i
	B = ef
	C = ee
	D = d
	E = s
	F = e
	goto h
L:
	ax = au
	ay = 0
	az = i
	aA = 1143
	aB = d
	aC = s
	aD = e
	goto g
bO:
	eb = m.G5
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < ec {
		av = eb
		goto au
	}
	ed = m.G5
	*(*int32)(unsafe.Add(a, uint32(ed))) = ec + 1
	av = ed
	goto au
bP:
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY == 0 {
		goto bT
	}
	gz = m.G22
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = m.Env.PyErr_GivenExceptionMatches(m, dY, gA)
	a = m.M
	if gB == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bT:
	dZ = Fn9660(m, bh)
	a = m.M
	if dZ == 0 {
		goto L
	}
	r = dZ
	goto as
bQ:
	bi = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(r)+12))
	d0 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < d0 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = d0 + 1
bU:
	d1 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < d1 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = d1 + 1
bV:
	d2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d2 {
		goto av
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d3
	if d3 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
av:
	d4 = b + 32
	aa = bi
	N = bj
	d5 = 2
	goto bR
bS:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = av
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = au
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = d
	eg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+52))
	ei = *(*int32)(unsafe.Add(a, uint32(eg)+56))
	if ei == 0 {
		goto aw
	}
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	if ej == 0 {
		goto aw
	}
	gE = m.T0[ej].(func(*base.Module, int32, int32) int32)(m, g, f)
	a = m.M
	O = gE
ax:
	if O != 0 {
		goto bW
	}
	aw = 0
	bk = f
	bl = aw
	bm = ee
	bn = aw
	bo = aw
	bp = aw
	goto af
aw:
	if eh == 0 {
		goto bX
	}
	gF = *(*int32)(unsafe.Add(a, uint32(eh)+12))
	if gF != 0 {
		gG = Fn9665(m, g, f)
		a = m.M
		O = gG
		goto ax
	}
bX:
	gH = Fn9666(m, g, f)
	a = m.M
	O = gH
	goto ax
bW:
	ek = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ek {
		goto ay
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = el
	if el != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ay:
	em = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < em {
		G = O
		goto p
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = en
	if en != 0 {
		G = O
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	G = O
	goto p
}
func Fn11709(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, ds, c, y, V, dt, W, ap, X, du, dv, aq, dw, ar, dx, as int32
	var L, at, dy, au, dz, av, Y, aw, N, ax, Z, ay, dA, az, dB, aA int32
	var aa, aB, dC, aC, dD, aD, z, aE, dE, aF, dF, aG, h, dG, A, B int32
	var i, ab, ac, dH, dI, dJ, dK, O, dL, dM, dN, dO, aH, b, dP, aI int32
	var dQ, dR, aJ, aK, dS, dT, dU, j, aL, dV, aM, dW, aN, dX, dY, aO int32
	var aP, aQ, dZ, aR, aS, aT, ad, p, d0, aU, d1, aV, d2, d3, aW, aX int32
	var aY, d4, aZ, d5, a0, d6, d7, a1, a2, d8, ae, d9, F, a3, a4, ea int32
	var eb, ec, a5, P, ed, ee, ef, k, eg, eh, af, ag, a6, a7, a8, a9 int32
	var C, ba, G, bb, bc, v, bd, be, bf, bg, ei, bh, ej, bi, ek, el int32
	var bj, bk, bl, em, bm, en, bn, eo, ep, bo, eq, er, es, et, bp, bq int32
	var br, l, H, e, eu, bs, ev, bt, ew, ex, bu, bv, bw, ey, bx, ez int32
	var by, eA, eB, bz, eC, bA, eD, bB, eE, eF, bC, eG, bD, eH, bE, eI int32
	var eJ, bF, eK, bG, eL, bH, eM, eN, bI, eO, bJ, eP, bK, eQ, eR, bL int32
	var eS, eT, eU, eV, bM, bN, bO, bP, eW, eX, q, eY, eZ, ah, ai, bQ int32
	var bR, bS, bT, I, aj, bU, bV, n, bW, bX, J, f, e0, bY, e1, bZ int32
	var e2, e3, b0, b1, b2, e4, b3, e5, b4, e6, e7, o, e8, b5, e9, b6 int32
	var fa, fb, r, b7, b8, fc, b9, fd, ca, fe, ff, cb, cc, cd, fg, ce int32
	var fh, cf, fi, fj, s, fk, cg, fl, ch, fm, fn, ci, cj, ck, fo, cl int32
	var fp, cm, fq, fr, fs, ft, cn, fu, co, fv, cp, fw, fx, fy, fz, cq int32
	var fA, cr, fB, cs, fC, fD, fE, fF, ct, fG, cu, fH, cv, fI, fJ, fK int32
	var fL, cw, fM, cx, fN, cy, fO, fP, fQ, fR, cz, w, fS, cA, fT, cB int32
	var fU, fV, cC, cD, cE, fW, cF, fX, cG, fY, fZ, f0, f1, cH, f2, cI int32
	var f3, cJ, f4, f5, f6, f7, cK, f8, cL, f9, cM, ga, gb, gc, gd, cN int32
	var ge, gf, x, gg, cO, gh, cP, gi, gj, cQ, cR, cS, gk, cT, gl, cU int32
	var gm, gn, g, cV, cW, gp, gq, Q, cX, ak, cY, cZ, c0, c1, c2, c3 int32
	var c4, gr, gs, R, c5, c6, c7, c8, c9, da, db, D, E, dc, dd, t int32
	var u, de, df, dg, dh, d, di, al, am, S, dj, dk, dl, T, dm, gt int32
	var gu, gv, gw, gx, an, U, dn, do, dp, dq, dr int32
	var K, gy, gz, gA, gB, gC, gD int64
	_, _, _, _ = dK, dN, ef, gx
	ao = 0
	ds = m.G0
	c = ds - 192
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = ao
	K = 0
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = K
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = K
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = K
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = K
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = K
	y = m.G1
	gy = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[560])))
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[561])))
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[562])))
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[563])))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[564])))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[565])))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = gD
	if l3 == ao {
		goto n
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto c
	}
	if V == 0 {
		goto n
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch l2 {
	case 0:
		goto o
	case 1:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(c+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = O + 94045
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = O + 4681
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = O + 125320
	dL = m.G15
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_Format(m, dM, O+124861, c+16)
	a = m.M
c:
	an = 0
O:
	U = *(*int32)(unsafe.Add(a, uint32(c+144+an)))
	if U == 0 {
		goto g
	}
	dn = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dn {
		goto g
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = do
	if do != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
g:
	dp = an + 4
	if dp != 44 {
		an = dp
		goto O
	}
	dq = m.G1
	Fn11546(m, dq+93651, 393, dq+2541)
	a = m.M
	dr = 0
P:
	m.G0 = c + 192
	return dr
f:
	dm = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(T)))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = dm + 94045
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = gu
	gv = m.G15
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = m.Env.PyErr_Format(m, gw, dm+109862, c+80)
	a = m.M
	goto c
h:
	am = 0
Q:
	S = *(*int32)(unsafe.Add(a, uint32(c+144+am)))
	if S == 0 {
		goto i
	}
	dj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dj {
		goto i
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dk
	if dk != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
i:
	dl = am + 4
	if dl != 44 {
		am = dl
		goto Q
	}
	dr = al
	goto P
a:
	di = m.G1
	Fn11546(m, di+93651, d, di+2541)
	a = m.M
	al = aK
	goto h
p:
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
	d = dg
	goto a
b:
	de = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < de {
		d = t
		goto a
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = df
	if df != 0 {
		d = t
		goto a
	}
	dg = t
	dh = u
	goto p
j:
	eg = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eh = m.G12
	if eg == eh {
		goto R
	}
	C = 0
	ba = c + 100
	G = k
	bb = -2147483647
S:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = C
	bc = 0
	v = Fn11533(m, G, ba, bb, bc)
	a = m.M
	if C == bc {
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bd {
		goto k
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = be
	if be != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	bf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bf {
		goto q
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bg
	if bg != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
q:
	if v != 0 {
		goto T
	}
	d = 411
	goto a
U:
	*(*int32)(unsafe.Add(a, uint32(c+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = P + 94045
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = P + 4681
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = P + 125320
	ed = m.G15
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_Format(m, ee, P+124861, c+48)
	a = m.M
	goto c
V:
	dO = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[566])))
	b = *(*int32)(unsafe.Add(a, uint32(c)+144))
	dP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(dP)+76))
	if aI == 0 {
		goto W
	}
	dQ = m.T0[aI].(func(*base.Module, int32, int32, int32) int32)(m, b, aH, A)
	a = m.M
	aJ = dQ
X:
	aK = 0
	if aK <= aJ {
		goto Y
	}
	d = 407
	goto a
n:
	if l2 != 1 {
		goto N
	}
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 94045
	dH = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[566])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dH
	dI = m.G15
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_Format(m, dJ, ac+109862, c)
	a = m.M
	goto c
o:
	X = 0
	du = m.G1
	dv = Fn11665(m, l3, l1+l2<<2, c+96, X, c+144, l2, V, du+94045, X)
	a = m.M
	if dv < X {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+164))
	if aq != 0 {
		L = aq
		goto Z
	}
	dw = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < ar {
		goto aa
	}
	dx = m.G5
	*(*int32)(unsafe.Add(a, uint32(dx))) = ar + 1
aa:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = as
	L = as
Z:
	at = *(*int32)(unsafe.Add(a, uint32(c)+168))
	if at != 0 {
		Y = at
		goto ab
	}
	dy = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < au {
		goto ac
	}
	dz = m.G5
	*(*int32)(unsafe.Add(a, uint32(dz))) = au + 1
ac:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = av
	Y = av
ab:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if aw != 0 {
		Z = aw
		goto ad
	}
	N = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ax {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ax + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = N
	Z = N
ad:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if ay != 0 {
		aa = ay
		goto af
	}
	dA = m.G17
	az = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < az {
		goto ag
	}
	dB = m.G17
	*(*int32)(unsafe.Add(a, uint32(dB))) = az + 1
ag:
	aA = m.G17
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = aA
	aa = aA
af:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if aB != 0 {
		z = aB
		goto ah
	}
	dC = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < aC {
		goto ai
	}
	dD = m.G5
	*(*int32)(unsafe.Add(a, uint32(dD))) = aC + 1
ai:
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = aD
	z = aD
ah:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if aE != 0 {
		h = aE
		goto aj
	}
	dE = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < aF {
		goto ak
	}
	dF = m.G5
	*(*int32)(unsafe.Add(a, uint32(dF))) = aF + 1
ak:
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = aG
	h = aG
aj:
	if l2 != 0 {
		goto al
	}
	dG = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if dG == 0 {
		goto U
	}
al:
	A = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if A != 0 {
		goto am
	}
	T = c + 96 | 4
	goto f
M:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ap {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ap + 1
an:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = W
	goto o
am:
	B = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if B == 0 {
		T = c + 96 | 8
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if i == 0 {
		T = c + 96 | 12
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if ab != 0 {
		goto V
	}
	T = c + 112
	goto f
W:
	dR = m.Env.PyObject_SetAttr(m, b, aH, A)
	a = m.M
	aJ = dR
	goto X
Y:
	dS = m.G5
	dT = m.G18
	dU = m.G17
	if z == dS {
		goto ao
	}
	j = dT
ap:
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aL {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aL + 1
aq:
	dV = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[567])))
	dW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(dW)+76))
	if aN == 0 {
		goto ar
	}
	dX = m.T0[aN].(func(*base.Module, int32, int32, int32) int32)(m, b, aM, j)
	a = m.M
	aO = dX
as:
	if 0 <= aO {
		goto at
	}
	t = 408
	u = j
	goto b
ao:
	j = dU
	goto ap
ar:
	dY = m.Env.PyObject_SetAttr(m, b, aM, j)
	a = m.M
	aO = dY
	goto as
at:
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aP {
		goto r
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ
	if aQ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	dZ = m.G5
	if z == dZ {
		goto au
	}
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if aR < 1073741824 {
		aT = aR
		ad = z
		goto s
	}
	p = z
t:
	d0 = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[568])))
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(d1)+76))
	if aV == 0 {
		goto av
	}
	d2 = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, b, aU, p)
	a = m.M
	aW = d2
aw:
	if 0 <= aW {
		goto ax
	}
	t = 409
	u = p
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(ad))) = aT + 1
	p = ad
	goto t
au:
	aS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aS {
		p = A
		goto t
	}
	aT = aS
	ad = A
	goto s
av:
	d3 = m.Env.PyObject_SetAttr(m, b, aU, p)
	a = m.M
	aW = d3
	goto aw
ax:
	aX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aX {
		goto u
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aY
	if aY != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	d4 = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[569])))
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(d5)+76))
	if a0 == 0 {
		goto ay
	}
	d6 = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, b, aZ, B)
	a = m.M
	a1 = d6
az:
	if 0 <= a1 {
		goto aA
	}
	d = 410
	goto a
ay:
	d7 = m.Env.PyObject_SetAttr(m, b, aZ, B)
	a = m.M
	a1 = d7
	goto az
aA:
	a2 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[570])))
	ae = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[571])))
	d9 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, d8, ae, d9)
	a = m.M
	if F == 0 {
		goto aB
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a3 {
		k = F
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a3 + 1
	k = F
	goto j
aB:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto v
	}
	ea = m.G22
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_GivenExceptionMatches(m, a4, eb)
	a = m.M
	if ec != 0 {
		goto aC
	}
	d = 411
	goto a
v:
	a5 = Fn11549(m, ae)
	a = m.M
	if a5 != 0 {
		k = a5
		goto j
	}
	d = 411
	goto a
aC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
R:
	af = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < a6 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = a6 + 1
aD:
	a7 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a7 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a7 + 1
aE:
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a8 {
		goto w
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a9
	if a9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	C = ag
	ba = c + 96
	G = af
	bb = 2
	goto S
T:
	ei = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[572])))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(ej)+76))
	if bi == 0 {
		goto aF
	}
	ek = m.T0[bi].(func(*base.Module, int32, int32, int32) int32)(m, b, bh, v)
	a = m.M
	bj = ek
aG:
	if 0 <= bj {
		goto aH
	}
	t = 411
	u = v
	goto b
aF:
	el = m.Env.PyObject_SetAttr(m, b, bh, v)
	a = m.M
	bj = el
	goto aG
aH:
	bk = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bk {
		goto x
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bl
	if bl != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
x:
	em = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[573])))
	en = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(en)+76))
	if bn == 0 {
		goto aI
	}
	eo = m.T0[bn].(func(*base.Module, int32, int32, int32) int32)(m, b, bm, B)
	a = m.M
	bo = eo
aJ:
	if 0 <= bo {
		goto aK
	}
	d = 412
	goto a
aI:
	ep = m.Env.PyObject_SetAttr(m, b, bm, B)
	a = m.M
	bo = ep
	goto aJ
aK:
	eq = m.G18
	if i == eq {
		goto y
	}
	er = m.G17
	if i == er {
		goto y
	}
	es = m.G5
	if i != es {
		goto aL
	}
y:
	et = m.G18
	bq = base.B2i32(i == et)
aM:
	if bq == 0 {
		goto aN
	}
	br = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < br {
		e = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = br + 1
	e = i
d:
	eu = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[574])))
	ev = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(ev)+76))
	if bt == 0 {
		goto aO
	}
	ew = m.T0[bt].(func(*base.Module, int32, int32, int32) int32)(m, b, bs, e)
	a = m.M
	bu = ew
aP:
	if 0 <= bu {
		goto aQ
	}
	t = 413
	u = e
	goto b
aL:
	bp = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= bp {
		bq = bp
		goto aM
	}
	d = 413
	goto a
aN:
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		d = 413
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < H {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = H + 1
	if H == 1073741823 {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = H
	if H != 0 {
		e = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = l
	goto d
aO:
	ex = m.Env.PyObject_SetAttr(m, b, bs, e)
	a = m.M
	bu = ex
	goto aP
aQ:
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bv {
		goto z
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bw
	if bw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	ey = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[575])))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+4))
	by = *(*int32)(unsafe.Add(a, uint32(ez)+76))
	if by == 0 {
		goto aR
	}
	eA = m.T0[by].(func(*base.Module, int32, int32, int32) int32)(m, b, bx, L)
	a = m.M
	bz = eA
aS:
	if 0 <= bz {
		goto aT
	}
	d = 414
	goto a
aR:
	eB = m.Env.PyObject_SetAttr(m, b, bx, L)
	a = m.M
	bz = eB
	goto aS
aT:
	eC = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[576])))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(eD)+76))
	if bB == 0 {
		goto aU
	}
	eE = m.T0[bB].(func(*base.Module, int32, int32, int32) int32)(m, b, bA, Y)
	a = m.M
	bC = eE
aV:
	if 0 <= bC {
		goto aW
	}
	d = 415
	goto a
aU:
	eF = m.Env.PyObject_SetAttr(m, b, bA, Y)
	a = m.M
	bC = eF
	goto aV
aW:
	eG = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[577])))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(eH)+76))
	if bE == 0 {
		goto aX
	}
	eI = m.T0[bE].(func(*base.Module, int32, int32, int32) int32)(m, b, bD, Z)
	a = m.M
	bF = eI
aY:
	if 0 <= bF {
		goto aZ
	}
	d = 416
	goto a
aX:
	eJ = m.Env.PyObject_SetAttr(m, b, bD, Z)
	a = m.M
	bF = eJ
	goto aY
aZ:
	eK = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[578])))
	eL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(eL)+76))
	if bH == 0 {
		goto a0
	}
	eM = m.T0[bH].(func(*base.Module, int32, int32, int32) int32)(m, b, bG, aa)
	a = m.M
	bI = eM
a1:
	if 0 <= bI {
		goto a2
	}
	d = 417
	goto a
a0:
	eN = m.Env.PyObject_SetAttr(m, b, bG, aa)
	a = m.M
	bI = eN
	goto a1
a2:
	eO = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[579])))
	eP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(eP)+76))
	if bK == 0 {
		goto a3
	}
	eQ = m.T0[bK].(func(*base.Module, int32, int32, int32) int32)(m, b, bJ, ab)
	a = m.M
	bL = eQ
a4:
	if 0 <= bL {
		goto a5
	}
	d = 418
	goto a
a3:
	eR = m.Env.PyObject_SetAttr(m, b, bJ, ab)
	a = m.M
	bL = eR
	goto a4
a5:
	eS = m.G18
	if h == eS {
		goto A
	}
	eT = m.G17
	if h == eT {
		goto A
	}
	eU = m.G5
	if h != eU {
		goto a6
	}
A:
	eV = m.G18
	bN = base.B2i32(h == eV)
a7:
	if bN == 0 {
		goto a8
	}
	bO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bO {
		f = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bO + 1
	f = h
e:
	e0 = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[580])))
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(e1)+76))
	if bZ == 0 {
		goto a9
	}
	e2 = m.T0[bZ].(func(*base.Module, int32, int32, int32) int32)(m, b, bY, f)
	a = m.M
	b0 = e2
ba:
	if 0 <= b0 {
		goto bb
	}
	t = 419
	u = f
	goto b
a6:
	bM = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= bM {
		bN = bM
		goto a7
	}
	d = 419
	goto a
a8:
	bP = 419
	eW = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[581])))
	q = Fn11532(m, eX)
	a = m.M
	if q == 0 {
		d = bP
		goto a
	}
	eY = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eZ = m.G12
	if eY == eZ {
		goto bc
	}
	I = q
	aj = 0
	bU = c + 100
	bV = -2147483647
bd:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = aj
	n = Fn11533(m, I, bU, bV, 0)
	a = m.M
	Fn11515(m, aj)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bW {
		goto B
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bX
	if bX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
B:
	if n == 0 {
		d = bP
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < J {
		f = n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = J + 1
	if J == 1073741823 {
		f = n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = J
	if J != 0 {
		f = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	f = n
	goto e
bc:
	ah = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bQ {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bQ + 1
be:
	bR = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bR {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bR + 1
bf:
	bS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bS {
		goto C
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bT
	if bT != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	I = ah
	aj = ai
	bU = c + 96
	bV = 2
	goto bd
a9:
	e3 = m.Env.PyObject_SetAttr(m, b, bY, f)
	a = m.M
	b0 = e3
	goto ba
bb:
	b1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b1 {
		goto D
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b2
	if b2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	e4 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[580])))
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(e5)+72))
	if b4 == 0 {
		goto bg
	}
	e6 = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, b, b3)
	a = m.M
	o = e6
bh:
	if o != 0 {
		goto bi
	}
	d = 420
	goto a
bg:
	e7 = m.Env.PyObject_GetAttr(m, b, b3)
	a = m.M
	o = e7
	goto bh
bi:
	e8 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[582])))
	e9 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(e9)+72))
	if b6 == 0 {
		goto bj
	}
	fa = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, o, b5)
	a = m.M
	r = fa
bk:
	if r != 0 {
		goto bl
	}
	t = 420
	u = o
	goto b
bj:
	fb = m.Env.PyObject_GetAttr(m, o, b5)
	a = m.M
	r = fb
	goto bk
bl:
	b7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b7 {
		goto E
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b8
	if b8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
E:
	fc = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[583])))
	fd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(fd)+76))
	if ca == 0 {
		goto bm
	}
	fe = m.T0[ca].(func(*base.Module, int32, int32, int32) int32)(m, b, b9, r)
	a = m.M
	cb = fe
bn:
	if 0 <= cb {
		goto bo
	}
	D = 420
	E = r
l:
	dc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dc {
		d = D
		goto a
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dd
	if dd != 0 {
		d = D
		goto a
	}
	dg = D
	dh = E
	goto p
bm:
	ff = m.Env.PyObject_SetAttr(m, b, b9, r)
	a = m.M
	cb = ff
	goto bn
bo:
	cc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cc {
		goto F
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cd
	if cd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
F:
	fg = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[583])))
	fh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(fh)+72))
	if cf == 0 {
		goto bp
	}
	fi = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, b, ce)
	a = m.M
	s = fi
bq:
	if s != 0 {
		goto br
	}
	d = 421
	goto a
bp:
	fj = m.Env.PyObject_GetAttr(m, b, ce)
	a = m.M
	s = fj
	goto bq
br:
	fk = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[584])))
	fl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(fl)+76))
	if ch == 0 {
		goto bs
	}
	fm = m.T0[ch].(func(*base.Module, int32, int32, int32) int32)(m, b, cg, s)
	a = m.M
	ci = fm
bt:
	if 0 <= ci {
		goto bu
	}
	D = 421
	E = s
	goto l
bs:
	fn = m.Env.PyObject_SetAttr(m, b, cg, s)
	a = m.M
	ci = fn
	goto bt
bu:
	cj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cj {
		goto G
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ck
	if ck != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
G:
	fo = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[585])))
	fp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(fp)+76))
	if cm == 0 {
		goto bv
	}
	fq = m.G17
	fr = m.T0[cm].(func(*base.Module, int32, int32, int32) int32)(m, b, cl, fq)
	a = m.M
	cn = fr
bw:
	if 0 <= cn {
		goto bx
	}
	d = 423
	goto a
bv:
	fs = m.G17
	ft = m.Env.PyObject_SetAttr(m, b, cl, fs)
	a = m.M
	cn = ft
	goto bw
bx:
	fu = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[586])))
	fv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(fv)+76))
	if cp == 0 {
		goto by
	}
	fw = m.G17
	fx = m.T0[cp].(func(*base.Module, int32, int32, int32) int32)(m, b, co, fw)
	a = m.M
	cq = fx
bz:
	if 0 <= cq {
		goto bA
	}
	d = 424
	goto a
by:
	fy = m.G17
	fz = m.Env.PyObject_SetAttr(m, b, co, fy)
	a = m.M
	cq = fz
	goto bz
bA:
	fA = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[587])))
	fB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(fB)+76))
	if cs == 0 {
		goto bB
	}
	fC = m.G5
	fD = m.T0[cs].(func(*base.Module, int32, int32, int32) int32)(m, b, cr, fC)
	a = m.M
	ct = fD
bC:
	if 0 <= ct {
		goto bD
	}
	d = 425
	goto a
bB:
	fE = m.G5
	fF = m.Env.PyObject_SetAttr(m, b, cr, fE)
	a = m.M
	ct = fF
	goto bC
bD:
	fG = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[588])))
	fH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(fH)+76))
	if cv == 0 {
		goto bE
	}
	fI = m.G5
	fJ = m.T0[cv].(func(*base.Module, int32, int32, int32) int32)(m, b, cu, fI)
	a = m.M
	cw = fJ
bF:
	if 0 <= cw {
		goto bG
	}
	d = 426
	goto a
bE:
	fK = m.G5
	fL = m.Env.PyObject_SetAttr(m, b, cu, fK)
	a = m.M
	cw = fL
	goto bF
bG:
	fM = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[589])))
	fN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(fN)+76))
	if cy == 0 {
		goto bH
	}
	fO = m.G5
	fP = m.T0[cy].(func(*base.Module, int32, int32, int32) int32)(m, b, cx, fO)
	a = m.M
	cz = fP
bI:
	if 0 <= cz {
		goto bJ
	}
	d = 427
	goto a
bH:
	fQ = m.G5
	fR = m.Env.PyObject_SetAttr(m, b, cx, fQ)
	a = m.M
	cz = fR
	goto bI
bJ:
	w = m.Env.PyList_New(m, int32(0))
	a = m.M
	if w == 0 {
		d = 428
		goto a
	}
	fS = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[590])))
	fT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(fT)+76))
	if cB == 0 {
		goto bK
	}
	fU = m.T0[cB].(func(*base.Module, int32, int32, int32) int32)(m, b, cA, w)
	a = m.M
	cC = fU
bL:
	if 0 <= cC {
		goto bM
	}
	D = 428
	E = w
	goto l
bK:
	fV = m.Env.PyObject_SetAttr(m, b, cA, w)
	a = m.M
	cC = fV
	goto bL
bM:
	cD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cD {
		goto H
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cE
	if cE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
H:
	fW = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[591])))
	fX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(fX)+76))
	if cG == 0 {
		goto bN
	}
	fY = m.G5
	fZ = m.T0[cG].(func(*base.Module, int32, int32, int32) int32)(m, b, cF, fY)
	a = m.M
	cH = fZ
bO:
	if 0 <= cH {
		goto bP
	}
	d = 429
	goto a
bN:
	f0 = m.G5
	f1 = m.Env.PyObject_SetAttr(m, b, cF, f0)
	a = m.M
	cH = f1
	goto bO
bP:
	f2 = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[592])))
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(f3)+76))
	if cJ == 0 {
		goto bQ
	}
	f4 = m.G5
	f5 = m.T0[cJ].(func(*base.Module, int32, int32, int32) int32)(m, b, cI, f4)
	a = m.M
	cK = f5
bR:
	if 0 <= cK {
		goto bS
	}
	d = 430
	goto a
bQ:
	f6 = m.G5
	f7 = m.Env.PyObject_SetAttr(m, b, cI, f6)
	a = m.M
	cK = f7
	goto bR
bS:
	f8 = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[593])))
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(f9)+76))
	if cM == 0 {
		goto bT
	}
	ga = m.G17
	gb = m.T0[cM].(func(*base.Module, int32, int32, int32) int32)(m, b, cL, ga)
	a = m.M
	cN = gb
bU:
	if 0 <= cN {
		goto bV
	}
	d = 431
	goto a
bT:
	gc = m.G17
	gd = m.Env.PyObject_SetAttr(m, b, cL, gc)
	a = m.M
	cN = gd
	goto bU
bV:
	ge = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[594])))
	x = Fn11532(m, gf)
	a = m.M
	if x == 0 {
		d = 432
		goto a
	}
	gg = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[595])))
	gh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(gh)+76))
	if cP == 0 {
		goto bW
	}
	gi = m.T0[cP].(func(*base.Module, int32, int32, int32) int32)(m, b, cO, x)
	a = m.M
	cQ = gi
bX:
	if 0 <= cQ {
		goto bY
	}
	D = 432
	E = x
	goto l
bW:
	gj = m.Env.PyObject_SetAttr(m, b, cO, x)
	a = m.M
	cQ = gj
	goto bX
bY:
	cR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cR {
		goto I
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cS
	if cS != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
I:
	gk = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[579])))
	gl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(gl)+72))
	if cU == 0 {
		goto bZ
	}
	gm = m.T0[cU].(func(*base.Module, int32, int32) int32)(m, b, cT)
	a = m.M
	g = gm
b0:
	cV = 433
	if g == 0 {
		d = cV
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cW {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cW + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = b
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[596])))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = g
	Q = m.Env.PyObject_VectorcallMethod(m, gq, c+96, int32(-2147483646), int32(0))
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cX {
		goto m
	}
	ak = cX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak != 0 {
		cZ = ak
		goto b2
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cY {
		goto m
	}
	cZ = cY
b2:
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c0
	if c0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if Q == 0 {
		d = cV
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c1 {
		goto J
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = c2
	if c2 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
J:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c3 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c3 + 1
b3:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = c4
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[597])))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = b
	R = m.Env.PyObject_VectorcallMethod(m, gs, c+96, int32(-2147483647), c4)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c5 {
		goto K
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = c6
	if c6 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
K:
	if R != 0 {
		goto b4
	}
	d = 434
	goto a
bZ:
	gn = m.Env.PyObject_GetAttr(m, b, cT)
	a = m.M
	g = gn
	goto b0
b4:
	c7 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c7 {
		goto L
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = c8
	if c8 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
L:
	c9 = m.G5
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < da {
		al = c9
		goto h
	}
	db = m.G5
	*(*int32)(unsafe.Add(a, uint32(db))) = da + 1
	al = db
	goto h
}
func Fn11740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cB, gg, b, gh, bF, bG, cC, bH, gi, gj, O, a7, gk, gl, gm, a8 int32
	var cD, c, gn, gp, gq, cE, gr, cF, gs, a9, gt, gu, gv, cG, cH, gw int32
	var as, cI, cJ, cK, gx, ba, gy, gz, gA, cL, gB, cM, gC, gD, y, gE int32
	var cN, gF, cO, gG, gH, P, bI, cP, cQ, cR, gI, bJ, gJ, aC, cS, cT int32
	var gK, gL, gM, cU, at, cV, cW, cX, cY, cZ, c0, c1, gN, gO, gP, c2 int32
	var gQ, c3, gR, gS, au, c4, c5, c6, gT, bb, gU, gV, f, bK, g, gW int32
	var c7, gX, c8, gY, gZ, q, c9, g0, g1, da, db, dc, dd, de, bc, df int32
	var dg, dh, di, dj, aD, g2, dk, bd, g3, bL, be, bf, bg, dl, h, bh int32
	var aE, dm, aF, k, j, l, z, d, e, g4, g5, dn, g6, bM, do, bN int32
	var dp, dq, bO, bP, dr, ds, g7, g8, g9, dt, du, ha, dv, hb, dw, hc int32
	var hd, dx, dy, he, bQ, hf, aG, dz, dA, hg, hh, hi, dB, t, hj, dC int32
	var hk, dD, hl, hm, av, hn, ho, aH, aI, dE, dF, bR, bS, dG, dH, L int32
	var Q, bi, bj, dI, R, dJ, dK, dL, dM, dN, dO, hp, dP, hq, dQ, hr int32
	var hs, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, o, bk, d2, d3 int32
	var ht, d4, hu, d5, hv, hw, p, bl, d6, d7, d8, hx, d9, hy, ea, hz int32
	var hA, S, eb, hB, bT, hC, aJ, ec, ed, hD, hE, hF, ee, aw, ef, eg int32
	var eh, ei, hG, ej, hH, ek, hI, el, hJ, hK, em, hL, bU, hM, aK, en int32
	var eo, hN, hO, hP, ep, u, hQ, eq, hR, er, hS, hT, ax, T, hU, hV int32
	var bV, bW, es, et, eu, ev, ew, ay, aL, ex, ey, i, ez, eA, eB, eC int32
	var eD, eE, bm, eF, hW, hX, eG, eH, bn, eI, hY, eJ, bX, eK, eL, aM int32
	var hZ, h0, h1, h2, bY, eM, eN, h3, h4, h5, bo, eO, bZ, eP, eQ, b0 int32
	var eR, aN, aO, eS, eT, r, eU, eV, eW, h6, b1, N, aP, h7, h8, eX int32
	var eY, eZ, e0, e1, n, v, e2, e3, e4, e5, h9, e6, ia, ib, e7, e8 int32
	var e9, fa, bp, fb, fc, ic, fd, fe, ff, fg, s, b2, bq, A, U, id int32
	var ie, fh, ig, b3, fi, b4, fj, b5, fk, b6, fl, fm, ih, ii, ij, fn int32
	var fo, br, fp, fq, fr, fs, ik, ft, fu, fv, fw, fx, fy, b7, il, fz int32
	var fA, im, in, io, az, aA, aB, aQ, aR, aS, aT, aU, aV, b8, b9, ca int32
	var cb, cc, cd, ce, cf, cg, ch, ci, fB, bs, fC, fD, fE, fF, fG, fH int32
	var fI, fJ, fK, fL, fM, fN, fO, cj, ck, cl, cm, cn, co, cp, cq, cr int32
	var cs, ct, cu, w, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var fP, fQ, ah, aW, aX, ai, aY, aZ, a0, a1, a2, a3, a4, fR, fS, fT int32
	var fU, bt, bu, bv, bw, bx, by, bz, bA, bB, fV, fW, bC, cv, cw, fX int32
	var cx, cy, cz, cA, bD, B, C, D, E, F, G, H, I, J, fY, aj int32
	var ak, al, am, an, ao, ap, aq, ar, fZ, f0, f1, f2, f3, f4, f5, f6 int32
	var f7, f8, f9, ga, gb, gc, K, x, bE, gd, ge, gf, a5, a6 int32
	var ip int64
	_, _, _, _, _ = gm, gv, h2, h5, io
	cB = 0
	gg = m.G0
	b = gg - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cB
	gh = m.G1
	ip = *(*int64)(unsafe.Add(a, uint32(gh)+uint32(_consts[598])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ip
	if l3 == cB {
		goto K
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bF < 0 {
		goto b
	}
	if bF == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	a9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a9 + 26634
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a9 + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a9 + 125320
	gt = m.G15
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = m.Env.PyErr_Format(m, gu, a9+124861, b+48)
	a = m.M
b:
	gf = m.G1
	Fn11546(m, gf+26604, 758, gf+2541)
	a = m.M
	a5 = 0
	a6 = b
f:
	m.G0 = a6 + 128
	return a5
c:
	bE = *(*int32)(unsafe.Add(a, uint32(x)+108))
	if bE == 0 {
		a5 = K
		a6 = x
		goto f
	}
	gd = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gd {
		a5 = K
		a6 = x
		goto f
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = ge
	if ge != 0 {
		a5 = K
		a6 = x
		goto f
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	a5 = K
	a6 = x
	goto f
g:
	if ao == 0 {
		goto n
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fZ {
		goto n
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = f0
	if f0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
n:
	if ap == 0 {
		goto o
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < f1 {
		goto o
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = f2
	if f2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
o:
	if an == 0 {
		goto p
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < f3 {
		goto p
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = f4
	if f4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
p:
	if ak == 0 {
		goto q
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < f5 {
		goto q
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = f6
	if f6 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
q:
	if aq == 0 {
		goto r
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < f7 {
		goto r
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = f8
	if f8 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
r:
	if ar == 0 {
		goto s
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < f9 {
		goto s
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ga
	if ga != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
s:
	if am == 0 {
		K = aj
		x = al
		goto c
	}
	gb = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gb {
		K = aj
		x = al
		goto c
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gc
	if gc != 0 {
		K = aj
		x = al
		goto c
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	K = aj
	x = al
	goto c
a:
	fY = m.G1
	Fn11546(m, fY+26604, F, fY+2541)
	a = m.M
	aj = 0
	ak = B
	al = C
	am = D
	an = E
	ao = G
	ap = H
	aq = I
	ar = J
	goto g
t:
	bD = 0
	B = bD
	C = b
	D = bD
	E = cx
	F = cy
	G = cz
	H = cA
	I = bD
	J = bD
	goto a
u:
	fX = 0
	cx = fX
	cy = cv
	cz = cw
	cA = fX
	goto t
h:
	cv = bC
	cw = 0
	goto u
M:
	gA = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[572])))
	gB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(gB)+72))
	if cM == 0 {
		goto aD
	}
	gC = m.T0[cM].(func(*base.Module, int32, int32) int32)(m, c, cL)
	a = m.M
	y = gC
aE:
	if y != 0 {
		goto aF
	}
	bC = 765
	goto h
N:
	cI = 763
	if as == 0 {
		bC = cI
		goto h
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cJ {
		goto O
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cK
	if cK != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
O:
	gx = m.G5
	if as != gx {
		goto M
	}
	ba = 0
	gy = m.G57
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	Fn11581(m, gz, ba, ba, ba)
	a = m.M
	cv = cI
	cw = ba
	goto u
aG:
	gw = m.Env.PyObject_GetAttr(m, c, cE)
	a = m.M
	as = gw
	goto N
aH:
	if O == 0 {
		goto b
	}
	cG = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cG {
		goto b
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cH
	if cH != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto b
v:
	gn = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[599])))
	if gp == 0 {
		goto M
	}
	gq = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[583])))
	gr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(gr)+72))
	if cF == 0 {
		goto aG
	}
	gs = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, c, cE)
	a = m.M
	as = gs
	goto N
K:
	if l2 != 1 {
		goto aC
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cD = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cD {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cD + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a8
	c = a8
	goto v
L:
	bH = 0
	gi = m.G1
	gj = Fn11665(m, l3, l1+l2<<2, b+112, bH, b+108, l2, bF, gi+26634, bH)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if gj < bH {
		goto aH
	}
	if l2 != 0 {
		c = O
		goto v
	}
	if O != 0 {
		c = O
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	a7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a7 + 26634
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a7 + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a7 + 125320
	gk = m.G15
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = m.Env.PyErr_Format(m, gl, a7+124861, b+80)
	a = m.M
	goto b
aB:
	bG = *(*int32)(unsafe.Add(a, uint32(l1)))
	cC = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cC {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cC + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bG
	goto L
aD:
	gD = m.Env.PyObject_GetAttr(m, c, cL)
	a = m.M
	y = gD
	goto aE
aF:
	gE = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[600])))
	gF = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(gF)+72))
	if cO == 0 {
		goto aK
	}
	gG = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, y, cN)
	a = m.M
	P = gG
aL:
	if P != 0 {
		goto aM
	}
	bI = 0
	df = y
	dg = 765
	dh = bI
	di = bI
	dj = bI
aN:
	aD = 0
	b9 = df
	ca = aD
	cb = dg
	cc = dh
	cd = aD
	ce = di
	cf = dj
	cg = aD
	ch = aD
	ci = aD
P:
	fB = 0
	bs = b9
	fC = ca
	fD = cb
	fE = cc
	fF = cd
	fG = ce
	fH = cf
	fI = cg
	fJ = ch
	fK = ci
	fL = fB
	fM = fB
aO:
	fN = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fN {
		goto Q
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fO
	if fO != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
Q:
	cj = 0
	ck = fI
	cl = fC
	cm = fM
	cn = fH
	co = fD
	cp = fE
	cq = fF
	cr = fG
	cs = fJ
	ct = fK
	cu = fL
aP:
	if cq == 0 {
		ah = cj
		aW = ck
		aX = cl
		ai = cm
		aY = cn
		aZ = co
		a0 = cp
		a1 = cr
		a2 = cs
		a3 = ct
		a4 = cu
		goto w
	}
	V = cj
	W = ck
	X = cl
	Y = cm
	Z = cn
	aa = co
	ab = cp
	ac = cq
	ad = cr
	ae = cs
	af = ct
	ag = cu
i:
	fP = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fP {
		ah = V
		aW = W
		aX = X
		ai = Y
		aY = Z
		aZ = aa
		a0 = ab
		a1 = ad
		a2 = ae
		a3 = af
		a4 = ag
		goto w
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fQ
	if fQ != 0 {
		ah = V
		aW = W
		aX = X
		ai = Y
		aY = Z
		aZ = aa
		a0 = ab
		a1 = ad
		a2 = ae
		a3 = af
		a4 = ag
		goto w
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	ah = V
	aW = W
	aX = X
	ai = Y
	aY = Z
	aZ = aa
	a0 = ab
	a1 = ad
	a2 = ae
	a3 = af
	a4 = ag
w:
	if ah == 0 {
		goto x
	}
	fR = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fR {
		goto x
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fS
	if fS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
x:
	if ai == 0 {
		goto y
	}
	fT = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fT {
		goto y
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fU
	if fU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
y:
	if a4 == 0 {
		B = aW
		C = b
		D = aX
		E = aY
		F = aZ
		G = a0
		H = a1
		I = a2
		J = a3
		goto a
	}
	bt = aW
	bu = aX
	bv = aY
	bw = aZ
	bx = a0
	by = a1
	bz = a2
	bA = a3
	bB = a4
aQ:
	fV = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < fV {
		B = bt
		C = b
		D = bu
		E = bv
		F = bw
		G = bx
		H = by
		I = bz
		J = bA
		goto a
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = fW
	if fW != 0 {
		B = bt
		C = b
		D = bu
		E = bv
		F = bw
		G = bx
		H = by
		I = bz
		J = bA
		goto a
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	B = bt
	C = b
	D = bu
	E = bv
	F = bw
	G = bx
	H = by
	I = bz
	J = bA
	goto a
aK:
	gH = m.Env.PyObject_GetAttr(m, y, cN)
	a = m.M
	P = gH
	goto aL
R:
	w = 0
	V = w
	W = w
	X = w
	Y = w
	Z = w
	aa = 765
	ab = w
	ac = P
	ad = w
	ae = w
	af = w
	ag = w
	goto i
j:
	dm = b + 116
	aF = 0
	k = aF
	j = aF
	l = aF
	z = bh
	d = aF
	e = aF
z:
	if aE != 0 {
		goto aR
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g5 = m.G14
	dn = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if g4 != g5 {
		goto aS
	}
	if dn <= z {
		goto k
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(g6+z<<2)))
	do = *(*int32)(unsafe.Add(a, uint32(bM)))
	if do < 1073741824 {
		dq = do
		bO = bM
		goto S
	}
	bP = bM
T:
	o = bP
	bk = z + 1
aT:
	if l == 0 {
		goto A
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d2 {
		goto A
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d3
	if d3 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	ht = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[572])))
	hu = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(hu)+72))
	if d5 == 0 {
		goto aU
	}
	hv = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, o, d4)
	a = m.M
	p = hv
aV:
	bl = 0
	if p != 0 {
		goto aW
	}
	d6 = 0
	V = d6
	W = k
	X = j
	Y = d6
	Z = o
	aa = 773
	ab = f
	ac = h
	ad = g
	ae = d
	af = e
	ag = bl
	goto i
U:
	if 1073741823 < bL {
		h = be
		bh = bf
		aE = bg
		goto j
	}
	dl = bL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dl
	if dl != 0 {
		h = be
		bh = bf
		aE = bg
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	h = be
	bh = bf
	aE = bg
	goto j
aX:
	g2 = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(g2)+112))
	if dk != 0 {
		goto aY
	}
	bd = 0
	b9 = q
	ca = bd
	cb = dd
	cc = f
	cd = bc
	ce = g
	cf = de
	cg = bd
	ch = bd
	ci = bd
	goto P
aM:
	cP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cP {
		goto V
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cQ
	if cQ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
V:
	cR = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[570])))
	bJ = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[601])))
	gJ = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, gI, bJ, gJ)
	a = m.M
	if aC == 0 {
		goto aZ
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cS {
		at = aC
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cS + 1
	at = aC
W:
	cV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cV {
		goto X
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cW
	if cW != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
X:
	cX = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cX {
		goto Y
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cY
	if cY != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
Y:
	if P != at {
		goto a0
	}
	cZ = m.G5
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < c0 {
		K = cZ
		x = b
		goto c
	}
	c1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c1))) = c0 + 1
	K = c1
	x = b
	goto c
aZ:
	cT = m.Env.PyErr_Occurred(m)
	a = m.M
	if cT == 0 {
		goto a1
	}
	gK = m.G22
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = m.Env.PyErr_GivenExceptionMatches(m, cT, gL)
	a = m.M
	if gM == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a1:
	cU = Fn11549(m, bJ)
	a = m.M
	if cU == 0 {
		goto R
	}
	at = cU
	goto W
a0:
	gN = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[599])))
	if gO == 0 {
		goto a2
	}
	gP = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[587])))
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(gQ)+72))
	if c3 == 0 {
		goto a3
	}
	gR = m.T0[c3].(func(*base.Module, int32, int32) int32)(m, c, c2)
	a = m.M
	au = gR
a4:
	c4 = 768
	if au == 0 {
		bC = c4
		goto h
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c5 {
		goto Z
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c6
	if c6 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
Z:
	gT = m.G5
	if au == gT {
		bb = 0
		gU = m.G57
		gV = *(*int32)(unsafe.Add(a, uint32(gU)))
		Fn11581(m, gV, bb, bb, bb)
		a = m.M
		cv = c4
		cw = bb
		goto u
	}
a2:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f != 0 {
		goto a5
	}
	bC = 769
	goto h
a3:
	gS = m.Env.PyObject_GetAttr(m, c, c2)
	a = m.M
	au = gS
	goto a4
a5:
	bK = 0
	g = m.Env.PySet_New(m, bK)
	a = m.M
	if g == 0 {
		cx = bK
		cy = 770
		cz = f
		cA = 0
		goto t
	}
	gW = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[587])))
	gX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(gX)+72))
	if c8 == 0 {
		goto a6
	}
	gY = m.T0[c8].(func(*base.Module, int32, int32) int32)(m, c, c7)
	a = m.M
	q = gY
a7:
	if q != 0 {
		goto a8
	}
	cx = bK
	cy = 772
	cz = f
	cA = g
	goto t
a6:
	gZ = m.Env.PyObject_GetAttr(m, c, c7)
	a = m.M
	q = gZ
	goto a7
a8:
	c9 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	g0 = m.G14
	if c9 == g0 {
		goto a9
	}
	g1 = m.G13
	if c9 != g1 {
		goto ba
	}
a9:
	da = *(*int32)(unsafe.Add(a, uint32(q)))
	if da <= 1073741823 {
		goto bb
	}
	h = q
	bh = 0
	aE = 0
	goto j
ba:
	dd = 772
	de = 0
	bc = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if bc != 0 {
		goto aX
	}
	df = q
	dg = dd
	dh = f
	di = g
	dj = de
	goto aN
bb:
	db = da + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = db
	dc = 0
	bL = db
	be = q
	bf = dc
	bg = dc
	goto U
aY:
	g3 = *(*int32)(unsafe.Add(a, uint32(q)))
	bL = g3
	be = bc
	bf = -1
	bg = dk
	goto U
aa:
	b9 = S
	ca = j
	cb = 774
	cc = f
	cd = h
	ce = g
	cf = o
	cg = p
	ch = d
	ci = e
	goto P
B:
	aj = b8
	ak = p
	al = b
	am = j
	an = o
	ao = f
	ap = g
	aq = d
	ar = e
	goto g
e:
	V = aQ
	W = p
	X = j
	Y = aR
	Z = o
	aa = aS
	ab = f
	ac = h
	ad = g
	ae = aT
	af = aU
	ag = aV
	goto i
d:
	aQ = 0
	aR = az
	aS = aA
	aT = d
	aU = e
	aV = aB
	goto e
ab:
	az = 0
	aA = 778
	aB = bl
	goto d
ac:
	fx = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fx {
		goto ad
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fy
	if fy != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ad:
	b7 = 0
	il = Fn11686(m)
	a = m.M
	if il == b7 {
		goto bc
	}
	az = N
	aA = T
	aB = b7
	goto d
ae:
	cj = s
	ck = p
	cl = ft
	cm = fu
	cn = o
	co = fv
	cp = f
	cq = h
	cr = g
	cs = v
	ct = n
	cu = 0
	goto aP
bd:
	ft = br
	fu = fs
	fv = 781
	goto ae
be:
	dX = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dX {
		goto af
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dY
	if dY != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
af:
	dZ = m.G5
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < d0 {
		aj = dZ
		ak = k
		al = b
		am = j
		an = l
		ao = f
		ap = g
		aq = d
		ar = e
		goto g
	}
	d1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d1))) = d0 + 1
	aj = d1
	ak = k
	al = b
	am = j
	an = l
	ao = f
	ap = g
	aq = d
	ar = e
	goto g
ag:
	dW = 0
	V = dW
	W = k
	X = j
	Y = dW
	Z = l
	aa = dT
	ab = f
	ac = dU
	ad = g
	ae = d
	af = e
	ag = dV
	goto i
k:
	dt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dt {
		goto ah
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = du
	if du != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ah:
	ha = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[588])))
	hb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(hb)+76))
	if dw == 0 {
		goto bf
	}
	hc = m.T0[dw].(func(*base.Module, int32, int32, int32) int32)(m, c, dv, f)
	a = m.M
	dx = hc
bg:
	if 0 <= dx {
		goto bh
	}
	B = k
	C = b
	D = j
	E = l
	F = 783
	G = f
	H = g
	I = d
	J = e
	goto a
aR:
	dr = m.T0[aE].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if dr != 0 {
		o = dr
		bk = z
		goto aT
	}
	ds = m.Env.PyErr_Occurred(m)
	a = m.M
	if ds == 0 {
		goto k
	}
	g7 = m.G25
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = Fn11570(m, ds, g8)
	a = m.M
	if g9 != 0 {
		goto bi
	}
	dT = 772
	dU = h
	dV = 0
	goto ag
S:
	*(*int32)(unsafe.Add(a, uint32(bO))) = dq + 1
	bP = bO
	goto T
aS:
	if dn <= z {
		goto k
	}
	bN = *(*int32)(unsafe.Add(a, uint32(h+16+z<<2)))
	dp = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < dp {
		bP = bN
		goto T
	}
	dq = dp
	bO = bN
	goto S
bi:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
bf:
	hd = m.Env.PyObject_SetAttr(m, c, dv, f)
	a = m.M
	dx = hd
	goto bg
bh:
	dy = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[570])))
	bQ = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[602])))
	hf = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, he, bQ, hf)
	a = m.M
	if aG == 0 {
		goto bj
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dz {
		t = aG
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = dz + 1
	t = aG
ai:
	hj = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[583])))
	hk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(hk)+72))
	if dD == 0 {
		goto bk
	}
	hl = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, c, dC)
	a = m.M
	av = hl
bl:
	if av != 0 {
		goto bm
	}
	bt = k
	bu = j
	bv = l
	bw = 784
	bx = f
	by = g
	bz = d
	bA = e
	bB = t
	goto aQ
bj:
	dA = m.Env.PyErr_Occurred(m)
	a = m.M
	if dA == 0 {
		goto aj
	}
	hg = m.G22
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = m.Env.PyErr_GivenExceptionMatches(m, dA, hh)
	a = m.M
	if hi != 0 {
		goto bn
	}
	B = k
	C = b
	D = j
	E = l
	F = 784
	G = f
	H = g
	I = d
	J = e
	goto a
aj:
	dB = Fn11549(m, bQ)
	a = m.M
	if dB != 0 {
		t = dB
		goto ai
	}
	B = k
	C = b
	D = j
	E = l
	F = 784
	G = f
	H = g
	I = d
	J = e
	goto a
bn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
bk:
	hm = m.Env.PyObject_GetAttr(m, c, dC)
	a = m.M
	av = hm
	goto bl
bm:
	hn = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ho = m.G12
	if hn == ho {
		goto bo
	}
	L = 0
	Q = t
	bi = -2147483646
	bj = dm
C:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	dI = 0
	R = Fn11533(m, Q, bj, bi, dI)
	a = m.M
	if L == dI {
		goto D
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dJ {
		goto D
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dK
	if dK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
D:
	dL = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dL {
		goto ak
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dM
	if dM != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ak:
	dN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dN {
		goto al
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dO
	if dO != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
al:
	if R != 0 {
		goto bp
	}
	B = k
	C = b
	D = j
	E = l
	F = 784
	G = f
	H = g
	I = d
	J = e
	goto a
bo:
	aH = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dE {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = dE + 1
bq:
	dF = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dF {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = dF + 1
br:
	bR = 3
	bS = b + 112
	dG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dG {
		L = aI
		Q = aH
		bi = bR
		bj = bS
		goto C
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dH
	if dH != 0 {
		L = aI
		Q = aH
		bi = bR
		bj = bS
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	L = aI
	Q = aH
	bi = bR
	bj = bS
	goto C
bp:
	hp = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[584])))
	hq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(hq)+76))
	if dQ == 0 {
		goto bs
	}
	hr = m.T0[dQ].(func(*base.Module, int32, int32, int32) int32)(m, c, dP, R)
	a = m.M
	dR = hr
bt:
	dS = 0
	if dS <= dR {
		goto be
	}
	dT = 784
	dU = R
	dV = dS
	goto ag
bs:
	hs = m.Env.PyObject_SetAttr(m, c, dP, R)
	a = m.M
	dR = hs
	goto bt
aU:
	hw = m.Env.PyObject_GetAttr(m, o, d4)
	a = m.M
	p = hw
	goto aV
aW:
	if k == 0 {
		goto E
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d7 {
		goto E
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d8
	if d8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	hx = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[600])))
	hy = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(hy)+72))
	if ea == 0 {
		goto bu
	}
	hz = m.T0[ea].(func(*base.Module, int32, int32) int32)(m, p, d9)
	a = m.M
	S = hz
bv:
	if S != 0 {
		goto bw
	}
	az = 0
	aA = 774
	aB = bl
	goto d
bu:
	hA = m.Env.PyObject_GetAttr(m, p, d9)
	a = m.M
	S = hA
	goto bv
bw:
	eb = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[570])))
	bT = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[603])))
	hC = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, hB, bT, hC)
	a = m.M
	if aJ == 0 {
		goto bx
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ec {
		aw = aJ
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ec + 1
	aw = aJ
am:
	ef = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ef {
		goto an
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eg
	if eg != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
an:
	eh = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eh {
		goto ao
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ei
	if ei != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ao:
	if S != aw {
		goto by
	}
	hG = m.G5
	ej = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < ej {
		goto bz
	}
	hH = m.G5
	*(*int32)(unsafe.Add(a, uint32(hH))) = ej + 1
bz:
	ek = *(*int32)(unsafe.Add(a, uint32(h)))
	hI = m.G5
	if 1073741823 < ek {
		b8 = hI
		goto B
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = el
	hJ = m.G5
	if el != 0 {
		b8 = hJ
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	hK = m.G5
	b8 = hK
	goto B
bx:
	ed = m.Env.PyErr_Occurred(m)
	a = m.M
	if ed == 0 {
		goto bA
	}
	hD = m.G22
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = m.Env.PyErr_GivenExceptionMatches(m, ed, hE)
	a = m.M
	if hF == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bA:
	ee = Fn11549(m, bT)
	a = m.M
	if ee == 0 {
		goto aa
	}
	aw = ee
	goto am
by:
	em = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[570])))
	bU = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[604])))
	hM = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, hL, bU, hM)
	a = m.M
	if aK == 0 {
		goto bB
	}
	en = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < en {
		u = aK
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = en + 1
	u = aK
ap:
	hQ = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[583])))
	hR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	er = *(*int32)(unsafe.Add(a, uint32(hR)+72))
	if er == 0 {
		goto bC
	}
	hS = m.T0[er].(func(*base.Module, int32, int32) int32)(m, c, eq)
	a = m.M
	ax = hS
bD:
	T = 778
	if ax == 0 {
		az = u
		aA = T
		aB = bl
		goto d
	}
	hU = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hV = m.G12
	if hU == hV {
		goto bE
	}
	ew = -2147483646
	ay = 0
	aL = u
	ex = dm
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ay
	ey = 0
	i = Fn11533(m, aL, ex, ew, ey)
	a = m.M
	if ay == ey {
		goto F
	}
	ez = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ez {
		goto F
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eA
	if eA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
F:
	eB = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eB {
		goto aq
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eC
	if eC != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aq:
	eD = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eD {
		goto ar
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eE
	if eE != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ar:
	bm = 0
	if i != 0 {
		goto bG
	}
	az = 0
	aA = T
	aB = bm
	goto d
bB:
	eo = m.Env.PyErr_Occurred(m)
	a = m.M
	if eo == 0 {
		goto bH
	}
	hN = m.G22
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = m.Env.PyErr_GivenExceptionMatches(m, eo, hO)
	a = m.M
	if hP == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bH:
	ep = Fn11549(m, bU)
	a = m.M
	if ep == 0 {
		goto ab
	}
	u = ep
	goto ap
bC:
	hT = m.Env.PyObject_GetAttr(m, c, eq)
	a = m.M
	ax = hT
	goto bD
bE:
	bV = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(u)+12))
	es = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < es {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = es + 1
bI:
	et = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < et {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = et + 1
bJ:
	eu = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eu {
		goto as
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ev
	if ev != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
as:
	ew = 3
	ay = bW
	aL = bV
	ex = b + 112
	goto bF
bG:
	eF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hW = m.G13
	if eF == hW {
		goto bK
	}
	hX = m.G14
	if eF != hX {
		goto bL
	}
	eG = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if eG != 2 {
		aM = eG
		goto at
	}
	eH = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(eH)))
	eI = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < eI {
		eJ = eH
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = eI + 1
	hY = *(*int32)(unsafe.Add(a, uint32(i)+12))
	eJ = hY
bM:
	bX = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(bX)))
	if eK <= 1073741823 {
		eQ = eK
		b0 = bX
		eR = bn
		goto au
	}
	aN = bX
	aO = bn
av:
	eS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eS {
		n = aN
		v = aO
		goto l
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eT
	if eT == 0 {
		eZ = i
		e0 = aN
		e1 = aO
		goto aw
	}
	n = aN
	v = aO
l:
	if d == 0 {
		goto G
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e2 {
		goto G
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e3
	if e3 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	if e == 0 {
		goto H
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e4 {
		goto H
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = e5
	if e5 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	h9 = m.Env.PySet_Add(m, g, v)
	a = m.M
	if h9 != -1 {
		goto bN
	}
	fb = 779
bO:
	fc = 0
	fe = fc
	ff = fc
	fg = fb
bP:
	aQ = fe
	aR = ff
	aS = fg
	aT = v
	aU = n
	aV = bm
	goto e
aw:
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
	n = e0
	v = e1
	goto l
bQ:
	eV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eV {
		goto ax
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eW
	if eW != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ax:
	h6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(h6)+112))
	N = m.T0[b1].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if N != 0 {
		goto bR
	}
	fw = 0
	goto ac
ay:
	aQ = i
	aR = 0
	aS = T
	aT = d
	aU = e
	aV = eU
	goto e
bL:
	r = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if r != 0 {
		goto bQ
	}
	eU = bm
	goto ay
au:
	*(*int32)(unsafe.Add(a, uint32(b0))) = eQ + 1
	aN = b0
	aO = eR
	goto av
bS:
	bo = *(*int32)(unsafe.Add(a, uint32(i)+16))
	eO = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < eO {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = eO + 1
bT:
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+20))
	eP = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741824 <= eP {
		aN = bZ
		aO = bo
		goto av
	}
	eQ = eP
	b0 = bZ
	eR = bo
	goto au
at:
	if aM < 3 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	hZ = m.G1
	h0 = m.G9
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = m.Env.PyErr_Format(m, h1, hZ+124945, b)
	a = m.M
	aQ = i
	aR = 0
	aS = T
	aT = d
	aU = e
	aV = bm
	goto e
bK:
	eL = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if eL == 2 {
		goto bS
	}
	aM = eL
	goto at
bU:
	bY = 0
	if aM < bY {
		eU = bY
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aM
	eM = m.G1
	if aM == 1 {
		goto bV
	}
	eN = 27635
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eM + eN
	h3 = m.G9
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	h5 = m.Env.PyErr_Format(m, h4, eM+53039, b+16)
	a = m.M
	aQ = i
	aR = 0
	aS = T
	aT = d
	aU = e
	aV = bY
	goto e
bV:
	eN = 125320
	goto bW
bR:
	aP = m.T0[b1].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if aP == 0 {
		fw = 1
		goto ac
	}
	h7 = m.T0[b1].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	h8 = Fn11684(m, h7)
	a = m.M
	if !(0 <= h8) {
		bs = r
		fC = j
		fD = 778
		fE = f
		fF = h
		fG = g
		fH = o
		fI = p
		fJ = d
		fK = e
		fL = aP
		fM = N
		goto aO
	}
	eX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eX {
		n = aP
		v = N
		goto l
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eY
	if eY != 0 {
		n = aP
		v = N
		goto l
	}
	eZ = r
	e0 = aP
	e1 = N
	goto aw
I:
	A = j
	U = b2
bX:
	if bq != 0 {
		goto bY
	}
	id = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ie = m.G14
	fh = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if id != ie {
		goto bZ
	}
	if fh <= U {
		goto m
	}
	ig = *(*int32)(unsafe.Add(a, uint32(s)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(ig+U<<2)))
	fi = *(*int32)(unsafe.Add(a, uint32(b3)))
	if fi < 1073741824 {
		b5 = b3
		fk = fi
		goto az
	}
	b6 = b3
aA:
	br = b6
	fp = U + 1
b0:
	if A == 0 {
		goto J
	}
	fq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fq {
		goto J
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fr
	if fr != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
J:
	fs = 0
	ik = m.Env.PyDict_SetItem(m, f, br, o)
	a = m.M
	if fs <= ik {
		A = br
		U = fp
		goto bX
	}
	goto bd
b1:
	ic = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(ic)+112))
	if fd != 0 {
		s = bp
		b2 = -1
		bq = fd
		goto I
	}
	fe = bp
	ff = 0
	fg = fa
	goto bP
bN:
	e6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ia = m.G14
	if e6 == ia {
		goto b2
	}
	ib = m.G13
	if e6 != ib {
		goto b3
	}
b2:
	e7 = 0
	e8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < e8 {
		s = n
		b2 = e7
		bq = e7
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = e8 + 1
	e9 = 0
	s = n
	b2 = e9
	bq = e9
	goto I
b3:
	fa = 780
	bp = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if bp != 0 {
		goto b1
	}
	fb = fa
	goto bO
m:
	fn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fn {
		k = p
		j = A
		l = o
		z = bk
		d = v
		e = n
		goto z
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fo
	if fo != 0 {
		k = p
		j = A
		l = o
		z = bk
		d = v
		e = n
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = p
	j = A
	l = o
	z = bk
	d = v
	e = n
	goto z
bY:
	fl = m.T0[bq].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if fl != 0 {
		br = fl
		fp = U
		goto b0
	}
	fm = m.Env.PyErr_Occurred(m)
	a = m.M
	if fm == 0 {
		goto m
	}
	ih = m.G25
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	ij = Fn11570(m, fm, ii)
	a = m.M
	if ij != 0 {
		goto b4
	}
	ft = A
	fu = 0
	fv = 780
	goto ae
az:
	*(*int32)(unsafe.Add(a, uint32(b5))) = fk + 1
	b6 = b5
	goto aA
bZ:
	if fh <= U {
		goto m
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(s+16+U<<2)))
	fj = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < fj {
		b6 = b4
		goto aA
	}
	b5 = b4
	fk = fj
	goto az
b4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fw
	fz = m.G1
	if N != 0 {
		goto b5
	}
	fA = 27635
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fz + fA
	im = m.G9
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = m.Env.PyErr_Format(m, in, fz+53039, b+32)
	a = m.M
	az = N
	aA = T
	aB = b7
	goto d
b5:
	fA = 125320
	goto b6
}
