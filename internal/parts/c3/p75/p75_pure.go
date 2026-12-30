//go:build !arm64 && !amd64

package p75

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p74"
	"unsafe"
)

func Fn540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, ex, b, l, ey, aX, aY, by, ez, eA, v, aw, eB, eC, eD, ax int32
	var bz, e, w, bA, eE, aZ, eF, Z, bB, ay, eG, eH, eI, bC, bD, bE int32
	var eJ, eK, eL, bF, i, eM, bG, eN, bH, eO, eP, az, eQ, eR, aA, a0 int32
	var bI, bJ, bK, bL, aa, bM, bN, bO, bP, eS, aB, bQ, bR, a1, bS, bT int32
	var bU, bV, c, a2, bW, eT, eU, bX, bY, a3, bZ, eV, a4, aC, b0, eW int32
	var b1, aD, b2, b3, ab, eX, eY, eZ, e0, a5, b4, b5, b6, e1, e2, e3 int32
	var aE, b7, ac, b8, ad, b9, a6, a7, a8, ca, cb, cc, f, cd, ce, cf int32
	var cg, e4, e5, aF, ae, af, e6, ag, e7, e8, e9, ch, ci, d, g, h int32
	var cj, fa, fb, fc, fd, ck, cl, cm, ah, cn, aG, fe, a9, x, ff, co int32
	var ba, cp, bb, cq, fg, L, n, o, cr, cs, fh, bc, fi, ai, ct, cu int32
	var fj, fk, fl, bd, q, fm, fn, N, O, cv, cw, be, bf, cx, cy, r int32
	var y, aH, aI, fo, fp, cz, aj, cA, cB, cC, cD, cE, cF, cG, cH, cI int32
	var cJ, cK, cL, cM, cN, cO, cP, fq, bg, fr, ak, cQ, aJ, cR, cS, cT int32
	var aK, cU, cV, bh, cW, fs, aL, z, s, ft, cX, fu, fv, fw, fx, fy int32
	var bi, cY, cZ, bj, fz, c0, bk, c1, fA, fB, bl, c2, P, c3, bm, fC int32
	var fD, fE, fF, al, c4, c5, c6, am, c7, p, c8, fG, c9, da, db, bn int32
	var dc, an, dd, bo, de, fH, fI, fJ, df, bp, dg, dh, di, dj, dk, dl int32
	var ao, ap, dm, dn, do, dp, aM, dq, dr, ds, dt, du, dv, Q, aN, aO int32
	var fK, fL, aP, dw, dx, dy, dz, dA, dB, bq, aq, dC, aQ, dD, dE, dF int32
	var dG, dH, dI, dJ, t, fM, fN, R, S, dK, dL, br, bs, dM, dN, u int32
	var A, aR, aS, fO, fP, dO, ar, dP, dQ, dR, dS, dT, dU, dV, dW, dX int32
	var bt, fQ, fR, as, dY, dZ, d0, d1, d2, d3, d4, bu, bv, d5, d6, d7 int32
	var fS, fT, fU, fV, fW, bw, d8, T, U, V, bx, B, C, D, E, F int32
	var G, aT, d9, ea, j, k, H, I, J, K, aU, eb, ec, ed, ee, aV int32
	var ef, eg, eh, ei, ej, at, W, X, Y, ek, el, em, en, eo, ep, aW int32
	var eq, er, es, et, eu, ev, ew, au int32
	var fX int64
	_, _, _, _, _, _ = eD, eI, e0, e3, fL, fW
	av = 0
	ex = m.G0
	b = ex - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = av
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == av {
		au = av
		goto e
	}
	ey = m.G1
	fX = *(*int64)(unsafe.Add(a, uint32(ey)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fX
	if l3 == 0 {
		goto T
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aX < 0 {
		goto b
	}
	if aX == 0 {
		goto T
	}
	switch l2 {
	case 0:
		goto U
	case 1:
		goto at
	default:
	}
au:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ay + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ay + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ay + 102944
	eG = m.G15
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.Env.PyErr_Format(m, eH, ay+102398, b+48)
	a = m.M
b:
	eu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eu {
		goto V
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ev
	if ev != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
V:
	ew = m.G1
	Fn359(m, ew+75991, 355, ew+2146)
	a = m.M
	au = av
e:
	m.G0 = b + 160
	return au
i:
	if Y == 0 {
		goto j
	}
	ek = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ek {
		goto j
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = el
	if el != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
j:
	if X == 0 {
		goto k
	}
	em = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < em {
		goto k
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = en
	if en != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
k:
	if W == 0 {
		goto l
	}
	eo = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eo {
		goto l
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ep
	if ep != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
l:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aW == 0 {
		goto m
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eq {
		goto m
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = er
	if er != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
m:
	es = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < es {
		au = at
		goto e
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = et
	if et != 0 {
		au = at
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	au = at
	goto e
a:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aU == 0 {
		goto n
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eb {
		goto n
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ec
	if ec != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
n:
	if k == 0 {
		goto o
	}
	ed = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ed {
		goto o
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ee
	if ee != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aV == 0 {
		goto p
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ef {
		goto p
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eg
	if eg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
p:
	if j == 0 {
		goto q
	}
	eh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eh {
		goto q
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ei
	if ei != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	ej = m.G1
	Fn359(m, ej+75991, K, ej+2146)
	a = m.M
	at = 0
	W = H
	X = I
	Y = J
	goto i
f:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aT == 0 {
		j = B
		k = C
		H = D
		I = E
		J = F
		K = G
		goto a
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < d9 {
		j = B
		k = C
		H = D
		I = E
		J = F
		K = G
		goto a
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ea
	if ea != 0 {
		j = B
		k = C
		H = D
		I = E
		J = F
		K = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	j = B
	k = C
	H = D
	I = E
	J = F
	K = G
	goto a
c:
	bx = 0
	B = T
	C = U
	D = bx
	E = bx
	F = bx
	G = V
	goto f
r:
	d8 = 0
	T = d8
	U = d8
	V = 362
	goto c
s:
	eM = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[1])))
	eN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(eN)+72))
	if bH == 0 {
		goto av
	}
	eO = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, e, bG)
	a = m.M
	az = eO
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = az
	if az != 0 {
		goto ax
	}
	T = 0
	U = i
	V = 362
	goto c
ay:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto az
	}
	eJ = m.G17
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_GivenExceptionMatches(m, bE, eK)
	a = m.M
	if eL == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	bF = Fn362(m, aZ)
	a = m.M
	if bF == 0 {
		goto r
	}
	i = bF
	goto s
aA:
	if v == 0 {
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bC {
		goto b
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bD
	if bD != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
t:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = w
	bA = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[2])))
	aZ = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[3])))
	eF = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, eE, aZ, eF)
	a = m.M
	if Z == w {
		goto ay
	}
	bB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bB {
		i = Z
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bB + 1
	i = Z
	goto s
T:
	if l2 != 1 {
		goto au
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bz {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bz + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax
	e = ax
	goto t
U:
	ez = m.G1
	eA = Fn490(m, l3, l1+l2<<2, b+112, l, b+108, l2, aX, ez+78734, 1)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if eA < 0 {
		goto aA
	}
	if l2 != 0 {
		e = v
		goto t
	}
	if v != 0 {
		e = v
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aw + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aw + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aw + 102944
	eB = m.G15
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, aw+102398, b+80)
	a = m.M
	goto b
at:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < by {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = by + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
	goto U
av:
	eP = m.Env.PyObject_GetAttr(m, e, bG)
	a = m.M
	az = eP
	goto aw
ax:
	eQ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eR = m.G28
	if eQ == eR {
		goto aD
	}
	aa = i
	bM = 0
	bN = b + 116
	bO = -2147483646
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bM
	bP = 0
	eS = Fn345(m, aa, bN, bO, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eS
	aB = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aB == bP {
		goto u
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bQ {
		goto u
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = bR
	if bR != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	bS = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bS {
		goto W
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = bT
	if bT != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	bU = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bU {
		goto X
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bV
	if bV != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
X:
	c = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if c != 0 {
		goto aF
	}
	a2 = 0
	dg = a2
	dh = a2
	di = a2
	dj = 362
aG:
	dk = 0
	j = dk
	k = dk
	H = dg
	I = dh
	J = di
	K = dj
	goto a
aD:
	aA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aA
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bI {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bI + 1
aH:
	bJ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bJ {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bJ + 1
aI:
	bK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bK {
		goto Y
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bL
	if bL != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Y:
	aa = a0
	bM = aA
	bN = b + 112
	bO = 3
	goto aE
v:
	T = bw
	U = ae
	V = cc
	goto c
w:
	d5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d5 {
		goto Z
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d6
	if d6 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Z:
	d7 = 0
	fS = Fn513(m)
	a = m.M
	if fS != 0 {
		bw = d7
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bu
	fT = m.G1
	fU = m.G35
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = m.Env.PyErr_Format(m, fV, fT+44210, b+32)
	a = m.M
	bw = d7
	goto v
aJ:
	dV = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dV {
		goto aa
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dW
	if dW != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e
	dX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dX {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dX + 1
aK:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bt
	fQ = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	as = m.Env.PyObject_VectorcallMethod(m, fR, b+112, int32(-2147483647), bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = as
	dY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dY {
		goto ab
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dZ
	if dZ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	if as != 0 {
		goto aL
	}
	j = 0
	k = bt
	H = d
	I = g
	J = h
	K = 372
	goto a
ac:
	j = 0
	k = dU
	H = d
	I = g
	J = h
	K = 371
	goto a
ad:
	fM = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fN = m.G28
	if fM == fN {
		goto aM
	}
	u = 0
	A = t
	aR = -2147483645
	aS = cn
x:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g
	fO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fP
	dO = 0
	ar = Fn345(m, A, aS, aR, dO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ar
	if u == dO {
		goto y
	}
	dP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dP {
		goto y
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dQ
	if dQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dS {
		goto ae
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dT
	if dT != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	if ar != 0 {
		goto aJ
	}
	dU = dR
	goto ac
d:
	dC = *(*int32)(unsafe.Add(a, uint32(aG)+92))
	aQ = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = L
	if aQ == 0 {
		goto z
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dD {
		goto z
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dE
	if dE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
z:
	if n == 0 {
		goto A
	}
	dF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dF {
		goto A
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dG
	if dG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	dH = 0
	if o == dH {
		goto B
	}
	dI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dI {
		goto B
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dJ
	if dJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	B = dH
	C = 0
	D = d
	E = g
	F = h
	G = aq
	goto f
af:
	Fn531(m, am, b+144, b+140, b+136)
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dn {
		goto ag
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = do
	if do != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ag:
	dp = *(*int32)(unsafe.Add(a, uint32(am)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dm
	if aM == 0 {
		goto C
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dq {
		goto C
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dr
	if dr != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
C:
	if ap == 0 {
		goto D
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ds {
		goto D
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dt
	if dt != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
D:
	if ao == 0 {
		goto E
	}
	du = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < du {
		goto E
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dv
	if dv != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
E:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aO == 0 {
		goto ah
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	if fK == Q {
		goto ah
	}
	fL = m.Env.PyException_SetTraceback(m, aO, Q)
	a = m.M
ah:
	aP = *(*int32)(unsafe.Add(a, uint32(am)+88))
	*(*int32)(unsafe.Add(a, uint32(am)+88)) = aO
	if aP == 0 {
		goto F
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dw {
		goto F
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dx
	if dx != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
F:
	if aN == 0 {
		goto G
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dy {
		goto G
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dz
	if dz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
G:
	if Q == 0 {
		goto H
	}
	dA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dA {
		goto H
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dB
	if dB != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
H:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bq
	aq = 368
	goto d
g:
	dl = 0
	ao = dl
	ap = dl
	dm = c9
	goto af
aF:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eT = m.G29
	if bW == eT {
		goto aN
	}
	eU = m.G12
	if bW != eU {
		goto aO
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bX != 3 {
		ab = bX
		goto ai
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bZ {
		a4 = bY
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bZ + 1
	eV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a4 = eV
aP:
	aC = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < b0 {
		b1 = a4
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = b0 + 1
	eW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b1 = eW
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < b2 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = b2 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aD
	a6 = aD
	a7 = aC
	a8 = a3
aj:
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ca {
		goto ak
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cb
	if cb != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	d = a6
	g = a7
	h = a8
I:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cj
	fa = m.G23
	if d == fa {
		goto al
	}
	fb = m.G24
	if d == fb {
		goto al
	}
	fc = m.G5
	if d != fc {
		goto aS
	}
al:
	fd = m.G23
	cm = base.B2i32(d == fd)
aT:
	if cm == 0 {
		goto aU
	}
	ah = 0
	Fn394(m, d, ah, ah, ah)
	a = m.M
	B = ah
	C = ah
	D = d
	E = g
	F = h
	G = 364
	goto f
aO:
	cc = 362
	f = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if f != 0 {
		goto aV
	}
	cd = 0
	T = cd
	U = cd
	V = cc
	goto c
aW:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < b7 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = b7 + 1
aX:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ac
	b8 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b8 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = b8 + 1
aY:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ad
	b9 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b9 {
		a6 = ad
		a7 = ac
		a8 = aE
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = b9 + 1
	a6 = ad
	a7 = ac
	a8 = aE
	goto aj
ai:
	if ab < 4 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	eX = m.G1
	eY = m.G35
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = m.Env.PyErr_Format(m, eZ, eX+102482, b)
	a = m.M
	goto r
aN:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b3 == 3 {
		goto aW
	}
	ab = b3
	goto ai
aZ:
	a5 = 0
	b4 = 362
	if !(a5 <= ab) {
		T = a5
		U = 0
		V = b4
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab
	b5 = m.G1
	if ab == 1 {
		goto a0
	}
	b6 = 21592
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b5 + b6
	e1 = m.G35
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = m.Env.PyErr_Format(m, e2, b5+44210, b+16)
	a = m.M
	T = a5
	U = 0
	V = b4
	goto c
a0:
	b6 = 102944
	goto a1
aV:
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ce {
		goto am
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cf
	if cf != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
am:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cg
	e4 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(e5)+112))
	ae = m.T0[aF].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if ae == 0 {
		bu = e4 + 21592
		bv = cg
		goto w
	}
	af = m.T0[aF].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = af
	e6 = m.G1
	if af == 0 {
		bu = e6 + 102944
		bv = 1
		goto w
	}
	ag = m.T0[aF].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ag
	e7 = m.G1
	if ag == 0 {
		bu = e7 + 21592
		bv = 2
		goto w
	}
	e8 = m.T0[aF].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	e9 = Fn514(m, e8, 3)
	a = m.M
	if e9 < 0 {
		bw = f
		goto v
	}
	ch = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ch {
		d = ag
		g = af
		h = ae
		goto I
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ci
	if ci != 0 {
		d = ag
		g = af
		h = ae
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = ag
	g = af
	h = ae
	goto I
aS:
	ck = 0
	cl = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ck <= cl {
		cm = cl
		goto aT
	}
	B = ck
	C = 0
	D = d
	E = g
	F = h
	G = 363
	goto f
aU:
	cn = b + 112 | 4
	aG = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(aG)+92))
	a9 = fe
a2:
	x = *(*int32)(unsafe.Add(a, uint32(a9)))
	if x == 0 {
		goto a3
	}
	ff = m.G5
	if x != ff {
		goto a4
	}
a3:
	co = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if co != 0 {
		a9 = co
		goto a2
	}
	ba = 0
	L = ba
	n = ba
	o = ba
a5:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cr
	cs = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[2])))
	bc = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[6])))
	fi = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, fh, bc, fi)
	a = m.M
	if ai == cr {
		goto a6
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ct {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = ct + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ai
	q = ai
a8:
	fm = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fn = m.G28
	if fm == fn {
		goto a9
	}
	r = 0
	y = q
	aH = cn
	aI = -2147483645
J:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h
	fo = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fp
	cz = 0
	aj = Fn345(m, y, aH, aI, cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aj
	if r == cz {
		goto K
	}
	cA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cA {
		goto K
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cB
	if cB != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	cC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cC {
		goto an
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cD
	if cD != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
an:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cE
	if aj == cE {
		goto L
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cF {
		goto ao
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cG
	if cG != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ao:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cH
	if n == cH {
		goto M
	}
	cI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cI {
		goto M
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cJ
	if cJ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	if L == 0 {
		goto N
	}
	cK = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cK {
		goto N
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cL
	if cL != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
N:
	if o == 0 {
		goto O
	}
	cM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cM {
		goto O
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cN
	if cN != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
O:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cO
	cP = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[2])))
	bg = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[6])))
	fr = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, fq, bg, fr)
	a = m.M
	if ak == cO {
		goto ba
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cQ {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cQ + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ak
	t = ak
	goto ad
a4:
	cp = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cp {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cp + 1
bc:
	bb = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cq {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cq + 1
bd:
	fg = m.Env.PyException_GetTraceback(m, x)
	a = m.M
	L = x
	n = bb
	o = fg
	goto a5
ba:
	de = m.Env.PyErr_Occurred(m)
	a = m.M
	if de == 0 {
		goto ap
	}
	fH = m.G17
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = m.Env.PyErr_GivenExceptionMatches(m, de, fI)
	a = m.M
	if fJ != 0 {
		goto be
	}
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = df
	dU = df
	goto ac
L:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aJ == 0 {
		goto P
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cR {
		goto P
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cS
	if cS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
P:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cT
	aK = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aK == cT {
		goto Q
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cU {
		goto Q
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = cV
	if cV != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
Q:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bh
	cW = *(*int32)(unsafe.Add(a, uint32(aG)+88))
	fs = m.G15
	aL = 366
	if cW == bh {
		aq = aL
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	s = *(*int32)(unsafe.Add(a, uint32(fs)))
	if z == s {
		goto R
	}
	ft = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(ft)+84))
	if cX&67108864 == 0 {
		goto bf
	}
	fu = Fn541(m, z, s)
	a = m.M
	bl = fu
aq:
	if bl == 0 {
		aq = aL
		goto d
	}
R:
	c2 = m.G1
	Fn359(m, c2+75991, 366, c2+2146)
	a = m.M
	Fn531(m, aG, b+156, b+148, b+152)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)+148))
	c3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c3 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = c3 + 1
bg:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bm
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fD
	fE = m.G15
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	al = Fn345(m, fF, b+116, -2147483647, bm)
	a = m.M
	if al == bm {
		goto S
	}
	c4 = 0
	Fn394(m, al, c4, c4, P)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c5 {
		goto S
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c6
	if c6 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
S:
	am = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(am)+92))
	p = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(c7))) = c8
	if p == c8 {
		goto bh
	}
	fG = m.G5
	if p != fG {
		goto bi
	}
bh:
	c9 = 0
	if p == c9 {
		goto g
	}
	da = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < da {
		goto g
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = db
	if db != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto g
a6:
	cu = m.Env.PyErr_Occurred(m)
	a = m.M
	if cu == 0 {
		goto bj
	}
	fj = m.G17
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = m.Env.PyErr_GivenExceptionMatches(m, cu, fk)
	a = m.M
	if fl == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bj:
	bd = Fn362(m, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bd
	if bd == 0 {
		goto L
	}
	q = bd
	goto a8
a9:
	N = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = N
	O = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cv {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cv + 1
bk:
	cw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cw {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cw + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = O
	be = 4
	bf = b + 112
	cx = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cx {
		r = N
		y = O
		aH = bf
		aI = be
		goto J
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cy
	if cy != 0 {
		r = N
		y = O
		aH = bf
		aI = be
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	r = N
	y = O
	aH = bf
	aI = be
	goto J
bf:
	fv = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+84))
	if -1 < fw {
		goto h
	}
	if -1 < cX {
		goto h
	}
	fx = *(*int32)(unsafe.Add(a, uint32(z)+84))
	if fx&1073741824 == 0 {
		goto h
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(s)+87)))
	if fy&64 == 0 {
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(z)+172))
	if bi == 0 {
		goto bm
	}
	cY = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	if cY < 1 {
		aq = aL
		goto d
	}
	cZ = cY
	bj = bi + 16
bn:
	fz = *(*int32)(unsafe.Add(a, uint32(bj)))
	if fz == s {
		goto R
	}
	c0 = cZ + -1
	if c0 == 0 {
		aq = aL
		goto d
	}
	cZ = c0
	bj = bj + 4
	goto bn
h:
	fB = m.Env.PyErr_GivenExceptionMatches(m, z, s)
	a = m.M
	bl = fB
	goto aq
bm:
	bk = z
bo:
	if bk == 0 {
		goto bp
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(bk)+128))
	if c1 != s {
		bk = c1
		goto bo
	}
	goto R
bp:
	fA = m.G20
	bl = base.B2i32(s == fA)
	goto aq
bi:
	bn = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < dc {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = dc + 1
bq:
	an = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if an != 0 {
		goto br
	}
	bo = 0
ar:
	ao = bo
	ap = bn
	dm = p
	goto af
br:
	dd = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dd {
		bo = an
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dd + 1
	bo = an
	goto ar
ap:
	bp = Fn362(m, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bp
	if bp != 0 {
		t = bp
		goto ad
	}
	dg = d
	dh = g
	di = h
	dj = 371
	goto aG
be:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ap
aM:
	R = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = R
	S = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dK {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = dK + 1
bs:
	dL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dL {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = dL + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = S
	br = 4
	bs = b + 112
	dM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dM {
		u = R
		A = S
		aR = br
		aS = bs
		goto x
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dN
	if dN != 0 {
		u = R
		A = S
		aR = br
		aS = bs
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	u = R
	A = S
	aR = br
	aS = bs
	goto x
aL:
	d0 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < d0 {
		goto as
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = d1
	if d1 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	d2 = m.G5
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < d3 {
		at = d2
		W = d
		X = g
		Y = h
		goto i
	}
	d4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d4))) = d3 + 1
	at = d4
	W = d
	X = g
	Y = h
	goto i
}
func Fn607(m *base.Module) int32 {
	a := m.M
	var bc, b, af, c, G, bd, be, bf, bg, bh, ag, H, bi, bj, bk, bl int32
	var bm, ah, I, bn, bo, bp, bq, br, ai, J, bs, bt, bu, bv, bw, aj int32
	var K, bx, by, bz, bA, bB, ak, L, bC, bD, bE, bF, bG, al, N, bH int32
	var bI, bJ, bK, bL, am, an, aa, bM, bN, bO, bP, ao, ap, ab, bQ, bR int32
	var bS, bT, aq, O, bU, bV, bW, bX, ar, t, bY, bZ, b0, b1, b2, b3 int32
	var as, at, ac, b4, b5, b6, b7, au, p, b8, b9, ca, cb, cc, cd, ce int32
	var av, e, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs int32
	var ct, cu, aw, f, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG int32
	var cH, cI, cJ, cK, ax, u, cL, cM, cN, cO, cP, cQ, ay, i, cR, cS int32
	var cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, az, j, c3, c4, c5, c6 int32
	var c7, c8, c9, da, db, dc, dd, de, aA, P, df, dg, dh, di, dj, aB int32
	var Q, dk, dl, dm, dn, do, aC, l, dp, dq, dr, ds, dt, du, dv, dw int32
	var dx, aD, g, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK int32
	var aE, R, dL, dM, dN, dO, dP, aF, n, dQ, dR, dS, dT, dU, dV, dW int32
	var dX, aG, q, dY, dZ, aH, d0, d1, d2, d3, aI, S, d4, d5, d6, d7 int32
	var d8, aJ, o, d9, ea, eb, ec, ed, ee, ef, eg, aK, T, eh, ei, ej int32
	var ek, el, aL, r, em, en, eo, ep, eq, er, es, aM, d, et, eu, ev int32
	var ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, aN int32
	var U, eL, eM, eN, eO, eP, aO, V, eQ, eR, eS, eT, eU, aP, W, eV int32
	var eW, eX, eY, eZ, aQ, k, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9 int32
	var fa, aR, X, fb, fc, fd, fe, ff, aS, v, fg, fh, fi, fj, fk, fl int32
	var aT, w, fm, fn, fo, fp, fq, fr, aU, s, fs, ft, fu, fv, fw, fx int32
	var fy, aV, x, fz, fA, fB, fC, fD, fE, aW, y, fF, fG, fH, fI, fJ int32
	var fK, aX, z, fL, fM, fN, fO, fP, fQ, aY, Y, fR, fS, fT, fU, fV int32
	var aZ, A, fW, fX, fY, fZ, f0, f1, a0, B, f2, f3, f4, f5, f6, f7 int32
	var a1, C, f8, f9, ga, gb, gc, gd, a2, D, ge, gf, gg, gh, gi, gj int32
	var a3, E, gk, gl, gm, gn, gp, gq, a4, F, gr, gs, gt, gu, gv, gw int32
	var a5, h, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, a6 int32
	var a7, a8, ad, a9, ae, ba, bb, Z int32
	var gK int64
	bc = m.G0
	b = bc - 272
	m.G0 = b
	af = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		Z = af
		goto b
	}
	G = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[11])))
	bg = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[12])))
	bh = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[13])))
	ag = Fn633(m, b+204, b+208, bf, bg, bh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[14]))) = ag
	if ag == 0 {
		goto a
	}
	H = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[11])))
	bl = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[17])))
	bm = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[18])))
	ah = Fn633(m, b+200, b+208, bk, bl, bm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[19]))) = ah
	if ah == 0 {
		goto a
	}
	I = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[11])))
	bq = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[12])))
	br = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[13])))
	ai = Fn633(m, b+196, b+208, bp, bq, br, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[21]))) = ai
	if ai == 0 {
		goto a
	}
	J = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[11])))
	bv = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[12])))
	bw = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[13])))
	aj = Fn633(m, b+192, b+208, bu, bv, bw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[23]))) = aj
	if aj == 0 {
		goto a
	}
	K = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[11])))
	bA = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[12])))
	bB = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[13])))
	ak = Fn633(m, b+188, b+208, bz, bA, bB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[25]))) = ak
	if ak == 0 {
		goto a
	}
	L = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[11])))
	bF = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[12])))
	bG = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[13])))
	al = Fn633(m, b+184, b+208, bE, bF, bG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[27]))) = al
	if al == 0 {
		goto a
	}
	N = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[11])))
	bK = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[12])))
	bL = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[13])))
	am = Fn633(m, b+180, b+208, bJ, bK, bL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[29]))) = am
	if am == 0 {
		goto a
	}
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = an
	aa = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[11])))
	bO = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[31])))
	bP = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[32])))
	ao = Fn633(m, b+176, b+208, bN, bO, bP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[33]))) = ao
	if ao == an {
		goto a
	}
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ap
	ab = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[11])))
	bS = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[35])))
	bT = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[36])))
	aq = Fn633(m, b+172, b+208, bR, bS, bT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[37]))) = aq
	if aq == ap {
		goto a
	}
	O = m.G1
	gK = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gK
	bU = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[11])))
	bW = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[40])))
	bX = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[41])))
	ar = Fn633(m, b+168, b+208, bV, bW, bX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[42]))) = ar
	if ar == 0 {
		goto a
	}
	t = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[11])))
	b2 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[46])))
	b3 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[47])))
	as = Fn633(m, b+164, b+208, b1, b2, b3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[48]))) = as
	if as == 0 {
		goto a
	}
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = at
	ac = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[11])))
	b6 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[50])))
	b7 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[51])))
	au = Fn633(m, b+160, b+208, b5, b6, b7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[52]))) = au
	if au == at {
		goto a
	}
	p = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[11])))
	cd = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[56])))
	ce = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[57])))
	av = Fn633(m, b+156, b+208, cc, cd, ce, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[58]))) = av
	if av == 0 {
		goto a
	}
	e = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[11])))
	ct = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[71])))
	cu = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[72])))
	aw = Fn633(m, b+152, b+208, cs, ct, cu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[73]))) = aw
	if aw == 0 {
		goto a
	}
	f = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11])))
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[77])))
	cK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[78])))
	ax = Fn633(m, b+148, b+208, cI, cJ, cK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[79]))) = ax
	if ax == 0 {
		goto a
	}
	u = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[11])))
	cP = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[82])))
	cQ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[83])))
	ay = Fn633(m, b+144, b+208, cO, cP, cQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[84]))) = ay
	if ay == 0 {
		goto a
	}
	i = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[11])))
	c0 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[90])))
	c1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[91])))
	c2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c2
	az = Fn633(m, b+140, b+208, cZ, c0, c1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[93]))) = az
	if az == 0 {
		goto a
	}
	j = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = da
	db = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[11])))
	dc = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[95])))
	dd = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[96])))
	de = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = de
	aA = Fn633(m, b+136, b+208, db, dc, dd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[98]))) = aA
	if aA == 0 {
		goto a
	}
	P = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[11])))
	di = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[100])))
	dj = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[101])))
	aB = Fn633(m, b+132, b+208, dh, di, dj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[102]))) = aB
	if aB == 0 {
		goto a
	}
	Q = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[11])))
	dn = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[104])))
	do = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[105])))
	aC = Fn633(m, b+128, b+208, dm, dn, do, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[106]))) = aC
	if aC == 0 {
		goto a
	}
	l = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[11])))
	dw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[109])))
	dx = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[110])))
	aD = Fn633(m, b+124, b+208, dv, dw, dx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[111]))) = aD
	if aD == 0 {
		goto a
	}
	g = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[11])))
	dJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[116])))
	dK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[117])))
	aE = Fn633(m, b+120, b+208, dI, dJ, dK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[118]))) = aE
	if aE == 0 {
		goto a
	}
	R = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[11])))
	dO = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[120])))
	dP = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[121])))
	aF = Fn633(m, b+116, b+208, dN, dO, dP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[122]))) = aF
	if aF == 0 {
		goto a
	}
	n = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[11])))
	dW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[125])))
	dX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[126])))
	aG = Fn633(m, b+112, b+208, dV, dW, dX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[127]))) = aG
	if aG == 0 {
		goto a
	}
	q = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dZ
	aH = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aH
	d0 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[11])))
	d2 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[130])))
	d3 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[131])))
	aI = Fn633(m, b+108, b+208, d1, d2, d3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[132]))) = aI
	if aI == 0 {
		goto a
	}
	S = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[11])))
	d7 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[120])))
	d8 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[134])))
	aJ = Fn633(m, b+104, b+208, d6, d7, d8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[135]))) = aJ
	if aJ == 0 {
		goto a
	}
	o = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[11])))
	ef = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[71])))
	eg = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[139])))
	aK = Fn633(m, b+100, b+208, ee, ef, eg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[140]))) = aK
	if aK == 0 {
		goto a
	}
	T = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[11])))
	ek = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[100])))
	el = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[142])))
	aL = Fn633(m, b+96, b+208, ej, ek, el, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[143]))) = aL
	if aL == 0 {
		goto a
	}
	r = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = em
	en = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[11])))
	er = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[109])))
	es = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[145])))
	aM = Fn633(m, b+92, b+208, eq, er, es, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[146]))) = aM
	if aM == 0 {
		goto a
	}
	d = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[11])))
	eJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[95])))
	eK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[152])))
	aN = Fn633(m, b+88, b+208, eI, eJ, eK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[153]))) = aN
	if aN == 0 {
		goto a
	}
	U = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[11])))
	eO = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[120])))
	eP = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[155])))
	aO = Fn633(m, b+84, b+208, eN, eO, eP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[156]))) = aO
	if aO == 0 {
		goto a
	}
	V = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[11])))
	eT = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[120])))
	eU = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[158])))
	aP = Fn633(m, b+80, b+208, eS, eT, eU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[159]))) = aP
	if aP == 0 {
		goto a
	}
	W = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[11])))
	eY = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[120])))
	eZ = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[161])))
	aQ = Fn633(m, b+76, b+208, eX, eY, eZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[162]))) = aQ
	if aQ == 0 {
		goto a
	}
	k = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[11])))
	e8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[170])))
	e9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[171])))
	fa = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fa
	aR = Fn633(m, b+72, b+208, e7, e8, e9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[173]))) = aR
	if aR == 0 {
		goto a
	}
	X = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[11])))
	fe = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[176])))
	ff = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[177])))
	aS = Fn633(m, b+68, b+208, fd, fe, ff, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[178]))) = aS
	if aS == 0 {
		goto a
	}
	v = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[11])))
	fk = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[82])))
	fl = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[180])))
	aT = Fn633(m, b+64, b+208, fj, fk, fl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[181]))) = aT
	if aT == 0 {
		goto a
	}
	w = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[11])))
	fq = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[90])))
	fr = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[183])))
	aU = Fn633(m, b+60, b+208, fp, fq, fr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[184]))) = aU
	if aU == 0 {
		goto a
	}
	s = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[11])))
	fx = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[71])))
	fy = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[188])))
	aV = Fn633(m, b+56, b+208, fw, fx, fy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[189]))) = aV
	if aV == 0 {
		goto a
	}
	x = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[11])))
	fD = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[192])))
	fE = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[193])))
	aW = Fn633(m, b+52, b+208, fC, fD, fE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[194]))) = aW
	if aW == 0 {
		goto a
	}
	y = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[11])))
	fJ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[82])))
	fK = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[180])))
	aX = Fn633(m, b+48, b+208, fI, fJ, fK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[196]))) = aX
	if aX == 0 {
		goto a
	}
	z = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[11])))
	fP = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[90])))
	fQ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[198])))
	aY = Fn633(m, b+44, b+208, fO, fP, fQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[199]))) = aY
	if aY == 0 {
		goto a
	}
	Y = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[11])))
	fU = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[201])))
	fV = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[202])))
	aZ = Fn633(m, b+40, b+208, fT, fU, fV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[203]))) = aZ
	if aZ == 0 {
		goto a
	}
	A = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[11])))
	f0 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[82])))
	f1 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[180])))
	a0 = Fn633(m, b+36, b+208, fZ, f0, f1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[205]))) = a0
	if a0 == 0 {
		goto a
	}
	B = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[11])))
	f6 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[90])))
	f7 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[207])))
	a1 = Fn633(m, b+32, b+208, f5, f6, f7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[208]))) = a1
	if a1 == 0 {
		goto a
	}
	C = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[11])))
	gc = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[82])))
	gd = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[180])))
	a2 = Fn633(m, b+28, b+208, gb, gc, gd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[210]))) = a2
	if a2 == 0 {
		goto a
	}
	D = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[11])))
	gi = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[90])))
	gj = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[212])))
	a3 = Fn633(m, b+24, b+208, gh, gi, gj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[213]))) = a3
	if a3 == 0 {
		goto a
	}
	E = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[11])))
	gp = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[82])))
	gq = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[180])))
	a4 = Fn633(m, b+20, b+208, gn, gp, gq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[215]))) = a4
	if a4 == 0 {
		goto a
	}
	F = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[11])))
	gv = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[90])))
	gw = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[217])))
	a5 = Fn633(m, b+16, b+208, gu, gv, gw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[218]))) = a5
	if a5 == 0 {
		goto a
	}
	h = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[11])))
	gI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[223])))
	gJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[224])))
	a6 = Fn633(m, b+12, b+208, gH, gI, gJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[225]))) = a6
	if a6 == 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		Z = 0
		goto b
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	ad = 0
	if a8 == ad {
		bb = ad
		goto c
	}
	Z = ad
b:
	m.G0 = b + 272
	return Z
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	Z = bb
	goto b
a:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		Z = af
		goto b
	}
	ae = -1
	ba = a9 + ae
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	if ba != 0 {
		Z = ae
		goto b
	}
	bb = ae
	goto c
}
func Fn3535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dN, b, aD, dO, al, am, aE, an, aF, dP, dQ, aG, dR, aH, dS, aI int32
	var ao, dT, U, dU, dV, dW, V, aJ, aK, W, aL, ap, aq, aM, dX, aN int32
	var dY, aO, s, c, ar, dZ, aP, d0, aQ, d1, D, d2, aR, aS, aT, d3 int32
	var d4, d5, X, aU, aV, aW, d6, o, d7, aX, aY, u, d8, aZ, a0, a1 int32
	var d, d9, a2, a3, v, a4, a5, a6, Y, ea, w, a7, eb, Z, as, a8 int32
	var a9, ba, bb, N, E, bc, bd, be, O, bf, bg, bh, bi, bj, bk, bl int32
	var bm, bn, aa, ec, at, x, ed, bo, au, bp, av, bq, ee, y, f, g int32
	var ef, br, eg, bs, eh, ei, ej, ek, bt, el, em, en, eo, ep, bu, eq int32
	var er, es, aw, bv, bw, et, eu, bx, by, bz, ev, ew, p, bA, bB, bC int32
	var ex, ey, ez, eA, bD, bE, bF, bG, bH, bI, eB, eC, ab, bJ, bK, bL int32
	var bM, eD, bN, eE, bO, eF, eG, z, eH, eI, bP, bQ, bR, eJ, bS, eK int32
	var bT, eL, eM, e, bU, eN, eO, bV, ax, eP, bW, bX, eQ, eR, eS, eT int32
	var eU, eV, eW, eX, bY, eY, bZ, eZ, b0, e0, e1, h, b1, b2, b3, e2 int32
	var e3, P, b4, ay, b5, b6, b7, b8, b9, ca, cb, cc, e4, i, cd, ce int32
	var e5, cf, e6, cg, e7, e8, ch, ci, cj, e9, ck, fa, cl, fb, fc, k int32
	var cm, cn, co, fd, fe, Q, cp, az, cq, cr, cs, ct, cu, cv, ff, cw int32
	var fg, cx, fh, fi, j, cy, cz, cA, fj, fk, R, cB, aA, cC, cD, cE int32
	var cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, fl, cP, fm, cQ, fn, fo int32
	var fp, cR, fq, fr, fs, ft, F, cS, cT, cU, cV, G, S, cW, cX, q int32
	var fu, ac, aB, A, B, cY, cZ, c0, H, ad, c1, c2, c3, I, r, J int32
	var K, fv, c4, fw, fx, fy, c5, fz, fA, fB, fC, l, c6, c7, c8, c9 int32
	var fD, fE, fF, fG, fH, aC, da, db, fI, ae, C, dc, af, dd, de, df int32
	var dg, dh, di, dj, dk, dl, dm, dn, do, dp, ag, dq, dr, ds, dt, du int32
	var dv, dw, n, ah, dx, dy, t, ai, dz, dA, dB, dC, dD, dE, dF, dG int32
	var L, aj, dH, dI, ak, dJ, dK, T int32
	var fJ, fK, fL, dL, dM int64
	var fM float64
	_, _, _ = dW, d2, d5
	dN = m.G0
	b = dN - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aD = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dO
	fJ = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fJ
	if l3 == 0 {
		goto K
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if al < 0 {
		goto k
	}
	if al == 0 {
		goto K
	}
	switch l2 {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto as
	default:
	}
at:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 36131
	d2 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto au
	}
	aR = D + 4913
av:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aR
	if l2 < 1 {
		goto aw
	}
	aS = 2
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aS
	if l2 < 1 {
		goto ay
	}
	aT = D + 21592
az:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aT
	d3 = m.G15
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_Format(m, d4, D+102398, b)
	a = m.M
f:
	X = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if X == 0 {
		goto l
	}
	aU = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aU {
		goto l
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = aV
	if aV != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
l:
	aW = m.G1
	Fn3449(m, aW+36119, 233, aW+2393)
	a = m.M
	T = 0
g:
	m.G0 = b + 96
	return T
N:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = o
	if o != 0 {
		goto aA
	}
	t = 0
h:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ai == 0 {
		goto m
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dz {
		goto m
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dA
	if dA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
m:
	if t == 0 {
		goto n
	}
	dB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dB {
		goto n
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dC
	if dC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	dD = m.G1
	Fn3449(m, dD+36119, 245, dD+2393)
	a = m.M
	L = 0
O:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aj == 0 {
		goto o
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dH {
		goto o
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dI
	if dI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
o:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ak == 0 {
		T = L
		goto g
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dJ {
		T = L
		goto g
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dK
	if dK != 0 {
		T = L
		goto g
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	T = L
	goto g
aB:
	d6 = m.Env.PyObject_GetAttr(m, c, aP)
	a = m.M
	o = d6
	goto N
i:
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ar
	dZ = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[228])))
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(d0)+72))
	if aQ == ar {
		goto aB
	}
	d1 = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, c, aP)
	a = m.M
	o = d1
	goto N
K:
	switch l2 + -1 {
	case 0:
		ap = 0
		goto P
	case 1:
		goto aC
	default:
		goto at
	}
k:
	V = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if V == 0 {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aJ {
		goto f
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = aK
	if aK != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto f
L:
	dP = m.G1
	dQ = Fn3504(m, l3, l1+l2<<2, b+72, b+64, l2, al, dP+36131)
	a = m.M
	if dQ < 0 {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aG != 0 {
		ao = aG
		goto aD
	}
	dR = m.G24
	aH = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < aH {
		goto aE
	}
	dS = m.G24
	*(*int32)(unsafe.Add(a, uint32(dS))) = aH + 1
aE:
	aI = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	ao = aI
aD:
	if l2 != 0 {
		s = ao
		goto i
	}
	dT = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dT != 0 {
		s = ao
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 36131
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 102944
	dU = m.G15
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_Format(m, dV, U+102398, b+32)
	a = m.M
	goto k
M:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aF {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aF + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	goto L
as:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aE {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aE + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	goto M
P:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aM {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aM + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq
	if ap != 0 {
		s = ap
		goto i
	}
	dX = m.G24
	aN = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < aN {
		goto aI
	}
	dY = m.G24
	*(*int32)(unsafe.Add(a, uint32(dY))) = aN + 1
aI:
	aO = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	s = aO
	goto i
aC:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aL {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aL + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	ap = W
	goto P
au:
	aR = D + 5666
	goto av
aw:
	aS = 1
	goto ax
ay:
	aT = D + 102944
	goto az
c:
	dE = m.G5
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < dF {
		L = dE
		goto O
	}
	dG = m.G5
	*(*int32)(unsafe.Add(a, uint32(dG))) = dF + 1
	L = dG
	goto O
aA:
	d7 = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[229])))
	u = m.Env.X_PyType_Lookup(m, aX, aY)
	a = m.M
	if u == 0 {
		goto aK
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(d8)+136))
	if aZ != 0 {
		goto aL
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a0 {
		d = u
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a0 + 1
	d = u
Q:
	d9 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[230])))
	v = m.Env.X_PyType_Lookup(m, a2, a3)
	a = m.M
	if v == 0 {
		goto aM
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+136))
	if a5 != 0 {
		goto aN
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a6 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = a6 + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	w = v
	a7 = a4
aP:
	eb = m.G28
	if a7 == eb {
		goto aQ
	}
	N = w
	E = 0
	bc = b + 76
	bd = -2147483648
aR:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	O = Fn3463(m, N, bc, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	if E == be {
		goto p
	}
	bf = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bf {
		goto p
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bg
	if bg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
p:
	bh = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bh {
		goto R
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bi
	if bi != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
R:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bj
	if O == bj {
		goto q
	}
	bk = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bk {
		goto S
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bl
	if bl != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bm {
		goto T
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bn
	if bn != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aa = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	at = ec
aS:
	x = *(*int32)(unsafe.Add(a, uint32(at)))
	if x == 0 {
		goto aT
	}
	ed = m.G5
	if x != ed {
		goto aU
	}
aT:
	bo = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if bo != 0 {
		at = bo
		goto aS
	}
	au = 0
	y = au
	f = au
	g = au
aV:
	ef = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[231])))
	eg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(eg)+76))
	if bs == 0 {
		goto aW
	}
	eh = m.G23
	ei = m.T0[bs].(func(*base.Module, int32, int32, int32) int32)(m, c, br, eh)
	a = m.M
	bt = ei
aX:
	if 0 <= bt {
		goto aY
	}
	el = *(*int32)(unsafe.Add(a, uint32(b)+88))
	A = el
	B = 246
r:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cY
	if A == cY {
		H = B
		goto e
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cZ {
		H = B
		goto e
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c0
	if c0 != 0 {
		H = B
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	H = B
e:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ad == 0 {
		goto s
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < c1 {
		goto s
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = c2
	if c2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
s:
	c3 = m.G1
	Fn3449(m, c3+36119, H, c3+2393)
	a = m.M
	Fn3450(m, aa, b+88, b+84, b+92)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	J = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	K = m.Env.PyTuple_FromArray(m, b+72, int32(3))
	a = m.M
	if K == 0 {
		C = r
		goto t
	}
	fv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(fv)+64))
	if c4 != 0 {
		goto aZ
	}
	fw = m.Env.PyObject_Call(m, d, K, int32(0))
	a = m.M
	l = fw
U:
	c6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c6 {
		goto V
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c7
	if c7 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
V:
	c8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c8 {
		goto W
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c9
	if c9 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
W:
	if l == 0 {
		C = r
		goto t
	}
	fD = m.G23
	if l == fD {
		goto X
	}
	fE = m.G24
	if l == fE {
		goto X
	}
	fF = m.G5
	if l != fF {
		goto a0
	}
X:
	fG = m.G23
	aC = base.B2i32(l == fG)
a1:
	da = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < da {
		goto Y
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = db
	if db != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Y:
	if aC < 0 {
		C = r
		goto t
	}
	if aC != 0 {
		goto a2
	}
	fI = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn3502(m, fI, I, r, J)
	a = m.M
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ae
	C = ae
t:
	dc = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	af = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = y
	if af == 0 {
		goto u
	}
	dd = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dd {
		goto u
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = de
	if de != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
u:
	if g == 0 {
		goto v
	}
	df = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < df {
		goto v
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dg
	if dg != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	if f == 0 {
		n = C
		goto b
	}
	dh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dh {
		n = C
		goto b
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = di
	if di != 0 {
		n = C
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	n = C
b:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ah == 0 {
		t = n
		goto h
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dx {
		t = n
		goto h
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dy
	if dy != 0 {
		t = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	t = n
	goto h
Z:
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ac
	A = ac
	B = aB
	goto r
a:
	fu = *(*int32)(unsafe.Add(a, uint32(b)+88))
	A = fu
	B = q
	goto r
x:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G
	cW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cW {
		q = S
		goto a
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cX
	if cX != 0 {
		q = S
		goto a
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	q = S
	goto a
y:
	n = 0
	goto b
aa:
	if bx == 0 {
		goto ab
	}
j:
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = by + 1
a3:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bz
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	p = m.Env.PyObject_VectorcallMethod(m, ew, b+72, int32(-2147483647), bz)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		goto ac
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bB
	if bB != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ac:
	bC = 0
	if p != 0 {
		goto a4
	}
	ac = bC
	aB = 248
	goto w
aK:
	et = m.G4
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	m.Env.PyErr_SetObject(m, eu, aY)
	a = m.M
	goto y
aL:
	a1 = m.T0[aZ].(func(*base.Module, int32, int32, int32) int32)(m, u, o, aX)
	a = m.M
	if a1 == 0 {
		goto y
	}
	d = a1
	goto Q
q:
	aw = 0
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bv {
		n = aw
		goto b
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bw
	if bw != 0 {
		n = aw
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = aw
	goto b
aM:
	er = m.G4
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	m.Env.PyErr_SetObject(m, es, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto q
aN:
	Y = m.T0[a5].(func(*base.Module, int32, int32, int32) int32)(m, v, o, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	if Y == 0 {
		goto q
	}
	ea = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	w = Y
	a7 = ea
	goto aP
aQ:
	Z = *(*int32)(unsafe.Add(a, uint32(w)+8))
	as = *(*int32)(unsafe.Add(a, uint32(w)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a8 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a8 + 1
a5:
	a9 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a9 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = a9 + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Z
	ba = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ba {
		goto ad
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bb
	if bb != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ad:
	N = Z
	E = as
	bc = b + 72
	bd = 1
	goto aR
aU:
	bp = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bp {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bp + 1
a7:
	av = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bq {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bq + 1
a8:
	ee = m.Env.PyException_GetTraceback(m, x)
	a = m.M
	y = x
	f = ee
	g = av
	goto aV
aW:
	ej = m.G23
	ek = m.Env.PyObject_SetAttr(m, c, br, ej)
	a = m.M
	bt = ek
	goto aX
aY:
	em = m.G23
	if s == em {
		goto ae
	}
	en = m.G24
	if s == en {
		goto ae
	}
	eo = m.G5
	if s != eo {
		goto a9
	}
ae:
	ep = m.G23
	bx = base.B2i32(s == ep)
	goto aa
a9:
	bu = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if 0 <= bu {
		bx = bu
		goto aa
	}
	eq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	A = eq
	B = 247
	goto r
ab:
	e9 = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[233])))
	fa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(fa)+72))
	if cl == 0 {
		goto ba
	}
	fb = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, c, ck)
	a = m.M
	k = fb
bb:
	cm = 255
	if k == 0 {
		q = cm
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cn {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cn + 1
bc:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = co
	fd = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	Q = m.Env.PyObject_VectorcallMethod(m, fe, b+72, int32(-2147483647), co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	cp = *(*int32)(unsafe.Add(a, uint32(k)))
	if cp < 1073741824 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
z:
	if Q == 0 {
		q = cm
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ct {
		goto af
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cu
	if cu != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
af:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cv
	ff = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[235])))
	fg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(fg)+72))
	if cx == cv {
		goto be
	}
	fh = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, c, cw)
	a = m.M
	j = fh
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	cy = 256
	if j == 0 {
		q = cy
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cz {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cz + 1
bg:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cA
	fj = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	R = m.Env.PyObject_VectorcallMethod(m, fk, b+72, int32(-2147483647), cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	cB = *(*int32)(unsafe.Add(a, uint32(j)))
	if cB < 1073741824 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
A:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cF
	if R == cF {
		q = cy
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cG {
		goto ag
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cH
	if cH != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ag:
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cI
	if g == cI {
		goto B
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cJ {
		goto B
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cK
	if cK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	if y == 0 {
		goto C
	}
	cL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cL {
		goto C
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cM
	if cM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
C:
	if f == 0 {
		goto D
	}
	cN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cN {
		goto D
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cO
	if cO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	fl = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[236])))
	fm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(fm)+64))
	if cQ != 0 {
		goto bi
	}
	fn = m.Env.PyObject_Call(m, d, cP, int32(0))
	a = m.M
	F = fn
ah:
	cS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cS {
		goto ai
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cT
	if cT != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ai:
	if F == 0 {
		goto y
	}
	cU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cU {
		goto c
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cV
	if cV != 0 {
		goto c
	}
	dw = F
	goto Z
a4:
	ex = m.G23
	if p == ex {
		goto aj
	}
	ey = m.G24
	if p == ey {
		goto aj
	}
	ez = m.G5
	if p != ez {
		goto bj
	}
aj:
	eA = m.G23
	bE = base.B2i32(p == eA)
bk:
	bF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bF {
		goto ak
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bG
	if bG != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ak:
	if bE == 0 {
		goto bl
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bH {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bH + 1
bm:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bI
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	ab = m.Env.PyObject_VectorcallMethod(m, eC, b+72, int32(-2147483647), bI)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bJ {
		goto al
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bK
	if bK != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
al:
	if ab != 0 {
		goto bn
	}
	ac = bC
	aB = 249
	goto w
bj:
	bD = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= bD {
		bE = bD
		goto bk
	}
	G = p
	S = 248
	goto x
d:
	if i != 0 {
		goto bo
	}
	G = e
	S = 251
	goto x
bp:
	cb = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bW != 0 {
		goto bq
	}
	cc = cb
br:
	e4 = m.Env.PyLong_FromLong(m, cc+-1)
	a = m.M
	i = e4
	goto d
bl:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bY
	eY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[238])))
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(eZ)+72))
	if b0 == bY {
		goto bs
	}
	e0 = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, c, bZ)
	a = m.M
	h = e0
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	b1 = 253
	if h == 0 {
		q = b1
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b2 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = b2 + 1
bu:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b3
	e2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	P = m.Env.PyObject_VectorcallMethod(m, e3, b+72, int32(-2147483647), b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	b4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if b4 < 1073741824 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
E:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b8
	if P == b8 {
		q = b1
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b9 {
		goto am
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ca
	if ca != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	goto ab
bn:
	bL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bL {
		goto an
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bM
	if bM != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
an:
	eD = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[239])))
	eE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(eE)+72))
	if bO == 0 {
		goto bw
	}
	eF = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, c, bN)
	a = m.M
	z = eF
bx:
	if z != 0 {
		goto by
	}
	H = 250
	goto e
bw:
	eG = m.Env.PyObject_GetAttr(m, c, bN)
	a = m.M
	z = eG
	goto bx
by:
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[240])))
	bP = Fn3523(m, z, eI)
	a = m.M
	if !(0 <= bP) {
		G = z
		S = 250
		goto x
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bQ {
		goto ao
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bR
	if bR != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ao:
	if bP == 0 {
		goto j
	}
	eJ = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[239])))
	eK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(eK)+72))
	if bT == 0 {
		goto bz
	}
	eL = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, c, bS)
	a = m.M
	e = eL
bA:
	if e != 0 {
		goto bB
	}
	H = 251
	goto e
bz:
	eM = m.Env.PyObject_GetAttr(m, c, bS)
	a = m.M
	e = eM
	goto bA
bB:
	bU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eN = m.G25
	eO = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[241])))
	if bU != eN {
		goto bC
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ax&1 == 0 {
		goto bD
	}
	eP = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	i = eP
	goto d
bC:
	eV = m.G22
	if bU != eV {
		goto bE
	}
	fM = *(*float64)(unsafe.Add(a, uint32(e)+8))
	eW = m.Env.PyFloat_FromDouble(m, base.F64_add(fM, float64(-1)))
	a = m.M
	i = eW
	goto d
bD:
	bW = ax & 2
	bX = int32(uint32(ax) >> 3)
	if bX == 1 {
		goto bp
	}
	if bX != 2 {
		goto bF
	}
	fK = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	fL = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	dL = fK<<30 | fL
	if bW != 0 {
		goto bG
	}
	dM = dL
bH:
	eQ = m.Env.PyLong_FromLongLong(m, dM+-1)
	a = m.M
	i = eQ
	goto d
bF:
	eR = m.G25
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+48))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+4))
	eU = m.T0[eT].(func(*base.Module, int32, int32) int32)(m, e, bV)
	a = m.M
	i = eU
	goto d
bG:
	dM = 0 - dL
	goto bH
bE:
	eX = m.Env.PyNumber_InPlaceSubtract(m, e, bV)
	a = m.M
	i = eX
	goto d
bs:
	e1 = m.Env.PyObject_GetAttr(m, c, bZ)
	a = m.M
	h = e1
	goto bt
bv:
	ay = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	if ay == 0 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	b6 = ay
bJ:
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b7
	if b7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto E
bI:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b5 {
		goto E
	}
	b6 = b5
	goto bJ
bq:
	cc = 0 - cb
	goto br
bo:
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cd {
		goto ap
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ce
	if ce != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ap:
	e5 = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[239])))
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(e6)+76))
	if cg == 0 {
		goto bK
	}
	e7 = m.T0[cg].(func(*base.Module, int32, int32, int32) int32)(m, c, cf, i)
	a = m.M
	ch = e7
bL:
	if 0 <= ch {
		goto bM
	}
	ac = i
	aB = 251
	goto w
bK:
	e8 = m.Env.PyObject_SetAttr(m, c, cf, i)
	a = m.M
	ch = e8
	goto bL
bM:
	ci = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ci {
		goto j
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cj
	if cj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto j
ba:
	fc = m.Env.PyObject_GetAttr(m, c, ck)
	a = m.M
	k = fc
	goto bb
bd:
	az = cp + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = az
	if az == 0 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	cr = az
bO:
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cs
	if cs != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto z
bN:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	cq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cq {
		goto z
	}
	cr = cq
	goto bO
be:
	fi = m.Env.PyObject_GetAttr(m, c, cw)
	a = m.M
	j = fi
	goto bf
bh:
	aA = cB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA == 0 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cD = aA
bQ:
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cE
	if cE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto A
bP:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cC {
		goto A
	}
	cD = cC
	goto bQ
bi:
	fo = m.G1
	fp = m.Env.Py_EnterRecursiveCall(m, fo+10679)
	a = m.M
	if fp != 0 {
		goto aq
	}
	cR = m.T0[cQ].(func(*base.Module, int32, int32, int32) int32)(m, d, cP, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cR != 0 {
		F = cR
		goto ah
	}
	fq = m.Env.PyErr_Occurred(m)
	a = m.M
	if fq != 0 {
		goto aq
	}
	fr = m.G1
	fs = m.G16
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	m.Env.PyErr_SetString(m, ft, fr+42561)
	a = m.M
aq:
	F = 0
	goto ah
a2:
	if I == 0 {
		goto F
	}
	dj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dj {
		goto F
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dk
	if dk != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
F:
	if r == 0 {
		goto G
	}
	dl = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dl {
		goto G
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dm
	if dm != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
G:
	if J == 0 {
		goto H
	}
	dn = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dn {
		goto H
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = do
	if do != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
H:
	dp = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	ag = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = y
	if ag == 0 {
		goto I
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dq {
		goto I
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dr
	if dr != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
I:
	if g == 0 {
		goto J
	}
	ds = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ds {
		goto J
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dt
	if dt != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	if f == 0 {
		goto c
	}
	du = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < du {
		goto c
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dv
	if dv != 0 {
		goto c
	}
	dw = f
	goto Z
aZ:
	fx = m.G1
	fy = m.Env.Py_EnterRecursiveCall(m, fx+10679)
	a = m.M
	if fy != 0 {
		goto ar
	}
	c5 = m.T0[c4].(func(*base.Module, int32, int32, int32) int32)(m, d, K, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c5 != 0 {
		l = c5
		goto U
	}
	fz = m.Env.PyErr_Occurred(m)
	a = m.M
	if fz != 0 {
		goto ar
	}
	fA = m.G1
	fB = m.G16
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	m.Env.PyErr_SetString(m, fC, fA+42561)
	a = m.M
ar:
	l = 0
	goto U
a0:
	fH = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	aC = fH
	goto a1
}
func Fn3563(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, dm, b, dn, aW, do, dp, dq, aX, aY, V, ao, aZ, a0, a1, a2 int32
	var a3, a4, ap, dr, ds, dt, du, aq, a5, ar, a6, dv, a7, as, dw, a8 int32
	var dx, a9, ba, bb, bc, bd, be, bf, at, f, B, bg, bh, au, dy, dz int32
	var w, W, n, dA, dB, bi, bj, dC, bk, bl, av, C, dD, dE, aw, X int32
	var ax, ay, Y, Z, az, aA, aa, aB, dF, dG, bm, bn, ab, dH, ac, bo int32
	var bp, dI, bq, br, aC, ad, bs, dJ, bt, bu, aD, aE, bv, bw, bx, by int32
	var bz, aF, aG, dK, dL, dM, bA, g, dN, bB, dO, bC, o, dP, bD, dQ int32
	var bE, dR, bF, dS, bG, dT, bH, dU, bI, bJ, dV, D, E, bK, bL, bM int32
	var bN, bO, dW, bP, dX, dY, dZ, d0, bQ, F, bR, bS, bT, bU, d1, d2 int32
	var bV, d3, d4, d5, d6, aH, d7, d8, d9, ea, aI, eb, ec, bW, ed, ee int32
	var ef, eg, eh, ei, ej, ae, ek, el, em, en, p, e, bX, eo, ep, eq int32
	var bY, bZ, aJ, er, es, et, eu, aK, ev, ew, ex, ey, aL, ez, eA, eB int32
	var eC, aM, eD, eE, eF, eG, G, aN, eH, eI, b0, eJ, q, b1, b2, b3 int32
	var x, eK, eL, eM, b4, b5, y, eN, eO, eP, b6, b7, b8, b9, af, eQ int32
	var eR, eS, ag, ca, cb, eT, eU, eV, ah, eW, eX, eY, eZ, cc, e0, e1 int32
	var e2, e3, e4, cd, e5, e6, e7, e8, e9, H, fa, fb, fc, fd, r, ce int32
	var fe, cf, ff, fg, fh, cg, ch, I, fi, fj, fk, fl, s, ci, fm, cj int32
	var fn, fo, fp, ck, cl, J, fq, fr, fs, ft, h, cm, fu, fv, aO, cn int32
	var co, fw, fx, fy, cp, cq, K, fz, fA, fB, fC, i, cr, fD, fE, aP int32
	var cs, ct, fF, fG, fH, cu, cv, L, fI, fJ, fK, fL, j, cw, fM, fN int32
	var aQ, cx, cy, fO, fP, fQ, cz, cA, N, fR, fS, fT, fU, k, cB, fV int32
	var fW, aR, cC, cD, fX, fY, fZ, cE, cF, O, f0, f1, f2, f3, t, cG int32
	var f4, cH, f5, f6, f7, cI, cJ, P, f8, f9, ga, gb, u, cK, gc, cL int32
	var gd, ge, gf, cM, cN, Q, gg, gh, gi, gj, v, cO, gk, cP, gl, gm int32
	var gn, cQ, cR, gp, gq, z, cS, gr, gs, cT, cU, cV, cW, gt, gu, R int32
	var S, cX, cY, cZ, c0, c1, A, c2, gv, gw, gx, c3, c4, ai, gy, gz int32
	var gA, c5, aj, ak, c6, c7, c8, gB, gC, gD, aS, aT, c9, da, db, dc int32
	var c, d, al, dd, de, T, U, am, df, dg, gE, dh, gF, gG, aU, di int32
	var an, gH, dj, dk, gI, gJ, gK, gL, gM, gN, dl, aV int32
	_, _, _, _, _, _, _, _, _, _ = dv, fe, fm, fu, fD, fM, fV, f4, gc, gk
	l = 0
	dm = m.G0
	b = dm - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	dn = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[242])))
	if aW == l {
		goto J
	}
	if aW == l0 {
		aV = l
		goto j
	}
	do = m.G1
	dp = m.G6
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	m.Env.PyErr_SetString(m, dq, do+100543)
	a = m.M
	aV = -1
j:
	m.G0 = b + 272
	return aV
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aX {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aX + 1
K:
	aY = m.G1
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[242]))) = l0
	V = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[243]))) = V
	ao = 0
	if V != 0 {
		goto L
	}
	c = ao
	d = 1
a:
	al = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if al == 0 {
		T = c
		U = d
		goto d
	}
	dd = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dd {
		T = c
		U = d
		goto d
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = de
	if de != 0 {
		T = c
		U = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	T = c
	U = d
d:
	am = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if am == 0 {
		goto g
	}
	df = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < df {
		goto g
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dg
	if dg != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
g:
	gE = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[242])))
	if dh == 0 {
		goto M
	}
	gF = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[243])))
	if T^1|base.B2i32(gG == 0) != 0 {
		an = dh
		goto N
	}
	aU = m.G1
	Fn3575(m, aU+44545, U, aU+2254)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[242])))
	if di == 0 {
		goto c
	}
	an = di
N:
	gH = m.G1
	*(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[242]))) = 0
	dj = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dj {
		goto c
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dk
	if dk != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
c:
	gM = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[242])))
	if gN != 0 {
		goto O
	}
	dl = -1
P:
	aV = dl
	goto j
L:
	aZ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aZ {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aZ + 1
Q:
	a0 = m.G1
	a1 = m.Env.PyImport_AddModuleRef(m, a0+15656)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[244]))) = a1
	if a1 == 0 {
		c = ao
		d = 1
		goto a
	}
	a2 = m.G1
	a3 = m.Env.PyImport_AddModuleRef(m, a2+56488)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[245]))) = a3
	if a3 == 0 {
		c = ao
		d = 1
		goto a
	}
	a4 = 0
	ap = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[242])))
	ds = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[244])))
	dt = m.Env.PyObject_SetAttrString(m, dr, ap+82552, ds)
	a = m.M
	if !(a4 <= dt) {
		c = a4
		d = 1
		goto a
	}
	du = m.G7
	aq = *(*int32)(unsafe.Add(a, uint32(du)))
	if aq&-65536 == 51314688 {
		goto R
	}
	a5 = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(aq) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(aq)>>(uint(a5)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ar + 44550
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ar + 45249
	a6 = b + 64
	dv = m.Env.PyOS_snprintf(m, a6, int32(200), ar+66868, b+a5)
	a = m.M
	a7 = 1
	as = 0
	dw = m.Env.PyErr_WarnEx(m, as, a6, a7)
	a = m.M
	if dw < as {
		c = as
		d = a7
		goto a
	}
R:
	a8 = 0
	dx = m.G1
	a9 = m.Env.PyTuple_New(m, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[246]))) = a9
	if a9 == 0 {
		c = a8
		d = 1
		goto a
	}
	ba = 0
	bb = m.G1
	bc = m.Env.PyBytes_FromStringAndSize(m, bb+102944, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[247]))) = bc
	if bc == 0 {
		c = ba
		d = 1
		goto a
	}
	bd = 0
	be = m.G1
	bf = m.Env.PyUnicode_FromStringAndSize(m, be+102944, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[248]))) = bf
	if bf == 0 {
		c = bd
		d = 1
		goto a
	}
	at = 0
	f = m.Env.PyBytes_FromStringAndSize(m, at, int32(2384))
	a = m.M
	if f == at {
		c = at
		d = 1
		goto a
	}
	B = f + 16
	bg = 0
	bh = bg
	au = bg
S:
	dy = m.G1
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(dy+330736+au))))
	w = bh
	W = dz | 65280
	n = au + 1
T:
	if W&1 == 0 {
		goto U
	}
	dA = m.G1
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(dA+330736+n))))
	*(*uint8)(unsafe.Add(a, uint32(B+w))) = uint8(dB)
	bi = 1
	Y = w + bi
	Z = n + bi
V:
	if 2384 <= uint32(Y) {
		goto W
	}
	if W&512 == 0 {
		bh = Y
		au = Z
		goto S
	}
	w = Y
	W = int32(uint32(W) >> 1)
	n = Z
	goto T
W:
	if Z != 1912 {
		goto X
	}
	az = 0
	aA = az
	aa = az
	aB = az
Y:
	dF = m.G1
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(dF+330208+aa))))
	bm = dG & 63
	bn = 0
	ab = m.Env.PyUnicode_DecodeUTF8(m, B+aA, bm, bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	if ab == bn {
		ac = ab
		goto k
	}
	if uint32(aB) < 17 {
		ac = ab
		goto k
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	dH = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ac = dH
k:
	if ac != 0 {
		goto Z
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		goto l
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	if bp != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	c = 0
	d = 1
	goto a
U:
	bj = n + 2
	dC = m.G1
	bk = dC + 330736 + n
	bl = int32(*(*int8)(unsafe.Add(a, uint32(bk))))
	av = bl & 255
	C = int32(*(*uint8)(unsafe.Add(a, uint32(bk+1))))
	if bl <= -1 {
		goto aa
	}
	aw = bj
	X = C
	ax = av
m:
	ay = X + 3
	if ay == 0 {
		goto ab
	}
	base.MemoryCopy(m, B+w, B+(w-(ax+X))+-3, ay)
ab:
	Y = ay + w
	Z = aw
	goto V
aa:
	if !(base.I32_extend8_s(C) < 0) {
		aw = bj
		X = C & 31
		ax = C<<2&384 + av
		goto m
	}
	dD = m.G1
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(dD+330736+n+2))))
	aw = n + 3
	X = dE
	ax = C<<7&16256 + av
	goto m
n:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = db
	d = dc
	goto a
X:
	gB = m.G1
	gC = m.G6
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	m.Env.PyErr_SetString(m, gD, gB+66037)
	a = m.M
	aS = 1
	aT = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c9 {
		c = aT
		d = aS
		goto a
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = da
	if da != 0 {
		c = aT
		d = aS
		goto a
	}
	db = aT
	dc = aS
	goto n
ac:
	aC = bq
	ad = -108
ad:
	bs = m.G1
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(bs+330624+ad+108))))
	bt = dJ & 511
	bu = m.Env.PyBytes_FromStringAndSize(m, B+aC, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bs+894436+ad+684))) = bu
	if bu != 0 {
		goto ae
	}
	aD = 1
	aE = 0
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bv {
		c = aE
		d = aD
		goto a
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bw
	if bw == 0 {
		db = aE
		dc = aD
		goto n
	}
	c = aE
	d = aD
	goto a
Z:
	dI = m.G1
	*(*int32)(unsafe.Add(a, uint32(dI+894436+aa+160))) = ac
	bq = aA + bm
	br = aB + 1
	if br != 104 {
		aA = bq
		aa = aa + 4
		aB = br
		goto Y
	}
	goto ac
af:
	by = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < by {
		goto o
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bz
	if bz != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	aF = 160
ag:
	aG = 1
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK+894436+aF)))
	dM = m.Env.PyObject_Hash(m, dL)
	a = m.M
	if dM == -1 {
		goto ah
	}
	bA = aF + 4
	if bA != 684 {
		aF = bA
		goto ag
	}
	g = 0
	dN = m.G1
	bB = m.Env.PyLong_FromLong(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[249]))) = bB
	if bB == g {
		c = g
		d = aG
		goto a
	}
	dO = m.G1
	bC = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[250]))) = bC
	if bC == 0 {
		c = g
		d = aG
		goto a
	}
	o = 1
	dP = m.G1
	bD = m.Env.PyLong_FromLong(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[251]))) = bD
	if bD == 0 {
		c = g
		d = o
		goto a
	}
	dQ = m.G1
	bE = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[252]))) = bE
	if bE == 0 {
		c = g
		d = o
		goto a
	}
	dR = m.G1
	bF = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[253]))) = bF
	if bF == 0 {
		c = g
		d = o
		goto a
	}
	dS = m.G1
	bG = m.Env.PyLong_FromLong(m, int32(16))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[254]))) = bG
	if bG == 0 {
		c = g
		d = o
		goto a
	}
	dT = m.G1
	bH = m.Env.PyLong_FromLong(m, int32(48))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[255]))) = bH
	if bH == 0 {
		c = g
		d = o
		goto a
	}
	dU = m.G1
	bI = m.Env.PyLong_FromLong(m, int32(76))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[256]))) = bI
	if bI == 0 {
		c = g
		d = o
		goto a
	}
	bJ = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if bJ == 0 {
		goto e
	}
	dV = m.G1
	D = m.Env.PyUnicode_FromStringAndSize(m, dV+92420, int32(9))
	a = m.M
	if D == 0 {
		goto e
	}
	E = m.Env.PyObject_GetItem(m, bJ, D)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bK {
		goto p
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bL
	if bL != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
p:
	if E == 0 {
		goto e
	}
	bM = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bN {
		goto q
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bO
	if bO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
q:
	if bM == -1 {
		goto e
	}
	dW = m.G1
	*(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[257]))) = bM
ai:
	dZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dZ != 0 {
		goto b
	}
	d0 = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = d0
	bQ = 1
	F = m.Env.PyTuple_Pack(m, bQ, b)
	a = m.M
	if F == 0 {
		goto aj
	}
	bR = m.G1
	bS = Fn3564(m, 0, bR+725856, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[258]))) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bT {
		bV = bS
		goto ak
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bU
	if bU != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
al:
	d1 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[258])))
	bV = d2
ak:
	if bV != 0 {
		goto r
	}
aj:
	d3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d3 == 0 {
		goto r
	}
	c = bQ
	d = 1
	goto a
ae:
	bx = ad + 4
	if bx != 0 {
		aC = aC + bt
		ad = bx
		goto ad
	}
	goto af
ah:
	c = 0
	d = aG
	goto a
e:
	bP = 1
	dX = m.G1
	*(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[257]))) = bP
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY == 0 {
		goto ai
	}
	c = bP
	d = 1
	goto a
b:
	c8 = 1
	c = c8
	d = c8
	goto a
r:
	d4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d4 != 0 {
		goto b
	}
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[259])))
	if d6 == 0 {
		goto am
	}
	aH = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[242])))
	d8 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[260])))
	d9 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[261])))
	ea = m.Env.PyObject_SetAttr(m, d7, d8, d9)
	a = m.M
	if ea < 0 {
		goto b
	}
am:
	aI = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aI == 0 {
		goto b
	}
	eb = m.G1
	ec = m.Env.PyDict_GetItemString(m, aI, eb+44550)
	a = m.M
	if ec != 0 {
		goto an
	}
	bW = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[242])))
	ee = m.Env.PyDict_SetItemString(m, aI, bW+44550, ed)
	a = m.M
	if ee < 0 {
		goto b
	}
an:
	ef = Fn3565(m)
	a = m.M
	if ef < 0 {
		goto b
	}
	eg = Fn3566(m)
	a = m.M
	if eg < 0 {
		goto b
	}
	eh = Fn3567(m)
	a = m.M
	if eh < 0 {
		goto b
	}
	ei = Fn3568(m)
	a = m.M
	if ei < 0 {
		goto b
	}
	ej = Fn3569(m)
	a = m.M
	if ej < 0 {
		goto b
	}
	ae = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = el
	em = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = em
	en = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = en
	p = Fn3570(m, b+64, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	e = 1
	if p == 0 {
		c = e
		d = 5
		goto a
	}
	bX = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[243])))
	ep = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[266])))
	eq = m.Env.PyDict_SetItem(m, eo, ep, p)
	a = m.M
	if 0 <= eq {
		goto ao
	}
	aj = 5
	ak = p
ap:
	c6 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c6 {
		c = e
		d = aj
		goto a
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = c7
	if c7 != 0 {
		c = e
		d = aj
		goto a
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	c = e
	d = aj
	goto a
ao:
	bY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bY {
		goto s
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bZ
	if bZ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	aJ = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[243])))
	es = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[267])))
	et = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[268])))
	eu = m.Env.PyDict_SetItem(m, er, es, et)
	a = m.M
	if !(0 <= eu) {
		c = e
		d = 7
		goto a
	}
	aK = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[243])))
	ew = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[269])))
	ex = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[256])))
	ey = m.Env.PyDict_SetItem(m, ev, ew, ex)
	a = m.M
	if !(0 <= ey) {
		c = e
		d = 8
		goto a
	}
	aL = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[243])))
	eA = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[270])))
	eB = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[271])))
	eC = m.Env.PyDict_SetItem(m, ez, eA, eB)
	a = m.M
	if !(0 <= eC) {
		c = e
		d = 9
		goto a
	}
	aM = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[243])))
	eE = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[272])))
	eF = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[273])))
	eG = m.Env.PyDict_SetItem(m, eD, eE, eF)
	a = m.M
	if !(0 <= eG) {
		c = e
		d = 10
		goto a
	}
	G = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn3571(m, G, b+60, b+52, b+48)
	a = m.M
	aN = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eI
	b0 = 0
	eJ = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[276])))
	q = Fn3572(m, eJ, b+64, 2)
	a = m.M
	if q == b0 {
		ca = b0
		goto t
	}
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[275])))
	b3 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[274])))
	x = Fn3573(m, q, b3)
	a = m.M
	if x == 0 {
		goto u
	}
	eK = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[243])))
	eM = m.Env.PyDict_SetItem(m, eL, b3, x)
	a = m.M
	if eM < 0 {
		ag = x
		goto h
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b4 {
		goto v
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b5
	if b5 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
v:
	y = Fn3573(m, q, b2)
	a = m.M
	if y == 0 {
		goto u
	}
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[243])))
	eP = m.Env.PyDict_SetItem(m, eO, b2, y)
	a = m.M
	if eP < 0 {
		ag = y
		goto h
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b6 {
		goto w
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b7
	if b7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741824 <= b8 {
		goto x
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b9
	if b9 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn3562(m, eQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	eR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn3562(m, eR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af
	eS = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn3562(m, eS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = af
aq:
	H = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[277])))
	fb = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[278])))
	fc = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[243])))
	fd = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[279])))
	r = Fn3578(m, H+725712, fa, fb, fc, fd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	ce = 19
	if r == 0 {
		c = e
		d = ce
		goto a
	}
	fe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, r)
	a = m.M
	cf = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[243])))
	fg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[277])))
	fh = m.Env.PyDict_SetItem(m, ff, fg, r)
	a = m.M
	if fh < 0 {
		c = e
		d = ce
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cg {
		goto y
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ch
	if ch != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	I = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[280])))
	fj = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[278])))
	fk = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[243])))
	fl = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[281])))
	s = Fn3578(m, I+725728, fi, fj, fk, fl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	ci = 34
	if s == 0 {
		c = e
		d = ci
		goto a
	}
	fm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	cj = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[243])))
	fo = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[280])))
	fp = m.Env.PyDict_SetItem(m, fn, fo, s)
	a = m.M
	if fp < 0 {
		c = e
		d = ci
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ck {
		goto z
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cl
	if cl != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	J = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[262])))
	fr = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[278])))
	fs = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[243])))
	ft = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[282])))
	h = Fn3578(m, J+725744, fq, fr, fs, ft)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	cm = 42
	if h == 0 {
		c = e
		d = cm
		goto a
	}
	fu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h)
	a = m.M
	fv = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = aO
	cn = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cn {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cn + 1
ar:
	co = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[243])))
	fx = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[262])))
	fy = m.Env.PyDict_SetItem(m, fw, fx, h)
	a = m.M
	if fy < 0 {
		c = e
		d = cm
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cp {
		goto A
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cq
	if cq != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	K = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[264])))
	fA = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[278])))
	fB = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[243])))
	fC = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[284])))
	i = Fn3578(m, K+725760, fz, fA, fB, fC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	cr = 101
	if i == 0 {
		c = e
		d = cr
		goto a
	}
	fD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i)
	a = m.M
	fE = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = aP
	cs = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cs {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cs + 1
as:
	ct = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[243])))
	fG = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[264])))
	fH = m.Env.PyDict_SetItem(m, fF, fG, i)
	a = m.M
	if fH < 0 {
		c = e
		d = cr
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cu {
		goto B
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cv
	if cv != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	L = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[263])))
	fJ = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[278])))
	fK = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[243])))
	fL = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[286])))
	j = Fn3578(m, L+725776, fI, fJ, fK, fL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	cw = 112
	if j == 0 {
		c = e
		d = cw
		goto a
	}
	fM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, j)
	a = m.M
	fN = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(j)+64)) = aQ
	cx = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cx {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cx + 1
at:
	cy = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[243])))
	fP = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[263])))
	fQ = m.Env.PyDict_SetItem(m, fO, fP, j)
	a = m.M
	if fQ < 0 {
		c = e
		d = cw
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cz {
		goto C
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cA
	if cA != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	N = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[265])))
	fS = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[278])))
	fT = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[243])))
	fU = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[287])))
	k = Fn3578(m, N+725792, fR, fS, fT, fU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	cB = 153
	if k == 0 {
		c = e
		d = cB
		goto a
	}
	fV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, k)
	a = m.M
	fW = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(k)+64)) = aR
	cC = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cC {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cC + 1
au:
	cD = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[243])))
	fY = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[265])))
	fZ = m.Env.PyDict_SetItem(m, fX, fY, k)
	a = m.M
	if fZ < 0 {
		c = e
		d = cB
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cE {
		goto D
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cF
	if cF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	O = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[288])))
	f1 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[278])))
	f2 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[243])))
	f3 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[289])))
	t = Fn3578(m, O+725808, f0, f1, f2, f3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	cG = 165
	if t == 0 {
		c = e
		d = cG
		goto a
	}
	f4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, t)
	a = m.M
	cH = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[243])))
	f6 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[288])))
	f7 = m.Env.PyDict_SetItem(m, f5, f6, t)
	a = m.M
	if f7 < 0 {
		c = e
		d = cG
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cI {
		goto E
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cJ
	if cJ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
E:
	P = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[290])))
	f9 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[278])))
	ga = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[243])))
	gb = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[291])))
	u = Fn3578(m, P+725824, f8, f9, ga, gb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
	cK = 170
	if u == 0 {
		c = e
		d = cK
		goto a
	}
	gc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u)
	a = m.M
	cL = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[243])))
	ge = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[290])))
	gf = m.Env.PyDict_SetItem(m, gd, ge, u)
	a = m.M
	if gf < 0 {
		c = e
		d = cK
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cM {
		goto F
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cN
	if cN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	Q = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[292])))
	gh = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[278])))
	gi = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[243])))
	gj = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[293])))
	v = Fn3578(m, Q+725840, gg, gh, gi, gj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	cO = 188
	if v == 0 {
		c = e
		d = cO
		goto a
	}
	gk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	cP = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[243])))
	gm = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[292])))
	gn = m.Env.PyDict_SetItem(m, gl, gm, v)
	a = m.M
	if gn < 0 {
		c = e
		d = cO
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cQ {
		goto G
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cR
	if cR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
G:
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[260])))
	z = Fn3579(m, gq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	cS = 234
	if z == 0 {
		c = e
		d = cS
		goto a
	}
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[261])))
	cT = Fn3580(m, z, gs)
	a = m.M
	if cT < 0 {
		c = e
		d = cS
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cU {
		goto H
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cV
	if cV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
H:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cW
	if cT == cW {
		goto f
	}
	gt = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[292])))
	R = Fn3579(m, gu)
	a = m.M
	if R != 0 {
		goto av
	}
	T = 1
	U = 235
	goto d
i:
	gy = *(*int32)(unsafe.Add(a, uint32(b)+60))
	gz = *(*int32)(unsafe.Add(a, uint32(b)+52))
	gA = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn3577(m, G, gy, gz, gA)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if c5 == 0 {
		c = e
		d = ai
		goto a
	}
	aj = ai
	ak = c5
	goto ap
t:
	Fn3562(m, q)
	a = m.M
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cb
	Fn3562(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cb
	eT = m.G3
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = Fn3574(m, G, eU)
	a = m.M
	if eV != 0 {
		goto aw
	}
	ai = 13
	goto i
h:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag
	ca = ag
	goto t
u:
	ag = 0
	goto h
aw:
	ah = m.G1
	Fn3575(m, ah+44550, 13, ah+2254)
	a = m.M
	Fn3576(m, G, b+56, b+44, b+40)
	a = m.M
	eW = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[243])))
	eX = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[274])))
	eY = m.G5
	eZ = m.Env.PyDict_SetItem(m, eW, eX, eY)
	a = m.M
	if !(0 <= eZ) {
		ai = 15
		goto i
	}
	cc = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[243])))
	e1 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[275])))
	e2 = m.G5
	e3 = m.Env.PyDict_SetItem(m, e0, e1, e2)
	a = m.M
	if !(0 <= e3) {
		ai = 16
		goto i
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn3562(m, e4)
	a = m.M
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cd
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn3562(m, e5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cd
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn3562(m, e6)
	a = m.M
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn3577(m, G, e7, e8, e9)
	a = m.M
	goto aq
f:
	A = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	if A == 0 {
		goto b
	}
	c2 = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[243])))
	gw = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[294])))
	gx = m.Env.PyDict_SetItem(m, gv, gw, A)
	a = m.M
	if gx < 0 {
		goto b
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c3 {
		goto c
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c4
	if c4 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto c
av:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	S = Fn3581(m, R, b+68, -2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = S
	cX = 0
	Fn3562(m, cX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cY {
		goto I
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cZ
	if cZ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
I:
	if S == 0 {
		c = 1
		d = 235
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c0 {
		goto f
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = c1
	if c1 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto f
M:
	gI = m.Env.PyErr_Occurred(m)
	a = m.M
	if gI != 0 {
		goto c
	}
	gJ = m.G1
	gK = m.G3
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	m.Env.PyErr_SetString(m, gL, gJ+44545)
	a = m.M
	goto c
O:
	dl = 0
	goto P
}
func Fn3882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, eN, b, bE, a6, a7, bF, a8, bG, a9, bH, eO, bI, eP, bJ, eQ int32
	var at, bK, ba, bL, eR, au, bM, bb, eS, av, eT, eU, eV, aw, bN, bO int32
	var ax, bP, bQ, ay, bR, bc, bd, be, bS, eW, az, bT, bf, eX, aA, bU int32
	var aB, aC, eY, bV, j, eZ, bW, e0, J, e1, bX, bY, bZ, e2, e3, e4 int32
	var aD, b0, b1, aE, b2, b3, b4, e5, c, e6, b5, e7, b6, e8, e9, V int32
	var bg, fa, b7, fb, b8, fc, fd, fe, ff, b9, ca, cb, fg, cc, fh, fi int32
	var W, X, cd, ce, bh, bi, cf, cg, C, t, aF, aG, ch, K, ci, cj int32
	var ck, cl, fj, cm, cn, fk, bj, fl, Y, co, cp, fm, fn, fo, fp, fq int32
	var cq, D, fr, cr, d, cs, ct, cu, cv, cw, cx, fs, bk, ft, Z, cy int32
	var cz, fu, fv, fw, fx, fy, cA, n, cB, fz, bl, fA, aa, cC, cD, fB int32
	var fC, fD, fE, fF, cE, k, cF, fG, fH, ab, ac, cG, cH, bm, bn, cI int32
	var cJ, E, u, aH, aI, cK, l, cL, cM, cN, cO, fI, bo, ad, cP, fJ int32
	var fK, fL, fM, bp, fN, fO, fP, fQ, cQ, fR, L, fS, cR, cS, fT, fU int32
	var bq, br, cT, cU, cV, cW, N, cX, cY, ae, o, cZ, c0, c1, c2, c3 int32
	var c4, fV, bs, fW, bt, fX, fY, fZ, f0, f1, f2, f3, F, f4, c5, c6 int32
	var f5, f6, bu, bv, c7, c8, c9, da, O, db, af, dc, e, dd, de, df int32
	var dg, dh, di, f7, dj, f8, bw, f9, ag, dk, dl, ga, gb, gc, gd, ge int32
	var dm, p, gf, gg, bx, by, dn, do, dp, dq, P, ah, dr, ds, G, dt int32
	var du, dv, dw, gh, aJ, dx, q, aK, dy, gi, dz, gj, dA, gk, dB, gl int32
	var bz, gm, ai, dC, dD, gn, gp, gq, dE, gr, dF, gs, gt, r, gu, gv int32
	var bA, bB, dG, dH, dI, dJ, aj, Q, dK, dL, R, dM, dN, dO, dP, dQ int32
	var H, dR, dS, gw, dT, gx, dU, gy, gz, dV, dW, dX, dY, s, v, w int32
	var S, dZ, aL, d0, d1, d2, d3, d4, d5, d6, d7, bC, d8, d9, ea, eb int32
	var ec, ak, al, am, an, ao, ed, bD, f, g, h, i, ee, ef, aM, eg int32
	var eh, ei, ej, ek, el, em, aN, aO, ap, aP, aQ, T, aR, aS, U, en int32
	var eo, ep, eq, er, es, aT, aU, aV, aW, aX, aY, et, eu, aZ, a0, a1 int32
	var I, a2, ev, ew, ex, x, y, z, A, ey, ez, eA, eB, eC, eD, eE int32
	var eF, B, a3, eG, eH, a4, eI, eJ, a5, eK, eL, aq int32
	var gA, gB int64
	var gC, eM, ar, gD, gE float64
	_, _, _ = eV, e1, e4
	as = 0
	eN = m.G0
	b = eN - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	bE = m.G1
	gA = *(*int64)(unsafe.Add(a, uint32(bE)+uint32(_consts[295])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(bE)+uint32(_consts[296])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gB
	if l3 == as {
		goto E
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a6 < 0 {
		goto k
	}
	if a6 == 0 {
		goto E
	}
	switch l2 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto av
	default:
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 13960
	e1 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ax
	}
	bX = J + 4913
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bX
	if l2 < 1 {
		goto az
	}
	bY = 3
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bY
	if l2 < 1 {
		goto aB
	}
	bZ = J + 21592
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bZ
	e2 = m.G15
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = m.Env.PyErr_Format(m, e3, J+102398, b)
	a = m.M
d:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aD == 0 {
		goto l
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < b0 {
		goto l
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = b1
	if b1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
l:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aE == 0 {
		goto m
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < b2 {
		goto m
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = b3
	if b3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
m:
	b4 = m.G1
	Fn3701(m, b4+13946, 557, b4+2189)
	a = m.M
	aq = 0
e:
	m.G0 = b + 96
	return aq
I:
	if c == 0 {
		goto aD
	}
	e6 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[300])))
	e7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(e7)+72))
	if b6 == 0 {
		goto aE
	}
	e8 = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, j, b5)
	a = m.M
	V = e8
aF:
	if V != 0 {
		goto aG
	}
	bg = 0
	f = bg
	g = bg
	h = 585
	i = bg
a:
	ee = m.G1
	Fn3701(m, ee+13946, h, ee+2189)
	a = m.M
	x = f
	y = g
	z = 0
	A = i
f:
	ey = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ey {
		goto J
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ez
	if ez != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	if x == 0 {
		goto n
	}
	eA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eA {
		goto n
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eB
	if eB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	if A == 0 {
		goto o
	}
	eC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eC {
		goto o
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eD
	if eD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
o:
	if y == 0 {
		B = z
		goto g
	}
	eE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eE {
		B = z
		goto g
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eF
	if eF != 0 {
		B = z
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	B = z
g:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a3 == 0 {
		goto p
	}
	eG = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eG {
		goto p
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eH
	if eH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
p:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a4 == 0 {
		goto q
	}
	eI = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eI {
		goto q
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eJ
	if eJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
q:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a5 == 0 {
		aq = B
		goto e
	}
	eK = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eK {
		aq = B
		goto e
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eL
	if eL != 0 {
		aq = B
		goto e
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	aq = B
	goto e
aH:
	e5 = m.Env.PyObject_GetAttr(m, j, bV)
	a = m.M
	c = e5
	goto I
h:
	eY = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[299])))
	j = *(*int32)(unsafe.Add(a, uint32(b)+80))
	eZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(eZ)+72))
	if bW == 0 {
		goto aH
	}
	e0 = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, j, bV)
	a = m.M
	c = e0
	goto I
E:
	switch l2 + -1 {
	case 0:
		bc = as
		bd = 0
		goto K
	case 1:
		bQ = as
		goto L
	case 2:
		goto aI
	default:
		goto aw
	}
k:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aw == 0 {
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bN {
		goto d
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = bO
	if bO != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	goto d
F:
	eO = m.G1
	bI = 0
	eP = Fn3786(m, l3, l1+l2<<2, b+64, b+80, l2, a6, eO+13960, bI)
	a = m.M
	if eP < bI {
		goto k
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bJ != 0 {
		ba = bJ
		goto aJ
	}
	eQ = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[297])))
	bK = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bK {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bK + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
	ba = at
aJ:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bL != 0 {
		bb = bL
		goto aL
	}
	eR = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[298])))
	bM = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bM {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bM + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = au
	bb = au
aL:
	if l2 != 0 {
		aB = bb
		aC = ba
		goto h
	}
	eS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if eS != 0 {
		aB = bb
		aC = ba
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = av + 13960
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = av + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av + 102944
	eT = m.G15
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = m.Env.PyErr_Format(m, eU, av+102398, b+32)
	a = m.M
	goto k
G:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bH = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < bH {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = bH + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a9
	goto F
H:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bG {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bG + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a8
	goto G
av:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bF {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bF + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a7
	goto H
K:
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	bS = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < bS {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = bS + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = be
	if bd != 0 {
		bf = bd
		goto aR
	}
	eW = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[297])))
	bT = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bT {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bT + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az
	bf = az
aR:
	if bc != 0 {
		aB = bc
		aC = bf
		goto h
	}
	eX = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[298])))
	bU = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bU {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bU + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aA
	aB = aA
	aC = bf
	goto h
L:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bR {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bR + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ay
	bc = bQ
	bd = ay
	goto K
aI:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bP {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bP + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ax
	bQ = ax
	goto L
ax:
	bX = J + 5666
	goto ay
az:
	bY = 1
	goto aA
aB:
	bZ = J + 102944
	goto aC
i:
	if I == 0 {
		goto r
	}
	ev = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ev {
		goto r
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ew
	if ew != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
r:
	ex = m.G1
	Fn3701(m, ex+13946, a2, ex+2189)
	a = m.M
	x = aZ
	y = a0
	z = 0
	A = a1
	goto f
M:
	et = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < et {
		aZ = aT
		a0 = aU
		a1 = aV
		I = aW
		a2 = aX
		goto i
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eu
	if eu != 0 {
		aZ = aT
		a0 = aU
		a1 = aV
		I = aW
		a2 = aX
		goto i
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	aZ = aT
	a0 = aU
	a1 = aV
	I = aW
	a2 = aX
	goto i
s:
	en = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < en {
		goto N
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eo
	if eo != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
N:
	if T == 0 {
		goto t
	}
	ep = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ep {
		goto t
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eq
	if eq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
t:
	if U == 0 {
		goto u
	}
	er = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < er {
		goto u
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = es
	if es != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
u:
	if aS == 0 {
		aZ = aN
		a0 = aO
		a1 = aP
		I = aQ
		a2 = aR
		goto i
	}
	aT = aN
	aU = aO
	aV = aP
	aW = aQ
	aX = aR
	aY = aS
	goto M
O:
	em = 0
	aN = eg
	aO = em
	ap = K
	aP = em
	aQ = eh
	T = ei
	aR = ej
	aS = ek
	U = el
	goto s
P:
	aM = 0
	eg = ef
	eh = aM
	ei = aM
	ej = 588
	ek = aM
	el = aM
	goto O
v:
	f = bD
	g = 0
	h = 589
	i = d
	goto a
b:
	ed = 0
	aN = ak
	aO = ed
	ap = n
	aP = d
	aQ = al
	T = ed
	aR = am
	aS = an
	U = ao
	goto s
Q:
	ec = 0
	ak = d9
	al = ea
	am = eb
	an = ec
	ao = ec
	goto b
R:
	d9 = d8
	ea = 0
	eb = 589
	goto Q
S:
	bC = 0
	aN = d2
	aO = d3
	ap = d4
	aP = d5
	aQ = d6
	T = bC
	aR = d7
	aS = bC
	U = bC
	goto s
j:
	S = Fn3827(m, s, aB, 0)
	a = m.M
	if S != 0 {
		goto aW
	}
	f = s
	g = v
	h = 593
	i = w
	goto a
T:
	fS = m.G5
	if L == 0 {
		ak = fS
		al = l
		am = ad
		an = k
		ao = bo
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cR {
		goto U
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cS
	if cS != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	fT = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fU = m.G28
	if fT == fU {
		goto aX
	}
	N = 0
	cX = b + 68
	cY = -2147483647
	ae = k
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	o = Fn3687(m, ae, cX, cY)
	a = m.M
	if N == 0 {
		goto w
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cZ {
		goto w
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c0
	if c0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
w:
	c1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c1 {
		goto V
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = c2
	if c2 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
V:
	c3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < c3 {
		goto W
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = c4
	if c4 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
W:
	fV = m.G5
	bs = 0
	if o == bs {
		d9 = fV
		ea = bs
		eb = ad
		goto Q
	}
	fW = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[303])))
	fX = m.G5
	if bt == fX {
		goto aZ
	}
	fY = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fZ = m.G22
	if fY != fZ {
		goto a0
	}
	gD = *(*float64)(unsafe.Add(a, uint32(o)+8))
	gE = *(*float64)(unsafe.Add(a, uint32(bt)+8))
	f0 = m.Env.PyFloat_FromDouble(m, base.F64_mul(gD, gE))
	a = m.M
	F = f0
X:
	f4 = m.G5
	if F != 0 {
		goto a1
	}
	ak = f4
	al = bs
	am = ad
	an = 0
	ao = o
	goto b
c:
	fR = m.Env.PyFloat_FromDouble(m, base.F64_sub(float64(1), ar))
	a = m.M
	L = fR
	goto T
aD:
	cQ = m.G1
	Fn3701(m, cQ+13946, 584, cQ+2189)
	a = m.M
	B = 0
	goto g
aE:
	e9 = m.Env.PyObject_GetAttr(m, j, b5)
	a = m.M
	V = e9
	goto aF
aG:
	fa = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[300])))
	fb = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(fb)+76))
	if b8 == 0 {
		goto a2
	}
	fc = m.G5
	fd = m.T0[b8].(func(*base.Module, int32, int32, int32) int32)(m, j, b7, fc)
	a = m.M
	b9 = fd
a3:
	ca = 0
	if ca <= b9 {
		goto a4
	}
	f = V
	g = ca
	h = 586
	i = 0
	goto a
a2:
	fe = m.G5
	ff = m.Env.PyObject_SetAttr(m, j, b7, fe)
	a = m.M
	b9 = ff
	goto a3
a4:
	cb = 0
	fg = m.G5
	if V != fg {
		s = V
		v = cb
		w = cb
		goto j
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cc {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cc + 1
a5:
	fh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fi = m.G28
	if fh == fi {
		goto a6
	}
	C = c
	t = 0
	aF = -2147483648
	aG = b + 68
x:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	K = Fn3687(m, C, aG, aF)
	a = m.M
	if t == ch {
		goto y
	}
	ci = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ci {
		goto y
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cj
	if cj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
y:
	ck = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ck {
		goto Y
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cl
	if cl != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Y:
	fj = m.G5
	if K != 0 {
		goto a7
	}
	cm = 0
	f = fj
	g = cm
	h = 588
	i = cm
	goto a
a6:
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cd {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cd + 1
a8:
	ce = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ce {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ce + 1
a9:
	bh = 1
	bi = b + 64
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cf {
		C = W
		t = X
		aF = bh
		aG = bi
		goto x
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cg
	if cg != 0 {
		C = W
		t = X
		aF = bh
		aG = bi
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	C = W
	t = X
	aF = bh
	aG = bi
	goto x
a7:
	cn = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[301])))
	bj = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[302])))
	fl = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, fk, bj, fl)
	a = m.M
	if Y == 0 {
		goto ba
	}
	co = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < co {
		D = Y
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = co + 1
	D = Y
Z:
	fr = m.G5
	cr = 0
	d = Fn3827(m, K, D, cr)
	a = m.M
	if d != 0 {
		goto bb
	}
	cs = 0
	eg = fr
	eh = cr
	ei = D
	ej = 588
	ek = cs
	el = cs
	goto O
ba:
	cp = m.Env.PyErr_Occurred(m)
	a = m.M
	if cp == 0 {
		goto bc
	}
	fm = m.G17
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = m.G5
	fp = m.Env.PyErr_GivenExceptionMatches(m, cp, fn)
	a = m.M
	if fp == 0 {
		ef = fo
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bc:
	fq = m.G5
	cq = Fn3704(m, bj)
	a = m.M
	if cq == 0 {
		ef = fq
		goto P
	}
	D = cq
	goto Z
bb:
	ct = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ct {
		goto aa
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cu
	if cu != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aa:
	cv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cv {
		goto ab
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cw
	if cw != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ab:
	cx = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[301])))
	bk = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[304])))
	ft = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, fs, bk, ft)
	a = m.M
	if Z == 0 {
		goto bd
	}
	cy = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cy {
		n = Z
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cy + 1
	n = Z
ac:
	cB = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[301])))
	bl = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[305])))
	fA = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, fz, bl, fA)
	a = m.M
	if aa == 0 {
		goto be
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cC {
		k = aa
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cC + 1
	k = aa
ad:
	cF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cF {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cF + 1
bf:
	fG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fH = m.G28
	if fG == fH {
		goto bg
	}
	E = c
	u = 0
	aH = b + 68
	aI = -2147483648
z:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	l = Fn3687(m, E, aH, aI)
	a = m.M
	if u == cK {
		goto A
	}
	cL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cL {
		goto A
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cM
	if cM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	cN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cN {
		goto ae
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cO
	if cO != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ae:
	fI = m.G5
	bo = 0
	ad = 589
	if l != 0 {
		goto bh
	}
	ak = fI
	al = 0
	am = ad
	an = k
	ao = bo
	goto b
bd:
	cz = m.Env.PyErr_Occurred(m)
	a = m.M
	if cz == 0 {
		goto bi
	}
	fu = m.G17
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = m.G5
	fx = m.Env.PyErr_GivenExceptionMatches(m, cz, fv)
	a = m.M
	if fx == 0 {
		bD = fw
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bi:
	fy = m.G5
	cA = Fn3704(m, bk)
	a = m.M
	if cA == 0 {
		bD = fy
		goto v
	}
	n = cA
	goto ac
be:
	cD = m.Env.PyErr_Occurred(m)
	a = m.M
	if cD == 0 {
		goto bj
	}
	fB = m.G17
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = m.G5
	fE = m.Env.PyErr_GivenExceptionMatches(m, cD, fC)
	a = m.M
	if fE == 0 {
		d8 = fD
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bj:
	fF = m.G5
	cE = Fn3704(m, bl)
	a = m.M
	if cE == 0 {
		d8 = fF
		goto R
	}
	k = cE
	goto ad
bg:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cG {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cG + 1
bk:
	cH = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cH {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cH + 1
bl:
	bm = 1
	bn = b + 64
	cI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cI {
		E = ab
		u = ac
		aH = bn
		aI = bm
		goto z
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cJ
	if cJ != 0 {
		E = ab
		u = ac
		aH = bn
		aI = bm
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	E = ab
	u = ac
	aH = bn
	aI = bm
	goto z
bh:
	cP = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fJ = m.G22
	fK = m.G1
	if cP == fJ {
		gC = *(*float64)(unsafe.Add(a, uint32(l)+8))
		ar = gC
		goto c
	}
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[298])))
	fM = m.G25
	if cP != fM {
		goto bm
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if bp&1 != 0 {
		ar = float64(0)
		goto c
	}
	if 15 < uint32(bp) {
		goto bn
	}
	fN = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ar = base.F64_convert_i32_s(fN * (1 - bp&2))
	goto c
bm:
	fQ = m.Env.PyNumber_Subtract(m, fL, l)
	a = m.M
	L = fQ
	goto T
bn:
	eM = m.Env.PyLong_AsDouble(m, l)
	a = m.M
	if base.F64_ne(eM, float64(-1)) != 0 {
		ar = eM
		goto c
	}
	fO = m.G5
	fP = m.Env.PyErr_Occurred(m)
	a = m.M
	if fP == 0 {
		ar = float64(-1)
		goto c
	}
	ak = fO
	al = l
	am = ad
	an = k
	ao = bo
	goto b
aX:
	bq = *(*int32)(unsafe.Add(a, uint32(k)+8))
	br = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cT {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cT + 1
bo:
	cU = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cU {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cU + 1
bp:
	cV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cV {
		goto af
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cW
	if cW != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
af:
	N = br
	cX = b + 64
	cY = 2
	ae = bq
	goto aY
aZ:
	f2 = m.G5
	f3 = m.Env.PyNumber_Multiply(m, f2, o)
	a = m.M
	F = f3
	goto X
a0:
	f1 = Fn3829(m, bt, o, 0)
	a = m.M
	F = f1
	goto X
a1:
	c5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c5 {
		goto ag
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c6
	if c6 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ag:
	f5 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f6 = m.G28
	if f5 == f6 {
		goto bq
	}
	O = 0
	db = b + 68
	af = n
	dc = -2147483647
br:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	e = Fn3687(m, af, db, dc)
	a = m.M
	if O == 0 {
		goto B
	}
	dd = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dd {
		goto B
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = de
	if de != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
B:
	df = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < df {
		goto ah
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dg
	if dg != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ah:
	dh = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dh {
		goto ai
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = di
	if di != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ai:
	f7 = m.G5
	if e == 0 {
		bD = f7
		goto v
	}
	dj = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[301])))
	bw = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[306])))
	f9 = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, f8, bw, f9)
	a = m.M
	if ag == 0 {
		goto bs
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dk {
		p = ag
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dk + 1
	p = ag
aj:
	gf = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gg = m.G28
	if gf == gg {
		goto bt
	}
	P = 0
	ah = p
	dr = b + 68
	ds = -2147483647
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	G = Fn3687(m, ah, dr, ds)
	a = m.M
	if P == 0 {
		goto C
	}
	dt = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dt {
		goto C
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = du
	if du != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
C:
	dv = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dv {
		goto ak
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dw
	if dw != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ak:
	gh = m.G5
	aJ = 590
	if G == 0 {
		f = gh
		g = e
		h = aJ
		i = d
		goto a
	}
	dx = 0
	q = Fn3827(m, G, e, dx)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(G)))
	if q == dx {
		goto bv
	}
	if 1073741823 < aK {
		goto al
	}
	dy = aK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dy
	if dy != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
al:
	gi = m.G5
	dz = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < dz {
		goto am
	}
	gj = m.G5
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = dA
	if dA != 0 {
		goto am
	}
	gk = m.G5
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
am:
	dB = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[301])))
	bz = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[307])))
	gm = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, gl, bz, gm)
	a = m.M
	if ai == 0 {
		goto bw
	}
	dC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dC {
		r = ai
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dC + 1
	r = ai
an:
	gu = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gv = m.G28
	if gu == gv {
		goto bx
	}
	aj = r
	Q = 0
	dK = b + 68
	dL = -2147483647
by:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	R = Fn3687(m, aj, dK, dL)
	a = m.M
	if Q == 0 {
		goto D
	}
	dM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dM {
		goto D
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dN
	if dN != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
D:
	dO = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dO {
		goto ao
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dP
	if dP != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ao:
	if R != 0 {
		goto bz
	}
	f = q
	g = e
	h = 591
	i = d
	goto a
bq:
	bu = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(n)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < c7 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = c7 + 1
bA:
	c8 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < c8 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = c8 + 1
bB:
	c9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c9 {
		goto ap
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = da
	if da != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ap:
	O = bv
	db = b + 64
	af = bu
	dc = 2
	goto br
bs:
	dl = m.Env.PyErr_Occurred(m)
	a = m.M
	if dl == 0 {
		goto aq
	}
	ga = m.G17
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = m.G5
	gd = m.Env.PyErr_GivenExceptionMatches(m, dl, gb)
	a = m.M
	if gd != 0 {
		goto bC
	}
	f = gc
	g = e
	h = 590
	i = d
	goto a
aq:
	ge = m.G5
	dm = Fn3704(m, bw)
	a = m.M
	if dm != 0 {
		p = dm
		goto aj
	}
	f = ge
	g = e
	h = 590
	i = d
	goto a
bC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aq
bt:
	bx = *(*int32)(unsafe.Add(a, uint32(p)+8))
	by = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dn {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = dn + 1
bD:
	do = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < do {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = do + 1
bE:
	dp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dp {
		goto ar
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dq
	if dq != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ar:
	P = by
	ah = bx
	dr = b + 64
	ds = 2
	goto bu
bv:
	gr = m.G5
	if 1073741823 < aK {
		f = gr
		g = e
		h = aJ
		i = d
		goto a
	}
	dF = aK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dF
	gs = m.G5
	if dF != 0 {
		f = gs
		g = e
		h = aJ
		i = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	gt = m.G5
	f = gt
	g = e
	h = aJ
	i = d
	goto a
bw:
	dD = m.Env.PyErr_Occurred(m)
	a = m.M
	if dD == 0 {
		goto as
	}
	gn = m.G17
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = m.Env.PyErr_GivenExceptionMatches(m, dD, gp)
	a = m.M
	if gq != 0 {
		goto bF
	}
	f = q
	g = e
	h = 591
	i = d
	goto a
as:
	dE = Fn3704(m, bz)
	a = m.M
	if dE != 0 {
		r = dE
		goto an
	}
	f = q
	g = e
	h = 591
	i = d
	goto a
bF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto as
bx:
	bA = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < dG {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = dG + 1
bG:
	dH = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dH {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = dH + 1
bH:
	dI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dI {
		goto at
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dJ
	if dJ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
at:
	aj = bA
	Q = bB
	dK = b + 64
	dL = 2
	goto by
bz:
	dQ = 0
	H = Fn3827(m, R, e, dQ)
	a = m.M
	if H == 0 {
		aT = q
		aU = e
		aV = d
		aW = dQ
		aX = 591
		aY = R
		goto M
	}
	dR = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dR {
		goto au
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dS
	if dS != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
au:
	gw = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[300])))
	gx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(gx)+76))
	if dU == 0 {
		goto bI
	}
	gy = m.T0[dU].(func(*base.Module, int32, int32, int32) int32)(m, j, dT, H)
	a = m.M
	dV = gy
bJ:
	dW = 0
	if dW <= dV {
		goto bK
	}
	d2 = q
	d3 = e
	d4 = H
	d5 = d
	d6 = dW
	d7 = 591
	goto S
bI:
	gz = m.Env.PyObject_SetAttr(m, j, dT, H)
	a = m.M
	dV = gz
	goto bJ
bK:
	dX = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dX {
		s = q
		v = e
		w = d
		goto j
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dY
	if dY != 0 {
		s = q
		v = e
		w = d
		goto j
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	s = q
	v = e
	w = d
	goto j
aW:
	dZ = 0
	aL = Fn3798(m, aC, S, dZ)
	a = m.M
	if aL == 0 {
		d2 = s
		d3 = v
		d4 = S
		d5 = w
		d6 = dZ
		d7 = 593
		goto S
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < d0 {
		x = s
		y = v
		z = aL
		A = w
		goto f
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d1
	if d1 != 0 {
		x = s
		y = v
		z = aL
		A = w
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	x = s
	y = v
	z = aL
	A = w
	goto f
}
func Fn6840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bs, ex, b, bt, az, bu, aR, bv, aS, bw, aT, bx, ey, ez, aU, by int32
	var aV, bz, aW, bA, aA, eA, eB, eC, eD, eE, bB, bC, aX, aY, eF, aZ int32
	var a0, L, N, eG, eH, eI, eJ, bD, bE, aB, z, aC, a1, bF, eK, bG int32
	var bH, ac, eL, eM, bI, bJ, bK, bL, bM, e, bN, bO, eN, aD, eO, bP int32
	var eP, bQ, eQ, eR, h, a2, v, bR, bS, aE, bT, eS, bU, bV, A, eT int32
	var eU, bW, bX, bY, bZ, r, b0, b1, b2, eV, ad, eW, eX, eY, eZ, e0 int32
	var g, b3, b4, b5, b6, b7, b8, e1, e2, a3, b9, e3, e4, e5, e6, ca int32
	var ae, cb, cc, cd, ce, a4, e7, e8, O, cf, cg, e9, fa, d, a5, ch int32
	var ci, c, cj, fb, a6, fc, af, ck, cl, fd, fe, ff, cm, s, fg, cn int32
	var fh, co, fi, fj, i, a7, cp, cq, fk, cr, a8, fl, cs, fm, fn, P int32
	var ct, fo, fp, a9, ba, cu, cv, cw, cx, cy, ag, Q, cz, R, cA, cB int32
	var cC, cD, cE, cF, fq, fr, fs, cG, cH, ft, cI, bb, fu, cJ, fv, fw int32
	var B, fx, fy, fz, cK, cL, cM, fA, bc, fB, ah, cN, cO, fC, fD, fE int32
	var cP, t, fF, cQ, fG, cR, fH, fI, j, cS, cT, fJ, cU, bd, fK, cV int32
	var fL, fM, S, ai, aj, ak, al, am, cW, cX, fN, fO, be, bf, cY, cZ int32
	var c0, c1, c2, an, T, c3, U, c4, c5, c6, c7, c8, c9, fP, fQ, fR int32
	var da, db, dc, fS, fT, fU, fV, fW, fX, dd, fY, de, df, dg, dh, bg int32
	var di, dj, bh, dk, dl, dm, dn, fZ, C, do, f0, f1, f2, dp, dq, f3 int32
	var dr, ds, dt, du, bi, dv, dw, bj, dx, dy, dz, dA, f4, D, f5, f6 int32
	var f7, dB, dC, dD, f8, bk, f9, ao, dE, dF, ga, gb, gc, dG, u, gd int32
	var dH, ge, dI, gf, gg, f, dJ, dK, dL, ap, k, gh, dM, gi, dN, gj int32
	var gk, dO, gl, gm, gn, gp, dP, aF, dQ, dR, dS, dT, V, W, X, Y int32
	var dU, bl, l, n, o, p, q, dV, dW, aq, ar, as, at, dX, dY, dZ int32
	var d0, Z, aa, ab, aG, aH, aI, aJ, d1, w, E, x, au, av, aw, d2 int32
	var d3, d4, d5, d6, d7, bm, bn, d8, d9, ea, bo, eb, F, G, H, ec int32
	var ed, I, J, ee, ef, bp, bq, eg, K, y, eh, ei, aK, ej, ek, aL int32
	var el, em, aM, en, eo, ax, aN, gq, gr, gs, aO, ep, eq, aP, er, es int32
	var aQ, et, eu, ev, ay int32
	var gt, gu, ew, br int64
	_, _, _, _, _ = eC, eL, eT, e8, gs
	bs = 0
	ex = m.G0
	b = ex - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	bt = m.G1
	gt = *(*int64)(unsafe.Add(a, uint32(bt)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(bt)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gu
	if l3 == bs {
		goto A
	}
	az = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if az < 0 {
		goto e
	}
	if az == 0 {
		goto A
	}
	bu = l1 + l2<<2
	switch l2 {
	case 0:
		goto ao
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto ap
	default:
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aA + 42179
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aA + 21592
	eA = m.G15
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_Format(m, eB, aA+102398, b)
	a = m.M
f:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aP == 0 {
		goto m
	}
	er = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < er {
		goto m
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = es
	if es != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
m:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aQ == 0 {
		goto n
	}
	et = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < et {
		goto n
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eu
	if eu != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
n:
	ev = m.G1
	Fn6706(m, ev+42129, 199, ev+1201)
	a = m.M
	ay = 0
g:
	m.G0 = b + 96
	return ay
e:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aO == 0 {
		goto f
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ep {
		goto f
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eq
	if eq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aN + 42179
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aN + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aN + 21592
	gq = m.G15
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = m.Env.PyErr_Format(m, gr, aN+102398, b+32)
	a = m.M
	goto e
ar:
	ax = N + 2
	goto c
as:
	ax = N + 3
	goto c
at:
	ax = l2 + aY
	goto c
h:
	bE = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[310])))
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[311])))
	if bF < 1 {
		goto D
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	if eK != 16 {
		goto D
	}
	bG = m.G1
	bH = bF + -1
	*(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[311]))) = bH
	ac = *(*int32)(unsafe.Add(a, uint32(bG+920100+bH<<2)+972))
	ew = 0
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = ew
	*(*int64)(unsafe.Add(a, uint32(ac))) = ew
	eL = m.Env.PyObject_Init(m, ac, aB)
	a = m.M
	m.Env.PyObject_GC_Track(m, ac)
	a = m.M
	e = ac
au:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a1
	bN = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bN {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bN + 1
av:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aC
	bO = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bO {
		aD = aC
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bO + 1
	eN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aD = eN
aw:
	eO = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[312])))
	eP = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(eP)+72))
	if bQ == 0 {
		goto ax
	}
	eQ = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, aD, bP)
	a = m.M
	h = eQ
ay:
	if h != 0 {
		goto az
	}
	bp = 207
	bq = e
E:
	eg = m.G1
	Fn6706(m, eg+42129, bp, eg+1201)
	a = m.M
	K = bq
	y = 0
i:
	eh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eh {
		goto F
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ei
	if ei != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
F:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aK == 0 {
		goto o
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ej {
		goto o
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ek
	if ek != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
o:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aL == 0 {
		goto p
	}
	el = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < el {
		goto p
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = em
	if em != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
p:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aM == 0 {
		ay = y
		goto g
	}
	en = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < en {
		ay = y
		goto g
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eo
	if eo != 0 {
		ay = y
		goto g
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	ay = y
	goto g
G:
	bB = 3
	bC = l2 & bB
	if bC == bB {
		a0 = l2
		goto aA
	}
	aX = b + 80 + l2<<2
	aY = 0
aB:
	eF = *(*int32)(unsafe.Add(a, uint32(aX)))
	if eF == 0 {
		goto at
	}
	aZ = aY + 1
	if bC^aZ != 3 {
		aX = aX + 4
		aY = aZ
		goto aB
	}
	a0 = l2 + aZ
aA:
	if uint32(l2) < 3 {
		goto h
	}
	L = b + 80 + a0<<2
	N = a0
aC:
	eG = *(*int32)(unsafe.Add(a, uint32(L)))
	if eG == 0 {
		ax = N
		goto c
	}
	eH = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if eH != 0 {
		goto aD
	}
	ax = N + 1
	goto c
ao:
	eD = m.G1
	eE = Fn6815(m, l3, bu, b+64, b+80, l2, az, eD+42179)
	a = m.M
	if eE < 0 {
		goto e
	}
	goto G
A:
	if l2 != 3 {
		goto aq
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < by {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = by + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bz {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bz + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bA {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bA + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aW
	goto h
B:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	bx = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bx {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bx + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aT
	ey = m.G1
	ez = Fn6815(m, l3, bu, b+64, b+80, l2, az, ey+42179)
	a = m.M
	if ez < 0 {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto G
C:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bw {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bw + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aS
	goto B
ap:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bv {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bv + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aR
	goto C
aD:
	eI = *(*int32)(unsafe.Add(a, uint32(L+8)))
	if eI == 0 {
		goto ar
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(L+12)))
	if eJ == 0 {
		goto as
	}
	bD = N + 4
	if bD != 3 {
		L = L + 16
		N = bD
		goto aC
	}
	goto h
D:
	eM = *(*int32)(unsafe.Add(a, uint32(aB)+152))
	bI = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, aB, 0)
	a = m.M
	if bI != 0 {
		e = bI
		goto au
	}
	bJ = 199
	bK = m.G5
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < bL {
		bp = bJ
		bq = bK
		goto E
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = bL + 1
	bp = bJ
	bq = bM
	goto E
ax:
	eR = m.Env.PyObject_GetAttr(m, aD, bP)
	a = m.M
	h = eR
	goto ay
az:
	a2 = 0
	v = m.Env.PyList_New(m, a2)
	a = m.M
	if v != 0 {
		goto aK
	}
	bR = 0
	ai = bR
	aj = h
	ak = bR
	al = a2
	am = 207
H:
	cW = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cW {
		V = ai
		W = ak
		X = al
		Y = am
		goto j
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cX
	if cX != 0 {
		V = ai
		W = ak
		X = al
		Y = am
		goto j
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	V = ai
	W = ak
	X = al
	Y = am
j:
	dU = 0
	if V != 0 {
		l = V
		n = dU
		o = W
		p = X
		q = Y
		goto a
	}
	aq = dU
	ar = W
	as = X
	at = Y
q:
	if as == 0 {
		bm = aq
		bn = ar
		d8 = at
		goto aL
	}
	dX = 0
	w = dX
	E = as
	x = dX
	au = aq
	av = ar
	aw = at
k:
	d2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d2 {
		goto I
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d3
	if d3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
I:
	if w == 0 {
		goto r
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d4 {
		goto r
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d5
	if d5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	if x == 0 {
		goto s
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < d6 {
		goto s
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d7
	if d7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
s:
	bm = au
	bn = av
	d8 = aw
aL:
	d9 = m.G1
	Fn6706(m, d9+42129, d8, d9+1201)
	a = m.M
	ea = 0
	if bn != 0 {
		F = bm
		G = ea
		H = bn
		goto d
	}
	I = bm
	J = ea
t:
	if I == 0 {
		K = e
		y = J
		goto i
	}
	ee = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ee {
		K = e
		y = J
		goto i
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ef
	if ef != 0 {
		K = e
		y = J
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	K = e
	y = J
	goto i
d:
	ec = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ec {
		I = F
		J = G
		goto t
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ed
	if ed != 0 {
		I = F
		J = G
		goto t
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	I = F
	J = G
	goto t
u:
	eb = m.G1
	Fn6706(m, eb+42129, bo, eb+1201)
	a = m.M
	F = c
	G = 0
	H = d
	goto d
l:
	d1 = 0
	w = d1
	E = aG
	x = d1
	au = aH
	av = aI
	aw = aJ
	goto k
b:
	aG = Z
	aH = 0
	aI = aa
	aJ = ab
	goto l
J:
	Z = c
	aa = d
	ab = 213
	goto b
K:
	d0 = 0
	w = dY
	E = c
	x = d0
	au = d0
	av = d
	aw = dZ
	goto k
a:
	dV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dV {
		aq = n
		ar = o
		as = p
		at = q
		goto q
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dW
	if dW != 0 {
		aq = n
		ar = o
		as = p
		at = q
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	aq = n
	ar = o
	as = p
	at = q
	goto q
v:
	l = bl
	n = 0
	o = d
	p = c
	q = 213
	goto a
w:
	Z = c
	aa = d
	ab = 217
	goto b
aM:
	fN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fO = m.G28
	if fN == fO {
		goto aN
	}
	c2 = b + 68
	an = j
	T = 0
	c3 = -2147483647
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	U = Fn6733(m, an, c2, c3)
	a = m.M
	if T == 0 {
		goto x
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c4 {
		goto x
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c5
	if c5 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
x:
	c6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c6 {
		goto L
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = c7
	if c7 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
L:
	c8 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c8 {
		goto M
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c9
	if c9 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
M:
	if U == 0 {
		goto w
	}
	fP = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[313])))
	fR = m.Env.PyDict_SetItem(m, c, fQ, U)
	a = m.M
	if fR < 0 {
		bl = U
		goto v
	}
	da = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < da {
		goto N
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = db
	if db != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
N:
	dc = 0
	fS = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[312])))
	fU = m.Env.PyDict_SetItem(m, c, fT, d)
	a = m.M
	if dc <= fU {
		goto aP
	}
	aG = c
	aH = dc
	aI = d
	aJ = 213
	goto l
aK:
	bS = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[314])))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[315])))
	if bT < 1 {
		goto O
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	if eS != 28 {
		goto O
	}
	bU = m.G1
	bV = bT + -1
	*(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[315]))) = bV
	A = *(*int32)(unsafe.Add(a, uint32(bU+920100+bV<<2)+1008))
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = 0
	br = 0
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = br
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = br
	*(*int64)(unsafe.Add(a, uint32(A))) = br
	eT = m.Env.PyObject_Init(m, A, aE)
	a = m.M
	m.Env.PyObject_GC_Track(m, A)
	a = m.M
	r = A
aQ:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = e
	b0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b0 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = h
	b1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b1 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = b1 + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = v
	b2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b2 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = b2 + 1
aT:
	eV = m.G2
	ad = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[316])))
	eX = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[317])))
	eY = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[318])))
	eZ = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[319])))
	e0 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[320])))
	g = Fn6822(m, eW, eV+3632, eX, r, eY, eZ, e0)
	a = m.M
	if g == 0 {
		ae = r
		goto y
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b3 {
		goto P
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b4
	if b4 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
P:
	b5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b5 {
		goto Q
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b6
	if b6 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	b7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b7 {
		goto R
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b8
	if b8 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
R:
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+60)))
	e2 = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+60)) = uint8(e2)
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a3
	if e1 == a3 {
		goto aU
	}
	b9 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[321])))
	e4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e5 = m.G35
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	if e4 == e3 {
		goto aV
	}
	ca = 45484
aW:
	m.Env.PyErr_SetString(m, e6, b9+ca)
	a = m.M
	Z = g
	aa = a3
	ab = 200
	goto b
aU:
	a4 = 0
	e7 = m.G5
	e8 = Fn6724(m, g, e7, b+64, a4)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(g)+60)) = uint8(a4)
	O = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if O != 0 {
		goto aX
	}
	Z = g
	aa = a4
	ab = 200
	goto b
y:
	cb = 201
	cc = m.G1
	Fn6706(m, cc+25070, cb, cc+1201)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cd {
		goto S
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ce
	if ce != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
S:
	ai = v
	aj = h
	ak = 0
	al = a2
	am = cb
	goto H
O:
	eU = *(*int32)(unsafe.Add(a, uint32(aE)+152))
	bW = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, aE, 0)
	a = m.M
	if bW != 0 {
		r = bW
		goto aQ
	}
	bX = m.G5
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < bY {
		ae = bX
		goto y
	}
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bZ))) = bY + 1
	ae = bZ
	goto y
aV:
	ca = 45512
	goto aW
aX:
	cf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cf {
		goto T
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cg
	if cg != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
T:
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[322])))
	d = m.Env.PyUnicode_Join(m, fa, O)
	a = m.M
	if d == 0 {
		a5 = 0
		l = O
		n = a5
		o = a5
		p = a5
		q = 200
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ch {
		goto U
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ci
	if ci != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
U:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		bo = 213
		goto u
	}
	cj = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[323])))
	a6 = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[324])))
	fc = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, fb, a6, fc)
	a = m.M
	if af == 0 {
		goto aY
	}
	ck = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ck {
		s = af
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = ck + 1
	s = af
V:
	fg = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[325])))
	fh = *(*int32)(unsafe.Add(a, uint32(s)+4))
	co = *(*int32)(unsafe.Add(a, uint32(fh)+72))
	if co == 0 {
		goto aZ
	}
	fi = m.T0[co].(func(*base.Module, int32, int32) int32)(m, s, cn)
	a = m.M
	i = fi
a0:
	a7 = 213
	if i == 0 {
		dY = s
		dZ = a7
		goto K
	}
	cp = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cp {
		goto W
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cq
	if cq != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
W:
	fk = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[326])))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	fl = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(fl)+72))
	if cs == 0 {
		goto a1
	}
	fm = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, a8, cr)
	a = m.M
	P = fm
a2:
	if P != 0 {
		goto a3
	}
	ct = 0
	w = ct
	E = c
	x = i
	au = ct
	av = d
	aw = a7
	goto k
aY:
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto a4
	}
	fd = m.G17
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = m.Env.PyErr_GivenExceptionMatches(m, cl, fe)
	a = m.M
	if ff == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a4:
	cm = Fn6749(m, a6)
	a = m.M
	if cm == 0 {
		goto J
	}
	s = cm
	goto V
aZ:
	fj = m.Env.PyObject_GetAttr(m, s, cn)
	a = m.M
	i = fj
	goto a0
a1:
	fn = m.Env.PyObject_GetAttr(m, a8, cr)
	a = m.M
	P = fn
	goto a2
a3:
	fo = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fp = m.G28
	if fo == fp {
		goto a5
	}
	cy = b + 68
	ag = i
	Q = 0
	cz = -2147483647
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	R = Fn6733(m, ag, cy, cz)
	a = m.M
	if Q == 0 {
		goto z
	}
	cA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cA {
		goto z
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cB
	if cB != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
z:
	cC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cC {
		goto X
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cD
	if cD != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
X:
	cE = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cE {
		goto Y
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cF
	if cF != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
Y:
	if R == 0 {
		Z = c
		aa = d
		ab = a7
		goto b
	}
	fq = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[327])))
	fs = m.Env.PyDict_SetItem(m, c, fr, R)
	a = m.M
	if fs < 0 {
		bl = R
		goto v
	}
	cG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cG {
		goto Z
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cH
	if cH != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Z:
	ft = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[328])))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	fu = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(fu)+72))
	if cJ == 0 {
		goto a7
	}
	fv = m.T0[cJ].(func(*base.Module, int32, int32) int32)(m, bb, cI)
	a = m.M
	B = fv
a8:
	if B != 0 {
		goto a9
	}
	Z = c
	aa = d
	ab = 214
	goto b
a5:
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cu {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cu + 1
ba:
	cv = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cv {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cv + 1
bb:
	cw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cw {
		goto aa
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cx
	if cx != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aa:
	cy = b + 64
	ag = a9
	Q = ba
	cz = 2
	goto a6
a7:
	fw = m.Env.PyObject_GetAttr(m, bb, cI)
	a = m.M
	B = fw
	goto a8
a9:
	fx = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[329])))
	fz = m.Env.PyDict_SetItem(m, c, fy, B)
	a = m.M
	if fz < 0 {
		bl = B
		goto v
	}
	cK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cK {
		goto ab
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cL
	if cL != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ab:
	cM = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[323])))
	bc = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[324])))
	fB = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, fA, bc, fB)
	a = m.M
	if ah == 0 {
		goto bc
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cN {
		t = ah
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cN + 1
	t = ah
ac:
	fF = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[325])))
	fG = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(fG)+72))
	if cR == 0 {
		goto bd
	}
	fH = m.T0[cR].(func(*base.Module, int32, int32) int32)(m, t, cQ)
	a = m.M
	j = fH
be:
	if j != 0 {
		goto bf
	}
	dY = t
	dZ = 217
	goto K
bc:
	cO = m.Env.PyErr_Occurred(m)
	a = m.M
	if cO == 0 {
		goto bg
	}
	fC = m.G17
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_GivenExceptionMatches(m, cO, fD)
	a = m.M
	if fE == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	cP = Fn6749(m, bc)
	a = m.M
	if cP == 0 {
		goto w
	}
	t = cP
	goto ac
bd:
	fI = m.Env.PyObject_GetAttr(m, t, cQ)
	a = m.M
	j = fI
	goto be
bf:
	cS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cS {
		goto ad
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cT
	if cT != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ad:
	fJ = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[330])))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	fK = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(fK)+72))
	if cV == 0 {
		goto bh
	}
	fL = m.T0[cV].(func(*base.Module, int32, int32) int32)(m, bd, cU)
	a = m.M
	S = fL
bi:
	if S != 0 {
		goto aM
	}
	ai = 0
	aj = j
	ak = d
	al = c
	am = 217
	goto H
bh:
	fM = m.Env.PyObject_GetAttr(m, bd, cU)
	a = m.M
	S = fM
	goto bi
aN:
	be = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cY {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cY + 1
bj:
	cZ = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cZ {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cZ + 1
bk:
	c0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c0 {
		goto ae
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c1
	if c1 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ae:
	c2 = b + 64
	an = be
	T = bf
	c3 = 2
	goto aO
aP:
	fV = m.G5
	fW = m.G24
	fX = m.G23
	dd = base.B2i32(z == fX) | (base.B2i32(z == fW) | base.B2i32(z == fV))
	if dd != 1 {
		goto bl
	}
	fY = m.G23
	dg = base.B2i32(z == fY)
bm:
	if dg == 0 {
		goto bn
	}
	dh = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[331])))
	di = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741824 <= di {
		C = bg
		goto af
	}
	dl = bg
	dm = di
	dn = dh + 920612
bo:
	*(*int32)(unsafe.Add(a, uint32(dl))) = dm + 1
	fZ = *(*int32)(unsafe.Add(a, uint32(dn)))
	C = fZ
af:
	do = 213
	f0 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[331])))
	f2 = m.Env.PyDict_SetItem(m, c, f1, C)
	a = m.M
	if 0 <= f2 {
		goto bp
	}
	V = C
	W = d
	X = c
	Y = do
	goto j
bl:
	de = 0
	df = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if de <= df {
		dg = df
		goto bm
	}
	aG = c
	aH = de
	aI = d
	aJ = 219
	goto l
bn:
	dj = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[322])))
	dk = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < dk {
		C = bh
		goto af
	}
	dl = bh
	dm = dk
	dn = dj + 920288
	goto bo
bp:
	dp = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dp {
		goto ag
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dq
	if dq != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ag:
	if dd == 0 {
		goto bq
	}
	f3 = m.G23
	dt = base.B2i32(z == f3)
br:
	if dt == 0 {
		goto bs
	}
	du = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[332])))
	dv = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741824 <= dv {
		D = bi
		goto ah
	}
	dy = bi
	dz = dv
	dA = du + 920332
bt:
	*(*int32)(unsafe.Add(a, uint32(dy))) = dz + 1
	f4 = *(*int32)(unsafe.Add(a, uint32(dA)))
	D = f4
ah:
	f5 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[333])))
	f7 = m.Env.PyDict_SetItem(m, c, f6, D)
	a = m.M
	if 0 <= f7 {
		goto bu
	}
	V = D
	W = d
	X = c
	Y = do
	goto j
bq:
	dr = 0
	ds = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if dr <= ds {
		dt = ds
		goto br
	}
	aG = c
	aH = dr
	aI = d
	aJ = 220
	goto l
bs:
	dw = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[334])))
	dx = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dx {
		D = bj
		goto ah
	}
	dy = bj
	dz = dx
	dA = dw + 920324
	goto bt
bu:
	dB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dB {
		goto ai
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dC
	if dC != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ai:
	dD = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[323])))
	bk = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[335])))
	f9 = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, f8, bk, f9)
	a = m.M
	if ao == 0 {
		goto bv
	}
	dE = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dE {
		u = ao
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dE + 1
	u = ao
aj:
	gd = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[336])))
	ge = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(ge)+72))
	if dI == 0 {
		goto bw
	}
	gf = m.T0[dI].(func(*base.Module, int32, int32) int32)(m, u, dH)
	a = m.M
	f = gf
bx:
	if f != 0 {
		goto by
	}
	dJ = 0
	w = dJ
	E = u
	x = dJ
	au = c
	av = d
	aw = 222
	goto k
bv:
	dF = m.Env.PyErr_Occurred(m)
	a = m.M
	if dF == 0 {
		goto ak
	}
	ga = m.G17
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = m.Env.PyErr_GivenExceptionMatches(m, dF, gb)
	a = m.M
	if gc != 0 {
		goto bz
	}
	bo = 222
	goto u
ak:
	dG = Fn6749(m, bk)
	a = m.M
	if dG != 0 {
		u = dG
		goto aj
	}
	bo = 222
	goto u
bz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
bw:
	gg = m.Env.PyObject_GetAttr(m, u, dH)
	a = m.M
	f = gg
	goto bx
by:
	dK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dK {
		goto al
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dL
	if dL != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
al:
	ap = 222
	k = m.Env.PyDict_Copy(m, c)
	a = m.M
	if k == 0 {
		l = f
		n = c
		o = d
		p = 0
		q = ap
		goto a
	}
	gh = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[337])))
	gi = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(gi)+64))
	if dN == 0 {
		goto bA
	}
	gj = m.G1
	gk = m.Env.Py_EnterRecursiveCall(m, gj+10679)
	a = m.M
	if gk != 0 {
		l = f
		n = c
		o = d
		p = k
		q = ap
		goto a
	}
	dO = m.T0[dN].(func(*base.Module, int32, int32, int32) int32)(m, f, dM, k)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dO != 0 {
		aF = dO
		goto am
	}
	gl = m.Env.PyErr_Occurred(m)
	a = m.M
	if gl != 0 {
		l = f
		n = c
		o = d
		p = k
		q = ap
		goto a
	}
	gm = m.G1
	gn = m.G16
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	m.Env.PyErr_SetString(m, gp, gm+42561)
	a = m.M
	l = f
	n = c
	o = d
	p = k
	q = ap
	goto a
am:
	dQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dQ {
		goto an
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dR
	if dR != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
an:
	dS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dS {
		F = c
		G = aF
		H = d
		goto d
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dT
	if dT != 0 {
		F = c
		G = aF
		H = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	F = c
	G = aF
	H = d
	goto d
bA:
	dP = m.Env.PyObject_Call(m, f, dM, k)
	a = m.M
	if dP == 0 {
		l = f
		n = c
		o = d
		p = k
		q = ap
		goto a
	}
	aF = dP
	goto am
}
func Fn8381(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eJ, b, bU, eK, aQ, bV, bo, bW, bp, bX, bq, eL, eM, br, bY, bs int32
	var bZ, aR, eN, eO, eP, bt, eQ, eR, b0, bu, bv, b1, eS, b2, b3, bw int32
	var I, J, eT, eU, eV, eW, b4, p, n, b5, b6, eX, eY, b7, eZ, e0 int32
	var e1, j, e2, al, e3, e4, bx, e5, e6, e7, q, e8, e9, fa, fb, fc int32
	var by, b8, b9, ca, cb, cc, fd, am, cd, ce, cf, cg, ch, fe, bz, ff int32
	var an, ci, cj, fg, fh, fi, ck, bA, t, fj, fk, aS, aT, cl, cm, cn int32
	var co, K, ao, cp, cq, cr, e, cs, ct, bB, cu, cv, cw, cx, fl, cy int32
	var fm, cz, fn, fo, k, cA, fp, fq, c, cB, bC, cC, cD, cE, bD, fr int32
	var fs, ft, fu, cF, cG, cH, cI, bE, fv, fw, d, cJ, cK, cL, fx, cM int32
	var fy, fz, fA, fB, cN, fC, fD, cO, fE, cP, cQ, cR, cS, D, cT, cU int32
	var fF, fG, bF, bG, cV, cW, fH, aU, aV, ap, bH, bI, r, cX, cY, L int32
	var f, g, bJ, fI, u, cZ, c0, c1, aq, c2, c3, c4, fJ, c5, fK, c6 int32
	var fL, fM, o, bK, c7, c8, c9, da, fN, fO, fP, fQ, l, db, dc, dd int32
	var de, fR, fS, N, df, bL, dg, dh, di, dj, fT, dk, dl, dm, dn, do int32
	var dp, bM, ar, dq, fU, fV, as, dr, ds, dt, du, dv, aW, fW, h, dw int32
	var dx, dy, dz, fX, fY, bN, aX, dA, dB, dC, dD, i, fZ, dE, f0, dF int32
	var f1, f2, E, bO, dG, f3, f4, f5, dH, dI, dJ, f6, f7, f8, f9, ga int32
	var v, dK, dL, dM, dN, gb, dO, gc, dP, gd, ge, aY, dQ, dR, dS, aZ int32
	var dT, dU, O, P, dV, gf, bP, gg, at, dW, dX, gh, gi, gj, dY, s int32
	var gk, dZ, gl, d0, gm, gn, au, d1, d2, d3, d4, d5, a0, d6, d7, bQ int32
	var a1, av, a2, aw, Q, R, S, T, U, V, W, X, Y, d8, ax, F int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, d9, ea, eb, bR, Z, aa, ab int32
	var ac, a3, a4, a5, a6, a7, bS, ad, ae, af, ag, ah, ai, aj, ak, ec int32
	var aH, aI, aJ, aK, aL, aM, a8, aN, G, H, a9, ed, ee, ba, ef, eg int32
	var eh, ei, ej, ek, el, bT, bb, bc, bd, be, bf, bg, bh, bi, em, en int32
	var w, x, y, z, A, B, C, eo, ep, eq, er, es, et, eu, ev, ew int32
	var ex, ey, ez, bj, eA, eB, bk, eC, eD, aO, bl, gp, gq, gr, bm, eE int32
	var eF, bn, eG, eH, eI, aP int32
	var gs int64
	_, _, _ = eP, fA, gr
	eJ = m.G0
	b = eJ - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	bU = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eK
	gs = *(*int64)(unsafe.Add(a, uint32(bU)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gs
	if l3 == 0 {
		goto G
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aQ < 0 {
		goto e
	}
	if aQ == 0 {
		goto G
	}
	bV = l1 + l2<<2
	switch l2 {
	case 0:
		goto am
	case 1:
		goto H
	case 2:
		goto an
	default:
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aR + 20280
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aR + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aR + 21592
	eN = m.G15
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = m.Env.PyErr_Format(m, eO, aR+102398, b+16)
	a = m.M
f:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bn == 0 {
		goto n
	}
	eG = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < eG {
		goto n
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = eH
	if eH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
n:
	eI = m.G1
	Fn8113(m, eI+20179, 350, eI+2298)
	a = m.M
	aP = 0
g:
	m.G0 = b + 112
	return aP
e:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bm == 0 {
		goto f
	}
	eE = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < eE {
		goto f
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = eF
	if eF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	goto f
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	bl = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bl + 20280
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bl + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bl + 21592
	gp = m.G15
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = m.Env.PyErr_Format(m, gq, bl+102398, b+48)
	a = m.M
	goto e
ap:
	aO = I + 2
	goto a
aq:
	aO = I + 3
	goto a
h:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	n = *(*int32)(unsafe.Add(a, uint32(b)+84))
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eX = m.G9
	eY = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[340])))
	if b6 == eX {
		goto ar
	}
	eZ = m.G33
	if b6 != eZ {
		goto as
	}
ar:
	e0 = Fn8354(m, n, b7)
	a = m.M
	j = e0
at:
	if j != 0 {
		goto au
	}
	eb = 352
av:
	bR = 0
	Z = bR
	aa = bR
	ab = eb
	ac = bR
b:
	a3 = Z
	a4 = aa
	a5 = 0
	a6 = ab
	a7 = ac
o:
	bS = 0
	ad = a3
	ae = a4
	af = a5
	ag = bS
	ah = bS
	ai = a6
	aj = a7
	ak = bS
c:
	ec = 0
	aH = ad
	aI = ec
	aJ = ae
	aK = af
	aL = ag
	aM = ah
	a8 = ai
	aN = aj
	G = ak
	H = ec
p:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a9 == 0 {
		goto q
	}
	ed = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ed {
		goto q
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ee
	if ee != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
q:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ba == 0 {
		goto r
	}
	ef = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ef {
		goto r
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = eg
	if eg != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
r:
	if H == 0 {
		goto s
	}
	eh = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eh {
		goto s
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ei
	if ei != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
s:
	if G == 0 {
		goto t
	}
	ej = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ej {
		goto t
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ek
	if ek != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
t:
	el = m.G1
	Fn8113(m, el+20179, a8, el+2298)
	a = m.M
	bT = 0
	if aN == bT {
		w = aH
		x = bT
		y = aI
		z = aJ
		A = aK
		B = aL
		C = aM
		goto i
	}
	bb = aH
	bc = bT
	bd = aI
	be = aJ
	bf = aK
	bg = aL
	bh = aM
	bi = aN
aw:
	em = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < em {
		w = bb
		x = bc
		y = bd
		z = be
		A = bf
		B = bg
		C = bh
		goto i
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = en
	if en != 0 {
		w = bb
		x = bc
		y = bd
		z = be
		A = bf
		B = bg
		C = bh
		goto i
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	w = bb
	x = bc
	y = bd
	z = be
	A = bf
	B = bg
	C = bh
i:
	if z == 0 {
		goto u
	}
	eo = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eo {
		goto u
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ep
	if ep != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
u:
	if w == 0 {
		goto v
	}
	eq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eq {
		goto v
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = er
	if er != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	if A == 0 {
		goto w
	}
	es = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < es {
		goto w
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = et
	if et != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
w:
	if B == 0 {
		goto x
	}
	eu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eu {
		goto x
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ev
	if ev != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
x:
	if C == 0 {
		goto y
	}
	ew = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ew {
		goto y
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ex
	if ex != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
y:
	if y == 0 {
		goto z
	}
	ey = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ey {
		goto z
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ez
	if ez != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
z:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bj == 0 {
		goto A
	}
	eA = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < eA {
		goto A
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = eB
	if eB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
A:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bk == 0 {
		aP = x
		goto g
	}
	eC = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eC {
		aP = x
		goto g
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = eD
	if eD != 0 {
		aP = x
		goto g
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	aP = x
	goto g
I:
	b0 = (2 - l2) & 3
	if b0 == 0 {
		bw = l2
		goto ax
	}
	bu = l2
	bv = b + 80 + l2<<2
	b1 = b0
ay:
	eS = *(*int32)(unsafe.Add(a, uint32(bv)))
	if eS == 0 {
		aO = bu
		goto a
	}
	b2 = bu + 1
	b3 = b1 + -1
	if b3 != 0 {
		bu = b2
		bv = bv + 4
		b1 = b3
		goto ay
	}
	bw = b2
ax:
	if uint32(l2+1) < 3 {
		goto h
	}
	I = bw
	J = b + 80 + bw<<2
az:
	eT = *(*int32)(unsafe.Add(a, uint32(J)))
	if eT == 0 {
		aO = I
		goto a
	}
	eU = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if eU != 0 {
		goto aA
	}
	aO = I + 1
	goto a
am:
	bt = 0
	eQ = m.G1
	eR = Fn8310(m, l3, bV, b+88, bt, b+80, l2, aQ, eQ+20280, bt)
	a = m.M
	if eR < bt {
		goto e
	}
	goto I
G:
	if l2 != 2 {
		goto ao
	}
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	bY = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < bY {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = bY + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < bZ {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = bZ + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bs
	goto h
H:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	bX = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < bX {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = bX + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bp
	bq = 0
	eL = m.G1
	eM = Fn8310(m, l3, bV, b+88, bq, b+80, l2, aQ, eL+20280, bq)
	a = m.M
	if eM < bq {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto I
an:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < bW {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = bW + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bo
	goto H
aA:
	eV = *(*int32)(unsafe.Add(a, uint32(J+8)))
	if eV == 0 {
		goto ap
	}
	eW = *(*int32)(unsafe.Add(a, uint32(J+12)))
	if eW == 0 {
		goto aq
	}
	b4 = I + 4
	if b4 != 2 {
		I = b4
		J = J + 16
		goto az
	}
	goto h
as:
	e1 = m.Env.PyObject_GetItem(m, n, b7)
	a = m.M
	j = e1
	goto at
au:
	e2 = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[341])))
	e3 = m.G5
	if al != e3 {
		goto aF
	}
	e4 = m.G5
	if j != e4 {
		goto j
	}
	am = 1
k:
	cd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cd {
		goto J
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ce
	if ce != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	if am != 0 {
		goto aG
	}
	cf = 0
	O = cf
	P = cf
aH:
	dV = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[342])))
	bP = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[343])))
	gg = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, gf, bP, gg)
	a = m.M
	if at == 0 {
		goto aI
	}
	dW = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dW {
		s = at
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = dW + 1
	s = at
K:
	gk = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[344])))
	gl = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(gl)+72))
	if d0 == 0 {
		goto aJ
	}
	gm = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, s, dZ)
	a = m.M
	au = gm
aK:
	if au != 0 {
		goto aL
	}
	d1 = O
	d2 = s
	d3 = P
	d4 = 363
	d5 = 0
aM:
	a0 = 0
	Q = d1
	R = d2
	S = d3
	T = a0
	U = a0
	V = a0
	W = d4
	X = d5
	Y = a0
d:
	d8 = 0
	ax = Q
	F = R
	ay = S
	az = T
	aA = U
	aB = V
	aC = W
	aD = X
	aE = Y
	aF = d8
	aG = d8
l:
	d9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < d9 {
		goto L
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ea
	if ea != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
L:
	aH = ax
	aI = aG
	aJ = ay
	aK = az
	aL = aA
	aM = aB
	a8 = aC
	aN = aD
	G = aE
	H = aF
	goto p
M:
	Z = O
	aa = P
	ab = 363
	ac = 0
	goto b
aL:
	d6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d6 {
		goto N
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d7
	if d7 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
N:
	bQ = m.Env.PyDict_New(m)
	a = m.M
	if bQ != 0 {
		goto aN
	}
	a1 = 0
	ad = O
	ae = P
	af = a1
	ag = a1
	ah = a1
	ai = 363
	aj = a1
	ak = au
	goto c
aO:
	fd = m.Env.PyUnicode_Equal(m, j, al)
	a = m.M
	am = base.B2i32(fd != 0)
	goto k
j:
	q = m.Env.PyObject_RichCompare(m, j, al, int32(2))
	a = m.M
	if q != 0 {
		goto aP
	}
	cb = 0
aQ:
	cc = 0
	d1 = cc
	d2 = j
	d3 = cc
	d4 = 352
	d5 = cb
	goto aM
aF:
	bx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e5 = m.G22
	if bx == e5 {
		goto j
	}
	e6 = m.G25
	if bx != e6 {
		goto aR
	}
	if j != al {
		goto j
	}
	am = 1
	goto k
aR:
	e7 = m.G11
	if bx != e7 {
		goto j
	}
	if j != al {
		goto aO
	}
	am = 1
	goto k
aP:
	e8 = m.G23
	if q == e8 {
		goto O
	}
	e9 = m.G24
	if q == e9 {
		goto O
	}
	fa = m.G5
	if q != fa {
		goto aS
	}
O:
	fb = m.G23
	by = base.B2i32(q == fb)
aT:
	b8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b8 {
		goto P
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b9
	if b9 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
P:
	ca = 0
	if ca <= by {
		am = by
		goto k
	}
	cb = ca
	goto aQ
aS:
	fc = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	by = fc
	goto aT
aG:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cg
	ch = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[342])))
	bz = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[345])))
	ff = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, fe, bz, ff)
	a = m.M
	if an == cg {
		goto aU
	}
	ci = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ci {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = ci + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = an
	t = an
aW:
	fj = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fk = m.G28
	if fj == fk {
		goto aX
	}
	K = 0
	ao = t
	cp = b + 92
	cq = -2147483647
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	cr = 0
	e = Fn8111(m, ao, cp, cq, cr)
	a = m.M
	if K == cr {
		goto B
	}
	cs = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cs {
		goto B
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ct
	if ct != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
B:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bB
	cu = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cu {
		goto Q
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cv
	if cv != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if e != 0 {
		goto aZ
	}
	cw = bB
a0:
	cx = 0
	Z = cx
	aa = cx
	ab = 353
	ac = cw
	goto b
aZ:
	fl = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[346])))
	fm = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(fm)+72))
	if cz == 0 {
		goto a1
	}
	fn = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, p, cy)
	a = m.M
	k = fn
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	if k == 0 {
		dU = bB
		goto R
	}
	cA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cA {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cA + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	c = m.Env.PyObject_VectorcallMethod(m, fq, b+88, int32(-2147483646), int32(0))
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(k)))
	if cB < 1073741824 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
C:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bD
	if c == bD {
		dU = bD
		goto R
	}
	fr = m.G23
	if c == fr {
		goto S
	}
	fs = m.G24
	if c == fs {
		goto S
	}
	ft = m.G5
	if c != ft {
		goto a5
	}
S:
	fu = m.G23
	cH = base.B2i32(c == fu)
a6:
	if cH == 0 {
		O = c
		P = e
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	cI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cI {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cI + 1
a7:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bE
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	d = m.Env.PyObject_VectorcallMethod(m, fw, b+88, int32(-2147483647), bE)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cJ {
		goto T
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cK
	if cK != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if d != 0 {
		goto a8
	}
	Z = c
	aa = e
	ab = 356
	ac = bE
	goto b
aU:
	cj = m.Env.PyErr_Occurred(m)
	a = m.M
	if cj == 0 {
		goto U
	}
	fg = m.G17
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = m.Env.PyErr_GivenExceptionMatches(m, cj, fh)
	a = m.M
	if fi != 0 {
		goto a9
	}
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ck
	cw = ck
	goto a0
U:
	bA = Fn8120(m, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bA
	if bA != 0 {
		t = bA
		goto aW
	}
	eb = 353
	goto av
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
aX:
	aS = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cl {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = cl + 1
ba:
	cm = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cm {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cm + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aT
	cn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cn {
		goto V
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = co
	if co != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
V:
	K = aS
	ao = aT
	cp = b + 88
	cq = 2
	goto aY
a1:
	fo = m.Env.PyObject_GetAttr(m, p, cy)
	a = m.M
	k = fo
	goto a2
R:
	Z = 0
	aa = e
	ab = 354
	ac = dU
	goto b
a4:
	bC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bC
	if bC == 0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cD = bC
bd:
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cE
	if cE != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto C
bc:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cC {
		goto C
	}
	cD = cC
	goto bd
a5:
	cF = 0
	cG = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if cF <= cG {
		cH = cG
		goto a6
	}
	Z = c
	aa = e
	ab = 355
	ac = cF
	goto b
a8:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cL
	fx = m.G5
	if d == fx {
		cM = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = cM + 16104
		fy = m.G4
		fz = *(*int32)(unsafe.Add(a, uint32(fy)))
		fA = m.Env.PyErr_Format(m, fz, cM+102649, b)
		a = m.M
		fB = m.G5
		a3 = c
		a4 = e
		a5 = fB
		a6 = 357
		a7 = cL
		goto o
	}
	cN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fC = m.G9
	fD = m.G1
	if cN == fC {
		goto be
	}
	cO = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[349])))
	fE = m.G33
	if cN != fE {
		goto bf
	}
be:
	cP = m.Env.PyDict_Size(m, d)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if cQ <= 1073741823 {
		goto bg
	}
	ap = d
	bH = cP
	bI = 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ap
	if ap != 0 {
		r = ap
		cX = bH
		cY = bI
		goto X
	}
	a3 = c
	a4 = e
	a5 = d
	a6 = 357
	a7 = 0
	goto o
X:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	f = L
	g = L
bh:
	bJ = 0
	fI = Fn8357(m, r, cX, b+100, b+108, b+104, cY)
	a = m.M
	switch fI + 1 {
	case 0:
		ax = c
		F = r
		ay = e
		az = d
		aA = f
		aB = g
		aC = 357
		aD = L
		aE = bJ
		aF = bJ
		aG = bJ
		goto l
	case 1:
		goto bi
	default:
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if f == 0 {
		goto D
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cZ {
		goto D
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c0
	if c0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c1
	aq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if g == c1 {
		goto E
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c2 {
		goto E
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c3
	if c3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c4
	fJ = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[350])))
	fK = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(fK)+72))
	if c6 == c4 {
		goto bj
	}
	fL = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, p, c5)
	a = m.M
	o = fL
bk:
	bK = 358
	if o == 0 {
		goto Y
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+52))
	c9 = *(*int32)(unsafe.Add(a, uint32(c7)+56))
	if c9 == 0 {
		goto Z
	}
	da = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	if da == 0 {
		goto Z
	}
	fN = m.T0[da].(func(*base.Module, int32, int32) int32)(m, o, u)
	a = m.M
	l = fN
aa:
	if l != 0 {
		goto bl
	}
	db = 0
	ax = c
	F = r
	ay = e
	az = d
	aA = u
	aB = aq
	aC = bK
	aD = L
	aE = db
	aF = o
	aG = db
	goto l
ab:
	r = D
	cX = 0
	cY = cS
	goto X
bf:
	if cO == 0 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	cS = 0
	D = m.Env.PyObject_VectorcallMethod(m, cO, b+88, int32(-2147483647), cS)
	a = m.M
	if D != 0 {
		goto bn
	}
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cT
	a3 = c
	a4 = e
	a5 = d
	a6 = 357
	a7 = cT
	goto o
bg:
	cR = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cQ + cR
	ap = d
	bH = cP
	bI = cR
	goto W
m:
	ap = aU
	bH = aV
	bI = 0
	goto W
bm:
	fH = m.Env.PyObject_GetIter(m, d)
	a = m.M
	aU = fH
	aV = 0
	goto m
bn:
	cU = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fF = m.G29
	if cU == fF {
		goto ab
	}
	fG = m.G12
	if cU == fG {
		goto ab
	}
	bF = m.Env.PyObject_GetIter(m, D)
	a = m.M
	bG = 0
	cV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cV {
		aU = bF
		aV = bG
		goto m
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cW
	if cW != 0 {
		aU = bF
		aV = bG
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	aU = bF
	aV = bG
	goto m
Y:
	Q = c
	R = r
	S = e
	T = d
	U = u
	V = aq
	W = bK
	X = L
	Y = 0
	goto d
bi:
	dm = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dm {
		goto ac
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dn
	if dn != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ac:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = do
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = n
	dp = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dp {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = dp + 1
bo:
	bM = 359
	ar = m.Env.PyDict_New(m)
	a = m.M
	if ar != 0 {
		goto bp
	}
	ad = c
	ae = e
	af = d
	ag = f
	ah = g
	ai = bM
	aj = do
	ak = 0
	goto c
bj:
	fM = m.Env.PyObject_GetAttr(m, p, c5)
	a = m.M
	o = fM
	goto bk
Z:
	if c8 == 0 {
		goto bq
	}
	fO = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	if fO != 0 {
		fP = Fn8121(m, o, u)
		a = m.M
		l = fP
		goto aa
	}
bq:
	fQ = Fn8122(m, o, u)
	a = m.M
	l = fQ
	goto aa
bl:
	dc = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dc {
		goto ad
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dd
	if dd != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ad:
	de = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < de {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = de + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aq
	fR = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	N = m.Env.PyObject_VectorcallMethod(m, fS, b+88, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N
	df = *(*int32)(unsafe.Add(a, uint32(l)))
	if df < 1073741824 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
F:
	if N == 0 {
		goto Y
	}
	dj = 0
	fT = m.Env.PyObject_SetItem(m, d, u, N)
	a = m.M
	if dj <= fT {
		goto bt
	}
	Q = c
	R = r
	S = e
	T = d
	U = u
	V = aq
	W = bK
	X = 0
	Y = dj
	goto d
bs:
	bL = df + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bL
	if bL == 0 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dh = bL
bv:
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = di
	if di != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto F
bu:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dg {
		goto F
	}
	dh = dg
	goto bv
bt:
	dk = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dk {
		goto ae
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dl
	if dl != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	f = u
	g = aq
	goto bh
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ar
	dq = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	as = m.Env.PyObject_VectorcallMethod(m, fV, b+88, int32(-2147483645), int32(0))
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dr {
		goto af
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ds
	if ds != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dt = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dt {
		goto ag
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = du
	if du != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ag:
	if as == 0 {
		dv = 0
		ad = c
		ae = e
		af = d
		ag = f
		ah = g
		ai = bM
		aj = dv
		ak = dv
		goto c
	}
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = as
	fW = m.G9
	h = Fn8111(m, fW, b+92, -2147483647, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aW
	dw = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dw {
		goto ah
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dx
	if dx != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ah:
	if h != 0 {
		goto bw
	}
	dy = 0
	dK = aW
	dL = bM
	dM = dy
	dN = dy
bx:
	aH = c
	aI = dK
	aJ = e
	aK = d
	aL = f
	aM = g
	a8 = dL
	aN = dM
	G = dN
	H = 0
	goto p
by:
	gb = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[354])))
	gc = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(gc)+72))
	if dP == 0 {
		goto bz
	}
	gd = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, v, dO)
	a = m.M
	aY = gd
bA:
	if aY != 0 {
		goto bB
	}
	dQ = 0
	ax = c
	F = v
	ay = e
	az = d
	aA = f
	aB = g
	aC = 362
	aD = h
	aE = dQ
	aF = dQ
	aG = i
	goto l
bw:
	dz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dz {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dz + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	fX = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	bN = 0
	aX = m.Env.PyObject_VectorcallMethod(m, fY, b+88, int32(-2147483646), bN)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dA {
		goto ai
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dB
	if dB != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ai:
	if aX == 0 {
		ad = c
		ae = e
		af = d
		ag = f
		ah = g
		ai = 360
		aj = h
		ak = bN
		goto c
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dC {
		goto aj
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = dD
	if dD != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aj:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i == 0 {
		ad = c
		ae = e
		af = d
		ag = f
		ah = g
		ai = 361
		aj = h
		ak = bN
		goto c
	}
	fZ = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[356])))
	f0 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(f0)+72))
	if dF == 0 {
		goto bD
	}
	f1 = m.T0[dF].(func(*base.Module, int32, int32) int32)(m, p, dE)
	a = m.M
	E = f1
bE:
	bO = 361
	if E != 0 {
		goto bF
	}
	Q = c
	R = i
	S = e
	T = d
	U = f
	V = g
	W = bO
	X = h
	Y = 0
	goto d
bD:
	f2 = m.Env.PyObject_GetAttr(m, p, dE)
	a = m.M
	E = f2
	goto bE
bF:
	dG = 0
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[356])))
	f5 = m.Env.PyDict_SetItem(m, i, f4, E)
	a = m.M
	if !(dG <= f5) {
		ax = c
		F = i
		ay = e
		az = d
		aA = f
		aB = g
		aC = bO
		aD = h
		aE = E
		aF = dG
		aG = 0
		goto l
	}
	dH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dH {
		goto ak
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dI
	if dI != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ak:
	dJ = 0
	f6 = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[352])))
	f8 = m.Env.PyDict_SetItem(m, i, f7, h)
	a = m.M
	if f8 < dJ {
		Q = c
		R = i
		S = e
		T = d
		U = f
		V = g
		W = bO
		X = h
		Y = dJ
		goto d
	}
	f9 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[343])))
	v = Fn8110(m, ga)
	a = m.M
	if v != 0 {
		goto by
	}
	dK = i
	dL = 362
	dM = h
	dN = 0
	goto bx
bz:
	ge = m.Env.PyObject_GetAttr(m, v, dO)
	a = m.M
	aY = ge
	goto bA
bB:
	dR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dR {
		goto al
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dS
	if dS != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
al:
	aZ = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aZ == 0 {
		aH = c
		aI = i
		aJ = e
		aK = d
		aL = f
		aM = g
		a8 = 362
		aN = h
		G = aY
		H = 0
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(aZ)+16)) = aY
	dT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dT {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dT + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(aZ)+20)) = i
	bb = c
	bc = aZ
	bd = i
	be = e
	bf = d
	bg = f
	bh = g
	bi = h
	goto aw
aI:
	dX = m.Env.PyErr_Occurred(m)
	a = m.M
	if dX == 0 {
		goto bH
	}
	gh = m.G17
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = m.Env.PyErr_GivenExceptionMatches(m, dX, gi)
	a = m.M
	if gj == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bH:
	dY = Fn8120(m, bP)
	a = m.M
	if dY == 0 {
		goto M
	}
	s = dY
	goto K
aJ:
	gn = m.Env.PyObject_GetAttr(m, s, dZ)
	a = m.M
	au = gn
	goto aK
aN:
	av = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = av
	if av == 0 {
		a2 = 0
		Q = O
		R = bQ
		S = P
		T = a2
		U = a2
		V = a2
		W = 363
		X = a2
		Y = au
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(av)+20)) = bQ
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = au
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aw
	w = O
	x = av
	y = aw
	z = P
	A = aw
	B = aw
	C = aw
	goto i
}
func Fn8602(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ad, ei, b, c, ej, ek, bk, aJ, el, em, en, eo, bl, aK, ep, bm int32
	var eq, er, D, bn, bo, es, bp, bq, et, eu, aL, E, ev, br, aM, bs int32
	var aN, bt, ew, j, k, l, bu, ex, aO, ey, ae, bv, bw, ez, eA, eB int32
	var aP, F, eC, bx, eD, by, eE, eF, d, bz, bA, bB, bC, eG, aQ, eH int32
	var af, bD, bE, eI, eJ, eK, bF, aR, aS, aT, aU, bG, bH, G, eL, bI int32
	var eM, bJ, eN, eO, H, bK, bL, eP, bM, aV, eQ, bN, eR, eS, I, eT int32
	var eU, R, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, eV, ao int32
	var b0, b1, aW, S, T, U, b2, b3, b4, b5, b6, b7, b8, b9, ca, eW int32
	var aX, eX, ag, cb, cc, eY, eZ, e0, aY, J, e1, cd, e2, ce, e3, e4 int32
	var q, cf, cg, e5, ch, aZ, e6, ci, e7, e8, ap, cj, e9, fa, aq, a0 int32
	var ck, cl, cm, cn, co, ah, cp, cq, fb, ar, cr, cs, a1, ct, cu, cv int32
	var cw, cx, v, fc, fd, fe, ff, cy, cz, cA, cB, cC, cD, fg, a2, fh int32
	var ai, cE, cF, fi, fj, fk, a3, K, fl, cG, fm, cH, fn, fo, r, cI int32
	var cJ, fp, cK, a4, fq, cL, fr, fs, L, ft, fu, as, a5, cM, cN, cO int32
	var cP, cQ, aj, V, cR, s, cS, cT, cU, cV, cW, cX, cY, cZ, c0, fv int32
	var fw, fx, fy, a6, c1, c2, c3, c4, c5, fz, c6, a7, fA, c7, fB, fC int32
	var e, a8, c8, c9, a9, fD, da, db, fE, fF, fG, fH, fI, fJ, fK, fL int32
	var fM, fN, fO, at, fP, ba, au, dc, t, dd, fQ, fR, fS, de, W, df int32
	var dg, av, fT, fU, X, dh, di, aw, bb, dj, dk, dl, dm, fV, A, B int32
	var dn, Y, do, dp, Z, aa, ab, dq, N, ax, O, P, ay, dr, ds, dt int32
	var az, du, dv, dw, dx, dy, dz, fW, aA, ac, Q, C, fX, dA, fY, fZ int32
	var f0, f1, f2, bc, dB, dC, bd, f3, dD, be, dE, f4, f5, bf, bg, dF int32
	var bh, f6, dG, f7, f8, f, aB, bi, f9, dH, dI, ga, gb, gc, gd, ge int32
	var gf, gg, gh, gi, gj, gk, aC, gl, bj, aD, dJ, u, dK, gm, gn, gp int32
	var dL, ak, dM, dN, dO, gq, gr, al, dP, dQ, am, dR, dS, aE, n, o int32
	var p, dT, aF, dU, dV, dW, dX, dY, dZ, w, x, y, an, aG, d0, d1 int32
	var d2, d3, d4, d5, g, z, h, i, aH, d6, d7, aI, d8, d9, ea, eb int32
	var ec, ed, ee, ef, gs, eg, gt, eh int32
	ad = 0
	ei = m.G0
	b = ei - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ej {
	case 0:
		goto as
	case 1:
		goto at
	default:
		eh = ad
	}
au:
	m.G0 = b + 48
	return eh
F:
	gt = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eh = gt
	goto au
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8476(m, l0)
	a = m.M
	goto F
a:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aH == 0 {
		goto j
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < d6 {
		goto j
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = d7
	if d7 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
j:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aI == 0 {
		goto k
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d8 {
		goto k
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = d9
	if d9 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
k:
	if g == 0 {
		goto l
	}
	ea = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ea {
		goto l
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eb
	if eb != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if h == 0 {
		goto m
	}
	ec = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ec {
		goto m
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ed
	if ed != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if i == 0 {
		goto n
	}
	ee = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ee {
		goto n
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ef
	if ef != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	gs = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if gs == 0 {
		goto d
	}
	eg = m.G1
	Fn8587(m)
	a = m.M
	Fn8462(m, eg+46484, z, eg+1802)
	a = m.M
	goto d
G:
	d5 = 0
	g = d3
	z = d4
	h = d5
	i = d5
	goto a
H:
	d3 = 0
	d4 = d2
	goto G
e:
	an = 0
	aG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aG == an {
		g = an
		z = w
		h = x
		i = y
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d0 {
		g = an
		z = w
		h = x
		i = y
		goto a
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = d1
	if d1 != 0 {
		g = an
		z = w
		h = x
		i = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	g = an
	z = w
	h = x
	i = y
	goto a
g:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ay == 0 {
		goto o
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dr {
		goto o
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ds
	if ds != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
o:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dt
	az = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if az == dt {
		goto p
	}
	du = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < du {
		goto p
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dv
	if dv != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
p:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dw
	if N == dw {
		goto q
	}
	dx = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dx {
		goto q
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dy
	if dy != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
q:
	dz = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	fW = m.G63
	aA = 205
	ac = 0
	if dz != 0 {
		goto av
	}
	n = aA
	o = 0
	p = ac
c:
	dT = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aF = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = ax
	if aF == 0 {
		goto r
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dU {
		goto r
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dV
	if dV != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
r:
	if O == 0 {
		goto s
	}
	dW = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dW {
		goto s
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dX
	if dX != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
s:
	if P == 0 {
		w = n
		x = o
		y = p
		goto e
	}
	dY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dY {
		w = n
		x = o
		y = p
		goto e
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dZ
	if dZ != 0 {
		w = n
		x = o
		y = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	w = n
	x = o
	y = p
	goto e
f:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dq
	N = dq
	ax = Z
	O = aa
	P = ab
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	do = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < do {
		N = Y
		ax = j
		O = k
		P = l
		goto g
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dp
	if dp != 0 {
		N = Y
		ax = j
		O = k
		P = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	N = Y
	ax = j
	O = k
	P = l
	goto g
I:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dn
	d3 = dn
	d4 = 208
	goto G
t:
	d2 = 208
	goto H
b:
	w = A
	x = B
	y = 0
	goto e
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aW
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b2
	if T == b2 {
		goto v
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b3 {
		goto v
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b4
	if b4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
v:
	if S == 0 {
		goto w
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b5 {
		goto w
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b6
	if b6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
w:
	if U == 0 {
		goto x
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b7 {
		goto x
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b8
	if b8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
x:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b9
	ca = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[357])))
	aX = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[358])))
	eX = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, eW, aX, eX)
	a = m.M
	if ag == b9 {
		goto aw
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cb {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cb + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ag
	J = ag
ay:
	e1 = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[359])))
	e2 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(e2)+72))
	if ce == 0 {
		goto az
	}
	e3 = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, J, cd)
	a = m.M
	q = e3
aA:
	if q != 0 {
		goto aB
	}
	A = 208
	B = 0
	goto b
J:
	eL = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[358])))
	eM = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(eM)+72))
	if bJ == 0 {
		goto aC
	}
	eN = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, G, bI)
	a = m.M
	H = eN
aD:
	if H != 0 {
		goto aE
	}
	Y = 0
	goto h
at:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bG
	if l2 == bG {
		Z = aS
		aa = aT
		ab = aU
		goto f
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bH {
		aW = l2
		S = aS
		T = aT
		U = aU
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bH + 1
	aW = l2
	S = aS
	T = aT
	U = aU
	goto u
as:
	ek = m.G5
	if l2 == ek {
		goto aF
	}
	bk = 195
	aJ = 0
	if l2 == aJ {
		A = bk
		B = aJ
		goto b
	}
	el = m.G1
	em = m.G15
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	m.Env.PyErr_SetString(m, en, el+56199)
	a = m.M
	A = bk
	B = aJ
	goto b
aF:
	eo = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[360])))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(ep)+72))
	if bm == 0 {
		goto aG
	}
	eq = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, aK, bl)
	a = m.M
	D = eq
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	if D != 0 {
		goto aI
	}
	d2 = 201
	goto H
aG:
	er = m.Env.PyObject_GetAttr(m, aK, bl)
	a = m.M
	D = er
	goto aH
aI:
	bn = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bn {
		goto K
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bo
	if bo != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	es = m.G5
	if D != es {
		goto aJ
	}
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < bq {
		goto d
	}
	et = m.G5
	*(*int32)(unsafe.Add(a, uint32(et))) = bq + 1
	goto d
aJ:
	eu = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aL = eu
aK:
	E = *(*int32)(unsafe.Add(a, uint32(aL)))
	if E == 0 {
		goto aL
	}
	ev = m.G5
	if E != ev {
		goto aM
	}
aL:
	br = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	if br != 0 {
		aL = br
		goto aK
	}
	aM = 0
	j = aM
	k = aM
	l = aM
aN:
	bu = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[357])))
	aO = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[361])))
	ey = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, ex, aO, ey)
	a = m.M
	if ae == 0 {
		goto aO
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bv {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bv + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae
	F = ae
aQ:
	eC = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[362])))
	eD = *(*int32)(unsafe.Add(a, uint32(F)+4))
	by = *(*int32)(unsafe.Add(a, uint32(eD)+72))
	if by == 0 {
		goto aR
	}
	eE = m.T0[by].(func(*base.Module, int32, int32) int32)(m, F, bx)
	a = m.M
	d = eE
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	if d == 0 {
		Z = j
		aa = k
		ab = l
		goto f
	}
	bz = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bz {
		goto L
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bA
	if bA != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
L:
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bB {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bB + 1
aT:
	bC = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[357])))
	aQ = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[363])))
	eH = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, eG, aQ, eH)
	a = m.M
	if af == 0 {
		goto aU
	}
	bD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bD {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bD + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af
	G = af
	goto J
aM:
	bs = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bs {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bs + 1
aW:
	aN = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bt {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bt + 1
aX:
	ew = m.Env.PyException_GetTraceback(m, E)
	a = m.M
	j = E
	k = aN
	l = ew
	goto aN
aO:
	bw = m.Env.PyErr_Occurred(m)
	a = m.M
	if bw == 0 {
		goto M
	}
	ez = m.G17
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = m.Env.PyErr_GivenExceptionMatches(m, bw, eA)
	a = m.M
	if eB != 0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	Z = j
	aa = k
	ab = l
	goto f
M:
	aP = Fn8465(m, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aP
	if aP == 0 {
		Z = j
		aa = k
		ab = l
		goto f
	}
	F = aP
	goto aQ
aY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aR:
	eF = m.Env.PyObject_GetAttr(m, F, bx)
	a = m.M
	d = eF
	goto aS
aU:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto N
	}
	eI = m.G17
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_GivenExceptionMatches(m, bE, eJ)
	a = m.M
	if eK != 0 {
		goto aZ
	}
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bF
	Y = bF
	goto h
N:
	aR = Fn8465(m, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aR
	if aR != 0 {
		G = aR
		goto J
	}
	Y = 0
	goto h
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
aC:
	eO = m.Env.PyObject_GetAttr(m, G, bI)
	a = m.M
	H = eO
	goto aD
aE:
	bK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bK {
		goto O
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bL
	if bL != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
O:
	eP = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[360])))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eQ = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(eQ)+72))
	if bN == 0 {
		goto a0
	}
	eR = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, aV, bM)
	a = m.M
	I = eR
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I
	if I == 0 {
		Y = H
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	R = m.Env.PyObject_VectorcallMethod(m, eU, b+20, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = R
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bO {
		goto P
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bP
	if bP != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	bQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bQ {
		goto Q
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bR
	if bR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Q:
	bS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bS {
		goto R
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bT
	if bT != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bU {
		goto S
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bV
	if bV != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
S:
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bW
	if R == bW {
		Z = j
		aa = k
		ab = l
		goto f
	}
	bX = Fn8586(m, l0, R, b+44)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bY {
		goto T
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bZ
	if bZ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
T:
	if bX == 1 {
		goto a2
	}
	if bX != 0 {
		Z = j
		aa = k
		ab = l
		goto f
	}
	eV = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	aW = eV
	S = j
	T = k
	U = l
	goto u
a0:
	eS = m.Env.PyObject_GetAttr(m, aV, bM)
	a = m.M
	I = eS
	goto a1
a2:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ao == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < b0 {
		goto y
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = b1
	if b1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto F
aw:
	cc = m.Env.PyErr_Occurred(m)
	a = m.M
	if cc == 0 {
		goto a3
	}
	eY = m.G17
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = m.Env.PyErr_GivenExceptionMatches(m, cc, eZ)
	a = m.M
	if e0 == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	aY = Fn8465(m, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aY
	if aY == 0 {
		goto t
	}
	J = aY
	goto ay
az:
	e4 = m.Env.PyObject_GetAttr(m, J, cd)
	a = m.M
	q = e4
	goto aA
aB:
	cf = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cf {
		goto U
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cg
	if cg != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
U:
	e5 = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[365])))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e6 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(e6)+72))
	if ci == 0 {
		goto a4
	}
	e7 = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, aZ, ch)
	a = m.M
	ap = e7
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ap
	if ap != 0 {
		goto a6
	}
	cj = 0
	g = q
	z = 208
	h = cj
	i = cj
	goto a
a4:
	e8 = m.Env.PyObject_GetAttr(m, aZ, ch)
	a = m.M
	ap = e8
	goto a5
a6:
	e9 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fa = m.G28
	if e9 == fa {
		goto a7
	}
	co = 0
	ah = q
	cp = b + 24
	cq = -2147483647
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = co
	fb = Fn8468(m, ah, cp, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fb
	ar = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ar == 0 {
		goto z
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cr {
		goto z
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cs
	if cs != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ct = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ct {
		goto V
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = cu
	if cu != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	cv = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cv {
		goto W
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cw
	if cw != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
W:
	cx = 208
	v = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if v == 0 {
		goto X
	}
	fc = m.G23
	if v == fc {
		goto Y
	}
	fd = m.G24
	if v == fd {
		goto Y
	}
	fe = m.G5
	if v != fe {
		goto a9
	}
Y:
	ff = m.G23
	cA = base.B2i32(v == ff)
ba:
	cB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cB {
		goto Z
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cC
	if cC != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	if cA != 0 {
		goto aa
	}
	cD = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[357])))
	a2 = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[358])))
	fh = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, fg, a2, fh)
	a = m.M
	if ai == 0 {
		goto bb
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cE {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cE + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ai
	K = ai
bd:
	fl = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[366])))
	fm = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(fm)+72))
	if cH == 0 {
		goto be
	}
	fn = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, K, cG)
	a = m.M
	r = fn
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	if r == 0 {
		goto X
	}
	cI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cI {
		goto ab
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cJ
	if cJ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ab:
	fp = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[365])))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(fq)+72))
	if cL == 0 {
		goto bg
	}
	fr = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, a4, cK)
	a = m.M
	L = fr
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = L
	if L == 0 {
		goto t
	}
	ft = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fu = m.G28
	if ft == fu {
		goto bi
	}
	cQ = b + 24
	aj = r
	V = 0
	cR = -2147483647
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = V
	s = Fn8468(m, aj, cQ, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	if V == 0 {
		goto A
	}
	cS = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cS {
		goto A
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cT
	if cT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
A:
	cU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cU {
		goto ac
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cV
	if cV != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ac:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cX {
		goto ad
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cY
	if cY != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ad:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cZ
	c0 = 208
	if s == cZ {
		A = c0
		B = cW
		goto b
	}
	fv = m.G23
	if s == fv {
		goto ae
	}
	fw = m.G24
	if s == fw {
		goto ae
	}
	fx = m.G5
	if s != fx {
		goto bk
	}
ae:
	fy = m.G23
	c2 = base.B2i32(s == fy)
bl:
	c3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c3 {
		goto af
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c4
	if c4 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	if c2 != 0 {
		goto aa
	}
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c5
	fz = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[360])))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fA = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(fA)+72))
	if c7 == c5 {
		goto bm
	}
	fB = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, a7, c6)
	a = m.M
	e = fB
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	a8 = 209
	c8 = 0
	if e != 0 {
		goto bo
	}
	c9 = 0
	g = c9
	z = a8
	h = c9
	i = c8
	goto a
a7:
	aq = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aq
	a0 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ck {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = ck + 1
bp:
	cl = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cl {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = cl + 1
bq:
	cm = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cm {
		goto ag
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cn
	if cn != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ag:
	co = aq
	ah = a0
	cp = b + 20
	cq = 2
	goto a8
X:
	A = cx
	B = 0
	goto b
a9:
	cy = 0
	cz = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if cz < cy {
		A = cx
		B = cy
		goto b
	}
	cA = cz
	goto ba
aa:
	dl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < dm {
		goto d
	}
	fV = m.G5
	*(*int32)(unsafe.Add(a, uint32(fV))) = dm + 1
	goto d
bb:
	cF = m.Env.PyErr_Occurred(m)
	a = m.M
	if cF == 0 {
		goto br
	}
	fi = m.G17
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = m.Env.PyErr_GivenExceptionMatches(m, cF, fj)
	a = m.M
	if fk == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
br:
	a3 = Fn8465(m, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a3
	if a3 == 0 {
		goto t
	}
	K = a3
	goto bd
be:
	fo = m.Env.PyObject_GetAttr(m, K, cG)
	a = m.M
	r = fo
	goto bf
bg:
	fs = m.Env.PyObject_GetAttr(m, a4, cK)
	a = m.M
	L = fs
	goto bh
bi:
	as = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cM {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cM + 1
bs:
	cN = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cN {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cN + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as
	cO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cO {
		goto ah
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cP
	if cP != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ah:
	cQ = b + 20
	aj = as
	V = a5
	cR = 2
	goto bj
bk:
	a6 = 0
	c1 = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if c1 < a6 {
		w = c0
		x = a6
		y = a6
		goto e
	}
	c2 = c1
	goto bl
bm:
	fC = m.Env.PyObject_GetAttr(m, a7, c6)
	a = m.M
	e = fC
	goto bn
bo:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fD = m.G11
	if a9 != fD {
		goto bu
	}
	da = *(*int32)(unsafe.Add(a, uint32(e)))
	if da <= 1073741823 {
		goto bv
	}
	t = e
B:
	dd = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fR
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	fS = *(*int32)(unsafe.Add(a, uint32(t)+8))
	de = *(*int32)(unsafe.Add(a, uint32(t)+16))
	W = Fn8578(m, b+20, 3, fS+39, de<<25>>31+int32(uint32(de)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = W
	if W != 0 {
		goto bw
	}
	g = t
	z = a8
	h = 0
	i = c8
	goto a
ai:
	if 1073741823 < ba {
		t = au
		goto B
	}
	dc = ba + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dc
	if dc != 0 {
		t = au
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	t = au
	goto B
bu:
	fE = m.G25
	if a9 != fE {
		goto bx
	}
	fF = m.G25
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+44))
	fH = m.T0[fG].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	at = fH
aj:
	if at != 0 {
		goto by
	}
	A = 209
	B = 0
	goto b
bv:
	db = da + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = db
	ba = db
	au = e
	goto ai
bx:
	fI = m.G22
	if a9 == fI {
		fJ = m.G22
		fK = *(*int32)(unsafe.Add(a, uint32(fJ)+44))
		fL = m.T0[fK].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		at = fL
		goto aj
	}
	fM = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[369])))
	fO = m.Env.PyObject_Format(m, e, fN)
	a = m.M
	at = fO
	goto aj
by:
	fP = *(*int32)(unsafe.Add(a, uint32(e)))
	ba = fP
	au = at
	goto ai
bw:
	df = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < df {
		goto ak
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dg
	if dg != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ak:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = W
	fT = m.G6
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	X = Fn8468(m, fU, b+16, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X
	Fn8442(m, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = av
	dh = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dh {
		goto al
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = di
	if di != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
al:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aw
	if X == aw {
		g = av
		z = a8
		h = aw
		i = aw
		goto a
	}
	bb = 0
	Fn8498(m, X, bb, bb)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dj {
		goto am
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dk
	if dk != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	A = 209
	B = bb
	goto b
av:
	Q = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	C = *(*int32)(unsafe.Add(a, uint32(fW)))
	if Q == C {
		goto C
	}
	fX = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(fX)+84))
	if dA&67108864 == 0 {
		goto bz
	}
	fY = Fn8594(m, Q, C)
	a = m.M
	bf = fY
an:
	if bf == 0 {
		n = aA
		o = 0
		p = ac
		goto c
	}
C:
	bg = m.G1
	Fn8462(m, bg+46450, 205, bg+1802)
	a = m.M
	Fn8589(m, l1, b+40, b+32, b+36)
	a = m.M
	dF = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[360])))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f6 = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(f6)+72))
	if dG == 0 {
		goto bA
	}
	f7 = m.T0[dG].(func(*base.Module, int32, int32) int32)(m, bh, dF)
	a = m.M
	f = f7
bB:
	aB = 207
	if f != 0 {
		goto bC
	}
	n = aB
	o = 0
	p = ac
	goto c
bz:
	fZ = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+84))
	if -1 < f0 {
		goto i
	}
	if -1 < dA {
		goto i
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(Q)+84))
	if f1&1073741824 == 0 {
		goto i
	}
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+87)))
	if f2&64 == 0 {
		goto i
	}
	bc = *(*int32)(unsafe.Add(a, uint32(Q)+172))
	if bc == 0 {
		goto bD
	}
	dB = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	if 1 <= dB {
		goto bE
	}
	n = aA
	o = 0
	p = ac
	goto c
i:
	f5 = m.Env.PyErr_GivenExceptionMatches(m, Q, C)
	a = m.M
	bf = f5
	goto an
bD:
	be = Q
bF:
	if be == 0 {
		goto bG
	}
	dE = *(*int32)(unsafe.Add(a, uint32(be)+128))
	if dE == C {
		goto C
	}
	be = dE
	goto bF
bE:
	dC = dB
	bd = bc + 16
bH:
	f3 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if f3 == C {
		goto C
	}
	dD = dC + -1
	if dD != 0 {
		dC = dD
		bd = bd + 4
		goto bH
	}
	n = aA
	o = 0
	p = ac
	goto c
bG:
	f4 = m.G20
	bf = base.B2i32(C == f4)
	goto an
bA:
	f8 = m.Env.PyObject_GetAttr(m, bh, dF)
	a = m.M
	f = f8
	goto bB
bC:
	bi = *(*int32)(unsafe.Add(a, uint32(f)+4))
	f9 = m.G11
	if bi != f9 {
		goto bI
	}
	dH = *(*int32)(unsafe.Add(a, uint32(f)))
	if dH <= 1073741823 {
		goto bJ
	}
	u = f
D:
	dK = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gn
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	gp = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(u)+16))
	ak = Fn8578(m, b+20, 3, gp+40, dL<<25>>31+int32(uint32(dL)>>2)&7)
	a = m.M
	if ak != 0 {
		goto bK
	}
	n = aB
	o = 0
	p = u
	goto c
ao:
	if 1073741823 < bj {
		u = aD
		goto D
	}
	dJ = bj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dJ
	if dJ != 0 {
		u = aD
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	u = aD
	goto D
bI:
	ga = m.G25
	if bi != ga {
		goto bL
	}
	gb = m.G25
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+44))
	gd = m.T0[gc].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	aC = gd
ap:
	if aC == 0 {
		n = aB
		o = f
		p = ac
		goto c
	}
	gl = *(*int32)(unsafe.Add(a, uint32(f)))
	bj = gl
	aD = aC
	goto ao
bJ:
	dI = dH + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = dI
	bj = dI
	aD = f
	goto ao
bL:
	ge = m.G22
	if bi == ge {
		gf = m.G22
		gg = *(*int32)(unsafe.Add(a, uint32(gf)+44))
		gh = m.T0[gg].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		aC = gh
		goto ap
	}
	gi = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[369])))
	gk = m.Env.PyObject_Format(m, f, gj)
	a = m.M
	aC = gk
	goto ap
bK:
	dM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dM {
		goto aq
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dN
	if dN != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aq:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dO
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ak
	gq = m.G6
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	al = Fn8468(m, gr, b+16, -2147483647)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dP {
		goto ar
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dQ
	if dQ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ar:
	if al == 0 {
		aE = dO
		goto E
	}
	am = 0
	Fn8498(m, al, am, am)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dR {
		aE = am
		goto E
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dS
	if dS != 0 {
		aE = am
		goto E
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	aE = am
E:
	n = aB
	o = aE
	p = 0
	goto c
}
func Fn9862(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dO, b, a3, dP, aG, aH, a4, aI, a5, aJ, dQ, dR, a6, dS, a7, dT int32
	var a8, aK, dU, R, dV, dW, dX, S, a9, ba, T, bb, aL, aM, bc, dY int32
	var bd, dZ, be, z, d, A, bf, bg, d0, d1, j, bh, bi, B, d2, bj int32
	var bk, bl, d3, d4, d5, U, bm, bn, bo, d6, d7, d8, d9, bp, bq, br int32
	var bs, bt, bu, ea, eb, V, ec, ed, H, bv, W, bw, bx, by, ee, aN int32
	var ef, I, bz, bA, eg, eh, ei, bB, p, ej, ek, aO, aP, bC, bD, bE int32
	var bF, bG, J, C, bH, bI, c, bJ, bK, bL, bM, bN, X, el, em, Y int32
	var bO, bP, bQ, bR, en, bS, eo, bT, ep, eq, f, er, es, bU, Z, bV int32
	var et, eu, ev, ew, aa, bW, bX, bY, bZ, b0, aQ, ex, ey, g, b1, b2 int32
	var ez, b3, eA, eB, b4, b5, eC, eD, ab, b6, b7, b8, b9, eE, ca, eF int32
	var eG, cb, eH, eI, cc, cd, eJ, eK, ce, ac, eL, eM, eN, ad, cf, cg int32
	var eO, ch, eP, ci, eQ, eR, eS, ae, cj, ck, eT, cl, eU, cm, aR, eV int32
	var e, cn, co, eW, eX, af, cp, cq, cr, cs, eY, eZ, e0, e1, ct, cu int32
	var D, e2, aS, v, e3, cv, aT, cw, aU, cx, e4, ag, K, ah, e5, cy int32
	var e6, cz, e7, e8, h, cA, e9, fa, ai, cB, aV, cC, cD, cE, cF, cG int32
	var fb, fc, fd, aj, cH, cI, cJ, ak, E, cK, q, aW, fe, cL, cM, aX int32
	var cN, L, cO, aY, cP, r, s, aZ, cQ, ff, fg, al, cR, cS, cT, cU int32
	var F, fh, cV, fi, cW, fj, fk, i, cX, fl, fm, am, cY, a0, cZ, c0 int32
	var c1, c2, c3, fn, a1, fo, fp, fq, fr, fs, an, c4, c5, c6, ft, fu int32
	var fv, c7, ao, c8, c9, da, db, dc, dd, G, ap, aq, fw, fx, ar, de int32
	var df, dg, dh, di, dj, a2, fy, fz, fA, fB, dk, dl, as, dm, dn, do int32
	var dp, dq, dr, at, ds, dt, du, au, dv, dw, dx, av, dy, dz, fC, N int32
	var O, P, dA, dB, t, u, dC, k, l, n, o, dD, aw, ax, ay, az int32
	var aA, aB, aC, aD, dE, dF, w, x, y, dG, dH, dI, dJ, aE, dK, dL int32
	var aF, dM, dN, Q int32
	var fD int64
	_, _, _, _ = dX, d2, d5, fx
	dO = m.G0
	b = dO - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	a3 = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dP
	fD = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[373])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fD
	if l3 == 0 {
		goto K
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aG < 0 {
		goto i
	}
	if aG == 0 {
		goto K
	}
	switch l2 {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto ap
	default:
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 9214
	d2 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ar
	}
	bj = B + 4913
as:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bj
	if l2 < 1 {
		goto at
	}
	bk = 2
au:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bk
	if l2 < 1 {
		goto av
	}
	bl = B + 21592
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bl
	d3 = m.G15
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_Format(m, d4, B+102398, b)
	a = m.M
d:
	U = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if U == 0 {
		goto j
	}
	bm = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bm {
		goto j
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bn
	if bn != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
j:
	bo = m.G1
	Fn9710(m, bo+9194, 331, bo+2355)
	a = m.M
	Q = 0
e:
	m.G0 = b + 112
	return Q
f:
	if x == 0 {
		goto k
	}
	dG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dG {
		goto k
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dH
	if dH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	if w == 0 {
		goto l
	}
	dI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dI {
		goto l
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dJ
	if dJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aE == 0 {
		goto m
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dK {
		goto m
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dL
	if dL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
m:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aF == 0 {
		Q = y
		goto e
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dM {
		Q = y
		goto e
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dN
	if dN != 0 {
		Q = y
		goto e
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	Q = y
	goto e
N:
	dE = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dE {
		w = aB
		x = aC
		y = aD
		goto f
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dF
	if dF != 0 {
		w = aB
		x = aC
		y = aD
		goto f
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	w = aB
	x = aC
	y = aD
	goto f
n:
	if aw == 0 {
		w = ax
		x = ay
		y = az
		goto f
	}
	aA = aw
	aB = ax
	aC = ay
	aD = az
	goto N
a:
	dD = m.G1
	Fn9710(m, dD+9194, o, dD+2355)
	a = m.M
	aw = k
	ax = l
	ay = n
	az = 0
	goto n
b:
	dC = 0
	k = t
	l = dC
	n = dC
	o = u
	goto a
ax:
	d6 = m.G23
	if j == d6 {
		goto O
	}
	d7 = m.G24
	if j == d7 {
		goto O
	}
	d8 = m.G5
	if j != d8 {
		goto ay
	}
O:
	d9 = m.G23
	br = base.B2i32(j == d9)
az:
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bs {
		goto P
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bt
	if bt != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	if br != 0 {
		goto aA
	}
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bu
	ea = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eb
	V = 355
	ec = m.G6
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	H = Fn9722(m, ed, b+76, -2147483647)
	a = m.M
	if H != 0 {
		goto aB
	}
	bv = 0
	k = bv
	l = bu
	n = bv
	o = V
	goto a
g:
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bf {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bf + 1
aC:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bg
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	j = m.Env.PyObject_VectorcallMethod(m, d1, b+72, int32(-2147483647), bg)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bh {
		goto Q
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bi
	if bi != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Q:
	if j != 0 {
		goto ax
	}
	t = 0
	u = 354
	goto b
K:
	switch l2 + -1 {
	case 0:
		aL = 0
		goto R
	case 1:
		goto aD
	default:
		goto aq
	}
i:
	S = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if S == 0 {
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a9 {
		goto d
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ba
	if ba != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto d
L:
	aJ = 0
	dQ = m.G1
	dR = Fn9802(m, l3, l1+l2<<2, b+72, aJ, b+64, l2, aG, dQ+9214, aJ)
	a = m.M
	if dR < aJ {
		goto i
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if a6 != 0 {
		aK = a6
		goto aE
	}
	dS = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < a7 {
		goto aF
	}
	dT = m.G5
	*(*int32)(unsafe.Add(a, uint32(dT))) = a7 + 1
aF:
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8
	aK = a8
aE:
	if l2 != 0 {
		z = aK
		goto g
	}
	dU = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dU != 0 {
		z = aK
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 9214
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 102944
	dV = m.G15
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_Format(m, dW, R+102398, b+32)
	a = m.M
	goto i
M:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < a5 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = a5 + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	goto L
ap:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < a4 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = a4 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aH
	goto M
R:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bc {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bc + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aM
	if aL != 0 {
		z = aL
		goto g
	}
	dY = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < bd {
		goto aJ
	}
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dZ))) = bd + 1
aJ:
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = be
	z = be
	goto g
aD:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bb {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bb + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	aL = T
	goto R
ar:
	bj = B + 5666
	goto as
at:
	bk = 1
	goto au
av:
	bl = B + 102944
	goto aw
o:
	dA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dA {
		t = N
		u = P
		goto b
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dB
	if dB != 0 {
		t = N
		u = P
		goto b
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	t = N
	u = P
	goto b
ay:
	bp = 0
	bq = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if bp <= bq {
		br = bq
		goto az
	}
	N = bp
	O = j
	P = 354
	goto o
aA:
	by = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[376])))
	aN = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[377])))
	ef = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, ee, aN, ef)
	a = m.M
	if I == 0 {
		goto aL
	}
	bz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bz {
		p = I
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bz + 1
	p = I
S:
	ej = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ek = m.G28
	if ej == ek {
		goto aM
	}
	bG = b + 76
	J = p
	C = 0
	bH = -2147483648
aN:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	c = Fn9722(m, J, bG, bH)
	a = m.M
	if C == bI {
		goto p
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bJ {
		goto p
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bK
	if bK != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
p:
	bL = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bL {
		goto T
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bM
	if bM != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
T:
	if c == 0 {
		goto q
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bN {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bN + 1
aO:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	el = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	Y = m.Env.PyObject_VectorcallMethod(m, em, b+72, int32(-2147483647), X)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bO {
		goto U
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	if bP != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	if Y != 0 {
		goto aP
	}
	k = c
	l = 0
	n = X
	o = 357
	goto a
aB:
	W = 0
	Fn9836(m, H, W)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bw {
		t = W
		u = V
		goto b
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bx
	if bx != 0 {
		t = W
		u = V
		goto b
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	t = W
	u = V
	goto b
q:
	t = 0
	u = 356
	goto b
aL:
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA == 0 {
		goto aQ
	}
	eg = m.G17
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_GivenExceptionMatches(m, bA, eh)
	a = m.M
	if ei == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	bB = Fn9729(m, aN)
	a = m.M
	if bB == 0 {
		goto q
	}
	p = bB
	goto S
aM:
	aO = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bC {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bC + 1
aR:
	bD = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bD {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bD + 1
aS:
	bE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bE {
		goto V
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bF
	if bF != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
V:
	bG = b + 72
	J = aO
	C = aP
	bH = 1
	goto aN
aP:
	bQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bQ {
		goto W
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bR
	if bR != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
W:
	en = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[379])))
	eo = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(eo)+72))
	if bT == 0 {
		goto aT
	}
	ep = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, d, bS)
	a = m.M
	f = ep
aU:
	if f != 0 {
		goto aV
	}
	k = c
	l = 0
	n = X
	o = 358
	goto a
aT:
	eq = m.Env.PyObject_GetAttr(m, d, bS)
	a = m.M
	f = eq
	goto aU
aV:
	er = *(*int32)(unsafe.Add(a, uint32(f)+4))
	es = m.G12
	if er != es {
		goto aW
	}
	bU = *(*int32)(unsafe.Add(a, uint32(f)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bU <= Z {
		goto X
	}
	if Z <= bU>>1 {
		goto X
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bV {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bV + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Z + 1
	et = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(et+Z<<2))) = c
h:
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bY {
		goto Y
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bZ
	if bZ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Y:
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b0 + 1
aY:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aQ
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	g = m.Env.PyObject_VectorcallMethod(m, ey, b+72, int32(-2147483647), aQ)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b1 {
		goto Z
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b2
	if b2 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Z:
	if g != 0 {
		goto aZ
	}
	k = c
	l = aQ
	n = 0
	o = 359
	goto a
aW:
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	aa = m.Env.PyObject_VectorcallMethod(m, ew, b+72, int32(-2147483646), int32(0))
	a = m.M
	if aa != 0 {
		goto a0
	}
	N = c
	O = f
	P = 358
	goto o
X:
	eu = m.Env.PyList_Append(m, f, c)
	a = m.M
	if 0 <= eu {
		goto h
	}
	N = c
	O = f
	P = 358
	goto o
a0:
	bW = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bW {
		goto h
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bX
	if bX != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto h
aZ:
	ez = m.G24
	b3 = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < b3 {
		goto a1
	}
	eA = m.G24
	*(*int32)(unsafe.Add(a, uint32(eA))) = b3 + 1
a1:
	eB = m.G5
	if z != eB {
		goto a2
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b4 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b4 + 1
a3:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b5
	eC = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	ab = m.Env.PyObject_VectorcallMethod(m, eD, b+72, int32(-2147483647), b5)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b6 {
		goto aa
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b7
	if b7 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	if ab != 0 {
		goto a4
	}
	ak = 363
r:
	E = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(E)+92))
	q = *(*int32)(unsafe.Add(a, uint32(cK)))
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(cK))) = aW
	if q == aW {
		goto a5
	}
	fe = m.G5
	if q != fe {
		goto a6
	}
a5:
	if q == 0 {
		goto s
	}
	cL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cL {
		goto s
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cM
	if cM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	cP = 0
	r = cP
	s = cP
	aZ = aW
a7:
	Fn9711(m, E, b+108, b+104, b+100)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cQ {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cQ + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	ff = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	al = m.Env.PyObject_VectorcallMethod(m, fg, b+72, int32(-2147483646), int32(0))
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cR {
		goto ab
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cS
	if cS != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ab:
	if al != 0 {
		goto a9
	}
	dk = 373
ba:
	dl = *(*int32)(unsafe.Add(a, uint32(E)+92))
	as = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = aZ
	if as == 0 {
		goto t
	}
	dm = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dm {
		goto t
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dn
	if dn != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
t:
	if s == 0 {
		goto u
	}
	do = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < do {
		goto u
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dp
	if dp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	if r == 0 {
		goto v
	}
	dq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dq {
		goto v
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dr
	if dr != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	at = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if at == 0 {
		goto w
	}
	ds = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ds {
		goto w
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dt
	if dt != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
w:
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = du
	au = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if au == du {
		goto x
	}
	dv = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dv {
		goto x
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dw
	if dw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
x:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dx
	av = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if av == dx {
		goto y
	}
	dy = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dy {
		goto y
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dz
	if dz != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	fC = m.G24
	k = c
	l = fC
	n = g
	o = dk
	goto a
c:
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cn {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cn + 1
bb:
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < co {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = co + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	eW = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	af = m.Env.PyObject_VectorcallMethod(m, eX, b+72, int32(-2147483646), int32(0))
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cp {
		goto ac
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cq
	if cq != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ac:
	if af != 0 {
		goto bd
	}
	k = c
	l = e
	n = g
	o = 373
	goto a
z:
	eV = m.G24
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
	e = aR
	goto c
a2:
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[383])))
	ce = Fn9863(m, z, eK)
	a = m.M
	if 0 <= ce {
		goto be
	}
	ak = 366
	goto r
a4:
	b8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b8 {
		goto ad
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b9
	if b9 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ad:
	eE = m.G23
	ca = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < ca {
		goto bf
	}
	eF = m.G23
	*(*int32)(unsafe.Add(a, uint32(eF))) = ca + 1
bf:
	eG = m.G24
	cb = *(*int32)(unsafe.Add(a, uint32(eG)))
	eH = m.G23
	if 1073741823 < cb {
		e = eH
		goto c
	}
	eI = m.G24
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = cc
	cd = m.G23
	if cc == 0 {
		aR = cd
		goto z
	}
	e = cd
	goto c
be:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if ce == 0 {
		goto bg
	}
	if 1073741823 < ac {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
bh:
	eL = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eL
	eM = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	ad = m.Env.PyObject_VectorcallMethod(m, eN, b+72, int32(-2147483646), int32(0))
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cf {
		goto ae
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cg
	if cg != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ae:
	if ad != 0 {
		goto bi
	}
	ak = 367
	goto r
bg:
	if 1073741823 < ac {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	eQ = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eQ
	eR = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	ae = m.Env.PyObject_VectorcallMethod(m, eS, b+72, int32(-2147483645), int32(0))
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cj {
		goto af
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ck
	if ck != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	if ae != 0 {
		goto bk
	}
	ak = 370
	goto r
bi:
	eO = m.G24
	ch = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < ch {
		e = ad
		goto c
	}
	eP = m.G24
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = ci
	if ci == 0 {
		aR = ad
		goto z
	}
	e = ad
	goto c
bk:
	eT = m.G24
	cl = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < cl {
		e = ae
		goto c
	}
	eU = m.G24
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = cm
	if cm != 0 {
		e = ae
		goto c
	}
	aR = ae
	goto z
bd:
	cr = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cr {
		goto ag
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cs
	if cs != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ag:
	eY = m.G23
	if e == eY {
		goto ah
	}
	eZ = m.G24
	if e == eZ {
		goto ah
	}
	e0 = m.G5
	if e != e0 {
		goto bl
	}
ah:
	e1 = m.G23
	cu = base.B2i32(e == e1)
bm:
	if cu == 0 {
		goto bn
	}
	aA = c
	aB = e
	aC = g
	aD = e
	goto N
bl:
	ct = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= ct {
		cu = ct
		goto bm
	}
	k = c
	l = e
	n = g
	o = 374
	goto a
bn:
	D = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	e2 = *(*int32)(unsafe.Add(a, uint32(D)+92))
	aS = e2
bo:
	v = *(*int32)(unsafe.Add(a, uint32(aS)))
	if v == 0 {
		goto bp
	}
	e3 = m.G5
	if v != e3 {
		goto bq
	}
bp:
	cv = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if cv != 0 {
		aS = cv
		goto bo
	}
	aT = 0
	ag = aT
	K = aT
	ah = aT
br:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	e5 = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[379])))
	e6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(e6)+72))
	if cz == 0 {
		goto bs
	}
	e7 = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, d, cy)
	a = m.M
	h = e7
bt:
	if h == 0 {
		goto ai
	}
	cA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cA {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cA + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	ai = m.Env.PyObject_VectorcallMethod(m, fa, b+72, int32(-2147483646), int32(0))
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cB {
		goto A
	}
	aV = cB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	if aV != 0 {
		cD = aV
		goto bv
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cC {
		goto A
	}
	cD = cC
bv:
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cE
	if cE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	if ai == 0 {
		goto ai
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cF {
		goto aj
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cG
	if cG != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aj:
	Fn9694(m, ah)
	a = m.M
	Fn9694(m, ag)
	a = m.M
	Fn9694(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	aw = c
	ax = e
	ay = g
	az = e
	goto n
bq:
	cw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cw {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cw + 1
bw:
	aU = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cx {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cx + 1
bx:
	e4 = m.Env.PyException_GetTraceback(m, v)
	a = m.M
	ag = v
	K = e4
	ah = aU
	goto br
bs:
	e8 = m.Env.PyObject_GetAttr(m, d, cy)
	a = m.M
	h = e8
	goto bt
ai:
	fb = m.G35
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = Fn9709(m, D, fc)
	a = m.M
	if fd == 0 {
		goto by
	}
	aj = *(*int32)(unsafe.Add(a, uint32(D)+88))
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(D)+88)) = cH
	if aj == cH {
		goto B
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cI {
		goto B
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cJ
	if cJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
B:
	Fn9712(m, D, ah, ag, K)
	a = m.M
	aw = c
	ax = e
	ay = g
	az = e
	goto n
by:
	Fn9712(m, D, ah, ag, K)
	a = m.M
	k = c
	l = e
	n = g
	o = 376
	goto a
a6:
	aX = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cN {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cN + 1
bz:
	L = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if L != 0 {
		goto bA
	}
	aY = 0
ak:
	r = aY
	s = aX
	aZ = q
	goto a7
bA:
	cO = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cO {
		aY = L
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cO + 1
	aY = L
	goto ak
a9:
	cT = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cT {
		goto al
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cU
	if cU != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
al:
	F = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn9708(m, F, b+96, b+92, b+88)
	a = m.M
	fh = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[379])))
	fi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(fi)+72))
	if cW == 0 {
		goto bB
	}
	fj = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, d, cV)
	a = m.M
	i = fj
bC:
	if i == 0 {
		goto am
	}
	cX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cX {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cX + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	am = m.Env.PyObject_VectorcallMethod(m, fm, b+72, int32(-2147483646), int32(0))
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cY {
		goto C
	}
	a0 = cY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a0
	if a0 != 0 {
		c0 = a0
		goto bE
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cZ {
		goto C
	}
	c0 = cZ
bE:
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c1
	if c1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	if am == 0 {
		goto am
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c2 {
		goto an
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c3
	if c3 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
an:
	fn = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn9694(m, fn)
	a = m.M
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a1
	fo = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn9694(m, fo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a1
	fp = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn9694(m, fp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a1
bF:
	c7 = *(*int32)(unsafe.Add(a, uint32(E)+92))
	ao = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = aZ
	if ao == 0 {
		goto D
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c8 {
		goto D
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c9
	if c9 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
D:
	if s == 0 {
		goto E
	}
	da = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < da {
		goto E
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = db
	if db != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
E:
	if r == 0 {
		goto F
	}
	dc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dc {
		goto F
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dd
	if dd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
F:
	G = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aq == 0 {
		goto ao
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	if fw == G {
		goto ao
	}
	fx = m.Env.PyException_SetTraceback(m, aq, G)
	a = m.M
ao:
	ar = *(*int32)(unsafe.Add(a, uint32(E)+88))
	*(*int32)(unsafe.Add(a, uint32(E)+88)) = aq
	if ar == 0 {
		goto G
	}
	de = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < de {
		goto G
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = df
	if df != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
G:
	if ap == 0 {
		goto H
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dg {
		goto H
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dh
	if dh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
H:
	if G == 0 {
		goto I
	}
	di = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < di {
		goto I
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dj
	if dj != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
I:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a2
	fy = m.G24
	k = c
	l = fy
	n = g
	o = ak
	goto a
bB:
	fk = m.Env.PyObject_GetAttr(m, d, cV)
	a = m.M
	i = fk
	goto bC
bG:
	fz = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fB = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn9712(m, F, fz, fA, fB)
	a = m.M
	dk = 376
	goto ba
am:
	fq = m.G35
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = Fn9709(m, F, fr)
	a = m.M
	if fs == 0 {
		goto bG
	}
	an = *(*int32)(unsafe.Add(a, uint32(F)+88))
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = c4
	if an == c4 {
		goto J
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c5 {
		goto J
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c6
	if c6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
J:
	ft = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fu = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fv = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn9712(m, F, ft, fu, fv)
	a = m.M
	goto bF
}
func Fn10869(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eW, c, bP, eX, a5, a6, bQ, a7, bR, eY, eZ, P, e0, bS, e1, bT int32
	var aU, bU, e2, bV, e3, aV, bW, a8, Y, bX, e4, bY, e5, bZ, a9, e6 int32
	var b0, e7, Z, e8, b1, b2, e9, fa, fb, b3, b4, aW, b5, b6, b7, aX int32
	var b8, v, w, b9, ca, aY, fc, fd, y, cb, ba, fe, ff, i, cc, cd int32
	var fg, fh, fi, ce, bb, cf, cg, ch, fj, fk, fl, fm, fn, fo, ci, bc int32
	var cj, ck, fp, cl, aa, E, fq, fr, x, Q, cm, cn, co, fs, bd, ft int32
	var ab, cp, fu, cq, cr, fv, fw, fx, be, fy, ac, bf, cs, fz, fA, ct int32
	var fB, bg, fC, ad, cu, cv, fD, fE, fF, cw, F, cx, cy, cz, cA, cB int32
	var fG, bh, fH, ae, cC, cD, fI, fJ, fK, cE, u, cF, fL, fM, R, bi int32
	var cG, cH, cI, fN, fO, fP, fQ, fR, fS, fT, fU, cJ, cK, fV, S, bj int32
	var cL, cM, cN, cO, b, cP, cQ, fW, fX, fY, fZ, f0, f1, bk, f2, z int32
	var cR, cS, f3, f4, cT, cU, cV, cW, f5, f6, cX, f7, cY, f8, d, e int32
	var f9, ga, gb, cZ, bl, c0, c1, c2, gc, gd, ge, gf, gg, c3, bm, gh int32
	var gi, af, G, c4, gj, gk, f, bn, c5, c6, gl, gm, c7, c8, c9, da int32
	var gn, gp, gq, gr, bo, g, gs, gt, db, dc, dd, de, gu, gv, gw, gx int32
	var bp, df, h, gy, dg, gz, bq, gA, ag, dh, di, gB, gC, gD, gE, gF int32
	var dj, A, gG, gH, br, bs, dk, dl, dm, dn, ah, T, do, dp, dq, dr int32
	var ds, dt, du, dv, gI, gJ, dw, gK, dx, gL, t, gM, gN, H, gO, gP int32
	var U, I, dy, dz, dA, dB, gQ, gR, V, J, dC, dD, dE, dF, gS, gT int32
	var W, K, dG, dH, dI, dJ, dK, gU, bt, gV, ai, dL, dM, gW, gX, gY int32
	var dN, L, aj, dO, dP, dQ, dR, dS, gZ, bu, g0, ak, dT, dU, g1, g2 int32
	var g3, dV, B, g4, dW, g5, dX, g6, g7, C, dY, dZ, g8, g9, bv, bw int32
	var d0, d1, d2, d3, d4, al, X, d5, d6, d7, d8, d9, ea, aZ, a0, a1 int32
	var eb, ec, bx, ed, ee, a2, am, an, ao, ap, aq, ar, as, at, au, av int32
	var ef, eg, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, eh, ei, by, bz int32
	var bA, bB, bC, bD, bE, bF, bG, bH, ej, aG, aH, aI, aJ, bI, bJ, bK int32
	var bL, bM, ek, el, em, en, eo, ep, eq, j, k, l, n, o, p, q int32
	var r, s, er, aK, aL, aM, aN, aO, aP, aQ, aR, aS, es, et, eu, ev int32
	var ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, D, N, O, eI int32
	var eJ, eK, eL, a3, eM, eN, a4, eO, eP, aT int32
	var ha, hb, hc, eQ, bN, eR, eS, hd, he, eT, eU, hf, hg, eV, bO int64
	var hh float64
	_, _ = e8, fb
	eW = m.G0
	c = eW - 48
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	bP = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = eX
	ha = *(*int64)(unsafe.Add(a, uint32(bP)+uint32(_consts[386])))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ha
	if l3 == 0 {
		goto C
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a5 <= -1 {
		goto b
	}
	if a5 == 0 {
		goto C
	}
	switch l2 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto aA
	default:
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + 94594
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Z + 21592
	e8 = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto aC
	}
	b1 = Z + 4913
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b1
	if l2 < 0 {
		goto aE
	}
	b2 = 2
aF:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b2
	e9 = m.G15
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = m.Env.PyErr_Format(m, fa, Z+102398, c)
	a = m.M
b:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aW == 0 {
		goto l
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < b5 {
		goto l
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = b6
	if b6 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
l:
	b7 = m.G1
	Fn10645(m, b7+94589, 796, b7+2510)
	a = m.M
	aT = 0
d:
	m.G0 = c + 48
	return aT
m:
	b9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b9 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = b9 + 1
aG:
	ca = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ca {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ca + 1
aH:
	aY = 0
	fc = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[387])))
	y = Fn10631(m, fd, aY, aY)
	a = m.M
	if y == aY {
		goto aI
	}
	cb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cb {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = cb + 1
aJ:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ba
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = y
	i = m.Env.PyObject_VectorcallMethod(m, ff, c+24, int32(-2147483647), ba)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cc {
		goto F
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cd
	if cd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
F:
	if i != 0 {
		goto aK
	}
	ej = 807
aL:
	aG = ba
	aH = v
	aI = ej
	aJ = 0
e:
	bI = aG
	bJ = aH
	bK = aI
	bL = aJ
	bM = 0
G:
	ek = bI
	el = bJ
	em = bK
	en = bL
	eo = 0
	ep = bM
aM:
	eq = 0
	j = ek
	k = el
	l = w
	n = eq
	o = em
	p = en
	q = eq
	r = eo
	s = ep
a:
	er = m.G1
	Fn10645(m, er+94589, o, er+2510)
	a = m.M
	aK = j
	aL = 0
	aM = k
	aN = l
	aO = n
	aP = p
	aQ = q
	aR = r
	aS = s
aN:
	es = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < es {
		goto H
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = et
	if et != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
H:
	if i == 0 {
		goto n
	}
	eu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eu {
		goto n
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ev
	if ev != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if aK == 0 {
		goto o
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ew {
		goto o
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ex
	if ex != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
o:
	if aP == 0 {
		goto p
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ey {
		goto p
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ez
	if ez != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
p:
	if aS == 0 {
		goto q
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eA {
		goto q
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eB
	if eB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
q:
	if aR == 0 {
		goto r
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eC {
		goto r
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eD
	if eD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
r:
	if aQ == 0 {
		goto s
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eE {
		goto s
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eF
	if eF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
s:
	if aO == 0 {
		D = aL
		N = aM
		O = aN
		goto f
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eG {
		D = aL
		N = aM
		O = aN
		goto f
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eH
	if eH != 0 {
		D = aL
		N = aM
		O = aN
		goto f
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	D = aL
	N = aM
	O = aN
f:
	eI = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eI {
		goto I
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eJ
	if eJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
I:
	eK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eK {
		goto J
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eL
	if eL != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
J:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if a3 == 0 {
		goto t
	}
	eM = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eM {
		goto t
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eN
	if eN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
t:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if a4 == 0 {
		aT = D
		goto d
	}
	eO = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eO {
		aT = D
		goto d
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eP
	if eP != 0 {
		aT = D
		goto d
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	aT = D
	goto d
g:
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = b8
	v = b8
	w = aX
	goto m
aO:
	if P == 0 {
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b3 {
		goto b
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b4
	if b4 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto b
C:
	switch l2 {
	case 0:
		goto aP
	case 1:
		a8 = 0
		goto K
	case 2:
		goto aQ
	default:
		goto aB
	}
D:
	eY = m.G1
	eZ = Fn10745(m, l3, l1+l2<<2, c+24, c+40, l2, a5, eY+94594)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if eZ < 0 {
		goto aO
	}
	if P != 0 {
		aU = P
		goto aR
	}
	e0 = m.G5
	bS = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < bS {
		goto aS
	}
	e1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e1))) = bS + 1
aS:
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bT
	aU = bT
aR:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if bU != 0 {
		v = bU
		w = aU
		goto m
	}
	e2 = m.G5
	bV = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < bV {
		aX = aU
		goto g
	}
	e3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e3))) = bV + 1
	aX = aU
	goto g
E:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bR = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bR {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bR + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = a7
	goto D
aA:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bQ {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bQ + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = a6
	goto E
L:
	e6 = m.G5
	b0 = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < b0 {
		aX = a9
		goto g
	}
	e7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e7))) = b0 + 1
	aX = a9
	goto g
aP:
	e4 = m.G5
	bY = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < bY {
		goto aV
	}
	e5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e5))) = bY + 1
aV:
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bZ
	a9 = bZ
	goto L
K:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	bX = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bX {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bX + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = Y
	if a8 != 0 {
		v = a8
		w = Y
		goto m
	}
	a9 = Y
	goto L
aQ:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bW {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bW + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aV
	a8 = aV
	goto K
aC:
	b1 = Z + 5666
	goto aD
aE:
	b2 = 0
	goto aF
u:
	fq = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[390])))
	x = Fn10865(m, E, fr)
	a = m.M
	if x != 0 {
		goto aY
	}
	Q = 0
	aw = Q
	ax = E
	ay = v
	az = w
	aA = Q
	aB = 810
	aC = Q
	aD = Q
	aE = Q
	aF = Q
M:
	eh = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eh {
		j = aw
		k = ay
		l = az
		n = aA
		o = aB
		p = aC
		q = aD
		r = aE
		s = aF
		goto a
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ei
	if ei != 0 {
		j = aw
		k = ay
		l = az
		n = aA
		o = aB
		p = aC
		q = aD
		r = aE
		s = aF
		goto a
	}
	by = aw
	bz = ax
	bA = ay
	bB = az
	bC = aA
	bD = aB
	bE = aC
	bF = aD
	bG = aE
	bH = aF
N:
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	j = by
	k = bA
	l = bB
	n = bC
	o = bD
	p = bE
	q = bF
	r = bG
	s = bH
	goto a
h:
	if aa != 0 {
		E = aa
		goto u
	}
	ej = 810
	goto aL
aI:
	cl = m.G1
	Fn10645(m, cl+94589, 806, cl+2510)
	a = m.M
	D = aY
	N = v
	O = w
	goto f
aK:
	fg = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fh = m.G25
	fi = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[389])))
	if fg != fh {
		goto aZ
	}
	bb = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if bb&1 == 0 {
		goto a0
	}
	cf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cf {
		E = i
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cf + 1
	E = i
	goto u
a1:
	ci = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if cg != 0 {
		goto a2
	}
	bc = ci
a3:
	cj = 100
	ck = base.I32_div_s(bc, cj)
	fp = m.Env.PyLong_FromLong(m, ck-base.B2i32(bc < ck*cj))
	a = m.M
	aa = fp
	goto h
aZ:
	fo = m.Env.PyNumber_FloorDivide(m, i, ce)
	a = m.M
	aa = fo
	goto h
a0:
	cg = bb & 2
	ch = int32(uint32(bb) >> 3)
	if ch == 1 {
		goto a1
	}
	if ch != 2 {
		goto a4
	}
	hb = int64(*(*uint32)(unsafe.Add(a, uint32(i)+16)))
	hc = int64(*(*uint32)(unsafe.Add(a, uint32(i)+12)))
	eQ = hb<<30 | hc
	if cg != 0 {
		goto a5
	}
	bN = eQ
a6:
	eR = 100
	eS = base.I64_div_s(bN, eR)
	fj = m.Env.PyLong_FromLongLong(m, eS-base.I64_extend_i32_u(base.B2i32(bN < eS*eR)))
	a = m.M
	aa = fj
	goto h
a4:
	fk = m.G25
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+48))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+116))
	fn = m.T0[fm].(func(*base.Module, int32, int32) int32)(m, i, ce)
	a = m.M
	aa = fn
	goto h
a5:
	bN = 0 - eQ
	goto a6
a2:
	bc = 0 - ci
	goto a3
aY:
	cm = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cm {
		goto O
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cn
	if cn != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
O:
	co = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[391])))
	bd = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[392])))
	ft = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, fs, bd, ft)
	a = m.M
	if ab == 0 {
		goto a7
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ab)))
	if cp < 1073741824 {
		goto a8
	}
	fu = m.G5
	if ab != fu {
		goto v
	}
	b = x
i:
	cP = 0
	cQ = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[391])))
	fX = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[392])))
	fY = m.Env.PyDict_SetItem(m, fW, fX, b)
	a = m.M
	if cP <= fY {
		goto a9
	}
	aG = b
	aH = v
	aI = 813
	aJ = cP
	goto e
j:
	aG = x
	aH = v
	aI = 811
	aJ = 0
	goto e
w:
	ef = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ef {
		j = am
		k = ao
		l = ap
		n = aq
		o = ar
		p = as
		q = at
		r = au
		s = av
		goto a
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eg
	if eg == 0 {
		by = am
		bz = an
		bA = ao
		bB = ap
		bC = aq
		bD = ar
		bE = as
		bF = at
		bG = au
		bH = av
		goto N
	}
	j = am
	k = ao
	l = ap
	n = aq
	o = ar
	p = as
	q = at
	r = au
	s = av
	goto a
P:
	a2 = 0
	am = x
	an = ed
	ao = v
	ap = w
	aq = cx
	ar = ee
	as = a2
	at = a2
	au = a2
	av = a2
	goto w
Q:
	aG = x
	aH = v
	aI = 812
	aJ = 0
	goto e
v:
	ct = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[391])))
	bg = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[392])))
	fC = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, fB, bg, fC)
	a = m.M
	if ad == 0 {
		goto ba
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cu {
		F = ad
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cu + 1
	F = ad
R:
	cx = 0
	cy = Fn10760(m, x, F)
	a = m.M
	if cx <= cy {
		goto bb
	}
	ed = F
	ee = 811
	goto P
S:
	if 1073741823 < bf {
		goto T
	}
	cs = bf + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cs
	if cs != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	fz = m.G5
	if ac != fz {
		goto v
	}
	b = x
	goto i
a7:
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto bc
	}
	fv = m.G17
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_GivenExceptionMatches(m, cr, fw)
	a = m.M
	if fx == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bc:
	be = Fn10651(m, bd)
	a = m.M
	if be == 0 {
		goto j
	}
	fy = *(*int32)(unsafe.Add(a, uint32(be)))
	ac = be
	bf = fy
	goto S
a8:
	cq = cp + 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cq
	ac = ab
	bf = cq
	goto S
T:
	fA = m.G5
	if ac == fA {
		b = x
		goto i
	}
	goto v
ba:
	cv = m.Env.PyErr_Occurred(m)
	a = m.M
	if cv == 0 {
		goto bd
	}
	fD = m.G17
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = m.Env.PyErr_GivenExceptionMatches(m, cv, fE)
	a = m.M
	if fF == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bd:
	cw = Fn10651(m, bg)
	a = m.M
	if cw == 0 {
		goto j
	}
	F = cw
	goto R
bb:
	cz = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cz {
		goto U
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cA
	if cA != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
U:
	if cy == 0 {
		b = x
		goto i
	}
	cB = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[391])))
	bh = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[392])))
	fH = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, fG, bh, fH)
	a = m.M
	if ae == 0 {
		goto be
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cC {
		u = ae
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cC + 1
	u = ae
V:
	cF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fL = m.G25
	fM = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[401])))
	if cF != fL {
		goto bf
	}
	bi = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if bi&1 == 0 {
		goto bg
	}
	cG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cG {
		bj = R
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cG + 1
	bj = R
W:
	cL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cL {
		goto X
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cM
	if cM != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
X:
	cN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cN {
		goto Y
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cO
	if cO != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Y:
	b = bj
	goto i
be:
	cD = m.Env.PyErr_Occurred(m)
	a = m.M
	if cD == 0 {
		goto bh
	}
	fI = m.G17
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = m.Env.PyErr_GivenExceptionMatches(m, cD, fJ)
	a = m.M
	if fK == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bh:
	cE = Fn10651(m, bh)
	a = m.M
	if cE == 0 {
		goto Q
	}
	u = cE
	goto V
c:
	if S != 0 {
		bj = S
		goto W
	}
	ed = u
	ee = 812
	goto P
bi:
	cJ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if cH != 0 {
		goto bj
	}
	cK = cJ
bk:
	fV = m.Env.PyLong_FromLong(m, cK+1)
	a = m.M
	S = fV
	goto c
bf:
	fS = m.G22
	if cF != fS {
		goto bl
	}
	hh = *(*float64)(unsafe.Add(a, uint32(u)+8))
	fT = m.Env.PyFloat_FromDouble(m, base.F64_add(hh, float64(1)))
	a = m.M
	S = fT
	goto c
bg:
	cH = bi & 2
	cI = int32(uint32(bi) >> 3)
	if cI == 1 {
		goto bi
	}
	if cI != 2 {
		goto bm
	}
	hd = int64(*(*uint32)(unsafe.Add(a, uint32(u)+16)))
	he = int64(*(*uint32)(unsafe.Add(a, uint32(u)+12)))
	eT = hd<<30 | he
	if cH != 0 {
		goto bn
	}
	eU = eT
bo:
	fN = m.Env.PyLong_FromLongLong(m, eU+1)
	a = m.M
	S = fN
	goto c
bm:
	fO = m.G25
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+48))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = m.T0[fQ].(func(*base.Module, int32, int32) int32)(m, u, R)
	a = m.M
	S = fR
	goto c
bn:
	eU = 0 - eT
	goto bo
bl:
	fU = m.Env.PyNumber_Add(m, u, R)
	a = m.M
	S = fU
	goto c
bj:
	cK = 0 - cJ
	goto bk
a9:
	fZ = m.G5
	if v != fZ {
		d = v
		e = 0
		goto Z
	}
	f0 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[402])))
	bk = 0
	f2 = m.G5
	z = Fn10631(m, f1, bk, bk)
	a = m.M
	if z != 0 {
		goto bp
	}
	aG = b
	aH = f2
	aI = 815
	aJ = bk
	goto e
Z:
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ga = m.G25
	gb = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[393])))
	if f9 != ga {
		goto x
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bl&1 == 0 {
		goto bq
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c0 {
		G = b
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c0 + 1
	G = b
aa:
	c4 = 0
	gj = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[394])))
	f = Fn10831(m, G, gk, c4)
	a = m.M
	if f != 0 {
		goto br
	}
	bn = 0
	aw = b
	ax = G
	ay = d
	az = w
	aA = c4
	aB = 817
	aC = e
	aD = bn
	aE = bn
	aF = bn
	goto M
bp:
	cR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cR {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cR + 1
bs:
	cS = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z
	cT = 0
	cU = m.Env.PyObject_VectorcallMethod(m, f4, c+24, int32(-2147483646), cT)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cV {
		goto ab
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cW
	if cW != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ab:
	f5 = m.G5
	if cU == 0 {
		bI = b
		bJ = f5
		bK = 816
		bL = z
		bM = cT
		goto G
	}
	f6 = m.G5
	cX = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < cX {
		goto ac
	}
	f7 = m.G5
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(f7))) = cY
	if cY != 0 {
		goto ac
	}
	f8 = m.G5
	m.Env.X_Py_Dealloc(m, f8)
	a = m.M
ac:
	d = cU
	e = z
	goto Z
k:
	if af != 0 {
		G = af
		goto aa
	}
	bI = b
	bJ = d
	bK = 817
	bL = e
	bM = 0
	goto G
bt:
	gi = m.Env.PyLong_FromLong(m, int32(uint32(bm)>>12))
	a = m.M
	af = gi
	goto k
x:
	gh = m.Env.PyNumber_Rshift(m, b, cZ)
	a = m.M
	af = gh
	goto k
bq:
	c1 = bl & 2
	c2 = int32(uint32(bl) >> 3)
	if c2 == 1 {
		goto bu
	}
	if c2 != 2 {
		goto bv
	}
	hf = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	hg = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	eV = hf<<30 | hg
	if c1 != 0 {
		goto bw
	}
	bO = eV
bx:
	if bO < 0 {
		goto x
	}
	gc = m.Env.PyLong_FromLongLong(m, int64(uint64(bO)>>12))
	a = m.M
	af = gc
	goto k
bu:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c1 != 0 {
		goto by
	}
	bm = c3
bz:
	if 0 <= bm {
		goto bt
	}
	goto x
bv:
	gd = m.G25
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+48))
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+48))
	gg = m.T0[gf].(func(*base.Module, int32, int32) int32)(m, b, cZ)
	a = m.M
	af = gg
	goto k
bw:
	bO = 0 - eV
	goto bx
by:
	bm = 0 - c3
	goto bz
br:
	c5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c5 {
		goto ad
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c6
	if c6 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ad:
	gl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gm = m.G25
	if gl != gm {
		goto bA
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c7&1 == 0 {
		goto bB
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c8 {
		g = b
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c8 + 1
	g = b
ae:
	gs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gt = m.G25
	if gs != gt {
		goto bC
	}
	db = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if db&1 == 0 {
		goto bD
	}
	dc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dc {
		h = d
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dc + 1
	h = d
af:
	gy = m.G5
	if w != gy {
		t = w
		goto bE
	}
	dg = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[391])))
	bq = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[405])))
	gA = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, gz, bq, gA)
	a = m.M
	if ag == 0 {
		goto bF
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dh {
		A = ag
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dh + 1
	A = ag
ag:
	gG = *(*int32)(unsafe.Add(a, uint32(A)+4))
	gH = m.G28
	if gG == gH {
		goto bG
	}
	ah = A
	T = 0
	do = c + 28
	dp = -2147483648
bH:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dq
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = T
	dr = Fn10635(m, ah, do, dp)
	a = m.M
	if T == dq {
		goto y
	}
	ds = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ds {
		goto y
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dt
	if dt != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
y:
	du = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < du {
		goto ah
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dv
	if dv != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ah:
	gI = m.G5
	if dr == 0 {
		bx = gI
		goto z
	}
	gJ = m.G5
	dw = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < dw {
		goto ai
	}
	gK = m.G5
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(gK))) = dx
	if dx != 0 {
		goto ai
	}
	gL = m.G5
	m.Env.X_Py_Dealloc(m, gL)
	a = m.M
ai:
	t = dr
bE:
	gM = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[397])))
	H = m.Env.PyNumber_Lshift(m, f, gN)
	a = m.M
	if H != 0 {
		goto bI
	}
	j = b
	k = d
	l = t
	n = 0
	o = 824
	p = e
	q = h
	r = g
	s = f
	goto a
aj:
	if bo != 0 {
		g = bo
		goto ae
	}
	ek = b
	el = d
	em = 818
	en = e
	eo = 0
	ep = f
	goto aM
bA:
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[395])))
	gr = m.Env.PyNumber_And(m, b, gq)
	a = m.M
	bo = gr
	goto aj
bB:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c7&2 == 0 {
		da = c9
		goto bJ
	}
	da = 1073741824 - c9
bJ:
	gn = m.Env.PyLong_FromLong(m, da&4095)
	a = m.M
	bo = gn
	goto aj
ak:
	if bp != 0 {
		h = bp
		goto af
	}
	df = 0
	j = b
	k = d
	l = w
	n = df
	o = 819
	p = e
	q = df
	r = g
	s = f
	goto a
bC:
	gv = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[396])))
	gx = m.Env.PyNumber_And(m, d, gw)
	a = m.M
	bp = gx
	goto ak
bD:
	dd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if db&2 == 0 {
		de = dd
		goto bK
	}
	de = 1073741824 - dd
bK:
	gu = m.Env.PyLong_FromLong(m, de&16383)
	a = m.M
	bp = gu
	goto ak
z:
	j = b
	k = d
	l = bx
	n = 0
	o = 821
	p = e
	q = h
	r = g
	s = f
	goto a
bF:
	di = m.Env.PyErr_Occurred(m)
	a = m.M
	if di == 0 {
		goto bL
	}
	gB = m.G17
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = m.G5
	gE = m.Env.PyErr_GivenExceptionMatches(m, di, gC)
	a = m.M
	if gE == 0 {
		bx = gD
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bL:
	gF = m.G5
	dj = Fn10651(m, bq)
	a = m.M
	if dj == 0 {
		bx = gF
		goto z
	}
	A = dj
	goto ag
bG:
	br = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dk {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = dk + 1
bM:
	dl = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < dl {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = dl + 1
bN:
	dm = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dm {
		goto al
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dn
	if dn != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
al:
	ah = br
	T = bs
	do = c + 24
	dp = 1
	goto bH
bI:
	gO = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[398])))
	U = m.Env.PyNumber_Lshift(m, g, gP)
	a = m.M
	if U == 0 {
		j = b
		k = d
		l = t
		n = H
		o = 825
		p = e
		q = h
		r = g
		s = f
		goto a
	}
	I = Fn10759(m, H, U, 1)
	a = m.M
	if I == 0 {
		am = b
		an = U
		ao = d
		ap = t
		aq = H
		ar = 825
		as = e
		at = h
		au = g
		av = f
		goto w
	}
	dy = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dy {
		goto am
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dz
	if dz != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
am:
	dA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dA {
		goto an
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dB
	if dB != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
an:
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[399])))
	V = Fn10758(m, h, gR, 48)
	a = m.M
	if V == 0 {
		j = b
		k = d
		l = t
		n = I
		o = 826
		p = e
		q = h
		r = g
		s = f
		goto a
	}
	J = Fn10759(m, I, V, 1)
	a = m.M
	if J != 0 {
		goto bO
	}
	aZ = V
	a0 = I
	a1 = 826
bP:
	eb = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eb {
		j = b
		k = d
		l = t
		n = a0
		o = a1
		p = e
		q = h
		r = g
		s = f
		goto a
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ec
	if ec != 0 {
		j = b
		k = d
		l = t
		n = a0
		o = a1
		p = e
		q = h
		r = g
		s = f
		goto a
	}
	by = b
	bz = aZ
	bA = d
	bB = t
	bC = a0
	bD = a1
	bE = e
	bF = h
	bG = g
	bH = f
	goto N
bO:
	dC = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dC {
		goto ao
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dD
	if dD != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ao:
	dE = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dE {
		goto ap
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dF
	if dF != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ap:
	gS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[394])))
	W = Fn10831(m, t, gT, 0)
	a = m.M
	if W == 0 {
		j = b
		k = d
		l = t
		n = J
		o = 827
		p = e
		q = h
		r = g
		s = f
		goto a
	}
	K = Fn10759(m, J, W, 1)
	a = m.M
	if K == 0 {
		am = b
		an = W
		ao = d
		ap = t
		aq = J
		ar = 827
		as = e
		at = h
		au = g
		av = f
		goto w
	}
	dG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dG {
		goto aq
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dH
	if dH != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aq:
	dI = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dI {
		goto ar
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dJ
	if dJ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ar:
	dK = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[391])))
	bt = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[400])))
	gV = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, gU, bt, gV)
	a = m.M
	if ai == 0 {
		goto bQ
	}
	dL = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dL {
		L = ai
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dL + 1
	L = ai
as:
	aj = Fn10759(m, K, L, 1)
	a = m.M
	if aj != 0 {
		goto bR
	}
	aZ = L
	a0 = K
	a1 = 829
	goto bP
at:
	j = b
	k = d
	l = t
	n = K
	o = 829
	p = e
	q = h
	r = g
	s = f
	goto a
bQ:
	dM = m.Env.PyErr_Occurred(m)
	a = m.M
	if dM == 0 {
		goto bS
	}
	gW = m.G17
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = m.Env.PyErr_GivenExceptionMatches(m, dM, gX)
	a = m.M
	if gY == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bS:
	dN = Fn10651(m, bt)
	a = m.M
	if dN == 0 {
		goto at
	}
	L = dN
	goto as
bR:
	dO = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dO {
		goto au
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dP
	if dP != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
au:
	dQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dQ {
		goto av
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dR
	if dR != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
av:
	dS = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[391])))
	bu = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[406])))
	g0 = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, gZ, bu, g0)
	a = m.M
	if ak == 0 {
		goto bT
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dT {
		B = ak
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = dT + 1
	B = ak
aw:
	g4 = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[407])))
	g5 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(g5)+72))
	if dX == 0 {
		goto bU
	}
	g6 = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, B, dW)
	a = m.M
	C = g6
bV:
	if C != 0 {
		goto bW
	}
	aw = b
	ax = B
	ay = d
	az = t
	aA = aj
	aB = 830
	aC = e
	aD = h
	aE = g
	aF = f
	goto M
A:
	j = b
	k = d
	l = t
	n = aj
	o = 830
	p = e
	q = h
	r = g
	s = f
	goto a
bT:
	dU = m.Env.PyErr_Occurred(m)
	a = m.M
	if dU == 0 {
		goto bX
	}
	g1 = m.G17
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = m.Env.PyErr_GivenExceptionMatches(m, dU, g2)
	a = m.M
	if g3 == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bX:
	dV = Fn10651(m, bu)
	a = m.M
	if dV == 0 {
		goto A
	}
	B = dV
	goto aw
bU:
	g7 = m.Env.PyObject_GetAttr(m, B, dW)
	a = m.M
	C = g7
	goto bV
bW:
	dY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dY {
		goto ax
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dZ
	if dZ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ax:
	g8 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	g9 = m.G28
	if g8 == g9 {
		goto bY
	}
	d4 = c + 28
	al = C
	X = 0
	d5 = -2147483647
bZ:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = X
	d6 = Fn10635(m, al, d4, d5)
	a = m.M
	if X == 0 {
		goto B
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < d7 {
		goto B
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = d8
	if d8 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
B:
	d9 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < d9 {
		goto ay
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ea
	if ea != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ay:
	if d6 != 0 {
		aK = b
		aL = d6
		aM = d
		aN = t
		aO = aj
		aP = e
		aQ = h
		aR = g
		aS = f
		goto aN
	}
	goto A
bY:
	bv = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(C)+12))
	d0 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < d0 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = d0 + 1
b0:
	d1 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < d1 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = d1 + 1
b1:
	d2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d2 {
		goto az
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d3
	if d3 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
az:
	d4 = c + 24
	al = bv
	X = bw
	d5 = 2
	goto bZ
}
func Fn10877(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, cN, b, aI, aq, ar, aJ, as, aK, at, aL, cO, cP, C, cQ, aM int32
	var cR, aN, W, aO, cS, aP, cT, aQ, X, aR, cU, aS, cV, Y, aT, aU int32
	var Z, aV, au, av, I, aW, cW, aX, cX, aY, aZ, a0, cY, a1, cZ, a2 int32
	var aa, ab, aw, c0, a3, c1, J, c2, a4, a5, c3, c4, c5, a6, a7, ac int32
	var a8, a9, ad, ba, bb, bc, ae, af, bd, D, u, n, be, bf, bg, c6 int32
	var c7, c8, ax, c9, p, bh, bi, da, db, bj, bk, bl, bm, dc, dd, bn int32
	var de, bo, df, d, w, dg, dh, di, ay, dj, q, bp, bq, br, bs, dk int32
	var dl, bt, bu, bv, bw, dm, dn, bx, do, by, dp, c, x, dq, dr, ds int32
	var az, dt, r, bz, bA, bB, bC, du, dv, bD, bE, bF, bG, dw, dx, bH int32
	var dy, bI, dz, k, l, bJ, dA, dB, E, dC, dD, v, bK, bL, dE, dF int32
	var bM, bN, bO, bP, dG, dH, dI, dJ, aA, y, dK, dL, F, bQ, bR, z int32
	var bS, bT, bU, bV, dM, dN, G, A, bW, bX, bY, bZ, b0, dO, aB, dP int32
	var K, b1, b2, dQ, dR, dS, b3, B, s, b4, b5, b6, b7, b8, dT, aC int32
	var dU, L, b9, ca, dV, dW, dX, cb, o, dY, cc, dZ, cd, d0, d1, t int32
	var ag, ce, d2, d3, aD, aE, cf, cg, ch, ci, cj, ck, N, H, cl, cm int32
	var cn, co, cp, cq, cr, ah, ai, aj, cs, ct, O, P, Q, cu, cv, aF int32
	var aG, aH, e, f, g, h, i, j, cw, ak, R, al, am, S, T, cx int32
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, an, cH, cI, ao, cJ, cK, ap int32
	var cL, cM, U int32
	var d4, d5 int64
	_, _ = c2, c5
	V = 0
	cN = m.G0
	b = cN - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	aI = m.G1
	d4 = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d5
	if l3 == V {
		goto o
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq <= -1 {
		goto b
	}
	if aq == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 94490
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 21592
	c2 = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto ac
	}
	a4 = J + 4913
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a4
	if l2 < 0 {
		goto ae
	}
	a5 = 3
af:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a5
	c3 = m.G15
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_Format(m, c4, J+102398, b)
	a = m.M
b:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ac == 0 {
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a8 {
		goto e
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = a9
	if a9 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
e:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ad == 0 {
		goto f
	}
	ba = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ba {
		goto f
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bb
	if bb != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
f:
	bc = m.G1
	Fn10645(m, bc+94485, 909, bc+2510)
	a = m.M
	U = 0
c:
	m.G0 = b + 64
	return U
g:
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < be {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = be + 1
ag:
	bf = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bf {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bf + 1
ah:
	bg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bg {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bg + 1
ai:
	c6 = m.G5
	if D != c6 {
		d = D
		w = 0
		goto s
	}
	c7 = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[402])))
	ax = 0
	c9 = m.G5
	p = Fn10631(m, c8, ax, ax)
	a = m.M
	if p != 0 {
		goto aj
	}
	e = c9
	f = u
	g = n
	h = 0
	i = ax
	j = 919
a:
	cw = m.G1
	Fn10645(m, cw+94485, j, cw+2510)
	a = m.M
	ak = e
	R = 0
	al = f
	am = g
	S = h
	T = i
ak:
	if T == 0 {
		goto h
	}
	cx = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cx {
		goto h
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cy
	if cy != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
h:
	if S == 0 {
		goto i
	}
	cz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cz {
		goto i
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cA
	if cA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
i:
	cB = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cB {
		goto t
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cC
	if cC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
t:
	cD = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cD {
		goto u
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cE
	if cE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
u:
	cF = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cF {
		goto v
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cG
	if cG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
v:
	an = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if an == 0 {
		goto j
	}
	cH = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cH {
		goto j
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cI
	if cI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
j:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ao == 0 {
		goto k
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cJ {
		goto k
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cK
	if cK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
k:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ap == 0 {
		U = R
		goto c
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cL {
		U = R
		goto c
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cM
	if cM != 0 {
		U = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	U = R
	goto c
d:
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bd
	D = ae
	u = af
	n = bd
	goto g
al:
	if C == 0 {
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a6 {
		goto b
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a7
	if a7 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto b
o:
	switch l2 {
	case 0:
		goto am
	case 1:
		au = 0
		av = V
		goto w
	case 2:
		aU = V
		goto x
	case 3:
		goto an
	default:
		goto ab
	}
p:
	cO = m.G1
	cP = Fn10745(m, l3, l1+l2<<2, b+32, b+48, l2, aq, cO+94490)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cP < 0 {
		goto al
	}
	if C != 0 {
		W = C
		goto ao
	}
	cQ = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < aM {
		goto ap
	}
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(cR))) = aM + 1
ap:
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aN
	W = aN
ao:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aO != 0 {
		X = aO
		goto aq
	}
	cS = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < aP {
		goto ar
	}
	cT = m.G5
	*(*int32)(unsafe.Add(a, uint32(cT))) = aP + 1
ar:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ
	X = aQ
aq:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aR != 0 {
		D = W
		u = X
		n = aR
		goto g
	}
	cU = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < aS {
		ae = W
		af = X
		goto d
	}
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(cV))) = aS + 1
	ae = W
	af = X
	goto d
q:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aL {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aL + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = at
	goto p
r:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aK {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aK + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	goto q
aa:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aJ {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aJ + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ar
	goto r
y:
	if aw != 0 {
		D = aa
		u = ab
		n = aw
		goto g
	}
	c0 = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < a3 {
		ae = aa
		af = ab
		goto d
	}
	c1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c1))) = a3 + 1
	ae = aa
	af = ab
	goto d
z:
	cY = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < a1 {
		goto av
	}
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cZ))) = a1 + 1
av:
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a2
	aa = aZ
	ab = a2
	aw = a0
	goto y
am:
	cW = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < aX {
		goto aw
	}
	cX = m.G5
	*(*int32)(unsafe.Add(a, uint32(cX))) = aX + 1
aw:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aY
	aZ = aY
	a0 = 0
	goto z
w:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aW {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aW + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	if au == 0 {
		aZ = I
		a0 = av
		goto z
	}
	aa = I
	ab = au
	aw = av
	goto y
x:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aV {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aV + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	au = Z
	av = aU
	goto w
an:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aT {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aT + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	aU = Y
	goto x
ac:
	a4 = J + 5666
	goto ad
ae:
	a5 = 0
	goto af
s:
	dg = m.G5
	if u == dg {
		goto aA
	}
	c = u
	x = w
aB:
	dq = m.G5
	if n != dq {
		k = n
		l = x
		goto A
	}
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[402])))
	az = 0
	dt = m.G5
	r = Fn10631(m, ds, az, az)
	a = m.M
	if r != 0 {
		goto aC
	}
	e = d
	f = c
	g = dt
	h = az
	i = x
	j = 925
	goto a
aj:
	bh = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bh {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bh + 1
aD:
	bi = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = da
	db = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	bj = 0
	bk = m.Env.PyObject_VectorcallMethod(m, db, b+32, int32(-2147483646), bj)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bl {
		goto B
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bm
	if bm != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
B:
	dc = m.G5
	if bk == 0 {
		e = dc
		f = u
		g = n
		h = bj
		i = p
		j = 920
		goto a
	}
	dd = m.G5
	bn = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < bn {
		goto C
	}
	de = m.G5
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = bo
	if bo != 0 {
		goto C
	}
	df = m.G5
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
C:
	d = bk
	w = p
	goto s
aA:
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[402])))
	ay = 0
	dj = m.G5
	q = Fn10631(m, di, ay, ay)
	a = m.M
	if q == 0 {
		e = d
		f = dj
		g = n
		h = ay
		i = w
		j = 922
		goto a
	}
	if w == 0 {
		goto l
	}
	bp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bp {
		goto l
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bq
	if bq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	br = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < br {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = br + 1
aE:
	bs = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	bt = 0
	bu = m.Env.PyObject_VectorcallMethod(m, dl, b+32, int32(-2147483646), bt)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bv {
		goto D
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bw
	if bw != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	dm = m.G5
	if bu == 0 {
		e = d
		f = dm
		g = n
		h = bt
		i = q
		j = 923
		goto a
	}
	dn = m.G5
	bx = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < bx {
		goto E
	}
	do = m.G5
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = by
	if by != 0 {
		goto E
	}
	dp = m.G5
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
E:
	c = bu
	x = q
	goto aB
A:
	bJ = 0
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[394])))
	E = Fn10831(m, d, dB, bJ)
	a = m.M
	if E != 0 {
		goto aF
	}
	e = d
	f = c
	g = k
	h = bJ
	i = l
	j = 927
	goto a
aC:
	if x == 0 {
		goto m
	}
	bz = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bz {
		goto m
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bA
	if bA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
m:
	bB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bB {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bB + 1
aG:
	bC = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[412])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	bD = 0
	bE = m.Env.PyObject_VectorcallMethod(m, dv, b+32, int32(-2147483646), bD)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bF {
		goto F
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bG
	if bG != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
F:
	dw = m.G5
	if bE == 0 {
		e = d
		f = c
		g = dw
		h = bD
		i = r
		j = 926
		goto a
	}
	dx = m.G5
	bH = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < bH {
		goto G
	}
	dy = m.G5
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = bI
	if bI != 0 {
		goto G
	}
	dz = m.G5
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
G:
	k = bE
	l = r
	goto A
aF:
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[397])))
	v = m.Env.PyNumber_Lshift(m, E, dD)
	a = m.M
	if v != 0 {
		goto aH
	}
	O = E
	P = 0
	Q = 927
H:
	cu = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cu {
		e = d
		f = c
		g = k
		h = P
		i = l
		j = Q
		goto a
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cv
	if cv != 0 {
		e = d
		f = c
		g = k
		h = P
		i = l
		j = Q
		goto a
	}
	aF = O
	aG = P
	aH = Q
I:
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	e = d
	f = c
	g = k
	h = aG
	i = l
	j = aH
	goto a
aH:
	bK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bK {
		goto J
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bL
	if bL != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
J:
	dE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dF = m.G25
	if dE != dF {
		goto aI
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bM&1 == 0 {
		goto aJ
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bN {
		y = c
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bN + 1
	y = c
K:
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[398])))
	F = m.Env.PyNumber_Lshift(m, y, dL)
	a = m.M
	if F != 0 {
		goto aK
	}
	ah = y
	ai = v
	aj = 928
aL:
	cs = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cs {
		e = d
		f = c
		g = k
		h = ai
		i = l
		j = aj
		goto a
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ct
	if ct == 0 {
		aF = ah
		aG = ai
		aH = aj
		goto I
	}
	e = d
	f = c
	g = k
	h = ai
	i = l
	j = aj
	goto a
L:
	if aA != 0 {
		y = aA
		goto K
	}
	e = d
	f = c
	g = k
	h = v
	i = l
	j = 928
	goto a
aI:
	dH = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[395])))
	dJ = m.Env.PyNumber_And(m, c, dI)
	a = m.M
	aA = dJ
	goto L
aJ:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bM&2 == 0 {
		bP = bO
		goto aM
	}
	bP = 1073741824 - bO
aM:
	dG = m.Env.PyLong_FromLong(m, bP&4095)
	a = m.M
	aA = dG
	goto L
aK:
	bQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bQ {
		goto M
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bR
	if bR != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
M:
	z = Fn10759(m, v, F, 1)
	a = m.M
	if z == 0 {
		O = F
		P = v
		Q = 928
		goto H
	}
	bS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bS {
		goto N
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bT
	if bT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
N:
	bU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bU {
		goto O
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bV
	if bV != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
O:
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[410])))
	G = Fn10831(m, k, dN, 0)
	a = m.M
	if G == 0 {
		e = d
		f = c
		g = k
		h = z
		i = l
		j = 929
		goto a
	}
	A = Fn10759(m, z, G, 1)
	a = m.M
	if A == 0 {
		ah = G
		ai = z
		aj = 929
		goto aL
	}
	bW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bW {
		goto P
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bX
	if bX != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
P:
	bY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bY {
		goto Q
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bZ
	if bZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Q:
	b0 = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[391])))
	aB = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[411])))
	dP = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dO, aB, dP)
	a = m.M
	if K == 0 {
		goto aN
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b1 {
		B = K
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = b1 + 1
	B = K
R:
	s = Fn10759(m, A, B, 1)
	a = m.M
	if s != 0 {
		goto aO
	}
	O = B
	P = A
	Q = 931
	goto H
S:
	e = d
	f = c
	g = k
	h = A
	i = l
	j = 931
	goto a
aN:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto aP
	}
	dQ = m.G17
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_GivenExceptionMatches(m, b2, dR)
	a = m.M
	if dS == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aP:
	b3 = Fn10651(m, aB)
	a = m.M
	if b3 == 0 {
		goto S
	}
	B = b3
	goto R
aO:
	b4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b4 {
		goto T
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b5
	if b5 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
T:
	b6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b6 {
		goto U
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b7
	if b7 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
U:
	b8 = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[391])))
	aC = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[406])))
	dU = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dT, aC, dU)
	a = m.M
	if L == 0 {
		goto aQ
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b9 {
		o = L
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = b9 + 1
	o = L
V:
	dY = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[407])))
	dZ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(dZ)+72))
	if cd == 0 {
		goto aR
	}
	d0 = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, o, cc)
	a = m.M
	t = d0
aS:
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if t == 0 {
		goto aT
	}
	if 1073741823 < ag {
		goto W
	}
	ce = ag + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ce
	if ce != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
W:
	d2 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	d3 = m.G28
	if d2 == d3 {
		goto aU
	}
	cj = b + 36
	ck = -2147483647
	N = t
	H = 0
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	cl = Fn10635(m, N, cj, ck)
	a = m.M
	if H == 0 {
		goto n
	}
	cm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cm {
		goto n
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cn
	if cn != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
n:
	co = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < co {
		goto X
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cp
	if cp != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
X:
	if cl != 0 {
		ak = d
		R = cl
		al = c
		am = k
		S = s
		T = l
		goto ak
	}
	e = d
	f = c
	g = k
	h = s
	i = l
	j = 932
	goto a
aQ:
	ca = m.Env.PyErr_Occurred(m)
	a = m.M
	if ca == 0 {
		goto Y
	}
	dV = m.G17
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_GivenExceptionMatches(m, ca, dW)
	a = m.M
	if dX != 0 {
		goto aW
	}
	e = d
	f = c
	g = k
	h = s
	i = l
	j = 932
	goto a
Y:
	cb = Fn10651(m, aC)
	a = m.M
	if cb != 0 {
		o = cb
		goto V
	}
	e = d
	f = c
	g = k
	h = s
	i = l
	j = 932
	goto a
aW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
aR:
	d1 = m.Env.PyObject_GetAttr(m, o, cc)
	a = m.M
	t = d1
	goto aS
aT:
	if ag <= 1073741823 {
		goto aX
	}
	e = d
	f = c
	g = k
	h = s
	i = l
	j = 932
	goto a
aU:
	aD = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cf {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cf + 1
aY:
	cg = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cg {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cg + 1
aZ:
	ch = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ch {
		goto Z
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ci
	if ci != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Z:
	cj = b + 32
	ck = 2
	N = aD
	H = aE
	goto aV
aX:
	cq = ag + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cq
	cr = 932
	if cq != 0 {
		e = d
		f = c
		g = k
		h = s
		i = l
		j = cr
		goto a
	}
	aF = o
	aG = s
	aH = cr
	goto I
}
