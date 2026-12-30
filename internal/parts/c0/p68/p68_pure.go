//go:build !arm64 && !amd64

package p68

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p67"
	"unsafe"
)

func Fn593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var by, ew, ex, ey, ez, bz, bA, eA, eB, bB, bC int64
	var eC, b, aU, eD, aV, aW, bD, aX, bE, aY, eE, eF, bF, eG, bG, eH int32
	var bH, ap, bI, eI, aq, bJ, ar, eJ, aZ, eK, a0, bK, a1, bL, eL, bM int32
	var eM, eN, eO, as, bN, eP, at, eQ, eR, eS, au, F, eT, bO, av, eU int32
	var bP, eV, eW, bQ, bR, eX, a2, eY, R, bS, bT, eZ, e0, e1, bU, w int32
	var e2, bV, e3, bW, e4, e5, x, H, bX, bY, e6, e7, a3, a4, bZ, b0 int32
	var b1, b2, I, S, b3, b4, y, b5, b6, b7, b8, b9, e8, a5, e9, T int32
	var ca, cb, fa, fb, fc, cc, t, fd, cd, fe, ce, ff, fg, z, aw, cf int32
	var fh, fi, a6, a7, cg, ch, ci, cj, ck, U, J, cl, K, cm, cn, co int32
	var cp, cq, e, cr, cs, fj, fk, fl, fm, ct, cu, cv, cw, cx, cy, cz int32
	var q, fn, fo, cA, cB, cC, fp, a8, ax, cD, f, ay, r, fq, fr, cE int32
	var cF, cG, fs, a9, az, cH, d, c, cI, cJ, cK, ft, fu, cL, V, fv int32
	var fw, cM, fx, fy, cN, cO, cP, aA, fz, fA, cQ, cR, fB, cS, cT, fC int32
	var fD, fE, cU, fF, cV, fG, ba, cW, fH, bb, fI, W, cX, cY, fJ, fK int32
	var fL, cZ, A, fM, fN, bc, bd, c0, c1, c2, c3, X, c4, L, c5, u int32
	var c6, c7, c8, c9, da, db, dc, fO, fP, dd, be, fQ, de, df, fR, fS int32
	var fT, fU, fV, fW, fX, fY, dg, s, dh, fZ, f0, f1, f2, bf, f3, f4 int32
	var f5, bg, di, dj, dk, dl, f6, f7, p, dm, dn, f8, f9, do, dp, dq int32
	var bh, aB, bi, bj, dr, aC, aD, bk, bl, bm, ds, v, dt, du, ga, gb int32
	var gc, gd, N, dv, dw, dx, g, G, dy, ge, gf, O, bn, dz, dA, dB int32
	var gg, gh, gi, gj, gk, gl, gm, gn, bo, gp, gq, dC, dD, gr, P, Q int32
	var Y, Z, aa, ab, dE, dF, dG, dH, bp, dI, aE, dJ, dK, dL, dM, B int32
	var C, D, dN, dO, dP, dQ, dR, dS, dT, h, i, j, k, l, n, o int32
	var dU, bq, ac, aF, aG, aH, aI, aJ, aK, dV, dW, dX, ad, br, bs, bt int32
	var ae, bu, bv, bw, bx, dY, dZ, af, ag, ah, ai, aj, ak, al, d0, d1 int32
	var d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, am, ec, E, aL, ed, ee int32
	var aM, ef, eg, aN, eh, ei, aO, ej, ek, el, aP, gs, gt, gu, aQ, em int32
	var en, aR, eo, ep, aS, eq, er, aT, es, et, eu, an int32
	var gv, gw, gx, ev, ao, gy float64
	_, _ = eS, gu
	by = 0
	eC = m.G0
	b = eC - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = by
	aU = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eD
	ew = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ex
	if l3 == 0 {
		goto H
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aV < 0 {
		goto n
	}
	if aV == 0 {
		goto H
	}
	switch l2 {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto au
	default:
	}
av:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = at + 76266
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = at + 24710
	eQ = m.G10
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = m.Env.PyErr_Format(m, eR, at+98279, b)
	a = m.M
h:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aR == 0 {
		goto o
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eo {
		goto o
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ep
	if ep != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
o:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aS == 0 {
		goto p
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eq {
		goto p
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = er
	if er != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
p:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aT == 0 {
		goto q
	}
	es = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < es {
		goto q
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = et
	if et != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
q:
	eu = m.G1
	Fn393(m, eu+76255, 504, eu+1936)
	a = m.M
	an = 0
i:
	m.G0 = b + 112
	return an
n:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aQ == 0 {
		goto h
	}
	em = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < em {
		goto h
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = en
	if en != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	goto h
K:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = el
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aP + 76266
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aP + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aP + 24710
	gs = m.G10
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = m.Env.PyErr_Format(m, gt, aP+98279, b+32)
	a = m.M
	goto n
j:
	eT = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(b)+100))
	av = *(*int32)(unsafe.Add(a, uint32(b)+96))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[4])))
	bP = Fn405(m, av, eU)
	a = m.M
	if 0 <= bP {
		goto aw
	}
	am = 517
k:
	ec = m.G1
	Fn393(m, ec+76255, am, ec+1936)
	a = m.M
	E = 0
d:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aL == 0 {
		goto r
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ed {
		goto r
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ee
	if ee != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
r:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aM == 0 {
		goto s
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ef {
		goto s
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eg
	if eg != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
s:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aN == 0 {
		goto t
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eh {
		goto t
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ei
	if ei != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
t:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aO == 0 {
		an = E
		goto i
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ej {
		an = E
		goto i
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ek
	if ek != 0 {
		an = E
		goto i
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	an = E
	goto i
H:
	if l2 != 2 {
		goto av
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bK = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bK {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bK + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bL {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bL + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a1
	eL = m.G31
	bM = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < bM {
		goto az
	}
	eM = m.G31
	*(*int32)(unsafe.Add(a, uint32(eM))) = bM + 1
az:
	eN = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eN
	eO = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[3])))
	bN = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bN {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bN + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = as
	eP = m.G31
	au = as
	F = eP
	goto j
I:
	aY = 0
	eE = m.G1
	eF = Fn529(m, l3, l1+l2<<2, b+64, aY, b+96, l2, aV, eE+76266, aY)
	a = m.M
	if eF < aY {
		goto n
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bF != 0 {
		ap = bF
		goto aB
	}
	eG = m.G31
	bG = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < bG {
		goto aC
	}
	eH = m.G31
	*(*int32)(unsafe.Add(a, uint32(eH))) = bG + 1
aC:
	bH = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bH
	ap = bH
aB:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bI != 0 {
		ar = bI
		goto aD
	}
	eI = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[3])))
	bJ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bJ {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bJ + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aq
	ar = aq
aD:
	if 1 < uint32(l2) {
		au = ar
		F = ap
		goto j
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if eJ == 0 {
		el = l2
		goto K
	}
	aZ = l2 + 1
	if aZ == 2 {
		au = ar
		F = ap
		goto j
	}
	eK = *(*int32)(unsafe.Add(a, uint32(b+96+aZ<<2)))
	if eK == 0 {
		el = aZ
		goto K
	}
	au = ar
	F = ap
	goto j
J:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bE = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bE {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bE + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aX
	goto I
au:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bD {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bD + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aW
	goto J
aw:
	if bP == 0 {
		goto aH
	}
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[9])))
	bQ = Fn594(m, bO, eW)
	a = m.M
	if bQ != 0 {
		E = bQ
		goto d
	}
	am = 518
	goto k
aH:
	bR = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[5])))
	a2 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[6])))
	eY = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, eX, a2, eY)
	a = m.M
	if R == 0 {
		goto aI
	}
	bS = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bS {
		w = R
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bS + 1
	w = R
L:
	e2 = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[7])))
	e3 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(e3)+72))
	if bW == 0 {
		goto aJ
	}
	e4 = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, w, bV)
	a = m.M
	x = e4
aK:
	if x != 0 {
		goto aL
	}
	H = 0
	bq = 520
	ac = w
	aF = H
	aG = H
	aH = H
	aI = H
	aJ = H
	aK = H
M:
	dV = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dV {
		goto N
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dW
	if dW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
N:
	dX = m.G1
	Fn393(m, dX+76255, bq, dX+1936)
	a = m.M
	ad = 0
	if aH == ad {
		af = ad
		ag = aF
		ah = aG
		ai = aI
		aj = aJ
		ak = aK
		al = ad
		goto aM
	}
	br = ad
	bs = aF
	bt = aG
	ae = aH
	bu = aI
	bv = aJ
	bw = aK
	bx = ad
O:
	dY = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dY {
		goto P
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dZ
	if dZ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
P:
	af = br
	ag = bs
	ah = bt
	ai = bu
	aj = bv
	ak = bw
	al = bx
aM:
	if ak == 0 {
		goto u
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < d0 {
		goto u
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = d1
	if d1 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
u:
	if aj == 0 {
		goto v
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < d2 {
		goto v
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = d3
	if d3 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
v:
	if ah == 0 {
		goto w
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < d4 {
		goto w
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = d5
	if d5 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
w:
	if ag == 0 {
		goto x
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < d6 {
		goto x
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = d7
	if d7 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
x:
	if ai == 0 {
		goto y
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < d8 {
		goto y
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = d9
	if d9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
y:
	if al == 0 {
		E = af
		goto d
	}
	ea = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ea {
		E = af
		goto d
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eb
	if eb != 0 {
		E = af
		goto d
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	E = af
	goto d
aI:
	bT = m.Env.PyErr_Occurred(m)
	a = m.M
	if bT == 0 {
		goto Q
	}
	eZ = m.G11
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_GivenExceptionMatches(m, bT, e0)
	a = m.M
	if e1 != 0 {
		goto aN
	}
	am = 520
	goto k
Q:
	bU = Fn415(m, a2)
	a = m.M
	if bU != 0 {
		w = bU
		goto L
	}
	am = 520
	goto k
aN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
aJ:
	e5 = m.Env.PyObject_GetAttr(m, w, bV)
	a = m.M
	x = e5
	goto aK
aL:
	bX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bX {
		goto R
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bY
	if bY != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
R:
	e6 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	e7 = m.G43
	if e6 == e7 {
		goto aO
	}
	I = 0
	S = x
	b3 = b + 68
	b4 = -2147483647
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	y = Fn404(m, S, b3, b4)
	a = m.M
	if I == 0 {
		goto z
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b5 {
		goto z
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b6
	if b6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
z:
	b7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b7 {
		goto S
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b8
	if b8 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
S:
	if y != 0 {
		goto aQ
	}
	am = 520
	goto k
aO:
	a3 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bZ {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bZ + 1
aR:
	b0 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < b0 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = b0 + 1
aS:
	b1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b1 {
		goto T
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b2
	if b2 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
T:
	I = a4
	S = a3
	b3 = b + 64
	b4 = 2
	goto aP
aQ:
	b9 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[5])))
	a5 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[6])))
	e9 = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, e8, a5, e9)
	a = m.M
	if T == 0 {
		goto aT
	}
	ca = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ca {
		t = T
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ca + 1
	t = T
U:
	fd = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[8])))
	fe = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(fe)+72))
	if ce == 0 {
		goto aU
	}
	ff = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, t, cd)
	a = m.M
	z = ff
aV:
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if z == 0 {
		goto aW
	}
	if 1073741823 < aw {
		goto V
	}
	cf = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cf
	if cf != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
V:
	fh = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fi = m.G43
	if fh == fi {
		goto aX
	}
	ck = b + 68
	U = z
	J = 0
	cl = -2147483647
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	K = Fn404(m, U, ck, cl)
	a = m.M
	if J == 0 {
		goto A
	}
	cm = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cm {
		goto A
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cn
	if cn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
A:
	co = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < co {
		goto W
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cp
	if cp != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
W:
	if K == 0 {
		goto B
	}
	cq = 0
	e = Fn577(m, K, au, cq)
	a = m.M
	if e != 0 {
		goto aZ
	}
	dI = 521
	aE = K
	dJ = 0
a0:
	dK = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dK {
		goto X
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dL
	if dL != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
X:
	dO = dI
	dP = cq
	dQ = 0
	dR = dJ
	dS = e
a1:
	dT = 0
	h = dO
	i = dP
	j = dQ
	k = dT
	l = dR
	n = dS
	o = dT
a:
	dU = m.G1
	Fn393(m, dU+76255, h, dU+1936)
	a = m.M
	br = 0
	bs = i
	bt = j
	ae = y
	bu = k
	bv = l
	bw = n
	bx = o
	goto O
b:
	dN = 0
	dO = B
	dP = dN
	dQ = dN
	dR = C
	dS = D
	goto a1
B:
	dM = 0
	B = 521
	C = dM
	D = dM
	goto b
aT:
	cb = m.Env.PyErr_Occurred(m)
	a = m.M
	if cb == 0 {
		goto a2
	}
	fa = m.G11
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = m.Env.PyErr_GivenExceptionMatches(m, cb, fb)
	a = m.M
	if fc == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a2:
	cc = Fn415(m, a5)
	a = m.M
	if cc == 0 {
		goto B
	}
	t = cc
	goto U
aU:
	fg = m.Env.PyObject_GetAttr(m, t, cd)
	a = m.M
	z = fg
	goto aV
Y:
	if cy == 0 {
		goto a3
	}
	cz = 0
	q = Fn399(m, y, e, cz)
	a = m.M
	if q != 0 {
		goto a4
	}
	B = 524
	C = cz
	D = e
	goto b
aW:
	cv = 0
	cw = 521
	if 1073741823 < aw {
		goto Z
	}
	cx = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cx
	if cx != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	B = cw
	C = 0
	D = cv
	goto b
aX:
	a6 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cg {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = cg + 1
a5:
	ch = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ch {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = ch + 1
a6:
	ci = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ci {
		goto aa
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cj
	if cj != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aa:
	ck = b + 64
	U = a6
	J = a7
	cl = 2
	goto aY
aZ:
	cr = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cr {
		goto ab
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cs
	if cs != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ab:
	fj = m.G31
	if F == fj {
		goto ac
	}
	fk = m.G30
	if F == fk {
		goto ac
	}
	fl = m.G5
	if F != fl {
		goto a7
	}
ac:
	fm = m.G31
	cy = base.B2i32(F == fm)
	goto Y
a7:
	ct = 0
	cu = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if ct <= cu {
		cy = cu
		goto Y
	}
	B = 523
	C = ct
	D = e
	goto b
Z:
	B = cw
	C = 0
	D = cv
	goto b
ad:
	bp = 0
	bq = dF
	ac = dG
	aF = bp
	aG = bp
	aH = y
	aI = dH
	aJ = bp
	aK = e
	goto M
ae:
	h = 529
	i = c
	j = d
	k = 0
	l = f
	n = e
	o = ay
	goto a
l:
	dE = Fn580(m, Q, bO)
	a = m.M
	if dE == 0 {
		goto a8
	}
	br = dE
	bs = Y
	bt = Z
	ae = y
	bu = aa
	bv = ab
	bw = e
	bx = Q
	goto O
e:
	if P != 0 {
		Q = P
		Y = c
		Z = g
		aa = G
		ab = f
		goto l
	}
	h = 533
	i = c
	j = g
	k = G
	l = f
	n = e
	o = ay
	goto a
a9:
	dC = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if dA != 0 {
		goto ba
	}
	dD = dC
bb:
	gr = m.Env.PyLong_FromLong(m, dD+1)
	a = m.M
	P = gr
	goto e
bc:
	bo = 0
	gp = m.G23
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	Fn406(m, gq, bo, bo)
	a = m.M
	h = 532
	i = c
	j = v
	k = u
	l = f
	n = e
	o = bo
	goto a
m:
	dy = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ge = m.G36
	gf = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[9])))
	if dy != ge {
		goto bd
	}
	bn = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bn&1 == 0 {
		goto be
	}
	dz = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dz {
		Q = O
		Y = c
		Z = g
		aa = G
		ab = f
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = dz + 1
	Q = O
	Y = c
	Z = g
	aa = G
	ab = f
	goto l
c:
	if v != 0 {
		goto bf
	}
	h = 531
	i = c
	j = d
	k = u
	l = f
	n = e
	o = 0
	goto a
af:
	dF = 535
	dG = s
	dH = 0
	goto ad
ag:
	if p == 0 {
		goto af
	}
	dm = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dm {
		goto ah
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dn
	if dn != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ah:
	f8 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f9 = m.G36
	if f8 != f9 {
		goto bg
	}
	do = *(*int32)(unsafe.Add(a, uint32(p)))
	if do <= 1073741823 {
		goto bh
	}
	aC = p
	aD = 0
C:
	bk = 0
	Q = aC
	Y = bk
	Z = bk
	aa = aD
	ab = bk
	goto l
f:
	f7 = m.Env.PyFloat_FromDouble(m, base.F64_add(ao, float64(1)))
	a = m.M
	p = f7
	goto ag
bi:
	dk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if de != 0 {
		goto bj
	}
	dl = dk
bk:
	f6 = m.Env.PyLong_FromLong(m, dl+-1)
	a = m.M
	v = f6
	goto c
ai:
	bg = 527
	di = *(*int32)(unsafe.Add(a, uint32(c)))
	if di <= 1073741823 {
		goto bl
	}
	h = bg
	i = c
	j = d
	k = V
	l = f
	n = e
	o = 0
	goto a
a3:
	dg = 0
	s = Fn595(m, y, e, dg)
	a = m.M
	if s != 0 {
		goto bm
	}
	B = 535
	C = dg
	D = e
	goto b
a4:
	fn = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fo = m.G36
	if fn != fo {
		goto bn
	}
	cA = *(*int32)(unsafe.Add(a, uint32(q)))
	if cA <= 1073741823 {
		goto bo
	}
	f = q
D:
	ay = 0
	r = Fn595(m, y, e, ay)
	a = m.M
	if r != 0 {
		goto bp
	}
	cI = 525
	cJ = 0
bq:
	cK = 0
	h = cI
	i = cK
	j = cJ
	k = cK
	l = f
	n = e
	o = ay
	goto a
aj:
	if 1073741823 < a8 {
		f = ax
		goto D
	}
	cD = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cD
	if cD != 0 {
		f = ax
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	f = ax
	goto D
bn:
	cC = m.Env.PyNumber_Long(m, q)
	a = m.M
	if cC != 0 {
		goto br
	}
	dF = 524
	dG = q
	dH = 0
	goto ad
bo:
	cB = cA + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = cB
	a8 = cB
	ax = q
	goto aj
br:
	fp = *(*int32)(unsafe.Add(a, uint32(q)))
	a8 = fp
	ax = cC
	goto aj
bs:
	ft = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[10])))
	if fu == 0 {
		goto g
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cL {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cL + 1
bt:
	V = 0
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[11])))
	cM = Fn551(m, c, fw, V)
	a = m.M
	if cM < V {
		goto ai
	}
	if cM != 0 {
		goto bu
	}
	fx = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[9])))
	cN = Fn551(m, c, fy, 1)
	a = m.M
	if cN < 0 {
		goto ai
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cO {
		goto ak
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cP
	if cP != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ak:
	if cN != 0 {
		goto g
	}
	aA = 0
	fz = m.G23
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	Fn406(m, fA, aA, aA)
	a = m.M
	h = 527
	i = c
	j = d
	k = aA
	l = f
	n = e
	o = aA
	goto a
bp:
	fq = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fr = m.G36
	if fq != fr {
		goto bv
	}
	cE = *(*int32)(unsafe.Add(a, uint32(r)))
	if cE <= 1073741823 {
		goto bw
	}
	d = r
E:
	c = Fn596(m, d, f)
	a = m.M
	if c != 0 {
		goto bs
	}
	cI = 526
	cJ = d
	goto bq
al:
	if 1073741823 < a9 {
		d = az
		goto E
	}
	cH = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cH
	if cH != 0 {
		d = az
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	d = az
	goto E
bv:
	cG = m.Env.PyNumber_Long(m, r)
	a = m.M
	if cG != 0 {
		goto bx
	}
	dI = 525
	aE = r
	dJ = f
	goto a0
bw:
	cF = cE + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = cF
	a9 = cF
	az = r
	goto al
bx:
	fs = *(*int32)(unsafe.Add(a, uint32(r)))
	a9 = fs
	az = cG
	goto al
g:
	fB = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[9])))
	if c == cS {
		goto am
	}
	cT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fC = m.G36
	if cT != fC {
		goto by
	}
	fD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fD&-6 == 8 {
		goto bz
	}
	g = d
	G = 0
	goto m
bu:
	cQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cQ {
		goto g
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cR
	if cR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto g
am:
	cW = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[5])))
	bb = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[12])))
	fI = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, fH, bb, fI)
	a = m.M
	if W == 0 {
		goto bA
	}
	cX = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cX {
		A = W
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cX + 1
	A = W
an:
	fM = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fN = m.G43
	if fM == fN {
		goto bB
	}
	X = A
	c4 = b + 68
	L = 0
	c5 = -2147483647
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	u = Fn404(m, X, c4, c5)
	a = m.M
	if L == 0 {
		goto F
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c6 {
		goto F
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = c7
	if c7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
F:
	c8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < c8 {
		goto ao
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = c9
	if c9 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ao:
	if u != 0 {
		goto bD
	}
	da = 0
	h = 529
	i = c
	j = d
	k = da
	l = f
	n = e
	o = da
	goto a
G:
	if ba != 0 {
		goto am
	}
	g = d
	G = 0
	goto m
bz:
	fG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ba = base.B2i32(fG == 1)
	goto G
by:
	fE = m.G35
	if cT == fE {
		gv = *(*float64)(unsafe.Add(a, uint32(c)+8))
		ba = base.F64_eq(gv, float64(1))
		goto G
	}
	cU = 0
	fF = m.Env.PyObject_RichCompare(m, c, cS, int32(2))
	a = m.M
	cV = Fn428(m, fF)
	a = m.M
	if cU <= cV {
		ba = cV
		goto G
	}
	h = 528
	i = c
	j = d
	k = cU
	l = f
	n = e
	o = 0
	goto a
bA:
	cY = m.Env.PyErr_Occurred(m)
	a = m.M
	if cY == 0 {
		goto bE
	}
	fJ = m.G11
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_GivenExceptionMatches(m, cY, fK)
	a = m.M
	if fL == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bE:
	cZ = Fn415(m, bb)
	a = m.M
	if cZ == 0 {
		goto ae
	}
	A = cZ
	goto an
bB:
	bc = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(A)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < c0 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = c0 + 1
bF:
	c1 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < c1 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = c1 + 1
bG:
	c2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c2 {
		goto ap
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c3
	if c3 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ap:
	X = bc
	c4 = b + 64
	L = bd
	c5 = 2
	goto bC
bD:
	db = Fn578(m, av, u)
	a = m.M
	if !(0 <= db) {
		h = 530
		i = c
		j = d
		k = u
		l = f
		n = e
		o = 0
		goto a
	}
	if db == 0 {
		g = d
		G = u
		goto m
	}
	dc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fO = m.G36
	fP = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[9])))
	if dc != fO {
		goto bH
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if be&1 == 0 {
		goto bI
	}
	fQ = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	v = fQ
	goto c
bH:
	fW = m.G35
	if dc != fW {
		goto bJ
	}
	gw = *(*float64)(unsafe.Add(a, uint32(d)+8))
	fX = m.Env.PyFloat_FromDouble(m, base.F64_add(gw, float64(-1)))
	a = m.M
	v = fX
	goto c
bI:
	de = be & 2
	df = int32(uint32(be) >> 3)
	if df == 1 {
		goto bi
	}
	if df != 2 {
		goto bK
	}
	ey = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	ez = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	bz = ey<<30 | ez
	if de != 0 {
		goto bL
	}
	bA = bz
bM:
	fR = m.Env.PyLong_FromLongLong(m, bA+-1)
	a = m.M
	v = fR
	goto c
bK:
	fS = m.G36
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+48))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+4))
	fV = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, d, dd)
	a = m.M
	v = fV
	goto c
bL:
	bA = 0 - bz
	goto bM
bJ:
	fY = m.Env.PyNumber_InPlaceSubtract(m, d, dd)
	a = m.M
	v = fY
	goto c
bm:
	dh = *(*int32)(unsafe.Add(a, uint32(s)+4))
	fZ = m.G35
	f0 = m.G1
	if dh == fZ {
		gx = *(*float64)(unsafe.Add(a, uint32(s)+8))
		ao = gx
		goto f
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[13])))
	f2 = m.G36
	if dh != f2 {
		goto bN
	}
	bf = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if bf&1 != 0 {
		ao = float64(0)
		goto f
	}
	if 15 < uint32(bf) {
		goto bO
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ao = base.F64_convert_i32_s(f3 * (1 - bf&2))
	goto f
bN:
	f5 = m.Env.PyNumber_Add(m, s, f1)
	a = m.M
	p = f5
	goto ag
bO:
	ev = m.Env.PyLong_AsDouble(m, s)
	a = m.M
	if base.F64_ne(ev, float64(-1)) != 0 {
		ao = ev
		goto f
	}
	f4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f4 == 0 {
		ao = float64(-1)
		goto f
	}
	goto af
bl:
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dj
	if dj != 0 {
		h = bg
		i = c
		j = d
		k = V
		l = f
		n = e
		o = 0
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = bg
	i = c
	j = d
	k = V
	l = f
	n = e
	o = 0
	goto a
bj:
	dl = 0 - dk
	goto bk
bP:
	bl = 0
	bm = 535
	if 1073741823 < bh {
		B = bm
		C = bl
		D = e
		goto b
	}
	ds = bh + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ds
	if ds != 0 {
		B = bm
		C = bl
		D = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	B = bm
	C = bl
	D = e
	goto b
aq:
	bj = 0
	if 1073741823 < bi {
		aC = aB
		aD = bj
		goto C
	}
	dr = bi + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dr
	if dr != 0 {
		aC = aB
		aD = bj
		goto C
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	aC = aB
	aD = bj
	goto C
bg:
	dq = m.Env.PyNumber_Long(m, p)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(p)))
	if dq == 0 {
		goto bP
	}
	aB = dq
	bi = bh
	goto aq
bh:
	dp = do + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = dp
	aB = p
	bi = dp
	goto aq
bf:
	dt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dt {
		goto ar
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = du
	if du != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ar:
	ga = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[10])))
	if gb == 0 {
		goto as
	}
	gc = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[4])))
	N = Fn572(m, u, gd, 10, 0)
	a = m.M
	if N != 0 {
		goto bQ
	}
	h = 532
	i = c
	j = v
	k = u
	l = f
	n = e
	o = 0
	goto a
as:
	g = v
	G = u
	goto m
bQ:
	dv = Fn579(m, av, N)
	a = m.M
	if !(0 <= dv) {
		bq = 532
		ac = N
		aF = c
		aG = v
		aH = y
		aI = u
		aJ = f
		aK = e
		goto M
	}
	dw = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dw {
		goto at
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dx
	if dx != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
at:
	if dv == 0 {
		goto bc
	}
	goto as
bd:
	gl = m.G35
	if dy != gl {
		goto bR
	}
	gy = *(*float64)(unsafe.Add(a, uint32(g)+8))
	gm = m.Env.PyFloat_FromDouble(m, base.F64_add(gy, float64(1)))
	a = m.M
	P = gm
	goto e
be:
	dA = bn & 2
	dB = int32(uint32(bn) >> 3)
	if dB == 1 {
		goto a9
	}
	if dB != 2 {
		goto bS
	}
	eA = int64(*(*uint32)(unsafe.Add(a, uint32(g)+16)))
	eB = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	bB = eA<<30 | eB
	if dA != 0 {
		goto bT
	}
	bC = bB
bU:
	gg = m.Env.PyLong_FromLongLong(m, bC+1)
	a = m.M
	P = gg
	goto e
bS:
	gh = m.G36
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+48))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = m.T0[gj].(func(*base.Module, int32, int32) int32)(m, g, O)
	a = m.M
	P = gk
	goto e
bT:
	bC = 0 - bB
	goto bU
bR:
	gn = m.Env.PyNumber_Add(m, g, O)
	a = m.M
	P = gn
	goto e
ba:
	dD = 0 - dC
	goto bb
a8:
	h = 536
	i = Y
	j = Z
	k = aa
	l = ab
	n = e
	o = Q
	goto a
}
func Fn771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, d8, b, a4, aw, ax, a5, ay, a6, az, a7, aA, d9, ea, a8, eb int32
	var a9, ec, ba, ag, ed, aB, ee, ah, bb, aC, aD, bc, aE, bd, ef, be int32
	var eg, bf, R, eh, bg, bh, ei, ej, ek, s, u, bi, d, bj, bk, el int32
	var aF, em, S, bl, bm, en, eo, ep, bn, t, eq, er, ai, F, bo, bp int32
	var bq, br, es, et, bs, eu, aG, ev, bt, G, bu, T, U, bv, bw, c int32
	var bx, by, bz, bA, bB, bC, L, bD, bE, ew, bF, ex, aH, ey, V, bG int32
	var bH, ez, eA, eB, eC, eD, bI, v, eE, eF, aI, aJ, bJ, bK, bL, bM int32
	var W, N, bN, bO, bP, bQ, bR, bS, bT, bU, eG, eH, bV, eI, bW, eJ int32
	var e, eK, bX, eL, bY, eM, eN, q, aK, eO, eP, eQ, eR, bZ, b0, b1 int32
	var b2, eS, b3, eT, b4, eU, eV, r, eW, eX, eY, eZ, b5, b6, b7, b8 int32
	var b9, ca, aL, e0, e1, f, cb, cc, cd, aM, e2, e3, g, ce, cf, cg int32
	var e4, e5, e6, e7, ch, ci, aj, cj, ck, H, cl, cm, cn, co, cp, cq int32
	var cr, cs, ct, e8, e9, fa, fb, cu, cv, cw, fc, cx, cy, fd, fe, ff int32
	var fg, cz, fh, cA, aN, fi, cB, cC, fj, fk, fl, cD, fm, cE, aO, cF int32
	var fn, fo, aP, cG, cH, cI, fp, cJ, cK, fq, fr, fs, ft, cL, fu, cM int32
	var aQ, fv, cN, cO, fw, fx, fy, cP, fz, cQ, aR, cR, fA, fB, aS, cS int32
	var cT, cU, cV, fC, fD, aT, cW, cX, cY, cZ, c0, c1, x, y, c2, aU int32
	var fE, fF, p, c3, c4, c5, c6, c7, fG, fH, X, c8, c9, fI, fJ, z int32
	var da, db, dc, dd, de, df, aV, fK, fL, dg, dh, fM, fN, di, ak, dj int32
	var dk, dl, dm, I, dn, fO, fP, do, dp, dq, Y, al, w, fQ, fR, dr int32
	var ds, dt, Z, aa, ab, ac, am, ad, ae, du, dv, an, dw, dx, dy, dz int32
	var dA, dB, dC, dD, aW, aX, aY, aZ, a0, a1, dE, dF, O, P, Q, a2 int32
	var dG, a3, h, i, j, k, l, n, o, dH, A, J, K, B, C, D int32
	var E, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, ao, dU, dV int32
	var ap, dW, dX, aq, dY, dZ, d0, ar, fS, fT, fU, as, d1, d2, at, d3 int32
	var d4, au, d5, d6, d7, af int32
	var fV, fW int64
	var fX, fY, fZ, f0 float64
	_, _, _ = eh, ek, fU
	av = 0
	d8 = m.G0
	b = d8 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	a4 = m.G1
	fV = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fW
	if l3 == av {
		goto w
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aw < 0 {
		goto g
	}
	if aw == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto aB
	default:
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 54628
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 24710
	eh = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aD
	}
	bg = R + 5792
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bg
	if l2 < 2 {
		goto aF
	}
	bh = 3
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bh
	ei = m.G10
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_Format(m, ej, R+98279, b)
	a = m.M
d:
	at = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if at == 0 {
		goto h
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < d3 {
		goto h
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = d4
	if d4 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
h:
	au = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if au == 0 {
		goto i
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < d5 {
		goto i
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = d6
	if d6 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
i:
	d7 = m.G1
	Fn393(m, d7+54609, 3515, d7+1936)
	a = m.M
	af = 0
e:
	m.G0 = b + 96
	return af
g:
	as = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if as == 0 {
		goto d
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < d1 {
		goto d
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = d2
	if d2 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	goto d
A:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = d0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar + 54628
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar + 24710
	fS = m.G10
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_Format(m, fT, ar+98279, b+32)
	a = m.M
	goto g
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bi = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bi {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bi + 1
aH:
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bj {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bj + 1
aI:
	bk = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[5])))
	aF = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[16])))
	em = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, el, aF, em)
	a = m.M
	if S == 0 {
		goto aJ
	}
	bl = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bl {
		t = S
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bl + 1
	t = S
B:
	eq = *(*int32)(unsafe.Add(a, uint32(t)+4))
	er = m.G43
	if eq != er {
		goto aK
	}
	ai = *(*int32)(unsafe.Add(a, uint32(t)+8))
	F = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bo {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bo + 1
aL:
	bp = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bp {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bp + 1
aM:
	bq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bq {
		goto C
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = br
	if br != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
C:
	es = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	et = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[17])))
	if bs == 0 {
		goto aN
	}
	G = bs
	bu = b + 64
	T = ai
	U = F
	bv = 2
aO:
	bw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bw {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bw + 1
aP:
	c = m.Env.PyObject_Vectorcall(m, T, bu, bv, G)
	a = m.M
	if U == 0 {
		goto j
	}
	bx = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bx {
		goto j
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = by
	if by != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
j:
	bz = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bz {
		goto D
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bA
	if bA != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
D:
	bB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bB {
		goto E
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bC
	if bC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
E:
	L = 0
	if c == L {
		dG = L
		goto F
	}
	bD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bD {
		goto G
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bE
	if bE != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
G:
	ew = m.G5
	if s != ew {
		e = s
		goto H
	}
	bF = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[5])))
	aH = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[18])))
	ey = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, ex, aH, ey)
	a = m.M
	if V == 0 {
		goto aQ
	}
	bG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bG {
		v = V
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bG + 1
	v = V
I:
	eE = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eF = m.G43
	if eE == eF {
		goto aR
	}
	W = v
	N = 0
	bN = b + 68
	bO = -2147483648
aS:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	bQ = Fn404(m, W, bN, bO)
	a = m.M
	if N == bP {
		goto k
	}
	bR = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bR {
		goto k
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bS
	if bS != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
k:
	bT = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bT {
		goto J
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bU
	if bU != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
J:
	eG = m.G5
	if bQ != 0 {
		goto aT
	}
	O = eG
	P = 0
	Q = 3520
c:
	a2 = 0
	h = c
	i = O
	j = a2
	k = P
	l = a2
	n = Q
	o = a2
a:
	dH = m.G1
	Fn393(m, dH+54609, n, dH+1936)
	a = m.M
	A = 0
	J = h
	K = i
	B = j
	C = k
	D = l
	E = o
f:
	if B == 0 {
		goto l
	}
	dI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dI {
		goto l
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dJ
	if dJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	if D == 0 {
		goto m
	}
	dK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dK {
		goto m
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dL
	if dL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	if E == 0 {
		goto n
	}
	dM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dM {
		goto n
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dN
	if dN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	if C == 0 {
		goto o
	}
	dO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dO {
		goto o
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dP
	if dP != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
o:
	dQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dQ {
		goto K
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dR
	if dR != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
K:
	dS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dS {
		goto L
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dT
	if dT != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
L:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ao == 0 {
		goto p
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dU {
		goto p
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dV
	if dV != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
p:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ap == 0 {
		goto q
	}
	dW = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dW {
		goto q
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dX
	if dX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
q:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aq == 0 {
		af = A
		goto e
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dY {
		af = A
		goto e
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dZ
	if dZ != 0 {
		af = A
		goto e
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	af = A
	goto e
w:
	switch l2 + -2 {
	case 0:
		aC = av
		goto M
	case 1:
		goto aU
	default:
		goto aC
	}
x:
	aA = 0
	d9 = m.G1
	ea = Fn529(m, l3, l1+l2<<2, b+64, aA, b+80, l2, aw, d9+54628, aA)
	a = m.M
	if ea < aA {
		goto g
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a8 != 0 {
		ag = a8
		goto aV
	}
	eb = m.G5
	a9 = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < a9 {
		goto aW
	}
	ec = m.G5
	*(*int32)(unsafe.Add(a, uint32(ec))) = a9 + 1
aW:
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ba
	ag = ba
aV:
	if 1 < uint32(l2) {
		s = ag
		goto b
	}
	ed = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if ed == 0 {
		d0 = l2
		goto A
	}
	aB = l2 + 1
	if aB == 2 {
		s = ag
		goto b
	}
	ee = *(*int32)(unsafe.Add(a, uint32(b+80+aB<<2)))
	if ee == 0 {
		d0 = aB
		goto A
	}
	s = ag
	goto b
y:
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a7 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a7 + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = az
	goto x
z:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a6 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a6 + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ay
	goto y
aB:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a5 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a5 + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ax
	goto z
M:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bc {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bc + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	bd = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bd {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bd + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aE
	if aC != 0 {
		s = aC
		goto b
	}
	ef = m.G5
	be = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < be {
		goto a2
	}
	eg = m.G5
	*(*int32)(unsafe.Add(a, uint32(eg))) = be + 1
a2:
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bf
	s = bf
	goto b
aU:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bb {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bb + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ah
	aC = ah
	goto M
aD:
	bg = R + 6863
	goto aE
aF:
	bh = 2
	goto aG
F:
	a3 = 0
	h = u
	i = s
	j = a3
	k = dG
	l = a3
	n = 3517
	o = a3
	goto a
N:
	dG = 0
	goto F
aJ:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto a4
	}
	en = m.G11
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = m.Env.PyErr_GivenExceptionMatches(m, bm, eo)
	a = m.M
	if ep == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a4:
	bn = Fn415(m, aF)
	a = m.M
	if bn == 0 {
		goto N
	}
	t = bn
	goto B
O:
	O = dF
	P = L
	Q = 3520
	goto c
P:
	h = c
	i = e
	j = x
	k = dE
	l = y
	n = 3534
	o = 0
	goto a
r:
	h = aX
	i = aY
	j = aW
	k = aZ
	l = a0
	n = a1
	o = 0
	goto a
Q:
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
	aW = dy
	aX = dA
	aY = dB
	aZ = 0
	a0 = dC
	a1 = dD
	goto r
R:
	du = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < du {
		goto S
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dv
	if dv != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
S:
	an = 0
	if aa == an {
		aW = Z
		aX = ab
		aY = ac
		aZ = an
		a0 = ad
		a1 = ae
		goto r
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dw {
		aW = Z
		aX = ab
		aY = ac
		aZ = an
		a0 = ad
		a1 = ae
		goto r
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dx
	if dx != 0 {
		h = ab
		i = ac
		j = Z
		k = an
		l = ad
		n = ae
		o = 0
		goto a
	}
	dy = Z
	dz = aa
	dA = ab
	dB = ac
	dC = ad
	dD = ae
	goto Q
T:
	c2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c2 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c2 + 1
a5:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aU
	fE = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	p = m.Env.PyObject_VectorcallMethod(m, fF, b+64, int32(-2147483647), aU)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c3 {
		goto U
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c4
	if c4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
U:
	if p == 0 {
		dE = aU
		goto P
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c5 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = c5 + 1
a6:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c6 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c6 + 1
a7:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c7
	fG = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	X = m.Env.PyObject_VectorcallMethod(m, fH, b+64, int32(-2147483647), c7)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c8 {
		goto V
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c9
	if c9 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
V:
	if X != 0 {
		goto a8
	}
	Z = x
	aa = p
	ab = c
	ac = e
	am = p
	ad = y
	ae = 3534
	goto R
W:
	h = c
	i = e
	j = f
	k = c1
	l = g
	n = 3527
	o = 0
	goto a
X:
	if ct != 0 {
		goto a9
	}
	e8 = m.G31
	if g == e8 {
		goto Y
	}
	e9 = m.G30
	if g == e9 {
		goto Y
	}
	fa = m.G5
	if g != fa {
		goto ba
	}
Y:
	fb = m.G31
	cw = base.B2i32(g == fb)
bb:
	if cw == 0 {
		x = f
		y = g
		goto T
	}
a9:
	fc = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[9])))
	if g == cx {
		goto bc
	}
	cy = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fd = m.G36
	if cy != fd {
		goto bd
	}
	fe = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fe&-6 != 8 {
		goto s
	}
	ff = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aN = base.B2i32(ff == 1)
Z:
	if aN == 0 {
		goto s
	}
bc:
	fi = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[11])))
	if f == cB {
		goto be
	}
	cC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fj = m.G36
	if cC != fj {
		goto bf
	}
	fk = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aO = fk & 1
aa:
	if aO == 0 {
		goto s
	}
be:
	cF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cF {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cF + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	fn = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	aP = 0
	cG = m.Env.PyObject_VectorcallMethod(m, fo, b+64, int32(-2147483646), aP)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cH {
		goto ab
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cI
	if cI != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ab:
	if cG == 0 {
		goto bh
	}
	A = cG
	J = c
	K = e
	B = f
	C = aP
	D = g
	E = 0
	goto f
ac:
	Z = cp
	aa = 0
	ab = u
	ac = s
	am = cq
	ad = cr
	ae = cs
	goto R
bi:
	co = 0
	cp = co
	cq = t
	cr = co
	cs = 3517
	goto ac
aN:
	cm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cm {
		goto ad
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cn
	if cn != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ad:
	cp = 0
	cq = ai
	cr = 0
	cs = 3517
	goto ac
aK:
	eu = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aG
	ev = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[17])))
	if bt == aG {
		goto bi
	}
	G = bt
	bu = b + 68
	T = t
	U = aG
	bv = -2147483647
	goto aO
H:
	eK = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[21])))
	eL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(eL)+72))
	if bY == 0 {
		goto bj
	}
	eM = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, d, bX)
	a = m.M
	q = eM
bk:
	aK = 3522
	if q == 0 {
		O = e
		P = L
		Q = aK
		goto c
	}
	eO = m.G31
	if q == eO {
		goto ae
	}
	eP = m.G30
	if q == eP {
		goto ae
	}
	eQ = m.G5
	if q != eQ {
		goto bl
	}
ae:
	eR = m.G31
	b0 = base.B2i32(q == eR)
bm:
	b1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b1 {
		goto af
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b2
	if b2 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
af:
	if b0 != 0 {
		goto ag
	}
	eS = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[21])))
	eT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(eT)+72))
	if b4 == 0 {
		goto bn
	}
	eU = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, c, b3)
	a = m.M
	r = eU
bo:
	if r == 0 {
		O = e
		P = L
		Q = aK
		goto c
	}
	eW = m.G31
	if r == eW {
		goto ah
	}
	eX = m.G30
	if r == eX {
		goto ah
	}
	eY = m.G5
	if r != eY {
		goto bp
	}
ah:
	eZ = m.G31
	b6 = base.B2i32(r == eZ)
bq:
	b7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b7 {
		goto ai
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b8
	if b8 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ai:
	if b6 != 0 {
		goto ag
	}
	b9 = 0
	x = b9
	y = b9
	goto T
aQ:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto br
	}
	ez = m.G11
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = m.G5
	eC = m.Env.PyErr_GivenExceptionMatches(m, bH, eA)
	a = m.M
	if eC == 0 {
		dF = eB
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
br:
	eD = m.G5
	bI = Fn415(m, aH)
	a = m.M
	if bI == 0 {
		dF = eD
		goto O
	}
	v = bI
	goto I
aR:
	aI = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bJ {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bJ + 1
bs:
	bK = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bK {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bK + 1
bt:
	bL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bL {
		goto aj
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bM
	if bM != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aj:
	W = aI
	N = aJ
	bN = b + 64
	bO = 1
	goto aS
aT:
	eH = m.G5
	bV = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < bV {
		goto ak
	}
	eI = m.G5
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = bW
	if bW != 0 {
		goto ak
	}
	eJ = m.G5
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
ak:
	e = bQ
	goto H
bj:
	eN = m.Env.PyObject_GetAttr(m, d, bX)
	a = m.M
	q = eN
	goto bk
al:
	cj = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cj {
		O = e
		P = L
		Q = aK
		goto c
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ck
	H = 0
	cl = 3522
	if ck == H {
		dy = H
		dz = aj
		dA = c
		dB = e
		dC = H
		dD = cl
		goto Q
	}
	h = c
	i = e
	j = H
	k = H
	l = H
	n = cl
	o = H
	goto a
bl:
	bZ = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if bZ < 0 {
		aj = q
		goto al
	}
	b0 = bZ
	goto bm
ag:
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ca {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ca + 1
bu:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aL
	e0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	f = m.Env.PyObject_VectorcallMethod(m, e1, b+64, int32(-2147483647), aL)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cb {
		goto am
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cc
	if cc != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
am:
	if f != 0 {
		goto bv
	}
	O = e
	P = aL
	Q = 3525
	goto c
bn:
	eV = m.Env.PyObject_GetAttr(m, c, b3)
	a = m.M
	r = eV
	goto bo
bp:
	b5 = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if b5 < 0 {
		aj = r
		goto al
	}
	b6 = b5
	goto bq
bv:
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cd {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cd + 1
bw:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aM
	e2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	g = m.Env.PyObject_VectorcallMethod(m, e3, b+64, int32(-2147483647), aM)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ce {
		goto an
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cf
	if cf != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
an:
	if g == 0 {
		cg = 0
		h = c
		i = e
		j = f
		k = aM
		l = cg
		n = 3526
		o = cg
		goto a
	}
	e4 = m.G31
	if f == e4 {
		goto ao
	}
	e5 = m.G30
	if f == e5 {
		goto ao
	}
	e6 = m.G5
	if f != e6 {
		goto bx
	}
ao:
	e7 = m.G31
	ct = base.B2i32(f == e7)
	goto X
bx:
	ch = 0
	ci = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if ch <= ci {
		ct = ci
		goto X
	}
	c1 = ch
	goto W
ba:
	cu = 0
	cv = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if cv < cu {
		c1 = cu
		goto W
	}
	cw = cv
	goto bb
ap:
	h = c
	i = e
	j = f
	k = c0
	l = g
	n = 3528
	o = 0
	goto a
s:
	fp = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[9])))
	if f == cJ {
		goto by
	}
	cK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fq = m.G36
	if cK != fq {
		goto bz
	}
	fr = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fr&-6 != 8 {
		goto t
	}
	fs = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aQ = base.B2i32(fs == 1)
aq:
	if aQ == 0 {
		goto t
	}
by:
	fv = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[11])))
	if g == cN {
		goto bA
	}
	cO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fw = m.G36
	if cO != fw {
		goto bB
	}
	fx = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aR = fx & 1
ar:
	if aR == 0 {
		goto t
	}
bA:
	cR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cR {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cR + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	fA = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aS = 0
	cS = m.Env.PyObject_VectorcallMethod(m, fB, b+64, int32(-2147483646), aS)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cT {
		goto as
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cU
	if cU != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
as:
	if cS == 0 {
		goto bD
	}
	A = cS
	J = c
	K = e
	B = f
	C = aS
	D = g
	E = 0
	goto f
bd:
	fg = m.G35
	if cy == fg {
		fX = *(*float64)(unsafe.Add(a, uint32(g)+8))
		aN = base.F64_eq(fX, float64(1))
		goto Z
	}
	cz = 0
	fh = m.Env.PyObject_RichCompare(m, g, cx, int32(2))
	a = m.M
	cA = Fn428(m, fh)
	a = m.M
	if cA < cz {
		c0 = cz
		goto ap
	}
	aN = cA
	goto Z
bf:
	fl = m.G35
	if cC == fl {
		fY = *(*float64)(unsafe.Add(a, uint32(f)+8))
		aO = base.F64_eq(fY, float64(0))
		goto aa
	}
	cD = 0
	fm = m.Env.PyObject_RichCompare(m, f, cB, int32(2))
	a = m.M
	cE = Fn428(m, fm)
	a = m.M
	if cE < cD {
		c0 = cD
		goto ap
	}
	aO = cE
	goto aa
bh:
	h = c
	i = e
	j = f
	k = aP
	l = g
	n = 3529
	o = 0
	goto a
at:
	h = c
	i = e
	j = f
	k = cZ
	l = g
	n = 3530
	o = 0
	goto a
t:
	cV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cV {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cV + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	aT = 0
	cW = m.Env.PyObject_VectorcallMethod(m, fD, b+64, int32(-2147483645), aT)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cX {
		goto au
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cY
	if cY != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
au:
	if cW == 0 {
		goto bF
	}
	A = cW
	J = c
	K = e
	B = f
	C = aT
	D = g
	E = 0
	goto f
bz:
	ft = m.G35
	if cK == ft {
		fZ = *(*float64)(unsafe.Add(a, uint32(f)+8))
		aQ = base.F64_eq(fZ, float64(1))
		goto aq
	}
	cL = 0
	fu = m.Env.PyObject_RichCompare(m, f, cJ, int32(2))
	a = m.M
	cM = Fn428(m, fu)
	a = m.M
	if cM < cL {
		cZ = cL
		goto at
	}
	aQ = cM
	goto aq
bB:
	fy = m.G35
	if cO == fy {
		f0 = *(*float64)(unsafe.Add(a, uint32(g)+8))
		aR = base.F64_eq(f0, float64(0))
		goto ar
	}
	cP = 0
	fz = m.Env.PyObject_RichCompare(m, g, cN, int32(2))
	a = m.M
	cQ = Fn428(m, fz)
	a = m.M
	if cQ < cP {
		cZ = cP
		goto at
	}
	aR = cQ
	goto ar
bD:
	h = c
	i = e
	j = f
	k = aS
	l = g
	n = 3531
	o = 0
	goto a
bF:
	h = c
	i = e
	j = f
	k = aT
	l = g
	n = 3532
	o = 0
	goto a
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	fI = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	z = m.Env.PyObject_VectorcallMethod(m, fJ, b+64, int32(-2147483646), int32(0))
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < da {
		goto av
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = db
	if db != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
av:
	dc = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dc {
		goto aw
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dd
	if dd != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aw:
	de = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < de {
		goto ax
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = df
	if df != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ax:
	if z == 0 {
		dE = 0
		goto P
	}
	aV = 0
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[11])))
	dg = Fn551(m, z, fL, aV)
	a = m.M
	if !(aV <= dg) {
		h = c
		i = e
		j = x
		k = aV
		l = y
		n = 3535
		o = z
		goto a
	}
	if dg != 0 {
		goto bG
	}
	I = z
u:
	dn = 0
	fO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[25])))
	do = Fn551(m, I, fP, -1)
	a = m.M
	if dn <= do {
		goto bH
	}
	h = c
	i = e
	j = x
	k = dn
	l = y
	n = 3538
	o = I
	goto a
bG:
	dh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dh {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dh + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	fM = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	di = 0
	ak = m.Env.PyObject_VectorcallMethod(m, fN, b+64, int32(-2147483646), di)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dj {
		goto ay
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dk
	if dk != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ay:
	if ak == 0 {
		h = c
		i = e
		j = x
		k = di
		l = y
		n = 3536
		o = z
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dl {
		I = ak
		goto u
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dm
	if dm != 0 {
		I = ak
		goto u
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	I = ak
	goto u
bH:
	if do == 0 {
		goto bJ
	}
	dp = *(*int32)(unsafe.Add(a, uint32(c)))
	if dp < 1073741824 {
		Y = c
		al = dp
		goto az
	}
	w = c
v:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	fQ = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	dr = m.Env.PyObject_VectorcallMethod(m, fR, b+64, int32(-2147483646), int32(0))
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ds {
		goto aA
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dt
	if dt != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aA:
	if dr == 0 {
		goto bK
	}
	A = dr
	J = c
	K = e
	B = x
	C = w
	D = y
	E = I
	goto f
az:
	*(*int32)(unsafe.Add(a, uint32(Y))) = al + 1
	if 1073741822 < al {
		w = Y
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = al + 2
	w = Y
	goto v
bJ:
	dq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dq {
		w = d
		goto v
	}
	Y = d
	al = dq
	goto az
bK:
	h = c
	i = e
	j = x
	k = w
	l = y
	n = 3543
	o = I
	goto a
}
func Fn772(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, d8, b, a4, aw, ax, a5, ay, a6, az, a7, aA, d9, ea, a8, eb int32
	var a9, ec, ba, ag, ed, aB, ee, ah, bb, aC, aD, bc, aE, bd, ef, be int32
	var eg, bf, R, eh, bg, bh, ei, ej, ek, s, u, bi, d, bj, bk, el int32
	var aF, em, S, bl, bm, en, eo, ep, bn, t, eq, er, ai, F, bo, bp int32
	var bq, br, es, et, bs, eu, aG, ev, bt, G, bu, T, U, bv, bw, c int32
	var bx, by, bz, bA, bB, bC, L, bD, bE, ew, bF, ex, aH, ey, V, bG int32
	var bH, ez, eA, eB, eC, eD, bI, v, eE, eF, aI, aJ, bJ, bK, bL, bM int32
	var W, N, bN, bO, bP, bQ, bR, bS, bT, bU, eG, eH, bV, eI, bW, eJ int32
	var e, eK, bX, eL, bY, eM, eN, q, aK, eO, eP, eQ, eR, bZ, b0, b1 int32
	var b2, eS, b3, eT, b4, eU, eV, r, eW, eX, eY, eZ, b5, b6, b7, b8 int32
	var b9, ca, aL, e0, e1, f, cb, cc, cd, aM, e2, e3, g, ce, cf, cg int32
	var e4, e5, e6, e7, ch, ci, aj, cj, ck, H, cl, cm, cn, co, cp, cq int32
	var cr, cs, ct, e8, e9, fa, fb, cu, cv, cw, fc, cx, cy, fd, fe, ff int32
	var fg, cz, fh, cA, aN, fi, cB, cC, fj, fk, fl, cD, fm, cE, aO, cF int32
	var fn, fo, aP, cG, cH, cI, fp, cJ, cK, fq, fr, fs, ft, cL, fu, cM int32
	var aQ, fv, cN, cO, fw, fx, fy, cP, fz, cQ, aR, cR, fA, fB, aS, cS int32
	var cT, cU, cV, fC, fD, aT, cW, cX, cY, cZ, c0, c1, x, y, c2, aU int32
	var fE, fF, p, c3, c4, c5, c6, c7, fG, fH, X, c8, c9, fI, fJ, z int32
	var da, db, dc, dd, de, df, aV, fK, fL, dg, dh, fM, fN, di, ak, dj int32
	var dk, dl, dm, I, dn, fO, fP, do, dp, dq, Y, al, w, fQ, fR, dr int32
	var ds, dt, Z, aa, ab, ac, am, ad, ae, du, dv, an, dw, dx, dy, dz int32
	var dA, dB, dC, dD, aW, aX, aY, aZ, a0, a1, dE, dF, O, P, Q, a2 int32
	var dG, a3, h, i, j, k, l, n, o, dH, A, J, K, B, C, D int32
	var E, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, ao, dU, dV int32
	var ap, dW, dX, aq, dY, dZ, d0, ar, fS, fT, fU, as, d1, d2, at, d3 int32
	var d4, au, d5, d6, d7, af int32
	var fV, fW int64
	var fX, fY, fZ, f0 float64
	_, _, _ = eh, ek, fU
	av = 0
	d8 = m.G0
	b = d8 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	a4 = m.G1
	fV = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fW
	if l3 == av {
		goto w
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aw < 0 {
		goto g
	}
	if aw == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto aB
	default:
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 54682
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 24710
	eh = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aD
	}
	bg = R + 5792
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bg
	if l2 < 2 {
		goto aF
	}
	bh = 3
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bh
	ei = m.G10
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_Format(m, ej, R+98279, b)
	a = m.M
d:
	at = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if at == 0 {
		goto h
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < d3 {
		goto h
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = d4
	if d4 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
h:
	au = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if au == 0 {
		goto i
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < d5 {
		goto i
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = d6
	if d6 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
i:
	d7 = m.G1
	Fn393(m, d7+54663, 3545, d7+1936)
	a = m.M
	af = 0
e:
	m.G0 = b + 96
	return af
g:
	as = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if as == 0 {
		goto d
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < d1 {
		goto d
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = d2
	if d2 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	goto d
A:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = d0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar + 54682
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar + 24710
	fS = m.G10
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_Format(m, fT, ar+98279, b+32)
	a = m.M
	goto g
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bi = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bi {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bi + 1
aH:
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bj {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bj + 1
aI:
	bk = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[5])))
	aF = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[16])))
	em = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, el, aF, em)
	a = m.M
	if S == 0 {
		goto aJ
	}
	bl = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bl {
		t = S
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bl + 1
	t = S
B:
	eq = *(*int32)(unsafe.Add(a, uint32(t)+4))
	er = m.G43
	if eq != er {
		goto aK
	}
	ai = *(*int32)(unsafe.Add(a, uint32(t)+8))
	F = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bo {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bo + 1
aL:
	bp = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bp {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bp + 1
aM:
	bq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bq {
		goto C
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = br
	if br != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
C:
	es = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	et = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[17])))
	if bs == 0 {
		goto aN
	}
	G = bs
	bu = b + 64
	T = ai
	U = F
	bv = 2
aO:
	bw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bw {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bw + 1
aP:
	c = m.Env.PyObject_Vectorcall(m, T, bu, bv, G)
	a = m.M
	if U == 0 {
		goto j
	}
	bx = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bx {
		goto j
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = by
	if by != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
j:
	bz = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bz {
		goto D
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bA
	if bA != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
D:
	bB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bB {
		goto E
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bC
	if bC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
E:
	L = 0
	if c == L {
		dG = L
		goto F
	}
	bD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bD {
		goto G
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bE
	if bE != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
G:
	ew = m.G5
	if s != ew {
		e = s
		goto H
	}
	bF = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[5])))
	aH = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[18])))
	ey = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, ex, aH, ey)
	a = m.M
	if V == 0 {
		goto aQ
	}
	bG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bG {
		v = V
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bG + 1
	v = V
I:
	eE = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eF = m.G43
	if eE == eF {
		goto aR
	}
	W = v
	N = 0
	bN = b + 68
	bO = -2147483648
aS:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	bQ = Fn404(m, W, bN, bO)
	a = m.M
	if N == bP {
		goto k
	}
	bR = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bR {
		goto k
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bS
	if bS != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
k:
	bT = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bT {
		goto J
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bU
	if bU != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
J:
	eG = m.G5
	if bQ != 0 {
		goto aT
	}
	O = eG
	P = 0
	Q = 3550
c:
	a2 = 0
	h = c
	i = O
	j = a2
	k = P
	l = a2
	n = Q
	o = a2
a:
	dH = m.G1
	Fn393(m, dH+54663, n, dH+1936)
	a = m.M
	A = 0
	J = h
	K = i
	B = j
	C = k
	D = l
	E = o
f:
	if B == 0 {
		goto l
	}
	dI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dI {
		goto l
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dJ
	if dJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	if D == 0 {
		goto m
	}
	dK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dK {
		goto m
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dL
	if dL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	if E == 0 {
		goto n
	}
	dM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dM {
		goto n
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dN
	if dN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	if C == 0 {
		goto o
	}
	dO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dO {
		goto o
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dP
	if dP != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
o:
	dQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dQ {
		goto K
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dR
	if dR != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
K:
	dS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dS {
		goto L
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dT
	if dT != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
L:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ao == 0 {
		goto p
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dU {
		goto p
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dV
	if dV != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
p:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ap == 0 {
		goto q
	}
	dW = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dW {
		goto q
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dX
	if dX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
q:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aq == 0 {
		af = A
		goto e
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dY {
		af = A
		goto e
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dZ
	if dZ != 0 {
		af = A
		goto e
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	af = A
	goto e
w:
	switch l2 + -2 {
	case 0:
		aC = av
		goto M
	case 1:
		goto aU
	default:
		goto aC
	}
x:
	aA = 0
	d9 = m.G1
	ea = Fn529(m, l3, l1+l2<<2, b+64, aA, b+80, l2, aw, d9+54682, aA)
	a = m.M
	if ea < aA {
		goto g
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a8 != 0 {
		ag = a8
		goto aV
	}
	eb = m.G5
	a9 = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < a9 {
		goto aW
	}
	ec = m.G5
	*(*int32)(unsafe.Add(a, uint32(ec))) = a9 + 1
aW:
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ba
	ag = ba
aV:
	if 1 < uint32(l2) {
		s = ag
		goto b
	}
	ed = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if ed == 0 {
		d0 = l2
		goto A
	}
	aB = l2 + 1
	if aB == 2 {
		s = ag
		goto b
	}
	ee = *(*int32)(unsafe.Add(a, uint32(b+80+aB<<2)))
	if ee == 0 {
		d0 = aB
		goto A
	}
	s = ag
	goto b
y:
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a7 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a7 + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = az
	goto x
z:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a6 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a6 + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ay
	goto y
aB:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a5 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a5 + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ax
	goto z
M:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bc {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bc + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	bd = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bd {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bd + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aE
	if aC != 0 {
		s = aC
		goto b
	}
	ef = m.G5
	be = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < be {
		goto a2
	}
	eg = m.G5
	*(*int32)(unsafe.Add(a, uint32(eg))) = be + 1
a2:
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bf
	s = bf
	goto b
aU:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bb {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bb + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ah
	aC = ah
	goto M
aD:
	bg = R + 6863
	goto aE
aF:
	bh = 2
	goto aG
F:
	a3 = 0
	h = u
	i = s
	j = a3
	k = dG
	l = a3
	n = 3547
	o = a3
	goto a
N:
	dG = 0
	goto F
aJ:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto a4
	}
	en = m.G11
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = m.Env.PyErr_GivenExceptionMatches(m, bm, eo)
	a = m.M
	if ep == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a4:
	bn = Fn415(m, aF)
	a = m.M
	if bn == 0 {
		goto N
	}
	t = bn
	goto B
O:
	O = dF
	P = L
	Q = 3550
	goto c
P:
	h = c
	i = e
	j = x
	k = dE
	l = y
	n = 3564
	o = 0
	goto a
r:
	h = aX
	i = aY
	j = aW
	k = aZ
	l = a0
	n = a1
	o = 0
	goto a
Q:
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
	aW = dy
	aX = dA
	aY = dB
	aZ = 0
	a0 = dC
	a1 = dD
	goto r
R:
	du = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < du {
		goto S
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dv
	if dv != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
S:
	an = 0
	if aa == an {
		aW = Z
		aX = ab
		aY = ac
		aZ = an
		a0 = ad
		a1 = ae
		goto r
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dw {
		aW = Z
		aX = ab
		aY = ac
		aZ = an
		a0 = ad
		a1 = ae
		goto r
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dx
	if dx != 0 {
		h = ab
		i = ac
		j = Z
		k = an
		l = ad
		n = ae
		o = 0
		goto a
	}
	dy = Z
	dz = aa
	dA = ab
	dB = ac
	dC = ad
	dD = ae
	goto Q
T:
	c2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c2 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c2 + 1
a5:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aU
	fE = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	p = m.Env.PyObject_VectorcallMethod(m, fF, b+64, int32(-2147483647), aU)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c3 {
		goto U
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c4
	if c4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
U:
	if p == 0 {
		dE = aU
		goto P
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c5 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = c5 + 1
a6:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c6 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c6 + 1
a7:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c7
	fG = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	X = m.Env.PyObject_VectorcallMethod(m, fH, b+64, int32(-2147483647), c7)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c8 {
		goto V
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c9
	if c9 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
V:
	if X != 0 {
		goto a8
	}
	Z = x
	aa = p
	ab = c
	ac = e
	am = p
	ad = y
	ae = 3564
	goto R
W:
	h = c
	i = e
	j = f
	k = c1
	l = g
	n = 3557
	o = 0
	goto a
X:
	if ct != 0 {
		goto a9
	}
	e8 = m.G31
	if g == e8 {
		goto Y
	}
	e9 = m.G30
	if g == e9 {
		goto Y
	}
	fa = m.G5
	if g != fa {
		goto ba
	}
Y:
	fb = m.G31
	cw = base.B2i32(g == fb)
bb:
	if cw == 0 {
		x = f
		y = g
		goto T
	}
a9:
	fc = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[9])))
	if g == cx {
		goto bc
	}
	cy = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fd = m.G36
	if cy != fd {
		goto bd
	}
	fe = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fe&-6 != 8 {
		goto s
	}
	ff = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aN = base.B2i32(ff == 1)
Z:
	if aN == 0 {
		goto s
	}
bc:
	fi = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[11])))
	if f == cB {
		goto be
	}
	cC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fj = m.G36
	if cC != fj {
		goto bf
	}
	fk = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aO = fk & 1
aa:
	if aO == 0 {
		goto s
	}
be:
	cF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cF {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cF + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	fn = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	aP = 0
	cG = m.Env.PyObject_VectorcallMethod(m, fo, b+64, int32(-2147483646), aP)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cH {
		goto ab
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cI
	if cI != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ab:
	if cG == 0 {
		goto bh
	}
	A = cG
	J = c
	K = e
	B = f
	C = aP
	D = g
	E = 0
	goto f
ac:
	Z = cp
	aa = 0
	ab = u
	ac = s
	am = cq
	ad = cr
	ae = cs
	goto R
bi:
	co = 0
	cp = co
	cq = t
	cr = co
	cs = 3547
	goto ac
aN:
	cm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cm {
		goto ad
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cn
	if cn != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ad:
	cp = 0
	cq = ai
	cr = 0
	cs = 3547
	goto ac
aK:
	eu = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aG
	ev = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[17])))
	if bt == aG {
		goto bi
	}
	G = bt
	bu = b + 68
	T = t
	U = aG
	bv = -2147483647
	goto aO
H:
	eK = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[21])))
	eL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(eL)+72))
	if bY == 0 {
		goto bj
	}
	eM = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, d, bX)
	a = m.M
	q = eM
bk:
	aK = 3552
	if q == 0 {
		O = e
		P = L
		Q = aK
		goto c
	}
	eO = m.G31
	if q == eO {
		goto ae
	}
	eP = m.G30
	if q == eP {
		goto ae
	}
	eQ = m.G5
	if q != eQ {
		goto bl
	}
ae:
	eR = m.G31
	b0 = base.B2i32(q == eR)
bm:
	b1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b1 {
		goto af
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b2
	if b2 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
af:
	if b0 != 0 {
		goto ag
	}
	eS = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[21])))
	eT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(eT)+72))
	if b4 == 0 {
		goto bn
	}
	eU = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, c, b3)
	a = m.M
	r = eU
bo:
	if r == 0 {
		O = e
		P = L
		Q = aK
		goto c
	}
	eW = m.G31
	if r == eW {
		goto ah
	}
	eX = m.G30
	if r == eX {
		goto ah
	}
	eY = m.G5
	if r != eY {
		goto bp
	}
ah:
	eZ = m.G31
	b6 = base.B2i32(r == eZ)
bq:
	b7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b7 {
		goto ai
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b8
	if b8 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ai:
	if b6 != 0 {
		goto ag
	}
	b9 = 0
	x = b9
	y = b9
	goto T
aQ:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto br
	}
	ez = m.G11
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = m.G5
	eC = m.Env.PyErr_GivenExceptionMatches(m, bH, eA)
	a = m.M
	if eC == 0 {
		dF = eB
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
br:
	eD = m.G5
	bI = Fn415(m, aH)
	a = m.M
	if bI == 0 {
		dF = eD
		goto O
	}
	v = bI
	goto I
aR:
	aI = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bJ {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bJ + 1
bs:
	bK = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bK {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bK + 1
bt:
	bL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bL {
		goto aj
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bM
	if bM != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aj:
	W = aI
	N = aJ
	bN = b + 64
	bO = 1
	goto aS
aT:
	eH = m.G5
	bV = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < bV {
		goto ak
	}
	eI = m.G5
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = bW
	if bW != 0 {
		goto ak
	}
	eJ = m.G5
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
ak:
	e = bQ
	goto H
bj:
	eN = m.Env.PyObject_GetAttr(m, d, bX)
	a = m.M
	q = eN
	goto bk
al:
	cj = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cj {
		O = e
		P = L
		Q = aK
		goto c
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ck
	H = 0
	cl = 3552
	if ck == H {
		dy = H
		dz = aj
		dA = c
		dB = e
		dC = H
		dD = cl
		goto Q
	}
	h = c
	i = e
	j = H
	k = H
	l = H
	n = cl
	o = H
	goto a
bl:
	bZ = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if bZ < 0 {
		aj = q
		goto al
	}
	b0 = bZ
	goto bm
ag:
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ca {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ca + 1
bu:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aL
	e0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	f = m.Env.PyObject_VectorcallMethod(m, e1, b+64, int32(-2147483647), aL)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cb {
		goto am
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cc
	if cc != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
am:
	if f != 0 {
		goto bv
	}
	O = e
	P = aL
	Q = 3555
	goto c
bn:
	eV = m.Env.PyObject_GetAttr(m, c, b3)
	a = m.M
	r = eV
	goto bo
bp:
	b5 = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if b5 < 0 {
		aj = r
		goto al
	}
	b6 = b5
	goto bq
bv:
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cd {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cd + 1
bw:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aM
	e2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	g = m.Env.PyObject_VectorcallMethod(m, e3, b+64, int32(-2147483647), aM)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ce {
		goto an
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cf
	if cf != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
an:
	if g == 0 {
		cg = 0
		h = c
		i = e
		j = f
		k = aM
		l = cg
		n = 3556
		o = cg
		goto a
	}
	e4 = m.G31
	if f == e4 {
		goto ao
	}
	e5 = m.G30
	if f == e5 {
		goto ao
	}
	e6 = m.G5
	if f != e6 {
		goto bx
	}
ao:
	e7 = m.G31
	ct = base.B2i32(f == e7)
	goto X
bx:
	ch = 0
	ci = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if ch <= ci {
		ct = ci
		goto X
	}
	c1 = ch
	goto W
ba:
	cu = 0
	cv = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if cv < cu {
		c1 = cu
		goto W
	}
	cw = cv
	goto bb
ap:
	h = c
	i = e
	j = f
	k = c0
	l = g
	n = 3558
	o = 0
	goto a
s:
	fp = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[9])))
	if f == cJ {
		goto by
	}
	cK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fq = m.G36
	if cK != fq {
		goto bz
	}
	fr = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fr&-6 != 8 {
		goto t
	}
	fs = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aQ = base.B2i32(fs == 1)
aq:
	if aQ == 0 {
		goto t
	}
by:
	fv = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[11])))
	if g == cN {
		goto bA
	}
	cO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fw = m.G36
	if cO != fw {
		goto bB
	}
	fx = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aR = fx & 1
ar:
	if aR == 0 {
		goto t
	}
bA:
	cR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cR {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cR + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	fA = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aS = 0
	cS = m.Env.PyObject_VectorcallMethod(m, fB, b+64, int32(-2147483646), aS)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cT {
		goto as
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cU
	if cU != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
as:
	if cS == 0 {
		goto bD
	}
	A = cS
	J = c
	K = e
	B = f
	C = aS
	D = g
	E = 0
	goto f
bd:
	fg = m.G35
	if cy == fg {
		fX = *(*float64)(unsafe.Add(a, uint32(g)+8))
		aN = base.F64_eq(fX, float64(1))
		goto Z
	}
	cz = 0
	fh = m.Env.PyObject_RichCompare(m, g, cx, int32(2))
	a = m.M
	cA = Fn428(m, fh)
	a = m.M
	if cA < cz {
		c0 = cz
		goto ap
	}
	aN = cA
	goto Z
bf:
	fl = m.G35
	if cC == fl {
		fY = *(*float64)(unsafe.Add(a, uint32(f)+8))
		aO = base.F64_eq(fY, float64(0))
		goto aa
	}
	cD = 0
	fm = m.Env.PyObject_RichCompare(m, f, cB, int32(2))
	a = m.M
	cE = Fn428(m, fm)
	a = m.M
	if cE < cD {
		c0 = cD
		goto ap
	}
	aO = cE
	goto aa
bh:
	h = c
	i = e
	j = f
	k = aP
	l = g
	n = 3559
	o = 0
	goto a
at:
	h = c
	i = e
	j = f
	k = cZ
	l = g
	n = 3560
	o = 0
	goto a
t:
	cV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cV {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cV + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	aT = 0
	cW = m.Env.PyObject_VectorcallMethod(m, fD, b+64, int32(-2147483645), aT)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cX {
		goto au
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cY
	if cY != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
au:
	if cW == 0 {
		goto bF
	}
	A = cW
	J = c
	K = e
	B = f
	C = aT
	D = g
	E = 0
	goto f
bz:
	ft = m.G35
	if cK == ft {
		fZ = *(*float64)(unsafe.Add(a, uint32(f)+8))
		aQ = base.F64_eq(fZ, float64(1))
		goto aq
	}
	cL = 0
	fu = m.Env.PyObject_RichCompare(m, f, cJ, int32(2))
	a = m.M
	cM = Fn428(m, fu)
	a = m.M
	if cM < cL {
		cZ = cL
		goto at
	}
	aQ = cM
	goto aq
bB:
	fy = m.G35
	if cO == fy {
		f0 = *(*float64)(unsafe.Add(a, uint32(g)+8))
		aR = base.F64_eq(f0, float64(0))
		goto ar
	}
	cP = 0
	fz = m.Env.PyObject_RichCompare(m, g, cN, int32(2))
	a = m.M
	cQ = Fn428(m, fz)
	a = m.M
	if cQ < cP {
		cZ = cP
		goto at
	}
	aR = cQ
	goto ar
bD:
	h = c
	i = e
	j = f
	k = aS
	l = g
	n = 3561
	o = 0
	goto a
bF:
	h = c
	i = e
	j = f
	k = aT
	l = g
	n = 3562
	o = 0
	goto a
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	fI = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	z = m.Env.PyObject_VectorcallMethod(m, fJ, b+64, int32(-2147483646), int32(0))
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < da {
		goto av
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = db
	if db != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
av:
	dc = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dc {
		goto aw
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dd
	if dd != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aw:
	de = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < de {
		goto ax
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = df
	if df != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ax:
	if z == 0 {
		dE = 0
		goto P
	}
	aV = 0
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[11])))
	dg = Fn551(m, z, fL, aV)
	a = m.M
	if !(aV <= dg) {
		h = c
		i = e
		j = x
		k = aV
		l = y
		n = 3565
		o = z
		goto a
	}
	if dg != 0 {
		goto bG
	}
	I = z
u:
	dn = 0
	fO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[25])))
	do = Fn551(m, I, fP, -1)
	a = m.M
	if dn <= do {
		goto bH
	}
	h = c
	i = e
	j = x
	k = dn
	l = y
	n = 3568
	o = I
	goto a
bG:
	dh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dh {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dh + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	fM = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	di = 0
	ak = m.Env.PyObject_VectorcallMethod(m, fN, b+64, int32(-2147483646), di)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dj {
		goto ay
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dk
	if dk != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ay:
	if ak == 0 {
		h = c
		i = e
		j = x
		k = di
		l = y
		n = 3566
		o = z
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dl {
		I = ak
		goto u
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dm
	if dm != 0 {
		I = ak
		goto u
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	I = ak
	goto u
bH:
	if do == 0 {
		goto bJ
	}
	dp = *(*int32)(unsafe.Add(a, uint32(d)))
	if dp < 1073741824 {
		Y = d
		al = dp
		goto az
	}
	w = d
v:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	fQ = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	dr = m.Env.PyObject_VectorcallMethod(m, fR, b+64, int32(-2147483646), int32(0))
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ds {
		goto aA
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dt
	if dt != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aA:
	if dr == 0 {
		goto bK
	}
	A = dr
	J = c
	K = e
	B = x
	C = w
	D = y
	E = I
	goto f
az:
	*(*int32)(unsafe.Add(a, uint32(Y))) = al + 1
	if 1073741822 < al {
		w = Y
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = al + 2
	w = Y
	goto v
bJ:
	dq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dq {
		w = c
		goto v
	}
	Y = c
	al = dq
	goto az
bK:
	h = c
	i = e
	j = x
	k = w
	l = y
	n = 3573
	o = I
	goto a
}
func Fn1561(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, cN, b, aK, am, an, aL, ao, aM, ap, aN, aq, cO, cP, aO, cQ int32
	var aP, cR, aQ, T, cS, ar, cT, U, aR, as, at, aS, au, aT, cU, aU int32
	var cV, aV, O, cW, aW, aX, cX, cY, cZ, K, c0, c, e, c1, aY, c2 int32
	var aZ, c3, c4, L, a0, a1, c5, c6, a2, c7, a3, c8, c9, A, V, N int32
	var a4, a5, a6, a7, da, W, a8, a9, ba, db, av, dc, P, bb, bc, dd int32
	var de, df, bd, f, dg, be, dh, bf, di, dj, h, X, dk, bg, dl, bh int32
	var dm, dn, k, Y, do, bi, dp, bj, dq, dr, l, aw, ds, bk, dt, bl int32
	var du, dv, o, bm, dw, dx, dy, dz, bn, bo, bp, bq, br, ax, bs, bt int32
	var ay, x, dA, dB, az, aA, bu, bv, bw, bx, B, by, y, bz, dC, C int32
	var bA, d, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO int32
	var bP, bQ, dD, bR, dE, bS, dF, dG, n, bT, dH, bU, dI, bV, dJ, dK int32
	var g, Z, bW, dL, dM, bX, aa, bY, dN, bZ, dO, dP, dQ, aB, ab, b0 int32
	var b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, ac, aC, aD, ad int32
	var aE, aF, aG, aH, aI, cd, ce, aJ, p, q, r, s, t, u, v, w int32
	var cf, cg, D, E, F, G, H, I, J, ch, ci, cj, ck, cl, cm, cn int32
	var co, cp, cq, cr, cs, ct, i, j, cu, Q, R, cv, cw, cx, cy, z int32
	var ae, cz, cA, af, cB, cC, ag, cD, cE, cF, ah, dR, dS, dT, ai, cG int32
	var cH, aj, cI, cJ, ak, cK, cL, cM, S int32
	var dU, dV int64
	_, _, _ = cW, cZ, dT
	al = 0
	cN = m.G0
	b = cN - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aK = m.G1
	dU = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dV
	if l3 == al {
		goto u
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am < 0 {
		goto k
	}
	if am == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 3827
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 24710
	cW = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ab
	}
	aW = O + 5792
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aW
	if l2 < 2 {
		goto ad
	}
	aX = 3
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aX
	cX = m.G10
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_Format(m, cY, O+98279, b)
	a = m.M
d:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aj == 0 {
		goto l
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cI {
		goto l
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cJ
	if cJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
l:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ak == 0 {
		goto m
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cK {
		goto m
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cL
	if cL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
m:
	cM = m.G1
	Fn1375(m, cM+3800, 466, cM+2201)
	a = m.M
	S = 0
e:
	m.G0 = b + 112
	return S
k:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ai == 0 {
		goto d
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cG {
		goto d
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cH
	if cH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto d
y:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ah + 3827
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ah + 24710
	dR = m.G10
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = m.Env.PyErr_Format(m, dS, ah+98279, b+32)
	a = m.M
	goto k
c:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		goto af
	}
	c1 = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[29])))
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(c2)+72))
	if aZ == 0 {
		goto ag
	}
	c3 = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, c, aY)
	a = m.M
	L = c3
ah:
	if L != 0 {
		goto ai
	}
	i = 0
	j = 468
a:
	cu = m.G1
	Fn1375(m, cu+3800, j, cu+2201)
	a = m.M
	Q = i
	R = 0
aj:
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cv {
		goto z
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cw
	if cw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	if Q == 0 {
		z = R
		goto f
	}
	cx = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cx {
		z = R
		goto f
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cy
	if cy != 0 {
		z = R
		goto f
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	z = R
f:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ae == 0 {
		goto n
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cz {
		goto n
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cA
	if cA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
n:
	af = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if af == 0 {
		goto o
	}
	cB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cB {
		goto o
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cC
	if cC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
o:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ag == 0 {
		S = z
		goto e
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cD {
		S = z
		goto e
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cE
	if cE != 0 {
		S = z
		goto e
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	S = z
	goto e
u:
	switch l2 + -2 {
	case 0:
		as = al
		goto A
	case 1:
		goto ak
	default:
		goto aa
	}
v:
	aq = 0
	cO = m.G1
	cP = Fn1500(m, l3, l1+l2<<2, b+80, aq, b+64, l2, am, cO+3827, aq)
	a = m.M
	if cP < aq {
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aO != 0 {
		T = aO
		goto al
	}
	cQ = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < aP {
		goto am
	}
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(cR))) = aP + 1
am:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aQ
	T = aQ
al:
	if 1 < uint32(l2) {
		K = T
		goto c
	}
	cS = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if cS == 0 {
		cF = l2
		goto y
	}
	ar = l2 + 1
	if ar == 2 {
		K = T
		goto c
	}
	cT = *(*int32)(unsafe.Add(a, uint32(b+64+ar<<2)))
	if cT == 0 {
		cF = ar
		goto y
	}
	K = T
	goto c
w:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aN {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aN + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	goto v
x:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aM {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aM + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	goto w
Z:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aL {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aL + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = an
	goto x
A:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aS {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aS + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aT {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aT + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	if as != 0 {
		K = as
		goto c
	}
	cU = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < aU {
		goto as
	}
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(cV))) = aU + 1
as:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aV
	K = aV
	goto c
ak:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aR {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aR + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	as = U
	goto A
ab:
	aW = O + 6863
	goto ac
ad:
	aX = 2
	goto ae
B:
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
	i = cr
	j = ct
	goto a
g:
	if J == 0 {
		goto p
	}
	ch = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ch {
		goto p
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ci
	if ci != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
p:
	if I == 0 {
		goto q
	}
	cj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cj {
		goto q
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ck
	if ck != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
q:
	if H == 0 {
		goto r
	}
	cl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cl {
		goto r
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cm
	if cm != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
r:
	if G == 0 {
		goto s
	}
	cn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cn {
		goto s
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = co
	if co != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
s:
	if E == 0 {
		i = D
		j = F
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cp {
		i = D
		j = F
		goto a
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cq
	if cq != 0 {
		i = D
		j = F
		goto a
	}
	cr = D
	cs = E
	ct = F
	goto B
b:
	cf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cf {
		D = q
		E = r
		F = s
		G = t
		H = u
		I = v
		J = w
		goto g
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cg
	if cg != 0 {
		D = q
		E = r
		F = s
		G = t
		H = u
		I = v
		J = w
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	D = q
	E = r
	F = s
	G = t
	H = u
	I = v
	J = w
	goto g
C:
	cd = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cd {
		goto D
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ce
	if ce != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
D:
	aJ = 0
	if aC == aJ {
		D = aJ
		E = aD
		F = aE
		G = aF
		H = aG
		I = aH
		J = aI
		goto g
	}
	p = aC
	q = aJ
	r = aD
	s = aE
	t = aF
	u = aG
	v = aH
	w = aI
	goto b
E:
	i = 0
	j = 472
	goto a
F:
	ac = 0
	p = b9
	q = ca
	r = cb
	s = cc
	t = ac
	u = ac
	v = ac
	w = ac
	goto b
G:
	if bq == 0 {
		goto au
	}
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	if br < 1073741824 {
		bt = br
		ay = e
		goto H
	}
	x = e
I:
	dA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dB = m.G43
	if dA == dB {
		goto av
	}
	B = f
	by = b + 80 | 4
	y = 0
	bz = -2147483644
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	dC = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[36])))
	if C == 0 {
		goto ax
	}
	bA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bA {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bA + 1
ay:
	d = m.Env.PyObject_Vectorcall(m, B, by, bz, C)
	a = m.M
	if y == 0 {
		goto t
	}
	bB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bB {
		goto t
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bC
	if bC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
t:
	bD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bD {
		goto J
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bE
	if bE != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	bF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bF {
		goto K
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bG
	if bG != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	bH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bH {
		goto L
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bI
	if bI != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	bJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bJ {
		goto M
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bK
	if bK != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
M:
	bL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bL {
		goto N
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bM
	if bM != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
N:
	bN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bN {
		goto O
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bO
	if bO != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
O:
	bP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bP {
		goto P
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bQ
	if bQ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
P:
	if d != 0 {
		goto az
	}
	i = 0
	j = 472
	goto a
af:
	bp = m.G1
	Fn1375(m, bp+3800, 467, bp+2201)
	a = m.M
	z = 0
	goto f
ag:
	c4 = m.Env.PyObject_GetAttr(m, c, aY)
	a = m.M
	L = c4
	goto ah
ai:
	a0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a0 {
		goto Q
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a1
	if a1 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Q:
	c5 = m.G5
	if L == c5 {
		goto h
	}
	c6 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[29])))
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(c7)+72))
	if a3 == 0 {
		goto aA
	}
	c8 = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, c, a2)
	a = m.M
	A = c8
aB:
	if A != 0 {
		goto aC
	}
	i = 0
	j = 469
	goto a
h:
	da = m.G5
	if K == da {
		goto i
	}
	W = Fn1554(m, e, K)
	a = m.M
	if W != 0 {
		goto aD
	}
	i = 0
	j = 471
	goto a
aA:
	c9 = m.Env.PyObject_GetAttr(m, c, a2)
	a = m.M
	A = c9
	goto aB
aC:
	V = Fn1554(m, e, A)
	a = m.M
	if V == 0 {
		N = 0
		aC = N
		aD = N
		ad = A
		aE = 469
		aF = N
		aG = N
		aH = N
		aI = N
		goto C
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a4 {
		goto R
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a5
	if a5 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
R:
	a6 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < a6 {
		goto h
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = a7
	if a7 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto h
i:
	ba = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[30])))
	av = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[31])))
	dc = *(*int32)(unsafe.Add(a, uint32(av)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, db, av, dc)
	a = m.M
	if P == 0 {
		goto aE
	}
	bb = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bb {
		f = P
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bb + 1
	f = P
S:
	dg = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[32])))
	dh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(dh)+72))
	if bf == 0 {
		goto aF
	}
	di = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, c, be)
	a = m.M
	h = di
aG:
	X = 0
	if h != 0 {
		goto aH
	}
	b9 = f
	ca = X
	cb = 0
	cc = 474
	goto F
aD:
	a8 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a8 {
		goto i
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = a9
	if a9 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto i
aE:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto aI
	}
	dd = m.G11
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_GivenExceptionMatches(m, bc, de)
	a = m.M
	if df == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	bd = Fn1378(m, av)
	a = m.M
	if bd == 0 {
		goto E
	}
	f = bd
	goto S
aF:
	dj = m.Env.PyObject_GetAttr(m, c, be)
	a = m.M
	h = dj
	goto aG
aH:
	dk = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[33])))
	dl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(dl)+72))
	if bh == 0 {
		goto aJ
	}
	dm = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, c, bg)
	a = m.M
	k = dm
aK:
	if k != 0 {
		goto aL
	}
	Y = 0
	p = f
	q = X
	r = Y
	s = 475
	t = Y
	u = Y
	v = Y
	w = h
	goto b
aJ:
	dn = m.Env.PyObject_GetAttr(m, c, bg)
	a = m.M
	k = dn
	goto aK
aL:
	do = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[34])))
	dp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(dp)+72))
	if bj == 0 {
		goto aM
	}
	dq = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, c, bi)
	a = m.M
	l = dq
aN:
	if l != 0 {
		goto aO
	}
	aw = 0
	p = f
	q = X
	r = aw
	s = 476
	t = aw
	u = aw
	v = k
	w = h
	goto b
aM:
	dr = m.Env.PyObject_GetAttr(m, c, bi)
	a = m.M
	l = dr
	goto aN
aO:
	ds = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[35])))
	dt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if bl == 0 {
		goto aP
	}
	du = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, c, bk)
	a = m.M
	o = du
aQ:
	if o != 0 {
		goto aR
	}
	bm = 0
	p = f
	q = X
	r = bm
	s = 477
	t = bm
	u = l
	v = k
	w = h
	goto b
aP:
	dv = m.Env.PyObject_GetAttr(m, c, bk)
	a = m.M
	o = dv
	goto aQ
aR:
	dw = m.G31
	if e == dw {
		goto T
	}
	dx = m.G30
	if e == dx {
		goto T
	}
	dy = m.G5
	if e != dy {
		goto aS
	}
T:
	dz = m.G31
	bq = base.B2i32(e == dz)
	goto G
aS:
	bn = 0
	bo = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if bn <= bo {
		bq = bo
		goto G
	}
	p = f
	q = bn
	r = 0
	s = 478
	t = o
	u = l
	v = k
	w = h
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(ay))) = bt + 1
	x = ay
	goto I
au:
	ax = m.G5
	bs = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bs {
		x = ax
		goto I
	}
	bt = bs
	ay = ax
	goto H
av:
	az = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bu {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bu + 1
aT:
	bv = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bv {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bv + 1
aU:
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bw {
		goto U
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bx
	if bx != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
U:
	B = az
	by = b + 80
	y = aA
	bz = 5
	goto aw
V:
	b9 = g
	ca = d
	cb = b8
	cc = 480
	goto F
aV:
	if 1073741823 < Z {
		i = d
		j = bT
		goto a
	}
	b6 = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b6
	b7 = 480
	if b6 != 0 {
		i = d
		j = b7
		goto a
	}
	cr = d
	cs = n
	ct = b7
	goto B
ax:
	b5 = 472
	if y != 0 {
		aC = B
		aD = x
		ad = y
		aE = b5
		aF = o
		aG = l
		aH = k
		aI = h
		goto C
	}
	p = B
	q = 0
	r = x
	s = b5
	t = o
	u = l
	v = k
	w = h
	goto b
az:
	dD = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[35])))
	dE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(dE)+72))
	if bS == 0 {
		goto aW
	}
	dF = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, c, bR)
	a = m.M
	n = dF
aX:
	bT = 480
	if n == 0 {
		i = d
		j = bT
		goto a
	}
	dH = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[37])))
	dI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(dI)+72))
	if bV == 0 {
		goto aY
	}
	dJ = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, n, bU)
	a = m.M
	g = dJ
aZ:
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if g == 0 {
		goto aV
	}
	if 1073741823 < Z {
		goto W
	}
	bW = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bW
	if bW != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
W:
	dL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dM = m.G20
	if dL != dM {
		goto a0
	}
	bX = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bX <= aa {
		goto X
	}
	if aa <= bX>>1 {
		goto X
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bY {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bY + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aa + 1
	dN = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(dN+aa<<2))) = d
j:
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b2 {
		goto Y
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b3
	if b3 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b4 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b4 + 1
a2:
	Q = d
	R = d
	goto aj
aW:
	dG = m.Env.PyObject_GetAttr(m, c, bR)
	a = m.M
	n = dG
	goto aX
aY:
	dK = m.Env.PyObject_GetAttr(m, n, bU)
	a = m.M
	g = dK
	goto aZ
a0:
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	aB = 0
	ab = m.Env.PyObject_VectorcallMethod(m, dQ, b+80, int32(-2147483646), aB)
	a = m.M
	if ab == aB {
		b8 = aB
		goto V
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b0 {
		goto j
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b1
	if b1 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto j
X:
	bZ = 0
	dO = m.Env.PyList_Append(m, g, d)
	a = m.M
	if bZ <= dO {
		goto j
	}
	b8 = bZ
	goto V
}
func Fn7159(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ez, b, bJ, eA, aq, bK, aU, bL, aV, bM, aW, eB, eC, aX, bN, aY int32
	var bO, ar, eD, eE, eF, aZ, eG, eH, bP, a0, a1, bQ, eI, bR, bS, a2 int32
	var A, B, eJ, eK, eL, eM, bT, bU, C, D, eN, a3, eO, S, bV, bW int32
	var eP, eQ, eR, bX, s, bY, eS, a4, eT, T, bZ, b0, eU, eV, eW, b1 int32
	var E, eX, eY, a5, a6, b2, b3, b4, b5, F, U, b6, b7, eZ, e0, c int32
	var b8, b9, ca, cb, cc, cd, ce, e1, a7, e2, V, cf, cg, ch, e3, e4 int32
	var e5, a8, e6, a9, W, ci, ba, cj, e7, e, e8, ck, e9, cl, fa, fb int32
	var g, cm, bb, fc, cn, co, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm int32
	var fn, as, cp, fo, bc, at, cq, p, fp, cr, fq, cs, fr, fs, h, bd int32
	var be, bf, ft, ct, cu, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE int32
	var au, fF, av, bg, cv, t, bh, fG, fH, fI, cw, fJ, fK, cx, cy, cz int32
	var cA, cB, X, cC, cD, cE, cF, cG, fL, fM, Y, cH, cI, cJ, aw, cK int32
	var cL, bi, cM, cN, cO, fN, bj, fO, Z, cP, cQ, fP, fQ, fR, cR, r int32
	var cS, fS, bk, fT, aa, cT, cU, fU, fV, fW, cV, G, fX, fY, bl, bm int32
	var cW, cX, cY, cZ, c0, ab, H, c1, fZ, f0, d, c2, c3, c4, c5, c6 int32
	var c7, ax, c8, f1, bn, f2, ac, c9, da, db, f3, f4, f5, bo, f6, ad int32
	var bp, dc, bq, dd, f7, f, f8, de, f9, df, ga, gb, i, br, gc, dg int32
	var dh, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, ay, gp, az, bs int32
	var di, q, gq, dj, gr, dk, gs, gt, j, dl, bt, gu, dm, dn, gv, gw int32
	var gx, gy, gz, gA, gB, gC, gD, gE, gF, aA, gG, aB, bu, do, u, bv int32
	var gH, gI, gJ, dp, gK, gL, dq, dr, ds, dt, du, ae, bw, bx, by, bz int32
	var bA, bB, bC, bD, bE, aC, bF, dv, dw, I, J, K, L, N, dx, dy int32
	var af, ag, ah, ai, aD, aE, aF, aG, dz, dA, aH, aI, aJ, dB, dC, dD int32
	var dE, dF, dG, dH, gM, gN, aj, dI, dJ, dK, ak, dL, dM, dN, dO, dP int32
	var dQ, dR, dS, gO, gP, al, am, dT, dU, bG, bH, dV, dW, aK, v, w int32
	var aL, dX, O, dY, dZ, d0, d1, d2, d3, gQ, gR, d4, aM, d5, d6, d7 int32
	var d8, d9, ea, eb, ec, ed, k, l, n, o, ee, bI, an, aN, ef, eg int32
	var eh, P, x, y, z, Q, aO, ei, ej, ek, el, em, en, eo, ep, R int32
	var aP, eq, er, aQ, es, et, ao, aR, gS, gT, gU, aS, eu, ev, aT, ew int32
	var ex, ey, ap int32
	var gV int64
	_, _ = eF, gU
	ez = m.G0
	b = ez - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bJ = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eA
	gV = *(*int64)(unsafe.Add(a, uint32(bJ)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gV
	if l3 == 0 {
		goto C
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto c
	}
	if aq == 0 {
		goto C
	}
	bK = l1 + l2<<2
	switch l2 {
	case 0:
		goto aA
	case 1:
		goto D
	case 2:
		goto aB
	default:
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ar + 4615
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar + 24710
	eD = m.G10
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_Format(m, eE, ar+98279, b)
	a = m.M
d:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aT == 0 {
		goto j
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ew {
		goto j
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ex
	if ex != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
j:
	ey = m.G1
	Fn6817(m, ey+4589, 578, ey+2180)
	a = m.M
	ap = 0
e:
	m.G0 = b + 112
	return ap
c:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aS == 0 {
		goto d
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eu {
		goto d
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ev
	if ev != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aR + 4615
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aR + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aR + 24710
	gS = m.G10
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_Format(m, gT, aR+98279, b+32)
	a = m.M
	goto c
aD:
	ao = A + 2
	goto b
aE:
	ao = A + 3
	goto b
f:
	bU = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(b)+68))
	D = *(*int32)(unsafe.Add(a, uint32(b)+64))
	eN = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[41])))
	a3 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[42])))
	eO = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, eN, a3, eO)
	a = m.M
	if S == 0 {
		goto aF
	}
	bV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bV {
		s = S
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bV + 1
	s = S
E:
	bY = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[41])))
	a4 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[43])))
	eT = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, eS, a4, eT)
	a = m.M
	if T == 0 {
		goto aG
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bZ {
		E = T
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bZ + 1
	E = T
F:
	eX = *(*int32)(unsafe.Add(a, uint32(s)+4))
	eY = m.G43
	if eX == eY {
		goto aH
	}
	F = 0
	U = s
	b6 = b + 80 | 4
	b7 = -2147483645
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	eZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e0
	c = Fn6815(m, U, b6, b7)
	a = m.M
	if F == 0 {
		goto k
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b8 {
		goto k
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b9
	if b9 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	ca = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ca {
		goto G
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cb
	if cb != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
G:
	cc = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cc {
		goto H
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cd
	if cd != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
H:
	if c == 0 {
		goto l
	}
	ce = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[41])))
	a7 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[43])))
	e2 = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, e1, a7, e2)
	a = m.M
	if V == 0 {
		goto aJ
	}
	cf = *(*int32)(unsafe.Add(a, uint32(V)))
	if cf < 1073741824 {
		goto aK
	}
	if c == V {
		goto m
	}
I:
	cO = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[41])))
	bj = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[42])))
	fO = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, fN, bj, fO)
	a = m.M
	if Z == 0 {
		goto aL
	}
	cP = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cP {
		r = Z
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cP + 1
	r = Z
J:
	cS = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[41])))
	bk = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[43])))
	fT = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, fS, bk, fT)
	a = m.M
	if aa == 0 {
		goto aM
	}
	cT = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cT {
		G = aa
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cT + 1
	G = aa
K:
	fX = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fY = m.G43
	if fX == fY {
		goto aN
	}
	c0 = b + 80 | 4
	ab = r
	H = 0
	c1 = -2147483645
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G
	fZ = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f0
	d = Fn6815(m, ab, c0, c1)
	a = m.M
	if H == 0 {
		goto n
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c2 {
		goto n
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c3
	if c3 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
n:
	c4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c4 {
		goto L
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c5
	if c5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
L:
	c6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c6 {
		goto M
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = c7
	if c7 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
M:
	ax = 0
	if d == ax {
		ea = ax
		goto N
	}
	c8 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[41])))
	bn = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[43])))
	f2 = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, f1, bn, f2)
	a = m.M
	if ac == 0 {
		goto aP
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if c9 < 1073741824 {
		goto aQ
	}
	if d == ac {
		goto o
	}
O:
	dS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dS {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dS + 1
aR:
	gO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gP = m.G43
	if gO == gP {
		goto aS
	}
	aK = b + 84
	v = 0
	w = c
	aL = -2147483648
p:
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	O = Fn6815(m, w, aK, aL)
	a = m.M
	if v == dX {
		goto q
	}
	dY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dY {
		goto q
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dZ
	if dZ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	d0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d0 {
		goto P
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d1
	if d1 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
P:
	if O != 0 {
		goto aT
	}
	d2 = 0
	k = d
	l = d2
	n = d2
	o = 594
a:
	ee = m.G1
	Fn6817(m, ee+4589, o, ee+2180)
	a = m.M
	x = k
	y = l
	z = n
	Q = c
	aO = 0
r:
	ei = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ei {
		goto Q
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ej
	if ej != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Q:
	if z == 0 {
		goto s
	}
	ek = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ek {
		goto s
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = el
	if el != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	if x == 0 {
		goto t
	}
	em = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < em {
		goto t
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = en
	if en != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
t:
	if y == 0 {
		goto u
	}
	eo = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eo {
		goto u
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ep
	if ep != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
u:
	R = aO
R:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aP == 0 {
		goto v
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eq {
		goto v
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = er
	if er != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
v:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aQ == 0 {
		ap = R
		goto e
	}
	es = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < es {
		ap = R
		goto e
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = et
	if et != 0 {
		ap = R
		goto e
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	ap = R
	goto e
S:
	bP = (2 - l2) & 3
	if bP == 0 {
		a2 = l2
		goto aU
	}
	a0 = l2
	a1 = b + 64 + l2<<2
	bQ = bP
aV:
	eI = *(*int32)(unsafe.Add(a, uint32(a1)))
	if eI == 0 {
		ao = a0
		goto b
	}
	bR = a0 + 1
	bS = bQ + -1
	if bS != 0 {
		a0 = bR
		a1 = a1 + 4
		bQ = bS
		goto aV
	}
	a2 = bR
aU:
	if uint32(l2+1) < 3 {
		goto f
	}
	A = a2
	B = b + 64 + a2<<2
aW:
	eJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if eJ == 0 {
		ao = A
		goto b
	}
	eK = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if eK != 0 {
		goto aX
	}
	ao = A + 1
	goto b
aA:
	aZ = 0
	eG = m.G1
	eH = Fn7073(m, l3, bK, b+80, aZ, b+64, l2, aq, eG+4615, aZ)
	a = m.M
	if eH < aZ {
		goto c
	}
	goto S
C:
	if l2 != 2 {
		goto aC
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bN = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bN {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bN + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bO {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bO + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	goto f
D:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	bM = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bM {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bM + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aV
	aW = 0
	eB = m.G1
	eC = Fn7073(m, l3, bK, b+80, aW, b+64, l2, aq, eB+4615, aW)
	a = m.M
	if eC < aW {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto S
aB:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bL {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bL + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aU
	goto D
aX:
	eL = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if eL == 0 {
		goto aD
	}
	eM = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if eM == 0 {
		goto aE
	}
	bT = A + 4
	if bT != 2 {
		A = bT
		B = B + 16
		goto aW
	}
	goto f
w:
	ef = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ef {
		goto T
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eg
	if eg != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
T:
	eh = m.G1
	Fn6817(m, eh+4589, bI, eh+2180)
	a = m.M
	P = 0
	if aN == P {
		R = P
		goto R
	}
	x = P
	y = P
	z = P
	Q = aN
	aO = P
	goto r
U:
	bI = 584
	an = s
	aN = 0
	goto w
V:
	ed = 0
	k = ed
	l = eb
	n = ed
	o = ec
	goto a
N:
	eb = ea
	ec = 589
	goto V
W:
	ea = 0
	goto N
X:
	k = d
	l = ax
	n = 0
	o = 590
	goto a
Y:
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
	k = dO
	l = 0
	n = dP
	o = dQ
	goto a
a2:
	dD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dD {
		goto Z
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dE
	if dE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Z:
	dF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dF {
		goto aa
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dG
	if dG != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aa:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae
	gM = m.G10
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	aj = Fn6815(m, gN, b+76, -2147483647)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dI {
		goto ab
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dJ
	if dJ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ab:
	dK = 592
	if aj == 0 {
		k = d
		l = dH
		n = f
		o = dK
		goto a
	}
	ak = 0
	Fn6850(m, aj, ak, ak, ak)
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dL {
		k = d
		l = ak
		n = f
		o = dK
		goto a
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dM
	dN = 592
	if dM != 0 {
		k = d
		l = ak
		n = f
		o = dN
		goto a
	}
	dO = d
	dP = f
	dQ = dN
	dR = aj
	goto Y
g:
	dB = m.G1
	Fn6817(m, dB+4589, aJ, dB+2180)
	a = m.M
	dC = 0
	x = aH
	y = dC
	z = aI
	Q = c
	aO = dC
	goto r
ac:
	dz = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dz {
		aH = aD
		aI = aE
		aJ = aG
		goto g
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dA
	if dA != 0 {
		aH = aD
		aI = aE
		aJ = aG
		goto g
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	aH = aD
	aI = aE
	aJ = aG
	goto g
h:
	if ah == 0 {
		aH = af
		aI = ag
		aJ = ai
		goto g
	}
	aD = af
	aE = ag
	aF = ah
	aG = ai
	goto ac
i:
	dx = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dx {
		af = I
		ag = K
		ah = L
		ai = N
		goto h
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dy
	if dy != 0 {
		af = I
		ag = K
		ah = L
		ai = N
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	af = I
	ag = K
	ah = L
	ai = N
	goto h
ad:
	dv = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dv {
		goto ae
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dw
	if dw != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ae:
	if bC == 0 {
		af = bB
		ag = bD
		ah = bE
		ai = bF
		goto h
	}
	I = bB
	J = bC
	K = bD
	L = bE
	N = bF
	goto i
x:
	bB = bw
	bC = bx
	bD = by
	bE = 0
	aC = bz
	bF = bA
	goto ad
af:
	eb = 0
	ec = 585
	goto V
l:
	cN = m.G1
	Fn6817(m, cN+4589, 584, cN+2180)
	a = m.M
	R = 0
	goto R
aF:
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW == 0 {
		goto a3
	}
	eP = m.G11
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = m.Env.PyErr_GivenExceptionMatches(m, bW, eQ)
	a = m.M
	if eR == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	bX = Fn6820(m, a3)
	a = m.M
	if bX == 0 {
		goto l
	}
	s = bX
	goto E
aG:
	b0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b0 == 0 {
		goto a4
	}
	eU = m.G11
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_GivenExceptionMatches(m, b0, eV)
	a = m.M
	if eW == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a4:
	b1 = Fn6820(m, a4)
	a = m.M
	if b1 == 0 {
		goto U
	}
	E = b1
	goto F
aH:
	a5 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < b2 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = b2 + 1
a5:
	b3 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < b3 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = b3 + 1
a6:
	b4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b4 {
		goto ag
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b5
	if b5 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ag:
	F = a6
	U = a5
	b6 = b + 80
	b7 = 4
	goto aI
m:
	ba = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cj {
		e = ba
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cj + 1
	e7 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	e = e7
a7:
	e8 = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[46])))
	e9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(e9)+72))
	if cl == 0 {
		goto a8
	}
	fa = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, e, ck)
	a = m.M
	g = fa
a9:
	if g != 0 {
		goto ba
	}
	cm = 0
	k = cm
	l = cm
	n = e
	o = 587
	goto a
ah:
	if 1073741823 < a9 {
		goto ai
	}
	ci = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ci
	if ci != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	if c != W {
		goto I
	}
	goto m
aJ:
	ch = m.Env.PyErr_Occurred(m)
	a = m.M
	if ch == 0 {
		goto bb
	}
	e3 = m.G11
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = m.Env.PyErr_GivenExceptionMatches(m, ch, e4)
	a = m.M
	if e5 == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bb:
	a8 = Fn6820(m, a7)
	a = m.M
	if a8 == 0 {
		goto af
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = e6
	W = a8
	goto ah
aK:
	cg = cf + 1
	*(*int32)(unsafe.Add(a, uint32(V))) = cg
	a9 = cg
	W = V
	goto ah
ai:
	if c != W {
		goto I
	}
	goto m
a8:
	fb = m.Env.PyObject_GetAttr(m, e, ck)
	a = m.M
	g = fb
	goto a9
ba:
	bb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fc = m.G17
	if bb != fc {
		goto bc
	}
	cn = *(*int32)(unsafe.Add(a, uint32(g)))
	if cn <= 1073741823 {
		goto bd
	}
	p = g
y:
	fp = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[47])))
	fq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(fq)+72))
	if cs == 0 {
		goto be
	}
	fr = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, e, cr)
	a = m.M
	h = fr
bf:
	bd = 587
	be = 0
	if h != 0 {
		goto bg
	}
	bw = be
	bx = 0
	by = e
	bz = p
	bA = bd
	goto x
aj:
	if 1073741823 < bc {
		p = at
		goto y
	}
	cq = bc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cq
	if cq != 0 {
		p = at
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	p = at
	goto y
bc:
	fd = m.G36
	if bb != fd {
		goto bh
	}
	fe = m.G36
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+44))
	fg = m.T0[ff].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	as = fg
ak:
	if as != 0 {
		goto bi
	}
	cp = 0
	I = cp
	J = g
	K = e
	L = cp
	N = 587
	goto i
bd:
	co = cn + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = co
	bc = co
	at = g
	goto aj
bh:
	fh = m.G35
	if bb == fh {
		fi = m.G35
		fj = *(*int32)(unsafe.Add(a, uint32(fi)+44))
		fk = m.T0[fj].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		as = fk
		goto ak
	}
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[48])))
	fn = m.Env.PyObject_Format(m, g, fm)
	a = m.M
	as = fn
	goto ak
bi:
	fo = *(*int32)(unsafe.Add(a, uint32(g)))
	bc = fo
	at = as
	goto aj
be:
	fs = m.Env.PyObject_GetAttr(m, e, cr)
	a = m.M
	h = fs
	goto bf
bg:
	bf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ft = m.G17
	if bf != ft {
		goto bj
	}
	ct = *(*int32)(unsafe.Add(a, uint32(h)))
	if ct <= 1073741823 {
		goto bk
	}
	t = h
z:
	bh = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fI
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	cw = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	fJ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	fK = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cy = 25
	cz = 31
	cA = 2
	cB = 7
	X = Fn7160(m, b+80, fJ+fK+56, cx<<(uint(cy)%32)>>(uint(cz)%32)+int32(uint32(cx)>>(uint(cA)%32))&cB|(cw<<(uint(cy)%32)>>(uint(cz)%32)+int32(uint32(cw)>>(uint(cA)%32))&cB))
	a = m.M
	if X != 0 {
		goto bl
	}
	bB = be
	bC = 0
	bD = e
	bE = t
	aC = p
	bF = bd
	goto ad
al:
	if 1073741823 < bg {
		t = av
		goto z
	}
	cv = bg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cv
	if cv != 0 {
		t = av
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	t = av
	goto z
bj:
	fu = m.G36
	if bf != fu {
		goto bm
	}
	fv = m.G36
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+44))
	fx = m.T0[fw].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	au = fx
am:
	if au == 0 {
		bw = be
		bx = h
		by = e
		bz = p
		bA = bd
		goto x
	}
	fF = *(*int32)(unsafe.Add(a, uint32(h)))
	av = au
	bg = fF
	goto al
bk:
	cu = ct + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = cu
	av = h
	bg = cu
	goto al
bm:
	fy = m.G35
	if bf == fy {
		fz = m.G35
		fA = *(*int32)(unsafe.Add(a, uint32(fz)+44))
		fB = m.T0[fA].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		au = fB
		goto am
	}
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[48])))
	fE = m.Env.PyObject_Format(m, h, fD)
	a = m.M
	au = fE
	goto am
bl:
	cC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cC {
		goto an
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cD
	if cD != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
an:
	cE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cE {
		goto ao
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cF
	if cF != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ao:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	fL = m.G10
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	Y = Fn6815(m, fM, b+76, -2147483647)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cH {
		goto ap
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cI
	if cI != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ap:
	cJ = 587
	if Y == 0 {
		k = 0
		l = cG
		n = e
		o = cJ
		goto a
	}
	aw = 0
	Fn6850(m, Y, aw, aw, aw)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(Y)))
	if !(cK <= 1073741823) {
		k = 0
		l = aw
		n = e
		o = cJ
		goto a
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cL
	bi = 0
	cM = 587
	if cL != 0 {
		k = bi
		l = bi
		n = e
		o = cM
		goto a
	}
	dO = bi
	dP = e
	dQ = cM
	dR = Y
	goto Y
aL:
	cQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cQ == 0 {
		goto bn
	}
	fP = m.G11
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = m.Env.PyErr_GivenExceptionMatches(m, cQ, fQ)
	a = m.M
	if fR == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bn:
	cR = Fn6820(m, bj)
	a = m.M
	if cR == 0 {
		goto W
	}
	r = cR
	goto J
aM:
	cU = m.Env.PyErr_Occurred(m)
	a = m.M
	if cU == 0 {
		goto aq
	}
	fU = m.G11
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = m.Env.PyErr_GivenExceptionMatches(m, cU, fV)
	a = m.M
	if fW != 0 {
		goto bo
	}
	bI = 589
	an = r
	aN = c
	goto w
aq:
	cV = Fn6820(m, bk)
	a = m.M
	if cV != 0 {
		G = cV
		goto K
	}
	bI = 589
	an = r
	aN = c
	goto w
bo:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aq
aN:
	bl = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cW {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cW + 1
bp:
	cX = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cX {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cX + 1
bq:
	cY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cY {
		goto ar
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cZ
	if cZ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ar:
	c0 = b + 80
	ab = bl
	H = bm
	c1 = 4
	goto aO
o:
	bq = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < dd {
		f = bq
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = dd + 1
	f7 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	f = f7
br:
	f8 = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[46])))
	f9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	df = *(*int32)(unsafe.Add(a, uint32(f9)+72))
	if df == 0 {
		goto bs
	}
	ga = m.T0[df].(func(*base.Module, int32, int32) int32)(m, f, de)
	a = m.M
	i = ga
bt:
	if i != 0 {
		goto bu
	}
	k = d
	l = ax
	n = f
	o = 592
	goto a
as:
	if 1073741823 < bp {
		goto at
	}
	dc = bp + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dc
	if dc != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	if d != ad {
		goto O
	}
	goto o
aP:
	db = m.Env.PyErr_Occurred(m)
	a = m.M
	if db == 0 {
		goto bv
	}
	f3 = m.G11
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = m.Env.PyErr_GivenExceptionMatches(m, db, f4)
	a = m.M
	if f5 == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bv:
	bo = Fn6820(m, bn)
	a = m.M
	if bo == 0 {
		goto X
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bo)))
	ad = bo
	bp = f6
	goto as
aQ:
	da = c9 + 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = da
	ad = ac
	bp = da
	goto as
at:
	if d != ad {
		goto O
	}
	goto o
bs:
	gb = m.Env.PyObject_GetAttr(m, f, de)
	a = m.M
	i = gb
	goto bt
bu:
	br = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gc = m.G17
	if br != gc {
		goto bw
	}
	dg = *(*int32)(unsafe.Add(a, uint32(i)))
	if dg <= 1073741823 {
		goto bx
	}
	q = i
A:
	gq = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[47])))
	gr = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(gr)+72))
	if dk == 0 {
		goto by
	}
	gs = m.T0[dk].(func(*base.Module, int32, int32) int32)(m, f, dj)
	a = m.M
	j = gs
bz:
	dl = 592
	if j != 0 {
		goto bA
	}
	I = d
	J = q
	K = f
	L = 0
	N = dl
	goto i
au:
	if 1073741823 < bs {
		q = az
		goto A
	}
	di = bs + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = di
	if di != 0 {
		q = az
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	q = az
	goto A
bw:
	gd = m.G36
	if br != gd {
		goto bB
	}
	ge = m.G36
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+44))
	gg = m.T0[gf].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	ay = gg
av:
	if ay == 0 {
		aD = d
		aE = f
		aF = i
		aG = 592
		goto ac
	}
	gp = *(*int32)(unsafe.Add(a, uint32(i)))
	az = ay
	bs = gp
	goto au
bx:
	dh = dg + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = dh
	az = i
	bs = dh
	goto au
bB:
	gh = m.G35
	if br == gh {
		gi = m.G35
		gj = *(*int32)(unsafe.Add(a, uint32(gi)+44))
		gk = m.T0[gj].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		ay = gk
		goto av
	}
	gl = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[48])))
	gn = m.Env.PyObject_Format(m, i, gm)
	a = m.M
	ay = gn
	goto av
by:
	gt = m.Env.PyObject_GetAttr(m, f, dj)
	a = m.M
	j = gt
	goto bz
bA:
	bt = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gu = m.G17
	if bt != gu {
		goto bC
	}
	dm = *(*int32)(unsafe.Add(a, uint32(j)))
	if dm <= 1073741823 {
		goto bD
	}
	u = j
B:
	bv = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gJ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	dp = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
	gK = *(*int32)(unsafe.Add(a, uint32(q)+8))
	gL = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(u)+16))
	dr = 25
	ds = 31
	dt = 2
	du = 7
	ae = Fn7160(m, b+80, gK+gL+56, dq<<(uint(dr)%32)>>(uint(ds)%32)+int32(uint32(dq)>>(uint(dt)%32))&du|(dp<<(uint(dr)%32)>>(uint(ds)%32)+int32(uint32(dp)>>(uint(dt)%32))&du))
	a = m.M
	if ae != 0 {
		goto a2
	}
	bw = d
	bx = q
	by = f
	bz = u
	bA = 592
	goto x
aw:
	if 1073741823 < bu {
		u = aB
		goto B
	}
	do = bu + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = do
	if do != 0 {
		u = aB
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	u = aB
	goto B
bC:
	gv = m.G36
	if bt != gv {
		goto bE
	}
	gw = m.G36
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+44))
	gy = m.T0[gx].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	aA = gy
ax:
	if aA == 0 {
		I = d
		J = q
		K = f
		L = j
		N = dl
		goto i
	}
	gG = *(*int32)(unsafe.Add(a, uint32(j)))
	aB = aA
	bu = gG
	goto aw
bD:
	dn = dm + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = dn
	aB = j
	bu = dn
	goto aw
bE:
	gz = m.G35
	if bt == gz {
		gA = m.G35
		gB = *(*int32)(unsafe.Add(a, uint32(gA)+44))
		gC = m.T0[gB].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		aA = gC
		goto ax
	}
	gD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[48])))
	gF = m.Env.PyObject_Format(m, j, gE)
	a = m.M
	aA = gF
	goto ax
aS:
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dT = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dT {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dT + 1
bF:
	dU = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dU {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dU + 1
bG:
	bG = 1
	bH = b + 80
	dV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dV {
		aK = bH
		v = am
		w = al
		aL = bG
		goto p
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dW
	if dW != 0 {
		aK = bH
		v = am
		w = al
		aL = bG
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aK = bH
	v = am
	w = al
	aL = bG
	goto p
aT:
	d3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d3 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = d3 + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	d4 = 0
	aM = m.Env.PyObject_VectorcallMethod(m, gR, b+80, int32(-2147483646), d4)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d5 {
		goto ay
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = d6
	if d6 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ay:
	if aM == 0 {
		k = d
		l = O
		n = d4
		o = 595
		goto a
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d7 {
		goto az
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = d8
	if d8 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
az:
	d9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < d9 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = d9 + 1
bI:
	x = d
	y = O
	z = 0
	Q = c
	aO = O
	goto r
}
func Fn7674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fi, b, a8, fj, a9, ba, bT, bb, fk, fl, bU, fm, bV, fn, bW, bc int32
	var fo, fp, bX, fq, fr, bY, fs, bZ, ft, b0, bd, fu, aI, fv, fw, fx int32
	var aJ, b1, b2, be, b3, fy, aK, fz, b4, fA, fB, fC, b5, fD, b6, fE int32
	var aL, bf, b7, fF, fG, bg, fH, ag, b8, aM, fI, fJ, fK, aN, b9, ca int32
	var aO, cb, cc, aP, cd, ce, cf, cg, fL, fM, fN, ch, k, fO, fP, bh int32
	var bi, ci, cj, ck, cl, I, ah, cm, cn, co, c, cp, cq, cr, cs, ct int32
	var fQ, bj, fR, ai, cu, cv, fS, fT, fU, cw, l, fV, fW, bk, bl, cx int32
	var cy, cz, cA, cB, J, aj, cC, cD, ak, cE, cF, cG, cH, cI, K, fX int32
	var h, cJ, cK, fY, fZ, cL, f0, cM, f1, f2, t, cN, cO, cP, cQ, aQ int32
	var L, cR, cS, f3, bm, cT, f4, f5, d, f6, cU, f7, cV, f8, f9, e int32
	var cW, ga, bn, gb, al, cX, cY, gc, gd, ge, cZ, c0, f, gf, c1, gg int32
	var c2, gh, gi, i, bo, bp, gj, c3, gk, c4, gl, gm, n, c5, c6, c7 int32
	var c8, c9, da, gn, db, gp, dc, gq, gr, q, bq, dd, gs, br, gt, am int32
	var de, df, gu, gv, gw, dg, o, gx, gy, bs, bt, dh, di, dj, dk, an int32
	var N, dl, dm, dn, u, do, dp, dq, dr, gz, gA, bu, bv, ds, dt, du int32
	var dv, r, dw, v, dx, gB, w, dy, j, dz, dA, dB, dC, dD, dE, dF int32
	var dG, dH, dI, dJ, dK, dL, dM, dN, dO, gC, bw, gD, ao, dP, dQ, gE int32
	var gF, gG, dR, dS, dT, aR, dU, dV, dW, dX, dY, dZ, d0, d1, d2, g int32
	var d3, gH, bx, gI, ap, d4, d5, gJ, gK, gL, d6, p, gM, gN, by, bz int32
	var d7, d8, d9, ea, aq, eb, O, ec, ed, x, ee, ef, eg, eh, ei, ej int32
	var gO, gP, P, ek, el, gQ, gR, bA, bB, em, en, eo, ep, eq, y, Q int32
	var er, gS, z, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, aS int32
	var eE, eF, eG, eH, eI, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, eJ, R, S, T, U, V, W, X, Y, Z, aa, eK, eL, ar int32
	var as, at, au, av, aw, A, B, C, eM, eN, eO, eP, eQ, eR, aT, aU int32
	var aV, aW, aX, aY, eS, eT, ax, ay, az, aA, aB, ab, ac, ad, ae, af int32
	var eU, eV, aZ, a0, a1, a2, eW, eX, a3, D, E, F, G, H, eY, bP int32
	var bQ, bR, bS, aC, aD, aE, aF, aG, eZ, e0, e1, e2, e3, e4, e5, e6 int32
	var e7, e8, s, a4, e9, fa, a5, fb, fc, a6, fd, fe, a7, ff, fg, aH int32
	var fh, gT, gU int64
	_, _ = fx, fK
	fi = m.G0
	b = fi - 112
	m.G0 = b
	fh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fh
	a8 = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fj
	gT = *(*int64)(unsafe.Add(a, uint32(a8)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(a8)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gU
	if l3 == 0 {
		goto K
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a9 < 0 {
		goto k
	}
	if a9 == 0 {
		goto K
	}
	switch l2 {
	case 0:
		goto L
	case 1:
		goto ay
	default:
	}
az:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aM + 20287
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aM + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aM + 98896
	fI = m.G10
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = m.Env.PyErr_Format(m, fJ, aM+98279, b)
	a = m.M
d:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aN == 0 {
		goto l
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < b9 {
		goto l
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ca
	if ca != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
l:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aO == 0 {
		goto m
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cb {
		goto m
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = cc
	if cc != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
m:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aP == 0 {
		goto n
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cd {
		goto n
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ce
	if ce != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
n:
	cf = m.G1
	Fn7465(m, cf+20283, 659, cf+1473)
	a = m.M
	aH = 0
e:
	m.G0 = b + 112
	return aH
b:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if a4 == 0 {
		goto o
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < e9 {
		goto o
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fa
	if fa != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
o:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if a5 == 0 {
		goto p
	}
	fb = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fb {
		goto p
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fc
	if fc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
p:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a6 == 0 {
		goto q
	}
	fd = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fd {
		goto q
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fe
	if fe != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
q:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a7 == 0 {
		aH = s
		goto e
	}
	ff = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ff {
		aH = s
		goto e
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fg
	if fg != 0 {
		aH = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	aH = s
	goto e
M:
	eZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eZ {
		goto N
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e0
	if e0 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	if aD == 0 {
		goto r
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < e1 {
		goto r
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = e2
	if e2 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
r:
	if aG == 0 {
		goto s
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < e3 {
		goto s
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = e4
	if e4 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
s:
	if aC == 0 {
		goto t
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < e5 {
		goto t
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = e6
	if e6 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
t:
	if aF == 0 {
		s = aE
		goto b
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < e7 {
		s = aE
		goto b
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = e8
	if e8 != 0 {
		s = aE
		goto b
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	s = aE
	goto b
u:
	aC = bP
	aD = bQ
	aE = 0
	aF = bR
	aG = bS
	goto M
a:
	eY = m.G1
	Fn7465(m, eY+20283, F, eY+1473)
	a = m.M
	bP = D
	bQ = E
	bR = G
	bS = H
	goto u
O:
	a3 = 0
	D = a3
	E = a3
	F = eX
	G = a3
	H = a3
	goto a
P:
	eX = 671
	goto O
f:
	eW = m.G1
	Fn7465(m, eW+20283, a2, eW+1473)
	a = m.M
	bP = aZ
	bQ = h
	bR = a0
	bS = a1
	goto u
g:
	eU = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eU {
		aZ = ab
		a0 = ac
		a1 = ad
		a2 = ae
		goto f
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eV
	if eV != 0 {
		aZ = ab
		a0 = ac
		a1 = ad
		a2 = ae
		goto f
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	aZ = ab
	a0 = ac
	a1 = ad
	a2 = ae
	goto f
h:
	if aB == 0 {
		aZ = ax
		a0 = ay
		a1 = az
		a2 = aA
		goto f
	}
	ab = ax
	ac = ay
	ad = az
	ae = aA
	af = aB
	goto g
Q:
	eS = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eS {
		ax = aT
		ay = aU
		az = aV
		aA = aW
		aB = aY
		goto h
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eT
	if eT != 0 {
		ax = aT
		ay = aU
		az = aV
		aA = aW
		aB = aY
		goto h
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	ax = aT
	ay = aU
	az = aV
	aA = aW
	aB = aY
	goto h
i:
	if A == 0 {
		goto v
	}
	eM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eM {
		goto v
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eN
	if eN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	if B == 0 {
		goto w
	}
	eO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eO {
		goto w
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eP
	if eP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
w:
	if C == 0 {
		goto x
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eQ {
		goto x
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eR
	if eR != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
x:
	if av == 0 {
		ax = ar
		ay = as
		az = at
		aA = au
		aB = aw
		goto h
	}
	aT = ar
	aU = as
	aV = at
	aW = au
	aX = av
	aY = aw
	goto Q
j:
	eK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eK {
		ar = R
		as = S
		at = T
		au = U
		av = V
		aw = X
		A = Y
		B = Z
		C = aa
		goto i
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eL
	if eL != 0 {
		ar = R
		as = S
		at = T
		au = U
		av = V
		aw = X
		A = Y
		B = Z
		C = aa
		goto i
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	ar = R
	as = S
	at = T
	au = U
	av = V
	aw = X
	A = Y
	B = Z
	C = aa
	goto i
y:
	eJ = 0
	R = e
	S = eJ
	T = d
	U = bM
	V = bN
	W = bO
	X = eJ
	Y = n
	Z = i
	aa = q
	goto j
R:
	bM = 681
	bN = bo
	bO = f
	goto y
S:
	if bH == 0 {
		ar = bC
		as = bD
		at = bE
		au = bF
		av = bG
		aw = bI
		A = bJ
		B = bK
		C = bL
		goto i
	}
	R = bC
	S = bD
	T = bE
	U = bF
	V = bG
	W = bH
	X = bI
	Y = bJ
	Z = bK
	aa = bL
	goto j
z:
	d3 = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[56])))
	bx = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[58])))
	gI = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, gH, bx, gI)
	a = m.M
	if ap == 0 {
		goto aA
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < d4 {
		p = ap
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = d4 + 1
	p = ap
T:
	gM = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gN = m.G43
	if gM == gN {
		goto aB
	}
	aq = p
	eb = b + 84
	O = 0
	ec = -2147483646
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O
	ed = 0
	x = Fn7449(m, aq, eb, ec, ed)
	a = m.M
	if O == ed {
		goto A
	}
	ee = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ee {
		goto A
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ef
	if ef != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
A:
	eg = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eg {
		goto U
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eh
	if eh != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
U:
	if x != 0 {
		goto aD
	}
	ab = e
	ac = j
	ad = d
	ae = 682
	af = g
	goto g
V:
	d1 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < d1 {
		goto W
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = d2
	if d2 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
W:
	bC = dT
	bD = 0
	bE = dX
	bF = dU
	bG = dV
	bH = dW
	bI = 0
	bJ = dY
	bK = dZ
	bL = d0
	goto S
B:
	gf = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[59])))
	gg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(gg)+72))
	if c2 == 0 {
		goto aE
	}
	gh = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, c, c1)
	a = m.M
	i = gh
aF:
	bo = 0
	if i != 0 {
		goto aG
	}
	bp = 0
	c6 = 678
	c7 = bp
	c8 = bp
	c9 = bp
aH:
	da = 0
	R = e
	S = da
	T = d
	U = c6
	V = bo
	W = f
	X = c7
	Y = da
	Z = c8
	aa = c9
	goto j
C:
	c0 = m.G1
	Fn7465(m, c0+20283, 670, c0+1473)
	a = m.M
	s = 0
	goto b
D:
	fO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fP = m.G43
	if fO == fP {
		goto aI
	}
	I = 0
	ah = k
	cm = b + 84
	cn = -2147483647
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fF
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	co = 0
	c = Fn7449(m, ah, cm, cn, co)
	a = m.M
	if I == co {
		goto E
	}
	cp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cp {
		goto E
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cq
	if cq != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
E:
	cr = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cr {
		goto X
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cs
	if cs != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
X:
	if c == 0 {
		goto C
	}
	ct = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[56])))
	bj = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[60])))
	fR = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, fQ, bj, fR)
	a = m.M
	if ai == 0 {
		goto aK
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cu {
		l = ai
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cu + 1
	l = ai
Y:
	fV = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fW = m.G43
	if fV == fW {
		goto aL
	}
	cB = b + 84
	J = 0
	aj = l
	cC = -2147483647
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	cD = 0
	ak = Fn7449(m, aj, cB, cC, cD)
	a = m.M
	if J == cD {
		goto F
	}
	cE = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cE {
		goto F
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cF
	if cF != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
F:
	cG = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cG {
		goto Z
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cH
	if cH != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
Z:
	cI = 671
	if ak == 0 {
		eX = cI
		goto O
	}
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	fX = m.G9
	h = Fn7449(m, fX, b+84, -2147483647, K)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cJ {
		goto aa
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cK
	if cK != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aa:
	if h != 0 {
		goto aN
	}
	cN = 0
	cO = cI
aO:
	cP = 0
	D = cP
	E = cN
	F = cO
	G = K
	H = cP
	goto a
aP:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto aQ
	}
	fL = m.G11
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = m.Env.PyErr_GivenExceptionMatches(m, cg, fM)
	a = m.M
	if fN == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	ch = Fn7466(m, bg)
	a = m.M
	if ch == 0 {
		goto C
	}
	k = ch
	goto D
G:
	b7 = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(b)+64))
	fG = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[56])))
	bg = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[57])))
	fH = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, fG, bg, fH)
	a = m.M
	if ag == 0 {
		goto aP
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < b8 {
		k = ag
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = b8 + 1
	k = ag
	goto D
K:
	if l2 != 1 {
		goto az
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < b3 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = b3 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = be
	fy = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(fy)))
	if aK < 1073741824 {
		goto aS
	}
	fz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fz
ab:
	fB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fB
	fC = m.G30
	b5 = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < b5 {
		goto aT
	}
	fD = m.G30
	*(*int32)(unsafe.Add(a, uint32(fD))) = b5 + 1
aT:
	b6 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b6
	fE = m.G5
	aL = fE
	bf = b6
	goto G
k:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aJ == 0 {
		goto d
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < b1 {
		goto d
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = b2
	if b2 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	goto d
L:
	bb = 0
	fk = m.G1
	fl = Fn7598(m, l3, l1+l2<<2, b+80, bb, b+64, l2, a9, fk+20287, bb)
	a = m.M
	if fl < bb {
		goto k
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bU != 0 {
		bc = bU
		goto aU
	}
	fm = m.G5
	bV = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < bV {
		goto aV
	}
	fn = m.G5
	*(*int32)(unsafe.Add(a, uint32(fn))) = bV + 1
aV:
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bW
	bc = bW
aU:
	fo = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if fo != 0 {
		goto aW
	}
	fp = m.G5
	bX = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < bX {
		goto aX
	}
	fq = m.G5
	*(*int32)(unsafe.Add(a, uint32(fq))) = bX + 1
aX:
	fr = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fr
aW:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bY != 0 {
		bd = bY
		goto aY
	}
	fs = m.G30
	bZ = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < bZ {
		goto aZ
	}
	ft = m.G30
	*(*int32)(unsafe.Add(a, uint32(ft))) = bZ + 1
aZ:
	b0 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b0
	bd = b0
aY:
	if l2 != 0 {
		aL = bc
		bf = bd
		goto G
	}
	fu = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if fu != 0 {
		aL = bc
		bf = bd
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aI + 20287
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aI + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aI + 98896
	fv = m.G10
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_Format(m, fw, aI+98279, b+32)
	a = m.M
	goto k
ay:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	bT = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bT {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = bT + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ba
	goto L
aS:
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b4))) = aK + 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b4
	if aK == 1073741823 {
		goto ab
	}
	fA = m.G5
	*(*int32)(unsafe.Add(a, uint32(fA))) = aK + 2
	goto ab
aI:
	bh = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ci {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = ci + 1
a1:
	cj = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cj {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cj + 1
a2:
	ck = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ck {
		goto ac
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cl
	if cl != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ac:
	I = bi
	ah = bh
	cm = b + 80
	cn = 2
	goto aJ
aK:
	cv = m.Env.PyErr_Occurred(m)
	a = m.M
	if cv == 0 {
		goto a3
	}
	fS = m.G11
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_GivenExceptionMatches(m, cv, fT)
	a = m.M
	if fU == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	cw = Fn7466(m, bj)
	a = m.M
	if cw == 0 {
		goto P
	}
	l = cw
	goto Y
aL:
	bk = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cx {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cx + 1
a4:
	cy = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cy {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = cy + 1
a5:
	cz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cz {
		goto ad
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cA
	if cA != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ad:
	cB = b + 80
	J = bl
	aj = bk
	cC = 2
	goto aM
c:
	f6 = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[61])))
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(f7)+72))
	if cV == 0 {
		goto a6
	}
	f8 = m.T0[cV].(func(*base.Module, int32, int32) int32)(m, c, cU)
	a = m.M
	e = f8
a7:
	if e != 0 {
		goto a8
	}
	D = 0
	E = h
	F = 677
	G = K
	H = d
	goto a
a9:
	f3 = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[62])))
	cT = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cT {
		d = bm
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cT + 1
	f4 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[62])))
	d = f5
	goto c
ba:
	cQ = 0
	aQ = Fn7659(m, aL, t, cQ)
	a = m.M
	if aQ != 0 {
		goto bb
	}
	L = 0
	dT = L
	aR = t
	dU = 673
	dV = L
	dW = L
	dX = cQ
	dY = L
	dZ = L
	d0 = L
	goto V
aN:
	fY = m.G5
	if aL == fY {
		goto a9
	}
	fZ = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[63])))
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(f0)+72))
	if cM == 0 {
		goto bc
	}
	f1 = m.T0[cM].(func(*base.Module, int32, int32) int32)(m, c, cL)
	a = m.M
	t = f1
bd:
	if t != 0 {
		goto ba
	}
	cN = h
	cO = 673
	goto aO
bc:
	f2 = m.Env.PyObject_GetAttr(m, c, cL)
	a = m.M
	t = f2
	goto bd
bb:
	cR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cR {
		d = aQ
		goto c
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cS
	if cS != 0 {
		d = aQ
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	d = aQ
	goto c
a6:
	f9 = m.Env.PyObject_GetAttr(m, c, cU)
	a = m.M
	e = f9
	goto a7
a8:
	cW = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[56])))
	bn = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[64])))
	gb = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, ga, bn, gb)
	a = m.M
	if al == 0 {
		goto be
	}
	cX = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cX {
		f = al
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = cX + 1
	f = al
	goto B
be:
	cY = m.Env.PyErr_Occurred(m)
	a = m.M
	if cY == 0 {
		goto ae
	}
	gc = m.G11
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = m.Env.PyErr_GivenExceptionMatches(m, cY, gd)
	a = m.M
	if ge != 0 {
		goto bf
	}
	D = e
	E = h
	F = 678
	G = K
	H = d
	goto a
ae:
	cZ = Fn7466(m, bn)
	a = m.M
	if cZ != 0 {
		f = cZ
		goto B
	}
	D = e
	E = h
	F = 678
	G = K
	H = d
	goto a
bf:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ae
aE:
	gi = m.Env.PyObject_GetAttr(m, c, c1)
	a = m.M
	i = gi
	goto aF
bg:
	gn = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[65])))
	gp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(gp)+72))
	if dc == 0 {
		goto bh
	}
	gq = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, c, db)
	a = m.M
	q = gq
bi:
	if q != 0 {
		goto bj
	}
	bq = 0
	R = e
	S = bq
	T = d
	U = 680
	V = bo
	W = f
	X = bq
	Y = n
	Z = i
	aa = bq
	goto j
aG:
	gj = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[66])))
	gk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(gk)+72))
	if c4 == 0 {
		goto bk
	}
	gl = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, c, c3)
	a = m.M
	n = gl
bl:
	if n != 0 {
		goto bg
	}
	c5 = 0
	c6 = 679
	c7 = c5
	c8 = i
	c9 = c5
	goto aH
bk:
	gm = m.Env.PyObject_GetAttr(m, c, c3)
	a = m.M
	n = gm
	goto bl
bh:
	gr = m.Env.PyObject_GetAttr(m, c, db)
	a = m.M
	q = gr
	goto bi
bj:
	dd = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[56])))
	br = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[67])))
	gt = *(*int32)(unsafe.Add(a, uint32(br)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, gs, br, gt)
	a = m.M
	if am == 0 {
		goto bm
	}
	de = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < de {
		o = am
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = de + 1
	o = am
af:
	gx = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gy = m.G43
	if gx == gy {
		goto bn
	}
	an = o
	N = 0
	dl = b + 84
	dm = -2147483647
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	dn = 0
	u = Fn7449(m, an, dl, dm, dn)
	a = m.M
	if N == dn {
		goto H
	}
	do = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < do {
		goto H
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dp
	if dp != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
H:
	dq = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dq {
		goto ag
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dr
	if dr != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ag:
	if u != 0 {
		goto bp
	}
	bM = 681
	bN = 0
	bO = f
	goto y
bm:
	df = m.Env.PyErr_Occurred(m)
	a = m.M
	if df == 0 {
		goto bq
	}
	gu = m.G11
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = m.Env.PyErr_GivenExceptionMatches(m, df, gv)
	a = m.M
	if gw == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	dg = Fn7466(m, br)
	a = m.M
	if dg == 0 {
		goto R
	}
	o = dg
	goto af
bn:
	bs = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < dh {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = dh + 1
br:
	di = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < di {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = di + 1
bs:
	dj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dj {
		goto ah
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dk
	if dk != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ah:
	an = bs
	N = bt
	dl = b + 80
	dm = 2
	goto bo
bp:
	gz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gA = m.G43
	if gz == gA {
		goto bt
	}
	r = 0
	dw = b + 80 | 4
	v = f
	dx = -2147483648
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	gB = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[68])))
	if w == 0 {
		goto bv
	}
	dy = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dy {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = dy + 1
bw:
	j = m.Env.PyObject_Vectorcall(m, v, dw, dx, w)
	a = m.M
	if r == 0 {
		goto I
	}
	dz = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dz {
		goto I
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dA
	if dA != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
I:
	dB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dB {
		goto ai
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dC
	if dC != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ai:
	dD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dD {
		goto aj
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dE
	if dE != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aj:
	dF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dF {
		goto ak
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dG
	if dG != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ak:
	dH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dH {
		goto al
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dI
	if dI != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
al:
	dJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dJ {
		goto am
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dK
	if dK != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
am:
	dL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dL {
		goto an
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dM
	if dM != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
an:
	if j != 0 {
		goto bx
	}
	dN = m.G1
	Fn7465(m, dN+20283, 678, dN+1473)
	a = m.M
	bP = e
	bQ = h
	bR = 0
	bS = d
	goto u
bt:
	bu = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ds {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = ds + 1
by:
	dt = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dt {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dt + 1
bz:
	du = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < du {
		goto ao
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dv
	if dv != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ao:
	r = bv
	dw = b + 80
	v = bu
	dx = 1
	goto bu
bv:
	dS = 678
	if r == 0 {
		bM = dS
		bN = u
		bO = v
		goto y
	}
	dT = e
	aR = r
	dU = dS
	dV = u
	dW = v
	dX = d
	dY = n
	dZ = i
	d0 = q
	goto V
bx:
	dO = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[56])))
	bw = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[69])))
	gD = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, gC, bw, gD)
	a = m.M
	if ao == 0 {
		goto bA
	}
	dP = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dP {
		g = ao
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dP + 1
	g = ao
	goto z
bA:
	dQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dQ == 0 {
		goto ap
	}
	gE = m.G11
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = m.Env.PyErr_GivenExceptionMatches(m, dQ, gF)
	a = m.M
	if gG != 0 {
		goto bB
	}
	D = e
	E = h
	F = 682
	G = j
	H = d
	goto a
ap:
	dR = Fn7466(m, bw)
	a = m.M
	if dR != 0 {
		g = dR
		goto z
	}
	D = e
	E = h
	F = 682
	G = j
	H = d
	goto a
bB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ap
aA:
	d5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d5 == 0 {
		goto aq
	}
	gJ = m.G11
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gL = m.Env.PyErr_GivenExceptionMatches(m, d5, gK)
	a = m.M
	if gL != 0 {
		goto bC
	}
	ab = e
	ac = j
	ad = d
	ae = 682
	af = g
	goto g
aq:
	d6 = Fn7466(m, bx)
	a = m.M
	if d6 != 0 {
		p = d6
		goto T
	}
	ab = e
	ac = j
	ad = d
	ae = 682
	af = g
	goto g
bC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aq
aB:
	by = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(p)+12))
	d7 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < d7 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = d7 + 1
bD:
	d8 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < d8 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = d8 + 1
bE:
	d9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d9 {
		goto ar
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ea
	if ea != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ar:
	aq = by
	eb = b + 80
	O = bz
	ec = 3
	goto aC
aD:
	ei = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ei {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ei + 1
bF:
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ej
	gO = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	P = m.Env.PyObject_VectorcallMethod(m, gP, b+80, int32(-2147483647), ej)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ek {
		goto as
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = el
	if el != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
as:
	if P == 0 {
		aT = e
		aU = j
		aV = d
		aW = 685
		aX = x
		aY = g
		goto Q
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gR = m.G43
	if gQ == gR {
		goto bG
	}
	eq = b + 80 | 4
	y = 0
	Q = g
	er = -2147483647
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	gS = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[71])))
	if z == 0 {
		eE = x
		eF = y
		eG = Q
		eH = P
		goto bI
	}
	es = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < es {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = es + 1
bJ:
	et = m.Env.PyObject_Vectorcall(m, Q, eq, er, z)
	a = m.M
	if y == 0 {
		goto J
	}
	eu = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eu {
		goto J
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ev
	if ev != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
J:
	ew = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ew {
		goto at
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ex
	if ex != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
at:
	ey = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ey {
		goto au
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ez
	if ez != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
au:
	eA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eA {
		goto av
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eB
	if eB != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
av:
	eC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eC {
		goto aw
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eD
	if eD != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aw:
	if et != 0 {
		aC = e
		aD = h
		aE = et
		aF = j
		aG = d
		goto M
	}
	aS = 0
	eE = aS
	eF = aS
	eG = aS
	eH = aS
bI:
	eI = 0
	bC = e
	bD = j
	bE = d
	bF = 682
	bG = eE
	bH = eF
	bI = eG
	bJ = eH
	bK = eI
	bL = eI
	goto S
bG:
	bA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	em = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < em {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = em + 1
bK:
	en = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < en {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = en + 1
bL:
	eo = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eo {
		goto ax
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ep
	if ep != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ax:
	eq = b + 80
	y = bB
	Q = bA
	er = 2
	goto bH
}
func Fn7691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bW, eQ, c, eR, bh, bi, bX, bj, eS, eT, G, aG, eU, eV, eW, aH int32
	var bY, t, eX, bZ, eY, eZ, bk, b0, e0, e1, aI, b1, bl, e2, e3, o int32
	var b2, b3, e4, aJ, e5, e6, e7, b4, b5, b6, e8, e9, b7, b8, b9, fa int32
	var aK, fb, ca, fc, cb, cc, cd, fd, bm, aL, aM, aN, ce, aO, h, ae int32
	var fe, cf, e, b, i, q, n, ff, fg, cg, fh, bn, ch, bo, ci, bp int32
	var cj, bq, ck, cl, fi, fj, fk, cm, cn, fl, fm, fn, fo, co, cp, cq int32
	var fp, fq, W, br, cr, cs, ct, fr, fs, ft, fu, fv, fw, fx, fy, fz int32
	var bs, cu, fA, fB, cv, cw, fC, X, k, cx, fD, bt, fE, af, cy, cz int32
	var fF, fG, fH, cA, H, bu, cB, cC, bv, Y, cD, cE, cF, cG, cH, cI int32
	var cJ, fI, bw, aP, cK, l, cL, fJ, fK, Z, bx, cM, cN, cO, fL, fM int32
	var fN, fO, fP, fQ, fR, fS, cP, cQ, fT, aa, cR, ag, cS, cT, ah, aQ int32
	var aR, cU, cV, cW, cX, cY, j, aS, cZ, c0, c1, aT, c2, fU, c3, c4 int32
	var ai, fV, fW, c5, c6, c7, c8, I, c9, fX, aj, fY, fZ, f0, f1, f2 int32
	var p, da, db, f3, f4, dc, f5, f6, f7, ak, dd, de, df, dg, dh, di int32
	var f8, f9, dj, ab, dk, dl, J, dm, dn, do, dp, dq, aU, dr, ga, ds int32
	var dt, K, gb, gc, du, dv, dw, dx, L, dy, gd, al, ge, gf, gg, gh int32
	var gi, am, dz, dA, dB, gj, gk, d, dC, dD, an, dE, dF, dG, dH, dI int32
	var dJ, dK, dL, dM, by, bz, bA, dN, dO, dP, bB, dQ, g, ao, gl, dR int32
	var gm, gn, gp, gq, dS, gr, ap, bC, dT, bD, dU, dV, dW, dX, aq, dY int32
	var dZ, bE, bF, bG, gs, gt, bH, d0, gu, bI, gv, d1, r, gw, gx, gy int32
	var gz, gA, aV, d2, d3, gB, gC, gD, d4, gE, gF, d5, gG, aW, bJ, aX int32
	var gH, gI, bK, d6, gJ, aY, d7, gK, aZ, bL, a0, gL, d8, gM, bM, gN int32
	var a1, d9, gO, ea, gP, a2, bN, a3, eb, gQ, ec, gR, bO, gS, a4, ed int32
	var gT, a5, bP, a6, ee, gU, gV, bQ, gW, a7, ef, s, gX, gY, gZ, g0 int32
	var g1, a8, eg, eh, u, g2, g3, ar, ei, ej, as, g4, f, ek, el, bR int32
	var g5, bS, v, em, en, eo, at, ep, eq, bT, bU, N, O, P, Q, w int32
	var R, S, T, U, er, es, x, y, z, A, B, C, D, E, V, et int32
	var eu, ev, ew, au, av, F, aw, ax, ay, az, ex, ey, ez, a9, ba, bb int32
	var bc, bd, be, eA, aA, ac, bf, aB, aC, aD, eB, eC, eD, eE, eF, eG int32
	var eH, eI, bg, eJ, eK, aE, aF int32
	var g6, g7, g8, eL, eM, g9, ha, eN, eO, eP, bV int64
	var hb, hc, hd, he, ad float64
	_, _, _, _, _ = eW, e7, fV, f9, gb
	bW = 0
	eQ = m.G0
	c = eQ - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bW
	eR = m.G1
	g6 = *(*int64)(unsafe.Add(a, uint32(eR)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = g6
	if l3 == bW {
		goto I
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bh < 0 {
		goto d
	}
	if bh == 0 {
		goto I
	}
	switch l2 {
	case 0:
		goto J
	case 1:
		goto au
	default:
	}
av:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ + 50507
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aJ + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aJ + 98896
	e5 = m.G10
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_Format(m, e6, aJ+98279, c)
	a = m.M
d:
	ez = m.G1
	Fn7465(m, ez+50503, 891, ez+1473)
	a = m.M
	aE = 0
	aF = c
k:
	m.G0 = aF + 64
	return aE
K:
	eB = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eB {
		goto L
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = eC
	if eC != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
L:
	if aB == 0 {
		goto r
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eD {
		goto r
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eE
	if eE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
r:
	if aD == 0 {
		goto s
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eF {
		goto s
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eG
	if eG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
s:
	if aC == 0 {
		goto t
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eH {
		goto t
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eI
	if eI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
t:
	bg = *(*int32)(unsafe.Add(a, uint32(ac)+52))
	if bg == 0 {
		aE = aA
		aF = ac
		goto k
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eJ {
		aE = aA
		aF = ac
		goto k
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = eK
	if eK != 0 {
		aE = aA
		aF = ac
		goto k
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	aE = aA
	aF = ac
	goto k
l:
	eA = m.G1
	Fn7465(m, eA+50503, bd, eA+1473)
	a = m.M
	aA = 0
	ac = a9
	bf = ba
	aB = bb
	aC = bc
	aD = be
	goto K
aw:
	b6 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e8 = m.G20
	if b6 == e8 {
		goto ax
	}
	e9 = m.G21
	if b6 != e9 {
		goto ay
	}
ax:
	b7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if b7 <= 1073741823 {
		goto az
	}
	aO = 0
	h = o
	ae = 0
u:
	fe = m.G30
	cf = 0
	e = fe
	b = aI
	i = cf
	q = aO
	n = cf
v:
	if ae != 0 {
		goto aA
	}
	ff = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fg = m.G20
	cg = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ff != fg {
		goto aB
	}
	if cg <= q {
		goto m
	}
	fh = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(fh+q<<2)))
	ch = *(*int32)(unsafe.Add(a, uint32(bn)))
	if ch < 1073741824 {
		bp = bn
		cj = ch
		goto M
	}
	bq = bn
N:
	j = bq
	aS = q + 1
aC:
	if n == 0 {
		goto w
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cZ {
		goto w
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c0
	if c0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	c1 = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[73])))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[74])))
	if c2 < 1 {
		goto O
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	if fU != 16 {
		goto O
	}
	c3 = m.G1
	c4 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[74]))) = c4
	ai = *(*int32)(unsafe.Add(a, uint32(c3+831140+c4<<2)+3124))
	eP = 0
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = eP
	*(*int64)(unsafe.Add(a, uint32(ai))) = eP
	fV = m.Env.PyObject_Init(m, ai, aT)
	a = m.M
	m.Env.PyObject_GC_Track(m, ai)
	a = m.M
	I = ai
aD:
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = j
	c9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c9 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = c9 + 1
aE:
	fX = m.G2
	aj = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[75])))
	fZ = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[76])))
	f0 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[77])))
	f1 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[78])))
	f2 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[79])))
	p = Fn7654(m, fY, fX+4264, fZ, I, f0, f1, f2)
	a = m.M
	if p == 0 {
		ak = I
		goto x
	}
	da = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < da {
		goto P
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = db
	if db != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
P:
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+60)))
	f4 = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+60)) = uint8(f4)
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = dc
	if f3 == dc {
		goto aF
	}
	f5 = m.G1
	f6 = m.G25
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	m.Env.PyErr_SetString(m, f7, f5+51657)
	a = m.M
	N = j
	O = b
	P = 0
	Q = c
	w = p
	R = e
	S = i
	T = 900
	U = h
f:
	er = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < er {
		goto Q
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = es
	if es != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Q:
	if U == 0 {
		au = N
		av = O
		F = P
		aw = Q
		ax = R
		ay = S
		az = T
		goto n
	}
	x = N
	y = O
	z = P
	A = Q
	B = R
	C = 0
	D = S
	E = T
	V = U
o:
	et = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < et {
		goto R
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eu
	if eu != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
R:
	if C == 0 {
		au = x
		av = y
		F = z
		aw = A
		ax = B
		ay = D
		az = E
		goto n
	}
	ev = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ev {
		au = x
		av = y
		F = z
		aw = A
		ax = B
		ay = D
		az = E
		goto n
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ew
	if ew != 0 {
		au = x
		av = y
		F = z
		aw = A
		ax = B
		ay = D
		az = E
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	au = x
	av = y
	F = z
	aw = A
	ax = B
	ay = D
	az = E
n:
	if F == 0 {
		goto y
	}
	ex = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ex {
		goto y
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ey
	if ey != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
y:
	a9 = aw
	ba = ax
	bb = av
	bc = ay
	bd = az
	be = au
	goto l
aG:
	if G == 0 {
		goto d
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b4 {
		goto d
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b5
	if b5 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto d
z:
	eX = m.G30
	bZ = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < bZ {
		goto aH
	}
	eY = m.G30
	*(*int32)(unsafe.Add(a, uint32(eY))) = bZ + 1
aH:
	eZ = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[62])))
	b0 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < b0 {
		aI = bk
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = b0 + 1
	e0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[62])))
	aI = e1
aI:
	b1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b1 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = b1 + 1
aJ:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bl
	e2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = t
	o = m.Env.PyObject_VectorcallMethod(m, e3, c+56, int32(-2147483647), bl)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b2 {
		goto S
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b3
	if b3 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
S:
	e4 = m.G30
	if o != 0 {
		goto aw
	}
	a9 = c
	ba = e4
	bb = aI
	bc = bl
	bd = 899
	be = 0
	goto l
I:
	if l2 != 1 {
		goto av
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	bY = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bY {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bY + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aH
	t = aH
	goto z
J:
	bj = 0
	eS = m.G1
	eT = Fn7598(m, l3, l1+l2<<2, c+56, bj, c+52, l2, bh, eS+50507, bj)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if eT < bj {
		goto aG
	}
	if l2 != 0 {
		t = G
		goto z
	}
	if G != 0 {
		t = G
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aG + 50507
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aG + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aG + 98896
	eU = m.G10
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_Format(m, eV, aG+98279, c+32)
	a = m.M
	goto d
au:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	bX = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < bX {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = bX + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bi
	goto J
T:
	if 1073741823 < bm {
		aO = aL
		h = aM
		ae = aN
		goto u
	}
	ce = bm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ce
	if ce != 0 {
		aO = aL
		h = aM
		ae = aN
		goto u
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	aO = aL
	h = aM
	ae = aN
	goto u
ay:
	fa = m.G30
	aK = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if aK != 0 {
		goto aM
	}
	cb = fa
	cc = 0
aN:
	cd = 0
	N = cd
	O = aI
	P = 0
	Q = c
	w = o
	R = cb
	S = cd
	T = 899
	U = cc
	goto f
az:
	b8 = b7 + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = b8
	b9 = 0
	bm = b8
	aL = b9
	aM = o
	aN = b9
	goto T
aO:
	fd = *(*int32)(unsafe.Add(a, uint32(o)))
	bm = fd
	aL = -1
	aM = aK
	aN = ca
	goto T
aM:
	fb = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(fb)+112))
	fc = m.G30
	if ca != 0 {
		goto aO
	}
	cb = fc
	cc = aK
	goto aN
aP:
	x = j
	y = b
	z = 0
	A = c
	B = J
	C = bT
	D = i
	E = bU
	V = h
	goto o
U:
	x = n
	y = b
	z = cV
	A = c
	B = e
	C = cW
	D = i
	E = cX
	V = cY
	goto o
p:
	cU = 0
	cV = cU
	cW = cU
	cX = aQ
	cY = aR
	goto U
m:
	cm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cm {
		goto V
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cn
	if cn != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
V:
	fl = m.G31
	if e == fl {
		goto W
	}
	fm = m.G30
	if e == fm {
		goto W
	}
	fn = m.G5
	if e != fn {
		goto aQ
	}
W:
	fo = m.G31
	cp = base.B2i32(e == fo)
aR:
	if cp == 0 {
		goto aS
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fp = m.G36
	fq = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[80])))
	if cq != fp {
		goto aT
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if br&1 == 0 {
		goto aU
	}
	cr = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cr {
		k = W
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cr + 1
	k = W
X:
	cx = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[56])))
	bt = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[81])))
	fE = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, fD, bt, fE)
	a = m.M
	if af == 0 {
		goto aV
	}
	cy = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cy {
		H = af
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cy + 1
	H = af
Y:
	bu = m.Env.PyObject_Size(m, H)
	a = m.M
	if bu != -1 {
		goto aW
	}
	N = n
	O = b
	P = 0
	Q = c
	w = H
	R = e
	S = i
	T = 905
	U = k
	goto f
aA:
	ck = m.T0[ae].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if ck != 0 {
		j = ck
		aS = q
		goto aC
	}
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto m
	}
	fi = m.G22
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = Fn7464(m, cl, fj)
	a = m.M
	if fk != 0 {
		goto aX
	}
	aQ = 899
	aR = h
	goto p
M:
	*(*int32)(unsafe.Add(a, uint32(bp))) = cj + 1
	bq = bp
	goto N
aB:
	if cg <= q {
		goto m
	}
	bo = *(*int32)(unsafe.Add(a, uint32(h+16+q<<2)))
	ci = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ci {
		bq = bo
		goto N
	}
	bp = bo
	cj = ci
	goto M
aX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
aQ:
	co = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= co {
		cp = co
		goto aR
	}
	a9 = c
	ba = e
	bb = b
	bc = i
	bd = 903
	be = n
	goto l
Z:
	aQ = 905
	aR = k
	goto p
g:
	aA = ah
	ac = c
	bf = e
	aB = b
	aC = i
	aD = n
	goto K
h:
	if X != 0 {
		k = X
		goto X
	}
	a9 = c
	ba = e
	bb = b
	bc = i
	bd = 905
	be = n
	goto l
aY:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cs != 0 {
		goto aZ
	}
	cw = cv
a0:
	fC = m.Env.PyLong_FromLong(m, cw+3)
	a = m.M
	X = fC
	goto h
aS:
	fz = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[62])))
	cu = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cu {
		ah = bs
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cu + 1
	fA = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[62])))
	ah = fB
	goto g
aT:
	fw = m.G35
	if cq != fw {
		goto a1
	}
	hb = *(*float64)(unsafe.Add(a, uint32(b)+8))
	fx = m.Env.PyFloat_FromDouble(m, base.F64_add(hb, float64(3)))
	a = m.M
	X = fx
	goto h
aU:
	cs = br & 2
	ct = int32(uint32(br) >> 3)
	if ct == 1 {
		goto aY
	}
	if ct != 2 {
		goto a2
	}
	g7 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	g8 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	eL = g7<<30 | g8
	if cs != 0 {
		goto a3
	}
	eM = eL
a4:
	fr = m.Env.PyLong_FromLongLong(m, eM+3)
	a = m.M
	X = fr
	goto h
a2:
	fs = m.G36
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+48))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.T0[fu].(func(*base.Module, int32, int32) int32)(m, W, b)
	a = m.M
	X = fv
	goto h
a3:
	eM = 0 - eL
	goto a4
a1:
	fy = m.Env.PyNumber_Add(m, W, b)
	a = m.M
	X = fy
	goto h
aZ:
	cw = 0 - cv
	goto a0
aV:
	cz = m.Env.PyErr_Occurred(m)
	a = m.M
	if cz == 0 {
		goto a5
	}
	fF = m.G11
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_GivenExceptionMatches(m, cz, fG)
	a = m.M
	if fH == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a5:
	cA = Fn7466(m, bt)
	a = m.M
	if cA == 0 {
		goto Z
	}
	H = cA
	goto Y
aW:
	cB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cB {
		goto aa
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cC
	if cC != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aa:
	bv = 905
	Y = m.Env.PyLong_FromSsize_t(m, bu)
	a = m.M
	if Y == 0 {
		aQ = bv
		aR = k
		goto p
	}
	cD = 0
	cE = Fn7656(m, k, Y)
	a = m.M
	if cE < cD {
		cV = cD
		cW = Y
		cX = bv
		cY = k
		goto U
	}
	cF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cF {
		goto ab
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cG
	if cG != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ab:
	if cE == 0 {
		goto a6
	}
	cH = *(*int32)(unsafe.Add(a, uint32(k)))
	if cH <= 1073741823 {
		goto a7
	}
	l = k
A:
	cL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fJ = m.G36
	fK = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[82])))
	if cL != fJ {
		goto a8
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if bx&1 == 0 {
		goto a9
	}
	cM = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cM {
		ag = Z
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cM + 1
	ag = Z
ac:
	cS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cS {
		ah = ag
		goto g
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cT
	if cT != 0 {
		ah = ag
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	ah = ag
	goto g
ad:
	if 1073741823 < bw {
		l = aP
		goto A
	}
	cK = bw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cK
	if cK != 0 {
		l = aP
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	l = aP
	goto A
a6:
	cJ = m.Env.PyLong_FromSsize_t(m, bu)
	a = m.M
	if cJ == 0 {
		aQ = bv
		aR = k
		goto p
	}
	fI = *(*int32)(unsafe.Add(a, uint32(k)))
	bw = fI
	aP = cJ
	goto ad
a7:
	cI = cH + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = cI
	bw = cI
	aP = k
	goto ad
i:
	if aa != 0 {
		ag = aa
		goto ac
	}
	cR = 0
	N = n
	O = b
	P = cR
	Q = c
	w = l
	R = e
	S = i
	T = 905
	U = cR
	goto f
ba:
	cP = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if cN != 0 {
		goto bb
	}
	cQ = cP
bc:
	fT = m.Env.PyLong_FromLong(m, cQ+1)
	a = m.M
	aa = fT
	goto i
a8:
	fQ = m.G35
	if cL != fQ {
		goto bd
	}
	hc = *(*float64)(unsafe.Add(a, uint32(l)+8))
	fR = m.Env.PyFloat_FromDouble(m, base.F64_add(hc, float64(1)))
	a = m.M
	aa = fR
	goto i
a9:
	cN = bx & 2
	cO = int32(uint32(bx) >> 3)
	if cO == 1 {
		goto ba
	}
	if cO != 2 {
		goto be
	}
	g9 = int64(*(*uint32)(unsafe.Add(a, uint32(l)+16)))
	ha = int64(*(*uint32)(unsafe.Add(a, uint32(l)+12)))
	eN = g9<<30 | ha
	if cN != 0 {
		goto bf
	}
	eO = eN
bg:
	fL = m.Env.PyLong_FromLongLong(m, eO+1)
	a = m.M
	aa = fL
	goto i
be:
	fM = m.G36
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+48))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = m.T0[fO].(func(*base.Module, int32, int32) int32)(m, Z, l)
	a = m.M
	aa = fP
	goto i
bf:
	eO = 0 - eN
	goto bg
bd:
	fS = m.Env.PyNumber_Add(m, Z, l)
	a = m.M
	aa = fS
	goto i
bb:
	cQ = 0 - cP
	goto bc
B:
	goto aP
bh:
	if i == 0 {
		goto C
	}
	dN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dN {
		goto C
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dO
	if dO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	dP = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dP {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = dP + 1
bi:
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bB {
		g = bB
		goto bj
	}
	dQ = bB + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = dQ
	g = dQ
bj:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gl = m.G35
	if ao != gl {
		goto bk
	}
	dR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gm = m.G35
	if dR != gm {
		goto bl
	}
	hd = *(*float64)(unsafe.Add(a, uint32(b)+8))
	he = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_gt(hd, he) != 0 {
		goto b
	}
	f = g
a:
	if 1073741823 < f {
		bR = d
		goto D
	}
	ek = f + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ek
	bS = ek
	v = d
bm:
	if 1073741823 < bS {
		goto ae
	}
	em = bS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = em
	if em != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ae:
	en = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < en {
		goto af
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = eo
	if eo != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
af:
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < at {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = at + 1
	if at == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = at
	if at != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
E:
	ep = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ep {
		e = J
		b = v
		i = d
		q = aS
		n = j
		goto v
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = eq
	if eq != 0 {
		e = J
		b = v
		i = d
		q = aS
		n = j
		goto v
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = J
	b = v
	i = d
	q = aS
	n = j
	goto v
F:
	x = j
	y = b
	z = 0
	A = c
	B = by
	C = bz
	D = i
	E = bA
	V = h
	goto o
ag:
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
	by = dL
	bz = 0
	bA = dM
	goto F
aF:
	f8 = m.G5
	f9 = Fn7487(m, p, f8, c+56)
	a = m.M
	dj = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+60)) = uint8(dj)
	ab = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if ab != 0 {
		goto bn
	}
	N = j
	O = b
	P = dj
	Q = c
	w = p
	R = e
	S = i
	T = 900
	U = h
	goto f
x:
	dd = 900
	de = m.G1
	Fn7465(m, de+28557, dd, de+1473)
	a = m.M
	df = 0
	dg = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dg {
		by = e
		bz = df
		bA = dd
		goto F
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dh
	di = 900
	if dh == 0 {
		dK = ak
		dL = e
		dM = di
		goto ag
	}
	by = e
	bz = df
	bA = di
	goto F
O:
	fW = *(*int32)(unsafe.Add(a, uint32(aT)+152))
	c5 = m.T0[fW].(func(*base.Module, int32, int32) int32)(m, aT, 0)
	a = m.M
	if c5 != 0 {
		I = c5
		goto aD
	}
	c6 = m.G5
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < c7 {
		ak = c6
		goto x
	}
	c8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c8))) = c7 + 1
	ak = c8
	goto x
bn:
	dk = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dk {
		goto ah
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dl
	if dl != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ah:
	J = Fn7681(m, e, ab, 1)
	a = m.M
	if J == 0 {
		x = j
		y = b
		z = 0
		A = c
		B = e
		C = ab
		D = i
		E = 900
		V = h
		goto o
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dm {
		goto ai
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dn
	if dn != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ai:
	do = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < do {
		goto aj
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dp
	if dp != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aj:
	dq = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[83])))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[84])))
	if dr < 1 {
		goto ak
	}
	ga = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	if ga != 28 {
		goto ak
	}
	ds = m.G1
	dt = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[84]))) = dt
	K = *(*int32)(unsafe.Add(a, uint32(ds+831140+dt<<2)+3160))
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = 0
	bV = 0
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = bV
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = bV
	*(*int64)(unsafe.Add(a, uint32(K))) = bV
	gb = m.Env.PyObject_Init(m, K, aU)
	a = m.M
	m.Env.PyObject_GC_Track(m, K)
	a = m.M
	L = K
bo:
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = j
	dy = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dy {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = dy + 1
bp:
	gd = m.G2
	al = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[75])))
	gf = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[85])))
	gg = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[77])))
	gh = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[78])))
	gi = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[79])))
	am = Fn7654(m, ge, gd+4265, gf, L, gg, gh, gi)
	a = m.M
	if am == 0 {
		an = L
		goto G
	}
	dz = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dz {
		goto al
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dA
	if dA != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
al:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = dB
	gj = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = am
	d = Fn7449(m, gk, c+60, -2147483647, dB)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dC {
		goto am
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dD
	if dD != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
am:
	if d != 0 {
		goto bh
	}
	bT = 0
	bU = 901
	goto B
G:
	dE = 901
	dF = m.G1
	Fn7465(m, dF+28557, dE, dF+1473)
	a = m.M
	dG = 0
	dH = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dH {
		bT = dG
		bU = dE
		goto B
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dI
	dJ = 901
	if dI != 0 {
		bT = dG
		bU = dJ
		goto B
	}
	dK = an
	dL = J
	dM = dJ
	goto ag
ak:
	gc = *(*int32)(unsafe.Add(a, uint32(aU)+152))
	du = m.T0[gc].(func(*base.Module, int32, int32) int32)(m, aU, 0)
	a = m.M
	if du != 0 {
		L = du
		goto bo
	}
	dv = m.G5
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < dw {
		an = dv
		goto G
	}
	dx = m.G5
	*(*int32)(unsafe.Add(a, uint32(dx))) = dw + 1
	an = dx
	goto G
D:
	g5 = *(*int32)(unsafe.Add(a, uint32(d)))
	bS = g5
	v = bR
	goto bm
b:
	el = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < el {
		bR = b
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = el + 1
	bR = b
	goto D
j:
	if as != 0 {
		goto b
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(d)))
	f = g4
	goto a
an:
	as = base.B2i32(0 < ej)
	goto j
H:
	if ar == 0 {
		f = g
		goto a
	}
	if ap&2 != 0 {
		goto bq
	}
	ei = ar
br:
	ej = ei
	goto an
q:
	N = j
	O = b
	P = d
	Q = c
	w = b
	R = J
	S = d
	T = 902
	U = h
	goto f
bs:
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ar = g2 - g3
	goto H
c:
	if u < 0 {
		goto q
	}
	as = u
	goto j
e:
	s = m.Env.PyObject_RichCompare(m, b, d, int32(4))
	a = m.M
	if s == 0 {
		goto q
	}
	gX = m.G31
	if s == gX {
		goto ao
	}
	gY = m.G30
	if s == gY {
		goto ao
	}
	gZ = m.G5
	if s != gZ {
		goto bt
	}
ao:
	g0 = m.G31
	a8 = base.B2i32(s == g0)
bu:
	eg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eg {
		u = a8
		goto c
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eh
	if eh != 0 {
		u = a8
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	u = a8
	goto c
bk:
	gq = m.G36
	if ao != gq {
		goto bv
	}
	if b == d {
		f = g
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gr = m.G36
	if dS != gr {
		goto bw
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ap != bC {
		goto bx
	}
	aq = int32(uint32(ap) >> 3)
by:
	if aq == 0 {
		f = g
		goto a
	}
	if aq == 1 {
		goto bs
	}
	dY = aq << 2
	dZ = 8
	bE = aq
	bF = b + dY + dZ
	bG = d + dY + dZ
bz:
	gs = *(*int32)(unsafe.Add(a, uint32(bF)))
	gt = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = gs - gt
	if uint32(bE) < 2 {
		ar = bH
		goto H
	}
	d0 = -4
	if bH == 0 {
		bE = bE + -1
		bF = bF + d0
		bG = bG + d0
		goto bz
	}
	ar = bH
	goto H
bl:
	gn = m.G36
	if dR != gn {
		goto e
	}
	gp = Fn7661(m, b, d)
	a = m.M
	u = gp
	goto c
bv:
	gB = m.G17
	if ao != gB {
		goto bA
	}
	if b == d {
		f = g
		goto a
	}
	gC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gD = m.G17
	if gC != gD {
		goto e
	}
	d4 = m.Env.PyUnicode_Compare(m, b, d)
	a = m.M
	if d4 != -1 {
		goto bB
	}
	gE = m.Env.PyErr_Occurred(m)
	a = m.M
	if gE != 0 {
		goto q
	}
bB:
	as = base.B2i32(0 < d4)
	goto j
bw:
	gu = m.G35
	if dS != gu {
		goto e
	}
	ad = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(bI) {
		goto bC
	}
	gv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if base.F64_lt(ad, base.F64_convert_i32_s(gv*(1-bI&3))) != 0 {
		goto b
	}
	f = g
	goto a
bx:
	dT = 3
	bD = ap & dT
	dU = bC & dT
	if !(uint32(bD) <= uint32(dU)) {
		as = 0
		goto j
	}
	if !(uint32(dU) <= uint32(bD)) {
		as = 1
		goto j
	}
	dV = 3
	dW = int32(uint32(ap) >> (uint(dV) % 32))
	dX = (dW - int32(uint32(bC)>>(uint(dV)%32))) * (1 - bD)
	if dX != 0 {
		ej = dX
		goto an
	}
	aq = dW
	goto by
bC:
	if uint64(base.I64_reinterpret_f64(ad)<<1) < 18437736874454810624 {
		goto bD
	}
	if base.F64_lt(ad, float64(0)) != 0 {
		goto b
	}
	f = g
	goto a
bD:
	d1 = bI & 3
	if base.F64_ge(ad, float64(0)) == 0 {
		goto bE
	}
	if 1 < uint32(d1) {
		f = g
		goto a
	}
	if base.F64_lt(ad, float64(1.073741824e+09)) != 0 {
		goto b
	}
bF:
	r = m.Env.PyObject_RichCompare(m, b, d, int32(4))
	a = m.M
	if r == 0 {
		goto q
	}
	gw = m.G31
	if r == gw {
		goto ap
	}
	gx = m.G30
	if r == gx {
		goto ap
	}
	gy = m.G5
	if r != gy {
		goto bG
	}
ap:
	gz = m.G31
	aV = base.B2i32(r == gz)
bH:
	d2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d2 {
		u = aV
		goto c
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d3
	if d3 != 0 {
		u = aV
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	u = aV
	goto c
bE:
	if d1 == 0 {
		goto b
	}
	if base.F64_gt(ad, float64(-1.073741824e+09)) != 0 {
		f = g
		goto a
	}
	goto bF
bG:
	gA = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	aV = gA
	goto bH
bA:
	gF = m.G37
	if ao != gF {
		goto bI
	}
	if b == d {
		f = g
		goto a
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gG = m.G37
	if d5 != gG {
		goto bJ
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aW < bJ {
		goto bK
	}
	aX = bJ
bL:
	if aX != 0 {
		goto bM
	}
	if aW != 0 {
		goto b
	}
	f = g
	goto a
bI:
	gO = m.G38
	if ao != gO {
		goto e
	}
	if b == d {
		f = g
		goto a
	}
	ea = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gP = m.G38
	if ea != gP {
		goto bN
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a2 < bN {
		goto bO
	}
	a3 = bN
bP:
	if a3 != 0 {
		goto bQ
	}
	if a2 != 0 {
		goto b
	}
	f = g
	goto a
bJ:
	gK = m.G38
	if d5 != gK {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aZ < bL {
		goto bR
	}
	a0 = bL
bS:
	if a0 != 0 {
		goto bT
	}
	if aZ != 0 {
		goto b
	}
	f = g
	goto a
bM:
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	bK = gH - gI
	if aX < 2 {
		aY = bK
		goto aq
	}
	if bK != 0 {
		aY = bK
		goto aq
	}
	d6 = 16
	gJ = m.Env.Memcmp(m, b+d6, d+d6, aX)
	a = m.M
	aY = gJ
aq:
	if aY != 0 {
		goto bU
	}
	d7 = aW - bJ
bV:
	if 0 < d7 {
		goto b
	}
	f = g
	goto a
bK:
	aX = aW
	goto bL
bU:
	d7 = aY
	goto bV
bT:
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(d8))))
	bM = gL - gM
	if a0 < 2 {
		a1 = bM
		goto ar
	}
	if bM != 0 {
		a1 = bM
		goto ar
	}
	gN = m.Env.Memcmp(m, b+16, d8, a0)
	a = m.M
	a1 = gN
ar:
	if a1 != 0 {
		goto bW
	}
	d9 = aZ - bL
bX:
	if 0 < d9 {
		goto b
	}
	f = g
	goto a
bR:
	a0 = aZ
	goto bS
bW:
	d9 = a1
	goto bX
bN:
	gT = m.G37
	if ea != gT {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a5 < bP {
		goto bY
	}
	a6 = bP
bZ:
	if a6 != 0 {
		goto b0
	}
	if a5 != 0 {
		goto b
	}
	f = g
	goto a
bQ:
	eb = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(eb))))
	ec = *(*int32)(unsafe.Add(a, uint32(d)+20))
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(ec))))
	bO = gQ - gR
	if a3 < 2 {
		a4 = bO
		goto as
	}
	if bO != 0 {
		a4 = bO
		goto as
	}
	gS = m.Env.Memcmp(m, eb, ec, a3)
	a = m.M
	a4 = gS
as:
	if a4 != 0 {
		goto b1
	}
	ed = a2 - bN
b2:
	if 0 < ed {
		goto b
	}
	f = g
	goto a
bO:
	a3 = a2
	goto bP
b1:
	ed = a4
	goto b2
b0:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	bQ = gU - gV
	if a6 < 2 {
		a7 = bQ
		goto at
	}
	if bQ != 0 {
		a7 = bQ
		goto at
	}
	gW = m.Env.Memcmp(m, ee, d+16, a6)
	a = m.M
	a7 = gW
at:
	if a7 != 0 {
		goto b3
	}
	ef = a5 - bP
b4:
	if ef <= 0 {
		f = g
		goto a
	}
	goto b
bY:
	a6 = a5
	goto bZ
b3:
	ef = a7
	goto b4
bt:
	g1 = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	a8 = g1
	goto bu
bq:
	ei = 0 - ar
	goto br
}
func Fn8198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var be, dT, b, dU, aI, aJ, bf, aK, dV, dW, H, aB, dX, dY, dZ, aC int32
	var bg, aL, bh, d0, aM, d1, Z, bi, aD, d2, d3, d4, bj, bk, bl, d5 int32
	var d6, d7, bm, l, d8, d9, aN, aO, bn, bo, bp, bq, Q, aa, br, bs int32
	var c, bt, bu, bv, bw, ea, eb, bx, ec, by, ed, ee, aP, bz, u, ef int32
	var bA, eg, bB, eh, ei, e, bC, bD, ej, ab, ek, el, aQ, em, en, eo int32
	var bE, n, bF, ep, eq, er, es, et, aR, bG, bH, bI, eu, ac, bJ, bK int32
	var ev, ew, ex, aS, ey, ez, eA, eB, eC, eD, eE, R, bL, bM, bN, I int32
	var bO, eF, aT, eG, ad, bP, bQ, eH, eI, eJ, bR, J, bS, bT, bU, bV int32
	var bW, aU, S, bX, v, bY, bZ, eK, b0, eL, b1, eM, eN, f, b2, b3 int32
	var b4, eO, ae, eP, eQ, aV, eR, eS, eT, b5, o, eU, eV, eW, eX, eY int32
	var aW, b6, b7, b8, eZ, af, b9, ca, cb, e0, aX, e1, ag, cc, cd, e2 int32
	var e3, e4, ce, cf, i, aY, ah, w, cg, ch, ci, e5, e6, e7, e8, e9 int32
	var fa, fb, ai, cj, ck, fc, fd, aZ, a0, cl, cm, cn, co, aj, cp, T int32
	var cq, U, cr, cs, ct, cu, cv, cw, aE, fe, cx, cy, cz, x, ff, cA int32
	var fg, cB, fh, fi, g, cC, cD, fj, ak, fk, fl, a1, fm, fn, fo, cE int32
	var p, fp, fq, fr, fs, ft, a2, cF, cG, cH, fu, al, cI, cJ, fv, fw int32
	var cK, fx, cL, fy, fz, fA, fB, V, cM, cN, K, cO, fC, a3, fD, am int32
	var cP, cQ, fE, fF, fG, cR, L, cS, cT, cU, cV, cW, W, y, cX, cY int32
	var fH, cZ, fI, c0, fJ, fK, h, c1, c2, fL, an, fM, fN, a4, fO, fP int32
	var fQ, c3, q, fR, fS, fT, fU, fV, a5, c4, c5, c6, fW, ao, c7, c8 int32
	var c9, fX, a6, fY, ap, da, db, fZ, f0, f1, dc, j, N, dd, de, df int32
	var f2, f3, f4, f5, f6, f7, f8, aq, dg, dh, f9, ga, a7, a8, di, dj int32
	var dk, dl, X, dm, dn, ar, Y, do, dp, dq, dr, ds, dt, du, gb, dv int32
	var dw, dx, gc, dy, gd, dz, ge, gf, a9, ba, bb, dA, as, at, dB, r int32
	var k, s, t, dC, dD, bc, z, A, B, C, dE, dF, au, av, aw, bd int32
	var dG, D, E, F, G, dH, dI, O, ax, ay, dJ, dK, aF, aG, dL, dM int32
	var d, dN, az, dO, dP, P, aH, dQ, dR, dS, aA int32
	var gg int64
	_, _, _, _ = dZ, d4, e9, f6
	be = 0
	dT = m.G0
	b = dT - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = be
	dU = m.G1
	gg = *(*int64)(unsafe.Add(a, uint32(dU)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gg
	if l3 == be {
		goto E
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aI < 0 {
		goto e
	}
	if aI == 0 {
		goto E
	}
	switch l2 {
	case 0:
		goto F
	case 1:
		goto az
	default:
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aD + 65781
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aD + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aD + 98896
	d2 = m.G10
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_Format(m, d3, aD+98279, b+32)
	a = m.M
e:
	dS = m.G1
	Fn7966(m, dS+65742, 584, dS+1698)
	a = m.M
	aA = 0
i:
	m.G0 = b + 96
	return aA
j:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aH == 0 {
		aA = P
		goto i
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dQ {
		aA = P
		goto i
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dR
	if dR != 0 {
		aA = P
		goto i
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	aA = P
	goto i
u:
	dO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dO {
		P = az
		goto j
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dP
	if dP != 0 {
		P = az
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	P = az
	goto j
a:
	dN = m.G1
	Fn7966(m, dN+65742, d, dN+1698)
	a = m.M
	az = 0
	goto u
G:
	dL = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dL {
		d = aF
		goto a
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dM
	if dM != 0 {
		d = aF
		goto a
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	d = aF
	goto a
k:
	if O == 0 {
		goto v
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dJ {
		goto v
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dK
	if dK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
v:
	if ay == 0 {
		d = ax
		goto a
	}
	aF = ax
	aG = ay
	goto G
f:
	dH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dH {
		O = D
		ax = F
		ay = G
		goto k
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dI
	if dI != 0 {
		O = D
		ax = F
		ay = G
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	O = D
	ax = F
	ay = G
	goto k
H:
	dG = 0
	D = dG
	E = I
	F = 592
	G = dG
	goto f
l:
	bd = 0
	if av == bd {
		O = au
		ax = aw
		ay = bd
		goto k
	}
	D = au
	E = av
	F = aw
	G = bd
	goto f
g:
	dE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dE {
		au = A
		av = B
		aw = C
		goto l
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dF
	if dF != 0 {
		au = A
		av = B
		aw = C
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	au = A
	av = B
	aw = C
	goto l
b:
	dC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dC {
		goto I
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dD
	if dD != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
I:
	bc = 0
	if r == bc {
		au = bc
		av = s
		aw = t
		goto l
	}
	z = r
	A = bc
	B = s
	C = t
	goto g
h:
	dB = 0
	r = dB
	k = as
	s = dB
	t = at
	goto b
c:
	x = Fn8133(m, c, -1, 1)
	a = m.M
	if x != 0 {
		goto aB
	}
	d = 595
	goto a
J:
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
	goto c
w:
	aY = 594
	ah = 0
	w = Fn8133(m, c, ah, ah)
	a = m.M
	if w != 0 {
		goto aC
	}
	z = i
	A = 0
	B = ah
	C = aY
	goto g
x:
	cf = m.G1
	Fn7966(m, cf+65742, 586, cf+1698)
	a = m.M
	P = 0
	goto j
y:
	d8 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d9 = m.G43
	if d8 == d9 {
		goto aD
	}
	Q = 0
	aa = l
	br = b + 92
	bs = -2147483647
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	c = Fn7958(m, aa, br, bs)
	a = m.M
	if Q == 0 {
		goto z
	}
	bt = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bt {
		goto z
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bu
	if bu != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
z:
	bv = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bv {
		goto K
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bw
	if bw != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
K:
	if c == 0 {
		goto x
	}
	ea = m.Env.PyObject_Size(m, c)
	a = m.M
	switch ea + 1 {
	case 0:
		d = 587
		goto a
	case 1:
		goto aF
	default:
	}
	bz = 0
	u = Fn8133(m, c, bz, bz)
	a = m.M
	if u != 0 {
		goto aG
	}
	d = 589
	goto a
aH:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto aI
	}
	d5 = m.G11
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_GivenExceptionMatches(m, bl, d6)
	a = m.M
	if d7 == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	bm = Fn7969(m, aM)
	a = m.M
	if bm == 0 {
		goto x
	}
	l = bm
	goto y
aJ:
	if H == 0 {
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bj {
		goto e
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bk
	if bk != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto e
A:
	bh = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[88])))
	aM = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[89])))
	d1 = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, d0, aM, d1)
	a = m.M
	if Z == 0 {
		goto aH
	}
	bi = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bi {
		l = Z
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bi + 1
	l = Z
	goto y
E:
	if l2 != 1 {
		goto aA
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bg {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bg + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC
	aL = aC
	goto A
F:
	aK = 0
	dV = m.G1
	dW = Fn8112(m, l3, l1+l2<<2, b+88, aK, b+84, l2, aI, dV+65781, aK)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if dW < aK {
		goto aJ
	}
	if l2 != 0 {
		aL = H
		goto A
	}
	if H != 0 {
		aL = H
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB + 65781
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aB + 98896
	dX = m.G10
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_Format(m, dY, aB+98279, b+64)
	a = m.M
	goto e
az:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bf = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bf {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bf + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aJ
	goto F
aD:
	aN = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bn {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bn + 1
aM:
	bo = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bo {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bo + 1
aN:
	bp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bp {
		goto L
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bq
	if bq != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	Q = aO
	aa = aN
	br = b + 88
	bs = 2
	goto aE
aF:
	eb = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[90])))
	ec = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = *(*int32)(unsafe.Add(a, uint32(ec)+72))
	if by == 0 {
		goto aO
	}
	ed = m.T0[by].(func(*base.Module, int32, int32) int32)(m, c, bx)
	a = m.M
	aP = ed
aP:
	if aP != 0 {
		az = aP
		goto u
	}
	d = 588
	goto a
aO:
	ee = m.Env.PyObject_GetAttr(m, c, bx)
	a = m.M
	aP = ee
	goto aP
aG:
	ef = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[91])))
	eg = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(eg)+72))
	if bB == 0 {
		goto aQ
	}
	eh = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, u, bA)
	a = m.M
	e = eh
aR:
	if e != 0 {
		goto aS
	}
	as = u
	at = 589
	goto h
aQ:
	ei = m.Env.PyObject_GetAttr(m, u, bA)
	a = m.M
	e = ei
	goto aR
aS:
	bC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bC {
		goto M
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bD
	if bD != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
M:
	ej = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[92])))
	ek = m.G5
	if ab != ek {
		goto aT
	}
	el = m.G5
	if e != el {
		goto m
	}
	ac = 1
n:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bJ {
		goto N
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bK
	if bK != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
N:
	if ac == 0 {
		goto aU
	}
	ev = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ew = m.G20
	ex = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[93])))
	if ev != ew {
		goto aV
	}
	ey = Fn8199(m, c, aS)
	a = m.M
	R = ey
O:
	if R != 0 {
		goto aW
	}
	d = 590
	goto a
aX:
	eu = m.Env.PyUnicode_Equal(m, e, ab)
	a = m.M
	ac = base.B2i32(eu != 0)
	goto n
m:
	bE = 589
	n = m.Env.PyObject_RichCompare(m, e, ab, int32(2))
	a = m.M
	if n != 0 {
		goto aY
	}
	bF = 0
	D = bF
	E = e
	F = bE
	G = bF
	goto f
aT:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	em = m.G35
	if aQ == em {
		goto m
	}
	en = m.G36
	if aQ != en {
		goto aZ
	}
	if e != ab {
		goto m
	}
	ac = 1
	goto n
aZ:
	eo = m.G17
	if aQ != eo {
		goto m
	}
	if e != ab {
		goto aX
	}
	ac = 1
	goto n
aY:
	ep = m.G31
	if n == ep {
		goto P
	}
	eq = m.G30
	if n == eq {
		goto P
	}
	er = m.G5
	if n != er {
		goto a0
	}
P:
	es = m.G31
	aR = base.B2i32(n == es)
a1:
	bG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bG {
		goto Q
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bH
	if bH != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Q:
	bI = 0
	if bI <= aR {
		ac = aR
		goto n
	}
	D = 0
	E = e
	F = bE
	G = bI
	goto f
a0:
	et = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	aR = et
	goto a1
aU:
	bN = 0
	I = Fn8133(m, c, bN, bN)
	a = m.M
	if I != 0 {
		goto a2
	}
	d = 592
	goto a
aV:
	ez = m.G5
	if aS == ez {
		eA = m.Env.PyLong_FromSsize_t(m, int32(0))
		a = m.M
		eB = Fn8200(m, c, eA)
		a = m.M
		R = eB
		goto O
	}
	eC = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	eE = m.Env.PyObject_VectorcallMethod(m, eD, b+88, int32(-2147483646), int32(0))
	a = m.M
	R = eE
	goto O
aW:
	bL = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bL {
		goto c
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bM
	if bM == 0 {
		cz = R
		goto J
	}
	goto c
a2:
	bO = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[88])))
	aT = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[89])))
	eG = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, eF, aT, eG)
	a = m.M
	if ad == 0 {
		goto a3
	}
	bP = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bP {
		J = ad
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bP + 1
	J = ad
R:
	bS = m.Env.PyObject_IsInstance(m, I, J)
	a = m.M
	if bS != -1 {
		goto a4
	}
	r = 0
	k = J
	s = I
	t = 592
	goto b
a3:
	bQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bQ == 0 {
		goto a5
	}
	eH = m.G11
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_GivenExceptionMatches(m, bQ, eI)
	a = m.M
	if eJ == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a5:
	bR = Fn7969(m, aT)
	a = m.M
	if bR == 0 {
		goto H
	}
	J = bR
	goto R
a4:
	bT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bT {
		goto S
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bU
	if bU != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
S:
	bV = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bV {
		goto T
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bW
	if bW != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
T:
	if bS == 0 {
		goto c
	}
	aU = 0
	S = Fn8133(m, c, aU, aU)
	a = m.M
	if S == 0 {
		d = 593
		goto a
	}
	bX = 0
	v = Fn8133(m, S, bX, bX)
	a = m.M
	if v == 0 {
		r = 0
		k = S
		s = aU
		t = 593
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bY {
		goto U
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bZ
	if bZ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
U:
	eK = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[91])))
	eL = *(*int32)(unsafe.Add(a, uint32(v)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(eL)+72))
	if b1 == 0 {
		goto a6
	}
	eM = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, v, b0)
	a = m.M
	f = eM
a7:
	if f != 0 {
		goto a8
	}
	b2 = 0
	D = b2
	E = v
	F = 593
	G = b2
	goto f
a6:
	eN = m.Env.PyObject_GetAttr(m, v, b0)
	a = m.M
	f = eN
	goto a7
a8:
	b3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b3 {
		goto V
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b4
	if b4 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
V:
	eO = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[92])))
	eP = m.G5
	if ae != eP {
		goto a9
	}
	eQ = m.G5
	if f != eQ {
		goto o
	}
	af = 1
p:
	b9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b9 {
		goto W
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ca
	if ca != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
W:
	if af == 0 {
		goto c
	}
	cb = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[88])))
	aX = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[89])))
	e1 = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, e0, aX, e1)
	a = m.M
	if ag == 0 {
		goto ba
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cc {
		i = ag
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cc + 1
	i = ag
	goto w
bb:
	eZ = m.Env.PyUnicode_Equal(m, f, ae)
	a = m.M
	af = base.B2i32(eZ != 0)
	goto p
o:
	b5 = 593
	o = m.Env.PyObject_RichCompare(m, f, ae, int32(2))
	a = m.M
	if o == 0 {
		as = f
		at = b5
		goto h
	}
	eU = m.G31
	if o == eU {
		goto X
	}
	eV = m.G30
	if o == eV {
		goto X
	}
	eW = m.G5
	if o != eW {
		goto bc
	}
X:
	eX = m.G31
	aW = base.B2i32(o == eX)
bd:
	b6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b6 {
		goto Y
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b7
	if b7 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Y:
	b8 = 0
	if b8 <= aW {
		af = aW
		goto p
	}
	r = 0
	k = f
	s = b8
	t = b5
	goto b
a9:
	aV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eR = m.G35
	if aV == eR {
		goto o
	}
	eS = m.G36
	if aV != eS {
		goto be
	}
	if f != ae {
		goto o
	}
	af = 1
	goto p
be:
	eT = m.G17
	if aV != eT {
		goto o
	}
	if f != ae {
		goto bb
	}
	af = 1
	goto p
bc:
	eY = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	aW = eY
	goto bd
ba:
	cd = m.Env.PyErr_Occurred(m)
	a = m.M
	if cd == 0 {
		goto Z
	}
	e2 = m.G11
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = m.Env.PyErr_GivenExceptionMatches(m, cd, e3)
	a = m.M
	if e4 != 0 {
		goto bf
	}
	d = 594
	goto a
Z:
	ce = Fn7969(m, aX)
	a = m.M
	if ce != 0 {
		i = ce
		goto w
	}
	d = 594
	goto a
bf:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
aC:
	cg = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+56))
	if ch == 0 {
		goto bg
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	if ci != 0 {
		goto bh
	}
bg:
	e5 = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e5
	e6 = m.G1
	e7 = m.G10
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = m.Env.PyErr_Format(m, e8, e6+67404, b+16)
	a = m.M
	z = i
	A = w
	B = ah
	C = aY
	goto g
bh:
	fa = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[95])))
	ai = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, w, fb)
	a = m.M
	if ai == 0 {
		z = i
		A = w
		B = ah
		C = aY
		goto g
	}
	cj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cj {
		goto aa
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ck
	if ck != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aa:
	fc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fd = m.G43
	if fc == fd {
		goto bi
	}
	aj = i
	cp = b + 92
	T = 0
	cq = -2147483647
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	U = Fn7958(m, aj, cp, cq)
	a = m.M
	if T == 0 {
		goto B
	}
	cr = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cr {
		goto B
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cs
	if cs != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
B:
	ct = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ct {
		goto ab
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cu
	if cu != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ab:
	cv = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cv {
		goto ac
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cw
	if cw != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ac:
	if U != 0 {
		goto bk
	}
	d = 594
	goto a
bi:
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cl {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = cl + 1
bl:
	cm = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cm {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cm + 1
bm:
	cn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cn {
		goto ad
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = co
	if co != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ad:
	aj = aZ
	cp = b + 88
	T = a0
	cq = 2
	goto bj
bk:
	aE = 0
	fe = Fn8201(m, c, aE, U, aE)
	a = m.M
	if !(aE <= fe) {
		r = 0
		k = U
		s = aE
		t = 594
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cx {
		goto c
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cy
	if cy != 0 {
		goto c
	}
	cz = U
	goto J
aB:
	ff = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[91])))
	fg = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(fg)+72))
	if cB == 0 {
		goto bn
	}
	fh = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, x, cA)
	a = m.M
	g = fh
bo:
	if g != 0 {
		goto bp
	}
	as = x
	at = 595
	goto h
bn:
	fi = m.Env.PyObject_GetAttr(m, x, cA)
	a = m.M
	g = fi
	goto bo
bp:
	cC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cC {
		goto ae
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cD
	if cD != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ae:
	fj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[92])))
	fk = m.G5
	if ak != fk {
		goto bq
	}
	fl = m.G5
	if g != fl {
		goto q
	}
	al = 1
r:
	cI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cI {
		goto af
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cJ
	if cJ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
af:
	if al == 0 {
		goto br
	}
	fv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fw = m.G20
	if fv != fw {
		goto bs
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if cK <= fx>>1 {
		goto bt
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cL
	fy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fz = *(*int32)(unsafe.Add(a, uint32(fy+cL<<2)))
	V = fz
ag:
	if V != 0 {
		goto bu
	}
	d = 596
	goto a
C:
	dA = 0
	z = ba
	A = dA
	B = dA
	C = bb
	goto g
bv:
	fu = m.Env.PyUnicode_Equal(m, g, ak)
	a = m.M
	al = base.B2i32(fu != 0)
	goto r
q:
	cE = 595
	p = m.Env.PyObject_RichCompare(m, g, ak, int32(2))
	a = m.M
	if p == 0 {
		ba = g
		bb = cE
		goto C
	}
	fp = m.G31
	if p == fp {
		goto ah
	}
	fq = m.G30
	if p == fq {
		goto ah
	}
	fr = m.G5
	if p != fr {
		goto bw
	}
ah:
	fs = m.G31
	a2 = base.B2i32(p == fs)
bx:
	cF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cF {
		goto ai
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cG
	if cG != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ai:
	cH = 0
	if cH <= a2 {
		al = a2
		goto r
	}
	z = g
	A = cH
	B = 0
	C = cE
	goto g
bq:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fm = m.G35
	if a1 == fm {
		goto q
	}
	fn = m.G36
	if a1 != fn {
		goto by
	}
	if g != ak {
		goto q
	}
	al = 1
	goto r
by:
	fo = m.G17
	if a1 != fo {
		goto q
	}
	if g != ak {
		goto bv
	}
	al = 1
	goto r
bw:
	ft = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	a2 = ft
	goto bx
aj:
	ba = K
	bb = 598
	goto C
d:
	gc = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[90])))
	gd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(gd)+72))
	if dz == 0 {
		goto bz
	}
	ge = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, c, dy)
	a = m.M
	a9 = ge
bA:
	if a9 != 0 {
		az = a9
		goto u
	}
	d = 601
	goto a
ak:
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
	goto d
br:
	K = Fn8133(m, c, -1, 1)
	a = m.M
	if K != 0 {
		goto bB
	}
	d = 598
	goto a
bs:
	fB = Fn8203(m, c)
	a = m.M
	V = fB
	goto ag
bt:
	fA = Fn8202(m, c)
	a = m.M
	V = fA
	goto ag
bu:
	cM = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cM {
		goto d
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cN
	if cN == 0 {
		dx = V
		goto ak
	}
	goto d
bB:
	cO = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[88])))
	a3 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[89])))
	fD = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, fC, a3, fD)
	a = m.M
	if am == 0 {
		goto bC
	}
	cP = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cP {
		L = am
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cP + 1
	L = am
al:
	cS = m.Env.PyObject_IsInstance(m, K, L)
	a = m.M
	if cS != -1 {
		goto bD
	}
	r = K
	k = L
	s = 0
	t = 598
	goto b
bC:
	cQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cQ == 0 {
		goto bE
	}
	fE = m.G11
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_GivenExceptionMatches(m, cQ, fF)
	a = m.M
	if fG == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bE:
	cR = Fn7969(m, a3)
	a = m.M
	if cR == 0 {
		goto aj
	}
	L = cR
	goto al
bD:
	cT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cT {
		goto am
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cU
	if cU != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
am:
	cV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cV {
		goto an
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cW
	if cW != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
an:
	if cS == 0 {
		goto d
	}
	W = Fn8133(m, c, -1, 1)
	a = m.M
	if W == 0 {
		d = 599
		goto a
	}
	y = Fn8133(m, W, -1, 1)
	a = m.M
	if y == 0 {
		as = W
		at = 599
		goto h
	}
	cX = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cX {
		goto ao
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cY
	if cY != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ao:
	fH = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[91])))
	fI = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(fI)+72))
	if c0 == 0 {
		goto bF
	}
	fJ = m.T0[c0].(func(*base.Module, int32, int32) int32)(m, y, cZ)
	a = m.M
	h = fJ
bG:
	if h != 0 {
		goto bH
	}
	ba = y
	bb = 599
	goto C
bF:
	fK = m.Env.PyObject_GetAttr(m, y, cZ)
	a = m.M
	h = fK
	goto bG
bH:
	c1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c1 {
		goto ap
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c2
	if c2 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ap:
	fL = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[92])))
	fM = m.G5
	if an != fM {
		goto bI
	}
	fN = m.G5
	if h != fN {
		goto s
	}
	ao = 1
t:
	c7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c7 {
		goto aq
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c8
	if c8 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aq:
	if ao == 0 {
		goto d
	}
	c9 = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[88])))
	a6 = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[89])))
	fY = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, fX, a6, fY)
	a = m.M
	if ap == 0 {
		goto bJ
	}
	da = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < da {
		j = ap
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = da + 1
	j = ap
ar:
	N = Fn8133(m, c, -1, 1)
	a = m.M
	if N != 0 {
		goto bK
	}
	aF = 600
	aG = j
	goto G
bL:
	fW = m.Env.PyUnicode_Equal(m, h, an)
	a = m.M
	ao = base.B2i32(fW != 0)
	goto t
s:
	c3 = 599
	q = m.Env.PyObject_RichCompare(m, h, an, int32(2))
	a = m.M
	if q == 0 {
		as = h
		at = c3
		goto h
	}
	fR = m.G31
	if q == fR {
		goto as
	}
	fS = m.G30
	if q == fS {
		goto as
	}
	fT = m.G5
	if q != fT {
		goto bM
	}
as:
	fU = m.G31
	a5 = base.B2i32(q == fU)
bN:
	c4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c4 {
		goto at
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c5
	if c5 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
at:
	c6 = 0
	if c6 <= a5 {
		ao = a5
		goto t
	}
	r = 0
	k = h
	s = c6
	t = c3
	goto b
bI:
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fO = m.G35
	if a4 == fO {
		goto s
	}
	fP = m.G36
	if a4 != fP {
		goto bO
	}
	if h != an {
		goto s
	}
	ao = 1
	goto t
bO:
	fQ = m.G17
	if a4 != fQ {
		goto s
	}
	if h != an {
		goto bL
	}
	ao = 1
	goto t
bM:
	fV = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	a5 = fV
	goto bN
bJ:
	db = m.Env.PyErr_Occurred(m)
	a = m.M
	if db == 0 {
		goto au
	}
	fZ = m.G11
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = m.Env.PyErr_GivenExceptionMatches(m, db, f0)
	a = m.M
	if f1 != 0 {
		goto bP
	}
	d = 600
	goto a
au:
	dc = Fn7969(m, a6)
	a = m.M
	if dc != 0 {
		j = dc
		goto ar
	}
	d = 600
	goto a
bP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto au
bK:
	dd = *(*int32)(unsafe.Add(a, uint32(N)+4))
	de = *(*int32)(unsafe.Add(a, uint32(dd)+56))
	if de == 0 {
		goto bQ
	}
	df = *(*int32)(unsafe.Add(a, uint32(de)+4))
	if df != 0 {
		goto bR
	}
bQ:
	f2 = *(*int32)(unsafe.Add(a, uint32(dd)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = f2
	f3 = m.G1
	f4 = m.G10
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = m.Env.PyErr_Format(m, f5, f3+67404, b)
	a = m.M
bS:
	D = 0
	E = N
	F = 600
	G = j
	goto f
bT:
	dg = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dg {
		goto av
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dh
	if dh != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
av:
	f9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ga = m.G43
	if f9 == ga {
		goto bU
	}
	X = 0
	dm = b + 92
	dn = -2147483647
	ar = j
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	Y = Fn7958(m, ar, dm, dn)
	a = m.M
	if X == 0 {
		goto D
	}
	do = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < do {
		goto D
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dp
	if dp != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
D:
	dq = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dq {
		goto aw
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dr
	if dr != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aw:
	ds = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ds {
		goto ax
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dt
	if dt != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ax:
	if Y != 0 {
		goto bW
	}
	d = 600
	goto a
bR:
	f7 = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[96])))
	aq = m.T0[df].(func(*base.Module, int32, int32) int32)(m, N, f8)
	a = m.M
	if aq != 0 {
		goto bT
	}
	goto bS
bU:
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	di = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < di {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = di + 1
bX:
	dj = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < dj {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = dj + 1
bY:
	dk = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dk {
		goto ay
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dl
	if dl != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ay:
	X = a8
	dm = b + 88
	dn = 2
	ar = a7
	goto bV
bW:
	du = 0
	gb = Fn8201(m, c, -1, Y, 1)
	a = m.M
	if !(du <= gb) {
		r = 0
		k = Y
		s = du
		t = 600
		goto b
	}
	dv = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dv {
		goto d
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dw
	if dw != 0 {
		goto d
	}
	dx = Y
	goto ak
bz:
	gf = m.Env.PyObject_GetAttr(m, c, dy)
	a = m.M
	a9 = gf
	goto bA
}
func Fn8631(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eo, b, aP, ep, av, bj, aQ, bk, aR, bl, aS, bm, aT, bn, aU, eq int32
	var er, aV, bo, aW, bp, aX, bq, aY, br, aw, es, et, eu, aZ, ev, ew int32
	var bs, bt, a0, bu, a1, ex, bv, bw, a2, L, N, ey, ez, eA, eB, bx int32
	var by, S, h, T, i, a3, c, eC, a4, eD, bz, eE, eF, eG, eH, k int32
	var bA, ax, bB, eI, eJ, bC, bD, bE, bF, eK, eL, bG, eM, a5, eN, U int32
	var bH, bI, eO, eP, eQ, bJ, q, eR, eS, a6, a7, bK, bL, bM, bN, bO int32
	var V, O, bP, bQ, l, bR, bS, bT, bU, W, eT, eU, eV, eW, bV, bW int32
	var bX, bY, bZ, b0, eX, eY, eZ, e0, b1, b2, b3, e1, a8, e2, X, b4 int32
	var b5, e3, e4, e5, b6, r, e6, b7, e7, b8, e8, e9, s, b9, ca, fa int32
	var fb, a9, ba, cb, cc, cd, ce, P, cf, D, cg, fc, E, ch, ci, cj int32
	var ck, cl, cm, cn, co, cp, bb, bc, cq, ay, cr, cs, fd, bd, fe, Y int32
	var ct, cu, ff, fg, fh, cv, t, fi, cw, fj, cx, fk, fl, j, cy, cz int32
	var cA, cB, cC, cD, cE, cF, fm, be, fn, Z, cG, cH, fo, fp, fq, cI int32
	var u, fr, cJ, fs, cK, ft, fu, n, cL, cM, fv, fw, bf, bg, cN, cO int32
	var cP, cQ, o, v, cR, cS, fx, F, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, c3, az, c4, fy, fz, d, c5, fA, bh, c6, fB, fC, G, fD int32
	var c7, fE, c8, fF, fG, Q, c9, da, fH, fI, db, fJ, dc, fK, fL, aa int32
	var dd, de, w, df, fM, dg, fN, dh, fO, fP, H, fQ, I, di, fR, fS int32
	var x, dj, dk, dl, dm, dn, do, dp, aA, dq, fT, fU, aB, ab, R, aC int32
	var aD, dr, ds, ac, aE, dt, du, dv, dw, dx, dy, dz, dA, J, K, fV int32
	var dB, fW, dC, fX, fY, p, dD, aF, dE, fZ, f0, dF, dG, dH, dI, ad int32
	var ae, af, ag, dJ, dK, dL, dM, f1, f2, dN, dO, ah, ai, aj, ak, al int32
	var am, an, ao, ap, dP, dQ, y, z, A, B, dR, dS, dT, dU, dV, dW int32
	var bi, dX, dY, e, f, g, dZ, aq, ar, as, d0, d1, d2, d3, d4, d5 int32
	var C, aG, d6, d7, aH, d8, d9, aI, ea, eb, aJ, ec, ed, at, aK, f3 int32
	var f4, f5, aL, ee, ef, aM, eg, eh, aN, ei, ej, aO, ek, el, em, au int32
	var en, f6, f7 int64
	_, _ = eu, f5
	eo = m.G0
	b = eo - 112
	m.G0 = b
	en = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = en
	aP = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ep
	f6 = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f7
	if l3 == 0 {
		goto B
	}
	av = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if av < 0 {
		goto e
	}
	if av == 0 {
		goto B
	}
	bj = l1 + l2<<2
	switch l2 {
	case 0:
		goto aw
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	case 4:
		goto ax
	default:
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aw + 70756
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aw + 24710
	es = m.G10
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = m.Env.PyErr_Format(m, et, aw+98279, b)
	a = m.M
f:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aM == 0 {
		goto l
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eg {
		goto l
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eh
	if eh != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
l:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aN == 0 {
		goto m
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ei {
		goto m
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ej
	if ej != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
m:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aO == 0 {
		goto n
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ek {
		goto n
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = el
	if el != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
n:
	em = m.G1
	Fn8517(m, em+70729, 358, em+2022)
	a = m.M
	au = 0
g:
	m.G0 = b + 112
	return au
e:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aL == 0 {
		goto f
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ee {
		goto f
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ef
	if ef != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aK + 70756
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aK + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aK + 24710
	f3 = m.G10
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = m.Env.PyErr_Format(m, f4, aK+98279, b+32)
	a = m.M
	goto e
az:
	at = N + 2
	goto c
aA:
	at = N + 3
	goto c
h:
	S = *(*int32)(unsafe.Add(a, uint32(b)+108))
	h = *(*int32)(unsafe.Add(a, uint32(b)+104))
	T = *(*int32)(unsafe.Add(a, uint32(b)+100))
	i = *(*int32)(unsafe.Add(a, uint32(b)+96))
	a3 = 0
	c = m.Env.PyList_New(m, a3)
	a = m.M
	if c == a3 {
		goto aB
	}
	eC = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[100])))
	eD = m.G5
	if a4 == eD {
		goto aC
	}
	bz = *(*int32)(unsafe.Add(a, uint32(T)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(bz)+84))
	eF = m.G17
	if bz == eF {
		goto F
	}
	if eE&268435456 == 0 {
		goto F
	}
aC:
	eG = m.Env.PyNumber_Remainder(m, a4, T)
	a = m.M
	k = eG
aD:
	if k != 0 {
		goto aE
	}
	dX = 360
aF:
	dY = 0
	e = dX
	f = dY
	g = dY
a:
	dZ = m.G1
	Fn8517(m, dZ+70729, e, dZ+2022)
	a = m.M
	aq = f
	ar = 0
	as = g
aG:
	d0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d0 {
		goto G
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d1
	if d1 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	if as == 0 {
		goto o
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < d2 {
		goto o
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = d3
	if d3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
o:
	if aq == 0 {
		C = ar
		goto i
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < d4 {
		C = ar
		goto i
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = d5
	if d5 != 0 {
		C = ar
		goto i
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	C = ar
i:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aG == 0 {
		goto p
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d6 {
		goto p
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = d7
	if d7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
p:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aH == 0 {
		goto q
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < d8 {
		goto q
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = d9
	if d9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
q:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aI == 0 {
		goto r
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ea {
		goto r
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eb
	if eb != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
r:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aJ == 0 {
		au = C
		goto g
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ec {
		au = C
		goto g
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ed
	if ed != 0 {
		au = C
		goto g
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	au = C
	goto g
H:
	bs = 0
	bt = (bs - l2) & 3
	if bt == bs {
		a2 = l2
		goto aH
	}
	a0 = b + 96 + l2<<2
	bu = bt
	a1 = l2
aI:
	ex = *(*int32)(unsafe.Add(a, uint32(a0)))
	if ex == 0 {
		at = a1
		goto c
	}
	bv = a1 + 1
	bw = bu + -1
	if bw != 0 {
		a0 = a0 + 4
		bu = bw
		a1 = bv
		goto aI
	}
	a2 = bv
aH:
	if uint32(l2+-1) < 3 {
		goto h
	}
	L = b + 96 + a2<<2
	N = a2
aJ:
	ey = *(*int32)(unsafe.Add(a, uint32(L)))
	if ey == 0 {
		at = N
		goto c
	}
	ez = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if ez != 0 {
		goto aK
	}
	at = N + 1
	goto c
aw:
	aZ = 0
	ev = m.G1
	ew = Fn8592(m, l3, bj, b+64, aZ, b+96, l2, av, ev+70756, aZ)
	a = m.M
	if ew < aZ {
		goto e
	}
	goto H
B:
	if l2 != 4 {
		goto ay
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bo {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bo + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bp {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bp + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bq {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bq + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	br = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < br {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = br + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
	goto h
C:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bn {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bn + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aT
	aU = 0
	eq = m.G1
	er = Fn8592(m, l3, bj, b+64, aU, b+96, l2, av, eq+70756, aU)
	a = m.M
	if er < aU {
		goto e
	}
	if 3 < uint32(l2) {
		goto h
	}
	goto H
D:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bm {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bm + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aS
	goto C
E:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bl {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bl + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aR
	goto D
ax:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bk {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bk + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aQ
	goto E
aK:
	eA = *(*int32)(unsafe.Add(a, uint32(L+8)))
	if eA == 0 {
		goto az
	}
	eB = *(*int32)(unsafe.Add(a, uint32(L+12)))
	if eB == 0 {
		goto aA
	}
	bx = 4
	by = N + bx
	if by != bx {
		L = L + 16
		N = by
		goto aJ
	}
	goto h
I:
	dX = 362
	goto aF
s:
	e = 364
	f = 0
	g = bi
	goto a
J:
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
	e = dU
	f = dV
	g = dW
	goto a
b:
	if y == 0 {
		e = z
		f = A
		g = B
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dR {
		e = z
		f = A
		g = B
		goto a
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dS
	if dS != 0 {
		e = z
		f = A
		g = B
		goto a
	}
	dT = y
	dU = z
	dV = A
	dW = B
	goto J
t:
	dP = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dP {
		y = al
		z = am
		A = an
		B = ao
		goto b
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dQ
	if dQ != 0 {
		y = al
		z = am
		A = an
		B = ao
		goto b
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	y = al
	z = am
	A = an
	B = ao
	goto b
d:
	al = ah
	am = ai
	an = aj
	ao = 0
	ap = ak
	goto t
K:
	dO = 0
	ah = dO
	ai = 365
	aj = dO
	ak = j
	goto d
L:
	dL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dL {
		goto M
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dM
	if dM != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
M:
	f1 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[101])))
	dN = m.Env.PyUnicode_Join(m, f2, c)
	a = m.M
	if dN == 0 {
		goto aT
	}
	aq = K
	ar = dN
	as = J
	goto aG
u:
	dJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dJ {
		e = ae
		f = af
		g = ag
		goto a
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dK
	if dK == 0 {
		dT = ad
		dU = ae
		dV = af
		dW = ag
		goto J
	}
	e = ae
	f = af
	g = ag
	goto a
N:
	bE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bE {
		goto O
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bF
	if bF != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
O:
	eK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(eK)+87)))
	if eL&16 == 0 {
		goto aU
	}
	bG = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[102])))
	a5 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[103])))
	eN = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, eM, a5, eN)
	a = m.M
	if U == 0 {
		goto aV
	}
	bH = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bH {
		q = U
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bH + 1
	q = U
P:
	eR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eS = m.G43
	if eR == eS {
		goto aW
	}
	bO = b + 68
	V = q
	O = 0
	bP = -2147483647
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	bQ = 0
	l = Fn8511(m, V, bO, bP, bQ)
	a = m.M
	if O == bQ {
		goto v
	}
	bR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bR {
		goto v
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bS
	if bS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
v:
	bT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bT {
		goto Q
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bU
	if bU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
Q:
	W = 0
	if l != 0 {
		goto aY
	}
	e = 362
	f = 0
	g = W
	goto a
aB:
	bD = m.G1
	Fn8517(m, bD+70729, 359, bD+2022)
	a = m.M
	C = a3
	goto i
F:
	eH = m.Env.PyUnicode_Format(m, a4, T)
	a = m.M
	k = eH
	goto aD
aE:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bA <= ax {
		goto R
	}
	if ax <= bA>>1 {
		goto R
	}
	bB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bB {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bB + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ax + 1
	eI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(eI+ax<<2))) = k
	goto N
R:
	eJ = m.Env.PyList_Append(m, c, k)
	a = m.M
	if eJ != -1 {
		goto N
	}
	bC = 0
	ad = k
	ae = 360
	af = bC
	ag = bC
	goto u
S:
	ad = dF
	ae = dG
	af = dI
	ag = dH
	goto u
j:
	fV = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[104])))
	fW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(fW)+72))
	if dC == 0 {
		goto a0
	}
	fX = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, i, dB)
	a = m.M
	p = fX
a1:
	if p != 0 {
		goto a2
	}
	e = 388
	f = K
	g = J
	goto a
T:
	dx = 0
	dy = m.G5
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < dz {
		J = dy
		K = dx
		goto j
	}
	dA = m.G5
	*(*int32)(unsafe.Add(a, uint32(dA))) = dz + 1
	J = dA
	K = dx
	goto j
U:
	dv = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dv {
		goto V
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dw
	if dw != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
V:
	J = d
	K = w
	goto j
w:
	if aC != 0 {
		al = R
		am = aB
		an = aD
		ao = R
		ap = aC
		goto t
	}
	y = R
	z = aB
	A = aD
	B = R
	goto b
a3:
	ac = 0
	aE = 364
	if o == ac {
		ah = n
		ai = aE
		aj = ac
		ak = v
		goto d
	}
	dt = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dt {
		ah = n
		ai = aE
		aj = ac
		ak = v
		goto d
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = du
	if du != 0 {
		ah = n
		ai = aE
		aj = ac
		ak = v
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	ah = n
	ai = aE
	aj = ac
	ak = v
	goto d
x:
	dr = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dr {
		goto w
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ds
	if ds != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto w
k:
	c5 = m.G5
	if d != c5 {
		goto a4
	}
	J = c5
	K = 0
	goto j
W:
	bZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bZ {
		goto X
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b0
	if b0 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
X:
	if bY == 0 {
		goto a5
	}
	eX = m.G31
	if S == eX {
		goto Y
	}
	eY = m.G30
	if S == eY {
		goto Y
	}
	eZ = m.G5
	if S != eZ {
		goto a6
	}
Y:
	e0 = m.G31
	cr = base.B2i32(S == e0)
a7:
	if cr == 0 {
		goto a8
	}
	cs = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[102])))
	bd = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[105])))
	fe = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, fd, bd, fe)
	a = m.M
	if Y == 0 {
		goto a9
	}
	ct = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ct {
		t = Y
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ct + 1
	t = Y
Z:
	fi = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[106])))
	fj = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(fj)+72))
	if cx == 0 {
		goto ba
	}
	fk = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, t, cw)
	a = m.M
	j = fk
bb:
	cy = 0
	if j != 0 {
		goto bc
	}
	cz = 364
	cA = t
	cB = cy
bd:
	cC = 0
	aB = cz
	ab = cA
	R = cB
	aC = cC
	aD = cC
	goto x
aU:
	bX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bX {
		d = h
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bX + 1
	d = h
	goto k
aV:
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI == 0 {
		goto be
	}
	eO = m.G11
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_GivenExceptionMatches(m, bI, eP)
	a = m.M
	if eQ == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	bJ = Fn8519(m, a5)
	a = m.M
	if bJ == 0 {
		goto I
	}
	q = bJ
	goto P
aW:
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bK {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bK + 1
bf:
	bL = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bL {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bL + 1
bg:
	bM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bM {
		goto aa
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bN
	if bN != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aa:
	bO = b + 64
	V = a6
	O = a7
	bP = 2
	goto aX
aY:
	eT = m.G31
	if l == eT {
		goto ab
	}
	eU = m.G30
	if l == eU {
		goto ab
	}
	eV = m.G5
	if l != eV {
		goto bh
	}
ab:
	eW = m.G31
	bY = base.B2i32(l == eW)
	goto W
bh:
	bV = 0
	bW = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if bV <= bW {
		bY = bW
		goto W
	}
	ad = l
	ae = 362
	af = bV
	ag = 0
	goto u
a8:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if c3 <= az {
		goto ac
	}
	if az <= c3>>1 {
		goto ac
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c4 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = c4 + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = az + 1
	fy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(fy+az<<2))) = h
	goto T
bc:
	cD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cD {
		goto ad
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cE
	if cE != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ad:
	cF = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[102])))
	be = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[107])))
	fn = *(*int32)(unsafe.Add(a, uint32(be)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, fm, be, fn)
	a = m.M
	if Z == 0 {
		goto bj
	}
	cG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cG {
		u = Z
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cG + 1
	u = Z
ae:
	fr = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[108])))
	fs = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(fs)+72))
	if cK == 0 {
		goto bk
	}
	ft = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, u, cJ)
	a = m.M
	n = ft
bl:
	if n != 0 {
		goto bm
	}
	aB = 365
	ab = u
	R = cy
	aC = j
	aD = 0
	goto x
a5:
	b3 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[102])))
	a8 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[105])))
	e2 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, e1, a8, e2)
	a = m.M
	if X == 0 {
		goto bn
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b4 {
		r = X
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = b4 + 1
	r = X
af:
	e6 = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[106])))
	e7 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(e7)+72))
	if b8 == 0 {
		goto bo
	}
	e8 = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, r, b7)
	a = m.M
	s = e8
bp:
	if s != 0 {
		goto bq
	}
	cz = 377
	cA = r
	cB = 0
	goto bd
a6:
	b1 = 0
	b2 = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	if b1 <= b2 {
		cr = b2
		goto a7
	}
	e = 363
	f = b1
	g = 0
	goto a
ag:
	e = 377
	f = 0
	g = W
	goto a
bn:
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto br
	}
	e3 = m.G11
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = m.Env.PyErr_GivenExceptionMatches(m, b5, e4)
	a = m.M
	if e5 == 0 {
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
br:
	b6 = Fn8519(m, a8)
	a = m.M
	if b6 == 0 {
		goto ag
	}
	r = b6
	goto af
bo:
	e9 = m.Env.PyObject_GetAttr(m, r, b7)
	a = m.M
	s = e9
	goto bp
bq:
	b9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b9 {
		goto ah
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ca
	if ca != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ah:
	fa = *(*int32)(unsafe.Add(a, uint32(s)+4))
	fb = m.G43
	if fa == fb {
		goto bs
	}
	P = s
	cf = b + 68
	D = 0
	cg = -2147483647
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	fc = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[109])))
	if E == 0 {
		bb = P
		bc = D
		goto bu
	}
	ch = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ch {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ch + 1
bv:
	ci = m.Env.PyObject_Vectorcall(m, P, cf, cg, E)
	a = m.M
	if D == 0 {
		goto y
	}
	cj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cj {
		goto y
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ck
	if ck != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
y:
	cl = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cl {
		goto ai
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cm
	if cm != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ai:
	cn = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cn {
		goto aj
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = co
	if co != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aj:
	if ci != 0 {
		d = ci
		goto k
	}
	cp = 0
	bb = cp
	bc = cp
bu:
	cq = 377
	ay = 0
	if bc != 0 {
		al = bb
		am = cq
		an = ay
		ao = ay
		ap = bc
		goto t
	}
	y = bb
	z = cq
	A = ay
	B = ay
	goto b
bs:
	a9 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cb {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cb + 1
bw:
	cc = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cc {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cc + 1
bx:
	cd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cd {
		goto ak
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ce
	if ce != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ak:
	P = a9
	cf = b + 64
	D = ba
	cg = 2
	goto bt
a9:
	cu = m.Env.PyErr_Occurred(m)
	a = m.M
	if cu == 0 {
		goto by
	}
	ff = m.G11
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = m.Env.PyErr_GivenExceptionMatches(m, cu, fg)
	a = m.M
	if fh == 0 {
		bi = W
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
by:
	cv = Fn8519(m, bd)
	a = m.M
	if cv == 0 {
		bi = W
		goto s
	}
	t = cv
	goto Z
ba:
	fl = m.Env.PyObject_GetAttr(m, t, cw)
	a = m.M
	j = fl
	goto bb
bj:
	cH = m.Env.PyErr_Occurred(m)
	a = m.M
	if cH == 0 {
		goto bz
	}
	fo = m.G11
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = m.Env.PyErr_GivenExceptionMatches(m, cH, fp)
	a = m.M
	if fq == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bz:
	cI = Fn8519(m, be)
	a = m.M
	if cI == 0 {
		goto K
	}
	u = cI
	goto ae
bk:
	fu = m.Env.PyObject_GetAttr(m, u, cJ)
	a = m.M
	n = fu
	goto bl
bm:
	cL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cL {
		goto al
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cM
	if cM != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
al:
	fv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fw = m.G43
	if fv == fw {
		goto bA
	}
	o = 0
	v = j
	cR = b + 64 | 4
	cS = -2147483647
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	fx = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[110])))
	if F == 0 {
		goto a3
	}
	cT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cT {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = cT + 1
bC:
	cU = m.Env.PyObject_Vectorcall(m, v, cR, cS, F)
	a = m.M
	if o == 0 {
		goto z
	}
	cV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cV {
		goto z
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cW
	if cW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	cX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cX {
		goto am
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cY
	if cY != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
am:
	cZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cZ {
		goto an
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c0
	if c0 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
an:
	c1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c1 {
		goto ao
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c2
	if c2 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ao:
	if cU != 0 {
		d = cU
		goto k
	}
	bi = 0
	goto s
bA:
	bf = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cN {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cN + 1
bD:
	cO = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cO {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cO + 1
bE:
	cP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cP {
		goto ap
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cQ
	if cQ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ap:
	o = bg
	v = bf
	cR = b + 64
	cS = 2
	goto bB
ac:
	fz = m.Env.PyList_Append(m, c, h)
	a = m.M
	if fz != -1 {
		goto T
	}
	e = 374
	f = 0
	g = W
	goto a
a4:
	fA = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[111])))
	c6 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < c6 {
		G = bh
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = c6 + 1
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[111])))
	G = fC
bF:
	fD = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[112])))
	fE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(fE)+72))
	if c8 == 0 {
		goto bG
	}
	fF = m.T0[c8].(func(*base.Module, int32, int32) int32)(m, i, c7)
	a = m.M
	Q = fF
bH:
	if Q != 0 {
		goto bI
	}
	e = 385
	f = G
	g = d
	goto a
bG:
	fG = m.Env.PyObject_GetAttr(m, i, c7)
	a = m.M
	Q = fG
	goto bH
bI:
	c9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c9 {
		goto aq
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = da
	if da != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aq:
	fH = m.G5
	if Q != fH {
		goto bJ
	}
	w = G
A:
	df = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < df {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = df + 1
bK:
	fM = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[104])))
	fN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(fN)+72))
	if dh == 0 {
		goto bL
	}
	fO = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, i, dg)
	a = m.M
	H = fO
bM:
	if H != 0 {
		goto bN
	}
	y = d
	z = 387
	A = w
	B = d
	goto b
bJ:
	fI = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[112])))
	fJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(fJ)+72))
	if dc == 0 {
		goto bO
	}
	fK = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, i, db)
	a = m.M
	aa = fK
bP:
	if aa != 0 {
		goto bQ
	}
	e = 386
	f = G
	g = d
	goto a
bO:
	fL = m.Env.PyObject_GetAttr(m, i, db)
	a = m.M
	aa = fL
	goto bP
bQ:
	dd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dd {
		w = aa
		goto A
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = de
	if de != 0 {
		w = aa
		goto A
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	w = aa
	goto A
bL:
	fP = m.Env.PyObject_GetAttr(m, i, dg)
	a = m.M
	H = fP
	goto bM
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	fQ = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[113])))
	if I == 0 {
		goto bR
	}
	di = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < di {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = di + 1
bS:
	fR = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[114])))
	x = m.Env.PyObject_VectorcallMethod(m, fS, b+64, int32(-2147483647), I)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dj {
		goto ar
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dk
	if dk != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ar:
	dl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dl {
		goto as
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dm
	if dm != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
as:
	dn = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dn {
		goto at
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = do
	if do != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
at:
	if x != 0 {
		goto bT
	}
	e = 387
	f = w
	g = d
	goto a
bR:
	aB = 387
	ab = H
	R = d
	aC = 0
	aD = w
	goto x
bT:
	dp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dp <= aA {
		goto au
	}
	if aA <= dp>>1 {
		goto au
	}
	dq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dq {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = dq + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aA + 1
	fT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(fT+aA<<2))) = x
	goto U
au:
	fU = m.Env.PyList_Append(m, c, x)
	a = m.M
	if fU != -1 {
		goto U
	}
	dF = x
	dG = 387
	dH = d
	dI = w
	goto S
a0:
	fY = m.Env.PyObject_GetAttr(m, i, dB)
	a = m.M
	p = fY
	goto a1
a2:
	dD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dD <= aF {
		goto av
	}
	if aF <= dD>>1 {
		goto av
	}
	dE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dE {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = dE + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aF + 1
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(fZ+aF<<2))) = p
	goto L
av:
	f0 = m.Env.PyList_Append(m, c, p)
	a = m.M
	if f0 != -1 {
		goto L
	}
	dF = p
	dG = 388
	dH = J
	dI = K
	goto S
aT:
	e = 389
	f = K
	g = J
	goto a
}
func Fn9210(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, d7, b, aS, aT, ax, ay, aU, az, aV, d8, d9, aW, ea, aX, eb int32
	var aY, aA, aZ, U, a0, aB, ec, V, ed, ee, ef, W, a1, a2, X, a3 int32
	var aC, aD, a4, eg, a5, eh, a6, a7, Y, a8, j, g, c, Z, ei, a9 int32
	var ej, ba, ek, G, el, bb, bc, bd, em, en, eo, aa, be, bf, ab, bg int32
	var bh, bi, ep, bj, bk, eq, bl, er, bm, es, et, eu, ev, bn, bo, ew int32
	var ex, bp, ey, bq, ez, eA, y, br, bs, bt, eB, bu, eC, eD, z, eE int32
	var eF, n, K, bv, bw, bx, eG, by, eH, bz, eI, eJ, bA, eK, bB, eL int32
	var bC, eM, eN, r, eO, bD, eP, bE, eQ, eR, bF, bG, bH, bI, bJ, eS int32
	var bK, eT, bL, eU, eV, bM, bN, L, eW, aE, A, eX, bO, aF, bP, aG int32
	var bQ, eY, h, B, i, bR, eZ, bS, e0, bT, e1, e2, k, e3, e4, ac int32
	var aH, bU, bV, bW, bX, N, l, bY, bZ, e5, C, b0, O, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ad, ch, ci int32
	var aI, cj, ck, aJ, s, ae, cl, cm, cn, co, cp, cq, e6, af, D, t int32
	var e7, cr, e8, e9, fa, fb, fc, aK, cs, aL, ct, fd, cu, aM, cv, fe int32
	var ff, aN, aO, cw, fg, cx, fh, fi, fj, fk, cy, u, cz, ag, cA, cB int32
	var cC, cD, P, cE, cF, ah, cG, cH, cI, ai, cJ, cK, cL, aj, cM, cN int32
	var cO, ak, cP, cQ, cR, cS, cT, al, cU, cV, aP, d, cW, cX, fl, aQ int32
	var fm, Q, cY, cZ, fn, fo, fp, aR, v, fq, fr, am, an, c0, c1, c2 int32
	var c3, c4, H, R, c5, c6, E, c7, c8, c9, da, db, fs, dc, ft, dd int32
	var fu, fv, de, df, dg, dh, F, di, fw, dj, fx, dk, fy, fz, dl, dm int32
	var dn, do, dp, fA, fB, w, dq, dr, ds, dt, fC, du, fD, dv, fE, fF int32
	var x, dw, dx, dy, fG, dz, fH, dA, fI, fJ, dB, dC, dD, dE, fK, dF int32
	var fL, dG, fM, fN, fO, fP, dH, fQ, dI, fR, dJ, fS, fT, fU, fV, dK int32
	var fW, dL, fX, dM, fY, fZ, f0, f1, dN, dO, dP, dQ, e, f, dR, ao int32
	var ap, aq, dS, dT, o, p, ar, dU, dV, as, dW, dX, dY, I, J, q int32
	var dZ, d0, at, d1, d2, au, d3, d4, av, d5, d6, S, T int32
	var f2, f3 int64
	_, _, _ = ef, el, eo
	aw = 0
	d7 = m.G0
	b = d7 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	aS = m.G1
	f2 = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f3
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == aw {
		goto I
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ax < 0 {
		goto i
	}
	if ax == 0 {
		goto I
	}
	switch l2 {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto af
	default:
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 81865
	el = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ah
	}
	bb = G + 5792
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bb
	if l2 < 1 {
		goto aj
	}
	bc = 2
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bc
	if l2 < 1 {
		goto al
	}
	bd = G + 24710
am:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bd
	em = m.G10
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_Format(m, en, G+98279, b)
	a = m.M
e:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aa == 0 {
		goto j
	}
	be = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < be {
		goto j
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bf
	if bf != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
j:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ab == 0 {
		goto k
	}
	bg = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bg {
		goto k
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bh
	if bh != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
k:
	bi = m.G1
	Fn9098(m, bi+80201, 139, bi+1671)
	a = m.M
	S = 0
	T = b
f:
	m.G0 = T + 112
	return S
L:
	bk = 0
	if bk <= bj {
		goto an
	}
	e = bk
	f = 147
a:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if dR == 0 {
		o = e
		p = f
		goto c
	}
	ao = dR
	ap = e
	aq = f
ao:
	dS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dS {
		o = ap
		p = aq
		goto c
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dT
	if dT != 0 {
		o = ap
		p = aq
		goto c
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	o = ap
	p = aq
c:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ar == 0 {
		goto l
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dU {
		goto l
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dV
	if dV != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
l:
	as = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if as == 0 {
		goto m
	}
	dW = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dW {
		goto m
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dX
	if dX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
m:
	dY = m.G1
	Fn9098(m, dY+80201, p, dY+1671)
	a = m.M
	I = o
	J = 0
	q = b
M:
	if I == 0 {
		goto n
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dZ {
		goto n
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d0
	if d0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	at = *(*int32)(unsafe.Add(a, uint32(q)+88))
	if at == 0 {
		goto o
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < d1 {
		goto o
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = d2
	if d2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
o:
	au = *(*int32)(unsafe.Add(a, uint32(q)+92))
	if au == 0 {
		goto p
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < d3 {
		goto p
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = d4
	if d4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
p:
	av = *(*int32)(unsafe.Add(a, uint32(q)+96))
	if av == 0 {
		S = J
		T = q
		goto f
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < d5 {
		S = J
		T = q
		goto f
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = d6
	if d6 != 0 {
		S = J
		T = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	S = J
	T = q
	goto f
ap:
	ep = m.Env.PyObject_SetAttr(m, c, a9, j)
	a = m.M
	bj = ep
	goto L
q:
	c = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Z
	ei = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[117])))
	ej = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(ej)+76))
	if ba == Z {
		goto ap
	}
	ek = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, c, a9, j)
	a = m.M
	bj = ek
	goto L
I:
	switch l2 + -1 {
	case 0:
		aC = aw
		goto N
	case 1:
		goto aq
	default:
		goto ag
	}
i:
	W = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if W == 0 {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a1 {
		goto e
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = a2
	if a2 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto e
J:
	d8 = m.G1
	d9 = Fn9184(m, l3, l1+l2<<2, b+64, b+88, l2, ax, d8+81865)
	a = m.M
	if d9 < 0 {
		goto i
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aW != 0 {
		aA = aW
		goto ar
	}
	ea = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < aX {
		goto as
	}
	eb = m.G5
	*(*int32)(unsafe.Add(a, uint32(eb))) = aX + 1
as:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aY
	aA = aY
ar:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aZ != 0 {
		aB = aZ
		goto at
	}
	U = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = a0 + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	aB = U
at:
	if l2 != 0 {
		j = aB
		g = aA
		goto q
	}
	ec = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ec != 0 {
		j = aB
		g = aA
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V + 98896
	ed = m.G10
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_Format(m, ee, V+98279, b+32)
	a = m.M
	goto i
K:
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aV {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = aV + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = az
	goto J
af:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < aU {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = aU + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ay
	goto K
N:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a4 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a4 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	if aC != 0 {
		a7 = aC
		goto ay
	}
	eg = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < a5 {
		goto az
	}
	eh = m.G5
	*(*int32)(unsafe.Add(a, uint32(eh))) = a5 + 1
az:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a6
	a7 = a6
ay:
	Y = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a8 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a8 + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Y
	j = Y
	g = a7
	goto q
aq:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a3 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a3 + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = X
	aC = X
	goto N
ah:
	bb = G + 6863
	goto ai
aj:
	bc = 1
	goto ak
al:
	bd = G + 98896
	goto am
an:
	eq = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[118])))
	er = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(er)+76))
	if bm == 0 {
		goto aC
	}
	es = m.G30
	et = m.T0[bm].(func(*base.Module, int32, int32, int32) int32)(m, c, bl, es)
	a = m.M
	bn = et
aD:
	bo = 0
	if bo <= bn {
		goto aE
	}
	e = bo
	f = 148
	goto a
aC:
	eu = m.G30
	ev = m.Env.PyObject_SetAttr(m, c, bl, eu)
	a = m.M
	bn = ev
	goto aD
aE:
	ew = m.G5
	if g != ew {
		goto aF
	}
	ex = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[119])))
	ey = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(ey)+72))
	if bq == 0 {
		goto aG
	}
	ez = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, j, bp)
	a = m.M
	y = ez
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	if y != 0 {
		goto aI
	}
	o = 0
	p = 150
	goto c
b:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cW
	cX = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[120])))
	aQ = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[121])))
	fm = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, fl, aQ, fm)
	a = m.M
	if Q == cW {
		goto aJ
	}
	cY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cY {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cY + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	v = Q
aL:
	fq = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fr = m.G43
	if fq == fr {
		goto aM
	}
	c4 = b + 68
	H = 0
	R = v
	c5 = -2147483648
aN:
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c6
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	E = Fn9090(m, R, c4, c5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	if H == c6 {
		goto r
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c7 {
		goto r
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c8
	if c8 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c9 {
		goto O
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = da
	if da != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
O:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = db
	if E == db {
		goto s
	}
	fs = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[122])))
	ft = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(ft)+76))
	if dd == 0 {
		goto aO
	}
	fu = m.T0[dd].(func(*base.Module, int32, int32, int32) int32)(m, c, dc, E)
	a = m.M
	de = fu
aP:
	if 0 <= de {
		goto aQ
	}
	e = d
	f = 162
	goto a
t:
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	d = 0
	goto b
aF:
	eS = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[123])))
	eT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(eT)+76))
	if bL == 0 {
		goto aR
	}
	eU = m.T0[bL].(func(*base.Module, int32, int32, int32) int32)(m, c, bK, g)
	a = m.M
	bM = eU
aS:
	bN = 0
	if bN <= bM {
		goto aT
	}
	e = bN
	f = 156
	goto a
aG:
	eA = m.Env.PyObject_GetAttr(m, j, bp)
	a = m.M
	y = eA
	goto aH
aI:
	br = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < br {
		goto P
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bs
	if bs != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
P:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bt
	eB = m.G5
	if y != eB {
		goto aU
	}
	bu = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[125])))
	z = Fn9087(m, eD, b+64, 1)
	a = m.M
	if z != 0 {
		goto aV
	}
	e = bt
	f = 151
	goto a
aU:
	eK = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[119])))
	eL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(eL)+72))
	if bC == 0 {
		goto aW
	}
	eM = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, j, bB)
	a = m.M
	r = eM
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r
	if r != 0 {
		goto aY
	}
	o = 0
	p = 154
	goto c
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
	eE = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[124])))
	n = Fn9088(m, z, eF)
	a = m.M
	if n == 0 {
		ao = z
		ap = 0
		aq = 151
		goto ao
	}
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < K {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = K + 1
	if K == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = K
	if K != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	bv = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bv {
		goto Q
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bw
	if bw != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Q:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bx
	eG = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[123])))
	eH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(eH)+76))
	if bz == bx {
		goto aZ
	}
	eI = m.T0[bz].(func(*base.Module, int32, int32, int32) int32)(m, c, by, n)
	a = m.M
	bA = eI
a0:
	if 0 <= bA {
		d = n
		goto b
	}
	e = n
	f = 152
	goto a
aZ:
	eJ = m.Env.PyObject_SetAttr(m, c, by, n)
	a = m.M
	bA = eJ
	goto a0
aW:
	eN = m.Env.PyObject_GetAttr(m, j, bB)
	a = m.M
	r = eN
	goto aX
aY:
	eO = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[123])))
	eP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(eP)+76))
	if bE == 0 {
		goto a1
	}
	eQ = m.T0[bE].(func(*base.Module, int32, int32, int32) int32)(m, c, bD, r)
	a = m.M
	bF = eQ
a2:
	bG = 0
	if bG <= bF {
		goto a3
	}
	e = bG
	f = 154
	goto a
a1:
	eR = m.Env.PyObject_SetAttr(m, c, bD, r)
	a = m.M
	bF = eR
	goto a2
a3:
	bH = 0
	bI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bI {
		d = bH
		goto b
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bJ
	if bJ == 0 {
		aP = r
		goto t
	}
	d = bH
	goto b
aR:
	eV = m.Env.PyObject_SetAttr(m, c, bK, g)
	a = m.M
	bM = eV
	goto aS
aT:
	L = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eW = *(*int32)(unsafe.Add(a, uint32(L)+92))
	aE = eW
a4:
	A = *(*int32)(unsafe.Add(a, uint32(aE)))
	if A == 0 {
		goto a5
	}
	eX = m.G5
	if A != eX {
		goto a6
	}
a5:
	bO = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if bO != 0 {
		aE = bO
		goto a4
	}
	aF = 0
	h = aF
	B = aF
	i = aF
a7:
	bR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bR {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bR + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	eZ = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[117])))
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(e0)+72))
	if bT == 0 {
		goto a9
	}
	e1 = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, c, bS)
	a = m.M
	k = e1
ba:
	if k == 0 {
		goto R
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e4 = m.G43
	if e3 == e4 {
		goto bb
	}
	N = g
	l = 0
	bY = b + 68
	bZ = -2147483648
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	e5 = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[126])))
	if C == 0 {
		goto bd
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = b0 + 1
be:
	O = m.Env.PyObject_Vectorcall(m, N, bY, bZ, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	if l == 0 {
		goto v
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b1 {
		goto v
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b2
	if b2 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	b3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b3 {
		goto S
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b4
	if b4 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
S:
	b5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b5 {
		goto T
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b6
	if b6 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b7 {
		goto U
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b8
	if b8 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
U:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b9
	if O == b9 {
		goto R
	}
	ca = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ca {
		goto V
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cb
	if cb != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
V:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cc
	if i == cc {
		goto w
	}
	cd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cd {
		goto w
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ce
	if ce != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	if B == 0 {
		goto x
	}
	cf = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cf {
		goto x
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cg
	if cg != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
x:
	ad = 0
	if h == ad {
		d = ad
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ch {
		d = ad
		goto b
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ci
	if ci == 0 {
		aP = h
		goto t
	}
	d = ad
	goto b
a6:
	bP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bP {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bP + 1
bf:
	aG = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bQ {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bQ + 1
bg:
	eY = m.Env.PyException_GetTraceback(m, A)
	a = m.M
	h = eY
	B = A
	i = aG
	goto a7
a9:
	e2 = m.Env.PyObject_GetAttr(m, c, bS)
	a = m.M
	k = e2
	goto ba
d:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ae == 0 {
		goto y
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cl {
		goto y
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cm
	if cm != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
y:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cn
	if s == cn {
		goto z
	}
	co = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < co {
		goto z
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cp
	if cp != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	cq = *(*int32)(unsafe.Add(a, uint32(L)+88))
	e6 = m.G10
	af = 158
	if cq == 0 {
		u = af
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	t = *(*int32)(unsafe.Add(a, uint32(e6)))
	if D == t {
		goto A
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(e7)+84))
	if cr&67108864 == 0 {
		goto bh
	}
	e8 = Fn9211(m, D, t)
	a = m.M
	aN = e8
W:
	if aN == 0 {
		u = af
		goto g
	}
A:
	aO = m.G1
	Fn9098(m, aO+80201, 158, aO+1671)
	a = m.M
	Fn9212(m, L, b+108, b+104, b+100)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[118])))
	fg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(fg)+76))
	if cx == 0 {
		goto bi
	}
	fh = m.G31
	fi = m.T0[cx].(func(*base.Module, int32, int32, int32) int32)(m, c, cw, fh)
	a = m.M
	cy = fi
bj:
	if 0 <= cy {
		goto bk
	}
	u = 161
g:
	cz = *(*int32)(unsafe.Add(a, uint32(L)+92))
	ag = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = B
	if ag == 0 {
		goto B
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cA {
		goto B
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cB
	if cB != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
B:
	if i == 0 {
		goto C
	}
	cC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cC {
		goto C
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cD
	if cD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	P = 0
	if h == P {
		e = P
		f = u
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cE {
		e = P
		f = u
		goto a
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cF
	if cF != 0 {
		e = P
		f = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = P
	f = u
	goto a
R:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aJ
	s = aJ
	goto d
bb:
	ac = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bU {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bU + 1
bl:
	bV = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bV {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bV + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ac
	bW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bW {
		goto X
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bX
	if bX != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
X:
	N = ac
	l = aH
	bY = b + 64
	bZ = 1
	goto bc
bd:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aI
	if l == aI {
		s = k
		goto d
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cj {
		s = k
		goto d
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ck
	if ck != 0 {
		s = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	s = k
	goto d
bk:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ah == 0 {
		goto D
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cG {
		goto D
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cH
	if cH != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
D:
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cI
	ai = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ai == cI {
		goto E
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cJ {
		goto E
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cK
	if cK != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
E:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cL
	aj = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aj == cL {
		goto F
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cM {
		goto F
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cN
	if cN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
F:
	cO = *(*int32)(unsafe.Add(a, uint32(L)+92))
	ak = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = B
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cP
	if ak == cP {
		goto G
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cQ {
		goto G
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cR
	if cR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
G:
	if i == 0 {
		goto H
	}
	cS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cS {
		goto H
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cT
	if cT != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	al = 0
	if h == al {
		d = al
		goto b
	}
	cU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cU {
		d = al
		goto b
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cV
	if cV != 0 {
		d = al
		goto b
	}
	aP = h
	goto t
bh:
	e9 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+84))
	if -1 < fa {
		goto h
	}
	if -1 < cr {
		goto h
	}
	fb = *(*int32)(unsafe.Add(a, uint32(D)+84))
	if fb&1073741824 == 0 {
		goto h
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(t)+87)))
	if fc&64 == 0 {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(D)+172))
	if aK == 0 {
		goto bn
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if cs < 1 {
		u = af
		goto g
	}
	aL = aK + 16
	ct = cs
bo:
	fd = *(*int32)(unsafe.Add(a, uint32(aL)))
	if fd == t {
		goto A
	}
	cu = ct + -1
	if cu == 0 {
		u = af
		goto g
	}
	aL = aL + 4
	ct = cu
	goto bo
h:
	ff = m.Env.PyErr_GivenExceptionMatches(m, D, t)
	a = m.M
	aN = ff
	goto W
bn:
	aM = D
bp:
	if aM == 0 {
		goto bq
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aM)+128))
	if cv != t {
		aM = cv
		goto bp
	}
	goto A
bq:
	fe = m.G14
	aN = base.B2i32(t == fe)
	goto W
bi:
	fj = m.G31
	fk = m.Env.PyObject_SetAttr(m, c, cw, fj)
	a = m.M
	cy = fk
	goto bj
s:
	o = d
	p = 162
	goto c
aJ:
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ == 0 {
		goto Y
	}
	fn = m.G11
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = m.Env.PyErr_GivenExceptionMatches(m, cZ, fo)
	a = m.M
	if fp != 0 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto s
Y:
	aR = Fn9101(m, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aR
	if aR == 0 {
		goto s
	}
	v = aR
	goto aL
br:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
aM:
	am = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	an = *(*int32)(unsafe.Add(a, uint32(v)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c0 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = c0 + 1
bs:
	c1 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c1 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = c1 + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = an
	c2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c2 {
		goto Z
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c3
	if c3 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Z:
	c4 = b + 64
	H = am
	R = an
	c5 = 1
	goto aN
aO:
	fv = m.Env.PyObject_SetAttr(m, c, dc, E)
	a = m.M
	de = fv
	goto aP
aQ:
	df = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < df {
		goto aa
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dg
	if dg != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aa:
	dh = 0
	F = m.Env.PyList_New(m, dh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	di = 163
	if F == dh {
		e = d
		f = di
		goto a
	}
	fw = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[127])))
	fx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(fx)+76))
	if dk == 0 {
		goto bu
	}
	fy = m.T0[dk].(func(*base.Module, int32, int32, int32) int32)(m, c, dj, F)
	a = m.M
	dl = fy
bv:
	if dl < 0 {
		e = d
		f = di
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dm {
		goto ab
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dn
	if dn != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	do = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < do {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = do + 1
bw:
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dp
	fA = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	w = m.Env.PyObject_VectorcallMethod(m, fB, b+64, int32(-2147483647), dp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	dq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dq {
		goto ac
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dr
	if dr != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ac:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ds
	dt = 164
	if w == ds {
		o = d
		p = dt
		goto c
	}
	fC = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[129])))
	fD = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(fD)+72))
	if dv == 0 {
		goto bx
	}
	fE = m.T0[dv].(func(*base.Module, int32, int32) int32)(m, w, du)
	a = m.M
	x = fE
by:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	if x == 0 {
		o = d
		p = dt
		goto c
	}
	dw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dw {
		goto ad
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dx
	if dx != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ad:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dy
	fG = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[130])))
	fH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(fH)+76))
	if dA == dy {
		goto bz
	}
	fI = m.T0[dA].(func(*base.Module, int32, int32, int32) int32)(m, c, dz, x)
	a = m.M
	dB = fI
bA:
	if 0 <= dB {
		goto bB
	}
	e = d
	f = 164
	goto a
bu:
	fz = m.Env.PyObject_SetAttr(m, c, dj, F)
	a = m.M
	dl = fz
	goto bv
bx:
	fF = m.Env.PyObject_GetAttr(m, w, du)
	a = m.M
	x = fF
	goto by
bz:
	fJ = m.Env.PyObject_SetAttr(m, c, dz, x)
	a = m.M
	dB = fJ
	goto bA
bB:
	dC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dC {
		goto ae
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dD
	if dD != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ae:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dE
	fK = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[131])))
	fL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(fL)+76))
	if dG == dE {
		goto bC
	}
	fM = m.G5
	fN = m.T0[dG].(func(*base.Module, int32, int32, int32) int32)(m, c, dF, fM)
	a = m.M
	dH = fN
bD:
	if 0 <= dH {
		goto bE
	}
	e = d
	f = 165
	goto a
bC:
	fO = m.G5
	fP = m.Env.PyObject_SetAttr(m, c, dF, fO)
	a = m.M
	dH = fP
	goto bD
bE:
	fQ = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[132])))
	fR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(fR)+76))
	if dJ == 0 {
		goto bF
	}
	fS = m.G5
	fT = m.T0[dJ].(func(*base.Module, int32, int32, int32) int32)(m, c, dI, fS)
	a = m.M
	dK = fT
bG:
	if 0 <= dK {
		goto bH
	}
	e = d
	f = 166
	goto a
bF:
	fU = m.G5
	fV = m.Env.PyObject_SetAttr(m, c, dI, fU)
	a = m.M
	dK = fV
	goto bG
bH:
	fW = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[133])))
	fX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(fX)+76))
	if dM == 0 {
		goto bI
	}
	fY = m.G30
	fZ = m.T0[dM].(func(*base.Module, int32, int32, int32) int32)(m, c, dL, fY)
	a = m.M
	dN = fZ
bJ:
	if 0 <= dN {
		goto bK
	}
	e = d
	f = 167
	goto a
bI:
	f0 = m.G30
	f1 = m.Env.PyObject_SetAttr(m, c, dL, f0)
	a = m.M
	dN = f1
	goto bJ
bK:
	dO = m.G5
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < dP {
		I = d
		J = dO
		q = b
		goto M
	}
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dP + 1
	I = d
	J = dQ
	q = b
	goto M
}
func Fn9933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cA, fB, b, cB, aP, cC, bB, cD, bC, cE, bD, cF, bE, fC, fD, bF int32
	var cG, bG, cH, bH, cI, aQ, fE, fF, fG, bI, fH, fI, cJ, cK, bJ, bK int32
	var fJ, bL, bM, S, T, fK, fL, fM, fN, cL, fO, cM, fP, G, B, fQ int32
	var cN, fR, fS, D, cO, h, cP, cQ, fT, fU, cR, c, cS, bN, cT, cU int32
	var cV, an, fV, fW, fX, fY, cW, cX, cY, cZ, c0, bO, c1, aR, c2, aS int32
	var fZ, f0, e, c3, c4, bP, f1, bQ, c5, f2, f3, ao, f4, c6, f5, c7 int32
	var f6, f7, p, c8, f8, f9, c9, da, db, dc, dd, aT, de, ga, df, gb int32
	var bR, aU, aV, aW, dg, aX, d, ap, dh, di, dj, dk, f, k, O, l int32
	var gc, gd, dl, ge, bS, dm, bT, dn, bU, do, bV, dp, dq, gf, gg, gh int32
	var dr, ds, i, bW, dt, gi, gj, du, dv, aY, dw, gk, dx, bX, dy, dz int32
	var aq, gl, gm, gn, gp, dA, dB, dC, gq, gr, gs, aZ, dD, bY, dE, dF int32
	var bZ, dG, ar, as, dH, dI, C, dJ, dK, gt, b0, P, at, gu, gv, dL int32
	var dM, dN, dO, dP, g, n, dQ, dR, dS, dT, dU, dV, gw, gx, U, dW int32
	var dX, dY, dZ, d0, d1, gy, gz, V, b1, d2, d3, d4, gA, gB, gC, gD int32
	var gE, gF, gG, gH, d5, d6, gI, W, j, d7, d8, gJ, d9, gK, au, b2 int32
	var ea, b3, eb, ec, ed, ee, av, ef, b4, b5, b6, gL, gM, b7, eg, gN int32
	var gO, gP, gQ, b8, eh, gR, gS, aw, ei, a0, ej, H, I, J, K, gT int32
	var ek, gU, el, gV, gW, o, gX, em, gY, en, gZ, g0, E, eo, ep, g1 int32
	var g2, eq, F, er, b9, es, et, eu, ca, cb, cc, cd, ce, cf, cg, g3 int32
	var g4, ev, a1, ew, g5, g6, g7, g8, ex, a2, ey, ez, eA, eB, eC, eD int32
	var eE, eF, eG, eH, g9, X, eI, ha, hb, eJ, L, eK, eL, eM, hc, hd int32
	var eN, he, hf, hg, hh, eO, hi, hj, ax, eP, eQ, eR, ch, eS, eT, eU int32
	var ay, eV, eW, eX, eY, hk, eZ, e0, hl, hm, hn, ci, cj, ck, cl, cm int32
	var cn, a3, a4, a5, a6, a7, a8, a9, e1, e2, az, aA, aB, aC, aD, aE int32
	var aF, Y, Z, aa, ab, ac, ad, ae, e3, e4, ba, co, cp, cq, cr, cs int32
	var ct, cu, cv, cw, cx, cy, cz, bb, bc, bd, be, bf, bg, bh, bi, bj int32
	var bk, bl, q, r, s, t, u, v, w, x, y, z, A, e5, e6, bm int32
	var bn, Q, bo, bp, bq, br, bs, bt, R, e7, e8, e9, fa, af, ag, ah int32
	var ai, aj, ak, al, am, fb, aG, N, aH, aI, aJ, aK, aL, fc, fd, fe int32
	var ff, fg, fh, fi, fj, fk, fl, bu, fm, fn, bv, fo, fp, bw, fq, fr int32
	var aM, bx, ho, hp, hq, by, fs, ft, bz, fu, fv, bA, fw, fx, fy, aN int32
	var aO int32
	var hr, hs, ht, hu, fz, fA int64
	var hv float64
	_, _, _, _, _, _ = fG, gp, gs, hh, hn, hq
	cA = 0
	fB = m.G0
	b = fB - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 0
	cB = m.G1
	hr = *(*int64)(unsafe.Add(a, uint32(cB)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(cB)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hs
	if l3 == cA {
		goto K
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aP < 0 {
		goto f
	}
	if aP == 0 {
		goto K
	}
	cC = l1 + l2<<2
	switch l2 {
	case 0:
		goto ar
	case 1:
		goto L
	case 2:
		goto M
	case 3:
		goto as
	default:
	}
at:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3
	aQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ + 88042
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aQ + 24710
	fE = m.G10
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_Format(m, fF, aQ+98279, b+64)
	a = m.M
g:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bz == 0 {
		goto p
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < fu {
		goto p
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = fv
	if fv != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
p:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bA == 0 {
		goto q
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fw {
		goto q
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = fx
	if fx != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
q:
	fy = m.G1
	Fn9771(m, fy+88020, 433, fy+2156)
	a = m.M
	aN = b
	aO = 0
h:
	m.G0 = aN + 160
	return aO
f:
	by = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if by == 0 {
		goto g
	}
	fs = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fs {
		goto g
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = ft
	if ft != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	goto g
b:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 3
	bx = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bx + 88042
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bx + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bx + 24710
	ho = m.G10
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = m.Env.PyErr_Format(m, hp, bx+98279, b+96)
	a = m.M
	goto f
au:
	aM = T + 2
	goto b
av:
	aM = T + 3
	goto b
aw:
	aM = l2 + bK
	goto b
i:
	fO = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[136])))
	fP = *(*int32)(unsafe.Add(a, uint32(b)+152))
	G = *(*int32)(unsafe.Add(a, uint32(b)+148))
	B = *(*int32)(unsafe.Add(a, uint32(b)+144))
	fQ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(fQ)+72))
	if cN == 0 {
		goto ax
	}
	fR = m.T0[cN].(func(*base.Module, int32, int32) int32)(m, B, cM)
	a = m.M
	D = fR
ay:
	cO = 439
	h = 0
	if D != 0 {
		goto az
	}
	cP = 0
	cY = cP
	cZ = cO
	c0 = cP
aA:
	bO = 0
	af = bO
	ag = b
	ah = bO
	ai = cY
	aj = cZ
	ak = h
	al = c0
	am = bO
c:
	fb = m.G1
	Fn9771(m, fb+88020, aj, fb+2156)
	a = m.M
	aG = af
	N = ag
	aH = ah
	aI = ai
	aJ = ak
	aK = al
	aL = am
aB:
	if aI == 0 {
		goto r
	}
	fc = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fc {
		goto r
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fd
	if fd != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
r:
	if aK == 0 {
		goto s
	}
	fe = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fe {
		goto s
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ff
	if ff != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
s:
	if aL == 0 {
		goto t
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fg {
		goto t
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fh
	if fh != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
t:
	if aG == 0 {
		goto u
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fi {
		goto u
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fj
	if fj != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
u:
	if aH == 0 {
		goto v
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fk {
		goto v
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fl
	if fl != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
v:
	bu = *(*int32)(unsafe.Add(a, uint32(N)+144))
	if bu == 0 {
		goto w
	}
	fm = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fm {
		goto w
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = fn
	if fn != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
w:
	bv = *(*int32)(unsafe.Add(a, uint32(N)+148))
	if bv == 0 {
		goto x
	}
	fo = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fo {
		goto x
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = fp
	if fp != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
x:
	bw = *(*int32)(unsafe.Add(a, uint32(N)+152))
	if bw == 0 {
		aN = N
		aO = aJ
		goto h
	}
	fq = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fq {
		aN = N
		aO = aJ
		goto h
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = fr
	if fr != 0 {
		aN = N
		aO = aJ
		goto h
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	aN = N
	aO = aJ
	goto h
N:
	cJ = 3
	cK = l2 & cJ
	if cK == cJ {
		bM = l2
		goto aC
	}
	bJ = b + 144 + l2<<2
	bK = 0
aD:
	fJ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if fJ == 0 {
		goto aw
	}
	bL = bK + 1
	if cK^bL != 3 {
		bJ = bJ + 4
		bK = bL
		goto aD
	}
	bM = l2 + bL
aC:
	if uint32(l2) < 3 {
		goto i
	}
	S = b + 144 + bM<<2
	T = bM
aE:
	fK = *(*int32)(unsafe.Add(a, uint32(S)))
	if fK == 0 {
		aM = T
		goto b
	}
	fL = *(*int32)(unsafe.Add(a, uint32(S+4)))
	if fL != 0 {
		goto aF
	}
	aM = T + 1
	goto b
ar:
	bI = 0
	fH = m.G1
	fI = Fn9873(m, l3, cC, b+128, bI, b+144, l2, aP, fH+88042, bI)
	a = m.M
	if fI < bI {
		goto f
	}
	goto N
K:
	if l2 != 3 {
		goto at
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l1)))
	cG = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cG {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cG + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cH {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cH + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cI {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cI + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bH
	goto i
L:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)))
	cF = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cF {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cF + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bD
	bE = 0
	fC = m.G1
	fD = Fn9873(m, l3, cC, b+128, bE, b+144, l2, aP, fC+88042, bE)
	a = m.M
	if fD < bE {
		goto f
	}
	if 2 < uint32(l2) {
		goto i
	}
	goto N
M:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cE {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cE + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bC
	goto L
as:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cD {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cD + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bB
	goto M
aF:
	fM = *(*int32)(unsafe.Add(a, uint32(S+8)))
	if fM == 0 {
		goto au
	}
	fN = *(*int32)(unsafe.Add(a, uint32(S+12)))
	if fN == 0 {
		goto av
	}
	cL = T + 4
	if cL != 3 {
		S = S + 16
		T = cL
		goto aE
	}
	goto i
ax:
	fS = m.Env.PyObject_GetAttr(m, B, cM)
	a = m.M
	D = fS
	goto ay
O:
	if c1 != 0 {
		goto aM
	}
	aR = 0
	H = aR
	I = aR
	J = aR
	K = aR
y:
	gT = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[137])))
	gU = *(*int32)(unsafe.Add(a, uint32(B)+4))
	el = *(*int32)(unsafe.Add(a, uint32(gU)+72))
	if el == 0 {
		goto aN
	}
	gV = m.T0[el].(func(*base.Module, int32, int32) int32)(m, B, ek)
	a = m.M
	o = gV
aO:
	if o != 0 {
		goto aP
	}
	af = H
	ag = b
	ah = I
	ai = c
	aj = 449
	ak = h
	al = J
	am = K
	goto c
az:
	cQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cQ {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cQ + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = G
	fT = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = D
	cR = 0
	c = m.Env.PyObject_VectorcallMethod(m, fU, b+128, int32(-2147483646), cR)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cS {
		goto z
	}
	bN = cS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bN
	if bN != 0 {
		cU = bN
		goto aR
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cT {
		goto z
	}
	cU = cT
aR:
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cV
	if cV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
z:
	an = 0
	if c == an {
		af = an
		ag = b
		ah = an
		ai = cR
		aj = cO
		ak = h
		al = an
		am = an
		goto c
	}
	fV = m.G31
	if c == fV {
		goto P
	}
	fW = m.G30
	if c == fW {
		goto P
	}
	fX = m.G5
	if c != fX {
		goto aS
	}
P:
	fY = m.G31
	c1 = base.B2i32(c == fY)
	goto O
aS:
	cW = 0
	cX = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if cW <= cX {
		c1 = cX
		goto O
	}
	cY = c
	cZ = 440
	c0 = cW
	goto aA
j:
	if Q == 0 {
		goto A
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e7 {
		goto A
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = e8
	if e8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
A:
	if R == 0 {
		goto B
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < e9 {
		goto B
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fa
	if fa != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
B:
	af = bm
	ag = bn
	ah = bo
	ai = bs
	aj = bp
	ak = bq
	al = br
	am = bt
	goto c
a:
	e5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < e5 {
		bm = q
		bn = r
		Q = s
		bo = u
		bp = v
		bq = w
		br = x
		bs = y
		bt = z
		R = A
		goto j
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = e6
	if e6 != 0 {
		bm = q
		bn = r
		Q = s
		bo = u
		bp = v
		bq = w
		br = x
		bs = y
		bt = z
		R = A
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	bm = q
	bn = r
	Q = s
	bo = u
	bp = v
	bq = w
	br = x
	bs = y
	bt = z
	R = A
	goto j
C:
	if be == 0 {
		bm = bb
		bn = bc
		Q = bd
		bo = bf
		bp = bg
		bq = bh
		br = bi
		bs = bj
		bt = bk
		R = bl
		goto j
	}
	q = bb
	r = bc
	s = bd
	t = be
	u = bf
	v = bg
	w = bh
	x = bi
	y = bj
	z = bk
	A = bl
	goto a
D:
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
	bb = cp
	bc = cq
	bd = cr
	be = cs
	bf = ct
	bg = cu
	bh = cv
	bi = cw
	bj = cx
	bk = cy
	bl = cz
	goto C
k:
	e3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if e3 <= 1073741823 {
		goto aT
	}
	bb = Z
	bc = b
	bd = 0
	be = aa
	bf = ab
	bg = ac
	bh = h
	bi = ad
	bj = c
	bk = ae
	bl = 0
	goto C
d:
	Y = az
	Z = aA
	aa = aC
	ab = aB
	ac = aD
	ad = aE
	ae = aF
	goto k
Q:
	e1 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if e1 <= 1073741823 {
		goto aU
	}
	q = a4
	r = b
	s = a5
	t = d
	u = a6
	v = a7
	w = h
	x = e
	y = c
	z = a8
	A = a9
	goto a
R:
	cn = 0
	if ci != 0 {
		a3 = ci
		a4 = cj
		a5 = cn
		a6 = ck
		a7 = cl
		a8 = cm
		a9 = cn
		goto Q
	}
	q = cj
	r = b
	s = cn
	t = d
	u = ck
	v = cl
	w = h
	x = e
	y = c
	z = cm
	A = 0
	goto a
S:
	eX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eX {
		goto T
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eY
	if eY != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
T:
	hk = Fn9908(m)
	a = m.M
	if hk != 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eW
	eZ = m.G1
	if P != 0 {
		goto aW
	}
	e0 = 24710
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eZ + e0
	hl = m.G25
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	hn = m.Env.PyErr_Format(m, hm, eZ+49421, b+48)
	a = m.M
aV:
	ci = P
	cj = k
	ck = l
	cl = 443
	cm = f
	goto R
U:
	q = g
	r = b
	s = 0
	t = d
	u = n
	v = eV
	w = h
	x = e
	y = c
	z = f
	A = 0
	goto a
l:
	g9 = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[139])))
	eI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eI {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = eI + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	ha = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = X
	eJ = 0
	L = m.Env.PyObject_VectorcallMethod(m, hb, b+128, int32(-2147483645), eJ)
	a = m.M
	eK = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eK {
		goto V
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eL
	if eL != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
V:
	if L != 0 {
		goto aZ
	}
	q = g
	r = b
	s = 0
	t = d
	u = n
	v = 448
	w = h
	x = e
	y = c
	z = j
	A = eJ
	goto a
a0:
	g3 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	g4 = m.G20
	if g3 != g4 {
		goto a1
	}
	ev = *(*int32)(unsafe.Add(a, uint32(o)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if ev <= a1 {
		goto W
	}
	if a1 <= ev>>1 {
		goto W
	}
	ew = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ew {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ew + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = a1 + 1
	g5 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(g5+a1<<2))) = F
m:
	eA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eA {
		goto X
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eB
	if eB != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
X:
	eC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eC {
		goto Y
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eD
	if eD != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Y:
	eE = m.G5
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < eF {
		eH = eE
		goto a3
	}
	eG = m.G5
	*(*int32)(unsafe.Add(a, uint32(eG))) = eF + 1
	eH = eG
a3:
	aG = H
	N = b
	aH = I
	aI = c
	aJ = eH
	aK = J
	aL = K
	goto aB
E:
	q = ca
	r = b
	s = 0
	t = cc
	u = cb
	v = cd
	w = h
	x = ce
	y = c
	z = cf
	A = cg
	goto a
aM:
	c2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c2 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = c2 + 1
a4:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aS
	fZ = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = G
	e = m.Env.PyObject_VectorcallMethod(m, f0, b+128, int32(-2147483647), aS)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c3 {
		goto Z
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c4
	if c4 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
Z:
	if e == 0 {
		bP = 0
		af = aS
		ag = b
		ah = bP
		ai = c
		aj = 441
		ak = h
		al = bP
		am = bP
		goto c
	}
	f1 = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[142])))
	c5 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < c5 {
		ao = bQ
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = c5 + 1
	f2 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[142])))
	ao = f3
a5:
	f4 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[137])))
	f5 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(f5)+72))
	if c7 == 0 {
		goto a6
	}
	f6 = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, B, c6)
	a = m.M
	p = f6
a7:
	if p != 0 {
		goto a8
	}
	af = aS
	ag = b
	ah = 0
	ai = c
	aj = 443
	ak = h
	al = e
	am = ao
	goto c
a6:
	f7 = m.Env.PyObject_GetAttr(m, B, c6)
	a = m.M
	p = f7
	goto a7
a8:
	c8 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f8 = m.G20
	if c8 == f8 {
		goto a9
	}
	f9 = m.G21
	if c8 != f9 {
		goto ba
	}
a9:
	c9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if c9 <= 1073741823 {
		goto bb
	}
	aX = 0
	d = p
	ap = 0
F:
	dh = 0
	di = dh
	dj = aX
	dk = dh
	f = ao
bc:
	k = di
	O = dj
	l = dk
bd:
	if ap != 0 {
		goto be
	}
	gc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gd = m.G20
	dl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gc != gd {
		goto bf
	}
	if dl <= O {
		goto n
	}
	ge = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(ge+O<<2)))
	dm = *(*int32)(unsafe.Add(a, uint32(bS)))
	if dm < 1073741824 {
		bU = bS
		do = dm
		goto aa
	}
	bV = bS
ab:
	i = bV
	bW = O + 1
bg:
	dt = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gi = m.G21
	if dt == gi {
		goto bh
	}
	gj = m.G20
	if dt != gj {
		goto bi
	}
	du = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if du != 2 {
		aq = du
		goto ac
	}
	dv = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < dw {
		dx = dv
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = dw + 1
	gk = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dx = gk
bj:
	bX = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(bX)))
	if dy <= 1073741823 {
		dF = aY
		bZ = bX
		dG = dy
		goto ad
	}
	ar = aY
	as = bX
ae:
	dH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dH {
		g = ar
		n = as
		goto o
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dI
	if dI == 0 {
		dN = i
		dO = ar
		dP = as
		goto af
	}
	g = ar
	n = as
o:
	if k == 0 {
		goto G
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dQ {
		goto G
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dR
	if dR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	if l == 0 {
		goto H
	}
	dS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dS {
		goto H
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dT
	if dT != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	dU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dU {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dU + 1
bk:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dV
	gw = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = g
	U = m.Env.PyObject_VectorcallMethod(m, gx, b+128, int32(-2147483647), dV)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dW {
		goto ag
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dX
	if dX != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ag:
	if U != 0 {
		goto bl
	}
	eV = 444
	goto U
ah:
	if 1073741823 < bR {
		aX = aU
		d = aV
		ap = aW
		goto F
	}
	dg = bR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dg
	if dg != 0 {
		aX = aU
		d = aV
		ap = aW
		goto F
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	aX = aU
	d = aV
	ap = aW
	goto F
ba:
	dc = 443
	dd = 0
	aT = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if aT != 0 {
		goto bm
	}
	de = 0
	Y = p
	Z = dd
	aa = de
	ab = de
	ac = dc
	ad = e
	ae = ao
	goto k
bb:
	da = c9 + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = da
	db = 0
	bR = da
	aU = db
	aV = p
	aW = db
	goto ah
bm:
	ga = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	df = *(*int32)(unsafe.Add(a, uint32(ga)+112))
	if df == 0 {
		Y = p
		Z = dd
		aa = aT
		ab = 0
		ac = dc
		ad = e
		ae = ao
		goto k
	}
	gb = *(*int32)(unsafe.Add(a, uint32(p)))
	bR = gb
	aU = -1
	aV = aT
	aW = df
	goto ah
bn:
	d1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gy = m.G36
	gz = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[143])))
	if d1 != gy {
		goto bo
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if b1&1 == 0 {
		goto bp
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < d2 {
		j = V
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = d2 + 1
	j = V
ai:
	d7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d7 {
		goto aj
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d8
	if d8 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aj:
	gJ = m.G5
	if j == gJ {
		goto ak
	}
	if j == c {
		goto l
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gK = m.G36
	if d9 != gK {
		goto bq
	}
	au = *(*int32)(unsafe.Add(a, uint32(j)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if au != b2 {
		goto br
	}
	av = int32(uint32(au) >> 3)
bs:
	if av == 0 {
		goto l
	}
	if av == 1 {
		goto bt
	}
	ef = av << 2
	b4 = av
	b5 = c + 8 + ef
	b6 = j + ef + 8
bu:
	gL = *(*int32)(unsafe.Add(a, uint32(b6)))
	gM = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = gL - gM
	if uint32(b4) < 2 {
		aw = b7
		goto al
	}
	eg = -4
	if b7 == 0 {
		b4 = b4 + -1
		b5 = b5 + eg
		b6 = b6 + eg
		goto bu
	}
	aw = b7
al:
	if aw == 0 {
		goto l
	}
	if au&2 != 0 {
		goto bv
	}
	ei = aw
bw:
	a0 = ei
I:
	ej = int32(uint32(a0^-1) >> 31)
bx:
	if ej == 0 {
		di = g
		dj = bW
		dk = n
		f = j
		goto bc
	}
	goto l
n:
	dr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dr {
		H = k
		I = l
		J = e
		K = f
		goto y
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ds
	if ds != 0 {
		H = k
		I = l
		J = e
		K = f
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	H = k
	I = l
	J = e
	K = f
	goto y
be:
	dp = m.T0[ap].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if dp != 0 {
		i = dp
		bW = O
		goto bg
	}
	dq = m.Env.PyErr_Occurred(m)
	a = m.M
	if dq == 0 {
		goto n
	}
	gf = m.G22
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = Fn9795(m, dq, gg)
	a = m.M
	if gh != 0 {
		goto by
	}
	ca = k
	cb = l
	cc = d
	cd = 443
	ce = e
	cf = f
	cg = 0
	goto E
aa:
	*(*int32)(unsafe.Add(a, uint32(bU))) = do + 1
	bV = bU
	goto ab
bf:
	if dl <= O {
		goto n
	}
	bT = *(*int32)(unsafe.Add(a, uint32(d+16+O<<2)))
	dn = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < dn {
		bV = bT
		goto ab
	}
	bU = bT
	do = dn
	goto aa
by:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
af:
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
	g = dO
	n = dP
	goto o
bi:
	C = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if C != 0 {
		goto bz
	}
	az = i
	aA = k
	aB = l
	aC = d
	aD = 443
	aE = e
	aF = f
	goto d
ad:
	*(*int32)(unsafe.Add(a, uint32(bZ))) = dG + 1
	ar = dF
	as = bZ
	goto ae
bA:
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	dD = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dD {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dD + 1
bB:
	bY = *(*int32)(unsafe.Add(a, uint32(i)+20))
	dE = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741824 <= dE {
		ar = aZ
		as = bY
		goto ae
	}
	dF = aZ
	bZ = bY
	dG = dE
	goto ad
ac:
	if aq < 3 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	gl = m.G1
	gm = m.G25
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = m.Env.PyErr_Format(m, gn, gl+98363, b+16)
	a = m.M
	az = i
	aA = k
	aB = l
	aC = d
	aD = 443
	aE = e
	aF = f
	goto d
bh:
	dz = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if dz == 2 {
		goto bA
	}
	aq = dz
	goto ac
bC:
	dA = 443
	if aq < 0 {
		az = i
		aA = k
		aB = l
		aC = d
		aD = dA
		aE = e
		aF = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aq
	dB = m.G1
	if aq == 1 {
		goto bD
	}
	dC = 24710
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dB + dC
	gq = m.G25
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = m.Env.PyErr_Format(m, gr, dB+49421, b+32)
	a = m.M
	az = i
	aA = k
	aB = l
	aC = d
	aD = dA
	aE = e
	aF = f
	goto d
bD:
	dC = 98896
	goto bE
bz:
	dJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dJ {
		goto am
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dK
	if dK != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
am:
	gt = *(*int32)(unsafe.Add(a, uint32(C)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(gt)+112))
	P = m.T0[b0].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if P == 0 {
		eW = 0
		goto S
	}
	at = m.T0[b0].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if at == 0 {
		eW = 1
		goto S
	}
	gu = m.T0[b0].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	gv = Fn9907(m, gu, 2)
	a = m.M
	if !(0 <= gv) {
		a3 = P
		a4 = k
		a5 = at
		a6 = l
		a7 = 443
		a8 = f
		a9 = C
		goto Q
	}
	dL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dL {
		g = P
		n = at
		goto o
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dM
	if dM != 0 {
		g = P
		n = at
		goto o
	}
	dN = C
	dO = P
	dP = at
	goto af
bl:
	dY = Fn9895(m, U, e)
	a = m.M
	if !(0 <= dY) {
		Y = U
		Z = g
		aa = d
		ab = n
		ac = 444
		ad = e
		ae = f
		goto k
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dZ {
		goto an
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = d0
	if d0 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
an:
	if dY == 0 {
		k = g
		O = bW
		l = n
		goto bd
	}
	goto bn
e:
	if W != 0 {
		j = W
		goto ai
	}
	eV = 445
	goto U
bF:
	d5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if d3 != 0 {
		goto bG
	}
	d6 = d5
bH:
	gI = m.Env.PyLong_FromLong(m, d6+1)
	a = m.M
	W = gI
	goto e
bo:
	gF = m.G35
	if d1 != gF {
		goto bI
	}
	hv = *(*float64)(unsafe.Add(a, uint32(f)+8))
	gG = m.Env.PyFloat_FromDouble(m, base.F64_add(hv, float64(1)))
	a = m.M
	W = gG
	goto e
bp:
	d3 = b1 & 2
	d4 = int32(uint32(b1) >> 3)
	if d4 == 1 {
		goto bF
	}
	if d4 != 2 {
		goto bJ
	}
	ht = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	hu = int64(*(*uint32)(unsafe.Add(a, uint32(f)+12)))
	fz = ht<<30 | hu
	if d3 != 0 {
		goto bK
	}
	fA = fz
bL:
	gA = m.Env.PyLong_FromLongLong(m, fA+1)
	a = m.M
	W = gA
	goto e
bJ:
	gB = m.G36
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+48))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.T0[gD].(func(*base.Module, int32, int32) int32)(m, f, V)
	a = m.M
	W = gE
	goto e
bK:
	fA = 0 - fz
	goto bL
bI:
	gH = m.Env.PyNumber_InPlaceAdd(m, f, V)
	a = m.M
	W = gH
	goto e
bG:
	d6 = 0 - d5
	goto bH
bt:
	gR = *(*int32)(unsafe.Add(a, uint32(j)+12))
	gS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = gR - gS
	goto al
ao:
	eh = 0
	if eh <= b8 {
		ej = b8
		goto bx
	}
	q = g
	r = b
	s = 0
	t = d
	u = n
	v = 446
	w = h
	x = e
	y = c
	z = j
	A = eh
	goto a
ak:
	gP = m.Env.PyObject_RichCompare(m, j, c, int32(5))
	a = m.M
	gQ = Fn9896(m, gP)
	a = m.M
	b8 = gQ
	goto ao
bq:
	gN = m.G35
	if d9 != gN {
		goto ak
	}
	gO = Fn9934(m, j, c)
	a = m.M
	b8 = gO
	goto ao
br:
	ea = 3
	b3 = au & ea
	eb = b2 & ea
	if !(uint32(b3) <= uint32(eb)) {
		a0 = -1
		goto I
	}
	if !(uint32(eb) <= uint32(b3)) {
		a0 = 1
		goto I
	}
	ec = 3
	ed = int32(uint32(au) >> (uint(ec) % 32))
	ee = (ed - int32(uint32(b2)>>(uint(ec)%32))) * (1 - b3)
	if ee != 0 {
		a0 = ee
		goto I
	}
	av = ed
	goto bs
bv:
	ei = 0 - aw
	goto bw
aN:
	gW = m.Env.PyObject_GetAttr(m, B, ek)
	a = m.M
	o = gW
	goto aO
aP:
	gX = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[136])))
	gY = *(*int32)(unsafe.Add(a, uint32(B)+4))
	en = *(*int32)(unsafe.Add(a, uint32(gY)+72))
	if en == 0 {
		goto bM
	}
	gZ = m.T0[en].(func(*base.Module, int32, int32) int32)(m, B, em)
	a = m.M
	E = gZ
bN:
	eo = 449
	if E != 0 {
		goto bO
	}
	ca = H
	cb = I
	cc = o
	cd = eo
	ce = J
	cf = K
	cg = 0
	goto E
bM:
	g0 = m.Env.PyObject_GetAttr(m, B, em)
	a = m.M
	E = g0
	goto bN
bO:
	ep = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ep {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ep + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fP
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = G
	g1 = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = E
	eq = 0
	F = m.Env.PyObject_VectorcallMethod(m, g2, b+128, int32(-2147483645), eq)
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < er {
		goto J
	}
	b9 = er + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b9
	if b9 != 0 {
		et = b9
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < es {
		goto J
	}
	et = es
bQ:
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eu
	if eu != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
J:
	if F != 0 {
		goto a0
	}
	ca = H
	cb = I
	cc = o
	cd = eo
	ce = J
	cf = K
	cg = eq
	goto E
ap:
	az = F
	aA = H
	aB = I
	aC = o
	aD = 449
	aE = J
	aF = K
	goto d
a1:
	g7 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = o
	ex = 0
	a2 = m.Env.PyObject_VectorcallMethod(m, g8, b+128, int32(-2147483646), ex)
	a = m.M
	if a2 == ex {
		goto ap
	}
	ey = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ey {
		goto m
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ez
	if ez != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	goto m
W:
	g6 = m.Env.PyList_Append(m, o, F)
	a = m.M
	if 0 <= g6 {
		goto m
	}
	goto ap
aZ:
	eM = *(*int32)(unsafe.Add(a, uint32(L)+4))
	hc = m.G17
	if eM == hc {
		goto bR
	}
	hd = m.G5
	if L != hd {
		eN = m.G1
		he = *(*int32)(unsafe.Add(a, uint32(eM)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = eN + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = he
		hf = m.G10
		hg = *(*int32)(unsafe.Add(a, uint32(hf)))
		hh = m.Env.PyErr_Format(m, hg, eN+24481, b)
		a = m.M
		ci = L
		cj = g
		ck = n
		cl = 448
		cm = j
		goto R
	}
bR:
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eO
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = L
	hi = m.G25
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	ax = Fn9763(m, hj, b+132, -2147483647)
	a = m.M
	eP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eP {
		goto aq
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eQ
	if eQ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aq:
	eR = 447
	if ax == 0 {
		q = g
		r = b
		s = 0
		t = d
		u = n
		v = eR
		w = h
		x = e
		y = c
		z = j
		A = eO
		goto a
	}
	ch = 0
	Fn9806(m, ax, ch, ch)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(ax)))
	if !(eS <= 1073741823) {
		q = g
		r = b
		s = 0
		t = d
		u = n
		v = eR
		w = h
		x = e
		y = c
		z = j
		A = ch
		goto a
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eT
	eU = 447
	ay = 0
	if eT == ay {
		co = ax
		cp = g
		cq = b
		cr = ay
		cs = d
		ct = n
		cu = eU
		cv = h
		cw = e
		cx = c
		cy = j
		cz = ay
		goto D
	}
	q = g
	r = b
	s = ay
	t = d
	u = n
	v = eU
	w = h
	x = e
	y = c
	z = j
	A = ay
	goto a
aW:
	e0 = 98896
	goto aX
aU:
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = e2
	if e2 != 0 {
		q = a4
		r = b
		s = a5
		t = d
		u = a6
		v = a7
		w = h
		x = e
		y = c
		z = a8
		A = a9
		goto a
	}
	co = a3
	cp = a4
	cq = b
	cr = a5
	cs = d
	ct = a6
	cu = a7
	cv = h
	cw = e
	cx = c
	cy = a8
	cz = a9
	goto D
aT:
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = e4
	ba = 0
	if e4 != 0 {
		bb = Z
		bc = b
		bd = ba
		be = aa
		bf = ab
		bg = ac
		bh = h
		bi = ad
		bj = c
		bk = ae
		bl = ba
		goto C
	}
	co = Y
	cp = Z
	cq = b
	cr = ba
	cs = aa
	ct = ab
	cu = ac
	cv = h
	cw = ad
	cx = c
	cy = ae
	cz = ba
	goto D
}
