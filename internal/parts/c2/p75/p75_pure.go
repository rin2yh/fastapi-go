//go:build !arm64 && !amd64

package p75

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p74"
	"unsafe"
)

func Fn850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dX, b, av, dY, aw, ax, a1, ay, a2, az, a3, aA, a4, aB, dZ, d0 int32
	var a5, d1, a6, d2, a7, aC, a8, d3, a9, d4, ba, aD, bb, d5, bc, d6 int32
	var bd, aE, d7, S, d8, d9, ea, T, be, bf, z, U, bg, bh, V, bi int32
	var bj, bk, W, bl, aF, aG, aH, aI, bm, eb, bn, ec, bo, aJ, ed, bp int32
	var ee, bq, aK, ef, br, eg, bs, l, X, Y, eh, bt, bu, bv, ei, aL int32
	var ej, K, bw, A, ek, bx, by, bz, el, em, en, Z, bA, bB, aa, bC int32
	var bD, ab, bE, bF, bG, bH, eo, ep, eq, bI, aM, n, er, es, ac, ad int32
	var bJ, bK, bL, bM, L, B, bN, bO, bP, d, bQ, bR, bS, bT, bU, aN int32
	var bV, bW, aO, bX, et, aP, eu, N, bY, bZ, ev, ew, ex, b0, aQ, o int32
	var ey, ez, ae, af, b1, b2, b3, b4, C, O, b5, b6, b7, eA, s, b8 int32
	var b9, ca, cb, cc, cd, ce, cf, cg, eB, t, ch, ci, u, eC, cj, ck int32
	var eD, eE, cl, e, eF, cm, cn, v, co, cp, cq, ag, eG, cr, w, eH int32
	var ah, aR, cs, ct, cu, cv, D, P, cw, cx, aS, c, cy, cz, cA, cB int32
	var cC, cD, cE, Q, eI, aT, x, eJ, cF, aU, cG, aV, cH, eK, ai, f int32
	var g, cI, cJ, eL, eM, aj, cK, cL, cM, cN, ak, cO, cP, cQ, cR, cS int32
	var cT, cU, eN, cV, eO, cW, eP, cX, E, F, G, H, eQ, cY, eR, eS int32
	var eT, cZ, eU, eV, eW, eX, j, c0, c1, c2, c3, eY, eZ, e0, e1, e2 int32
	var aW, c4, c5, e3, aX, c6, al, c7, c8, c9, da, am, db, dc, dd, de int32
	var df, dg, dh, di, dj, dk, dl, an, dm, dn, do, dp, dq, dr, ds, dt int32
	var du, dv, e4, e5, dw, e6, e7, e8, e9, I, dx, dy, dz, dA, fa, fb int32
	var aY, aZ, dB, dC, k, h, i, ao, dD, dE, ap, dF, dG, aq, dH, dI int32
	var dJ, a0, p, q, r, dK, dL, J, y, dM, dN, ar, dO, dP, as, dQ int32
	var dR, at, dS, dT, au, dU, dV, R int32
	var dW, fc, fd int64
	_, _, _ = ea, ek, en
	dX = m.G0
	b = dX - 128
	m.G0 = b
	dW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dW
	av = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dY
	fc = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fd
	if l3 == 0 {
		goto I
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aw < 0 {
		goto h
	}
	if aw == 0 {
		goto I
	}
	switch l2 {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		goto M
	case 4:
		goto ao
	default:
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 4414
	ek = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aq
	}
	bx = A + 4536
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bx
	if l2 < 1 {
		goto as
	}
	by = 4
at:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = by
	if l2 < 1 {
		goto au
	}
	bz = A + 21106
av:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bz
	el = m.G13
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_Format(m, em, A+104387, b)
	a = m.M
d:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Z == 0 {
		goto i
	}
	bA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bA {
		goto i
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bB
	if bB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
i:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aa == 0 {
		goto j
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bC {
		goto j
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bD
	if bD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
j:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab == 0 {
		goto k
	}
	bE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bE {
		goto k
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bF
	if bF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
k:
	bG = m.G1
	Fn702(m, bG+4363, 308, bG+1578)
	a = m.M
	R = 0
e:
	m.G0 = b + 128
	return R
f:
	dM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dM {
		goto N
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dN
	if dN != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
N:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ar == 0 {
		goto l
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dO {
		goto l
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dP
	if dP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
l:
	as = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if as == 0 {
		goto m
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dQ {
		goto m
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dR
	if dR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
m:
	at = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if at == 0 {
		goto n
	}
	dS = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dS {
		goto n
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dT
	if dT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
n:
	au = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if au == 0 {
		R = y
		goto e
	}
	dU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dU {
		R = y
		goto e
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dV
	if dV != 0 {
		R = y
		goto e
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	R = y
	goto e
b:
	dK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dK {
		J = q
		y = r
		goto f
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dL
	if dL != 0 {
		J = q
		y = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	J = q
	y = r
	goto f
a:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ao == 0 {
		goto o
	}
	dD = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dD {
		goto o
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dE
	if dE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
o:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ap == 0 {
		goto p
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dF {
		goto p
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dG
	if dG != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
p:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aq == 0 {
		goto q
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dH {
		goto q
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dI
	if dI != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
q:
	dJ = m.G1
	Fn702(m, dJ+4363, k, dJ+1578)
	a = m.M
	a0 = 0
	if h == a0 {
		J = i
		y = a0
		goto f
	}
	p = h
	q = i
	r = a0
	goto b
aw:
	bV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bV {
		goto O
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bW
	if bW != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
O:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aO
	bX = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[3])))
	aP = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[4])))
	eu = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, et, aP, eu)
	a = m.M
	if N == aO {
		goto ax
	}
	bY = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bY {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bY + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = N
	o = N
az:
	ey = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ez = m.G22
	if ey == ez {
		goto aA
	}
	C = 0
	O = o
	b5 = b + 80 | 4
	b6 = -2147483647
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	b7 = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eA
	s = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[6])))
	if s == 0 {
		goto c
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b8 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = b8 + 1
aC:
	b9 = m.Env.PyObject_Vectorcall(m, O, b5, b6, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b9
	if C == 0 {
		goto r
	}
	ca = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ca {
		goto r
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cb
	if cb != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	cc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cc {
		goto P
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cd
	if cd != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
P:
	ce = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ce {
		goto Q
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cf
	if cf != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Q:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cg
	if b9 == cg {
		goto c
	}
	eB = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ch = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[7])))
	u = m.Env.X_PyType_Lookup(m, ch, ci)
	a = m.M
	if u == 0 {
		goto aD
	}
	eC = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(eC)+136))
	if cj != 0 {
		goto aE
	}
	ck = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ck {
		e = u
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ck + 1
	e = u
R:
	eF = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[8])))
	v = m.Env.X_PyType_Lookup(m, cm, cn)
	a = m.M
	if v == 0 {
		goto aF
	}
	co = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+136))
	if cp != 0 {
		goto aG
	}
	cq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cq {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cq + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	cr = co
	w = v
aI:
	eH = m.G22
	if cr == eH {
		goto aJ
	}
	D = 0
	P = w
	cw = -2147483648
	cx = b + 84
aK:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	c = Fn701(m, P, cx, cw, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	if D == aS {
		goto s
	}
	cy = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cy {
		goto s
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cz
	if cz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
s:
	cA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cA {
		goto S
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cB
	if cB != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
S:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cC
	if c == cC {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	cD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cD {
		goto T
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cE
	if cE != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
T:
	Q = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eI = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	aT = eI
aL:
	x = *(*int32)(unsafe.Add(a, uint32(aT)))
	if x == 0 {
		goto aM
	}
	eJ = m.G5
	if x != eJ {
		goto aN
	}
aM:
	cF = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if cF != 0 {
		aT = cF
		goto aL
	}
	aU = 0
	ai = aU
	f = aU
	g = aU
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	cI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cI {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cI + 1
aP:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cJ
	eL = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aj = m.Env.PyObject_VectorcallMethod(m, eM, b+80, int32(-2147483647), cJ)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cK {
		goto U
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cL
	if cL != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cM
	if aj == cM {
		goto aQ
	}
	cN = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	ak = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = ai
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cO
	if ak == cO {
		goto u
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cP {
		goto u
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cQ
	if cQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
u:
	if f == 0 {
		goto v
	}
	cR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cR {
		goto v
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cS
	if cS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	if g == 0 {
		goto w
	}
	cT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cT {
		goto w
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cU
	if cU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	eN = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[10])))
	eO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(eO)+64))
	if cW != 0 {
		goto aR
	}
	eP = m.Env.PyObject_Call(m, e, cV, int32(0))
	a = m.M
	I = eP
V:
	dx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dx {
		goto W
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dy
	if dy != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	if I != 0 {
		goto aS
	}
	k = 315
	h = c
	i = d
	goto a
x:
	k = 314
	h = aN
	i = l
	goto a
X:
	er = *(*int32)(unsafe.Add(a, uint32(n)+4))
	es = m.G22
	if er == es {
		goto aT
	}
	L = n
	B = 0
	bN = b + 84
	bO = -2147483647
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	bP = 0
	d = Fn701(m, L, bN, bO, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	if B == bP {
		goto y
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bQ {
		goto y
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bR
	if bR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
y:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bT {
		goto Y
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bU
	if bU != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if d != 0 {
		goto aw
	}
	aN = bS
	goto x
aV:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto Z
	}
	eo = m.G17
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_GivenExceptionMatches(m, bH, ep)
	a = m.M
	if eq != 0 {
		goto aW
	}
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bI
	aN = bI
	goto x
g:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bt = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bt {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bt + 1
aX:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bu
	bv = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[3])))
	aL = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[11])))
	ej = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, ei, aL, ej)
	a = m.M
	if K == bu {
		goto aV
	}
	bw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bw {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bw + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
	n = K
	goto X
I:
	z = 0
	switch l2 + -1 {
	case 0:
		aF = z
		aG = z
		aH = z
		goto aa
	case 1:
		bj = z
		bk = z
		goto ab
	case 2:
		bh = z
		goto ac
	case 3:
		goto aZ
	default:
		goto ap
	}
h:
	T = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if T == 0 {
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < be {
		goto d
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bf
	if bf != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto d
J:
	aB = 0
	dZ = m.G1
	d0 = Fn785(m, l3, l1+l2<<2, b+80, aB, b+64, l2, aw, dZ+4414, aB)
	a = m.M
	if d0 < aB {
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if a5 != 0 {
		aC = a5
		goto a0
	}
	d1 = m.G5
	a6 = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < a6 {
		goto a1
	}
	d2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d2))) = a6 + 1
a1:
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	aC = a7
a0:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a8 != 0 {
		aD = a8
		goto a2
	}
	d3 = m.G5
	a9 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < a9 {
		goto a3
	}
	d4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d4))) = a9 + 1
a3:
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ba
	aD = ba
a2:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bb != 0 {
		aE = bb
		goto a4
	}
	d5 = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < bc {
		goto a5
	}
	d6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d6))) = bc + 1
a5:
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bd
	aE = bd
a4:
	if l2 != 0 {
		l = aC
		X = aD
		Y = aE
		goto g
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if d7 != 0 {
		l = aC
		X = aD
		Y = aE
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S + 4414
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = S + 104795
	d8 = m.G13
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_Format(m, d9, S+104387, b+32)
	a = m.M
	goto h
K:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a4 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a4 + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	goto J
L:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a3 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a3 + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	goto K
M:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a2 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a2 + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ay
	goto L
ao:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a1 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a1 + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ax
	goto M
aa:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bm {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bm + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	if aF != 0 {
		aJ = aF
		goto bb
	}
	eb = m.G5
	bn = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < bn {
		goto bc
	}
	ec = m.G5
	*(*int32)(unsafe.Add(a, uint32(ec))) = bn + 1
bc:
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bo
	aJ = bo
bb:
	if aG != 0 {
		aK = aG
		goto bd
	}
	ed = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < bp {
		goto be
	}
	ee = m.G5
	*(*int32)(unsafe.Add(a, uint32(ee))) = bp + 1
be:
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bq
	aK = bq
bd:
	if aH != 0 {
		l = aJ
		X = aK
		Y = aH
		goto g
	}
	ef = m.G5
	br = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < br {
		goto bf
	}
	eg = m.G5
	*(*int32)(unsafe.Add(a, uint32(eg))) = br + 1
bf:
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bs
	l = aJ
	X = aK
	Y = bs
	goto g
ab:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bl {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bl + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	aF = W
	aG = bj
	aH = bk
	goto aa
ac:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bi {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bi + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	bj = V
	bk = bh
	goto ab
aZ:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bg {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bg + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	bh = U
	goto ac
aq:
	bx = A + 5039
	goto ar
as:
	by = 1
	goto at
au:
	bz = A + 104795
	goto av
Z:
	aM = Fn709(m, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aM
	if aM != 0 {
		n = aM
		goto X
	}
	aN = 0
	goto x
aW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
aT:
	ac = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bJ {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bJ + 1
bj:
	bK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bK {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bK + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ad
	bL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bL {
		goto ad
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bM
	if bM != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ad:
	L = ad
	B = ac
	bN = b + 80
	bO = 2
	goto aU
c:
	k = 315
	h = 0
	i = d
	goto a
ax:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto ae
	}
	ev = m.G17
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_GivenExceptionMatches(m, bZ, ew)
	a = m.M
	if ex != 0 {
		goto bl
	}
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b0
	k = 315
	h = b0
	i = d
	goto a
ae:
	aQ = Fn709(m, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aQ
	if aQ == 0 {
		goto c
	}
	o = aQ
	goto az
bl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ae
aA:
	ae = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(o)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b1 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = b1 + 1
bm:
	b2 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b2 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = b2 + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = af
	b3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b3 {
		goto af
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b4
	if b4 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
af:
	C = ae
	O = af
	b5 = b + 80
	b6 = 2
	goto aB
aE:
	cl = m.T0[cj].(func(*base.Module, int32, int32, int32) int32)(m, u, t, ch)
	a = m.M
	if cl == 0 {
		goto c
	}
	e = cl
	goto R
aD:
	eD = m.G4
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	m.Env.PyErr_SetObject(m, eE, ci)
	a = m.M
	goto c
t:
	aY = 0
	aZ = 315
	dB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dB {
		k = aZ
		h = aY
		i = d
		goto a
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dC
	if dC != 0 {
		k = aZ
		h = aY
		i = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	k = aZ
	h = aY
	i = d
	goto a
aF:
	fa = m.G4
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	m.Env.PyErr_SetObject(m, fb, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	goto t
aG:
	ag = m.T0[cp].(func(*base.Module, int32, int32, int32) int32)(m, v, t, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ag
	if ag == 0 {
		goto t
	}
	eG = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	cr = eG
	w = ag
	goto aI
aJ:
	ah = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cs {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cs + 1
bo:
	ct = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ct {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = ct + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ah
	cu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cu {
		goto ag
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cv
	if cv != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ag:
	D = aR
	P = ah
	cw = 1
	cx = b + 80
	goto aK
aN:
	cG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cG {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cG + 1
bq:
	aV = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cH {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cH + 1
br:
	eK = m.Env.PyException_GetTraceback(m, x)
	a = m.M
	ai = x
	f = aV
	g = eK
	goto aO
aR:
	e4 = m.G1
	e5 = m.Env.Py_EnterRecursiveCall(m, e4+8445)
	a = m.M
	if e5 != 0 {
		goto ah
	}
	dw = m.T0[cW].(func(*base.Module, int32, int32, int32) int32)(m, e, cV, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dw != 0 {
		I = dw
		goto V
	}
	e6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e6 != 0 {
		goto ah
	}
	e7 = m.G1
	e8 = m.G18
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	m.Env.PyErr_SetString(m, e9, e7+40250)
	a = m.M
ah:
	I = 0
	goto V
aQ:
	cX = m.G1
	Fn702(m, cX+4363, 316, cX+1578)
	a = m.M
	Fn810(m, Q, b+116, b+124, b+120)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	G = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	H = m.Env.PyTuple_FromArray(m, b+80, int32(3))
	a = m.M
	if H == 0 {
		goto z
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(eQ)+64))
	if cY != 0 {
		goto bs
	}
	eR = m.Env.PyObject_Call(m, e, H, int32(0))
	a = m.M
	j = eR
ai:
	c0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c0 {
		goto aj
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c1
	if c1 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aj:
	c2 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c2 {
		goto ak
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c3
	if c3 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ak:
	if j == 0 {
		goto z
	}
	eY = m.G12
	if j == eY {
		goto al
	}
	eZ = m.G11
	if j == eZ {
		goto al
	}
	e0 = m.G5
	if j != e0 {
		goto bt
	}
al:
	e1 = m.G12
	aW = base.B2i32(j == e1)
bu:
	c4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c4 {
		goto am
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c5
	if c5 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
am:
	if aW < 0 {
		goto z
	}
	if aW != 0 {
		goto bv
	}
	e3 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn725(m, e3, E, F, G)
	a = m.M
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aX
z:
	c6 = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	al = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = ai
	if al == 0 {
		goto A
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c7 {
		goto A
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c8
	if c8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
A:
	if f == 0 {
		goto B
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c9 {
		goto B
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = da
	if da != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	am = 315
	if g == 0 {
		k = am
		h = c
		i = d
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < db {
		k = am
		h = c
		i = d
		goto a
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dc
	if dc != 0 {
		k = am
		h = c
		i = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = am
	h = c
	i = d
	goto a
bv:
	if E == 0 {
		goto C
	}
	dd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dd {
		goto C
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = de
	if de != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
C:
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = df
	if F == df {
		goto D
	}
	dg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dg {
		goto D
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dh
	if dh != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
D:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = di
	if G == di {
		goto E
	}
	dj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dj {
		goto E
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dk
	if dk != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
E:
	dl = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	an = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = ai
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dm
	if an == dm {
		goto F
	}
	dn = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dn {
		goto F
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = do
	if do != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
F:
	if f == 0 {
		goto G
	}
	dp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dp {
		goto G
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dq
	if dq != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	if g == 0 {
		goto H
	}
	dr = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dr {
		goto H
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ds
	if ds != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	dt = m.G5
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < du {
		p = c
		q = d
		r = dt
		goto b
	}
	dv = m.G5
	*(*int32)(unsafe.Add(a, uint32(dv))) = du + 1
	p = c
	q = d
	r = dv
	goto b
bs:
	eS = m.G1
	eT = m.Env.Py_EnterRecursiveCall(m, eS+8445)
	a = m.M
	if eT != 0 {
		goto an
	}
	cZ = m.T0[cY].(func(*base.Module, int32, int32, int32) int32)(m, e, H, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cZ != 0 {
		j = cZ
		goto ai
	}
	eU = m.Env.PyErr_Occurred(m)
	a = m.M
	if eU != 0 {
		goto an
	}
	eV = m.G1
	eW = m.G18
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	m.Env.PyErr_SetString(m, eX, eV+40250)
	a = m.M
an:
	j = 0
	goto ai
bt:
	e2 = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	aW = e2
	goto bu
aS:
	dz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dz {
		p = c
		q = d
		r = aj
		goto b
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dA
	if dA != 0 {
		p = c
		q = d
		r = aj
		goto b
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	p = c
	q = d
	r = aj
	goto b
}
func Fn1932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d4, b, bq, d5, aq, br, aK, bs, aL, bt, d6, d7, aM, bu, aN, bv int32
	var ar, d8, d9, ea, eb, ec, bw, aO, aP, bx, ed, by, bz, aQ, x, y int32
	var ee, ef, eg, eh, bA, ei, k, d, ej, ek, el, em, en, bB, eo, aR int32
	var ep, R, bC, bD, eq, er, es, bE, l, et, eu, aS, aT, bF, bG, bH int32
	var bI, bJ, S, z, bK, e, bL, bM, bN, bO, ev, ew, ex, ey, bP, bQ int32
	var bR, bS, as, ez, eA, q, eB, eC, aU, aV, bT, bU, bV, bW, A, bX int32
	var bY, at, aW, eD, eE, t, bZ, T, b0, b1, b2, b3, b4, b5, b6, aX int32
	var b7, b8, b9, ca, eF, aY, eG, U, cb, cc, eH, eI, eJ, cd, ce, cf int32
	var cg, n, eK, eL, aZ, a0, ch, ci, cj, ck, B, V, cl, cm, c, cn int32
	var co, cp, cq, cr, eM, a1, eN, W, cs, ct, eO, eP, eQ, cu, g, cv int32
	var eR, a2, eS, X, cw, cx, eT, eU, eV, cy, o, eW, eX, a3, a4, cz int32
	var cA, cB, cC, Y, C, cD, cE, Z, cF, cG, cH, cI, eY, eZ, a5, a6 int32
	var cJ, cK, cL, cM, aa, D, cN, cO, E, cP, cQ, cR, cS, cT, cU, e0 int32
	var e1, e2, au, e3, h, a7, e4, cV, e5, e6, e7, e8, e9, fa, fb, fc int32
	var fd, fe, ff, av, fg, cW, f, a8, fh, cX, fi, fj, fk, fl, fm, fn int32
	var fo, fp, fq, fr, fs, aw, ft, cY, cZ, c0, c1, i, a9, fu, c2, fv int32
	var fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, ax, fG, c3, c4, c5, c6 int32
	var c7, p, ba, fH, fI, fJ, c8, c9, da, fK, fL, fM, fN, bb, bc, bd int32
	var be, F, db, dc, dd, de, df, dg, fO, fP, bf, bg, dh, di, dj, dk int32
	var ay, dl, dm, G, dn, fQ, u, do, ab, dp, dq, dr, ds, dt, du, bh int32
	var dv, dw, dx, fR, bi, bj, bk, bl, bm, bn, dy, dz, fS, dA, fT, fU int32
	var bo, az, aA, aB, aC, aD, aE, dB, dC, ac, ad, ae, af, ag, bp, H int32
	var I, J, K, L, N, ah, O, dD, dE, dF, dG, dH, dI, dJ, dK, r int32
	var P, Q, ai, dL, dM, dN, dO, aj, ak, dP, al, am, an, dQ, dR, v int32
	var w, dS, dT, j, dU, s, aF, dV, dW, aG, dX, dY, ao, aH, fV, fW int32
	var fX, aI, dZ, d0, aJ, d1, d2, d3, ap int32
	var fY int64
	_, _ = ea, fX
	d4 = m.G0
	b = d4 - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bq = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d5
	fY = *(*int64)(unsafe.Add(a, uint32(bq)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fY
	if l3 == 0 {
		goto A
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto e
	}
	if aq == 0 {
		goto A
	}
	br = l1 + l2<<2
	switch l2 {
	case 0:
		goto ap
	case 1:
		goto B
	case 2:
		goto aq
	default:
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ar + 32656
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar + 21106
	d8 = m.G13
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_Format(m, d9, ar+104387, b)
	a = m.M
f:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aJ == 0 {
		goto l
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < d1 {
		goto l
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d2
	if d2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
l:
	d3 = m.G1
	Fn1782(m, d3+32625, 690, d3+798)
	a = m.M
	ap = 0
g:
	m.G0 = b + 112
	return ap
e:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aI == 0 {
		goto f
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dZ {
		goto f
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = d0
	if d0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aH + 32656
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aH + 21106
	fV = m.G13
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = m.Env.PyErr_Format(m, fW, aH+104387, b+32)
	a = m.M
	goto e
as:
	ao = x + 2
	goto b
at:
	ao = x + 3
	goto b
h:
	ei = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[14])))
	ek = m.Env.PyObject_IsInstance(m, d, ej)
	a = m.M
	if ek != 0 {
		goto m
	}
	el = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[15])))
	en = m.Env.PyObject_IsInstance(m, d, em)
	a = m.M
	if en != 0 {
		goto m
	}
	bB = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[16])))
	aR = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[17])))
	ep = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, eo, aR, ep)
	a = m.M
	if R == 0 {
		goto au
	}
	bC = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bC {
		l = R
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bC + 1
	l = R
C:
	et = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eu = m.G22
	if et == eu {
		goto av
	}
	bJ = b + 84
	S = l
	z = 0
	bK = -2147483647
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	e = Fn1776(m, S, bJ, bK)
	a = m.M
	if z == 0 {
		goto n
	}
	bL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bL {
		goto n
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bM
	if bM != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	bN = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bN {
		goto D
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bO
	if bO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
D:
	if e != 0 {
		goto ax
	}
	j = 702
a:
	dU = m.G1
	Fn1782(m, dU+32625, j, dU+798)
	a = m.M
ay:
	s = 0
i:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aF == 0 {
		goto o
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dV {
		goto o
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dW
	if dW != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
o:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aG == 0 {
		ap = s
		goto g
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dX {
		ap = s
		goto g
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dY
	if dY != 0 {
		ap = s
		goto g
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	ap = s
	goto g
E:
	bw = (2 - l2) & 3
	if bw == 0 {
		aQ = l2
		goto az
	}
	aO = l2
	aP = b + 56 + l2<<2
	bx = bw
aA:
	ed = *(*int32)(unsafe.Add(a, uint32(aP)))
	if ed == 0 {
		ao = aO
		goto b
	}
	by = aO + 1
	bz = bx + -1
	if bz != 0 {
		aO = by
		aP = aP + 4
		bx = bz
		goto aA
	}
	aQ = by
az:
	if uint32(l2+1) < 3 {
		goto h
	}
	x = aQ
	y = b + 56 + aQ<<2
aB:
	ee = *(*int32)(unsafe.Add(a, uint32(y)))
	if ee == 0 {
		ao = x
		goto b
	}
	ef = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if ef != 0 {
		goto aC
	}
	ao = x + 1
	goto b
ap:
	eb = m.G1
	ec = Fn1884(m, l3, br, b+80, b+56, l2, aq, eb+32656)
	a = m.M
	if ec < 0 {
		goto e
	}
	goto E
A:
	if l2 != 2 {
		goto ar
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bu {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bu + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bv {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bv + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aN
	goto h
B:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bt {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bt + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aL
	d6 = m.G1
	d7 = Fn1884(m, l3, br, b+80, b+56, l2, aq, d6+32656)
	a = m.M
	if d7 < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto E
aq:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bs {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bs + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aK
	goto B
aC:
	eg = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if eg == 0 {
		goto as
	}
	eh = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if eh == 0 {
		goto at
	}
	bA = x + 4
	if bA != 2 {
		x = bA
		y = y + 16
		goto aB
	}
	goto h
j:
	if w == 0 {
		s = v
		goto i
	}
	dS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dS {
		s = v
		goto i
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dT
	if dT != 0 {
		s = v
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	s = v
	goto i
p:
	dQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dQ {
		v = al
		w = an
		goto j
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dR
	if dR != 0 {
		v = al
		w = an
		goto j
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	v = al
	w = an
	goto j
c:
	dP = m.G1
	Fn1782(m, dP+32625, ak, dP+798)
	a = m.M
	al = 0
	am = c
	an = aj
	goto p
q:
	aj = 0
	ak = 708
	goto c
d:
	if r == 0 {
		goto r
	}
	dL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dL {
		goto r
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dM
	if dM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	dN = m.G1
	Fn1782(m, dN+32625, ai, dN+798)
	a = m.M
	dO = 0
	if P != 0 {
		al = dO
		am = P
		an = Q
		goto p
	}
	v = dO
	w = Q
	goto j
s:
	dD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dD {
		goto F
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dE
	if dE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
F:
	if I == 0 {
		goto t
	}
	dF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dF {
		goto t
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dG
	if dG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
t:
	if H == 0 {
		goto u
	}
	dH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dH {
		goto u
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dI
	if dI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
u:
	if N == 0 {
		r = J
		P = K
		Q = L
		ai = O
		goto d
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dJ {
		r = J
		P = K
		Q = L
		ai = O
		goto d
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dK
	if dK != 0 {
		r = J
		P = K
		Q = L
		ai = O
		goto d
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	r = J
	P = K
	Q = L
	ai = O
	goto d
k:
	if af == 0 {
		r = ac
		P = ad
		Q = ae
		ai = ag
		goto d
	}
	bp = 0
	H = bp
	I = bp
	J = ac
	K = ad
	L = ae
	N = bp
	ah = af
	O = ag
	goto s
G:
	dB = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dB {
		ac = aA
		ad = aB
		ae = aC
		af = aD
		ag = aE
		goto k
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dC
	if dC != 0 {
		ac = aA
		ad = aB
		ae = aC
		af = aD
		ag = aE
		goto k
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	ac = aA
	ad = aB
	ae = aC
	af = aD
	ag = aE
	goto k
v:
	bo = 0
	az = g
	aA = bo
	aB = c
	aC = bo
	aD = bo
	aE = 708
	goto G
aH:
	dy = 0
	Fn1817(m, ab, dy, dy)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(ab)))
	fS = m.G5
	if 1073741823 < dz {
		aj = fS
		ak = au
		goto c
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dA
	fT = m.G5
	if dA != 0 {
		aj = fT
		ak = au
		goto c
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	fU = m.G5
	aj = fU
	ak = au
	goto c
H:
	if bi == 0 {
		ac = bj
		ad = bk
		ae = bl
		af = bm
		ag = bn
		goto k
	}
	az = bi
	aA = bj
	aB = bk
	aC = bl
	aD = bm
	aE = bn
	goto G
w:
	eK = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eL = m.G22
	if eK == eL {
		goto aI
	}
	B = 0
	V = n
	cl = b + 84
	cm = -2147483647
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	c = Fn1776(m, V, cl, cm)
	a = m.M
	if B == 0 {
		goto x
	}
	cn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cn {
		goto x
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = co
	if co != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
x:
	cp = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cp {
		goto I
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cq
	if cq != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
I:
	if c != 0 {
		goto aK
	}
	j = 707
	goto a
aL:
	ce = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ce {
		goto J
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cf
	if cf != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	cg = m.G1
	Fn1782(m, cg+32625, 702, cg+798)
	a = m.M
	goto ay
aM:
	ca = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[16])))
	aY = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[18])))
	eG = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, eF, aY, eG)
	a = m.M
	if U == 0 {
		goto aN
	}
	cb = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cb {
		n = U
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cb + 1
	n = U
	goto w
m:
	as = 703
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[19])))
	q = Fn1773(m, eA)
	a = m.M
	if q == 0 {
		j = as
		goto a
	}
	eB = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eC = m.G22
	if eB == eC {
		goto aO
	}
	A = q
	bX = b + 84
	bY = -2147483647
	at = 0
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = at
	aW = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eE
	t = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[22])))
	if t == 0 {
		b5 = A
		b6 = at
		goto aQ
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bZ {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bZ + 1
aR:
	T = m.Env.PyObject_Vectorcall(m, A, bX, bY, t)
	a = m.M
	Fn1760(m, at)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b0 {
		goto K
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b1
	if b1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
K:
	b2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b2 {
		goto L
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b3
	if b3 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
L:
	if T != 0 {
		goto aS
	}
	b4 = 0
	b5 = b4
	b6 = b4
aQ:
	aX = 0
	bi = b5
	bj = aX
	bk = aX
	bl = aX
	bm = b6
	bn = 703
	goto H
au:
	bD = m.Env.PyErr_Occurred(m)
	a = m.M
	if bD == 0 {
		goto M
	}
	eq = m.G17
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = m.Env.PyErr_GivenExceptionMatches(m, bD, er)
	a = m.M
	if es != 0 {
		goto aT
	}
	j = 702
	goto a
M:
	bE = Fn1785(m, aR)
	a = m.M
	if bE != 0 {
		l = bE
		goto C
	}
	j = 702
	goto a
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
av:
	aS = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bF {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bF + 1
aU:
	bG = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bG {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bG + 1
aV:
	bH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bH {
		goto N
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bI
	if bI != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	bJ = b + 80
	S = aS
	z = aT
	bK = 2
	goto aw
ax:
	ev = m.G12
	if e == ev {
		goto O
	}
	ew = m.G11
	if e == ew {
		goto O
	}
	ex = m.G5
	if e != ex {
		goto aW
	}
O:
	ey = m.G12
	bQ = base.B2i32(e == ey)
aX:
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bR {
		goto P
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bS
	if bS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
P:
	if bQ != 0 {
		goto aM
	}
	goto m
aW:
	bP = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if bP < 0 {
		goto aL
	}
	bQ = bP
	goto aX
aO:
	aU = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bT {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bT + 1
aY:
	bU = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bU {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bU + 1
aZ:
	bV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bV {
		goto Q
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bW
	if bW != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Q:
	A = aU
	bX = b + 80
	bY = 2
	at = aV
	goto aP
aS:
	b7 = 0
	Fn1817(m, T, b7, b7)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b8 {
		j = as
		goto a
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b9
	if b9 != 0 {
		j = as
		goto a
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	j = as
	goto a
aN:
	cc = m.Env.PyErr_Occurred(m)
	a = m.M
	if cc == 0 {
		goto R
	}
	eH = m.G17
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_GivenExceptionMatches(m, cc, eI)
	a = m.M
	if eJ != 0 {
		goto a0
	}
	j = 707
	goto a
R:
	cd = Fn1785(m, aY)
	a = m.M
	if cd != 0 {
		n = cd
		goto w
	}
	j = 707
	goto a
a0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
aI:
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ch {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = ch + 1
a1:
	ci = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ci {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ci + 1
a2:
	cj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cj {
		goto S
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ck
	if ck != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
S:
	B = a0
	V = aZ
	cl = b + 80
	cm = 2
	goto aJ
aK:
	cr = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[16])))
	a1 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[23])))
	eN = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, eM, a1, eN)
	a = m.M
	if W == 0 {
		goto a3
	}
	cs = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cs {
		g = W
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cs + 1
	g = W
T:
	cv = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[16])))
	a2 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[24])))
	eS = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, eR, a2, eS)
	a = m.M
	if X == 0 {
		goto a4
	}
	cw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cw {
		o = X
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cw + 1
	o = X
U:
	eW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eX = m.G22
	if eW == eX {
		goto a5
	}
	Y = o
	C = 0
	cD = b + 84
	cE = -2147483647
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	Z = Fn1776(m, Y, cD, cE)
	a = m.M
	if C == 0 {
		goto y
	}
	cF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cF {
		goto y
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cG
	if cG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
y:
	cH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cH {
		goto V
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cI
	if cI != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
V:
	if Z == 0 {
		goto v
	}
	eY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eZ = m.G22
	if eY == eZ {
		goto a7
	}
	aa = g
	D = 0
	cN = b + 84
	cO = -2147483646
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	E = Fn1776(m, aa, cN, cO)
	a = m.M
	if D == 0 {
		goto z
	}
	cP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cP {
		goto z
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cQ
	if cQ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
z:
	cR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cR {
		goto W
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cS
	if cS != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
W:
	cT = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cT {
		goto X
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cU
	if cU != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
X:
	if E == 0 {
		goto q
	}
	e0 = m.G5
	if E != e0 {
		goto a9
	}
	e1 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[19])))
	au = 710
	e3 = m.G5
	h = Fn1773(m, e2)
	a = m.M
	if h == 0 {
		aj = e3
		ak = au
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e4 = m.G25
	if a7 != e4 {
		goto ba
	}
	cV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cV {
		f = d
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cV + 1
	f = d
Y:
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fh = m.G25
	if a8 != fh {
		goto bb
	}
	cX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cX {
		i = k
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cX + 1
	i = k
Z:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fu = m.G25
	if a9 != fu {
		goto bc
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c2 {
		p = c
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c2 + 1
	p = c
aa:
	ba = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fJ
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	c9 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	da = *(*int32)(unsafe.Add(a, uint32(p)+16))
	fK = *(*int32)(unsafe.Add(a, uint32(i)+8))
	fL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	fM = *(*int32)(unsafe.Add(a, uint32(p)+8))
	fN = m.G5
	bb = 25
	bc = 31
	bd = 2
	be = 7
	F = Fn1909(m, b+80, 6, fM+(fL+fK)+67, c9<<(uint(bb)%32)>>(uint(bc)%32)+int32(uint32(c9)>>(uint(bd)%32))&be|(c8<<(uint(bb)%32)>>(uint(bc)%32)+int32(uint32(c8)>>(uint(bd)%32))&be)|(da<<(uint(bb)%32)>>(uint(bc)%32)+int32(uint32(da)>>(uint(bd)%32))&be))
	a = m.M
	if F != 0 {
		goto bd
	}
	H = p
	I = f
	J = 0
	K = c
	L = fN
	N = i
	ah = h
	O = 711
	goto s
a3:
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct == 0 {
		goto be
	}
	eO = m.G17
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_GivenExceptionMatches(m, ct, eP)
	a = m.M
	if eQ == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	cu = Fn1785(m, a1)
	a = m.M
	if cu == 0 {
		goto q
	}
	g = cu
	goto T
a4:
	cx = m.Env.PyErr_Occurred(m)
	a = m.M
	if cx == 0 {
		goto bf
	}
	eT = m.G17
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = m.Env.PyErr_GivenExceptionMatches(m, cx, eU)
	a = m.M
	if eV == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bf:
	cy = Fn1785(m, a2)
	a = m.M
	if cy == 0 {
		goto v
	}
	o = cy
	goto U
a5:
	a3 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < cz {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = cz + 1
bg:
	cA = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cA {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cA + 1
bh:
	cB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cB {
		goto ab
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cC
	if cC != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ab:
	Y = a3
	C = a4
	cD = b + 80
	cE = 2
	goto a6
a7:
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cJ {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cJ + 1
bi:
	cK = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cK {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cK + 1
bj:
	cL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cL {
		goto ac
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cM
	if cM != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ac:
	aa = a5
	D = a6
	cN = b + 80
	cO = 3
	goto a8
ad:
	H = c3
	I = c4
	J = 0
	K = c
	L = c5
	N = c6
	ah = h
	O = c7
	goto s
ae:
	c1 = 0
	c3 = c1
	c4 = cY
	c5 = cZ
	c6 = c1
	c7 = c0
	goto ad
a9:
	cW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cW {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cW + 1
bk:
	al = E
	am = c
	an = E
	goto p
ba:
	e5 = m.G24
	if a7 != e5 {
		goto bl
	}
	e6 = m.G24
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+44))
	e8 = m.T0[e7].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	av = e8
af:
	fg = m.G5
	if av != 0 {
		f = av
		goto Y
	}
	cY = 0
	cZ = fg
	c0 = 711
	goto ae
bl:
	e9 = m.G23
	if a7 == e9 {
		fa = m.G23
		fb = *(*int32)(unsafe.Add(a, uint32(fa)+44))
		fc = m.T0[fb].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		av = fc
		goto af
	}
	fd = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[28])))
	ff = m.Env.PyObject_Format(m, d, fe)
	a = m.M
	av = ff
	goto af
bb:
	fi = m.G24
	if a8 != fi {
		goto bm
	}
	fj = m.G24
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+44))
	fl = m.T0[fk].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	aw = fl
ag:
	ft = m.G5
	if aw != 0 {
		i = aw
		goto Z
	}
	cY = f
	cZ = ft
	c0 = 711
	goto ae
bm:
	fm = m.G23
	if a8 == fm {
		fn = m.G23
		fo = *(*int32)(unsafe.Add(a, uint32(fn)+44))
		fp = m.T0[fo].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		aw = fp
		goto ag
	}
	fq = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[28])))
	fs = m.Env.PyObject_Format(m, k, fr)
	a = m.M
	aw = fs
	goto ag
bc:
	fv = m.G24
	if a9 != fv {
		goto bn
	}
	fw = m.G24
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+44))
	fy = m.T0[fx].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	ax = fy
ah:
	fG = m.G5
	if ax != 0 {
		p = ax
		goto aa
	}
	c3 = 0
	c4 = f
	c5 = fG
	c6 = i
	c7 = 711
	goto ad
bn:
	fz = m.G23
	if a9 == fz {
		fA = m.G23
		fB = *(*int32)(unsafe.Add(a, uint32(fA)+44))
		fC = m.T0[fB].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		ax = fC
		goto ah
	}
	fD = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[28])))
	fF = m.Env.PyObject_Format(m, c, fE)
	a = m.M
	ax = fF
	goto ah
bd:
	db = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < db {
		goto ai
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dc
	if dc != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ai:
	dd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dd {
		goto aj
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = de
	if de != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aj:
	df = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < df {
		goto ak
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dg
	if dg != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ak:
	fO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fP = m.G22
	if fO == fP {
		goto bo
	}
	ay = 0
	dl = b + 72
	dm = -2147483647
	G = h
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	dn = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fQ
	u = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[22])))
	if u == 0 {
		dv = ay
		dw = F
		dx = G
		goto bq
	}
	do = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < do {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = do + 1
br:
	ab = m.Env.PyObject_Vectorcall(m, G, dl, dm, u)
	a = m.M
	Fn1760(m, ay)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dp {
		goto al
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dq
	if dq != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
al:
	dr = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dr {
		goto am
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ds
	if ds != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
am:
	dt = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dt {
		goto an
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = du
	if du != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
an:
	if ab != 0 {
		goto aH
	}
	bh = 0
	dv = bh
	dw = bh
	dx = bh
bq:
	fR = m.G5
	bi = dv
	bj = dw
	bk = c
	bl = fR
	bm = dx
	bn = 710
	goto H
bo:
	bf = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < dh {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = dh + 1
bs:
	di = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < di {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = di + 1
bt:
	dj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dj {
		goto ao
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dk
	if dk != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ao:
	ay = bg
	dl = b + 68
	dm = 2
	G = bf
	goto bp
}
func Fn2053(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bi, eG, b, bW, bj, bk, bX, bl, bY, bm, bZ, eH, eI, b0, eJ, b1 int32
	var eK, b2, aA, eL, bn, eM, aB, b3, bo, bp, b4, bq, b5, eN, b6, eO int32
	var eP, eQ, eR, Q, eS, b7, b8, eT, eU, eV, R, eW, aC, aD, aE, eX int32
	var b9, ca, aF, br, bs, bt, eY, bu, cb, eZ, e0, e1, e2, e3, cc, cd int32
	var K, e4, e5, aG, L, ce, cf, y, h, S, f, cg, e6, e7, ch, e8 int32
	var e9, fa, j, ci, fb, fc, cj, ck, cl, cm, cn, aH, aI, fd, co, bv int32
	var fe, aJ, bw, aK, aL, cp, aM, g, T, i, z, ff, fg, cq, fh, bx int32
	var cr, by, cs, bz, ct, bA, cu, cv, fi, fj, fk, cw, cx, cy, fl, bB int32
	var fm, U, cz, cA, fn, fo, fp, cB, p, fq, fr, fs, q, cC, ft, cD int32
	var fu, cE, fv, fw, A, bC, bD, bE, fx, aN, fy, fz, fA, cF, v, cG int32
	var cH, fB, fC, cI, fD, fE, cJ, cK, cL, cM, cN, N, cO, cP, cQ, cR int32
	var cS, fF, fG, bF, bG, cT, cU, cV, cW, O, B, cX, cY, cZ, fH, C int32
	var c0, V, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de int32
	var r, df, dg, dh, di, fI, fJ, dj, fK, fL, fM, d, fN, dk, fO, dl int32
	var fP, fQ, c, dm, aO, dn, W, fR, do, fS, fT, bH, dp, fU, dq, s int32
	var fV, fW, fX, fY, fZ, aP, dr, ds, f0, dt, f1, aQ, bI, du, dv, dw int32
	var dx, dy, X, dz, dA, bJ, bK, bL, f2, f3, dB, dC, f4, bM, dD, f5 int32
	var dE, t, f6, f7, f8, f9, ga, aR, dF, dG, gb, gc, gd, ge, gf, dH int32
	var gg, bN, gh, gi, gj, bO, dI, gk, gl, bP, gm, gn, dJ, gp, bQ, gq int32
	var gr, bR, dK, gs, aS, gt, dL, gu, dM, gv, bS, gw, gx, aT, gy, dN int32
	var gz, dO, gA, bT, gB, u, gC, gD, gE, gF, gG, aU, dP, dQ, bU, bV int32
	var w, dR, gH, gI, e, dS, dT, dU, dV, dW, dX, dY, gJ, gK, dZ, d0 int32
	var d1, aV, Y, Z, aa, ab, ac, ad, ae, af, P, ag, ah, ai, aj, ak int32
	var al, d2, d3, aW, aX, aY, aZ, a0, a1, a2, a3, d4, d5, am, an, ao int32
	var ap, aq, ar, as, d6, d7, d8, d9, a4, a5, a6, a7, a8, a9, ba, ea int32
	var eb, D, E, F, G, H, I, J, ec, ed, ee, ef, eg, eh, ei, ej int32
	var ek, el, em, k, l, n, o, en, at, x, au, av, eo, ep, eq, er int32
	var bb, es, et, bc, eu, ev, bd, ew, ex, ey, be, gL, gM, gN, bf, ez int32
	var eA, bg, eB, eC, bh, eD, eE, eF, aw, ax int32
	var gO, gP int64
	var gQ, gR, ay, az float64
	_, _, _ = eS, eV, gN
	bi = 0
	eG = m.G0
	b = eG - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	bW = m.G1
	gO = *(*int64)(unsafe.Add(a, uint32(bW)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(bW)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gP
	if l3 == bi {
		goto C
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bj < 0 {
		goto p
	}
	if bj == 0 {
		goto C
	}
	switch l2 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto ak
	default:
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 54100
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 21106
	eS = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto am
	}
	b7 = Q + 4536
an:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b7
	if l2 < 2 {
		goto ao
	}
	b8 = 3
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b8
	eT = m.G13
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = m.Env.PyErr_Format(m, eU, Q+104387, b)
	a = m.M
h:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bg == 0 {
		goto q
	}
	eB = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eB {
		goto q
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = eC
	if eC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
q:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bh == 0 {
		goto r
	}
	eD = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < eD {
		goto r
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = eE
	if eE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
r:
	eF = m.G1
	Fn1960(m, eF+54032, 421, eF+2131)
	a = m.M
	aw = 0
	ax = b
i:
	m.G0 = ax + 112
	return aw
p:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bf == 0 {
		goto h
	}
	ez = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ez {
		goto h
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = eA
	if eA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	goto h
G:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	be = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = be + 54100
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = be + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = be + 21106
	gL = m.G13
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = m.Env.PyErr_Format(m, gM, be+104387, b+32)
	a = m.M
	goto p
H:
	if av == 0 {
		goto s
	}
	eo = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eo {
		goto s
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ep
	if ep != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
s:
	if au == 0 {
		goto t
	}
	eq = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eq {
		goto t
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = er
	if er != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
t:
	bb = *(*int32)(unsafe.Add(a, uint32(x)+88))
	if bb == 0 {
		goto u
	}
	es = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < es {
		goto u
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = et
	if et != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
u:
	bc = *(*int32)(unsafe.Add(a, uint32(x)+92))
	if bc == 0 {
		goto v
	}
	eu = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eu {
		goto v
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ev
	if ev != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
v:
	bd = *(*int32)(unsafe.Add(a, uint32(x)+96))
	if bd == 0 {
		aw = at
		ax = x
		goto i
	}
	ew = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ew {
		aw = at
		ax = x
		goto i
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ex
	if ex != 0 {
		aw = at
		ax = x
		goto i
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	aw = at
	ax = x
	goto i
c:
	en = m.G1
	Fn1960(m, en+54032, n, en+2131)
	a = m.M
	at = 0
	x = k
	au = l
	av = o
	goto H
I:
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
	k = ei
	l = ej
	n = ek
	o = el
	goto c
j:
	if E == 0 {
		goto w
	}
	ec = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ec {
		goto w
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ed
	if ed != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
w:
	if D == 0 {
		goto x
	}
	ee = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ee {
		goto x
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ef
	if ef != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
x:
	if J == 0 {
		k = F
		l = G
		n = H
		o = I
		goto c
	}
	eg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eg {
		k = F
		l = G
		n = H
		o = I
		goto c
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eh
	if eh != 0 {
		k = F
		l = G
		n = H
		o = I
		goto c
	}
	ei = F
	ej = G
	ek = H
	el = I
	em = J
	goto I
J:
	ea = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ea {
		D = a4
		E = a5
		F = b
		G = a7
		H = a8
		I = a9
		J = ba
		goto j
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eb
	if eb != 0 {
		D = a4
		E = a5
		F = b
		G = a7
		H = a8
		I = a9
		J = ba
		goto j
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	D = a4
	E = a5
	F = b
	G = a7
	H = a8
	I = a9
	J = ba
	goto j
K:
	d9 = 0
	a4 = d9
	a5 = d9
	a6 = g
	a7 = d6
	a8 = d7
	a9 = f
	ba = d8
	goto J
k:
	if ao == 0 {
		D = am
		E = an
		F = b
		G = ap
		H = aq
		I = ar
		J = as
		goto j
	}
	a4 = am
	a5 = an
	a6 = ao
	a7 = ap
	a8 = aq
	a9 = ar
	ba = as
	goto J
L:
	d4 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < d4 {
		am = aW
		an = aX
		ao = aZ
		ap = a0
		aq = a1
		ar = a2
		as = a3
		goto k
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = d5
	if d5 != 0 {
		am = aW
		an = aX
		ao = aZ
		ap = a0
		aq = a1
		ar = a2
		as = a3
		goto k
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	am = aW
	an = aX
	ao = aZ
	ap = a0
	aq = a1
	ar = a2
	as = a3
	goto k
f:
	cg = *(*int32)(unsafe.Add(a, uint32(y)+4))
	e6 = m.G10
	e7 = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[32])))
	if cg == e6 {
		goto aq
	}
	e8 = m.G38
	if cg != e8 {
		goto ar
	}
aq:
	e9 = Fn2014(m, y, ch)
	a = m.M
	j = e9
as:
	if j != 0 {
		goto at
	}
	k = b
	l = 0
	n = 425
	o = f
	goto c
au:
	e1 = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[33])))
	e2 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	e3 = m.G25
	if e2 == e3 {
		K = aF
		goto av
	}
	cc = 0
	cd = Fn2002(m, aF, e1)
	a = m.M
	if cd == cc {
		k = b
		l = b9
		n = ca
		o = cc
		goto c
	}
	K = cd
av:
	e4 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[34])))
	aG = m.Env.PyUnicode_Concat(m, e5, K)
	a = m.M
	if aG != 0 {
		goto aw
	}
	L = 0
	aW = L
	aX = L
	aY = K
	aZ = L
	a0 = L
	a1 = 424
	a2 = L
	a3 = L
	goto L
M:
	eY = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[35])))
	cb = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cb {
		y = br
		h = bs
		S = bt
		f = bu
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cb + 1
	eZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[35])))
	y = br
	h = bs
	S = bt
	f = e0
	goto f
l:
	eW = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aE = b + 104
	if R == eW {
		br = aC
		bs = aD
		bt = aE
		goto M
	}
	eX = m.G1
	b9 = 0
	ca = 424
	aF = m.Env.PyObject_Repr(m, R)
	a = m.M
	if aF != 0 {
		goto au
	}
	k = b
	l = b9
	n = ca
	o = 0
	goto c
C:
	switch l2 + -2 {
	case 0:
		bo = bi
		goto N
	case 1:
		goto ax
	default:
		goto al
	}
D:
	eH = m.G1
	eI = Fn2001(m, l3, l1+l2<<2, b+64, b+88, l2, bj, eH+54100)
	a = m.M
	if eI < 0 {
		goto p
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if b0 != 0 {
		aA = b0
		goto ay
	}
	eJ = m.G5
	b1 = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < b1 {
		goto az
	}
	eK = m.G5
	*(*int32)(unsafe.Add(a, uint32(eK))) = b1 + 1
az:
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b2
	aA = b2
ay:
	if 1 < uint32(l2) {
		R = aA
		goto l
	}
	eL = *(*int32)(unsafe.Add(a, uint32(b+88+l2<<2)))
	if eL == 0 {
		ey = l2
		goto G
	}
	bn = l2 + 1
	if bn == 2 {
		R = aA
		goto l
	}
	eM = *(*int32)(unsafe.Add(a, uint32(b+88+bn<<2)))
	if eM == 0 {
		ey = bn
		goto G
	}
	R = aA
	goto l
E:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < bZ {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = bZ + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bm
	goto D
F:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bY {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = bY + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bl
	goto E
ak:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < bX {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = bX + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bk
	goto F
N:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < b4 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = b4 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	b5 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < b5 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = b5 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bq
	if bo != 0 {
		R = bo
		goto l
	}
	eN = m.G5
	b6 = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < b6 {
		goto aF
	}
	eO = m.G5
	*(*int32)(unsafe.Add(a, uint32(eO))) = b6 + 1
aF:
	eP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+92))
	br = eR
	bs = eQ
	bt = b + 104
	goto M
ax:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < b3 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = b3 + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aB
	bo = aB
	goto N
am:
	b7 = Q + 5039
	goto an
ao:
	b8 = 2
	goto ap
aw:
	ce = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ce {
		y = aC
		h = aD
		S = aE
		f = aG
		goto f
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cf
	if cf != 0 {
		y = aC
		h = aD
		S = aE
		f = aG
		goto f
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	y = aC
	h = aD
	S = aE
	f = aG
	goto f
ar:
	fa = m.Env.PyObject_GetItem(m, y, ch)
	a = m.M
	j = fa
	goto as
at:
	ci = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fb = m.G37
	if ci == fb {
		goto aH
	}
	fc = m.G32
	if ci != fc {
		goto aI
	}
aH:
	cj = *(*int32)(unsafe.Add(a, uint32(j)))
	if cj <= 1073741823 {
		goto aJ
	}
	aM = 0
	g = j
	T = 0
y:
	i = 0
	z = aM
aK:
	if T != 0 {
		goto aL
	}
	ff = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fg = m.G37
	cq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ff != fg {
		goto aM
	}
	if cq <= z {
		goto m
	}
	fh = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(fh+z<<2)))
	cr = *(*int32)(unsafe.Add(a, uint32(bx)))
	if cr < 1073741824 {
		bz = bx
		ct = cr
		goto O
	}
	bA = bx
P:
	r = bA
	df = z + 1
aN:
	if i == 0 {
		goto z
	}
	dg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dg {
		goto z
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dh
	if dh != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	di = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fI = m.G10
	fJ = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[36])))
	if di == fI {
		goto aO
	}
	fK = m.G38
	if di != fK {
		goto aP
	}
aO:
	fL = Fn2014(m, r, dj)
	a = m.M
	d = fL
aQ:
	if d != 0 {
		goto aR
	}
	d6 = r
	d7 = 426
	d8 = 0
	goto K
n:
	d2 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d2 {
		goto Q
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d3
	if d3 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
Q:
	if ah == 0 {
		am = af
		an = ag
		ao = ai
		ap = aj
		aq = ak
		ar = f
		as = al
		goto k
	}
	aW = af
	aX = ag
	aY = ah
	aZ = ai
	a0 = aj
	a1 = ak
	a2 = f
	a3 = al
	goto L
g:
	af = Y
	P = Z
	ag = 0
	ah = aa
	ai = ab
	aj = ac
	ak = ad
	al = ae
	goto n
R:
	if 1073741823 < bw {
		aM = aJ
		g = aK
		T = aL
		goto y
	}
	cp = bw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cp
	if cp != 0 {
		aM = aJ
		g = aK
		T = aL
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aM = aJ
	g = aK
	T = aL
	goto y
aI:
	cm = 425
	cn = 0
	aH = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if aH != 0 {
		goto aS
	}
	aI = 0
	Y = aI
	Z = j
	aa = aI
	ab = aI
	ac = cn
	ad = cm
	ae = aI
	goto g
aJ:
	ck = cj + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = ck
	cl = 0
	aJ = cl
	bw = ck
	aK = j
	aL = cl
	goto R
aS:
	fd = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	co = *(*int32)(unsafe.Add(a, uint32(fd)+112))
	if co == 0 {
		bv = 0
		Y = bv
		Z = j
		aa = bv
		ab = aH
		ac = cn
		ad = cm
		ae = bv
		goto g
	}
	fe = *(*int32)(unsafe.Add(a, uint32(j)))
	aJ = -1
	bw = fe
	aK = aH
	aL = co
	goto R
o:
	Y = 0
	Z = d
	aa = c
	ab = g
	ac = r
	ad = dm
	ae = aV
	goto g
aT:
	dW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dW {
		goto S
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dX
	if dX != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
S:
	dY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dY {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dY + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = r
	gJ = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	dZ = m.Env.PyObject_VectorcallMethod(m, gK, b+100, int32(-2147483645), int32(0))
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d0 {
		goto T
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d1
	if d1 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
T:
	if dZ == 0 {
		goto aV
	}
	at = dZ
	x = b
	au = r
	av = f
	goto H
m:
	cw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cw {
		goto U
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cx
	if cx != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
U:
	cy = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[38])))
	bB = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[39])))
	fm = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, fl, bB, fm)
	a = m.M
	if U == 0 {
		goto aW
	}
	cz = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cz {
		p = U
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cz + 1
	p = U
V:
	fq = m.G5
	if f != fq {
		q = f
		goto aX
	}
	fr = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[40])))
	q = fs
aX:
	cC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cC {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = cC + 1
aY:
	ft = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[41])))
	fu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(fu)+72))
	if cE == 0 {
		goto aZ
	}
	fv = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, h, cD)
	a = m.M
	A = fv
a0:
	bC = 430
	bD = 0
	if A != 0 {
		goto a1
	}
	bE = 0
	af = bE
	P = p
	ag = q
	ah = bD
	ai = bE
	aj = i
	ak = bC
	al = bE
	goto n
aL:
	cu = m.T0[T].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if cu != 0 {
		r = cu
		df = z
		goto aN
	}
	cv = m.Env.PyErr_Occurred(m)
	a = m.M
	if cv == 0 {
		goto m
	}
	fi = m.G27
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = Fn2017(m, cv, fj)
	a = m.M
	if fk != 0 {
		goto a2
	}
	d6 = i
	d7 = 425
	d8 = 0
	goto K
O:
	*(*int32)(unsafe.Add(a, uint32(bz))) = ct + 1
	bA = bz
	goto P
aM:
	if cq <= z {
		goto m
	}
	by = *(*int32)(unsafe.Add(a, uint32(g+16+z<<2)))
	cs = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cs {
		bA = by
		goto P
	}
	bz = by
	ct = cs
	goto O
a2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
aW:
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA == 0 {
		goto W
	}
	fn = m.G17
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = m.Env.PyErr_GivenExceptionMatches(m, cA, fo)
	a = m.M
	if fp != 0 {
		goto a3
	}
	k = b
	l = i
	n = 429
	o = f
	goto c
W:
	cB = Fn1962(m, bB)
	a = m.M
	if cB != 0 {
		p = cB
		goto V
	}
	k = b
	l = i
	n = 429
	o = f
	goto c
a3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
aZ:
	fw = m.Env.PyObject_GetAttr(m, h, cD)
	a = m.M
	A = fw
	goto a0
a1:
	fx = m.G1
	aN = m.Env.PyObject_Repr(m, A)
	a = m.M
	if aN == 0 {
		goto X
	}
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[33])))
	fz = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	fA = m.G25
	if fz == fA {
		v = aN
		goto a4
	}
	cF = Fn2002(m, aN, fy)
	a = m.M
	if cF == 0 {
		goto X
	}
	v = cF
a4:
	cG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cG {
		goto Y
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cH
	if cH != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Y:
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fC
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	cI = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	fD = *(*int32)(unsafe.Add(a, uint32(q)+8))
	fE = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cK = 25
	cL = 31
	cM = 2
	cN = 7
	N = Fn2039(m, b+64, 3, fD+fE+37, cJ<<(uint(cK)%32)>>(uint(cL)%32)+int32(uint32(cJ)>>(uint(cM)%32))&cN|(cI<<(uint(cK)%32)>>(uint(cL)%32)+int32(uint32(cI)>>(uint(cM)%32))&cN))
	a = m.M
	if N != 0 {
		goto a5
	}
	cO = 0
	af = cO
	P = p
	ag = q
	ah = bD
	ai = cO
	aj = i
	ak = bC
	al = v
	goto n
X:
	de = 0
	af = A
	P = p
	ag = q
	ah = bD
	ai = de
	aj = i
	ak = bC
	al = de
	goto n
a5:
	cP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cP {
		goto Z
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cQ
	if cQ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Z:
	cR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cR {
		goto aa
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cS
	if cS != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aa:
	fF = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fG = m.G22
	if fF == fG {
		goto a6
	}
	O = p
	B = 0
	cX = -2147483647
	cY = S
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	cZ = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fH
	C = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[44])))
	if C == 0 {
		goto a8
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = c0 + 1
a9:
	V = m.Env.PyObject_Vectorcall(m, O, cY, cX, C)
	a = m.M
	if B == 0 {
		goto A
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c1 {
		goto A
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c2
	if c2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	c3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c3 {
		goto ab
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c4
	if c4 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ab:
	c5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c5 {
		goto ac
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c6
	if c6 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ac:
	c7 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < c7 {
		goto ad
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = c8
	if c8 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ad:
	c9 = 429
	if V == 0 {
		k = b
		l = i
		n = c9
		o = f
		goto c
	}
	Fn2011(m, V)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < da {
		k = b
		l = i
		n = c9
		o = f
		goto c
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = db
	dc = 429
	if db == 0 {
		ei = b
		ej = i
		ek = dc
		el = f
		em = V
		goto I
	}
	k = b
	l = i
	n = dc
	o = f
	goto c
a6:
	bF = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cT {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cT + 1
ba:
	cU = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cU {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cU + 1
bb:
	cV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cV {
		goto ae
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cW
	if cW != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ae:
	O = bF
	B = bG
	cX = 2
	cY = b + 100
	goto a7
a8:
	dd = 0
	Y = N
	Z = O
	aa = B
	ab = dd
	ac = i
	ad = 429
	ae = dd
	goto g
aP:
	fM = m.Env.PyObject_GetItem(m, r, dj)
	a = m.M
	d = fM
	goto aQ
aR:
	fN = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[41])))
	fO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(fO)+72))
	if dl == 0 {
		goto bc
	}
	fP = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, h, dk)
	a = m.M
	c = fP
bd:
	dm = 426
	aO = 0
	if c != 0 {
		goto be
	}
	dn = 0
	Y = dn
	Z = d
	aa = dn
	ab = g
	ac = r
	ad = dm
	ae = aO
	goto g
bc:
	fQ = m.Env.PyObject_GetAttr(m, h, dk)
	a = m.M
	c = fQ
	goto bd
be:
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fR = m.G23
	if W != fR {
		goto bf
	}
	do = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fS = m.G23
	if do != fS {
		goto bg
	}
	gQ = *(*float64)(unsafe.Add(a, uint32(d)+8))
	gR = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_ne(gQ, gR) != 0 {
		goto a
	}
	e = 1
b:
	dS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dS {
		goto af
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dT
	if dT != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
af:
	dU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dU {
		goto ag
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dV
	if dV != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ag:
	if e == 0 {
		i = r
		z = df
		goto aK
	}
	goto aT
bh:
	gH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	gI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = base.B2i32(gH-gI == 0)
	goto b
d:
	dR = 0
	if w < dR {
		aV = dR
		goto o
	}
	e = w
	goto b
B:
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	w = bU
	goto d
e:
	u = m.Env.PyObject_RichCompare(m, d, c, int32(2))
	a = m.M
	if u == 0 {
		aV = aO
		goto o
	}
	gC = m.G12
	if u == gC {
		goto ah
	}
	gD = m.G11
	if u == gD {
		goto ah
	}
	gE = m.G5
	if u != gE {
		goto bi
	}
ah:
	gF = m.G12
	aU = base.B2i32(u == gF)
bj:
	dP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dP {
		w = aU
		goto d
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dQ
	if dQ != 0 {
		w = aU
		goto d
	}
	bU = aU
	bV = u
	goto B
a:
	e = 0
	goto b
bf:
	f0 = m.G24
	if W != f0 {
		goto bk
	}
	if d == c {
		e = 1
		goto b
	}
	dt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f1 = m.G24
	if dt != f1 {
		goto bl
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aQ != bI {
		goto bm
	}
	X = int32(uint32(aQ) >> 3)
bn:
	if X == 0 {
		e = 1
		goto b
	}
	if X == 1 {
		goto bh
	}
	dz = X << 2
	dA = 8
	bJ = d + dz + dA
	bK = c + dz + dA
	bL = X
bo:
	f2 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	f3 = *(*int32)(unsafe.Add(a, uint32(bK)))
	dB = f2 - f3
	if uint32(bL) < 2 {
		goto bp
	}
	dC = -4
	if dB == 0 {
		bJ = bJ + dC
		bK = bK + dC
		bL = bL + -1
		goto bo
	}
bp:
	e = base.B2i32(dB == 0)
	goto b
bg:
	fT = m.G24
	if do != fT {
		goto e
	}
	ay = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(bH) {
		goto bq
	}
	dp = 1
	fU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_ne(ay, base.F64_convert_i32_s(fU*(dp-bH&3))) != 0 {
		goto a
	}
	e = dp
	goto b
bq:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(ay)<<1) {
		goto a
	}
	dq = bH & 3
	if base.F64_ge(ay, float64(0)) == 0 {
		goto br
	}
	if 1 < uint32(dq) {
		goto a
	}
	if base.F64_lt(ay, float64(1.073741824e+09)) != 0 {
		goto a
	}
bs:
	s = m.Env.PyObject_RichCompare(m, d, c, int32(2))
	a = m.M
	if s == 0 {
		aV = aO
		goto o
	}
	fV = m.G12
	if s == fV {
		goto ai
	}
	fW = m.G11
	if s == fW {
		goto ai
	}
	fX = m.G5
	if s != fX {
		goto bt
	}
ai:
	fY = m.G12
	aP = base.B2i32(s == fY)
bu:
	dr = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dr {
		w = aP
		goto d
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ds
	if ds == 0 {
		bU = aP
		bV = s
		goto B
	}
	w = aP
	goto d
br:
	if dq == 0 {
		goto a
	}
	if base.F64_gt(ay, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto bs
bt:
	fZ = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	aP = fZ
	goto bu
bk:
	gb = m.G25
	if W != gb {
		goto bv
	}
	if d != c {
		goto bw
	}
	e = 1
	goto b
bl:
	f4 = m.G23
	if dt != f4 {
		goto e
	}
	az = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(bM) {
		goto bx
	}
	dD = 1
	f5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_ne(az, base.F64_convert_i32_s(f5*(dD-bM&3))) != 0 {
		goto a
	}
	e = dD
	goto b
bm:
	du = 3
	dv = aQ & du
	if dv != bI&du {
		e = 0
		goto b
	}
	dw = 0
	dx = 3
	dy = int32(uint32(aQ) >> (uint(dx) % 32))
	if base.B2i32(dy-int32(uint32(bI)>>(uint(dx)%32)) != dw)&base.B2i32(dv != 1) != 0 {
		e = dw
		goto b
	}
	X = dy
	goto bn
bx:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(az)<<1) {
		goto a
	}
	dE = bM & 3
	if base.F64_ge(az, float64(0)) == 0 {
		goto by
	}
	if 1 < uint32(dE) {
		goto a
	}
	if base.F64_lt(az, float64(1.073741824e+09)) != 0 {
		goto a
	}
bz:
	t = m.Env.PyObject_RichCompare(m, d, c, int32(2))
	a = m.M
	if t == 0 {
		aV = aO
		goto o
	}
	f6 = m.G12
	if t == f6 {
		goto aj
	}
	f7 = m.G11
	if t == f7 {
		goto aj
	}
	f8 = m.G5
	if t != f8 {
		goto bA
	}
aj:
	f9 = m.G12
	aR = base.B2i32(t == f9)
bB:
	dF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dF {
		w = aR
		goto d
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dG
	if dG == 0 {
		bU = aR
		bV = t
		goto B
	}
	w = aR
	goto d
by:
	if dE == 0 {
		goto a
	}
	if base.F64_gt(az, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto bz
bA:
	ga = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	aR = ga
	goto bB
bv:
	gf = m.G39
	if W != gf {
		goto bC
	}
	if d != c {
		goto bD
	}
	e = 1
	goto b
bw:
	gc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gd = m.G25
	if gc != gd {
		goto e
	}
	ge = m.Env.PyUnicode_Equal(m, d, c)
	a = m.M
	e = base.B2i32(ge != 0)
	goto b
bC:
	gr = m.G40
	if W != gr {
		goto e
	}
	bR = 1
	if d == c {
		e = bR
		goto b
	}
	dK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gs = m.G40
	if dK != gs {
		goto bE
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gt = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aS != gt {
		goto a
	}
	if aS == 0 {
		e = bR
		goto b
	}
	dL = *(*int32)(unsafe.Add(a, uint32(d)+20))
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(dL))))
	dM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(dM))))
	if gu != gv {
		goto a
	}
	bS = 1
	if aS == bS {
		e = bS
		goto b
	}
	gw = m.Env.Memcmp(m, dL, dM, aS)
	a = m.M
	if gw != 0 {
		goto a
	}
	e = bS
	goto b
bD:
	dH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gg = m.G39
	if dH != gg {
		goto bF
	}
	bN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bN != gh {
		goto a
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if gi != gj {
		goto a
	}
	bO = 1
	if bN == bO {
		e = bO
		goto b
	}
	dI = 16
	gk = m.Env.Memcmp(m, d+dI, c+dI, bN)
	a = m.M
	if gk != 0 {
		goto a
	}
	e = bO
	goto b
bF:
	gl = m.G40
	if dH != gl {
		goto e
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bP != gm {
		goto a
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(dJ))))
	if gn != gp {
		goto a
	}
	bQ = 1
	if bP == bQ {
		e = bQ
		goto b
	}
	gq = m.Env.Memcmp(m, d+16, dJ, bP)
	a = m.M
	if gq != 0 {
		goto a
	}
	e = bQ
	goto b
bE:
	gx = m.G39
	if dK != gx {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aT != gy {
		goto a
	}
	if aT == 0 {
		e = bR
		goto b
	}
	dN = *(*int32)(unsafe.Add(a, uint32(d)+20))
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(dN))))
	dO = c + 16
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(dO))))
	if gz != gA {
		goto a
	}
	bT = 1
	if aT == bT {
		e = bT
		goto b
	}
	gB = m.Env.Memcmp(m, dN, dO, aT)
	a = m.M
	if gB == 0 {
		e = bT
		goto b
	}
	goto a
bi:
	gG = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	aU = gG
	goto bj
aV:
	k = b
	l = r
	n = 432
	o = f
	goto c
}
func Fn2819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ew, b, bI, ex, ar, bJ, aU, bK, aV, bL, ey, ez, aW, bM, aX, bN int32
	var as, eA, eB, eC, eD, eE, bO, aY, aZ, bP, eF, bQ, bR, a0, H, I int32
	var eG, eH, eI, eJ, bS, eK, bT, bU, i, eL, bV, eM, eN, w, eO, bW int32
	var eP, bX, eQ, eR, q, a1, bY, bZ, eS, eT, eU, eV, b0, b1, b2, b3 int32
	var b4, b5, b6, eW, a2, eX, V, b7, b8, eY, eZ, e0, b9, x, e1, e2 int32
	var a3, a4, ca, cb, cc, cd, J, W, ce, cf, c, cg, ch, ci, cj, ck int32
	var cl, e3, a5, e4, X, cm, cn, e5, e6, e7, co, K, cp, cq, at, a6 int32
	var e8, e9, fa, cr, cs, fb, fc, L, ct, cu, cv, cw, fd, fe, s, cx int32
	var cy, ff, fg, fh, fi, cz, cA, cB, cC, cD, cE, d, cF, fj, fk, cG int32
	var cH, cI, au, av, fl, cJ, h, a7, aw, cK, r, f, fm, fn, cL, fo int32
	var a8, cM, a9, cN, ba, cO, bb, cP, cQ, fp, fq, fr, cR, cS, cT, cU int32
	var cV, fs, bc, ft, ax, cW, fu, fv, p, ay, bd, fw, fx, y, be, fy int32
	var cX, fz, cY, fA, fB, z, cZ, c0, c1, A, c2, c3, c4, fC, fD, fE int32
	var c5, fF, fG, fH, fI, fJ, bf, bg, c6, c7, c8, c9, bh, da, Y, db int32
	var dc, dd, de, df, dg, dh, di, dj, g, dk, dl, dm, N, dn, do, dp int32
	var fK, fL, fM, bi, fN, fO, fP, dq, e, O, dr, ds, dt, fQ, bj, fR int32
	var Z, du, dv, dw, fS, fT, fU, bk, fV, aa, bl, dx, fW, dy, fX, dz int32
	var fY, fZ, t, bm, dA, dB, dC, dD, f0, f1, f2, f3, u, dE, dF, f4 int32
	var f5, bn, bo, dG, dH, dI, dJ, P, ab, dK, dL, F, dM, dN, dO, dP int32
	var dQ, f6, bp, f7, f8, dR, dS, bq, br, bs, bt, bu, bv, bw, Q, R int32
	var S, bx, dT, dU, T, az, aA, aB, aC, aD, dV, dW, aE, aF, aG, aH int32
	var aI, ac, aJ, U, aK, aL, aM, aN, aO, dX, dY, by, bz, bA, bB, bC int32
	var bD, ad, ae, af, ag, ah, ai, aj, G, ak, dZ, d0, al, am, d1, an int32
	var d2, d3, d4, d5, d6, d7, d8, d9, ea, bE, eb, f9, ga, bF, ec, ed int32
	var ee, bG, bH, ef, j, k, l, n, o, eg, B, C, v, D, E, eh int32
	var ei, ej, ek, el, em, aP, en, eo, aQ, ep, eq, ao, aR, gb, gc, gd int32
	var aS, er, es, aT, et, eu, ev, ap, aq int32
	var ge int64
	_, _ = eC, gd
	ew = m.G0
	b = ew - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bI = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ex
	ge = *(*int64)(unsafe.Add(a, uint32(bI)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ge
	if l3 == 0 {
		goto B
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ar < 0 {
		goto d
	}
	if ar == 0 {
		goto B
	}
	bJ = l1 + l2<<2
	switch l2 {
	case 0:
		goto au
	case 1:
		goto C
	case 2:
		goto av
	default:
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = as + 64954
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = as + 21106
	eA = m.G13
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_Format(m, eB, as+104387, b)
	a = m.M
e:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aT == 0 {
		goto l
	}
	et = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < et {
		goto l
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eu
	if eu != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
l:
	ev = m.G1
	Fn2460(m, ev+64903, 1403, ev+2690)
	a = m.M
	ap = 0
	aq = b
f:
	m.G0 = aq + 80
	return ap
d:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aS == 0 {
		goto e
	}
	er = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < er {
		goto e
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = es
	if es != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aR + 64954
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aR + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aR + 21106
	gb = m.G13
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = m.Env.PyErr_Format(m, gc, aR+104387, b+32)
	a = m.M
	goto d
ax:
	ao = H + 2
	goto b
ay:
	ao = H + 3
	goto b
g:
	eK = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[47])))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	i = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(eL)+72))
	if bV == 0 {
		goto az
	}
	eM = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, i, bT)
	a = m.M
	w = eM
aA:
	if w != 0 {
		goto aB
	}
	bG = 0
	bH = 1405
D:
	ef = 0
	j = ef
	k = b
	l = ef
	n = bG
	o = bH
a:
	eg = m.G1
	Fn2460(m, eg+64903, o, eg+2690)
	a = m.M
	B = j
	C = 0
	v = k
	D = l
	E = n
h:
	if D == 0 {
		goto m
	}
	eh = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eh {
		goto m
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ei
	if ei != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	if B == 0 {
		goto n
	}
	ej = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ej {
		goto n
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ek
	if ek != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	if E == 0 {
		goto o
	}
	el = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < el {
		goto o
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = em
	if em != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
o:
	aP = *(*int32)(unsafe.Add(a, uint32(v)+56))
	if aP == 0 {
		goto p
	}
	en = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < en {
		goto p
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eo
	if eo != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
p:
	aQ = *(*int32)(unsafe.Add(a, uint32(v)+60))
	if aQ == 0 {
		ap = C
		aq = v
		goto f
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ep {
		ap = C
		aq = v
		goto f
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eq
	if eq != 0 {
		ap = C
		aq = v
		goto f
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	ap = C
	aq = v
	goto f
E:
	bO = (2 - l2) & 3
	if bO == 0 {
		a0 = l2
		goto aC
	}
	aY = l2
	aZ = b + 56 + l2<<2
	bP = bO
aD:
	eF = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if eF == 0 {
		ao = aY
		goto b
	}
	bQ = aY + 1
	bR = bP + -1
	if bR != 0 {
		aY = bQ
		aZ = aZ + 4
		bP = bR
		goto aD
	}
	a0 = bQ
aC:
	if uint32(l2+1) < 3 {
		goto g
	}
	H = a0
	I = b + 56 + a0<<2
aE:
	eG = *(*int32)(unsafe.Add(a, uint32(I)))
	if eG == 0 {
		ao = H
		goto b
	}
	eH = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if eH != 0 {
		goto aF
	}
	ao = H + 1
	goto b
au:
	eD = m.G1
	eE = Fn2662(m, l3, bJ, b+64, b+56, l2, ar, eD+64954)
	a = m.M
	if eE < 0 {
		goto d
	}
	goto E
B:
	if l2 != 2 {
		goto aw
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	bM = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bM {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bM + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bN {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bN + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aX
	goto g
C:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	bL = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bL {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bL + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aV
	ey = m.G1
	ez = Fn2662(m, l3, bJ, b+64, b+56, l2, ar, ey+64954)
	a = m.M
	if ez < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto E
av:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bK {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bK + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aU
	goto C
aF:
	eI = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if eI == 0 {
		goto ax
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(I+12)))
	if eJ == 0 {
		goto ay
	}
	bS = H + 4
	if bS != 2 {
		H = bS
		I = I + 16
		goto aE
	}
	goto g
az:
	eN = m.Env.PyObject_GetAttr(m, i, bT)
	a = m.M
	w = eN
	goto aA
aB:
	eO = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[48])))
	eP = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(eP)+72))
	if bX == 0 {
		goto aK
	}
	eQ = m.T0[bX].(func(*base.Module, int32, int32) int32)(m, w, bW)
	a = m.M
	q = eQ
aL:
	if q != 0 {
		goto aM
	}
	a1 = 0
	bq = w
	br = a1
	bs = a1
	bt = 1405
	bu = a1
F:
	T = bq
	az = br
	aA = bs
	aB = 0
	aC = bt
	aD = bu
q:
	dV = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dV {
		goto G
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dW
	if dW != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
G:
	aE = az
	aF = aA
	aG = aB
	aH = aC
	aI = aD
H:
	ac = 0
	if aE == ac {
		by = aF
		bz = aG
		bA = ac
		bB = aH
		bC = aI
		bD = ac
		goto aN
	}
	aJ = ac
	U = aE
	aK = aF
	aL = aG
	aM = ac
	aN = aH
	aO = aI
r:
	dX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dX {
		goto I
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dY
	if dY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
I:
	by = aK
	bz = aL
	bA = aM
	bB = aN
	bC = aO
	bD = aJ
aN:
	ad = 0
	if bC == ad {
		al = ad
		am = ad
		d1 = by
		an = bz
		d2 = bA
		d3 = bB
		d4 = bD
		goto aO
	}
	ae = ad
	af = ad
	ag = by
	ah = bz
	ai = bA
	aj = bB
	G = bC
	ak = bD
i:
	dZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dZ {
		goto J
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = d0
	if d0 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
J:
	al = ae
	am = af
	d1 = ag
	an = ah
	d2 = ai
	d3 = aj
	d4 = ak
aO:
	if an == 0 {
		goto s
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < d5 {
		goto s
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = d6
	if d6 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
s:
	if al == 0 {
		goto t
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < d7 {
		goto t
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = d8
	if d8 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
t:
	if am == 0 {
		goto u
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < d9 {
		goto u
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ea
	if ea != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
u:
	j = d4
	k = b
	l = d1
	n = d2
	o = d3
	goto a
aK:
	eR = m.Env.PyObject_GetAttr(m, w, bW)
	a = m.M
	q = eR
	goto aL
K:
	eb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eb {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = eb + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bU
	f9 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	bF = 0
	ec = m.Env.PyObject_VectorcallMethod(m, ga, b+64, int32(-2147483646), bF)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ed {
		goto L
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ee
	if ee != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	if ec == 0 {
		goto aQ
	}
	B = 0
	C = ec
	v = b
	D = bE
	E = bF
	goto h
M:
	bG = 0
	bH = 1406
	goto D
N:
	j = 0
	k = b
	l = c
	n = ck
	o = 1409
	goto a
j:
	bx = 1410
	dT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dT {
		T = h
		az = d
		aA = c
		aB = R
		aC = bx
		aD = S
		goto q
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dU
	if dU != 0 {
		T = h
		az = d
		aA = c
		aB = R
		aC = bx
		aD = S
		goto q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	T = h
	az = d
	aA = c
	aB = R
	aC = bx
	aD = S
	goto q
v:
	Q = bv
	R = 0
	S = bw
	goto j
O:
	bv = e
	bw = 0
	goto v
aM:
	bY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bY {
		goto P
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bZ
	if bZ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
P:
	eS = m.G12
	if q == eS {
		goto Q
	}
	eT = m.G11
	if q == eT {
		goto Q
	}
	eU = m.G5
	if q != eU {
		goto aR
	}
Q:
	eV = m.G12
	b3 = base.B2i32(q == eV)
aS:
	b4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b4 {
		goto R
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b5
	if b5 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
R:
	if b3 != 0 {
		bE = 0
		goto K
	}
	b6 = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[50])))
	a2 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[51])))
	eX = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, eW, a2, eX)
	a = m.M
	if V == 0 {
		goto aT
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b7 {
		x = V
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = b7 + 1
	x = V
S:
	e1 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	e2 = m.G22
	if e1 == e2 {
		goto aU
	}
	J = 0
	W = x
	ce = b + 68
	cf = -2147483647
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	c = Fn2447(m, W, ce, cf)
	a = m.M
	if J == 0 {
		goto w
	}
	cg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cg {
		goto w
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ch
	if ch != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
w:
	ci = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ci {
		goto T
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cj
	if cj != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
T:
	ck = 0
	if c != 0 {
		goto aW
	}
	bG = ck
	bH = 1406
	goto D
aR:
	b0 = 0
	b1 = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if b0 <= b1 {
		b3 = b1
		goto aS
	}
	b2 = 0
	aE = q
	aF = b0
	aG = b2
	aH = 1405
	aI = b2
	goto H
aT:
	b8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b8 == 0 {
		goto aX
	}
	eY = m.G17
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = m.Env.PyErr_GivenExceptionMatches(m, b8, eZ)
	a = m.M
	if e0 == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	b9 = Fn2463(m, a2)
	a = m.M
	if b9 == 0 {
		goto M
	}
	x = b9
	goto S
aU:
	a3 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ca {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = ca + 1
aY:
	cb = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cb {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cb + 1
aZ:
	cc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cc {
		goto U
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cd
	if cd != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
U:
	J = a4
	W = a3
	ce = b + 64
	cf = 2
	goto aV
aW:
	cl = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[50])))
	a5 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[52])))
	e4 = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, e3, a5, e4)
	a = m.M
	if X == 0 {
		goto a0
	}
	cm = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cm {
		K = X
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cm + 1
	K = X
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	cp = b + 68
	cq = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[53])))
	a6 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[54])))
	if a6 != e8 {
		goto a1
	}
	cr = 24
a2:
	cs = *(*int32)(unsafe.Add(a, uint32(at+cr)))
	if cs == 0 {
		goto W
	}
	fb = m.T0[cs].(func(*base.Module, int32, int32, int32, int32) int32)(m, at, cp, -2147483646, 0)
	a = m.M
	L = fb
a3:
	ct = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ct {
		goto X
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cu
	if cu != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
X:
	cv = 1409
	cw = 0
	if L != 0 {
		goto a4
	}
	j = 0
	k = b
	l = c
	n = cw
	o = cv
	goto a
a0:
	cn = m.Env.PyErr_Occurred(m)
	a = m.M
	if cn == 0 {
		goto a5
	}
	e5 = m.G17
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_GivenExceptionMatches(m, cn, e6)
	a = m.M
	if e7 == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a5:
	co = Fn2463(m, a5)
	a = m.M
	if co == 0 {
		goto N
	}
	K = co
	goto V
W:
	fc = m.Env.PyObject_VectorcallDict(m, at, cp, int32(-2147483646), int32(0))
	a = m.M
	L = fc
	goto a3
a1:
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+85)))
	if e9&8 == 0 {
		goto W
	}
	fa = *(*int32)(unsafe.Add(a, uint32(a6)+28))
	cr = fa
	goto a2
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	fd = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	s = Fn2447(m, fe, b+68, -2147483647)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cx {
		goto Y
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cy
	if cy != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Y:
	if s == 0 {
		j = 0
		k = b
		l = c
		n = cw
		o = cv
		goto a
	}
	ff = m.G12
	if s == ff {
		goto Z
	}
	fg = m.G11
	if s == fg {
		goto Z
	}
	fh = m.G5
	if s != fh {
		goto a6
	}
Z:
	fi = m.G12
	cB = base.B2i32(s == fi)
a7:
	cC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cC {
		goto aa
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cD
	if cD != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aa:
	if cB == 0 {
		bE = c
		goto K
	}
	cE = 0
	d = m.Env.PyList_New(m, cE)
	a = m.M
	if d != 0 {
		goto a8
	}
	j = 0
	k = b
	l = c
	n = cE
	o = 1410
	goto a
a6:
	cz = 0
	cA = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if cz <= cA {
		cB = cA
		goto a7
	}
	aE = s
	aF = c
	aG = 0
	aH = 1409
	aI = cz
	goto H
a8:
	cF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fj = m.G37
	if cF == fj {
		goto a9
	}
	fk = m.G32
	if cF != fk {
		goto ba
	}
a9:
	cG = 0
	cH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cH {
		h = c
		a7 = cG
		aw = cG
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cH + 1
	cI = 0
	h = c
	a7 = cI
	aw = cI
ab:
	cK = b + 68
	r = a7
	f = 0
c:
	if aw != 0 {
		goto bb
	}
	fm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fn = m.G37
	cL = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fm != fn {
		goto bc
	}
	if cL <= r {
		goto k
	}
	fo = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(fo+r<<2)))
	cM = *(*int32)(unsafe.Add(a, uint32(a8)))
	if cM < 1073741824 {
		ba = a8
		cO = cM
		goto ac
	}
	bb = a8
ad:
	e = bb
	O = r + 1
bd:
	if f == 0 {
		goto x
	}
	dr = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dr {
		goto x
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ds
	if ds != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	dt = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[50])))
	bj = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[56])))
	fR = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, fQ, bj, fR)
	a = m.M
	if Z == 0 {
		goto be
	}
	du = *(*int32)(unsafe.Add(a, uint32(Z)))
	if du < 1073741824 {
		goto bf
	}
	if e == Z {
		r = O
		f = e
		goto c
	}
ae:
	fW = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[57])))
	fX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(fX)+72))
	if dz == 0 {
		goto bg
	}
	fY = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, i, dy)
	a = m.M
	t = fY
bh:
	bm = 0
	if t == bm {
		bv = e
		bw = bm
		goto v
	}
	dA = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+52))
	dC = *(*int32)(unsafe.Add(a, uint32(dA)+56))
	if dC == 0 {
		goto af
	}
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	if dD == 0 {
		goto af
	}
	f0 = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, t, e)
	a = m.M
	u = f0
ag:
	if u == 0 {
		Q = e
		R = t
		S = bm
		goto j
	}
	dE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dE {
		goto ah
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dF
	if dF != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ah:
	f4 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	f5 = m.G22
	if f4 == f5 {
		goto bi
	}
	P = 0
	ab = u
	dK = -2147483646
	dL = cK
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	F = Fn2447(m, ab, dL, dK)
	a = m.M
	if P == 0 {
		goto y
	}
	dM = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dM {
		goto y
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dN
	if dN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
y:
	dO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dO {
		goto ai
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dP
	if dP != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ai:
	dQ = 0
	if F != 0 {
		goto bk
	}
	Q = e
	R = dQ
	S = 0
	goto j
ba:
	au = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if au == 0 {
		av = 0
		aJ = av
		U = d
		aK = c
		aL = av
		aM = av
		aN = 1410
		aO = av
		goto r
	}
	fl = *(*int32)(unsafe.Add(a, uint32(au)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(fl)+112))
	if cJ != 0 {
		h = au
		a7 = -1
		aw = cJ
		goto ab
	}
	bq = au
	br = d
	bs = c
	bt = 1410
	bu = 0
	goto F
z:
	dk = 1415
	dl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dl == -1 {
		j = d
		k = b
		l = c
		n = g
		o = dk
		goto a
	}
	dm = m.Env.PyObject_Size(m, c)
	a = m.M
	if dm == -1 {
		j = d
		k = b
		l = c
		n = g
		o = dk
		goto a
	}
	if dm <= dl {
		goto bl
	}
	N = m.Env.PyDict_New(m)
	a = m.M
	if N != 0 {
		goto bm
	}
	j = d
	k = b
	l = c
	n = g
	o = 1416
	goto a
aj:
	ae = z
	af = A
	ag = c
	ah = 0
	ai = dj
	aj = ay
	G = p
	ak = d
	goto i
bn:
	bq = h
	br = d
	bs = c
	bt = 1410
	bu = bc
	goto F
bo:
	fu = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[58])))
	p = Fn2441(m, fv)
	a = m.M
	if p != 0 {
		goto bp
	}
	j = d
	k = b
	l = c
	n = cV
	o = 1414
	goto a
bq:
	ft = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(ft)))
	cW = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cW {
		g = ax
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cW + 1
	g = ax
	goto z
br:
	bc = 0
	if f == bc {
		goto bn
	}
	bv = f
	bw = bc
	goto v
k:
	cR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cR {
		goto ak
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cS
	if cS != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ak:
	if f == 0 {
		goto A
	}
	cT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cT {
		goto A
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cU
	if cU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	cV = 0
	fs = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch fs + 1 {
	case 0:
		j = d
		k = b
		l = c
		n = cV
		o = 1411
		goto a
	default:
		goto bo
	case 2:
		goto bq
	}
bb:
	cP = m.T0[aw].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if cP != 0 {
		e = cP
		O = r
		goto bd
	}
	cQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cQ == 0 {
		goto k
	}
	fp = m.G27
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = Fn2484(m, cQ, fq)
	a = m.M
	if fr == 0 {
		goto br
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
ac:
	*(*int32)(unsafe.Add(a, uint32(ba))) = cO + 1
	bb = ba
	goto ad
bc:
	if cL <= r {
		goto k
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(h+16+r<<2)))
	cN = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cN {
		bb = a9
		goto ad
	}
	ba = a9
	cO = cN
	goto ac
bp:
	ay = 1414
	bd = 0
	fw = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[59])))
	y = Fn2441(m, fx)
	a = m.M
	if y == 0 {
		be = 0
		ae = be
		af = be
		ag = c
		ah = be
		ai = bd
		aj = ay
		G = p
		ak = d
		goto i
	}
	fy = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[60])))
	fz = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(fz)+72))
	if cY == 0 {
		goto bs
	}
	fA = m.T0[cY].(func(*base.Module, int32, int32) int32)(m, y, cX)
	a = m.M
	z = fA
bt:
	if z != 0 {
		goto bu
	}
	cZ = 0
	ae = cZ
	af = y
	ag = c
	ah = cZ
	ai = bd
	aj = ay
	G = p
	ak = d
	goto i
bs:
	fB = m.Env.PyObject_GetAttr(m, y, cX)
	a = m.M
	z = fB
	goto bt
bu:
	c0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c0 {
		goto al
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c1
	if c1 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
al:
	A = m.Env.PyDict_New(m)
	a = m.M
	if A == 0 {
		c2 = 0
		ae = z
		af = c2
		ag = c
		ah = c2
		ai = bd
		aj = ay
		G = p
		ak = d
		goto i
	}
	c3 = 0
	c4 = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[61])))
	fD = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[62])))
	fE = m.Env.PyDict_SetItem(m, A, fC, fD)
	a = m.M
	if fE < c3 {
		dj = c3
		goto aj
	}
	c5 = 0
	fF = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[63])))
	fH = m.Env.PyDict_SetItem(m, A, fG, d)
	a = m.M
	if fH < c5 {
		dj = c5
		goto aj
	}
	fI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fJ = m.G22
	if fI == fJ {
		goto bv
	}
	bh = 0
	da = -2147483646
	Y = p
	db = cK
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	dc = Fn2447(m, Y, db, da)
	a = m.M
	Fn2410(m, bh)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dd {
		goto am
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = de
	if de != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
am:
	df = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < df {
		goto an
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dg
	if dg != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
an:
	dh = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dh {
		goto ao
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = di
	if di != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ao:
	if dc != 0 {
		g = dc
		goto z
	}
	j = d
	k = b
	l = c
	n = 0
	o = 1414
	goto a
bv:
	bf = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(p)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < c6 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = c6 + 1
bx:
	c7 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < c7 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = c7 + 1
by:
	c8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c8 {
		goto ap
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c9
	if c9 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ap:
	bh = bg
	da = 3
	Y = bf
	db = b + 64
	goto bw
bl:
	dq = *(*int32)(unsafe.Add(a, uint32(g)))
	if dq <= 1073741823 {
		goto bz
	}
	B = d
	C = g
	v = b
	D = c
	E = g
	goto h
bm:
	dn = 0
	do = 1416
	dp = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[61])))
	fL = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[64])))
	fM = m.Env.PyDict_SetItem(m, N, fK, fL)
	a = m.M
	if !(dn <= fM) {
		aJ = d
		U = N
		aK = c
		aL = dn
		aM = g
		aN = do
		aO = 0
		goto r
	}
	bi = 0
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[65])))
	fP = m.Env.PyDict_SetItem(m, N, fO, g)
	a = m.M
	if fP < bi {
		aJ = d
		U = N
		aK = c
		aL = bi
		aM = g
		aN = do
		aO = bi
		goto r
	}
	B = d
	C = N
	v = b
	D = c
	E = g
	goto h
bz:
	*(*int32)(unsafe.Add(a, uint32(g))) = dq + 1
	B = d
	C = g
	v = b
	D = c
	E = g
	goto h
aq:
	if 1073741823 < bl {
		goto ar
	}
	dx = bl + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dx
	if dx != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	if e == aa {
		r = O
		f = e
		goto c
	}
	goto ae
be:
	dw = m.Env.PyErr_Occurred(m)
	a = m.M
	if dw == 0 {
		goto bA
	}
	fS = m.G17
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_GivenExceptionMatches(m, dw, fT)
	a = m.M
	if fU == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bA:
	bk = Fn2463(m, bj)
	a = m.M
	if bk == 0 {
		goto O
	}
	fV = *(*int32)(unsafe.Add(a, uint32(bk)))
	aa = bk
	bl = fV
	goto aq
bf:
	dv = du + 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dv
	aa = Z
	bl = dv
	goto aq
ar:
	if e == aa {
		r = O
		f = e
		goto c
	}
	goto ae
bg:
	fZ = m.Env.PyObject_GetAttr(m, i, dy)
	a = m.M
	t = fZ
	goto bh
af:
	if dB == 0 {
		goto bB
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	if f1 != 0 {
		f2 = Fn2464(m, t, e)
		a = m.M
		u = f2
		goto ag
	}
bB:
	f3 = Fn2465(m, t, e)
	a = m.M
	u = f3
	goto ag
bi:
	bn = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dG {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = dG + 1
bC:
	dH = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < dH {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = dH + 1
bD:
	dI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dI {
		goto as
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dJ
	if dJ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
as:
	P = bo
	ab = bn
	dK = 3
	dL = b + 64
	goto bj
bk:
	f6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(f6 <= bp) {
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = bp + 1
		f7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
		*(*int32)(unsafe.Add(a, uint32(f7+bp<<2))) = F
		r = O
		f = e
		goto c
	}
	f8 = m.Env.PyList_Append(m, d, F)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dR {
		goto at
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dS
	if dS != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
at:
	if f8 == 0 {
		r = O
		f = e
		goto c
	}
	Q = e
	R = dQ
	S = F
	goto j
aQ:
	j = 0
	k = b
	l = bE
	n = bF
	o = 1419
	goto a
}
func Fn5471(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bw, eb, b, ec, a0, a1, bx, ed, ee, D, aJ, ef, eg, eh, aK, by int32
	var i, a2, bz, bA, ei, a3, ej, S, bB, aL, ek, el, em, bC, bD, bE int32
	var en, eo, ep, bF, r, eq, bG, er, bH, es, et, s, a4, bI, bJ, eu int32
	var ev, a5, a6, bK, bL, bM, bN, bO, O, T, bP, c, bQ, bR, bS, bT int32
	var bU, bV, E, bW, ew, ex, ey, ez, U, eA, eB, a7, eC, eD, eE, eF int32
	var bX, t, eG, eH, eI, eJ, eK, a8, bY, bZ, b0, eL, eM, eN, b1, eO int32
	var a9, eP, V, b2, b3, eQ, eR, eS, b4, u, eT, b5, eU, b6, eV, eW int32
	var d, F, b7, b8, b9, eX, ba, eY, W, ca, cb, eZ, e0, e1, cc, g int32
	var cd, e2, bb, e3, X, ce, cf, e4, e5, e6, cg, G, ch, h, ci, cj int32
	var bc, e7, ck, cl, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, aM int32
	var fj, aN, bd, cm, e, cn, be, Y, Z, aO, fk, co, cp, cq, bf, fl int32
	var f, H, cr, cs, fm, aP, aQ, bg, v, bh, ct, fn, cu, cv, bi, fo int32
	var aa, bj, cw, fp, cx, cy, fq, cz, aR, aS, bk, cA, fr, cB, cC, fs int32
	var cD, ft, fu, fv, cE, cF, cG, cH, fw, fx, bl, bm, cI, cJ, cK, cL int32
	var P, cM, I, cN, cO, fy, J, cP, aT, cQ, cR, cS, cT, cU, cV, cW int32
	var cX, cY, cZ, c0, c1, c2, c3, fz, bn, fA, ab, c4, c5, fB, fC, fD int32
	var c6, w, fE, c7, fF, c8, fG, fH, j, c9, da, db, fI, dc, fJ, fK int32
	var fL, fM, fN, bo, bp, dd, de, df, dg, Q, dh, K, di, fO, fP, L int32
	var dj, ac, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, fQ, bq, fR int32
	var ad, dv, dw, fS, fT, fU, dx, x, fV, dy, fW, dz, fX, fY, y, dA int32
	var dB, fZ, f0, br, bs, dC, dD, dE, dF, R, ae, dG, dH, dI, dJ, dK int32
	var dL, dM, dN, dO, dP, dQ, dR, k, l, n, o, p, q, dS, dT, af int32
	var ag, ah, ai, aj, bt, ak, al, am, an, ao, ap, dU, dV, aq, ar, as int32
	var at, N, dW, dX, bu, au, av, aw, ax, ay, dY, dZ, az, aA, aB, aC int32
	var aU, aV, aW, aX, d0, d1, aD, aE, aY, d2, bv, aF, aG, aH, d3, d4 int32
	var z, A, d5, B, C, d6, d7, aZ, d8, d9, ea, aI int32
	var f1 int64
	_, _, _, _ = eh, em, ey, fL
	bw = 0
	eb = m.G0
	b = eb - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bw
	ec = m.G1
	f1 = *(*int64)(unsafe.Add(a, uint32(ec)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f1
	if l3 == bw {
		goto C
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a0 < 0 {
		goto c
	}
	if a0 == 0 {
		goto C
	}
	switch l2 {
	case 0:
		goto D
	case 1:
		goto ap
	default:
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aL + 58639
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aL + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aL + 104795
	ek = m.G13
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_Format(m, el, aL+104387, b+32)
	a = m.M
c:
	ea = m.G1
	Fn5325(m, ea+58463, 732, ea+878)
	a = m.M
	aI = 0
f:
	m.G0 = b + 112
	return aI
d:
	d6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d6 {
		goto E
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d7
	if d7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
E:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aZ == 0 {
		aI = B
		goto f
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < d8 {
		aI = B
		goto f
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = d9
	if d9 != 0 {
		aI = B
		goto f
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	aI = B
	goto f
a:
	d5 = m.G1
	Fn5325(m, d5+58463, z, d5+878)
	a = m.M
	B = 0
	C = A
	goto d
j:
	z = 734
	A = i
	goto a
k:
	eq = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[69])))
	er = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(er)+72))
	if bH == 0 {
		goto ar
	}
	es = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, r, bG)
	a = m.M
	s = es
as:
	if s != 0 {
		goto at
	}
	a4 = 0
	ak = a4
	al = r
	am = a4
	an = i
	ao = 734
	ap = a4
F:
	dU = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dU {
		aq = ak
		ar = am
		as = an
		at = ao
		N = ap
		goto l
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dV
	if dV != 0 {
		aq = ak
		ar = am
		as = an
		at = ao
		N = ap
		goto l
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	aq = ak
	ar = am
	as = an
	at = ao
	N = ap
l:
	if N == 0 {
		goto m
	}
	dW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dW {
		goto m
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dX
	if dX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
m:
	bu = 0
	if ar == bu {
		az = aq
		aA = bu
		aB = as
		aC = at
		goto n
	}
	au = aq
	av = bu
	aw = ar
	ax = as
	ay = at
G:
	dY = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dY {
		az = au
		aA = av
		aB = ax
		aC = ay
		goto n
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dZ
	if dZ != 0 {
		az = au
		aA = av
		aB = ax
		aC = ay
		goto n
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	az = au
	aA = av
	aB = ax
	aC = ay
n:
	if az == 0 {
		aD = aA
		aE = aB
		aY = aC
		goto o
	}
	aU = az
	aV = aA
	aW = aB
	aX = aC
au:
	d0 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < d0 {
		aD = aV
		aE = aW
		aY = aX
		goto o
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = d1
	if d1 != 0 {
		aD = aV
		aE = aW
		aY = aX
		goto o
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	aD = aV
	aE = aW
	aY = aX
o:
	d2 = m.G1
	Fn5325(m, d2+58463, aY, d2+878)
	a = m.M
	bv = 0
	if aD == bv {
		B = bv
		C = aE
		goto d
	}
	aF = aD
	aG = bv
	aH = aE
H:
	d3 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < d3 {
		B = aG
		C = aH
		goto d
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = d4
	if d4 != 0 {
		B = aG
		C = aH
		goto d
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	B = aG
	C = aH
	goto d
av:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto aw
	}
	en = m.G17
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = m.Env.PyErr_GivenExceptionMatches(m, bE, eo)
	a = m.M
	if ep == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	bF = Fn5328(m, a3)
	a = m.M
	if bF == 0 {
		goto j
	}
	r = bF
	goto k
ax:
	if D == 0 {
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bC {
		goto c
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bD
	if bD != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto c
p:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bz {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bz + 1
ay:
	bA = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[67])))
	a3 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[68])))
	ej = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, ei, a3, ej)
	a = m.M
	if S == 0 {
		goto av
	}
	bB = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bB {
		r = S
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bB + 1
	r = S
	goto k
C:
	if l2 != 1 {
		goto aq
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < by {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = by + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aK
	i = aK
	goto p
D:
	ed = m.G1
	ee = Fn5429(m, l3, l1+l2<<2, b+96, b+92, l2, a0, ed+58639)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ee < 0 {
		goto ax
	}
	if l2 != 0 {
		i = D
		goto p
	}
	if D != 0 {
		i = D
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aJ + 58639
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aJ + 104795
	ef = m.G13
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_Format(m, eg, aJ+104387, b+64)
	a = m.M
	goto c
ap:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bx = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bx {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bx + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a1
	goto D
ar:
	et = m.Env.PyObject_GetAttr(m, r, bG)
	a = m.M
	s = et
	goto as
at:
	bI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bI {
		goto I
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bJ
	if bJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
I:
	eu = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ev = m.G22
	if eu == ev {
		goto aB
	}
	bO = b + 100
	O = 0
	T = s
	bP = -2147483647
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = O
	c = Fn5318(m, T, bO, bP)
	a = m.M
	if O == 0 {
		goto q
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bQ {
		goto q
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bR
	if bR != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
q:
	bS = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bS {
		goto J
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bT
	if bT != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
J:
	if c == 0 {
		goto j
	}
	bU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bU {
		goto K
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bV
	if bV != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	E = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	if E != 0 {
		goto aD
	}
	bW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bW + 53263
	ew = m.G14
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_Format(m, ex, bW+50000, b)
	a = m.M
	z = 735
	A = c
	goto a
aB:
	a5 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bK {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bK + 1
aE:
	bL = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bL {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bL + 1
aF:
	bM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bM {
		goto L
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bN
	if bN != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
L:
	bO = b + 96
	O = a6
	T = a5
	bP = 2
	goto aC
aD:
	ez = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[70])))
	eA = m.G5
	if U != eA {
		goto aG
	}
	eB = m.G5
	if E != eB {
		goto g
	}
r:
	eL = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[71])))
	eN = m.Env.PyObject_IsInstance(m, c, eM)
	a = m.M
	switch eN + 1 {
	case 0:
		z = 735
		A = c
		goto a
	case 1:
		goto e
	default:
	}
	b1 = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[67])))
	a9 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[72])))
	eP = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, eO, a9, eP)
	a = m.M
	if V == 0 {
		goto aH
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b2 {
		u = V
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = b2 + 1
	u = V
M:
	eT = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[73])))
	eU = *(*int32)(unsafe.Add(a, uint32(u)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(eU)+72))
	if b6 == 0 {
		goto aI
	}
	eV = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, u, b5)
	a = m.M
	d = eV
aJ:
	F = 0
	if d != 0 {
		goto aK
	}
	dO = u
	dP = 0
	dQ = 736
aL:
	dR = 0
	k = dR
	l = dO
	n = dP
	o = dR
	p = dQ
	q = F
b:
	dS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dS {
		af = k
		ag = n
		ah = o
		ai = p
		aj = q
		goto s
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dT
	if dT != 0 {
		af = k
		ag = n
		ah = o
		ai = p
		aj = q
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	af = k
	ag = n
	ah = o
	ai = p
	aj = q
s:
	if ag == 0 {
		aq = af
		ar = ah
		as = c
		at = ai
		N = aj
		goto l
	}
	ak = af
	al = ag
	am = ah
	an = c
	ao = ai
	ap = aj
	goto F
N:
	bt = 0
	ak = bt
	al = d
	am = bt
	an = c
	ao = 737
	ap = bt
	goto F
O:
	dO = g
	dP = d
	dQ = 740
	goto aL
t:
	fE = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[74])))
	fF = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(fF)+72))
	if c8 == 0 {
		goto aM
	}
	fG = m.T0[c8].(func(*base.Module, int32, int32) int32)(m, w, c7)
	a = m.M
	j = fG
aN:
	if j != 0 {
		goto aO
	}
	c9 = 0
	au = c9
	av = c9
	aw = w
	ax = c
	ay = 745
	goto G
aP:
	k = f
	l = g
	n = P
	o = 0
	p = 736
	q = I
	goto b
e:
	c3 = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[67])))
	bn = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[68])))
	fA = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, fz, bn, fA)
	a = m.M
	if ab == 0 {
		goto aQ
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c4 {
		w = ab
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = c4 + 1
	w = ab
	goto t
P:
	if b0 == 0 {
		goto e
	}
	goto r
g:
	bX = 735
	t = m.Env.PyObject_RichCompare(m, E, U, int32(2))
	a = m.M
	if t == 0 {
		z = bX
		A = c
		goto a
	}
	eG = m.G12
	if t == eG {
		goto Q
	}
	eH = m.G11
	if t == eH {
		goto Q
	}
	eI = m.G5
	if t != eI {
		goto aR
	}
Q:
	eJ = m.G12
	a8 = base.B2i32(t == eJ)
aS:
	bY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bY {
		goto R
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bZ
	if bZ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
R:
	if a8 < 0 {
		z = bX
		A = c
		goto a
	}
	b0 = a8
	goto P
aG:
	a7 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	eC = m.G23
	if a7 == eC {
		goto g
	}
	eD = m.G24
	if a7 != eD {
		goto aT
	}
	if E == U {
		goto r
	}
	goto g
aT:
	eE = m.G25
	if a7 != eE {
		goto g
	}
	if E == U {
		goto r
	}
	eF = m.Env.PyUnicode_Equal(m, E, U)
	a = m.M
	b0 = base.B2i32(eF != 0)
	goto P
aR:
	eK = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	a8 = eK
	goto aS
aH:
	b3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b3 == 0 {
		goto S
	}
	eQ = m.G17
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = m.Env.PyErr_GivenExceptionMatches(m, b3, eR)
	a = m.M
	if eS != 0 {
		goto aU
	}
	z = 736
	A = c
	goto a
S:
	b4 = Fn5328(m, a9)
	a = m.M
	if b4 != 0 {
		u = b4
		goto M
	}
	z = 736
	A = c
	goto a
aU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
aI:
	eW = m.Env.PyObject_GetAttr(m, u, b5)
	a = m.M
	d = eW
	goto aJ
aK:
	b7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b7 {
		goto T
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b8
	if b8 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
T:
	b9 = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[67])))
	ba = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[75])))
	eY = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, eX, ba, eY)
	a = m.M
	if W == 0 {
		goto aV
	}
	ca = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ca {
		g = W
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ca + 1
	g = W
U:
	cd = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[67])))
	bb = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[76])))
	e3 = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, e2, bb, e3)
	a = m.M
	if X == 0 {
		goto aW
	}
	ce = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ce {
		G = X
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ce + 1
	G = X
V:
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	ch = 740
	h = Fn5318(m, G, b+96|4, -2147483648)
	a = m.M
	if h != 0 {
		goto aX
	}
	k = 0
	l = g
	n = d
	o = G
	p = ch
	q = F
	goto b
aV:
	cb = m.Env.PyErr_Occurred(m)
	a = m.M
	if cb == 0 {
		goto aY
	}
	eZ = m.G17
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_GivenExceptionMatches(m, cb, e0)
	a = m.M
	if e1 == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	cc = Fn5328(m, ba)
	a = m.M
	if cc == 0 {
		goto N
	}
	g = cc
	goto U
aW:
	cf = m.Env.PyErr_Occurred(m)
	a = m.M
	if cf == 0 {
		goto aZ
	}
	e4 = m.G17
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = m.Env.PyErr_GivenExceptionMatches(m, cf, e5)
	a = m.M
	if e6 == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	cg = Fn5328(m, bb)
	a = m.M
	if cg == 0 {
		goto O
	}
	G = cg
	goto V
aX:
	ci = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ci {
		goto W
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cj
	if cj != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
W:
	bc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e7 = m.G25
	if bc != e7 {
		goto a0
	}
	ck = *(*int32)(unsafe.Add(a, uint32(h)))
	if ck <= 1073741823 {
		goto a1
	}
	e = h
u:
	cn = *(*int32)(unsafe.Add(a, uint32(e)+16))
	be = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[77])))
	Z = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[78])))
	aO = 739
	fk = *(*int32)(unsafe.Add(a, uint32(e)+8))
	co = fk + 214
	cp = cn<<25>>31 + int32(uint32(cn)>>2)&7
	cq = 4
	if cp < cq {
		goto a2
	}
	bf = cq
a3:
	fl = *(*int32)(unsafe.Add(a, uint32(be+403792+bf<<2)))
	f = m.Env.PyUnicode_New(m, co, fl)
	a = m.M
	if f != 0 {
		goto a4
	}
	k = 0
	l = g
	n = d
	o = e
	p = aO
	q = F
	goto b
X:
	if 1073741823 < bd {
		e = aN
		goto u
	}
	cm = bd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cm
	if cm != 0 {
		e = aN
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = aN
	goto u
a0:
	e8 = m.G24
	if bc != e8 {
		goto a5
	}
	e9 = m.G24
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+44))
	fb = m.T0[fa].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	aM = fb
Y:
	if aM != 0 {
		goto a6
	}
	k = h
	l = g
	n = d
	o = 0
	p = ch
	q = F
	goto b
a1:
	cl = ck + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = cl
	aN = h
	bd = cl
	goto X
a5:
	fc = m.G23
	if bc == fc {
		fd = m.G23
		fe = *(*int32)(unsafe.Add(a, uint32(fd)+44))
		ff = m.T0[fe].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		aM = ff
		goto Y
	}
	fg = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[79])))
	fi = m.Env.PyObject_Format(m, h, fh)
	a = m.M
	aM = fi
	goto Y
a6:
	fj = *(*int32)(unsafe.Add(a, uint32(h)))
	aN = aM
	bd = fj
	goto X
a4:
	H = bf >> 1
	cr = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if cr&32 == 0 {
		goto a7
	}
	if cr&64 != 0 {
		goto a8
	}
	cs = 28
a9:
	aP = f + cs
ba:
	aQ = int32(base.Ui32(int32(2147483647)) >> (uint(H) % 32))
	if aQ < co {
		goto h
	}
	bg = int32(1) << (uint(H) % 32)
	v = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if v == 0 {
		goto v
	}
	if aQ < v {
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	if bh&32 == 0 {
		goto bb
	}
	if bh&64 != 0 {
		goto bc
	}
	ct = 28
bd:
	cu = Z + ct
be:
	if int32(uint32(bh)>>2)&7 != bg {
		goto bf
	}
	cv = v << (uint(H) % 32)
	if cv == 0 {
		goto v
	}
	base.MemoryCopy(m, aP, cu, cv)
v:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aa == 0 {
		aR = v
		goto Z
	}
	if aQ-aa < v {
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if bj&32 == 0 {
		goto bg
	}
	if bj&64 != 0 {
		goto bh
	}
	cw = 28
bi:
	cx = e + cw
bj:
	if int32(uint32(bj)>>2)&7 == bg {
		goto bk
	}
	cy = 0
	fq = m.Env.PyUnicode_CopyCharacters(m, f, v, e, cy, aa)
	a = m.M
	if cy <= fq {
		goto w
	}
x:
	cE = *(*int32)(unsafe.Add(a, uint32(f)))
	if cE <= 1073741823 {
		goto bl
	}
	k = 0
	l = g
	n = d
	o = e
	p = aO
	q = F
	goto b
a2:
	bf = cp
	goto a3
a7:
	fm = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aP = fm
	goto ba
a8:
	cs = 20
	goto a9
i:
	cG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cG {
		goto aa
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cH
	if cH != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aa:
	fw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fx = m.G22
	if fw == fx {
		goto bm
	}
	P = d
	cM = b + 96 | 4
	I = 0
	cN = -2147483648
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	cO = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fy
	J = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[81])))
	if J == 0 {
		goto aP
	}
	cP = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cP {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cP + 1
bo:
	aT = m.Env.PyObject_Vectorcall(m, P, cM, cN, J)
	a = m.M
	if I == 0 {
		goto y
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cQ {
		goto y
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cR
	if cR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
y:
	cS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cS {
		goto ab
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cT
	if cT != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ab:
	cU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cU {
		goto ac
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cV
	if cV != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ac:
	cW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cW {
		goto ad
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cX
	if cX != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ad:
	cY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cY {
		goto ae
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cZ
	if cZ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ae:
	if aT != 0 {
		goto bp
	}
	c0 = m.G1
	Fn5325(m, c0+58463, 736, c0+878)
	a = m.M
	B = 0
	C = c
	goto d
h:
	ft = m.G1
	fu = m.G36
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	m.Env.PyErr_SetString(m, fv, ft+43593)
	a = m.M
	goto x
bb:
	fn = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	cu = fn
	goto be
bc:
	ct = 20
	goto bd
bf:
	bi = 0
	fo = m.Env.PyUnicode_CopyCharacters(m, f, bi, Z, bi, v)
	a = m.M
	if fo < bi {
		goto x
	}
	goto v
Z:
	aS = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if aS == 0 {
		goto i
	}
	if aQ-aS < aR {
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if bk&32 == 0 {
		goto bq
	}
	if bk&64 != 0 {
		goto br
	}
	cA = 28
bs:
	cB = Y + cA
bt:
	if int32(uint32(bk)>>2)&7 == bg {
		goto bu
	}
	cC = 0
	fs = m.Env.PyUnicode_CopyCharacters(m, f, aR, Y, cC, aS)
	a = m.M
	if fs < cC {
		goto x
	}
	goto i
bg:
	fp = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cx = fp
	goto bj
bh:
	cw = 20
	goto bi
w:
	aR = aa + v
	goto Z
bk:
	cz = aa << (uint(H) % 32)
	if cz == 0 {
		goto w
	}
	base.MemoryCopy(m, int32(int64(aP)+int64(v<<(uint(H)%32))), cx, cz)
	goto w
bq:
	fr = *(*int32)(unsafe.Add(a, uint32(Y)+28))
	cB = fr
	goto bt
br:
	cA = 20
	goto bs
bu:
	cD = aS << (uint(H) % 32)
	if cD == 0 {
		goto i
	}
	base.MemoryCopy(m, int32(int64(aP)+int64(aR<<(uint(H)%32))), cB, cD)
	goto i
bl:
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cF
	if cF != 0 {
		k = 0
		l = g
		n = d
		o = e
		p = aO
		q = F
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	k = 0
	l = g
	n = d
	o = e
	p = aO
	q = F
	goto b
bm:
	bl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cI {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cI + 1
bv:
	cJ = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cJ {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cJ + 1
bw:
	cK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cK {
		goto af
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cL
	if cL != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
af:
	P = bl
	cM = b + 96
	I = bm
	cN = 1
	goto bn
bp:
	c1 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < c1 {
		goto e
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = c2
	if c2 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	goto e
aQ:
	c5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c5 == 0 {
		goto ag
	}
	fB = m.G17
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = m.Env.PyErr_GivenExceptionMatches(m, c5, fC)
	a = m.M
	if fD != 0 {
		goto bx
	}
	z = 745
	A = c
	goto a
ag:
	c6 = Fn5328(m, bn)
	a = m.M
	if c6 != 0 {
		w = c6
		goto t
	}
	z = 745
	A = c
	goto a
bx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
aM:
	fH = m.Env.PyObject_GetAttr(m, w, c7)
	a = m.M
	j = fH
	goto aN
aO:
	da = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < da {
		goto ah
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = db
	if db != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ah:
	fI = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	if fI == 0 {
		dc = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = dc + 53263
		fJ = m.G14
		fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
		fL = m.Env.PyErr_Format(m, fK, dc+50000, b+16)
		a = m.M
		aU = j
		aV = 0
		aW = c
		aX = 745
		goto au
	}
	fM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fN = m.G22
	if fM == fN {
		goto by
	}
	Q = j
	dh = b + 100
	K = 0
	di = -2147483648
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	fO = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fO
	fP = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[82])))
	if L == 0 {
		dr = Q
		ds = K
		goto bA
	}
	dj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dj {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = dj + 1
bB:
	ac = m.Env.PyObject_Vectorcall(m, Q, dh, di, L)
	a = m.M
	if K == 0 {
		goto z
	}
	dk = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dk {
		goto z
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dl
	if dl != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
z:
	dm = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dm {
		goto ai
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dn
	if dn != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ai:
	do = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < do {
		goto aj
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dp
	if dp != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aj:
	if ac != 0 {
		goto bC
	}
	dq = 0
	dr = dq
	ds = dq
bA:
	dt = 0
	af = dr
	ag = ds
	ah = dt
	ai = 745
	aj = dt
	goto s
by:
	bo = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < dd {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = dd + 1
bD:
	de = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < de {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = de + 1
bE:
	df = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < df {
		goto ak
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dg
	if dg != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ak:
	Q = bo
	dh = b + 96
	K = bp
	di = 1
	goto bz
bC:
	du = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[67])))
	bq = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[68])))
	fR = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, fQ, bq, fR)
	a = m.M
	if ad == 0 {
		goto bF
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dv {
		x = ad
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = dv + 1
	x = ad
al:
	fV = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[83])))
	fW = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(fW)+72))
	if dz == 0 {
		goto bG
	}
	fX = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, x, dy)
	a = m.M
	y = fX
bH:
	if y != 0 {
		goto bI
	}
	au = 0
	av = ac
	aw = x
	ax = c
	ay = 746
	goto G
A:
	dN = m.G1
	Fn5325(m, dN+58463, 746, dN+878)
	a = m.M
	aF = ac
	aG = 0
	aH = c
	goto H
bF:
	dw = m.Env.PyErr_Occurred(m)
	a = m.M
	if dw == 0 {
		goto bJ
	}
	fS = m.G17
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_GivenExceptionMatches(m, dw, fT)
	a = m.M
	if fU == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bJ:
	dx = Fn5328(m, bq)
	a = m.M
	if dx == 0 {
		goto A
	}
	x = dx
	goto al
bG:
	fY = m.Env.PyObject_GetAttr(m, x, dy)
	a = m.M
	y = fY
	goto bH
bI:
	dA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dA {
		goto am
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dB
	if dB != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
am:
	fZ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	f0 = m.G22
	if fZ == f0 {
		goto bK
	}
	R = 0
	ae = y
	dG = b + 100
	dH = -2147483646
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	dI = Fn5318(m, ae, dG, dH)
	a = m.M
	if R == 0 {
		goto B
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dJ {
		goto B
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dK
	if dK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
B:
	dL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dL {
		goto an
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dM
	if dM != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
an:
	if dI != 0 {
		aF = ac
		aG = dI
		aH = c
		goto H
	}
	goto A
bK:
	br = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dC {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = dC + 1
bM:
	dD = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < dD {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = dD + 1
bN:
	dE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dE {
		goto ao
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dF
	if dF != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ao:
	R = bs
	ae = br
	dG = b + 96
	dH = 3
	goto bL
}
func Fn5684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bs, dV, b, dW, aG, aH, bt, dX, dY, w, ai, dZ, d0, d1, aj, bu int32
	var G, n, f, ak, d2, d3, d4, bv, bw, aI, bx, d5, aJ, d6, N, by int32
	var bz, d7, d8, d9, bA, i, bB, ea, aK, eb, O, bC, bD, ec, ed, ee int32
	var bE, aL, bF, bG, ef, eg, al, aM, bH, bI, bJ, bK, bL, bM, bN, P int32
	var eh, am, bO, bP, aN, bQ, bR, bS, bT, an, ei, ej, ek, Q, bU, bV int32
	var bW, c, aO, bX, bY, bZ, aP, b0, b1, el, aQ, R, o, aR, em, e int32
	var b2, b3, b4, b5, en, b6, eo, b7, ep, eq, H, b8, er, b9, es, ca int32
	var et, eu, cb, aS, ev, ew, ex, ey, cc, aT, g, aU, cd, ce, aV, ez int32
	var cf, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, ao, cg, ch, eL int32
	var eM, h, aW, ci, cj, ck, cl, cm, cn, S, eN, aX, x, eO, co, aY int32
	var cp, aZ, cq, eP, y, z, A, eQ, eR, eS, cr, eT, eU, B, eV, cs int32
	var ct, cu, cv, cw, cx, cy, cz, cA, eW, a0, eX, eY, eZ, e0, cB, a1 int32
	var cC, e1, r, ap, e2, e3, s, e4, cD, e5, cE, e6, e7, p, cF, cG int32
	var e8, e9, a2, a3, cH, cI, cJ, cK, cL, a4, T, cM, fa, fb, j, cN int32
	var cO, aq, fc, fd, fe, ff, cP, cQ, cR, cS, cT, cU, fg, a5, ar, fh int32
	var fi, fj, cV, q, fk, cW, a6, fl, cX, fm, fn, d, a7, fo, cY, cZ int32
	var fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, as, c0, fA, a8, at int32
	var c1, k, au, fB, fC, fD, fE, c2, av, fF, fG, fH, c3, a9, ba, bb int32
	var c4, U, c5, c6, c7, c8, c9, fI, fJ, V, da, db, aw, W, dc, dd int32
	var I, J, bc, de, df, bd, dg, dh, be, di, dj, dk, fK, fL, fM, bf int32
	var bg, bh, dl, dm, dn, bi, bj, X, Y, Z, aa, ab, ax, K, do, dp int32
	var fN, fO, fP, fQ, fR, fS, L, dq, bk, bl, dr, ds, dt, du, dv, ac int32
	var ad, ae, af, ag, ay, dw, dx, dy, dz, dA, bm, t, u, v, C, l int32
	var az, dB, dC, dD, dE, aA, dF, dG, dH, fT, dI, dJ, dK, bn, dL, dM int32
	var bo, bp, bq, br, aB, aC, aD, aE, dN, dO, D, E, F, dP, dQ, dR int32
	var dS, aF, dT, dU, ah int32
	var fU int64
	_, _ = d1, d4
	bs = 0
	dV = m.G0
	b = dV - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bs
	dW = m.G1
	fU = *(*int64)(unsafe.Add(a, uint32(dW)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fU
	if l3 == bs {
		goto x
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aG < 0 {
		goto b
	}
	if aG == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto an
	default:
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 55001
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak + 104795
	d2 = m.G13
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_Format(m, d3, ak+104387, b)
	a = m.M
b:
	dy = m.G1
	Fn5516(m, dy+54961, 328, dy+2659)
	a = m.M
	ah = 0
e:
	m.G0 = b + 144
	return ah
f:
	if D == 0 {
		goto i
	}
	dP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dP {
		goto i
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dQ
	if dQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	if E == 0 {
		goto j
	}
	dR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dR {
		goto j
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dS
	if dS != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aF == 0 {
		ah = F
		goto e
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dT {
		ah = F
		goto e
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dU
	if dU != 0 {
		ah = F
		goto e
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	ah = F
	goto e
z:
	dN = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dN {
		D = aB
		E = aC
		F = aE
		goto f
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dO
	if dO != 0 {
		D = aB
		E = aC
		F = aE
		goto f
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	D = aB
	E = aC
	F = aE
	goto f
A:
	if bq == 0 {
		D = bo
		E = bp
		F = br
		goto f
	}
	aB = bo
	aC = bp
	aD = bq
	aE = br
	goto z
B:
	if 1073741823 < bn {
		goto C
	}
	dM = bn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dM
	if dM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	bo = dI
	bp = dJ
	bq = dL
	br = dK
	goto A
a:
	az = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if az == 0 {
		goto k
	}
	dB = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dB {
		goto k
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dC
	if dC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
k:
	if l == 0 {
		goto l
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dD {
		goto l
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dE
	if dE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aA == 0 {
		goto m
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dF {
		goto m
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dG
	if dG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
m:
	dH = m.G1
	Fn5516(m, dH+54961, C, dH+2659)
	a = m.M
	if f != 0 {
		goto ap
	}
	bo = t
	bp = u
	bq = v
	br = 0
	goto A
D:
	bm = 0
	t = bm
	u = bm
	v = dz
	C = dA
	l = bm
	goto a
aq:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aI
	bx = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[85])))
	aJ = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[86])))
	d6 = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, d5, aJ, d6)
	a = m.M
	if N == aI {
		goto ar
	}
	by = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < by {
		i = N
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = by + 1
	i = N
E:
	bB = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[85])))
	aK = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[87])))
	eb = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, ea, aK, eb)
	a = m.M
	if O == 0 {
		goto as
	}
	bC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bC {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bC + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = O
	bG = O
au:
	ef = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eg = m.G22
	if ef == eg {
		goto av
	}
	bL = b + 100
	bM = 0
	bN = -2147483647
	P = i
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bM
	eh = Fn5509(m, P, bL, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eh
	am = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if am == 0 {
		goto n
	}
	bO = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bO {
		goto n
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = bP
	if bP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bQ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bQ {
		goto F
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = bR
	if bR != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	bS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bS {
		goto G
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bT
	if bT != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
G:
	an = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if an != 0 {
		goto ax
	}
	dz = 0
	dA = 340
	goto D
ay:
	if w == 0 {
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bv {
		goto b
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bw
	if bw != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto b
o:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	f = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
	if f != 0 {
		goto aq
	}
	dz = n
	dA = 339
	goto D
x:
	if l2 != 1 {
		goto ao
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bu {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bu + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	G = aj
	goto o
y:
	dX = m.G1
	dY = Fn5653(m, l3, l1+l2<<2, b+96, b+60, l2, aG, dX+55001)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dY < 0 {
		goto ay
	}
	if l2 != 0 {
		G = w
		goto o
	}
	if w != 0 {
		G = w
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai + 55001
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ai + 104795
	dZ = m.G13
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_Format(m, d0, ai+104387, b+32)
	a = m.M
	goto b
an:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bt {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bt + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	goto y
H:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ay == 0 {
		t = ac
		u = ad
		v = ae
		C = af
		l = ag
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dw {
		t = ac
		u = ad
		v = ae
		C = af
		l = ag
		goto a
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dx
	if dx != 0 {
		t = ac
		u = ad
		v = ae
		C = af
		l = ag
		goto a
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	t = ac
	u = ad
	v = ae
	C = af
	l = ag
	goto a
I:
	dv = 0
	ac = dv
	ad = ds
	ae = dv
	af = dt
	ag = du
	goto H
p:
	dr = 0
	ds = dr
	dt = 340
	du = dr
	goto I
ar:
	bz = m.Env.PyErr_Occurred(m)
	a = m.M
	if bz == 0 {
		goto aB
	}
	d7 = m.G17
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_GivenExceptionMatches(m, bz, d8)
	a = m.M
	if d9 == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	bA = Fn5519(m, aJ)
	a = m.M
	if bA == 0 {
		goto p
	}
	i = bA
	goto E
as:
	bD = m.Env.PyErr_Occurred(m)
	a = m.M
	if bD == 0 {
		goto J
	}
	ec = m.G17
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_GivenExceptionMatches(m, bD, ed)
	a = m.M
	if ee != 0 {
		goto aC
	}
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bE
	bF = bE
aD:
	ds = bF
	dt = 340
	du = i
	goto I
J:
	aL = Fn5519(m, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aL
	if aL != 0 {
		bG = aL
		goto au
	}
	bF = 0
	goto aD
aC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
av:
	al = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = al
	aM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bH {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bH + 1
aE:
	bI = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bI {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bI + 1
aF:
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bJ {
		goto K
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bK
	if bK != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	bL = b + 96
	bM = al
	bN = 2
	P = aM
	goto aw
ax:
	ei = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ej = m.G37
	if ei != ej {
		bV = an
		goto L
	}
	ek = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, an)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ek == 0 {
		bV = Q
		goto L
	}
	bU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bU {
		c = Q
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bU + 1
	c = Q
M:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bX = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bX {
		goto N
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = bY
	if bY != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
N:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bZ
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		b1 = aP
		goto aG
	}
	b0 = aP + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = b0
	b1 = b0
aG:
	el = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if el < 1 {
		bf = 0
		bg = b1
		bh = bZ
		goto O
	}
	aQ = 0
	R = aQ
	o = aQ
	aR = aQ
aH:
	em = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(em+aR<<2)))
	b2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b2 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b2 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e
	if R == 0 {
		goto q
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b3 {
		goto q
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b4
	if b4 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
q:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b5
	en = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[88])))
	eo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(eo)+72))
	if b7 == b5 {
		goto aJ
	}
	ep = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, e, b6)
	a = m.M
	H = ep
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = H
	b8 = 342
	if H != 0 {
		goto aL
	}
	t = e
	u = o
	v = c
	C = b8
	l = c
	goto a
L:
	bW = m.Env.PySequence_List(m, bV)
	a = m.M
	if bW == 0 {
		goto p
	}
	c = bW
	goto M
r:
	ac = e
	ad = bk
	ae = c
	af = bl
	ag = c
	goto H
P:
	Fn5689(m, S, z, y, A)
	a = m.M
	bk = h
	bl = dq
	goto r
c:
	ax = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	Fn5484(m, ab)
	a = m.M
	Fn5484(m, X)
	a = m.M
	Fn5484(m, aa)
	a = m.M
	Fn5484(m, Y)
	a = m.M
	Fn5690(m, ax, b+80, b+76, b+72)
	a = m.M
	Fn5668(m, ax, b+92, b+88, b+84)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < do {
		goto Q
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dp
	if dp != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Q:
	fN = *(*int32)(unsafe.Add(a, uint32(b)+80))
	fO = *(*int32)(unsafe.Add(a, uint32(b)+76))
	fP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn5689(m, ax, fN, fO, fP)
	a = m.M
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fR = *(*int32)(unsafe.Add(a, uint32(b)+88))
	fS = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn5541(m, ax, fQ, fR, fS)
	a = m.M
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	dq = Z
	goto P
s:
	bj = 0
	X = bj
	Y = bj
	Z = bi
	aa = bj
	ab = aq
	goto c
O:
	if 1073741823 < bg {
		goto R
	}
	dl = bg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dl
	if dl != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	dm = *(*int32)(unsafe.Add(a, uint32(f)))
	if dm <= 1073741823 {
		goto aM
	}
	aB = bf
	aC = bh
	aD = c
	aE = f
	goto z
aN:
	fM = *(*int32)(unsafe.Add(a, uint32(c)))
	bf = e
	bg = fM
	bh = h
	goto O
aJ:
	eq = m.Env.PyObject_GetAttr(m, e, b6)
	a = m.M
	H = eq
	goto aK
aL:
	er = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[89])))
	es = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(es)+64))
	if ca == 0 {
		goto aO
	}
	et = m.G1
	eu = m.Env.Py_EnterRecursiveCall(m, et+8445)
	a = m.M
	if eu != 0 {
		goto t
	}
	cb = 0
	aS = m.T0[ca].(func(*base.Module, int32, int32, int32) int32)(m, H, b9, cb)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aS == cb {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aS
	g = aS
aQ:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+140))
	cd = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cd {
		goto S
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ce
	if ce != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	aV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ez = m.G25
	if aV != ez {
		goto aR
	}
	cf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cf {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cf + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = g
aT:
	cg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cg {
		goto T
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ch
	if ch != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
T:
	eL = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[90])))
	h = Fn5685(m, b+140, eM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h
	if h == 0 {
		goto U
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ci = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ci {
		goto V
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = cj
	if cj != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
V:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ck
	if o == ck {
		goto u
	}
	cl = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cl {
		goto u
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cm
	if cm != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
u:
	cn = aR + 1
	S = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eN = *(*int32)(unsafe.Add(a, uint32(S)+92))
	aX = eN
aU:
	x = *(*int32)(unsafe.Add(a, uint32(aX)))
	if x == 0 {
		goto aV
	}
	eO = m.G5
	if x != eO {
		goto aW
	}
aV:
	co = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if co != 0 {
		aX = co
		goto aU
	}
	aY = 0
	y = aY
	z = aY
	A = aY
aX:
	eQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(eQ)+87)))
	if eR&16 == 0 {
		goto W
	}
	eS = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(eS)+72))
	if cr == 0 {
		goto W
	}
	eT = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, G, h)
	a = m.M
	B = eT
aY:
	if B == 0 {
		goto X
	}
	eV = m.Env.PyDict_SetItem(m, f, e, B)
	a = m.M
	if eV < 0 {
		goto X
	}
	cs = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cs {
		goto Y
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ct
	if ct != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Y:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cu
	if z == cu {
		goto v
	}
	cv = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cv {
		goto v
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cw
	if cw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	if y == 0 {
		goto w
	}
	cx = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cx {
		goto w
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cy
	if cy != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	if A == 0 {
		goto g
	}
	cz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cz {
		goto g
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cA
	if cA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	fL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cn < fL {
		R = e
		o = h
		aR = cn
		goto aH
	}
	goto aN
aW:
	cp = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cp {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cp + 1
aZ:
	aZ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cq {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cq + 1
a0:
	eP = m.Env.PyException_GetTraceback(m, x)
	a = m.M
	y = x
	z = aZ
	A = eP
	goto aX
U:
	bk = o
	bl = 342
	goto r
aO:
	cc = 0
	aT = m.Env.PyObject_Call(m, H, b9, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aT
	if aT == cc {
		goto U
	}
	g = aT
	goto aQ
t:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	bk = o
	bl = 342
	goto r
aP:
	ev = m.Env.PyErr_Occurred(m)
	a = m.M
	if ev != 0 {
		goto t
	}
	ew = m.G1
	ex = m.G18
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	m.Env.PyErr_SetString(m, ey, ew+40250)
	a = m.M
	goto t
aR:
	eA = m.G24
	if aV != eA {
		goto a1
	}
	eB = m.G24
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+44))
	eD = m.T0[eC].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	ao = eD
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ao
	if ao != 0 {
		goto aT
	}
	t = e
	u = o
	v = c
	C = b8
	l = c
	goto a
a1:
	eE = m.G23
	if aV == eE {
		eF = m.G23
		eG = *(*int32)(unsafe.Add(a, uint32(eF)+44))
		eH = m.T0[eG].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		ao = eH
		goto Z
	}
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[91])))
	eK = m.Env.PyObject_Format(m, g, eJ)
	a = m.M
	ao = eK
	goto Z
W:
	eU = m.Env.PyObject_GetAttr(m, G, h)
	a = m.M
	B = eU
	goto aY
X:
	eW = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn5484(m, eW)
	a = m.M
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a0
	eX = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn5484(m, eX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a0
	Fn5484(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a0
	eY = m.G4
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = Fn5686(m, S, eZ)
	a = m.M
	if e0 == 0 {
		dq = 344
		goto P
	}
	cB = m.G1
	Fn5516(m, cB+54961, 344, cB+2659)
	a = m.M
	Fn5668(m, S, b+132, b+140, b+136)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	cC = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cC {
		r = a1
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = cC + 1
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	r = e1
a2:
	ap = 346
	e2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[92])))
	s = Fn5503(m, e3)
	a = m.M
	if s != 0 {
		goto a3
	}
	I = ap
	J = 0
d:
	bc = 0
	X = bc
	Y = bc
	Z = I
	aa = J
	ab = bc
	goto c
a4:
	de = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < de {
		goto aa
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = df
	if df != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aa:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+132))
	dg = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < dg {
		goto ab
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = dh
	if dh != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	be = *(*int32)(unsafe.Add(a, uint32(b)+140))
	di = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < di {
		goto ac
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = dj
	if dj != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ac:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dk
	fK = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn5484(m, fK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dk
	Fn5689(m, S, z, y, A)
	a = m.M
	goto g
a3:
	e4 = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[93])))
	e5 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(e5)+72))
	if cE == 0 {
		goto a5
	}
	e6 = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, s, cD)
	a = m.M
	p = e6
a6:
	if p == 0 {
		I = ap
		J = s
		goto d
	}
	cF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cF {
		goto ad
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cG
	if cG != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ad:
	e8 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	e9 = m.G22
	if e8 == e9 {
		goto a7
	}
	cL = -2147483647
	a4 = 0
	T = p
	cM = b + 100
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a4
	fa = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fb
	j = Fn5509(m, T, cM, cL)
	a = m.M
	Fn5484(m, a4)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cN {
		goto ae
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cO
	if cO != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ae:
	aq = 0
	if j == aq {
		bi = ap
		goto s
	}
	fc = m.G12
	if j == fc {
		goto af
	}
	fd = m.G11
	if j == fd {
		goto af
	}
	fe = m.G5
	if j != fe {
		goto a9
	}
af:
	ff = m.G12
	cS = base.B2i32(j == ff)
ba:
	cT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cT {
		goto ag
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cU
	if cU != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ag:
	if cS != 0 {
		goto a4
	}
	fg = m.G1
	a5 = 349
	ar = m.Env.PyObject_Repr(m, e)
	a = m.M
	if ar == 0 {
		bi = a5
		goto s
	}
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[91])))
	fi = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	fj = m.G25
	if fi == fj {
		q = ar
		goto bb
	}
	cV = Fn5687(m, ar, fh)
	a = m.M
	if cV == 0 {
		bi = a5
		goto s
	}
	q = cV
bb:
	fk = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[95])))
	a6 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(fl)+72))
	if cX == 0 {
		goto bc
	}
	fm = m.T0[cX].(func(*base.Module, int32, int32) int32)(m, a6, cW)
	a = m.M
	d = fm
bd:
	if d != 0 {
		goto be
	}
	c0 = 0
bf:
	X = q
	Y = 0
	Z = 350
	aa = c0
	ab = aq
	goto c
a5:
	e7 = m.Env.PyObject_GetAttr(m, s, cD)
	a = m.M
	p = e7
	goto a6
a7:
	a2 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cH {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cH + 1
bg:
	cI = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cI {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = cI + 1
bh:
	cJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cJ {
		goto ah
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cK
	if cK != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ah:
	cL = 2
	a4 = a3
	T = a2
	cM = b + 96
	goto a8
a9:
	cP = 0
	cQ = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if cP <= cQ {
		cS = cQ
		goto ba
	}
	cR = 0
	X = cR
	Y = cR
	Z = ap
	aa = cP
	ab = j
	goto c
bc:
	fn = m.Env.PyObject_GetAttr(m, a6, cW)
	a = m.M
	d = fn
	goto bd
h:
	au = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fE
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = q
	c2 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	av = 7
	fF = *(*int32)(unsafe.Add(a, uint32(q)+8))
	fG = *(*int32)(unsafe.Add(a, uint32(k)+8))
	fH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	a9 = 25
	ba = 31
	bb = 2
	c4 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	U = Fn5688(m, b+96, av, fF+fG+fH+71, c3<<(uint(a9)%32)>>(uint(ba)%32)+int32(uint32(c3)>>(uint(bb)%32))&av|(c2<<(uint(a9)%32)>>(uint(ba)%32)+int32(uint32(c2)>>(uint(bb)%32))&av)|(c4<<(uint(a9)%32)>>(uint(ba)%32)+int32(uint32(c4)>>(uint(bb)%32))&av))
	a = m.M
	if U != 0 {
		goto bi
	}
	X = q
	Y = k
	Z = a5
	aa = 0
	ab = aq
	goto c
ai:
	if 1073741823 < a8 {
		k = at
		goto h
	}
	c1 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c1
	if c1 != 0 {
		k = at
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = at
	goto h
bj:
	fA = *(*int32)(unsafe.Add(a, uint32(d)))
	a8 = fA
	at = as
	goto ai
be:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fo = m.G25
	if a7 != fo {
		goto bk
	}
	cY = *(*int32)(unsafe.Add(a, uint32(d)))
	if cY <= 1073741823 {
		goto bl
	}
	k = d
	goto h
bk:
	fp = m.G24
	if a7 != fp {
		goto bm
	}
	fq = m.G24
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+44))
	fs = m.T0[fr].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	as = fs
aj:
	if as != 0 {
		goto bj
	}
	c0 = d
	goto bf
bl:
	cZ = cY + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cZ
	a8 = cZ
	at = d
	goto ai
bm:
	ft = m.G23
	if a7 == ft {
		fu = m.G23
		fv = *(*int32)(unsafe.Add(a, uint32(fu)+44))
		fw = m.T0[fv].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		as = fw
		goto aj
	}
	fx = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[91])))
	fz = m.Env.PyObject_Format(m, d, fy)
	a = m.M
	as = fz
	goto aj
bi:
	c5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c5 {
		goto ak
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c6
	if c6 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ak:
	c7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c7 {
		goto al
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c8
	if c8 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
al:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	fI = m.G13
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	V = Fn5509(m, fJ, b+68, -2147483647)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < da {
		goto am
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = db
	if db != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
am:
	aw = 348
	if V == 0 {
		I = aw
		J = c9
		goto d
	}
	W = 0
	Fn5551(m, V, W, W, r)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dc {
		I = aw
		J = W
		goto d
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dd
	if dd != 0 {
		I = aw
		J = W
		goto d
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	I = aw
	J = W
	goto d
aM:
	dn = dm + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = dn
	dI = bf
	dJ = bh
	dK = f
	bn = dn
	dL = c
	goto B
ap:
	fT = *(*int32)(unsafe.Add(a, uint32(f)))
	dI = t
	dJ = u
	dK = 0
	bn = fT
	dL = v
	goto B
}
func Fn5809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bj, b, ab, bk, E, ac, N, ad, O, ae, bl, bm, P, af, Q, ag int32
	var F, bn, bo, bp, bq, br, ah, R, S, ai, bs, aj, ak, T, s, t int32
	var bt, bu, bv, bw, al, u, am, h, an, bx, by, c, ao, ap, bz, bA int32
	var bB, bC, aq, ar, o, as, at, bD, U, bE, x, au, av, bF, bG, bH int32
	var aw, ax, ay, e, bI, az, bJ, aA, bK, bL, i, G, aB, bM, bN, V int32
	var W, aC, aD, aE, aF, y, v, aG, aH, aI, k, aJ, aK, aL, aM, z int32
	var X, f, aN, bO, bP, g, aO, aP, bQ, aQ, bR, aR, bS, bT, d, bU int32
	var A, bV, bW, Y, bX, bY, bZ, aS, j, b0, b1, b2, b3, b4, Z, aT int32
	var aU, b5, B, aV, aW, l, aa, aX, b6, b7, b8, aY, b9, ca, cb, cc int32
	var cd, ce, p, q, aZ, a0, w, a1, a2, r, a3, a4, a5, a6, a7, a8 int32
	var a9, n, H, ba, bb, I, bc, bd, C, J, cf, cg, ch, K, be, bf int32
	var L, bg, bh, bi, D int32
	var ci int64
	_, _ = bp, ch
	bj = m.G0
	b = bj - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ab = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bk
	ci = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ci
	if l3 == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto f
	}
	if E == 0 {
		goto q
	}
	ac = l1 + l2<<2
	switch l2 {
	case 0:
		goto H
	case 1:
		goto r
	case 2:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 64835
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 21106
	bn = m.G13
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, F+104387, b)
	a = m.M
g:
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L == 0 {
		goto m
	}
	bg = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bg {
		goto m
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bh
	if bh != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
m:
	bi = m.G1
	Fn5516(m, bi+64795, 2238, bi+2659)
	a = m.M
	D = 0
h:
	m.G0 = b + 80
	return D
f:
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if K == 0 {
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < be {
		goto g
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bf
	if bf != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 64835
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 21106
	cf = m.G13
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, J+104387, b+32)
	a = m.M
	goto f
K:
	C = s + 2
	goto c
L:
	C = s + 3
	goto c
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	am = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < am {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = am + 1
M:
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	an = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	c = m.Env.PyObject_VectorcallMethod(m, by, b+56, int32(-2147483646), int32(0))
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto s
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	if c == 0 {
		goto a
	}
	bz = m.G12
	if c == bz {
		goto t
	}
	bA = m.G11
	if c == bA {
		goto t
	}
	bB = m.G5
	if c != bB {
		goto N
	}
t:
	bC = m.G12
	ar = base.B2i32(c == bC)
O:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if ar != 0 {
		goto P
	}
	if 1073741823 < o {
		goto u
	}
	as = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	at = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[85])))
	U = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[104])))
	bE = *(*int32)(unsafe.Add(a, uint32(U)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bD, U, bE)
	a = m.M
	if x == 0 {
		goto Q
	}
	au = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < au {
		e = x
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = au + 1
	e = x
v:
	bI = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[105])))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if aA == 0 {
		goto R
	}
	bK = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, e, az)
	a = m.M
	i = bK
S:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if i == 0 {
		goto T
	}
	if 1073741823 < G {
		goto w
	}
	aB = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	bM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bN = m.G22
	if bM == bN {
		goto U
	}
	y = i
	v = 0
	aG = b + 60
	aH = -2147483648
V:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	k = Fn5509(m, y, aG, aH)
	a = m.M
	if v == aI {
		goto n
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto n
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
n:
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		goto x
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aM
	if aM != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	if k == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < z {
		f = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = z + 1
	if z == 1073741823 {
		f = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	if z != 0 {
		f = k
		goto b
	}
	X = k
W:
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	f = X
b:
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aN {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aN + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	bO = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	g = m.Env.PyObject_VectorcallMethod(m, bP, b+56, int32(-2147483646), int32(0))
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aO {
		goto y
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aP
	if aP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if g != 0 {
		goto Y
	}
	w = 2248
d:
	a1 = m.G1
	Fn5516(m, a1+64795, w, a1+2659)
	a = m.M
	r = 0
o:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a3 {
		goto z
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	if g == 0 {
		n = r
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a5 {
		n = r
		goto j
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	if a6 != 0 {
		n = r
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = r
j:
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H == 0 {
		goto p
	}
	ba = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ba {
		goto p
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bb
	if bb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
p:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I == 0 {
		D = n
		goto h
	}
	bc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bc {
		D = n
		goto h
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bd
	if bd != 0 {
		D = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	D = n
	goto h
A:
	ah = (2 - l2) & 3
	if ah == 0 {
		T = l2
		goto Z
	}
	R = l2
	S = b + 72 + l2<<2
	ai = ah
aa:
	bs = *(*int32)(unsafe.Add(a, uint32(S)))
	if bs == 0 {
		C = R
		goto c
	}
	aj = R + 1
	ak = ai + -1
	if ak != 0 {
		R = aj
		S = S + 4
		ai = ak
		goto aa
	}
	T = aj
Z:
	if uint32(l2+1) < 3 {
		goto i
	}
	s = T
	t = b + 72 + T<<2
ab:
	bt = *(*int32)(unsafe.Add(a, uint32(t)))
	if bt == 0 {
		C = s
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if bu != 0 {
		goto ac
	}
	C = s + 1
	goto c
H:
	bq = m.G1
	br = Fn5653(m, l3, ac, b+56, b+72, l2, E, bq+64835)
	a = m.M
	if br < 0 {
		goto f
	}
	goto A
q:
	if l2 != 2 {
		goto J
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < af {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = af + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ag {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ag + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	goto i
r:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	bl = m.G1
	bm = Fn5653(m, l3, ac, b+56, b+72, l2, E, bl+64835)
	a = m.M
	if bm < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto A
I:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	goto r
ac:
	bv = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if bv == 0 {
		goto K
	}
	bw = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if bw == 0 {
		goto L
	}
	al = s + 4
	if al != 2 {
		s = al
		t = t + 16
		goto ab
	}
	goto i
B:
	n = 0
	goto j
T:
	if 1073741823 < G {
		goto C
	}
	a8 = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	if a8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	a9 = m.G1
	Fn5516(m, a9+64795, 2247, a9+2659)
	a = m.M
	goto B
a:
	a7 = m.G1
	Fn5516(m, a7+64795, 2247, a7+2659)
	a = m.M
	goto B
ah:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
N:
	aq = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if aq < 0 {
		goto ah
	}
	ar = aq
	goto O
P:
	if 1073741823 < o {
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
	if o == 1073741823 {
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o == 0 {
		X = c
		goto W
	}
	f = c
	goto b
Q:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto ai
	}
	bF = m.G17
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_GivenExceptionMatches(m, av, bG)
	a = m.M
	if bH == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	aw = Fn5519(m, U)
	a = m.M
	if aw != 0 {
		e = aw
		goto v
	}
	goto a
R:
	bL = m.Env.PyObject_GetAttr(m, e, az)
	a = m.M
	i = bL
	goto S
U:
	V = *(*int32)(unsafe.Add(a, uint32(i)+8))
	W = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aC {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aC + 1
aj:
	aD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aD {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aD + 1
ak:
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aE {
		goto D
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aF
	if aF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	y = V
	v = W
	aG = b + 56
	aH = 1
	goto V
al:
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		r = g
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a2 + 1
	r = g
	goto o
Y:
	bQ = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[107])))
	bR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if aR == 0 {
		goto am
	}
	bS = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, h, aQ)
	a = m.M
	d = bS
an:
	if d != 0 {
		goto ao
	}
	w = 2249
	goto d
am:
	bT = m.Env.PyObject_GetAttr(m, h, aQ)
	a = m.M
	d = bT
	goto an
ao:
	bU = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[108])))
	bV = m.G5
	if A != bV {
		goto ap
	}
	bW = m.G5
	if d != bW {
		goto k
	}
	B = 1
l:
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aV {
		goto E
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	if aW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	if B == 0 {
		goto al
	}
	l = m.Env.PyDict_New(m)
	a = m.M
	if l != 0 {
		goto aq
	}
	w = 2250
	goto d
e:
	aZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aZ {
		w = q
		goto d
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a0
	if a0 != 0 {
		w = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	w = q
	goto d
ar:
	b5 = m.Env.PyUnicode_Equal(m, d, A)
	a = m.M
	B = base.B2i32(b5 != 0)
	goto l
k:
	aS = 2249
	j = m.Env.PyObject_RichCompare(m, d, A, int32(2))
	a = m.M
	if j == 0 {
		p = d
		q = aS
		goto e
	}
	b0 = m.G12
	if j == b0 {
		goto F
	}
	b1 = m.G11
	if j == b1 {
		goto F
	}
	b2 = m.G5
	if j != b2 {
		goto as
	}
F:
	b3 = m.G12
	Z = base.B2i32(j == b3)
at:
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aT {
		goto G
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aU
	if aU != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	if 0 <= Z {
		B = Z
		goto l
	}
	p = d
	q = aS
	goto e
ap:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bX = m.G23
	if Y == bX {
		goto k
	}
	bY = m.G24
	if Y != bY {
		goto au
	}
	if d != A {
		goto k
	}
	B = 1
	goto l
au:
	bZ = m.G25
	if Y != bZ {
		goto k
	}
	if d != A {
		goto ar
	}
	B = 1
	goto l
as:
	b4 = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	Z = b4
	goto at
aq:
	aa = 2250
	aX = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[109])))
	b7 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[110])))
	b8 = m.Env.PyDict_SetItem(m, l, b6, b7)
	a = m.M
	if b8 < 0 {
		p = l
		q = aa
		goto e
	}
	aY = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[111])))
	ca = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[112])))
	cb = m.Env.PyDict_SetItem(m, l, b9, ca)
	a = m.M
	if cb < 0 {
		p = l
		q = aa
		goto e
	}
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[113])))
	ce = m.Env.PyDict_SetItem(m, l, cd, g)
	a = m.M
	if 0 <= ce {
		r = l
		goto o
	}
	p = l
	q = aa
	goto e
}
func Fn5815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dj, b, a1, dk, V, a2, ap, a3, aq, a4, dl, dm, ar, a5, as, a6 int32
	var W, dn, do, dp, dq, dr, a7, at, au, a8, ds, a9, ba, av, v, w int32
	var dt, du, dv, dw, bb, d, c, G, dx, dy, aw, dz, dA, dB, dC, ax int32
	var dD, ay, X, x, bc, bd, be, bf, dE, H, dF, y, dG, az, dH, dI int32
	var dJ, dK, g, dL, dM, dN, dO, dP, aA, bg, bh, bi, bj, dQ, I, dR int32
	var z, dS, aB, dT, dU, dV, dW, aC, h, dX, dY, dZ, d0, d1, aD, bk int32
	var bl, J, bm, Y, bn, bo, d2, d3, K, d4, d5, d6, aE, Z, bp, bq int32
	var br, bs, d7, L, d8, A, d9, aF, ea, eb, ec, ed, i, ee, ef, eg int32
	var eh, ei, aG, bt, bu, bv, bw, ej, N, ek, B, el, aH, em, en, eo int32
	var ep, aI, j, eq, er, es, et, eu, aJ, bx, by, aa, bz, ab, bA, bB int32
	var ev, ew, O, ex, ey, ez, aK, ac, eA, bC, bD, bE, bF, f, eB, P int32
	var eC, eD, aL, eE, eF, eG, eH, aM, k, eI, eJ, eK, eL, eM, aN, bG int32
	var bH, aO, bI, bJ, C, bK, bL, bM, r, bN, bO, bP, bQ, eN, eO, bR int32
	var eP, eQ, eR, D, bS, eS, eT, eU, bT, bU, bV, bW, ad, bX, bY, ae int32
	var bZ, b0, b1, b2, eV, aP, eW, Q, b3, b4, eX, eY, eZ, b5, l, e0 int32
	var b6, e1, b7, e2, e3, n, aQ, b8, b9, e4, e5, aR, aS, ca, cb, cc int32
	var cd, R, E, ce, cf, cg, S, ch, ci, cj, ck, e6, e7, e8, cl, cm int32
	var cn, co, af, cp, cq, cr, cs, ct, cu, cv, aT, aU, aV, ag, cw, cx int32
	var cy, cz, e9, fa, aW, cA, cB, fb, o, cC, cD, fc, fd, cE, aX, cF int32
	var cG, fe, F, cH, cI, cJ, aY, cK, cL, cM, cN, cO, cP, cQ, cR, cS int32
	var cT, cU, cV, cW, ah, s, t, ai, u, cX, cY, aj, cZ, c0, c1, c2 int32
	var c3, c4, c5, c6, c7, p, q, c8, c9, aZ, a0, e, ak, da, db, al int32
	var dc, dd, T, am, ff, fg, fh, an, de, df, ao, dg, dh, di, U int32
	var fi int64
	_, _ = dp, fh
	dj = m.G0
	b = dj - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	a1 = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dk
	fi = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fi
	if l3 == 0 {
		goto M
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto f
	}
	if V == 0 {
		goto M
	}
	a2 = l1 + l2<<2
	switch l2 {
	case 0:
		goto az
	case 1:
		goto N
	case 2:
		goto aA
	default:
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 63327
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W + 21106
	dn = m.G13
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_Format(m, do, W+104387, b)
	a = m.M
g:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ao == 0 {
		goto r
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dg {
		goto r
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dh
	if dh != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
r:
	di = m.G1
	Fn5516(m, di+63287, 2324, di+2659)
	a = m.M
	U = 0
h:
	m.G0 = b + 96
	return U
f:
	an = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if an == 0 {
		goto g
	}
	de = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < de {
		goto g
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = df
	if df != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am + 63327
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = am + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am + 21106
	ff = m.G13
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = m.Env.PyErr_Format(m, fg, am+104387, b+32)
	a = m.M
	goto f
aC:
	T = v + 2
	goto d
aD:
	T = v + 3
	goto d
i:
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if G < 1073741824 {
		goto aE
	}
	dx = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dy
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 92
aF:
	dB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+84))
	X = dC
	x = c + 4
s:
	if X&64 == 0 {
		goto t
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bc + 1
aG:
	bd = Fn5816(m, c, b+64, b+88)
	a = m.M
	if bd == -1 {
		J = c
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < be {
		goto O
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bf
	if bf != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	if bd == 0 {
		goto t
	}
	dE = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[114])))
	dF = m.G5
	y = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if H != dF {
		goto aH
	}
	dG = m.G5
	if y != dG {
		goto j
	}
a:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ag == 0 {
		goto u
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cw {
		goto u
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cx
	if cx != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cy {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cy + 1
aI:
	cz = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aW = m.Env.PyObject_VectorcallMethod(m, fa, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aW
	cA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cA {
		o = aW
		goto P
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cB
	if cB != 0 {
		o = aW
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	fb = *(*int32)(unsafe.Add(a, uint32(b)+92))
	o = fb
P:
	if o != 0 {
		goto aJ
	}
	aY = 2338
Q:
	cK = aY
	cL = 0
aK:
	cM = 0
	cN = cK
	cO = cL
aL:
	cP = 0
	ah = cP
	s = cM
	t = cP
	ai = cN
	u = cO
v:
	cX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cX {
		goto R
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cY
	if cY != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aj == 0 {
		goto w
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cZ {
		goto w
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c0
	if c0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
w:
	if t == 0 {
		goto x
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c1 {
		goto x
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c2
	if c2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	if u == 0 {
		goto y
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c3 {
		goto y
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c4
	if c4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	if s == 0 {
		goto z
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c5 {
		goto z
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c6
	if c6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	c7 = m.G1
	Fn5516(m, c7+63287, ai, c7+2659)
	a = m.M
	p = ah
	q = 0
k:
	if p == 0 {
		e = q
		goto b
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c8 {
		e = q
		goto b
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c9
	if c9 != 0 {
		e = q
		goto b
	}
	aZ = p
	a0 = q
S:
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	e = a0
b:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ak == 0 {
		goto A
	}
	da = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < da {
		goto A
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = db
	if db != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
A:
	al = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if al == 0 {
		U = e
		goto h
	}
	dc = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dc {
		U = e
		goto h
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dd
	if dd != 0 {
		U = e
		goto h
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	U = e
	goto h
T:
	a7 = (2 - l2) & 3
	if a7 == 0 {
		av = l2
		goto aM
	}
	at = l2
	au = b + 80 + l2<<2
	a8 = a7
aN:
	ds = *(*int32)(unsafe.Add(a, uint32(au)))
	if ds == 0 {
		T = at
		goto d
	}
	a9 = at + 1
	ba = a8 + -1
	if ba != 0 {
		at = a9
		au = au + 4
		a8 = ba
		goto aN
	}
	av = a9
aM:
	if uint32(l2+1) < 3 {
		goto i
	}
	v = av
	w = b + 80 + av<<2
aO:
	dt = *(*int32)(unsafe.Add(a, uint32(w)))
	if dt == 0 {
		T = v
		goto d
	}
	du = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if du != 0 {
		goto aP
	}
	T = v + 1
	goto d
az:
	dq = m.G1
	dr = Fn5653(m, l3, a2, b+64, b+80, l2, V, dq+63327)
	a = m.M
	if dr < 0 {
		goto f
	}
	goto T
M:
	if l2 != 2 {
		goto aB
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < a5 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = a5 + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a6 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a6 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	goto i
N:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < a4 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = a4 + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aq
	dl = m.G1
	dm = Fn5653(m, l3, a2, b+64, b+80, l2, V, dl+63327)
	a = m.M
	if dm < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto T
aA:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < a3 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = a3 + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	goto N
aP:
	dv = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if dv == 0 {
		goto aC
	}
	dw = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if dw == 0 {
		goto aD
	}
	bb = v + 4
	if bb != 2 {
		v = bb
		w = w + 16
		goto aO
	}
	goto i
aU:
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 2
	ax = c + 4
	dD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(dD)+84))
	if 1073741821 < G {
		X = ay
		x = ax
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		X = ay
		x = ax
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	X = ay
	x = ax
	goto s
aE:
	aw = G + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dA
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 92
	if G != 1073741823 {
		goto aU
	}
	goto aF
U:
	cR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cR {
		goto V
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cS
	if cS != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
V:
	cT = m.G5
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < cU {
		cW = cT
		goto aV
	}
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(cV))) = cU + 1
	cW = cV
aV:
	p = cQ
	q = cW
	goto k
B:
	aV = 0
	ah = aV
	s = aV
	t = aT
	ai = aU
	u = aV
	goto v
t:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if Y == 0 {
		goto C
	}
	bn = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bn {
		goto C
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bo
	if bo != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d3
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 92
	if K < 1073741824 {
		goto aW
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(x)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+84))
	Z = d5
D:
	if Z&64 == 0 {
		goto E
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bp + 1
aX:
	bq = Fn5816(m, c, b+64, b+88)
	a = m.M
	if bq == -1 {
		aa = c
		goto l
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		goto W
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bs
	if bs != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
W:
	if bq == 0 {
		goto E
	}
	d7 = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[116])))
	d8 = m.G5
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if L != d8 {
		goto aY
	}
	d9 = m.G5
	if A != d9 {
		goto m
	}
c:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ae == 0 {
		goto F
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bZ {
		goto F
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = b0
	if b0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b1 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b1 + 1
aZ:
	b2 = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[85])))
	aP = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[104])))
	eW = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, eV, aP, eW)
	a = m.M
	if Q == 0 {
		goto a0
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b3 {
		l = Q
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = b3 + 1
	l = Q
X:
	e0 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[117])))
	e1 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(e1)+72))
	if b7 == 0 {
		goto a1
	}
	e2 = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, l, b6)
	a = m.M
	n = e2
a2:
	aQ = 2343
	if n != 0 {
		goto a3
	}
	ct = l
	cu = aQ
	cv = 0
a4:
	ah = 0
	s = ct
	t = d
	ai = cu
	u = cv
	goto v
Y:
	if bm != 0 {
		goto a
	}
	goto t
e:
	aT = J
	aU = 2336
	goto B
Z:
	if bj != 0 {
		goto a
	}
	dQ = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[118])))
	dR = m.G5
	z = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if I != dR {
		goto a5
	}
	dS = m.G5
	if z != dS {
		goto n
	}
	goto a
j:
	g = m.Env.PyObject_RichCompare(m, y, H, int32(2))
	a = m.M
	if g != 0 {
		goto a6
	}
	J = 0
	goto e
aH:
	az = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dH = m.G23
	if az == dH {
		goto j
	}
	dI = m.G24
	if az != dI {
		goto a7
	}
	if y == H {
		goto a
	}
	goto j
a7:
	dJ = m.G25
	if az != dJ {
		goto j
	}
	if y == H {
		goto a
	}
	dK = m.Env.PyUnicode_Equal(m, y, H)
	a = m.M
	bj = base.B2i32(dK != 0)
	goto Z
a6:
	dL = m.G12
	if g == dL {
		goto aa
	}
	dM = m.G11
	if g == dM {
		goto aa
	}
	dN = m.G5
	if g != dN {
		goto a8
	}
aa:
	dO = m.G12
	aA = base.B2i32(g == dO)
a9:
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bg {
		goto ab
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bh
	if bh != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ab:
	bi = 0
	if aA < bi {
		J = bi
		goto e
	}
	bj = aA
	goto Z
a8:
	dP = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	aA = dP
	goto a9
n:
	aC = 0
	h = m.Env.PyObject_RichCompare(m, z, I, int32(2))
	a = m.M
	if h == aC {
		J = aC
		goto e
	}
	dX = m.G12
	if h == dX {
		goto ac
	}
	dY = m.G11
	if h == dY {
		goto ac
	}
	dZ = m.G5
	if h != dZ {
		goto ba
	}
ac:
	d0 = m.G12
	aD = base.B2i32(h == d0)
bb:
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bk {
		goto ad
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bl
	if bl != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ad:
	if -1 < aD {
		bm = aD
		goto Y
	}
	J = aC
	goto e
a5:
	aB = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dT = m.G23
	if aB == dT {
		goto n
	}
	dU = m.G24
	if aB != dU {
		goto bc
	}
	if z == I {
		goto a
	}
	goto n
bc:
	dV = m.G25
	if aB != dV {
		goto n
	}
	if z == I {
		goto a
	}
	dW = m.Env.PyUnicode_Equal(m, z, I)
	a = m.M
	bm = base.B2i32(dW != 0)
	goto Y
ba:
	d1 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	aD = d1
	goto bb
aW:
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(d6)+84))
	if K == 1073741823 {
		Z = aE
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		Z = aE
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	Z = aE
	goto D
E:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ab == 0 {
		goto G
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bA {
		goto G
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bB
	if bB != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ew
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 92
	if O < 1073741824 {
		goto bd
	}
	ex = *(*int32)(unsafe.Add(a, uint32(x)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+84))
	ac = ey
H:
	if ac&64 != 0 {
		goto be
	}
	eA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	C = eA
ae:
	if C == 0 {
		goto I
	}
	bK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bK {
		goto I
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bL
	if bL != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
I:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bM
	cQ = bM
	goto U
af:
	if bz != 0 {
		goto c
	}
	goto E
l:
	aT = aa
	aU = 2341
	goto B
ag:
	if bw != 0 {
		goto c
	}
	ej = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[119])))
	ek = m.G5
	B = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if N != ek {
		goto bf
	}
	el = m.G5
	if B != el {
		goto o
	}
	goto c
m:
	i = m.Env.PyObject_RichCompare(m, A, L, int32(2))
	a = m.M
	if i != 0 {
		goto bg
	}
	aT = 0
	aU = 2341
	goto B
aY:
	aF = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ea = m.G23
	if aF == ea {
		goto m
	}
	eb = m.G24
	if aF != eb {
		goto bh
	}
	if A == L {
		goto c
	}
	goto m
bh:
	ec = m.G25
	if aF != ec {
		goto m
	}
	if A == L {
		goto c
	}
	ed = m.Env.PyUnicode_Equal(m, A, L)
	a = m.M
	bw = base.B2i32(ed != 0)
	goto ag
bg:
	ee = m.G12
	if i == ee {
		goto ah
	}
	ef = m.G11
	if i == ef {
		goto ah
	}
	eg = m.G5
	if i != eg {
		goto bi
	}
ah:
	eh = m.G12
	aG = base.B2i32(i == eh)
bj:
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bt {
		goto ai
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bu
	if bu != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ai:
	bv = 0
	if aG < bv {
		aa = bv
		goto l
	}
	bw = aG
	goto ag
bi:
	ei = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	aG = ei
	goto bj
o:
	aI = 0
	j = m.Env.PyObject_RichCompare(m, B, N, int32(2))
	a = m.M
	if j == aI {
		aa = aI
		goto l
	}
	eq = m.G12
	if j == eq {
		goto aj
	}
	er = m.G11
	if j == er {
		goto aj
	}
	es = m.G5
	if j != es {
		goto bk
	}
aj:
	et = m.G12
	aJ = base.B2i32(j == et)
bl:
	bx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bx {
		goto ak
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = by
	if by != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ak:
	if -1 < aJ {
		bz = aJ
		goto af
	}
	aa = aI
	goto l
bf:
	aH = *(*int32)(unsafe.Add(a, uint32(B)+4))
	em = m.G23
	if aH == em {
		goto o
	}
	en = m.G24
	if aH != en {
		goto bm
	}
	if B == N {
		goto c
	}
	goto o
bm:
	eo = m.G25
	if aH != eo {
		goto o
	}
	if B == N {
		goto c
	}
	ep = m.Env.PyUnicode_Equal(m, B, N)
	a = m.M
	bz = base.B2i32(ep != 0)
	goto af
bk:
	eu = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	aJ = eu
	goto bl
bd:
	*(*int32)(unsafe.Add(a, uint32(c))) = O + 1
	ez = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ez)+84))
	if O == 1073741823 {
		ac = aK
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		ac = aK
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ac = aK
	goto H
p:
	if r == 0 {
		goto J
	}
	bN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bN {
		goto J
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bO
	if bO != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bP {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bP + 1
bn:
	bQ = *(*int32)(unsafe.Add(a, uint32(x)))
	eN = m.G10
	eO = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[102])))
	if bQ == eN {
		goto bo
	}
	eP = m.G38
	if bQ != eP {
		goto bp
	}
bo:
	eQ = Fn5674(m, c, bR)
	a = m.M
	D = eQ
bq:
	bS = 2346
	if D != 0 {
		goto br
	}
	cM = 0
	cN = bS
	cO = d
	goto aL
be:
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bC + 1
bs:
	bD = Fn5816(m, c, b+64, b+88)
	a = m.M
	if bD == -1 {
		aO = c
		goto K
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bE {
		goto al
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bF
	if bF != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
al:
	f = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bD == 0 {
		C = f
		goto ae
	}
	eB = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[120])))
	eC = m.G5
	if P != eC {
		goto bt
	}
	eD = m.G5
	if f != eD {
		goto q
	}
	r = f
	goto p
am:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bI != 0 {
		r = bJ
		goto p
	}
	C = bJ
	goto ae
K:
	cK = 2344
	cL = aO
	goto aK
q:
	aM = 0
	k = m.Env.PyObject_RichCompare(m, f, P, int32(2))
	a = m.M
	if k == aM {
		aO = aM
		goto K
	}
	eI = m.G12
	if k == eI {
		goto an
	}
	eJ = m.G11
	if k == eJ {
		goto an
	}
	eK = m.G5
	if k != eK {
		goto bu
	}
an:
	eL = m.G12
	aN = base.B2i32(k == eL)
bv:
	bG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bG {
		goto ao
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bH
	if bH != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ao:
	if -1 < aN {
		bI = aN
		goto am
	}
	aO = aM
	goto K
bt:
	aL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eE = m.G23
	if aL == eE {
		goto q
	}
	eF = m.G24
	if aL != eF {
		goto bw
	}
	if f == P {
		r = f
		goto p
	}
	goto q
bw:
	eG = m.G25
	if aL != eG {
		goto q
	}
	if f == P {
		r = f
		goto p
	}
	eH = m.Env.PyUnicode_Equal(m, f, P)
	a = m.M
	bI = base.B2i32(eH != 0)
	goto am
bu:
	eM = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	aN = eM
	goto bv
bp:
	eR = m.Env.PyObject_GetItem(m, c, bR)
	a = m.M
	D = eR
	goto bq
br:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	eS = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	eU = m.Env.PyObject_VectorcallMethod(m, eT, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eU
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bT {
		goto ap
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bU
	if bU != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ap:
	bV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bV {
		goto aq
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bW
	if bW != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aq:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ad == 0 {
		aY = bS
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bX {
		e = ad
		goto b
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bY
	if bY != 0 {
		e = ad
		goto b
	}
	aZ = c
	a0 = ad
	goto S
ar:
	cs = 0
	ct = cs
	cu = cr
	cv = cs
	goto a4
as:
	cr = 2343
	goto ar
a0:
	b4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b4 == 0 {
		goto bx
	}
	eX = m.G17
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = m.Env.PyErr_GivenExceptionMatches(m, b4, eY)
	a = m.M
	if eZ == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bx:
	b5 = Fn5519(m, aP)
	a = m.M
	if b5 == 0 {
		goto as
	}
	l = b5
	goto X
a1:
	e3 = m.Env.PyObject_GetAttr(m, l, b6)
	a = m.M
	n = e3
	goto a2
a3:
	b8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b8 {
		goto at
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b9
	if b9 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
at:
	e4 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e5 = m.G22
	if e4 == e5 {
		goto by
	}
	R = n
	E = 0
	ce = b + 68
	cf = -2147483648
bz:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	S = Fn5509(m, R, ce, cf)
	a = m.M
	if E == cg {
		goto L
	}
	ch = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ch {
		goto L
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ci
	if ci != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
L:
	cj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cj {
		goto au
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ck
	if ck != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
au:
	if S == 0 {
		cr = aQ
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	e6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	e8 = m.Env.PyObject_VectorcallMethod(m, e7, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e8
	cl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cl {
		goto av
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cm
	if cm != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
av:
	cn = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cn {
		goto aw
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = co
	if co != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aw:
	af = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if af == 0 {
		aY = aQ
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cp {
		e = af
		goto b
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cq
	if cq == 0 {
		aZ = c
		a0 = af
		goto S
	}
	e = af
	goto b
by:
	aR = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ca {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = ca + 1
bA:
	cb = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cb {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cb + 1
bB:
	cc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cc {
		goto ax
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cd
	if cd != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ax:
	R = aR
	E = aS
	ce = b + 64
	cf = 1
	goto bz
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cC = m.G5
	if o == cC {
		cQ = cC
		goto U
	}
	cD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cD {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cD + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	fc = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	cE = 0
	aX = m.Env.PyObject_VectorcallMethod(m, fd, b+64, int32(-2147483646), cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aX
	cF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cF {
		F = aX
		goto ay
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cG
	if cG != 0 {
		F = aX
		goto ay
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(b)+92))
	F = fe
ay:
	if F == 0 {
		cH = 0
		ah = o
		s = cH
		t = cH
		ai = 2340
		u = cE
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cI {
		p = o
		q = F
		goto k
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cJ
	if cJ != 0 {
		p = o
		q = F
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = o
	q = F
	goto k
}
func Fn6374(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var en, b, aw, bB, eo, ep, eq, bC, bD, z, bE, l, H, c, bF, er int32
	var es, et, eu, ev, ew, ex, bG, ax, aX, bH, bI, ey, g, bJ, ay, o int32
	var ez, bK, eA, eB, bL, bM, az, bN, bO, bP, bQ, eC, aA, aY, bR, h int32
	var bS, bT, bU, p, eD, bV, eE, eF, bW, bX, aB, bY, bZ, b0, b1, b2 int32
	var eG, b3, eH, I, aZ, b4, a0, q, eI, a1, A, eJ, b5, a2, b6, a3 int32
	var b7, eK, a4, r, s, eL, b8, eM, eN, eO, n, a5, eP, b9, eQ, eR int32
	var ca, eS, eT, eU, eV, cb, B, cc, cd, a6, i, ce, eW, eX, eY, eZ int32
	var e0, e1, e2, cf, a7, cg, ch, e3, ci, V, cj, a8, d, ck, cl, cm int32
	var cn, e4, e5, W, X, co, cp, a9, ba, cq, cr, v, aC, aD, C, aE int32
	var cs, ct, cu, cv, cw, cx, cy, e6, e7, cz, bb, cA, cB, cC, cD, aF int32
	var cE, cF, cG, cH, cI, cJ, cK, bc, bd, be, bf, cL, J, K, D, L int32
	var cM, N, cN, Y, aG, e8, e9, Z, fa, cO, cP, aa, cQ, t, cR, j int32
	var cS, fb, fc, fd, fe, ff, fg, fh, cT, bg, cU, cV, fi, cW, bh, cX int32
	var cY, e, cZ, c0, fj, fk, ab, ac, c1, c2, bi, bj, c3, c4, E, aH int32
	var aI, ad, aJ, c5, c6, c7, c8, c9, fl, fm, bk, da, db, fn, fo, fp int32
	var ae, bl, bm, bn, bo, dc, aK, dd, de, fq, fr, fs, ft, fu, fv, w int32
	var fw, fx, fy, df, u, dg, k, dh, fz, fA, fB, fC, fD, fE, fF, di int32
	var bp, dj, dk, fG, dl, bq, dm, dn, f, do, dp, fH, fI, af, ag, dq int32
	var dr, br, bs, ds, dt, F, aL, aM, ah, aN, du, dv, dw, dx, dy, fJ int32
	var fK, bt, dz, dA, fL, fM, fN, ai, bu, bv, bw, bx, dB, aO, dC, dD int32
	var fO, fP, fQ, fR, fS, fT, O, dE, dF, dG, dH, dI, dJ, dK, dL, P int32
	var Q, R, S, T, U, dM, aP, dN, dO, dP, dQ, aj, dR, dS, by, bz int32
	var fU, fV, fW, fX, aQ, aR, dT, aS, ak, aT, bA, al, am, an, x, y int32
	var ao, ap, aq, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, aU, d4, d5 int32
	var aV, d6, d7, d8, ar, as, aW, at, au, av, d9, ea, eb, ec, ed, ee int32
	var ef, eg, eh, ei, ej, ek, el, em, G int32
	_, _, _, _, _ = et, eO, eY, fd, fB
	en = m.G0
	b = en - 112
	m.G0 = b
	if l2 == 0 {
		goto z
	}
	aw = 0
	bB = m.Env.PyDict_Size(m, l2)
	a = m.M
	if bB < aw {
		G = aw
		goto a
	}
	if bB == 0 {
		goto z
	}
	eo = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(eo)+87)))
	if ep&4 != 0 {
		goto af
	}
	eq = m.Env.PyArg_ValidateKeywordArguments(m, l2)
	a = m.M
	if eq == 0 {
		G = aw
		goto a
	}
af:
	bC = m.Env.PyDict_Copy(m, l2)
	a = m.M
	if bC == 0 {
		G = aw
		goto a
	}
	z = bC
ag:
	bE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < bE {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = bE + 1
ah:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	H = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if c != 0 {
		goto ai
	}
	bF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bF + 13356
	er = m.G14
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = m.Env.PyErr_Format(m, es, bF+50000, b)
	a = m.M
	bG = l
aj:
	ax = 0
	dY = ax
	dZ = bG
	d0 = ax
	d1 = 119
	d2 = ax
	d3 = ax
ak:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aU == 0 {
		goto g
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < d4 {
		goto g
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = d5
	if d5 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
g:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aV == 0 {
		goto h
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < d6 {
		goto h
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = d7
	if d7 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
h:
	d8 = m.G1
	Fn6248(m, d8+33477, d1, d8+1761)
	a = m.M
	ar = dY
	as = dZ
	aW = 0
	at = d0
	au = d2
	av = d3
al:
	if ar == 0 {
		goto i
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < d9 {
		goto i
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ea
	if ea != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
i:
	if at == 0 {
		goto j
	}
	eb = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eb {
		goto j
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ec
	if ec != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
j:
	if av == 0 {
		goto k
	}
	ed = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ed {
		goto k
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ee
	if ee != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
k:
	if au == 0 {
		goto l
	}
	ef = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ef {
		goto l
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eg
	if eg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
l:
	if as == 0 {
		goto m
	}
	eh = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eh {
		goto m
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ei
	if ei != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
m:
	ej = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ej {
		goto A
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = ek
	if ek != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
A:
	el = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < el {
		G = aW
		goto a
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = em
	if em != 0 {
		G = aW
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	G = aW
a:
	m.G0 = b + 112
	return G
z:
	bD = m.Env.PyDict_New(m)
	a = m.M
	if bD != 0 {
		z = bD
		goto ag
	}
	G = 0
	goto a
am:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		bI = aX
		goto an
	}
	bH = aX + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bH
	bI = bH
an:
	ey = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= ey {
		goto ao
	}
	I = 0
	aZ = bI
ap:
	if 1073741823 < aZ {
		goto B
	}
	b4 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b4
	if b4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	a0 = b + 72
	q = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eI = *(*int32)(unsafe.Add(a, uint32(q)+92))
	a1 = eI
aq:
	A = *(*int32)(unsafe.Add(a, uint32(a1)))
	if A == 0 {
		goto ar
	}
	eJ = m.G5
	if A != eJ {
		goto as
	}
ar:
	b5 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if b5 != 0 {
		a1 = b5
		goto aq
	}
	a2 = 0
	a4 = a2
	r = a2
	s = a2
at:
	eL = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if eL != 0 {
		goto au
	}
	b8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b8 + 58176
	eM = m.G14
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_Format(m, eN, b8+50000, b+48)
	a = m.M
	J = 0
b:
	Fn6228(m, J)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(q)+88))
	D = 0
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = K
	if K == D {
		Y = D
		aG = D
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	cM = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cM {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cM + 1
av:
	N = *(*int32)(unsafe.Add(a, uint32(K)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = N
	if N != 0 {
		goto aw
	}
	Y = L
	aG = 0
n:
	e8 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[121])))
	Z = Fn6242(m, e9)
	a = m.M
	if Z != 0 {
		goto ax
	}
	dE = D
	dF = K
	dG = 124
ay:
	dH = dE
	dI = dF
	dJ = dG
	dK = 0
az:
	dL = 0
	P = dH
	Q = dL
	R = dI
	S = dJ
	T = dK
	U = dL
C:
	dM = *(*int32)(unsafe.Add(a, uint32(q)+92))
	aP = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = a4
	if aP == 0 {
		goto o
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dN {
		goto o
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dO
	if dO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
o:
	if r == 0 {
		goto p
	}
	dP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dP {
		goto p
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dQ
	if dQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	aj = 0
	if s == aj {
		al = I
		am = P
		an = Q
		x = aj
		y = R
		ao = S
		ap = T
		aq = U
		goto c
	}
	dR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dR {
		al = I
		am = P
		an = Q
		x = aj
		y = R
		ao = S
		ap = T
		aq = U
		goto c
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dS
	if dS != 0 {
		al = I
		am = P
		an = Q
		x = aj
		y = R
		ao = S
		ap = T
		aq = U
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	al = I
	am = P
	an = Q
	x = aj
	y = R
	ao = S
	ap = T
	aq = U
c:
	if y == 0 {
		goto q
	}
	dU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dU {
		goto q
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dV
	if dV != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
q:
	if x == 0 {
		goto r
	}
	dW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dW {
		goto r
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dX
	if dX != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	dY = al
	dZ = am
	d0 = an
	d1 = ao
	d2 = ap
	d3 = aq
	goto ak
ai:
	eu = m.G5
	if c != eu {
		goto am
	}
	ev = m.G1
	ew = m.G13
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	m.Env.PyErr_SetString(m, ex, ev+52642)
	a = m.M
	bG = 0
	goto aj
d:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ak
	bA = 0
	al = aS
	am = ak
	an = bA
	x = aT
	y = c
	ao = 120
	ap = bA
	aq = bA
	goto c
D:
	aS = dT
	ak = ay
	aT = 0
	goto d
e:
	aS = aQ
	ak = 0
	aT = aR
	goto d
E:
	fU = m.Env.PyErr_Occurred(m)
	a = m.M
	if fU != 0 {
		aQ = by
		aR = bz
		goto e
	}
	fV = m.G1
	fW = m.G18
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	m.Env.PyErr_SetString(m, fX, fV+40250)
	a = m.M
	aQ = by
	aR = bz
	goto e
ao:
	g = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bJ {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bJ + 1
aA:
	ay = 0
	o = m.Env.PyDict_Copy(m, z)
	a = m.M
	if o == ay {
		dT = g
		goto D
	}
	ez = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(ez)+64))
	if bK == 0 {
		goto aB
	}
	eA = m.G1
	eB = m.Env.Py_EnterRecursiveCall(m, eA+8445)
	a = m.M
	if eB != 0 {
		aQ = g
		aR = o
		goto e
	}
	bL = m.T0[bK].(func(*base.Module, int32, int32, int32) int32)(m, g, l1, o)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bL != 0 {
		az = bL
		goto F
	}
	by = g
	bz = o
	goto E
F:
	bN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bN {
		goto G
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bO
	if bO != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	bP = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bP {
		goto H
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = bQ
	if bQ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
H:
	eC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eC < 2 {
		b3 = g
		goto I
	}
	aA = g
	aY = c + 20
	bR = 1
aC:
	h = *(*int32)(unsafe.Add(a, uint32(aY)))
	bS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bS {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bS + 1
aD:
	bT = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bT {
		goto J
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = bU
	if bU != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
J:
	p = m.Env.PyDict_Copy(m, z)
	a = m.M
	if p == 0 {
		dT = h
		goto D
	}
	eD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(eD)+64))
	if bV == 0 {
		goto aE
	}
	eE = m.G1
	eF = m.Env.Py_EnterRecursiveCall(m, eE+8445)
	a = m.M
	if eF != 0 {
		aQ = h
		aR = p
		goto e
	}
	bW = m.T0[bV].(func(*base.Module, int32, int32, int32) int32)(m, h, l1, p)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bW != 0 {
		aB = bW
		goto K
	}
	by = h
	bz = p
	goto E
aB:
	bM = m.Env.PyObject_Call(m, g, l1, o)
	a = m.M
	if bM == 0 {
		aS = g
		ak = ay
		aT = o
		goto d
	}
	az = bM
	goto F
I:
	eH = *(*int32)(unsafe.Add(a, uint32(c)))
	I = b3
	aZ = eH
	goto ap
aF:
	b3 = h
	goto I
K:
	bY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bY {
		goto L
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bZ
	if bZ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
L:
	b0 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < b0 {
		goto M
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = b1
	if b1 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
M:
	b2 = bR + 1
	eG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b2 < eG {
		aA = h
		aY = aY + 4
		bR = b2
		goto aC
	}
	goto aF
aE:
	bX = m.Env.PyObject_Call(m, h, l1, p)
	a = m.M
	if bX == 0 {
		aS = h
		ak = ay
		aT = p
		goto d
	}
	aB = bX
	goto K
as:
	b6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b6 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = b6 + 1
aG:
	a3 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < b7 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = b7 + 1
aH:
	eK = m.Env.PyException_GetTraceback(m, A)
	a = m.M
	a4 = A
	r = a3
	s = eK
	goto at
au:
	n = m.Env.PyDict_Copy(m, z)
	a = m.M
	if n == 0 {
		J = 0
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(eP)+64))
	if b9 == 0 {
		goto aI
	}
	eQ = m.G1
	eR = m.Env.Py_EnterRecursiveCall(m, eQ+8445)
	a = m.M
	if eR != 0 {
		J = n
		goto b
	}
	ca = m.T0[b9].(func(*base.Module, int32, int32, int32) int32)(m, a5, l1, n)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ca != 0 {
		B = ca
		goto N
	}
	eS = m.Env.PyErr_Occurred(m)
	a = m.M
	if eS != 0 {
		J = n
		goto b
	}
	eT = m.G1
	eU = m.G18
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	m.Env.PyErr_SetString(m, eV, eT+40250)
	a = m.M
	J = n
	goto b
N:
	cc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cc {
		goto O
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cd
	if cd != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
O:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a6
	i = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if i != 0 {
		goto aJ
	}
	ce = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ce + 18436
	eW = m.G14
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = m.Env.PyErr_Format(m, eX, ce+50000, b+64)
	a = m.M
	bd = 0
	be = a6
	bf = 133
P:
	cL = 0
	P = bd
	Q = B
	R = be
	S = bf
	T = cL
	U = cL
	goto C
aI:
	cb = m.Env.PyObject_Call(m, a5, l1, n)
	a = m.M
	if cb == 0 {
		J = n
		goto b
	}
	B = cb
	goto N
f:
	ar = I
	as = cz
	aW = B
	at = B
	au = cI
	av = 0
	goto al
aJ:
	eZ = m.G5
	if i == eZ {
		e0 = m.G1
		e1 = m.G13
		e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
		m.Env.PyErr_SetString(m, e2, e0+52642)
		a = m.M
		cf = 0
		bd = cf
		be = cf
		bf = 133
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	a7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a7 {
		ch = a7
		goto aK
	}
	cg = a7 + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = cg
	ch = cg
aK:
	e3 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if e3 < 1 {
		cz = 0
		bb = ch
		goto aL
	}
	ci = 0
	V = ci
	cj = ci
	a8 = i + 16
aM:
	d = *(*int32)(unsafe.Add(a, uint32(a8)))
	ck = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ck {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ck + 1
aN:
	if V == 0 {
		goto s
	}
	cl = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cl {
		goto s
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cm
	if cm != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
s:
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cn {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cn + 1
aO:
	e4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e5 = m.G22
	if e4 == e5 {
		goto aP
	}
	v = 0
	aC = a0
	aD = -2147483647
	C = d
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	aE = Fn6243(m, C, aC, aD)
	a = m.M
	if v == 0 {
		goto u
	}
	cs = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cs {
		goto u
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ct
	if ct != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	cu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cu {
		goto Q
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cv
	if cv != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Q:
	if aE == 0 {
		goto aQ
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cw {
		goto R
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cx
	if cx != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
R:
	cy = cj + 1
	e6 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if cy < e6 {
		V = d
		cj = cy
		a8 = a8 + 4
		goto aM
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(i)))
	cz = d
	bb = e7
aL:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cA
	if 1073741823 < bb {
		goto S
	}
	cB = bb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cB
	if cB != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cC {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cC + 1
aR:
	cD = *(*int32)(unsafe.Add(a, uint32(q)+92))
	aF = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = a4
	if aF == 0 {
		goto v
	}
	cE = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cE {
		goto v
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cF
	if cF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
v:
	if r == 0 {
		goto w
	}
	cG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cG {
		goto w
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cH
	if cH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	cI = 0
	if s == cI {
		goto f
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cJ {
		goto f
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cK
	if cK != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto f
aQ:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bc
	bd = d
	be = bc
	bf = 134
	goto P
aP:
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	co = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < co {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = co + 1
aS:
	cp = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cp {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cp + 1
aT:
	a9 = 2
	ba = b + 68
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cq {
		v = X
		aC = ba
		aD = a9
		C = W
		goto t
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cr
	if cr != 0 {
		v = X
		aC = ba
		aD = a9
		C = W
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	v = X
	aC = ba
	aD = a9
	C = W
	goto t
aw:
	cN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cN {
		Y = L
		aG = N
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cN + 1
	Y = L
	aG = N
	goto n
ax:
	fa = Fn6272(m, Y, Z)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cO {
		goto T
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cP
	if cP != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
T:
	Fn6273(m, q, Y, K, aG)
	a = m.M
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aa
	if fa == aa {
		goto aU
	}
	cQ = m.G1
	Fn6248(m, cQ+33477, 123, cQ+1761)
	a = m.M
	Fn6361(m, q, b+100, b+108, b+104)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cR {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cR + 1
aV:
	j = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if j != 0 {
		goto aW
	}
	cS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cS + 12994
	fb = m.G14
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = m.Env.PyErr_Format(m, fc, cS+50000, b+32)
	a = m.M
aX:
	cT = 0
	bl = cT
	bm = t
	bn = 125
	bo = cT
U:
	dc = 0
	aK = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dc
	Fn6228(m, bl)
	a = m.M
	Fn6363(m, aK, b+84, b+80, b+76)
	a = m.M
	Fn6361(m, aK, b+96, b+92, b+88)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dd {
		goto V
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = de
	if de != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
V:
	fq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	fr = *(*int32)(unsafe.Add(a, uint32(b)+80))
	fs = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn6364(m, aK, fq, fr, fs)
	a = m.M
	ft = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fu = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fv = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn6273(m, aK, ft, fu, fv)
	a = m.M
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	P = dc
	Q = w
	R = bm
	S = bn
	T = w
	U = bo
	goto C
aU:
	fw = m.G17
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = Fn6362(m, q, fx)
	a = m.M
	if fy != 0 {
		goto aY
	}
	dE = 0
	dF = aa
	dG = 123
	goto ay
aZ:
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bg {
		cV = bg
		goto a0
	}
	cU = bg + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = cU
	cV = cU
a0:
	fi = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= fi {
		goto a1
	}
	bk = cV
	da = 0
a2:
	if 1073741823 < bk {
		goto W
	}
	db = bk + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = db
	if db != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
W:
	fn = m.Env.PyThreadState_Get(m)
	a = m.M
	fo = *(*int32)(unsafe.Add(a, uint32(b)+100))
	fp = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn6273(m, fn, fo, t, fp)
	a = m.M
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	bl = ae
	bm = ae
	bn = 127
	bo = da
	goto U
aW:
	fe = m.G5
	if j != fe {
		goto aZ
	}
	ff = m.G1
	fg = m.G13
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	m.Env.PyErr_SetString(m, fh, ff+52642)
	a = m.M
	goto aX
a1:
	cW = 0
	bh = j + 16
	cX = cW
	cY = cW
a3:
	e = *(*int32)(unsafe.Add(a, uint32(bh)))
	cZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cZ {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cZ + 1
a4:
	Fn6228(m, cX)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = c0 + 1
a5:
	fj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fk = m.G22
	if fj == fk {
		goto a6
	}
	E = e
	aH = -2147483647
	aI = a0
	ad = 0
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	aJ = Fn6243(m, E, aI, aH)
	a = m.M
	Fn6228(m, ad)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c5 {
		goto X
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c6
	if c6 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
X:
	if aJ != 0 {
		goto a7
	}
	bl = j
	bm = t
	bn = 126
	bo = e
	goto U
a8:
	fm = *(*int32)(unsafe.Add(a, uint32(j)))
	bk = fm
	da = e
	goto a2
a6:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c1 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = c1 + 1
a9:
	c2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c2 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = c2 + 1
ba:
	bi = 2
	bj = b + 68
	c3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c3 {
		E = ab
		aH = bi
		aI = bj
		ad = ac
		goto x
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c4
	if c4 != 0 {
		E = ab
		aH = bi
		aI = bj
		ad = ac
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	E = ab
	aH = bi
	aI = bj
	ad = ac
	goto x
a7:
	c7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < c7 {
		goto Y
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = c8
	if c8 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
Y:
	c9 = cY + 1
	fl = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if c9 < fl {
		bh = bh + 4
		cX = e
		cY = c9
		goto a3
	}
	goto a8
aY:
	df = m.G1
	Fn6248(m, df+33477, 123, df+1761)
	a = m.M
	Fn6361(m, q, b+104, b+108, b+100)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dg {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = dg + 1
bb:
	k = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if k != 0 {
		goto bc
	}
	dh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dh + 13983
	fz = m.G14
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = m.Env.PyErr_Format(m, fA, dh+50000, b+16)
	a = m.M
bd:
	di = 0
	bu = di
	bv = u
	bw = 129
	bx = di
Z:
	dB = 0
	aO = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dB
	Fn6228(m, bu)
	a = m.M
	Fn6363(m, aO, b+88, b+92, b+96)
	a = m.M
	Fn6361(m, aO, b+76, b+80, b+84)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dC {
		goto aa
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dD
	if dD != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aa:
	fO = *(*int32)(unsafe.Add(a, uint32(b)+88))
	fP = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn6364(m, aO, fO, fP, fQ)
	a = m.M
	fR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	fS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	fT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn6273(m, aO, fR, fS, fT)
	a = m.M
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = O
	dH = dB
	dI = bv
	dJ = bw
	dK = bx
	goto az
be:
	bp = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bp {
		dk = bp
		goto bf
	}
	dj = bp + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = dj
	dk = dj
bf:
	fG = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 1 <= fG {
		goto bg
	}
	bt = dk
	dz = 0
bh:
	if 1073741823 < bt {
		goto ab
	}
	dA = bt + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dA
	if dA != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ab:
	fL = m.Env.PyThreadState_Get(m)
	a = m.M
	fM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	fN = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn6273(m, fL, fM, u, fN)
	a = m.M
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ai
	bu = ai
	bv = ai
	bw = 131
	bx = dz
	goto Z
bc:
	fC = m.G5
	if k != fC {
		goto be
	}
	fD = m.G1
	fE = m.G13
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	m.Env.PyErr_SetString(m, fF, fD+52642)
	a = m.M
	goto bd
bg:
	dl = 0
	bq = k + 16
	dm = dl
	dn = dl
bi:
	f = *(*int32)(unsafe.Add(a, uint32(bq)))
	do = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < do {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = do + 1
bj:
	Fn6228(m, dm)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dp {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dp + 1
bk:
	fH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fI = m.G22
	if fH == fI {
		goto bl
	}
	F = f
	aL = -2147483647
	aM = a0
	ah = 0
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	aN = Fn6243(m, F, aM, aL)
	a = m.M
	Fn6228(m, ah)
	a = m.M
	du = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < du {
		goto ac
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dv
	if dv != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ac:
	if aN != 0 {
		goto bm
	}
	bu = k
	bv = u
	bw = 130
	bx = f
	goto Z
ad:
	fK = *(*int32)(unsafe.Add(a, uint32(k)))
	bt = fK
	dz = f
	goto bh
bl:
	af = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dq {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dq + 1
bn:
	dr = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dr {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dr + 1
bo:
	br = 2
	bs = b + 68
	ds = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ds {
		F = af
		aL = br
		aM = bs
		ah = ag
		goto y
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dt
	if dt != 0 {
		F = af
		aL = br
		aM = bs
		ah = ag
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	F = af
	aL = br
	aM = bs
	ah = ag
	goto y
bm:
	dw = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dw {
		goto ae
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dx
	if dx != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ae:
	dy = dn + 1
	fJ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if dy < fJ {
		bq = bq + 4
		dm = f
		dn = dy
		goto bi
	}
	goto ad
	goto ad
}
func Fn6788(m *base.Module) int32 {
	a := m.M
	var aV, b, X, c, N, aW, aX, aY, aZ, a0, Y, O, a1, a2, a3, a4 int32
	var Z, P, a5, a6, a7, a8, aa, Q, a9, ba, bb, bc, bd, ab, R, be int32
	var U, bf, bg, bh, ac, j, bi, bj, bk, bl, bm, bn, bo, bp, bq, ad int32
	var k, br, bs, bt, bu, bv, bw, bx, by, bz, ae, l, bA, bB, bC, bD int32
	var bE, bF, bG, bH, bI, af, n, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int32
	var ag, o, bS, bT, bU, bV, bW, bX, bY, bZ, b0, ah, p, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ai, q, ca, cb, cc, cd, ce, cf, cg, ch int32
	var ci, aj, r, cj, ck, cl, cm, cn, co, cp, cq, cr, ak, s, cs, ct int32
	var cu, cv, cw, cx, cy, cz, cA, al, t, cB, cC, cD, cE, cF, cG, cH int32
	var cI, cJ, am, u, cK, cL, cM, cN, cO, cP, cQ, cR, cS, an, v, cT int32
	var cU, cV, cW, cX, cY, cZ, c0, c1, ao, w, c2, c3, c4, c5, c6, c7 int32
	var c8, c9, da, ap, x, db, dc, dd, de, df, dg, dh, di, dj, aq, y int32
	var dk, dl, dm, dn, do, dp, dq, dr, ds, ar, z, dt, du, dv, dw, dx int32
	var dy, dz, dA, dB, as, A, dC, dD, dE, dF, dG, dH, dI, dJ, dK, at int32
	var B, dL, dM, dN, dO, dP, dQ, dR, dS, dT, au, g, dU, dV, dW, dX int32
	var dY, dZ, d0, d1, d2, d3, d4, av, d, d5, d6, d7, d8, d9, ea, eb int32
	var aw, ax, ec, ed, ee, ef, ay, S, eg, eh, ei, ej, ek, az, I, el int32
	var em, en, eo, ep, eq, er, aA, h, es, et, eu, ev, ew, aB, ex, ey int32
	var ez, eA, aC, D, eB, eC, eD, eE, eF, eG, eH, eI, aD, K, eJ, eK int32
	var eL, eM, eN, eO, aE, E, eP, eQ, eR, eS, eT, eU, eV, eW, aF, F int32
	var eX, eY, eZ, aG, e0, e1, e2, e3, aH, f, e4, e5, e6, e7, e8, e9 int32
	var fa, fb, fc, fd, fe, ff, aI, e, fg, fh, fi, fj, fk, fl, fm, fn int32
	var fo, fp, fq, fr, fs, aJ, J, ft, fu, fv, fw, fx, fy, aK, i, fz int32
	var fA, fB, fC, fD, fE, fF, fG, fH, fI, aL, L, fJ, fK, fL, fM, fN int32
	var fO, aM, G, fP, fQ, fR, fS, fT, fU, fV, fW, aN, H, fX, fY, fZ int32
	var f0, f1, f2, f3, f4, aO, C, f5, f6, f7, f8, f9, ga, gb, gc, gd int32
	var aP, aQ, aR, V, aS, W, aT, aU, T int32
	var ge, gf, gg int64
	aV = m.G0
	b = aV - 208
	m.G0 = b
	X = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		T = X
		goto b
	}
	N = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[124])))
	aZ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[125])))
	a0 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[126])))
	Y = Fn6808(m, b+156, b+160, aY, aZ, a0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[127]))) = Y
	if Y == 0 {
		goto a
	}
	O = m.G1
	ge = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ge
	a1 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[124])))
	a3 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[130])))
	a4 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[131])))
	Z = Fn6808(m, b+152, b+160, a2, a3, a4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[132]))) = Z
	if Z == 0 {
		goto a
	}
	P = m.G1
	gf = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gf
	a5 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[124])))
	a7 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[130])))
	a8 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[134])))
	aa = Fn6808(m, b+148, b+160, a6, a7, a8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[135]))) = aa
	if aa == 0 {
		goto a
	}
	Q = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[124])))
	bc = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[125])))
	bd = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[126])))
	ab = Fn6808(m, b+144, b+160, bb, bc, bd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[138]))) = ab
	if ab == 0 {
		goto a
	}
	R = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = be
	U = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = U
	bf = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[124])))
	bh = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[126])))
	ac = Fn6808(m, b+140, b+160, bg, U, bh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[140]))) = ac
	if ac == 0 {
		goto a
	}
	j = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[124])))
	bp = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[145])))
	bq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[146])))
	ad = Fn6808(m, b+136, b+160, bo, bp, bq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[147]))) = ad
	if ad == 0 {
		goto a
	}
	k = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[124])))
	by = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[145])))
	bz = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[149])))
	ae = Fn6808(m, b+132, b+160, bx, by, bz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[150]))) = ae
	if ae == 0 {
		goto a
	}
	l = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[124])))
	bH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[145])))
	bI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[152])))
	af = Fn6808(m, b+128, b+160, bG, bH, bI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[153]))) = af
	if af == 0 {
		goto a
	}
	n = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[124])))
	bQ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[145])))
	bR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[155])))
	ag = Fn6808(m, b+124, b+160, bP, bQ, bR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[156]))) = ag
	if ag == 0 {
		goto a
	}
	o = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[124])))
	bZ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[145])))
	b0 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[152])))
	ah = Fn6808(m, b+120, b+160, bY, bZ, b0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[158]))) = ah
	if ah == 0 {
		goto a
	}
	p = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[124])))
	b8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[145])))
	b9 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[160])))
	ai = Fn6808(m, b+116, b+160, b7, b8, b9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[161]))) = ai
	if ai == 0 {
		goto a
	}
	q = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[124])))
	ch = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[145])))
	ci = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[163])))
	aj = Fn6808(m, b+112, b+160, cg, ch, ci, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[164]))) = aj
	if aj == 0 {
		goto a
	}
	r = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[124])))
	cq = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[145])))
	cr = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[166])))
	ak = Fn6808(m, b+108, b+160, cp, cq, cr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[167]))) = ak
	if ak == 0 {
		goto a
	}
	s = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[124])))
	cz = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[145])))
	cA = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[146])))
	al = Fn6808(m, b+104, b+160, cy, cz, cA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[169]))) = al
	if al == 0 {
		goto a
	}
	t = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[124])))
	cI = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[145])))
	cJ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[171])))
	am = Fn6808(m, b+100, b+160, cH, cI, cJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[172]))) = am
	if am == 0 {
		goto a
	}
	u = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[124])))
	cR = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[145])))
	cS = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[174])))
	an = Fn6808(m, b+96, b+160, cQ, cR, cS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[175]))) = an
	if an == 0 {
		goto a
	}
	v = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[124])))
	c0 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[145])))
	c1 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[177])))
	ao = Fn6808(m, b+92, b+160, cZ, c0, c1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[178]))) = ao
	if ao == 0 {
		goto a
	}
	w = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[124])))
	c9 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[145])))
	da = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[180])))
	ap = Fn6808(m, b+88, b+160, c8, c9, da, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[181]))) = ap
	if ap == 0 {
		goto a
	}
	x = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = de
	df = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[124])))
	di = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[145])))
	dj = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[177])))
	aq = Fn6808(m, b+84, b+160, dh, di, dj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[183]))) = aq
	if aq == 0 {
		goto a
	}
	y = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[124])))
	dr = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[145])))
	ds = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[185])))
	ar = Fn6808(m, b+80, b+160, dq, dr, ds, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[186]))) = ar
	if ar == 0 {
		goto a
	}
	z = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[124])))
	dA = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[145])))
	dB = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[188])))
	as = Fn6808(m, b+76, b+160, dz, dA, dB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[189]))) = as
	if as == 0 {
		goto a
	}
	A = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[124])))
	dJ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[145])))
	dK = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[191])))
	at = Fn6808(m, b+72, b+160, dI, dJ, dK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[192]))) = at
	if at == 0 {
		goto a
	}
	B = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[124])))
	dS = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[145])))
	dT = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[171])))
	au = Fn6808(m, b+68, b+160, dR, dS, dT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[194]))) = au
	if au == 0 {
		goto a
	}
	g = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[124])))
	d2 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[202])))
	d3 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[203])))
	d4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d4
	av = Fn6808(m, b+64, b+160, d1, d2, d3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[205]))) = av
	if av == 0 {
		goto a
	}
	d = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eb
	aw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ax
	ec = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[124])))
	ee = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[210])))
	ef = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[211])))
	ay = Fn6808(m, b+60, b+160, ed, ee, ef, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[212]))) = ay
	if ay == 0 {
		goto a
	}
	S = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[124])))
	ej = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[215])))
	ek = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[216])))
	az = Fn6808(m, b+56, b+160, ei, ej, ek, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[217]))) = az
	if az == 0 {
		goto a
	}
	I = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = el
	em = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = em
	en = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[124])))
	eq = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[215])))
	er = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[219])))
	aA = Fn6808(m, b+52, b+160, ep, eq, er, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[220]))) = aA
	if aA == 0 {
		goto a
	}
	h = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = es
	et = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ew
	aB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aB
	ex = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[124])))
	ez = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[215])))
	eA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[223])))
	aC = Fn6808(m, b+48, b+160, ey, ez, eA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[224]))) = aC
	if aC == 0 {
		goto a
	}
	D = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[124])))
	eH = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[228])))
	eI = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[229])))
	aD = Fn6808(m, b+44, b+160, eG, eH, eI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[230]))) = aD
	if aD == 0 {
		goto a
	}
	K = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[124])))
	eN = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[202])))
	eO = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[233])))
	aE = Fn6808(m, b+40, b+160, eM, eN, eO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[234]))) = aE
	if aE == 0 {
		goto a
	}
	E = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[124])))
	eV = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[237])))
	eW = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[238])))
	aF = Fn6808(m, b+36, b+160, eU, eV, eW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[239]))) = aF
	if aF == 0 {
		goto a
	}
	F = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eZ
	aG = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aG
	e0 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[124])))
	e2 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[243])))
	e3 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[244])))
	aH = Fn6808(m, b+32, b+160, e1, e2, e3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[245]))) = aH
	if aH == 0 {
		goto a
	}
	f = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[124])))
	fd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[250])))
	fe = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[251])))
	ff = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ff
	aI = Fn6808(m, b+28, b+160, fc, fd, fe, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[253]))) = aI
	if aI == 0 {
		goto a
	}
	e = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[124])))
	fr = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[260])))
	fs = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[261])))
	aJ = Fn6808(m, b+24, b+160, fq, fr, fs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[262]))) = aJ
	if aJ == 0 {
		goto a
	}
	J = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fu
	gg = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gg
	fv = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[124])))
	fx = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[265])))
	fy = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[266])))
	aK = Fn6808(m, b+20, b+160, fw, fx, fy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[267]))) = aK
	if aK == 0 {
		goto a
	}
	i = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[124])))
	fH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[271])))
	fI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[272])))
	aL = Fn6808(m, b+16, b+160, fG, fH, fI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[273]))) = aL
	if aL == 0 {
		goto a
	}
	L = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[124])))
	fN = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[276])))
	fO = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[277])))
	aM = Fn6808(m, b+12, b+160, fM, fN, fO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[278]))) = aM
	if aM == 0 {
		goto a
	}
	G = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[124])))
	fV = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[281])))
	fW = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[282])))
	aN = Fn6808(m, b+8, b+160, fU, fV, fW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[283]))) = aN
	if aN == 0 {
		goto a
	}
	H = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[124])))
	f3 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[285])))
	f4 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[286])))
	aO = Fn6808(m, b+4, b+160, f2, f3, f4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[287]))) = aO
	if aO == 0 {
		goto a
	}
	C = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[124])))
	gc = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[291])))
	gd = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[292])))
	aP = Fn6808(m, b, b+160, gb, gc, gd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[293]))) = aP
	if aP == 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		T = 0
		goto b
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	V = 0
	if aR == V {
		aU = V
		goto c
	}
	T = V
b:
	m.G0 = b + 208
	return T
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	T = aU
	goto b
a:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		T = X
		goto b
	}
	W = -1
	aT = aS + W
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		T = W
		goto b
	}
	aU = W
	goto c
}
func Fn6949(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d7, b, by, d8, at, bz, aT, bA, aU, bB, d9, ea, aV, bC, aW, bD int32
	var au, eb, ec, ed, ee, ef, bE, aX, aY, bF, eg, bG, bH, aZ, O, P int32
	var eh, ei, ej, ek, bI, el, bJ, e, w, em, bK, en, eo, t, bL, h int32
	var bM, ep, eq, a0, av, bN, a1, bO, bP, bQ, bR, bS, er, bT, es, bU int32
	var et, eu, n, bV, bW, S, bX, ev, ew, r, bY, bZ, b0, b1, b2, b3 int32
	var b4, ex, a2, ey, T, b5, b6, ez, eA, eB, b7, c, U, eC, b8, eD int32
	var eE, a3, b9, eF, a4, ca, a5, x, eG, eH, eI, eJ, eK, aw, cb, cc int32
	var eL, cd, eM, ax, a6, ce, cf, cg, ch, ci, V, cj, a7, a8, a9, eN int32
	var eO, ba, ck, eP, bb, cl, eQ, bc, cm, bd, y, eR, eS, eT, eU, eV int32
	var ay, cn, co, eW, eX, eY, eZ, e0, cp, e1, e2, e3, e4, e5, cq, e6 int32
	var e7, e8, e9, z, fa, fb, fc, fd, fe, az, cr, cs, be, bf, B, ct int32
	var ff, fg, bg, d, cu, cv, fh, cw, fi, cx, fj, fk, o, cy, cz, W int32
	var cA, fl, fm, Q, cB, cC, cD, cE, cF, cG, aA, cH, cI, cJ, cK, f int32
	var fn, fo, fp, fq, cL, cM, D, cN, fr, fs, cO, cP, cQ, aB, ft, cR int32
	var cS, cT, cU, bh, s, aC, p, A, fu, fv, cV, fw, bi, cW, bj, cX int32
	var cY, bk, bl, cZ, c0, fx, fy, fz, c1, c2, c3, c4, bm, g, aD, c5 int32
	var c6, fA, c7, fB, c8, fC, fD, u, bn, fE, c9, fF, da, fG, fH, E int32
	var fI, fJ, q, db, dc, bo, fK, dd, de, fL, fM, fN, fO, fP, fQ, fR int32
	var fS, fT, fU, fV, aE, fW, aF, bp, df, v, dg, fX, fY, fZ, dh, C int32
	var di, dj, f0, f1, f2, dk, dl, dm, R, dn, do, dp, dq, f3, bq, br int32
	var dr, X, Y, Z, F, ds, dt, du, dv, aG, dw, dx, dy, dz, dA, dB int32
	var dC, dD, dE, dF, dG, dH, dI, dJ, dK, bs, bt, bu, bv, aH, bw, bx int32
	var dL, dM, aa, ab, ac, ad, ae, af, dN, dO, ag, G, ah, ai, aj, ak int32
	var al, dP, dQ, aI, aJ, aK, aL, aM, aN, dR, dS, H, I, J, K, L int32
	var dT, dU, i, j, k, l, dV, N, am, an, dW, dX, aO, dY, dZ, aP int32
	var d0, d1, ao, aQ, f4, f5, f6, aR, d2, d3, aS, d4, d5, d6, ap, aq int32
	var f7 int64
	var f8, f9, ar, as float64
	_, _ = ed, f6
	d7 = m.G0
	b = d7 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	by = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d8
	f7 = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[295])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f7
	if l3 == 0 {
		goto E
	}
	at = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if at < 0 {
		goto g
	}
	if at == 0 {
		goto E
	}
	bz = l1 + l2<<2
	switch l2 {
	case 0:
		goto ap
	case 1:
		goto F
	case 2:
		goto aq
	default:
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = au + 12515
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = au + 21106
	eb = m.G13
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_Format(m, ec, au+104387, b)
	a = m.M
h:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aS == 0 {
		goto n
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < d4 {
		goto n
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = d5
	if d5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
n:
	d6 = m.G1
	Fn6807(m, d6+12471, 166, d6+839)
	a = m.M
	ap = b
	aq = 0
i:
	m.G0 = ap + 96
	return aq
g:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aR == 0 {
		goto h
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < d2 {
		goto h
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = d3
	if d3 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aQ + 12515
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aQ + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aQ + 21106
	f4 = m.G13
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = m.Env.PyErr_Format(m, f5, aQ+104387, b+32)
	a = m.M
	goto g
as:
	ao = O + 2
	goto f
at:
	ao = O + 3
	goto f
j:
	el = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[296])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+68))
	w = *(*int32)(unsafe.Add(a, uint32(b)+64))
	em = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(em)+72))
	if bK == 0 {
		goto au
	}
	en = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, w, bJ)
	a = m.M
	t = en
av:
	bL = 167
	h = 0
	if t != 0 {
		goto aw
	}
	i = b
	j = 0
	k = bL
	l = h
b:
	dV = m.G1
	Fn6807(m, dV+12471, k, dV+839)
	a = m.M
	N = i
	am = j
	an = l
ax:
	if am == 0 {
		goto o
	}
	dW = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dW {
		goto o
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dX
	if dX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
o:
	aO = *(*int32)(unsafe.Add(a, uint32(N)+64))
	if aO == 0 {
		goto p
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dY {
		goto p
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dZ
	if dZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
p:
	aP = *(*int32)(unsafe.Add(a, uint32(N)+68))
	if aP == 0 {
		ap = N
		aq = an
		goto i
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < d0 {
		ap = N
		aq = an
		goto i
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = d1
	if d1 != 0 {
		ap = N
		aq = an
		goto i
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	ap = N
	aq = an
	goto i
G:
	bE = (2 - l2) & 3
	if bE == 0 {
		aZ = l2
		goto ay
	}
	aX = l2
	aY = b + 64 + l2<<2
	bF = bE
az:
	eg = *(*int32)(unsafe.Add(a, uint32(aY)))
	if eg == 0 {
		ao = aX
		goto f
	}
	bG = aX + 1
	bH = bF + -1
	if bH != 0 {
		aX = bG
		aY = aY + 4
		bF = bH
		goto az
	}
	aZ = bG
ay:
	if uint32(l2+1) < 3 {
		goto j
	}
	O = aZ
	P = b + 64 + aZ<<2
aA:
	eh = *(*int32)(unsafe.Add(a, uint32(P)))
	if eh == 0 {
		ao = O
		goto f
	}
	ei = *(*int32)(unsafe.Add(a, uint32(P+4)))
	if ei != 0 {
		goto aB
	}
	ao = O + 1
	goto f
ap:
	ee = m.G1
	ef = Fn6927(m, l3, bz, b+72, b+64, l2, at, ee+12515)
	a = m.M
	if ef < 0 {
		goto g
	}
	goto G
E:
	if l2 != 2 {
		goto ar
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	bC = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bC {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bC + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bD {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bD + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aW
	goto j
F:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	bB = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bB {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bB + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aU
	d9 = m.G1
	ea = Fn6927(m, l3, bz, b+72, b+64, l2, at, d9+12515)
	a = m.M
	if ea < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto G
aq:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bA {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bA + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	goto F
aB:
	ej = *(*int32)(unsafe.Add(a, uint32(P+8)))
	if ej == 0 {
		goto as
	}
	ek = *(*int32)(unsafe.Add(a, uint32(P+12)))
	if ek == 0 {
		goto at
	}
	bI = O + 4
	if bI != 2 {
		O = bI
		P = P + 16
		goto aA
	}
	goto j
au:
	eo = m.Env.PyObject_GetAttr(m, w, bJ)
	a = m.M
	t = eo
	goto av
aw:
	bM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bM {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bM + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	ep = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	a0 = 0
	av = m.Env.PyObject_VectorcallMethod(m, eq, b+72, int32(-2147483646), a0)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bN {
		goto q
	}
	a1 = bN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a1
	if a1 != 0 {
		bP = a1
		goto aH
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bO {
		goto q
	}
	bP = bO
aH:
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bQ
	if bQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	if av == 0 {
		i = b
		j = a0
		k = bL
		l = h
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bR {
		goto H
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = bS
	if bS != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
H:
	er = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[231])))
	es = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(es)+72))
	if bU == 0 {
		goto aI
	}
	et = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, w, bT)
	a = m.M
	n = et
aJ:
	if n != 0 {
		goto aK
	}
	i = b
	j = a0
	k = 168
	l = h
	goto b
aI:
	eu = m.Env.PyObject_GetAttr(m, w, bT)
	a = m.M
	n = eu
	goto aJ
aK:
	bV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bV {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bV + 1
aL:
	bW = 0
	S = m.Env.PyList_New(m, bW)
	a = m.M
	if S != 0 {
		goto aM
	}
	bX = 0
	aa = bW
	ab = n
	ac = n
	ad = bX
	ae = 168
	af = bX
I:
	dN = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dN {
		ag = aa
		G = ab
		ah = b
		ai = ad
		aj = ae
		ak = h
		al = af
		goto r
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dO
	if dO != 0 {
		ag = aa
		G = ab
		ah = b
		ai = ad
		aj = ae
		ak = h
		al = af
		goto r
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	ag = aa
	G = ab
	ah = b
	ai = ad
	aj = ae
	ak = h
	al = af
r:
	if G == 0 {
		goto s
	}
	dP = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dP {
		goto s
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dQ
	if dQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
s:
	if al == 0 {
		H = ag
		I = ah
		J = ai
		K = aj
		L = ak
		goto t
	}
	aI = ag
	aJ = ah
	aK = ai
	aL = aj
	aM = ak
	aN = al
aN:
	dR = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dR {
		H = aI
		I = aJ
		J = aK
		K = aL
		L = aM
		goto t
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dS
	if dS != 0 {
		H = aI
		I = aJ
		J = aK
		K = aL
		L = aM
		goto t
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	H = aI
	I = aJ
	J = aK
	K = aL
	L = aM
t:
	if H == 0 {
		i = I
		j = J
		k = K
		l = L
		goto b
	}
	dT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dT {
		i = I
		j = J
		k = K
		l = L
		goto b
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dU
	if dU != 0 {
		i = I
		j = J
		k = K
		l = L
		goto b
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	i = I
	j = J
	k = K
	l = L
	goto b
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	r = m.Env.PyObject_VectorcallMethod(m, ew, b+72, int32(-2147483645), int32(0))
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bY {
		goto J
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bZ
	if bZ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	b0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b0 {
		goto K
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b1
	if b1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
K:
	b2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b2 {
		goto L
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b3
	if b3 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
L:
	if r == 0 {
		i = b
		j = 0
		k = 168
		l = h
		goto b
	}
	b4 = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[299])))
	a2 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[300])))
	ey = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, ex, a2, ey)
	a = m.M
	if T == 0 {
		goto aO
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b5 {
		c = T
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = b5 + 1
	c = T
M:
	U = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eC = m.G23
	if U != eC {
		goto aP
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eD = m.G23
	if b8 != eD {
		goto aQ
	}
	f8 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	f9 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_eq(f8, f9) != 0 {
		goto c
	}
	d = 1
a:
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cu {
		goto N
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cv
	if cv != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	if d != 0 {
		goto aR
	}
	f = r
u:
	fn = m.G12
	if f == fn {
		goto O
	}
	fo = m.G11
	if f == fo {
		goto O
	}
	fp = m.G5
	if f != fp {
		goto aS
	}
O:
	fq = m.G12
	cM = base.B2i32(f == fq)
aT:
	if cM == 0 {
		goto aU
	}
	D = m.Env.PyDict_New(m)
	a = m.M
	if D != 0 {
		goto aV
	}
	i = b
	j = f
	k = 172
	l = h
	goto b
aO:
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 == 0 {
		goto P
	}
	ez = m.G17
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = m.Env.PyErr_GivenExceptionMatches(m, b6, eA)
	a = m.M
	if eB != 0 {
		goto aW
	}
	i = b
	j = r
	k = 169
	l = h
	goto b
P:
	b7 = Fn6810(m, a2)
	a = m.M
	if b7 != 0 {
		c = b7
		goto M
	}
	i = b
	j = r
	k = 169
	l = h
	goto b
aW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
Q:
	dL = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dL {
		goto R
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dM
	if dM != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
R:
	if bu == 0 {
		ag = bs
		G = bt
		ah = b
		ai = bv
		aj = bw
		ak = h
		al = bx
		goto r
	}
	aa = bs
	ab = bt
	ac = bu
	ad = bv
	ae = bw
	af = bx
	goto I
S:
	bs = 0
	bt = dF
	bu = dG
	bv = dH
	aH = dI
	bw = dJ
	bx = dK
	goto Q
T:
	dE = 0
	dF = dE
	dG = dB
	dH = r
	dI = dC
	dJ = dD
	dK = dE
	goto S
U:
	dB = 0
	dC = dz
	dD = dA
	goto T
v:
	dz = c
	dA = 169
	goto U
w:
	d = base.B2i32(bg != 0)
	goto a
c:
	d = 0
	goto a
aX:
	ff = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bg = ff - fg
	goto w
d:
	ct = 0
	if ct <= B {
		d = B
		goto a
	}
	dB = ct
	dC = c
	dD = 169
	goto T
x:
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	B = be
	goto d
e:
	z = m.Env.PyObject_RichCompare(m, e, c, int32(3))
	a = m.M
	if z == 0 {
		goto v
	}
	fa = m.G12
	if z == fa {
		goto V
	}
	fb = m.G11
	if z == fb {
		goto V
	}
	fc = m.G5
	if z != fc {
		goto aY
	}
V:
	fd = m.G12
	az = base.B2i32(z == fd)
aZ:
	cr = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cr {
		B = az
		goto d
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cs
	if cs != 0 {
		B = az
		goto d
	}
	be = az
	bf = z
	goto x
aP:
	eL = m.G24
	if U != eL {
		goto a0
	}
	if e == c {
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eM = m.G24
	if cd != eM {
		goto a1
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ax != a6 {
		goto a2
	}
	V = int32(uint32(ax) >> 3)
a3:
	if V != 0 {
		goto a4
	}
	d = 0
	goto a
aQ:
	eE = m.G24
	if b8 != eE {
		goto e
	}
	ar = *(*float64)(unsafe.Add(a, uint32(e)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(a3) {
		goto a5
	}
	b9 = 1
	eF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_eq(ar, base.F64_convert_i32_s(eF*(b9-a3&3))) != 0 {
		goto c
	}
	d = b9
	goto a
a5:
	a4 = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(ar)<<1) {
		d = a4
		goto a
	}
	ca = a3 & 3
	if base.F64_ge(ar, float64(0)) == 0 {
		goto a6
	}
	a5 = 1
	if uint32(a5) < uint32(ca) {
		d = a5
		goto a
	}
	if base.F64_lt(ar, float64(1.073741824e+09)) != 0 {
		d = a5
		goto a
	}
a7:
	x = m.Env.PyObject_RichCompare(m, e, c, int32(3))
	a = m.M
	if x == 0 {
		goto v
	}
	eG = m.G12
	if x == eG {
		goto W
	}
	eH = m.G11
	if x == eH {
		goto W
	}
	eI = m.G5
	if x != eI {
		goto a8
	}
W:
	eJ = m.G12
	aw = base.B2i32(x == eJ)
a9:
	cb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cb {
		B = aw
		goto d
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cc
	if cc == 0 {
		be = aw
		bf = x
		goto x
	}
	B = aw
	goto d
a6:
	if ca == 0 {
		d = a4
		goto a
	}
	if base.F64_gt(ar, float64(-1.073741824e+09)) != 0 {
		d = a4
		goto a
	}
	goto a7
a8:
	eK = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	aw = eK
	goto a9
a0:
	eW = m.G25
	if U != eW {
		goto ba
	}
	if e == c {
		goto c
	}
	eX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eY = m.G25
	if eX != eY {
		goto e
	}
	eZ = m.Env.PyUnicode_Equal(m, e, c)
	a = m.M
	d = base.B2i32(eZ == 0)
	goto a
a1:
	eP = m.G23
	if cd != eP {
		goto e
	}
	as = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(bb) {
		goto bb
	}
	cl = 1
	eQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if base.F64_ne(as, base.F64_convert_i32_s(eQ*(cl-bb&3))) != 0 {
		d = cl
		goto a
	}
	goto c
a2:
	ce = 3
	cf = ax & ce
	if cf != a6&ce {
		d = 1
		goto a
	}
	cg = 1
	ch = 3
	ci = int32(uint32(ax) >> (uint(ch) % 32))
	if base.B2i32(ci-int32(uint32(a6)>>(uint(ch)%32)) != 0)&base.B2i32(cf != cg) != 0 {
		d = cg
		goto a
	}
	V = ci
	goto a3
a4:
	if V == 1 {
		goto aX
	}
	cj = V<<2 + 8
	a7 = e + cj
	a8 = c + cj
	a9 = V
bc:
	eN = *(*int32)(unsafe.Add(a, uint32(a7)))
	eO = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = eN - eO
	if uint32(a9) < 2 {
		bg = ba
		goto w
	}
	ck = -4
	if ba == 0 {
		a7 = a7 + ck
		a8 = a8 + ck
		a9 = a9 + -1
		goto bc
	}
	bg = ba
	goto w
bb:
	bc = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(as)<<1) {
		d = bc
		goto a
	}
	cm = bb & 3
	if base.F64_ge(as, float64(0)) == 0 {
		goto bd
	}
	bd = 1
	if uint32(bd) < uint32(cm) {
		d = bd
		goto a
	}
	if base.F64_lt(as, float64(1.073741824e+09)) != 0 {
		d = bd
		goto a
	}
be:
	y = m.Env.PyObject_RichCompare(m, e, c, int32(3))
	a = m.M
	if y == 0 {
		goto v
	}
	eR = m.G12
	if y == eR {
		goto X
	}
	eS = m.G11
	if y == eS {
		goto X
	}
	eT = m.G5
	if y != eT {
		goto bf
	}
X:
	eU = m.G12
	ay = base.B2i32(y == eU)
bg:
	cn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cn {
		B = ay
		goto d
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = co
	if co == 0 {
		be = ay
		bf = y
		goto x
	}
	B = ay
	goto d
bd:
	if cm == 0 {
		d = bc
		goto a
	}
	if base.F64_gt(as, float64(-1.073741824e+09)) != 0 {
		d = bc
		goto a
	}
	goto be
bf:
	eV = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	ay = eV
	goto bg
ba:
	e0 = m.G39
	if U != e0 {
		goto bh
	}
	if e == c {
		goto c
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e1 = m.G39
	if cp != e1 {
		goto bi
	}
	e2 = Fn6950(m, e, c)
	a = m.M
	d = e2
	goto a
bh:
	e5 = m.G40
	if U != e5 {
		goto e
	}
	if e == c {
		goto c
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e6 = m.G40
	if cq != e6 {
		goto bj
	}
	e7 = Fn6952(m, e, c)
	a = m.M
	d = e7
	goto a
bi:
	e3 = m.G40
	if cp != e3 {
		goto e
	}
	e4 = Fn6951(m, e, c)
	a = m.M
	d = e4
	goto a
bj:
	e8 = m.G39
	if cq != e8 {
		goto e
	}
	e9 = Fn6953(m, e, c)
	a = m.M
	d = e9
	goto a
aY:
	fe = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	az = fe
	goto aZ
aR:
	fh = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[231])))
	fi = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(fi)+72))
	if cx == 0 {
		goto bk
	}
	fj = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, w, cw)
	a = m.M
	o = fj
bl:
	if o != 0 {
		goto bm
	}
	i = b
	j = r
	k = 170
	l = h
	goto b
bk:
	fk = m.Env.PyObject_GetAttr(m, w, cw)
	a = m.M
	o = fk
	goto bl
bm:
	cy = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cy {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cy + 1
bn:
	cz = 0
	W = m.Env.PyList_New(m, cz)
	a = m.M
	if W == 0 {
		aa = cz
		ab = 0
		ac = o
		ad = r
		ae = 170
		af = o
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W
	cA = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	Q = m.Env.PyObject_VectorcallMethod(m, fm, b+72, int32(-2147483645), int32(0))
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cB {
		goto Y
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cC
	if cC != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Y:
	cD = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cD {
		goto Z
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cE
	if cE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
Z:
	cF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cF {
		goto aa
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cG
	if cG != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aa:
	if Q == 0 {
		i = b
		j = r
		k = 170
		l = h
		goto b
	}
	aA = Fn6947(m, r, Q, 1)
	a = m.M
	if aA == 0 {
		dz = Q
		dA = 170
		goto U
	}
	cH = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cH {
		goto ab
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cI
	if cI != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ab:
	cJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cJ {
		f = aA
		goto u
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cK
	if cK != 0 {
		f = aA
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	f = aA
	goto u
aS:
	cL = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= cL {
		cM = cL
		goto aT
	}
	i = b
	j = f
	k = 171
	l = h
	goto b
ac:
	dF = 0
	dG = dw
	dH = f
	dI = dx
	dJ = dy
	dK = D
	goto S
k:
	N = b
	am = f
	an = aG
	goto ax
y:
	p = 0
	A = bh
z:
	if aC != 0 {
		goto bo
	}
	fu = *(*int32)(unsafe.Add(a, uint32(s)+4))
	fv = m.G37
	cV = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if fu != fv {
		goto bp
	}
	if cV <= A {
		goto l
	}
	fw = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(fw+A<<2)))
	cW = *(*int32)(unsafe.Add(a, uint32(bi)))
	if cW < 1073741824 {
		cY = cW
		bk = bi
		goto ad
	}
	bl = bi
ae:
	g = bl
	aD = A + 1
bq:
	if p == 0 {
		goto A
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c5 {
		goto A
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c6
	if c6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
A:
	fA = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[196])))
	fB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(fB)+72))
	if c8 == 0 {
		goto br
	}
	fC = m.T0[c8].(func(*base.Module, int32, int32) int32)(m, g, c7)
	a = m.M
	u = fC
bs:
	bn = 0
	if u == bn {
		bq = bn
		br = g
		goto B
	}
	fE = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[196])))
	fF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	da = *(*int32)(unsafe.Add(a, uint32(fF)+72))
	if da == 0 {
		goto bt
	}
	fG = m.T0[da].(func(*base.Module, int32, int32) int32)(m, g, c9)
	a = m.M
	E = fG
bu:
	if E != 0 {
		goto bv
	}
	X = 0
	Y = u
	Z = bn
	F = g
m:
	ds = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ds {
		goto af
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dt
	if dt != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
af:
	bs = X
	bt = Y
	bu = Z
	bv = f
	aH = s
	bw = 172
	bx = D
	goto Q
aU:
	cS = m.G5
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < cT {
		aG = cS
		goto k
	}
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(cU))) = cT + 1
	aG = cU
	goto k
aV:
	cN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fr = m.G37
	if cN == fr {
		goto bw
	}
	fs = m.G32
	if cN != fs {
		goto bx
	}
bw:
	cO = 0
	cP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cP {
		bh = cO
		s = f
		aC = cO
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cP + 1
	cQ = 0
	bh = cQ
	s = f
	aC = cQ
	goto y
bx:
	aB = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if aB == 0 {
		aI = 0
		aJ = b
		aK = f
		aL = 172
		aM = h
		aN = D
		goto aN
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(ft)+112))
	if cR != 0 {
		bh = -1
		s = aB
		aC = cR
		goto y
	}
	dw = 0
	dx = aB
	dy = 172
	goto ac
by:
	du = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < du {
		p = g
		A = aD
		goto z
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dv
	if dv != 0 {
		p = g
		A = aD
		goto z
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	p = g
	A = aD
	goto z
B:
	dr = 0
	X = dr
	Y = dr
	Z = bq
	F = br
	goto m
C:
	aG = D
	goto k
bz:
	bm = 0
	if p == bm {
		goto bA
	}
	bq = bm
	br = p
	goto B
l:
	c1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c1 {
		goto ag
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c2
	if c2 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ag:
	if p == 0 {
		goto C
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c3 {
		goto C
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c4
	if c4 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	aG = D
	goto k
bo:
	cZ = m.T0[aC].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if cZ != 0 {
		g = cZ
		aD = A
		goto bq
	}
	c0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c0 == 0 {
		goto l
	}
	fx = m.G27
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = Fn6831(m, c0, fy)
	a = m.M
	if fz == 0 {
		goto bz
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
ad:
	*(*int32)(unsafe.Add(a, uint32(bk))) = cY + 1
	bl = bk
	goto ae
bp:
	if cV <= A {
		goto l
	}
	bj = *(*int32)(unsafe.Add(a, uint32(s+16+A<<2)))
	cX = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cX {
		bl = bj
		goto ae
	}
	cY = cX
	bk = bj
	goto ad
bA:
	dw = bm
	dx = s
	dy = 172
	goto ac
br:
	fD = m.Env.PyObject_GetAttr(m, g, c7)
	a = m.M
	u = fD
	goto bs
bt:
	fH = m.Env.PyObject_GetAttr(m, g, c9)
	a = m.M
	E = fH
	goto bu
bv:
	fI = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	q = Fn6806(m, fJ, b+92, -2147483647)
	a = m.M
	if q == 0 {
		X = 0
		Y = u
		Z = E
		F = g
		goto m
	}
	db = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < db {
		goto ah
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dc
	if dc != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ah:
	bo = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fK = m.G25
	if bo != fK {
		goto bB
	}
	dd = *(*int32)(unsafe.Add(a, uint32(q)))
	if dd <= 1073741823 {
		goto bC
	}
	v = q
D:
	dg = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fY
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	fZ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(v)+16))
	C = Fn6946(m, b+72, 3, fZ+18, dh<<25>>31+int32(uint32(dh)>>2)&7)
	a = m.M
	if C != 0 {
		goto bD
	}
	X = 0
	Y = u
	Z = v
	F = g
	goto m
ai:
	dn = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dn {
		goto aj
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = do
	if do != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aj:
	dp = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dp {
		goto ak
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dq
	if dq != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ak:
	f3 = m.Env.PyDict_SetItem(m, D, R, g)
	a = m.M
	if f3 == 0 {
		goto by
	}
	bq = R
	br = g
	goto B
al:
	X = dm
	Y = u
	Z = 0
	F = g
	goto m
am:
	if 1073741823 < bp {
		v = aF
		goto D
	}
	df = bp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = df
	if df != 0 {
		v = aF
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	v = aF
	goto D
bB:
	fL = m.G24
	if bo != fL {
		goto bE
	}
	fM = m.G24
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+44))
	fO = m.T0[fN].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	aE = fO
an:
	if aE == 0 {
		dm = q
		goto al
	}
	fW = *(*int32)(unsafe.Add(a, uint32(q)))
	aF = aE
	bp = fW
	goto am
bC:
	de = dd + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = de
	aF = q
	bp = de
	goto am
bE:
	fP = m.G23
	if bo == fP {
		fQ = m.G23
		fR = *(*int32)(unsafe.Add(a, uint32(fQ)+44))
		fS = m.T0[fR].(func(*base.Module, int32) int32)(m, q)
		a = m.M
		aE = fS
		goto an
	}
	fT = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[305])))
	fV = m.Env.PyObject_Format(m, q, fU)
	a = m.M
	aE = fV
	goto an
bD:
	di = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < di {
		goto ao
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dj
	if dj != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ao:
	f0 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[306])))
	f2 = m.Env.PyObject_GetOptionalAttr(m, u, f1, b+88)
	a = m.M
	if f2 != 0 {
		goto bF
	}
	dk = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dk {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = dk + 1
bG:
	R = C
	goto ai
bF:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dl != 0 {
		R = dl
		goto ai
	}
	dm = C
	goto al
}
func Fn8454(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ex, b, aA, ey, aB, bR, bm, bS, bn, ez, eA, bo, eB, eC, eD, eE int32
	var aC, eF, eG, eH, bp, eI, eJ, eK, aD, eL, eM, eN, aE, i, h, bT int32
	var A, bU, bV, g, bW, eO, eP, B, bX, eQ, eR, d, G, bY, bZ, b0 int32
	var eS, eT, bq, e, b1, b2, b3, eU, eV, b4, b5, aF, b6, eW, b7, br int32
	var b8, b9, H, eX, eY, eZ, e0, ca, cb, cc, e1, e2, e3, aG, cd, bs int32
	var ce, bt, cf, cg, I, J, ch, ci, j, cj, ck, e4, bu, q, K, cl int32
	var e5, e6, cm, cn, co, cp, cq, cr, f, c, cs, ct, cu, e7, bv, e8 int32
	var L, cv, cw, e9, fa, fb, cx, n, cy, fc, bw, fd, N, cz, cA, cB int32
	var fe, ff, fg, bx, fh, O, by, cC, fi, cD, fj, cE, cF, fk, cG, fl int32
	var cH, fm, fn, cI, cJ, cK, cL, fo, bz, fp, P, cM, cN, cO, fq, fr int32
	var fs, bA, ft, Q, bB, cP, fu, cQ, fv, cR, fw, cS, cT, cU, cV, cW int32
	var cX, k, l, cY, fx, cZ, fy, c0, fz, fA, C, bC, fB, fC, R, S int32
	var c1, c2, bD, bE, c3, c4, o, r, aH, aI, c5, D, c6, c7, c8, c9 int32
	var da, db, dc, dd, de, fD, df, fE, dg, fF, fG, p, fH, dh, fI, di int32
	var fJ, fK, s, fL, fM, bF, bG, dj, dk, dl, dm, E, dn, do, t, fN int32
	var u, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, aJ, dB, dC int32
	var dD, dE, dF, dG, dH, fO, dI, dJ, fP, fQ, fR, aK, bH, bI, bJ, bK int32
	var bL, bM, bN, bO, bP, T, U, V, W, X, Y, Z, aa, ab, dK, dL int32
	var ac, ad, ae, af, ag, ah, ai, aj, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var dM, dN, ak, al, am, an, ao, ap, aq, aT, aU, aV, aW, aX, aY, aZ int32
	var dO, dP, a0, a1, a2, a3, a4, v, dQ, dR, dS, ar, w, dT, dU, dV int32
	var a5, a6, a7, a8, a9, dW, as, at, au, x, y, dX, dY, dZ, d0, d1 int32
	var d2, av, aw, ax, d3, d4, F, z, d5, d6, ba, d7, d8, bb, d9, ea int32
	var bc, eb, ec, bd, ed, ee, be, ef, eg, bf, eh, ei, ay, ej, fS, fT int32
	var fU, fV, fW, bg, ek, el, bh, em, en, bi, eo, ep, bj, eq, er, bk int32
	var es, et, bl, eu, ev, ew, az int32
	var bQ, fX, fY, fZ int64
	_, _, _, _, _, _, _ = eE, eH, eN, e0, e3, fR, fW
	ex = m.G0
	b = ex - 224
	m.G0 = b
	bQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bQ
	aA = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ey
	fX = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fZ
	if l3 == 0 {
		goto G
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aB < 0 {
		goto a
	}
	if aB == 0 {
		goto G
	}
	bR = l1 + l2<<2
	switch l2 {
	case 0:
		goto at
	case 1:
		goto au
	default:
	}
av:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aC + 34757
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aC + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aC + 104795
	eF = m.G13
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_Format(m, eG, aC+104387, b+16)
	a = m.M
c:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bh == 0 {
		goto j
	}
	em = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < em {
		goto j
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = en
	if en != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
j:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bi == 0 {
		goto k
	}
	eo = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < eo {
		goto k
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = ep
	if ep != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
k:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bj == 0 {
		goto l
	}
	eq = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < eq {
		goto l
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = er
	if er != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
l:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bk == 0 {
		goto m
	}
	es = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < es {
		goto m
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = et
	if et != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
m:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bl == 0 {
		goto n
	}
	eu = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < eu {
		goto n
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = ev
	if ev != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
n:
	ew = m.G1
	Fn8287(m, ew+34727, 483, ew+1665)
	a = m.M
	az = 0
d:
	m.G0 = b + 224
	return az
a:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bg == 0 {
		goto c
	}
	ek = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ek {
		goto c
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = el
	if el != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	goto c
H:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aE != 0 {
		goto aw
	}
	ay = b + 176 | 4
e:
	ej = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(ay)))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ej + 34757
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fT
	fU = m.G13
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = m.Env.PyErr_Format(m, fV, ej+91793, b+48)
	a = m.M
	goto a
at:
	bp = 0
	eI = m.G1
	eJ = Fn8405(m, l3, bR, b+176, bp, b+144, l2, aB, eI+34757, bp)
	a = m.M
	if eJ < bp {
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if eK != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b+128))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aD + 34757
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aD + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aD + 104795
	eL = m.G13
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_Format(m, eM, aD+104387, b+112)
	a = m.M
	goto a
G:
	if l2 != 1 {
		goto av
	}
	bo = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bo + 34757
	eB = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eB
	eC = m.G13
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_Format(m, eD, bo+91793, b)
	a = m.M
	goto a
au:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	bS = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < bS {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = bS + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bm
	bn = 0
	ez = m.G1
	eA = Fn8405(m, l3, bR, b+176, bn, b+144, l2, aB, ez+34757, bn)
	a = m.M
	if eA < bn {
		goto a
	}
	goto H
aw:
	i = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if i == 0 {
		ay = b + 176 | 8
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if h == 0 {
		ay = b + 176 | 12
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bT == 0 {
		ay = b + 192
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if A == 0 {
		ay = b + 196
		goto e
	}
	bU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= bU {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bU + 1
ay:
	bV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bV {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bV + 1
az:
	g = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bW = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[313])))
	B = Fn8271(m, eP, b+176, 1)
	a = m.M
	if B != 0 {
		goto aA
	}
	bX = m.G1
	Fn8287(m, bX+34727, 493, bX+1665)
	a = m.M
	av = i
	aw = h
	ax = 0
I:
	d3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < d3 {
		F = aw
		z = ax
		goto o
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = d4
	if d4 != 0 {
		F = aw
		z = ax
		goto o
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	F = aw
	z = ax
o:
	d5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < d5 {
		goto J
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = d6
	if d6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
J:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ba == 0 {
		goto p
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < d7 {
		goto p
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = d8
	if d8 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
p:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bb == 0 {
		goto q
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < d9 {
		goto q
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = ea
	if ea != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
q:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bc == 0 {
		goto r
	}
	eb = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eb {
		goto r
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ec
	if ec != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
r:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bd == 0 {
		goto s
	}
	ed = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ed {
		goto s
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ee
	if ee != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
s:
	be = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if be == 0 {
		goto t
	}
	ef = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ef {
		goto t
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = eg
	if eg != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
t:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bf == 0 {
		az = z
		goto d
	}
	eh = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eh {
		az = z
		goto d
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = ei
	if ei != 0 {
		az = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	az = z
	goto d
aA:
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[312])))
	d = Fn8272(m, B, eR)
	a = m.M
	if d != 0 {
		goto aB
	}
	ar = 493
	w = B
f:
	dT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dT {
		goto K
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dU
	if dU != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
K:
	dV = m.G1
	Fn8287(m, dV+34727, ar, dV+1665)
	a = m.M
	a5 = 0
	if d != 0 {
		as = i
		at = h
		au = a5
		x = a5
		y = a5
		goto g
	}
	av = i
	aw = h
	ax = a5
	goto I
g:
	dX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dX {
		goto L
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dY
	if dY != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
L:
	if x == 0 {
		goto u
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dZ {
		goto u
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d0
	if d0 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
u:
	if y == 0 {
		goto v
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d1 {
		goto v
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d2
	if d2 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	if as == 0 {
		F = at
		z = au
		goto o
	}
	av = as
	aw = at
	ax = au
	goto I
h:
	dW = m.G1
	Fn8287(m, dW+34727, a6, dW+1665)
	a = m.M
	as = a7
	at = h
	au = 0
	x = a8
	y = a9
	goto g
aB:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = G + 1
	if G == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	bY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bY {
		goto M
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bZ
	if bZ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
M:
	b0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = b0 + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aE
	eS = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = g
	bq = 0
	e = m.Env.PyObject_VectorcallMethod(m, eT, b+176, int32(-2147483643), bq)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b1 {
		goto N
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b2
	if b2 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	if e == 0 {
		a6 = 495
		a7 = i
		a8 = 0
		a9 = bq
		goto h
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eU = m.G32
	if b3 == eU {
		goto aD
	}
	eV = m.G37
	if b3 != eV {
		goto aE
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b4 != 2 {
		H = b4
		goto O
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < b6 {
		b7 = b5
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = b6 + 1
	eW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b7 = eW
aF:
	br = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(br)))
	if b8 <= 1073741823 {
		bt = br
		cf = aF
		cg = b8
		goto P
	}
	I = br
	J = aF
Q:
	ch = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ch {
		f = I
		c = J
		goto i
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ci
	if ci == 0 {
		cp = e
		cq = I
		cr = J
		goto R
	}
	f = I
	c = J
i:
	cs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cs {
		goto S
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ct
	if ct != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	cu = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[315])))
	bv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[316])))
	e8 = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, e7, bv, e8)
	a = m.M
	if L == 0 {
		goto aG
	}
	cv = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cv {
		n = L
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cv + 1
	n = L
T:
	cy = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[315])))
	bw = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[317])))
	fd = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, fc, bw, fd)
	a = m.M
	if N == 0 {
		goto aH
	}
	cz = *(*int32)(unsafe.Add(a, uint32(N)))
	if cz < 1073741824 {
		goto aI
	}
	if f == N {
		goto x
	}
U:
	cL = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[315])))
	bz = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[316])))
	fp = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, fo, bz, fp)
	a = m.M
	if P == 0 {
		goto aJ
	}
	cM = *(*int32)(unsafe.Add(a, uint32(P)))
	if cM < 1073741824 {
		goto aK
	}
	if f != P {
		goto y
	}
V:
	k = f
	l = n
b:
	cY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cY {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cY + 1
aL:
	fx = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[318])))
	fy = *(*int32)(unsafe.Add(a, uint32(A)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(fy)+72))
	if c0 == 0 {
		goto aM
	}
	fz = m.T0[c0].(func(*base.Module, int32, int32) int32)(m, A, cZ)
	a = m.M
	C = fz
aN:
	if C != 0 {
		goto aO
	}
	bC = 0
	T = k
	U = h
	V = bC
	W = 502
	X = c
	Y = l
	Z = bC
	aa = bC
	ab = d
W:
	dK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dK {
		ac = T
		ad = U
		ae = V
		af = W
		ag = X
		ah = Y
		ai = Z
		aj = aa
		goto z
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dL
	if dL != 0 {
		ac = T
		ad = U
		ae = V
		af = W
		ag = X
		ah = Y
		ai = Z
		aj = aa
		goto z
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	ac = T
	ad = U
	ae = V
	af = W
	ag = X
	ah = Y
	ai = Z
	aj = aa
z:
	if ae == 0 {
		ak = ac
		al = ad
		am = af
		an = ag
		ao = ah
		ap = ai
		aq = aj
		goto A
	}
	aL = ac
	aM = ad
	aN = ae
	aO = af
	aP = ag
	aQ = ah
	aR = ai
	aS = aj
aP:
	dM = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dM {
		ak = aL
		al = aM
		am = aO
		an = aP
		ao = aQ
		ap = aR
		aq = aS
		goto A
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dN
	if dN != 0 {
		ak = aL
		al = aM
		am = aO
		an = aP
		ao = aQ
		ap = aR
		aq = aS
		goto A
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	ak = aL
	al = aM
	am = aO
	an = aP
	ao = aQ
	ap = aR
	aq = aS
A:
	if aq == 0 {
		a0 = ak
		a1 = al
		a2 = am
		a3 = an
		a4 = ao
		v = ap
		goto B
	}
	aT = ak
	aU = al
	aV = am
	aW = an
	aX = ao
	aY = ap
	aZ = aq
aQ:
	dO = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dO {
		a0 = aT
		a1 = aU
		a2 = aV
		a3 = aW
		a4 = aX
		v = aY
		goto B
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dP
	if dP != 0 {
		a0 = aT
		a1 = aU
		a2 = aV
		a3 = aW
		a4 = aX
		v = aY
		goto B
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	a0 = aT
	a1 = aU
	a2 = aV
	a3 = aW
	a4 = aX
	v = aY
B:
	if v == 0 {
		goto C
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dQ {
		goto C
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dR
	if dR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	dS = m.G1
	Fn8287(m, dS+34727, a2, dS+1665)
	a = m.M
	as = a0
	at = a1
	au = 0
	x = a3
	y = a4
	goto g
X:
	if bP == 0 {
		ac = bH
		ad = bI
		ae = bJ
		af = bK
		ag = bL
		ah = bM
		ai = bN
		aj = bO
		goto z
	}
	T = bH
	U = bI
	V = bJ
	W = bK
	X = bL
	Y = bM
	Z = bN
	aa = bO
	ab = bP
	goto W
Y:
	dG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dG {
		goto Z
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dH
	if dH != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Z:
	fO = Fn8426(m)
	a = m.M
	if fO != 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dF
	dI = m.G1
	if q != 0 {
		goto aS
	}
	dJ = 21106
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dI + dJ
	fP = m.G26
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = m.Env.PyErr_Format(m, fQ, dI+41674, b+96)
	a = m.M
aR:
	aK = 0
	bH = i
	bI = h
	bJ = aK
	bK = 495
	bL = 0
	bM = aK
	bN = aK
	bO = aK
	bP = q
	goto X
R:
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
	f = cq
	c = cr
	goto i
aE:
	j = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if j != 0 {
		goto aU
	}
	ar = 495
	w = e
	goto f
P:
	*(*int32)(unsafe.Add(a, uint32(bt))) = cg + 1
	I = bt
	J = cf
	goto Q
aV:
	aG = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cd {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cd + 1
aW:
	bs = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741824 <= ce {
		I = bs
		J = aG
		goto Q
	}
	bt = bs
	cf = aG
	cg = ce
	goto P
O:
	if H < 3 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	eX = m.G1
	eY = m.G26
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = m.Env.PyErr_Format(m, eZ, eX+104471, b+64)
	a = m.M
	ar = 495
	w = e
	goto f
aD:
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b9 == 2 {
		goto aV
	}
	H = b9
	goto O
aX:
	ca = 495
	if H < 0 {
		ar = ca
		w = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	cb = m.G1
	if H == 1 {
		goto aY
	}
	cc = 21106
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cb + cc
	e1 = m.G26
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = m.Env.PyErr_Format(m, e2, cb+41674, b+80)
	a = m.M
	ar = ca
	w = e
	goto f
aY:
	cc = 104795
	goto aZ
aU:
	cj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cj {
		goto aa
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ck
	if ck != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aa:
	e4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(e4)+112))
	q = m.T0[bu].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if q == 0 {
		dF = 0
		goto Y
	}
	K = m.T0[bu].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if K == 0 {
		dF = 1
		goto Y
	}
	cl = 0
	e5 = m.T0[bu].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	e6 = Fn8424(m, e5)
	a = m.M
	if !(cl <= e6) {
		cm = 0
		T = i
		U = h
		V = K
		W = 495
		X = cm
		Y = cm
		Z = cl
		aa = j
		ab = q
		goto W
	}
	cn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cn {
		f = K
		c = q
		goto i
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = co
	if co != 0 {
		f = K
		c = q
		goto i
	}
	cp = j
	cq = K
	cr = q
	goto R
ab:
	a6 = 496
	a7 = f
	a8 = c
	a9 = bq
	goto h
aG:
	cw = m.Env.PyErr_Occurred(m)
	a = m.M
	if cw == 0 {
		goto a0
	}
	e9 = m.G17
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = m.Env.PyErr_GivenExceptionMatches(m, cw, fa)
	a = m.M
	if fb == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a0:
	cx = Fn8290(m, bv)
	a = m.M
	if cx == 0 {
		goto ab
	}
	n = cx
	goto T
ac:
	a6 = cX
	a7 = f
	a8 = c
	a9 = n
	goto h
ad:
	cX = 500
	goto ac
ae:
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
	k = cU
	l = cW
	goto b
af:
	cX = 497
	goto ac
x:
	fi = m.G12
	cD = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < cD {
		goto a1
	}
	fj = m.G12
	*(*int32)(unsafe.Add(a, uint32(fj))) = cD + 1
a1:
	cE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cE {
		goto ag
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cF
	if cF != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ag:
	fk = m.G5
	cG = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < cG {
		goto a2
	}
	fl = m.G5
	*(*int32)(unsafe.Add(a, uint32(fl))) = cG + 1
a2:
	cH = *(*int32)(unsafe.Add(a, uint32(f)))
	fm = m.G5
	fn = m.G12
	if 1073741823 < cH {
		k = fm
		l = fn
		goto b
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cI
	cJ = m.G5
	cK = m.G12
	if cI == 0 {
		cU = cJ
		cV = f
		cW = cK
		goto ae
	}
	k = cJ
	l = cK
	goto b
ah:
	if 1073741823 < by {
		goto ai
	}
	cC = by + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cC
	if cC != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	if f != O {
		goto U
	}
	goto x
aH:
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB == 0 {
		goto a3
	}
	fe = m.G17
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.Env.PyErr_GivenExceptionMatches(m, cB, ff)
	a = m.M
	if fg == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	bx = Fn8290(m, bw)
	a = m.M
	if bx == 0 {
		goto af
	}
	fh = *(*int32)(unsafe.Add(a, uint32(bx)))
	O = bx
	by = fh
	goto ah
aI:
	cA = cz + 1
	*(*int32)(unsafe.Add(a, uint32(N))) = cA
	O = N
	by = cA
	goto ah
ai:
	if f != O {
		goto U
	}
	goto x
y:
	fu = m.G11
	cQ = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < cQ {
		goto a4
	}
	fv = m.G11
	*(*int32)(unsafe.Add(a, uint32(fv))) = cQ + 1
a4:
	cR = *(*int32)(unsafe.Add(a, uint32(n)))
	fw = m.G11
	if cR <= 1073741823 {
		goto a5
	}
	k = f
	l = fw
	goto b
aj:
	if 1073741823 < bB {
		goto ak
	}
	cP = bB + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cP
	if cP != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	if f == Q {
		goto V
	}
	goto y
aJ:
	cO = m.Env.PyErr_Occurred(m)
	a = m.M
	if cO == 0 {
		goto a6
	}
	fq = m.G17
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = m.Env.PyErr_GivenExceptionMatches(m, cO, fr)
	a = m.M
	if fs == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a6:
	bA = Fn8290(m, bz)
	a = m.M
	if bA == 0 {
		goto ad
	}
	ft = *(*int32)(unsafe.Add(a, uint32(bA)))
	Q = bA
	bB = ft
	goto aj
aK:
	cN = cM + 1
	*(*int32)(unsafe.Add(a, uint32(P))) = cN
	Q = P
	bB = cN
	goto aj
ak:
	if f == Q {
		goto V
	}
	goto y
a5:
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cS
	cT = m.G11
	if cS != 0 {
		k = f
		l = cT
		goto b
	}
	cU = f
	cV = n
	cW = cT
	goto ae
aM:
	fA = m.Env.PyObject_GetAttr(m, A, cZ)
	a = m.M
	C = fA
	goto aN
aO:
	fB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fC = m.G22
	if fB == fC {
		goto a7
	}
	o = 0
	r = d
	aH = -2147483644
	aI = b + 176 | 4
D:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = o
	c5 = 0
	D = Fn8274(m, r, aI, aH, c5)
	a = m.M
	if o == c5 {
		goto E
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c6 {
		goto E
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c7
	if c7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
E:
	c8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c8 {
		goto al
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c9
	if c9 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
al:
	da = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < da {
		goto am
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = db
	if db != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
am:
	if D != 0 {
		goto a8
	}
	a6 = 502
	a7 = k
	a8 = c
	a9 = l
	goto h
a7:
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c1 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = c1 + 1
a9:
	c2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c2 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = c2 + 1
ba:
	bD = 5
	bE = b + 176
	c3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c3 {
		o = S
		r = R
		aH = bD
		aI = bE
		goto D
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c4
	if c4 != 0 {
		o = S
		r = R
		aH = bD
		aI = bE
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = S
	r = R
	aH = bD
	aI = bE
	goto D
a8:
	dc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dc {
		goto an
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dd
	if dd != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
an:
	de = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < de {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = de + 1
bb:
	fD = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[319])))
	fE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(fE)+72))
	if dg == 0 {
		goto bc
	}
	fF = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, c, df)
	a = m.M
	p = fF
bd:
	if p != 0 {
		goto be
	}
	aT = k
	aU = D
	aV = 507
	aW = c
	aX = l
	aY = 0
	aZ = g
	goto aQ
bc:
	fG = m.Env.PyObject_GetAttr(m, c, df)
	a = m.M
	p = fG
	goto bd
be:
	fH = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[320])))
	fI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	di = *(*int32)(unsafe.Add(a, uint32(fI)+72))
	if di == 0 {
		goto bf
	}
	fJ = m.T0[di].(func(*base.Module, int32, int32) int32)(m, c, dh)
	a = m.M
	s = fJ
bg:
	if s != 0 {
		goto bh
	}
	aL = k
	aM = D
	aN = p
	aO = 510
	aP = c
	aQ = l
	aR = 0
	aS = g
	goto aP
bf:
	fK = m.Env.PyObject_GetAttr(m, c, dh)
	a = m.M
	s = fK
	goto bg
bh:
	fL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fM = m.G22
	if fL == fM {
		goto bi
	}
	E = g
	dn = b + 176 | 4
	do = -2147483648
	t = 0
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = t
	fN = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[321])))
	if u != 0 {
		goto bk
	}
	dB = p
	dC = s
	dD = E
	dE = t
bl:
	bH = k
	bI = D
	bJ = dB
	bK = 504
	bL = c
	bM = l
	bN = dC
	bO = dD
	bP = dE
	goto X
bi:
	bF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < dj {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = dj + 1
bm:
	dk = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dk {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = dk + 1
bn:
	dl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dl {
		goto ao
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dm
	if dm != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ao:
	E = bF
	dn = b + 176
	do = 1
	t = bG
	goto bj
bo:
	as = k
	at = D
	au = dq
	x = c
	y = l
	goto g
bk:
	dp = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dp {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = dp + 1
bp:
	dq = m.Env.PyObject_Vectorcall(m, E, dn, do, u)
	a = m.M
	if t == 0 {
		goto F
	}
	dr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dr {
		goto F
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ds
	if ds != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	dt = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dt {
		goto ap
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = du
	if du != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ap:
	dv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dv {
		goto aq
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dw
	if dw != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aq:
	dx = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dx {
		goto ar
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dy
	if dy != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ar:
	dz = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dz {
		goto as
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dA
	if dA != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
as:
	if dq != 0 {
		goto bo
	}
	aJ = 0
	dB = aJ
	dC = aJ
	dD = aJ
	dE = aJ
	goto bl
aS:
	dJ = 104795
	goto aT
}
