//go:build !arm64 && !amd64

package p85

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p84"
	"unsafe"
)

func Fn761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bA, d9, b, ea, a9, ba, bB, bb, eb, ec, aG, aH, ed, ee, ef, eg int32
	var aa, bC, bD, aI, bE, d, eh, bF, ei, bG, ej, aJ, ek, el, em, bH int32
	var en, c, eo, bI, ep, bJ, eq, er, o, bK, es, bc, et, ab, bL, bM int32
	var eu, ev, ew, bN, i, ex, bO, ey, bP, ez, eA, G, H, eB, eC, bd int32
	var be, bQ, bR, bS, bT, ac, I, bU, bV, bW, f, bX, bY, bZ, b0, b1 int32
	var b2, bf, b3, eD, bg, eE, ad, b4, b5, eF, eG, eH, b6, b7, h, eI int32
	var b8, eJ, b9, eK, eL, k, aK, eM, ca, eN, cb, eO, eP, p, cc, cd int32
	var eQ, ce, eR, cf, eS, eT, s, bh, eU, eV, bi, bj, cg, ch, ci, cj int32
	var t, J, ck, cl, eW, u, cm, g, cn, co, cp, cq, cr, cs, ct, cu int32
	var cv, cw, cx, cy, ae, cz, cA, cB, cC, cD, cE, cF, eX, bk, eY, af int32
	var cG, cH, eZ, e0, e1, cI, e, cJ, e2, bl, e3, ag, cK, cL, e4, e5 int32
	var e6, cM, j, e7, cN, e8, cO, e9, fa, K, cP, fb, fc, bm, bn, cQ int32
	var cR, cS, cT, ah, L, cU, cV, cW, l, cX, cY, cZ, c0, c1, c2, fd int32
	var c3, fe, c4, ff, fg, n, fh, c5, fi, c6, fj, fk, q, bo, c7, bp int32
	var fl, fm, N, c8, c9, fn, fo, bq, br, da, db, dc, dd, v, de, O int32
	var df, fp, w, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds int32
	var dt, du, dv, P, dw, dx, dy, dz, dA, dB, bs, bt, bu, bv, bw, bx int32
	var by, bz, dC, dD, dE, dF, dG, dH, dI, x, y, z, A, B, C, D int32
	var E, dJ, dK, ai, aj, ak, al, am, an, ao, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, dL, dM, ap, aq, ar, as, at, au, av, aT, aU, aV, aW, aX int32
	var aY, aZ, dN, dO, aw, F, ax, ay, az, aA, dP, dQ, a0, a1, a2, a3 int32
	var a4, dR, dS, aB, aC, aD, aE, Q, R, S, T, dT, dU, a5, a6, a7 int32
	var dV, dW, dX, U, V, W, dY, X, Y, Z, dZ, d0, d1, d2, d3, d4 int32
	var d5, d6, r, a8, d7, d8, aF int32
	var fq int64
	_, _ = ef, em
	bA = 0
	d9 = m.G0
	b = d9 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bA
	ea = m.G1
	fq = *(*int64)(unsafe.Add(a, uint32(ea)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fq
	if l3 == bA {
		goto u
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a9 <= -1 {
		goto a
	}
	if a9 == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto ad
	default:
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ + 82293
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aJ + 99017
	ek = m.G26
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_Format(m, el, aJ+98397, b)
	a = m.M
a:
	bH = m.G1
	Fn508(m, bH+82230, 1074, bH+2099)
	a = m.M
	aF = 0
c:
	m.G0 = b + 96
	return aF
w:
	if c == 0 {
		goto af
	}
	eo = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[2])))
	ep = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(ep)+72))
	if bJ == 0 {
		goto ag
	}
	eq = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, c, bI)
	a = m.M
	o = eq
ah:
	if o != 0 {
		goto ai
	}
	dW = 1076
aj:
	dX = 0
	U = dW
	V = dX
	W = dX
b:
	dY = m.G1
	Fn508(m, dY+82230, U, dY+2099)
	a = m.M
	X = 0
	Y = V
	Z = W
x:
	dZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dZ {
		goto y
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d0
	if d0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if o == 0 {
		goto k
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d1 {
		goto k
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d2
	if d2 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	if Z == 0 {
		goto l
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < d3 {
		goto l
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = d4
	if d4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
l:
	if Y == 0 {
		r = X
		goto d
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < d5 {
		r = X
		goto d
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = d6
	if d6 != 0 {
		r = X
		goto d
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	r = X
d:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a8 == 0 {
		aF = r
		goto c
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < d7 {
		aF = r
		goto c
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = d8
	if d8 != 0 {
		aF = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	aF = r
	goto c
ak:
	en = m.Env.PyObject_GetAttr(m, d, bF)
	a = m.M
	c = en
	goto w
m:
	eh = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[1])))
	ei = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(ei)+72))
	if bG == 0 {
		goto ak
	}
	ej = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, d, bF)
	a = m.M
	c = ej
	goto w
u:
	if l2 != 1 {
		goto ae
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	bE = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bE {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bE + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI
	d = aI
	goto m
v:
	bb = 0
	eb = m.G1
	ec = Fn641(m, l3, l1+l2<<2, b+64, bb, b+60, l2, a9, eb+82293, bb)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ec < bb {
		aa = aG
		goto am
	}
	if l2 != 0 {
		d = aG
		goto m
	}
	if aG != 0 {
		d = aG
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aH + 82293
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aH + 99017
	ed = m.G26
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_Format(m, ee, aH+98397, b+32)
	a = m.M
	eg = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aa = eg
am:
	if aa == 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bC {
		goto a
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bD
	if bD != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto a
ad:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	bB = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bB {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = bB + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ba
	goto v
z:
	dW = 1077
	goto aj
e:
	dV = m.G1
	Fn508(m, dV+82230, a5, dV+2099)
	a = m.M
	X = 0
	Y = a6
	Z = a7
	goto x
f:
	dT = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dT {
		a5 = Q
		a6 = S
		a7 = T
		goto e
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dU
	if dU != 0 {
		a5 = Q
		a6 = S
		a7 = T
		goto e
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	a5 = Q
	a6 = S
	a7 = T
	goto e
g:
	if aC == 0 {
		a5 = aB
		a6 = aD
		a7 = aE
		goto e
	}
	Q = aB
	R = aC
	S = aD
	T = aE
	goto f
A:
	dR = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dR {
		aB = a0
		aC = a2
		aD = a3
		aE = a4
		goto g
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = dS
	if dS != 0 {
		aB = a0
		aC = a2
		aD = a3
		aE = a4
		goto g
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	aB = a0
	aC = a2
	aD = a3
	aE = a4
	goto g
h:
	if F == 0 {
		goto n
	}
	dP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dP {
		goto n
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dQ
	if dQ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	if ax == 0 {
		aB = aw
		aC = ay
		aD = az
		aE = aA
		goto g
	}
	a0 = aw
	a1 = ax
	a2 = ay
	a3 = az
	a4 = aA
	goto A
B:
	dN = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dN {
		aw = aT
		F = aV
		ax = aW
		ay = aX
		az = aY
		aA = aZ
		goto h
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = dO
	if dO != 0 {
		aw = aT
		F = aV
		ax = aW
		ay = aX
		az = aY
		aA = aZ
		goto h
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	aw = aT
	F = aV
	ax = aW
	ay = aX
	az = aY
	aA = aZ
	goto h
i:
	if aq == 0 {
		aw = ap
		F = ar
		ax = as
		ay = at
		az = au
		aA = av
		goto h
	}
	aT = ap
	aU = aq
	aV = ar
	aW = as
	aX = at
	aY = au
	aZ = av
	goto B
C:
	dL = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dL {
		ap = aL
		aq = aN
		ar = aO
		as = aP
		at = aQ
		au = aR
		av = aS
		goto i
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dM
	if dM != 0 {
		ap = aL
		aq = aN
		ar = aO
		as = aP
		at = aQ
		au = aR
		av = aS
		goto i
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	ap = aL
	aq = aN
	ar = aO
	as = aP
	at = aQ
	au = aR
	av = aS
	goto i
o:
	eI = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[7])))
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(eJ)+72))
	if b9 == 0 {
		goto ao
	}
	eK = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, c, b8)
	a = m.M
	k = eK
ap:
	if k != 0 {
		goto aq
	}
	aK = 0
	aT = 1078
	aU = h
	aV = aK
	aW = aK
	aX = aK
	aY = aK
	aZ = f
	goto B
af:
	b7 = m.G1
	Fn508(m, b7+82230, 1075, b7+2099)
	a = m.M
	r = 0
	goto d
ag:
	er = m.Env.PyObject_GetAttr(m, c, bI)
	a = m.M
	o = er
	goto ah
ai:
	bK = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[3])))
	bc = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[4])))
	et = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, es, bc, et)
	a = m.M
	if ab == 0 {
		goto ar
	}
	bL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bL {
		i = ab
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bL + 1
	i = ab
D:
	ex = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[5])))
	ey = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(ey)+72))
	if bP == 0 {
		goto as
	}
	ez = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, d, bO)
	a = m.M
	G = ez
at:
	if G != 0 {
		goto au
	}
	H = 0
	aL = 1077
	aM = i
	aN = H
	aO = H
	aP = H
	aQ = H
	aR = H
	aS = H
	goto C
ar:
	bM = m.Env.PyErr_Occurred(m)
	a = m.M
	if bM == 0 {
		goto av
	}
	eu = m.G8
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_GivenExceptionMatches(m, bM, ev)
	a = m.M
	if ew == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	bN = Fn509(m, bc)
	a = m.M
	if bN == 0 {
		goto z
	}
	i = bN
	goto D
as:
	eA = m.Env.PyObject_GetAttr(m, d, bO)
	a = m.M
	G = eA
	goto at
au:
	eB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eC = m.G32
	if eB == eC {
		goto aw
	}
	ac = i
	I = 0
	bU = -2147483646
	bV = b + 68
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	bW = 0
	f = Fn492(m, ac, bV, bU, bW)
	a = m.M
	if I == bW {
		goto p
	}
	bX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bX {
		goto p
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bY
	if bY != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
p:
	bZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bZ {
		goto E
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b0
	if b0 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
E:
	b1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b1 {
		goto F
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b2
	if b2 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
F:
	bf = 0
	if f != 0 {
		goto ay
	}
	U = 1077
	V = bf
	W = 0
	goto b
aw:
	bd = *(*int32)(unsafe.Add(a, uint32(i)+8))
	be = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < bQ {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = bQ + 1
az:
	bR = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < bR {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = bR + 1
aA:
	bS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bS {
		goto G
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bT
	if bT != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	ac = bd
	I = be
	bU = 3
	bV = b + 64
	goto ax
ay:
	b3 = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[3])))
	bg = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[6])))
	eE = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, eD, bg, eE)
	a = m.M
	if ad == 0 {
		goto aB
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b4 {
		h = ad
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = b4 + 1
	h = ad
	goto o
aB:
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto H
	}
	eF = m.G8
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_GivenExceptionMatches(m, b5, eG)
	a = m.M
	if eH != 0 {
		goto aC
	}
	U = 1078
	V = bf
	W = f
	goto b
H:
	b6 = Fn509(m, bg)
	a = m.M
	if b6 != 0 {
		h = b6
		goto o
	}
	U = 1078
	V = bf
	W = f
	goto b
aC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
ao:
	eL = m.Env.PyObject_GetAttr(m, c, b8)
	a = m.M
	k = eL
	goto ap
aq:
	eM = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[8])))
	eN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(eN)+72))
	if cb == 0 {
		goto aD
	}
	eO = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, c, ca)
	a = m.M
	p = eO
aE:
	cc = 0
	if p != 0 {
		goto aF
	}
	cd = 0
	dC = 1079
	dD = cd
	dE = k
	dF = h
	dG = cd
	dH = cc
aG:
	dI = 0
	x = dC
	y = dD
	z = dE
	A = dF
	B = dI
	C = dI
	D = dG
	E = dH
j:
	dJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dJ {
		ai = x
		aj = y
		ak = A
		al = B
		am = C
		an = D
		ao = E
		goto q
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dK
	if dK != 0 {
		ai = x
		aj = y
		ak = A
		al = B
		am = C
		an = D
		ao = E
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	ai = x
	aj = y
	ak = A
	al = B
	am = C
	an = D
	ao = E
q:
	if aj == 0 {
		ap = ai
		aq = ak
		ar = al
		as = am
		at = an
		au = ao
		av = f
		goto i
	}
	aL = ai
	aM = aj
	aN = ak
	aO = al
	aP = am
	aQ = an
	aR = ao
	aS = f
	goto C
aD:
	eP = m.Env.PyObject_GetAttr(m, c, ca)
	a = m.M
	p = eP
	goto aE
aF:
	eQ = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[9])))
	eR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(eR)+72))
	if cf == 0 {
		goto aH
	}
	eS = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, c, ce)
	a = m.M
	s = eS
aI:
	if s != 0 {
		goto aJ
	}
	bh = 0
	x = 1080
	y = bh
	z = k
	A = h
	B = p
	C = bh
	D = bh
	E = cc
	goto j
aH:
	eT = m.Env.PyObject_GetAttr(m, c, ce)
	a = m.M
	s = eT
	goto aI
aJ:
	eU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eV = m.G32
	if eU == eV {
		goto aK
	}
	t = 0
	J = h
	ck = b + 64 | 4
	cl = -2147483648
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	eW = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[10])))
	if u == 0 {
		cz = t
		cA = k
		cB = J
		cC = p
		cD = s
		goto aM
	}
	cm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cm {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cm + 1
aN:
	g = m.Env.PyObject_Vectorcall(m, J, ck, cl, u)
	a = m.M
	if t == 0 {
		goto r
	}
	cn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cn {
		goto r
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = co
	if co != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	cp = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cp {
		goto I
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cq
	if cq != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
I:
	cr = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cr {
		goto J
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cs
	if cs != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
J:
	ct = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ct {
		goto K
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cu
	if cu != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
K:
	cv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cv {
		goto L
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cw
	if cw != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
L:
	cx = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cx {
		goto M
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cy
	if cy != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
M:
	if g != 0 {
		goto aO
	}
	ae = 0
	cz = ae
	cA = ae
	cB = ae
	cC = ae
	cD = ae
aM:
	cE = 0
	bs = 1078
	bt = cz
	bu = cA
	bv = cB
	bw = cC
	bx = cD
	by = cE
	bz = cE
aP:
	if bu == 0 {
		ai = bs
		aj = bt
		ak = bv
		al = bw
		am = bx
		an = by
		ao = bz
		goto q
	}
	x = bs
	y = bt
	z = bu
	A = bv
	B = bw
	C = bx
	D = by
	E = bz
	goto j
aK:
	bi = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cg {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = cg + 1
aQ:
	ch = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ch {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = ch + 1
aR:
	ci = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ci {
		goto N
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cj
	if cj != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
N:
	t = bj
	J = bi
	ck = b + 64
	cl = 1
	goto aL
aO:
	cF = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[3])))
	bk = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[11])))
	eY = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, eX, bk, eY)
	a = m.M
	if af == 0 {
		goto aS
	}
	cG = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cG {
		e = af
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cG + 1
	e = af
O:
	cJ = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[3])))
	bl = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[12])))
	e3 = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, e2, bl, e3)
	a = m.M
	if ag == 0 {
		goto aT
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cK {
		j = ag
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cK + 1
	j = ag
P:
	e7 = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[13])))
	e8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(e8)+72))
	if cO == 0 {
		goto aU
	}
	e9 = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, d, cN)
	a = m.M
	K = e9
aV:
	if K != 0 {
		goto aW
	}
	cP = 0
	dC = 1082
	dD = cP
	dE = j
	dF = cP
	dG = e
	dH = g
	goto aG
aS:
	cH = m.Env.PyErr_Occurred(m)
	a = m.M
	if cH == 0 {
		goto Q
	}
	eZ = m.G8
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_GivenExceptionMatches(m, cH, e0)
	a = m.M
	if e1 != 0 {
		goto aX
	}
	U = 1082
	V = g
	W = f
	goto b
Q:
	cI = Fn509(m, bk)
	a = m.M
	if cI != 0 {
		e = cI
		goto O
	}
	U = 1082
	V = g
	W = f
	goto b
aX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
aT:
	cL = m.Env.PyErr_Occurred(m)
	a = m.M
	if cL == 0 {
		goto R
	}
	e4 = m.G8
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = m.Env.PyErr_GivenExceptionMatches(m, cL, e5)
	a = m.M
	if e6 != 0 {
		goto aY
	}
	Q = 1082
	R = e
	S = g
	T = f
	goto f
R:
	cM = Fn509(m, bl)
	a = m.M
	if cM != 0 {
		j = cM
		goto P
	}
	Q = 1082
	R = e
	S = g
	T = f
	goto f
aY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
aU:
	fa = m.Env.PyObject_GetAttr(m, d, cN)
	a = m.M
	K = fa
	goto aV
aW:
	fb = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fc = m.G32
	if fb == fc {
		goto aZ
	}
	ah = j
	L = 0
	cU = -2147483646
	cV = b + 68
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	cW = 0
	l = Fn492(m, ah, cV, cU, cW)
	a = m.M
	if L == cW {
		goto s
	}
	cX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cX {
		goto s
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cY
	if cY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
s:
	cZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cZ {
		goto S
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c0
	if c0 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
S:
	c1 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c1 {
		goto T
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = c2
	if c2 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
T:
	if l != 0 {
		goto a1
	}
	Q = 1082
	R = e
	S = g
	T = f
	goto f
aZ:
	bm = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cQ {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = cQ + 1
a2:
	cR = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cR {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cR + 1
a3:
	cS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cS {
		goto U
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cT
	if cT != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
U:
	ah = bm
	L = bn
	cU = 3
	cV = b + 64
	goto a0
a1:
	fd = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[14])))
	fe = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(fe)+72))
	if c4 == 0 {
		goto a4
	}
	ff = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, d, c3)
	a = m.M
	n = ff
a5:
	if n != 0 {
		goto a6
	}
	a0 = 1083
	a1 = l
	a2 = e
	a3 = g
	a4 = f
	goto A
a4:
	fg = m.Env.PyObject_GetAttr(m, d, c3)
	a = m.M
	n = fg
	goto a5
a6:
	fh = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[15])))
	fi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(fi)+72))
	if c6 == 0 {
		goto a7
	}
	fj = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, d, c5)
	a = m.M
	q = fj
a8:
	if q != 0 {
		goto a9
	}
	bo = 0
	x = 1084
	y = bo
	z = n
	A = bo
	B = bo
	C = l
	D = e
	E = g
	goto j
a7:
	fk = m.Env.PyObject_GetAttr(m, d, c5)
	a = m.M
	q = fk
	goto a8
a9:
	c7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c7 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c7 + 1
ba:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bp
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	N = m.Env.PyObject_VectorcallMethod(m, fm, b+64, int32(-2147483647), bp)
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
	if N == 0 {
		x = 1085
		y = q
		z = n
		A = bp
		B = 0
		C = l
		D = e
		E = g
		goto j
	}
	fn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fo = m.G32
	if fn == fo {
		goto bb
	}
	v = 0
	de = b + 64 | 4
	O = e
	df = -2147483647
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	fp = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[17])))
	if w == 0 {
		dw = q
		dx = n
		dy = v
		dz = N
		dA = l
		dB = O
		goto bd
	}
	dg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dg {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = dg + 1
be:
	dh = m.Env.PyObject_Vectorcall(m, O, de, df, w)
	a = m.M
	if v == 0 {
		goto t
	}
	di = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < di {
		goto t
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dj
	if dj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
t:
	dk = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dk {
		goto W
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dl
	if dl != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
W:
	dm = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dm {
		goto X
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dn
	if dn != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
X:
	do = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < do {
		goto Y
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dp
	if dp != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Y:
	dq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dq {
		goto Z
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dr
	if dr != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
Z:
	ds = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ds {
		goto aa
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dt
	if dt != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aa:
	du = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < du {
		goto ab
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dv
	if dv != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ab:
	if dh != 0 {
		X = dh
		Y = g
		Z = f
		goto x
	}
	P = 0
	dw = P
	dx = P
	dy = P
	dz = P
	dA = P
	dB = P
bd:
	bs = 1082
	bt = dw
	bu = dx
	bv = dy
	bw = dz
	bx = dA
	by = dB
	bz = g
	goto aP
bb:
	bq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	br = *(*int32)(unsafe.Add(a, uint32(e)+12))
	da = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < da {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = da + 1
bf:
	db = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < db {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = db + 1
bg:
	dc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dc {
		goto ac
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dd
	if dd != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ac:
	v = br
	de = b + 64
	O = bq
	df = 2
	goto bc
}
func Fn3002(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dI, b, ay, dJ, az, aA, be, aB, bf, aC, bg, aD, bh, aE, dK, dL int32
	var bi, dM, bj, dN, bk, aF, bl, dO, X, bm, aG, bn, dP, bo, dQ, bp int32
	var aH, dR, Y, dS, dT, dU, Z, bq, br, B, aa, bs, bt, ab, bu, bv int32
	var bw, ac, bx, aI, aJ, aK, aL, by, dV, bz, dW, bA, aM, dX, ad, bB int32
	var aN, dY, bC, dZ, bD, ae, C, t, D, bE, d0, d1, bF, u, E, d2 int32
	var bG, bH, bI, d3, d4, d5, af, bJ, bK, ag, bL, bM, ah, bN, bO, bP int32
	var bQ, d6, d7, c, bR, bS, bT, d8, d9, ea, eb, bU, bV, I, bW, g int32
	var bX, ec, ed, bY, bZ, b0, b1, ai, aj, ak, ee, b2, aO, al, e, b3 int32
	var z, h, i, ef, eg, b4, eh, aP, b5, aQ, b6, aR, b7, aS, b8, b9 int32
	var ei, ej, ek, ca, cb, cc, cd, ce, cf, cg, d, ch, ci, el, em, cj int32
	var ck, am, cl, en, cm, aT, cn, co, J, eo, ep, eq, er, aU, cp, cq int32
	var es, et, eu, an, cr, aV, cs, ct, cu, aW, K, L, cv, cw, f, cx int32
	var cy, ev, aX, A, N, cz, ew, ex, cA, cB, cC, cD, cE, j, v, cF int32
	var cG, cH, cI, cJ, ey, aY, ez, O, cK, cL, eA, eB, eC, cM, k, eD int32
	var eE, aZ, a0, cN, cO, cP, cQ, cR, P, F, cS, a1, cT, cU, cV, cW int32
	var a2, l, cX, eF, a3, eG, a4, cY, cZ, ao, a5, c0, c1, a6, a7, c2 int32
	var c3, c4, c5, eH, c6, c7, eI, eJ, eK, c8, c9, da, ap, db, aq, ar int32
	var as, at, a8, a9, Q, ba, bb, bc, dc, dd, R, S, T, U, V, de int32
	var df, n, o, p, q, r, dg, dh, di, dj, dk, dl, dm, dn, do, dp int32
	var dq, dr, w, s, ds, dt, bd, du, G, H, dv, dw, x, y, dx, dy int32
	var au, dz, dA, av, dB, dC, aw, dD, dE, ax, dF, dG, W int32
	var dH, eL, eM int64
	_, _, _, _, _, _ = dU, d2, d5, er, eu, eK
	dI = m.G0
	b = dI - 160
	m.G0 = b
	dH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dH
	ay = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dJ
	eL = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eM
	if l3 == 0 {
		goto D
	}
	az = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if az < 0 {
		goto k
	}
	if az == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	case 4:
		goto aj
	default:
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 19292
	d2 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto al
	}
	bG = E + 7019
am:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bG
	if l2 < 1 {
		goto an
	}
	bH = 4
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bH
	if l2 < 1 {
		goto ap
	}
	bI = E + 26280
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bI
	d3 = m.G26
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_Format(m, d4, E+98397, b)
	a = m.M
d:
	af = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if af == 0 {
		goto l
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bJ {
		goto l
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bK
	if bK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
l:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ag == 0 {
		goto m
	}
	bL = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bL {
		goto m
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bM
	if bM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
m:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ah == 0 {
		goto n
	}
	bN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bN {
		goto n
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bO
	if bO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
n:
	bP = m.G1
	Fn2814(m, bP+19270, 689, bP+3024)
	a = m.M
	W = 0
e:
	m.G0 = b + 160
	return W
b:
	if y == 0 {
		goto o
	}
	dx = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dx {
		goto o
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dy
	if dy != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	au = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if au == 0 {
		goto p
	}
	dz = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dz {
		goto p
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dA
	if dA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
p:
	av = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if av == 0 {
		goto q
	}
	dB = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dB {
		goto q
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dC
	if dC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
q:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aw == 0 {
		goto r
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dD {
		goto r
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dE
	if dE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
r:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ax == 0 {
		W = x
		goto e
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dF {
		W = x
		goto e
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dG
	if dG != 0 {
		W = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	W = x
	goto e
f:
	dv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dv {
		x = G
		y = H
		goto b
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dw
	if dw != 0 {
		x = G
		y = H
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	x = G
	y = H
	goto b
I:
	G = du
	H = c
	goto f
J:
	*(*int32)(unsafe.Add(a, uint32(bd))) = dt + 1
	du = bd
	goto I
a:
	ds = m.G1
	Fn2814(m, ds+19270, w, ds+3024)
	a = m.M
	if u != 0 {
		G = bE
		H = s
		goto f
	}
	x = bE
	y = s
	goto b
ar:
	bQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bQ {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bQ + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = u
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = D
	c = m.Env.PyObject_VectorcallMethod(m, d7, b+112, int32(-2147483645), int32(0))
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bR {
		goto K
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bS
	if bS != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
K:
	if c != 0 {
		goto at
	}
	w = 703
	s = 0
	goto a
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	bE = 0
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[22])))
	bF = b + 116
	u = Fn2806(m, d1, bF, -2147483648)
	a = m.M
	if u != 0 {
		goto ar
	}
	w = 702
	s = 0
	goto a
D:
	B = 0
	switch l2 + -1 {
	case 0:
		aI = B
		aJ = B
		aK = B
		goto L
	case 1:
		bv = B
		bw = B
		goto M
	case 2:
		bt = B
		goto N
	case 3:
		goto au
	default:
		goto ak
	}
k:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if Z == 0 {
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bq {
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = br
	if br != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	goto d
E:
	aE = 0
	dK = m.G1
	dL = Fn2916(m, l3, l1+l2<<2, b+112, aE, b+144, l2, az, dK+19292, aE)
	a = m.M
	if dL < aE {
		goto k
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bi != 0 {
		aF = bi
		goto av
	}
	dM = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < bj {
		goto aw
	}
	dN = m.G5
	*(*int32)(unsafe.Add(a, uint32(dN))) = bj + 1
aw:
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bk
	aF = bk
av:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bl != 0 {
		aG = bl
		goto ax
	}
	dO = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[23])))
	bm = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bm {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bm + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = X
	aG = X
ax:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bn != 0 {
		aH = bn
		goto az
	}
	dP = m.G33
	bo = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < bo {
		goto aA
	}
	dQ = m.G33
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bo + 1
aA:
	bp = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bp
	aH = bp
az:
	if l2 != 0 {
		ae = aG
		C = aF
		t = aH
		goto g
	}
	dR = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if dR != 0 {
		ae = aG
		C = aF
		t = aH
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Y + 19292
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Y + 99017
	dS = m.G26
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, Y+98397, b+80)
	a = m.M
	goto k
F:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	bh = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bh {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bh + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aD
	goto E
G:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bg {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bg + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aC
	goto F
H:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bf {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bf + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aB
	goto G
aj:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	be = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < be {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = be + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aA
	goto H
L:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < by {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = by + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aL
	if aJ != 0 {
		aM = aJ
		goto aG
	}
	dV = m.G5
	bz = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < bz {
		goto aH
	}
	dW = m.G5
	*(*int32)(unsafe.Add(a, uint32(dW))) = bz + 1
aH:
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bA
	aM = bA
aG:
	if aI != 0 {
		aN = aI
		goto aI
	}
	dX = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[23])))
	bB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bB {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bB + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ad
	aN = ad
aI:
	if aK != 0 {
		ae = aN
		C = aM
		t = aK
		goto g
	}
	dY = m.G33
	bC = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < bC {
		goto aK
	}
	dZ = m.G33
	*(*int32)(unsafe.Add(a, uint32(dZ))) = bC + 1
aK:
	bD = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bD
	ae = aN
	C = aM
	t = bD
	goto g
M:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bx {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bx + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ac
	aI = bw
	aJ = ac
	aK = bv
	goto L
N:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bu {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bu + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ab
	bv = bt
	bw = ab
	goto M
au:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bs {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bs + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aa
	bt = aa
	goto N
al:
	bG = E + 7679
	goto am
an:
	bH = 1
	goto ao
ap:
	bI = E + 99017
	goto aq
at:
	if c != u {
		goto aO
	}
	bT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741824 <= bT {
		du = C
		goto I
	}
	dt = bT
	bd = C
	goto J
aO:
	d8 = m.G33
	if t == d8 {
		goto O
	}
	d9 = m.G34
	if t == d9 {
		goto O
	}
	ea = m.G5
	if t != ea {
		goto aP
	}
O:
	eb = m.G33
	bV = base.B2i32(t == eb)
aQ:
	if bV == 0 {
		goto aR
	}
	I = 707
	bW = 0
	g = m.Env.PyList_New(m, bW)
	a = m.M
	if g == bW {
		w = I
		s = c
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ec = m.G22
	if bX == ec {
		goto aS
	}
	ed = m.G16
	if bX != ed {
		goto aT
	}
aS:
	bY = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		aO = bY
		al = bY
		e = c
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ + 1
	b0 = 0
	aO = b0
	al = b0
	e = c
P:
	b3 = 0
	z = aO
	h = b3
	i = b3
aU:
	if al != 0 {
		goto aV
	}
	ef = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eg = m.G22
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ef != eg {
		goto aW
	}
	if b4 <= z {
		goto h
	}
	eh = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(eh+z<<2)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if b5 < 1073741824 {
		aR = aP
		b7 = b5
		goto Q
	}
	aS = aP
R:
	d = aS
	ch = z + 1
aX:
	ci = *(*int32)(unsafe.Add(a, uint32(d)+4))
	el = m.G16
	if ci == el {
		goto aY
	}
	em = m.G22
	if ci != em {
		goto aZ
	}
	cj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cj != 2 {
		J = cj
		goto S
	}
	ck = *(*int32)(unsafe.Add(a, uint32(d)+12))
	am = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cl {
		cm = ck
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cl + 1
	en = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cm = en
a0:
	aT = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(aT)))
	if cn <= 1073741823 {
		ct = cn
		cu = am
		aW = aT
		goto T
	}
	K = am
	L = aT
U:
	cv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cv {
		j = K
		v = L
		goto i
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cw
	if cw == 0 {
		cC = d
		cD = K
		cE = L
		goto V
	}
	j = K
	v = L
i:
	if h == 0 {
		goto s
	}
	cF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cF {
		goto s
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cG
	if cG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	if i == 0 {
		goto t
	}
	cH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cH {
		goto t
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cI
	if cI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	cJ = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[24])))
	aY = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[25])))
	ez = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, ey, aY, ez)
	a = m.M
	if O == 0 {
		goto a1
	}
	cK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cK {
		k = O
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cK + 1
	k = O
W:
	eD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eE = m.G32
	if eD == eE {
		goto a2
	}
	cR = -2147483647
	P = k
	F = 0
	cS = bF
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	a1 = Fn2806(m, P, cS, cR)
	a = m.M
	if F == 0 {
		goto u
	}
	cT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cT {
		goto u
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cU
	if cU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
u:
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
	a2 = 0
	if a1 != 0 {
		goto a4
	}
	a6 = 0
	a7 = a2
Y:
	c2 = 0
	a8 = a6
	a9 = c2
	Q = j
	ba = a7
	bb = c2
	bc = v
Z:
	dc = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dc {
		goto aa
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dd
	if dd != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aa:
	R = a8
	S = a9
	T = bc
	U = ba
	V = bb
a5:
	if T == 0 {
		n = R
		o = S
		p = e
		q = U
		r = V
		goto c
	}
	de = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < de {
		n = R
		o = S
		p = e
		q = U
		r = V
		goto c
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = df
	if df != 0 {
		n = R
		o = S
		p = e
		q = U
		r = V
		goto c
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	n = R
	o = S
	p = e
	q = U
	r = V
c:
	dg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dg {
		goto ab
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dh
	if dh != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ab:
	if p == 0 {
		goto v
	}
	di = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < di {
		goto v
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dj
	if dj != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	if n == 0 {
		goto w
	}
	dk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dk {
		goto w
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dl
	if dl != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	if o == 0 {
		goto x
	}
	dm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dm {
		goto x
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dn
	if dn != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	if r == 0 {
		goto y
	}
	do = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < do {
		goto y
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dp
	if dp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	if q == 0 {
		w = I
		s = c
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dq {
		w = I
		s = c
		goto a
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dr
	if dr != 0 {
		w = I
		s = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	w = I
	s = c
	goto a
aP:
	bU = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if 0 <= bU {
		bV = bU
		goto aQ
	}
	w = 706
	s = c
	goto a
z:
	if h == 0 {
		R = aq
		S = ar
		T = i
		U = as
		V = at
		goto a5
	}
	a8 = aq
	a9 = ar
	Q = h
	ba = as
	bb = at
	bc = i
	goto Z
j:
	db = 0
	aq = d
	ar = ap
	as = db
	at = db
	goto z
ac:
	da = 0
	aq = da
	ar = c8
	as = da
	at = c9
	goto z
ad:
	c4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c4 {
		goto ae
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c5
	if c5 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ae:
	eH = Fn2951(m)
	a = m.M
	if eH != 0 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c3
	c6 = m.G1
	if A != 0 {
		goto a7
	}
	c7 = 26280
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c6 + c7
	eI = m.G39
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_Format(m, eJ, c6+49410, b+64)
	a = m.M
a6:
	c8 = A
	c9 = 0
	goto ac
af:
	c1 = 0
	a6 = c1
	a7 = c1
	goto Y
aR:
	c0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if c0 < 1073741824 {
		dt = c0
		bd = c
		goto J
	}
	G = c
	H = c
	goto f
aT:
	b1 = 0
	ai = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if ai == 0 {
		aj = 0
		n = b1
		o = aj
		p = aj
		q = aj
		r = aj
		goto c
	}
	ak = 0
	ee = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(ee)+112))
	if b2 == ak {
		n = b1
		o = ak
		p = ai
		q = ak
		r = ak
		goto c
	}
	aO = -1
	al = b2
	e = ai
	goto P
h:
	cb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cb {
		goto ag
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cc
	if cc != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ag:
	if h == 0 {
		goto A
	}
	cd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cd {
		goto A
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ce
	if ce != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	if i == 0 {
		goto B
	}
	cf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cf {
		goto B
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cg
	if cg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	if u != 0 {
		G = g
		H = c
		goto f
	}
	x = g
	y = c
	goto b
aV:
	b8 = m.T0[al].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if b8 != 0 {
		d = b8
		ch = z
		goto aX
	}
	b9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b9 == 0 {
		goto h
	}
	ei = m.G37
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = Fn2838(m, b9, ej)
	a = m.M
	if ek != 0 {
		goto a9
	}
	ca = 0
	c8 = ca
	c9 = ca
	goto ac
Q:
	*(*int32)(unsafe.Add(a, uint32(aR))) = b7 + 1
	aS = aR
	goto R
aW:
	if b4 <= z {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e+16+z<<2)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < b6 {
		aS = aQ
		goto R
	}
	aR = aQ
	b7 = b6
	goto Q
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
V:
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
	j = cD
	v = cE
	goto i
aZ:
	f = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if f != 0 {
		goto ba
	}
	ap = 0
	goto j
T:
	*(*int32)(unsafe.Add(a, uint32(aW))) = ct + 1
	K = cu
	L = aW
	goto U
bb:
	an = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cr {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cr + 1
bc:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cs = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741824 <= cs {
		K = an
		L = aV
		goto U
	}
	ct = cs
	cu = an
	aW = aV
	goto T
S:
	if J < 3 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	eo = m.G1
	ep = m.G39
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_Format(m, eq, eo+98481, b+32)
	a = m.M
	ap = 0
	goto j
aY:
	co = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if co == 2 {
		goto bb
	}
	J = co
	goto S
bd:
	aU = 0
	if J < aU {
		ap = aU
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J
	cp = m.G1
	if J == 1 {
		goto be
	}
	cq = 26280
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cp + cq
	es = m.G39
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = m.Env.PyErr_Format(m, et, cp+49410, b+48)
	a = m.M
	ap = aU
	goto j
be:
	cq = 99017
	goto bf
ba:
	cx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cx {
		goto ah
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cy
	if cy != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ah:
	ev = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(ev)+112))
	A = m.T0[aX].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if A == 0 {
		c3 = 0
		goto ad
	}
	N = m.T0[aX].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if N == 0 {
		c3 = 1
		goto ad
	}
	cz = 0
	ew = m.T0[aX].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	ex = Fn2950(m, ew, 2)
	a = m.M
	if !(cz <= ex) {
		aq = cz
		ar = A
		as = f
		at = N
		goto z
	}
	cA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cA {
		j = A
		v = N
		goto i
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cB
	if cB != 0 {
		j = A
		v = N
		goto i
	}
	cC = f
	cD = A
	cE = N
	goto V
a1:
	cL = m.Env.PyErr_Occurred(m)
	a = m.M
	if cL == 0 {
		goto bg
	}
	eA = m.G8
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_GivenExceptionMatches(m, cL, eB)
	a = m.M
	if eC == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	cM = Fn2817(m, aY)
	a = m.M
	if cM == 0 {
		goto af
	}
	k = cM
	goto W
a2:
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cN {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = cN + 1
bh:
	cO = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cO {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cO + 1
bi:
	cP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cP {
		goto ai
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cQ
	if cQ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ai:
	cR = 2
	P = aZ
	F = a0
	cS = b + 112
	goto a3
a4:
	l = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if l == 0 {
		a6 = a1
		a7 = a2
		goto Y
	}
	cX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cX {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cX + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = a1
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = j
	eF = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if eF <= a3 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a3 + 1
	eG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(eG+a3<<2))) = l
	ao = 0
C:
	a5 = 0
	if ao == a5 {
		z = ch
		h = j
		i = v
		goto aU
	}
	a8 = a5
	a9 = l
	Q = j
	ba = a2
	bb = a5
	bc = v
	goto Z
bk:
	a4 = m.Env.PyList_Append(m, g, l)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cY {
		ao = a4
		goto C
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cZ
	if cZ != 0 {
		ao = a4
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	ao = a4
	goto C
a7:
	c7 = 99017
	goto a8
}
func Fn3752(m *base.Module) int32 {
	a := m.M
	var aI, b, S, c, F, aJ, aK, aL, aM, aN, T, G, aO, aP, aQ, aR int32
	var aS, U, n, aT, aU, aV, aW, aX, aY, aZ, a0, V, o, a1, a2, a3 int32
	var a4, a5, a6, a7, a8, W, p, a9, ba, bb, bc, bd, be, bf, bg, X int32
	var z, bh, bi, bj, bk, bl, bm, Y, A, bn, bo, bp, bq, br, bs, Z int32
	var B, bt, bu, bv, bw, bx, by, aa, H, bz, bA, bB, bC, bD, ab, q int32
	var bE, bF, bG, bH, bI, bJ, bK, bL, ac, I, bM, bN, bO, bP, bQ, ad int32
	var l, bR, bS, bT, bU, bV, bW, bX, bY, ae, e, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, cb, af, g, cc, cd, ce, cf, cg, ch int32
	var ci, cj, ck, cl, cm, cn, ag, J, co, cp, cq, cr, cs, ah, v, ct int32
	var cu, O, cv, cw, cx, cy, ai, C, cz, cA, cB, cC, cD, cE, aj, h int32
	var cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, ak, d, cQ, cR, cS int32
	var cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, P, al, am, c4, c5 int32
	var c6, c7, an, D, c8, c9, da, db, dc, dd, ao, i, de, df, dg, dh int32
	var di, dj, dk, dl, dm, dn, do, ap, r, dp, dq, dr, ds, dt, du, dv int32
	var aq, E, dw, dx, dy, dz, dA, dB, ar, s, dC, dD, dE, dF, dG, dH int32
	var dI, dJ, as, f, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV int32
	var dW, at, j, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, au, K, d7 int32
	var d8, d9, ea, eb, av, L, ec, ed, ee, ef, eg, aw, k, eh, ei, ej int32
	var ek, el, em, en, eo, ep, eq, ax, w, er, es, et, eu, ev, ew, ex int32
	var ay, t, ey, ez, eA, eB, eC, eD, eE, eF, az, x, eG, eH, eI, eJ int32
	var eK, eL, eM, aA, y, eN, eO, eP, eQ, eR, eS, eT, aB, u, eU, eV int32
	var eW, eX, eY, eZ, e0, e1, aC, aD, aE, Q, aF, R, aG, aH, N int32
	var e2, e3, e4, e5 int64
	aI = m.G0
	b = aI - 256
	m.G0 = b
	S = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		N = S
		goto b
	}
	F = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[28])))
	aM = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[29])))
	aN = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[30])))
	T = Fn3771(m, b+140, b+144, aL, aM, aN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[31]))) = T
	if T == 0 {
		goto a
	}
	G = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[28])))
	aR = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[29])))
	aS = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[34])))
	U = Fn3771(m, b+136, b+144, aQ, aR, aS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[35]))) = U
	if U == 0 {
		goto a
	}
	n = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[28])))
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[41])))
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[42])))
	V = Fn3771(m, b+132, b+144, aY, aZ, a0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[43]))) = V
	if V == 0 {
		goto a
	}
	o = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[28])))
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[49])))
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[50])))
	W = Fn3771(m, b+128, b+144, a6, a7, a8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[51]))) = W
	if W == 0 {
		goto a
	}
	p = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[28])))
	bf = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[55])))
	bg = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[56])))
	X = Fn3771(m, b+124, b+144, be, bf, bg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[57]))) = X
	if X == 0 {
		goto a
	}
	z = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[28])))
	bl = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[60])))
	bm = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[61])))
	Y = Fn3771(m, b+120, b+144, bk, bl, bm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[62]))) = Y
	if Y == 0 {
		goto a
	}
	A = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[28])))
	br = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[65])))
	bs = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[66])))
	Z = Fn3771(m, b+116, b+144, bq, br, bs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[67]))) = Z
	if Z == 0 {
		goto a
	}
	B = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[28])))
	bx = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[70])))
	by = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[71])))
	aa = Fn3771(m, b+112, b+144, bw, bx, by, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[72]))) = aa
	if aa == 0 {
		goto a
	}
	H = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[28])))
	bC = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[74])))
	bD = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[75])))
	ab = Fn3771(m, b+108, b+144, bB, bC, bD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[76]))) = ab
	if ab == 0 {
		goto a
	}
	q = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[28])))
	bK = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[81])))
	bL = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[82])))
	ac = Fn3771(m, b+104, b+144, bJ, bK, bL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[83]))) = ac
	if ac == 0 {
		goto a
	}
	I = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[28])))
	bP = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[85])))
	bQ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[86])))
	ad = Fn3771(m, b+100, b+144, bO, bP, bQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[87]))) = ad
	if ad == 0 {
		goto a
	}
	l = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bR
	e2 = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = e2
	bS = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[28])))
	bX = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[92])))
	bY = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[93])))
	ae = Fn3771(m, b+96, b+144, bW, bX, bY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[94]))) = ae
	if ae == 0 {
		goto a
	}
	e = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[28])))
	ca = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[103])))
	cb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[104])))
	af = Fn3771(m, b+92, b+144, b9, ca, cb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[105]))) = af
	if af == 0 {
		goto a
	}
	g = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[28])))
	cl = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[106])))
	cm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[107])))
	cn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cn
	ag = Fn3771(m, b+88, b+144, ck, cl, cm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[109]))) = ag
	if ag == 0 {
		goto a
	}
	J = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[28])))
	cr = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[111])))
	cs = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[112])))
	ah = Fn3771(m, b+84, b+144, cq, cr, cs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[113]))) = ah
	if ah == 0 {
		goto a
	}
	v = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cu
	O = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = O
	cv = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[28])))
	cx = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[117])))
	cy = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[118])))
	ai = Fn3771(m, b+80, b+144, cw, cx, cy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[119]))) = ai
	if ai == 0 {
		goto a
	}
	C = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[28])))
	cD = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[123])))
	cE = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[124])))
	aj = Fn3771(m, b+76, b+144, cC, cD, cE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[125]))) = aj
	if aj == 0 {
		goto a
	}
	h = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[28])))
	cN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[131])))
	cO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[132])))
	cP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cP
	ak = Fn3771(m, b+72, b+144, cM, cN, cO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[134]))) = ak
	if ak == 0 {
		goto a
	}
	d = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cW
	e3 = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = e3
	cX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c3
	e4 = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e4
	P = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = P
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = P
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = am
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[150])))
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[151])))
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c7
	an = Fn3771(m, b+68, b+144, c4, c5, c6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[153]))) = an
	if an == 0 {
		goto a
	}
	D = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = da
	db = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[28])))
	dc = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[156])))
	dd = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[157])))
	ao = Fn3771(m, b+64, b+144, db, dc, dd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[158]))) = ao
	if ao == 0 {
		goto a
	}
	i = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = de
	df = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[28])))
	dm = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[163])))
	dn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[164])))
	do = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = do
	ap = Fn3771(m, b+60, b+144, dl, dm, dn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[166]))) = ap
	if ap == 0 {
		goto a
	}
	r = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ds
	e5 = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = base.I64_rotl(e5, int64(32))
	dt = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[28])))
	du = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[170])))
	dv = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[171])))
	aq = Fn3771(m, b+56, b+144, dt, du, dv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[172]))) = aq
	if aq == 0 {
		goto a
	}
	E = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[28])))
	dA = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[175])))
	dB = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[176])))
	ar = Fn3771(m, b+52, b+144, dz, dA, dB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[177]))) = ar
	if ar == 0 {
		goto a
	}
	s = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[28])))
	dI = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[182])))
	dJ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[183])))
	as = Fn3771(m, b+48, b+144, dH, dI, dJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[184]))) = as
	if as == 0 {
		goto a
	}
	f = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28])))
	dV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[190])))
	dW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[191])))
	at = Fn3771(m, b+44, b+144, dU, dV, dW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[192]))) = at
	if at == 0 {
		goto a
	}
	j = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[28])))
	d5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[197])))
	d6 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[198])))
	au = Fn3771(m, b+40, b+144, d4, d5, d6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[199]))) = au
	if au == 0 {
		goto a
	}
	K = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[28])))
	ea = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[201])))
	eb = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[202])))
	av = Fn3771(m, b+36, b+144, d9, ea, eb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[203]))) = av
	if av == 0 {
		goto a
	}
	L = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[28])))
	ef = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[205])))
	eg = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[206])))
	aw = Fn3771(m, b+32, b+144, ee, ef, eg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[207]))) = aw
	if aw == 0 {
		goto a
	}
	k = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = el
	em = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = em
	en = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[28])))
	ep = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[213])))
	eq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[214])))
	ax = Fn3771(m, b+28, b+144, eo, ep, eq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[215]))) = ax
	if ax == 0 {
		goto a
	}
	w = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = er
	es = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = es
	et = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[28])))
	ew = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[217])))
	ex = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[218])))
	ay = Fn3771(m, b+24, b+144, ev, ew, ex, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[219]))) = ay
	if ay == 0 {
		goto a
	}
	t = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[28])))
	eE = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[222])))
	eF = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[223])))
	az = Fn3771(m, b+20, b+144, eD, eE, eF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[224]))) = az
	if az == 0 {
		goto a
	}
	x = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[28])))
	eL = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[227])))
	eM = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[228])))
	aA = Fn3771(m, b+16, b+144, eK, eL, eM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[229]))) = aA
	if aA == 0 {
		goto a
	}
	y = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[28])))
	eS = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[231])))
	eT = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[232])))
	aB = Fn3771(m, b+12, b+144, eR, eS, eT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[233]))) = aB
	if aB == 0 {
		goto a
	}
	u = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[28])))
	e0 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[239])))
	e1 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[240])))
	aC = Fn3771(m, b+8, b+144, eZ, e0, e1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[241]))) = aC
	if aC == 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		N = 0
		goto b
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	Q = 0
	if aE == Q {
		aH = Q
		goto c
	}
	N = Q
b:
	m.G0 = b + 256
	return N
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	N = aH
	goto b
a:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		N = S
		goto b
	}
	R = -1
	aG = aF + R
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		N = R
		goto b
	}
	aH = R
	goto c
}
func Fn4937(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cO, b, aE, cP, aj, aF, cQ, cR, c, o, aG, aH, cS, cT, cU, cV int32
	var cW, aI, aJ, ak, cX, cY, cZ, c0, c1, aK, c2, aL, c3, c4, A, aM int32
	var al, c5, c6, c7, c8, aN, c9, da, aO, am, R, db, dc, dd, d, aP int32
	var de, an, df, I, aQ, aR, dg, dh, di, aS, p, dj, aT, dk, aU, dl int32
	var dm, q, ao, aV, aW, dn, aX, do, aY, dp, dq, B, aZ, a0, a1, a2 int32
	var a3, dr, a4, ds, a5, dt, du, i, ap, dv, dw, a6, S, a7, dx, a8 int32
	var dy, dz, dA, aq, T, a9, ba, bb, bc, bd, dB, ar, dC, J, be, bf int32
	var dD, dE, dF, bg, r, dG, bh, dH, bi, dI, dJ, s, as, bj, bk, dK int32
	var bl, dL, bm, dM, dN, C, bn, bo, bp, bq, br, dO, bs, dP, bt, dQ int32
	var dR, j, at, dS, dT, bu, U, bv, dU, bw, dV, dW, dX, au, V, bx int32
	var by, bz, bA, bB, dY, av, dZ, K, bC, bD, d0, d1, d2, bE, t, d3 int32
	var bF, d4, bG, d5, d6, u, aw, bH, bI, d7, bJ, d8, bK, d9, ea, D int32
	var bL, bM, bN, bO, bP, bQ, eb, bR, ec, bS, ed, ee, k, ax, ef, eg int32
	var bT, W, bU, eh, bV, ei, ej, ek, ay, X, bW, bX, bY, bZ, el, em int32
	var E, az, en, eo, w, ep, b0, eq, b1, er, es, v, b2, b3, et, b4 int32
	var eu, b5, ev, ew, F, b6, b7, b8, b9, ca, cb, ex, cc, ey, cd, ez int32
	var eA, l, ce, aA, eB, cf, cg, eC, eD, eE, eF, eG, eH, eI, eJ, eK int32
	var eL, eM, Y, eN, Z, aB, ch, x, eO, eP, L, ci, cj, N, eQ, eR int32
	var ck, cl, y, z, eS, cm, eT, cn, eU, eV, n, aC, eW, eX, co, aa int32
	var cp, eY, cq, eZ, e0, e1, aD, ab, cr, cs, ct, cu, ac, cv, cw, cx int32
	var cy, ad, ae, cz, af, cA, cB, f, g, h, e, cC, O, P, cD, cE int32
	var G, H, cF, cG, ag, cH, cI, ah, cJ, cK, ai, cL, cM, cN, Q int32
	var e2 int64
	_, _, _ = cW, c0, dd
	cO = m.G0
	b = cO - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aE = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cP
	e2 = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e2
	if l3 == 0 {
		goto s
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aj < 0 {
		goto d
	}
	if aj == 0 {
		goto s
	}
	if l2 != 0 {
		goto t
	}
	aF = 0
	cQ = m.G1
	cR = Fn4873(m, l3, l1+l2<<2, b+56, b+72, aF, aj, cQ+25120)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cR < aF {
		goto V
	}
	if c != 0 {
		goto W
	}
	aG = b + 56
X:
	aH = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(aG)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aH + 25120
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cT
	cU = m.G26
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_Format(m, cV, aH+88246, b+48)
	a = m.M
V:
	if c == 0 {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ai == 0 {
		goto n
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cL {
		goto n
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cM
	if cM != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
n:
	cN = m.G1
	Fn4607(m, cN+25093, 677, cN+1913)
	a = m.M
	Q = 0
f:
	m.G0 = b + 80
	return Q
g:
	if H == 0 {
		goto o
	}
	cF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cF {
		goto o
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cG
	if cG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
o:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ag == 0 {
		goto p
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cH {
		goto p
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cI
	if cI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
p:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ah == 0 {
		Q = G
		goto f
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cJ {
		Q = G
		goto f
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cK
	if cK != 0 {
		Q = G
		goto f
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	Q = G
	goto f
q:
	cD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cD {
		G = O
		H = P
		goto g
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cE
	if cE != 0 {
		G = O
		H = P
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	G = O
	H = P
	goto g
a:
	Fn4564(m, f)
	a = m.M
	Fn4564(m, g)
	a = m.M
	cC = m.G1
	Fn4607(m, cC+25093, h, cC+1913)
	a = m.M
	if A == 0 {
		G = aM
		H = e
		goto g
	}
	O = aM
	P = e
	goto q
u:
	aP = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[245])))
	an = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[246])))
	df = *(*int32)(unsafe.Add(a, uint32(an)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, de, an, df)
	a = m.M
	if I == 0 {
		goto Y
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aQ {
		p = I
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aQ + 1
	p = I
v:
	dj = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[247])))
	dk = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(dk)+72))
	if aU == 0 {
		goto Z
	}
	dl = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, p, aT)
	a = m.M
	q = dl
aa:
	ao = 680
	if q == 0 {
		y = p
		z = ao
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aV {
		goto w
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aW
	if aW != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	dn = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[248])))
	do = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(do)+72))
	if aY == 0 {
		goto ab
	}
	dp = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, q, aX)
	a = m.M
	B = dp
ac:
	if B == 0 {
		ad = q
		ae = ao
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aZ {
		goto x
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a0
	if a0 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	a1 = Fn4888(m, d, B)
	a = m.M
	if a1 < 0 {
		y = B
		z = ao
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a2 {
		goto y
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a3
	if a3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
y:
	if a1 == 0 {
		goto ad
	}
	dr = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[249])))
	ds = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(ds)+72))
	if a5 == 0 {
		goto ae
	}
	dt = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, o, a4)
	a = m.M
	i = dt
af:
	ap = 681
	if i == 0 {
		af = ap
		goto i
	}
	dv = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dw = m.G22
	if dv != dw {
		goto ag
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	S = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if a6 <= S {
		goto z
	}
	if S <= a6>>1 {
		goto z
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a7 + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = S + 1
	dx = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(dx+S<<2))) = c
j:
	bb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bb {
		goto c
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bc
	if bc == 0 {
		ac = i
		goto k
	}
c:
	cv = m.G5
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < cw {
		O = cv
		P = d
		goto q
	}
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(cx))) = cw + 1
	O = cx
	P = d
	goto q
t:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R + 25120
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R + 26280
	db = m.G26
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_Format(m, dc, R+98397, b+16)
	a = m.M
	goto d
ai:
	c1 = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[250])))
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(c2)+72))
	if aL == 0 {
		goto aj
	}
	c3 = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, c, aK)
	a = m.M
	A = c3
ak:
	aM = 0
	if A != 0 {
		goto al
	}
	al = 0
	f = al
	g = al
	h = 678
	e = al
	goto a
s:
	if l2 != 0 {
		goto t
	}
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 25120
	cX = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cX
	cY = m.G26
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_Format(m, cZ, ak+88246, b)
	a = m.M
	goto d
W:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o != 0 {
		goto ai
	}
	aG = b + 56 | 4
	goto X
aj:
	c4 = m.Env.PyObject_GetAttr(m, c, aK)
	a = m.M
	A = c4
	goto ak
al:
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[251])))
	c7 = m.Env.PyObject_GetOptionalAttr(m, A, c6, b+56)
	a = m.M
	if c7 != 0 {
		goto am
	}
	c8 = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < aN {
		goto an
	}
	c9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c9))) = aN + 1
an:
	da = m.G5
	d = da
	goto u
am:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aO != 0 {
		d = aO
		goto u
	}
	am = 0
	f = am
	g = am
	h = 679
	e = am
	goto a
A:
	cB = 0
	f = cB
	g = cB
	h = 680
	e = d
	goto a
Y:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto ao
	}
	dg = m.G8
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_GivenExceptionMatches(m, aR, dh)
	a = m.M
	if di == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ao:
	aS = Fn4614(m, an)
	a = m.M
	if aS == 0 {
		goto A
	}
	p = aS
	goto v
Z:
	dm = m.Env.PyObject_GetAttr(m, p, aT)
	a = m.M
	q = dm
	goto aa
i:
	cA = 0
	f = cA
	g = cA
	h = af
	e = d
	goto a
B:
	cz = 0
	f = cz
	g = cz
	h = 682
	e = d
	goto a
h:
	f = 0
	g = ad
	h = ae
	e = d
	goto a
C:
	cy = 0
	f = cy
	g = cy
	h = 684
	e = d
	goto a
k:
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto c
D:
	eS = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[252])))
	eT = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(eT)+72))
	if cn == 0 {
		goto ap
	}
	eU = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, o, cm)
	a = m.M
	n = eU
aq:
	aC = 690
	if n == 0 {
		af = aC
		goto i
	}
	eW = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eX = m.G22
	if eW != eX {
		goto ar
	}
	co = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if co <= aa {
		goto E
	}
	if aa <= co>>1 {
		goto E
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cp {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cp + 1
as:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aa + 1
	eY = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(eY+aa<<2))) = c
e:
	ct = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ct {
		goto c
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cu
	if cu != 0 {
		goto c
	}
	ac = n
	goto k
b:
	f = y
	g = 0
	h = z
	e = d
	goto a
ab:
	dq = m.Env.PyObject_GetAttr(m, q, aX)
	a = m.M
	B = dq
	goto ac
ad:
	bd = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[245])))
	ar = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[246])))
	dC = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dB, ar, dC)
	a = m.M
	if J == 0 {
		goto at
	}
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < be {
		r = J
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = be + 1
	r = J
F:
	dG = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[247])))
	dH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(dH)+72))
	if bi == 0 {
		goto au
	}
	dI = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, r, bh)
	a = m.M
	s = dI
av:
	as = 682
	if s == 0 {
		y = r
		z = as
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bj {
		goto G
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bk
	if bk != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
G:
	dK = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[253])))
	dL = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(dL)+72))
	if bm == 0 {
		goto aw
	}
	dM = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, s, bl)
	a = m.M
	C = dM
ax:
	if C == 0 {
		ad = s
		ae = as
		goto h
	}
	bn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bn {
		goto H
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bo
	if bo != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	bp = Fn4888(m, d, C)
	a = m.M
	if bp < 0 {
		y = C
		z = as
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bq {
		goto I
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = br
	if br != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
I:
	if bp == 0 {
		goto ay
	}
	dO = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[254])))
	dP = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(dP)+72))
	if bt == 0 {
		goto az
	}
	dQ = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, o, bs)
	a = m.M
	j = dQ
aA:
	at = 683
	if j == 0 {
		af = at
		goto i
	}
	dS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dT = m.G22
	if dS != dT {
		goto aB
	}
	bu = *(*int32)(unsafe.Add(a, uint32(j)+16))
	U = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bu <= U {
		goto J
	}
	if U <= bu>>1 {
		goto J
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bv {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bv + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = U + 1
	dU = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(dU+U<<2))) = c
l:
	bz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bz {
		goto c
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bA
	if bA == 0 {
		ac = j
		goto k
	}
	goto c
ae:
	du = m.Env.PyObject_GetAttr(m, o, a4)
	a = m.M
	i = du
	goto af
ag:
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	aq = 0
	T = m.Env.PyObject_VectorcallMethod(m, dA, b+56, int32(-2147483646), aq)
	a = m.M
	if T == aq {
		f = i
		g = aq
		h = ap
		e = d
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a9 {
		goto j
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ba
	if ba != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto j
z:
	a8 = 0
	dy = m.Env.PyList_Append(m, i, c)
	a = m.M
	if a8 <= dy {
		goto j
	}
	f = i
	g = a8
	h = ap
	e = d
	goto a
at:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto aD
	}
	dD = m.G8
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_GivenExceptionMatches(m, bf, dE)
	a = m.M
	if dF == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	bg = Fn4614(m, ar)
	a = m.M
	if bg == 0 {
		goto B
	}
	r = bg
	goto F
au:
	dJ = m.Env.PyObject_GetAttr(m, r, bh)
	a = m.M
	s = dJ
	goto av
aw:
	dN = m.Env.PyObject_GetAttr(m, s, bl)
	a = m.M
	C = dN
	goto ax
ay:
	bB = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[245])))
	av = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[246])))
	dZ = *(*int32)(unsafe.Add(a, uint32(av)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dY, av, dZ)
	a = m.M
	if K == 0 {
		goto aE
	}
	bC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bC {
		t = K
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bC + 1
	t = K
K:
	d3 = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[247])))
	d4 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(d4)+72))
	if bG == 0 {
		goto aF
	}
	d5 = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, t, bF)
	a = m.M
	u = d5
aG:
	aw = 684
	if u == 0 {
		y = t
		z = aw
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bH {
		goto L
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bI
	if bI != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
L:
	d7 = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[256])))
	d8 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(d8)+72))
	if bK == 0 {
		goto aH
	}
	d9 = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, u, bJ)
	a = m.M
	D = d9
aI:
	if D == 0 {
		ad = u
		ae = aw
		goto h
	}
	bL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bL {
		goto M
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bM
	if bM != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
M:
	bN = 0
	bO = Fn4888(m, d, D)
	a = m.M
	if bO < bN {
		f = D
		g = bN
		h = aw
		e = d
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bP {
		goto N
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bQ
	if bQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
N:
	if bO == 0 {
		goto aJ
	}
	eb = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[257])))
	ec = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(ec)+72))
	if bS == 0 {
		goto aK
	}
	ed = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, o, bR)
	a = m.M
	k = ed
aL:
	ax = 685
	if k == 0 {
		af = ax
		goto i
	}
	ef = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eg = m.G22
	if ef != eg {
		goto aM
	}
	bT = *(*int32)(unsafe.Add(a, uint32(k)+16))
	W = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if bT <= W {
		goto O
	}
	if W <= bT>>1 {
		goto O
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bU {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bU + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = W + 1
	eh = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(eh+W<<2))) = c
m:
	bY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bY {
		goto c
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bZ
	if bZ == 0 {
		ac = k
		goto k
	}
	goto c
az:
	dR = m.Env.PyObject_GetAttr(m, o, bs)
	a = m.M
	j = dR
	goto aA
aB:
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	au = 0
	V = m.Env.PyObject_VectorcallMethod(m, dX, b+56, int32(-2147483646), au)
	a = m.M
	if V == au {
		f = j
		g = au
		h = at
		e = d
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bx {
		goto l
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = by
	if by != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto l
J:
	bw = 0
	dV = m.Env.PyList_Append(m, j, c)
	a = m.M
	if dV < bw {
		f = j
		g = bw
		h = at
		e = d
		goto a
	}
	goto l
aE:
	bD = m.Env.PyErr_Occurred(m)
	a = m.M
	if bD == 0 {
		goto aO
	}
	d0 = m.G8
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = m.Env.PyErr_GivenExceptionMatches(m, bD, d1)
	a = m.M
	if d2 == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aO:
	bE = Fn4614(m, av)
	a = m.M
	if bE == 0 {
		goto C
	}
	t = bE
	goto K
aF:
	d6 = m.Env.PyObject_GetAttr(m, t, bF)
	a = m.M
	u = d6
	goto aG
aH:
	ea = m.Env.PyObject_GetAttr(m, u, bJ)
	a = m.M
	D = ea
	goto aI
aJ:
	el = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[258])))
	if em == 0 {
		goto D
	}
	E = 687
	az = 0
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[246])))
	w = Fn4602(m, eo)
	a = m.M
	if w == az {
		ad = az
		ae = E
		goto h
	}
	ep = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[247])))
	eq = *(*int32)(unsafe.Add(a, uint32(w)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(eq)+72))
	if b1 == 0 {
		goto aP
	}
	er = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, w, b0)
	a = m.M
	v = er
aQ:
	if v == 0 {
		f = w
		g = az
		h = E
		e = d
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b2 {
		goto P
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b3
	if b3 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
P:
	et = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[259])))
	eu = *(*int32)(unsafe.Add(a, uint32(v)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(eu)+72))
	if b5 == 0 {
		goto aR
	}
	ev = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, v, b4)
	a = m.M
	F = ev
aS:
	if F != 0 {
		goto aT
	}
	f = 0
	g = v
	h = E
	e = d
	goto a
aK:
	ee = m.Env.PyObject_GetAttr(m, o, bR)
	a = m.M
	k = ee
	goto aL
aM:
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	ay = 0
	X = m.Env.PyObject_VectorcallMethod(m, ek, b+56, int32(-2147483646), ay)
	a = m.M
	if X == ay {
		f = k
		g = ay
		h = ax
		e = d
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bW {
		goto m
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bX
	if bX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto m
O:
	bV = 0
	ei = m.Env.PyList_Append(m, k, c)
	a = m.M
	if ei < bV {
		f = k
		g = bV
		h = ax
		e = d
		goto a
	}
	goto m
aP:
	es = m.Env.PyObject_GetAttr(m, w, b0)
	a = m.M
	v = es
	goto aQ
aR:
	ew = m.Env.PyObject_GetAttr(m, v, b4)
	a = m.M
	F = ew
	goto aS
aT:
	b6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b6 {
		goto Q
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b7
	if b7 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	b8 = 0
	b9 = Fn4888(m, d, F)
	a = m.M
	if b9 < b8 {
		f = F
		g = b8
		h = E
		e = d
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ca {
		goto R
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cb
	if cb != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
R:
	if b9 != 0 {
		goto D
	}
	ex = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[260])))
	ey = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(ey)+72))
	if cd == 0 {
		goto aU
	}
	ez = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, c, cc)
	a = m.M
	l = ez
aV:
	ce = 0
	if l != 0 {
		goto aW
	}
	f = 0
	g = ce
	h = 688
	e = d
	goto a
aU:
	eA = m.Env.PyObject_GetAttr(m, c, cc)
	a = m.M
	l = eA
	goto aV
aW:
	aA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eB = m.G15
	if aA != eB {
		goto aX
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l)))
	if cf <= 1073741823 {
		goto aY
	}
	x = l
r:
	eO = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[261])))
	L = m.Env.PyUnicode_Concat(m, eP, x)
	a = m.M
	if L != 0 {
		goto aZ
	}
	f = 0
	g = x
	h = 688
	e = d
	goto a
S:
	if 1073741823 < aB {
		x = Z
		goto r
	}
	ch = aB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ch
	if ch != 0 {
		x = Z
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	x = Z
	goto r
aX:
	eC = m.G11
	if aA != eC {
		goto a0
	}
	eD = m.G11
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+44))
	eF = m.T0[eE].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	Y = eF
T:
	if Y != 0 {
		goto a1
	}
	f = l
	g = ce
	h = 688
	e = d
	goto a
aY:
	cg = cf + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = cg
	Z = l
	aB = cg
	goto S
a0:
	eG = m.G12
	if aA == eG {
		eH = m.G12
		eI = *(*int32)(unsafe.Add(a, uint32(eH)+44))
		eJ = m.T0[eI].(func(*base.Module, int32) int32)(m, l)
		a = m.M
		Y = eJ
		goto T
	}
	eK = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[262])))
	eM = m.Env.PyObject_Format(m, l, eL)
	a = m.M
	Y = eM
	goto T
a1:
	eN = *(*int32)(unsafe.Add(a, uint32(l)))
	Z = Y
	aB = eN
	goto S
aZ:
	ci = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ci {
		goto U
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cj
	if cj != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
U:
	N = 0
	eQ = m.G42
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	Fn4641(m, eR, L, N, N)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ck {
		y = N
		z = E
		goto b
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cl
	if cl != 0 {
		y = N
		z = E
		goto b
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	y = N
	z = E
	goto b
ap:
	eV = m.Env.PyObject_GetAttr(m, o, cm)
	a = m.M
	n = eV
	goto aq
ar:
	e0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	aD = 0
	ab = m.Env.PyObject_VectorcallMethod(m, e1, b+56, int32(-2147483646), aD)
	a = m.M
	if ab == aD {
		f = n
		g = aD
		h = aC
		e = d
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cr {
		goto e
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cs
	if cs != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto e
E:
	cq = 0
	eZ = m.Env.PyList_Append(m, n, c)
	a = m.M
	if eZ < cq {
		f = n
		g = cq
		h = aC
		e = d
		goto a
	}
	goto e
	goto e
}
func Fn8187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cN, b, Z, cO, F, aK, aa, aL, ab, aM, ac, aN, ad, aO, ae, cP int32
	var cQ, af, aP, ag, aQ, ah, aR, ai, aS, G, cR, cS, cT, aj, cU, cV int32
	var aT, aU, ak, aV, al, cW, aW, aX, am, p, q, cX, cY, cZ, c0, aY int32
	var aZ, a0, H, an, ao, ap, aq, a1, c1, a2, a3, I, c2, c3, a4, a5 int32
	var a6, a7, a8, c, a9, ba, bb, bc, r, t, c4, c5, c6, c7, bd, c8 int32
	var c9, J, da, db, u, ar, be, bf, dc, dd, bg, bh, de, as, df, v int32
	var bi, bj, dg, dh, di, bk, at, bl, dj, au, bm, dk, dl, bn, dm, av int32
	var bo, dn, do, bp, dp, bq, dq, dr, ds, br, aw, dt, bs, du, dv, ax int32
	var dw, bt, ay, dx, bu, dy, dz, az, bv, dA, aA, dB, w, bw, bx, dC int32
	var dD, dE, by, h, dF, dG, aB, aC, bz, bA, bB, bC, bD, s, x, bE int32
	var bF, bG, bH, bI, bJ, bK, bL, g, aD, bM, dH, bN, bO, aE, bP, dI int32
	var dJ, bQ, y, dK, K, dL, bR, dM, dN, bS, bT, bU, bV, dO, dP, dQ int32
	var dR, dS, dT, dU, dV, bW, bX, dW, z, bY, bZ, dX, dY, dZ, d0, b0 int32
	var aF, A, d1, d2, d3, d4, b1, d5, d6, aG, b2, b3, b4, b5, d7, b6 int32
	var b7, d8, b8, f, b9, B, d9, ea, eb, ec, k, ca, C, ed, ee, ef int32
	var eg, l, eh, cb, ei, cc, ej, ek, cd, el, ce, em, cf, en, eo, cg int32
	var ch, ci, L, N, cj, ep, aH, aI, aJ, ck, O, P, cl, cm, n, o int32
	var cn, co, cp, cq, cr, d, e, cs, j, i, ct, cu, Q, cv, cw, R int32
	var cx, cy, S, cz, cA, T, cB, cC, D, U, eq, er, es, V, cD, cE int32
	var W, cF, cG, X, cH, cI, Y, cJ, cK, cL, E int32
	var cM, et, eu int64
	var ev float64
	_, _, _, _ = cT, c2, dS, es
	cN = m.G0
	b = cN - 128
	m.G0 = b
	cM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cM
	Z = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cO
	et = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eu
	if l3 == 0 {
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto d
	}
	if F == 0 {
		goto r
	}
	aK = l1 + l2<<2
	switch l2 {
	case 0:
		goto L
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G + 37931
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = G + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G + 26280
	cR = m.G26
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_Format(m, cS, G+98397, b+16)
	a = m.M
e:
	W = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if W == 0 {
		goto h
	}
	cF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cF {
		goto h
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cG
	if cG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
h:
	X = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if X == 0 {
		goto i
	}
	cH = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cH {
		goto i
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cI
	if cI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
i:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if Y == 0 {
		goto j
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cJ {
		goto j
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cK
	if cK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
j:
	cL = m.G1
	Fn7935(m, cL+37921, 604, cL+1860)
	a = m.M
	E = 0
f:
	m.G0 = b + 128
	return E
d:
	V = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if V == 0 {
		goto e
	}
	cD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cD {
		goto e
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cE
	if cE != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 4
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U + 37931
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U + 26280
	eq = m.G26
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = m.Env.PyErr_Format(m, er, U+98397, b+48)
	a = m.M
	goto d
O:
	D = q + 2
	goto b
P:
	D = q + 3
	goto b
g:
	a0 = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[266])))
	an = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[267])))
	if a1 < 1 {
		goto v
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if c1 != 80 {
		goto v
	}
	a2 = m.G1
	a3 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[267]))) = a3
	I = *(*int32)(unsafe.Add(a, uint32(a2+944148+a3<<2)+2724))
	base.MemoryFill(m, I, int32(0), int32(80))
	c2 = m.Env.PyObject_Init(m, I, H)
	a = m.M
	m.Env.PyObject_GC_Track(m, I)
	a = m.M
	c = I
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aq
	a9 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < a9 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = a9 + 1
R:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ap
	ba = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ba {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = ba + 1
S:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ao
	bb = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bb {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bb + 1
T:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = an
	bc = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bc {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bc + 1
U:
	r = *(*int32)(unsafe.Add(a, uint32(c)+76))
	t = *(*int32)(unsafe.Add(a, uint32(r)))
	if t < 1073741824 {
		goto V
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+64))
	if c5 == 0 {
		goto w
	}
W:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[268])))
	bg = Fn7923(m, dd, b+84, -2147483648)
	a = m.M
	if bg != 0 {
		goto X
	}
	d = c
	e = 609
a:
	cs = m.G1
	Fn7935(m, cs+37921, e, cs+1860)
	a = m.M
	j = d
	i = 0
c:
	ct = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ct {
		goto x
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cu
	if cu != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Q == 0 {
		goto k
	}
	cv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cv {
		goto k
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cw
	if cw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
k:
	R = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if R == 0 {
		goto l
	}
	cx = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cx {
		goto l
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cy
	if cy != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
l:
	S = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if S == 0 {
		goto m
	}
	cz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cz {
		goto m
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cA
	if cA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
m:
	T = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if T == 0 {
		E = i
		goto f
	}
	cB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cB {
		E = i
		goto f
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cC
	if cC != 0 {
		E = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	E = i
	goto f
y:
	aT = 0
	aU = (aT - l2) & 3
	if aU == aT {
		am = l2
		goto Y
	}
	ak = b + 112 + l2<<2
	aV = aU
	al = l2
Z:
	cW = *(*int32)(unsafe.Add(a, uint32(ak)))
	if cW == 0 {
		D = al
		goto b
	}
	aW = al + 1
	aX = aV + -1
	if aX != 0 {
		ak = ak + 4
		aV = aX
		al = aW
		goto Z
	}
	am = aW
Y:
	if uint32(l2+-1) < 3 {
		goto g
	}
	p = b + 112 + am<<2
	q = am
aa:
	cX = *(*int32)(unsafe.Add(a, uint32(p)))
	if cX == 0 {
		D = q
		goto b
	}
	cY = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if cY != 0 {
		goto ab
	}
	D = q + 1
	goto b
L:
	aj = 0
	cU = m.G1
	cV = Fn8095(m, l3, aK, b+80, aj, b+112, l2, F, cU+37931, aj)
	a = m.M
	if cV < aj {
		goto d
	}
	goto y
r:
	if l2 != 4 {
		goto N
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aP {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aP + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aQ {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aQ + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aR {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aR + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aS {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aS + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ai
	goto g
s:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aO {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aO + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ad
	ae = 0
	cP = m.G1
	cQ = Fn8095(m, l3, aK, b+80, ae, b+112, l2, F, cP+37931, ae)
	a = m.M
	if cQ < ae {
		goto d
	}
	if 3 < uint32(l2) {
		goto g
	}
	goto y
t:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aN {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aN + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ac
	goto s
u:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aM {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aM + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ab
	goto t
M:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aL {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aL + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aa
	goto u
ab:
	cZ = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if cZ == 0 {
		goto O
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if c0 == 0 {
		goto P
	}
	aY = 4
	aZ = q + aY
	if aZ != aY {
		p = p + 16
		q = aZ
		goto aa
	}
	goto g
v:
	c3 = *(*int32)(unsafe.Add(a, uint32(H)+152))
	a4 = m.T0[c3].(func(*base.Module, int32, int32) int32)(m, H, 0)
	a = m.M
	if a4 != 0 {
		c = a4
		goto Q
	}
	a5 = 604
	a6 = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < a7 {
		d = a6
		e = a5
		goto a
	}
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a8))) = a7 + 1
	d = a8
	e = a5
	goto a
w:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bd
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c9
	J = 606
	da = m.G26
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	u = Fn7923(m, db, b+84, -2147483647)
	a = m.M
	if u == bd {
		d = c
		e = J
		goto a
	}
	ar = 0
	Fn7968(m, u, ar, ar, ar)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < be {
		d = c
		e = J
		goto a
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bf
	if bf != 0 {
		d = c
		e = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	d = c
	e = J
	goto a
V:
	*(*int32)(unsafe.Add(a, uint32(r))) = t + 1
	c6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+64))
	if t == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = t
	if t != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	if c7 != 0 {
		goto W
	}
	goto w
X:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bg
	bh = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[270])))
	as = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[271])))
	df = *(*int32)(unsafe.Add(a, uint32(as)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, de, as, df)
	a = m.M
	if v == 0 {
		goto ak
	}
	bi = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bi {
		at = v
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bi + 1
	at = v
A:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = at
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 12884901888
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967298
	bl = m.Env.PyDict_New(m)
	a = m.M
	if bl != 0 {
		goto al
	}
	d = c
	e = 613
	goto a
ak:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto B
	}
	dg = m.G8
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_GivenExceptionMatches(m, bj, dh)
	a = m.M
	if di != 0 {
		goto am
	}
	d = c
	e = 610
	goto a
B:
	bk = Fn7933(m, as)
	a = m.M
	if bk != 0 {
		at = bk
		goto A
	}
	d = c
	e = 610
	goto a
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
al:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bl
	dj = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[272])))
	bm = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bm {
		bn = au
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bm + 1
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[272])))
	bn = dl
an:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bn
	dm = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[272])))
	bo = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bo {
		bp = av
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bo + 1
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[272])))
	bp = do
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bp
	dp = m.G34
	bq = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < bq {
		goto ap
	}
	dq = m.G34
	*(*int32)(unsafe.Add(a, uint32(dq))) = bq + 1
ap:
	dr = m.G34
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dr
	ds = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[273])))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dt = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if bs == 0 {
		goto aq
	}
	du = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, aw, br)
	a = m.M
	ax = du
ar:
	if ax != 0 {
		goto as
	}
	d = c
	e = 616
	goto a
aq:
	dv = m.Env.PyObject_GetAttr(m, aw, br)
	a = m.M
	ax = dv
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ax
	dw = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[274])))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dx = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dx)+72))
	if bu == 0 {
		goto at
	}
	dy = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, ay, bt)
	a = m.M
	az = dy
au:
	if az != 0 {
		goto av
	}
	d = c
	e = 617
	goto a
at:
	dz = m.Env.PyObject_GetAttr(m, ay, bt)
	a = m.M
	az = dz
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = az
	bv = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[270])))
	aA = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[275])))
	dB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, dA, aA, dB)
	a = m.M
	if w == 0 {
		goto aw
	}
	bw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bw {
		h = w
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bw + 1
	h = w
C:
	dF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dG = m.G32
	if dF == dG {
		goto ax
	}
	bD = b + 84
	s = 0
	x = h
	bE = -2147483648
ay:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	bG = Fn7923(m, x, bD, bE)
	a = m.M
	if s == bF {
		goto n
	}
	bH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bH {
		goto n
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bI
	if bI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	bJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bJ {
		goto D
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bK
	if bK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
D:
	if bG != 0 {
		goto az
	}
	d = c
	e = 618
	goto a
aw:
	bx = m.Env.PyErr_Occurred(m)
	a = m.M
	if bx == 0 {
		goto E
	}
	dC = m.G8
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_GivenExceptionMatches(m, bx, dD)
	a = m.M
	if dE != 0 {
		goto aA
	}
	d = c
	e = 618
	goto a
E:
	by = Fn7933(m, aA)
	a = m.M
	if by != 0 {
		h = by
		goto C
	}
	d = c
	e = 618
	goto a
aA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
ax:
	aB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bz {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bz + 1
aB:
	bA = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bA {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bA + 1
aC:
	bB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bB {
		goto F
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bC
	if bC != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	bD = b + 80
	s = aC
	x = aB
	bE = 1
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bG
	bL = m.Env.PyList_New(m, int32(0))
	a = m.M
	if bL == 0 {
		d = c
		e = 619
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bL
	g = m.Env.PyList_New(m, int32(4))
	a = m.M
	if g == 0 {
		d = c
		e = 620
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bM = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bM {
		bN = aD
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bM + 1
	dH = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bN = dH
aD:
	bO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bN
	aE = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bP = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bP {
		bQ = aE
		y = bO
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bP + 1
	dI = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bQ = dJ
	y = dI
aE:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = bQ
	dK = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(dK)))
	if K < 1073741824 {
		goto aF
	}
	dL = m.G5
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = dL
G:
	dN = m.G5
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = dN
	bS = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+56))
	if bU == 0 {
		goto aG
	}
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	if bV != 0 {
		goto aH
	}
aG:
	dO = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = dO
	dP = m.G1
	dQ = m.G26
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_Format(m, dR, dP+9702, b)
	a = m.M
aI:
	cp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cp {
		goto H
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cq
	if cq != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	cr = m.G1
	Fn7935(m, cr+37921, 620, cr+1860)
	a = m.M
	j = c
	i = 0
	goto c
aF:
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bR
	*(*int32)(unsafe.Add(a, uint32(bR))) = K + 1
	if K == 1073741823 {
		goto G
	}
	dM = m.G5
	*(*int32)(unsafe.Add(a, uint32(dM))) = K + 2
	goto G
aH:
	dT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[276])))
	dV = m.T0[bV].(func(*base.Module, int32, int32, int32) int32)(m, bS, dU, g)
	a = m.M
	if dV < 0 {
		goto aI
	}
	bW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bW {
		goto I
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bX
	if bX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	dW = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bY = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[272])))
	if z == bY {
		goto aJ
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dX = m.G11
	if bZ != dX {
		goto aK
	}
	dY = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aF = dY & 1
J:
	if aF == 0 {
		goto aL
	}
aJ:
	A = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[277])))
	d2 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[278])))
	d3 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[270])))
	d4 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[279])))
	b1 = Fn7919(m, A+815540, 0, d1, c, d2, d3, d4)
	a = m.M
	if b1 != 0 {
		f = b1
		goto o
	}
	d = c
	e = 624
	goto a
o:
	b9 = 0
	B = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[280])))
	ea = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[278])))
	eb = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[270])))
	ec = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[281])))
	k = Fn7919(m, B+815588, b9, d9, c, ea, eb, ec)
	a = m.M
	if k != 0 {
		goto aM
	}
	L = 0
	N = 718
p:
	cj = m.G1
	Fn7935(m, cj+37921, N, cj+1860)
	a = m.M
	ep = *(*int32)(unsafe.Add(a, uint32(f)))
	aH = L
	aI = b9
	aJ = ep
aN:
	if 1073741823 < aJ {
		goto K
	}
	ck = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ck
	if ck != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	if k == 0 {
		n = aH
		o = aI
		goto q
	}
	O = aH
	P = aI
aO:
	cl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cl {
		n = O
		o = P
		goto q
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cm
	if cm != 0 {
		n = O
		o = P
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	n = O
	o = P
q:
	if n == 0 {
		j = c
		i = o
		goto c
	}
	cn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cn {
		j = c
		i = o
		goto c
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = co
	if co != 0 {
		j = c
		i = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	j = c
	i = o
	goto c
aL:
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	d6 = m.G5
	aG = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[270])))
	b3 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[278])))
	b4 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[277])))
	if d5 != d6 {
		goto aP
	}
	b5 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[282])))
	b6 = Fn7919(m, b5+815556, 0, b4, c, b3, b2, d7)
	a = m.M
	if b6 != 0 {
		f = b6
		goto o
	}
	d = c
	e = 634
	goto a
aK:
	dZ = m.G12
	if bZ == dZ {
		ev = *(*float64)(unsafe.Add(a, uint32(z)+8))
		aF = base.F64_eq(ev, float64(0))
		goto J
	}
	d0 = m.Env.PyObject_RichCompare(m, z, bY, int32(2))
	a = m.M
	b0 = Fn8159(m, d0)
	a = m.M
	if 0 <= b0 {
		aF = b0
		goto J
	}
	d = c
	e = 622
	goto a
aP:
	b7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[283])))
	b8 = Fn7919(m, b7+815572, 0, b4, c, b3, b2, d8)
	a = m.M
	if b8 != 0 {
		f = b8
		goto o
	}
	d = c
	e = 650
	goto a
aM:
	ca = 0
	C = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[284])))
	ee = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[278])))
	ef = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[270])))
	eg = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[285])))
	l = Fn7919(m, C+815604, ca, ed, c, ee, ef, eg)
	a = m.M
	if l == 0 {
		L = ca
		N = 723
		goto p
	}
	eh = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[286])))
	ei = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(ei)+76))
	if cc == 0 {
		goto aQ
	}
	ej = m.T0[cc].(func(*base.Module, int32, int32, int32) int32)(m, f, cb, k)
	a = m.M
	cd = ej
aR:
	if 0 <= cd {
		goto aS
	}
	L = l
	N = 733
	goto p
aQ:
	ek = m.Env.PyObject_SetAttr(m, f, cb, k)
	a = m.M
	cd = ek
	goto aR
aS:
	el = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[287])))
	em = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(em)+76))
	if cf == 0 {
		goto aT
	}
	en = m.T0[cf].(func(*base.Module, int32, int32, int32) int32)(m, f, ce, l)
	a = m.M
	cg = en
aU:
	if 0 <= cg {
		goto aV
	}
	L = l
	N = 734
	goto p
aT:
	eo = m.Env.PyObject_SetAttr(m, f, ce, l)
	a = m.M
	cg = eo
	goto aU
aV:
	ch = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(ch <= 1073741823) {
		O = l
		P = f
		goto aO
	}
	ci = ch + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ci
	aH = l
	aI = f
	aJ = ci
	goto aN
}
func Fn8233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c5, b, ak, c6, O, aO, al, aP, am, aQ, an, aR, ao, aS, ap, c7 int32
	var c8, aq, aT, ar, aU, as, aV, at, aW, P, c9, da, db, au, dc, dd int32
	var aX, aY, av, aZ, aw, de, a0, a1, ax, E, F, df, dg, dh, di, a2 int32
	var a3, dj, a4, a5, ay, k, c, dk, a6, dl, dm, a7, a8, dn, a9, do int32
	var ba, dp, dq, g, dr, bb, ds, bc, dt, du, l, bd, be, dv, bf, dw int32
	var bg, dx, dy, bh, bi, bj, bk, dz, bl, dA, bm, dB, dC, bn, dD, bo int32
	var dE, bp, dF, dG, bq, dH, br, dI, bs, dJ, dK, d, dL, bt, dM, az int32
	var dN, H, bu, bv, dO, dP, dQ, bw, r, bx, by, bz, bA, aA, bB, bC int32
	var aB, bD, bE, bF, bG, dR, h, dS, bH, dT, bI, dU, dV, bJ, bK, bL int32
	var s, dW, aC, t, dX, bM, aD, bN, aE, bO, dY, u, f, i, dZ, bP int32
	var d0, bQ, d1, d2, j, d3, bR, d4, bS, d5, d6, bT, Q, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, I, d7, v, n, d8, b2, d9, ea, eb, ec, ed int32
	var aF, b3, b4, aG, ee, b5, aH, b6, ef, eg, aI, eh, R, b7, S, b8 int32
	var b9, ca, T, cb, cc, cd, ce, cf, cg, G, ei, aJ, w, ej, ch, aK int32
	var ci, aL, cj, ek, x, y, z, el, ck, em, cl, en, eo, o, ep, cm int32
	var eq, cn, er, es, co, cp, cq, cr, cs, ct, cu, cv, cw, et, eu, ev int32
	var U, cx, cy, cz, cA, cB, cC, V, W, X, cD, cE, aM, cF, cG, Y int32
	var Z, aa, cH, cI, A, p, cJ, aN, B, C, D, cK, cL, J, cM, e int32
	var q, ab, cN, cO, ac, cP, cQ, ad, cR, cS, ae, cT, cU, K, af, ew int32
	var ex, ey, ag, cV, cW, ah, cX, cY, ai, cZ, c0, aj, c1, c2, c3, L int32
	var N int32
	var c4, ez, eA int64
	_, _ = db, ey
	c5 = m.G0
	b = c5 - 112
	m.G0 = b
	c4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c4
	ak = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c6
	ez = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[289])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[290])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eA
	if l3 == 0 {
		goto E
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto d
	}
	if O == 0 {
		goto E
	}
	aO = l1 + l2<<2
	switch l2 {
	case 0:
		goto X
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	case 4:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 26280
	c9 = m.G26
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_Format(m, da, P+98397, b)
	a = m.M
e:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ah == 0 {
		goto o
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cX {
		goto o
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cY
	if cY != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
o:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ai == 0 {
		goto p
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cZ {
		goto p
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c0
	if c0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
p:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aj == 0 {
		goto q
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c1 {
		goto q
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c2
	if c2 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
q:
	c3 = m.G1
	Fn7935(m, c3+74499, 1055, c3+1860)
	a = m.M
	L = b
	N = 0
f:
	m.G0 = L + 112
	return N
d:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ag == 0 {
		goto e
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cV {
		goto e
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cW
	if cW != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af + 26280
	ew = m.G26
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_Format(m, ex, af+98397, b+32)
	a = m.M
	goto d
aa:
	K = F + 2
	goto c
ab:
	K = F + 3
	goto c
g:
	dj = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[291])))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+104))
	k = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	dk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(dk)+76))
	if a6 == 0 {
		goto ac
	}
	dl = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, c, a4, k)
	a = m.M
	a7 = dl
ad:
	a8 = 0
	if a8 <= a7 {
		goto ae
	}
	J = 1056
h:
	cM = m.G1
	Fn7935(m, cM+74499, J, cM+1860)
	a = m.M
	e = b
	q = a8
i:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if ab == 0 {
		goto r
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cN {
		goto r
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cO
	if cO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
r:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+100))
	if ac == 0 {
		goto s
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cP {
		goto s
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cQ
	if cQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
s:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if ad == 0 {
		goto t
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cR {
		goto t
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cS
	if cS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
t:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+108))
	if ae == 0 {
		L = e
		N = q
		goto f
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cT {
		L = e
		N = q
		goto f
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cU
	if cU != 0 {
		L = e
		N = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	L = e
	N = q
	goto f
I:
	aX = 0
	aY = (aX - l2) & 3
	if aY == aX {
		ax = l2
		goto af
	}
	av = b + 96 + l2<<2
	aZ = aY
	aw = l2
ag:
	de = *(*int32)(unsafe.Add(a, uint32(av)))
	if de == 0 {
		K = aw
		goto c
	}
	a0 = aw + 1
	a1 = aZ + -1
	if a1 != 0 {
		av = av + 4
		aZ = a1
		aw = a0
		goto ag
	}
	ax = a0
af:
	if uint32(l2+-1) < 3 {
		goto g
	}
	E = b + 96 + ax<<2
	F = ax
ah:
	df = *(*int32)(unsafe.Add(a, uint32(E)))
	if df == 0 {
		K = F
		goto c
	}
	dg = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if dg != 0 {
		goto ai
	}
	K = F + 1
	goto c
X:
	au = 0
	dc = m.G1
	dd = Fn8095(m, l3, aO, b+64, au, b+96, l2, O, dc+77850, au)
	a = m.M
	if dd < au {
		goto d
	}
	goto I
E:
	if l2 != 4 {
		goto Z
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aT {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aT + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aU {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aU + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aV {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aV + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aW {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aW + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	goto g
F:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aS {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aS + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ao
	ap = 0
	c7 = m.G1
	c8 = Fn8095(m, l3, aO, b+64, ap, b+96, l2, O, c7+77850, ap)
	a = m.M
	if c8 < ap {
		goto d
	}
	if 3 < uint32(l2) {
		goto g
	}
	goto I
G:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aR {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aR + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = an
	goto F
H:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aQ {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aQ + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	goto G
Y:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aP {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aP + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	goto H
ai:
	dh = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if dh == 0 {
		goto aa
	}
	di = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if di == 0 {
		goto ab
	}
	a2 = 4
	a3 = F + a2
	if a3 != a2 {
		E = E + 16
		F = a3
		goto ah
	}
	goto g
ac:
	dm = m.Env.PyObject_SetAttr(m, c, a4, k)
	a = m.M
	a7 = dm
	goto ad
ae:
	dn = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[292])))
	do = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(do)+72))
	if ba == 0 {
		goto ar
	}
	dp = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, k, a9)
	a = m.M
	g = dp
as:
	if g != 0 {
		goto at
	}
	J = 1057
	goto h
ar:
	dq = m.Env.PyObject_GetAttr(m, k, a9)
	a = m.M
	g = dq
	goto as
at:
	dr = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[293])))
	ds = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(ds)+72))
	if bc == 0 {
		goto au
	}
	dt = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, g, bb)
	a = m.M
	l = dt
av:
	if l != 0 {
		goto aw
	}
	Y = 1057
	Z = g
	aa = 0
ax:
	cH = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cH {
		A = Y
		p = aa
		goto a
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cI
	if cI != 0 {
		A = Y
		p = aa
		goto a
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	A = Y
	p = aa
a:
	cJ = m.G1
	Fn7935(m, cJ+74499, A, cJ+1860)
	a = m.M
	aN = 0
	if p == aN {
		e = b
		q = aN
		goto i
	}
	B = b
	C = aN
	D = p
j:
	cK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cK {
		e = B
		q = C
		goto i
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cL
	if cL != 0 {
		e = B
		q = C
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	e = B
	q = C
	goto i
au:
	du = m.Env.PyObject_GetAttr(m, g, bb)
	a = m.M
	l = du
	goto av
aw:
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bd {
		goto J
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = be
	if be != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	dv = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[294])))
	dw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(dw)+76))
	if bg == 0 {
		goto ay
	}
	dx = m.T0[bg].(func(*base.Module, int32, int32, int32) int32)(m, c, bf, l)
	a = m.M
	bh = dx
az:
	bi = 0
	if bi <= bh {
		goto aA
	}
	V = 1057
	W = l
	X = bi
aB:
	cD = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cD {
		A = V
		p = X
		goto a
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cE
	if cE != 0 {
		A = V
		p = X
		goto a
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	A = V
	p = X
	goto a
ay:
	dy = m.Env.PyObject_SetAttr(m, c, bf, l)
	a = m.M
	bh = dy
	goto az
aC:
	cG = m.G1
	Fn7935(m, cG+74499, 1066, cG+1860)
	a = m.M
	B = b
	C = 0
	D = d
	goto j
k:
	Fn7926(m, s, f, u, i)
	a = m.M
	A = 1069
	p = d
	goto a
u:
	cF = m.G1
	Fn7935(m, cF+74499, aM, cF+1860)
	a = m.M
	B = b
	C = 0
	D = d
	goto j
aD:
	Fn7926(m, G, x, y, z)
	a = m.M
	aM = 1073
	goto u
aA:
	bj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bj {
		goto K
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bk
	if bk != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	dz = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[295])))
	dA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(dA)+76))
	if bm == 0 {
		goto aE
	}
	dB = m.T0[bm].(func(*base.Module, int32, int32, int32) int32)(m, c, bl, ay)
	a = m.M
	bn = dB
aF:
	if 0 <= bn {
		goto aG
	}
	J = 1058
	goto h
aE:
	dC = m.Env.PyObject_SetAttr(m, c, bl, ay)
	a = m.M
	bn = dC
	goto aF
aG:
	dD = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[296])))
	dE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(dE)+76))
	if bp == 0 {
		goto aH
	}
	dF = m.T0[bp].(func(*base.Module, int32, int32, int32) int32)(m, c, bo, a5)
	a = m.M
	bq = dF
aI:
	if 0 <= bq {
		goto aJ
	}
	J = 1059
	goto h
aH:
	dG = m.Env.PyObject_SetAttr(m, c, bo, a5)
	a = m.M
	bq = dG
	goto aI
aJ:
	dH = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[297])))
	dI = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(dI)+72))
	if bs == 0 {
		goto aK
	}
	dJ = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, k, br)
	a = m.M
	d = dJ
aL:
	if d != 0 {
		goto aM
	}
	J = 1062
	goto h
aK:
	dK = m.Env.PyObject_GetAttr(m, k, br)
	a = m.M
	d = dK
	goto aL
aM:
	dL = m.G5
	if ay != dL {
		goto L
	}
	bt = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[270])))
	az = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[298])))
	dN = *(*int32)(unsafe.Add(a, uint32(az)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dM, az, dN)
	a = m.M
	if H == 0 {
		goto aN
	}
	bu = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bu {
		r = H
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bu + 1
	r = H
M:
	bx = m.Env.PyObject_IsInstance(m, d, r)
	a = m.M
	if bx != -1 {
		goto aO
	}
	Y = 1066
	Z = r
	aa = d
	goto ax
v:
	dS = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[299])))
	dT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(dT)+76))
	if bI == 0 {
		goto aP
	}
	dU = m.T0[bI].(func(*base.Module, int32, int32, int32) int32)(m, c, bH, h)
	a = m.M
	bJ = dU
aQ:
	if bJ < 0 {
		goto aR
	}
	bK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bK {
		goto N
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bL
	if bL != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
N:
	s = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(s)+92))
	aC = dW
aS:
	t = *(*int32)(unsafe.Add(a, uint32(aC)))
	if t == 0 {
		goto aT
	}
	dX = m.G5
	if t != dX {
		goto aU
	}
aT:
	bM = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if bM != 0 {
		aC = bM
		goto aS
	}
	aD = 0
	u = aD
	f = aD
	i = aD
aV:
	dZ = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[300])))
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(d0)+72))
	if bQ == 0 {
		goto aW
	}
	d1 = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, d, bP)
	a = m.M
	j = d1
aX:
	if j == 0 {
		goto l
	}
	d3 = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[300])))
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(d4)+76))
	if bS == 0 {
		goto aY
	}
	d5 = m.T0[bS].(func(*base.Module, int32, int32, int32) int32)(m, c, bR, j)
	a = m.M
	bT = d5
aZ:
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if bT < 0 {
		goto a0
	}
	if 1073741823 < Q {
		goto O
	}
	bU = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bU
	if bU != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	if f == 0 {
		goto w
	}
	bV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bV {
		goto w
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bW
	if bW != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	if u == 0 {
		goto x
	}
	bX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bX {
		goto x
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bY
	if bY != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
x:
	if i == 0 {
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bZ {
		goto b
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b0
	if b0 == 0 {
		goto P
	}
b:
	G = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(G)+92))
	aJ = ei
a1:
	w = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if w == 0 {
		goto a2
	}
	ej = m.G5
	if w != ej {
		goto a3
	}
a2:
	ch = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if ch != 0 {
		aJ = ch
		goto a1
	}
	aK = 0
	x = aK
	y = aK
	z = aK
a4:
	el = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[301])))
	em = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(em)+72))
	if cl == 0 {
		goto a5
	}
	en = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, d, ck)
	a = m.M
	o = en
a6:
	if o == 0 {
		goto Q
	}
	ep = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[301])))
	eq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(eq)+76))
	if cn == 0 {
		goto a7
	}
	er = m.T0[cn].(func(*base.Module, int32, int32, int32) int32)(m, c, cm, o)
	a = m.M
	co = er
a8:
	if co < 0 {
		goto Q
	}
	cp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cp {
		goto R
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cq
	if cq != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
R:
	if x == 0 {
		goto y
	}
	cr = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cr {
		goto y
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cs
	if cs != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	if y == 0 {
		goto z
	}
	ct = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ct {
		goto z
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cu
	if cu != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
z:
	if z == 0 {
		goto m
	}
	cv = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cv {
		goto m
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cw
	if cw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	cA = m.G5
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < cB {
		B = b
		C = cA
		D = d
		goto j
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = cB + 1
	B = b
	C = cC
	D = d
	goto j
S:
	*(*int32)(unsafe.Add(a, uint32(bF))) = bG + 1
	dR = *(*int32)(unsafe.Add(a, uint32(bE)))
	h = dR
	goto v
L:
	bC = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[272])))
	bD = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bD {
		h = aB
		goto v
	}
	bE = bC + 946708
	bF = aB
	bG = bD
	goto S
aN:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto T
	}
	dO = m.G8
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_GivenExceptionMatches(m, bv, dP)
	a = m.M
	if dQ != 0 {
		goto a9
	}
	aM = 1066
	goto u
T:
	bw = Fn7933(m, az)
	a = m.M
	if bw != 0 {
		r = bw
		goto M
	}
	aM = 1066
	goto u
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
aO:
	by = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < by {
		goto U
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bz
	if bz != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
U:
	if bx == 0 {
		goto L
	}
	bA = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[302])))
	bB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741824 <= bB {
		h = aA
		goto v
	}
	bE = bA + 946712
	bF = aA
	bG = bB
	goto S
aP:
	dV = m.Env.PyObject_SetAttr(m, c, bH, h)
	a = m.M
	bJ = dV
	goto aQ
aR:
	if h == 0 {
		goto aC
	}
	V = 1066
	W = h
	X = d
	goto aB
aU:
	bN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bN {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bN + 1
ba:
	aE = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bO {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bO + 1
bb:
	dY = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	u = t
	f = aE
	i = dY
	goto aV
aW:
	d2 = m.Env.PyObject_GetAttr(m, d, bP)
	a = m.M
	j = d2
	goto aX
P:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
l:
	I = *(*int32)(unsafe.Add(a, uint32(s)+88))
	d7 = m.G4
	if I == 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(I)+4))
	n = *(*int32)(unsafe.Add(a, uint32(d7)))
	if v != n {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(s)+88)) = 0
	S = I
bd:
	b8 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b8 {
		goto A
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b9
	if b9 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
A:
	ca = *(*int32)(unsafe.Add(a, uint32(s)+92))
	T = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = u
	if T == 0 {
		goto B
	}
	cb = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cb {
		goto B
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cc
	if cc != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
B:
	if f == 0 {
		goto C
	}
	cd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cd {
		goto C
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ce
	if ce != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	if i == 0 {
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cf {
		goto b
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cg
	if cg != 0 {
		goto b
	}
	goto P
aY:
	d6 = m.Env.PyObject_SetAttr(m, c, bR, j)
	a = m.M
	bT = d6
	goto aZ
a0:
	if 1073741823 < Q {
		goto l
	}
	b1 = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b1
	if b1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto l
bc:
	d8 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(d8)+84))
	if b2&67108864 == 0 {
		goto be
	}
	d9 = Fn7942(m, v, n)
	a = m.M
	aI = d9
V:
	if aI == 0 {
		goto k
	}
	eh = *(*int32)(unsafe.Add(a, uint32(s)+88))
	R = eh
W:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(s)+88)) = b7
	if R == b7 {
		goto A
	}
	S = R
	goto bd
be:
	ea = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+84))
	if -1 < eb {
		goto n
	}
	if -1 < b2 {
		goto n
	}
	ec = *(*int32)(unsafe.Add(a, uint32(v)+84))
	if ec&1073741824 == 0 {
		goto n
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if ed&64 == 0 {
		goto n
	}
	aF = *(*int32)(unsafe.Add(a, uint32(v)+172))
	if aF == 0 {
		goto bf
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	if b3 < 1 {
		goto k
	}
	b4 = b3
	aG = aF + 16
bg:
	ee = *(*int32)(unsafe.Add(a, uint32(aG)))
	if ee == n {
		R = I
		goto W
	}
	b5 = b4 + -1
	if b5 == 0 {
		goto k
	}
	b4 = b5
	aG = aG + 4
	goto bg
n:
	eg = m.Env.PyErr_GivenExceptionMatches(m, v, n)
	a = m.M
	aI = eg
	goto V
bf:
	aH = v
bh:
	if aH == 0 {
		goto bi
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aH)+128))
	if b6 != n {
		aH = b6
		goto bh
	}
	R = I
	goto W
bi:
	ef = m.G30
	aI = base.B2i32(n == ef)
	goto V
a3:
	ci = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ci {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ci + 1
bj:
	aL = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cj {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cj + 1
bk:
	ek = m.Env.PyException_GetTraceback(m, w)
	a = m.M
	x = aL
	y = w
	z = ek
	goto a4
a5:
	eo = m.Env.PyObject_GetAttr(m, d, ck)
	a = m.M
	o = eo
	goto a6
Q:
	Fn7894(m, o)
	a = m.M
	et = m.G4
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = Fn7925(m, G, eu)
	a = m.M
	if ev == 0 {
		goto aD
	}
	U = *(*int32)(unsafe.Add(a, uint32(G)+88))
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(G)+88)) = cx
	if U == cx {
		goto D
	}
	cy = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cy {
		goto D
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cz
	if cz != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
D:
	Fn7926(m, G, x, y, z)
	a = m.M
	goto m
a7:
	es = m.Env.PyObject_SetAttr(m, c, cm, o)
	a = m.M
	co = es
	goto a8
}
func Fn10136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cM, b, aw, cN, G, ax, aa, ay, ab, az, ac, cO, cP, ad, aA, ae int32
	var aB, H, cQ, cR, cS, af, cT, cU, aC, ag, ah, aD, cV, aE, aF, ai int32
	var r, s, cW, cX, cY, cZ, aG, c0, aj, I, aH, c1, ak, c2, A, aI int32
	var aJ, c3, c4, c5, aK, i, c6, c7, al, am, aL, aM, aN, aO, t, aP int32
	var B, aQ, c8, c9, da, db, dc, dd, de, df, dg, dh, aR, di, aS, aT int32
	var aU, aV, k, dj, aW, aX, l, dk, aY, aZ, a0, c, dl, a1, a2, n int32
	var a3, a4, a5, J, dm, a6, o, dn, K, an, a7, a8, a9, ba, u, C int32
	var bb, bc, ao, L, bd, be, bf, bg, bh, bi, bj, bk, bl, D, do, ap int32
	var p, dp, bm, aq, bn, ar, bo, dq, N, e, f, dr, bp, ds, bq, dt int32
	var du, g, br, dv, dw, d, bs, as, bt, bu, bv, bw, bx, dx, q, by int32
	var dy, dz, O, bz, bA, bB, bC, bD, bE, bF, bG, P, bH, bI, bJ, bK int32
	var bL, bM, dA, bN, dB, bO, dC, bP, at, bQ, bR, bS, bT, v, w, x int32
	var y, dD, bU, dE, dF, dG, bV, dH, dI, dJ, dK, h, bW, bX, bY, bZ int32
	var dL, dM, dN, dO, dP, au, b0, b1, dQ, av, b2, Q, b3, b4, b5, b6 int32
	var b7, b8, b9, ca, cb, cc, cd, ce, cf, R, cg, ch, ci, cj, ck, cl int32
	var cm, cn, co, dR, dS, cp, dT, dU, dV, dW, z, cq, cr, cs, ct, dX int32
	var dY, cu, cv, dZ, d0, S, cw, cx, T, cy, cz, U, cA, cB, cC, j int32
	var V, cD, cE, W, cF, cG, E, X, d1, d2, d3, Y, cH, cI, Z, cJ int32
	var cK, cL, F int32
	var d4 int64
	_, _ = cS, d3
	cM = m.G0
	b = cM - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aw = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cN
	d4 = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[304])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d4
	if l3 == 0 {
		goto E
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto e
	}
	if G == 0 {
		goto E
	}
	ax = l1 + l2<<2
	switch l2 {
	case 0:
		goto aa
	case 1:
		goto F
	case 2:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 6617
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 26280
	cQ = m.G26
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, H+98397, b)
	a = m.M
f:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Z == 0 {
		goto j
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cJ {
		goto j
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cK
	if cK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
j:
	cL = m.G1
	Fn9809(m, cL+6452, 1020, cL+3661)
	a = m.M
	F = 0
g:
	m.G0 = b + 112
	return F
e:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Y == 0 {
		goto f
	}
	cH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cH {
		goto f
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cI
	if cI != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 6617
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X + 26280
	d1 = m.G26
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_Format(m, d2, X+98397, b+32)
	a = m.M
	goto e
ad:
	E = r + 2
	goto c
ae:
	E = r + 3
	goto c
h:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	aH = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[305])))
	ak = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[306])))
	c2 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, c1, ak, c2)
	a = m.M
	if A == I {
		goto af
	}
	aI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aI {
		i = A
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aI + 1
	i = A
G:
	c6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c7 = m.G32
	if c6 == c7 {
		goto ag
	}
	t = 0
	aP = -2147483643
	B = i
	aQ = b + 64 | 4
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	c8 = m.G78
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c9
	da = m.G79
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = db
	dc = m.G38
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dd
	de = m.G80
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = df
	dg = m.G81
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dh
	aR = 0
	di = Fn9801(m, B, aQ, aP, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = di
	if t == aR {
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aS {
		goto k
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aT
	if aT != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	aU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aU {
		goto H
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aV
	if aV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
H:
	k = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if k == 0 {
		goto i
	}
	dj = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[307])))
	l = m.Env.X_PyType_Lookup(m, aW, aX)
	a = m.M
	if l == 0 {
		goto ai
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(dk)+136))
	if aY != 0 {
		goto aj
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aZ {
		c = l
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aZ + 1
	c = l
I:
	dl = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[308])))
	n = m.Env.X_PyType_Lookup(m, a1, a2)
	a = m.M
	if n == 0 {
		goto ak
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+136))
	if a4 != 0 {
		goto al
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a5 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a5 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	a6 = a3
	o = n
an:
	dn = m.G32
	if a6 == dn {
		goto ao
	}
	u = 0
	C = o
	bb = b + 68
	bc = -2147483648
ap:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	L = Fn9801(m, C, bb, bc, ao)
	a = m.M
	if u == ao {
		goto l
	}
	bd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bd {
		goto l
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = be
	if be != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	bf = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bf {
		goto J
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bg
	if bg != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
J:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bh
	if L == bh {
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bi {
		goto K
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bj
	if bj != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
K:
	bk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bk {
		goto L
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bl
	if bl != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	D = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(D)+92))
	ap = do
aq:
	p = *(*int32)(unsafe.Add(a, uint32(ap)))
	if p == 0 {
		goto ar
	}
	dp = m.G5
	if p != dp {
		goto as
	}
ar:
	bm = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if bm != 0 {
		ap = bm
		goto aq
	}
	aq = 0
	N = aq
	e = aq
	f = aq
at:
	dr = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[309])))
	ds = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(ds)+72))
	if bq == 0 {
		goto au
	}
	dt = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, aj, bp)
	a = m.M
	g = dt
av:
	if g == 0 {
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < br {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = br + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c0
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	d = m.Env.PyObject_VectorcallMethod(m, dw, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bs {
		goto n
	}
	as = bs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		bu = as
		goto ax
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bt {
		goto n
	}
	bu = bt
ax:
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bv
	if bv != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if d == 0 {
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bw {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bw + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bx = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dx
	q = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[312])))
	if q == 0 {
		goto az
	}
	by = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < by {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = by + 1
aA:
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[313])))
	O = m.Env.PyObject_VectorcallMethod(m, dz, b+64, int32(-2147483647), q)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bz {
		goto M
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bA
	if bA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	bB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bB {
		goto N
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bC
	if bC != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bD {
		goto O
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bE
	if bE != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bF
	if O != 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
b:
	bT = m.G1
	Fn9809(m, bT+6452, 1028, bT+3661)
	a = m.M
	Fn10010(m, D, b+108, b+104, b+100)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if y == 0 {
		goto o
	}
	dD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(dD)+64))
	if bU != 0 {
		goto aC
	}
	dE = m.Env.PyObject_Call(m, c, y, int32(0))
	a = m.M
	h = dE
P:
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		goto Q
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bX
	if bX != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	bY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bY {
		goto R
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bZ
	if bZ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
R:
	if h == 0 {
		goto o
	}
	dL = m.G33
	if h == dL {
		goto S
	}
	dM = m.G34
	if h == dM {
		goto S
	}
	dN = m.G5
	if h != dN {
		goto aD
	}
S:
	dO = m.G33
	au = base.B2i32(h == dO)
aE:
	b0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b0 {
		goto T
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b1
	if b1 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
T:
	if au < 0 {
		goto o
	}
	if au != 0 {
		goto aF
	}
	dQ = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn9833(m, dQ, v, w, x)
	a = m.M
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = av
o:
	b2 = *(*int32)(unsafe.Add(a, uint32(D)+92))
	Q = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = N
	if Q == 0 {
		goto p
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b3 {
		goto p
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b4
	if b4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
p:
	if e == 0 {
		goto q
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b5 {
		goto q
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b6
	if b6 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	if f == 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b7 {
		goto a
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b8
	if b8 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if S == 0 {
		goto i
	}
	cw = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cw {
		goto i
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cx
	if cx != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
i:
	T = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if T == 0 {
		goto r
	}
	cy = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cy {
		goto r
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cz
	if cz != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
r:
	U = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if U == 0 {
		goto s
	}
	cA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cA {
		goto s
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cB
	if cB != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
s:
	cC = m.G1
	Fn9809(m, cC+6452, 1021, cC+3661)
	a = m.M
	j = 0
d:
	V = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if V == 0 {
		goto t
	}
	cD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cD {
		goto t
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cE
	if cE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
t:
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if W == 0 {
		F = j
		goto g
	}
	cF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cF {
		F = j
		goto g
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cG
	if cG != 0 {
		F = j
		goto g
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	F = j
	goto g
U:
	aC = (2 - l2) & 3
	if aC == 0 {
		ai = l2
		goto aG
	}
	ag = l2
	ah = b + 56 + l2<<2
	aD = aC
aH:
	cV = *(*int32)(unsafe.Add(a, uint32(ah)))
	if cV == 0 {
		E = ag
		goto c
	}
	aE = ag + 1
	aF = aD + -1
	if aF != 0 {
		ag = aE
		ah = ah + 4
		aD = aF
		goto aH
	}
	ai = aE
aG:
	if uint32(l2+1) < 3 {
		goto h
	}
	r = ai
	s = b + 56 + ai<<2
aI:
	cW = *(*int32)(unsafe.Add(a, uint32(s)))
	if cW == 0 {
		E = r
		goto c
	}
	cX = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if cX != 0 {
		goto aJ
	}
	E = r + 1
	goto c
aa:
	af = 0
	cT = m.G1
	cU = Fn9997(m, l3, ax, b+64, af, b+56, l2, G, cT+6617, af)
	a = m.M
	if cU < af {
		goto e
	}
	goto U
E:
	if l2 != 2 {
		goto ac
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aA {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aA + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aB {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aB + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	goto h
F:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < az {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = az + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = 0
	cO = m.G1
	cP = Fn9997(m, l3, ax, b+64, ac, b+56, l2, G, cO+6617, ac)
	a = m.M
	if cP < ac {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto U
ab:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ay {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ay + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	goto F
aJ:
	cY = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if cY == 0 {
		goto ad
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if cZ == 0 {
		goto ae
	}
	aG = r + 4
	if aG != 2 {
		r = aG
		s = s + 16
		goto aI
	}
	goto h
af:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto aO
	}
	c3 = m.G8
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_GivenExceptionMatches(m, aJ, c4)
	a = m.M
	if c5 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aO:
	aK = Fn9816(m, ak)
	a = m.M
	if aK == 0 {
		goto a
	}
	i = aK
	goto G
ag:
	al = *(*int32)(unsafe.Add(a, uint32(i)+8))
	am = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aL {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aL + 1
aP:
	aM = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aM {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aM + 1
aQ:
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aN {
		goto V
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aO
	if aO != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
V:
	t = am
	aP = 6
	B = al
	aQ = b + 64
	goto ah
ai:
	dZ = m.G4
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	m.Env.PyErr_SetObject(m, d0, aX)
	a = m.M
	goto a
aj:
	a0 = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, l, k, aW)
	a = m.M
	if a0 == 0 {
		goto a
	}
	c = a0
	goto I
m:
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cu {
		goto a
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cv
	if cv != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
ak:
	dX = m.G4
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	m.Env.PyErr_SetObject(m, dY, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto m
al:
	J = m.T0[a4].(func(*base.Module, int32, int32, int32) int32)(m, n, k, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	if J == 0 {
		goto m
	}
	dm = *(*int32)(unsafe.Add(a, uint32(J)+4))
	a6 = dm
	o = J
	goto an
ao:
	K = *(*int32)(unsafe.Add(a, uint32(o)+8))
	an = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a7 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a7 + 1
aR:
	a8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a8 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a8 + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	a9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a9 {
		goto W
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ba
	if ba != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
W:
	u = an
	C = K
	bb = b + 64
	bc = 1
	goto ap
as:
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bn {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bn + 1
aT:
	ar = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bo {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bo + 1
aU:
	dq = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	N = p
	e = ar
	f = dq
	goto at
au:
	du = m.Env.PyObject_GetAttr(m, aj, bp)
	a = m.M
	g = du
	goto av
u:
	cq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cq {
		goto X
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cr
	if cr != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
X:
	if z == 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cs {
		j = O
		goto d
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ct
	if ct != 0 {
		j = O
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	j = O
	goto d
aV:
	dR = m.G1
	dS = m.Env.Py_EnterRecursiveCall(m, dR+12836)
	a = m.M
	if dS != 0 {
		goto Y
	}
	cp = m.T0[bO].(func(*base.Module, int32, int32, int32) int32)(m, c, bN, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cp != 0 {
		z = cp
		goto u
	}
	dT = m.Env.PyErr_Occurred(m)
	a = m.M
	if dT != 0 {
		goto Y
	}
	dU = m.G1
	dV = m.G28
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	m.Env.PyErr_SetString(m, dW, dU+47128)
	a = m.M
Y:
	z = 0
	goto u
az:
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bP {
		goto b
	}
	at = bP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		bR = at
		goto aW
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bQ {
		goto b
	}
	bR = bQ
aW:
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bS
	if bS != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
aB:
	bG = *(*int32)(unsafe.Add(a, uint32(D)+92))
	P = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = N
	if P == 0 {
		goto v
	}
	bH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bH {
		goto v
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bI
	if bI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
v:
	if e == 0 {
		goto w
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bJ {
		goto w
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bK
	if bK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	if f == 0 {
		goto x
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bL {
		goto x
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bM
	if bM != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	dA = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[314])))
	dB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(dB)+64))
	if bO != 0 {
		goto aV
	}
	dC = m.Env.PyObject_Call(m, c, bN, int32(0))
	a = m.M
	z = dC
	goto u
aF:
	if v == 0 {
		goto y
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b9 {
		goto y
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ca
	if ca != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	if w == 0 {
		goto z
	}
	cb = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cb {
		goto z
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cc
	if cc != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
z:
	if x == 0 {
		goto A
	}
	cd = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cd {
		goto A
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ce
	if ce != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
A:
	cf = *(*int32)(unsafe.Add(a, uint32(D)+92))
	R = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = N
	if R == 0 {
		goto B
	}
	cg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cg {
		goto B
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ch
	if ch != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
B:
	if e == 0 {
		goto C
	}
	ci = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ci {
		goto C
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cj
	if cj != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	if f == 0 {
		goto D
	}
	ck = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ck {
		goto D
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cl
	if cl != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	cm = m.G5
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < cn {
		j = cm
		goto d
	}
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(co))) = cn + 1
	j = co
	goto d
aC:
	dF = m.G1
	dG = m.Env.Py_EnterRecursiveCall(m, dF+12836)
	a = m.M
	if dG != 0 {
		goto Z
	}
	bV = m.T0[bU].(func(*base.Module, int32, int32, int32) int32)(m, c, y, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bV != 0 {
		h = bV
		goto P
	}
	dH = m.Env.PyErr_Occurred(m)
	a = m.M
	if dH != 0 {
		goto Z
	}
	dI = m.G1
	dJ = m.G28
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	m.Env.PyErr_SetString(m, dK, dI+47128)
	a = m.M
Z:
	h = 0
	goto P
aD:
	dP = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	au = dP
	goto aE
}
func Fn10221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, de, b, aX, S, aY, aj, aZ, ak, a0, al, a1, df, a2, dg, am int32
	var a3, an, a4, ao, a5, T, dh, di, dj, dk, a6, dl, a7, a8, ap, aq int32
	var dm, ar, as, t, u, dn, do, dp, dq, a9, dr, ba, ds, o, v, dt int32
	var bb, du, dv, d, bc, bd, be, dw, at, dx, z, bf, bg, dy, dz, dA int32
	var bh, l, dB, bi, dC, bj, dD, dE, h, au, bk, bl, bm, av, A, dF int32
	var dG, dH, dI, w, bn, dJ, dK, aw, ax, bo, bp, bq, br, x, q, bs int32
	var bt, bu, dL, r, bv, i, bw, bx, by, bz, bA, bB, bC, bD, ay, bE int32
	var bF, bG, bH, az, dM, dN, j, bI, aA, bJ, bK, bL, bM, aB, dO, dP int32
	var B, bN, aC, bO, bP, bQ, dQ, dR, e, bR, bS, bT, bU, bV, bW, aD int32
	var dS, bX, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, U, f, aE int32
	var d4, bY, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, V, W, g int32
	var eg, bZ, eh, b0, ei, ej, c, b1, aF, ek, b2, b3, el, em, en, eo int32
	var ep, eq, er, es, et, eu, ev, X, ew, aG, Y, b4, k, b5, ex, b6 int32
	var b7, ey, ez, eA, Z, b8, aH, aI, aJ, b9, ca, cb, aK, eB, n, aa int32
	var cc, cd, eC, ce, cf, cg, y, aL, C, D, aM, ch, eD, ci, cj, ck int32
	var eE, cl, cm, cn, co, cp, cq, cr, cs, eF, eG, eH, ct, cu, E, F int32
	var G, cv, cw, cx, s, aN, aO, cy, cz, cA, cB, cC, aP, aQ, aR, aS int32
	var aT, cD, cE, cF, cG, cH, cI, cJ, ab, cK, cL, H, I, J, K, cM int32
	var L, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, aU, aV, cY, p int32
	var N, O, cZ, c0, ac, c1, c2, ad, c3, c4, ae, c5, c6, P, af, eI int32
	var eJ, eK, ag, c7, c8, ah, c9, da, ai, db, dc, dd, Q, R int32
	var eL, eM int64
	_, _ = dj, eK
	aW = 0
	de = m.G0
	b = de - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aX = m.G1
	eL = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[315])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eM
	if l3 == aW {
		goto x
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto b
	}
	if S == 0 {
		goto x
	}
	aY = l1 + l2<<2
	switch l2 {
	case 0:
		goto ab
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 67185
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 26280
	dh = m.G26
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, T+98397, b)
	a = m.M
c:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ah == 0 {
		goto g
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c9 {
		goto g
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = da
	if da != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
g:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ai == 0 {
		goto h
	}
	db = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < db {
		goto h
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dc
	if dc != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
h:
	dd = m.G1
	Fn10176(m, dd+66937, 10, dd+1462)
	a = m.M
	Q = b
	R = 0
d:
	m.G0 = Q + 96
	return R
b:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ag == 0 {
		goto c
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c7 {
		goto c
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c8
	if c8 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 67185
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af + 26280
	eI = m.G26
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_Format(m, eJ, af+98397, b+32)
	a = m.M
	goto b
ae:
	P = u + 2
	goto a
af:
	P = u + 3
	goto a
ag:
	P = l2 + aq
	goto a
e:
	dr = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[317])))
	ds = *(*int32)(unsafe.Add(a, uint32(b)+72))
	o = *(*int32)(unsafe.Add(a, uint32(b)+68))
	v = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dt = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if bb == 0 {
		goto ah
	}
	du = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, v, ba)
	a = m.M
	d = du
ai:
	bc = 0
	if d == bc {
		goto A
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bd {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bd + 1
aj:
	be = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[318])))
	at = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[319])))
	dx = *(*int32)(unsafe.Add(a, uint32(at)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, dw, at, dx)
	a = m.M
	if z == 0 {
		goto ak
	}
	bf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bf {
		l = z
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bf + 1
	l = z
B:
	dB = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[320])))
	dC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(dC)+72))
	if bj == 0 {
		goto al
	}
	dD = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, l, bi)
	a = m.M
	h = dD
am:
	au = 13
	if h != 0 {
		goto an
	}
	bk = 0
	cz = l
	cA = bk
	cB = au
	cC = bk
ao:
	aP = cz
	aQ = 0
	aR = cA
	aS = cB
	aT = cC
C:
	cD = aP
	cE = d
	cF = aQ
	cG = aR
	cH = aS
	cI = aT
	cJ = 0
	ab = d
ap:
	cK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cK {
		goto D
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cL
	if cL != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
D:
	H = cD
	I = cE
	J = cG
	K = cF
	cM = cH
	L = cI
	cN = cJ
aq:
	if I == 0 {
		goto i
	}
	cO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cO {
		goto i
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cP
	if cP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	if L == 0 {
		goto j
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cQ {
		goto j
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cR
	if cR != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	if J == 0 {
		goto k
	}
	cS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cS {
		goto k
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cT
	if cT != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	if H == 0 {
		goto l
	}
	cU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cU {
		goto l
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cV
	if cV != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
l:
	if K == 0 {
		goto m
	}
	cW = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cW {
		goto m
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cX
	if cX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
m:
	aU = cM
	aV = cN
E:
	cY = m.G1
	Fn10176(m, cY+66937, aU, cY+1462)
	a = m.M
	p = b
	N = bc
	O = aV
ar:
	if O == 0 {
		goto n
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cZ {
		goto n
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = c0
	if c0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
n:
	ac = *(*int32)(unsafe.Add(a, uint32(p)+64))
	if ac == 0 {
		goto o
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c1 {
		goto o
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = c2
	if c2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
o:
	ad = *(*int32)(unsafe.Add(a, uint32(p)+68))
	if ad == 0 {
		goto p
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < c3 {
		goto p
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = c4
	if c4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
p:
	ae = *(*int32)(unsafe.Add(a, uint32(p)+72))
	if ae == 0 {
		Q = p
		R = N
		goto d
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < c5 {
		Q = p
		R = N
		goto d
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = c6
	if c6 != 0 {
		Q = p
		R = N
		goto d
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	Q = p
	R = N
	goto d
F:
	a7 = 3
	a8 = l2 & a7
	if a8 == a7 {
		as = l2
		goto as
	}
	ap = b + 64 + l2<<2
	aq = 0
at:
	dm = *(*int32)(unsafe.Add(a, uint32(ap)))
	if dm == 0 {
		goto ag
	}
	ar = aq + 1
	if a8^ar != 3 {
		ap = ap + 4
		aq = ar
		goto at
	}
	as = l2 + ar
as:
	if uint32(l2) < 3 {
		goto e
	}
	t = b + 64 + as<<2
	u = as
au:
	dn = *(*int32)(unsafe.Add(a, uint32(t)))
	if dn == 0 {
		P = u
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if do != 0 {
		goto av
	}
	P = u + 1
	goto a
ab:
	dk = m.G1
	a6 = 0
	dl = Fn10222(m, l3, aY, b+80, b+64, l2, S, dk+67185, a6)
	a = m.M
	if dl < a6 {
		goto b
	}
	goto F
x:
	if l2 != 3 {
		goto ad
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a3 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = a3 + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a4 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a4 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a5 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a5 + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	goto e
y:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a1 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a1 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	df = m.G1
	a2 = 0
	dg = Fn10222(m, l3, aY, b+80, b+64, l2, S, df+67185, a2)
	a = m.M
	if dg < a2 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto F
z:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a0 + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	goto y
ac:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aZ {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aZ + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	goto z
av:
	dp = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if dp == 0 {
		goto ae
	}
	dq = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if dq == 0 {
		goto af
	}
	a9 = u + 4
	if a9 != 3 {
		t = t + 16
		u = a9
		goto au
	}
	goto e
ah:
	dv = m.Env.PyObject_GetAttr(m, v, ba)
	a = m.M
	d = dv
	goto ai
q:
	cy = 0
	cz = cy
	cA = cy
	cB = aN
	cC = aO
	goto ao
G:
	aN = 12
	aO = 0
	goto q
aC:
	aD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dS = m.G15
	if aD != dS {
		goto aD
	}
	bX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bX {
		f = o
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bX + 1
	f = o
H:
	aE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d4 = m.G15
	if aE != d4 {
		goto aE
	}
	bY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bY {
		g = e
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bY + 1
	g = e
I:
	eg = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[317])))
	eh = *(*int32)(unsafe.Add(a, uint32(v)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(eh)+72))
	if b0 == 0 {
		goto aF
	}
	ei = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, v, bZ)
	a = m.M
	c = ei
aG:
	b1 = 0
	if c != 0 {
		goto aH
	}
	E = g
	F = b1
	G = 0
r:
	cv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cv {
		goto J
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cw
	if cw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	cx = 17
	s = 0
	if G == s {
		H = s
		I = E
		J = s
		K = s
		cM = cx
		L = F
		cN = e
		goto aq
	}
	cD = s
	cE = E
	cF = s
	cG = s
	cH = cx
	cI = F
	cJ = e
	ab = G
	goto ap
A:
	aU = 11
	aV = 0
	goto E
ak:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto aI
	}
	dy = m.G8
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_GivenExceptionMatches(m, bg, dz)
	a = m.M
	if dA == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	bh = Fn10178(m, at)
	a = m.M
	if bh == 0 {
		goto G
	}
	l = bh
	goto B
al:
	dE = m.Env.PyObject_GetAttr(m, l, bi)
	a = m.M
	h = dE
	goto am
an:
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bl {
		goto K
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bm
	if bm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	av = 0
	A = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[321])))
	dG = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[322])))
	dH = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[318])))
	dI = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[323])))
	w = Fn10170(m, A+846448, av, dF, av, dG, dH, dI)
	a = m.M
	if w == 0 {
		bn = 0
		aP = bn
		aQ = h
		aR = bn
		aS = au
		aT = av
		goto C
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dK = m.G32
	if dJ == dK {
		goto aJ
	}
	x = h
	q = 0
	bs = b + 80 | 4
	bt = -2147483647
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ds
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	bu = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dL
	r = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[325])))
	if r == 0 {
		bE = w
		bF = x
		bG = q
		goto aL
	}
	bv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bv {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bv + 1
aM:
	i = m.Env.PyObject_Vectorcall(m, x, bs, bt, r)
	a = m.M
	if q == 0 {
		goto s
	}
	bw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bw {
		goto s
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bx
	if bx != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	by = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < by {
		goto L
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bz
	if bz != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
L:
	bA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bA {
		goto M
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bB
	if bB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
M:
	bC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bC {
		goto N
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bD
	if bD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
N:
	if i != 0 {
		goto aN
	}
	ay = 0
	bE = ay
	bF = ay
	bG = ay
aL:
	aP = bE
	aQ = bF
	aR = bG
	aS = au
	aT = 0
	goto C
aJ:
	aw = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bo {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bo + 1
aO:
	bp = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bp {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bp + 1
aP:
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bq {
		goto O
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = br
	if br != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
O:
	x = aw
	q = ax
	bs = b + 80
	bt = 2
	goto aK
aN:
	bH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bH {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bH + 1
aQ:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	j = m.Env.PyObject_VectorcallMethod(m, dN, b+80, int32(-2147483647), az)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bI {
		goto t
	}
	aA = bI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aA
	if aA != 0 {
		bK = aA
		goto aR
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bJ {
		goto t
	}
	bK = bJ
aR:
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bL
	if bL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	if j == 0 {
		aN = 14
		aO = az
		goto q
	}
	bM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bM {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bM + 1
aS:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	B = m.Env.PyObject_VectorcallMethod(m, dP, b+80, int32(-2147483647), aB)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bN {
		goto u
	}
	aC = bN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		bP = aC
		goto aT
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bO {
		goto u
	}
	bP = bO
aT:
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bQ
	if bQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	if B == 0 {
		aN = 15
		aO = aB
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	e = m.Env.PyObject_VectorcallMethod(m, dR, b+80, int32(-2147483646), int32(0))
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bR {
		goto P
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bS
	if bS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	bT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bT {
		goto Q
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bU
	if bU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Q:
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bV {
		goto R
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bW
	if bW != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
R:
	if e != 0 {
		goto aC
	}
	goto A
aD:
	dT = m.G11
	if aD != dT {
		goto aU
	}
	dU = m.G11
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+44))
	dW = m.T0[dV].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	U = dW
S:
	if U != 0 {
		f = U
		goto H
	}
	aU = 17
	aV = e
	goto E
aU:
	dX = m.G12
	if aD == dX {
		dY = m.G12
		dZ = *(*int32)(unsafe.Add(a, uint32(dY)+44))
		d0 = m.T0[dZ].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		U = d0
		goto S
	}
	d1 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[329])))
	d3 = m.Env.PyObject_Format(m, o, d2)
	a = m.M
	U = d3
	goto S
aE:
	d5 = m.G11
	if aE != d5 {
		goto aV
	}
	d6 = m.G11
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+44))
	d8 = m.T0[d7].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	V = d8
T:
	W = 0
	if V == W {
		E = W
		F = W
		G = W
		goto r
	}
	g = V
	goto I
aV:
	d9 = m.G12
	if aE == d9 {
		ea = m.G12
		eb = *(*int32)(unsafe.Add(a, uint32(ea)+44))
		ec = m.T0[eb].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		V = ec
		goto T
	}
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[329])))
	ef = m.Env.PyObject_Format(m, e, ee)
	a = m.M
	V = ef
	goto T
aF:
	ej = m.Env.PyObject_GetAttr(m, v, bZ)
	a = m.M
	c = ej
	goto aG
aH:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ek = m.G15
	if aF != ek {
		goto aW
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b2 <= 1073741823 {
		goto aX
	}
	k = c
v:
	b5 = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	ey = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(g)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(k)+8))
	Z = 2
	b8 = ey + ez + eA + Z
	aH = 25
	aI = 31
	aJ = 7
	b9 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ca = b7<<(uint(aH)%32)>>(uint(aI)%32) + int32(uint32(b7)>>(uint(Z)%32))&aJ | (b6<<(uint(aH)%32)>>(uint(aI)%32) + int32(uint32(b6)>>(uint(Z)%32))&aJ) | (b9<<(uint(aH)%32)>>(uint(aI)%32) + int32(uint32(b9)>>(uint(Z)%32))&aJ)
	cb = 4
	if ca < cb {
		goto aY
	}
	aK = cb
aZ:
	eB = *(*int32)(unsafe.Add(a, uint32(b5+562176+aK<<2)))
	n = m.Env.PyUnicode_New(m, b8, eB)
	a = m.M
	if n == 0 {
		goto f
	}
	aa = aK >> 1
	cc = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if cc&32 == 0 {
		goto a0
	}
	if cc&64 != 0 {
		goto a1
	}
	cd = 28
a2:
	ce = n + cd
a3:
	cf = int32(base.Ui32(int32(2147483647)) >> (uint(aa) % 32))
	if cf < b8 {
		goto U
	}
	cg = 0
	y = cg
	aL = cg
a4:
	C = *(*int32)(unsafe.Add(a, uint32(b+80+aL)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if D == 0 {
		cl = y
		goto a5
	}
	if cf-D < y {
		goto U
	}
	aM = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if aM&32 == 0 {
		goto a6
	}
	if aM&64 != 0 {
		goto a7
	}
	ch = 28
a8:
	ci = C + ch
a9:
	if int32(uint32(aM)>>2)&7 != int32(1)<<(uint(aa)%32) {
		goto ba
	}
	cj = D << (uint(aa) % 32)
	if cj == 0 {
		goto w
	}
	base.MemoryCopy(m, int32(int64(ce)+int64(y<<(uint(aa)%32))), ci, cj)
w:
	cl = D + y
a5:
	cm = aL + 4
	if cm != 16 {
		y = cl
		aL = cm
		goto a4
	}
	cn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cn {
		goto V
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = co
	if co != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
V:
	cp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cp {
		goto W
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cq
	if cq != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
W:
	cr = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cr {
		goto X
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cs
	if cs != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
X:
	p = b
	N = n
	O = e
	goto ar
Y:
	if 1073741823 < aG {
		k = Y
		goto v
	}
	b4 = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b4
	if b4 != 0 {
		k = Y
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = Y
	goto v
aW:
	el = m.G11
	if aF != el {
		goto bb
	}
	em = m.G11
	en = *(*int32)(unsafe.Add(a, uint32(em)+44))
	eo = m.T0[en].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	X = eo
Z:
	if X != 0 {
		goto bc
	}
	E = g
	F = c
	G = 0
	goto r
aX:
	b3 = b2 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = b3
	aG = b3
	Y = c
	goto Y
bb:
	ep = m.G12
	if aF == ep {
		eq = m.G12
		er = *(*int32)(unsafe.Add(a, uint32(eq)+44))
		es = m.T0[er].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		X = es
		goto Z
	}
	et = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[329])))
	ev = m.Env.PyObject_Format(m, c, eu)
	a = m.M
	X = ev
	goto Z
bc:
	ew = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = ew
	Y = X
	goto Y
f:
	E = g
	F = b1
	G = k
	goto r
aY:
	aK = ca
	goto aZ
a0:
	eC = *(*int32)(unsafe.Add(a, uint32(n)+28))
	ce = eC
	goto a3
a1:
	cd = 20
	goto a2
aa:
	ct = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ct {
		goto f
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cu
	if cu != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto f
U:
	eF = m.G1
	eG = m.G35
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	m.Env.PyErr_SetString(m, eH, eF+51833)
	a = m.M
	goto aa
a6:
	eD = *(*int32)(unsafe.Add(a, uint32(C)+28))
	ci = eD
	goto a9
a7:
	ch = 20
	goto a8
ba:
	ck = 0
	eE = m.Env.PyUnicode_CopyCharacters(m, n, y, C, ck, D)
	a = m.M
	if eE < ck {
		goto aa
	}
	goto w
	goto w
}
func Fn10420(m *base.Module, l0 int32) int32 {
	a := m.M
	var cD, d, cE, aB, cF, cG, cH, aC, aD, O, Z, aE, aF, aG, aH, aI int32
	var aJ, aa, cI, cJ, cK, cL, ab, aK, ac, aL, cM, aM, ad, cN, aN, cO int32
	var aO, aP, aQ, aR, aS, aT, aU, ae, i, D, aV, aW, af, cP, cQ, x int32
	var P, s, cR, cS, aX, aY, cT, aZ, a0, ag, E, cU, cV, ah, Q, ai int32
	var aj, R, S, ak, T, al, am, cW, cX, a1, a2, U, cY, V, a3, a4 int32
	var cZ, a5, a6, c0, n, a7, c1, a8, c2, a9, c3, ba, c4, bb, c5, bc int32
	var c6, bd, c7, be, bf, bg, an, c8, c9, da, bh, db, bi, F, bj, bk int32
	var bl, bm, dc, dd, bn, de, df, dg, dh, ao, di, dj, dk, dl, ap, dm int32
	var dn, bo, do, dp, l, aq, dq, bp, bq, dr, ds, dt, du, dv, dw, dx int32
	var ar, y, br, bs, dy, dz, dA, bt, bu, W, dB, dC, z, bv, dD, dE int32
	var dF, bw, bx, by, dG, bz, dH, t, bA, dI, bB, A, dJ, dK, dL, bC int32
	var bD, bE, bF, bG, dM, j, dN, u, bH, dO, bI, B, dP, dQ, dR, bJ int32
	var bK, bL, bM, G, dS, dT, dU, dV, o, dW, dX, as, bN, bO, bP, dY int32
	var dZ, d0, bQ, bR, bS, H, d1, d2, d3, d4, v, d5, bT, d6, d7, d8 int32
	var bU, bV, bW, I, d9, ea, eb, ec, w, ed, bX, ee, ef, eg, bY, bZ int32
	var b0, eh, ei, J, ej, ek, C, b1, b2, b3, b4, el, em, en, b5, b6 int32
	var k, b7, at, b8, eo, ep, eq, b9, ca, er, es, et, au, K, eu, ev int32
	var ew, ex, p, ey, L, cb, ez, eA, eB, cc, cd, h, N, ce, eC, eD int32
	var eE, cf, eF, eG, eH, cg, eI, eJ, eK, ch, eL, eM, eN, ci, eO, eP int32
	var eQ, cj, ck, q, r, cl, cm, g, e, f, cn, co, X, cp, cq, cr int32
	var av, aw, cs, ct, eR, eS, eT, ax, ay, cu, cv, cw, cx, b, c, eU int32
	var cy, eV, eW, az, cz, Y, eX, cA, cB, eY, eZ, e0, e1, e2, e3, cC int32
	var aA int32
	_, _, _, _, _ = cM, dW, d5, ed, ey
	cD = m.G0
	d = cD - 256
	m.G0 = d
	cE = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[331])))
	if aB == 0 {
		goto B
	}
	if aB != l0 {
		goto C
	}
	aA = 0
i:
	m.G0 = d + 256
	return aA
B:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aC {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aC + 1
D:
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[331]))) = l0
	O = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[332]))) = O
	Z = 0
	if O != 0 {
		goto E
	}
	b = Z
	c = 1
a:
	eU = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[331])))
	if cy == 0 {
		goto F
	}
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[332])))
	if b^1|base.B2i32(eW == 0) != 0 {
		Y = cy
		goto G
	}
	az = m.G1
	Fn10432(m, az+19714, c, az+1820)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[331])))
	if cz == 0 {
		goto d
	}
	Y = cz
G:
	eX = m.G1
	*(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[331]))) = 0
	cA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cA {
		goto d
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cB
	if cB != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
d:
	e2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[331])))
	if e3 != 0 {
		goto H
	}
	cC = -1
I:
	aA = cC
	goto i
C:
	cF = m.G1
	cG = m.G6
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	m.Env.PyErr_SetString(m, cH, cF+93487)
	a = m.M
	aA = -1
	goto i
E:
	aE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aE {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aE + 1
J:
	aF = m.G1
	aG = m.Env.PyImport_AddModuleRef(m, aF+18938)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[333]))) = aG
	if aG == 0 {
		b = Z
		c = 1
		goto a
	}
	aH = m.G1
	aI = m.Env.PyImport_AddModuleRef(m, aH+60428)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[334]))) = aI
	if aI == 0 {
		b = Z
		c = 1
		goto a
	}
	aJ = 0
	aa = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[331])))
	cJ = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[333])))
	cK = m.Env.PyObject_SetAttrString(m, cI, aa+79331, cJ)
	a = m.M
	if !(aJ <= cK) {
		b = aJ
		c = 1
		goto a
	}
	cL = m.G7
	ab = *(*int32)(unsafe.Add(a, uint32(cL)))
	if ab&-65536 == 51314688 {
		goto K
	}
	aK = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(ab) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(ab)>>(uint(aK)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ac + 19719
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ac + 50919
	aL = d + 48
	cM = m.Env.PyOS_snprintf(m, aL, int32(200), ac+70480, d+aK)
	a = m.M
	aM = 1
	ad = 0
	cN = m.Env.PyErr_WarnEx(m, ad, aL, aM)
	a = m.M
	if cN < ad {
		b = ad
		c = aM
		goto a
	}
K:
	aN = 0
	cO = m.G1
	aO = m.Env.PyTuple_New(m, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[335]))) = aO
	if aO == 0 {
		b = aN
		c = 1
		goto a
	}
	aP = 0
	aQ = m.G1
	aR = m.Env.PyBytes_FromStringAndSize(m, aQ+99017, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[336]))) = aR
	if aR == 0 {
		b = aP
		c = 1
		goto a
	}
	aS = 0
	aT = m.G1
	aU = m.Env.PyUnicode_FromStringAndSize(m, aT+99017, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[337]))) = aU
	if aU == 0 {
		b = aS
		c = 1
		goto a
	}
	ae = 0
	i = m.Env.PyBytes_FromStringAndSize(m, ae, int32(3131))
	a = m.M
	if i == ae {
		b = ae
		c = 1
		goto a
	}
	D = i + 16
	aV = 0
	aW = aV
	af = aV
L:
	cP = m.G1
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(cP+566272+af))))
	x = aW
	P = cQ | 65280
	s = af + 1
M:
	if P&1 == 0 {
		goto N
	}
	cR = m.G1
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(cR+566272+s))))
	*(*uint8)(unsafe.Add(a, uint32(D+x))) = uint8(cS)
	aX = 1
	R = x + aX
	S = s + aX
O:
	if 3131 <= uint32(R) {
		goto P
	}
	if P&512 == 0 {
		aW = R
		af = S
		goto L
	}
	x = R
	P = int32(uint32(P) >> 1)
	s = S
	goto M
P:
	if S != 1969 {
		goto Q
	}
	ak = 0
	T = ak
	al = ak
	am = ak
R:
	cW = m.G1
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(cW+566000+T))))
	a1 = cX & 2047
	a2 = 0
	U = m.Env.PyUnicode_DecodeUTF8(m, D+al, a1, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = U
	if U == a2 {
		V = U
		goto j
	}
	if uint32(am) < 17 {
		V = U
		goto j
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(d)+48))
	V = cY
j:
	if V != 0 {
		goto S
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a3 {
		goto g
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a4
	if a4 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	b = 0
	c = 1
	goto a
N:
	aY = s + 2
	cT = m.G1
	aZ = cT + 566272 + s
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(aZ))))
	ag = a0 & 255
	E = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+1))))
	if a0 <= -1 {
		goto T
	}
	ah = aY
	Q = E
	ai = ag
k:
	aj = Q + 3
	if aj == 0 {
		goto U
	}
	base.MemoryCopy(m, D+x, D+(x-(ai+Q))+-3, aj)
U:
	R = aj + x
	S = ah
	goto O
T:
	if !(base.I32_extend8_s(E) < 0) {
		ah = aY
		Q = E & 31
		ai = E<<2&384 + ag
		goto k
	}
	cU = m.G1
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(cU+566272+s+2))))
	ah = s + 3
	Q = cV
	ai = E<<7&16256 + ag
	goto k
l:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b = cw
	c = cx
	goto a
Q:
	eR = m.G1
	eS = m.G6
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	m.Env.PyErr_SetString(m, eT, eR+69012)
	a = m.M
	ax = 1
	ay = 0
	cu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cu {
		b = ay
		c = ax
		goto a
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cv
	if cv != 0 {
		b = ay
		c = ax
		goto a
	}
	cw = ay
	cx = ax
	goto l
V:
	c0 = m.G1
	n = D + a5
	a7 = m.Env.PyBytes_FromStringAndSize(m, n, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[338]))) = a7
	if a7 == 0 {
		goto e
	}
	c1 = m.G1
	a8 = m.Env.PyBytes_FromStringAndSize(m, n+2, int32(22))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[339]))) = a8
	if a8 == 0 {
		goto e
	}
	c2 = m.G1
	a9 = m.Env.PyBytes_FromStringAndSize(m, n+24, int32(23))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[340]))) = a9
	if a9 == 0 {
		goto e
	}
	c3 = m.G1
	ba = m.Env.PyBytes_FromStringAndSize(m, n+47, int32(24))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[341]))) = ba
	if ba == 0 {
		goto e
	}
	c4 = m.G1
	bb = m.Env.PyBytes_FromStringAndSize(m, n+71, int32(48))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[342]))) = bb
	if bb == 0 {
		goto e
	}
	c5 = m.G1
	bc = m.Env.PyBytes_FromStringAndSize(m, n+119, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[343]))) = bc
	if bc == 0 {
		goto e
	}
	c6 = m.G1
	bd = m.Env.PyBytes_FromStringAndSize(m, n+123, int32(36))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[344]))) = bd
	if bd == 0 {
		goto e
	}
	c7 = m.G1
	be = m.Env.PyBytes_FromStringAndSize(m, n+159, int32(38))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[345]))) = be
	if be == 0 {
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bf {
		goto m
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bg
	if bg != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	an = 144
W:
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8+983476+an)))
	da = m.Env.PyObject_Hash(m, c9)
	a = m.M
	if da == -1 {
		goto g
	}
	bh = an + 4
	if bh != 436 {
		an = bh
		goto W
	}
	db = m.G10
	*(*int32)(unsafe.Add(a, uint32(d))) = db
	bi = 1
	F = m.Env.PyTuple_Pack(m, bi, d)
	a = m.M
	if F == 0 {
		goto X
	}
	bj = m.G1
	bk = Fn10421(m, 0, bj+849232, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[346]))) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bl {
		bn = bk
		goto Y
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bm
	if bm != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Z:
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[346])))
	bn = dd
Y:
	if bn != 0 {
		goto n
	}
X:
	de = m.Env.PyErr_Occurred(m)
	a = m.M
	if de == 0 {
		goto n
	}
	b = bi
	c = 1
	goto a
S:
	cZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(cZ+983476+T+144))) = V
	a5 = al + a1
	a6 = am + 1
	if a6 != 65 {
		T = T + 4
		al = a5
		am = a6
		goto R
	}
	goto V
e:
	av = 1
	aw = 0
	cs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cs {
		b = aw
		c = av
		goto a
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ct
	if ct == 0 {
		cw = aw
		cx = av
		goto l
	}
	b = aw
	c = av
	goto a
n:
	df = m.Env.PyErr_Occurred(m)
	a = m.M
	if df != 0 {
		goto c
	}
	dg = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[347])))
	if dh == 0 {
		goto aa
	}
	ao = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[331])))
	dj = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[348])))
	dk = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[349])))
	dl = m.Env.PyObject_SetAttr(m, di, dj, dk)
	a = m.M
	if dl < 0 {
		goto c
	}
aa:
	ap = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ap == 0 {
		goto c
	}
	dm = m.G1
	dn = m.Env.PyDict_GetItemString(m, ap, dm+19719)
	a = m.M
	if dn != 0 {
		goto ab
	}
	bo = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[331])))
	dp = m.Env.PyDict_SetItemString(m, ap, bo+19719, do)
	a = m.M
	if dp < 0 {
		goto c
	}
ab:
	l = m.G1
	aq = m.G23
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[350]))) = aq
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[351]))) = aq
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[352]))) = aq
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[353]))) = l + 983868
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[354]))) = l + 983844
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[355]))) = l + 983792
	dq = m.G5
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dq
	bp = 1
	bq = m.Env.PyTuple_FromArray(m, d+48, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[356]))) = bq
	if bq != 0 {
		goto ac
	}
	b = bp
	c = 1
	goto a
c:
	cr = 1
	b = cr
	c = cr
	goto a
ac:
	dr = Fn10422(m)
	a = m.M
	if dr < 0 {
		goto c
	}
	ds = Fn10423(m)
	a = m.M
	if ds < 0 {
		goto c
	}
	dt = Fn10424(m)
	a = m.M
	if dt < 0 {
		goto c
	}
	du = Fn10425(m)
	a = m.M
	if du < 0 {
		goto c
	}
	dv = Fn10426(m)
	a = m.M
	if dv < 0 {
		goto c
	}
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[357])))
	ar = 0
	y = Fn10427(m, dx, ar, ar)
	a = m.M
	if y == ar {
		goto c
	}
	br = 0
	bs = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[332])))
	dz = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[357])))
	dA = m.Env.PyDict_SetItem(m, dy, dz, y)
	a = m.M
	if br <= dA {
		goto ad
	}
	g = y
	e = 1
	f = br
b:
	cn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cn {
		goto o
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = co
	if co != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	X = 1
	if f == 0 {
		b = X
		c = e
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cp {
		b = X
		c = e
		goto a
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cq
	if cq != 0 {
		b = X
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = X
	c = e
	goto a
ad:
	bt = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bt {
		goto p
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bu
	if bu != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
p:
	W = 0
	dB = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[358])))
	z = Fn10427(m, dC, W, W)
	a = m.M
	if z == 0 {
		b = 1
		c = 2
		goto a
	}
	bv = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[332])))
	dE = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[358])))
	dF = m.Env.PyDict_SetItem(m, dD, dE, z)
	a = m.M
	if !(0 <= dF) {
		g = z
		e = 2
		f = W
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bw {
		goto q
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bx
	if bx != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	by = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dG
	bz = 1
	dH = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[360])))
	t = Fn10427(m, dH, d+48, bz)
	a = m.M
	if t == 0 {
		b = bz
		c = 3
		goto a
	}
	bA = 3
	dI = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[359])))
	A = Fn10428(m, t, bB)
	a = m.M
	if A == 0 {
		g = t
		e = bA
		f = W
		goto b
	}
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[332])))
	dL = m.Env.PyDict_SetItem(m, dK, bB, A)
	a = m.M
	if !(0 <= dL) {
		g = t
		e = bA
		f = A
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bC {
		goto r
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bD
	if bD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
r:
	bE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bE {
		goto s
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bF
	if bF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	bG = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dM
	j = 1
	dN = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[362])))
	u = Fn10427(m, dN, d+48, j)
	a = m.M
	if u == 0 {
		b = j
		c = 4
		goto a
	}
	bH = 4
	dO = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[361])))
	B = Fn10428(m, u, bI)
	a = m.M
	if B == 0 {
		g = u
		e = bH
		f = 0
		goto b
	}
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[332])))
	dR = m.Env.PyDict_SetItem(m, dQ, bI, B)
	a = m.M
	if dR < 0 {
		g = u
		e = bH
		f = B
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bJ {
		goto t
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bK
	if bK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	bL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bL {
		goto u
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bM
	if bM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	G = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[363])))
	dT = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[364])))
	dU = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[332])))
	dV = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[365])))
	o = Fn10429(m, G+849168, dS, 0, dT, dU, dV)
	a = m.M
	if o == 0 {
		b = j
		c = 8
		goto a
	}
	dW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, o)
	a = m.M
	dX = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(o)+64)) = as
	bN = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bN {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bN + 1
ae:
	bO = 0
	bP = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[332])))
	dZ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[363])))
	d0 = m.Env.PyDict_SetItem(m, dY, dZ, o)
	a = m.M
	if !(bO <= d0) {
		g = o
		e = 8
		f = bO
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bQ {
		goto v
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bR
	if bR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	bS = 0
	H = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[366])))
	d2 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[364])))
	d3 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[332])))
	d4 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[367])))
	v = Fn10429(m, H+849184, d1, bS, d2, d3, d4)
	a = m.M
	if v == 0 {
		b = j
		c = 91
		goto a
	}
	d5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	bT = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[332])))
	d7 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[366])))
	d8 = m.Env.PyDict_SetItem(m, d6, d7, v)
	a = m.M
	if !(0 <= d8) {
		g = v
		e = 91
		f = bS
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bU {
		goto w
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bV
	if bV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
w:
	bW = 0
	I = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[368])))
	ea = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[364])))
	eb = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[332])))
	ec = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[369])))
	w = Fn10429(m, I+849200, d9, bW, ea, eb, ec)
	a = m.M
	if w == 0 {
		b = j
		c = 110
		goto a
	}
	ed = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	bX = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[332])))
	ef = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[368])))
	eg = m.Env.PyDict_SetItem(m, ee, ef, w)
	a = m.M
	if !(0 <= eg) {
		g = w
		e = 110
		f = bW
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bY {
		goto x
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bZ
	if bZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	b0 = 118
	eh = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[361])))
	J = Fn10430(m, ei)
	a = m.M
	if J == 0 {
		b = j
		c = b0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ek
	C = Fn10431(m, J, d+52, -2147483647)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b1 {
		goto y
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b2
	if b2 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
y:
	if C == 0 {
		b = j
		c = b0
		goto a
	}
	b3 = 0
	b4 = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[332])))
	em = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[370])))
	en = m.Env.PyDict_SetItem(m, el, em, C)
	a = m.M
	if !(b3 <= en) {
		g = C
		e = 118
		f = b3
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b5 {
		goto z
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b6
	if b6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
z:
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		b = j
		c = 122
		goto a
	}
	b7 = 0
	at = 122
	b8 = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[371])))
	ep = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[372])))
	eq = m.Env.PyDict_SetItem(m, k, eo, ep)
	a = m.M
	if eq < b7 {
		g = k
		e = at
		f = b7
		goto b
	}
	b9 = 0
	ca = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[373])))
	es = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[374])))
	et = m.Env.PyDict_SetItem(m, k, er, es)
	a = m.M
	if et < b9 {
		g = k
		e = at
		f = b9
		goto b
	}
	au = 0
	K = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[375])))
	ev = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[364])))
	ew = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[332])))
	ex = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[376])))
	p = Fn10429(m, K+849216, eu, au, ev, ew, ex)
	a = m.M
	if p == au {
		g = k
		e = at
		f = au
		goto b
	}
	ey = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+76)) = k
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < L {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = L + 1
	if L == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	cb = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[332])))
	eA = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[375])))
	eB = m.Env.PyDict_SetItem(m, ez, eA, p)
	a = m.M
	if 0 <= eB {
		goto af
	}
	q = 122
	r = p
f:
	cl = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cl {
		b = j
		c = q
		goto a
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cm
	if cm != 0 {
		b = j
		c = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	b = j
	c = q
	goto a
af:
	cc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cc {
		goto A
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cd
	if cd != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
A:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		goto c
	}
	N = 1
	ce = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[377])))
	eD = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[378])))
	eE = m.Env.PyDict_SetItem(m, h, eC, eD)
	a = m.M
	if eE < 0 {
		q = N
		r = h
		goto f
	}
	cf = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[379])))
	eG = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[380])))
	eH = m.Env.PyDict_SetItem(m, h, eF, eG)
	a = m.M
	if eH < 0 {
		q = N
		r = h
		goto f
	}
	cg = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[381])))
	eJ = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[382])))
	eK = m.Env.PyDict_SetItem(m, h, eI, eJ)
	a = m.M
	if eK < 0 {
		q = N
		r = h
		goto f
	}
	ch = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[383])))
	eM = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[384])))
	eN = m.Env.PyDict_SetItem(m, h, eL, eM)
	a = m.M
	if eN < 0 {
		q = N
		r = h
		goto f
	}
	ci = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[332])))
	eP = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[385])))
	eQ = m.Env.PyDict_SetItem(m, eO, eP, h)
	a = m.M
	if eQ < 0 {
		q = N
		r = h
		goto f
	}
	cj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cj {
		goto d
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ck
	if ck != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto d
F:
	eY = m.Env.PyErr_Occurred(m)
	a = m.M
	if eY != 0 {
		goto d
	}
	eZ = m.G1
	e0 = m.G3
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	m.Env.PyErr_SetString(m, e1, eZ+19714)
	a = m.M
	goto d
H:
	cC = 0
	goto I
}
func Fn10815(m *base.Module, l0 int32) int32 {
	a := m.M
	var cK, e, cL, aM, cM, cN, cO, aN, aO, T, ai, aP, aQ, aR, aS, aT int32
	var aU, aj, cP, cQ, cR, cS, ak, aV, al, aW, cT, aX, am, cU, aY, cV int32
	var aZ, a0, a1, a2, an, a3, a4, ao, U, ap, aq, a5, cW, a6, a7, V int32
	var cX, W, cY, a8, f, g, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8 int32
	var c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do int32
	var dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE int32
	var dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, ar, dQ, dR, dS, dT int32
	var as, dU, dV, a9, dW, dX, C, dY, dZ, D, ba, d0, d1, d2, bb, bc int32
	var E, d3, d4, F, bd, d5, d6, d7, be, bf, at, d8, j, d9, ea, t int32
	var bg, eb, bh, G, ec, ed, ee, bi, bj, bk, bl, u, ef, eg, n, eh int32
	var bm, ei, bn, ej, ek, k, bo, bp, el, em, o, en, bq, eo, br, ep int32
	var eq, v, bs, bt, er, es, L, H, bu, bv, bw, bx, by, bz, bA, bB int32
	var et, eu, ev, bC, bD, I, bE, bF, ew, ex, ey, bG, bH, X, bI, bJ int32
	var N, bK, bL, bM, bN, bO, bP, p, w, q, bQ, bR, Y, bS, bT, bU int32
	var c, b, ez, eA, eB, eC, eD, O, P, eE, Z, bV, eF, aa, au, Q int32
	var av, aw, ax, eG, eH, eI, eJ, eK, bW, bX, ay, bY, eL, ab, bZ, l int32
	var az, x, b0, i, b1, b2, aA, b3, b4, b5, b6, b7, b8, eM, eN, b9 int32
	var ca, cb, J, d, K, ac, cc, cd, ce, cf, cg, ch, eO, y, ad, ci int32
	var cj, eP, r, ck, eQ, ae, aB, R, aC, aD, aE, eR, cl, cm, S, aF int32
	var eS, aG, cn, co, cp, z, eT, eU, cq, aH, aI, eV, s, af, aJ, ag int32
	var cr, cs, aK, A, ct, cu, cv, cw, cx, eW, eX, cy, eY, cz, cA, h int32
	var eZ, e0, cB, B, e1, cC, cD, cE, cF, cG, e2, ah, e3, cH, cI, e4 int32
	var e5, cJ, aL int32
	var e6, e7, e8, e9, fa int64
	_, _, _ = cT, eN, e1
	cK = m.G0
	e = cK - 240
	m.G0 = e
	cL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[386])))
	if aM == 0 {
		goto L
	}
	if aM != l0 {
		goto M
	}
	aL = 0
m:
	m.G0 = e + 240
	return aL
L:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aN {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aN + 1
N:
	aO = m.G1
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[386]))) = l0
	T = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[387]))) = T
	ai = 0
	if T != 0 {
		goto O
	}
	c = ai
	b = 1
a:
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[386])))
	if eA == 0 {
		goto P
	}
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[387])))
	if c^1|base.B2i32(eC == 0) != 0 {
		goto c
	}
	eD = m.G1
	O = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[388])))
	if P == 0 {
		goto g
	}
	eE = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[389])))
	if Z < 1 {
		goto n
	}
	bV = Z + -1
	eF = *(*int32)(unsafe.Add(a, uint32(P+bV<<3)+4))
	if eF < b {
		goto g
	}
	if Z == 1 {
		goto n
	}
	aa = 0
	au = bV
Q:
	Q = int32(uint32(au-aa)>>1) + aa
	av = *(*int32)(unsafe.Add(a, uint32(P+Q<<3)+4))
	if b < av {
		aw = aa
		ax = Q
		goto R
	}
	if b <= av {
		ay = Q
		goto S
	}
	aw = Q + 1
	ax = au
R:
	if aw < ax {
		aa = aw
		au = ax
		goto Q
	}
	bW = Q
	bX = av
T:
	ay = bW + base.B2i32(bX < b)
S:
	if Z <= ay {
		goto g
	}
	bY = P + ay<<3
	eL = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	if eL != b {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bZ {
		h = ab
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bZ + 1
	h = ab
b:
	eZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[387])))
	cB = 0
	B = m.Env.PyFrame_New(m, O, h, e0, cB)
	a = m.M
	if B == cB {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = b
	e1 = m.Env.PyTraceBack_Here(m, B)
	a = m.M
U:
	cC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cC {
		goto o
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cD
	if cD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	if B == 0 {
		goto c
	}
	cE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cE {
		goto c
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cF
	if cF != 0 {
		goto c
	}
	cG = B
V:
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
c:
	e2 = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[386])))
	if ah == 0 {
		goto d
	}
	e3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[386]))) = 0
	cH = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cH {
		goto d
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cI
	if cI != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
d:
	e4 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[386])))
	if e5 != 0 {
		goto W
	}
	cJ = -1
X:
	aL = cJ
	goto m
M:
	cM = m.G1
	cN = m.G6
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	m.Env.PyErr_SetString(m, cO, cM+96323)
	a = m.M
	aL = -1
	goto m
O:
	aP = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aP {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aP + 1
Y:
	aQ = m.G1
	aR = m.Env.PyImport_AddModuleRef(m, aQ+18938)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[390]))) = aR
	if aR == 0 {
		c = ai
		b = 1
		goto a
	}
	aS = m.G1
	aT = m.Env.PyImport_AddModuleRef(m, aS+60428)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[391]))) = aT
	if aT == 0 {
		c = ai
		b = 1
		goto a
	}
	aU = 0
	aj = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[386])))
	cQ = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[390])))
	cR = m.Env.PyObject_SetAttrString(m, cP, aj+79331, cQ)
	a = m.M
	if !(aU <= cR) {
		c = aU
		b = 1
		goto a
	}
	cS = m.G7
	ak = *(*int32)(unsafe.Add(a, uint32(cS)))
	if ak&-65536 == 51314688 {
		goto Z
	}
	aV = 16
	*(*int32)(unsafe.Add(a, uint32(e+aV))) = int32(uint32(ak) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+20))) = int32(uint32(ak)>>(uint(aV)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e))) = 64424509443
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = al + 51942
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = al + 50919
	aW = e + 32
	cT = m.Env.PyOS_snprintf(m, aW, int32(200), al+70480, e)
	a = m.M
	aX = 1
	am = 0
	cU = m.Env.PyErr_WarnEx(m, am, aW, aX)
	a = m.M
	if cU < am {
		c = am
		b = aX
		goto a
	}
Z:
	aY = 0
	cV = m.G1
	aZ = m.Env.PyTuple_New(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[392]))) = aZ
	if aZ == 0 {
		c = aY
		b = 1
		goto a
	}
	a0 = 0
	a1 = m.G1
	a2 = m.Env.PyBytes_FromStringAndSize(m, a1+99017, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[393]))) = a2
	if a2 == 0 {
		c = a0
		b = 1
		goto a
	}
	an = 0
	a3 = m.G1
	a4 = m.Env.PyUnicode_FromStringAndSize(m, a3+99017, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[394]))) = a4
	if a4 == an {
		c = an
		b = 1
		goto a
	}
	ao = 0
	U = ao
	ap = ao
	aq = ao
aa:
	a5 = m.G1
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(a5+577184+U))))
	a6 = cW & 31
	a7 = 0
	V = m.Env.PyUnicode_DecodeUTF8(m, a5+577264+ap, a6, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = V
	if V == a7 {
		W = V
		goto p
	}
	if uint32(aq) < 3 {
		W = V
		goto p
	}
	m.Env.PyUnicode_InternInPlace(m, e+32)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(e)+32))
	W = cX
p:
	if W == 0 {
		goto ab
	}
	cY = m.G1
	*(*int32)(unsafe.Add(a, uint32(cY+985764+U+24))) = W
	a8 = aq + 1
	if a8 != 17 {
		U = U + 4
		ap = ap + a6
		aq = a8
		goto aa
	}
	f = 1
	g = 0
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[395])))
	c1 = m.Env.PyObject_Hash(m, c0)
	a = m.M
	if c1 == -1 {
		c = g
		b = f
		goto a
	}
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[396])))
	c4 = m.Env.PyObject_Hash(m, c3)
	a = m.M
	if c4 == -1 {
		c = g
		b = f
		goto a
	}
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[397])))
	c7 = m.Env.PyObject_Hash(m, c6)
	a = m.M
	if c7 == -1 {
		c = g
		b = f
		goto a
	}
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[398])))
	da = m.Env.PyObject_Hash(m, c9)
	a = m.M
	if da == -1 {
		c = g
		b = f
		goto a
	}
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[399])))
	dd = m.Env.PyObject_Hash(m, dc)
	a = m.M
	if dd == -1 {
		c = g
		b = f
		goto a
	}
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[400])))
	dg = m.Env.PyObject_Hash(m, df)
	a = m.M
	if dg == -1 {
		c = g
		b = f
		goto a
	}
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[401])))
	dj = m.Env.PyObject_Hash(m, di)
	a = m.M
	if dj == -1 {
		c = g
		b = f
		goto a
	}
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[402])))
	dm = m.Env.PyObject_Hash(m, dl)
	a = m.M
	if dm == -1 {
		c = g
		b = f
		goto a
	}
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[403])))
	dp = m.Env.PyObject_Hash(m, do)
	a = m.M
	if dp == -1 {
		c = g
		b = f
		goto a
	}
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[404])))
	ds = m.Env.PyObject_Hash(m, dr)
	a = m.M
	if ds == -1 {
		c = g
		b = f
		goto a
	}
	dt = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[405])))
	dv = m.Env.PyObject_Hash(m, du)
	a = m.M
	if dv == -1 {
		c = g
		b = f
		goto a
	}
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[406])))
	dy = m.Env.PyObject_Hash(m, dx)
	a = m.M
	if dy == -1 {
		c = g
		b = f
		goto a
	}
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[407])))
	dB = m.Env.PyObject_Hash(m, dA)
	a = m.M
	if dB == -1 {
		c = g
		b = f
		goto a
	}
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[408])))
	dE = m.Env.PyObject_Hash(m, dD)
	a = m.M
	if dE == -1 {
		c = g
		b = f
		goto a
	}
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[409])))
	dH = m.Env.PyObject_Hash(m, dG)
	a = m.M
	if dH == -1 {
		c = g
		b = f
		goto a
	}
	dI = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[410])))
	dK = m.Env.PyObject_Hash(m, dJ)
	a = m.M
	if dK == -1 {
		c = g
		b = f
		goto a
	}
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[411])))
	dN = m.Env.PyObject_Hash(m, dM)
	a = m.M
	if dN == -1 {
		c = g
		b = f
		goto a
	}
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[412])))
	if dP == 0 {
		goto ac
	}
	ar = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[386])))
	dR = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[401])))
	dS = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[399])))
	dT = m.Env.PyObject_SetAttr(m, dQ, dR, dS)
	a = m.M
	if dT < 0 {
		goto e
	}
ac:
	as = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if as == 0 {
		goto e
	}
	dU = m.G1
	dV = m.Env.PyDict_GetItemString(m, as, dU+51942)
	a = m.M
	if dV != 0 {
		goto ad
	}
	a9 = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[386])))
	dX = m.Env.PyDict_SetItemString(m, as, a9+51942, dW)
	a = m.M
	if dX < 0 {
		goto e
	}
ad:
	C = 0
	dY = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[407])))
	D = Fn10816(m, dZ, C, C, C, C)
	a = m.M
	if D == C {
		goto e
	}
	ba = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[387])))
	d1 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[407])))
	d2 = m.Env.PyDict_SetItem(m, d0, d1, D)
	a = m.M
	if d2 < 0 {
		bO = D
		bP = C
		goto q
	}
	bb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bb {
		goto r
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bc
	if bc != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
r:
	E = 0
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[411])))
	F = Fn10816(m, d4, E, E, E, E)
	a = m.M
	if F != 0 {
		goto ae
	}
	c = 1
	b = 2
	goto a
e:
	bU = 1
	c = bU
	b = bU
	goto a
f:
	bQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bQ {
		goto s
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bR
	if bR != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	Y = 1
	if q == 0 {
		c = Y
		b = p
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bS {
		c = Y
		b = p
		goto a
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bT
	if bT != 0 {
		c = Y
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	c = Y
	b = p
	goto a
q:
	p = 1
	w = bO
	q = bP
	goto f
ab:
	c = 0
	b = 1
	goto a
ae:
	bd = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[387])))
	d6 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[411])))
	d7 = m.Env.PyDict_SetItem(m, d5, d6, F)
	a = m.M
	if !(0 <= d7) {
		p = 2
		w = F
		q = E
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < be {
		goto t
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bf
	if bf != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
t:
	at = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = d8
	j = 1
	d9 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[404])))
	ea = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[397])))
	t = Fn10816(m, d9, e+32, j, ea, j)
	a = m.M
	if t == 0 {
		c = j
		b = 4
		goto a
	}
	bg = 4
	eb = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[398])))
	G = Fn10817(m, t, bh)
	a = m.M
	if G == 0 {
		p = bg
		w = t
		q = E
		goto f
	}
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[387])))
	ee = m.Env.PyDict_SetItem(m, ed, bh, G)
	a = m.M
	if !(0 <= ee) {
		p = bg
		w = t
		q = G
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bi {
		goto u
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bj
	if bj != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
u:
	bk = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bk {
		goto v
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bl
	if bl != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
v:
	u = 6
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[407])))
	n = Fn10818(m, eg)
	a = m.M
	if n == 0 {
		c = j
		b = u
		goto a
	}
	eh = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[409])))
	ei = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(ei)+72))
	if bn == 0 {
		goto af
	}
	ej = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, n, bm)
	a = m.M
	k = ej
ag:
	if k == 0 {
		X = n
		goto w
	}
	bo = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bo {
		goto x
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bp
	if bp != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	el = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[411])))
	o = Fn10818(m, em)
	a = m.M
	if o == 0 {
		goto y
	}
	en = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[405])))
	eo = *(*int32)(unsafe.Add(a, uint32(o)+4))
	br = *(*int32)(unsafe.Add(a, uint32(eo)+72))
	if br == 0 {
		goto ah
	}
	ep = m.T0[br].(func(*base.Module, int32, int32) int32)(m, o, bq)
	a = m.M
	v = ep
ai:
	if v == 0 {
		X = o
		goto w
	}
	bs = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bs {
		goto z
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bt
	if bt != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	er = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[398])))
	L = Fn10818(m, es)
	a = m.M
	if L == 0 {
		N = v
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = v
	H = Fn10819(m, k, e+36)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bu {
		goto B
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bv
	if bv != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
B:
	bw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bw {
		goto C
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bx
	if bx != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
C:
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < by {
		goto D
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bz
	if bz != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	if H == 0 {
		c = j
		b = u
		goto a
	}
	bA = 0
	bB = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[387])))
	eu = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[408])))
	ev = m.Env.PyDict_SetItem(m, et, eu, H)
	a = m.M
	if bA <= ev {
		goto aj
	}
	p = 6
	w = H
	q = bA
	goto f
af:
	ek = m.Env.PyObject_GetAttr(m, n, bm)
	a = m.M
	k = ek
	goto ag
A:
	bK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bK {
		goto E
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bL
	if bL != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	if N == 0 {
		c = j
		b = u
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bM {
		c = j
		b = u
		goto a
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bN
	if bN != 0 {
		c = j
		b = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	c = j
	b = u
	goto a
y:
	N = 0
	goto A
w:
	bI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bI {
		goto F
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bJ
	if bJ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
F:
	if k == 0 {
		c = j
		b = u
		goto a
	}
	goto y
ah:
	eq = m.Env.PyObject_GetAttr(m, o, bq)
	a = m.M
	v = eq
	goto ai
aj:
	bC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bC {
		goto G
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bD
	if bD != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
G:
	I = m.Env.PyDict_New(m)
	a = m.M
	if I == 0 {
		goto e
	}
	bE = 0
	bF = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[387])))
	ex = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[403])))
	ey = m.Env.PyDict_SetItem(m, ew, ex, I)
	a = m.M
	if ey < bE {
		bO = I
		bP = bE
		goto q
	}
	bG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bG {
		goto d
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bH
	if bH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto d
g:
	l = *(*int32)(unsafe.Add(a, uint32(O)+88))
	az = 0
	*(*int32)(unsafe.Add(a, uint32(O)+88)) = az
	if l == az {
		goto ak
	}
	x = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = b0 + 1
al:
	i = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if i == 0 {
		goto H
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b1 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = b1 + 1
H:
	b2 = m.G1
	aA = m.Env.PyCode_NewEmpty(m, b2+2824, b2+51937, b)
	a = m.M
	if aA != 0 {
		goto am
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b3 {
		goto I
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b4
	if b4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
I:
	b5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b5 {
		goto J
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b6
	if b6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	if i == 0 {
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b7 {
		goto c
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b8
	if b8 == 0 {
		cG = i
		goto V
	}
	goto c
n:
	eK = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bW = 0
	bX = eK
	goto T
P:
	eG = m.Env.PyErr_Occurred(m)
	a = m.M
	if eG != 0 {
		goto d
	}
	eH = m.G1
	eI = m.G3
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	m.Env.PyErr_SetString(m, eJ, eH+51937)
	a = m.M
	goto d
h:
	ac = *(*int32)(unsafe.Add(a, uint32(O)+88))
	*(*int32)(unsafe.Add(a, uint32(O)+88)) = l
	if ac == 0 {
		goto i
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cc {
		goto i
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cd
	if cd != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
i:
	if K == 0 {
		goto j
	}
	ce = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ce {
		goto j
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cf
	if cf != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	if J == 0 {
		goto k
	}
	cg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cg {
		goto k
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ch
	if ch != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	eO = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[388])))
	if y != 0 {
		goto an
	}
	ad = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if ad == 0 {
		h = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(ad))) = d
	ci = m.G1
	*(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[388]))) = ad
	*(*int64)(unsafe.Add(a, uint32(ci)+uint32(_consts[389]))) = 274877906945
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cj {
		h = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cj + 1
	h = d
	goto b
ak:
	b9 = 0
	ca = m.G1
	cb = m.Env.PyCode_NewEmpty(m, ca+2824, ca+51937, b)
	a = m.M
	if cb == b9 {
		goto c
	}
	J = b9
	d = cb
	K = az
	goto h
am:
	eM = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if eM == i {
		J = i
		d = aA
		K = x
		goto h
	}
	eN = m.Env.PyException_SetTraceback(m, l, i)
	a = m.M
	J = i
	d = aA
	K = x
	goto h
an:
	eP = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[389])))
	if r < 1 {
		goto K
	}
	ck = r + -1
	eQ = *(*int32)(unsafe.Add(a, uint32(y+ck<<3)+4))
	if eQ < b {
		z = r
		goto l
	}
	if r == 1 {
		goto K
	}
	ae = 0
	aB = ck
ao:
	R = int32(uint32(aB-ae)>>1) + ae
	aC = *(*int32)(unsafe.Add(a, uint32(y+R<<3)+4))
	if b < aC {
		aD = ae
		aE = R
		goto ap
	}
	if b <= aC {
		S = R
		goto aq
	}
	aD = R + 1
	aE = aB
ap:
	if aD < aE {
		ae = aD
		aB = aE
		goto ao
	}
	cl = R
	cm = aC
ar:
	S = cl + base.B2i32(cm < b)
aq:
	if r <= S {
		z = S
		goto l
	}
	aF = y + S<<3
	eS = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if eS != b {
		z = S
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = d
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cn {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cn + 1
as:
	co = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < co {
		h = d
		goto b
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cp
	if cp != 0 {
		h = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	h = d
	goto b
l:
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[413])))
	if r != eU {
		s = r
		af = y
		goto at
	}
	cq = r + 64
	aH = m.Env.PyMem_Realloc(m, y, cq<<3)
	a = m.M
	if aH == 0 {
		h = d
		goto b
	}
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[413]))) = cq
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[388]))) = aH
	eV = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[389])))
	s = eV
	af = aH
at:
	if s <= z {
		cy = s
		goto au
	}
	aJ = (s - z) & 3
	if aJ == 0 {
		aK = s
		goto av
	}
	ag = s<<3 + af + -8
	cr = aJ
aw:
	e6 = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(ag+8))) = e6
	cs = cr + -1
	if cs != 0 {
		ag = ag + -8
		cr = cs
		goto aw
	}
	aK = s - aJ
av:
	if 4294967292 < uint32(z-s) {
		goto ax
	}
	A = aK<<3 + af + -32
	ct = aK
ay:
	cu = A + 24
	e7 = *(*int64)(unsafe.Add(a, uint32(cu)))
	*(*int64)(unsafe.Add(a, uint32(A+32))) = e7
	cv = A + 16
	e8 = *(*int64)(unsafe.Add(a, uint32(cv)))
	cw = A + 8
	e9 = *(*int64)(unsafe.Add(a, uint32(cw)))
	*(*int64)(unsafe.Add(a, uint32(cv))) = e9
	*(*int64)(unsafe.Add(a, uint32(cu))) = e8
	fa = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(cw))) = fa
	cx = ct + -4
	if z < cx {
		A = A + -32
		ct = cx
		goto ay
	}
ax:
	eW = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[389])))
	cy = eX
au:
	eY = m.G1
	*(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[389]))) = cy + 1
	cz = af + z<<3
	*(*int32)(unsafe.Add(a, uint32(cz))) = d
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = b
	cA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cA {
		h = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cA + 1
	h = d
	goto b
K:
	eR = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cl = 0
	cm = eR
	goto ar
W:
	cJ = 0
	goto X
}
func Fn11230(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cu, b, aG, cv, P, aH, aa, aI, ab, aJ, cw, cx, ac, aK, ad, aL int32
	var Q, cy, cz, cA, cB, cC, aM, ae, af, aN, cD, aO, aP, ag, p, q int32
	var cE, cF, cG, cH, aQ, cI, c, cJ, cK, cL, aR, aS, aT, cM, cN, R int32
	var cO, cP, w, ah, aU, aV, aW, aX, cQ, cR, j, aY, aZ, a0, cS, cT int32
	var cU, cV, a1, a2, a3, a4, a5, a6, cW, cX, k, a7, a8, cY, cZ, c0 int32
	var c1, a9, ba, bb, bc, bd, c2, ai, be, c3, c4, l, c5, bf, c6, c7 int32
	var c8, c9, r, aj, da, db, x, bg, bh, ak, bi, bj, bk, bl, dc, al int32
	var bm, dd, de, n, df, bn, dg, dh, di, dj, s, am, dk, dl, y, bo int32
	var bp, an, bq, br, bs, dm, bt, dn, do, dp, dq, z, ao, bu, bv, dr int32
	var bw, ds, dt, du, dv, dw, bx, dx, by, dy, A, dz, bz, bA, d, dA int32
	var bB, ap, dB, dC, dD, dE, B, aq, bC, bD, dF, bE, dG, dH, dI, dJ int32
	var dK, bF, dL, bG, dM, C, dN, bH, D, bI, bJ, dO, ar, bK, dP, dQ int32
	var o, dR, bL, dS, dT, dU, dV, t, as, dW, dX, E, bM, bN, at, bO int32
	var bP, bQ, au, av, aw, bR, dY, bS, dZ, d0, ax, d1, d2, bT, d3, bU int32
	var d4, d5, d6, d7, e, d8, d9, u, ea, F, ay, bV, az, bW, bX, bY int32
	var bZ, G, b0, aA, aB, aC, eb, ec, aD, b1, ed, b2, ee, ef, H, b3 int32
	var S, b4, I, eg, eh, J, ei, ej, K, b5, b6, aE, b7, b8, v, b9 int32
	var ek, ca, cb, aF, T, cc, f, g, cd, L, ce, cf, U, cg, ch, ci int32
	var cj, i, ck, h, V, cl, cm, W, cn, co, N, X, el, em, en, Y int32
	var cp, cq, Z, cr, cs, ct, O int32
	var eo int64
	_, _ = cA, en
	cu = m.G0
	b = cu - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aG = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cv
	eo = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[415])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eo
	if l3 == 0 {
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto f
	}
	if P == 0 {
		goto s
	}
	aH = l1 + l2<<2
	switch l2 {
	case 0:
		goto S
	case 1:
		goto t
	case 2:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 11540
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 26280
	cy = m.G26
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, Q+98397, b)
	a = m.M
g:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Z == 0 {
		goto p
	}
	cr = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cr {
		goto p
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cs
	if cs != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
p:
	ct = m.G1
	Fn10864(m, ct+11522, 1205, ct+1359)
	a = m.M
	O = 0
h:
	m.G0 = b + 80
	return O
f:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Y == 0 {
		goto g
	}
	cp = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cp {
		goto g
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cq
	if cq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 11540
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X + 26280
	el = m.G26
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_Format(m, em, X+98397, b+32)
	a = m.M
	goto f
V:
	N = p + 2
	goto d
W:
	N = p + 3
	goto d
i:
	cI = m.G33
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cI == c {
		goto u
	}
	cJ = m.G34
	if c == cJ {
		goto u
	}
	cK = m.G5
	if c != cK {
		goto X
	}
u:
	cL = m.G33
	aS = base.B2i32(c == cL)
Y:
	if aS != 0 {
		goto Z
	}
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aT
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cN
	R = 1220
	cO = m.G39
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	w = Fn10857(m, cP, b+68, -2147483647)
	a = m.M
	if w == aT {
		i = R
		goto b
	}
	ah = 0
	Fn10898(m, w, ah, ah, ah)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aU {
		i = R
		goto b
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aV
	if aV != 0 {
		i = R
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	i = R
b:
	ck = m.G1
	Fn10864(m, ck+11522, i, ck+1359)
	a = m.M
	h = 0
c:
	V = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if V == 0 {
		goto q
	}
	cl = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cl {
		goto q
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cm
	if cm != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
q:
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if W == 0 {
		O = h
		goto h
	}
	cn = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cn {
		O = h
		goto h
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = co
	if co != 0 {
		O = h
		goto h
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	O = h
	goto h
v:
	aM = (2 - l2) & 3
	if aM == 0 {
		ag = l2
		goto aa
	}
	ae = l2
	af = b + 56 + l2<<2
	aN = aM
ab:
	cD = *(*int32)(unsafe.Add(a, uint32(af)))
	if cD == 0 {
		N = ae
		goto d
	}
	aO = ae + 1
	aP = aN + -1
	if aP != 0 {
		ae = aO
		af = af + 4
		aN = aP
		goto ab
	}
	ag = aO
aa:
	if uint32(l2+1) < 3 {
		goto i
	}
	p = ag
	q = b + 56 + ag<<2
ac:
	cE = *(*int32)(unsafe.Add(a, uint32(q)))
	if cE == 0 {
		N = p
		goto d
	}
	cF = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if cF != 0 {
		goto ad
	}
	N = p + 1
	goto d
S:
	cB = m.G1
	cC = Fn11049(m, l3, aH, b+64, b+56, l2, P, cB+11540)
	a = m.M
	if cC < 0 {
		goto f
	}
	goto v
s:
	if l2 != 2 {
		goto U
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aK {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aK + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aL {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aL + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	goto i
t:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aJ {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aJ + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	cw = m.G1
	cx = Fn11049(m, l3, aH, b+64, b+56, l2, P, cw+11540)
	a = m.M
	if cx < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto v
T:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aI {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aI + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	goto t
ad:
	cG = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if cG == 0 {
		goto V
	}
	cH = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if cH == 0 {
		goto W
	}
	aQ = p + 4
	if aQ != 2 {
		p = aQ
		q = q + 16
		goto ac
	}
	goto i
X:
	aR = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aR {
		aS = aR
		goto Y
	}
	i = 1219
	goto b
Z:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aW + 1
ai:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[417])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	j = m.Env.PyObject_VectorcallMethod(m, cR, b+64, int32(-2147483647), aX)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto w
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	a0 = 1222
	if j == 0 {
		i = a0
		goto b
	}
	cS = m.G33
	if j == cS {
		goto x
	}
	cT = m.G34
	if j == cT {
		goto x
	}
	cU = m.G5
	if j != cU {
		goto aj
	}
x:
	cV = m.G33
	a2 = base.B2i32(j == cV)
ak:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a3 {
		goto y
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a4
	if a4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	if a2 == 0 {
		goto al
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a5 + 1
am:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a6
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	k = m.Env.PyObject_VectorcallMethod(m, cX, b+64, int32(-2147483647), a6)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto z
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	if k == 0 {
		i = a0
		goto b
	}
	cY = m.G33
	if k == cY {
		goto A
	}
	cZ = m.G34
	if k == cZ {
		goto A
	}
	c0 = m.G5
	if k != c0 {
		goto an
	}
A:
	c1 = m.G33
	bb = base.B2i32(k == c1)
ao:
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bc {
		goto B
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bd
	if bd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	if bb != 0 {
		goto ap
	}
al:
	c2 = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[419])))
	be = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < be {
		l = ai
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = be + 1
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[419])))
	l = c4
aq:
	c5 = m.G5
	if l == c5 {
		goto ar
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(bf)+84))
	c7 = m.G15
	if bf == c7 {
		goto C
	}
	if c6&268435456 == 0 {
		goto C
	}
ar:
	c8 = m.Env.PyNumber_Remainder(m, l, c)
	a = m.M
	r = c8
as:
	aj = 1224
	if r == 0 {
		f = l
		g = aj
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	da = m.G39
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	x = Fn10857(m, db, b+68, -2147483647)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bg {
		goto D
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bh
	if bh != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
D:
	if x == 0 {
		f = l
		g = aj
		goto a
	}
	ak = 0
	Fn10898(m, x, ak, ak, ak)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bi {
		f = l
		g = aj
		goto a
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bj
	bk = 1224
	if bj != 0 {
		f = l
		g = bk
		goto a
	}
	au = l
	av = bk
	aw = x
E:
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	f = au
	g = av
a:
	cd = m.G1
	Fn10864(m, cd+11522, g, cd+1359)
	a = m.M
	L = 0
	if f == L {
		h = L
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ce {
		h = L
		goto c
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cf
	if cf != 0 {
		h = L
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = L
	goto c
F:
	ch = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ch {
		goto G
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ci
	if ci != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
G:
	cj = m.G1
	Fn10864(m, cj+11522, cg, cj+1359)
	a = m.M
	h = 0
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bR = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[420])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dY
	bS = b + 68
	dZ = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[421])))
	d0 = m.G11
	ax = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	if dZ != ax {
		goto at
	}
	bT = 24
au:
	d3 = m.G11
	bU = *(*int32)(unsafe.Add(a, uint32(d3+bT)))
	if bU == 0 {
		goto H
	}
	d4 = m.G11
	d5 = m.T0[bU].(func(*base.Module, int32, int32, int32, int32) int32)(m, d4, bS, -2147483646, 0)
	a = m.M
	e = d5
av:
	if e != 0 {
		goto aw
	}
	i = 1236
	goto b
ap:
	bl = m.Env.PyObject_Size(m, c)
	a = m.M
	if bl != -1 {
		goto ax
	}
	i = 1227
	goto b
I:
	U = ba
	cg = 1222
	goto F
aj:
	a1 = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if a1 < 0 {
		ba = j
		goto I
	}
	a2 = a1
	goto ak
an:
	a9 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= a9 {
		bb = a9
		goto ao
	}
	ba = k
	goto I
C:
	c9 = m.Env.PyUnicode_Format(m, l, c)
	a = m.M
	r = c9
	goto as
ax:
	if bl < 4 {
		goto ay
	}
	dc = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[422])))
	bm = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bm {
		n = al
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bm + 1
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[422])))
	n = de
az:
	df = m.G5
	if n == df {
		goto aA
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(bn)+84))
	dh = m.G15
	if bn == dh {
		goto J
	}
	if dg&268435456 == 0 {
		goto J
	}
aA:
	di = m.Env.PyNumber_Remainder(m, n, c)
	a = m.M
	s = di
aB:
	am = 1229
	if s == 0 {
		f = n
		g = am
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	dk = m.G39
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	y = Fn10857(m, dl, b+68, -2147483647)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bo {
		goto K
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bp
	if bp != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
K:
	if y == 0 {
		f = n
		g = am
		goto a
	}
	an = 0
	Fn10898(m, y, an, an, an)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bq {
		f = n
		g = am
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = br
	bs = 1229
	if br == 0 {
		au = n
		av = bs
		aw = y
		goto E
	}
	f = n
	g = bs
	goto a
ay:
	dm = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[423])))
	if c == bt {
		goto j
	}
	dn = m.G5
	if c == dn {
		goto k
	}
	do = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dp = m.G15
	if do != dp {
		goto aC
	}
	dq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dq != 1 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ao = z & 32
	bu = int32(uint32(z)>>2) & 7
	if bu == 1 {
		goto aD
	}
	if bu != 2 {
		goto aE
	}
	if ao == 0 {
		goto aF
	}
	if z&64 != 0 {
		goto aG
	}
	bv = 28
aH:
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(c+bv))))
	A = dr
l:
	if A != 48 {
		goto k
	}
	goto j
J:
	dj = m.Env.PyUnicode_Format(m, n, c)
	a = m.M
	s = dj
	goto aB
k:
	bA = 0
	d = Fn11145(m, c, bA, bA)
	a = m.M
	if d != 0 {
		goto aI
	}
	i = 1232
	goto b
aC:
	dz = m.Env.PyObject_RichCompare(m, c, bt, int32(3))
	a = m.M
	bz = Fn11078(m, dz)
	a = m.M
	if 0 <= bz {
		goto aJ
	}
	i = 1232
	goto b
aE:
	if ao == 0 {
		goto aK
	}
	if z&64 != 0 {
		goto aL
	}
	bx = 28
aM:
	by = c + bx
aN:
	dy = *(*int32)(unsafe.Add(a, uint32(by)))
	A = dy
	goto l
aF:
	dv = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(dv))))
	A = dw
	goto l
aD:
	if ao == 0 {
		goto aO
	}
	if z&64 != 0 {
		goto aP
	}
	bw = 28
aQ:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(c+bw))))
	A = ds
	goto l
aG:
	bv = 20
	goto aH
aO:
	dt = *(*int32)(unsafe.Add(a, uint32(c)+28))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	A = du
	goto l
aP:
	bw = 20
	goto aQ
aK:
	dx = *(*int32)(unsafe.Add(a, uint32(c)+28))
	by = dx
	goto aN
aL:
	bx = 20
	goto aM
aJ:
	if bz == 0 {
		goto j
	}
	goto k
aI:
	dA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[423])))
	if d == bB {
		goto L
	}
	ap = 0
	dB = m.G5
	if d == dB {
		D = ap
		goto m
	}
	dC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dD = m.G15
	if dC != dD {
		goto aR
	}
	dE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dE != 1 {
		D = ap
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aq = B & 32
	bC = int32(uint32(B)>>2) & 7
	if bC == 1 {
		goto aS
	}
	if bC != 2 {
		goto aT
	}
	if aq == 0 {
		goto aU
	}
	if B&64 != 0 {
		goto aV
	}
	bD = 28
aW:
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(d+bD))))
	C = dF
n:
	if C == 48 {
		goto L
	}
	D = ap
m:
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bI {
		goto M
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bJ
	if bJ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	if D == 0 {
		goto j
	}
	dO = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[424])))
	bK = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bK {
		o = ar
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bK + 1
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[424])))
	o = dQ
aX:
	dR = m.G5
	if o == dR {
		goto aY
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(bL)+84))
	dT = m.G15
	if bL == dT {
		goto N
	}
	if dS&268435456 == 0 {
		goto N
	}
aY:
	dU = m.Env.PyNumber_Remainder(m, o, c)
	a = m.M
	t = dU
aZ:
	as = 1234
	if t == 0 {
		f = o
		g = as
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	dW = m.G39
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	E = Fn10857(m, dX, b+68, -2147483647)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bM {
		goto O
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bN
	if bN != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
O:
	if E == 0 {
		f = o
		g = as
		goto a
	}
	at = 0
	Fn10898(m, E, at, at, at)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bO {
		f = o
		g = as
		goto a
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bP
	bQ = 1234
	if bP != 0 {
		f = o
		g = bQ
		goto a
	}
	au = o
	av = bQ
	aw = E
	goto E
L:
	D = 1
	goto m
aR:
	dN = m.Env.PyObject_RichCompare(m, d, bB, int32(2))
	a = m.M
	bH = Fn11078(m, dN)
	a = m.M
	if 0 <= bH {
		D = bH
		goto m
	}
	U = d
	cg = 1232
	goto F
aT:
	if aq == 0 {
		goto a0
	}
	if B&64 != 0 {
		goto a1
	}
	bF = 28
a2:
	bG = d + bF
a3:
	dM = *(*int32)(unsafe.Add(a, uint32(bG)))
	C = dM
	goto n
aU:
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(dJ))))
	C = dK
	goto n
aS:
	if aq == 0 {
		goto a4
	}
	if B&64 != 0 {
		goto a5
	}
	bE = 28
a6:
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(d+bE))))
	C = dG
	goto n
aV:
	bD = 20
	goto aW
a4:
	dH = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(dH))))
	C = dI
	goto n
a5:
	bE = 20
	goto a6
a0:
	dL = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bG = dL
	goto a3
a1:
	bF = 20
	goto a2
N:
	dV = m.Env.PyUnicode_Format(m, o, c)
	a = m.M
	t = dV
	goto aZ
H:
	d6 = m.G11
	d7 = m.Env.PyObject_VectorcallDict(m, d6, bS, int32(-2147483646), int32(0))
	a = m.M
	e = d7
	goto av
at:
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+85)))
	if d1&8 == 0 {
		goto H
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(ax)+28))
	bT = d2
	goto au
aw:
	d8 = m.G5
	d9 = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[425])))
	if e == d8 {
		goto P
	}
	ea = m.G5
	if u == ea {
		goto P
	}
	if e == u {
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if F != ay {
		goto a7
	}
	G = int32(uint32(F) >> 3)
a8:
	if G == 0 {
		goto o
	}
	if G == 1 {
		goto a9
	}
	b0 = G<<2 + 8
	aA = e + b0
	aB = G
	aC = u + b0
ba:
	eb = *(*int32)(unsafe.Add(a, uint32(aA)))
	ec = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = eb - ec
	if uint32(aB) < 2 {
		H = aD
		goto Q
	}
	b1 = -4
	if aD == 0 {
		aA = aA + b1
		aB = aB + -1
		aC = aC + b1
		goto ba
	}
	H = aD
Q:
	if H == 0 {
		goto o
	}
	if F&2 != 0 {
		goto bb
	}
	b3 = H
bc:
	S = b3
r:
	b4 = base.B2i32(0 < S)
bd:
	if b4 == 0 {
		goto o
	}
	I = 1238
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[426])))
	J = m.Env.PyUnicode_Format(m, eh, e)
	a = m.M
	if J == 0 {
		v = I
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	ei = m.G39
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	K = Fn10857(m, ej, b+68, -2147483647)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b5 {
		goto R
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b6
	if b6 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
R:
	if K == 0 {
		v = I
		goto e
	}
	aE = 0
	Fn10898(m, K, aE, aE, aE)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b7 {
		v = I
		goto e
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b8
	if b8 != 0 {
		v = I
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	v = I
e:
	b9 = m.G1
	Fn10864(m, b9+11522, v, b9+1359)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(e)))
	aF = ek
	T = 0
be:
	if 1073741823 < aF {
		h = T
		goto c
	}
	cc = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cc
	if cc != 0 {
		h = T
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = T
	goto c
o:
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	if ca <= 1073741823 {
		goto bf
	}
	h = e
	goto c
a9:
	ee = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(u)+12))
	H = ee - ef
	goto Q
P:
	ed = m.Env.PyObject_RichCompare(m, e, u, int32(4))
	a = m.M
	b2 = Fn11078(m, ed)
	a = m.M
	if b2 < 0 {
		v = 1237
		goto e
	}
	b4 = b2
	goto bd
a7:
	bV = 3
	az = F & bV
	bW = ay & bV
	if !(uint32(az) <= uint32(bW)) {
		S = -1
		goto r
	}
	if !(uint32(bW) <= uint32(az)) {
		S = 1
		goto r
	}
	bX = 3
	bY = int32(uint32(F) >> (uint(bX) % 32))
	bZ = (bY - int32(uint32(ay)>>(uint(bX)%32))) * (1 - az)
	if bZ != 0 {
		S = bZ
		goto r
	}
	G = bY
	goto a8
bb:
	b3 = 0 - H
	goto bc
bf:
	cb = ca + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = cb
	aF = cb
	T = e
	goto be
}
func Fn11245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var do, b, a1, dp, aq, a2, aA, a3, aB, a4, dq, dr, aC, a5, aD, a6 int32
	var ar, ds, dt, du, dv, dw, a7, aE, aF, a8, dx, a9, ba, aG, H, I int32
	var dy, dz, dA, dB, bb, dC, c, bc, dD, dE, f, bd, be, bf, bg, dF int32
	var dG, bh, bi, as, bj, dH, bk, aH, bl, bm, V, dI, dJ, dK, dL, bn int32
	var bo, bp, dM, dN, dO, at, bq, aI, br, bs, bt, aJ, W, X, bu, bv int32
	var g, bw, bx, by, dP, aK, r, Y, bz, dQ, dR, bA, bB, bC, bD, bE int32
	var d, e, bF, dS, aL, dT, Z, bG, bH, dU, dV, dW, bI, i, dX, bJ int32
	var dY, bK, dZ, d0, j, bL, bM, bN, d1, d2, aM, aN, bO, bP, bQ, bR int32
	var bS, aa, J, bT, au, bU, bV, bW, bX, bY, bZ, b0, d3, aO, d4, ab int32
	var b1, b2, d5, d6, d7, b3, h, n, b4, b5, d8, d9, aP, aQ, b6, b7 int32
	var b8, b9, K, ca, s, cb, ea, eb, t, cc, u, cd, ce, cf, cg, ch int32
	var ci, cj, ck, aR, cl, cm, cn, ec, co, ed, cp, ee, ef, cq, cr, cs int32
	var eg, ct, eh, cu, ei, ej, k, ek, cv, el, cw, em, en, o, cx, cy int32
	var eo, cz, ep, cA, eq, er, cB, aS, cC, cD, es, cE, et, cF, eu, ev int32
	var l, ew, cG, ex, cH, ey, ez, p, cI, cJ, eA, cK, eB, cL, eC, eD int32
	var cM, cN, cO, cP, cQ, cR, v, w, x, y, cS, cT, ac, cU, cV, cW int32
	var cX, eE, cY, cZ, eF, eG, eH, aT, aU, aV, aW, aX, aY, aZ, ad, ae int32
	var af, ag, ah, ai, c0, c1, aj, ak, al, am, an, L, N, O, P, Q int32
	var c2, c3, z, A, B, C, c4, c5, c6, c7, c8, c9, R, D, E, da int32
	var a0, S, T, U, db, dc, F, G, dd, de, q, av, df, dg, aw, dh int32
	var di, ao, ax, eI, eJ, eK, ay, dj, dk, az, dl, dm, dn, ap int32
	var eL int64
	_, _, _, _, _ = du, dL, dO, eH, eK
	do = m.G0
	b = do - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	a1 = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[427])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dp
	eL = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[428])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eL
	if l3 == 0 {
		goto u
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto e
	}
	if aq == 0 {
		goto u
	}
	a2 = l1 + l2<<2
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto v
	case 2:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar + 26280
	ds = m.G26
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_Format(m, dt, ar+98397, b+48)
	a = m.M
f:
	az = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if az == 0 {
		goto k
	}
	dl = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dl {
		goto k
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dm
	if dm != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
k:
	dn = m.G1
	Fn10864(m, dn+77541, 1415, dn+1359)
	a = m.M
	ap = 0
g:
	m.G0 = b + 128
	return ap
e:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ay == 0 {
		goto f
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dj {
		goto f
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dk
	if dk != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto f
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ax + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ax + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ax + 26280
	eI = m.G26
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_Format(m, eJ, ax+98397, b+80)
	a = m.M
	goto e
ac:
	ao = H + 2
	goto a
ad:
	ao = H + 3
	goto a
h:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	c = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bc + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dC
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[429])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	f = m.Env.PyObject_VectorcallMethod(m, dE, b+112, int32(-2147483646), int32(0))
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bd {
		goto w
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = be
	if be != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if f != 0 {
		goto af
	}
	bf = m.G1
	Fn10864(m, bf+77541, 1416, bf+1359)
	a = m.M
	q = 0
i:
	av = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if av == 0 {
		goto l
	}
	df = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < df {
		goto l
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dg
	if dg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
l:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aw == 0 {
		ap = q
		goto g
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dh {
		ap = q
		goto g
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = di
	if di != 0 {
		ap = q
		goto g
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	ap = q
	goto g
x:
	a7 = (2 - l2) & 3
	if a7 == 0 {
		aG = l2
		goto ag
	}
	aE = l2
	aF = b + 104 + l2<<2
	a8 = a7
ah:
	dx = *(*int32)(unsafe.Add(a, uint32(aF)))
	if dx == 0 {
		ao = aE
		goto a
	}
	a9 = aE + 1
	ba = a8 + -1
	if ba != 0 {
		aE = a9
		aF = aF + 4
		a8 = ba
		goto ah
	}
	aG = a9
ag:
	if uint32(l2+1) < 3 {
		goto h
	}
	H = aG
	I = b + 104 + aG<<2
ai:
	dy = *(*int32)(unsafe.Add(a, uint32(I)))
	if dy == 0 {
		ao = H
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if dz != 0 {
		goto aj
	}
	ao = H + 1
	goto a
Z:
	dv = m.G1
	dw = Fn11049(m, l3, a2, b+112, b+104, l2, aq, dv+77850)
	a = m.M
	if dw < 0 {
		goto e
	}
	goto x
u:
	if l2 != 2 {
		goto ab
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a5 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a5 + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a6 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a6 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aD
	goto h
v:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a4 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a4 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aB
	dq = m.G1
	dr = Fn11049(m, l3, a2, b+112, b+104, l2, aq, dq+77850)
	a = m.M
	if dr < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto x
aa:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a3 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a3 + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	goto v
aj:
	dA = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if dA == 0 {
		goto ac
	}
	dB = *(*int32)(unsafe.Add(a, uint32(I+12)))
	if dB == 0 {
		goto ad
	}
	bb = H + 4
	if bb != 2 {
		H = bb
		I = I + 16
		goto ai
	}
	goto h
af:
	bg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dF = m.G16
	if bg == dF {
		goto ao
	}
	dG = m.G22
	if bg != dG {
		goto ap
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bh != 2 {
		V = bh
		goto y
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f)+12))
	as = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bj {
		bk = bi
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bj + 1
	dH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bk = dH
aq:
	aH = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(aH)))
	if bl <= 1073741823 {
		bs = bl
		bt = as
		aJ = aH
		goto z
	}
	W = as
	X = aH
A:
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bu {
		d = W
		e = X
		goto j
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bv
	if bv == 0 {
		bC = f
		bD = W
		bE = X
		goto B
	}
	d = W
	e = X
j:
	bF = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[430])))
	aL = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[431])))
	dT = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, dS, aL, dT)
	a = m.M
	if Z == 0 {
		goto ar
	}
	bG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bG {
		i = Z
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bG + 1
	i = Z
C:
	dX = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[432])))
	dY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if bK == 0 {
		goto as
	}
	dZ = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, i, bJ)
	a = m.M
	j = dZ
at:
	if j != 0 {
		goto au
	}
	bL = 0
	ad = 1418
	ae = bL
	af = bL
	ag = i
	ah = e
	ai = d
D:
	c0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c0 {
		aj = ad
		ak = ae
		al = af
		am = ah
		an = ai
		goto m
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c1
	if c1 != 0 {
		aj = ad
		ak = ae
		al = af
		am = ah
		an = ai
		goto m
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	aj = ad
	ak = ae
	al = af
	am = ah
	an = ai
m:
	if ak == 0 {
		z = aj
		A = al
		B = am
		C = an
		goto n
	}
	L = aj
	N = ak
	O = al
	P = am
	Q = an
o:
	c2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c2 {
		z = L
		A = O
		B = P
		C = Q
		goto n
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c3
	if c3 != 0 {
		z = L
		A = O
		B = P
		C = Q
		goto n
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	z = L
	A = O
	B = P
	C = Q
n:
	if A != 0 {
		goto av
	}
	R = z
	D = C
	E = B
b:
	da = m.G1
	Fn10864(m, da+77541, R, da+1359)
	a = m.M
	a0 = 0
	if D == a0 {
		F = a0
		G = E
		goto p
	}
	S = a0
	T = D
	U = E
q:
	db = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < db {
		F = S
		G = U
		goto p
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dc
	if dc != 0 {
		F = S
		G = U
		goto p
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	F = S
	G = U
p:
	if G == 0 {
		q = F
		goto i
	}
	dd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dd {
		q = F
		goto i
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = de
	if de != 0 {
		q = F
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	q = F
	goto i
E:
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
	R = c6
	D = c8
	E = c9
	goto b
F:
	if aX == 0 {
		aj = aU
		ak = aV
		al = aW
		am = aY
		an = aZ
		goto m
	}
	ad = aU
	ae = aV
	af = aW
	ag = aX
	ah = aY
	ai = aZ
	goto D
G:
	cW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cW {
		goto H
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cX
	if cX != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	eE = Fn11124(m)
	a = m.M
	if eE != 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cV
	cY = m.G1
	if r != 0 {
		goto ax
	}
	cZ = 26280
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cY + cZ
	eF = m.G39
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_Format(m, eG, cY+49410, b+32)
	a = m.M
aw:
	aT = 0
	aU = 1416
	aV = aT
	aW = aT
	aX = r
	aY = aT
	aZ = 0
	goto F
c:
	cU = m.G1
	Fn10864(m, cU+77541, ac, cU+1359)
	a = m.M
	S = 0
	T = d
	U = e
	goto q
r:
	ac = 1418
	goto c
d:
	cS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cS {
		R = v
		D = x
		E = y
		goto b
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cT
	if cT == 0 {
		c6 = v
		c7 = w
		c8 = x
		c9 = y
		goto E
	}
	R = v
	D = x
	E = y
	goto b
B:
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	d = bD
	e = bE
	goto j
az:
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bx {
		goto I
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	if by != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	dP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(dP)+112))
	r = m.T0[aK].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if r != 0 {
		goto aA
	}
	cV = 0
	goto G
J:
	bw = 0
	v = 1416
	w = f
	x = bw
	y = bw
	goto d
ap:
	g = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if g != 0 {
		goto az
	}
	goto J
z:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bs + 1
	W = bt
	X = aJ
	goto A
aB:
	at = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bq {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bq + 1
aC:
	aI = *(*int32)(unsafe.Add(a, uint32(f)+20))
	br = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741824 <= br {
		W = at
		X = aI
		goto A
	}
	bs = br
	bt = at
	aJ = aI
	goto z
y:
	if V < 3 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	dI = m.G1
	dJ = m.G39
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_Format(m, dK, dI+98481, b)
	a = m.M
	goto J
ao:
	bm = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bm == 2 {
		goto aB
	}
	V = bm
	goto y
aD:
	bn = 0
	if V < bn {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	bo = m.G1
	if V == 1 {
		goto aF
	}
	bp = 26280
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bo + bp
	dM = m.G39
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = m.Env.PyErr_Format(m, dN, bo+49410, b+16)
	a = m.M
aE:
	v = 1416
	w = f
	x = bn
	y = 0
	goto d
aF:
	bp = 99017
	goto aG
aA:
	Y = m.T0[aK].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if Y == 0 {
		cV = 1
		goto G
	}
	bz = 0
	dQ = m.T0[aK].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	dR = Fn11125(m, dQ, 2)
	a = m.M
	if !(bz <= dR) {
		ad = 1416
		ae = Y
		af = g
		ag = r
		ah = 0
		ai = bz
		goto D
	}
	bA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bA {
		d = r
		e = Y
		goto j
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bB
	if bB != 0 {
		d = r
		e = Y
		goto j
	}
	bC = g
	bD = r
	bE = Y
	goto B
ar:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto aH
	}
	dU = m.G8
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_GivenExceptionMatches(m, bH, dV)
	a = m.M
	if dW == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	bI = Fn10871(m, aL)
	a = m.M
	if bI == 0 {
		goto r
	}
	i = bI
	goto C
as:
	d0 = m.Env.PyObject_GetAttr(m, i, bJ)
	a = m.M
	j = d0
	goto at
au:
	bM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bM {
		goto K
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bN
	if bN != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	d1 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d2 = m.G32
	if d1 == d2 {
		goto aI
	}
	bS = b + 116
	aa = j
	J = 0
	bT = -2147483646
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
	au = Fn10857(m, aa, bS, bT)
	a = m.M
	if J == 0 {
		goto s
	}
	bU = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bU {
		goto s
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bV
	if bV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
s:
	bW = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bW {
		goto L
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bX
	if bX != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
L:
	if au == 0 {
		goto r
	}
	bY = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bY {
		goto M
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = bZ
	if bZ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
M:
	b0 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[430])))
	aO = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[433])))
	d4 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, d3, aO, d4)
	a = m.M
	if ab == 0 {
		goto aK
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b1 {
		h = ab
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = b1 + 1
	h = ab
N:
	n = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if n != 0 {
		goto aL
	}
	L = 1419
	N = h
	O = 0
	P = e
	Q = d
	goto o
aI:
	aM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bO {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bO + 1
aM:
	bP = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bP {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bP + 1
aN:
	bQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bQ {
		goto O
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bR
	if bR != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	bS = b + 112
	aa = aM
	J = aN
	bT = 3
	goto aJ
aK:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto P
	}
	d5 = m.G8
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_GivenExceptionMatches(m, b2, d6)
	a = m.M
	if d7 != 0 {
		goto aO
	}
	ac = 1419
	goto c
P:
	b3 = Fn10871(m, aO)
	a = m.M
	if b3 != 0 {
		h = b3
		goto N
	}
	ac = 1419
	goto c
aO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
aL:
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b4 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b4 + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = d
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b5 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b5 + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = e
	d8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d9 = m.G32
	if d8 == d9 {
		goto aR
	}
	K = h
	ca = b + 116
	s = 0
	cb = -2147483647
aS:
	ea = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	eb = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[434])))
	if t != 0 {
		goto aT
	}
	cl = K
	cm = s
	cn = n
aU:
	aU = 1419
	aV = cl
	aW = cm
	aX = cn
	aY = e
	aZ = d
	goto F
aR:
	aP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < b6 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = b6 + 1
aV:
	b7 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < b7 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = b7 + 1
aW:
	b8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b8 {
		goto Q
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b9
	if b9 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	K = aP
	ca = b + 112
	s = aQ
	cb = 2
	goto aS
aX:
	ec = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[435])))
	ed = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(ed)+76))
	if cp == 0 {
		goto aY
	}
	ee = m.T0[cp].(func(*base.Module, int32, int32, int32) int32)(m, c, co, u)
	a = m.M
	cq = ee
aZ:
	if 0 <= cq {
		goto a0
	}
	v = 1419
	w = u
	x = d
	y = e
	goto d
aT:
	cc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cc {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cc + 1
a1:
	u = m.Env.PyObject_Vectorcall(m, K, ca, cb, t)
	a = m.M
	if s == 0 {
		goto t
	}
	cd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cd {
		goto t
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ce
	if ce != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	cf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cf {
		goto R
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cg
	if cg != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	ch = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ch {
		goto S
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ci
	if ci != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
S:
	cj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cj {
		goto T
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ck
	if ck != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
T:
	if u != 0 {
		goto aX
	}
	aR = 0
	cl = aR
	cm = aR
	cn = aR
	goto aU
aY:
	ef = m.Env.PyObject_SetAttr(m, c, co, u)
	a = m.M
	cq = ef
	goto aZ
a0:
	cr = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cr {
		goto U
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cs
	if cs != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
U:
	eg = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[435])))
	eh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(eh)+72))
	if cu == 0 {
		goto a2
	}
	ei = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, c, ct)
	a = m.M
	k = ei
a3:
	if k != 0 {
		goto a4
	}
	ac = 1420
	goto c
a2:
	ej = m.Env.PyObject_GetAttr(m, c, ct)
	a = m.M
	k = ej
	goto a3
a4:
	ek = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[436])))
	el = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(el)+72))
	if cw == 0 {
		goto a5
	}
	em = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, k, cv)
	a = m.M
	o = em
a6:
	if o != 0 {
		goto a7
	}
	v = 1420
	w = k
	x = d
	y = e
	goto d
a5:
	en = m.Env.PyObject_GetAttr(m, k, cv)
	a = m.M
	o = en
	goto a6
a7:
	cx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cx {
		goto V
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cy
	if cy != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	eo = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[436])))
	ep = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(ep)+76))
	if cA == 0 {
		goto a8
	}
	eq = m.T0[cA].(func(*base.Module, int32, int32, int32) int32)(m, c, cz, o)
	a = m.M
	cB = eq
a9:
	aS = 0
	if aS <= cB {
		goto ba
	}
	L = 1420
	N = o
	O = aS
	P = e
	Q = d
	goto o
a8:
	er = m.Env.PyObject_SetAttr(m, c, cz, o)
	a = m.M
	cB = er
	goto a9
ba:
	cC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cC {
		goto W
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cD
	if cD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
W:
	es = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[435])))
	et = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(et)+72))
	if cF == 0 {
		goto bb
	}
	eu = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, c, cE)
	a = m.M
	l = eu
bc:
	if l != 0 {
		goto bd
	}
	ac = 1421
	goto c
bb:
	ev = m.Env.PyObject_GetAttr(m, c, cE)
	a = m.M
	l = ev
	goto bc
bd:
	ew = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[437])))
	ex = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(ex)+72))
	if cH == 0 {
		goto be
	}
	ey = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, l, cG)
	a = m.M
	p = ey
bf:
	if p != 0 {
		goto bg
	}
	L = 1421
	N = l
	O = aS
	P = e
	Q = d
	goto o
be:
	ez = m.Env.PyObject_GetAttr(m, l, cG)
	a = m.M
	p = ez
	goto bf
bg:
	cI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cI {
		goto X
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cJ
	if cJ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
X:
	eA = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[437])))
	eB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(eB)+76))
	if cL == 0 {
		goto bh
	}
	eC = m.T0[cL].(func(*base.Module, int32, int32, int32) int32)(m, c, cK, p)
	a = m.M
	cM = eC
bi:
	if 0 <= cM {
		goto bj
	}
	v = 1421
	w = p
	x = d
	y = e
	goto d
bh:
	eD = m.Env.PyObject_SetAttr(m, c, cK, p)
	a = m.M
	cM = eD
	goto bi
bj:
	cN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cN {
		goto Y
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cO
	if cO != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Y:
	cP = m.G5
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < cQ {
		S = cP
		T = d
		U = e
		goto q
	}
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(cR))) = cQ + 1
	S = cR
	T = d
	U = e
	goto q
ax:
	cZ = 99017
	goto ay
av:
	c4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if !(c4 <= 1073741823) {
		R = z
		D = C
		E = B
		goto b
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c5
	if c5 != 0 {
		R = z
		D = C
		E = B
		goto b
	}
	c6 = z
	c7 = A
	c8 = C
	c9 = B
	goto E
}
func Fn11299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var do, b, a1, dp, aq, a2, aA, a3, aB, a4, dq, dr, aC, a5, aD, a6 int32
	var ar, ds, dt, du, dv, dw, a7, aE, aF, a8, dx, a9, ba, aG, H, I int32
	var dy, dz, dA, dB, bb, dC, c, bc, dD, dE, f, bd, be, bf, bg, dF int32
	var dG, bh, bi, as, bj, dH, bk, aH, bl, bm, V, dI, dJ, dK, dL, bn int32
	var bo, bp, dM, dN, dO, at, bq, aI, br, bs, bt, aJ, W, X, bu, bv int32
	var g, bw, bx, by, dP, aK, r, Y, bz, dQ, dR, bA, bB, bC, bD, bE int32
	var d, e, bF, dS, aL, dT, Z, bG, bH, dU, dV, dW, bI, i, dX, bJ int32
	var dY, bK, dZ, d0, j, bL, bM, bN, d1, d2, aM, aN, bO, bP, bQ, bR int32
	var bS, aa, J, bT, au, bU, bV, bW, bX, bY, bZ, b0, d3, aO, d4, ab int32
	var b1, b2, d5, d6, d7, b3, h, n, b4, b5, d8, d9, aP, aQ, b6, b7 int32
	var b8, b9, K, ca, s, cb, ea, eb, t, cc, u, cd, ce, cf, cg, ch int32
	var ci, cj, ck, aR, cl, cm, cn, ec, co, ed, cp, ee, ef, cq, cr, cs int32
	var eg, ct, eh, cu, ei, ej, k, ek, cv, el, cw, em, en, o, cx, cy int32
	var eo, cz, ep, cA, eq, er, cB, aS, cC, cD, es, cE, et, cF, eu, ev int32
	var l, ew, cG, ex, cH, ey, ez, p, cI, cJ, eA, cK, eB, cL, eC, eD int32
	var cM, cN, cO, cP, cQ, cR, v, w, x, y, cS, cT, ac, cU, cV, cW int32
	var cX, eE, cY, cZ, eF, eG, eH, aT, aU, aV, aW, aX, aY, aZ, ad, ae int32
	var af, ag, ah, ai, c0, c1, aj, ak, al, am, an, L, N, O, P, Q int32
	var c2, c3, z, A, B, C, c4, c5, c6, c7, c8, c9, R, D, E, da int32
	var a0, S, T, U, db, dc, F, G, dd, de, q, av, df, dg, aw, dh int32
	var di, ao, ax, eI, eJ, eK, ay, dj, dk, az, dl, dm, dn, ap int32
	var eL int64
	_, _, _, _, _ = du, dL, dO, eH, eK
	do = m.G0
	b = do - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	a1 = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[427])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dp
	eL = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[428])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eL
	if l3 == 0 {
		goto u
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto e
	}
	if aq == 0 {
		goto u
	}
	a2 = l1 + l2<<2
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto v
	case 2:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar + 26280
	ds = m.G26
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_Format(m, dt, ar+98397, b+48)
	a = m.M
f:
	az = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if az == 0 {
		goto k
	}
	dl = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dl {
		goto k
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dm
	if dm != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
k:
	dn = m.G1
	Fn10864(m, dn+77508, 2209, dn+1359)
	a = m.M
	ap = 0
g:
	m.G0 = b + 128
	return ap
e:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ay == 0 {
		goto f
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dj {
		goto f
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dk
	if dk != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto f
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ax + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ax + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ax + 26280
	eI = m.G26
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_Format(m, eJ, ax+98397, b+80)
	a = m.M
	goto e
ac:
	ao = H + 2
	goto a
ad:
	ao = H + 3
	goto a
h:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	c = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bc + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dC
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[429])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	f = m.Env.PyObject_VectorcallMethod(m, dE, b+112, int32(-2147483646), int32(0))
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bd {
		goto w
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = be
	if be != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if f != 0 {
		goto af
	}
	bf = m.G1
	Fn10864(m, bf+77508, 2210, bf+1359)
	a = m.M
	q = 0
i:
	av = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if av == 0 {
		goto l
	}
	df = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < df {
		goto l
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dg
	if dg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
l:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aw == 0 {
		ap = q
		goto g
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dh {
		ap = q
		goto g
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = di
	if di != 0 {
		ap = q
		goto g
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	ap = q
	goto g
x:
	a7 = (2 - l2) & 3
	if a7 == 0 {
		aG = l2
		goto ag
	}
	aE = l2
	aF = b + 104 + l2<<2
	a8 = a7
ah:
	dx = *(*int32)(unsafe.Add(a, uint32(aF)))
	if dx == 0 {
		ao = aE
		goto a
	}
	a9 = aE + 1
	ba = a8 + -1
	if ba != 0 {
		aE = a9
		aF = aF + 4
		a8 = ba
		goto ah
	}
	aG = a9
ag:
	if uint32(l2+1) < 3 {
		goto h
	}
	H = aG
	I = b + 104 + aG<<2
ai:
	dy = *(*int32)(unsafe.Add(a, uint32(I)))
	if dy == 0 {
		ao = H
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if dz != 0 {
		goto aj
	}
	ao = H + 1
	goto a
Z:
	dv = m.G1
	dw = Fn11049(m, l3, a2, b+112, b+104, l2, aq, dv+77850)
	a = m.M
	if dw < 0 {
		goto e
	}
	goto x
u:
	if l2 != 2 {
		goto ab
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a5 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a5 + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a6 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a6 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aD
	goto h
v:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a4 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a4 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aB
	dq = m.G1
	dr = Fn11049(m, l3, a2, b+112, b+104, l2, aq, dq+77850)
	a = m.M
	if dr < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto x
aa:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a3 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a3 + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	goto v
aj:
	dA = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if dA == 0 {
		goto ac
	}
	dB = *(*int32)(unsafe.Add(a, uint32(I+12)))
	if dB == 0 {
		goto ad
	}
	bb = H + 4
	if bb != 2 {
		H = bb
		I = I + 16
		goto ai
	}
	goto h
af:
	bg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dF = m.G16
	if bg == dF {
		goto ao
	}
	dG = m.G22
	if bg != dG {
		goto ap
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bh != 2 {
		V = bh
		goto y
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f)+12))
	as = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bj {
		bk = bi
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bj + 1
	dH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bk = dH
aq:
	aH = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(aH)))
	if bl <= 1073741823 {
		bs = bl
		bt = as
		aJ = aH
		goto z
	}
	W = as
	X = aH
A:
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bu {
		d = W
		e = X
		goto j
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bv
	if bv == 0 {
		bC = f
		bD = W
		bE = X
		goto B
	}
	d = W
	e = X
j:
	bF = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[430])))
	aL = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[438])))
	dT = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, dS, aL, dT)
	a = m.M
	if Z == 0 {
		goto ar
	}
	bG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bG {
		i = Z
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bG + 1
	i = Z
C:
	dX = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[432])))
	dY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if bK == 0 {
		goto as
	}
	dZ = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, i, bJ)
	a = m.M
	j = dZ
at:
	if j != 0 {
		goto au
	}
	bL = 0
	ad = 2212
	ae = bL
	af = bL
	ag = i
	ah = e
	ai = d
D:
	c0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c0 {
		aj = ad
		ak = ae
		al = af
		am = ah
		an = ai
		goto m
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c1
	if c1 != 0 {
		aj = ad
		ak = ae
		al = af
		am = ah
		an = ai
		goto m
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	aj = ad
	ak = ae
	al = af
	am = ah
	an = ai
m:
	if ak == 0 {
		z = aj
		A = al
		B = am
		C = an
		goto n
	}
	L = aj
	N = ak
	O = al
	P = am
	Q = an
o:
	c2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c2 {
		z = L
		A = O
		B = P
		C = Q
		goto n
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c3
	if c3 != 0 {
		z = L
		A = O
		B = P
		C = Q
		goto n
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	z = L
	A = O
	B = P
	C = Q
n:
	if A != 0 {
		goto av
	}
	R = z
	D = C
	E = B
b:
	da = m.G1
	Fn10864(m, da+77508, R, da+1359)
	a = m.M
	a0 = 0
	if D == a0 {
		F = a0
		G = E
		goto p
	}
	S = a0
	T = D
	U = E
q:
	db = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < db {
		F = S
		G = U
		goto p
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dc
	if dc != 0 {
		F = S
		G = U
		goto p
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	F = S
	G = U
p:
	if G == 0 {
		q = F
		goto i
	}
	dd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dd {
		q = F
		goto i
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = de
	if de != 0 {
		q = F
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	q = F
	goto i
E:
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
	R = c6
	D = c8
	E = c9
	goto b
F:
	if aX == 0 {
		aj = aU
		ak = aV
		al = aW
		am = aY
		an = aZ
		goto m
	}
	ad = aU
	ae = aV
	af = aW
	ag = aX
	ah = aY
	ai = aZ
	goto D
G:
	cW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cW {
		goto H
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cX
	if cX != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	eE = Fn11124(m)
	a = m.M
	if eE != 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cV
	cY = m.G1
	if r != 0 {
		goto ax
	}
	cZ = 26280
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cY + cZ
	eF = m.G39
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_Format(m, eG, cY+49410, b+32)
	a = m.M
aw:
	aT = 0
	aU = 2210
	aV = aT
	aW = aT
	aX = r
	aY = aT
	aZ = 0
	goto F
c:
	cU = m.G1
	Fn10864(m, cU+77508, ac, cU+1359)
	a = m.M
	S = 0
	T = d
	U = e
	goto q
r:
	ac = 2212
	goto c
d:
	cS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cS {
		R = v
		D = x
		E = y
		goto b
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cT
	if cT == 0 {
		c6 = v
		c7 = w
		c8 = x
		c9 = y
		goto E
	}
	R = v
	D = x
	E = y
	goto b
B:
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	d = bD
	e = bE
	goto j
az:
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bx {
		goto I
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	if by != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	dP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(dP)+112))
	r = m.T0[aK].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if r != 0 {
		goto aA
	}
	cV = 0
	goto G
J:
	bw = 0
	v = 2210
	w = f
	x = bw
	y = bw
	goto d
ap:
	g = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if g != 0 {
		goto az
	}
	goto J
z:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bs + 1
	W = bt
	X = aJ
	goto A
aB:
	at = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bq {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bq + 1
aC:
	aI = *(*int32)(unsafe.Add(a, uint32(f)+20))
	br = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741824 <= br {
		W = at
		X = aI
		goto A
	}
	bs = br
	bt = at
	aJ = aI
	goto z
y:
	if V < 3 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	dI = m.G1
	dJ = m.G39
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_Format(m, dK, dI+98481, b)
	a = m.M
	goto J
ao:
	bm = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bm == 2 {
		goto aB
	}
	V = bm
	goto y
aD:
	bn = 0
	if V < bn {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	bo = m.G1
	if V == 1 {
		goto aF
	}
	bp = 26280
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bo + bp
	dM = m.G39
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = m.Env.PyErr_Format(m, dN, bo+49410, b+16)
	a = m.M
aE:
	v = 2210
	w = f
	x = bn
	y = 0
	goto d
aF:
	bp = 99017
	goto aG
aA:
	Y = m.T0[aK].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if Y == 0 {
		cV = 1
		goto G
	}
	bz = 0
	dQ = m.T0[aK].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	dR = Fn11125(m, dQ, 2)
	a = m.M
	if !(bz <= dR) {
		ad = 2210
		ae = Y
		af = g
		ag = r
		ah = 0
		ai = bz
		goto D
	}
	bA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bA {
		d = r
		e = Y
		goto j
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bB
	if bB != 0 {
		d = r
		e = Y
		goto j
	}
	bC = g
	bD = r
	bE = Y
	goto B
ar:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto aH
	}
	dU = m.G8
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_GivenExceptionMatches(m, bH, dV)
	a = m.M
	if dW == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	bI = Fn10871(m, aL)
	a = m.M
	if bI == 0 {
		goto r
	}
	i = bI
	goto C
as:
	d0 = m.Env.PyObject_GetAttr(m, i, bJ)
	a = m.M
	j = d0
	goto at
au:
	bM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bM {
		goto K
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bN
	if bN != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	d1 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d2 = m.G32
	if d1 == d2 {
		goto aI
	}
	bS = b + 116
	aa = j
	J = 0
	bT = -2147483646
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
	au = Fn10857(m, aa, bS, bT)
	a = m.M
	if J == 0 {
		goto s
	}
	bU = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bU {
		goto s
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bV
	if bV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
s:
	bW = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bW {
		goto L
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bX
	if bX != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
L:
	if au == 0 {
		goto r
	}
	bY = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bY {
		goto M
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = bZ
	if bZ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
M:
	b0 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[430])))
	aO = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[439])))
	d4 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, d3, aO, d4)
	a = m.M
	if ab == 0 {
		goto aK
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b1 {
		h = ab
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = b1 + 1
	h = ab
N:
	n = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if n != 0 {
		goto aL
	}
	L = 2213
	N = h
	O = 0
	P = e
	Q = d
	goto o
aI:
	aM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bO {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bO + 1
aM:
	bP = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bP {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bP + 1
aN:
	bQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bQ {
		goto O
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bR
	if bR != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	bS = b + 112
	aa = aM
	J = aN
	bT = 3
	goto aJ
aK:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto P
	}
	d5 = m.G8
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_GivenExceptionMatches(m, b2, d6)
	a = m.M
	if d7 != 0 {
		goto aO
	}
	ac = 2213
	goto c
P:
	b3 = Fn10871(m, aO)
	a = m.M
	if b3 != 0 {
		h = b3
		goto N
	}
	ac = 2213
	goto c
aO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
aL:
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b4 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b4 + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = d
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b5 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b5 + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = e
	d8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d9 = m.G32
	if d8 == d9 {
		goto aR
	}
	K = h
	ca = b + 116
	s = 0
	cb = -2147483647
aS:
	ea = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	eb = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[434])))
	if t != 0 {
		goto aT
	}
	cl = K
	cm = s
	cn = n
aU:
	aU = 2213
	aV = cl
	aW = cm
	aX = cn
	aY = e
	aZ = d
	goto F
aR:
	aP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < b6 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = b6 + 1
aV:
	b7 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < b7 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = b7 + 1
aW:
	b8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b8 {
		goto Q
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b9
	if b9 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	K = aP
	ca = b + 112
	s = aQ
	cb = 2
	goto aS
aX:
	ec = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[435])))
	ed = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(ed)+76))
	if cp == 0 {
		goto aY
	}
	ee = m.T0[cp].(func(*base.Module, int32, int32, int32) int32)(m, c, co, u)
	a = m.M
	cq = ee
aZ:
	if 0 <= cq {
		goto a0
	}
	v = 2213
	w = u
	x = d
	y = e
	goto d
aT:
	cc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cc {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cc + 1
a1:
	u = m.Env.PyObject_Vectorcall(m, K, ca, cb, t)
	a = m.M
	if s == 0 {
		goto t
	}
	cd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cd {
		goto t
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ce
	if ce != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	cf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cf {
		goto R
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cg
	if cg != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	ch = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ch {
		goto S
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ci
	if ci != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
S:
	cj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cj {
		goto T
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ck
	if ck != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
T:
	if u != 0 {
		goto aX
	}
	aR = 0
	cl = aR
	cm = aR
	cn = aR
	goto aU
aY:
	ef = m.Env.PyObject_SetAttr(m, c, co, u)
	a = m.M
	cq = ef
	goto aZ
a0:
	cr = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cr {
		goto U
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cs
	if cs != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
U:
	eg = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[435])))
	eh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(eh)+72))
	if cu == 0 {
		goto a2
	}
	ei = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, c, ct)
	a = m.M
	k = ei
a3:
	if k != 0 {
		goto a4
	}
	ac = 2214
	goto c
a2:
	ej = m.Env.PyObject_GetAttr(m, c, ct)
	a = m.M
	k = ej
	goto a3
a4:
	ek = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[436])))
	el = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(el)+72))
	if cw == 0 {
		goto a5
	}
	em = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, k, cv)
	a = m.M
	o = em
a6:
	if o != 0 {
		goto a7
	}
	v = 2214
	w = k
	x = d
	y = e
	goto d
a5:
	en = m.Env.PyObject_GetAttr(m, k, cv)
	a = m.M
	o = en
	goto a6
a7:
	cx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cx {
		goto V
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cy
	if cy != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	eo = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[436])))
	ep = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(ep)+76))
	if cA == 0 {
		goto a8
	}
	eq = m.T0[cA].(func(*base.Module, int32, int32, int32) int32)(m, c, cz, o)
	a = m.M
	cB = eq
a9:
	aS = 0
	if aS <= cB {
		goto ba
	}
	L = 2214
	N = o
	O = aS
	P = e
	Q = d
	goto o
a8:
	er = m.Env.PyObject_SetAttr(m, c, cz, o)
	a = m.M
	cB = er
	goto a9
ba:
	cC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cC {
		goto W
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cD
	if cD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
W:
	es = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[435])))
	et = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(et)+72))
	if cF == 0 {
		goto bb
	}
	eu = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, c, cE)
	a = m.M
	l = eu
bc:
	if l != 0 {
		goto bd
	}
	ac = 2215
	goto c
bb:
	ev = m.Env.PyObject_GetAttr(m, c, cE)
	a = m.M
	l = ev
	goto bc
bd:
	ew = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[437])))
	ex = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(ex)+72))
	if cH == 0 {
		goto be
	}
	ey = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, l, cG)
	a = m.M
	p = ey
bf:
	if p != 0 {
		goto bg
	}
	L = 2215
	N = l
	O = aS
	P = e
	Q = d
	goto o
be:
	ez = m.Env.PyObject_GetAttr(m, l, cG)
	a = m.M
	p = ez
	goto bf
bg:
	cI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cI {
		goto X
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cJ
	if cJ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
X:
	eA = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[437])))
	eB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(eB)+76))
	if cL == 0 {
		goto bh
	}
	eC = m.T0[cL].(func(*base.Module, int32, int32, int32) int32)(m, c, cK, p)
	a = m.M
	cM = eC
bi:
	if 0 <= cM {
		goto bj
	}
	v = 2215
	w = p
	x = d
	y = e
	goto d
bh:
	eD = m.Env.PyObject_SetAttr(m, c, cK, p)
	a = m.M
	cM = eD
	goto bi
bj:
	cN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cN {
		goto Y
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cO
	if cO != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Y:
	cP = m.G5
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < cQ {
		S = cP
		T = d
		U = e
		goto q
	}
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(cR))) = cQ + 1
	S = cR
	T = d
	U = e
	goto q
ax:
	cZ = 99017
	goto ay
av:
	c4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if !(c4 <= 1073741823) {
		R = z
		D = C
		E = B
		goto b
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c5
	if c5 != 0 {
		R = z
		D = C
		E = B
		goto b
	}
	c6 = z
	c7 = A
	c8 = C
	c9 = B
	goto E
}
func Fn11734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ca, c, aB, cb, F, aC, W, aD, X, aE, cc, cd, Y, aF, Z, aG int32
	var G, ce, cf, cg, ch, ci, aH, aa, ab, aI, cj, aJ, aK, ac, l, n int32
	var ck, cl, cm, cn, aL, b, f, u, co, aM, cp, cq, cr, ad, cs, ct int32
	var cu, aN, cv, cw, cx, aO, cy, v, ae, aP, af, aQ, cz, aR, aS, aT int32
	var w, aU, ag, ah, ai, cA, cB, aj, aV, cC, ak, cD, cE, cF, aW, cG int32
	var cH, cI, cJ, cK, aX, cL, cM, cN, aY, cO, aZ, cP, H, al, I, cQ int32
	var cR, cS, am, a0, cT, J, cU, a1, cV, cW, cX, a2, cY, cZ, c0, c1 int32
	var c2, c3, c4, a3, x, a4, a5, c5, c6, o, a6, d, y, c7, a7, c8 int32
	var c9, da, an, db, dc, dd, a8, de, df, dg, a9, dh, z, ao, di, ba int32
	var ap, bb, bc, bd, be, A, bf, aq, ar, as, dj, dk, at, bg, dl, au int32
	var dm, dn, do, bh, dp, dq, dr, ds, dt, bi, du, dv, dw, bj, dx, bk int32
	var dy, K, av, L, dz, dA, dB, aw, bl, dC, N, dD, bm, dE, dF, dG int32
	var bn, dH, dI, dJ, dK, dL, dM, dN, bo, bp, B, bq, br, dO, dP, p int32
	var bs, e, bt, dQ, O, dR, dS, dT, bu, dU, bv, bw, dV, dW, dX, dY int32
	var bx, by, dZ, bz, bA, d0, bB, d1, bC, d2, bD, d3, d4, d5, d6, d7 int32
	var d8, d9, ea, eb, ec, ax, ed, bE, bF, ee, bG, bH, ef, eg, eh, bI int32
	var ei, bJ, bK, ej, ek, bL, el, em, bM, bN, en, bO, eo, bP, ep, bQ int32
	var eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, g, eB, P, Q, ay int32
	var bR, j, bS, bT, h, bU, bV, bW, bX, bY, k, i, R, bZ, b0, S int32
	var b1, b2, C, T, eC, eD, eE, U, b3, b4, V, b5, b6, b7, D, E int32
	var eF int64
	var eG, eH, q, r, eI, eJ, s, t, eK, eL, b8, az, eM, b9, aA, eN float64
	_, _, _, _ = cg, eb, ey, eE
	ca = m.G0
	c = ca - 112
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 0
	aB = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[440])))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = cb
	eF = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[441])))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = eF
	if l3 == 0 {
		goto F
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto l
	}
	if F == 0 {
		goto F
	}
	aC = l1 + l2<<2
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto G
	case 2:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = G + 46936
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = G + 3762
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = G + 26280
	ce = m.G26
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, G+98397, c+32)
	a = m.M
m:
	V = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if V == 0 {
		goto t
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b5 {
		goto t
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b6
	if b6 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
t:
	b7 = m.G1
	Fn11639(m, b7+46929, 32, b7+3007)
	a = m.M
	D = 0
	E = c
n:
	m.G0 = E + 112
	return D
l:
	U = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if U == 0 {
		goto m
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b3 {
		goto m
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b4
	if b4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto m
j:
	*(*int32)(unsafe.Add(a, uint32(c+80))) = C
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = T + 46936
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = T + 3762
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = T + 26280
	eC = m.G26
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_Format(m, eD, T+98397, c+64)
	a = m.M
	goto l
T:
	C = l + 2
	goto j
U:
	C = l + 3
	goto j
o:
	b = *(*int32)(unsafe.Add(a, uint32(c)+108))
	f = *(*int32)(unsafe.Add(a, uint32(c)+104))
	u = *(*int32)(unsafe.Add(a, uint32(f)+4))
	co = m.G12
	if u != co {
		goto V
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cp = m.G12
	if aM != cp {
		goto W
	}
	eG = *(*float64)(unsafe.Add(a, uint32(b)+8))
	eH = *(*float64)(unsafe.Add(a, uint32(f)+8))
	cq = m.G33
	if base.F64_gt(eH, eG) == 0 {
		goto c
	}
	d = cq
a:
	y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c7 = m.G12
	if y != c7 {
		goto X
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c8 = m.G12
	if a7 != c8 {
		goto Y
	}
	eI = *(*float64)(unsafe.Add(a, uint32(b)+8))
	eJ = *(*float64)(unsafe.Add(a, uint32(f)+8))
	c9 = m.G33
	if base.F64_lt(eJ, eI) == 0 {
		goto d
	}
	e = c9
b:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dQ = m.G12
	if bt != dQ {
		goto Z
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dR = m.G12
	if O != dR {
		goto aa
	}
	eK = *(*float64)(unsafe.Add(a, uint32(d)+8))
	eL = *(*float64)(unsafe.Add(a, uint32(e)+8))
	dS = m.Env.PyFloat_FromDouble(m, base.F64_sub(eK, eL))
	a = m.M
	g = dS
g:
	if g != 0 {
		goto ab
	}
	h = e
h:
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bU {
		goto H
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bV
	if bV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	if h == 0 {
		goto k
	}
	bW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bW {
		goto k
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bX
	if bX != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	bY = m.G1
	Fn11639(m, bY+46929, 36, bY+3007)
	a = m.M
	k = 0
	i = c
u:
	R = *(*int32)(unsafe.Add(a, uint32(i)+104))
	if R == 0 {
		goto v
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bZ {
		goto v
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b0
	if b0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
v:
	S = *(*int32)(unsafe.Add(a, uint32(i)+108))
	if S == 0 {
		D = k
		E = i
		goto n
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b1 {
		D = k
		E = i
		goto n
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b2
	if b2 != 0 {
		D = k
		E = i
		goto n
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	D = k
	E = i
	goto n
I:
	aH = (2 - l2) & 3
	if aH == 0 {
		ac = l2
		goto ac
	}
	aa = l2
	ab = c + 104 + l2<<2
	aI = aH
ad:
	cj = *(*int32)(unsafe.Add(a, uint32(ab)))
	if cj == 0 {
		C = aa
		goto j
	}
	aJ = aa + 1
	aK = aI + -1
	if aK != 0 {
		aa = aJ
		ab = ab + 4
		aI = aK
		goto ad
	}
	ac = aJ
ac:
	if uint32(l2+1) < 3 {
		goto o
	}
	l = ac
	n = c + 104 + ac<<2
ae:
	ck = *(*int32)(unsafe.Add(a, uint32(n)))
	if ck == 0 {
		C = l
		goto j
	}
	cl = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if cl != 0 {
		goto af
	}
	C = l + 1
	goto j
Q:
	ch = m.G1
	ci = Fn11735(m, l3, aC, c+88, c+104, l2, F, ch+46936)
	a = m.M
	if ci < 0 {
		goto l
	}
	goto I
F:
	if l2 != 2 {
		goto S
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aF {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aF + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aG {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aG + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = Z
	goto o
G:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aE {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aE + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = X
	cc = m.G1
	cd = Fn11735(m, l3, aC, c+88, c+104, l2, F, cc+46936)
	a = m.M
	if cd < 0 {
		goto l
	}
	if 1 < uint32(l2) {
		goto o
	}
	goto I
R:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aD {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aD + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = W
	goto G
af:
	cm = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if cm == 0 {
		goto T
	}
	cn = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if cn == 0 {
		goto U
	}
	aL = l + 4
	if aL != 2 {
		l = aL
		n = n + 16
		goto ae
	}
	goto o
w:
	a6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a6 {
		d = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a6 + 1
	d = o
	goto a
p:
	c6 = m.G34
	o = c6
	goto w
J:
	c5 = m.G33
	if 0 < a5 {
		o = c5
		goto w
	}
	goto p
x:
	if x == 0 {
		goto p
	}
	if v&2 != 0 {
		goto ak
	}
	a4 = x
al:
	a5 = a4
	goto J
e:
	a3 = m.Env.PyObject_RichCompare(m, f, b, int32(4))
	a = m.M
	if a3 != 0 {
		d = a3
		goto a
	}
	goto k
c:
	c4 = m.G34
	d = c4
	goto a
V:
	cx = m.G11
	if u != cx {
		goto am
	}
	if f == b {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cy = m.G11
	if aO != cy {
		goto an
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if v != ae {
		goto ao
	}
	w = int32(uint32(v) >> 3)
ap:
	if w == 0 {
		goto p
	}
	if w == 1 {
		goto aq
	}
	aU = w<<2 + 8
	ag = w
	ah = f + aU
	ai = b + aU
ar:
	cA = *(*int32)(unsafe.Add(a, uint32(ah)))
	cB = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = cA - cB
	if uint32(ag) < 2 {
		x = aj
		goto x
	}
	aV = -4
	if aj == 0 {
		ag = ag + -1
		ah = ah + aV
		ai = ai + aV
		goto ar
	}
	x = aj
	goto x
W:
	cr = m.G11
	if aM != cr {
		goto e
	}
	q = *(*float64)(unsafe.Add(a, uint32(f)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(ad) {
		goto as
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ct = m.G33
	if base.F64_gt(q, base.F64_convert_i32_s(cs*(1-ad&3))) == 0 {
		goto c
	}
	d = ct
	goto a
as:
	if uint64(base.I64_reinterpret_f64(q)<<1) < 18437736874454810624 {
		goto at
	}
	cu = m.G33
	if base.F64_gt(q, float64(0)) == 0 {
		goto c
	}
	d = cu
	goto a
at:
	aN = ad & 3
	if base.F64_ge(q, float64(0)) == 0 {
		goto au
	}
	cv = m.G33
	if 1 < uint32(aN) {
		d = cv
		goto a
	}
	if base.F64_lt(q, float64(1.073741824e+09)) == 0 {
		goto e
	}
	goto c
au:
	if aN == 0 {
		goto c
	}
	cw = m.G33
	if base.F64_gt(q, float64(-1.073741824e+09)) == 0 {
		goto e
	}
	d = cw
	goto a
aq:
	c2 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = c2 - c3
	goto x
am:
	cI = m.G15
	if u != cI {
		goto av
	}
	if f == b {
		goto c
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cK = m.G15
	if cJ != cK {
		goto e
	}
	aX = m.Env.PyUnicode_Compare(m, f, b)
	a = m.M
	if aX != -1 {
		goto aw
	}
	cL = m.Env.PyErr_Occurred(m)
	a = m.M
	if cL != 0 {
		goto k
	}
aw:
	cM = m.G34
	cN = m.G33
	if 0 < aX {
		goto ax
	}
	aY = cM
ay:
	d = aY
	goto a
an:
	cC = m.G12
	if aO != cC {
		goto e
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(ak) {
		goto az
	}
	cD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cE = m.G33
	if base.F64_lt(r, base.F64_convert_i32_s(cD*(1-ak&3))) == 0 {
		goto c
	}
	d = cE
	goto a
ao:
	aP = 3
	af = v & aP
	aQ = ae & aP
	if uint32(aQ) < uint32(af) {
		goto p
	}
	cz = m.G33
	if uint32(af) < uint32(aQ) {
		o = cz
		goto w
	}
	aR = 3
	aS = int32(uint32(v) >> (uint(aR) % 32))
	aT = (aS - int32(uint32(ae)>>(uint(aR)%32))) * (1 - af)
	if aT != 0 {
		a5 = aT
		goto J
	}
	w = aS
	goto ap
az:
	if uint64(base.I64_reinterpret_f64(r)<<1) < 18437736874454810624 {
		goto aA
	}
	cF = m.G33
	if base.F64_lt(r, float64(0)) == 0 {
		goto c
	}
	d = cF
	goto a
aA:
	aW = ak & 3
	if base.F64_ge(r, float64(0)) == 0 {
		goto aB
	}
	if 1 < uint32(aW) {
		goto c
	}
	cG = m.G33
	if base.F64_lt(r, float64(1.073741824e+09)) != 0 {
		d = cG
		goto a
	}
	goto e
aB:
	cH = m.G33
	if aW == 0 {
		d = cH
		goto a
	}
	if base.F64_gt(r, float64(-1.073741824e+09)) == 0 {
		goto e
	}
	goto c
av:
	cO = m.G17
	if u != cO {
		goto aC
	}
	if f == b {
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cP = m.G17
	if aZ != cP {
		goto aD
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+8))
	al = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if H < al {
		goto aE
	}
	I = al
aF:
	if I != 0 {
		goto aG
	}
	cQ = m.G33
	if H == 0 {
		goto c
	}
	d = cQ
	goto a
ax:
	aY = cN
	goto ay
aC:
	cX = m.G25
	if u != cX {
		goto e
	}
	if f == b {
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cY = m.G25
	if a2 != cY {
		goto aH
	}
	cZ = Fn11737(m, f, b)
	a = m.M
	d = cZ
	goto a
aD:
	cV = m.G25
	if aZ != cV {
		goto e
	}
	cW = Fn11736(m, f, b)
	a = m.M
	d = cW
	goto a
aG:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	am = cR - cS
	if I < 2 {
		J = am
		goto K
	}
	if am != 0 {
		J = am
		goto K
	}
	a0 = 16
	cT = m.Env.Memcmp(m, f+a0, b+a0, I)
	a = m.M
	J = cT
K:
	cU = m.G33
	if J != 0 {
		goto aI
	}
	a1 = H - al
aJ:
	if 0 < a1 {
		d = cU
		goto a
	}
	goto c
aE:
	I = H
	goto aF
aI:
	a1 = J
	goto aJ
aH:
	c0 = m.G17
	if a2 != c0 {
		goto e
	}
	c1 = Fn11738(m, f, b)
	a = m.M
	d = c1
	goto a
ak:
	a4 = 0 - x
	goto al
y:
	bs = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bs {
		e = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bs + 1
	e = p
	goto b
q:
	dP = m.G34
	p = dP
	goto y
L:
	dO = m.G33
	if br < 0 {
		p = dO
		goto y
	}
	goto q
z:
	if B == 0 {
		goto q
	}
	if z&2 != 0 {
		goto aK
	}
	bq = B
aL:
	br = bq
	goto L
f:
	bo = 0
	bp = m.Env.PyObject_RichCompare(m, f, b, bo)
	a = m.M
	if bp != 0 {
		e = bp
		goto b
	}
	h = bo
	goto h
d:
	dN = m.G34
	e = dN
	goto b
X:
	dg = m.G11
	if y != dg {
		goto aM
	}
	if f == b {
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dh = m.G11
	if a9 != dh {
		goto aN
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if z != ao {
		goto aO
	}
	A = int32(uint32(z) >> 3)
aP:
	if A == 0 {
		goto q
	}
	if A == 1 {
		goto aQ
	}
	bf = A<<2 + 8
	aq = A
	ar = b + bf
	as = f + bf
aR:
	dj = *(*int32)(unsafe.Add(a, uint32(as)))
	dk = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = dj - dk
	if uint32(aq) < 2 {
		B = at
		goto z
	}
	bg = -4
	if at == 0 {
		aq = aq + -1
		ar = ar + bg
		as = as + bg
		goto aR
	}
	B = at
	goto z
Y:
	da = m.G11
	if a7 != da {
		goto f
	}
	s = *(*float64)(unsafe.Add(a, uint32(f)+8))
	an = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(an) {
		goto aS
	}
	db = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dc = m.G33
	if base.F64_lt(s, base.F64_convert_i32_s(db*(1-an&3))) == 0 {
		goto d
	}
	e = dc
	goto b
aS:
	if uint64(base.I64_reinterpret_f64(s)<<1) < 18437736874454810624 {
		goto aT
	}
	dd = m.G33
	if base.F64_lt(s, float64(0)) == 0 {
		goto d
	}
	e = dd
	goto b
aT:
	a8 = an & 3
	if base.F64_ge(s, float64(0)) == 0 {
		goto aU
	}
	if 1 < uint32(a8) {
		goto d
	}
	de = m.G33
	if base.F64_lt(s, float64(1.073741824e+09)) == 0 {
		goto f
	}
	e = de
	goto b
aU:
	df = m.G33
	if a8 == 0 {
		e = df
		goto b
	}
	if base.F64_gt(s, float64(-1.073741824e+09)) == 0 {
		goto f
	}
	goto d
aQ:
	dL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	B = dL - dM
	goto z
aM:
	dr = m.G15
	if y != dr {
		goto aV
	}
	if f == b {
		goto d
	}
	ds = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dt = m.G15
	if ds != dt {
		goto f
	}
	bi = m.Env.PyUnicode_Compare(m, f, b)
	a = m.M
	if bi != -1 {
		goto M
	}
	du = m.Env.PyErr_Occurred(m)
	a = m.M
	if du == 0 {
		goto M
	}
	h = 0
	goto h
aN:
	dl = m.G12
	if a9 != dl {
		goto f
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+8))
	au = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(au) {
		goto aW
	}
	dm = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dn = m.G33
	if base.F64_gt(t, base.F64_convert_i32_s(dm*(1-au&3))) == 0 {
		goto d
	}
	e = dn
	goto b
aO:
	di = m.G33
	ba = 3
	ap = z & ba
	bb = ao & ba
	if uint32(bb) < uint32(ap) {
		p = di
		goto y
	}
	if uint32(ap) < uint32(bb) {
		goto q
	}
	bc = 3
	bd = int32(uint32(z) >> (uint(bc) % 32))
	be = (bd - int32(uint32(ao)>>(uint(bc)%32))) * (1 - ap)
	if be != 0 {
		br = be
		goto L
	}
	A = bd
	goto aP
aW:
	if uint64(base.I64_reinterpret_f64(t)<<1) < 18437736874454810624 {
		goto aX
	}
	do = m.G33
	if base.F64_gt(t, float64(0)) == 0 {
		goto d
	}
	e = do
	goto b
aX:
	bh = au & 3
	if base.F64_ge(t, float64(0)) == 0 {
		goto aY
	}
	dp = m.G33
	if 1 < uint32(bh) {
		e = dp
		goto b
	}
	if base.F64_lt(t, float64(1.073741824e+09)) != 0 {
		goto d
	}
	goto f
aY:
	if bh == 0 {
		goto d
	}
	dq = m.G33
	if base.F64_gt(t, float64(-1.073741824e+09)) == 0 {
		goto f
	}
	e = dq
	goto b
aV:
	dx = m.G17
	if y != dx {
		goto aZ
	}
	if f == b {
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dy = m.G17
	if bk != dy {
		goto a0
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)+8))
	av = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if K < av {
		goto a1
	}
	L = av
a2:
	if L != 0 {
		goto a3
	}
	dz = m.G33
	if K != 0 {
		goto d
	}
	e = dz
	goto b
M:
	dv = m.G34
	dw = m.G33
	if bi < 0 {
		goto a4
	}
	bj = dv
a5:
	e = bj
	goto b
a4:
	bj = dw
	goto a5
aZ:
	dG = m.G25
	if y != dG {
		goto f
	}
	if f == b {
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dH = m.G25
	if bn != dH {
		goto a6
	}
	dI = Fn11740(m, f, b)
	a = m.M
	e = dI
	goto b
a0:
	dE = m.G25
	if bk != dE {
		goto f
	}
	dF = Fn11739(m, f, b)
	a = m.M
	e = dF
	goto b
a3:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	aw = dA - dB
	if L < 2 {
		N = aw
		goto N
	}
	if aw != 0 {
		N = aw
		goto N
	}
	bl = 16
	dC = m.Env.Memcmp(m, f+bl, b+bl, L)
	a = m.M
	N = dC
N:
	dD = m.G33
	if N != 0 {
		goto a7
	}
	bm = K - av
a8:
	if bm < 0 {
		e = dD
		goto b
	}
	goto d
a1:
	L = K
	goto a2
a7:
	bm = N
	goto a8
a6:
	dJ = m.G17
	if bn != dJ {
		goto f
	}
	dK = Fn11741(m, f, b)
	a = m.M
	e = dK
	goto b
aK:
	bq = 0 - B
	goto aL
i:
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bS {
		k = j
		i = c
		goto u
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bT
	if bT != 0 {
		k = j
		i = c
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	k = j
	i = c
	goto u
O:
	if 1073741823 < ay {
		j = Q
		goto i
	}
	bR = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bR
	if bR != 0 {
		j = Q
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = Q
	goto i
A:
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	Q = d
	ay = P
	goto O
Z:
	ec = m.G11
	if bt != ec {
		goto a9
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ed = m.G11
	if ax != ed {
		goto ba
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(bE) {
		goto bb
	}
	bF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(bF) {
		goto P
	}
	ee = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bG = ee * (1 - bF&3)
	if bG != 0 {
		goto bc
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	if bH <= 1073741823 {
		goto bd
	}
	j = d
	goto i
aa:
	dT = m.G11
	if O != dT {
		goto be
	}
	bu = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(bu) {
		goto bf
	}
	dU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bv = dU * (1 - bu&3)
	if bv != 0 {
		goto bg
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	if bw <= 1073741823 {
		goto bh
	}
	j = d
	goto i
be:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(O)+87)))
	if dX&1 == 0 {
		goto B
	}
	dY = m.G12
	bx = *(*int32)(unsafe.Add(a, uint32(dY)+48))
	if bx == 0 {
		goto B
	}
	by = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	if by == 0 {
		goto B
	}
	dZ = m.T0[by].(func(*base.Module, int32, int32) int32)(m, d, e)
	a = m.M
	g = dZ
	goto g
C:
	eM = *(*float64)(unsafe.Add(a, uint32(d)+8))
	dW = m.Env.PyFloat_FromDouble(m, base.F64_sub(eM, az))
	a = m.M
	g = dW
	goto g
bg:
	az = base.F64_convert_i32_s(bv)
	goto C
bf:
	b8 = m.Env.PyLong_AsDouble(m, e)
	a = m.M
	if base.F64_ne(b8, float64(-1)) != 0 {
		az = b8
		goto C
	}
	dV = m.Env.PyErr_Occurred(m)
	a = m.M
	if dV == 0 {
		az = float64(-1)
		goto C
	}
	h = e
	goto h
bh:
	P = bw + 1
	goto A
B:
	bz = *(*int32)(unsafe.Add(a, uint32(O)+48))
	if bz == 0 {
		goto r
	}
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	if bA == 0 {
		goto r
	}
	d0 = m.G43
	bB = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, d, e)
	a = m.M
	if d0 != bB {
		g = bB
		goto g
	}
	d1 = m.G43
	bC = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < bC {
		goto r
	}
	d2 = m.G43
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = bD
	if bD != 0 {
		goto r
	}
	d3 = m.G43
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 45
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+12))
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d7
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d5
	d8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 88
	d9 = m.G26
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_Format(m, ea, d8+98797, c)
	a = m.M
	h = e
	goto h
D:
	eN = *(*float64)(unsafe.Add(a, uint32(e)+8))
	eA = m.Env.PyFloat_FromDouble(m, base.F64_sub(aA, eN))
	a = m.M
	g = eA
	goto g
a9:
	ez = m.Env.PyNumber_Subtract(m, d, e)
	a = m.M
	g = ez
	goto g
E:
	bM = *(*int32)(unsafe.Add(a, uint32(ax)+48))
	if bM == 0 {
		goto s
	}
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	if bN == 0 {
		goto s
	}
	en = m.G43
	bO = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, d, e)
	a = m.M
	if en != bO {
		g = bO
		goto g
	}
	eo = m.G43
	bP = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < bP {
		goto s
	}
	ep = m.G43
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = bQ
	if bQ != 0 {
		goto s
	}
	eq = m.G43
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 45
	er = *(*int32)(unsafe.Add(a, uint32(e)+4))
	es = *(*int32)(unsafe.Add(a, uint32(er)+12))
	et = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(et)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = eu
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = es
	ev = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 88
	ew = m.G26
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_Format(m, ex, ev+98797, c+16)
	a = m.M
	h = e
	goto h
ba:
	ek = m.G12
	if ax != ek {
		goto E
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(bL) {
		goto bi
	}
	el = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aA = base.F64_convert_i32_s(el * (1 - bL&3))
	goto D
P:
	ei = m.G11
	bJ = *(*int32)(unsafe.Add(a, uint32(ei)+48))
	if bJ == 0 {
		goto E
	}
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	if bK == 0 {
		goto E
	}
	ej = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, d, e)
	a = m.M
	g = ej
	goto g
bb:
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if eh&1 == 0 {
		goto P
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	if bI <= 1073741823 {
		goto bj
	}
	j = d
	goto i
bc:
	ef = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eg = m.Env.PyLong_FromSsize_t(m, ef*(1-bE&3)-bG)
	a = m.M
	g = eg
	goto g
bd:
	P = bH + 1
	goto A
bj:
	P = bI + 1
	goto A
bi:
	b9 = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(b9, float64(-1)) != 0 {
		aA = b9
		goto D
	}
	em = m.Env.PyErr_Occurred(m)
	a = m.M
	if em == 0 {
		aA = float64(-1)
		goto D
	}
	h = e
	goto h
ab:
	eB = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = g
	ay = eB
	goto O
}
