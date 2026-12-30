//go:build !arm64 && !amd64

package p76

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p75"
	"unsafe"
)

func Fn451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ay + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ay + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ay + 104833
	eG = m.G12
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.Env.PyErr_Format(m, eH, ay+104287, b+48)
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
	Fn269(m, ew+77500, 355, ew+2151)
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
	Fn269(m, ej+77500, K, ej+2151)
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
	eJ = m.G16
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_GivenExceptionMatches(m, bE, eK)
	a = m.M
	if eL == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	bF = Fn272(m, aZ)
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
	eA = Fn401(m, l3, l1+l2<<2, b+112, l, b+108, l2, aX, ez+80351, 1)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aw + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aw + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aw + 104833
	eB = m.G12
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, aw+104287, b+80)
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
	eR = m.G21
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
	eS = Fn255(m, aa, bN, bO, bP)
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
	fS = Fn424(m)
	a = m.M
	if fS != 0 {
		bw = d7
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bu
	fT = m.G1
	fU = m.G22
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = m.Env.PyErr_Format(m, fV, fT+45284, b+32)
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
	fN = m.G21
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
	ar = Fn255(m, A, aS, aR, dO)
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
	Fn442(m, am, b+144, b+140, b+136)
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
	eT = m.G31
	if bW == eT {
		goto aN
	}
	eU = m.G32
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
	fa = m.G9
	if d == fa {
		goto al
	}
	fb = m.G10
	if d == fb {
		goto al
	}
	fc = m.G5
	if d != fc {
		goto aS
	}
al:
	fd = m.G9
	cm = base.B2i32(d == fd)
aT:
	if cm == 0 {
		goto aU
	}
	ah = 0
	Fn304(m, d, ah, ah, ah)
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
	eY = m.G22
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = m.Env.PyErr_Format(m, eZ, eX+104371, b)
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
	b6 = 21920
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b5 + b6
	e1 = m.G22
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = m.Env.PyErr_Format(m, e2, b5+45284, b+16)
	a = m.M
	T = a5
	U = 0
	V = b4
	goto c
a0:
	b6 = 104833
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
		bu = e4 + 21920
		bv = cg
		goto w
	}
	af = m.T0[aF].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = af
	e6 = m.G1
	if af == 0 {
		bu = e6 + 104833
		bv = 1
		goto w
	}
	ag = m.T0[aF].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ag
	e7 = m.G1
	if ag == 0 {
		bu = e7 + 21920
		bv = 2
		goto w
	}
	e8 = m.T0[aF].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	e9 = Fn425(m, e8, 3)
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
	fn = m.G21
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
	aj = Fn255(m, y, aH, aI, cz)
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
	fH = m.G16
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
	fs = m.G12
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
	fu = Fn452(m, z, s)
	a = m.M
	bl = fu
aq:
	if bl == 0 {
		aq = aL
		goto d
	}
R:
	c2 = m.G1
	Fn269(m, c2+77500, 366, c2+2151)
	a = m.M
	Fn442(m, aG, b+156, b+148, b+152)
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
	fE = m.G12
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	al = Fn255(m, fF, b+116, -2147483647, bm)
	a = m.M
	if al == bm {
		goto S
	}
	c4 = 0
	Fn304(m, al, c4, c4, P)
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
	fj = m.G16
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = m.Env.PyErr_GivenExceptionMatches(m, cu, fk)
	a = m.M
	if fl == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bj:
	bd = Fn272(m, bc)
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
	fA = m.G18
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
	bp = Fn272(m, bg)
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
func Fn478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var er, b, aO, es, al, bs, aP, bt, aQ, bu, aR, bv, aS, et, eu, aT int32
	var ev, ew, ex, ey, am, ez, eA, eB, aU, eC, eD, bw, bx, aV, aW, eE int32
	var aX, aY, G, H, eF, eG, eH, eI, by, x, bz, eJ, eK, eL, eM, eN int32
	var y, bA, eO, A, eP, eQ, eR, bB, eS, bC, bD, bE, bF, eT, aZ, eU int32
	var P, bG, bH, eV, eW, eX, bI, l, eY, eZ, a0, a1, bJ, bK, bL, bM int32
	var bN, Q, I, bO, bP, an, bQ, bR, bS, bT, bU, bV, J, e0, bW, e1 int32
	var bX, e2, e3, c, ao, bY, ap, e4, e5, e, bZ, b0, b1, b2, e6, a2 int32
	var e7, R, b3, b4, e8, e9, fa, b5, n, fb, fc, a3, a4, b6, b7, b8 int32
	var b9, ca, cb, K, S, fd, fe, cc, aq, cd, ce, cf, cg, ar, ch, ci int32
	var cj, ff, a5, fg, T, ck, cl, fh, fi, fj, cm, o, fk, fl, a6, a7 int32
	var cn, co, cp, cq, cr, cs, L, U, fm, fn, ct, as, cu, cv, cw, cx int32
	var a8, cy, cz, fo, cA, fp, cB, fq, fr, g, cC, fs, ft, cD, cE, cF int32
	var cG, cH, at, cI, fu, cJ, fv, a9, au, av, aw, cK, ax, d, V, fw int32
	var cL, j, f, k, fx, fy, cM, fz, ba, cN, bb, cO, bc, cP, bd, cQ int32
	var cR, fA, fB, fC, cS, cT, cU, h, B, cV, cW, cX, fD, be, fE, W int32
	var cY, cZ, fF, fG, fH, c0, p, fI, c1, c2, i, c3, c4, c5, c6, c7 int32
	var fJ, bf, fK, X, c8, c9, da, fL, fM, fN, bg, fO, bh, Y, db, dc int32
	var dd, de, fP, bi, fQ, Z, df, dg, fR, fS, fT, dh, q, fU, fV, bj int32
	var bk, di, dj, dk, dl, N, dm, aa, dn, do, ay, dp, dq, dr, ds, dt int32
	var du, z, dv, fW, bl, fX, ab, dw, dx, fY, fZ, f0, dy, r, f1, f2 int32
	var bm, bn, dz, dA, dB, dC, O, ac, dD, dE, dF, az, dG, dH, dI, dJ int32
	var dK, dL, bo, aA, aB, ad, aC, aD, dM, dN, C, D, E, F, dO, dP int32
	var bp, bq, s, t, u, v, w, dQ, dR, br, dS, dT, dU, dV, dW, dX int32
	var dY, aE, ae, af, ag, ah, ai, dZ, d0, d1, d2, d3, d4, d5, d6, d7 int32
	var d8, aF, d9, ea, aG, eb, ec, aH, ed, ee, aI, ef, eg, aj, aJ, f3 int32
	var f4, f5, aK, eh, ei, aL, ej, ek, aM, el, em, aN, en, eo, ep, ak int32
	var eq, f6, f7 int64
	_, _, _, _ = ey, eB, eN, f5
	er = m.G0
	b = er - 144
	m.G0 = b
	eq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eq
	aO = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = es
	f6 = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f7
	if l3 == 0 {
		goto J
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if al < 0 {
		goto b
	}
	if al == 0 {
		goto J
	}
	bs = l1 + l2<<2
	switch l2 {
	case 0:
		goto av
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		goto aw
	default:
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = am + 18318
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = am + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am + 21920
	ez = m.G12
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = m.Env.PyErr_Format(m, eA, am+104287, b+16)
	a = m.M
e:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aL == 0 {
		goto i
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ej {
		goto i
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ek
	if ek != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
i:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aM == 0 {
		goto j
	}
	el = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < el {
		goto j
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = em
	if em != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
j:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aN == 0 {
		goto k
	}
	en = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < en {
		goto k
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eo
	if eo != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
k:
	ep = m.G1
	Fn269(m, ep+18291, 632, ep+2151)
	a = m.M
	ak = 0
f:
	m.G0 = b + 144
	return ak
b:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aK == 0 {
		goto e
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eh {
		goto e
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ei
	if ei != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	goto e
d:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aJ + 18318
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aJ + 21920
	f3 = m.G12
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = m.Env.PyErr_Format(m, f4, aJ+104287, b+64)
	a = m.M
	goto b
ay:
	aj = H + 2
	goto d
az:
	aj = H + 3
	goto d
aA:
	aj = l2 + aW
	goto d
l:
	x = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if x != 0 {
		goto aB
	}
	bz = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bz + 18318
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eK
	eL = m.G12
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_Format(m, eM, bz+96090, b+48)
	a = m.M
	goto b
M:
	bw = 3
	bx = l2 & bw
	if bx == bw {
		aY = l2
		goto aC
	}
	aV = b + 128 + l2<<2
	aW = 0
aD:
	eE = *(*int32)(unsafe.Add(a, uint32(aV)))
	if eE == 0 {
		goto aA
	}
	aX = aW + 1
	if bx^aX != 3 {
		aV = aV + 4
		aW = aX
		goto aD
	}
	aY = l2 + aX
aC:
	if uint32(l2) < 3 {
		goto l
	}
	G = b + 128 + aY<<2
	H = aY
aE:
	eF = *(*int32)(unsafe.Add(a, uint32(G)))
	if eF == 0 {
		aj = H
		goto d
	}
	eG = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if eG != 0 {
		goto aF
	}
	aj = H + 1
	goto d
av:
	aU = 0
	eC = m.G1
	eD = Fn401(m, l3, bs, b+96, aU, b+128, l2, al, eC+18318, aU)
	a = m.M
	if eD < aU {
		goto b
	}
	goto M
J:
	if l2 != 3 {
		goto ax
	}
	aT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aT + 18318
	ev = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ev
	ew = m.G12
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_Format(m, ex, aT+96090, b)
	a = m.M
	goto b
K:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bv {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bv + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aR
	aS = 0
	et = m.G1
	eu = Fn401(m, l3, bs, b+96, aS, b+128, l2, al, et+18318, aS)
	a = m.M
	if eu < aS {
		goto b
	}
	if 2 < uint32(l2) {
		goto l
	}
	goto M
L:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bu {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bu + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aQ
	goto K
aw:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bt {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bt + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aP
	goto L
aF:
	eH = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if eH == 0 {
		goto ay
	}
	eI = *(*int32)(unsafe.Add(a, uint32(G+12)))
	if eI == 0 {
		goto az
	}
	by = H + 4
	if by != 3 {
		G = G + 16
		H = by
		goto aE
	}
	goto l
aB:
	y = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bA {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bA + 1
aJ:
	eO = *(*int32)(unsafe.Add(a, uint32(b)+136))
	A = *(*int32)(unsafe.Add(a, uint32(b)+128))
	eP = m.G5
	eQ = m.G10
	eR = m.G9
	bB = base.B2i32(x == eR) | (base.B2i32(x == eQ) | base.B2i32(x == eP))
	if bB != 1 {
		goto aK
	}
	eS = m.G9
	bE = base.B2i32(x == eS)
aL:
	if bE != 0 {
		goto aM
	}
	J = y
m:
	e0 = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[1])))
	e1 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(e1)+72))
	if bX == 0 {
		goto aN
	}
	e2 = m.T0[bX].(func(*base.Module, int32, int32) int32)(m, A, bW)
	a = m.M
	c = e2
aO:
	if c != 0 {
		goto aP
	}
	ao = 0
	s = ao
	t = ao
	u = 637
	v = ao
	w = ao
a:
	dS = J
	dT = s
	dU = t
	dV = u
	dW = v
	dX = w
aQ:
	dY = m.G1
	Fn269(m, dY+18291, dV, dY+2151)
	a = m.M
	aE = dS
	ae = dT
	af = dU
	ag = 0
	ah = dW
	ai = dX
aR:
	if ah == 0 {
		goto n
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dZ {
		goto n
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = d0
	if d0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
n:
	if ai == 0 {
		goto o
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < d1 {
		goto o
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = d2
	if d2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
o:
	if ae == 0 {
		goto p
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < d3 {
		goto p
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = d4
	if d4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
p:
	if af == 0 {
		goto q
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < d5 {
		goto q
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = d6
	if d6 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
q:
	d7 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < d7 {
		goto N
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = d8
	if d8 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
N:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aF == 0 {
		goto r
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < d9 {
		goto r
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ea
	if ea != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
r:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aG == 0 {
		goto s
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eb {
		goto s
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ec
	if ec != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
s:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aH == 0 {
		goto t
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ed {
		goto t
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ee
	if ee != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
t:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aI == 0 {
		ak = ag
		goto f
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ef {
		ak = ag
		goto f
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eg
	if eg != 0 {
		ak = ag
		goto f
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	ak = ag
	goto f
O:
	br = 0
	dS = y
	dT = br
	dU = dQ
	dV = dR
	dW = br
	dX = br
	goto aQ
aK:
	bC = 0
	bD = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if bC <= bD {
		bE = bD
		goto aL
	}
	dQ = bC
	dR = 633
	goto O
u:
	dQ = 0
	dR = 635
	goto O
aM:
	bF = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[2])))
	aZ = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[13])))
	eU = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, eT, aZ, eU)
	a = m.M
	if P == 0 {
		goto aS
	}
	bG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bG {
		l = P
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bG + 1
	l = P
P:
	eY = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eZ = m.G21
	if eY == eZ {
		goto aT
	}
	bN = b + 100
	Q = l
	I = 0
	bO = -2147483647
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	bP = 0
	an = Fn255(m, Q, bN, bO, bP)
	a = m.M
	if I == bP {
		goto v
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bQ {
		goto v
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bR
	if bR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
v:
	bS = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bS {
		goto Q
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bT
	if bT != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Q:
	if an == 0 {
		goto u
	}
	bU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bU {
		J = an
		goto m
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bV
	if bV != 0 {
		J = an
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	J = an
	goto m
aS:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto aV
	}
	eV = m.G16
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = m.Env.PyErr_GivenExceptionMatches(m, bH, eW)
	a = m.M
	if eX == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aV:
	bI = Fn272(m, aZ)
	a = m.M
	if bI == 0 {
		goto u
	}
	l = bI
	goto P
aT:
	a0 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bJ {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bJ + 1
aW:
	bK = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bK {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bK + 1
aX:
	bL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bL {
		goto R
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bM
	if bM != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
R:
	bN = b + 96
	Q = a0
	I = a1
	bO = 2
	goto aU
aN:
	e3 = m.Env.PyObject_GetAttr(m, A, bW)
	a = m.M
	c = e3
	goto aO
aP:
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bY {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bY + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	ap = 0
	e4 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[14])))
	e = m.Env.PyObject_VectorcallMethod(m, e5, b+96, int32(-2147483646), ap)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		goto S
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b0
	if b0 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	if e == 0 {
		b1 = 0
		s = b1
		t = ap
		u = 638
		v = c
		w = b1
		goto a
	}
	b2 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[2])))
	a2 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[6])))
	e7 = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, e6, a2, e7)
	a = m.M
	if R == 0 {
		goto aZ
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b3 {
		n = R
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = b3 + 1
	n = R
T:
	fb = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fc = m.G21
	if fb == fc {
		goto a0
	}
	ca = -2147483645
	cb = b + 96 | 4
	K = 0
	S = n
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J
	fd = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fe
	cc = 0
	aq = Fn255(m, S, cb, ca, cc)
	a = m.M
	if K == cc {
		goto w
	}
	cd = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cd {
		goto w
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ce
	if ce != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
w:
	cf = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cf {
		goto U
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cg
	if cg != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
U:
	ar = 0
	if aq == ar {
		bq = ar
		goto x
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ch {
		goto V
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ci
	if ci != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
V:
	cj = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[2])))
	a5 = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[6])))
	fg = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, ff, a5, fg)
	a = m.M
	if T == 0 {
		goto a2
	}
	ck = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ck {
		o = T
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ck + 1
	o = T
W:
	fk = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fl = m.G21
	if fk == fl {
		goto a3
	}
	cr = -2147483645
	cs = b + 96 | 4
	L = 0
	U = o
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eO
	fm = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fn
	ct = 0
	as = Fn255(m, U, cs, cr, ct)
	a = m.M
	if L == ct {
		goto y
	}
	cu = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cu {
		goto y
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cv
	if cv != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
y:
	cw = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cw {
		goto X
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cx
	if cx != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
X:
	a8 = 0
	if as == a8 {
		bp = a8
		goto z
	}
	cy = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cy {
		goto Y
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cz
	if cz != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
Y:
	fo = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[15])))
	fp = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(fp)+72))
	if cB == 0 {
		goto a5
	}
	fq = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, A, cA)
	a = m.M
	g = fq
a6:
	if g != 0 {
		goto a7
	}
	s = 0
	t = a8
	u = 641
	v = c
	w = e
	goto a
x:
	s = 0
	t = bq
	u = 639
	v = c
	w = e
	goto a
aZ:
	b4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b4 == 0 {
		goto a8
	}
	e8 = m.G16
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.Env.PyErr_GivenExceptionMatches(m, b4, e9)
	a = m.M
	if fa == 0 {
		bq = ap
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a8:
	b5 = Fn272(m, a2)
	a = m.M
	if b5 == 0 {
		bq = ap
		goto x
	}
	n = b5
	goto T
a0:
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < b6 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = b6 + 1
a9:
	b7 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < b7 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = b7 + 1
ba:
	b8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b8 {
		goto Z
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b9
	if b9 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Z:
	ca = 4
	cb = b + 96
	K = a4
	S = a3
	goto a1
z:
	s = 0
	t = bp
	u = 640
	v = c
	w = e
	goto a
a2:
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto bb
	}
	fh = m.G16
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = m.Env.PyErr_GivenExceptionMatches(m, cl, fi)
	a = m.M
	if fj == 0 {
		bp = ar
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bb:
	cm = Fn272(m, a5)
	a = m.M
	if cm == 0 {
		bp = ar
		goto z
	}
	o = cm
	goto W
a3:
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cn {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = cn + 1
bc:
	co = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < co {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = co + 1
bd:
	cp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cp {
		goto aa
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cq
	if cq != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aa:
	cr = 4
	cs = b + 96
	L = a7
	U = a6
	goto a4
a5:
	fr = m.Env.PyObject_GetAttr(m, A, cA)
	a = m.M
	g = fr
	goto a6
a7:
	cC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fs = m.G32
	if cC == fs {
		goto be
	}
	ft = m.G31
	if cC != ft {
		goto bf
	}
be:
	cD = *(*int32)(unsafe.Add(a, uint32(g)))
	if cD <= 1073741823 {
		goto bg
	}
	ax = 0
	d = g
	V = 0
A:
	fw = m.G9
	cL = 0
	j = cL
	f = cL
	k = ax
c:
	if V != 0 {
		goto bh
	}
	fx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fy = m.G32
	cM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fx != fy {
		goto bi
	}
	if cM <= k {
		goto g
	}
	fz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(fz+k<<2)))
	cN = *(*int32)(unsafe.Add(a, uint32(ba)))
	if cN < 1073741824 {
		bc = ba
		cP = cN
		goto ab
	}
	bd = ba
ac:
	h = bd
	B = k + 1
bj:
	if j == 0 {
		goto B
	}
	cV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cV {
		goto B
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cW
	if cW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	cX = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[2])))
	be = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[16])))
	fE = *(*int32)(unsafe.Add(a, uint32(be)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, fD, be, fE)
	a = m.M
	if W == 0 {
		goto bk
	}
	cY = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cY {
		p = W
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cY + 1
	p = W
ad:
	fI = m.Env.PyObject_GetOptionalAttr(m, A, h, b+96)
	a = m.M
	if fI != 0 {
		goto bl
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c1 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = c1 + 1
bm:
	i = p
bn:
	c3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c3 {
		goto ae
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c4
	if c4 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ae:
	if f == 0 {
		goto C
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c5 {
		goto C
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c6
	if c6 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	c7 = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[2])))
	bf = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[16])))
	fK = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, fJ, bf, fK)
	a = m.M
	if X == 0 {
		goto bo
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if c8 < 1073741824 {
		goto bp
	}
	if i == X {
		j = h
		f = i
		k = B
		goto c
	}
af:
	if bB != 0 {
		dd = base.B2i32(x == fw)
		goto ag
	}
	dc = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if 0 <= dc {
		dd = dc
		goto ag
	}
	bo = 644
ah:
	C = h
	D = i
	E = bo
	F = d
h:
	dO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dO {
		s = C
		t = D
		u = E
		v = c
		w = e
		goto a
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dP
	if dP != 0 {
		s = C
		t = D
		u = E
		v = c
		w = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	s = C
	t = D
	u = E
	v = c
	w = e
	goto a
ai:
	C = h
	D = f
	E = 642
	F = d
	goto h
D:
	dM = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dM {
		goto aj
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dN
	if dN != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aj:
	if aD == 0 {
		s = aA
		t = aB
		u = aC
		v = c
		w = e
		goto a
	}
	C = aA
	D = aB
	E = aC
	F = aD
	goto h
ak:
	if 1073741823 < a9 {
		ax = au
		d = av
		V = aw
		goto A
	}
	cK = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cK
	if cK != 0 {
		ax = au
		d = av
		V = aw
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	ax = au
	d = av
	V = aw
	goto A
bf:
	cG = 0
	cH = 641
	at = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if at != 0 {
		goto bq
	}
	cI = 0
	aA = cI
	aB = cG
	ad = g
	aC = cH
	aD = cI
	goto D
bg:
	cE = cD + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cE
	cF = 0
	a9 = cE
	au = cF
	av = g
	aw = cF
	goto ak
bq:
	fu = *(*int32)(unsafe.Add(a, uint32(at)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(fu)+112))
	if cJ == 0 {
		aA = 0
		aB = cG
		ad = g
		aC = cH
		aD = at
		goto D
	}
	fv = *(*int32)(unsafe.Add(a, uint32(g)))
	a9 = fv
	au = -1
	av = at
	aw = cJ
	goto ak
al:
	bo = 643
	goto ah
E:
	bo = 645
	goto ah
br:
	C = h
	D = z
	E = 646
	F = d
	goto h
g:
	cS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cS {
		goto am
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cT
	if cT != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
am:
	cU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cU {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cU + 1
bs:
	aE = J
	ae = j
	af = f
	ag = e
	ah = c
	ai = e
	goto aR
bh:
	cQ = m.T0[V].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if cQ != 0 {
		h = cQ
		B = k
		goto bj
	}
	cR = m.Env.PyErr_Occurred(m)
	a = m.M
	if cR == 0 {
		goto g
	}
	fA = m.G23
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = Fn293(m, cR, fB)
	a = m.M
	if fC != 0 {
		goto bt
	}
	C = j
	D = f
	E = 641
	F = d
	goto h
ab:
	*(*int32)(unsafe.Add(a, uint32(bc))) = cP + 1
	bd = bc
	goto ac
bi:
	if cM <= k {
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d+16+k<<2)))
	cO = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cO {
		bd = bb
		goto ac
	}
	bc = bb
	cP = cO
	goto ab
bt:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
bk:
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ == 0 {
		goto bu
	}
	fF = m.G16
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_GivenExceptionMatches(m, cZ, fG)
	a = m.M
	if fH == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bu:
	c0 = Fn272(m, be)
	a = m.M
	if c0 == 0 {
		goto ai
	}
	p = c0
	goto ad
bl:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if c2 != 0 {
		i = c2
		goto bn
	}
	aA = h
	aB = f
	ad = p
	aC = 642
	aD = d
	goto D
an:
	if 1073741823 < bh {
		goto ao
	}
	db = bh + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = db
	if db != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	if i == Y {
		j = h
		f = i
		k = B
		goto c
	}
	goto af
bo:
	da = m.Env.PyErr_Occurred(m)
	a = m.M
	if da == 0 {
		goto bv
	}
	fL = m.G16
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = m.Env.PyErr_GivenExceptionMatches(m, da, fM)
	a = m.M
	if fN == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bv:
	bg = Fn272(m, bf)
	a = m.M
	if bg == 0 {
		goto al
	}
	fO = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = fO
	Y = bg
	goto an
bp:
	c9 = c8 + 1
	*(*int32)(unsafe.Add(a, uint32(X))) = c9
	bh = c9
	Y = X
	goto an
ao:
	if i == Y {
		j = h
		f = i
		k = B
		goto c
	}
	goto af
ag:
	if dd != 0 {
		goto bw
	}
	z = i
F:
	dv = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[2])))
	bl = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[6])))
	fX = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, fW, bl, fX)
	a = m.M
	if ab == 0 {
		goto bx
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dw {
		r = ab
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dw + 1
	r = ab
ap:
	f1 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f2 = m.G21
	if f1 == f2 {
		goto by
	}
	O = 0
	ac = r
	dD = -2147483645
	dE = b + 96 | 4
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = O
	dF = 0
	az = Fn255(m, ac, dE, dD, dF)
	a = m.M
	if O == dF {
		goto G
	}
	dG = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dG {
		goto G
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dH
	if dH != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
G:
	dI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dI {
		goto aq
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dJ
	if dJ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aq:
	if az == 0 {
		goto H
	}
	dK = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dK {
		j = h
		f = z
		k = B
		goto c
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dL
	if dL != 0 {
		j = h
		f = z
		k = B
		goto c
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	j = h
	f = z
	k = B
	goto c
bw:
	de = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[2])))
	bi = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[13])))
	fQ = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, fP, bi, fQ)
	a = m.M
	if Z == 0 {
		goto bA
	}
	df = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < df {
		q = Z
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = df + 1
	q = Z
ar:
	fU = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fV = m.G21
	if fU == fV {
		goto bB
	}
	N = 0
	dm = -2147483647
	aa = q
	dn = b + 100
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = N
	do = 0
	ay = Fn255(m, aa, dn, dm, do)
	a = m.M
	if N == do {
		goto I
	}
	dp = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dp {
		goto I
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dq
	if dq != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
I:
	dr = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dr {
		goto as
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ds
	if ds != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
as:
	if ay == 0 {
		goto E
	}
	dt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dt {
		z = ay
		goto F
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = du
	if du != 0 {
		z = ay
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	z = ay
	goto F
bA:
	dg = m.Env.PyErr_Occurred(m)
	a = m.M
	if dg == 0 {
		goto bD
	}
	fR = m.G16
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_GivenExceptionMatches(m, dg, fS)
	a = m.M
	if fT == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bD:
	dh = Fn272(m, bi)
	a = m.M
	if dh == 0 {
		goto E
	}
	q = dh
	goto ar
bB:
	bj = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(q)+12))
	di = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < di {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = di + 1
bE:
	dj = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dj {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = dj + 1
bF:
	dk = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dk {
		goto at
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dl
	if dl != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
at:
	N = bk
	dm = 2
	aa = bj
	dn = b + 96
	goto bC
H:
	goto br
bx:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx == 0 {
		goto bG
	}
	fY = m.G16
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = m.Env.PyErr_GivenExceptionMatches(m, dx, fZ)
	a = m.M
	if f0 == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bG:
	dy = Fn272(m, bl)
	a = m.M
	if dy == 0 {
		goto H
	}
	r = dy
	goto ap
by:
	bm = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < dz {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = dz + 1
bH:
	dA = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dA {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dA + 1
bI:
	dB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dB {
		goto au
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dC
	if dC != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
au:
	O = bn
	ac = bm
	dD = 4
	dE = b + 96
	goto bz
}
func Fn518(m *base.Module) int32 {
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
	bd = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[19])))
	bg = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[20])))
	bh = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[21])))
	ag = Fn544(m, b+204, b+208, bf, bg, bh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[22]))) = ag
	if ag == 0 {
		goto a
	}
	H = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[19])))
	bl = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[25])))
	bm = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[26])))
	ah = Fn544(m, b+200, b+208, bk, bl, bm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[27]))) = ah
	if ah == 0 {
		goto a
	}
	I = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[19])))
	bq = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[20])))
	br = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[21])))
	ai = Fn544(m, b+196, b+208, bp, bq, br, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[29]))) = ai
	if ai == 0 {
		goto a
	}
	J = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[19])))
	bv = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[20])))
	bw = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[21])))
	aj = Fn544(m, b+192, b+208, bu, bv, bw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[31]))) = aj
	if aj == 0 {
		goto a
	}
	K = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[19])))
	bA = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[20])))
	bB = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[21])))
	ak = Fn544(m, b+188, b+208, bz, bA, bB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[33]))) = ak
	if ak == 0 {
		goto a
	}
	L = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[19])))
	bF = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[20])))
	bG = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[21])))
	al = Fn544(m, b+184, b+208, bE, bF, bG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[35]))) = al
	if al == 0 {
		goto a
	}
	N = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[19])))
	bK = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[20])))
	bL = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[21])))
	am = Fn544(m, b+180, b+208, bJ, bK, bL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[37]))) = am
	if am == 0 {
		goto a
	}
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = an
	aa = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[19])))
	bO = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[39])))
	bP = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[40])))
	ao = Fn544(m, b+176, b+208, bN, bO, bP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[41]))) = ao
	if ao == an {
		goto a
	}
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ap
	ab = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[19])))
	bS = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[43])))
	bT = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[44])))
	aq = Fn544(m, b+172, b+208, bR, bS, bT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[45]))) = aq
	if aq == ap {
		goto a
	}
	O = m.G1
	gK = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gK
	bU = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[19])))
	bW = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[48])))
	bX = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[49])))
	ar = Fn544(m, b+168, b+208, bV, bW, bX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[50]))) = ar
	if ar == 0 {
		goto a
	}
	t = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[19])))
	b2 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[54])))
	b3 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[55])))
	as = Fn544(m, b+164, b+208, b1, b2, b3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[56]))) = as
	if as == 0 {
		goto a
	}
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = at
	ac = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[19])))
	b6 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[58])))
	b7 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[59])))
	au = Fn544(m, b+160, b+208, b5, b6, b7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[60]))) = au
	if au == at {
		goto a
	}
	p = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[19])))
	cd = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[64])))
	ce = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[65])))
	av = Fn544(m, b+156, b+208, cc, cd, ce, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[66]))) = av
	if av == 0 {
		goto a
	}
	e = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[19])))
	ct = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[79])))
	cu = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[80])))
	aw = Fn544(m, b+152, b+208, cs, ct, cu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[81]))) = aw
	if aw == 0 {
		goto a
	}
	f = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[19])))
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[85])))
	cK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[86])))
	ax = Fn544(m, b+148, b+208, cI, cJ, cK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[87]))) = ax
	if ax == 0 {
		goto a
	}
	u = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[19])))
	cP = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[90])))
	cQ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[91])))
	ay = Fn544(m, b+144, b+208, cO, cP, cQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[92]))) = ay
	if ay == 0 {
		goto a
	}
	i = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[19])))
	c0 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[98])))
	c1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[99])))
	c2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c2
	az = Fn544(m, b+140, b+208, cZ, c0, c1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[101]))) = az
	if az == 0 {
		goto a
	}
	j = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = da
	db = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[19])))
	dc = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[103])))
	dd = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[104])))
	de = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = de
	aA = Fn544(m, b+136, b+208, db, dc, dd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[106]))) = aA
	if aA == 0 {
		goto a
	}
	P = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[19])))
	di = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[108])))
	dj = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[109])))
	aB = Fn544(m, b+132, b+208, dh, di, dj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[110]))) = aB
	if aB == 0 {
		goto a
	}
	Q = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[19])))
	dn = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[112])))
	do = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[113])))
	aC = Fn544(m, b+128, b+208, dm, dn, do, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[114]))) = aC
	if aC == 0 {
		goto a
	}
	l = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[19])))
	dw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[117])))
	dx = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[118])))
	aD = Fn544(m, b+124, b+208, dv, dw, dx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[119]))) = aD
	if aD == 0 {
		goto a
	}
	g = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[19])))
	dJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[124])))
	dK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[125])))
	aE = Fn544(m, b+120, b+208, dI, dJ, dK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[126]))) = aE
	if aE == 0 {
		goto a
	}
	R = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[19])))
	dO = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[128])))
	dP = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[129])))
	aF = Fn544(m, b+116, b+208, dN, dO, dP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[130]))) = aF
	if aF == 0 {
		goto a
	}
	n = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[19])))
	dW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[133])))
	dX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[134])))
	aG = Fn544(m, b+112, b+208, dV, dW, dX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[135]))) = aG
	if aG == 0 {
		goto a
	}
	q = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dZ
	aH = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aH
	d0 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[19])))
	d2 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[138])))
	d3 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[139])))
	aI = Fn544(m, b+108, b+208, d1, d2, d3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[140]))) = aI
	if aI == 0 {
		goto a
	}
	S = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[19])))
	d7 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[128])))
	d8 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[142])))
	aJ = Fn544(m, b+104, b+208, d6, d7, d8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[143]))) = aJ
	if aJ == 0 {
		goto a
	}
	o = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[19])))
	ef = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[79])))
	eg = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[147])))
	aK = Fn544(m, b+100, b+208, ee, ef, eg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[148]))) = aK
	if aK == 0 {
		goto a
	}
	T = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[19])))
	ek = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[108])))
	el = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[150])))
	aL = Fn544(m, b+96, b+208, ej, ek, el, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[151]))) = aL
	if aL == 0 {
		goto a
	}
	r = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = em
	en = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[19])))
	er = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[117])))
	es = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[153])))
	aM = Fn544(m, b+92, b+208, eq, er, es, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[154]))) = aM
	if aM == 0 {
		goto a
	}
	d = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[19])))
	eJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[103])))
	eK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[160])))
	aN = Fn544(m, b+88, b+208, eI, eJ, eK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[161]))) = aN
	if aN == 0 {
		goto a
	}
	U = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[19])))
	eO = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[128])))
	eP = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[163])))
	aO = Fn544(m, b+84, b+208, eN, eO, eP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[164]))) = aO
	if aO == 0 {
		goto a
	}
	V = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[19])))
	eT = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[128])))
	eU = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[166])))
	aP = Fn544(m, b+80, b+208, eS, eT, eU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[167]))) = aP
	if aP == 0 {
		goto a
	}
	W = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[19])))
	eY = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[128])))
	eZ = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[169])))
	aQ = Fn544(m, b+76, b+208, eX, eY, eZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[170]))) = aQ
	if aQ == 0 {
		goto a
	}
	k = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[19])))
	e8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[178])))
	e9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[179])))
	fa = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fa
	aR = Fn544(m, b+72, b+208, e7, e8, e9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[181]))) = aR
	if aR == 0 {
		goto a
	}
	X = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[19])))
	fe = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[184])))
	ff = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[185])))
	aS = Fn544(m, b+68, b+208, fd, fe, ff, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[186]))) = aS
	if aS == 0 {
		goto a
	}
	v = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[19])))
	fk = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[90])))
	fl = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[188])))
	aT = Fn544(m, b+64, b+208, fj, fk, fl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[189]))) = aT
	if aT == 0 {
		goto a
	}
	w = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[19])))
	fq = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[98])))
	fr = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[191])))
	aU = Fn544(m, b+60, b+208, fp, fq, fr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[192]))) = aU
	if aU == 0 {
		goto a
	}
	s = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[19])))
	fx = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[79])))
	fy = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[196])))
	aV = Fn544(m, b+56, b+208, fw, fx, fy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[197]))) = aV
	if aV == 0 {
		goto a
	}
	x = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[19])))
	fD = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[200])))
	fE = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[201])))
	aW = Fn544(m, b+52, b+208, fC, fD, fE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[202]))) = aW
	if aW == 0 {
		goto a
	}
	y = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[19])))
	fJ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[90])))
	fK = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[188])))
	aX = Fn544(m, b+48, b+208, fI, fJ, fK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[204]))) = aX
	if aX == 0 {
		goto a
	}
	z = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[19])))
	fP = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[98])))
	fQ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[206])))
	aY = Fn544(m, b+44, b+208, fO, fP, fQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[207]))) = aY
	if aY == 0 {
		goto a
	}
	Y = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[19])))
	fU = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[209])))
	fV = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[210])))
	aZ = Fn544(m, b+40, b+208, fT, fU, fV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[211]))) = aZ
	if aZ == 0 {
		goto a
	}
	A = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[19])))
	f0 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[90])))
	f1 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[188])))
	a0 = Fn544(m, b+36, b+208, fZ, f0, f1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[213]))) = a0
	if a0 == 0 {
		goto a
	}
	B = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[19])))
	f6 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[98])))
	f7 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[215])))
	a1 = Fn544(m, b+32, b+208, f5, f6, f7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[216]))) = a1
	if a1 == 0 {
		goto a
	}
	C = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[19])))
	gc = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[90])))
	gd = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[188])))
	a2 = Fn544(m, b+28, b+208, gb, gc, gd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[218]))) = a2
	if a2 == 0 {
		goto a
	}
	D = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[19])))
	gi = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[98])))
	gj = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[220])))
	a3 = Fn544(m, b+24, b+208, gh, gi, gj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[221]))) = a3
	if a3 == 0 {
		goto a
	}
	E = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[19])))
	gp = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[90])))
	gq = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[188])))
	a4 = Fn544(m, b+20, b+208, gn, gp, gq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[223]))) = a4
	if a4 == 0 {
		goto a
	}
	F = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[19])))
	gv = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[98])))
	gw = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[225])))
	a5 = Fn544(m, b+16, b+208, gu, gv, gw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[226]))) = a5
	if a5 == 0 {
		goto a
	}
	h = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[19])))
	gI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[231])))
	gJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[232])))
	a6 = Fn544(m, b+12, b+208, gH, gI, gJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[233]))) = a6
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
func Fn1865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn3804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	gA = *(*int64)(unsafe.Add(a, uint32(bE)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(bE)+uint32(_consts[235])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 14282
	e1 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ax
	}
	bX = J + 5130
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
	bZ = J + 21920
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bZ
	e2 = m.G12
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = m.Env.PyErr_Format(m, e3, J+104287, b)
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
	Fn3622(m, b4+14268, 557, b4+2194)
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
	b5 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[239])))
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
	Fn3622(m, ee+14268, h, ee+2194)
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
	bV = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[238])))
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
	eP = Fn3708(m, l3, l1+l2<<2, b+64, b+80, l2, a6, eO+14282, bI)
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
	at = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[236])))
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
	au = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[237])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = av + 14282
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = av + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av + 104833
	eT = m.G12
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = m.Env.PyErr_Format(m, eU, av+104287, b+32)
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
	az = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[236])))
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
	aA = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[237])))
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
	bX = J + 5883
	goto ay
az:
	bY = 1
	goto aA
aB:
	bZ = J + 104833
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
	Fn3622(m, ex+14268, a2, ex+2194)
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
	S = Fn3749(m, s, aB, 0)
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
	fU = m.G21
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
	o = Fn3608(m, ae, cX, cY)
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
	bt = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[242])))
	fX = m.G5
	if bt == fX {
		goto aZ
	}
	fY = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fZ = m.G29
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
	Fn3622(m, cQ+14268, 584, cQ+2194)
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
	b7 = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[239])))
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
	fi = m.G21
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
	K = Fn3608(m, C, aG, aF)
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
	fk = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[240])))
	bj = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[241])))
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
	d = Fn3749(m, K, D, cr)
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
	fm = m.G16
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
	cq = Fn3625(m, bj)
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
	fs = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[240])))
	bk = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[243])))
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
	fz = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[240])))
	bl = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[244])))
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
	fH = m.G21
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
	l = Fn3608(m, E, aH, aI)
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
	fu = m.G16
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
	cA = Fn3625(m, bk)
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
	fB = m.G16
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
	cE = Fn3625(m, bl)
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
	fJ = m.G29
	fK = m.G1
	if cP == fJ {
		gC = *(*float64)(unsafe.Add(a, uint32(l)+8))
		ar = gC
		goto c
	}
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[237])))
	fM = m.G28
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
	f1 = Fn3751(m, bt, o, 0)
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
	f6 = m.G21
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
	e = Fn3608(m, af, db, dc)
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
	f8 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[240])))
	bw = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[245])))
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
	gg = m.G21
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
	G = Fn3608(m, ah, dr, ds)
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
	q = Fn3749(m, G, e, dx)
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
	gl = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[240])))
	bz = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[246])))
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
	gv = m.G21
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
	R = Fn3608(m, aj, dK, dL)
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
	ga = m.G16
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
	dm = Fn3625(m, bw)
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
	gn = m.G16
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
	dE = Fn3625(m, bz)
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
	H = Fn3749(m, R, e, dQ)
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
	dT = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[239])))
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
	aL = Fn3720(m, aC, S, dZ)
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
func Fn4127(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var db, b, a3, dc, O, a4, aq, a5, ar, a6, dd, de, as, a7, at, a8 int32
	var P, df, dg, dh, di, dj, a9, au, av, ba, dk, bb, bc, aw, x, y int32
	var dl, dm, dn, do, bd, be, ax, z, dp, ay, q, dq, bf, az, bg, aA int32
	var bh, dr, Q, e, f, bi, bj, ds, aB, dt, G, bk, bl, du, dv, dw int32
	var aC, n, dx, dy, A, B, bm, bn, aD, aE, bo, bp, r, o, R, S int32
	var bq, C, br, bs, bt, bu, bv, T, bw, bx, by, bz, bA, bB, U, bC int32
	var bD, D, V, bE, bF, aF, bG, dz, W, s, p, dA, bH, dB, dC, dD int32
	var dE, dF, aG, bI, aH, bJ, dG, bK, aI, bL, dH, dI, aJ, X, aK, bM int32
	var bN, dJ, bO, dK, dL, d, H, Y, dM, bP, dN, dO, dP, dQ, bQ, dR int32
	var dS, bR, dT, bS, bT, bU, bV, t, bW, bX, dU, dV, aL, aM, bY, bZ int32
	var dW, Z, aa, ab, aN, aO, c, b0, b1, b2, b3, u, dX, dY, dZ, d0 int32
	var d1, b4, aP, b5, b6, d2, b7, d3, aQ, d4, d5, aR, d6, d7, aS, b8 int32
	var b9, d8, v, I, aT, ca, cb, aU, g, cc, cd, d9, ce, ea, cf, eb int32
	var ec, E, cg, ch, ed, ci, ee, cj, ef, eg, aV, aW, ck, cl, aX, cm int32
	var cn, aY, co, cp, cq, cr, cs, ac, ct, cu, cv, cw, cx, cy, cz, cA int32
	var cB, cC, eh, ei, ej, ek, J, ad, ae, aZ, a0, a1, cD, j, k, w int32
	var l, F, cE, af, cF, cG, cH, cI, cJ, cK, ag, cL, cM, ah, cN, cO int32
	var ai, cP, cQ, cR, cS, cT, cU, cV, cW, cX, a2, aj, ak, cY, cZ, c0 int32
	var c1, i, h, al, c2, c3, am, c4, c5, K, an, el, em, en, ao, c6 int32
	var c7, ap, c8, c9, da, L, N int32
	var eo int64
	_, _, _ = dh, dP, en
	db = m.G0
	b = db - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	a3 = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dc
	eo = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eo
	if l3 == 0 {
		goto I
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto e
	}
	if O == 0 {
		goto I
	}
	a4 = l1 + l2<<2
	switch l2 {
	case 0:
		goto ac
	case 1:
		goto J
	case 2:
		goto ad
	default:
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = P + 34220
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = P + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P + 21920
	df = m.G12
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_Format(m, dg, P+104287, b+16)
	a = m.M
f:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ap == 0 {
		goto n
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c8 {
		goto n
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c9
	if c9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
n:
	da = m.G1
	Fn4053(m, da+34192, 219, da+1180)
	a = m.M
	L = 0
	N = b
g:
	m.G0 = N + 128
	return L
e:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ao == 0 {
		goto f
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c6 {
		goto f
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c7
	if c7 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an + 34220
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an + 21920
	el = m.G12
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_Format(m, em, an+104287, b+48)
	a = m.M
	goto e
af:
	K = x + 2
	goto c
ag:
	K = x + 3
	goto c
h:
	be = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	z = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(z)+92))
	ay = dp
ah:
	q = *(*int32)(unsafe.Add(a, uint32(ay)))
	if q == 0 {
		goto ai
	}
	dq = m.G5
	if q != dq {
		goto aj
	}
ai:
	bf = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if bf != 0 {
		ay = bf
		goto ah
	}
	az = 0
	Q = az
	e = az
	f = az
ak:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bi
	bj = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[249])))
	aB = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[250])))
	dt = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, ds, aB, dt)
	a = m.M
	if G == bi {
		goto al
	}
	bk = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bk {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bk + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	n = G
an:
	dx = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dy = m.G21
	if dx == dy {
		goto ao
	}
	r = n
	o = 0
	R = b + 84
	S = -2147483647
o:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	bq = 0
	C = Fn4046(m, r, R, S, bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = C
	if o == bq {
		goto p
	}
	br = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < br {
		goto p
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bs
	if bs != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	bt = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bt {
		goto K
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bu
	if bu != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
K:
	if C == 0 {
		goto ap
	}
	bv = *(*int32)(unsafe.Add(a, uint32(z)+92))
	T = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = Q
	if T == 0 {
		goto q
	}
	bw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bw {
		goto q
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bx
	if bx != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
q:
	if e == 0 {
		goto r
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < by {
		goto r
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bz
	if bz != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	if f == 0 {
		i = C
		h = b
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bA {
		i = C
		h = b
		goto a
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bB
	if bB == 0 {
		c0 = C
		c1 = f
		goto L
	}
	i = C
	h = b
a:
	al = *(*int32)(unsafe.Add(a, uint32(h)+96))
	if al == 0 {
		goto s
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c2 {
		goto s
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c3
	if c3 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
s:
	am = *(*int32)(unsafe.Add(a, uint32(h)+100))
	if am == 0 {
		L = i
		N = h
		goto g
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c4 {
		L = i
		N = h
		goto g
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c5
	if c5 != 0 {
		L = i
		N = h
		goto g
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	L = i
	N = h
	goto g
M:
	a9 = (2 - l2) & 3
	if a9 == 0 {
		aw = l2
		goto aq
	}
	au = l2
	av = b + 96 + l2<<2
	ba = a9
ar:
	dk = *(*int32)(unsafe.Add(a, uint32(av)))
	if dk == 0 {
		K = au
		goto c
	}
	bb = au + 1
	bc = ba + -1
	if bc != 0 {
		au = bb
		av = av + 4
		ba = bc
		goto ar
	}
	aw = bb
aq:
	if uint32(l2+1) < 3 {
		goto h
	}
	x = aw
	y = b + 96 + aw<<2
as:
	dl = *(*int32)(unsafe.Add(a, uint32(y)))
	if dl == 0 {
		K = x
		goto c
	}
	dm = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if dm != 0 {
		goto at
	}
	K = x + 1
	goto c
ac:
	di = m.G1
	dj = Fn4093(m, l3, a4, b+80, b+96, l2, O, di+34220)
	a = m.M
	if dj < 0 {
		goto e
	}
	goto M
I:
	if l2 != 2 {
		goto ae
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a7 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a7 + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a8 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a8 + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at
	goto h
J:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < a6 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = a6 + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ar
	dd = m.G1
	de = Fn4093(m, l3, a4, b+80, b+96, l2, O, dd+34220)
	a = m.M
	if de < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto M
ad:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < a5 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = a5 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aq
	goto J
at:
	dn = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if dn == 0 {
		goto af
	}
	do = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if do == 0 {
		goto ag
	}
	bd = x + 4
	if bd != 2 {
		x = bd
		y = y + 16
		goto as
	}
	goto h
aj:
	bg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bg {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bg + 1
ay:
	aA = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bh {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bh + 1
az:
	dr = m.Env.PyException_GetTraceback(m, q)
	a = m.M
	Q = q
	e = aA
	f = dr
	goto ak
L:
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
	i = c0
	h = b
	goto a
b:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	V = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if V == D {
		goto t
	}
	bE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bE {
		goto t
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bF
	if bF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
t:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aF
	bG = *(*int32)(unsafe.Add(a, uint32(z)+88))
	dz = m.G22
	W = 229
	if bG == aF {
		ad = D
		ae = W
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	p = *(*int32)(unsafe.Add(a, uint32(dz)))
	if s == p {
		goto u
	}
	dA = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dA)+84))
	if bH&67108864 == 0 {
		goto aA
	}
	dB = Fn4094(m, s, p)
	a = m.M
	aJ = dB
N:
	X = 0
	if aJ == X {
		j = X
		k = X
		w = X
		l = D
		F = W
		goto d
	}
u:
	aK = m.G1
	Fn4053(m, aK+34192, 229, aK+1180)
	a = m.M
	Fn4096(m, z, b+120, b+112, b+116)
	a = m.M
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[251])))
	dJ = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(dJ)+72))
	if bO == bM {
		goto aB
	}
	dK = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, ax, bN)
	a = m.M
	d = dK
aC:
	H = 232
	Y = 0
	if d == Y {
		ad = Y
		ae = H
		goto i
	}
	dM = m.G5
	if d != dM {
		goto aD
	}
	bP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bP + 18896
	dN = m.G4
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_Format(m, dO, bP+104538, b)
	a = m.M
	dQ = m.G5
	aZ = dQ
	a0 = Y
	a1 = H
O:
	cD = 0
	j = cD
	k = aZ
	w = cD
	l = a0
	F = a1
d:
	cE = *(*int32)(unsafe.Add(a, uint32(z)+92))
	af = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = Q
	if af == 0 {
		goto v
	}
	cF = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cF {
		goto v
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cG
	if cG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
v:
	if e == 0 {
		goto w
	}
	cH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cH {
		goto w
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cI
	if cI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	if f == 0 {
		goto x
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cJ {
		goto x
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cK
	if cK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ag == 0 {
		goto y
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cL {
		goto y
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cM
	if cM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
y:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ah == 0 {
		goto z
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cN {
		goto z
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cO
	if cO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
z:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ai == 0 {
		goto A
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cP {
		goto A
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cQ
	if cQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
A:
	if j == 0 {
		goto B
	}
	cR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cR {
		goto B
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cS
	if cS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	if k == 0 {
		goto C
	}
	cT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cT {
		goto C
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cU
	if cU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	if l == 0 {
		goto D
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cV {
		goto D
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cW
	if cW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	cX = m.G1
	Fn4053(m, cX+34192, F, cX+1180)
	a = m.M
	a2 = 0
	if w == a2 {
		i = a2
		h = b
		goto a
	}
	aj = a2
	ak = w
aE:
	cY = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cY {
		i = aj
		h = b
		goto a
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cZ
	if cZ != 0 {
		i = aj
		h = b
		goto a
	}
	c0 = aj
	c1 = ak
	goto L
al:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto aF
	}
	du = m.G16
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_GivenExceptionMatches(m, bl, dv)
	a = m.M
	if dw == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	aC = Fn4059(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aC
	if aC == 0 {
		goto b
	}
	n = aC
	goto an
ao:
	A = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = A
	B = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bm {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bm + 1
aG:
	bn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bn {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bn + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = B
	aD = 2
	aE = b + 80
	bo = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bo {
		r = B
		o = A
		R = aE
		S = aD
		goto o
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bp
	if bp != 0 {
		r = B
		o = A
		R = aE
		S = aD
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	r = B
	o = A
	R = aE
	S = aD
	goto o
ap:
	U = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if U == 0 {
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bC {
		goto b
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bD
	if bD != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto b
i:
	aZ = 0
	a0 = ad
	a1 = ae
	goto O
aA:
	dC = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+84))
	if -1 < dD {
		goto j
	}
	if -1 < bH {
		goto j
	}
	dE = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if dE&1073741824 == 0 {
		goto j
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if dF&64 == 0 {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(s)+172))
	if aG == 0 {
		goto aI
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if bI < 1 {
		ad = D
		ae = W
		goto i
	}
	aH = aG + 16
	bJ = bI
aJ:
	dG = *(*int32)(unsafe.Add(a, uint32(aH)))
	if dG == p {
		goto u
	}
	bK = bJ + -1
	if bK == 0 {
		ad = D
		ae = W
		goto i
	}
	aH = aH + 4
	bJ = bK
	goto aJ
j:
	dI = m.Env.PyErr_GivenExceptionMatches(m, s, p)
	a = m.M
	aJ = dI
	goto N
aI:
	aI = s
aK:
	if aI == 0 {
		goto aL
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aI)+128))
	if bL != p {
		aI = bL
		goto aK
	}
	goto u
aL:
	dH = m.G18
	aJ = base.B2i32(p == dH)
	goto N
aB:
	dL = m.Env.PyObject_GetAttr(m, ax, bN)
	a = m.M
	d = dL
	goto aC
aD:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dR = m.G11
	dS = m.G1
	if bQ == dR {
		goto aM
	}
	bR = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[252])))
	dT = m.G33
	if bQ != dT {
		goto aN
	}
aM:
	bS = m.Env.PyDict_Size(m, d)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	if bT <= 1073741823 {
		goto aO
	}
	ab = d
	aN = bS
	aO = 1
P:
	if ab != 0 {
		c = ab
		b0 = aN
		b1 = aO
		goto Q
	}
	aZ = d
	a0 = Y
	a1 = H
	goto O
Q:
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b2 {
		goto R
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b3
	if b3 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
R:
	u = 0
aP:
	if b1 == 0 {
		goto aQ
	}
	dX = m.Env.PyDict_Size(m, c)
	a = m.M
	if b0 == dX {
		goto aR
	}
	dY = m.G1
	dZ = m.G6
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	m.Env.PyErr_SetString(m, d0, dY+39568)
	a = m.M
	v = 0
	I = -1
k:
	switch I + 1 {
	case 0:
		j = c
		k = 0
		w = u
		l = v
		F = H
		goto d
	case 1:
		cA = v
		goto S
	default:
		g = v
	}
l:
	if u == 0 {
		goto E
	}
	cc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cc {
		goto E
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cd
	if cd != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
E:
	d9 = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[253])))
	ea = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(ea)+72))
	if cf == 0 {
		goto aS
	}
	eb = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, g, ce)
	a = m.M
	E = eb
aT:
	if E != 0 {
		goto aU
	}
	cz = 233
aV:
	j = c
	k = 0
	w = g
	l = 0
	F = cz
	goto d
T:
	c = t
	b0 = 0
	b1 = 0
	goto Q
aN:
	if bR == 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	bV = 0
	t = m.Env.PyObject_VectorcallMethod(m, bR, b+80, int32(-2147483647), bV)
	a = m.M
	if t != 0 {
		goto aX
	}
	bW = 0
	j = bV
	k = d
	w = bW
	l = bW
	F = H
	goto d
aO:
	bU = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bT + bU
	ab = d
	aN = bS
	aO = bU
	goto P
m:
	ab = Z
	aN = 0
	aO = aa
	goto P
aW:
	dW = m.Env.PyObject_GetIter(m, d)
	a = m.M
	Z = dW
	aa = 0
	goto m
aX:
	bX = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dU = m.G31
	if bX == dU {
		goto T
	}
	dV = m.G32
	if bX == dV {
		goto T
	}
	aL = m.Env.PyObject_GetIter(m, t)
	a = m.M
	aM = 0
	bY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bY {
		Z = aL
		aa = aM
		goto m
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bZ
	if bZ != 0 {
		Z = aL
		aa = aM
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	Z = aL
	aa = aM
	goto m
S:
	cB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cB {
		goto U
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cC
	if cC != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	eh = m.Env.PyThreadState_Get(m)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn4129(m, eh, ei, ej, ek)
	a = m.M
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = J
	j = J
	k = J
	w = u
	l = cA
	F = 236
	goto d
V:
	cA = 0
	goto S
aY:
	ed = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[254])))
	ee = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ee)+72))
	if cj == 0 {
		goto aZ
	}
	ef = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, g, ci)
	a = m.M
	aV = ef
a0:
	if aV != 0 {
		goto a1
	}
	cz = 234
	goto aV
W:
	*(*int32)(unsafe.Add(a, uint32(aU))) = cb + 1
	g = aU
	goto l
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aQ + 1
	aT = *(*int32)(unsafe.Add(a, uint32(c+16+aQ<<2)))
	ca = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741824 <= ca {
		g = aT
		goto l
	}
	cb = ca
	aU = aT
	goto W
aQ:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d3 = m.G31
	if b7 != d3 {
		goto a3
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aQ < d4 {
		goto a2
	}
	goto V
aR:
	d1 = m.Env.PyDict_Next(m, c, b+108, b+80, b+124)
	a = m.M
	if d1 == 0 {
		b4 = 0
		v = b4
		I = b4
		goto k
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+124))
	b5 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < b5 {
		v = aP
		I = 1
		goto k
	}
	b6 = 1
	*(*int32)(unsafe.Add(a, uint32(aP))) = b5 + b6
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	v = d2
	I = b6
	goto k
a3:
	d5 = m.G32
	if b7 != d5 {
		goto a4
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+108))
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d6 <= aR {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aR + 1
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(d7+aR<<2)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741824 <= b8 {
		g = aS
		goto l
	}
	cb = b8
	aU = aS
	goto W
a4:
	b9 = m.Env.PyIter_Next(m, c)
	a = m.M
	if b9 != 0 {
		g = b9
		goto l
	}
	d8 = Fn4128(m)
	a = m.M
	v = 0
	I = d8
	goto k
aS:
	ec = m.Env.PyObject_GetAttr(m, g, ce)
	a = m.M
	E = ec
	goto aT
aU:
	cg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cg {
		goto X
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ch
	if ch != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
X:
	if E != be {
		u = g
		goto aP
	}
	goto aY
aZ:
	eg = m.Env.PyObject_GetAttr(m, g, ci)
	a = m.M
	aV = eg
	goto a0
a1:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ck = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ck {
		goto Y
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = cl
	if cl != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cm = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cm {
		goto Z
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = cn
	if cn != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	aY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	co = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < co {
		goto aa
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = cp
	if cp != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	cq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cq {
		goto ab
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cr
	if cr != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ab:
	cs = *(*int32)(unsafe.Add(a, uint32(z)+92))
	ac = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = Q
	if ac == 0 {
		goto F
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ct {
		goto F
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cu
	if cu != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
F:
	if e == 0 {
		goto G
	}
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cv {
		goto G
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cw
	if cw != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	if f == 0 {
		goto H
	}
	cx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cx {
		goto H
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cy
	if cy != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	aj = aV
	ak = g
	goto aE
}
func Fn4296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ce, e8, b, e9, bx, by, cf, fa, fb, Q, aB, fc, fd, fe, aC, cg int32
	var c, ff, ch, fg, ci, fh, aD, fi, fj, fk, cj, ck, fl, k, fm, fn int32
	var fo, fp, cl, cm, bz, cn, co, cp, fq, cq, fr, cr, fs, ft, l, cs int32
	var ct, bA, fu, fv, r, cu, bB, cv, cw, cx, aE, fw, cy, fx, cz, fy int32
	var fz, R, cA, fA, fB, cB, bC, cC, cD, an, s, fC, fD, bD, fE, fF int32
	var fG, W, aF, cE, fH, fI, aG, cF, cG, cH, cI, cJ, cK, aH, cL, aI int32
	var fJ, fK, aJ, cM, cN, bE, bF, bG, fL, cO, fM, cP, fN, fO, X, cQ int32
	var cR, cS, fP, bH, bI, e, i, f, g, fQ, cT, fR, cU, fS, fT, S int32
	var cV, cW, cX, cY, aK, cZ, fU, fV, ao, c0, c1, fW, fX, d, c2, c3 int32
	var c4, c5, c6, c7, fY, fZ, f0, f1, c8, c9, da, f2, f3, db, dc, aL int32
	var dd, f4, de, aM, df, dg, ap, f5, f6, f7, f8, dh, di, dj, f9, ga int32
	var gb, aN, dk, aO, dl, j, gc, bJ, w, aq, dm, gd, ge, dn, do, t int32
	var u, dp, dq, dr, ds, dt, gf, gg, aP, du, dv, dw, dx, ar, as, dy int32
	var dz, gh, gi, aQ, dA, dB, dC, dD, dE, Y, dF, aR, dG, dH, dI, dJ int32
	var gj, dK, dL, gk, gl, gm, aS, aT, aU, aV, aW, aX, x, y, z, A int32
	var B, bK, bL, bM, bN, bO, bP, bQ, dM, dN, aY, dO, dP, dQ, dR, dS int32
	var dT, dU, dV, dW, dX, o, p, q, h, gn, dY, gp, dZ, gq, gr, T int32
	var d0, d1, d2, d3, gs, aZ, gt, d4, gu, gv, n, gw, gx, gy, gz, d5 int32
	var d6, gA, d7, gB, gC, U, d8, gD, gE, d9, ea, eb, gF, ec, gG, ed int32
	var gH, gI, V, ee, ef, eg, eh, C, gJ, gK, bR, gL, gM, gN, Z, ei int32
	var ej, gO, gP, a0, ek, el, em, en, eo, gQ, gR, a1, ep, eq, er, es int32
	var et, eu, ev, ew, gS, ex, gT, ey, gU, gV, bS, ez, eA, gW, gX, a2 int32
	var eB, eC, eD, eE, eF, eG, gY, gZ, a3, eH, eI, eJ, eK, bT, bU, bV int32
	var bW, bX, bY, bZ, b0, b1, b2, b3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var eL, eM, aa, ab, ac, ad, ae, af, ag, bc, bd, be, bf, bg, bh, bi int32
	var eN, eO, at, au, av, bj, aw, ax, ay, eP, eQ, eR, eS, eT, eU, b4 int32
	var g0, D, eV, E, F, G, H, I, eW, bk, b5, bl, bm, bn, bo, bp int32
	var b6, eX, ah, ai, aj, ak, al, am, bq, b7, b8, b9, ca, cb, g1, cc int32
	var cd, br, bs, bt, bu, bv, eY, J, K, L, N, O, eZ, e0, e1, e2 int32
	var e3, e4, v, P, bw, e5, e6, e7, az, aA int32
	var g2 int64
	_, _, _, _, _ = fe, fk, f8, gb, gm
	ce = 0
	e8 = m.G0
	b = e8 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ce
	e9 = m.G1
	g2 = *(*int64)(unsafe.Add(a, uint32(e9)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g2
	if l3 == ce {
		goto A
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bx < 0 {
		goto d
	}
	if bx == 0 {
		goto A
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto at
	default:
	}
au:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aD + 41387
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aD + 104833
	fi = m.G12
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = m.Env.PyErr_Format(m, fj, aD+104287, b+48)
	a = m.M
d:
	e7 = m.G1
	Fn4200(m, e7+41375, 99, e7+784)
	a = m.M
	az = b
	aA = 0
i:
	m.G0 = az + 128
	return aA
C:
	if k != 0 {
		goto av
	}
	bE = 101
	bF = 0
D:
	bG = 0
	E = bG
	F = bG
	G = bE
	H = bF
	I = bG
c:
	eW = m.G1
	Fn4200(m, eW+41375, G, eW+784)
	a = m.M
	ah = E
	ai = b
	aj = F
	ak = 0
	al = H
	am = I
j:
	if ah == 0 {
		J = ai
		K = aj
		L = ak
		N = al
		O = am
		goto k
	}
	bq = ah
	b7 = ai
	b8 = aj
	b9 = ak
	ca = al
	cb = am
E:
	g1 = *(*int32)(unsafe.Add(a, uint32(bq)))
	cc = bq
	cd = g1
	br = b7
	bs = b8
	bt = b9
	bu = ca
	bv = cb
aw:
	if 1073741823 < cd {
		J = br
		K = bs
		L = bt
		N = bu
		O = bv
		goto k
	}
	eY = cd + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = eY
	if eY != 0 {
		J = br
		K = bs
		L = bt
		N = bu
		O = bv
		goto k
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
	J = br
	K = bs
	L = bt
	N = bu
	O = bv
k:
	if K == 0 {
		goto n
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eZ {
		goto n
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = e0
	if e0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
n:
	if O == 0 {
		goto o
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < e1 {
		goto o
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = e2
	if e2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
o:
	if N == 0 {
		v = J
		P = L
		goto l
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < e3 {
		v = J
		P = L
		goto l
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = e4
	if e4 != 0 {
		v = J
		P = L
		goto l
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	v = J
	P = L
l:
	bw = *(*int32)(unsafe.Add(a, uint32(v)+108))
	if bw == 0 {
		az = v
		aA = P
		goto i
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < e5 {
		az = v
		aA = P
		goto i
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = e6
	if e6 != 0 {
		az = v
		aA = P
		goto i
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	az = v
	aA = P
	goto i
ax:
	fl = m.Env.PyObject_GetAttr(m, c, ch)
	a = m.M
	k = fl
	goto C
ay:
	if Q == 0 {
		goto d
	}
	cj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cj {
		goto d
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ck
	if ck != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto d
p:
	ff = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[256])))
	fg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(fg)+72))
	if ci == 0 {
		goto ax
	}
	fh = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, c, ch)
	a = m.M
	k = fh
	goto C
A:
	if l2 != 1 {
		goto au
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	cg = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cg {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cg + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
	c = aC
	goto p
B:
	fa = m.G1
	fb = Fn4280(m, l3, l1+l2<<2, b+112, b+108, l2, bx, fa+41387)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if fb < 0 {
		goto ay
	}
	if l2 != 0 {
		c = Q
		goto p
	}
	if Q != 0 {
		c = Q
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aB + 41387
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB + 104833
	fc = m.G12
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_Format(m, fd, aB+104287, b+80)
	a = m.M
	goto d
at:
	by = *(*int32)(unsafe.Add(a, uint32(l1)))
	cf = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cf {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cf + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = by
	goto B
F:
	if 1073741823 < b5 {
		ah = bk
		ai = bl
		aj = bm
		ak = bn
		al = bo
		am = bp
		goto j
	}
	eX = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = eX
	if eX != 0 {
		ah = bk
		ai = bl
		aj = bm
		ak = bn
		al = bo
		am = bp
		goto j
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	ah = bk
	ai = bl
	aj = bm
	ak = bn
	al = bo
	am = bp
	goto j
a:
	eV = m.G1
	Fn4200(m, eV+41375, D, eV+784)
	a = m.M
	bq = h
	b7 = b
	b8 = o
	b9 = 0
	ca = p
	cb = q
	goto E
aB:
	ah = au
	ai = at
	aj = av
	ak = 0
	al = aw
	am = ax
	goto j
G:
	g0 = *(*int32)(unsafe.Add(a, uint32(b4)))
	bk = eQ
	b5 = g0
	bl = eR
	bm = eS
	bn = 0
	bo = eT
	bp = eU
	b6 = b4
	goto F
m:
	eP = m.G1
	Fn4200(m, eP+41375, bj, eP+784)
	a = m.M
	if ay == 0 {
		goto aB
	}
	eQ = au
	eR = at
	eS = av
	eT = aw
	eU = ax
	b4 = ay
	goto G
H:
	eN = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eN {
		at = b
		au = bd
		av = be
		bj = bf
		aw = bg
		ax = bh
		ay = bi
		goto m
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = eO
	if eO != 0 {
		at = b
		au = bd
		av = be
		bj = bf
		aw = bg
		ax = bh
		ay = bi
		goto m
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	at = b
	au = bd
	av = be
	bj = bf
	aw = bg
	ax = bh
	ay = bi
	goto m
h:
	if aa == 0 {
		at = b
		au = ab
		av = ac
		bj = ad
		aw = ae
		ax = af
		ay = ag
		goto m
	}
	bc = aa
	bd = ab
	be = ac
	bf = ad
	bg = ae
	bh = af
	bi = ag
	goto H
I:
	eL = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eL {
		aa = a5
		ab = a6
		ac = a7
		ad = a8
		ae = a9
		af = ba
		ag = bb
		goto h
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eM
	if eM != 0 {
		aa = a5
		ab = a6
		ac = a7
		ad = a8
		ae = a9
		af = ba
		ag = bb
		goto h
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	aa = a5
	ab = a6
	ac = a7
	ad = a8
	ae = a9
	af = ba
	ag = bb
	goto h
q:
	a4 = b1
	a5 = 0
	a6 = h
	a7 = o
	a8 = b2
	a9 = p
	ba = q
	bb = b3
	goto I
J:
	if bT == 0 {
		aa = bU
		ab = bV
		ac = bW
		ad = bX
		ae = bY
		af = bZ
		ag = b0
		goto h
	}
	a4 = bT
	a5 = bU
	a6 = bV
	a7 = bW
	a8 = bX
	a9 = bY
	ba = bZ
	bb = b0
	goto I
K:
	h = dX
r:
	gn = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[257])))
	gp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(gp)+72))
	if dZ == 0 {
		goto aC
	}
	gq = m.T0[dZ].(func(*base.Module, int32, int32) int32)(m, c, dY)
	a = m.M
	T = gq
aD:
	if T != 0 {
		goto aE
	}
	D = 117
	goto a
L:
	dV = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < dV {
		goto M
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = dW
	if dW != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
M:
	bT = dN
	bU = dU
	bV = dO
	bW = dP
	bX = dQ
	bY = dR
	bZ = dS
	b0 = dT
	goto J
s:
	dM = 0
	dN = dM
	aY = bK
	dO = bL
	dP = bM
	dQ = bN
	dR = bO
	dS = bP
	dT = bQ
	dU = dM
	goto L
aF:
	bK = aS
	bL = aU
	bM = aT
	bN = aV
	bO = aW
	bP = aX
	bQ = 0
	goto s
b:
	E = y
	F = x
	G = z
	H = A
	I = B
	goto c
t:
	if aS != 0 {
		goto aF
	}
	x = aT
	y = aU
	z = aV
	A = aW
	B = aX
	goto b
N:
	dH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dH {
		goto O
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dI
	if dI != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	dJ = 113
	gj = Fn4295(m)
	a = m.M
	if gj != 0 {
		aS = w
		aT = d
		aU = e
		aV = dJ
		aW = f
		aX = g
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dG
	dK = m.G1
	if w != 0 {
		goto aG
	}
	dL = 21920
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dK + dL
	gk = m.G22
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = m.Env.PyErr_Format(m, gl, dK+45284, b+32)
	a = m.M
	aS = w
	aT = d
	aU = e
	aV = dJ
	aW = f
	aX = g
	goto t
e:
	dF = m.G1
	Fn4200(m, dF+41375, Y, dF+784)
	a = m.M
	aR = 0
	eQ = aR
	eR = b
	eS = aR
	eT = aR
	eU = aR
	b4 = r
	goto G
aI:
	if 1073741823 < aF {
		Y = an
		goto e
	}
	dE = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dE
	if dE != 0 {
		Y = an
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	Y = an
	goto e
aJ:
	fL = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[258])))
	fM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(fM)+72))
	if cP == 0 {
		goto aK
	}
	fN = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, c, cO)
	a = m.M
	X = fN
aL:
	if X != 0 {
		goto aM
	}
	cQ = 0
	E = aJ
	F = cQ
	G = 109
	H = aI
	I = cQ
	goto c
av:
	fm = m.G9
	if k == fm {
		goto P
	}
	fn = m.G10
	if k == fn {
		goto P
	}
	fo = m.G5
	if k != fo {
		goto aN
	}
P:
	fp = m.G9
	cn = base.B2i32(k == fp)
aO:
	co = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < co {
		goto Q
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cp
	if cp != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	if cn == 0 {
		goto aP
	}
	fq = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[256])))
	fr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(fr)+72))
	if cr == 0 {
		goto aQ
	}
	fs = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, c, cq)
	a = m.M
	l = fs
aR:
	cs = 102
	if l != 0 {
		goto aS
	}
	bE = cs
	bF = 0
	goto D
aN:
	cl = 0
	cm = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if cl <= cm {
		cn = cm
		goto aO
	}
	bz = 0
	aS = k
	aT = bz
	aU = bz
	aV = 101
	aW = cl
	aX = bz
	goto t
aP:
	cL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cL {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cL + 1
aT:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aI
	fJ = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	aJ = m.Env.PyObject_VectorcallMethod(m, fK, b+112, int32(-2147483647), aI)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cM {
		goto R
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cN
	if cN != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	if aJ != 0 {
		goto aJ
	}
	bE = 107
	bF = aI
	goto D
aQ:
	ft = m.Env.PyObject_GetAttr(m, c, cq)
	a = m.M
	l = ft
	goto aR
aS:
	ct = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ct {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ct + 1
aU:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bA
	fu = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l
	r = m.Env.PyObject_VectorcallMethod(m, fv, b+112, int32(-2147483647), bA)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cu {
		goto u
	}
	bB = cu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bB
	if bB != 0 {
		cw = bB
		goto aV
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cv {
		goto u
	}
	cw = cv
aV:
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cx
	if cx != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	aE = 0
	if r == aE {
		E = aE
		F = aE
		G = cs
		H = bA
		I = aE
		goto c
	}
	fw = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[261])))
	fx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(fx)+72))
	if cz == 0 {
		goto aW
	}
	fy = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, c, cy)
	a = m.M
	R = fy
aX:
	if R != 0 {
		goto aY
	}
	Y = 103
	goto e
aW:
	fz = m.Env.PyObject_GetAttr(m, c, cy)
	a = m.M
	R = fz
	goto aX
aY:
	cA = 0
	fA = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[262])))
	cB = Fn4287(m, R, fB)
	a = m.M
	if !(cA <= cB) {
		bC = 0
		bK = R
		bL = cA
		bM = bC
		bN = 103
		bO = bC
		bP = bC
		bQ = r
		goto s
	}
	cC = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cC {
		goto S
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cD
	if cD != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
S:
	if cB == 0 {
		goto v
	}
	an = 104
	s = m.Env.PyObject_Repr(m, r)
	a = m.M
	if s == 0 {
		Y = an
		goto e
	}
	fC = m.G5
	fD = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[263])))
	if s == fC {
		goto aZ
	}
	fE = m.G5
	if bD != fE {
		goto a0
	}
aZ:
	fF = m.Env.PyNumber_Add(m, bD, s)
	a = m.M
	W = fF
a1:
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if W == 0 {
		goto aI
	}
	if 1073741823 < aF {
		goto T
	}
	cE = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cE
	if cE != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	fH = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = W
	aG = Fn4192(m, fI, b+116, -2147483647)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cF {
		goto U
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cG
	if cG != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
U:
	if aG == 0 {
		Y = an
		goto e
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cH {
		goto v
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cI
	if cI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
v:
	cJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if cJ <= 1073741823 {
		goto a2
	}
	v = b
	P = r
	goto l
a0:
	fG = m.Env.PyUnicode_Concat(m, bD, s)
	a = m.M
	W = fG
	goto a1
a2:
	cK = cJ + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = cK
	aH = 0
	bk = aH
	b5 = cK
	bl = b
	bm = aH
	bn = r
	bo = aH
	bp = aH
	b6 = r
	goto F
aK:
	fO = m.Env.PyObject_GetAttr(m, c, cO)
	a = m.M
	X = fO
	goto aL
aM:
	cR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cR {
		goto V
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cS
	if cS != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
V:
	fP = m.G5
	if X == fP {
		bH = 0
		dX = aJ
		o = bH
		p = bH
		q = bH
		goto K
	}
	bI = 0
	e = aJ
	i = bI
	f = bI
	g = bI
w:
	fQ = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[258])))
	fR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(fR)+72))
	if cU == 0 {
		goto a3
	}
	fS = m.T0[cU].(func(*base.Module, int32, int32) int32)(m, c, cT)
	a = m.M
	S = fS
a4:
	if S != 0 {
		goto a5
	}
	E = e
	F = i
	G = 110
	H = f
	I = g
	goto c
a3:
	fT = m.Env.PyObject_GetAttr(m, c, cT)
	a = m.M
	S = fT
	goto a4
a5:
	cV = 0
	cW = Fn4297(m, e, S)
	a = m.M
	if !(cV <= cW) {
		bK = S
		bL = e
		bM = i
		bN = 110
		bO = f
		bP = g
		bQ = cV
		goto s
	}
	cX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cX {
		goto W
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cY
	if cY != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
W:
	if cW == 0 {
		dX = e
		o = i
		p = f
		q = g
		goto K
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aK + 1
	if aK == 1073741823 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aK + 2
X:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cZ
	fU = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	ao = m.Env.PyObject_VectorcallMethod(m, fV, b+112, int32(-2147483647), cZ)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c0 {
		goto Y
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c1
	if c1 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Y:
	if ao == 0 {
		bc = c
		bd = e
		be = i
		bf = 111
		bg = f
		bh = g
		bi = 0
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ao
	fW = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	d = m.Env.PyObject_VectorcallMethod(m, fX, b+112, int32(-2147483646), int32(0))
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c2 {
		goto Z
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c3
	if c3 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	c4 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c4 {
		goto aa
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c5
	if c5 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aa:
	if d == 0 {
		E = e
		F = i
		G = 111
		H = f
		I = g
		goto c
	}
	if i == 0 {
		goto x
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c6 {
		goto x
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c7
	if c7 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	fY = m.G9
	if d == fY {
		goto ab
	}
	fZ = m.G10
	if d == fZ {
		goto ab
	}
	f0 = m.G5
	if d != f0 {
		goto a6
	}
ab:
	f1 = m.G9
	c9 = base.B2i32(d == f1)
a7:
	if c9 == 0 {
		ar = f
		as = g
		goto ac
	}
	da = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f2 = m.G31
	if da == f2 {
		goto a8
	}
	f3 = m.G32
	if da != f3 {
		goto a9
	}
	db = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if db != 2 {
		ap = db
		goto ad
	}
	dc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dd {
		de = dc
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = dd + 1
	f4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	de = f4
ba:
	aM = *(*int32)(unsafe.Add(a, uint32(de)+4))
	df = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < df {
		t = aM
		u = aL
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = df + 1
	t = aM
	u = aL
f:
	if g == 0 {
		goto y
	}
	dp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dp {
		goto y
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dq
	if dq != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	if f == 0 {
		goto z
	}
	dr = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dr {
		goto z
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ds
	if ds != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	dt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dt {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dt + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = t
	gf = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	aP = m.Env.PyObject_VectorcallMethod(m, gg, b+112, int32(-2147483645), int32(0))
	a = m.M
	du = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < du {
		goto ae
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dv
	if dv != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ae:
	if aP != 0 {
		goto bc
	}
	x = d
	y = e
	z = 114
	A = t
	B = u
	goto b
a6:
	c8 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= c8 {
		c9 = c8
		goto a7
	}
	x = d
	y = e
	z = 112
	A = f
	B = g
	goto b
ac:
	dy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dy {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dy + 1
bd:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dz
	gh = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	aQ = m.Env.PyObject_VectorcallMethod(m, gi, b+112, int32(-2147483647), dz)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dA {
		goto af
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dB
	if dB != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	if aQ != 0 {
		goto be
	}
	x = d
	y = e
	z = 115
	A = ar
	B = as
	goto b
a9:
	j = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if j != 0 {
		goto bf
	}
	x = d
	y = e
	z = 113
	A = f
	B = g
	goto b
bg:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dk = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dk {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = dk + 1
bh:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dl = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dl {
		t = aO
		u = aN
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = dl + 1
	t = aO
	u = aN
	goto f
ad:
	if ap < 3 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	f5 = m.G1
	f6 = m.G22
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = m.Env.PyErr_Format(m, f7, f5+104371, b)
	a = m.M
	x = d
	y = e
	z = 113
	A = f
	B = g
	goto b
a8:
	dg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dg == 2 {
		goto bg
	}
	ap = dg
	goto ad
bi:
	dh = 113
	if ap < 0 {
		x = d
		y = e
		z = dh
		A = f
		B = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ap
	di = m.G1
	if ap == 1 {
		goto bj
	}
	dj = 21920
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = di + dj
	f9 = m.G22
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = m.Env.PyErr_Format(m, ga, di+45284, b+16)
	a = m.M
	x = d
	y = e
	z = dh
	A = f
	B = g
	goto b
bj:
	dj = 104833
	goto bk
bf:
	gc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(gc)+112))
	w = m.T0[bJ].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if w == 0 {
		dG = 0
		goto N
	}
	aq = m.T0[bJ].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if aq == 0 {
		dG = 1
		goto N
	}
	dm = 0
	gd = m.T0[bJ].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	ge = Fn4292(m, gd, 2)
	a = m.M
	if !(dm <= ge) {
		dN = aq
		aY = w
		dO = e
		dP = d
		dQ = 113
		dR = f
		dS = g
		dT = dm
		dU = j
		goto L
	}
	dn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dn {
		t = aq
		u = w
		goto f
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = do
	if do != 0 {
		t = aq
		u = w
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	t = aq
	u = w
	goto f
bc:
	dw = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dw {
		goto ag
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dx
	if dx != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ag:
	ar = t
	as = u
	goto ac
be:
	dC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dC {
		e = aQ
		i = d
		f = ar
		g = as
		goto w
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dD
	if dD != 0 {
		e = aQ
		i = d
		f = ar
		g = as
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	e = aQ
	i = d
	f = ar
	g = as
	goto w
aG:
	dL = 104833
	goto aH
aC:
	gr = m.Env.PyObject_GetAttr(m, c, dY)
	a = m.M
	T = gr
	goto aD
aE:
	d0 = 0
	d1 = Fn4297(m, h, T)
	a = m.M
	if !(d0 <= d1) {
		b1 = T
		b2 = 117
		b3 = d0
		goto q
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < d2 {
		goto ah
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = d3
	if d3 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ah:
	gs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(gs)+72))
	if d1 == 0 {
		goto bl
	}
	gt = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[268])))
	if aZ == 0 {
		goto bm
	}
	gu = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, c, d4)
	a = m.M
	n = gu
bn:
	if n != 0 {
		goto bo
	}
	D = 118
	goto a
ai:
	ev = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ev {
		goto aj
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ew
	if ew != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aj:
	if eu != 0 {
		goto bp
	}
	gS = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[257])))
	gT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(gT)+72))
	if ey == 0 {
		goto bq
	}
	gU = m.T0[ey].(func(*base.Module, int32, int32) int32)(m, c, ex)
	a = m.M
	bS = gU
br:
	if bS != 0 {
		bq = h
		b7 = b
		b8 = o
		b9 = bS
		ca = p
		cb = q
		goto E
	}
	D = 119
	goto a
bl:
	gA = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[261])))
	if aZ == 0 {
		goto bs
	}
	gB = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, c, d7)
	a = m.M
	U = gB
bt:
	if U != 0 {
		goto bu
	}
	D = 124
	goto a
bm:
	gv = m.Env.PyObject_GetAttr(m, c, d4)
	a = m.M
	n = gv
	goto bn
bo:
	gw = m.G9
	if n == gw {
		goto ak
	}
	gx = m.G10
	if n == gx {
		goto ak
	}
	gy = m.G5
	if n != gy {
		goto bv
	}
ak:
	gz = m.G9
	eu = base.B2i32(n == gz)
	goto ai
bv:
	d5 = 0
	d6 = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if d5 <= d6 {
		eu = d6
		goto ai
	}
	bT = n
	bU = 0
	bV = h
	bW = o
	bX = 118
	bY = p
	bZ = q
	b0 = d5
	goto J
bs:
	gC = m.Env.PyObject_GetAttr(m, c, d7)
	a = m.M
	U = gC
	goto bt
bu:
	d8 = 0
	gD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[262])))
	d9 = Fn4287(m, U, gE)
	a = m.M
	if !(d8 <= d9) {
		b1 = U
		b2 = 124
		b3 = d8
		goto q
	}
	ea = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ea {
		goto al
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eb
	if eb != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
al:
	if d9 == 0 {
		goto g
	}
	gF = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[257])))
	gG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(gG)+72))
	if ed == 0 {
		goto bw
	}
	gH = m.T0[ed].(func(*base.Module, int32, int32) int32)(m, c, ec)
	a = m.M
	V = gH
bx:
	if V != 0 {
		goto by
	}
	D = 125
	goto a
g:
	es = *(*int32)(unsafe.Add(a, uint32(h)))
	if es <= 1073741823 {
		goto bz
	}
	J = b
	K = o
	L = h
	N = p
	O = q
	goto k
bw:
	gI = m.Env.PyObject_GetAttr(m, c, ec)
	a = m.M
	V = gI
	goto bx
by:
	ee = 0
	ef = Fn4298(m, h, V)
	a = m.M
	if !(ee <= ef) {
		b1 = V
		b2 = 125
		b3 = ee
		goto q
	}
	eg = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eg {
		goto am
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eh
	if eh != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
am:
	if ef == 0 {
		goto bA
	}
	C = m.Env.PyObject_Repr(m, h)
	a = m.M
	if C != 0 {
		goto bB
	}
	E = h
	F = o
	G = 126
	H = p
	I = q
	goto c
an:
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
	goto g
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	eo = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[264])))
	a1 = Fn4192(m, gR, b+116, -2147483647)
	a = m.M
	if a1 != 0 {
		goto bC
	}
	D = 128
	goto a
bB:
	gJ = m.G5
	gK = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[270])))
	if C == gJ {
		goto bD
	}
	gL = m.G5
	if bR != gL {
		goto bE
	}
bD:
	gM = m.Env.PyNumber_Add(m, bR, C)
	a = m.M
	Z = gM
bF:
	if Z != 0 {
		goto bG
	}
	aa = C
	ab = h
	ac = o
	ad = 126
	ae = p
	af = q
	ag = 0
	goto h
bE:
	gN = m.Env.PyUnicode_Concat(m, bR, C)
	a = m.M
	Z = gN
	goto bF
bG:
	ei = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ei {
		goto ao
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ej
	if ej != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	gO = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Z
	a0 = Fn4192(m, gP, b+116, -2147483647)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ek {
		goto ap
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = el
	if el != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ap:
	if a0 == 0 {
		E = h
		F = o
		G = 126
		H = p
		I = q
		goto c
	}
	em = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < em {
		goto g
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = en
	if en == 0 {
		er = a0
		goto an
	}
	goto g
bC:
	ep = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ep {
		goto g
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eq
	if eq != 0 {
		goto g
	}
	er = a1
	goto an
bz:
	et = es + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = et
	cc = h
	cd = et
	br = b
	bs = o
	bt = h
	bu = p
	bv = q
	goto aw
bp:
	ez = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ez {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ez + 1
bH:
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eA
	gW = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	a2 = m.Env.PyObject_VectorcallMethod(m, gX, b+112, int32(-2147483647), eA)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eB {
		goto aq
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eC
	if eC != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aq:
	if a2 != 0 {
		goto bI
	}
	D = 121
	goto a
bq:
	gV = m.Env.PyObject_GetAttr(m, c, ex)
	a = m.M
	bS = gV
	goto br
bI:
	eD = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eD {
		goto ar
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = eE
	if eE != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
ar:
	eF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eF {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eF + 1
bJ:
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eG
	gY = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	a3 = m.Env.PyObject_VectorcallMethod(m, gZ, b+112, int32(-2147483647), eG)
	a = m.M
	eH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eH {
		goto as
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eI
	if eI != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
as:
	if a3 == 0 {
		D = 122
		goto a
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eJ {
		h = a3
		goto r
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eK
	if eK != 0 {
		h = a3
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	h = a3
	goto r
}
func Fn7199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	gt = *(*int64)(unsafe.Add(a, uint32(bt)+uint32(_consts[272])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(bt)+uint32(_consts[273])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aA + 43247
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aA + 21920
	eA = m.G12
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_Format(m, eB, aA+104287, b)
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
	Fn7064(m, ev+43197, 199, ev+1233)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aN + 43247
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aN + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aN + 21920
	gq = m.G12
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = m.Env.PyErr_Format(m, gr, aN+104287, b+32)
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
	aB = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[274])))
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[275])))
	if bF < 1 {
		goto D
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	if eK != 16 {
		goto D
	}
	bG = m.G1
	bH = bF + -1
	*(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[275]))) = bH
	ac = *(*int32)(unsafe.Add(a, uint32(bG+934980+bH<<2)+972))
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
	bP = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[276])))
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
	Fn7064(m, eg+43197, bp, eg+1233)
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
	eE = Fn7174(m, l3, bu, b+64, b+80, l2, az, eD+43247)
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
	ez = Fn7174(m, l3, bu, b+64, b+80, l2, az, ey+43247)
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
	Fn7064(m, d9+43197, d8, d9+1233)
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
	Fn7064(m, eb+43197, bo, eb+1233)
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
	fO = m.G21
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
	U = Fn7091(m, an, c2, c3)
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
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[277])))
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
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[276])))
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
	aE = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[278])))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[279])))
	if bT < 1 {
		goto O
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	if eS != 28 {
		goto O
	}
	bU = m.G1
	bV = bT + -1
	*(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[279]))) = bV
	A = *(*int32)(unsafe.Add(a, uint32(bU+934980+bV<<2)+1008))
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
	eW = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[280])))
	eX = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[281])))
	eY = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[282])))
	eZ = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[283])))
	e0 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[284])))
	g = Fn7181(m, eW, eV+3876, eX, r, eY, eZ, e0)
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
	e3 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[285])))
	e4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e5 = m.G22
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	if e4 == e3 {
		goto aV
	}
	ca = 46668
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
	e8 = Fn7082(m, g, e7, b+64, a4)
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
	Fn7064(m, cc+25398, cb, cc+1233)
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
	ca = 46696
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
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[286])))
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
	fb = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[287])))
	a6 = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[288])))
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
	cn = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[289])))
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
	cr = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[290])))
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
	fd = m.G16
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = m.Env.PyErr_GivenExceptionMatches(m, cl, fe)
	a = m.M
	if ff == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a4:
	cm = Fn7108(m, a6)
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
	fp = m.G21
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
	R = Fn7091(m, ag, cy, cz)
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
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[291])))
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
	cI = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[292])))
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
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[293])))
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
	fA = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[287])))
	bc = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[288])))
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
	cQ = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[289])))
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
	fC = m.G16
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_GivenExceptionMatches(m, cO, fD)
	a = m.M
	if fE == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	cP = Fn7108(m, bc)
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
	cU = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[294])))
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
	fW = m.G10
	fX = m.G9
	dd = base.B2i32(z == fX) | (base.B2i32(z == fW) | base.B2i32(z == fV))
	if dd != 1 {
		goto bl
	}
	fY = m.G9
	dg = base.B2i32(z == fY)
bm:
	if dg == 0 {
		goto bn
	}
	dh = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[295])))
	di = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741824 <= di {
		C = bg
		goto af
	}
	dl = bg
	dm = di
	dn = dh + 935492
bo:
	*(*int32)(unsafe.Add(a, uint32(dl))) = dm + 1
	fZ = *(*int32)(unsafe.Add(a, uint32(dn)))
	C = fZ
af:
	do = 213
	f0 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[295])))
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
	bh = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[286])))
	dk = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < dk {
		C = bh
		goto af
	}
	dl = bh
	dm = dk
	dn = dj + 935168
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
	f3 = m.G9
	dt = base.B2i32(z == f3)
br:
	if dt == 0 {
		goto bs
	}
	du = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[296])))
	dv = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741824 <= dv {
		D = bi
		goto ah
	}
	dy = bi
	dz = dv
	dA = du + 935212
bt:
	*(*int32)(unsafe.Add(a, uint32(dy))) = dz + 1
	f4 = *(*int32)(unsafe.Add(a, uint32(dA)))
	D = f4
ah:
	f5 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[297])))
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
	bj = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[298])))
	dx = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dx {
		D = bj
		goto ah
	}
	dy = bj
	dz = dx
	dA = dw + 935204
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
	f8 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[287])))
	bk = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[299])))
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
	dH = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[300])))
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
	ga = m.G16
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = m.Env.PyErr_GivenExceptionMatches(m, dF, gb)
	a = m.M
	if gc != 0 {
		goto bz
	}
	bo = 222
	goto u
ak:
	dG = Fn7108(m, bk)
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
	dM = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[301])))
	gi = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(gi)+64))
	if dN == 0 {
		goto bA
	}
	gj = m.G1
	gk = m.Env.Py_EnterRecursiveCall(m, gj+11065)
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
	gn = m.G19
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	m.Env.PyErr_SetString(m, gp, gm+43629)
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
func Fn8747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eK = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eK
	gs = *(*int64)(unsafe.Add(a, uint32(bU)+uint32(_consts[303])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aR + 20602
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aR + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aR + 21920
	eN = m.G12
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = m.Env.PyErr_Format(m, eO, aR+104287, b+16)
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
	Fn8478(m, eI+20501, 350, eI+2303)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bl + 20602
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bl + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bl + 21920
	gp = m.G12
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = m.Env.PyErr_Format(m, gq, bl+104287, b+48)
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
	eX = m.G11
	eY = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[304])))
	if b6 == eX {
		goto ar
	}
	eZ = m.G33
	if b6 != eZ {
		goto as
	}
ar:
	e0 = Fn8720(m, n, b7)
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
	Fn8478(m, el+20501, a8, el+2303)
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
	eR = Fn8676(m, l3, bV, b+88, bt, b+80, l2, aQ, eQ+20602, bt)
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
	eM = Fn8676(m, l3, bV, b+88, bq, b+80, l2, aQ, eL+20602, bq)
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
	al = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[305])))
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
	gf = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[306])))
	bP = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[307])))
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
	dZ = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[308])))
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
	e5 = m.G29
	if bx == e5 {
		goto j
	}
	e6 = m.G28
	if bx != e6 {
		goto aR
	}
	if j != al {
		goto j
	}
	am = 1
	goto k
aR:
	e7 = m.G27
	if bx != e7 {
		goto j
	}
	if j != al {
		goto aO
	}
	am = 1
	goto k
aP:
	e8 = m.G9
	if q == e8 {
		goto O
	}
	e9 = m.G10
	if q == e9 {
		goto O
	}
	fa = m.G5
	if q != fa {
		goto aS
	}
O:
	fb = m.G9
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
	fe = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[306])))
	bz = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[309])))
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
	fk = m.G21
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
	e = Fn8476(m, ao, cp, cq, cr)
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
	cy = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[310])))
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
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[311])))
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
	fr = m.G9
	if c == fr {
		goto S
	}
	fs = m.G10
	if c == fs {
		goto S
	}
	ft = m.G5
	if c != ft {
		goto a5
	}
S:
	fu = m.G9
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
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[312])))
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
	fg = m.G16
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
	bA = Fn8485(m, bz)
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
		*(*int32)(unsafe.Add(a, uint32(b))) = cM + 16426
		fy = m.G4
		fz = *(*int32)(unsafe.Add(a, uint32(fy)))
		fA = m.Env.PyErr_Format(m, fz, cM+104538, b)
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
	fC = m.G11
	fD = m.G1
	if cN == fC {
		goto be
	}
	cO = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[313])))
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
	fI = Fn8723(m, r, cX, b+100, b+108, b+104, cY)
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
	c5 = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[314])))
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
	fF = m.G31
	if cU == fF {
		goto ab
	}
	fG = m.G32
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
		fP = Fn8486(m, o, u)
		a = m.M
		l = fP
		goto aa
	}
bq:
	fQ = Fn8487(m, o, u)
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
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[315])))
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
	fU = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[317])))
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
	fW = m.G11
	h = Fn8476(m, fW, b+92, -2147483647, aW)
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
	dO = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[318])))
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
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[319])))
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
	dE = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[320])))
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
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[320])))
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
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[316])))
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
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[307])))
	v = Fn8475(m, ga)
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
	gh = m.G16
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = m.Env.PyErr_GivenExceptionMatches(m, dX, gi)
	a = m.M
	if gj == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bH:
	dY = Fn8485(m, bP)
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
func Fn8969(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn8842(m, l0)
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
	Fn8954(m)
	a = m.M
	Fn8828(m, eg+47668, z, eg+1834)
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
	eW = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[321])))
	aX = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[322])))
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
	cd = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[323])))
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
	bI = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[322])))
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
	em = m.G12
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	m.Env.PyErr_SetString(m, en, el+57674)
	a = m.M
	A = bk
	B = aJ
	goto b
aF:
	eo = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[324])))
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
	ex = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[321])))
	aO = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[325])))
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
	bx = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[326])))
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
	eG = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[321])))
	aQ = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[327])))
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
	ez = m.G16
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
	aP = Fn8831(m, aO)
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
	eI = m.G16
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
	aR = Fn8831(m, aQ)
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
	bM = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[324])))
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
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[328])))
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
	bX = Fn8953(m, l0, R, b+44)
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
	eY = m.G16
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = m.Env.PyErr_GivenExceptionMatches(m, cc, eZ)
	a = m.M
	if e0 == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	aY = Fn8831(m, aX)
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
	ch = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[329])))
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
	fa = m.G21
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
	fb = Fn8834(m, ah, cp, cq)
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
	fc = m.G9
	if v == fc {
		goto Y
	}
	fd = m.G10
	if v == fd {
		goto Y
	}
	fe = m.G5
	if v != fe {
		goto a9
	}
Y:
	ff = m.G9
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
	fg = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[321])))
	a2 = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[322])))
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
	cG = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[330])))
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
	cK = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[329])))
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
	fu = m.G21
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
	s = Fn8834(m, aj, cQ, cR)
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
	fv = m.G9
	if s == fv {
		goto ae
	}
	fw = m.G10
	if s == fw {
		goto ae
	}
	fx = m.G5
	if s != fx {
		goto bk
	}
ae:
	fy = m.G9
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
	c6 = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[324])))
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
	fi = m.G16
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = m.Env.PyErr_GivenExceptionMatches(m, cF, fj)
	a = m.M
	if fk == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
br:
	a3 = Fn8831(m, a2)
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
	fD = m.G27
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
	fQ = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fR
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	fS = *(*int32)(unsafe.Add(a, uint32(t)+8))
	de = *(*int32)(unsafe.Add(a, uint32(t)+16))
	W = Fn8945(m, b+20, 3, fS+39, de<<25>>31+int32(uint32(de)>>2)&7)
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
	fE = m.G28
	if a9 != fE {
		goto bx
	}
	fF = m.G28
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
	fI = m.G29
	if a9 == fI {
		fJ = m.G29
		fK = *(*int32)(unsafe.Add(a, uint32(fJ)+44))
		fL = m.T0[fK].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		at = fL
		goto aj
	}
	fM = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[333])))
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
	X = Fn8834(m, fU, b+16, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X
	Fn8808(m, av)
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
	Fn8864(m, X, bb, bb)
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
	fY = Fn8961(m, Q, C)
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
	Fn8828(m, bg+47634, 205, bg+1834)
	a = m.M
	Fn8956(m, l1, b+40, b+32, b+36)
	a = m.M
	dF = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[324])))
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
	f4 = m.G18
	bf = base.B2i32(C == f4)
	goto an
bA:
	f8 = m.Env.PyObject_GetAttr(m, bh, dF)
	a = m.M
	f = f8
	goto bB
bC:
	bi = *(*int32)(unsafe.Add(a, uint32(f)+4))
	f9 = m.G27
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
	gm = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gn
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	gp = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(u)+16))
	ak = Fn8945(m, b+20, 3, gp+40, dL<<25>>31+int32(uint32(dL)>>2)&7)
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
	ga = m.G28
	if bi != ga {
		goto bL
	}
	gb = m.G28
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
	ge = m.G29
	if bi == ge {
		gf = m.G29
		gg = *(*int32)(unsafe.Add(a, uint32(gf)+44))
		gh = m.T0[gg].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		aC = gh
		goto ap
	}
	gi = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[333])))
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
	al = Fn8834(m, gr, b+16, -2147483647)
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
	Fn8864(m, al, am, am)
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
func Fn9594(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a4, d3, c, a5, d4, aB, d5, T, a6, a7, d6, d7, d8, a8, r, d9 int32
	var a9, ea, ba, eb, ec, l, bb, bc, bd, be, bf, ed, ee, b, bg, aC int32
	var bh, bi, bj, aD, bk, bl, ef, eg, eh, ei, bm, bn, ej, aE, bo, bp int32
	var ek, bq, el, aF, em, U, br, bs, en, eo, ep, bt, eq, aG, er, V int32
	var bu, bv, es, et, eu, bw, n, ev, ew, ex, ey, bx, by, bz, bA, bB int32
	var ez, bC, eA, aH, eB, W, bD, bE, eC, eD, eE, bF, eF, aI, eG, X int32
	var bG, bH, eH, eI, eJ, bI, I, P, eK, eL, bJ, bK, bL, bM, eM, aJ int32
	var eN, Y, bN, bO, eO, eP, eQ, bP, eR, aK, bQ, eS, eT, f, aL, eU int32
	var bR, bS, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, ao, e6, aM int32
	var ap, bT, i, bU, e7, aN, e8, Z, bV, bW, e9, fa, fb, bX, s, fc int32
	var bY, fd, bZ, fe, ff, g, b0, b1, b2, aO, fg, b3, b4, fh, fi, fj int32
	var fk, fl, fm, fn, fo, fp, fq, fr, aq, fs, ar, aP, b5, p, ft, fu int32
	var b6, fv, fw, aQ, b7, b8, b9, ca, as, cb, cc, cd, ce, aa, cf, fx int32
	var aR, fy, ab, cg, ch, fz, fA, fB, ci, t, fC, cj, fD, ck, fE, fF int32
	var J, cl, cm, fG, fH, cn, co, cp, cq, fI, aS, fJ, ac, cr, cs, fK int32
	var fL, fM, ct, u, fN, cu, fO, cv, fP, fQ, v, cw, cx, fR, cy, fS int32
	var cz, fT, fU, h, cA, cB, cC, aT, fV, cD, cE, fW, fX, fY, fZ, f0 int32
	var f1, f2, f3, f4, f5, f6, at, f7, au, aU, cF, D, f8, f9, Q, cG int32
	var cH, cI, cJ, cK, aV, cL, cM, cN, ga, aW, gb, ad, cO, cP, gc, gd int32
	var ge, cQ, w, gf, cR, gg, cS, gh, gi, j, cT, cU, cV, cW, cX, gj int32
	var aX, gk, ae, cY, cZ, gl, gm, gn, c0, x, gp, gq, aY, aZ, c1, c2 int32
	var c3, c4, af, c5, c6, R, gr, gs, ag, c7, c8, c9, da, gt, db, gu int32
	var gv, dc, dd, de, df, dg, dh, di, a0, dj, y, gw, dk, gx, dl, gy int32
	var gz, k, dm, dn, do, dp, gA, a1, gB, ah, dq, dr, gC, gD, gE, ds int32
	var S, dt, gF, gG, du, dv, dw, dx, dy, dz, dA, z, gH, dB, gI, dC int32
	var gJ, gK, o, dD, dE, dF, dG, dH, gL, gM, dI, dJ, a2, dK, dL, dM int32
	var dN, dO, dP, A, q, B, C, dQ, dR, a3, E, F, G, H, dS, dT int32
	var ai, aj, ak, av, aw, ax, ay, dU, dV, al, am, an, K, L, N, dW int32
	var dX, d, e, dY, O, az, aA, dZ, d0, d1, d2 int32
	a4 = 0
	d3 = m.G0
	c = d3 - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a4
	a5 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[336])))
	aB = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[337])))
	d5 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, d4, aB, d5)
	a = m.M
	if T == a4 {
		goto ax
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a6 {
		r = T
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = a6 + 1
	r = T
u:
	d9 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[338])))
	ea = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(ea)+72))
	if ba == 0 {
		goto ay
	}
	eb = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, r, a9)
	a = m.M
	l = eb
az:
	if l != 0 {
		goto aA
	}
	bb = 0
	av = bb
	aw = r
	ax = 319
	ay = bb
aB:
	dU = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dU {
		al = av
		am = ax
		an = ay
		goto f
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dV
	if dV != 0 {
		al = av
		am = ax
		an = ay
		goto f
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	al = av
	am = ax
	an = ay
f:
	if an == 0 {
		d = al
		e = am
		goto a
	}
	K = al
	L = am
	N = an
d:
	dW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dW {
		d = K
		e = L
		goto a
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dX
	if dX != 0 {
		d = K
		e = L
		goto a
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	d = K
	e = L
a:
	dY = m.G1
	Fn9503(m, dY+58377, e, dY+2801)
	a = m.M
	O = d
	az = 0
g:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aA == 0 {
		goto h
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dZ {
		goto h
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = d0
	if d0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
h:
	if O == 0 {
		goto i
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < d1 {
		goto i
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = d2
	if d2 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	m.G0 = c + 32
	return az
v:
	d = 0
	e = 319
	goto a
ax:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto aC
	}
	d6 = m.G16
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_GivenExceptionMatches(m, a7, d7)
	a = m.M
	if d8 == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aC:
	a8 = Fn9505(m, aB)
	a = m.M
	if a8 == 0 {
		goto v
	}
	r = a8
	goto u
ay:
	ec = m.Env.PyObject_GetAttr(m, r, a9)
	a = m.M
	l = ec
	goto az
aA:
	bc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bc {
		goto w
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bd
	if bd != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < be {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = be + 1
aD:
	bf = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	b = m.Env.PyObject_VectorcallMethod(m, ee, c, int32(-2147483646), int32(0))
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bg {
		goto j
	}
	aC = bg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC != 0 {
		bi = aC
		goto aE
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bh {
		goto j
	}
	bi = bh
aE:
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bj
	if bj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	if b == 0 {
		d = 0
		e = 319
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aD {
		bl = aD
		goto aF
	}
	bk = aD + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = bk
	bl = bk
aF:
	ef = m.G9
	if b == ef {
		goto x
	}
	eg = m.G10
	if b == eg {
		goto x
	}
	eh = m.G5
	if b != eh {
		goto aG
	}
x:
	ei = m.G9
	aE = bl
	bo = base.B2i32(b != ei)
aH:
	if 1073741823 < aE {
		goto y
	}
	bp = aE + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bp
	if bp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
y:
	ek = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[336])))
	if bo != 0 {
		goto aI
	}
	el = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[337])))
	em = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, bq, aF, em)
	a = m.M
	if U == 0 {
		goto aJ
	}
	br = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < br {
		z = U
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = br + 1
	z = U
z:
	gH = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[341])))
	gI = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(gI)+72))
	if dC == 0 {
		goto aK
	}
	gJ = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, z, dB)
	a = m.M
	o = gJ
aL:
	if o != 0 {
		goto aM
	}
	dD = 0
	E = dD
	F = 320
	G = dD
	H = z
c:
	dS = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dS {
		ai = E
		aj = F
		ak = G
		goto k
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dT
	if dT != 0 {
		ai = E
		aj = F
		ak = G
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	ai = E
	aj = F
	ak = G
k:
	if ai == 0 {
		al = b
		am = aj
		an = ak
		goto f
	}
	av = b
	aw = ai
	ax = aj
	ay = ak
	goto aB
b:
	dQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dQ {
		goto A
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dR
	if dR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	a3 = 0
	if C == a3 {
		ai = A
		aj = B
		ak = a3
		goto k
	}
	E = A
	F = B
	G = a3
	H = C
	goto c
B:
	A = 0
	q = dN
	B = dO
	C = dP
	goto b
aG:
	bm = 0
	bn = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	if !(bm <= bn) {
		dN = b
		dO = 319
		dP = bm
		goto B
	}
	ej = *(*int32)(unsafe.Add(a, uint32(b)))
	aE = ej
	bo = base.B2i32(bn == 0)
	goto aH
aI:
	eq = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[342])))
	er = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, bq, aG, er)
	a = m.M
	if V == 0 {
		goto aN
	}
	bu = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bu {
		n = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bu + 1
	n = V
C:
	ev = m.G9
	if n == ev {
		goto D
	}
	ew = m.G10
	if n == ew {
		goto D
	}
	ex = m.G5
	if n != ex {
		goto aO
	}
D:
	ey = m.G9
	bz = base.B2i32(n == ey)
aP:
	bA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bA {
		goto E
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bB
	if bB != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	ez = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[336])))
	if bz == 0 {
		goto aQ
	}
	eA = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[337])))
	eB = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, bC, aH, eB)
	a = m.M
	if W == 0 {
		goto aR
	}
	bD = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bD {
		y = W
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bD + 1
	y = W
F:
	gw = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[341])))
	gx = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(gx)+72))
	if dl == 0 {
		goto aS
	}
	gy = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, y, dk)
	a = m.M
	k = gy
aT:
	if k != 0 {
		goto aU
	}
	K = b
	L = 323
	N = y
	goto d
aJ:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto G
	}
	en = m.G16
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = m.Env.PyErr_GivenExceptionMatches(m, bs, eo)
	a = m.M
	if ep != 0 {
		goto aV
	}
	d = b
	e = 320
	goto a
G:
	bt = Fn9505(m, aF)
	a = m.M
	if bt != 0 {
		z = bt
		goto z
	}
	d = b
	e = 320
	goto a
aV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
aN:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto H
	}
	es = m.G16
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = m.Env.PyErr_GivenExceptionMatches(m, bv, et)
	a = m.M
	if eu != 0 {
		goto aW
	}
	d = b
	e = 322
	goto a
H:
	bw = Fn9505(m, aG)
	a = m.M
	if bw != 0 {
		n = bw
		goto C
	}
	d = b
	e = 322
	goto a
aW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
aO:
	bx = 0
	by = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if bx <= by {
		bz = by
		goto aP
	}
	dN = n
	dO = 322
	dP = bx
	goto B
aQ:
	eF = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[343])))
	eG = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, bC, aI, eG)
	a = m.M
	if X == 0 {
		goto aX
	}
	bG = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bG {
		I = X
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bG + 1
	I = X
I:
	P = 0
	eK = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[344])))
	bJ = m.Env.PyObject_HasAttrWithError(m, I, eL)
	a = m.M
	if bJ != -1 {
		goto aY
	}
	A = P
	q = I
	B = 325
	C = 0
	goto b
aR:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto J
	}
	eC = m.G16
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_GivenExceptionMatches(m, bE, eD)
	a = m.M
	if eE != 0 {
		goto aZ
	}
	d = b
	e = 323
	goto a
J:
	bF = Fn9505(m, aH)
	a = m.M
	if bF != 0 {
		y = bF
		goto F
	}
	d = b
	e = 323
	goto a
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
aX:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto K
	}
	eH = m.G16
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_GivenExceptionMatches(m, bH, eI)
	a = m.M
	if eJ != 0 {
		goto a0
	}
	d = b
	e = 325
	goto a
K:
	bI = Fn9505(m, aI)
	a = m.M
	if bI != 0 {
		I = bI
		goto I
	}
	d = b
	e = 325
	goto a
a0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
aY:
	bK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bK {
		goto L
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bL
	if bL != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
L:
	if bJ == 0 {
		goto a1
	}
	bM = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[336])))
	aJ = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[345])))
	eN = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, eM, aJ, eN)
	a = m.M
	if Y == 0 {
		goto a2
	}
	bN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bN {
		f = Y
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bN + 1
	f = Y
M:
	aL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eU = m.G27
	if aL != eU {
		goto a3
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)))
	if bR <= 1073741823 {
		goto a4
	}
	i = f
l:
	bU = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[336])))
	aN = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[343])))
	e8 = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, e7, aN, e8)
	a = m.M
	if Z == 0 {
		goto a5
	}
	bV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bV {
		s = Z
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bV + 1
	s = Z
N:
	fc = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[344])))
	fd = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(fd)+72))
	if bZ == 0 {
		goto a6
	}
	fe = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, s, bY)
	a = m.M
	g = fe
a7:
	b0 = 326
	if g == 0 {
		A = P
		q = s
		B = b0
		C = i
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b1 {
		goto O
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b2
	if b2 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
O:
	aO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fg = m.G27
	if aO != fg {
		goto a8
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if b3 <= 1073741823 {
		goto a9
	}
	p = g
m:
	ft = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fu
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	b6 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p
	fv = *(*int32)(unsafe.Add(a, uint32(i)+8))
	fw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aQ = 7
	b7 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	b8 = 25
	b9 = 31
	ca = 2
	as = Fn9497(m, c+16, 3, fv+fw+aQ, b7<<(uint(b8)%32)>>(uint(b9)%32)+int32(uint32(b7)>>(uint(ca)%32))&aQ|(b6<<(uint(b8)%32)>>(uint(b9)%32)+int32(uint32(b6)>>(uint(ca)%32))&aQ))
	a = m.M
	if as == 0 {
		A = P
		q = p
		B = b0
		C = i
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cb {
		goto P
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cc
	if cc != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	cd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cd {
		aa = as
		goto e
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ce
	if ce != 0 {
		aa = as
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	aa = as
e:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aa
	cf = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[336])))
	aR = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[343])))
	fy = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, fx, aR, fy)
	a = m.M
	if ab == 0 {
		goto ba
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cg {
		t = ab
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cg + 1
	t = ab
Q:
	fC = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[347])))
	fD = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(fD)+72))
	if ck == 0 {
		goto bb
	}
	fE = m.T0[ck].(func(*base.Module, int32, int32) int32)(m, t, cj)
	a = m.M
	J = fE
bc:
	if J != 0 {
		goto bd
	}
	K = b
	L = 330
	N = t
	goto d
R:
	dj = 0
	E = dj
	F = 326
	G = dj
	H = i
	goto c
a1:
	eR = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[348])))
	bQ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bQ {
		aa = aK
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bQ + 1
	eS = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[348])))
	aa = eT
	goto e
a2:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto S
	}
	eO = m.G16
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_GivenExceptionMatches(m, bO, eP)
	a = m.M
	if eQ != 0 {
		goto be
	}
	d = b
	e = 326
	goto a
S:
	bP = Fn9505(m, aJ)
	a = m.M
	if bP != 0 {
		f = bP
		goto M
	}
	d = b
	e = 326
	goto a
be:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
T:
	if 1073741823 < aM {
		i = ap
		goto l
	}
	bT = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bT
	if bT != 0 {
		i = ap
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = ap
	goto l
a3:
	eV = m.G28
	if aL != eV {
		goto bf
	}
	eW = m.G28
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+44))
	eY = m.T0[eX].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	ao = eY
U:
	if ao != 0 {
		goto bg
	}
	A = P
	q = f
	B = 326
	C = 0
	goto b
a4:
	bS = bR + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bS
	aM = bS
	ap = f
	goto T
bf:
	eZ = m.G29
	if aL == eZ {
		e0 = m.G29
		e1 = *(*int32)(unsafe.Add(a, uint32(e0)+44))
		e2 = m.T0[e1].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		ao = e2
		goto U
	}
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[349])))
	e5 = m.Env.PyObject_Format(m, f, e4)
	a = m.M
	ao = e5
	goto U
bg:
	e6 = *(*int32)(unsafe.Add(a, uint32(f)))
	aM = e6
	ap = ao
	goto T
a5:
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW == 0 {
		goto bh
	}
	e9 = m.G16
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = m.Env.PyErr_GivenExceptionMatches(m, bW, fa)
	a = m.M
	if fb == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bh:
	bX = Fn9505(m, aN)
	a = m.M
	if bX == 0 {
		goto R
	}
	s = bX
	goto N
a6:
	ff = m.Env.PyObject_GetAttr(m, s, bY)
	a = m.M
	g = ff
	goto a7
V:
	if 1073741823 < aP {
		p = ar
		goto m
	}
	b5 = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b5
	if b5 != 0 {
		p = ar
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	p = ar
	goto m
a8:
	fh = m.G28
	if aO != fh {
		goto bi
	}
	fi = m.G28
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+44))
	fk = m.T0[fj].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	aq = fk
W:
	if aq != 0 {
		goto bj
	}
	E = 0
	F = 326
	G = g
	H = i
	goto c
a9:
	b4 = b3 + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = b4
	ar = g
	aP = b4
	goto V
bi:
	fl = m.G29
	if aO == fl {
		fm = m.G29
		fn = *(*int32)(unsafe.Add(a, uint32(fm)+44))
		fo = m.T0[fn].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		aq = fo
		goto W
	}
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[349])))
	fr = m.Env.PyObject_Format(m, g, fq)
	a = m.M
	aq = fr
	goto W
bj:
	fs = *(*int32)(unsafe.Add(a, uint32(g)))
	ar = aq
	aP = fs
	goto V
ba:
	ch = m.Env.PyErr_Occurred(m)
	a = m.M
	if ch == 0 {
		goto X
	}
	fz = m.G16
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = m.Env.PyErr_GivenExceptionMatches(m, ch, fA)
	a = m.M
	if fB != 0 {
		goto bk
	}
	d = b
	e = 330
	goto a
X:
	ci = Fn9505(m, aR)
	a = m.M
	if ci != 0 {
		t = ci
		goto Q
	}
	d = b
	e = 330
	goto a
bk:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
bb:
	fF = m.Env.PyObject_GetAttr(m, t, cj)
	a = m.M
	J = fF
	goto bc
bd:
	cl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cl {
		goto Y
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cm
	if cm != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Y:
	fG = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[350])))
	cn = m.Env.PyObject_HasAttrWithError(m, J, fH)
	a = m.M
	if cn == -1 {
		A = P
		q = J
		B = 330
		C = 0
		goto b
	}
	co = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < co {
		goto Z
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cp
	if cp != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Z:
	if cn == 0 {
		goto n
	}
	cq = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[336])))
	aS = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[343])))
	fJ = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, fI, aS, fJ)
	a = m.M
	if ac == 0 {
		goto bl
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cr {
		u = ac
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cr + 1
	u = ac
aa:
	fN = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[347])))
	fO = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(fO)+72))
	if cv == 0 {
		goto bm
	}
	fP = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, u, cu)
	a = m.M
	v = fP
bn:
	if v == 0 {
		a0 = u
		goto o
	}
	cw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cw {
		goto ab
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cx
	if cx != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ab:
	fR = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[350])))
	fS = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(fS)+72))
	if cz == 0 {
		goto bo
	}
	fT = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, v, cy)
	a = m.M
	h = fT
bp:
	cA = 331
	if h == 0 {
		K = b
		L = cA
		N = v
		goto d
	}
	cB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cB {
		goto ac
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cC
	if cC != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ac:
	aT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fV = m.G27
	if aT != fV {
		goto bq
	}
	cD = *(*int32)(unsafe.Add(a, uint32(h)))
	if cD <= 1073741823 {
		goto br
	}
	D = h
p:
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[351])))
	Q = m.Env.PyUnicode_Concat(m, f9, D)
	a = m.M
	if Q == 0 {
		K = b
		L = cA
		N = D
		goto d
	}
	cG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cG {
		goto ad
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cH
	if cH != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ad:
	cI = Fn9498(m, c+28, Q)
	a = m.M
	if cI == 0 {
		a0 = Q
		goto o
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cJ {
		goto ae
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cK
	if cK != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ae:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cI
	cL = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cL {
		goto n
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = cM
	if cM != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
n:
	cN = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[336])))
	aW = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[337])))
	gb = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, ga, aW, gb)
	a = m.M
	if ad == 0 {
		goto bs
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cO {
		w = ad
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cO + 1
	w = ad
af:
	gf = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[341])))
	gg = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(gg)+72))
	if cS == 0 {
		goto bt
	}
	gh = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, w, cR)
	a = m.M
	j = gh
bu:
	if j != 0 {
		goto bv
	}
	cT = 0
	E = cT
	F = 333
	G = cT
	H = w
	goto c
o:
	A = P
	q = a0
	B = 331
	C = 0
	goto b
bl:
	cs = m.Env.PyErr_Occurred(m)
	a = m.M
	if cs == 0 {
		goto ag
	}
	fK = m.G16
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_GivenExceptionMatches(m, cs, fL)
	a = m.M
	if fM != 0 {
		goto bw
	}
	d = b
	e = 331
	goto a
ag:
	ct = Fn9505(m, aS)
	a = m.M
	if ct != 0 {
		u = ct
		goto aa
	}
	d = b
	e = 331
	goto a
bw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
bm:
	fQ = m.Env.PyObject_GetAttr(m, u, cu)
	a = m.M
	v = fQ
	goto bn
bo:
	fU = m.Env.PyObject_GetAttr(m, v, cy)
	a = m.M
	h = fU
	goto bp
ah:
	if 1073741823 < aU {
		D = au
		goto p
	}
	cF = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cF
	if cF != 0 {
		D = au
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	D = au
	goto p
bq:
	fW = m.G28
	if aT != fW {
		goto bx
	}
	fX = m.G28
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+44))
	fZ = m.T0[fY].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	at = fZ
ai:
	if at == 0 {
		a0 = h
		goto o
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(h)))
	au = at
	aU = f7
	goto ah
br:
	cE = cD + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = cE
	au = h
	aU = cE
	goto ah
bx:
	f0 = m.G29
	if aT == f0 {
		f1 = m.G29
		f2 = *(*int32)(unsafe.Add(a, uint32(f1)+44))
		f3 = m.T0[f2].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		at = f3
		goto ai
	}
	f4 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[349])))
	f6 = m.Env.PyObject_Format(m, h, f5)
	a = m.M
	at = f6
	goto ai
q:
	A = j
	q = j
	B = 333
	C = 0
	goto b
r:
	d = b
	e = 333
	goto a
bs:
	cP = m.Env.PyErr_Occurred(m)
	a = m.M
	if cP == 0 {
		goto by
	}
	gc = m.G16
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = m.Env.PyErr_GivenExceptionMatches(m, cP, gd)
	a = m.M
	if ge == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
by:
	cQ = Fn9505(m, aW)
	a = m.M
	if cQ == 0 {
		goto r
	}
	w = cQ
	goto af
bt:
	gi = m.Env.PyObject_GetAttr(m, w, cR)
	a = m.M
	j = gi
	goto bu
bv:
	cU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cU {
		goto aj
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cV
	if cV != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aj:
	cW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cW {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cW + 1
bz:
	cX = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[336])))
	aX = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[352])))
	gk = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, gj, aX, gk)
	a = m.M
	if ae == 0 {
		goto bA
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cY {
		x = ae
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cY + 1
	x = ae
ak:
	gp = *(*int32)(unsafe.Add(a, uint32(x)+4))
	gq = m.G21
	if gp == gq {
		goto bB
	}
	af = x
	c5 = -2147483647
	c6 = c + 4
	R = 0
bC:
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = gs
	ag = Fn9495(m, af, c6, c5)
	a = m.M
	if R == 0 {
		goto s
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c7 {
		goto s
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = c8
	if c8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
s:
	c9 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < c9 {
		goto al
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = da
	if da != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
al:
	if ag == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ag
	gt = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = gt
	db = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	dc = m.Env.PyObject_VectorcallMethod(m, gv, c, int32(-2147483644), int32(0))
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dd {
		goto am
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = de
	if de != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
am:
	df = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < df {
		goto an
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dg
	if dg != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
an:
	dh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dh {
		goto ao
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = di
	if di != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ao:
	if dc != 0 {
		O = b
		az = dc
		goto g
	}
	goto r
bA:
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ == 0 {
		goto bD
	}
	gl = m.G16
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = m.Env.PyErr_GivenExceptionMatches(m, cZ, gm)
	a = m.M
	if gn == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bD:
	c0 = Fn9505(m, aX)
	a = m.M
	if c0 == 0 {
		goto q
	}
	x = c0
	goto ak
bB:
	aY = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(x)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < c1 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = c1 + 1
bE:
	c2 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < c2 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = c2 + 1
bF:
	c3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c3 {
		goto ap
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c4
	if c4 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ap:
	af = aY
	c5 = 2
	c6 = c
	R = aZ
	goto bC
aS:
	gz = m.Env.PyObject_GetAttr(m, y, dk)
	a = m.M
	k = gz
	goto aT
aU:
	dm = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dm {
		goto aq
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dn
	if dn != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aq:
	do = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < do {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = do + 1
bG:
	dp = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[336])))
	a1 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[356])))
	gB = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, gA, a1, gB)
	a = m.M
	if ah == 0 {
		goto bH
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dq {
		S = ah
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = dq + 1
	S = ah
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = S
	dt = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	du = m.Env.PyObject_VectorcallMethod(m, gG, c, int32(-2147483645), int32(0))
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dv {
		goto as
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dw
	if dw != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
as:
	dx = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dx {
		goto at
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dy
	if dy != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
at:
	dz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dz {
		goto au
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dA
	if dA != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
au:
	if du != 0 {
		O = b
		az = du
		goto g
	}
	d = b
	e = 323
	goto a
av:
	E = k
	F = 323
	G = 0
	H = k
	goto c
bH:
	dr = m.Env.PyErr_Occurred(m)
	a = m.M
	if dr == 0 {
		goto bI
	}
	gC = m.G16
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_GivenExceptionMatches(m, dr, gD)
	a = m.M
	if gE == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	ds = Fn9505(m, a1)
	a = m.M
	if ds == 0 {
		goto av
	}
	S = ds
	goto ar
aK:
	gK = m.Env.PyObject_GetAttr(m, z, dB)
	a = m.M
	o = gK
	goto aL
aM:
	dE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dE {
		goto aw
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dF
	if dF != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aw:
	dG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dG {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = dG + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	dH = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	dI = m.Env.PyObject_VectorcallMethod(m, gM, c, int32(-2147483645), int32(0))
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dJ {
		goto t
	}
	a2 = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a2
	if a2 != 0 {
		dL = a2
		goto bK
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dK {
		goto t
	}
	dL = dK
bK:
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dM
	if dM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	if dI != 0 {
		O = b
		az = dI
		goto g
	}
	d = b
	e = 320
	goto a
}
func Fn11242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eX = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = eX
	ha = *(*int64)(unsafe.Add(a, uint32(bP)+uint32(_consts[358])))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + 96474
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Z + 21920
	e8 = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto aC
	}
	b1 = Z + 5130
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b1
	if l2 < 0 {
		goto aE
	}
	b2 = 2
aF:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b2
	e9 = m.G12
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = m.Env.PyErr_Format(m, fa, Z+104287, c)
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
	Fn11017(m, b7+96469, 796, b7+2551)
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
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[359])))
	y = Fn11003(m, fd, aY, aY)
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
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[360])))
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
	Fn11017(m, er+96469, o, er+2551)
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
	eZ = Fn11118(m, l3, l1+l2<<2, c+24, c+40, l2, a5, eY+96474)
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
	b1 = Z + 5883
	goto aD
aE:
	b2 = 0
	goto aF
u:
	fq = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[362])))
	x = Fn11238(m, E, fr)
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
	Fn11017(m, cl+96469, 806, cl+2551)
	a = m.M
	D = aY
	N = v
	O = w
	goto f
aK:
	fg = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fh = m.G28
	fi = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[361])))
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
	fk = m.G28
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
	fs = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[363])))
	bd = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[364])))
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
	fW = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[363])))
	fX = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[364])))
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
	fB = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[363])))
	bg = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[364])))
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
	cy = Fn11133(m, x, F)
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
	fv = m.G16
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_GivenExceptionMatches(m, cr, fw)
	a = m.M
	if fx == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bc:
	be = Fn11023(m, bd)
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
	fD = m.G16
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = m.Env.PyErr_GivenExceptionMatches(m, cv, fE)
	a = m.M
	if fF == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bd:
	cw = Fn11023(m, bg)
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
	fG = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[363])))
	bh = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[364])))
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
	fL = m.G28
	fM = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[373])))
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
	fI = m.G16
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = m.Env.PyErr_GivenExceptionMatches(m, cD, fJ)
	a = m.M
	if fK == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bh:
	cE = Fn11023(m, bh)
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
	fS = m.G29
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
	fO = m.G28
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
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[374])))
	bk = 0
	f2 = m.G5
	z = Fn11003(m, f1, bk, bk)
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
	ga = m.G28
	gb = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[365])))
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
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[366])))
	f = Fn11204(m, G, gk, c4)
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
	f3 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[376])))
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
	gd = m.G28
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
	gm = m.G28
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
	gt = m.G28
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
	gz = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[363])))
	bq = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[377])))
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
	gH = m.G21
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
	dr = Fn11007(m, ah, do, dp)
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
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[369])))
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
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[367])))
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
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[368])))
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
	gB = m.G16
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
	dj = Fn11023(m, bq)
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
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[370])))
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
	I = Fn11132(m, H, U, 1)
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
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[371])))
	V = Fn11131(m, h, gR, 48)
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
	J = Fn11132(m, I, V, 1)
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
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[366])))
	W = Fn11204(m, t, gT, 0)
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
	K = Fn11132(m, J, W, 1)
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
	gU = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[363])))
	bt = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[372])))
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
	aj = Fn11132(m, K, L, 1)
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
	gW = m.G16
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = m.Env.PyErr_GivenExceptionMatches(m, dM, gX)
	a = m.M
	if gY == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bS:
	dN = Fn11023(m, bt)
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
	gZ = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[363])))
	bu = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[378])))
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
	dW = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[379])))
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
	g1 = m.G16
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = m.Env.PyErr_GivenExceptionMatches(m, dU, g2)
	a = m.M
	if g3 == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bX:
	dV = Fn11023(m, bu)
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
	g9 = m.G21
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
	d6 = Fn11007(m, al, d4, d5)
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
