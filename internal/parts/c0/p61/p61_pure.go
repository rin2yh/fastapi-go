//go:build !arm64 && !amd64

package p61

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p60"
	"unsafe"
)

func Fn588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = at + 93799
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = at + 30434
	eQ = m.G10
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = m.Env.PyErr_Format(m, eR, at+123345, b)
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
	Fn388(m, eu+93788, 504, eu+2422)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aP + 93799
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aP + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aP + 30434
	gs = m.G10
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = m.Env.PyErr_Format(m, gt, aP+123345, b+32)
	a = m.M
	goto n
j:
	eT = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(b)+100))
	av = *(*int32)(unsafe.Add(a, uint32(b)+96))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[4])))
	bP = Fn400(m, av, eU)
	a = m.M
	if 0 <= bP {
		goto aw
	}
	am = 517
k:
	ec = m.G1
	Fn388(m, ec+93788, am, ec+2422)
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
	eF = Fn524(m, l3, l1+l2<<2, b+64, aY, b+96, l2, aV, eE+93799, aY)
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
	bQ = Fn589(m, bO, eW)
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
	Fn388(m, dX+93788, bq, dX+2422)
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
	bU = Fn410(m, a2)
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
	y = Fn399(m, S, b3, b4)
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
	K = Fn399(m, U, ck, cl)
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
	e = Fn572(m, K, au, cq)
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
	Fn388(m, dU+93788, h, dU+2422)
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
	cc = Fn410(m, a5)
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
	q = Fn394(m, y, e, cz)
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
	dE = Fn575(m, Q, bO)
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
	Fn401(m, gq, bo, bo)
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
	s = Fn590(m, y, e, dg)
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
	r = Fn590(m, y, e, ay)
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
	cM = Fn546(m, c, fw, V)
	a = m.M
	if cM < V {
		goto ai
	}
	if cM != 0 {
		goto bu
	}
	fx = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[9])))
	cN = Fn546(m, c, fy, 1)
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
	Fn401(m, fA, aA, aA)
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
	c = Fn591(m, d, f)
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
	u = Fn399(m, X, c4, c5)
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
	cV = Fn423(m, fF)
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
	cZ = Fn410(m, bb)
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
	db = Fn573(m, av, u)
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
	N = Fn567(m, u, gd, 10, 0)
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
	dv = Fn574(m, av, N)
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
func Fn766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 64796
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 30434
	eh = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aD
	}
	bg = R + 6331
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
	ek = m.Env.PyErr_Format(m, ej, R+123345, b)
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
	Fn388(m, d7+64777, 3515, d7+2422)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar + 64796
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar + 30434
	fS = m.G10
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_Format(m, fT, ar+123345, b+32)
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
	bQ = Fn399(m, W, bN, bO)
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
	Fn388(m, dH+64777, n, dH+2422)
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
	ea = Fn524(m, l3, l1+l2<<2, b+64, aA, b+80, l2, aw, d9+64796, aA)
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
	bg = R + 7301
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
	bn = Fn410(m, aF)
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
	bI = Fn410(m, aH)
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
	cA = Fn423(m, fh)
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
	cE = Fn423(m, fm)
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
	cM = Fn423(m, fu)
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
	cQ = Fn423(m, fz)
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
	dg = Fn546(m, z, fL, aV)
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
	do = Fn546(m, I, fP, -1)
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
func Fn767(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 64850
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 30434
	eh = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aD
	}
	bg = R + 6331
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
	ek = m.Env.PyErr_Format(m, ej, R+123345, b)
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
	Fn388(m, d7+64831, 3545, d7+2422)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar + 64850
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar + 30434
	fS = m.G10
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_Format(m, fT, ar+123345, b+32)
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
	bQ = Fn399(m, W, bN, bO)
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
	Fn388(m, dH+64831, n, dH+2422)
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
	ea = Fn524(m, l3, l1+l2<<2, b+64, aA, b+80, l2, aw, d9+64850, aA)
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
	bg = R + 7301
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
	bn = Fn410(m, aF)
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
	bI = Fn410(m, aH)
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
	cA = Fn423(m, fh)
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
	cE = Fn423(m, fm)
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
	cM = Fn423(m, fu)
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
	cQ = Fn423(m, fz)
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
	dg = Fn546(m, z, fL, aV)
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
	do = Fn546(m, I, fP, -1)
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
func Fn796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	gm = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[29])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ar + 59243
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar + 30434
	ee = m.G10
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_Format(m, ef, ar+123345, b)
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
	Fn388(m, d9+59224, 4005, d9+2422)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aT + 59243
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aT + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aT + 30434
	gj = m.G10
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = m.Env.PyErr_Format(m, gk, aT+123345, b+32)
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
	bf = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[30])))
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
	V = Fn399(m, ex, b+100, -2147483647)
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
	Fn401(m, V, bL, bL)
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
	Fn388(m, dO+59224, c, dO+2422)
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
	ei = Fn524(m, l3, bs, b+96, bb, b+64, l2, aq, eh+59243, bb)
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
	ed = Fn524(m, l3, bs, b+96, a5, b+64, l2, aq, ec+59243, a5)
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
	W = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[31])))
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
	bW = Fn559(m, u, e)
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
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[32])))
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
	O = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[33])))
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
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[34])))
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
	ab = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[35])))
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
	co = Fn573(m, u, f)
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
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[36])))
	eL = *(*int32)(unsafe.Add(a, uint32(at)+4))
	eM = m.G17
	if eL == eM {
		i = at
		goto a0
	}
	bX = Fn797(m, at, eK)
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
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[36])))
	eP = *(*int32)(unsafe.Add(a, uint32(au)+4))
	eQ = m.G17
	if eP == eQ {
		h = au
		goto a1
	}
	bY = Fn797(m, au, eO)
	a = m.M
	if bY == 0 {
		goto Q
	}
	h = bY
a1:
	eR = m.G1
	eS = Fn798(m, e)
	a = m.M
	eT = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[32])))
	j = Fn797(m, eS, eT)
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
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[36])))
	eW = *(*int32)(unsafe.Add(a, uint32(av)+4))
	eX = m.G17
	if eW == eX {
		x = av
		goto a2
	}
	bZ = Fn797(m, av, eV)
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
	eY = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[39])))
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
	Z = Fn551(m, b+96, Y, e1+e2+e3+e4+23, b1<<(uint(aw)%32)>>(uint(ax)%32)+int32(uint32(b1)>>(uint(ay)%32))&Y|(b0<<(uint(aw)%32)>>(uint(ax)%32)+int32(uint32(b0)>>(uint(ay)%32))&Y)|(b2<<(uint(aw)%32)>>(uint(ax)%32)+int32(uint32(b2)>>(uint(ay)%32))&Y)|(b3<<(uint(aw)%32)>>(uint(ax)%32)+int32(uint32(b3)>>(uint(ay)%32))&Y))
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
	aa = Fn399(m, e6, b+92, -2147483647)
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
	Fn401(m, aa, ce, ce)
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
	cL = Fn573(m, u, f)
	a = m.M
	if cL < 0 {
		c = cK
		goto a
	}
	if cL != 0 {
		goto a4
	}
	cM = Fn559(m, u, e)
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
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[36])))
	fI = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	fJ = m.G17
	if fI == fJ {
		d = aH
		goto a5
	}
	cO = Fn797(m, aH, fH)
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
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[36])))
	fk = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	fl = m.G17
	if fk == fl {
		k = aA
		goto ba
	}
	cp = Fn797(m, aA, fj)
	a = m.M
	if cp == 0 {
		c = az
		goto a
	}
	k = cp
ba:
	fm = m.G1
	aB = 0
	fn = Fn798(m, f)
	a = m.M
	fo = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[32])))
	l = Fn797(m, fn, fo)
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
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[36])))
	fr = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	fs = m.G17
	if fr == fs {
		n = aC
		goto bb
	}
	cq = Fn797(m, aC, fq)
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
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[36])))
	fv = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	fw = m.G17
	if fv == fw {
		y = aD
		goto bc
	}
	cr = Fn797(m, aD, fu)
	a = m.M
	if cr == 0 {
		P = n
		Q = aB
		goto n
	}
	y = cr
bc:
	bm = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[39])))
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
	ad = Fn551(m, b+96, ac, fA+fB+fC+fD+23, ct<<(uint(aE)%32)>>(uint(aF)%32)+int32(uint32(ct)>>(uint(aG)%32))&ac|(cs<<(uint(aE)%32)>>(uint(aF)%32)+int32(uint32(cs)>>(uint(aG)%32))&ac)|(cu<<(uint(aE)%32)>>(uint(aF)%32)+int32(uint32(cu)>>(uint(aG)%32))&ac)|(cv<<(uint(aE)%32)>>(uint(aF)%32)+int32(uint32(cv)>>(uint(aG)%32))&ac))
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
	ae = Fn399(m, fF, b+92, -2147483647)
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
	Fn401(m, ae, cG, cG)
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
	cT = Fn799(m, aI)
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
	m.Env.PyErr_SetString(m, fQ, fO+88730)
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
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[32])))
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
	c5 = Fn799(m, aJ)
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
	m.Env.PyErr_SetString(m, f2, f0+88730)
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
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[36])))
	f7 = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	f8 = m.G17
	if f7 == f8 {
		z = aL
		goto bf
	}
	da = Fn797(m, aL, f6)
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
	f9 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[40])))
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
	ag = Fn551(m, b+96, af, gc+gd+ge+gf+22, dc<<(uint(aM)%32)>>(uint(aN)%32)+int32(uint32(dc)>>(uint(aO)%32))&af|(db<<(uint(aM)%32)>>(uint(aN)%32)+int32(uint32(db)>>(uint(aO)%32))&af)|(dd<<(uint(aM)%32)>>(uint(aN)%32)+int32(uint32(dd)>>(uint(aO)%32))&af)|(de<<(uint(aM)%32)>>(uint(aN)%32)+int32(uint32(de)>>(uint(aO)%32))&af))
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
	ah = Fn399(m, gh, b+92, -2147483647)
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
	Fn401(m, ah, dq, dq)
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
func Fn4359(m *base.Module) int32 {
	a := m.M
	var bc, b, ae, c, B, bd, be, bf, bg, bh, bi, af, ag, W, bj, bk int32
	var bl, bm, ah, r, bn, bo, bp, bq, br, bs, ai, C, bt, bu, bv, bw int32
	var bx, by, aj, ak, X, bz, bA, bB, bC, al, s, bD, bE, bF, bG, bH int32
	var bI, am, O, bJ, bK, bL, bM, bN, an, P, bO, bP, bQ, bR, bS, ao int32
	var t, bT, bU, bV, bW, bX, bY, bZ, ap, aq, Y, b0, b1, b2, b3, ar int32
	var D, b4, b5, b6, b7, b8, b9, as, E, ca, cb, cc, cd, ce, cf, at int32
	var Q, cg, ch, ci, cj, ck, au, R, cl, cm, cn, co, cp, av, F, cq int32
	var cr, cs, ct, cu, cv, aw, G, cw, cx, cy, cz, cA, cB, ax, u, cC int32
	var cD, cE, cF, cG, cH, cI, ay, S, cJ, cK, cL, cM, cN, az, H, cO int32
	var cP, cQ, cR, cS, cT, aA, I, cU, cV, cW, cX, cY, cZ, aB, J, c0 int32
	var c1, c2, c3, c4, c5, aC, v, c6, c7, c8, c9, da, db, dc, aD, K int32
	var dd, de, df, dg, dh, di, aE, L, dj, dk, dl, dm, dn, do, aF, w int32
	var dp, dq, dr, ds, dt, du, dv, aG, N, dw, dx, dy, dz, dA, dB, aH int32
	var aI, Z, dC, dD, dE, dF, aJ, x, dG, dH, dI, dJ, dK, dL, aK, T int32
	var dM, dN, dO, dP, dQ, aL, o, dR, dS, dT, dU, dV, dW, dX, dY, aM int32
	var p, dZ, d0, d1, d2, d3, d4, d5, d6, aN, q, d7, d8, d9, ea, eb int32
	var ec, ed, ee, aO, y, ef, eg, eh, ei, ej, ek, el, aP, z, em, en int32
	var eo, ep, eq, er, es, aQ, A, et, eu, ev, ew, ex, ey, ez, aR, aS int32
	var aa, eA, eB, eC, eD, aT, aU, ab, eE, eF, eG, eH, aV, j, eI, eJ int32
	var eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, aW, k, eV, eW, eX int32
	var eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, aX, l, e8, e9, fa, fb int32
	var fc, fd, fe, ff, fg, fh, fi, fj, fk, aY, d, fl, fm, fn, fo, fp int32
	var fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, aZ, e, fA, fB, fC, fD int32
	var fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, a0, f, fP, fQ, fR int32
	var fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, a1, g, f4, f5 int32
	var f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, a2, h, gi, gj int32
	var gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, a3, i, gx, gy int32
	var gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, a4, U, gL, gM int32
	var gN, gO, gP, a5, n, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, a6 int32
	var a7, a8, ac, a9, ad, ba, bb, V int32
	var g0, g1, g2 int64
	bc = m.G0
	b = bc - 240
	m.G0 = b
	ae = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		V = ae
		goto b
	}
	B = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[44])))
	bh = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[45])))
	bi = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[46])))
	af = Fn4408(m, b+188, b+192, bg, bh, bi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[47]))) = af
	if af == 0 {
		goto a
	}
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ag
	W = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[44])))
	bl = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[49])))
	bm = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[50])))
	ah = Fn4408(m, b+184, b+192, bk, bl, bm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[51]))) = ah
	if ah == ag {
		goto a
	}
	r = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bn
	g0 = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = g0
	bo = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[44])))
	br = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[55])))
	bs = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[56])))
	ai = Fn4408(m, b+180, b+192, bq, br, bs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[57]))) = ai
	if ai == 0 {
		goto a
	}
	C = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[44])))
	bx = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[45])))
	by = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[46])))
	aj = Fn4408(m, b+176, b+192, bw, bx, by, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[59]))) = aj
	if aj == 0 {
		goto a
	}
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ak
	X = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[44])))
	bB = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[49])))
	bC = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[61])))
	al = Fn4408(m, b+172, b+192, bA, bB, bC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[62]))) = al
	if al == ak {
		goto a
	}
	s = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bD
	g1 = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = g1
	bE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[44])))
	bH = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[55])))
	bI = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[56])))
	am = Fn4408(m, b+168, b+192, bG, bH, bI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[64]))) = am
	if am == 0 {
		goto a
	}
	O = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[44])))
	bM = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[66])))
	bN = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[67])))
	an = Fn4408(m, b+164, b+192, bL, bM, bN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[68]))) = an
	if an == 0 {
		goto a
	}
	P = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[44])))
	bR = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[70])))
	bS = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[67])))
	ao = Fn4408(m, b+160, b+192, bQ, bR, bS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[71]))) = ao
	if ao == 0 {
		goto a
	}
	t = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[44])))
	bY = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[75])))
	bZ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[76])))
	ap = Fn4408(m, b+156, b+192, bX, bY, bZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[77]))) = ap
	if ap == 0 {
		goto a
	}
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aq
	Y = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[44])))
	b2 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[49])))
	b3 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[79])))
	ar = Fn4408(m, b+152, b+192, b1, b2, b3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[80]))) = ar
	if ar == aq {
		goto a
	}
	D = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[44])))
	b8 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[83])))
	b9 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[84])))
	as = Fn4408(m, b+148, b+192, b7, b8, b9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[85]))) = as
	if as == 0 {
		goto a
	}
	E = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[44])))
	ce = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[87])))
	cf = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[88])))
	at = Fn4408(m, b+144, b+192, cd, ce, cf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[89]))) = at
	if at == 0 {
		goto a
	}
	Q = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[44])))
	cj = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[91])))
	ck = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[76])))
	au = Fn4408(m, b+140, b+192, ci, cj, ck, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[92]))) = au
	if au == 0 {
		goto a
	}
	R = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[44])))
	co = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[94])))
	cp = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[95])))
	av = Fn4408(m, b+136, b+192, cn, co, cp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[96]))) = av
	if av == 0 {
		goto a
	}
	F = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[44])))
	cu = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[99])))
	cv = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[100])))
	aw = Fn4408(m, b+132, b+192, ct, cu, cv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[101]))) = aw
	if aw == 0 {
		goto a
	}
	G = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[44])))
	cA = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[103])))
	cB = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[104])))
	ax = Fn4408(m, b+128, b+192, cz, cA, cB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[105]))) = ax
	if ax == 0 {
		goto a
	}
	u = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[44])))
	cH = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[109])))
	cI = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[110])))
	ay = Fn4408(m, b+124, b+192, cG, cH, cI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[111]))) = ay
	if ay == 0 {
		goto a
	}
	S = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[44])))
	cM = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[113])))
	cN = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[114])))
	az = Fn4408(m, b+120, b+192, cL, cM, cN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[115]))) = az
	if az == 0 {
		goto a
	}
	H = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[44])))
	cS = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[117])))
	cT = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[118])))
	aA = Fn4408(m, b+116, b+192, cR, cS, cT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[119]))) = aA
	if aA == 0 {
		goto a
	}
	I = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[44])))
	cY = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[121])))
	cZ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[122])))
	aB = Fn4408(m, b+112, b+192, cX, cY, cZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[123]))) = aB
	if aB == 0 {
		goto a
	}
	J = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[44])))
	c4 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[121])))
	c5 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[125])))
	aC = Fn4408(m, b+108, b+192, c3, c4, c5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[126]))) = aC
	if aC == 0 {
		goto a
	}
	v = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[44])))
	db = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[121])))
	dc = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[129])))
	aD = Fn4408(m, b+104, b+192, da, db, dc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[130]))) = aD
	if aD == 0 {
		goto a
	}
	K = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = de
	df = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[44])))
	dh = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[133])))
	di = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[134])))
	aE = Fn4408(m, b+100, b+192, dg, dh, di, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[135]))) = aE
	if aE == 0 {
		goto a
	}
	L = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[44])))
	dn = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[133])))
	do = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[137])))
	aF = Fn4408(m, b+96, b+192, dm, dn, do, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[138]))) = aF
	if aF == 0 {
		goto a
	}
	w = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[44])))
	du = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[133])))
	dv = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[140])))
	aG = Fn4408(m, b+92, b+192, dt, du, dv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[141]))) = aG
	if aG == 0 {
		goto a
	}
	N = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[44])))
	dA = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[45])))
	dB = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[46])))
	aH = Fn4408(m, b+88, b+192, dz, dA, dB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[144]))) = aH
	if aH == 0 {
		goto a
	}
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aI
	Z = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[44])))
	dE = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[49])))
	dF = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[146])))
	aJ = Fn4408(m, b+84, b+192, dD, dE, dF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[147]))) = aJ
	if aJ == aI {
		goto a
	}
	x = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dG
	g2 = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = g2
	dH = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[44])))
	dK = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[55])))
	dL = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[56])))
	aK = Fn4408(m, b+80, b+192, dJ, dK, dL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[149]))) = aK
	if aK == 0 {
		goto a
	}
	T = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[44])))
	dP = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[151])))
	dQ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[152])))
	aL = Fn4408(m, b+76, b+192, dO, dP, dQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[153]))) = aL
	if aL == 0 {
		goto a
	}
	o = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[44])))
	dX = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[159])))
	dY = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[160])))
	aM = Fn4408(m, b+72, b+192, dW, dX, dY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[161]))) = aM
	if aM == 0 {
		goto a
	}
	p = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[44])))
	d5 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[159])))
	d6 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[160])))
	aN = Fn4408(m, b+68, b+192, d4, d5, d6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[163]))) = aN
	if aN == 0 {
		goto a
	}
	q = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[44])))
	ed = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[159])))
	ee = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[165])))
	aO = Fn4408(m, b+64, b+192, ec, ed, ee, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[166]))) = aO
	if aO == 0 {
		goto a
	}
	y = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[44])))
	ek = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[168])))
	el = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[169])))
	aP = Fn4408(m, b+60, b+192, ej, ek, el, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[170]))) = aP
	if aP == 0 {
		goto a
	}
	z = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = em
	en = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[44])))
	er = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[168])))
	es = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[169])))
	aQ = Fn4408(m, b+56, b+192, eq, er, es, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[172]))) = aQ
	if aQ == 0 {
		goto a
	}
	A = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[44])))
	ey = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[168])))
	ez = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[174])))
	aR = Fn4408(m, b+52, b+192, ex, ey, ez, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[175]))) = aR
	if aR == 0 {
		goto a
	}
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aS
	aa = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[44])))
	eC = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[177])))
	eD = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[178])))
	aT = Fn4408(m, b+48, b+192, eB, eC, eD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[179]))) = aT
	if aT == aS {
		goto a
	}
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aU
	ab = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[44])))
	eG = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[181])))
	eH = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[182])))
	aV = Fn4408(m, b+44, b+192, eF, eG, eH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[183]))) = aV
	if aV == aU {
		goto a
	}
	j = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[44])))
	eT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[190])))
	eU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[191])))
	aW = Fn4408(m, b+40, b+192, eS, eT, eU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[192]))) = aW
	if aW == 0 {
		goto a
	}
	k = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[44])))
	e6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[190])))
	e7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[194])))
	aX = Fn4408(m, b+36, b+192, e5, e6, e7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[195]))) = aX
	if aX == 0 {
		goto a
	}
	l = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[44])))
	fj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[190])))
	fk = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[197])))
	aY = Fn4408(m, b+32, b+192, fi, fj, fk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[198]))) = aY
	if aY == 0 {
		goto a
	}
	d = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	fy = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[190])))
	fz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[202])))
	aZ = Fn4408(m, b+28, b+192, fx, fy, fz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[203]))) = aZ
	if aZ == 0 {
		goto a
	}
	e = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[44])))
	fN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[190])))
	fO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[205])))
	a0 = Fn4408(m, b+24, b+192, fM, fN, fO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[206]))) = a0
	if a0 == 0 {
		goto a
	}
	f = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[44])))
	f2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[190])))
	f3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[208])))
	a1 = Fn4408(m, b+20, b+192, f1, f2, f3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[209]))) = a1
	if a1 == 0 {
		goto a
	}
	g = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[44])))
	gg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[190])))
	gh = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[212])))
	a2 = Fn4408(m, b+16, b+192, gf, gg, gh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[213]))) = a2
	if a2 == 0 {
		goto a
	}
	h = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[44])))
	gv = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[190])))
	gw = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[212])))
	a3 = Fn4408(m, b+12, b+192, gu, gv, gw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[215]))) = a3
	if a3 == 0 {
		goto a
	}
	i = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[44])))
	gJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[190])))
	gK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[217])))
	a4 = Fn4408(m, b+8, b+192, gI, gJ, gK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[218]))) = a4
	if a4 == 0 {
		goto a
	}
	U = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[44])))
	gO = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[220])))
	gP = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[221])))
	a5 = Fn4408(m, b+4, b+192, gN, gO, gP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[222]))) = a5
	if a5 == 0 {
		goto a
	}
	n = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[44])))
	gY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[190])))
	gZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[225])))
	a6 = Fn4408(m, b, b+192, gX, gY, gZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[226]))) = a6
	if a6 == 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		V = 0
		goto b
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	ac = 0
	if a8 == ac {
		bb = ac
		goto c
	}
	V = ac
b:
	m.G0 = b + 240
	return V
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	V = bb
	goto b
a:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		V = ae
		goto b
	}
	ad = -1
	ba = a9 + ad
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	if ba != 0 {
		V = ad
		goto b
	}
	bb = ad
	goto c
}
func Fn7698(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eJ, b, bA, eK, aA, bB, a8, bC, a9, bD, eL, eM, ba, bE, bb, bF int32
	var aB, eN, eO, eP, eQ, eR, bG, bc, bd, bH, eS, bI, bJ, be, aa, ab int32
	var eT, eU, eV, eW, bK, eX, bL, R, e, eY, bM, eZ, e0, u, f, e1 int32
	var e2, e3, e4, bN, bO, bP, bQ, bR, bS, e5, e6, ah, ai, bT, bU, aj int32
	var bV, e7, bW, e8, bX, e9, fa, A, fb, bY, fc, bZ, fd, fe, v, b0 int32
	var b1, ff, fg, fh, fi, b2, b3, b4, b5, b6, b7, b8, c, d, fj, b9 int32
	var fk, ca, fl, fm, B, fn, cb, fo, cc, fp, fq, w, cd, ce, cf, fr int32
	var fs, ft, fu, cg, ch, ci, cj, ck, fv, aC, fw, aD, fx, fy, C, fz int32
	var cl, fA, cm, fB, fC, s, cn, co, cp, fD, fE, S, cq, fF, fG, g int32
	var cr, cs, ct, cu, cv, cw, bf, cx, fH, fI, cy, cz, aE, cA, fJ, cB int32
	var bg, cC, cD, ak, fK, fL, fM, fN, bh, cE, cF, cG, fO, fP, fQ, aF int32
	var cH, bi, cI, cJ, bj, cK, al, am, cL, cM, t, cN, cO, fR, bk, L int32
	var an, fS, fT, cP, cQ, cR, cS, cT, n, o, cU, cV, cW, cX, fU, cY int32
	var fV, cZ, fW, fX, x, c0, c1, c2, fY, fZ, y, c3, bl, c4, c5, c6 int32
	var f0, f1, f2, f3, c7, c8, f4, f5, D, f6, c9, f7, da, f8, f9, T int32
	var db, dc, dd, de, df, p, ga, dg, gb, dh, gc, gd, E, ge, di, gf int32
	var dj, gg, gh, r, dk, dl, gi, bm, dm, gj, ao, bn, dn, bo, do, dp int32
	var dq, dr, ap, ds, bp, bq, br, gk, gl, bs, dt, gm, gn, gp, gq, bt int32
	var gr, gs, aq, du, aG, ar, dv, dw, dx, dy, gt, dz, gu, dA, gv, gw int32
	var F, gx, dB, gy, dC, gz, gA, q, dD, dE, gB, gC, dF, aH, dG, gD int32
	var gE, gF, gG, aI, dH, dI, dJ, dK, dL, dM, dN, dO, gH, gI, as, bu int32
	var dP, dQ, dR, dS, dT, dU, gJ, dV, gK, dW, gL, gM, dX, dY, dZ, gN int32
	var gO, aJ, d0, d1, d2, d3, d4, d5, d6, d7, aK, d8, d9, ea, eb, gP int32
	var ec, ed, gQ, gR, gS, bv, bw, bx, by, bz, at, aL, aM, aN, aO, aP int32
	var ee, ef, ac, ad, ae, af, ag, eg, eh, ei, gT, gU, au, aQ, ej, av int32
	var ek, el, aw, em, en, eo, ep, eq, z, N, O, P, Q, er, es, G int32
	var H, I, J, U, V, W, X, et, eu, aR, aS, aT, aU, h, i, j int32
	var k, l, ev, aV, aW, aX, aY, aZ, a0, a1, a2, ew, ex, K, Y, Z int32
	var ey, ez, a3, eA, eB, a4, eC, eD, ax, a5, gV, gW, gX, a6, eE, eF int32
	var a7, eG, eH, eI, ay, az int32
	var gY int64
	_, _, _, _, _ = eP, fN, fQ, gS, gX
	eJ = m.G0
	b = eJ - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	bA = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eK
	gY = *(*int64)(unsafe.Add(a, uint32(bA)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gY
	if l3 == 0 {
		goto z
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aA < 0 {
		goto f
	}
	if aA == 0 {
		goto z
	}
	bB = l1 + l2<<2
	switch l2 {
	case 0:
		goto ar
	case 1:
		goto A
	case 2:
		goto as
	default:
	}
at:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB + 13187
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB + 30434
	eN = m.G10
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = m.Env.PyErr_Format(m, eO, aB+123345, b+48)
	a = m.M
g:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if a7 == 0 {
		goto p
	}
	eG = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eG {
		goto p
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = eH
	if eH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
p:
	eI = m.G1
	Fn7555(m, eI+13143, 224, eI+729)
	a = m.M
	ay = b
	az = 0
h:
	m.G0 = ay + 128
	return az
f:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a6 == 0 {
		goto g
	}
	eE = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eE {
		goto g
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eF
	if eF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a5 + 13187
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a5 + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a5 + 30434
	gV = m.G10
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.Env.PyErr_Format(m, gW, a5+123345, b+80)
	a = m.M
	goto f
au:
	ax = aa + 2
	goto d
av:
	ax = aa + 3
	goto d
i:
	eX = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[229])))
	R = *(*int32)(unsafe.Add(a, uint32(b)+124))
	e = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(eY)+72))
	if bM == 0 {
		goto aw
	}
	eZ = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, e, bL)
	a = m.M
	u = eZ
ax:
	f = 0
	if u != 0 {
		goto ay
	}
	aQ = 236
q:
	ej = 0
	h = b
	i = ej
	j = ej
	k = f
	l = aQ
a:
	ev = m.G1
	Fn7555(m, ev+13143, l, ev+729)
	a = m.M
	aV = h
	aW = i
	aX = j
	aY = k
B:
	if aW == 0 {
		K = aV
		Y = aX
		Z = aY
		goto r
	}
	aZ = aV
	a0 = aW
	a1 = aX
	a2 = aY
az:
	ew = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ew {
		K = aZ
		Y = a1
		Z = a2
		goto r
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ex
	if ex != 0 {
		K = aZ
		Y = a1
		Z = a2
		goto r
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	K = aZ
	Y = a1
	Z = a2
r:
	if Y == 0 {
		goto s
	}
	ey = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ey {
		goto s
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ez
	if ez != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
s:
	a3 = *(*int32)(unsafe.Add(a, uint32(K)+120))
	if a3 == 0 {
		goto t
	}
	eA = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eA {
		goto t
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eB
	if eB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
t:
	a4 = *(*int32)(unsafe.Add(a, uint32(K)+124))
	if a4 == 0 {
		ay = K
		az = Z
		goto h
	}
	eC = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eC {
		ay = K
		az = Z
		goto h
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eD
	if eD != 0 {
		ay = K
		az = Z
		goto h
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	ay = K
	az = Z
	goto h
C:
	bG = (2 - l2) & 3
	if bG == 0 {
		be = l2
		goto aA
	}
	bc = l2
	bd = b + 120 + l2<<2
	bH = bG
aB:
	eS = *(*int32)(unsafe.Add(a, uint32(bd)))
	if eS == 0 {
		ax = bc
		goto d
	}
	bI = bc + 1
	bJ = bH + -1
	if bJ != 0 {
		bc = bI
		bd = bd + 4
		bH = bJ
		goto aB
	}
	be = bI
aA:
	if uint32(l2+1) < 3 {
		goto i
	}
	aa = be
	ab = b + 120 + be<<2
aC:
	eT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if eT == 0 {
		ax = aa
		goto d
	}
	eU = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	if eU != 0 {
		goto aD
	}
	ax = aa + 1
	goto d
ar:
	eQ = m.G1
	eR = Fn7665(m, l3, bB, b+104, b+120, l2, aA, eQ+13187)
	a = m.M
	if eR < 0 {
		goto f
	}
	goto C
z:
	if l2 != 2 {
		goto at
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	bE = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bE {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = bE + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bF {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = bF + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bb
	goto i
A:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bD = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < bD {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = bD + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a9
	eL = m.G1
	eM = Fn7665(m, l3, bB, b+104, b+120, l2, aA, eL+13187)
	a = m.M
	if eM < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto C
as:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bC {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bC + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a8
	goto A
aD:
	eV = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	if eV == 0 {
		goto au
	}
	eW = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	if eW == 0 {
		goto av
	}
	bK = aa + 4
	if bK != 2 {
		aa = bK
		ab = ab + 16
		goto aC
	}
	goto i
aw:
	e0 = m.Env.PyObject_GetAttr(m, e, bL)
	a = m.M
	u = e0
	goto ax
j:
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	h = b
	i = aR
	j = aT
	k = f
	l = aU
	goto a
e:
	et = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < et {
		h = b
		i = U
		j = W
		k = f
		l = X
		goto a
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eu
	if eu != 0 {
		h = b
		i = U
		j = W
		k = f
		l = X
		goto a
	}
	aR = U
	aS = V
	aT = W
	aU = X
	goto j
b:
	if H == 0 {
		h = b
		i = G
		j = I
		k = f
		l = J
		goto a
	}
	U = G
	V = H
	W = I
	X = J
	goto e
c:
	er = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < er {
		goto D
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = es
	if es != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
D:
	G = N
	H = Q
	I = O
	J = P
	goto b
E:
	eq = 0
	z = en
	N = eo
	O = eq
	P = ep
	Q = eq
	goto c
aI:
	av = 0
	Fn7589(m, au, av, av, av)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ek {
		h = b
		i = av
		j = av
		k = f
		l = ei
		goto a
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = el
	aw = 0
	em = 239
	if el == aw {
		aR = aw
		aS = au
		aT = aw
		aU = em
		goto j
	}
	h = b
	i = aw
	j = aw
	k = f
	l = em
	goto a
ay:
	e1 = m.G31
	if u == e1 {
		goto F
	}
	e2 = m.G30
	if u == e2 {
		goto F
	}
	e3 = m.G5
	if u != e3 {
		goto aJ
	}
F:
	e4 = m.G31
	bP = base.B2i32(u == e4)
aK:
	bQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bQ {
		goto G
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bR
	if bR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
G:
	if bP == 0 {
		goto aL
	}
	bS = 237
	e5 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[230])))
	ah = Fn7547(m, e6)
	a = m.M
	if ah == 0 {
		aQ = bS
		goto q
	}
	ai = 0
	Fn7589(m, ah, ai, ai, ai)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bT {
		h = b
		i = ai
		j = ai
		k = f
		l = bS
		goto a
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bU
	aj = 0
	bV = 237
	if bU == aj {
		aR = aj
		aS = ah
		aT = aj
		aU = bV
		goto j
	}
	h = b
	i = aj
	j = aj
	k = f
	l = bV
	goto a
aJ:
	bN = 0
	bO = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if bN <= bO {
		bP = bO
		goto aK
	}
	en = u
	eo = bN
	ep = 236
	goto E
aL:
	e7 = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[231])))
	e8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(e8)+72))
	if bX == 0 {
		goto aM
	}
	e9 = m.T0[bX].(func(*base.Module, int32, int32) int32)(m, e, bW)
	a = m.M
	A = e9
aN:
	if A != 0 {
		goto aO
	}
	aQ = 238
	goto q
aM:
	fa = m.Env.PyObject_GetAttr(m, e, bW)
	a = m.M
	A = fa
	goto aN
aO:
	fb = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[232])))
	fc = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(fc)+72))
	if bZ == 0 {
		goto aP
	}
	fd = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, A, bY)
	a = m.M
	v = fd
aQ:
	if v != 0 {
		goto aR
	}
	en = A
	eo = 0
	ep = 238
	goto E
aP:
	fe = m.Env.PyObject_GetAttr(m, A, bY)
	a = m.M
	v = fe
	goto aQ
aR:
	b0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b0 {
		goto H
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b1
	if b1 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
H:
	ff = m.G31
	if v == ff {
		goto I
	}
	fg = m.G30
	if v == fg {
		goto I
	}
	fh = m.G5
	if v != fh {
		goto aS
	}
I:
	fi = m.G31
	b5 = base.B2i32(v == fi)
aT:
	b6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b6 {
		goto J
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b7
	if b7 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
J:
	if b5 == 0 {
		goto aU
	}
	b8 = 0
	c = b8
	d = b8
aV:
	fj = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[231])))
	fk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(fk)+72))
	if ca == 0 {
		goto aW
	}
	fl = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, e, b9)
	a = m.M
	B = fl
aX:
	if B != 0 {
		goto aY
	}
	h = b
	i = d
	j = c
	k = f
	l = 241
	goto a
aU:
	ei = 239
	gT = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[233])))
	au = Fn7547(m, gU)
	a = m.M
	if au != 0 {
		goto aI
	}
	aQ = ei
	goto q
k:
	eg = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eg {
		G = ad
		H = ae
		I = af
		J = ag
		goto b
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eh
	if eh != 0 {
		G = ad
		H = ae
		I = af
		J = ag
		goto b
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	G = ad
	H = ae
	I = af
	J = ag
	goto b
u:
	ee = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ee {
		goto K
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ef
	if ef != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
K:
	if aL == 0 {
		G = aM
		H = aN
		I = aO
		J = aP
		goto b
	}
	ac = aL
	ad = aM
	ae = aN
	af = aO
	ag = aP
	goto k
L:
	if bv == 0 {
		G = bw
		H = bx
		I = by
		J = bz
		goto b
	}
	at = bv
	aL = 0
	aM = bw
	aN = bx
	aO = by
	aP = bz
	goto u
aS:
	b2 = 0
	b3 = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if b2 <= b3 {
		b5 = b3
		goto aT
	}
	b4 = 0
	bv = v
	bw = b2
	bx = b4
	by = b4
	bz = 238
	goto L
M:
	d9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d9 {
		goto N
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ea
	if ea != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
N:
	eb = 242
	gP = Fn7676(m)
	a = m.M
	if gP != 0 {
		G = d
		H = L
		I = c
		J = eb
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d8
	ec = m.G1
	if L != 0 {
		goto aZ
	}
	ed = 30434
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ec + ed
	gQ = m.G25
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = m.Env.PyErr_Format(m, gR, ec+59554, b+32)
	a = m.M
	G = d
	H = L
	I = c
	J = eb
	goto b
l:
	h = b
	i = o
	j = n
	k = f
	l = aK
	goto a
a1:
	gJ = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[234])))
	gK = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(gK)+76))
	if dW == 0 {
		goto a2
	}
	gL = m.T0[dW].(func(*base.Module, int32, int32, int32) int32)(m, n, dV, R)
	a = m.M
	dX = gL
a3:
	if 0 <= dX {
		goto a4
	}
	aK = 244
	goto l
aW:
	fm = m.Env.PyObject_GetAttr(m, e, b9)
	a = m.M
	B = fm
	goto aX
aY:
	fn = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[235])))
	fo = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(fo)+72))
	if cc == 0 {
		goto a5
	}
	fp = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, B, cb)
	a = m.M
	w = fp
a6:
	if w != 0 {
		goto a7
	}
	cd = 0
	at = B
	aL = cd
	aM = d
	aN = cd
	aO = c
	aP = 241
	goto u
a5:
	fq = m.Env.PyObject_GetAttr(m, B, cb)
	a = m.M
	w = fq
	goto a6
a7:
	ce = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ce {
		goto O
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cf
	if cf != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
O:
	fr = m.G31
	if w == fr {
		goto P
	}
	fs = m.G30
	if w == fs {
		goto P
	}
	ft = m.G5
	if w != ft {
		goto a8
	}
P:
	fu = m.G31
	ci = base.B2i32(w == fu)
a9:
	cj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cj {
		goto Q
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ck
	if ck != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Q:
	fv = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[231])))
	fw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(fw)+72))
	if ci == 0 {
		goto ba
	}
	if aD == 0 {
		goto bb
	}
	fx = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, e, aC)
	a = m.M
	C = fx
bc:
	if C != 0 {
		goto bd
	}
	h = b
	i = d
	j = c
	k = f
	l = 242
	goto a
a8:
	cg = 0
	ch = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if cg <= ch {
		ci = ch
		goto a9
	}
	z = w
	N = d
	O = c
	P = 241
	Q = cg
	goto c
R:
	dT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dT {
		goto S
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dU
	if dU != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
S:
	if dS != 0 {
		c = n
		d = o
		goto aV
	}
	goto a1
ba:
	if aD == 0 {
		goto be
	}
	f4 = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, e, aC)
	a = m.M
	D = f4
bf:
	if D != 0 {
		goto bg
	}
	h = b
	i = d
	j = c
	k = f
	l = 248
	goto a
bb:
	fy = m.Env.PyObject_GetAttr(m, e, aC)
	a = m.M
	C = fy
	goto bc
bd:
	fz = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[235])))
	fA = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(fA)+72))
	if cm == 0 {
		goto bh
	}
	fB = m.T0[cm].(func(*base.Module, int32, int32) int32)(m, C, cl)
	a = m.M
	s = fB
bi:
	if s != 0 {
		goto bj
	}
	ac = C
	ad = d
	ae = 0
	af = c
	ag = 242
	goto k
bh:
	fC = m.Env.PyObject_GetAttr(m, C, cl)
	a = m.M
	s = fC
	goto bi
bj:
	cn = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cn {
		goto T
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = co
	if co != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
T:
	cp = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cp {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cp + 1
bk:
	fD = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fD
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	fE = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[236])))
	if S == 0 {
		bf = s
		goto bl
	}
	cq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cq {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cq + 1
bm:
	fF = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[237])))
	g = m.Env.PyObject_VectorcallMethod(m, fG, b+104, int32(-2147483647), S)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cr {
		goto U
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cs
	if cs != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
U:
	ct = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ct {
		goto V
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cu
	if cu != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
V:
	cv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cv {
		goto W
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cw
	if cw != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
W:
	if g != 0 {
		goto bn
	}
	bf = 0
bl:
	bv = bf
	bw = d
	bx = bf
	by = c
	bz = 242
	goto L
bn:
	cx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fH = m.G21
	if cx == fH {
		goto bo
	}
	fI = m.G20
	if cx != fI {
		goto bp
	}
	cy = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cy != 2 {
		ak = cy
		goto X
	}
	cz = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cA {
		cB = cz
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cA + 1
	fJ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cB = fJ
bq:
	bg = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(bg)))
	if cC <= 1073741823 {
		cJ = cC
		bj = bg
		cK = aE
		goto Y
	}
	al = bg
	am = aE
Z:
	cL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cL {
		n = al
		o = am
		goto m
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cM
	if cM == 0 {
		cR = g
		cS = al
		cT = am
		goto aa
	}
	n = al
	o = am
m:
	if d == 0 {
		goto v
	}
	cU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cU {
		goto v
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cV
	if cV != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	if c == 0 {
		goto w
	}
	cW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cW {
		goto w
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cX
	if cX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	fU = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[238])))
	fV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(fV)+72))
	if cZ == 0 {
		goto br
	}
	fW = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, n, cY)
	a = m.M
	x = fW
bs:
	c0 = 243
	if x == 0 {
		aK = c0
		goto l
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c1 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = c1 + 1
bt:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c2
	fY = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	y = m.Env.PyObject_VectorcallMethod(m, fZ, b+104, int32(-2147483647), c2)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c3 {
		goto x
	}
	bl = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bl
	if bl != 0 {
		c5 = bl
		goto bu
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c4 {
		goto x
	}
	c5 = c4
bu:
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c6
	if c6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
x:
	if y == 0 {
		aK = c0
		goto l
	}
	f0 = m.G31
	if y == f0 {
		goto ab
	}
	f1 = m.G30
	if y == f1 {
		goto ab
	}
	f2 = m.G5
	if y != f2 {
		goto bv
	}
ab:
	f3 = m.G31
	dS = base.B2i32(y == f3)
	goto R
aa:
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
	n = cS
	o = cT
	goto m
bw:
	cN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cN {
		goto ac
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cO
	if cO != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ac:
	fR = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(fR)+112))
	L = m.T0[bk].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if L != 0 {
		goto bx
	}
	d8 = 0
	goto M
ad:
	z = g
	N = d
	O = c
	P = 242
	Q = 0
	goto c
bp:
	t = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if t != 0 {
		goto bw
	}
	goto ad
Y:
	*(*int32)(unsafe.Add(a, uint32(bj))) = cJ + 1
	al = bj
	am = cK
	goto Z
by:
	aF = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cH = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cH {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cH + 1
bz:
	bi = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cI = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741824 <= cI {
		al = bi
		am = aF
		goto Z
	}
	cJ = cI
	bj = bi
	cK = aF
	goto Y
X:
	if ak < 3 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fK = m.G1
	fL = m.G25
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = m.Env.PyErr_Format(m, fM, fK+123429, b)
	a = m.M
	goto ad
bo:
	cD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cD == 2 {
		goto by
	}
	ak = cD
	goto X
bA:
	bh = 0
	cE = 242
	if ak < bh {
		z = g
		N = d
		O = c
		P = cE
		Q = bh
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ak
	cF = m.G1
	if ak != 0 {
		goto bB
	}
	cG = 30434
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cF + cG
	fO = m.G25
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = m.Env.PyErr_Format(m, fP, cF+59554, b+16)
	a = m.M
	z = g
	N = d
	O = c
	P = cE
	Q = bh
	goto c
bB:
	cG = 123923
	goto bC
bx:
	an = m.T0[bk].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if an == 0 {
		d8 = 1
		goto M
	}
	fS = m.T0[bk].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	fT = Fn7675(m, fS)
	a = m.M
	if !(0 <= fT) {
		at = t
		aL = an
		aM = d
		aN = L
		aO = c
		aP = 242
		goto u
	}
	cP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cP {
		n = an
		o = L
		goto m
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cQ
	if cQ != 0 {
		n = an
		o = L
		goto m
	}
	cR = t
	cS = an
	cT = L
	goto aa
br:
	fX = m.Env.PyObject_GetAttr(m, n, cY)
	a = m.M
	x = fX
	goto bs
bv:
	c7 = 0
	c8 = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if c7 <= c8 {
		dS = c8
		goto R
	}
	z = y
	N = o
	O = n
	P = 243
	Q = c7
	goto c
be:
	f5 = m.Env.PyObject_GetAttr(m, e, aC)
	a = m.M
	D = f5
	goto bf
bg:
	f6 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[240])))
	f7 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	da = *(*int32)(unsafe.Add(a, uint32(f7)+72))
	if da == 0 {
		goto bD
	}
	f8 = m.T0[da].(func(*base.Module, int32, int32) int32)(m, D, c9)
	a = m.M
	T = f8
bE:
	if T != 0 {
		goto bF
	}
	z = D
	N = d
	O = c
	P = 248
	Q = 0
	goto c
bD:
	f9 = m.Env.PyObject_GetAttr(m, D, c9)
	a = m.M
	T = f9
	goto bE
bF:
	db = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < db {
		goto ae
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dc
	if dc != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ae:
	dd = m.Env.PyObject_Size(m, T)
	a = m.M
	if dd == -1 {
		U = d
		V = T
		W = c
		X = 248
		goto e
	}
	de = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < de {
		goto af
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = df
	if df != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
af:
	p = m.Env.PyLong_FromSsize_t(m, dd)
	a = m.M
	if p == 0 {
		h = b
		i = d
		j = c
		k = f
		l = 248
		goto a
	}
	ga = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[231])))
	gb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(gb)+72))
	if dh == 0 {
		goto bG
	}
	gc = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, e, dg)
	a = m.M
	E = gc
bH:
	if E != 0 {
		goto bI
	}
	U = d
	V = p
	W = c
	X = 248
	goto e
bG:
	gd = m.Env.PyObject_GetAttr(m, e, dg)
	a = m.M
	E = gd
	goto bH
bI:
	ge = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[241])))
	gf = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(gf)+72))
	if dj == 0 {
		goto bJ
	}
	gg = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, E, di)
	a = m.M
	r = gg
bK:
	if r != 0 {
		goto bL
	}
	z = E
	N = d
	O = c
	P = 248
	Q = p
	goto c
bJ:
	gh = m.Env.PyObject_GetAttr(m, E, di)
	a = m.M
	r = gh
	goto bK
bL:
	dk = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dk {
		goto ag
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dl
	if dl != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ag:
	gi = m.G5
	if p == gi {
		goto ah
	}
	bm = 0
	if p == r {
		ar = bm
		goto n
	}
	dm = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gj = m.G36
	if dm != gj {
		goto bM
	}
	ao = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if ao != bn {
		goto bN
	}
	ap = int32(uint32(ao) >> 3)
bO:
	if ap == 0 {
		ar = bm
		goto n
	}
	if ap == 1 {
		goto bP
	}
	ds = ap<<2 + 8
	bp = p + ds
	bq = ap
	br = r + ds
bQ:
	gk = *(*int32)(unsafe.Add(a, uint32(bp)))
	gl = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = gk - gl
	if uint32(bq) < 2 {
		aq = bs
		goto ai
	}
	dt = -4
	if bs == 0 {
		bp = bp + dt
		bq = bq + -1
		br = br + dt
		goto bQ
	}
	aq = bs
ai:
	if aq == 0 {
		ar = bm
		goto n
	}
	if ao&2 != 0 {
		goto bR
	}
	du = aq
bS:
	aG = du
y:
	ar = int32(uint32(aG) >> 31)
n:
	dv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dv {
		goto aj
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dw
	if dw != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aj:
	dx = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dx {
		goto ak
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dy
	if dy != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ak:
	if ar == 0 {
		goto bT
	}
	gt = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[231])))
	gu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(gu)+72))
	if dA == 0 {
		goto bU
	}
	gv = m.T0[dA].(func(*base.Module, int32, int32) int32)(m, e, dz)
	a = m.M
	F = gv
bV:
	if F != 0 {
		goto bW
	}
	h = b
	i = d
	j = c
	k = f
	l = 249
	goto a
bP:
	gr = *(*int32)(unsafe.Add(a, uint32(p)+12))
	gs = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aq = gr - gs
	goto ai
al:
	if 0 <= bt {
		ar = bt
		goto n
	}
	ac = r
	ad = d
	ae = p
	af = c
	ag = 248
	goto k
ah:
	gp = m.Env.PyObject_RichCompare(m, p, r, int32(0))
	a = m.M
	gq = Fn7690(m, gp)
	a = m.M
	bt = gq
	goto al
bM:
	gm = m.G35
	if dm != gm {
		goto ah
	}
	gn = Fn7699(m, p, r)
	a = m.M
	bt = gn
	goto al
bN:
	dn = 3
	bo = ao & dn
	do = bn & dn
	if !(uint32(bo) <= uint32(do)) {
		aG = -1
		goto y
	}
	if !(uint32(do) <= uint32(bo)) {
		aG = 1
		goto y
	}
	dp = 3
	dq = int32(uint32(ao) >> (uint(dp) % 32))
	dr = (dq - int32(uint32(bn)>>(uint(dp)%32))) * (1 - bo)
	if dr != 0 {
		aG = dr
		goto y
	}
	ap = dq
	goto bO
bR:
	du = 0 - aq
	goto bS
bT:
	dO = 251
	gH = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[242])))
	as = Fn7547(m, gI)
	a = m.M
	if as == 0 {
		h = b
		i = d
		j = c
		k = f
		l = dO
		goto a
	}
	bu = 0
	Fn7589(m, as, bu, bu, bu)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dP {
		h = b
		i = d
		j = c
		k = f
		l = dO
		goto a
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dQ
	dR = 251
	if dQ != 0 {
		h = b
		i = d
		j = c
		k = f
		l = dR
		goto a
	}
	aR = d
	aS = as
	aT = c
	aU = dR
	goto j
bU:
	gw = m.Env.PyObject_GetAttr(m, e, dz)
	a = m.M
	F = gw
	goto bV
bW:
	gx = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[240])))
	gy = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(gy)+72))
	if dC == 0 {
		goto bX
	}
	gz = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, F, dB)
	a = m.M
	q = gz
bY:
	if q != 0 {
		goto bZ
	}
	ac = F
	ad = d
	ae = 0
	af = c
	ag = 249
	goto k
bX:
	gA = m.Env.PyObject_GetAttr(m, F, dB)
	a = m.M
	q = gA
	goto bY
bZ:
	dD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dD {
		goto am
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dE
	if dE != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
am:
	gB = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gC = m.G20
	if gB != gC {
		goto b0
	}
	dF = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if dF <= aH {
		goto an
	}
	if aH <= dF>>1 {
		goto an
	}
	dG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dG {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = dG + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aH + 1
	gD = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(gD+aH<<2))) = R
o:
	dJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dJ {
		goto ao
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dK
	if dK != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ao:
	dL = m.G5
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < dM {
		aV = b
		aW = d
		aX = c
		aY = dL
		goto B
	}
	dN = m.G5
	*(*int32)(unsafe.Add(a, uint32(dN))) = dM + 1
	aV = b
	aW = d
	aX = c
	aY = dN
	goto B
b0:
	gF = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	aI = m.Env.PyObject_VectorcallMethod(m, gG, b+104, int32(-2147483646), int32(0))
	a = m.M
	if aI != 0 {
		goto b2
	}
	U = d
	V = q
	W = c
	X = 249
	goto e
an:
	gE = m.Env.PyList_Append(m, q, R)
	a = m.M
	if 0 <= gE {
		goto o
	}
	U = d
	V = q
	W = c
	X = 249
	goto e
b2:
	dH = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dH {
		goto o
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dI
	if dI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	goto o
a2:
	gM = m.Env.PyObject_SetAttr(m, n, dV, R)
	a = m.M
	dX = gM
	goto a3
a4:
	dY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dY {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = dY + 1
b3:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dZ
	gN = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = o
	aJ = m.Env.PyObject_VectorcallMethod(m, gO, b+104, int32(-2147483647), dZ)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d0 {
		goto ap
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d1
	if d1 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ap:
	if aJ == 0 {
		aK = 245
		goto l
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < d2 {
		goto aq
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d3
	if d3 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aq:
	d4 = m.G5
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < d5 {
		d7 = d4
		goto b4
	}
	d6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d6))) = d5 + 1
	d7 = d6
b4:
	aZ = b
	a0 = o
	a1 = n
	a2 = d7
	goto az
aZ:
	ed = 123923
	goto a0
}
func Fn9534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bs, dy, b, dz, a0, a1, bt, dA, dB, v, aD, dC, dD, dE, aE, bu int32
	var o, a2, bv, bw, bx, aF, dF, dG, dH, by, bz, aG, dI, dJ, bA, dK int32
	var bB, c, dL, dM, a3, bC, dN, dO, aH, bD, bE, d, W, dP, dQ, dR int32
	var dS, e, dT, bF, bG, dU, dV, dW, dX, dY, bH, a4, bI, w, bJ, G int32
	var bK, bL, X, a5, bM, bN, bO, bP, dZ, a6, bQ, d0, d1, d2, d3, d4 int32
	var bR, a7, d5, d6, x, d7, d8, d9, p, bS, aI, aJ, H, aK, I, bT int32
	var bU, r, bV, bW, bX, bY, a8, J, a9, K, bZ, b0, Y, b1, b2, b3 int32
	var b4, ea, eb, s, b5, b6, b7, b8, b9, ca, cb, ec, ed, cc, cd, Z int32
	var ba, ce, bb, cf, cg, ch, ci, aa, cj, bc, bd, be, ee, ef, bf, ck int32
	var eg, cl, eh, ei, ab, cm, aL, cn, ej, l, co, bg, L, bh, N, cp int32
	var cq, q, cr, cs, ct, cu, ek, el, cv, bi, em, cw, cx, en, eo, ep int32
	var eq, er, es, et, eu, cy, cz, ev, n, cA, bj, O, cB, cC, cD, cE int32
	var bk, P, cF, cG, ac, cH, cI, ew, ex, t, cJ, cK, cL, cM, cN, cO int32
	var cP, cQ, cR, ey, ez, cS, cT, cU, cV, eA, eB, eC, eD, bl, bm, bn int32
	var bo, bp, cW, cX, bq, y, k, br, eE, cY, eF, eG, eH, eI, eJ, eK int32
	var eL, eM, eN, eO, eP, ad, u, cZ, eQ, eR, eS, c0, c1, c2, c3, ae int32
	var af, ag, ah, ai, c4, c5, Q, R, S, T, U, aM, aN, aj, aO, aP int32
	var aQ, c6, c7, ak, al, am, an, ao, c8, c9, ap, aq, ar, as, at, au int32
	var av, aw, aR, aS, aT, aU, aV, aW, aX, aY, da, db, z, A, B, C int32
	var D, E, F, dc, dd, de, df, dg, dh, di, dj, dk, dl, f, g, h int32
	var i, j, dm, ax, ay, V, az, aA, dn, do, dp, dq, dr, ds, aZ, dt int32
	var du, dv, aB, aC int32
	var eT, eU, eV, dw, dx int64
	var eW, eX, eY float64
	_, _, _ = dE, dH, eD
	bs = 0
	dy = m.G0
	b = dy - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bs
	dz = m.G1
	eT = *(*int64)(unsafe.Add(a, uint32(dz)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eT
	if l3 == bs {
		goto w
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a0 < 0 {
		goto c
	}
	if a0 == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto ag
	default:
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	aF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aF + 26277
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aF + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aF + 123923
	dF = m.G10
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_Format(m, dG, aF+123345, b+16)
	a = m.M
c:
	dv = m.G1
	Fn9489(m, dv+26256, 24, dv+1899)
	a = m.M
	aB = b
	aC = 0
g:
	m.G0 = aB + 112
	return aC
y:
	if ax == 0 {
		goto k
	}
	dn = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dn {
		goto k
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = do
	if do != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
k:
	if az == 0 {
		goto l
	}
	dp = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dp {
		goto l
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dq
	if dq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
l:
	if ay == 0 {
		goto m
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dr {
		goto m
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ds
	if ds != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
m:
	aZ = *(*int32)(unsafe.Add(a, uint32(V)+76))
	if aZ == 0 {
		aB = V
		aC = aA
		goto g
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dt {
		aB = V
		aC = aA
		goto g
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = du
	if du != 0 {
		aB = V
		aC = aA
		goto g
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	aB = V
	aC = aA
	goto g
a:
	dm = m.G1
	Fn9489(m, dm+26256, j, dm+1899)
	a = m.M
	ax = f
	ay = g
	V = h
	az = i
	aA = 0
	goto y
ai:
	aG = m.Env.PyLong_FromSsize_t(m, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aG
	if aG != 0 {
		goto aj
	}
	f = 0
	g = o
	h = b
	i = a2
	j = bw
	goto a
ak:
	if v == 0 {
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < by {
		goto c
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bz
	if bz != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
n:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a2
	bv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bv {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bv + 1
al:
	bw = 26
	bx = m.Env.PyObject_Size(m, o)
	a = m.M
	if bx != -1 {
		goto ai
	}
	f = 0
	g = o
	h = b
	i = a2
	j = bw
	goto a
w:
	if l2 != 1 {
		goto ah
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bu {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bu + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	o = aE
	goto n
x:
	dA = m.G1
	dB = Fn9529(m, l3, l1+l2<<2, b+80, b+76, l2, a0, dA+26277)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if dB < 0 {
		goto ak
	}
	if l2 != 0 {
		o = v
		goto n
	}
	if v != 0 {
		o = v
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aD + 26277
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aD + 123923
	dC = m.G10
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_Format(m, dD, aD+123345, b+48)
	a = m.M
	goto c
ag:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bt {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bt + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a1
	goto x
aj:
	dI = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	dJ = m.G36
	if dI == dJ {
		c = aG
		goto ao
	}
	bA = 0
	dK = Fn9535(m, b+108)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if dK < bA {
		goto ap
	}
	c = bB
ao:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if dL&1 != 0 {
		goto aq
	}
	d = o
o:
	W = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[246])))
	dQ = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[247])))
	dR = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[248])))
	dS = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[249])))
	e = Fn9486(m, W+818368, dP, dQ, dR, dS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	if e != 0 {
		goto ar
	}
	f = c
	g = d
	h = b
	i = 0
	j = 30
	goto a
z:
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
	f = dh
	g = di
	h = dj
	i = dk
	j = dl
	goto a
h:
	if B == 0 {
		goto p
	}
	dc = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dc {
		goto p
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dd
	if dd != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
p:
	if z != 0 {
		goto as
	}
	f = A
	g = E
	h = C
	i = D
	j = F
	goto a
A:
	da = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < da {
		z = aR
		A = aS
		B = aT
		C = aU
		D = aV
		E = aW
		F = aX
		goto h
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = db
	if db != 0 {
		z = aR
		A = aS
		B = aT
		C = aU
		D = aV
		E = aW
		F = aX
		goto h
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	z = aR
	A = aS
	B = aT
	C = aU
	D = aV
	E = aW
	F = aX
	goto h
i:
	if aw == 0 {
		z = ap
		A = aq
		B = ar
		C = as
		D = at
		E = au
		F = av
		goto h
	}
	aR = ap
	aS = aq
	aT = ar
	aU = as
	aV = at
	aW = au
	aX = av
	aY = aw
	goto A
q:
	c8 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c8 {
		ap = ak
		aq = c
		ar = al
		as = b
		at = e
		au = d
		av = am
		aw = ao
		goto i
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c9
	if c9 != 0 {
		ap = ak
		aq = c
		ar = al
		as = b
		at = e
		au = d
		av = am
		aw = ao
		goto i
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	ap = ak
	aq = c
	ar = al
	as = b
	at = e
	au = d
	av = am
	aw = ao
	goto i
r:
	c6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c6 {
		goto B
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c7
	if c7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
B:
	if aP == 0 {
		ap = aM
		aq = c
		ar = aN
		as = b
		at = e
		au = d
		av = aO
		aw = aQ
		goto i
	}
	ak = aM
	al = aN
	am = aO
	an = aP
	ao = aQ
	goto q
d:
	aM = 0
	aN = Q
	aj = R
	aO = S
	aP = T
	aQ = U
	goto r
s:
	c4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < c4 {
		f = af
		g = ag
		h = b
		i = ah
		j = ai
		goto a
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = c5
	if c5 == 0 {
		dg = ae
		dh = af
		di = ag
		dj = b
		dk = ah
		dl = ai
		goto z
	}
	f = af
	g = ag
	h = b
	i = ah
	j = ai
	goto a
e:
	br = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eE = m.G17
	if br != eE {
		goto at
	}
	cY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cY {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cY + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	u = k
av:
	cZ = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	eS = *(*int32)(unsafe.Add(a, uint32(u)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	c1 = Fn9539(m, b+80, 3, eS+5, c0<<25>>31+int32(uint32(c0)>>2)&7)
	a = m.M
	if c1 != 0 {
		goto aw
	}
	ae = u
	af = c
	ag = k
	ah = e
	ai = 41
	goto s
b:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	k = y
	goto e
t:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	y = bq
	goto b
C:
	cW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cW {
		y = t
		goto b
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cX
	if cX != 0 {
		y = t
		goto b
	}
	bq = t
	goto t
D:
	if bl == 0 {
		f = bm
		g = bn
		h = b
		i = bo
		j = bp
		goto a
	}
	ae = bl
	af = bm
	ag = bn
	ah = bo
	ai = bp
	goto s
E:
	dZ = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[252])))
	if c == a6 {
		goto F
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d0 = m.G36
	if bQ != d0 {
		goto ax
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d1&-6 != 8 {
		x = a6
		goto ay
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a7 = base.B2i32(d2 == 2)
G:
	if a7 != 0 {
		goto F
	}
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[252])))
	x = d6
ay:
	d7 = m.G5
	if c == d7 {
		goto H
	}
	d8 = m.G5
	if x == d8 {
		goto H
	}
	if c != x {
		goto az
	}
	k = d
	goto e
I:
	bI = 0
	w = Fn9537(m, d, bI, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	if w != 0 {
		goto aA
	}
	f = c
	g = d
	h = b
	i = e
	j = 34
	goto a
u:
	if a4 == 0 {
		goto E
	}
	goto I
ap:
	bl = bB
	bm = 0
	bn = o
	bo = bA
	bp = 26
	goto D
aq:
	dM = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[253])))
	bC = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bC {
		aH = a3
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bC + 1
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[253])))
	aH = dO
aB:
	bD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bD {
		d = aH
		goto o
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bE
	if bE != 0 {
		d = aH
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	d = aH
	goto o
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dT = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[254])))
	if c == bF {
		goto I
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dU = m.G36
	if bG != dU {
		goto aC
	}
	dV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dV&-6 != 8 {
		goto E
	}
	dW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a4 = base.B2i32(dW == 1)
	goto u
aC:
	dX = m.G35
	if bG == dX {
		eW = *(*float64)(unsafe.Add(a, uint32(c)+8))
		a4 = base.F64_eq(eW, float64(1))
		goto u
	}
	dY = m.Env.PyObject_RichCompare(m, c, bF, int32(2))
	a = m.M
	bH = Fn9536(m, dY)
	a = m.M
	if 0 <= bH {
		a4 = bH
		goto u
	}
	f = c
	g = d
	h = b
	i = e
	j = 33
	goto a
aA:
	bJ = 0
	G = Fn9537(m, w, bJ, bJ)
	a = m.M
	if G == 0 {
		ae = w
		af = c
		ag = d
		ah = e
		ai = 34
		goto s
	}
	bK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bK {
		goto J
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bL
	if bL != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
J:
	X = Fn9538(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
	if X == 0 {
		a5 = 0
		Q = a5
		R = G
		S = 34
		T = a5
		U = a5
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bM {
		goto K
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bN
	if bN != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
K:
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bO {
		y = X
		goto b
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bP
	if bP == 0 {
		bq = X
		goto t
	}
	y = X
	goto b
L:
	cV = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = cV + 30500
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eA
	eB = m.G10
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, cV+30205, b)
	a = m.M
	bl = cS
	bm = c
	bn = d
	bo = e
	bp = cU
	goto D
aD:
	bk = 0
	P = Fn9537(m, O, bk, bk)
	a = m.M
	if P == bk {
		Q = O
		R = n
		S = bj
		T = q
		U = l
		goto d
	}
	cF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cF {
		goto M
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cG
	if cG != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
M:
	ac = Fn9538(m, P)
	a = m.M
	if ac != 0 {
		goto aE
	}
	aM = P
	aN = 0
	aj = n
	aO = bj
	aP = q
	aQ = l
	goto r
N:
	Q = 0
	R = cB
	S = cC
	T = cD
	U = cE
	goto d
O:
	if cn != 0 {
		goto aF
	}
	k = d
	goto e
j:
	cn = base.B2i32(0 < aL)
	goto O
v:
	if ab != 0 {
		goto aG
	}
	k = d
	goto e
aH:
	eh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ab = eh - ei
	goto v
H:
	eg = m.Env.PyObject_RichCompare(m, c, x, int32(4))
	a = m.M
	cl = Fn9536(m, eg)
	a = m.M
	if 0 <= cl {
		cn = cl
		goto O
	}
	f = c
	g = d
	h = b
	i = e
	j = 37
	goto a
az:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if Z != ba {
		goto aI
	}
	aa = int32(uint32(Z) >> 3)
aJ:
	if aa != 0 {
		goto aK
	}
	k = d
	goto e
F:
	d9 = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[255])))
	bS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bS {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bS + 1
aL:
	aI = 36
	aJ = 0
	H = Fn9537(m, d, aJ, aJ)
	a = m.M
	if H == aJ {
		bV = aJ
		goto aM
	}
	aK = 0
	I = Fn9537(m, H, aK, aK)
	a = m.M
	if I == aK {
		b1 = aK
		b2 = H
		goto P
	}
	bT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bT {
		goto Q
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bU
	if bU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Q:
	r = Fn9538(m, I)
	a = m.M
	if r != 0 {
		goto aN
	}
	bV = I
aM:
	bW = 0
	Q = bW
	R = p
	S = aI
	T = bW
	U = bV
	goto d
ax:
	d3 = m.G35
	if bQ == d3 {
		eX = *(*float64)(unsafe.Add(a, uint32(c)+8))
		a7 = base.F64_eq(eX, float64(2))
		goto G
	}
	d4 = m.Env.PyObject_RichCompare(m, c, a6, int32(2))
	a = m.M
	bR = Fn9536(m, d4)
	a = m.M
	if 0 <= bR {
		a7 = bR
		goto G
	}
	f = c
	g = d
	h = b
	i = e
	j = 35
	goto a
aO:
	b3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b3 {
		goto R
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b4
	if b4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	ea = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	s = m.Env.PyObject_VectorcallMethod(m, eb, b+80, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	b5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b5 {
		goto S
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b6
	if b6 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
S:
	b7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b7 {
		goto T
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b8
	if b8 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
T:
	b9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b9 {
		goto U
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ca
	if ca != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
U:
	if s != 0 {
		goto aP
	}
	f = c
	g = d
	h = b
	i = e
	j = 36
	goto a
P:
	Q = b1
	R = p
	S = aI
	T = b2
	U = 0
	goto d
aN:
	bX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bX {
		goto V
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bY
	if bY != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
V:
	a8 = 0
	J = Fn9537(m, d, 1, a8)
	a = m.M
	if J == a8 {
		cB = p
		cC = aI
		cD = r
		cE = a8
		goto N
	}
	a9 = 0
	K = Fn9537(m, J, a9, a9)
	a = m.M
	if K == 0 {
		aM = a9
		aN = 0
		aj = p
		aO = aI
		aP = r
		aQ = J
		goto r
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bZ {
		goto W
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b0
	if b0 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
W:
	Y = Fn9538(m, K)
	a = m.M
	if Y != 0 {
		goto aO
	}
	b1 = K
	b2 = r
	goto P
aP:
	cb = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ec = m.G17
	if cb == ec {
		goto aQ
	}
	ed = m.G5
	if s != ed {
		cS = s
		cT = cb
		cU = 36
		goto L
	}
aQ:
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		y = s
		goto b
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cd
	if cd == 0 {
		bq = s
		goto t
	}
	y = s
	goto b
aI:
	ce = 3
	bb = Z & ce
	cf = ba & ce
	if !(uint32(bb) <= uint32(cf)) {
		aL = -1
		goto j
	}
	if !(uint32(cf) <= uint32(bb)) {
		aL = 1
		goto j
	}
	cg = 3
	ch = int32(uint32(Z) >> (uint(cg) % 32))
	ci = (ch - int32(uint32(ba)>>(uint(cg)%32))) * (1 - bb)
	if ci != 0 {
		aL = ci
		goto j
	}
	aa = ch
	goto aJ
aK:
	if aa == 1 {
		goto aH
	}
	cj = aa<<2 + 8
	bc = c + cj
	bd = aa
	be = x + cj
aR:
	ee = *(*int32)(unsafe.Add(a, uint32(bc)))
	ef = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = ee - ef
	if uint32(bd) < 2 {
		ab = bf
		goto v
	}
	ck = -4
	if bf == 0 {
		bc = bc + ck
		bd = bd + -1
		be = be + ck
		goto aR
	}
	ab = bf
	goto v
aG:
	if Z&2 != 0 {
		goto aS
	}
	cm = ab
aT:
	aL = cm
	goto j
aS:
	cm = 0 - ab
	goto aT
aF:
	ej = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[257])))
	co = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < co {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = co + 1
aU:
	bg = 0
	L = Fn9537(m, d, bg, bg)
	a = m.M
	if L == 0 {
		aR = 0
		aS = c
		aT = bg
		aU = b
		aV = e
		aW = d
		aX = 38
		aY = l
		goto A
	}
	bh = 0
	N = Fn9537(m, L, bh, bh)
	a = m.M
	if N == 0 {
		ak = bh
		al = 0
		am = 38
		an = L
		ao = l
		goto q
	}
	cp = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cp {
		goto X
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cq
	if cq != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
X:
	q = Fn9538(m, N)
	a = m.M
	if q == 0 {
		cr = 0
		Q = cr
		R = N
		S = 38
		T = cr
		U = l
		goto d
	}
	cs = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cs {
		goto Y
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ct
	if ct != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
Y:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ek = m.G36
	el = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[252])))
	if cu != ek {
		goto aV
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bi&1 == 0 {
		goto aW
	}
	em = m.Env.PyLong_FromLong(m, int32(-2))
	a = m.M
	n = em
f:
	if n != 0 {
		goto aX
	}
	cA = 0
	ak = cA
	al = cA
	am = 39
	an = q
	ao = l
	goto q
aY:
	cy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cw != 0 {
		goto aZ
	}
	cz = cy
a0:
	ev = m.Env.PyLong_FromLong(m, cz+-2)
	a = m.M
	n = ev
	goto f
aV:
	es = m.G35
	if cu != es {
		goto a1
	}
	eY = *(*float64)(unsafe.Add(a, uint32(c)+8))
	et = m.Env.PyFloat_FromDouble(m, base.F64_add(eY, float64(-2)))
	a = m.M
	n = et
	goto f
aW:
	cw = bi & 2
	cx = int32(uint32(bi) >> 3)
	if cx == 1 {
		goto aY
	}
	if cx != 2 {
		goto a2
	}
	eU = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	eV = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	dw = eU<<30 | eV
	if cw != 0 {
		goto a3
	}
	dx = dw
a4:
	en = m.Env.PyLong_FromLongLong(m, dx+-2)
	a = m.M
	n = en
	goto f
a2:
	eo = m.G36
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+48))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+4))
	er = m.T0[eq].(func(*base.Module, int32, int32) int32)(m, c, cv)
	a = m.M
	n = er
	goto f
a3:
	dx = 0 - dw
	goto a4
a1:
	eu = m.Env.PyNumber_Subtract(m, c, cv)
	a = m.M
	n = eu
	goto f
aZ:
	cz = 0 - cy
	goto a0
aX:
	bj = 40
	O = Fn9537(m, d, -1, 1)
	a = m.M
	if O != 0 {
		goto aD
	}
	cB = n
	cC = bj
	cD = q
	cE = l
	goto N
aE:
	cH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cH {
		goto Z
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cI
	if cI != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	ew = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	t = m.Env.PyObject_VectorcallMethod(m, ex, b+80, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
	cJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cJ {
		goto aa
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cK
	if cK != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aa:
	cL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cL {
		goto ab
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cM
	if cM != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ab:
	cN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cN {
		goto ac
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cO
	if cO != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ac:
	cP = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cP {
		goto ad
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cQ
	if cQ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ad:
	if t == 0 {
		f = c
		g = d
		h = b
		i = e
		j = 38
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ey = m.G17
	if cR == ey {
		goto C
	}
	ez = m.G5
	if t == ez {
		goto C
	}
	cS = t
	cT = cR
	cU = 38
	goto L
at:
	eF = m.G36
	if br != eF {
		goto a5
	}
	eG = m.G36
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+44))
	eI = m.T0[eH].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	ad = eI
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
	if ad != 0 {
		u = ad
		goto av
	}
	f = c
	g = k
	h = b
	i = e
	j = 41
	goto a
a5:
	eJ = m.G35
	if br == eJ {
		eK = m.G35
		eL = *(*int32)(unsafe.Add(a, uint32(eK)+44))
		eM = m.T0[eL].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		ad = eM
		goto ae
	}
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[258])))
	eP = m.Env.PyObject_Format(m, k, eO)
	a = m.M
	ad = eP
	goto ae
aw:
	c2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c2 {
		goto af
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c3
	if c3 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	ax = c
	ay = k
	V = b
	az = e
	aA = c1
	goto y
as:
	de = *(*int32)(unsafe.Add(a, uint32(z)))
	if !(de <= 1073741823) {
		f = A
		g = E
		h = C
		i = D
		j = F
		goto a
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = df
	if df != 0 {
		f = A
		g = E
		h = C
		i = D
		j = F
		goto a
	}
	dg = z
	dh = A
	di = E
	dj = C
	dk = D
	dl = F
	goto z
}
func Fn11055(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	gD = *(*int64)(unsafe.Add(a, uint32(eI)+uint32(_consts[259])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ai + 87507
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai + 123923
	eR = m.G10
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = m.Env.PyErr_Format(m, eS, ai+123345, b)
	a = m.M
f:
	eG = m.G1
	Fn10781(m, eG+87458, 1014, eG+933)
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
	Fn10781(m, ey+87458, ad, ey+933)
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
	bx = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[260])))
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
	eK = Fn10947(m, l3, l1+l2<<2, b+64, b+60, l2, aH, eJ+87507)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag + 87507
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag + 123923
	eL = m.G10
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_Format(m, eM, ag+123345, b+32)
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
	bM = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[261])))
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
	bP = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[262])))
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
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[263])))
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
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[264])))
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
	Fn10976(m, aw, b+84, b+80, b+76)
	a = m.M
	Fn10782(m, aw, b+96, b+92, b+88)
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
	Fn10783(m, aw, fT, fU, fV)
	a = m.M
	fW = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fX = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fY = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn10827(m, aw, fW, fX, fY)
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
	fw = m.G74
	K = *(*int32)(unsafe.Add(a, uint32(fw)))
	fx = m.G75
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
	Fn10781(m, cB+87458, 1018, cB+933)
	a = m.M
	Fn10782(m, z, b+108, b+104, b+100)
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
	fK = Fn10780(m, z, fJ)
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
	Fn10781(m, cJ+87458, 1018, cJ+933)
	a = m.M
	Fn10782(m, z, b+100, b+104, b+108)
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
	fL = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[266])))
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
	dt = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[267])))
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
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[268])))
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
	gb = m.G74
	P = *(*int32)(unsafe.Add(a, uint32(gb)))
	gc = m.G75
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
	Fn10781(m, dV+87458, 1032, dV+933)
	a = m.M
	dW = b + 108
	dX = b + 100
	dY = b + 104
	Fn10782(m, L, dW, dX, dY)
	a = m.M
	gl = m.Env.PyThreadState_Get(m)
	a = m.M
	gm = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gn = *(*int32)(unsafe.Add(a, uint32(b)+100))
	gp = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn10827(m, gl, gm, gn, gp)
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
	gs = Fn10780(m, L, gr)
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
	Fn10781(m, dZ+87458, 1032, dZ+933)
	a = m.M
	Fn10782(m, L, b+104, b+100, b+108)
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
	gt = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[266])))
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
	Fn10759(m, gv)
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
	Fn10759(m, gw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eb
	Fn10783(m, L, A, O, B)
	a = m.M
	goto g
b0:
	aB = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	Fn10976(m, aB, b+88, b+92, b+96)
	a = m.M
	Fn10782(m, aB, b+76, b+80, b+84)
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
	Fn10783(m, aB, gx, gy, gz)
	a = m.M
	gA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	gB = *(*int32)(unsafe.Add(a, uint32(b)+80))
	gC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn10827(m, aB, gA, gB, gC)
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
func Fn13349(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eS, b, bp, eT, ao, bq, aO, br, aP, bs, eU, bt, eV, aQ, bu, aR int32
	var bv, ap, eW, eX, eY, eZ, bw, e0, bx, aS, aT, by, e1, bz, bA, aU int32
	var L, N, e2, e3, e4, e5, bB, bC, x, s, e6, aV, e7, U, bD, bE int32
	var e8, e9, fa, bF, y, bG, bH, bI, fb, bJ, fc, aW, fd, V, bK, bL int32
	var fe, ff, fg, bM, j, fh, fi, aX, aY, bN, bO, bP, bQ, O, W, bR int32
	var bS, bT, bU, bV, bW, bX, bY, bZ, fj, aZ, fk, X, b0, b1, fl, fm int32
	var fn, b2, z, b3, b4, b5, b6, b7, b8, b9, ca, fo, a0, fp, Y, cb int32
	var cc, fq, fr, fs, cd, k, ft, fu, a1, a2, ce, cf, cg, ch, P, Z int32
	var ci, cj, ck, cl, cm, cn, co, cp, cq, cr, aq, cs, fv, ct, cu, A int32
	var fw, fx, cv, cw, cx, cy, B, cz, fy, aa, fz, fA, fB, fC, fD, ab int32
	var cA, cB, fE, fF, c, cC, cD, ac, cE, cF, cG, cH, fG, a3, fH, ad int32
	var cI, cJ, fI, fJ, fK, cK, cL, cM, cN, C, cO, cP, cQ, cR, fL, cS int32
	var fM, a4, fN, ae, cT, cU, fO, fP, fQ, cV, fR, a5, fS, af, cW, cX int32
	var fT, fU, fV, cY, D, cZ, c0, c1, c2, c3, fW, a6, fX, ag, c4, c5 int32
	var fY, fZ, f0, c6, f1, a7, f2, c7, f3, f4, f5, f6, Q, a8, f7, f8 int32
	var ah, c8, c9, da, db, dc, dd, de, df, dg, l, f9, ga, a9, ba, dh int32
	var di, dj, dk, E, R, dl, dm, gb, gc, F, dn, do, dp, dq, dr, ds int32
	var dt, du, dv, dw, dx, n, gd, ge, bb, bc, dy, dz, dA, dB, S, G int32
	var dC, dD, gf, gg, H, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO int32
	var ai, aj, ak, al, dP, f, t, dQ, gh, gi, dR, dS, ar, dT, gj, dU int32
	var h, dV, bd, i, o, gk, gl, dW, gm, be, dX, bf, dY, bg, dZ, bh int32
	var d0, d1, gn, gp, gq, d2, d3, d4, d5, p, as, d6, d7, gr, d8, gs int32
	var d9, gt, gu, g, ea, gv, gw, eb, at, ec, gx, gy, gz, gA, au, ed int32
	var ee, ef, eg, eh, ei, av, bi, bj, bk, aw, ax, ay, az, ej, aA, aB int32
	var aC, aD, aE, aF, ek, el, em, en, eo, ep, eq, er, es, et, q, r int32
	var I, J, T, K, eu, ev, ew, ex, ey, ez, bl, eA, gB, bm, aG, aH int32
	var bn, aI, eB, d, e, eC, eD, eE, u, v, w, eF, eG, eH, eI, aJ int32
	var eJ, eK, aK, eL, eM, am, aL, gC, gD, gE, aM, eN, eO, aN, eP, eQ int32
	var eR, an int32
	var gF, bo int64
	_, _, _ = eY, fw, gE
	eS = m.G0
	b = eS - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bp = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eT
	gF = *(*int64)(unsafe.Add(a, uint32(bp)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gF
	if l3 == 0 {
		goto D
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao < 0 {
		goto d
	}
	if ao == 0 {
		goto D
	}
	bq = l1 + l2<<2
	switch l2 {
	case 0:
		goto av
	case 1:
		goto E
	case 2:
		goto aw
	default:
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ap + 23688
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap + 30434
	eW = m.G10
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = m.Env.PyErr_Format(m, eX, ap+123345, b)
	a = m.M
e:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aN == 0 {
		goto l
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eP {
		goto l
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eQ
	if eQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
l:
	eR = m.G1
	Fn13203(m, eR+23663, 149, eR+2568)
	a = m.M
	an = 0
f:
	m.G0 = b + 80
	return an
d:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aM == 0 {
		goto e
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eN {
		goto e
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eO
	if eO != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aL + 23688
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aL + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aL + 30434
	gC = m.G10
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_Format(m, gD, aL+123345, b+32)
	a = m.M
	goto d
ay:
	am = L + 2
	goto b
az:
	am = L + 3
	goto b
g:
	bC = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	e6 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[272])))
	aV = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[273])))
	e7 = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, e6, aV, e7)
	a = m.M
	if U == 0 {
		goto aA
	}
	bD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bD {
		y = U
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bD + 1
	y = U
F:
	bG = Fn13350(m, x, y)
	a = m.M
	if 0 <= bG {
		goto aB
	}
	b5 = y
	b6 = 0
	b7 = 150
aC:
	aw = b5
	ax = b6
	ay = b7
	az = 0
m:
	ej = 0
	aA = aw
	aB = ej
	aC = ej
	aD = ax
	aE = ay
	aF = az
aD:
	ek = *(*int32)(unsafe.Add(a, uint32(aA)))
	if ek <= 1073741823 {
		goto aE
	}
	q = aB
	r = 0
	I = aC
	J = aD
	T = aE
	K = aF
c:
	if q == 0 {
		goto n
	}
	eu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eu {
		goto n
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ev
	if ev != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	if r == 0 {
		goto o
	}
	ew = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ew {
		goto o
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ex
	if ex != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	ey = m.G1
	Fn13203(m, ey+23663, T, ey+2568)
	a = m.M
	if J == 0 {
		eD = I
		eE = K
		goto G
	}
	ez = I
	bl = J
	eA = K
aF:
	gB = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = gB
	aG = 0
	aH = ez
	bn = bl
	aI = eA
aG:
	if 1073741823 < bm {
		u = aG
		v = aH
		w = aI
		goto h
	}
	eB = bm + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = eB
	if eB != 0 {
		u = aG
		v = aH
		w = aI
		goto h
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	u = aG
	v = aH
	w = aI
h:
	if w == 0 {
		goto p
	}
	eF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eF {
		goto p
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eG
	if eG != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	if v == 0 {
		goto q
	}
	eH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eH {
		goto q
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eI
	if eI != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aJ == 0 {
		goto r
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eJ {
		goto r
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eK
	if eK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
r:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aK == 0 {
		an = u
		goto f
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eL {
		an = u
		goto f
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eM
	if eM != 0 {
		an = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	an = u
	goto f
H:
	bx = (2 - l2) & 3
	if bx == 0 {
		aU = l2
		goto aH
	}
	aS = l2
	aT = b + 56 + l2<<2
	by = bx
aI:
	e1 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if e1 == 0 {
		am = aS
		goto b
	}
	bz = aS + 1
	bA = by + -1
	if bA != 0 {
		aS = bz
		aT = aT + 4
		by = bA
		goto aI
	}
	aU = bz
aH:
	if uint32(l2+1) < 3 {
		goto g
	}
	L = aU
	N = b + 56 + aU<<2
aJ:
	e2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if e2 == 0 {
		am = L
		goto b
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if e3 != 0 {
		goto aK
	}
	am = L + 1
	goto b
av:
	eZ = m.G1
	bw = 0
	e0 = Fn13324(m, l3, bq, b+64, b+56, l2, ao, eZ+23688, bw)
	a = m.M
	if e0 < bw {
		goto d
	}
	goto H
D:
	if l2 != 2 {
		goto ax
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bu {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bu + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bv {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bv + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aR
	goto g
E:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bs {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bs + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aP
	eU = m.G1
	bt = 0
	eV = Fn13324(m, l3, bq, b+64, b+56, l2, ao, eU+23688, bt)
	a = m.M
	if eV < bt {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto H
aw:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	br = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < br {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = br + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aO
	goto E
aK:
	e4 = *(*int32)(unsafe.Add(a, uint32(N+8)))
	if e4 == 0 {
		goto ay
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(N+12)))
	if e5 == 0 {
		goto az
	}
	bB = L + 4
	if bB != 2 {
		L = bB
		N = N + 16
		goto aJ
	}
	goto g
G:
	u = 0
	v = eD
	w = eE
	goto h
a:
	eC = m.G1
	Fn13203(m, eC+23663, d, eC+2568)
	a = m.M
	eD = 0
	eE = e
	goto G
I:
	d = 150
	e = 0
	goto a
aA:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto aP
	}
	e8 = m.G11
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.Env.PyErr_GivenExceptionMatches(m, bE, e9)
	a = m.M
	if fa == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aP:
	bF = Fn13206(m, aV)
	a = m.M
	if bF == 0 {
		goto I
	}
	y = bF
	goto F
J:
	d = 151
	e = 0
	goto a
K:
	d = 152
	e = 0
	goto a
L:
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
	q = eo
	r = ep
	I = eq
	J = er
	T = es
	K = et
	goto c
M:
	d = 153
	e = 0
	goto a
aQ:
	aw = ar
	ax = f
	ay = 165
	az = t
	goto m
s:
	aA = h
	aB = bi
	aC = bj
	aD = f
	aE = bk
	aF = t
	goto aD
aR:
	eh = *(*int32)(unsafe.Add(a, uint32(ai)))
	if eh <= 1073741823 {
		goto aS
	}
	q = aj
	r = ak
	I = dP
	J = 0
	T = al
	K = c
	goto c
i:
	dQ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	gh = m.G20
	if dQ == gh {
		goto aT
	}
	gi = m.G21
	if dQ != gi {
		goto aU
	}
aT:
	dR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dR {
		dS = 0
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = dR + 1
	dS = 0
aV:
	h = s
	dV = 0
	bd = dS
aW:
	i = 0
	o = dV
t:
	if bd != 0 {
		goto aX
	}
	gk = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gl = m.G20
	dW = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if gk != gl {
		goto aY
	}
	if dW <= o {
		goto j
	}
	gm = *(*int32)(unsafe.Add(a, uint32(h)+12))
	be = *(*int32)(unsafe.Add(a, uint32(gm+o<<2)))
	dX = *(*int32)(unsafe.Add(a, uint32(be)))
	if dX < 1073741824 {
		bg = be
		dZ = dX
		goto N
	}
	bh = be
O:
	p = bh
	as = o + 1
aZ:
	if i == 0 {
		goto u
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d6 {
		goto u
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = d7
	if d7 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	gr = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[274])))
	gs = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(gs)+72))
	if d9 == 0 {
		goto a0
	}
	gt = m.T0[d9].(func(*base.Module, int32, int32) int32)(m, p, d8)
	a = m.M
	g = gt
a1:
	ea = 166
	if g != 0 {
		goto a2
	}
	bi = 0
	bj = p
	bk = ea
	goto s
a3:
	b8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b8 {
		goto P
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b9
	if b9 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
P:
	if b4 == 0 {
		goto a4
	}
	ca = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[272])))
	a0 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[275])))
	fp = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, fo, a0, fp)
	a = m.M
	if Y == 0 {
		goto a5
	}
	cb = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cb {
		k = Y
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cb + 1
	k = Y
Q:
	ft = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fu = m.G43
	if ft == fu {
		goto a6
	}
	P = 0
	Z = k
	ci = b + 68
	cj = -2147483648
a7:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	cl = Fn13193(m, Z, ci, cj)
	a = m.M
	if P == ck {
		goto v
	}
	cm = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cm {
		goto v
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cn
	if cn != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
v:
	co = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < co {
		goto R
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cp
	if cp != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
R:
	cq = 0
	if cl != 0 {
		f = cl
		t = cq
		goto i
	}
	d = 153
	e = cq
	goto a
aB:
	bH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bH {
		goto S
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bI
	if bI != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
S:
	fb = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[272])))
	if bG == 0 {
		goto a8
	}
	fc = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[276])))
	fd = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, bJ, aW, fd)
	a = m.M
	if V == 0 {
		goto a9
	}
	bK = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bK {
		j = V
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bK + 1
	j = V
T:
	fh = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fi = m.G43
	if fh == fi {
		goto ba
	}
	O = 0
	W = j
	bR = b + 68
	bS = -2147483648
bb:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	bU = Fn13193(m, W, bR, bS)
	a = m.M
	if O == bT {
		goto w
	}
	bV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bV {
		goto w
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bW
	if bW != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
w:
	bX = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bX {
		goto U
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bY
	if bY != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
U:
	bZ = 0
	if bU != 0 {
		f = bU
		t = bZ
		goto i
	}
	d = 151
	e = bZ
	goto a
a8:
	fj = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[277])))
	fk = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, bJ, aZ, fk)
	a = m.M
	if X == 0 {
		goto bc
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b0 {
		z = X
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = b0 + 1
	z = X
V:
	b3 = 0
	b4 = Fn13350(m, x, z)
	a = m.M
	if b3 <= b4 {
		goto a3
	}
	b5 = z
	b6 = b3
	b7 = 152
	goto aC
a9:
	bL = m.Env.PyErr_Occurred(m)
	a = m.M
	if bL == 0 {
		goto bd
	}
	fe = m.G11
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.Env.PyErr_GivenExceptionMatches(m, bL, ff)
	a = m.M
	if fg == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bd:
	bM = Fn13206(m, aW)
	a = m.M
	if bM == 0 {
		goto J
	}
	j = bM
	goto T
ba:
	aX = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bN {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bN + 1
be:
	bO = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bO {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bO + 1
bf:
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bP {
		goto W
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bQ
	if bQ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
W:
	O = aY
	W = aX
	bR = b + 64
	bS = 1
	goto bb
bc:
	b1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b1 == 0 {
		goto bg
	}
	fl = m.G11
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = m.Env.PyErr_GivenExceptionMatches(m, b1, fm)
	a = m.M
	if fn == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	b2 = Fn13206(m, aZ)
	a = m.M
	if b2 == 0 {
		goto K
	}
	z = b2
	goto V
a4:
	cr = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[278])))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[279])))
	if cs < 1 {
		goto X
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	if fv != 28 {
		goto X
	}
	ct = m.G1
	cu = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[279]))) = cu
	A = *(*int32)(unsafe.Add(a, uint32(ct+997524+cu<<2)+1624))
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = 0
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = bo
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = bo
	*(*int64)(unsafe.Add(a, uint32(A))) = bo
	fw = m.Env.PyObject_Init(m, A, aq)
	a = m.M
	m.Env.PyObject_GC_Track(m, A)
	a = m.M
	B = A
bh:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = s
	cz = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cz {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cz + 1
bi:
	fy = m.G2
	aa = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[280])))
	fA = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[281])))
	fB = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[282])))
	fC = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[283])))
	fD = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[284])))
	ab = Fn13352(m, fz, fy+8085, fA, B, fB, fC, fD)
	a = m.M
	if ab == 0 {
		ac = B
		goto x
	}
	cA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cA {
		goto Y
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cB
	if cB != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	fE = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	c = Fn13193(m, fF, b+68, -2147483647)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cC {
		goto Z
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cD
	if cD != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
Z:
	if c != 0 {
		goto bj
	}
	d = 155
	e = 0
	goto a
a5:
	cc = m.Env.PyErr_Occurred(m)
	a = m.M
	if cc == 0 {
		goto bk
	}
	fq = m.G11
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = m.Env.PyErr_GivenExceptionMatches(m, cc, fr)
	a = m.M
	if fs == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bk:
	cd = Fn13206(m, a0)
	a = m.M
	if cd == 0 {
		goto M
	}
	k = cd
	goto Q
a6:
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ce {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = ce + 1
bl:
	cf = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cf {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = cf + 1
bm:
	cg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cg {
		goto aa
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ch
	if ch != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aa:
	P = a2
	Z = a1
	ci = b + 64
	cj = 1
	goto a7
ab:
	dP = 0
	if ai != 0 {
		goto aR
	}
	q = aj
	r = ak
	I = dP
	J = 0
	T = al
	K = c
	goto c
y:
	gd = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ge = m.G43
	if gd == ge {
		goto bn
	}
	S = n
	G = 0
	dC = b + 68
	dD = -2147483647
bo:
	gf = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gf
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	gg = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[286])))
	if H == 0 {
		dN = S
		dO = G
		goto bp
	}
	dE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dE {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = dE + 1
bq:
	dF = m.Env.PyObject_Vectorcall(m, S, dC, dD, H)
	a = m.M
	if G == 0 {
		goto z
	}
	dG = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dG {
		goto z
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dH
	if dH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
z:
	dI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dI {
		goto ac
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dJ
	if dJ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ac:
	dK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dK {
		goto ad
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dL
	if dL != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ad:
	if dF != 0 {
		f = dF
		t = c
		goto i
	}
	dM = 0
	dN = dM
	dO = dM
bp:
	ai = dN
	aj = dO
	ak = 0
	al = 159
	goto ab
A:
	f9 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ga = m.G43
	if f9 == ga {
		goto br
	}
	E = 0
	R = l
	dl = b + 68
	dm = -2147483647
bs:
	gb = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gb
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	gc = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[286])))
	if F == 0 {
		dw = E
		dx = R
		goto bt
	}
	dn = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dn {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = dn + 1
bu:
	do = m.Env.PyObject_Vectorcall(m, R, dl, dm, F)
	a = m.M
	if E == 0 {
		goto B
	}
	dp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dp {
		goto B
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dq
	if dq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
B:
	dr = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dr {
		goto ae
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ds
	if ds != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ae:
	dt = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dt {
		goto af
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = du
	if du != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
af:
	if do != 0 {
		f = do
		t = c
		goto i
	}
	dv = 0
	dw = dv
	dx = dv
bt:
	ai = dw
	aj = 0
	ak = dx
	al = 161
	goto ab
ag:
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
	d = df
	e = dg
	goto a
C:
	cO = 0
	cP = Fn13350(m, x, C)
	a = m.M
	if cO <= cP {
		goto bv
	}
	aw = C
	ax = cO
	ay = 158
	az = c
	goto m
bw:
	cL = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cL
	cM = 0
	cN = 156
	if cL != 0 {
		d = cN
		e = cM
		goto a
	}
	de = ac
	df = cN
	dg = cM
	goto ag
bj:
	cH = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[272])))
	a3 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[287])))
	fH = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, fG, a3, fH)
	a = m.M
	if ad == 0 {
		goto bx
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cI {
		C = ad
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cI + 1
	C = ad
	goto C
x:
	cE = 156
	cF = m.G1
	Fn13203(m, cF+32623, cE, cF+2568)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(ac)))
	if cG <= 1073741823 {
		goto bw
	}
	d = cE
	e = 0
	goto a
X:
	fx = *(*int32)(unsafe.Add(a, uint32(aq)+152))
	cv = m.T0[fx].(func(*base.Module, int32, int32) int32)(m, aq, 0)
	a = m.M
	if cv != 0 {
		B = cv
		goto bh
	}
	cw = m.G5
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < cx {
		ac = cw
		goto x
	}
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(cy))) = cx + 1
	ac = cy
	goto x
bx:
	cJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cJ == 0 {
		goto ah
	}
	fI = m.G11
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = m.Env.PyErr_GivenExceptionMatches(m, cJ, fJ)
	a = m.M
	if fK != 0 {
		goto by
	}
	d = 158
	e = c
	goto a
ah:
	cK = Fn13206(m, a3)
	a = m.M
	if cK != 0 {
		C = cK
		goto C
	}
	d = 158
	e = c
	goto a
by:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
bv:
	cQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cQ {
		goto ai
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cR
	if cR != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ai:
	fL = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[272])))
	if cP == 0 {
		goto bz
	}
	fM = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[288])))
	fN = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, cS, a4, fN)
	a = m.M
	if ae == 0 {
		goto bA
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cT {
		n = ae
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cT + 1
	n = ae
	goto y
bz:
	fR = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[289])))
	fS = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, cS, a5, fS)
	a = m.M
	if af == 0 {
		goto bB
	}
	cW = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cW {
		D = af
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cW + 1
	D = af
aj:
	cZ = 0
	c0 = Fn13350(m, x, D)
	a = m.M
	if cZ <= c0 {
		goto bC
	}
	aw = D
	ax = cZ
	ay = 160
	az = c
	goto m
bA:
	cU = m.Env.PyErr_Occurred(m)
	a = m.M
	if cU == 0 {
		goto ak
	}
	fO = m.G11
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = m.Env.PyErr_GivenExceptionMatches(m, cU, fP)
	a = m.M
	if fQ != 0 {
		goto bD
	}
	d = 159
	e = c
	goto a
ak:
	cV = Fn13206(m, a4)
	a = m.M
	if cV != 0 {
		n = cV
		goto y
	}
	d = 159
	e = c
	goto a
bD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
bB:
	cX = m.Env.PyErr_Occurred(m)
	a = m.M
	if cX == 0 {
		goto al
	}
	fT = m.G11
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = m.Env.PyErr_GivenExceptionMatches(m, cX, fU)
	a = m.M
	if fV != 0 {
		goto bE
	}
	d = 160
	e = c
	goto a
al:
	cY = Fn13206(m, a5)
	a = m.M
	if cY != 0 {
		D = cY
		goto aj
	}
	d = 160
	e = c
	goto a
bE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto al
bC:
	c1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c1 {
		goto am
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = c2
	if c2 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
am:
	if c0 == 0 {
		goto bF
	}
	c3 = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[272])))
	a6 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[288])))
	fX = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, fW, a6, fX)
	a = m.M
	if ag == 0 {
		goto bG
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c4 {
		l = ag
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = c4 + 1
	l = ag
	goto A
bF:
	f1 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[290])))
	f2 = m.G5
	if a7 == f2 {
		goto bH
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	f3 = *(*int32)(unsafe.Add(a, uint32(c7)+84))
	f4 = m.G17
	if c7 == f4 {
		goto an
	}
	if f3&268435456 == 0 {
		goto an
	}
bH:
	f5 = m.Env.PyNumber_Remainder(m, a7, x)
	a = m.M
	Q = f5
bI:
	a8 = 163
	if Q == 0 {
		d = a8
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	f7 = m.G25
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	ah = Fn13193(m, f8, b+68, -2147483647)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c8 {
		goto ao
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = c9
	if c9 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ao:
	if ah == 0 {
		d = a8
		e = c
		goto a
	}
	da = 0
	Fn13237(m, ah, da, da)
	a = m.M
	db = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < db {
		d = a8
		e = c
		goto a
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dc
	dd = 163
	if dc != 0 {
		d = dd
		e = c
		goto a
	}
	de = ah
	df = dd
	dg = c
	goto ag
bG:
	c5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c5 == 0 {
		goto ap
	}
	fY = m.G11
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = m.Env.PyErr_GivenExceptionMatches(m, c5, fZ)
	a = m.M
	if f0 != 0 {
		goto bJ
	}
	d = 161
	e = c
	goto a
ap:
	c6 = Fn13206(m, a6)
	a = m.M
	if c6 != 0 {
		l = c6
		goto A
	}
	d = 161
	e = c
	goto a
bJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ap
an:
	f6 = m.Env.PyUnicode_Format(m, a7, x)
	a = m.M
	Q = f6
	goto bI
br:
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dh {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = dh + 1
bK:
	di = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < di {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = di + 1
bL:
	dj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dj {
		goto aq
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dk
	if dk != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aq:
	E = ba
	R = a9
	dl = b + 64
	dm = 2
	goto bs
bn:
	bb = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < dy {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = dy + 1
bM:
	dz = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dz {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = dz + 1
bN:
	dA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dA {
		goto ar
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dB
	if dB != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ar:
	S = bb
	G = bc
	dC = b + 64
	dD = 2
	goto bo
aU:
	ar = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if ar == 0 {
		dT = m.G1
		Fn13203(m, dT+23663, 165, dT+2568)
		a = m.M
		ez = 0
		bl = f
		eA = t
		goto aF
	}
	gj = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(gj)+112))
	if dU == 0 {
		goto aQ
	}
	h = ar
	dV = -1
	bd = dU
	goto aW
j:
	d2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d2 {
		goto as
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d3
	if d3 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
as:
	d4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if d4 <= 1073741823 {
		goto bO
	}
	u = f
	v = i
	w = t
	goto h
aX:
	d0 = m.T0[bd].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if d0 != 0 {
		p = d0
		as = o
		goto aZ
	}
	d1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d1 == 0 {
		goto j
	}
	gn = m.G22
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = Fn13226(m, d1, gp)
	a = m.M
	if gq != 0 {
		goto bP
	}
	bi = 0
	bj = i
	bk = 165
	goto s
N:
	*(*int32)(unsafe.Add(a, uint32(bg))) = dZ + 1
	bh = bg
	goto O
aY:
	if dW <= o {
		goto j
	}
	bf = *(*int32)(unsafe.Add(a, uint32(h+16+o<<2)))
	dY = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < dY {
		bh = bf
		goto O
	}
	bg = bf
	dZ = dY
	goto N
bP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
bO:
	d5 = d4 + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = d5
	bm = d5
	aG = f
	aH = i
	bn = f
	aI = t
	goto aG
a0:
	gu = m.Env.PyObject_GetAttr(m, p, d8)
	a = m.M
	g = gu
	goto a1
a2:
	gv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gw = m.G20
	if gv != gw {
		goto bQ
	}
	eb = *(*int32)(unsafe.Add(a, uint32(g)+16))
	at = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if eb <= at {
		goto at
	}
	if at <= eb>>1 {
		goto at
	}
	ec = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ec {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ec + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = at + 1
	gx = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(gx+at<<2))) = f
k:
	ef = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ef {
		i = p
		o = as
		goto t
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eg
	if eg != 0 {
		i = p
		o = as
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = p
	o = as
	goto t
bS:
	ed = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ed {
		goto k
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ee
	if ee != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	goto k
au:
	bi = g
	bj = p
	bk = ea
	goto s
bQ:
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	au = m.Env.PyObject_VectorcallMethod(m, gA, b+64, int32(-2147483646), int32(0))
	a = m.M
	if au != 0 {
		goto bS
	}
	goto au
at:
	gy = m.Env.PyList_Append(m, g, f)
	a = m.M
	if gy < 0 {
		goto au
	}
	goto k
aS:
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ei
	av = 0
	if ei != 0 {
		q = aj
		r = ak
		I = av
		J = av
		T = al
		K = c
		goto c
	}
	en = ai
	eo = aj
	ep = ak
	eq = av
	er = av
	es = al
	et = c
	goto L
aE:
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = el
	em = 0
	if el != 0 {
		q = aB
		r = em
		I = aC
		J = aD
		T = aE
		K = aF
		goto c
	}
	en = aA
	eo = aB
	ep = em
	eq = aC
	er = aD
	es = aE
	et = aF
	goto L
}
func Fn14148(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eA = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eA
	gV = *(*int64)(unsafe.Add(a, uint32(bJ)+uint32(_consts[293])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ar + 5204
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar + 30434
	eD = m.G10
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_Format(m, eE, ar+123345, b)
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
	Fn13806(m, ey+5178, 578, ey+2798)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aR + 5204
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aR + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aR + 30434
	gS = m.G10
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_Format(m, gT, aR+123345, b+32)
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
	eN = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[294])))
	a3 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[295])))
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
	eS = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[294])))
	a4 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[296])))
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
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e0
	c = Fn13804(m, U, b6, b7)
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
	e1 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[294])))
	a7 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[296])))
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
	fN = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[294])))
	bj = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[295])))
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
	fS = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[294])))
	bk = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[296])))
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
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f0
	d = Fn13804(m, ab, c0, c1)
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
	f1 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[294])))
	bn = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[296])))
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
	O = Fn13804(m, w, aK, aL)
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
	Fn13806(m, ee+5178, o, ee+2798)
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
	eH = Fn14062(m, l3, bK, b+80, aZ, b+64, l2, aq, eG+5204, aZ)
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
	eC = Fn14062(m, l3, bK, b+80, aW, b+64, l2, aq, eB+5204, aW)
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
	Fn13806(m, eh+5178, bI, eh+2798)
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
	aj = Fn13804(m, gN, b+76, -2147483647)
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
	Fn13839(m, aj, ak, ak, ak)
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
	Fn13806(m, dB+5178, aJ, dB+2798)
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
	Fn13806(m, cN+5178, 584, cN+2798)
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
	bX = Fn13809(m, a3)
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
	b1 = Fn13809(m, a4)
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
	ck = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[299])))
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
	a8 = Fn13809(m, a7)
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
	cr = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[300])))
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
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[301])))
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
	fG = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[304])))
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
	X = Fn14149(m, b+80, fJ+fK+56, cx<<(uint(cy)%32)>>(uint(cz)%32)+int32(uint32(cx)>>(uint(cA)%32))&cB|(cw<<(uint(cy)%32)>>(uint(cz)%32)+int32(uint32(cw)>>(uint(cA)%32))&cB))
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
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[301])))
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
	Y = Fn13804(m, fM, b+76, -2147483647)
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
	Fn13839(m, Y, aw, aw, aw)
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
	cR = Fn13809(m, bj)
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
	cV = Fn13809(m, bk)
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
	de = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[299])))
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
	bo = Fn13809(m, bn)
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
	dj = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[300])))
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
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[301])))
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
	gH = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[304])))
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
	ae = Fn14149(m, b+80, gK+gL+56, dq<<(uint(dr)%32)>>(uint(ds)%32)+int32(uint32(dq)>>(uint(dt)%32))&du|(dp<<(uint(dr)%32)>>(uint(ds)%32)+int32(uint32(dp)>>(uint(dt)%32))&du))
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
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[301])))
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
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[305])))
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
func Fn14281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	he = *(*int64)(unsafe.Add(a, uint32(cs)+uint32(_consts[306])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(cs)+uint32(_consts[307])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ag + 79576
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ag + 30434
	fY = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aK
	}
	cD = ag + 6331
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
	f1 = m.Env.PyErr_Format(m, f0, ag+123345, b)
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
	Fn14214(m, fS+79571, 180, fS+760)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = be + 79576
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = be + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = be + 30434
	hb = m.G10
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = m.Env.PyErr_Format(m, hc, be+123345, b+80)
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
	Fn14214(m, fz+79571, af, fz+760)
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
	fV = Fn14262(m, l3, l1+l2<<2, b+112, bn, b+128, l2, bj, fU+79576, bn)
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
	cD = ag + 7301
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
	I = Fn14216(m, H, aT, aS, eS)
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
	g1 = Fn14284(m)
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
	eK = 30434
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eJ + eK
	g2 = m.G25
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_Format(m, g3, eJ+59554, b+64)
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
	aH = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[308])))
	bG = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[309])))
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
	gi = Fn14271(m, ah, u)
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
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[310])))
	u = Fn14216(m, gf, b+116, -2147483647, bB)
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
	ga = Fn14278(m, cR, f9)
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
	gj = Fn14272(m, ah, u)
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
	gm = Fn14282(m, F, y)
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
	gK = Fn14278(m, dU, gJ)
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
	gR = m.Env.PyErr_Format(m, gQ, gO+123429, b+32)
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
	ea = 30434
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d9 + ea
	gS = m.G25
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_Format(m, gT, d9+59554, b+48)
	a = m.M
	Q = d
	R = d8
	S = bN
	goto a
bT:
	ea = 123923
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
	gX = Fn14283(m, gW)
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
	eK = 123923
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
