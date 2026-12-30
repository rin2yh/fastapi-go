//go:build !arm64 && !amd64

package p68

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p67"
	"unsafe"
)

func Fn1107(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn1003(m, o)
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
	Fn1103(m)
	a = m.M
	Fn992(m, eN+15914, ap, eN+4056)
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
	aV = Fn982(m, az, dm, dn)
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
	m.Env.PyErr_SetString(m, eV, eT+36494)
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
	bT = Fn995(m, a4)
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
	fo = Fn1014(m, cp, fn)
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
	gB = Fn1112(m, i, U)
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
	f0 = Fn1108(m, c, e)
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
	f5 = Fn1110(m, c, e)
	a = m.M
	T = f5
	goto f
bE:
	f1 = m.G32
	if c3 != f1 {
		goto j
	}
	f2 = Fn1109(m, c, e)
	a = m.M
	T = f2
	goto f
bF:
	f6 = m.G31
	if c4 != f6 {
		goto j
	}
	f7 = Fn1111(m, c, e)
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
	dc = Fn995(m, bn)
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
	gG = Fn1092(m, gF)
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
	g4 = m.Env.PyErr_Format(m, g3, g1+124702, b)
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
	d4 = Fn1102(m, g7, g8)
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
	d8 = Fn995(m, by)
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
	a0 = Fn982(m, aE, ei, ej)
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
func Fn2574(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g9, b, cV, ha, bk, cW, cb, cX, cc, cY, hb, hc, cd, cZ, ce, c0 int32
	var bl, hd, he, hf, hg, hh, c1, cf, cg, c2, hi, c3, c4, ch, ap, aq int32
	var hj, hk, hl, hm, c5, aw, c, ar, k, c6, hn, ho, c7, c8, bm, hp int32
	var c9, ax, e, ci, da, ay, az, t, q, y, u, v, w, hq, hr, db int32
	var hs, cj, dc, ck, dd, de, cl, cm, df, dg, ht, hu, hv, dh, di, dj int32
	var hw, as, hx, cn, hy, dk, hz, co, hA, hB, hC, hD, hE, hF, hG, hH int32
	var aA, hI, dl, dm, hJ, hK, hL, dn, hM, do, r, aB, dp, dq, dr, ds int32
	var hN, hO, cp, cq, dt, du, dv, dw, at, dx, aC, dy, dz, dA, dB, dC int32
	var dD, dE, dF, bn, f, dG, dH, dI, dJ, hP, hQ, o, dK, dL, bo, dM int32
	var hR, hS, dN, dO, dP, bp, dQ, hT, dR, hU, cr, bq, br, bs, dS, d int32
	var bt, aD, x, F, n, i, j, hV, hW, dT, hX, cs, dU, ct, dV, cu int32
	var dW, cv, dX, dY, hY, hZ, h0, dZ, d0, s, cw, d1, d2, d3, d4, h1 int32
	var h2, h, d5, d6, d7, d8, h3, h4, h5, h6, d9, ea, eb, ec, h7, cx int32
	var h8, aE, ed, ee, h9, ia, ib, ef, z, ic, eg, id, eh, ie, ig, A int32
	var ei, ej, ek, ih, ii, cy, cz, el, em, en, eo, ep, aF, au, eq, g int32
	var er, es, et, eu, ev, ew, ex, ij, ik, il, im, ey, ez, eA, eB, in int32
	var cA, io, aG, eC, eD, ip, iq, ir, eE, B, is, eF, it, eG, iu, iv int32
	var C, eH, eI, eJ, iw, ix, cB, cC, eK, eL, eM, eN, aH, av, eO, eP int32
	var iy, iz, bu, eQ, eR, eS, eT, eU, eV, eW, iA, iB, aI, aJ, eX, eY int32
	var cD, cE, eZ, e0, G, K, bv, bw, e1, bx, e2, e3, e4, e5, e6, e7 int32
	var e8, e9, fa, fb, iC, iD, l, fc, fd, aK, fe, iE, iF, ff, fg, by int32
	var fh, iG, fi, cF, fj, fk, aL, iH, iI, iJ, iK, fl, fm, fn, iL, iM int32
	var iN, bz, fo, cG, fp, cH, fq, fr, aM, aN, fs, ft, p, fu, fv, iO int32
	var cI, L, aO, fw, iP, iQ, fx, fy, fz, fA, fB, H, D, fC, fD, fE int32
	var fF, fG, fH, fI, iR, iS, aP, aQ, fJ, fK, cJ, cK, fL, fM, I, N int32
	var bA, bB, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, iT, cL, cM int32
	var fY, fZ, f0, iU, f1, f2, iV, iW, iX, f3, f4, cN, cO, f5, f6, f7 int32
	var f8, f9, ga, gb, gc, gd, ge, gf, cP, cQ, cR, cS, cT, cU, gg, gh int32
	var gi, gj, gk, gl, gm, gn, gp, bC, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, gq, O, P, Q, R, S int32
	var J, T, U, V, W, X, Y, gr, gs, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, b5, gt, gu, Z, aa, ab, ac, ad, ae, af, ag, ah, ai int32
	var gv, gw, gx, gy, gz, gA, gB, gC, aR, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, gD, a0, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, a1, a2, a3 int32
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, gO, gP, aj int32
	var ak, E, al, am, an, ao, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ int32
	var b6, g0, g1, b7, g2, g3, bh, b8, iY, iZ, i0, b9, g4, g5, ca, g6 int32
	var g7, g8, bi, bj int32
	var i1 int64
	_, _, _, _, _ = hf, iK, iN, iX, i0
	g9 = m.G0
	b = g9 - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	cV = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ha
	i1 = *(*int64)(unsafe.Add(a, uint32(cV)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i1
	if l3 == 0 {
		goto R
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bk < 0 {
		goto d
	}
	if bk == 0 {
		goto R
	}
	cW = l1 + l2<<2
	switch l2 {
	case 0:
		goto aS
	case 1:
		goto S
	case 2:
		goto aT
	default:
	}
aU:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	bl = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bl + 44441
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bl + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bl + 27538
	hd = m.G15
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = m.Env.PyErr_Format(m, he, bl+124398, b+48)
	a = m.M
e:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ca == 0 {
		goto o
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < g6 {
		goto o
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = g7
	if g7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
o:
	g8 = m.G1
	Fn2443(m, g8+44405, 381, g8+3187)
	a = m.M
	bi = b
	bj = 0
f:
	m.G0 = bi + 128
	return bj
d:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if b9 == 0 {
		goto e
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < g4 {
		goto e
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = g5
	if g5 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	b8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b8 + 44441
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b8 + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b8 + 27538
	iY = m.G15
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = m.Env.PyErr_Format(m, iZ, b8+124398, b+80)
	a = m.M
	goto d
aV:
	bh = ap + 2
	goto a
aW:
	bh = ap + 3
	goto a
g:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	c = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ar = 0
	k = m.Env.PyDict_New(m)
	a = m.M
	if k != 0 {
		goto aX
	}
	gD = 398
aY:
	a0 = 0
	gE = a0
	gF = a0
	gG = b
	gH = ar
	gI = k
	gJ = gD
	gK = a0
	gL = a0
	gM = a0
aZ:
	gN = m.G1
	Fn2443(m, gN+44405, gJ, gN+3187)
	a = m.M
	a1 = gE
	a2 = gF
	a3 = gG
	a4 = gH
	a5 = gI
	a6 = gK
	a7 = gL
	a8 = gM
p:
	if a5 == 0 {
		aj = a1
		ak = a2
		E = a3
		al = a4
		am = a6
		an = a7
		ao = a8
		goto q
	}
	a9 = a1
	ba = a2
	bb = a3
	bc = a4
	bd = a5
	be = a6
	bf = a7
	bg = a8
T:
	gO = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gO {
		aj = a9
		ak = ba
		E = bb
		al = bc
		am = be
		an = bf
		ao = bg
		goto q
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gP
	if gP != 0 {
		aj = a9
		ak = ba
		E = bb
		al = bc
		am = be
		an = bf
		ao = bg
		goto q
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	aj = a9
	ak = ba
	E = bb
	al = bc
	am = be
	an = bf
	ao = bg
q:
	if ao == 0 {
		goto r
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gQ {
		goto r
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gR
	if gR != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
r:
	if ak == 0 {
		goto s
	}
	gS = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gS {
		goto s
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gT
	if gT != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
s:
	if aj == 0 {
		goto t
	}
	gU = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gU {
		goto t
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gV
	if gV != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
t:
	if am == 0 {
		goto u
	}
	gW = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gW {
		goto u
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gX
	if gX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
u:
	if an == 0 {
		goto v
	}
	gY = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gY {
		goto v
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gZ
	if gZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
v:
	b6 = *(*int32)(unsafe.Add(a, uint32(E)+104))
	if b6 == 0 {
		goto w
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < g0 {
		goto w
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = g1
	if g1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
w:
	b7 = *(*int32)(unsafe.Add(a, uint32(E)+108))
	if b7 == 0 {
		bi = E
		bj = al
		goto f
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < g2 {
		bi = E
		bj = al
		goto f
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = g3
	if g3 != 0 {
		bi = E
		bj = al
		goto f
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
	bi = E
	bj = al
	goto f
U:
	c1 = (2 - l2) & 3
	if c1 == 0 {
		ch = l2
		goto a0
	}
	cf = l2
	cg = b + 104 + l2<<2
	c2 = c1
a1:
	hi = *(*int32)(unsafe.Add(a, uint32(cg)))
	if hi == 0 {
		bh = cf
		goto a
	}
	c3 = cf + 1
	c4 = c2 + -1
	if c4 != 0 {
		cf = c3
		cg = cg + 4
		c2 = c4
		goto a1
	}
	ch = c3
a0:
	if uint32(l2+1) < 3 {
		goto g
	}
	ap = ch
	aq = b + 104 + ch<<2
a2:
	hj = *(*int32)(unsafe.Add(a, uint32(aq)))
	if hj == 0 {
		bh = ap
		goto a
	}
	hk = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	if hk != 0 {
		goto a3
	}
	bh = ap + 1
	goto a
aS:
	hg = m.G1
	hh = Fn2528(m, l3, cW, b+112, b+104, l2, bk, hg+44441)
	a = m.M
	if hh < 0 {
		goto d
	}
	goto U
R:
	if l2 != 2 {
		goto aU
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l1)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < cZ {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = cZ + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < c0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = c0 + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ce
	goto g
S:
	cc = *(*int32)(unsafe.Add(a, uint32(l1)))
	cY = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < cY {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = cY + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cc
	hb = m.G1
	hc = Fn2528(m, l3, cW, b+112, b+104, l2, bk, hb+44441)
	a = m.M
	if hc < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto U
aT:
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < cX {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = cX + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cb
	goto S
a3:
	hl = *(*int32)(unsafe.Add(a, uint32(aq+8)))
	if hl == 0 {
		goto aV
	}
	hm = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	if hm == 0 {
		goto aW
	}
	c5 = ap + 4
	if c5 != 2 {
		ap = c5
		aq = aq + 16
		goto a2
	}
	goto g
aX:
	c6 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	hn = m.G14
	if c6 == hn {
		goto a8
	}
	ho = m.G13
	if c6 != ho {
		goto a9
	}
a8:
	c7 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < c7 {
		c8 = 0
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = c7 + 1
	c8 = 0
ba:
	e = aw
	ci = c8
	da = 0
bb:
	ay = b + 116
	az = 0
	t = az
	q = az
	y = da
	u = az
	v = az
	w = az
x:
	if ci != 0 {
		goto bc
	}
	hq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hr = m.G14
	db = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if hq != hr {
		goto bd
	}
	if db <= y {
		goto h
	}
	hs = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(hs+y<<2)))
	dc = *(*int32)(unsafe.Add(a, uint32(cj)))
	if dc < 1073741824 {
		de = dc
		cl = cj
		goto V
	}
	cm = cj
W:
	bn = y + 1
	f = cm
be:
	if q == 0 {
		goto y
	}
	dG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dG {
		goto y
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dH
	if dH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	dI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dI {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dI + 1
bf:
	dJ = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	o = m.Env.PyObject_VectorcallMethod(m, hQ, b+112, int32(-2147483646), int32(0))
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dK {
		goto X
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dL
	if dL != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
X:
	bo = 0
	if o != 0 {
		goto bg
	}
	dQ = 0
bh:
	cP = 0
	cQ = t
	cR = dQ
	cS = u
	cT = v
	cU = w
Y:
	gg = 0
	O = cP
	P = cQ
	Q = f
	R = cR
	S = gg
	J = e
	T = 400
	U = cS
	V = cT
	W = cU
	X = gg
	Y = bo
b:
	gr = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gr {
		goto Z
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gs
	if gs != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Z:
	if R == 0 {
		Z = O
		aa = P
		ab = Q
		ac = S
		ad = T
		ae = U
		af = V
		ag = W
		ah = X
		ai = Y
		goto z
	}
	bV = O
	bW = P
	bX = Q
	bY = R
	bZ = S
	b0 = T
	b1 = U
	b2 = V
	b3 = W
	b4 = X
	b5 = Y
bi:
	gt = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < gt {
		Z = bV
		aa = bW
		ab = bX
		ac = bZ
		ad = b0
		ae = b1
		af = b2
		ag = b3
		ah = b4
		ai = b5
		goto z
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = gu
	if gu != 0 {
		Z = bV
		aa = bW
		ab = bX
		ac = bZ
		ad = b0
		ae = b1
		af = b2
		ag = b3
		ah = b4
		ai = b5
		goto z
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	Z = bV
	aa = bW
	ab = bX
	ac = bZ
	ad = b0
	ae = b1
	af = b2
	ag = b3
	ah = b4
	ai = b5
z:
	if Z == 0 {
		goto A
	}
	gv = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gv {
		goto A
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gw
	if gw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
A:
	if ai == 0 {
		goto B
	}
	gx = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gx {
		goto B
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gy
	if gy != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
B:
	if ac == 0 {
		goto C
	}
	gz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gz {
		goto C
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gA
	if gA != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
C:
	if ah == 0 {
		aR = aa
		aS = b
		aT = ab
		aU = ar
		aV = k
		aW = ad
		aX = ae
		aY = af
		aZ = ag
		goto i
	}
	gB = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gB {
		aR = aa
		aS = b
		aT = ab
		aU = ar
		aV = k
		aW = ad
		aX = ae
		aY = af
		aZ = ag
		goto i
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gC
	if gC != 0 {
		aR = aa
		aS = b
		aT = ab
		aU = ar
		aV = k
		aW = ad
		aX = ae
		aY = af
		aZ = ag
		goto i
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	aR = aa
	aS = b
	aT = ab
	aU = ar
	aV = k
	aW = ad
	aX = ae
	aY = af
	aZ = ag
i:
	gE = aX
	gF = aR
	gG = aS
	gH = aU
	gI = aV
	gJ = aW
	gK = aY
	gL = aZ
	gM = aT
	goto aZ
j:
	gq = 0
	O = bL
	P = bM
	Q = bN
	R = bO
	S = gq
	J = bP
	T = bQ
	U = bR
	V = bS
	W = bT
	X = gq
	Y = bU
	goto b
k:
	bL = bC
	bM = bD
	bN = bE
	bO = bF
	bP = bG
	bQ = bH
	bR = bI
	bS = bJ
	bT = bK
	bU = 0
	goto j
aa:
	gp = 0
	bC = gp
	bD = gh
	bE = gi
	bF = gp
	bG = gj
	bH = gk
	bI = gl
	bJ = gm
	bK = gn
	goto k
a9:
	bm = m.Env.PyObject_GetIter(m, aw)
	a = m.M
	if bm == 0 {
		gD = 399
		goto aY
	}
	hp = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(hp)+112))
	if c9 != 0 {
		e = bm
		ci = c9
		da = -1
		goto bb
	}
	ax = 0
	gh = ax
	gi = ax
	gj = bm
	gk = 399
	gl = ax
	gm = ax
	gn = ax
	goto aa
ab:
	bL = d
	bM = h
	bN = f
	bO = 0
	bP = e
	bQ = 406
	bR = n
	bS = i
	bT = j
	bU = bo
	goto j
ac:
	gf = 0
	O = d
	P = h
	Q = f
	R = gf
	S = gb
	J = e
	T = gc
	U = gd
	V = i
	W = j
	X = gf
	Y = ge
	goto b
ad:
	ga = 0
	O = d
	P = h
	Q = f
	R = f7
	S = ev
	J = e
	T = f8
	U = f9
	V = i
	W = j
	X = ga
	Y = ga
	goto b
ae:
	f7 = 0
	f8 = f5
	f9 = f6
	goto ad
D:
	bC = d
	bD = h
	bE = f
	bF = cN
	bG = e
	bH = cO
	bI = g
	bJ = i
	bK = j
	goto k
af:
	f5 = f4
	f6 = g
	goto ae
ag:
	f4 = 408
	goto af
ah:
	bL = d
	bM = h
	bN = f
	bO = l
	bP = e
	bQ = aK
	bR = g
	bS = i
	bT = j
	bU = fl
	goto j
ai:
	fZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fZ {
		goto aj
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = f0
	if f0 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aj:
	iU = Fn2558(m)
	a = m.M
	if iU != 0 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fY
	f1 = m.G1
	if L != 0 {
		goto bk
	}
	f2 = 27538
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f1 + f2
	iV = m.G9
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = m.Env.PyErr_Format(m, iW, f1+52812, b+32)
	a = m.M
bj:
	f3 = 0
	O = d
	P = h
	Q = f
	R = 0
	S = f3
	J = e
	T = aK
	U = g
	V = i
	W = j
	X = L
	Y = f3
	goto b
E:
	bC = d
	bD = h
	bE = f
	bF = cL
	bG = e
	bH = cM
	bI = g
	bJ = D
	bK = H
	goto k
F:
	a9 = g
	ba = h
	bb = b
	bc = fO
	bd = k
	be = D
	bf = H
	bg = f
	goto T
bm:
	cL = fX
	cM = 417
	goto E
h:
	dh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dh {
		goto ak
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = di
	if di != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ak:
	dj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dj {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dj + 1
bn:
	hw = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[13])))
	if as == 0 {
		goto al
	}
	hx = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[14])))
	if cn == 4 {
		goto bo
	}
	switch cn + -128 {
	case 0:
		goto bp
	case 1:
		goto al
	case 2:
		goto bq
	default:
	}
	switch cn + -1 {
	case 0:
		goto br
	default:
	case 2:
		goto bs
	}
al:
	hH = m.G0
	aA = hH - 16
	m.G0 = aA
	hI = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[15])))
	if dl != 0 {
		dn = dl
		goto bt
	}
	dm = 0
	hJ = Fn2576(m)
	a = m.M
	if hJ < dm {
		do = dm
		goto bu
	}
	hK = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[15])))
	dn = hL
bt:
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = 0
	hM = Fn2432(m, dn, aA+12, -2147483647)
	a = m.M
	do = hM
bu:
	m.G0 = aA + 16
	r = do
c:
	if r != 0 {
		goto bv
	}
	dp = 0
bw:
	dq = 0
	bV = dq
	bW = t
	bX = q
	bY = c
	bZ = 0
	b0 = 418
	b1 = u
	b2 = v
	b3 = w
	b4 = dp
	b5 = dq
	goto bi
bc:
	df = m.T0[ci].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if df != 0 {
		bn = y
		f = df
		goto be
	}
	dg = m.Env.PyErr_Occurred(m)
	a = m.M
	if dg == 0 {
		goto h
	}
	ht = m.G25
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = Fn2467(m, dg, hu)
	a = m.M
	if hv != 0 {
		goto bx
	}
	gh = t
	gi = q
	gj = e
	gk = 399
	gl = u
	gm = v
	gn = w
	goto aa
V:
	*(*int32)(unsafe.Add(a, uint32(cl))) = de + 1
	cm = cl
	goto W
bd:
	if db <= y {
		goto h
	}
	ck = *(*int32)(unsafe.Add(a, uint32(e+16+y<<2)))
	dd = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < dd {
		cm = ck
		goto W
	}
	de = dd
	cl = ck
	goto V
bx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
br:
	hE = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[16])))
	hG = m.T0[as].(func(*base.Module, int32, int32) int32)(m, k, hF)
	a = m.M
	r = hG
	goto c
bs:
	hB = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[16])))
	hD = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, k, hC, 0)
	a = m.M
	r = hD
	goto c
bq:
	co = 0
	hA = m.T0[as].(func(*base.Module, int32, int32, int32, int32) int32)(m, k, co, co, co)
	a = m.M
	r = hA
	goto c
bp:
	dk = 0
	hz = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, k, dk, dk)
	a = m.M
	r = hz
	goto c
bo:
	hy = m.T0[as].(func(*base.Module, int32, int32) int32)(m, k, 0)
	a = m.M
	r = hy
	goto c
by:
	dr = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dr {
		goto am
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ds
	if ds != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
am:
	hN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hO = m.G12
	if hN == hO {
		goto bz
	}
	at = 0
	dx = -2147483647
	aC = c
	dy = ay
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = at
	dz = Fn2432(m, aC, dy, dx)
	a = m.M
	if at == 0 {
		goto G
	}
	dA = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dA {
		goto G
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dB
	if dB != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
G:
	dC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dC {
		goto an
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dD
	if dD != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
an:
	dE = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dE {
		goto ao
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dF
	if dF != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ao:
	if dz == 0 {
		goto bB
	}
	a9 = u
	ba = t
	bb = b
	bc = dz
	bd = k
	be = v
	bf = w
	bg = q
	goto T
bv:
	aB = m.Env.PySequence_List(m, r)
	a = m.M
	if aB != 0 {
		goto by
	}
	dp = r
	goto bw
bz:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < dt {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = dt + 1
bC:
	du = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < du {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = du + 1
bD:
	dv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dv {
		goto ap
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dw
	if dw != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ap:
	at = cq
	dx = 2
	aC = cp
	dy = b + 112
	goto bA
bB:
	aR = t
	aS = b
	aT = q
	aU = ar
	aV = k
	aW = 418
	aX = u
	aY = v
	aZ = w
	goto i
l:
	x = t
	F = bt
	n = u
	i = v
	j = w
aq:
	if aD != 0 {
		goto bE
	}
	hV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hW = m.G14
	dT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if hV != hW {
		goto bF
	}
	if dT <= F {
		goto m
	}
	hX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(hX+F<<2)))
	dU = *(*int32)(unsafe.Add(a, uint32(cs)))
	if dU < 1073741824 {
		cu = cs
		dW = dU
		goto ar
	}
	cv = cs
as:
	s = cv
	cw = F + 1
bG:
	if x == 0 {
		goto H
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < d1 {
		goto H
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d2
	if d2 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
H:
	d3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d3 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = d3 + 1
bH:
	d4 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	h = m.Env.PyObject_VectorcallMethod(m, h2, b+112, int32(-2147483646), int32(0))
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d5 {
		goto at
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d6
	if d6 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
at:
	if h != 0 {
		goto bI
	}
	bL = d
	bM = s
	bN = f
	bO = 0
	bP = e
	bQ = 402
	bR = n
	bS = i
	bT = j
	bU = bo
	goto j
au:
	if 1073741823 < cr {
		d = bq
		bt = br
		aD = bs
		goto l
	}
	dS = cr + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dS
	if dS != 0 {
		d = bq
		bt = br
		aD = bs
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	d = bq
	bt = br
	aD = bs
	goto l
bJ:
	hT = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(hT)+112))
	if dR != 0 {
		goto bK
	}
	cP = bp
	cQ = t
	cR = o
	cS = u
	cT = v
	cU = w
	goto Y
bg:
	dM = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hR = m.G14
	if dM == hR {
		goto bL
	}
	hS = m.G13
	if dM != hS {
		goto bM
	}
bL:
	dN = *(*int32)(unsafe.Add(a, uint32(o)))
	if dN <= 1073741823 {
		goto bN
	}
	d = o
	bt = 0
	aD = 0
	goto l
bM:
	bp = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if bp != 0 {
		goto bJ
	}
	dQ = o
	goto bh
bN:
	dO = dN + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = dO
	dP = 0
	cr = dO
	bq = o
	br = dP
	bs = dP
	goto au
bK:
	hU = *(*int32)(unsafe.Add(a, uint32(o)))
	cr = hU
	bq = bp
	br = -1
	bs = dR
	goto au
m:
	dZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dZ {
		t = x
		q = f
		y = bn
		u = n
		v = i
		w = j
		goto x
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d0
	if d0 != 0 {
		t = x
		q = f
		y = bn
		u = n
		v = i
		w = j
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	t = x
	q = f
	y = bn
	u = n
	v = i
	w = j
	goto x
bE:
	dX = m.T0[aD].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if dX != 0 {
		s = dX
		cw = F
		goto bG
	}
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY == 0 {
		goto m
	}
	hY = m.G25
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = Fn2467(m, dY, hZ)
	a = m.M
	if h0 != 0 {
		goto bO
	}
	cP = d
	cQ = x
	cR = 0
	cS = n
	cT = i
	cU = j
	goto Y
ar:
	*(*int32)(unsafe.Add(a, uint32(cu))) = dW + 1
	cv = cu
	goto as
bF:
	if dT <= F {
		goto m
	}
	ct = *(*int32)(unsafe.Add(a, uint32(d+16+F<<2)))
	dV = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < dV {
		cv = ct
		goto as
	}
	cu = ct
	dW = dV
	goto ar
bO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
bI:
	d7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d7 {
		goto av
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d8
	if d8 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
av:
	h3 = m.G18
	if h == h3 {
		goto aw
	}
	h4 = m.G17
	if h == h4 {
		goto aw
	}
	h5 = m.G5
	if h != h5 {
		goto bP
	}
aw:
	h6 = m.G18
	eb = base.B2i32(h == h6)
bQ:
	if eb == 0 {
		x = h
		F = cw
		goto aq
	}
	ec = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[19])))
	cx = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[20])))
	h8 = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, h7, cx, h8)
	a = m.M
	if aE == 0 {
		goto bR
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ed {
		z = aE
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = ed + 1
	z = aE
ax:
	ic = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[21])))
	id = *(*int32)(unsafe.Add(a, uint32(z)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(id)+72))
	if eh == 0 {
		goto bS
	}
	ie = m.T0[eh].(func(*base.Module, int32, int32) int32)(m, z, eg)
	a = m.M
	A = ie
bT:
	ei = 406
	if A != 0 {
		goto bU
	}
	gb = z
	gc = ei
	gd = n
	ge = bo
	goto ac
bP:
	d9 = 0
	ea = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if d9 <= ea {
		eb = ea
		goto bQ
	}
	bC = d
	bD = h
	bE = f
	bF = d9
	bG = e
	bH = 404
	bI = n
	bJ = i
	bK = j
	goto k
bR:
	ee = m.Env.PyErr_Occurred(m)
	a = m.M
	if ee == 0 {
		goto bV
	}
	h9 = m.G22
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = m.Env.PyErr_GivenExceptionMatches(m, ee, ia)
	a = m.M
	if ib == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bV:
	ef = Fn2446(m, cx)
	a = m.M
	if ef == 0 {
		goto ab
	}
	z = ef
	goto ax
bS:
	ig = m.Env.PyObject_GetAttr(m, z, eg)
	a = m.M
	A = ig
	goto bT
bU:
	ej = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ej {
		goto ay
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ek
	if ek != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ay:
	ih = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ii = m.G12
	if ih == ii {
		goto bW
	}
	ep = -2147483647
	aF = A
	au = 0
	eq = ay
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = au
	g = Fn2432(m, aF, eq, ep)
	a = m.M
	if au == 0 {
		goto I
	}
	er = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < er {
		goto I
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = es
	if es != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
I:
	et = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < et {
		goto az
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eu
	if eu != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
az:
	ev = 0
	if g != 0 {
		goto bY
	}
	f5 = ei
	f6 = n
	goto ae
bW:
	cy = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(A)+12))
	el = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < el {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = el + 1
bZ:
	em = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < em {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = em + 1
b0:
	en = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < en {
		goto aA
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eo
	if eo != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aA:
	ep = 2
	aF = cy
	au = cz
	eq = b + 112
	goto bX
bY:
	if n == 0 {
		goto J
	}
	ew = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ew {
		goto J
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ex
	if ex != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	ij = m.G18
	if g == ij {
		goto aB
	}
	ik = m.G17
	if g == ik {
		goto aB
	}
	il = m.G5
	if g != il {
		goto b1
	}
aB:
	im = m.G18
	eA = base.B2i32(g == im)
b2:
	if eA != 0 {
		goto b3
	}
	eB = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[19])))
	cA = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[22])))
	io = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, in, cA, io)
	a = m.M
	if aG == 0 {
		goto b4
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eC {
		B = aG
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = eC + 1
	B = aG
aC:
	is = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[23])))
	it = *(*int32)(unsafe.Add(a, uint32(B)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(it)+72))
	if eG == 0 {
		goto b5
	}
	iu = m.T0[eG].(func(*base.Module, int32, int32) int32)(m, B, eF)
	a = m.M
	C = iu
b6:
	eH = 408
	if C != 0 {
		goto b7
	}
	gb = ev
	gc = eH
	gd = g
	ge = B
	goto ac
b1:
	ey = 0
	ez = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if ey <= ez {
		eA = ez
		goto b2
	}
	cN = ey
	cO = 407
	goto D
b3:
	fa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fa {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fa + 1
b8:
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fb
	iC = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	l = m.Env.PyObject_VectorcallMethod(m, iD, b+112, int32(-2147483647), fb)
	a = m.M
	fc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fc {
		goto aD
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fd
	if fd != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aD:
	aK = 413
	if l == 0 {
		f4 = aK
		goto af
	}
	fe = *(*int32)(unsafe.Add(a, uint32(l)+4))
	iE = m.G13
	if fe == iE {
		goto b9
	}
	iF = m.G14
	if fe != iF {
		goto ca
	}
	ff = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ff != 2 {
		aL = ff
		goto aE
	}
	fg = *(*int32)(unsafe.Add(a, uint32(l)+12))
	by = *(*int32)(unsafe.Add(a, uint32(fg)))
	fh = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fh {
		fi = fg
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = fh + 1
	iG = *(*int32)(unsafe.Add(a, uint32(l)+12))
	fi = iG
cb:
	cF = *(*int32)(unsafe.Add(a, uint32(fi)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(cF)))
	if fj <= 1073741823 {
		cH = cF
		fq = fj
		fr = by
		goto aF
	}
	aM = cF
	aN = by
aG:
	fs = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fs {
		H = aM
		D = aN
		goto n
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ft
	if ft == 0 {
		fz = l
		fA = aM
		fB = aN
		goto aH
	}
	H = aM
	D = aN
n:
	if i == 0 {
		goto K
	}
	fC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fC {
		goto K
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fD
	if fD != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	if j == 0 {
		goto L
	}
	fE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fE {
		goto L
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fF
	if fF != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	fG = 0
	fH = m.Env.PyDict_Contains(m, k, D)
	a = m.M
	if fG <= fH {
		goto cc
	}
	cL = fG
	cM = 415
	goto E
b4:
	eD = m.Env.PyErr_Occurred(m)
	a = m.M
	if eD == 0 {
		goto cd
	}
	ip = m.G22
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = m.Env.PyErr_GivenExceptionMatches(m, eD, iq)
	a = m.M
	if ir == 0 {
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cd:
	eE = Fn2446(m, cA)
	a = m.M
	if eE == 0 {
		goto ag
	}
	B = eE
	goto aC
b5:
	iv = m.Env.PyObject_GetAttr(m, B, eF)
	a = m.M
	C = iv
	goto b6
b7:
	eI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eI {
		goto aI
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eJ
	if eJ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aI:
	iw = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ix = m.G12
	if iw == ix {
		goto ce
	}
	aH = C
	av = 0
	eO = -2147483646
	eP = ay
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	iy = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = iz
	bu = Fn2432(m, aH, eP, eO)
	a = m.M
	if av == 0 {
		goto M
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eQ {
		goto M
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eR
	if eR != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
M:
	eS = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eS {
		goto aJ
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eT
	if eT != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aJ:
	if bu != 0 {
		goto cg
	}
	cN = 0
	cO = eH
	goto D
ce:
	cB = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(C)+12))
	eK = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < eK {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = eK + 1
ch:
	eL = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < eL {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = eL + 1
ci:
	eM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eM {
		goto aK
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eN
	if eN != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aK:
	aH = cB
	av = cC
	eO = 3
	eP = b + 112
	goto cf
cg:
	eU = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < eU {
		goto aL
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = eV
	if eV != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aL:
	eW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eW {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eW + 1
cj:
	iA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iB = m.G12
	if iA == iB {
		goto ck
	}
	G = 0
	K = c
	bv = -2147483648
	bw = ay
N:
	e1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	bx = Fn2432(m, K, bw, bv)
	a = m.M
	if G == e1 {
		goto O
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < e2 {
		goto O
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e3
	if e3 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
O:
	e4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < e4 {
		goto aM
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = e5
	if e5 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aM:
	if bx != 0 {
		goto cl
	}
	cN = 0
	cO = 412
	goto D
ck:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eX = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eX {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eX + 1
cm:
	eY = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eY {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = eY + 1
cn:
	cD = 1
	cE = b + 112
	eZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eZ {
		G = aJ
		K = aI
		bv = cD
		bw = cE
		goto N
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e0
	if e0 != 0 {
		G = aJ
		K = aI
		bv = cD
		bw = cE
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	G = aJ
	K = aI
	bv = cD
	bw = cE
	goto N
cl:
	e6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e6 {
		goto aN
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = e7
	if e7 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aN:
	e8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(e8 <= 1073741823) {
		a1 = g
		a2 = h
		a3 = b
		a4 = bx
		a5 = k
		a6 = i
		a7 = j
		a8 = f
		goto p
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e9
	if e9 != 0 {
		a1 = g
		a2 = h
		a3 = b
		a4 = bx
		a5 = k
		a6 = i
		a7 = j
		a8 = f
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	a1 = g
	a2 = h
	a3 = b
	a4 = bx
	a5 = k
	a6 = i
	a7 = j
	a8 = f
	goto p
aH:
	m.Env.X_Py_Dealloc(m, fz)
	a = m.M
	H = fA
	D = fB
	goto n
co:
	fu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fu {
		goto aO
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fv
	if fv != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aO:
	iO = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(iO)+112))
	L = m.T0[cI].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if L != 0 {
		goto cp
	}
	fY = 0
	goto ai
aP:
	f7 = l
	f8 = aK
	f9 = g
	goto ad
ca:
	p = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if p != 0 {
		goto co
	}
	goto aP
aF:
	*(*int32)(unsafe.Add(a, uint32(cH))) = fq + 1
	aM = cH
	aN = fr
	goto aG
cq:
	bz = *(*int32)(unsafe.Add(a, uint32(l)+16))
	fo = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < fo {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = fo + 1
cr:
	cG = *(*int32)(unsafe.Add(a, uint32(l)+20))
	fp = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741824 <= fp {
		aM = cG
		aN = bz
		goto aG
	}
	cH = cG
	fq = fp
	fr = bz
	goto aF
aE:
	if aL < 3 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	iH = m.G1
	iI = m.G9
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	iK = m.Env.PyErr_Format(m, iJ, iH+124482, b)
	a = m.M
	goto aP
b9:
	fk = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if fk == 2 {
		goto cq
	}
	aL = fk
	goto aE
cs:
	fl = 0
	if aL < fl {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aL
	fm = m.G1
	if aL == 1 {
		goto ct
	}
	fn = 27538
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fm + fn
	iL = m.G9
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = m.Env.PyErr_Format(m, iM, fm+52812, b+16)
	a = m.M
	goto ah
ct:
	fn = 124857
	goto cu
cp:
	aO = m.T0[cI].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if aO == 0 {
		fY = 1
		goto ai
	}
	fw = 0
	iP = m.T0[cI].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	iQ = Fn2557(m, iP)
	a = m.M
	if !(fw <= iQ) {
		O = d
		P = h
		Q = f
		R = fw
		S = aO
		J = e
		T = aK
		U = g
		V = i
		W = j
		X = L
		Y = p
		goto b
	}
	fx = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fx {
		H = aO
		D = L
		goto n
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fy
	if fy != 0 {
		H = aO
		D = L
		goto n
	}
	fz = p
	fA = aO
	fB = L
	goto aH
cc:
	if fH != 1 {
		goto cv
	}
	fI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fI {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fI + 1
cw:
	iR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iS = m.G12
	if iR == iS {
		goto cx
	}
	I = 0
	N = c
	bA = -2147483648
	bB = ay
P:
	fN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fN
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	fO = Fn2432(m, N, bB, bA)
	a = m.M
	if I == fN {
		goto Q
	}
	fP = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fP {
		goto Q
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fQ
	if fQ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Q:
	fR = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fR {
		goto aQ
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fS
	if fS != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aQ:
	if fO != 0 {
		goto cy
	}
	cL = 0
	cM = 416
	goto E
cv:
	fX = 0
	iT = m.Env.PyDict_SetItem(m, k, D, H)
	a = m.M
	if fX <= iT {
		x = h
		F = cw
		n = g
		i = D
		j = H
		goto aq
	}
	goto bm
cx:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fJ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fJ {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fJ + 1
cz:
	fK = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fK {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = fK + 1
cA:
	cJ = 1
	cK = b + 112
	fL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fL {
		I = aQ
		N = aP
		bA = cJ
		bB = cK
		goto P
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fM
	if fM != 0 {
		I = aQ
		N = aP
		bA = cJ
		bB = cK
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	I = aQ
	N = aP
	bA = cJ
	bB = cK
	goto P
cy:
	fT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fT {
		goto aR
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fU
	if fU != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aR:
	fV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fV {
		goto F
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fW
	if fW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto F
bk:
	f2 = 124857
	goto bl
}
func Fn6032(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bl, eA, b, bm, am, bn, aJ, bo, aK, bp, aL, bq, eB, eC, aM, br int32
	var aN, bs, aO, bt, an, eD, eE, eF, eG, eH, bu, bv, aP, aQ, eI, aR int32
	var aS, N, O, eJ, eK, eL, eM, bw, k, B, c, ao, bx, eN, aT, eO int32
	var Y, by, bz, eP, eQ, eR, bA, o, eS, bB, eT, bC, eU, eV, w, ap int32
	var bD, eW, eX, aU, aV, bE, bF, bG, bH, bI, P, Z, bJ, p, bK, bL int32
	var bM, bN, aW, eY, eZ, e0, e1, bO, bP, aX, aY, bQ, bR, bS, bT, bU int32
	var e2, e3, bV, bW, bX, bY, bZ, e4, aZ, e5, aa, b0, b1, e6, e7, e8 int32
	var b2, x, e9, b3, fa, b4, fb, fc, y, b5, b6, fd, fe, a0, a1, b7 int32
	var b8, b9, ca, cb, Q, ab, cc, q, cd, ce, cf, cg, R, ff, fg, fh int32
	var fi, ch, ci, cj, ck, cl, cm, fj, fk, cn, co, cp, cq, cr, fl, a2 int32
	var fm, ac, cs, ct, fn, fo, fp, cu, r, fq, cv, fr, cw, fs, ft, z int32
	var aq, cx, fu, fv, a3, a4, cy, cz, cA, cB, cC, ad, S, cD, s, cE int32
	var cF, cG, cH, fw, fx, fy, fz, cI, cJ, a5, cK, cL, cM, cN, T, fA int32
	var fB, cO, ae, cP, cQ, fC, fD, cR, cS, cT, cU, cV, fE, fF, cW, C int32
	var cX, cY, fG, cZ, c0, I, fH, c1, fI, c2, fJ, fK, l, c3, fL, fM int32
	var j, c4, a6, c5, c6, c7, fN, c8, fO, fP, af, ag, c9, da, a7, a8 int32
	var db, dc, ar, J, ah, as, dd, de, df, fQ, fR, fS, at, a9, dg, dh int32
	var fT, fU, fV, fW, fX, fY, fZ, f0, ba, f1, f2, f3, d, f4, f5, f6 int32
	var D, f7, di, f8, dj, f9, ga, A, gb, dk, dl, gc, gd, bb, bc, dm int32
	var dn, do, dp, dq, bd, ai, dr, t, ds, dt, ge, gf, gg, gh, gi, du int32
	var gj, dv, dw, dx, dy, gk, gl, dz, dA, dB, dC, gm, gn, gp, dD, E int32
	var gq, gr, be, bf, dE, dF, dG, dH, dI, bg, aj, dJ, u, dK, dL, gs int32
	var gt, gu, gv, gw, dM, gx, dN, dO, dP, dQ, gy, gz, dR, dS, dT, dU int32
	var gA, dV, gB, dW, gC, gD, n, gE, gF, gG, gH, gI, dX, gJ, dY, dZ int32
	var d0, au, gK, gL, d1, d2, d3, d4, gM, gN, d5, d6, d7, d8, d9, ea int32
	var gO, gP, gQ, gR, eb, ec, ed, av, aw, ax, ay, ee, ef, bh, bi, bj int32
	var bk, U, V, W, X, eg, eh, h, i, e, f, g, ei, az, aA, aB int32
	var F, G, H, ej, ek, K, L, el, em, v, aC, en, eo, aD, ep, eq int32
	var aE, er, es, ak, aF, gS, gT, gU, aG, et, eu, aH, ev, ew, aI, ex int32
	var ey, ez, al int32
	var gV, gW int64
	_, _ = eF, gU
	bl = 0
	eA = m.G0
	b = eA - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	bm = m.G1
	gV = *(*int64)(unsafe.Add(a, uint32(bm)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(bm)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gW
	if l3 == bl {
		goto x
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am < 0 {
		goto f
	}
	if am == 0 {
		goto x
	}
	bn = l1 + l2<<2
	switch l2 {
	case 0:
		goto ax
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto ay
	default:
	}
az:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = an + 62022
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an + 27538
	eD = m.G15
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_Format(m, eE, an+124398, b)
	a = m.M
g:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aH == 0 {
		goto k
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ev {
		goto k
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ew
	if ew != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
k:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aI == 0 {
		goto l
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ex {
		goto l
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ey
	if ey != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
l:
	ez = m.G1
	Fn5680(m, ez+61971, 1246, ez+3791)
	a = m.M
	al = 0
h:
	m.G0 = b + 112
	return al
f:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aG == 0 {
		goto g
	}
	et = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < et {
		goto g
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eu
	if eu != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	aF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aF + 62022
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aF + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aF + 27538
	gS = m.G15
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_Format(m, gT, aF+124398, b+32)
	a = m.M
	goto f
aA:
	ak = O + 2
	goto d
aB:
	ak = O + 3
	goto d
aC:
	ak = l2 + aQ
	goto d
i:
	k = *(*int32)(unsafe.Add(a, uint32(b)+96))
	B = *(*int32)(unsafe.Add(a, uint32(b)+92))
	c = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ao
	bx = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[28])))
	aT = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[29])))
	eO = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, eN, aT, eO)
	a = m.M
	if Y == ao {
		goto aD
	}
	by = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < by {
		o = Y
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = by + 1
	o = Y
A:
	eS = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[30])))
	eT = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(eT)+72))
	if bC == 0 {
		goto aE
	}
	eU = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, o, bB)
	a = m.M
	w = eU
aF:
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if w == 0 {
		goto aG
	}
	if 1073741823 < ap {
		goto B
	}
	bD = ap + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bD
	if bD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	eW = *(*int32)(unsafe.Add(a, uint32(w)+4))
	eX = m.G12
	if eW == eX {
		goto aH
	}
	bI = b + 68
	P = 0
	Z = w
	bJ = -2147483647
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	p = Fn5667(m, Z, bI, bJ)
	a = m.M
	if P == 0 {
		goto m
	}
	bK = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bK {
		goto m
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bL
	if bL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
m:
	bM = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bM {
		goto C
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bN
	if bN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
C:
	aW = 0
	if p != 0 {
		goto aJ
	}
	h = aW
	i = 1251
b:
	e = 0
	f = h
	g = i
a:
	ei = m.G1
	Fn5680(m, ei+61971, g, ei+3791)
	a = m.M
	az = 0
	aA = e
	aB = f
D:
	if aA == 0 {
		K = az
		L = aB
		goto n
	}
	F = az
	G = aA
	H = aB
e:
	ej = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ej {
		K = F
		L = H
		goto n
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ek
	if ek != 0 {
		K = F
		L = H
		goto n
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	K = F
	L = H
n:
	if L == 0 {
		v = K
		goto c
	}
	el = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < el {
		v = K
		goto c
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = em
	if em != 0 {
		v = K
		goto c
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	v = K
c:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aC == 0 {
		goto o
	}
	en = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < en {
		goto o
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eo
	if eo != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
o:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aD == 0 {
		goto p
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ep {
		goto p
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eq
	if eq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
p:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aE == 0 {
		al = v
		goto h
	}
	er = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < er {
		al = v
		goto h
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = es
	if es != 0 {
		al = v
		goto h
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	al = v
	goto h
E:
	bu = 3
	bv = l2 & bu
	if bv == bu {
		aS = l2
		goto aK
	}
	aP = b + 88 + l2<<2
	aQ = 0
aL:
	eI = *(*int32)(unsafe.Add(a, uint32(aP)))
	if eI == 0 {
		goto aC
	}
	aR = aQ + 1
	if bv^aR != 3 {
		aP = aP + 4
		aQ = aR
		goto aL
	}
	aS = l2 + aR
aK:
	if uint32(l2) < 3 {
		goto i
	}
	N = b + 88 + aS<<2
	O = aS
aM:
	eJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if eJ == 0 {
		ak = O
		goto d
	}
	eK = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if eK != 0 {
		goto aN
	}
	ak = O + 1
	goto d
ax:
	eG = m.G1
	eH = Fn5882(m, l3, bn, b+64, b+88, l2, am, eG+62022)
	a = m.M
	if eH < 0 {
		goto f
	}
	goto E
x:
	if l2 != 3 {
		goto az
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < br {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = br + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bs {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bs + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bt {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bt + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aO
	goto i
y:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bq {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bq + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aL
	eB = m.G1
	eC = Fn5882(m, l3, bn, b+64, b+88, l2, am, eB+62022)
	a = m.M
	if eC < 0 {
		goto f
	}
	if 2 < uint32(l2) {
		goto i
	}
	goto E
z:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bp {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bp + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aK
	goto y
ay:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bo {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bo + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aJ
	goto z
aN:
	eL = *(*int32)(unsafe.Add(a, uint32(N+8)))
	if eL == 0 {
		goto aA
	}
	eM = *(*int32)(unsafe.Add(a, uint32(N+12)))
	if eM == 0 {
		goto aB
	}
	bw = O + 4
	if bw != 3 {
		N = N + 16
		O = bw
		goto aM
	}
	goto i
F:
	h = 0
	i = 1251
	goto b
aD:
	bz = m.Env.PyErr_Occurred(m)
	a = m.M
	if bz == 0 {
		goto aU
	}
	eP = m.G22
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = m.Env.PyErr_GivenExceptionMatches(m, bz, eQ)
	a = m.M
	if eR == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aU:
	bA = Fn5683(m, aT)
	a = m.M
	if bA == 0 {
		goto F
	}
	o = bA
	goto A
aE:
	eV = m.Env.PyObject_GetAttr(m, o, bB)
	a = m.M
	w = eV
	goto aF
j:
	eg = *(*int32)(unsafe.Add(a, uint32(U)))
	if eg <= 1073741823 {
		goto aV
	}
	e = V
	f = X
	g = W
	goto a
q:
	U = bi
	V = 0
	W = bj
	X = bk
	goto j
G:
	bS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bS {
		goto H
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bT
	if bT != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	if bR == 0 {
		goto aW
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bU {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bU + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	e2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bV = 0
	bW = m.Env.PyObject_VectorcallMethod(m, e3, b+64, int32(-2147483645), bV)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bX {
		goto I
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bY
	if bY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	if bW != 0 {
		v = bW
		goto c
	}
	h = bV
	i = 1252
	goto b
aG:
	aX = 0
	aY = 1251
	if 1073741823 < ap {
		h = aX
		i = aY
		goto b
	}
	bQ = ap + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bQ
	if bQ != 0 {
		h = aX
		i = aY
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	h = aX
	i = aY
	goto b
aH:
	aU = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bE {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bE + 1
aY:
	bF = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bF {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bF + 1
aZ:
	bG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bG {
		goto J
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bH
	if bH != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
J:
	bI = b + 64
	P = aV
	Z = aU
	bJ = 2
	goto aI
aJ:
	eY = m.G18
	if p == eY {
		goto K
	}
	eZ = m.G17
	if p == eZ {
		goto K
	}
	e0 = m.G5
	if p != e0 {
		goto a0
	}
K:
	e1 = m.G18
	bR = base.B2i32(p == e1)
	goto G
a0:
	bO = 0
	bP = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if bO <= bP {
		bR = bP
		goto G
	}
	bi = p
	bj = 1251
	bk = bO
	goto q
aW:
	bZ = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[28])))
	aZ = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[32])))
	e5 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, e4, aZ, e5)
	a = m.M
	if aa == 0 {
		goto a1
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b0 {
		x = aa
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = b0 + 1
	x = aa
L:
	e9 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[33])))
	fa = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(fa)+72))
	if b4 == 0 {
		goto a2
	}
	fb = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, x, b3)
	a = m.M
	y = fb
a3:
	if y != 0 {
		goto a4
	}
	eb = x
	ec = 0
	ed = 1253
a5:
	av = eb
	aw = 0
	ax = ec
	ay = ed
a6:
	ee = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ee {
		e = aw
		f = ax
		g = ay
		goto a
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ef
	if ef != 0 {
		e = aw
		f = ax
		g = ay
		goto a
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	e = aw
	f = ax
	g = ay
	goto a
r:
	h = bh
	i = 1253
	goto b
a1:
	b1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b1 == 0 {
		goto a7
	}
	e6 = m.G22
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = m.Env.PyErr_GivenExceptionMatches(m, b1, e7)
	a = m.M
	if e8 == 0 {
		bh = aW
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a7:
	b2 = Fn5683(m, aZ)
	a = m.M
	if b2 == 0 {
		bh = aW
		goto r
	}
	x = b2
	goto L
a2:
	fc = m.Env.PyObject_GetAttr(m, x, b3)
	a = m.M
	y = fc
	goto a3
a4:
	b5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b5 {
		goto M
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b6
	if b6 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
M:
	fd = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fe = m.G12
	if fd == fe {
		goto a8
	}
	cb = b + 68
	Q = 0
	ab = y
	cc = -2147483647
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	q = Fn5667(m, ab, cb, cc)
	a = m.M
	if Q == 0 {
		goto s
	}
	cd = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cd {
		goto s
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ce
	if ce != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
s:
	cf = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cf {
		goto N
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cg
	if cg != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
N:
	R = 0
	if q == R {
		bh = R
		goto r
	}
	ff = m.G18
	if q == ff {
		goto O
	}
	fg = m.G17
	if q == fg {
		goto O
	}
	fh = m.G5
	if q != fh {
		goto ba
	}
O:
	fi = m.G18
	cj = base.B2i32(q == fi)
bb:
	ck = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ck {
		goto P
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cl
	if cl != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
P:
	if cj == 0 {
		goto bc
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cm {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cm + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	fj = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	cn = 0
	co = m.Env.PyObject_VectorcallMethod(m, fk, b+64, int32(-2147483645), cn)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cp {
		goto Q
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cq
	if cq != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	if co != 0 {
		v = co
		goto c
	}
	h = cn
	i = 1254
	goto b
a8:
	a0 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < b7 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = b7 + 1
be:
	b8 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < b8 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = b8 + 1
bf:
	b9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b9 {
		goto R
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ca
	if ca != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
R:
	cb = b + 64
	Q = a1
	ab = a0
	cc = 2
	goto a9
ba:
	ch = 0
	ci = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if ch <= ci {
		cj = ci
		goto bb
	}
	bi = q
	bj = 1253
	bk = ch
	goto q
bc:
	cr = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[28])))
	a2 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[35])))
	fm = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, fl, a2, fm)
	a = m.M
	if ac == 0 {
		goto bg
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cs {
		r = ac
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cs + 1
	r = ac
S:
	fq = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[36])))
	fr = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(fr)+72))
	if cw == 0 {
		goto bh
	}
	fs = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, r, cv)
	a = m.M
	z = fs
bi:
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if z == 0 {
		goto bj
	}
	if 1073741823 < aq {
		goto T
	}
	cx = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cx
	if cx != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
T:
	fu = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fv = m.G12
	if fu == fv {
		goto bk
	}
	cC = b + 68
	ad = z
	S = 0
	cD = -2147483647
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	s = Fn5667(m, ad, cC, cD)
	a = m.M
	if S == 0 {
		goto t
	}
	cE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cE {
		goto t
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cF
	if cF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
t:
	cG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cG {
		goto U
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cH
	if cH != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
U:
	if s != 0 {
		goto bm
	}
	h = 0
	i = 1255
	goto b
V:
	h = R
	i = 1255
	goto b
bg:
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct == 0 {
		goto bn
	}
	fn = m.G22
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = m.Env.PyErr_GivenExceptionMatches(m, ct, fo)
	a = m.M
	if fp == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bn:
	cu = Fn5683(m, a2)
	a = m.M
	if cu == 0 {
		goto V
	}
	r = cu
	goto S
bh:
	ft = m.Env.PyObject_GetAttr(m, r, cv)
	a = m.M
	z = ft
	goto bi
W:
	cM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cM {
		goto X
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cN
	if cN != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
X:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if cL == 0 {
		goto bo
	}
	if 1073741823 < T {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 1
	if T == 1073741823 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 2
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	fA = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	cO = 0
	ae = m.Env.PyObject_VectorcallMethod(m, fB, b+64, int32(-2147483646), cO)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cP {
		goto Z
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cQ
	if cQ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	if ae != 0 {
		goto bp
	}
	eb = c
	ec = cO
	ed = 1258
	goto a5
bj:
	a5 = 1255
	if 1073741823 < aq {
		h = R
		i = a5
		goto b
	}
	cK = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cK
	if cK != 0 {
		h = R
		i = a5
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	h = R
	i = a5
	goto b
bk:
	a3 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < cy {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = cy + 1
bq:
	cz = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cz {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cz + 1
br:
	cA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cA {
		goto aa
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cB
	if cB != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aa:
	cC = b + 64
	ad = a3
	S = a4
	cD = 2
	goto bl
bm:
	fw = m.G18
	if s == fw {
		goto ab
	}
	fx = m.G17
	if s == fx {
		goto ab
	}
	fy = m.G5
	if s != fy {
		goto bs
	}
ab:
	fz = m.G18
	cL = base.B2i32(s == fz)
	goto W
bs:
	cI = 0
	cJ = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if cI <= cJ {
		cL = cJ
		goto W
	}
	bi = s
	bj = 1255
	bk = cI
	goto q
bo:
	if 1073741823 < T {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	fE = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	cW = 0
	C = m.Env.PyObject_VectorcallMethod(m, fF, b+64, int32(-2147483645), cW)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cX {
		goto ac
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cY
	if cY != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ac:
	if C != 0 {
		goto bu
	}
	h = cW
	i = 1260
	goto b
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	cR = m.Env.PyObject_VectorcallMethod(m, fD, b+64, int32(-2147483646), int32(0))
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cS {
		goto ad
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cT
	if cT != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ad:
	cU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cU {
		goto ae
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cV
	if cV != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ae:
	if cR != 0 {
		v = cR
		goto c
	}
	h = 0
	i = 1258
	goto b
bu:
	fG = m.G5
	if C == fG {
		goto bv
	}
	cZ = 0
	c0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if c0 <= 1073741823 {
		goto bw
	}
	az = C
	aA = C
	aB = cZ
	goto D
bv:
	I = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn5991(m, I, b+108, b+104, b+100)
	a = m.M
	fH = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[40])))
	fI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(fI)+72))
	if c2 == 0 {
		goto bx
	}
	fJ = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, c, c1)
	a = m.M
	l = fJ
by:
	if l == 0 {
		goto af
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c3 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = c3 + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	fL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	j = m.Env.PyObject_VectorcallMethod(m, fM, b+64, int32(-2147483646), int32(0))
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c4 {
		goto u
	}
	a6 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a6
	if a6 != 0 {
		c6 = a6
		goto bA
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c5 {
		goto u
	}
	c6 = c5
bA:
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c7
	if c7 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	if j == 0 {
		goto af
	}
	fN = m.G5
	if j == fN {
		goto bB
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c8 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = c8 + 1
bC:
	fO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fP = m.G12
	if fO == fP {
		goto bD
	}
	ar = b + 68
	J = j
	ah = 0
	as = -2147483646
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	dd = Fn5667(m, J, ar, as)
	a = m.M
	Fn5630(m, ah)
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < de {
		goto ag
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = df
	if df != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ag:
	if dd != 0 {
		goto bE
	}
	d9 = j
	ea = 1270
bF:
	gO = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn5994(m, I, gO, gP, gQ)
	a = m.M
	gR = m.G5
	e = gR
	f = d9
	g = ea
	goto a
bw:
	*(*int32)(unsafe.Add(a, uint32(C))) = c0 + 1
	az = C
	aA = C
	aB = cZ
	goto D
bx:
	fK = m.Env.PyObject_GetAttr(m, c, c1)
	a = m.M
	l = fK
	goto by
ah:
	f4 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[35])))
	f6 = m.G5
	D = Fn5661(m, f5)
	a = m.M
	if D != 0 {
		goto bG
	}
	e = f6
	f = d
	g = 1272
	goto a
bB:
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn5630(m, f0)
	a = m.M
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ba
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn5630(m, f1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ba
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn5630(m, f2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ba
	f3 = m.G5
	d = f3
	goto ah
bE:
	fW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	fY = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn5994(m, I, fW, fX, fY)
	a = m.M
	fZ = m.G5
	F = dd
	G = fZ
	H = j
	goto e
af:
	fQ = m.G15
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = Fn5992(m, I, fR)
	a = m.M
	if fS != 0 {
		goto bH
	}
	d9 = 0
	ea = 1265
	goto bF
bD:
	af = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(j)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c9 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = c9 + 1
bI:
	da = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < da {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = da + 1
bJ:
	a7 = 3
	a8 = b + 64
	db = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < db {
		ar = a8
		J = af
		ah = ag
		as = a7
		goto v
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dc
	if dc != 0 {
		ar = a8
		J = af
		ah = ag
		as = a7
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	ar = a8
	J = af
	ah = ag
	as = a7
	goto v
bH:
	at = *(*int32)(unsafe.Add(a, uint32(I)+88))
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(I)+88)) = a9
	if at == a9 {
		goto w
	}
	dg = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dg {
		goto w
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dh
	if dh != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
w:
	fT = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	fV = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn5994(m, I, fT, fU, fV)
	a = m.M
	d = a9
	goto ah
bG:
	f7 = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[42])))
	f8 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(f8)+72))
	if dj == 0 {
		goto bK
	}
	f9 = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, D, di)
	a = m.M
	A = f9
bL:
	gb = m.G5
	if A != 0 {
		goto bM
	}
	av = D
	aw = gb
	ax = d
	ay = 1272
	goto a6
bK:
	ga = m.Env.PyObject_GetAttr(m, D, di)
	a = m.M
	A = ga
	goto bL
bM:
	dk = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dk {
		goto ai
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dl
	if dl != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ai:
	gc = *(*int32)(unsafe.Add(a, uint32(A)+4))
	gd = m.G12
	if gc == gd {
		goto bN
	}
	dq = b + 68
	bd = 0
	ai = A
	dr = -2147483647
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bd
	t = Fn5667(m, ai, dq, dr)
	a = m.M
	Fn5630(m, bd)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ds {
		goto aj
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dt
	if dt != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aj:
	ge = m.G5
	if t != 0 {
		goto bP
	}
	e = ge
	f = d
	g = 1272
	goto a
bN:
	bb = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dm = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < dm {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = dm + 1
bQ:
	dn = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dn {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = dn + 1
bR:
	do = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < do {
		goto ak
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dp
	if dp != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ak:
	dq = b + 64
	bd = bc
	ai = bb
	dr = 2
	goto bO
bP:
	gf = m.G18
	if t == gf {
		goto al
	}
	gg = m.G17
	if t == gg {
		goto al
	}
	gh = m.G5
	if t != gh {
		goto bS
	}
al:
	gi = m.G18
	dv = base.B2i32(t == gi)
bT:
	dw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dw {
		goto am
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dx
	if dx != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
am:
	if dv == 0 {
		goto bU
	}
	dy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dy {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dy + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	dz = m.Env.PyObject_VectorcallMethod(m, gl, b+64, int32(-2147483646), int32(0))
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dA {
		goto an
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dB
	if dB != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
an:
	dC = m.G5
	if dz != 0 {
		F = dz
		G = dC
		H = d
		goto e
	}
	e = dC
	f = d
	g = 1273
	goto a
bS:
	du = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	gj = m.G5
	if 0 <= du {
		dv = du
		goto bT
	}
	U = t
	V = gj
	W = 1272
	X = d
	goto j
bU:
	gm = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[44])))
	gp = m.G5
	dD = 1274
	E = Fn5661(m, gn)
	a = m.M
	if E == 0 {
		e = gp
		f = d
		g = dD
		goto a
	}
	gq = *(*int32)(unsafe.Add(a, uint32(E)+4))
	gr = m.G12
	if gq == gr {
		goto bW
	}
	dI = b + 68
	bg = 0
	aj = E
	dJ = -2147483647
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bg
	u = Fn5667(m, aj, dI, dJ)
	a = m.M
	Fn5630(m, bg)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dK {
		goto ao
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dL
	if dL != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ao:
	gs = m.G5
	if u == 0 {
		e = gs
		f = d
		g = dD
		goto a
	}
	gt = m.G18
	if u == gt {
		goto ap
	}
	gu = m.G17
	if u == gu {
		goto ap
	}
	gv = m.G5
	if u != gv {
		goto bY
	}
ap:
	gw = m.G18
	dN = base.B2i32(u == gw)
bZ:
	dO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dO {
		goto aq
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dP
	if dP != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aq:
	if dN == 0 {
		goto b0
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dQ {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dQ + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	gy = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	dR = m.Env.PyObject_VectorcallMethod(m, gz, b+64, int32(-2147483645), int32(0))
	a = m.M
	dS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dS {
		goto ar
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dT
	if dT != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ar:
	dU = m.G5
	if dR != 0 {
		F = dR
		G = dU
		H = d
		goto e
	}
	e = dU
	f = d
	g = 1275
	goto a
bW:
	be = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(E)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < dE {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = dE + 1
b2:
	dF = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < dF {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = dF + 1
b3:
	dG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dG {
		goto as
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dH
	if dH != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
as:
	dI = b + 64
	bg = bf
	aj = be
	dJ = 2
	goto bX
bY:
	dM = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	gx = m.G5
	if 0 <= dM {
		dN = dM
		goto bZ
	}
	U = u
	V = gx
	W = 1274
	X = d
	goto j
b0:
	gA = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[46])))
	gB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(gB)+72))
	if dW == 0 {
		goto b4
	}
	gC = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, c, dV)
	a = m.M
	n = gC
b5:
	gE = m.G5
	if n != 0 {
		goto b6
	}
	e = gE
	f = d
	g = 1277
	goto a
b4:
	gD = m.Env.PyObject_GetAttr(m, c, dV)
	a = m.M
	n = gD
	goto b5
b6:
	gF = m.G18
	if n == gF {
		goto at
	}
	gG = m.G17
	if n == gG {
		goto at
	}
	gH = m.G5
	if n != gH {
		goto b7
	}
at:
	gI = m.G18
	dY = base.B2i32(n == gI)
b8:
	dZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dZ {
		goto au
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d0
	if d0 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
au:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if dY == 0 {
		goto b9
	}
	if 1073741823 < au {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = au + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	gK = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	d1 = m.Env.PyObject_VectorcallMethod(m, gL, b+64, int32(-2147483646), int32(0))
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d2 {
		goto av
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d3
	if d3 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
av:
	d4 = m.G5
	if d1 != 0 {
		F = d1
		G = d4
		H = d
		goto e
	}
	e = d4
	f = d
	g = 1278
	goto a
b7:
	dX = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	gJ = m.G5
	if 0 <= dX {
		dY = dX
		goto b8
	}
	U = n
	V = gJ
	W = 1277
	X = d
	goto j
b9:
	if 1073741823 < au {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = au + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	gM = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	d5 = m.Env.PyObject_VectorcallMethod(m, gN, b+64, int32(-2147483646), int32(0))
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d6 {
		goto aw
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d7
	if d7 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aw:
	d8 = m.G5
	if d5 != 0 {
		F = d5
		G = d8
		H = d
		goto e
	}
	e = d8
	f = d
	g = 1279
	goto a
aV:
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eh
	if eh != 0 {
		e = V
		f = X
		g = W
		goto a
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	e = V
	f = X
	g = W
	goto a
}
func Fn7301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e2, b, bY, e3, bZ, be, bf, b0, bg, b1, e4, e5, b2, aB, b3, bh int32
	var e6, aC, e7, e8, e9, aD, b4, b5, aE, b6, bi, bj, b7, aF, b8, f int32
	var E, b9, ca, cb, fa, bk, fb, ab, cc, R, fc, cd, ce, cf, fd, fe int32
	var ff, aG, cg, ch, ci, cj, fg, fh, fi, ck, bl, A, fj, fk, aH, bm int32
	var cl, cm, cn, co, S, cp, ac, cq, cr, g, cs, ct, cu, cv, cw, bn int32
	var T, bo, cx, fl, bp, fm, ad, cy, cz, fn, fo, fp, cA, s, fq, fr int32
	var aI, bq, cB, cC, cD, cE, ae, cF, cG, cH, fs, aJ, cI, cJ, cK, cL int32
	var cM, cN, t, ft, fu, fv, fw, cO, cP, cQ, cR, cS, cT, fx, cU, fy int32
	var br, fz, af, cV, cW, fA, fB, fC, cX, bs, fD, bt, fE, ag, cY, cZ int32
	var c0, fF, fG, fH, c1, aK, fI, bu, ah, c2, c3, fJ, bv, fK, ai, c4 int32
	var c5, fL, fM, fN, c6, bw, B, fO, fP, aL, bx, c7, c8, c9, da, db int32
	var aj, U, dc, by, dd, de, df, dg, dh, fQ, di, dj, dk, bz, dl, h int32
	var fR, dm, dn, bA, do, c, bB, fS, fT, fU, fV, dp, fW, aM, aN, fX int32
	var fY, bC, dq, fZ, f0, aO, f1, dr, f2, ds, f3, e, ak, f4, bD, F int32
	var f5, dt, bE, du, bF, dv, f6, G, H, I, bG, f7, dw, f8, f9, ga int32
	var gb, gc, gd, ge, gf, gg, gh, gi, al, dx, C, dy, gj, gk, gl, dz int32
	var dA, dB, dC, dD, gm, V, gn, gp, dE, bH, am, dF, dG, bI, dH, dI int32
	var dJ, dK, dL, dM, bJ, aP, gq, gr, gs, gt, gu, aQ, gv, gw, dN, dO int32
	var bK, gx, bL, gy, gz, d, bM, gA, dP, gB, gC, gD, gE, gF, gG, gH int32
	var gI, gJ, gK, gL, aR, bN, gM, dQ, gN, gO, gP, gQ, gR, gS, gT, gU int32
	var gV, gW, gX, an, J, gY, gZ, W, i, aS, bO, g0, dR, dS, g1, g2 int32
	var g3, g4, g5, g6, g7, g8, g9, ha, hb, aT, hc, bP, aU, dT, k, dU int32
	var hd, bQ, he, ao, dV, dW, hf, hg, hh, dX, bR, ap, dY, hi, bS, hj int32
	var aq, dZ, d0, hk, hl, hm, d1, K, bT, X, d2, d3, j, d4, d5, d6 int32
	var d7, bU, hn, d8, d9, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy int32
	var aV, hz, aW, bV, ea, p, Y, eb, hA, hB, ec, hC, hD, hE, hF, ar int32
	var ed, aX, aY, aZ, ee, ef, a0, eg, eh, ei, ej, ek, el, em, en, Z int32
	var eo, ep, D, hG, hH, a1, bW, eq, er, es, et, aa, as, eu, ev, bX int32
	var ew, ex, ey, ez, eA, a2, q, r, at, u, v, l, w, x, y, z int32
	var n, o, a3, eB, eC, eD, eE, a4, eF, eG, a5, eH, eI, eJ, eK, eL int32
	var eM, eN, au, av, aw, ax, ay, az, a6, a7, a8, a9, ba, bb, eO, eP int32
	var L, N, O, P, Q, eQ, eR, eS, eT, eU, eV, eW, eX, bc, eY, eZ int32
	var bd, e0, e1, aA int32
	var hI int64
	_, _, _ = e9, fc, ff
	e2 = m.G0
	b = e2 - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bY = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e3
	hI = *(*int64)(unsafe.Add(a, uint32(bY)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hI
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto H
	}
	be = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if be < 0 {
		goto j
	}
	if be == 0 {
		goto H
	}
	switch l2 {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto aE
	default:
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 57303
	fc = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aG
	}
	cd = R + 6718
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cd
	if l2 < 1 {
		goto aI
	}
	ce = 2
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ce
	if l2 < 1 {
		goto aK
	}
	cf = R + 27538
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cf
	fd = m.G15
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = m.Env.PyErr_Format(m, fe, R+124398, b)
	a = m.M
e:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aG == 0 {
		goto k
	}
	cg = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cg {
		goto k
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ch
	if ch != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
k:
	ci = m.G1
	Fn7238(m, ci+57273, 83, ci+2193)
	a = m.M
	aA = 0
f:
	m.G0 = b + 112
	return aA
g:
	if L == 0 {
		goto l
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eQ {
		goto l
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eR
	if eR != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
l:
	if O == 0 {
		goto m
	}
	eS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eS {
		goto m
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eT
	if eT != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
m:
	if P == 0 {
		goto n
	}
	eU = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eU {
		goto n
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eV
	if eV != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
n:
	if N == 0 {
		goto o
	}
	eW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eW {
		goto o
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eX
	if eX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
o:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bc == 0 {
		goto p
	}
	eY = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eY {
		goto p
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = eZ
	if eZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
p:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bd == 0 {
		aA = Q
		goto f
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < e0 {
		aA = Q
		goto f
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = e1
	if e1 != 0 {
		aA = Q
		goto f
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	aA = Q
	goto f
K:
	eO = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eO {
		L = a6
		N = a8
		O = a9
		P = ba
		Q = bb
		goto g
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = eP
	if eP != 0 {
		L = a6
		N = a8
		O = a9
		P = ba
		Q = bb
		goto g
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	L = a6
	N = a8
	O = a9
	P = ba
	Q = bb
	goto g
h:
	if av == 0 {
		L = au
		N = aw
		O = ax
		P = ay
		Q = az
		goto g
	}
	a6 = au
	a7 = av
	a8 = aw
	a9 = ax
	ba = ay
	bb = az
	goto K
a:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a3 == 0 {
		goto q
	}
	eB = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eB {
		goto q
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eC
	if eC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
q:
	if o == 0 {
		goto r
	}
	eD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eD {
		goto r
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eE
	if eE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a4 == 0 {
		goto s
	}
	eF = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eF {
		goto s
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eG
	if eG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
s:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a5 == 0 {
		goto t
	}
	eH = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eH {
		goto t
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eI
	if eI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
t:
	if n == 0 {
		goto u
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eJ {
		goto u
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eK
	if eK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	if l == 0 {
		goto v
	}
	eL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eL {
		goto v
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eM
	if eM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	eN = m.G1
	Fn7238(m, eN+57273, z, eN+2193)
	a = m.M
	au = u
	av = v
	aw = w
	ax = x
	ay = y
	az = 0
	goto h
aM:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bo
	cx = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[51])))
	bp = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[52])))
	fm = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, fl, bp, fm)
	a = m.M
	if ad == bo {
		goto aN
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cy {
		s = ad
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cy + 1
	s = ad
L:
	fq = *(*int32)(unsafe.Add(a, uint32(s)+4))
	fr = m.G12
	if fq == fr {
		goto aO
	}
	ae = s
	cF = 0
	cG = b + 68
	cH = -2147483646
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cF
	fs = Fn7235(m, ae, cG, cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fs
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aJ == 0 {
		goto w
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cI {
		goto w
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cJ
	if cJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
w:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cL {
		goto M
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cM
	if cM != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
M:
	cN = 87
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		q = cK
		r = cN
		goto b
	}
	ft = m.G18
	if t == ft {
		goto N
	}
	fu = m.G17
	if t == fu {
		goto N
	}
	fv = m.G5
	if t != fv {
		goto aQ
	}
N:
	fw = m.G18
	cQ = base.B2i32(t == fw)
aR:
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
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cT
	fx = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[51])))
	if cQ == cT {
		goto aS
	}
	fy = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[53])))
	fz = *(*int32)(unsafe.Add(a, uint32(br)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, cU, br, fz)
	a = m.M
	if af == 0 {
		goto aT
	}
	cV = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cV {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cV + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = af
	D = af
aV:
	hG = *(*int32)(unsafe.Add(a, uint32(D)+4))
	hH = m.G12
	if hG == hH {
		goto aW
	}
	aa = 0
	as = D
	eu = b + 68
	ev = -2147483647
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	bX = Fn7235(m, as, eu, ev)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bX
	if aa == 0 {
		goto x
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ew {
		goto x
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ex
	if ex != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
x:
	ey = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ey {
		goto P
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ez
	if ez != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
P:
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eA
	if bX != 0 {
		goto aY
	}
	q = eA
	r = 88
b:
	at = 0
	u = at
	v = g
	l = q
	w = f
	x = at
	y = at
	z = r
	n = at
	o = at
	goto a
y:
	T = 0
	u = T
	v = T
	l = bn
	w = f
	x = T
	y = T
	z = 85
	n = T
	o = T
	goto a
Q:
	fj = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fk = m.G12
	if fj == fk {
		goto aZ
	}
	S = 0
	cp = b + 68
	ac = A
	cq = -2147483648
a0:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	g = Fn7235(m, ac, cp, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g
	if S == cr {
		goto z
	}
	cs = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cs {
		goto z
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ct
	if ct != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
z:
	cu = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cu {
		goto R
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cv
	if cv != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
R:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cw
	if g != 0 {
		goto aM
	}
	bn = cw
	goto y
a1:
	cj = m.Env.PyErr_Occurred(m)
	a = m.M
	if cj == 0 {
		goto S
	}
	fg = m.G22
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = m.Env.PyErr_GivenExceptionMatches(m, cj, fh)
	a = m.M
	if fi != 0 {
		goto a2
	}
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ck
	bn = ck
	goto y
i:
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ca {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ca + 1
a3:
	cb = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[51])))
	bk = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[54])))
	fb = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, fa, bk, fb)
	a = m.M
	if ab == 0 {
		goto a1
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cc {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cc + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ab
	A = ab
	goto Q
H:
	switch l2 + -1 {
	case 0:
		bi = 0
		goto T
	case 1:
		goto a5
	default:
		goto aF
	}
j:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aD == 0 {
		goto e
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < b4 {
		goto e
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = b5
	if b5 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	goto e
I:
	e4 = m.G1
	e5 = Fn7284(m, l3, l1+l2<<2, b+64, b+56, l2, be, e4+57303)
	a = m.M
	if e5 < 0 {
		goto j
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if b2 != 0 {
		bh = b2
		goto a6
	}
	aB = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < b3 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = b3 + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB
	bh = aB
a6:
	if l2 != 0 {
		f = bh
		goto i
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if e6 != 0 {
		f = bh
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aC + 57303
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aC + 124857
	e7 = m.G15
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = m.Env.PyErr_Format(m, e8, aC+124398, b+32)
	a = m.M
	goto j
J:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	b1 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < b1 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = b1 + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bg
	goto I
aE:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < b0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = b0 + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bf
	goto J
T:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	b7 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < b7 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = b7 + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bj
	if bi != 0 {
		f = bi
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < b8 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = b8 + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aF
	f = aF
	goto i
a5:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < b6 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = b6 + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE
	bi = aE
	goto T
aG:
	cd = R + 7192
	goto aH
aI:
	ce = 1
	goto aJ
aK:
	cf = R + 124857
	goto aL
S:
	bl = Fn7240(m, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bl
	if bl != 0 {
		A = bl
		goto Q
	}
	bn = 0
	goto y
a2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
aZ:
	aH = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cl {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cl + 1
bd:
	cm = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cm {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cm + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aH
	cn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cn {
		goto U
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = co
	if co != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
U:
	S = bm
	cp = b + 64
	ac = aH
	cq = 1
	goto a0
V:
	q = 0
	r = 87
	goto b
aN:
	cz = m.Env.PyErr_Occurred(m)
	a = m.M
	if cz == 0 {
		goto bf
	}
	fn = m.G22
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = m.Env.PyErr_GivenExceptionMatches(m, cz, fo)
	a = m.M
	if fp == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bf:
	cA = Fn7240(m, bp)
	a = m.M
	if cA == 0 {
		goto V
	}
	s = cA
	goto L
aO:
	aI = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aI
	bq = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cB {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cB + 1
bg:
	cC = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cC {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cC + 1
bh:
	cD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cD {
		goto W
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cE
	if cE != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
W:
	ae = bq
	cF = aI
	cG = b + 64
	cH = 3
	goto aP
aQ:
	cO = 0
	cP = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if cP < cO {
		q = cO
		r = cN
		goto b
	}
	cQ = cP
	goto aR
aS:
	fD = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[55])))
	fE = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, cU, bt, fE)
	a = m.M
	if ag == 0 {
		goto bi
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ag)))
	if cY < 1073741824 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if f == ag {
		goto A
	}
X:
	di = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < di {
		h = f
		goto bk
	}
	dj = di + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = dj
	dk = f
	bz = dj
bl:
	if 1073741823 < bz {
		goto Y
	}
	dl = bz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dl
	if dl != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Y:
	h = dk
bk:
	fR = m.G5
	if h == fR {
		goto bm
	}
	dm = *(*int32)(unsafe.Add(a, uint32(h)))
	if dm < 1073741824 {
		bA = h
		do = dm
		goto Z
	}
	c = h
aa:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bB
	fS = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[56])))
	fU = m.Env.PyObject_GetOptionalAttr(m, c, fT, b+64)
	a = m.M
	if fU != 0 {
		goto bn
	}
	fV = m.G5
	dp = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < dp {
		goto bo
	}
	fW = m.G5
	*(*int32)(unsafe.Add(a, uint32(fW))) = dp + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
bp:
	fY = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[57])))
	dq = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < dq {
		aO = bC
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = dq + 1
	fZ = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[57])))
	aO = f0
bq:
	f1 = m.G5
	dr = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < dr {
		e = aO
		goto B
	}
	f2 = m.G5
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(f2))) = ds
	if ds != 0 {
		e = aO
		goto B
	}
	f3 = m.G5
	m.Env.X_Py_Dealloc(m, f3)
	a = m.M
	e = aO
B:
	ak = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	f4 = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	bD = f4
br:
	F = *(*int32)(unsafe.Add(a, uint32(bD)))
	if F == 0 {
		goto bs
	}
	f5 = m.G5
	if F != f5 {
		goto bt
	}
bs:
	dt = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	if dt != 0 {
		bD = dt
		goto br
	}
	bE = 0
	G = bE
	H = bE
	I = bE
bu:
	bG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f7 = m.G27
	if bG != f7 {
		goto bv
	}
	dw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dw {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dw + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	C = c
bx:
	dy = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gk
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	gl = *(*int32)(unsafe.Add(a, uint32(C)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(C)+16))
	dA = Fn7286(m, b+88, 3, gl+19, dz<<25>>31+int32(uint32(dz)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dA
	if dA != 0 {
		goto by
	}
	bJ = C
ab:
	Fn7223(m, bJ)
	a = m.M
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aP
	gq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn7223(m, gq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aP
	gr = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn7223(m, gr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aP
	gs = m.G22
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = Fn7294(m, ak, gt)
	a = m.M
	if gu != 0 {
		goto bz
	}
	dO = 98
bA:
	Fn7297(m, ak, H, G, I)
	a = m.M
	bK = 0
	u = c
	v = g
	l = aP
	w = h
	x = e
	y = bK
	z = dO
	n = bK
	o = bK
	goto a
aT:
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto ac
	}
	fA = m.G22
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = m.Env.PyErr_GivenExceptionMatches(m, cW, fB)
	a = m.M
	if fC != 0 {
		goto bB
	}
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cX
	q = cX
	r = 88
	goto b
ac:
	bs = Fn7240(m, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bs
	if bs != 0 {
		D = bs
		goto aV
	}
	q = 0
	r = 88
	goto b
bB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ac
ad:
	q = 0
	r = 90
	goto b
A:
	c3 = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[51])))
	bv = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[60])))
	fK = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, fJ, bv, fK)
	a = m.M
	if ai == 0 {
		goto bC
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c4 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = c4 + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ai
	B = ai
bE:
	fO = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fP = m.G12
	if fO == fP {
		goto bF
	}
	db = b + 68
	aj = B
	U = 0
	dc = -2147483647
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	by = Fn7235(m, aj, db, dc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = by
	if U == 0 {
		goto C
	}
	dd = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dd {
		goto C
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = de
	if de != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
C:
	df = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < df {
		goto ae
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dg
	if dg != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ae:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dh
	if by != 0 {
		goto bH
	}
	q = dh
	r = 90
	goto b
af:
	if 1073741823 < bu {
		goto ag
	}
	c2 = bu + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = c2
	if c2 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if f != ah {
		goto X
	}
	goto A
bi:
	c0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c0 == 0 {
		goto ah
	}
	fF = m.G22
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_GivenExceptionMatches(m, c0, fG)
	a = m.M
	if fH != 0 {
		goto bI
	}
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c1
	q = c1
	r = 90
	goto b
bj:
	cZ = cY + 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cZ
	bu = cZ
	ah = ag
	goto af
ah:
	aK = Fn7240(m, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	if aK == 0 {
		goto ad
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aK)))
	bu = fI
	ah = aK
	goto af
bI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if f != ah {
		goto X
	}
	goto A
bC:
	c5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c5 == 0 {
		goto ai
	}
	fL = m.G22
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = m.Env.PyErr_GivenExceptionMatches(m, c5, fM)
	a = m.M
	if fN != 0 {
		goto bJ
	}
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c6
	q = c6
	r = 90
	goto b
ai:
	bw = Fn7240(m, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bw
	if bw == 0 {
		goto ad
	}
	B = bw
	goto bE
bJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ai
bF:
	aL = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(B)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < c7 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = c7 + 1
bK:
	c8 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < c8 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = c8 + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aL
	c9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c9 {
		goto aj
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = da
	if da != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aj:
	db = b + 64
	aj = aL
	U = bx
	dc = 2
	goto bG
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	fQ = *(*int32)(unsafe.Add(a, uint32(f)))
	dk = by
	bz = fQ
	goto bl
Z:
	*(*int32)(unsafe.Add(a, uint32(bA))) = do + 1
	c = bA
	goto aa
bm:
	dn = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dn {
		c = E
		goto aa
	}
	bA = E
	do = dn
	goto Z
bn:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aM
	if aM == 0 {
		aN = 0
		u = c
		v = g
		l = aN
		w = h
		x = aN
		y = aN
		z = 93
		n = bB
		o = aN
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	fX = m.G5
	if aM != fX {
		e = aM
		goto B
	}
	goto bp
bt:
	du = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < du {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = du + 1
bM:
	bF = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dv {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = dv + 1
bN:
	f6 = m.Env.PyException_GetTraceback(m, F)
	a = m.M
	G = F
	H = bF
	I = f6
	goto bu
c:
	bM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gA = m.G27
	if bM != gA {
		goto bO
	}
	dP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dP {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dP + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
bQ:
	bN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gM = m.G27
	if bN != gM {
		goto bR
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dQ {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dQ + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	J = d
bT:
	gY = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	i = Fn7235(m, gZ, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i
	aS = 102
	if i == W {
		goto ak
	}
	bO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	g0 = m.G27
	if bO != g0 {
		goto bU
	}
	dR = *(*int32)(unsafe.Add(a, uint32(i)))
	if dR <= 1073741823 {
		goto bV
	}
	k = i
D:
	dU = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[51])))
	bQ = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[62])))
	he = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, hd, bQ, he)
	a = m.M
	if ao == 0 {
		goto bW
	}
	dV = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dV {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dV + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ao
	ap = ao
bY:
	dY = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[51])))
	bS = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[63])))
	hj = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, hi, bS, hj)
	a = m.M
	if aq == 0 {
		goto bZ
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dZ {
		K = aq
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dZ + 1
	K = aq
al:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bT
	X = Fn7235(m, K, b+68, -2147483647)
	a = m.M
	if X == bT {
		u = c
		v = g
		l = bT
		w = h
		x = e
		y = d
		z = aS
		n = K
		o = k
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < d2 {
		goto am
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = d3
	if d3 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	j = Fn7235(m, ap, b+68, -2147483647)
	a = m.M
	if j != 0 {
		goto b0
	}
	Z = X
d:
	u = c
	v = g
	l = Z
	w = h
	x = e
	y = d
	z = aS
	n = 0
	o = k
	goto a
bv:
	f8 = m.G26
	if bG != f8 {
		goto b1
	}
	f9 = m.G26
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+44))
	gb = m.T0[ga].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	al = gb
an:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	dx = 0
	if al == dx {
		bJ = dx
		goto ab
	}
	C = al
	goto bx
b1:
	gc = m.G10
	if bG == gc {
		gd = m.G10
		ge = *(*int32)(unsafe.Add(a, uint32(gd)+44))
		gf = m.T0[ge].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		al = gf
		goto an
	}
	gg = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[64])))
	gi = m.Env.PyObject_Format(m, c, gh)
	a = m.M
	al = gi
	goto an
by:
	dB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dB {
		goto ao
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dC
	if dC != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ao:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dD
	gm = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(b)+104))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[65])))
	gp = m.Env.PyObject_GetOptionalAttr(m, c, gn, b+64)
	a = m.M
	if gp != 0 {
		goto b2
	}
	dE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dE {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = dE + 1
b3:
	am = V
b4:
	dF = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dF {
		goto ap
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dG
	if dG != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ap:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bI
	if H == bI {
		goto E
	}
	dH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dH {
		goto E
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dI
	if dI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
E:
	if G == 0 {
		goto F
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dJ {
		goto F
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dK
	if dK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
F:
	if I == 0 {
		d = am
		goto c
	}
	dL = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dL {
		d = am
		goto c
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dM
	if dM != 0 {
		d = am
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	d = am
	goto c
b2:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bH
	if bH == 0 {
		bJ = dD
		goto ab
	}
	am = bH
	goto b4
b5:
	gx = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn7223(m, gx)
	a = m.M
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bL
	gy = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn7223(m, gy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bL
	gz = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn7223(m, gz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bL
	Fn7297(m, ak, H, G, I)
	a = m.M
	d = dN
	goto c
bz:
	aQ = m.G1
	Fn7238(m, aQ+57273, 98, aQ+2193)
	a = m.M
	Fn7296(m, ak, b+108, b+104, b+100)
	a = m.M
	gv = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[65])))
	gw = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[66])))
	dN = Fn7302(m, c, gv, gw)
	a = m.M
	if dN != 0 {
		goto b5
	}
	dO = 100
	goto bA
aq:
	ep = 0
	u = c
	v = g
	l = ep
	w = h
	x = e
	y = d
	z = 102
	n = bB
	o = ep
	goto a
bO:
	gB = m.G26
	if bM != gB {
		goto b6
	}
	gC = m.G26
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+44))
	gE = m.T0[gD].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	aR = gE
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aR
	if aR == 0 {
		goto aq
	}
	goto bQ
b6:
	gF = m.G10
	if bM == gF {
		gG = m.G10
		gH = *(*int32)(unsafe.Add(a, uint32(gG)+44))
		gI = m.T0[gH].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		aR = gI
		goto ar
	}
	gJ = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[64])))
	gL = m.Env.PyObject_Format(m, e, gK)
	a = m.M
	aR = gL
	goto ar
bR:
	gN = m.G26
	if bN != gN {
		goto b7
	}
	gO = m.G26
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+44))
	gQ = m.T0[gP].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	an = gQ
as:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = an
	if an == 0 {
		goto aq
	}
	J = an
	goto bT
b7:
	gR = m.G10
	if bN == gR {
		gS = m.G10
		gT = *(*int32)(unsafe.Add(a, uint32(gS)+44))
		gU = m.T0[gT].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		an = gU
		goto as
	}
	gV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[64])))
	gX = m.Env.PyObject_Format(m, d, gW)
	a = m.M
	an = gX
	goto as
ak:
	eo = 0
	u = c
	v = g
	l = W
	w = h
	x = e
	y = d
	z = aS
	n = eo
	o = eo
	goto a
at:
	if 1073741823 < bP {
		k = aU
		goto D
	}
	dT = bP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dT
	if dT != 0 {
		k = aU
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = aU
	goto D
bU:
	g1 = m.G26
	if bO != g1 {
		goto b8
	}
	g2 = m.G26
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+44))
	g4 = m.T0[g3].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	aT = g4
au:
	if aT == 0 {
		goto ak
	}
	hc = *(*int32)(unsafe.Add(a, uint32(i)))
	bP = hc
	aU = aT
	goto at
bV:
	dS = dR + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = dS
	bP = dS
	aU = i
	goto at
b8:
	g5 = m.G10
	if bO == g5 {
		g6 = m.G10
		g7 = *(*int32)(unsafe.Add(a, uint32(g6)+44))
		g8 = m.T0[g7].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		aT = g8
		goto au
	}
	g9 = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[64])))
	hb = m.Env.PyObject_Format(m, i, ha)
	a = m.M
	aT = hb
	goto au
bW:
	dW = m.Env.PyErr_Occurred(m)
	a = m.M
	if dW == 0 {
		goto av
	}
	hf = m.G22
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = m.Env.PyErr_GivenExceptionMatches(m, dW, hg)
	a = m.M
	if hh != 0 {
		goto b9
	}
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dX
	Z = dX
	goto d
av:
	bR = Fn7240(m, bQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bR
	if bR == 0 {
		Z = W
		goto d
	}
	ap = bR
	goto bY
b9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto av
bZ:
	d0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d0 == 0 {
		goto ca
	}
	hk = m.G22
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = m.Env.PyErr_GivenExceptionMatches(m, d0, hl)
	a = m.M
	if hm == 0 {
		Z = W
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ca:
	d1 = Fn7240(m, bS)
	a = m.M
	if d1 == 0 {
		Z = W
		goto d
	}
	K = d1
	goto al
b0:
	d4 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < d4 {
		goto aw
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = d5
	if d5 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	d6 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < d6 {
		goto ax
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = d7
	if d7 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ax:
	bU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hn = m.G27
	if bU != hn {
		goto cb
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if d8 <= 1073741823 {
		goto cc
	}
	p = j
G:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	eb = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hB
	ec = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	hC = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	hD = *(*int32)(unsafe.Add(a, uint32(J)+8))
	hE = *(*int32)(unsafe.Add(a, uint32(k)+8))
	hF = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ar = 2
	ed = *(*int32)(unsafe.Add(a, uint32(J)+16))
	aX = 25
	aY = 31
	aZ = 7
	ee = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ef = *(*int32)(unsafe.Add(a, uint32(p)+16))
	a0 = Fn7286(m, b+64, 6, hC+hD+hE+hF+ar, ed<<(uint(aX)%32)>>(uint(aY)%32)+int32(uint32(ed)>>(uint(ar)%32))&aZ|(ec<<(uint(aX)%32)>>(uint(aY)%32)+int32(uint32(ec)>>(uint(ar)%32))&aZ)|(ee<<(uint(aX)%32)>>(uint(aY)%32)+int32(uint32(ee)>>(uint(ar)%32))&aZ)|(ef<<(uint(aX)%32)>>(uint(aY)%32)+int32(uint32(ef)>>(uint(ar)%32))&aZ))
	a = m.M
	if a0 == 0 {
		Z = p
		goto d
	}
	eg = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eg {
		goto ay
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eh
	if eh != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	ei = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ei {
		goto az
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ej
	if ej != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	ek = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ek {
		goto aA
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = el
	if el != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aA:
	em = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < em {
		au = c
		av = g
		aw = h
		ax = e
		ay = d
		az = a0
		goto h
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = en
	if en != 0 {
		au = c
		av = g
		aw = h
		ax = e
		ay = d
		az = a0
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	au = c
	av = g
	aw = h
	ax = e
	ay = d
	az = a0
	goto h
aB:
	if 1073741823 < bV {
		p = aW
		goto G
	}
	ea = bV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ea
	if ea != 0 {
		p = aW
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	p = aW
	goto G
cb:
	ho = m.G26
	if bU != ho {
		goto cd
	}
	hp = m.G26
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+44))
	hr = m.T0[hq].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	aV = hr
aC:
	if aV != 0 {
		goto ce
	}
	u = c
	v = g
	l = 0
	w = h
	x = e
	y = d
	z = aS
	n = j
	o = k
	goto a
cc:
	d9 = d8 + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = d9
	aW = j
	bV = d9
	goto aB
cd:
	hs = m.G10
	if bU == hs {
		ht = m.G10
		hu = *(*int32)(unsafe.Add(a, uint32(ht)+44))
		hv = m.T0[hu].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		aV = hv
		goto aC
	}
	hw = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[64])))
	hy = m.Env.PyObject_Format(m, j, hx)
	a = m.M
	aV = hy
	goto aC
ce:
	hz = *(*int32)(unsafe.Add(a, uint32(j)))
	aW = aV
	bV = hz
	goto aB
aW:
	a1 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(D)+12))
	eq = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < eq {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = eq + 1
cf:
	er = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < er {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = er + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a1
	es = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < es {
		goto aD
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = et
	if et != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aD:
	aa = bW
	as = a1
	eu = b + 64
	ev = 2
	goto aX
aY:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a2
	a6 = a2
	a7 = g
	a8 = f
	a9 = a2
	ba = a2
	bb = bX
	goto K
}
func Fn7614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bM, ft, b, fu, a1, a2, bN, fv, fw, P, ap, fx, fy, fz, aq, bO int32
	var h, bP, bQ, ac, fA, a3, Q, fB, bR, a4, ar, fC, fD, fE, bS, bT int32
	var bU, a5, bV, fF, a6, B, C, bW, as, fG, fH, j, bX, bY, fI, fJ int32
	var fK, bZ, fL, b0, fM, fN, R, b1, fO, fP, b2, b3, b4, fQ, fR, at int32
	var fS, b5, fT, b6, fU, fV, d, fW, b7, fX, b8, fY, fZ, f, ad, a7 int32
	var b9, au, f0, f1, ca, f2, f3, e, f4, a8, cb, f5, f6, a9, av, f7 int32
	var f8, v, cc, cd, f9, ga, ce, cf, cg, aw, gb, ch, gc, ba, ax, ay int32
	var az, ci, aA, aB, ae, c, x, S, D, gd, ge, cj, gf, bb, ck, bc int32
	var cl, cm, bd, aC, be, cn, gg, gh, gi, co, cp, y, cq, cr, cs, gj int32
	var ct, cu, gk, gl, gm, cv, gn, cw, bf, cx, cy, gp, gq, X, bg, cz int32
	var cA, cB, gr, gs, gt, gu, gv, gw, gx, gy, cC, cD, gz, T, cE, cF int32
	var g, gA, gB, gC, aD, bh, cG, cH, cI, cJ, af, cK, bi, bj, bk, gD int32
	var gE, bl, cL, gF, gG, bm, gH, bn, cM, gI, gJ, cN, cO, gK, bo, gL int32
	var aE, cP, cQ, gM, gN, gO, cR, cS, gP, gQ, cT, cU, gR, cV, cW, gS int32
	var gT, gU, cX, gV, cY, cZ, gW, gX, c0, c1, gY, c2, gZ, c3, g0, c4 int32
	var g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, l, aF, c5, c6, hc int32
	var hd, c7, he, c8, c9, hf, hg, hh, hi, da, db, hj, hk, dc, hl, dd int32
	var hm, de, hn, ho, hp, hq, hr, df, hs, dg, dh, di, ht, dj, dk, hu int32
	var dl, hv, dm, dn, hw, hx, do, dp, hy, dq, hz, dr, hA, ds, hB, hC int32
	var hD, hE, hF, hG, hH, hI, hJ, dt, hK, hL, A, bp, ag, U, hM, hN int32
	var hO, aG, aH, du, dv, dw, dx, Y, dy, dz, dA, hP, dB, dC, dD, dE int32
	var dF, dG, dH, bq, dI, dJ, dK, dL, o, dM, dN, hQ, br, hR, ah, dO int32
	var dP, hS, hT, hU, dQ, bs, F, hV, hW, aI, aJ, dR, dS, dT, dU, ai int32
	var Z, dV, dW, bt, dX, dY, bu, dZ, d0, d1, d2, G, d3, d4, aK, bv int32
	var d5, d6, d7, d8, d9, ea, aL, aM, aN, eb, ec, ed, hX, ee, ef, eg int32
	var bw, aO, bx, eh, ei, ej, aj, p, q, i, n, r, s, t, u, aP int32
	var ek, el, em, en, eo, aQ, ep, eq, er, aR, es, et, eu, aS, ev, ew int32
	var by, ex, hY, k, hZ, V, h0, z, h1, h2, h3, ak, bz, bA, ey, ez int32
	var bB, bC, eA, bD, h4, bE, eB, h5, eC, bF, eD, bG, bH, eE, eF, bI int32
	var eG, h6, w, aT, h7, h8, eH, eI, bJ, h9, eJ, ia, ib, ic, id, ie int32
	var ig, ih, ii, ij, ik, il, aU, eK, W, al, im, in, am, eL, eM, bK int32
	var io, ip, an, eN, eO, aa, eP, eQ, E, ab, eR, aV, eS, eT, eU, eV int32
	var eW, eX, aW, eY, eZ, aX, e0, e1, aY, e2, e3, aZ, e4, e5, e6, e7 int32
	var e8, H, I, J, K, L, N, O, e9, fa, fb, fc, fd, fe, ff, fg int32
	var fh, fi, fj, fk, fl, fm, a0, fn, fo, fp, ao int32
	var iq, ir, is, fq, fr int64
	var it, iu, fs, bL, iv float64
	_, _, _, _ = fz, fE, g9, hJ
	bM = 0
	ft = m.G0
	b = ft - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bM
	fu = m.G1
	iq = *(*int64)(unsafe.Add(a, uint32(fu)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = iq
	if l3 == bM {
		goto ad
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a1 < 0 {
		goto e
	}
	if a1 == 0 {
		goto ad
	}
	switch l2 {
	case 0:
		goto ae
	case 1:
		goto aK
	default:
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar + 46232
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar + 124857
	fC = m.G15
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_Format(m, fD, ar+124398, b+32)
	a = m.M
e:
	fp = m.G1
	Fn7462(m, fp+46201, 351, fp+1676)
	a = m.M
	ao = 0
h:
	m.G0 = b + 128
	return ao
af:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	bW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bW {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bW + 1
aM:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = as
	fG = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
	j = m.Env.PyObject_VectorcallMethod(m, fH, b+96, int32(-2147483647), as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = j
	bX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bX {
		goto ag
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bY
	if bY != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if j != 0 {
		goto aN
	}
	bx = 362
ah:
	eh = 0
	ei = as
	ej = bx
aO:
	aj = 0
	p = eh
	q = aj
	i = ei
	n = ej
	r = aj
	s = aj
	t = aj
	u = aj
a:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aP == 0 {
		goto r
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ek {
		goto r
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = el
	if el != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
r:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = em
	if i == em {
		goto s
	}
	en = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < en {
		goto s
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eo
	if eo != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aQ == 0 {
		goto t
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ep {
		goto t
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eq
	if eq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
t:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = er
	aR = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aR == er {
		goto u
	}
	es = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < es {
		goto u
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = et
	if et != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
u:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eu
	aS = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aS == eu {
		goto v
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ev {
		goto v
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ew
	if ew != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
v:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = by
	ex = *(*int32)(unsafe.Add(a, uint32(ac)+88))
	if ex == by {
		k = by
		goto aP
	}
	hY = *(*int32)(unsafe.Add(a, uint32(ex)+4))
	k = hY
aP:
	hZ = m.G57
	V = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h0 = m.G4
	if k == V {
		goto w
	}
	z = *(*int32)(unsafe.Add(a, uint32(h0)))
	if k == z {
		goto w
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+84))
	if -1 < h2 {
		goto ai
	}
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if h3&64 == 0 {
		goto ai
	}
	if V == 0 {
		goto aQ
	}
	ak = 1
	if k == V {
		w = ak
		goto b
	}
	if k == z {
		w = ak
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if bz != 0 {
		goto aR
	}
	bA = k
aS:
	if bA == 0 {
		goto aT
	}
	ey = *(*int32)(unsafe.Add(a, uint32(bA)+128))
	if ey != V {
		bA = ey
		goto aS
	}
	w = ak
b:
	aT = w
x:
	eH = aT
aU:
	if eH == 0 {
		eK = n
		goto aj
	}
w:
	eI = m.G1
	Fn7462(m, eI+46201, n, eI+1676)
	a = m.M
	Fn7560(m, ac, b+112, b+120, b+116)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	h9 = m.G27
	if bJ != h9 {
		goto aV
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eJ {
		W = h
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = eJ + 1
	W = h
ak:
	al = 385
	im = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[71])))
	am = m.Env.PyUnicode_Concat(m, in, W)
	a = m.M
	if am == 0 {
		E = W
		ab = al
		goto f
	}
	eL = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eL {
		goto al
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eM
	if eM != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
al:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = am
	io = m.G15
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	an = Fn7459(m, ip, b+100, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bK
	eN = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eN {
		goto am
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eO
	if eO != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
am:
	if an == 0 {
		E = bK
		ab = al
		goto f
	}
	aa = 0
	Fn7495(m, an, aa, aa, aa)
	a = m.M
	eP = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eP {
		E = aa
		ab = al
		goto f
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eQ
	if eQ != 0 {
		E = aa
		ab = al
		goto f
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	E = aa
	ab = al
f:
	eR = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	aV = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = a6
	if aV == 0 {
		goto y
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eS {
		goto y
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eT
	if eT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
y:
	if B == 0 {
		goto z
	}
	eU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eU {
		goto z
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eV
	if eV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
z:
	if C == 0 {
		goto A
	}
	eW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eW {
		goto A
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eX
	if eX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
A:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aW == 0 {
		goto B
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eY {
		goto B
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eZ
	if eZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
B:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aX == 0 {
		goto C
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < e0 {
		goto C
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = e1
	if e1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
C:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aY == 0 {
		goto D
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < e2 {
		goto D
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = e3
	if e3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
D:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aZ == 0 {
		goto E
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < e4 {
		goto E
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e5
	if e5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
E:
	if E == 0 {
		goto F
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < e6 {
		goto F
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = e7
	if e7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
F:
	e8 = m.G1
	Fn7462(m, e8+46201, ab, e8+1676)
	a = m.M
	H = p
	I = 0
	J = q
	K = r
	L = s
	N = t
	O = u
i:
	if j == 0 {
		goto G
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < e9 {
		goto G
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fa
	if fa != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	if K == 0 {
		goto H
	}
	fb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fb {
		goto H
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fc
	if fc != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
H:
	if L == 0 {
		goto I
	}
	fd = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fd {
		goto I
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fe
	if fe != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
I:
	if O == 0 {
		goto J
	}
	ff = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ff {
		goto J
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fg
	if fg != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
J:
	if J == 0 {
		goto K
	}
	fh = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fh {
		goto K
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fi
	if fi != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
K:
	if N == 0 {
		goto L
	}
	fj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fj {
		goto L
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fk
	if fk != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
L:
	if H == 0 {
		goto M
	}
	fl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fl {
		goto M
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fm
	if fm != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if a0 == 0 {
		ao = I
		goto h
	}
	fn = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fn {
		ao = I
		goto h
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fo
	if fo != 0 {
		ao = I
		goto h
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	ao = I
	goto h
aW:
	bU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bU {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bU + 1
aX:
	a5 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bV {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bV + 1
aY:
	fF = m.Env.PyException_GetTraceback(m, Q)
	a = m.M
	a6 = Q
	B = a5
	C = fF
	goto af
aZ:
	if P == 0 {
		goto e
	}
	bS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bS {
		goto e
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bT
	if bT != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto e
N:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bP
	bQ = b + 100
	ac = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fA = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	a3 = fA
a0:
	Q = *(*int32)(unsafe.Add(a, uint32(a3)))
	if Q == 0 {
		goto a1
	}
	fB = m.G5
	if Q != fB {
		goto aW
	}
a1:
	bR = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if bR != 0 {
		a3 = bR
		goto a0
	}
	a4 = 0
	a6 = a4
	B = a4
	C = a4
	goto af
ad:
	if l2 != 1 {
		goto aL
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	bO = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bO {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bO + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aq
	h = aq
	goto N
ae:
	fv = m.G1
	fw = Fn7553(m, l3, l1+l2<<2, b+96, b+92, l2, a1, fv+46232)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if fw < 0 {
		goto aZ
	}
	if l2 != 0 {
		h = P
		goto N
	}
	if P != 0 {
		h = P
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap + 46232
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ap + 124857
	fx = m.G15
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = m.Env.PyErr_Format(m, fy, ap+124398, b+64)
	a = m.M
	goto e
aK:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bN = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bN {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bN + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a2
	goto ae
aN:
	fI = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[72])))
	if fJ == 0 {
		goto a4
	}
	fK = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[73])))
	fL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(fL)+72))
	if b0 == 0 {
		goto a5
	}
	fM = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, j, bZ)
	a = m.M
	R = fM
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = R
	b1 = 364
	if R == 0 {
		bx = b1
		goto ah
	}
	fO = *(*int32)(unsafe.Add(a, uint32(R)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+84))
	b2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b2 {
		goto an
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b3
	if b3 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
an:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b4
	if fP&16777216 == 0 {
		fQ = m.G57
		fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
		at = 0
		Fn7495(m, fR, at, at, at)
		a = m.M
		eh = b4
		ei = at
		ej = b1
		goto aO
	}
a4:
	fS = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[73])))
	fT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(fT)+72))
	if b6 == 0 {
		goto a7
	}
	fU = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, j, b5)
	a = m.M
	d = fU
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	if d != 0 {
		goto a9
	}
	bx = 366
	goto ah
a5:
	fN = m.Env.PyObject_GetAttr(m, j, bZ)
	a = m.M
	R = fN
	goto a6
a7:
	fV = m.Env.PyObject_GetAttr(m, j, b5)
	a = m.M
	d = fV
	goto a8
a9:
	fW = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[74])))
	fX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(fX)+72))
	if b8 == 0 {
		goto ba
	}
	fY = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, j, b7)
	a = m.M
	f = fY
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
	if f != 0 {
		goto bc
	}
	ad = 0
	p = ad
	q = ad
	i = as
	n = 367
	r = d
	s = ad
	t = ad
	u = ad
	goto a
ba:
	fZ = m.Env.PyObject_GetAttr(m, j, b7)
	a = m.M
	f = fZ
	goto bb
bc:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a7
	b9 = m.Env.PyObject_Size(m, f)
	a = m.M
	if b9 == -1 {
		bw = a7
		goto O
	}
	au = m.Env.PyLong_FromSsize_t(m, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = au
	if au == 0 {
		bw = a7
		goto O
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	f1 = m.G26
	if f0 == f1 {
		e = au
		goto bd
	}
	ca = 0
	f2 = Fn7615(m, b+124)
	a = m.M
	if f2 < ca {
		bw = ca
		goto O
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	e = f3
bd:
	f4 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[75])))
	cb = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cb {
		a9 = a8
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cb + 1
	f5 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[75])))
	a9 = f6
be:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = av
	f7 = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[76])))
	v = Fn7459(m, f8, b+100, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = v
	cc = 371
	if v == av {
		goto P
	}
	cd = *(*int32)(unsafe.Add(a, uint32(v)+4))
	f9 = m.G14
	if cd == f9 {
		goto bf
	}
	ga = m.G13
	if cd != ga {
		goto bg
	}
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = v
	ce = *(*int32)(unsafe.Add(a, uint32(v)))
	if ce <= 1073741823 {
		goto bh
	}
	aA = v
	aB = 0
	ae = 0
Q:
	c = a9
	x = aA
	S = aB
	D = 0
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if ae != 0 {
		goto bj
	}
	gd = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ge = m.G14
	cj = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if gd != ge {
		goto bk
	}
	if cj <= S {
		goto j
	}
	gf = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(gf+S<<2)))
	ck = *(*int32)(unsafe.Add(a, uint32(bb)))
	if ck < 1073741824 {
		cm = ck
		bd = bb
		goto ao
	}
	aC = bb
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aC
	y = aC
	cq = S + 1
bl:
	if D == 0 {
		goto R
	}
	cr = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cr {
		goto R
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cs
	if cs != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	gj = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[75])))
	if y == ct {
		goto aq
	}
	cu = *(*int32)(unsafe.Add(a, uint32(y)+4))
	gk = m.G26
	if cu != gk {
		goto bm
	}
	gl = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bf = (gl ^ -1) & 1
ar:
	if bf == 0 {
		goto aq
	}
	cx = *(*int32)(unsafe.Add(a, uint32(x)))
	if cx <= 1073741823 {
		goto bn
	}
	g = y
k:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	gA = m.G5
	if c != gA {
		goto bo
	}
	gB = m.G5
	if e == gB {
		goto l
	}
m:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cN
	cO = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[77])))
	bo = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[78])))
	gL = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, gK, bo, gL)
	a = m.M
	if aE == cN {
		goto bp
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cP {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cP + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aE
br:
	gP = m.G5
	if e == gP {
		goto bs
	}
	gQ = m.G5
	if c == gQ {
		goto S
	}
	cT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(cT) {
		goto bt
	}
	cU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(cU) {
		goto as
	}
	gR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cV = gR * (1 - cU&3)
	if cV != 0 {
		goto bu
	}
	cW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cW {
		l = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cW + 1
	l = e
d:
	aF = 381
	c5 = 0
	if l != 0 {
		goto bv
	}
	p = c5
	q = c
	i = 0
	n = aF
	r = d
	s = f
	t = g
	u = e
	goto a
O:
	aO = 0
	p = aO
	q = aO
	i = bw
	n = 368
	r = d
	s = f
	t = aO
	u = aO
	goto a
P:
	eg = 0
	p = eg
	q = a9
	i = av
	n = cc
	r = d
	s = f
	t = eg
	u = e
	goto a
at:
	if 1073741823 < ba {
		aA = ax
		aB = ay
		ae = az
		goto Q
	}
	ci = ba + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ci
	if ci != 0 {
		aA = ax
		aB = ay
		ae = az
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	aA = ax
	aB = ay
	ae = az
	goto Q
bg:
	aw = m.Env.PyObject_GetIter(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aw
	if aw == 0 {
		goto P
	}
	gb = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(gb)+112))
	if ch == 0 {
		goto P
	}
	gc = *(*int32)(unsafe.Add(a, uint32(v)))
	ba = gc
	ax = aw
	ay = -1
	az = ch
	goto at
bh:
	cf = ce + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = cf
	cg = 0
	ba = cf
	ax = v
	ay = cg
	az = cg
	goto at
au:
	p = 0
	q = c
	i = ee
	n = ef
	r = d
	s = f
	t = y
	u = e
	goto a
av:
	ec = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ec {
		goto aw
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ed
	if ed != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aw:
	hX = *(*int32)(unsafe.Add(a, uint32(b)+120))
	c = eb
	x = hX
	S = cq
	D = y
	goto bi
n:
	p = 0
	q = c
	i = aL
	n = aM
	r = d
	s = f
	t = aN
	u = e
	goto a
ax:
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	g = cF
	goto k
j:
	co = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < co {
		g = D
		goto k
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cp
	if cp == 0 {
		cF = D
		goto ax
	}
	g = D
	goto k
bj:
	be = m.T0[ae].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = be
	if be != 0 {
		y = be
		cq = S
		goto bl
	}
	cn = m.Env.PyErr_Occurred(m)
	a = m.M
	if cn == 0 {
		goto j
	}
	gg = m.G25
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = Fn7484(m, cn, gh)
	a = m.M
	if gi != 0 {
		goto bw
	}
	aL = 0
	aM = cc
	aN = D
	goto n
ao:
	*(*int32)(unsafe.Add(a, uint32(bd))) = cm + 1
	aC = bd
	goto ap
bk:
	if cj <= S {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(x+S<<2+16)))
	cl = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cl {
		aC = bc
		goto ap
	}
	cm = cl
	bd = bc
	goto ao
bw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
bn:
	cE = cx + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cE
	if cE != 0 {
		g = y
		goto k
	}
	cF = y
	goto ax
aq:
	cy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gp = m.G26
	gq = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[79])))
	if cy != gp {
		goto bx
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bg&1 == 0 {
		goto by
	}
	cz = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cz {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cz + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = X
	eb = X
	goto av
bm:
	gm = m.G10
	if cu == gm {
		it = *(*float64)(unsafe.Add(a, uint32(y)+8))
		bf = base.F64_ne(it, float64(0))
		goto ar
	}
	cv = 0
	gn = m.Env.PyObject_RichCompare(m, y, ct, int32(3))
	a = m.M
	cw = Fn7460(m, gn)
	a = m.M
	if cv <= cw {
		bf = cw
		goto ar
	}
	ee = cv
	ef = 372
	goto au
g:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = T
	if T != 0 {
		eb = T
		goto av
	}
	ee = 0
	ef = 374
	goto au
bA:
	cC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cA != 0 {
		goto bB
	}
	cD = cC
bC:
	gz = m.Env.PyLong_FromLong(m, cD+1)
	a = m.M
	T = gz
	goto g
bx:
	gw = m.G10
	if cy != gw {
		goto bD
	}
	iu = *(*float64)(unsafe.Add(a, uint32(c)+8))
	gx = m.Env.PyFloat_FromDouble(m, base.F64_add(iu, float64(1)))
	a = m.M
	T = gx
	goto g
by:
	cA = bg & 2
	cB = int32(uint32(bg) >> 3)
	if cB == 1 {
		goto bA
	}
	if cB != 2 {
		goto bE
	}
	ir = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	is = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	fq = ir<<30 | is
	if cA != 0 {
		goto bF
	}
	fr = fq
bG:
	gr = m.Env.PyLong_FromLongLong(m, fr+1)
	a = m.M
	T = gr
	goto g
bE:
	gs = m.G26
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+48))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = m.T0[gu].(func(*base.Module, int32, int32) int32)(m, c, X)
	a = m.M
	T = gv
	goto g
bF:
	fr = 0 - fq
	goto bG
bD:
	gy = m.Env.PyNumber_InPlaceAdd(m, c, X)
	a = m.M
	T = gy
	goto g
bB:
	cD = 0 - cC
	goto bC
ay:
	aL = 0
	aM = 381
	aN = g
	goto n
T:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dM
	dN = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[77])))
	br = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[78])))
	hR = *(*int32)(unsafe.Add(a, uint32(br)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, hQ, br, hR)
	a = m.M
	if ah == dM {
		goto bH
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dO {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = dO + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ah
	F = ah
bJ:
	hV = *(*int32)(unsafe.Add(a, uint32(F)+4))
	hW = m.G12
	if hV == hW {
		goto bK
	}
	ai = F
	Z = 0
	dV = -2147483646
	dW = bQ
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Z
	bt = Fn7459(m, ai, dW, dV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bt
	if Z == 0 {
		goto U
	}
	dX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dX {
		goto U
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dY
	if dY != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
U:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bu
	dZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dZ {
		goto az
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = d0
	if d0 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
az:
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d1
	d2 = 383
	if bt == d1 {
		p = o
		q = c
		i = bu
		n = d2
		r = d
		s = f
		t = g
		u = e
		goto a
	}
	G = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	if G == 0 {
		p = o
		q = c
		i = bu
		n = d2
		r = d
		s = f
		t = g
		u = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = bt
	d3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d3 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = d3 + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = o
	d4 = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	aK = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = a6
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bv
	if aK == bv {
		goto V
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < d5 {
		goto V
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = d6
	if d6 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
V:
	if B == 0 {
		goto W
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d7 {
		goto W
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d8
	if d8 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
W:
	if C == 0 {
		H = o
		I = G
		J = c
		K = d
		L = f
		N = g
		O = e
		goto i
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d9 {
		H = o
		I = G
		J = c
		K = d
		L = f
		N = g
		O = e
		goto i
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ea
	if ea != 0 {
		H = o
		I = G
		J = c
		K = d
		L = f
		N = g
		O = e
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	H = o
	I = G
	J = c
	K = d
	L = f
	N = g
	O = e
	goto i
l:
	gH = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[80])))
	cM = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cM {
		o = bn
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = cM + 1
	gI = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[80])))
	o = gJ
	goto T
bo:
	gC = m.G5
	if e == gC {
		goto m
	}
	if c == e {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aD != bh {
		goto bN
	}
	af = int32(uint32(aD) >> 3)
bO:
	if af == 0 {
		goto l
	}
	if af == 1 {
		goto bP
	}
	cK = af<<2 + 8
	bi = c + cK
	bj = af
	bk = e + cK
bQ:
	gD = *(*int32)(unsafe.Add(a, uint32(bi)))
	gE = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = gD - gE
	if uint32(bj) < 2 {
		bm = bl
		goto aA
	}
	cL = -4
	if bl == 0 {
		bi = bi + cL
		bj = bj + -1
		bk = bk + cL
		goto bQ
	}
	bm = bl
aA:
	if bm != 0 {
		goto m
	}
	goto l
bN:
	cG = 3
	cH = aD & cG
	if cH != bh&cG {
		goto m
	}
	cI = 3
	cJ = int32(uint32(aD) >> (uint(cI) % 32))
	if base.B2i32(cJ-int32(uint32(bh)>>(uint(cI)%32)) != 0)&base.B2i32(cH != 1) != 0 {
		goto m
	}
	af = cJ
	goto bO
bP:
	gF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bm = gF - gG
	goto aA
bp:
	cQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cQ == 0 {
		goto aB
	}
	gM = m.G22
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = m.Env.PyErr_GivenExceptionMatches(m, cQ, gN)
	a = m.M
	if gO != 0 {
		goto bR
	}
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cR
	aL = cR
	aM = 381
	aN = g
	goto n
aB:
	cS = Fn7469(m, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cS
	if cS == 0 {
		goto ay
	}
	goto br
bR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aB
bs:
	ha = m.G5
	hb = m.Env.PyNumber_Subtract(m, ha, c)
	a = m.M
	l = hb
	goto d
S:
	gX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(gX)+48))
	if c0 == 0 {
		goto o
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	if c1 == 0 {
		goto o
	}
	gY = m.G33
	c2 = m.T0[c1].(func(*base.Module, int32, int32) int32)(m, e, c)
	a = m.M
	if gY != c2 {
		l = c2
		goto d
	}
	gZ = m.G33
	c3 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < c3 {
		goto o
	}
	g0 = m.G33
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(g0))) = c4
	if c4 != 0 {
		goto o
	}
	g1 = m.G33
	m.Env.X_Py_Dealloc(m, g1)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 45
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+12))
	g4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g3
	g6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 96
	g7 = m.G15
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = m.Env.PyErr_Format(m, g8, g6+124702, b+16)
	a = m.M
	goto ay
as:
	gV = m.G26
	cY = *(*int32)(unsafe.Add(a, uint32(gV)+48))
	if cY == 0 {
		goto S
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	if cZ == 0 {
		goto S
	}
	gW = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, e, c)
	a = m.M
	l = gW
	goto d
bt:
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if gU&1 == 0 {
		goto as
	}
	cX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cX {
		l = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cX + 1
	l = e
	goto d
bu:
	gS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	gT = m.Env.PyLong_FromSsize_t(m, gS*(1-cT&3)-cV)
	a = m.M
	l = gT
	goto d
bv:
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hc = m.G10
	if c6 != hc {
		goto bS
	}
	hd = m.G5
	if c == hd {
		goto bT
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(c7) {
		goto bU
	}
	he = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c8 = he * (1 - c7&3)
	if c8 != 0 {
		goto bV
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if c9 < 1073741824 {
		bp = c9
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	ag = d
bW:
	U = *(*int32)(unsafe.Add(a, uint32(b)+116))
	hM = *(*int32)(unsafe.Add(a, uint32(U)+4))
	hN = m.G12
	if hM == hN {
		goto bX
	}
	hO = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Y = hO
	dy = U
	dz = -2147483646
	dA = bQ
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Y
	hP = Fn7459(m, dy, dA, dz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hP
	if Y == 0 {
		goto Z
	}
	dB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dB {
		goto Z
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dC
	if dC != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	dD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dD {
		goto aC
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dE
	if dE != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aC:
	dF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dF {
		goto aD
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dG
	if dG != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aD:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dH
	bq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	dI = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < dI {
		goto aE
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = dJ
	if dJ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aE:
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if dL == dK {
		aL = dH
		aM = aF
		aN = g
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	o = dL
	goto T
X:
	*(*int32)(unsafe.Add(a, uint32(d))) = bp + 1
	goto Y
c:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	if A == 0 {
		p = c5
		q = c
		i = l
		n = aF
		r = d
		s = f
		t = g
		u = e
		goto a
	}
	ag = A
	goto bW
bZ:
	hL = m.Env.PyLong_FromSsize_t(m, dj+dg)
	a = m.M
	A = hL
	goto c
b0:
	hK = m.Env.PyNumber_Add(m, d, c)
	a = m.M
	A = hK
	goto c
aa:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dt
	p = dt
	q = c
	i = l
	n = aF
	r = d
	s = f
	t = g
	u = e
	goto a
bS:
	hq = m.G26
	if c6 != hq {
		goto b0
	}
	hr = m.G5
	if c == hr {
		goto ab
	}
	df = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(df) {
		goto b1
	}
	hs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dg = hs * (1 - df&3)
	if dg != 0 {
		goto b2
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dh {
		A = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dh + 1
	A = c
	goto c
bT:
	hh = m.G5
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+4))
	da = *(*int32)(unsafe.Add(a, uint32(hi)+48))
	if da == 0 {
		goto p
	}
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	if db == 0 {
		goto p
	}
	hj = m.G33
	hk = m.G5
	dc = m.T0[db].(func(*base.Module, int32, int32) int32)(m, d, hk)
	a = m.M
	if hj != dc {
		A = dc
		goto c
	}
	hl = m.G33
	dd = *(*int32)(unsafe.Add(a, uint32(hl)))
	if 1073741823 < dd {
		goto p
	}
	hm = m.G33
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(hm))) = de
	if de != 0 {
		goto p
	}
	hn = m.G33
	m.Env.X_Py_Dealloc(m, hn)
	a = m.M
p:
	ho = m.G1
	hp = m.G5
	Fn7613(m, d, hp, ho+124351)
	a = m.M
	goto aa
ac:
	iv = *(*float64)(unsafe.Add(a, uint32(d)+8))
	hg = m.Env.PyFloat_FromDouble(m, base.F64_add(bL, iv))
	a = m.M
	A = hg
	goto c
bU:
	fs = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(fs, float64(-1)) != 0 {
		bL = fs
		goto ac
	}
	hf = m.Env.PyErr_Occurred(m)
	a = m.M
	if hf != 0 {
		goto aa
	}
	bL = float64(-1)
	goto ac
bV:
	bL = base.F64_convert_i32_s(c8)
	goto ac
ab:
	hx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	do = *(*int32)(unsafe.Add(a, uint32(hx)+48))
	if do == 0 {
		goto q
	}
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	if dp == 0 {
		goto q
	}
	hy = m.G33
	dq = m.T0[dp].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	if hy != dq {
		A = dq
		goto c
	}
	hz = m.G33
	dr = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741823 < dr {
		goto q
	}
	hA = m.G33
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(hA))) = ds
	if ds != 0 {
		goto q
	}
	hB = m.G33
	m.Env.X_Py_Dealloc(m, hB)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 43
	hC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+12))
	hE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hF
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hD
	hG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 96
	hH = m.G15
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = m.Env.PyErr_Format(m, hI, hG+124702, b)
	a = m.M
	goto aa
aF:
	hv = m.G26
	dm = *(*int32)(unsafe.Add(a, uint32(hv)+48))
	if dm == 0 {
		goto ab
	}
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	if dn == 0 {
		goto ab
	}
	hw = m.T0[dn].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	A = hw
	goto c
b1:
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if hu&1 == 0 {
		goto aF
	}
	dl = *(*int32)(unsafe.Add(a, uint32(d)))
	if dl < 1073741824 {
		bp = dl
		goto X
	}
	goto Y
b2:
	di = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(di) {
		goto aF
	}
	ht = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dj = ht * (1 - di&3)
	if dj != 0 {
		goto bZ
	}
	dk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= dk {
		goto Y
	}
	bp = dk
	goto X
bX:
	aG = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(U)+8))
	du = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < du {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = du + 1
b3:
	dv = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dv {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = dv + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aH
	dw = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dw {
		goto aG
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dx
	if dx != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aG:
	Y = aG
	dy = aH
	dz = 3
	dA = b + 96
	goto bY
bH:
	dP = m.Env.PyErr_Occurred(m)
	a = m.M
	if dP == 0 {
		goto aH
	}
	hS = m.G22
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	hU = m.Env.PyErr_GivenExceptionMatches(m, dP, hT)
	a = m.M
	if hU != 0 {
		goto b5
	}
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dQ
	p = o
	q = c
	i = dQ
	n = 383
	r = d
	s = f
	t = g
	u = e
	goto a
aH:
	bs = Fn7469(m, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bs
	if bs != 0 {
		F = bs
		goto bJ
	}
	p = o
	q = c
	i = 0
	n = 383
	r = d
	s = f
	t = g
	u = e
	goto a
b5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aH
bK:
	aI = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dR {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = dR + 1
b6:
	dS = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dS {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dS + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aJ
	dT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dT {
		goto aI
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dU
	if dU != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aI:
	ai = aJ
	Z = aI
	dV = 3
	dW = b + 96
	goto bL
aj:
	E = 0
	ab = eK
	goto f
ai:
	h7 = m.Env.PyErr_GivenExceptionMatches(m, k, V)
	a = m.M
	if h7 != 0 {
		goto w
	}
	h8 = m.Env.PyErr_GivenExceptionMatches(m, k, z)
	a = m.M
	eH = h8
	goto aU
aQ:
	eC = 1
	if k == z {
		w = eC
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if bF == 0 {
		goto b8
	}
	eD = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	if 1 <= eD {
		goto b9
	}
	aT = 0
	goto x
aT:
	h4 = m.G24
	if V == h4 {
		w = ak
		goto b
	}
	bE = k
ca:
	if bE == 0 {
		goto cb
	}
	eB = *(*int32)(unsafe.Add(a, uint32(bE)+128))
	if eB != z {
		bE = eB
		goto ca
	}
	w = ak
	goto b
aR:
	ez = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	if !(1 <= ez) {
		aT = 0
		goto x
	}
	bB = bz + 16
	bC = ez + -1
cc:
	eA = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = base.B2i32(eA == V) | base.B2i32(eA == z)
	if bD != 0 {
		w = bD
		goto b
	}
	if bC != 0 {
		bB = bB + 4
		bC = bC + -1
		goto cc
	}
	w = bD
	goto b
cb:
	h5 = m.G24
	aT = base.B2i32(z == h5)
	goto x
b8:
	bI = k
cd:
	if bI == 0 {
		goto ce
	}
	eG = *(*int32)(unsafe.Add(a, uint32(bI)+128))
	if eG != z {
		bI = eG
		goto cd
	}
	w = eC
	goto b
b9:
	bG = bF + 16
	bH = eD + -1
cf:
	eE = *(*int32)(unsafe.Add(a, uint32(bG)))
	eF = base.B2i32(eE == z)
	if eE == z {
		w = eF
		goto b
	}
	if bH != 0 {
		bG = bG + 4
		bH = bH + -1
		goto cf
	}
	w = eF
	goto b
ce:
	h6 = m.G24
	w = base.B2i32(z == h6)
	goto b
aV:
	ia = m.G26
	if bJ != ia {
		goto cg
	}
	ib = m.G26
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+44))
	id = m.T0[ic].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	aU = id
aJ:
	if aU != 0 {
		W = aU
		goto ak
	}
	eK = 385
	goto aj
cg:
	ie = m.G10
	if bJ == ie {
		ig = m.G10
		ih = *(*int32)(unsafe.Add(a, uint32(ig)+44))
		ii = m.T0[ih].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		aU = ii
		goto aJ
	}
	ij = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[81])))
	il = m.Env.PyObject_Format(m, h, ik)
	a = m.M
	aU = il
	goto aJ
}
func Fn9006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gc, b, co, gd, aO, cp, bB, cq, bC, cr, ge, gf, bD, cs, bE, ct int32
	var aP, gg, gh, gi, gj, gk, cu, bF, bG, cv, gl, cw, cx, bH, af, ag int32
	var gm, gn, gp, gq, cy, av, c, aQ, S, aw, ax, o, cz, gr, gs, cA int32
	var cB, aR, cC, cD, ay, gt, cE, az, f, bI, cF, aA, g, h, i, e int32
	var d, u, gu, gv, cG, gw, bJ, cH, bK, cI, bL, cJ, aS, bM, cK, gx int32
	var gy, gz, cL, cM, v, cN, cO, cP, gA, gB, gC, cQ, gD, gE, gF, gG int32
	var cR, gH, gI, gJ, cS, k, T, cT, gK, gL, cU, cV, bN, cW, gM, bO int32
	var bP, cX, gN, cY, bQ, cZ, c0, aB, gO, gP, gQ, gR, bR, c1, c2, c3 int32
	var gS, gT, gU, aT, aU, aV, aW, c4, bS, c5, bT, c6, bU, c7, c8, aX int32
	var q, c9, da, db, gV, gW, aY, U, dc, gX, dd, gY, gZ, g0, de, df int32
	var w, dg, dh, p, di, dj, dk, r, dl, dm, dn, g1, do, g2, dp, g3 int32
	var g4, x, dq, g5, g6, g7, g8, dr, ds, dt, du, dv, dw, g9, ha, bV int32
	var dx, dy, dz, dA, dB, l, O, hb, bW, V, hc, dC, bX, dD, bY, dE int32
	var hd, W, s, t, dF, he, hf, H, dG, dH, dI, dJ, hg, hh, I, dK int32
	var bZ, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, b0 int32
	var hi, hj, dZ, aZ, d0, d1, P, b1, d2, ah, d3, ai, d4, K, j, d5 int32
	var hk, b2, hl, aC, d6, d7, hm, hn, ho, d8, b3, hp, hq, J, d9, ea int32
	var b4, hr, hs, ht, hu, eb, ec, ed, ee, ef, b5, hv, hw, aD, eg, eh int32
	var ei, ej, ek, b6, hx, hy, hz, hA, a0, L, hB, hC, N, el, em, en int32
	var eo, ep, a1, hD, hE, hF, hG, hH, eq, er, a2, a3, a4, a5, a6, es int32
	var et, a7, eu, hI, hJ, n, hK, hL, hM, hN, ev, hO, ew, b7, ex, b8 int32
	var b9, ey, ez, ca, eA, hP, aE, eB, cb, cc, eC, hQ, eD, cd, aj, hR int32
	var hS, hT, a8, ce, eE, cf, eF, hU, eG, cg, eH, hV, eI, aF, ch, hW int32
	var a9, eJ, eK, hX, hY, ba, eL, eM, eN, eO, eP, eQ, ci, eR, cj, eS int32
	var eT, ck, eU, eV, eW, bb, eX, eY, eZ, bc, e0, e1, e2, e3, e4, e5 int32
	var e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl int32
	var fm, fn, fo, aG, fp, bd, fq, fr, fs, ft, aH, fu, fv, ak, al, am int32
	var an, aI, aJ, aK, cl, cm, fw, fx, fy, hZ, h0, h1, h2, h3, be, bf int32
	var bg, bh, bi, bj, bk, fz, y, z, A, B, C, D, E, F, G, fA int32
	var fB, ao, ap, Q, R, aL, aq, ar, as, at, au, bl, fC, fD, fE, fF int32
	var bm, fG, fH, bn, fI, fJ, fK, fL, fM, cn, bo, bp, bq, br, bs, bt int32
	var bu, bv, fN, fO, X, Y, Z, aa, ab, ac, ad, ae, fP, fQ, fR, fS int32
	var fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, bw, f3, f4, bx, f5, f6 int32
	var aM, by, h4, h5, h6, bz, f7, f8, bA, f9, ga, gb, aN int32
	var h7 int64
	_, _, _, _, _, _ = gi, gR, gU, hY, h3, h6
	gc = m.G0
	b = gc - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	co = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gd
	h7 = *(*int64)(unsafe.Add(a, uint32(co)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h7
	if l3 == 0 {
		goto af
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aO < 0 {
		goto j
	}
	if aO == 0 {
		goto af
	}
	cp = l1 + l2<<2
	switch l2 {
	case 0:
		goto aO
	case 1:
		goto ag
	case 2:
		goto aP
	default:
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	aP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aP + 77707
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aP + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aP + 27538
	gg = m.G15
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = m.Env.PyErr_Format(m, gh, aP+124398, b+48)
	a = m.M
k:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bA == 0 {
		goto r
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < f9 {
		goto r
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = ga
	if ga != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
r:
	gb = m.G1
	Fn8736(m, gb+77667, 1663, gb+3760)
	a = m.M
	aN = 0
l:
	m.G0 = b + 144
	return aN
j:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bz == 0 {
		goto k
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < f7 {
		goto k
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = f8
	if f8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	goto k
d:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	by = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = by + 77707
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = by + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = by + 27538
	h4 = m.G15
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	h6 = m.Env.PyErr_Format(m, h5, by+124398, b+80)
	a = m.M
	goto j
aR:
	aM = af + 2
	goto d
aS:
	aM = af + 3
	goto d
m:
	av = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aQ
	S = m.Env.PyDict_New(m)
	a = m.M
	if S != 0 {
		goto aT
	}
	aw = 0
	e9 = aw
	fa = aw
	fb = 1666
	fc = aQ
	fd = aw
	fe = aw
	ff = aw
aU:
	fg = e9
	fh = fa
	fi = fb
	fj = fc
	fk = fd
	fl = fe
	fm = ff
	fn = 0
aV:
	fo = 0
	ao = fg
	ap = fh
	Q = fo
	R = fo
	aL = fi
	aq = fj
	ar = fk
	as = fl
	at = fm
	au = fn
n:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bl == 0 {
		goto s
	}
	fC = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fC {
		goto s
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fD
	if fD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
s:
	if Q == 0 {
		goto t
	}
	fE = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fE {
		goto t
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fF
	if fF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
t:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bm == 0 {
		goto u
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fG {
		goto u
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fH
	if fH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
u:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bn == 0 {
		goto v
	}
	fI = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fI {
		goto v
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fJ
	if fJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
v:
	if R == 0 {
		goto w
	}
	fK = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fK {
		goto w
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fL
	if fL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
w:
	fM = m.G1
	Fn8736(m, fM+77667, aL, fM+3760)
	a = m.M
	cn = 0
	if S == cn {
		X = ao
		Y = ap
		Z = cn
		aa = aq
		ab = ar
		ac = as
		ad = at
		ae = au
		goto x
	}
	bo = ao
	bp = ap
	bq = cn
	br = aq
	bs = ar
	bt = as
	bu = at
	bv = au
aW:
	fN = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fN {
		X = bo
		Y = bp
		Z = bq
		aa = br
		ab = bs
		ac = bt
		ad = bu
		ae = bv
		goto x
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fO
	if fO != 0 {
		X = bo
		Y = bp
		Z = bq
		aa = br
		ab = bs
		ac = bt
		ad = bu
		ae = bv
		goto x
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	X = bo
	Y = bp
	Z = bq
	aa = br
	ab = bs
	ac = bt
	ad = bu
	ae = bv
x:
	if aa == 0 {
		goto y
	}
	fP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fP {
		goto y
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fQ
	if fQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
y:
	if ab == 0 {
		goto z
	}
	fR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fR {
		goto z
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fS
	if fS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
z:
	if X == 0 {
		goto A
	}
	fT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fT {
		goto A
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fU
	if fU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
A:
	if Y == 0 {
		goto B
	}
	fV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fV {
		goto B
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fW
	if fW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
B:
	if ac == 0 {
		goto C
	}
	fX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fX {
		goto C
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fY
	if fY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
C:
	if ad == 0 {
		goto D
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fZ {
		goto D
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = f0
	if f0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
D:
	if ae == 0 {
		goto E
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < f1 {
		goto E
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = f2
	if f2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
E:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bw == 0 {
		goto F
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < f3 {
		goto F
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = f4
	if f4 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
F:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bx == 0 {
		aN = Z
		goto l
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < f5 {
		aN = Z
		goto l
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = f6
	if f6 != 0 {
		aN = Z
		goto l
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	aN = Z
	goto l
ah:
	cu = (2 - l2) & 3
	if cu == 0 {
		bH = l2
		goto aX
	}
	bF = l2
	bG = b + 112 + l2<<2
	cv = cu
aY:
	gl = *(*int32)(unsafe.Add(a, uint32(bG)))
	if gl == 0 {
		aM = bF
		goto d
	}
	cw = bF + 1
	cx = cv + -1
	if cx != 0 {
		bF = cw
		bG = bG + 4
		cv = cx
		goto aY
	}
	bH = cw
aX:
	if uint32(l2+1) < 3 {
		goto m
	}
	af = bH
	ag = b + 112 + bH<<2
aZ:
	gm = *(*int32)(unsafe.Add(a, uint32(ag)))
	if gm == 0 {
		aM = af
		goto d
	}
	gn = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	if gn != 0 {
		goto a0
	}
	aM = af + 1
	goto d
aO:
	gj = m.G1
	gk = Fn8873(m, l3, cp, b+120, b+112, l2, aO, gj+77707)
	a = m.M
	if gk < 0 {
		goto j
	}
	goto ah
af:
	if l2 != 2 {
		goto aQ
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l1)))
	cs = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cs {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cs + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ct {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = ct + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bE
	goto m
ag:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)))
	cr = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cr {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cr + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bC
	ge = m.G1
	gf = Fn8873(m, l3, cp, b+120, b+112, l2, aO, ge+77707)
	a = m.M
	if gf < 0 {
		goto j
	}
	if 1 < uint32(l2) {
		goto m
	}
	goto ah
aP:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cq {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cq + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bB
	goto ag
a0:
	gp = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	if gp == 0 {
		goto aR
	}
	gq = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	if gq == 0 {
		goto aS
	}
	cy = af + 4
	if cy != 2 {
		af = cy
		ag = ag + 16
		goto aZ
	}
	goto m
a:
	fA = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fA {
		ao = y
		ap = z
		Q = A
		R = B
		aL = C
		aq = o
		ar = E
		as = F
		at = G
		au = ax
		goto n
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fB
	if fB != 0 {
		ao = y
		ap = z
		Q = A
		R = B
		aL = C
		aq = o
		ar = E
		as = F
		at = G
		au = ax
		goto n
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	ao = y
	ap = z
	Q = A
	R = B
	aL = C
	aq = o
	ar = E
	as = F
	at = G
	au = ax
	goto n
o:
	fz = 0
	y = be
	z = bf
	A = fz
	B = fz
	C = bg
	D = bh
	E = bi
	F = bj
	G = bk
	goto a
G:
	fw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fw {
		goto ai
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fx
	if fx != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ai:
	fy = 0
	hZ = Fn8896(m)
	a = m.M
	if hZ != 0 {
		y = g
		z = h
		A = U
		B = fy
		C = aX
		D = f
		E = i
		F = e
		G = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cl
	h0 = m.G1
	h1 = m.G9
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	h3 = m.Env.PyErr_Format(m, h2, h0+52812, b+32)
	a = m.M
	y = g
	z = h
	A = U
	B = fy
	C = aX
	D = f
	E = i
	F = e
	G = d
	goto a
e:
	y = p
	z = r
	A = aI
	B = 0
	C = aJ
	D = f
	E = l
	F = I
	G = aK
	goto a
b:
	y = p
	z = r
	A = ak
	B = 0
	C = al
	D = f
	E = l
	F = am
	G = an
	goto a
aj:
	fp = *(*int32)(unsafe.Add(a, uint32(O)+92))
	bd = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = W
	if bd == 0 {
		goto H
	}
	fq = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fq {
		goto H
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fr
	if fr != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
H:
	if s == 0 {
		goto I
	}
	fs = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fs {
		goto I
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ft
	if ft != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
I:
	aH = 0
	if t == aH {
		ak = aH
		al = aG
		am = e
		an = d
		goto b
	}
	fu = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fu {
		ak = aH
		al = aG
		am = e
		an = d
		goto b
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fv
	if fv != 0 {
		ak = aH
		al = aG
		am = e
		an = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	ak = aH
	al = aG
	am = e
	an = d
	goto b
aT:
	ax = 0
	o = m.Env.PyList_New(m, ax)
	a = m.M
	if o != 0 {
		goto a5
	}
	cC = 1667
	cD = 0
a6:
	ay = 0
	fg = ay
	fh = ay
	fi = cC
	fj = cD
	fk = ay
	fl = ay
	fm = ay
	fn = ax
	goto aV
ak:
	aA = 0
	g = aA
	h = aA
	i = aA
	e = aA
	d = aA
	u = cF
c:
	if bI != 0 {
		goto a7
	}
	gu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gv = m.G14
	cG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if gu != gv {
		goto a8
	}
	if cG <= u {
		goto p
	}
	gw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(gw+u<<2)))
	cH = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if cH < 1073741824 {
		bL = bJ
		cJ = cH
		goto al
	}
	aS = bJ
am:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aS
	k = aS
	T = u + 1
a9:
	cT = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gK = m.G13
	if cT == gK {
		goto ba
	}
	gL = m.G14
	if cT != gL {
		goto bb
	}
	cU = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if cU != 3 {
		aB = cU
		goto an
	}
	cV = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < cW {
		bO = cV
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cW + 1
	gM = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bO = gM
bc:
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < cX {
		cY = bO
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = cX + 1
	gN = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cY = gN
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(cY)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < cZ {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = cZ + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bQ
	bU = bN
ao:
	c7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c7 {
		goto ap
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c8
	if c8 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	w = bU
J:
	if i == 0 {
		goto K
	}
	dg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dg {
		goto K
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dh
	if dh != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	p = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if g == 0 {
		goto L
	}
	di = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < di {
		goto L
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dj
	if dj != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dk
	r = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if h == dk {
		goto M
	}
	dl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dl {
		goto M
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dm
	if dm != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dn
	g1 = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[84])))
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(g2)+72))
	if dp == dn {
		goto bf
	}
	g3 = m.T0[dp].(func(*base.Module, int32, int32) int32)(m, c, do)
	a = m.M
	x = g3
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = x
	dq = 1669
	if x != 0 {
		goto bh
	}
	a2 = 0
	a3 = dq
	a4 = w
	a5 = e
	a6 = d
N:
	y = p
	z = r
	A = 0
	B = a2
	C = a3
	D = f
	E = a4
	F = a5
	G = a6
	goto a
bi:
	gt = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(gt)+112))
	if cE != 0 {
		f = aR
		bI = cE
		cF = -1
		goto ak
	}
	az = 0
	be = az
	bf = az
	bg = 1668
	bh = aR
	bi = az
	bj = az
	bk = az
	goto o
a5:
	cz = *(*int32)(unsafe.Add(a, uint32(av)+4))
	gr = m.G14
	if cz == gr {
		goto bj
	}
	gs = m.G13
	if cz != gs {
		goto bk
	}
bj:
	cA = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cA {
		cB = 0
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = cA + 1
	cB = 0
bl:
	f = av
	bI = cB
	cF = 0
	goto ak
bk:
	aR = m.Env.PyObject_GetIter(m, av)
	a = m.M
	if aR != 0 {
		goto bi
	}
	cC = 1668
	cD = o
	goto a6
bb:
	aX = 1668
	q = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if q == 0 {
		be = g
		bf = h
		bg = aX
		bh = f
		bi = i
		bj = e
		bk = d
		goto o
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c9 {
		goto aq
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = da
	if da != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aq:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = db
	gV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(gW)+112))
	U = m.T0[aY].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if U != 0 {
		goto bm
	}
	cl = gV + 27538
	cm = db
	goto G
bn:
	aW = *(*int32)(unsafe.Add(a, uint32(k)+16))
	c4 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < c4 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = c4 + 1
bo:
	bS = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bS
	c5 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < c5 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = c5 + 1
bp:
	bT = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bT
	c6 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < c6 {
		bU = aW
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = c6 + 1
	bU = aW
	goto ao
q:
	y = g
	z = h
	A = aT
	B = 0
	C = aU
	D = aV
	E = i
	F = e
	G = d
	goto a
p:
	cL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cL {
		goto ar
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cM
	if cM != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ar:
	v = m.Env.PyDict_New(m)
	a = m.M
	if v != 0 {
		goto bq
	}
	e9 = g
	fa = h
	fb = 1683
	fc = o
	fd = i
	fe = e
	ff = d
	goto aU
a7:
	bM = m.T0[bI].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bM
	if bM != 0 {
		k = bM
		T = u
		goto a9
	}
	cK = m.Env.PyErr_Occurred(m)
	a = m.M
	if cK == 0 {
		goto p
	}
	gx = m.G25
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = Fn8760(m, cK, gy)
	a = m.M
	if gz != 0 {
		goto br
	}
	be = g
	bf = h
	bg = 1668
	bh = f
	bi = i
	bj = e
	bk = d
	goto o
al:
	*(*int32)(unsafe.Add(a, uint32(bL))) = cJ + 1
	aS = bL
	goto am
a8:
	if cG <= u {
		goto p
	}
	bK = *(*int32)(unsafe.Add(a, uint32(f+16+u<<2)))
	cI = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < cI {
		aS = bK
		goto am
	}
	bL = bK
	cJ = cI
	goto al
br:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
bq:
	cN = 0
	cO = 1683
	cP = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[85])))
	gB = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[86])))
	gC = m.Env.PyDict_SetItem(m, v, gA, gB)
	a = m.M
	if gC < cN {
		aT = cN
		aU = cO
		aV = v
		goto q
	}
	cQ = 0
	gD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[87])))
	gF = m.Env.PyDict_SetItem(m, v, gE, S)
	a = m.M
	if gF < cQ {
		aT = cQ
		aU = cO
		aV = v
		goto q
	}
	gG = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if gG == 0 {
		goto bs
	}
	cR = 0
	gH = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[88])))
	gJ = m.Env.PyDict_SetItem(m, v, gI, o)
	a = m.M
	if !(cR <= gJ) {
		ao = g
		ap = h
		Q = cR
		R = 0
		aL = 1685
		aq = o
		ar = i
		as = e
		at = d
		au = v
		goto n
	}
bs:
	cS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cS {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cS + 1
bt:
	bo = g
	bp = h
	bq = v
	br = o
	bs = i
	bt = e
	bu = d
	bv = v
	goto aW
an:
	if aB < 4 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	gO = m.G1
	gP = m.G9
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = m.Env.PyErr_Format(m, gQ, gO+124482, b)
	a = m.M
	be = g
	bf = h
	bg = 1668
	bh = f
	bi = i
	bj = e
	bk = d
	goto o
ba:
	c0 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if c0 == 3 {
		goto bn
	}
	aB = c0
	goto an
bu:
	bR = 0
	c1 = 1668
	if aB < bR {
		aT = bR
		aU = c1
		aV = f
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aB
	c2 = m.G1
	if aB == 1 {
		goto bv
	}
	c3 = 27538
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c2 + c3
	gS = m.G9
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_Format(m, gT, c2+52812, b+16)
	a = m.M
	aT = bR
	aU = c1
	aV = f
	goto q
bv:
	c3 = 124857
	goto bw
bm:
	dc = m.T0[aY].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dc
	gX = m.G1
	if dc == 0 {
		cl = gX + 124857
		cm = 1
		goto G
	}
	dd = m.T0[aY].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dd
	gY = m.G1
	if dd == 0 {
		cl = gY + 27538
		cm = 2
		goto G
	}
	gZ = m.T0[aY].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	g0 = Fn8900(m, gZ, 3)
	a = m.M
	if g0 < 0 {
		y = g
		z = h
		A = U
		B = q
		C = aX
		D = f
		E = i
		F = e
		G = d
		goto a
	}
	de = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < de {
		w = U
		goto J
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = df
	if df != 0 {
		w = U
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	w = U
	goto J
bf:
	g4 = m.Env.PyObject_GetAttr(m, c, do)
	a = m.M
	x = g4
	goto bg
as:
	g = p
	h = r
	i = l
	e = e7
	d = e8
	u = T
	goto c
O:
	if j == n {
		a9 = 1
		goto P
	}
	hK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+84))
	if -1 < hL {
		goto Q
	}
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(j)+87)))
	if hM&64 == 0 {
		goto Q
	}
	hN = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(hN)+84))
	if -1 < ev {
		goto at
	}
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if hO&64 == 0 {
		goto at
	}
	ew = 1
	if j == n {
		aE = ew
		goto f
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(j)+172))
	if b7 == 0 {
		goto bx
	}
	ex = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	if 1 <= ex {
		goto by
	}
	eB = 0
bz:
	a9 = eB
P:
	eJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eJ {
		goto au
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eK
	if eK != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
au:
	if P == 0 {
		goto av
	}
	hX = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if hX == K {
		goto av
	}
	hY = m.Env.PyException_SetTraceback(m, P, K)
	a = m.M
av:
	ba = *(*int32)(unsafe.Add(a, uint32(O)+88))
	*(*int32)(unsafe.Add(a, uint32(O)+88)) = P
	if ba == 0 {
		goto R
	}
	eL = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eL {
		goto R
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = eM
	if eM != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
R:
	if j == 0 {
		goto S
	}
	eN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eN {
		goto S
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eO
	if eO != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
S:
	if K == 0 {
		goto T
	}
	eP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eP {
		goto T
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eQ
	if eQ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
T:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ci
	if a9 != 0 {
		goto bA
	}
	aG = 1672
	goto aj
aw:
	aG = 1673
	goto aj
ax:
	if es == 0 {
		g = p
		h = r
		i = l
		e = N
		d = L
		u = T
		goto c
	}
	et = *(*int32)(unsafe.Add(a, uint32(o)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if et <= a7 {
		goto ay
	}
	if a7 <= et>>1 {
		goto ay
	}
	eu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eu {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = eu + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = a7 + 1
	hI = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(hI+a7<<2))) = l
	e7 = N
	e8 = L
	goto as
bh:
	g5 = m.G18
	if x == g5 {
		goto az
	}
	g6 = m.G17
	if x == g6 {
		goto az
	}
	g7 = m.G5
	if x != g7 {
		goto bC
	}
az:
	g8 = m.G18
	dt = base.B2i32(x == g8)
bD:
	du = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < du {
		goto aA
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dv
	if dv != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aA:
	if dt != 0 {
		goto bE
	}
	l = w
bF:
	O = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hb = *(*int32)(unsafe.Add(a, uint32(O)+92))
	bW = hb
bG:
	V = *(*int32)(unsafe.Add(a, uint32(bW)))
	if V == 0 {
		goto bH
	}
	hc = m.G5
	if V != hc {
		goto bI
	}
bH:
	dC = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	if dC != 0 {
		bW = dC
		goto bG
	}
	bX = 0
	W = bX
	s = bX
	t = bX
bJ:
	dF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dF {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dF + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = r
	he = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	H = m.Env.PyObject_VectorcallMethod(m, hf, b+120, int32(-2147483646), int32(0))
	a = m.M
	dG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dG {
		goto aB
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dH
	if dH != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aB:
	if H == 0 {
		goto bL
	}
	dI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dI {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = dI + 1
bM:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dJ
	hg = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = H
	I = m.Env.PyObject_VectorcallMethod(m, hh, b+120, int32(-2147483647), dJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = I
	dK = *(*int32)(unsafe.Add(a, uint32(H)))
	if dK < 1073741824 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
U:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dO
	if I == dO {
		goto g
	}
	if e == 0 {
		goto V
	}
	dP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dP {
		goto V
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dQ
	if dQ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
V:
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dR
	if s == dR {
		goto W
	}
	dS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dS {
		goto W
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dT
	if dT != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
W:
	if W == 0 {
		goto X
	}
	dU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dU {
		goto X
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dV
	if dV != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
X:
	if t == 0 {
		goto Y
	}
	dW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dW {
		goto Y
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dX
	if dX != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Y:
	dY = 0
	b0 = 1675
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[91])))
	dZ = m.Env.PySequence_Contains(m, I, hj)
	a = m.M
	if dY <= dZ {
		goto bO
	}
	aI = dY
	aJ = b0
	aK = d
	goto e
bC:
	dr = 0
	ds = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if dr <= ds {
		dt = ds
		goto bD
	}
	a2 = dr
	a3 = dq
	a4 = w
	a5 = e
	a6 = d
	goto N
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	dw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dw {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dw + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = r
	g9 = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	bV = m.Env.PyObject_VectorcallMethod(m, ha, b+120, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bV
	dx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dx {
		goto aC
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dy
	if dy != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aC:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dz
	if bV == 0 {
		a2 = dz
		a3 = 1670
		a4 = w
		a5 = e
		a6 = d
		goto N
	}
	dA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dA {
		goto aD
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dB
	if dB != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	l = bV
	goto bF
bI:
	dD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dD {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = dD + 1
bQ:
	bY = *(*int32)(unsafe.Add(a, uint32(V)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < dE {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = dE + 1
bR:
	hd = m.Env.PyException_GetTraceback(m, V)
	a = m.M
	W = V
	s = bY
	t = hd
	goto bJ
bO:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if dZ != 0 {
		a0 = b3
		L = d
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
	if 1073741823 < b3 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b3 + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = r
	hp = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	J = m.Env.PyObject_VectorcallMethod(m, hq, b+120, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = J
	d9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d9 {
		goto aE
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ea
	if ea != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aE:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b4
	if J == b4 {
		aI = b4
		aJ = b0
		aK = d
		goto e
	}
	hr = m.G18
	if J == hr {
		goto aF
	}
	hs = m.G17
	if J == hs {
		goto aF
	}
	ht = m.G5
	if J != ht {
		goto bT
	}
aF:
	hu = m.G18
	ed = base.B2i32(J == hu)
bU:
	ee = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ee {
		goto aG
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ef
	if ef != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aG:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if ed == 0 {
		a0 = b5
		L = d
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
	if 1073741823 < b5 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b5 + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l
	hv = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	aD = m.Env.PyObject_VectorcallMethod(m, hw, b+120, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aD
	eg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eg {
		goto aH
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eh
	if eh != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aH:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ei
	if aD != 0 {
		goto bW
	}
	aI = ei
	aJ = 1676
	aK = d
	goto e
g:
	P = *(*int32)(unsafe.Add(a, uint32(O)+88))
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(O)+88)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = P
	if P != 0 {
		goto bX
	}
	d2 = 0
	K = d2
	j = d2
aa:
	d5 = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[95])))
	b2 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[96])))
	hl = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, hk, b2, hl)
	a = m.M
	if aC == 0 {
		goto bY
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < d6 {
		n = aC
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = d6 + 1
	n = aC
	goto O
bL:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aZ == 0 {
		goto g
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < d0 {
		goto g
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = d1
	if d1 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	goto g
bN:
	bZ = dK + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bZ
	if bZ == 0 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	dM = bZ
b0:
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dN
	if dN != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto U
bZ:
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	dL = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dL {
		goto U
	}
	dM = dL
	goto b0
bX:
	ah = *(*int32)(unsafe.Add(a, uint32(P)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ah
	d3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < d3 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = d3 + 1
b1:
	ai = *(*int32)(unsafe.Add(a, uint32(P)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ai
	if ai == 0 {
		K = 0
		j = ah
		goto aa
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < d4 {
		K = ai
		j = ah
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = d4 + 1
	K = ai
	j = ah
	goto aa
bY:
	d7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d7 == 0 {
		goto b2
	}
	hm = m.G22
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = m.Env.PyErr_GivenExceptionMatches(m, d7, hn)
	a = m.M
	if ho == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b2:
	d8 = Fn8739(m, b2)
	a = m.M
	if d8 != 0 {
		n = d8
		goto O
	}
	goto aw
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
	if 1073741823 < a0 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a0 + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = I
	hB = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	N = m.Env.PyObject_VectorcallMethod(m, hC, b+120, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = N
	el = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < el {
		goto aI
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = em
	if em != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aI:
	en = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = en
	if N != 0 {
		goto b4
	}
	aI = en
	aJ = 1678
	aK = L
	goto e
bT:
	eb = 0
	ec = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	if ec < eb {
		aI = eb
		aJ = b0
		aK = d
		goto e
	}
	ed = ec
	goto bU
bW:
	if d == 0 {
		goto ab
	}
	ej = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ej {
		goto ab
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ek
	if ek != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ab:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b6
	hx = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[91])))
	hz = m.Env.PyObject_SetItem(m, I, hy, aD)
	a = m.M
	if !(b6 <= hz) {
		y = p
		z = r
		A = b6
		B = 0
		C = 1677
		D = f
		E = l
		F = I
		G = aD
		goto a
	}
	hA = *(*int32)(unsafe.Add(a, uint32(c)))
	a0 = hA
	L = aD
	goto Z
b4:
	eo = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eo {
		goto aJ
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ep
	if ep != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aJ:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a1
	hD = m.Env.PyDict_SetItem(m, S, l, N)
	a = m.M
	if !(a1 <= hD) {
		ak = a1
		al = 1679
		am = N
		an = L
		goto b
	}
	hE = m.G18
	if p == hE {
		goto aK
	}
	hF = m.G17
	if p == hF {
		goto aK
	}
	hG = m.G5
	if p != hG {
		goto b5
	}
aK:
	hH = m.G18
	es = base.B2i32(p == hH)
	goto ax
b5:
	eq = 0
	er = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if eq <= er {
		es = er
		goto ax
	}
	a2 = eq
	a3 = 1680
	a4 = l
	a5 = N
	a6 = L
	goto N
ay:
	hJ = m.Env.PyList_Append(m, o, l)
	a = m.M
	if hJ != -1 {
		g = p
		h = r
		i = l
		e = N
		d = L
		u = T
		goto c
	}
	ak = a1
	al = 1681
	am = N
	an = L
	goto b
Q:
	hW = m.Env.PyErr_GivenExceptionMatches(m, j, n)
	a = m.M
	a9 = hW
	goto P
at:
	if ev&67108864 == 0 {
		goto Q
	}
	cb = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 1 <= cb {
		goto b6
	}
	ch = 0
aL:
	a9 = ch
	goto P
f:
	eB = aE
	goto bz
bx:
	ca = j
b7:
	if ca == 0 {
		goto b8
	}
	eA = *(*int32)(unsafe.Add(a, uint32(ca)+128))
	if eA != n {
		ca = eA
		goto b7
	}
	aE = ew
	goto f
by:
	b8 = b7 + 16
	b9 = ex + -1
b9:
	ey = *(*int32)(unsafe.Add(a, uint32(b8)))
	ez = base.B2i32(ey == n)
	if ey == n {
		aE = ez
		goto f
	}
	if b9 != 0 {
		b8 = b8 + 4
		b9 = b9 + -1
		goto b9
	}
	aE = ez
	goto f
b8:
	hP = m.G24
	aE = base.B2i32(n == hP)
	goto f
b6:
	cc = n + 16
	eC = cb
ca:
	hQ = *(*int32)(unsafe.Add(a, uint32(cc)))
	if j == hQ {
		goto cb
	}
	eD = eC + -1
	if eD != 0 {
		cc = cc + 4
		eC = eD
		goto ca
	}
	cd = 0
cc:
	aj = *(*int32)(unsafe.Add(a, uint32(n+16+cd<<2)))
	hR = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+84))
	if -1 < hS {
		goto h
	}
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+87)))
	if hT&64 == 0 {
		goto h
	}
	a8 = 1
	if j == aj {
		aF = a8
		goto i
	}
	ce = *(*int32)(unsafe.Add(a, uint32(j)+172))
	if ce == 0 {
		goto cd
	}
	eE = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	if eE < 1 {
		goto h
	}
	cf = ce + 16
	eF = eE
ce:
	hU = *(*int32)(unsafe.Add(a, uint32(cf)))
	if hU == aj {
		aF = a8
		goto i
	}
	eG = eF + -1
	if eG == 0 {
		goto h
	}
	cf = cf + 4
	eF = eG
	goto ce
cb:
	ch = 1
	goto aL
i:
	ch = aF
	goto aL
cf:
	aF = 0
	goto i
h:
	eI = cd + 1
	if eI != cb {
		cd = eI
		goto cc
	}
	goto cf
cd:
	cg = j
cg:
	if cg == 0 {
		goto ch
	}
	eH = *(*int32)(unsafe.Add(a, uint32(cg)+128))
	if eH != aj {
		cg = eH
		goto cg
	}
	aF = a8
	goto i
ch:
	hV = m.G24
	if aj == hV {
		aF = a8
		goto i
	}
	goto h
bA:
	eR = m.G1
	Fn8736(m, eR+77667, 1672, eR+3760)
	a = m.M
	Fn8888(m, O, b+132, b+136, b+140)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(b)+132))
	eS = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < eS {
		goto aM
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = eT
	if eT != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	ck = *(*int32)(unsafe.Add(a, uint32(b)+136))
	eU = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < eU {
		goto aN
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = eV
	if eV != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
aN:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eW
	bb = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bb == eW {
		goto ac
	}
	eX = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eX {
		goto ac
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = eY
	if eY != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ac:
	eZ = *(*int32)(unsafe.Add(a, uint32(O)+92))
	bc = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = W
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e0
	if bc == e0 {
		goto ad
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < e1 {
		goto ad
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = e2
	if e2 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ad:
	if s == 0 {
		goto ae
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < e3 {
		goto ae
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = e4
	if e4 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ae:
	if t == 0 {
		g = p
		h = r
		i = l
		u = T
		goto c
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < e5 {
		g = p
		h = r
		i = l
		u = T
		goto c
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = e6
	if e6 != 0 {
		g = p
		h = r
		i = l
		u = T
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	e7 = e
	e8 = d
	goto as
}
func Fn9290(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b3, gj, b, b4, aT, b5, bh, b6, bi, b7, bj, b8, gk, gl, bk, b9 int32
	var bl, ca, bm, cb, aU, gm, gn, gp, gq, gr, cc, cd, bn, bo, gs, bp int32
	var bq, S, T, gt, gu, gv, gw, ce, cf, aV, gx, br, gy, ao, cg, ch int32
	var gz, gA, gB, ci, h, gC, gD, bs, bt, cj, ck, cl, cm, ap, cn, U int32
	var co, cp, aW, cq, cr, cs, ct, cu, cv, cw, gE, bu, gF, aq, cx, cy int32
	var gG, gH, gI, cz, i, gJ, cA, gK, cB, gL, gM, d, cC, cD, gN, cE int32
	var gO, cF, gP, gQ, e, g, cG, gR, bv, gS, ar, cH, cI, gT, gU, gV int32
	var cJ, j, gW, cK, gX, cL, gY, gZ, f, k, cM, cN, cO, g0, bw, g1 int32
	var as, cP, cQ, g2, g3, g4, cR, l, g5, cS, g6, cT, g7, g8, n, cU int32
	var at, cV, cW, g9, ha, bx, by, cX, cY, cZ, c0, V, c1, au, c2, c3 int32
	var v, c4, c5, c6, c7, y, c8, hb, bz, hc, av, c9, da, hd, he, hf int32
	var db, o, hg, dc, hh, dd, hi, hj, c, de, aX, df, dg, dh, hk, bA int32
	var hl, aw, di, dj, hm, hn, ho, dk, p, hp, dl, hq, dm, hr, hs, q int32
	var dn, do, ht, hu, bB, bC, dp, dq, dr, ds, dt, W, du, ax, ay, dv int32
	var dw, dx, dy, aY, dz, hv, bD, hw, az, dA, dB, hx, hy, hz, dC, r int32
	var hA, dD, hB, dE, hC, hD, s, dF, dG, hE, hF, bE, bF, dH, dI, dJ int32
	var dK, X, dL, dM, aA, dN, bG, dO, dP, dQ, dR, dS, z, dT, dU, hG int32
	var hH, bH, bI, dV, dW, dX, dY, dZ, Y, d0, A, bJ, hI, hJ, B, d1 int32
	var C, d2, d3, d4, d5, d6, d7, d8, d9, bK, ea, eb, ec, aB, ed, hK int32
	var bL, hL, aC, ee, ef, hM, hN, hO, eg, t, hP, eh, hQ, ei, hR, hS int32
	var u, ej, ek, el, hT, hU, bM, bN, em, en, eo, ep, aD, Z, eq, er int32
	var es, aa, et, eu, ev, ew, hV, hW, bO, bP, ex, ey, ez, eA, eB, eC int32
	var ab, D, hX, E, eD, aE, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN int32
	var eO, eP, aF, eQ, eR, eS, eT, eU, aG, hY, hZ, bQ, bR, eV, eW, eX int32
	var eY, eZ, ac, e0, aH, e1, e2, e3, e4, e5, e6, e7, e8, e9, bS, bT int32
	var bU, fa, fb, fc, bV, bW, fd, bX, bY, bZ, b0, b1, b2, fe, ff, fg int32
	var fh, fi, fj, aI, aJ, aK, aL, aM, aN, aO, fk, fl, fm, aP, fn, fo int32
	var fp, fq, fr, fs, ft, fu, fv, w, fw, fx, fy, fz, fA, fB, fC, fD int32
	var fE, fF, fG, ad, F, ae, af, ag, ah, ai, aj, ak, al, am, an, fH int32
	var fI, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, fJ, fK, G, H int32
	var I, J, K, L, N, O, P, Q, R, fL, fM, fN, fO, fP, fQ, fR int32
	var fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, x, f5, aQ int32
	var ba, f6, f7, bb, f8, f9, bc, ga, gb, aR, bd, h0, h1, h2, be, gc int32
	var gd, bf, ge, gf, bg, gg, gh, gi, aS int32
	var h3, h4 int64
	_, _ = gp, h2
	b3 = 0
	gj = m.G0
	b = gj - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	b4 = m.G1
	h3 = *(*int64)(unsafe.Add(a, uint32(b4)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b4)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h4
	if l3 == b3 {
		goto I
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aT < 0 {
		goto d
	}
	if aT == 0 {
		goto I
	}
	b5 = l1 + l2<<2
	switch l2 {
	case 0:
		goto aL
	case 1:
		goto J
	case 2:
		goto K
	case 3:
		goto aM
	default:
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	aU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aU + 109564
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aU + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aU + 27538
	gm = m.G15
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = m.Env.PyErr_Format(m, gn, aU+124398, b)
	a = m.M
e:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bf == 0 {
		goto i
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ge {
		goto i
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gf
	if gf != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
i:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bg == 0 {
		goto j
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gg {
		goto j
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gh
	if gh != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
j:
	gi = m.G1
	Fn9125(m, gi+108733, 1149, gi+2093)
	a = m.M
	aS = 0
f:
	m.G0 = b + 96
	return aS
d:
	be = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if be == 0 {
		goto e
	}
	gc = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gc {
		goto e
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gd
	if gd != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	bd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bd + 109564
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bd + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bd + 27538
	h0 = m.G15
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = m.Env.PyErr_Format(m, h1, bd+124398, b+32)
	a = m.M
	goto d
aO:
	aR = T + 2
	goto b
aP:
	aR = T + 3
	goto b
aQ:
	aR = l2 + bo
	goto b
g:
	cf = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(b)+64))
	gx = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[100])))
	br = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[101])))
	gy = *(*int32)(unsafe.Add(a, uint32(br)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, gx, br, gy)
	a = m.M
	if ao == 0 {
		goto aR
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cg {
		h = ao
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cg + 1
	h = ao
L:
	gC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gD = m.G12
	if gC == gD {
		goto aS
	}
	ap = h
	cn = b + 84
	U = 0
	co = -2147483648
aT:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U
	aW = Fn9118(m, ap, cn, co)
	a = m.M
	if U == cp {
		goto k
	}
	cq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cq {
		goto k
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cr
	if cr != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
k:
	cs = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cs {
		goto M
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ct
	if ct != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
M:
	if aW != 0 {
		goto aU
	}
	x = 1155
a:
	f5 = m.G1
	Fn9125(m, f5+108733, x, f5+2093)
	a = m.M
	aQ = 0
aV:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ba == 0 {
		goto l
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < f6 {
		goto l
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = f7
	if f7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
l:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bb == 0 {
		goto m
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < f8 {
		goto m
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = f9
	if f9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
m:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bc == 0 {
		aS = aQ
		goto f
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ga {
		aS = aQ
		goto f
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gb
	if gb != 0 {
		aS = aQ
		goto f
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	aS = aQ
	goto f
N:
	cc = 3
	cd = l2 & cc
	if cd == cc {
		bq = l2
		goto aW
	}
	bn = b + 64 + l2<<2
	bo = 0
aX:
	gs = *(*int32)(unsafe.Add(a, uint32(bn)))
	if gs == 0 {
		goto aQ
	}
	bp = bo + 1
	if cd^bp != 3 {
		bn = bn + 4
		bo = bp
		goto aX
	}
	bq = l2 + bp
aW:
	if uint32(l2) < 3 {
		goto g
	}
	S = b + 64 + bq<<2
	T = bq
aY:
	gt = *(*int32)(unsafe.Add(a, uint32(S)))
	if gt == 0 {
		aR = T
		goto b
	}
	gu = *(*int32)(unsafe.Add(a, uint32(S+4)))
	if gu != 0 {
		goto aZ
	}
	aR = T + 1
	goto b
aL:
	gq = m.G1
	gr = Fn9182(m, l3, b5, b+80, b+64, l2, aT, gq+109564)
	a = m.M
	if gr < 0 {
		goto d
	}
	goto N
I:
	if l2 != 3 {
		goto aN
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	b9 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < b9 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = b9 + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ca {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = ca + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cb {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cb + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bm
	goto g
J:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	b8 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < b8 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = b8 + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bj
	gk = m.G1
	gl = Fn9182(m, l3, b5, b+80, b+64, l2, aT, gk+109564)
	a = m.M
	if gl < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto N
K:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < b7 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = b7 + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bi
	goto J
aM:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < b6 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = b6 + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bh
	goto K
aZ:
	gv = *(*int32)(unsafe.Add(a, uint32(S+8)))
	if gv == 0 {
		goto aO
	}
	gw = *(*int32)(unsafe.Add(a, uint32(S+12)))
	if gw == 0 {
		goto aP
	}
	ce = T + 4
	if ce != 3 {
		S = S + 16
		T = ce
		goto aY
	}
	goto g
aR:
	ch = m.Env.PyErr_Occurred(m)
	a = m.M
	if ch == 0 {
		goto O
	}
	gz = m.G22
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = m.Env.PyErr_GivenExceptionMatches(m, ch, gA)
	a = m.M
	if gB != 0 {
		goto a6
	}
	x = 1155
	goto a
O:
	ci = Fn9128(m, br)
	a = m.M
	if ci != 0 {
		h = ci
		goto L
	}
	x = 1155
	goto a
a6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
aS:
	bs = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cj {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cj + 1
a7:
	ck = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ck {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = ck + 1
a8:
	cl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cl {
		goto P
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cm
	if cm != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
P:
	ap = bs
	cn = b + 80
	U = bt
	co = 1
	goto aT
aU:
	cu = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cu {
		goto Q
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = cv
	if cv != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
Q:
	cw = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[100])))
	bu = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[102])))
	gF = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, gE, bu, gF)
	a = m.M
	if aq == 0 {
		goto a9
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cx {
		i = aq
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cx + 1
	i = aq
R:
	gJ = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[103])))
	gK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(gK)+72))
	if cB == 0 {
		goto ba
	}
	gL = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, i, cA)
	a = m.M
	d = gL
bb:
	if d != 0 {
		goto bc
	}
	fu = i
	fv = 1157
bd:
	w = 0
	fw = w
	fx = fu
	fy = w
	fz = w
	fA = fv
	fB = w
	fC = w
	fD = w
	fE = w
	fF = w
be:
	fG = 0
	ad = fw
	F = fx
	ae = fG
	af = fy
	ag = fz
	ah = fA
	ai = fB
	aj = fC
	ak = fD
	al = fE
	am = fF
	an = fG
h:
	fH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fH {
		goto S
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fI
	if fI != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
S:
	if d == 0 {
		G = ad
		H = ae
		I = af
		J = ag
		K = ah
		L = ai
		N = aj
		O = ak
		P = al
		Q = am
		R = an
		goto n
	}
	aZ = ad
	a0 = ae
	a1 = af
	a2 = ag
	a3 = ah
	a4 = ai
	a5 = aj
	a6 = ak
	a7 = al
	a8 = am
	a9 = an
bf:
	fJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fJ {
		G = aZ
		H = a0
		I = a1
		J = a2
		K = a3
		L = a4
		N = a5
		O = a6
		P = a7
		Q = a8
		R = a9
		goto n
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fK
	if fK != 0 {
		G = aZ
		H = a0
		I = a1
		J = a2
		K = a3
		L = a4
		N = a5
		O = a6
		P = a7
		Q = a8
		R = a9
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	G = aZ
	H = a0
	I = a1
	J = a2
	K = a3
	L = a4
	N = a5
	O = a6
	P = a7
	Q = a8
	R = a9
n:
	if R == 0 {
		goto o
	}
	fL = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fL {
		goto o
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fM
	if fM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
o:
	if H == 0 {
		goto p
	}
	fN = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fN {
		goto p
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fO
	if fO != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
p:
	if Q == 0 {
		goto q
	}
	fP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fP {
		goto q
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fQ
	if fQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
q:
	if P == 0 {
		goto r
	}
	fR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fR {
		goto r
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fS
	if fS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
r:
	if G == 0 {
		goto s
	}
	fT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fT {
		goto s
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fU
	if fU != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
s:
	if O == 0 {
		goto t
	}
	fV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fV {
		goto t
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fW
	if fW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
t:
	if L == 0 {
		goto u
	}
	fX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fX {
		goto u
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fY
	if fY != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
u:
	if I == 0 {
		goto v
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fZ {
		goto v
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = f0
	if f0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
v:
	if N == 0 {
		goto w
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < f1 {
		goto w
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = f2
	if f2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
w:
	if J == 0 {
		x = K
		goto a
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < f3 {
		x = K
		goto a
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = f4
	if f4 != 0 {
		x = K
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	x = K
	goto a
T:
	fu = e
	fv = 1159
	goto bd
U:
	fw = fn
	fx = e
	fy = fo
	fz = fp
	fA = fq
	fB = fr
	fC = fs
	fD = ft
	fE = 0
	fF = f
	goto be
V:
	aP = 0
	fn = aP
	fo = aP
	fp = fl
	fq = fm
	fr = aP
	fs = aP
	ft = aP
	goto U
W:
	fl = 0
	fm = 1160
	goto V
c:
	fk = 0
	ad = aI
	F = e
	ae = v
	af = aJ
	ag = aK
	ah = aL
	ai = aM
	aj = aN
	ak = aO
	al = fk
	am = f
	an = fk
	goto h
X:
	aI = 0
	aJ = fe
	aK = ff
	aL = fg
	aM = fh
	aN = fi
	aO = fj
	goto c
x:
	fe = bY
	ff = bZ
	fg = b0
	fh = b1
	fi = b2
	fj = 0
	goto X
Y:
	bX = 0
	bY = bX
	bZ = y
	b0 = 1161
	b1 = bX
	b2 = bX
	goto x
y:
	fd = 0
	bY = fd
	bZ = bW
	b0 = 1162
	b1 = c
	b2 = fd
	goto x
Z:
	bV = 0
	aI = ay
	aJ = bV
	aK = aY
	aL = 1162
	aM = c
	aN = bV
	aO = bV
	goto c
aa:
	fc = 0
	aI = ay
	aJ = fa
	aK = fb
	aL = 1162
	aM = c
	aN = fc
	aO = fc
	goto c
z:
	bU = 0
	fe = bU
	ff = bS
	fg = bT
	fh = bU
	fi = bU
	fj = C
	goto X
ab:
	bS = 0
	bT = 1166
	goto z
A:
	x = 1157
	goto a
a9:
	cy = m.Env.PyErr_Occurred(m)
	a = m.M
	if cy == 0 {
		goto bg
	}
	gG = m.G22
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = m.Env.PyErr_GivenExceptionMatches(m, cy, gH)
	a = m.M
	if gI == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	cz = Fn9128(m, bu)
	a = m.M
	if cz == 0 {
		goto A
	}
	i = cz
	goto R
ba:
	gM = m.Env.PyObject_GetAttr(m, i, cA)
	a = m.M
	d = gM
	goto bb
bc:
	cC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cC {
		goto ac
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cD
	if cD != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ac:
	gN = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[104])))
	gO = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(gO)+72))
	if cF == 0 {
		goto bh
	}
	gP = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, aV, cE)
	a = m.M
	e = gP
bi:
	if e != 0 {
		goto bj
	}
	g = 0
	aZ = g
	a0 = g
	a1 = g
	a2 = g
	a3 = 1158
	a4 = g
	a5 = g
	a6 = g
	a7 = g
	a8 = g
	a9 = g
	goto bf
bh:
	gQ = m.Env.PyObject_GetAttr(m, aV, cE)
	a = m.M
	e = gQ
	goto bi
bj:
	cG = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[100])))
	bv = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[102])))
	gS = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, gR, bv, gS)
	a = m.M
	if ar == 0 {
		goto bk
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cH {
		j = ar
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cH + 1
	j = ar
ad:
	gW = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[105])))
	gX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(gX)+72))
	if cL == 0 {
		goto bl
	}
	gY = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, j, cK)
	a = m.M
	f = gY
bm:
	if f != 0 {
		goto bn
	}
	k = 0
	ad = k
	F = e
	ae = j
	af = k
	ag = k
	ah = 1159
	ai = k
	aj = k
	ak = k
	al = k
	am = k
	an = k
	goto h
bk:
	cI = m.Env.PyErr_Occurred(m)
	a = m.M
	if cI == 0 {
		goto bo
	}
	gT = m.G22
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = m.Env.PyErr_GivenExceptionMatches(m, cI, gU)
	a = m.M
	if gV == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bo:
	cJ = Fn9128(m, bv)
	a = m.M
	if cJ == 0 {
		goto T
	}
	j = cJ
	goto ad
bl:
	gZ = m.Env.PyObject_GetAttr(m, j, cK)
	a = m.M
	f = gZ
	goto bm
bn:
	cM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cM {
		goto ae
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cN
	if cN != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ae:
	cO = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[100])))
	bw = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[102])))
	g1 = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, g0, bw, g1)
	a = m.M
	if as == 0 {
		goto bp
	}
	cP = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cP {
		l = as
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cP + 1
	l = as
af:
	g5 = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[106])))
	g6 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(g6)+72))
	if cT == 0 {
		goto bq
	}
	g7 = m.T0[cT].(func(*base.Module, int32, int32) int32)(m, l, cS)
	a = m.M
	n = g7
br:
	cU = 1160
	if n != 0 {
		goto bs
	}
	at = 0
	fn = l
	fo = at
	fp = at
	fq = cU
	fr = at
	fs = at
	ft = at
	goto U
bp:
	cQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cQ == 0 {
		goto bt
	}
	g2 = m.G22
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_GivenExceptionMatches(m, cQ, g3)
	a = m.M
	if g4 == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bt:
	cR = Fn9128(m, bw)
	a = m.M
	if cR == 0 {
		goto W
	}
	l = cR
	goto af
bq:
	g8 = m.Env.PyObject_GetAttr(m, l, cS)
	a = m.M
	n = g8
	goto br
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
	g9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ha = m.G12
	if g9 == ha {
		goto bu
	}
	V = 0
	c1 = b + 84
	au = n
	c2 = -2147483648
bv:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V
	v = Fn9118(m, au, c1, c2)
	a = m.M
	if V == c3 {
		goto B
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c4 {
		goto B
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = c5
	if c5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
B:
	c6 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c6 {
		goto ah
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c7
	if c7 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ah:
	y = 0
	if v == y {
		fl = y
		fm = cU
		goto V
	}
	c8 = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[100])))
	bz = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[102])))
	hc = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, hb, bz, hc)
	a = m.M
	if av == 0 {
		goto bw
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < c9 {
		o = av
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = c9 + 1
	o = av
ai:
	hg = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[107])))
	hh = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(hh)+72))
	if dd == 0 {
		goto bx
	}
	hi = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, o, dc)
	a = m.M
	c = hi
by:
	de = 1161
	if c != 0 {
		goto bz
	}
	aX = 0
	aI = o
	aJ = aX
	aK = y
	aL = de
	aM = aX
	aN = aX
	aO = aX
	goto c
bu:
	bx = *(*int32)(unsafe.Add(a, uint32(n)+8))
	by = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cX {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cX + 1
bA:
	cY = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cY {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cY + 1
bB:
	cZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cZ {
		goto aj
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c0
	if c0 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aj:
	V = by
	c1 = b + 80
	au = bx
	c2 = 1
	goto bv
bw:
	da = m.Env.PyErr_Occurred(m)
	a = m.M
	if da == 0 {
		goto bC
	}
	hd = m.G22
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = m.Env.PyErr_GivenExceptionMatches(m, da, he)
	a = m.M
	if hf == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bC:
	db = Fn9128(m, bz)
	a = m.M
	if db == 0 {
		goto Y
	}
	o = db
	goto ai
bx:
	hj = m.Env.PyObject_GetAttr(m, o, dc)
	a = m.M
	c = hj
	goto by
bz:
	df = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < df {
		goto ak
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dg
	if dg != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ak:
	dh = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[100])))
	bA = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[102])))
	hl = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, hk, bA, hl)
	a = m.M
	if aw == 0 {
		goto bD
	}
	di = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < di {
		p = aw
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = di + 1
	p = aw
al:
	hp = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[108])))
	hq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(hq)+72))
	if dm == 0 {
		goto bE
	}
	hr = m.T0[dm].(func(*base.Module, int32, int32) int32)(m, p, dl)
	a = m.M
	q = hr
bF:
	if q != 0 {
		goto bG
	}
	bY = p
	bZ = y
	b0 = 1162
	b1 = c
	b2 = 0
	goto x
bD:
	dj = m.Env.PyErr_Occurred(m)
	a = m.M
	if dj == 0 {
		goto bH
	}
	hm = m.G22
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = m.Env.PyErr_GivenExceptionMatches(m, dj, hn)
	a = m.M
	if ho == 0 {
		bW = y
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bH:
	dk = Fn9128(m, bA)
	a = m.M
	if dk == 0 {
		bW = y
		goto y
	}
	p = dk
	goto al
bE:
	hs = m.Env.PyObject_GetAttr(m, p, dl)
	a = m.M
	q = hs
	goto bF
bG:
	dn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dn {
		goto am
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = do
	if do != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
am:
	ht = *(*int32)(unsafe.Add(a, uint32(q)+4))
	hu = m.G12
	if ht == hu {
		goto bI
	}
	dt = b + 84
	W = 0
	du = -2147483647
	ax = q
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W
	ay = Fn9118(m, ax, dt, du)
	a = m.M
	if W == 0 {
		goto C
	}
	dv = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dv {
		goto C
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dw
	if dw != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
C:
	dx = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dx {
		goto an
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dy
	if dy != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
an:
	aY = 0
	if ay == aY {
		bW = aY
		goto y
	}
	dz = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[100])))
	bD = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[102])))
	hw = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, hv, bD, hw)
	a = m.M
	if az == 0 {
		goto bK
	}
	dA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dA {
		r = az
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = dA + 1
	r = az
ao:
	hA = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[106])))
	hB = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(hB)+72))
	if dE == 0 {
		goto bL
	}
	hC = m.T0[dE].(func(*base.Module, int32, int32) int32)(m, r, dD)
	a = m.M
	s = hC
bM:
	if s == 0 {
		fa = r
		fb = aY
		goto aa
	}
	dF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dF {
		goto ap
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dG
	if dG != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ap:
	hE = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hF = m.G12
	if hE == hF {
		goto bN
	}
	X = 0
	dL = b + 84
	dM = -2147483648
	aA = s
bO:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	bG = Fn9118(m, aA, dL, dM)
	a = m.M
	if X == dN {
		goto D
	}
	dO = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dO {
		goto D
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dP
	if dP != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
D:
	dQ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dQ {
		goto aq
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dR
	if dR != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aq:
	dS = 0
	if bG != 0 {
		goto bP
	}
	fa = dS
	fb = 0
	goto aa
bI:
	bB = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < dp {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = dp + 1
bQ:
	dq = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < dq {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = dq + 1
bR:
	dr = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dr {
		goto ar
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ds
	if ds != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ar:
	dt = b + 80
	W = bC
	du = 2
	ax = bB
	goto bJ
bK:
	dB = m.Env.PyErr_Occurred(m)
	a = m.M
	if dB == 0 {
		goto bS
	}
	hx = m.G22
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = m.Env.PyErr_GivenExceptionMatches(m, dB, hy)
	a = m.M
	if hz == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bS:
	dC = Fn9128(m, bD)
	a = m.M
	if dC == 0 {
		goto Z
	}
	r = dC
	goto ao
bL:
	hD = m.Env.PyObject_GetAttr(m, r, dD)
	a = m.M
	s = hD
	goto bM
bN:
	bE = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dH {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = dH + 1
bT:
	dI = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dI {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dI + 1
bU:
	dJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dJ {
		goto as
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dK
	if dK != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
as:
	X = bF
	dL = b + 80
	dM = 1
	aA = bE
	goto bO
bP:
	z = m.Env.PyList_New(m, int32(2))
	a = m.M
	if z == 0 {
		dT = 0
		aI = ay
		aJ = dS
		aK = dT
		aL = 1162
		aM = c
		aN = bG
		aO = dT
		goto c
	}
	dU = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(dU)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(dU))) = ay
	hG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hH = m.G12
	if hG == hH {
		goto bV
	}
	dZ = b + 80 | 4
	Y = c
	d0 = -2147483647
	A = 0
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	bJ = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = hJ
	B = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[111])))
	if B == 0 {
		ea = z
		eb = Y
		ec = A
		goto bX
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d1 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = d1 + 1
bY:
	C = m.Env.PyObject_Vectorcall(m, Y, dZ, d0, B)
	a = m.M
	if A == 0 {
		goto E
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d2 {
		goto E
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d3
	if d3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
E:
	d4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d4 {
		goto at
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d5
	if d5 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
at:
	d6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d6 {
		goto au
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d7
	if d7 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
au:
	d8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < d8 {
		goto av
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = d9
	if d9 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
av:
	if C != 0 {
		goto bZ
	}
	bK = 0
	ea = bK
	eb = bK
	ec = bK
bX:
	aB = 0
	ad = aB
	F = e
	ae = v
	af = aB
	ag = ea
	ah = de
	ai = eb
	aj = aB
	ak = aB
	al = ec
	am = f
	an = aB
	goto h
bV:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < dV {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = dV + 1
b0:
	dW = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < dW {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = dW + 1
b1:
	dX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dX {
		goto aw
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dY
	if dY != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aw:
	dZ = b + 80
	Y = bH
	d0 = 2
	A = bI
	goto bW
bZ:
	ed = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[100])))
	bL = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[102])))
	hL = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, hK, bL, hL)
	a = m.M
	if aC == 0 {
		goto b2
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ee {
		t = aC
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = ee + 1
	t = aC
ax:
	hP = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[112])))
	hQ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(hQ)+72))
	if ei == 0 {
		goto b3
	}
	hR = m.T0[ei].(func(*base.Module, int32, int32) int32)(m, t, eh)
	a = m.M
	u = hR
b4:
	ej = 1166
	if u == 0 {
		bS = t
		bT = ej
		goto z
	}
	ek = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ek {
		goto ay
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = el
	if el != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ay:
	hT = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hU = m.G12
	if hT == hU {
		goto b5
	}
	aD = u
	Z = 0
	eq = b + 84
	er = -2147483648
b6:
	es = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	aa = Fn9118(m, aD, eq, er)
	a = m.M
	if Z == es {
		goto F
	}
	et = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < et {
		goto F
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eu
	if eu != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
F:
	ev = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ev {
		goto az
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ew
	if ew != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
az:
	if aa != 0 {
		goto b7
	}
	bS = 0
	bT = ej
	goto z
b2:
	ef = m.Env.PyErr_Occurred(m)
	a = m.M
	if ef == 0 {
		goto b8
	}
	hM = m.G22
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = m.Env.PyErr_GivenExceptionMatches(m, ef, hN)
	a = m.M
	if hO == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b8:
	eg = Fn9128(m, bL)
	a = m.M
	if eg == 0 {
		goto ab
	}
	t = eg
	goto ax
b3:
	hS = m.Env.PyObject_GetAttr(m, t, eh)
	a = m.M
	u = hS
	goto b4
b5:
	bM = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(u)+12))
	em = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < em {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = em + 1
b9:
	en = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < en {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = en + 1
ca:
	eo = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eo {
		goto aA
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ep
	if ep != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aA:
	aD = bM
	Z = bN
	eq = b + 80
	er = 1
	goto b6
b7:
	hV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hW = m.G12
	if hV == hW {
		goto cb
	}
	eB = b + 80 | 4
	eC = -2147483648
	ab = f
	D = 0
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	hX = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[113])))
	if E == 0 {
		eQ = v
		eR = aa
		eS = C
		eT = ab
		eU = D
		goto cd
	}
	eD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eD {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = eD + 1
ce:
	aE = m.Env.PyObject_Vectorcall(m, ab, eB, eC, E)
	a = m.M
	if D == 0 {
		goto G
	}
	eE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eE {
		goto G
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eF
	if eF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	eG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eG {
		goto aB
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eH
	if eH != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aB:
	eI = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eI {
		goto aC
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eJ
	if eJ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aC:
	eK = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eK {
		goto aD
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eL
	if eL != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aD:
	eM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eM {
		goto aE
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eN
	if eN != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aE:
	eO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eO {
		goto aF
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eP
	if eP != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aF:
	if aE != 0 {
		goto cf
	}
	aF = 0
	eQ = aF
	eR = aF
	eS = aF
	eT = aF
	eU = aF
cd:
	aG = 0
	ad = aG
	F = e
	ae = eQ
	af = aG
	ag = aG
	ah = 1159
	ai = eR
	aj = aG
	ak = eS
	al = aG
	am = eT
	an = eU
	goto h
cb:
	bO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ex {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = ex + 1
cg:
	ey = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ey {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = ey + 1
ch:
	ez = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ez {
		goto aG
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eA
	if eA != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aG:
	eB = b + 80
	eC = 1
	ab = bO
	D = bP
	goto cc
cf:
	hY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hZ = m.G12
	if hY == hZ {
		goto ci
	}
	eZ = b + 84
	ac = 0
	e0 = -2147483646
	aH = d
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	e1 = Fn9118(m, aH, eZ, e0)
	a = m.M
	if ac == 0 {
		goto H
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < e2 {
		goto H
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = e3
	if e3 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
H:
	e4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e4 {
		goto aH
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = e5
	if e5 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aH:
	e6 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < e6 {
		goto aI
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = e7
	if e7 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aI:
	e8 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < e8 {
		goto aJ
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = e9
	if e9 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aJ:
	if e1 != 0 {
		aQ = e1
		goto aV
	}
	goto A
ci:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eV = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < eV {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = eV + 1
ck:
	eW = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < eW {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = eW + 1
cl:
	eX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eX {
		goto aK
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eY
	if eY != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aK:
	eZ = b + 80
	ac = bR
	e0 = 3
	aH = bQ
	goto cj
}
func Fn9815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cm, fS, b, fT, bk, bl, cn, fU, fV, N, aU, fW, fX, fY, aV, co int32
	var n, cp, o, f, aW, fZ, f0, f1, cq, cr, f2, cs, bm, f3, f4, f5 int32
	var f6, ao, bn, ct, cu, f7, cv, f8, f9, ga, gb, gc, cw, gd, cx, ge int32
	var ap, cy, gf, cz, ae, cA, cB, cC, gg, bo, gh, aq, cD, cE, gi, gj int32
	var gk, cF, s, gl, cG, gm, cH, gn, gp, ar, cI, cJ, cK, cL, cM, gq int32
	var gr, gs, gt, gu, cN, aX, gv, gw, l, gx, gy, cO, cP, cQ, gz, bp int32
	var aY, cR, e, gA, gB, af, gC, as, bq, cS, br, cT, cU, cV, cW, at int32
	var cX, bs, bt, bu, gD, gE, bv, cY, cZ, gF, c0, gG, gH, au, c1, aZ int32
	var c2, gI, gJ, ag, gK, c3, av, bw, c4, bx, c5, c6, c7, c8, aw, c9 int32
	var by, bz, bA, gL, gM, bB, da, db, gN, dc, gO, gP, ax, dd, a0, ah int32
	var de, df, dg, gQ, bC, gR, ay, dh, di, gS, gT, gU, dj, t, gV, dk int32
	var gW, dl, gX, gY, az, dm, dn, do, dp, dq, gZ, g0, g1, g2, g3, dr int32
	var aA, g4, g5, c, g6, aB, g7, g8, bD, g9, ha, hb, hc, u, hd, he int32
	var hf, hg, hh, bE, ds, dt, du, dv, hi, aC, hj, hk, bF, hl, hm, hn int32
	var v, ho, hp, hq, hr, hs, bG, dw, dx, dy, ht, aD, dz, dA, dB, hu int32
	var hv, F, hw, dC, hx, dD, hy, hz, aE, dE, dF, dG, dH, dI, hA, bH int32
	var hB, aF, dJ, dK, hC, hD, hE, dL, w, hF, dM, hG, dN, hH, hI, aG int32
	var dO, dP, a1, a2, d, hJ, dQ, hK, dR, hL, bI, hM, aH, dS, dT, hN int32
	var hO, hP, hQ, hR, dU, x, hS, dV, hT, dW, hU, hV, O, hW, dX, dY int32
	var dZ, d0, d1, hX, d2, d3, hY, bJ, d4, hZ, h0, g, h1, d5, h2, d6 int32
	var h3, bK, bL, d7, j, h4, h5, h6, h7, d8, h8, a3, bM, d9, ea, eb int32
	var ec, aI, h9, ed, bN, bO, bP, ia, ib, bQ, ee, ic, id, ef, ie, bR int32
	var ig, aJ, eg, eh, ih, ii, ij, ik, il, ei, y, im, ej, in, ek, io int32
	var ip, P, iq, el, a4, a5, a6, em, en, bS, eo, ir, ep, eq, is, bT int32
	var er, it, iu, a7, iv, es, iw, et, ix, iy, iz, aK, iA, aL, eu, ev int32
	var iB, bU, iC, aM, ew, ex, iD, iE, iF, iG, iH, ey, z, iI, ez, iJ int32
	var eA, iK, iL, Q, iM, eB, eC, eD, eE, eF, iN, eG, eH, iO, bV, eI int32
	var iP, iQ, h, iR, eJ, iS, eK, iT, eL, eM, eN, k, iU, iV, iW, iX int32
	var eO, iY, a8, bW, eP, eQ, eR, eS, aN, iZ, eT, bX, bY, bZ, i0, i1 int32
	var b0, eU, i2, i3, eV, eW, i4, eX, eY, i5, i6, i7, i8, i9, b1, ja int32
	var jb, ai, eZ, jc, b2, R, e0, e1, e2, e3, e4, e5, b3, jd, je, aj int32
	var e6, jf, b4, S, e7, e8, a9, ba, bb, bc, b5, A, i, e9, b6, jg int32
	var jh, fa, fb, bd, T, b7, ak, b8, ji, jj, B, C, fc, jk, jl, jm int32
	var fd, jn, jo, jp, jq, jr, b9, ca, fe, ff, fg, fh, cb, fi, fj, aO int32
	var fk, js, jt, aP, fl, fm, fn, fo, aQ, fp, fq, fr, fs, ft, cc, cd int32
	var ce, aR, cf, fu, fv, U, V, W, X, cg, fw, fx, al, am, an, fy int32
	var ch, ci, fz, fA, be, fB, p, q, r, fC, fD, fE, fF, fG, fH, fI int32
	var fJ, cj, G, Y, Z, H, D, aa, ab, ac, I, ad, fK, ju, bf, ck int32
	var bg, cl, bh, bi, fL, J, E, K, L, fM, fN, fO, fP, bj, fQ, fR int32
	var aS, aT int32
	var jv int64
	_, _, _, _ = fY, f1, gu, g3
	cm = 0
	fS = m.G0
	b = fS - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cm
	fT = m.G1
	jv = *(*int64)(unsafe.Add(a, uint32(fT)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jv
	if l3 == cm {
		goto N
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bk < 0 {
		goto f
	}
	if bk == 0 {
		goto N
	}
	switch l2 {
	case 0:
		goto O
	case 1:
		goto aH
	default:
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aW + 69320
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aW + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aW + 124857
	fZ = m.G15
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = m.Env.PyErr_Format(m, f0, aW+124398, b+32)
	a = m.M
f:
	fA = m.G1
	Fn9626(m, fA+69287, 2031, fA+2429)
	a = m.M
	aS = b
	aT = 0
m:
	m.G0 = aS + 112
	return aT
g:
	if J == 0 {
		goto y
	}
	fM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fM {
		goto y
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fN
	if fN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
y:
	if L == 0 {
		goto z
	}
	fO = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fO {
		goto z
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fP
	if fP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
z:
	bj = *(*int32)(unsafe.Add(a, uint32(E)+92))
	if bj == 0 {
		aS = E
		aT = K
		goto m
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fQ {
		aS = E
		aT = K
		goto m
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fR
	if fR != 0 {
		aS = E
		aT = K
		goto m
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	aS = E
	aT = K
	goto m
P:
	if 1073741823 < ck {
		J = bf
		E = bg
		K = bh
		L = bi
		goto g
	}
	fL = ck + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = fL
	if fL != 0 {
		J = bf
		E = bg
		K = bh
		L = bi
		goto g
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
	J = bf
	E = bg
	K = bh
	L = bi
	goto g
c:
	Fn9598(m, Z)
	a = m.M
	Fn9598(m, Y)
	a = m.M
	Fn9598(m, ac)
	a = m.M
	Fn9598(m, ad)
	a = m.M
	fK = m.G1
	Fn9626(m, fK+69287, aa, fK+2429)
	a = m.M
	if D == 0 {
		J = G
		E = H
		K = ab
		L = I
		goto g
	}
	ju = *(*int32)(unsafe.Add(a, uint32(D)))
	bf = G
	ck = ju
	bg = H
	cl = D
	bh = 0
	bi = I
	goto P
Q:
	cj = 0
	G = cj
	Y = fD
	Z = fE
	H = fF
	D = cj
	aa = fG
	ab = fH
	ac = fI
	I = cj
	ad = fJ
	goto c
a:
	fC = 0
	fD = p
	fE = fC
	fF = b
	fG = q
	fH = o
	fI = r
	fJ = fC
	goto Q
n:
	fB = 0
	p = fB
	q = be
	r = fB
	goto a
aJ:
	f2 = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[115])))
	if f != cs {
		goto aK
	}
	ae = 1
h:
	cA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cA {
		goto R
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cB
	if cB != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	if ae == 0 {
		goto aL
	}
	cC = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[116])))
	bo = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[117])))
	gh = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, gg, bo, gh)
	a = m.M
	if aq == 0 {
		goto aM
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cD {
		s = aq
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cD + 1
	s = aq
S:
	gl = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[118])))
	gm = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(gm)+72))
	if cH == 0 {
		goto aN
	}
	gn = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, s, cG)
	a = m.M
	ar = gn
aO:
	if ar != 0 {
		goto aP
	}
	al = 0
	am = s
	an = 2037
i:
	fy = 0
	fD = al
	fE = am
	fF = b
	fG = an
	fH = o
	fI = fy
	fJ = fy
	goto Q
aQ:
	if N == 0 {
		goto f
	}
	cq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cq {
		goto f
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cr
	if cr != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto f
A:
	cp = 2036
	o = 0
	f = Fn9623(m, n, o, o)
	a = m.M
	if f != 0 {
		goto aJ
	}
	be = cp
	goto n
N:
	if l2 != 1 {
		goto aI
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	co = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < co {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = co + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aV
	n = aV
	goto A
O:
	fU = m.G1
	fV = Fn9730(m, l3, l1+l2<<2, b+96, b+92, l2, bk, fU+69320)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if fV < 0 {
		goto aQ
	}
	if l2 != 0 {
		n = N
		goto A
	}
	if N != 0 {
		n = N
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	aU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aU + 69320
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aU + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aU + 124857
	fW = m.G15
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = m.Env.PyErr_Format(m, fX, aU+124398, b+64)
	a = m.M
	goto f
aH:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	cn = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cn {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cn + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bl
	goto O
T:
	fz = 0
	p = fz
	q = 2037
	r = fz
	goto a
B:
	p = ch
	q = ci
	r = 0
	goto a
aK:
	bm = 0
	f3 = m.G5
	if f == f3 {
		ae = bm
		goto h
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	f5 = m.G27
	if f4 != f5 {
		goto aT
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if f6 != 1 {
		ae = bm
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bn = ao & 32
	ct = int32(uint32(ao)>>2) & 7
	if ct == 1 {
		goto aU
	}
	if ct != 2 {
		goto aV
	}
	if bn == 0 {
		goto aW
	}
	if ao&64 != 0 {
		goto aX
	}
	cu = 28
aY:
	f7 = int32(*(*uint16)(unsafe.Add(a, uint32(f+cu))))
	ap = f7
o:
	if ap != 52 {
		ae = bm
		goto h
	}
	ae = 1
	goto h
aT:
	cy = 0
	gf = m.Env.PyObject_RichCompare(m, f, cs, int32(2))
	a = m.M
	cz = Fn9753(m, gf)
	a = m.M
	if cz < cy {
		al = cy
		am = f
		an = cp
		goto i
	}
	ae = cz
	goto h
aV:
	if bn == 0 {
		goto aZ
	}
	if ao&64 != 0 {
		goto a0
	}
	cw = 28
a1:
	cx = f + cw
a2:
	ge = *(*int32)(unsafe.Add(a, uint32(cx)))
	ap = ge
	goto o
aW:
	gb = *(*int32)(unsafe.Add(a, uint32(f)+28))
	gc = int32(*(*uint16)(unsafe.Add(a, uint32(gb))))
	ap = gc
	goto o
aU:
	if bn == 0 {
		goto a3
	}
	if ao&64 != 0 {
		goto a4
	}
	cv = 28
a5:
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(f+cv))))
	ap = f8
	goto o
aX:
	cu = 20
	goto aY
a3:
	f9 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(f9))))
	ap = ga
	goto o
a4:
	cv = 20
	goto a5
aZ:
	gd = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cx = gd
	goto a2
a0:
	cw = 20
	goto a1
U:
	fx = 0
	p = fx
	q = 2039
	r = fx
	goto a
V:
	fw = 0
	p = fw
	q = 2041
	r = fw
	goto a
b:
	hJ = m.G5
	dQ = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if 1073741823 < dQ {
		goto a6
	}
	hK = m.G5
	*(*int32)(unsafe.Add(a, uint32(hK))) = dQ + 1
a6:
	dR = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[116])))
	bI = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[117])))
	hM = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, hL, bI, hM)
	a = m.M
	if aH == 0 {
		goto a7
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dS {
		x = aH
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = dS + 1
	x = aH
W:
	hS = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[119])))
	hT = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(hT)+72))
	if dW == 0 {
		goto a8
	}
	hU = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, x, dV)
	a = m.M
	O = hU
a9:
	hW = m.G5
	dX = 2046
	if O == 0 {
		a4 = hW
		a5 = x
		a6 = dX
		goto p
	}
	dY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dY {
		goto X
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dZ
	if dZ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
X:
	d0 = 0
	d1 = m.Env.PySequence_Contains(m, O, d)
	a = m.M
	hX = m.G5
	if d1 < d0 {
		a9 = hX
		ba = d0
		bb = O
		bc = dX
		goto q
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < d2 {
		goto Y
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = d3
	if d3 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Y:
	if d1 != 1 {
		goto ba
	}
	hY = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[120])))
	d4 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < d4 {
		g = bJ
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = d4 + 1
	hZ = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[120])))
	g = h0
bb:
	h1 = m.G5
	d5 = *(*int32)(unsafe.Add(a, uint32(h1)))
	if 1073741823 < d5 {
		goto Z
	}
	h2 = m.G5
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(h2))) = d6
	if d6 != 0 {
		goto Z
	}
	h3 = m.G5
	m.Env.X_Py_Dealloc(m, h3)
	a = m.M
Z:
	bK = 2048
	bL = 0
	d7 = m.Env.PyObject_Size(m, n)
	a = m.M
	if d7 == -1 {
		a4 = g
		a5 = bL
		a6 = bK
		goto p
	}
	j = m.Env.PyLong_FromSsize_t(m, d7)
	a = m.M
	if j == 0 {
		a4 = g
		a5 = bL
		a6 = bK
		goto p
	}
	h4 = m.G5
	if j != h4 {
		goto bc
	}
	h5 = m.G5
	h6 = m.G18
	if g == h5 {
		S = h6
		goto r
	}
bd:
	jf = m.Env.PyObject_RichCompare(m, j, g, int32(2))
	a = m.M
	b4 = jf
be:
	if b4 == 0 {
		a9 = g
		ba = bL
		bb = j
		bc = bK
		goto q
	}
	S = b4
r:
	e7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < e7 {
		A = g
		i = S
		goto d
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = e8
	if e8 != 0 {
		A = g
		i = S
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	A = g
	i = S
d:
	e9 = m.G18
	b6 = base.B2i32(i == e9)
	if i == e9 {
		bd = b6
		goto C
	}
	jg = m.G17
	if i == jg {
		bd = b6
		goto C
	}
	jh = m.G5
	if i == jh {
		bd = b6
		goto C
	}
	fa = 0
	fb = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if fb < fa {
		goto bf
	}
	bd = fb
C:
	T = A
	b7 = bd
	ak = i
aa:
	if b7 != 0 {
		goto bg
	}
	b8 = 0
	ji = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[121])))
	B = Fn9611(m, jj)
	a = m.M
	if B == b8 {
		aR = b8
		goto j
	}
	C = m.Env.PyDict_New(m)
	a = m.M
	if C != 0 {
		goto bh
	}
	cd = b8
	ce = 0
ab:
	G = T
	Y = cd
	Z = 0
	H = b
	D = d
	aa = 2062
	ab = o
	ac = B
	I = ak
	ad = ce
	goto c
s:
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	d = a2
	goto b
aL:
	cK = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+56))
	if cL == 0 {
		goto bi
	}
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	if cM != 0 {
		goto bj
	}
bi:
	gq = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = gq
	gr = m.G1
	gs = m.G15
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = m.Env.PyErr_Format(m, gt, gr+65605, b)
	a = m.M
	cN = 0
	p = cN
	q = 2038
	r = cN
	goto a
aM:
	cE = m.Env.PyErr_Occurred(m)
	a = m.M
	if cE == 0 {
		goto bk
	}
	gi = m.G22
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = m.Env.PyErr_GivenExceptionMatches(m, cE, gj)
	a = m.M
	if gk == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bk:
	cF = Fn9629(m, bo)
	a = m.M
	if cF == 0 {
		goto T
	}
	s = cF
	goto S
aN:
	gp = m.Env.PyObject_GetAttr(m, s, cG)
	a = m.M
	ar = gp
	goto aO
aP:
	cI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cI {
		d = ar
		goto b
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cJ
	if cJ == 0 {
		a1 = s
		a2 = ar
		goto s
	}
	d = ar
	goto b
bj:
	aX = 2038
	gv = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[122])))
	l = m.T0[cM].(func(*base.Module, int32, int32) int32)(m, n, gw)
	a = m.M
	if l == 0 {
		be = aX
		goto n
	}
	gx = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gy = m.G26
	if gx != gy {
		goto bl
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l)))
	if cO <= 1073741823 {
		goto bm
	}
	e = l
D:
	gA = m.G5
	gB = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[123])))
	if e == gA {
		goto ac
	}
	gC = m.G5
	if af == gC {
		goto ac
	}
	if af == e {
		goto t
	}
	as = *(*int32)(unsafe.Add(a, uint32(af)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if as != bq {
		goto bn
	}
	at = int32(uint32(as) >> 3)
bo:
	if at == 0 {
		goto t
	}
	if at == 1 {
		goto bp
	}
	cX = at<<2 + 8
	bs = af + cX
	bt = at
	bu = e + cX
bq:
	gD = *(*int32)(unsafe.Add(a, uint32(bs)))
	gE = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = gD - gE
	if uint32(bt) < 2 {
		au = bv
		goto ad
	}
	cY = -4
	if bv == 0 {
		bs = bs + cY
		bt = bt + -1
		bu = bu + cY
		goto bq
	}
	au = bv
ad:
	if au == 0 {
		goto t
	}
	if as&2 != 0 {
		goto br
	}
	c1 = au
bs:
	aZ = c1
E:
	c2 = base.B2i32(aZ < 1)
bt:
	if c2 != 0 {
		goto t
	}
	ah = 0
k:
	de = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < de {
		goto ae
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = df
	if df != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ae:
	if ah == 0 {
		goto bu
	}
	dg = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[116])))
	bC = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[117])))
	gR = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, gQ, bC, gR)
	a = m.M
	if ay == 0 {
		goto bv
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dh {
		t = ay
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = dh + 1
	t = ay
af:
	gV = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[119])))
	gW = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(gW)+72))
	if dl == 0 {
		goto bw
	}
	gX = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, t, dk)
	a = m.M
	az = gX
bx:
	if az != 0 {
		goto by
	}
	al = 0
	am = t
	an = 2039
	goto i
ag:
	if 1073741823 < bp {
		e = aY
		goto D
	}
	cR = bp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cR
	if cR != 0 {
		e = aY
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = aY
	goto D
bl:
	cQ = m.Env.PyNumber_Long(m, l)
	a = m.M
	if cQ == 0 {
		ch = l
		ci = aX
		goto B
	}
	gz = *(*int32)(unsafe.Add(a, uint32(l)))
	bp = gz
	aY = cQ
	goto ag
bm:
	cP = cO + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = cP
	bp = cP
	aY = l
	goto ag
t:
	gI = m.G5
	gJ = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[124])))
	if e == gI {
		goto ah
	}
	gK = m.G5
	if ag == gK {
		goto ah
	}
	c3 = 1
	if e == ag {
		ah = c3
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if av != bw {
		goto bz
	}
	aw = int32(uint32(av) >> 3)
bA:
	if aw == 0 {
		ah = c3
		goto k
	}
	if aw == 1 {
		goto bB
	}
	c9 = aw<<2 + 8
	by = e + c9
	bz = aw
	bA = ag + c9
bC:
	gL = *(*int32)(unsafe.Add(a, uint32(by)))
	gM = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = gL - gM
	if uint32(bz) < 2 {
		ax = bB
		goto ai
	}
	da = -4
	if bB == 0 {
		by = by + da
		bz = bz + -1
		bA = bA + da
		goto bC
	}
	ax = bB
ai:
	if ax != 0 {
		goto bD
	}
	ah = 1
	goto k
bp:
	gG = *(*int32)(unsafe.Add(a, uint32(af)+12))
	gH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	au = gG - gH
	goto ad
ac:
	cZ = 0
	gF = m.Env.PyObject_RichCompare(m, af, e, int32(1))
	a = m.M
	c0 = Fn9753(m, gF)
	a = m.M
	if cZ <= c0 {
		c2 = c0
		goto bt
	}
	al = cZ
	am = e
	an = aX
	goto i
bn:
	cS = 3
	br = as & cS
	cT = bq & cS
	if !(uint32(br) <= uint32(cT)) {
		aZ = -1
		goto E
	}
	if !(uint32(cT) <= uint32(br)) {
		aZ = 1
		goto E
	}
	cU = 3
	cV = int32(uint32(as) >> (uint(cU) % 32))
	cW = (cV - int32(uint32(bq)>>(uint(cU)%32))) * (1 - br)
	if cW != 0 {
		aZ = cW
		goto E
	}
	at = cV
	goto bo
br:
	c1 = 0 - au
	goto bs
u:
	ah = base.B2i32(a0 < 1)
	goto k
bB:
	gO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	gP = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ax = gO - gP
	goto ai
ah:
	db = 0
	gN = m.Env.PyObject_RichCompare(m, e, ag, int32(1))
	a = m.M
	dc = Fn9753(m, gN)
	a = m.M
	if dc < db {
		al = db
		am = e
		an = aX
		goto i
	}
	ah = dc
	goto k
bz:
	c4 = 3
	bx = av & c4
	c5 = bw & c4
	if !(uint32(bx) <= uint32(c5)) {
		a0 = -1
		goto u
	}
	if !(uint32(c5) <= uint32(bx)) {
		a0 = 1
		goto u
	}
	c6 = 3
	c7 = int32(uint32(av) >> (uint(c6) % 32))
	c8 = (c7 - int32(uint32(bw)>>(uint(c6)%32))) * (1 - bx)
	if c8 != 0 {
		a0 = c8
		goto u
	}
	aw = c7
	goto bA
bD:
	if av&2 != 0 {
		goto bE
	}
	dd = ax
bF:
	a0 = dd
	goto u
bE:
	dd = 0 - ax
	goto bF
bu:
	do = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(do)+56))
	if dp == 0 {
		goto bG
	}
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	if dq != 0 {
		goto bH
	}
bG:
	gZ = *(*int32)(unsafe.Add(a, uint32(do)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gZ
	g0 = m.G1
	g1 = m.G15
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = m.Env.PyErr_Format(m, g2, g0+65605, b+16)
	a = m.M
	dr = 0
	p = dr
	q = 2040
	r = dr
	goto a
bv:
	di = m.Env.PyErr_Occurred(m)
	a = m.M
	if di == 0 {
		goto bI
	}
	gS = m.G22
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_GivenExceptionMatches(m, di, gT)
	a = m.M
	if gU == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	dj = Fn9629(m, bC)
	a = m.M
	if dj == 0 {
		goto U
	}
	t = dj
	goto af
bw:
	gY = m.Env.PyObject_GetAttr(m, t, dk)
	a = m.M
	az = gY
	goto bx
by:
	dm = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dm {
		d = az
		goto b
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dn
	if dn == 0 {
		a1 = t
		a2 = az
		goto s
	}
	d = az
	goto b
bH:
	aA = 2040
	g4 = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[122])))
	c = m.T0[dq].(func(*base.Module, int32, int32) int32)(m, n, g5)
	a = m.M
	if c == 0 {
		be = aA
		goto n
	}
	g6 = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[125])))
	g7 = m.G5
	if aB != g7 {
		goto bJ
	}
	g8 = m.G5
	if c != g8 {
		goto v
	}
F:
	dG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dG {
		goto G
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dH
	if dH != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	dI = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[116])))
	bH = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[117])))
	hB = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, hA, bH, hB)
	a = m.M
	if aF == 0 {
		goto bK
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dJ {
		w = aF
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dJ + 1
	w = aF
aj:
	hF = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[126])))
	hG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(hG)+72))
	if dN == 0 {
		goto bL
	}
	hH = m.T0[dN].(func(*base.Module, int32, int32) int32)(m, w, dM)
	a = m.M
	aG = hH
bM:
	if aG != 0 {
		goto bN
	}
	p = w
	q = 2041
	r = 0
	goto a
ak:
	if dv != 0 {
		goto F
	}
	hi = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[127])))
	hj = m.G5
	if aC != hj {
		goto bO
	}
	hk = m.G5
	if c != hk {
		goto w
	}
	aD = 1
x:
	dz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dz {
		goto al
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dA
	if dA != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
al:
	if aD != 0 {
		goto G
	}
	dB = 2043
	hu = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[117])))
	F = Fn9611(m, hv)
	a = m.M
	if F == 0 {
		be = dB
		goto n
	}
	hw = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[128])))
	hx = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(hx)+72))
	if dD == 0 {
		goto bP
	}
	hy = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, F, dC)
	a = m.M
	aE = hy
bQ:
	if aE != 0 {
		goto bR
	}
	al = 0
	am = F
	an = dB
	goto i
v:
	u = m.Env.PyObject_RichCompare(m, c, aB, int32(2))
	a = m.M
	if u == 0 {
		ch = c
		ci = aA
		goto B
	}
	hd = m.G18
	if u == hd {
		goto am
	}
	he = m.G17
	if u == he {
		goto am
	}
	hf = m.G5
	if u != hf {
		goto bS
	}
am:
	hg = m.G18
	bE = base.B2i32(u == hg)
bT:
	ds = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ds {
		goto an
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dt
	if dt != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
an:
	du = 0
	if bE < du {
		p = c
		q = aA
		r = du
		goto a
	}
	dv = bE
	goto ak
bJ:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g9 = m.G10
	if bD == g9 {
		goto v
	}
	ha = m.G26
	if bD != ha {
		goto bU
	}
	if c == aB {
		goto F
	}
	goto v
bU:
	hb = m.G27
	if bD != hb {
		goto v
	}
	if c == aB {
		goto F
	}
	hc = m.Env.PyUnicode_Equal(m, c, aB)
	a = m.M
	dv = base.B2i32(hc != 0)
	goto ak
bS:
	hh = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	bE = hh
	goto bT
bV:
	ht = m.Env.PyUnicode_Equal(m, c, aC)
	a = m.M
	aD = base.B2i32(ht != 0)
	goto x
w:
	v = m.Env.PyObject_RichCompare(m, c, aC, int32(2))
	a = m.M
	if v == 0 {
		ch = c
		ci = aA
		goto B
	}
	ho = m.G18
	if v == ho {
		goto ao
	}
	hp = m.G17
	if v == hp {
		goto ao
	}
	hq = m.G5
	if v != hq {
		goto bW
	}
ao:
	hr = m.G18
	bG = base.B2i32(v == hr)
bX:
	dw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dw {
		goto ap
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dx
	if dx != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ap:
	dy = 0
	if bG < dy {
		p = c
		q = aA
		r = dy
		goto a
	}
	aD = bG
	goto x
bO:
	bF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hl = m.G10
	if bF == hl {
		goto w
	}
	hm = m.G26
	if bF != hm {
		goto bY
	}
	if c != aC {
		goto w
	}
	aD = 1
	goto x
bY:
	hn = m.G27
	if bF != hn {
		goto w
	}
	if c != aC {
		goto bV
	}
	aD = 1
	goto x
bW:
	hs = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	bG = hs
	goto bX
bP:
	hz = m.Env.PyObject_GetAttr(m, F, dC)
	a = m.M
	aE = hz
	goto bQ
bR:
	dE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dE {
		d = aE
		goto b
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dF
	if dF != 0 {
		d = aE
		goto b
	}
	a1 = F
	a2 = aE
	goto s
bK:
	dK = m.Env.PyErr_Occurred(m)
	a = m.M
	if dK == 0 {
		goto bZ
	}
	hC = m.G22
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = m.Env.PyErr_GivenExceptionMatches(m, dK, hD)
	a = m.M
	if hE == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bZ:
	dL = Fn9629(m, bH)
	a = m.M
	if dL == 0 {
		goto V
	}
	w = dL
	goto aj
bL:
	hI = m.Env.PyObject_GetAttr(m, w, dM)
	a = m.M
	aG = hI
	goto bM
bN:
	dO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dO {
		d = aG
		goto b
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dP
	if dP != 0 {
		d = aG
		goto b
	}
	a1 = w
	a2 = aG
	goto s
e:
	cg = 0
	G = U
	Y = V
	Z = cg
	H = b
	D = d
	aa = W
	ab = o
	ac = X
	I = cg
	ad = cg
	goto c
aq:
	fv = 0
	U = fu
	V = fv
	W = 2046
	X = fv
	goto e
a7:
	dT = m.Env.PyErr_Occurred(m)
	a = m.M
	if dT == 0 {
		goto b0
	}
	hN = m.G22
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = m.G5
	hQ = m.Env.PyErr_GivenExceptionMatches(m, dT, hO)
	a = m.M
	if hQ == 0 {
		fu = hP
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b0:
	hR = m.G5
	dU = Fn9629(m, bI)
	a = m.M
	if dU == 0 {
		fu = hR
		goto aq
	}
	x = dU
	goto W
a8:
	hV = m.Env.PyObject_GetAttr(m, x, dV)
	a = m.M
	O = hV
	goto a9
j:
	cf = 0
	G = T
	Y = aR
	Z = cf
	H = b
	D = d
	aa = 2059
	ab = o
	ac = cf
	I = ak
	ad = cf
	goto c
bf:
	cc = 0
	G = A
	Y = fa
	Z = cc
	H = b
	D = d
	aa = 2058
	ab = o
	ac = cc
	I = i
	ad = cc
	goto c
q:
	b5 = 0
	G = a9
	Y = ba
	Z = bb
	H = b
	D = d
	aa = bc
	ab = o
	ac = b5
	I = b5
	ad = b5
	goto c
H:
	e6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < e6 {
		S = aj
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = e6 + 1
	S = aj
	goto r
I:
	je = m.G17
	aj = je
	goto H
J:
	jd = m.G18
	if b3 == 0 {
		aj = jd
		goto H
	}
	goto I
ar:
	e5 = 0
	U = e4
	V = e5
	W = 2049
	X = e5
	goto e
as:
	e3 = 0
	U = e2
	V = e3
	W = 2052
	X = e3
	goto e
at:
	U = h
	V = 0
	W = eL
	X = eM
	goto e
l:
	e0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e0 {
		A = h
		i = R
		goto d
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e1
	if e1 != 0 {
		A = h
		i = R
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	A = h
	i = R
	goto d
au:
	if b2 == 0 {
		U = h
		V = k
		W = eL
		X = eM
		goto e
	}
	R = b2
	goto l
av:
	jc = m.Env.PyObject_RichCompare(m, k, h, int32(2))
	a = m.M
	b2 = jc
	goto au
K:
	eZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eZ {
		R = ai
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = eZ + 1
	R = ai
	goto l
L:
	jb = m.G17
	ai = jb
	goto K
M:
	ja = m.G18
	if b1 == 0 {
		ai = ja
		goto K
	}
	goto L
b1:
	i8 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	i9 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b1 = i8 - i9
	goto M
b2:
	i6 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	i7 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b3 = i6 - i7
	goto J
b3:
	em = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < em {
		goto aw
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = en
	if en != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aw:
	bS = 0
	eo = Fn9816(m, d, P)
	a = m.M
	ir = m.G5
	if eo < bS {
		a9 = ir
		ba = bS
		bb = P
		bc = el
		goto q
	}
	ep = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ep {
		goto ax
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eq
	if eq != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ax:
	if eo == 0 {
		goto b4
	}
	is = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[129])))
	er = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < er {
		a7 = bT
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = er + 1
	it = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[129])))
	a7 = iu
b5:
	iv = m.G5
	es = *(*int32)(unsafe.Add(a, uint32(iv)))
	if 1073741823 < es {
		goto ay
	}
	iw = m.G5
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(iw))) = et
	if et != 0 {
		goto ay
	}
	ix = m.G5
	m.Env.X_Py_Dealloc(m, ix)
	a = m.M
ay:
	iy = m.Env.PyObject_Size(m, n)
	a = m.M
	iz = m.G18
	aK = 0
	switch iy + 1 {
	case 0:
		G = a7
		Y = aK
		Z = aK
		H = b
		D = d
		aa = 2051
		ab = o
		ac = aK
		I = aK
		ad = aK
		goto c
	default:
	case 14, 17, 20:
		aL = iz
		goto b6
	}
	iA = m.G17
	aL = iA
b6:
	eu = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eu {
		A = a7
		i = aL
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = eu + 1
	A = a7
	i = aL
	goto d
p:
	U = a4
	V = a5
	W = a6
	X = 0
	goto e
ba:
	ef = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[116])))
	bR = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[117])))
	ig = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, ie, bR, ig)
	a = m.M
	if aJ == 0 {
		goto b7
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eg {
		y = aJ
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eg + 1
	y = aJ
az:
	im = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[118])))
	in = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(in)+72))
	if ek == 0 {
		goto b8
	}
	io = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, y, ej)
	a = m.M
	P = io
b9:
	iq = m.G5
	el = 2049
	if P != 0 {
		goto b3
	}
	a4 = iq
	a5 = y
	a6 = el
	goto p
bc:
	h7 = m.G18
	if j == g {
		S = h7
		goto r
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h8 = m.G26
	if d8 != h8 {
		goto ca
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if a3 != bM {
		goto cb
	}
	aI = int32(uint32(a3) >> 3)
cc:
	h9 = m.G18
	if aI == 0 {
		aj = h9
		goto H
	}
	if aI == 1 {
		goto b2
	}
	ed = aI<<2 + 8
	bN = aI
	bO = j + ed
	bP = g + ed
cd:
	ia = *(*int32)(unsafe.Add(a, uint32(bO)))
	ib = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = ia - ib
	if uint32(bN) < 2 {
		b3 = bQ
		goto J
	}
	ee = -4
	if bQ == 0 {
		bN = bN + -1
		bO = bO + ee
		bP = bP + ee
		goto cd
	}
	b3 = bQ
	goto J
ca:
	ic = m.G10
	if d8 != ic {
		goto bd
	}
	id = Fn9779(m, j, g)
	a = m.M
	b4 = id
	goto be
cb:
	d9 = 3
	ea = a3 & d9
	if ea != bM&d9 {
		goto I
	}
	eb = 3
	ec = int32(uint32(a3) >> (uint(eb) % 32))
	if base.B2i32(ec-int32(uint32(bM)>>(uint(eb)%32)) != 0)&base.B2i32(ea != 1) != 0 {
		goto I
	}
	aI = ec
	goto cc
b7:
	eh = m.Env.PyErr_Occurred(m)
	a = m.M
	if eh == 0 {
		goto ce
	}
	ih = m.G22
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	ij = m.G5
	ik = m.Env.PyErr_GivenExceptionMatches(m, eh, ii)
	a = m.M
	if ik == 0 {
		e4 = ij
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ce:
	il = m.G5
	ei = Fn9629(m, bR)
	a = m.M
	if ei == 0 {
		e4 = il
		goto ar
	}
	y = ei
	goto az
b8:
	ip = m.Env.PyObject_GetAttr(m, y, ej)
	a = m.M
	P = ip
	goto b9
b4:
	ev = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[116])))
	bU = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[117])))
	iC = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	aM = m.Env.X_PyDict_GetItem_KnownHash(m, iB, bU, iC)
	a = m.M
	if aM == 0 {
		goto cf
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ew {
		z = aM
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = ew + 1
	z = aM
aA:
	iI = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[126])))
	iJ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(iJ)+72))
	if eA == 0 {
		goto cg
	}
	iK = m.T0[eA].(func(*base.Module, int32, int32) int32)(m, z, ez)
	a = m.M
	Q = iK
ch:
	iM = m.G5
	eB = 2052
	if Q == 0 {
		a9 = iM
		ba = bS
		bb = z
		bc = eB
		goto q
	}
	eC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eC {
		goto aB
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eD
	if eD != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aB:
	eE = 0
	eF = Fn9816(m, d, Q)
	a = m.M
	iN = m.G5
	if eE <= eF {
		goto ci
	}
	U = iN
	V = Q
	W = eB
	X = eE
	goto e
cf:
	ex = m.Env.PyErr_Occurred(m)
	a = m.M
	if ex == 0 {
		goto cj
	}
	iD = m.G22
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	iF = m.G5
	iG = m.Env.PyErr_GivenExceptionMatches(m, ex, iE)
	a = m.M
	if iG == 0 {
		e2 = iF
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cj:
	iH = m.G5
	ey = Fn9629(m, bU)
	a = m.M
	if ey == 0 {
		e2 = iH
		goto as
	}
	z = ey
	goto aA
cg:
	iL = m.Env.PyObject_GetAttr(m, z, ez)
	a = m.M
	Q = iL
	goto ch
ci:
	eG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eG {
		goto aC
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eH
	if eH != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aC:
	if eF == 0 {
		goto ck
	}
	iO = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[130])))
	eI = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < eI {
		h = bV
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = eI + 1
	iP = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[130])))
	h = iQ
cl:
	iR = m.G5
	eJ = *(*int32)(unsafe.Add(a, uint32(iR)))
	if 1073741823 < eJ {
		goto aD
	}
	iS = m.G5
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(iS))) = eK
	if eK != 0 {
		goto aD
	}
	iT = m.G5
	m.Env.X_Py_Dealloc(m, iT)
	a = m.M
aD:
	eL = 2054
	eM = 0
	eN = m.Env.PyObject_Size(m, n)
	a = m.M
	if eN == -1 {
		goto at
	}
	k = m.Env.PyLong_FromSsize_t(m, eN)
	a = m.M
	if k == 0 {
		goto at
	}
	iU = m.G5
	if k != iU {
		goto cm
	}
	iV = m.G5
	iW = m.G18
	if h == iV {
		R = iW
		goto l
	}
	goto av
ck:
	eV = m.G18
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	i4 = m.G5
	if 1073741823 < eW {
		T = i4
		b7 = 1
		ak = eV
		goto aa
	}
	eX = 1
	eY = m.G18
	*(*int32)(unsafe.Add(a, uint32(eY))) = eW + eX
	i5 = m.G5
	T = i5
	b7 = eX
	ak = eY
	goto aa
cm:
	iX = m.G18
	if k == h {
		R = iX
		goto l
	}
	eO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	iY = m.G26
	if eO != iY {
		goto cn
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if a8 != bW {
		goto co
	}
	aN = int32(uint32(a8) >> 3)
cp:
	iZ = m.G18
	if aN == 0 {
		ai = iZ
		goto K
	}
	if aN == 1 {
		goto b1
	}
	eT = aN<<2 + 8
	bX = aN
	bY = k + eT
	bZ = h + eT
cq:
	i0 = *(*int32)(unsafe.Add(a, uint32(bY)))
	i1 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = i0 - i1
	if uint32(bX) < 2 {
		b1 = b0
		goto M
	}
	eU = -4
	if b0 == 0 {
		bX = bX + -1
		bY = bY + eU
		bZ = bZ + eU
		goto cq
	}
	b1 = b0
	goto M
cn:
	i2 = m.G10
	if eO != i2 {
		goto av
	}
	i3 = Fn9779(m, k, h)
	a = m.M
	b2 = i3
	goto au
co:
	eP = 3
	eQ = a8 & eP
	if eQ != bW&eP {
		goto L
	}
	eR = 3
	eS = int32(uint32(a8) >> (uint(eR) % 32))
	if base.B2i32(eS-int32(uint32(bW)>>(uint(eR)%32)) != 0)&base.B2i32(eQ != 1) != 0 {
		goto L
	}
	aN = eS
	goto cp
bg:
	fs = *(*int32)(unsafe.Add(a, uint32(d)))
	if fs <= 1073741823 {
		goto cr
	}
	J = T
	E = b
	K = d
	L = ak
	goto g
bh:
	fc = 0
	jk = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[131])))
	jm = m.Env.PyDict_SetItem(m, C, jl, d)
	a = m.M
	if jm < fc {
		cd = fc
		ce = C
		goto ab
	}
	fd = 0
	jn = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[132])))
	jp = m.Env.PyDict_SetItem(m, C, jo, T)
	a = m.M
	if jp < fd {
		cd = fd
		ce = C
		goto ab
	}
	jq = *(*int32)(unsafe.Add(a, uint32(B)+4))
	jr = m.G12
	if jq == jr {
		goto cs
	}
	cb = 0
	fi = b + 96 | 4
	fj = -2147483645
	aO = B
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cb
	fk = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = js
	jt = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = jt
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	aP = Fn9612(m, aO, fi, fj)
	a = m.M
	Fn9598(m, cb)
	a = m.M
	fl = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fl {
		goto aE
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fm
	if fm != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aE:
	fn = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fn {
		goto aF
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fo
	if fo != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aF:
	aQ = 0
	if aP == aQ {
		aR = aQ
		goto j
	}
	fp = 0
	Fn9667(m, aP, fp, fp)
	a = m.M
	fq = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fq {
		aR = aQ
		goto j
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fr
	if fr != 0 {
		aR = aQ
		goto j
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	aR = aQ
	goto j
cs:
	b9 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(B)+12))
	fe = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < fe {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = fe + 1
cu:
	ff = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < ff {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = ff + 1
cv:
	fg = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fg {
		goto aG
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fh
	if fh != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aG:
	cb = ca
	fi = b + 96
	fj = 4
	aO = b9
	goto ct
cr:
	ft = fs + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ft
	bf = T
	ck = ft
	bg = b
	cl = d
	bh = d
	bi = ak
	goto P
}
func Fn10838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ck, fw, b, fx, bk, bl, cl, fy, fz, C, aH, fA, fB, fC, aI, cm int32
	var c, D, cn, co, fD, bm, fE, ae, cp, aJ, fF, fG, fH, cq, cr, cs int32
	var fI, fJ, fK, ct, bn, cu, af, cv, cw, cx, cy, cz, fL, bo, fM, ag int32
	var cA, cB, fN, fO, fP, cC, bp, cD, cE, fQ, bq, fR, ah, cF, cG, fS int32
	var fT, fU, cH, br, w, fV, fW, aK, aL, cI, cJ, cK, cL, cM, ai, S int32
	var cN, fX, fY, t, cO, cP, cQ, cR, cS, fZ, cT, f0, bs, f1, aj, cU int32
	var cV, f2, f3, f4, cW, bt, f5, f6, cX, bu, f7, f8, bv, cY, cZ, f9 int32
	var c0, c1, f, c2, c3, ga, bw, gb, ak, c4, c5, gc, gd, ge, c6, gf int32
	var bx, gg, E, gh, c7, gi, c8, gj, gk, q, gl, c9, da, db, dc, gm int32
	var gn, aM, aN, dd, de, df, dg, dh, al, T, di, d, dj, dk, dl, dm int32
	var dn, gp, aO, aP, aQ, do, dp, gq, aR, gr, gs, x, gt, gu, dq, gv int32
	var dr, gw, gx, r, gy, ds, dt, gz, gA, aS, aT, du, dv, dw, dx, by int32
	var dy, am, dz, dA, U, dB, dC, bz, gB, dD, dE, bA, dF, dG, gC, dH int32
	var dI, gD, gE, e, dJ, dK, aU, gF, an, gG, dL, gH, gI, gJ, dM, gK int32
	var gL, dN, gM, dO, dP, dQ, dR, F, dS, dT, gN, dU, gO, gP, bB, bC int32
	var dV, dW, gQ, aV, aW, ao, bD, bE, gR, G, bF, bG, dX, dY, ap, aX int32
	var dZ, d0, aY, gS, gT, V, o, gU, gV, bH, d1, W, gW, gX, d2, d3 int32
	var bI, bJ, bK, d4, bL, d5, bM, bN, aq, d6, bO, bP, ar, aZ, H, I int32
	var y, gY, J, d7, d8, n, d9, ea, gZ, g0, eb, bQ, X, g1, g2, ec int32
	var ed, ee, ef, eg, eh, bR, as, a0, g3, g4, Y, ei, Z, g5, g6, bS int32
	var bT, a1, g7, g8, g9, ha, hb, ej, ek, el, em, en, hc, hd, he, hf int32
	var bU, a2, hg, z, hh, eo, hi, ep, hj, hk, u, eq, er, hl, hm, bV int32
	var bW, es, et, eu, ev, bX, ew, at, ex, ey, ez, eA, hn, aa, eB, eC int32
	var eD, au, av, ho, hp, hq, hr, a3, a4, a5, aw, eE, eF, eG, hs, eH int32
	var ht, hu, bY, bZ, a6, A, hv, hw, a7, b0, eI, eJ, eK, eL, ax, eM int32
	var ab, eN, p, eO, eP, eQ, eR, b1, eS, eT, eU, hx, hy, b2, eV, b3 int32
	var eW, eX, eY, b4, b5, ay, az, aA, eZ, aB, e0, e1, e2, e3, e4, b6 int32
	var hz, hA, b7, e5, e6, ac, ad, b8, e7, e8, g, h, i, j, k, l int32
	var a8, e9, fa, fb, b9, ca, cb, K, L, s, N, O, P, a9, fc, fd int32
	var ba, fe, ff, bb, fg, fh, fi, fj, fk, cc, cd, ce, cf, cg, bc, bd int32
	var be, bf, bg, fl, fm, aC, aD, aE, Q, R, fn, fo, fp, fq, fr, fs int32
	var ch, hB, ci, bh, bi, cj, ft, B, v, bj, fu, fv, aF, aG int32
	var hC int64
	_, _, _ = fC, fH, gJ
	ck = 0
	fw = m.G0
	b = fw - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ck
	fx = m.G1
	hC = *(*int64)(unsafe.Add(a, uint32(fx)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hC
	if l3 == ck {
		goto F
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bk < 0 {
		goto c
	}
	if bk == 0 {
		goto F
	}
	switch l2 {
	case 0:
		goto G
	case 1:
		goto az
	default:
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aJ + 60732
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aJ + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aJ + 124857
	fF = m.G15
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_Format(m, fG, aJ+124398, b+16)
	a = m.M
c:
	cu = m.G1
	Fn10755(m, cu+60705, 105, cu+3402)
	a = m.M
	aF = 0
	aG = b
g:
	m.G0 = aG + 128
	return aF
d:
	bj = *(*int32)(unsafe.Add(a, uint32(v)+76))
	if bj == 0 {
		aF = B
		aG = v
		goto g
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fu {
		aF = B
		aG = v
		goto g
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fv
	if fv != 0 {
		aF = B
		aG = v
		goto g
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	aF = B
	aG = v
	goto g
H:
	if 1073741823 < ci {
		B = bh
		v = bi
		goto d
	}
	ft = ci + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = ft
	if ft != 0 {
		B = bh
		v = bi
		goto d
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
	B = bh
	v = bi
	goto d
I:
	hB = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = hB
	bh = fr
	bi = fs
	cj = ch
	goto H
h:
	if Q == 0 {
		goto k
	}
	fn = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fn {
		goto k
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fo
	if fo != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
k:
	if R == 0 {
		goto l
	}
	fp = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fp {
		goto l
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fq
	if fq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
l:
	if aE == 0 {
		B = aC
		v = aD
		goto d
	}
	fr = aC
	fs = aD
	ch = aE
	goto I
J:
	fl = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fl {
		aC = bd
		aD = b
		aE = be
		Q = bf
		R = bg
		goto h
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fm
	if fm != 0 {
		aC = bd
		aD = b
		aE = be
		Q = bf
		R = bg
		goto h
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	aC = bd
	aD = b
	aE = be
	Q = bf
	R = bg
	goto h
K:
	if cc == 0 {
		aC = cd
		aD = b
		aE = ce
		Q = cf
		R = cg
		goto h
	}
	bc = cc
	bd = cd
	be = ce
	bf = cf
	bg = cg
	goto J
b:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a9 == 0 {
		goto m
	}
	fc = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fc {
		goto m
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fd
	if fd != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
m:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ba == 0 {
		goto n
	}
	fe = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fe {
		goto n
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = ff
	if ff != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
n:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bb == 0 {
		goto o
	}
	fg = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fg {
		goto o
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fh
	if fh != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
o:
	if s == 0 {
		goto p
	}
	fi = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fi {
		goto p
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fj
	if fj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	fk = m.G1
	Fn10755(m, fk+60705, O, fk+3402)
	a = m.M
	cc = K
	cd = 0
	ce = L
	cf = N
	cg = P
	goto K
q:
	cb = 0
	K = b9
	L = c
	s = cb
	N = cb
	O = ca
	P = cb
	goto b
L:
	b9 = 0
	ca = fb
	goto q
M:
	cv = m.Env.PyObject_IsInstance(m, c, af)
	a = m.M
	if cv != -1 {
		goto aB
	}
	ac = 0
	ad = 112
e:
	b8 = 0
	g = b8
	h = c
	i = ac
	j = b8
	k = ad
	l = b8
a:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if a8 == 0 {
		K = g
		L = h
		s = i
		N = j
		O = k
		P = l
		goto b
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < e9 {
		K = g
		L = h
		s = i
		N = j
		O = k
		P = l
		goto b
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fa
	if fa != 0 {
		K = g
		L = h
		s = i
		N = j
		O = k
		P = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	K = g
	L = h
	s = i
	N = j
	O = k
	P = l
	goto b
aC:
	cs = m.Env.PyErr_Occurred(m)
	a = m.M
	if cs == 0 {
		goto N
	}
	fI = m.G22
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = m.Env.PyErr_GivenExceptionMatches(m, cs, fJ)
	a = m.M
	if fK != 0 {
		goto aD
	}
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ct
	b9 = ct
	ca = 112
	goto q
aE:
	if C == 0 {
		goto c
	}
	cq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cq {
		goto c
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cr
	if cr != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto c
r:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cn {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cn + 1
aF:
	co = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[136])))
	bm = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[137])))
	fE = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, fD, bm, fE)
	a = m.M
	if ae == 0 {
		goto aC
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cp {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cp + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ae
	af = ae
	goto M
F:
	if l2 != 1 {
		goto aA
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	cm = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cm {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cm + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aI
	c = aI
	goto r
G:
	fy = m.G1
	fz = Fn10802(m, l3, l1+l2<<2, b+80, b+76, l2, bk, fy+60732)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if fz < 0 {
		goto aE
	}
	if l2 != 0 {
		c = C
		goto r
	}
	if C != 0 {
		c = C
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aH + 60732
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aH + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH + 124857
	fA = m.G15
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = m.Env.PyErr_Format(m, fB, aH+124398, b+48)
	a = m.M
	goto c
az:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	cl = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cl {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cl + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bl
	goto G
N:
	bn = Fn10757(m, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bn
	if bn != 0 {
		af = bn
		goto M
	}
	fb = 112
	goto L
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
aJ:
	e7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if e7 <= 1073741823 {
		goto aK
	}
	B = c
	v = b
	goto d
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	fr = b7
	fs = b
	ch = c
	goto I
aB:
	cw = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cw {
		goto O
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cx
	if cx != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
O:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cy
	if cv == cy {
		goto aM
	}
	cz = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[136])))
	bo = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[138])))
	fM = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, fL, bo, fM)
	a = m.M
	if ag == 0 {
		goto aN
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cA {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cA + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ag
	aB = ag
aP:
	e0 = m.Env.PyObject_IsInstance(m, c, aB)
	a = m.M
	if e0 != -1 {
		goto aQ
	}
	ac = 0
	ad = 113
	goto e
aM:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cD
	cE = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[136])))
	bq = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[139])))
	fR = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, fQ, bq, fR)
	a = m.M
	if ah == cD {
		goto aR
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cF {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cF + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ah
	w = ah
aT:
	fV = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fW = m.G12
	if fV == fW {
		goto aU
	}
	cM = b + 84
	ai = w
	S = 0
	cN = -2147483646
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = S
	fX = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fY
	t = Fn10750(m, ai, cM, cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = t
	if S == 0 {
		goto s
	}
	cO = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cO {
		goto s
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cP
	if cP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
s:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cR {
		goto P
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cS
	if cS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if t != 0 {
		goto aW
	}
	ac = cQ
	ad = 118
	goto e
aN:
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB == 0 {
		goto Q
	}
	fN = m.G22
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = m.Env.PyErr_GivenExceptionMatches(m, cB, fO)
	a = m.M
	if fP != 0 {
		goto aX
	}
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cC
	b9 = cC
	ca = 113
	goto q
Q:
	bp = Fn10757(m, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bp
	if bp != 0 {
		aB = bp
		goto aP
	}
	fb = 113
	goto L
aX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
aR:
	cG = m.Env.PyErr_Occurred(m)
	a = m.M
	if cG == 0 {
		goto R
	}
	fS = m.G22
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_GivenExceptionMatches(m, cG, fT)
	a = m.M
	if fU != 0 {
		goto aY
	}
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cH
	ac = cH
	ad = 118
	goto e
R:
	br = Fn10757(m, bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = br
	if br != 0 {
		w = br
		goto aT
	}
	ac = 0
	ad = 118
	goto e
aY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
aU:
	aK = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cI {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cI + 1
aZ:
	cJ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cJ {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cJ + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aL
	cK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cK {
		goto S
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cL
	if cL != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
S:
	cM = b + 80
	ai = aL
	S = aK
	cN = 3
	goto aV
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	fZ = m.G5
	if t == fZ {
		goto a1
	}
	cT = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[136])))
	bs = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[140])))
	f1 = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, f0, bs, f1)
	a = m.M
	if aj == 0 {
		goto a2
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cU {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cU + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aj
	A = aj
a4:
	hv = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hw = m.G12
	if hv == hw {
		goto a5
	}
	ax = A
	eM = b + 84
	ab = 0
	eN = -2147483647
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab
	p = Fn10750(m, ax, eM, eN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	if ab == 0 {
		goto t
	}
	eO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eO {
		goto t
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eP
	if eP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
t:
	eQ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eQ {
		goto T
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eR
	if eR != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
T:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b1
	eS = 120
	if p == b1 {
		ay = t
		az = b1
		aA = eS
		goto f
	}
	eT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eT {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = eT + 1
a7:
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eU
	hx = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	b2 = m.Env.PyObject_VectorcallMethod(m, hy, b+80, int32(-2147483647), eU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b2
	eV = *(*int32)(unsafe.Add(a, uint32(p)))
	if eV < 1073741824 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
u:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b4
	if b2 == b4 {
		ay = t
		az = b4
		aA = eS
		goto f
	}
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b5
	cc = t
	cd = b2
	ce = c
	cf = b5
	cg = b5
	goto K
f:
	eZ = 0
	g = ay
	h = c
	i = az
	j = eZ
	k = aA
	l = eZ
	goto a
a1:
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(f5)+87)))
	if f6&8 != 0 {
		goto a9
	}
	f = c
ba:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c2
	c3 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[136])))
	bw = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[141])))
	gb = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, ga, bw, gb)
	a = m.M
	if ak == c2 {
		goto bb
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c4 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = c4 + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ak
	E = ak
bd:
	gh = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[142])))
	gi = *(*int32)(unsafe.Add(a, uint32(E)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(gi)+72))
	if c8 == 0 {
		goto be
	}
	gj = m.T0[c8].(func(*base.Module, int32, int32) int32)(m, E, c7)
	a = m.M
	q = gj
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	gl = m.G5
	c9 = 125
	if q != 0 {
		goto bg
	}
	aO = gl
	aP = 0
	aQ = c9
v:
	do = 0
	g = aO
	h = f
	i = aP
	j = do
	k = aQ
	l = do
	goto a
a2:
	cV = m.Env.PyErr_Occurred(m)
	a = m.M
	if cV == 0 {
		goto U
	}
	f2 = m.G22
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = m.Env.PyErr_GivenExceptionMatches(m, cV, f3)
	a = m.M
	if f4 != 0 {
		goto bh
	}
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cW
	ay = t
	az = cW
	aA = 120
	goto f
U:
	bt = Fn10757(m, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bt
	if bt != 0 {
		A = bt
		goto a4
	}
	ay = t
	az = 0
	aA = 120
	goto f
bh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	cX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cX {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cX + 1
bi:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bu
	f7 = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bv = m.Env.PyObject_VectorcallMethod(m, f8, b+80, int32(-2147483647), bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bv
	cY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cY {
		goto V
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cZ
	if cZ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	f9 = m.G5
	if bv == 0 {
		ay = f9
		az = bu
		aA = 123
		goto f
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c0 {
		goto W
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c1
	if c1 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	f = bv
	goto ba
bj:
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dp
	gq = m.G5
	if d != gq {
		goto bk
	}
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aR
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[144])))
	x = Fn10748(m, gs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = x
	gt = m.G5
	if x == aR {
		bZ = aR
		a6 = gt
		goto w
	}
	gu = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[145])))
	gv = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(gv)+72))
	if dr == 0 {
		goto bl
	}
	gw = m.T0[dr].(func(*base.Module, int32, int32) int32)(m, x, dq)
	a = m.M
	r = gw
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = r
	gy = m.G5
	if r == 0 {
		bZ = aR
		a6 = gy
		goto w
	}
	ds = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ds {
		goto X
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dt
	if dt != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	gz = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gA = m.G12
	if gz == gA {
		goto bn
	}
	by = 0
	dy = b + 84
	am = r
	dz = -2147483648
bo:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dA
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = by
	U = Fn10750(m, am, dy, dz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = U
	Fn10740(m, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dB {
		goto Y
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dC
	if dC != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
Y:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bz
	gB = m.G5
	if U == bz {
		bZ = bz
		a6 = gB
		goto w
	}
	Fn10808(m, U)
	a = m.M
	dD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dD {
		goto Z
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dE
	if dE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
Z:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bA
	dF = m.G5
	K = dF
	L = f
	s = bA
	N = dF
	O = 127
	P = bA
	goto b
bb:
	c5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c5 == 0 {
		goto aa
	}
	gc = m.G22
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = m.Env.PyErr_GivenExceptionMatches(m, c5, gd)
	a = m.M
	if ge != 0 {
		goto bp
	}
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c6
	gf = m.G5
	aO = gf
	aP = c6
	aQ = 125
	goto v
aa:
	bx = Fn10757(m, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bx
	gg = m.G5
	if bx != 0 {
		E = bx
		goto bd
	}
	aO = gg
	aP = 0
	aQ = 125
	goto v
bp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
be:
	gk = m.Env.PyObject_GetAttr(m, E, c7)
	a = m.M
	q = gk
	goto bf
bg:
	da = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < da {
		goto ab
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = db
	if db != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ab:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dc
	gm = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gn = m.G12
	if gm == gn {
		goto bq
	}
	dh = b + 84
	al = q
	T = dc
	di = -2147483647
br:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	d = Fn10750(m, al, dh, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	if T == 0 {
		goto x
	}
	dj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dj {
		goto x
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dk
	if dk != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
x:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dm {
		goto ac
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dn
	if dn != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	gp = m.G5
	if d != 0 {
		goto bj
	}
	aO = gp
	aP = dl
	aQ = c9
	goto v
bq:
	aM = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dd {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = dd + 1
bs:
	de = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < de {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = de + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aN
	df = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < df {
		goto ad
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dg
	if dg != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ad:
	dh = b + 80
	al = aN
	T = aM
	di = 2
	goto br
w:
	g = a6
	h = f
	i = bZ
	j = a6
	k = 127
	l = 0
	goto a
bk:
	dG = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dG
	gC = m.G5
	if dG != 0 {
		goto bu
	}
	K = gC
	L = f
	s = 0
	N = d
	O = 129
	P = dp
	goto b
bl:
	gx = m.Env.PyObject_GetAttr(m, x, dq)
	a = m.M
	r = gx
	goto bm
bn:
	aS = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(r)+8))
	du = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < du {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = du + 1
bv:
	dv = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dv {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = dv + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aT
	dw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dw {
		goto ae
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dx
	if dx != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ae:
	by = aS
	dy = b + 80
	am = aT
	dz = 1
	goto bo
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	dH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dH {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dH + 1
bx:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dI
	gD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	e = m.Env.PyObject_VectorcallMethod(m, gE, b+80, int32(-2147483647), dI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	dJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dJ {
		goto af
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dK
	if dK != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
af:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aU
	gF = m.G5
	an = 129
	if e == 0 {
		g = gF
		h = f
		i = aU
		j = d
		k = an
		l = 0
		goto a
	}
	gG = m.G5
	if e != gG {
		goto by
	}
	dL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = dL + 20011
	gH = m.G4
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	gJ = m.Env.PyErr_Format(m, gI, dL+124562, b)
	a = m.M
	dT = aU
bz:
	gN = m.G5
	g = gN
	h = f
	i = dT
	j = d
	k = an
	l = 0
	goto a
ag:
	dX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dX {
		goto ah
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dY
	if dY != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ah:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ap
	aX = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aX == ap {
		goto y
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dZ {
		goto y
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = d0
	if d0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
y:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = G
	gS = Fn10839(m, G, bF, b+108, b+120, b+112, bG)
	a = m.M
	gT = m.G5
	switch gS + 1 {
	case 0:
		g = gT
		h = f
		i = ap
		j = d
		k = an
		l = aY
		goto a
	case 1:
		ee = ap
		ef = aY
		goto ai
	default:
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(b)+112))
	gU = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gV = m.G26
	if gU == gV {
		goto bA
	}
	bH = m.Env.PyNumber_Long(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bH
	if bH != 0 {
		W = bH
		goto z
	}
	a3 = o
	a4 = V
A:
	a5 = a3
	aw = a4
bB:
	if aw == 0 {
		goto B
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eE {
		goto B
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eF
	if eF != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
B:
	eG = *(*int32)(unsafe.Add(a, uint32(a5)))
	hs = m.G5
	if 1073741823 < eG {
		bY = hs
		goto aj
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eH
	ht = m.G5
	if eH != 0 {
		bY = ht
		goto aj
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	hu = m.G5
	bY = hu
aj:
	g = bY
	h = f
	i = 0
	j = d
	k = an
	l = 0
	goto a
ak:
	G = F
	bF = 0
	bG = dR
	goto ag
C:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ao
	gR = m.G5
	if ao != 0 {
		G = ao
		bF = bD
		bG = bE
		goto ag
	}
	g = gR
	h = f
	i = aU
	j = d
	k = an
	l = 0
	goto a
i:
	ao = aV
	bD = aW
	bE = 0
	goto C
bC:
	gQ = m.Env.PyObject_GetIter(m, e)
	a = m.M
	aV = gQ
	aW = 0
	goto i
bD:
	dU = *(*int32)(unsafe.Add(a, uint32(F)+4))
	gO = m.G13
	if dU == gO {
		goto ak
	}
	gP = m.G14
	if dU == gP {
		goto ak
	}
	bB = m.Env.PyObject_GetIter(m, F)
	a = m.M
	bC = 0
	dV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dV {
		aV = bB
		aW = bC
		goto i
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dW
	if dW != 0 {
		aV = bB
		aW = bC
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	aV = bB
	aW = bC
	goto i
by:
	dM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gK = m.G16
	gL = m.G1
	if dM == gK {
		goto bE
	}
	dN = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[147])))
	gM = m.G35
	if dM != gM {
		goto bF
	}
bE:
	dO = m.Env.PyDict_Size(m, e)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(e)))
	if dP <= 1073741823 {
		goto bG
	}
	ao = e
	bD = dO
	bE = 1
	goto C
bF:
	if dN == 0 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	dR = 0
	F = m.Env.PyObject_VectorcallMethod(m, dN, b+80, int32(-2147483647), dR)
	a = m.M
	if F != 0 {
		goto bD
	}
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dS
	dT = dS
	goto bz
bG:
	dQ = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = dP + dQ
	ao = e
	bD = dO
	bE = dQ
	goto C
ai:
	eg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eg {
		goto al
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eh
	if eh != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
al:
	Fn10740(m, ef)
	a = m.M
	Fn10740(m, ee)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(b)+124))
	as = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn10814(m, as, b+104, b+100, b+96)
	a = m.M
	a0 = 0
	g3 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[137])))
	Y = Fn10748(m, g4)
	a = m.M
	if Y == a0 {
		bT = a0
		goto am
	}
	ei = 0
	Z = m.Env.PyDict_Copy(m, bR)
	a = m.M
	if Z == ei {
		bT = ei
		goto am
	}
	g5 = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[148])))
	bS = Fn10752(m, Y, g6, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bS
	if bS != 0 {
		goto bH
	}
	bT = Z
am:
	Fn10740(m, Y)
	a = m.M
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a1
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn10740(m, g7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a1
	Fn10740(m, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a1
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn10740(m, g8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a1
	g9 = m.G9
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = Fn10806(m, as, ha)
	a = m.M
	if hb != 0 {
		goto bI
	}
	au = a0
	av = 132
j:
	ho = *(*int32)(unsafe.Add(a, uint32(b)+104))
	hp = *(*int32)(unsafe.Add(a, uint32(b)+100))
	hq = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn10809(m, as, ho, hp, hq)
	a = m.M
	hr = m.G5
	g = hr
	h = f
	i = au
	j = d
	k = av
	l = bR
	goto a
z:
	gW = *(*int32)(unsafe.Add(a, uint32(b)+124))
	gX = m.Env.PyDict_SetItem(m, gW, V, W)
	a = m.M
	if gX != 0 {
		a3 = o
		a4 = V
		goto A
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d2 {
		goto bJ
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = d3
	if d3 != 0 {
		goto bK
	}
	bI = o
	bJ = V
	bK = 0
an:
	bL = o
	bM = W
	aq = bI
	bO = V
	ar = bJ
	H = bK
	d4 = bL
	d5 = bM
	bN = aq
	d6 = bO
	bP = ar
	aZ = H
D:
	switch aZ {
	case 0:
		goto bL
	case 1:
		goto bM
	default:
	}
	I = bN
	y = bP
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	gY = Fn10839(m, G, bF, b+108, b+120, b+112, bG)
	a = m.M
	switch gY + 1 {
	case 0:
		a5 = I
		aw = y
		goto bB
	case 1:
		ee = I
		ef = y
		goto ai
	default:
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if y == 0 {
		goto E
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d7 {
		goto E
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d8
	if d8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(b)+112))
	d9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d9 {
		goto ap
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ea
	if ea != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ap:
	gZ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g0 = m.G26
	if gZ != g0 {
		goto bN
	}
	eb = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eb {
		X = n
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = eb + 1
	X = n
aq:
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	g2 = m.Env.PyDict_SetItem(m, g1, J, X)
	a = m.M
	if g2 != 0 {
		a3 = n
		a4 = J
		goto A
	}
	ec = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ec {
		I = n
		y = J
		goto ao
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ed
	if ed != 0 {
		I = n
		y = J
		goto ao
	}
	bL = n
	bM = X
	aq = n
	bO = J
	ar = J
	H = 0
	d4 = bL
	d5 = bM
	bN = aq
	d6 = bO
	bP = ar
	aZ = H
	goto D
bA:
	d1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d1 {
		W = o
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = d1 + 1
	W = o
	goto z
bJ:
	bI = ap
	bJ = aY
	bK = 1
	goto an
bK:
	bI = o
	bJ = V
	bK = 2
	goto an
bM:
	aq = d4
	ar = d6
	H = 2
	bN = aq
	bP = ar
	aZ = H
	goto D
bL:
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
	H = 1
	aZ = H
	goto D
bN:
	bQ = m.Env.PyNumber_Long(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bQ
	if bQ == 0 {
		a3 = n
		a4 = J
		goto A
	}
	X = bQ
	goto aq
bI:
	bU = m.G1
	Fn10755(m, bU+60705, 132, bU+3402)
	a = m.M
	Fn10807(m, as, b+112, b+116, b+124)
	a = m.M
	a2 = 134
	hg = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[144])))
	z = Fn10748(m, hg)
	a = m.M
	if z == 0 {
		au = a0
		av = a2
		goto j
	}
	hh = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[145])))
	hi = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(hi)+72))
	if ep == 0 {
		goto bO
	}
	hj = m.T0[ep].(func(*base.Module, int32, int32) int32)(m, z, eo)
	a = m.M
	u = hj
bP:
	if u != 0 {
		goto bQ
	}
	au = z
	av = a2
	goto j
bH:
	ej = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ej {
		goto ar
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ek
	if ek != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	el = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < el {
		goto as
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = em
	if em != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
as:
	en = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = en
	hc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	hd = *(*int32)(unsafe.Add(a, uint32(b)+100))
	he = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn10809(m, as, hc, hd, he)
	a = m.M
	hf = m.G5
	bc = hf
	bd = bS
	be = f
	bf = d
	bg = bR
	goto J
bO:
	hk = m.Env.PyObject_GetAttr(m, z, eo)
	a = m.M
	u = hk
	goto bP
bQ:
	eq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eq {
		goto at
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = er
	if er != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
at:
	hl = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hm = m.G12
	if hl == hm {
		goto bR
	}
	bX = 0
	ew = b + 84
	at = u
	ex = -2147483648
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bX
	ey = Fn10750(m, at, ew, ex)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ey
	Fn10740(m, bX)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ez {
		aa = ey
		goto bT
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eA
	if eA != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bU:
	hn = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aa = hn
bT:
	if aa != 0 {
		goto bV
	}
	au = 0
	av = a2
	goto j
bR:
	bV = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(u)+12))
	es = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < es {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = es + 1
bW:
	et = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < et {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = et + 1
bX:
	eu = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eu {
		goto au
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ev
	if ev != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
au:
	bX = bW
	ew = b + 80
	at = bV
	ex = 1
	goto bS
bV:
	Fn10808(m, aa)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eB {
		goto av
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eC
	if eC != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
av:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eD
	au = eD
	av = a2
	goto j
a5:
	a7 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	eI = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < eI {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = eI + 1
bY:
	eJ = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eJ {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = eJ + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a7
	eK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eK {
		goto aw
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eL
	if eL != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aw:
	ax = a7
	eM = b + 80
	ab = b0
	eN = 2
	goto a6
a8:
	b3 = eV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b3
	if b3 == 0 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	eX = b3
b1:
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eY
	if eY != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto u
b0:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	eW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eW {
		goto u
	}
	eX = eW
	goto b1
aQ:
	e1 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < e1 {
		goto ax
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = e2
	if e2 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ax:
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e3
	if e0 == e3 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	e4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e4 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e4 + 1
b2:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b6
	hz = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	b7 = m.Env.PyObject_VectorcallMethod(m, hA, b+80, int32(-2147483647), b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b7
	e5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e5 {
		goto ay
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e6
	if e6 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if b7 != 0 {
		goto aL
	}
	ac = b6
	ad = 114
	goto e
aK:
	e8 = e7 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = e8
	ci = e8
	bh = c
	bi = b
	cj = c
	goto H
}
