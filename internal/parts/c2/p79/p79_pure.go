//go:build !arm64 && !amd64

package p79

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p78"
	"unsafe"
)

func Fn404(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = au + 63867
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = au + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = au + 125320
	es = m.G15
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = m.Env.PyErr_Format(m, et, au+124861, b+112)
	a = m.M
c:
	ei = m.G1
	Fn249(m, ei+63860, 471, ei+3523)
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
	Fn249(m, d9+63860, h, d9+3523)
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
	j = Fn253(m, aa, bM, bN)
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
	bH = Fn269(m, a1)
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
	em = Fn346(m, l3, l1+l2<<2, b+168, b+164, l2, aZ, el+63867)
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
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = as + 63867
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = as + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = as + 125320
	en = m.G15
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = m.Env.PyErr_Format(m, eo, as+124861, b+144)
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
	gA = Fn256(m)
	a = m.M
	if gA != 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dT
	dW = m.G1
	if B != 0 {
		goto aM
	}
	dX = 27635
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dW + dX
	gB = m.G9
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = m.Env.PyErr_Format(m, gC, dW+53039, b+96)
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
	eJ = m.Env.Py_EnterRecursiveCall(m, eI+12782)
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
	m.Env.PyErr_SetString(m, eN, eL+51519)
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
	eU = m.Env.PyErr_Format(m, eT, eR+124945, b+64)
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
	cb = 27635
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ca + cb
	eV = m.G9
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = m.Env.PyErr_Format(m, eW, ca+53039, b+80)
	a = m.M
a2:
	w = k
	x = 0
	y = j
	z = b9
	A = 488
	goto b
a3:
	cb = 125320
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
	e0 = Fn257(m, eZ, 2)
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
	gw = Fn256(m)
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
	dQ = 27635
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dP + dQ
	gx = m.G9
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = m.Env.PyErr_Format(m, gy, dP+53039, b+48)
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
	fv = m.Env.PyErr_Format(m, fu, fs+65850, b)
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
	fE = m.Env.PyErr_Format(m, fD, fB+124945, b+16)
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
	cW = 27635
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cV + cW
	fF = m.G9
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_Format(m, fG, cV+53039, b+32)
	a = m.M
	w = i
	x = bh
	y = c
	z = d
	A = cU
	goto b
bE:
	cW = 125320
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
	fK = Fn257(m, fJ, 2)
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
	am = Fn253(m, gq, b+172, -2147483647)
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
	Fn294(m, am, aE, aE, aE)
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
	dj = Fn363(m, f2)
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
	aF = Fn379(m, q, S, 1)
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
	dQ = 125320
	goto bd
aM:
	dX = 125320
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
func Fn598(m *base.Module) int32 {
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
	an = Fn610(m, b+224, b+228, bp, bq, br, c)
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
	ao = Fn610(m, b+220, b+228, bu, bv, bw, c)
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
	ap = Fn610(m, b+216, b+228, bz, bA, bB, c)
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
	aq = Fn610(m, b+212, b+228, bE, bF, bG, c)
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
	ar = Fn610(m, b+208, b+228, bK, bL, bM, c)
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
	as = Fn610(m, b+204, b+228, bQ, bR, bS, c)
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
	at = Fn610(m, b+200, b+228, bV, bW, bX, c)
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
	au = Fn610(m, b+196, b+228, b0, b1, b2, c)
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
	av = Fn610(m, b+192, b+228, b6, b7, b8, c)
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
	aw = Fn610(m, b+188, b+228, cc, cd, ce, c)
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
	ax = Fn610(m, b+184, b+228, ci, cj, ck, c)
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
	ay = Fn610(m, b+180, b+228, co, cp, cq, c)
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
	az = Fn610(m, b+176, b+228, cu, cv, cw, c)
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
	aA = Fn610(m, b+172, b+228, cA, cB, cC, c)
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
	aB = Fn610(m, b+168, b+228, cG, cH, cI, c)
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
	aC = Fn610(m, b+164, b+228, cM, cN, cO, c)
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
	aD = Fn610(m, b+160, b+228, cR, cS, cT, c)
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
	aE = Fn610(m, b+156, b+228, cW, cX, cY, c)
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
	aF = Fn610(m, b+152, b+228, c2, c3, c4, c)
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
	aG = Fn610(m, b+148, b+228, c7, c8, c9, c)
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
	aH = Fn610(m, b+144, b+228, dc, dd, de, c)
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
	aI = Fn610(m, b+140, b+228, dh, di, dj, c)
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
	aJ = Fn610(m, b+136, b+228, dm, dn, do, c)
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
	aK = Fn610(m, b+132, b+228, ds, dt, du, c)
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
	aL = Fn610(m, b+128, b+228, dy, dz, dA, c)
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
	aM = Fn610(m, b+124, b+228, dE, dF, dG, c)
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
	aN = Fn610(m, b+120, b+228, dK, dL, dM, c)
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
	aO = Fn610(m, b+116, b+228, dQ, dR, dS, c)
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
	aP = Fn610(m, b+112, b+228, dW, dX, dY, c)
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
	aQ = Fn610(m, b+108, b+228, d2, d3, d4, c)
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
	aR = Fn610(m, b+104, b+228, d8, d9, ea, c)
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
	aS = Fn610(m, b+100, b+228, ee, ef, eg, c)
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
	aT = Fn610(m, b+96, b+228, ej, ek, el, c)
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
	aU = Fn610(m, b+92, b+228, eo, ep, eq, c)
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
	aV = Fn610(m, b+88, b+228, et, eu, ev, c)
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
	aW = Fn610(m, b+84, b+228, ey, ez, eA, c)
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
	aX = Fn610(m, b+80, b+228, eD, eE, eF, c)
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
	aY = Fn610(m, b+76, b+228, eI, eJ, eK, c)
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
	aZ = Fn610(m, b+72, b+228, eN, eO, eP, c)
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
	a0 = Fn610(m, b+68, b+228, eS, eT, eU, c)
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
	a1 = Fn610(m, b+64, b+228, eX, eY, eZ, c)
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
	a2 = Fn610(m, b+60, b+228, e4, e5, e6, c)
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
	a3 = Fn610(m, b+56, b+228, fa, fb, fc, c)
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
	a4 = Fn610(m, b+52, b+228, fg, fh, fi, c)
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
	a5 = Fn610(m, b+48, b+228, fm, fn, fo, c)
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
	a6 = Fn610(m, b+44, b+228, fs, ft, fu, c)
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
	a7 = Fn610(m, b+40, b+228, fy, fz, fA, c)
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
	a8 = Fn610(m, b+36, b+228, fE, fF, fG, c)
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
	a9 = Fn610(m, b+32, b+228, fK, fL, fM, c)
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
	ba = Fn610(m, b+28, b+228, fQ, fR, fS, c)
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
	bb = Fn610(m, b+24, b+228, fW, fX, fY, c)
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
	bc = Fn610(m, b+20, b+228, f2, f3, f4, c)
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
	bd = Fn610(m, b+16, b+228, f7, f8, f9, c)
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
	be = Fn610(m, b+12, b+228, gc, gd, ge, c)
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
	bf = Fn610(m, b+8, b+228, gh, gi, gj, c)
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
	bg = Fn610(m, b+4, b+228, gm, gn, gp, c)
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
func Fn1286(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, b, v, U, g, w, o, x, p, y, V, z, W, q, A, r int32
	var B, h, X, Y, Z, aa, C, ab, D, s, t, E, ac, F, G, u int32
	var c, d, ad, ae, af, ag, H, ah, I, ai, i, J, K, aj, j, L int32
	var ak, N, al, am, e, k, an, ao, ap, l, O, P, n, Q, R, S int32
	var f int32
	var aq int64
	_, _ = Z, ap
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	v = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	aq = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	if l3 == 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto h
	}
	w = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 54540
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 27635
	X = m.G15
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, h+124861, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto f
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	S = m.G1
	Fn1228(m, S+54494, 43, S+1388)
	a = m.M
	f = 0
e:
	m.G0 = b + 80
	return f
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 54540
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 27635
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, k+124861, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ah = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < I {
		goto p
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = I + 1
p:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	aj = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		f = aj
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	ak = m.G5
	if 1073741823 < L {
		f = ak
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	al = m.G5
	if N != 0 {
		f = al
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	am = m.G5
	f = am
	goto e
j:
	D = (2 - l2) & 3
	if D == 0 {
		u = l2
		goto q
	}
	s = l2
	t = b + 72 + l2<<2
	E = D
r:
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	if ac == 0 {
		e = s
		goto a
	}
	F = s + 1
	G = E + -1
	if G != 0 {
		s = F
		t = t + 4
		E = G
		goto r
	}
	u = F
q:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = u
	d = b + 72 + u<<2
s:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad == 0 {
		e = c
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ae != 0 {
		goto t
	}
	e = c + 1
	goto a
k:
	aa = m.G1
	C = 0
	ab = Fn1273(m, l3, w, b+56, b+72, l2, g, aa+54540, C)
	a = m.M
	if ab < C {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < A {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = A + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto b
i:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	V = m.G1
	z = 0
	W = Fn1273(m, l3, w, b+56, b+72, l2, g, V+54540, z)
	a = m.M
	if W < z {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto i
t:
	af = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if af == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ag == 0 {
		goto o
	}
	H = c + 4
	if H != 2 {
		c = H
		d = d + 16
		goto s
	}
	goto b
	goto b
}
func Fn1292(m *base.Module, l0 int32) int32 {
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
	bf = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[205])))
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
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[205]))) = l0
	aj = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[206]))) = aj
	aH = 0
	if aj != 0 {
		goto U
	}
	l = aH
	n = 1
b:
	gi = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[205])))
	if dN == 0 {
		goto V
	}
	gj = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[206])))
	if l^1|base.B2i32(gk == 0) != 0 {
		aG = dN
		goto W
	}
	bd = m.G1
	Fn1305(m, bd+6061, n, bd+1336)
	a = m.M
	dO = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[205])))
	if dO == 0 {
		goto c
	}
	aG = dO
W:
	gl = m.G1
	*(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[205]))) = 0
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
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[205])))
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
	m.Env.PyErr_SetString(m, dW, dU+118402)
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
	bk = m.Env.PyImport_AddModuleRef(m, bj+19681)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[207]))) = bk
	if bk == 0 {
		l = aH
		n = 1
		goto b
	}
	bl = m.G1
	bm = m.Env.PyImport_AddModuleRef(m, bl+63466)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[208]))) = bm
	if bm == 0 {
		l = aH
		n = 1
		goto b
	}
	bn = 0
	aI = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[205])))
	dY = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[207])))
	dZ = m.Env.PyObject_SetAttrString(m, dX, aI+95811, dY)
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
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aK + 6066
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = aK + 54375
	bp = k + 48
	d1 = m.Env.PyOS_snprintf(m, bp, int32(200), aK+72655, k+bo)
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
	*(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[209]))) = bs
	if bs == 0 {
		l = br
		n = 1
		goto b
	}
	bt = 0
	bu = m.G1
	bv = m.Env.PyBytes_FromStringAndSize(m, bu+125320, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[210]))) = bv
	if bv == 0 {
		l = bt
		n = 1
		goto b
	}
	bw = 0
	bx = m.G1
	by = m.Env.PyUnicode_FromStringAndSize(m, bx+125320, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[211]))) = by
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
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(d4+185120+aN))))
	H = bA
	ak = d5 | 65280
	B = aN + 1
ac:
	if ak&1 == 0 {
		goto ad
	}
	d6 = m.G1
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(d6+185120+B))))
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
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(eb+184896+ao))))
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
	bD = d8 + 185120 + B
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
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(d9+185120+B+2))))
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
	m.Env.PyErr_SetString(m, gh, gf+71636)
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
	*(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[212]))) = bL
	if bL == 0 {
		goto e
	}
	ef = m.G1
	bM = m.Env.PyBytes_FromStringAndSize(m, ar+25, int32(22))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[213]))) = bM
	if bM == 0 {
		goto e
	}
	eg = m.G1
	bN = m.Env.PyBytes_FromStringAndSize(m, ar+47, int32(17))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[214]))) = bN
	if bN == 0 {
		goto e
	}
	eh = m.G1
	bO = m.Env.PyBytes_FromStringAndSize(m, ar+64, int32(23))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[215]))) = bO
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
	ej = *(*int32)(unsafe.Add(a, uint32(ei+961396+aV)))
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
	bU = Fn1293(m, 0, bT+786544, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[216]))) = bU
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
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[216])))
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
	*(*int32)(unsafe.Add(a, uint32(ed+961396+ao+104))) = aq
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
	er = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[217])))
	if er == 0 {
		goto aq
	}
	aW = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[205])))
	et = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[218])))
	eu = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[219])))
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
	ex = m.Env.PyDict_GetItemString(m, aX, ew+6066)
	a = m.M
	if ex != 0 {
		goto ar
	}
	bY = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[205])))
	ez = m.Env.PyDict_SetItemString(m, aX, bY+6066, ey)
	a = m.M
	if ez < 0 {
		goto d
	}
ar:
	q = m.G1
	aY = m.G16
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[220]))) = aY
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[221]))) = aY
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[222]))) = aY
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[223]))) = q + 961708
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[224]))) = q + 961680
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[225]))) = q + 961668
	eA = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = eA
	bZ = 1
	b0 = m.Env.PyTuple_FromArray(m, k+48, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[227]))) = b0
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
	eB = Fn1294(m)
	a = m.M
	if eB < 0 {
		goto d
	}
	eC = Fn1295(m)
	a = m.M
	if eC < 0 {
		goto d
	}
	aZ = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = eE
	C = 1
	eF = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[230])))
	t = Fn1296(m, eF, k+48)
	a = m.M
	if t == 0 {
		l = C
		n = 6
		goto b
	}
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[229])))
	as = 6
	b3 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[228])))
	I = Fn1297(m, t, b3)
	a = m.M
	if I == 0 {
		az = as
		aA = t
		goto f
	}
	b4 = 0
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[206])))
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
	J = Fn1297(m, t, b2)
	a = m.M
	if J == 0 {
		az = as
		aA = t
		goto f
	}
	b7 = 0
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[206])))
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
	eM = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[233])))
	u = Fn1296(m, eO, k+48)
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
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[232])))
	at = 8
	ce = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[231])))
	K = Fn1297(m, u, ce)
	a = m.M
	if K == 0 {
		az = at
		aA = u
		goto f
	}
	cf = 0
	eP = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[206])))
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
	L = Fn1297(m, u, cd)
	a = m.M
	if L == 0 {
		az = at
		aA = u
		goto f
	}
	ci = 0
	eS = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[206])))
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
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[232])))
	N = Fn1298(m, eW)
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
	c = Fn1299(m, o)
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
	d = Fn1300(m, c)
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
	cv = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[234])))
	eX = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[235])))
	eY = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[236])))
	b = Fn1301(m, d, c, cv, cv, eX, eY)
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
	e0 = m.Env.PyDict_SetItemString(m, b, eZ+96764, o)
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
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[237])))
	cC = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[238])))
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
	e5 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[239])))
	e6 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[240])))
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
	e8 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[241])))
	e9 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[235])))
	fa = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[206])))
	fb = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[242])))
	w = Fn1302(m, T+786480, e8, e9, fa, fb)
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
	cF = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[243])))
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
	fi = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[244])))
	fj = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[231])))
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
	fl = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[239])))
	fm = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[245])))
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
	fo = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[246])))
	fp = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[235])))
	fq = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[206])))
	fr = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[247])))
	x = Fn1302(m, V+786496, fo, fp, fq, fr)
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
	cO = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[248])))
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
	fy = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[239])))
	fz = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[231])))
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
	fB = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[249])))
	fC = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[235])))
	fD = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[206])))
	fE = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[250])))
	z = Fn1302(m, X+786512, fB, fC, fD, fE)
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
	cV = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[251])))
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
	fL = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[252])))
	fM = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[245])))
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
	fO = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[239])))
	fP = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[240])))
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
	fR = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[253])))
	fS = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[235])))
	fT = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[206])))
	fU = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[254])))
	A = Fn1302(m, Z+786528, fR, fS, fT, fU)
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
	c4 = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[255])))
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
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[234])))
	D = Fn1303(m, d, f2, c, b)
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
	f4 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[206])))
	f5 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[234])))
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
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = f8
	O = Fn1304(m, k+48, 1)
	a = m.M
	if O == 0 {
		l = 1
		n = 43
		goto b
	}
	dk = 0
	dl = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[206])))
	ga = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[256])))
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
	gc = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[206])))
	gd = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[257])))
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
	m.Env.PyErr_SetString(m, gq, gn+6061)
	a = m.M
	goto c
X:
	dR = 0
	goto Y
}
func Fn3746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	gw = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[259])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 54279
	e6 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ax
	}
	b3 = J + 6745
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
	b5 = J + 27635
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b5
	e7 = m.G15
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = m.Env.PyErr_Format(m, e8, J+124861, b)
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
	Fn3457(m, ca+54266, 1183, ca+4472)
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
	dh = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[260])))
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
	Fn3457(m, eH+54266, ba, eH+4472)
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
	Fn3457(m, dg+54266, C, dg+4472)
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
	ff = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[261])))
	bt = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[262])))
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
	ct = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[263])))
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
	aU = Fn3468(m, A, aS, aT, cA)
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
	eU = Fn3584(m, l3, l1+l2<<2, b+80, bi, b+64, l2, be, eT+54279, bi)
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
	az = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[264])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aA + 54279
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aA + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aA + 125320
	eZ = m.G15
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_Format(m, e0, aA+124861, b+32)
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
	aE = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[264])))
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
	b3 = J + 7219
	goto ay
az:
	b4 = 1
	goto aA
aB:
	b5 = J + 125320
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
	fI = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[261])))
	bA = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[262])))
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
	cs = Fn3476(m, bt)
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
	fz = Fn3474(m, B, w)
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
	df = Fn3476(m, bA)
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
	Fn3457(m, ew+54266, a8, ew+4472)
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
	f9 = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[261])))
	bD = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[262])))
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
	dV = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[265])))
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
	a1 = Fn3747(m, h, E, 1)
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
	fR = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[261])))
	bB = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[262])))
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
	dr = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[266])))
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
	dq = Fn3476(m, bB)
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
	h = Fn3747(m, l, D, dv)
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
	f0 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[261])))
	bC = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[262])))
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
	dH = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[267])))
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
	dG = Fn3476(m, bC)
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
	dU = Fn3476(m, bD)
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
	L = Fn3468(m, F, a3, a2, d3)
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
	gk = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[261])))
	bG = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[262])))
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
	ec = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[268])))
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
	eb = Fn3476(m, bG)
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
	a6 = Fn3468(m, G, a5, a4, ek)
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
func Fn4225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ep = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ep
	gc = *(*int64)(unsafe.Add(a, uint32(bj)+uint32(_consts[270])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 63653
	eD = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto au
	}
	bx = J + 6745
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
	bz = J + 27635
az:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bz
	eE = m.G15
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = m.Env.PyErr_Format(m, eF, J+124861, b)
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
	Fn4121(m, bC+63638, 214, bC+3506)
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
	Fn4121(m, ed+63638, l, ed+3506)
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
	bv = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[271])))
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
	er = Fn4214(m, l3, l1+l2<<2, b+64, b+56, l2, aR, eq+63653)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = av + 63653
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = av + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av + 125320
	ev = m.G15
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_Format(m, ew, av+124861, b+32)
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
	bx = J + 7219
	goto av
aw:
	by = 1
	goto ax
ay:
	bz = J + 125320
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
	bI = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[271])))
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
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[272])))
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
	bN = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[273])))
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
	eZ = Fn4226(m, f, e)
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
	e5 = Fn4227(m, f, e)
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
		fc = Fn4228(m, f, e)
		a = m.M
		n = fc
		goto b
	}
	fd = m.G32
	if b5 != fd {
		goto e
	}
	fe = Fn4229(m, f, e)
	a = m.M
	n = fe
	goto b
bc:
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fg = m.G32
	if b6 == fg {
		fh = Fn4230(m, f, e)
		a = m.M
		n = fh
		goto b
	}
	fi = m.G31
	if b6 != fi {
		goto e
	}
	fj = Fn4231(m, f, e)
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
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[274])))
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
	co = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[275])))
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
	cs = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[276])))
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
	cu = Fn4232(m, z, A)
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
	fF = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[277])))
	a6 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[278])))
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
	fK = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[277])))
	a7 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[279])))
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
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fS
	N = Fn4130(m, ah, cO, cP)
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
	aI = Fn4130(m, C, aG, aH)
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
	cD = Fn4134(m, a6)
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
	cH = Fn4134(m, a7)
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
	ai = Fn4233(m, p, N, cX)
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
	aF = Fn4130(m, B, aD, aE)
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
	fX = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[277])))
	be = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[281])))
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
	dt = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[282])))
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
	ds = Fn4134(m, be)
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
	D = Fn4130(m, ao, dB, dC)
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
	dI = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[271])))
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
func Fn6041(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dK = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dK
	fx = *(*int64)(unsafe.Add(a, uint32(be)+uint32(_consts[284])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ah + 57827
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah + 27635
	dN = m.G15
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_Format(m, dO, ah+124861, b)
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
	Fn5700(m, dI+57776, 1087, dI+3818)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aD + 57827
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aD + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aD + 27635
	fu = m.G15
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = m.Env.PyErr_Format(m, fv, aD+124861, b+32)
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
	d0 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[285])))
	aR = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[286])))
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
	bx = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[287])))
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
	Fn5650(m, P)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn5650(m, e9)
	a = m.M
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	fa = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn5650(m, fa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	Fn5650(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at
	fb = m.G11
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = Fn6013(m, ai, fc)
	a = m.M
	if fd != 0 {
		goto as
	}
	dm = at
	dn = 1096
at:
	Fn6015(m, ai, G, F, H)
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
	Fn5700(m, dy+57776, ad, dy+3818)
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
	dR = Fn5903(m, l3, bf, b+64, b+56, l2, ag, dQ+57827)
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
	dM = Fn5903(m, l3, bf, b+64, b+56, l2, ag, dL+57827)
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
	bw = Fn5703(m, aR)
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
	bC = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[288])))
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
	ei = m.Env.Py_EnterRecursiveCall(m, eh+12782)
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
	en = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[285])))
	aX = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[289])))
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
	m.Env.PyErr_SetString(m, em, ek+51519)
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
	aY = Fn5703(m, aX)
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
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[290])))
	b9 = Fn5681(m, et)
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
	cw = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[291])))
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
	ca = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[292])))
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
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[293])))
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
	L = Fn5687(m, X, cn, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	Fn5650(m, a0)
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
	Fn5735(m, L, aq, aq, aq)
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
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[294])))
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
	eX = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[285])))
	a2 = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[295])))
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
	cH = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[291])))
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
	cG = Fn5703(m, a2)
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
	e8 = Fn5687(m, Z, cQ, cP)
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
	Fn5700(m, c2+57776, 1096, c2+3818)
	a = m.M
	Fn6011(m, ai, b+100, b+104, b+108)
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
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[290])))
	w = Fn5681(m, ff)
	a = m.M
	if w == c4 {
		R = c4
		goto e
	}
	fg = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[296])))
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
	Fn5650(m, R)
	a = m.M
	Fn6014(m, au, b+84, b+80, b+76)
	a = m.M
	Fn6011(m, au, b+96, b+92, b+88)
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
	Fn6015(m, au, fm, fn, fo)
	a = m.M
	fp = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fq = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fr = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn5725(m, au, fp, fq, fr)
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
	ab = Fn5687(m, aa, de, dd)
	a = m.M
	Fn5650(m, a7)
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
	Fn5735(m, ab, dh, dh, B)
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
func Fn6851(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b8, e7, c, e8, bv, bw, b9, e9, fa, G, be, fb, fc, fd, bf, ca int32
	var g, fe, cb, ff, cc, fg, bg, fh, fi, fj, cd, ce, fk, s, fl, fm int32
	var fn, fo, cf, cg, ap, ch, ci, cj, fp, bh, fq, ck, fr, fs, bx, ft int32
	var cl, fu, fv, H, f, aD, cm, cn, co, fw, by, fx, aE, cp, cq, fy int32
	var fz, fA, cr, B, fB, fC, bz, bA, cs, ct, cu, cv, aq, aF, cw, cx int32
	var e, cy, cz, cA, cB, cC, aG, b, cD, fD, cE, fE, cF, fF, fG, ar int32
	var cG, cH, fH, fI, cI, fJ, cJ, fK, fL, x, cK, bi, cL, fM, fN, cM int32
	var cN, fO, cO, fP, cP, fQ, fR, I, cQ, cR, cS, fS, cT, fT, cU, fU int32
	var fV, J, cV, bB, t, cW, cX, u, fW, cY, fX, cZ, fY, fZ, K, c0 int32
	var f0, c1, c2, c3, c4, bj, c5, f1, f2, c6, c7, h, c8, bk, f3, f4 int32
	var c9, da, d, f5, f6, f7, f8, db, dc, bC, v, dd, f9, ga, de, df int32
	var dg, bl, dh, gb, di, j, bD, bm, C, r, gc, gd, dj, ge, bE, dk int32
	var bF, dl, bG, dm, bH, dn, do, gf, gg, gh, dp, dq, dr, ds, dt, bn int32
	var du, gi, gj, dv, dw, dx, y, bo, dy, dz, gk, dA, gl, dB, gm, gn int32
	var L, gp, dC, dD, gq, gr, gs, gt, gu, D, dE, bp, dF, gv, gw, dG int32
	var dH, dI, w, gx, dJ, gy, dK, gz, gA, N, dL, gB, dM, dN, dO, bq int32
	var dP, gC, gD, dQ, dR, dS, gE, bI, gF, aH, dT, dU, gG, gH, gI, dV int32
	var i, dW, gJ, bJ, gK, aI, dX, dY, gL, gM, gN, dZ, k, aJ, d0, z int32
	var d1, gO, d2, gP, gQ, bK, d3, gR, gS, gT, gU, d4, d5, aK, d6, d7 int32
	var d8, d9, gV, gW, bL, bM, ea, eb, ec, ed, ee, as, aL, ef, eg, eh int32
	var ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, br, eu, ev, aM int32
	var aN, aO, bN, bO, bP, bQ, bR, bS, bT, bU, bV, aP, O, P, E, Q int32
	var R, S, T, U, V, W, X, ew, ex, bW, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, b5, b6, ey, ez, eA, eB, eC, bs, at, au, av, aw, ax, ay int32
	var az, aA, aB, aC, eD, eE, aQ, aR, aS, aT, aU, aV, aW, aX, aY, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, eF, eG, ah, aZ, ai, bt, a0, a1 int32
	var a2, a3, a4, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, l, n int32
	var o, p, q, eS, a5, a6, a7, a8, a9, ba, bb, eT, eU, aj, ak, al int32
	var am, an, ao, eV, eW, eX, eY, eZ, e0, e1, e2, b7, e3, F, A, bu int32
	var e4, e5, e6, bc, bd int32
	var gX int64
	_, _ = fd, fj
	b8 = 0
	e7 = m.G0
	c = e7 - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = b8
	e8 = m.G1
	gX = *(*int64)(unsafe.Add(a, uint32(e8)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = gX
	if l3 == b8 {
		goto D
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bv < 0 {
		goto c
	}
	if bv == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto ax
	default:
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	bg = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = bg + 68729
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bg + 4681
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bg + 125320
	fh = m.G15
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = m.Env.PyErr_Format(m, fi, bg+124861, c)
	a = m.M
c:
	e6 = m.G1
	Fn6750(m, e6+68682, 239, e6+2011)
	a = m.M
	bc = 0
	bd = c
g:
	m.G0 = bd + 80
	return bc
F:
	if s != 0 {
		goto az
	}
	b7 = 242
G:
	e3 = m.G1
	Fn6750(m, e3+68682, b7, e3+2011)
	a = m.M
	F = 0
	A = c
d:
	bu = *(*int32)(unsafe.Add(a, uint32(A)+60))
	if bu == 0 {
		bc = F
		bd = A
		goto g
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < e4 {
		bc = F
		bd = A
		goto g
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = e5
	if e5 != 0 {
		bc = F
		bd = A
		goto g
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	bc = F
	bd = A
	goto g
aA:
	fk = m.Env.PyObject_GetAttr(m, g, cb)
	a = m.M
	s = fk
	goto F
aB:
	if G == 0 {
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cd {
		goto c
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ce
	if ce != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto c
q:
	fe = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[298])))
	ff = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(ff)+72))
	if cc == 0 {
		goto aA
	}
	fg = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, g, cb)
	a = m.M
	s = fg
	goto F
D:
	if l2 != 1 {
		goto ay
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	ca = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ca {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = ca + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bf
	g = bf
	goto q
E:
	e9 = m.G1
	fa = Fn6833(m, l3, l1+l2<<2, c+64, c+60, l2, bv, e9+68729)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if fa < 0 {
		goto aB
	}
	if l2 != 0 {
		g = G
		goto q
	}
	if G != 0 {
		g = G
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	be = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = be + 68729
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = be + 4681
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = be + 125320
	fb = m.G15
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = m.Env.PyErr_Format(m, fc, be+124861, c+32)
	a = m.M
	goto c
ax:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	b9 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < b9 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = b9 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bw
	goto E
az:
	fl = m.G18
	if s == fl {
		goto H
	}
	fm = m.G17
	if s == fm {
		goto H
	}
	fn = m.G5
	if s != fn {
		goto aE
	}
H:
	fo = m.G18
	ch = base.B2i32(s == fo)
aF:
	ci = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ci {
		goto I
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cj
	if cj != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
I:
	fp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(fp)+72))
	if ch != 0 {
		goto aG
	}
	fq = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[299])))
	if bh == 0 {
		goto aH
	}
	fr = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, g, ck)
	a = m.M
	bx = fr
aI:
	if bx != 0 {
		F = bx
		A = c
		goto d
	}
	b7 = 253
	goto G
h:
	if ao == 0 {
		goto r
	}
	eV = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eV {
		goto r
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eW
	if eW != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
r:
	if an == 0 {
		goto s
	}
	eX = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eX {
		goto s
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eY
	if eY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
s:
	if am == 0 {
		goto t
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eZ {
		goto t
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = e0
	if e0 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
t:
	if al == 0 {
		F = aj
		A = ak
		goto d
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < e1 {
		F = aj
		A = ak
		goto d
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = e2
	if e2 != 0 {
		F = aj
		A = ak
		goto d
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	F = aj
	A = ak
	goto d
u:
	eT = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eT {
		aj = a5
		ak = a6
		al = a7
		am = a8
		an = a9
		ao = ba
		goto h
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = eU
	if eU != 0 {
		aj = a5
		ak = a6
		al = a7
		am = a8
		an = a9
		ao = ba
		goto h
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	aj = a5
	ak = a6
	al = a7
	am = a8
	an = a9
	ao = ba
	goto h
a:
	eS = m.G1
	Fn6750(m, eS+68682, l, eS+2011)
	a = m.M
	a5 = 0
	a6 = c
	a7 = n
	a8 = o
	a9 = p
	ba = q
	bb = f
	goto u
J:
	eR = 0
	l = eO
	n = eR
	o = eR
	p = eP
	q = eQ
	goto a
K:
	eN = 0
	eO = 257
	eP = eN
	eQ = eN
	goto J
i:
	if ai == 0 {
		goto v
	}
	eH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eH {
		goto v
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eI
	if eI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
v:
	if ah == 0 {
		goto w
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eJ {
		goto w
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eK
	if eK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
w:
	eL = m.G1
	Fn6750(m, eL+68682, bt, eL+2011)
	a = m.M
	eM = 0
	if a4 != 0 {
		a5 = eM
		a6 = aZ
		a7 = a0
		a8 = a1
		a9 = a2
		ba = a3
		bb = a4
		goto u
	}
	aj = eM
	ak = aZ
	al = a0
	am = a1
	an = a2
	ao = a3
	goto h
e:
	eF = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eF {
		ah = Y
		aZ = c
		ai = Z
		bt = aa
		a0 = ac
		a1 = ad
		a2 = ae
		a3 = af
		a4 = ag
		goto i
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eG
	if eG != 0 {
		ah = Y
		aZ = c
		ai = Z
		bt = aa
		a0 = ac
		a1 = ad
		a2 = ae
		a3 = af
		a4 = ag
		goto i
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	ah = Y
	aZ = c
	ai = Z
	bt = aa
	a0 = ac
	a1 = ad
	a2 = ae
	a3 = af
	a4 = ag
	goto i
j:
	if aT == 0 {
		ah = aQ
		aZ = c
		ai = aR
		bt = aS
		a0 = aU
		a1 = aV
		a2 = aW
		a3 = aX
		a4 = aY
		goto i
	}
	Y = aQ
	Z = aR
	aa = aS
	ab = aT
	ac = aU
	ad = aV
	ae = aW
	af = aX
	ag = aY
	goto e
k:
	eD = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eD {
		aQ = at
		aR = av
		aS = aw
		aT = ax
		aU = ay
		aV = az
		aW = aA
		aX = aB
		aY = aC
		goto j
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eE
	if eE != 0 {
		aQ = at
		aR = av
		aS = aw
		aT = ax
		aU = ay
		aV = az
		aW = aA
		aX = aB
		aY = aC
		goto j
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	aQ = at
	aR = av
	aS = aw
	aT = ax
	aU = ay
	aV = az
	aW = aA
	aX = aB
	aY = aC
	goto j
L:
	bs = 0
	at = bs
	au = eA
	av = bs
	aw = eB
	ax = eC
	ay = bs
	az = bs
	aA = b
	aB = e
	aC = f
	goto k
M:
	eA = ey
	eB = ez
	eC = 0
	goto L
N:
	b6 = 0
	Y = b6
	Z = b6
	aa = 266
	ab = u
	ac = b6
	ad = t
	ae = b
	af = e
	ag = f
	goto e
O:
	if bX == 0 {
		aQ = bW
		aR = bY
		aS = bZ
		aT = b0
		aU = b1
		aV = b2
		aW = b3
		aX = b4
		aY = b5
		goto j
	}
	at = bW
	au = bX
	av = bY
	aw = bZ
	ax = b0
	ay = b1
	az = b2
	aA = b3
	aB = b4
	aC = b5
	goto k
b:
	ew = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ew {
		goto P
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ex
	if ex != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
P:
	bW = O
	bX = P
	bY = Q
	bZ = R
	b0 = S
	b1 = T
	b2 = U
	b3 = V
	b4 = W
	b5 = X
	goto O
Q:
	aP = 0
	if bO == aP {
		bW = aP
		bX = bN
		bY = aP
		bZ = bP
		b0 = bQ
		b1 = bR
		b2 = bS
		b3 = bT
		b4 = bU
		b5 = bV
		goto O
	}
	O = aP
	P = bN
	E = bO
	Q = aP
	R = bP
	S = bQ
	T = bR
	U = bS
	V = bT
	W = bU
	X = bV
	goto b
aE:
	cf = 0
	cg = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if cf <= cg {
		ch = cg
		goto aF
	}
	ap = 0
	bN = ap
	bO = s
	bP = 242
	bQ = cf
	bR = ap
	bS = ap
	bT = ap
	bU = ap
	bV = ap
	goto Q
aG:
	ft = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[298])))
	if bh == 0 {
		goto aJ
	}
	fu = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, g, cl)
	a = m.M
	H = fu
aK:
	if H != 0 {
		goto aL
	}
	b7 = 255
	goto G
aH:
	fs = m.Env.PyObject_GetAttr(m, g, ck)
	a = m.M
	bx = fs
	goto aI
aJ:
	fv = m.Env.PyObject_GetAttr(m, g, cl)
	a = m.M
	H = fv
	goto aK
aL:
	f = Fn6828(m, H, -1, 1)
	a = m.M
	if f != 0 {
		goto aM
	}
	aD = 0
	en = H
	eo = 255
	ep = aD
	eq = aD
	er = aD
	es = aD
	et = aD
aN:
	br = 0
	O = br
	P = br
	E = en
	Q = br
	R = eo
	S = br
	T = ep
	U = eq
	V = er
	W = es
	X = et
	goto b
f:
	Fn6732(m, aO)
	a = m.M
	bN = aM
	bO = aN
	bP = 278
	bQ = v
	bR = d
	bS = h
	bT = b
	bU = e
	bV = f
	goto Q
R:
	ev = 0
	aM = ev
	aN = bC
	aO = ev
	goto f
S:
	eu = 0
	Y = eu
	Z = eu
	aa = 286
	ab = w
	ac = d
	ad = h
	ae = b
	af = e
	ag = f
	goto e
aM:
	cm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cm {
		goto T
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cn
	if cn != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
T:
	co = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[300])))
	by = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[301])))
	fx = *(*int32)(unsafe.Add(a, uint32(by)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, fw, by, fx)
	a = m.M
	if aE == 0 {
		goto aO
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cp {
		B = aE
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cp + 1
	B = aE
U:
	fB = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fC = m.G12
	if fB == fC {
		goto aP
	}
	aq = 0
	aF = B
	cw = c + 68
	cx = -2147483647
aQ:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aq
	e = Fn6749(m, aF, cw, cx)
	a = m.M
	if aq == 0 {
		goto x
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cy {
		goto x
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cz
	if cz != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
x:
	cA = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cA {
		goto V
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cB
	if cB != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
V:
	if e != 0 {
		goto aR
	}
	cC = 0
	eO = 257
	eP = cC
	eQ = cC
	goto J
aO:
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto aS
	}
	fy = m.G22
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = m.Env.PyErr_GivenExceptionMatches(m, cq, fz)
	a = m.M
	if fA == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	cr = Fn6752(m, by)
	a = m.M
	if cr == 0 {
		goto K
	}
	B = cr
	goto U
aP:
	bz = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cs {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cs + 1
aT:
	ct = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ct {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = ct + 1
aU:
	cu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cu {
		goto W
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cv
	if cv != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
W:
	aq = bA
	aF = bz
	cw = c + 64
	cx = 2
	goto aQ
aR:
	aG = 0
	b = m.Env.PyList_New(m, aG)
	a = m.M
	if b == 0 {
		cD = 0
		l = 259
		n = cD
		o = aG
		p = cD
		q = e
		goto a
	}
	fD = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[302])))
	fE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(fE)+72))
	if cF == 0 {
		goto aV
	}
	fF = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, g, cE)
	a = m.M
	ar = fF
aW:
	if ar != 0 {
		goto aX
	}
	l = 262
	n = 0
	o = aG
	p = b
	q = e
	goto a
aV:
	fG = m.Env.PyObject_GetAttr(m, g, cE)
	a = m.M
	ar = fG
	goto aW
aX:
	cG = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cG {
		goto X
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cH
	if cH != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
X:
	fH = m.G5
	if ar == fH {
		goto l
	}
	fI = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[302])))
	fJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(fJ)+72))
	if cJ == 0 {
		goto aY
	}
	fK = m.T0[cJ].(func(*base.Module, int32, int32) int32)(m, g, cI)
	a = m.M
	x = fK
aZ:
	if x != 0 {
		goto a0
	}
	l = 263
	n = 0
	o = aG
	p = b
	q = e
	goto a
l:
	fO = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[298])))
	fP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(fP)+72))
	if cP == 0 {
		goto a1
	}
	fQ = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, g, cO)
	a = m.M
	I = fQ
a2:
	if I != 0 {
		goto a3
	}
	l = 264
	n = 0
	o = aG
	p = b
	q = e
	goto a
aY:
	fL = m.Env.PyObject_GetAttr(m, g, cI)
	a = m.M
	x = fL
	goto aZ
a0:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cK <= bi {
		goto Y
	}
	if bi <= cK>>1 {
		goto Y
	}
	cL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cL {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cL + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bi + 1
	fM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(fM+bi<<2))) = x
a5:
	cM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cM {
		goto l
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cN
	if cN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto l
Y:
	fN = m.Env.PyList_Append(m, b, x)
	a = m.M
	if fN != -1 {
		goto a5
	}
	ey = x
	ez = 263
	goto M
a1:
	fR = m.Env.PyObject_GetAttr(m, g, cO)
	a = m.M
	I = fR
	goto a2
a3:
	cQ = m.Env.PyObject_Size(m, I)
	a = m.M
	if cQ == -1 {
		ey = I
		ez = 264
		goto M
	}
	cR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cR {
		goto Z
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cS
	if cS != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Z:
	if cQ < 2 {
		h = 0
		goto m
	}
	fS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[298])))
	fT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(fT)+72))
	if cU == 0 {
		goto a6
	}
	fU = m.T0[cU].(func(*base.Module, int32, int32) int32)(m, g, cT)
	a = m.M
	J = fU
a7:
	if J != 0 {
		goto a8
	}
	cV = 0
	l = 265
	n = cV
	o = cV
	p = b
	q = e
	goto a
m:
	c8 = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[303])))
	f3 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[304])))
	f4 = m.Env.PyObject_GetOptionalAttr(m, f, f3, c+64)
	a = m.M
	if f4 != 0 {
		goto a9
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < c9 {
		d = bk
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = c9 + 1
	d = bk
aa:
	f5 = m.G18
	if d == f5 {
		goto ab
	}
	f6 = m.G17
	if d == f6 {
		goto ab
	}
	f7 = m.G5
	if d != f7 {
		goto ba
	}
ab:
	f8 = m.G18
	dc = base.B2i32(d == f8)
bb:
	if dc == 0 {
		goto n
	}
	bC = 0
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == bC {
		goto R
	}
	dd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f9 = m.G14
	if dd == f9 {
		goto bc
	}
	ga = m.G13
	if dd != ga {
		goto bd
	}
bc:
	de = 0
	df = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < df {
		j = d
		bD = de
		bm = de
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = df + 1
	dg = 0
	j = d
	bD = dg
	bm = dg
ac:
	C = bD
	r = 0
y:
	if bm != 0 {
		goto be
	}
	gc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gd = m.G14
	dj = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if gc != gd {
		goto bf
	}
	if dj <= C {
		goto o
	}
	ge = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(ge+C<<2)))
	dk = *(*int32)(unsafe.Add(a, uint32(bE)))
	if dk < 1073741824 {
		bG = bE
		dm = dk
		goto ad
	}
	bH = bE
ae:
	y = bH
	bo = C + 1
bg:
	if r == 0 {
		goto z
	}
	dy = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dy {
		goto z
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dz
	if dz != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	gk = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[305])))
	gl = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(gl)+72))
	if dB == 0 {
		goto bh
	}
	gm = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, y, dA)
	a = m.M
	L = gm
bi:
	if L != 0 {
		goto bj
	}
	aM = j
	aN = 0
	aO = y
	goto f
a6:
	fV = m.Env.PyObject_GetAttr(m, g, cT)
	a = m.M
	J = fV
	goto a7
a8:
	bB = 0
	t = Fn6828(m, J, bB, bB)
	a = m.M
	if t == 0 {
		eA = J
		eB = 265
		eC = bB
		goto L
	}
	cW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cW {
		goto af
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cX
	if cX != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
af:
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		l = 266
		n = 0
		o = t
		p = b
		q = e
		goto a
	}
	fW = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[305])))
	fX = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(fX)+72))
	if cZ == 0 {
		goto bk
	}
	fY = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, t, cY)
	a = m.M
	K = fY
bl:
	if K == 0 {
		goto N
	}
	c0 = 0
	f0 = m.Env.PyDict_SetItem(m, u, K, t)
	a = m.M
	if c0 <= f0 {
		goto bm
	}
	c1 = 0
	at = c1
	au = K
	av = c0
	aw = 266
	ax = u
	ay = c1
	az = t
	aA = b
	aB = e
	aC = f
	goto k
bk:
	fZ = m.Env.PyObject_GetAttr(m, t, cY)
	a = m.M
	K = fZ
	goto bl
bm:
	c2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c2 {
		goto ag
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c3
	if c3 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ag:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c4 <= bj {
		goto ah
	}
	if bj <= c4>>1 {
		goto ah
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c5 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = c5 + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bj + 1
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(f1+bj<<2))) = u
bo:
	c6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c6 {
		h = t
		goto m
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c7
	if c7 != 0 {
		h = t
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	h = t
	goto m
ah:
	f2 = m.Env.PyList_Append(m, b, u)
	a = m.M
	if f2 == -1 {
		goto N
	}
	goto bo
a9:
	da = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if da != 0 {
		d = da
		goto aa
	}
	l = 271
	n = 0
	o = h
	p = b
	q = e
	goto a
ba:
	db = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= db {
		dc = db
		goto bb
	}
	l = 272
	n = d
	o = h
	p = b
	q = e
	goto a
n:
	gq = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[306])))
	gs = m.Env.PyObject_HasAttrWithError(m, f, gr)
	a = m.M
	switch gs + 1 {
	case 0:
		l = 282
		n = d
		o = h
		p = b
		q = e
		goto a
	case 1:
		goto p
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	gt = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[307])))
	D = Fn6749(m, gu, c+68, -2147483647)
	a = m.M
	if D != 0 {
		goto bp
	}
	l = 283
	n = d
	o = h
	p = b
	q = e
	goto a
bd:
	bl = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if bl == 0 {
		goto R
	}
	dh = 0
	gb = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	di = *(*int32)(unsafe.Add(a, uint32(gb)+112))
	if di == dh {
		aM = bl
		aN = bC
		aO = dh
		goto f
	}
	j = bl
	bD = -1
	bm = di
	goto ac
o:
	dp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dp {
		goto ai
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dq
	if dq != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ai:
	if r == 0 {
		goto A
	}
	dr = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dr {
		goto A
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ds
	if ds != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
A:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if dt <= bn {
		goto aj
	}
	if bn <= dt>>1 {
		goto aj
	}
	du = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < du {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = du + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bn + 1
	gi = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(gi+bn<<2))) = v
br:
	dw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dw {
		goto n
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dx
	if dx != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto n
be:
	dn = m.T0[bm].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if dn != 0 {
		y = dn
		bo = C
		goto bg
	}
	do = m.Env.PyErr_Occurred(m)
	a = m.M
	if do == 0 {
		goto o
	}
	gf = m.G25
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = Fn6773(m, do, gg)
	a = m.M
	if gh != 0 {
		goto bs
	}
	aM = j
	aN = 0
	aO = r
	goto f
ad:
	*(*int32)(unsafe.Add(a, uint32(bG))) = dm + 1
	bH = bG
	goto ae
bf:
	if dj <= C {
		goto o
	}
	bF = *(*int32)(unsafe.Add(a, uint32(j+16+C<<2)))
	dl = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dl {
		bH = bF
		goto ae
	}
	bG = bF
	dm = dl
	goto ad
bs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
aj:
	gj = m.Env.PyList_Append(m, b, v)
	a = m.M
	if gj != -1 {
		goto br
	}
	dv = 0
	Y = dv
	Z = dv
	aa = 278
	ab = v
	ac = d
	ad = h
	ae = b
	af = e
	ag = f
	goto e
bh:
	gn = m.Env.PyObject_GetAttr(m, y, dA)
	a = m.M
	L = gn
	goto bi
bj:
	gp = m.Env.PyDict_SetItem(m, v, L, y)
	a = m.M
	if gp != 0 {
		aM = j
		aN = L
		aO = y
		goto f
	}
	dC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dC {
		C = bo
		r = y
		goto y
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dD
	if dD != 0 {
		C = bo
		r = y
		goto y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	C = bo
	r = y
	goto y
p:
	w = m.Env.PyDict_New(m)
	a = m.M
	if w != 0 {
		goto bt
	}
	l = 286
	n = d
	o = h
	p = b
	q = e
	goto a
bp:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if dE <= bp {
		goto ak
	}
	if bp <= dE>>1 {
		goto ak
	}
	dF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dF {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = dF + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bp + 1
	gv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(gv+bp<<2))) = D
bv:
	dH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dH {
		goto p
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dI
	if dI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto p
ak:
	gw = m.Env.PyList_Append(m, b, D)
	a = m.M
	if gw != -1 {
		goto bv
	}
	dG = 0
	Y = dG
	Z = dG
	aa = 283
	ab = D
	ac = d
	ad = h
	ae = b
	af = e
	ag = f
	goto e
bt:
	gx = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[305])))
	gy = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(gy)+72))
	if dK == 0 {
		goto bw
	}
	gz = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, f, dJ)
	a = m.M
	N = gz
bx:
	if N == 0 {
		goto S
	}
	dL = 0
	gB = m.Env.PyDict_SetItem(m, w, N, f)
	a = m.M
	if dL <= gB {
		goto by
	}
	at = 0
	au = N
	av = dL
	aw = 286
	ax = w
	ay = d
	az = h
	aA = b
	aB = e
	aC = f
	goto k
bw:
	gA = m.Env.PyObject_GetAttr(m, f, dJ)
	a = m.M
	N = gA
	goto bx
by:
	dM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dM {
		goto al
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dN
	if dN != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
al:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if dO <= bq {
		goto am
	}
	if bq <= dO>>1 {
		goto am
	}
	dP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dP {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = dP + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bq + 1
	gC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(gC+bq<<2))) = w
bA:
	dQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dQ {
		goto an
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dR
	if dR != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
an:
	dS = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[300])))
	bI = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[308])))
	gF = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, gE, bI, gF)
	a = m.M
	if aH == 0 {
		goto bB
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dT {
		i = aH
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = dT + 1
	i = aH
ao:
	dW = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[300])))
	bJ = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[309])))
	gK = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, gJ, bJ, gK)
	a = m.M
	if aI == 0 {
		goto bC
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dX {
		k = aI
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = dX + 1
	k = aI
ap:
	aJ = 288
	d0 = 0
	z = m.Env.PySequence_Tuple(m, b)
	a = m.M
	if z != 0 {
		goto bD
	}
	d1 = 0
	O = d1
	P = d0
	E = i
	Q = k
	R = aJ
	S = d1
	T = d
	U = h
	V = b
	W = e
	X = f
	goto b
am:
	gD = m.Env.PyList_Append(m, b, w)
	a = m.M
	if gD == -1 {
		goto S
	}
	goto bA
aq:
	en = i
	eo = 288
	ep = d
	eq = h
	er = b
	es = e
	et = f
	goto aN
B:
	l = 288
	n = d
	o = h
	p = b
	q = e
	goto a
bB:
	dU = m.Env.PyErr_Occurred(m)
	a = m.M
	if dU == 0 {
		goto bE
	}
	gG = m.G22
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = m.Env.PyErr_GivenExceptionMatches(m, dU, gH)
	a = m.M
	if gI == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bE:
	dV = Fn6752(m, bI)
	a = m.M
	if dV == 0 {
		goto B
	}
	i = dV
	goto ao
bC:
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY == 0 {
		goto bF
	}
	gL = m.G22
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = m.Env.PyErr_GivenExceptionMatches(m, dY, gM)
	a = m.M
	if gN == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	dZ = Fn6752(m, bJ)
	a = m.M
	if dZ == 0 {
		goto aq
	}
	k = dZ
	goto ap
bD:
	gO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(gO)+64))
	if d2 == 0 {
		goto bG
	}
	gP = m.G1
	gQ = m.Env.Py_EnterRecursiveCall(m, gP+12782)
	a = m.M
	if gQ == 0 {
		goto bH
	}
	O = z
	P = d0
	E = i
	Q = k
	R = aJ
	S = 0
	T = d
	U = h
	V = b
	W = e
	X = f
	goto b
ar:
	d6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d6 {
		goto as
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d7
	if d7 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
as:
	d8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d8 {
		goto at
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d9
	if d9 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
at:
	gV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gW = m.G12
	if gV == gW {
		goto bI
	}
	ee = c + 68
	as = 0
	aL = i
	ef = -2147483646
bJ:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aK
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = as
	eg = Fn6749(m, aL, ee, ef)
	a = m.M
	if as == 0 {
		goto C
	}
	eh = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eh {
		goto C
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ei
	if ei != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
C:
	ej = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ej {
		goto au
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ek
	if ek != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
au:
	el = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < el {
		goto av
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = em
	if em != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
av:
	if eg != 0 {
		a5 = eg
		a6 = c
		a7 = d
		a8 = h
		a9 = b
		ba = e
		bb = f
		goto u
	}
	goto B
bG:
	d4 = 0
	d5 = m.Env.PyObject_Call(m, k, z, d4)
	a = m.M
	if d5 != 0 {
		aK = d5
		goto ar
	}
	O = z
	P = d4
	E = i
	Q = k
	R = aJ
	S = 0
	T = d
	U = h
	V = b
	W = e
	X = f
	goto b
bH:
	bK = 0
	d3 = m.T0[d2].(func(*base.Module, int32, int32, int32) int32)(m, k, z, bK)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if d3 != 0 {
		aK = d3
		goto ar
	}
	gR = m.Env.PyErr_Occurred(m)
	a = m.M
	if gR != 0 {
		O = z
		P = bK
		E = i
		Q = k
		R = aJ
		S = 0
		T = d
		U = h
		V = b
		W = e
		X = f
		goto b
	}
	gS = m.G1
	gT = m.G20
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	m.Env.PyErr_SetString(m, gU, gS+51519)
	a = m.M
	O = z
	P = bK
	E = i
	Q = k
	R = aJ
	S = 0
	T = d
	U = h
	V = b
	W = e
	X = f
	goto b
bI:
	bL = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < ea {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = ea + 1
bK:
	eb = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < eb {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = eb + 1
bL:
	ec = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ec {
		goto aw
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ed
	if ed != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aw:
	ee = c + 64
	as = bM
	aL = bL
	ef = 3
	goto bJ
}
func Fn9012(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dV = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dV
	f6 = *(*int64)(unsafe.Add(a, uint32(aY)+uint32(_consts[311])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ad + 76378
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad + 27635
	dY = m.G15
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_Format(m, dZ, ad+124861, b)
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
	Fn8765(m, dT+76338, 1213, dT+3787)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aq + 76378
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aq + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aq + 27635
	f3 = m.G15
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = m.Env.PyErr_Format(m, f4, aq+124861, b+32)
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
	Fn8765(m, a9+76338, 1220, a9+3787)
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
	d2 = Fn8903(m, l3, aZ, b+64, b+56, l2, ac, d1+76378)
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
	dX = Fn8903(m, l3, aZ, b+64, b+56, l2, ac, dW+76378)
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
	d8 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[312])))
	d9 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[313])))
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
	Fn8765(m, dk+76338, K, dk+3787)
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
	Fn8765(m, dw+76338, j, dw+3787)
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
	m.Env.PyErr_SetString(m, f1, fZ+51519)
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
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[314])))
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
	bf = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[314])))
	if be == ed {
		goto aG
	}
	ef = m.G35
	if be != ef {
		goto aH
	}
aG:
	eg = Fn8924(m, B, bf)
	a = m.M
	T = eg
aI:
	if T == 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[315])))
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
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[316])))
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
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[317])))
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
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[318])))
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
	bq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[319])))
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
	m.Env.PyErr_SetString(m, e3, e1+51519)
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
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[320])))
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
	bW = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[320])))
	if bV == eJ {
		goto aX
	}
	eL = m.G35
	if bV != eL {
		goto aY
	}
aX:
	eM = Fn8924(m, B, bW)
	a = m.M
	V = eM
aZ:
	if V == 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	eO = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[315])))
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
	bs = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[321])))
	eu = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(eu)+64))
	if bt == 0 {
		goto a1
	}
	ev = m.G1
	ew = m.Env.Py_EnterRecursiveCall(m, ev+12782)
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
	bC = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[319])))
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
	bE = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[322])))
	eD = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(eD)+64))
	if bF == 0 {
		goto a6
	}
	eE = m.G1
	eF = m.Env.Py_EnterRecursiveCall(m, eE+12782)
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
	b9 = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[319])))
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
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[318])))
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
	cb = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[322])))
	eX = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(eX)+64))
	if cc == 0 {
		goto aU
	}
	eY = m.G1
	eZ = m.Env.Py_EnterRecursiveCall(m, eY+12782)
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
	fn = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[323])))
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
	Y = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[324])))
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
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[317])))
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
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[316])))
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
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[325])))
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
	c3 = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[326])))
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
	cO = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[319])))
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
	cQ = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[327])))
	fI = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(fI)+64))
	if cR == 0 {
		goto bx
	}
	fJ = m.G1
	fK = m.Env.Py_EnterRecursiveCall(m, fJ+12782)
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
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[328])))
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
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[329])))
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
	c5 = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[313])))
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
func Fn9602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eh, b, V, ei, aM, aN, bt, aO, bu, aP, bv, aQ, bw, aR, bx, aS int32
	var by, aT, bz, aU, bA, ej, ek, bB, el, bC, em, bD, s, bE, en, bF int32
	var eo, bG, t, bH, ep, bI, eq, bJ, u, er, aV, es, aW, et, aX, eu int32
	var aY, ev, I, ak, bK, bL, al, bM, bN, bO, am, bP, aZ, a0, a1, a2 int32
	var bQ, a3, bR, a4, bS, a5, bT, a6, bU, ew, bV, ex, bW, a7, ey, bX int32
	var ez, bY, a8, eA, bZ, eB, b0, W, eC, b1, b2, eD, eE, eF, i, e int32
	var j, a9, eG, eH, eI, eJ, b3, eK, eL, b4, eM, J, b5, eN, eO, d int32
	var X, b6, b7, ba, eP, eQ, b8, eR, K, b9, eS, eT, c, Y, ca, cb int32
	var cc, eU, eV, Z, aa, cd, ce, bb, bc, cf, cg, an, n, ao, v, ch int32
	var f, ci, cj, ck, cl, eW, eX, eY, eZ, cm, cn, e0, co, e1, bd, e2 int32
	var ab, cp, cq, e3, e4, e5, cr, e6, be, e7, ac, cs, ct, e8, e9, fa int32
	var cu, k, fb, fc, bf, bg, cv, cw, cx, cy, L, cz, w, cA, fd, x int32
	var cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, bh, g, cM, fe, ff int32
	var ad, ae, cN, cO, bi, bj, cP, cQ, o, y, ap, aq, p, cR, cS, cT int32
	var cU, cV, bk, fg, fh, fi, fj, cW, cX, cY, cZ, c0, l, c1, af, h int32
	var fk, fl, bl, bm, c2, c3, c4, c5, z, c6, c7, N, fm, A, c8, c9 int32
	var da, db, dc, dd, de, df, dg, dh, di, dj, ar, dk, dl, dm, dn, bn int32
	var bo, bp, bq, br, bs, O, P, Q, R, S, T, do, dp, as, B, C int32
	var D, E, dq, dr, ds, dt, du, dv, dw, dx, dy, F, G, H, dz, dA int32
	var at, dB, dC, dD, ag, q, r, ah, dE, dF, dG, dH, dI, dJ, U, au int32
	var dK, dL, av, dM, dN, aw, dO, dP, ax, dQ, dR, ay, dS, dT, az, dU int32
	var dV, aA, dW, dX, aB, dY, dZ, ai, aC, fn, fo, fp, aD, d0, d1, aE int32
	var d2, d3, aF, d4, d5, aG, d6, d7, aH, d8, d9, aI, ea, eb, aJ, ec int32
	var ed, aK, ee, ef, eg, aj int32
	var aL, fq, fr, fs, ft int64
	_, _, _ = eC, eF, fp
	eh = m.G0
	b = eh - 144
	m.G0 = b
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	V = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ei
	fq = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[331])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[332])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[333])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[334])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ft
	if l3 == 0 {
		goto M
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aM < 0 {
		goto h
	}
	if aM == 0 {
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
		goto Q
	case 4:
		goto R
	case 5:
		goto S
	case 6:
		goto T
	case 7:
		goto U
	case 8:
		goto au
	default:
	}
av:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 38884
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W + 27635
	eC = base.B2i32(l2 < 5)
	if l2 < 5 {
		goto aw
	}
	b1 = W + 6745
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b1
	if l2 < 5 {
		goto ay
	}
	b2 = 8
az:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b2
	eD = m.G15
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_Format(m, eE, W+124861, b)
	a = m.M
e:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aE == 0 {
		goto i
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < d2 {
		goto i
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = d3
	if d3 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
i:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aF == 0 {
		goto j
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < d4 {
		goto j
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = d5
	if d5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
j:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aG == 0 {
		goto k
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d6 {
		goto k
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = d7
	if d7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
k:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aH == 0 {
		goto l
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < d8 {
		goto l
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = d9
	if d9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
l:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aI == 0 {
		goto m
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ea {
		goto m
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eb
	if eb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
m:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aJ == 0 {
		goto n
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ec {
		goto n
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ed
	if ed != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
n:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aK == 0 {
		goto o
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ee {
		goto o
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ef
	if ef != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
o:
	eg = m.G1
	Fn9498(m, eg+38850, 22, eg+2696)
	a = m.M
	aj = 0
f:
	m.G0 = b + 144
	return aj
h:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aD == 0 {
		goto e
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < d0 {
		goto e
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = d1
	if d1 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aC + 38884
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aC + 27635
	fn = m.G15
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = m.Env.PyErr_Format(m, fo, aC+124861, b+32)
	a = m.M
	goto h
a:
	a9 = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(b)+80))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+76))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	eK = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[336])))
	b4 = 1
	eM = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[337])))
	J = Fn9490(m, eL, b+96, b4, eM, b4)
	a = m.M
	if J != 0 {
		goto aA
	}
	b5 = m.G1
	Fn9498(m, b5+38850, 37, b5+2696)
	a = m.M
	U = 0
V:
	au = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if au == 0 {
		goto p
	}
	dK = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dK {
		goto p
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dL
	if dL != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
p:
	av = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if av == 0 {
		goto q
	}
	dM = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dM {
		goto q
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dN
	if dN != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
q:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aw == 0 {
		goto r
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dO {
		goto r
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dP
	if dP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
r:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ax == 0 {
		goto s
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dQ {
		goto s
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dR
	if dR != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
s:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ay == 0 {
		goto t
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dS {
		goto t
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dT
	if dT != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
t:
	az = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if az == 0 {
		goto u
	}
	dU = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dU {
		goto u
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dV
	if dV != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
u:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aA == 0 {
		goto v
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dW {
		goto v
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dX
	if dX != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
v:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aB == 0 {
		aj = U
		goto f
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dY {
		aj = U
		goto f
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dZ
	if dZ != 0 {
		aj = U
		goto f
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	aj = U
	goto f
M:
	I = 0
	switch l2 + -5 {
	case 0:
		aZ = I
		a0 = I
		a1 = I
		goto W
	case 1:
		bN = I
		bO = I
		goto X
	case 2:
		bL = I
		goto Y
	case 3:
		goto aB
	default:
		goto av
	}
N:
	ej = m.G1
	ek = Fn9603(m, l3, l1+l2<<2, b+96, b+64, l2, aM, ej+38884)
	a = m.M
	if ek < 0 {
		goto h
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bB != 0 {
		s = bB
		goto aC
	}
	el = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < bC {
		goto aD
	}
	em = m.G5
	*(*int32)(unsafe.Add(a, uint32(em))) = bC + 1
aD:
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bD
	s = bD
aC:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bE != 0 {
		t = bE
		goto aE
	}
	en = m.G5
	bF = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < bF {
		goto aF
	}
	eo = m.G5
	*(*int32)(unsafe.Add(a, uint32(eo))) = bF + 1
aF:
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bG
	t = bG
aE:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bH != 0 {
		u = bH
		goto aG
	}
	ep = m.G18
	bI = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < bI {
		goto aH
	}
	eq = m.G18
	*(*int32)(unsafe.Add(a, uint32(eq))) = bI + 1
aH:
	bJ = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bJ
	u = bJ
aG:
	if 4 < uint32(l2) {
		i = s
		e = t
		j = u
		goto a
	}
	er = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if er != 0 {
		goto aI
	}
	ai = l2
	goto c
O:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bA {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bA + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aU
	goto N
P:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bz {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bz + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	goto O
Q:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	by = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < by {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = by + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	goto P
R:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bx {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bx + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aR
	goto Q
S:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bw {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bw + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aQ
	goto R
T:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bv = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bv {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bv + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aP
	goto S
U:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bu {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bu + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aO
	goto T
au:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bt = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bt {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bt + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aN
	goto U
aI:
	aV = l2 + 1
	if aV == 5 {
		i = s
		e = t
		j = u
		goto a
	}
	es = *(*int32)(unsafe.Add(a, uint32(b+64+aV<<2)))
	if es == 0 {
		ai = aV
		goto c
	}
	aW = l2 + 2
	if aW == 5 {
		i = s
		e = t
		j = u
		goto a
	}
	et = *(*int32)(unsafe.Add(a, uint32(b+64+aW<<2)))
	if et == 0 {
		ai = aW
		goto c
	}
	aX = l2 + 3
	if aX == 5 {
		i = s
		e = t
		j = u
		goto a
	}
	eu = *(*int32)(unsafe.Add(a, uint32(b+64+aX<<2)))
	if eu == 0 {
		ai = aX
		goto c
	}
	aY = l2 + 4
	if aY == 5 {
		i = s
		e = t
		j = u
		goto a
	}
	ev = *(*int32)(unsafe.Add(a, uint32(b+64+aY<<2)))
	if ev == 0 {
		ai = aY
		goto c
	}
	i = s
	e = t
	j = u
	goto a
W:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bQ {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bQ + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bR {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bR + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bS {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bS + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bT {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bT + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bU {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bU + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a6
	if aZ != 0 {
		a7 = aZ
		goto aW
	}
	ew = m.G5
	bV = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < bV {
		goto aX
	}
	ex = m.G5
	*(*int32)(unsafe.Add(a, uint32(ex))) = bV + 1
aX:
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bW
	a7 = bW
aW:
	if a0 != 0 {
		a8 = a0
		goto aY
	}
	ey = m.G5
	bX = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < bX {
		goto aZ
	}
	ez = m.G5
	*(*int32)(unsafe.Add(a, uint32(ez))) = bX + 1
aZ:
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bY
	a8 = bY
aY:
	if a1 != 0 {
		i = a7
		e = a8
		j = a1
		goto a
	}
	eA = m.G18
	bZ = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < bZ {
		goto a0
	}
	eB = m.G18
	*(*int32)(unsafe.Add(a, uint32(eB))) = bZ + 1
a0:
	b0 = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b0
	i = a7
	e = a8
	j = b0
	goto a
X:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bP {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bP + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = am
	aZ = am
	a0 = bN
	a1 = bO
	goto W
Y:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bM = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bM {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bM + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = al
	bN = al
	bO = bL
	goto X
aB:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bK = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bK {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bK + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ak
	bL = ak
	goto Y
aw:
	b1 = W + 7219
	goto ax
ay:
	b2 = 5
	goto az
aA:
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[335])))
	d = Fn9491(m, J, eO)
	a = m.M
	if d != 0 {
		goto a4
	}
	dA = 37
	at = J
a5:
	dB = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dB {
		goto Z
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dC
	if dC != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
Z:
	dD = m.G1
	Fn9498(m, dD+38850, dA, dD+2696)
	a = m.M
	ag = 0
	if d == ag {
		U = ag
		goto V
	}
	q = ag
	r = ag
	ah = ag
g:
	dE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dE {
		goto aa
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dF
	if dF != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aa:
	if q == 0 {
		goto w
	}
	dG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dG {
		goto w
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dH
	if dH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
w:
	if r == 0 {
		goto x
	}
	dI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dI {
		goto x
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dJ
	if dJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
x:
	U = ah
	goto V
a4:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = X + 1
	if X == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	b6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b6 {
		goto ab
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b7
	if b7 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ab:
	ba = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[339])))
	b8 = 1
	eR = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[340])))
	K = Fn9490(m, eQ, b+96, b8, eR, b8)
	a = m.M
	if K != 0 {
		goto a6
	}
	b9 = 0
	F = b9
	G = 38
	H = b9
b:
	dz = m.G1
	Fn9498(m, dz+38850, G, dz+2696)
	a = m.M
	q = F
	r = H
	ah = 0
	goto g
a6:
	eS = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[338])))
	c = Fn9491(m, K, eT)
	a = m.M
	if c == 0 {
		dA = 38
		at = K
		goto a5
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
	if Y == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	ca = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ca {
		goto ac
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cb
	if cb != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ac:
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cc {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cc + 1
a7:
	eU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eV = m.G12
	if eU == eV {
		goto a8
	}
	an = b + 100
	n = 0
	ao = -2147483648
	v = c
A:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = n
	f = Fn9493(m, v, an, ao)
	a = m.M
	if n == ch {
		goto B
	}
	ci = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ci {
		goto B
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cj
	if cj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	ck = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ck {
		goto ad
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cl
	if cl != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ad:
	if f != 0 {
		goto a9
	}
	F = c
	G = 40
	H = 0
	goto b
a8:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cd {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cd + 1
ba:
	ce = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ce {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ce + 1
bb:
	bb = 1
	bc = b + 96
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cf {
		an = bc
		n = aa
		ao = bb
		v = Z
		goto A
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cg
	if cg != 0 {
		an = bc
		n = aa
		ao = bb
		v = Z
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	an = bc
	n = aa
	ao = bb
	v = Z
	goto A
a9:
	eW = m.G18
	if f == eW {
		goto ae
	}
	eX = m.G17
	if f == eX {
		goto ae
	}
	eY = m.G5
	if f != eY {
		goto bc
	}
ae:
	eZ = m.G18
	cn = base.B2i32(f == eZ)
bd:
	e0 = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[341])))
	if cn == 0 {
		goto be
	}
	e1 = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[344])))
	e2 = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, co, bd, e2)
	a = m.M
	if ab == 0 {
		goto bf
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cp {
		g = ab
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cp + 1
	g = ab
af:
	cM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cM {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cM + 1
bg:
	fe = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ff = m.G12
	if fe == ff {
		goto bh
	}
	o = 0
	y = d
	ap = b + 100
	aq = -2147483646
C:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = o
	p = Fn9493(m, y, ap, aq)
	a = m.M
	if o == 0 {
		goto D
	}
	cR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cR {
		goto D
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cS
	if cS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
D:
	cT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cT {
		goto ag
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cU
	if cU != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ag:
	cV = 0
	if p != 0 {
		goto bi
	}
	bk = 0
	O = 45
	P = bk
	Q = cV
	R = bk
	S = g
	T = bk
E:
	do = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < do {
		as = O
		B = P
		C = Q
		D = R
		E = T
		goto F
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dp
	if dp != 0 {
		as = O
		B = P
		C = Q
		D = R
		E = T
		goto F
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	as = O
	B = P
	C = Q
	D = R
	E = T
F:
	if C == 0 {
		goto G
	}
	dq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dq {
		goto G
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dr
	if dr != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
G:
	if E == 0 {
		goto H
	}
	ds = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ds {
		goto H
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dt
	if dt != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
H:
	if B == 0 {
		goto I
	}
	du = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < du {
		goto I
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dv
	if dv != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
I:
	if D == 0 {
		goto J
	}
	dw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dw {
		goto J
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dx
	if dx != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
J:
	dy = m.G1
	Fn9498(m, dy+38850, as, dy+2696)
	a = m.M
	q = c
	r = f
	ah = 0
	goto g
bc:
	cm = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= cm {
		cn = cm
		goto bd
	}
	F = c
	G = 41
	H = f
	goto b
ah:
	if br == 0 {
		as = bn
		B = bo
		C = bp
		D = bq
		E = bs
		goto F
	}
	O = bn
	P = bo
	Q = bp
	R = bq
	S = br
	T = bs
	goto E
be:
	e6 = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[342])))
	e7 = *(*int32)(unsafe.Add(a, uint32(be)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, co, be, e7)
	a = m.M
	if ac == 0 {
		goto bj
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cs {
		k = ac
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cs + 1
	k = ac
ai:
	fb = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fc = m.G12
	if fb == fc {
		goto bk
	}
	L = k
	cz = b + 96 | 4
	w = 0
	cA = -2147483646
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = w
	fd = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[343])))
	if x == 0 {
		cK = L
		cL = w
		goto bm
	}
	cB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cB {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cB + 1
bn:
	cC = m.Env.PyObject_Vectorcall(m, L, cz, cA, x)
	a = m.M
	if w == 0 {
		goto K
	}
	cD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cD {
		goto K
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cE
	if cE != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
K:
	cF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cF {
		goto aj
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cG
	if cG != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aj:
	cH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cH {
		goto ak
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cI
	if cI != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ak:
	if cC != 0 {
		q = c
		r = f
		ah = cC
		goto g
	}
	cJ = 0
	cK = cJ
	cL = cJ
bm:
	bh = 0
	bn = 53
	bo = cK
	bp = bh
	bq = bh
	br = cL
	bs = bh
	goto ah
bf:
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto al
	}
	e3 = m.G22
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = m.Env.PyErr_GivenExceptionMatches(m, cq, e4)
	a = m.M
	if e5 != 0 {
		goto bo
	}
	F = c
	G = 42
	H = f
	goto b
al:
	cr = Fn9501(m, bd)
	a = m.M
	if cr != 0 {
		g = cr
		goto af
	}
	F = c
	G = 42
	H = f
	goto b
bo:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto al
bj:
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct == 0 {
		goto am
	}
	e8 = m.G22
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.Env.PyErr_GivenExceptionMatches(m, ct, e9)
	a = m.M
	if fa != 0 {
		goto bp
	}
	F = c
	G = 53
	H = f
	goto b
am:
	cu = Fn9501(m, be)
	a = m.M
	if cu != 0 {
		k = cu
		goto ai
	}
	F = c
	G = 53
	H = f
	goto b
bp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
bk:
	bf = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cv {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cv + 1
bq:
	cw = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cw {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cw + 1
br:
	cx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cx {
		goto an
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cy
	if cy != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
an:
	L = bf
	cz = b + 96
	w = bg
	cA = 3
	goto bl
bh:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cN {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cN + 1
bs:
	cO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cO {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cO + 1
bt:
	bi = 3
	bj = b + 96
	cP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cP {
		o = ae
		y = ad
		ap = bj
		aq = bi
		goto C
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cQ
	if cQ != 0 {
		o = ae
		y = ad
		ap = bj
		aq = bi
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = ae
	y = ad
	ap = bj
	aq = bi
	goto C
bi:
	fg = m.G18
	if e == fg {
		goto ao
	}
	fh = m.G17
	if e == fh {
		goto ao
	}
	fi = m.G5
	if e != fi {
		goto bu
	}
ao:
	fj = m.G18
	cZ = base.B2i32(e == fj)
bv:
	if cZ == 0 {
		goto bw
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c0 {
		h = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = c0 + 1
	h = e
d:
	fk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fl = m.G12
	if fk == fl {
		goto bx
	}
	z = 0
	c6 = -2147483641
	c7 = b + 96 | 4
	N = g
by:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eJ
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	fm = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[343])))
	if A != 0 {
		goto bz
	}
	dk = z
	dl = h
	dm = N
	dn = p
bA:
	bn = 42
	bo = 0
	bp = dk
	bq = dl
	br = dm
	bs = dn
	goto ah
bu:
	cW = 0
	cX = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if cW <= cX {
		cZ = cX
		goto bv
	}
	cY = 0
	O = 49
	P = cY
	Q = cY
	R = cW
	S = g
	T = p
	goto E
bw:
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		c1 = 0
		O = 49
		P = c1
		Q = cV
		R = c1
		S = g
		T = p
		goto E
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		h = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = af + 1
	if af == 1073741823 {
		h = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	if af != 0 {
		h = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	h = l
	goto d
bx:
	bl = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < c2 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = c2 + 1
bB:
	c3 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < c3 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = c3 + 1
bC:
	c4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c4 {
		goto ap
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c5
	if c5 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ap:
	z = bm
	c6 = 8
	c7 = b + 96
	N = bl
	goto by
bz:
	c8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c8 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = c8 + 1
bD:
	c9 = m.Env.PyObject_Vectorcall(m, N, c7, c6, A)
	a = m.M
	if z == 0 {
		goto L
	}
	da = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < da {
		goto L
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = db
	if db != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
L:
	dc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dc {
		goto aq
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dd
	if dd != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aq:
	de = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < de {
		goto ar
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = df
	if df != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ar:
	dg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dg {
		goto as
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dh
	if dh != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
as:
	di = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < di {
		goto at
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dj
	if dj != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
at:
	if c9 != 0 {
		q = c
		r = f
		ah = c9
		goto g
	}
	ar = 0
	dk = ar
	dl = ar
	dm = ar
	dn = ar
	goto bA
}
func Fn10761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dJ = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dJ
	ff = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[346])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 16463
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X + 27635
	dM = m.G15
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = m.Env.PyErr_Format(m, dN, X+124861, b)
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
	Fn10601(m, dH+16439, 370, dH+2275)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aq + 16463
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aq + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aq + 27635
	fc = m.G15
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_Format(m, fd, aq+124861, b+32)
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
	dW = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[347])))
	aC = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[348])))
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
	d4 = Fn10598(m, O, bb, bc, bd)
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
	bj = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[349])))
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
	bo = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[350])))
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
	ab = Fn10598(m, P, bx, by, aG)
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
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[351])))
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
	Fn10601(m, cW+16439, H, cW+2275)
	a = m.M
	Fn10736(m, Q, b+92, b+88, b+84)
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
	Fn10606(m, fb, I, J, K)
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
	Fn10601(m, dy+16439, 371, dy+2275)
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
	dQ = Fn10720(m, l3, aT, b+72, ay, b+64, l2, W, dP+16463, ay)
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
	dL = Fn10720(m, l3, aT, b+72, av, b+64, l2, W, dK+16463, av)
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
	a6 = Fn10607(m, aC)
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
	cD = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[352])))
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
	eK = m.Env.Py_EnterRecursiveCall(m, eJ+12782)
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
	m.Env.PyErr_SetString(m, eO, eM+51519)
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
	m.Env.PyErr_SetString(m, ek, ei+62604)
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
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[353])))
	j = Fn10590(m, ew)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	y = 380
	if j == 0 {
		T = y
		goto f
	}
	ex = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[354])))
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
	r = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[355])))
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
	Fn10572(m, af)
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
	Fn10638(m, E, S, S)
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
	bX = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[356])))
	eo = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(eo)+64))
	if bY == 0 {
		goto bk
	}
	ep = m.G1
	eq = m.Env.Py_EnterRecursiveCall(m, ep+12782)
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
	m.Env.PyErr_SetString(m, eu, es+51519)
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
	bW = Fn10598(m, em, b+76, -2147483647, aM)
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
	eT = m.Env.Py_EnterRecursiveCall(m, eS+12782)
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
	m.Env.PyErr_SetString(m, eX, eV+51519)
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
	e1 = m.Env.Py_EnterRecursiveCall(m, e0+12782)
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
	m.Env.PyErr_SetString(m, e5, e3+51519)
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
func Fn11841(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b2, eT, b, eU, bm, bn, b3, eV, eW, H, aU, eX, eY, eZ, aV, b4 int32
	var n, aW, bo, e0, e1, e2, y, aX, aY, e3, e4, e5, b5, b6, b7, e6 int32
	var b8, e7, d, am, c, an, b9, ca, cb, cc, e8, e9, I, cd, fa, fb int32
	var e, ao, ce, cf, bp, fc, cg, bq, fd, fe, br, ch, ci, cj, ff, fg int32
	var Z, ap, ck, cl, bs, bt, cm, cn, z, aZ, a0, J, s, co, cp, cq int32
	var cr, cs, fh, fi, fj, fk, ct, cu, cv, cw, cx, cy, cz, fl, fm, aa int32
	var aq, cA, cB, bu, bv, cC, cD, A, a1, a2, K, bw, cE, cF, cG, cH int32
	var cI, fn, cJ, fo, cK, fp, fq, u, cL, fr, cM, fs, cN, ft, fu, B int32
	var cO, cP, cQ, cR, cS, fv, fw, fx, fy, fz, cT, fA, fB, r, cU, cV int32
	var cW, cX, fC, fD, cY, cZ, c0, c1, a3, c2, fE, c3, fF, bx, a4, a5 int32
	var a6, c4, o, a7, ar, c5, q, L, fG, fH, c6, fI, by, c7, bz, c8 int32
	var c9, bA, a8, bB, da, fJ, fK, fL, db, dc, dd, fM, de, fN, df, fO int32
	var fP, v, fQ, dg, fR, dh, fS, fT, p, bC, a9, di, dj, bD, fU, bE int32
	var dk, dl, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, as, f6, N int32
	var bF, dm, dn, f7, f8, f9, do, ab, dp, dq, at, ga, gb, au, dr, ds int32
	var dt, du, dv, dw, dx, t, dy, dz, dA, av, gc, bG, O, gd, dB, bH int32
	var dC, bI, dD, ge, P, Q, R, dE, gf, bJ, gg, aw, dF, dG, gh, gi int32
	var gj, dH, bK, dI, w, dJ, dK, dL, dM, gk, gl, gm, gn, f, dN, dO int32
	var dP, dQ, dR, dS, dT, dU, dV, dW, dX, gp, gq, ac, ad, dY, dZ, bL int32
	var bM, d0, d1, ba, S, ax, bb, ae, d2, d3, gr, d4, d5, bN, bO, gs int32
	var gt, gu, gv, d6, bP, d7, d8, bQ, d9, ea, eb, gw, ec, bR, bS, bT int32
	var bU, bV, bW, ed, ee, bX, bY, bZ, b0, ef, eg, eh, ei, ej, ek, T int32
	var U, af, V, W, X, Y, el, em, ay, az, aA, aB, aC, aD, ag, ah int32
	var ai, aj, ak, al, en, eo, ep, eq, er, es, et, eu, g, h, i, j int32
	var k, l, bc, ev, ew, aE, aF, aG, aH, aI, aJ, aK, ex, ey, b1, ez int32
	var eA, eB, eC, bd, eD, eE, eF, be, bf, bg, bh, bi, bj, bk, aL, aM int32
	var aN, aO, aP, aQ, aR, eG, eH, C, D, E, x, F, G, eI, eJ, eK int32
	var eL, eM, eN, eO, eP, bl, eQ, eR, eS, aS, aT int32
	var gx int64
	_, _, _ = eZ, e5, fz
	b2 = 0
	eT = m.G0
	b = eT - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b2
	eU = m.G1
	gx = *(*int64)(unsafe.Add(a, uint32(eU)+uint32(_consts[357])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gx
	if l3 == b2 {
		goto F
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bm < 0 {
		goto b
	}
	if bm == 0 {
		goto F
	}
	switch l2 {
	case 0:
		goto G
	case 1:
		goto ap
	default:
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	aY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aY + 43681
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aY + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aY + 125320
	e3 = m.G15
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = m.Env.PyErr_Format(m, e4, aY+124861, b+16)
	a = m.M
b:
	eS = m.G1
	Fn11784(m, eS+43664, 72, eS+2958)
	a = m.M
	aS = 0
	aT = b
e:
	m.G0 = aT + 112
	return aS
c:
	if D == 0 {
		goto j
	}
	eI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eI {
		goto j
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eJ
	if eJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	if F == 0 {
		goto k
	}
	eK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eK {
		goto k
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eL
	if eL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	if G == 0 {
		goto l
	}
	eM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eM {
		goto l
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eN
	if eN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	if C == 0 {
		goto m
	}
	eO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eO {
		goto m
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eP
	if eP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	bl = *(*int32)(unsafe.Add(a, uint32(x)+76))
	if bl == 0 {
		aS = E
		aT = x
		goto e
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < eQ {
		aS = E
		aT = x
		goto e
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = eR
	if eR != 0 {
		aS = E
		aT = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	aS = E
	aT = x
	goto e
n:
	eG = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eG {
		C = aL
		D = aM
		E = aN
		x = aO
		F = aP
		G = aR
		goto c
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eH
	if eH != 0 {
		C = aL
		D = aM
		E = aN
		x = aO
		F = aP
		G = aR
		goto c
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	C = aL
	D = aM
	E = aN
	x = aO
	F = aP
	G = aR
	goto c
o:
	if bj == 0 {
		C = be
		D = bf
		E = bg
		x = bh
		F = bi
		G = bk
		goto c
	}
	aL = be
	aM = bf
	aN = bg
	aO = bh
	aP = bi
	aQ = bj
	aR = bk
	goto n
H:
	bd = *(*int32)(unsafe.Add(a, uint32(b1)+100))
	if bd == 0 {
		goto p
	}
	eD = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eD {
		goto p
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = eE
	if eE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
p:
	eF = m.G1
	Fn11784(m, eF+43664, eB, eF+2958)
	a = m.M
	be = ex
	bf = ey
	bg = 0
	bh = b1
	bi = ez
	bj = eA
	bk = eC
	goto o
d:
	ex = aE
	ey = aF
	b1 = aG
	ez = aH
	eA = aI
	eB = aJ
	eC = aK
	goto H
a:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bc == 0 {
		aE = g
		aF = h
		aG = b
		aH = i
		aI = j
		aJ = k
		aK = l
		goto d
	}
	ev = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ev {
		aE = g
		aF = h
		aG = b
		aH = i
		aI = j
		aJ = k
		aK = l
		goto d
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ew
	if ew != 0 {
		aE = g
		aF = h
		aG = b
		aH = i
		aI = j
		aJ = k
		aK = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	aE = g
	aF = h
	aG = b
	aH = i
	aI = j
	aJ = k
	aK = l
	goto d
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	b7 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[358])))
	b8 = 0
	e7 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[359])))
	d = Fn11781(m, y, e7)
	a = m.M
	if d == b8 {
		goto I
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = am + 1
	if am == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	c = Fn11781(m, y, e6)
	a = m.M
	if c == 0 {
		goto I
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = an + 1
	if an == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	b9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b9 {
		goto J
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ca
	if ca != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
J:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cb
	cc = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[361])))
	I = Fn11780(m, e9, b+88, 1)
	a = m.M
	if I != 0 {
		goto as
	}
	cd = 0
	g = cb
	h = c
	i = cd
	j = d
	k = 75
	l = cd
	goto a
at:
	if H == 0 {
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b5 {
		goto b
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b6
	if b6 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto b
s:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aW
	bo = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[362])))
	y = Fn11780(m, e2, b+88, 2)
	a = m.M
	if y != 0 {
		goto ar
	}
	aX = 0
	g = aW
	h = aX
	i = aX
	j = aX
	k = 73
	l = aX
	goto a
F:
	if l2 != 1 {
		goto aq
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	b4 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < b4 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = b4 + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aV
	n = aV
	goto s
G:
	eV = m.G1
	eW = Fn11825(m, l3, l1+l2<<2, b+88, b+76, l2, bm, eV+43681)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if eW < 0 {
		goto at
	}
	if l2 != 0 {
		n = H
		goto s
	}
	if H != 0 {
		n = H
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aU + 43681
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aU + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aU + 125320
	eX = m.G15
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = m.Env.PyErr_Format(m, eY, aU+124861, b+48)
	a = m.M
	goto b
ap:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < b3 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = b3 + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bn
	goto G
K:
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
	g = ep
	h = eq
	i = er
	j = d
	k = es
	l = et
	goto a
f:
	en = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < en {
		g = ag
		h = ah
		i = ai
		j = d
		k = aj
		l = ak
		goto a
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eo
	if eo != 0 {
		g = ag
		h = ah
		i = ai
		j = d
		k = aj
		l = ak
		goto a
	}
	ep = ag
	eq = ah
	er = ai
	es = aj
	et = ak
	eu = al
	goto K
g:
	if aD == 0 {
		g = ay
		h = az
		i = aA
		j = d
		k = aB
		l = aC
		goto a
	}
	ag = ay
	ah = az
	ai = aA
	aj = aB
	ak = aC
	al = aD
	goto f
h:
	el = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < el {
		ay = T
		az = U
		aA = V
		aB = W
		aC = X
		aD = Y
		goto g
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = em
	if em != 0 {
		ay = T
		az = U
		aA = V
		aB = W
		aC = X
		aD = Y
		goto g
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	if Y != 0 {
		ag = T
		ah = U
		ai = V
		aj = W
		ak = X
		al = Y
		goto f
	}
	g = T
	h = U
	i = V
	j = d
	k = W
	l = X
	goto a
L:
	ek = 0
	T = ek
	U = ef
	af = eg
	V = eh
	W = ei
	X = ej
	Y = ek
	goto h
t:
	ef = bX
	eg = bY
	eh = bZ
	ei = b0
	ej = 0
	goto L
I:
	bX = 0
	bY = y
	bZ = b8
	b0 = 73
	goto t
as:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	fa = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[360])))
	e = Fn11781(m, I, fb)
	a = m.M
	if e == 0 {
		bX = c
		bY = I
		bZ = 0
		b0 = 75
		goto t
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ao + 1
	if ao == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	ce = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ce {
		goto M
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cf
	if cf != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
M:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp
	fc = m.Env.PyObject_IsInstance(m, n, e)
	a = m.M
	switch fc + 1 {
	case 0:
		g = bp
		h = c
		i = e
		j = d
		k = 77
		l = bp
		goto a
	case 1:
		goto aw
	default:
	}
	cg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cg {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cg + 1
ax:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bq
	fd = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	br = m.Env.PyObject_VectorcallMethod(m, fe, b+88, int32(-2147483647), bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = br
	ch = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ch {
		goto N
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ci
	if ci != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
N:
	if br != 0 {
		ec = br
		goto O
	}
	g = bq
	h = c
	i = e
	j = d
	k = 78
	l = 0
	goto a
P:
	ag = ed
	ah = c
	ai = e
	aj = ee
	ak = 0
	al = B
	goto f
Q:
	if bT == 0 {
		ay = bS
		az = c
		aA = e
		aB = bU
		aC = bV
		aD = bW
		goto g
	}
	T = bS
	U = c
	af = bT
	V = e
	W = bU
	X = bV
	Y = bW
	goto h
O:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bR
	aL = bR
	aM = c
	aN = ec
	aO = b
	aP = e
	aQ = d
	aR = bR
	goto n
aw:
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cj {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cj + 1
ay:
	ff = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fg = m.G12
	if ff == fg {
		goto az
	}
	z = 0
	aZ = b + 92
	a0 = -2147483647
	J = c
v:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	s = Fn11805(m, J, aZ, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	if z == 0 {
		goto w
	}
	co = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < co {
		goto w
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cp
	if cp != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
w:
	cq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cq {
		goto R
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cr
	if cr != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
R:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cs
	if s != 0 {
		goto aA
	}
	ex = 0
	ey = c
	b1 = b
	ez = e
	eA = d
	eB = 79
	eC = cs
	goto H
az:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ck {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = ck + 1
aB:
	cl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cl {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cl + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Z
	bs = 2
	bt = b + 88
	cm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cm {
		z = ap
		aZ = bt
		a0 = bs
		J = Z
		goto v
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cn
	if cn != 0 {
		z = ap
		aZ = bt
		a0 = bs
		J = Z
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	z = ap
	aZ = bt
	a0 = bs
	J = Z
	goto v
aA:
	fh = m.G18
	if s == fh {
		goto S
	}
	fi = m.G17
	if s == fi {
		goto S
	}
	fj = m.G5
	if s != fj {
		goto aD
	}
S:
	fk = m.G18
	cw = base.B2i32(s == fk)
aE:
	cx = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cx {
		goto T
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cy
	if cy != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
T:
	if cw == 0 {
		goto aF
	}
	cz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cz {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cz + 1
aG:
	fl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fm = m.G12
	if fl == fm {
		goto aH
	}
	A = 0
	a1 = b + 92
	a2 = -2147483647
	K = d
x:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	bw = Fn11805(m, K, a1, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bw
	if A == 0 {
		goto y
	}
	cE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cE {
		goto y
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cF
	if cF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
y:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cH {
		goto U
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cI
	if cI != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
U:
	if bw != 0 {
		ec = bw
		goto O
	}
	g = cG
	h = c
	i = e
	j = d
	k = 80
	l = 0
	goto a
aD:
	ct = 0
	cu = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if ct <= cu {
		cw = cu
		goto aE
	}
	cv = 0
	bS = cv
	bT = s
	bU = 79
	bV = cv
	bW = ct
	goto Q
aF:
	fn = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[364])))
	fo = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(fo)+72))
	if cK == 0 {
		goto aI
	}
	fp = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, n, cJ)
	a = m.M
	u = fp
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	if u != 0 {
		goto aK
	}
	cL = 0
	g = cL
	h = c
	i = e
	j = d
	k = 83
	l = cL
	goto a
aH:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aa
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cA {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cA + 1
aL:
	cB = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cB {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cB + 1
aM:
	bu = 2
	bv = b + 88
	cC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cC {
		A = aa
		a1 = bv
		a2 = bu
		K = aq
		goto x
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cD
	if cD != 0 {
		A = aa
		a1 = bv
		a2 = bu
		K = aq
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	A = aa
	a1 = bv
	a2 = bu
	K = aq
	goto x
aI:
	fq = m.Env.PyObject_GetAttr(m, n, cJ)
	a = m.M
	u = fq
	goto aJ
aK:
	fr = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[365])))
	fs = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(fs)+72))
	if cN == 0 {
		goto aN
	}
	ft = m.T0[cN].(func(*base.Module, int32, int32) int32)(m, u, cM)
	a = m.M
	B = ft
aO:
	if B != 0 {
		goto aP
	}
	bX = c
	bY = u
	bZ = e
	b0 = 83
	goto t
aN:
	fu = m.Env.PyObject_GetAttr(m, u, cM)
	a = m.M
	B = fu
	goto aO
aP:
	cO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cO {
		goto V
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cP
	if cP != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
V:
	cQ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+56))
	if cR == 0 {
		goto aQ
	}
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	if cS != 0 {
		goto aR
	}
aQ:
	fv = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = fv
	fw = m.G1
	fx = m.G15
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = m.Env.PyErr_Format(m, fy, fw+65850, b)
	a = m.M
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cT
	ed = cT
	ee = 83
	goto P
aR:
	fA = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[366])))
	r = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, B, fB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r
	cU = 83
	if r == 0 {
		ed = 0
		ee = cU
		goto P
	}
	cV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cV {
		goto W
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cW
	if cW != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
W:
	cX = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fC = m.G14
	if cX == fC {
		goto aS
	}
	fD = m.G13
	if cX != fD {
		goto aT
	}
aS:
	cY = *(*int32)(unsafe.Add(a, uint32(r)))
	if cY <= 1073741823 {
		goto aU
	}
	o = r
	a7 = 0
	ar = 0
z:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c5
	q = c5
	L = a7
aV:
	if ar != 0 {
		goto aW
	}
	fG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fH = m.G14
	c6 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if fG != fH {
		goto aX
	}
	if c6 <= L {
		goto i
	}
	fI = *(*int32)(unsafe.Add(a, uint32(o)+12))
	by = *(*int32)(unsafe.Add(a, uint32(fI+L<<2)))
	c7 = *(*int32)(unsafe.Add(a, uint32(by)))
	if c7 < 1073741824 {
		c9 = c7
		bA = by
		goto X
	}
	a8 = by
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a8
	t = a8
	dy = L + 1
aY:
	if q == 0 {
		goto A
	}
	dz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dz {
		goto A
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dA
	if dA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	av = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gc = *(*int32)(unsafe.Add(a, uint32(av)+92))
	bG = gc
aZ:
	O = *(*int32)(unsafe.Add(a, uint32(bG)))
	if O == 0 {
		goto a0
	}
	gd = m.G5
	if O != gd {
		goto a1
	}
a0:
	dB = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	if dB != 0 {
		bG = dB
		goto aZ
	}
	bH = 0
	P = bH
	Q = bH
	R = bH
a2:
	dE = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[367])))
	bJ = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[368])))
	gg = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, gf, bJ, gg)
	a = m.M
	if aw == 0 {
		goto a3
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dF {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dF + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	w = aw
a5:
	dJ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+52))
	dL = *(*int32)(unsafe.Add(a, uint32(dJ)+56))
	if dL == 0 {
		goto Z
	}
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	if dM == 0 {
		goto Z
	}
	gk = m.T0[dM].(func(*base.Module, int32, int32) int32)(m, w, t)
	a = m.M
	f = gk
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	if f != 0 {
		goto a6
	}
	bN = w
ab:
	Fn11774(m, bN)
	a = m.M
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bO
	gs = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn11774(m, gs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bO
	gt = m.G36
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = Fn11847(m, av, gu)
	a = m.M
	if gv == bO {
		goto ac
	}
	d6 = m.G1
	Fn11784(m, d6+43664, 85, d6+2958)
	a = m.M
	Fn11848(m, av, b+104, b+108, b+100)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	d7 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < d7 {
		goto ad
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = d8
	if d8 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	d9 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < d9 {
		goto ae
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ea
	if ea != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
ae:
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eb
	gw = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn11774(m, gw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eb
	Fn11849(m, av, Q, P, R)
	a = m.M
	q = t
	L = dy
	goto aV
af:
	if 1073741823 < bx {
		o = a4
		a7 = a5
		ar = a6
		goto z
	}
	c4 = bx + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c4
	if c4 != 0 {
		o = a4
		a7 = a5
		ar = a6
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	o = a4
	a7 = a5
	ar = a6
	goto z
aT:
	c1 = 0
	a3 = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if a3 != 0 {
		goto a7
	}
	c2 = 0
	T = c2
	U = c
	af = r
	V = e
	W = 83
	X = c1
	Y = c2
	goto h
aU:
	cZ = cY + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = cZ
	c0 = 0
	bx = cZ
	a4 = r
	a5 = c0
	a6 = c0
	goto af
a7:
	fE = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(fE)+112))
	if c3 == 0 {
		T = 0
		U = c
		af = r
		V = e
		W = 83
		X = c1
		Y = a3
		goto h
	}
	fF = *(*int32)(unsafe.Add(a, uint32(r)))
	bx = fF
	a4 = a3
	a5 = -1
	a6 = c3
	goto af
ac:
	Fn11849(m, av, Q, P, R)
	a = m.M
	ay = 0
	az = c
	aA = e
	aB = 85
	aC = t
	aD = o
	goto g
i:
	db = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < db {
		goto ag
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dc
	if dc != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ag:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dd
	fM = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[364])))
	fN = *(*int32)(unsafe.Add(a, uint32(n)+4))
	df = *(*int32)(unsafe.Add(a, uint32(fN)+72))
	if df == dd {
		goto a8
	}
	fO = m.T0[df].(func(*base.Module, int32, int32) int32)(m, n, de)
	a = m.M
	v = fO
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	if v != 0 {
		goto ba
	}
	aE = 0
	aF = c
	aG = b
	aH = e
	aI = d
	aJ = 90
	aK = q
	goto d
aW:
	bB = m.T0[ar].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bB
	if bB != 0 {
		t = bB
		dy = L
		goto aY
	}
	da = m.Env.PyErr_Occurred(m)
	a = m.M
	if da == 0 {
		goto i
	}
	fJ = m.G25
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = Fn11842(m, da, fK)
	a = m.M
	if fL != 0 {
		goto bb
	}
	ag = 0
	ah = c
	ai = e
	aj = cU
	ak = q
	al = o
	goto f
X:
	*(*int32)(unsafe.Add(a, uint32(bA))) = c9 + 1
	a8 = bA
	goto Y
aX:
	if c6 <= L {
		goto i
	}
	bz = *(*int32)(unsafe.Add(a, uint32(o+16+L<<2)))
	c8 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < c8 {
		a8 = bz
		goto Y
	}
	c9 = c8
	bA = bz
	goto X
bb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
a8:
	fP = m.Env.PyObject_GetAttr(m, n, de)
	a = m.M
	v = fP
	goto a9
ba:
	fQ = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[369])))
	fR = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(fR)+72))
	if dh == 0 {
		goto bc
	}
	fS = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, v, dg)
	a = m.M
	p = fS
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	bC = 0
	a9 = 90
	if p == bC {
		g = bC
		h = c
		i = e
		j = d
		k = a9
		l = q
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < di {
		goto ah
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dj
	if dj != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ah:
	bD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fU = m.G27
	if bD != fU {
		goto be
	}
	bE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bE {
		dl = bE
		goto bf
	}
	dk = bE + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = dk
	dl = dk
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = p
	N = p
	bF = dl
bg:
	if 1073741823 < bF {
		goto ai
	}
	dm = bF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dm
	if dm != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ai:
	dn = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f8
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N
	f9 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	do = *(*int32)(unsafe.Add(a, uint32(N)+16))
	ab = Fn11843(m, b+88, 3, f9+42, do<<25>>31+int32(uint32(do)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab
	if ab == 0 {
		g = bC
		h = c
		i = e
		j = d
		k = a9
		l = q
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dp {
		goto aj
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dq
	if dq != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aj:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	ga = m.G15
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	au = Fn11805(m, gb, b+84, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at
	dr = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dr {
		goto ak
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ds
	if ds != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ak:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dt
	if au == dt {
		g = at
		h = c
		i = e
		j = d
		k = a9
		l = q
		goto a
	}
	Fn11844(m, au)
	a = m.M
	du = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < du {
		g = at
		h = c
		i = e
		j = d
		k = a9
		l = q
		goto a
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dv
	dw = 0
	dx = 90
	if dv != 0 {
		g = dw
		h = c
		i = e
		j = d
		k = dx
		l = q
		goto a
	}
	ep = dw
	eq = c
	er = e
	es = dx
	et = q
	eu = au
	goto K
bc:
	fT = m.Env.PyObject_GetAttr(m, v, dg)
	a = m.M
	p = fT
	goto bd
be:
	fV = m.G26
	if bD != fV {
		goto bh
	}
	fW = m.G26
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+44))
	fY = m.T0[fX].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	as = fY
al:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = as
	if as != 0 {
		goto bi
	}
	ef = c
	eg = p
	eh = e
	ei = 90
	ej = q
	goto L
bh:
	fZ = m.G10
	if bD == fZ {
		f0 = m.G10
		f1 = *(*int32)(unsafe.Add(a, uint32(f0)+44))
		f2 = m.T0[f1].(func(*base.Module, int32) int32)(m, p)
		a = m.M
		as = f2
		goto al
	}
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[372])))
	f5 = m.Env.PyObject_Format(m, p, f4)
	a = m.M
	as = f5
	goto al
bi:
	f6 = *(*int32)(unsafe.Add(a, uint32(p)))
	N = as
	bF = f6
	goto bg
a1:
	dC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dC {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = dC + 1
bj:
	bI = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < dD {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = dD + 1
bk:
	ge = m.Env.PyException_GetTraceback(m, O)
	a = m.M
	P = O
	Q = bI
	R = ge
	goto a2
a3:
	dG = m.Env.PyErr_Occurred(m)
	a = m.M
	if dG == 0 {
		goto am
	}
	gh = m.G22
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = m.Env.PyErr_GivenExceptionMatches(m, dG, gi)
	a = m.M
	if gj != 0 {
		goto bl
	}
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dH
	bN = dH
	goto ab
am:
	bK = Fn11790(m, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bK
	dI = 0
	if bK == dI {
		bN = dI
		goto ab
	}
	w = bK
	goto a5
bl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
Z:
	if dK == 0 {
		goto bm
	}
	gl = *(*int32)(unsafe.Add(a, uint32(dK)+12))
	if gl != 0 {
		gm = Fn11845(m, w, t)
		a = m.M
		f = gm
		goto aa
	}
bm:
	gn = Fn11846(m, w, t)
	a = m.M
	f = gn
	goto aa
a6:
	dN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dN {
		goto an
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dO
	if dO != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
an:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dP
	if Q == dP {
		goto B
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dQ {
		goto B
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dR
	if dR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
B:
	if P == 0 {
		goto C
	}
	dS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dS {
		goto C
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dT
	if dT != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
C:
	if R == 0 {
		goto D
	}
	dU = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dU {
		goto D
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dV
	if dV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
D:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dX {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dX + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	gp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gq = m.G12
	if gp != gq {
		ba = -2147483647
		S = f
		ax = dW
		bb = b + 92
		goto E
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dY = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dY {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = dY + 1
bo:
	dZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dZ {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = dZ + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ad
	bL = 2
	bM = b + 88
	d0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d0 {
		ba = bL
		S = ad
		ax = ac
		bb = bM
		goto E
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d1
	if d1 != 0 {
		ba = bL
		S = ad
		ax = ac
		bb = bM
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ba = bL
	S = ad
	ax = ac
	bb = bM
E:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ax
	ae = Fn11805(m, S, bb, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	Fn11774(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	d2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < d2 {
		goto ao
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d3
	if d3 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if ae == 0 {
		gr = *(*int32)(unsafe.Add(a, uint32(b)+108))
		bS = f
		bT = gr
		bU = 88
		bV = t
		bW = o
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	d4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d4 {
		be = f
		bf = c
		bg = ae
		bh = b
		bi = e
		bj = d
		bk = t
		goto o
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d5
	if d5 != 0 {
		be = f
		bf = c
		bg = ae
		bh = b
		bi = e
		bj = d
		bk = t
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	if d != 0 {
		aL = f
		aM = c
		aN = ae
		aO = b
		aP = e
		aQ = d
		aR = t
		goto n
	}
	C = f
	D = c
	E = ae
	x = b
	F = e
	G = t
	goto c
	goto ac
}
