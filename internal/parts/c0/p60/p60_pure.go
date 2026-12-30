//go:build !arm64 && !amd64

package p60

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p59"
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
	*(*int32)(unsafe.Add(a, uint32(b))) = at + 93232
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = at + 30144
	eQ = m.G10
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = m.Env.PyErr_Format(m, eR, at+122397, b)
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
	Fn388(m, eu+93221, 504, eu+2351)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aP + 93232
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aP + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aP + 30144
	gs = m.G10
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = m.Env.PyErr_Format(m, gt, aP+122397, b+32)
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
	Fn388(m, ec+93221, am, ec+2351)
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
	eF = Fn524(m, l3, l1+l2<<2, b+64, aY, b+96, l2, aV, eE+93232, aY)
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
	Fn388(m, dX+93221, bq, dX+2351)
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
	Fn388(m, dU+93221, h, dU+2351)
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
func Fn619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, de, b, df, aF, aG, aX, aH, dg, dh, w, ai, di, dj, dk, aj int32
	var aY, c, dl, aZ, dm, a0, dn, ak, do, dp, dq, a1, a2, dr, j, ds int32
	var dt, du, dv, a3, a4, a5, a6, a7, a8, a9, dw, dx, l, ba, bb, dy int32
	var dz, dA, dB, bc, bd, dC, be, dD, bf, dE, dF, x, aI, dG, dH, bg int32
	var bh, bi, dI, bj, dJ, bk, dK, dL, q, bl, dM, aJ, dN, P, bm, bn int32
	var dO, dP, dQ, bo, y, dR, dS, al, aK, bp, bq, br, bs, bt, dT, aL int32
	var dU, Q, bu, bv, dV, dW, dX, bw, n, dY, bx, dZ, by, d0, d1, z int32
	var aM, bz, bA, A, bB, bC, bD, bE, d2, aN, d3, R, bF, bG, d4, d5 int32
	var d6, bH, B, am, bI, bJ, bK, bL, bM, bN, bO, bP, f, d7, bQ, d8 int32
	var bR, d9, ea, h, bS, eb, ec, bT, bU, bV, ed, aO, an, bW, r, bX int32
	var bY, s, bZ, b0, b1, b2, ee, aP, ef, S, b3, b4, eg, eh, ei, b5 int32
	var C, i, b6, b7, b8, b9, ca, ej, ek, cb, cc, cd, e, el, ce, cf int32
	var em, en, eo, ep, eq, cg, aQ, ch, er, aR, ci, es, et, ao, ap, aq int32
	var cj, aS, aT, aU, ck, cl, cm, cn, co, eu, ev, ar, ew, ex, T, cp int32
	var cq, cr, cs, ct, ey, ez, o, cu, cv, eA, eB, eC, eD, cw, cx, cy int32
	var cz, cA, eE, K, cB, eF, eG, cC, cD, cE, eH, cF, eI, cG, eJ, eK int32
	var k, eL, eM, eN, eO, cH, cI, cJ, cK, cL, cM, eP, as, eQ, p, cN int32
	var cO, eR, eS, eT, cP, cQ, cR, eU, eV, eW, cS, D, at, cT, cU, d int32
	var cV, U, V, W, aV, E, t, F, G, H, I, cW, cX, au, av, aw int32
	var ax, ay, cY, cZ, X, Y, Z, aa, az, aA, aB, aC, c0, c1, ab, ac int32
	var ad, L, N, O, c2, c3, ae, aD, c4, af, u, v, J, ag, c5, c6 int32
	var c7, c8, c9, da, g, aE, db, dc, dd, ah int32
	var eX int64
	var eY float64
	_, _ = dk, dq
	aW = 0
	de = m.G0
	b = de - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aW
	df = m.G1
	eX = *(*int64)(unsafe.Add(a, uint32(df)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eX
	if l3 == aW {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aF < 0 {
		goto c
	}
	if aF == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto aj
	default:
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 112156
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak + 122975
	do = m.G10
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_Format(m, dp, ak+122397, b)
	a = m.M
c:
	dd = m.G1
	Fn388(m, dd+111990, 988, dd+2351)
	a = m.M
	ah = 0
h:
	m.G0 = b + 64
	return ah
t:
	if j != 0 {
		goto al
	}
	d = 995
a:
	cV = m.G1
	Fn388(m, cV+111990, d, cV+2351)
	a = m.M
	g = 0
b:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aE == 0 {
		ah = g
		goto h
	}
	db = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < db {
		ah = g
		goto h
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dc
	if dc != 0 {
		ah = g
		goto h
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	ah = g
	goto h
am:
	dr = m.Env.PyObject_GetAttr(m, c, aZ)
	a = m.M
	j = dr
	goto t
an:
	if w == 0 {
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a1 {
		goto c
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a2
	if a2 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
m:
	dl = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[15])))
	dm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(dm)+72))
	if a0 == 0 {
		goto am
	}
	dn = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, c, aZ)
	a = m.M
	j = dn
	goto t
r:
	if l2 != 1 {
		goto ak
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aY {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aY + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	c = aj
	goto m
s:
	aH = 0
	dg = m.G1
	dh = Fn524(m, l3, l1+l2<<2, b+56, aH, b+52, l2, aF, dg+112156, aH)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if dh < aH {
		goto an
	}
	if l2 != 0 {
		c = w
		goto m
	}
	if w != 0 {
		c = w
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai + 112156
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ai + 122975
	di = m.G10
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_Format(m, dj, ai+122397, b+32)
	a = m.M
	goto c
aj:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aX {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = aX + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG
	goto s
e:
	c5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c5 {
		goto u
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c6
	if c6 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
u:
	if u == 0 {
		goto n
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c7 {
		goto n
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c8
	if c8 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	if v == 0 {
		goto o
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c9 {
		goto o
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = da
	if da != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	g = ag
	goto b
i:
	c4 = m.G1
	Fn388(m, c4+111990, aD, c4+2351)
	a = m.M
	af = 0
	if ae == af {
		g = af
		goto b
	}
	u = af
	v = af
	J = ae
	ag = af
	goto e
j:
	c2 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c2 {
		ae = N
		aD = O
		goto i
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = c3
	if c3 != 0 {
		ae = N
		aD = O
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	ae = N
	aD = O
	goto i
k:
	if ab == 0 {
		ae = ac
		aD = ad
		goto i
	}
	L = ab
	N = ac
	O = ad
	goto j
v:
	c0 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c0 {
		ab = az
		ac = aA
		ad = aC
		goto k
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = c1
	if c1 != 0 {
		ab = az
		ac = aA
		ad = aC
		goto k
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	ab = az
	ac = aA
	ad = aC
	goto k
l:
	if Z == 0 {
		ab = X
		ac = Y
		ad = aa
		goto k
	}
	az = X
	aA = Y
	aB = Z
	aC = aa
	goto v
w:
	cY = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cY {
		X = av
		Y = aw
		Z = ax
		aa = ay
		goto l
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cZ
	if cZ != 0 {
		X = av
		Y = aw
		Z = ax
		aa = ay
		goto l
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	X = av
	Y = aw
	Z = ax
	aa = ay
	goto l
d:
	cW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cW {
		goto x
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cX
	if cX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	if E == 0 {
		X = F
		Y = G
		Z = H
		aa = I
		goto l
	}
	au = E
	av = F
	aw = G
	ax = H
	ay = I
	goto w
f:
	aV = 0
	E = aV
	t = U
	F = aV
	G = V
	H = aV
	I = W
	goto d
al:
	ds = m.G31
	if j == ds {
		goto y
	}
	dt = m.G30
	if j == dt {
		goto y
	}
	du = m.G5
	if j != du {
		goto aq
	}
y:
	dv = m.G31
	a5 = base.B2i32(j == dv)
ar:
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a6 {
		goto z
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a7
	if a7 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	if a5 == 0 {
		goto as
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a8 + 1
at:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a9
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	l = m.Env.PyObject_VectorcallMethod(m, dx, b+56, int32(-2147483647), a9)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto A
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	if bb != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	if l != 0 {
		goto au
	}
	d = 996
	goto a
aq:
	a3 = 0
	a4 = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if a3 <= a4 {
		a5 = a4
		goto ar
	}
	U = j
	V = a3
	W = 995
	goto f
B:
	cm = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cm {
		goto C
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cn
	if cn != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	if cl == 0 {
		goto av
	}
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = co
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ev
	ar = 997
	ew = m.G10
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	T = Fn399(m, ex, b+60, -2147483647)
	a = m.M
	if T == co {
		d = ar
		goto a
	}
	cp = 0
	Fn401(m, T, cp, cp)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cq {
		d = ar
		goto a
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cr
	if cr != 0 {
		d = ar
		goto a
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	d = ar
	goto a
as:
	dC = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[16])))
	dD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(dD)+72))
	if bf == 0 {
		goto aw
	}
	dE = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, c, be)
	a = m.M
	x = dE
ax:
	if x != 0 {
		goto ay
	}
	d = 1006
	goto a
au:
	dy = m.G31
	if l == dy {
		goto D
	}
	dz = m.G30
	if l == dz {
		goto D
	}
	dA = m.G5
	if l != dA {
		goto az
	}
D:
	dB = m.G31
	cl = base.B2i32(l == dB)
	goto B
az:
	bc = 0
	bd = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if bc <= bd {
		cl = bd
		goto B
	}
	U = l
	V = bc
	W = 996
	goto f
aw:
	dF = m.Env.PyObject_GetAttr(m, c, be)
	a = m.M
	x = dF
	goto ax
ay:
	aI = 0
	dG = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[11])))
	bg = Fn595(m, x, dH)
	a = m.M
	if aI <= bg {
		goto aA
	}
	aS = x
	aT = aI
	aU = 1006
E:
	ck = 0
	au = aS
	av = ck
	aw = ck
	ax = aT
	ay = aU
	goto w
aA:
	bh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bh {
		goto F
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bi
	if bi != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
F:
	if bg == 0 {
		goto aB
	}
	dI = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[16])))
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(dJ)+72))
	if bk == 0 {
		goto aC
	}
	dK = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, c, bj)
	a = m.M
	q = dK
aD:
	if q != 0 {
		goto aE
	}
	d = 1007
	goto a
G:
	aS = q
	aT = aI
	aU = 1007
	goto E
H:
	aS = A
	aT = n
	aU = 1009
	goto E
g:
	d7 = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[19])))
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(d8)+72))
	if bR == 0 {
		goto aF
	}
	d9 = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, c, bQ)
	a = m.M
	h = d9
aG:
	if h != 0 {
		goto aH
	}
	bS = 0
	ao = bS
	ap = bS
	aq = 1010
p:
	cj = m.G1
	Fn388(m, cj+111990, aq, cj+2351)
	a = m.M
	u = ao
	v = ap
	J = f
	ag = 0
	goto e
I:
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	f = bP
	goto g
aB:
	bt = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[5])))
	aL = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[17])))
	dU = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, dT, aL, dU)
	a = m.M
	if Q == 0 {
		goto aI
	}
	bu = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bu {
		n = Q
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bu + 1
	n = Q
J:
	dY = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[16])))
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = *(*int32)(unsafe.Add(a, uint32(dZ)+72))
	if by == 0 {
		goto aJ
	}
	d0 = m.T0[by].(func(*base.Module, int32, int32) int32)(m, c, bx)
	a = m.M
	z = d0
aK:
	aM = 1009
	if z != 0 {
		goto aL
	}
	bz = 0
	az = bz
	aA = bz
	aB = n
	aC = aM
	goto v
aC:
	dL = m.Env.PyObject_GetAttr(m, c, bj)
	a = m.M
	q = dL
	goto aD
aE:
	bl = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[5])))
	aJ = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[18])))
	dN = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, dM, aJ, dN)
	a = m.M
	if P == 0 {
		goto aM
	}
	bm = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bm {
		y = P
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bm + 1
	y = P
K:
	dR = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[4])))
	al = m.Env.PyNumber_Power(m, dS, q, y)
	a = m.M
	if al != 0 {
		goto aN
	}
	aK = 0
	E = q
	t = y
	F = aK
	G = aK
	H = aK
	I = 1007
	goto d
aM:
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto aO
	}
	dO = m.G11
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_GivenExceptionMatches(m, bn, dP)
	a = m.M
	if dQ == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aO:
	bo = Fn410(m, aJ)
	a = m.M
	if bo == 0 {
		goto G
	}
	y = bo
	goto K
aN:
	bp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bp {
		goto L
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bq
	if bq != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
L:
	br = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < br {
		f = al
		goto g
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bs
	if bs == 0 {
		bO = y
		bP = al
		goto I
	}
	f = al
	goto g
aI:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto M
	}
	dV = m.G11
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_GivenExceptionMatches(m, bv, dW)
	a = m.M
	if dX != 0 {
		goto aP
	}
	d = 1009
	goto a
M:
	bw = Fn410(m, aL)
	a = m.M
	if bw != 0 {
		n = bw
		goto J
	}
	d = 1009
	goto a
aP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aJ:
	d1 = m.Env.PyObject_GetAttr(m, c, bx)
	a = m.M
	z = d1
	goto aK
aL:
	bA = 0
	A = m.Env.PyNumber_Negative(m, z)
	a = m.M
	if A == 0 {
		bB = 0
		E = bB
		t = z
		F = bA
		G = bB
		H = n
		I = aM
		goto d
	}
	bC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bC {
		goto N
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bD
	if bD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
N:
	bE = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[5])))
	aN = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[18])))
	d3 = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, d2, aN, d3)
	a = m.M
	if R == 0 {
		goto aQ
	}
	bF = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bF {
		B = R
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bF + 1
	B = R
O:
	am = m.Env.PyNumber_Power(m, n, A, B)
	a = m.M
	if am != 0 {
		goto aR
	}
	E = A
	t = B
	F = bA
	G = 0
	H = n
	I = aM
	goto d
aQ:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto aS
	}
	d4 = m.G11
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_GivenExceptionMatches(m, bG, d5)
	a = m.M
	if d6 == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	bH = Fn410(m, aN)
	a = m.M
	if bH == 0 {
		goto H
	}
	B = bH
	goto O
aR:
	bI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bI {
		goto P
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bJ
	if bJ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	bK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bK {
		goto Q
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bL
	if bL != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Q:
	bM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bM {
		f = am
		goto g
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bN
	if bN != 0 {
		f = am
		goto g
	}
	bO = B
	bP = am
	goto I
aF:
	ea = m.Env.PyObject_GetAttr(m, c, bQ)
	a = m.M
	h = ea
	goto aG
aH:
	eb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ec = m.G36
	if eb != ec {
		goto aT
	}
	bT = *(*int32)(unsafe.Add(a, uint32(h)))
	if bT <= 1073741823 {
		goto aU
	}
	r = h
q:
	bX = 0
	bY = 1010
	s = Fn620(m, r, f)
	a = m.M
	if s != 0 {
		goto aV
	}
	bZ = 0
	E = bZ
	t = r
	F = bZ
	G = f
	H = bX
	I = bY
	goto d
R:
	if 1073741823 < aO {
		r = an
		goto q
	}
	bW = aO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bW
	if bW != 0 {
		r = an
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	r = an
	goto q
aT:
	bV = m.Env.PyNumber_Long(m, h)
	a = m.M
	if bV != 0 {
		goto aW
	}
	L = h
	N = f
	O = 1010
	goto j
aU:
	bU = bT + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bU
	aO = bU
	an = h
	goto R
aW:
	ed = *(*int32)(unsafe.Add(a, uint32(h)))
	aO = ed
	an = bV
	goto R
aV:
	b0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b0 {
		goto S
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b1
	if b1 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
S:
	b2 = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[5])))
	aP = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[18])))
	ef = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, ee, aP, ef)
	a = m.M
	if S == 0 {
		goto aX
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b3 {
		C = S
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = b3 + 1
	C = S
T:
	i = m.Env.PyNumber_Remainder(m, s, C)
	a = m.M
	if i != 0 {
		goto aY
	}
	E = 0
	t = C
	F = s
	G = f
	H = bX
	I = bY
	goto d
aX:
	b4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b4 == 0 {
		goto U
	}
	eg = m.G11
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_GivenExceptionMatches(m, b4, eh)
	a = m.M
	if ei != 0 {
		goto aZ
	}
	L = s
	N = f
	O = 1010
	goto j
U:
	b5 = Fn410(m, aP)
	a = m.M
	if b5 != 0 {
		C = b5
		goto T
	}
	L = s
	N = f
	O = 1010
	goto j
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
aY:
	b6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b6 {
		goto V
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b7
	if b7 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
V:
	b8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b8 {
		goto W
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b9
	if b9 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
W:
	ca = 1011
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[11])))
	cb = Fn595(m, c, ek)
	a = m.M
	if !(0 <= cb) {
		ao = i
		ap = 0
		aq = ca
		goto p
	}
	if cb == 0 {
		goto a0
	}
	cc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cc {
		e = i
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cc + 1
	e = i
X:
	el = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[20])))
	if e == ce {
		goto Y
	}
	cf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	em = m.G36
	if cf != em {
		goto a1
	}
	en = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if en&-6 != 10 {
		goto a2
	}
	eo = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aQ = base.B2i32(eo == 1)
Z:
	if aQ != 0 {
		goto Y
	}
a2:
	ch = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ch {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ch + 1
a3:
	u = i
	v = e
	J = f
	ag = e
	goto e
a0:
	cd = m.Env.PyNumber_Negative(m, i)
	a = m.M
	if cd != 0 {
		e = cd
		goto X
	}
	ao = i
	ap = 0
	aq = ca
	goto p
Y:
	er = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[21])))
	ci = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ci {
		u = i
		v = e
		J = f
		ag = aR
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = ci + 1
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[21])))
	u = i
	v = e
	J = f
	ag = et
	goto e
a1:
	ep = m.G35
	if cf == ep {
		eY = *(*float64)(unsafe.Add(a, uint32(e)+8))
		aQ = base.F64_eq(eY, float64(-1))
		goto Z
	}
	eq = m.Env.PyObject_RichCompare(m, e, ce, int32(2))
	a = m.M
	cg = Fn423(m, eq)
	a = m.M
	if 0 <= cg {
		aQ = cg
		goto Z
	}
	ao = i
	ap = e
	aq = 1012
	goto p
av:
	cs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cs {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cs + 1
a4:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ct
	ey = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	o = m.Env.PyObject_VectorcallMethod(m, ez, b+56, int32(-2147483647), ct)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cu {
		goto aa
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cv
	if cv != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	if o == 0 {
		d = 998
		goto a
	}
	eA = m.G31
	if o == eA {
		goto ab
	}
	eB = m.G30
	if o == eB {
		goto ab
	}
	eC = m.G5
	if o != eC {
		goto a5
	}
ab:
	eD = m.G31
	cy = base.B2i32(o == eD)
a6:
	cz = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cz {
		goto ac
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cA
	if cA != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ac:
	if cy == 0 {
		goto a7
	}
	eE = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[25])))
	cB = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cB {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cB + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	eF = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	cC = m.Env.PyObject_VectorcallMethod(m, eG, b+56, int32(-2147483646), int32(0))
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cD {
		goto ad
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cE
	if cE != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ad:
	if cC != 0 {
		g = cC
		goto b
	}
	d = 999
	goto a
a5:
	cw = 0
	cx = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if cw <= cx {
		cy = cx
		goto a6
	}
	U = o
	V = cw
	W = 998
	goto f
a7:
	eH = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[27])))
	eI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(eI)+72))
	if cG == 0 {
		goto a9
	}
	eJ = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, c, cF)
	a = m.M
	k = eJ
ba:
	if k != 0 {
		goto bb
	}
	d = 1001
	goto a
a9:
	eK = m.Env.PyObject_GetAttr(m, c, cF)
	a = m.M
	k = eK
	goto ba
bb:
	eL = m.G31
	if k == eL {
		goto ae
	}
	eM = m.G30
	if k == eM {
		goto ae
	}
	eN = m.G5
	if k != eN {
		goto bc
	}
ae:
	eO = m.G31
	cJ = base.B2i32(k == eO)
bd:
	cK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cK {
		goto af
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cL
	if cL != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
af:
	cM = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[5])))
	as = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[28])))
	eQ = *(*int32)(unsafe.Add(a, uint32(as)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, eP, as, eQ)
	a = m.M
	if cJ == 0 {
		goto be
	}
	if p == 0 {
		goto bf
	}
	cN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cN {
		D = p
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cN + 1
	D = p
ag:
	at = m.Env.PyNumber_Negative(m, D)
	a = m.M
	if at != 0 {
		goto bg
	}
	U = D
	V = 0
	W = 1002
	goto f
bc:
	cH = 0
	cI = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if cH <= cI {
		cJ = cI
		goto bd
	}
	U = k
	V = cH
	W = 1001
	goto f
be:
	if p == 0 {
		goto bh
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if cQ <= 1073741823 {
		goto bi
	}
	g = p
	goto b
bf:
	cO = m.Env.PyErr_Occurred(m)
	a = m.M
	if cO == 0 {
		goto ah
	}
	eR = m.G11
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = m.Env.PyErr_GivenExceptionMatches(m, cO, eS)
	a = m.M
	if eT != 0 {
		goto bj
	}
	d = 1002
	goto a
ah:
	cP = Fn410(m, as)
	a = m.M
	if cP != 0 {
		D = cP
		goto ag
	}
	d = 1002
	goto a
bj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
bh:
	cR = m.Env.PyErr_Occurred(m)
	a = m.M
	if cR == 0 {
		goto ai
	}
	eU = m.G11
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_GivenExceptionMatches(m, cR, eV)
	a = m.M
	if eW != 0 {
		goto bk
	}
	d = 1004
	goto a
bi:
	*(*int32)(unsafe.Add(a, uint32(p))) = cQ + 1
	g = p
	goto b
ai:
	cS = Fn410(m, as)
	a = m.M
	if cS != 0 {
		g = cS
		goto b
	}
	d = 1004
	goto a
bk:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ai
bg:
	cT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cT {
		g = at
		goto b
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cU
	if cU != 0 {
		g = at
		goto b
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	g = at
	goto b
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
	fV = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[30])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 64361
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 30144
	eh = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aD
	}
	bg = R + 6181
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
	ek = m.Env.PyErr_Format(m, ej, R+122397, b)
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
	Fn388(m, d7+64342, 3515, d7+2351)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar + 64361
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar + 30144
	fS = m.G10
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_Format(m, fT, ar+122397, b+32)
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
	aF = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[31])))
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
	bs = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[32])))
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
	aH = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[33])))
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
	Fn388(m, dH+64342, n, dH+2351)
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
	ea = Fn524(m, l3, l1+l2<<2, b+64, aA, b+80, l2, aw, d9+64361, aA)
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
	bg = R + 7131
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
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[34])))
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
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[34])))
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
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[35])))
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
	bt = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[32])))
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
	bX = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[15])))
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
	b3 = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[15])))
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
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[36])))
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
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[36])))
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
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[35])))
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
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[37])))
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
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[38])))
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
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[20])))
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
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[39])))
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
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[35])))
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
	fV = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[30])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 64415
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 30144
	eh = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aD
	}
	bg = R + 6181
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
	ek = m.Env.PyErr_Format(m, ej, R+122397, b)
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
	Fn388(m, d7+64396, 3545, d7+2351)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar + 64415
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar + 30144
	fS = m.G10
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_Format(m, fT, ar+122397, b+32)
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
	aF = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[31])))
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
	bs = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[32])))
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
	aH = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[33])))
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
	Fn388(m, dH+64396, n, dH+2351)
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
	ea = Fn524(m, l3, l1+l2<<2, b+64, aA, b+80, l2, aw, d9+64415, aA)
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
	bg = R + 7131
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
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[34])))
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
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[34])))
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
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[35])))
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
	bt = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[32])))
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
	bX = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[15])))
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
	b3 = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[15])))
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
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[36])))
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
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[36])))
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
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[35])))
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
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[37])))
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
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[38])))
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
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[20])))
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
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[39])))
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
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[35])))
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
	gm = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[42])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ar + 58821
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar + 30144
	ee = m.G10
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_Format(m, ef, ar+122397, b)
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
	Fn388(m, d9+58802, 4005, d9+2351)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aT + 58821
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aT + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aT + 30144
	gj = m.G10
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = m.Env.PyErr_Format(m, gk, aT+122397, b+32)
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
	bf = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[43])))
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
	Fn388(m, dO+58802, c, dO+2351)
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
	ei = Fn524(m, l3, bs, b+96, bb, b+64, l2, aq, eh+58821, bb)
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
	ed = Fn524(m, l3, bs, b+96, a5, b+64, l2, aq, ec+58821, a5)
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
	W = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[44])))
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
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[45])))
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
	O = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[25])))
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
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[48])))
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
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[48])))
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
	eT = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[45])))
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
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[48])))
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
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[48])))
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
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[48])))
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
	fo = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[45])))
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
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[48])))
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
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[48])))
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
	m.Env.PyErr_SetString(m, fQ, fO+88163)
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
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[45])))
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
	m.Env.PyErr_SetString(m, f2, f0+88163)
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
func Fn1714(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = Fn1713(m, l0, l1, 0)
	return a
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
	bd = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[56])))
	bh = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[57])))
	bi = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[58])))
	af = Fn4408(m, b+188, b+192, bg, bh, bi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[59]))) = af
	if af == 0 {
		goto a
	}
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ag
	W = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[56])))
	bl = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[61])))
	bm = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[62])))
	ah = Fn4408(m, b+184, b+192, bk, bl, bm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[63]))) = ah
	if ah == ag {
		goto a
	}
	r = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bn
	g0 = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = g0
	bo = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[56])))
	br = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[67])))
	bs = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[68])))
	ai = Fn4408(m, b+180, b+192, bq, br, bs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[69]))) = ai
	if ai == 0 {
		goto a
	}
	C = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[56])))
	bx = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[57])))
	by = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[58])))
	aj = Fn4408(m, b+176, b+192, bw, bx, by, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[71]))) = aj
	if aj == 0 {
		goto a
	}
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ak
	X = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[56])))
	bB = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[61])))
	bC = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[73])))
	al = Fn4408(m, b+172, b+192, bA, bB, bC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[74]))) = al
	if al == ak {
		goto a
	}
	s = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bD
	g1 = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = g1
	bE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[56])))
	bH = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[67])))
	bI = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[68])))
	am = Fn4408(m, b+168, b+192, bG, bH, bI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[76]))) = am
	if am == 0 {
		goto a
	}
	O = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[56])))
	bM = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[78])))
	bN = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[79])))
	an = Fn4408(m, b+164, b+192, bL, bM, bN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[80]))) = an
	if an == 0 {
		goto a
	}
	P = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[56])))
	bR = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[82])))
	bS = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[79])))
	ao = Fn4408(m, b+160, b+192, bQ, bR, bS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[83]))) = ao
	if ao == 0 {
		goto a
	}
	t = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[56])))
	bY = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[87])))
	bZ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[88])))
	ap = Fn4408(m, b+156, b+192, bX, bY, bZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[89]))) = ap
	if ap == 0 {
		goto a
	}
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aq
	Y = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[56])))
	b2 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[61])))
	b3 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[91])))
	ar = Fn4408(m, b+152, b+192, b1, b2, b3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[92]))) = ar
	if ar == aq {
		goto a
	}
	D = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[56])))
	b8 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[95])))
	b9 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[96])))
	as = Fn4408(m, b+148, b+192, b7, b8, b9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[97]))) = as
	if as == 0 {
		goto a
	}
	E = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[56])))
	ce = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[99])))
	cf = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[100])))
	at = Fn4408(m, b+144, b+192, cd, ce, cf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[101]))) = at
	if at == 0 {
		goto a
	}
	Q = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[56])))
	cj = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[103])))
	ck = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[88])))
	au = Fn4408(m, b+140, b+192, ci, cj, ck, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[104]))) = au
	if au == 0 {
		goto a
	}
	R = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[56])))
	co = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[106])))
	cp = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[107])))
	av = Fn4408(m, b+136, b+192, cn, co, cp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[108]))) = av
	if av == 0 {
		goto a
	}
	F = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[56])))
	cu = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[111])))
	cv = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[112])))
	aw = Fn4408(m, b+132, b+192, ct, cu, cv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[113]))) = aw
	if aw == 0 {
		goto a
	}
	G = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[56])))
	cA = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[115])))
	cB = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[116])))
	ax = Fn4408(m, b+128, b+192, cz, cA, cB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[117]))) = ax
	if ax == 0 {
		goto a
	}
	u = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[56])))
	cH = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[121])))
	cI = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[122])))
	ay = Fn4408(m, b+124, b+192, cG, cH, cI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[123]))) = ay
	if ay == 0 {
		goto a
	}
	S = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[56])))
	cM = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[125])))
	cN = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[126])))
	az = Fn4408(m, b+120, b+192, cL, cM, cN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[127]))) = az
	if az == 0 {
		goto a
	}
	H = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[56])))
	cS = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[129])))
	cT = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[130])))
	aA = Fn4408(m, b+116, b+192, cR, cS, cT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[131]))) = aA
	if aA == 0 {
		goto a
	}
	I = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[56])))
	cY = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[133])))
	cZ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[134])))
	aB = Fn4408(m, b+112, b+192, cX, cY, cZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[135]))) = aB
	if aB == 0 {
		goto a
	}
	J = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[56])))
	c4 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[133])))
	c5 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[137])))
	aC = Fn4408(m, b+108, b+192, c3, c4, c5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[138]))) = aC
	if aC == 0 {
		goto a
	}
	v = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[56])))
	db = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[133])))
	dc = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[141])))
	aD = Fn4408(m, b+104, b+192, da, db, dc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[142]))) = aD
	if aD == 0 {
		goto a
	}
	K = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = de
	df = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[56])))
	dh = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[145])))
	di = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[146])))
	aE = Fn4408(m, b+100, b+192, dg, dh, di, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[147]))) = aE
	if aE == 0 {
		goto a
	}
	L = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[56])))
	dn = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[145])))
	do = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[149])))
	aF = Fn4408(m, b+96, b+192, dm, dn, do, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[150]))) = aF
	if aF == 0 {
		goto a
	}
	w = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[56])))
	du = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[145])))
	dv = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[152])))
	aG = Fn4408(m, b+92, b+192, dt, du, dv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[153]))) = aG
	if aG == 0 {
		goto a
	}
	N = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[56])))
	dA = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[57])))
	dB = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[58])))
	aH = Fn4408(m, b+88, b+192, dz, dA, dB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[156]))) = aH
	if aH == 0 {
		goto a
	}
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aI
	Z = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[56])))
	dE = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[61])))
	dF = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[158])))
	aJ = Fn4408(m, b+84, b+192, dD, dE, dF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[159]))) = aJ
	if aJ == aI {
		goto a
	}
	x = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dG
	g2 = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = g2
	dH = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[56])))
	dK = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[67])))
	dL = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[68])))
	aK = Fn4408(m, b+80, b+192, dJ, dK, dL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[161]))) = aK
	if aK == 0 {
		goto a
	}
	T = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[56])))
	dP = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[163])))
	dQ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[164])))
	aL = Fn4408(m, b+76, b+192, dO, dP, dQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[165]))) = aL
	if aL == 0 {
		goto a
	}
	o = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[56])))
	dX = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[171])))
	dY = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[172])))
	aM = Fn4408(m, b+72, b+192, dW, dX, dY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[173]))) = aM
	if aM == 0 {
		goto a
	}
	p = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[56])))
	d5 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[171])))
	d6 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[172])))
	aN = Fn4408(m, b+68, b+192, d4, d5, d6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[175]))) = aN
	if aN == 0 {
		goto a
	}
	q = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[56])))
	ed = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[171])))
	ee = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[177])))
	aO = Fn4408(m, b+64, b+192, ec, ed, ee, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[178]))) = aO
	if aO == 0 {
		goto a
	}
	y = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[56])))
	ek = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[180])))
	el = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[181])))
	aP = Fn4408(m, b+60, b+192, ej, ek, el, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[182]))) = aP
	if aP == 0 {
		goto a
	}
	z = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = em
	en = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[56])))
	er = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[180])))
	es = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[181])))
	aQ = Fn4408(m, b+56, b+192, eq, er, es, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[184]))) = aQ
	if aQ == 0 {
		goto a
	}
	A = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[56])))
	ey = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[180])))
	ez = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[186])))
	aR = Fn4408(m, b+52, b+192, ex, ey, ez, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[187]))) = aR
	if aR == 0 {
		goto a
	}
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aS
	aa = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[56])))
	eC = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[189])))
	eD = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[190])))
	aT = Fn4408(m, b+48, b+192, eB, eC, eD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[191]))) = aT
	if aT == aS {
		goto a
	}
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aU
	ab = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[56])))
	eG = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[193])))
	eH = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[194])))
	aV = Fn4408(m, b+44, b+192, eF, eG, eH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[195]))) = aV
	if aV == aU {
		goto a
	}
	j = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[56])))
	eT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[202])))
	eU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[203])))
	aW = Fn4408(m, b+40, b+192, eS, eT, eU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[204]))) = aW
	if aW == 0 {
		goto a
	}
	k = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[56])))
	e6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[202])))
	e7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[206])))
	aX = Fn4408(m, b+36, b+192, e5, e6, e7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[207]))) = aX
	if aX == 0 {
		goto a
	}
	l = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[56])))
	fj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[202])))
	fk = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[209])))
	aY = Fn4408(m, b+32, b+192, fi, fj, fk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[210]))) = aY
	if aY == 0 {
		goto a
	}
	d = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	fy = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[202])))
	fz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[214])))
	aZ = Fn4408(m, b+28, b+192, fx, fy, fz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[215]))) = aZ
	if aZ == 0 {
		goto a
	}
	e = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[56])))
	fN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[202])))
	fO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[217])))
	a0 = Fn4408(m, b+24, b+192, fM, fN, fO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[218]))) = a0
	if a0 == 0 {
		goto a
	}
	f = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[56])))
	f2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[202])))
	f3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[220])))
	a1 = Fn4408(m, b+20, b+192, f1, f2, f3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[221]))) = a1
	if a1 == 0 {
		goto a
	}
	g = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[56])))
	gg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[202])))
	gh = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[224])))
	a2 = Fn4408(m, b+16, b+192, gf, gg, gh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[225]))) = a2
	if a2 == 0 {
		goto a
	}
	h = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[56])))
	gv = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[202])))
	gw = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[224])))
	a3 = Fn4408(m, b+12, b+192, gu, gv, gw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[227]))) = a3
	if a3 == 0 {
		goto a
	}
	i = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[56])))
	gJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[202])))
	gK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[229])))
	a4 = Fn4408(m, b+8, b+192, gI, gJ, gK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[230]))) = a4
	if a4 == 0 {
		goto a
	}
	U = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[56])))
	gO = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[232])))
	gP = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[233])))
	a5 = Fn4408(m, b+4, b+192, gN, gO, gP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[234]))) = a5
	if a5 == 0 {
		goto a
	}
	n = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[56])))
	gY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[202])))
	gZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[237])))
	a6 = Fn4408(m, b, b+192, gX, gY, gZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[238]))) = a6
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
	eK = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eK
	gY = *(*int64)(unsafe.Add(a, uint32(bA)+uint32(_consts[240])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB + 13017
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB + 30144
	eN = m.G10
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = m.Env.PyErr_Format(m, eO, aB+122397, b+48)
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
	Fn7555(m, eI+12973, 224, eI+695)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a5 + 13017
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a5 + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a5 + 30144
	gV = m.G10
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.Env.PyErr_Format(m, gW, a5+122397, b+80)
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
	bL = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[241])))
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
	Fn7555(m, ev+12973, l, ev+695)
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
	eR = Fn7665(m, l3, bB, b+104, b+120, l2, aA, eQ+13017)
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
	eM = Fn7665(m, l3, bB, b+104, b+120, l2, aA, eL+13017)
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
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[242])))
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
	bW = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[243])))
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
	bY = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[244])))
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
	b9 = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[243])))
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
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[245])))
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
	ed = 30144
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ec + ed
	gQ = m.G25
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = m.Env.PyErr_Format(m, gR, ec+59132, b+32)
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
	dV = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[246])))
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
	cb = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[247])))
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
	aC = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[243])))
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
	cl = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[247])))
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
	S = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[248])))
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
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[249])))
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
	cY = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[250])))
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
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[251])))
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
	fN = m.Env.PyErr_Format(m, fM, fK+122481, b)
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
	cG = 30144
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cF + cG
	fO = m.G25
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = m.Env.PyErr_Format(m, fP, cF+59132, b+16)
	a = m.M
	z = g
	N = d
	O = c
	P = cE
	Q = bh
	goto c
bB:
	cG = 122975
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
	c9 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[252])))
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
	dg = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[243])))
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
	di = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[253])))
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
	dz = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[243])))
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
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[254])))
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
	dB = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[252])))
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
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[255])))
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
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[256])))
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
	ed = 122975
	goto a0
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
	gD = *(*int64)(unsafe.Add(a, uint32(eI)+uint32(_consts[257])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ai + 86940
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai + 122975
	eR = m.G10
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = m.Env.PyErr_Format(m, eS, ai+122397, b)
	a = m.M
f:
	eG = m.G1
	Fn10781(m, eG+86891, 1014, eG+884)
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
	Fn10781(m, ey+86891, ad, ey+884)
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
	bx = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[258])))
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
	eK = Fn10947(m, l3, l1+l2<<2, b+64, b+60, l2, aH, eJ+86940)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag + 86940
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag + 122975
	eL = m.G10
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_Format(m, eM, ag+122397, b+32)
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
	bM = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[259])))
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
	bP = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[260])))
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
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[261])))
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
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[262])))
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
	Fn10781(m, cB+86891, 1018, cB+884)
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
	Fn10781(m, cJ+86891, 1018, cJ+884)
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
	fL = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[264])))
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
	dt = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[265])))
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
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[266])))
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
	Fn10781(m, dV+86891, 1032, dV+884)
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
	Fn10781(m, dZ+86891, 1032, dZ+884)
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
	gt = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[264])))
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
func Fn11491(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn11344(m, l0)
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
	Fn11484(m)
	a = m.M
	Fn11333(m, es+50792, S, es+1070)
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
	Fn11306(m, aA)
	a = m.M
	Fn11306(m, C)
	a = m.M
	Fn11306(m, C)
	a = m.M
	Fn11492(m, aj, b+32, b+28, b+24)
	a = m.M
	Fn11486(m, aj, b+44, b+40, b+36)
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
	Fn11493(m, aj, gc, gd, ge)
	a = m.M
	gf = *(*int32)(unsafe.Add(a, uint32(b)+44))
	gg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	gh = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn11361(m, aj, gf, gg, gh)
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
	fQ = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[268])))
	bc = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[269])))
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
	dG = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[270])))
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
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f3
	dS = 0
	f4 = Fn11330(m, ah, dR, dP, dS)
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
	dZ = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[272])))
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
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[273])))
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
	Fn11333(m, cP+50765, N, cP+1070)
	a = m.M
	Fn11486(m, l1, b+56, b+52, b+48)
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
	fx = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[268])))
	a8 = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[269])))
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
	cY = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[270])))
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
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fL
	c9 = 0
	as = Fn11330(m, ae, c7, c8, c9)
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
	b8 = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[272])))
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
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[275])))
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
	ci = Fn11483(m, l0, L, b+60)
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
	eX = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[268])))
	aO = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[269])))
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
	bP = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[270])))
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
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fb
	bY = 0
	X = Fn11330(m, F, am, an, bY)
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
	m.Env.PyErr_SetString(m, eA, ey+77816)
	a = m.M
	g = l1
	h = bj
	goto a
a5:
	eB = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[277])))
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
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[278])))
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
	bx = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[272])))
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
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[279])))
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
	aP = Fn11336(m, aO)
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
	cX = Fn11336(m, a8)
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
	bd = Fn11336(m, bc)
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
func Fn11909(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn11712(m, l0)
	a = m.M
	goto p
a:
	gp = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if gp == 0 {
		goto c
	}
	dY = m.G1
	Fn11914(m)
	a = m.M
	Fn11698(m, dY+14236, b, dY+1643)
	a = m.M
	goto c
e:
	ec = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[282])))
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
	m.Env.PyErr_SetString(m, d6, d4+77816)
	a = m.M
	b = a6
	goto a
ax:
	a7 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[280])))
	aA = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[281])))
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
	ba = Fn11701(m, aA)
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
	g = Fn11686(m, I, bk, bl, bm)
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
	en = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[280])))
	aE = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[286])))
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
	bA = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[287])))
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
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e4
	ao = 431
	e5 = m.G25
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	P = Fn11686(m, e6, c+4, -2147483647, aL)
	a = m.M
	if P == aL {
		b = ao
		goto a
	}
	aM = 0
	Fn11732(m, P, aM, aM, aM)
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
	bU = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[283])))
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
	bz = Fn11701(m, aE)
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
	h = Fn11686(m, K, bI, bJ, bK)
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
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[285])))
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
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[284])))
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
	O = Fn11686(m, e2, c+4, -2147483647, b1)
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
	Fn11732(m, O, aK, aK, aK)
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
	e8 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[280])))
	aO = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[289])))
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
	cf = Fn11911(m, d, w)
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
	fd = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[280])))
	aP = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[290])))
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
	cm = Fn11911(m, d, y)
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
	ce = Fn11701(m, aO)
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
	aq = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[291])))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[292])))
	if cM < 1 {
		goto S
	}
	fF = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	if fF != 16 {
		goto S
	}
	cN = m.G1
	cO = cM + -1
	*(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[292]))) = cO
	W = *(*int32)(unsafe.Add(a, uint32(cN+974084+cO<<2)+2168))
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
	fJ = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[293])))
	fK = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[294])))
	fL = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[295])))
	fM = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[296])))
	fN = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[297])))
	i = Fn11910(m, fJ, fI+7244, fK, B, fL, fM, fN)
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
	fQ = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[298])))
	fR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fS = m.G25
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	if fR == fQ {
		goto bd
	}
	cX = 61410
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
	fi = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[280])))
	aQ = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[299])))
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
	cv = Fn11911(m, d, z)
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
	cl = Fn11701(m, aP)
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
	cu = Fn11701(m, aQ)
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
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[300])))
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
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[284])))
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
	V = Fn11686(m, fE, c+4, -2147483647, cE)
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
	Fn11732(m, V, aS, aS, aS)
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
	fV = Fn11720(m, i, fU, c, as)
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
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f1
	at = 438
	f2 = m.G10
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	Z = Fn11686(m, f3, c+4, -2147483647, aW)
	a = m.M
	if Z == aW {
		b = at
		goto a
	}
	aX = 0
	Fn11732(m, Z, aX, aX, aX)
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
	Fn11698(m, cY+32083, ar, cY+1643)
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
	cX = 61438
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
	f4 = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[280])))
	aY = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[302])))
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
	dd = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[303])))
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
	dc = Fn11701(m, aY)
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
	dn = Fn11686(m, ab, dm, dl, a1)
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
	gf = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[280])))
	a2 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[304])))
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
	ae = Fn11686(m, ad, dB, dA, dC)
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
	dI = Fn11913(m, l0, ae, c+28)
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
	dv = Fn11701(m, a2)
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
	eA = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eA
	gV = *(*int64)(unsafe.Add(a, uint32(bJ)+uint32(_consts[306])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ar + 5054
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar + 30144
	eD = m.G10
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_Format(m, eE, ar+122397, b)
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
	Fn13806(m, ey+5028, 578, ey+2690)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aR + 5054
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aR + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aR + 30144
	gS = m.G10
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_Format(m, gT, aR+122397, b+32)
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
	eN = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[307])))
	a3 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[308])))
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
	eS = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[307])))
	a4 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[309])))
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
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[310])))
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
	e1 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[307])))
	a7 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[309])))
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
	fN = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[307])))
	bj = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[308])))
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
	fS = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[307])))
	bk = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[309])))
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
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[311])))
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
	f1 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[307])))
	bn = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[309])))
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
	Fn13806(m, ee+5028, o, ee+2690)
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
	eH = Fn14062(m, l3, bK, b+80, aZ, b+64, l2, aq, eG+5054, aZ)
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
	eC = Fn14062(m, l3, bK, b+80, aW, b+64, l2, aq, eB+5054, aW)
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
	Fn13806(m, eh+5028, bI, eh+2690)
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
	Fn13806(m, dB+5028, aJ, dB+2690)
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
	Fn13806(m, cN+5028, 584, cN+2690)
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
	ck = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[312])))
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
	cr = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[313])))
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
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[314])))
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
	fG = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[317])))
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
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[314])))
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
	de = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[312])))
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
	dj = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[313])))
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
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[314])))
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
	gH = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[317])))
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
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[314])))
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
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[318])))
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
