//go:build !arm64 && !amd64

package p73

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p72"
	"unsafe"
)

func Fn371(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn267(m, o)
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
	Fn367(m)
	a = m.M
	Fn256(m, eN+15815, ap, eN+3800)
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
	fp = m.G24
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
	fA = m.G25
	e = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if au != fA {
		goto aB
	}
	cN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fB = m.G25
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
	gr = m.G27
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
	aV = Fn246(m, az, dm, dn)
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
	fk = m.G28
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
	eU = m.G10
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	m.Env.PyErr_SetString(m, eV, eT+36199)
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
	e8 = m.G27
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
	e4 = m.G13
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = m.Env.PyErr_GivenExceptionMatches(m, bS, e5)
	a = m.M
	if e6 == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	bT = Fn259(m, a4)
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
	fd = m.G28
	if ca == fd {
		goto a1
	}
	fe = m.G29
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
	fm = m.G18
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = Fn278(m, cp, fn)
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
	fw = m.G25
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
	fs = m.G24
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
	gA = m.G25
	if dz != gA {
		goto bd
	}
	gB = Fn376(m, i, U)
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
	f8 = m.G22
	if u == f8 {
		goto ag
	}
	f9 = m.G21
	if u == f9 {
		goto ag
	}
	ga = m.G5
	if u != ga {
		goto bi
	}
ag:
	gb = m.G22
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
	fJ = m.G24
	if au != fJ {
		goto bk
	}
	if c == e {
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fK = m.G24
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
	fC = m.G24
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
	fE = m.G22
	if s == fE {
		goto ah
	}
	fF = m.G21
	if s == fF {
		goto ah
	}
	fG = m.G5
	if s != fG {
		goto bt
	}
ah:
	fH = m.G22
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
	fU = m.G26
	if au != fU {
		goto bv
	}
	if c == e {
		goto a
	}
	fV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fW = m.G26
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
	fN = m.G25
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
	fP = m.G22
	if t == fP {
		goto ai
	}
	fQ = m.G21
	if t == fQ {
		goto ai
	}
	fR = m.G5
	if t != fR {
		goto bB
	}
ai:
	fS = m.G22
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
	fY = m.G30
	if au != fY {
		goto bD
	}
	if c == e {
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fZ = m.G30
	if c3 != fZ {
		goto bE
	}
	f0 = Fn372(m, c, e)
	a = m.M
	T = f0
	goto f
bD:
	f3 = m.G31
	if au != f3 {
		goto j
	}
	if c == e {
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f4 = m.G31
	if c4 != f4 {
		goto bF
	}
	f5 = Fn374(m, c, e)
	a = m.M
	T = f5
	goto f
bE:
	f1 = m.G31
	if c3 != f1 {
		goto j
	}
	f2 = Fn373(m, c, e)
	a = m.M
	T = f2
	goto f
bF:
	f6 = m.G30
	if c4 != f6 {
		goto j
	}
	f7 = Fn375(m, c, e)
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
	gi = m.G13
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = m.Env.PyErr_GivenExceptionMatches(m, db, gj)
	a = m.M
	if gk == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bG:
	dc = Fn259(m, bn)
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
	gG = Fn356(m, gF)
	a = m.M
	bw = gG
	goto be
bd:
	gC = m.G24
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
	gT = m.G32
	dX = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, j, g)
	a = m.M
	if gT != dX {
		n = dX
		goto d
	}
	gU = m.G32
	dY = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < dY {
		goto t
	}
	gV = m.G32
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(gV))) = dZ
	if dZ != 0 {
		goto t
	}
	gW = m.G32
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
	g2 = m.G10
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_Format(m, g3, g1+122549, b)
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
	gQ = m.G24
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
	d4 = Fn366(m, g7, g8)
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
	hb = m.G13
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = m.Env.PyErr_GivenExceptionMatches(m, d7, hc)
	a = m.M
	if hd == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b2:
	d8 = Fn259(m, by)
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
	hj = m.G27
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
	a0 = Fn246(m, aE, ei, ej)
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
func Fn1689(m *base.Module) int32 {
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
	ao = Fn1708(m, b+236, b+240, bt, bu, bv, c)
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
	ap = Fn1708(m, b+232, b+240, bz, bA, bB, c)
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
	aq = Fn1708(m, b+228, b+240, bF, bG, bH, c)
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
	ar = Fn1708(m, b+224, b+240, bK, bL, bM, c)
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
	as = Fn1708(m, b+220, b+240, bQ, bR, bS, c)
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
	at = Fn1708(m, b+216, b+240, bX, bY, bZ, c)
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
	au = Fn1708(m, b+212, b+240, b5, b6, b7, c)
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
	av = Fn1708(m, b+208, b+240, cc, cd, ce, c)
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
	aw = Fn1708(m, b+204, b+240, ci, cj, ck, c)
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
	ax = Fn1708(m, b+200, b+240, cn, co, cp, c)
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
	ay = Fn1708(m, b+196, b+240, cu, cv, cw, c)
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
	az = Fn1708(m, b+192, b+240, cD, cE, cF, c)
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
	aA = Fn1708(m, b+188, b+240, cI, cJ, cK, c)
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
	aB = Fn1708(m, b+184, b+240, cO, cP, cQ, c)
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
	aC = Fn1708(m, b+180, b+240, cT, cU, cV, c)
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
	aD = Fn1708(m, b+176, b+240, cY, cZ, c0, c)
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
	aE = Fn1708(m, b+172, b+240, c3, c4, c5, c)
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
	aF = Fn1708(m, b+168, b+240, db, dc, dd, c)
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
	aG = Fn1708(m, b+164, b+240, dh, di, dj, c)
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
	aH = Fn1708(m, b+160, b+240, dn, do, dp, c)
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
	aI = Fn1708(m, b+156, b+240, ds, dt, du, c)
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
	aJ = Fn1708(m, b+152, b+240, dx, dy, dz, c)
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
	aK = Fn1708(m, b+148, b+240, dF, dG, dH, c)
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
	aL = Fn1708(m, b+144, b+240, dN, dO, dP, c)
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
	aM = Fn1708(m, b+140, b+240, dW, dX, dY, c)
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
	aN = Fn1708(m, b+136, b+240, d4, d5, d6, c)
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
	aP = Fn1708(m, b+132, b+240, d9, ea, eb, c)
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
	aQ = Fn1708(m, b+128, b+240, ek, el, em, c)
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
	aR = Fn1708(m, b+124, b+240, eq, er, es, c)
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
	aS = Fn1708(m, b+120, b+240, ev, ew, ex, c)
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
	aT = Fn1708(m, b+116, b+240, eA, eB, eC, c)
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
	aU = Fn1708(m, b+112, b+240, eF, eG, eH, c)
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
	aV = Fn1708(m, b+108, b+240, eP, eQ, eR, c)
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
	aW = Fn1708(m, b+104, b+240, eV, eW, eX, c)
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
	aX = Fn1708(m, b+100, b+240, e0, e1, e2, c)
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
	aY = Fn1708(m, b+96, b+240, e5, e6, e7, c)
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
	aZ = Fn1708(m, b+92, b+240, fa, fb, fc, c)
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
	a0 = Fn1708(m, b+88, b+240, ff, fg, fh, c)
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
	a1 = Fn1708(m, b+84, b+240, fk, fl, fm, c)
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
	a2 = Fn1708(m, b+80, b+240, fp, fq, fr, c)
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
	a3 = Fn1708(m, b+76, b+240, fv, fw, fx, c)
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
	a4 = Fn1708(m, b+72, b+240, fB, fC, fD, c)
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
	a5 = Fn1708(m, b+68, b+240, fG, fH, fI, c)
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
	a6 = Fn1708(m, b+64, b+240, fM, fN, fO, c)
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
	a7 = Fn1708(m, b+60, b+240, fR, fS, fT, c)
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
	a8 = Fn1708(m, b+56, b+240, fW, fX, fY, c)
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
	a9 = Fn1708(m, b+52, b+240, f2, f3, f4, c)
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
	ba = Fn1708(m, b+48, b+240, f8, f9, ga, c)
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
	bb = Fn1708(m, b+44, b+240, gf, gg, gh, c)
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
	bc = Fn1708(m, b+40, b+240, gn, gp, gq, c)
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
	bd = Fn1708(m, b+36, b+240, gv, gw, gx, c)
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
	be = Fn1708(m, b+32, b+240, gB, gC, gD, c)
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
	bf = Fn1708(m, b+28, b+240, gI, gJ, gK, c)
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
	bg = Fn1708(m, b+24, b+240, gR, gS, gT, c)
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
	bh = Fn1708(m, b+20, b+240, gW, gX, gY, c)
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
	bi = Fn1708(m, b+16, b+240, g1, g2, g3, c)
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
	bj = Fn1708(m, b+12, b+240, g6, g7, g8, c)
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
func Fn4898(m *base.Module) int32 {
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
	cQ = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cQ
	ag = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[248]))) = ag
	if ag == 0 {
		goto a
	}
	ah = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[249])))
	ai = m.G5
	aj = m.Env.PySlice_New(m, ai, cR, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[250]))) = aj
	if aj == 0 {
		goto a
	}
	ak = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cS
	al = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[252]))) = al
	if al == 0 {
		goto a
	}
	am = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cT
	an = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[254]))) = an
	if an == 0 {
		goto a
	}
	y = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cV
	ao = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[257]))) = ao
	if ao == 0 {
		goto a
	}
	q = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cY
	ap = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[259]))) = ap
	if ap == 0 {
		goto a
	}
	aq = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cZ
	ar = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[261]))) = ar
	if ar == 0 {
		goto a
	}
	as = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c0
	at = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[262]))) = at
	if at == 0 {
		goto a
	}
	z = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c2
	au = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[265]))) = au
	if au == 0 {
		goto a
	}
	A = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c4
	av = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[267]))) = av
	if av == 0 {
		goto a
	}
	k = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c8
	aw = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[270]))) = aw
	if aw == 0 {
		goto a
	}
	B = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c9
	da = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = da
	ax = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[273]))) = ax
	if ax == 0 {
		goto a
	}
	C = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b))) = db
	dc = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dc
	ay = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[275]))) = ay
	if ay == 0 {
		goto a
	}
	D = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dd
	de = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = de
	az = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[278]))) = az
	if az == 0 {
		goto a
	}
	aA = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b))) = df
	aB = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[280]))) = aB
	if aB == 0 {
		goto a
	}
	E = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dh
	aC = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[283]))) = aC
	if aC == 0 {
		goto a
	}
	aD = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b))) = di
	aE = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[285]))) = aE
	if aE == 0 {
		goto a
	}
	F = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dj
	gu = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b))) = gu
	aF = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[288]))) = aF
	if aF == 0 {
		goto a
	}
	aG = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dk
	aH = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[290]))) = aH
	if aH == 0 {
		goto a
	}
	G = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dm
	aI = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[292]))) = aI
	if aI == 0 {
		goto a
	}
	r = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dn
	do = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dp
	aJ = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[293]))) = aJ
	if aJ == 0 {
		goto a
	}
	aK = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dq
	aL = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[294]))) = aL
	if aL == 0 {
		goto a
	}
	aM = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dr
	aN = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[296]))) = aN
	if aN == 0 {
		goto a
	}
	aO = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ds
	aP = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[298]))) = aP
	if aP == 0 {
		goto a
	}
	H = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dt
	du = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = du
	aQ = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[301]))) = aQ
	if aQ == 0 {
		goto a
	}
	s = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dx
	aR = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[305]))) = aR
	if aR == 0 {
		goto a
	}
	aS = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dy
	aT = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[307]))) = aT
	if aT == 0 {
		goto a
	}
	aU = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dz
	aV = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[309]))) = aV
	if aV == 0 {
		goto a
	}
	d = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dG
	aW = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[315]))) = aW
	if aW == 0 {
		goto a
	}
	l = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dK
	aX = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[320]))) = aX
	if aX == 0 {
		goto a
	}
	f = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dQ
	aY = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[321]))) = aY
	if aY == 0 {
		goto a
	}
	aZ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dR
	a0 = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[323]))) = a0
	if a0 == 0 {
		goto a
	}
	a1 = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dS
	a2 = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[325]))) = a2
	if a2 == 0 {
		goto a
	}
	g = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dY
	a3 = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[330]))) = a3
	if a3 == 0 {
		goto a
	}
	h = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d4
	a4 = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[332]))) = a4
	if a4 == 0 {
		goto a
	}
	c = m.G1
	gv = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[333])))
	*(*int64)(unsafe.Add(a, uint32(b))) = gv
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eb
	a5 = m.Env.PyTuple_FromArray(m, b, int32(9))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[335]))) = a5
	if a5 == 0 {
		goto a
	}
	a6 = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ec
	a7 = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[337]))) = a7
	if a7 == 0 {
		goto a
	}
	I = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ee
	a8 = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[339]))) = a8
	if a8 == 0 {
		goto a
	}
	J = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eg
	a9 = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[342]))) = a9
	if a9 == 0 {
		goto a
	}
	ba = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eh
	bb = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[344]))) = bb
	if bb == 0 {
		goto a
	}
	bc = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ei
	bd = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[346]))) = bd
	if bd == 0 {
		goto a
	}
	be = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ej
	bf = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[347]))) = bf
	if bf == 0 {
		goto a
	}
	bg = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ek
	bh = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[349]))) = bh
	if bh == 0 {
		goto a
	}
	i = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b))) = el
	em = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = em
	en = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eq
	bi = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[352]))) = bi
	if bi == 0 {
		goto a
	}
	bj = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b))) = er
	bk = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[354]))) = bk
	if bk == 0 {
		goto a
	}
	bl = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b))) = es
	bm = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[356]))) = bm
	if bm == 0 {
		goto a
	}
	bn = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b))) = et
	bo = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[357]))) = bo
	if bo == 0 {
		goto a
	}
	K = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ev
	bp = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[360]))) = bp
	if bp == 0 {
		goto a
	}
	n = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ez
	bq = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[361]))) = bq
	if bq == 0 {
		goto a
	}
	br = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eA
	bs = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[363]))) = bs
	if bs == 0 {
		goto a
	}
	L = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eC
	bt = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[364]))) = bt
	if bt == 0 {
		goto a
	}
	bu = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eD
	bv = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[366]))) = bv
	if bv == 0 {
		goto a
	}
	t = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eG
	bw = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[367]))) = bw
	if bw == 0 {
		goto a
	}
	N = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eI
	bx = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[369]))) = bx
	if bx == 0 {
		goto a
	}
	u = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eL
	by = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[370]))) = by
	if by == 0 {
		goto a
	}
	O = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eN
	bz = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[371]))) = bz
	if bz == 0 {
		goto a
	}
	bA = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eO
	bB = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[373]))) = bB
	if bB == 0 {
		goto a
	}
	P = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eQ
	bC = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[375]))) = bC
	if bC == 0 {
		goto a
	}
	e = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eX
	bD = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[378]))) = bD
	if bD == 0 {
		goto a
	}
	v = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e0
	bE = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[382]))) = bE
	if bE == 0 {
		goto a
	}
	bF = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e1
	bG = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[383]))) = bG
	if bG == 0 {
		goto a
	}
	Q = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e3
	bH = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[384]))) = bH
	if bH == 0 {
		goto a
	}
	w = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e4
	gw = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[386])))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = gw
	e5 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e5
	bI = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[388]))) = bI
	if bI == 0 {
		goto a
	}
	bJ = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e6
	bK = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[389]))) = bK
	if bK == 0 {
		goto a
	}
	bL = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e7
	bM = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[390]))) = bM
	if bM == 0 {
		goto a
	}
	bN = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e8
	bO = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[392]))) = bO
	if bO == 0 {
		goto a
	}
	o = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fc
	bP = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[393]))) = bP
	if bP == 0 {
		goto a
	}
	bQ = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fd
	bR = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[395]))) = bR
	if bR == 0 {
		goto a
	}
	p = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fh
	bS = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[397]))) = bS
	if bS == 0 {
		goto a
	}
	fi = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fi
	bT = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fj
	bU = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[398]))) = bU
	if bU == 0 {
		goto a
	}
	x = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fm
	bV = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[399]))) = bV
	if bV == 0 {
		goto a
	}
	R = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fo
	bW = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[401]))) = bW
	if bW == 0 {
		goto a
	}
	S = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fq
	bX = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[403]))) = bX
	if bX == 0 {
		goto a
	}
	T = m.G1
	gx = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[404])))
	*(*int64)(unsafe.Add(a, uint32(b))) = gx
	fr = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fr
	bY = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[406]))) = bY
	if bY == 0 {
		goto a
	}
	U = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ft
	bZ = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[407]))) = bZ
	if bZ == 0 {
		goto a
	}
	b0 = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[408])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fu
	b1 = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[409]))) = b1
	if b1 == 0 {
		goto a
	}
	fv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fv
	b2 = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fw
	b3 = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[411]))) = b3
	if b3 == 0 {
		goto a
	}
	V = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[408])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fy
	b4 = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[412]))) = b4
	if b4 == 0 {
		goto a
	}
	W = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fA
	b5 = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[415]))) = b5
	if b5 == 0 {
		goto a
	}
	b6 = m.G1
	gy = *(*int64)(unsafe.Add(a, uint32(b6)+uint32(_consts[413])))
	*(*int64)(unsafe.Add(a, uint32(b))) = gy
	b7 = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[416]))) = b7
	if b7 == 0 {
		goto a
	}
	b8 = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[417])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fB
	b9 = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[418]))) = b9
	if b9 == 0 {
		goto a
	}
	fC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fC
	ca = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fD
	cb = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[419]))) = cb
	if cb == 0 {
		goto a
	}
	fE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fE
	cc = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fF
	cd = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[420]))) = cd
	if cd == 0 {
		goto a
	}
	fG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fG
	ce = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fH
	cf = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[421]))) = cf
	if cf == 0 {
		goto a
	}
	fI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fI
	cg = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fJ
	ch = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[422]))) = ch
	if ch == 0 {
		goto a
	}
	fK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fK
	ci = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[423])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fL
	cj = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[424]))) = cj
	if cj == 0 {
		goto a
	}
	fM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fM
	ck = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[425])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fN
	cl = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[426]))) = cl
	if cl == 0 {
		goto a
	}
	fO = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fO
	cm = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[427])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fP
	cn = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[428]))) = cn
	if cn == 0 {
		goto a
	}
	fQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fQ
	co = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fR
	cp = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[429]))) = cp
	if cp == 0 {
		goto a
	}
	fS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fS
	cq = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fT
	cr = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[430]))) = cr
	if cr == 0 {
		goto a
	}
	fU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fU
	cs = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fV
	ct = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[431]))) = ct
	if ct == 0 {
		goto a
	}
	fW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fW
	cu = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[432])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fX
	cv = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[433]))) = cv
	if cv == 0 {
		goto a
	}
	fY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fY
	cw = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fZ
	cx = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[434]))) = cx
	if cx == 0 {
		goto a
	}
	j = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b))) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[436])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[437])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[438])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[439])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[440])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f5
	cy = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[441]))) = cy
	if cy == 0 {
		goto a
	}
	cz = m.G1
	gz = *(*int64)(unsafe.Add(a, uint32(cz)+uint32(_consts[442])))
	*(*int64)(unsafe.Add(a, uint32(b))) = gz
	cA = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[443]))) = cA
	if cA == 0 {
		goto a
	}
	f6 = m.G21
	*(*int32)(unsafe.Add(a, uint32(b))) = f6
	f7 = m.G1
	cB = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[444]))) = cB
	if cB == 0 {
		goto a
	}
	f8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = f8
	f9 = m.G1
	cC = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[445]))) = cC
	if cC == 0 {
		goto a
	}
	ga = m.G22
	*(*int32)(unsafe.Add(a, uint32(b))) = ga
	gb = m.G1
	cD = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[446]))) = cD
	if cD == 0 {
		goto a
	}
	X = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[447])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gd
	cE = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[449]))) = cE
	if cE == 0 {
		goto a
	}
	Y = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gf
	cF = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[451]))) = cF
	if cF == 0 {
		goto a
	}
	Z = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[452])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gh
	cG = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[453]))) = cG
	if cG == 0 {
		goto a
	}
	aa = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[454])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gj
	cH = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[455]))) = cH
	if cH == 0 {
		goto a
	}
	ab = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[447])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[456])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gl
	cI = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[457]))) = cI
	if cI == 0 {
		goto a
	}
	ac = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[456])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gn
	cJ = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[458]))) = cJ
	if cJ == 0 {
		goto a
	}
	ad = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[452])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[456])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gq
	cK = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[459]))) = cK
	if cK == 0 {
		goto a
	}
	ae = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[454])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[456])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gs
	cL = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[460]))) = cL
	if cL == 0 {
		goto a
	}
	cM = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[461])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gt
	cN = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[462]))) = cN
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
func Fn5252(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bo, ez, b, eA, aY, aZ, bp, eB, eC, F, ar, eD, eE, eF, as, bq int32
	var c, o, a0, br, V, eG, a1, G, eH, bs, a2, at, eI, eJ, eK, bt int32
	var bu, bv, a3, bw, eL, a4, p, q, bx, a5, eM, eN, eO, eP, eQ, by int32
	var au, eR, a6, w, eS, bz, W, bA, av, bB, eT, r, s, n, bC, bD int32
	var eU, eV, aw, bE, bF, eW, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP int32
	var bQ, bR, bS, eX, bT, eY, ax, ay, H, x, eZ, bU, e0, e1, e2, e3 int32
	var e4, a7, e5, bV, bW, a8, e6, bX, a9, bY, e7, e8, ba, bZ, e9, L int32
	var b0, fa, N, b1, b2, b3, az, b4, b5, fb, b6, fc, O, b7, b8, fd int32
	var X, b9, ca, aA, fe, cb, cc, ff, cd, ce, fg, P, cf, cg, fh, bb int32
	var fi, Y, ch, ci, fj, fk, fl, cj, d, fm, ck, fn, cl, fo, fp, cm int32
	var fq, fr, fs, ft, cn, co, Z, cp, cq, aa, cr, cs, e, ab, aB, ct int32
	var cu, cv, t, cw, fu, cx, cy, cz, bc, cA, ac, cB, bd, cC, ad, ae int32
	var cD, cE, cF, cG, aC, cH, cI, cJ, cK, cL, cM, Q, aD, aE, fv, fw int32
	var aF, cN, cO, cP, cQ, cR, cS, be, fx, fy, fz, fA, af, y, z, A int32
	var B, cT, aG, cU, cV, cW, cX, cY, cZ, I, aH, bf, fB, fC, fD, c0 int32
	var fE, u, fF, fG, aI, aJ, c1, c2, c3, c4, c5, ag, R, c6, S, c7 int32
	var c8, c9, da, fH, db, dc, aK, dd, de, df, dg, dh, di, dj, f, g int32
	var h, aL, dk, dl, dm, dn, do, dp, C, i, j, dq, aM, dr, ds, dt int32
	var aN, du, dv, dw, dx, fI, J, D, fJ, dy, fK, fL, fM, fN, fO, bg int32
	var dz, dA, bh, fP, dB, bi, dC, fQ, fR, bj, fS, T, dD, dE, fT, bk int32
	var fU, ah, dF, dG, fV, fW, fX, dH, k, fY, dI, fZ, dJ, f0, f1, dK int32
	var f2, f3, f4, f5, dL, dM, ai, dN, dO, aj, dP, dQ, l, ak, aO, dR int32
	var dS, dT, v, dU, f6, dV, dW, dX, bl, dY, al, dZ, bm, d0, am, an int32
	var d1, d2, d3, d4, aP, d5, d6, d7, d8, d9, ea, U, aQ, aR, f7, f8 int32
	var aS, eb, ec, ed, ee, ef, eg, bn, f9, ao, ap, eh, aT, ei, ej, ek int32
	var el, em, en, aU, eo, ep, aV, eq, er, aW, es, et, ga, E, K, eu int32
	var ev, aX, ew, ex, ey, aq int32
	var gb int64
	_, _, _, _, _, _ = eF, eK, eO, fw, fD, f8
	bo = 0
	ez = m.G0
	b = ez - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bo
	eA = m.G1
	gb = *(*int64)(unsafe.Add(a, uint32(eA)+uint32(_consts[463])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gb
	if l3 == bo {
		goto U
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aY < 0 {
		goto e
	}
	if aY == 0 {
		goto U
	}
	switch l2 {
	case 0:
		goto V
	case 1:
		goto av
	default:
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at + 37840
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at + 122704
	eI = m.G10
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_Format(m, eJ, at+122245, b+32)
	a = m.M
e:
	ey = m.G1
	Fn4944(m, ey+37776, 683, ey+3579)
	a = m.M
	aq = 0
g:
	m.G0 = b + 144
	return aq
W:
	bx = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	if bx != 0 {
		goto ax
	}
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a5 + 60839
	eM = m.G11
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_Format(m, eN, a5+61685, b)
	a = m.M
	f = c
	g = a5 + 3579
	h = 685
a:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aL == 0 {
		C = f
		i = g
		j = h
		goto d
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dk {
		C = f
		i = g
		j = h
		goto d
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dl
	if dl != 0 {
		C = f
		i = g
		j = h
		goto d
	}
	dm = aL
	dn = f
	do = g
	dp = h
ay:
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
	C = dn
	i = do
	j = dp
d:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dq
	aM = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aM == dq {
		goto m
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dr {
		goto m
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ds
	if ds != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
m:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dt
	aN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aN == dt {
		goto n
	}
	du = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < du {
		goto n
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dv
	if dv != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
n:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(V)+88))
	fI = m.G10
	if dx == dw {
		ao = i
		ap = j
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	D = *(*int32)(unsafe.Add(a, uint32(fI)))
	if J == D {
		goto o
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(fJ)+84))
	if dy&67108864 == 0 {
		goto az
	}
	fK = Fn5253(m, J, D)
	a = m.M
	bj = fK
X:
	if bj == 0 {
		ao = i
		ap = j
		goto h
	}
o:
	fS = m.G1
	Fn4944(m, fS+37776, j, i)
	a = m.M
	Fn5254(m, V, b+120, b+128, b+124)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(b)+128))
	dD = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dD {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = dD + 1
aA:
	dE = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[464])))
	bk = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[465])))
	fU = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, fT, bk, fU)
	a = m.M
	if ah == 0 {
		goto aB
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dF {
		k = ah
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = dF + 1
	k = ah
Y:
	fY = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[278])))
	fZ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(fZ)+64))
	if dJ == 0 {
		goto aC
	}
	f0 = m.G1
	f1 = m.Env.Py_EnterRecursiveCall(m, f0+12537)
	a = m.M
	if f1 != 0 {
		l = k
		goto b
	}
	dK = m.T0[dJ].(func(*base.Module, int32, int32, int32) int32)(m, k, dI, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dK != 0 {
		ai = dK
		goto Z
	}
	f2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f2 != 0 {
		l = k
		goto b
	}
	f3 = m.G1
	f4 = m.G16
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	m.Env.PyErr_SetString(m, f5, f3+50997)
	a = m.M
	l = k
b:
	ak = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aO
	if l == aO {
		goto p
	}
	dR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dR {
		goto p
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dS
	if dS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	dT = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	v = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(dT))) = dU
	if v == dU {
		goto aD
	}
	f6 = m.G5
	if v != f6 {
		goto aE
	}
aD:
	dV = 0
	if v == dV {
		goto q
	}
	dW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dW {
		goto q
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dX
	if dX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	d0 = 0
	am = d0
	an = d0
	d1 = dV
aF:
	Fn5254(m, ak, b+132, b+136, b+140)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < d2 {
		goto aa
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = d3
	if d3 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aa:
	d4 = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	aP = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d1
	if aP == 0 {
		goto r
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < d5 {
		goto r
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = d6
	if d6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
r:
	if an == 0 {
		goto s
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < d7 {
		goto s
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = d8
	if d8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
s:
	if am == 0 {
		goto t
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < d9 {
		goto t
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ea
	if ea != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
t:
	U = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aR == 0 {
		goto ab
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	if f7 == U {
		goto ab
	}
	f8 = m.Env.PyException_SetTraceback(m, aR, U)
	a = m.M
ab:
	aS = *(*int32)(unsafe.Add(a, uint32(ak)+88))
	*(*int32)(unsafe.Add(a, uint32(ak)+88)) = aR
	if aS == 0 {
		goto u
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eb {
		goto u
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ec
	if ec != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
u:
	if aQ == 0 {
		goto v
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ed {
		goto v
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ee
	if ee != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
v:
	if U == 0 {
		goto w
	}
	ef = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ef {
		goto w
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eg
	if eg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
w:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bn
	f9 = m.G1
	ao = f9 + 3579
	ap = 698
h:
	eh = *(*int32)(unsafe.Add(a, uint32(V)+92))
	aT = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = a4
	if aT == 0 {
		goto x
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ei {
		goto x
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ej
	if ej != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
x:
	if p == 0 {
		goto y
	}
	ek = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ek {
		goto y
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = el
	if el != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
y:
	if q == 0 {
		goto z
	}
	em = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < em {
		goto z
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = en
	if en != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aU == 0 {
		goto A
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eo {
		goto A
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ep
	if ep != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
A:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aV == 0 {
		goto B
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eq {
		goto B
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = er
	if er != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
B:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aW == 0 {
		goto C
	}
	es = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < es {
		goto C
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = et
	if et != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
C:
	ga = m.G1
	Fn4944(m, ga+37776, ap, ao)
	a = m.M
	E = 0
	K = C
i:
	eu = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eu {
		goto ac
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ev
	if ev != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ac:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aX == 0 {
		aq = E
		goto g
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ew {
		aq = E
		goto g
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ex
	if ex != 0 {
		aq = E
		goto g
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	aq = E
	goto g
aG:
	bv = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bv {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bv + 1
aH:
	a3 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bw {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bw + 1
aI:
	eL = m.Env.PyException_GetTraceback(m, G)
	a = m.M
	a4 = G
	p = a3
	q = eL
	goto W
aJ:
	if F == 0 {
		goto e
	}
	bt = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bt {
		goto e
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bu
	if bu != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto e
D:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = br + 1
aK:
	V = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(V)+92))
	a1 = eG
aL:
	G = *(*int32)(unsafe.Add(a, uint32(a1)))
	if G == 0 {
		goto aM
	}
	eH = m.G5
	if G != eH {
		goto aG
	}
aM:
	bs = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if bs != 0 {
		a1 = bs
		goto aL
	}
	a2 = 0
	a4 = a2
	p = a2
	q = a2
	goto W
U:
	if l2 != 1 {
		goto aw
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bq {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bq + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = as
	c = as
	goto D
V:
	eB = m.G1
	eC = Fn5146(m, l3, l1+l2<<2, b+96, b+92, l2, aY, eB+37840)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if eC < 0 {
		goto aJ
	}
	if l2 != 0 {
		c = F
		goto D
	}
	if F != 0 {
		c = F
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar + 37840
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar + 122704
	eD = m.G10
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_Format(m, eE, ar+122245, b+64)
	a = m.M
	goto e
av:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bp = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bp {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bp + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aZ
	goto V
ax:
	eP = m.G30
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = *(*int32)(unsafe.Add(a, uint32(eQ)+84))
	if bx != eP {
		goto aP
	}
	if by&134217728 == 0 {
		goto aQ
	}
	au = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eR = *(*int32)(unsafe.Add(a, uint32(au)+92))
	a6 = eR
aR:
	w = *(*int32)(unsafe.Add(a, uint32(a6)))
	if w == 0 {
		goto aS
	}
	eS = m.G5
	if w != eS {
		goto aT
	}
aS:
	bz = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	if bz != 0 {
		a6 = bz
		goto aR
	}
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = W
	r = W
	s = W
	n = W
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bC + 1
aV:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bD
	eU = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[466])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	aw = m.Env.PyObject_VectorcallMethod(m, eV, b+96, int32(-2147483647), bD)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bE {
		goto ad
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bF
	if bF != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ad:
	eW = m.G1
	if aw == 0 {
		goto aW
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bG {
		goto ae
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bH
	if bH != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ae:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bI
	if s == bI {
		goto E
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bJ {
		goto E
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bK
	if bK != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
E:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bL
	if r == bL {
		goto F
	}
	bM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bM {
		goto F
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bN
	if bN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
F:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bO
	if n == bO {
		goto G
	}
	bP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bP {
		goto G
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bQ
	if bQ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	I = aw
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	aH = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	if aH != 0 {
		goto aY
	}
	bf = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bf + 35667
	fB = m.G11
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = m.Env.PyErr_Format(m, fC, bf+61685, b+16)
	a = m.M
	db = bf + 3579
aZ:
	f = I
	g = db
	h = 696
	goto a
f:
	cT = *(*int32)(unsafe.Add(a, uint32(au)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = af
	if aG == 0 {
		goto H
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cU {
		goto H
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cV
	if cV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
H:
	if A == 0 {
		goto I
	}
	cW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cW {
		goto I
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cX
	if cX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
I:
	if B == 0 {
		f = c
		g = y
		h = z
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cY {
		f = c
		g = y
		h = z
		goto a
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cZ
	if cZ != 0 {
		f = c
		g = y
		h = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	f = c
	g = y
	h = z
	goto a
j:
	fg = m.G1
	Fn4944(m, fg+37776, ax, ay)
	a = m.M
	Fn5254(m, au, b+128, b+124, b+120)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cf = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cf {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cf + 1
a0:
	cg = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[464])))
	bb = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[465])))
	fi = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, fh, bb, fi)
	a = m.M
	if Y == 0 {
		goto a1
	}
	ch = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ch {
		d = Y
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ch + 1
	d = Y
af:
	fm = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[273])))
	fn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(fn)+64))
	if cl == 0 {
		goto a2
	}
	fo = m.G1
	fp = m.Env.Py_EnterRecursiveCall(m, fo+12537)
	a = m.M
	if fp != 0 {
		e = d
		goto c
	}
	cm = m.T0[cl].(func(*base.Module, int32, int32, int32) int32)(m, d, ck, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cm != 0 {
		Z = cm
		goto ag
	}
	fq = m.Env.PyErr_Occurred(m)
	a = m.M
	if fq != 0 {
		e = d
		goto c
	}
	fr = m.G1
	fs = m.G16
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	m.Env.PyErr_SetString(m, ft, fr+50997)
	a = m.M
	e = d
c:
	ab = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aB
	if e == aB {
		goto J
	}
	ct = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ct {
		goto J
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cu
	if cu != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	cv = *(*int32)(unsafe.Add(a, uint32(ab)+92))
	t = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(cv))) = cw
	if t == cw {
		goto a3
	}
	fu = m.G5
	if t != fu {
		goto a4
	}
a3:
	cx = 0
	if t == cx {
		goto K
	}
	cy = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cy {
		goto K
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cz
	if cz != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
K:
	cC = 0
	ad = cC
	ae = cC
	cD = cx
a5:
	Fn5254(m, ab, b+116, b+112, b+108)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cE {
		goto ah
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cF
	if cF != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ah:
	cG = *(*int32)(unsafe.Add(a, uint32(ab)+92))
	aC = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cD
	if aC == 0 {
		goto L
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cH {
		goto L
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cI
	if cI != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
L:
	if ae == 0 {
		goto M
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cJ {
		goto M
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cK
	if cK != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
M:
	if ad == 0 {
		goto N
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cL {
		goto N
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cM
	if cM != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
N:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aE == 0 {
		goto ai
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aE)+20))
	if fv == Q {
		goto ai
	}
	fw = m.Env.PyException_SetTraceback(m, aE, Q)
	a = m.M
ai:
	aF = *(*int32)(unsafe.Add(a, uint32(ab)+88))
	*(*int32)(unsafe.Add(a, uint32(ab)+88)) = aE
	if aF == 0 {
		goto O
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cN {
		goto O
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cO
	if cO != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
O:
	if aD == 0 {
		goto P
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cP {
		goto P
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cQ
	if cQ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
P:
	if Q == 0 {
		goto Q
	}
	cR = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cR {
		goto Q
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cS
	if cS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Q:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = be
	fx = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(b)+132))
	fz = *(*int32)(unsafe.Add(a, uint32(b)+136))
	fA = *(*int32)(unsafe.Add(a, uint32(b)+140))
	af = fz
	y = fx + 3579
	z = 690
	A = fA
	B = fy
	goto f
aP:
	if by&268435456 == 0 {
		goto a6
	}
	I = c
	goto aX
aQ:
	bZ = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[465])))
	L = Fn4925(m, e9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = L
	if L != 0 {
		goto a7
	}
	C = c
	i = bZ + 3579
	j = 692
	goto d
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = w
	bA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bA {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bA + 1
a8:
	av = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = av
	bB = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bB {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bB + 1
a9:
	eT = m.Env.PyException_GetTraceback(m, w)
	a = m.M
	r = w
	s = av
	n = eT
	goto aU
aW:
	bR = 688
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bS
	eX = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(au)+88))
	eY = m.G58
	if bT == 0 {
		af = r
		y = eX + 3579
		z = bR
		A = s
		B = n
		goto f
	}
	if aw != 0 {
		goto ba
	}
	ax = 688
bb:
	if aw != 0 {
		goto bc
	}
	ay = eW + 3579
bd:
	H = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	x = *(*int32)(unsafe.Add(a, uint32(eY)))
	if H == x {
		goto j
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(eZ)+84))
	if bU&67108864 == 0 {
		goto be
	}
	e0 = Fn5253(m, H, x)
	a = m.M
	ba = e0
aj:
	if ba != 0 {
		goto j
	}
	af = r
	y = ay
	z = ax
	A = s
	B = n
	goto f
ba:
	ax = 0
	goto bb
bc:
	ay = 0
	goto bd
be:
	e1 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+84))
	if -1 < e2 {
		goto k
	}
	if -1 < bU {
		goto k
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if e3&1073741824 == 0 {
		goto k
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if e4&64 == 0 {
		goto k
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(H)+172))
	if a7 == 0 {
		goto bf
	}
	e5 = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	if 1 <= bV {
		goto bg
	}
	af = r
	y = e5 + 3579
	z = bR
	A = s
	B = n
	goto f
k:
	e8 = m.Env.PyErr_GivenExceptionMatches(m, H, x)
	a = m.M
	ba = e8
	goto aj
bf:
	a9 = H
bh:
	if a9 == 0 {
		goto bi
	}
	bY = *(*int32)(unsafe.Add(a, uint32(a9)+128))
	if bY == x {
		goto j
	}
	a9 = bY
	goto bh
bg:
	bW = bV
	a8 = a7 + 16
bj:
	e6 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if e6 == x {
		goto j
	}
	bX = bW + -1
	if bX != 0 {
		bW = bX
		a8 = a8 + 4
		goto bj
	}
	af = r
	y = ay
	z = ax
	A = s
	B = n
	goto f
bi:
	e7 = m.G15
	ba = base.B2i32(x == e7)
	goto aj
a7:
	b0 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[275])))
	N = Fn4980(m, L, fa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = N
	b1 = 692
	if N == 0 {
		f = c
		g = b0 + 3579
		h = b1
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b2 {
		goto ak
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b3
	if b3 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ak:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = az
	Fn4979(m, N, az, az, az)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b4 {
		goto al
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b5
	if b5 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	fb = m.G1
	f = c
	g = fb + 3579
	h = b1
	goto a
a6:
	b6 = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[465])))
	O = Fn4925(m, fc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = O
	if O == 0 {
		f = c
		g = b6 + 3579
		h = 694
		goto a
	}
	b7 = 694
	b8 = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[278])))
	X = Fn4980(m, O, fd)
	a = m.M
	if X == 0 {
		C = c
		i = b8 + 3579
		j = b7
		goto d
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b9 {
		goto am
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ca
	if ca != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
am:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aA
	Fn4979(m, X, aA, aA, aA)
	a = m.M
	fe = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(X)))
	if !(cb <= 1073741823) {
		C = c
		i = fe + 3579
		j = b7
		goto d
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cc
	ff = m.G1
	cd = ff + 3579
	ce = 694
	if cc != 0 {
		C = c
		i = cd
		j = ce
		goto d
	}
	dm = X
	dn = c
	do = cd
	dp = ce
	goto ay
a1:
	ci = m.Env.PyErr_Occurred(m)
	a = m.M
	if ci == 0 {
		goto an
	}
	fj = m.G13
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = m.Env.PyErr_GivenExceptionMatches(m, ci, fk)
	a = m.M
	if fl != 0 {
		goto bk
	}
	e = 0
	goto c
an:
	cj = Fn4947(m, bb)
	a = m.M
	if cj != 0 {
		d = cj
		goto af
	}
	e = 0
	goto c
bk:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto an
ag:
	cp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cp {
		goto ao
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cq
	if cq != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ao:
	aa = 0
	Fn4979(m, Z, aa, aa, P)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cr {
		e = aa
		goto c
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cs
	if cs != 0 {
		e = aa
		goto c
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	e = aa
	goto c
a2:
	cn = 0
	co = m.Env.PyObject_Call(m, d, ck, cn)
	a = m.M
	if co == cn {
		e = d
		goto c
	}
	Z = co
	goto ag
a4:
	bc = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cA {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cA + 1
bl:
	ac = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if ac != 0 {
		goto bm
	}
	bd = 0
ap:
	ad = bd
	ae = bc
	cD = t
	goto a5
bm:
	cB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cB {
		bd = ac
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cB + 1
	bd = ac
	goto ap
bn:
	dc = *(*int32)(unsafe.Add(a, uint32(V)+92))
	aK = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = a4
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dd
	if aK == dd {
		goto R
	}
	de = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < de {
		goto R
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = df
	if df != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
R:
	if p == 0 {
		goto S
	}
	dg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dg {
		goto S
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dh
	if dh != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
S:
	if q != 0 {
		goto bo
	}
	E = S
	K = I
	goto i
aY:
	c0 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < c0 {
		u = aH
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = c0 + 1
	fE = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	u = fE
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = u
	fF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fG = m.G27
	if fF == fG {
		goto bq
	}
	c5 = -2147483647
	ag = u
	R = 0
	c6 = b + 100
br:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	S = Fn4931(m, ag, c6, c5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = S
	if R == 0 {
		goto T
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c7 {
		goto T
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = c8
	if c8 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c9 {
		goto aq
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = da
	if da != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	fH = m.G1
	if S != 0 {
		goto bn
	}
	db = fH + 3579
	goto aZ
bq:
	aI = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < c1 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = c1 + 1
bs:
	c2 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < c2 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = c2 + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aJ
	c3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c3 {
		goto ar
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c4
	if c4 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ar:
	c5 = 2
	ag = aJ
	R = aI
	c6 = b + 96
	goto br
bo:
	di = *(*int32)(unsafe.Add(a, uint32(q)))
	if !(di <= 1073741823) {
		E = S
		K = I
		goto i
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dj
	if dj != 0 {
		E = S
		K = I
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	E = S
	K = I
	goto i
az:
	fL = *(*int32)(unsafe.Add(a, uint32(J)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+84))
	if -1 < fM {
		goto l
	}
	if -1 < dy {
		goto l
	}
	fN = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if fN&1073741824 == 0 {
		goto l
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(D)+87)))
	if fO&64 == 0 {
		goto l
	}
	bg = *(*int32)(unsafe.Add(a, uint32(J)+172))
	if bg == 0 {
		goto bu
	}
	dz = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	if dz < 1 {
		ao = i
		ap = j
		goto h
	}
	dA = dz
	bh = bg + 16
bv:
	fP = *(*int32)(unsafe.Add(a, uint32(bh)))
	if fP == D {
		goto o
	}
	dB = dA + -1
	if dB == 0 {
		ao = i
		ap = j
		goto h
	}
	dA = dB
	bh = bh + 4
	goto bv
l:
	fR = m.Env.PyErr_GivenExceptionMatches(m, J, D)
	a = m.M
	bj = fR
	goto X
bu:
	bi = J
bw:
	if bi == 0 {
		goto bx
	}
	dC = *(*int32)(unsafe.Add(a, uint32(bi)+128))
	if dC != D {
		bi = dC
		goto bw
	}
	goto o
bx:
	fQ = m.G15
	bj = base.B2i32(D == fQ)
	goto X
aB:
	dG = m.Env.PyErr_Occurred(m)
	a = m.M
	if dG == 0 {
		goto as
	}
	fV = m.G13
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = m.Env.PyErr_GivenExceptionMatches(m, dG, fW)
	a = m.M
	if fX != 0 {
		goto by
	}
	l = 0
	goto b
as:
	dH = Fn4947(m, bk)
	a = m.M
	if dH != 0 {
		k = dH
		goto Y
	}
	l = 0
	goto b
by:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto as
Z:
	dN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dN {
		goto at
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dO
	if dO != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
at:
	aj = 0
	Fn4979(m, ai, aj, aj, T)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dP {
		l = aj
		goto b
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dQ
	if dQ != 0 {
		l = aj
		goto b
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	l = aj
	goto b
aC:
	dL = 0
	dM = m.Env.PyObject_Call(m, k, dI, dL)
	a = m.M
	if dM == dL {
		l = k
		goto b
	}
	ai = dM
	goto Z
aE:
	bl = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dY {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = dY + 1
bz:
	al = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if al != 0 {
		goto bA
	}
	bm = 0
au:
	am = bm
	an = bl
	d1 = v
	goto aF
bA:
	dZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dZ {
		bm = al
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dZ + 1
	bm = al
	goto au
}
func Fn5755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	fR = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[467])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fR
	ia = *(*int64)(unsafe.Add(a, uint32(cs)+uint32(_consts[468])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 20833
	f4 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aw
	}
	cI = T + 6388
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
	cK = T + 27185
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cK
	f5 = m.G10
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = m.Env.PyErr_Format(m, f6, T+122245, b)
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
	Fn5641(m, cN+20800, 201, cN+2561)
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
	Fn5641(m, fG+20800, bH, fG+2561)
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
	f9 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[471])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[472])))
	gb = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[473])))
	U = Fn5630(m, ga, b+96, 1, gb, 2)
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
	bk = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[469])))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[470])))
	if cF < 1 {
		goto G
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(bk)+16))
	if f2 != 16 {
		goto G
	}
	cG = m.G1
	cH = cF + -1
	*(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[470]))) = cH
	aD = *(*int32)(unsafe.Add(a, uint32(cG+950052+cH<<2)+1196))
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
	fT = Fn5725(m, l3, l1+l2<<2, b+96, b+56, l2, bL, fS+20833)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bh + 20833
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bh + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bh + 122704
	fX = m.G10
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = m.Env.PyErr_Format(m, fY, bh+122245, b+32)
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
	cI = T + 6849
	goto ax
ay:
	cJ = 1
	goto az
aA:
	cK = T + 122704
	goto aB
aE:
	bm = 0
	gc = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[471])))
	t = Fn5631(m, U, gd)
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
	Fn5641(m, fB+20800, bF, fB+2561)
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
	c6 = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[475])))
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
	bT = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[474])))
	c2 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < c2 {
		c3 = bT
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = c2 + 1
	gg = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[474])))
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
	gp = m.G26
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
	gC = m.G26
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
	dc = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[475])))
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
	gq = m.G24
	if bW != gq {
		goto a5
	}
	gr = m.G24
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
	gu = m.G25
	if bW == gu {
		gv = m.G25
		gw = *(*int32)(unsafe.Add(a, uint32(gv)+44))
		gx = m.T0[gw].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		bn = gx
		goto N
	}
	gy = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[476])))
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
	gD = m.G24
	if bY != gD {
		goto a7
	}
	gE = m.G24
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
	gH = m.G25
	if bY == gH {
		gI = m.G25
		gJ = *(*int32)(unsafe.Add(a, uint32(gI)+44))
		gK = m.T0[gJ].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		bp = gK
		goto O
	}
	gL = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[476])))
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
	gS = m.G26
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
	g5 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[477])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[478])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[479])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[480])))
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
	e = Fn5741(m, b+96, bu, g9+ha+hb+98, dj<<(uint(b3)%32)>>(uint(b4)%32)+int32(uint32(dj)>>(uint(b5)%32))&bu|(di<<(uint(b3)%32)>>(uint(b4)%32)+int32(uint32(di)>>(uint(b5)%32))&bu)|(dk<<(uint(b3)%32)>>(uint(b4)%32)+int32(uint32(dk)>>(uint(b5)%32))&bu))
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
	gT = m.G24
	if b0 != gT {
		goto bc
	}
	gU = m.G24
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
	gX = m.G25
	if b0 == gX {
		gY = m.G25
		gZ = *(*int32)(unsafe.Add(a, uint32(gY)+44))
		g0 = m.T0[gZ].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		br = g0
		goto Q
	}
	g1 = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[476])))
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
	Fn5641(m, ff+20800, D, ff+2561)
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
	hw = m.G27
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
	hx = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[481])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hx
	v = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[482])))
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
	hc = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[483])))
	hd = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[484])))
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
	hf = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[485])))
	hg = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[486])))
	hh = m.Env.PyDict_SetItem(m, q, hf, hg)
	a = m.M
	if hh < dv {
		goto R
	}
	aF = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[487])))
	hj = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[488])))
	hk = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[489])))
	hl = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[490])))
	d = Fn5639(m, aF+814684, hi, g, hj, hk, hl)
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
	hm = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[489])))
	b6 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[491])))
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
	hr = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[492])))
	hs = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[488])))
	ht = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[489])))
	hu = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[493])))
	V = Fn5639(m, aI+814700, hr, b7, hs, ht, hu)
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
	ho = m.G13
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
	dA = Fn5644(m, b6)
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
	W = Fn5756(m, d, V)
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
	e5 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[494])))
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
	d4 = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[495])))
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
	hC = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[489])))
	cc = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[496])))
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
	hH = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[492])))
	hI = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[488])))
	hJ = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[489])))
	hK = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[497])))
	Y = Fn5639(m, aK+814716, hH, cd, hI, hJ, hK)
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
	hE = m.G13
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
	ed = Fn5644(m, cc)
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
	Z = Fn5756(m, d, Y)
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
	hM = m.G27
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
	hN = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[481])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[498])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hO
	y = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[499])))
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
	eA = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[500])))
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
	hT = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[489])))
	cj = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[496])))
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
	hY = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[492])))
	hZ = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[488])))
	h0 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[489])))
	h1 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[501])))
	ab = Fn5639(m, aM+814732, hY, eK, hZ, h0, h1)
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
	hV = m.G13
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
	eJ = Fn5644(m, cj)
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
	ac = Fn5756(m, d, ab)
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
	h3 = m.G27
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
	h4 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[481])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[502])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h5
	B = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[499])))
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
func Fn8364(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, dO, b, dP, aw, ax, a5, dQ, dR, C, ao, dS, dT, dU, ap, a6 int32
	var c, a7, dV, dW, a8, dX, dY, aq, dZ, d0, d1, a9, ba, d2, f, ay int32
	var d3, R, d4, d5, az, d6, d7, d8, u, d9, ea, eb, ec, ed, aA, bb int32
	var bc, ee, S, bd, be, bf, ef, aB, eg, T, bg, bh, eh, ei, ej, bi int32
	var v, ek, bj, el, bk, em, en, w, bl, bm, eo, ep, aC, aD, bn, bo int32
	var bp, bq, U, br, H, bs, o, bt, bu, bv, bw, eq, er, es, et, bx int32
	var aE, by, bz, bA, bB, eu, ev, bC, ew, ex, bD, ey, aF, ez, V, bE int32
	var bF, eA, eB, eC, bG, eD, g, eE, W, eF, eG, aG, eH, eI, eJ, bH int32
	var x, eK, eL, eM, eN, eO, aH, bI, bJ, eP, X, bK, bL, bM, eQ, aI int32
	var eR, Y, bN, bO, eS, eT, eU, bP, bQ, eV, eW, bR, eX, eY, eZ, h int32
	var e0, Z, e1, e2, aJ, e3, e4, e5, bS, y, e6, e7, e8, e9, fa, aK int32
	var bT, bU, fb, aa, bV, bW, bX, fc, aL, fd, ab, bY, bZ, fe, ff, fg int32
	var b0, b1, fh, fi, b2, fj, fk, fl, i, fm, ac, fn, fo, aM, fp, fq int32
	var fr, b3, z, fs, ft, fu, fv, fw, aN, b4, b5, fx, ad, b6, b7, b8 int32
	var fy, aO, fz, ae, b9, ca, fA, fB, fC, cb, cc, fD, fE, cd, fF, fG int32
	var fH, j, fI, af, fJ, fK, fL, aP, fM, fN, fO, fP, fQ, fR, fS, fT int32
	var ce, cf, D, cg, ch, p, ci, fU, fV, cj, fW, fX, fY, I, fZ, f0 int32
	var aQ, aR, ck, cl, cm, cn, co, ag, J, cp, cq, cr, cs, ct, cu, cv int32
	var cw, e, f1, cx, f2, cy, f3, f4, k, aS, f5, cz, f6, cA, aT, f7 int32
	var f8, cB, f9, ga, gb, gc, cC, q, cD, cE, gd, ge, gf, gg, cF, cG int32
	var cH, cI, cJ, gh, gi, cK, gj, cL, gk, gl, aU, gm, cM, gn, gp, aV int32
	var ah, gq, gr, aW, aX, cN, cO, cP, cQ, cR, K, cS, ai, cT, cU, cV int32
	var cW, cX, cY, cZ, l, c0, gs, gt, c1, gu, gv, gw, E, c2, aj, c3 int32
	var c4, gx, gy, aY, aZ, c5, c6, c7, c8, c9, L, ak, da, db, dc, dd int32
	var de, df, dg, dh, r, di, gz, gA, dj, gB, gC, gD, N, ar, as, dk int32
	var dl, gE, gF, a0, a1, dm, dn, do, dp, dq, al, O, dr, ds, dt, du int32
	var dv, dw, dx, dy, s, t, dz, dA, at, am, au, dB, dC, F, P, Q int32
	var dD, dE, dF, A, B, G, dG, dH, dI, dJ, a2, a3, d, dK, n, av int32
	var dL, dM, dN, an int32
	var gG int64
	_, _ = dU, d1
	a4 = 0
	dO = m.G0
	b = dO - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a4
	dP = m.G1
	gG = *(*int64)(unsafe.Add(a, uint32(dP)+uint32(_consts[503])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gG
	if l3 == a4 {
		goto z
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aw < 0 {
		goto d
	}
	if aw == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto aC
	default:
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 82488
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq + 122704
	dZ = m.G10
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_Format(m, d0, aq+122245, b)
	a = m.M
d:
	dN = m.G1
	Fn8000(m, dN+82467, 3265, dN+3548)
	a = m.M
	an = 0
e:
	m.G0 = b + 64
	return an
B:
	ay = 3272
	if f == 0 {
		d = ay
		goto a
	}
	d3 = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[505])))
	d4 = m.G5
	if R != d4 {
		goto aE
	}
	d5 = m.G5
	if f != d5 {
		goto f
	}
	S = 1
g:
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bd {
		goto C
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = be
	if be != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	if S != 0 {
		goto D
	}
	bf = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[506])))
	aB = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[507])))
	eg = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, ef, aB, eg)
	a = m.M
	if T == 0 {
		goto aF
	}
	bg = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bg {
		v = T
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bg + 1
	v = T
E:
	ek = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[508])))
	el = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(el)+72))
	if bk == 0 {
		goto aG
	}
	em = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, v, bj)
	a = m.M
	w = em
aH:
	if w != 0 {
		goto aI
	}
	at = 0
	am = v
	au = 3272
F:
	dB = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dB {
		goto G
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dC
	if dC != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
G:
	if at == 0 {
		d = au
		goto a
	}
	F = at
	P = au
	Q = 0
h:
	dD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dD {
		goto H
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dE
	if dE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
H:
	dF = 0
	if Q == dF {
		d = P
		goto a
	}
	A = dF
	B = P
	G = Q
i:
	dG = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dG {
		goto I
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dH
	if dH != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
I:
	if A == 0 {
		d = B
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dI {
		d = B
		goto a
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dJ
	if dJ != 0 {
		d = B
		goto a
	}
	a2 = A
	a3 = B
J:
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	d = a3
a:
	dK = m.G1
	Fn8000(m, dK+82467, d, dK+3548)
	a = m.M
	n = 0
c:
	av = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if av == 0 {
		an = n
		goto e
	}
	dL = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dL {
		an = n
		goto e
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dM
	if dM != 0 {
		an = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	an = n
	goto e
aJ:
	d2 = m.Env.PyObject_GetItem(m, c, a8)
	a = m.M
	f = d2
	goto B
aK:
	if C == 0 {
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a9 {
		goto d
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ba
	if ba != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto d
r:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dV = m.G9
	dW = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[504])))
	if a7 == dV {
		goto aL
	}
	dX = m.G33
	if a7 != dX {
		goto aJ
	}
aL:
	dY = Fn8158(m, c, a8)
	a = m.M
	f = dY
	goto B
z:
	if l2 != 1 {
		goto aD
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < a6 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = a6 + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	c = ap
	goto r
A:
	dQ = m.G1
	dR = Fn8137(m, l3, l1+l2<<2, b+56, b+52, l2, aw, dQ+82488)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if dR < 0 {
		goto aK
	}
	if l2 != 0 {
		c = C
		goto r
	}
	if C != 0 {
		c = C
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao + 82488
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao + 122704
	dS = m.G10
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, ao+122245, b+32)
	a = m.M
	goto d
aC:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a5 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a5 + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ax
	goto A
b:
	dz = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dz {
		d = t
		goto a
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dA
	if dA == 0 {
		a2 = s
		a3 = t
		goto J
	}
	d = t
	goto a
aO:
	gE = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gF = m.G27
	if gE == gF {
		goto aP
	}
	dq = b + 60
	al = r
	O = 0
	dr = -2147483647
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	ds = Fn7993(m, al, dq, dr)
	a = m.M
	if O == 0 {
		goto s
	}
	dt = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dt {
		goto s
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = du
	if du != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
s:
	dv = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dv {
		goto K
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dw
	if dw != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
K:
	dx = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dx {
		goto L
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dy
	if dy != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
L:
	if ds != 0 {
		n = ds
		goto c
	}
	d = 3273
	goto a
M:
	dk = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dk {
		d = as
		goto a
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dl
	if dl != 0 {
		d = as
		goto a
	}
	a2 = ar
	a3 = as
	goto J
t:
	di = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gz = m.G9
	gA = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[509])))
	if di == gz {
		goto aR
	}
	gB = m.G33
	if di != gB {
		goto aS
	}
aR:
	gC = Fn8158(m, c, dj)
	a = m.M
	N = gC
aT:
	if N != 0 {
		goto aO
	}
	ar = r
	as = 3273
	goto M
N:
	if g != 0 {
		goto aU
	}
	d = 3274
	goto a
aV:
	eD = m.Env.PyObject_GetItem(m, c, bC)
	a = m.M
	g = eD
	goto N
D:
	bD = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[506])))
	aF = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[510])))
	ez = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, ey, aF, ez)
	a = m.M
	if V == 0 {
		goto aW
	}
	bE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bE {
		r = V
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bE + 1
	r = V
	goto t
O:
	bz = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bz {
		goto P
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bA
	if bA != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	if by != 0 {
		goto D
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eu = m.G9
	ev = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[504])))
	if bB == eu {
		goto aX
	}
	ew = m.G33
	if bB != ew {
		goto aV
	}
aX:
	ex = Fn8158(m, c, bC)
	a = m.M
	g = ex
	goto N
u:
	s = aE
	t = 3272
	goto b
aY:
	ee = m.Env.PyUnicode_Equal(m, f, R)
	a = m.M
	S = base.B2i32(ee != 0)
	goto g
f:
	u = m.Env.PyObject_RichCompare(m, f, R, int32(2))
	a = m.M
	if u == 0 {
		aE = f
		goto u
	}
	d9 = m.G22
	if u == d9 {
		goto Q
	}
	ea = m.G21
	if u == ea {
		goto Q
	}
	eb = m.G5
	if u != eb {
		goto aZ
	}
Q:
	ec = m.G22
	aA = base.B2i32(u == ec)
a0:
	bb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bb {
		goto R
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bc
	if bc != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
R:
	if 0 <= aA {
		S = aA
		goto g
	}
	aE = f
	goto u
aE:
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d6 = m.G25
	if az == d6 {
		goto f
	}
	d7 = m.G24
	if az != d7 {
		goto a1
	}
	if f != R {
		goto f
	}
	S = 1
	goto g
a1:
	d8 = m.G26
	if az != d8 {
		goto f
	}
	if f != R {
		goto aY
	}
	S = 1
	goto g
aZ:
	ed = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	aA = ed
	goto a0
aF:
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto a2
	}
	eh = m.G13
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_GivenExceptionMatches(m, bh, ei)
	a = m.M
	if ej == 0 {
		d = ay
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a2:
	bi = Fn8003(m, aB)
	a = m.M
	if bi == 0 {
		d = ay
		goto a
	}
	v = bi
	goto E
aG:
	en = m.Env.PyObject_GetAttr(m, v, bj)
	a = m.M
	w = en
	goto aH
aI:
	bl = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bl {
		goto S
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bm
	if bm != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
S:
	eo = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ep = m.G27
	if eo == ep {
		goto a3
	}
	U = w
	br = b + 60
	H = 0
	bs = -2147483647
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	o = Fn7993(m, U, br, bs)
	a = m.M
	if H == 0 {
		goto v
	}
	bt = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bt {
		goto v
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bu
	if bu != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
v:
	bv = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bv {
		goto T
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bw
	if bw != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
T:
	if o != 0 {
		goto a5
	}
	d = 3272
	goto a
a3:
	aC = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bn {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bn + 1
a6:
	bo = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bo {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bo + 1
a7:
	bp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bp {
		goto U
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bq
	if bq != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
U:
	U = aC
	br = b + 56
	H = aD
	bs = 2
	goto a4
a5:
	eq = m.G22
	if o == eq {
		goto V
	}
	er = m.G21
	if o == er {
		goto V
	}
	es = m.G5
	if o != es {
		goto a8
	}
V:
	et = m.G22
	by = base.B2i32(o == et)
	goto O
a8:
	bx = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= bx {
		by = bx
		goto O
	}
	aE = o
	goto u
aW:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto W
	}
	eA = m.G13
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_GivenExceptionMatches(m, bF, eB)
	a = m.M
	if eC != 0 {
		goto a9
	}
	d = 3273
	goto a
W:
	bG = Fn8003(m, aF)
	a = m.M
	if bG != 0 {
		r = bG
		goto t
	}
	d = 3273
	goto a
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
aU:
	eE = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[511])))
	eF = m.G5
	if W != eF {
		goto ba
	}
	eG = m.G5
	if g != eG {
		goto j
	}
	X = 1
k:
	bK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bK {
		goto X
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bL
	if bL != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
X:
	if X == 0 {
		goto bb
	}
	bM = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[506])))
	aI = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[510])))
	eR = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, eQ, aI, eR)
	a = m.M
	if Y == 0 {
		goto bc
	}
	bN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bN {
		l = Y
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bN + 1
	l = Y
Y:
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gs = m.G9
	gt = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[512])))
	if c0 == gs {
		goto bd
	}
	gu = m.G33
	if c0 != gu {
		goto be
	}
bd:
	gv = Fn8158(m, c, c1)
	a = m.M
	E = gv
bf:
	c2 = 3275
	if E != 0 {
		goto bg
	}
	at = 0
	am = l
	au = c2
	goto F
bh:
	eP = m.Env.PyUnicode_Equal(m, g, W)
	a = m.M
	X = base.B2i32(eP != 0)
	goto k
j:
	bH = 3274
	x = m.Env.PyObject_RichCompare(m, g, W, int32(2))
	a = m.M
	if x == 0 {
		s = g
		t = bH
		goto b
	}
	eK = m.G22
	if x == eK {
		goto Z
	}
	eL = m.G21
	if x == eL {
		goto Z
	}
	eM = m.G5
	if x != eM {
		goto bi
	}
Z:
	eN = m.G22
	aH = base.B2i32(x == eN)
bj:
	bI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bI {
		goto aa
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bJ
	if bJ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aa:
	if aH < 0 {
		s = g
		t = bH
		goto b
	}
	X = aH
	goto k
ba:
	aG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eH = m.G25
	if aG == eH {
		goto j
	}
	eI = m.G24
	if aG != eI {
		goto bk
	}
	if g != W {
		goto j
	}
	X = 1
	goto k
bk:
	eJ = m.G26
	if aG != eJ {
		goto j
	}
	if g != W {
		goto bh
	}
	X = 1
	goto k
bi:
	eO = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	aH = eO
	goto bj
bb:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eV = m.G9
	eW = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[504])))
	if bQ == eV {
		goto bl
	}
	eX = m.G33
	if bQ != eX {
		goto bm
	}
bl:
	eY = Fn8158(m, c, bR)
	a = m.M
	h = eY
bn:
	if h != 0 {
		goto bo
	}
	d = 3276
	goto a
bc:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto ab
	}
	eS = m.G13
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = m.Env.PyErr_GivenExceptionMatches(m, bO, eT)
	a = m.M
	if eU != 0 {
		goto bp
	}
	d = 3275
	goto a
ab:
	bP = Fn8003(m, aI)
	a = m.M
	if bP != 0 {
		l = bP
		goto Y
	}
	d = 3275
	goto a
bp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ab
bm:
	eZ = m.Env.PyObject_GetItem(m, c, bR)
	a = m.M
	h = eZ
	goto bn
bo:
	e0 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[513])))
	e1 = m.G5
	if Z != e1 {
		goto bq
	}
	e2 = m.G5
	if h != e2 {
		goto l
	}
	aa = 1
m:
	bV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bV {
		goto ac
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bW
	if bW != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ac:
	if aa == 0 {
		goto br
	}
	bX = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[506])))
	aL = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[510])))
	fd = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, fc, aL, fd)
	a = m.M
	if ab == 0 {
		goto bs
	}
	bY = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bY {
		e = ab
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bY + 1
	e = ab
ad:
	f1 = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[514])))
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(f2)+72))
	if cy == 0 {
		goto bt
	}
	f3 = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, c, cx)
	a = m.M
	k = f3
bu:
	aS = 0
	if k != 0 {
		goto bv
	}
	A = aS
	B = 3278
	G = e
	goto i
bw:
	fb = m.Env.PyUnicode_Equal(m, h, Z)
	a = m.M
	aa = base.B2i32(fb != 0)
	goto m
l:
	bS = 3276
	y = m.Env.PyObject_RichCompare(m, h, Z, int32(2))
	a = m.M
	if y == 0 {
		s = h
		t = bS
		goto b
	}
	e6 = m.G22
	if y == e6 {
		goto ae
	}
	e7 = m.G21
	if y == e7 {
		goto ae
	}
	e8 = m.G5
	if y != e8 {
		goto bx
	}
ae:
	e9 = m.G22
	aK = base.B2i32(y == e9)
by:
	bT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bT {
		goto af
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bU
	if bU != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
af:
	if aK < 0 {
		s = h
		t = bS
		goto b
	}
	aa = aK
	goto m
bq:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e3 = m.G25
	if aJ == e3 {
		goto l
	}
	e4 = m.G24
	if aJ != e4 {
		goto bz
	}
	if h != Z {
		goto l
	}
	aa = 1
	goto m
bz:
	e5 = m.G26
	if aJ != e5 {
		goto l
	}
	if h != Z {
		goto bw
	}
	aa = 1
	goto m
bx:
	fa = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	aK = fa
	goto by
br:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fh = m.G9
	fi = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[504])))
	if b1 == fh {
		goto bA
	}
	fj = m.G33
	if b1 != fj {
		goto bB
	}
bA:
	fk = Fn8158(m, c, b2)
	a = m.M
	i = fk
bC:
	if i != 0 {
		goto bD
	}
	d = 3279
	goto a
bs:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto ag
	}
	fe = m.G13
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.Env.PyErr_GivenExceptionMatches(m, bZ, ff)
	a = m.M
	if fg != 0 {
		goto bE
	}
	d = 3278
	goto a
ag:
	b0 = Fn8003(m, aL)
	a = m.M
	if b0 != 0 {
		e = b0
		goto ad
	}
	d = 3278
	goto a
bE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
bB:
	fl = m.Env.PyObject_GetItem(m, c, b2)
	a = m.M
	i = fl
	goto bC
bD:
	fm = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[515])))
	fn = m.G5
	if ac != fn {
		goto bF
	}
	fo = m.G5
	if i != fo {
		goto n
	}
	ad = 1
o:
	b6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b6 {
		goto ah
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b7
	if b7 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ah:
	if ad == 0 {
		goto bG
	}
	b8 = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[506])))
	aO = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[510])))
	fz = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, fy, aO, fz)
	a = m.M
	if ae == 0 {
		goto bH
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b9 {
		p = ae
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = b9 + 1
	p = ae
ai:
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fU = m.G9
	fV = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[516])))
	if ci == fU {
		goto bI
	}
	fW = m.G33
	if ci != fW {
		goto bJ
	}
bI:
	fX = Fn8158(m, c, cj)
	a = m.M
	I = fX
bK:
	if I != 0 {
		goto bL
	}
	ar = p
	as = 3280
	goto M
bM:
	fx = m.Env.PyUnicode_Equal(m, i, ac)
	a = m.M
	ad = base.B2i32(fx != 0)
	goto o
n:
	b3 = 3279
	z = m.Env.PyObject_RichCompare(m, i, ac, int32(2))
	a = m.M
	if z == 0 {
		s = i
		t = b3
		goto b
	}
	fs = m.G22
	if z == fs {
		goto aj
	}
	ft = m.G21
	if z == ft {
		goto aj
	}
	fu = m.G5
	if z != fu {
		goto bN
	}
aj:
	fv = m.G22
	aN = base.B2i32(z == fv)
bO:
	b4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b4 {
		goto ak
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b5
	if b5 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ak:
	if aN < 0 {
		s = i
		t = b3
		goto b
	}
	ad = aN
	goto o
bF:
	aM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fp = m.G25
	if aM == fp {
		goto n
	}
	fq = m.G24
	if aM != fq {
		goto bP
	}
	if i != ac {
		goto n
	}
	ad = 1
	goto o
bP:
	fr = m.G26
	if aM != fr {
		goto n
	}
	if i != ac {
		goto bM
	}
	ad = 1
	goto o
bN:
	fw = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	aN = fw
	goto bO
bG:
	cc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fD = m.G9
	fE = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[504])))
	if cc == fD {
		goto bQ
	}
	fF = m.G33
	if cc != fF {
		goto bR
	}
bQ:
	fG = Fn8158(m, c, cd)
	a = m.M
	j = fG
bS:
	if j != 0 {
		goto bT
	}
	d = 3281
	goto a
bH:
	ca = m.Env.PyErr_Occurred(m)
	a = m.M
	if ca == 0 {
		goto al
	}
	fA = m.G13
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = m.Env.PyErr_GivenExceptionMatches(m, ca, fB)
	a = m.M
	if fC != 0 {
		goto bU
	}
	d = 3280
	goto a
al:
	cb = Fn8003(m, aO)
	a = m.M
	if cb != 0 {
		p = cb
		goto ai
	}
	d = 3280
	goto a
bU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto al
bR:
	fH = m.Env.PyObject_GetItem(m, c, cd)
	a = m.M
	j = fH
	goto bS
bT:
	fI = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[517])))
	fJ = m.G5
	if af != fJ {
		goto bV
	}
	fK = m.G5
	fL = m.G22
	if j != fK {
		goto p
	}
	D = fL
q:
	cg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cg {
		n = D
		goto c
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ch
	if ch != 0 {
		n = D
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	n = D
	goto c
p:
	cf = m.Env.PyObject_RichCompare(m, j, af, int32(2))
	a = m.M
	if cf != 0 {
		D = cf
		goto q
	}
	s = j
	t = 3281
	goto b
bV:
	aP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fM = m.G25
	if aP == fM {
		goto p
	}
	fN = m.G24
	if aP != fN {
		goto bW
	}
	fO = m.G22
	if j == af {
		D = fO
		goto q
	}
	goto p
bW:
	fP = m.G26
	if aP != fP {
		goto p
	}
	fQ = m.G22
	if j == af {
		D = fQ
		goto q
	}
	fR = m.G21
	fS = m.G22
	fT = m.Env.PyUnicode_Equal(m, j, af)
	a = m.M
	if fT != 0 {
		goto bX
	}
	ce = fR
bY:
	D = ce
	goto q
bX:
	ce = fS
	goto bY
bJ:
	fY = m.Env.PyObject_GetItem(m, c, cj)
	a = m.M
	I = fY
	goto bK
bL:
	fZ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f0 = m.G27
	if fZ == f0 {
		goto bZ
	}
	co = b + 60
	ag = p
	J = 0
	cp = -2147483647
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	cq = Fn7993(m, ag, co, cp)
	a = m.M
	if J == 0 {
		goto w
	}
	cr = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cr {
		goto w
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cs
	if cs != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
w:
	ct = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ct {
		goto am
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cu
	if cu != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
am:
	cv = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cv {
		goto an
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cw
	if cw != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
an:
	if cq != 0 {
		n = cq
		goto c
	}
	d = 3280
	goto a
bZ:
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ck {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = ck + 1
b1:
	cl = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cl {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cl + 1
b2:
	cm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cm {
		goto ao
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cn
	if cn != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ao:
	co = b + 56
	ag = aQ
	J = aR
	cp = 2
	goto b0
bt:
	f4 = m.Env.PyObject_GetAttr(m, c, cx)
	a = m.M
	k = f4
	goto bu
bv:
	f5 = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[518])))
	f6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(f6)+64))
	if cA == 0 {
		goto b3
	}
	aT = 3278
	f7 = m.G1
	f8 = m.Env.Py_EnterRecursiveCall(m, f7+12537)
	a = m.M
	if f8 != 0 {
		F = k
		P = aT
		Q = e
		goto h
	}
	cB = m.T0[cA].(func(*base.Module, int32, int32, int32) int32)(m, k, cz, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cB != 0 {
		q = cB
		goto ap
	}
	f9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f9 != 0 {
		F = k
		P = aT
		Q = e
		goto h
	}
	ga = m.G1
	gb = m.G16
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	m.Env.PyErr_SetString(m, gc, ga+50997)
	a = m.M
	F = k
	P = aT
	Q = e
	goto h
ap:
	cD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cD {
		goto aq
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cE
	if cE != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aq:
	gd = m.G22
	if q == gd {
		goto ar
	}
	ge = m.G21
	if q == ge {
		goto ar
	}
	gf = m.G5
	if q != gf {
		goto b4
	}
ar:
	gg = m.G22
	cG = base.B2i32(q == gg)
b5:
	cH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cH {
		goto as
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cI
	if cI != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
as:
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gh = m.G33
	gi = m.G9
	cK = base.B2i32(cJ == gi) | base.B2i32(cJ == gh)
	if cG == 0 {
		goto b6
	}
	gj = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[519])))
	if cK == 0 {
		goto b7
	}
	gk = Fn8158(m, c, cL)
	a = m.M
	aU = gk
b8:
	if aU != 0 {
		ah = aU
		goto at
	}
	A = aS
	B = 3278
	G = e
	goto i
b3:
	cC = m.Env.PyObject_Call(m, k, cz, int32(0))
	a = m.M
	if cC != 0 {
		q = cC
		goto ap
	}
	F = k
	P = 3278
	Q = e
	goto h
b4:
	cF = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= cF {
		cG = cF
		goto b5
	}
	A = q
	B = 3278
	G = e
	goto i
at:
	gq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gr = m.G27
	if gq == gr {
		goto b9
	}
	cR = b + 60
	K = 0
	cS = -2147483647
	ai = e
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	cT = Fn7993(m, ai, cR, cS)
	a = m.M
	if K == 0 {
		goto x
	}
	cU = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cU {
		goto x
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cV
	if cV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
x:
	cW = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cW {
		goto au
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cX
	if cX != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
au:
	cY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cY {
		goto av
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cZ
	if cZ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
av:
	if cT != 0 {
		n = cT
		goto c
	}
	d = 3278
	goto a
b6:
	gm = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[520])))
	if cK == 0 {
		goto cb
	}
	gn = Fn8158(m, c, cM)
	a = m.M
	aV = gn
cc:
	if aV != 0 {
		ah = aV
		goto at
	}
	A = aS
	B = 3278
	G = e
	goto i
b7:
	gl = m.Env.PyObject_GetItem(m, c, cL)
	a = m.M
	aU = gl
	goto b8
cb:
	gp = m.Env.PyObject_GetItem(m, c, cM)
	a = m.M
	aV = gp
	goto cc
b9:
	aW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cN {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cN + 1
cd:
	cO = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cO {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cO + 1
ce:
	cP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cP {
		goto aw
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cQ
	if cQ != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aw:
	cR = b + 56
	K = aX
	cS = 2
	ai = aW
	goto ca
be:
	gw = m.Env.PyObject_GetItem(m, c, c1)
	a = m.M
	E = gw
	goto bf
bg:
	aj = Fn8131(m, E, -1, 1)
	a = m.M
	if aj == 0 {
		at = E
		am = l
		au = c2
		goto F
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c3 {
		goto ax
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c4
	if c4 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ax:
	gx = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gy = m.G27
	if gx == gy {
		goto cf
	}
	c9 = b + 60
	L = 0
	ak = l
	da = -2147483647
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	db = Fn7993(m, ak, c9, da)
	a = m.M
	if L == 0 {
		goto y
	}
	dc = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dc {
		goto y
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dd
	if dd != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
y:
	de = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < de {
		goto ay
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = df
	if df != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ay:
	dg = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dg {
		goto az
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dh
	if dh != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
az:
	if db != 0 {
		n = db
		goto c
	}
	d = 3275
	goto a
cf:
	aY = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < c5 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = c5 + 1
ch:
	c6 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < c6 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = c6 + 1
ci:
	c7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c7 {
		goto aA
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c8
	if c8 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aA:
	c9 = b + 56
	L = aZ
	ak = aY
	da = 2
	goto cg
aS:
	gD = m.Env.PyObject_GetItem(m, c, dj)
	a = m.M
	N = gD
	goto aT
aP:
	a0 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dm = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dm {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dm + 1
cj:
	dn = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dn {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = dn + 1
ck:
	do = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < do {
		goto aB
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dp
	if dp != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aB:
	dq = b + 56
	al = a0
	O = a1
	dr = 2
	goto aQ
}
func Fn8455(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	gF = *(*int64)(unsafe.Add(a, uint32(bH)+uint32(_consts[521])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(bH)+uint32(_consts[522])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq + 107534
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aq + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq + 27185
	es = m.G10
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = m.Env.PyErr_Format(m, et, aq+122245, b+64)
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
	Fn8389(m, eo+105512, 142, eo+1881)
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aH + 107534
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aH + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aH + 27185
	gC = m.G10
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_Format(m, gD, aH+122245, b+96)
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
	eE = m.G27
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
	f = Fn8382(m, aa, bX, bY)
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
	Fn8389(m, b3+105512, 143, b3+1881)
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
	ew = Fn8446(m, l3, bI, b+128, b+144, l2, ap, ev+107534)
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
	er = Fn8446(m, l3, bI, b+128, b+144, l2, ap, eq+107534)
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
	eF = m.G9
	eG = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[523])))
	if b4 == eF {
		goto aQ
	}
	eH = m.G33
	if b4 != eH {
		goto aR
	}
aQ:
	eI = Fn8456(m, f, b5)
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
	Fn8389(m, d2+105512, E, d2+1881)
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
	ab = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[524])))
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
	eW = m.G9
	eX = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[525])))
	if cd == eW {
		goto aY
	}
	eY = m.G33
	if cd != eY {
		goto aZ
	}
aY:
	eZ = Fn8456(m, f, ce)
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
	eN = m.G25
	if aY == eN {
		goto l
	}
	eO = m.G24
	if aY != eO {
		goto a5
	}
	if k != ab {
		goto l
	}
	ac = 1
	goto m
a5:
	eP = m.G26
	if aY != eP {
		goto l
	}
	if k != ab {
		goto a2
	}
	ac = 1
	goto m
a3:
	eQ = m.G22
	if w == eQ {
		goto W
	}
	eR = m.G21
	if w == eR {
		goto W
	}
	eS = m.G5
	if w != eS {
		goto a6
	}
W:
	eT = m.G22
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
	e1 = m.G9
	e2 = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[523])))
	if cg == e1 {
		goto a8
	}
	e3 = m.G33
	if cg != e3 {
		goto a9
	}
a8:
	e4 = Fn8456(m, d, ch)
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
	ae = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[526])))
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
	cX = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[527])))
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
	af = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[528])))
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
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[529])))
	s = Fn8378(m, fv)
	a = m.M
	if s == 0 {
		bD = a7
		goto D
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fw = m.G26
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
	fI = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[530])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[531])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fJ
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = z
	fK = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cv = fK + 36
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(z)+16))
	Y = Fn8457(m, b+128, 3, cv, cw<<25>>31+int32(uint32(cw)>>2)&7)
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
	fd = m.G22
	if x == fd {
		goto ac
	}
	fe = m.G21
	if x == fe {
		goto ac
	}
	ff = m.G5
	if x != ff {
		goto bj
	}
ac:
	fg = m.G22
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
	e9 = m.G25
	if a3 == e9 {
		goto o
	}
	fa = m.G24
	if a3 != fa {
		goto bl
	}
	if c == ae {
		goto H
	}
	goto o
bl:
	fb = m.G26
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
	fo = m.G22
	if y == fo {
		goto ae
	}
	fp = m.G21
	if y == fp {
		goto ae
	}
	fq = m.G5
	if y != fq {
		goto bn
	}
ae:
	fr = m.G22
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
	fl = m.G25
	if a5 == fl {
		goto p
	}
	fm = m.G24
	if a5 != fm {
		goto bp
	}
	if c != af {
		goto p
	}
	ag = 0
	goto q
bp:
	fn = m.G26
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
	fx = m.G24
	if a8 != fx {
		goto bq
	}
	fy = m.G24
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
	fB = m.G25
	if a8 == fB {
		fC = m.G25
		fD = *(*int32)(unsafe.Add(a, uint32(fC)+44))
		fE = m.T0[fD].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		as = fE
		goto ag
	}
	fF = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[532])))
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
	fM = m.G27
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
	fN = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[533])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fN
	L = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[534])))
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
	Fn8367(m, K)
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
	Fn8458(m, ah, 0)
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
		*(*int32)(unsafe.Add(a, uint32(b))) = cZ + 19817
		fT = m.G4
		fU = *(*int32)(unsafe.Add(a, uint32(fT)))
		fV = m.Env.PyErr_Format(m, fU, cZ+122409, b)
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
	fX = m.G9
	fY = m.G1
	if c1 == fX {
		goto bx
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[535])))
	fZ = m.G33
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
	f0 = m.G29
	if c7 == f0 {
		goto ap
	}
	f1 = m.G28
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
	gA = m.Env.PyErr_Format(m, dz, gz+122329, b+48)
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
	m.Env.PyErr_SetString(m, gh, gf+48271)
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
	f7 = m.G29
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
	gc = m.G18
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = Fn8452(m, dn, gd)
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
	f9 = m.G28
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
	Fn8367(m, A)
	a = m.M
	Fn8367(m, bt)
	a = m.M
	Fn8367(m, bs)
	a = m.M
	Fn8367(m, bu)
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
		gm = m.G10
		gn = *(*int32)(unsafe.Add(a, uint32(gm)))
		m.Env.PyErr_SetString(m, gn, gl+64693)
		a = m.M
		l = j
		n = i
		o = e
		p = d
		q = ax
		r = c
		goto a
	}
	gp = m.G17
	dz = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1 < uint32(aj) {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj
	dA = m.G1
	if aj == 1 {
		goto bQ
	}
	dB = 27185
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dA + dB
	gq = m.Env.PyErr_Format(m, dz, dA+52540, b+32)
	a = m.M
	l = j
	n = i
	o = e
	p = d
	q = ax
	r = c
	goto a
bQ:
	dB = 122704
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
	gs = Fn8459(m)
	a = m.M
	if gs != 0 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dF
	dG = m.G1
	if O != 0 {
		goto bW
	}
	dH = 27185
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dG + dH
	gt = m.G17
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = m.Env.PyErr_Format(m, gu, dG+52540, b+16)
	a = m.M
bV:
	bs = 0
	bt = O
	bu = 0
	goto as
bY:
	gw = m.T0[br].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	gx = Fn8460(m, gw, 2)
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
	dH = 122704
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
func Fn9019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	gI = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[536])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[537])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[538])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[539])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[540])))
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
	e7 = Fn8994(m, l3, l1+l2<<2, b+32, b+80, bs, aO, e6+51807)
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
	fD = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[541])))
	a3 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[542])))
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
	fI = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[541])))
	a4 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[543])))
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
	fO = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[541])))
	a5 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[544])))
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
	fU = m.G27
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
	cC = Fn8876(m, U, cA, cB)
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
	fV = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[541])))
	a8 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[545])))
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
	cO = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[546])))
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
	Fn8890(m, eM+51792, P, eM+2197)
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
	Fn8890(m, cj+51792, 1053, cj+2197)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ah + 51807
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah + 27185
	fA = m.G10
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = m.Env.PyErr_Format(m, fB, ah+122245, b)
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
	fF = m.G13
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_GivenExceptionMatches(m, cm, fG)
	a = m.M
	if fH != 0 {
		goto bg
	}
	P = 1137
	goto b
X:
	cn = Fn8893(m, a3)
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
	fK = m.G13
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_GivenExceptionMatches(m, cq, fL)
	a = m.M
	if fM == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bh:
	cr = Fn8893(m, a4)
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
	fQ = m.G13
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = m.Env.PyErr_GivenExceptionMatches(m, cu, fR)
	a = m.M
	if fS == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bi:
	cv = Fn8893(m, a5)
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
	fX = m.G13
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = m.Env.PyErr_GivenExceptionMatches(m, cM, fY)
	a = m.M
	if fZ == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bl:
	cN = Fn8893(m, a8)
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
	f5 = m.G27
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
	u = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[547])))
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
	f8 = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[541])))
	bb = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[545])))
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
	dd = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[548])))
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
	gj = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[541])))
	be = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[549])))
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
	dA = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[550])))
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
	gu = m.G27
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
	w = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[551])))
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
	ga = m.G13
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = m.Env.PyErr_GivenExceptionMatches(m, db, gb)
	a = m.M
	if gc == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bG:
	dc = Fn8893(m, bb)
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
	gi = m.G27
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
	do = Fn8876(m, X, dm, dn)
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
	gl = m.G13
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = m.Env.PyErr_GivenExceptionMatches(m, dy, gm)
	a = m.M
	if gn == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bL:
	dz = Fn8893(m, be)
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
	gx = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[541])))
	bh = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[552])))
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
	gD = m.G27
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
	d6 = Fn8876(m, aa, d4, d5)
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
	gz = m.G13
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = m.Env.PyErr_GivenExceptionMatches(m, dY, gA)
	a = m.M
	if gB == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bT:
	dZ = Fn8893(m, bh)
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
		gG = Fn8898(m, g, f)
		a = m.M
		O = gG
		goto ax
	}
bX:
	gH = Fn8899(m, g, f)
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
func Fn10895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, t, b, u, j, k, o, l, v, w, d, g, x, y, z, h int32
	var p, c, e, i, A, B, C, q, r, s, f int32
	var D int64
	_, _ = z, C
	n = 0
	t = m.G0
	b = t - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	u = m.G1
	D = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[553])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	if l3 == n {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 85191
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 122704
	A = m.G10
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, i+122245, b)
	a = m.M
a:
	s = m.G1
	Fn10771(m, s+85158, 73, s+2309)
	a = m.M
	f = 0
b:
	m.G0 = b + 80
	return f
h:
	if d == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
c:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e {
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e + 1
	if e == 1073741823 {
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if e != 0 {
		f = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = c
	goto b
d:
	if l2 != 1 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < p {
		c = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = p + 1
	c = h
	goto c
e:
	l = 0
	v = m.G1
	w = Fn10889(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, v+85191, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w < l {
		goto h
	}
	if l2 != 0 {
		c = d
		goto c
	}
	if d != 0 {
		c = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 85191
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 122704
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, g+122245, b+32)
	a = m.M
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn10964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ip = *(*int64)(unsafe.Add(a, uint32(gh)+uint32(_consts[553])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a9 + 26181
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a9 + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a9 + 122704
	gt = m.G10
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = m.Env.PyErr_Format(m, gu, a9+122245, b+48)
	a = m.M
b:
	gf = m.G1
	Fn10771(m, gf+26151, 758, gf+2309)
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
	Fn10771(m, fY+26151, F, fY+2309)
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
	cL = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[554])))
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
	gy = m.G55
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	Fn10806(m, gz, ba, ba, ba)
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
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[555])))
	if gp == 0 {
		goto M
	}
	gq = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[556])))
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
	gj = Fn10889(m, l3, l1+l2<<2, b+112, bH, b+108, l2, bF, gi+26181, bH)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a7 + 26181
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a7 + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a7 + 122704
	gk = m.G10
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = m.Env.PyErr_Format(m, gl, a7+122245, b+80)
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
	cN = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[557])))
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
	g5 = m.G28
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
	d4 = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[554])))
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
	gI = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[558])))
	bJ = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[559])))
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
	gK = m.G13
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = m.Env.PyErr_GivenExceptionMatches(m, cT, gL)
	a = m.M
	if gM == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a1:
	cU = Fn10774(m, bJ)
	a = m.M
	if cU == 0 {
		goto R
	}
	at = cU
	goto W
a0:
	gN = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[555])))
	if gO == 0 {
		goto a2
	}
	gP = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[560])))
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
		gU = m.G55
		gV = *(*int32)(unsafe.Add(a, uint32(gU)))
		Fn10806(m, gV, bb, bb, bb)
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
	c7 = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[560])))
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
	g0 = m.G28
	if c9 == g0 {
		goto a9
	}
	g1 = m.G29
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
	il = Fn10910(m)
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
	dv = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[561])))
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
	g7 = m.G18
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = Fn10795(m, ds, g8)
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
	he = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[558])))
	bQ = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[562])))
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
	dC = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[556])))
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
	hg = m.G13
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
	dB = Fn10774(m, bQ)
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
	ho = m.G27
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
	R = Fn10758(m, Q, bj, bi, dI)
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
	dP = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[563])))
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
	d9 = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[557])))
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
	hB = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[558])))
	bT = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[564])))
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
	hD = m.G13
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = m.Env.PyErr_GivenExceptionMatches(m, ed, hE)
	a = m.M
	if hF == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bA:
	ee = Fn10774(m, bT)
	a = m.M
	if ee == 0 {
		goto aa
	}
	aw = ee
	goto am
by:
	em = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[558])))
	bU = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[565])))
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
	eq = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[556])))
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
	hV = m.G27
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
	i = Fn10758(m, aL, ex, ew, ey)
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
	hN = m.G13
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = m.Env.PyErr_GivenExceptionMatches(m, eo, hO)
	a = m.M
	if hP == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bH:
	ep = Fn10774(m, bU)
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
	hW = m.G29
	if eF == hW {
		goto bK
	}
	hX = m.G28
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
	h0 = m.G17
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = m.Env.PyErr_Format(m, h1, hZ+122329, b)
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
	eN = 27185
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eM + eN
	h3 = m.G17
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	h5 = m.Env.PyErr_Format(m, h4, eM+52540, b+16)
	a = m.M
	aQ = i
	aR = 0
	aS = T
	aT = d
	aU = e
	aV = bY
	goto e
bV:
	eN = 122704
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
	h8 = Fn10908(m, h7)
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
	ie = m.G28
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
	ia = m.G28
	if e6 == ia {
		goto b2
	}
	ib = m.G29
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
	ih = m.G18
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	ij = Fn10795(m, fm, ii)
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
	fA = 27185
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fz + fA
	im = m.G17
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = m.Env.PyErr_Format(m, in, fz+52540, b+32)
	a = m.M
	az = N
	aA = T
	aB = b7
	goto d
b5:
	fA = 122704
	goto b6
}
func Fn10965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ft, b, bk, fu, bl, bm, bY, bn, bZ, bo, b0, bp, fv, fw, b1, fx int32
	var b2, fy, b3, ai, fz, bq, fA, br, fB, bs, b4, bt, b5, bu, b6, fC int32
	var b7, fD, b8, a1, fE, fF, fG, l, b9, ca, c, cb, fH, fI, fJ, fK int32
	var cc, cd, ce, cf, cg, ch, w, ci, fL, cj, fM, ck, fN, fO, f, a2 int32
	var fP, cl, fQ, fR, fS, cm, fT, fU, cn, fV, co, cp, cq, cr, D, cs int32
	var ct, fW, fX, bv, bw, cu, cv, fY, a3, a4, bx, by, aj, cw, cx, n int32
	var cy, cz, E, x, y, ak, fZ, a5, cA, cB, cC, d, cD, cE, f0, cF int32
	var f1, cG, f2, f3, i, cH, f4, f5, f6, f7, cI, cJ, cK, cL, cM, cN int32
	var cO, cP, cQ, cR, f8, bz, f9, al, cS, cT, ga, gb, gc, cU, g, gd int32
	var cV, ge, cW, gf, gg, j, gh, cX, gi, cY, gj, gk, k, gl, cZ, gm int32
	var c0, gn, gp, o, gq, c1, gr, c2, gs, gt, z, gu, c3, gv, c4, gw int32
	var gx, F, gy, gz, a6, bA, c5, c6, c7, c8, O, c9, da, db, gA, gB int32
	var G, dc, gC, a7, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do int32
	var dp, dq, dr, ds, am, P, gD, dt, du, p, dv, gE, dw, gF, dx, gG int32
	var gH, H, dy, gI, gJ, gK, e, dz, dA, dB, dC, dD, dE, gL, gM, dF int32
	var dG, an, dH, gN, dI, bB, dJ, dK, ao, gO, gP, gQ, gR, bC, dL, dM int32
	var dN, gS, gT, gU, ap, dO, bD, dP, dQ, dR, bE, aq, ar, dS, dT, h int32
	var dU, dV, gV, bF, Q, as, dW, gW, gX, dX, dY, dZ, d0, R, d1, d2 int32
	var d3, d4, d5, A, I, d6, gY, d7, gZ, d8, g0, g1, J, S, g2, K int32
	var d9, g3, g4, ea, eb, ec, ed, ee, ef, eg, eh, ei, T, ej, ek, el int32
	var em, en, g5, eo, ep, g6, g7, g8, bG, bH, L, bI, bJ, U, bK, bL int32
	var eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, eE int32
	var eF, aK, eG, eH, a8, N, V, B, W, X, Y, Z, aa, ab, ac, ad int32
	var eI, eJ, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, eK, eL, eM, eN, C, q, ae, af int32
	var ag, ah, r, s, t, u, v, a9, eO, eP, ba, eQ, eR, eS, eT, eU int32
	var eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, aW, aX, aY, aZ, e5, e6 int32
	var e7, e8, e9, fa, bb, fb, fc, bc, fd, fe, bd, ff, fg, be, fh, fi int32
	var bX, bf, g9, ha, hb, bg, fj, fk, bh, fl, fm, bi, fn, fo, bj, fp int32
	var fq, fr, a0 int32
	var fs, hc, hd int64
	_, _, _, _, _, _ = fG, fS, gR, gU, g8, hb
	ft = m.G0
	b = ft - 192
	m.G0 = b
	fs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fs
	bk = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[566])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fu
	hc = *(*int64)(unsafe.Add(a, uint32(bk)+uint32(_consts[567])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(bk)+uint32(_consts[568])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hd
	if l3 == 0 {
		goto J
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bl < 0 {
		goto j
	}
	if bl == 0 {
		goto J
	}
	switch l2 {
	case 0:
		goto K
	case 1:
		goto L
	case 2:
		goto M
	case 3:
		goto aE
	default:
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3
	a1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1 + 61297
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a1 + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a1 + 27185
	fE = m.G10
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_Format(m, fF, a1+122245, b+64)
	a = m.M
f:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bh == 0 {
		goto k
	}
	fl = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fl {
		goto k
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fm
	if fm != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
k:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bi == 0 {
		goto l
	}
	fn = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fn {
		goto l
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fo
	if fo != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
l:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bj == 0 {
		goto m
	}
	fp = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fp {
		goto m
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fq
	if fq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
m:
	fr = m.G1
	Fn10771(m, fr+61267, 786, fr+2309)
	a = m.M
	a0 = 0
g:
	m.G0 = b + 192
	return a0
j:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bg == 0 {
		goto f
	}
	fj = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fj {
		goto f
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fk
	if fk != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	goto f
n:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 3
	bf = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bf + 61297
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bf + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bf + 27185
	g9 = m.G10
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = m.Env.PyErr_Format(m, ha, bf+122245, b+96)
	a = m.M
	goto j
b:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+132))
	c = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cb
	fH = m.G22
	if l == fH {
		goto N
	}
	fI = m.G21
	if l == fI {
		goto N
	}
	fJ = m.G5
	if l != fJ {
		goto aG
	}
N:
	fK = m.G22
	ce = base.B2i32(l == fK)
aH:
	if ce == 0 {
		goto aI
	}
	cf = m.G5
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < cg {
		p = cf
		goto O
	}
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(ch))) = cg + 1
	p = ch
O:
	dv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dv {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dv + 1
aJ:
	gE = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[569])))
	gF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(gF)+72))
	if dx == 0 {
		goto aK
	}
	gG = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, c, dw)
	a = m.M
	H = gG
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = H
	if H != 0 {
		goto aM
	}
	dy = 0
	dX = c
	dY = dy
	dZ = 804
	d0 = dy
aN:
	R = 0
	aL = dX
	aM = dY
	aN = p
	aO = R
	aP = R
	aQ = dZ
	aR = d0
	aS = R
	aT = R
	aU = R
	aV = R
P:
	eK = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eK {
		q = aM
		ae = aN
		af = aO
		ag = aP
		ah = aQ
		r = aR
		s = aS
		t = aT
		u = aU
		v = aV
		goto c
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eL
	if eL != 0 {
		q = aM
		ae = aN
		af = aO
		ag = aP
		ah = aQ
		r = aR
		s = aS
		t = aT
		u = aU
		v = aV
		goto c
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	q = aM
	ae = aN
	af = aO
	ag = aP
	ah = aQ
	r = aR
	s = aS
	t = aT
	u = aU
	v = aV
c:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if a9 == 0 {
		goto o
	}
	eO = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eO {
		goto o
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eP
	if eP != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
o:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if ba == 0 {
		goto p
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eQ {
		goto p
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = eR
	if eR != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
p:
	if q == 0 {
		goto q
	}
	eS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eS {
		goto q
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eT
	if eT != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	if r == 0 {
		goto r
	}
	eU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eU {
		goto r
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eV
	if eV != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	if t == 0 {
		goto s
	}
	eW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eW {
		goto s
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eX
	if eX != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	if u == 0 {
		goto t
	}
	eY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eY {
		goto t
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eZ
	if eZ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	if v == 0 {
		goto u
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e0 {
		goto u
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e1
	if e1 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	if s == 0 {
		goto v
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < e2 {
		goto v
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = e3
	if e3 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	e4 = m.G1
	Fn10771(m, e4+61267, ah, e4+2309)
	a = m.M
	aW = 0
	aX = ae
	aY = af
	aZ = ag
aO:
	if aX == 0 {
		goto w
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < e5 {
		goto w
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = e6
	if e6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
w:
	if aY == 0 {
		goto x
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < e7 {
		goto x
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = e8
	if e8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
x:
	if aZ == 0 {
		goto y
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < e9 {
		goto y
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fa
	if fa != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
y:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bb == 0 {
		goto z
	}
	fb = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fb {
		goto z
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fc
	if fc != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
z:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bc == 0 {
		goto A
	}
	fd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fd {
		goto A
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fe
	if fe != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
A:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bd == 0 {
		goto B
	}
	ff = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ff {
		goto B
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fg
	if fg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
B:
	be = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if be == 0 {
		a0 = aW
		goto g
	}
	fh = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fh {
		a0 = aW
		goto g
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fi
	if fi != 0 {
		a0 = aW
		goto g
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	a0 = aW
	goto g
J:
	if l2 != 3 {
		goto aF
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l1)))
	b4 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < b4 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = b4 + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < b5 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = b5 + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < b6 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = b6 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bu
	fC = m.G21
	b7 = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < b7 {
		goto aS
	}
	fD = m.G21
	*(*int32)(unsafe.Add(a, uint32(fD))) = b7 + 1
aS:
	b8 = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b8
	l = b8
	goto b
K:
	bp = 0
	fv = m.G1
	fw = Fn10889(m, l3, l1+l2<<2, b+144, bp, b+128, l2, bl, fv+61297, bp)
	a = m.M
	if fw < bp {
		goto j
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if b1 != 0 {
		ai = b1
		goto aT
	}
	fx = m.G21
	b2 = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < b2 {
		goto aU
	}
	fy = m.G21
	*(*int32)(unsafe.Add(a, uint32(fy))) = b2 + 1
aU:
	b3 = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b3
	ai = b3
aT:
	if 2 < uint32(l2) {
		l = ai
		goto b
	}
	fz = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if fz != 0 {
		goto aV
	}
	bX = l2
	goto n
L:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < b0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = b0 + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bo
	goto K
M:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < bZ {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = bZ + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bn
	goto L
aE:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < bY {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = bY + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bm
	goto M
aV:
	bq = l2 + 1
	if bq == 3 {
		l = ai
		goto b
	}
	fA = *(*int32)(unsafe.Add(a, uint32(b+128+bq<<2)))
	if fA == 0 {
		bX = bq
		goto n
	}
	br = l2 + 2
	if br == 3 {
		l = ai
		goto b
	}
	fB = *(*int32)(unsafe.Add(a, uint32(b+128+br<<2)))
	if fB == 0 {
		bX = br
		goto n
	}
	l = ai
	goto b
Q:
	C = 0
	q = eM
	ae = C
	af = C
	ag = C
	ah = eN
	r = C
	s = C
	t = C
	u = C
	v = C
	goto c
aG:
	cc = 0
	cd = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if cc <= cd {
		ce = cd
		goto aH
	}
	eM = cc
	eN = 787
	goto Q
R:
	if bM == 0 {
		q = bN
		ae = bO
		af = bP
		ag = bQ
		ah = bR
		r = bS
		s = bT
		t = bU
		u = bV
		v = bW
		goto c
	}
	aL = bM
	aM = bN
	aN = bO
	aO = bP
	aP = bQ
	aQ = bR
	aR = bS
	aS = bT
	aT = bU
	aU = bV
	aV = bW
	goto P
a:
	eI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eI {
		goto S
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eJ
	if eJ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
S:
	bM = Z
	bN = V
	bO = W
	bP = 0
	bQ = 0
	bR = X
	bS = Y
	bT = aa
	bU = ab
	bV = ac
	bW = ad
	goto R
h:
	N = 0
	V = N
	B = w
	W = a8
	X = 800
	Y = N
	Z = N
	aa = N
	ab = N
	ac = N
	ad = N
	goto a
T:
	if aD == 0 {
		goto C
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eE {
		goto C
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eF
	if eF != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
C:
	aK = 0
	if aC == aK {
		V = aB
		B = w
		W = aK
		X = aE
		Y = aF
		Z = n
		aa = aG
		ab = aH
		ac = aI
		ad = aJ
		goto a
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eG {
		V = aB
		B = w
		W = aK
		X = aE
		Y = aF
		Z = n
		aa = aG
		ab = aH
		ac = aI
		ad = aJ
		goto a
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eH
	if eH != 0 {
		V = aB
		B = w
		W = aK
		X = aE
		Y = aF
		Z = n
		aa = aG
		ab = aH
		ac = aI
		ad = aJ
		goto a
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	V = aB
	B = w
	W = aK
	X = aE
	Y = aF
	Z = n
	aa = aG
	ab = aH
	ac = aI
	ad = aJ
	goto a
d:
	aB = au
	aC = d
	aD = a5
	aE = av
	aF = aw
	aG = ax
	aH = ay
	aI = az
	aJ = aA
	goto T
U:
	at = 0
	au = eC
	av = eD
	aw = at
	ax = at
	ay = at
	az = at
	aA = at
	goto d
V:
	au = ex
	av = ey
	aw = ez
	ax = E
	ay = eA
	az = eB
	aA = 0
	goto d
W:
	ex = et
	ey = eu
	ez = ev
	eA = ew
	eB = 0
	goto V
X:
	et = eq
	eu = er
	ev = es
	ew = 0
	goto W
D:
	eq = bK
	er = bL
	es = 0
	goto X
Y:
	bK = 0
	bL = 792
	goto D
aI:
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		eM = 0
		eN = 791
		goto Q
	}
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ci
	fL = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[570])))
	fM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(fM)+72))
	if ck == ci {
		goto aZ
	}
	fN = m.T0[ck].(func(*base.Module, int32, int32) int32)(m, c, cj)
	a = m.M
	f = fN
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = f
	a2 = 0
	if f == a2 {
		a8 = a2
		goto h
	}
	fP = m.G5
	if f != fP {
		goto a1
	}
	cl = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cl + 19817
	fQ = m.G4
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = m.Env.PyErr_Format(m, fR, cl+122409, b)
	a = m.M
	a8 = a2
	goto h
aZ:
	fO = m.Env.PyObject_GetAttr(m, c, cj)
	a = m.M
	f = fO
	goto a0
a1:
	cm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fT = m.G9
	fU = m.G1
	if cm == fT {
		goto a2
	}
	cn = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[571])))
	fV = m.G33
	if cm != fV {
		goto a3
	}
a2:
	co = m.Env.PyDict_Size(m, f)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(f)))
	if cp <= 1073741823 {
		goto a4
	}
	bx = co
	by = 1
	aj = f
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aj
	if aj == 0 {
		a8 = a2
		goto h
	}
	cw = bx
	cx = by
	n = aj
a5:
	cy = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cy {
		goto aa
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cz
	if cz != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aa:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = E
	x = E
	y = E
ab:
	ak = 0
	fZ = Fn10920(m, n, cw, b+188, b+180, b+184, cx)
	a = m.M
	switch fZ + 1 {
	case 0:
		aB = ak
		aC = x
		aD = y
		aE = 800
		aF = ak
		aG = E
		aH = ak
		aI = ak
		aJ = ak
		goto T
	case 1:
		goto a6
	default:
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if y == 0 {
		goto E
	}
	cA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cA {
		goto E
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cB
	if cB != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
E:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cC
	d = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if x == cC {
		goto F
	}
	cD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cD {
		goto F
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cE
	if cE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
F:
	f0 = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[572])))
	f1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(f1)+72))
	if cG == 0 {
		goto a7
	}
	f2 = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, d, cF)
	a = m.M
	i = f2
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = i
	cH = 801
	if i != 0 {
		goto a9
	}
	bK = 0
	bL = cH
	goto D
ac:
	cw = 0
	cx = cr
	n = D
	goto a5
a3:
	if cn == 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = f
	cr = 0
	D = m.Env.PyObject_VectorcallMethod(m, cn, b+144, int32(-2147483647), cr)
	a = m.M
	if D != 0 {
		goto bb
	}
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cs
	a8 = cs
	goto h
a4:
	cq = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cp + cq
	bx = co
	by = cq
	aj = f
	goto Z
i:
	bx = a3
	by = 0
	aj = a4
	goto Z
ba:
	fY = m.Env.PyObject_GetIter(m, f)
	a = m.M
	a3 = 0
	a4 = fY
	goto i
bb:
	ct = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fW = m.G29
	if ct == fW {
		goto ac
	}
	fX = m.G28
	if ct == fX {
		goto ac
	}
	bv = m.Env.PyObject_GetIter(m, D)
	a = m.M
	bw = 0
	cu = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cu {
		a3 = bw
		a4 = bv
		goto i
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cv
	if cv != 0 {
		a3 = bw
		a4 = bv
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	a3 = bw
	a4 = bv
	goto i
ad:
	cN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cN {
		goto ae
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cO
	if cO != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ae:
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cP
	if cM == cP {
		x = d
		y = a5
		goto ab
	}
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cQ
	cR = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[558])))
	bz = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[573])))
	f9 = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, f8, bz, f9)
	a = m.M
	if al == cQ {
		goto bc
	}
	cS = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cS {
		g = al
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = cS + 1
	g = al
af:
	gd = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[574])))
	ge = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(ge)+72))
	if cW == 0 {
		goto bd
	}
	gf = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, d, cV)
	a = m.M
	j = gf
be:
	if j != 0 {
		goto bf
	}
	bK = g
	bL = 793
	goto D
a6:
	cK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cK {
		goto ag
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cL
	if cL != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ag:
	Fn10740(m, y)
	a = m.M
	Fn10740(m, x)
	a = m.M
	p = w
	goto O
a7:
	f3 = m.Env.PyObject_GetAttr(m, d, cF)
	a = m.M
	i = f3
	goto a8
a9:
	f4 = m.G22
	if i == f4 {
		goto ah
	}
	f5 = m.G21
	if i == f5 {
		goto ah
	}
	f6 = m.G5
	if i != f6 {
		goto bg
	}
ah:
	f7 = m.G22
	cM = base.B2i32(i == f7)
	goto ad
bg:
	cI = 0
	cJ = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if cI <= cJ {
		cM = cJ
		goto ad
	}
	eC = cI
	eD = cH
	goto U
bc:
	cT = m.Env.PyErr_Occurred(m)
	a = m.M
	if cT == 0 {
		goto bh
	}
	ga = m.G13
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = m.Env.PyErr_GivenExceptionMatches(m, cT, gb)
	a = m.M
	if gc == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bh:
	cU = Fn10774(m, bz)
	a = m.M
	if cU == 0 {
		goto Y
	}
	g = cU
	goto af
bd:
	gg = m.Env.PyObject_GetAttr(m, d, cV)
	a = m.M
	j = gg
	goto be
bf:
	gh = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[575])))
	gi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(gi)+72))
	if cY == 0 {
		goto bi
	}
	gj = m.T0[cY].(func(*base.Module, int32, int32) int32)(m, d, cX)
	a = m.M
	k = gj
bj:
	if k != 0 {
		goto bk
	}
	eq = g
	er = 794
	es = j
	goto X
bi:
	gk = m.Env.PyObject_GetAttr(m, d, cX)
	a = m.M
	k = gk
	goto bj
bk:
	gl = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[576])))
	gm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(gm)+72))
	if c0 == 0 {
		goto bl
	}
	gn = m.T0[c0].(func(*base.Module, int32, int32) int32)(m, d, cZ)
	a = m.M
	o = gn
bm:
	if o != 0 {
		goto bn
	}
	et = g
	eu = 796
	ev = j
	ew = k
	goto W
bl:
	gp = m.Env.PyObject_GetAttr(m, d, cZ)
	a = m.M
	o = gp
	goto bm
bn:
	gq = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[577])))
	gr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(gr)+72))
	if c2 == 0 {
		goto bo
	}
	gs = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, d, c1)
	a = m.M
	z = gs
bp:
	if z != 0 {
		goto bq
	}
	ex = g
	ey = 797
	ez = j
	eA = k
	eB = o
	goto V
bo:
	gt = m.Env.PyObject_GetAttr(m, d, c1)
	a = m.M
	z = gt
	goto bp
bq:
	gu = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[578])))
	gv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(gv)+72))
	if c4 == 0 {
		goto br
	}
	gw = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, d, c3)
	a = m.M
	F = gw
bs:
	if F != 0 {
		goto bt
	}
	au = g
	av = 798
	aw = j
	ax = E
	ay = k
	az = o
	aA = z
	goto d
br:
	gx = m.Env.PyObject_GetAttr(m, d, c3)
	a = m.M
	F = gx
	goto bs
bt:
	gy = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gz = m.G27
	if gy == gz {
		goto bu
	}
	O = g
	c9 = 0
	da = -2147483648
	db = b + 144 | 4
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = o
	gA = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gA
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c9
	gB = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[579])))
	if G != 0 {
		goto bw
	}
	au = O
	av = 792
	aw = j
	ax = F
	ay = k
	az = o
	aA = z
	goto d
bu:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a6
	bA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < c5 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = c5 + 1
bx:
	c6 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < c6 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = c6 + 1
by:
	c7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c7 {
		goto ai
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c8
	if c8 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ai:
	O = bA
	c9 = a6
	da = 1
	db = b + 144
	goto bv
bw:
	dc = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dc {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = dc + 1
bz:
	gC = m.Env.PyObject_Vectorcall(m, O, db, da, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = gC
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if a7 == 0 {
		goto G
	}
	dd = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < dd {
		goto G
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = de
	if de != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	df = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < df {
		goto aj
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dg
	if dg != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aj:
	dh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dh {
		goto ak
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = di
	if di != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ak:
	dj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dj {
		goto al
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dk
	if dk != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
al:
	dl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dl {
		goto am
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dm
	if dm != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
am:
	dn = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dn {
		goto an
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = do
	if do != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
an:
	dp = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dp {
		goto ao
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dq
	if dq != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ao:
	dr = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dr {
		goto ap
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ds
	if ds != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ap:
	am = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if am == 0 {
		P = 0
		au = P
		av = 792
		aw = P
		ax = P
		ay = P
		az = P
		aA = P
		goto d
	}
	gD = m.Env.PyDict_SetItem(m, w, a5, am)
	a = m.M
	if gD != 0 {
		eC = 0
		eD = 792
		goto U
	}
	dt = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dt {
		goto aq
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = du
	if du != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	x = d
	y = a5
	goto ab
aK:
	gH = m.Env.PyObject_GetAttr(m, c, dw)
	a = m.M
	H = gH
	goto aL
H:
	U = 0
	V = U
	B = e
	W = p
	X = bI
	Y = U
	Z = U
	aa = bJ
	ab = U
	ac = U
	ad = U
	goto a
I:
	L = 0
	q = bG
	ae = p
	af = L
	ag = L
	ah = bH
	r = L
	s = L
	t = L
	u = L
	v = L
	goto c
ar:
	ek = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ek {
		goto as
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = el
	if el != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
as:
	em = 804
	en = 0
	g5 = Fn10910(m)
	a = m.M
	if g5 != 0 {
		bG = en
		bH = em
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ej
	eo = m.G1
	if Q != 0 {
		goto bA
	}
	ep = 27185
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eo + ep
	g6 = m.G17
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = m.Env.PyErr_Format(m, g7, eo+52540, b+48)
	a = m.M
	bG = en
	bH = em
	goto I
e:
	d6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d6 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d6 + 1
bC:
	gY = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[569])))
	gZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(gZ)+72))
	if d8 == 0 {
		goto bD
	}
	g0 = m.T0[d8].(func(*base.Module, int32, int32) int32)(m, c, d7)
	a = m.M
	J = g0
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = J
	if J != 0 {
		goto bF
	}
	S = 0
	aL = c
	aM = S
	aN = p
	aO = A
	aP = I
	aQ = 810
	aR = S
	aS = S
	aT = S
	aU = S
	aV = S
	goto P
at:
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
	A = d4
	I = d5
	goto e
bG:
	d1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d1 {
		A = Q
		I = as
		goto e
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d2
	if d2 != 0 {
		A = Q
		I = as
		goto e
	}
	d3 = h
	d4 = Q
	d5 = as
	goto at
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = H
	gI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gI
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b9
	gJ = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[580])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	e = m.Env.PyObject_VectorcallMethod(m, gK, b+144, int32(-2147483643), int32(0))
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dz {
		goto au
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dA
	if dA != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
au:
	dB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dB {
		goto av
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dC
	if dC != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
av:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dD
	if e == 0 {
		bG = dD
		bH = 804
		goto I
	}
	dE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gL = m.G29
	if dE == gL {
		goto bH
	}
	gM = m.G28
	if dE != gM {
		goto bI
	}
	dF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dF != 2 {
		ao = dF
		goto aw
	}
	dG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	an = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dH {
		dI = dG
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dH + 1
	gN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dI = gN
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = an
	bB = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if dJ <= 1073741823 {
		dQ = dJ
		dR = an
		bE = bB
		goto ax
	}
	aq = an
	ar = bB
ay:
	dS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dS {
		A = aq
		I = ar
		goto e
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dT
	if dT == 0 {
		d3 = e
		d4 = aq
		d5 = ar
		goto at
	}
	A = aq
	I = ar
	goto e
bK:
	dU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dU {
		goto az
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dV
	if dV != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
az:
	gV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(gV)+112))
	Q = m.T0[bF].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = Q
	if Q != 0 {
		goto bL
	}
	ej = 0
	goto ar
aA:
	bI = 804
	bJ = 0
	goto H
bI:
	h = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if h != 0 {
		goto bK
	}
	goto aA
ax:
	*(*int32)(unsafe.Add(a, uint32(bE))) = dQ + 1
	aq = dR
	ar = bE
	goto ay
bM:
	ap = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ap
	dO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dO {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dO + 1
bN:
	bD = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dP = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741824 <= dP {
		aq = ap
		ar = bD
		goto ay
	}
	dQ = dP
	dR = ap
	bE = bD
	goto ax
aw:
	if ao < 3 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	gO = m.G1
	gP = m.G17
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = m.Env.PyErr_Format(m, gQ, gO+122329, b+16)
	a = m.M
	goto aA
bH:
	dK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dK == 2 {
		goto bM
	}
	ao = dK
	goto aw
bO:
	bC = 0
	dL = 804
	if ao < bC {
		bI = dL
		bJ = bC
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao
	dM = m.G1
	if ao == 1 {
		goto bP
	}
	dN = 27185
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dM + dN
	gS = m.G17
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_Format(m, gT, dM+52540, b+32)
	a = m.M
	bI = dL
	bJ = bC
	goto H
bP:
	dN = 122704
	goto bQ
bL:
	as = m.T0[bF].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if as == 0 {
		ej = 1
		goto ar
	}
	dW = 0
	gW = m.T0[bF].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	gX = Fn10908(m, gW)
	a = m.M
	if dW <= gX {
		goto bG
	}
	dX = as
	dY = h
	dZ = 804
	d0 = dW
	goto aN
bD:
	g1 = m.Env.PyObject_GetAttr(m, c, d7)
	a = m.M
	J = g1
	goto bE
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	g2 = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[581])))
	if K == 0 {
		ei = c
		goto bR
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < d9 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = d9 + 1
bS:
	g3 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[557])))
	ea = m.Env.PyObject_VectorcallMethod(m, g4, b+144, int32(-2147483647), K)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eb {
		goto aB
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ec
	if ec != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aB:
	ed = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ed {
		goto aC
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ee
	if ee != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aC:
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eg {
		goto aD
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eh
	if eh != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aD:
	if ea != 0 {
		aW = ea
		aX = p
		aY = A
		aZ = I
		goto aO
	}
	ei = ef
bR:
	T = 0
	bM = ei
	bN = T
	bO = p
	bP = A
	bQ = I
	bR = 806
	bS = T
	bT = T
	bU = T
	bV = T
	bW = T
	goto R
bA:
	ep = 122704
	goto bB
}
