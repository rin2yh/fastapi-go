//go:build !arm64 && !amd64

package p62

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p61"
	"unsafe"
)

func Fn590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = at + 94914
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = at + 30796
	eQ = m.G10
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = m.Env.PyErr_Format(m, eR, at+124823, b)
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
	Fn389(m, eu+94903, 504, eu+2451)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aP + 94914
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aP + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aP + 30796
	gs = m.G10
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = m.Env.PyErr_Format(m, gt, aP+124823, b+32)
	a = m.M
	goto n
j:
	eT = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(b)+100))
	av = *(*int32)(unsafe.Add(a, uint32(b)+96))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[4])))
	bP = Fn401(m, av, eU)
	a = m.M
	if 0 <= bP {
		goto aw
	}
	am = 517
k:
	ec = m.G1
	Fn389(m, ec+94903, am, ec+2451)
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
	eF = Fn526(m, l3, l1+l2<<2, b+64, aY, b+96, l2, aV, eE+94914, aY)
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
	bQ = Fn591(m, bO, eW)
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
	Fn389(m, dX+94903, bq, dX+2451)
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
	bU = Fn411(m, a2)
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
	y = Fn400(m, S, b3, b4)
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
	K = Fn400(m, U, ck, cl)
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
	e = Fn574(m, K, au, cq)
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
	Fn389(m, dU+94903, h, dU+2451)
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
	cc = Fn411(m, a5)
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
	q = Fn395(m, y, e, cz)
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
	dE = Fn577(m, Q, bO)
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
	Fn402(m, gq, bo, bo)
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
	s = Fn592(m, y, e, dg)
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
	r = Fn592(m, y, e, ay)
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
	cM = Fn548(m, c, fw, V)
	a = m.M
	if cM < V {
		goto ai
	}
	if cM != 0 {
		goto bu
	}
	fx = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[9])))
	cN = Fn548(m, c, fy, 1)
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
	Fn402(m, fA, aA, aA)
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
	c = Fn593(m, d, f)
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
	u = Fn400(m, X, c4, c5)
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
	cV = Fn424(m, fF)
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
	cZ = Fn411(m, bb)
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
	db = Fn575(m, av, u)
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
	N = Fn569(m, u, gd, 10, 0)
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
	dv = Fn576(m, av, N)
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
func Fn661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, dS, b, a5, aH, aI, a6, aJ, a7, aK, a8, aL, dT, dU, a9, dV int32
	var ba, dW, bb, al, dX, aM, dY, am, bc, aN, aO, bd, aP, be, dZ, bf int32
	var d0, bg, S, d1, bh, bi, d2, d3, d4, l, w, bj, f, bk, bl, d5 int32
	var aQ, d6, T, bm, bn, d7, d8, d9, bo, s, ea, eb, aR, aS, bp, bq int32
	var br, bs, bt, U, G, bu, c, bv, bw, bx, by, an, bz, bA, ec, ed int32
	var bB, bC, ee, bD, ef, aT, eg, V, bE, bF, eh, ei, ej, ek, el, bG int32
	var t, em, en, aU, aV, bH, bI, bJ, bK, bL, W, H, bM, bN, bO, bP int32
	var bQ, bR, bS, eo, ep, bT, eq, bU, er, d, bV, es, et, e, bW, bX int32
	var eu, ev, ew, ex, bY, bZ, b0, b1, b2, b3, ey, ez, q, b4, b5, eA int32
	var eB, eC, eD, b6, b7, b8, b9, ca, cb, cc, eE, eF, r, cd, ce, eG int32
	var eH, eI, eJ, cf, cg, eK, eL, eM, eN, ch, ci, eO, eP, eQ, eR, cj int32
	var ck, eS, eT, I, cl, cm, aW, ao, cn, co, cp, cq, ap, eU, eV, x int32
	var eW, cr, eX, cs, eY, eZ, u, ct, cu, e0, cv, e1, cw, e2, e3, y int32
	var cx, X, cy, cz, cA, cB, cC, e4, e5, cD, cE, cF, cG, cH, cI, cJ int32
	var e6, e7, Y, cK, e8, e9, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU int32
	var cV, cW, fa, fb, Z, aX, cX, fc, fd, cY, cZ, c0, c1, c2, fe, ff int32
	var z, fg, c3, fh, c4, fi, fj, v, c5, c6, c7, fk, c8, fl, c9, fm int32
	var fn, A, J, da, db, dc, dd, aq, de, df, dg, dh, di, aY, aZ, dj int32
	var dk, dl, a0, K, B, L, N, O, P, dm, dn, aa, ab, ac, ad, ae int32
	var do, dp, C, af, ag, ah, dq, dr, ar, as, at, ds, dt, D, E, du int32
	var dv, dw, dx, dy, g, h, i, j, dz, n, k, o, p, fo, au, a1 int32
	var av, aw, a2, dA, Q, ai, aj, fp, a3, a4, ax, ay, dB, F, R, dC int32
	var dD, az, dE, dF, aA, dG, dH, aB, dI, dJ, dK, aC, fq, fr, fs, aD int32
	var dL, dM, aE, dN, dO, aF, dP, dQ, dR, ak int32
	var ft, fu int64
	_, _, _ = d1, d4, fs
	aG = 0
	dS = m.G0
	b = dS - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	a5 = m.G1
	ft = *(*int64)(unsafe.Add(a, uint32(a5)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(a5)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fu
	if l3 == aG {
		goto t
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aH < 0 {
		goto j
	}
	if aH == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto ar
	default:
	}
as:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 95876
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S + 30796
	d1 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto at
	}
	bh = S + 6360
au:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bh
	if l2 < 2 {
		goto av
	}
	bi = 3
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bi
	d2 = m.G10
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_Format(m, d3, S+124823, b)
	a = m.M
f:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aE == 0 {
		goto k
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dN {
		goto k
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dO
	if dO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
k:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aF == 0 {
		goto l
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dP {
		goto l
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dQ
	if dQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
l:
	dR = m.G1
	Fn389(m, dR+95857, 1627, dR+2451)
	a = m.M
	ak = 0
g:
	m.G0 = b + 96
	return ak
j:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aD == 0 {
		goto f
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dL {
		goto f
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dM
	if dM != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	goto f
x:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = dK
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aC + 95876
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aC + 30796
	fq = m.G10
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = m.Env.PyErr_Format(m, fr, aC+124823, b+32)
	a = m.M
	goto j
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bj {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bj + 1
ax:
	f = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bk = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bk {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bk + 1
ay:
	bl = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[5])))
	aQ = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[16])))
	d6 = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, d5, aQ, d6)
	a = m.M
	if T == 0 {
		goto az
	}
	bm = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bm {
		s = T
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bm + 1
	s = T
y:
	ea = *(*int32)(unsafe.Add(a, uint32(s)+4))
	eb = m.G43
	if ea == eb {
		goto aA
	}
	bt = b + 84
	U = s
	G = 0
	bu = -2147483647
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	c = Fn400(m, U, bt, bu)
	a = m.M
	if G == 0 {
		goto m
	}
	bv = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bv {
		goto m
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bw
	if bw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	bx = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bx {
		goto z
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = by
	if by != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
z:
	an = 0
	if c == an {
		dy = an
		goto A
	}
	bz = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bz {
		goto B
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bA
	if bA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
B:
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[17])))
	if c != ed {
		goto aC
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if bB <= 1073741823 {
		goto aD
	}
	F = c
	R = l
n:
	dC = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dC {
		goto C
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dD
	if dD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
C:
	az = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if az == 0 {
		goto o
	}
	dE = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dE {
		goto o
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dF
	if dF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
o:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aA == 0 {
		goto p
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dG {
		goto p
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dH
	if dH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
p:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aB == 0 {
		ak = F
		goto g
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dI {
		ak = F
		goto g
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dJ
	if dJ != 0 {
		ak = F
		goto g
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	ak = F
	goto g
t:
	switch l2 + -2 {
	case 0:
		aN = aG
		goto D
	case 1:
		goto aE
	default:
		goto as
	}
u:
	aL = 0
	dT = m.G1
	dU = Fn526(m, l3, l1+l2<<2, b+80, aL, b+64, l2, aH, dT+95876, aL)
	a = m.M
	if dU < aL {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a9 != 0 {
		al = a9
		goto aF
	}
	dV = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < ba {
		goto aG
	}
	dW = m.G5
	*(*int32)(unsafe.Add(a, uint32(dW))) = ba + 1
aG:
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bb
	al = bb
aF:
	if 1 < uint32(l2) {
		l = al
		goto c
	}
	dX = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if dX == 0 {
		dK = l2
		goto x
	}
	aM = l2 + 1
	if aM == 2 {
		l = al
		goto c
	}
	dY = *(*int32)(unsafe.Add(a, uint32(b+64+aM<<2)))
	if dY == 0 {
		dK = aM
		goto x
	}
	l = al
	goto c
v:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < a8 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = a8 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	goto u
w:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < a7 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = a7 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	goto v
ar:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < a6 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = a6 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aI
	goto w
D:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bd {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bd + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < be {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = be + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aP
	if aN != 0 {
		l = aN
		goto c
	}
	dZ = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < bf {
		goto aM
	}
	d0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d0))) = bf + 1
aM:
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bg
	l = bg
	goto c
aE:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bc {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bc + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	aN = am
	goto D
at:
	bh = S + 7330
	goto au
av:
	bi = 2
	goto aw
E:
	if 1073741823 < a4 {
		F = ax
		R = ay
		goto n
	}
	dB = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = dB
	if dB != 0 {
		F = ax
		R = ay
		goto n
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	F = ax
	R = ay
	goto n
d:
	fp = *(*int32)(unsafe.Add(a, uint32(Q)))
	a3 = Q
	a4 = fp
	ax = ai
	ay = aj
	goto E
F:
	if 1073741823 < a2 {
		Q = au
		ai = av
		aj = aw
		goto d
	}
	dA = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = dA
	if dA != 0 {
		Q = au
		ai = av
		aj = aw
		goto d
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	Q = au
	ai = av
	aj = aw
	goto d
b:
	if k == 0 {
		Q = n
		ai = o
		aj = p
		goto d
	}
	fo = *(*int32)(unsafe.Add(a, uint32(k)))
	au = n
	a1 = k
	av = o
	aw = p
	a2 = fo
	goto F
a:
	dz = m.G1
	Fn389(m, dz+95857, j, dz+2451)
	a = m.M
	n = g
	k = h
	o = 0
	p = i
	goto b
A:
	g = w
	h = dy
	i = l
	j = 1629
	goto a
G:
	dy = 0
	goto A
az:
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto aO
	}
	d7 = m.G11
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_GivenExceptionMatches(m, bn, d8)
	a = m.M
	if d9 == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aO:
	bo = Fn411(m, aQ)
	a = m.M
	if bo == 0 {
		goto G
	}
	s = bo
	goto y
aA:
	aR = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bp {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bp + 1
aP:
	bq = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bq {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bq + 1
aQ:
	br = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < br {
		goto H
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bs
	if bs != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	bt = b + 80
	U = aR
	G = aS
	bu = 2
	goto aB
aC:
	ee = m.G5
	if l != ee {
		d = l
		goto I
	}
	bD = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[5])))
	aT = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[18])))
	eg = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, ef, aT, eg)
	a = m.M
	if V == 0 {
		goto aR
	}
	bE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bE {
		t = V
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bE + 1
	t = V
J:
	em = *(*int32)(unsafe.Add(a, uint32(t)+4))
	en = m.G43
	if em == en {
		goto aS
	}
	bL = b + 84
	W = t
	H = 0
	bM = -2147483648
aT:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	bO = Fn400(m, W, bL, bM)
	a = m.M
	if H == bN {
		goto q
	}
	bP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bP {
		goto q
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bQ
	if bQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
q:
	bR = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bR {
		goto K
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bS
	if bS != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
K:
	eo = m.G5
	if bO != 0 {
		goto aU
	}
	g = c
	h = 0
	i = eo
	j = 1634
	goto a
aD:
	bC = bB + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bC
	a3 = c
	a4 = bC
	ax = c
	ay = l
	goto E
I:
	bV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bV {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bV + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	e = m.Env.PyObject_VectorcallMethod(m, et, b+80, int32(-2147483645), int32(0))
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bW {
		goto L
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bX
	if bX != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	if e != 0 {
		goto aW
	}
	g = c
	h = 0
	i = d
	j = 1636
	goto a
aR:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto M
	}
	eh = m.G11
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.G5
	ek = m.Env.PyErr_GivenExceptionMatches(m, bF, ei)
	a = m.M
	if ek != 0 {
		goto aX
	}
	g = c
	h = an
	i = ej
	j = 1634
	goto a
M:
	el = m.G5
	bG = Fn411(m, aT)
	a = m.M
	if bG != 0 {
		t = bG
		goto J
	}
	g = c
	h = an
	i = el
	j = 1634
	goto a
aX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aS:
	aU = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bH {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bH + 1
aY:
	bI = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bI {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bI + 1
aZ:
	bJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bJ {
		goto N
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bK
	if bK != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
N:
	bL = b + 80
	W = aU
	H = aV
	bM = 1
	goto aT
aU:
	ep = m.G5
	bT = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < bT {
		goto O
	}
	eq = m.G5
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = bU
	if bU != 0 {
		goto O
	}
	er = m.G5
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
O:
	d = bO
	goto I
aW:
	eu = m.G31
	if e == eu {
		goto P
	}
	ev = m.G30
	if e == ev {
		goto P
	}
	ew = m.G5
	if e != ew {
		goto a0
	}
P:
	ex = m.G31
	bZ = base.B2i32(e == ex)
a1:
	if bZ == 0 {
		goto a2
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if b0 <= 1073741823 {
		goto a3
	}
	Q = c
	ai = e
	aj = d
	goto d
a0:
	bY = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= bY {
		bZ = bY
		goto a1
	}
	g = c
	h = e
	i = d
	j = 1637
	goto a
a2:
	b2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b2 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b2 + 1
a4:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b3
	ey = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	q = m.Env.PyObject_VectorcallMethod(m, ez, b+80, int32(-2147483647), b3)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b4 {
		goto Q
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b5
	if b5 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Q:
	if q != 0 {
		goto a5
	}
	g = c
	h = e
	i = d
	j = 1640
	goto a
a3:
	b1 = b0 + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = b1
	au = c
	a1 = e
	av = e
	aw = d
	a2 = b1
	goto F
a5:
	eA = m.G31
	if q == eA {
		goto R
	}
	eB = m.G30
	if q == eB {
		goto R
	}
	eC = m.G5
	if q != eC {
		goto a6
	}
R:
	eD = m.G31
	b8 = base.B2i32(q == eD)
a7:
	b9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b9 {
		goto S
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ca
	if ca != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
S:
	if b8 == 0 {
		goto a8
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cb {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cb + 1
a9:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cc
	eE = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	r = m.Env.PyObject_VectorcallMethod(m, eF, b+80, int32(-2147483647), cc)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cd {
		goto T
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ce
	if ce != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	if r != 0 {
		goto ba
	}
	g = c
	h = e
	i = d
	j = 1641
	goto a
U:
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
	g = c
	h = e
	i = d
	j = dw
	goto a
h:
	if E == 0 {
		g = c
		h = e
		i = d
		j = D
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < du {
		g = c
		h = e
		i = d
		j = D
		goto a
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dv
	if dv != 0 {
		g = c
		h = e
		i = d
		j = D
		goto a
	}
	dw = D
	dx = E
	goto U
V:
	ds = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ds {
		D = ar
		E = as
		goto h
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dt
	if dt != 0 {
		D = ar
		E = as
		goto h
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	D = ar
	E = as
	goto h
i:
	if C == 0 {
		goto r
	}
	dq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dq {
		goto r
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dr
	if dr != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
r:
	if ah == 0 {
		D = af
		E = ag
		goto h
	}
	ar = af
	as = ag
	at = ah
	goto V
s:
	do = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < do {
		C = aa
		af = ab
		ag = ad
		ah = ae
		goto i
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dp
	if dp != 0 {
		C = aa
		af = ab
		ag = ad
		ah = ae
		goto i
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	C = aa
	af = ab
	ag = ad
	ah = ae
	goto i
e:
	dm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dm {
		goto W
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dn
	if dn != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
W:
	if N == 0 {
		C = K
		af = L
		ag = O
		ah = P
		goto i
	}
	aa = K
	ab = L
	ac = N
	ad = O
	ae = P
	goto s
X:
	a0 = 0
	K = a0
	B = dj
	L = dk
	N = dl
	O = a0
	P = a0
	goto e
a6:
	b6 = 0
	b7 = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if b6 <= b7 {
		b8 = b7
		goto a7
	}
	dj = q
	dk = 1640
	dl = b6
	goto X
Y:
	cU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cU {
		goto Z
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cV
	if cV != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Z:
	if cT == 0 {
		goto bb
	}
	cW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cW {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cW + 1
bc:
	fa = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[21])))
	Z = Fn383(m, fb)
	a = m.M
	if Z != 0 {
		goto bd
	}
	aX = 0
	aa = aX
	ab = 1642
	ac = d
	ad = aX
	ae = aX
	goto s
a8:
	eK = m.G31
	if c == eK {
		goto aa
	}
	eL = m.G30
	if c == eL {
		goto aa
	}
	eM = m.G5
	if c != eM {
		goto be
	}
aa:
	eN = m.G31
	ci = base.B2i32(c == eN)
bf:
	if ci != 0 {
		goto bg
	}
	eO = m.G31
	if f == eO {
		goto ab
	}
	eP = m.G30
	if f == eP {
		goto ab
	}
	eQ = m.G5
	if f != eQ {
		goto bh
	}
ab:
	eR = m.G31
	cq = base.B2i32(f == eR)
bi:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if cq == 0 {
		goto bj
	}
	if 1073741823 < ap {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ap + 1
bk:
	eU = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[22])))
	x = Fn383(m, eV)
	a = m.M
	if x != 0 {
		goto bl
	}
	ar = 1648
	as = 0
	at = d
	goto V
ba:
	eG = m.G31
	if r == eG {
		goto ac
	}
	eH = m.G30
	if r == eH {
		goto ac
	}
	eI = m.G5
	if r != eI {
		goto bm
	}
ac:
	eJ = m.G31
	cT = base.B2i32(r == eJ)
	goto Y
bm:
	cf = 0
	cg = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if cf <= cg {
		cT = cg
		goto Y
	}
	dj = r
	dk = 1641
	dl = cf
	goto X
be:
	ch = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= ch {
		ci = ch
		goto bf
	}
	g = c
	h = e
	i = d
	j = 1646
	goto a
bg:
	ck = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ck {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ck + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	eS = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	I = m.Env.PyObject_VectorcallMethod(m, eT, b+80, int32(-2147483645), int32(0))
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cl {
		goto ad
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cm
	if cm != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ad:
	if I != 0 {
		goto bo
	}
	g = c
	h = e
	i = d
	j = 1653
	goto a
bh:
	cj = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= cj {
		cq = cj
		goto bi
	}
	g = c
	h = e
	i = d
	j = 1647
	goto a
bo:
	aW = 0
	ao = Fn540(m, I, aW, aW)
	a = m.M
	if ao == 0 {
		cn = 0
		aa = cn
		ab = 1653
		ac = I
		ad = aW
		ae = cn
		goto s
	}
	co = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < co {
		n = c
		k = e
		o = ao
		p = d
		goto b
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cp
	if cp != 0 {
		n = c
		k = e
		o = ao
		p = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	n = c
	k = e
	o = ao
	p = d
	goto b
bj:
	if 1073741823 < ap {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ap + 1
bp:
	e6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[24])))
	Y = Fn383(m, e7)
	a = m.M
	if Y == 0 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	cK = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	cL = m.Env.PyObject_VectorcallMethod(m, e9, b+80, int32(-2147483645), int32(0))
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cM {
		goto ae
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cN
	if cN != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ae:
	cO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cO {
		goto af
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cP
	if cP != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
af:
	if cL != 0 {
		n = c
		k = e
		o = cL
		p = d
		goto b
	}
	g = c
	h = e
	i = d
	j = 1651
	goto a
bl:
	eW = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[27])))
	eX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(eX)+72))
	if cs == 0 {
		goto br
	}
	eY = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, f, cr)
	a = m.M
	u = eY
bs:
	ct = 1649
	cu = 0
	if u != 0 {
		goto bt
	}
	cx = 0
bu:
	K = cx
	B = x
	L = ct
	N = cu
	O = 0
	P = d
	goto e
br:
	eZ = m.Env.PyObject_GetAttr(m, f, cr)
	a = m.M
	u = eZ
	goto bs
bv:
	X = Fn644(m, u, y)
	a = m.M
	if X != 0 {
		goto bw
	}
	K = u
	B = x
	L = ct
	N = cu
	O = y
	P = d
	goto e
bt:
	e0 = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[27])))
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(e1)+72))
	if cw == 0 {
		goto bx
	}
	e2 = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, c, cv)
	a = m.M
	y = e2
by:
	if y != 0 {
		goto bv
	}
	cx = u
	goto bu
bx:
	e3 = m.Env.PyObject_GetAttr(m, c, cv)
	a = m.M
	y = e3
	goto by
bw:
	cy = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cy {
		goto ag
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cz
	if cz != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ag:
	cA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cA {
		goto ah
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cB
	if cB != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = X
	cC = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	cD = m.Env.PyObject_VectorcallMethod(m, e5, b+80, int32(-2147483644), int32(0))
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cE {
		goto ai
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cF
	if cF != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ai:
	cG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cG {
		goto aj
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cH
	if cH != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aj:
	cI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cI {
		goto ak
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cJ
	if cJ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ak:
	if cD != 0 {
		n = c
		k = e
		o = cD
		p = d
		goto b
	}
	g = c
	h = e
	i = d
	j = 1648
	goto a
bq:
	cQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(cQ <= 1073741823) {
		g = c
		h = e
		i = d
		j = 1651
		goto a
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cR
	cS = 1651
	if cR != 0 {
		g = c
		h = e
		i = d
		j = cS
		goto a
	}
	dw = cS
	dx = d
	goto U
bb:
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[29])))
	z = Fn383(m, ff)
	a = m.M
	if z != 0 {
		goto bz
	}
	g = c
	h = e
	i = d
	j = 1644
	goto a
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Z
	cX = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	cY = m.Env.PyObject_VectorcallMethod(m, fd, b+80, int32(-2147483645), int32(0))
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cZ {
		goto al
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c0
	if c0 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
al:
	c1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c1 {
		goto am
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c2
	if c2 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
am:
	if cY != 0 {
		n = c
		k = e
		o = cY
		p = d
		goto b
	}
	g = c
	h = e
	i = d
	j = 1642
	goto a
bz:
	fg = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[27])))
	fh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(fh)+72))
	if c4 == 0 {
		goto bA
	}
	fi = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, f, c3)
	a = m.M
	v = fi
bB:
	c5 = 1644
	c6 = 0
	if v != 0 {
		goto bC
	}
	c7 = 0
	aY = c7
	aZ = c7
an:
	K = aY
	B = z
	L = c5
	N = aZ
	O = c6
	P = 0
	goto e
bA:
	fj = m.Env.PyObject_GetAttr(m, f, c3)
	a = m.M
	v = fj
	goto bB
bC:
	fk = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[27])))
	fl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(fl)+72))
	if c9 == 0 {
		goto bD
	}
	fm = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, c, c8)
	a = m.M
	A = fm
bE:
	if A != 0 {
		goto bF
	}
	aY = v
	aZ = 0
	goto an
bD:
	fn = m.Env.PyObject_GetAttr(m, c, c8)
	a = m.M
	A = fn
	goto bE
bF:
	J = Fn644(m, v, A)
	a = m.M
	if J == 0 {
		aY = v
		aZ = A
		goto an
	}
	da = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < da {
		goto ao
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = db
	if db != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ao:
	dc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dc {
		goto ap
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dd
	if dd != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ap:
	aq = Fn538(m, z, J)
	a = m.M
	if aq == 0 {
		de = 0
		K = de
		B = z
		L = c5
		N = de
		O = c6
		P = J
		goto e
	}
	df = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < df {
		goto aq
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dg
	if dg != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aq:
	dh = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dh {
		n = c
		k = e
		o = aq
		p = d
		goto b
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = di
	if di != 0 {
		n = c
		k = e
		o = aq
		p = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	n = c
	k = e
	o = aq
	p = d
	goto b
}
func Fn768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 65549
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 30796
	eh = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aD
	}
	bg = R + 6360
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
	ek = m.Env.PyErr_Format(m, ej, R+124823, b)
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
	Fn389(m, d7+65530, 3515, d7+2451)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar + 65549
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar + 30796
	fS = m.G10
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_Format(m, fT, ar+124823, b+32)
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
	bs = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[31])))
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
	bQ = Fn400(m, W, bN, bO)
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
	Fn389(m, dH+65530, n, dH+2451)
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
	ea = Fn526(m, l3, l1+l2<<2, b+64, aA, b+80, l2, aw, d9+65549, aA)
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
	bg = R + 7330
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
	bn = Fn411(m, aF)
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
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[32])))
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
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[32])))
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
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[33])))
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
	bt = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[31])))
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
	bX = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[34])))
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
	b3 = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[34])))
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
	bI = Fn411(m, aH)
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
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[35])))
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
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[35])))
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
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[33])))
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
	cA = Fn424(m, fh)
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
	cE = Fn424(m, fm)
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
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[19])))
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
	cM = Fn424(m, fu)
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
	cQ = Fn424(m, fz)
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
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[36])))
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
	dg = Fn548(m, z, fL, aV)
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
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[37])))
	do = Fn548(m, I, fP, -1)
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
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[38])))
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
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[33])))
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
func Fn769(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 65603
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 30796
	eh = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aD
	}
	bg = R + 6360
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
	ek = m.Env.PyErr_Format(m, ej, R+124823, b)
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
	Fn389(m, d7+65584, 3545, d7+2451)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar + 65603
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar + 30796
	fS = m.G10
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_Format(m, fT, ar+124823, b+32)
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
	bs = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[31])))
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
	bQ = Fn400(m, W, bN, bO)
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
	Fn389(m, dH+65584, n, dH+2451)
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
	ea = Fn526(m, l3, l1+l2<<2, b+64, aA, b+80, l2, aw, d9+65603, aA)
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
	bg = R + 7330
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
	bn = Fn411(m, aF)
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
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[32])))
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
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[32])))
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
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[33])))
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
	bt = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[31])))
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
	bX = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[34])))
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
	b3 = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[34])))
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
	bI = Fn411(m, aH)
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
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[35])))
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
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[35])))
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
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[33])))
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
	cA = Fn424(m, fh)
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
	cE = Fn424(m, fm)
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
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[19])))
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
	cM = Fn424(m, fu)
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
	cQ = Fn424(m, fz)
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
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[36])))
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
	dg = Fn548(m, z, fL, aV)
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
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[37])))
	do = Fn548(m, I, fP, -1)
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
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[38])))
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
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[33])))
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
func Fn798(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var br, eb, b, aZ, aq, bs, a0, bt, a1, bu, a2, bv, a3, bw, a4, bx int32
	var a5, ec, ed, a6, by, a7, bz, a8, bA, a9, bB, ba, bC, ar, ee, ef int32
	var eg, bb, eh, ei, bD, bc, bE, bd, ej, bF, bG, be, K, L, ek, el int32
	var em, en, bH, A, u, eo, ep, eq, bf, er, bI, es, et, eu, ev, N int32
	var bg, ew, ex, V, bJ, bK, bL, bM, bN, bO, e, f, bP, ey, W, ez int32
	var bQ, bh, eA, eB, eC, eD, bR, v, eE, eF, eG, eH, eI, bi, bS, bT int32
	var bU, bV, bW, eJ, as, at, eK, eL, eM, bX, i, eN, X, au, eO, eP int32
	var eQ, bY, h, eR, eS, eT, j, eU, av, eV, eW, eX, bZ, x, bj, eY int32
	var eZ, e0, b0, b1, b2, Y, e1, e2, e3, e4, aw, ax, ay, b3, Z, b4 int32
	var b5, b6, b7, b8, b9, ca, cb, e5, e6, aa, cc, cd, ce, cf, cg, ch int32
	var e7, ab, e8, ci, bk, e9, fa, fb, fc, cj, w, fd, fe, ff, fg, fh int32
	var bl, ck, cl, cm, cn, co, fi, az, aA, fj, fk, fl, cp, k, fm, aB int32
	var fn, fo, l, fp, aC, fq, fr, fs, cq, n, ft, aD, fu, fv, fw, cr int32
	var y, bm, fx, fy, fz, cs, ct, cu, ac, fA, fB, fC, fD, aE, aF, aG int32
	var cv, ad, cw, cx, cy, cz, cA, cB, cC, cD, fE, fF, ae, cE, cF, cG int32
	var cH, cI, cJ, cK, cL, cM, fG, cN, aH, fH, fI, fJ, cO, d, cP, fK int32
	var cQ, cR, cS, aI, fL, fM, cT, cU, fN, fO, fP, fQ, fR, O, cV, fS int32
	var fT, cW, cX, cY, B, fU, fV, g, cZ, c0, c1, fW, c2, c3, c4, aJ int32
	var fX, fY, c5, c6, bn, c7, fZ, f0, f1, f2, C, f3, f4, o, c8, c9 int32
	var bo, aK, f5, aL, f6, f7, f8, da, z, bp, f9, ga, gb, db, dc, dd int32
	var af, gc, gd, ge, gf, aM, aN, aO, de, ag, df, dg, dh, di, dj, dk int32
	var dl, dm, gg, gh, ah, dn, do, dp, dq, dr, ds, dt, P, Q, du, dv int32
	var dw, dx, D, E, F, dy, dz, dA, dB, dC, dD, dE, dF, R, S, T int32
	var U, bq, p, q, r, s, t, dG, dH, G, ai, H, aj, dI, dJ, dK int32
	var dL, I, J, dM, dN, ak, al, c, dO, gi, am, an, dP, dQ, aP, dR int32
	var dS, aQ, dT, dU, aR, dV, dW, aS, dX, dY, ao, aT, gj, gk, gl, aU int32
	var dZ, d0, aV, d1, d2, aW, d3, d4, aX, d5, d6, aY, d7, d8, d9, ap int32
	var ea, gm, gn, gp int64
	_, _ = eg, gl
	br = 0
	eb = m.G0
	b = eb - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = br
	ea = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ea
	aZ = m.G1
	gm = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gp
	if l3 == br {
		goto H
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto h
	}
	if aq == 0 {
		goto H
	}
	bs = l1 + l2<<2
	switch l2 {
	case 0:
		goto ap
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto K
	case 4:
		goto L
	case 5:
		goto aq
	default:
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ar + 59996
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar + 30796
	ee = m.G10
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_Format(m, ef, ar+124823, b)
	a = m.M
i:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aV == 0 {
		goto q
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < d1 {
		goto q
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = d2
	if d2 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
q:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aW == 0 {
		goto r
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < d3 {
		goto r
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = d4
	if d4 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
r:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aX == 0 {
		goto s
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < d5 {
		goto s
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = d6
	if d6 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
s:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aY == 0 {
		goto t
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < d7 {
		goto t
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = d8
	if d8 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
t:
	d9 = m.G1
	Fn389(m, d9+59977, 4005, d9+2451)
	a = m.M
	ap = 0
j:
	m.G0 = b + 128
	return ap
h:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aU == 0 {
		goto i
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dZ {
		goto i
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = d0
	if d0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	goto i
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	aT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aT + 59996
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aT + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aT + 30796
	gj = m.G10
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = m.Env.PyErr_Format(m, gk, aT+124823, b+32)
	a = m.M
	goto h
as:
	ao = L + 2
	goto c
at:
	ao = L + 3
	goto c
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+68))
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	eo = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(eo)+87)))
	if ep&1 != 0 {
		goto au
	}
	eq = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[42])))
	er = m.G5
	if bf == er {
		goto av
	}
	bI = *(*int32)(unsafe.Add(a, uint32(A)+4))
	es = *(*int32)(unsafe.Add(a, uint32(bI)+84))
	et = m.G17
	if bI == et {
		goto M
	}
	if es&268435456 == 0 {
		goto M
	}
av:
	eu = m.Env.PyNumber_Remainder(m, bf, A)
	a = m.M
	N = eu
aw:
	bg = 4007
	if N == 0 {
		c = bg
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = N
	ew = m.G10
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	V = Fn400(m, ex, b+100, -2147483647)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bJ {
		goto N
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bK
	if bK != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
N:
	if V == 0 {
		c = bg
		goto a
	}
	bL = 0
	Fn402(m, V, bL, bL)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bM {
		c = bg
		goto a
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bN
	bO = 4007
	if bN == 0 {
		ak = V
		al = bO
		goto d
	}
	c = bO
a:
	dO = m.G1
	Fn389(m, dO+59977, c, dO+2451)
	a = m.M
	gi = *(*int32)(unsafe.Add(a, uint32(b)+64))
	am = 0
	an = gi
ax:
	if an == 0 {
		goto u
	}
	dP = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dP {
		goto u
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dQ
	if dQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
u:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aP == 0 {
		goto v
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dR {
		goto v
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dS
	if dS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
v:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aQ == 0 {
		goto w
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dT {
		goto w
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dU
	if dU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
w:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aR == 0 {
		goto x
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dV {
		goto x
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dW
	if dW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
x:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aS == 0 {
		ap = am
		goto j
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dX {
		ap = am
		goto j
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dY
	if dY != 0 {
		ap = am
		goto j
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	ap = am
	goto j
O:
	bD = (1 - l2) & 3
	if bD == 0 {
		be = l2
		goto ay
	}
	bc = b + 64 + l2<<2
	bE = bD
	bd = l2
az:
	ej = *(*int32)(unsafe.Add(a, uint32(bc)))
	if ej == 0 {
		ao = bd
		goto c
	}
	bF = bd + 1
	bG = bE + -1
	if bG != 0 {
		bc = bc + 4
		bE = bG
		bd = bF
		goto az
	}
	be = bF
ay:
	if uint32(l2+-2) < 3 {
		goto k
	}
	K = b + 64 + be<<2
	L = be
aA:
	ek = *(*int32)(unsafe.Add(a, uint32(K)))
	if ek == 0 {
		ao = L
		goto c
	}
	el = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if el != 0 {
		goto aB
	}
	ao = L + 1
	goto c
ap:
	bb = 0
	eh = m.G1
	ei = Fn526(m, l3, bs, b+96, bb, b+64, l2, aq, eh+59996, bb)
	a = m.M
	if ei < bb {
		goto h
	}
	goto O
H:
	if l2 != 5 {
		goto ar
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < by {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = by + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bz {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bz + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bA {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bA + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < bB {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = bB + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bC {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = bC + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ba
	goto k
I:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bx = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bx {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bx + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a4
	a5 = 0
	ec = m.G1
	ed = Fn526(m, l3, bs, b+96, a5, b+64, l2, aq, ec+59996, a5)
	a = m.M
	if ed < a5 {
		goto h
	}
	if 4 < uint32(l2) {
		goto k
	}
	goto O
J:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bw {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bw + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a3
	goto I
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bv {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bv + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a2
	goto J
L:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bu {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bu + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a1
	goto K
aq:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bt {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bt + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a0
	goto L
aB:
	em = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if em == 0 {
		goto as
	}
	en = *(*int32)(unsafe.Add(a, uint32(K+12)))
	if en == 0 {
		goto at
	}
	bH = L + 4
	if bH != 5 {
		K = K + 16
		L = bH
		goto aA
	}
	goto k
d:
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	c = al
	goto a
au:
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ey = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[43])))
	ez = m.G5
	if W != ez {
		goto aM
	}
	bQ = m.G5
	if f != bQ {
		goto l
	}
	bV = bQ
aN:
	bW = Fn561(m, u, e)
	a = m.M
	if 0 <= bW {
		goto aO
	}
	c = 4009
	goto a
M:
	ev = m.Env.PyUnicode_Format(m, bf, A)
	a = m.M
	N = ev
	goto aw
e:
	dM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dM {
		c = J
		goto a
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dN
	if dN != 0 {
		c = J
		goto a
	}
	ak = I
	al = J
	goto d
m:
	if G == 0 {
		goto y
	}
	dI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dI {
		goto y
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dJ
	if dJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
y:
	if H == 0 {
		goto z
	}
	dK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dK {
		goto z
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dL
	if dL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
z:
	if ai == 0 {
		c = aj
		goto a
	}
	I = ai
	J = aj
	goto e
b:
	dG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dG {
		G = p
		ai = r
		H = s
		aj = t
		goto m
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dH
	if dH != 0 {
		G = p
		ai = r
		H = s
		aj = t
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	G = p
	ai = r
	H = s
	aj = t
	goto m
f:
	bq = 0
	if S == bq {
		G = R
		ai = bq
		H = T
		aj = U
		goto m
	}
	p = R
	q = S
	r = bq
	s = T
	t = U
	goto b
P:
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
	R = dB
	S = dC
	T = dE
	U = dF
	goto f
g:
	dy = *(*int32)(unsafe.Add(a, uint32(i)))
	if dy <= 1073741823 {
		goto aP
	}
	R = D
	S = E
	T = F
	U = 4010
	goto f
Q:
	dx = 0
	D = dx
	E = dx
	F = X
	goto g
n:
	du = *(*int32)(unsafe.Add(a, uint32(k)))
	if du <= 1073741823 {
		goto aQ
	}
	R = P
	S = Q
	T = l
	U = 4013
	goto f
A:
	P = 0
	Q = aB
	goto n
o:
	fU = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[44])))
	g = m.Env.PyObject_Format(m, B, fV)
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cZ {
		goto R
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c0
	if c0 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
R:
	if g != 0 {
		goto aR
	}
	I = d
	J = 4016
	goto e
B:
	fR = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[45])))
	cV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cV {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cV + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bP
	fS = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = O
	cW = m.Env.PyObject_VectorcallMethod(m, fT, b+96, int32(-2147483644), int32(0))
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cX {
		goto S
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cY
	if cY != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
S:
	if cW != 0 {
		am = cW
		an = bP
		goto ax
	}
	c = 4017
	goto a
aT:
	e7 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[47])))
	e8 = m.G5
	if ab != e8 {
		goto aU
	}
	ci = m.G5
	if e != ci {
		goto p
	}
	cn = ci
aV:
	co = Fn575(m, u, f)
	a = m.M
	if 0 <= co {
		goto aW
	}
	c = 4012
	goto a
C:
	bV = f
	goto aN
T:
	if bU == 0 {
		goto aT
	}
	goto C
l:
	bR = 4008
	v = m.Env.PyObject_RichCompare(m, f, W, int32(2))
	a = m.M
	if v == 0 {
		c = bR
		goto a
	}
	eE = m.G31
	if v == eE {
		goto U
	}
	eF = m.G30
	if v == eF {
		goto U
	}
	eG = m.G5
	if v != eG {
		goto aX
	}
U:
	eH = m.G31
	bi = base.B2i32(v == eH)
aY:
	bS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bS {
		goto V
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bT
	if bT != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
V:
	if bi < 0 {
		c = bR
		goto a
	}
	bU = bi
	goto T
aM:
	bh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eA = m.G35
	if bh == eA {
		goto l
	}
	eB = m.G36
	if bh != eB {
		goto aZ
	}
	if f == W {
		goto C
	}
	goto l
aZ:
	eC = m.G17
	if bh != eC {
		goto l
	}
	if f == W {
		goto C
	}
	eD = m.Env.PyUnicode_Equal(m, f, W)
	a = m.M
	bU = base.B2i32(eD != 0)
	goto T
aX:
	eI = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	bi = eI
	goto aY
aO:
	if bW == 0 {
		goto B
	}
	eJ = m.G1
	as = 4010
	at = m.Env.PyObject_Str(m, A)
	a = m.M
	if at == 0 {
		c = as
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[48])))
	eL = *(*int32)(unsafe.Add(a, uint32(at)+4))
	eM = m.G17
	if eL == eM {
		i = at
		goto a0
	}
	bX = Fn799(m, at, eK)
	a = m.M
	if bX == 0 {
		c = as
		goto a
	}
	i = bX
a0:
	eN = m.G1
	X = 0
	au = m.Env.PyObject_Str(m, bV)
	a = m.M
	if au == X {
		goto Q
	}
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[48])))
	eP = *(*int32)(unsafe.Add(a, uint32(au)+4))
	eQ = m.G17
	if eP == eQ {
		h = au
		goto a1
	}
	bY = Fn799(m, au, eO)
	a = m.M
	if bY == 0 {
		goto Q
	}
	h = bY
a1:
	eR = m.G1
	eS = Fn800(m, e)
	a = m.M
	eT = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[44])))
	j = Fn799(m, eS, eT)
	a = m.M
	if j == 0 {
		D = 0
		E = h
		F = X
		goto g
	}
	eU = m.G1
	av = m.Env.PyObject_Str(m, u)
	a = m.M
	if av == 0 {
		D = j
		E = h
		F = X
		goto g
	}
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[48])))
	eW = *(*int32)(unsafe.Add(a, uint32(av)+4))
	eX = m.G17
	if eW == eX {
		x = av
		goto a2
	}
	bZ = Fn799(m, av, eV)
	a = m.M
	if bZ == 0 {
		D = j
		E = h
		F = X
		goto g
	}
	x = bZ
a2:
	bj = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	b0 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = j
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = x
	Y = 7
	e1 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	e2 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	e3 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aw = 25
	ax = 31
	ay = 2
	b3 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	Z = Fn553(m, b+96, Y, e1+e2+e3+e4+23, b1<<(uint(aw)%32)>>(uint(ax)%32)+int32(uint32(b1)>>(uint(ay)%32))&Y|(b0<<(uint(aw)%32)>>(uint(ax)%32)+int32(uint32(b0)>>(uint(ay)%32))&Y)|(b2<<(uint(aw)%32)>>(uint(ax)%32)+int32(uint32(b2)>>(uint(ay)%32))&Y)|(b3<<(uint(aw)%32)>>(uint(ax)%32)+int32(uint32(b3)>>(uint(ay)%32))&Y))
	a = m.M
	if Z == 0 {
		D = j
		E = h
		F = x
		goto g
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b4 {
		goto W
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b5
	if b5 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
W:
	b6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b6 {
		goto X
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b7
	if b7 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
X:
	b8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b8 {
		goto Y
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b9
	if b9 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Y:
	ca = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ca {
		goto Z
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cb
	if cb != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Z
	e5 = m.G25
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	aa = Fn400(m, e6, b+92, -2147483647)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cc {
		goto aa
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cd
	if cd != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aa:
	if aa == 0 {
		c = as
		goto a
	}
	ce = 0
	Fn402(m, aa, ce, ce)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cf {
		c = as
		goto a
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cg
	ch = 4010
	if cg == 0 {
		ak = aa
		al = ch
		goto d
	}
	c = ch
	goto a
a3:
	cK = 4015
	cL = Fn575(m, u, f)
	a = m.M
	if cL < 0 {
		c = cK
		goto a
	}
	if cL != 0 {
		goto a4
	}
	cM = Fn561(m, u, e)
	a = m.M
	if cM < 0 {
		c = cK
		goto a
	}
	if cM == 0 {
		goto B
	}
a4:
	fG = m.G1
	cN = 4016
	aH = m.Env.PyObject_Str(m, A)
	a = m.M
	if aH == 0 {
		c = cN
		goto a
	}
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[48])))
	fI = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	fJ = m.G17
	if fI == fJ {
		d = aH
		goto a5
	}
	cO = Fn799(m, aH, fH)
	a = m.M
	if cO == 0 {
		c = cN
		goto a
	}
	d = cO
a5:
	cP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+87)))
	if fK&1 == 0 {
		goto a6
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cQ {
		B = f
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cQ + 1
	B = f
	goto o
D:
	cn = e
	goto aV
ab:
	if cm == 0 {
		goto a3
	}
	goto D
p:
	cj = 4011
	w = m.Env.PyObject_RichCompare(m, e, ab, int32(2))
	a = m.M
	if w == 0 {
		c = cj
		goto a
	}
	fd = m.G31
	if w == fd {
		goto ac
	}
	fe = m.G30
	if w == fe {
		goto ac
	}
	ff = m.G5
	if w != ff {
		goto a7
	}
ac:
	fg = m.G31
	bl = base.B2i32(w == fg)
a8:
	ck = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ck {
		goto ad
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cl
	if cl != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ad:
	if bl < 0 {
		c = cj
		goto a
	}
	cm = bl
	goto ab
aU:
	bk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e9 = m.G35
	if bk == e9 {
		goto p
	}
	fa = m.G36
	if bk != fa {
		goto a9
	}
	if e == ab {
		goto D
	}
	goto p
a9:
	fb = m.G17
	if bk != fb {
		goto p
	}
	if e == ab {
		goto D
	}
	fc = m.Env.PyUnicode_Equal(m, e, ab)
	a = m.M
	cm = base.B2i32(fc != 0)
	goto ab
a7:
	fh = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	bl = fh
	goto a8
aW:
	if co == 0 {
		goto B
	}
	fi = m.G1
	az = 4013
	aA = m.Env.PyObject_Str(m, A)
	a = m.M
	if aA == 0 {
		c = az
		goto a
	}
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[48])))
	fk = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	fl = m.G17
	if fk == fl {
		k = aA
		goto ba
	}
	cp = Fn799(m, aA, fj)
	a = m.M
	if cp == 0 {
		c = az
		goto a
	}
	k = cp
ba:
	fm = m.G1
	aB = 0
	fn = Fn800(m, f)
	a = m.M
	fo = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[44])))
	l = Fn799(m, fn, fo)
	a = m.M
	if l == aB {
		goto A
	}
	fp = m.G1
	aC = m.Env.PyObject_Str(m, cn)
	a = m.M
	if aC == 0 {
		goto A
	}
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[48])))
	fr = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	fs = m.G17
	if fr == fs {
		n = aC
		goto bb
	}
	cq = Fn799(m, aC, fq)
	a = m.M
	if cq == 0 {
		goto A
	}
	n = cq
bb:
	ft = m.G1
	aD = m.Env.PyObject_Str(m, u)
	a = m.M
	if aD == 0 {
		P = n
		Q = aB
		goto n
	}
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[48])))
	fv = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	fw = m.G17
	if fv == fw {
		y = aD
		goto bc
	}
	cr = Fn799(m, aD, fu)
	a = m.M
	if cr == 0 {
		P = n
		Q = aB
		goto n
	}
	y = cr
bc:
	bm = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fz
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k
	cs = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	ct = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = n
	cu = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = y
	ac = 7
	fA = *(*int32)(unsafe.Add(a, uint32(k)+8))
	fB = *(*int32)(unsafe.Add(a, uint32(l)+8))
	fC = *(*int32)(unsafe.Add(a, uint32(n)+8))
	fD = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aE = 25
	aF = 31
	aG = 2
	cv = *(*int32)(unsafe.Add(a, uint32(y)+16))
	ad = Fn553(m, b+96, ac, fA+fB+fC+fD+23, ct<<(uint(aE)%32)>>(uint(aF)%32)+int32(uint32(ct)>>(uint(aG)%32))&ac|(cs<<(uint(aE)%32)>>(uint(aF)%32)+int32(uint32(cs)>>(uint(aG)%32))&ac)|(cu<<(uint(aE)%32)>>(uint(aF)%32)+int32(uint32(cu)>>(uint(aG)%32))&ac)|(cv<<(uint(aE)%32)>>(uint(aF)%32)+int32(uint32(cv)>>(uint(aG)%32))&ac))
	a = m.M
	if ad == 0 {
		P = n
		Q = y
		goto n
	}
	cw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cw {
		goto ae
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cx
	if cx != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ae:
	cy = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cy {
		goto af
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cz
	if cz != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
af:
	cA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cA {
		goto ag
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cB
	if cB != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ag:
	cC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cC {
		goto ah
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cD
	if cD != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ad
	fE = m.G25
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	ae = Fn400(m, fF, b+92, -2147483647)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cE {
		goto ai
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cF
	if cF != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ai:
	if ae == 0 {
		c = az
		goto a
	}
	cG = 0
	Fn402(m, ae, cG, cG)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cH {
		c = az
		goto a
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cI
	cJ = 4013
	if cI == 0 {
		ak = ae
		al = cJ
		goto d
	}
	c = cJ
	goto a
a6:
	cR = *(*int32)(unsafe.Add(a, uint32(cP)+48))
	if cR == 0 {
		goto E
	}
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+64))
	if cS == 0 {
		goto E
	}
	aI = m.T0[cS].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if aI == 0 {
		goto E
	}
	fL = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	fM = m.G36
	if fL == fM {
		B = aI
		goto o
	}
	cT = Fn801(m, aI)
	a = m.M
	if cT != 0 {
		B = cT
		goto o
	}
	I = d
	J = 4016
	goto e
E:
	cU = 4016
	fN = m.Env.PyErr_Occurred(m)
	a = m.M
	if fN != 0 {
		I = d
		J = cU
		goto e
	}
	fO = m.G1
	fP = m.G10
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	m.Env.PyErr_SetString(m, fQ, fO+89800)
	a = m.M
	I = d
	J = cU
	goto e
aR:
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+87)))
	if fW&1 == 0 {
		goto bd
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c2 {
		C = e
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = c2 + 1
	C = e
F:
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[44])))
	o = m.Env.PyObject_Format(m, C, f4)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c8 {
		goto aj
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c9
	if c9 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aj:
	bo = 0
	aK = 4016
	if o != 0 {
		goto be
	}
	p = 0
	q = g
	r = d
	s = bo
	t = aK
	goto b
bd:
	c3 = *(*int32)(unsafe.Add(a, uint32(c1)+48))
	if c3 == 0 {
		goto G
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+64))
	if c4 == 0 {
		goto G
	}
	aJ = m.T0[c4].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if aJ == 0 {
		goto G
	}
	fX = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	fY = m.G36
	if fX == fY {
		C = aJ
		goto F
	}
	c5 = Fn801(m, aJ)
	a = m.M
	if c5 != 0 {
		C = c5
		goto F
	}
	c6 = 0
	p = c6
	q = g
	r = d
	s = c6
	t = 4016
	goto b
G:
	bn = 0
	c7 = 4016
	fZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if fZ != bn {
		p = 0
		q = g
		r = d
		s = bn
		t = c7
		goto b
	}
	f0 = m.G1
	f1 = m.G10
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	m.Env.PyErr_SetString(m, f2, f0+89800)
	a = m.M
	p = 0
	q = g
	r = d
	s = bn
	t = c7
	goto b
be:
	f5 = m.G1
	aL = m.Env.PyObject_Str(m, u)
	a = m.M
	if aL == 0 {
		p = o
		q = g
		r = d
		s = bo
		t = aK
		goto b
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[48])))
	f7 = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	f8 = m.G17
	if f7 == f8 {
		z = aL
		goto bf
	}
	da = Fn799(m, aL, f6)
	a = m.M
	if da == 0 {
		p = o
		q = g
		r = d
		s = bo
		t = aK
		goto b
	}
	z = da
bf:
	bp = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gb
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	db = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	dc = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	dd = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = z
	af = 7
	gc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gd = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ge = *(*int32)(unsafe.Add(a, uint32(o)+8))
	gf = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aM = 25
	aN = 31
	aO = 2
	de = *(*int32)(unsafe.Add(a, uint32(z)+16))
	ag = Fn553(m, b+96, af, gc+gd+ge+gf+22, dc<<(uint(aM)%32)>>(uint(aN)%32)+int32(uint32(dc)>>(uint(aO)%32))&af|(db<<(uint(aM)%32)>>(uint(aN)%32)+int32(uint32(db)>>(uint(aO)%32))&af)|(dd<<(uint(aM)%32)>>(uint(aN)%32)+int32(uint32(dd)>>(uint(aO)%32))&af)|(de<<(uint(aM)%32)>>(uint(aN)%32)+int32(uint32(de)>>(uint(aO)%32))&af))
	a = m.M
	if ag == 0 {
		p = o
		q = g
		r = d
		s = z
		t = aK
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < df {
		goto ak
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dg
	if dg != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ak:
	dh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dh {
		goto al
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = di
	if di != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
al:
	dj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dj {
		goto am
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dk
	if dk != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
am:
	dl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dl {
		goto an
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dm
	if dm != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ag
	gg = m.G25
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	ah = Fn400(m, gh, b+92, -2147483647)
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dn {
		goto ao
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = do
	if do != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ao:
	dp = 4016
	if ah == 0 {
		c = dp
		goto a
	}
	dq = 0
	Fn402(m, ah, dq, dq)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dr {
		c = dp
		goto a
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ds
	dt = 4016
	if ds == 0 {
		ak = ah
		al = dt
		goto d
	}
	c = dt
	goto a
aQ:
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dv
	dw = 4013
	if dv != 0 {
		R = P
		S = Q
		T = l
		U = dw
		goto f
	}
	dB = P
	dC = Q
	dD = k
	dE = l
	dF = dw
	goto P
aP:
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dz
	dA = 4010
	if dz != 0 {
		R = D
		S = E
		T = F
		U = dA
		goto f
	}
	dB = D
	dC = E
	dD = i
	dE = F
	dF = dA
	goto P
}
func Fn8541(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bp, eg, b, bq, ad, br, aG, bs, aH, bt, aI, bu, eh, ei, aJ, bv int32
	var aK, bw, aL, bx, ae, ej, ek, el, em, en, by, bz, aM, aN, eo, aO int32
	var aP, w, x, ep, eq, er, es, bA, et, eu, aQ, G, u, ev, aR, v int32
	var ew, bB, aS, bC, aT, bD, ex, y, l, n, ey, bE, ez, bF, eA, eB int32
	var f, bG, bH, eC, aU, eD, H, bI, bJ, eE, eF, eG, aV, I, eH, eI int32
	var c, bK, bL, bM, bN, bO, bP, bQ, bR, eJ, eK, bS, bT, af, bU, eL int32
	var bV, ag, bW, bX, J, eM, eN, eO, eP, bY, bZ, eQ, eR, eS, K, b0 int32
	var L, b1, aW, aX, b2, b3, g, b4, b5, aY, eT, aZ, z, N, b6, b7 int32
	var b8, eU, b9, ca, eV, eW, eX, eY, eZ, cb, cc, h, i, a0, cd, ce int32
	var cf, cg, ch, ci, e0, e1, e2, e3, cj, ck, a1, cl, cm, cn, co, O int32
	var cp, cq, ah, cr, cs, ai, ct, cu, r, a2, cv, A, cw, B, cx, o int32
	var d, cy, e4, a3, e5, P, cz, cA, e6, e7, e8, cB, e, e9, fa, fb int32
	var fc, cC, fd, cD, a4, cE, a5, a6, cF, cG, a7, cH, fe, Q, cI, a8 int32
	var a9, cJ, ff, cK, ba, C, fg, fh, fi, aj, bb, cL, bc, cM, fj, cN int32
	var bd, cO, fk, cP, R, be, fl, ak, cQ, cR, fm, fn, al, cS, cT, cU int32
	var cV, cW, cX, bf, cY, p, cZ, c0, fo, bg, fp, S, c1, c2, fq, fr int32
	var fs, c3, j, ft, c4, fu, c5, fv, fw, D, fx, fy, bh, bi, c6, c7 int32
	var c8, c9, T, E, da, db, U, dc, dd, de, df, dg, dh, V, di, dj int32
	var dk, k, W, am, dl, dm, dn, q, do, fz, dp, dq, dr, bj, ds, X int32
	var dt, bk, du, Y, Z, dv, dw, dx, dy, an, dz, dA, dB, dC, dD, dE int32
	var F, ao, ap, fA, fB, aq, dF, dG, dH, dI, dJ, dK, bl, ar, dL, as int32
	var dM, dN, dO, dP, dQ, dR, dS, at, bm, aa, au, dT, dU, av, dV, dW int32
	var aw, dX, dY, dZ, fC, ax, ay, bn, bo, d0, s, t, d1, d2, az, d3 int32
	var d4, aA, d5, d6, aB, d7, d8, ab, aC, fD, fE, fF, aD, d9, ea, aE int32
	var eb, ec, aF, ed, ee, ef, ac int32
	var fG, fH int64
	_, _, _, _, _, _, _ = el, eP, eS, eX, fn, fB, fF
	bp = 0
	eg = m.G0
	b = eg - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	bq = m.G1
	fG = *(*int64)(unsafe.Add(a, uint32(bq)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(bq)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fH
	if l3 == bp {
		goto U
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto h
	}
	if ad == 0 {
		goto U
	}
	br = l1 + l2<<2
	switch l2 {
	case 0:
		goto az
	case 1:
		goto V
	case 2:
		goto W
	case 3:
		goto aA
	default:
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ae + 56129
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae + 30796
	ej = m.G10
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_Format(m, ek, ae+124823, b+48)
	a = m.M
i:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aE == 0 {
		goto n
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eb {
		goto n
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ec
	if ec != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
n:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aF == 0 {
		goto o
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ed {
		goto o
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ee
	if ee != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
o:
	ef = m.G1
	Fn8439(m, ef+56062, 47, ef+2142)
	a = m.M
	ac = 0
j:
	m.G0 = b + 176
	return ac
h:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aD == 0 {
		goto i
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < d9 {
		goto i
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ea
	if ea != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aC + 56129
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aC + 30796
	fD = m.G10
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = m.Env.PyErr_Format(m, fE, aC+124823, b+80)
	a = m.M
	goto h
aC:
	ab = x + 2
	goto d
aD:
	ab = x + 3
	goto d
aE:
	ab = l2 + aN
	goto d
k:
	et = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eu = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = G
	u = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(u)+92))
	aR = ev
aF:
	v = *(*int32)(unsafe.Add(a, uint32(aR)))
	if v == 0 {
		goto aG
	}
	ew = m.G5
	if v != ew {
		goto aH
	}
aG:
	bB = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if bB != 0 {
		aR = bB
		goto aF
	}
	aS = 0
	y = aS
	l = aS
	n = aS
aI:
	ey = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[55])))
	ez = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(ez)+72))
	if bF == 0 {
		goto aJ
	}
	eA = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, aQ, bE)
	a = m.M
	f = eA
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = f
	if f == 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bG {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bG + 1
aL:
	bH = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[56])))
	aU = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[57])))
	eD = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, eC, aU, eD)
	a = m.M
	if H == 0 {
		goto aM
	}
	bI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bI {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bI + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = H
	I = H
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = I
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = f
	c = m.Env.PyObject_VectorcallMethod(m, eI, b+128, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	bK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bK {
		goto X
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bL
	if bL != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
X:
	bM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bM {
		goto Y
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bN
	if bN != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	bO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bO {
		goto Z
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bP
	if bP != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Z:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bQ
	if c == bQ {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eJ = m.G21
	if bR == eJ {
		goto aP
	}
	eK = m.G20
	if bR != eK {
		goto aQ
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bS != 2 {
		J = bS
		goto aa
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bU {
		bV = bT
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bU + 1
	eL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bV = eL
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bW {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bW + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ag
	aW = ag
	aX = af
ab:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b2 {
		goto ac
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b3
	if b3 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	h = aW
	i = aX
p:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a0
	if l == a0 {
		goto q
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cd {
		goto q
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ce
	if ce != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	if y == 0 {
		goto r
	}
	cf = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cf {
		goto r
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cg
	if cg != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	if n == 0 {
		goto s
	}
	ch = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ch {
		goto s
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ci
	if ci != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	e0 = m.G31
	if h == e0 {
		goto ad
	}
	e1 = m.G30
	if h == e1 {
		goto ad
	}
	e2 = m.G5
	if h != e2 {
		goto aT
	}
ad:
	e3 = m.G31
	ck = base.B2i32(h == e3)
aU:
	if ck == 0 {
		goto aV
	}
	a1 = 0
	Fn8472(m, i, a1, a1, a1)
	a = m.M
	at = h
	bm = 58
	aa = i
ae:
	au = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if au == 0 {
		goto t
	}
	dT = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dT {
		goto t
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dU
	if dU != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
t:
	av = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if av == 0 {
		goto u
	}
	dV = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dV {
		goto u
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dW
	if dW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
u:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aw == 0 {
		goto v
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dX {
		goto v
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dY
	if dY != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
v:
	dZ = m.G1
	Fn8439(m, dZ+56062, bm, dZ+2142)
	a = m.M
	if aa != 0 {
		goto aW
	}
	s = 0
	t = at
l:
	if t == 0 {
		goto w
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d1 {
		goto w
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d2
	if d2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	az = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if az == 0 {
		goto x
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < d3 {
		goto x
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = d4
	if d4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
x:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aA == 0 {
		goto y
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < d5 {
		goto y
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = d6
	if d6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
y:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aB == 0 {
		ac = s
		goto j
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d7 {
		ac = s
		goto j
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = d8
	if d8 != 0 {
		ac = s
		goto j
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	ac = s
	goto j
af:
	by = 3
	bz = l2 & by
	if bz == by {
		aP = l2
		goto aX
	}
	aM = b + 112 + l2<<2
	aN = 0
aY:
	eo = *(*int32)(unsafe.Add(a, uint32(aM)))
	if eo == 0 {
		goto aE
	}
	aO = aN + 1
	if bz^aO != 3 {
		aM = aM + 4
		aN = aO
		goto aY
	}
	aP = l2 + aO
aX:
	if uint32(l2) < 3 {
		goto k
	}
	w = b + 112 + aP<<2
	x = aP
aZ:
	ep = *(*int32)(unsafe.Add(a, uint32(w)))
	if ep == 0 {
		ab = x
		goto d
	}
	eq = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if eq != 0 {
		goto a0
	}
	ab = x + 1
	goto d
az:
	em = m.G1
	en = Fn8529(m, l3, br, b+128, b+112, l2, ad, em+56129)
	a = m.M
	if en < 0 {
		goto h
	}
	goto af
U:
	if l2 != 3 {
		goto aB
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bv {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bv + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bw {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bw + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bx {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bx + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aL
	goto k
V:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bu {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bu + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aI
	eh = m.G1
	ei = Fn8529(m, l3, br, b+128, b+112, l2, ad, eh+56129)
	a = m.M
	if ei < 0 {
		goto h
	}
	if 2 < uint32(l2) {
		goto k
	}
	goto af
W:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bt {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bt + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aH
	goto V
aA:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bs {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bs + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aG
	goto W
a0:
	er = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if er == 0 {
		goto aC
	}
	es = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if es == 0 {
		goto aD
	}
	bA = x + 4
	if bA != 3 {
		w = w + 16
		x = bA
		goto aZ
	}
	goto k
aH:
	bC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bC {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bC + 1
a7:
	aT = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bD {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bD + 1
a8:
	ex = m.Env.PyException_GetTraceback(m, v)
	a = m.M
	y = v
	l = aT
	n = ex
	goto aI
aJ:
	eB = m.Env.PyObject_GetAttr(m, aQ, bE)
	a = m.M
	f = eB
	goto aK
ag:
	if 1073741823 < bn {
		s = ax
		t = ay
		goto l
	}
	d0 = bn + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = d0
	if d0 != 0 {
		s = ax
		t = ay
		goto l
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	s = ax
	t = ay
	goto l
a:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ai == 0 {
		goto z
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ct {
		goto z
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cu
	if cu != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
z:
	r = *(*int32)(unsafe.Add(a, uint32(u)+88))
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = r
	if r != 0 {
		goto a9
	}
	cv = 0
	o = cv
	d = cv
A:
	cy = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[56])))
	a3 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[59])))
	e5 = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, e4, a3, e5)
	a = m.M
	if P == 0 {
		goto ba
	}
	cz = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cz {
		e = P
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cz + 1
	e = P
ah:
	if d == e {
		ak = 1
		goto B
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+84))
	if -1 < fa {
		goto C
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if fb&64 == 0 {
		goto C
	}
	fc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(fc)+84))
	if -1 < cC {
		goto ai
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if fd&64 == 0 {
		goto ai
	}
	cD = 1
	if d == e {
		Q = cD
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if a4 == 0 {
		goto bb
	}
	cE = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	if 1 <= cE {
		goto bc
	}
	cI = 0
bd:
	ak = cI
B:
	cQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cQ {
		goto aj
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cR
	if cR != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aj:
	if r == 0 {
		goto ak
	}
	fm = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if fm == o {
		goto ak
	}
	fn = m.Env.PyException_SetTraceback(m, r, o)
	a = m.M
ak:
	al = *(*int32)(unsafe.Add(a, uint32(u)+88))
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = r
	if al == 0 {
		goto D
	}
	cS = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cS {
		goto D
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cT
	if cT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
D:
	if d == 0 {
		goto E
	}
	cU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cU {
		goto E
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cV
	if cV != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	if o == 0 {
		goto F
	}
	cW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cW {
		goto F
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cX
	if cX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bf
	if ak != 0 {
		goto be
	}
	ar = 53
G:
	dL = *(*int32)(unsafe.Add(a, uint32(u)+92))
	as = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = y
	if as == 0 {
		goto H
	}
	dM = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dM {
		goto H
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dN
	if dN != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
H:
	if l == 0 {
		goto I
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dO {
		goto I
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dP
	if dP != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
I:
	dQ = 0
	if n == dQ {
		goto J
	}
	dR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dR {
		goto J
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dS
	if dS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	at = 0
	bm = ar
	aa = dQ
	goto ae
b:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if ah == 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cr {
		goto a
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cs
	if cs != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	cp = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cp {
		goto b
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cq
	if cq != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto b
aM:
	bJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bJ == 0 {
		goto al
	}
	eE = m.G11
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = m.Env.PyErr_GivenExceptionMatches(m, bJ, eF)
	a = m.M
	if eG != 0 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	O = f
	goto K
al:
	aV = Fn8441(m, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aV
	if aV == 0 {
		O = f
		goto K
	}
	I = aV
	goto aO
bf:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto al
m:
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cn {
		goto am
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = co
	if co != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	goto b
aQ:
	g = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if g == 0 {
		goto m
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b4 {
		goto an
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b5
	if b5 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
an:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aY
	eT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(eT)+112))
	z = m.T0[aZ].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = z
	if z == aY {
		b6 = aY
		goto bg
	}
	N = m.T0[aZ].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = N
	if N != 0 {
		goto bh
	}
	b6 = 1
bg:
	b7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b7 {
		goto ao
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b8
	if b8 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ao:
	eU = Fn8542(m)
	a = m.M
	if eU != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b6
	b9 = m.G1
	if z != 0 {
		goto bi
	}
	ca = 30796
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b9 + ca
	eV = m.G25
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = m.Env.PyErr_Format(m, eW, b9+60307, b+32)
	a = m.M
	goto b
bk:
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = K
	b0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = b0 + 1
bl:
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = L
	b1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b1 {
		aW = L
		aX = K
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = b1 + 1
	aW = L
	aX = K
	goto ab
aa:
	if J < 3 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	eM = m.G1
	eN = m.G25
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = m.Env.PyErr_Format(m, eO, eM+124907, b)
	a = m.M
	goto m
aP:
	bX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bX == 2 {
		goto bk
	}
	J = bX
	goto aa
bm:
	if J < 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	bY = m.G1
	if J != 0 {
		goto bn
	}
	bZ = 30796
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bY + bZ
	eQ = m.G25
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = m.Env.PyErr_Format(m, eR, bY+60307, b+16)
	a = m.M
	goto m
bn:
	bZ = 125401
	goto bo
bh:
	eY = m.T0[aZ].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	eZ = Fn8543(m, eY)
	a = m.M
	if eZ < 0 {
		O = g
		goto K
	}
	cb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cb {
		h = N
		i = z
		goto p
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cc
	if cc != 0 {
		h = N
		i = z
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = N
	i = z
	goto p
bi:
	ca = 125401
	goto bj
aT:
	cj = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= cj {
		ck = cj
		goto aU
	}
	at = h
	bm = 57
	aa = i
	goto ae
aV:
	cl = *(*int32)(unsafe.Add(a, uint32(i)))
	if !(cl <= 1073741823) {
		s = i
		t = h
		goto l
	}
	cm = cl + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = cm
	ax = i
	ay = h
	bn = cm
	bo = i
	goto ag
a9:
	A = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = A
	cw = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cw {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cw + 1
bp:
	B = *(*int32)(unsafe.Add(a, uint32(r)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = B
	if B == 0 {
		o = 0
		d = A
		goto A
	}
	cx = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cx {
		o = B
		d = A
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cx + 1
	o = B
	d = A
	goto A
ba:
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA == 0 {
		goto ap
	}
	e6 = m.G11
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = m.Env.PyErr_GivenExceptionMatches(m, cA, e7)
	a = m.M
	if e8 != 0 {
		goto bq
	}
	ar = 54
	goto G
ap:
	cB = Fn8441(m, a3)
	a = m.M
	if cB != 0 {
		e = cB
		goto ah
	}
	ar = 54
	goto G
bq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ap
C:
	fl = m.Env.PyErr_GivenExceptionMatches(m, d, e)
	a = m.M
	ak = fl
	goto B
ai:
	if cC&67108864 == 0 {
		goto C
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= a8 {
		goto br
	}
	be = 0
aq:
	ak = be
	goto B
e:
	cI = Q
	goto bd
bb:
	a7 = d
bs:
	if a7 == 0 {
		goto bt
	}
	cH = *(*int32)(unsafe.Add(a, uint32(a7)+128))
	if cH != e {
		a7 = cH
		goto bs
	}
	Q = cD
	goto e
bc:
	a5 = a4 + 16
	a6 = cE + -1
bu:
	cF = *(*int32)(unsafe.Add(a, uint32(a5)))
	cG = base.B2i32(cF == e)
	if cF == e {
		Q = cG
		goto e
	}
	if a6 != 0 {
		a5 = a5 + 4
		a6 = a6 + -1
		goto bu
	}
	Q = cG
	goto e
bt:
	fe = m.G14
	Q = base.B2i32(e == fe)
	goto e
br:
	a9 = e + 16
	cJ = a8
bv:
	ff = *(*int32)(unsafe.Add(a, uint32(a9)))
	if d == ff {
		goto bw
	}
	cK = cJ + -1
	if cK != 0 {
		a9 = a9 + 4
		cJ = cK
		goto bv
	}
	ba = 0
bx:
	C = *(*int32)(unsafe.Add(a, uint32(e+16+ba<<2)))
	fg = *(*int32)(unsafe.Add(a, uint32(C)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+84))
	if -1 < fh {
		goto f
	}
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(C)+87)))
	if fi&64 == 0 {
		goto f
	}
	aj = 1
	if d == C {
		R = aj
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if bb == 0 {
		goto by
	}
	cL = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	if cL < 1 {
		goto f
	}
	bc = bb + 16
	cM = cL
bz:
	fj = *(*int32)(unsafe.Add(a, uint32(bc)))
	if fj == C {
		R = aj
		goto g
	}
	cN = cM + -1
	if cN == 0 {
		goto f
	}
	bc = bc + 4
	cM = cN
	goto bz
bw:
	be = 1
	goto aq
g:
	be = R
	goto aq
bA:
	R = 0
	goto g
f:
	cP = ba + 1
	if cP != a8 {
		ba = cP
		goto bx
	}
	goto bA
by:
	bd = d
bB:
	if bd == 0 {
		goto bC
	}
	cO = *(*int32)(unsafe.Add(a, uint32(bd)+128))
	if cO != C {
		bd = cO
		goto bB
	}
	R = aj
	goto g
bC:
	fk = m.G14
	if C == fk {
		R = aj
		goto g
	}
	goto f
be:
	cY = m.G1
	Fn8439(m, cY+56062, 53, cY+2142)
	a = m.M
	Fn8532(m, u, b+168, b+164, b+172)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+164))
	cZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cZ {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cZ + 1
bD:
	c0 = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[56])))
	bg = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[60])))
	fp = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, fo, bg, fp)
	a = m.M
	if S == 0 {
		goto bE
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c1 {
		j = S
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = c1 + 1
	j = S
ar:
	ft = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[61])))
	fu = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(fu)+72))
	if c5 == 0 {
		goto bF
	}
	fv = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, p, c4)
	a = m.M
	D = fv
bG:
	if D == 0 {
		k = j
		goto c
	}
	fx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fy = m.G43
	if fx == fy {
		goto bH
	}
	T = j
	E = 0
	da = -2147483647
	db = b + 132
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = E
	U = Fn8437(m, T, db, da)
	a = m.M
	if E == 0 {
		goto L
	}
	dc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dc {
		goto L
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dd
	if dd != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
L:
	de = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < de {
		goto as
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = df
	if df != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
as:
	dg = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dg {
		goto at
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dh
	if dh != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
at:
	V = 0
	if U == V {
		k = V
		goto c
	}
	di = 0
	Fn8472(m, U, di, di, p)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dj {
		k = V
		goto c
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dk
	if dk != 0 {
		k = V
		goto c
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	k = V
c:
	W = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = am
	if k == am {
		goto M
	}
	dl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dl {
		goto M
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dm
	if dm != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	dn = *(*int32)(unsafe.Add(a, uint32(W)+92))
	q = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = 0
	*(*int32)(unsafe.Add(a, uint32(dn))) = do
	if q == do {
		goto bJ
	}
	fz = m.G5
	if q != fz {
		goto bK
	}
bJ:
	dp = 0
	if q == dp {
		goto N
	}
	dq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dq {
		goto N
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dr
	if dr != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
N:
	du = 0
	Y = du
	Z = du
	dv = dp
bL:
	Fn8532(m, W, b+160, b+156, b+152)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dw {
		goto au
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dx
	if dx != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
au:
	dy = *(*int32)(unsafe.Add(a, uint32(W)+92))
	an = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dv
	if an == 0 {
		goto O
	}
	dz = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dz {
		goto O
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dA
	if dA != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
O:
	if Z == 0 {
		goto P
	}
	dB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dB {
		goto P
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dC
	if dC != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
P:
	if Y == 0 {
		goto Q
	}
	dD = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dD {
		goto Q
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dE
	if dE != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
Q:
	F = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+160))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ap == 0 {
		goto av
	}
	fA = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	if fA == F {
		goto av
	}
	fB = m.Env.PyException_SetTraceback(m, ap, F)
	a = m.M
av:
	aq = *(*int32)(unsafe.Add(a, uint32(W)+88))
	*(*int32)(unsafe.Add(a, uint32(W)+88)) = ap
	if aq == 0 {
		goto R
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dF {
		goto R
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dG
	if dG != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
R:
	if ao == 0 {
		goto S
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dH {
		goto S
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dI
	if dI != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
S:
	if F == 0 {
		goto T
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dJ {
		goto T
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dK
	if dK != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
T:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bl
	ar = 55
	goto G
bE:
	c2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c2 == 0 {
		goto aw
	}
	fq = m.G11
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = m.Env.PyErr_GivenExceptionMatches(m, c2, fr)
	a = m.M
	if fs != 0 {
		goto bM
	}
	k = 0
	goto c
aw:
	c3 = Fn8441(m, bg)
	a = m.M
	if c3 != 0 {
		j = c3
		goto ar
	}
	k = 0
	goto c
bM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aw
bF:
	fw = m.Env.PyObject_GetAttr(m, p, c4)
	a = m.M
	D = fw
	goto bG
bH:
	bh = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(j)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < c6 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = c6 + 1
bN:
	c7 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < c7 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = c7 + 1
bO:
	c8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c8 {
		goto ax
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c9
	if c9 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ax:
	T = bh
	E = bi
	da = 2
	db = b + 128
	goto bI
bK:
	bj = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ds {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = ds + 1
bP:
	X = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if X != 0 {
		goto bQ
	}
	bk = 0
ay:
	Y = bk
	Z = bj
	dv = q
	goto bL
bQ:
	dt = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dt {
		bk = X
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = dt + 1
	bk = X
	goto ay
aW:
	fC = *(*int32)(unsafe.Add(a, uint32(aa)))
	ax = 0
	ay = at
	bn = fC
	bo = aa
	goto ag
}
func Fn11307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bu, eH, b, eI, aH, aI, bv, eJ, eK, E, ag, eL, eM, eN, ah, bw int32
	var c, y, eO, bx, eP, by, eQ, ai, eR, eS, eT, bz, bA, eU, t, eV int32
	var eW, eX, eY, bB, bC, bD, bE, bF, bG, bH, bI, z, eZ, aJ, F, e0 int32
	var bJ, aK, bK, aL, bL, e1, G, i, j, e2, bM, e3, bN, e4, e5, e int32
	var bO, e6, bP, e7, bQ, e8, e9, H, fa, fb, d, bR, bS, bT, bU, bV int32
	var bW, bX, bY, bZ, b0, b1, b2, b3, b4, fc, fd, fe, ff, b5, aM, b6 int32
	var b7, b8, b9, aN, aj, ca, cb, cc, R, fg, f, fh, I, fi, u, fj int32
	var fk, fl, S, aO, aP, cd, ce, aQ, aR, cf, aS, fm, aT, cg, fn, ch int32
	var aU, ci, aV, aW, cj, ck, aX, cl, fo, o, ak, fp, fq, fr, fs, al int32
	var cm, J, cn, co, cp, ft, cq, fu, fv, g, fw, K, fx, v, fy, fz int32
	var fA, T, aY, aZ, cr, cs, a0, a1, ct, a2, fB, a3, cu, fC, cv, a4 int32
	var cw, a5, a6, cx, cy, a7, cz, fD, p, am, fE, fF, cA, cB, cC, Q int32
	var an, ao, fG, fH, ap, cD, cE, cF, cG, aq, ar, as, at, cH, cI, fI int32
	var fJ, fK, cJ, q, cK, cL, cM, fL, fM, au, cN, cO, cP, cQ, fN, cR int32
	var fO, a8, cS, cT, cU, cV, a9, cW, cX, cY, cZ, c0, av, c1, c2, c3 int32
	var c4, fP, c5, fQ, c6, fR, fS, aw, c7, c8, fT, fU, fV, fW, fX, fY int32
	var ba, U, V, W, X, bb, Y, c9, ax, da, db, dc, dd, bc, de, df int32
	var bd, dg, dh, di, fZ, f0, Z, dj, dk, dl, dm, dn, do, dp, L, f1 int32
	var be, N, f2, dq, bf, dr, bg, ds, f3, O, A, B, f4, dt, f5, du int32
	var f6, f7, w, dv, f8, f9, ay, dw, bh, dx, dy, dz, dA, dB, dC, dD int32
	var dE, dF, dG, dH, dI, dJ, aa, dK, ga, h, gb, P, gc, x, gd, ge int32
	var gf, ab, bi, bj, dL, dM, bk, bl, dN, bm, gg, bn, dO, gh, dP, bo int32
	var dQ, bp, bq, dR, dS, br, dT, gi, r, az, gj, gk, dU, dV, dW, dX int32
	var dY, gl, gm, gn, gp, gq, gr, gs, dZ, s, d0, d1, d2, gt, gu, aA int32
	var d3, d4, d5, d6, d7, d8, gv, d9, ea, eb, gw, aB, ec, ed, gx, gy int32
	var gz, gA, gB, gC, bs, ee, ef, eg, eh, bt, ac, ei, aC, ej, ek, el int32
	var em, en, eo, ep, eq, er, k, l, aD, es, et, ad, ae, aE, eu, ev int32
	var aF, ew, ex, ey, ez, eA, eB, C, D, eC, eD, n, aG, eE, eF, eG int32
	var af int32
	var gD int64
	_, _, _ = eN, eT, fH
	bu = 0
	eH = m.G0
	b = eH - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bu
	eI = m.G1
	gD = *(*int64)(unsafe.Add(a, uint32(eI)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gD
	if l3 == bu {
		goto M
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aH < 0 {
		goto f
	}
	if aH == 0 {
		goto M
	}
	switch l2 {
	case 0:
		goto N
	case 1:
		goto ar
	default:
	}
as:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ai + 88531
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai + 125401
	eR = m.G10
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = m.Env.PyErr_Format(m, eS, ai+124823, b)
	a = m.M
f:
	eG = m.G1
	Fn11032(m, eG+88482, 1014, eG+933)
	a = m.M
	af = 0
j:
	m.G0 = b + 112
	return af
O:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
	if t != 0 {
		goto at
	}
	ad = 1015
	ae = 0
k:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aE == 0 {
		goto n
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eu {
		goto n
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ev
	if ev != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
n:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aF == 0 {
		goto o
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ew {
		goto o
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ex
	if ex != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
o:
	ey = m.G1
	Fn11032(m, ey+88482, ad, ey+933)
	a = m.M
	C = 0
	D = ae
l:
	if D == 0 {
		n = C
		goto e
	}
	eC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eC {
		n = C
		goto e
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eD
	if eD != 0 {
		n = C
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	n = C
e:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aG == 0 {
		af = n
		goto j
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eE {
		af = n
		goto j
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eF
	if eF != 0 {
		af = n
		goto j
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	af = n
	goto j
au:
	eU = m.Env.PyObject_GetAttr(m, c, bx)
	a = m.M
	t = eU
	goto O
av:
	if E == 0 {
		goto f
	}
	bz = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bz {
		goto f
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bA
	if bA != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto f
p:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	eO = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[63])))
	eP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = *(*int32)(unsafe.Add(a, uint32(eP)+72))
	if by == y {
		goto au
	}
	eQ = m.T0[by].(func(*base.Module, int32, int32) int32)(m, c, bx)
	a = m.M
	t = eQ
	goto O
M:
	if l2 != 1 {
		goto as
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	bw = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bw {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bw + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	c = ah
	goto p
N:
	eJ = m.G1
	eK = Fn11199(m, l3, l1+l2<<2, b+64, b+60, l2, aH, eJ+88531)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if eK < 0 {
		goto av
	}
	if l2 != 0 {
		c = E
		goto p
	}
	if E != 0 {
		c = E
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag + 88531
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag + 125401
	eL = m.G10
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_Format(m, eM, ag+124823, b+32)
	a = m.M
	goto f
ar:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bv {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bv + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI
	goto N
g:
	ez = m.G5
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < eA {
		C = ez
		D = d
		goto l
	}
	eB = m.G5
	*(*int32)(unsafe.Add(a, uint32(eB))) = eA + 1
	C = eB
	D = d
	goto l
at:
	eV = m.G31
	if t == eV {
		goto P
	}
	eW = m.G30
	if t == eW {
		goto P
	}
	eX = m.G5
	if t != eX {
		goto ay
	}
P:
	eY = m.G31
	bD = base.B2i32(t == eY)
az:
	bE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bE {
		goto Q
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bF
	if bF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Q:
	if bD == 0 {
		goto aA
	}
	bG = m.G5
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < bH {
		n = bG
		goto e
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(bI))) = bH + 1
	n = bI
	goto e
d:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aD == 0 {
		ad = k
		ae = l
		goto k
	}
	es = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < es {
		ad = k
		ae = l
		goto k
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = et
	if et != 0 {
		ad = k
		ae = l
		goto k
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	ad = k
	ae = l
	goto k
ay:
	bB = 0
	bC = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if bB <= bC {
		bD = bC
		goto az
	}
	k = 1015
	l = bB
	goto d
aA:
	z = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, uint32(z)+92))
	aJ = eZ
aB:
	F = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if F == 0 {
		goto aC
	}
	e0 = m.G5
	if F != e0 {
		goto aD
	}
aC:
	bJ = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if bJ != 0 {
		aJ = bJ
		goto aB
	}
	aK = 0
	G = aK
	i = aK
	j = aK
aE:
	e2 = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[64])))
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(e3)+72))
	if bN == 0 {
		goto aF
	}
	e4 = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, c, bM)
	a = m.M
	e = e4
aG:
	if e == 0 {
		goto R
	}
	bO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bO {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bO + 1
aH:
	e6 = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[65])))
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(e7)+72))
	if bQ == 0 {
		goto aI
	}
	e8 = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, c, bP)
	a = m.M
	H = e8
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	if H == 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	fa = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	d = m.Env.PyObject_VectorcallMethod(m, fb, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bR {
		goto S
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bS
	if bS != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
S:
	bT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bT {
		goto T
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bU
	if bU != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bV {
		goto U
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bW
	if bW != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
U:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bX
	if d == bX {
		goto R
	}
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bY
	if j == bY {
		goto q
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bZ {
		goto q
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b0
	if b0 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	if G == 0 {
		goto r
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b1 {
		goto r
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b2
	if b2 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
r:
	if i == 0 {
		goto s
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b3 {
		goto s
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b4
	if b4 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	fc = m.G31
	if d == fc {
		goto V
	}
	fd = m.G30
	if d == fd {
		goto V
	}
	fe = m.G5
	if d != fe {
		goto aL
	}
V:
	ff = m.G31
	dg = base.B2i32(d == ff)
aM:
	if dg != 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	dh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dh {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dh + 1
aO:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = di
	fZ = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	Z = m.Env.PyObject_VectorcallMethod(m, f0, b+64, int32(-2147483647), di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z
	dj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dj {
		goto W
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dk
	if dk != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if Z != 0 {
		goto aP
	}
	k = 1028
	l = d
	goto d
aD:
	bK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bK {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bK + 1
aQ:
	aL = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bL {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bL + 1
aR:
	e1 = m.Env.PyException_GetTraceback(m, F)
	a = m.M
	G = F
	i = e1
	j = aL
	goto aE
aF:
	e5 = m.Env.PyObject_GetAttr(m, c, bM)
	a = m.M
	e = e5
	goto aG
X:
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
	k = ep
	l = eq
	goto d
h:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aN
	aj = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aj == aN {
		goto t
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ca {
		goto t
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cb
	if cb != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
t:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cc
	R = *(*int32)(unsafe.Add(a, uint32(z)+88))
	if R == cc {
		f = aN
		goto aS
	}
	fg = *(*int32)(unsafe.Add(a, uint32(R)+4))
	f = fg
aS:
	fh = m.G80
	I = *(*int32)(unsafe.Add(a, uint32(fh)))
	fi = m.G79
	if f == I {
		J = R
		goto u
	}
	u = *(*int32)(unsafe.Add(a, uint32(fi)))
	if f == u {
		J = R
		goto u
	}
	fj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+84))
	if -1 < fk {
		goto Y
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if fl&64 == 0 {
		goto Y
	}
	if I == 0 {
		goto aT
	}
	S = 1
	if f == I {
		o = S
		goto a
	}
	if f == u {
		o = S
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if aO != 0 {
		goto aU
	}
	aP = f
aV:
	if aP == 0 {
		goto aW
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aP)+128))
	if cd != I {
		aP = cd
		goto aV
	}
	o = S
a:
	ak = o
v:
	al = R
	cm = ak
aX:
	if cm == 0 {
		goto aY
	}
	J = al
u:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(z)+88)) = cn
	if J == cn {
		goto w
	}
	co = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < co {
		goto w
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cp
	if cp != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
w:
	ft = m.G5
	cq = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < cq {
		goto m
	}
	fu = m.G5
	*(*int32)(unsafe.Add(a, uint32(fu))) = cq + 1
m:
	c0 = *(*int32)(unsafe.Add(a, uint32(z)+92))
	av = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = G
	if av == 0 {
		goto x
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < c1 {
		goto x
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = c2
	if c2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
x:
	if j == 0 {
		goto y
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c3 {
		goto y
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c4
	if c4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	fP = m.G5
	if i == 0 {
		n = fP
		goto e
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(i)))
	fQ = m.G5
	if 1073741823 < c5 {
		n = fQ
		goto e
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c6
	fR = m.G5
	if c6 != 0 {
		n = fR
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	fS = m.G5
	n = fS
	goto e
R:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto h
aI:
	e9 = m.Env.PyObject_GetAttr(m, c, bP)
	a = m.M
	H = e9
	goto aJ
aL:
	b9 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= b9 {
		dg = b9
		goto aM
	}
	k = 1027
	l = d
	goto d
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b5 {
		goto h
	}
	aM = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		b7 = aM
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b6 {
		goto h
	}
	b7 = b6
aZ:
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b8
	if b8 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto h
Z:
	c9 = *(*int32)(unsafe.Add(a, uint32(z)+92))
	ax = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = G
	if ax == 0 {
		goto z
	}
	da = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < da {
		goto z
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = db
	if db != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
z:
	if j == 0 {
		goto A
	}
	dc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dc {
		goto A
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dd
	if dd != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	bc = 0
	if i == bc {
		k = Y
		l = bc
		goto d
	}
	de = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < de {
		k = Y
		l = bc
		goto d
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = df
	bd = 0
	if df == bd {
		ep = Y
		eq = bd
		er = i
		goto X
	}
	k = Y
	l = bd
	goto d
i:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(W))) = bb
	*(*int32)(unsafe.Add(a, uint32(X))) = bb
	*(*int32)(unsafe.Add(a, uint32(V))) = bb
	Y = U
	goto Z
a0:
	aw = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	Fn11228(m, aw, b+84, b+80, b+76)
	a = m.M
	Fn11033(m, aw, b+96, b+92, b+88)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c7 {
		goto aa
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c8
	if c8 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aa:
	fT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	fU = *(*int32)(unsafe.Add(a, uint32(b)+80))
	fV = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn11034(m, aw, fT, fU, fV)
	a = m.M
	fW = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fX = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fY = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn11078(m, aw, fW, fX, fY)
	a = m.M
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ba
	U = 1024
	V = b + 76
	W = b + 80
	X = b + 84
	goto i
aY:
	if al != 0 {
		goto a1
	}
	g = 0
a2:
	fw = m.G75
	K = *(*int32)(unsafe.Add(a, uint32(fw)))
	fx = m.G76
	if g == K {
		goto B
	}
	v = *(*int32)(unsafe.Add(a, uint32(fx)))
	if g == v {
		goto B
	}
	fy = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+84))
	if -1 < fz {
		goto ab
	}
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if fA&64 == 0 {
		goto ab
	}
	if K == 0 {
		goto a3
	}
	T = 1
	if g == K {
		p = T
		goto b
	}
	if g == v {
		p = T
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if aY != 0 {
		goto a4
	}
	aZ = g
a5:
	if aZ == 0 {
		goto a6
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aZ)+128))
	if cr != K {
		aZ = cr
		goto a5
	}
	p = T
b:
	am = p
C:
	cA = am
a7:
	if cA == 0 {
		goto a8
	}
B:
	cB = m.G1
	Fn11032(m, cB+88482, 1018, cB+933)
	a = m.M
	Fn11033(m, z, b+108, b+104, b+100)
	a = m.M
	cC = m.Env.PyThreadState_Get(m)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	an = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ao == 0 {
		goto ac
	}
	fG = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	if fG == Q {
		goto ac
	}
	fH = m.Env.PyException_SetTraceback(m, ao, Q)
	a = m.M
ac:
	ap = *(*int32)(unsafe.Add(a, uint32(cC)+88))
	*(*int32)(unsafe.Add(a, uint32(cC)+88)) = ao
	if ap == 0 {
		goto D
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cD {
		goto D
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cE
	if cE != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
D:
	if an == 0 {
		goto E
	}
	cF = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cF {
		goto E
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cG
	if cG != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
E:
	aq = 1022
	ar = b + 100
	as = b + 104
	at = b + 108
	if Q == 0 {
		U = aq
		V = ar
		W = as
		X = at
		goto i
	}
	cH = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cH {
		U = aq
		V = ar
		W = as
		X = at
		goto i
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cI
	if cI != 0 {
		U = aq
		V = ar
		W = as
		X = at
		goto i
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	U = aq
	V = ar
	W = as
	X = at
	goto i
Y:
	fp = m.Env.PyErr_GivenExceptionMatches(m, f, I)
	a = m.M
	if fp == 0 {
		goto a9
	}
	fq = *(*int32)(unsafe.Add(a, uint32(z)+88))
	J = fq
	goto u
aT:
	ch = 1
	if f == u {
		o = ch
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if aU == 0 {
		goto ba
	}
	ci = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if 1 <= ci {
		goto bb
	}
	ak = 0
	goto v
aW:
	fm = m.G14
	if I == fm {
		o = S
		goto a
	}
	aT = f
bc:
	if aT == 0 {
		goto bd
	}
	cg = *(*int32)(unsafe.Add(a, uint32(aT)+128))
	if cg != u {
		aT = cg
		goto bc
	}
	o = S
	goto a
aU:
	ce = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	if !(1 <= ce) {
		ak = 0
		goto v
	}
	aQ = aO + 16
	aR = ce + -1
be:
	cf = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = base.B2i32(cf == I) | base.B2i32(cf == u)
	if aS != 0 {
		o = aS
		goto a
	}
	if aR != 0 {
		aQ = aQ + 4
		aR = aR + -1
		goto be
	}
	o = aS
	goto a
bd:
	fn = m.G14
	ak = base.B2i32(u == fn)
	goto v
ba:
	aX = f
bf:
	if aX == 0 {
		goto bg
	}
	cl = *(*int32)(unsafe.Add(a, uint32(aX)+128))
	if cl != u {
		aX = cl
		goto bf
	}
	o = ch
	goto a
bb:
	aV = aU + 16
	aW = ci + -1
bh:
	cj = *(*int32)(unsafe.Add(a, uint32(aV)))
	ck = base.B2i32(cj == u)
	if cj == u {
		o = ck
		goto a
	}
	if aW != 0 {
		aV = aV + 4
		aW = aW + -1
		goto bh
	}
	o = ck
	goto a
bg:
	fo = m.G14
	o = base.B2i32(u == fo)
	goto a
a9:
	fr = m.Env.PyErr_GivenExceptionMatches(m, f, u)
	a = m.M
	fs = *(*int32)(unsafe.Add(a, uint32(z)+88))
	al = fs
	cm = fr
	goto aX
a1:
	fv = *(*int32)(unsafe.Add(a, uint32(al)+4))
	g = fv
	goto a2
a8:
	fI = m.G70
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = Fn11031(m, z, fJ)
	a = m.M
	if fK != 0 {
		goto bi
	}
	Y = 1018
	goto Z
ab:
	fE = m.Env.PyErr_GivenExceptionMatches(m, g, K)
	a = m.M
	if fE != 0 {
		goto B
	}
	fF = m.Env.PyErr_GivenExceptionMatches(m, g, v)
	a = m.M
	cA = fF
	goto a7
a3:
	cv = 1
	if g == v {
		p = cv
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if a4 == 0 {
		goto bj
	}
	cw = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	if 1 <= cw {
		goto bk
	}
	am = 0
	goto C
a6:
	fB = m.G14
	if K == fB {
		p = T
		goto b
	}
	a3 = g
bl:
	if a3 == 0 {
		goto bm
	}
	cu = *(*int32)(unsafe.Add(a, uint32(a3)+128))
	if cu != v {
		a3 = cu
		goto bl
	}
	p = T
	goto b
a4:
	cs = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	if !(1 <= cs) {
		am = 0
		goto C
	}
	a0 = aY + 16
	a1 = cs + -1
bn:
	ct = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = base.B2i32(ct == K) | base.B2i32(ct == v)
	if a2 != 0 {
		p = a2
		goto b
	}
	if a1 != 0 {
		a0 = a0 + 4
		a1 = a1 + -1
		goto bn
	}
	p = a2
	goto b
bm:
	fC = m.G14
	am = base.B2i32(v == fC)
	goto C
bj:
	a7 = g
bo:
	if a7 == 0 {
		goto bp
	}
	cz = *(*int32)(unsafe.Add(a, uint32(a7)+128))
	if cz != v {
		a7 = cz
		goto bo
	}
	p = cv
	goto b
bk:
	a5 = a4 + 16
	a6 = cw + -1
bq:
	cx = *(*int32)(unsafe.Add(a, uint32(a5)))
	cy = base.B2i32(cx == v)
	if cx == v {
		p = cy
		goto b
	}
	if a6 != 0 {
		a5 = a5 + 4
		a6 = a6 + -1
		goto bq
	}
	p = cy
	goto b
bp:
	fD = m.G14
	p = base.B2i32(v == fD)
	goto b
bi:
	cJ = m.G1
	Fn11032(m, cJ+88482, 1018, cJ+933)
	a = m.M
	Fn11033(m, z, b+100, b+104, b+108)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cK {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = cK + 1
br:
	cL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cL {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cL + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	cM = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	au = m.Env.PyObject_VectorcallMethod(m, fM, b+64, int32(-2147483645), int32(0))
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cN {
		goto ad
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cO
	if cO != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ad:
	if au == 0 {
		goto a0
	}
	cP = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cP {
		goto ae
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cQ
	if cQ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ae:
	fN = m.G5
	cR = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < cR {
		goto bt
	}
	fO = m.G5
	*(*int32)(unsafe.Add(a, uint32(fO))) = cR + 1
bt:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cS = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cS {
		goto af
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = cT
	if cT != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
af:
	cU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cU {
		goto ag
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cV
	if cV != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ag:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cW = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cW {
		goto ah
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = cX
	if cX != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
ah:
	cY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cY {
		goto m
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cZ
	if cZ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto m
aN:
	L = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	f1 = *(*int32)(unsafe.Add(a, uint32(L)+92))
	be = f1
bu:
	N = *(*int32)(unsafe.Add(a, uint32(be)))
	if N == 0 {
		goto bv
	}
	f2 = m.G5
	if N != f2 {
		goto bw
	}
bv:
	dq = *(*int32)(unsafe.Add(a, uint32(be)+4))
	if dq != 0 {
		be = dq
		goto bu
	}
	bf = 0
	O = bf
	A = bf
	B = bf
bx:
	f4 = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[70])))
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	du = *(*int32)(unsafe.Add(a, uint32(f5)+72))
	if du == 0 {
		goto by
	}
	f6 = m.T0[du].(func(*base.Module, int32, int32) int32)(m, c, dt)
	a = m.M
	w = f6
bz:
	if w == 0 {
		goto ai
	}
	dv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dv {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = dv + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	ay = m.Env.PyObject_VectorcallMethod(m, f9, b+64, int32(-2147483646), int32(0))
	a = m.M
	dw = *(*int32)(unsafe.Add(a, uint32(w)))
	if dw < 1073741824 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
F:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dA
	if ay == dA {
		goto ai
	}
	dB = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dB {
		goto aj
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dC
	if dC != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aj:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dD
	if A == dD {
		goto G
	}
	dE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dE {
		goto G
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dF
	if dF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
G:
	if O == 0 {
		goto H
	}
	dG = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dG {
		goto H
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dH
	if dH != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
H:
	if B == 0 {
		goto g
	}
	dI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dI {
		goto g
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dJ
	if dJ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto g
aP:
	dl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dl {
		goto ak
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dm
	if dm != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dn = m.G5
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < do {
		C = dn
		D = d
		goto l
	}
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(dp))) = do + 1
	C = dp
	D = d
	goto l
bw:
	dr = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dr {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = dr + 1
bC:
	bg = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ds {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = ds + 1
bD:
	f3 = m.Env.PyException_GetTraceback(m, N)
	a = m.M
	O = N
	A = bg
	B = f3
	goto bx
by:
	f7 = m.Env.PyObject_GetAttr(m, c, dt)
	a = m.M
	w = f7
	goto bz
ai:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aa
	dK = *(*int32)(unsafe.Add(a, uint32(L)+88))
	if dK == aa {
		h = aa
		goto bE
	}
	ga = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	h = ga
bE:
	gb = m.G75
	P = *(*int32)(unsafe.Add(a, uint32(gb)))
	gc = m.G76
	if h == P {
		goto I
	}
	x = *(*int32)(unsafe.Add(a, uint32(gc)))
	if h == x {
		goto I
	}
	gd = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+84))
	if -1 < ge {
		goto al
	}
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if gf&64 == 0 {
		goto al
	}
	if P == 0 {
		goto bF
	}
	ab = 1
	if h == P {
		r = ab
		goto c
	}
	if h == x {
		r = ab
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if bi != 0 {
		goto bG
	}
	bj = h
bH:
	if bj == 0 {
		goto bI
	}
	dL = *(*int32)(unsafe.Add(a, uint32(bj)+128))
	if dL != P {
		bj = dL
		goto bH
	}
	r = ab
c:
	az = r
J:
	dU = az
bJ:
	if dU == 0 {
		goto bK
	}
I:
	dV = m.G1
	Fn11032(m, dV+88482, 1032, dV+933)
	a = m.M
	dW = b + 108
	dX = b + 100
	dY = b + 104
	Fn11033(m, L, dW, dX, dY)
	a = m.M
	gl = m.Env.PyThreadState_Get(m)
	a = m.M
	gm = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gn = *(*int32)(unsafe.Add(a, uint32(b)+100))
	gp = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn11078(m, gl, gm, gn, gp)
	a = m.M
	ee = 1034
	ef = dY
	eg = dX
	eh = dW
bL:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(eg))) = bt
	*(*int32)(unsafe.Add(a, uint32(eh))) = bt
	*(*int32)(unsafe.Add(a, uint32(ef))) = bt
	ac = ee
bM:
	ei = *(*int32)(unsafe.Add(a, uint32(L)+92))
	aC = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = O
	if aC == 0 {
		goto K
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ej {
		goto K
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ek
	if ek != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
K:
	if A == 0 {
		goto L
	}
	el = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < el {
		goto L
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = em
	if em != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
L:
	if B == 0 {
		k = ac
		l = d
		goto d
	}
	en = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < en {
		k = ac
		l = d
		goto d
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eo
	if eo != 0 {
		k = ac
		l = d
		goto d
	}
	ep = ac
	eq = d
	er = B
	goto X
bB:
	bh = dw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bh
	if bh == 0 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dy = bh
bO:
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dz
	if dz != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto F
bN:
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dx = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dx {
		goto F
	}
	dy = dx
	goto bO
bK:
	gq = m.G70
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = Fn11031(m, L, gr)
	a = m.M
	if gs != 0 {
		goto bP
	}
	ac = 1032
	goto bM
al:
	gj = m.Env.PyErr_GivenExceptionMatches(m, h, P)
	a = m.M
	if gj != 0 {
		goto I
	}
	gk = m.Env.PyErr_GivenExceptionMatches(m, h, x)
	a = m.M
	dU = gk
	goto bJ
bF:
	dP = 1
	if h == x {
		r = dP
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if bo == 0 {
		goto bQ
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	if 1 <= dQ {
		goto bR
	}
	az = 0
	goto J
bI:
	gg = m.G14
	if P == gg {
		r = ab
		goto c
	}
	bn = h
bS:
	if bn == 0 {
		goto bT
	}
	dO = *(*int32)(unsafe.Add(a, uint32(bn)+128))
	if dO != x {
		bn = dO
		goto bS
	}
	r = ab
	goto c
bG:
	dM = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	if !(1 <= dM) {
		az = 0
		goto J
	}
	bk = bi + 16
	bl = dM + -1
bU:
	dN = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = base.B2i32(dN == P) | base.B2i32(dN == x)
	if bm != 0 {
		r = bm
		goto c
	}
	if bl != 0 {
		bk = bk + 4
		bl = bl + -1
		goto bU
	}
	r = bm
	goto c
bT:
	gh = m.G14
	az = base.B2i32(x == gh)
	goto J
bQ:
	br = h
bV:
	if br == 0 {
		goto bW
	}
	dT = *(*int32)(unsafe.Add(a, uint32(br)+128))
	if dT != x {
		br = dT
		goto bV
	}
	r = dP
	goto c
bR:
	bp = bo + 16
	bq = dQ + -1
bX:
	dR = *(*int32)(unsafe.Add(a, uint32(bp)))
	dS = base.B2i32(dR == x)
	if dR == x {
		r = dS
		goto c
	}
	if bq != 0 {
		bp = bp + 4
		bq = bq + -1
		goto bX
	}
	r = dS
	goto c
bW:
	gi = m.G14
	r = base.B2i32(x == gi)
	goto c
bP:
	dZ = m.G1
	Fn11032(m, dZ+88482, 1032, dZ+933)
	a = m.M
	Fn11033(m, L, b+104, b+100, b+108)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
	d0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d0 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = d0 + 1
bY:
	d1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d1 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d1 + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	d2 = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aA = m.Env.PyObject_VectorcallMethod(m, gu, b+64, int32(-2147483645), int32(0))
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d3 {
		goto am
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d4
	if d4 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
am:
	if aA == 0 {
		goto b0
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < d5 {
		goto an
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = d6
	if d6 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
an:
	d7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d7 {
		goto ao
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d8
	if d8 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ao:
	gv = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn11010(m, gv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	d9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d9 {
		goto ap
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ea
	if ea != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ap:
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eb
	gw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn11010(m, gw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eb
	Fn11034(m, L, A, O, B)
	a = m.M
	goto g
b0:
	aB = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	Fn11228(m, aB, b+88, b+92, b+96)
	a = m.M
	Fn11033(m, aB, b+76, b+80, b+84)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ec {
		goto aq
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ed
	if ed != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aq:
	gx = *(*int32)(unsafe.Add(a, uint32(b)+88))
	gy = *(*int32)(unsafe.Add(a, uint32(b)+92))
	gz = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn11034(m, aB, gx, gy, gz)
	a = m.M
	gA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	gB = *(*int32)(unsafe.Add(a, uint32(b)+80))
	gC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn11078(m, aB, gA, gB, gC)
	a = m.M
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bs
	ee = 1036
	ef = b + 96
	eg = b + 92
	eh = b + 88
	goto bL
}
func Fn11532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bg, eq, b, er, aJ, aK, bh, es, et, F, am, eu, ev, ew, an, bi int32
	var c, ex, aL, bj, ey, ez, q, eA, aM, bk, eB, eC, w, ao, aN, eD int32
	var eE, P, bl, bm, ap, eF, eG, eH, bn, bo, eI, eJ, r, bp, bq, br int32
	var bs, bt, bu, bv, bw, aq, eK, eL, bx, eM, aO, eN, d, x, eO, aP int32
	var G, eP, by, aQ, bz, aR, bA, eQ, H, k, n, eR, bB, eS, bC, eT int32
	var eU, s, bD, bE, eV, eW, t, bF, aS, bG, bH, bI, bJ, bK, eX, eY int32
	var bL, bM, bN, bO, bP, bQ, bR, f, K, bS, eZ, ar, e0, bT, e1, e2 int32
	var h, bU, e3, e4, e5, bV, bW, e6, bX, bY, e7, e8, e9, bZ, fa, b0 int32
	var b1, fb, fc, fd, fe, i, b2, aT, ff, b3, Q, fg, R, b4, b5, fh int32
	var fi, y, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, fj, fk, cg, as int32
	var ch, ci, cj, fl, ck, fm, fn, j, aU, cl, fo, cm, fp, cn, fq, fr int32
	var L, fs, ft, S, co, cp, cq, cr, cs, ct, cu, cv, cw, T, U, cx int32
	var cy, cz, cA, cB, cC, aV, cD, aW, cE, fu, fv, fw, fx, fy, cF, aX int32
	var cG, at, aY, aZ, cH, au, a0, av, aw, cI, I, J, cJ, cK, z, o int32
	var p, A, B, cL, cM, N, cN, V, cO, u, e, cP, fz, a1, fA, W int32
	var cQ, cR, fB, fC, fD, cS, g, fE, fF, fG, fH, cT, fI, cU, a2, cV int32
	var a3, a4, cW, cX, a5, cY, fJ, X, cZ, a6, a7, c0, fK, c1, a8, O int32
	var fL, fM, fN, ax, a9, c2, ba, c3, fO, c4, bb, c5, fP, c6, Y, bc int32
	var fQ, ay, c7, c8, fR, fS, az, c9, da, db, dc, dd, de, aA, aB, df int32
	var dg, dh, di, aC, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, aD, dt int32
	var du, dv, dw, dx, dy, dz, dA, dB, v, l, dC, fT, fU, dD, dE, fV int32
	var fW, dF, aE, dG, dH, dI, dJ, fX, fY, fZ, f0, dK, dL, dM, dN, bd int32
	var f1, f2, aF, dO, dP, dQ, dR, dS, be, f3, f4, aG, dT, dU, dV, dW int32
	var dX, dY, dZ, d0, Z, aa, d1, bf, d2, d3, d4, d5, d6, C, ab, D int32
	var ac, ad, ae, E, af, aH, d7, d8, d9, ea, eb, ec, ed, ee, ef, ag int32
	var ah, ai, aj, ak, eg, eh, ei, ej, ek, el, em, en, aI, eo, ep, al int32
	var f5 int64
	_, _, _, _ = ew, eH, fy, fS
	bg = 0
	eq = m.G0
	b = eq - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bg
	er = m.G1
	f5 = *(*int64)(unsafe.Add(a, uint32(er)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f5
	if l3 == bg {
		goto P
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aJ < 0 {
		goto d
	}
	if aJ == 0 {
		goto P
	}
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto aE
	default:
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ap + 89940
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ap + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ap + 125401
	eF = m.G10
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_Format(m, eG, ap+124823, b+16)
	a = m.M
d:
	d2 = m.G1
	Fn11358(m, d2+89911, 757, d2+2301)
	a = m.M
	al = 0
j:
	m.G0 = b + 96
	return al
R:
	if ag == 0 {
		goto p
	}
	eg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eg {
		goto p
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eh
	if eh != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
p:
	if aj == 0 {
		goto q
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ei {
		goto q
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ej
	if ej != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
q:
	if ak == 0 {
		goto r
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ek {
		goto r
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = el
	if el != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
r:
	if ai == 0 {
		goto s
	}
	em = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < em {
		goto s
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = en
	if en != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
s:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aI == 0 {
		al = ah
		goto j
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eo {
		al = ah
		goto j
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ep
	if ep != 0 {
		al = ah
		goto j
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	al = ah
	goto j
f:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aH == 0 {
		goto t
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < d7 {
		goto t
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = d8
	if d8 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
t:
	if C == 0 {
		goto u
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d9 {
		goto u
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ea
	if ea != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
u:
	if D == 0 {
		goto v
	}
	eb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eb {
		goto v
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ec
	if ec != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
v:
	if E == 0 {
		goto w
	}
	ed = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ed {
		goto w
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ee
	if ee != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
w:
	ef = m.G1
	Fn11358(m, ef+89911, ae, ef+2301)
	a = m.M
	ag = ab
	ah = 0
	ai = ac
	aj = ad
	ak = af
	goto R
S:
	d6 = 0
	C = d3
	ab = q
	D = d4
	ac = d6
	ad = w
	ae = 761
	E = d5
	af = d6
	goto f
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	r = m.Env.PyObject_VectorcallMethod(m, eJ, b+80, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto T
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bq
	if bq != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	br = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < br {
		goto U
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bs
	if bs != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
U:
	bt = 0
	if r != 0 {
		goto aH
	}
	bu = 0
	d3 = bu
	d4 = bt
	d5 = bu
	goto S
aI:
	if F == 0 {
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bn {
		goto d
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bo
	if bo != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto d
x:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	ex = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[75])))
	bj = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bj {
		q = aL
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bj + 1
	ey = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[75])))
	q = ez
aJ:
	eA = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[76])))
	bk = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bk {
		w = aM
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bk + 1
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[76])))
	w = eC
aK:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ao + 1
	if ao == 1073741823 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ao + 2
V:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aN
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	P = m.Env.PyObject_VectorcallMethod(m, eE, b+80, int32(-2147483647), aN)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		goto W
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
W:
	if P != 0 {
		goto aG
	}
	d3 = c
	d4 = aN
	d5 = 0
	goto S
P:
	if l2 != 1 {
		goto aF
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bi {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bi + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = an
	c = an
	goto x
Q:
	es = m.G1
	et = Fn11429(m, l3, l1+l2<<2, b+80, b+76, l2, aJ, es+89940)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if et < 0 {
		goto aI
	}
	if l2 != 0 {
		c = F
		goto x
	}
	if F != 0 {
		c = F
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = am + 89940
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = am + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am + 125401
	eu = m.G10
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_Format(m, ev, am+124823, b+48)
	a = m.M
	goto d
aE:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bh = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bh {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bh + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aK
	goto Q
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bv = 762
	bw = m.Env.PyObject_Size(m, r)
	a = m.M
	if bw == -1 {
		goto X
	}
	aq = m.Env.PyLong_FromSsize_t(m, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aq
	if aq == 0 {
		goto X
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	eL = m.G36
	if eK == eL {
		d = aq
		goto Y
	}
	bx = 0
	eM = Fn11525(m, b+92)
	a = m.M
	if bx <= eM {
		goto aN
	}
	aO = 0
	C = aO
	ab = q
	D = aO
	ac = bx
	ad = w
	ae = bv
	E = aO
	af = r
	goto f
X:
	bf = 0
	C = bf
	ab = q
	D = bt
	ac = bf
	ad = w
	ae = bv
	E = bf
	af = r
	goto f
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	x = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eO = *(*int32)(unsafe.Add(a, uint32(x)+92))
	aP = eO
aO:
	G = *(*int32)(unsafe.Add(a, uint32(aP)))
	if G == 0 {
		goto aP
	}
	eP = m.G5
	if G != eP {
		goto aQ
	}
aP:
	by = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	if by != 0 {
		aP = by
		goto aO
	}
	aQ = 0
	H = aQ
	k = aQ
	n = aQ
aR:
	eR = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[78])))
	eS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(eS)+72))
	if bC == 0 {
		goto aS
	}
	eT = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, c, bB)
	a = m.M
	s = eT
aT:
	bD = 765
	if s != 0 {
		goto aU
	}
	o = q
	p = w
	A = bD
b:
	B = *(*int32)(unsafe.Add(a, uint32(x)+88))
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(x)+88)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cL
	if B != 0 {
		goto aV
	}
	cM = 0
	u = cM
	e = cM
y:
	cP = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[79])))
	a1 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[80])))
	fA = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, fz, a1, fA)
	a = m.M
	if W == 0 {
		goto aW
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cQ {
		g = W
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cQ + 1
	g = W
Z:
	if e == g {
		ay = 1
		goto z
	}
	fE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+84))
	if -1 < fF {
		goto A
	}
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if fG&64 == 0 {
		goto A
	}
	fH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(fH)+84))
	if -1 < cT {
		goto aa
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if fI&64 == 0 {
		goto aa
	}
	cU = 1
	if e == g {
		X = cU
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if a2 == 0 {
		goto aX
	}
	cV = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	if 1 <= cV {
		goto aY
	}
	cZ = 0
aZ:
	ay = cZ
z:
	c7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c7 {
		goto ab
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c8
	if c8 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ab:
	if B == 0 {
		goto ac
	}
	fR = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if fR == u {
		goto ac
	}
	fS = m.Env.PyException_SetTraceback(m, B, u)
	a = m.M
ac:
	az = *(*int32)(unsafe.Add(a, uint32(x)+88))
	*(*int32)(unsafe.Add(a, uint32(x)+88)) = B
	if az == 0 {
		goto B
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < c9 {
		goto B
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = da
	if da != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
B:
	if e == 0 {
		goto C
	}
	db = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < db {
		goto C
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dc
	if dc != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	if u == 0 {
		goto D
	}
	dd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dd {
		goto D
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = de
	if de != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
D:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aA
	if ay == aA {
		dp = aA
		dq = A
		dr = aA
		goto ad
	}
	aB = *(*int32)(unsafe.Add(a, uint32(x)+88))
	df = 0
	*(*int32)(unsafe.Add(a, uint32(x)+88)) = df
	if aB == df {
		goto E
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dg {
		goto E
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dh
	if dh != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
E:
	di = *(*int32)(unsafe.Add(a, uint32(x)+92))
	aC = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(di))) = H
	if aC == 0 {
		goto F
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dj {
		goto F
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dk
	if dk != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
F:
	if k == 0 {
		goto G
	}
	dl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dl {
		goto G
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dm
	if dm != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	if n == 0 {
		v = o
		l = p
		goto e
	}
	dn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dn {
		v = o
		l = p
		goto e
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = do
	if do == 0 {
		dA = o
		dB = p
		goto ae
	}
	v = o
	l = p
e:
	dC = 0
	fT = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[75])))
	dD = Fn11533(m, v, fU)
	a = m.M
	if dC <= dD {
		goto a0
	}
	Z = dC
	aa = 779
k:
	d1 = 0
	C = d1
	ab = v
	D = Z
	ac = d
	ad = l
	ae = aa
	E = d1
	af = r
	goto f
aN:
	eN = *(*int32)(unsafe.Add(a, uint32(b)+92))
	d = eN
	goto Y
aQ:
	bz = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bz {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bz + 1
a1:
	aR = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bA {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bA + 1
a2:
	eQ = m.Env.PyException_GetTraceback(m, G)
	a = m.M
	H = G
	k = aR
	n = eQ
	goto aR
aS:
	eU = m.Env.PyObject_GetAttr(m, c, bB)
	a = m.M
	s = eU
	goto aT
ae:
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	v = dA
	l = dB
	goto e
aU:
	bE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bE {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bE + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	t = m.Env.PyObject_VectorcallMethod(m, eW, b+80, int32(-2147483645), int32(0))
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bF {
		goto H
	}
	aS = bF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aS
	if aS != 0 {
		bH = aS
		goto a4
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bG {
		goto H
	}
	bH = bG
a4:
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bI
	if bI != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	if t == 0 {
		o = q
		p = w
		A = bD
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bJ {
		goto af
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bK
	if bK != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
af:
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[75])))
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bL
	bM = Fn11533(m, t, eY)
	a = m.M
	if !(bL <= bM) {
		o = q
		p = t
		A = 767
		goto b
	}
	if bM == 0 {
		T = q
		U = t
		goto ag
	}
	bN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bN {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bN + 1
a5:
	bO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bO {
		goto ah
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bP
	if bP != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ah:
	bQ = 769
	bR = Fn11526(m, t, d)
	a = m.M
	if 0 <= bR {
		goto a6
	}
	o = t
	p = t
	A = bQ
	goto b
a:
	o = f
	p = K
	A = z
	goto b
ai:
	z = 770
	goto a
l:
	if I == 0 {
		z = J
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cJ {
		z = J
		goto a
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cK
	if cK != 0 {
		z = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	z = J
	goto a
I:
	cI = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cI
	if cI != 0 {
		I = av
		J = aw
		goto l
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	I = av
	J = aw
	goto l
aj:
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cH {
		I = aY
		J = aZ
		goto l
	}
	au = at
	a0 = cH
	av = aY
	aw = aZ
	goto I
m:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cF {
		I = i
		J = 770
		goto l
	}
	aX = cF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aX
	cG = 770
	if aX != 0 {
		au = h
		a0 = aX
		av = i
		aw = cG
		goto I
	}
	at = h
	aY = i
	aZ = cG
	goto aj
ak:
	fu = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = fu
	fv = m.G1
	fw = m.G10
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = m.Env.PyErr_Format(m, fx, fv+82676, b)
	a = m.M
	goto m
a7:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aV
	cD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cD {
		z = aU
		goto a
	}
	aW = cD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aW
	cE = 776
	if aW == 0 {
		at = j
		aY = aV
		aZ = cE
		goto aj
	}
	au = j
	a0 = aW
	av = aV
	aw = cE
	goto I
ag:
	if k == 0 {
		goto J
	}
	cx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cx {
		goto J
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cy
	if cy != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
J:
	if H == 0 {
		goto K
	}
	cz = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cz {
		goto K
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cA
	if cA != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
K:
	if n == 0 {
		v = T
		l = U
		goto e
	}
	cB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cB {
		v = T
		l = U
		goto e
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cC
	if cC != 0 {
		v = T
		l = U
		goto e
	}
	dA = T
	dB = U
	goto ae
a6:
	f = t
	K = t
	bS = bR
a8:
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(eZ)+72))
	if bS == 0 {
		goto a9
	}
	e0 = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[78])))
	if ar == 0 {
		goto ba
	}
	e1 = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, c, bT)
	a = m.M
	h = e1
bb:
	if h == 0 {
		goto ai
	}
	bU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bU {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bU + 1
bc:
	e3 = m.G5
	if d == e3 {
		goto bd
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e5 = m.G36
	if e4 != e5 {
		goto L
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(bV) {
		goto be
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(bW) {
		goto al
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bX = e6 * (1 - bW&3)
	if bX != 0 {
		goto bf
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bY {
		i = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bY + 1
	i = d
c:
	if i == 0 {
		goto m
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(b2)+56))
	if aT == 0 {
		goto ak
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if ff == 0 {
		goto ak
	}
	b3 = m.G5
	Q = m.Env.PySlice_New(m, f, b3, b3)
	a = m.M
	if Q == 0 {
		goto m
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	R = m.T0[fg].(func(*base.Module, int32, int32) int32)(m, r, Q)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b4 {
		goto am
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b5
	if b5 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
am:
	if R == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	fh = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	y = m.Env.PyObject_VectorcallMethod(m, fi, b+80, int32(-2147483645), int32(0))
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b6 {
		goto an
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b7
	if b7 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
an:
	b8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b8 {
		goto ao
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b9
	if b9 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ao:
	ca = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ca {
		goto ap
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cb
	if cb != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ap:
	cc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cc {
		goto aq
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cd
	if cd != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aq:
	if y == 0 {
		goto ai
	}
	ce = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ce {
		goto ar
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cf
	if cf != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ar:
	fj = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[75])))
	cg = Fn11533(m, y, fk)
	a = m.M
	if 0 <= cg {
		goto bg
	}
	o = f
	p = y
	A = 771
	goto b
as:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	T = f
	U = cw
	goto ag
a9:
	fl = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[82])))
	if ar == 0 {
		goto bh
	}
	fm = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, c, ck)
	a = m.M
	j = fm
bi:
	aU = 776
	if j == 0 {
		z = aU
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cl {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cl + 1
bj:
	fo = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[83])))
	fp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(fp)+72))
	if cn == 0 {
		goto bk
	}
	fq = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, c, cm)
	a = m.M
	L = fq
bl:
	if L == 0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	fs = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	S = m.Env.PyObject_VectorcallMethod(m, ft, b+80, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = S
	co = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < co {
		goto at
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cp
	if cp != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
at:
	cq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cq {
		goto au
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cr
	if cr != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
au:
	cs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cs {
		goto av
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ct
	if ct != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
av:
	if S == 0 {
		z = aU
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cu {
		goto aw
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cv
	if cv != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aw:
	cw = K
	goto as
bm:
	o = as
	p = y
	A = bQ
	goto b
ba:
	e2 = m.Env.PyObject_GetAttr(m, c, bT)
	a = m.M
	h = e2
	goto bb
bd:
	fd = m.G5
	fe = m.Env.PyNumber_Subtract(m, fd, f)
	a = m.M
	i = fe
	goto c
L:
	fc = Fn11516(m, d, f, 0)
	a = m.M
	i = fc
	goto c
al:
	fa = m.G36
	b0 = *(*int32)(unsafe.Add(a, uint32(fa)+48))
	if b0 == 0 {
		goto L
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	if b1 == 0 {
		goto L
	}
	fb = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, d, f)
	a = m.M
	i = fb
	goto c
be:
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if e9&1 == 0 {
		goto al
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bZ {
		i = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ + 1
	i = d
	goto c
bf:
	e7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e8 = m.Env.PyLong_FromSsize_t(m, e7*(1-bV&3)-bX)
	a = m.M
	i = e8
	goto c
bg:
	if cg == 0 {
		cw = y
		goto as
	}
	as = Fn11534(m, f, y, 1)
	a = m.M
	if as == 0 {
		o = f
		p = y
		A = 772
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ch {
		goto ax
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ci
	if ci != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ax:
	cj = Fn11526(m, as, d)
	a = m.M
	if 0 <= cj {
		f = as
		K = y
		bS = cj
		goto a8
	}
	goto bm
bh:
	fn = m.Env.PyObject_GetAttr(m, c, ck)
	a = m.M
	j = fn
	goto bi
bk:
	fr = m.Env.PyObject_GetAttr(m, c, cm)
	a = m.M
	L = fr
	goto bl
aV:
	N = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N
	cN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cN {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cN + 1
bn:
	V = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if V == 0 {
		u = 0
		e = N
		goto y
	}
	cO = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cO {
		u = V
		e = N
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cO + 1
	u = V
	e = N
	goto y
ad:
	ds = *(*int32)(unsafe.Add(a, uint32(x)+92))
	aD = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = H
	if aD == 0 {
		goto M
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dt {
		goto M
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = du
	if du != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
M:
	if k == 0 {
		goto N
	}
	dv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dv {
		goto N
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dw
	if dw != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
N:
	dx = 0
	if n == dx {
		goto O
	}
	dy = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dy {
		goto O
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dz
	if dz != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
O:
	C = dx
	ab = o
	D = dp
	ac = d
	ad = p
	ae = dq
	E = dr
	af = r
	goto f
aW:
	cR = m.Env.PyErr_Occurred(m)
	a = m.M
	if cR == 0 {
		goto bo
	}
	fB = m.G11
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = m.Env.PyErr_GivenExceptionMatches(m, cR, fC)
	a = m.M
	if fD == 0 {
		goto bp
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bo:
	cS = Fn11374(m, a1)
	a = m.M
	if cS != 0 {
		g = cS
		goto Z
	}
bp:
	dp = u
	dq = 777
	dr = B
	goto ad
A:
	fQ = m.Env.PyErr_GivenExceptionMatches(m, e, g)
	a = m.M
	ay = fQ
	goto z
aa:
	if cT&67108864 == 0 {
		goto A
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 <= a6 {
		goto bq
	}
	bc = 0
ay:
	ay = bc
	goto z
g:
	cZ = X
	goto aZ
aX:
	a5 = e
br:
	if a5 == 0 {
		goto bs
	}
	cY = *(*int32)(unsafe.Add(a, uint32(a5)+128))
	if cY != g {
		a5 = cY
		goto br
	}
	X = cU
	goto g
aY:
	a3 = a2 + 16
	a4 = cV + -1
bt:
	cW = *(*int32)(unsafe.Add(a, uint32(a3)))
	cX = base.B2i32(cW == g)
	if cW == g {
		X = cX
		goto g
	}
	if a4 != 0 {
		a3 = a3 + 4
		a4 = a4 + -1
		goto bt
	}
	X = cX
	goto g
bs:
	fJ = m.G14
	X = base.B2i32(g == fJ)
	goto g
bq:
	a7 = g + 16
	c0 = a6
bu:
	fK = *(*int32)(unsafe.Add(a, uint32(a7)))
	if e == fK {
		goto bv
	}
	c1 = c0 + -1
	if c1 != 0 {
		a7 = a7 + 4
		c0 = c1
		goto bu
	}
	a8 = 0
bw:
	O = *(*int32)(unsafe.Add(a, uint32(g+16+a8<<2)))
	fL = *(*int32)(unsafe.Add(a, uint32(O)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+84))
	if -1 < fM {
		goto h
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(O)+87)))
	if fN&64 == 0 {
		goto h
	}
	ax = 1
	if e == O {
		Y = ax
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if a9 == 0 {
		goto bx
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	if c2 < 1 {
		goto h
	}
	ba = a9 + 16
	c3 = c2
by:
	fO = *(*int32)(unsafe.Add(a, uint32(ba)))
	if fO == O {
		Y = ax
		goto i
	}
	c4 = c3 + -1
	if c4 == 0 {
		goto h
	}
	ba = ba + 4
	c3 = c4
	goto by
bv:
	bc = 1
	goto ay
i:
	bc = Y
	goto ay
bz:
	Y = 0
	goto i
h:
	c6 = a8 + 1
	if c6 != a6 {
		a8 = c6
		goto bw
	}
	goto bz
bx:
	bb = e
bA:
	if bb == 0 {
		goto bB
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(bb)+128))
	if c5 != O {
		bb = c5
		goto bA
	}
	Y = ax
	goto i
bB:
	fP = m.G14
	if O == fP {
		Y = ax
		goto i
	}
	goto h
a0:
	if dD == 0 {
		goto n
	}
	dE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dE {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dE + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	fV = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	dF = 0
	aE = m.Env.PyObject_VectorcallMethod(m, fW, b+80, int32(-2147483646), dF)
	a = m.M
	dG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dG {
		goto az
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dH
	if dH != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
az:
	if aE != 0 {
		goto bD
	}
	Z = dF
	aa = 780
	goto k
n:
	fX = m.G31
	if l == fX {
		goto aA
	}
	fY = m.G30
	if l == fY {
		goto aA
	}
	fZ = m.G5
	if l != fZ {
		goto bE
	}
aA:
	f0 = m.G31
	dM = base.B2i32(l == f0)
bF:
	if dM != 0 {
		goto o
	}
	dN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dN {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dN + 1
bG:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bd
	f1 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aF = m.Env.PyObject_VectorcallMethod(m, f2, b+80, int32(-2147483647), bd)
	a = m.M
	dO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dO {
		goto aB
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dP
	if dP != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aB:
	if aF != 0 {
		goto bH
	}
	Z = bd
	aa = 783
	goto k
bD:
	dI = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dI {
		goto n
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dJ
	if dJ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	goto n
bE:
	dK = 0
	dL = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if dK <= dL {
		dM = dL
		goto bF
	}
	Z = dK
	aa = 781
	goto k
o:
	dX = m.G5
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < dY {
		d0 = dX
		goto bI
	}
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dZ))) = dY + 1
	d0 = dZ
bI:
	ag = v
	ah = d0
	ai = d
	aj = l
	ak = r
	goto R
bH:
	dQ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dQ {
		goto aC
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dR
	if dR != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aC:
	dS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dS {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dS + 1
bJ:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = be
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aG = m.Env.PyObject_VectorcallMethod(m, f4, b+80, int32(-2147483647), be)
	a = m.M
	dT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dT {
		goto aD
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dU
	if dU != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aD:
	if aG == 0 {
		Z = be
		aa = 784
		goto k
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dV {
		goto o
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dW
	if dW != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	goto o
}
func Fn11744(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, ev, b, c, ew, ex, bj, ey, ez, eA, eB, bk, aG, eC, bl, eD int32
	var eE, k, bm, bn, bo, eF, eG, aH, bp, aI, bq, br, bs, bt, eH, aJ int32
	var D, eI, bu, aK, bv, aL, bw, eJ, d, e, f, eK, eL, eM, bx, aM int32
	var eN, by, eO, eP, r, bz, bA, eQ, eR, eS, al, bB, aN, bC, bD, bE int32
	var bF, bG, T, eT, eU, eV, eW, bH, bI, bJ, bK, bL, bM, eX, aO, eY int32
	var U, bN, bO, eZ, e0, e1, aP, E, e2, bP, e3, bQ, e4, e5, j, V int32
	var bR, bS, e6, bT, J, e7, e8, K, W, bU, bV, aQ, bW, bX, am, B int32
	var an, F, e9, fa, fb, bY, X, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var fc, b8, aR, fd, b9, fe, ff, s, ca, cb, cc, fg, fh, L, cd, aS int32
	var ce, cf, cg, ch, ci, cj, ck, ao, cl, cm, aT, cn, co, Y, Z, aa int32
	var cp, cq, cr, cs, ct, cu, ap, cv, cw, u, v, w, x, cx, aq, cy int32
	var cz, cA, aU, cB, cC, aV, cD, l, N, O, n, aW, cE, fi, i, fj int32
	var G, fk, t, fl, fm, fn, ab, aX, aY, cF, cG, aZ, a0, cH, a1, fo int32
	var a2, cI, fp, cJ, a3, cK, a4, a5, cL, cM, a6, cN, fq, o, ar, fr int32
	var fs, cO, cP, a7, cQ, ac, ft, fu, fv, fw, cR, cS, cT, cU, fx, a8 int32
	var fy, ad, cV, cW, fz, fA, fB, cX, y, fC, cY, fD, cZ, fE, fF, z int32
	var c0, c1, c2, fG, fH, a9, ba, c3, c4, c5, c6, P, c7, ae, c8, fI int32
	var fJ, fK, fL, c9, as, da, db, dc, dd, de, df, bb, dg, dh, di, at int32
	var dj, dk, dl, au, dm, dn, do, av, dp, dq, dr, aw, ds, dt, du, dv int32
	var dw, dx, dy, dz, af, fM, fN, fO, fP, dA, dB, dC, dD, fQ, bc, fR int32
	var ag, dE, dF, fS, fT, fU, bd, H, fV, dG, fW, dH, fX, fY, A, dI int32
	var dJ, dK, fZ, f0, ax, be, dL, dM, dN, dO, dP, dQ, ah, dR, f1, f2 int32
	var f3, dS, f4, ay, dT, dU, dV, dW, az, dX, dY, f5, dZ, bf, f6, d0 int32
	var f7, f8, p, d1, d2, d3, f9, ga, ai, d4, bg, d5, d6, d7, d8, d9 int32
	var ea, eb, ec, gb, aA, aB, aj, C, bh, ed, ee, I, gc, gd, ge, gf int32
	var gg, gh, Q, ak, ef, aC, eg, eh, ei, ej, ek, el, g, h, aD, em int32
	var en, R, S, aE, eo, ep, aF, eq, er, gi, es, bi, gj, et, eu int32
	q = 0
	ev = m.G0
	b = ev - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ew {
	case 0:
		goto am
	case 1:
		goto an
	default:
		et = b
		eu = q
	}
ao:
	m.G0 = et + 64
	return eu
I:
	gj = *(*int32)(unsafe.Add(a, uint32(bi)+60))
	et = bi
	eu = gj
	goto ao
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11596(m, l0)
	a = m.M
	bi = b
	goto I
e:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aE == 0 {
		goto k
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eo {
		goto k
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ep
	if ep != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
k:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aF == 0 {
		goto l
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eq {
		goto l
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = er
	if er != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
l:
	gi = *(*int32)(unsafe.Add(a, uint32(R)+88))
	if gi == 0 {
		goto h
	}
	es = m.G1
	Fn11737(m)
	a = m.M
	Fn11585(m, es+51892, S, es+1119)
	a = m.M
	goto h
a:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aD == 0 {
		R = g
		S = h
		goto e
	}
	em = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < em {
		R = g
		S = h
		goto e
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = en
	if en != 0 {
		R = g
		S = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	R = g
	S = h
	goto e
J:
	ef = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	aC = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = O
	if aC == 0 {
		goto m
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eg {
		goto m
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eh
	if eh != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
m:
	if l == 0 {
		goto n
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ei {
		goto n
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ej
	if ej != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	if n == 0 {
		g = Q
		h = ak
		goto a
	}
	ek = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ek {
		g = Q
		h = ak
		goto a
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = el
	if el != 0 {
		g = Q
		h = ak
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	g = Q
	h = ak
	goto a
i:
	aj = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	Fn11558(m, aA)
	a = m.M
	Fn11558(m, C)
	a = m.M
	Fn11558(m, C)
	a = m.M
	Fn11745(m, aj, b+32, b+28, b+24)
	a = m.M
	Fn11739(m, aj, b+44, b+40, b+36)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ed {
		goto K
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = ee
	if ee != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
K:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	gc = *(*int32)(unsafe.Add(a, uint32(b)+32))
	gd = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ge = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn11746(m, aj, gc, gd, ge)
	a = m.M
	gf = *(*int32)(unsafe.Add(a, uint32(b)+44))
	gg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	gh = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn11613(m, aj, gf, gg, gh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I
	Q = aj
	ak = aB
	goto J
L:
	aA = 0
	aB = 162
	goto i
d:
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fM = m.G31
	if af == fM {
		goto M
	}
	fN = m.G30
	if af == fN {
		goto M
	}
	fO = m.G5
	if af != fO {
		goto ap
	}
M:
	fP = m.G31
	dB = base.B2i32(af == fP)
aq:
	if dB == 0 {
		goto ar
	}
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dC
	dD = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[88])))
	bc = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[89])))
	fR = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, fQ, bc, fR)
	a = m.M
	if ag == dC {
		goto as
	}
	dE = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dE {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dE + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	H = ag
au:
	fV = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[90])))
	fW = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(fW)+72))
	if dH == 0 {
		goto av
	}
	fX = m.T0[dH].(func(*base.Module, int32, int32) int32)(m, H, dG)
	a = m.M
	A = fX
aw:
	dI = 165
	if A == 0 {
		g = l1
		h = dI
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dJ {
		goto N
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dK
	if dK != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	fZ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	f0 = m.G43
	if fZ == f0 {
		goto ax
	}
	dP = -2147483646
	dQ = 0
	ah = A
	dR = b + 4
ay:
	*(*int32)(unsafe.Add(a, uint32(b))) = dQ
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f1
	f2 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f3
	dS = 0
	f4 = Fn11582(m, ah, dR, dP, dS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f4
	ay = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ay == dS {
		goto o
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dT {
		goto o
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dU
	if dU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	dV = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dV {
		goto O
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dW
	if dW != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
O:
	az = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if az == 0 {
		g = l1
		h = dI
		goto a
	}
	dX = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dX {
		goto P
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dY
	if dY != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
ar:
	f5 = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[92])))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f6 = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(f6)+72))
	if d0 == 0 {
		goto az
	}
	f7 = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, bf, dZ)
	a = m.M
	p = f7
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	d1 = 166
	if p == 0 {
		g = l1
		h = d1
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d2 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = d2 + 1
aB:
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d3
	f9 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	ai = m.Env.PyObject_VectorcallMethod(m, ga, b, int32(-2147483647), d3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ai
	d4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d4 {
		goto p
	}
	bg = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bg
	if bg != 0 {
		d6 = bg
		goto aC
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d5 {
		goto p
	}
	d6 = d5
aC:
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d7
	if d7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d8
	if ai == d8 {
		g = l1
		h = d1
		goto a
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < d9 {
		goto Q
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ea
	if ea != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
Q:
	eb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < ec {
		goto h
	}
	gb = m.G5
	*(*int32)(unsafe.Add(a, uint32(gb))) = ec + 1
	goto h
R:
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
	goto d
f:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aW
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cE == aW {
		i = aW
		goto aD
	}
	fi = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	i = fi
aD:
	fj = m.G84
	G = *(*int32)(unsafe.Add(a, uint32(fj)))
	fk = m.G83
	if i == G {
		goto q
	}
	t = *(*int32)(unsafe.Add(a, uint32(fk)))
	if i == t {
		goto q
	}
	fl = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+84))
	if -1 < fm {
		goto S
	}
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if fn&64 == 0 {
		goto S
	}
	if G == 0 {
		goto aE
	}
	ab = 1
	if i == G {
		o = ab
		goto b
	}
	if i == t {
		o = ab
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if aX != 0 {
		goto aF
	}
	aY = i
aG:
	if aY == 0 {
		goto aH
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aY)+128))
	if cF != G {
		aY = cF
		goto aG
	}
	o = ab
b:
	ar = o
r:
	cO = ar
aI:
	if cO == 0 {
		Q = l1
		ak = N
		goto J
	}
q:
	cP = m.G1
	Fn11585(m, cP+51865, N, cP+1119)
	a = m.M
	Fn11739(m, l1, b+56, b+52, b+48)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cQ = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cQ {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = cQ + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a7
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ft = m.G31
	if ac == ft {
		goto T
	}
	fu = m.G30
	if ac == fu {
		goto T
	}
	fv = m.G5
	if ac != fv {
		goto aK
	}
T:
	fw = m.G31
	cT = base.B2i32(ac == fw)
aL:
	if cT == 0 {
		goto j
	}
	cU = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[88])))
	a8 = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[89])))
	fy = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, fx, a8, fy)
	a = m.M
	if ad == 0 {
		goto aM
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cV {
		y = ad
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cV + 1
	y = ad
U:
	fC = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[90])))
	fD = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(fD)+72))
	if cZ == 0 {
		goto aN
	}
	fE = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, y, cY)
	a = m.M
	z = fE
aO:
	c0 = 162
	if z == 0 {
		aA = y
		aB = c0
		goto i
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c1 {
		goto V
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c2
	if c2 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
V:
	fG = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fH = m.G43
	if fG == fH {
		goto aP
	}
	P = 0
	c7 = b | 4
	ae = z
	c8 = -2147483645
aQ:
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	fI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fJ
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fL
	c9 = 0
	as = Fn11582(m, ae, c7, c8, c9)
	a = m.M
	if P == c9 {
		goto s
	}
	da = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < da {
		goto s
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = db
	if db != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
s:
	dc = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dc {
		goto W
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dd
	if dd != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
W:
	if as != 0 {
		goto aR
	}
	aA = 0
	aB = c0
	goto i
t:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cD
	l = d
	N = aV
	O = e
	n = f
	goto f
X:
	aV = 154
	goto t
Y:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cA
	aU = 155
	cB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cB {
		l = d
		N = aU
		O = e
		n = f
		goto f
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cC
	if cC != 0 {
		l = d
		N = aU
		O = e
		n = f
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = d
	N = aU
	O = e
	n = f
	goto f
c:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cx
	aq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aq == cx {
		goto u
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cy {
		goto u
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cz
	if cz != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	l = u
	N = v
	O = w
	n = x
	goto f
aS:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ap == 0 {
		u = d
		v = V
		w = e
		x = f
		goto c
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cv {
		u = d
		v = V
		w = e
		x = f
		goto c
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cw
	if cw != 0 {
		u = d
		v = V
		w = e
		x = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	u = d
	v = V
	w = e
	x = f
	goto c
Z:
	if Y == 0 {
		goto v
	}
	cp = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cp {
		goto v
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cq
	if cq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
v:
	if Z == 0 {
		goto w
	}
	cr = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cr {
		goto w
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cs
	if cs != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
w:
	if aa == 0 {
		goto d
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ct {
		goto d
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cu
	if cu == 0 {
		dz = aa
		goto R
	}
	goto d
g:
	fc = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[92])))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fd = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(fd)+72))
	if b9 == 0 {
		goto aT
	}
	fe = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, aR, b8)
	a = m.M
	s = fe
aU:
	ca = 157
	if s == 0 {
		aV = ca
		goto t
	}
	cb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cb {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cb + 1
aV:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cc
	fg = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	L = m.Env.PyObject_VectorcallMethod(m, fh, b, int32(-2147483647), cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	cd = *(*int32)(unsafe.Add(a, uint32(s)))
	if cd < 1073741824 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
x:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ch
	if L == ch {
		aV = ca
		goto t
	}
	ci = Fn11736(m, l0, L, b+60)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cj {
		goto aa
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ck
	if ck != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	if ci == 1 {
		goto aX
	}
	if ci == 0 {
		goto aY
	}
	u = d
	v = 157
	w = e
	x = f
	goto c
ab:
	if bL == 0 {
		goto g
	}
	bM = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[88])))
	aO = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[89])))
	eY = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, eX, aO, eY)
	a = m.M
	if U == 0 {
		goto aZ
	}
	bN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bN {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bN + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U
	E = U
a1:
	e2 = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[90])))
	e3 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(e3)+72))
	if bQ == 0 {
		goto a2
	}
	e4 = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, E, bP)
	a = m.M
	j = e4
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	V = 154
	if j == 0 {
		u = d
		v = V
		w = e
		x = f
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bR {
		goto ac
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bS
	if bS != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ac:
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bT = m.Env.PyObject_Size(m, e6)
	a = m.M
	if bT == -1 {
		goto Y
	}
	J = m.Env.PyLong_FromSsize_t(m, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	if J == 0 {
		goto Y
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e8 = m.G43
	if e7 == e8 {
		goto a4
	}
	am = b | 4
	B = 0
	an = -2147483645
	F = j
y:
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e9
	fa = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fb
	bY = 0
	X = Fn11582(m, F, am, an, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	if B == bY {
		goto z
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bZ {
		goto z
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b0
	if b0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
z:
	b1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b1 {
		goto ad
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b2
	if b2 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b3 {
		goto ae
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b4
	if b4 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ae:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b5
	if X == b5 {
		goto aS
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b6 {
		goto g
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b7
	if b7 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto g
an:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	bK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	if l2 != 0 {
		Y = bJ
		Z = bI
		aa = bK
		goto Z
	}
	u = bJ
	v = 157
	w = bI
	x = bK
	goto c
am:
	ex = m.G5
	if l2 == ex {
		goto a5
	}
	bj = 148
	if l2 == 0 {
		g = l1
		h = bj
		goto a
	}
	ey = m.G1
	ez = m.G10
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	m.Env.PyErr_SetString(m, eA, ey+79133)
	a = m.M
	g = l1
	h = bj
	goto a
a5:
	eB = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[97])))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eC = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(eC)+72))
	if bl == 0 {
		goto a6
	}
	eD = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, aG, bk)
	a = m.M
	k = eD
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	bm = 149
	if k == 0 {
		g = l1
		h = bm
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bn {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bn + 1
a8:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bo
	eF = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	aH = m.Env.PyObject_VectorcallMethod(m, eG, b, int32(-2147483647), bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aH
	bp = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bp {
		goto A
	}
	aI = bp + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aI
	if aI != 0 {
		br = aI
		goto a9
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bq {
		goto A
	}
	br = bq
a9:
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bs
	if bs != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bt
	if aH == bt {
		g = l1
		h = bm
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aH
	eH = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aJ = eH
ba:
	D = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if D == 0 {
		goto bb
	}
	eI = m.G5
	if D != eI {
		goto bc
	}
bb:
	bu = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if bu != 0 {
		aJ = bu
		goto ba
	}
	aK = 0
	d = aK
	e = aK
	f = aK
bd:
	eK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eL = m.G5
	if eK == eL {
		goto g
	}
	eM = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[92])))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eN = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	by = *(*int32)(unsafe.Add(a, uint32(eN)+72))
	if by == 0 {
		goto be
	}
	eO = m.T0[by].(func(*base.Module, int32, int32) int32)(m, aM, bx)
	a = m.M
	r = eO
bf:
	bz = 152
	if r == 0 {
		u = d
		v = bz
		w = e
		x = f
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bA {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bA + 1
bg:
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eQ
	eR = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	al = m.Env.PyObject_VectorcallMethod(m, eS, b, int32(-2147483646), int32(0))
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(r)))
	if bB < 1073741824 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
B:
	if al == 0 {
		u = d
		v = bz
		w = e
		x = f
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bF {
		goto af
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = bG
	if bG != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eT = m.G31
	if T == eT {
		goto ag
	}
	eU = m.G30
	if T == eU {
		goto ag
	}
	eV = m.G5
	if T != eV {
		goto bi
	}
ag:
	eW = m.G31
	bL = base.B2i32(T == eW)
	goto ab
a6:
	eE = m.Env.PyObject_GetAttr(m, aG, bk)
	a = m.M
	k = eE
	goto a7
bc:
	bv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bv {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bv + 1
bj:
	aL = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bw {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bw + 1
bk:
	eJ = m.Env.PyException_GetTraceback(m, D)
	a = m.M
	d = aL
	e = D
	f = eJ
	goto bd
be:
	eP = m.Env.PyObject_GetAttr(m, aM, bx)
	a = m.M
	r = eP
	goto bf
bh:
	aN = bB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aN
	if aN == 0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	bD = aN
bm:
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bE
	if bE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto B
bl:
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	bC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bC {
		goto B
	}
	bD = bC
	goto bm
bi:
	bH = m.Env.PyObject_IsTrue(m, T)
	a = m.M
	if 0 <= bH {
		bL = bH
		goto ab
	}
	u = d
	v = 153
	w = e
	x = f
	goto c
aZ:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto bn
	}
	eZ = m.G11
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_GivenExceptionMatches(m, bO, e0)
	a = m.M
	if e1 == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bn:
	aP = Fn11588(m, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aP
	if aP == 0 {
		goto X
	}
	E = aP
	goto a1
a2:
	e5 = m.Env.PyObject_GetAttr(m, E, bP)
	a = m.M
	j = e5
	goto a3
a4:
	K = *(*int32)(unsafe.Add(a, uint32(j)+8))
	W = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bU {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bU + 1
bo:
	bV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bV {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bV + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K
	aQ = 4
	bW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bW {
		am = b
		B = W
		an = aQ
		F = K
		goto y
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bX
	if bX != 0 {
		am = b
		B = W
		an = aQ
		F = K
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	am = b
	B = W
	an = aQ
	F = K
	goto y
aT:
	ff = m.Env.PyObject_GetAttr(m, aR, b8)
	a = m.M
	s = ff
	goto aU
aW:
	aS = cd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aS
	if aS == 0 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	cf = aS
br:
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cg
	if cg != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto x
bq:
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	ce = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ce {
		goto x
	}
	cf = ce
	goto br
aY:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cn = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cn {
		goto ah
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = co
	if co != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	Y = d
	Z = e
	aa = f
	goto Z
aX:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ao == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cl = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cl {
		goto C
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cm
	if cm != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bi = b
	goto I
S:
	fr = m.Env.PyErr_GivenExceptionMatches(m, i, G)
	a = m.M
	if fr != 0 {
		goto q
	}
	fs = m.Env.PyErr_GivenExceptionMatches(m, i, t)
	a = m.M
	cO = fs
	goto aI
aE:
	cJ = 1
	if i == t {
		o = cJ
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if a3 == 0 {
		goto bs
	}
	cK = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	if 1 <= cK {
		goto bt
	}
	ar = 0
	goto r
aH:
	fo = m.G14
	if G == fo {
		o = ab
		goto b
	}
	a2 = i
bu:
	if a2 == 0 {
		goto bv
	}
	cI = *(*int32)(unsafe.Add(a, uint32(a2)+128))
	if cI != t {
		a2 = cI
		goto bu
	}
	o = ab
	goto b
aF:
	cG = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	if !(1 <= cG) {
		ar = 0
		goto r
	}
	aZ = aX + 16
	a0 = cG + -1
bw:
	cH = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = base.B2i32(cH == G) | base.B2i32(cH == t)
	if a1 != 0 {
		o = a1
		goto b
	}
	if a0 != 0 {
		aZ = aZ + 4
		a0 = a0 + -1
		goto bw
	}
	o = a1
	goto b
bv:
	fp = m.G14
	ar = base.B2i32(t == fp)
	goto r
bs:
	a6 = i
bx:
	if a6 == 0 {
		goto by
	}
	cN = *(*int32)(unsafe.Add(a, uint32(a6)+128))
	if cN != t {
		a6 = cN
		goto bx
	}
	o = cJ
	goto b
bt:
	a4 = a3 + 16
	a5 = cK + -1
bz:
	cL = *(*int32)(unsafe.Add(a, uint32(a4)))
	cM = base.B2i32(cL == t)
	if cL == t {
		o = cM
		goto b
	}
	if a5 != 0 {
		a4 = a4 + 4
		a5 = a5 + -1
		goto bz
	}
	o = cM
	goto b
by:
	fq = m.G14
	o = base.B2i32(t == fq)
	goto b
aK:
	cR = 0
	cS = m.Env.PyObject_IsTrue(m, ac)
	a = m.M
	if cR <= cS {
		cT = cS
		goto aL
	}
	aA = cR
	aB = 161
	goto i
j:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dg {
		goto ai
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = dh
	if dh != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ai:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = di
	at = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if at == di {
		goto D
	}
	dj = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dj {
		goto D
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dk
	if dk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
D:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dl
	au = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if au == dl {
		goto E
	}
	dm = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dm {
		goto E
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dn
	if dn != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
E:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = do
	av = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if av == do {
		goto F
	}
	dp = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dp {
		goto F
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dq
	if dq != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
F:
	dr = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aw = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = O
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ds
	if aw == ds {
		goto G
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dt {
		goto G
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = du
	if du != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
G:
	if l == 0 {
		goto H
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dv {
		goto H
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dw
	if dw != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	if n == 0 {
		goto d
	}
	dx = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dx {
		goto d
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dy
	if dy != 0 {
		goto d
	}
	dz = n
	goto R
aM:
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto bA
	}
	fz = m.G11
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = m.Env.PyErr_GivenExceptionMatches(m, cW, fA)
	a = m.M
	if fB == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bA:
	cX = Fn11588(m, a8)
	a = m.M
	if cX == 0 {
		goto L
	}
	y = cX
	goto U
aN:
	fF = m.Env.PyObject_GetAttr(m, y, cY)
	a = m.M
	z = fF
	goto aO
aP:
	a9 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(z)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < c3 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = c3 + 1
bB:
	c4 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < c4 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = c4 + 1
bC:
	c5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c5 {
		goto aj
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c6
	if c6 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aj:
	P = ba
	c7 = b
	ae = a9
	c8 = 4
	goto aQ
aR:
	de = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < de {
		goto j
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = df
	if df != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	goto j
ap:
	dA = m.Env.PyObject_IsTrue(m, af)
	a = m.M
	if 0 <= dA {
		dB = dA
		goto aq
	}
	g = l1
	h = 164
	goto a
as:
	dF = m.Env.PyErr_Occurred(m)
	a = m.M
	if dF == 0 {
		goto ak
	}
	fS = m.G11
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_GivenExceptionMatches(m, dF, fT)
	a = m.M
	if fU != 0 {
		goto bD
	}
	R = l1
	S = 165
	goto e
ak:
	bd = Fn11588(m, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bd
	if bd != 0 {
		H = bd
		goto au
	}
	R = l1
	S = 165
	goto e
bD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
av:
	fY = m.Env.PyObject_GetAttr(m, H, dG)
	a = m.M
	A = fY
	goto aw
ax:
	ax = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ax
	be = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dL {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dL + 1
bE:
	dM = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < dM {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = dM + 1
bF:
	dN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dN {
		goto al
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dO
	if dO != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
al:
	dP = 3
	dQ = ax
	ah = be
	dR = b
	goto ay
az:
	f8 = m.Env.PyObject_GetAttr(m, bf, dZ)
	a = m.M
	p = f8
	goto aA
}
func Fn12164(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a5, d1, c, e, d2, d3, a6, d4, d5, d6, a7, d7, aA, d8, H, a8 int32
	var a9, d9, ea, eb, ba, bb, o, ec, bc, ed, bd, ee, ef, p, be, bf int32
	var eg, eh, aB, aC, bg, bh, bi, bj, I, bk, bl, C, ei, bm, g, bn int32
	var bo, bp, bq, aD, ej, ek, el, em, br, bs, bt, bu, bv, bw, en, aE int32
	var eo, J, bx, by, ep, eq, er, bz, q, es, bA, et, bB, eu, ev, r int32
	var bC, bD, ew, ex, aF, aG, bE, bF, bG, bH, K, bI, bJ, D, ey, bK int32
	var h, bL, bM, bN, bO, ez, eA, eB, eC, bP, bQ, bR, bS, bT, L, eD int32
	var eE, eF, eG, eH, bU, eI, aH, eJ, bV, eK, eL, f, aI, eM, bW, bX int32
	var eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, al, eY, aJ, am, bY int32
	var v, eZ, e0, N, bZ, b0, b1, e1, e2, O, b2, b3, an, aK, b4, b5 int32
	var b6, b7, aL, e3, e4, ao, e5, e6, P, aM, b8, b9, aN, ca, e7, d int32
	var cb, e8, aO, e9, Q, cc, cd, fa, fb, fc, ce, w, x, cf, cg, ch int32
	var ci, fd, aP, fe, R, cj, ck, ff, fg, fh, cl, y, cm, cn, co, cp int32
	var cq, cr, fi, aQ, fj, S, cs, ct, fk, fl, fm, cu, z, cv, cw, cx int32
	var cy, cz, fn, cA, A, aR, fo, cB, fp, fq, fr, fs, ft, fu, fv, fw int32
	var fx, fy, fz, fA, T, E, fB, fC, U, cC, cD, cE, fD, fE, V, cF int32
	var cG, ap, aS, cH, cI, aT, cJ, cK, cL, aq, aU, cM, fF, cN, cO, W int32
	var fG, fH, cP, cQ, cR, cS, B, cT, fI, X, fJ, fK, fL, fM, fN, i int32
	var cU, cV, fO, fP, aV, cW, fQ, fR, fS, fT, cX, Y, ar, cY, cZ, c0 int32
	var as, fU, fV, j, c1, c2, fW, fX, fY, fZ, c3, c4, c5, c6, aW, f0 int32
	var f1, at, f2, f3, Z, aX, c7, c8, c9, f4, aY, f5, aa, da, db, f6 int32
	var f7, f8, dc, s, f9, dd, ga, de, gb, gc, t, df, dg, gd, ge, aZ int32
	var a0, dh, di, dj, dk, F, ab, dl, dm, a1, dn, do, dp, dq, dr, ds int32
	var gf, a2, gg, ac, dt, du, gh, gi, gj, dv, u, gk, gl, a3, a4, dw int32
	var dx, dy, dz, G, ad, dA, dB, gm, gn, dC, ae, dD, dE, dF, dG, dH int32
	var dI, dJ, dK, au, dL, dM, dN, af, ag, dO, dP, dQ, dR, k, l, n int32
	var av, aw, ax, dS, dT, ah, ai, aj, ak, dU, dV, ay, az, dW, dX, b int32
	var gp, dY, gq, dZ int32
	var d0, gr int64
	_, _ = fG, fV
	a5 = 0
	d1 = m.G0
	c = d1 - 32
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a5
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch d2 {
	case 0:
		goto ap
	case 1:
		goto aq
	default:
		dZ = a5
	}
ar:
	m.G0 = c + 32
	return dZ
p:
	gq = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dZ = gq
	goto ar
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11966(m, l0)
	a = m.M
	goto p
a:
	gp = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if gp == 0 {
		goto c
	}
	dY = m.G1
	Fn12169(m)
	a = m.M
	Fn11952(m, dY+14515, b, dY+1743)
	a = m.M
	goto c
e:
	ec = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[102])))
	ed = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(ed)+72))
	if bd == 0 {
		goto as
	}
	ee = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, o, bc)
	a = m.M
	p = ee
at:
	if p != 0 {
		goto au
	}
	ay = o
	az = 428
av:
	dW = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dW {
		b = az
		goto a
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dX
	if dX != 0 {
		b = az
		goto a
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	b = az
	goto a
aq:
	if l2 != 0 {
		goto aw
	}
	b = 441
	goto a
ap:
	d3 = m.G5
	if l2 == d3 {
		goto ax
	}
	a6 = 414
	if l2 == 0 {
		b = a6
		goto a
	}
	d4 = m.G1
	d5 = m.G10
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	m.Env.PyErr_SetString(m, d6, d4+79133)
	a = m.M
	b = a6
	goto a
ax:
	a7 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[100])))
	aA = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[101])))
	d8 = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, d7, aA, d8)
	a = m.M
	if H == 0 {
		goto ay
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a8 {
		o = H
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a8 + 1
	o = H
	goto e
ay:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto q
	}
	d9 = m.G11
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_GivenExceptionMatches(m, a9, ea)
	a = m.M
	if eb != 0 {
		goto az
	}
	b = 428
	goto a
q:
	ba = Fn11955(m, aA)
	a = m.M
	if ba != 0 {
		o = ba
		goto e
	}
	b = 428
	goto a
az:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
aw:
	bb = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bb {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bb + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l2
	goto c
as:
	ef = m.Env.PyObject_GetAttr(m, o, bc)
	a = m.M
	p = ef
	goto at
au:
	be = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < be {
		goto r
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bf
	if bf != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	eg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eh = m.G43
	if eg == eh {
		goto aB
	}
	I = p
	bk = c + 4
	bl = -2147483647
	C = 0
aC:
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	ei = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ei
	bm = 0
	g = Fn11940(m, I, bk, bl, bm)
	a = m.M
	if C == bm {
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bn {
		goto f
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bo
	if bo != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
f:
	bp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bp {
		goto s
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bq
	if bq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
s:
	aD = 428
	if g == 0 {
		b = aD
		goto a
	}
	ej = m.G31
	if g == ej {
		goto t
	}
	ek = m.G30
	if g == ek {
		goto t
	}
	el = m.G5
	if g != el {
		goto aD
	}
t:
	em = m.G31
	bt = base.B2i32(g == em)
aE:
	bu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bu {
		goto u
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bv
	if bv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if bt != 0 {
		goto v
	}
	bw = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[100])))
	aE = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[106])))
	eo = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, en, aE, eo)
	a = m.M
	if J == 0 {
		goto aF
	}
	bx = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bx {
		q = J
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bx + 1
	q = J
w:
	es = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[107])))
	et = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(et)+72))
	if bB == 0 {
		goto aG
	}
	eu = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, q, bA)
	a = m.M
	r = eu
aH:
	if r != 0 {
		goto aI
	}
	af = 428
	ag = q
x:
	dO = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dO {
		b = af
		goto a
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dP
	if dP != 0 {
		b = af
		goto a
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	b = af
	goto a
aB:
	aB = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bg {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bg + 1
aJ:
	bh = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bh {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bh + 1
aK:
	bi = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bi {
		goto y
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bj
	if bj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
y:
	I = aB
	bk = c
	bl = 2
	C = aC
	goto aC
g:
	dU = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dU {
		b = ak
		goto a
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dV
	if dV != 0 {
		b = ak
		goto a
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	b = ak
	goto a
d:
	if ah == 0 {
		b = ai
		goto a
	}
	aj = ah
	ak = ai
	goto g
z:
	dS = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dS {
		ah = av
		ai = ax
		goto d
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dT
	if dT != 0 {
		ah = av
		ai = ax
		goto d
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	ah = av
	ai = ax
	goto d
b:
	if l == 0 {
		ah = k
		ai = n
		goto d
	}
	av = k
	aw = l
	ax = n
	goto z
A:
	k = dQ
	l = dR
	n = 428
	goto b
aD:
	br = 0
	bs = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if bs < br {
		dQ = br
		dR = g
		goto A
	}
	bt = bs
	goto aE
B:
	if b7 != 0 {
		goto aL
	}
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e4
	ao = 431
	e5 = m.G25
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	P = Fn11940(m, e6, c+4, -2147483647, aL)
	a = m.M
	if P == aL {
		b = ao
		goto a
	}
	aM = 0
	Fn11986(m, P, aM, aM, aM)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b8 {
		b = ao
		goto a
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b9
	if b9 != 0 {
		b = ao
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	b = ao
	goto a
aM:
	b6 = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	if 0 <= b6 {
		b7 = b6
		goto B
	}
	b = 430
	goto a
v:
	eH = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[103])))
	eI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(eJ)+72))
	if bV == 0 {
		goto aN
	}
	eK = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, aH, bU)
	a = m.M
	f = eK
aO:
	if f != 0 {
		goto aP
	}
	b = 429
	goto a
aF:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto aQ
	}
	ep = m.G11
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_GivenExceptionMatches(m, by, eq)
	a = m.M
	if er == 0 {
		b = aD
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	bz = Fn11955(m, aE)
	a = m.M
	if bz == 0 {
		b = aD
		goto a
	}
	q = bz
	goto w
aG:
	ev = m.Env.PyObject_GetAttr(m, q, bA)
	a = m.M
	r = ev
	goto aH
aI:
	bC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bC {
		goto C
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bD
	if bD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	ew = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ex = m.G43
	if ew == ex {
		goto aR
	}
	K = r
	bI = c + 4
	bJ = -2147483647
	D = 0
aS:
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	ey = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ey
	bK = 0
	h = Fn11940(m, K, bI, bJ, bK)
	a = m.M
	if D == bK {
		goto h
	}
	bL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bL {
		goto h
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bM
	if bM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	bN = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bN {
		goto D
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bO
	if bO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
D:
	if h != 0 {
		goto aT
	}
	b = 428
	goto a
aR:
	aF = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bE {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bE + 1
aU:
	bF = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bF {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bF + 1
aV:
	bG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bG {
		goto E
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bH
	if bH != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	K = aF
	bI = c
	bJ = 2
	D = aG
	goto aS
aT:
	ez = m.G31
	if h == ez {
		goto F
	}
	eA = m.G30
	if h == eA {
		goto F
	}
	eB = m.G5
	if h != eB {
		goto aW
	}
F:
	eC = m.G31
	bR = base.B2i32(h == eC)
aX:
	bS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bS {
		goto G
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bT
	if bT != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	if bR != 0 {
		goto v
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eD = m.G31
	if L == eD {
		goto H
	}
	eE = m.G30
	if L == eE {
		goto H
	}
	eF = m.G5
	if L != eF {
		goto aM
	}
H:
	eG = m.G31
	b7 = base.B2i32(L == eG)
	goto B
aW:
	bP = 0
	bQ = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if bQ < bP {
		dQ = bP
		dR = h
		goto A
	}
	bR = bQ
	goto aX
aN:
	eL = m.Env.PyObject_GetAttr(m, aH, bU)
	a = m.M
	f = eL
	goto aO
aP:
	aI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eM = m.G17
	if aI != eM {
		goto aY
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if bW <= 1073741823 {
		goto aZ
	}
	v = f
i:
	eZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[105])))
	N = m.Env.PyUnicode_Concat(m, e0, v)
	a = m.M
	if N != 0 {
		goto a0
	}
	af = 429
	ag = v
	goto x
I:
	if 1073741823 < aJ {
		v = am
		goto i
	}
	bY = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bY
	if bY != 0 {
		v = am
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	v = am
	goto i
aY:
	eN = m.G36
	if aI != eN {
		goto a1
	}
	eO = m.G36
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+44))
	eQ = m.T0[eP].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	al = eQ
J:
	if al != 0 {
		goto a2
	}
	aj = f
	ak = 429
	goto g
aZ:
	bX = bW + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bX
	aJ = bX
	am = f
	goto I
a1:
	eR = m.G35
	if aI == eR {
		eS = m.G35
		eT = *(*int32)(unsafe.Add(a, uint32(eS)+44))
		eU = m.T0[eT].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		al = eU
		goto J
	}
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[104])))
	eX = m.Env.PyObject_Format(m, f, eW)
	a = m.M
	al = eX
	goto J
a2:
	eY = *(*int32)(unsafe.Add(a, uint32(f)))
	aJ = eY
	am = al
	goto I
a0:
	bZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bZ {
		goto K
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b0
	if b0 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
K:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = b1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = N
	e1 = m.G10
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	O = Fn11940(m, e2, c+4, -2147483647, b1)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b2 {
		goto L
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b3
	if b3 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
L:
	an = 429
	if O == 0 {
		b = an
		goto a
	}
	aK = 0
	Fn11986(m, O, aK, aK, aK)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b4 {
		b = an
		goto a
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b5
	if b5 != 0 {
		b = an
		goto a
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	b = an
	goto a
aL:
	aN = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ca = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ca {
		d = aN
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = ca + 1
	e7 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	d = e7
a3:
	cb = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[100])))
	aO = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[109])))
	e9 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, e8, aO, e9)
	a = m.M
	if Q == 0 {
		goto a4
	}
	cc = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cc {
		w = Q
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cc + 1
	w = Q
M:
	x = 432
	cf = Fn12166(m, d, w)
	a = m.M
	if cf < 0 {
		k = w
		l = d
		n = x
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cg {
		goto N
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ch
	if ch != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
N:
	if cf == 0 {
		goto a5
	}
	ci = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[100])))
	aP = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[110])))
	fe = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, fd, aP, fe)
	a = m.M
	if R == 0 {
		goto a6
	}
	cj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cj {
		y = R
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cj + 1
	y = R
O:
	cm = Fn12166(m, d, y)
	a = m.M
	if cm < 0 {
		k = y
		l = d
		n = x
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cn {
		goto P
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = co
	if co != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
P:
	if cm != 0 {
		goto a7
	}
a5:
	cp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cp {
		goto j
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cq
	if cq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	fn = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cA = m.Env.PySet_New(m, fn)
	a = m.M
	if cA != 0 {
		goto a8
	}
	b = 435
	goto a
Q:
	k = 0
	l = d
	n = 432
	goto b
a4:
	cd = m.Env.PyErr_Occurred(m)
	a = m.M
	if cd == 0 {
		goto a9
	}
	fa = m.G11
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = m.Env.PyErr_GivenExceptionMatches(m, cd, fb)
	a = m.M
	if fc == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a9:
	ce = Fn11955(m, aO)
	a = m.M
	if ce == 0 {
		goto Q
	}
	w = ce
	goto M
a8:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cA
	cJ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cJ {
		goto R
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = cK
	if cK != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
R:
	cL = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[111])))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[112])))
	if cM < 1 {
		goto S
	}
	fF = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	if fF != 16 {
		goto S
	}
	cN = m.G1
	cO = cM + -1
	*(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[112]))) = cO
	W = *(*int32)(unsafe.Add(a, uint32(cN+1003508+cO<<2)+2168))
	d0 = 0
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = d0
	*(*int64)(unsafe.Add(a, uint32(W))) = d0
	fG = m.Env.PyObject_Init(m, W, aq)
	a = m.M
	m.Env.PyObject_GC_Track(m, W)
	a = m.M
	B = W
ba:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aU
	cT = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cT {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cT + 1
bb:
	fI = m.G2
	X = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[113])))
	fK = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[114])))
	fL = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[115])))
	fM = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[116])))
	fN = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[117])))
	i = Fn12165(m, fJ, fI+7412, fK, B, fL, fM, fN)
	a = m.M
	if i == 0 {
		Y = B
		goto k
	}
	cU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cU {
		goto T
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cV
	if cV != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
T:
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(i)+60)))
	fP = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+60)) = uint8(fP)
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if fO == aV {
		goto bc
	}
	cW = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[118])))
	fR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fS = m.G25
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	if fR == fQ {
		goto bd
	}
	cX = 62585
be:
	m.Env.PyErr_SetString(m, fT, cW+cX)
	a = m.M
	dN = aV
bf:
	av = dN
	aw = i
	ax = 437
	goto z
bg:
	A = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fo = m.G17
	if aR != fo {
		goto bh
	}
	cB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cB {
		E = A
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cB + 1
	fp = *(*int32)(unsafe.Add(a, uint32(e)+20))
	T = fp
l:
	if T != 0 {
		E = T
		goto U
	}
	b = 433
	goto a
a7:
	cr = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[100])))
	aQ = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[119])))
	fj = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, fi, aQ, fj)
	a = m.M
	if S == 0 {
		goto bi
	}
	cs = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cs {
		z = S
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cs + 1
	z = S
V:
	cv = Fn12166(m, d, z)
	a = m.M
	if cv < 0 {
		k = z
		l = d
		n = x
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cw {
		goto W
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cx
	if cx != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
W:
	cy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cy {
		goto X
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cz
	if cz != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
X:
	if cv != 0 {
		goto bg
	}
	goto j
a6:
	ck = m.Env.PyErr_Occurred(m)
	a = m.M
	if ck == 0 {
		goto Y
	}
	ff = m.G11
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = m.Env.PyErr_GivenExceptionMatches(m, ck, fg)
	a = m.M
	if fh != 0 {
		goto bj
	}
	k = 0
	l = d
	n = x
	goto b
Y:
	cl = Fn11955(m, aP)
	a = m.M
	if cl != 0 {
		y = cl
		goto O
	}
	k = 0
	l = d
	n = x
	goto b
bj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
bi:
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct == 0 {
		goto Z
	}
	fk = m.G11
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = m.Env.PyErr_GivenExceptionMatches(m, ct, fl)
	a = m.M
	if fm != 0 {
		goto bk
	}
	k = 0
	l = d
	n = x
	goto b
Z:
	cu = Fn11955(m, aQ)
	a = m.M
	if cu != 0 {
		z = cu
		goto V
	}
	k = 0
	l = d
	n = x
	goto b
bk:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
U:
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[120])))
	U = m.Env.PyUnicode_Concat(m, fC, E)
	a = m.M
	if U != 0 {
		goto bl
	}
	ay = E
	az = 433
	goto av
bh:
	fq = m.G36
	if aR == fq {
		fr = m.G36
		fs = *(*int32)(unsafe.Add(a, uint32(fr)+44))
		ft = m.T0[fs].(func(*base.Module, int32) int32)(m, A)
		a = m.M
		T = ft
		goto l
	}
	fu = m.G35
	if aR == fu {
		fv = m.G35
		fw = *(*int32)(unsafe.Add(a, uint32(fv)+44))
		fx = m.T0[fw].(func(*base.Module, int32) int32)(m, A)
		a = m.M
		T = fx
		goto l
	}
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[104])))
	fA = m.Env.PyObject_Format(m, A, fz)
	a = m.M
	T = fA
	goto l
bl:
	cC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cC {
		goto aa
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cD
	if cD != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aa:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = cE
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = U
	fD = m.G25
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	V = Fn11940(m, fE, c+4, -2147483647, cE)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cF {
		goto ab
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cG
	if cG != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ab:
	ap = 433
	if V == 0 {
		b = ap
		goto a
	}
	aS = 0
	Fn11986(m, V, aS, aS, aS)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cH {
		b = ap
		goto a
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cI
	if cI != 0 {
		b = ap
		goto a
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	b = ap
	goto a
bc:
	as = 0
	fU = m.G5
	fV = Fn11974(m, i, fU, c, as)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(i)+60)) = uint8(as)
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if j == as {
		dN = as
		goto bf
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c1 {
		goto ac
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c2
	if c2 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ac:
	fW = m.G31
	if j == fW {
		goto ad
	}
	fX = m.G30
	if j == fX {
		goto ad
	}
	fY = m.G5
	if j != fY {
		goto bm
	}
ad:
	fZ = m.G31
	c4 = base.B2i32(j == fZ)
bn:
	c5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c5 {
		goto ae
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c6
	if c6 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ae:
	if c4 == 0 {
		goto bo
	}
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	f0 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f1
	at = 438
	f2 = m.G10
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	Z = Fn11940(m, f3, c+4, -2147483647, aW)
	a = m.M
	if Z == aW {
		b = at
		goto a
	}
	aX = 0
	Fn11986(m, Z, aX, aX, aX)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c7 {
		b = at
		goto a
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c8
	if c8 != 0 {
		b = at
		goto a
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	b = at
	goto a
k:
	ar = 437
	cY = m.G1
	Fn11952(m, cY+32735, ar, cY+1743)
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cZ {
		b = ar
		goto a
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c0
	if c0 != 0 {
		b = ar
		goto a
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	b = ar
	goto a
S:
	fH = *(*int32)(unsafe.Add(a, uint32(aq)+152))
	cP = m.T0[fH].(func(*base.Module, int32, int32) int32)(m, aq, 0)
	a = m.M
	if cP != 0 {
		B = cP
		goto ba
	}
	cQ = m.G5
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < cR {
		Y = cQ
		goto k
	}
	cS = m.G5
	*(*int32)(unsafe.Add(a, uint32(cS))) = cR + 1
	Y = cS
	goto k
bd:
	cX = 62613
	goto be
bm:
	c3 = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= c3 {
		c4 = c3
		goto bn
	}
	af = 437
	ag = j
	goto x
bo:
	c9 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[100])))
	aY = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[122])))
	f5 = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, f4, aY, f5)
	a = m.M
	if aa == 0 {
		goto bp
	}
	da = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < da {
		s = aa
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = da + 1
	s = aa
af:
	f9 = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[123])))
	ga = *(*int32)(unsafe.Add(a, uint32(s)+4))
	de = *(*int32)(unsafe.Add(a, uint32(ga)+72))
	if de == 0 {
		goto bq
	}
	gb = m.T0[de].(func(*base.Module, int32, int32) int32)(m, s, dd)
	a = m.M
	t = gb
br:
	if t != 0 {
		goto bs
	}
	aj = s
	ak = 440
	goto g
bp:
	db = m.Env.PyErr_Occurred(m)
	a = m.M
	if db == 0 {
		goto ag
	}
	f6 = m.G11
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = m.Env.PyErr_GivenExceptionMatches(m, db, f7)
	a = m.M
	if f8 != 0 {
		goto bt
	}
	b = 440
	goto a
ag:
	dc = Fn11955(m, aY)
	a = m.M
	if dc != 0 {
		s = dc
		goto af
	}
	b = 440
	goto a
bt:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
bq:
	gc = m.Env.PyObject_GetAttr(m, s, dd)
	a = m.M
	t = gc
	goto br
bs:
	df = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < df {
		goto ah
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dg
	if dg != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ah:
	gd = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ge = m.G43
	if gd == ge {
		goto bu
	}
	F = 0
	ab = t
	dl = -2147483648
	dm = c + 4
bv:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	dn = Fn11940(m, ab, dm, dl, a1)
	a = m.M
	if F == a1 {
		goto m
	}
	do = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < do {
		goto m
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dp
	if dp != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
m:
	dq = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dq {
		goto ai
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dr
	if dr != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ai:
	if dn != 0 {
		goto bw
	}
	b = 440
	goto a
bu:
	aZ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dh {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = dh + 1
bx:
	di = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < di {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = di + 1
by:
	dj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dj {
		goto aj
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dk
	if dk != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aj:
	F = a0
	ab = aZ
	dl = 1
	dm = c
	goto bv
bw:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = dn
	ds = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[100])))
	a2 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[124])))
	gg = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, gf, a2, gg)
	a = m.M
	if ac == 0 {
		goto bz
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dt {
		u = ac
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = dt + 1
	u = ac
ak:
	gk = *(*int32)(unsafe.Add(a, uint32(u)+4))
	gl = m.G43
	if gk == gl {
		goto bA
	}
	G = 0
	ad = u
	dA = -2147483644
	dB = c | 4
bB:
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	gm = *(*int32)(unsafe.Add(a, uint32(e)+8))
	gn = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gn
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = gm
	gr = *(*int64)(unsafe.Add(a, uint32(e)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_rotl(gr, int64(32))
	dC = 0
	ae = Fn11940(m, ad, dB, dA, dC)
	a = m.M
	if G == dC {
		goto n
	}
	dD = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dD {
		goto n
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dE
	if dE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
n:
	dF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dF {
		goto al
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dG
	if dG != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
al:
	dH = 441
	if ae == 0 {
		b = dH
		goto a
	}
	dI = Fn12168(m, l0, ae, c+28)
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dJ {
		goto am
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dK
	if dK != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
am:
	if dI == 1 {
		goto bC
	}
	if dI != 0 {
		b = dH
		goto a
	}
	goto c
bz:
	du = m.Env.PyErr_Occurred(m)
	a = m.M
	if du == 0 {
		goto an
	}
	gh = m.G11
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = m.Env.PyErr_GivenExceptionMatches(m, du, gi)
	a = m.M
	if gj != 0 {
		goto bD
	}
	b = 441
	goto a
an:
	dv = Fn11955(m, a2)
	a = m.M
	if dv != 0 {
		u = dv
		goto ak
	}
	b = 441
	goto a
bD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto an
bA:
	a3 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dw {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = dw + 1
bE:
	dx = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dx {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = dx + 1
bF:
	dy = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dy {
		goto ao
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dz
	if dz != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ao:
	G = a4
	ad = a3
	dA = 5
	dB = c
	goto bB
bC:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if au == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dL = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dL {
		goto o
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dM
	if dM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto p
}
func Fn14541(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bi, fT, b, cs, ct, bj, bk, cu, bl, cv, bm, cw, bn, fU, fV, cx int32
	var au, cy, av, fW, bo, fX, aw, cz, bp, bq, cA, br, cB, ax, cC, ag int32
	var fY, cD, cE, fZ, f0, f1, f, ah, g, t, c, cF, f2, f3, cG, cH int32
	var cI, cJ, cK, ay, bs, f4, cL, k, bt, az, w, l, f5, f6, cM, f7 int32
	var bu, cN, bv, cO, cP, bw, bx, cQ, cR, f8, f9, ga, cS, cT, cU, cV int32
	var x, gb, by, E, gc, cW, bz, cX, bA, cY, gd, aA, h, i, bB, ge int32
	var gf, u, cZ, c0, c1, c2, gg, c3, gh, gi, gj, aB, aC, c4, c5, aD int32
	var c6, c7, c8, c9, da, db, dc, dd, ai, gk, F, y, gl, de, gm, gn int32
	var gp, gq, gr, bC, df, dg, bD, gs, dh, bE, di, gt, gu, bF, gv, aE int32
	var dj, aF, dk, dl, dm, aG, dn, do, dp, dq, dr, ds, dt, du, aH, bG int32
	var gw, dv, aI, dw, dx, dy, dz, dA, dB, dC, dD, dE, aj, gx, gy, dF int32
	var dG, gz, gA, j, dH, gB, gC, dI, dJ, dK, aJ, ak, gD, dL, dM, gE int32
	var bH, aK, aL, aM, dN, aN, e, al, dO, o, G, p, gF, gG, dP, gH int32
	var bI, dQ, bJ, dR, bK, dS, bL, dT, dU, gI, gJ, gK, dV, dW, dX, dY int32
	var dZ, d, d0, d1, gL, gM, d2, d3, aO, d4, gN, d5, bM, d6, d7, am int32
	var gO, gP, gQ, gR, bN, d8, d9, ea, gS, gT, gU, aP, eb, bO, ec, bP int32
	var ed, ee, an, ao, ef, eg, aQ, n, eh, ei, gV, bQ, z, ap, ej, gW int32
	var gX, ek, el, em, en, eo, r, s, ep, eq, er, es, gY, gZ, et, eu int32
	var ev, g0, bR, aR, ew, N, ex, ey, ez, eA, eB, eC, O, v, P, eD int32
	var eE, eF, eG, eH, eI, g1, eJ, eK, g2, g3, g4, Q, R, S, bS, bT int32
	var bU, bV, bW, bX, T, eL, eM, eN, g5, g6, aq, ar, eO, eP, bY, bZ int32
	var eQ, eR, A, H, aS, aT, eS, I, eT, eU, eV, eW, g7, b0, g8, g9 int32
	var eX, eY, eZ, aU, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, b1 int32
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, fb, ce, aV, cf int32
	var cg, ch, ci, cj, ck, cl, fc, fd, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var a4, a5, fe, ff, U, V, W, J, X, Y, Z, K, L, fg, fh, fi int32
	var fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy int32
	var aa, ab, ac, ad, ae, af, fz, cm, a6, cn, co, cp, ha, cq, a7, a8 int32
	var cr, a9, ba, fA, B, q, C, D, fB, fC, fD, fE, bb, fF, fG, bc int32
	var fH, fI, bd, fJ, fK, fL, be, hb, hc, hd, bf, fM, fN, bg, fO, fP int32
	var bh, fQ, fR, fS, as, at int32
	var he, hf int64
	_, _, _, _, _, _ = fY, f1, gR, gU, g4, hd
	bi = 0
	fT = m.G0
	b = fT - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	cs = m.G1
	he = *(*int64)(unsafe.Add(a, uint32(cs)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(cs)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hf
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == bi {
		goto T
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bj < 0 {
		goto p
	}
	if bj == 0 {
		goto T
	}
	switch l2 {
	case 0:
		goto U
	case 1:
		goto V
	case 2:
		goto W
	case 3:
		goto aI
	default:
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ag + 80562
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ag + 30796
	fY = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aK
	}
	cD = ag + 6360
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cD
	if l2 < 2 {
		goto aM
	}
	cE = 3
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cE
	fZ = m.G10
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = m.Env.PyErr_Format(m, f0, ag+124823, b)
	a = m.M
d:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bg == 0 {
		goto q
	}
	fO = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fO {
		goto q
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fP
	if fP != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
q:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bh == 0 {
		goto r
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fQ {
		goto r
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fR
	if fR != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
r:
	fS = m.G1
	Fn14474(m, fS+80557, 180, fS+760)
	a = m.M
	as = b
	at = 0
e:
	m.G0 = as + 144
	return at
p:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bf == 0 {
		goto d
	}
	fM = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fM {
		goto d
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fN
	if fN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	goto d
X:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = fL
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	be = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = be + 80562
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = be + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = be + 30796
	hb = m.G10
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = m.Env.PyErr_Format(m, hc, be+124823, b+80)
	a = m.M
	goto p
b:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+132))
	g = *(*int32)(unsafe.Add(a, uint32(b)+128))
	t = 0
	c = m.Env.PyList_New(m, t)
	a = m.M
	if c != 0 {
		goto aO
	}
	e3 = 0
	e4 = 181
aP:
	e5 = 0
	aa = e5
	ab = e3
	ac = e5
	ad = b
	ae = t
	af = e4
c:
	fz = m.G1
	Fn14474(m, fz+80557, af, fz+760)
	a = m.M
	cm = aa
	a6 = ab
	cn = ac
	co = ad
	cp = ae
aQ:
	if a6 != 0 {
		goto aR
	}
	B = cm
	q = co
	C = cp
	D = cn
f:
	if D == 0 {
		goto s
	}
	fB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fB {
		goto s
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fC
	if fC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
s:
	if B == 0 {
		goto t
	}
	fD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fD {
		goto t
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fE
	if fE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	bb = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if bb == 0 {
		goto u
	}
	fF = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fF {
		goto u
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fG
	if fG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
u:
	bc = *(*int32)(unsafe.Add(a, uint32(q)+132))
	if bc == 0 {
		goto v
	}
	fH = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fH {
		goto v
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fI
	if fI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
v:
	bd = *(*int32)(unsafe.Add(a, uint32(q)+136))
	if bd == 0 {
		as = q
		at = C
		goto e
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fJ {
		as = q
		at = C
		goto e
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fK
	if fK != 0 {
		as = q
		at = C
		goto e
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	as = q
	at = C
	goto e
T:
	switch l2 + -2 {
	case 0:
		bp = bi
		goto Y
	case 1:
		goto aS
	default:
		goto aJ
	}
U:
	bn = 0
	fU = m.G1
	fV = Fn14522(m, l3, l1+l2<<2, b+112, bn, b+128, l2, bj, fU+80562, bn)
	a = m.M
	if fV < bn {
		goto p
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cx != 0 {
		av = cx
		goto aT
	}
	au = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cy {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = cy + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = au
	av = au
aT:
	if 1 < uint32(l2) {
		f = av
		goto b
	}
	fW = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if fW == 0 {
		fL = l2
		goto X
	}
	bo = l2 + 1
	if bo == 2 {
		f = av
		goto b
	}
	fX = *(*int32)(unsafe.Add(a, uint32(b+128+bo<<2)))
	if fX == 0 {
		fL = bo
		goto X
	}
	f = av
	goto b
V:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	cw = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cw {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cw + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bm
	goto U
W:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cv {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cv + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bl
	goto V
aI:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cu {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = cu + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bk
	goto W
Y:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cA {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cA + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	cB = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cB {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cB + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = br
	if bp != 0 {
		f = bp
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cC {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cC + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ax
	f = ax
	goto b
aS:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cz {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = cz + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aw
	bp = aw
	goto Y
aK:
	cD = ag + 7330
	goto aL
aM:
	cE = 2
	goto aN
Z:
	if 1073741823 < cq {
		B = a7
		q = a8
		C = a9
		D = ba
		goto f
	}
	fA = cq + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = fA
	if fA != 0 {
		B = a7
		q = a8
		C = a9
		D = ba
		goto f
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
	B = a7
	q = a8
	C = a9
	D = ba
	goto f
aa:
	aa = fw
	ab = ft
	ac = fu
	ad = fv
	ae = fx
	af = fy
	goto c
ab:
	ft = Z
	fu = U
	fv = V
	fw = W
	fx = X
	fy = Y
	goto aa
ac:
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
	ft = fm
	fu = fn
	fv = fo
	fw = fp
	fx = fr
	fy = fs
	goto aa
g:
	if K == 0 {
		goto w
	}
	fg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fg {
		goto w
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fh
	if fh != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
w:
	if L == 0 {
		goto x
	}
	fi = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fi {
		goto x
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fj
	if fj != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
x:
	if J == 0 {
		goto ab
	}
	fk = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fk {
		goto ab
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fl
	if fl != 0 {
		aa = W
		ab = Z
		ac = U
		ad = V
		ae = X
		af = Y
		goto c
	}
	fm = Z
	fn = U
	fo = V
	fp = W
	fq = J
	fr = X
	fs = Y
	goto ac
ad:
	fe = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fe {
		U = aX
		V = aY
		W = aZ
		J = a0
		X = a1
		Y = a2
		Z = a3
		K = a4
		L = a5
		goto g
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ff
	if ff != 0 {
		U = aX
		V = aY
		W = aZ
		J = a0
		X = a1
		Y = a2
		Z = a3
		K = a4
		L = a5
		goto g
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	U = aX
	V = aY
	W = aZ
	J = a0
	X = a1
	Y = a2
	Z = a3
	K = a4
	L = a5
	goto g
ae:
	fc = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fc {
		goto af
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fd
	if fd != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
af:
	if ce == 0 {
		U = cf
		V = b
		W = cg
		J = ch
		X = t
		Y = ci
		Z = cj
		K = ck
		L = cl
		goto g
	}
	aW = ce
	aX = cf
	aY = b
	aZ = cg
	a0 = ch
	a1 = t
	a2 = ci
	a3 = cj
	a4 = ck
	a5 = cl
	goto ad
y:
	fb = 0
	ce = b7
	aV = b8
	cf = b9
	cg = ca
	ch = fb
	ci = cb
	cj = cc
	ck = cd
	cl = fb
	goto ae
z:
	b7 = b1
	b8 = b2
	b9 = b3
	ca = b4
	cb = b5
	cc = b6
	cd = 0
	goto y
ag:
	fa = 0
	b1 = e7
	b2 = c
	b3 = fa
	b4 = fa
	b5 = e8
	b6 = e9
	goto z
A:
	e6 = 0
	b7 = k
	b8 = c
	b9 = e6
	ca = e6
	cb = 181
	cc = 0
	cd = e0
	goto y
aO:
	cF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f2 = m.G20
	if cF == f2 {
		goto a2
	}
	f3 = m.G21
	if cF != f3 {
		goto a3
	}
a2:
	cG = 0
	cH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cH {
		k = g
		bt = cG
		az = cG
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cH + 1
	cI = 0
	k = g
	bt = cI
	az = cI
ah:
	w = bt
	l = 0
ai:
	if az != 0 {
		goto a4
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f6 = m.G20
	cM = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if f5 != f6 {
		goto a5
	}
	if cM <= w {
		goto h
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(f7+w<<2)))
	cN = *(*int32)(unsafe.Add(a, uint32(bu)))
	if cN < 1073741824 {
		cP = cN
		bw = bu
		goto aj
	}
	bx = bu
ak:
	bX = w + 1
	T = bx
a6:
	if l == 0 {
		goto B
	}
	eL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eL {
		goto B
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eM
	if eM != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	eN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eN {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eN + 1
a7:
	g5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g6 = m.G43
	if g5 == g6 {
		goto a8
	}
	A = 0
	H = f
	aS = -2147483646
	aT = b + 116
C:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	eS = 0
	I = Fn14476(m, H, aT, aS, eS)
	a = m.M
	if A == eS {
		goto D
	}
	eT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eT {
		goto D
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eU
	if eU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	eV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eV {
		goto al
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eW
	if eW != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
al:
	if I == 0 {
		eZ = T
		goto am
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g7 <= b0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b0 + 1
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(g8+b0<<2))) = I
	w = bX
	l = T
	goto ai
a3:
	cJ = 181
	cK = 0
	ay = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if ay == 0 {
		bs = 0
		b1 = bs
		b2 = c
		b3 = bs
		b4 = bs
		b5 = cJ
		b6 = cK
		goto z
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(f4)+112))
	if cL == 0 {
		e7 = ay
		e8 = cJ
		e9 = cK
		goto ag
	}
	k = ay
	bt = -1
	az = cL
	goto ah
an:
	e1 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < e1 {
		goto A
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = e2
	if e2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	goto A
am:
	aU = eZ
	e0 = 0
	goto an
i:
	cm = da
	a6 = c
	cn = 0
	co = b
	cp = aB
	goto aQ
E:
	b1 = bS
	b2 = bV
	b3 = bT
	b4 = bU
	b5 = bW
	b6 = c
	goto z
a:
	b7 = Q
	b8 = e
	b9 = p
	ca = o
	cb = R
	cc = c
	cd = S
	goto y
ao:
	eG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eG {
		goto ap
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eH
	if eH != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ap:
	eI = 0
	g1 = Fn14544(m)
	a = m.M
	if g1 != 0 {
		Q = eI
		R = aQ
		S = z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eF
	eJ = m.G1
	if z != 0 {
		goto ba
	}
	eK = 30796
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eJ + eK
	g2 = m.G25
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_Format(m, g3, eJ+60307, b+64)
	a = m.M
	Q = eI
	R = aQ
	S = z
	goto a
bc:
	e7 = k
	e8 = 181
	e9 = c3
	goto ag
j:
	ai = *(*int32)(unsafe.Add(a, uint32(x)+88))
	gk = m.G54
	if ai == 0 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	y = *(*int32)(unsafe.Add(a, uint32(gk)))
	if F != y {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(x)+88)) = 0
	aF = ai
be:
	dk = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dk {
		goto F
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dl
	if dl != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
F:
	dm = *(*int32)(unsafe.Add(a, uint32(x)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = aA
	if aG == 0 {
		goto G
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dn {
		goto G
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = do
	if do != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
G:
	if h == 0 {
		goto H
	}
	dp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dp {
		goto H
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dq
	if dq != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	if i == 0 {
		goto I
	}
	dr = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dr {
		goto I
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ds
	if ds != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	dt = b + 116
	du = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[127])))
	bG = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[128])))
	if bG != gw {
		goto bf
	}
	dF = 24
bg:
	dG = *(*int32)(unsafe.Add(a, uint32(aH+dF)))
	if dG == 0 {
		goto aq
	}
	gz = m.T0[dG].(func(*base.Module, int32, int32, int32, int32) int32)(m, aH, dt, -2147483646, 0)
	a = m.M
	j = gz
bh:
	if j != 0 {
		goto bi
	}
	e3 = c
	e4 = 188
	goto aP
J:
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if aB == 0 {
		goto bj
	}
	if 1073741823 < aC {
		goto ar
	}
	c4 = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c4
	if c4 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ar:
	c5 = *(*int32)(unsafe.Add(a, uint32(x)+92))
	aD = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = aA
	if aD == 0 {
		goto K
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < c6 {
		goto K
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = c7
	if c7 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
K:
	if h == 0 {
		goto L
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c8 {
		goto L
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c9
	if c9 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	da = 0
	if i == da {
		goto i
	}
	db = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < db {
		goto i
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dc
	if dc != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto i
as:
	if c0 == 0 {
		goto at
	}
	gh = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	if gh == 0 {
		goto at
	}
	gi = Fn14531(m, ah, u)
	a = m.M
	aB = gi
	goto J
bk:
	c3 = 0
	if l == c3 {
		goto bc
	}
	eZ = l
	goto am
h:
	cS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cS {
		goto au
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cT
	if cT != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
au:
	if l == 0 {
		goto M
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cU {
		goto M
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cV
	if cV != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	x = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gb = *(*int32)(unsafe.Add(a, uint32(x)+92))
	by = gb
bl:
	E = *(*int32)(unsafe.Add(a, uint32(by)))
	if E == 0 {
		goto bm
	}
	gc = m.G5
	if E != gc {
		goto bn
	}
bm:
	cW = *(*int32)(unsafe.Add(a, uint32(by)+4))
	if cW != 0 {
		by = cW
		goto bl
	}
	bz = 0
	aA = bz
	h = bz
	i = bz
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bB
	ge = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[129])))
	u = Fn14476(m, gf, b+116, -2147483647, bB)
	a = m.M
	if u == bB {
		goto j
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+52))
	c1 = *(*int32)(unsafe.Add(a, uint32(cZ)+56))
	if c1 == 0 {
		goto as
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	if c2 == 0 {
		goto as
	}
	gg = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, ah, u)
	a = m.M
	aB = gg
	goto J
a4:
	cQ = m.T0[az].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if cQ != 0 {
		bX = w
		T = cQ
		goto a6
	}
	cR = m.Env.PyErr_Occurred(m)
	a = m.M
	if cR == 0 {
		goto h
	}
	f8 = m.G22
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = Fn14538(m, cR, f9)
	a = m.M
	if ga == 0 {
		goto bk
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
aj:
	*(*int32)(unsafe.Add(a, uint32(bw))) = cP + 1
	bx = bw
	goto ak
a5:
	if cM <= w {
		goto h
	}
	bv = *(*int32)(unsafe.Add(a, uint32(k+16+w<<2)))
	cO = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cO {
		bx = bv
		goto ak
	}
	cP = cO
	bw = bv
	goto aj
bn:
	cX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cX {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cX + 1
bp:
	bA = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cY {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cY + 1
bq:
	gd = m.Env.PyException_GetTraceback(m, E)
	a = m.M
	aA = E
	h = bA
	i = gd
	goto bo
at:
	gj = Fn14532(m, ah, u)
	a = m.M
	aB = gj
	goto J
bj:
	if 1073741823 < aC {
		goto j
	}
	dd = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dd
	if dd != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto j
aq:
	gA = m.Env.PyObject_VectorcallDict(m, aH, dt, int32(-2147483646), int32(0))
	a = m.M
	j = gA
	goto bh
bf:
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+85)))
	if gx&8 == 0 {
		goto aq
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bG)+28))
	dF = gy
	goto bg
k:
	dv = *(*int32)(unsafe.Add(a, uint32(x)+92))
	aI = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = aA
	if aI == 0 {
		goto N
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dw {
		goto N
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dx
	if dx != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
N:
	if h == 0 {
		goto O
	}
	dy = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dy {
		goto O
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dz
	if dz != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
O:
	dA = 185
	dB = 0
	if i != 0 {
		goto br
	}
	aa = 0
	ab = c
	ac = dB
	ad = b
	ae = t
	af = dA
	goto c
bd:
	gl = *(*int32)(unsafe.Add(a, uint32(y)+4))
	de = *(*int32)(unsafe.Add(a, uint32(gl)+84))
	if de&67108864 == 0 {
		goto bs
	}
	gm = Fn14542(m, F, y)
	a = m.M
	bF = gm
av:
	if bF == 0 {
		goto k
	}
	gv = *(*int32)(unsafe.Add(a, uint32(x)+88))
	aE = gv
aw:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(x)+88)) = dj
	if aE == dj {
		goto F
	}
	aF = aE
	goto be
bs:
	gn = *(*int32)(unsafe.Add(a, uint32(F)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+84))
	if -1 < gp {
		goto l
	}
	if -1 < de {
		goto l
	}
	gq = *(*int32)(unsafe.Add(a, uint32(F)+84))
	if gq&1073741824 == 0 {
		goto l
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(y)+87)))
	if gr&64 == 0 {
		goto l
	}
	bC = *(*int32)(unsafe.Add(a, uint32(F)+172))
	if bC == 0 {
		goto bt
	}
	df = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	if df < 1 {
		goto k
	}
	dg = df
	bD = bC + 16
bu:
	gs = *(*int32)(unsafe.Add(a, uint32(bD)))
	if gs == y {
		aE = ai
		goto aw
	}
	dh = dg + -1
	if dh == 0 {
		goto k
	}
	dg = dh
	bD = bD + 4
	goto bu
l:
	gu = m.Env.PyErr_GivenExceptionMatches(m, F, y)
	a = m.M
	bF = gu
	goto av
bt:
	bE = F
bv:
	if bE == 0 {
		goto bw
	}
	di = *(*int32)(unsafe.Add(a, uint32(bE)+128))
	if di != y {
		bE = di
		goto bv
	}
	aE = ai
	goto aw
bw:
	gt = m.G14
	bF = base.B2i32(y == gt)
	goto av
br:
	dC = *(*int32)(unsafe.Add(a, uint32(i)))
	if !(dC <= 1073741823) {
		aa = 0
		ab = c
		ac = dB
		ad = b
		ae = t
		af = dA
		goto c
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dD
	dE = 185
	aj = 0
	if dD == aj {
		fm = c
		fn = aj
		fo = b
		fp = aj
		fq = i
		fr = t
		fs = dE
		goto ac
	}
	aa = aj
	ab = c
	ac = aj
	ad = b
	ae = t
	af = dE
	goto c
bi:
	dH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gB = m.G20
	if dH == gB {
		goto bx
	}
	gC = m.G21
	if dH != gC {
		goto by
	}
bx:
	dI = *(*int32)(unsafe.Add(a, uint32(j)))
	if dI <= 1073741823 {
		goto bz
	}
	aN = 0
	e = j
	al = 0
P:
	dO = 0
	o = dO
	G = aN
	p = dO
bA:
	if al != 0 {
		goto bB
	}
	gF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gG = m.G20
	dP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if gF != gG {
		goto bC
	}
	if dP <= G {
		goto m
	}
	gH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(gH+G<<2)))
	dQ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if dQ < 1073741824 {
		bK = bI
		dS = dQ
		goto ax
	}
	bL = bI
ay:
	d = bL
	d0 = G + 1
bD:
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gL = m.G21
	if d1 == gL {
		goto bE
	}
	gM = m.G20
	if d1 != gM {
		goto bF
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if d2 != 2 {
		am = d2
		goto az
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < d4 {
		d5 = d3
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = d4 + 1
	gN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	d5 = gN
bG:
	bM = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if d6 <= 1073741823 {
		bP = bM
		ed = aO
		ee = d6
		goto aA
	}
	an = bM
	ao = aO
aB:
	ef = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ef {
		r = an
		s = ao
		goto n
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eg
	if eg == 0 {
		em = d
		en = an
		eo = ao
		goto aC
	}
	r = an
	s = ao
n:
	if p == 0 {
		goto Q
	}
	ep = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ep {
		goto Q
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eq
	if eq != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Q:
	if o == 0 {
		goto R
	}
	er = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < er {
		goto R
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = es
	if es != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
R:
	if s == r {
		o = r
		G = d0
		p = s
		goto bA
	}
	gY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gZ = m.G21
	if gY != gZ {
		goto bH
	}
	et = *(*int32)(unsafe.Add(a, uint32(c)))
	if et <= 1073741823 {
		goto bI
	}
	N = c
S:
	ex = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ex {
		O = r
		v = N
		P = s
		goto o
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ey
	if ey != 0 {
		O = r
		v = N
		P = s
		goto o
	}
	ez = r
	eA = e
	eB = N
	eC = s
bJ:
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
	O = ez
	v = eB
	P = eC
o:
	eD = *(*int32)(unsafe.Add(a, uint32(v)))
	if eD <= 1073741823 {
		goto bK
	}
	B = O
	q = b
	C = v
	D = P
	goto f
aD:
	if 1073741823 < bH {
		aN = aK
		e = aL
		al = aM
		goto P
	}
	dN = bH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dN
	if dN != 0 {
		aN = aK
		e = aL
		al = aM
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aN = aK
	e = aL
	al = aM
	goto P
by:
	aJ = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if aJ != 0 {
		goto bL
	}
	ak = 0
	aW = j
	aX = ak
	aY = b
	aZ = ak
	a0 = ak
	a1 = t
	a2 = 188
	a3 = c
	a4 = ak
	a5 = ak
	goto ad
bz:
	dJ = dI + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = dJ
	dK = 0
	bH = dJ
	aK = dK
	aL = j
	aM = dK
	goto aD
bL:
	gD = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(gD)+112))
	if dL == 0 {
		dM = 0
		bS = j
		bT = dM
		bU = dM
		bV = aJ
		bW = 188
		goto E
	}
	gE = *(*int32)(unsafe.Add(a, uint32(j)))
	bH = gE
	aK = -1
	aL = aJ
	aM = dL
	goto aD
m:
	dV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dV {
		goto aE
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dW
	if dW != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aE:
	dX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dX {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dX + 1
bM:
	dY = *(*int32)(unsafe.Add(a, uint32(c)))
	if dY <= 1073741823 {
		goto bN
	}
	O = o
	v = g
	P = p
	goto o
bB:
	dT = m.T0[al].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if dT != 0 {
		d = dT
		d0 = G
		goto bD
	}
	dU = m.Env.PyErr_Occurred(m)
	a = m.M
	if dU == 0 {
		goto m
	}
	gI = m.G22
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = Fn14538(m, dU, gJ)
	a = m.M
	if gK != 0 {
		goto bO
	}
	bS = 0
	bT = p
	bU = o
	bV = e
	bW = 188
	goto E
ax:
	*(*int32)(unsafe.Add(a, uint32(bK))) = dS + 1
	bL = bK
	goto ay
bC:
	if dP <= G {
		goto m
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e+16+G<<2)))
	dR = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < dR {
		bL = bJ
		goto ay
	}
	bK = bJ
	dS = dR
	goto ax
bO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
bN:
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dZ
	if dZ != 0 {
		O = o
		v = g
		P = p
		goto o
	}
	ez = o
	eA = c
	eB = g
	eC = p
	goto bJ
aC:
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
	r = en
	s = eo
	goto n
bF:
	aQ = 188
	n = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if n != 0 {
		goto bP
	}
	Q = d
	R = aQ
	S = 0
	goto a
aA:
	*(*int32)(unsafe.Add(a, uint32(bP))) = ee + 1
	an = bP
	ao = ed
	goto aB
bQ:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eb = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eb {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = eb + 1
bR:
	bO = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ec = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741824 <= ec {
		an = bO
		ao = aP
		goto aB
	}
	bP = bO
	ed = aP
	ee = ec
	goto aA
az:
	if am < 3 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	gO = m.G1
	gP = m.G25
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = m.Env.PyErr_Format(m, gQ, gO+124907, b+32)
	a = m.M
	Q = d
	R = 188
	S = 0
	goto a
bE:
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if d7 == 2 {
		goto bQ
	}
	am = d7
	goto az
bS:
	bN = 0
	d8 = 188
	if am < bN {
		Q = d
		R = d8
		S = bN
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = am
	d9 = m.G1
	if am == 1 {
		goto bT
	}
	ea = 30796
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d9 + ea
	gS = m.G25
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_Format(m, gT, d9+60307, b+48)
	a = m.M
	Q = d
	R = d8
	S = bN
	goto a
bT:
	ea = 125401
	goto bU
bP:
	eh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eh {
		goto aF
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ei
	if ei != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aF:
	gV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(gV)+112))
	z = m.T0[bQ].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if z == 0 {
		eF = 0
		goto ao
	}
	ap = m.T0[bQ].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if ap == 0 {
		eF = 1
		goto ao
	}
	ej = 0
	gW = m.T0[bQ].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	gX = Fn14543(m, gW)
	a = m.M
	if !(ej <= gX) {
		ce = ej
		aV = e
		cf = p
		cg = o
		ch = ap
		ci = aQ
		cj = c
		ck = z
		cl = n
		goto ae
	}
	ek = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ek {
		r = ap
		s = z
		goto n
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = el
	if el != 0 {
		r = ap
		s = z
		goto n
	}
	em = n
	en = ap
	eo = z
	goto aC
aG:
	if 1073741823 < bR {
		N = aR
		goto S
	}
	ew = bR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ew
	if ew != 0 {
		N = aR
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	N = aR
	goto S
bH:
	ev = m.Env.PySequence_Tuple(m, c)
	a = m.M
	if ev != 0 {
		goto bV
	}
	bS = 0
	bT = s
	bU = r
	bV = e
	bW = 190
	goto E
bI:
	eu = et + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = eu
	bR = eu
	aR = c
	goto aG
bV:
	g0 = *(*int32)(unsafe.Add(a, uint32(c)))
	bR = g0
	aR = ev
	goto aG
bK:
	eE = eD + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = eE
	cq = eE
	a7 = O
	a8 = b
	cr = v
	a9 = v
	ba = P
	goto Z
ba:
	eK = 125401
	goto bb
a8:
	aq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+12))
	eO = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eO {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = eO + 1
bW:
	eP = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eP {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = eP + 1
bX:
	bY = 3
	bZ = b + 112
	eQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eQ {
		A = ar
		H = aq
		aS = bY
		aT = bZ
		goto C
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eR
	if eR != 0 {
		A = ar
		H = aq
		aS = bY
		aT = bZ
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	A = ar
	H = aq
	aS = bY
	aT = bZ
	goto C
a9:
	g9 = m.Env.PyList_Append(m, c, I)
	a = m.M
	eX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eX {
		goto aH
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eY
	if eY != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aH:
	if g9 == 0 {
		w = bX
		l = T
		goto ai
	}
	aU = T
	e0 = I
	goto an
aR:
	ha = *(*int32)(unsafe.Add(a, uint32(a6)))
	cq = ha
	a7 = cm
	a8 = co
	cr = a6
	a9 = cp
	ba = cn
	goto Z
}
