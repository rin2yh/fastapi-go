//go:build !arm64 && !amd64

package p79

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p78"
	"unsafe"
)

func Fn402(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bz, ej, b, ek, aZ, a0, bA, el, em, E, as, en, eo, ep, at, bB int32
	var P, bC, eq, a1, er, Z, bD, au, es, et, eu, bE, bF, bG, ev, ew int32
	var ex, bH, s, ey, ez, a2, a3, bI, bJ, bK, bL, Q, aa, bM, bN, j int32
	var bO, bP, bQ, bR, eA, eB, bS, eC, bT, eD, bU, eE, eF, t, eG, bV int32
	var eH, bW, a4, eI, eJ, a5, bX, eK, eL, eM, eN, bY, bZ, k, b0, b1 int32
	var b2, eO, eP, b3, b4, av, b5, eQ, b6, a6, b7, b8, ab, eR, eS, eT int32
	var eU, b9, ca, cb, eV, eW, eX, aw, cc, a7, cd, ce, cf, a8, ac, ad int32
	var cg, ch, n, ci, cj, ck, eY, a9, B, ae, cl, eZ, e0, cm, cn, co int32
	var cp, cq, r, l, cr, cs, e1, af, e2, e3, ba, e4, e5, e6, e7, e8 int32
	var bb, ct, e9, fa, cu, u, fb, fc, fd, fe, ff, bc, cv, cw, cx, cy int32
	var bd, fg, fh, cz, fi, fj, be, ax, fk, bf, cA, fl, fm, cB, ay, az int32
	var c, d, aA, fn, fo, cC, cD, cE, fp, fq, cF, F, cG, cH, cI, cJ int32
	var cK, fr, fs, ft, fu, fv, fw, fx, i, cL, cM, cN, fy, fz, cO, cP int32
	var aB, cQ, fA, cR, bg, cS, cT, ag, fB, fC, fD, fE, bh, cU, cV, cW int32
	var fF, fG, fH, aC, cX, bi, cY, cZ, bj, c0, ah, ai, c1, c2, o, c3 int32
	var c4, fI, bk, C, aj, fJ, fK, c5, c6, c7, c8, c9, p, q, da, db int32
	var fL, fM, fN, fO, dc, fP, dd, fQ, fR, fS, fT, ak, bl, de, df, fU int32
	var dg, fV, fW, fX, fY, fZ, dh, f0, di, f1, al, f2, dj, dk, f3, bm int32
	var dl, f4, f5, f6, dm, f7, f8, dn, do, G, bn, f9, ga, gb, gc, aD int32
	var dp, v, gd, ge, gf, gg, gh, bo, dq, dr, ds, gi, bp, gj, dt, gk int32
	var gl, gm, gn, R, bq, du, gp, gq, am, dv, dw, aE, dx, dy, br, dz int32
	var dA, gr, bs, dB, gs, gt, dC, gu, gv, S, aF, dD, dE, dF, dG, D int32
	var aG, dH, dI, dJ, dK, dL, dM, dN, dO, gw, dP, dQ, gx, gy, gz, w int32
	var x, y, z, A, dR, dS, dT, dU, dV, gA, dW, dX, gB, gC, gD, T int32
	var dY, aH, aI, dZ, aJ, aK, U, aL, aM, aN, d0, d1, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, aX, d2, d3, H, I, J, K, d4, d5, d6, bt int32
	var bu, bv, bw, bx, d7, d8, by, e, f, g, h, d9, V, W, X, Y int32
	var an, ao, ap, aq, ea, eb, L, N, O, ec, ed, ee, ef, aY, eg, eh int32
	var ei, ar int32
	var gE int64
	_, _, _, _, _, _, _, _, _ = ep, eu, eU, eX, fv, fE, fH, gz, gD
	bz = 0
	ej = m.G0
	b = ej - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bz
	ek = m.G1
	gE = *(*int64)(unsafe.Add(a, uint32(ek)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gE
	if l3 == bz {
		goto D
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aZ < 0 {
		goto c
	}
	if aZ == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto at
	default:
	}
au:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = au + 63622
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = au + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = au + 124857
	es = m.G15
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = m.Env.PyErr_Format(m, et, au+124398, b+112)
	a = m.M
c:
	ei = m.G1
	Fn248(m, ei+63615, 471, ei+3496)
	a = m.M
	ar = 0
e:
	m.G0 = b + 176
	return ar
f:
	if N == 0 {
		goto q
	}
	ec = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ec {
		goto q
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ed
	if ed != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
q:
	if L == 0 {
		goto r
	}
	ee = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ee {
		goto r
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ef
	if ef != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
r:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aY == 0 {
		ar = O
		goto e
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eg {
		ar = O
		goto e
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eh
	if eh != 0 {
		ar = O
		goto e
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	ar = O
	goto e
s:
	ea = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ea {
		L = an
		N = ap
		O = aq
		goto f
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eb
	if eb != 0 {
		L = an
		N = ap
		O = aq
		goto f
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	L = an
	N = ap
	O = aq
	goto f
d:
	if W == 0 {
		L = V
		N = X
		O = Y
		goto f
	}
	an = V
	ao = W
	ap = X
	aq = Y
	goto s
a:
	d9 = m.G1
	Fn248(m, d9+63615, h, d9+3496)
	a = m.M
	V = e
	W = f
	X = g
	Y = 0
	goto d
t:
	by = 0
	e = by
	f = by
	g = by
	h = 485
	goto a
u:
	ey = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ez = m.G12
	if ey == ez {
		goto av
	}
	Q = 0
	aa = s
	bM = b + 172
	bN = -2147483647
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = Q
	j = Fn252(m, aa, bM, bN)
	a = m.M
	if Q == 0 {
		goto v
	}
	bO = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bO {
		goto v
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bP
	if bP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
v:
	bQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bQ {
		goto F
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bR
	if bR != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
F:
	if j == 0 {
		goto t
	}
	eA = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[3])))
	bS = m.Env.PySequence_Contains(m, j, eB)
	a = m.M
	if 0 <= bS {
		goto ax
	}
	d7 = 486
ay:
	d8 = 0
	e = d8
	f = j
	g = d8
	h = d7
	goto a
az:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto aA
	}
	ev = m.G22
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_GivenExceptionMatches(m, bG, ew)
	a = m.M
	if ex == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	bH = Fn268(m, a1)
	a = m.M
	if bH == 0 {
		goto t
	}
	s = bH
	goto u
aB:
	if E == 0 {
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bE {
		goto c
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bF
	if bF != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto c
w:
	bC = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[1])))
	a1 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[2])))
	er = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, eq, a1, er)
	a = m.M
	if Z == 0 {
		goto az
	}
	bD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bD {
		s = Z
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bD + 1
	s = Z
	goto u
D:
	if l2 != 1 {
		goto au
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	bB = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bB {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bB + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = at
	P = at
	goto w
E:
	el = m.G1
	em = Fn344(m, l3, l1+l2<<2, b+168, b+164, l2, aZ, el+63622)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if em < 0 {
		goto aB
	}
	if l2 != 0 {
		P = E
		goto w
	}
	if E != 0 {
		P = E
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = as + 63622
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = as + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = as + 124857
	en = m.G15
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = m.Env.PyErr_Format(m, eo, as+124398, b+144)
	a = m.M
	goto c
at:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bA {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bA + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a0
	goto E
av:
	a2 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bI {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bI + 1
aE:
	bJ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bJ {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bJ + 1
aF:
	bK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bK {
		goto G
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bL
	if bL != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
G:
	Q = a3
	aa = a2
	bM = b + 168
	bN = 2
	goto aw
ax:
	if bS != 1 {
		goto aG
	}
	eC = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[4])))
	eD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(eD)+72))
	if bU == 0 {
		goto aH
	}
	eE = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, j, bT)
	a = m.M
	t = eE
aI:
	if t != 0 {
		goto aJ
	}
	d7 = 488
	goto ay
x:
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	e = bu
	f = bv
	g = bw
	h = bx
	goto a
g:
	if H != 0 {
		goto aK
	}
	e = 0
	f = I
	g = J
	h = K
	goto a
H:
	d2 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < d2 {
		H = aT
		I = aU
		J = aV
		K = aX
		goto g
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = d3
	if d3 != 0 {
		H = aT
		I = aU
		J = aV
		K = aX
		goto g
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	H = aT
	I = aU
	J = aV
	K = aX
	goto g
y:
	if aR == 0 {
		H = aO
		I = aP
		J = aQ
		K = aS
		goto g
	}
	aT = aO
	aU = aP
	aV = aQ
	aW = aR
	aX = aS
	goto H
h:
	d0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < d0 {
		goto I
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = d1
	if d1 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
I:
	aO = aN
	aP = aK
	aQ = aJ
	aR = aL
	aS = aM
	goto y
i:
	dZ = 0
	aJ = aH
	aK = j
	U = t
	aL = dZ
	aM = aI
	aN = dZ
	goto h
J:
	dU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dU {
		goto K
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dV
	if dV != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	gA = Fn255(m)
	a = m.M
	if gA != 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dT
	dW = m.G1
	if B != 0 {
		goto aM
	}
	dX = 27538
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dW + dX
	gB = m.G9
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = m.Env.PyErr_Format(m, gC, dW+52812, b+96)
	a = m.M
aL:
	T = 0
	dY = 488
	if B == T {
		e = T
		f = j
		g = T
		h = dY
		goto a
	}
	aJ = T
	aK = j
	U = B
	aL = T
	aM = dY
	aN = T
	goto h
b:
	dR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dR {
		e = x
		f = y
		g = z
		h = A
		goto a
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dS
	if dS == 0 {
		bt = w
		bu = x
		bv = y
		bw = z
		bx = A
		goto x
	}
	e = x
	f = y
	g = z
	h = A
	goto a
z:
	aA = 0
	fn = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[5])))
	cC = m.Env.PySequence_Contains(m, c, fo)
	a = m.M
	if aA <= cC {
		goto aO
	}
	e = aA
	f = c
	g = d
	h = 497
	goto a
L:
	c = r
	d = l
	goto z
j:
	e = ay
	f = r
	g = l
	h = az
	goto a
k:
	bd = 0
	fg = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[5])))
	cz = m.Env.PySequence_Contains(m, r, fh)
	a = m.M
	if bd <= cz {
		goto aP
	}
	ay = bd
	az = 489
	goto j
M:
	if cy == 0 {
		goto L
	}
	goto k
l:
	cu = 489
	u = m.Env.PyObject_RichCompare(m, l, af, int32(2))
	a = m.M
	if u != 0 {
		goto aQ
	}
	ay = 0
	az = cu
	goto j
aG:
	e8 = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[6])))
	ct = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ct {
		c = j
		d = bb
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = ct + 1
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[6])))
	c = j
	d = fa
	goto z
aH:
	eF = m.Env.PyObject_GetAttr(m, j, bT)
	a = m.M
	t = eF
	goto aI
aJ:
	eG = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[7])))
	eH = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(eH)+64))
	if bW == 0 {
		goto aR
	}
	a4 = 488
	eI = m.G1
	eJ = m.Env.Py_EnterRecursiveCall(m, eI+12755)
	a = m.M
	if eJ == 0 {
		goto aS
	}
	aH = 0
	aI = a4
	goto i
N:
	b0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b0 {
		goto O
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b1
	if b1 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
O:
	b2 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eO = m.G13
	if b2 == eO {
		goto aT
	}
	eP = m.G14
	if b2 != eP {
		goto aU
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if b3 != 2 {
		ab = b3
		goto P
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	av = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < b5 {
		b6 = b4
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = b5 + 1
	eQ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b6 = eQ
aV:
	a6 = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if b7 <= 1073741823 {
		ce = b7
		cf = av
		a8 = a6
		goto Q
	}
	ac = av
	ad = a6
R:
	cg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cg {
		r = ac
		l = ad
		goto m
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ch
	if ch == 0 {
		co = k
		cp = ac
		cq = ad
		goto S
	}
	r = ac
	l = ad
m:
	cr = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cr {
		goto T
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cs
	if cs != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
T:
	e1 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[8])))
	e2 = m.G5
	if af != e2 {
		goto aW
	}
	e3 = m.G5
	if l != e3 {
		goto l
	}
	goto k
aR:
	bY = 0
	bZ = m.Env.PyObject_Call(m, t, bV, bY)
	a = m.M
	if bZ != 0 {
		k = bZ
		goto N
	}
	aH = bY
	aI = 488
	goto i
aS:
	a5 = 0
	bX = m.T0[bW].(func(*base.Module, int32, int32, int32) int32)(m, t, bV, a5)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bX != 0 {
		k = bX
		goto N
	}
	eK = m.Env.PyErr_Occurred(m)
	a = m.M
	if eK != 0 {
		aH = a5
		aI = a4
		goto i
	}
	eL = m.G1
	eM = m.G20
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	m.Env.PyErr_SetString(m, eN, eL+51292)
	a = m.M
	aH = a5
	aI = a4
	goto i
S:
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
	r = cp
	l = cq
	goto m
aX:
	cj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cj {
		goto U
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ck
	if ck != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
U:
	eY = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(eY)+112))
	B = m.T0[a9].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if B != 0 {
		goto aY
	}
	dT = 0
	goto J
V:
	ci = 0
	w = k
	x = ci
	y = j
	z = ci
	A = 488
	goto b
aU:
	n = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if n != 0 {
		goto aX
	}
	goto V
Q:
	*(*int32)(unsafe.Add(a, uint32(a8))) = ce + 1
	ac = cf
	ad = a8
	goto R
aZ:
	aw = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cc {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = cc + 1
a0:
	a7 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741824 <= cd {
		ac = aw
		ad = a7
		goto R
	}
	ce = cd
	cf = aw
	a8 = a7
	goto Q
P:
	if ab < 3 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	eR = m.G1
	eS = m.G9
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = m.Env.PyErr_Format(m, eT, eR+124482, b+64)
	a = m.M
	goto V
aT:
	b8 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if b8 == 2 {
		goto aZ
	}
	ab = b8
	goto P
a1:
	b9 = 0
	if ab < b9 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab
	ca = m.G1
	if ab == 1 {
		goto a3
	}
	cb = 27538
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ca + cb
	eV = m.G9
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = m.Env.PyErr_Format(m, eW, ca+52812, b+80)
	a = m.M
a2:
	w = k
	x = 0
	y = j
	z = b9
	A = 488
	goto b
a3:
	cb = 124857
	goto a4
aY:
	ae = m.T0[a9].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if ae == 0 {
		dT = 1
		goto J
	}
	cl = 0
	eZ = m.T0[a9].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	e0 = Fn256(m, eZ, 2)
	a = m.M
	if !(cl <= e0) {
		aJ = cl
		aK = j
		U = B
		aL = ae
		aM = 488
		aN = n
		goto h
	}
	cm = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cm {
		r = B
		l = ae
		goto m
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cn
	if cn != 0 {
		r = B
		l = ae
		goto m
	}
	co = n
	cp = B
	cq = ae
	goto S
aW:
	ba = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e4 = m.G10
	if ba == e4 {
		goto l
	}
	e5 = m.G26
	if ba != e5 {
		goto a5
	}
	if l == af {
		goto k
	}
	goto l
a5:
	e6 = m.G27
	if ba != e6 {
		goto l
	}
	if l == af {
		goto k
	}
	e7 = m.Env.PyUnicode_Equal(m, l, af)
	a = m.M
	cy = base.B2i32(e7 != 0)
	goto M
aQ:
	fb = m.G18
	if u == fb {
		goto W
	}
	fc = m.G17
	if u == fc {
		goto W
	}
	fd = m.G5
	if u != fd {
		goto a6
	}
W:
	fe = m.G18
	bc = base.B2i32(u == fe)
a7:
	cv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cv {
		goto X
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cw
	if cw != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
X:
	cx = 0
	if bc < cx {
		ay = cx
		az = cu
		goto j
	}
	cy = bc
	goto M
a6:
	ff = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	bc = ff
	goto a7
aP:
	if cz != 0 {
		goto L
	}
	fi = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[9])))
	be = m.Env.PyNumber_Add(m, r, fj)
	a = m.M
	if be == 0 {
		ay = bd
		az = 493
		goto j
	}
	ax = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ax == 0 {
		w = be
		x = 0
		y = r
		z = l
		A = 493
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = be
	fk = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[10])))
	cA = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cA {
		cB = bf
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cA + 1
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[10])))
	cB = fm
a8:
	*(*int32)(unsafe.Add(a, uint32(ax)+20)) = cB
	an = 0
	ao = r
	ap = l
	aq = ax
	goto s
aO:
	if cC != 1 {
		goto a9
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cD {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cD + 1
ba:
	cE = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	cF = 0
	F = m.Env.PyObject_VectorcallMethod(m, fq, b+168, int32(-2147483646), cF)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cG {
		goto Y
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cH
	if cH != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Y:
	if F != 0 {
		goto bb
	}
	e = cF
	f = c
	g = d
	h = 498
	goto a
Z:
	dL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dL {
		goto aa
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dM
	if dM != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aa:
	dN = 498
	dO = 0
	gw = Fn255(m)
	a = m.M
	if gw != 0 {
		aO = dO
		aP = c
		aQ = d
		aR = C
		aS = dN
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dK
	dP = m.G1
	if C != 0 {
		goto bc
	}
	dQ = 27538
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dP + dQ
	gx = m.G9
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = m.Env.PyErr_Format(m, gy, dP+52812, b+48)
	a = m.M
	aO = dO
	aP = c
	aQ = d
	aR = C
	aS = dN
	goto y
ab:
	e = p
	f = q
	g = d
	h = dJ
	goto a
ac:
	if dC != 0 {
		goto be
	}
	D = q
A:
	aG = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aG != 0 {
		goto bf
	}
	e = p
	f = D
	g = d
	h = 501
	goto a
a9:
	fP = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[11])))
	if c == dd {
		goto B
	}
	fQ = m.G5
	if c == fQ {
		goto bg
	}
	fR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fS = m.G27
	if fR != fS {
		goto bh
	}
	fT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fT != 1 {
		goto ad
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bl = ak & 32
	de = int32(uint32(ak)>>2) & 7
	if de == 1 {
		goto bi
	}
	if de != 2 {
		goto bj
	}
	if bl == 0 {
		goto bk
	}
	if ak&64 != 0 {
		goto bl
	}
	df = 28
bm:
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(c+df))))
	al = fU
n:
	if al == 67 {
		goto B
	}
ad:
	f8 = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[12])))
	do = m.G5
	if dn == do {
		aD = do
		goto C
	}
	G = dn
bn:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f9 = m.G10
	if bn != f9 {
		goto bo
	}
	aD = G
C:
	dp = 504
	v = m.Env.PyObject_RichCompare(m, c, aD, int32(2))
	a = m.M
	if v == 0 {
		e = aA
		f = c
		g = d
		h = dp
		goto a
	}
	gd = m.G18
	if v == gd {
		goto ae
	}
	ge = m.G17
	if v == ge {
		goto ae
	}
	gf = m.G5
	if v != gf {
		goto bp
	}
ae:
	gg = m.G18
	bo = base.B2i32(v == gg)
bq:
	dq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dq {
		goto af
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dr
	if dr != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
af:
	if 0 <= bo {
		ds = bo
		goto ag
	}
	e = 0
	f = c
	g = d
	h = dp
	goto a
bb:
	cI = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+56))
	if cJ == 0 {
		goto br
	}
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	if cK != 0 {
		goto bs
	}
br:
	fr = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = fr
	fs = m.G1
	ft = m.G15
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_Format(m, fu, fs+65605, b)
	a = m.M
bt:
	aT = 0
	aU = c
	aV = d
	aW = F
	aX = 498
	goto H
bu:
	cL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cL {
		goto ah
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cM
	if cM != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ah:
	cN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fy = m.G13
	if cN == fy {
		goto bv
	}
	fz = m.G14
	if cN != fz {
		goto bw
	}
	cO = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if cO != 2 {
		ag = cO
		goto ai
	}
	cP = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cQ {
		cR = cP
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cQ + 1
	fA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cR = fA
bx:
	bg = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(bg)))
	if cS <= 1073741823 {
		cZ = cS
		bj = bg
		c0 = aB
		goto aj
	}
	ah = bg
	ai = aB
ak:
	c1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c1 {
		p = ah
		q = ai
		goto o
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c2
	if c2 == 0 {
		c7 = i
		c8 = ah
		c9 = ai
		goto al
	}
	p = ah
	q = ai
o:
	da = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < da {
		goto am
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = db
	if db != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
am:
	fL = m.G18
	if d == fL {
		goto an
	}
	fM = m.G17
	if d == fM {
		goto an
	}
	fN = m.G5
	if d != fN {
		goto by
	}
an:
	fO = m.G18
	dC = base.B2i32(d == fO)
	goto ac
bs:
	fw = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[13])))
	i = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, F, fx)
	a = m.M
	if i != 0 {
		goto bu
	}
	goto bt
al:
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
	p = c8
	q = c9
	goto o
bz:
	c3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c3 {
		goto ao
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c4
	if c4 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ao:
	fI = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(fI)+112))
	C = m.T0[bk].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if C != 0 {
		goto bA
	}
	dK = 0
	goto Z
ap:
	w = i
	x = 0
	y = c
	z = d
	A = 498
	goto b
bw:
	o = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if o != 0 {
		goto bz
	}
	goto ap
aj:
	*(*int32)(unsafe.Add(a, uint32(bj))) = cZ + 1
	ah = bj
	ai = c0
	goto ak
bB:
	aC = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cX = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cX {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cX + 1
bC:
	bi = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cY = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741824 <= cY {
		ah = bi
		ai = aC
		goto ak
	}
	cZ = cY
	bj = bi
	c0 = aC
	goto aj
ai:
	if ag < 3 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	fB = m.G1
	fC = m.G9
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_Format(m, fD, fB+124482, b+16)
	a = m.M
	goto ap
bv:
	cT = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if cT == 2 {
		goto bB
	}
	ag = cT
	goto ai
bD:
	bh = 0
	cU = 498
	if ag < bh {
		w = i
		x = bh
		y = c
		z = d
		A = cU
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag
	cV = m.G1
	if ag == 1 {
		goto bE
	}
	cW = 27538
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cV + cW
	fF = m.G9
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_Format(m, fG, cV+52812, b+32)
	a = m.M
	w = i
	x = bh
	y = c
	z = d
	A = cU
	goto b
bE:
	cW = 124857
	goto bF
bA:
	aj = m.T0[bk].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if aj == 0 {
		dK = 1
		goto Z
	}
	fJ = m.T0[bk].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	fK = Fn256(m, fJ, 2)
	a = m.M
	if !(0 <= fK) {
		aJ = d
		aK = c
		U = aj
		aL = C
		aM = 498
		aN = o
		goto h
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c5 {
		p = aj
		q = C
		goto o
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c6
	if c6 != 0 {
		p = aj
		q = C
		goto o
	}
	c7 = o
	c8 = aj
	c9 = C
	goto al
by:
	dc = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= dc {
		dC = dc
		goto ac
	}
	dJ = 499
	goto ab
p:
	dA = 0
	gr = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[14])))
	dB = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dB {
		V = dA
		W = c
		X = d
		Y = bs
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = dB + 1
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[14])))
	V = dA
	W = c
	X = d
	Y = gt
	goto d
ag:
	if ds != 0 {
		goto p
	}
	gi = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[15])))
	gj = m.G5
	if bp == gj {
		goto bG
	}
	dt = *(*int32)(unsafe.Add(a, uint32(P)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(dt)+84))
	gl = m.G27
	if dt == gl {
		goto aq
	}
	if gk&268435456 == 0 {
		goto aq
	}
bG:
	gm = m.Env.PyNumber_Remainder(m, bp, P)
	a = m.M
	R = gm
bH:
	bq = 508
	if R == 0 {
		e = aA
		f = c
		g = d
		h = bq
		goto a
	}
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = du
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = R
	gp = m.G9
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	am = Fn252(m, gq, b+172, -2147483647)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dv {
		goto ar
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dw
	if dw != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ar:
	if am == 0 {
		e = du
		f = c
		g = d
		h = bq
		goto a
	}
	aE = 0
	Fn293(m, am, aE, aE, aE)
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dx {
		e = aE
		f = c
		g = d
		h = bq
		goto a
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dy
	br = 0
	dz = 508
	if dy == br {
		bt = am
		bu = br
		bv = c
		bw = d
		bx = dz
		goto x
	}
	e = br
	f = c
	g = d
	h = dz
	goto a
bg:
	f6 = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[12])))
	f7 = m.G5
	if dm == f7 {
		goto p
	}
	G = dm
	goto bn
B:
	dk = 0
	f3 = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[16])))
	dl = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dl {
		V = dk
		W = c
		X = d
		Y = bm
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dl + 1
	f4 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[16])))
	V = dk
	W = c
	X = d
	Y = f5
	goto d
bh:
	f2 = m.Env.PyObject_RichCompare(m, c, dd, int32(2))
	a = m.M
	dj = Fn361(m, f2)
	a = m.M
	if 0 <= dj {
		goto bI
	}
	e = 0
	f = c
	g = d
	h = 502
	goto a
bj:
	if bl == 0 {
		goto bJ
	}
	if ak&64 != 0 {
		goto bK
	}
	dh = 28
bL:
	di = c + dh
bM:
	f1 = *(*int32)(unsafe.Add(a, uint32(di)))
	al = f1
	goto n
bk:
	fY = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fZ = int32(*(*uint16)(unsafe.Add(a, uint32(fY))))
	al = fZ
	goto n
bi:
	if bl == 0 {
		goto bN
	}
	if ak&64 != 0 {
		goto bO
	}
	dg = 28
bP:
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(c+dg))))
	al = fV
	goto n
bl:
	df = 20
	goto bm
bN:
	fW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(fW))))
	al = fX
	goto n
bO:
	dg = 20
	goto bP
bJ:
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	di = f0
	goto bM
bK:
	dh = 20
	goto bL
bI:
	if dj == 0 {
		goto ad
	}
	goto B
bo:
	ga = m.G26
	if bn != ga {
		goto bQ
	}
	if c != G {
		aD = G
		goto C
	}
	goto p
bQ:
	gb = m.G27
	if bn != gb {
		aD = G
		goto C
	}
	if c == G {
		goto p
	}
	gc = m.Env.PyUnicode_Equal(m, c, G)
	a = m.M
	ds = base.B2i32(gc != 0)
	goto ag
bp:
	gh = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	bo = gh
	goto bq
aq:
	gn = m.Env.PyUnicode_Format(m, bp, P)
	a = m.M
	R = gn
	goto bH
be:
	gu = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[3])))
	S = m.Env.PyNumber_Add(m, gv, d)
	a = m.M
	if S == 0 {
		dJ = 500
		goto ab
	}
	aF = Fn377(m, q, S, 1)
	a = m.M
	if aF == 0 {
		w = S
		x = p
		y = q
		z = d
		A = 500
		goto b
	}
	dD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dD {
		goto as
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dE
	if dE != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
as:
	dF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dF {
		D = aF
		goto A
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dG
	if dG != 0 {
		D = aF
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	D = aF
	goto A
bf:
	dH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dH {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = dH + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = D
	dI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dI {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = dI + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(aG)+20)) = p
	an = p
	ao = D
	ap = d
	aq = aG
	goto s
bc:
	dQ = 124857
	goto bd
aM:
	dX = 124857
	goto aN
aK:
	d4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if !(d4 <= 1073741823) {
		e = 0
		f = I
		g = J
		h = K
		goto a
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = d5
	d6 = 0
	if d5 != 0 {
		e = d6
		f = I
		g = J
		h = K
		goto a
	}
	bt = H
	bu = d6
	bv = I
	bw = J
	bx = K
	goto x
}
func Fn595(m *base.Module) int32 {
	a := m.M
	var bm, b, am, c, J, bn, bo, bp, bq, br, an, K, bs, bt, bu, bv int32
	var bw, ao, L, bx, by, bz, bA, bB, ap, N, bC, bD, bE, bF, bG, aq int32
	var e, bH, bI, bJ, bK, bL, bM, ar, f, bN, bO, bP, bQ, bR, bS, as int32
	var O, bT, bU, bV, bW, bX, at, P, bY, bZ, b0, b1, b2, au, g, b3 int32
	var b4, b5, b6, b7, b8, av, h, b9, ca, cb, cc, cd, ce, aw, i, cf int32
	var cg, ch, ci, cj, ck, ax, j, cl, cm, cn, co, cp, cq, ay, k, cr int32
	var cs, ct, cu, cv, cw, az, l, cx, cy, cz, cA, cB, cC, aA, n, cD int32
	var cE, cF, cG, cH, cI, aB, o, cJ, cK, cL, cM, cN, cO, aC, Q, cP int32
	var cQ, cR, cS, cT, aD, R, cU, cV, cW, cX, cY, aE, p, cZ, c0, c1 int32
	var c2, c3, c4, aF, S, c5, c6, c7, c8, c9, aG, T, da, db, dc, dd int32
	var de, aH, U, df, dg, dh, di, dj, aI, V, dk, dl, dm, dn, do, aJ int32
	var q, dp, dq, dr, ds, dt, du, aK, r, dv, dw, dx, dy, dz, dA, aL int32
	var s, dB, dC, dD, dE, dF, dG, aM, t, dH, dI, dJ, dK, dL, dM, aN int32
	var u, dN, dO, dP, dQ, dR, dS, aO, v, dT, dU, dV, dW, dX, dY, aP int32
	var w, dZ, d0, d1, d2, d3, d4, aQ, x, d5, d6, d7, d8, d9, ea, aR int32
	var y, eb, ec, ed, ee, ef, eg, aS, W, eh, ei, ej, ek, el, aT, X int32
	var em, en, eo, ep, eq, aU, Y, er, es, et, eu, ev, aV, Z, ew, ex int32
	var ey, ez, eA, aW, aa, eB, eC, eD, eE, eF, aX, ab, eG, eH, eI, eJ int32
	var eK, aY, ac, eL, eM, eN, eO, eP, aZ, ad, eQ, eR, eS, eT, eU, a0 int32
	var ae, eV, eW, eX, eY, eZ, a1, d, e0, e1, e2, e3, e4, e5, e6, a2 int32
	var z, e7, e8, e9, fa, fb, fc, a3, A, fd, fe, ff, fg, fh, fi, a4 int32
	var B, fj, fk, fl, fm, fn, fo, a5, C, fp, fq, fr, fs, ft, fu, a6 int32
	var D, fv, fw, fx, fy, fz, fA, a7, E, fB, fC, fD, fE, fF, fG, a8 int32
	var F, fH, fI, fJ, fK, fL, fM, a9, G, fN, fO, fP, fQ, fR, fS, ba int32
	var H, fT, fU, fV, fW, fX, fY, bb, I, fZ, f0, f1, f2, f3, f4, bc int32
	var af, f5, f6, f7, f8, f9, bd, ag, ga, gb, gc, gd, ge, be, ah, gf int32
	var gg, gh, gi, gj, bf, ai, gk, gl, gm, gn, gp, bg, bh, bi, ak, bj int32
	var al, bk, bl, aj int32
	bm = m.G0
	b = bm - 240
	m.G0 = b
	am = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		aj = am
		goto b
	}
	J = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[19])))
	bq = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[20])))
	br = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[21])))
	an = Fn607(m, b+224, b+228, bp, bq, br, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[22]))) = an
	if an == 0 {
		goto a
	}
	K = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[19])))
	bv = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[24])))
	bw = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[25])))
	ao = Fn607(m, b+220, b+228, bu, bv, bw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[26]))) = ao
	if ao == 0 {
		goto a
	}
	L = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[19])))
	bA = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[28])))
	bB = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[29])))
	ap = Fn607(m, b+216, b+228, bz, bA, bB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[30]))) = ap
	if ap == 0 {
		goto a
	}
	N = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[19])))
	bF = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[32])))
	bG = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[29])))
	aq = Fn607(m, b+212, b+228, bE, bF, bG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[33]))) = aq
	if aq == 0 {
		goto a
	}
	e = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[19])))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[37])))
	ar = Fn607(m, b+208, b+228, bK, bL, bM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[38]))) = ar
	if ar == 0 {
		goto a
	}
	f = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[19])))
	bR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[40])))
	bS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[37])))
	as = Fn607(m, b+204, b+228, bQ, bR, bS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[41]))) = as
	if as == 0 {
		goto a
	}
	O = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[19])))
	bW = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[43])))
	bX = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[37])))
	at = Fn607(m, b+200, b+228, bV, bW, bX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[44]))) = at
	if at == 0 {
		goto a
	}
	P = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[19])))
	b1 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[46])))
	b2 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[37])))
	au = Fn607(m, b+196, b+228, b0, b1, b2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[47]))) = au
	if au == 0 {
		goto a
	}
	g = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[19])))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[49])))
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[50])))
	av = Fn607(m, b+192, b+228, b6, b7, b8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[51]))) = av
	if av == 0 {
		goto a
	}
	h = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[19])))
	cd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[53])))
	ce = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[54])))
	aw = Fn607(m, b+188, b+228, cc, cd, ce, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[55]))) = aw
	if aw == 0 {
		goto a
	}
	i = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[19])))
	cj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[57])))
	ck = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[37])))
	ax = Fn607(m, b+184, b+228, ci, cj, ck, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[58]))) = ax
	if ax == 0 {
		goto a
	}
	j = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[19])))
	cp = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[60])))
	cq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[37])))
	ay = Fn607(m, b+180, b+228, co, cp, cq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[61]))) = ay
	if ay == 0 {
		goto a
	}
	k = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[19])))
	cv = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[63])))
	cw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[37])))
	az = Fn607(m, b+176, b+228, cu, cv, cw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[64]))) = az
	if az == 0 {
		goto a
	}
	l = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[19])))
	cB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[66])))
	cC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[37])))
	aA = Fn607(m, b+172, b+228, cA, cB, cC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[67]))) = aA
	if aA == 0 {
		goto a
	}
	n = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[19])))
	cH = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[70])))
	cI = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[37])))
	aB = Fn607(m, b+168, b+228, cG, cH, cI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[71]))) = aB
	if aB == 0 {
		goto a
	}
	o = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[19])))
	cN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[74])))
	cO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[37])))
	aC = Fn607(m, b+164, b+228, cM, cN, cO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[75]))) = aC
	if aC == 0 {
		goto a
	}
	Q = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[19])))
	cS = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[77])))
	cT = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[37])))
	aD = Fn607(m, b+160, b+228, cR, cS, cT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[78]))) = aD
	if aD == 0 {
		goto a
	}
	R = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[19])))
	cX = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[80])))
	cY = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[37])))
	aE = Fn607(m, b+156, b+228, cW, cX, cY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[81]))) = aE
	if aE == 0 {
		goto a
	}
	p = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[19])))
	c3 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[83])))
	c4 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[37])))
	aF = Fn607(m, b+152, b+228, c2, c3, c4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[84]))) = aF
	if aF == 0 {
		goto a
	}
	S = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[19])))
	c8 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[86])))
	c9 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[87])))
	aG = Fn607(m, b+148, b+228, c7, c8, c9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[88]))) = aG
	if aG == 0 {
		goto a
	}
	T = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = da
	db = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[19])))
	dd = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[90])))
	de = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[91])))
	aH = Fn607(m, b+144, b+228, dc, dd, de, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[92]))) = aH
	if aH == 0 {
		goto a
	}
	U = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[19])))
	di = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[94])))
	dj = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[37])))
	aI = Fn607(m, b+140, b+228, dh, di, dj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[95]))) = aI
	if aI == 0 {
		goto a
	}
	V = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[19])))
	dn = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[97])))
	do = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[37])))
	aJ = Fn607(m, b+136, b+228, dm, dn, do, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[98]))) = aJ
	if aJ == 0 {
		goto a
	}
	q = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[19])))
	dt = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[101])))
	du = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[102])))
	aK = Fn607(m, b+132, b+228, ds, dt, du, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[103]))) = aK
	if aK == 0 {
		goto a
	}
	r = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[19])))
	dz = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[105])))
	dA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[106])))
	aL = Fn607(m, b+128, b+228, dy, dz, dA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[107]))) = aL
	if aL == 0 {
		goto a
	}
	s = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[19])))
	dF = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[109])))
	dG = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[110])))
	aM = Fn607(m, b+124, b+228, dE, dF, dG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[111]))) = aM
	if aM == 0 {
		goto a
	}
	t = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[19])))
	dL = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[113])))
	dM = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[37])))
	aN = Fn607(m, b+120, b+228, dK, dL, dM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[114]))) = aN
	if aN == 0 {
		goto a
	}
	u = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[19])))
	dR = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[116])))
	dS = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[37])))
	aO = Fn607(m, b+116, b+228, dQ, dR, dS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[117]))) = aO
	if aO == 0 {
		goto a
	}
	v = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[19])))
	dX = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[119])))
	dY = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[37])))
	aP = Fn607(m, b+112, b+228, dW, dX, dY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[120]))) = aP
	if aP == 0 {
		goto a
	}
	w = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[19])))
	d3 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[122])))
	d4 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[37])))
	aQ = Fn607(m, b+108, b+228, d2, d3, d4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[123]))) = aQ
	if aQ == 0 {
		goto a
	}
	x = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[19])))
	d9 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[125])))
	ea = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[87])))
	aR = Fn607(m, b+104, b+228, d8, d9, ea, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[126]))) = aR
	if aR == 0 {
		goto a
	}
	y = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[19])))
	ef = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[128])))
	eg = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[37])))
	aS = Fn607(m, b+100, b+228, ee, ef, eg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[129]))) = aS
	if aS == 0 {
		goto a
	}
	W = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[19])))
	ek = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[20])))
	el = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[131])))
	aT = Fn607(m, b+96, b+228, ej, ek, el, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[132]))) = aT
	if aT == 0 {
		goto a
	}
	X = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = em
	en = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[19])))
	ep = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[28])))
	eq = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[134])))
	aU = Fn607(m, b+92, b+228, eo, ep, eq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[135]))) = aU
	if aU == 0 {
		goto a
	}
	Y = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = er
	es = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = es
	et = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[19])))
	eu = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[32])))
	ev = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[137])))
	aV = Fn607(m, b+88, b+228, et, eu, ev, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[138]))) = aV
	if aV == 0 {
		goto a
	}
	Z = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[19])))
	ez = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[80])))
	eA = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[140])))
	aW = Fn607(m, b+84, b+228, ey, ez, eA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[141]))) = aW
	if aW == 0 {
		goto a
	}
	aa = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[19])))
	eE = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[143])))
	eF = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[144])))
	aX = Fn607(m, b+80, b+228, eD, eE, eF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[145]))) = aX
	if aX == 0 {
		goto a
	}
	ab = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[19])))
	eJ = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[147])))
	eK = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[29])))
	aY = Fn607(m, b+76, b+228, eI, eJ, eK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[148]))) = aY
	if aY == 0 {
		goto a
	}
	ac = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[19])))
	eO = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[86])))
	eP = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[150])))
	aZ = Fn607(m, b+72, b+228, eN, eO, eP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[151]))) = aZ
	if aZ == 0 {
		goto a
	}
	ad = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[19])))
	eT = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[153])))
	eU = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[37])))
	a0 = Fn607(m, b+68, b+228, eS, eT, eU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[154]))) = a0
	if a0 == 0 {
		goto a
	}
	ae = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[19])))
	eY = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[156])))
	eZ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[157])))
	a1 = Fn607(m, b+64, b+228, eX, eY, eZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[158]))) = a1
	if a1 == 0 {
		goto a
	}
	d = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[19])))
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[70])))
	e6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[161])))
	a2 = Fn607(m, b+60, b+228, e4, e5, e6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[162]))) = a2
	if a2 == 0 {
		goto a
	}
	z = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[19])))
	fb = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[164])))
	fc = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[37])))
	a3 = Fn607(m, b+56, b+228, fa, fb, fc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[165]))) = a3
	if a3 == 0 {
		goto a
	}
	A = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[19])))
	fh = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[167])))
	fi = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[37])))
	a4 = Fn607(m, b+52, b+228, fg, fh, fi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[168]))) = a4
	if a4 == 0 {
		goto a
	}
	B = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[19])))
	fn = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[170])))
	fo = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[37])))
	a5 = Fn607(m, b+48, b+228, fm, fn, fo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[171]))) = a5
	if a5 == 0 {
		goto a
	}
	C = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[19])))
	ft = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[173])))
	fu = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[37])))
	a6 = Fn607(m, b+44, b+228, fs, ft, fu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[174]))) = a6
	if a6 == 0 {
		goto a
	}
	D = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[19])))
	fz = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[176])))
	fA = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[37])))
	a7 = Fn607(m, b+40, b+228, fy, fz, fA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[177]))) = a7
	if a7 == 0 {
		goto a
	}
	E = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[19])))
	fF = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[179])))
	fG = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[37])))
	a8 = Fn607(m, b+36, b+228, fE, fF, fG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[180]))) = a8
	if a8 == 0 {
		goto a
	}
	F = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[19])))
	fL = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[182])))
	fM = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[37])))
	a9 = Fn607(m, b+32, b+228, fK, fL, fM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[183]))) = a9
	if a9 == 0 {
		goto a
	}
	G = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[19])))
	fR = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[185])))
	fS = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[37])))
	ba = Fn607(m, b+28, b+228, fQ, fR, fS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[186]))) = ba
	if ba == 0 {
		goto a
	}
	H = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[19])))
	fX = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[188])))
	fY = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[37])))
	bb = Fn607(m, b+24, b+228, fW, fX, fY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[189]))) = bb
	if bb == 0 {
		goto a
	}
	I = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[19])))
	f3 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[191])))
	f4 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[37])))
	bc = Fn607(m, b+20, b+228, f2, f3, f4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[192]))) = bc
	if bc == 0 {
		goto a
	}
	af = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[19])))
	f8 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[194])))
	f9 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[37])))
	bd = Fn607(m, b+16, b+228, f7, f8, f9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[195]))) = bd
	if bd == 0 {
		goto a
	}
	ag = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[19])))
	gd = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[86])))
	ge = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[197])))
	be = Fn607(m, b+12, b+228, gc, gd, ge, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[198]))) = be
	if be == 0 {
		goto a
	}
	ah = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[19])))
	gi = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[143])))
	gj = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[134])))
	bf = Fn607(m, b+8, b+228, gh, gi, gj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[200]))) = bf
	if bf == 0 {
		goto a
	}
	ai = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[19])))
	gn = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[147])))
	gp = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[137])))
	bg = Fn607(m, b+4, b+228, gm, gn, gp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[202]))) = bg
	if bg == 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		aj = 0
		goto b
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	ak = 0
	if bi == ak {
		bl = ak
		goto c
	}
	aj = ak
b:
	m.G0 = b + 240
	return aj
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aj = bl
	goto b
a:
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		aj = am
		goto b
	}
	al = -1
	bk = bj + al
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	if bk != 0 {
		aj = al
		goto b
	}
	bl = al
	goto c
}
func Fn1287(m *base.Module, l0 int32) int32 {
	a := m.M
	var dS, k, dT, bf, dU, dV, dW, bg, bh, aj, aH, bi, bj, bk, bl, bm int32
	var bn, aI, dX, dY, dZ, d0, aJ, bo, aK, bp, d1, bq, aL, d2, br, d3 int32
	var bs, bt, bu, bv, bw, bx, by, aM, p, Q, bz, bA, aN, d4, d5, H int32
	var ak, B, d6, d7, bB, bC, d8, bD, bE, aO, R, d9, ea, aP, al, aQ int32
	var aR, am, an, aS, ao, aT, aU, eb, bF, bG, ap, ec, aq, bH, bI, ed int32
	var bJ, bK, ee, ar, bL, ef, bM, eg, bN, eh, bO, bP, bQ, aV, ei, ej int32
	var ek, bR, el, bS, S, bT, bU, bV, bW, em, en, bX, eo, ep, eq, er int32
	var aW, es, et, eu, ev, aX, ew, ex, bY, ey, ez, q, aY, eA, bZ, b0 int32
	var eB, eC, aZ, eD, eE, C, eF, t, b1, b2, as, b3, I, b4, eG, eH int32
	var eI, b5, b6, J, b7, eJ, eK, eL, b8, b9, ca, cb, a0, eM, eN, eO int32
	var u, cc, cd, at, ce, K, cf, eP, eQ, eR, cg, ch, L, ci, eS, eT int32
	var eU, cj, ck, cl, cm, eV, eW, N, a1, cn, o, co, cp, cq, c, cr int32
	var cs, ct, d, cu, au, a2, cv, eX, eY, b, cw, cx, eZ, e0, cy, cz int32
	var e1, e2, cA, cB, cC, e3, e4, cD, a3, v, a4, cE, e5, e6, e7, T int32
	var e8, e9, fa, fb, w, fc, U, fd, fe, ff, cF, fg, fh, cG, cH, cI int32
	var cJ, r, cK, cL, cM, fi, fj, fk, a5, cN, fl, fm, fn, V, fo, fp int32
	var fq, fr, x, fs, W, ft, fu, fv, cO, fw, fx, cP, cQ, cR, cS, y int32
	var cT, a6, cU, fy, fz, fA, X, fB, fC, fD, fE, z, fF, Y, fG, fH int32
	var fI, cV, fJ, fK, cW, cX, cY, cZ, s, c0, c1, c2, fL, fM, fN, a7 int32
	var c3, fO, fP, fQ, Z, fR, fS, fT, fU, A, fV, aa, fW, fX, fY, c4 int32
	var fZ, f0, c5, c6, c7, c8, f1, f2, D, c9, f3, da, db, f4, f5, f6 int32
	var dc, dd, de, df, dg, dh, di, dj, f7, f8, O, dk, dl, f9, ga, gb int32
	var dm, dn, P, do, dp, gc, gd, ge, dq, dr, av, aw, ax, ay, ds, az int32
	var aA, dt, du, dv, a8, f, g, h, e, i, j, dw, dx, aB, aC, aD int32
	var aE, aF, dy, dz, ab, ac, ad, ae, af, ag, ah, ai, dA, dB, E, F int32
	var G, dC, dD, dE, dF, dG, a9, ba, dH, dI, gf, gg, gh, bb, bc, dJ int32
	var dK, dL, dM, l, n, gi, dN, gj, gk, bd, dO, aG, gl, dP, dQ, gm int32
	var gn, gp, gq, gr, gs, dR, be int32
	_, _, _, _, _, _ = d1, fc, fs, fF, fV, f3
	dS = m.G0
	k = dS - 256
	m.G0 = k
	dT = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[203])))
	if bf == 0 {
		goto R
	}
	if bf != l0 {
		goto S
	}
	be = 0
q:
	m.G0 = k + 256
	return be
R:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bg {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bg + 1
T:
	bh = m.G1
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[203]))) = l0
	aj = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[204]))) = aj
	aH = 0
	if aj != 0 {
		goto U
	}
	l = aH
	n = 1
b:
	gi = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[203])))
	if dN == 0 {
		goto V
	}
	gj = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[204])))
	if l^1|base.B2i32(gk == 0) != 0 {
		aG = dN
		goto W
	}
	bd = m.G1
	Fn1300(m, bd+6034, n, bd+1336)
	a = m.M
	dO = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[203])))
	if dO == 0 {
		goto c
	}
	aG = dO
W:
	gl = m.G1
	*(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[203]))) = 0
	dP = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dP {
		goto c
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dQ
	if dQ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
c:
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[203])))
	if gs != 0 {
		goto X
	}
	dR = -1
Y:
	be = dR
	goto q
S:
	dU = m.G1
	dV = m.G6
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	m.Env.PyErr_SetString(m, dW, dU+118016)
	a = m.M
	be = -1
	goto q
U:
	bi = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bi {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bi + 1
Z:
	bj = m.G1
	bk = m.Env.PyImport_AddModuleRef(m, bj+19590)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[205]))) = bk
	if bk == 0 {
		l = aH
		n = 1
		goto b
	}
	bl = m.G1
	bm = m.Env.PyImport_AddModuleRef(m, bl+63221)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[206]))) = bm
	if bm == 0 {
		l = aH
		n = 1
		goto b
	}
	bn = 0
	aI = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[203])))
	dY = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[205])))
	dZ = m.Env.PyObject_SetAttrString(m, dX, aI+95542, dY)
	a = m.M
	if !(bn <= dZ) {
		l = bn
		n = 1
		goto b
	}
	d0 = m.G7
	aJ = *(*int32)(unsafe.Add(a, uint32(d0)))
	if aJ&-65536 == 51314688 {
		goto aa
	}
	bo = 16
	*(*int32)(unsafe.Add(a, uint32(k+32))) = int32(uint32(aJ) >> 24)
	*(*int32)(unsafe.Add(a, uint32(k+36))) = int32(uint32(aJ)>>(uint(bo)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = 64424509443
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aK + 6039
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = aK + 54148
	bp = k + 48
	d1 = m.Env.PyOS_snprintf(m, bp, int32(200), aK+72410, k+bo)
	a = m.M
	bq = 1
	aL = 0
	d2 = m.Env.PyErr_WarnEx(m, aL, bp, bq)
	a = m.M
	if d2 < aL {
		l = aL
		n = bq
		goto b
	}
aa:
	br = 0
	d3 = m.G1
	bs = m.Env.PyTuple_New(m, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[207]))) = bs
	if bs == 0 {
		l = br
		n = 1
		goto b
	}
	bt = 0
	bu = m.G1
	bv = m.Env.PyBytes_FromStringAndSize(m, bu+124857, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[208]))) = bv
	if bv == 0 {
		l = bt
		n = 1
		goto b
	}
	bw = 0
	bx = m.G1
	by = m.Env.PyUnicode_FromStringAndSize(m, bx+124857, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[209]))) = by
	if by == 0 {
		l = bw
		n = 1
		goto b
	}
	aM = 0
	p = m.Env.PyBytes_FromStringAndSize(m, aM, int32(923))
	a = m.M
	if p == aM {
		l = aM
		n = 1
		goto b
	}
	Q = p + 16
	bz = 0
	bA = bz
	aN = bz
ab:
	d4 = m.G1
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(d4+184656+aN))))
	H = bA
	ak = d5 | 65280
	B = aN + 1
ac:
	if ak&1 == 0 {
		goto ad
	}
	d6 = m.G1
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(d6+184656+B))))
	*(*uint8)(unsafe.Add(a, uint32(Q+H))) = uint8(d7)
	bB = 1
	am = H + bB
	an = B + bB
ae:
	if 923 <= uint32(am) {
		goto af
	}
	if ak&512 == 0 {
		bA = am
		aN = an
		goto ab
	}
	H = am
	ak = int32(uint32(ak) >> 1)
	B = an
	goto ac
af:
	if an != 599 {
		goto ag
	}
	aS = 0
	ao = aS
	aT = aS
	aU = aS
ah:
	eb = m.G1
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(eb+184432+ao))))
	bG = 0
	ap = m.Env.PyUnicode_DecodeUTF8(m, Q+aT, bF, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = ap
	if ap == bG {
		aq = ap
		goto r
	}
	if uint32(aU) < 5 {
		aq = ap
		goto r
	}
	m.Env.PyUnicode_InternInPlace(m, k+48)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(k)+48))
	aq = ec
r:
	if aq != 0 {
		goto ai
	}
	bH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bH {
		goto j
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bI
	if bI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	l = 0
	n = 1
	goto b
ad:
	bC = B + 2
	d8 = m.G1
	bD = d8 + 184656 + B
	bE = int32(*(*int8)(unsafe.Add(a, uint32(bD))))
	aO = bE & 255
	R = int32(*(*uint8)(unsafe.Add(a, uint32(bD+1))))
	if bE <= -1 {
		goto aj
	}
	aP = bC
	al = R
	aQ = aO
s:
	aR = al + 3
	if aR == 0 {
		goto ak
	}
	base.MemoryCopy(m, Q+H, Q+(H-(aQ+al))+-3, aR)
ak:
	am = aR + H
	an = aP
	goto ae
aj:
	if !(base.I32_extend8_s(R) < 0) {
		aP = bC
		al = R & 31
		aQ = R<<2&384 + aO
		goto s
	}
	d9 = m.G1
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(d9+184656+B+2))))
	aP = B + 3
	al = ea
	aQ = R<<7&16256 + aO
	goto s
t:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	l = dL
	n = dM
	goto b
ag:
	gf = m.G1
	gg = m.G6
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	m.Env.PyErr_SetString(m, gh, gf+71391)
	a = m.M
	bb = 1
	bc = 0
	dJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dJ {
		l = bc
		n = bb
		goto b
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dK
	if dK != 0 {
		l = bc
		n = bb
		goto b
	}
	dL = bc
	dM = bb
	goto t
al:
	ee = m.G1
	ar = Q + bJ
	bL = m.Env.PyBytes_FromStringAndSize(m, ar, int32(25))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[210]))) = bL
	if bL == 0 {
		goto e
	}
	ef = m.G1
	bM = m.Env.PyBytes_FromStringAndSize(m, ar+25, int32(22))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[211]))) = bM
	if bM == 0 {
		goto e
	}
	eg = m.G1
	bN = m.Env.PyBytes_FromStringAndSize(m, ar+47, int32(17))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[212]))) = bN
	if bN == 0 {
		goto e
	}
	eh = m.G1
	bO = m.Env.PyBytes_FromStringAndSize(m, ar+64, int32(23))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[213]))) = bO
	if bO == 0 {
		goto e
	}
	bP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bP {
		goto u
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bQ
	if bQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	aV = 104
am:
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei+956756+aV)))
	ek = m.Env.PyObject_Hash(m, ej)
	a = m.M
	if ek == -1 {
		goto j
	}
	bR = aV + 4
	if bR != 332 {
		aV = bR
		goto am
	}
	el = m.G8
	*(*int32)(unsafe.Add(a, uint32(k))) = el
	bS = 1
	S = m.Env.PyTuple_Pack(m, bS, k)
	a = m.M
	if S == 0 {
		goto an
	}
	bT = m.G1
	bU = Fn1288(m, 0, bT+783552, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[214]))) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bV {
		bX = bU
		goto ao
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bW
	if bW != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ap:
	em = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[214])))
	bX = en
ao:
	if bX != 0 {
		goto v
	}
an:
	eo = m.Env.PyErr_Occurred(m)
	a = m.M
	if eo == 0 {
		goto v
	}
	l = bS
	n = 1
	goto b
ai:
	ed = m.G1
	*(*int32)(unsafe.Add(a, uint32(ed+956756+ao+104))) = aq
	bJ = aT + bF
	bK = aU + 1
	if bK != 53 {
		ao = ao + 4
		aT = bJ
		aU = bK
		goto ah
	}
	goto al
e:
	a9 = 1
	ba = 0
	dH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dH {
		l = ba
		n = a9
		goto b
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dI
	if dI == 0 {
		dL = ba
		dM = a9
		goto t
	}
	l = ba
	n = a9
	goto b
v:
	ep = m.Env.PyErr_Occurred(m)
	a = m.M
	if ep != 0 {
		goto d
	}
	eq = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[215])))
	if er == 0 {
		goto aq
	}
	aW = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[203])))
	et = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[216])))
	eu = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[217])))
	ev = m.Env.PyObject_SetAttr(m, es, et, eu)
	a = m.M
	if ev < 0 {
		goto d
	}
aq:
	aX = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aX == 0 {
		goto d
	}
	ew = m.G1
	ex = m.Env.PyDict_GetItemString(m, aX, ew+6039)
	a = m.M
	if ex != 0 {
		goto ar
	}
	bY = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[203])))
	ez = m.Env.PyDict_SetItemString(m, aX, bY+6039, ey)
	a = m.M
	if ez < 0 {
		goto d
	}
ar:
	q = m.G1
	aY = m.G16
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[218]))) = aY
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[219]))) = aY
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[220]))) = aY
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[221]))) = q + 957068
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[222]))) = q + 957040
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[223]))) = q + 957028
	eA = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = eA
	bZ = 1
	b0 = m.Env.PyTuple_FromArray(m, k+48, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[225]))) = b0
	if b0 != 0 {
		goto as
	}
	l = bZ
	n = 1
	goto b
d:
	dG = 1
	l = dG
	n = dG
	goto b
as:
	eB = Fn1289(m)
	a = m.M
	if eB < 0 {
		goto d
	}
	eC = Fn1290(m)
	a = m.M
	if eC < 0 {
		goto d
	}
	aZ = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = eE
	C = 1
	eF = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[228])))
	t = Fn1291(m, eF, k+48)
	a = m.M
	if t == 0 {
		l = C
		n = 6
		goto b
	}
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[227])))
	as = 6
	b3 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[226])))
	I = Fn1292(m, t, b3)
	a = m.M
	if I == 0 {
		az = as
		aA = t
		goto f
	}
	b4 = 0
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[204])))
	eI = m.Env.PyDict_SetItem(m, eH, b3, I)
	a = m.M
	if eI < b4 {
		av = I
		aw = as
		ax = b4
		ay = t
		goto g
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b5 {
		goto w
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b6
	if b6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
w:
	J = Fn1292(m, t, b2)
	a = m.M
	if J == 0 {
		az = as
		aA = t
		goto f
	}
	b7 = 0
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[204])))
	eL = m.Env.PyDict_SetItem(m, eK, b2, J)
	a = m.M
	if eL < b7 {
		av = J
		aw = as
		ax = b7
		ay = t
		goto g
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b8 {
		goto x
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b9
	if b9 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
x:
	ca = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ca {
		goto y
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cb
	if cb != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
y:
	a0 = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[231])))
	u = Fn1291(m, eO, k+48)
	a = m.M
	if u != 0 {
		goto at
	}
	l = C
	n = 8
	goto b
h:
	if G == 0 {
		goto k
	}
	dC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dC {
		goto k
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dD
	if dD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
k:
	if F == 0 {
		l = C
		n = E
		goto b
	}
	dE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dE {
		l = C
		n = E
		goto b
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dF
	if dF != 0 {
		l = C
		n = E
		goto b
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	l = C
	n = E
	goto b
l:
	dA = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dA {
		E = af
		F = ag
		G = ah
		goto h
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dB
	if dB != 0 {
		E = af
		F = ag
		G = ah
		goto h
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	E = af
	F = ag
	G = ah
	goto h
i:
	if ae == 0 {
		E = ab
		F = ac
		G = ad
		goto h
	}
	af = ab
	ag = ac
	ah = ad
	ai = ae
	goto l
z:
	dy = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dy {
		ab = aC
		ac = aD
		ad = aE
		ae = aF
		goto i
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dz
	if dz != 0 {
		ab = aC
		ac = aD
		ad = aE
		ae = aF
		goto i
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	ab = aC
	ac = aD
	ad = aE
	ae = aF
	goto i
a:
	dw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dw {
		goto A
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dx
	if dx != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	if f == 0 {
		ab = g
		ac = h
		ad = i
		ae = j
		goto i
	}
	aB = f
	aC = g
	aD = h
	aE = i
	aF = j
	goto z
B:
	a8 = 0
	f = a8
	g = dt
	h = du
	e = dv
	i = a8
	j = a8
	goto a
f:
	dt = az
	du = 0
	dv = aA
	goto B
g:
	ds = 0
	f = av
	g = aw
	h = ax
	e = ay
	i = ds
	j = ds
	goto a
at:
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[230])))
	at = 8
	ce = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[229])))
	K = Fn1292(m, u, ce)
	a = m.M
	if K == 0 {
		az = at
		aA = u
		goto f
	}
	cf = 0
	eP = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[204])))
	eR = m.Env.PyDict_SetItem(m, eQ, ce, K)
	a = m.M
	if eR < cf {
		av = K
		aw = at
		ax = cf
		ay = u
		goto g
	}
	cg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cg {
		goto C
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ch
	if ch != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
C:
	L = Fn1292(m, u, cd)
	a = m.M
	if L == 0 {
		az = at
		aA = u
		goto f
	}
	ci = 0
	eS = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[204])))
	eU = m.Env.PyDict_SetItem(m, eT, cd, L)
	a = m.M
	if eU < ci {
		av = L
		aw = at
		ax = ci
		ay = u
		goto g
	}
	cj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cj {
		goto D
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ck
	if ck != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
D:
	cl = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cl {
		goto E
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cm
	if cm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
E:
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[230])))
	N = Fn1293(m, eW)
	a = m.M
	if N == 0 {
		l = C
		n = 11
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = N
	a1 = 0
	cn = 11
	o = m.Env.PyTuple_FromArray(m, k+48, int32(1))
	a = m.M
	if o == a1 {
		dt = cn
		du = a1
		dv = N
		goto B
	}
	co = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < co {
		goto F
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cp
	if cp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
F:
	cq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cq {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cq + 1
au:
	c = Fn1294(m, o)
	a = m.M
	if c == 0 {
		cr = 0
		f = o
		g = cn
		h = a1
		e = o
		i = cr
		j = cr
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cs {
		goto G
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ct
	if ct != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	d = Fn1295(m, c)
	a = m.M
	if d == 0 {
		cu = 0
		aB = o
		aC = 11
		aD = cu
		aE = cu
		aF = c
		goto z
	}
	au = 11
	a2 = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[232])))
	eX = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[233])))
	eY = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[234])))
	b = Fn1296(m, d, c, cv, cv, eX, eY)
	a = m.M
	if b == 0 {
		cw = 0
		f = o
		g = au
		h = cw
		e = d
		i = cw
		j = c
		goto a
	}
	if c == o {
		goto av
	}
	cx = 0
	eZ = m.G1
	e0 = m.Env.PyDict_SetItemString(m, b, eZ+96495, o)
	a = m.M
	if e0 < cx {
		f = o
		g = au
		h = cx
		e = d
		i = b
		j = c
		goto a
	}
av:
	cy = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cy {
		goto H
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cz
	if cz != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e2 = m.G16
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[235])))
	cC = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[236])))
	if e1 != e2 {
		goto aw
	}
	e3 = m.Env.PyDict_SetItem(m, b, cC, cB)
	a = m.M
	cD = e3
ax:
	a3 = 0
	if a3 <= cD {
		goto ay
	}
	f = 0
	g = 16
	h = a3
	e = d
	i = b
	j = c
	goto a
aw:
	e4 = m.Env.PyObject_SetItem(m, b, cC, cB)
	a = m.M
	cD = e4
	goto ax
ay:
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		f = 0
		g = 18
		h = a3
		e = d
		i = b
		j = c
		goto a
	}
	a4 = 0
	cE = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[237])))
	e6 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[238])))
	e7 = m.Env.PyDict_SetItem(m, v, e5, e6)
	a = m.M
	if !(a4 <= e7) {
		f = v
		g = 18
		h = a4
		e = d
		i = b
		j = c
		goto a
	}
	T = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[239])))
	e9 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[233])))
	fa = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[204])))
	fb = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[240])))
	w = Fn1297(m, T+783488, e8, e9, fa, fb)
	a = m.M
	if w == 0 {
		f = v
		g = 18
		h = a4
		e = d
		i = b
		j = c
		goto a
	}
	fc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+76)) = v
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < U {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = U + 1
	if U == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	fd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fe = m.G16
	ff = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[241])))
	if fd != fe {
		goto az
	}
	fg = m.Env.PyDict_SetItem(m, b, cF, w)
	a = m.M
	cG = fg
aA:
	cH = 0
	if cH <= cG {
		goto aB
	}
	f = cH
	g = 18
	h = w
	e = d
	i = b
	j = c
	goto a
az:
	fh = m.Env.PyObject_SetItem(m, b, cF, w)
	a = m.M
	cG = fh
	goto aA
aB:
	cI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cI {
		goto I
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cJ
	if cJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
I:
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		cK = 0
		f = cK
		g = 21
		h = cK
		e = d
		i = b
		j = c
		goto a
	}
	cL = 0
	cM = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[242])))
	fj = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[229])))
	fk = m.Env.PyDict_SetItem(m, r, fi, fj)
	a = m.M
	if !(cL <= fk) {
		f = cL
		g = 21
		h = r
		e = d
		i = b
		j = c
		goto a
	}
	a5 = 0
	cN = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[237])))
	fm = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[243])))
	fn = m.Env.PyDict_SetItem(m, r, fl, fm)
	a = m.M
	if !(a5 <= fn) {
		f = a5
		g = 21
		h = r
		e = d
		i = b
		j = c
		goto a
	}
	V = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[244])))
	fp = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[233])))
	fq = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[204])))
	fr = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[245])))
	x = Fn1297(m, V+783504, fo, fp, fq, fr)
	a = m.M
	if x == 0 {
		f = a5
		g = 21
		h = r
		e = d
		i = b
		j = c
		goto a
	}
	fs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+76)) = r
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < W {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = W + 1
	if W == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = W
	if W != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	ft = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fu = m.G16
	fv = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[246])))
	if ft != fu {
		goto aC
	}
	fw = m.Env.PyDict_SetItem(m, b, cO, x)
	a = m.M
	cP = fw
aD:
	cQ = 0
	if cQ <= cP {
		goto aE
	}
	f = x
	g = 21
	h = cQ
	e = d
	i = b
	j = c
	goto a
aC:
	fx = m.Env.PyObject_SetItem(m, b, cO, x)
	a = m.M
	cP = fx
	goto aD
aE:
	cR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cR {
		goto J
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cS
	if cS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
J:
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		cT = 0
		f = cT
		g = 30
		h = cT
		e = d
		i = b
		j = c
		goto a
	}
	a6 = 0
	cU = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[237])))
	fz = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[229])))
	fA = m.Env.PyDict_SetItem(m, y, fy, fz)
	a = m.M
	if !(a6 <= fA) {
		f = y
		g = 30
		h = a6
		e = d
		i = b
		j = c
		goto a
	}
	X = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[247])))
	fC = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[233])))
	fD = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[204])))
	fE = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[248])))
	z = Fn1297(m, X+783520, fB, fC, fD, fE)
	a = m.M
	if z == 0 {
		f = y
		g = 30
		h = a6
		e = d
		i = b
		j = c
		goto a
	}
	fF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+76)) = y
	Y = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Y {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Y + 1
	if Y == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	fG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fH = m.G16
	fI = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[249])))
	if fG != fH {
		goto aF
	}
	fJ = m.Env.PyDict_SetItem(m, b, cV, z)
	a = m.M
	cW = fJ
aG:
	cX = 0
	if cX <= cW {
		goto aH
	}
	f = cX
	g = 30
	h = z
	e = d
	i = b
	j = c
	goto a
aF:
	fK = m.Env.PyObject_SetItem(m, b, cV, z)
	a = m.M
	cW = fK
	goto aG
aH:
	cY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cY {
		goto K
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cZ
	if cZ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
K:
	s = m.Env.PyDict_New(m)
	a = m.M
	if s == 0 {
		c0 = 0
		f = c0
		g = 34
		h = c0
		e = d
		i = b
		j = c
		goto a
	}
	c1 = 0
	c2 = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[250])))
	fM = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[243])))
	fN = m.Env.PyDict_SetItem(m, s, fL, fM)
	a = m.M
	if !(c1 <= fN) {
		f = c1
		g = 34
		h = s
		e = d
		i = b
		j = c
		goto a
	}
	a7 = 0
	c3 = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[237])))
	fP = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[238])))
	fQ = m.Env.PyDict_SetItem(m, s, fO, fP)
	a = m.M
	if !(a7 <= fQ) {
		f = a7
		g = 34
		h = s
		e = d
		i = b
		j = c
		goto a
	}
	Z = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[251])))
	fS = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[233])))
	fT = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[204])))
	fU = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[252])))
	A = Fn1297(m, Z+783536, fR, fS, fT, fU)
	a = m.M
	if A == 0 {
		f = a7
		g = 34
		h = s
		e = d
		i = b
		j = c
		goto a
	}
	fV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+76)) = s
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aa {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aa + 1
	if aa == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aa
	if aa != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	fW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fX = m.G16
	fY = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[253])))
	if fW != fX {
		goto aI
	}
	fZ = m.Env.PyDict_SetItem(m, b, c4, A)
	a = m.M
	c5 = fZ
aJ:
	c6 = 0
	if c6 <= c5 {
		goto aK
	}
	f = A
	g = 34
	h = c6
	e = d
	i = b
	j = c
	goto a
aI:
	f0 = m.Env.PyObject_SetItem(m, b, c4, A)
	a = m.M
	c5 = f0
	goto aJ
aK:
	c7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c7 {
		goto L
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c8
	if c8 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
L:
	f1 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[232])))
	D = Fn1298(m, d, f2, c, b)
	a = m.M
	if D == 0 {
		c9 = 0
		f = c9
		g = au
		h = c9
		e = d
		i = b
		j = c
		goto a
	}
	f3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	da = 0
	db = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[204])))
	f5 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[232])))
	f6 = m.Env.PyDict_SetItem(m, f4, f5, D)
	a = m.M
	if f6 < da {
		f = D
		g = au
		h = da
		e = d
		i = b
		j = c
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dc {
		goto M
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dd
	if dd != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
M:
	de = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < de {
		goto N
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = df
	if df != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
N:
	dg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dg {
		goto O
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dh
	if dh != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	di = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < di {
		goto P
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dj
	if dj != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
P:
	f7 = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = f8
	O = Fn1299(m, k+48, 1)
	a = m.M
	if O == 0 {
		l = 1
		n = 43
		goto b
	}
	dk = 0
	dl = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[204])))
	ga = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[254])))
	gb = m.Env.PyDict_SetItem(m, f9, ga, O)
	a = m.M
	if !(dk <= gb) {
		af = 43
		ag = dk
		ah = 0
		ai = O
		goto l
	}
	dm = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dm {
		goto Q
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dn
	if dn != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Q:
	P = m.Env.PyDict_New(m)
	a = m.M
	if P == 0 {
		goto d
	}
	do = 0
	dp = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[204])))
	gd = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[255])))
	ge = m.Env.PyDict_SetItem(m, gc, gd, P)
	a = m.M
	if !(do <= ge) {
		af = 1
		ag = do
		ah = 0
		ai = P
		goto l
	}
	dq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dq {
		goto c
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dr
	if dr != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto c
V:
	gm = m.Env.PyErr_Occurred(m)
	a = m.M
	if gm != 0 {
		goto c
	}
	gn = m.G1
	gp = m.G3
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	m.Env.PyErr_SetString(m, gq, gn+6034)
	a = m.M
	goto c
X:
	dR = 0
	goto Y
}
func Fn2567(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a3, dL, b, a4, ac, a5, aw, a6, ax, a7, ay, a8, dM, dN, az, a9 int32
	var aA, ba, aB, bb, ad, dO, dP, dQ, dR, dS, bc, bd, aC, aD, dT, aE int32
	var aF, A, B, dU, dV, dW, dX, be, bf, H, t, c, dY, aG, dZ, I int32
	var bg, bh, d0, d1, d2, bi, k, d3, d4, aH, aI, bj, bk, bl, bm, bn int32
	var J, C, bo, h, bp, bq, br, bs, d5, d6, d7, d8, bt, bu, bv, bw int32
	var bx, by, d9, aJ, ea, K, bz, bA, eb, ec, ed, bB, bC, bD, u, bE int32
	var ee, aK, ef, L, bF, bG, eg, eh, ei, bH, v, bI, bJ, bK, bL, bM int32
	var bN, bO, ej, aL, ek, N, bP, bQ, el, em, en, bR, eo, bS, ep, bT int32
	var eq, er, w, bU, bV, bW, bX, es, aM, et, O, bY, bZ, eu, ev, ew int32
	var b0, P, b1, b2, i, ex, ey, b3, ez, b4, eA, eB, g, aN, b5, aO int32
	var eC, eD, f, b6, aP, b7, b8, b9, eE, eF, eG, ca, cb, cc, eH, ae int32
	var aQ, cd, s, Q, ce, cf, cg, ch, ci, eI, aR, eJ, R, cj, ck, eK int32
	var eL, eM, cl, l, eN, eO, aS, aT, cm, cn, co, cp, S, cq, D, cr int32
	var cs, ct, cu, cv, cw, cx, af, cy, cz, n, eP, cA, eQ, cB, eR, eS int32
	var o, cC, cD, eT, eU, aU, aV, cE, cF, cG, cH, E, T, cI, cJ, eV int32
	var eW, ag, cK, cL, cM, cN, cO, cP, cQ, p, eX, cR, eY, cS, eZ, e0 int32
	var q, cT, cU, e1, e2, aW, aX, cV, cW, cX, cY, U, F, cZ, c0, e3 int32
	var e4, ah, c1, c2, c3, c4, c5, c6, c7, ai, aj, ak, al, aY, aZ, a0 int32
	var c8, c9, x, y, z, da, db, V, W, X, Y, dc, dd, am, de, j int32
	var e5, df, e6, dg, e7, e8, r, an, dh, e9, fa, a1, a2, di, dj, dk int32
	var dl, G, Z, dm, dn, fb, fc, ao, do, dp, dq, dr, ds, dt, du, dv int32
	var dw, d, dx, e, ap, dy, dz, aq, dA, dB, ar, dC, dD, aa, as, fd int32
	var fe, ff, at, dE, dF, au, dG, dH, av, dI, dJ, dK, ab int32
	var fg, fh int64
	_, _ = dQ, ff
	a3 = 0
	dL = m.G0
	b = dL - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	a4 = m.G1
	fg = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fh
	if l3 == a3 {
		goto y
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ac < 0 {
		goto e
	}
	if ac == 0 {
		goto y
	}
	a5 = l1 + l2<<2
	switch l2 {
	case 0:
		goto aq
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto ar
	default:
	}
as:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad + 72198
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad + 27538
	dO = m.G15
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_Format(m, dP, ad+124398, b)
	a = m.M
f:
	au = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if au == 0 {
		goto l
	}
	dG = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dG {
		goto l
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dH
	if dH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
l:
	av = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if av == 0 {
		goto m
	}
	dI = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dI {
		goto m
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dJ
	if dJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
m:
	dK = m.G1
	Fn2443(m, dK+72162, 284, dK+3187)
	a = m.M
	ab = 0
g:
	m.G0 = b + 96
	return ab
e:
	at = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if at == 0 {
		goto f
	}
	dE = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dE {
		goto f
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dF
	if dF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as + 72198
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = as + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = as + 27538
	fd = m.G15
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = m.Env.PyErr_Format(m, fe, as+124398, b+32)
	a = m.M
	goto e
at:
	aa = B + 2
	goto c
au:
	aa = B + 3
	goto c
av:
	aa = l2 + aD
	goto c
h:
	bf = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	t = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dY = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[258])))
	aG = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[259])))
	dZ = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dY, aG, dZ)
	a = m.M
	if I == 0 {
		goto aw
	}
	bg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bg {
		k = I
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bg + 1
	k = I
B:
	d3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d4 = m.G12
	if d3 == d4 {
		goto ax
	}
	bn = b + 84
	J = k
	C = 0
	bo = -2147483646
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	h = Fn2432(m, J, bn, bo)
	a = m.M
	if C == 0 {
		goto n
	}
	bp = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bp {
		goto n
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bq
	if bq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
n:
	br = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < br {
		goto C
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bs
	if bs != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
C:
	if h == 0 {
		goto o
	}
	d5 = m.G18
	if h == d5 {
		goto D
	}
	d6 = m.G17
	if h == d6 {
		goto D
	}
	d7 = m.G5
	if h != d7 {
		goto az
	}
D:
	d8 = m.G18
	bv = base.B2i32(h == d8)
aA:
	bw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bw {
		goto E
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bx
	if bx != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	if bv != 0 {
		goto aB
	}
	by = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[258])))
	aJ = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[260])))
	ea = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, d9, aJ, ea)
	a = m.M
	if K == 0 {
		goto aC
	}
	bz = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bz {
		j = K
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bz + 1
	j = K
F:
	e5 = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[261])))
	e6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(e6)+72))
	if dg == 0 {
		goto aD
	}
	e7 = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, j, df)
	a = m.M
	r = e7
aE:
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if r == 0 {
		goto aF
	}
	if 1073741823 < an {
		goto G
	}
	dh = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dh
	if dh != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	e9 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fa = m.G12
	if e9 == fa {
		goto aG
	}
	G = 0
	Z = r
	dm = b + 80 | 4
	dn = -2147483645
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	fb = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fc
	ao = Fn2432(m, Z, dm, dn)
	a = m.M
	if G == 0 {
		goto p
	}
	do = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < do {
		goto p
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dp
	if dp != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
p:
	dq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dq {
		goto H
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dr
	if dr != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
H:
	if ao != 0 {
		goto aI
	}
	d = 300
a:
	dx = m.G1
	Fn2443(m, dx+72162, d, dx+3187)
	a = m.M
I:
	e = 0
b:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ap == 0 {
		goto q
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dy {
		goto q
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dz
	if dz != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
q:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aq == 0 {
		goto r
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dA {
		goto r
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dB
	if dB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
r:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ar == 0 {
		ab = e
		goto g
	}
	dC = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dC {
		ab = e
		goto g
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dD
	if dD != 0 {
		ab = e
		goto g
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	ab = e
	goto g
J:
	bc = 3
	bd = l2 & bc
	if bd == bc {
		aF = l2
		goto aJ
	}
	aC = b + 64 + l2<<2
	aD = 0
aK:
	dT = *(*int32)(unsafe.Add(a, uint32(aC)))
	if dT == 0 {
		goto av
	}
	aE = aD + 1
	if bd^aE != 3 {
		aC = aC + 4
		aD = aE
		goto aK
	}
	aF = l2 + aE
aJ:
	if uint32(l2) < 3 {
		goto h
	}
	A = b + 64 + aF<<2
	B = aF
aL:
	dU = *(*int32)(unsafe.Add(a, uint32(A)))
	if dU == 0 {
		aa = B
		goto c
	}
	dV = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if dV != 0 {
		goto aM
	}
	aa = B + 1
	goto c
aq:
	dR = m.G1
	dS = Fn2528(m, l3, a5, b+80, b+64, l2, ac, dR+72198)
	a = m.M
	if dS < 0 {
		goto e
	}
	goto J
y:
	if l2 != 3 {
		goto as
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a9 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a9 + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ba {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = ba + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bb {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bb + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	goto h
z:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a8 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a8 + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ay
	dM = m.G1
	dN = Fn2528(m, l3, a5, b+80, b+64, l2, ac, dM+72198)
	a = m.M
	if dN < 0 {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto J
A:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a7 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a7 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	goto z
ar:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a6 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a6 + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aw
	goto A
aM:
	dW = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if dW == 0 {
		goto at
	}
	dX = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if dX == 0 {
		goto au
	}
	be = B + 4
	if be != 3 {
		A = A + 16
		B = be
		goto aL
	}
	goto h
o:
	d = 299
	goto a
aw:
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto aT
	}
	d0 = m.G22
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = m.Env.PyErr_GivenExceptionMatches(m, bh, d1)
	a = m.M
	if d2 == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aT:
	bi = Fn2446(m, aG)
	a = m.M
	if bi == 0 {
		goto o
	}
	k = bi
	goto B
ax:
	aH = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bj {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bj + 1
aU:
	bk = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bk {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bk + 1
aV:
	bl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bl {
		goto K
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bm
	if bm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	bn = b + 80
	J = aH
	C = aI
	bo = 3
	goto ay
i:
	de = m.G1
	Fn2443(m, de+72162, am, de+3187)
	a = m.M
	goto I
s:
	dc = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dc {
		am = Y
		goto i
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dd
	if dd != 0 {
		am = Y
		goto i
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	am = Y
	goto i
j:
	if V == 0 {
		am = W
		goto i
	}
	X = V
	Y = W
	goto s
d:
	da = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < da {
		V = x
		W = z
		goto j
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = db
	if db != 0 {
		V = x
		W = z
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	V = x
	W = z
	goto j
L:
	c8 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c8 {
		goto M
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c9
	if c9 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
M:
	if aZ == 0 {
		V = aY
		W = a0
		goto j
	}
	x = aY
	y = aZ
	z = a0
	goto d
k:
	al = ai
	aY = 0
	aZ = aj
	a0 = ak
	goto L
az:
	bt = 0
	bu = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if bt <= bu {
		bv = bu
		goto aA
	}
	ai = h
	aj = bt
	ak = 299
	goto k
aB:
	bC = 303
	bD = m.Env.PyObject_Size(m, c)
	a = m.M
	if bD == -1 {
		d = bC
		goto a
	}
	u = m.Env.PyLong_FromSsize_t(m, bD)
	a = m.M
	if u == 0 {
		d = bC
		goto a
	}
	bE = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[258])))
	aK = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[263])))
	ef = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, ee, aK, ef)
	a = m.M
	if L == 0 {
		goto aW
	}
	bF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bF {
		v = L
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bF + 1
	v = L
N:
	bI = 0
	bJ = Fn2568(m, u, v)
	a = m.M
	if bI <= bJ {
		goto aX
	}
	al = u
	aY = v
	aZ = bI
	a0 = 303
	goto L
aC:
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA == 0 {
		goto O
	}
	eb = m.G22
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_GivenExceptionMatches(m, bA, ec)
	a = m.M
	if ed != 0 {
		goto aY
	}
	d = 300
	goto a
O:
	bB = Fn2446(m, aJ)
	a = m.M
	if bB != 0 {
		j = bB
		goto F
	}
	d = 300
	goto a
aY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
P:
	ai = u
	aj = 0
	ak = 303
	goto k
aW:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto aZ
	}
	eg = m.G22
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_GivenExceptionMatches(m, bG, eh)
	a = m.M
	if ei == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	bH = Fn2446(m, aK)
	a = m.M
	if bH == 0 {
		goto P
	}
	v = bH
	goto N
aX:
	bK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bK {
		goto Q
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bL
	if bL != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Q:
	bM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bM {
		goto R
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bN
	if bN != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
R:
	if bJ == 0 {
		goto a0
	}
	bO = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[258])))
	aL = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[260])))
	ek = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, ej, aL, ek)
	a = m.M
	if N == 0 {
		goto a1
	}
	bP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bP {
		p = N
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bP + 1
	p = N
S:
	eX = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[261])))
	eY = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(eY)+72))
	if cS == 0 {
		goto a2
	}
	eZ = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, p, cR)
	a = m.M
	q = eZ
a3:
	if q != 0 {
		goto a4
	}
	x = 0
	y = p
	z = 304
	goto d
a0:
	eo = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[264])))
	ep = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(ep)+72))
	if bT == 0 {
		goto a5
	}
	eq = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, c, bS)
	a = m.M
	w = eq
a6:
	if w != 0 {
		goto a7
	}
	d = 307
	goto a
a1:
	bQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bQ == 0 {
		goto T
	}
	el = m.G22
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_GivenExceptionMatches(m, bQ, em)
	a = m.M
	if en != 0 {
		goto a8
	}
	d = 304
	goto a
T:
	bR = Fn2446(m, aL)
	a = m.M
	if bR != 0 {
		p = bR
		goto S
	}
	d = 304
	goto a
a8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
a5:
	er = m.Env.PyObject_GetAttr(m, c, bS)
	a = m.M
	w = er
	goto a6
a7:
	bU = m.Env.PySequence_Contains(m, w, t)
	a = m.M
	if !(0 <= bU) {
		X = w
		Y = 307
		goto s
	}
	bV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bV {
		goto U
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bW
	if bW != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
U:
	if bU != 1 {
		goto a9
	}
	bX = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[258])))
	aM = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[260])))
	et = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, es, aM, et)
	a = m.M
	if O == 0 {
		goto ba
	}
	bY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bY {
		n = O
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bY + 1
	n = O
V:
	eP = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[261])))
	eQ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(eQ)+72))
	if cB == 0 {
		goto bb
	}
	eR = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, n, cA)
	a = m.M
	o = eR
bc:
	if o != 0 {
		goto bd
	}
	ai = n
	aj = 0
	ak = 308
	goto k
a9:
	P = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if P != 0 {
		goto be
	}
	d = 310
	goto a
ba:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto W
	}
	eu = m.G22
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_GivenExceptionMatches(m, bZ, ev)
	a = m.M
	if ew != 0 {
		goto bf
	}
	d = 308
	goto a
W:
	b0 = Fn2446(m, aM)
	a = m.M
	if b0 != 0 {
		n = b0
		goto V
	}
	d = 308
	goto a
bf:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
be:
	b1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b1 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = b1 + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = t
	b2 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b2 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = b2 + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = H
	i = m.Env.PyList_New(m, int32(1))
	a = m.M
	if i == 0 {
		X = P
		Y = 310
		goto s
	}
	ex = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(ex))) = P
	ey = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[264])))
	ez = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(ez)+72))
	if b4 == 0 {
		goto bi
	}
	eA = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, c, b3)
	a = m.M
	g = eA
bj:
	aN = 310
	if g != 0 {
		goto bk
	}
	x = 0
	y = i
	z = aN
	goto d
bi:
	eB = m.Env.PyObject_GetAttr(m, c, b3)
	a = m.M
	g = eB
	goto bj
bk:
	b5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b5 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = b5 + 1
bl:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aO
	eC = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	f = m.Env.PyObject_VectorcallMethod(m, eD, b+80, int32(-2147483647), aO)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b6 {
		goto t
	}
	aP = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aP
	if aP != 0 {
		b8 = aP
		goto bm
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b7 {
		goto t
	}
	b8 = b7
bm:
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b9
	if b9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	if f == 0 {
		x = aO
		y = i
		z = aN
		goto d
	}
	eE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eF = m.G14
	if eE != eF {
		goto X
	}
	eG = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, f)
	a = m.M
	if eG == 0 {
		goto X
	}
	ca = *(*int32)(unsafe.Add(a, uint32(f)))
	if ca <= 1073741823 {
		goto bn
	}
	s = f
u:
	Q = m.Env.PyNumber_Add(m, i, s)
	a = m.M
	if Q != 0 {
		goto bo
	}
	ai = s
	aj = i
	ak = 310
	goto k
Y:
	if 1073741823 < aQ {
		s = ae
		goto u
	}
	cd = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cd
	if cd != 0 {
		s = ae
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	s = ae
	goto u
X:
	cc = m.Env.PySequence_List(m, f)
	a = m.M
	if cc != 0 {
		goto bp
	}
	x = f
	y = i
	z = aN
	goto d
bn:
	cb = ca + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cb
	ae = f
	aQ = cb
	goto Y
bp:
	eH = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = cc
	aQ = eH
	goto Y
bo:
	ce = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ce {
		goto Z
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cf
	if cf != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Z:
	cg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cg {
		goto aa
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ch
	if ch != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aa:
	ci = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[258])))
	aR = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[266])))
	eJ = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, eI, aR, eJ)
	a = m.M
	if R == 0 {
		goto bq
	}
	cj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cj {
		l = R
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cj + 1
	l = R
ab:
	eN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eO = m.G12
	if eN == eO {
		goto br
	}
	S = l
	cq = b + 84
	D = 0
	cr = -2147483647
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	cs = Fn2432(m, S, cq, cr)
	a = m.M
	if D == 0 {
		goto v
	}
	ct = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ct {
		goto v
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cu
	if cu != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
v:
	cv = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cv {
		goto ac
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cw
	if cw != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ac:
	if cs != 0 {
		af = cs
		goto bt
	}
ad:
	cx = m.G1
	Fn2443(m, cx+72162, 311, cx+3187)
	a = m.M
	af = 0
bt:
	cy = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cy {
		e = af
		goto b
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cz
	if cz != 0 {
		e = af
		goto b
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	e = af
	goto b
bq:
	ck = m.Env.PyErr_Occurred(m)
	a = m.M
	if ck == 0 {
		goto bu
	}
	eK = m.G22
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = m.Env.PyErr_GivenExceptionMatches(m, ck, eL)
	a = m.M
	if eM == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bu:
	cl = Fn2446(m, aR)
	a = m.M
	if cl == 0 {
		goto ad
	}
	l = cl
	goto ab
br:
	aS = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cm {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cm + 1
bv:
	cn = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cn {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = cn + 1
bw:
	co = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < co {
		goto ae
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cp
	if cp != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ae:
	S = aS
	cq = b + 80
	D = aT
	cr = 2
	goto bs
bb:
	eS = m.Env.PyObject_GetAttr(m, n, cA)
	a = m.M
	o = eS
	goto bc
bd:
	cC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cC {
		goto af
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cD
	if cD != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
af:
	eT = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eU = m.G12
	if eT == eU {
		goto bx
	}
	E = 0
	T = o
	cI = b + 84
	cJ = -2147483646
by:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eW
	ag = Fn2432(m, T, cI, cJ)
	a = m.M
	if E == 0 {
		goto w
	}
	cK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cK {
		goto w
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cL
	if cL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
w:
	cM = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cM {
		goto ag
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cN
	if cN != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ag:
	if ag != 0 {
		goto bz
	}
	d = 308
	goto a
bx:
	aU = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cE {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cE + 1
bA:
	cF = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cF {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cF + 1
bB:
	cG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cG {
		goto ah
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cH
	if cH != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ah:
	E = aV
	T = aU
	cI = b + 80
	cJ = 3
	goto by
bz:
	cO = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cO {
		goto ai
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cP
	if cP != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ai:
	cQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cQ {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cQ + 1
	e = c
	goto b
a2:
	e0 = m.Env.PyObject_GetAttr(m, p, cR)
	a = m.M
	q = e0
	goto a3
a4:
	cT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cT {
		goto aj
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cU
	if cU != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aj:
	e1 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e2 = m.G12
	if e1 == e2 {
		goto bC
	}
	U = q
	F = 0
	cZ = b + 84
	c0 = -2147483647
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e4
	ah = Fn2432(m, U, cZ, c0)
	a = m.M
	if F == 0 {
		goto x
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c1 {
		goto x
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c2
	if c2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
x:
	c3 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c3 {
		goto ak
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = c4
	if c4 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ak:
	if ah != 0 {
		goto bE
	}
	d = 304
	goto a
bC:
	aW = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cV {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cV + 1
bF:
	cW = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cW {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cW + 1
bG:
	cX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cX {
		goto al
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cY
	if cY != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
al:
	U = aW
	F = aX
	cZ = b + 80
	c0 = 2
	goto bD
bE:
	c5 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c5 {
		goto am
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = c6
	if c6 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
am:
	c7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c7 {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c7 + 1
	e = c
	goto b
aD:
	e8 = m.Env.PyObject_GetAttr(m, j, df)
	a = m.M
	r = e8
	goto aE
aF:
	if 1073741823 < an {
		goto an
	}
	dv = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dv
	if dv != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
an:
	dw = m.G1
	Fn2443(m, dw+72162, 300, dw+3187)
	a = m.M
	goto I
aG:
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	di = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < di {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = di + 1
bH:
	dj = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dj {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dj + 1
bI:
	dk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dk {
		goto ao
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dl
	if dl != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ao:
	G = a2
	Z = a1
	dm = b + 80
	dn = 4
	goto aH
aI:
	ds = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ds {
		goto ap
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dt
	if dt != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ap:
	du = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < du {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = du + 1
	e = c
	goto b
}
func Fn3074(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ai, b, aj, t, u, z, ak, al, f, n, am, an, ao, o, A int32
	var d, B, ap, v, aq, j, C, p, ar, as, at, D, E, F, au, av int32
	var aw, G, H, c, ax, ay, w, x, I, J, K, L, h, k, N, O int32
	var P, e, Q, R, S, T, q, az, U, aA, V, aB, aC, W, r, X int32
	var aD, Y, aE, Z, aF, aG, aH, aI, aa, ab, ac, ad, ae, g, af, i int32
	var s, ag, ah, l int32
	var aJ int64
	_, _ = ao, at
	y = 0
	ai = m.G0
	b = ai - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	aj = m.G1
	aJ = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aJ
	if l3 == y {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto b
	}
	if t == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 124857
	ar = m.G15
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, p+124398, b)
	a = m.M
b:
	H = m.G1
	Fn3035(m, H+93231, 14, H+3530)
	a = m.M
	l = 0
c:
	m.G0 = b + 64
	return l
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if s == 0 {
		l = i
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ag {
		l = i
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ah
	if ah != 0 {
		l = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = i
	goto c
a:
	af = m.G1
	Fn3035(m, af+93231, g, af+3530)
	a = m.M
	i = 0
	goto d
e:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = m.G12
	if ax == ay {
		goto p
	}
	h = 0
	k = c
	N = b + 60
	O = -2147483648
q:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	e = Fn3055(m, k, N, O)
	a = m.M
	if h == P {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto f
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		goto j
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	if T != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	q = 15
	if e == 0 {
		g = q
		goto a
	}
	az = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[272])))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aA)+76))
	if V == 0 {
		goto r
	}
	aB = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, d, U, e)
	a = m.M
	W = aB
s:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if W < 0 {
		goto t
	}
	if 1073741823 < r {
		goto k
	}
	X = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	aD = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[273])))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(aE)+76))
	if Z == 0 {
		goto u
	}
	aF = m.G17
	aG = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, d, Y, aF)
	a = m.M
	aa = aG
v:
	if 0 <= aa {
		goto w
	}
	g = 16
	goto a
x:
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		goto l
	}
	au = m.G22
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_GivenExceptionMatches(m, F, av)
	a = m.M
	if aw != 0 {
		goto y
	}
	g = 15
	goto a
z:
	if f == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
g:
	B = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[270])))
	v = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[271])))
	aq = *(*int32)(unsafe.Add(a, uint32(v)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, ap, v, aq)
	a = m.M
	if j == 0 {
		goto x
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < C {
		c = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = C + 1
	c = j
	goto e
h:
	if l2 != 1 {
		goto o
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	d = o
	goto g
i:
	ak = m.G1
	al = Fn3075(m, l3, l1+l2<<2, b+56, b+52, l2, t, ak+93776)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if al < 0 {
		goto z
	}
	if l2 != 0 {
		d = f
		goto g
	}
	if f != 0 {
		d = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 124857
	am = m.G15
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, n+124398, b+32)
	a = m.M
	goto b
n:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < z {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = z + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	goto i
l:
	G = Fn3076(m, v)
	a = m.M
	if G != 0 {
		c = G
		goto e
	}
	g = 15
	goto a
y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
p:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
C:
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
D:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto m
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	h = x
	k = w
	N = b + 56
	O = 1
	goto q
r:
	aC = m.Env.PyObject_SetAttr(m, d, U, e)
	a = m.M
	W = aC
	goto s
t:
	if 1073741823 < r {
		g = q
		goto a
	}
	ae = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		g = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = q
	goto a
u:
	aH = m.G17
	aI = m.Env.PyObject_SetAttr(m, d, Y, aH)
	a = m.M
	aa = aI
	goto v
w:
	ab = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ac {
		i = ab
		goto d
	}
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac + 1
	i = ad
	goto d
}
func Fn3733(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, eS, b, bK, be, bf, bL, bg, bM, bh, bN, bi, eT, eU, bO, eV int32
	var az, bP, bj, bQ, eW, bR, eX, bS, bk, eY, aA, eZ, e0, e1, aB, bT int32
	var bU, aC, bV, bW, aD, bX, bl, bm, bn, bY, e2, aE, bZ, bo, e3, b0 int32
	var e4, b1, e5, b2, J, e6, b3, b4, b5, e7, e8, e9, aF, b6, b7, aG int32
	var b8, b9, ca, f, K, cb, aH, t, aI, aJ, fa, fb, aK, aL, aM, aN int32
	var aO, aP, U, cc, cd, ce, cf, cg, bp, ch, ci, cj, ck, cl, u, fc int32
	var bq, z, fd, cm, br, cn, bs, co, fe, aQ, c, d, cp, ff, bt, fg int32
	var V, cq, cr, fh, fi, fj, cs, g, fk, ct, fl, cu, fm, fn, j, aR int32
	var cv, fo, fp, W, X, cw, cx, bu, bv, cy, cz, v, A, aS, aT, fq int32
	var cA, aU, cB, cC, cD, cE, cF, cG, fr, cH, fs, cI, aV, cJ, cK, cL int32
	var cM, ft, cN, fu, cO, fv, fw, cP, Y, fx, B, w, fy, cQ, fz, fA int32
	var fB, fC, fD, bw, cR, cS, bx, fE, cT, by, cU, fF, fG, bz, fH, aW int32
	var cV, aX, cW, cX, cY, aY, cZ, c0, c1, c2, c3, c4, c5, fI, bA, fJ int32
	var Z, c6, c7, aZ, c8, c9, da, db, a0, dc, dd, de, fK, fL, fM, df int32
	var C, dg, k, fN, dh, fO, di, fP, fQ, l, dj, dk, dl, dm, dn, fR int32
	var bB, fS, aa, do, dp, fT, fU, fV, dq, n, fW, dr, fX, ds, fY, fZ int32
	var D, dt, du, dv, h, dw, dx, dy, dz, dA, dB, dC, dD, f0, bC, f1 int32
	var ab, dE, dF, f2, f3, f4, dG, o, f5, dH, f6, dI, f7, f8, E, ac int32
	var ad, ae, af, dJ, dK, dL, a1, dM, dN, dO, dP, dQ, i, dR, f9, bD int32
	var ga, ag, dS, dT, gb, gc, gd, dU, p, ge, dV, gf, dW, gg, gh, q int32
	var dX, dY, gi, gj, ah, ai, dZ, d0, bE, bF, d1, d2, a2, x, F, a3 int32
	var d3, L, d4, d5, d6, d7, d8, gk, bG, gl, aj, d9, ea, gm, gn, gp int32
	var eb, r, gq, ec, gr, ed, gs, gt, s, ee, ef, gu, gv, ak, al, eg int32
	var eh, bH, bI, ei, ej, y, G, a4, a5, ek, a6, el, em, en, eo, ep int32
	var eq, er, es, et, eu, ev, a7, a8, a9, ew, am, an, ao, ap, aq, ex int32
	var ey, ez, eA, eB, eC, eD, N, O, P, Q, eE, ar, as, at, au, eF int32
	var eG, av, aw, ba, eH, bJ, R, S, T, eI, eJ, H, I, eK, eL, e int32
	var bb, eM, eN, bc, eO, eP, bd, eQ, eR, ax int32
	var gw, gx int64
	_, _, _ = e1, e6, e9
	ay = 0
	eS = m.G0
	b = eS - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bK = m.G1
	gw = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gx
	if l3 == ay {
		goto M
	}
	be = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if be < 0 {
		goto m
	}
	if be == 0 {
		goto M
	}
	switch l2 {
	case 0:
		goto N
	case 1:
		goto O
	case 2:
		goto P
	case 3:
		goto av
	default:
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 54052
	e6 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ax
	}
	b3 = J + 6718
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b3
	if l2 < 1 {
		goto az
	}
	b4 = 3
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b4
	if l2 < 1 {
		goto aB
	}
	b5 = J + 27538
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b5
	e7 = m.G15
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = m.Env.PyErr_Format(m, e8, J+124398, b)
	a = m.M
e:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aF == 0 {
		goto n
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < b6 {
		goto n
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = b7
	if b7 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
n:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aG == 0 {
		goto o
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < b8 {
		goto o
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = b9
	if b9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
o:
	ca = m.G1
	Fn3445(m, ca+54039, 1183, ca+4445)
	a = m.M
	ax = 0
f:
	m.G0 = b + 96
	return ax
a:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bb == 0 {
		goto p
	}
	eM = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eM {
		goto p
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = eN
	if eN != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
p:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bc == 0 {
		goto q
	}
	eO = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eO {
		goto q
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = eP
	if eP != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
q:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bd == 0 {
		ax = e
		goto f
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eQ {
		ax = e
		goto f
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = eR
	if eR != 0 {
		ax = e
		goto f
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	ax = e
	goto f
r:
	fN = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[276])))
	fO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	di = *(*int32)(unsafe.Add(a, uint32(fO)+72))
	if di == 0 {
		goto aD
	}
	fP = m.T0[di].(func(*base.Module, int32, int32) int32)(m, k, dh)
	a = m.M
	l = fP
aE:
	dj = 1199
	if l != 0 {
		goto aF
	}
	dk = 0
	ac = k
	ad = dk
	ae = dk
	af = dj
Q:
	dJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if dJ <= 1073741823 {
		goto aG
	}
	N = 0
	O = ad
	P = ae
	Q = af
g:
	if O == 0 {
		av = N
		aw = P
		ba = Q
		goto s
	}
	ar = N
	as = O
	at = P
	au = Q
R:
	eF = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eF {
		av = ar
		aw = at
		ba = au
		goto s
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eG
	if eG != 0 {
		av = ar
		aw = at
		ba = au
		goto s
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	av = ar
	aw = at
	ba = au
s:
	eH = m.G1
	Fn3445(m, eH+54039, ba, eH+4445)
	a = m.M
	bJ = 0
	if aw == bJ {
		H = av
		I = bJ
		goto t
	}
	R = av
	S = bJ
	T = aw
u:
	eI = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eI {
		H = R
		I = S
		goto t
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eJ
	if eJ != 0 {
		H = R
		I = S
		goto t
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	H = R
	I = S
t:
	if H == 0 {
		e = I
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eK {
		e = I
		goto a
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eL
	if eL != 0 {
		e = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	e = I
	goto a
b:
	dg = m.G1
	Fn3445(m, dg+54039, C, dg+4445)
	a = m.M
	e = 0
	goto a
S:
	if ce == 0 {
		goto d
	}
	u = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fc = *(*int32)(unsafe.Add(a, uint32(u)+92))
	bq = fc
aH:
	z = *(*int32)(unsafe.Add(a, uint32(bq)))
	if z == 0 {
		goto aI
	}
	fd = m.G5
	if z != fd {
		goto aJ
	}
aI:
	cm = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	if cm != 0 {
		bq = cm
		goto aH
	}
	br = 0
	aQ = br
	c = br
	d = br
aK:
	cp = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[277])))
	bt = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[278])))
	fg = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, ff, bt, fg)
	a = m.M
	if V == 0 {
		goto aL
	}
	cq = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cq {
		g = V
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cq + 1
	g = V
T:
	fk = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[279])))
	fl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(fl)+72))
	if cu == 0 {
		goto aM
	}
	fm = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, g, ct)
	a = m.M
	j = fm
aN:
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if j == 0 {
		goto aO
	}
	if 1073741823 < aR {
		goto U
	}
	cv = aR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cv
	if cv != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
U:
	fo = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fp = m.G12
	if fo == fp {
		goto aP
	}
	v = 0
	A = j
	aS = ch
	aT = -2147483646
v:
	fq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fq
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	cA = 0
	aU = Fn3456(m, A, aS, aT, cA)
	a = m.M
	if v == cA {
		goto w
	}
	cB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cB {
		goto w
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cC
	if cC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
w:
	cD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cD {
		goto V
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cE
	if cE != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
V:
	if aU == 0 {
		goto c
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cF {
		goto W
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = cG
	if cG != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
W:
	fr = m.G5
	cH = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < cH {
		goto aQ
	}
	fs = m.G5
	*(*int32)(unsafe.Add(a, uint32(fs))) = cH + 1
aQ:
	cI = *(*int32)(unsafe.Add(a, uint32(u)+92))
	aV = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = aQ
	if aV == 0 {
		goto x
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cJ {
		goto x
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = cK
	if cK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
x:
	if c == 0 {
		goto y
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cL {
		goto y
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cM
	if cM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	ft = m.G5
	if d == 0 {
		e = ft
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(d)))
	fu = m.G5
	if 1073741823 < cN {
		e = fu
		goto a
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cO
	fv = m.G5
	if cO != 0 {
		e = fv
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	fw = m.G5
	e = fw
	goto a
aR:
	cc = 0
	cd = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if cc <= cd {
		ce = cd
		cf = f
		cg = K
		bp = aH
		ch = t
		ci = aI
		cj = t
		ck = aJ
		cl = cc
		goto S
	}
	C = 1188
	goto b
h:
	ce = U
	cf = aK
	cg = aL
	bp = aM
	ch = aN
	ci = aO
	cj = aP
	ck = U
	cl = 1
	goto S
z:
	cb = m.G18
	aH = *(*int32)(unsafe.Add(a, uint32(b)+64))
	t = b + 84
	aI = b + 80 | 4
	aJ = base.B2i32(f == cb)
	if f == cb {
		aK = f
		aL = K
		aM = aH
		aN = t
		aO = aI
		aP = t
		U = aJ
		goto h
	}
	fa = m.G17
	if f == fa {
		aK = f
		aL = K
		aM = aH
		aN = t
		aO = aI
		aP = t
		U = aJ
		goto h
	}
	fb = m.G5
	if f != fb {
		goto aR
	}
	aK = f
	aL = K
	aM = aH
	aN = t
	aO = aI
	aP = t
	U = aJ
	goto h
M:
	switch l2 + -1 {
	case 0:
		bl = ay
		bm = 0
		goto X
	case 1:
		bW = ay
		goto Y
	case 2:
		goto aS
	default:
		goto aw
	}
m:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aB == 0 {
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bT {
		goto e
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = bU
	if bU != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	goto e
N:
	bi = 0
	eT = m.G1
	eU = Fn3571(m, l3, l1+l2<<2, b+80, bi, b+64, l2, be, eT+54052, bi)
	a = m.M
	if eU < bi {
		goto m
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bO != 0 {
		bj = bO
		goto aT
	}
	eV = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[280])))
	bP = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bP {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bP + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	bj = az
aT:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bQ != 0 {
		bk = bQ
		goto aV
	}
	eW = m.G18
	bR = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < bR {
		goto aW
	}
	eX = m.G18
	*(*int32)(unsafe.Add(a, uint32(eX))) = bR + 1
aW:
	bS = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bS
	bk = bS
aV:
	if l2 != 0 {
		f = bk
		K = bj
		goto z
	}
	eY = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if eY != 0 {
		f = bk
		K = bj
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aA + 54052
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aA + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aA + 124857
	eZ = m.G15
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_Format(m, e0, aA+124398, b+32)
	a = m.M
	goto m
O:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)))
	bN = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < bN {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = bN + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bh
	goto N
P:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < bM {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = bM + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg
	goto O
av:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < bL {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = bL + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bf
	goto P
X:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	bY = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < bY {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = bY + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bn
	if bm != 0 {
		bo = bm
		goto a1
	}
	e2 = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[280])))
	bZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bZ {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bZ + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	bo = aE
a1:
	if bl != 0 {
		f = bl
		K = bo
		goto z
	}
	e3 = m.G18
	b0 = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < b0 {
		goto a3
	}
	e4 = m.G18
	*(*int32)(unsafe.Add(a, uint32(e4))) = b0 + 1
a3:
	b1 = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b1
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	b2 = b + 84
	aK = b1
	aL = bo
	aM = e5
	aN = b2
	aO = b + 80 | 4
	aP = b2
	U = 1
	goto h
Y:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bX {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bX + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aD
	bl = bW
	bm = aD
	goto X
aS:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bV {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bV + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	bW = aC
	goto Y
ax:
	b3 = J + 7192
	goto ay
az:
	b4 = 1
	goto aA
aB:
	b5 = J + 124857
	goto aC
a6:
	de = m.Env.PyErr_Occurred(m)
	a = m.M
	if de == 0 {
		goto Z
	}
	fK = m.G22
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_GivenExceptionMatches(m, de, fL)
	a = m.M
	if fM != 0 {
		goto a7
	}
	C = 1199
	goto b
i:
	c7 = *(*int32)(unsafe.Add(a, uint32(u)+92))
	aZ = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = aQ
	if aZ == 0 {
		goto A
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < c8 {
		goto A
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = c9
	if c9 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
A:
	if c == 0 {
		goto B
	}
	da = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < da {
		goto B
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = db
	if db != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	a0 = 1193
	if d == 0 {
		C = a0
		goto b
	}
	dc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dc {
		C = a0
		goto b
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dd
	if dd != 0 {
		C = a0
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	C = a0
	goto b
d:
	c5 = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[277])))
	bA = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[278])))
	fJ = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, fI, bA, fJ)
	a = m.M
	if Z == 0 {
		goto a6
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c6 {
		k = Z
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = c6 + 1
	k = Z
	goto r
aJ:
	cn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cn {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cn + 1
a8:
	bs = *(*int32)(unsafe.Add(a, uint32(z)+4))
	co = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < co {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = co + 1
a9:
	fe = m.Env.PyException_GetTraceback(m, z)
	a = m.M
	aQ = z
	c = bs
	d = fe
	goto aK
c:
	Y = *(*int32)(unsafe.Add(a, uint32(u)+88))
	fx = m.G42
	if Y == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	w = *(*int32)(unsafe.Add(a, uint32(fx)))
	if B != w {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = 0
	aX = Y
bb:
	cW = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cW {
		goto C
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = cX
	if cX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
C:
	cY = *(*int32)(unsafe.Add(a, uint32(u)+92))
	aY = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = aQ
	if aY == 0 {
		goto D
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cZ {
		goto D
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = c0
	if c0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
D:
	if c == 0 {
		goto E
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c1 {
		goto E
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c2
	if c2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	if d == 0 {
		goto d
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c3 {
		goto d
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c4
	if c4 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto d
aL:
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto bc
	}
	fh = m.G22
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = m.Env.PyErr_GivenExceptionMatches(m, cr, fi)
	a = m.M
	if fj == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bc:
	cs = Fn3464(m, bt)
	a = m.M
	if cs == 0 {
		goto c
	}
	g = cs
	goto T
aM:
	fn = m.Env.PyObject_GetAttr(m, g, ct)
	a = m.M
	j = fn
	goto aN
aO:
	if 1073741823 < aR {
		goto c
	}
	cP = aR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cP
	if cP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto c
aP:
	W = *(*int32)(unsafe.Add(a, uint32(j)+8))
	X = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cw {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cw + 1
bd:
	cx = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cx {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cx + 1
be:
	bu = 3
	bv = b + 80
	cy = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cy {
		v = X
		A = W
		aS = bv
		aT = bu
		goto v
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cz
	if cz != 0 {
		v = X
		A = W
		aS = bv
		aT = bu
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	v = X
	A = W
	aS = bv
	aT = bu
	goto v
ba:
	fy = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(fy)+84))
	if cQ&67108864 == 0 {
		goto bf
	}
	fz = Fn3462(m, B, w)
	a = m.M
	bz = fz
aa:
	if bz == 0 {
		goto i
	}
	fH = *(*int32)(unsafe.Add(a, uint32(u)+88))
	aW = fH
ab:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = cV
	if aW == cV {
		goto C
	}
	aX = aW
	goto bb
bf:
	fA = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+84))
	if -1 < fB {
		goto j
	}
	if -1 < cQ {
		goto j
	}
	fC = *(*int32)(unsafe.Add(a, uint32(B)+84))
	if fC&1073741824 == 0 {
		goto j
	}
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(w)+87)))
	if fD&64 == 0 {
		goto j
	}
	bw = *(*int32)(unsafe.Add(a, uint32(B)+172))
	if bw == 0 {
		goto bg
	}
	cR = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	if cR < 1 {
		goto i
	}
	cS = cR
	bx = bw + 16
bh:
	fE = *(*int32)(unsafe.Add(a, uint32(bx)))
	if fE == w {
		aW = Y
		goto ab
	}
	cT = cS + -1
	if cT == 0 {
		goto i
	}
	cS = cT
	bx = bx + 4
	goto bh
j:
	fG = m.Env.PyErr_GivenExceptionMatches(m, B, w)
	a = m.M
	bz = fG
	goto aa
bg:
	by = B
bi:
	if by == 0 {
		goto bj
	}
	cU = *(*int32)(unsafe.Add(a, uint32(by)+128))
	if cU != w {
		by = cU
		goto bi
	}
	aW = Y
	goto ab
bj:
	fF = m.G24
	bz = base.B2i32(w == fF)
	goto aa
Z:
	df = Fn3464(m, bA)
	a = m.M
	if df != 0 {
		k = df
		goto r
	}
	C = 1199
	goto b
a7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
aD:
	fQ = m.Env.PyObject_GetAttr(m, k, dh)
	a = m.M
	l = fQ
	goto aE
ac:
	eE = 0
	ar = eE
	as = l
	at = eE
	au = 1199
	goto R
ad:
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
	N = ez
	O = eB
	P = eC
	Q = eD
	goto g
F:
	ex = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ex {
		N = am
		O = ao
		P = ap
		Q = aq
		goto g
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ey
	if ey != 0 {
		N = am
		O = ao
		P = ap
		Q = aq
		goto g
	}
	ez = am
	eA = an
	eB = ao
	eC = ap
	eD = aq
	goto ad
k:
	ew = m.G1
	Fn3445(m, ew+54039, a8, ew+4445)
	a = m.M
	R = a7
	S = 0
	T = a9
	goto u
ae:
	a7 = 0
	a8 = 1201
	a9 = h
	goto k
G:
	a7 = 0
	a8 = 1202
	a9 = i
	goto k
H:
	a7 = L
	a8 = 1203
	a9 = i
	goto k
aG:
	eu = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eu
	ev = 0
	if eu != 0 {
		N = ev
		O = ad
		P = ae
		Q = af
		goto g
	}
	ez = ev
	eA = ac
	eB = ad
	eC = ae
	eD = af
	goto ad
l:
	dR = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[277])))
	bD = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[278])))
	ga = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, f9, bD, ga)
	a = m.M
	if ag == 0 {
		goto bk
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dS {
		p = ag
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dS + 1
	p = ag
af:
	ge = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[281])))
	gf = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(gf)+72))
	if dW == 0 {
		goto bl
	}
	gg = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, p, dV)
	a = m.M
	q = gg
bm:
	if q != 0 {
		goto bn
	}
	ar = 0
	as = p
	at = i
	au = 1202
	goto R
bo:
	dK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dK {
		goto ag
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dL
	if dL != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ag:
	a1 = Fn3734(m, h, E, 1)
	a = m.M
	if a1 != 0 {
		goto bp
	}
	dM = 0
	am = dM
	an = E
	ao = dM
	ap = h
	aq = 1201
	goto F
aF:
	dl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dl {
		goto ah
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dm
	if dm != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ah:
	dn = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[277])))
	bB = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[278])))
	fS = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, fR, bB, fS)
	a = m.M
	if aa == 0 {
		goto bq
	}
	do = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < do {
		n = aa
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = do + 1
	n = aa
ai:
	fW = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[282])))
	fX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(fX)+72))
	if ds == 0 {
		goto br
	}
	fY = m.T0[ds].(func(*base.Module, int32, int32) int32)(m, n, dr)
	a = m.M
	D = fY
bs:
	if D != 0 {
		goto bt
	}
	ac = n
	ad = l
	ae = 0
	af = dj
	goto Q
bq:
	dp = m.Env.PyErr_Occurred(m)
	a = m.M
	if dp == 0 {
		goto bu
	}
	fT = m.G22
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = m.Env.PyErr_GivenExceptionMatches(m, dp, fU)
	a = m.M
	if fV == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bu:
	dq = Fn3464(m, bB)
	a = m.M
	if dq == 0 {
		goto ac
	}
	n = dq
	goto ai
br:
	fZ = m.Env.PyObject_GetAttr(m, n, dr)
	a = m.M
	D = fZ
	goto bs
bt:
	dt = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dt {
		goto aj
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = du
	if du != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aj:
	dv = 0
	h = Fn3734(m, l, D, dv)
	a = m.M
	if h == 0 {
		am = dv
		an = D
		ao = l
		ap = 0
		aq = 1199
		goto F
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dw {
		goto ak
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dx
	if dx != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ak:
	dy = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dy {
		goto al
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dz
	if dz != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
al:
	if cl != 0 {
		dC = ck
		goto am
	}
	dA = 0
	dB = m.Env.PyObject_IsTrue(m, cf)
	a = m.M
	if dA <= dB {
		dC = dB
		goto am
	}
	a7 = dA
	a8 = 1200
	a9 = h
	goto k
am:
	if dC != 0 {
		i = h
		goto l
	}
	dD = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[277])))
	bC = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[278])))
	f1 = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, f0, bC, f1)
	a = m.M
	if ab == 0 {
		goto bv
	}
	dE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dE {
		o = ab
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dE + 1
	o = ab
an:
	f5 = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[283])))
	f6 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(f6)+72))
	if dI == 0 {
		goto bw
	}
	f7 = m.T0[dI].(func(*base.Module, int32, int32) int32)(m, o, dH)
	a = m.M
	E = f7
bx:
	if E != 0 {
		goto bo
	}
	ac = o
	ad = 0
	ae = h
	af = 1201
	goto Q
bv:
	dF = m.Env.PyErr_Occurred(m)
	a = m.M
	if dF == 0 {
		goto by
	}
	f2 = m.G22
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = m.Env.PyErr_GivenExceptionMatches(m, dF, f3)
	a = m.M
	if f4 == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
by:
	dG = Fn3464(m, bC)
	a = m.M
	if dG == 0 {
		goto ae
	}
	o = dG
	goto an
bw:
	f8 = m.Env.PyObject_GetAttr(m, o, dH)
	a = m.M
	E = f8
	goto bx
bp:
	dN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dN {
		goto ao
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dO
	if dO != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ao:
	dP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dP {
		i = a1
		goto l
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dQ
	if dQ != 0 {
		i = a1
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = a1
	goto l
bk:
	dT = m.Env.PyErr_Occurred(m)
	a = m.M
	if dT == 0 {
		goto bz
	}
	gb = m.G22
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = m.Env.PyErr_GivenExceptionMatches(m, dT, gc)
	a = m.M
	if gd == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bz:
	dU = Fn3464(m, bD)
	a = m.M
	if dU == 0 {
		goto G
	}
	p = dU
	goto af
bl:
	gh = m.Env.PyObject_GetAttr(m, p, dV)
	a = m.M
	q = gh
	goto bm
bn:
	dX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dX {
		goto ap
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dY
	if dY != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ap:
	gi = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gj = m.G12
	if gi == gj {
		goto bA
	}
	a2 = -2147483645
	x = 0
	F = q
	a3 = ci
I:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	d3 = 0
	L = Fn3456(m, F, a3, a2, d3)
	a = m.M
	if x == d3 {
		goto J
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < d4 {
		goto J
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d5
	if d5 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
J:
	d6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < d6 {
		goto aq
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = d7
	if d7 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aq:
	if L == 0 {
		goto G
	}
	d8 = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[277])))
	bG = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[278])))
	gl = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, gk, bG, gl)
	a = m.M
	if aj == 0 {
		goto bB
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < d9 {
		r = aj
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = d9 + 1
	r = aj
ar:
	gq = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[284])))
	gr = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(gr)+72))
	if ed == 0 {
		goto bC
	}
	gs = m.T0[ed].(func(*base.Module, int32, int32) int32)(m, r, ec)
	a = m.M
	s = gs
bD:
	if s != 0 {
		goto bE
	}
	am = L
	an = r
	ao = 0
	ap = i
	aq = 1203
	goto F
bA:
	ah = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dZ {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dZ + 1
bF:
	d0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < d0 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = d0 + 1
bG:
	bE = 4
	bF = b + 80
	d1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < d1 {
		a2 = bE
		x = ai
		F = ah
		a3 = bF
		goto I
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = d2
	if d2 != 0 {
		a2 = bE
		x = ai
		F = ah
		a3 = bF
		goto I
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	a2 = bE
	x = ai
	F = ah
	a3 = bF
	goto I
bB:
	ea = m.Env.PyErr_Occurred(m)
	a = m.M
	if ea == 0 {
		goto bH
	}
	gm = m.G22
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = m.Env.PyErr_GivenExceptionMatches(m, ea, gn)
	a = m.M
	if gp == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bH:
	eb = Fn3464(m, bG)
	a = m.M
	if eb == 0 {
		goto H
	}
	r = eb
	goto ar
bC:
	gt = m.Env.PyObject_GetAttr(m, r, ec)
	a = m.M
	s = gt
	goto bD
bE:
	ee = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ee {
		goto as
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ef
	if ef != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
as:
	gu = *(*int32)(unsafe.Add(a, uint32(s)+4))
	gv = m.G12
	if gu == gv {
		goto bI
	}
	y = 0
	G = s
	a4 = -2147483647
	a5 = cj
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	ek = 0
	a6 = Fn3456(m, G, a5, a4, ek)
	a = m.M
	if y == ek {
		goto L
	}
	el = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < el {
		goto L
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = em
	if em != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
L:
	en = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < en {
		goto at
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eo
	if eo != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
at:
	if a6 == 0 {
		goto H
	}
	ep = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ep {
		goto au
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eq
	if eq != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
au:
	er = m.G5
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	if es <= 1073741823 {
		goto bJ
	}
	R = L
	S = er
	T = i
	goto u
bI:
	ak = *(*int32)(unsafe.Add(a, uint32(s)+8))
	al = *(*int32)(unsafe.Add(a, uint32(s)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eg {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = eg + 1
bK:
	eh = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eh {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = eh + 1
bL:
	bH = 2
	bI = b + 80
	ei = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ei {
		y = al
		G = ak
		a4 = bH
		a5 = bI
		goto K
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ej
	if ej != 0 {
		y = al
		G = ak
		a4 = bH
		a5 = bI
		goto K
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	y = al
	G = ak
	a4 = bH
	a5 = bI
	goto K
bJ:
	et = m.G5
	*(*int32)(unsafe.Add(a, uint32(et))) = es + 1
	R = L
	S = et
	T = i
	goto u
}
func Fn3909(m *base.Module) int32 {
	a := m.M
	var bb, b, ae, c, N, bc, bd, be, bf, bg, af, d, bh, bi, bj, bk int32
	var bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, ag, j, bw, bx, by int32
	var bz, bA, bB, bC, ah, v, bD, bE, bF, bG, bH, bI, ai, w, bJ, bK int32
	var bL, bM, bN, bO, aj, x, bP, bQ, bR, bS, bT, bU, ak, y, bV, bW int32
	var bX, bY, bZ, b0, al, z, b1, b2, b3, b4, b5, b6, am, A, b7, b8 int32
	var b9, ca, cb, cc, an, O, cd, ce, cf, cg, ch, ao, P, ci, cj, ck int32
	var cl, cm, ap, B, cn, aq, co, cp, cq, cr, ar, C, cs, ct, cu, cv int32
	var cw, cx, as, Q, cy, cz, cA, cB, cC, at, D, cD, cE, cF, cG, cH int32
	var cI, au, R, cJ, cK, cL, cM, cN, av, S, cO, cP, cQ, cR, cS, aw int32
	var T, cT, cU, cV, cW, cX, ax, U, cY, cZ, c0, c1, c2, ay, k, c3 int32
	var c4, c5, c6, az, c7, c8, c9, aA, V, da, db, dc, dd, de, aB, l int32
	var df, dg, dh, di, dj, dk, dl, dm, aC, r, dn, do, dp, dq, dr, ds int32
	var dt, aD, s, du, dv, dw, dx, dy, dz, dA, aE, E, dB, dC, aF, dD int32
	var dE, dF, aG, F, dG, dH, dI, dJ, dK, dL, aH, G, dM, dN, dO, dP int32
	var dQ, dR, aI, H, dS, dT, dU, dV, dW, dX, aJ, I, dY, dZ, aK, d0 int32
	var d1, d2, aL, n, d3, d4, d5, d6, aM, d7, d8, d9, aN, o, ea, eb int32
	var ec, ed, ee, ef, eg, aO, J, eh, ei, ej, ek, el, em, aP, h, en int32
	var eo, ep, eq, er, es, et, eu, ev, aQ, W, ew, ex, ey, ez, eA, aR int32
	var X, eB, eC, eD, eE, eF, aS, K, eG, eH, eI, eJ, eK, eL, aT, i int32
	var eM, eN, eO, eP, eQ, eR, eS, eT, eU, aU, Y, eV, eW, eX, eY, eZ int32
	var aV, f, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, aW, Z int32
	var fc, fd, fe, ff, fg, aX, t, fh, fi, fj, fk, fl, fm, fn, aY, p int32
	var fo, fp, fq, fr, fs, ft, fu, fv, aZ, u, fw, fx, fy, fz, fA, fB int32
	var fC, a0, aa, fD, fE, fF, fG, fH, a1, L, fI, fJ, fK, fL, fM, fN int32
	var a2, q, fO, fP, fQ, fR, fS, fT, fU, fV, a3, g, fW, fX, fY, fZ int32
	var f0, f1, f2, f3, f4, f5, a4, e, f6, f7, f8, f9, ga, gb, gc, gd int32
	var ge, gf, gg, gh, gi, gj, a5, a6, a7, ac, a8, ad, a9, ba, ab int32
	var gk, gl int64
	bb = m.G0
	b = bb - 240
	m.G0 = b
	ae = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		ab = ae
		goto b
	}
	N = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[287])))
	bf = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[288])))
	bg = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[289])))
	af = Fn3923(m, b+188, b+192, be, bf, bg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[290]))) = af
	if af == 0 {
		goto a
	}
	d = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[287])))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[302])))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[303])))
	ag = Fn3923(m, b+184, b+192, bt, bu, bv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[304]))) = ag
	if ag == 0 {
		goto a
	}
	j = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = by
	gk = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[307])))
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = gk
	bz = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[287])))
	bB = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[309])))
	bC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[310])))
	ah = Fn3923(m, b+180, b+192, bA, bB, bC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[311]))) = ah
	if ah == 0 {
		goto a
	}
	v = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[287])))
	bH = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[305])))
	bI = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[313])))
	ai = Fn3923(m, b+176, b+192, bG, bH, bI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[314]))) = ai
	if ai == 0 {
		goto a
	}
	w = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[287])))
	bN = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[316])))
	bO = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[317])))
	aj = Fn3923(m, b+172, b+192, bM, bN, bO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[318]))) = aj
	if aj == 0 {
		goto a
	}
	x = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[287])))
	bT = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[320])))
	bU = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[317])))
	ak = Fn3923(m, b+168, b+192, bS, bT, bU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[321]))) = ak
	if ak == 0 {
		goto a
	}
	y = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[287])))
	bZ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[323])))
	b0 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[324])))
	al = Fn3923(m, b+164, b+192, bY, bZ, b0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[325]))) = al
	if al == 0 {
		goto a
	}
	z = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[287])))
	b5 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[327])))
	b6 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[324])))
	am = Fn3923(m, b+160, b+192, b4, b5, b6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[328]))) = am
	if am == 0 {
		goto a
	}
	A = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[287])))
	cb = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[330])))
	cc = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[331])))
	an = Fn3923(m, b+156, b+192, ca, cb, cc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[332]))) = an
	if an == 0 {
		goto a
	}
	O = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[287])))
	cg = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[334])))
	ch = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[335])))
	ao = Fn3923(m, b+152, b+192, cf, cg, ch, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[336]))) = ao
	if ao == 0 {
		goto a
	}
	P = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[287])))
	cl = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[338])))
	cm = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[339])))
	ap = Fn3923(m, b+148, b+192, ck, cl, cm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[340]))) = ap
	if ap == 0 {
		goto a
	}
	B = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cn
	aq = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aq
	co = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[287])))
	cq = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[342])))
	cr = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[343])))
	ar = Fn3923(m, b+144, b+192, cp, cq, cr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[344]))) = ar
	if ar == 0 {
		goto a
	}
	C = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[287])))
	cw = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[347])))
	cx = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[348])))
	as = Fn3923(m, b+140, b+192, cv, cw, cx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[349]))) = as
	if as == 0 {
		goto a
	}
	Q = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[287])))
	cB = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[351])))
	cC = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[352])))
	at = Fn3923(m, b+136, b+192, cA, cB, cC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[353]))) = at
	if at == 0 {
		goto a
	}
	D = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[287])))
	cH = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[356])))
	cI = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[352])))
	au = Fn3923(m, b+132, b+192, cG, cH, cI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[357]))) = au
	if au == 0 {
		goto a
	}
	R = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[287])))
	cM = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[359])))
	cN = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[360])))
	av = Fn3923(m, b+128, b+192, cL, cM, cN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[361]))) = av
	if av == 0 {
		goto a
	}
	S = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[287])))
	cR = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[363])))
	cS = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[364])))
	aw = Fn3923(m, b+124, b+192, cQ, cR, cS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[365]))) = aw
	if aw == 0 {
		goto a
	}
	T = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[287])))
	cW = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[307])))
	cX = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[367])))
	ax = Fn3923(m, b+120, b+192, cV, cW, cX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[368]))) = ax
	if ax == 0 {
		goto a
	}
	U = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[287])))
	c1 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[370])))
	c2 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[371])))
	ay = Fn3923(m, b+116, b+192, c0, c1, c2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[372]))) = ay
	if ay == 0 {
		goto a
	}
	k = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c6
	az = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = az
	c7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[287])))
	c9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[376])))
	aA = Fn3923(m, b+112, b+192, c8, az, c9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[377]))) = aA
	if aA == 0 {
		goto a
	}
	V = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = da
	db = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[287])))
	dd = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[373])))
	de = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[379])))
	aB = Fn3923(m, b+108, b+192, dc, dd, de, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[380]))) = aB
	if aB == 0 {
		goto a
	}
	l = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[287])))
	dl = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[382])))
	dm = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[383])))
	aC = Fn3923(m, b+104, b+192, dk, dl, dm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[384]))) = aC
	if aC == 0 {
		goto a
	}
	r = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[287])))
	ds = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[386])))
	dt = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[387])))
	aD = Fn3923(m, b+100, b+192, dr, ds, dt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[388]))) = aD
	if aD == 0 {
		goto a
	}
	s = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[287])))
	dz = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[390])))
	dA = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[391])))
	aE = Fn3923(m, b+96, b+192, dy, dz, dA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[392]))) = aE
	if aE == 0 {
		goto a
	}
	E = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dC
	aF = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aF
	dD = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[287])))
	dF = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[395])))
	aG = Fn3923(m, b+92, b+192, dE, aF, dF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[396]))) = aG
	if aG == 0 {
		goto a
	}
	F = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[287])))
	dK = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[398])))
	dL = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[399])))
	aH = Fn3923(m, b+88, b+192, dJ, dK, dL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[400]))) = aH
	if aH == 0 {
		goto a
	}
	G = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[287])))
	dQ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[403])))
	dR = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[404])))
	aI = Fn3923(m, b+84, b+192, dP, dQ, dR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[405]))) = aI
	if aI == 0 {
		goto a
	}
	H = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[287])))
	dW = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[407])))
	dX = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[408])))
	aJ = Fn3923(m, b+80, b+192, dV, dW, dX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[409]))) = aJ
	if aJ == 0 {
		goto a
	}
	I = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dZ
	aK = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aK
	d0 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[287])))
	d2 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[411])))
	aL = Fn3923(m, b+76, b+192, d1, aK, d2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[412]))) = aL
	if aL == 0 {
		goto a
	}
	n = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d6
	aM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aM
	d7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[287])))
	d9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[415])))
	aN = Fn3923(m, b+72, b+192, d8, aM, d9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[416]))) = aN
	if aN == 0 {
		goto a
	}
	o = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[417])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ec
	gl = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[393])))
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = gl
	ed = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[287])))
	ef = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[420])))
	eg = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[421])))
	aO = Fn3923(m, b+68, b+192, ee, ef, eg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[422]))) = aO
	if aO == 0 {
		goto a
	}
	J = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[417])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[423])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[287])))
	el = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[424])))
	em = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[425])))
	aP = Fn3923(m, b+64, b+192, ek, el, em, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[426]))) = aP
	if aP == 0 {
		goto a
	}
	h = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[427])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[429])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[430])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = er
	es = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = es
	et = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[287])))
	eu = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[432])))
	ev = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[433])))
	aQ = Fn3923(m, b+60, b+192, et, eu, ev, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[434]))) = aQ
	if aQ == 0 {
		goto a
	}
	W = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[287])))
	ez = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[436])))
	eA = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[437])))
	aR = Fn3923(m, b+56, b+192, ey, ez, eA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[438]))) = aR
	if aR == 0 {
		goto a
	}
	X = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[439])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[287])))
	eE = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[440])))
	eF = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[352])))
	aS = Fn3923(m, b+52, b+192, eD, eE, eF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[441]))) = aS
	if aS == 0 {
		goto a
	}
	K = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[442])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[287])))
	eK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[444])))
	eL = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[445])))
	aT = Fn3923(m, b+48, b+192, eJ, eK, eL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[446]))) = aT
	if aT == 0 {
		goto a
	}
	i = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[447])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[449])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[442])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[287])))
	eT = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[451])))
	eU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[452])))
	aU = Fn3923(m, b+44, b+192, eS, eT, eU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[453]))) = aU
	if aU == 0 {
		goto a
	}
	Y = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[454])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[287])))
	eY = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[455])))
	eZ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[437])))
	aV = Fn3923(m, b+40, b+192, eX, eY, eZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[456]))) = aV
	if aV == 0 {
		goto a
	}
	f = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[427])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[457])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[429])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[458])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[287])))
	e9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[459])))
	fa = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[460])))
	fb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[461])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fb
	aW = Fn3923(m, b+36, b+192, e8, e9, fa, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[462]))) = aW
	if aW == 0 {
		goto a
	}
	Z = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[463])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[287])))
	ff = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[464])))
	fg = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[465])))
	aX = Fn3923(m, b+32, b+192, fe, ff, fg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[466]))) = aX
	if aX == 0 {
		goto a
	}
	t = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[467])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[468])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[469])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[287])))
	fm = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[470])))
	fn = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[471])))
	aY = Fn3923(m, b+28, b+192, fl, fm, fn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[472]))) = aY
	if aY == 0 {
		goto a
	}
	p = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[473])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[468])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[474])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[287])))
	fu = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[475])))
	fv = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[476])))
	aZ = Fn3923(m, b+24, b+192, ft, fu, fv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[477]))) = aZ
	if aZ == 0 {
		goto a
	}
	u = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[467])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[478])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[479])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[287])))
	fB = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[480])))
	fC = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[481])))
	a0 = Fn3923(m, b+20, b+192, fA, fB, fC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[482]))) = a0
	if a0 == 0 {
		goto a
	}
	aa = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[483])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[287])))
	fG = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[484])))
	fH = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[465])))
	a1 = Fn3923(m, b+16, b+192, fF, fG, fH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[485]))) = a1
	if a1 == 0 {
		goto a
	}
	L = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[486])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[487])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[287])))
	fM = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[488])))
	fN = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[352])))
	a2 = Fn3923(m, b+12, b+192, fL, fM, fN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[489]))) = a2
	if a2 == 0 {
		goto a
	}
	q = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[490])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[491])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[442])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[492])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[287])))
	fU = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[493])))
	fV = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[494])))
	a3 = Fn3923(m, b+8, b+192, fT, fU, fV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[495]))) = a3
	if a3 == 0 {
		goto a
	}
	g = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[490])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[447])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[449])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[442])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[496])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[287])))
	f4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[497])))
	f5 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[498])))
	a4 = Fn3923(m, b+4, b+192, f3, f4, f5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[499]))) = a4
	if a4 == 0 {
		goto a
	}
	e = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[500])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[501])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[502])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[503])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[504])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[505])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[506])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[507])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[287])))
	gi = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[508])))
	gj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[509])))
	a5 = Fn3923(m, b, b+192, gh, gi, gj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[510]))) = a5
	if a5 == 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		ab = 0
		goto b
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	ac = 0
	if a7 == ac {
		ba = ac
		goto c
	}
	ab = ac
b:
	m.G0 = b + 240
	return ab
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ab = ba
	goto b
a:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		ab = ae
		goto b
	}
	ad = -1
	a9 = a8 + ad
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 != 0 {
		ab = ad
		goto b
	}
	ba = ad
	goto c
}
func Fn4209(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eo, b, bj, ep, aR, aS, bk, aT, bl, eq, er, bm, es, bn, et, bo int32
	var aU, eu, av, ev, ew, ex, aw, bp, bq, ax, br, aV, aW, bs, ey, bt int32
	var ez, bu, u, eA, bv, h, eB, bw, eC, J, eD, bx, by, bz, eE, eF int32
	var eG, ay, bA, bB, bC, eH, o, eI, eJ, eK, eL, bD, bE, bF, bG, bH int32
	var aX, eM, bI, eN, bJ, eO, eP, c, bK, aY, eQ, eR, f, bL, bM, eS int32
	var bN, eT, bO, eU, eV, e, az, aZ, bP, bQ, bR, bS, bT, aa, eW, bU int32
	var eX, eY, eZ, e0, bV, bW, e1, ab, a0, bX, a1, bY, bZ, b0, b1, ac int32
	var b2, a2, a3, a4, e2, e3, a5, b3, e4, e5, e6, e7, e8, b4, e9, fa int32
	var b5, fb, fc, fd, fe, ff, b6, fg, fh, fi, fj, r, fk, fl, fm, fn int32
	var fo, aA, b7, b8, K, b9, fp, fq, ad, ca, aB, n, cb, cc, cd, ce int32
	var fr, fs, ft, fu, cf, cg, ch, ci, cj, ck, fv, fw, g, cl, cm, cn int32
	var fx, co, fy, cp, fz, fA, d, cq, cr, z, fB, cs, fC, ct, fD, fE int32
	var A, cu, cv, cw, cx, cy, cz, cA, fF, a6, fG, ae, cB, cC, fH, fI int32
	var fJ, cD, p, cE, fK, a7, fL, af, cF, cG, fM, fN, fO, cH, q, cI int32
	var aC, cJ, ag, fP, fQ, a8, a9, cK, cL, cM, cN, cO, ah, L, cP, fR int32
	var fS, N, cQ, cR, cS, cT, cU, cV, cW, cX, ai, cY, cZ, c0, c1, fT int32
	var fU, aj, ak, c2, c3, ba, bb, c4, c5, B, v, aD, aE, aF, c6, c7 int32
	var c8, c9, da, db, dc, dd, de, fV, fW, al, am, df, dg, bc, bd, dh int32
	var di, C, w, aG, aH, aI, dj, dk, dl, dm, dn, do, dp, fX, be, fY int32
	var an, dq, dr, fZ, f0, f1, ds, s, f2, dt, f3, du, f4, f5, t, bf int32
	var dv, dw, f6, f7, bg, bh, dx, dy, dz, dA, dB, ao, O, dC, dD, D int32
	var dE, dF, dG, dH, f8, dI, f9, dJ, ga, gb, dK, dL, dM, dN, P, Q int32
	var R, dO, dP, dQ, dR, bi, S, T, U, V, ap, aq, ar, as, aJ, dS int32
	var dT, dU, dV, dW, dX, dY, dZ, E, x, F, G, H, I, d0, d1, aK int32
	var aL, aM, aN, aO, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, i int32
	var j, k, l, ed, W, X, y, Y, Z, ee, ef, eg, eh, ei, ej, aP int32
	var ek, el, aQ, em, en, at, au int32
	var gc int64
	var gd, ge float64
	_, _, _ = ex, eD, eG
	eo = m.G0
	b = eo - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bj = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[511])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ep
	gc = *(*int64)(unsafe.Add(a, uint32(bj)+uint32(_consts[512])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gc
	if l3 == 0 {
		goto B
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aR < 0 {
		goto m
	}
	if aR == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto as
	default:
	}
at:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 63408
	eD = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto au
	}
	bx = J + 6718
av:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bx
	if l2 < 1 {
		goto aw
	}
	by = 2
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = by
	if l2 < 1 {
		goto ay
	}
	bz = J + 27538
az:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bz
	eE = m.G15
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = m.Env.PyErr_Format(m, eF, J+124398, b)
	a = m.M
g:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ay == 0 {
		goto n
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bA {
		goto n
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = bB
	if bB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
n:
	bC = m.G1
	Fn4106(m, bC+63393, 214, bC+3479)
	a = m.M
	at = b
	au = 0
h:
	m.G0 = at + 80
	return au
E:
	if o != 0 {
		goto aA
	}
	ea = 0
	eb = 215
aB:
	ec = 0
	i = ea
	j = ec
	k = ec
	l = eb
a:
	ed = m.G1
	Fn4106(m, ed+63393, l, ed+3479)
	a = m.M
	W = i
	X = j
	y = b
	Y = k
	Z = 0
F:
	if X == 0 {
		goto o
	}
	ee = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ee {
		goto o
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ef
	if ef != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
o:
	if Y == 0 {
		goto p
	}
	eg = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eg {
		goto p
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eh
	if eh != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
p:
	if W == 0 {
		goto q
	}
	ei = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ei {
		goto q
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ej
	if ej != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
q:
	aP = *(*int32)(unsafe.Add(a, uint32(y)+56))
	if aP == 0 {
		goto r
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ek {
		goto r
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = el
	if el != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
r:
	aQ = *(*int32)(unsafe.Add(a, uint32(y)+60))
	if aQ == 0 {
		at = y
		au = Z
		goto h
	}
	em = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < em {
		at = y
		au = Z
		goto h
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = en
	if en != 0 {
		at = y
		au = Z
		goto h
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	at = y
	au = Z
	goto h
aC:
	eH = m.Env.PyObject_GetAttr(m, h, bv)
	a = m.M
	o = eH
	goto E
i:
	eA = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[513])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(eB)+72))
	if bw == 0 {
		goto aC
	}
	eC = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, h, bv)
	a = m.M
	o = eC
	goto E
B:
	switch l2 + -1 {
	case 0:
		aV = 0
		goto G
	case 1:
		goto aD
	default:
		goto at
	}
m:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aw == 0 {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bp {
		goto g
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = bq
	if bq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	goto g
C:
	eq = m.G1
	er = Fn4198(m, l3, l1+l2<<2, b+64, b+56, l2, aR, eq+63408)
	a = m.M
	if er < 0 {
		goto m
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bm != 0 {
		aU = bm
		goto aE
	}
	es = m.G17
	bn = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < bn {
		goto aF
	}
	et = m.G17
	*(*int32)(unsafe.Add(a, uint32(et))) = bn + 1
aF:
	bo = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bo
	aU = bo
aE:
	if l2 != 0 {
		u = aU
		goto i
	}
	eu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if eu != 0 {
		u = aU
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = av + 63408
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = av + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av + 124857
	ev = m.G15
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_Format(m, ew, av+124398, b+32)
	a = m.M
	goto m
D:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	bl = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bl {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bl + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aT
	goto C
as:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bk {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bk + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS
	goto D
G:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bs {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bs + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aW
	if aV != 0 {
		u = aV
		goto i
	}
	ey = m.G17
	bt = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < bt {
		goto aJ
	}
	ez = m.G17
	*(*int32)(unsafe.Add(a, uint32(ez))) = bt + 1
aJ:
	bu = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bu
	u = bu
	goto i
aD:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	br = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < br {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = br + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	aV = ax
	goto G
au:
	bx = J + 7192
	goto av
aw:
	by = 1
	goto ax
ay:
	bz = J + 124857
	goto az
aA:
	eI = m.G18
	if o == eI {
		goto H
	}
	eJ = m.G17
	if o == eJ {
		goto H
	}
	eK = m.G5
	if o != eK {
		goto aL
	}
H:
	eL = m.G18
	bF = base.B2i32(o == eL)
aM:
	bG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bG {
		goto I
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bH
	if bH != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	if bF != 0 {
		goto aN
	}
	aX = 0
	P = aX
	Q = aX
	R = aX
j:
	dO = m.G5
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < dP {
		W = P
		X = Q
		y = b
		Y = R
		Z = dO
		goto F
	}
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dP + 1
	W = P
	X = Q
	y = b
	Y = R
	Z = dQ
	goto F
J:
	i = d9
	j = c
	k = 0
	l = 217
	goto a
K:
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
	i = d4
	j = d5
	k = d6
	l = d8
	goto a
L:
	d2 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d2 {
		i = aK
		j = aL
		k = aM
		l = aO
		goto a
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = d3
	if d3 != 0 {
		i = aK
		j = aL
		k = aM
		l = aO
		goto a
	}
	d4 = aK
	d5 = aL
	d6 = aM
	d7 = aN
	d8 = aO
	goto K
c:
	d0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < d0 {
		goto M
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d1
	if d1 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
M:
	if H == 0 {
		i = E
		j = F
		k = G
		l = I
		goto a
	}
	aK = E
	aL = F
	aM = G
	aN = H
	aO = I
	goto L
N:
	dS = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dS {
		goto O
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dT
	if dT != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
O:
	if ar == 0 {
		goto s
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dU {
		goto s
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dV
	if dV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
s:
	if ap == 0 {
		goto t
	}
	dW = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dW {
		goto t
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dX
	if dX != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
t:
	if aq == 0 {
		i = d
		j = c
		k = g
		l = as
		goto a
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dY {
		i = d
		j = c
		k = g
		l = as
		goto a
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dZ
	if dZ != 0 {
		i = d
		j = c
		k = g
		l = as
		goto a
	}
	d4 = d
	d5 = c
	d6 = g
	d7 = aq
	d8 = as
	goto K
d:
	ap = S
	aq = T
	ar = U
	as = V
	aJ = d
	goto N
P:
	bi = 0
	S = bi
	T = bi
	U = bi
	V = 225
	goto d
Q:
	dR = 0
	S = dR
	T = dR
	U = p
	V = 225
	goto d
aO:
	aa = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eW = m.G10
	if aa != eW {
		goto aP
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eX = m.G10
	if bU != eX {
		goto aQ
	}
	gd = *(*float64)(unsafe.Add(a, uint32(f)+8))
	ge = *(*float64)(unsafe.Add(a, uint32(e)+8))
	if base.F64_ge(gd, ge) == 0 {
		goto aR
	}
	n = 1
b:
	cb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cb {
		goto R
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cc
	if cc != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cd {
		goto S
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ce
	if ce != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
S:
	if n != 0 {
		goto T
	}
	fr = m.G18
	if u == fr {
		goto U
	}
	fs = m.G17
	if u == fs {
		goto U
	}
	ft = m.G5
	if u != ft {
		goto aS
	}
U:
	fu = m.G18
	ch = base.B2i32(u == fu)
aT:
	if ch != 0 {
		goto T
	}
	ci = 0
	P = ci
	Q = c
	R = ci
	goto j
V:
	bT = 0
	E = bT
	x = bP
	F = bQ
	G = bR
	H = bT
	I = bS
	goto c
aL:
	bD = 0
	bE = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if bD <= bE {
		bF = bE
		goto aM
	}
	bP = o
	bQ = bD
	bR = 0
	bS = 215
	goto V
aN:
	eM = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[513])))
	eN = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(eN)+72))
	if bJ == 0 {
		goto aU
	}
	eO = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, h, bI)
	a = m.M
	c = eO
aV:
	if c != 0 {
		goto aW
	}
	ea = 0
	eb = 216
	goto aB
aU:
	eP = m.Env.PyObject_GetAttr(m, h, bI)
	a = m.M
	c = eP
	goto aV
aW:
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bK {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bK + 1
aX:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[514])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	f = m.Env.PyObject_VectorcallMethod(m, eR, b+64, int32(-2147483647), aY)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bL {
		goto W
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bM
	if bM != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
W:
	if f == 0 {
		d9 = aY
		goto J
	}
	eS = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[515])))
	eT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(eT)+72))
	if bO == 0 {
		goto aY
	}
	eU = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, h, bN)
	a = m.M
	e = eU
aZ:
	az = 217
	aZ = 0
	if e != 0 {
		goto aO
	}
	bP = f
	bQ = c
	bR = aZ
	bS = az
	goto V
aY:
	eV = m.Env.PyObject_GetAttr(m, h, bN)
	a = m.M
	e = eV
	goto aZ
k:
	n = int32(uint32(aB^-1) >> 31)
	goto b
u:
	if ad != 0 {
		goto a0
	}
	n = 1
	goto b
aR:
	n = 0
	goto b
a1:
	fp = *(*int32)(unsafe.Add(a, uint32(f)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ad = fp - fq
	goto u
X:
	n = int32(uint32(b4^-1) >> 31)
	goto b
f:
	b9 = 0
	if b9 <= K {
		n = K
		goto b
	}
	E = b9
	x = f
	F = c
	G = 0
	H = e
	I = az
	goto c
e:
	r = m.Env.PyObject_RichCompare(m, f, e, int32(5))
	a = m.M
	if r != 0 {
		goto a2
	}
	E = 0
	x = f
	F = c
	G = aZ
	H = e
	I = az
	goto c
aP:
	e0 = m.G26
	if aa != e0 {
		goto a3
	}
	bV = 1
	if f == e {
		n = bV
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e1 = m.G26
	if bW != e1 {
		goto a4
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ab != a0 {
		goto a5
	}
	ac = int32(uint32(ab) >> 3)
a6:
	if ac == 0 {
		n = bV
		goto b
	}
	if ac == 1 {
		goto a1
	}
	b2 = ac<<2 + 8
	a2 = ac
	a3 = f + b2
	a4 = e + b2
a7:
	e2 = *(*int32)(unsafe.Add(a, uint32(a3)))
	e3 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = e2 - e3
	if uint32(a2) < 2 {
		ad = a5
		goto u
	}
	b3 = -4
	if a5 == 0 {
		a2 = a2 + -1
		a3 = a3 + b3
		a4 = a4 + b3
		goto a7
	}
	ad = a5
	goto u
aQ:
	eY = m.G26
	if bU != eY {
		goto e
	}
	eZ = Fn4210(m, f, e)
	a = m.M
	K = eZ
	goto f
a3:
	e6 = m.G27
	if aa != e6 {
		goto a8
	}
	if f != e {
		goto a9
	}
	n = 1
	goto b
a4:
	e4 = m.G10
	if bW != e4 {
		goto e
	}
	e5 = Fn4211(m, f, e)
	a = m.M
	K = e5
	goto f
a5:
	bX = 3
	a1 = ab & bX
	bY = a0 & bX
	if !(uint32(a1) <= uint32(bY)) {
		aB = -1
		goto k
	}
	if !(uint32(bY) <= uint32(a1)) {
		aB = 1
		goto k
	}
	bZ = 3
	b0 = int32(uint32(ab) >> (uint(bZ) % 32))
	b1 = (b0 - int32(uint32(a0)>>(uint(bZ)%32))) * (1 - a1)
	if b1 != 0 {
		aB = b1
		goto k
	}
	ac = b0
	goto a6
a8:
	fa = m.G31
	if aa != fa {
		goto ba
	}
	if f != e {
		goto bb
	}
	n = 1
	goto b
a9:
	e7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e8 = m.G27
	if e7 != e8 {
		goto e
	}
	b4 = m.Env.PyUnicode_Compare(m, f, e)
	a = m.M
	if b4 != -1 {
		goto X
	}
	e9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e9 == 0 {
		goto X
	}
	E = 0
	x = f
	F = c
	G = aZ
	H = e
	I = az
	goto c
ba:
	ff = m.G32
	if aa != ff {
		goto e
	}
	if f != e {
		goto bc
	}
	n = 1
	goto b
bb:
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fb = m.G31
	if b5 == fb {
		fc = Fn4212(m, f, e)
		a = m.M
		n = fc
		goto b
	}
	fd = m.G32
	if b5 != fd {
		goto e
	}
	fe = Fn4213(m, f, e)
	a = m.M
	n = fe
	goto b
bc:
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fg = m.G32
	if b6 == fg {
		fh = Fn4214(m, f, e)
		a = m.M
		n = fh
		goto b
	}
	fi = m.G31
	if b6 != fi {
		goto e
	}
	fj = Fn4215(m, f, e)
	a = m.M
	n = fj
	goto b
a2:
	fk = m.G18
	if r == fk {
		goto Y
	}
	fl = m.G17
	if r == fl {
		goto Y
	}
	fm = m.G5
	if r != fm {
		goto bd
	}
Y:
	fn = m.G18
	aA = base.B2i32(r == fn)
be:
	b7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b7 {
		K = aA
		goto f
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b8
	if b8 != 0 {
		K = aA
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	K = aA
	goto f
bd:
	fo = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	aA = fo
	goto be
a0:
	if ab&2 != 0 {
		goto bf
	}
	ca = ad
bg:
	aB = ca
	goto k
bf:
	ca = 0 - ad
	goto bg
T:
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cj {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cj + 1
bh:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ck
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[516])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	g = m.Env.PyObject_VectorcallMethod(m, fw, b+64, int32(-2147483647), ck)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cl {
		goto Z
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cm
	if cm != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	if g != 0 {
		goto bi
	}
	cn = 0
	i = cn
	j = c
	k = cn
	l = 218
	goto a
aS:
	cf = 0
	cg = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if cg < cf {
		d9 = cf
		goto J
	}
	ch = cg
	goto aT
bi:
	fx = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[517])))
	fy = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(fy)+72))
	if cp == 0 {
		goto bj
	}
	fz = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, h, co)
	a = m.M
	d = fz
bk:
	if d != 0 {
		goto bl
	}
	i = 0
	j = c
	k = g
	l = 219
	goto a
bj:
	fA = m.Env.PyObject_GetAttr(m, h, co)
	a = m.M
	d = fA
	goto bk
bl:
	cq = 220
	cr = m.Env.PyObject_Size(m, g)
	a = m.M
	if cr == -1 {
		i = d
		j = c
		k = g
		l = cq
		goto a
	}
	z = m.Env.PyLong_FromSsize_t(m, cr)
	a = m.M
	if z == 0 {
		i = d
		j = c
		k = g
		l = cq
		goto a
	}
	fB = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[518])))
	fC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(fC)+72))
	if ct == 0 {
		goto bm
	}
	fD = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, h, cs)
	a = m.M
	A = fD
bn:
	if A != 0 {
		goto bo
	}
	aK = d
	aL = c
	aM = g
	aN = z
	aO = 220
	goto L
bm:
	fE = m.Env.PyObject_GetAttr(m, h, cs)
	a = m.M
	A = fE
	goto bn
bo:
	cu = Fn4216(m, z, A)
	a = m.M
	if !(0 <= cu) {
		E = d
		x = A
		F = c
		G = g
		H = z
		I = 220
		goto c
	}
	cv = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cv {
		goto aa
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cw
	if cw != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aa:
	cx = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cx {
		goto ab
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cy
	if cy != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ab:
	if cu == 0 {
		goto l
	}
	cz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cz {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cz + 1
bp:
	cA = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[519])))
	a6 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[520])))
	fG = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, fF, a6, fG)
	a = m.M
	if ae == 0 {
		goto bq
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cB {
		p = ae
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cB + 1
	p = ae
ac:
	cE = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[519])))
	a7 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[521])))
	fL = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, fK, a7, fL)
	a = m.M
	if af == 0 {
		goto br
	}
	cF = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cF {
		q = af
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cF + 1
	q = af
ad:
	cI = 0
	aC = 225
	cJ = m.Env.PyObject_Size(m, g)
	a = m.M
	if cJ == -1 {
		S = cI
		T = q
		U = p
		V = aC
		goto d
	}
	ag = m.Env.PyLong_FromSsize_t(m, cJ)
	a = m.M
	if ag == 0 {
		S = cI
		T = q
		U = p
		V = aC
		goto d
	}
	fP = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fQ = m.G12
	if fP == fQ {
		goto bs
	}
	cO = b + 68
	ah = q
	L = 0
	cP = -2147483646
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	fR = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[522])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fS
	N = Fn4115(m, ah, cO, cP)
	a = m.M
	if L == 0 {
		goto v
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cQ {
		goto v
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cR
	if cR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
v:
	cS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cS {
		goto ae
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cT
	if cT != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ae:
	cU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cU {
		goto af
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cV
	if cV != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
af:
	cW = 0
	if N != 0 {
		goto bu
	}
	S = 0
	T = cW
	U = p
	V = aC
	goto d
l:
	de = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < de {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = de + 1
bv:
	fV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fW = m.G12
	if fV == fW {
		goto bw
	}
	C = d
	w = 0
	aG = b + 68
	aH = -2147483647
w:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	aI = Fn4115(m, C, aG, aH)
	a = m.M
	if w == 0 {
		goto x
	}
	dj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dj {
		goto x
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dk
	if dk != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	dl = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dl {
		goto ag
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dm
	if dm != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ag:
	if aI != 0 {
		goto bx
	}
	i = d
	j = c
	k = g
	l = 230
	goto a
bq:
	cC = m.Env.PyErr_Occurred(m)
	a = m.M
	if cC == 0 {
		goto by
	}
	fH = m.G22
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = m.Env.PyErr_GivenExceptionMatches(m, cC, fI)
	a = m.M
	if fJ == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
by:
	cD = Fn4119(m, a6)
	a = m.M
	if cD == 0 {
		goto P
	}
	p = cD
	goto ac
br:
	cG = m.Env.PyErr_Occurred(m)
	a = m.M
	if cG == 0 {
		goto bz
	}
	fM = m.G22
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = m.Env.PyErr_GivenExceptionMatches(m, cG, fN)
	a = m.M
	if fO == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bz:
	cH = Fn4119(m, a7)
	a = m.M
	if cH == 0 {
		goto Q
	}
	q = cH
	goto ad
bs:
	a8 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cK {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cK + 1
bA:
	cL = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cL {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cL + 1
bB:
	cM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cM {
		goto ah
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cN
	if cN != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ah:
	cO = b + 64
	ah = a8
	L = a9
	cP = 3
	goto bt
bu:
	cX = 0
	ai = Fn4217(m, p, N, cX)
	a = m.M
	if ai == cX {
		S = N
		T = cW
		U = p
		V = aC
		goto d
	}
	cY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cY {
		goto ai
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cZ
	if cZ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ai:
	c0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c0 {
		goto aj
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c1
	if c1 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aj:
	fT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fU = m.G12
	if fT == fU {
		goto bC
	}
	B = d
	v = 0
	aD = b + 68
	aE = -2147483647
y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	aF = Fn4115(m, B, aD, aE)
	a = m.M
	if v == 0 {
		goto z
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c6 {
		goto z
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c7
	if c7 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	c8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c8 {
		goto ak
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c9
	if c9 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ak:
	da = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < da {
		goto al
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = db
	if db != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
al:
	if aF != 0 {
		goto bD
	}
	i = d
	j = c
	k = g
	l = 225
	goto a
bC:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c2 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = c2 + 1
bE:
	c3 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c3 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = c3 + 1
bF:
	ba = 2
	bb = b + 64
	c4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c4 {
		B = aj
		v = ak
		aD = bb
		aE = ba
		goto y
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c5
	if c5 != 0 {
		B = aj
		v = ak
		aD = bb
		aE = ba
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	B = aj
	v = ak
	aD = bb
	aE = ba
	goto y
bD:
	dc = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dc {
		goto l
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dd
	if dd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	goto l
bw:
	al = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = *(*int32)(unsafe.Add(a, uint32(d)+12))
	df = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < df {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = df + 1
bG:
	dg = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dg {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dg + 1
bH:
	bc = 2
	bd = b + 64
	dh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dh {
		C = al
		w = am
		aG = bd
		aH = bc
		goto w
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = di
	if di != 0 {
		C = al
		w = am
		aG = bd
		aH = bc
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	C = al
	w = am
	aG = bd
	aH = bc
	goto w
bx:
	dn = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dn {
		goto am
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = do
	if do != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
am:
	dp = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[519])))
	be = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[523])))
	fY = *(*int32)(unsafe.Add(a, uint32(be)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, fX, be, fY)
	a = m.M
	if an == 0 {
		goto bI
	}
	dq = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dq {
		s = an
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dq + 1
	s = an
an:
	f2 = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[524])))
	f3 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	du = *(*int32)(unsafe.Add(a, uint32(f3)+72))
	if du == 0 {
		goto bJ
	}
	f4 = m.T0[du].(func(*base.Module, int32, int32) int32)(m, s, dt)
	a = m.M
	t = f4
bK:
	if t != 0 {
		goto bL
	}
	bf = 0
	ap = bf
	aq = bf
	ar = bf
	as = 236
	aJ = s
	goto N
bI:
	dr = m.Env.PyErr_Occurred(m)
	a = m.M
	if dr == 0 {
		goto ao
	}
	fZ = m.G22
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = m.Env.PyErr_GivenExceptionMatches(m, dr, f0)
	a = m.M
	if f1 != 0 {
		goto bM
	}
	i = d
	j = c
	k = g
	l = 236
	goto a
ao:
	ds = Fn4119(m, be)
	a = m.M
	if ds != 0 {
		s = ds
		goto an
	}
	i = d
	j = c
	k = g
	l = 236
	goto a
bM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ao
bJ:
	f5 = m.Env.PyObject_GetAttr(m, s, dt)
	a = m.M
	t = f5
	goto bK
bL:
	dv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dv {
		goto ap
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dw
	if dw != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ap:
	f6 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	f7 = m.G12
	if f6 == f7 {
		goto bN
	}
	dB = b + 68
	ao = t
	O = 0
	dC = -2147483648
bO:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	D = Fn4115(m, ao, dB, dC)
	a = m.M
	if O == dD {
		goto A
	}
	dE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dE {
		goto A
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dF
	if dF != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
A:
	dG = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dG {
		goto aq
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dH
	if dH != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aq:
	if D != 0 {
		goto bP
	}
	i = d
	j = c
	k = g
	l = 236
	goto a
bN:
	bg = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < dx {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = dx + 1
bQ:
	dy = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < dy {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = dy + 1
bR:
	dz = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dz {
		goto ar
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dA
	if dA != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ar:
	dB = b + 64
	ao = bg
	O = bh
	dC = 1
	goto bO
bP:
	f8 = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[513])))
	f9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(f9)+76))
	if dJ == 0 {
		goto bS
	}
	ga = m.T0[dJ].(func(*base.Module, int32, int32, int32) int32)(m, h, dI, D)
	a = m.M
	dK = ga
bT:
	dL = 0
	if dL <= dK {
		goto bU
	}
	E = d
	x = D
	F = c
	G = g
	H = dL
	I = 236
	goto c
bS:
	gb = m.Env.PyObject_SetAttr(m, h, dI, D)
	a = m.M
	dK = gb
	goto bT
bU:
	dM = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dM {
		P = d
		Q = c
		R = g
		goto j
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dN
	if dN != 0 {
		P = d
		Q = c
		R = g
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	P = d
	Q = c
	R = g
	goto j
}
func Fn6020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dJ, b, be, dK, ag, bf, aG, bg, aH, bh, dL, dM, aI, bi, aJ, bj int32
	var ah, dN, dO, dP, dQ, dR, bk, aK, aL, bl, dS, bm, bn, aM, D, E int32
	var dT, dU, dV, dW, bo, j, k, l, bp, aN, ai, dX, aO, x, dY, bq int32
	var aP, br, aQ, bs, dZ, F, G, H, bt, d0, aR, d1, U, bu, bv, d2 int32
	var d3, d4, bw, n, d5, bx, d6, by, d7, d8, o, bz, bA, aj, p, bB int32
	var d9, bC, ea, bD, eb, ec, d, ed, ee, aS, bE, bF, aT, ef, aU, I int32
	var bG, y, bH, bI, bJ, bK, eg, bL, eh, ei, bM, aV, ej, ek, el, em int32
	var bN, ak, aW, c, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var b0, b1, en, aX, eo, V, b2, b3, ep, eq, er, b4, aY, J, b5, b6 int32
	var b7, b8, es, et, b9, eu, ca, ev, cb, ew, ex, q, al, K, aZ, ey int32
	var cc, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, am, cd, z, eK int32
	var eL, W, an, ce, cf, cg, ch, A, eM, eN, eO, ao, ap, ci, cj, ck int32
	var cl, X, cm, a0, cn, L, co, cp, cq, cr, cs, ct, a1, aq, cu, cv int32
	var eP, cw, eQ, cx, eR, eS, e, eT, eU, eV, eW, cy, cz, cA, cB, cC int32
	var cD, eX, a2, eY, Y, cE, cF, eZ, e0, e1, cG, i, e2, cH, e3, cI int32
	var e4, e5, N, cJ, e6, e7, ar, a3, cK, cL, cM, cN, cO, Z, cP, cQ int32
	var e8, as, cR, cS, cT, cU, cV, cW, cX, cY, cZ, O, c0, c1, a4, P int32
	var Q, e9, at, fa, fb, fc, fd, c2, B, c3, c4, fe, ff, w, fg, c5 int32
	var fh, c6, fi, fj, r, c7, c8, fk, fl, a5, a6, c9, da, db, dc, aa int32
	var dd, a7, de, ab, df, dg, ac, dh, di, dj, R, au, dk, dl, fm, fn int32
	var fo, fp, fq, fr, S, fs, dm, dn, a8, a9, ba, av, aw, ax, bb, do int32
	var dp, f, g, h, s, t, u, v, ay, dq, dr, az, ds, dt, du, dv int32
	var dw, dx, T, ad, dy, ft, bc, aA, bd, dz, C, aB, dA, dB, aC, dC int32
	var dD, ae, aD, fu, fv, fw, aE, dE, dF, aF, dG, dH, dI, af int32
	var fx int64
	_, _ = dP, fw
	dJ = m.G0
	b = dJ - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	be = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[525])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dK
	fx = *(*int64)(unsafe.Add(a, uint32(be)+uint32(_consts[526])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fx
	if l3 == 0 {
		goto w
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ag < 0 {
		goto f
	}
	if ag == 0 {
		goto w
	}
	bf = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ah + 57600
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah + 27538
	dN = m.G15
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_Format(m, dO, ah+124398, b)
	a = m.M
g:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aF == 0 {
		goto k
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dG {
		goto k
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dH
	if dH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
k:
	dI = m.G1
	Fn5680(m, dI+57549, 1087, dI+3791)
	a = m.M
	af = 0
h:
	m.G0 = b + 112
	return af
f:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aE == 0 {
		goto g
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dE {
		goto g
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dF
	if dF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	goto g
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aD + 57600
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aD + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aD + 27538
	fu = m.G15
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = m.Env.PyErr_Format(m, fv, aD+124398, b+32)
	a = m.M
	goto f
ah:
	ae = D + 2
	goto b
ai:
	ae = D + 3
	goto b
i:
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	bp = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bp {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bp + 1
aj:
	aN = b + 68
	ai = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(ai)+92))
	aO = dX
ak:
	x = *(*int32)(unsafe.Add(a, uint32(aO)))
	if x == 0 {
		goto al
	}
	dY = m.G5
	if x != dY {
		goto am
	}
al:
	bq = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	if bq != 0 {
		aO = bq
		goto ak
	}
	aP = 0
	F = aP
	G = aP
	H = aP
an:
	bt = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[527])))
	aR = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[528])))
	d1 = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, d0, aR, d1)
	a = m.M
	if U == 0 {
		goto ao
	}
	bu = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bu {
		n = U
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bu + 1
	n = U
y:
	d5 = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[529])))
	d6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	by = *(*int32)(unsafe.Add(a, uint32(d6)+72))
	if by == 0 {
		goto ap
	}
	d7 = m.T0[by].(func(*base.Module, int32, int32) int32)(m, n, bx)
	a = m.M
	o = d7
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o
	if o != 0 {
		goto ar
	}
	P = n
	Q = 0
c:
	Fn5630(m, P)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn5630(m, e9)
	a = m.M
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	fa = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn5630(m, fa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	Fn5630(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at
	fb = m.G11
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = Fn5992(m, ai, fc)
	a = m.M
	if fd != 0 {
		goto as
	}
	dm = at
	dn = 1096
at:
	Fn5994(m, ai, G, F, H)
	a = m.M
	a8 = k
	a9 = dm
	ba = dn
au:
	if a9 == 0 {
		goto av
	}
	av = a9
	aw = a8
	ax = ba
aw:
	bb = 0
	do = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < do {
		f = bb
		g = aw
		h = ax
		goto a
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dp
	if dp != 0 {
		f = bb
		g = aw
		h = ax
		goto a
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	f = bb
	g = aw
	h = ax
a:
	s = f
	t = 0
	u = g
	v = h
d:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ay == 0 {
		goto l
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dq {
		goto l
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dr
	if dr != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
l:
	az = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if az == 0 {
		goto m
	}
	ds = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ds {
		goto m
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dt
	if dt != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
m:
	if t == 0 {
		goto n
	}
	du = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < du {
		goto n
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dv
	if dv != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	if s == 0 {
		T = u
		ad = v
		goto j
	}
	dw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dw {
		T = u
		ad = v
		goto j
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dx
	if dx != 0 {
		T = u
		ad = v
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	T = u
	ad = v
j:
	dy = m.G1
	Fn5680(m, dy+57549, ad, dy+3791)
	a = m.M
	ft = *(*int32)(unsafe.Add(a, uint32(T)))
	bc = ft
	aA = 0
	bd = T
ax:
	if 1073741823 < bc {
		C = aA
		goto o
	}
	dz = bc + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = dz
	if dz != 0 {
		C = aA
		goto o
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	C = aA
o:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aB == 0 {
		goto p
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dA {
		goto p
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dB
	if dB != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
p:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aC == 0 {
		af = C
		goto h
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dC {
		af = C
		goto h
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dD
	if dD != 0 {
		af = C
		goto h
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	af = C
	goto h
z:
	bk = (2 - l2) & 3
	if bk == 0 {
		aM = l2
		goto ay
	}
	aK = l2
	aL = b + 56 + l2<<2
	bl = bk
az:
	dS = *(*int32)(unsafe.Add(a, uint32(aL)))
	if dS == 0 {
		ae = aK
		goto b
	}
	bm = aK + 1
	bn = bl + -1
	if bn != 0 {
		aK = bm
		aL = aL + 4
		bl = bn
		goto az
	}
	aM = bm
ay:
	if uint32(l2+1) < 3 {
		goto i
	}
	D = aM
	E = b + 56 + aM<<2
aA:
	dT = *(*int32)(unsafe.Add(a, uint32(E)))
	if dT == 0 {
		ae = D
		goto b
	}
	dU = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if dU != 0 {
		goto aB
	}
	ae = D + 1
	goto b
ae:
	dQ = m.G1
	dR = Fn5882(m, l3, bf, b+64, b+56, l2, ag, dQ+57600)
	a = m.M
	if dR < 0 {
		goto f
	}
	goto z
w:
	if l2 != 2 {
		goto ag
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bi {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bi + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bj {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bj + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aJ
	goto i
x:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	bh = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bh {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bh + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aH
	dL = m.G1
	dM = Fn5882(m, l3, bf, b+64, b+56, l2, ag, dL+57600)
	a = m.M
	if dM < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto z
af:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bg {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bg + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aG
	goto x
aB:
	dV = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if dV == 0 {
		goto ah
	}
	dW = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if dW == 0 {
		goto ai
	}
	bo = D + 4
	if bo != 2 {
		D = bo
		E = E + 16
		goto aA
	}
	goto i
am:
	br = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < br {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = br + 1
aG:
	aQ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bs {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bs + 1
aH:
	dZ = m.Env.PyException_GetTraceback(m, x)
	a = m.M
	F = x
	G = aQ
	H = dZ
	goto an
av:
	f = 0
	g = a8
	h = ba
	goto a
q:
	P = 0
	Q = a4
	goto c
A:
	a4 = 0
	goto q
ao:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto aI
	}
	d2 = m.G22
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_GivenExceptionMatches(m, bv, d3)
	a = m.M
	if d4 == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	bw = Fn5683(m, aR)
	a = m.M
	if bw == 0 {
		goto A
	}
	n = bw
	goto y
ap:
	d8 = m.Env.PyObject_GetAttr(m, n, bx)
	a = m.M
	o = d8
	goto aq
ar:
	bz = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bz {
		goto B
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bA
	if bA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	aj = 0
	p = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if p == aj {
		a4 = aj
		goto q
	}
	bB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bB {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bB + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = k
	d9 = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[530])))
	ea = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(ea)+72))
	if bD == 0 {
		goto aK
	}
	eb = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, j, bC)
	a = m.M
	d = eb
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	if d == 0 {
		P = p
		Q = aj
		goto c
	}
	ed = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ee = m.G13
	if ed != ee {
		goto aM
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		bF = aS
		goto aN
	}
	bE = aS + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bE
	bF = bE
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	aU = bF
	I = d
aO:
	if 1073741823 < aU {
		goto C
	}
	bG = aU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bG
	if bG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	y = m.Env.PyNumber_Add(m, p, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	if y != 0 {
		goto aP
	}
	P = p
	Q = I
	goto c
aK:
	ec = m.Env.PyObject_GetAttr(m, j, bC)
	a = m.M
	d = ec
	goto aL
aM:
	aT = m.Env.PySequence_Tuple(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aT
	if aT == 0 {
		P = p
		Q = aj
		goto c
	}
	ef = *(*int32)(unsafe.Add(a, uint32(d)))
	aU = ef
	I = aT
	goto aO
aP:
	bH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bH {
		goto D
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bI
	if bI != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	bJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bJ {
		goto E
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bK
	if bK != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
E:
	eg = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(eg)+64))
	if bL == 0 {
		goto aQ
	}
	eh = m.G1
	ei = m.Env.Py_EnterRecursiveCall(m, eh+12755)
	a = m.M
	if ei != 0 {
		goto r
	}
	bM = 0
	aV = m.T0[bL].(func(*base.Module, int32, int32, int32) int32)(m, o, y, bM)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aV == bM {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aV
	c = aV
aS:
	bO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bO {
		goto F
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bP
	if bP != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bQ {
		goto G
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bR
	if bR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	bS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bS {
		goto H
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bT
	if bT != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bU
	if G == bU {
		goto s
	}
	bV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bV {
		goto s
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bW
	if bW != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
s:
	if F == 0 {
		goto t
	}
	bX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bX {
		goto t
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bY
	if bY != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
t:
	if H == 0 {
		goto u
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bZ {
		goto u
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b0
	if b0 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
u:
	b1 = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[527])))
	aX = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[531])))
	eo = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, en, aX, eo)
	a = m.M
	if V == 0 {
		goto aT
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b2 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = b2 + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	J = V
aV:
	b5 = m.Env.PyObject_IsInstance(m, c, J)
	a = m.M
	if b5 != -1 {
		goto aW
	}
	av = J
	aw = c
	ax = 1101
	goto aw
aQ:
	ak = 0
	aW = m.Env.PyObject_Call(m, o, y, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aW
	if aW == ak {
		P = ak
		Q = ak
		goto c
	}
	c = aW
	goto aS
r:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bN
	a4 = bN
	goto q
aR:
	ej = m.Env.PyErr_Occurred(m)
	a = m.M
	if ej != 0 {
		goto r
	}
	ek = m.G1
	el = m.G20
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	m.Env.PyErr_SetString(m, em, ek+51292)
	a = m.M
	goto r
aT:
	b3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b3 == 0 {
		goto I
	}
	ep = m.G22
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_GivenExceptionMatches(m, b3, eq)
	a = m.M
	if er != 0 {
		goto aX
	}
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b4
	f = b4
	g = c
	h = 1101
	goto a
I:
	aY = Fn5683(m, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
	if aY != 0 {
		J = aY
		goto aV
	}
	f = 0
	g = c
	h = 1101
	goto a
aX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
aW:
	b6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b6 {
		goto J
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b7
	if b7 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
J:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b8
	if b5 == b8 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[532])))
	b9 = Fn5661(m, et)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b9
	if b9 != 0 {
		goto aZ
	}
	T = c
	ad = 1102
	goto j
aY:
	eP = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[533])))
	eQ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(eQ)+72))
	if cx == 0 {
		goto a0
	}
	eR = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, j, cw)
	a = m.M
	e = eR
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	if e != 0 {
		goto a2
	}
	f = 0
	g = c
	h = 1104
	goto a
aZ:
	eu = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[534])))
	ev = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(ev)+72))
	if cb == 0 {
		goto a3
	}
	ew = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, c, ca)
	a = m.M
	q = ew
a4:
	al = 0
	K = 1102
	if q != 0 {
		goto a5
	}
	s = 0
	t = al
	u = c
	v = K
	goto d
a3:
	ex = m.Env.PyObject_GetAttr(m, c, ca)
	a = m.M
	q = ex
	goto a4
a5:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ey = m.G27
	if aZ != ey {
		goto a6
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cc {
		z = c
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cc + 1
	z = c
K:
	eK = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[535])))
	W = m.Env.PyUnicode_Concat(m, eL, z)
	a = m.M
	if W != 0 {
		goto a7
	}
	an = z
a8:
	ce = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ce {
		s = an
		t = al
		u = c
		v = K
		goto d
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cf
	if cf != 0 {
		s = an
		t = al
		u = c
		v = K
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	s = an
	t = al
	u = c
	v = K
	goto d
a7:
	cg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cg {
		goto L
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ch
	if ch != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
L:
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	eM = *(*int32)(unsafe.Add(a, uint32(A)+4))
	eN = m.G12
	if eM == eN {
		goto a9
	}
	eO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	X = A
	cm = -2147483646
	a0 = eO
	cn = aN
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	L = Fn5667(m, X, cn, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	Fn5630(m, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	co = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < co {
		goto M
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cp
	if cp != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
M:
	cq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cq {
		goto N
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cr
	if cr != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
N:
	cs = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cs {
		goto O
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ct
	if ct != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
O:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a1
	if L == a1 {
		f = a1
		g = c
		h = K
		goto a
	}
	aq = 0
	Fn5715(m, L, aq, aq, aq)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cu {
		goto P
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cv
	if cv != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	f = aq
	g = c
	h = K
	goto a
a6:
	ez = m.G26
	if aZ != ez {
		goto bb
	}
	eA = m.G26
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+44))
	eC = m.T0[eB].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	am = eC
Q:
	cd = 0
	if am == cd {
		an = cd
		goto a8
	}
	z = am
	goto K
bb:
	eD = m.G10
	if aZ == eD {
		eE = m.G10
		eF = *(*int32)(unsafe.Add(a, uint32(eE)+44))
		eG = m.T0[eF].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		am = eG
		goto Q
	}
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[536])))
	eJ = m.Env.PyObject_Format(m, c, eI)
	a = m.M
	am = eJ
	goto Q
a9:
	ao = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ci {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = ci + 1
bc:
	cj = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cj {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = cj + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ap
	ck = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ck {
		goto R
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cl
	if cl != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
R:
	X = ap
	cm = 3
	a0 = ao
	cn = b + 64
	goto ba
a0:
	eS = m.Env.PyObject_GetAttr(m, j, cw)
	a = m.M
	e = eS
	goto a1
a2:
	eT = m.G18
	if e == eT {
		goto S
	}
	eU = m.G17
	if e == eU {
		goto S
	}
	eV = m.G5
	if e != eV {
		goto be
	}
S:
	eW = m.G18
	cz = base.B2i32(e == eW)
bf:
	cA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cA {
		goto T
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cB
	if cB != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if cz != 0 {
		goto bg
	}
	O = c
bh:
	c0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < c0 {
		C = O
		goto o
	}
	c1 = c0 + 1
	*(*int32)(unsafe.Add(a, uint32(O))) = c1
	bc = c1
	aA = O
	bd = O
	goto ax
be:
	cy = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= cy {
		cz = cy
		goto bf
	}
	a8 = c
	a9 = e
	ba = 1104
	goto au
U:
	f = 0
	g = c
	h = 1105
	goto a
bg:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cC
	cD = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[527])))
	a2 = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[537])))
	eY = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, eX, a2, eY)
	a = m.M
	if Y == cC {
		goto bi
	}
	cE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cE {
		i = Y
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cE + 1
	i = Y
V:
	e2 = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[533])))
	e3 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(e3)+72))
	if cI == 0 {
		goto bj
	}
	e4 = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, j, cH)
	a = m.M
	N = e4
bk:
	cJ = 1105
	if N != 0 {
		goto bl
	}
	s = 0
	t = i
	u = c
	v = cJ
	goto d
bi:
	cF = m.Env.PyErr_Occurred(m)
	a = m.M
	if cF == 0 {
		goto bm
	}
	eZ = m.G22
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_GivenExceptionMatches(m, cF, e0)
	a = m.M
	if e1 == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bm:
	cG = Fn5683(m, a2)
	a = m.M
	if cG == 0 {
		goto U
	}
	i = cG
	goto V
bj:
	e5 = m.Env.PyObject_GetAttr(m, j, cH)
	a = m.M
	N = e5
	goto bk
bl:
	e6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e7 = m.G12
	if e6 == e7 {
		goto bn
	}
	cO = 0
	Z = i
	cP = -2147483646
	cQ = aN
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cO
	e8 = Fn5667(m, Z, cQ, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e8
	as = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if as == 0 {
		goto v
	}
	cR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cR {
		goto v
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cS
	if cS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	cT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cT {
		goto W
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cU
	if cU != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
W:
	cV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cV {
		goto X
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cW
	if cW != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
X:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cX != 0 {
		goto bp
	}
	f = 0
	g = c
	h = cJ
	goto a
bn:
	ar = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ar
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cK {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cK + 1
bq:
	cL = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cL {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cL + 1
br:
	cM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cM {
		goto Y
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cN
	if cN != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Y:
	cO = ar
	Z = a3
	cP = 3
	cQ = b + 64
	goto bo
bp:
	cY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cY {
		goto Z
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cZ
	if cZ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	O = cX
	goto bh
as:
	c2 = m.G1
	Fn5680(m, c2+57549, 1096, c2+3791)
	a = m.M
	Fn5990(m, ai, b+100, b+104, b+108)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c3 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = c3 + 1
bs:
	c4 = 0
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[532])))
	w = Fn5661(m, ff)
	a = m.M
	if w == c4 {
		R = c4
		goto e
	}
	fg = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[538])))
	fh = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(fh)+72))
	if c6 == 0 {
		goto bt
	}
	fi = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, w, c5)
	a = m.M
	r = fi
bu:
	if r != 0 {
		goto bv
	}
	R = w
e:
	au = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	Fn5630(m, R)
	a = m.M
	Fn5993(m, au, b+84, b+80, b+76)
	a = m.M
	Fn5990(m, au, b+96, b+92, b+88)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dk {
		goto aa
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dl
	if dl != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aa:
	fm = *(*int32)(unsafe.Add(a, uint32(b)+84))
	fn = *(*int32)(unsafe.Add(a, uint32(b)+80))
	fo = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn5994(m, au, fm, fn, fo)
	a = m.M
	fp = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fq = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fr = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn5705(m, au, fp, fq, fr)
	a = m.M
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	fs = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dm = fs
	dn = 1098
	goto at
bt:
	fj = m.Env.PyObject_GetAttr(m, w, c5)
	a = m.M
	r = fj
	goto bu
bv:
	c7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c7 {
		goto ab
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c8
	if c8 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ab:
	fk = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fl = m.G12
	if fk == fl {
		goto bw
	}
	aa = r
	dd = -2147483647
	a7 = 0
	de = aN
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a7
	ab = Fn5667(m, aa, de, dd)
	a = m.M
	Fn5630(m, a7)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < df {
		goto ac
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dg
	if dg != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ac:
	ac = 0
	if ab == ac {
		R = ac
		goto e
	}
	dh = 0
	Fn5715(m, ab, dh, dh, B)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < di {
		R = ac
		goto e
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dj
	if dj != 0 {
		R = ac
		goto e
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	R = ac
	goto e
bw:
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < c9 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = c9 + 1
by:
	da = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < da {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = da + 1
bz:
	db = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < db {
		goto ad
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dc
	if dc != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ad:
	aa = a5
	dd = 2
	a7 = a6
	de = b + 64
	goto bx
}
func Fn8508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bu, ex, b, bv, ar, bw, aO, bx, aP, by, aQ, bz, aR, ey, ez, aS int32
	var bA, aT, bB, aU, bC, as, eA, eB, eC, aV, eD, eE, bD, bE, aW, aX int32
	var eF, aY, aZ, B, C, eG, eH, eI, eJ, bF, eK, bG, bH, e, c, eL int32
	var bI, eM, eN, D, bJ, bK, bL, bM, eO, eP, bN, eQ, bO, eR, eS, u int32
	var at, bP, eT, eU, bQ, a0, bR, bS, eV, bT, eW, bU, eX, eY, E, bV int32
	var bW, a1, eZ, e0, F, e1, e2, e3, bX, e4, a2, e5, K, bY, bZ, e6 int32
	var e7, e8, e9, fa, b0, v, b1, fb, b2, b3, b4, fc, fd, d, b5, b6 int32
	var fe, b7, ff, fg, b8, b9, au, ca, fh, a3, av, cb, fi, cc, a4, cd int32
	var ce, L, fj, fk, fl, fm, fn, fo, cf, cg, ch, fp, fq, fr, fs, aw int32
	var ci, ax, cj, a5, ck, cl, cm, cn, a6, N, O, P, co, cp, ft, i int32
	var cq, cr, fu, cs, fv, ay, w, fw, G, fx, Q, fy, fz, fA, ct, cu int32
	var cv, cw, cx, cy, p, q, r, fB, cz, fC, a7, cA, cB, cC, fD, a8 int32
	var cD, cE, cF, fE, cG, cH, fF, a9, cI, fG, ba, bb, cJ, cK, cL, cM int32
	var H, R, cN, cO, cP, az, cQ, cR, cS, cT, fH, bc, cU, S, cV, cW int32
	var cX, cY, fI, h, f, g, fJ, cZ, fK, c0, fL, fM, I, c1, c2, c3 int32
	var fN, fO, c4, fP, c5, fQ, fR, x, fS, fT, c6, c7, c8, c9, da, db int32
	var fU, dc, fV, fW, dd, fX, de, fY, df, fZ, f0, j, f1, dg, dh, f2 int32
	var f3, f4, f5, di, f6, T, dj, dk, dl, f7, bd, f8, U, dm, dn, f9 int32
	var ga, gb, do, s, gc, dp, gd, dq, ge, gf, t, dr, ds, gg, gh, be int32
	var bf, dt, du, dv, dw, dx, J, V, dy, dz, y, dA, dB, dC, dD, gi int32
	var dE, gj, dF, gk, gl, dG, dH, dI, W, X, Y, dJ, dK, dL, dM, bg int32
	var bh, Z, bi, bj, aA, dN, dO, gm, gn, gp, gq, gr, aa, dP, dQ, bk int32
	var bl, bm, ab, bn, bo, dR, dS, bp, bq, z, br, ac, dT, dU, dV, aB int32
	var dW, dX, dY, dZ, d0, d1, ad, ae, af, ag, ah, d2, d3, ai, A, aj int32
	var aC, aD, aE, aF, aG, d4, d5, d6, d7, d8, d9, ea, eb, ak, bs, ec int32
	var bt, k, l, n, o, ed, al, am, an, ao, ee, ef, eg, eh, ei, ej int32
	var aH, ek, el, aI, em, en, aJ, eo, ep, ap, aK, gs, gt, gu, aL, eq int32
	var er, aM, es, et, aN, eu, ev, ew, aq int32
	var gv, gw int64
	var gx float64
	_, _, _, _, _ = eC, fm, fr, gr, gu
	bu = 0
	ex = m.G0
	b = ex - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	bv = m.G1
	gv = *(*int64)(unsafe.Add(a, uint32(bv)+uint32(_consts[539])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(bv)+uint32(_consts[540])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gw
	if l3 == bu {
		goto C
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ar < 0 {
		goto g
	}
	if ar == 0 {
		goto C
	}
	bw = l1 + l2<<2
	switch l2 {
	case 0:
		goto ak
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto al
	default:
	}
am:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as + 36370
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as + 27538
	eA = m.G15
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_Format(m, eB, as+124398, b+48)
	a = m.M
h:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aM == 0 {
		goto m
	}
	es = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < es {
		goto m
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = et
	if et != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
m:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aN == 0 {
		goto n
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eu {
		goto n
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ev
	if ev != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
n:
	ew = m.G1
	Fn8298(m, ew+36336, 1795, ew+2515)
	a = m.M
	aq = 0
i:
	m.G0 = b + 144
	return aq
g:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aL == 0 {
		goto h
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eq {
		goto h
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = er
	if er != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aK + 36370
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aK + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aK + 27538
	gs = m.G15
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = m.Env.PyErr_Format(m, gt, aK+124398, b+80)
	a = m.M
	goto g
an:
	ap = C + 2
	goto c
ao:
	ap = C + 3
	goto c
ap:
	ap = l2 + aX
	goto c
j:
	eK = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[541])))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+136))
	e = *(*int32)(unsafe.Add(a, uint32(b)+132))
	c = *(*int32)(unsafe.Add(a, uint32(b)+128))
	eL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(eL)+72))
	if bI == 0 {
		goto aq
	}
	eM = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, c, bG)
	a = m.M
	D = eM
ar:
	bJ = 1806
	bK = 0
	if D == bK {
		ec = bJ
		goto F
	}
	bL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bL {
		goto G
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bM
	if bM != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	eO = m.G5
	if D == eO {
		goto o
	}
	eP = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[541])))
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(eQ)+72))
	if bO == 0 {
		goto as
	}
	eR = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, c, bN)
	a = m.M
	u = eR
at:
	at = 0
	if u == at {
		k = at
		l = at
		n = at
		o = bJ
		goto a
	}
	bP = 0
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[542])))
	bQ = Fn8509(m, u, eU)
	a = m.M
	if bP <= bQ {
		goto au
	}
	a0 = 0
	bk = a0
	bl = bP
	bm = 1806
	ab = u
	bn = a0
	bo = a0
H:
	dR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dR {
		goto I
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dS
	if dS != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
I:
	bp = bk
	bq = bo
	z = bl
	br = bm
	ac = bn
av:
	if ac == 0 {
		goto p
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dT {
		goto p
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dU
	if dU != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
p:
	if bq == 0 {
		ad = bp
		ae = z
		af = z
		ag = z
		ah = br
		goto aw
	}
	dV = bp
	aB = bq
	dW = z
	dX = z
	dY = br
	dZ = z
ax:
	d0 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d0 {
		goto J
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = d1
	if d1 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
J:
	ad = dV
	ae = dW
	af = dZ
	ag = dX
	ah = dY
aw:
	if ad == 0 {
		k = ae
		l = af
		n = ag
		o = ah
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < d2 {
		k = ae
		l = af
		n = ag
		o = ah
		goto a
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = d3
	if d3 != 0 {
		k = ae
		l = af
		n = ag
		o = ah
		goto a
	}
	d6 = ad
	d7 = ae
	d8 = af
	d9 = ag
	ea = ah
ay:
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
	k = d7
	l = d8
	n = d9
	o = ea
a:
	ed = m.G1
	Fn8298(m, ed+36336, o, ed+2515)
	a = m.M
	al = k
	am = l
	an = n
	ao = bK
az:
	if am == 0 {
		goto q
	}
	ee = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ee {
		goto q
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ef
	if ef != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
q:
	if an == 0 {
		goto r
	}
	eg = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eg {
		goto r
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eh
	if eh != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
r:
	if al == 0 {
		goto s
	}
	ei = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ei {
		goto s
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ej
	if ej != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
s:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aH == 0 {
		goto t
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ek {
		goto t
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = el
	if el != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
t:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aI == 0 {
		goto u
	}
	em = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < em {
		goto u
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = en
	if en != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
u:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aJ == 0 {
		aq = ao
		goto i
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eo {
		aq = ao
		goto i
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ep
	if ep != 0 {
		aq = ao
		goto i
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	aq = ao
	goto i
K:
	bD = 3
	bE = l2 & bD
	if bE == bD {
		aZ = l2
		goto aA
	}
	aW = b + 128 + l2<<2
	aX = 0
aB:
	eF = *(*int32)(unsafe.Add(a, uint32(aW)))
	if eF == 0 {
		goto ap
	}
	aY = aX + 1
	if bE^aY != 3 {
		aW = aW + 4
		aX = aY
		goto aB
	}
	aZ = l2 + aY
aA:
	if uint32(l2) < 3 {
		goto j
	}
	B = b + 128 + aZ<<2
	C = aZ
aC:
	eG = *(*int32)(unsafe.Add(a, uint32(B)))
	if eG == 0 {
		ap = C
		goto c
	}
	eH = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if eH != 0 {
		goto aD
	}
	ap = C + 1
	goto c
ak:
	aV = 0
	eD = m.G1
	eE = Fn8423(m, l3, bw, b+112, aV, b+128, l2, ar, eD+36370, aV)
	a = m.M
	if eE < aV {
		goto g
	}
	goto K
C:
	if l2 != 3 {
		goto am
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bA {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bA + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bB {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bB + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bC {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bC + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aU
	goto j
D:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bz {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bz + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aQ
	aR = 0
	ey = m.G1
	ez = Fn8423(m, l3, bw, b+112, aR, b+128, l2, ar, ey+36370, aR)
	a = m.M
	if ez < aR {
		goto g
	}
	if 2 < uint32(l2) {
		goto j
	}
	goto K
E:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	by = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < by {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = by + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aP
	goto D
al:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bx {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bx + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aO
	goto E
aD:
	eI = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if eI == 0 {
		goto an
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if eJ == 0 {
		goto ao
	}
	bF = C + 4
	if bF != 3 {
		B = B + 16
		C = bF
		goto aC
	}
	goto j
aq:
	eN = m.Env.PyObject_GetAttr(m, c, bG)
	a = m.M
	D = eN
	goto ar
F:
	bt = 0
	k = bt
	l = bt
	n = bt
	o = ec
	goto a
v:
	k = ak
	l = ak
	n = ak
	o = bs
	goto a
L:
	ak = eb
	bs = 1809
	goto v
M:
	d4 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < d4 {
		k = aD
		l = aE
		n = aF
		o = aG
		goto a
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = d5
	if d5 != 0 {
		k = aD
		l = aE
		n = aF
		o = aG
		goto a
	}
	d6 = aC
	d7 = aD
	d8 = aE
	d9 = aF
	ea = aG
	goto ay
d:
	aC = ai
	aD = A
	aE = A
	aF = A
	aG = aj
	goto M
w:
	dN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dN {
		goto N
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dO
	if dO != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
N:
	gm = Fn8433(m)
	a = m.M
	if gm != 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bi
	gn = m.G1
	gp = m.G9
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = m.Env.PyErr_Format(m, gq, gn+52812, b+32)
	a = m.M
aK:
	aa = 0
	dP = 1810
	dQ = m.G5
	if aA == aa {
		bp = aa
		bq = aa
		z = dQ
		br = dP
		ac = w
		goto av
	}
	bk = aa
	bl = dQ
	bm = dP
	ab = aA
	bn = w
	bo = aa
	goto H
e:
	k = g
	l = f
	n = h
	o = Z
	goto a
x:
	aC = bg
	aD = g
	aE = f
	aF = h
	aG = bh
	goto M
y:
	Z = 1824
	goto e
f:
	dJ = m.G5
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < dK {
		dM = dJ
		goto aL
	}
	dL = m.G5
	*(*int32)(unsafe.Add(a, uint32(dL))) = dK + 1
	dM = dL
aL:
	al = Y
	am = X
	an = W
	ao = dM
	goto az
o:
	e0 = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < F {
		goto z
	}
	e1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e1))) = F + 1
	if F == 1073741823 {
		goto z
	}
	e2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e2))) = F + 2
	if 1073741821 < F {
		goto z
	}
	e3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e3))) = F + 3
z:
	bX = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[543])))
	a2 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[544])))
	e5 = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, e4, a2, e5)
	a = m.M
	if K == 0 {
		goto aM
	}
	bY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bY {
		v = K
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bY + 1
	v = K
O:
	b1 = m.Env.PyObject_IsInstance(m, e, v)
	a = m.M
	fb = m.G5
	if b1 != -1 {
		goto aN
	}
	ai = v
	A = fb
	aj = 1809
	goto d
as:
	eS = m.Env.PyObject_GetAttr(m, c, bN)
	a = m.M
	u = eS
	goto at
au:
	bR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bR {
		goto P
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bS
	if bS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
P:
	if bQ != 0 {
		goto o
	}
	eV = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[545])))
	eW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(eW)+72))
	if bU == 0 {
		goto aO
	}
	eX = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, c, bT)
	a = m.M
	E = eX
aP:
	if E != 0 {
		goto aQ
	}
	ec = 1806
	goto F
aO:
	eY = m.Env.PyObject_GetAttr(m, c, bT)
	a = m.M
	E = eY
	goto aP
aQ:
	bV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bV {
		goto Q
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bW
	if bW != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Q:
	a1 = 0
	eZ = m.G5
	if E != eZ {
		W = a1
		X = a1
		Y = a1
		goto f
	}
	goto o
aM:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto aR
	}
	e6 = m.G22
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = m.G5
	e9 = m.Env.PyErr_GivenExceptionMatches(m, bZ, e7)
	a = m.M
	if e9 == 0 {
		eb = e8
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aR:
	fa = m.G5
	b0 = Fn8301(m, a2)
	a = m.M
	if b0 == 0 {
		eb = fa
		goto L
	}
	v = b0
	goto O
aN:
	b2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b2 {
		goto R
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b3
	if b3 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
R:
	if b1 == 0 {
		goto aS
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b4 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b4 + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bH
	fc = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[546])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	d = m.Env.PyObject_VectorcallMethod(m, fd, b+112, int32(-2147483646), int32(0))
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b5 {
		goto S
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b6
	if b6 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
S:
	fe = m.G5
	if d != 0 {
		goto aU
	}
	ak = fe
	bs = 1810
	goto v
b:
	fJ = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[541])))
	fK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(fK)+72))
	if c0 == 0 {
		goto aV
	}
	fL = m.T0[c0].(func(*base.Module, int32, int32) int32)(m, c, cZ)
	a = m.M
	I = fL
aW:
	c1 = 1817
	if I == 0 {
		Z = c1
		goto e
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c2 {
		goto T
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c3
	if c3 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
T:
	fN = m.G5
	if I == fN {
		goto U
	}
	fO = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[541])))
	fP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(fP)+72))
	if c5 == 0 {
		goto aX
	}
	fQ = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, c, c4)
	a = m.M
	x = fQ
aY:
	if x == 0 {
		Z = c1
		goto e
	}
	fS = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[542])))
	c6 = Fn8509(m, x, fT)
	a = m.M
	if 0 <= c6 {
		goto aZ
	}
	bg = x
	bh = 1817
	goto x
V:
	fI = m.G5
	m.Env.X_Py_Dealloc(m, fI)
	a = m.M
	h = cW
	f = cX
	g = cY
	goto b
aS:
	cH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(cH)+64))
	a9 = m.G5
	if fF == 0 {
		h = a9
		f = a9
		g = a9
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cI {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cI + 1
a0:
	fG = m.G12
	if cH == fG {
		goto a1
	}
	H = 0
	R = e
	cN = b + 116
	cO = -2147483647
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = H
	cP = 0
	az = Fn8283(m, R, cN, cO, cP)
	a = m.M
	if H == cP {
		goto A
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cQ {
		goto A
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cR
	if cR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
A:
	cS = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cS {
		goto W
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cT
	if cT != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
W:
	fH = m.G5
	if az != 0 {
		goto a3
	}
	ak = fH
	bs = 1812
	goto v
aU:
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ff = m.G13
	if b7 == ff {
		goto a4
	}
	fg = m.G14
	if b7 != fg {
		goto a5
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b8 != 3 {
		L = b8
		goto X
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	au = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ca {
		a3 = b9
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = ca + 1
	fh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a3 = fh
a6:
	av = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cb {
		cc = a3
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = cb + 1
	fi = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cc = fi
a7:
	a4 = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(a4)))
	if cd <= 1073741823 {
		cl = cd
		cm = av
		cn = au
		a6 = a4
		goto Y
	}
	N = av
	O = au
	P = a4
Z:
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < co {
		p = N
		q = O
		r = P
		goto k
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cp
	if cp == 0 {
		cv = d
		cw = N
		cx = O
		cy = P
		goto aa
	}
	p = N
	q = O
	r = P
k:
	fB = m.G5
	cz = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < cz {
		h = p
		f = q
		g = r
		goto b
	}
	fC = m.G5
	a7 = cz + -1
	*(*int32)(unsafe.Add(a, uint32(fC))) = a7
	if a7 != 0 {
		cC = a7
		goto a8
	}
	cA = m.G5
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < cB {
		h = p
		f = q
		g = r
		goto b
	}
	cC = cB
a8:
	fD = m.G5
	a8 = cC + -1
	*(*int32)(unsafe.Add(a, uint32(fD))) = a8
	if a8 != 0 {
		cF = a8
		goto a9
	}
	cD = m.G5
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < cE {
		h = p
		f = q
		g = r
		goto b
	}
	cF = cE
a9:
	fE = m.G5
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = cG
	if cG == 0 {
		cW = p
		cX = q
		cY = r
		goto V
	}
	h = p
	f = q
	g = r
	goto b
aa:
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
	p = cw
	q = cx
	r = cy
	goto k
a5:
	ft = m.G5
	i = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if i != 0 {
		goto ba
	}
	ai = d
	A = ft
	aj = 1810
	goto d
Y:
	*(*int32)(unsafe.Add(a, uint32(a6))) = cl + 1
	N = cm
	O = cn
	P = a6
	goto Z
bb:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ci {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = ci + 1
bc:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cj = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cj {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cj + 1
bd:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ck = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741824 <= ck {
		N = ax
		O = aw
		P = a5
		goto Z
	}
	cl = ck
	cm = ax
	cn = aw
	a6 = a5
	goto Y
X:
	if L < 4 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	fj = m.G1
	fk = m.G9
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = m.Env.PyErr_Format(m, fl, fj+124482, b)
	a = m.M
	fn = m.G5
	ai = d
	A = fn
	aj = 1810
	goto d
a4:
	ce = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ce == 3 {
		goto bb
	}
	L = ce
	goto X
be:
	fo = m.G5
	cf = 1810
	if L < 0 {
		ai = d
		A = fo
		aj = cf
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	cg = m.G1
	if L == 1 {
		goto bf
	}
	ch = 27538
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cg + ch
	fp = m.G9
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = m.Env.PyErr_Format(m, fq, cg+52812, b+16)
	a = m.M
	fs = m.G5
	ai = d
	A = fs
	aj = cf
	goto d
bf:
	ch = 124857
	goto bg
ba:
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cq {
		goto ab
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cr
	if cr != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ab:
	fu = m.G1
	cs = 0
	fv = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(fv)+112))
	w = m.T0[ay].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if w == 0 {
		bi = fu + 27538
		bj = 0
		aA = cs
		goto w
	}
	fw = m.G1
	G = m.T0[ay].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if G == 0 {
		bi = fw + 124857
		bj = 1
		aA = cs
		goto w
	}
	fx = m.G1
	Q = m.T0[ay].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if Q == 0 {
		bi = fx + 27538
		bj = 2
		aA = G
		goto w
	}
	fy = m.T0[ay].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	fz = Fn8437(m, fy, 3)
	a = m.M
	fA = m.G5
	if !(0 <= fz) {
		bk = i
		bl = fA
		bm = 1810
		ab = G
		bn = w
		bo = Q
		goto H
	}
	ct = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ct {
		p = G
		q = w
		r = Q
		goto k
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cu
	if cu != 0 {
		p = G
		q = w
		r = Q
		goto k
	}
	cv = i
	cw = G
	cx = w
	cy = Q
	goto aa
a1:
	ba = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cJ {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cJ + 1
bh:
	cK = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cK {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cK + 1
bi:
	cL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cL {
		goto ac
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cM
	if cM != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ac:
	H = bb
	R = ba
	cN = b + 112
	cO = 2
	goto a2
a3:
	bc = m.G5
	cU = *(*int32)(unsafe.Add(a, uint32(bc)))
	if !(cU <= 1073741823) {
		h = bc
		f = az
		g = bc
		goto b
	}
	S = m.G5
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cV
	if cV != 0 {
		h = S
		f = az
		g = S
		goto b
	}
	cW = S
	cX = az
	cY = S
	goto V
aV:
	fM = m.Env.PyObject_GetAttr(m, c, cZ)
	a = m.M
	I = fM
	goto aW
ad:
	fX = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[541])))
	fY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	df = *(*int32)(unsafe.Add(a, uint32(fY)+72))
	if df == 0 {
		goto bj
	}
	fZ = m.T0[df].(func(*base.Module, int32, int32) int32)(m, c, de)
	a = m.M
	j = fZ
bk:
	if j != 0 {
		goto bl
	}
	Z = 1823
	goto e
U:
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[542])))
	db = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[541])))
	fU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(fU)+76))
	if dc == 0 {
		goto bm
	}
	fV = m.T0[dc].(func(*base.Module, int32, int32, int32) int32)(m, c, db, da)
	a = m.M
	dd = fV
bn:
	if 0 <= dd {
		goto ad
	}
	Z = 1818
	goto e
aX:
	fR = m.Env.PyObject_GetAttr(m, c, c4)
	a = m.M
	x = fR
	goto aY
aZ:
	c7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c7 {
		goto ae
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c8
	if c8 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ae:
	if c6 == 0 {
		goto ad
	}
	goto U
bm:
	fW = m.Env.PyObject_SetAttr(m, c, db, da)
	a = m.M
	dd = fW
	goto bn
bj:
	f0 = m.Env.PyObject_GetAttr(m, c, de)
	a = m.M
	j = f0
	goto bk
bl:
	f1 = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[542])))
	if j != dg {
		goto bo
	}
	T = 1
l:
	dj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dj {
		goto af
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dk
	if dk != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
af:
	if T == 0 {
		W = h
		X = f
		Y = g
		goto f
	}
	dl = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[543])))
	bd = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[547])))
	f8 = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, f7, bd, f8)
	a = m.M
	if U == 0 {
		goto bp
	}
	dm = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dm {
		s = U
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = dm + 1
	s = U
ag:
	gc = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[548])))
	gd = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(gd)+72))
	if dq == 0 {
		goto bq
	}
	ge = m.T0[dq].(func(*base.Module, int32, int32) int32)(m, s, dp)
	a = m.M
	t = ge
br:
	if t != 0 {
		goto bs
	}
	dV = 0
	aB = s
	dW = g
	dX = h
	dY = 1824
	dZ = f
	goto ax
bo:
	dh = *(*int32)(unsafe.Add(a, uint32(j)+4))
	f2 = m.G26
	if dh != f2 {
		goto bt
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if f3&-6 != 8 {
		T = 0
		goto l
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	T = base.B2i32(f6 == 1)
	goto l
bt:
	f4 = m.G10
	if dh == f4 {
		gx = *(*float64)(unsafe.Add(a, uint32(j)+8))
		T = base.F64_eq(gx, float64(1))
		goto l
	}
	f5 = m.Env.PyObject_RichCompare(m, j, dg, int32(2))
	a = m.M
	di = Fn8273(m, f5)
	a = m.M
	if 0 <= di {
		T = di
		goto l
	}
	bg = j
	bh = 1823
	goto x
bp:
	dn = m.Env.PyErr_Occurred(m)
	a = m.M
	if dn == 0 {
		goto bu
	}
	f9 = m.G22
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = m.Env.PyErr_GivenExceptionMatches(m, dn, ga)
	a = m.M
	if gb == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bu:
	do = Fn8301(m, bd)
	a = m.M
	if do == 0 {
		goto y
	}
	s = do
	goto ag
bq:
	gf = m.Env.PyObject_GetAttr(m, s, dp)
	a = m.M
	t = gf
	goto br
bs:
	dr = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dr {
		goto ah
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ds
	if ds != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ah:
	gg = *(*int32)(unsafe.Add(a, uint32(t)+4))
	gh = m.G12
	if gg == gh {
		goto bv
	}
	dx = b + 116
	J = 0
	V = t
	dy = -2147483646
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
	dz = 0
	y = Fn8283(m, V, dx, dy, dz)
	a = m.M
	if J == dz {
		goto B
	}
	dA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dA {
		goto B
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dB
	if dB != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
B:
	dC = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dC {
		goto ai
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dD
	if dD != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ai:
	if y == 0 {
		goto y
	}
	gi = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[545])))
	gj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(gj)+76))
	if dF == 0 {
		goto bx
	}
	gk = m.T0[dF].(func(*base.Module, int32, int32, int32) int32)(m, c, dE, y)
	a = m.M
	dG = gk
by:
	if 0 <= dG {
		goto bz
	}
	bg = y
	bh = 1824
	goto x
bv:
	be = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < dt {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = dt + 1
bA:
	du = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < du {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = du + 1
bB:
	dv = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dv {
		goto aj
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dw
	if dw != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aj:
	dx = b + 112
	J = bf
	V = be
	dy = 3
	goto bw
bx:
	gl = m.Env.PyObject_SetAttr(m, c, dE, y)
	a = m.M
	dG = gl
	goto by
bz:
	dH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dH {
		W = h
		X = f
		Y = g
		goto f
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dI
	if dI != 0 {
		W = h
		X = f
		Y = g
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	W = h
	X = f
	Y = g
	goto f
}
func Fn8982(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dU, b, aY, dV, ac, aZ, at, a0, au, a1, dW, dX, av, a2, aw, a3 int32
	var ad, dY, dZ, d0, d1, d2, a4, ax, ay, a5, d3, a6, a7, az, R, S int32
	var d4, d5, d6, d7, a8, B, e, g, a9, ba, bb, d8, d9, ea, aA, ae int32
	var aB, eb, ec, bc, bd, be, ed, ee, bf, ef, eg, eh, T, ei, ej, w int32
	var bg, bh, bi, bj, bk, U, ek, el, af, bl, aC, bm, bn, bo, em, c int32
	var X, aD, aE, en, eo, bp, ep, bq, eq, br, er, es, q, et, bs, eu int32
	var bt, ev, ew, bu, aF, bv, bw, bx, ex, by, bz, I, bA, bB, ey, bC int32
	var ez, bD, eA, eB, u, eC, bE, eD, bF, eE, eF, aG, bG, bH, eG, bI int32
	var bJ, bK, ag, bL, bM, bN, bO, bP, bQ, bR, f, bS, aH, eH, eI, bT int32
	var bU, bV, eJ, eK, bW, eL, eM, eN, V, eO, eP, x, bX, bY, bZ, b0 int32
	var b1, b2, eQ, eR, b3, b4, aI, b5, b6, b7, b8, d, eS, b9, eT, ca int32
	var eU, eV, r, eW, cb, eX, cc, eY, eZ, cd, ce, e0, cf, cg, ch, ci int32
	var e1, e2, e3, cj, ah, ck, cl, cm, cn, e4, e5, e6, e7, co, cp, cq int32
	var cr, N, cs, ct, cu, aJ, cv, cw, e8, e9, fa, fb, fc, fd, fe, ff int32
	var fg, fh, fi, J, cx, cy, fj, cz, fk, fl, fm, cA, cB, cC, cD, fn int32
	var fo, s, cE, cF, fp, Y, fq, fr, aK, fs, ft, fu, cG, C, fv, fw int32
	var fx, fy, fz, aL, cH, cI, cJ, fA, Z, cK, cL, cM, fB, fC, cN, fD int32
	var cO, fE, cP, fF, fG, v, fH, cQ, fI, cR, fJ, fK, cS, cT, cU, fL int32
	var cV, cW, cX, ai, cY, cZ, c0, c1, fM, fN, fO, c2, fP, c3, fQ, c4 int32
	var fR, fS, D, fT, c5, fU, c6, fV, fW, W, c7, c8, c9, fX, fY, aj int32
	var da, db, dc, dd, de, df, dg, dh, y, z, E, F, G, H, K, A int32
	var di, dj, dk, dl, dm, dn, do, fZ, f0, f1, l, t, n, o, p, dp int32
	var dq, dr, ds, aM, aN, aO, aP, aQ, dt, du, dv, h, i, j, k, dw int32
	var dx, aR, dy, dz, f2, dA, aS, dB, dC, aT, dD, dE, aU, aV, aW, aX int32
	var ak, al, am, an, dF, dG, O, P, Q, dH, dI, dJ, dK, L, ao, dL int32
	var dM, ap, dN, dO, aa, aq, f3, f4, f5, ar, dP, dQ, as, dR, dS, dT int32
	var ab int32
	var f6 int64
	_, _ = d0, f5
	dU = m.G0
	b = dU - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aY = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[549])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dV
	f6 = *(*int64)(unsafe.Add(a, uint32(aY)+uint32(_consts[550])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f6
	if l3 == 0 {
		goto w
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ac < 0 {
		goto i
	}
	if ac == 0 {
		goto w
	}
	aZ = l1 + l2<<2
	switch l2 {
	case 0:
		goto aj
	case 1:
		goto x
	case 2:
		goto ak
	default:
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad + 76133
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad + 27538
	dY = m.G15
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_Format(m, dZ, ad+124398, b)
	a = m.M
j:
	as = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if as == 0 {
		goto p
	}
	dR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dR {
		goto p
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dS
	if dS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
p:
	dT = m.G1
	Fn8736(m, dT+76093, 1213, dT+3760)
	a = m.M
	ab = 0
k:
	m.G0 = b + 80
	return ab
i:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ar == 0 {
		goto j
	}
	dP = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dP {
		goto j
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dQ
	if dQ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aq + 76133
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aq + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aq + 27538
	f3 = m.G15
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = m.Env.PyErr_Format(m, f4, aq+124398, b+32)
	a = m.M
	goto i
am:
	aa = R + 2
	goto e
an:
	aa = R + 3
	goto e
l:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	g = m.Env.PyDict_New(m)
	a = m.M
	if g != 0 {
		goto ao
	}
	a9 = m.G1
	Fn8736(m, a9+76093, 1220, a9+3760)
	a = m.M
	L = 0
m:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ao == 0 {
		goto q
	}
	dL = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dL {
		goto q
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dM
	if dM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
q:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ap == 0 {
		ab = L
		goto k
	}
	dN = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dN {
		ab = L
		goto k
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dO
	if dO != 0 {
		ab = L
		goto k
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	ab = L
	goto k
y:
	a4 = (2 - l2) & 3
	if a4 == 0 {
		az = l2
		goto ap
	}
	ax = l2
	ay = b + 56 + l2<<2
	a5 = a4
aq:
	d3 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if d3 == 0 {
		aa = ax
		goto e
	}
	a6 = ax + 1
	a7 = a5 + -1
	if a7 != 0 {
		ax = a6
		ay = ay + 4
		a5 = a7
		goto aq
	}
	az = a6
ap:
	if uint32(l2+1) < 3 {
		goto l
	}
	R = az
	S = b + 56 + az<<2
ar:
	d4 = *(*int32)(unsafe.Add(a, uint32(S)))
	if d4 == 0 {
		aa = R
		goto e
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(S+4)))
	if d5 != 0 {
		goto as
	}
	aa = R + 1
	goto e
aj:
	d1 = m.G1
	d2 = Fn8873(m, l3, aZ, b+64, b+56, l2, ac, d1+76133)
	a = m.M
	if d2 < 0 {
		goto i
	}
	goto y
w:
	if l2 != 2 {
		goto al
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a2 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a2 + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a3 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a3 + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw
	goto l
x:
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a1 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a1 + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = au
	dW = m.G1
	dX = Fn8873(m, l3, aZ, b+64, b+56, l2, ac, dW+76133)
	a = m.M
	if dX < 0 {
		goto i
	}
	if 1 < uint32(l2) {
		goto l
	}
	goto y
ak:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a0 + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	goto x
as:
	d6 = *(*int32)(unsafe.Add(a, uint32(S+8)))
	if d6 == 0 {
		goto am
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(S+12)))
	if d7 == 0 {
		goto an
	}
	a8 = R + 4
	if a8 != 2 {
		R = a8
		S = S + 16
		goto ar
	}
	goto l
ao:
	ba = 0
	bb = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[551])))
	d9 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[552])))
	ea = m.Env.PyDict_SetItem(m, g, d8, d9)
	a = m.M
	if ba <= ea {
		goto ax
	}
	aA = 0
	E = aA
	F = aA
	G = aA
	H = ba
	K = 1220
	A = g
d:
	di = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < di {
		goto z
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dj
	if dj != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	dk = m.G1
	Fn8736(m, dk+76093, K, dk+3760)
	a = m.M
	if F == 0 {
		goto ay
	}
	dx = E
	aR = F
	dy = G
	dz = H
az:
	f2 = *(*int32)(unsafe.Add(a, uint32(aR)))
	dA = dx
	aS = aR
	dB = 0
	dC = dy
	aT = f2
	dD = dz
aA:
	if 1073741823 < aT {
		goto A
	}
	dE = aT + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dE
	if dE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
A:
	aU = dA
	aV = dC
	aW = dD
	aX = dB
aB:
	if aV == 0 {
		O = aU
		P = aW
		Q = aX
		goto r
	}
	ak = aU
	al = aV
	am = aW
	an = aX
aC:
	dF = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dF {
		O = ak
		P = am
		Q = an
		goto r
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dG
	if dG != 0 {
		O = ak
		P = am
		Q = an
		goto r
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	O = ak
	P = am
	Q = an
r:
	if P == 0 {
		goto s
	}
	dH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dH {
		goto s
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dI
	if dI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
s:
	if O == 0 {
		L = Q
		goto m
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dJ {
		L = Q
		goto m
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dK
	if dK != 0 {
		L = Q
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	L = Q
	goto m
a:
	dw = m.G1
	Fn8736(m, dw+76093, j, dw+3760)
	a = m.M
	dx = h
	aR = g
	dy = i
	dz = k
	goto az
B:
	dv = 0
	h = dv
	i = du
	j = aB
	k = dv
	goto a
C:
	h = aE
	i = c
	j = dt
	k = 0
	goto a
t:
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	h = aM
	i = aN
	j = aO
	k = aP
	goto a
b:
	dp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dp {
		goto D
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dq
	if dq != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	if p != 0 {
		goto aD
	}
	h = l
	i = c
	j = n
	k = o
	goto a
E:
	fZ = m.G1
	f0 = m.G20
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	m.Env.PyErr_SetString(m, f1, fZ+51292)
	a = m.M
	l = dl
	t = dm
	n = dn
	o = do
	p = 0
	goto b
u:
	h = 0
	i = c
	j = aH
	k = f
	goto a
ax:
	ae = 0
	aB = 1222
	eb = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[553])))
	bc = m.Env.PySequence_Contains(m, B, ec)
	a = m.M
	if bc < ae {
		du = ae
		goto B
	}
	if bc != 1 {
		goto aE
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bd {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bd + 1
aF:
	be = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ed = m.G16
	ee = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[553])))
	if be == ed {
		goto aG
	}
	ef = m.G35
	if be != ef {
		goto aH
	}
aG:
	eg = Fn8894(m, B, bf)
	a = m.M
	T = eg
aI:
	if T == 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[554])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	w = m.Env.PyObject_VectorcallMethod(m, ej, b+64, int32(-2147483646), int32(0))
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bg {
		goto F
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bh
	if bh != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	bi = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bi {
		goto G
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bj
	if bj != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
G:
	if w != 0 {
		goto aK
	}
	du = 0
	goto B
c:
	h = y
	i = c
	j = z
	k = f
	goto a
H:
	if cw != 0 {
		goto I
	}
	e8 = m.G5
	if f != e8 {
		goto I
	}
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[555])))
	fb = m.G18
	fc = m.Env.PyDict_SetItem(m, g, fa, fb)
	a = m.M
	fd = m.G5
	if 0 <= fc {
		goto f
	}
	h = d
	i = c
	j = 1245
	k = fd
	goto a
aL:
	ct = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ct {
		y = bS
		z = aH
		goto c
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cu
	aJ = 0
	cv = 1235
	if cu == aJ {
		aM = aJ
		aN = c
		aO = cv
		aP = f
		aQ = e
		goto t
	}
	h = aJ
	i = c
	j = cv
	k = f
	goto a
aJ:
	cp = 0
	cq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cq {
		h = cp
		i = ae
		j = aB
		k = cp
		goto a
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cr
	N = 0
	cs = 1222
	if cr == N {
		aM = N
		aN = N
		aO = cs
		aP = N
		aQ = e
		goto t
	}
	h = N
	i = N
	j = cs
	k = N
	goto a
g:
	aD = 0
	if c == aD {
		h = aD
		i = X
		j = aB
		k = aD
		goto a
	}
	aE = 0
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[556])))
	bp = m.Env.PySequence_Contains(m, c, eo)
	a = m.M
	if aE <= bp {
		goto aM
	}
	dt = 1223
	goto C
aE:
	em = m.Env.PyDict_New(m)
	a = m.M
	c = em
	X = ae
	goto g
aH:
	eh = m.Env.PyObject_GetItem(m, B, bf)
	a = m.M
	T = eh
	goto aI
aK:
	bk = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bk {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bk + 1
aN:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	ek = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[557])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	af = m.Env.PyObject_VectorcallMethod(m, el, b+64, int32(-2147483647), U)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bl {
		c = af
		X = U
		goto g
	}
	aC = bl + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		bn = aC
		goto aO
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bm {
		c = af
		X = U
		goto g
	}
	bn = bm
aO:
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bo
	if bo != 0 {
		c = af
		X = U
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	c = af
	X = U
	goto g
aM:
	if bp != 0 {
		goto aP
	}
	ep = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[558])))
	eq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = *(*int32)(unsafe.Add(a, uint32(eq)+72))
	if br == 0 {
		goto aQ
	}
	er = m.T0[br].(func(*base.Module, int32, int32) int32)(m, c, bq)
	a = m.M
	q = er
aR:
	if q != 0 {
		goto aS
	}
	dt = 1224
	goto C
J:
	ck = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ck {
		goto K
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cl
	if cl != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
K:
	cm = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cm {
		goto L
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cn
	if cn != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
L:
	e4 = m.G18
	if d == e4 {
		goto M
	}
	e5 = m.G17
	if d == e5 {
		goto M
	}
	e6 = m.G5
	if d != e6 {
		goto aT
	}
M:
	e7 = m.G18
	cw = base.B2i32(d == e7)
	goto H
aU:
	cj = m.Env.PyObject_Call(m, r, cb, int32(0))
	a = m.M
	if cj != 0 {
		ah = cj
		goto J
	}
	E = d
	F = g
	G = c
	H = f
	K = 1237
	A = r
	goto d
N:
	e1 = m.G1
	e2 = m.G20
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	m.Env.PyErr_SetString(m, e3, e1+51292)
	a = m.M
	E = cf
	F = g
	G = c
	H = cg
	K = ch
	A = ci
	goto d
h:
	bS = 0
	aH = 1235
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[559])))
	bT = m.Env.PySequence_Contains(m, B, eI)
	a = m.M
	if bT < bS {
		goto u
	}
	if bT != 1 {
		goto aV
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bU {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bU + 1
aW:
	bV = *(*int32)(unsafe.Add(a, uint32(B)+4))
	eJ = m.G16
	eK = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[559])))
	if bV == eJ {
		goto aX
	}
	eL = m.G35
	if bV != eL {
		goto aY
	}
aX:
	eM = Fn8894(m, B, bW)
	a = m.M
	V = eM
aZ:
	if V == 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	eO = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[554])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	x = m.Env.PyObject_VectorcallMethod(m, eP, b+64, int32(-2147483646), int32(0))
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bX {
		goto O
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bY
	if bY != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	bZ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bZ {
		goto P
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b0
	if b0 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
P:
	if x != 0 {
		goto a0
	}
	y = 0
	z = aH
	goto c
aP:
	bP = m.G5
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < bQ {
		f = bP
		goto h
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = bQ + 1
	f = bR
	goto h
aQ:
	es = m.Env.PyObject_GetAttr(m, c, bq)
	a = m.M
	q = es
	goto aR
aS:
	et = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[560])))
	eu = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(eu)+64))
	if bt == 0 {
		goto a1
	}
	ev = m.G1
	ew = m.Env.Py_EnterRecursiveCall(m, ev+12755)
	a = m.M
	if ew == 0 {
		goto a2
	}
	bu = 0
	E = bu
	F = g
	G = c
	H = bu
	K = 1224
	A = q
	goto d
Q:
	bA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bA {
		goto R
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bB
	if bB != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
R:
	ey = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[558])))
	ez = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(ez)+72))
	if bD == 0 {
		goto a3
	}
	eA = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, c, bC)
	a = m.M
	u = eA
a4:
	if u != 0 {
		goto a5
	}
	h = aE
	i = c
	j = 1226
	k = I
	goto a
a1:
	by = 0
	bz = m.Env.PyObject_Call(m, q, bs, by)
	a = m.M
	if bz != 0 {
		I = bz
		goto Q
	}
	E = 0
	F = g
	G = c
	H = by
	K = 1224
	A = q
	goto d
a2:
	aF = 0
	bv = m.T0[bt].(func(*base.Module, int32, int32, int32) int32)(m, q, bs, aF)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bv != 0 {
		I = bv
		goto Q
	}
	bw = 1224
	bx = 0
	ex = m.Env.PyErr_Occurred(m)
	a = m.M
	if ex == bx {
		cf = bx
		cg = aF
		ch = bw
		ci = q
		goto N
	}
	E = 0
	F = g
	G = c
	H = aF
	K = bw
	A = q
	goto d
a3:
	eB = m.Env.PyObject_GetAttr(m, c, bC)
	a = m.M
	u = eB
	goto a4
a5:
	eC = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[561])))
	eD = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(eD)+64))
	if bF == 0 {
		goto a6
	}
	eE = m.G1
	eF = m.Env.Py_EnterRecursiveCall(m, eE+12755)
	a = m.M
	if eF == 0 {
		goto a7
	}
	bK = 0
a8:
	l = 0
	t = u
	n = 1226
	o = I
	p = bK
	goto b
S:
	bL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bL {
		goto T
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bM
	if bM != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
T:
	bN = *(*int32)(unsafe.Add(a, uint32(ag)))
	if bN <= 1073741823 {
		goto a9
	}
	f = I
	goto h
a6:
	bI = 0
	bJ = m.Env.PyObject_Call(m, u, bE, bI)
	a = m.M
	if bJ != 0 {
		ag = bJ
		goto S
	}
	bK = bI
	goto a8
a7:
	aG = 0
	bG = m.T0[bF].(func(*base.Module, int32, int32, int32) int32)(m, u, bE, aG)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bG != 0 {
		ag = bG
		goto S
	}
	bH = 1226
	eG = m.Env.PyErr_Occurred(m)
	a = m.M
	if eG != 0 {
		l = aG
		t = u
		n = bH
		o = I
		p = 0
		goto b
	}
	dl = aG
	dm = u
	dn = bH
	do = I
	goto E
a9:
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bO
	if bO != 0 {
		f = I
		goto h
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	f = I
	goto h
U:
	eS = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[558])))
	eT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(eT)+72))
	if ca == 0 {
		goto ba
	}
	eU = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, d, b9)
	a = m.M
	r = eU
bb:
	if r != 0 {
		goto bc
	}
	y = d
	z = 1237
	goto c
aV:
	b8 = m.Env.PyDict_New(m)
	a = m.M
	if b8 == 0 {
		goto u
	}
	d = b8
	goto U
aY:
	eN = m.Env.PyObject_GetItem(m, B, bW)
	a = m.M
	V = eN
	goto aZ
a0:
	b1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b1 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = b1 + 1
bd:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b2
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[557])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	b3 = m.Env.PyObject_VectorcallMethod(m, eR, b+64, int32(-2147483647), b2)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b4 {
		goto v
	}
	aI = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		b6 = aI
		goto be
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b5 {
		goto v
	}
	b6 = b5
be:
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b7
	if b7 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
v:
	if b3 == 0 {
		goto u
	}
	d = b3
	goto U
ba:
	eV = m.Env.PyObject_GetAttr(m, d, b9)
	a = m.M
	r = eV
	goto bb
bc:
	eW = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[561])))
	eX = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(eX)+64))
	if cc == 0 {
		goto aU
	}
	eY = m.G1
	eZ = m.Env.Py_EnterRecursiveCall(m, eY+12755)
	a = m.M
	if eZ != 0 {
		E = d
		F = g
		G = c
		H = f
		K = 1237
		A = r
		goto d
	}
	cd = m.T0[cc].(func(*base.Module, int32, int32, int32) int32)(m, r, cb, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cd != 0 {
		ah = cd
		goto J
	}
	ce = 1237
	e0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e0 != 0 {
		E = d
		F = g
		G = c
		H = f
		K = ce
		A = r
		goto d
	}
	cf = d
	cg = f
	ch = ce
	ci = r
	goto N
aT:
	co = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= co {
		cw = co
		goto H
	}
	y = d
	z = 1239
	goto c
f:
	cC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cC {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cC + 1
bf:
	cD = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[551])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[562])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	s = m.Env.PyObject_VectorcallMethod(m, fo, b+64, int32(-2147483646), int32(0))
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cE {
		goto V
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cF
	if cF != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
V:
	if s == 0 {
		goto W
	}
	fp = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[563])))
	fq = m.G5
	if Y != fq {
		goto bg
	}
	fr = m.G5
	if s != fr {
		goto n
	}
	Z = 1
o:
	cK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cK {
		goto X
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cL
	if cL != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
X:
	if Z == 0 {
		goto bh
	}
	cM = m.Env.PyObject_Size(m, c)
	a = m.M
	if cM == -1 {
		goto W
	}
	if 1 < cM {
		goto Y
	}
bh:
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[556])))
	cN = m.Env.PySequence_Contains(m, c, fC)
	a = m.M
	if 0 <= cN {
		goto bi
	}
	y = d
	z = 1251
	goto c
I:
	fe = m.G5
	if f != fe {
		goto bj
	}
	ff = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[555])))
	fh = m.Env.PyDict_SetItem(m, g, fg, d)
	a = m.M
	fi = m.G5
	if 0 <= fh {
		goto f
	}
	h = d
	i = c
	j = 1241
	k = fi
	goto a
bj:
	J = m.Env.PyDict_New(m)
	a = m.M
	if J == 0 {
		y = d
		z = 1243
		goto c
	}
	cx = 0
	cy = 1243
	fj = m.Env.PyDict_SetItem(m, J, f, d)
	a = m.M
	if !(cx <= fj) {
		l = d
		t = J
		n = cy
		o = f
		p = cx
		goto b
	}
	cz = 0
	fk = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[564])))
	fm = m.Env.PyDict_SetItem(m, g, fl, J)
	a = m.M
	if !(cz <= fm) {
		l = d
		t = J
		n = cy
		o = f
		p = cz
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cA {
		goto f
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cB
	if cB != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto f
W:
	y = d
	z = 1249
	goto c
bk:
	fA = m.Env.PyUnicode_Equal(m, s, Y)
	a = m.M
	Z = base.B2i32(fA != 0)
	goto o
n:
	cG = 1249
	C = m.Env.PyObject_RichCompare(m, s, Y, int32(2))
	a = m.M
	if C != 0 {
		goto bl
	}
	l = d
	t = s
	n = cG
	o = f
	p = 0
	goto b
bg:
	aK = *(*int32)(unsafe.Add(a, uint32(s)+4))
	fs = m.G10
	if aK == fs {
		goto n
	}
	ft = m.G26
	if aK != ft {
		goto bm
	}
	if s != Y {
		goto n
	}
	Z = 1
	goto o
bm:
	fu = m.G27
	if aK != fu {
		goto n
	}
	if s != Y {
		goto bk
	}
	Z = 1
	goto o
bl:
	fv = m.G18
	if C == fv {
		goto Z
	}
	fw = m.G17
	if C == fw {
		goto Z
	}
	fx = m.G5
	if C != fx {
		goto bn
	}
Z:
	fy = m.G18
	aL = base.B2i32(C == fy)
bo:
	cH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cH {
		goto aa
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cI
	if cI != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aa:
	cJ = 0
	if cJ <= aL {
		Z = aL
		goto o
	}
	l = d
	t = s
	n = cG
	o = f
	p = cJ
	goto b
bn:
	fz = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	aL = fz
	goto bo
ab:
	c2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c2 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = c2 + 1
bp:
	fP = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[565])))
	fQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(fQ)+72))
	if c4 == 0 {
		goto bq
	}
	fR = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, e, c3)
	a = m.M
	D = fR
br:
	if D != 0 {
		goto bs
	}
	c7 = 0
bt:
	l = d
	t = e
	n = 1256
	o = f
	p = c7
	goto b
Y:
	fD = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[558])))
	fE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(fE)+72))
	if cP == 0 {
		goto bu
	}
	fF = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, c, cO)
	a = m.M
	v = fF
bv:
	if v != 0 {
		goto bw
	}
	y = d
	z = 1253
	goto c
bi:
	if cN != 1 {
		goto ab
	}
	goto Y
bu:
	fG = m.Env.PyObject_GetAttr(m, c, cO)
	a = m.M
	v = fG
	goto bv
bw:
	fH = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[566])))
	fI = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(fI)+64))
	if cR == 0 {
		goto bx
	}
	fJ = m.G1
	fK = m.Env.Py_EnterRecursiveCall(m, fJ+12755)
	a = m.M
	if fK == 0 {
		goto by
	}
	cX = 0
bz:
	l = d
	t = v
	n = 1253
	o = f
	p = cX
	goto b
ac:
	cY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cY {
		goto ad
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cZ
	if cZ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ad:
	c0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c0 {
		goto ae
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c1
	if c1 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ae:
	fM = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[567])))
	fO = m.Env.PyDict_SetItem(m, g, fN, c)
	a = m.M
	if 0 <= fO {
		goto ab
	}
	y = d
	z = 1254
	goto c
bx:
	cV = 0
	cW = m.Env.PyObject_Call(m, v, cQ, cV)
	a = m.M
	if cW != 0 {
		ai = cW
		goto ac
	}
	cX = cV
	goto bz
by:
	cS = 0
	cT = m.T0[cR].(func(*base.Module, int32, int32, int32) int32)(m, v, cQ, cS)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cT != 0 {
		ai = cT
		goto ac
	}
	cU = 1253
	fL = m.Env.PyErr_Occurred(m)
	a = m.M
	if fL == 0 {
		dl = d
		dm = v
		dn = cU
		do = f
		goto E
	}
	l = d
	t = v
	n = cU
	o = f
	p = cS
	goto b
bq:
	fS = m.Env.PyObject_GetAttr(m, e, c3)
	a = m.M
	D = fS
	goto br
bA:
	c8 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c8 {
		goto af
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = c9
	if c9 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	fX = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[568])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	aj = m.Env.PyObject_VectorcallMethod(m, fY, b+64, int32(-2147483644), int32(0))
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < da {
		goto ag
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = db
	if db != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ag:
	dc = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dc {
		goto ah
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dd
	if dd != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ah:
	if aj != 0 {
		goto bB
	}
	y = d
	z = 1256
	goto c
bs:
	fT = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[552])))
	fU = *(*int32)(unsafe.Add(a, uint32(D)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(fU)+72))
	if c6 == 0 {
		goto bC
	}
	fV = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, D, c5)
	a = m.M
	W = fV
bD:
	if W != 0 {
		goto bA
	}
	c7 = D
	goto bt
bC:
	fW = m.Env.PyObject_GetAttr(m, D, c5)
	a = m.M
	W = fW
	goto bD
bB:
	de = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < de {
		goto ai
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = df
	if df != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ai:
	dg = *(*int32)(unsafe.Add(a, uint32(g)))
	if !(dg <= 1073741823) {
		ak = d
		al = c
		am = f
		an = g
		goto aC
	}
	dh = dg + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = dh
	dA = d
	aS = g
	dB = g
	dC = c
	aT = dh
	dD = f
	goto aA
ay:
	aU = E
	aV = G
	aW = H
	aX = 0
	goto aB
aD:
	dr = *(*int32)(unsafe.Add(a, uint32(p)))
	if !(dr <= 1073741823) {
		h = l
		i = c
		j = n
		k = o
		goto a
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ds
	if ds != 0 {
		h = l
		i = c
		j = n
		k = o
		goto a
	}
	aM = l
	aN = c
	aO = n
	aP = o
	aQ = p
	goto t
}
func Fn10725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dI, b, aS, dJ, W, aT, at, aU, au, aV, av, dK, dL, aw, aW, ax int32
	var aX, X, dM, dN, dO, ay, dP, dQ, aY, az, aA, aZ, dR, a0, a1, aB int32
	var A, B, dS, dT, dU, dV, a2, c, g, Y, a3, dW, aC, dX, N, a4 int32
	var a5, dY, dZ, d0, a6, i, d1, d2, aD, aE, a7, a8, a9, ba, C, bb int32
	var O, bc, d3, bd, d4, be, bf, bg, bh, p, d5, bi, bj, u, d6, bk int32
	var bl, bm, d, d7, bn, bo, v, bp, bq, br, Z, d8, w, bs, d9, aa int32
	var aF, bt, bu, bv, bw, P, D, bx, by, aG, ab, bz, bA, bB, bC, bD int32
	var bE, bF, bG, bH, Q, ea, aH, x, eb, bI, aI, bJ, aJ, bK, ec, ac int32
	var e, f, bL, ed, bM, aK, ee, ef, ad, bN, bO, bP, bQ, bR, aL, bS int32
	var eg, bT, bU, eh, ei, ej, ek, el, bV, aM, em, bW, q, en, bX, eo int32
	var bY, ep, eq, bZ, er, es, et, eu, b0, b1, b2, b3, b4, ev, ew, j int32
	var y, ex, b5, ey, b6, ez, eA, z, eB, eC, ae, aN, b7, b8, b9, ca int32
	var cb, af, cc, R, eD, r, cd, E, ce, cf, cg, ch, ci, cj, ck, aO int32
	var S, cl, cm, eE, eF, cn, co, eG, eH, k, eI, cp, eJ, eK, cq, eL int32
	var eM, eN, eO, cr, cs, ct, cu, cv, F, cw, ag, cx, cy, cz, cA, cB int32
	var cC, eP, cD, eQ, cE, eR, eS, eT, cF, eU, eV, eW, eX, G, cG, cH int32
	var cI, cJ, aP, cK, cL, T, s, t, l, n, H, cM, ah, cN, cO, cP int32
	var cQ, cR, cS, cT, ai, cU, cV, cW, I, J, K, L, eY, cX, eZ, e0 int32
	var e1, cY, e2, e3, e4, e5, h, cZ, c0, c1, c2, e6, e7, e8, e9, fa int32
	var aQ, c3, c4, fb, aR, c5, aj, c6, c7, c8, c9, da, db, dc, dd, de int32
	var df, dg, dh, di, ak, dj, dk, dl, dm, dn, do, dp, dq, dr, al, ds int32
	var dt, am, du, dv, an, dw, dx, dy, o, ao, dz, dA, ap, dB, dC, U int32
	var aq, fc, fd, fe, ar, dD, dE, as, dF, dG, dH, V int32
	var ff int64
	_, _ = dO, fe
	dI = m.G0
	b = dI - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aS = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[569])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dJ
	ff = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[570])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ff
	if l3 == 0 {
		goto K
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto g
	}
	if W == 0 {
		goto K
	}
	aT = l1 + l2<<2
	switch l2 {
	case 0:
		goto ar
	case 1:
		goto L
	case 2:
		goto as
	default:
	}
at:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 16372
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X + 27538
	dM = m.G15
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = m.Env.PyErr_Format(m, dN, X+124398, b)
	a = m.M
h:
	as = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if as == 0 {
		goto n
	}
	dF = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dF {
		goto n
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dG
	if dG != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
n:
	dH = m.G1
	Fn10566(m, dH+16348, 370, dH+2275)
	a = m.M
	V = 0
i:
	m.G0 = b + 96
	return V
g:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ar == 0 {
		goto h
	}
	dD = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dD {
		goto h
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dE
	if dE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aq + 16372
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aq + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aq + 27538
	fc = m.G15
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_Format(m, fd, aq+124398, b+32)
	a = m.M
	goto g
au:
	U = A + 2
	goto c
av:
	U = A + 3
	goto c
j:
	c = *(*int32)(unsafe.Add(a, uint32(b)+68))
	g = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	a3 = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[571])))
	aC = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[572])))
	dX = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dW, aC, dX)
	a = m.M
	if N == Y {
		goto aw
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a4 {
		i = N
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a4 + 1
	i = N
M:
	d1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d2 = m.G12
	if d1 == d2 {
		goto ax
	}
	C = 0
	bb = b + 76
	O = i
	bc = -2147483646
ay:
	d3 = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d3
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	bd = 0
	d4 = Fn10563(m, O, bb, bc, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d4
	if C == bd {
		goto o
	}
	be = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < be {
		goto o
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bf
	if bf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
o:
	bg = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bg {
		goto N
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bh
	if bh != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
N:
	p = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if p == 0 {
		goto k
	}
	d5 = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[573])))
	u = m.Env.X_PyType_Lookup(m, bi, bj)
	a = m.M
	if u == 0 {
		goto az
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(d6)+136))
	if bk != 0 {
		goto aA
	}
	bl = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bl {
		d = u
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bl + 1
	d = u
O:
	d7 = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[574])))
	v = m.Env.X_PyType_Lookup(m, bn, bo)
	a = m.M
	if v == 0 {
		goto aB
	}
	bp = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+136))
	if bq != 0 {
		goto aC
	}
	br = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < br {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = br + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	w = v
	bs = bp
aE:
	d9 = m.G12
	if bs == d9 {
		goto aF
	}
	P = w
	D = 0
	bx = b + 76
	by = -2147483648
aG:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	ab = Fn10563(m, P, bx, by, aG)
	a = m.M
	if D == aG {
		goto p
	}
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bz {
		goto p
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bA
	if bA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
p:
	bB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bB {
		goto P
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bC
	if bC != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
P:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bD
	if ab == bD {
		goto q
	}
	bE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bE {
		goto Q
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bF
	if bF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
Q:
	bG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bG {
		goto R
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bH
	if bH != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	Q = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	aH = ea
aH:
	x = *(*int32)(unsafe.Add(a, uint32(aH)))
	if x == 0 {
		goto aI
	}
	eb = m.G5
	if x != eb {
		goto aJ
	}
aI:
	bI = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if bI != 0 {
		aH = bI
		goto aH
	}
	aI = 0
	ac = aI
	e = aI
	f = aI
aK:
	bL = 0
	ed = m.Env.PyObject_IsInstance(m, c, g)
	a = m.M
	switch ed + 1 {
	case 0:
		l = bL
		n = bL
		H = 372
		goto d
	case 1:
		goto aL
	default:
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bM {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bM + 1
aM:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aK
	ee = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[575])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	ad = m.Env.PyObject_VectorcallMethod(m, ef, b+72, int32(-2147483647), aK)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bN {
		goto S
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bO
	if bO != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	if ad != 0 {
		goto aN
	}
	s = aK
	t = 373
b:
	l = 0
	n = s
	H = t
d:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cM
	ah = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ah == cM {
		goto r
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cN {
		goto r
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cO
	if cO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
r:
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cP
	if n == cP {
		goto s
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cQ {
		goto s
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cR
	if cR != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	if l == 0 {
		goto t
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cS {
		goto t
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cT
	if cT != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ai == 0 {
		goto u
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cU {
		goto u
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cV
	if cV != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
u:
	cW = m.G1
	Fn10566(m, cW+16348, H, cW+2275)
	a = m.M
	Fn10700(m, Q, b+92, b+88, b+84)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	J = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	K = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	L = m.Env.PyTuple_FromArray(m, b+72, int32(3))
	a = m.M
	if L == 0 {
		goto v
	}
	eY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(eY)+64))
	if cX != 0 {
		goto aO
	}
	eZ = m.Env.PyObject_Call(m, d, L, int32(0))
	a = m.M
	h = eZ
T:
	cZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cZ {
		goto U
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c0
	if c0 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
U:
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
	if h == 0 {
		goto v
	}
	e6 = m.G18
	if h == e6 {
		goto W
	}
	e7 = m.G17
	if h == e7 {
		goto W
	}
	e8 = m.G5
	if h != e8 {
		goto aP
	}
W:
	e9 = m.G18
	aQ = base.B2i32(h == e9)
aQ:
	c3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c3 {
		goto X
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c4
	if c4 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
X:
	if aQ < 0 {
		goto v
	}
	if aQ != 0 {
		goto aR
	}
	fb = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn10571(m, fb, I, J, K)
	a = m.M
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aR
v:
	c5 = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	aj = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = ac
	if aj == 0 {
		goto w
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c6 {
		goto w
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c7
	if c7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
w:
	if e == 0 {
		goto x
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c8 {
		goto x
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c9
	if c9 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if f == 0 {
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < da {
		goto a
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = db
	if db != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a:
	al = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if al == 0 {
		goto k
	}
	ds = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ds {
		goto k
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dt
	if dt != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
k:
	am = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if am == 0 {
		goto y
	}
	du = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < du {
		goto y
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dv
	if dv != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
y:
	an = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if an == 0 {
		goto z
	}
	dw = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dw {
		goto z
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dx
	if dx != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
z:
	dy = m.G1
	Fn10566(m, dy+16348, 371, dy+2275)
	a = m.M
	o = 0
e:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ao == 0 {
		goto A
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dz {
		goto A
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dA
	if dA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
A:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ap == 0 {
		V = o
		goto i
	}
	dB = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dB {
		V = o
		goto i
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dC
	if dC != 0 {
		V = o
		goto i
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	V = o
	goto i
Y:
	aY = (2 - l2) & 3
	if aY == 0 {
		aB = l2
		goto aS
	}
	az = l2
	aA = b + 64 + l2<<2
	aZ = aY
aT:
	dR = *(*int32)(unsafe.Add(a, uint32(aA)))
	if dR == 0 {
		U = az
		goto c
	}
	a0 = az + 1
	a1 = aZ + -1
	if a1 != 0 {
		az = a0
		aA = aA + 4
		aZ = a1
		goto aT
	}
	aB = a0
aS:
	if uint32(l2+1) < 3 {
		goto j
	}
	A = aB
	B = b + 64 + aB<<2
aU:
	dS = *(*int32)(unsafe.Add(a, uint32(B)))
	if dS == 0 {
		U = A
		goto c
	}
	dT = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if dT != 0 {
		goto aV
	}
	U = A + 1
	goto c
ar:
	ay = 0
	dP = m.G1
	dQ = Fn10684(m, l3, aT, b+72, ay, b+64, l2, W, dP+16372, ay)
	a = m.M
	if dQ < ay {
		goto g
	}
	goto Y
K:
	if l2 != 2 {
		goto at
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aW {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aW + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aX {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aX + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	goto j
L:
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aV {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aV + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	av = 0
	dK = m.G1
	dL = Fn10684(m, l3, aT, b+72, av, b+64, l2, W, dK+16372, av)
	a = m.M
	if dL < av {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto Y
as:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aU {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aU + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	goto L
aV:
	dU = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if dU == 0 {
		goto au
	}
	dV = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if dV == 0 {
		goto av
	}
	a2 = A + 4
	if a2 != 2 {
		A = a2
		B = B + 16
		goto aU
	}
	goto j
aw:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto a0
	}
	dY = m.G22
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_GivenExceptionMatches(m, a5, dZ)
	a = m.M
	if d0 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a0:
	a6 = Fn10572(m, aC)
	a = m.M
	if a6 == 0 {
		goto a
	}
	i = a6
	goto M
ax:
	aD = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < a7 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = a7 + 1
a1:
	a8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a8 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a8 + 1
a2:
	a9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a9 {
		goto Z
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ba
	if ba != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Z:
	C = aE
	bb = b + 72
	O = aD
	bc = 3
	goto ay
f:
	s = 0
	t = T
	goto b
l:
	aP = 376
	cK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cK {
		T = aP
		goto f
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cL
	if cL != 0 {
		T = aP
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	s = 0
	t = aP
	goto b
m:
	cw = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	ag = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = ac
	if ag == 0 {
		goto B
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cx {
		goto B
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cy
	if cy != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
B:
	if e == 0 {
		goto C
	}
	cz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cz {
		goto C
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cA
	if cA != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	if f == 0 {
		goto D
	}
	cB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cB {
		goto D
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cC
	if cC != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	eP = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[576])))
	eQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(eQ)+64))
	if cE != 0 {
		goto a3
	}
	eR = m.Env.PyObject_Call(m, d, cD, int32(0))
	a = m.M
	G = eR
aa:
	cG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cG {
		goto ab
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cH
	if cH != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ab:
	if G == 0 {
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cI {
		o = F
		goto e
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cJ
	if cJ != 0 {
		o = F
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	o = F
	goto e
ac:
	eI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(eI)+64))
	if cp == 0 {
		goto a4
	}
	eJ = m.G1
	eK = m.Env.Py_EnterRecursiveCall(m, eJ+12755)
	a = m.M
	if eK != 0 {
		goto l
	}
	cq = m.T0[cp].(func(*base.Module, int32, int32, int32) int32)(m, g, k, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cq != 0 {
		ct = cq
		goto ad
	}
	eL = m.Env.PyErr_Occurred(m)
	a = m.M
	if eL != 0 {
		goto l
	}
	eM = m.G1
	eN = m.G20
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	m.Env.PyErr_SetString(m, eO, eM+51292)
	a = m.M
	goto l
az:
	eG = m.G4
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	m.Env.PyErr_SetObject(m, eH, bj)
	a = m.M
	goto a
aA:
	bm = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, u, p, bi)
	a = m.M
	if bm == 0 {
		goto a
	}
	d = bm
	goto O
q:
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cn {
		goto a
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = co
	if co != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
aB:
	eE = m.G4
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	m.Env.PyErr_SetObject(m, eF, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	goto q
aC:
	Z = m.T0[bq].(func(*base.Module, int32, int32, int32) int32)(m, v, p, bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	if Z == 0 {
		goto q
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	w = Z
	bs = d8
	goto aE
aF:
	aa = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bt {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bt + 1
a5:
	bu = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bu {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bu + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	bv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bv {
		goto ae
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bw
	if bw != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ae:
	P = aa
	D = aF
	bx = b + 72
	by = 1
	goto aG
aJ:
	bJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bJ {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bJ + 1
a7:
	aJ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bK {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bK + 1
a8:
	ec = m.Env.PyException_GetTraceback(m, x)
	a = m.M
	ac = x
	e = aJ
	f = ec
	goto aK
aL:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(aL)+84))
	if bS&100663296 == 0 {
		goto a9
	}
	eg = m.G13
	if aL != eg {
		goto ba
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bT {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bT + 1
bb:
	k = c
	goto ac
aN:
	bP = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bP {
		goto af
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bQ
	if bQ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bR {
		F = c
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bR + 1
	F = c
	goto m
a9:
	if bS&536870912 == 0 {
		goto bc
	}
	eh = m.G5
	if c != eh {
		goto bd
	}
	ei = m.G1
	ej = m.G15
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	m.Env.PyErr_SetString(m, ek, ei+62359)
	a = m.M
be:
	s = 0
	t = 378
	goto b
ba:
	bU = m.Env.PySequence_Tuple(m, c)
	a = m.M
	if bU != 0 {
		k = bU
		goto ac
	}
	T = 376
	goto f
bc:
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[577])))
	j = Fn10555(m, ew)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	y = 380
	if j == 0 {
		T = y
		goto f
	}
	ex = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[578])))
	ey = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(ey)+72))
	if b6 == 0 {
		goto bf
	}
	ez = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, g, b5)
	a = m.M
	z = ez
bg:
	if z == 0 {
		T = y
		goto f
	}
	eB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eC = m.G12
	if eB == eC {
		goto bh
	}
	cb = -2147483648
	af = 0
	cc = b + 76
	R = j
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	eD = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[579])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	if r == 0 {
		l = af
		n = z
		H = y
		goto d
	}
	cd = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cd {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = cd + 1
bj:
	E = m.Env.PyObject_Vectorcall(m, R, cc, cb, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	Fn10537(m, af)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ce {
		goto ag
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cf
	if cf != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ag:
	cg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cg {
		goto ah
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ch
	if ch != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ah:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cj {
		goto ai
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ck
	if ck != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ai:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aO
	if E == aO {
		l = ci
		n = aO
		H = y
		goto d
	}
	S = 0
	Fn10603(m, E, S, S)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cl {
		s = S
		t = y
		goto b
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cm
	if cm != 0 {
		s = S
		t = y
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	s = S
	t = y
	goto b
aj:
	en = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[580])))
	eo = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(eo)+64))
	if bY == 0 {
		goto bk
	}
	ep = m.G1
	eq = m.Env.Py_EnterRecursiveCall(m, ep+12755)
	a = m.M
	if eq != 0 {
		goto ak
	}
	bZ = m.T0[bY].(func(*base.Module, int32, int32, int32) int32)(m, g, bX, q)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bZ != 0 {
		b2 = bZ
		goto al
	}
	er = m.Env.PyErr_Occurred(m)
	a = m.M
	if er != 0 {
		goto ak
	}
	es = m.G1
	et = m.G20
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	m.Env.PyErr_SetString(m, eu, es+51292)
	a = m.M
ak:
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b0
	l = q
	n = b0
	H = 378
	goto d
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aM
	em = m.G16
	bW = Fn10563(m, em, b+76, -2147483647, aM)
	a = m.M
	if bW != 0 {
		q = bW
		goto aj
	}
	s = aM
	t = 378
	goto b
bd:
	el = m.G16
	if aL != el {
		goto bl
	}
	bV = m.Env.PyDict_Copy(m, c)
	a = m.M
	if bV != 0 {
		q = bV
		goto aj
	}
	goto be
al:
	b3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b3 {
		goto am
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b4
	if b4 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	F = b2
	goto m
bk:
	b1 = m.Env.PyObject_Call(m, g, bX, q)
	a = m.M
	if b1 != 0 {
		b2 = b1
		goto al
	}
	l = q
	n = 0
	H = 378
	goto d
bf:
	eA = m.Env.PyObject_GetAttr(m, g, b5)
	a = m.M
	z = eA
	goto bg
bh:
	ae = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(j)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < b7 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = b7 + 1
bm:
	b8 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b8 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = b8 + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	b9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b9 {
		goto an
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ca
	if ca != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
an:
	cb = 1
	af = aN
	cc = b + 72
	R = ae
	goto bi
ad:
	cu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cu {
		goto ao
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cv
	if cv != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	F = ct
	goto m
a4:
	cr = 0
	cs = m.Env.PyObject_Call(m, g, k, cr)
	a = m.M
	if cs == cr {
		goto l
	}
	ct = cs
	goto ad
a3:
	eS = m.G1
	eT = m.Env.Py_EnterRecursiveCall(m, eS+12755)
	a = m.M
	if eT != 0 {
		goto ap
	}
	cF = m.T0[cE].(func(*base.Module, int32, int32, int32) int32)(m, d, cD, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cF != 0 {
		G = cF
		goto aa
	}
	eU = m.Env.PyErr_Occurred(m)
	a = m.M
	if eU != 0 {
		goto ap
	}
	eV = m.G1
	eW = m.G20
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	m.Env.PyErr_SetString(m, eX, eV+51292)
	a = m.M
ap:
	G = 0
	goto aa
aR:
	if I == 0 {
		goto E
	}
	dc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dc {
		goto E
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dd
	if dd != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
E:
	if J == 0 {
		goto F
	}
	de = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < de {
		goto F
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = df
	if df != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
F:
	if K == 0 {
		goto G
	}
	dg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dg {
		goto G
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dh
	if dh != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
G:
	di = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	ak = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(di))) = ac
	if ak == 0 {
		goto H
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dj {
		goto H
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dk
	if dk != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
H:
	if e == 0 {
		goto I
	}
	dl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dl {
		goto I
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dm
	if dm != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	if f == 0 {
		goto J
	}
	dn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dn {
		goto J
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = do
	if do != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	dp = m.G5
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < dq {
		o = dp
		goto e
	}
	dr = m.G5
	*(*int32)(unsafe.Add(a, uint32(dr))) = dq + 1
	o = dr
	goto e
aO:
	e0 = m.G1
	e1 = m.Env.Py_EnterRecursiveCall(m, e0+12755)
	a = m.M
	if e1 != 0 {
		goto aq
	}
	cY = m.T0[cX].(func(*base.Module, int32, int32, int32) int32)(m, d, L, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cY != 0 {
		h = cY
		goto T
	}
	e2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e2 != 0 {
		goto aq
	}
	e3 = m.G1
	e4 = m.G20
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	m.Env.PyErr_SetString(m, e5, e3+51292)
	a = m.M
aq:
	h = 0
	goto T
aP:
	fa = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	aQ = fa
	goto aQ
}
