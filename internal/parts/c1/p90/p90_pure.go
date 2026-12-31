//go:build !arm64 && !amd64

package p90

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p89"
	"unsafe"
)

func Fn531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ + 91163
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aJ + 107070
	ek = m.G16
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_Format(m, el, aJ+106450, b)
	a = m.M
a:
	bH = m.G1
	Fn277(m, bH+91100, 1074, bH+2009)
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
	Fn277(m, dY+91100, U, dY+2009)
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
	ec = Fn411(m, l3, l1+l2<<2, b+64, bb, b+60, l2, a9, eb+91163, bb)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aH + 91163
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aH + 107070
	ed = m.G16
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_Format(m, ee, aH+106450, b+32)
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
	Fn277(m, dV+91100, a5, dV+2009)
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
	Fn277(m, b7+91100, 1075, b7+2009)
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
	eu = m.G20
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_GivenExceptionMatches(m, bM, ev)
	a = m.M
	if ew == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	bN = Fn278(m, bc)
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
	f = Fn261(m, ac, bV, bU, bW)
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
	eF = m.G20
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
	b6 = Fn278(m, bg)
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
	eZ = m.G20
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
	cI = Fn278(m, bk)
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
	e4 = m.G20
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
	cM = Fn278(m, bl)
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
	l = Fn261(m, ah, cV, cU, cW)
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
func Fn1101(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ba, dB, b, dC, ar, as, bb, at, dD, dE, r, aa, dF, dG, dH, ab int32
	var bc, h, bd, be, dI, au, dJ, B, bf, ac, dK, dL, dM, bg, bh, bi int32
	var dN, dO, dP, bj, k, dQ, dR, av, aw, bk, bl, bm, bn, C, bo, v int32
	var bp, dS, dT, c, bq, br, bs, bt, bu, dU, dV, bv, bw, ad, bx, dW int32
	var ax, ae, by, dX, bz, ay, bA, bB, D, dY, dZ, d0, d1, az, bC, bD int32
	var bE, d2, d3, d4, af, bF, ag, bG, aA, bH, bI, bJ, aB, bK, E, F int32
	var G, bL, bM, f, bN, bO, d5, bP, d6, ah, w, d7, x, d8, H, bQ int32
	var d9, ea, bR, bS, bT, bU, bV, bW, l, g, i, bX, bY, bZ, eb, aC int32
	var ec, I, b0, b1, ed, ee, ef, b2, n, eg, eh, aD, aE, b3, b4, b5 int32
	var b6, y, J, b7, b8, ei, ej, d, b9, ca, cb, cc, cd, ce, ek, el int32
	var em, en, cf, cg, ch, eo, ci, ep, cj, eq, er, e, ck, es, aF, et int32
	var K, cl, cm, eu, ev, ew, cn, o, ex, co, ey, cp, ez, eA, p, cq int32
	var cr, cs, eB, eC, aG, aH, ct, cu, cv, cw, z, L, cx, cy, eD, eE int32
	var j, cz, cA, cB, cC, eF, eG, cD, ai, cE, eH, cF, eI, eJ, eK, aI int32
	var aj, cG, cH, cI, cJ, cK, cL, cM, eL, aJ, eM, N, cN, cO, eN, eO int32
	var eP, cP, q, eQ, eR, aK, aL, cQ, cR, cS, cT, cU, A, O, cV, ak int32
	var cW, cX, cY, cZ, c0, c1, al, c2, c3, aM, aN, c4, c5, s, t, c6 int32
	var aO, aP, aQ, c7, c8, eS, eT, eU, eV, eW, aR, aS, aT, aU, P, aV int32
	var aW, aX, aY, aZ, c9, da, a0, a1, a2, a3, a4, a5, Q, db, dc, dd int32
	var de, df, am, dg, dh, di, dj, R, S, a6, a7, a8, dk, T, dl, dm int32
	var dn, do, dp, dq, dr, a9, U, V, W, X, ds, dt, an, u, ao, du int32
	var dv, Y, ap, dw, dx, aq, dy, dz, dA, Z int32
	var eX int64
	_, _, _, _, _ = dH, dM, d1, d4, eW
	ba = 0
	dB = m.G0
	b = dB - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ba
	dC = m.G1
	eX = *(*int64)(unsafe.Add(a, uint32(dC)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eX
	if l3 == ba {
		goto y
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ar < 0 {
		goto b
	}
	if ar == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto ak
	default:
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac + 6652
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac + 107070
	dK = m.G16
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_Format(m, dL, ac+106450, b+48)
	a = m.M
b:
	dA = m.G1
	Fn780(m, dA+6625, 1581, dA+2244)
	a = m.M
	Z = 0
c:
	m.G0 = b + 128
	return Z
A:
	dw = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dw {
		goto B
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dx
	if dx != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
B:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aq == 0 {
		Z = Y
		goto c
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dy {
		Z = Y
		goto c
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dz
	if dz != 0 {
		Z = Y
		goto c
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	Z = Y
	goto c
d:
	if u == 0 {
		goto h
	}
	du = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < du {
		goto h
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dv
	if dv != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	Y = an
	ap = ao
	goto A
i:
	ds = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ds {
		an = U
		u = W
		ao = X
		goto d
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dt
	if dt != 0 {
		an = U
		u = W
		ao = X
		goto d
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	an = U
	u = W
	ao = X
	goto d
C:
	if R == 0 {
		goto j
	}
	dl = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dl {
		goto j
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dm
	if dm != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
j:
	if S == 0 {
		goto k
	}
	dn = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dn {
		goto k
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = do
	if do != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
k:
	if T == 0 {
		goto l
	}
	dp = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dp {
		goto l
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dq
	if dq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
l:
	dr = m.G1
	Fn780(m, dr+6625, dk, dr+2244)
	a = m.M
	a9 = 0
	if a6 == a9 {
		an = a9
		u = a7
		ao = a8
		goto d
	}
	U = a9
	V = a6
	W = a7
	X = a8
	goto i
D:
	di = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < di {
		goto E
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dj
	if dj != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
E:
	R = db
	S = dc
	a6 = dd
	a7 = de
	a8 = df
	dk = dg
	T = dh
	goto C
F:
	Q = 0
	if a4 == Q {
		R = a0
		S = Q
		a6 = a1
		a7 = a2
		a8 = a3
		dk = a5
		T = Q
		goto C
	}
	db = a0
	dc = Q
	dd = a1
	de = a2
	df = a3
	am = a4
	dg = a5
	dh = Q
	goto D
m:
	c9 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c9 {
		goto G
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = da
	if da != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
G:
	a0 = aU
	a1 = aW
	a2 = aX
	a3 = aV
	a4 = aY
	a5 = aZ
	goto F
n:
	aT = 0
	aU = aT
	P = c
	aV = h
	aW = aR
	aX = aT
	aY = aT
	aZ = aS
	goto m
o:
	c7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c7 {
		goto H
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c8
	if c8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	eS = Fn1035(m)
	a = m.M
	if eS != 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aO
	eT = m.G1
	eU = m.G34
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_Format(m, eV, eT+55352, b+32)
	a = m.M
am:
	a0 = w
	a1 = 0
	a2 = 0
	a3 = h
	a4 = aP
	a5 = 1593
	goto F
a:
	c6 = m.G1
	Fn780(m, c6+6625, s, c6+2244)
	a = m.M
	U = 0
	V = t
	W = g
	X = i
	goto i
p:
	s = 1594
	t = l
	goto a
I:
	if ch == 0 {
		goto e
	}
	eo = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[22])))
	ep = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ep)+72))
	if cj == 0 {
		goto an
	}
	eq = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, d, ci)
	a = m.M
	e = eq
ao:
	if e != 0 {
		goto ap
	}
	s = 1596
	t = d
	goto a
q:
	cg = m.G1
	Fn780(m, cg+6625, 1593, cg+2244)
	a = m.M
	Y = 0
	ap = h
	goto A
r:
	dQ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dR = m.G32
	if dQ == dR {
		goto aq
	}
	C = k
	bo = b + 116
	v = 0
	bp = -2147483646
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	dS = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dT
	c = Fn772(m, C, bo, bp)
	a = m.M
	if v == 0 {
		goto s
	}
	bq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bq {
		goto s
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = br
	if br != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	bs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bs {
		goto J
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bt
	if bt != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
J:
	if c == 0 {
		goto q
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dU = m.G13
	if bu == dU {
		goto as
	}
	dV = m.G11
	if bu != dV {
		goto at
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bv != 3 {
		D = bv
		goto K
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bx {
		ax = bw
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bx + 1
	dW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ax = dW
au:
	ae = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	by = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < by {
		bz = ax
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = by + 1
	dX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bz = dX
av:
	ay = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(ay)))
	if bA <= 1073741823 {
		bI = ad
		bJ = bA
		aB = ay
		bK = ae
		goto L
	}
	E = ad
	F = ay
	G = ae
M:
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bL {
		l = E
		g = F
		i = G
		goto f
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bM
	if bM == 0 {
		bT = E
		bU = c
		bV = F
		bW = G
		goto N
	}
	l = E
	g = F
	i = G
f:
	bX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bX {
		goto O
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bY
	if bY != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
O:
	bZ = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[19])))
	aC = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[23])))
	ec = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, eb, aC, ec)
	a = m.M
	if I == 0 {
		goto aw
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b0 {
		n = I
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = b0 + 1
	n = I
P:
	eg = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eh = m.G32
	if eg == eh {
		goto ax
	}
	y = 0
	J = n
	b7 = b + 116
	b8 = -2147483646
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ej
	d = Fn772(m, J, b7, b8)
	a = m.M
	if y == 0 {
		goto t
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b9 {
		goto t
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ca
	if ca != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
t:
	cb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cb {
		goto Q
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cc
	if cc != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Q:
	if d == 0 {
		goto p
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cd {
		goto R
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ce
	if ce != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
R:
	ek = m.G26
	if g == ek {
		goto S
	}
	el = m.G14
	if g == el {
		goto S
	}
	em = m.G5
	if g != em {
		goto az
	}
S:
	en = m.G26
	ch = base.B2i32(g == en)
	goto I
aA:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto aB
	}
	dN = m.G20
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_GivenExceptionMatches(m, bi, dO)
	a = m.M
	if dP == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	bj = Fn783(m, au)
	a = m.M
	if bj == 0 {
		goto q
	}
	k = bj
	goto r
aC:
	if r == 0 {
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bg {
		goto b
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bh
	if bh != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto b
u:
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bd {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bd + 1
aD:
	be = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[19])))
	au = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[20])))
	dJ = *(*int32)(unsafe.Add(a, uint32(au)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, dI, au, dJ)
	a = m.M
	if B == 0 {
		goto aA
	}
	bf = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bf {
		k = B
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bf + 1
	k = B
	goto r
y:
	if l2 != 1 {
		goto al
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bc {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bc + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab
	h = ab
	goto u
z:
	at = 0
	dD = m.G1
	dE = Fn927(m, l3, l1+l2<<2, b+112, at, b+108, l2, ar, dD+6652, at)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if dE < at {
		goto aC
	}
	if l2 != 0 {
		h = r
		goto u
	}
	if r != 0 {
		h = r
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aa + 6652
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aa + 107070
	dF = m.G16
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_Format(m, dG, aa+106450, b+80)
	a = m.M
	goto b
ak:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	bb = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bb {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bb + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = as
	goto z
aq:
	av = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bk {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bk + 1
aG:
	bl = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bl {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bl + 1
aH:
	bm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bm {
		goto T
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bn
	if bn != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
T:
	C = av
	bo = b + 112
	v = aw
	bp = 3
	goto ar
N:
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	l = bT
	g = bV
	i = bW
	goto f
aI:
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bN {
		goto U
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bO
	if bO != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	d5 = m.G1
	bP = 0
	d6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(d6)+112))
	w = m.T0[ah].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if w != 0 {
		goto aJ
	}
	aO = d5 + 29262
	aP = bP
	aQ = 0
	goto o
V:
	aR = 0
	aS = 1593
	goto n
at:
	f = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if f != 0 {
		goto aI
	}
	goto V
L:
	*(*int32)(unsafe.Add(a, uint32(aB))) = bJ + 1
	E = bI
	F = aB
	G = bK
	goto M
aK:
	af = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bF {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bF + 1
aL:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bG {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bG + 1
aM:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bH = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741824 <= bH {
		E = af
		F = aA
		G = ag
		goto M
	}
	bI = af
	bJ = bH
	aB = aA
	bK = ag
	goto L
K:
	if D < 4 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	dY = m.G1
	dZ = m.G34
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_Format(m, d0, dY+106534, b)
	a = m.M
	goto V
as:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bB == 3 {
		goto aK
	}
	D = bB
	goto K
aN:
	az = 0
	bC = 1593
	if D < az {
		aR = az
		aS = bC
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	bD = m.G1
	if D == 1 {
		goto aO
	}
	bE = 29262
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bD + bE
	d2 = m.G34
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_Format(m, d3, bD+55352, b+16)
	a = m.M
	aR = az
	aS = bC
	goto n
aO:
	bE = 107070
	goto aP
aJ:
	d7 = m.G1
	x = m.T0[ah].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if x == 0 {
		aO = d7 + 107070
		aP = bP
		aQ = 1
		goto o
	}
	d8 = m.G1
	H = m.T0[ah].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if H == 0 {
		aO = d8 + 29262
		aP = x
		aQ = 2
		goto o
	}
	bQ = 0
	d9 = m.T0[ah].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	ea = Fn1038(m, d9, 3)
	a = m.M
	if !(bQ <= ea) {
		db = w
		dc = H
		dd = bQ
		de = 0
		df = h
		am = x
		dg = 1593
		dh = f
		goto D
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bR {
		l = w
		g = H
		i = x
		goto f
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bS
	if bS != 0 {
		l = w
		g = H
		i = x
		goto f
	}
	bT = w
	bU = f
	bV = H
	bW = x
	goto N
aw:
	b1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b1 == 0 {
		goto aQ
	}
	ed = m.G20
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_GivenExceptionMatches(m, b1, ee)
	a = m.M
	if ef == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	b2 = Fn783(m, aC)
	a = m.M
	if b2 == 0 {
		goto p
	}
	n = b2
	goto P
ax:
	aD = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(n)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < b3 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = b3 + 1
aR:
	b4 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < b4 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = b4 + 1
aS:
	b5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b5 {
		goto W
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b6
	if b6 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
W:
	y = aE
	J = aD
	b7 = b + 112
	b8 = 3
	goto ay
az:
	cf = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= cf {
		ch = cf
		goto I
	}
	s = 1595
	t = d
	goto a
X:
	c5 = 0
	aU = c5
	P = e
	aV = i
	aW = d
	aX = g
	aY = c5
	aZ = c4
	goto m
Y:
	c4 = 1596
	goto X
v:
	aU = aM
	P = e
	aV = i
	aW = d
	aX = g
	aY = aN
	aZ = cq
	goto m
e:
	cM = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[19])))
	aJ = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[25])))
	eM = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, eL, aJ, eM)
	a = m.M
	if N == 0 {
		goto aT
	}
	cN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cN {
		q = N
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cN + 1
	q = N
Z:
	eQ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eR = m.G32
	if eQ == eR {
		goto aU
	}
	cU = b + 116
	A = 0
	O = q
	cV = -2147483647
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	ak = Fn772(m, O, cU, cV)
	a = m.M
	if A == 0 {
		goto w
	}
	cW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cW {
		goto w
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cX
	if cX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
w:
	cY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cY {
		goto aa
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cZ
	if cZ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aa:
	if ak != 0 {
		goto aW
	}
	s = 1598
	t = d
	goto a
an:
	er = m.Env.PyObject_GetAttr(m, d, ci)
	a = m.M
	e = er
	goto ao
ap:
	ck = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[19])))
	aF = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[26])))
	et = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, es, aF, et)
	a = m.M
	if K == 0 {
		goto aX
	}
	cl = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cl {
		o = K
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cl + 1
	o = K
ab:
	ex = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[27])))
	ey = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(ey)+72))
	if cp == 0 {
		goto aY
	}
	ez = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, o, co)
	a = m.M
	p = ez
aZ:
	cq = 1596
	if p != 0 {
		goto a0
	}
	aM = o
	aN = 0
	goto v
aX:
	cm = m.Env.PyErr_Occurred(m)
	a = m.M
	if cm == 0 {
		goto a1
	}
	eu = m.G20
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_GivenExceptionMatches(m, cm, ev)
	a = m.M
	if ew == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a1:
	cn = Fn783(m, aF)
	a = m.M
	if cn == 0 {
		goto Y
	}
	o = cn
	goto ab
aY:
	eA = m.Env.PyObject_GetAttr(m, o, co)
	a = m.M
	p = eA
	goto aZ
a0:
	cr = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cr {
		goto ac
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cs
	if cs != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ac:
	eB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eC = m.G32
	if eB == eC {
		goto a2
	}
	z = 0
	L = p
	cx = b + 116
	cy = -2147483647
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = z
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eE
	j = Fn772(m, L, cx, cy)
	a = m.M
	if z == 0 {
		goto x
	}
	cz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cz {
		goto x
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cA
	if cA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
x:
	cB = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cB {
		goto ad
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cC
	if cC != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ad:
	if j == 0 {
		c4 = cq
		goto X
	}
	eF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eG = m.G11
	if eF != eG {
		goto a4
	}
	cD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cD <= ai {
		goto ae
	}
	if ai <= cD>>1 {
		goto ae
	}
	cE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cE {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cE + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ai + 1
	eH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(eH+ai<<2))) = j
g:
	cI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cI {
		goto af
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cJ
	if cJ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
af:
	cK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cK {
		goto e
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cL
	if cL != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto e
a2:
	aG = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ct {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = ct + 1
a6:
	cu = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cu {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cu + 1
a7:
	cv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cv {
		goto ag
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cw
	if cw != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ag:
	z = aH
	L = aG
	cx = b + 112
	cy = 2
	goto a3
a4:
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	aI = 0
	aj = m.Env.PyObject_VectorcallMethod(m, eK, b+112, int32(-2147483646), aI)
	a = m.M
	if aj == aI {
		aM = aI
		aN = j
		goto v
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cG {
		goto g
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cH
	if cH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	goto g
ae:
	cF = 0
	eI = m.Env.PyList_Append(m, e, j)
	a = m.M
	if eI < cF {
		aM = cF
		aN = j
		goto v
	}
	goto g
aT:
	cO = m.Env.PyErr_Occurred(m)
	a = m.M
	if cO == 0 {
		goto ah
	}
	eN = m.G20
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = m.Env.PyErr_GivenExceptionMatches(m, cO, eO)
	a = m.M
	if eP != 0 {
		goto a8
	}
	s = 1598
	t = d
	goto a
ah:
	cP = Fn783(m, aJ)
	a = m.M
	if cP != 0 {
		q = cP
		goto Z
	}
	s = 1598
	t = d
	goto a
a8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
aU:
	aK = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cQ {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cQ + 1
a9:
	cR = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cR {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cR + 1
ba:
	cS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cS {
		goto ai
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cT
	if cT != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ai:
	cU = b + 112
	A = aL
	O = aK
	cV = 2
	goto aV
aW:
	c0 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c0 {
		goto aj
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = c1
	if c1 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aj:
	al = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if al == 0 {
		s = 1599
		t = d
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c2 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c2 + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = d
	c3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c3 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = c3 + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(al)+20)) = i
	U = al
	V = d
	W = g
	X = i
	goto i
}
func Fn1712(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, dt, b, h, a3, a4, k, a5, a6, a7, du, aI, aJ, a8, aK, a9 int32
	var ba, bb, dv, dw, bc, aL, aM, bd, dx, be, bf, aN, T, U, dy, dz int32
	var dA, dB, bg, aO, bh, aP, bi, an, dC, dD, dE, d, bj, e, bk, dF int32
	var dG, s, bl, bm, dH, bn, dI, bo, dJ, dK, D, bp, bq, br, bs, dL int32
	var bt, dM, bu, dN, dO, l, bv, bw, bx, by, dP, dQ, dR, dS, g, bz int32
	var bA, E, bB, n, bC, bD, t, bE, bF, bG, dT, bH, dU, dV, bI, bJ int32
	var Y, dW, bK, ao, bL, bM, bN, bO, aQ, bP, bQ, bR, aR, dX, dY, c int32
	var bS, bT, dZ, bU, d0, bV, d1, d2, F, bW, bX, bY, d3, ap, d4, aq int32
	var d5, d6, o, bZ, b0, b1, b2, d7, d8, d9, ea, f, b3, b4, Z, aa int32
	var G, b5, b6, j, b7, b8, p, eb, b9, ec, ed, ca, cb, cc, ee, cd int32
	var ce, cf, cg, ch, ci, ef, eg, eh, cj, ar, ck, cl, cm, cn, co, cp int32
	var ei, ej, H, aS, ek, el, cq, cr, cs, em, ct, en, cu, eo, ep, u int32
	var cv, eq, er, ab, es, et, eu, ev, ac, ew, ex, cw, cx, ey, ez, eA int32
	var eB, eC, i, cy, cz, I, cA, w, cB, cC, J, eD, cD, aT, eE, eF int32
	var cE, eG, eH, eI, eJ, cF, as, cG, cH, cI, cJ, cK, cL, cM, at, eK int32
	var eL, ad, cN, cO, x, au, av, cP, cQ, aw, cR, cS, ae, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, cT, cU, cV, cW, cX, v, y, z, A, B int32
	var C, cY, cZ, K, L, N, O, P, c0, c1, af, ag, ah, ai, ax, ay int32
	var az, aA, c2, c3, aj, ak, al, V, W, X, c4, c5, aB, aC, c6, q int32
	var r, c7, c8, c9, da, Q, aD, db, dc, aE, dd, de, df, dg, dh, di int32
	var dj, am, aF, eM, eN, eO, aG, dk, dl, aH, dm, dn, do, dp, dq, dr int32
	var ds, R int32
	var eP int64
	_, _ = dE, eO
	S = 0
	dt = m.G0
	b = dt - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == S {
		R = S
		goto c
	}
	a3 = 2
	if a3 < l2 {
		goto ai
	}
	a4 = a3
aj:
	k = m.Env.PyTuple_FromArray(m, l1+8, a4+-2)
	a = m.M
	if k != 0 {
		goto ak
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a5 {
		R = S
		goto c
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a6
	if a6 == 0 {
		dj = S
		goto x
	}
	R = S
c:
	m.G0 = b + 96
	return R
e:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aH == 0 {
		goto q
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dm {
		goto q
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dn
	if dn != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
q:
	do = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741824 <= do {
		goto y
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dp
	if dp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	dq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dq {
		goto z
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dr
	if dr != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	ds = m.G1
	Fn1659(m, ds+10087, 17, ds+2352)
	a = m.M
	R = S
	goto c
r:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aG == 0 {
		goto e
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dk {
		goto e
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dl
	if dl != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	aF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aF + 10123
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aF + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aF + 29262
	eM = m.G16
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_Format(m, eN, aF+106450, b+48)
	a = m.M
	goto r
al:
	am = U + 2
	goto f
am:
	am = U + 3
	goto f
x:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	R = dj
	goto c
ak:
	a7 = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = du
	eP = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eP
	if l3 == 0 {
		goto A
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aI < 0 {
		goto r
	}
	if aI == 0 {
		goto A
	}
	switch l2 {
	case 0:
		goto an
	case 1:
		goto ao
	default:
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < a8 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = a8 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aJ
ao:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < a9 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = a9 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aK
an:
	ba = 2
	if l2 < ba {
		goto ar
	}
	bb = ba
as:
	dv = m.G1
	dw = Fn1705(m, l3, l1+l2<<2, b+72, h, b+88, bb, aI, dv+10123, 1)
	a = m.M
	if dw < 0 {
		goto r
	}
	if 1 < l2 {
		goto j
	}
	bc = (2 - l2) & 3
	if bc == 0 {
		aN = l2
		goto at
	}
	aL = b + 88 + l2<<2
	aM = l2
	bd = bc
au:
	dx = *(*int32)(unsafe.Add(a, uint32(aL)))
	if dx == 0 {
		am = aM
		goto f
	}
	be = aM + 1
	bf = bd + -1
	if bf != 0 {
		aL = aL + 4
		aM = be
		bd = bf
		goto au
	}
	aN = be
at:
	if uint32(l2+1) < 3 {
		goto j
	}
	T = b + 88 + aN<<2
	U = aN
av:
	dy = *(*int32)(unsafe.Add(a, uint32(T)))
	if dy == 0 {
		am = U
		goto f
	}
	dz = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if dz != 0 {
		goto aw
	}
	am = U + 1
	goto f
ai:
	a4 = l2
	goto aj
j:
	d = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bj {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bj + 1
ax:
	e = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bk
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	s = m.Env.PyObject_VectorcallMethod(m, dG, b+72, int32(-2147483647), bk)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bl {
		goto B
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bm
	if bm != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	if s == 0 {
		goto ay
	}
	dH = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[33])))
	dI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(dI)+72))
	if bo == 0 {
		goto az
	}
	dJ = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, e, bn)
	a = m.M
	D = dJ
aA:
	if D != 0 {
		goto aB
	}
	au = 19
	av = 0
s:
	cP = m.G1
	Fn1659(m, cP+10087, au, cP+2352)
	a = m.M
	q = 0
	r = av
d:
	c7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c7 {
		goto C
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c8
	if c8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	if r == 0 {
		Q = q
		goto k
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c9 {
		Q = q
		goto k
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = da
	if da != 0 {
		Q = q
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	Q = q
k:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aD == 0 {
		goto t
	}
	db = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < db {
		goto t
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dc
	if dc != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
t:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aE == 0 {
		goto u
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dd {
		goto u
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = de
	if de != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
u:
	df = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741824 <= df {
		goto D
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dg
	if dg != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	dh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dh {
		R = Q
		goto c
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = di
	if di != 0 {
		R = Q
		goto c
	}
	dj = Q
	goto x
A:
	if l2 < 2 {
		goto aC
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	bh = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bh {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bh + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bi {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bi + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aP
	goto j
ar:
	bb = l2
	goto as
aw:
	dA = *(*int32)(unsafe.Add(a, uint32(T+8)))
	if dA == 0 {
		goto al
	}
	dB = *(*int32)(unsafe.Add(a, uint32(T+12)))
	if dB == 0 {
		goto am
	}
	bg = U + 4
	if bg != 2 {
		T = T + 16
		U = bg
		goto av
	}
	goto j
aC:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = an + 10123
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an + 29262
	dC = m.G16
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_Format(m, dD, an+106450, b)
	a = m.M
	goto e
l:
	c6 = m.G1
	Fn1659(m, c6+10087, aB, c6+2352)
	a = m.M
	q = 0
	r = aC
	goto d
m:
	c4 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < c4 {
		aB = V
		aC = X
		goto l
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = c5
	if c5 != 0 {
		aB = V
		aC = X
		goto l
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	aB = V
	aC = X
	goto l
n:
	if ak == 0 {
		aB = aj
		aC = al
		goto l
	}
	V = aj
	W = ak
	X = al
	goto m
E:
	c2 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < c2 {
		aj = ax
		ak = ay
		al = az
		goto n
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = c3
	if c3 != 0 {
		aj = ax
		ak = ay
		al = az
		goto n
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	aj = ax
	ak = ay
	al = az
	goto n
o:
	if ai == 0 {
		aj = af
		ak = ag
		al = ah
		goto n
	}
	ax = af
	ay = ag
	az = ah
	aA = ai
	goto E
g:
	c0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c0 {
		af = K
		ag = N
		ah = O
		ai = P
		goto o
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = c1
	if c1 != 0 {
		af = K
		ag = N
		ah = O
		ai = P
		goto o
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	af = K
	ag = N
	ah = O
	ai = P
	goto o
b:
	cY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cY {
		goto F
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cZ
	if cZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	if z == 0 {
		af = y
		ag = A
		ah = B
		ai = C
		goto o
	}
	K = y
	L = z
	N = A
	O = B
	P = C
	goto g
G:
	cX = 0
	v = cT
	y = cU
	z = cV
	A = cX
	B = cX
	C = cW
	goto b
v:
	cT = a0
	cU = a1
	cV = a2
	cW = 0
	goto G
H:
	cT = t
	cU = 20
	cV = g
	cW = n
	goto G
w:
	v = aU
	y = aV
	z = aW
	A = aX
	B = aZ
	C = aY
	goto b
h:
	q = ae
	r = c
	goto d
I:
	K = cR
	L = cS
	N = 0
	O = c
	P = aS
	goto g
p:
	K = aw
	L = J
	N = i
	O = c
	P = w
	goto g
ay:
	cQ = m.G1
	Fn1659(m, cQ+10087, 18, cQ+2352)
	a = m.M
	Q = 0
	goto k
az:
	dK = m.Env.PyObject_GetAttr(m, e, bn)
	a = m.M
	D = dK
	goto aA
aB:
	bp = 0
	bq = m.Env.PySequence_Contains(m, D, s)
	a = m.M
	if !(bp <= bq) {
		a0 = D
		a1 = 19
		a2 = bp
		goto v
	}
	br = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < br {
		goto J
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bs
	if bs != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
J:
	if bq != 1 {
		goto aF
	}
	dL = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[33])))
	dM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dM)+72))
	if bu == 0 {
		goto aG
	}
	dN = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, e, bt)
	a = m.M
	l = dN
aH:
	if l != 0 {
		goto aI
	}
	au = 20
	av = 0
	goto s
a:
	au = x
	av = c
	goto s
aJ:
	if aq == 0 {
		goto aK
	}
	ei = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, e, ap)
	a = m.M
	H = ei
aL:
	if H != 0 {
		goto aM
	}
	x = 24
	goto a
K:
	ck = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ck {
		goto L
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cl
	if cl != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	cm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cm {
		goto M
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cn
	if cn != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	co = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < co {
		ae = ar
		goto h
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cp
	if cp != 0 {
		ae = ar
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	ae = ar
	goto h
aN:
	cj = m.Env.PyObject_Call(m, f, j, p)
	a = m.M
	if cj == 0 {
		aU = f
		aV = Z
		aW = aa
		aX = p
		aY = j
		aZ = c
		goto w
	}
	ar = cj
	goto K
N:
	ef = m.G1
	eg = m.G24
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	m.Env.PyErr_SetString(m, eh, ef+53042)
	a = m.M
	aU = cd
	aV = ce
	aW = cf
	aX = cg
	aY = ch
	aZ = ci
	goto w
aF:
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bR {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bR + 1
aO:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aR
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	c = m.Env.PyObject_VectorcallMethod(m, dY, b+72, int32(-2147483647), aR)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bS {
		goto O
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bT
	if bT != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	if c != 0 {
		goto aP
	}
	au = 21
	av = aR
	goto s
aG:
	dO = m.Env.PyObject_GetAttr(m, e, bt)
	a = m.M
	l = dO
	goto aH
aI:
	bv = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+52))
	bx = *(*int32)(unsafe.Add(a, uint32(bv)+56))
	if bx == 0 {
		goto P
	}
	by = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	if by == 0 {
		goto P
	}
	dP = m.T0[by].(func(*base.Module, int32, int32) int32)(m, l, s)
	a = m.M
	g = dP
Q:
	if g != 0 {
		goto aQ
	}
	a0 = l
	a1 = 20
	a2 = 0
	goto v
P:
	if bw == 0 {
		goto aR
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	if dQ != 0 {
		dR = Fn1713(m, l, s)
		a = m.M
		g = dR
		goto Q
	}
aR:
	dS = Fn1714(m, l, s)
	a = m.M
	g = dS
	goto Q
aQ:
	bz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bz {
		goto R
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bA
	if bA != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
R:
	E = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if E != 0 {
		goto aS
	}
	bE = 20
	bF = 0
aT:
	bG = 0
	K = bE
	L = g
	N = bG
	O = bG
	P = bF
	goto g
aU:
	dT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dT)+64))
	if bH == 0 {
		goto aV
	}
	dU = m.G1
	dV = m.Env.Py_EnterRecursiveCall(m, dU+14230)
	a = m.M
	if dV != 0 {
		goto H
	}
	bI = m.T0[bH].(func(*base.Module, int32, int32, int32) int32)(m, g, n, t)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bI != 0 {
		ao = bI
		goto S
	}
	bJ = 20
	Y = 0
	dW = m.Env.PyErr_Occurred(m)
	a = m.M
	if dW == Y {
		cd = t
		ce = bJ
		cf = g
		cg = Y
		ch = n
		ci = Y
		goto N
	}
	v = t
	y = bJ
	z = g
	A = Y
	B = Y
	C = n
	goto b
aS:
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bB {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bB + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = d
	n = m.Env.PyNumber_Add(m, E, k)
	a = m.M
	if n == 0 {
		a0 = E
		a1 = 20
		a2 = g
		goto v
	}
	bC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bC {
		goto T
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bD
	if bD != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
T:
	t = m.Env.PyDict_Copy(m, h)
	a = m.M
	if t != 0 {
		goto aU
	}
	bE = 20
	bF = n
	goto aT
S:
	bL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bL {
		goto U
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bM
	if bM != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
U:
	bN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bN {
		goto V
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bO
	if bO != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
V:
	aQ = 0
	bP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bP {
		q = ao
		r = aQ
		goto d
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bQ
	if bQ != 0 {
		q = ao
		r = aQ
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	q = ao
	r = aQ
	goto d
aV:
	bK = m.Env.PyObject_Call(m, g, n, t)
	a = m.M
	if bK == 0 {
		goto H
	}
	ao = bK
	goto S
aP:
	dZ = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[33])))
	d0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(d0)+72))
	if bV == 0 {
		goto aX
	}
	d1 = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, e, bU)
	a = m.M
	F = d1
aY:
	if F != 0 {
		goto aZ
	}
	x = 22
	goto a
aX:
	d2 = m.Env.PyObject_GetAttr(m, e, bU)
	a = m.M
	F = d2
	goto aY
aZ:
	bW = m.Env.PySequence_Contains(m, F, c)
	a = m.M
	if !(0 <= bW) {
		V = 22
		W = F
		X = c
		goto m
	}
	bX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bX {
		goto W
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bY
	if bY != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
W:
	d3 = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[33])))
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(d4)+72))
	if bW != 1 {
		goto aJ
	}
	if aq == 0 {
		goto a0
	}
	d5 = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, e, ap)
	a = m.M
	o = d5
a1:
	if o != 0 {
		goto a2
	}
	x = 23
	goto a
a0:
	d6 = m.Env.PyObject_GetAttr(m, e, ap)
	a = m.M
	o = d6
	goto a1
a2:
	bZ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+52))
	b1 = *(*int32)(unsafe.Add(a, uint32(bZ)+56))
	if b1 == 0 {
		goto X
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	if b2 == 0 {
		goto X
	}
	d7 = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, o, c)
	a = m.M
	f = d7
Y:
	if f != 0 {
		goto a3
	}
	V = 23
	W = o
	X = c
	goto m
X:
	if b0 == 0 {
		goto a4
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	if d8 != 0 {
		d9 = Fn1713(m, o, c)
		a = m.M
		f = d9
		goto Y
	}
a4:
	ea = Fn1714(m, o, c)
	a = m.M
	f = ea
	goto Y
a3:
	b3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b3 {
		goto Z
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b4
	if b4 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Z:
	Z = 23
	aa = 0
	G = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if G == 0 {
		b5 = 0
		v = f
		y = Z
		z = aa
		A = b5
		B = c
		C = b5
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b6 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b6 + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = d
	j = m.Env.PyNumber_Add(m, G, k)
	a = m.M
	if j == 0 {
		v = f
		y = Z
		z = aa
		A = G
		B = c
		C = 0
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b7 {
		goto aa
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b8
	if b8 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aa:
	p = m.Env.PyDict_Copy(m, h)
	a = m.M
	if p == 0 {
		v = f
		y = Z
		z = aa
		A = 0
		B = c
		C = j
		goto b
	}
	eb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(eb)+64))
	if b9 == 0 {
		goto aN
	}
	ec = m.G1
	ed = m.Env.Py_EnterRecursiveCall(m, ec+14230)
	a = m.M
	if ed != 0 {
		aU = f
		aV = Z
		aW = aa
		aX = p
		aY = j
		aZ = c
		goto w
	}
	ca = m.T0[b9].(func(*base.Module, int32, int32, int32) int32)(m, f, j, p)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ca != 0 {
		ar = ca
		goto K
	}
	cb = 23
	cc = 0
	ee = m.Env.PyErr_Occurred(m)
	a = m.M
	if ee != 0 {
		v = f
		y = cb
		z = cc
		A = p
		B = c
		C = j
		goto b
	}
	cd = f
	ce = cb
	cf = cc
	cg = p
	ch = j
	ci = c
	goto N
aK:
	ej = m.Env.PyObject_GetAttr(m, e, ap)
	a = m.M
	H = ej
	goto aL
aM:
	aS = 0
	ek = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[35])))
	cq = m.Env.PySequence_Contains(m, H, el)
	a = m.M
	if !(aS <= cq) {
		cR = 24
		cS = H
		goto I
	}
	cr = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cr {
		goto ab
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cs
	if cs != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ab:
	if cq != 1 {
		goto a6
	}
	em = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[33])))
	en = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(en)+72))
	if cu == 0 {
		goto a7
	}
	eo = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, e, ct)
	a = m.M
	u = eo
a8:
	if u != 0 {
		goto a9
	}
	x = 25
	goto a
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cM
	at = 26
	eK = m.G21
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	ad = Fn1658(m, eL, b+76, -2147483647)
	a = m.M
	if ad == cM {
		x = at
		goto a
	}
	Fn1715(m, ad, 0)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cN {
		x = at
		goto a
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cO
	if cO != 0 {
		x = at
		goto a
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	x = at
	goto a
a7:
	ep = m.Env.PyObject_GetAttr(m, e, ct)
	a = m.M
	u = ep
	goto a8
a9:
	cv = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eq = m.G9
	er = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[35])))
	if cv == eq {
		goto ba
	}
	es = m.G10
	if cv != es {
		goto bb
	}
ba:
	et = m.Env.PyDict_GetItemRef(m, u, ab, b+72)
	a = m.M
	if et != 0 {
		goto i
	}
	eu = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(eu)+87)))
	if ev&4 == 0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab
	ac = m.Env.PyTuple_Pack(m, int32(1), b+32)
	a = m.M
	if ac == 0 {
		goto i
	}
	ew = m.G21
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	m.Env.PyErr_SetObject(m, ex, ac)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cw {
		goto i
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cx
	if cx != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	ey = *(*int32)(unsafe.Add(a, uint32(b)+72))
	i = ey
ac:
	if i != 0 {
		goto bd
	}
	cR = 25
	cS = u
	goto I
bb:
	eC = m.Env.PyObject_GetItem(m, u, ab)
	a = m.M
	i = eC
	goto ac
i:
	eB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	i = eB
	goto ac
bc:
	ez = m.G21
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	m.Env.PyErr_SetObject(m, eA, ab)
	a = m.M
	goto i
bd:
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
	I = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if I == 0 {
		V = 25
		W = i
		X = c
		goto m
	}
	cA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cA {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cA + 1
be:
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = d
	w = m.Env.PyNumber_Add(m, I, k)
	a = m.M
	if w == 0 {
		K = 25
		L = I
		N = i
		O = c
		P = aS
		goto g
	}
	cB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cB {
		goto ae
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cC
	if cC != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ae:
	J = m.Env.PyDict_Copy(m, h)
	a = m.M
	if J == 0 {
		ax = 25
		ay = i
		az = c
		aA = w
		goto E
	}
	eD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(eD)+64))
	if cD == 0 {
		goto bf
	}
	aT = 25
	eE = m.G1
	eF = m.Env.Py_EnterRecursiveCall(m, eE+14230)
	a = m.M
	if eF != 0 {
		aw = aT
		goto p
	}
	cE = m.T0[cD].(func(*base.Module, int32, int32, int32) int32)(m, i, w, J)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cE != 0 {
		as = cE
		goto af
	}
	eG = m.Env.PyErr_Occurred(m)
	a = m.M
	if eG != 0 {
		aw = aT
		goto p
	}
	eH = m.G1
	eI = m.G24
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	m.Env.PyErr_SetString(m, eJ, eH+53042)
	a = m.M
	aw = aT
	goto p
af:
	cG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cG {
		goto ag
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cH
	if cH != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ag:
	cI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cI {
		goto ah
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cJ
	if cJ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ah:
	cK = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cK {
		ae = as
		goto h
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cL
	if cL != 0 {
		ae = as
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	q = as
	r = c
	goto d
bf:
	cF = m.Env.PyObject_Call(m, i, w, J)
	a = m.M
	if cF != 0 {
		as = cF
		goto af
	}
	aw = 25
	goto p
}
func Fn4990(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cP = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cP
	e2 = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[37])))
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
	cR = Fn4926(m, l3, l1+l2<<2, b+56, b+72, aF, aj, cQ+28072)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aH + 28072
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cT
	cU = m.G16
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_Format(m, cV, aH+96562, b+48)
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
	Fn4659(m, cN+28045, 677, cN+1823)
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
	Fn4616(m, f)
	a = m.M
	Fn4616(m, g)
	a = m.M
	cC = m.G1
	Fn4659(m, cC+28045, h, cC+1823)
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
	de = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[39])))
	an = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[40])))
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
	aT = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[41])))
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
	aX = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[42])))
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
	a1 = Fn4941(m, d, B)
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
	a4 = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[43])))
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
	dw = m.G11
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R + 28072
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R + 29262
	db = m.G16
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_Format(m, dc, R+106450, b+16)
	a = m.M
	goto d
ai:
	c1 = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[44])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 28072
	cX = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cX
	cY = m.G16
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_Format(m, cZ, ak+96562, b)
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
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[45])))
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
	dg = m.G20
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_GivenExceptionMatches(m, aR, dh)
	a = m.M
	if di == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ao:
	aS = Fn4666(m, an)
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
	cm = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[46])))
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
	eX = m.G11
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
	dB = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[39])))
	ar = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[40])))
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
	bh = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[41])))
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
	bl = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[47])))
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
	bp = Fn4941(m, d, C)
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
	bs = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[48])))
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
	dT = m.G11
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
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[49])))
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
	dD = m.G20
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_GivenExceptionMatches(m, bf, dE)
	a = m.M
	if dF == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	bg = Fn4666(m, ar)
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
	dY = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[39])))
	av = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[40])))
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
	bF = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[41])))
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
	bJ = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[50])))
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
	bO = Fn4941(m, d, D)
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
	bR = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[51])))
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
	eg = m.G11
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
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[49])))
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
	d0 = m.G20
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = m.Env.PyErr_GivenExceptionMatches(m, bD, d1)
	a = m.M
	if d2 == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aO:
	bE = Fn4666(m, av)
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
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[52])))
	if em == 0 {
		goto D
	}
	E = 687
	az = 0
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[40])))
	w = Fn4654(m, eo)
	a = m.M
	if w == az {
		ad = az
		ae = E
		goto h
	}
	ep = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[41])))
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
	b4 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[53])))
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
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[49])))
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
	b9 = Fn4941(m, d, F)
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
	cc = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[54])))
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
	eB = m.G33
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
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[55])))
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
	eC = m.G27
	if aA != eC {
		goto a0
	}
	eD = m.G27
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
	eG = m.G25
	if aA == eG {
		eH = m.G25
		eI = *(*int32)(unsafe.Add(a, uint32(eH)+44))
		eJ = m.T0[eI].(func(*base.Module, int32) int32)(m, l)
		a = m.M
		Y = eJ
		goto T
	}
	eK = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[56])))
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
	eQ = m.G12
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	Fn4693(m, eR, L, N, N)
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
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[49])))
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
func Fn5008(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var at, dy, b, c, dz, dA, au, a0, dB, dC, dD, a1, dE, av, dF, F int32
	var a2, a3, dG, dH, dI, a4, s, a5, dJ, a6, a7, a8, C, a9, aw, dK int32
	var dL, ba, bb, bc, bd, dM, ax, dN, G, be, bf, dO, dP, dQ, bg, t int32
	var dR, bh, bi, bj, p, bk, ay, dS, dT, bl, bm, bn, bo, dU, dV, bp int32
	var bq, W, dW, br, bs, az, dX, dY, bt, bu, bv, H, bw, dZ, d0, bx int32
	var by, X, d1, bz, bA, aA, d2, d3, d4, i, aB, d5, d6, bB, Y, d7 int32
	var aC, bC, aD, bD, bE, aE, aF, d8, bF, Z, bG, d9, ea, eb, bH, bI int32
	var aa, ec, bJ, d, bK, ed, ee, bL, bM, ab, bN, ef, bO, aG, bP, bQ int32
	var I, ac, eg, eh, ei, ej, bR, bS, bT, ek, el, em, ad, bU, aH, bV int32
	var aI, bW, bX, J, K, bY, bZ, b0, n, b1, b2, en, aJ, r, L, b3 int32
	var b4, b5, b6, b7, b8, eo, b9, ca, ep, eq, er, cb, es, et, cc, cd int32
	var ce, cf, cg, N, O, ae, ch, ci, af, cj, ck, cl, eu, ev, cm, aK int32
	var aL, D, ew, ex, ey, o, cn, co, ez, eA, P, cp, ag, cq, eB, cr int32
	var eC, eD, eE, cs, ah, ct, cu, cv, cw, cx, aM, q, aN, cy, eF, ai int32
	var eG, cz, cA, aj, eH, ak, cB, cC, cD, aO, eI, eJ, aP, eK, aQ, aR int32
	var cE, eL, al, Q, aS, cF, eM, cG, eN, am, cH, cI, cJ, cK, cL, cM int32
	var cN, R, S, T, cO, cP, cQ, cR, cS, cT, cU, cV, cW, k, U, eO int32
	var eP, cX, an, eQ, aT, cY, aU, cZ, aV, c0, aW, eR, c1, c2, eS, eT int32
	var eU, c3, c4, c5, c6, c7, c8, c9, ao, da, db, dc, eV, eW, dd, u int32
	var de, eX, eY, eZ, aX, aY, df, dg, dh, V, aZ, di, e0, dj, e1, ap int32
	var dk, dl, e, f, g, h, v, w, x, y, dm, dn, z, A, B, do int32
	var dp, j, l, aq, dq, dr, ar, ds, dt, du, dv, e2, dw, dx, E, as int32
	_, _, _, _ = ej, em, er, ey
	at = 0
	dy = m.G0
	b = dy - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dz {
	case 0:
		goto ac
	case 1:
		goto ad
	case 2:
		goto ae
	default:
		as = at
	}
l:
	m.G0 = b + 64
	return as
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4670(m, l0)
	a = m.M
	as = E
	goto l
b:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aq == 0 {
		goto m
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dq {
		goto m
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dr
	if dr != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
m:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ar == 0 {
		goto n
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ds {
		goto n
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dt
	if dt != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
n:
	if j == 0 {
		goto o
	}
	du = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < du {
		goto o
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dv
	if dv != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	e2 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if e2 != 0 {
		goto af
	}
	E = 0
	goto c
x:
	j = 0
	l = 983
	goto b
y:
	j = 0
	l = 986
	goto b
g:
	if B == 0 {
		j = z
		l = A
		goto b
	}
	do = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < do {
		j = z
		l = A
		goto b
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dp
	if dp != 0 {
		j = z
		l = A
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	j = z
	l = A
	goto b
e:
	dm = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dm {
		z = v
		A = w
		B = y
		goto g
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dn
	if dn != 0 {
		z = v
		A = w
		B = y
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	z = v
	A = w
	B = y
	goto g
a:
	if g == 0 {
		z = e
		A = f
		B = h
		goto g
	}
	v = e
	w = f
	x = g
	y = h
	goto e
h:
	if U != 0 {
		goto ag
	}
	eO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eP = m.G11
	cX = *(*int32)(unsafe.Add(a, uint32(k)+8))
	an = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if eO != eP {
		goto ah
	}
	if cX <= an {
		goto i
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(eQ+an<<2)))
	cY = *(*int32)(unsafe.Add(a, uint32(aT)))
	if cY < 1073741824 {
		aV = aT
		c0 = cY
		goto z
	}
	aW = aT
A:
	eR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eR + 1
	c9 = aW
ai:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c9
	if ao == 0 {
		goto p
	}
	da = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < da {
		goto p
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = db
	if db != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
p:
	dc = 0
	eV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dd = m.Env.PySequence_Contains(m, eV, eW)
	a = m.M
	if dc <= dd {
		goto aj
	}
	e = dc
	f = 991
	g = k
	h = 0
	goto a
B:
	cW = 0
	v = cW
	w = cU
	x = cV
	y = cW
	goto e
C:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cQ
	e = cR
	f = cS
	g = i
	h = cT
	goto a
f:
	cO = 0
	cP = R
	cQ = S
	cR = cO
	cS = T
	cT = cO
	goto C
D:
	cy = 0
	eF = Fn4957(m, q, aM, b+52, b+44, b+48, aN)
	a = m.M
	switch eF + 1 {
	case 0:
		e = cy
		f = 1000
		g = q
		h = cy
		goto a
	case 1:
		goto ak
	default:
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eG
	if ai == 0 {
		goto q
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cz {
		goto q
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cA
	if cA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
q:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+32))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = eH
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ak
	if aj == ak {
		goto r
	}
	cB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cB {
		goto r
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cC
	if cC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
r:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cD
	aO = 1001
	eI = *(*int32)(unsafe.Add(a, uint32(c)+32))
	eJ = m.Env.PyObject_Size(m, eI)
	a = m.M
	switch eJ + 1 {
	case 0:
		e = ak
		f = aO
		g = q
		h = cD
		goto a
	default:
	case 2:
		goto al
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cE = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cE {
		al = aR
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cE + 1
	eL = *(*int32)(unsafe.Add(a, uint32(c)+32))
	al = eL
E:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al
	Q = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q
	if Q != 0 {
		goto am
	}
	e = ak
	f = aO
	g = q
	h = 0
	goto a
d:
	if aB != 0 {
		goto an
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d6 = m.G11
	bB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if d5 != d6 {
		goto ao
	}
	if bB <= Y {
		goto F
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(d7+Y<<2)))
	bC = *(*int32)(unsafe.Add(a, uint32(aC)))
	if bC < 1073741824 {
		bE = bC
		aE = aC
		goto G
	}
	aF = aC
H:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d8 + 1
	d = aF
ap:
	bK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ed = m.G13
	if bK == ed {
		goto aq
	}
	ee = m.G11
	if bK != ee {
		goto ar
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bL != 2 {
		I = bL
		goto I
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bN {
		bO = bM
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bN + 1
	ef = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bO = ef
as:
	aG = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(aG)))
	if bP <= 1073741823 {
		aI = aG
		bW = bP
		bX = ab
		goto J
	}
	J = aG
	K = ab
K:
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bY {
		N = J
		O = K
		goto j
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	if bZ == 0 {
		ce = J
		cf = d
		cg = K
		goto L
	}
	N = J
	O = K
j:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = O
	if ae == 0 {
		goto s
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ch {
		goto s
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ci
	if ci != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
s:
	af = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = N
	if af == 0 {
		goto t
	}
	cj = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cj {
		goto t
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ck
	if ck != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
t:
	cl = 0
	eu = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ev = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cm = m.Env.PySequence_Contains(m, eu, ev)
	a = m.M
	if cl <= cm {
		goto at
	}
	R = cl
	S = 0
	T = 998
	goto f
ae:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aA
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d2
	if l2 == aA {
		goto au
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aM = d4
	q = bA
	aN = d3
	goto D
M:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bt
	bu = 0
	bv = m.Env.PyDict_New(m)
	a = m.M
	if bv != 0 {
		goto av
	}
	j = bu
	l = 996
	goto b
ad:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+36))
	az = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = az
	dX = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dX
	if l2 == az {
		goto aw
	}
	dY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	k = bs
	U = dY
	goto h
ac:
	dA = m.G5
	if l2 == dA {
		goto ax
	}
	au = 0
	a0 = 980
	if l2 == au {
		j = au
		l = a0
		goto b
	}
	dB = m.G1
	dC = m.G16
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	m.Env.PyErr_SetString(m, dD, dB+38840)
	a = m.M
	j = au
	l = a0
	goto b
ax:
	a1 = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[39])))
	av = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[57])))
	dF = *(*int32)(unsafe.Add(a, uint32(av)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, dE, av, dF)
	a = m.M
	if F == 0 {
		goto ay
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a2 {
		s = F
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a2 + 1
	s = F
N:
	a5 = 0
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a6 = m.Env.PyObject_IsInstance(m, dJ, s)
	a = m.M
	if a6 != -1 {
		goto az
	}
	v = 0
	w = 983
	x = s
	y = a5
	goto e
ay:
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 == 0 {
		goto aA
	}
	dG = m.G20
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_GivenExceptionMatches(m, a3, dH)
	a = m.M
	if dI == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	a4 = Fn4666(m, av)
	a = m.M
	if a4 == 0 {
		goto x
	}
	s = a4
	goto N
az:
	a7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a7 {
		goto O
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a8
	if a8 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
O:
	if a6 == 0 {
		goto aB
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a9 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a9 + 1
aC:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	ba = m.Env.PyObject_VectorcallMethod(m, dL, b+56, int32(-2147483647), aw)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bb {
		goto P
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bc
	if bc != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
P:
	if ba != 0 {
		bt = ba
		goto M
	}
	j = aw
	l = 985
	goto b
aB:
	bd = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[39])))
	ax = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[59])))
	dN = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dM, ax, dN)
	a = m.M
	if G == 0 {
		goto aD
	}
	be = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < be {
		t = G
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = be + 1
	t = G
Q:
	dR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bh = m.Env.PyObject_IsInstance(m, dR, t)
	a = m.M
	if bh != -1 {
		goto aE
	}
	v = 0
	w = 986
	x = t
	y = a5
	goto e
aD:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto aF
	}
	dO = m.G20
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_GivenExceptionMatches(m, bf, dP)
	a = m.M
	if dQ == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	bg = Fn4666(m, ax)
	a = m.M
	if bg == 0 {
		goto y
	}
	t = bg
	goto Q
aE:
	bi = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bi {
		goto R
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bj
	if bj != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
R:
	p = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bh == 0 {
		goto aG
	}
	bk = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bk {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bk + 1
aH:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ay
	dS = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	bl = m.Env.PyObject_VectorcallMethod(m, dT, b+56, int32(-2147483647), ay)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bm {
		goto S
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bn
	if bn != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
S:
	if bl != 0 {
		bt = bl
		goto M
	}
	j = ay
	l = 988
	goto b
aG:
	bo = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dU = m.G11
	if bo == dU {
		goto aI
	}
	dV = m.G13
	if bo != dV {
		goto aJ
	}
aI:
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bp {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bp + 1
aK:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bq
	k = p
	U = bq
	goto h
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = -1
	W = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if W == 0 {
		j = 0
		l = 990
		goto b
	}
	dW = *(*int32)(unsafe.Add(a, uint32(W)+4))
	br = *(*int32)(unsafe.Add(a, uint32(dW)+112))
	if br != 0 {
		k = W
		U = br
		goto h
	}
	cU = 990
	cV = W
	goto B
aw:
	e = az
	f = 992
	g = bs
	h = 0
	goto a
av:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bv
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dZ = m.G11
	if bw == dZ {
		goto aL
	}
	d0 = m.G13
	if bw != d0 {
		goto aM
	}
aL:
	bx = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bx {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bx + 1
aN:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = by
	i = H
	aB = by
	goto d
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = -1
	X = m.Env.PyObject_GetIter(m, H)
	a = m.M
	if X == 0 {
		j = bu
		l = 997
		goto b
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(d1)+112))
	if bz != 0 {
		i = X
		aB = bz
		goto d
	}
	cU = 997
	cV = X
	goto B
au:
	e = aA
	f = 1001
	g = bA
	h = 0
	goto a
u:
	bH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bH {
		goto T
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bI
	if bI != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ec = m.Env.PyDict_Size(m, aa)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bJ {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bJ + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	aM = ec
	q = aa
	aN = 1
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	goto u
an:
	bF = m.T0[aB].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if bF != 0 {
		d = bF
		goto ap
	}
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == Z {
		goto u
	}
	d9 = m.G15
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = Fn4694(m, bG, ea)
	a = m.M
	if eb != 0 {
		goto aP
	}
	v = 0
	w = 997
	x = i
	y = Z
	goto e
G:
	*(*int32)(unsafe.Add(a, uint32(aE))) = bE + 1
	aF = aE
	goto H
ao:
	if bB <= Y {
		goto F
	}
	aD = *(*int32)(unsafe.Add(a, uint32(i+16+Y<<2)))
	bD = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bD {
		aF = aD
		goto H
	}
	bE = bD
	aE = aD
	goto G
aP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
L:
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
	N = ce
	O = cg
	goto j
ar:
	b0 = 997
	n = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if n != 0 {
		goto aQ
	}
	R = 0
	S = d
	T = b0
	goto f
J:
	*(*int32)(unsafe.Add(a, uint32(aI))) = bW + 1
	J = aI
	K = bX
	goto K
aR:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bU {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bU + 1
aS:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741824 <= bV {
		J = aH
		K = ad
		goto K
	}
	aI = aH
	bW = bV
	bX = ad
	goto J
I:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	if I < 3 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	eg = m.G1
	eh = m.G34
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_Format(m, ei, eg+106534, b)
	a = m.M
	e = ac
	f = 997
	g = i
	h = 0
	goto a
aq:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bQ == 2 {
		goto aR
	}
	I = bQ
	goto I
aT:
	bR = 997
	if !(0 <= I) {
		e = ac
		f = bR
		g = i
		h = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	bS = m.G1
	if I == 1 {
		goto aU
	}
	bT = 29262
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bS + bT
	ek = m.G34
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_Format(m, el, bS+55352, b+16)
	a = m.M
	e = ac
	f = bR
	g = i
	h = 0
	goto a
aU:
	bT = 107070
	goto aV
aQ:
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b1 {
		goto U
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b2
	if b2 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
U:
	en = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(en)+112))
	r = m.T0[aJ].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if r != 0 {
		goto aW
	}
	b3 = 0
aX:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b4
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
	b7 = 0
	b8 = 997
	eo = Fn4931(m)
	a = m.M
	if eo != 0 {
		e = b7
		f = b8
		g = i
		h = r
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b3
	b9 = m.G1
	if r != 0 {
		goto aY
	}
	ca = 29262
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b9 + ca
	ep = m.G34
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_Format(m, eq, b9+55352, b+32)
	a = m.M
	e = b7
	f = b8
	g = i
	h = r
	goto a
a0:
	cb = 0
	es = m.T0[aJ].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	et = Fn4934(m, es, 2)
	a = m.M
	if et < cb {
		cP = L
		cQ = cb
		cR = n
		cS = b0
		cT = r
		goto C
	}
	cc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cc {
		N = L
		O = r
		goto j
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cd
	if cd != 0 {
		N = L
		O = r
		goto j
	}
	ce = L
	cf = n
	cg = r
	goto L
aW:
	L = m.T0[aJ].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if L != 0 {
		goto a0
	}
	b3 = 1
	goto aX
aY:
	ca = 107070
	goto aZ
at:
	if cm != 0 {
		goto d
	}
	aK = 999
	aL = 0
	D = m.Env.PyList_New(m, aL)
	a = m.M
	if D == 0 {
		R = aL
		S = 0
		T = aK
		goto f
	}
	ew = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ey = m.Env.PyDict_SetDefaultRef(m, ew, ex, D, b+56)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if o == 0 {
		R = aL
		S = D
		T = aK
		goto f
	}
	cn = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cn {
		goto W
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = co
	if co != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
W:
	ez = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eA = m.G11
	P = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ez != eA {
		goto a1
	}
	cp = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if cp <= ag {
		goto X
	}
	if ag <= cp>>1 {
		goto X
	}
	cq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cq {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cq + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ag + 1
	eB = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(eB+ag<<2))) = P
k:
	cw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cw {
		goto d
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cx
	if cx != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
a3:
	cu = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cu {
		goto k
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cv
	if cv != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto k
Y:
	R = o
	S = ct
	T = aK
	goto f
a1:
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	cs = 0
	ah = m.Env.PyObject_VectorcallMethod(m, eE, b+56, int32(-2147483646), cs)
	a = m.M
	if ah != 0 {
		goto a3
	}
	ct = cs
	goto Y
X:
	cr = 0
	eC = m.Env.PyList_Append(m, o, P)
	a = m.M
	if eC < cr {
		ct = cr
		goto Y
	}
	goto k
ak:
	cJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cJ {
		goto Z
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cK
	if cK != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Z:
	cL = m.G5
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < cM {
		E = cL
		goto c
	}
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(cN))) = cM + 1
	E = cN
	goto c
al:
	aP = 0
	eK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aQ = Fn4965(m, eK, aP, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aQ
	if aQ != 0 {
		al = aQ
		goto E
	}
	e = 0
	f = aO
	g = q
	h = aP
	goto a
am:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cF = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cF {
		cG = aS
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = cF + 1
	eM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cG = eM
a4:
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = cG
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aM
	eN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = eN
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if am == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cH = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cH {
		goto v
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cI
	if cI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	as = Q
	goto l
a5:
	u = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u
	de = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < de {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = de + 1
a6:
	eX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eX
	eY = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	aX = 0
	aY = m.Env.PyObject_VectorcallMethod(m, eZ, b+56, int32(-2147483646), aX)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < df {
		goto aa
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dg
	if dg != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	dh = 992
	if aY != 0 {
		goto a7
	}
	e = aX
	f = dh
	g = k
	h = 0
	goto a
i:
	c4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c4 {
		goto ab
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c5
	if c5 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ab:
	c6 = m.G5
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < c7 {
		E = c6
		goto c
	}
	c8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c8))) = c7 + 1
	E = c8
	goto c
ag:
	c1 = m.T0[U].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if c1 != 0 {
		c9 = c1
		goto ai
	}
	c2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c2 == 0 {
		goto i
	}
	eS = m.G15
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = Fn4694(m, c2, eT)
	a = m.M
	if eU != 0 {
		goto a8
	}
	c3 = 0
	e = c3
	f = 990
	g = k
	h = c3
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(aV))) = c0 + 1
	aW = aV
	goto A
ah:
	if cX <= an {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(k+16+an<<2)))
	cZ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cZ {
		aW = aU
		goto A
	}
	aV = aU
	c0 = cZ
	goto z
a8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
aj:
	if dd != 0 {
		goto h
	}
	goto a5
a7:
	V = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = V
	if V == 0 {
		e = aX
		f = dh
		g = k
		h = aY
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	di = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < di {
		dj = aZ
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = di + 1
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dj = e0
a9:
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = aY
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = dj
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = U
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e1
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ap == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dk = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dk {
		goto w
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dl
	if dl != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	as = V
	goto l
af:
	dw = 0
	Fn4949(m, dw)
	a = m.M
	dx = m.G1
	Fn4659(m, dx+28612, l, dx+1823)
	a = m.M
	E = dw
	goto c
}
func Fn5706(m *base.Module) int32 {
	a := m.M
	var S, b, u, f, o, T, U, V, W, X, v, p, Y, Z, aa, ab int32
	var ac, w, g, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, x, ao int32
	var ap, aq, ar, y, h, as, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, aF, aG, aH, z, e, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, A int32
	var i, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, B, l, bi int32
	var bj, bk, bl, bm, bn, bo, C, n, bp, bq, br, bs, bt, bu, D, k int32
	var bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, E, c, bH, bI int32
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce int32
	var cf, cg, ch, ci, F, cj, ck, cl, cm, cn, co, cp, G, H, cq, cr int32
	var cs, ct, I, q, cu, cv, cw, cx, cy, J, j, cz, cA, cB, cC, cD int32
	var cE, cF, cG, cH, cI, cJ, cK, cL, K, d, cM, cN, cO, cP, cQ, cR int32
	var cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int32
	var c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, L int32
	var N, O, s, P, t, Q, R, r int32
	var dn, do int64
	S = m.G0
	b = S - 288
	m.G0 = b
	u = -1
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		r = u
		goto b
	}
	o = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	U = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	V = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[64])))
	W = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[65])))
	X = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[66])))
	v = Fn5721(m, b+60, b+64, V, W, X, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[67]))) = v
	if v == 0 {
		goto a
	}
	p = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[64])))
	ab = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[65])))
	ac = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[70])))
	w = Fn5721(m, b+56, b+64, aa, ab, ac, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[71]))) = w
	if w == 0 {
		goto a
	}
	g = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	am = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = am
	an = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = an
	x = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x
	ao = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[64])))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[84])))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[85])))
	y = Fn5721(m, b+52, b+64, ap, aq, ar, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[86]))) = y
	if y == 0 {
		goto a
	}
	h = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	at = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	au = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	av = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[64])))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[98])))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[99])))
	z = Fn5721(m, b+48, b+64, aF, aG, aH, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[100]))) = z
	if z == 0 {
		goto a
	}
	e = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[119])))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[120])))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[64])))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a5
	A = Fn5721(m, b+44, b+64, a4, a3, a2, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[122]))) = A
	if A == 0 {
		goto a
	}
	i = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bb
	dn = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dn
	bc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[64])))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[129])))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[130])))
	B = Fn5721(m, b+40, b+64, bf, bg, bh, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[131]))) = B
	if B == 0 {
		goto a
	}
	l = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[64])))
	bn = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[136])))
	bo = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[137])))
	C = Fn5721(m, b+36, b+64, bm, bn, bo, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[138]))) = C
	if C == 0 {
		goto a
	}
	n = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[64])))
	bt = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[140])))
	bu = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[141])))
	D = Fn5721(m, b+32, b+64, bs, bt, bu, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[142]))) = D
	if D == 0 {
		goto a
	}
	k = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[64])))
	bE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[149])))
	bF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[150])))
	bG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bG
	E = Fn5721(m, b+28, b+64, bD, bE, bF, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[152]))) = E
	if E == 0 {
		goto a
	}
	c = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b3
	do = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = do
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ci
	F = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = F
	cj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cp
	G = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = G
	H = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = H
	cq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[187])))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[188])))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ct
	I = Fn5721(m, b+24, b+64, cs, cr, cq, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[190]))) = I
	if I == 0 {
		goto a
	}
	q = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[64])))
	cx = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[193])))
	cy = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[194])))
	J = Fn5721(m, b+20, b+64, cw, cx, cy, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[195]))) = J
	if J == 0 {
		goto a
	}
	j = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[64])))
	cK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[205])))
	cL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[206])))
	K = Fn5721(m, b+16, b+64, cJ, cK, cL, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[207]))) = K
	if K == 0 {
		goto a
	}
	d = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = da
	db = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = de
	df = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[229])))
	dk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[230])))
	dl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[64])))
	dm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dm
	L = Fn5721(m, b+12, b+64, dl, dk, dj, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[232]))) = L
	if L == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		r = 0
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	s = 0
	if O == s {
		R = s
		goto c
	}
	r = s
b:
	m.G0 = b + 288
	return r
c:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	r = R
	goto b
a:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		r = u
		goto b
	}
	t = -1
	Q = P + t
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		r = t
		goto b
	}
	R = t
	goto c
}
func Fn6810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dF, b, a0, dG, Y, a1, as, a2, at, a3, au, dH, dI, av, a4, aw int32
	var a5, Z, dJ, dK, dL, ax, dM, dN, a6, ay, az, a7, dO, a8, a9, aA int32
	var v, w, dP, dQ, dR, dS, ba, bb, aB, aC, dT, aD, dU, D, bc, bd int32
	var dV, dW, dX, be, p, dY, dZ, aE, aF, bf, bg, bh, bi, E, bj, x int32
	var bk, bl, c, bm, bn, bo, bp, aG, bq, d0, d1, br, d2, bs, d3, d4 int32
	var y, bt, bu, bv, d5, d6, bw, g, bx, by, bz, d7, d8, bA, bB, aa int32
	var bC, d9, bD, aH, bE, bF, F, ea, eb, ec, ed, aI, bG, bH, bI, ee int32
	var ef, eg, ab, bJ, aJ, bK, bL, aK, bM, G, H, bN, bO, l, bP, bQ int32
	var eh, aL, r, I, bR, ei, ej, bS, bT, t, ek, el, em, bU, bV, bW int32
	var ac, aM, en, eo, ep, bX, bY, eq, er, o, bZ, b0, b1, b2, es, et int32
	var b3, d, b4, aN, b5, b6, b7, b8, eu, ev, b9, ca, ad, cb, ew, cc int32
	var aO, cd, ce, J, ex, ey, ez, eA, aP, cf, cg, ch, eB, eC, eD, ae int32
	var ci, aQ, cj, ck, aR, cl, K, L, cm, cn, n, co, cp, eE, aS, s int32
	var N, cq, eF, eG, cr, cs, af, ag, ah, e, f, ct, eH, aT, eI, O int32
	var cu, cv, eJ, eK, eL, cw, q, eM, cx, eN, cy, eO, eP, u, cz, cA int32
	var cB, cC, cD, cE, cF, eQ, eR, eS, ai, cG, cH, cI, cJ, cK, cL, cM int32
	var eT, cN, cO, eU, eV, eW, cP, cQ, cR, cS, cT, cU, aj, cV, cW, cX int32
	var cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, eX, c8, c9, eY, eZ, e0 int32
	var ak, al, am, aU, P, da, db, dc, Q, R, dd, de, df, dg, dh, di int32
	var aV, aW, dj, aX, aY, aZ, z, A, B, C, dk, dl, dm, dn, do, h int32
	var i, j, k, dp, S, T, U, V, dq, dr, ds, dt, du, dv, an, dw int32
	var dx, ao, dy, dz, W, ap, e1, e2, e3, aq, dA, dB, ar, dC, dD, dE int32
	var X int32
	var e4 int64
	_, _, _, _, _, _, _, _ = dL, ed, eg, eA, eD, eW, e0, e3
	dF = m.G0
	b = dF - 176
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 0
	a0 = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dG
	e4 = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e4
	if l3 == 0 {
		goto w
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto d
	}
	if Y == 0 {
		goto w
	}
	a1 = l1 + l2<<2
	switch l2 {
	case 0:
		goto ae
	case 1:
		goto x
	case 2:
		goto af
	default:
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 2
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Z + 27500
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z + 29262
	dJ = m.G16
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_Format(m, dK, Z+106450, b+96)
	a = m.M
e:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ar == 0 {
		goto k
	}
	dC = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dC {
		goto k
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dD
	if dD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
k:
	dE = m.G1
	Fn6255(m, dE+27475, 1389, dE+2714)
	a = m.M
	X = 0
f:
	m.G0 = b + 176
	return X
d:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aq == 0 {
		goto e
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dA {
		goto e
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dB
	if dB != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+144))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 2
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ap + 27500
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ap + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ap + 29262
	e1 = m.G16
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = m.Env.PyErr_Format(m, e2, ap+106450, b+128)
	a = m.M
	goto d
ah:
	W = v + 2
	goto c
ai:
	W = v + 3
	goto c
g:
	bb = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(b)+156))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+152))
	dT = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[235])))
	aD = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[236])))
	dU = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, dT, aD, dU)
	a = m.M
	if D == 0 {
		goto aj
	}
	bc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bc {
		p = D
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bc + 1
	p = D
y:
	dY = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dZ = m.G32
	if dY == dZ {
		goto ak
	}
	E = p
	bj = b + 164
	x = 0
	bk = -2147483647
al:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = x
	bl = 0
	c = Fn6235(m, E, bj, bk, bl)
	a = m.M
	if x == bl {
		goto l
	}
	bm = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bm {
		goto l
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bn
	if bn != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	bo = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bo {
		goto z
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bp
	if bp != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
z:
	aG = 0
	if c != 0 {
		goto am
	}
	bq = 0
	h = aG
	i = bq
	j = bq
	k = 1390
a:
	dp = m.G1
	Fn6255(m, dp+27475, k, dp+2714)
	a = m.M
	S = h
	T = 0
	U = i
	V = j
an:
	if U == 0 {
		goto m
	}
	dq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dq {
		goto m
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dr
	if dr != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
m:
	if S == 0 {
		goto n
	}
	ds = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ds {
		goto n
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dt
	if dt != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
n:
	if V == 0 {
		goto o
	}
	du = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < du {
		goto o
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dv
	if dv != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
o:
	an = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if an == 0 {
		goto p
	}
	dw = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dw {
		goto p
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dx
	if dx != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
p:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ao == 0 {
		X = T
		goto f
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dy {
		X = T
		goto f
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dz
	if dz != 0 {
		X = T
		goto f
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	X = T
	goto f
A:
	a6 = (2 - l2) & 3
	if a6 == 0 {
		aA = l2
		goto ao
	}
	ay = l2
	az = b + 152 + l2<<2
	a7 = a6
ap:
	dO = *(*int32)(unsafe.Add(a, uint32(az)))
	if dO == 0 {
		W = ay
		goto c
	}
	a8 = ay + 1
	a9 = a7 + -1
	if a9 != 0 {
		ay = a8
		az = az + 4
		a7 = a9
		goto ap
	}
	aA = a8
ao:
	if uint32(l2+1) < 3 {
		goto g
	}
	v = aA
	w = b + 152 + aA<<2
aq:
	dP = *(*int32)(unsafe.Add(a, uint32(w)))
	if dP == 0 {
		W = v
		goto c
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if dQ != 0 {
		goto ar
	}
	W = v + 1
	goto c
ae:
	ax = 0
	dM = m.G1
	dN = Fn6687(m, l3, a1, b+160, ax, b+152, l2, Y, dM+27500, ax)
	a = m.M
	if dN < ax {
		goto d
	}
	goto A
w:
	if l2 != 2 {
		goto ag
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a4 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a4 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a5 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a5 + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aw
	goto g
x:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a3 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a3 + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = at
	au = 0
	dH = m.G1
	dI = Fn6687(m, l3, a1, b+160, au, b+152, l2, Y, dH+27500, au)
	a = m.M
	if dI < au {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto A
af:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a2 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a2 + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = as
	goto x
ar:
	dR = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if dR == 0 {
		goto ah
	}
	dS = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if dS == 0 {
		goto ai
	}
	ba = v + 4
	if ba != 2 {
		v = ba
		w = w + 16
		goto aq
	}
	goto g
B:
	do = 0
	h = do
	i = dm
	j = do
	k = dn
	goto a
C:
	dm = 0
	dn = 1390
	goto B
aj:
	bd = m.Env.PyErr_Occurred(m)
	a = m.M
	if bd == 0 {
		goto aw
	}
	dV = m.G20
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_GivenExceptionMatches(m, bd, dW)
	a = m.M
	if dX == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	be = Fn6258(m, aD)
	a = m.M
	if be == 0 {
		goto C
	}
	p = be
	goto y
ak:
	aE = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bf {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bf + 1
ax:
	bg = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bg {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bg + 1
ay:
	bh = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bh {
		goto D
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bi
	if bi != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	E = aE
	bj = b + 160
	x = aF
	bk = 2
	goto al
am:
	d0 = m.G5
	if c == d0 {
		goto E
	}
	d1 = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[237])))
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(d2)+72))
	if bs == 0 {
		goto az
	}
	d3 = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, c, br)
	a = m.M
	y = d3
aA:
	if y != 0 {
		goto aB
	}
	h = aG
	i = c
	j = 0
	k = 1391
	goto a
h:
	dk = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dk {
		h = z
		i = c
		j = B
		k = C
		goto a
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dl
	if dl != 0 {
		h = z
		i = c
		j = B
		k = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	h = z
	i = c
	j = B
	k = C
	goto a
q:
	z = aX
	A = aY
	B = 0
	C = aZ
	goto h
r:
	dj = 0
	z = dj
	A = aV
	B = dj
	C = aW
	goto h
F:
	if P == 0 {
		goto s
	}
	dd = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dd {
		goto s
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = de
	if de != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
s:
	if Q == 0 {
		goto t
	}
	df = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < df {
		goto t
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dg
	if dg != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
t:
	if R == 0 {
		goto u
	}
	dh = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dh {
		goto u
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = di
	if di != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
u:
	h = da
	i = c
	j = db
	k = dc
	goto a
i:
	aU = 0
	P = ak
	da = aU
	db = aU
	dc = al
	Q = am
	R = aU
	goto F
G:
	c4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c4 {
		goto H
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c5
	if c5 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	c6 = 1392
	c7 = 0
	eX = Fn6738(m)
	a = m.M
	if eX != 0 {
		ak = r
		al = c6
		am = c7
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c3
	c8 = m.G1
	if r != 0 {
		goto aC
	}
	c9 = 29262
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c8 + c9
	eY = m.G34
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = m.Env.PyErr_Format(m, eZ, c8+55352, b+80)
	a = m.M
	ak = r
	al = c6
	am = c7
	goto i
I:
	c1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c1 {
		goto J
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c2
	if c2 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
J:
	P = cY
	da = cV
	db = cW
	dc = cX
	Q = cZ
	R = c0
	goto F
K:
	cU = 0
	aj = cQ
	cV = cU
	cW = cU
	cX = cR
	cY = cP
	cZ = cS
	c0 = cT
	goto I
L:
	cJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cJ {
		goto M
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cK
	if cK != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	cL = 1394
	cM = 0
	eT = Fn6738(m)
	a = m.M
	if eT != 0 {
		ak = s
		al = cL
		am = cM
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cI
	cN = m.G1
	if s != 0 {
		goto aE
	}
	cO = 29262
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cN + cO
	eU = m.G34
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_Format(m, eV, cN+55352, b+32)
	a = m.M
	ak = s
	al = cL
	am = cM
	goto i
b:
	ct = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[235])))
	aT = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[238])))
	eI = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, eH, aT, eI)
	a = m.M
	if O == 0 {
		goto aG
	}
	cu = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cu {
		q = O
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cu + 1
	q = O
N:
	eM = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[239])))
	eN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(eN)+72))
	if cy == 0 {
		goto aH
	}
	eO = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, q, cx)
	a = m.M
	u = eO
aI:
	if u != 0 {
		goto aJ
	}
	z = e
	A = q
	B = f
	C = 1395
	goto h
j:
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	e = af
	f = ah
	goto b
E:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != 0 {
		goto aK
	}
	ek = m.G1
	el = m.G6
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	m.Env.PyErr_SetString(m, em, ek+52889)
	a = m.M
	h = aG
	i = c
	j = 0
	k = 1394
	goto a
az:
	d4 = m.Env.PyObject_GetAttr(m, c, br)
	a = m.M
	y = d4
	goto aA
aB:
	bt = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bt {
		goto O
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bu
	if bu != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
O:
	if y != aC {
		goto E
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bv {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bv + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aB
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c
	bw = 0
	g = m.Env.PyObject_VectorcallMethod(m, d6, b+160, int32(-2147483646), bw)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		goto P
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	if by != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
P:
	if g == 0 {
		h = bw
		i = c
		j = 0
		k = 1392
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d7 = m.G13
	if bz == d7 {
		goto aM
	}
	d8 = m.G11
	if bz != d8 {
		goto aN
	}
	bA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bA != 2 {
		F = bA
		goto Q
	}
	bB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bC {
		bD = bB
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bC + 1
	d9 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bD = d9
aO:
	aH = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(aH)))
	if bE <= 1073741823 {
		bL = aa
		aK = aH
		bM = bE
		goto R
	}
	G = aa
	H = aH
S:
	bN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bN {
		e = G
		f = H
		goto b
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bO
	if bO == 0 {
		af = G
		ag = g
		ah = H
		goto j
	}
	e = G
	f = H
	goto b
aP:
	bP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bP {
		goto T
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bQ
	if bQ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
T:
	eh = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(eh)+112))
	r = m.T0[aL].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if r != 0 {
		goto aQ
	}
	c3 = 0
	goto G
U:
	aV = g
	aW = 1392
	goto r
aN:
	l = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if l != 0 {
		goto aP
	}
	goto U
R:
	*(*int32)(unsafe.Add(a, uint32(aK))) = bM + 1
	G = bL
	H = aK
	goto S
aR:
	ab = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bJ {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bJ + 1
aS:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741824 <= bK {
		G = ab
		H = aJ
		goto S
	}
	bL = ab
	aK = aJ
	bM = bK
	goto R
Q:
	if F < 3 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	ea = m.G1
	eb = m.G34
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_Format(m, ec, ea+106534, b+48)
	a = m.M
	goto U
aM:
	bF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bF == 2 {
		goto aR
	}
	F = bF
	goto Q
aT:
	aI = 0
	bG = 1392
	if F < aI {
		aX = aI
		aY = g
		aZ = bG
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	bH = m.G1
	if F == 1 {
		goto aU
	}
	bI = 29262
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bH + bI
	ee = m.G34
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_Format(m, ef, bH+55352, b+64)
	a = m.M
	aX = aI
	aY = g
	aZ = bG
	goto q
aU:
	bI = 107070
	goto aV
aQ:
	I = m.T0[aL].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if I == 0 {
		c3 = 1
		goto G
	}
	bR = 0
	ei = m.T0[aL].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	ej = Fn6741(m, ei, 2)
	a = m.M
	if !(bR <= ej) {
		cP = r
		cQ = I
		cR = 1392
		cS = l
		cT = bR
		goto K
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bS {
		e = r
		f = I
		goto b
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bT
	if bT == 0 {
		af = r
		ag = l
		ah = I
		goto j
	}
	e = r
	f = I
	goto b
aK:
	bU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bU {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bU + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	bV = b + 164
	bW = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[241])))
	aM = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	en = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[242])))
	if aM != en {
		goto aX
	}
	bX = 24
aY:
	bY = *(*int32)(unsafe.Add(a, uint32(ac+bX)))
	if bY == 0 {
		goto V
	}
	eq = m.T0[bY].(func(*base.Module, int32, int32, int32, int32) int32)(m, ac, bV, -2147483646, 0)
	a = m.M
	o = eq
aZ:
	bZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bZ {
		goto W
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b0
	if b0 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
W:
	b1 = 1394
	if o == 0 {
		dm = c
		dn = b1
		goto B
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b2 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = b2 + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aB
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = o
	b3 = 0
	d = m.Env.PyObject_VectorcallMethod(m, et, b+160, int32(-2147483646), b3)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b4 {
		goto v
	}
	aN = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aN
	if aN != 0 {
		b6 = aN
		goto a1
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b5 {
		goto v
	}
	b6 = b5
a1:
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b7
	if b7 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	if d != 0 {
		goto a2
	}
	h = b3
	i = c
	j = 0
	k = b1
	goto a
V:
	er = m.Env.PyObject_VectorcallDict(m, ac, bV, int32(-2147483646), int32(0))
	a = m.M
	o = er
	goto aZ
aX:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+85)))
	if eo&8 == 0 {
		goto V
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aM)+28))
	bX = ep
	goto aY
a2:
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eu = m.G13
	if b8 == eu {
		goto a3
	}
	ev = m.G11
	if b8 != ev {
		goto a4
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b9 != 2 {
		J = b9
		goto X
	}
	ca = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cb {
		cc = ca
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cb + 1
	ew = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cc = ew
a5:
	aO = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(aO)))
	if cd <= 1073741823 {
		ck = ad
		aR = aO
		cl = cd
		goto Y
	}
	K = ad
	L = aO
Z:
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cm {
		e = K
		f = L
		goto b
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cn
	if cn == 0 {
		af = K
		ag = d
		ah = L
		goto j
	}
	e = K
	f = L
	goto b
a4:
	n = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if n != 0 {
		goto a6
	}
	aV = d
	aW = 1394
	goto r
Y:
	*(*int32)(unsafe.Add(a, uint32(aR))) = cl + 1
	K = ck
	L = aR
	goto Z
a7:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ci {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ci + 1
a8:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cj = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741824 <= cj {
		K = ae
		L = aQ
		goto Z
	}
	ck = ae
	aR = aQ
	cl = cj
	goto Y
X:
	if J < 3 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	ex = m.G1
	ey = m.G34
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_Format(m, ez, ex+106534, b)
	a = m.M
	aV = d
	aW = 1394
	goto r
a3:
	ce = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ce == 2 {
		goto a7
	}
	J = ce
	goto X
a9:
	aP = 0
	cf = 1394
	if J < aP {
		aX = aP
		aY = d
		aZ = cf
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	cg = m.G1
	if J == 1 {
		goto ba
	}
	ch = 29262
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cg + ch
	eB = m.G34
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, cg+55352, b+16)
	a = m.M
	z = aP
	A = d
	B = 0
	C = cf
	goto h
ba:
	ch = 107070
	goto bb
a6:
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < co {
		goto aa
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cp
	if cp != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aa:
	eE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(eE)+112))
	s = m.T0[aS].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if s == 0 {
		cI = 0
		goto L
	}
	N = m.T0[aS].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if N == 0 {
		cI = 1
		goto L
	}
	cq = 0
	eF = m.T0[aS].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	eG = Fn6741(m, eF, 2)
	a = m.M
	if !(cq <= eG) {
		cP = s
		cQ = N
		cR = 1394
		cS = cq
		cT = n
		goto K
	}
	cr = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cr {
		e = s
		f = N
		goto b
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cs
	if cs != 0 {
		e = s
		f = N
		goto b
	}
	af = s
	ag = n
	ah = N
	goto j
aG:
	cv = m.Env.PyErr_Occurred(m)
	a = m.M
	if cv == 0 {
		goto ab
	}
	eJ = m.G20
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_GivenExceptionMatches(m, cv, eK)
	a = m.M
	if eL != 0 {
		goto bc
	}
	h = e
	i = c
	j = f
	k = 1395
	goto a
ab:
	cw = Fn6258(m, aT)
	a = m.M
	if cw != 0 {
		q = cw
		goto N
	}
	h = e
	i = c
	j = f
	k = 1395
	goto a
bc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ab
aH:
	eP = m.Env.PyObject_GetAttr(m, q, cx)
	a = m.M
	u = eP
	goto aI
aJ:
	cz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cz {
		goto ac
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cA
	if cA != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ac:
	cB = 0
	cC = Fn6788(m, e, u)
	a = m.M
	if !(cB <= cC) {
		cD = 0
		aj = u
		cV = e
		cW = f
		cX = 1395
		cY = cD
		cZ = cB
		c0 = cD
		goto I
	}
	cE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cE {
		goto ad
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cF
	if cF != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ad:
	if cC == 0 {
		goto bd
	}
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[243])))
	eS = m.Env.PyObject_SetItem(m, f, eR, aC)
	a = m.M
	if !(0 <= eS) {
		h = e
		i = c
		j = f
		k = 1396
		goto a
	}
bd:
	ai = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ai == 0 {
		h = e
		i = c
		j = f
		k = 1397
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cG {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cG + 1
be:
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = e
	cH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cH {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cH + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(ai)+20)) = f
	S = e
	T = ai
	U = c
	V = f
	goto an
aE:
	cO = 107070
	goto aF
aC:
	c9 = 107070
	goto aD
}
func Fn6827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bP, ei, b, bQ, aB, bR, bl, bS, bm, ej, ek, bn, el, em, en, eo int32
	var aC, ep, eq, er, bo, es, et, eu, aD, ev, ew, ex, aa, j, ey, bT int32
	var h, ez, bU, eA, eB, f, bV, eC, eD, eE, bW, bX, bY, ab, eF, bp int32
	var aE, bZ, c, eG, b0, eH, b1, eI, eJ, p, b2, bq, b3, eK, b4, b5 int32
	var b6, eL, b7, eM, b8, eN, eO, n, b9, br, eP, ca, eQ, cb, eR, eS int32
	var q, cc, eT, eU, bs, bt, cd, ce, cf, cg, r, H, ch, ci, eV, s int32
	var cj, d, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, aF, cu, cv, cw int32
	var cx, cy, eW, bu, eX, ac, cz, cA, eY, eZ, e0, cB, k, cC, e1, bv int32
	var e2, ad, cD, cE, e3, e4, e5, cF, t, e6, e7, bw, bx, cG, cH, cI int32
	var cJ, cK, I, u, cL, cM, e8, v, cN, e, cO, cP, cQ, cR, cS, cT int32
	var cU, cV, by, cW, cX, cY, cZ, e9, fa, c0, c1, aG, c2, fb, bz, aH int32
	var c3, fc, c4, bA, c5, c6, ae, fd, fe, ff, fg, c7, c8, c9, fh, fi int32
	var fj, aI, da, aJ, db, bB, dc, dd, de, bC, df, af, ag, ah, dg, dh int32
	var g, di, dj, fk, fl, aK, w, dk, fm, J, fn, ai, fo, fp, dl, dm int32
	var dn, do, dp, dq, x, i, l, fq, dr, fr, ds, fs, ft, dt, du, dv int32
	var fu, dw, fv, dx, fw, fx, dy, dz, dA, dB, dC, dD, dE, aL, bD, bE int32
	var dF, dG, dH, dI, fy, fz, fA, fB, fC, aM, aN, aO, aP, K, dJ, dK int32
	var dL, bF, bG, bH, bI, bJ, bK, bL, aQ, aR, aS, aT, aU, aV, aW, bM int32
	var dM, dN, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var dO, dP, y, z, A, B, C, D, aX, aY, aZ, a0, a1, a2, dQ, dR int32
	var aj, ak, al, am, an, bN, a3, a4, a5, a6, a7, a8, dS, dT, ao, ap int32
	var aq, ar, as, a9, ba, bb, bc, bd, dU, dV, at, au, av, be, dW, bO int32
	var aw, ax, ay, az, dX, dY, E, F, G, dZ, d0, d1, d2, o, bf, d3 int32
	var d4, bg, d5, d6, bh, d7, d8, d9, ea, fD, fE, fF, fG, fH, bi, eb int32
	var ec, bj, ed, ee, bk, ef, eg, eh, aA int32
	var fI, fJ int64
	_, _, _, _, _, _, _ = eo, er, ex, fg, fj, fC, fH
	bP = 0
	ei = m.G0
	b = ei - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 0
	bQ = m.G1
	fI = *(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fJ
	if l3 == bP {
		goto w
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aB < 0 {
		goto a
	}
	if aB == 0 {
		goto w
	}
	bR = l1 + l2<<2
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aC + 45124
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aC + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aC + 107070
	ep = m.G16
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_Format(m, eq, aC+106450, b+16)
	a = m.M
c:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bj == 0 {
		goto h
	}
	ed = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ed {
		goto h
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = ee
	if ee != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
h:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bk == 0 {
		goto i
	}
	ef = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ef {
		goto i
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = eg
	if eg != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
i:
	eh = m.G1
	Fn6255(m, eh+45085, 1663, eh+2714)
	a = m.M
	aA = 0
d:
	m.G0 = b + 192
	return aA
a:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bi == 0 {
		goto c
	}
	eb = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < eb {
		goto c
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = ec
	if ec != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	goto c
x:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aa != 0 {
		goto ac
	}
	d9 = b + 160 | 4
ad:
	ea = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(d9)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ea + 45124
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fE
	fF = m.G16
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_Format(m, fG, ea+96562, b+48)
	a = m.M
	goto a
Z:
	bo = 0
	es = m.G1
	et = Fn6687(m, l3, bR, b+160, bo, b+144, l2, aB, es+45124, bo)
	a = m.M
	if et < bo {
		goto a
	}
	eu = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if eu != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b+128))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aD + 45124
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aD + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aD + 107070
	ev = m.G16
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_Format(m, ew, aD+106450, b+112)
	a = m.M
	goto a
w:
	if l2 != 1 {
		goto ab
	}
	bn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bn + 45124
	el = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = el
	em = m.G16
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_Format(m, en, bn+96562, b)
	a = m.M
	goto a
aa:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	bS = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bS {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = bS + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bl
	bm = 0
	ej = m.G1
	ek = Fn6687(m, l3, bR, b+160, bm, b+144, l2, aB, ej+45124, bm)
	a = m.M
	if ek < bm {
		goto a
	}
	goto x
ac:
	j = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if j == 0 {
		d9 = b + 160 | 8
		goto ad
	}
	ey = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[246])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+144))
	ez = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(ez)+72))
	if bU == 0 {
		goto af
	}
	eA = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, j, bT)
	a = m.M
	f = eA
ag:
	if f != 0 {
		goto ah
	}
	bV = m.G1
	Fn6255(m, bV+45085, 1670, bV+2714)
	a = m.M
	o = 0
e:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bf == 0 {
		goto j
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < d3 {
		goto j
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = d4
	if d4 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
j:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bg == 0 {
		goto k
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < d5 {
		goto k
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = d6
	if d6 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
k:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bh == 0 {
		aA = o
		goto d
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < d7 {
		aA = o
		goto d
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = d8
	if d8 != 0 {
		aA = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	aA = o
	goto d
af:
	eB = m.Env.PyObject_GetAttr(m, j, bT)
	a = m.M
	f = eB
	goto ag
ah:
	eC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eD = m.G11
	if eC != eD {
		goto y
	}
	eE = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, f)
	a = m.M
	if eE == 0 {
		goto y
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if bW <= 1073741823 {
		goto ai
	}
	c = f
l:
	eG = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[246])))
	eH = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(eH)+72))
	if b1 == 0 {
		goto aj
	}
	eI = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, aa, b0)
	a = m.M
	p = eI
ak:
	b2 = 1670
	if p != 0 {
		goto al
	}
	bq = 0
	aM = bq
	aN = bq
	aO = bq
	aP = b2
	K = c
m:
	dJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dJ {
		goto z
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dK
	if dK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
z:
	dL = 0
	bF = dL
	bG = aN
	bH = dL
	bI = aO
	bJ = aM
	bK = aP
	bL = 0
am:
	if bG == 0 {
		goto an
	}
	aQ = bF
	aR = bG
	aS = bH
	aT = bL
	aU = bI
	aV = bJ
	aW = bK
ao:
	bM = 0
	dM = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dM {
		L = aQ
		N = aS
		O = bM
		P = aT
		Q = aU
		R = aV
		S = aW
		goto f
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dN
	if dN != 0 {
		L = aQ
		N = aS
		O = bM
		P = aT
		Q = aU
		R = aV
		S = aW
		goto f
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	L = aQ
	N = aS
	O = bM
	P = aT
	Q = aU
	R = aV
	S = aW
f:
	if P == 0 {
		y = L
		z = N
		A = O
		B = Q
		C = R
		D = S
		goto b
	}
	T = L
	U = N
	V = O
	W = P
	X = Q
	Y = R
	Z = S
n:
	dO = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dO {
		y = T
		z = U
		A = V
		B = X
		C = Y
		D = Z
		goto b
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dP
	if dP != 0 {
		y = T
		z = U
		A = V
		B = X
		C = Y
		D = Z
		goto b
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	y = T
	z = U
	A = V
	B = X
	C = Y
	D = Z
b:
	if y == 0 {
		aj = z
		ak = A
		al = B
		am = C
		an = D
		goto o
	}
	aX = y
	aY = z
	aZ = A
	a0 = B
	a1 = C
	a2 = D
ap:
	dQ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dQ {
		aj = aY
		ak = aZ
		al = a0
		am = a1
		an = a2
		goto o
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = dR
	if dR != 0 {
		aj = aY
		ak = aZ
		al = a0
		am = a1
		an = a2
		goto o
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	aj = aY
	ak = aZ
	al = a0
	am = a1
	an = a2
o:
	bN = 0
	if aj == bN {
		ao = bN
		ap = ak
		aq = al
		ar = am
		as = an
		goto p
	}
	a3 = bN
	a4 = aj
	a5 = ak
	a6 = al
	a7 = am
	a8 = an
aq:
	dS = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dS {
		ao = a3
		ap = a5
		aq = a6
		ar = a7
		as = a8
		goto p
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = dT
	if dT != 0 {
		ao = a3
		ap = a5
		aq = a6
		ar = a7
		as = a8
		goto p
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	ao = a3
	ap = a5
	aq = a6
	ar = a7
	as = a8
p:
	if ap == 0 {
		at = ao
		au = aq
		av = ar
		be = as
		goto q
	}
	a9 = ao
	ba = ap
	bb = aq
	bc = ar
	bd = as
ar:
	dU = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dU {
		at = a9
		au = bb
		av = bc
		be = bd
		goto q
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = dV
	if dV != 0 {
		at = a9
		au = bb
		av = bc
		be = bd
		goto q
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	at = a9
	au = bb
	av = bc
	be = bd
q:
	dW = m.G1
	Fn6255(m, dW+45085, be, dW+2714)
	a = m.M
	bO = 0
	if av == bO {
		E = at
		F = bO
		G = au
		goto r
	}
	aw = at
	ax = bO
	ay = au
	az = av
A:
	dX = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dX {
		E = aw
		F = ax
		G = ay
		goto r
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dY
	if dY != 0 {
		E = aw
		F = ax
		G = ay
		goto r
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	E = aw
	F = ax
	G = ay
r:
	if G == 0 {
		goto s
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dZ {
		goto s
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = d0
	if d0 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
s:
	if E == 0 {
		o = F
		goto e
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d1 {
		o = F
		goto e
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d2
	if d2 != 0 {
		o = F
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	o = F
	goto e
B:
	if 1073741823 < bp {
		c = aE
		goto l
	}
	bZ = bp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bZ
	if bZ != 0 {
		c = aE
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = aE
	goto l
y:
	bY = m.Env.PySequence_List(m, f)
	a = m.M
	if bY != 0 {
		goto as
	}
	ab = 0
	aQ = ab
	aR = f
	aS = ab
	aT = ab
	aU = ab
	aV = ab
	aW = 1670
	goto ao
ai:
	bX = bW + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bX
	bp = bX
	aE = f
	goto B
as:
	eF = *(*int32)(unsafe.Add(a, uint32(f)))
	bp = eF
	aE = bY
	goto B
aj:
	eJ = m.Env.PyObject_GetAttr(m, aa, b0)
	a = m.M
	p = eJ
	goto ak
al:
	b3 = 0
	eK = m.Env.PyList_Extend(m, c, p)
	a = m.M
	if !(b3 <= eK) {
		aM = b3
		aN = p
		aO = 0
		aP = b2
		K = c
		goto m
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b4 {
		goto C
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b5
	if b5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
C:
	b6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b6 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = b6 + 1
at:
	eL = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[247])))
	eM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(eM)+72))
	if b8 == 0 {
		goto au
	}
	eN = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, j, b7)
	a = m.M
	n = eN
av:
	b9 = 0
	if n != 0 {
		goto aw
	}
	br = 0
	T = br
	U = br
	V = br
	W = h
	X = b9
	Y = c
	Z = 1673
	goto n
au:
	eO = m.Env.PyObject_GetAttr(m, j, b7)
	a = m.M
	n = eO
	goto av
aw:
	eP = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[248])))
	eQ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(eQ)+72))
	if cb == 0 {
		goto ax
	}
	eR = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, j, ca)
	a = m.M
	q = eR
ay:
	if q != 0 {
		goto az
	}
	cc = 0
	T = n
	U = cc
	V = cc
	W = h
	X = b9
	Y = c
	Z = 1675
	goto n
ax:
	eS = m.Env.PyObject_GetAttr(m, j, ca)
	a = m.M
	q = eS
	goto ay
az:
	eT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eU = m.G32
	if eT == eU {
		goto aA
	}
	r = 0
	H = h
	ch = b + 160 | 4
	ci = -2147483648
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = r
	eV = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[249])))
	if s != 0 {
		goto aC
	}
	cu = n
	cv = r
	cw = q
	cx = H
aD:
	bF = cu
	bG = cv
	bH = cw
	bI = 0
	bJ = c
	bK = 1671
	bL = cx
	goto am
aA:
	bs = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cd {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cd + 1
aE:
	ce = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ce {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = ce + 1
aF:
	cf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cf {
		goto D
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cg
	if cg != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	r = bt
	H = bs
	ch = b + 160
	ci = 1
	goto aB
aG:
	cy = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[235])))
	bu = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[250])))
	eX = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, eW, bu, eX)
	a = m.M
	if ac == 0 {
		goto aH
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cz {
		k = ac
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cz + 1
	k = ac
E:
	cC = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[235])))
	bv = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[251])))
	e2 = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, e1, bv, e2)
	a = m.M
	if ad == 0 {
		goto aI
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cD {
		t = ad
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cD + 1
	t = ad
F:
	e6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e7 = m.G32
	if e6 == e7 {
		goto aJ
	}
	cK = b + 160 | 4
	I = k
	u = 0
	cL = -2147483648
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = t
	cM = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = e8
	v = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[253])))
	if v == 0 {
		cW = t
		cX = I
		cY = u
		goto aL
	}
	cN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cN {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cN + 1
aM:
	e = m.Env.PyObject_Vectorcall(m, I, cK, cL, v)
	a = m.M
	if u == 0 {
		goto t
	}
	cO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cO {
		goto t
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cP
	if cP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	cQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cQ {
		goto G
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cR
	if cR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
G:
	cS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cS {
		goto H
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cT
	if cT != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
H:
	cU = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cU {
		goto I
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cV
	if cV != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
I:
	if e != 0 {
		goto aN
	}
	by = 0
	cW = by
	cX = by
	cY = by
aL:
	L = 0
	N = cW
	O = cX
	P = cY
	Q = d
	R = c
	S = 1681
	goto f
aC:
	cj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cj {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cj + 1
aO:
	d = m.Env.PyObject_Vectorcall(m, H, ch, ci, s)
	a = m.M
	if r == 0 {
		goto u
	}
	ck = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ck {
		goto u
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cl
	if cl != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	cm = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cm {
		goto J
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cn
	if cn != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	co = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < co {
		goto K
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cp
	if cp != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
K:
	cq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cq {
		goto L
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cr
	if cr != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
L:
	cs = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cs {
		goto M
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ct
	if ct != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
M:
	if d != 0 {
		goto aG
	}
	aF = 0
	cu = aF
	cv = aF
	cw = aF
	cx = aF
	goto aD
N:
	a9 = 0
	ba = k
	bb = d
	bc = c
	bd = 1683
	goto ar
v:
	dF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dF {
		goto O
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dG
	if dG != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	dH = 0
	dI = 1678
	fy = Fn6738(m)
	a = m.M
	if fy != 0 {
		y = aL
		z = dH
		A = w
		B = d
		C = c
		D = dI
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bE
	fz = m.G1
	fA = m.G34
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = m.Env.PyErr_Format(m, fB, fz+55352, b+96)
	a = m.M
	y = aL
	z = dH
	A = w
	B = d
	C = c
	D = dI
	goto b
P:
	dD = m.G1
	Fn6255(m, dD+45085, 1681, dD+2714)
	a = m.M
	dE = 0
	aw = dE
	ax = dE
	ay = d
	az = c
	goto A
aH:
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA == 0 {
		goto aP
	}
	eY = m.G20
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = m.Env.PyErr_GivenExceptionMatches(m, cA, eZ)
	a = m.M
	if e0 == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aP:
	cB = Fn6258(m, bu)
	a = m.M
	if cB == 0 {
		goto P
	}
	k = cB
	goto E
aI:
	cE = m.Env.PyErr_Occurred(m)
	a = m.M
	if cE == 0 {
		goto aQ
	}
	e3 = m.G20
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = m.Env.PyErr_GivenExceptionMatches(m, cE, e4)
	a = m.M
	if e5 == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	cF = Fn6258(m, bv)
	a = m.M
	if cF == 0 {
		goto N
	}
	t = cF
	goto F
aJ:
	bw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cG {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cG + 1
aR:
	cH = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cH {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cH + 1
aS:
	cI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cI {
		goto Q
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cJ
	if cJ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	cK = b + 160
	I = bw
	u = bx
	cL = 1
	goto aK
aN:
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e9 = m.G13
	if cZ == e9 {
		goto aT
	}
	fa = m.G11
	if cZ != fa {
		goto aU
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c0 != 3 {
		ae = c0
		goto R
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < c2 {
		bz = c1
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = c2 + 1
	fb = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bz = fb
aV:
	aH = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < c3 {
		c4 = bz
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = c3 + 1
	fc = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c4 = fc
aW:
	bA = *(*int32)(unsafe.Add(a, uint32(c4)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if c5 <= 1073741823 {
		dd = aH
		de = c5
		bC = bA
		df = aG
		goto S
	}
	af = aH
	ag = bA
	ah = aG
T:
	dg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dg {
		x = af
		i = ag
		l = ah
		goto g
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dh
	if dh == 0 {
		dn = af
		do = ag
		dp = ah
		dq = e
		goto U
	}
	x = af
	i = ag
	l = ah
g:
	fq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[254])))
	fr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(fr)+76))
	if ds == 0 {
		goto aX
	}
	fs = m.T0[ds].(func(*base.Module, int32, int32, int32) int32)(m, d, dr, l)
	a = m.M
	dt = fs
aY:
	if 0 <= dt {
		goto aZ
	}
	aX = x
	aY = i
	aZ = l
	a0 = d
	a1 = c
	a2 = 1678
	goto ap
U:
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
	x = dn
	i = do
	l = dp
	goto g
a0:
	di = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < di {
		goto V
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dj
	if dj != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
V:
	fk = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(fl)+112))
	w = m.T0[aK].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if w != 0 {
		goto a1
	}
	dk = 0
	aL = dk
	bD = dk
	bE = fk + 29262
	goto v
W:
	aM = c
	aN = 0
	aO = d
	aP = 1678
	K = e
	goto m
aU:
	g = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if g != 0 {
		goto a0
	}
	goto W
S:
	*(*int32)(unsafe.Add(a, uint32(bC))) = de + 1
	af = dd
	ag = bC
	ah = df
	goto T
a2:
	aI = *(*int32)(unsafe.Add(a, uint32(e)+16))
	da = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < da {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = da + 1
a3:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	db = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < db {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = db + 1
a4:
	bB = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dc = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741824 <= dc {
		af = aJ
		ag = bB
		ah = aI
		goto T
	}
	dd = aJ
	de = dc
	bC = bB
	df = aI
	goto S
R:
	if ae < 4 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 3
	fd = m.G1
	fe = m.G34
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.Env.PyErr_Format(m, ff, fd+106534, b+64)
	a = m.M
	goto W
aT:
	c6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c6 == 3 {
		goto a2
	}
	ae = c6
	goto R
a5:
	c7 = 0
	if ae < c7 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ae
	c8 = m.G1
	if ae == 1 {
		goto a7
	}
	c9 = 29262
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c8 + c9
	fh = m.G34
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = m.Env.PyErr_Format(m, fi, c8+55352, b+80)
	a = m.M
a6:
	aM = c
	aN = c7
	aO = d
	aP = 1678
	K = e
	goto m
a7:
	c9 = 107070
	goto a8
a1:
	fm = m.G1
	J = m.T0[aK].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if J == 0 {
		aL = 0
		bD = 1
		bE = fm + 107070
		goto v
	}
	fn = m.G1
	ai = m.T0[aK].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if ai == 0 {
		aL = J
		bD = 2
		bE = fn + 29262
		goto v
	}
	fo = m.T0[aK].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	fp = Fn6741(m, fo, 3)
	a = m.M
	if !(0 <= fp) {
		T = J
		U = ai
		V = w
		W = g
		X = d
		Y = c
		Z = 1678
		goto n
	}
	dl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dl {
		x = J
		i = ai
		l = w
		goto g
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dm
	if dm != 0 {
		x = J
		i = ai
		l = w
		goto g
	}
	dn = J
	do = ai
	dp = w
	dq = g
	goto U
aX:
	ft = m.Env.PyObject_SetAttr(m, d, dr, l)
	a = m.M
	dt = ft
	goto aY
aZ:
	du = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < du {
		goto X
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dv
	if dv != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
X:
	fu = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[255])))
	fv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(fv)+76))
	if dx == 0 {
		goto a9
	}
	fw = m.T0[dx].(func(*base.Module, int32, int32, int32) int32)(m, d, dw, i)
	a = m.M
	dy = fw
ba:
	dz = 0
	if dz <= dy {
		goto bb
	}
	a3 = x
	a4 = i
	a5 = dz
	a6 = d
	a7 = c
	a8 = 1680
	goto aq
a9:
	fx = m.Env.PyObject_SetAttr(m, d, dw, i)
	a = m.M
	dy = fx
	goto ba
bb:
	dA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dA {
		goto Y
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dB
	if dB != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Y:
	dC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dC {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dC + 1
bc:
	aw = x
	ax = d
	ay = d
	az = c
	goto A
an:
	L = bF
	N = bH
	O = 0
	P = bL
	Q = bI
	R = bJ
	S = bK
	goto f
}
func Fn6911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bd, dM, b, dN, aK, aL, be, aM, dO, dP, z, aq, dQ, dR, dS, ar int32
	var bf, aN, bg, dT, aO, dU, J, bh, as, dV, dW, dX, bi, bj, bk, dY int32
	var dZ, d0, bl, o, d1, d2, aP, aQ, bm, bn, bo, bp, H, K, bq, br int32
	var bs, k, bt, bu, bv, bw, bx, by, d3, aR, d4, L, bz, bA, d5, d6 int32
	var d7, bB, n, d8, bC, d9, bD, ea, eb, p, aS, bE, ec, bF, ed, bG int32
	var ee, ef, l, bH, bI, eg, bJ, eh, bK, ei, ej, aT, bL, ek, el, em int32
	var en, aU, bM, N, bN, bO, eo, ep, aV, aW, bP, bQ, bR, bS, bT, I int32
	var bU, O, bV, i, bW, bX, bY, bZ, b0, b1, b2, eq, er, b3, b4, b5 int32
	var b6, b7, at, b8, es, b9, et, aX, au, av, aw, ca, ax, d, P, cb int32
	var q, g, h, eu, ev, cc, ew, aY, cd, aZ, ce, a0, cf, a1, cg, ch int32
	var ex, ey, ez, a2, ci, cj, ck, cl, cm, cn, e, ay, co, eA, eB, cp int32
	var cq, az, cr, eC, cs, a3, ct, cu, Q, eD, eE, eF, eG, cv, cw, cx int32
	var eH, eI, eJ, aA, cy, a4, cz, a5, cA, cB, R, S, cC, cD, j, cE int32
	var cF, eK, a6, u, T, eL, eM, cG, cH, cI, cJ, cK, f, c, cL, cM int32
	var cN, cO, a7, cP, aB, eN, U, eO, eP, a8, eQ, eR, eS, eT, cQ, r int32
	var eU, eV, eW, eX, eY, a9, cR, cS, cT, eZ, e0, V, e1, e2, ba, e3 int32
	var e4, e5, cU, s, e6, e7, e8, e9, fa, bb, cV, cW, fb, W, cX, cY int32
	var aC, X, cZ, fc, c0, c1, fd, fe, ff, c2, fg, c3, c4, bc, fh, c5 int32
	var fi, c6, fj, c7, fk, fl, c8, c9, da, db, dc, fm, dd, de, fn, fo int32
	var fp, t, A, B, C, D, df, dg, dh, di, dj, dk, dl, dm, Y, Z int32
	var aa, ab, ac, ad, ae, dn, af, ag, ah, do, ai, aj, ak, al, am, an int32
	var ao, dp, dq, E, F, aD, aE, aF, G, dr, ds, dt, du, dv, dw, dx int32
	var aG, aH, aI, dy, dz, dA, dB, dC, v, w, x, y, dD, dE, dF, dG int32
	var dH, dI, aJ, dJ, dK, dL, ap int32
	var fq int64
	var fr float64
	_, _, _, _, _ = dS, dX, eG, eJ, fp
	bd = 0
	dM = m.G0
	b = dM - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bd
	dN = m.G1
	fq = *(*int64)(unsafe.Add(a, uint32(dN)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fq
	if l3 == bd {
		goto E
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aK < 0 {
		goto b
	}
	if aK == 0 {
		goto E
	}
	switch l2 {
	case 0:
		goto F
	case 1:
		goto ao
	default:
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as + 8271
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as + 107070
	dV = m.G16
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_Format(m, dW, as+106450, b+48)
	a = m.M
b:
	dL = m.G1
	Fn6255(m, dL+8255, 2413, dL+2714)
	a = m.M
	ap = 0
d:
	m.G0 = b + 112
	return ap
c:
	if y == 0 {
		goto n
	}
	dD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dD {
		goto n
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dE
	if dE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	if x == 0 {
		goto o
	}
	dF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dF {
		goto o
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dG
	if dG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	if v == 0 {
		goto p
	}
	dH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dH {
		goto p
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dI
	if dI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aJ == 0 {
		ap = w
		goto d
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dJ {
		ap = w
		goto d
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dK
	if dK != 0 {
		ap = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	ap = w
	goto d
G:
	dC = m.G1
	Fn6255(m, dC+8255, dB, dC+2714)
	a = m.M
	v = dy
	w = 0
	x = dz
	y = dA
	goto c
e:
	dy = 0
	dz = aG
	dA = aH
	dB = aI
	goto G
H:
	dx = 0
	aG = dx
	aH = dx
	aI = 2414
	goto e
q:
	d1 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d2 = m.G32
	if d1 == d2 {
		goto aq
	}
	H = 0
	K = o
	bq = b + 108
	br = -2147483647
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	bs = 0
	k = Fn6235(m, K, bq, br, bs)
	a = m.M
	if H == bs {
		goto r
	}
	bt = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bt {
		goto r
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bu
	if bu != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
r:
	bv = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bv {
		goto I
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bw
	if bw != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
I:
	bx = 0
	if k != 0 {
		goto as
	}
	aG = bx
	aH = 0
	aI = 2414
	goto e
at:
	bk = m.Env.PyErr_Occurred(m)
	a = m.M
	if bk == 0 {
		goto au
	}
	dY = m.G20
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_GivenExceptionMatches(m, bk, dZ)
	a = m.M
	if d0 == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	bl = Fn6258(m, aO)
	a = m.M
	if bl == 0 {
		goto H
	}
	o = bl
	goto q
av:
	if z == 0 {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bi {
		goto b
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bj
	if bj != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto b
s:
	bg = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[235])))
	aO = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[257])))
	dU = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dT, aO, dU)
	a = m.M
	if J == 0 {
		goto at
	}
	bh = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bh {
		o = J
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bh + 1
	o = J
	goto q
E:
	if l2 != 1 {
		goto ap
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	bf = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bf {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bf + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ar
	aN = ar
	goto s
F:
	aM = 0
	dO = m.G1
	dP = Fn6687(m, l3, l1+l2<<2, b+104, aM, b+100, l2, aK, dO+8271, aM)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if dP < aM {
		goto av
	}
	if l2 != 0 {
		aN = z
		goto s
	}
	if z != 0 {
		aN = z
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aq + 8271
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aq + 107070
	dQ = m.G16
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_Format(m, dR, aq+106450, b+80)
	a = m.M
	goto b
ao:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < be {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = be + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aL
	goto F
aq:
	aP = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bm {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bm + 1
ay:
	bn = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bn {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bn + 1
az:
	bo = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bo {
		goto J
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bp
	if bp != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
J:
	H = aQ
	K = aP
	bq = b + 104
	br = 2
	goto ar
as:
	by = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[235])))
	aR = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[258])))
	d4 = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, d3, aR, d4)
	a = m.M
	if L == 0 {
		goto aA
	}
	bz = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bz {
		n = L
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bz + 1
	n = L
K:
	d8 = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[259])))
	d9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(d9)+72))
	if bD == 0 {
		goto aB
	}
	ea = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, k, bC)
	a = m.M
	p = ea
aC:
	aS = 0
	if p != 0 {
		goto aD
	}
	bE = 0
	af = aS
	ag = bE
	ah = bE
f:
	do = 0
	ai = af
	aj = ag
	ak = do
	al = do
	am = n
	an = 2416
	ao = ah
L:
	dp = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dp {
		E = ai
		F = aj
		aD = ak
		aE = al
		aF = an
		G = ao
		goto t
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dq
	if dq != 0 {
		E = ai
		F = aj
		aD = ak
		aE = al
		aF = an
		G = ao
		goto t
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	E = ai
	F = aj
	aD = ak
	aE = al
	aF = an
	G = ao
t:
	if E == 0 {
		goto u
	}
	dr = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dr {
		goto u
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ds
	if ds != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
u:
	if F == 0 {
		goto v
	}
	dt = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dt {
		goto v
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = du
	if du != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
v:
	if G == 0 {
		goto w
	}
	dv = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dv {
		goto w
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dw
	if dw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
w:
	dy = aE
	dz = aD
	dA = k
	dB = aF
	goto G
M:
	aG = bx
	aH = k
	aI = 2415
	goto e
aA:
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA == 0 {
		goto aE
	}
	d5 = m.G20
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_GivenExceptionMatches(m, bA, d6)
	a = m.M
	if d7 == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	bB = Fn6258(m, aR)
	a = m.M
	if bB == 0 {
		goto M
	}
	n = bB
	goto K
aB:
	eb = m.Env.PyObject_GetAttr(m, k, bC)
	a = m.M
	p = eb
	goto aC
aD:
	ec = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[260])))
	ed = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(ed)+72))
	if bG == 0 {
		goto aF
	}
	ee = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, p, bF)
	a = m.M
	l = ee
aG:
	if l != 0 {
		goto aH
	}
	af = aS
	ag = p
	ah = 0
	goto f
aF:
	ef = m.Env.PyObject_GetAttr(m, p, bF)
	a = m.M
	l = ef
	goto aG
aH:
	bH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bH {
		goto N
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bI
	if bI != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
N:
	eg = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[261])))
	eh = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(eh)+64))
	if bK == 0 {
		goto aI
	}
	ei = m.G1
	ej = m.Env.Py_EnterRecursiveCall(m, ei+14230)
	a = m.M
	if ej == 0 {
		goto aJ
	}
	af = aS
	ag = 0
	ah = l
	goto f
O:
	af = 0
	ag = dn
	ah = l
	goto f
P:
	bN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bN {
		goto Q
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bO
	if bO != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	eo = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ep = m.G32
	if eo == ep {
		goto aK
	}
	bT = b + 108
	I = 0
	bU = -2147483647
	O = n
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	bV = 0
	i = Fn6235(m, O, bT, bU, bV)
	a = m.M
	if I == bV {
		goto x
	}
	bW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bW {
		goto x
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bX
	if bX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
x:
	bY = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bY {
		goto R
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bZ
	if bZ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
R:
	b0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b0 {
		goto S
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b1
	if b1 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
S:
	if i != 0 {
		goto aM
	}
	aG = 0
	aH = k
	aI = 2415
	goto e
aI:
	aU = 0
	bM = m.Env.PyObject_Call(m, l, bJ, aU)
	a = m.M
	if bM == aU {
		dn = aU
		goto O
	}
	N = bM
	goto P
aJ:
	aT = 0
	bL = m.T0[bK].(func(*base.Module, int32, int32, int32) int32)(m, l, bJ, aT)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bL != 0 {
		N = bL
		goto P
	}
	ek = m.Env.PyErr_Occurred(m)
	a = m.M
	if ek != 0 {
		dn = aT
		goto O
	}
	el = m.G1
	em = m.G24
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	m.Env.PyErr_SetString(m, en, el+53042)
	a = m.M
	af = 0
	ag = aT
	ah = l
	goto f
aK:
	aV = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bP {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bP + 1
aN:
	bQ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bQ {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bQ + 1
aO:
	bR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bR {
		goto T
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bS
	if bS != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
T:
	bT = b + 104
	I = aW
	bU = 2
	O = aV
	goto aL
aM:
	b2 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eq = m.G11
	if b2 == eq {
		goto aP
	}
	er = m.G13
	if b2 != er {
		goto aQ
	}
aP:
	b3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if b3 <= 1073741823 {
		goto aR
	}
	ax = 0
	d = i
	P = 0
y:
	cb = 0
	q = ax
	g = cb
	h = cb
z:
	if P != 0 {
		goto aS
	}
	eu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ev = m.G11
	cc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eu != ev {
		goto aT
	}
	if cc <= q {
		goto g
	}
	ew = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(ew+q<<2)))
	cd = *(*int32)(unsafe.Add(a, uint32(aY)))
	if cd < 1073741824 {
		a0 = aY
		cf = cd
		goto U
	}
	a1 = aY
V:
	e = a1
	ay = q + 1
aU:
	co = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eA = m.G13
	if co == eA {
		goto aV
	}
	eB = m.G11
	if co != eB {
		goto aW
	}
	cp = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cp != 2 {
		Q = cp
		goto W
	}
	cq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	az = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cr {
		cs = cq
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cr + 1
	eC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cs = eC
aX:
	a3 = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(a3)))
	if ct <= 1073741823 {
		a5 = a3
		cA = az
		cB = ct
		goto X
	}
	R = a3
	S = az
Y:
	cC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cC {
		f = R
		c = S
		goto h
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cD
	if cD == 0 {
		cI = R
		cJ = e
		cK = S
		goto Z
	}
	f = R
	c = S
h:
	if g == 0 {
		goto A
	}
	cL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cL {
		goto A
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cM
	if cM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	if h == 0 {
		goto B
	}
	cN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cN {
		goto B
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cO
	if cO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		aB = a7
		goto aY
	}
	cP = a7 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cP
	aB = cP
aY:
	eN = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[262])))
	eO = m.G5
	if U != eO {
		goto aZ
	}
	eP = m.G5
	if c != eP {
		goto i
	}
	X = aB
C:
	if 1073741823 < X {
		goto D
	}
	cZ = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cZ
	if cZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	fc = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[263])))
	if f == c0 {
		q = ay
		g = c
		h = f
		goto z
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fd = m.G27
	if c1 != fd {
		goto a0
	}
	fe = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bc = (fe ^ -1) & 1
aa:
	if bc == 0 {
		q = ay
		g = c
		h = f
		goto z
	}
	fh = m.G26
	c5 = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < c5 {
		goto a1
	}
	fi = m.G26
	*(*int32)(unsafe.Add(a, uint32(fi))) = c5 + 1
a1:
	c6 = *(*int32)(unsafe.Add(a, uint32(d)))
	fj = m.G26
	if 1073741823 < c6 {
		v = f
		w = fj
		x = c
		y = k
		goto c
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c7
	fk = m.G26
	if c7 != 0 {
		v = f
		w = fk
		x = c
		y = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	fl = m.G26
	v = f
	w = fl
	x = c
	y = k
	goto c
j:
	if ac == 0 {
		E = Y
		F = Z
		aD = aa
		aE = ab
		aF = ad
		G = ae
		goto t
	}
	ai = Y
	aj = Z
	ak = aa
	al = ab
	am = ac
	an = ad
	ao = ae
	goto L
ab:
	Y = dh
	Z = di
	aa = dj
	ab = dk
	ac = dl
	ad = dm
	ae = 0
	goto j
a:
	df = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < df {
		goto ac
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dg
	if dg != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ac:
	dh = 0
	di = 0
	dj = A
	dk = B
	dl = C
	dm = D
	goto ab
ad:
	if 1073741823 < aX {
		ax = au
		d = av
		P = aw
		goto y
	}
	ca = aX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ca
	if ca != 0 {
		ax = au
		d = av
		P = aw
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	ax = au
	d = av
	P = aw
	goto y
aQ:
	b6 = 2415
	b7 = 0
	at = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if at != 0 {
		goto a2
	}
	b8 = 0
	t = i
	A = b7
	B = b8
	C = b8
	D = b6
	goto a
aR:
	b4 = b3 + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = b4
	b5 = 0
	aX = b4
	au = b5
	av = i
	aw = b5
	goto ad
a2:
	es = *(*int32)(unsafe.Add(a, uint32(at)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(es)+112))
	if b9 == 0 {
		t = i
		A = b7
		B = 0
		C = at
		D = b6
		goto a
	}
	et = *(*int32)(unsafe.Add(a, uint32(i)))
	aX = et
	au = -1
	av = at
	aw = b9
	goto ad
ae:
	c9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c9 {
		goto af
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = da
	if da != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
af:
	db = 2415
	dc = 0
	fm = Fn6738(m)
	a = m.M
	if fm != 0 {
		dh = dc
		di = u
		dj = g
		dk = h
		dl = d
		dm = db
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c8
	dd = m.G1
	if u != 0 {
		goto a3
	}
	de = 29262
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dd + de
	fn = m.G34
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = m.Env.PyErr_Format(m, fo, dd+55352, b+32)
	a = m.M
	Y = dc
	Z = u
	aa = g
	ab = h
	ac = d
	ad = db
	ae = 0
	goto j
g:
	ci = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ci {
		goto ag
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cj
	if cj != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ag:
	ck = m.G14
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < cl {
		cn = ck
		goto a5
	}
	cm = m.G14
	*(*int32)(unsafe.Add(a, uint32(cm))) = cl + 1
	cn = cm
a5:
	v = h
	w = cn
	x = g
	y = k
	goto c
aS:
	cg = m.T0[P].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if cg != 0 {
		e = cg
		ay = q
		goto aU
	}
	ch = m.Env.PyErr_Occurred(m)
	a = m.M
	if ch == 0 {
		goto g
	}
	ex = m.G15
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = Fn6292(m, ch, ey)
	a = m.M
	if ez != 0 {
		goto a6
	}
	a2 = 0
	ai = a2
	aj = a2
	ak = g
	al = h
	am = d
	an = 2415
	ao = a2
	goto L
U:
	*(*int32)(unsafe.Add(a, uint32(a0))) = cf + 1
	a1 = a0
	goto V
aT:
	if cc <= q {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d+16+q<<2)))
	ce = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ce {
		a1 = aZ
		goto V
	}
	a0 = aZ
	cf = ce
	goto U
a6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
Z:
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
	f = cI
	c = cK
	goto h
aW:
	j = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if j != 0 {
		goto a7
	}
	t = e
	A = g
	B = h
	C = d
	D = 2415
	goto a
X:
	*(*int32)(unsafe.Add(a, uint32(a5))) = cB + 1
	R = a5
	S = cA
	goto Y
a8:
	aA = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cy {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cy + 1
a9:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cz = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741824 <= cz {
		R = a4
		S = aA
		goto Y
	}
	a5 = a4
	cA = aA
	cB = cz
	goto X
W:
	if Q < 3 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	eD = m.G1
	eE = m.G34
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = m.Env.PyErr_Format(m, eF, eD+106534, b)
	a = m.M
	t = e
	A = g
	B = h
	C = d
	D = 2415
	goto a
aV:
	cu = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cu == 2 {
		goto a8
	}
	Q = cu
	goto W
ba:
	cv = 2415
	if Q < 0 {
		t = e
		A = g
		B = h
		C = d
		D = cv
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	cw = m.G1
	if Q == 1 {
		goto bb
	}
	cx = 29262
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cw + cx
	eH = m.G34
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_Format(m, eI, cw+55352, b+16)
	a = m.M
	t = e
	A = g
	B = h
	C = d
	D = cv
	goto a
bb:
	cx = 107070
	goto bc
a7:
	cE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cE {
		goto ah
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cF
	if cF != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ah:
	eK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(eK)+112))
	u = m.T0[a6].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if u == 0 {
		c8 = 0
		goto ae
	}
	T = m.T0[a6].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if T == 0 {
		c8 = 1
		goto ae
	}
	eL = m.T0[a6].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	eM = Fn6741(m, eL, 2)
	a = m.M
	if !(0 <= eM) {
		Y = T
		Z = u
		aa = g
		ab = h
		ac = d
		ad = 2415
		ae = j
		goto j
	}
	cG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cG {
		f = T
		c = u
		goto h
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cH
	if cH != 0 {
		f = T
		c = u
		goto h
	}
	cI = T
	cJ = j
	cK = u
	goto Z
k:
	t = c
	A = c
	B = f
	C = d
	D = aC
	goto a
ai:
	if cT == 0 {
		goto bd
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(c)))
	X = eZ
	goto C
i:
	cQ = 2418
	r = m.Env.PyObject_RichCompare(m, c, U, int32(2))
	a = m.M
	if r == 0 {
		aC = cQ
		goto k
	}
	eU = m.G26
	if r == eU {
		goto aj
	}
	eV = m.G14
	if r == eV {
		goto aj
	}
	eW = m.G5
	if r != eW {
		goto be
	}
aj:
	eX = m.G26
	a9 = base.B2i32(r == eX)
bf:
	cR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cR {
		goto ak
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cS
	if cS != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ak:
	if a9 < 0 {
		aC = cQ
		goto k
	}
	cT = a9
	goto ai
aZ:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eQ = m.G25
	if a8 == eQ {
		goto i
	}
	eR = m.G27
	if a8 != eR {
		goto bg
	}
	if c == U {
		X = aB
		goto C
	}
	goto i
bg:
	eS = m.G33
	if a8 != eS {
		goto i
	}
	if c == U {
		X = aB
		goto C
	}
	eT = m.Env.PyUnicode_Equal(m, c, U)
	a = m.M
	cT = base.B2i32(eT != 0)
	goto ai
be:
	eY = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	a9 = eY
	goto bf
bd:
	e0 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[264])))
	e1 = m.G5
	if V != e1 {
		goto bh
	}
	e2 = m.G5
	if c != e2 {
		goto l
	}
	W = 1
m:
	cX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cX {
		goto al
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cY
	if cY != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
al:
	if W == 0 {
		q = ay
		g = c
		h = f
		goto z
	}
	goto D
bi:
	fb = m.Env.PyUnicode_Equal(m, c, V)
	a = m.M
	W = base.B2i32(fb != 0)
	goto m
l:
	cU = 2418
	s = m.Env.PyObject_RichCompare(m, c, V, int32(2))
	a = m.M
	if s == 0 {
		aC = cU
		goto k
	}
	e6 = m.G26
	if s == e6 {
		goto am
	}
	e7 = m.G14
	if s == e7 {
		goto am
	}
	e8 = m.G5
	if s != e8 {
		goto bj
	}
am:
	e9 = m.G26
	bb = base.B2i32(s == e9)
bk:
	cV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cV {
		goto an
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cW
	if cW != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
an:
	if bb < 0 {
		aC = cU
		goto k
	}
	W = bb
	goto m
bh:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e3 = m.G25
	if ba == e3 {
		goto l
	}
	e4 = m.G27
	if ba != e4 {
		goto bl
	}
	if c != V {
		goto l
	}
	W = 1
	goto m
bl:
	e5 = m.G33
	if ba != e5 {
		goto l
	}
	if c != V {
		goto bi
	}
	W = 1
	goto m
bj:
	fa = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	bb = fa
	goto bk
a0:
	ff = m.G25
	if c1 == ff {
		fr = *(*float64)(unsafe.Add(a, uint32(f)+8))
		bc = base.F64_ne(fr, float64(0))
		goto aa
	}
	c2 = 0
	fg = m.Env.PyObject_RichCompare(m, f, c0, int32(3))
	a = m.M
	c3 = Fn6765(m, fg)
	a = m.M
	if c2 <= c3 {
		bc = c3
		goto aa
	}
	c4 = 0
	Y = c4
	Z = c4
	aa = c
	ab = f
	ac = d
	ad = 2418
	ae = c2
	goto j
a3:
	de = 107070
	goto a4
}
func Fn9660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dc, b, aS, dd, an, aT, aE, aU, aF, aV, de, df, aG, aW, aH, aX int32
	var ao, dg, dh, di, dj, dk, aY, aI, aJ, aZ, dl, a0, a1, aK, x, y int32
	var dm, dn, do, dp, a2, f, c, a3, ap, aq, a4, a5, a6, a7, a8, dq int32
	var dr, ds, dt, o, aL, a9, du, dv, ba, ar, bb, dw, dx, bc, bd, dy int32
	var dz, dA, dB, dC, dD, dE, dF, i, be, bf, dG, dH, bg, dI, as, z int32
	var k, bh, bi, bj, dJ, dK, dL, dM, dN, dO, dP, dQ, bk, bl, dR, A int32
	var B, aM, at, S, bm, bn, bo, C, e, h, l, bp, bq, br, bs, dS int32
	var dT, D, aN, bt, bu, bv, dU, dV, dW, dX, dY, dZ, d0, d1, d2, bw int32
	var d3, aO, d4, T, bx, by, d5, d6, d7, bz, p, d8, d9, aP, aQ, bA int32
	var bB, bC, bD, E, U, bE, bF, au, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, ea, bR, F, g, bS, bT, G, bU, bV, bW, bX, bY, bZ int32
	var b0, eb, ec, ed, ee, q, b1, b2, b3, b4, ef, eg, eh, ei, v, b5 int32
	var b6, b7, b8, b9, ca, cb, cc, d, cd, ce, cf, cg, ej, ek, el, em int32
	var w, aR, en, ch, ci, cj, ck, cl, cm, eo, ep, cn, av, co, eq, er int32
	var cp, cq, es, et, eu, ev, ew, ex, ey, ez, j, cr, eA, eB, cs, eC int32
	var H, n, aw, ct, cu, cv, eD, eE, eF, eG, eH, eI, eJ, eK, cw, cx int32
	var eL, I, J, ax, V, cy, cz, cA, cB, cC, cD, cE, cF, W, X, K int32
	var Y, Z, aa, cG, cH, ab, ac, ad, ae, af, cI, cJ, r, s, t, u int32
	var L, N, O, P, Q, R, cK, ag, ah, ay, ai, aj, ak, cL, cM, cN int32
	var cO, cP, cQ, cR, cS, cT, cU, az, cV, cW, aA, cX, cY, al, aB, eM int32
	var eN, eO, aC, cZ, c0, aD, c1, c2, c3, am int32
	var eP, eQ, eR, c4, c5, eS, eT, c6, c7, eU, eV, c8, c9 int64
	var da, eW, eX, db, eY float64
	_, _ = di, eO
	dc = m.G0
	b = dc - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aS = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dd
	eP = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[266])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eP
	if l3 == 0 {
		goto y
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if an < 0 {
		goto g
	}
	if an == 0 {
		goto y
	}
	aT = l1 + l2<<2
	switch l2 {
	case 0:
		goto af
	case 1:
		goto z
	case 2:
		goto ag
	default:
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao + 44958
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao + 29262
	dg = m.G16
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_Format(m, dh, ao+106450, b)
	a = m.M
h:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aD == 0 {
		goto o
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < c1 {
		goto o
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = c2
	if c2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
o:
	c3 = m.G1
	Fn9539(m, c3+44952, 274, c3+2456)
	a = m.M
	am = 0
i:
	m.G0 = b + 80
	return am
g:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aC == 0 {
		goto h
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cZ {
		goto h
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = c0
	if c0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	goto h
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aB + 44958
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aB + 29262
	eM = m.G16
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_Format(m, eN, aB+106450, b+32)
	a = m.M
	goto g
ai:
	al = x + 2
	goto b
aj:
	al = x + 3
	goto b
j:
	f = *(*int32)(unsafe.Add(a, uint32(b)+56))
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a3 + 1
ak:
	ap = m.Env.PyObject_Size(m, f)
	a = m.M
	if ap != -1 {
		goto al
	}
	aq = 0
	L = aq
	N = aq
	O = 275
	P = c
	Q = aq
	R = aq
c:
	cK = m.G1
	Fn9539(m, cK+44952, O, cK+2456)
	a = m.M
	ag = L
	ah = N
	ay = P
	ai = 0
	aj = Q
	ak = R
am:
	if ah == 0 {
		goto p
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cL {
		goto p
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cM
	if cM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
p:
	if ak == 0 {
		goto q
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cN {
		goto q
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cO
	if cO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
q:
	if ag == 0 {
		goto r
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cP {
		goto r
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cQ
	if cQ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
r:
	if aj == 0 {
		goto s
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cR {
		goto s
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cS
	if cS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
s:
	cT = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cT {
		goto A
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cU
	if cU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
A:
	az = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if az == 0 {
		goto t
	}
	cV = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cV {
		goto t
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cW
	if cW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
t:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aA == 0 {
		am = ai
		goto i
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cX {
		am = ai
		goto i
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cY
	if cY != 0 {
		am = ai
		goto i
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	am = ai
	goto i
B:
	aY = (2 - l2) & 3
	if aY == 0 {
		aK = l2
		goto an
	}
	aI = l2
	aJ = b + 56 + l2<<2
	aZ = aY
ao:
	dl = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if dl == 0 {
		al = aI
		goto b
	}
	a0 = aI + 1
	a1 = aZ + -1
	if a1 != 0 {
		aI = a0
		aJ = aJ + 4
		aZ = a1
		goto ao
	}
	aK = a0
an:
	if uint32(l2+1) < 3 {
		goto j
	}
	x = aK
	y = b + 56 + aK<<2
ap:
	dm = *(*int32)(unsafe.Add(a, uint32(y)))
	if dm == 0 {
		al = x
		goto b
	}
	dn = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if dn != 0 {
		goto aq
	}
	al = x + 1
	goto b
af:
	dj = m.G1
	dk = Fn9618(m, l3, aT, b+64, b+56, l2, an, dj+44958)
	a = m.M
	if dk < 0 {
		goto g
	}
	goto B
y:
	if l2 != 2 {
		goto ah
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aW {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = aW + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < aX {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = aX + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	goto j
z:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < aV {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = aV + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	de = m.G1
	df = Fn9618(m, l3, aT, b+64, b+56, l2, an, de+44958)
	a = m.M
	if df < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto B
ag:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < aU {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = aU + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE
	goto z
aq:
	do = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if do == 0 {
		goto ai
	}
	dp = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if dp == 0 {
		goto aj
	}
	a2 = x + 4
	if a2 != 2 {
		x = a2
		y = y + 16
		goto ap
	}
	goto j
al:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a4 + 1
av:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+52))
	a7 = *(*int32)(unsafe.Add(a, uint32(a5)+56))
	if a7 == 0 {
		goto C
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if a8 == 0 {
		goto C
	}
	dq = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, f, c)
	a = m.M
	o = dq
D:
	if o != 0 {
		goto aw
	}
	aL = 0
	L = aL
	N = c
	O = 277
	P = c
	Q = aL
	R = aL
	goto c
C:
	if a6 == 0 {
		goto ax
	}
	dr = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	if dr != 0 {
		ds = Fn9652(m, f, c)
		a = m.M
		o = ds
		goto D
	}
ax:
	dt = Fn9653(m, f, c)
	a = m.M
	o = dt
	goto D
aw:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	du = m.G27
	dv = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[267])))
	if a9 != du {
		goto ay
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ar&1 == 0 {
		goto az
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bb + 1
aA:
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[268])))
	as = ar
	z = dx
	k = c
aB:
	if as&1 == 0 {
		goto aC
	}
	bh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bh {
		at = z
		S = k
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bh + 1
	at = z
	S = k
E:
	bm = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bm {
		goto F
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bn
	if bn != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
F:
	bo = m.Env.PyLong_FromSsize_t(m, ap)
	a = m.M
	if bo != 0 {
		goto aD
	}
	L = at
	N = c
	O = 280
	P = c
	Q = 0
	R = o
	goto c
a:
	L = r
	N = c
	O = t
	P = s
	Q = u
	R = o
	goto c
u:
	cI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cI {
		r = ac
		s = ad
		t = ae
		u = af
		goto a
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cJ
	if cJ != 0 {
		r = ac
		s = ad
		t = ae
		u = af
		goto a
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	r = ac
	s = ad
	t = ae
	u = af
	goto a
k:
	cG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cG {
		goto G
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cH
	if cH != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
G:
	if W == 0 {
		r = X
		s = Y
		t = Z
		u = aa
		goto a
	}
	ab = W
	ac = X
	ad = Y
	ae = Z
	af = aa
	goto u
d:
	if A != 0 {
		at = A
		S = B
		goto E
	}
	aM = 0
	W = aM
	X = aM
	K = B
	Y = c
	Z = 279
	aa = aM
	goto k
aE:
	bk = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if bi != 0 {
		goto aF
	}
	bl = bk
aG:
	dR = m.Env.PyLong_FromLong(m, bl+1)
	a = m.M
	A = dR
	B = k
	goto d
aH:
	dO = m.G25
	if bf != dO {
		goto aI
	}
	eW = *(*float64)(unsafe.Add(a, uint32(i)+8))
	dP = m.Env.PyFloat_FromDouble(m, base.F64_add(eW, float64(1)))
	a = m.M
	A = dP
	B = i
	goto d
l:
	if i != 0 {
		goto aJ
	}
	be = 0
	L = be
	N = c
	O = 279
	P = c
	Q = be
	R = o
	goto c
ay:
	dD = m.G25
	if a9 != dD {
		goto aK
	}
	da = *(*float64)(unsafe.Add(a, uint32(c)+8))
	dE = m.Env.PyFloat_FromDouble(m, base.F64_add(da, da))
	a = m.M
	i = dE
	goto l
az:
	if ar&-8 != 8 {
		goto aL
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ar&2 != 0 {
		goto aM
	}
	bd = bc
aN:
	dy = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(bd)<<1)
	a = m.M
	i = dy
	goto l
aL:
	dz = m.G27
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+48))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+8))
	dC = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, ba, c)
	a = m.M
	i = dC
	goto l
aM:
	bd = 0 - bc
	goto aN
aK:
	dF = m.Env.PyNumber_Multiply(m, ba, c)
	a = m.M
	i = dF
	goto l
aJ:
	bf = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dG = m.G27
	dH = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[268])))
	if bf != dG {
		goto aH
	}
	dI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	as = dI
	z = bg
	k = i
	goto aB
aC:
	bi = as & 2
	bj = int32(uint32(as) >> 3)
	if bj == 1 {
		goto aE
	}
	if bj != 2 {
		goto aO
	}
	eQ = int64(*(*uint32)(unsafe.Add(a, uint32(k)+16)))
	eR = int64(*(*uint32)(unsafe.Add(a, uint32(k)+12)))
	c4 = eQ<<30 | eR
	if bi != 0 {
		goto aP
	}
	c5 = c4
aQ:
	dJ = m.Env.PyLong_FromLongLong(m, c5+1)
	a = m.M
	A = dJ
	B = k
	goto d
aO:
	dK = m.G27
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+48))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.T0[dM].(func(*base.Module, int32, int32) int32)(m, k, z)
	a = m.M
	A = dN
	B = k
	goto d
aP:
	c5 = 0 - c4
	goto aQ
aI:
	dQ = m.Env.PyNumber_Add(m, i, bg)
	a = m.M
	A = dQ
	B = i
	goto d
aF:
	bl = 0 - bk
	goto aG
aD:
	C = bo
	e = at
	h = c
	l = 0
aR:
	bp = Fn9661(m, e, C)
	a = m.M
	if 0 <= bp {
		goto aS
	}
	ab = C
	ac = e
	ad = h
	ae = 280
	af = l
	goto u
H:
	r = e
	s = h
	t = 283
	u = g
	goto a
I:
	ab = cF
	ac = e
	ad = h
	ae = 283
	af = g
	goto u
J:
	L = cD
	N = c
	O = cE
	P = d
	Q = g
	R = o
	goto c
aT:
	cD = ax
	cE = 280
	goto J
aS:
	bq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bq {
		goto K
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = br
	if br != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
K:
	if bp == 0 {
		goto aU
	}
	bs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dS = m.G27
	dT = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[268])))
	if bs != dS {
		goto aV
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aN&1 == 0 {
		goto aW
	}
	bt = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bt {
		g = D
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bt + 1
	g = D
L:
	if l == 0 {
		goto v
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bS {
		goto v
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bT
	if bT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	G = m.Env.PyLong_FromSsize_t(m, ap)
	a = m.M
	if G == 0 {
		goto H
	}
	bU = Fn9661(m, g, G)
	a = m.M
	if bU < 0 {
		cF = G
		goto I
	}
	bV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bV {
		goto M
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bW
	if bW != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
M:
	if bU != 0 {
		goto aX
	}
	d = e
m:
	cd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+52))
	cf = *(*int32)(unsafe.Add(a, uint32(cd)+56))
	if cf == 0 {
		goto N
	}
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	if cg == 0 {
		goto N
	}
	ej = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, f, d)
	a = m.M
	w = ej
O:
	if w != 0 {
		goto aY
	}
	r = d
	s = h
	t = 286
	u = g
	goto a
e:
	if F != 0 {
		g = F
		goto L
	}
	r = e
	s = h
	t = 282
	u = l
	goto a
w:
	r = e
	s = h
	t = 292
	u = l
	goto a
P:
	ag = e
	ah = c
	ay = h
	ai = bR
	aj = l
	ak = o
	goto am
aZ:
	bP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bu != 0 {
		goto a0
	}
	bQ = bP
a1:
	ea = m.Env.PyLong_FromLong(m, bQ+1)
	a = m.M
	F = ea
	goto e
aU:
	d2 = m.Env.PyObject_SetItem(m, f, h, o)
	a = m.M
	if 0 <= d2 {
		goto a2
	}
	r = e
	s = h
	t = 291
	u = l
	goto a
aV:
	dZ = m.G25
	if bs != dZ {
		goto a3
	}
	eX = *(*float64)(unsafe.Add(a, uint32(e)+8))
	d0 = m.Env.PyFloat_FromDouble(m, base.F64_add(eX, float64(1)))
	a = m.M
	F = d0
	goto e
aW:
	bu = aN & 2
	bv = int32(uint32(aN) >> 3)
	if bv == 1 {
		goto aZ
	}
	if bv != 2 {
		goto a4
	}
	eS = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	eT = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	c6 = eS<<30 | eT
	if bu != 0 {
		goto a5
	}
	c7 = c6
a6:
	dU = m.Env.PyLong_FromLongLong(m, c7+1)
	a = m.M
	F = dU
	goto e
a4:
	dV = m.G27
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+48))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, e, D)
	a = m.M
	F = dY
	goto e
a5:
	c7 = 0 - c6
	goto a6
a3:
	d1 = m.Env.PyNumber_Add(m, e, D)
	a = m.M
	F = d1
	goto e
a2:
	bw = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[269])))
	aO = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[270])))
	d4 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, d3, aO, d4)
	a = m.M
	if T == 0 {
		goto a7
	}
	bx = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bx {
		p = T
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bx + 1
	p = T
Q:
	d8 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d9 = m.G32
	if d8 == d9 {
		goto a8
	}
	E = 0
	U = p
	bE = -2147483645
	bF = b + 64 | 4
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	au = Fn9538(m, U, bF, bE)
	a = m.M
	if E == 0 {
		goto x
	}
	bG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bG {
		goto x
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bH
	if bH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
x:
	bI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bI {
		goto R
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bJ
	if bJ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
R:
	if au == 0 {
		goto w
	}
	bK = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bK {
		goto S
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = bL
	if bL != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
S:
	bM = m.G5
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < bN {
		bR = bM
		goto P
	}
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(bO))) = bN + 1
	bR = bO
	goto P
a7:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto ba
	}
	d5 = m.G20
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_GivenExceptionMatches(m, by, d6)
	a = m.M
	if d7 == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	bz = Fn9548(m, aO)
	a = m.M
	if bz == 0 {
		goto w
	}
	p = bz
	goto Q
a8:
	aP = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bA {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bA + 1
bb:
	bB = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bB {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bB + 1
bc:
	bC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bC {
		goto T
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bD
	if bD != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
T:
	E = aQ
	U = aP
	bE = 4
	bF = b + 64
	goto a9
a0:
	bQ = 0 - bP
	goto a1
aX:
	bX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+52))
	bZ = *(*int32)(unsafe.Add(a, uint32(bX)+56))
	if bZ == 0 {
		goto U
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	if b0 == 0 {
		goto U
	}
	eb = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, f, e)
	a = m.M
	q = eb
V:
	if q == 0 {
		goto H
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+52))
	b3 = *(*int32)(unsafe.Add(a, uint32(b1)+56))
	if b3 == 0 {
		goto W
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	if b4 == 0 {
		goto W
	}
	ef = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, f, g)
	a = m.M
	v = ef
X:
	if v == 0 {
		cF = q
		goto I
	}
	b5 = Fn9637(m, q, v)
	a = m.M
	if 0 <= b5 {
		goto bd
	}
	W = q
	X = e
	K = v
	Y = h
	Z = 283
	aa = g
	goto k
U:
	if bY == 0 {
		goto be
	}
	ec = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	if ec != 0 {
		ed = Fn9652(m, f, e)
		a = m.M
		q = ed
		goto V
	}
be:
	ee = Fn9653(m, f, e)
	a = m.M
	q = ee
	goto V
W:
	if b2 == 0 {
		goto bf
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	if eg != 0 {
		eh = Fn9652(m, f, g)
		a = m.M
		v = eh
		goto X
	}
bf:
	ei = Fn9653(m, f, g)
	a = m.M
	v = ei
	goto X
bd:
	b6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b6 {
		goto Y
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b7
	if b7 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Y:
	b8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b8 {
		goto Z
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b9
	if b9 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Z:
	if b5 != 0 {
		d = e
		goto m
	}
	ca = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ca {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ca + 1
bg:
	cb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cb {
		d = g
		goto m
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cc
	if cc != 0 {
		d = g
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = g
	goto m
N:
	if ce == 0 {
		goto bh
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	if ek != 0 {
		el = Fn9652(m, f, d)
		a = m.M
		w = el
		goto O
	}
bh:
	em = Fn9653(m, f, d)
	a = m.M
	w = em
	goto O
aY:
	aR = 0
	en = m.Env.PyObject_SetItem(m, f, h, w)
	a = m.M
	if !(aR <= en) {
		W = aR
		X = d
		K = w
		Y = h
		Z = 286
		aa = g
		goto k
	}
	ch = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ch {
		goto aa
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ci
	if ci != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aa:
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cj {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cj + 1
bi:
	ck = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ck {
		goto ab
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cl
	if cl != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ab:
	cm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eo = m.G27
	ep = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[267])))
	if cm != eo {
		goto bj
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if av&1 == 0 {
		goto bk
	}
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < co {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = co + 1
bl:
	eq = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[268])))
	H = er
	n = d
	aw = av
bm:
	if aw&1 == 0 {
		goto bn
	}
	ct = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ct {
		ax = H
		V = n
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ct + 1
	ax = H
	V = n
ac:
	cy = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cy {
		goto ad
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cz
	if cz != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ad:
	cA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cA {
		goto ae
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cB
	if cB != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ae:
	cC = m.Env.PyLong_FromSsize_t(m, ap)
	a = m.M
	if cC != 0 {
		C = cC
		e = ax
		h = d
		l = g
		goto aR
	}
	goto aT
f:
	if I != 0 {
		ax = I
		V = J
		goto ac
	}
	W = aR
	X = d
	K = J
	Y = d
	Z = 288
	aa = g
	goto k
bo:
	cw = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if cu != 0 {
		goto bp
	}
	cx = cw
bq:
	eL = m.Env.PyLong_FromLong(m, cx+1)
	a = m.M
	I = eL
	J = n
	goto f
br:
	eI = m.G25
	if cr != eI {
		goto bs
	}
	eY = *(*float64)(unsafe.Add(a, uint32(j)+8))
	eJ = m.Env.PyFloat_FromDouble(m, base.F64_add(eY, float64(1)))
	a = m.M
	I = eJ
	J = j
	goto f
n:
	if j != 0 {
		goto bt
	}
	cD = d
	cE = 288
	goto J
bj:
	ex = m.G25
	if cm != ex {
		goto bu
	}
	db = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ey = m.Env.PyFloat_FromDouble(m, base.F64_add(db, db))
	a = m.M
	j = ey
	goto n
bk:
	if av&-8 != 8 {
		goto bv
	}
	cp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if av&2 != 0 {
		goto bw
	}
	cq = cp
bx:
	es = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(cq)<<1)
	a = m.M
	j = es
	goto n
bv:
	et = m.G27
	eu = *(*int32)(unsafe.Add(a, uint32(et)+48))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+8))
	ew = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, cn, d)
	a = m.M
	j = ew
	goto n
bw:
	cq = 0 - cp
	goto bx
bu:
	ez = m.Env.PyNumber_Multiply(m, cn, d)
	a = m.M
	j = ez
	goto n
bt:
	cr = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eA = m.G27
	eB = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[268])))
	if cr != eA {
		goto br
	}
	eC = *(*int32)(unsafe.Add(a, uint32(j)+8))
	H = cs
	n = j
	aw = eC
	goto bm
bn:
	cu = aw & 2
	cv = int32(uint32(aw) >> 3)
	if cv == 1 {
		goto bo
	}
	if cv != 2 {
		goto by
	}
	eU = int64(*(*uint32)(unsafe.Add(a, uint32(n)+16)))
	eV = int64(*(*uint32)(unsafe.Add(a, uint32(n)+12)))
	c8 = eU<<30 | eV
	if cu != 0 {
		goto bz
	}
	c9 = c8
bA:
	eD = m.Env.PyLong_FromLongLong(m, c9+1)
	a = m.M
	I = eD
	J = n
	goto f
by:
	eE = m.G27
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+48))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.T0[eG].(func(*base.Module, int32, int32) int32)(m, n, H)
	a = m.M
	I = eH
	J = n
	goto f
bz:
	c9 = 0 - c8
	goto bA
bs:
	eK = m.Env.PyNumber_Add(m, j, cs)
	a = m.M
	I = eK
	J = j
	goto f
bp:
	cx = 0 - cw
	goto bq
}
func Fn9663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dc, b, aS, dd, an, aT, aE, aU, aF, aV, de, df, aG, aW, aH, aX int32
	var ao, dg, dh, di, dj, dk, aY, aI, aJ, aZ, dl, a0, a1, aK, x, y int32
	var dm, dn, do, dp, a2, f, c, a3, ap, aq, a4, a5, a6, a7, a8, dq int32
	var dr, ds, dt, o, aL, a9, du, dv, ba, ar, bb, dw, dx, bc, bd, dy int32
	var dz, dA, dB, dC, dD, dE, dF, i, be, bf, dG, dH, bg, dI, as, z int32
	var k, bh, bi, bj, dJ, dK, dL, dM, dN, dO, dP, dQ, bk, bl, dR, A int32
	var B, aM, at, S, bm, bn, bo, C, e, h, l, bp, bq, br, bs, dS int32
	var dT, D, aN, bt, bu, bv, dU, dV, dW, dX, dY, dZ, d0, d1, d2, bw int32
	var d3, aO, d4, T, bx, by, d5, d6, d7, bz, p, d8, d9, aP, aQ, bA int32
	var bB, bC, bD, E, U, bE, bF, au, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, ea, bR, F, g, bS, bT, G, bU, bV, bW, bX, bY, bZ int32
	var b0, eb, ec, ed, ee, q, b1, b2, b3, b4, ef, eg, eh, ei, v, b5 int32
	var b6, b7, b8, b9, ca, cb, cc, d, cd, ce, cf, cg, ej, ek, el, em int32
	var w, aR, en, ch, ci, cj, ck, cl, cm, eo, ep, cn, av, co, eq, er int32
	var cp, cq, es, et, eu, ev, ew, ex, ey, ez, j, cr, eA, eB, cs, eC int32
	var H, n, aw, ct, cu, cv, eD, eE, eF, eG, eH, eI, eJ, eK, cw, cx int32
	var eL, I, J, ax, V, cy, cz, cA, cB, cC, cD, cE, cF, W, X, K int32
	var Y, Z, aa, cG, cH, ab, ac, ad, ae, af, cI, cJ, r, s, t, u int32
	var L, N, O, P, Q, R, cK, ag, ah, ay, ai, aj, ak, cL, cM, cN int32
	var cO, cP, cQ, cR, cS, cT, cU, az, cV, cW, aA, cX, cY, al, aB, eM int32
	var eN, eO, aC, cZ, c0, aD, c1, c2, c3, am int32
	var eP, eQ, eR, c4, c5, eS, eT, c6, c7, eU, eV, c8, c9 int64
	var da, eW, eX, db, eY float64
	_, _ = di, eO
	dc = m.G0
	b = dc - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aS = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dd
	eP = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[266])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eP
	if l3 == 0 {
		goto y
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if an < 0 {
		goto g
	}
	if an == 0 {
		goto y
	}
	aT = l1 + l2<<2
	switch l2 {
	case 0:
		goto af
	case 1:
		goto z
	case 2:
		goto ag
	default:
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao + 5205
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao + 29262
	dg = m.G16
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_Format(m, dh, ao+106450, b)
	a = m.M
h:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aD == 0 {
		goto o
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < c1 {
		goto o
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = c2
	if c2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
o:
	c3 = m.G1
	Fn9539(m, c3+5199, 309, c3+2456)
	a = m.M
	am = 0
i:
	m.G0 = b + 80
	return am
g:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aC == 0 {
		goto h
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cZ {
		goto h
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = c0
	if c0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	goto h
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aB + 5205
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aB + 29262
	eM = m.G16
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_Format(m, eN, aB+106450, b+32)
	a = m.M
	goto g
ai:
	al = x + 2
	goto b
aj:
	al = x + 3
	goto b
j:
	f = *(*int32)(unsafe.Add(a, uint32(b)+56))
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a3 + 1
ak:
	ap = m.Env.PyObject_Size(m, f)
	a = m.M
	if ap != -1 {
		goto al
	}
	aq = 0
	L = aq
	N = aq
	O = 311
	P = c
	Q = aq
	R = aq
c:
	cK = m.G1
	Fn9539(m, cK+5199, O, cK+2456)
	a = m.M
	ag = L
	ah = N
	ay = P
	ai = 0
	aj = Q
	ak = R
am:
	if ah == 0 {
		goto p
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cL {
		goto p
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cM
	if cM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
p:
	if ak == 0 {
		goto q
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cN {
		goto q
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cO
	if cO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
q:
	if ag == 0 {
		goto r
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cP {
		goto r
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cQ
	if cQ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
r:
	if aj == 0 {
		goto s
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cR {
		goto s
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cS
	if cS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
s:
	cT = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cT {
		goto A
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cU
	if cU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
A:
	az = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if az == 0 {
		goto t
	}
	cV = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cV {
		goto t
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cW
	if cW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
t:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aA == 0 {
		am = ai
		goto i
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cX {
		am = ai
		goto i
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cY
	if cY != 0 {
		am = ai
		goto i
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	am = ai
	goto i
B:
	aY = (2 - l2) & 3
	if aY == 0 {
		aK = l2
		goto an
	}
	aI = l2
	aJ = b + 56 + l2<<2
	aZ = aY
ao:
	dl = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if dl == 0 {
		al = aI
		goto b
	}
	a0 = aI + 1
	a1 = aZ + -1
	if a1 != 0 {
		aI = a0
		aJ = aJ + 4
		aZ = a1
		goto ao
	}
	aK = a0
an:
	if uint32(l2+1) < 3 {
		goto j
	}
	x = aK
	y = b + 56 + aK<<2
ap:
	dm = *(*int32)(unsafe.Add(a, uint32(y)))
	if dm == 0 {
		al = x
		goto b
	}
	dn = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if dn != 0 {
		goto aq
	}
	al = x + 1
	goto b
af:
	dj = m.G1
	dk = Fn9618(m, l3, aT, b+64, b+56, l2, an, dj+5205)
	a = m.M
	if dk < 0 {
		goto g
	}
	goto B
y:
	if l2 != 2 {
		goto ah
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aW {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = aW + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < aX {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = aX + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	goto j
z:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < aV {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = aV + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	de = m.G1
	df = Fn9618(m, l3, aT, b+64, b+56, l2, an, de+5205)
	a = m.M
	if df < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto B
ag:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < aU {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = aU + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE
	goto z
aq:
	do = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if do == 0 {
		goto ai
	}
	dp = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if dp == 0 {
		goto aj
	}
	a2 = x + 4
	if a2 != 2 {
		x = a2
		y = y + 16
		goto ap
	}
	goto j
al:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a4 + 1
av:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+52))
	a7 = *(*int32)(unsafe.Add(a, uint32(a5)+56))
	if a7 == 0 {
		goto C
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if a8 == 0 {
		goto C
	}
	dq = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, f, c)
	a = m.M
	o = dq
D:
	if o != 0 {
		goto aw
	}
	aL = 0
	L = aL
	N = c
	O = 313
	P = c
	Q = aL
	R = aL
	goto c
C:
	if a6 == 0 {
		goto ax
	}
	dr = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	if dr != 0 {
		ds = Fn9652(m, f, c)
		a = m.M
		o = ds
		goto D
	}
ax:
	dt = Fn9653(m, f, c)
	a = m.M
	o = dt
	goto D
aw:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	du = m.G27
	dv = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[267])))
	if a9 != du {
		goto ay
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ar&1 == 0 {
		goto az
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bb + 1
aA:
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[268])))
	as = ar
	z = dx
	k = c
aB:
	if as&1 == 0 {
		goto aC
	}
	bh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bh {
		at = z
		S = k
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bh + 1
	at = z
	S = k
E:
	bm = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bm {
		goto F
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bn
	if bn != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
F:
	bo = m.Env.PyLong_FromSsize_t(m, ap)
	a = m.M
	if bo != 0 {
		goto aD
	}
	L = at
	N = c
	O = 316
	P = c
	Q = 0
	R = o
	goto c
a:
	L = r
	N = c
	O = t
	P = s
	Q = u
	R = o
	goto c
u:
	cI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cI {
		r = ac
		s = ad
		t = ae
		u = af
		goto a
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cJ
	if cJ != 0 {
		r = ac
		s = ad
		t = ae
		u = af
		goto a
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	r = ac
	s = ad
	t = ae
	u = af
	goto a
k:
	cG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cG {
		goto G
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cH
	if cH != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
G:
	if W == 0 {
		r = X
		s = Y
		t = Z
		u = aa
		goto a
	}
	ab = W
	ac = X
	ad = Y
	ae = Z
	af = aa
	goto u
d:
	if A != 0 {
		at = A
		S = B
		goto E
	}
	aM = 0
	W = aM
	X = aM
	K = B
	Y = c
	Z = 315
	aa = aM
	goto k
aE:
	bk = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if bi != 0 {
		goto aF
	}
	bl = bk
aG:
	dR = m.Env.PyLong_FromLong(m, bl+1)
	a = m.M
	A = dR
	B = k
	goto d
aH:
	dO = m.G25
	if bf != dO {
		goto aI
	}
	eW = *(*float64)(unsafe.Add(a, uint32(i)+8))
	dP = m.Env.PyFloat_FromDouble(m, base.F64_add(eW, float64(1)))
	a = m.M
	A = dP
	B = i
	goto d
l:
	if i != 0 {
		goto aJ
	}
	be = 0
	L = be
	N = c
	O = 315
	P = c
	Q = be
	R = o
	goto c
ay:
	dD = m.G25
	if a9 != dD {
		goto aK
	}
	da = *(*float64)(unsafe.Add(a, uint32(c)+8))
	dE = m.Env.PyFloat_FromDouble(m, base.F64_add(da, da))
	a = m.M
	i = dE
	goto l
az:
	if ar&-8 != 8 {
		goto aL
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ar&2 != 0 {
		goto aM
	}
	bd = bc
aN:
	dy = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(bd)<<1)
	a = m.M
	i = dy
	goto l
aL:
	dz = m.G27
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+48))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+8))
	dC = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, ba, c)
	a = m.M
	i = dC
	goto l
aM:
	bd = 0 - bc
	goto aN
aK:
	dF = m.Env.PyNumber_Multiply(m, ba, c)
	a = m.M
	i = dF
	goto l
aJ:
	bf = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dG = m.G27
	dH = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[268])))
	if bf != dG {
		goto aH
	}
	dI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	as = dI
	z = bg
	k = i
	goto aB
aC:
	bi = as & 2
	bj = int32(uint32(as) >> 3)
	if bj == 1 {
		goto aE
	}
	if bj != 2 {
		goto aO
	}
	eQ = int64(*(*uint32)(unsafe.Add(a, uint32(k)+16)))
	eR = int64(*(*uint32)(unsafe.Add(a, uint32(k)+12)))
	c4 = eQ<<30 | eR
	if bi != 0 {
		goto aP
	}
	c5 = c4
aQ:
	dJ = m.Env.PyLong_FromLongLong(m, c5+1)
	a = m.M
	A = dJ
	B = k
	goto d
aO:
	dK = m.G27
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+48))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.T0[dM].(func(*base.Module, int32, int32) int32)(m, k, z)
	a = m.M
	A = dN
	B = k
	goto d
aP:
	c5 = 0 - c4
	goto aQ
aI:
	dQ = m.Env.PyNumber_Add(m, i, bg)
	a = m.M
	A = dQ
	B = i
	goto d
aF:
	bl = 0 - bk
	goto aG
aD:
	C = bo
	e = at
	h = c
	l = 0
aR:
	bp = Fn9661(m, e, C)
	a = m.M
	if 0 <= bp {
		goto aS
	}
	ab = C
	ac = e
	ad = h
	ae = 316
	af = l
	goto u
H:
	r = e
	s = h
	t = 319
	u = g
	goto a
I:
	ab = cF
	ac = e
	ad = h
	ae = 319
	af = g
	goto u
J:
	L = cD
	N = c
	O = cE
	P = d
	Q = g
	R = o
	goto c
aT:
	cD = ax
	cE = 316
	goto J
aS:
	bq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bq {
		goto K
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = br
	if br != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
K:
	if bp == 0 {
		goto aU
	}
	bs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dS = m.G27
	dT = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[268])))
	if bs != dS {
		goto aV
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aN&1 == 0 {
		goto aW
	}
	bt = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bt {
		g = D
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bt + 1
	g = D
L:
	if l == 0 {
		goto v
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bS {
		goto v
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bT
	if bT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	G = m.Env.PyLong_FromSsize_t(m, ap)
	a = m.M
	if G == 0 {
		goto H
	}
	bU = Fn9661(m, g, G)
	a = m.M
	if bU < 0 {
		cF = G
		goto I
	}
	bV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bV {
		goto M
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bW
	if bW != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
M:
	if bU != 0 {
		goto aX
	}
	d = e
m:
	cd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+52))
	cf = *(*int32)(unsafe.Add(a, uint32(cd)+56))
	if cf == 0 {
		goto N
	}
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	if cg == 0 {
		goto N
	}
	ej = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, f, d)
	a = m.M
	w = ej
O:
	if w != 0 {
		goto aY
	}
	r = d
	s = h
	t = 322
	u = g
	goto a
e:
	if F != 0 {
		g = F
		goto L
	}
	r = e
	s = h
	t = 318
	u = l
	goto a
w:
	r = e
	s = h
	t = 328
	u = l
	goto a
P:
	ag = e
	ah = c
	ay = h
	ai = bR
	aj = l
	ak = o
	goto am
aZ:
	bP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bu != 0 {
		goto a0
	}
	bQ = bP
a1:
	ea = m.Env.PyLong_FromLong(m, bQ+1)
	a = m.M
	F = ea
	goto e
aU:
	d2 = m.Env.PyObject_SetItem(m, f, h, o)
	a = m.M
	if 0 <= d2 {
		goto a2
	}
	r = e
	s = h
	t = 327
	u = l
	goto a
aV:
	dZ = m.G25
	if bs != dZ {
		goto a3
	}
	eX = *(*float64)(unsafe.Add(a, uint32(e)+8))
	d0 = m.Env.PyFloat_FromDouble(m, base.F64_add(eX, float64(1)))
	a = m.M
	F = d0
	goto e
aW:
	bu = aN & 2
	bv = int32(uint32(aN) >> 3)
	if bv == 1 {
		goto aZ
	}
	if bv != 2 {
		goto a4
	}
	eS = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	eT = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	c6 = eS<<30 | eT
	if bu != 0 {
		goto a5
	}
	c7 = c6
a6:
	dU = m.Env.PyLong_FromLongLong(m, c7+1)
	a = m.M
	F = dU
	goto e
a4:
	dV = m.G27
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+48))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, e, D)
	a = m.M
	F = dY
	goto e
a5:
	c7 = 0 - c6
	goto a6
a3:
	d1 = m.Env.PyNumber_Add(m, e, D)
	a = m.M
	F = d1
	goto e
a2:
	bw = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[269])))
	aO = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[271])))
	d4 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, d3, aO, d4)
	a = m.M
	if T == 0 {
		goto a7
	}
	bx = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bx {
		p = T
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bx + 1
	p = T
Q:
	d8 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d9 = m.G32
	if d8 == d9 {
		goto a8
	}
	E = 0
	U = p
	bE = -2147483645
	bF = b + 64 | 4
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	au = Fn9538(m, U, bF, bE)
	a = m.M
	if E == 0 {
		goto x
	}
	bG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bG {
		goto x
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bH
	if bH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
x:
	bI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bI {
		goto R
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bJ
	if bJ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
R:
	if au == 0 {
		goto w
	}
	bK = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bK {
		goto S
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = bL
	if bL != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
S:
	bM = m.G5
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < bN {
		bR = bM
		goto P
	}
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(bO))) = bN + 1
	bR = bO
	goto P
a7:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto ba
	}
	d5 = m.G20
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_GivenExceptionMatches(m, by, d6)
	a = m.M
	if d7 == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	bz = Fn9548(m, aO)
	a = m.M
	if bz == 0 {
		goto w
	}
	p = bz
	goto Q
a8:
	aP = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bA {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bA + 1
bb:
	bB = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bB {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bB + 1
bc:
	bC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bC {
		goto T
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bD
	if bD != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
T:
	E = aQ
	U = aP
	bE = 4
	bF = b + 64
	goto a9
a0:
	bQ = 0 - bP
	goto a1
aX:
	bX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+52))
	bZ = *(*int32)(unsafe.Add(a, uint32(bX)+56))
	if bZ == 0 {
		goto U
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	if b0 == 0 {
		goto U
	}
	eb = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, f, g)
	a = m.M
	q = eb
V:
	if q == 0 {
		goto H
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+52))
	b3 = *(*int32)(unsafe.Add(a, uint32(b1)+56))
	if b3 == 0 {
		goto W
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	if b4 == 0 {
		goto W
	}
	ef = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, f, e)
	a = m.M
	v = ef
X:
	if v == 0 {
		cF = q
		goto I
	}
	b5 = Fn9637(m, q, v)
	a = m.M
	if 0 <= b5 {
		goto bd
	}
	W = q
	X = e
	K = v
	Y = h
	Z = 319
	aa = g
	goto k
U:
	if bY == 0 {
		goto be
	}
	ec = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	if ec != 0 {
		ed = Fn9652(m, f, g)
		a = m.M
		q = ed
		goto V
	}
be:
	ee = Fn9653(m, f, g)
	a = m.M
	q = ee
	goto V
W:
	if b2 == 0 {
		goto bf
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	if eg != 0 {
		eh = Fn9652(m, f, e)
		a = m.M
		v = eh
		goto X
	}
bf:
	ei = Fn9653(m, f, e)
	a = m.M
	v = ei
	goto X
bd:
	b6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b6 {
		goto Y
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b7
	if b7 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Y:
	b8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b8 {
		goto Z
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b9
	if b9 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Z:
	if b5 != 0 {
		d = e
		goto m
	}
	ca = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ca {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ca + 1
bg:
	cb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cb {
		d = g
		goto m
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cc
	if cc != 0 {
		d = g
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = g
	goto m
N:
	if ce == 0 {
		goto bh
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	if ek != 0 {
		el = Fn9652(m, f, d)
		a = m.M
		w = el
		goto O
	}
bh:
	em = Fn9653(m, f, d)
	a = m.M
	w = em
	goto O
aY:
	aR = 0
	en = m.Env.PyObject_SetItem(m, f, h, w)
	a = m.M
	if !(aR <= en) {
		W = aR
		X = d
		K = w
		Y = h
		Z = 322
		aa = g
		goto k
	}
	ch = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ch {
		goto aa
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ci
	if ci != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aa:
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cj {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cj + 1
bi:
	ck = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ck {
		goto ab
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cl
	if cl != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ab:
	cm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eo = m.G27
	ep = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[267])))
	if cm != eo {
		goto bj
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if av&1 == 0 {
		goto bk
	}
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < co {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = co + 1
bl:
	eq = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[268])))
	H = er
	n = d
	aw = av
bm:
	if aw&1 == 0 {
		goto bn
	}
	ct = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ct {
		ax = H
		V = n
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ct + 1
	ax = H
	V = n
ac:
	cy = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cy {
		goto ad
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cz
	if cz != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ad:
	cA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cA {
		goto ae
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cB
	if cB != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ae:
	cC = m.Env.PyLong_FromSsize_t(m, ap)
	a = m.M
	if cC != 0 {
		C = cC
		e = ax
		h = d
		l = g
		goto aR
	}
	goto aT
f:
	if I != 0 {
		ax = I
		V = J
		goto ac
	}
	W = aR
	X = d
	K = J
	Y = d
	Z = 324
	aa = g
	goto k
bo:
	cw = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if cu != 0 {
		goto bp
	}
	cx = cw
bq:
	eL = m.Env.PyLong_FromLong(m, cx+1)
	a = m.M
	I = eL
	J = n
	goto f
br:
	eI = m.G25
	if cr != eI {
		goto bs
	}
	eY = *(*float64)(unsafe.Add(a, uint32(j)+8))
	eJ = m.Env.PyFloat_FromDouble(m, base.F64_add(eY, float64(1)))
	a = m.M
	I = eJ
	J = j
	goto f
n:
	if j != 0 {
		goto bt
	}
	cD = d
	cE = 324
	goto J
bj:
	ex = m.G25
	if cm != ex {
		goto bu
	}
	db = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ey = m.Env.PyFloat_FromDouble(m, base.F64_add(db, db))
	a = m.M
	j = ey
	goto n
bk:
	if av&-8 != 8 {
		goto bv
	}
	cp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if av&2 != 0 {
		goto bw
	}
	cq = cp
bx:
	es = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(cq)<<1)
	a = m.M
	j = es
	goto n
bv:
	et = m.G27
	eu = *(*int32)(unsafe.Add(a, uint32(et)+48))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+8))
	ew = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, cn, d)
	a = m.M
	j = ew
	goto n
bw:
	cq = 0 - cp
	goto bx
bu:
	ez = m.Env.PyNumber_Multiply(m, cn, d)
	a = m.M
	j = ez
	goto n
bt:
	cr = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eA = m.G27
	eB = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[268])))
	if cr != eA {
		goto br
	}
	eC = *(*int32)(unsafe.Add(a, uint32(j)+8))
	H = cs
	n = j
	aw = eC
	goto bm
bn:
	cu = aw & 2
	cv = int32(uint32(aw) >> 3)
	if cv == 1 {
		goto bo
	}
	if cv != 2 {
		goto by
	}
	eU = int64(*(*uint32)(unsafe.Add(a, uint32(n)+16)))
	eV = int64(*(*uint32)(unsafe.Add(a, uint32(n)+12)))
	c8 = eU<<30 | eV
	if cu != 0 {
		goto bz
	}
	c9 = c8
bA:
	eD = m.Env.PyLong_FromLongLong(m, c9+1)
	a = m.M
	I = eD
	J = n
	goto f
by:
	eE = m.G27
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+48))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.T0[eG].(func(*base.Module, int32, int32) int32)(m, n, H)
	a = m.M
	I = eH
	J = n
	goto f
bz:
	c9 = 0 - c8
	goto bA
bs:
	eK = m.Env.PyNumber_Add(m, j, cs)
	a = m.M
	I = eK
	J = j
	goto f
bp:
	cx = 0 - cw
	goto bq
}
func Fn10283(m *base.Module) int32 {
	a := m.M
	var aL, b, T, c, F, aM, aN, aO, aP, aQ, U, w, aR, V, aS, aT int32
	var aU, aV, W, G, aW, aX, aY, aZ, a0, X, H, a1, a2, a3, a4, a5 int32
	var Y, I, a6, a7, a8, a9, ba, Z, d, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, aa, J, bu, bv int32
	var bw, bx, by, ab, K, bz, bA, bB, bC, bD, ac, L, bE, bF, bG, bH int32
	var bI, ad, N, bJ, bK, bL, bM, bN, ae, r, bO, bP, bQ, bR, bS, bT int32
	var bU, af, s, bV, bW, bX, bY, bZ, b0, b1, ag, x, b2, b3, b4, b5 int32
	var b6, b7, ah, y, b8, b9, ca, cb, cc, cd, ai, i, ce, cf, cg, ch int32
	var ci, cj, ck, cl, cm, aj, z, cn, co, cp, cq, cr, cs, ak, A, ct int32
	var cu, cv, cw, cx, cy, al, o, cz, cA, cB, cC, cD, cE, cF, cG, am int32
	var O, cH, cI, cJ, cK, cL, an, j, cM, cN, cO, cP, cQ, cR, cS, cT int32
	var cU, ao, t, cV, cW, cX, cY, cZ, c0, c1, ap, P, c2, c3, c4, c5 int32
	var c6, aq, p, c7, c8, c9, da, db, dc, dd, ar, B, de, df, dg, dh int32
	var di, dj, as, g, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, at int32
	var C, dv, dw, dx, dy, dz, dA, au, u, dB, dC, dD, dE, dF, dG, dH int32
	var av, D, dI, dJ, dK, dL, dM, dN, aw, k, dO, dP, dQ, dR, dS, dT int32
	var dU, dV, dW, ax, l, dX, dY, dZ, d0, d1, d2, d3, d4, d5, ay, f int32
	var d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, az, n, ej int32
	var ek, el, em, en, eo, ep, eq, er, aA, h, es, et, eu, ev, ew, ex int32
	var ey, ez, eA, eB, aB, q, eC, eD, eE, eF, eG, eH, eI, eJ, aC, e int32
	var eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ int32
	var e0, e1, aD, E, e2, e3, e4, e5, e6, e7, aE, v, e8, e9, fa, fb int32
	var fc, fd, fe, aF, aG, aH, R, aI, S, aJ, aK, Q int32
	var ff, fg int64
	aL = m.G0
	b = aL - 224
	m.G0 = b
	T = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		Q = T
		goto b
	}
	F = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[274])))
	aP = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[275])))
	aQ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[276])))
	U = Fn10305(m, b+156, b+160, aO, aP, aQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[277]))) = U
	if U == 0 {
		goto a
	}
	w = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aR
	V = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = V
	aS = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[274])))
	aU = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[280])))
	aV = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[281])))
	W = Fn10305(m, b+152, b+160, aT, aU, aV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[282]))) = W
	if W == 0 {
		goto a
	}
	G = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[274])))
	aZ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[285])))
	a0 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[286])))
	X = Fn10305(m, b+148, b+160, aY, aZ, a0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[287]))) = X
	if X == 0 {
		goto a
	}
	H = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[274])))
	a4 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[290])))
	a5 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[291])))
	Y = Fn10305(m, b+144, b+160, a3, a4, a5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[292]))) = Y
	if Y == 0 {
		goto a
	}
	I = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[274])))
	a9 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[294])))
	ba = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[295])))
	Z = Fn10305(m, b+140, b+160, a8, a9, ba, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[296]))) = Z
	if Z == 0 {
		goto a
	}
	d = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[274])))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[313])))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[314])))
	aa = Fn10305(m, b+136, b+160, br, bs, bt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[315]))) = aa
	if aa == 0 {
		goto a
	}
	J = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[274])))
	bx = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[318])))
	by = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[319])))
	ab = Fn10305(m, b+132, b+160, bw, bx, by, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[320]))) = ab
	if ab == 0 {
		goto a
	}
	K = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[274])))
	bC = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[322])))
	bD = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[323])))
	ac = Fn10305(m, b+128, b+160, bB, bC, bD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[324]))) = ac
	if ac == 0 {
		goto a
	}
	L = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[274])))
	bH = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[326])))
	bI = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[323])))
	ad = Fn10305(m, b+124, b+160, bG, bH, bI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[327]))) = ad
	if ad == 0 {
		goto a
	}
	N = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[274])))
	bM = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[329])))
	bN = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[323])))
	ae = Fn10305(m, b+120, b+160, bL, bM, bN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[330]))) = ae
	if ae == 0 {
		goto a
	}
	r = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[274])))
	bT = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[334])))
	bU = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[335])))
	af = Fn10305(m, b+116, b+160, bS, bT, bU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[336]))) = af
	if af == 0 {
		goto a
	}
	s = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[274])))
	b0 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[338])))
	b1 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[339])))
	ag = Fn10305(m, b+112, b+160, bZ, b0, b1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[340]))) = ag
	if ag == 0 {
		goto a
	}
	x = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[274])))
	b6 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[343])))
	b7 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[344])))
	ah = Fn10305(m, b+108, b+160, b5, b6, b7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[345]))) = ah
	if ah == 0 {
		goto a
	}
	y = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[274])))
	cc = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[347])))
	cd = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[348])))
	ai = Fn10305(m, b+104, b+160, cb, cc, cd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[349]))) = ai
	if ai == 0 {
		goto a
	}
	i = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[274])))
	cl = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[353])))
	cm = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[354])))
	aj = Fn10305(m, b+100, b+160, ck, cl, cm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[355]))) = aj
	if aj == 0 {
		goto a
	}
	z = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[274])))
	cr = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[357])))
	cs = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[358])))
	ak = Fn10305(m, b+96, b+160, cq, cr, cs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[359]))) = ak
	if ak == 0 {
		goto a
	}
	A = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[274])))
	cx = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[361])))
	cy = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[362])))
	al = Fn10305(m, b+92, b+160, cw, cx, cy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[363]))) = al
	if al == 0 {
		goto a
	}
	o = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[274])))
	cF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[366])))
	cG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[367])))
	am = Fn10305(m, b+88, b+160, cE, cF, cG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[368]))) = am
	if am == 0 {
		goto a
	}
	O = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[274])))
	cK = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[370])))
	cL = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[371])))
	an = Fn10305(m, b+84, b+160, cJ, cK, cL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[372]))) = an
	if an == 0 {
		goto a
	}
	j = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[274])))
	cT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[375])))
	cU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[376])))
	ao = Fn10305(m, b+80, b+160, cS, cT, cU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[377]))) = ao
	if ao == 0 {
		goto a
	}
	t = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[274])))
	c0 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[381])))
	c1 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[382])))
	ap = Fn10305(m, b+76, b+160, cZ, c0, c1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[383]))) = ap
	if ap == 0 {
		goto a
	}
	P = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[274])))
	c5 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[385])))
	c6 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[386])))
	aq = Fn10305(m, b+72, b+160, c4, c5, c6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[387]))) = aq
	if aq == 0 {
		goto a
	}
	p = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = da
	ff = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[390])))
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = base.I64_rotl(ff, int64(32))
	db = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[274])))
	dc = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[391])))
	dd = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[392])))
	ar = Fn10305(m, b+68, b+160, db, dc, dd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[393]))) = ar
	if ar == 0 {
		goto a
	}
	B = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = de
	df = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[274])))
	di = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[395])))
	dj = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[396])))
	as = Fn10305(m, b+64, b+160, dh, di, dj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[397]))) = as
	if as == 0 {
		goto a
	}
	g = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[274])))
	ds = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[401])))
	dt = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[402])))
	du = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = du
	at = Fn10305(m, b+60, b+160, dr, ds, dt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[404]))) = at
	if at == 0 {
		goto a
	}
	C = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[274])))
	dz = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[406])))
	dA = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[407])))
	au = Fn10305(m, b+56, b+160, dy, dz, dA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[408]))) = au
	if au == 0 {
		goto a
	}
	u = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[274])))
	dG = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[411])))
	dH = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[412])))
	av = Fn10305(m, b+52, b+160, dF, dG, dH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[413]))) = av
	if av == 0 {
		goto a
	}
	D = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[415])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[274])))
	dM = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[318])))
	dN = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[416])))
	aw = Fn10305(m, b+48, b+160, dL, dM, dN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[417]))) = aw
	if aw == 0 {
		goto a
	}
	k = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[420])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[274])))
	dV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[421])))
	dW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[422])))
	ax = Fn10305(m, b+44, b+160, dU, dV, dW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[423]))) = ax
	if ax == 0 {
		goto a
	}
	l = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[424])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[425])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[274])))
	d4 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[334])))
	d5 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[427])))
	ay = Fn10305(m, b+40, b+160, d3, d4, d5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[428]))) = ay
	if ay == 0 {
		goto a
	}
	f = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[429])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[430])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[274])))
	eh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[381])))
	ei = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[432])))
	az = Fn10305(m, b+36, b+160, eg, eh, ei, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[433]))) = az
	if az == 0 {
		goto a
	}
	n = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[434])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = el
	em = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = em
	en = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[274])))
	eq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[385])))
	er = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[436])))
	aA = Fn10305(m, b+32, b+160, ep, eq, er, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[437]))) = aA
	if aA == 0 {
		goto a
	}
	h = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = es
	et = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[438])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[274])))
	eA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[395])))
	eB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[439])))
	aB = Fn10305(m, b+28, b+160, ez, eA, eB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[440]))) = aB
	if aB == 0 {
		goto a
	}
	q = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[441])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[442])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[274])))
	eI = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[443])))
	eJ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[444])))
	aC = Fn10305(m, b+24, b+160, eH, eI, eJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[445]))) = aC
	if aC == 0 {
		goto a
	}
	e = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[446])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[447])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[449])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eQ
	fg = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[451])))
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = fg
	eR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[452])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[453])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[424])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[425])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[454])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[274])))
	e0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[455])))
	e1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[456])))
	aD = Fn10305(m, b+20, b+160, eZ, e0, e1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[457]))) = aD
	if aD == 0 {
		goto a
	}
	E = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[458])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[274])))
	e6 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[406])))
	e7 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[459])))
	aE = Fn10305(m, b+16, b+160, e5, e6, e7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[460]))) = aE
	if aE == 0 {
		goto a
	}
	v = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[461])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[274])))
	fd = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[411])))
	fe = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[462])))
	aF = Fn10305(m, b+12, b+160, fc, fd, fe, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[463]))) = aF
	if aF == 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		Q = 0
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	R = 0
	if aH == R {
		aK = R
		goto c
	}
	Q = R
b:
	m.G0 = b + 224
	return Q
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	Q = aK
	goto b
a:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		Q = T
		goto b
	}
	S = -1
	aJ = aI + S
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		Q = S
		goto b
	}
	aK = S
	goto c
}
func Fn11347(m *base.Module, l0 int32) int32 {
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
	aB = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[464])))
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
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[464]))) = l0
	O = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[465]))) = O
	Z = 0
	if O != 0 {
		goto E
	}
	b = Z
	c = 1
a:
	eU = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[464])))
	if cy == 0 {
		goto F
	}
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[465])))
	if b^1|base.B2i32(eW == 0) != 0 {
		Y = cy
		goto G
	}
	az = m.G1
	Fn11359(m, az+21843, c, az+1730)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[464])))
	if cz == 0 {
		goto d
	}
	Y = cz
G:
	eX = m.G1
	*(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[464]))) = 0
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
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[464])))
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
	m.Env.PyErr_SetString(m, cH, cF+102024)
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
	aG = m.Env.PyImport_AddModuleRef(m, aF+21121)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[466]))) = aG
	if aG == 0 {
		b = Z
		c = 1
		goto a
	}
	aH = m.G1
	aI = m.Env.PyImport_AddModuleRef(m, aH+68504)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[467]))) = aI
	if aI == 0 {
		b = Z
		c = 1
		goto a
	}
	aJ = 0
	aa = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[464])))
	cJ = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[466])))
	cK = m.Env.PyObject_SetAttrString(m, cI, aa+88218, cJ)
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
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ac + 21848
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ac + 57751
	aL = d + 48
	cM = m.Env.PyOS_snprintf(m, aL, int32(200), ac+79204, d+aK)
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
	*(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[468]))) = aO
	if aO == 0 {
		b = aN
		c = 1
		goto a
	}
	aP = 0
	aQ = m.G1
	aR = m.Env.PyBytes_FromStringAndSize(m, aQ+107070, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[469]))) = aR
	if aR == 0 {
		b = aP
		c = 1
		goto a
	}
	aS = 0
	aT = m.G1
	aU = m.Env.PyUnicode_FromStringAndSize(m, aT+107070, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[470]))) = aU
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
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(cP+631104+af))))
	x = aW
	P = cQ | 65280
	s = af + 1
M:
	if P&1 == 0 {
		goto N
	}
	cR = m.G1
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(cR+631104+s))))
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
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(cW+630832+T))))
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
	aZ = cT + 631104 + s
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
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(cU+631104+s+2))))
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
	m.Env.PyErr_SetString(m, eT, eR+77708)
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
	*(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[471]))) = a7
	if a7 == 0 {
		goto e
	}
	c1 = m.G1
	a8 = m.Env.PyBytes_FromStringAndSize(m, n+2, int32(22))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[472]))) = a8
	if a8 == 0 {
		goto e
	}
	c2 = m.G1
	a9 = m.Env.PyBytes_FromStringAndSize(m, n+24, int32(23))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[473]))) = a9
	if a9 == 0 {
		goto e
	}
	c3 = m.G1
	ba = m.Env.PyBytes_FromStringAndSize(m, n+47, int32(24))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[474]))) = ba
	if ba == 0 {
		goto e
	}
	c4 = m.G1
	bb = m.Env.PyBytes_FromStringAndSize(m, n+71, int32(48))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[475]))) = bb
	if bb == 0 {
		goto e
	}
	c5 = m.G1
	bc = m.Env.PyBytes_FromStringAndSize(m, n+119, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[476]))) = bc
	if bc == 0 {
		goto e
	}
	c6 = m.G1
	bd = m.Env.PyBytes_FromStringAndSize(m, n+123, int32(36))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[477]))) = bd
	if bd == 0 {
		goto e
	}
	c7 = m.G1
	be = m.Env.PyBytes_FromStringAndSize(m, n+159, int32(38))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[478]))) = be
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
	c9 = *(*int32)(unsafe.Add(a, uint32(c8+1022164+an)))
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
	db = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = db
	bi = 1
	F = m.Env.PyTuple_Pack(m, bi, d)
	a = m.M
	if F == 0 {
		goto X
	}
	bj = m.G1
	bk = Fn11348(m, 0, bj+886976, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[479]))) = bk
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
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[479])))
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
	*(*int32)(unsafe.Add(a, uint32(cZ+1022164+T+144))) = V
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
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[480])))
	if dh == 0 {
		goto aa
	}
	ao = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[464])))
	dj = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[481])))
	dk = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[482])))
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
	dn = m.Env.PyDict_GetItemString(m, ap, dm+21848)
	a = m.M
	if dn != 0 {
		goto ab
	}
	bo = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[464])))
	dp = m.Env.PyDict_SetItemString(m, ap, bo+21848, do)
	a = m.M
	if dp < 0 {
		goto c
	}
ab:
	l = m.G1
	aq = m.G9
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[483]))) = aq
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[484]))) = aq
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[485]))) = aq
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[486]))) = l + 1022556
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[487]))) = l + 1022532
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[488]))) = l + 1022480
	dq = m.G5
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dq
	bp = 1
	bq = m.Env.PyTuple_FromArray(m, d+48, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[489]))) = bq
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
	dr = Fn11349(m)
	a = m.M
	if dr < 0 {
		goto c
	}
	ds = Fn11350(m)
	a = m.M
	if ds < 0 {
		goto c
	}
	dt = Fn11351(m)
	a = m.M
	if dt < 0 {
		goto c
	}
	du = Fn11352(m)
	a = m.M
	if du < 0 {
		goto c
	}
	dv = Fn11353(m)
	a = m.M
	if dv < 0 {
		goto c
	}
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[490])))
	ar = 0
	y = Fn11354(m, dx, ar, ar)
	a = m.M
	if y == ar {
		goto c
	}
	br = 0
	bs = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[465])))
	dz = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[490])))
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
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[491])))
	z = Fn11354(m, dC, W, W)
	a = m.M
	if z == 0 {
		b = 1
		c = 2
		goto a
	}
	bv = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[465])))
	dE = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[491])))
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
	dG = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[492])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dG
	bz = 1
	dH = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[493])))
	t = Fn11354(m, dH, d+48, bz)
	a = m.M
	if t == 0 {
		b = bz
		c = 3
		goto a
	}
	bA = 3
	dI = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[492])))
	A = Fn11355(m, t, bB)
	a = m.M
	if A == 0 {
		g = t
		e = bA
		f = W
		goto b
	}
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[465])))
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
	dM = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[494])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dM
	j = 1
	dN = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[495])))
	u = Fn11354(m, dN, d+48, j)
	a = m.M
	if u == 0 {
		b = j
		c = 4
		goto a
	}
	bH = 4
	dO = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[494])))
	B = Fn11355(m, u, bI)
	a = m.M
	if B == 0 {
		g = u
		e = bH
		f = 0
		goto b
	}
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[465])))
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
	dS = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[496])))
	dT = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[497])))
	dU = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[465])))
	dV = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[498])))
	o = Fn11356(m, G+886912, dS, 0, dT, dU, dV)
	a = m.M
	if o == 0 {
		b = j
		c = 8
		goto a
	}
	dW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, o)
	a = m.M
	dX = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[489])))
	*(*int32)(unsafe.Add(a, uint32(o)+64)) = as
	bN = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bN {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bN + 1
ae:
	bO = 0
	bP = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[465])))
	dZ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[496])))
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
	d1 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[499])))
	d2 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[497])))
	d3 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[465])))
	d4 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[500])))
	v = Fn11356(m, H+886928, d1, bS, d2, d3, d4)
	a = m.M
	if v == 0 {
		b = j
		c = 91
		goto a
	}
	d5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	bT = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[465])))
	d7 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[499])))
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
	d9 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[501])))
	ea = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[497])))
	eb = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[465])))
	ec = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[502])))
	w = Fn11356(m, I+886944, d9, bW, ea, eb, ec)
	a = m.M
	if w == 0 {
		b = j
		c = 110
		goto a
	}
	ed = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	bX = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[465])))
	ef = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[501])))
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
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[494])))
	J = Fn11357(m, ei)
	a = m.M
	if J == 0 {
		b = j
		c = b0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[503])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ek
	C = Fn11358(m, J, d+52, -2147483647)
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
	el = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[465])))
	em = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[503])))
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
	eo = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[504])))
	ep = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[505])))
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
	er = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[506])))
	es = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[507])))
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
	eu = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[508])))
	ev = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[497])))
	ew = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[465])))
	ex = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[509])))
	p = Fn11356(m, K+886960, eu, au, ev, ew, ex)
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
	ez = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[465])))
	eA = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[508])))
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
	eC = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[510])))
	eD = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[511])))
	eE = m.Env.PyDict_SetItem(m, h, eC, eD)
	a = m.M
	if eE < 0 {
		q = N
		r = h
		goto f
	}
	cf = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[512])))
	eG = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[513])))
	eH = m.Env.PyDict_SetItem(m, h, eF, eG)
	a = m.M
	if eH < 0 {
		q = N
		r = h
		goto f
	}
	cg = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[514])))
	eJ = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[515])))
	eK = m.Env.PyDict_SetItem(m, h, eI, eJ)
	a = m.M
	if eK < 0 {
		q = N
		r = h
		goto f
	}
	ch = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[516])))
	eM = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[517])))
	eN = m.Env.PyDict_SetItem(m, h, eL, eM)
	a = m.M
	if eN < 0 {
		q = N
		r = h
		goto f
	}
	ci = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[465])))
	eP = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[518])))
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
	m.Env.PyErr_SetString(m, e1, eZ+21843)
	a = m.M
	goto d
H:
	cC = 0
	goto I
}
func Fn12449(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, dl, b, a2, a3, au, av, a4, aw, a5, ax, a6, dm, dn, a7, X int32
	var a8, Y, do, ay, dp, Z, a9, az, aA, ba, aB, bb, aa, bc, E, dq int32
	var bd, be, dr, ds, dt, c, r, bf, F, bg, du, dv, G, H, bh, bi int32
	var aC, aD, bj, bk, ab, s, y, ac, dw, dx, j, bl, bm, bn, bo, bp int32
	var ad, dy, dz, A, bq, aE, br, bs, bt, dA, z, bu, dB, dC, e, bv int32
	var bw, bx, by, bz, bA, bB, dD, dE, bC, bD, ae, bE, dF, bF, aF, bG int32
	var bH, I, dG, dH, dI, dJ, bI, bJ, bK, dK, dL, dM, af, bL, aG, bM int32
	var bN, aH, bO, J, K, bP, bQ, h, bR, bS, bT, dN, aI, t, L, dO int32
	var dP, bU, bV, bW, bX, bY, k, i, bZ, dQ, dR, aJ, aK, b0, b1, b2 int32
	var b3, B, b4, N, b5, l, b6, b7, b8, b9, ca, cb, cc, dS, dT, d int32
	var cd, aL, ce, cf, cg, ch, ci, cj, ck, f, dU, dV, cl, dW, aM, cm int32
	var dX, aN, cn, aO, n, dY, dZ, d0, d1, d2, ag, co, cp, d3, ah, aP int32
	var cq, cr, cs, ct, cu, O, cv, cw, aQ, aR, aS, d4, d5, aT, cx, d6 int32
	var d7, P, d8, d9, aU, g, cy, cz, Q, ea, eb, u, ec, ed, aV, aW int32
	var cA, cB, cC, cD, cE, R, aX, cF, ee, ef, S, cG, cH, cI, cJ, o int32
	var p, cK, cL, cM, ai, T, aj, aY, cN, cO, cP, cQ, aZ, eg, ak, a0 int32
	var a1, al, cR, v, w, cS, cT, cU, cV, cW, eh, cX, cY, ei, ej, ek int32
	var cZ, U, C, D, c0, c1, c2, c3, q, c4, c5, c6, x, am, c7, c8 int32
	var an, c9, da, ao, db, dc, dd, ap, el, em, en, aq, de, df, ar, dg int32
	var dh, as, di, dj, dk, V int32
	var eo, ep int64
	var W float64
	_, _, _, _, _, _ = dq, dt, dJ, dM, ek, en
	at = 0
	dl = m.G0
	b = dl - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	a2 = m.G1
	eo = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[519])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[520])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ep
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == at {
		goto x
	}
	au = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if au < 0 {
		goto l
	}
	if au == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 73282
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 29262
	dq = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ad
	}
	bd = E + 7868
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bd
	if l2 < 2 {
		goto af
	}
	be = 3
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = be
	dr = m.G16
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_Format(m, ds, E+106450, b)
	a = m.M
e:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ar == 0 {
		goto m
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dg {
		goto m
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dh
	if dh != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
m:
	as = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if as == 0 {
		goto n
	}
	di = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < di {
		goto n
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dj
	if dj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
n:
	dk = m.G1
	Fn12340(m, dk+73233, 353, dk+2383)
	a = m.M
	V = 0
f:
	m.G0 = b + 144
	return V
l:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aq == 0 {
		goto e
	}
	de = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < de {
		goto e
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = df
	if df != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto e
B:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap + 73282
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ap + 29262
	el = m.G16
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_Format(m, em, ap+106450, b+80)
	a = m.M
	goto l
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bf = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bf {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bf + 1
ah:
	F = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bg {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bg + 1
ai:
	du = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dv = m.G32
	if du == dv {
		goto aj
	}
	ab = b + 132
	s = 0
	y = c
	ac = -2147483646
o:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = s
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[521])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dx
	j = Fn12352(m, y, ab, ac)
	a = m.M
	if s == 0 {
		goto p
	}
	bl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bl {
		goto p
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bm
	if bm != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	bn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bn {
		goto C
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bo
	if bo != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
C:
	if j != 0 {
		goto ak
	}
	cZ = 0
al:
	U = r
	C = 0
	D = cZ
D:
	c0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c0 {
		goto E
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = c1
	if c1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
E:
	if C == 0 {
		q = D
		goto d
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c2 {
		q = D
		goto d
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c3
	if c3 != 0 {
		q = D
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	q = D
d:
	if q == 0 {
		goto g
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c4 {
		goto g
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c5
	if c5 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	c6 = m.G1
	Fn12340(m, c6+73233, 358, c6+2383)
	a = m.M
	x = 0
h:
	am = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if am == 0 {
		goto q
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c7 {
		goto q
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c8
	if c8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
q:
	an = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if an == 0 {
		goto r
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c9 {
		goto r
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = da
	if da != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
r:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ao == 0 {
		V = x
		goto f
	}
	db = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < db {
		V = x
		goto f
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dc
	if dc != 0 {
		V = x
		goto f
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	V = x
	goto f
x:
	switch l2 + -2 {
	case 0:
		az = at
		goto F
	case 1:
		goto am
	default:
		goto ac
	}
y:
	dm = m.G1
	dn = Fn12418(m, l3, l1+l2<<2, b+128, b+112, l2, au, dm+73282)
	a = m.M
	if dn < 0 {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a7 != 0 {
		Y = a7
		goto an
	}
	X = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a8 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a8 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = X
	Y = X
an:
	if 1 < uint32(l2) {
		c = Y
		goto c
	}
	do = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if do == 0 {
		dd = l2
		goto B
	}
	ay = l2 + 1
	if ay == 2 {
		c = Y
		goto c
	}
	dp = *(*int32)(unsafe.Add(a, uint32(b+112+ay<<2)))
	if dp == 0 {
		dd = ay
		goto B
	}
	c = Y
	goto c
z:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a6 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a6 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ax
	goto y
A:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a5 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a5 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aw
	goto z
ab:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a4 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a4 + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = av
	goto A
F:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ba {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = ba + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	bb = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bb {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bb + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aB
	if az != 0 {
		c = az
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bc {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bc + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aa
	c = aa
	goto c
am:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a9 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = a9 + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Z
	az = Z
	goto F
ad:
	bd = E + 8549
	goto ae
af:
	be = 2
	goto ag
aj:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bh {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bh + 1
aw:
	bi = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bi {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bi + 1
ax:
	aC = 3
	aD = b + 128
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		ab = aD
		s = H
		y = G
		ac = aC
		goto o
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	if bk != 0 {
		ab = aD
		s = H
		y = G
		ac = aC
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ab = aD
	s = H
	y = G
	ac = aC
	goto o
ak:
	bp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bp {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bp + 1
ay:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ad
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[522])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = j
	A = m.Env.PyObject_VectorcallMethod(m, dz, b+128, int32(-2147483647), ad)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bq {
		goto s
	}
	aE = bq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aE
	if aE != 0 {
		bs = aE
		goto az
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < br {
		goto s
	}
	bs = br
az:
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bt
	if bt != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if A == 0 {
		cZ = ad
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = r
	dA = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[523])))
	if z == 0 {
		U = r
		C = A
		D = ad
		goto D
	}
	bu = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bu {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bu + 1
aA:
	dB = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[524])))
	e = m.Env.PyObject_VectorcallMethod(m, dC, b+128, int32(-2147483646), z)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bv {
		goto G
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bw
	if bw != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
G:
	bx = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bx {
		goto H
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = by
	if by != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
H:
	bz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bz {
		goto I
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bA
	if bA != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
I:
	if e == 0 {
		goto g
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dD = m.G13
	if bB == dD {
		goto aB
	}
	dE = m.G11
	if bB != dE {
		goto aC
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bC != 2 {
		I = bC
		goto J
	}
	bD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bE {
		bF = bD
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bE + 1
	dF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bF = dF
aD:
	aF = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if bG <= 1073741823 {
		bN = bG
		aH = aF
		bO = ae
		goto K
	}
	J = aF
	K = ae
L:
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bP {
		k = J
		i = K
		goto i
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bQ
	if bQ == 0 {
		bW = e
		bX = J
		bY = K
		goto M
	}
	k = J
	i = K
i:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ + 1
aE:
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dR = m.G32
	if dQ == dR {
		goto aF
	}
	B = 0
	b4 = b + 132
	N = c
	b5 = -2147483646
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = B
	l = Fn12352(m, N, b4, b5)
	a = m.M
	if B == 0 {
		goto t
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b6 {
		goto t
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b7
	if b7 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	b8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b8 {
		goto N
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b9
	if b9 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
N:
	ca = 359
	if l != 0 {
		goto aH
	}
	o = k
	p = ca
b:
	cK = m.G1
	Fn12340(m, cK+73233, p, cK+2383)
	a = m.M
	cQ = o
	aZ = i
aI:
	eg = *(*int32)(unsafe.Add(a, uint32(aZ)))
	ak = cQ
	a0 = eg
	a1 = aZ
	al = 0
aJ:
	if 1073741823 < a0 {
		v = ak
		w = al
		goto j
	}
	cR = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = cR
	if cR != 0 {
		v = ak
		w = al
		goto j
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	v = ak
	w = al
j:
	if v == 0 {
		x = w
		goto h
	}
	cS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cS {
		x = w
		goto h
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cT
	if cT != 0 {
		x = w
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	x = w
	goto h
O:
	cV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cV {
		goto P
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cW
	if cW != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
P:
	eh = Fn12430(m)
	a = m.M
	if eh != 0 {
		q = t
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cU
	cX = m.G1
	if t != 0 {
		goto aK
	}
	cY = 29262
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cX + cY
	ei = m.G34
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_Format(m, ej, cX+55352, b+64)
	a = m.M
	q = t
	goto d
u:
	cN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cN {
		goto Q
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cO
	if cO != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Q:
	cP = m.G1
	Fn12340(m, cP+73233, aY, cP+2383)
	a = m.M
	if aj != 0 {
		cQ = ai
		aZ = aj
		goto aI
	}
	v = ai
	w = 0
	goto j
M:
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
	k = bX
	i = bY
	goto i
aM:
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bS {
		goto R
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bT
	if bT != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
R:
	dN = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(dN)+112))
	t = m.T0[aI].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if t != 0 {
		goto aN
	}
	cU = 0
	goto O
S:
	bR = 0
	ai = bR
	T = e
	aj = bR
	aY = 358
	goto u
aC:
	h = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if h != 0 {
		goto aM
	}
	goto S
K:
	*(*int32)(unsafe.Add(a, uint32(aH))) = bN + 1
	J = aH
	K = bO
	goto L
aO:
	af = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bL {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bL + 1
aP:
	aG = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bM = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741824 <= bM {
		J = aG
		K = af
		goto L
	}
	bN = bM
	aH = aG
	bO = af
	goto K
J:
	if I < 3 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	dG = m.G1
	dH = m.G34
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_Format(m, dI, dG+106534, b+32)
	a = m.M
	goto S
aB:
	bH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bH == 2 {
		goto aO
	}
	I = bH
	goto J
aQ:
	bI = 0
	if I < bI {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	bJ = m.G1
	if I != 0 {
		goto aS
	}
	bK = 29262
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bJ + bK
	dK = m.G34
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_Format(m, dL, bJ+55352, b+48)
	a = m.M
aR:
	ai = 0
	T = e
	aj = bI
	aY = 358
	goto u
aS:
	bK = 107070
	goto aT
aN:
	L = m.T0[aI].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if L == 0 {
		cU = 1
		goto O
	}
	dO = m.T0[aI].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	dP = Fn12431(m, dO)
	a = m.M
	if dP < 0 {
		U = h
		C = L
		D = t
		goto D
	}
	bU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bU {
		k = L
		i = t
		goto i
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bV
	if bV != 0 {
		k = L
		i = t
		goto i
	}
	bW = h
	bX = L
	bY = t
	goto M
aF:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < b0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = b0 + 1
aU:
	b1 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < b1 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = b1 + 1
aV:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b2 {
		goto T
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b3
	if b3 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	B = aK
	b4 = b + 128
	N = aJ
	b5 = 3
	goto aG
U:
	ai = d
	T = f
	aj = i
	aY = 360
	goto u
aW:
	cL = *(*int32)(unsafe.Add(a, uint32(i)))
	if cL <= 1073741823 {
		goto aX
	}
	v = d
	w = i
	goto j
aH:
	cb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cb {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cb + 1
aY:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cc
	dS = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[522])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l
	d = m.Env.PyObject_VectorcallMethod(m, dT, b+128, int32(-2147483647), cc)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cd {
		goto v
	}
	aL = cd + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aL
	if aL != 0 {
		cf = aL
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ce {
		goto v
	}
	cf = ce
aZ:
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cg
	if cg != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	if d == 0 {
		o = k
		p = ca
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ch {
		goto V
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ci
	if ci != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	cj = 360
	ck = m.Env.PyObject_Size(m, F)
	a = m.M
	if ck == -1 {
		o = d
		p = cj
		goto b
	}
	f = m.Env.PyLong_FromSsize_t(m, ck)
	a = m.M
	if f == 0 {
		o = d
		p = cj
		goto b
	}
	dU = m.G5
	if f != dU {
		goto a0
	}
	dV = m.G5
	if d != dV {
		goto W
	}
	g = 0
a:
	cy = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cy {
		goto X
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cz
	if cz != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
X:
	if g == 0 {
		goto aW
	}
	Q = 361
	ea = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[525])))
	u = Fn12344(m, eb)
	a = m.M
	if u == 0 {
		o = d
		p = Q
		goto b
	}
	ec = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ed = m.G32
	if ec == ed {
		goto a1
	}
	cE = b + 128 | 4
	R = u
	aX = 0
	cF = -2147483645
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = F
	ee = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[526])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ef
	S = Fn12352(m, R, cE, cF)
	a = m.M
	Fn12327(m, aX)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cG {
		goto Y
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cH
	if cH != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Y:
	if S == 0 {
		o = d
		p = Q
		goto b
	}
	Fn12427(m, S, 0)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cI {
		o = d
		p = Q
		goto b
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cJ
	if cJ != 0 {
		o = d
		p = Q
		goto b
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	o = d
	p = Q
	goto b
w:
	g = base.B2i32(aU != 0)
	goto a
a3:
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	d9 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aU = d8 - d9
	goto w
k:
	if P < 0 {
		goto U
	}
	g = P
	goto a
W:
	d6 = m.Env.PyObject_RichCompare(m, d, f, int32(3))
	a = m.M
	d7 = Fn12432(m, d6)
	a = m.M
	P = d7
	goto k
a0:
	if d == f {
		g = 0
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dW = m.G25
	if cl != dW {
		goto a4
	}
	W = *(*float64)(unsafe.Add(a, uint32(d)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(aM) {
		goto a5
	}
	cm = 1
	dX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if base.F64_ne(W, base.F64_convert_i32_s(dX*(cm-aM&3))) != 0 {
		g = cm
		goto a
	}
	g = 0
	goto a
a4:
	d3 = m.G27
	if cl != d3 {
		goto W
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ah != aP {
		goto a6
	}
	O = int32(uint32(ah) >> 3)
a7:
	cv = 0
	if O == cv {
		g = cv
		goto a
	}
	if O == 1 {
		goto a3
	}
	cw = O<<2 + 8
	aQ = d + cw
	aR = O
	aS = f + cw
a8:
	d4 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	d5 = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = d4 - d5
	if uint32(aR) < 2 {
		aU = aT
		goto w
	}
	cx = -4
	if aT == 0 {
		aQ = aQ + cx
		aR = aR + -1
		aS = aS + cx
		goto a8
	}
	aU = aT
	goto w
a5:
	aN = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(W)<<1) {
		g = aN
		goto a
	}
	cn = aM & 3
	if base.F64_ge(W, float64(0)) == 0 {
		goto a9
	}
	aO = 1
	if uint32(aO) < uint32(cn) {
		g = aO
		goto a
	}
	if base.F64_lt(W, float64(1.073741824e+09)) != 0 {
		g = aO
		goto a
	}
ba:
	n = m.Env.PyObject_RichCompare(m, d, f, int32(3))
	a = m.M
	if n == 0 {
		goto U
	}
	dY = m.G26
	if n == dY {
		goto Z
	}
	dZ = m.G14
	if n == dZ {
		goto Z
	}
	d0 = m.G5
	if n != d0 {
		goto bb
	}
Z:
	d1 = m.G26
	ag = base.B2i32(n == d1)
bc:
	co = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < co {
		P = ag
		goto k
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cp
	if cp != 0 {
		P = ag
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	P = ag
	goto k
a9:
	if cn == 0 {
		g = aN
		goto a
	}
	if base.F64_gt(W, float64(-1.073741824e+09)) != 0 {
		g = aN
		goto a
	}
	goto ba
bb:
	d2 = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	ag = d2
	goto bc
a6:
	cq = 3
	cr = ah & cq
	if cr != aP&cq {
		g = 1
		goto a
	}
	cs = 1
	ct = 3
	cu = int32(uint32(ah) >> (uint(ct) % 32))
	if base.B2i32(cu-int32(uint32(aP)>>(uint(ct)%32)) != 0)&base.B2i32(cr != cs) != 0 {
		g = cs
		goto a
	}
	O = cu
	goto a7
a1:
	aV = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cA {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cA + 1
bd:
	cB = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cB {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cB + 1
be:
	cC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cC {
		goto aa
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cD
	if cD != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aa:
	cE = b + 128
	R = aV
	aX = aW
	cF = 4
	goto a2
aX:
	cM = cL + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = cM
	ak = d
	a0 = cM
	a1 = i
	al = i
	goto aJ
aK:
	cY = 107070
	goto aL
}
