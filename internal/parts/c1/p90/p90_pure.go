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
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ + 90757
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aJ + 106664
	ek = m.G16
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_Format(m, el, aJ+106044, b)
	a = m.M
a:
	bH = m.G1
	Fn277(m, bH+90694, 1074, bH+2009)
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
	Fn277(m, dY+90694, U, dY+2009)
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
	ec = Fn411(m, l3, l1+l2<<2, b+64, bb, b+60, l2, a9, eb+90757, bb)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aH + 90757
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aH + 106664
	ed = m.G16
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_Format(m, ee, aH+106044, b+32)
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
	Fn277(m, dV+90694, a5, dV+2009)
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
	Fn277(m, b7+90694, 1075, b7+2009)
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
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac + 106664
	dK = m.G16
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_Format(m, dL, ac+106044, b+48)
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
	eW = m.Env.PyErr_Format(m, eV, eT+55209, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aa + 106664
	dF = m.G16
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_Format(m, dG, aa+106044, b+80)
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
	aO = d5 + 29040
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
	d1 = m.Env.PyErr_Format(m, d0, dY+106128, b)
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
	bE = 29040
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bD + bE
	d2 = m.G34
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_Format(m, d3, bD+55209, b+16)
	a = m.M
	aR = az
	aS = bC
	goto n
aO:
	bE = 106664
	goto aP
aJ:
	d7 = m.G1
	x = m.T0[ah].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if x == 0 {
		aO = d7 + 106664
		aP = bP
		aQ = 1
		goto o
	}
	d8 = m.G1
	H = m.T0[ah].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if H == 0 {
		aO = d8 + 29040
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
	Fn1659(m, ds+9915, 17, ds+2352)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aF + 9951
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aF + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aF + 29040
	eM = m.G16
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_Format(m, eN, aF+106044, b+48)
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
	dw = Fn1705(m, l3, l1+l2<<2, b+72, h, b+88, bb, aI, dv+9951, 1)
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
	Fn1659(m, cP+9915, au, cP+2352)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = an + 9951
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an + 29040
	dC = m.G16
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_Format(m, dD, an+106044, b)
	a = m.M
	goto e
l:
	c6 = m.G1
	Fn1659(m, c6+9915, aB, c6+2352)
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
	Fn1659(m, cQ+9915, 18, cQ+2352)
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
	m.Env.PyErr_SetString(m, eh, ef+52899)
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
	dV = m.Env.Py_EnterRecursiveCall(m, dU+14034)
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
	ed = m.Env.Py_EnterRecursiveCall(m, ec+14034)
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
	eF = m.Env.Py_EnterRecursiveCall(m, eE+14034)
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
	m.Env.PyErr_SetString(m, eJ, eH+52899)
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
func Fn2744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, b0, b, ak, R, S, al, T, am, U, an, V, b1, b2, ao, b3 int32
	var ap, b4, aq, E, b5, W, b6, F, ar, X, Y, as, Z, at, b7, au int32
	var b8, av, v, b9, aw, ax, ca, cb, cc, d, c, ay, i, az, cd, ce int32
	var cf, cg, ch, aA, ci, aB, cj, ck, aC, cl, aa, aD, ab, aE, cm, ac int32
	var cn, w, aF, aG, co, cp, cq, aH, q, aI, aJ, aK, aL, cr, ad, cs int32
	var x, aM, aN, ct, cu, cv, aO, l, cw, cx, ae, af, aP, aQ, aR, aS int32
	var y, t, aT, aU, aV, aW, aX, aY, aZ, a0, a1, n, a2, cy, a3, cz int32
	var a4, cA, cB, u, a5, cC, cD, a6, a7, a8, a9, ba, bb, bc, h, j int32
	var cE, cF, cG, cH, bd, cI, be, cJ, cK, k, cL, bf, cM, bg, cN, cO int32
	var bh, cP, cQ, cR, cS, bi, o, bj, bk, cT, bl, cU, bm, cV, cW, bn int32
	var G, bo, cX, bp, cY, bq, cZ, c0, br, bs, bt, bu, bv, bw, c1, bx int32
	var c2, c3, H, by, bz, bA, bB, bC, bD, bE, z, A, B, C, bF, bG int32
	var ag, ah, ai, aj, e, f, g, bH, p, r, s, bI, bJ, bK, bL, I int32
	var bM, bN, J, bO, bP, K, bQ, bR, bS, L, c4, c5, c6, N, bT, bU int32
	var O, bV, bW, P, bX, bY, bZ, D int32
	var c7, c8 int64
	_, _, _ = b9, cc, c6
	Q = 0
	b0 = m.G0
	b = b0 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ak = m.G1
	c7 = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c8
	if l3 == Q {
		goto p
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto h
	}
	if R == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 78341
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 29040
	b9 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto Q
	}
	aw = v + 7696
R:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	if l2 < 2 {
		goto S
	}
	ax = 3
T:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ax
	ca = m.G16
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, v+106044, b)
	a = m.M
c:
	O = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if O == 0 {
		goto i
	}
	bV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bV {
		goto i
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bW
	if bW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	P = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if P == 0 {
		goto j
	}
	bX = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bX {
		goto j
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bY
	if bY != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
j:
	bZ = m.G1
	Fn2591(m, bZ+78319, 343, bZ+2886)
	a = m.M
	D = 0
d:
	m.G0 = b + 96
	return D
h:
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if N == 0 {
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bT {
		goto c
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bU
	if bU != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 78341
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 29040
	c4 = m.G16
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_Format(m, c5, L+106044, b+32)
	a = m.M
	goto h
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ay + 1
U:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
V:
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[38])))
	cf = m.Env.PyObject_HasAttrWithError(m, c, ce)
	a = m.M
	switch cf + 1 {
	case 0:
		e = c
		f = 349
		g = d
		goto a
	case 1:
		h = c
		j = d
		goto u
	default:
	}
	cg = m.G5
	if d != cg {
		goto W
	}
	ch = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[40])))
	ci = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(ci)+76))
	if aB == 0 {
		goto X
	}
	cj = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, i, aA, c)
	a = m.M
	aC = cj
Y:
	cl = m.G5
	if 0 <= aC {
		goto Z
	}
	e = c
	f = 351
	g = cl
a:
	bH = m.G1
	Fn2591(m, bH+78319, f, bH+2886)
	a = m.M
	p = 0
	r = e
	s = g
e:
	bI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bI {
		goto v
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bJ
	if bJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	bK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bK {
		goto w
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bL
	if bL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	I = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if I == 0 {
		goto k
	}
	bM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bM {
		goto k
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bN
	if bN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
k:
	J = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if J == 0 {
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bO {
		goto l
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bP
	if bP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
l:
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if K == 0 {
		D = p
		goto d
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bQ {
		D = p
		goto d
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bR
	if bR != 0 {
		D = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	D = p
	goto d
p:
	switch l2 + -2 {
	case 0:
		X = Q
		goto x
	case 1:
		goto aa
	default:
		goto P
	}
q:
	V = 0
	b1 = m.G1
	b2 = Fn2694(m, l3, l1+l2<<2, b+64, V, b+80, l2, R, b1+78341, V)
	a = m.M
	if b2 < V {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ao != 0 {
		E = ao
		goto ab
	}
	b3 = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ap {
		goto ac
	}
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b4))) = ap + 1
ac:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	E = aq
ab:
	if 1 < uint32(l2) {
		d = E
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if b5 == 0 {
		bS = l2
		goto t
	}
	W = l2 + 1
	if W == 2 {
		d = E
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b+80+W<<2)))
	if b6 == 0 {
		bS = W
		goto t
	}
	d = E
	goto b
r:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < an {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = an + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U
	goto q
s:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < am {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = am + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T
	goto r
O:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < al {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = al + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	goto s
x:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < as {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = as + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < at {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = at + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	if X != 0 {
		d = X
		goto b
	}
	b7 = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < au {
		goto ai
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b8))) = au + 1
ai:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = av
	d = av
	goto b
aa:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ar {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ar + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	X = F
	goto x
Q:
	aw = v + 8377
	goto R
S:
	ax = 2
	goto T
m:
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	e = ag
	f = ah
	g = ai
	goto a
n:
	bF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bF {
		e = z
		f = A
		g = B
		goto a
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bG
	if bG != 0 {
		e = z
		f = A
		g = B
		goto a
	}
	ag = z
	ah = A
	ai = B
	aj = C
	goto m
f:
	c1 = m.G5
	if j == c1 {
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bx {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bx + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	H = m.Env.PyObject_VectorcallMethod(m, c3, b+64, int32(-2147483646), int32(0))
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < by {
		goto y
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bz
	if bz != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	if H != 0 {
		goto al
	}
	e = h
	f = 361
	g = j
	goto a
am:
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if bu <= 1073741823 {
		goto an
	}
	e = c
	f = 355
	g = n
	goto a
u:
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[39])))
	cG = m.Env.PyObject_HasAttrWithError(m, h, cF)
	a = m.M
	switch cG + 1 {
	case 0:
		e = h
		f = 356
		g = j
		goto a
	case 1:
		goto ao
	default:
	}
	cH = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[39])))
	cI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	be = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if be == 0 {
		goto ap
	}
	cJ = m.T0[be].(func(*base.Module, int32, int32) int32)(m, h, bd)
	a = m.M
	k = cJ
aq:
	if k != 0 {
		goto ar
	}
	e = h
	f = 357
	g = j
	goto a
W:
	aE = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[42])))
	ac = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[43])))
	cn = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cm, ac, cn)
	a = m.M
	if w == 0 {
		goto as
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		q = w
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aF + 1
	q = w
z:
	aI = m.Env.PyObject_IsInstance(m, d, q)
	a = m.M
	if aI != -1 {
		goto at
	}
	z = c
	A = 353
	B = d
	C = q
	goto n
X:
	ck = m.Env.PyObject_SetAttr(m, i, aA, c)
	a = m.M
	aC = ck
	goto Y
Z:
	aa = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(aa)))
	if !(aD <= 1073741823) {
		p = aa
		r = c
		s = aa
		goto e
	}
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(ab))) = aD + 1
	p = ab
	r = c
	s = ab
	goto e
as:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto A
	}
	co = m.G20
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_GivenExceptionMatches(m, aG, cp)
	a = m.M
	if cq != 0 {
		goto au
	}
	e = c
	f = 353
	g = d
	goto a
A:
	aH = Fn2594(m, ac)
	a = m.M
	if aH != 0 {
		q = aH
		goto z
	}
	e = c
	f = 353
	g = d
	goto a
au:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
at:
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aJ {
		goto B
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aK
	if aK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
B:
	if aI != 0 {
		n = d
		goto C
	}
	aL = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[42])))
	ad = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[43])))
	cs = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cr, ad, cs)
	a = m.M
	if x == 0 {
		goto av
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		l = x
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aM + 1
	l = x
D:
	cw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cx = m.G32
	if cw == cx {
		goto aw
	}
	y = l
	t = 0
	aT = b + 68
	aU = -2147483647
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	aV = Fn2583(m, y, aT, aU)
	a = m.M
	if t == 0 {
		goto o
	}
	aW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aW {
		goto o
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aX
	if aX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	aY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aY {
		goto E
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aZ
	if aZ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
E:
	if aV != 0 {
		goto ay
	}
	e = c
	f = 354
	g = d
	goto a
C:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a2 + 1
az:
	cy = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[44])))
	cz = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cz)+72))
	if a4 == 0 {
		goto aA
	}
	cA = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, n, a3)
	a = m.M
	u = cA
aB:
	if u == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	a5 = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	a6 = m.Env.PyObject_VectorcallMethod(m, cD, b+64, int32(-2147483645), int32(0))
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto F
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	a9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a9 {
		goto G
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ba
	if ba != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
G:
	if a6 != 0 {
		goto aC
	}
	e = c
	f = 355
	g = n
	goto a
av:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto H
	}
	ct = m.G20
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_GivenExceptionMatches(m, aN, cu)
	a = m.M
	if cv != 0 {
		goto aD
	}
	e = c
	f = 354
	g = d
	goto a
H:
	aO = Fn2594(m, ad)
	a = m.M
	if aO != 0 {
		l = aO
		goto D
	}
	e = c
	f = 354
	g = d
	goto a
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
aw:
	ae = *(*int32)(unsafe.Add(a, uint32(l)+8))
	af = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aP {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aP + 1
aE:
	aQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aQ {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aQ + 1
aF:
	aR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aR {
		goto I
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aS
	if aS != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
I:
	y = ae
	t = af
	aT = b + 64
	aU = 2
	goto ax
ay:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		goto J
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
J:
	n = aV
	goto C
aA:
	cB = m.Env.PyObject_GetAttr(m, n, a3)
	a = m.M
	u = cB
	goto aB
aC:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto K
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	h = a6
	j = n
	goto u
aG:
	if G <= 1073741823 {
		goto aH
	}
	e = h
	f = 357
	g = j
	goto a
ao:
	cX = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[40])))
	cY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(cY)+76))
	if bq == 0 {
		goto aI
	}
	cZ = m.T0[bq].(func(*base.Module, int32, int32, int32) int32)(m, i, bp, h)
	a = m.M
	br = cZ
aJ:
	if 0 <= br {
		goto f
	}
	e = h
	f = 359
	g = j
	goto a
ap:
	cK = m.Env.PyObject_GetAttr(m, h, bd)
	a = m.M
	k = cK
	goto aq
ar:
	cL = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[46])))
	cM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cM)+64))
	if bg == 0 {
		goto aK
	}
	cN = m.G1
	cO = m.Env.Py_EnterRecursiveCall(m, cN+14034)
	a = m.M
	if cO != 0 {
		goto L
	}
	bh = m.T0[bg].(func(*base.Module, int32, int32, int32) int32)(m, k, bf, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bh != 0 {
		o = bh
		goto M
	}
	cP = m.Env.PyErr_Occurred(m)
	a = m.M
	if cP != 0 {
		goto L
	}
	cQ = m.G1
	cR = m.G24
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	m.Env.PyErr_SetString(m, cS, cQ+52899)
	a = m.M
L:
	z = h
	A = 357
	B = j
	C = k
	goto n
M:
	bj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bj {
		goto N
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bk
	if bk != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
N:
	cT = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[40])))
	cU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(cU)+76))
	if bm == 0 {
		goto aL
	}
	cV = m.T0[bm].(func(*base.Module, int32, int32, int32) int32)(m, i, bl, o)
	a = m.M
	bn = cV
aM:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if bn < 0 {
		goto aG
	}
	if 1073741823 < G {
		goto f
	}
	bo = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bo
	if bo != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto f
aK:
	bi = m.Env.PyObject_Call(m, k, bf, int32(0))
	a = m.M
	if bi != 0 {
		o = bi
		goto M
	}
	z = h
	A = 357
	B = j
	C = k
	goto n
aL:
	cW = m.Env.PyObject_SetAttr(m, i, bl, o)
	a = m.M
	bn = cW
	goto aM
aI:
	c0 = m.Env.PyObject_SetAttr(m, i, bp, h)
	a = m.M
	br = c0
	goto aJ
aH:
	bs = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bs
	bt = 357
	if bs == 0 {
		ag = h
		ah = bt
		ai = j
		aj = o
		goto m
	}
	e = h
	f = bt
	g = j
	goto a
an:
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bv
	bw = 355
	if bv != 0 {
		e = c
		f = bw
		g = n
		goto a
	}
	ag = c
	ah = bw
	ai = n
	aj = c
	goto m
g:
	bC = m.G5
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < bD {
		p = bC
		r = h
		s = j
		goto e
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = bD + 1
	p = bE
	r = h
	s = j
	goto e
al:
	bA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bA {
		goto g
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bB
	if bB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto g
}
func Fn3534(m *base.Module) int32 {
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
	aJ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[49])))
	aM = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[50])))
	aN = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[51])))
	T = Fn3553(m, b+140, b+144, aL, aM, aN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[52]))) = T
	if T == 0 {
		goto a
	}
	G = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[49])))
	aR = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[50])))
	aS = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[55])))
	U = Fn3553(m, b+136, b+144, aQ, aR, aS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[56]))) = U
	if U == 0 {
		goto a
	}
	n = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[49])))
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[62])))
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[63])))
	V = Fn3553(m, b+132, b+144, aY, aZ, a0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[64]))) = V
	if V == 0 {
		goto a
	}
	o = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[49])))
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[70])))
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[71])))
	W = Fn3553(m, b+128, b+144, a6, a7, a8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[72]))) = W
	if W == 0 {
		goto a
	}
	p = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[49])))
	bf = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[76])))
	bg = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[77])))
	X = Fn3553(m, b+124, b+144, be, bf, bg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[78]))) = X
	if X == 0 {
		goto a
	}
	z = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[49])))
	bl = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[81])))
	bm = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[82])))
	Y = Fn3553(m, b+120, b+144, bk, bl, bm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[83]))) = Y
	if Y == 0 {
		goto a
	}
	A = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[49])))
	br = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[86])))
	bs = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[87])))
	Z = Fn3553(m, b+116, b+144, bq, br, bs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[88]))) = Z
	if Z == 0 {
		goto a
	}
	B = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[49])))
	bx = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[91])))
	by = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[92])))
	aa = Fn3553(m, b+112, b+144, bw, bx, by, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[93]))) = aa
	if aa == 0 {
		goto a
	}
	H = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[49])))
	bC = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[95])))
	bD = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[96])))
	ab = Fn3553(m, b+108, b+144, bB, bC, bD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[97]))) = ab
	if ab == 0 {
		goto a
	}
	q = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[49])))
	bK = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[102])))
	bL = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[103])))
	ac = Fn3553(m, b+104, b+144, bJ, bK, bL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[104]))) = ac
	if ac == 0 {
		goto a
	}
	I = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[49])))
	bP = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[106])))
	bQ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[107])))
	ad = Fn3553(m, b+100, b+144, bO, bP, bQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[108]))) = ad
	if ad == 0 {
		goto a
	}
	l = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bR
	e2 = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = e2
	bS = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[49])))
	bX = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[113])))
	bY = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[114])))
	ae = Fn3553(m, b+96, b+144, bW, bX, bY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[115]))) = ae
	if ae == 0 {
		goto a
	}
	e = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[49])))
	ca = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[124])))
	cb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[125])))
	af = Fn3553(m, b+92, b+144, b9, ca, cb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[126]))) = af
	if af == 0 {
		goto a
	}
	g = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[49])))
	cl = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[127])))
	cm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[128])))
	cn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cn
	ag = Fn3553(m, b+88, b+144, ck, cl, cm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[130]))) = ag
	if ag == 0 {
		goto a
	}
	J = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[49])))
	cr = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[132])))
	cs = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[133])))
	ah = Fn3553(m, b+84, b+144, cq, cr, cs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[134]))) = ah
	if ah == 0 {
		goto a
	}
	v = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cu
	O = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = O
	cv = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[49])))
	cx = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[138])))
	cy = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[139])))
	ai = Fn3553(m, b+80, b+144, cw, cx, cy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[140]))) = ai
	if ai == 0 {
		goto a
	}
	C = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[49])))
	cD = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[144])))
	cE = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[145])))
	aj = Fn3553(m, b+76, b+144, cC, cD, cE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[146]))) = aj
	if aj == 0 {
		goto a
	}
	h = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[49])))
	cN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[152])))
	cO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[153])))
	cP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cP
	ak = Fn3553(m, b+72, b+144, cM, cN, cO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[155]))) = ak
	if ak == 0 {
		goto a
	}
	d = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cW
	e3 = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = e3
	cX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c3
	e4 = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e4
	P = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = P
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = P
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = am
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[171])))
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[172])))
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c7
	an = Fn3553(m, b+68, b+144, c4, c5, c6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[174]))) = an
	if an == 0 {
		goto a
	}
	D = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = da
	db = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[49])))
	dc = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[177])))
	dd = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[178])))
	ao = Fn3553(m, b+64, b+144, db, dc, dd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[179]))) = ao
	if ao == 0 {
		goto a
	}
	i = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = de
	df = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[49])))
	dm = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[184])))
	dn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[185])))
	do = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = do
	ap = Fn3553(m, b+60, b+144, dl, dm, dn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[187]))) = ap
	if ap == 0 {
		goto a
	}
	r = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ds
	e5 = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = base.I64_rotl(e5, int64(32))
	dt = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[49])))
	du = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[191])))
	dv = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[192])))
	aq = Fn3553(m, b+56, b+144, dt, du, dv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[193]))) = aq
	if aq == 0 {
		goto a
	}
	E = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[49])))
	dA = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[196])))
	dB = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[197])))
	ar = Fn3553(m, b+52, b+144, dz, dA, dB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[198]))) = ar
	if ar == 0 {
		goto a
	}
	s = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[49])))
	dI = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[203])))
	dJ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[204])))
	as = Fn3553(m, b+48, b+144, dH, dI, dJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[205]))) = as
	if as == 0 {
		goto a
	}
	f = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[49])))
	dV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[211])))
	dW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[212])))
	at = Fn3553(m, b+44, b+144, dU, dV, dW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[213]))) = at
	if at == 0 {
		goto a
	}
	j = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[49])))
	d5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[218])))
	d6 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[219])))
	au = Fn3553(m, b+40, b+144, d4, d5, d6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[220]))) = au
	if au == 0 {
		goto a
	}
	K = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[49])))
	ea = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[222])))
	eb = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[223])))
	av = Fn3553(m, b+36, b+144, d9, ea, eb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[224]))) = av
	if av == 0 {
		goto a
	}
	L = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[49])))
	ef = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[226])))
	eg = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[227])))
	aw = Fn3553(m, b+32, b+144, ee, ef, eg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[228]))) = aw
	if aw == 0 {
		goto a
	}
	k = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = el
	em = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = em
	en = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[49])))
	ep = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[234])))
	eq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[235])))
	ax = Fn3553(m, b+28, b+144, eo, ep, eq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[236]))) = ax
	if ax == 0 {
		goto a
	}
	w = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = er
	es = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = es
	et = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[49])))
	ew = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[238])))
	ex = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[239])))
	ay = Fn3553(m, b+24, b+144, ev, ew, ex, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[240]))) = ay
	if ay == 0 {
		goto a
	}
	t = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[49])))
	eE = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[243])))
	eF = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[244])))
	az = Fn3553(m, b+20, b+144, eD, eE, eF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[245]))) = az
	if az == 0 {
		goto a
	}
	x = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[49])))
	eL = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[248])))
	eM = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[249])))
	aA = Fn3553(m, b+16, b+144, eK, eL, eM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[250]))) = aA
	if aA == 0 {
		goto a
	}
	y = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[49])))
	eS = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[252])))
	eT = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[253])))
	aB = Fn3553(m, b+12, b+144, eR, eS, eT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[254]))) = aB
	if aB == 0 {
		goto a
	}
	u = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[49])))
	e0 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[260])))
	e1 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[261])))
	aC = Fn3553(m, b+8, b+144, eZ, e0, e1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[262]))) = aC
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
func Fn4008(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, by, b, bz, e, t, u, V, v, W, w, X, x, bA, bB, bC int32
	var y, Y, bD, bE, Z, bF, bG, bH, bI, aa, bJ, bK, bL, bM, ab, bN int32
	var bO, bP, bQ, ac, bR, bS, bT, bU, ad, bV, bW, bX, bY, z, ae, bZ int32
	var b0, af, b1, b2, b3, b4, ag, b5, b6, b7, b8, ah, b9, ca, cb, cc int32
	var ai, cd, ce, cf, cg, aj, ch, ci, cj, ck, ak, cl, cm, cn, co, al int32
	var cp, cq, cr, cs, am, ct, cu, cv, cw, an, cx, cy, cz, cA, ao, cB int32
	var cC, cD, cE, ap, cF, cG, cH, A, aq, cI, cJ, ar, cK, cL, cM, cN int32
	var as, cO, cP, at, l, au, i, av, cQ, aw, cR, ax, j, ay, cS, az int32
	var cT, aA, k, cU, B, cV, C, cW, D, aB, E, aC, F, aD, cX, G int32
	var aE, cY, cZ, aF, c0, c1, c2, c3, aG, c4, c5, c6, c7, aH, c8, c9 int32
	var da, db, aI, dc, dd, de, df, aJ, dg, dh, di, dj, H, aK, dk, dl int32
	var aL, dm, dn, do, dp, aM, dq, dr, ds, dt, aN, du, dv, dw, dx, aO int32
	var dy, dz, dA, dB, aP, dC, dD, dE, dF, aQ, dG, dH, dI, dJ, aR, dK int32
	var dL, dM, dN, aS, dO, dP, dQ, dR, aT, dS, dT, dU, dV, aU, dW, dX int32
	var dY, dZ, aV, d0, d1, d2, I, aW, d3, d4, aX, d5, d6, d7, d8, aY int32
	var d9, ea, aZ, n, a0, J, a1, eb, a2, ec, a3, K, a4, ed, a5, ee int32
	var a6, o, ef, eg, eh, f, g, h, ei, ej, ek, el, em, en, eo, ep int32
	var eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF int32
	var a7, L, eG, a8, eH, eI, c, N, a9, O, eJ, d, ba, eK, eL, p int32
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, P, bm, bn, bo, bp int32
	var Q, R, q, bq, br, bs, S, r, eM, eN, eO, T, s, bt, bu, bv int32
	var bw, bx int32
	_, _ = eh, eO
	U = 0
	by = m.G0
	b = by - 288
	m.G0 = b
	base.MemoryFill(m, b+176, U, int32(108))
	bz = m.G1
	base.MemoryCopy(m, b+64, bz+761456, int32(112))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == U {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 61675
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29040
	ef = m.G16
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_Format(m, eg, o+106044, b)
	a = m.M
c:
	T = 0
r:
	s = *(*int32)(unsafe.Add(a, uint32(b+176+T)))
	if s == 0 {
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bt {
		goto d
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bu
	if bu != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
d:
	bv = T + 4
	if bv != 108 {
		T = bv
		goto r
	}
	bw = m.G1
	Fn3811(m, bw+61646, 1239, bw+1634)
	a = m.M
	bx = 0
s:
	m.G0 = b + 288
	return bx
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 61675
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 29040
	eM = m.G16
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_Format(m, eN, r+106044, b+32)
	a = m.M
	goto c
a:
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(b)+268))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+264))
	el = *(*int32)(unsafe.Add(a, uint32(b)+260))
	em = *(*int32)(unsafe.Add(a, uint32(b)+256))
	en = *(*int32)(unsafe.Add(a, uint32(b)+252))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+248))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+244))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+240))
	er = *(*int32)(unsafe.Add(a, uint32(b)+236))
	es = *(*int32)(unsafe.Add(a, uint32(b)+232))
	et = *(*int32)(unsafe.Add(a, uint32(b)+228))
	eu = *(*int32)(unsafe.Add(a, uint32(b)+224))
	ev = *(*int32)(unsafe.Add(a, uint32(b)+220))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+216))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+212))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+208))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+204))
	eA = *(*int32)(unsafe.Add(a, uint32(b)+200))
	eB = *(*int32)(unsafe.Add(a, uint32(b)+196))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+192))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+188))
	eE = *(*int32)(unsafe.Add(a, uint32(b)+184))
	eF = *(*int32)(unsafe.Add(a, uint32(b)+180))
	a7 = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[264])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+176))
	eG = *(*int32)(unsafe.Add(a, uint32(L)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(eG)+72))
	if a8 == 0 {
		goto t
	}
	eH = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, L, a7)
	a = m.M
	c = eH
u:
	if c == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		O = N
		goto v
	}
	a9 = N + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	O = a9
v:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = el
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ev
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ew
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eD
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eF
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	eJ = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[265])))
	if d == 0 {
		goto w
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ba + 1
x:
	eK = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[266])))
	p = m.Env.PyObject_VectorcallMethod(m, eL, b+64, int32(-2147483646), d)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto k
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bd {
		goto l
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	if be != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bf {
		goto m
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bg
	if bg != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if p == 0 {
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bh {
		goto n
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bi
	if bi != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	bj = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bk {
		Q = bj
		goto o
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = bk + 1
	Q = bl
o:
	R = 0
y:
	q = *(*int32)(unsafe.Add(a, uint32(b+176+R)))
	if q == 0 {
		goto f
	}
	bq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bq {
		goto f
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = br
	if br != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	bs = R + 4
	if bs != 108 {
		R = bs
		goto y
	}
	bx = Q
	goto s
g:
	if l2 != 3 {
		goto q
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aB {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aB + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aC {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aC + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aD {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aD + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = F
	cX = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if cX != 0 {
		goto C
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aE {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aE + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = G
C:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cY != 0 {
		goto E
	}
	cZ = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < aF {
		goto F
	}
	c0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c0))) = aF + 1
F:
	c1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c1
E:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if c2 != 0 {
		goto G
	}
	c3 = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < aG {
		goto H
	}
	c4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c4))) = aG + 1
H:
	c5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c5
G:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if c6 != 0 {
		goto I
	}
	c7 = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < aH {
		goto J
	}
	c8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c8))) = aH + 1
J:
	c9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c9
I:
	da = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if da != 0 {
		goto K
	}
	db = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < aI {
		goto L
	}
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(dc))) = aI + 1
L:
	dd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dd
K:
	de = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if de != 0 {
		goto M
	}
	df = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < aJ {
		goto N
	}
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(dg))) = aJ + 1
N:
	dh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dh
M:
	di = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if di != 0 {
		goto O
	}
	dj = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[263])))
	aK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aK {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aK + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = H
O:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if dk != 0 {
		goto Q
	}
	dl = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < aL {
		goto R
	}
	dm = m.G5
	*(*int32)(unsafe.Add(a, uint32(dm))) = aL + 1
R:
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dn
Q:
	do = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if do != 0 {
		goto S
	}
	dp = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < aM {
		goto T
	}
	dq = m.G5
	*(*int32)(unsafe.Add(a, uint32(dq))) = aM + 1
T:
	dr = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dr
S:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if ds != 0 {
		goto U
	}
	dt = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < aN {
		goto V
	}
	du = m.G5
	*(*int32)(unsafe.Add(a, uint32(du))) = aN + 1
V:
	dv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dv
U:
	dw = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if dw != 0 {
		goto W
	}
	dx = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < aO {
		goto X
	}
	dy = m.G5
	*(*int32)(unsafe.Add(a, uint32(dy))) = aO + 1
X:
	dz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dz
W:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if dA != 0 {
		goto Y
	}
	dB = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < aP {
		goto Z
	}
	dC = m.G5
	*(*int32)(unsafe.Add(a, uint32(dC))) = aP + 1
Z:
	dD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dD
Y:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if dE != 0 {
		goto aa
	}
	dF = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < aQ {
		goto ab
	}
	dG = m.G5
	*(*int32)(unsafe.Add(a, uint32(dG))) = aQ + 1
ab:
	dH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dH
aa:
	dI = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if dI != 0 {
		goto ac
	}
	dJ = m.G26
	aR = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < aR {
		goto ad
	}
	dK = m.G26
	*(*int32)(unsafe.Add(a, uint32(dK))) = aR + 1
ad:
	dL = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dL
ac:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if dM != 0 {
		goto ae
	}
	dN = m.G14
	aS = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < aS {
		goto af
	}
	dO = m.G14
	*(*int32)(unsafe.Add(a, uint32(dO))) = aS + 1
af:
	dP = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dP
ae:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if dQ != 0 {
		goto ag
	}
	dR = m.G14
	aT = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < aT {
		goto ah
	}
	dS = m.G14
	*(*int32)(unsafe.Add(a, uint32(dS))) = aT + 1
ah:
	dT = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dT
ag:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if dU != 0 {
		goto ai
	}
	dV = m.G14
	aU = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < aU {
		goto aj
	}
	dW = m.G14
	*(*int32)(unsafe.Add(a, uint32(dW))) = aU + 1
aj:
	dX = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dX
ai:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if dY != 0 {
		goto ak
	}
	dZ = m.G26
	aV = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < aV {
		goto al
	}
	d0 = m.G26
	*(*int32)(unsafe.Add(a, uint32(d0))) = aV + 1
al:
	d1 = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = d1
ak:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if d2 != 0 {
		goto am
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aW {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aW + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = I
am:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if d3 != 0 {
		goto ao
	}
	d4 = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < aX {
		goto ap
	}
	d5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d5))) = aX + 1
ap:
	d6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = d6
ao:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if d7 != 0 {
		goto aq
	}
	d8 = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < aY {
		goto ar
	}
	d9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d9))) = aY + 1
ar:
	ea = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ea
aq:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if aZ != 0 {
		J = aZ
		goto as
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a0 + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = n
	J = n
as:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if a1 != 0 {
		K = a1
		goto au
	}
	eb = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < a2 {
		goto av
	}
	ec = m.G5
	*(*int32)(unsafe.Add(a, uint32(ec))) = a2 + 1
av:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = a3
	K = a3
au:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if a4 != 0 {
		f = K
		g = J
		h = a4
		goto a
	}
	ed = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < a5 {
		goto aw
	}
	ee = m.G5
	*(*int32)(unsafe.Add(a, uint32(ee))) = a5 + 1
aw:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = a6
	f = K
	g = J
	h = a6
	goto a
h:
	x = 0
	bA = m.G1
	bB = Fn3972(m, l3, l1+l2<<2, b+64, x, b+176, l2, t, bA+61675, x)
	a = m.M
	if bB < x {
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bC != 0 {
		goto ax
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Y {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Y + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = y
ax:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if bD != 0 {
		goto az
	}
	bE = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < Z {
		goto aA
	}
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(bF))) = Z + 1
aA:
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bG
az:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if bH != 0 {
		goto aB
	}
	bI = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < aa {
		goto aC
	}
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bJ))) = aa + 1
aC:
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bK
aB:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if bL != 0 {
		goto aD
	}
	bM = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < ab {
		goto aE
	}
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(bN))) = ab + 1
aE:
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bO
aD:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if bP != 0 {
		goto aF
	}
	bQ = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ac {
		goto aG
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = ac + 1
aG:
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bS
aF:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if bT != 0 {
		goto aH
	}
	bU = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < ad {
		goto aI
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = ad + 1
aI:
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bW
aH:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if bX != 0 {
		goto aJ
	}
	bY = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[263])))
	ae = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ae {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ae + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = z
aJ:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if bZ != 0 {
		goto aL
	}
	b0 = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < af {
		goto aM
	}
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b1))) = af + 1
aM:
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = b2
aL:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if b3 != 0 {
		goto aN
	}
	b4 = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < ag {
		goto aO
	}
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b5))) = ag + 1
aO:
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = b6
aN:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if b7 != 0 {
		goto aP
	}
	b8 = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < ah {
		goto aQ
	}
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b9))) = ah + 1
aQ:
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ca
aP:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if cb != 0 {
		goto aR
	}
	cc = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < ai {
		goto aS
	}
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(cd))) = ai + 1
aS:
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ce
aR:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if cf != 0 {
		goto aT
	}
	cg = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < aj {
		goto aU
	}
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(ch))) = aj + 1
aU:
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ci
aT:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cj != 0 {
		goto aV
	}
	ck = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < ak {
		goto aW
	}
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(cl))) = ak + 1
aW:
	cm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cm
aV:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if cn != 0 {
		goto aX
	}
	co = m.G26
	al = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < al {
		goto aY
	}
	cp = m.G26
	*(*int32)(unsafe.Add(a, uint32(cp))) = al + 1
aY:
	cq = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cq
aX:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cr != 0 {
		goto aZ
	}
	cs = m.G14
	am = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < am {
		goto a0
	}
	ct = m.G14
	*(*int32)(unsafe.Add(a, uint32(ct))) = am + 1
a0:
	cu = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cu
aZ:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cv != 0 {
		goto a1
	}
	cw = m.G14
	an = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < an {
		goto a2
	}
	cx = m.G14
	*(*int32)(unsafe.Add(a, uint32(cx))) = an + 1
a2:
	cy = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cy
a1:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if cz != 0 {
		goto a3
	}
	cA = m.G14
	ao = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ao {
		goto a4
	}
	cB = m.G14
	*(*int32)(unsafe.Add(a, uint32(cB))) = ao + 1
a4:
	cC = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cC
a3:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if cD != 0 {
		goto a5
	}
	cE = m.G26
	ap = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < ap {
		goto a6
	}
	cF = m.G26
	*(*int32)(unsafe.Add(a, uint32(cF))) = ap + 1
a6:
	cG = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cG
a5:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if cH != 0 {
		goto a7
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aq {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aq + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = A
a7:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if cI != 0 {
		goto a9
	}
	cJ = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < ar {
		goto ba
	}
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(cK))) = ar + 1
ba:
	cL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cL
a9:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if cM != 0 {
		goto bb
	}
	cN = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < as {
		goto bc
	}
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(cO))) = as + 1
bc:
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cP
bb:
	at = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if at != 0 {
		i = at
		goto bd
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+16))
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < au {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = au + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = l
	i = l
bd:
	av = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if av != 0 {
		j = av
		goto bf
	}
	cQ = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < aw {
		goto bg
	}
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(cR))) = aw + 1
bg:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ax
	j = ax
bf:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if ay != 0 {
		k = ay
		goto bh
	}
	cS = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < az {
		goto bi
	}
	cT = m.G5
	*(*int32)(unsafe.Add(a, uint32(cT))) = az + 1
bi:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = aA
	k = aA
bh:
	if 2 < uint32(l2) {
		f = j
		g = i
		h = k
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b+176+l2<<2)))
	if cU != 0 {
		goto bj
	}
	S = l2
	goto e
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < X {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = X + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = w
	goto h
j:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < W {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = W + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = v
	goto i
p:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < V {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = V + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = u
	goto j
bj:
	B = l2 + 1
	if B == 3 {
		f = j
		g = i
		h = k
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b+176+B<<2)))
	if cV == 0 {
		S = B
		goto e
	}
	C = l2 + 2
	if C == 3 {
		f = j
		g = i
		h = k
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b+176+C<<2)))
	if cW == 0 {
		S = C
		goto e
	}
	f = j
	g = i
	h = k
	goto a
t:
	eI = m.Env.PyObject_GetAttr(m, L, a7)
	a = m.M
	c = eI
	goto u
b:
	bp = m.G1
	Fn3811(m, bp+61646, 1293, bp+1634)
	a = m.M
	Q = 0
	goto o
w:
	if 1073741823 < O {
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		bn = P
		goto bn
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bm {
		goto b
	}
	bn = bm
bn:
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bo
	if bo != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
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
	cP = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cP
	e2 = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[268])))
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
	cR = Fn4926(m, l3, l1+l2<<2, b+56, b+72, aF, aj, cQ+27850)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aH + 27850
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cT
	cU = m.G16
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_Format(m, cV, aH+96156, b+48)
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
	Fn4659(m, cN+27823, 677, cN+1823)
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
	Fn4659(m, cC+27823, h, cC+1823)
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
	de = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[270])))
	an = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[271])))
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
	aT = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[272])))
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
	aX = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[273])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[274])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R + 27850
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R + 29040
	db = m.G16
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_Format(m, dc, R+106044, b+16)
	a = m.M
	goto d
ai:
	c1 = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[275])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 27850
	cX = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cX
	cY = m.G16
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_Format(m, cZ, ak+96156, b)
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
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[276])))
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
	cm = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[277])))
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
	dB = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[270])))
	ar = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[271])))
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
	bh = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[272])))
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
	bl = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[278])))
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
	bs = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[279])))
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
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[280])))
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
	dY = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[270])))
	av = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[271])))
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
	bF = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[272])))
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
	bJ = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[281])))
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
	bR = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[282])))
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
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[280])))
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
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[283])))
	if em == 0 {
		goto D
	}
	E = 687
	az = 0
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[271])))
	w = Fn4654(m, eo)
	a = m.M
	if w == az {
		ad = az
		ae = E
		goto h
	}
	ep = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[272])))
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
	b4 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[284])))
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
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[280])))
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
	cc = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[285])))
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
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[286])))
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
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[287])))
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
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[280])))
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
	m.Env.PyErr_SetString(m, dD, dB+38697)
	a = m.M
	j = au
	l = a0
	goto b
ax:
	a1 = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[270])))
	av = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[288])))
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
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[289])))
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
	dM = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[270])))
	ax = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[290])))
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
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[291])))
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
	ej = m.Env.PyErr_Format(m, ei, eg+106128, b)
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
	bT = 29040
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bS + bT
	ek = m.G34
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_Format(m, el, bS+55209, b+16)
	a = m.M
	e = ac
	f = bR
	g = i
	h = 0
	goto a
aU:
	bT = 106664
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
	ca = 29040
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b9 + ca
	ep = m.G34
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_Format(m, eq, b9+55209, b+32)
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
	ca = 106664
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
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[280])))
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
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[292])))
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
	Fn4659(m, dx+28390, l, dx+1823)
	a = m.M
	E = dw
	goto c
}
func Fn6889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dx, b, bg, dy, an, bh, aM, bi, aN, bj, aO, dz, dA, aP, bk, aQ int32
	var bl, ao, dB, dC, dD, aR, dE, dF, bm, aS, aT, bn, dG, bo, bp, aU int32
	var F, G, dH, dI, dJ, dK, bq, p, h, br, dL, dM, c, bs, bt, bu int32
	var dN, dO, bv, bw, ap, bx, dP, by, aV, bz, bA, P, dQ, dR, dS, dT int32
	var bB, bC, bD, dU, dV, dW, aq, bE, aW, bF, bG, aX, bH, Q, R, bI int32
	var bJ, i, bK, bL, bM, dX, aY, t, S, bN, dY, dZ, bO, bP, bQ, bR int32
	var bS, d, j, d0, bT, d1, aZ, d2, T, bU, bV, d3, d4, d5, bW, q int32
	var d6, bX, d7, bY, d8, d9, k, ar, bZ, b0, ea, b1, eb, b2, ec, ed int32
	var H, b3, ee, ef, a0, a1, b4, b5, b6, b7, b8, U, I, b9, ca, l int32
	var cb, cc, cd, ce, cf, cg, eg, eh, ei, ej, ch, V, W, X, Y, ci int32
	var cj, ck, cl, cm, cn, co, cp, a2, ek, cq, el, em, en, eo, ep, eq int32
	var er, es, et, eu, ev, as, n, ew, cr, ex, cs, ey, ez, e, ct, a3 int32
	var cu, a4, eA, cv, cw, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL int32
	var at, eM, a5, au, cx, f, eN, cy, eO, cz, eP, eQ, u, a6, av, g int32
	var cA, cB, a7, eR, cC, cD, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1 int32
	var e2, aw, cE, e3, a8, ax, cF, o, ay, e4, e5, e6, e7, cG, az, e8 int32
	var e9, fa, cH, a9, ba, bb, cI, Z, cJ, cK, cL, cM, cN, cO, cP, fb int32
	var fc, aa, cQ, cR, aA, bc, cS, cT, r, cU, ab, ac, ad, ae, cV, cW int32
	var cX, fd, cY, cZ, fe, ff, fg, bd, c0, c1, c2, c3, be, J, af, ag int32
	var ah, v, ai, aj, ak, c4, c5, c6, c7, aB, aC, aD, aE, aF, aG, c8 int32
	var c9, w, x, y, z, A, da, db, dc, dd, de, df, dg, dh, B, C int32
	var K, di, bf, L, N, O, dj, dk, D, E, dl, dm, dn, s, aH, do int32
	var dp, aI, dq, dr, al, aJ, fh, fi, fj, aK, ds, dt, aL, du, dv, dw int32
	var am int32
	var fk int64
	_, _, _, _, _ = dD, dT, dW, fg, fj
	dx = m.G0
	b = dx - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	bg = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dy
	fk = *(*int64)(unsafe.Add(a, uint32(bg)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fk
	if l3 == 0 {
		goto w
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if an < 0 {
		goto e
	}
	if an == 0 {
		goto w
	}
	bh = l1 + l2<<2
	switch l2 {
	case 0:
		goto ag
	case 1:
		goto x
	case 2:
		goto ah
	default:
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ao + 70007
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ao + 29040
	dB = m.G16
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_Format(m, dC, ao+106044, b+48)
	a = m.M
f:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aL == 0 {
		goto k
	}
	du = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < du {
		goto k
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dv
	if dv != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
k:
	dw = m.G1
	Fn6255(m, dw+69970, 2295, dw+2714)
	a = m.M
	am = 0
g:
	m.G0 = b + 160
	return am
e:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aK == 0 {
		goto f
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ds {
		goto f
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dt
	if dt != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aJ + 70007
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aJ + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aJ + 29040
	fh = m.G16
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = m.Env.PyErr_Format(m, fi, aJ+106044, b+80)
	a = m.M
	goto e
aj:
	al = F + 2
	goto b
ak:
	al = F + 3
	goto b
h:
	p = *(*int32)(unsafe.Add(a, uint32(b)+116))
	h = *(*int32)(unsafe.Add(a, uint32(b)+112))
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < br {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = br + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = p
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = h
	c = m.Env.PyObject_VectorcallMethod(m, dM, b+128, int32(-2147483646), int32(0))
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bs {
		goto y
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bt
	if bt != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if c == 0 {
		goto z
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dN = m.G13
	if bu == dN {
		goto am
	}
	dO = m.G11
	if bu != dO {
		goto an
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bv != 2 {
		P = bv
		goto A
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bx {
		by = bw
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bx + 1
	dP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	by = dP
ao:
	aV = *(*int32)(unsafe.Add(a, uint32(by)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(aV)))
	if bz <= 1073741823 {
		bG = bz
		aX = aV
		bH = ap
		goto B
	}
	Q = aV
	R = ap
C:
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bI {
		d = Q
		j = R
		goto i
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bJ
	if bJ == 0 {
		bQ = c
		bR = Q
		bS = R
		goto D
	}
	d = Q
	j = R
i:
	d0 = m.G5
	if d == d0 {
		goto E
	}
	bT = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[296])))
	aZ = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[297])))
	d2 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, d1, aZ, d2)
	a = m.M
	if T == 0 {
		goto ap
	}
	bU = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bU {
		q = T
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bU + 1
	q = T
F:
	d6 = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[298])))
	d7 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if bY == 0 {
		goto aq
	}
	d8 = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, q, bX)
	a = m.M
	k = d8
ar:
	if k != 0 {
		goto as
	}
	ar = 0
	J = q
	af = ar
	ag = d
	ah = ar
	v = ar
	ai = j
	aj = 2297
	ak = ar
l:
	c4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c4 {
		goto G
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c5
	if c5 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
G:
	if v == 0 {
		goto m
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c6 {
		goto m
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c7
	if c7 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	if ah == 0 {
		w = af
		x = ag
		y = ai
		z = aj
		A = ak
		goto n
	}
	aB = af
	aC = ag
	aD = ah
	aE = ai
	aF = aj
	aG = ak
at:
	c8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < c8 {
		w = aB
		x = aC
		y = aE
		z = aF
		A = aG
		goto n
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = c9
	if c9 != 0 {
		w = aB
		x = aC
		y = aE
		z = aF
		A = aG
		goto n
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	w = aB
	x = aC
	y = aE
	z = aF
	A = aG
n:
	if A == 0 {
		goto o
	}
	da = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < da {
		goto o
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = db
	if db != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
o:
	if w == 0 {
		B = x
		C = y
		K = z
		goto c
	}
	dc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dc {
		B = x
		C = y
		K = z
		goto c
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dd
	if dd != 0 {
		B = x
		C = y
		K = z
		goto c
	}
	de = w
	df = x
	dg = y
	dh = z
au:
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
	B = df
	C = dg
	K = dh
c:
	di = m.G1
	Fn6255(m, di+69970, K, di+2714)
	a = m.M
	bf = 0
	if C == bf {
		D = bf
		E = B
		goto p
	}
	L = bf
	N = B
	O = C
q:
	dj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dj {
		D = L
		E = N
		goto p
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dk
	if dk != 0 {
		D = L
		E = N
		goto p
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	D = L
	E = N
p:
	if E == 0 {
		s = D
		goto j
	}
	dl = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dl {
		s = D
		goto j
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dm
	if dm != 0 {
		s = D
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	s = D
j:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aH == 0 {
		goto r
	}
	do = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < do {
		goto r
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dp
	if dp != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
r:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aI == 0 {
		am = s
		goto g
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dq {
		am = s
		goto g
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dr
	if dr != 0 {
		am = s
		goto g
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	am = s
	goto g
H:
	bm = (2 - l2) & 3
	if bm == 0 {
		aU = l2
		goto av
	}
	aS = l2
	aT = b + 112 + l2<<2
	bn = bm
aw:
	dG = *(*int32)(unsafe.Add(a, uint32(aT)))
	if dG == 0 {
		al = aS
		goto b
	}
	bo = aS + 1
	bp = bn + -1
	if bp != 0 {
		aS = bo
		aT = aT + 4
		bn = bp
		goto aw
	}
	aU = bo
av:
	if uint32(l2+1) < 3 {
		goto h
	}
	F = aU
	G = b + 112 + aU<<2
ax:
	dH = *(*int32)(unsafe.Add(a, uint32(G)))
	if dH == 0 {
		al = F
		goto b
	}
	dI = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if dI != 0 {
		goto ay
	}
	al = F + 1
	goto b
ag:
	aR = 0
	dE = m.G1
	dF = Fn6687(m, l3, bh, b+128, aR, b+112, l2, an, dE+70007, aR)
	a = m.M
	if dF < aR {
		goto e
	}
	goto H
w:
	if l2 != 2 {
		goto ai
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bk = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bk {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bk + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bl {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bl + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aQ
	goto h
x:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bj {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bj + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aN
	aO = 0
	dz = m.G1
	dA = Fn6687(m, l3, bh, b+128, aO, b+112, l2, an, dz+70007, aO)
	a = m.M
	if dA < aO {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto H
ah:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bi {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bi + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aM
	goto x
ay:
	dJ = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if dJ == 0 {
		goto aj
	}
	dK = *(*int32)(unsafe.Add(a, uint32(G+12)))
	if dK == 0 {
		goto ak
	}
	bq = F + 4
	if bq != 2 {
		F = bq
		G = G + 16
		goto ax
	}
	goto h
z:
	dn = m.G1
	Fn6255(m, dn+69970, 2296, dn+2714)
	a = m.M
	s = 0
	goto j
I:
	be = 0
	J = t
	af = be
	ag = be
	ah = c0
	v = c1
	ai = be
	aj = c2
	ak = c3
	goto l
J:
	cW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cW {
		goto K
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cX
	if cX != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	fd = Fn6738(m)
	a = m.M
	if fd != 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cV
	cY = m.G1
	if t != 0 {
		goto aE
	}
	cZ = 29040
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cY + cZ
	fe = m.G34
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.Env.PyErr_Format(m, ff, cY+55209, b+32)
	a = m.M
aD:
	if t == 0 {
		goto z
	}
	bd = 0
	c0 = bd
	c1 = bd
	c2 = 2296
	c3 = bd
	goto I
d:
	J = n
	af = 0
	ag = d
	ah = ab
	v = ac
	ai = j
	aj = ad
	ak = ae
	goto l
a:
	cU = m.G1
	Fn6255(m, cU+69970, r, cU+2714)
	a = m.M
	L = 0
	N = d
	O = j
	goto q
E:
	a2 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ek = m.G33
	if a2 != ek {
		goto aG
	}
	cq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cq {
		n = p
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cq + 1
	n = p
L:
	ew = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[299])))
	ex = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(ex)+72))
	if cs == 0 {
		goto aH
	}
	ey = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, h, cr)
	a = m.M
	e = ey
aI:
	ct = 2300
	a3 = 0
	if e != 0 {
		goto aJ
	}
	cu = 0
	ab = a3
	ac = cu
	ad = ct
	ae = cu
	goto d
M:
	cl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cl {
		goto N
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cm
	if cm != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	if ck == 0 {
		goto E
	}
	cn = m.G5
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < co {
		L = cn
		N = d
		O = j
		goto q
	}
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(cp))) = co + 1
	L = cp
	N = d
	O = j
	goto q
s:
	ci = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ci {
		B = W
		C = X
		K = Y
		goto c
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cj
	if cj != 0 {
		B = W
		C = X
		K = Y
		goto c
	}
	de = V
	df = W
	dg = X
	dh = Y
	goto au
D:
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
	d = bR
	j = bS
	goto i
aK:
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bL {
		goto O
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bM
	if bM != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	dX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(dX)+112))
	t = m.T0[aY].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if t != 0 {
		goto aL
	}
	cV = 0
	goto J
P:
	bK = 0
	V = c
	W = bK
	X = bK
	Y = 2296
	goto s
an:
	i = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if i != 0 {
		goto aK
	}
	goto P
B:
	*(*int32)(unsafe.Add(a, uint32(aX))) = bG + 1
	Q = aX
	R = bH
	goto C
aM:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bE {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bE + 1
aN:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741824 <= bF {
		Q = aW
		R = aq
		goto C
	}
	bG = bF
	aX = aW
	bH = aq
	goto B
A:
	if P < 3 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	dQ = m.G1
	dR = m.G34
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = m.Env.PyErr_Format(m, dS, dQ+106128, b)
	a = m.M
	goto P
am:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bA == 2 {
		goto aM
	}
	P = bA
	goto A
aO:
	bB = 0
	if P < bB {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = P
	bC = m.G1
	if P == 1 {
		goto aQ
	}
	bD = 29040
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bC + bD
	dU = m.G34
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_Format(m, dV, bC+55209, b+16)
	a = m.M
aP:
	V = c
	W = 0
	X = bB
	Y = 2296
	goto s
aQ:
	bD = 106664
	goto aR
aL:
	S = m.T0[aY].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if S == 0 {
		cV = 1
		goto J
	}
	bN = 0
	dY = m.T0[aY].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	dZ = Fn6741(m, dY, 2)
	a = m.M
	if !(bN <= dZ) {
		c0 = i
		c1 = S
		c2 = 2296
		c3 = bN
		goto I
	}
	bO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bO {
		d = S
		j = t
		goto i
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bP
	if bP != 0 {
		d = S
		j = t
		goto i
	}
	bQ = i
	bR = S
	bS = t
	goto D
ap:
	bV = m.Env.PyErr_Occurred(m)
	a = m.M
	if bV == 0 {
		goto Q
	}
	d3 = m.G20
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_GivenExceptionMatches(m, bV, d4)
	a = m.M
	if d5 != 0 {
		goto aS
	}
	r = 2297
	goto a
Q:
	bW = Fn6258(m, aZ)
	a = m.M
	if bW != 0 {
		q = bW
		goto F
	}
	r = 2297
	goto a
aS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
aq:
	d9 = m.Env.PyObject_GetAttr(m, q, bX)
	a = m.M
	k = d9
	goto ar
as:
	bZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bZ {
		goto R
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b0
	if b0 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
R:
	ea = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[300])))
	eb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(eb)+72))
	if b2 == 0 {
		goto aT
	}
	ec = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, d, b1)
	a = m.M
	H = ec
aU:
	if H != 0 {
		goto aV
	}
	b3 = 0
	aB = b3
	aC = d
	aD = k
	aE = j
	aF = 2297
	aG = b3
	goto at
aT:
	ed = m.Env.PyObject_GetAttr(m, d, b1)
	a = m.M
	H = ed
	goto aU
aV:
	ee = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ef = m.G32
	if ee == ef {
		goto aW
	}
	b8 = b + 132
	U = k
	I = 0
	b9 = -2147483647
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = I
	ca = 0
	l = Fn6235(m, U, b8, b9, ca)
	a = m.M
	if I == ca {
		goto t
	}
	cb = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cb {
		goto t
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cc
	if cc != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
t:
	cd = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cd {
		goto S
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ce
	if ce != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
S:
	cf = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cf {
		goto T
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cg
	if cg != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
T:
	if l != 0 {
		goto aY
	}
	r = 2297
	goto a
aW:
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < b4 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = b4 + 1
aZ:
	b5 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < b5 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = b5 + 1
a0:
	b6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b6 {
		goto U
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b7
	if b7 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
U:
	b8 = b + 128
	U = a0
	I = a1
	b9 = 2
	goto aX
aY:
	eg = m.G26
	if l == eg {
		goto V
	}
	eh = m.G14
	if l == eh {
		goto V
	}
	ei = m.G5
	if l != ei {
		goto a1
	}
V:
	ej = m.G26
	ck = base.B2i32(l == ej)
	goto M
a1:
	ch = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= ch {
		ck = ch
		goto M
	}
	V = l
	W = d
	X = j
	Y = 2297
	goto s
aG:
	el = m.G27
	if a2 != el {
		goto a2
	}
	em = m.G27
	en = *(*int32)(unsafe.Add(a, uint32(em)+44))
	eo = m.T0[en].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	as = eo
W:
	if as != 0 {
		n = as
		goto L
	}
	r = 2299
	goto a
a2:
	ep = m.G25
	if a2 == ep {
		eq = m.G25
		er = *(*int32)(unsafe.Add(a, uint32(eq)+44))
		es = m.T0[er].(func(*base.Module, int32) int32)(m, p)
		a = m.M
		as = es
		goto W
	}
	et = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[301])))
	ev = m.Env.PyObject_Format(m, p, eu)
	a = m.M
	as = ev
	goto W
aH:
	ez = m.Env.PyObject_GetAttr(m, h, cr)
	a = m.M
	e = ez
	goto aI
aJ:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eA = m.G33
	if a4 != eA {
		goto a3
	}
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	if cv <= 1073741823 {
		goto a4
	}
	f = e
u:
	eN = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[302])))
	eO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(eO)+72))
	if cz == 0 {
		goto a5
	}
	eP = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, h, cy)
	a = m.M
	u = eP
a6:
	a6 = 2301
	if u != 0 {
		goto a7
	}
	ab = a3
	ac = 0
	ad = a6
	ae = f
	goto d
X:
	if 1073741823 < a5 {
		f = au
		goto u
	}
	cx = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cx
	if cx != 0 {
		f = au
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = au
	goto u
a3:
	eB = m.G27
	if a4 != eB {
		goto a8
	}
	eC = m.G27
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+44))
	eE = m.T0[eD].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	at = eE
Y:
	if at != 0 {
		goto a9
	}
	ab = a3
	ac = e
	ad = ct
	ae = 0
	goto d
a4:
	cw = cv + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = cw
	a5 = cw
	au = e
	goto X
a8:
	eF = m.G25
	if a4 == eF {
		eG = m.G25
		eH = *(*int32)(unsafe.Add(a, uint32(eG)+44))
		eI = m.T0[eH].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		at = eI
		goto Y
	}
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[301])))
	eL = m.Env.PyObject_Format(m, e, eK)
	a = m.M
	at = eL
	goto Y
a9:
	eM = *(*int32)(unsafe.Add(a, uint32(e)))
	a5 = eM
	au = at
	goto X
a5:
	eQ = m.Env.PyObject_GetAttr(m, h, cy)
	a = m.M
	u = eQ
	goto a6
a7:
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	av = 0
	g = Fn6235(m, u, b+128|4, -2147483648, av)
	a = m.M
	if g == av {
		ab = av
		ac = u
		ad = a6
		ae = f
		goto d
	}
	cA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cA {
		goto Z
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cB
	if cB != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Z:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eR = m.G33
	if a7 != eR {
		goto ba
	}
	cC = *(*int32)(unsafe.Add(a, uint32(g)))
	if cC <= 1073741823 {
		goto bb
	}
	o = g
v:
	ay = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e7
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = n
	cG = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
	az = 7
	e8 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	e9 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	fa = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a9 = 25
	ba = 31
	bb = 2
	cI = *(*int32)(unsafe.Add(a, uint32(o)+16))
	Z = Fn6750(m, b+128, az, e8+e9+fa+89, cH<<(uint(a9)%32)>>(uint(ba)%32)+int32(uint32(cH)>>(uint(bb)%32))&az|(cG<<(uint(a9)%32)>>(uint(ba)%32)+int32(uint32(cG)>>(uint(bb)%32))&az)|(cI<<(uint(a9)%32)>>(uint(ba)%32)+int32(uint32(cI)>>(uint(bb)%32))&az))
	a = m.M
	if Z != 0 {
		goto bc
	}
	ab = av
	ac = o
	ad = 2299
	ae = f
	goto d
aa:
	if 1073741823 < a8 {
		o = ax
		goto v
	}
	cF = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cF
	if cF != 0 {
		o = ax
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	o = ax
	goto v
ba:
	eS = m.G27
	if a7 != eS {
		goto bd
	}
	eT = m.G27
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+44))
	eV = m.T0[eU].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	aw = eV
ab:
	if aw != 0 {
		goto be
	}
	cE = 0
	J = n
	af = g
	ag = d
	ah = cE
	v = cE
	ai = j
	aj = a6
	ak = f
	goto l
bb:
	cD = cC + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cD
	a8 = cD
	ax = g
	goto aa
bd:
	eW = m.G25
	if a7 == eW {
		eX = m.G25
		eY = *(*int32)(unsafe.Add(a, uint32(eX)+44))
		eZ = m.T0[eY].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		aw = eZ
		goto ab
	}
	e0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[301])))
	e2 = m.Env.PyObject_Format(m, g, e1)
	a = m.M
	aw = e2
	goto ab
be:
	e3 = *(*int32)(unsafe.Add(a, uint32(g)))
	a8 = e3
	ax = aw
	goto aa
bc:
	cJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cJ {
		goto ac
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cK
	if cK != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ac:
	cL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cL {
		goto ad
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cM
	if cM != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ad:
	cN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cN {
		goto ae
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cO
	if cO != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ae:
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Z
	fb = m.G6
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	aa = Fn6235(m, fc, b+124, -2147483647, cP)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cQ {
		goto af
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cR
	if cR != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
af:
	aA = 2298
	if aa == 0 {
		r = aA
		goto a
	}
	bc = 0
	Fn6291(m, aa, bc, bc, bc)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cS {
		r = aA
		goto a
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cT
	if cT != 0 {
		r = aA
		goto a
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	r = aA
	goto a
aE:
	cZ = 106664
	goto aF
}
func Fn9632(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dd = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dd
	eP = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[308])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao + 29040
	dg = m.G16
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_Format(m, dh, ao+106044, b)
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
	Fn9508(m, c3+5199, 309, c3+2456)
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
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aB + 29040
	eM = m.G16
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_Format(m, eN, aB+106044, b+32)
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
	Fn9508(m, cK+5199, O, cK+2456)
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
	dk = Fn9587(m, l3, aT, b+64, b+56, l2, an, dj+5205)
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
	df = Fn9587(m, l3, aT, b+64, b+56, l2, an, de+5205)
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
		ds = Fn9621(m, f, c)
		a = m.M
		o = ds
		goto D
	}
ax:
	dt = Fn9622(m, f, c)
	a = m.M
	o = dt
	goto D
aw:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	du = m.G27
	dv = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[309])))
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
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[310])))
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
	bg = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[310])))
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
	bp = Fn9630(m, e, C)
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
	D = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[310])))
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
	bU = Fn9630(m, g, G)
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
	d3 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[311])))
	aO = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[312])))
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
	au = Fn9507(m, U, bF, bE)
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
	bz = Fn9517(m, aO)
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
	b5 = Fn9606(m, q, v)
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
		ed = Fn9621(m, f, g)
		a = m.M
		q = ed
		goto V
	}
be:
	ee = Fn9622(m, f, g)
	a = m.M
	q = ee
	goto V
W:
	if b2 == 0 {
		goto bf
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	if eg != 0 {
		eh = Fn9621(m, f, e)
		a = m.M
		v = eh
		goto X
	}
bf:
	ei = Fn9622(m, f, e)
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
		el = Fn9621(m, f, d)
		a = m.M
		w = el
		goto O
	}
bh:
	em = Fn9622(m, f, d)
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
	cn = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[309])))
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
	er = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[310])))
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
	cs = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[310])))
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
func Fn11032(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cN = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cN
	d4 = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[314])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 7166
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 29040
	cQ = m.G16
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, H+106044, b)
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
	Fn10704(m, cL+7001, 1020, cL+3421)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 7166
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X + 29040
	d1 = m.G16
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_Format(m, d2, X+106044, b+32)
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
	c1 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[315])))
	ak = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[316])))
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
	c8 = m.G79
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c9
	da = m.G80
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = db
	dc = m.G21
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dd
	de = m.G81
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = df
	dg = m.G70
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dh
	aR = 0
	di = Fn10696(m, B, aQ, aP, aR)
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
	aX = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[317])))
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
	a2 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[318])))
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
	L = Fn10696(m, C, bb, bc, ao)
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
	bp = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[319])))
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
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[320])))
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
	dx = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dx
	q = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[322])))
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
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[323])))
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
	Fn10704(m, bT+7001, 1028, bT+3421)
	a = m.M
	Fn10906(m, D, b+108, b+104, b+100)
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
	dL = m.G26
	if h == dL {
		goto S
	}
	dM = m.G14
	if h == dM {
		goto S
	}
	dN = m.G5
	if h != dN {
		goto aD
	}
S:
	dO = m.G26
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
	Fn10728(m, dQ, v, w, x)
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
	Fn10704(m, cC+7001, 1021, cC+3421)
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
	cU = Fn10893(m, l3, ax, b+64, af, b+56, l2, G, cT+7166, af)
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
	cP = Fn10893(m, l3, ax, b+64, ac, b+56, l2, G, cO+7166, ac)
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
	c3 = m.G20
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_GivenExceptionMatches(m, aJ, c4)
	a = m.M
	if c5 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aO:
	aK = Fn10711(m, ak)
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
	dS = m.Env.Py_EnterRecursiveCall(m, dR+14034)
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
	dV = m.G24
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	m.Env.PyErr_SetString(m, dW, dU+52899)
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
	bN = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[324])))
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
	dG = m.Env.Py_EnterRecursiveCall(m, dF+14034)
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
	dJ = m.G24
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	m.Env.PyErr_SetString(m, dK, dI+52899)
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
func Fn11316(m *base.Module, l0 int32) int32 {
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
	aB = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[325])))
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
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[325]))) = l0
	O = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[326]))) = O
	Z = 0
	if O != 0 {
		goto E
	}
	b = Z
	c = 1
a:
	eU = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[325])))
	if cy == 0 {
		goto F
	}
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[326])))
	if b^1|base.B2i32(eW == 0) != 0 {
		Y = cy
		goto G
	}
	az = m.G1
	Fn11328(m, az+21647, c, az+1730)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[325])))
	if cz == 0 {
		goto d
	}
	Y = cz
G:
	eX = m.G1
	*(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[325]))) = 0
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
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[325])))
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
	m.Env.PyErr_SetString(m, cH, cF+101618)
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
	aG = m.Env.PyImport_AddModuleRef(m, aF+20925)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[327]))) = aG
	if aG == 0 {
		b = Z
		c = 1
		goto a
	}
	aH = m.G1
	aI = m.Env.PyImport_AddModuleRef(m, aH+68205)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[328]))) = aI
	if aI == 0 {
		b = Z
		c = 1
		goto a
	}
	aJ = 0
	aa = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[325])))
	cJ = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[327])))
	cK = m.Env.PyObject_SetAttrString(m, cI, aa+87812, cJ)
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
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ac + 21652
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ac + 57452
	aL = d + 48
	cM = m.Env.PyOS_snprintf(m, aL, int32(200), ac+78831, d+aK)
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
	*(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[329]))) = aO
	if aO == 0 {
		b = aN
		c = 1
		goto a
	}
	aP = 0
	aQ = m.G1
	aR = m.Env.PyBytes_FromStringAndSize(m, aQ+106664, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[330]))) = aR
	if aR == 0 {
		b = aP
		c = 1
		goto a
	}
	aS = 0
	aT = m.G1
	aU = m.Env.PyUnicode_FromStringAndSize(m, aT+106664, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[331]))) = aU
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
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(cP+630016+af))))
	x = aW
	P = cQ | 65280
	s = af + 1
M:
	if P&1 == 0 {
		goto N
	}
	cR = m.G1
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(cR+630016+s))))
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
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(cW+629744+T))))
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
	aZ = cT + 630016 + s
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
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(cU+630016+s+2))))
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
	m.Env.PyErr_SetString(m, eT, eR+77335)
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
	*(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[332]))) = a7
	if a7 == 0 {
		goto e
	}
	c1 = m.G1
	a8 = m.Env.PyBytes_FromStringAndSize(m, n+2, int32(22))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[333]))) = a8
	if a8 == 0 {
		goto e
	}
	c2 = m.G1
	a9 = m.Env.PyBytes_FromStringAndSize(m, n+24, int32(23))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[334]))) = a9
	if a9 == 0 {
		goto e
	}
	c3 = m.G1
	ba = m.Env.PyBytes_FromStringAndSize(m, n+47, int32(24))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[335]))) = ba
	if ba == 0 {
		goto e
	}
	c4 = m.G1
	bb = m.Env.PyBytes_FromStringAndSize(m, n+71, int32(48))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[336]))) = bb
	if bb == 0 {
		goto e
	}
	c5 = m.G1
	bc = m.Env.PyBytes_FromStringAndSize(m, n+119, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[337]))) = bc
	if bc == 0 {
		goto e
	}
	c6 = m.G1
	bd = m.Env.PyBytes_FromStringAndSize(m, n+123, int32(36))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[338]))) = bd
	if bd == 0 {
		goto e
	}
	c7 = m.G1
	be = m.Env.PyBytes_FromStringAndSize(m, n+159, int32(38))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[339]))) = be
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
	c9 = *(*int32)(unsafe.Add(a, uint32(c8+1020308+an)))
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
	bk = Fn11317(m, 0, bj+885424, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[340]))) = bk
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
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[340])))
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
	*(*int32)(unsafe.Add(a, uint32(cZ+1020308+T+144))) = V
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
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[341])))
	if dh == 0 {
		goto aa
	}
	ao = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[325])))
	dj = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[342])))
	dk = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[343])))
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
	dn = m.Env.PyDict_GetItemString(m, ap, dm+21652)
	a = m.M
	if dn != 0 {
		goto ab
	}
	bo = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[325])))
	dp = m.Env.PyDict_SetItemString(m, ap, bo+21652, do)
	a = m.M
	if dp < 0 {
		goto c
	}
ab:
	l = m.G1
	aq = m.G9
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[344]))) = aq
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[345]))) = aq
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[346]))) = aq
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[347]))) = l + 1020700
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[348]))) = l + 1020676
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[349]))) = l + 1020624
	dq = m.G5
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dq
	bp = 1
	bq = m.Env.PyTuple_FromArray(m, d+48, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[350]))) = bq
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
	dr = Fn11318(m)
	a = m.M
	if dr < 0 {
		goto c
	}
	ds = Fn11319(m)
	a = m.M
	if ds < 0 {
		goto c
	}
	dt = Fn11320(m)
	a = m.M
	if dt < 0 {
		goto c
	}
	du = Fn11321(m)
	a = m.M
	if du < 0 {
		goto c
	}
	dv = Fn11322(m)
	a = m.M
	if dv < 0 {
		goto c
	}
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[351])))
	ar = 0
	y = Fn11323(m, dx, ar, ar)
	a = m.M
	if y == ar {
		goto c
	}
	br = 0
	bs = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[326])))
	dz = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[351])))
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
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[352])))
	z = Fn11323(m, dC, W, W)
	a = m.M
	if z == 0 {
		b = 1
		c = 2
		goto a
	}
	bv = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[326])))
	dE = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[352])))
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
	dG = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dG
	bz = 1
	dH = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[354])))
	t = Fn11323(m, dH, d+48, bz)
	a = m.M
	if t == 0 {
		b = bz
		c = 3
		goto a
	}
	bA = 3
	dI = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[353])))
	A = Fn11324(m, t, bB)
	a = m.M
	if A == 0 {
		g = t
		e = bA
		f = W
		goto b
	}
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[326])))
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
	dM = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dM
	j = 1
	dN = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[356])))
	u = Fn11323(m, dN, d+48, j)
	a = m.M
	if u == 0 {
		b = j
		c = 4
		goto a
	}
	bH = 4
	dO = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[355])))
	B = Fn11324(m, u, bI)
	a = m.M
	if B == 0 {
		g = u
		e = bH
		f = 0
		goto b
	}
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[326])))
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
	dS = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[357])))
	dT = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[358])))
	dU = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[326])))
	dV = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[359])))
	o = Fn11325(m, G+885360, dS, 0, dT, dU, dV)
	a = m.M
	if o == 0 {
		b = j
		c = 8
		goto a
	}
	dW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, o)
	a = m.M
	dX = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(o)+64)) = as
	bN = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bN {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bN + 1
ae:
	bO = 0
	bP = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[326])))
	dZ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[357])))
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
	d1 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[360])))
	d2 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[358])))
	d3 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[326])))
	d4 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[361])))
	v = Fn11325(m, H+885376, d1, bS, d2, d3, d4)
	a = m.M
	if v == 0 {
		b = j
		c = 91
		goto a
	}
	d5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	bT = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[326])))
	d7 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[360])))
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
	d9 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[362])))
	ea = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[358])))
	eb = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[326])))
	ec = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[363])))
	w = Fn11325(m, I+885392, d9, bW, ea, eb, ec)
	a = m.M
	if w == 0 {
		b = j
		c = 110
		goto a
	}
	ed = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	bX = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[326])))
	ef = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[362])))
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
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[355])))
	J = Fn11326(m, ei)
	a = m.M
	if J == 0 {
		b = j
		c = b0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ek
	C = Fn11327(m, J, d+52, -2147483647)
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
	el = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[326])))
	em = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[364])))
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
	eo = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[365])))
	ep = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[366])))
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
	er = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[367])))
	es = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[368])))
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
	eu = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[369])))
	ev = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[358])))
	ew = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[326])))
	ex = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[370])))
	p = Fn11325(m, K+885408, eu, au, ev, ew, ex)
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
	ez = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[326])))
	eA = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[369])))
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
	eC = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[371])))
	eD = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[372])))
	eE = m.Env.PyDict_SetItem(m, h, eC, eD)
	a = m.M
	if eE < 0 {
		q = N
		r = h
		goto f
	}
	cf = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[373])))
	eG = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[374])))
	eH = m.Env.PyDict_SetItem(m, h, eF, eG)
	a = m.M
	if eH < 0 {
		q = N
		r = h
		goto f
	}
	cg = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[375])))
	eJ = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[376])))
	eK = m.Env.PyDict_SetItem(m, h, eI, eJ)
	a = m.M
	if eK < 0 {
		q = N
		r = h
		goto f
	}
	ch = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[377])))
	eM = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[378])))
	eN = m.Env.PyDict_SetItem(m, h, eL, eM)
	a = m.M
	if eN < 0 {
		q = N
		r = h
		goto f
	}
	ci = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[326])))
	eP = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[379])))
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
	m.Env.PyErr_SetString(m, e1, eZ+21647)
	a = m.M
	goto d
H:
	cC = 0
	goto I
}
func Fn11712(m *base.Module, l0 int32) int32 {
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
	aM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[380])))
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
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[380]))) = l0
	T = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[381]))) = T
	ai = 0
	if T != 0 {
		goto O
	}
	c = ai
	b = 1
a:
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[380])))
	if eA == 0 {
		goto P
	}
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[381])))
	if c^1|base.B2i32(eC == 0) != 0 {
		goto c
	}
	eD = m.G1
	O = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[382])))
	if P == 0 {
		goto g
	}
	eE = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[383])))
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
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[381])))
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
	ah = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[380])))
	if ah == 0 {
		goto d
	}
	e3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[380]))) = 0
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
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[380])))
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
	m.Env.PyErr_SetString(m, cO, cM+104369)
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
	aR = m.Env.PyImport_AddModuleRef(m, aQ+20925)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[384]))) = aR
	if aR == 0 {
		c = ai
		b = 1
		goto a
	}
	aS = m.G1
	aT = m.Env.PyImport_AddModuleRef(m, aS+68205)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[385]))) = aT
	if aT == 0 {
		c = ai
		b = 1
		goto a
	}
	aU = 0
	aj = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[380])))
	cQ = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[384])))
	cR = m.Env.PyObject_SetAttrString(m, cP, aj+87812, cQ)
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
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = al + 58475
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = al + 57452
	aW = e + 32
	cT = m.Env.PyOS_snprintf(m, aW, int32(200), al+78831, e)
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
	*(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[386]))) = aZ
	if aZ == 0 {
		c = aY
		b = 1
		goto a
	}
	a0 = 0
	a1 = m.G1
	a2 = m.Env.PyBytes_FromStringAndSize(m, a1+106664, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[387]))) = a2
	if a2 == 0 {
		c = a0
		b = 1
		goto a
	}
	an = 0
	a3 = m.G1
	a4 = m.Env.PyUnicode_FromStringAndSize(m, a3+106664, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[388]))) = a4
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
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(a5+640928+U))))
	a6 = cW & 31
	a7 = 0
	V = m.Env.PyUnicode_DecodeUTF8(m, a5+641008+ap, a6, a7)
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
	*(*int32)(unsafe.Add(a, uint32(cY+1022596+U+24))) = W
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
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[389])))
	c1 = m.Env.PyObject_Hash(m, c0)
	a = m.M
	if c1 == -1 {
		c = g
		b = f
		goto a
	}
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[390])))
	c4 = m.Env.PyObject_Hash(m, c3)
	a = m.M
	if c4 == -1 {
		c = g
		b = f
		goto a
	}
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[391])))
	c7 = m.Env.PyObject_Hash(m, c6)
	a = m.M
	if c7 == -1 {
		c = g
		b = f
		goto a
	}
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[392])))
	da = m.Env.PyObject_Hash(m, c9)
	a = m.M
	if da == -1 {
		c = g
		b = f
		goto a
	}
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[393])))
	dd = m.Env.PyObject_Hash(m, dc)
	a = m.M
	if dd == -1 {
		c = g
		b = f
		goto a
	}
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[394])))
	dg = m.Env.PyObject_Hash(m, df)
	a = m.M
	if dg == -1 {
		c = g
		b = f
		goto a
	}
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[395])))
	dj = m.Env.PyObject_Hash(m, di)
	a = m.M
	if dj == -1 {
		c = g
		b = f
		goto a
	}
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[396])))
	dm = m.Env.PyObject_Hash(m, dl)
	a = m.M
	if dm == -1 {
		c = g
		b = f
		goto a
	}
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[397])))
	dp = m.Env.PyObject_Hash(m, do)
	a = m.M
	if dp == -1 {
		c = g
		b = f
		goto a
	}
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[398])))
	ds = m.Env.PyObject_Hash(m, dr)
	a = m.M
	if ds == -1 {
		c = g
		b = f
		goto a
	}
	dt = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[399])))
	dv = m.Env.PyObject_Hash(m, du)
	a = m.M
	if dv == -1 {
		c = g
		b = f
		goto a
	}
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[400])))
	dy = m.Env.PyObject_Hash(m, dx)
	a = m.M
	if dy == -1 {
		c = g
		b = f
		goto a
	}
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[401])))
	dB = m.Env.PyObject_Hash(m, dA)
	a = m.M
	if dB == -1 {
		c = g
		b = f
		goto a
	}
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[402])))
	dE = m.Env.PyObject_Hash(m, dD)
	a = m.M
	if dE == -1 {
		c = g
		b = f
		goto a
	}
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[403])))
	dH = m.Env.PyObject_Hash(m, dG)
	a = m.M
	if dH == -1 {
		c = g
		b = f
		goto a
	}
	dI = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[404])))
	dK = m.Env.PyObject_Hash(m, dJ)
	a = m.M
	if dK == -1 {
		c = g
		b = f
		goto a
	}
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[405])))
	dN = m.Env.PyObject_Hash(m, dM)
	a = m.M
	if dN == -1 {
		c = g
		b = f
		goto a
	}
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[406])))
	if dP == 0 {
		goto ac
	}
	ar = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[380])))
	dR = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[395])))
	dS = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[393])))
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
	dV = m.Env.PyDict_GetItemString(m, as, dU+58475)
	a = m.M
	if dV != 0 {
		goto ad
	}
	a9 = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[380])))
	dX = m.Env.PyDict_SetItemString(m, as, a9+58475, dW)
	a = m.M
	if dX < 0 {
		goto e
	}
ad:
	C = 0
	dY = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[401])))
	D = Fn11713(m, dZ, C, C, C, C)
	a = m.M
	if D == C {
		goto e
	}
	ba = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[381])))
	d1 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[401])))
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
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[405])))
	F = Fn11713(m, d4, E, E, E, E)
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
	d5 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[381])))
	d6 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[405])))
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
	d8 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = d8
	j = 1
	d9 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[398])))
	ea = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[391])))
	t = Fn11713(m, d9, e+32, j, ea, j)
	a = m.M
	if t == 0 {
		c = j
		b = 4
		goto a
	}
	bg = 4
	eb = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[392])))
	G = Fn11714(m, t, bh)
	a = m.M
	if G == 0 {
		p = bg
		w = t
		q = E
		goto f
	}
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[381])))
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
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[401])))
	n = Fn11715(m, eg)
	a = m.M
	if n == 0 {
		c = j
		b = u
		goto a
	}
	eh = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[403])))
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
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[405])))
	o = Fn11715(m, em)
	a = m.M
	if o == 0 {
		goto y
	}
	en = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[399])))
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
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[392])))
	L = Fn11715(m, es)
	a = m.M
	if L == 0 {
		N = v
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = v
	H = Fn11716(m, k, e+36)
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
	et = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[381])))
	eu = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[402])))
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
	ew = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[381])))
	ex = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[397])))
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
	aA = m.Env.PyCode_NewEmpty(m, b2+2740, b2+58470, b)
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
	m.Env.PyErr_SetString(m, eJ, eH+58470)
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
	y = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[382])))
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
	*(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[382]))) = ad
	*(*int64)(unsafe.Add(a, uint32(ci)+uint32(_consts[383]))) = 274877906945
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
	cb = m.Env.PyCode_NewEmpty(m, ca+2740, ca+58470, b)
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
	r = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[383])))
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
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[407])))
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
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[407]))) = cq
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[382]))) = aH
	eV = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[383])))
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
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[383])))
	cy = eX
au:
	eY = m.G1
	*(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[383]))) = cy + 1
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
func Fn12515(m *base.Module, l0 int32) int32 {
	a := m.M
	var cN, b, cO, aQ, cP, cQ, cR, aR, aS, O, P, aT, aU, aV, aW, aX int32
	var aY, ah, cS, cT, cU, cV, ai, aZ, aj, a0, cW, a1, ak, cX, al, cY int32
	var a2, am, a3, a4, an, a5, a6, H, a7, cZ, a8, c0, Q, ao, a9, c1 int32
	var ba, bb, bc, bd, c2, be, ap, c3, c4, c5, bf, c6, c7, aq, c8, c9 int32
	var da, db, h, ar, dc, dd, bg, de, df, R, as, at, au, av, u, S int32
	var bh, bi, bj, bk, bl, dg, dh, di, bm, bn, d, dj, dk, dl, dm, dn int32
	var do, dp, dq, dr, ds, dt, C, bo, du, dv, dw, bp, bq, T, dx, dy int32
	var dz, D, br, dA, dB, dC, bs, bt, dD, dE, i, dF, dG, bu, bv, bw int32
	var dH, aw, U, bx, n, dI, by, dJ, bz, dK, dL, v, bA, bB, bC, dM int32
	var dN, dO, bD, bE, dP, dQ, j, dR, dS, bF, bG, bH, dT, ax, V, bI int32
	var o, dU, bJ, dV, bK, dW, dX, w, bL, bM, bN, dY, dZ, d0, bO, bP int32
	var E, bQ, d1, d2, d3, bR, bS, W, X, bT, bU, p, q, bV, bW, bX int32
	var k, f, c, d4, d5, d6, d7, d8, I, J, d9, Y, bY, ea, Z, ay int32
	var K, az, aA, aB, eb, ec, ed, ee, ef, bZ, b0, aC, b1, eg, aa, b2 int32
	var r, aD, x, b3, l, b4, b5, aE, b6, b7, b8, b9, ca, cb, eh, ei int32
	var cc, cd, ce, F, e, G, ab, cf, cg, ch, ci, cj, ck, ej, y, ac int32
	var cl, cm, ek, s, cn, el, ad, aF, L, aG, aH, aI, em, co, cp, N int32
	var aJ, en, aK, cq, cr, cs, z, eo, ep, ct, aL, aM, eq, t, ae, aN int32
	var af, cu, cv, aO, A, cw, cx, cy, cz, cA, er, es, cB, et, cC, cD int32
	var g, eu, ev, cE, B, ew, cF, cG, cH, cI, cJ, ex, ag, ey, cK, cL int32
	var ez, eA, cM, aP int32
	var eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ int64
	var eR, eS int64
	_, _, _ = cW, ei, ew
	cN = m.G0
	b = cN - 240
	m.G0 = b
	cO = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[408])))
	if aQ == 0 {
		goto F
	}
	if aQ != l0 {
		goto G
	}
	aP = 0
p:
	m.G0 = b + 240
	return aP
F:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aR {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aR + 1
H:
	aS = m.G1
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[408]))) = l0
	O = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[409]))) = O
	P = 0
	if O == P {
		k = P
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aT {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aT + 1
I:
	aU = m.G1
	aV = m.Env.PyImport_AddModuleRef(m, aU+20925)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[410]))) = aV
	if aV == 0 {
		k = P
		goto b
	}
	aW = m.G1
	aX = m.Env.PyImport_AddModuleRef(m, aW+68205)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[411]))) = aX
	if aX == 0 {
		k = P
		goto b
	}
	aY = 0
	ah = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[408])))
	cT = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[410])))
	cU = m.Env.PyObject_SetAttrString(m, cS, ah+87812, cT)
	a = m.M
	if cU < aY {
		k = aY
		goto b
	}
	cV = m.G7
	ai = *(*int32)(unsafe.Add(a, uint32(cV)))
	if ai&-65536 == 51314688 {
		goto J
	}
	aZ = 16
	*(*int32)(unsafe.Add(a, uint32(b+aZ))) = int32(uint32(ai) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+20))) = int32(uint32(ai)>>(uint(aZ)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b))) = 64424509443
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aj + 73923
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj + 57452
	a0 = b + 32
	cW = m.Env.PyOS_snprintf(m, a0, int32(200), aj+78831, b)
	a = m.M
	a1 = 1
	ak = 0
	cX = m.Env.PyErr_WarnEx(m, ak, a0, a1)
	a = m.M
	if cX < ak {
		f = ak
		c = a1
		goto a
	}
J:
	al = 0
	cY = m.G1
	a2 = m.Env.PyTuple_New(m, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[412]))) = a2
	if a2 == al {
		k = al
		goto b
	}
	am = 0
	a3 = m.G1
	a4 = m.Env.PyBytes_FromStringAndSize(m, a3+106664, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[413]))) = a4
	if a4 == am {
		k = am
		goto b
	}
	an = 0
	a5 = m.G1
	a6 = m.Env.PyUnicode_FromStringAndSize(m, a5+106664, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[414]))) = a6
	if a6 == an {
		f = an
		c = 1
		goto a
	}
	H = 0
	a7 = 1
	cZ = m.G1
	a8 = m.Env.PyUnicode_DecodeUTF8(m, cZ+703552, a7, H)
	a = m.M
	if a8 == H {
		k = H
		goto b
	}
	c0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[415]))) = a8
	Q = 28
	ao = a7
K:
	a9 = m.G1
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(a9+703328+Q+-24))))
	ba = c1 & 31
	bb = 0
	bc = m.Env.PyUnicode_DecodeUTF8(m, a9+703552+ao, ba, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bc
	if bc == bb {
		k = H
		goto b
	}
	m.Env.PyUnicode_InternInPlace(m, b+32)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bd == 0 {
		k = H
		goto b
	}
	c2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c2+1029444+Q))) = bd
	be = Q + 4
	if be != 240 {
		Q = be
		ao = ao + ba
		goto K
	}
	ap = 24
L:
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3+1029444+ap)))
	c5 = m.Env.PyObject_Hash(m, c4)
	a = m.M
	if c5 == -1 {
		goto M
	}
	bf = ap + 4
	if bf == 240 {
		goto N
	}
	ap = bf
	goto L
G:
	cP = m.G1
	cQ = m.G6
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	m.Env.PyErr_SetString(m, cR, cP+104932)
	a = m.M
	aP = -1
	goto p
d:
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[408])))
	if eA != 0 {
		goto O
	}
	cM = -1
P:
	aP = cM
	goto p
a:
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[408])))
	if d5 == 0 {
		goto Q
	}
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[409])))
	if f^1|base.B2i32(d7 == 0) != 0 {
		goto e
	}
	d8 = m.G1
	I = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[416])))
	if J == 0 {
		goto g
	}
	d9 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[417])))
	if Y < 1 {
		goto q
	}
	bY = Y + -1
	ea = *(*int32)(unsafe.Add(a, uint32(J+bY<<3)+4))
	if ea < c {
		goto g
	}
	if Y == 1 {
		goto q
	}
	Z = 0
	ay = bY
R:
	K = int32(uint32(ay-Z)>>1) + Z
	az = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+4))
	if c < az {
		aA = Z
		aB = K
		goto S
	}
	if c <= az {
		aC = K
		goto T
	}
	aA = K + 1
	aB = ay
S:
	if aA < aB {
		Z = aA
		ay = aB
		goto R
	}
	bZ = K
	b0 = az
U:
	aC = bZ + base.B2i32(b0 < c)
T:
	if Y <= aC {
		goto g
	}
	b1 = J + aC<<3
	eg = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	if eg != c {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b2 {
		g = aa
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = b2 + 1
	g = aa
c:
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[409])))
	cE = 0
	B = m.Env.PyFrame_New(m, I, g, ev, cE)
	a = m.M
	if B == cE {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = c
	ew = m.Env.PyTraceBack_Here(m, B)
	a = m.M
V:
	cF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cF {
		goto r
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cG
	if cG != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if B == 0 {
		goto e
	}
	cH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cH {
		goto e
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cI
	if cI != 0 {
		goto e
	}
	cJ = B
W:
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
e:
	ex = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[408])))
	if ag == 0 {
		goto d
	}
	ey = m.G1
	*(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[408]))) = 0
	cK = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cK {
		goto d
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cL
	if cL != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto d
b:
	f = k
	c = 1
	goto a
N:
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[418])))
	if c7 == 0 {
		goto X
	}
	aq = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[408])))
	c9 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[419])))
	da = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[420])))
	db = m.Env.PyObject_SetAttr(m, c8, c9, da)
	a = m.M
	if db < 0 {
		goto h
	}
X:
	h = 1
	ar = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ar == 0 {
		k = h
		goto b
	}
	dc = m.G1
	dd = m.Env.PyDict_GetItemString(m, ar, dc+73923)
	a = m.M
	if dd != 0 {
		goto Y
	}
	bg = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[408])))
	df = m.Env.PyDict_SetItemString(m, ar, bg+73923, de)
	a = m.M
	if df < 0 {
		goto h
	}
Y:
	R = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[421])))
	at = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[422])))
	au = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[423])))
	av = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[424])))
	u = m.Env.PyList_New(m, int32(4))
	a = m.M
	if u != 0 {
		goto Z
	}
	f = h
	c = 16
	goto a
M:
	k = 0
	goto b
h:
	bX = 1
	f = bX
	c = bX
	goto a
Z:
	S = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(S))) = av
	bh = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bh {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bh + 1
aa:
	bi = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bi {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bi + 1
ab:
	bj = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bj {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bj + 1
ac:
	bk = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bk {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bk + 1
ad:
	bl = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[409])))
	dh = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[425])))
	di = m.Env.PyDict_SetItem(m, dg, dh, u)
	a = m.M
	if 0 <= di {
		goto ae
	}
	p = 16
	q = u
f:
	bV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bV {
		f = h
		c = p
		goto a
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bW
	if bW != 0 {
		f = h
		c = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	f = h
	c = p
	goto a
ae:
	bm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bm {
		goto s
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bn
	if bn != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	d = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dj
	eB = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[427])))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[428])))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = eE
	dk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dk
	eF = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[433])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eG
	dl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[434])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dm
	eH = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[436])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[437])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[438])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[439])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eK
	dn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[440])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[441])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[442])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dr
	eL = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[445])))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = eL
	ds = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[446])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[447])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dt
	eM = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[448])))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = eM
	C = Fn12516(m, b+32, 35)
	a = m.M
	if C == 0 {
		f = h
		c = 18
		goto a
	}
	bo = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[409])))
	dv = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[422])))
	dw = m.Env.PyDict_SetItem(m, du, dv, C)
	a = m.M
	if !(0 <= dw) {
		p = 18
		q = C
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bp {
		goto t
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bq
	if bq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
t:
	T = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[449])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dy
	eN = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[451])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eN
	dz = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[452])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dz
	D = Fn12516(m, b+32, 5)
	a = m.M
	if D == 0 {
		f = h
		c = 56
		goto a
	}
	br = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[409])))
	dB = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[421])))
	dC = m.Env.PyDict_SetItem(m, dA, dB, D)
	a = m.M
	if !(0 <= dC) {
		p = 56
		q = D
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bs {
		goto u
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bt
	if bt != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
u:
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[422])))
	i = Fn12517(m, dE)
	a = m.M
	if i == 0 {
		f = h
		c = 64
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dG = m.G45
	if dF != dG {
		goto af
	}
	bu = *(*int32)(unsafe.Add(a, uint32(i)))
	if bu <= 1073741823 {
		goto ag
	}
	n = i
i:
	dI = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[453])))
	dJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(dJ)+72))
	if bz == 0 {
		goto ah
	}
	dK = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, n, by)
	a = m.M
	v = dK
ai:
	if v != 0 {
		goto aj
	}
	W = 64
	X = n
ak:
	bT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bT {
		f = h
		c = W
		goto a
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bU
	if bU != 0 {
		f = h
		c = W
		goto a
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	f = h
	c = W
	goto a
v:
	if 1073741823 < aw {
		n = U
		goto i
	}
	bx = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bx
	if bx != 0 {
		n = U
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	n = U
	goto i
af:
	bw = m.Env.PyFrozenSet_New(m, i)
	a = m.M
	if bw != 0 {
		goto al
	}
	p = 64
	q = i
	goto f
ag:
	bv = bu + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bv
	aw = bv
	U = i
	goto v
al:
	dH = *(*int32)(unsafe.Add(a, uint32(i)))
	aw = dH
	U = bw
	goto v
ah:
	dL = m.Env.PyObject_GetAttr(m, n, by)
	a = m.M
	v = dL
	goto ai
aj:
	bA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bA {
		goto w
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bB
	if bB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	bC = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[409])))
	dN = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[424])))
	dO = m.Env.PyDict_SetItem(m, dM, dN, v)
	a = m.M
	if !(0 <= dO) {
		p = 64
		q = v
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bD {
		goto x
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bE
	if bE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
x:
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[421])))
	j = Fn12517(m, dQ)
	a = m.M
	if j == 0 {
		f = h
		c = 65
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dS = m.G45
	if dR != dS {
		goto am
	}
	bF = *(*int32)(unsafe.Add(a, uint32(j)))
	if bF <= 1073741823 {
		goto an
	}
	o = j
j:
	dU = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[453])))
	dV = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if bK == 0 {
		goto ao
	}
	dW = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, o, bJ)
	a = m.M
	w = dW
ap:
	if w != 0 {
		goto aq
	}
	W = 65
	X = o
	goto ak
y:
	if 1073741823 < ax {
		o = V
		goto j
	}
	bI = ax + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bI
	if bI != 0 {
		o = V
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	o = V
	goto j
am:
	bH = m.Env.PyFrozenSet_New(m, j)
	a = m.M
	if bH != 0 {
		goto ar
	}
	p = 65
	q = j
	goto f
an:
	bG = bF + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = bG
	ax = bG
	V = j
	goto y
ar:
	dT = *(*int32)(unsafe.Add(a, uint32(j)))
	ax = dT
	V = bH
	goto y
ao:
	dX = m.Env.PyObject_GetAttr(m, o, bJ)
	a = m.M
	w = dX
	goto ap
aq:
	bL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bL {
		goto z
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bM
	if bM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	bN = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[409])))
	dZ = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[423])))
	d0 = m.Env.PyDict_SetItem(m, dY, dZ, w)
	a = m.M
	if !(0 <= d0) {
		p = 65
		q = w
		goto f
	}
	bO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bO {
		goto A
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bP
	if bP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
A:
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		goto h
	}
	bQ = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[409])))
	d2 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[454])))
	d3 = m.Env.PyDict_SetItem(m, d1, d2, E)
	a = m.M
	if !(0 <= d3) {
		p = 1
		q = E
		goto f
	}
	bR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bR {
		goto d
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bS
	if bS != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto d
g:
	r = *(*int32)(unsafe.Add(a, uint32(I)+88))
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(I)+88)) = aD
	if r == aD {
		goto as
	}
	x = *(*int32)(unsafe.Add(a, uint32(r)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b3 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = b3 + 1
at:
	l = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if l == 0 {
		goto B
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b4 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = b4 + 1
B:
	b5 = m.G1
	aE = m.Env.PyCode_NewEmpty(m, b5+2910, b5+73918, c)
	a = m.M
	if aE != 0 {
		goto au
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b6 {
		goto C
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b7
	if b7 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
C:
	b8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b8 {
		goto D
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b9
	if b9 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
D:
	if l == 0 {
		goto e
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ca {
		goto e
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cb
	if cb == 0 {
		cJ = l
		goto W
	}
	goto e
q:
	ef = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bZ = 0
	b0 = ef
	goto U
Q:
	eb = m.Env.PyErr_Occurred(m)
	a = m.M
	if eb != 0 {
		goto d
	}
	ec = m.G1
	ed = m.G3
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	m.Env.PyErr_SetString(m, ee, ec+73918)
	a = m.M
	goto d
k:
	ab = *(*int32)(unsafe.Add(a, uint32(I)+88))
	*(*int32)(unsafe.Add(a, uint32(I)+88)) = r
	if ab == 0 {
		goto l
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cf {
		goto l
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cg
	if cg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
l:
	if G == 0 {
		goto m
	}
	ch = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ch {
		goto m
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ci
	if ci != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	if F == 0 {
		goto n
	}
	cj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cj {
		goto n
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ck
	if ck != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	ej = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[416])))
	if y != 0 {
		goto av
	}
	ac = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if ac == 0 {
		g = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ac))) = e
	cl = m.G1
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[416]))) = ac
	*(*int64)(unsafe.Add(a, uint32(cl)+uint32(_consts[417]))) = 274877906945
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cm {
		g = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cm + 1
	g = e
	goto c
as:
	cc = 0
	cd = m.G1
	ce = m.Env.PyCode_NewEmpty(m, cd+2910, cd+73918, c)
	a = m.M
	if ce == cc {
		goto e
	}
	F = cc
	e = ce
	G = aD
	goto k
au:
	eh = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if eh == l {
		F = l
		e = aE
		G = x
		goto k
	}
	ei = m.Env.PyException_SetTraceback(m, r, l)
	a = m.M
	F = l
	e = aE
	G = x
	goto k
av:
	ek = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[417])))
	if s < 1 {
		goto E
	}
	cn = s + -1
	el = *(*int32)(unsafe.Add(a, uint32(y+cn<<3)+4))
	if el < c {
		z = s
		goto o
	}
	if s == 1 {
		goto E
	}
	ad = 0
	aF = cn
aw:
	L = int32(uint32(aF-ad)>>1) + ad
	aG = *(*int32)(unsafe.Add(a, uint32(y+L<<3)+4))
	if c < aG {
		aH = ad
		aI = L
		goto ax
	}
	if c <= aG {
		N = L
		goto ay
	}
	aH = L + 1
	aI = aF
ax:
	if aH < aI {
		ad = aH
		aF = aI
		goto aw
	}
	co = L
	cp = aG
az:
	N = co + base.B2i32(cp < c)
ay:
	if s <= N {
		z = N
		goto o
	}
	aJ = y + N<<3
	en = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if en != c {
		z = N
		goto o
	}
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e
	cq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cq {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cq + 1
aA:
	cr = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cr {
		g = e
		goto c
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = cs
	if cs != 0 {
		g = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	g = e
	goto c
o:
	eo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[455])))
	if s != ep {
		t = s
		ae = y
		goto aB
	}
	ct = s + 64
	aL = m.Env.PyMem_Realloc(m, y, ct<<3)
	a = m.M
	if aL == 0 {
		g = e
		goto c
	}
	aM = m.G1
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[455]))) = ct
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[416]))) = aL
	eq = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[417])))
	t = eq
	ae = aL
aB:
	if t <= z {
		cB = t
		goto aC
	}
	aN = (t - z) & 3
	if aN == 0 {
		aO = t
		goto aD
	}
	af = t<<3 + ae + -8
	cu = aN
aE:
	eO = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(af+8))) = eO
	cv = cu + -1
	if cv != 0 {
		af = af + -8
		cu = cv
		goto aE
	}
	aO = t - aN
aD:
	if 4294967292 < uint32(z-t) {
		goto aF
	}
	A = aO<<3 + ae + -32
	cw = aO
aG:
	cx = A + 24
	eP = *(*int64)(unsafe.Add(a, uint32(cx)))
	*(*int64)(unsafe.Add(a, uint32(A+32))) = eP
	cy = A + 16
	eQ = *(*int64)(unsafe.Add(a, uint32(cy)))
	cz = A + 8
	eR = *(*int64)(unsafe.Add(a, uint32(cz)))
	*(*int64)(unsafe.Add(a, uint32(cy))) = eR
	*(*int64)(unsafe.Add(a, uint32(cx))) = eQ
	eS = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(cz))) = eS
	cA = cw + -4
	if z < cA {
		A = A + -32
		cw = cA
		goto aG
	}
aF:
	er = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[417])))
	cB = es
aC:
	et = m.G1
	*(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[417]))) = cB + 1
	cC = ae + z<<3
	*(*int32)(unsafe.Add(a, uint32(cC))) = e
	*(*int32)(unsafe.Add(a, uint32(cC)+4)) = c
	cD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cD {
		g = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cD + 1
	g = e
	goto c
E:
	em = *(*int32)(unsafe.Add(a, uint32(y)+4))
	co = 0
	cp = em
	goto az
O:
	cM = 0
	goto P
}
