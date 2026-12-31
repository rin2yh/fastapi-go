//go:build !arm64 && !amd64

package p87

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p86"
	"unsafe"
)

func Fn1116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dB, b, a7, dC, aa, a8, az, a9, aA, ba, aB, dD, dE, aC, bb, aD int32
	var bc, ab, dF, dG, dH, aE, dI, dJ, bd, aF, aG, be, dK, bf, bg, aH int32
	var B, C, dL, dM, dN, dO, bh, ac, bi, dP, bj, dQ, aI, dR, I, bk int32
	var bl, dS, dT, dU, bm, l, dV, dW, aJ, aK, bn, bo, bp, bq, br, J int32
	var D, bs, bt, d, bu, bv, bw, bx, by, c, e, dX, dY, dZ, d0, bz int32
	var bA, bB, E, aL, bC, bD, bE, bF, x, bG, d1, aM, d2, K, bH, bI int32
	var d3, d4, d5, bJ, y, bK, bL, bM, bN, bO, bP, d6, bQ, d7, aN, d8 int32
	var L, bR, bS, d9, ea, eb, bT, ec, aO, ed, N, bU, bV, ee, ef, eg int32
	var bW, ad, bX, bY, n, eh, ei, aP, aQ, bZ, b0, b1, b2, F, b3, O int32
	var b4, f, b5, b6, b7, b8, b9, ej, ek, ca, cb, ae, cc, el, cd, aR int32
	var ce, cf, P, em, en, eo, ep, aS, cg, ch, ci, eq, er, es, af, cj int32
	var aT, ck, cl, aU, cm, Q, R, cn, co, h, cp, cq, et, aV, t, S int32
	var cr, eu, ev, cs, ct, cu, cv, cw, j, g, cx, cy, cz, cA, ew, ex int32
	var cB, ag, cC, ey, ez, eA, eB, cD, ah, cE, cF, cG, cH, cI, cJ, eC int32
	var cK, cL, eD, eE, eF, k, aW, T, eG, eH, aX, aY, cM, cN, cO, cP int32
	var G, cQ, U, cR, eI, eJ, i, cS, cT, cU, cV, cW, cX, eK, eL, cY int32
	var ai, cZ, eM, c0, eN, eO, eP, c1, aj, c2, c3, c4, c5, c6, c7, c8 int32
	var eQ, eR, eS, eT, eU, eV, eW, ak, c9, da, db, o, p, q, dc, aZ int32
	var a0, a1, a2, al, a3, a4, a5, a6, dd, de, am, an, ao, ap, df, dg int32
	var V, W, X, u, v, w, dh, di, r, s, dj, dk, z, dl, aq, ar int32
	var H, dm, dn, do, dp, as, at, dq, dr, A, au, ds, dt, av, du, dv int32
	var Y, aw, eX, eY, eZ, ax, dw, dx, ay, dy, dz, dA, Z int32
	var e0 int64
	_, _, _, _, _, _ = dH, ep, es, eF, eU, eZ
	dB = m.G0
	b = dB - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	a7 = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dC
	e0 = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e0
	if l3 == 0 {
		goto z
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto g
	}
	if aa == 0 {
		goto z
	}
	a8 = l1 + l2<<2
	switch l2 {
	case 0:
		goto am
	case 1:
		goto A
	case 2:
		goto an
	default:
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab + 4739
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab + 29262
	dF = m.G16
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_Format(m, dG, ab+106450, b+64)
	a = m.M
h:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ay == 0 {
		goto n
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dy {
		goto n
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dz
	if dz != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
n:
	dA = m.G1
	Fn780(m, dA+4712, 1863, dA+2244)
	a = m.M
	Z = 0
i:
	m.G0 = b + 144
	return Z
g:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ax == 0 {
		goto h
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dw {
		goto h
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dx
	if dx != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 2
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aw + 4739
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aw + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw + 29262
	eX = m.G16
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = m.Env.PyErr_Format(m, eY, aw+106450, b+96)
	a = m.M
	goto g
ap:
	Y = B + 2
	goto f
aq:
	Y = B + 3
	goto f
j:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bi = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bi {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bi + 1
ar:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bj = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[2])))
	aI = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[3])))
	dR = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dQ, aI, dR)
	a = m.M
	if I == 0 {
		goto as
	}
	bk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bk {
		l = I
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bk + 1
	l = I
B:
	dV = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dW = m.G32
	if dV == dW {
		goto at
	}
	br = b + 132
	J = l
	D = 0
	bs = -2147483648
au:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = D
	d = Fn772(m, J, br, bs)
	a = m.M
	if D == bt {
		goto o
	}
	bu = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bu {
		goto o
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bv
	if bv != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
o:
	bw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bw {
		goto C
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bx
	if bx != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
C:
	if d == 0 {
		goto p
	}
	by = b + 132
	c = ac
	e = 0
a:
	dX = m.G26
	if c == dX {
		goto D
	}
	dY = m.G14
	if c == dY {
		goto D
	}
	dZ = m.G5
	if c != dZ {
		goto av
	}
D:
	d0 = m.G26
	bA = base.B2i32(c == d0)
aw:
	if bA == 0 {
		goto E
	}
	bB = 0
	E = Fn948(m, c, bB, bB)
	a = m.M
	if E != 0 {
		goto ax
	}
	o = c
	p = 1871
	q = e
b:
	dc = m.G1
	Fn780(m, dc+4712, p, dc+2244)
	a = m.M
	aq = o
	ar = 0
	H = q
F:
	dm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dm {
		goto G
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dn
	if dn != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	if H == 0 {
		goto q
	}
	do = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < do {
		goto q
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dp
	if dp != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
q:
	if aq == 0 {
		A = ar
		goto r
	}
	as = aq
	at = ar
ay:
	dq = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dq {
		A = at
		goto r
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dr
	if dr != 0 {
		A = at
		goto r
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	A = at
r:
	au = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if au == 0 {
		goto s
	}
	ds = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ds {
		goto s
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dt
	if dt != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
s:
	av = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if av == 0 {
		Z = A
		goto i
	}
	du = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < du {
		Z = A
		goto i
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dv
	if dv != 0 {
		Z = A
		goto i
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	Z = A
	goto i
H:
	bd = (2 - l2) & 3
	if bd == 0 {
		aH = l2
		goto az
	}
	aF = l2
	aG = b + 120 + l2<<2
	be = bd
aA:
	dK = *(*int32)(unsafe.Add(a, uint32(aG)))
	if dK == 0 {
		Y = aF
		goto f
	}
	bf = aF + 1
	bg = be + -1
	if bg != 0 {
		aF = bf
		aG = aG + 4
		be = bg
		goto aA
	}
	aH = bf
az:
	if uint32(l2+1) < 3 {
		goto j
	}
	B = aH
	C = b + 120 + aH<<2
aB:
	dL = *(*int32)(unsafe.Add(a, uint32(C)))
	if dL == 0 {
		Y = B
		goto f
	}
	dM = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if dM != 0 {
		goto aC
	}
	Y = B + 1
	goto f
am:
	aE = 0
	dI = m.G1
	dJ = Fn927(m, l3, a8, b+128, aE, b+120, l2, aa, dI+4739, aE)
	a = m.M
	if dJ < aE {
		goto g
	}
	goto H
z:
	if l2 != 2 {
		goto ao
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	bb = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bb {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bb + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bc {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bc + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aD
	goto j
A:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ba {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = ba + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aA
	aB = 0
	dD = m.G1
	dE = Fn927(m, l3, a8, b+128, aB, b+120, l2, aa, dD+4739, aB)
	a = m.M
	if dE < aB {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto H
an:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a9 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a9 + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = az
	goto A
aC:
	dN = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if dN == 0 {
		goto ap
	}
	dO = *(*int32)(unsafe.Add(a, uint32(C+12)))
	if dO == 0 {
		goto aq
	}
	bh = B + 4
	if bh != 2 {
		B = bh
		C = C + 16
		goto aB
	}
	goto j
c:
	dl = m.G1
	Fn780(m, dl+4712, z, dl+2244)
	a = m.M
	aq = c
	ar = 0
	H = e
	goto F
d:
	if r == 0 {
		z = s
		goto c
	}
	dj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dj {
		z = s
		goto c
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dk
	if dk != 0 {
		z = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	z = s
	goto c
e:
	dh = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dh {
		r = v
		s = w
		goto d
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = di
	if di != 0 {
		r = v
		s = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	r = v
	s = w
	goto d
k:
	if V == 0 {
		r = W
		s = X
		goto d
	}
	u = V
	v = W
	w = X
	goto e
I:
	df = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < df {
		V = am
		W = ao
		X = ap
		goto k
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dg
	if dg != 0 {
		V = am
		W = ao
		X = ap
		goto k
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	V = am
	W = ao
	X = ap
	goto k
J:
	dd = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dd {
		goto K
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = de
	if de != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
K:
	if a4 == 0 {
		V = a3
		W = a5
		X = a6
		goto k
	}
	am = a3
	an = a4
	ao = a5
	ap = a6
	goto I
t:
	al = aZ
	a3 = a0
	a4 = a1
	a5 = 0
	a6 = a2
	goto J
L:
	aZ = x
	a0 = 0
	a1 = aL
	a2 = 1872
	goto t
M:
	o = c
	p = 1875
	q = e
	goto b
p:
	db = m.G1
	Fn780(m, db+4712, 1870, db+2244)
	a = m.M
	as = ac
	at = 0
	goto ay
as:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto aH
	}
	dS = m.G20
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_GivenExceptionMatches(m, bl, dT)
	a = m.M
	if dU == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	bm = Fn783(m, aI)
	a = m.M
	if bm == 0 {
		goto p
	}
	l = bm
	goto B
at:
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bn {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bn + 1
aI:
	bo = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bo {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bo + 1
aJ:
	bp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bp {
		goto N
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bq
	if bq != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	br = b + 128
	J = aJ
	D = aK
	bs = 1
	goto au
av:
	bz = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= bz {
		bA = bz
		goto aw
	}
	o = c
	p = 1871
	q = e
	goto b
u:
	aW = 0
	T = Fn948(m, c, aW, aW)
	a = m.M
	if T != 0 {
		goto aK
	}
	am = 0
	an = k
	ao = aW
	ap = 1873
	goto I
v:
	eh = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ei = m.G32
	if eh == ei {
		goto aL
	}
	F = 0
	b3 = -2147483647
	O = n
	b4 = by
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = F
	f = Fn772(m, O, b4, b3)
	a = m.M
	if F == 0 {
		goto w
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b5 {
		goto w
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b6
	if b6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
w:
	b7 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b7 {
		goto O
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b8
	if b8 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
O:
	if f != 0 {
		goto aN
	}
	o = c
	p = 1877
	q = e
	goto b
E:
	ad = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ad != 0 {
		goto aO
	}
	o = c
	p = 1879
	q = e
	goto b
ax:
	aL = 0
	bC = m.Env.PySequence_Contains(m, dP, E)
	a = m.M
	if !(aL <= bC) {
		aZ = E
		a0 = 0
		a1 = aL
		a2 = 1871
		goto t
	}
	bD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bD {
		goto P
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bE
	if bE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
P:
	if bC != 0 {
		goto E
	}
	bF = 0
	x = Fn948(m, c, bF, bF)
	a = m.M
	if x == 0 {
		o = c
		p = 1872
		q = e
		goto b
	}
	bG = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[2])))
	aM = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[4])))
	d2 = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, d1, aM, d2)
	a = m.M
	if K == 0 {
		goto aP
	}
	bH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bH {
		y = K
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bH + 1
	y = K
Q:
	bK = 0
	bL = m.Env.PySequence_Contains(m, y, x)
	a = m.M
	if bK <= bL {
		goto aQ
	}
	aZ = x
	a0 = y
	a1 = bK
	a2 = 1872
	goto t
aP:
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI == 0 {
		goto aR
	}
	d3 = m.G20
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_GivenExceptionMatches(m, bI, d4)
	a = m.M
	if d5 == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aR:
	bJ = Fn783(m, aM)
	a = m.M
	if bJ == 0 {
		goto L
	}
	y = bJ
	goto Q
aQ:
	bM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bM {
		goto R
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bN
	if bN != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
R:
	bO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bO {
		goto S
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bP
	if bP != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
S:
	d6 = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[2])))
	if bL != 1 {
		goto aS
	}
	d7 = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[5])))
	d8 = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, bQ, aN, d8)
	a = m.M
	if L == 0 {
		goto aT
	}
	bR = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bR {
		k = L
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bR + 1
	k = L
	goto u
aS:
	ec = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[6])))
	ed = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, bQ, aO, ed)
	a = m.M
	if N == 0 {
		goto aU
	}
	bU = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bU {
		n = N
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bU + 1
	n = N
	goto v
aT:
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS == 0 {
		goto T
	}
	d9 = m.G20
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_GivenExceptionMatches(m, bS, ea)
	a = m.M
	if eb != 0 {
		goto aV
	}
	z = 1873
	goto c
T:
	bT = Fn783(m, aN)
	a = m.M
	if bT != 0 {
		k = bT
		goto u
	}
	z = 1873
	goto c
aV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
aU:
	bV = m.Env.PyErr_Occurred(m)
	a = m.M
	if bV == 0 {
		goto U
	}
	ee = m.G20
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_GivenExceptionMatches(m, bV, ef)
	a = m.M
	if eg != 0 {
		goto aW
	}
	o = c
	p = 1877
	q = e
	goto b
U:
	bW = Fn783(m, aO)
	a = m.M
	if bW != 0 {
		n = bW
		goto v
	}
	o = c
	p = 1877
	q = e
	goto b
aW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
aO:
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bX {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bX + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = d
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bY {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bY + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = c
	aq = c
	ar = ad
	H = e
	goto F
aL:
	aP = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bZ {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bZ + 1
aZ:
	b0 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < b0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = b0 + 1
a0:
	b1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b1 {
		goto V
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b2
	if b2 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
V:
	F = aQ
	b3 = 2
	O = aP
	b4 = b + 128
	goto aM
aN:
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ej = m.G13
	if b9 == ej {
		goto a1
	}
	ek = m.G11
	if b9 != ek {
		goto a2
	}
	ca = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ca != 2 {
		P = ca
		goto W
	}
	cb = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cc {
		cd = cb
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cc + 1
	el = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cd = el
a3:
	aR = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(aR)))
	if ce <= 1073741823 {
		cl = ce
		aU = aR
		cm = ae
		goto X
	}
	Q = aR
	R = ae
Y:
	cn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cn {
		j = Q
		g = R
		goto l
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = co
	if co == 0 {
		cu = f
		cv = Q
		cw = R
		goto Z
	}
	j = Q
	g = R
l:
	if e == 0 {
		goto x
	}
	cx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cx {
		goto x
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cy
	if cy != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cz {
		goto aa
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cA
	if cA != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	ew = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ex = m.G11
	if ew != ex {
		goto a4
	}
	cB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cB <= ag {
		goto ab
	}
	if ag <= cB>>1 {
		goto ab
	}
	cC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cC {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cC + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ag + 1
	ey = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(ey+ag<<2))) = g
	c = j
	e = g
	goto a
ac:
	cH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cH {
		goto ad
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cI
	if cI != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ad:
	cJ = 1877
	eC = Fn1035(m)
	a = m.M
	if eC != 0 {
		r = t
		s = cJ
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cG
	cK = m.G1
	if t != 0 {
		goto a6
	}
	cL = 29262
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cK + cL
	eD = m.G34
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_Format(m, eE, cK+55352, b+48)
	a = m.M
	r = t
	s = cJ
	goto d
Z:
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
	j = cv
	g = cw
	goto l
a8:
	cp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cp {
		goto ae
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cq
	if cq != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ae:
	et = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(et)+112))
	t = m.T0[aV].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if t != 0 {
		goto a9
	}
	cG = 0
	goto ac
af:
	u = f
	v = 0
	w = 1877
	goto e
a2:
	h = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if h != 0 {
		goto a8
	}
	goto af
X:
	*(*int32)(unsafe.Add(a, uint32(aU))) = cl + 1
	Q = aU
	R = cm
	goto Y
ba:
	af = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cj {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cj + 1
bb:
	aT = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ck = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741824 <= ck {
		Q = aT
		R = af
		goto Y
	}
	cl = ck
	aU = aT
	cm = af
	goto X
W:
	if P < 3 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	em = m.G1
	en = m.G34
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = m.Env.PyErr_Format(m, eo, em+106534, b+16)
	a = m.M
	goto af
a1:
	cf = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cf == 2 {
		goto ba
	}
	P = cf
	goto W
bc:
	aS = 0
	cg = 1877
	if P < aS {
		u = f
		v = aS
		w = cg
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P
	ch = m.G1
	if P == 1 {
		goto bd
	}
	ci = 29262
be:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ch + ci
	eq = m.G34
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = m.Env.PyErr_Format(m, er, ch+55352, b+32)
	a = m.M
	u = f
	v = aS
	w = cg
	goto e
bd:
	ci = 107070
	goto be
a9:
	S = m.T0[aV].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if S == 0 {
		cG = 1
		goto ac
	}
	cr = 0
	eu = m.T0[aV].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	ev = Fn1038(m, eu, 2)
	a = m.M
	if !(cr <= ev) {
		al = h
		a3 = cr
		a4 = S
		a5 = t
		a6 = 1877
		goto J
	}
	cs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cs {
		j = S
		g = t
		goto l
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ct
	if ct != 0 {
		j = S
		g = t
		goto l
	}
	cu = h
	cv = S
	cw = t
	goto Z
ag:
	o = j
	p = 1878
	q = g
	goto b
a4:
	eA = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	cD = 0
	ah = m.Env.PyObject_VectorcallMethod(m, eB, b+128, int32(-2147483646), cD)
	a = m.M
	if ah == cD {
		goto ag
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cE {
		c = j
		e = g
		goto a
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cF
	if cF != 0 {
		c = j
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	c = j
	e = g
	goto a
ab:
	ez = m.Env.PyList_Append(m, d, g)
	a = m.M
	if 0 <= ez {
		c = j
		e = g
		goto a
	}
	goto ag
a6:
	cL = 107070
	goto a7
aK:
	eG = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eH = m.G32
	if eG == eH {
		goto bf
	}
	G = 0
	cQ = -2147483646
	U = k
	cR = by
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = G
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eJ
	i = Fn772(m, U, cR, cQ)
	a = m.M
	if G == 0 {
		goto y
	}
	cS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cS {
		goto y
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cT
	if cT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
y:
	cU = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cU {
		goto ah
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cV
	if cV != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ah:
	cW = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cW {
		goto ai
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cX
	if cX != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ai:
	if i != 0 {
		goto bh
	}
	z = 1873
	goto c
bf:
	aX = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cM {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cM + 1
bi:
	cN = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cN {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cN + 1
bj:
	cO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cO {
		goto aj
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cP
	if cP != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aj:
	G = aY
	cQ = 3
	U = aX
	cR = b + 128
	goto bg
bh:
	eK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eL = m.G11
	if eK != eL {
		goto bk
	}
	cY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cY <= ai {
		goto ak
	}
	if ai <= cY>>1 {
		goto ak
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cZ {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cZ + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ai + 1
	eM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(eM+ai<<2))) = i
m:
	c4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c4 {
		goto al
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c5
	if c5 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
al:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+56))
	if c7 == 0 {
		goto bm
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	if c8 != 0 {
		goto bn
	}
bm:
	eQ = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = eQ
	eR = m.G1
	eS = m.G16
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = m.Env.PyErr_Format(m, eT, eR+71406, b)
	a = m.M
	goto M
bk:
	eO = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	c1 = 0
	aj = m.Env.PyObject_VectorcallMethod(m, eP, b+128, int32(-2147483646), c1)
	a = m.M
	if aj != 0 {
		goto bo
	}
	u = i
	v = c1
	w = 1873
	goto e
ak:
	c0 = 0
	eN = m.Env.PyList_Append(m, d, i)
	a = m.M
	if c0 <= eN {
		goto m
	}
	u = i
	v = c0
	w = 1873
	goto e
bo:
	c2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c2 {
		goto m
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c3
	if c3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	goto m
bn:
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[9])))
	ak = m.T0[c8].(func(*base.Module, int32, int32) int32)(m, c, eW)
	a = m.M
	if ak == 0 {
		goto M
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c9 {
		c = ak
		goto a
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = da
	if da != 0 {
		c = ak
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	c = ak
	goto a
}
func Fn2196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, cZ, b, D, ad, ae, aC, af, aD, ag, aE, ah, aF, ai, aG, aj int32
	var aH, ak, aI, c0, c1, c2, c3, aJ, c4, c5, c6, c7, aK, c8, c9, da int32
	var db, aL, dc, dd, de, df, aM, dg, dh, di, dj, al, aN, aO, dk, E int32
	var aP, am, dl, F, dm, dn, do, G, aQ, aR, an, aS, ao, aT, ap, aU int32
	var aq, aV, ar, aW, H, aX, aY, as, aZ, dp, a0, dq, a1, dr, ds, dt int32
	var du, a2, dv, dw, dx, dy, a3, dz, dA, dB, dC, a4, dD, dE, dF, dG int32
	var at, a5, a6, dH, I, a7, J, a8, a9, h, ba, c, i, bb, bc, dI int32
	var dJ, bd, dK, au, dL, r, be, p, dM, bf, bg, bh, dN, dO, dP, K int32
	var bi, bj, L, bk, bl, N, bm, bn, O, bo, bp, P, bq, br, Q, bs int32
	var bt, bu, bv, dQ, dR, dS, dT, dU, bw, dV, av, dW, s, bx, by, dX int32
	var dY, dZ, bz, l, bA, bB, bC, bD, d0, aw, d1, t, bE, bF, d2, d3 int32
	var d4, bG, j, d5, d6, ax, ay, bH, bI, bJ, bK, u, bL, q, bM, R int32
	var bN, bO, bP, bQ, bR, bS, v, d7, bT, bU, bV, bW, bX, d, d8, bY int32
	var d9, bZ, ea, eb, b0, ec, b1, ed, b2, ee, ef, b3, n, eg, b4, eh int32
	var b5, ei, ej, b6, b7, b8, ek, b9, el, em, S, ca, cb, cc, cd, en int32
	var ce, eo, az, ep, w, cf, cg, eq, er, es, et, eu, ch, aA, ev, ci int32
	var ew, cj, ex, k, ey, ck, ez, cl, eA, eB, cm, eC, cn, co, cp, eD int32
	var cq, eE, eF, cr, cs, ct, o, eG, cu, eH, cv, eI, eJ, cw, cx, cy int32
	var cz, cA, cB, cC, cD, x, y, z, A, cE, cF, e, f, g, cG, T int32
	var U, B, cH, cI, cJ, cK, V, cL, cM, W, cN, cO, X, cP, cQ, Y int32
	var cR, cS, Z, cT, cU, aa, cV, cW, ab, cX, cY, C int32
	var aB, eK, eL, eM, eN int64
	_, _, _ = do, dM, dP
	ac = 0
	cZ = m.G0
	b = cZ - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ac
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aB
	D = m.G1
	eK = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eN
	if l3 == ac {
		goto x
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto g
	}
	if ad == 0 {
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
		goto B
	case 4:
		goto C
	case 5:
		goto D
	case 6:
		goto E
	case 7:
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 86927
	dM = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ae
	}
	bf = p + 7868
af:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bf
	if l2 < 1 {
		goto ag
	}
	bg = 7
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bg
	if l2 < 1 {
		goto ai
	}
	bh = p + 29262
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bh
	dN = m.G16
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_Format(m, dO, p+106450, b)
	a = m.M
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if K == 0 {
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bi {
		goto h
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bj
	if bj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	L = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if L == 0 {
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bk {
		goto i
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bl
	if bl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if N == 0 {
		goto j
	}
	bm = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bm {
		goto j
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bn
	if bn != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
j:
	O = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if O == 0 {
		goto k
	}
	bo = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bo {
		goto k
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bp
	if bp != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
k:
	P = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if P == 0 {
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bq {
		goto l
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = br
	if br != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
l:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if Q == 0 {
		goto m
	}
	bs = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bs {
		goto m
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bt
	if bt != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
m:
	bu = m.G1
	Fn2071(m, bu+84742, 185, bu+2406)
	a = m.M
	C = 0
d:
	m.G0 = b + 128
	return C
F:
	cH = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cH {
		goto G
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cI
	if cI != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
G:
	cJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cJ {
		goto H
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cK
	if cK != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
H:
	V = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if V == 0 {
		goto n
	}
	cL = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cL {
		goto n
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cM
	if cM != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
n:
	W = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if W == 0 {
		goto o
	}
	cN = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cN {
		goto o
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cO
	if cO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
o:
	X = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if X == 0 {
		goto p
	}
	cP = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cP {
		goto p
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cQ
	if cQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
p:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Y == 0 {
		goto q
	}
	cR = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cR {
		goto q
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cS
	if cS != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
q:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Z == 0 {
		goto r
	}
	cT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cT {
		goto r
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cU
	if cU != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
r:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aa == 0 {
		goto s
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cV {
		goto s
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cW
	if cW != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
s:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ab == 0 {
		C = B
		goto d
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cX {
		C = B
		goto d
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cY
	if cY != 0 {
		C = B
		goto d
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	C = B
	goto d
a:
	cG = m.G1
	Fn2071(m, cG+84742, g, cG+2406)
	a = m.M
	T = e
	U = f
	B = 0
	goto F
t:
	cE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cE {
		e = x
		f = z
		g = A
		goto a
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cF
	if cF != 0 {
		e = x
		f = z
		g = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	e = x
	f = z
	g = A
	goto a
b:
	d8 = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[18])))
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(d9)+76))
	if bZ == 0 {
		goto ak
	}
	ea = m.T0[bZ].(func(*base.Module, int32, int32, int32) int32)(m, c, bY, d)
	a = m.M
	b0 = ea
al:
	if 0 <= b0 {
		goto am
	}
	e = d
	f = h
	g = 218
	goto a
I:
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
	d = bX
	goto b
u:
	d7 = m.G5
	bT = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < bT {
		d = v
		goto b
	}
	bU = m.G5
	bV = bT + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = bV
	if bV != 0 {
		d = v
		goto b
	}
	bW = bU
	bX = v
	goto I
an:
	dV = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[17])))
	dW = *(*int32)(unsafe.Add(a, uint32(av)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bd, av, dW)
	a = m.M
	if s == 0 {
		goto ao
	}
	bx = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bx {
		l = s
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bx + 1
	l = s
J:
	bA = m.Env.PyObject_IsInstance(m, i, l)
	a = m.M
	if bA != -1 {
		goto ap
	}
	x = i
	y = l
	z = h
	A = 216
	goto t
aq:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto K
	}
	dQ = m.G20
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.G5
	dT = m.Env.PyErr_GivenExceptionMatches(m, bv, dR)
	a = m.M
	if dT != 0 {
		goto ar
	}
	e = dS
	f = h
	g = 215
	goto a
e:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	h = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	i = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bb {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bb + 1
as:
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bc {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bc + 1
at:
	dI = m.G5
	dJ = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[16])))
	if i != dI {
		goto an
	}
	dK = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[23])))
	dL = *(*int32)(unsafe.Add(a, uint32(au)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bd, au, dL)
	a = m.M
	if r == 0 {
		goto aq
	}
	be = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < be {
		v = r
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = be + 1
	v = r
	goto u
x:
	switch l2 + -1 {
	case 0:
		aY = ac
		goto L
	case 1:
		goto M
	case 2:
		goto N
	case 3:
		goto O
	case 4:
		goto P
	case 5:
		goto Q
	case 6:
		goto au
	default:
		goto ad
	}
g:
	G = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if G == 0 {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aQ {
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aR
	if aR != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto c
y:
	c0 = m.G1
	c1 = Fn2161(m, l3, l1+l2<<2, b+64, b+96, l2, ad, c0+86927)
	a = m.M
	if c1 < 0 {
		goto g
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if c2 != 0 {
		goto av
	}
	c3 = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < aJ {
		goto aw
	}
	c4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c4))) = aJ + 1
aw:
	c5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c5
av:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if c6 != 0 {
		goto ax
	}
	c7 = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < aK {
		goto ay
	}
	c8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c8))) = aK + 1
ay:
	c9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c9
ax:
	da = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if da != 0 {
		goto az
	}
	db = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < aL {
		goto aA
	}
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(dc))) = aL + 1
aA:
	dd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dd
az:
	de = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if de != 0 {
		goto aB
	}
	df = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < aM {
		goto aC
	}
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(dg))) = aM + 1
aC:
	dh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dh
aB:
	di = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if di != 0 {
		goto aD
	}
	dj = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[14])))
	aN = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aN {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aN + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = al
aD:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aO != 0 {
		am = aO
		goto aF
	}
	dk = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[15])))
	aP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aP {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aP + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = E
	am = E
aF:
	if l2 != 0 {
		J = am
		goto e
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dl != 0 {
		J = am
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 86927
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 107070
	dm = m.G16
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_Format(m, dn, F+106450, b+32)
	a = m.M
	goto g
z:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aI {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aI + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ak
	goto y
A:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aH {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aH + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aj
	goto z
B:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aG {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aG + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ai
	goto A
C:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aF {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aF + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
	goto B
D:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aE {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aE + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ag
	goto C
E:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aD {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aD + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = af
	goto D
ac:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aC {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aC + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ae
	goto E
L:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aZ {
		a0 = aY
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aZ + 1
	dp = *(*int32)(unsafe.Add(a, uint32(b)+100))
	a0 = dp
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = as
	if a0 != 0 {
		goto aP
	}
	dq = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < a1 {
		goto aQ
	}
	dr = m.G5
	*(*int32)(unsafe.Add(a, uint32(dr))) = a1 + 1
aQ:
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ds
aP:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dt != 0 {
		goto aR
	}
	du = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < a2 {
		goto aS
	}
	dv = m.G5
	*(*int32)(unsafe.Add(a, uint32(dv))) = a2 + 1
aS:
	dw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dw
aR:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if dx != 0 {
		goto aT
	}
	dy = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < a3 {
		goto aU
	}
	dz = m.G5
	*(*int32)(unsafe.Add(a, uint32(dz))) = a3 + 1
aU:
	dA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dA
aT:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dB != 0 {
		goto aV
	}
	dC = m.G5
	a4 = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < a4 {
		goto aW
	}
	dD = m.G5
	*(*int32)(unsafe.Add(a, uint32(dD))) = a4 + 1
aW:
	dE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dE
aV:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dF != 0 {
		goto aX
	}
	dG = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[14])))
	a5 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a5 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a5 + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = at
aX:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a6 != 0 {
		J = a6
		goto e
	}
	dH = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[15])))
	a7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a7 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = a7 + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	J = I
	goto e
M:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aX {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aX + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	aY = H
	goto L
N:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aW {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aW + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ar
	goto M
O:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aV {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aV + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aq
	goto N
P:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aU {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aU + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ap
	goto O
Q:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aT {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aT + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ao
	goto P
au:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aS = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aS {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aS + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = an
	goto Q
ae:
	bf = p + 8549
	goto af
ag:
	bg = 1
	goto ah
ai:
	bh = p + 107070
	goto aj
K:
	dU = m.G5
	bw = Fn2074(m, au)
	a = m.M
	if bw != 0 {
		v = bw
		goto u
	}
	e = dU
	f = h
	g = 215
	goto a
ar:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
ao:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto R
	}
	dX = m.G20
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_GivenExceptionMatches(m, by, dY)
	a = m.M
	if dZ != 0 {
		goto a6
	}
	e = i
	f = h
	g = 216
	goto a
R:
	bz = Fn2074(m, av)
	a = m.M
	if bz != 0 {
		l = bz
		goto J
	}
	e = i
	f = h
	g = 216
	goto a
a6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
ap:
	bB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bB {
		goto S
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bC
	if bC != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
S:
	if bA != 0 {
		d = i
		goto b
	}
	bD = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[16])))
	aw = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[17])))
	d1 = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, d0, aw, d1)
	a = m.M
	if t == 0 {
		goto a7
	}
	bE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bE {
		j = t
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bE + 1
	j = t
T:
	d5 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d6 = m.G32
	if d5 == d6 {
		goto a8
	}
	u = j
	bL = b + 68
	q = 0
	bM = -2147483647
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	R = Fn2063(m, u, bL, bM)
	a = m.M
	if q == 0 {
		goto v
	}
	bN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bN {
		goto v
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bO
	if bO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	bP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bP {
		goto U
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bQ
	if bQ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
U:
	if R != 0 {
		goto ba
	}
	e = i
	f = h
	g = 217
	goto a
a7:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto V
	}
	d2 = m.G20
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_GivenExceptionMatches(m, bF, d3)
	a = m.M
	if d4 != 0 {
		goto bb
	}
	e = i
	f = h
	g = 217
	goto a
V:
	bG = Fn2074(m, aw)
	a = m.M
	if bG != 0 {
		j = bG
		goto T
	}
	e = i
	f = h
	g = 217
	goto a
bb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
a8:
	ax = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bH {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bH + 1
bc:
	bI = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bI {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bI + 1
bd:
	bJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bJ {
		goto W
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bK
	if bK != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
W:
	u = ax
	bL = b + 64
	q = ay
	bM = 2
	goto a9
ba:
	bR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bR {
		d = R
		goto b
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bS
	if bS != 0 {
		d = R
		goto b
	}
	bW = i
	bX = R
	goto I
ak:
	eb = m.Env.PyObject_SetAttr(m, c, bY, d)
	a = m.M
	b0 = eb
	goto al
am:
	ec = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[19])))
	ed = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(ed)+76))
	if b2 == 0 {
		goto be
	}
	ee = m.T0[b2].(func(*base.Module, int32, int32, int32) int32)(m, c, b1, a8)
	a = m.M
	b3 = ee
bf:
	if 0 <= b3 {
		goto bg
	}
	e = d
	f = h
	g = 219
	goto a
be:
	ef = m.Env.PyObject_SetAttr(m, c, b1, a8)
	a = m.M
	b3 = ef
	goto bf
bg:
	n = m.Env.PyList_New(m, int32(0))
	a = m.M
	if n == 0 {
		e = d
		f = h
		g = 220
		goto a
	}
	eg = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[20])))
	eh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(eh)+76))
	if b5 == 0 {
		goto bh
	}
	ei = m.T0[b5].(func(*base.Module, int32, int32, int32) int32)(m, c, b4, n)
	a = m.M
	b6 = ei
bi:
	if 0 <= b6 {
		goto bj
	}
	x = d
	y = n
	z = h
	A = 220
	goto t
bh:
	ej = m.Env.PyObject_SetAttr(m, c, b4, n)
	a = m.M
	b6 = ej
	goto bi
bj:
	b7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b7 {
		goto X
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b8
	if b8 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
X:
	ek = m.G5
	if ba == ek {
		goto f
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b9 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b9 + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	el = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	S = m.Env.PyObject_VectorcallMethod(m, em, b+64, int32(-2147483644), int32(0))
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ca {
		goto Y
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cb
	if cb != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Y:
	if S != 0 {
		goto bl
	}
	e = d
	f = h
	g = 222
	goto a
f:
	en = m.G5
	if h != en {
		k = h
		goto bm
	}
	ce = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[16])))
	az = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[25])))
	ep = *(*int32)(unsafe.Add(a, uint32(az)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, eo, az, ep)
	a = m.M
	if w == 0 {
		goto bn
	}
	cf = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cf {
		aA = w
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cf + 1
	aA = w
Z:
	ev = m.G5
	ci = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < ci {
		goto aa
	}
	ew = m.G5
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = cj
	if cj != 0 {
		goto aa
	}
	ex = m.G5
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
aa:
	k = aA
bm:
	ey = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[21])))
	ez = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(ez)+76))
	if cl == 0 {
		goto bo
	}
	eA = m.T0[cl].(func(*base.Module, int32, int32, int32) int32)(m, c, ck, k)
	a = m.M
	cm = eA
bp:
	if 0 <= cm {
		goto bq
	}
	e = d
	f = k
	g = 225
	goto a
bl:
	cc = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cc {
		goto f
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cd
	if cd != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto f
ab:
	e = d
	f = cD
	g = 224
	goto a
bn:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto br
	}
	eq = m.G20
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = m.G5
	et = m.Env.PyErr_GivenExceptionMatches(m, cg, er)
	a = m.M
	if et == 0 {
		cD = es
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
br:
	eu = m.G5
	ch = Fn2074(m, az)
	a = m.M
	if ch == 0 {
		cD = eu
		goto ab
	}
	aA = ch
	goto Z
bo:
	eB = m.Env.PyObject_SetAttr(m, c, ck, k)
	a = m.M
	cm = eB
	goto bp
bq:
	eC = m.G5
	if a9 != eC {
		goto bs
	}
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[26])))
	cp = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[22])))
	eD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(eD)+76))
	if cq == 0 {
		goto bt
	}
	eE = m.T0[cq].(func(*base.Module, int32, int32, int32) int32)(m, c, cp, co)
	a = m.M
	cr = eE
bu:
	if !(0 <= cr) {
		e = d
		f = k
		g = 227
		goto a
	}
w:
	cz = m.G5
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < cA {
		cC = cz
		goto bv
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = cA + 1
	cC = cB
bv:
	T = d
	U = k
	B = cC
	goto F
bs:
	cs = 230
	ct = m.Env.PyObject_Size(m, a9)
	a = m.M
	if ct != -1 {
		goto bw
	}
	e = d
	f = k
	g = cs
	goto a
bt:
	eF = m.Env.PyObject_SetAttr(m, c, cp, co)
	a = m.M
	cr = eF
	goto bu
bw:
	o = m.Env.PyLong_FromSsize_t(m, ct+2)
	a = m.M
	if o == 0 {
		e = d
		f = k
		g = cs
		goto a
	}
	eG = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[22])))
	eH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(eH)+76))
	if cv == 0 {
		goto bx
	}
	eI = m.T0[cv].(func(*base.Module, int32, int32, int32) int32)(m, c, cu, o)
	a = m.M
	cw = eI
by:
	if 0 <= cw {
		goto bz
	}
	x = d
	y = o
	z = k
	A = 230
	goto t
bx:
	eJ = m.Env.PyObject_SetAttr(m, c, cu, o)
	a = m.M
	cw = eJ
	goto by
bz:
	cx = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cx {
		goto w
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cy
	if cy != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto w
}
func Fn2800(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eu, c, bY, ev, bc, bd, bZ, be, b0, bf, ew, ex, b1, ey, ar, b2 int32
	var bg, ez, as, eA, eB, eC, at, b3, b4, au, b5, bh, bi, b6, eD, av int32
	var b7, I, v, b8, w, b9, bj, B, eE, ca, cb, cc, eF, eG, eH, aw int32
	var cd, ce, cf, J, K, eI, cg, eJ, ch, ci, eK, eL, n, cj, ck, eM int32
	var cl, cm, cn, co, cp, eN, eO, cq, cr, cs, ct, eP, ax, cu, eQ, cv int32
	var eR, eS, bk, ay, az, aA, cw, aB, i, L, eT, cx, e, f, h, l int32
	var d, eU, eV, cy, eW, bl, cz, bm, cA, cB, bn, bo, cC, cD, eX, eY int32
	var eZ, bp, cE, cF, k, j, cG, e0, e1, cH, cI, aC, cJ, e2, cK, bq int32
	var cL, cM, N, e3, e4, e5, e6, cN, cO, e7, e8, e9, aD, cP, br, cQ int32
	var bs, cR, cS, O, P, cT, cU, o, cV, cW, fa, bt, r, Q, fb, fc int32
	var cX, cY, cZ, c0, c1, g, b, c2, c3, c4, c5, R, fd, c6, fe, ff int32
	var fg, fh, c7, fi, S, bu, c8, bv, c9, da, db, dc, T, dd, de, bw int32
	var bx, by, fj, fk, bz, df, fl, bA, fm, dg, bB, p, fn, fo, fp, fq int32
	var fr, aE, dh, di, fs, ft, fu, dj, fv, fw, dk, fx, aF, bC, aG, fy int32
	var fz, bD, dl, fA, aH, dm, fB, aI, bE, aJ, fC, dn, fD, bF, fE, aK int32
	var do, fF, dp, fG, aL, bG, aM, dq, fH, dr, fI, bH, fJ, aN, ds, fK int32
	var aO, bI, aP, dt, fL, fM, bJ, fN, aQ, du, bK, q, fO, fP, fQ, fR int32
	var fS, aR, dv, dw, s, dx, fT, fU, bL, U, dy, dz, V, dA, dB, dC int32
	var dD, dE, dF, fV, dG, dH, fW, fX, fY, dI, fZ, dJ, bM, dK, dL, dM int32
	var dN, dO, dP, W, X, t, Y, dQ, bN, bO, bP, bQ, dR, dS, dT, dU int32
	var dV, dW, f0, dX, dY, f1, f2, f3, u, C, D, E, F, G, dZ, d0 int32
	var d1, d2, d3, d4, d5, d6, d7, d8, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, d9, ea int32
	var x, y, a3, a4, a5, a6, a7, a8, a9, z, eb, ec, ed, ee, ef, eg int32
	var bR, bS, bT, bU, bV, bW, bX, eh, ak, A, al, am, an, ao, ei, ej int32
	var ek, el, em, en, eo, ep, ba, eq, er, bb, es, et, ap, aq int32
	var f4 int64
	var f5, f6, H, f7 float64
	_, _, _, _, _, _ = eC, eE, eH, e6, e9, f3
	eu = m.G0
	c = eu - 128
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 0
	bY = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = ev
	f4 = *(*int64)(unsafe.Add(a, uint32(bY)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = f4
	if l3 == 0 {
		goto F
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bc < 0 {
		goto o
	}
	if bc == 0 {
		goto F
	}
	switch l2 {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto al
	default:
	}
am:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 4120
	eE = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto an
	}
	ca = B + 7868
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ca
	if l2 < 1 {
		goto ap
	}
	cb = 2
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cb
	if l2 < 1 {
		goto ar
	}
	cc = B + 29262
as:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cc
	eF = m.G16
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_Format(m, eG, B+106450, c)
	a = m.M
g:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if aw == 0 {
		goto p
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cd {
		goto p
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ce
	if ce != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
p:
	cf = m.G1
	Fn2591(m, cf+4097, 1050, cf+2886)
	a = m.M
	ap = c
	aq = 0
h:
	m.G0 = ap + 128
	return aq
I:
	if ak == 0 {
		goto q
	}
	ei = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ei {
		goto q
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ej
	if ej != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
q:
	if ao == 0 {
		goto r
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ek {
		goto r
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = el
	if el != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
r:
	if al == 0 {
		goto s
	}
	em = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < em {
		goto s
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = en
	if en != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
s:
	if am == 0 {
		goto t
	}
	eo = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eo {
		goto t
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ep
	if ep != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
t:
	ba = *(*int32)(unsafe.Add(a, uint32(A)+104))
	if ba == 0 {
		goto u
	}
	eq = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eq {
		goto u
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = er
	if er != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
u:
	bb = *(*int32)(unsafe.Add(a, uint32(A)+108))
	if bb == 0 {
		ap = A
		aq = an
		goto h
	}
	es = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < es {
		ap = A
		aq = an
		goto h
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = et
	if et != 0 {
		ap = A
		aq = an
		goto h
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	ap = A
	aq = an
	goto h
v:
	eh = m.G1
	Fn2591(m, eh+4097, bV, eh+2886)
	a = m.M
	ak = bR
	A = bS
	al = bT
	am = bU
	an = bW
	ao = bX
	goto I
at:
	cp = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eN = m.G11
	if cp == eN {
		goto au
	}
	eO = m.G13
	if cp != eO {
		goto av
	}
au:
	cq = *(*int32)(unsafe.Add(a, uint32(n)))
	if cq <= 1073741823 {
		goto aw
	}
	aB = 0
	i = n
	L = 0
w:
	eT = m.G5
	cx = 0
	e = cx
	f = cx
	h = aB
	l = eT
	d = K
a:
	if L != 0 {
		goto ax
	}
	eU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eV = m.G11
	cy = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if eU != eV {
		goto ay
	}
	if cy <= h {
		goto i
	}
	eW = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(eW+h<<2)))
	cz = *(*int32)(unsafe.Add(a, uint32(bl)))
	if cz < 1073741824 {
		cB = cz
		bn = bl
		goto J
	}
	bo = bl
K:
	k = bo
	j = h + 1
az:
	cG = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e0 = m.G13
	if cG == e0 {
		goto aA
	}
	e1 = m.G11
	if cG != e1 {
		goto aB
	}
	cH = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if cH != 2 {
		N = cH
		goto L
	}
	cI = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cJ {
		cK = cI
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cJ + 1
	e2 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cK = e2
aC:
	bq = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(bq)))
	if cL <= 1073741823 {
		bs = bq
		cR = aC
		cS = cL
		goto M
	}
	O = bq
	P = aC
N:
	cT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cT {
		g = O
		b = P
		goto j
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cU
	if cU == 0 {
		cZ = O
		c0 = P
		c1 = k
		goto O
	}
	g = O
	b = P
j:
	if e == 0 {
		goto x
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c2 {
		goto x
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c3
	if c3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if f == 0 {
		goto y
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c4 {
		goto y
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c5
	if c5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fd = m.G25
	if R != fd {
		goto aD
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fe = m.G25
	if c6 != fe {
		goto aE
	}
	f5 = *(*float64)(unsafe.Add(a, uint32(b)+8))
	f6 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_lt(f5, f6) == 0 {
		e = b
		f = g
		h = j
		goto a
	}
b:
	dA = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dA {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = dA + 1
aF:
	dB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dB {
		goto P
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dC
	if dC != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	dD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dD {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dD + 1
aG:
	dE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dE {
		goto Q
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dF
	if dF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	fV = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[29])))
	if b == dG {
		goto aH
	}
	dH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fW = m.G27
	if dH != fW {
		goto aI
	}
	fX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bM = fX & 1
R:
	if bM == 0 {
		e = b
		f = g
		h = j
		l = g
		d = b
		goto a
	}
aH:
	dK = *(*int32)(unsafe.Add(a, uint32(i)))
	if dK <= 1073741823 {
		goto aJ
	}
	W = b
	X = g
	t = g
	Y = b
k:
	dQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dQ {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = dQ + 1
aK:
	ak = Y
	A = c
	al = W
	am = X
	an = t
	ao = t
	goto I
S:
	bR = cl
	bS = c
	bT = cm
	bU = 0
	bV = cn
	bW = w
	bX = co
	goto v
aL:
	J = 0
	K = m.Env.PyLong_FromSsize_t(m, b9)
	a = m.M
	if K == J {
		bR = J
		bS = c
		bT = J
		bU = J
		bV = b8
		bW = w
		bX = J
		goto v
	}
	eI = m.G5
	cg = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < cg {
		goto aM
	}
	eJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(eJ))) = cg + 1
aM:
	ch = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ch {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ch + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = v
	ci = 0
	eK = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[30])))
	n = m.Env.PyObject_VectorcallMethod(m, eL, c+112, int32(-2147483645), ci)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cj {
		goto T
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ck
	if ck != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
T:
	eM = m.G5
	if n != 0 {
		goto at
	}
	cl = K
	cm = ci
	cn = 1062
	co = eM
	goto S
l:
	v = *(*int32)(unsafe.Add(a, uint32(c)+104))
	b8 = 1060
	w = 0
	b9 = m.Env.PyObject_Size(m, I)
	a = m.M
	if b9 != -1 {
		goto aL
	}
	bj = 0
	cl = bj
	cm = bj
	cn = b8
	co = bj
	goto S
F:
	switch l2 + -1 {
	case 0:
		bh = 0
		goto U
	case 1:
		goto aO
	default:
		goto am
	}
o:
	at = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if at == 0 {
		goto g
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < b3 {
		goto g
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = b4
	if b4 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	goto g
G:
	bf = 0
	ew = m.G1
	ex = Fn2694(m, l3, l1+l2<<2, c+112, bf, c+104, l2, bc, ew+4120, bf)
	a = m.M
	if ex < bf {
		goto o
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if b1 != 0 {
		bg = b1
		goto aP
	}
	ey = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[31])))
	b2 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < b2 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = b2 + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ar
	bg = ar
aP:
	if l2 != 0 {
		I = bg
		goto l
	}
	ez = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if ez != 0 {
		I = bg
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 1
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = as + 4120
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = as + 8549
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = as + 107070
	eA = m.G16
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_Format(m, eB, as+106450, c+80)
	a = m.M
	goto o
H:
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	b0 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < b0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = b0 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = be
	goto G
al:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < bZ {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = bZ + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bd
	goto H
U:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	b6 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < b6 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = b6 + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = bi
	if bh != 0 {
		I = bh
		goto l
	}
	eD = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[31])))
	b7 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < b7 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = b7 + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = av
	I = av
	goto l
aO:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < b5 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = b5 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = au
	bh = au
	goto U
an:
	ca = B + 8549
	goto ao
ap:
	cb = 1
	goto aq
ar:
	cc = B + 107070
	goto as
m:
	if y == 0 {
		goto z
	}
	eb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eb {
		goto z
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ec
	if ec != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
z:
	if x == 0 {
		goto A
	}
	ed = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ed {
		goto A
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ee
	if ee != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
A:
	if z == 0 {
		goto B
	}
	ef = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ef {
		goto B
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eg
	if eg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
B:
	bR = a9
	bS = a3
	bT = a4
	bU = a5
	bV = a6
	bW = a7
	bX = a8
	goto v
V:
	d9 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < d9 {
		x = aS
		y = aT
		a3 = aU
		a4 = aV
		a5 = aW
		a6 = aX
		a7 = aY
		a8 = aZ
		a9 = a0
		z = a2
		goto m
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ea
	if ea != 0 {
		x = aS
		y = aT
		a3 = aU
		a4 = aV
		a5 = aW
		a6 = aX
		a7 = aY
		a8 = aZ
		a9 = a0
		z = a2
		goto m
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	x = aS
	y = aT
	a3 = aU
	a4 = aV
	a5 = aW
	a6 = aX
	a7 = aY
	a8 = aZ
	a9 = a0
	z = a2
	goto m
n:
	if ai == 0 {
		x = Z
		y = aa
		a3 = ab
		a4 = ac
		a5 = ad
		a6 = ae
		a7 = af
		a8 = ag
		a9 = ah
		z = aj
		goto m
	}
	aS = Z
	aT = aa
	aU = ab
	aV = ac
	aW = ad
	aX = ae
	aY = af
	aZ = ag
	a0 = ah
	a1 = ai
	a2 = aj
	goto V
W:
	Z = 0
	aa = d1
	ab = c
	ac = d2
	ad = d3
	ae = d4
	af = w
	ag = d5
	ah = d6
	ai = d7
	aj = d8
	goto n
d:
	dZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dZ {
		goto X
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d0
	if d0 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
X:
	d1 = 0
	d2 = C
	d3 = D
	d4 = 1062
	d5 = E
	d6 = F
	d7 = G
	d8 = 0
	goto W
Y:
	if 1073741823 < bk {
		aB = ay
		i = az
		L = aA
		goto w
	}
	cw = bk + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cw
	if cw != 0 {
		aB = ay
		i = az
		L = aA
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	aB = ay
	i = az
	L = aA
	goto w
av:
	ct = 0
	eP = m.G5
	ax = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if ax != 0 {
		goto aW
	}
	cu = 0
	u = n
	C = ct
	D = cu
	E = eP
	F = K
	G = cu
	goto d
aw:
	cr = cq + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = cr
	cs = 0
	bk = cr
	ay = cs
	az = n
	aA = cs
	goto Y
aW:
	eQ = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(eQ)+112))
	eR = m.G5
	if cv == 0 {
		u = n
		C = ct
		D = 0
		E = eR
		F = K
		G = ax
		goto d
	}
	eS = *(*int32)(unsafe.Add(a, uint32(n)))
	bk = eS
	ay = -1
	az = ax
	aA = cv
	goto Y
Z:
	dT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dT {
		goto aa
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dU
	if dU != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aa:
	dV = 0
	dW = 1062
	f0 = Fn2729(m)
	a = m.M
	if f0 != 0 {
		d1 = r
		d2 = e
		d3 = f
		d4 = dW
		d5 = l
		d6 = d
		d7 = i
		d8 = dV
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = dS
	dX = m.G1
	if r != 0 {
		goto aX
	}
	dY = 29262
aY:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = dX + dY
	f1 = m.G34
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = m.Env.PyErr_Format(m, f2, dX+55352, c+64)
	a = m.M
	Z = 0
	aa = r
	ab = c
	ac = e
	ad = f
	ae = dW
	af = w
	ag = l
	ah = d
	ai = i
	aj = dV
	goto n
C:
	dR = 0
	Z = dR
	aa = dR
	ab = c
	ac = b
	ad = g
	ae = bN
	af = w
	ag = bO
	ah = bP
	ai = i
	aj = bQ
	goto n
ab:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	W = dM
	X = dN
	t = dO
	Y = dP
	goto k
i:
	cE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cE {
		W = e
		X = f
		t = l
		Y = d
		goto k
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cF
	if cF == 0 {
		dM = e
		dN = f
		dO = l
		dP = d
		goto ab
	}
	W = e
	X = f
	t = l
	Y = d
	goto k
ax:
	cC = m.T0[L].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if cC != 0 {
		k = cC
		j = h
		goto az
	}
	cD = m.Env.PyErr_Occurred(m)
	a = m.M
	if cD == 0 {
		goto i
	}
	eX = m.G15
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = Fn2615(m, cD, eY)
	a = m.M
	if eZ != 0 {
		goto aZ
	}
	bp = 0
	aS = bp
	aT = bp
	aU = c
	aV = e
	aW = f
	aX = 1062
	aY = w
	aZ = l
	a0 = d
	a1 = i
	a2 = bp
	goto V
J:
	*(*int32)(unsafe.Add(a, uint32(bn))) = cB + 1
	bo = bn
	goto K
ay:
	if cy <= h {
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(i+16+h<<2)))
	cA = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cA {
		bo = bm
		goto K
	}
	cB = cA
	bn = bm
	goto J
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
O:
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
	g = cZ
	b = c0
	goto j
aB:
	o = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if o == 0 {
		u = k
		C = e
		D = f
		E = l
		F = d
		G = i
		goto d
	}
	cV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cV {
		goto ac
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cW
	if cW != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ac:
	fa = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(fa)+112))
	r = m.T0[bt].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if r != 0 {
		goto a0
	}
	dS = 0
	goto Z
M:
	*(*int32)(unsafe.Add(a, uint32(bs))) = cS + 1
	O = bs
	P = cR
	goto N
a1:
	aD = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cP {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cP + 1
a2:
	br = *(*int32)(unsafe.Add(a, uint32(k)+20))
	cQ = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741824 <= cQ {
		O = br
		P = aD
		goto N
	}
	bs = br
	cR = aD
	cS = cQ
	goto M
L:
	if N < 3 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 2
	e3 = m.G1
	e4 = m.G34
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = m.Env.PyErr_Format(m, e5, e3+106534, c+32)
	a = m.M
	u = k
	C = e
	D = f
	E = l
	F = d
	G = i
	goto d
aA:
	cM = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if cM == 2 {
		goto a1
	}
	N = cM
	goto L
a3:
	if N < 0 {
		u = k
		C = e
		D = f
		E = l
		F = d
		G = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = N
	cN = m.G1
	if N == 1 {
		goto a4
	}
	cO = 29262
a5:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cN + cO
	e7 = m.G34
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = m.Env.PyErr_Format(m, e8, cN+55352, c+48)
	a = m.M
	u = k
	C = e
	D = f
	E = l
	F = d
	G = i
	goto d
a4:
	cO = 107070
	goto a5
a0:
	Q = m.T0[bt].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if Q == 0 {
		dS = 1
		goto Z
	}
	fb = m.T0[bt].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	fc = Fn2728(m, fb, 2)
	a = m.M
	if !(0 <= fc) {
		Z = Q
		aa = r
		ab = c
		ac = e
		ad = f
		ae = 1062
		af = w
		ag = l
		ah = d
		ai = i
		aj = o
		goto n
	}
	cX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cX {
		g = Q
		b = r
		goto j
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cY
	if cY != 0 {
		g = Q
		b = r
		goto j
	}
	cZ = Q
	c0 = r
	c1 = o
	goto O
f:
	if V == 0 {
		e = b
		f = g
		h = j
		goto a
	}
	goto b
ad:
	V = int32(uint32(dz) >> 31)
	goto f
D:
	if U == 0 {
		e = b
		f = g
		h = j
		goto a
	}
	if S&2 != 0 {
		goto a6
	}
	dy = U
a7:
	dz = dy
	goto ad
E:
	bN = 1063
	bO = l
	bP = d
	bQ = bL
	goto C
a8:
	fT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	U = fT - fU
	goto D
ae:
	V = int32(uint32(dj) >> 31)
	goto f
c:
	dx = 0
	if s < dx {
		bL = dx
		goto E
	}
	V = s
	goto f
e:
	bK = 0
	q = m.Env.PyObject_RichCompare(m, b, d, bK)
	a = m.M
	if q == bK {
		bL = bK
		goto E
	}
	fO = m.G26
	if q == fO {
		goto af
	}
	fP = m.G14
	if q == fP {
		goto af
	}
	fQ = m.G5
	if q != fQ {
		goto a9
	}
af:
	fR = m.G26
	aR = base.B2i32(q == fR)
ba:
	dv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dv {
		s = aR
		goto c
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dw
	if dw != 0 {
		s = aR
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	s = aR
	goto c
aD:
	fh = m.G27
	if R != fh {
		goto bb
	}
	if b == d {
		e = b
		f = g
		h = j
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fi = m.G27
	if c7 != fi {
		goto bc
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if S != bu {
		goto bd
	}
	T = int32(uint32(S) >> 3)
be:
	if T == 0 {
		e = b
		f = g
		h = j
		goto a
	}
	if T == 1 {
		goto a8
	}
	dd = T << 2
	de = 8
	bw = T
	bx = b + dd + de
	by = d + dd + de
bf:
	fj = *(*int32)(unsafe.Add(a, uint32(bx)))
	fk = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = fj - fk
	if uint32(bw) < 2 {
		U = bz
		goto D
	}
	df = -4
	if bz == 0 {
		bw = bw + -1
		bx = bx + df
		by = by + df
		goto bf
	}
	U = bz
	goto D
aE:
	ff = m.G27
	if c6 != ff {
		goto e
	}
	fg = Fn2719(m, b, d)
	a = m.M
	s = fg
	goto c
bb:
	fs = m.G33
	if R != fs {
		goto bg
	}
	if b == d {
		e = b
		f = g
		h = j
		goto a
	}
	ft = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fu = m.G33
	if ft != fu {
		goto e
	}
	dj = m.Env.PyUnicode_Compare(m, b, d)
	a = m.M
	if dj != -1 {
		goto ae
	}
	fv = m.Env.PyErr_Occurred(m)
	a = m.M
	if fv == 0 {
		goto ae
	}
	bN = 1063
	bO = l
	bP = d
	bQ = 0
	goto C
bc:
	fl = m.G25
	if c7 != fl {
		goto e
	}
	H = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(bA) {
		goto bh
	}
	fm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if base.F64_gt(H, base.F64_convert_i32_s(fm*(1-bA&3))) == 0 {
		e = b
		f = g
		h = j
		goto a
	}
	goto b
bd:
	c8 = 3
	bv = S & c8
	c9 = bu & c8
	if !(uint32(bv) <= uint32(c9)) {
		V = 1
		goto f
	}
	if !(uint32(c9) <= uint32(bv)) {
		V = 0
		goto f
	}
	da = 3
	db = int32(uint32(S) >> (uint(da) % 32))
	dc = (db - int32(uint32(bu)>>(uint(da)%32))) * (1 - bv)
	if dc != 0 {
		dz = dc
		goto ad
	}
	T = db
	goto be
bh:
	if uint64(base.I64_reinterpret_f64(H)<<1) < 18437736874454810624 {
		goto bi
	}
	if base.F64_gt(H, float64(0)) == 0 {
		e = b
		f = g
		h = j
		goto a
	}
	goto b
bi:
	dg = bA & 3
	if base.F64_ge(H, float64(0)) == 0 {
		goto bj
	}
	if 1 < uint32(dg) {
		goto b
	}
	if base.F64_lt(H, float64(1.073741824e+09)) != 0 {
		e = b
		f = g
		h = j
		goto a
	}
bk:
	bB = 0
	p = m.Env.PyObject_RichCompare(m, b, d, bB)
	a = m.M
	if p == bB {
		bL = bB
		goto E
	}
	fn = m.G26
	if p == fn {
		goto ag
	}
	fo = m.G14
	if p == fo {
		goto ag
	}
	fp = m.G5
	if p != fp {
		goto bl
	}
ag:
	fq = m.G26
	aE = base.B2i32(p == fq)
bm:
	dh = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dh {
		s = aE
		goto c
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = di
	if di != 0 {
		s = aE
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	s = aE
	goto c
bj:
	if dg == 0 {
		e = b
		f = g
		h = j
		goto a
	}
	if base.F64_gt(H, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto bk
bl:
	fr = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	aE = fr
	goto bm
bg:
	fw = m.G42
	if R != fw {
		goto bn
	}
	if b == d {
		e = b
		f = g
		h = j
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fx = m.G42
	if dk != fx {
		goto bo
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aF < bC {
		goto bp
	}
	aG = bC
bq:
	if aG != 0 {
		goto br
	}
	if aF != 0 {
		e = b
		f = g
		h = j
		goto a
	}
	goto b
bn:
	fF = m.G38
	if R != fF {
		goto e
	}
	if b == d {
		e = b
		f = g
		h = j
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fG = m.G38
	if dp != fG {
		goto bs
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aL < bG {
		goto bt
	}
	aM = bG
bu:
	if aM != 0 {
		goto bv
	}
	if aL != 0 {
		e = b
		f = g
		h = j
		goto a
	}
	goto b
bo:
	fB = m.G38
	if dk != fB {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aI < bE {
		goto bw
	}
	aJ = bE
bx:
	if aJ != 0 {
		goto by
	}
	if aI != 0 {
		e = b
		f = g
		h = j
		goto a
	}
	goto b
br:
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	bD = fy - fz
	if aG < 2 {
		aH = bD
		goto ah
	}
	if bD != 0 {
		aH = bD
		goto ah
	}
	dl = 16
	fA = m.Env.Memcmp(m, b+dl, d+dl, aG)
	a = m.M
	aH = fA
ah:
	if aH != 0 {
		goto bz
	}
	dm = aF - bC
bA:
	if 0 <= dm {
		e = b
		f = g
		h = j
		goto a
	}
	goto b
bp:
	aG = aF
	goto bq
bz:
	dm = aH
	goto bA
by:
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	dn = *(*int32)(unsafe.Add(a, uint32(d)+20))
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	bF = fC - fD
	if aJ < 2 {
		aK = bF
		goto ai
	}
	if bF != 0 {
		aK = bF
		goto ai
	}
	fE = m.Env.Memcmp(m, b+16, dn, aJ)
	a = m.M
	aK = fE
ai:
	if aK != 0 {
		goto bB
	}
	do = aI - bE
bC:
	if 0 <= do {
		e = b
		f = g
		h = j
		goto a
	}
	goto b
bw:
	aJ = aI
	goto bx
bB:
	do = aK
	goto bC
bs:
	fK = m.G42
	if dp != fK {
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aO < bI {
		goto bD
	}
	aP = bI
bE:
	if aP != 0 {
		goto bF
	}
	if aO != 0 {
		e = b
		f = g
		h = j
		goto a
	}
	goto b
bv:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(dq))))
	dr = *(*int32)(unsafe.Add(a, uint32(d)+20))
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(dr))))
	bH = fH - fI
	if aM < 2 {
		aN = bH
		goto aj
	}
	if bH != 0 {
		aN = bH
		goto aj
	}
	fJ = m.Env.Memcmp(m, dq, dr, aM)
	a = m.M
	aN = fJ
aj:
	if aN != 0 {
		goto bG
	}
	ds = aL - bG
bH:
	if 0 <= ds {
		e = b
		f = g
		h = j
		goto a
	}
	goto b
bt:
	aM = aL
	goto bu
bG:
	ds = aN
	goto bH
bF:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	bJ = fL - fM
	if aP < 2 {
		aQ = bJ
		goto ak
	}
	if bJ != 0 {
		aQ = bJ
		goto ak
	}
	fN = m.Env.Memcmp(m, dt, d+16, aP)
	a = m.M
	aQ = fN
ak:
	if aQ != 0 {
		goto bI
	}
	du = aO - bI
bJ:
	if 0 <= du {
		e = b
		f = g
		h = j
		goto a
	}
	goto b
bD:
	aP = aO
	goto bE
bI:
	du = aQ
	goto bJ
a9:
	fS = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	aR = fS
	goto ba
a6:
	dy = 0 - U
	goto a7
aI:
	fY = m.G25
	if dH == fY {
		f7 = *(*float64)(unsafe.Add(a, uint32(b)+8))
		bM = base.F64_eq(f7, float64(0))
		goto R
	}
	dI = 0
	fZ = m.Env.PyObject_RichCompare(m, b, dG, int32(2))
	a = m.M
	dJ = Fn2717(m, fZ)
	a = m.M
	if dI <= dJ {
		bM = dJ
		goto R
	}
	bN = 1066
	bO = g
	bP = b
	bQ = dI
	goto C
aJ:
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dL
	if dL != 0 {
		W = b
		X = g
		t = g
		Y = b
		goto k
	}
	dM = b
	dN = g
	dO = g
	dP = b
	goto ab
aX:
	dY = 107070
	goto aY
}
func Fn3520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var be, dJ, b, dK, aF, aG, bf, dL, dM, y, ao, dN, dO, dP, ap, bg int32
	var E, bh, dQ, aH, dR, L, bi, aq, dS, dT, dU, bj, bk, bl, dV, dW int32
	var dX, bm, q, dY, dZ, aI, aJ, bn, bo, bp, bq, F, N, br, bs, c int32
	var bt, bu, bv, bw, r, bx, d0, aK, d1, O, by, bz, bA, d2, d3, d4 int32
	var aL, d5, P, aM, bB, bC, d6, aN, d7, Q, bD, bE, bF, d8, d9, ea int32
	var aO, eb, R, aP, bG, bH, ec, aQ, ed, S, bI, bJ, ee, ef, eg, bK int32
	var s, eh, ei, aR, aS, bL, bM, bN, bO, G, bP, T, bQ, i, bR, bS int32
	var bT, bU, bV, ej, ek, bW, bX, bY, bZ, aT, ar, el, b0, em, as, aU int32
	var at, au, b1, av, h, U, b2, z, w, aV, en, eo, b3, ep, aW, b4 int32
	var aX, b5, b6, aY, aZ, b7, b8, eq, er, es, b9, ca, et, eu, V, cb int32
	var cc, W, cd, ce, cf, ev, a0, ew, X, cg, ch, ex, ey, ez, ci, t int32
	var eA, eB, a1, a2, cj, ck, cl, cm, Y, cn, H, co, k, cp, cq, cr int32
	var cs, eC, eD, eE, eF, ct, cu, cv, cw, cx, cy, eG, a3, eH, Z, cz int32
	var cA, eI, eJ, eK, cB, u, eL, eM, a4, a5, cC, cD, cE, cF, I, cG int32
	var aa, cH, g, cI, cJ, cK, cL, a6, eN, eO, eP, eQ, cM, cN, cO, A int32
	var cP, cQ, eR, a7, eS, ab, cR, cS, eT, eU, eV, cT, a8, v, eW, eX int32
	var a9, ba, cU, cV, cW, cX, J, cY, ac, cZ, l, c0, c1, c2, c3, c4 int32
	var aw, c5, eY, c6, c7, ad, eZ, e0, c8, c9, da, db, B, dc, e1, ae int32
	var e2, e3, e4, e5, e6, j, dd, de, df, dg, e7, e8, dh, e9, fa, fb int32
	var af, ax, di, bb, dj, dk, ay, az, aA, fc, fd, dl, x, dm, dn, bc int32
	var ag, bd, do, dp, dq, dr, ah, ai, K, aj, ds, dt, ak, al, am, du int32
	var dv, dw, dx, dy, dz, d, e, f, dA, aB, aC, aD, n, o, p, dB int32
	var dC, C, D, dD, dE, aE, dF, dG, dH, an int32
	var fe, dI int64
	_, _, _, _ = dP, dU, eZ, fd
	be = 0
	dJ = m.G0
	b = dJ - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = be
	dK = m.G1
	fe = *(*int64)(unsafe.Add(a, uint32(dK)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fe
	if l3 == be {
		goto z
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aF < 0 {
		goto c
	}
	if aF == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto ap
	default:
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 48936
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq + 107070
	dS = m.G16
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, aq+106450, b)
	a = m.M
c:
	dH = m.G1
	Fn3396(m, dH+48913, 156, dH+2957)
	a = m.M
	an = 0
e:
	m.G0 = b + 64
	return an
f:
	if C == 0 {
		goto j
	}
	dD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dD {
		goto j
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dE
	if dE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aE == 0 {
		an = D
		goto e
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dF {
		an = D
		goto e
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dG
	if dG != 0 {
		an = D
		goto e
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	an = D
	goto e
b:
	dB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dB {
		C = n
		D = o
		goto f
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dC
	if dC != 0 {
		C = n
		D = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	C = n
	D = o
	goto f
k:
	if aD == 0 {
		C = aB
		D = aC
		goto f
	}
	n = aB
	o = aC
	p = aD
	goto b
a:
	dA = m.G1
	Fn3396(m, dA+48913, d, dA+2957)
	a = m.M
	aB = e
	aC = 0
	aD = f
	goto k
B:
	dz = 0
	d = 157
	e = dz
	f = dz
	goto a
l:
	dY = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dZ = m.G32
	if dY == dZ {
		goto ar
	}
	F = 0
	N = q
	br = b + 60
	bs = -2147483647
as:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	c = Fn3393(m, N, br, bs)
	a = m.M
	if F == 0 {
		goto m
	}
	bt = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bt {
		goto m
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bu
	if bu != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
m:
	bv = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bv {
		goto C
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bw
	if bw != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
C:
	r = 0
	if c != 0 {
		goto at
	}
	d = 157
	e = r
	f = 0
	goto a
au:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto av
	}
	dV = m.G20
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_GivenExceptionMatches(m, bl, dW)
	a = m.M
	if dX == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	bm = Fn3399(m, aH)
	a = m.M
	if bm == 0 {
		goto B
	}
	q = bm
	goto l
aw:
	if y == 0 {
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bj {
		goto c
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bk
	if bk != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
n:
	bh = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[33])))
	aH = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[34])))
	dR = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dQ, aH, dR)
	a = m.M
	if L == 0 {
		goto au
	}
	bi = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bi {
		q = L
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bi + 1
	q = L
	goto l
z:
	if l2 != 1 {
		goto aq
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bg {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bg + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	E = ap
	goto n
A:
	dL = m.G1
	dM = Fn3498(m, l3, l1+l2<<2, b+56, b+52, l2, aF, dL+48936)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if dM < 0 {
		goto aw
	}
	if l2 != 0 {
		E = y
		goto n
	}
	if y != 0 {
		E = y
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao + 48936
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao + 107070
	dN = m.G16
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_Format(m, dO, ao+106450, b+32)
	a = m.M
	goto c
ap:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	bf = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bf {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bf + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG
	goto A
ar:
	aI = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bn {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bn + 1
az:
	bo = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bo {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bo + 1
aA:
	bp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bp {
		goto D
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bq
	if bq != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	F = aJ
	N = aI
	br = b + 56
	bs = 2
	goto as
at:
	bx = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[33])))
	aK = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[35])))
	d1 = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, d0, aK, d1)
	a = m.M
	if O == 0 {
		goto aB
	}
	by = *(*int32)(unsafe.Add(a, uint32(O)))
	if by < 1073741824 {
		goto aC
	}
	if c != O {
		goto o
	}
d:
	bH = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[33])))
	aQ = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[36])))
	ed = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, ec, aQ, ed)
	a = m.M
	if S == 0 {
		goto aD
	}
	bI = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bI {
		s = S
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bI + 1
	s = S
E:
	eh = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ei = m.G32
	if eh == ei {
		goto aE
	}
	G = 0
	bP = b + 60
	T = s
	bQ = -2147483647
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	i = Fn3393(m, T, bP, bQ)
	a = m.M
	if G == 0 {
		goto p
	}
	bR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bR {
		goto p
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bS
	if bS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
p:
	bT = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bT {
		goto F
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bU
	if bU != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
F:
	if i != 0 {
		goto aG
	}
	d = 160
	e = 0
	f = c
	goto a
G:
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
	d = dw
	e = dx
	f = c
	goto a
q:
	du = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < du {
		d = ak
		e = al
		f = c
		goto a
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dv
	if dv != 0 {
		d = ak
		e = al
		f = c
		goto a
	}
	dw = ak
	dx = al
	dy = am
	goto G
g:
	ds = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ds {
		goto H
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dt
	if dt != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
H:
	if aj == 0 {
		d = ah
		e = ai
		f = c
		goto a
	}
	ak = ah
	al = ai
	am = aj
	goto q
I:
	do = *(*int32)(unsafe.Add(a, uint32(j)))
	if do <= 1073741823 {
		goto aH
	}
	d = 166
	e = 0
	f = c
	goto a
J:
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	n = 0
	o = bd
	p = c
	goto b
aI:
	fc = m.G5
	fd = Fn3414(m, j, fc, b+56)
	a = m.M
	dl = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+60)) = uint8(dl)
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == dl {
		goto I
	}
	dm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dm {
		goto K
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dn
	if dn != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	bc = 0
	ag = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ag {
		n = bc
		o = x
		p = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ag + 1
	if ag == 1073741823 {
		n = bc
		o = x
		p = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ag
	if ag != 0 {
		n = bc
		o = x
		p = c
		goto b
	}
	bd = x
	goto J
h:
	ah = ay
	ai = az
	K = aA
	aj = 0
	goto g
r:
	cy = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[33])))
	a3 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[37])))
	eH = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, eG, a3, eH)
	a = m.M
	if Z == 0 {
		goto aJ
	}
	cz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cz {
		u = Z
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cz + 1
	u = Z
L:
	eL = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eM = m.G32
	if eL == eM {
		goto aK
	}
	I = 0
	cG = b + 60
	aa = u
	cH = -2147483647
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	g = Fn3393(m, aa, cG, cH)
	a = m.M
	if I == 0 {
		goto s
	}
	cI = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cI {
		goto s
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cJ
	if cJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
s:
	cK = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cK {
		goto M
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cL
	if cL != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
M:
	a6 = 0
	if g != 0 {
		goto aM
	}
	d = 165
	e = a6
	f = c
	goto a
o:
	bC = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[33])))
	aN = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[38])))
	d7 = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, d6, aN, d7)
	a = m.M
	if Q == 0 {
		goto aN
	}
	bD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bD < 1073741824 {
		goto aO
	}
	if c == Q {
		goto d
	}
	goto r
N:
	if 1073741823 < aM {
		goto O
	}
	bB = aM + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bB
	if bB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	if c != P {
		goto o
	}
	goto d
aB:
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA == 0 {
		goto P
	}
	d2 = m.G20
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_GivenExceptionMatches(m, bA, d3)
	a = m.M
	if d4 != 0 {
		goto aP
	}
	d = 158
	e = r
	f = c
	goto a
aC:
	bz = by + 1
	*(*int32)(unsafe.Add(a, uint32(O))) = bz
	P = O
	aM = bz
	goto N
P:
	aL = Fn3399(m, aK)
	a = m.M
	if aL != 0 {
		goto aQ
	}
	d = 158
	e = r
	f = c
	goto a
aP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
aQ:
	d5 = *(*int32)(unsafe.Add(a, uint32(aL)))
	P = aL
	aM = d5
	goto N
O:
	if c == P {
		goto d
	}
	goto o
Q:
	if 1073741823 < aP {
		goto R
	}
	bG = aP + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bG
	if bG != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	if c != R {
		goto r
	}
	goto d
aN:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto S
	}
	d8 = m.G20
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_GivenExceptionMatches(m, bF, d9)
	a = m.M
	if ea != 0 {
		goto aR
	}
	d = 158
	e = r
	f = c
	goto a
aO:
	bE = bD + 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bE
	R = Q
	aP = bE
	goto Q
S:
	aO = Fn3399(m, aN)
	a = m.M
	if aO != 0 {
		goto aS
	}
	d = 158
	e = r
	f = c
	goto a
aR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
aS:
	eb = *(*int32)(unsafe.Add(a, uint32(aO)))
	R = aO
	aP = eb
	goto Q
R:
	if c != R {
		goto r
	}
	goto d
aD:
	bJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bJ == 0 {
		goto T
	}
	ee = m.G20
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_GivenExceptionMatches(m, bJ, ef)
	a = m.M
	if eg != 0 {
		goto aT
	}
	d = 160
	e = r
	f = c
	goto a
T:
	bK = Fn3399(m, aQ)
	a = m.M
	if bK != 0 {
		s = bK
		goto E
	}
	d = 160
	e = r
	f = c
	goto a
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
aE:
	aR = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bL {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bL + 1
aU:
	bM = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bM {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bM + 1
aV:
	bN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bN {
		goto U
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bO
	if bO != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
U:
	G = aS
	bP = b + 56
	T = aR
	bQ = 2
	goto aF
aG:
	bV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ej = m.G11
	if bV == ej {
		goto aW
	}
	ek = m.G13
	if bV != ek {
		goto aX
	}
aW:
	bW = *(*int32)(unsafe.Add(a, uint32(i)))
	if bW <= 1073741823 {
		goto aY
	}
	av = 0
	h = i
	U = 0
t:
	b2 = 0
	z = av
	w = b2
	aV = b2
aZ:
	if U != 0 {
		goto a0
	}
	en = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eo = m.G11
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if en != eo {
		goto a1
	}
	if b3 <= z {
		goto i
	}
	ep = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(ep+z<<2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if b4 < 1073741824 {
		b6 = b4
		aY = aW
		goto V
	}
	aZ = aW
W:
	cc = z + 1
	W = aZ
a2:
	if w == 0 {
		goto u
	}
	cd = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cd {
		goto u
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ce
	if ce != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	cf = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[33])))
	a0 = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[39])))
	ew = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, ev, a0, ew)
	a = m.M
	if X == 0 {
		goto a3
	}
	cg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cg {
		t = X
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cg + 1
	t = X
X:
	eA = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eB = m.G32
	if eA == eB {
		goto a4
	}
	Y = t
	cn = -2147483647
	H = 0
	co = b + 60
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	k = Fn3393(m, Y, co, cn)
	a = m.M
	if H == 0 {
		goto v
	}
	cp = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cp {
		goto v
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cq
	if cq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
v:
	cr = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cr {
		goto Y
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cs
	if cs != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
Y:
	if k == 0 {
		goto w
	}
	eC = m.G26
	if k == eC {
		goto Z
	}
	eD = m.G14
	if k == eD {
		goto Z
	}
	eE = m.G5
	if k != eE {
		goto a6
	}
Z:
	eF = m.G26
	cu = base.B2i32(k == eF)
a7:
	cv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cv {
		goto aa
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cw
	if cw != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aa:
	if cu != 0 {
		goto a8
	}
	cx = aV
a9:
	z = cc
	w = W
	aV = cx
	goto aZ
ab:
	if 1073741823 < aU {
		av = as
		h = at
		U = au
		goto t
	}
	b1 = aU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b1
	if b1 != 0 {
		av = as
		h = at
		U = au
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	av = as
	h = at
	U = au
	goto t
aX:
	bZ = 160
	aT = 0
	ar = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if ar == aT {
		ay = bZ
		az = aT
		aA = i
		goto h
	}
	el = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(el)+112))
	if b0 == 0 {
		ah = bZ
		ai = aT
		K = i
		aj = ar
		goto g
	}
	em = *(*int32)(unsafe.Add(a, uint32(i)))
	as = -1
	aU = em
	at = ar
	au = b0
	goto ab
aY:
	bX = bW + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bX
	bY = 0
	as = bY
	aU = bX
	at = i
	au = bY
	goto ab
ba:
	ak = 161
	al = W
	am = h
	goto q
i:
	b9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b9 {
		goto ac
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ca
	if ca != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ac:
	et = m.G14
	eu = m.G26
	if aV != 0 {
		goto bb
	}
	V = et
bc:
	cb = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cb {
		aB = w
		aC = V
		aD = c
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cb + 1
	aB = w
	aC = V
	aD = c
	goto k
a0:
	b7 = m.T0[U].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if b7 != 0 {
		cc = z
		W = b7
		goto a2
	}
	b8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b8 == 0 {
		goto i
	}
	eq = m.G15
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = Fn3420(m, b8, er)
	a = m.M
	if es != 0 {
		goto bd
	}
	ak = 160
	al = w
	am = h
	goto q
V:
	*(*int32)(unsafe.Add(a, uint32(aY))) = b6 + 1
	aZ = aY
	goto W
a1:
	if b3 <= z {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(h+16+z<<2)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < b5 {
		aZ = aX
		goto W
	}
	b6 = b5
	aY = aX
	goto V
bd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
bb:
	V = eu
	goto bc
w:
	goto ba
a3:
	ch = m.Env.PyErr_Occurred(m)
	a = m.M
	if ch == 0 {
		goto be
	}
	ex = m.G20
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = m.Env.PyErr_GivenExceptionMatches(m, ch, ey)
	a = m.M
	if ez == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	ci = Fn3399(m, a0)
	a = m.M
	if ci == 0 {
		goto w
	}
	t = ci
	goto X
a4:
	a1 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cj {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = cj + 1
bf:
	ck = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ck {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = ck + 1
bg:
	cl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cl {
		goto ad
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cm
	if cm != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ad:
	Y = a1
	cn = 2
	H = a2
	co = b + 56
	goto a5
a6:
	ct = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= ct {
		cu = ct
		goto a7
	}
	ah = 161
	ai = W
	K = k
	aj = h
	goto g
a8:
	cx = 1
	goto a9
aJ:
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA == 0 {
		goto ae
	}
	eI = m.G20
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_GivenExceptionMatches(m, cA, eJ)
	a = m.M
	if eK != 0 {
		goto bh
	}
	d = 165
	e = r
	f = c
	goto a
ae:
	cB = Fn3399(m, a3)
	a = m.M
	if cB != 0 {
		u = cB
		goto L
	}
	d = 165
	e = r
	f = c
	goto a
bh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ae
aK:
	a4 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cC {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cC + 1
bi:
	cD = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < cD {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = cD + 1
bj:
	cE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cE {
		goto af
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cF
	if cF != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
af:
	I = a5
	cG = b + 56
	aa = a4
	cH = 2
	goto aL
aM:
	eN = m.G26
	if g == eN {
		goto ag
	}
	eO = m.G14
	if g == eO {
		goto ag
	}
	eP = m.G5
	if g != eP {
		goto bk
	}
ag:
	eQ = m.G26
	cO = base.B2i32(g == eQ)
bl:
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if cO == 0 {
		goto bm
	}
	if 1073741823 < A {
		goto ah
	}
	cP = A + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cP
	if cP != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ah:
	cQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[33])))
	a7 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[36])))
	eS = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, eR, a7, eS)
	a = m.M
	if ab == 0 {
		goto bn
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cR {
		v = ab
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cR + 1
	v = ab
ai:
	eW = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eX = m.G32
	if eW == eX {
		goto bo
	}
	J = 0
	cY = b + 60
	ac = v
	cZ = -2147483647
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	l = Fn3393(m, ac, cY, cZ)
	a = m.M
	if J == 0 {
		goto x
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c0 {
		goto x
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c1
	if c1 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
x:
	c2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c2 {
		goto aj
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = c3
	if c3 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aj:
	if l != 0 {
		goto bq
	}
	d = 167
	e = 0
	f = c
	goto a
bk:
	cM = 0
	cN = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if cM <= cN {
		cO = cN
		goto bl
	}
	ah = 165
	ai = 0
	K = g
	aj = cM
	goto g
bm:
	a8 = 0
	if 1073741823 < A {
		n = a8
		o = g
		p = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = A + 1
	if A == 1073741823 {
		n = a8
		o = g
		p = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = A
	if A == 0 {
		bd = g
		goto J
	}
	n = a8
	o = g
	p = c
	goto b
bn:
	cS = m.Env.PyErr_Occurred(m)
	a = m.M
	if cS == 0 {
		goto ak
	}
	eT = m.G20
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = m.Env.PyErr_GivenExceptionMatches(m, cS, eU)
	a = m.M
	if eV != 0 {
		goto br
	}
	d = 167
	e = a6
	f = c
	goto a
ak:
	cT = Fn3399(m, a7)
	a = m.M
	if cT != 0 {
		v = cT
		goto ai
	}
	d = 167
	e = a6
	f = c
	goto a
br:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
bo:
	a9 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cU {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cU + 1
bs:
	cV = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cV {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cV + 1
bt:
	cW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cW {
		goto al
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cX
	if cX != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
al:
	J = ba
	cY = b + 56
	ac = a9
	cZ = 2
	goto bp
bq:
	c4 = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[40])))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[41])))
	if c5 < 1 {
		goto am
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	if eY != 16 {
		goto am
	}
	c6 = m.G1
	c7 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[41]))) = c7
	ad = *(*int32)(unsafe.Add(a, uint32(c6+933444+c7<<2)+832))
	dI = 0
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = dI
	*(*int64)(unsafe.Add(a, uint32(ad))) = dI
	eZ = m.Env.PyObject_Init(m, ad, aw)
	a = m.M
	m.Env.PyObject_GC_Track(m, ad)
	a = m.M
	B = ad
bu:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = l
	dc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dc {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = dc + 1
bv:
	e1 = m.G2
	ae = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[42])))
	e3 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[43])))
	e4 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[44])))
	e5 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[45])))
	e6 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[46])))
	j = Fn3401(m, e2, e1+1757, e3, B, e4, e5, e6)
	a = m.M
	if j == 0 {
		af = B
		goto y
	}
	dd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dd {
		goto an
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = de
	if de != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
an:
	df = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < df {
		goto ao
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dg
	if dg != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ao:
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+60)))
	e8 = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+60)) = uint8(e8)
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dh
	if e7 == dh {
		goto aI
	}
	e9 = m.G1
	fa = m.G34
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	m.Env.PyErr_SetString(m, fb, e9+57949)
	a = m.M
	goto I
y:
	ax = 166
	di = m.G1
	Fn3396(m, di+35544, ax, di+2957)
	a = m.M
	bb = 0
	dj = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dj {
		ay = ax
		az = bb
		aA = l
		goto h
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dk
	if dk != 0 {
		ay = ax
		az = bb
		aA = l
		goto h
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	ay = ax
	az = bb
	aA = l
	goto h
am:
	e0 = *(*int32)(unsafe.Add(a, uint32(aw)+152))
	c8 = m.T0[e0].(func(*base.Module, int32, int32) int32)(m, aw, 0)
	a = m.M
	if c8 != 0 {
		B = c8
		goto bu
	}
	c9 = m.G5
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < da {
		af = c9
		goto y
	}
	db = m.G5
	*(*int32)(unsafe.Add(a, uint32(db))) = da + 1
	af = db
	goto y
aH:
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dp
	dq = 166
	dr = 0
	if dp != 0 {
		d = dq
		e = dr
		f = c
		goto a
	}
	dw = dq
	dx = dr
	dy = j
	goto G
}
func Fn3522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var be, dJ, b, dK, aF, aG, bf, dL, dM, y, ao, dN, dO, dP, ap, bg int32
	var E, bh, dQ, aH, dR, L, bi, aq, dS, dT, dU, bj, bk, bl, dV, dW int32
	var dX, bm, q, dY, dZ, aI, aJ, bn, bo, bp, bq, F, N, br, bs, c int32
	var bt, bu, bv, bw, r, bx, d0, aK, d1, O, by, bz, bA, d2, d3, d4 int32
	var aL, d5, P, aM, bB, bC, d6, aN, d7, Q, bD, bE, bF, d8, d9, ea int32
	var aO, eb, R, aP, bG, bH, ec, aQ, ed, S, bI, bJ, ee, ef, eg, bK int32
	var s, eh, ei, aR, aS, bL, bM, bN, bO, G, bP, T, bQ, i, bR, bS int32
	var bT, bU, bV, ej, ek, bW, bX, bY, bZ, aT, ar, el, b0, em, as, aU int32
	var at, au, b1, av, h, U, b2, z, w, aV, en, eo, b3, ep, aW, b4 int32
	var aX, b5, b6, aY, aZ, b7, b8, eq, er, es, b9, ca, et, eu, V, cb int32
	var cc, W, cd, ce, cf, ev, a0, ew, X, cg, ch, ex, ey, ez, ci, t int32
	var eA, eB, a1, a2, cj, ck, cl, cm, Y, cn, H, co, k, cp, cq, cr int32
	var cs, eC, eD, eE, eF, ct, cu, cv, cw, cx, cy, eG, a3, eH, Z, cz int32
	var cA, eI, eJ, eK, cB, u, eL, eM, a4, a5, cC, cD, cE, cF, I, cG int32
	var aa, cH, g, cI, cJ, cK, cL, a6, eN, eO, eP, eQ, cM, cN, cO, A int32
	var cP, cQ, eR, a7, eS, ab, cR, cS, eT, eU, eV, cT, a8, v, eW, eX int32
	var a9, ba, cU, cV, cW, cX, J, cY, ac, cZ, l, c0, c1, c2, c3, c4 int32
	var aw, c5, eY, c6, c7, ad, eZ, e0, c8, c9, da, db, B, dc, e1, ae int32
	var e2, e3, e4, e5, e6, j, dd, de, df, dg, e7, e8, dh, e9, fa, fb int32
	var af, ax, di, bb, dj, dk, ay, az, aA, fc, fd, dl, x, dm, dn, bc int32
	var ag, bd, do, dp, dq, dr, ah, ai, K, aj, ds, dt, ak, al, am, du int32
	var dv, dw, dx, dy, dz, d, e, f, dA, aB, aC, aD, n, o, p, dB int32
	var dC, C, D, dD, dE, aE, dF, dG, dH, an int32
	var fe, dI int64
	_, _, _, _ = dP, dU, eZ, fd
	be = 0
	dJ = m.G0
	b = dJ - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = be
	dK = m.G1
	fe = *(*int64)(unsafe.Add(a, uint32(dK)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fe
	if l3 == be {
		goto z
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aF < 0 {
		goto c
	}
	if aF == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto ap
	default:
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 48988
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq + 107070
	dS = m.G16
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, aq+106450, b)
	a = m.M
c:
	dH = m.G1
	Fn3396(m, dH+48965, 171, dH+2957)
	a = m.M
	an = 0
e:
	m.G0 = b + 64
	return an
f:
	if C == 0 {
		goto j
	}
	dD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dD {
		goto j
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dE
	if dE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aE == 0 {
		an = D
		goto e
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dF {
		an = D
		goto e
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dG
	if dG != 0 {
		an = D
		goto e
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	an = D
	goto e
b:
	dB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dB {
		C = n
		D = o
		goto f
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dC
	if dC != 0 {
		C = n
		D = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	C = n
	D = o
	goto f
k:
	if aD == 0 {
		C = aB
		D = aC
		goto f
	}
	n = aB
	o = aC
	p = aD
	goto b
a:
	dA = m.G1
	Fn3396(m, dA+48965, d, dA+2957)
	a = m.M
	aB = e
	aC = 0
	aD = f
	goto k
B:
	dz = 0
	d = 172
	e = dz
	f = dz
	goto a
l:
	dY = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dZ = m.G32
	if dY == dZ {
		goto ar
	}
	F = 0
	N = q
	br = b + 60
	bs = -2147483647
as:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	c = Fn3393(m, N, br, bs)
	a = m.M
	if F == 0 {
		goto m
	}
	bt = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bt {
		goto m
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bu
	if bu != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
m:
	bv = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bv {
		goto C
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bw
	if bw != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
C:
	r = 0
	if c != 0 {
		goto at
	}
	d = 172
	e = r
	f = 0
	goto a
au:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto av
	}
	dV = m.G20
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_GivenExceptionMatches(m, bl, dW)
	a = m.M
	if dX == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	bm = Fn3399(m, aH)
	a = m.M
	if bm == 0 {
		goto B
	}
	q = bm
	goto l
aw:
	if y == 0 {
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bj {
		goto c
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bk
	if bk != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
n:
	bh = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[33])))
	aH = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[34])))
	dR = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dQ, aH, dR)
	a = m.M
	if L == 0 {
		goto au
	}
	bi = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bi {
		q = L
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bi + 1
	q = L
	goto l
z:
	if l2 != 1 {
		goto aq
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bg {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bg + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	E = ap
	goto n
A:
	dL = m.G1
	dM = Fn3498(m, l3, l1+l2<<2, b+56, b+52, l2, aF, dL+48988)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if dM < 0 {
		goto aw
	}
	if l2 != 0 {
		E = y
		goto n
	}
	if y != 0 {
		E = y
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao + 48988
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao + 107070
	dN = m.G16
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_Format(m, dO, ao+106450, b+32)
	a = m.M
	goto c
ap:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	bf = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bf {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bf + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG
	goto A
ar:
	aI = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bn {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bn + 1
az:
	bo = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bo {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bo + 1
aA:
	bp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bp {
		goto D
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bq
	if bq != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	F = aJ
	N = aI
	br = b + 56
	bs = 2
	goto as
at:
	bx = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[33])))
	aK = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[35])))
	d1 = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, d0, aK, d1)
	a = m.M
	if O == 0 {
		goto aB
	}
	by = *(*int32)(unsafe.Add(a, uint32(O)))
	if by < 1073741824 {
		goto aC
	}
	if c != O {
		goto o
	}
d:
	bH = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[33])))
	aQ = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[36])))
	ed = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, ec, aQ, ed)
	a = m.M
	if S == 0 {
		goto aD
	}
	bI = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bI {
		s = S
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bI + 1
	s = S
E:
	eh = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ei = m.G32
	if eh == ei {
		goto aE
	}
	G = 0
	bP = b + 60
	T = s
	bQ = -2147483647
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	i = Fn3393(m, T, bP, bQ)
	a = m.M
	if G == 0 {
		goto p
	}
	bR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bR {
		goto p
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bS
	if bS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
p:
	bT = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bT {
		goto F
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bU
	if bU != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
F:
	if i != 0 {
		goto aG
	}
	d = 175
	e = 0
	f = c
	goto a
G:
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
	d = dw
	e = dx
	f = c
	goto a
q:
	du = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < du {
		d = ak
		e = al
		f = c
		goto a
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dv
	if dv != 0 {
		d = ak
		e = al
		f = c
		goto a
	}
	dw = ak
	dx = al
	dy = am
	goto G
g:
	ds = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ds {
		goto H
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dt
	if dt != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
H:
	if aj == 0 {
		d = ah
		e = ai
		f = c
		goto a
	}
	ak = ah
	al = ai
	am = aj
	goto q
I:
	do = *(*int32)(unsafe.Add(a, uint32(j)))
	if do <= 1073741823 {
		goto aH
	}
	d = 181
	e = 0
	f = c
	goto a
J:
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	n = 0
	o = bd
	p = c
	goto b
aI:
	fc = m.G5
	fd = Fn3414(m, j, fc, b+56)
	a = m.M
	dl = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+60)) = uint8(dl)
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == dl {
		goto I
	}
	dm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dm {
		goto K
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dn
	if dn != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	bc = 0
	ag = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ag {
		n = bc
		o = x
		p = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ag + 1
	if ag == 1073741823 {
		n = bc
		o = x
		p = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ag
	if ag != 0 {
		n = bc
		o = x
		p = c
		goto b
	}
	bd = x
	goto J
h:
	ah = ay
	ai = az
	K = aA
	aj = 0
	goto g
r:
	cy = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[33])))
	a3 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[37])))
	eH = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, eG, a3, eH)
	a = m.M
	if Z == 0 {
		goto aJ
	}
	cz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cz {
		u = Z
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cz + 1
	u = Z
L:
	eL = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eM = m.G32
	if eL == eM {
		goto aK
	}
	I = 0
	cG = b + 60
	aa = u
	cH = -2147483647
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	g = Fn3393(m, aa, cG, cH)
	a = m.M
	if I == 0 {
		goto s
	}
	cI = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cI {
		goto s
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cJ
	if cJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
s:
	cK = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cK {
		goto M
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cL
	if cL != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
M:
	a6 = 0
	if g != 0 {
		goto aM
	}
	d = 180
	e = a6
	f = c
	goto a
o:
	bC = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[33])))
	aN = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[38])))
	d7 = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, d6, aN, d7)
	a = m.M
	if Q == 0 {
		goto aN
	}
	bD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bD < 1073741824 {
		goto aO
	}
	if c == Q {
		goto d
	}
	goto r
N:
	if 1073741823 < aM {
		goto O
	}
	bB = aM + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bB
	if bB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	if c != P {
		goto o
	}
	goto d
aB:
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA == 0 {
		goto P
	}
	d2 = m.G20
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_GivenExceptionMatches(m, bA, d3)
	a = m.M
	if d4 != 0 {
		goto aP
	}
	d = 173
	e = r
	f = c
	goto a
aC:
	bz = by + 1
	*(*int32)(unsafe.Add(a, uint32(O))) = bz
	P = O
	aM = bz
	goto N
P:
	aL = Fn3399(m, aK)
	a = m.M
	if aL != 0 {
		goto aQ
	}
	d = 173
	e = r
	f = c
	goto a
aP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
aQ:
	d5 = *(*int32)(unsafe.Add(a, uint32(aL)))
	P = aL
	aM = d5
	goto N
O:
	if c == P {
		goto d
	}
	goto o
Q:
	if 1073741823 < aP {
		goto R
	}
	bG = aP + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bG
	if bG != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	if c != R {
		goto r
	}
	goto d
aN:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto S
	}
	d8 = m.G20
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_GivenExceptionMatches(m, bF, d9)
	a = m.M
	if ea != 0 {
		goto aR
	}
	d = 173
	e = r
	f = c
	goto a
aO:
	bE = bD + 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bE
	R = Q
	aP = bE
	goto Q
S:
	aO = Fn3399(m, aN)
	a = m.M
	if aO != 0 {
		goto aS
	}
	d = 173
	e = r
	f = c
	goto a
aR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
aS:
	eb = *(*int32)(unsafe.Add(a, uint32(aO)))
	R = aO
	aP = eb
	goto Q
R:
	if c != R {
		goto r
	}
	goto d
aD:
	bJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bJ == 0 {
		goto T
	}
	ee = m.G20
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_GivenExceptionMatches(m, bJ, ef)
	a = m.M
	if eg != 0 {
		goto aT
	}
	d = 175
	e = r
	f = c
	goto a
T:
	bK = Fn3399(m, aQ)
	a = m.M
	if bK != 0 {
		s = bK
		goto E
	}
	d = 175
	e = r
	f = c
	goto a
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
aE:
	aR = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bL {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bL + 1
aU:
	bM = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bM {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bM + 1
aV:
	bN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bN {
		goto U
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bO
	if bO != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
U:
	G = aS
	bP = b + 56
	T = aR
	bQ = 2
	goto aF
aG:
	bV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ej = m.G11
	if bV == ej {
		goto aW
	}
	ek = m.G13
	if bV != ek {
		goto aX
	}
aW:
	bW = *(*int32)(unsafe.Add(a, uint32(i)))
	if bW <= 1073741823 {
		goto aY
	}
	av = 0
	h = i
	U = 0
t:
	b2 = 0
	z = av
	w = b2
	aV = b2
aZ:
	if U != 0 {
		goto a0
	}
	en = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eo = m.G11
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if en != eo {
		goto a1
	}
	if b3 <= z {
		goto i
	}
	ep = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(ep+z<<2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if b4 < 1073741824 {
		b6 = b4
		aY = aW
		goto V
	}
	aZ = aW
W:
	cc = z + 1
	W = aZ
a2:
	if w == 0 {
		goto u
	}
	cd = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cd {
		goto u
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ce
	if ce != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	cf = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[33])))
	a0 = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[47])))
	ew = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, ev, a0, ew)
	a = m.M
	if X == 0 {
		goto a3
	}
	cg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cg {
		t = X
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cg + 1
	t = X
X:
	eA = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eB = m.G32
	if eA == eB {
		goto a4
	}
	Y = t
	cn = -2147483647
	H = 0
	co = b + 60
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	k = Fn3393(m, Y, co, cn)
	a = m.M
	if H == 0 {
		goto v
	}
	cp = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cp {
		goto v
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cq
	if cq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
v:
	cr = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cr {
		goto Y
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cs
	if cs != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
Y:
	if k == 0 {
		goto w
	}
	eC = m.G26
	if k == eC {
		goto Z
	}
	eD = m.G14
	if k == eD {
		goto Z
	}
	eE = m.G5
	if k != eE {
		goto a6
	}
Z:
	eF = m.G26
	cu = base.B2i32(k == eF)
a7:
	cv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cv {
		goto aa
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cw
	if cw != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aa:
	if cu != 0 {
		goto a8
	}
	cx = aV
a9:
	z = cc
	w = W
	aV = cx
	goto aZ
ab:
	if 1073741823 < aU {
		av = as
		h = at
		U = au
		goto t
	}
	b1 = aU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b1
	if b1 != 0 {
		av = as
		h = at
		U = au
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	av = as
	h = at
	U = au
	goto t
aX:
	bZ = 175
	aT = 0
	ar = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if ar == aT {
		ay = bZ
		az = aT
		aA = i
		goto h
	}
	el = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(el)+112))
	if b0 == 0 {
		ah = bZ
		ai = aT
		K = i
		aj = ar
		goto g
	}
	em = *(*int32)(unsafe.Add(a, uint32(i)))
	as = -1
	aU = em
	at = ar
	au = b0
	goto ab
aY:
	bX = bW + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bX
	bY = 0
	as = bY
	aU = bX
	at = i
	au = bY
	goto ab
ba:
	ak = 176
	al = W
	am = h
	goto q
i:
	b9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b9 {
		goto ac
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ca
	if ca != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ac:
	et = m.G14
	eu = m.G26
	if aV != 0 {
		goto bb
	}
	V = et
bc:
	cb = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cb {
		aB = w
		aC = V
		aD = c
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cb + 1
	aB = w
	aC = V
	aD = c
	goto k
a0:
	b7 = m.T0[U].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if b7 != 0 {
		cc = z
		W = b7
		goto a2
	}
	b8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b8 == 0 {
		goto i
	}
	eq = m.G15
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = Fn3420(m, b8, er)
	a = m.M
	if es != 0 {
		goto bd
	}
	ak = 175
	al = w
	am = h
	goto q
V:
	*(*int32)(unsafe.Add(a, uint32(aY))) = b6 + 1
	aZ = aY
	goto W
a1:
	if b3 <= z {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(h+16+z<<2)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < b5 {
		aZ = aX
		goto W
	}
	b6 = b5
	aY = aX
	goto V
bd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
bb:
	V = eu
	goto bc
w:
	goto ba
a3:
	ch = m.Env.PyErr_Occurred(m)
	a = m.M
	if ch == 0 {
		goto be
	}
	ex = m.G20
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = m.Env.PyErr_GivenExceptionMatches(m, ch, ey)
	a = m.M
	if ez == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	ci = Fn3399(m, a0)
	a = m.M
	if ci == 0 {
		goto w
	}
	t = ci
	goto X
a4:
	a1 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cj {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = cj + 1
bf:
	ck = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ck {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = ck + 1
bg:
	cl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cl {
		goto ad
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cm
	if cm != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ad:
	Y = a1
	cn = 2
	H = a2
	co = b + 56
	goto a5
a6:
	ct = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= ct {
		cu = ct
		goto a7
	}
	ah = 176
	ai = W
	K = k
	aj = h
	goto g
a8:
	cx = 1
	goto a9
aJ:
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA == 0 {
		goto ae
	}
	eI = m.G20
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_GivenExceptionMatches(m, cA, eJ)
	a = m.M
	if eK != 0 {
		goto bh
	}
	d = 180
	e = r
	f = c
	goto a
ae:
	cB = Fn3399(m, a3)
	a = m.M
	if cB != 0 {
		u = cB
		goto L
	}
	d = 180
	e = r
	f = c
	goto a
bh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ae
aK:
	a4 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cC {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cC + 1
bi:
	cD = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < cD {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = cD + 1
bj:
	cE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cE {
		goto af
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cF
	if cF != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
af:
	I = a5
	cG = b + 56
	aa = a4
	cH = 2
	goto aL
aM:
	eN = m.G26
	if g == eN {
		goto ag
	}
	eO = m.G14
	if g == eO {
		goto ag
	}
	eP = m.G5
	if g != eP {
		goto bk
	}
ag:
	eQ = m.G26
	cO = base.B2i32(g == eQ)
bl:
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if cO == 0 {
		goto bm
	}
	if 1073741823 < A {
		goto ah
	}
	cP = A + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cP
	if cP != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ah:
	cQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[33])))
	a7 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[36])))
	eS = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, eR, a7, eS)
	a = m.M
	if ab == 0 {
		goto bn
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cR {
		v = ab
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cR + 1
	v = ab
ai:
	eW = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eX = m.G32
	if eW == eX {
		goto bo
	}
	J = 0
	cY = b + 60
	ac = v
	cZ = -2147483647
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	l = Fn3393(m, ac, cY, cZ)
	a = m.M
	if J == 0 {
		goto x
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c0 {
		goto x
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c1
	if c1 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
x:
	c2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c2 {
		goto aj
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = c3
	if c3 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aj:
	if l != 0 {
		goto bq
	}
	d = 182
	e = 0
	f = c
	goto a
bk:
	cM = 0
	cN = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if cM <= cN {
		cO = cN
		goto bl
	}
	ah = 180
	ai = 0
	K = g
	aj = cM
	goto g
bm:
	a8 = 0
	if 1073741823 < A {
		n = a8
		o = g
		p = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = A + 1
	if A == 1073741823 {
		n = a8
		o = g
		p = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = A
	if A == 0 {
		bd = g
		goto J
	}
	n = a8
	o = g
	p = c
	goto b
bn:
	cS = m.Env.PyErr_Occurred(m)
	a = m.M
	if cS == 0 {
		goto ak
	}
	eT = m.G20
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = m.Env.PyErr_GivenExceptionMatches(m, cS, eU)
	a = m.M
	if eV != 0 {
		goto br
	}
	d = 182
	e = a6
	f = c
	goto a
ak:
	cT = Fn3399(m, a7)
	a = m.M
	if cT != 0 {
		v = cT
		goto ai
	}
	d = 182
	e = a6
	f = c
	goto a
br:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
bo:
	a9 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cU {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cU + 1
bs:
	cV = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cV {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cV + 1
bt:
	cW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cW {
		goto al
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cX
	if cX != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
al:
	J = ba
	cY = b + 56
	ac = a9
	cZ = 2
	goto bp
bq:
	c4 = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[48])))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[49])))
	if c5 < 1 {
		goto am
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	if eY != 16 {
		goto am
	}
	c6 = m.G1
	c7 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[49]))) = c7
	ad = *(*int32)(unsafe.Add(a, uint32(c6+933444+c7<<2)+868))
	dI = 0
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = dI
	*(*int64)(unsafe.Add(a, uint32(ad))) = dI
	eZ = m.Env.PyObject_Init(m, ad, aw)
	a = m.M
	m.Env.PyObject_GC_Track(m, ad)
	a = m.M
	B = ad
bu:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = l
	dc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dc {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = dc + 1
bv:
	e1 = m.G2
	ae = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[42])))
	e3 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[50])))
	e4 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[44])))
	e5 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[51])))
	e6 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[46])))
	j = Fn3401(m, e2, e1+1758, e3, B, e4, e5, e6)
	a = m.M
	if j == 0 {
		af = B
		goto y
	}
	dd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dd {
		goto an
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = de
	if de != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
an:
	df = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < df {
		goto ao
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dg
	if dg != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ao:
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+60)))
	e8 = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+60)) = uint8(e8)
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dh
	if e7 == dh {
		goto aI
	}
	e9 = m.G1
	fa = m.G34
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	m.Env.PyErr_SetString(m, fb, e9+57949)
	a = m.M
	goto I
y:
	ax = 181
	di = m.G1
	Fn3396(m, di+35604, ax, di+2957)
	a = m.M
	bb = 0
	dj = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dj {
		ay = ax
		az = bb
		aA = l
		goto h
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dk
	if dk != 0 {
		ay = ax
		az = bb
		aA = l
		goto h
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	ay = ax
	az = bb
	aA = l
	goto h
am:
	e0 = *(*int32)(unsafe.Add(a, uint32(aw)+152))
	c8 = m.T0[e0].(func(*base.Module, int32, int32) int32)(m, aw, 0)
	a = m.M
	if c8 != 0 {
		B = c8
		goto bu
	}
	c9 = m.G5
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < da {
		af = c9
		goto y
	}
	db = m.G5
	*(*int32)(unsafe.Add(a, uint32(db))) = da + 1
	af = db
	goto y
aH:
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dp
	dq = 181
	dr = 0
	if dp != 0 {
		d = dq
		e = dr
		f = c
		goto a
	}
	dw = dq
	dx = dr
	dy = j
	goto G
}
func Fn5942(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, cc, b, cd, c, v, w, aw, ce, cf, cg, x, ax, ch, y, ay int32
	var ci, z, az, cj, A, aA, ck, B, aB, cl, C, aC, cm, D, aD, cn int32
	var E, aE, co, cp, aF, cq, cr, cs, ct, aG, cu, cv, cw, cx, aH, cy int32
	var cz, cA, cB, aI, cC, cD, cE, cF, aJ, cG, cH, cI, cJ, aK, cK, cL int32
	var cM, cN, aL, cO, cP, cQ, cR, aM, cS, cT, cU, F, aN, cV, G, aO int32
	var cW, H, aP, cX, I, aQ, cY, J, aR, cZ, K, aS, c0, L, aT, c1 int32
	var N, aU, c2, O, aV, c3, P, aW, c4, Q, aX, c5, c6, aY, c7, c8 int32
	var c9, R, aZ, da, db, a0, dc, dd, a1, o, a2, S, a3, T, a4, U int32
	var a5, V, de, W, a6, df, X, a7, dg, Y, a8, dh, Z, a9, di, aa int32
	var ba, dj, ab, bb, dk, ac, bc, dl, dm, bd, dn, do, dp, dq, be, dr int32
	var ds, dt, du, bf, dv, dw, dx, dy, bg, dz, dA, dB, dC, bh, dD, dE int32
	var dF, dG, bi, dH, dI, dJ, dK, bj, dL, dM, dN, dO, bk, dP, dQ, dR int32
	var ad, bl, dS, ae, bm, dT, af, bn, dU, ag, bo, dV, ah, bp, dW, ai int32
	var bq, dX, aj, br, dY, ak, bs, dZ, al, bt, d0, am, bu, d1, an, bv int32
	var d2, d3, bw, d4, d5, d6, ao, bx, d7, d8, by, d9, ea, bz, p, bA int32
	var i, eb, bB, bC, ec, ed, ee, ap, q, bD, bE, bF, bG, j, aq, bH int32
	var ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu int32
	var ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, ar int32
	var eK, k, bI, bJ, eL, eM, eN, bK, e, eO, bL, eP, bM, eQ, eR, g int32
	var r, bN, eS, eT, l, n, bO, bP, as, at, bQ, bR, f, d, s, t int32
	var eU, h, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5 int32
	var b6, b7, au, u, b8, b9, ca, cb int32
	_ = ee
	av = 0
	cc = m.G0
	b = cc - 288
	m.G0 = b
	base.MemoryFill(m, b+32, av, int32(124))
	cd = m.G1
	base.MemoryCopy(m, b+160, cd+795312, int32(128))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == av {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto k
	}
	if v == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 456
	eb = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eb
	if -1 < l2 {
		goto u
	}
	bB = i + 8549
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bB
	if -1 < l2 {
		goto w
	}
	bC = i + 29262
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bC
	ec = m.G16
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_Format(m, ed, i+106450, b)
	a = m.M
k:
	ap = 0
y:
	q = *(*int32)(unsafe.Add(a, uint32(b+32+ap)))
	if q == 0 {
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bD {
		goto c
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bE
	if bE != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
c:
	bF = ap + 4
	if bF != 124 {
		ap = bF
		goto y
	}
	bG = m.G1
	Fn5882(m, bG+432, 375, bG+1538)
	a = m.M
	cb = 0
z:
	m.G0 = b + 288
	return cb
d:
	bH = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(b)+148))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+144))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+128))
	el = *(*int32)(unsafe.Add(a, uint32(b)+124))
	em = *(*int32)(unsafe.Add(a, uint32(b)+120))
	en = *(*int32)(unsafe.Add(a, uint32(b)+116))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	er = *(*int32)(unsafe.Add(a, uint32(b)+100))
	es = *(*int32)(unsafe.Add(a, uint32(b)+96))
	et = *(*int32)(unsafe.Add(a, uint32(b)+92))
	eu = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ev = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+68))
	eA = *(*int32)(unsafe.Add(a, uint32(b)+64))
	eB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	eE = *(*int32)(unsafe.Add(a, uint32(b)+48))
	eF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+36))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	eJ = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[52])))
	ar = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[53])))
	eK = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, eJ, ar, eK)
	a = m.M
	if k == 0 {
		goto A
	}
	bI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bI {
		e = k
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bI + 1
	e = k
m:
	eO = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[54])))
	eP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(eP)+72))
	if bM == 0 {
		goto B
	}
	eQ = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, e, bL)
	a = m.M
	g = eQ
C:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto D
	}
	if 1073741823 < r {
		goto n
	}
	bN = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bN
	if bN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	eS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eT = m.G32
	if eS == eT {
		goto E
	}
	f = g
	d = 0
	s = b + 160 | 4
	t = -2147483648
e:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = el
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ev
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ew
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eD
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eF
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d
	eU = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[55])))
	if h == 0 {
		goto F
	}
	bS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bS {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bS + 1
G:
	bT = m.Env.PyObject_Vectorcall(m, f, s, t, h)
	a = m.M
	if d == 0 {
		goto f
	}
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bU {
		goto f
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bV
	if bV != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	bW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bW {
		goto o
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bX
	if bX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bY {
		goto p
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bZ
	if bZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if bT == 0 {
		goto a
	}
	b7 = bT
H:
	au = 0
I:
	u = *(*int32)(unsafe.Add(a, uint32(b+32+au)))
	if u == 0 {
		goto g
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b8 {
		goto g
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b9
	if b9 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	ca = au + 4
	if ca != 124 {
		au = ca
		goto I
	}
	cb = b7
	goto z
b:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = j
	aq = j
	goto d
j:
	switch l2 {
	case 0:
		goto J
	case 1:
		goto K
	default:
		goto t
	}
l:
	ce = m.G1
	cf = Fn5937(m, l3, l1+l2<<2, b+160, b+32, l2, v, ce+456)
	a = m.M
	if cf < 0 {
		goto k
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if cg != 0 {
		goto L
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ax {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ax + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
L:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ch != 0 {
		goto N
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ay {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ay + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
N:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ci != 0 {
		goto P
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < az {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = az + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
P:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cj != 0 {
		goto R
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aA {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aA + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
R:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ck != 0 {
		goto T
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aB {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aB + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B
T:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cl != 0 {
		goto V
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aC {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aC + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
V:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cm != 0 {
		goto X
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aD {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aD + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
X:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cn != 0 {
		goto Z
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aE = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aE {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aE + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
Z:
	co = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if co != 0 {
		goto ab
	}
	cp = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < aF {
		goto ac
	}
	cq = m.G5
	*(*int32)(unsafe.Add(a, uint32(cq))) = aF + 1
ac:
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cr
ab:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cs != 0 {
		goto ad
	}
	ct = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < aG {
		goto ae
	}
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(cu))) = aG + 1
ae:
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cv
ad:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cw != 0 {
		goto af
	}
	cx = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < aH {
		goto ag
	}
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(cy))) = aH + 1
ag:
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cz
af:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cA != 0 {
		goto ah
	}
	cB = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < aI {
		goto ai
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = aI + 1
ai:
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cD
ah:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cE != 0 {
		goto aj
	}
	cF = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < aJ {
		goto ak
	}
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(cG))) = aJ + 1
ak:
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cH
aj:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cI != 0 {
		goto al
	}
	cJ = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < aK {
		goto am
	}
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(cK))) = aK + 1
am:
	cL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cL
al:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cM != 0 {
		goto an
	}
	cN = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < aL {
		goto ao
	}
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(cO))) = aL + 1
ao:
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cP
an:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cQ != 0 {
		goto ap
	}
	cR = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < aM {
		goto aq
	}
	cS = m.G5
	*(*int32)(unsafe.Add(a, uint32(cS))) = aM + 1
aq:
	cT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cT
ap:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cU != 0 {
		goto ar
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aN = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aN {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aN + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
ar:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cV != 0 {
		goto at
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aO {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aO + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
at:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cW != 0 {
		goto av
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aP {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aP + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
av:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cX != 0 {
		goto ax
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aQ {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aQ + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
ax:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cY != 0 {
		goto az
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aR = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aR {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aR + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
az:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cZ != 0 {
		goto aB
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aS {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aS + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
aB:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if c0 != 0 {
		goto aD
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aT = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aT {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aT + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = L
aD:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if c1 != 0 {
		goto aF
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aU = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aU {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aU + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = N
aF:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if c2 != 0 {
		goto aH
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aV {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aV + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = O
aH:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if c3 != 0 {
		goto aJ
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aW = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aW {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aW + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = P
aJ:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if c4 != 0 {
		goto aL
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+80))
	aX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aX {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aX + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Q
aL:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if c5 != 0 {
		goto aN
	}
	c6 = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < aY {
		goto aO
	}
	c7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c7))) = aY + 1
aO:
	c8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c8
aN:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if c9 != 0 {
		goto aP
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+84))
	aZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aZ {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aZ + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = R
aP:
	da = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if da != 0 {
		goto aR
	}
	db = m.G26
	a0 = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < a0 {
		goto aS
	}
	dc = m.G26
	*(*int32)(unsafe.Add(a, uint32(dc))) = a0 + 1
aS:
	dd = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dd
aR:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if a1 != 0 {
		aq = a1
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+88))
	a2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a2 {
		j = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a2 + 1
	j = o
	goto b
s:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aw + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	goto l
h:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V
	de = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if de != 0 {
		goto aU
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a6 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = a6 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W
aU:
	df = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if df != 0 {
		goto aW
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a7 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a7 + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = X
aW:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if dg != 0 {
		goto aY
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a8 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a8 + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y
aY:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if dh != 0 {
		goto a0
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a9 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = a9 + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
a0:
	di = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if di != 0 {
		goto a2
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ba = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ba {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ba + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
a2:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if dj != 0 {
		goto a4
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bb = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bb {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bb + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
a4:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dk != 0 {
		goto a6
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bc = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bc {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bc + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
a6:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dl != 0 {
		goto a8
	}
	dm = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < bd {
		goto a9
	}
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(dn))) = bd + 1
a9:
	do = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = do
a8:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dp != 0 {
		goto ba
	}
	dq = m.G5
	be = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < be {
		goto bb
	}
	dr = m.G5
	*(*int32)(unsafe.Add(a, uint32(dr))) = be + 1
bb:
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ds
ba:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dt != 0 {
		goto bc
	}
	du = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < bf {
		goto bd
	}
	dv = m.G5
	*(*int32)(unsafe.Add(a, uint32(dv))) = bf + 1
bd:
	dw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dw
bc:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if dx != 0 {
		goto be
	}
	dy = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < bg {
		goto bf
	}
	dz = m.G5
	*(*int32)(unsafe.Add(a, uint32(dz))) = bg + 1
bf:
	dA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dA
be:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dB != 0 {
		goto bg
	}
	dC = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < bh {
		goto bh
	}
	dD = m.G5
	*(*int32)(unsafe.Add(a, uint32(dD))) = bh + 1
bh:
	dE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dE
bg:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if dF != 0 {
		goto bi
	}
	dG = m.G5
	bi = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < bi {
		goto bj
	}
	dH = m.G5
	*(*int32)(unsafe.Add(a, uint32(dH))) = bi + 1
bj:
	dI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dI
bi:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dJ != 0 {
		goto bk
	}
	dK = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < bj {
		goto bl
	}
	dL = m.G5
	*(*int32)(unsafe.Add(a, uint32(dL))) = bj + 1
bl:
	dM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dM
bk:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if dN != 0 {
		goto bm
	}
	dO = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < bk {
		goto bn
	}
	dP = m.G5
	*(*int32)(unsafe.Add(a, uint32(dP))) = bk + 1
bn:
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dQ
bm:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dR != 0 {
		goto bo
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bl = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bl {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bl + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ad
bo:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if dS != 0 {
		goto bq
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bm = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bm {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bm + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
bq:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dT != 0 {
		goto bs
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bn = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bn {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bn + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = af
bs:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if dU != 0 {
		goto bu
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bo = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bo {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bo + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
bu:
	dV = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dV != 0 {
		goto bw
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bp = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bp {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bp + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ah
bw:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dW != 0 {
		goto by
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bq = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bq {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bq + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ai
by:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if dX != 0 {
		goto bA
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+64))
	br = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < br {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = br + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aj
bA:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dY != 0 {
		goto bC
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bs = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bs {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bs + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ak
bC:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if dZ != 0 {
		goto bE
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bt = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bt {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bt + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = al
bE:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if d0 != 0 {
		goto bG
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bu = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bu {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bu + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = am
bG:
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if d1 != 0 {
		goto bI
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bv = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bv {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bv + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = an
bI:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if d2 != 0 {
		goto bK
	}
	d3 = m.G5
	bw = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < bw {
		goto bL
	}
	d4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d4))) = bw + 1
bL:
	d5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d5
bK:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if d6 != 0 {
		goto bM
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bx = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bx {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bx + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ao
bM:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if d7 != 0 {
		goto bO
	}
	d8 = m.G26
	by = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < by {
		goto bP
	}
	d9 = m.G26
	*(*int32)(unsafe.Add(a, uint32(d9))) = by + 1
bP:
	ea = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ea
bO:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bz != 0 {
		aq = bz
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bA {
		j = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bA + 1
	j = p
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(U))) = a5 + 1
	V = U
	goto h
J:
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a4 {
		V = T
		goto h
	}
	U = T
	a5 = a4
	goto q
K:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(S)))
	if a3 < 1073741824 {
		U = S
		a5 = a3
		goto q
	}
	V = S
	goto h
u:
	bB = i + 7868
	goto v
w:
	bC = i + 107070
	goto x
a:
	b6 = m.G1
	Fn5882(m, b6+432, 699, b6+1538)
	a = m.M
	b7 = 0
	goto H
A:
	bJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bJ == 0 {
		goto bQ
	}
	eL = m.G20
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_GivenExceptionMatches(m, bJ, eM)
	a = m.M
	if eN == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bQ:
	bK = Fn5889(m, ar)
	a = m.M
	if bK == 0 {
		goto a
	}
	e = bK
	goto m
B:
	eR = m.Env.PyObject_GetAttr(m, e, bL)
	a = m.M
	g = eR
	goto C
r:
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	goto a
D:
	if 1073741823 < r {
		goto a
	}
	b4 = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b4
	if b4 != 0 {
		goto a
	}
	b5 = e
	goto r
E:
	l = *(*int32)(unsafe.Add(a, uint32(g)+8))
	n = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bO {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bO + 1
bR:
	bP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bP {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bP + 1
bS:
	as = 1
	at = b + 160
	bQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bQ {
		f = l
		d = n
		s = at
		t = as
		goto e
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bR
	if bR != 0 {
		f = l
		d = n
		s = at
		t = as
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	f = l
	d = n
	s = at
	t = as
	goto e
F:
	if d == 0 {
		goto i
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b0 {
		goto i
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b1
	if b1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	b2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b2 {
		goto a
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b3
	if b3 == 0 {
		b5 = f
		goto r
	}
	goto a
	goto a
}
func Fn5944(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, cc, b, cd, c, v, w, aw, ce, cf, cg, x, ax, ch, y, ay int32
	var ci, z, az, cj, A, aA, ck, B, aB, cl, C, aC, cm, D, aD, cn int32
	var E, aE, co, cp, aF, cq, cr, cs, ct, aG, cu, cv, cw, cx, aH, cy int32
	var cz, cA, cB, aI, cC, cD, cE, cF, aJ, cG, cH, cI, cJ, aK, cK, cL int32
	var cM, cN, aL, cO, cP, cQ, cR, aM, cS, cT, cU, F, aN, cV, G, aO int32
	var cW, H, aP, cX, I, aQ, cY, J, aR, cZ, K, aS, c0, L, aT, c1 int32
	var N, aU, c2, O, aV, c3, P, aW, c4, Q, aX, c5, c6, aY, c7, c8 int32
	var c9, R, aZ, da, db, a0, dc, dd, a1, o, a2, S, a3, T, a4, U int32
	var a5, V, de, W, a6, df, X, a7, dg, Y, a8, dh, Z, a9, di, aa int32
	var ba, dj, ab, bb, dk, ac, bc, dl, dm, bd, dn, do, dp, dq, be, dr int32
	var ds, dt, du, bf, dv, dw, dx, dy, bg, dz, dA, dB, dC, bh, dD, dE int32
	var dF, dG, bi, dH, dI, dJ, dK, bj, dL, dM, dN, dO, bk, dP, dQ, dR int32
	var ad, bl, dS, ae, bm, dT, af, bn, dU, ag, bo, dV, ah, bp, dW, ai int32
	var bq, dX, aj, br, dY, ak, bs, dZ, al, bt, d0, am, bu, d1, an, bv int32
	var d2, d3, bw, d4, d5, d6, ao, bx, d7, d8, by, d9, ea, bz, p, bA int32
	var i, eb, bB, bC, ec, ed, ee, ap, q, bD, bE, bF, bG, j, aq, bH int32
	var ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu int32
	var ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, ar int32
	var eK, k, bI, bJ, eL, eM, eN, bK, e, eO, bL, eP, bM, eQ, eR, g int32
	var r, bN, eS, eT, l, n, bO, bP, as, at, bQ, bR, f, d, s, t int32
	var eU, h, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5 int32
	var b6, b7, au, u, b8, b9, ca, cb int32
	_ = ee
	av = 0
	cc = m.G0
	b = cc - 288
	m.G0 = b
	base.MemoryFill(m, b+32, av, int32(124))
	cd = m.G1
	base.MemoryCopy(m, b+160, cd+795312, int32(128))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == av {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto k
	}
	if v == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 71684
	eb = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eb
	if -1 < l2 {
		goto u
	}
	bB = i + 8549
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bB
	if -1 < l2 {
		goto w
	}
	bC = i + 29262
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bC
	ec = m.G16
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_Format(m, ed, i+106450, b)
	a = m.M
k:
	ap = 0
y:
	q = *(*int32)(unsafe.Add(a, uint32(b+32+ap)))
	if q == 0 {
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bD {
		goto c
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bE
	if bE != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
c:
	bF = ap + 4
	if bF != 124 {
		ap = bF
		goto y
	}
	bG = m.G1
	Fn5882(m, bG+71660, 1066, bG+1538)
	a = m.M
	cb = 0
z:
	m.G0 = b + 288
	return cb
d:
	bH = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(b)+148))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+144))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+128))
	el = *(*int32)(unsafe.Add(a, uint32(b)+124))
	em = *(*int32)(unsafe.Add(a, uint32(b)+120))
	en = *(*int32)(unsafe.Add(a, uint32(b)+116))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	er = *(*int32)(unsafe.Add(a, uint32(b)+100))
	es = *(*int32)(unsafe.Add(a, uint32(b)+96))
	et = *(*int32)(unsafe.Add(a, uint32(b)+92))
	eu = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ev = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+68))
	eA = *(*int32)(unsafe.Add(a, uint32(b)+64))
	eB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	eE = *(*int32)(unsafe.Add(a, uint32(b)+48))
	eF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+36))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	eJ = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[52])))
	ar = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[53])))
	eK = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, eJ, ar, eK)
	a = m.M
	if k == 0 {
		goto A
	}
	bI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bI {
		e = k
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bI + 1
	e = k
m:
	eO = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[56])))
	eP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(eP)+72))
	if bM == 0 {
		goto B
	}
	eQ = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, e, bL)
	a = m.M
	g = eQ
C:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto D
	}
	if 1073741823 < r {
		goto n
	}
	bN = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bN
	if bN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	eS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eT = m.G32
	if eS == eT {
		goto E
	}
	f = g
	d = 0
	s = b + 160 | 4
	t = -2147483648
e:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = el
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ev
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ew
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eD
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eF
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d
	eU = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[55])))
	if h == 0 {
		goto F
	}
	bS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bS {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bS + 1
G:
	bT = m.Env.PyObject_Vectorcall(m, f, s, t, h)
	a = m.M
	if d == 0 {
		goto f
	}
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bU {
		goto f
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bV
	if bV != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	bW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bW {
		goto o
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bX
	if bX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bY {
		goto p
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bZ
	if bZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if bT == 0 {
		goto a
	}
	b7 = bT
H:
	au = 0
I:
	u = *(*int32)(unsafe.Add(a, uint32(b+32+au)))
	if u == 0 {
		goto g
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b8 {
		goto g
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b9
	if b9 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	ca = au + 4
	if ca != 124 {
		au = ca
		goto I
	}
	cb = b7
	goto z
b:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = j
	aq = j
	goto d
j:
	switch l2 {
	case 0:
		goto J
	case 1:
		goto K
	default:
		goto t
	}
l:
	ce = m.G1
	cf = Fn5937(m, l3, l1+l2<<2, b+160, b+32, l2, v, ce+71684)
	a = m.M
	if cf < 0 {
		goto k
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if cg != 0 {
		goto L
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ax {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ax + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
L:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ch != 0 {
		goto N
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ay {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ay + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
N:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ci != 0 {
		goto P
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < az {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = az + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
P:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cj != 0 {
		goto R
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aA {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aA + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
R:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ck != 0 {
		goto T
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aB {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aB + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B
T:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cl != 0 {
		goto V
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aC {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aC + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
V:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cm != 0 {
		goto X
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aD {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aD + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
X:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cn != 0 {
		goto Z
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aE = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aE {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aE + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
Z:
	co = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if co != 0 {
		goto ab
	}
	cp = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < aF {
		goto ac
	}
	cq = m.G5
	*(*int32)(unsafe.Add(a, uint32(cq))) = aF + 1
ac:
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cr
ab:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cs != 0 {
		goto ad
	}
	ct = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < aG {
		goto ae
	}
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(cu))) = aG + 1
ae:
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cv
ad:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cw != 0 {
		goto af
	}
	cx = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < aH {
		goto ag
	}
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(cy))) = aH + 1
ag:
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cz
af:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cA != 0 {
		goto ah
	}
	cB = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < aI {
		goto ai
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = aI + 1
ai:
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cD
ah:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cE != 0 {
		goto aj
	}
	cF = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < aJ {
		goto ak
	}
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(cG))) = aJ + 1
ak:
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cH
aj:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cI != 0 {
		goto al
	}
	cJ = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < aK {
		goto am
	}
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(cK))) = aK + 1
am:
	cL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cL
al:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cM != 0 {
		goto an
	}
	cN = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < aL {
		goto ao
	}
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(cO))) = aL + 1
ao:
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cP
an:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cQ != 0 {
		goto ap
	}
	cR = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < aM {
		goto aq
	}
	cS = m.G5
	*(*int32)(unsafe.Add(a, uint32(cS))) = aM + 1
aq:
	cT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cT
ap:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cU != 0 {
		goto ar
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aN = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aN {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aN + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
ar:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cV != 0 {
		goto at
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aO {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aO + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
at:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cW != 0 {
		goto av
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aP {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aP + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
av:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cX != 0 {
		goto ax
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aQ {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aQ + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
ax:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cY != 0 {
		goto az
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aR = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aR {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aR + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
az:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cZ != 0 {
		goto aB
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aS {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aS + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
aB:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if c0 != 0 {
		goto aD
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aT = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aT {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aT + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = L
aD:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if c1 != 0 {
		goto aF
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aU = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aU {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aU + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = N
aF:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if c2 != 0 {
		goto aH
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aV {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aV + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = O
aH:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if c3 != 0 {
		goto aJ
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aW = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aW {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aW + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = P
aJ:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if c4 != 0 {
		goto aL
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+80))
	aX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aX {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aX + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Q
aL:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if c5 != 0 {
		goto aN
	}
	c6 = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < aY {
		goto aO
	}
	c7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c7))) = aY + 1
aO:
	c8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c8
aN:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if c9 != 0 {
		goto aP
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+84))
	aZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aZ {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aZ + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = R
aP:
	da = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if da != 0 {
		goto aR
	}
	db = m.G26
	a0 = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < a0 {
		goto aS
	}
	dc = m.G26
	*(*int32)(unsafe.Add(a, uint32(dc))) = a0 + 1
aS:
	dd = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dd
aR:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if a1 != 0 {
		aq = a1
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+88))
	a2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a2 {
		j = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a2 + 1
	j = o
	goto b
s:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aw + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	goto l
h:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V
	de = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if de != 0 {
		goto aU
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a6 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = a6 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W
aU:
	df = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if df != 0 {
		goto aW
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a7 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a7 + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = X
aW:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if dg != 0 {
		goto aY
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a8 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a8 + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y
aY:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if dh != 0 {
		goto a0
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a9 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = a9 + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
a0:
	di = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if di != 0 {
		goto a2
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ba = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ba {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ba + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
a2:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if dj != 0 {
		goto a4
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bb = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bb {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bb + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
a4:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dk != 0 {
		goto a6
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bc = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bc {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bc + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
a6:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dl != 0 {
		goto a8
	}
	dm = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < bd {
		goto a9
	}
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(dn))) = bd + 1
a9:
	do = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = do
a8:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dp != 0 {
		goto ba
	}
	dq = m.G5
	be = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < be {
		goto bb
	}
	dr = m.G5
	*(*int32)(unsafe.Add(a, uint32(dr))) = be + 1
bb:
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ds
ba:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dt != 0 {
		goto bc
	}
	du = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < bf {
		goto bd
	}
	dv = m.G5
	*(*int32)(unsafe.Add(a, uint32(dv))) = bf + 1
bd:
	dw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dw
bc:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if dx != 0 {
		goto be
	}
	dy = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < bg {
		goto bf
	}
	dz = m.G5
	*(*int32)(unsafe.Add(a, uint32(dz))) = bg + 1
bf:
	dA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dA
be:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dB != 0 {
		goto bg
	}
	dC = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < bh {
		goto bh
	}
	dD = m.G5
	*(*int32)(unsafe.Add(a, uint32(dD))) = bh + 1
bh:
	dE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dE
bg:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if dF != 0 {
		goto bi
	}
	dG = m.G5
	bi = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < bi {
		goto bj
	}
	dH = m.G5
	*(*int32)(unsafe.Add(a, uint32(dH))) = bi + 1
bj:
	dI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dI
bi:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dJ != 0 {
		goto bk
	}
	dK = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < bj {
		goto bl
	}
	dL = m.G5
	*(*int32)(unsafe.Add(a, uint32(dL))) = bj + 1
bl:
	dM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dM
bk:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if dN != 0 {
		goto bm
	}
	dO = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < bk {
		goto bn
	}
	dP = m.G5
	*(*int32)(unsafe.Add(a, uint32(dP))) = bk + 1
bn:
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dQ
bm:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dR != 0 {
		goto bo
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bl = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bl {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bl + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ad
bo:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if dS != 0 {
		goto bq
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bm = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bm {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bm + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
bq:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dT != 0 {
		goto bs
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bn = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bn {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bn + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = af
bs:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if dU != 0 {
		goto bu
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bo = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bo {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bo + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
bu:
	dV = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dV != 0 {
		goto bw
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bp = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bp {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bp + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ah
bw:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dW != 0 {
		goto by
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bq = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bq {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bq + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ai
by:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if dX != 0 {
		goto bA
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+64))
	br = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < br {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = br + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aj
bA:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dY != 0 {
		goto bC
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bs = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bs {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bs + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ak
bC:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if dZ != 0 {
		goto bE
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bt = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bt {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bt + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = al
bE:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if d0 != 0 {
		goto bG
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bu = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bu {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bu + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = am
bG:
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if d1 != 0 {
		goto bI
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bv = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bv {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bv + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = an
bI:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if d2 != 0 {
		goto bK
	}
	d3 = m.G5
	bw = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < bw {
		goto bL
	}
	d4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d4))) = bw + 1
bL:
	d5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d5
bK:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if d6 != 0 {
		goto bM
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bx = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bx {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bx + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ao
bM:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if d7 != 0 {
		goto bO
	}
	d8 = m.G26
	by = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < by {
		goto bP
	}
	d9 = m.G26
	*(*int32)(unsafe.Add(a, uint32(d9))) = by + 1
bP:
	ea = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ea
bO:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bz != 0 {
		aq = bz
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bA {
		j = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bA + 1
	j = p
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(U))) = a5 + 1
	V = U
	goto h
J:
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a4 {
		V = T
		goto h
	}
	U = T
	a5 = a4
	goto q
K:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(S)))
	if a3 < 1073741824 {
		U = S
		a5 = a3
		goto q
	}
	V = S
	goto h
u:
	bB = i + 7868
	goto v
w:
	bC = i + 107070
	goto x
a:
	b6 = m.G1
	Fn5882(m, b6+71660, 1351, b6+1538)
	a = m.M
	b7 = 0
	goto H
A:
	bJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bJ == 0 {
		goto bQ
	}
	eL = m.G20
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_GivenExceptionMatches(m, bJ, eM)
	a = m.M
	if eN == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bQ:
	bK = Fn5889(m, ar)
	a = m.M
	if bK == 0 {
		goto a
	}
	e = bK
	goto m
B:
	eR = m.Env.PyObject_GetAttr(m, e, bL)
	a = m.M
	g = eR
	goto C
r:
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	goto a
D:
	if 1073741823 < r {
		goto a
	}
	b4 = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b4
	if b4 != 0 {
		goto a
	}
	b5 = e
	goto r
E:
	l = *(*int32)(unsafe.Add(a, uint32(g)+8))
	n = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bO {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bO + 1
bR:
	bP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bP {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bP + 1
bS:
	as = 1
	at = b + 160
	bQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bQ {
		f = l
		d = n
		s = at
		t = as
		goto e
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bR
	if bR != 0 {
		f = l
		d = n
		s = at
		t = as
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	f = l
	d = n
	s = at
	t = as
	goto e
F:
	if d == 0 {
		goto i
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b0 {
		goto i
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b1
	if b1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	b2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b2 {
		goto a
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b3
	if b3 == 0 {
		b5 = f
		goto r
	}
	goto a
	goto a
}
func Fn10189(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, c6, b, c7, aq, ar, aT, as, c8, c9, x, Y, da, db, dc, Z int32
	var aU, n, at, dd, aV, de, aW, df, aa, dg, dh, di, aX, aY, dj, d int32
	var dk, au, av, aZ, a0, dl, aw, dm, N, a1, a2, dn, do, dp, dq, dr int32
	var a3, a4, a5, e, a6, ds, dt, G, ax, a7, a8, a9, du, dv, dw, dx int32
	var dy, dz, dA, dB, ba, bb, dC, y, dD, O, bc, bd, dE, dF, c, be int32
	var bf, bg, bh, bi, bj, bk, dG, bl, bm, ay, az, dH, bn, bo, H, dI int32
	var bp, dJ, aA, dK, P, bq, br, dL, dM, dN, bs, dO, aB, dP, Q, dQ int32
	var bt, bu, bv, bw, bx, by, bz, bA, bB, dR, p, dS, dT, ab, aC, bC int32
	var bD, bE, bF, bG, R, aD, bH, dU, dV, bI, I, bJ, bK, bL, dW, bM int32
	var ac, bN, bO, dX, bP, bQ, dY, dZ, bR, f, bS, bT, d0, bU, ad, bV int32
	var d1, bW, bX, aE, d2, bY, S, d3, aF, bZ, b0, d4, d5, d6, d7, d8 int32
	var d9, aG, ea, b1, b2, z, b3, T, eb, aH, A, ec, b4, aI, b5, aJ int32
	var b6, ed, aK, q, r, b7, ee, b8, ef, eg, aL, eh, ei, b9, ej, ca int32
	var ek, el, em, en, s, eo, cb, cc, ae, cd, ce, cf, cg, ch, ci, cj int32
	var ck, aM, ep, cl, eq, af, ag, B, t, er, cm, es, et, eu, ev, ew int32
	var aN, ex, cn, co, aO, ey, cp, aP, cq, ez, eA, aQ, eB, cr, cs, eC int32
	var eD, ah, ct, cu, eE, cv, cw, cx, J, ai, aj, eF, eG, ak, cy, cz int32
	var cA, cB, cC, cD, aR, eH, K, L, cE, al, cF, cG, cH, cI, cJ, cK int32
	var cL, U, V, W, cM, g, h, i, j, k, l, am, cN, cO, cP, cQ int32
	var C, o, D, E, F, an, cR, cS, cT, cU, ao, cV, cW, eI, u, v int32
	var w, cX, cY, cZ, c0, ap, c1, c2, c3, X int32
	var eJ, eK, eL, c4, c5 int64
	var eM float64
	_, _, _, _ = dc, di, d9, eG
	aS = 0
	c6 = m.G0
	b = c6 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aS
	c7 = m.G1
	eJ = *(*int64)(unsafe.Add(a, uint32(c7)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eJ
	if l3 == aS {
		goto z
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto b
	}
	if aq == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aa + 59374
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aa + 107070
	dg = m.G16
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_Format(m, dh, aa+106450, b+16)
	a = m.M
b:
	c3 = m.G1
	Fn10023(m, c3+59349, 561, c3+1036)
	a = m.M
	X = 0
f:
	m.G0 = b + 96
	return X
B:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	dk = m.G1
	au = 563
	av = 0
	if d != 0 {
		goto aa
	}
	bl = av
	bm = dk + 1036
ab:
	ay = 0
	g = ay
	h = ay
	i = ay
	j = bl
	k = bm
	l = au
a:
	am = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if am == 0 {
		goto k
	}
	cN = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cN {
		goto k
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cO
	if cO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
k:
	if i == 0 {
		C = g
		o = h
		D = j
		E = k
		F = l
		goto c
	}
	cP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cP {
		C = g
		o = h
		D = j
		E = k
		F = l
		goto c
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cQ
	if cQ != 0 {
		C = g
		o = h
		D = j
		E = k
		F = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	C = g
	o = h
	D = j
	E = k
	F = l
c:
	an = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if an == 0 {
		goto l
	}
	cR = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cR {
		goto l
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cS
	if cS != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
l:
	if o == 0 {
		goto m
	}
	cT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cT {
		goto m
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cU
	if cU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ao == 0 {
		goto n
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cV {
		goto n
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cW
	if cW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
n:
	eI = m.G1
	Fn10023(m, eI+59349, F, E)
	a = m.M
	u = C
	v = 0
	w = D
g:
	if u == 0 {
		goto o
	}
	cX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cX {
		goto o
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cY
	if cY != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	if w == 0 {
		goto p
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cZ {
		goto p
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c0
	if c0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ap == 0 {
		X = v
		goto f
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c1 {
		X = v
		goto f
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c2
	if c2 != 0 {
		X = v
		goto f
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	X = v
	goto f
ac:
	dj = m.Env.PyObject_GetAttr(m, n, aV)
	a = m.M
	d = dj
	goto B
ad:
	if x == 0 {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aX {
		goto b
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aY
	if aY != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto b
q:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
	dd = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[58])))
	de = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(de)+72))
	if aW == at {
		goto ac
	}
	df = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, n, aV)
	a = m.M
	d = df
	goto B
z:
	if l2 != 1 {
		goto Z
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aU {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aU + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	n = Z
	goto q
A:
	as = 0
	c8 = m.G1
	c9 = Fn10124(m, l3, l1+l2<<2, b+72, as, b+68, l2, aq, c8+59374, as)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if c9 < as {
		goto ad
	}
	if l2 != 0 {
		n = x
		goto q
	}
	if x != 0 {
		n = x
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y + 59374
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y + 107070
	da = m.G16
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, Y+106450, b+48)
	a = m.M
	goto b
Y:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aT {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aT + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	goto A
ag:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = az
	dH = m.G1
	bn = 564
	bo = m.Env.PyObject_Size(m, c)
	a = m.M
	if bo != -1 {
		goto ah
	}
	C = c
	o = 0
	D = az
	E = dH + 1036
	F = bn
	goto c
aa:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ + 1
ai:
	a0 = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[59])))
	aw = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[60])))
	dm = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dl, aw, dm)
	a = m.M
	if N == 0 {
		goto aj
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a1 {
		e = N
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a1 + 1
	e = N
C:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ds = m.G27
	dt = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[61])))
	if a6 != ds {
		goto ak
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ax&1 == 0 {
		goto al
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a7 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = a7 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	O = G
an:
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bc {
		goto D
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bd
	if bd != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	dE = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	c = m.Env.PyObject_VectorcallMethod(m, dF, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < be {
		goto E
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	if bf != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	bg = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bg {
		goto F
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bh
	if bh != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
F:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bj {
		goto G
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bk
	if bk != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	dG = m.G1
	if c != 0 {
		goto ag
	}
	bl = bi
	bm = dG + 1036
	goto ab
aj:
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto H
	}
	dn = m.G1
	do = m.G20
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_GivenExceptionMatches(m, a2, dp)
	a = m.M
	if dq != 0 {
		goto ao
	}
	a4 = dn + 1036
ap:
	a5 = 0
	g = a5
	h = a5
	i = d
	j = av
	k = a4
	l = au
	goto a
H:
	dr = m.G1
	a3 = Fn10026(m, aw)
	a = m.M
	if a3 != 0 {
		e = a3
		goto C
	}
	a4 = dr + 1036
	goto ap
ao:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
d:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	dD = m.G1
	if y != 0 {
		O = y
		goto an
	}
	g = 0
	h = e
	i = d
	j = av
	k = dD + 1036
	l = au
	goto a
aq:
	ba = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if a8 != 0 {
		goto ar
	}
	bb = ba
as:
	dC = m.Env.PyLong_FromLong(m, bb+1)
	a = m.M
	y = dC
	goto d
ak:
	dz = m.G25
	if a6 != dz {
		goto at
	}
	eM = *(*float64)(unsafe.Add(a, uint32(e)+8))
	dA = m.Env.PyFloat_FromDouble(m, base.F64_add(eM, float64(1)))
	a = m.M
	y = dA
	goto d
al:
	a8 = ax & 2
	a9 = int32(uint32(ax) >> 3)
	if a9 == 1 {
		goto aq
	}
	if a9 != 2 {
		goto au
	}
	eK = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	eL = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	c4 = eK<<30 | eL
	if a8 != 0 {
		goto av
	}
	c5 = c4
aw:
	du = m.Env.PyLong_FromLongLong(m, c5+1)
	a = m.M
	y = du
	goto d
au:
	dv = m.G27
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+48))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, e, G)
	a = m.M
	y = dy
	goto d
av:
	c5 = 0 - c4
	goto aw
at:
	dB = m.Env.PyNumber_Add(m, e, G)
	a = m.M
	y = dB
	goto d
ar:
	bb = 0 - ba
	goto as
ah:
	H = m.Env.PyLong_FromSsize_t(m, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H
	dI = m.G1
	if H == 0 {
		C = c
		o = 0
		D = az
		E = dI + 1036
		F = bn
		goto c
	}
	bp = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[59])))
	aA = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[60])))
	dK = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, dJ, aA, dK)
	a = m.M
	if P == 0 {
		goto ax
	}
	bq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bq {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bq + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	Q = P
az:
	dQ = m.G1
	bt = 0
	bu = Fn10145(m, H, Q)
	a = m.M
	if bt <= bu {
		goto aA
	}
	U = bt
	V = dQ + 1036
	W = 564
h:
	cM = 0
	g = c
	h = cM
	i = cM
	j = U
	k = V
	l = W
	goto a
ax:
	br = m.Env.PyErr_Occurred(m)
	a = m.M
	if br == 0 {
		goto I
	}
	dL = m.G20
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_GivenExceptionMatches(m, br, dM)
	a = m.M
	if dN != 0 {
		goto aB
	}
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bs
	dO = m.G1
	U = bs
	V = dO + 1036
	W = 564
	goto h
I:
	aB = Fn10026(m, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aB
	dP = m.G1
	if aB != 0 {
		Q = aB
		goto az
	}
	U = 0
	V = dP + 1036
	W = 564
	goto h
aB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
aA:
	bv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bv {
		goto J
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bw
	if bw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bx = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bx {
		goto K
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = by
	if by != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
K:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bz
	if bu == bz {
		goto aC
	}
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bA
	bB = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[63])))
	p = Fn10004(m, dR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	if p != 0 {
		goto aD
	}
	C = c
	o = 0
	D = bA
	E = bB + 1036
	F = 565
	goto c
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bP {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bP + 1
aE:
	bQ = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	bR = 0
	f = m.Env.PyObject_VectorcallMethod(m, dZ, b+72, int32(-2147483646), bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bS {
		goto L
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bT
	if bT != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	d0 = m.G1
	if f != 0 {
		goto aF
	}
	bU = 0
	g = c
	h = bR
	i = bU
	j = bU
	k = d0 + 1036
	l = 566
	goto a
aD:
	dS = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dT = m.G32
	if dS == dT {
		goto aG
	}
	bG = b + 76
	R = p
	aD = 0
	bH = -2147483647
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aD
	dU = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dV
	bI = 0
	I = Fn10007(m, R, bG, bH, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	Fn9990(m, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bJ {
		goto M
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bK
	if bK != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
M:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bL
	dW = m.G1
	bM = 565
	if I != 0 {
		goto aI
	}
	U = bL
	V = dW + 1036
	W = bM
	goto h
aG:
	ab = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bC {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bC + 1
aJ:
	bD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bD {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bD + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	bE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bE {
		goto N
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bF
	if bF != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
N:
	bG = b + 72
	R = ab
	aD = aC
	bH = 2
	goto aH
aI:
	ac = 0
	Fn10060(m, I, ac, ac, ac)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bN {
		goto O
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bO
	if bO != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	dX = m.G1
	U = ac
	V = dX + 1036
	W = bM
	goto h
aF:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	bV = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[67])))
	bW = Fn10176(m, f, d1)
	a = m.M
	if !(ad <= bW) {
		g = c
		h = 0
		i = ad
		j = f
		k = bV + 1036
		l = 567
		goto a
	}
	if bW != 0 {
		goto aL
	}
	z = c
aM:
	if f != 0 {
		goto aN
	}
	b3 = 566
aO:
	T = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(T)+92))
	aH = eb
aP:
	A = *(*int32)(unsafe.Add(a, uint32(aH)))
	if A == 0 {
		goto aQ
	}
	ec = m.G5
	if A != ec {
		goto aR
	}
aQ:
	b4 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if b4 != 0 {
		aH = b4
		goto aP
	}
	aI = 0
	aK = aI
	q = aI
	r = aI
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	b7 = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ee
	b8 = b + 76
	ef = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[69])))
	eg = m.G27
	aL = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	if ef != aL {
		goto aT
	}
	b9 = 24
aU:
	ej = m.G27
	ca = *(*int32)(unsafe.Add(a, uint32(ej+b9)))
	if ca == 0 {
		goto P
	}
	ek = m.G27
	el = m.T0[ca].(func(*base.Module, int32, int32, int32, int32) int32)(m, ek, b8, -2147483646, 0)
	a = m.M
	s = el
aV:
	eo = m.G1
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cb
	if s == cb {
		goto aW
	}
	cc = *(*int32)(unsafe.Add(a, uint32(T)+92))
	ae = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = aK
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cd
	if ae == cd {
		goto r
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ce {
		goto r
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cf
	if cf != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
r:
	if q == 0 {
		goto s
	}
	cg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cg {
		goto s
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ch
	if ch != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	if r != 0 {
		goto aX
	}
	u = z
	v = s
	w = f
	goto g
aL:
	bX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bX)+56))
	if aE == 0 {
		goto Q
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if d2 == 0 {
		goto Q
	}
	bY = m.G5
	S = m.Env.PySlice_New(m, bY, f, bY)
	a = m.M
	if S == 0 {
		goto R
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	aF = m.T0[d3].(func(*base.Module, int32, int32) int32)(m, c, S)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bZ {
		goto S
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b0
	if b0 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aF
	d4 = m.G1
	if aF == 0 {
		g = c
		h = 0
		i = ad
		j = f
		k = d4 + 1036
		l = 568
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b1 {
		goto T
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b2
	if b2 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	z = aF
	goto aM
R:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aG
	ea = m.G1
	g = c
	h = aG
	i = aG
	j = f
	k = ea + 1036
	l = 568
	goto a
Q:
	d5 = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = d5
	d6 = m.G1
	d7 = m.G16
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_Format(m, d8, d6+71406, b)
	a = m.M
	goto R
aN:
	b3 = 0
	goto aO
aR:
	b5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b5 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = b5 + 1
aY:
	aJ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < b6 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = b6 + 1
aZ:
	ed = m.Env.PyException_GetTraceback(m, A)
	a = m.M
	aK = A
	q = aJ
	r = ed
	goto aS
P:
	em = m.G27
	en = m.Env.PyObject_VectorcallDict(m, em, b8, int32(-2147483646), int32(0))
	a = m.M
	s = en
	goto aV
aT:
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+85)))
	if eh&8 == 0 {
		goto P
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aL)+28))
	b9 = ei
	goto aU
aW:
	ck = 570
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aM
	ep = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(T)+88))
	eq = m.G34
	if cl != 0 {
		goto a0
	}
	K = ep + 1036
	L = ck
e:
	cE = *(*int32)(unsafe.Add(a, uint32(T)+92))
	al = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = aK
	if al == 0 {
		goto t
	}
	cF = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cF {
		goto t
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cG
	if cG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
t:
	if q == 0 {
		goto u
	}
	cH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cH {
		goto u
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cI
	if cI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	cJ = 0
	if r == cJ {
		goto v
	}
	cK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cK {
		goto v
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cL
	if cL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	g = z
	h = cJ
	i = 0
	j = f
	k = K
	l = L
	goto a
aX:
	ci = *(*int32)(unsafe.Add(a, uint32(r)))
	if !(ci <= 1073741823) {
		u = z
		v = s
		w = f
		goto g
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cj
	if cj != 0 {
		u = z
		v = s
		w = f
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	u = z
	v = s
	w = f
	goto g
a0:
	if s != 0 {
		goto a1
	}
	af = 570
a2:
	if s != 0 {
		goto a3
	}
	ag = eo + 1036
a4:
	B = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	t = *(*int32)(unsafe.Add(a, uint32(eq)))
	if B == t {
		goto i
	}
	er = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(er)+84))
	if cm&67108864 == 0 {
		goto a5
	}
	es = Fn10034(m, B, t)
	a = m.M
	aQ = es
U:
	if aQ != 0 {
		goto i
	}
	K = ag
	L = af
	goto e
a1:
	af = b3
	goto a2
a3:
	ag = 0
	goto a4
i:
	eB = m.G1
	Fn10023(m, eB+59349, af, ag)
	a = m.M
	Fn10125(m, T, b+88, b+84, b+92)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cr {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cr + 1
a6:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cs
	eC = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	ah = m.Env.PyObject_VectorcallMethod(m, eD, b+72, int32(-2147483647), cs)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ct {
		goto V
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cu
	if cu != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
V:
	eE = m.G1
	if ah != 0 {
		goto a7
	}
	K = eE + 1036
	L = 574
	goto e
a5:
	et = *(*int32)(unsafe.Add(a, uint32(B)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(et)+84))
	if -1 < eu {
		goto j
	}
	if -1 < cm {
		goto j
	}
	ev = *(*int32)(unsafe.Add(a, uint32(B)+84))
	if ev&1073741824 == 0 {
		goto j
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(t)+87)))
	if ew&64 == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(B)+172))
	if aN == 0 {
		goto a8
	}
	ex = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if 1 <= cn {
		goto a9
	}
	K = ex + 1036
	L = ck
	goto e
j:
	eA = m.Env.PyErr_GivenExceptionMatches(m, B, t)
	a = m.M
	aQ = eA
	goto U
a8:
	aP = B
ba:
	if aP == 0 {
		goto bb
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aP)+128))
	if cq == t {
		goto i
	}
	aP = cq
	goto ba
a9:
	co = cn
	aO = aN + 16
bc:
	ey = *(*int32)(unsafe.Add(a, uint32(aO)))
	if ey == t {
		goto i
	}
	cp = co + -1
	if cp != 0 {
		co = cp
		aO = aO + 4
		goto bc
	}
	K = ag
	L = af
	goto e
bb:
	ez = m.G23
	aQ = base.B2i32(t == ez)
	goto U
a7:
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
	cx = m.Env.PyThreadState_Get(m)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aj == 0 {
		goto X
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	if eF == J {
		goto X
	}
	eG = m.Env.PyException_SetTraceback(m, aj, J)
	a = m.M
X:
	ak = *(*int32)(unsafe.Add(a, uint32(cx)+88))
	*(*int32)(unsafe.Add(a, uint32(cx)+88)) = aj
	if ak == 0 {
		goto w
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cy {
		goto w
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cz
	if cz != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
w:
	if ai == 0 {
		goto x
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cA {
		goto x
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cB
	if cB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
x:
	if J == 0 {
		goto y
	}
	cC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cC {
		goto y
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cD
	if cD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
y:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aR
	eH = m.G1
	K = eH + 1036
	L = 575
	goto e
}
func Fn10422(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, cw, b, aC, J, aD, ad, aE, ae, aF, af, aG, cx, cy, ag, aH int32
	var ah, aI, ai, aJ, K, cz, cA, cB, cC, cD, aK, aL, aj, ak, cE, al int32
	var am, r, s, cF, cG, cH, cI, aM, g, L, an, N, aN, cJ, cK, c int32
	var aO, aP, aQ, aR, cL, aS, cM, aT, cN, cO, q, aU, aV, aW, cP, cQ int32
	var h, cR, ao, ap, O, cS, cT, cU, aX, t, cV, cW, w, aY, aZ, cX int32
	var cY, aq, ar, a0, a1, a2, a3, a4, as, x, a5, y, a6, a7, a8, a9 int32
	var ba, bb, bc, bd, be, bf, cZ, at, c0, z, bg, bh, c1, c2, c3, bi int32
	var o, c4, c5, au, av, bj, bk, bl, bm, bn, A, u, bo, k, bp, bq int32
	var br, bs, c6, c7, c8, c9, bt, bu, bv, bw, da, db, f, dc, aw, B int32
	var P, dd, de, df, bx, l, dg, ax, Q, dh, di, dj, by, p, bz, dk int32
	var dl, bA, dm, dn, bB, bC, bD, bE, bF, C, D, bG, bH, i, j, n int32
	var bI, bJ, bK, bL, bM, bN, bO, bP, do, dp, ay, az, bQ, bR, bS, bT int32
	var bU, aA, E, bV, F, bW, bX, bY, bZ, b0, b1, b2, b3, b4, dq, b5 int32
	var dr, ds, dt, b6, R, b7, du, b8, dv, b9, ca, cb, cc, cd, S, T int32
	var ce, cf, U, V, d, e, cg, v, G, ch, ci, W, cj, ck, X, cl int32
	var cm, Y, cn, co, H, Z, dw, dx, dy, aa, cp, cq, ab, cr, cs, ac int32
	var ct, cu, cv, I int32
	var dz, dA int64
	_, _ = cB, dy
	aB = 0
	cw = m.G0
	b = cw - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aC = m.G1
	dz = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dA
	if l3 == aB {
		goto n
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto d
	}
	if J == 0 {
		goto n
	}
	aD = l1 + l2<<2
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 91981
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 29262
	cz = m.G16
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, K+106450, b)
	a = m.M
e:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ab == 0 {
		goto h
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cr {
		goto h
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cs
	if cs != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
h:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ac == 0 {
		goto i
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ct {
		goto i
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cu
	if cu != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
i:
	cv = m.G1
	Fn10304(m, cv+91891, 303, cv+2132)
	a = m.M
	I = 0
f:
	m.G0 = b + 96
	return I
d:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aa == 0 {
		goto e
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cp {
		goto e
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cq
	if cq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z + 91981
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z + 29262
	dw = m.G16
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_Format(m, dx, Z+106450, b+32)
	a = m.M
	goto d
T:
	H = s + 2
	goto c
U:
	H = s + 3
	goto c
V:
	H = l2 + ak
	goto c
g:
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = L + 1
	if L == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = L + 2
q:
	an = *(*int32)(unsafe.Add(a, uint32(b)+64))
	N = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aN
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	c = m.Env.PyObject_VectorcallMethod(m, cK, b+80, int32(-2147483647), aN)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aO {
		goto r
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aP
	if aP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if c != 0 {
		goto W
	}
	d = 304
	e = g
a:
	cg = m.G1
	Fn10304(m, cg+91891, d, cg+2132)
	a = m.M
	v = 0
	G = e
s:
	ch = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ch {
		goto t
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ci
	if ci != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
t:
	W = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if W == 0 {
		goto j
	}
	cj = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cj {
		goto j
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ck
	if ck != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
j:
	X = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if X == 0 {
		goto k
	}
	cl = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cl {
		goto k
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cm
	if cm != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
k:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Y == 0 {
		I = v
		goto f
	}
	cn = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cn {
		I = v
		goto f
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = co
	if co != 0 {
		I = v
		goto f
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	I = v
	goto f
u:
	aK = 3
	aL = l2 & aK
	if aL == aK {
		am = l2
		goto X
	}
	aj = b + 56 + l2<<2
	ak = 0
Y:
	cE = *(*int32)(unsafe.Add(a, uint32(aj)))
	if cE == 0 {
		goto V
	}
	al = ak + 1
	if aL^al != 3 {
		aj = aj + 4
		ak = al
		goto Y
	}
	am = l2 + al
X:
	if uint32(l2) < 3 {
		goto g
	}
	r = b + 56 + am<<2
	s = am
Z:
	cF = *(*int32)(unsafe.Add(a, uint32(r)))
	if cF == 0 {
		H = s
		goto c
	}
	cG = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if cG != 0 {
		goto aa
	}
	H = s + 1
	goto c
Q:
	cC = m.G1
	cD = Fn10396(m, l3, aD, b+80, b+56, l2, J, cC+91981)
	a = m.M
	if cD < 0 {
		goto d
	}
	goto u
n:
	if l2 != 3 {
		goto S
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aH {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aH + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aI {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aI + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aJ {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aJ + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	goto g
o:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aG {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aG + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	cx = m.G1
	cy = Fn10396(m, l3, aD, b+80, b+56, l2, J, cx+91981)
	a = m.M
	if cy < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto u
p:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aF {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aF + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	goto o
R:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aE {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aE + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	goto p
aa:
	cH = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if cH == 0 {
		goto T
	}
	cI = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if cI == 0 {
		goto U
	}
	aM = s + 4
	if aM != 3 {
		r = r + 16
		s = aM
		goto Z
	}
	goto g
W:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aQ {
		goto v
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aR
	if aR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	cL = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[74])))
	cM = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cM)+72))
	if aT == 0 {
		goto ah
	}
	cN = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, N, aS)
	a = m.M
	q = cN
ai:
	if q != 0 {
		goto aj
	}
	d = 305
	e = c
	goto a
ah:
	cO = m.Env.PyObject_GetAttr(m, N, aS)
	a = m.M
	q = cO
	goto ai
aj:
	aU = m.Env.PySequence_Contains(m, q, c)
	a = m.M
	if 0 <= aU {
		goto ak
	}
	S = q
	T = 305
al:
	ce = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ce {
		d = T
		e = c
		goto a
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cf
	if cf != 0 {
		d = T
		e = c
		goto a
	}
	U = S
	V = T
l:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	d = V
	e = c
	goto a
ak:
	aV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aV {
		goto w
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aW
	if aW != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
w:
	if aU != 0 {
		goto am
	}
	cP = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[75])))
	h = Fn10294(m, cQ)
	a = m.M
	if h != 0 {
		goto an
	}
	d = 306
	e = c
	goto a
ao:
	dq = m.G9
	b5 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < b5 {
		goto ap
	}
	dr = m.G9
	*(*int32)(unsafe.Add(a, uint32(dr))) = b5 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[76])))
	b6 = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b6
	R = m.Env.PyObject_VectorcallMethod(m, dt, b+80, int32(-2147483644), int32(0))
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < b7 {
		goto x
	}
	du = m.G9
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = b8
	if b8 != 0 {
		goto x
	}
	dv = m.G9
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
x:
	if R != 0 {
		goto aq
	}
	d = 309
	e = c
	goto a
ar:
	bM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bM {
		goto y
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bN
	if bN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	bO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bO {
		goto z
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bP
	if bP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
z:
	do = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dp = m.G32
	if do == dp {
		goto as
	}
	bU = b + 76
	aA = 0
	E = f
	bV = -2147483647
at:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	F = Fn10296(m, E, bU, bV)
	a = m.M
	Fn10278(m, aA)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bW {
		goto A
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bX
	if bX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
A:
	bY = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bY {
		goto B
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bZ
	if bZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
B:
	b0 = 308
	if F == 0 {
		d = b0
		e = c
		goto a
	}
	b1 = 0
	Fn10335(m, F, b1, b1)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b2 {
		d = b0
		e = c
		goto a
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b3
	b4 = 308
	if b3 != 0 {
		d = b4
		e = c
		goto a
	}
	U = F
	V = b4
	goto l
b:
	bI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bI {
		goto C
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bJ
	if bJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	if i == 0 {
		d = j
		e = c
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bK {
		d = j
		e = c
		goto a
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bL
	if bL == 0 {
		U = i
		V = j
		goto l
	}
	d = j
	e = c
	goto a
am:
	bf = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[77])))
	at = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[78])))
	c0 = *(*int32)(unsafe.Add(a, uint32(at)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cZ, at, c0)
	a = m.M
	if z == 0 {
		goto au
	}
	bg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bg {
		o = z
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bg + 1
	o = z
D:
	c4 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c5 = m.G32
	if c4 == c5 {
		goto av
	}
	bn = b + 84
	A = o
	u = 0
	bo = -2147483646
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	k = Fn10296(m, A, bn, bo)
	a = m.M
	if u == 0 {
		goto m
	}
	bp = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bp {
		goto m
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bq
	if bq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	br = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < br {
		goto E
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bs
	if bs != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
E:
	if k != 0 {
		goto ax
	}
	d = 307
	e = c
	goto a
an:
	cR = m.G1
	ao = 0
	ap = 306
	O = m.Env.PyObject_Repr(m, c)
	a = m.M
	if O == ao {
		i = ao
		j = ap
		n = h
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[79])))
	cT = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cU = m.G33
	if cT == cU {
		t = O
		goto ay
	}
	aX = Fn10414(m, O, cS)
	a = m.M
	if aX == 0 {
		i = ao
		j = ap
		n = h
		goto b
	}
	t = aX
ay:
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[80])))
	w = m.Env.PyUnicode_Concat(m, cW, t)
	a = m.M
	if w == 0 {
		i = t
		j = ap
		n = h
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aY {
		goto F
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aZ
	if aZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	cX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cY = m.G32
	if cX == cY {
		goto az
	}
	a4 = b + 84
	as = 0
	x = h
	a5 = -2147483647
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	y = Fn10296(m, x, a4, a5)
	a = m.M
	Fn10278(m, as)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a6 {
		goto G
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a7
	if a7 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
G:
	a8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a8 {
		goto H
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a9
	if a9 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
H:
	ba = 306
	if y == 0 {
		d = ba
		e = c
		goto a
	}
	bb = 0
	Fn10335(m, y, bb, bb)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bc {
		d = ba
		e = c
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bd
	be = 306
	if bd == 0 {
		U = y
		V = be
		goto l
	}
	d = be
	e = c
	goto a
az:
	aq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < a0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = a0 + 1
aB:
	a1 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < a1 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = a1 + 1
aC:
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a2 {
		goto I
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a3
	if a3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	a4 = b + 80
	as = ar
	x = aq
	a5 = 2
	goto aA
au:
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto J
	}
	c1 = m.G20
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_GivenExceptionMatches(m, bh, c2)
	a = m.M
	if c3 != 0 {
		goto aD
	}
	d = 307
	e = c
	goto a
J:
	bi = Fn10297(m, at)
	a = m.M
	if bi != 0 {
		o = bi
		goto D
	}
	d = 307
	e = c
	goto a
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
av:
	au = *(*int32)(unsafe.Add(a, uint32(o)+8))
	av = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bj {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bj + 1
aE:
	bk = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bk {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bk + 1
aF:
	bl = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bl {
		goto K
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bm
	if bm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	bn = b + 80
	A = au
	u = av
	bo = 3
	goto aw
ax:
	c6 = m.G26
	if k == c6 {
		goto L
	}
	c7 = m.G14
	if k == c7 {
		goto L
	}
	c8 = m.G5
	if k != c8 {
		goto aG
	}
L:
	c9 = m.G26
	bu = base.B2i32(k == c9)
aH:
	bv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bv {
		goto M
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bw
	if bw != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	if bu == 0 {
		goto ao
	}
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[75])))
	f = Fn10294(m, db)
	a = m.M
	if f != 0 {
		goto aI
	}
	d = 308
	e = c
	goto a
aG:
	bt = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= bt {
		bu = bt
		goto aH
	}
	S = k
	T = 307
	goto al
aI:
	dc = m.G1
	aw = 0
	B = 308
	P = m.Env.PyObject_Repr(m, c)
	a = m.M
	if P == aw {
		i = aw
		j = B
		n = f
		goto b
	}
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[79])))
	de = *(*int32)(unsafe.Add(a, uint32(P)+4))
	df = m.G33
	if de == df {
		l = P
		goto aJ
	}
	bx = Fn10414(m, P, dd)
	a = m.M
	if bx == 0 {
		i = aw
		j = B
		n = f
		goto b
	}
	l = bx
aJ:
	dg = m.G1
	ax = 0
	Q = m.Env.PyObject_Repr(m, an)
	a = m.M
	if Q == ax {
		D = ax
		goto N
	}
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[79])))
	di = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	dj = m.G33
	if di == dj {
		p = Q
		goto aK
	}
	by = Fn10414(m, Q, dh)
	a = m.M
	if by == 0 {
		D = ax
		goto N
	}
	p = by
aK:
	bz = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	bA = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	dm = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bC = 25
	bD = 31
	bE = 2
	bF = 7
	C = Fn10415(m, b+80, 4, dm+dn+47, bB<<(uint(bC)%32)>>(uint(bD)%32)+int32(uint32(bB)>>(uint(bE)%32))&bF|(bA<<(uint(bC)%32)>>(uint(bD)%32)+int32(uint32(bA)>>(uint(bE)%32))&bF))
	a = m.M
	if C != 0 {
		goto ar
	}
	D = p
N:
	bG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bG {
		i = D
		j = B
		n = f
		goto b
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bH
	if bH != 0 {
		i = D
		j = B
		n = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	i = D
	j = B
	n = f
	goto b
as:
	ay = *(*int32)(unsafe.Add(a, uint32(f)+8))
	az = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bQ {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bQ + 1
aL:
	bR = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bR {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bR + 1
aM:
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bS {
		goto O
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bT
	if bT != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	bU = b + 72
	aA = az
	E = ay
	bV = 2
	goto at
aq:
	b9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b9 {
		goto P
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ca
	if ca != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
P:
	cb = m.G5
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < cc {
		v = cb
		G = c
		goto s
	}
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(cd))) = cc + 1
	v = cd
	G = c
	goto s
}
func Fn10451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dU, b, aI, dV, aJ, aK, bj, aL, bk, aM, bl, aN, bm, dW, dX, bn int32
	var dY, bo, dZ, bp, aO, bq, d0, ac, br, aP, bs, d1, ad, bt, aQ, d2 int32
	var ae, d3, d4, d5, af, bu, bv, C, ag, bw, bx, ah, by, bz, bA, ai int32
	var bB, aR, aS, aT, aU, bC, d6, bD, d7, bE, aV, d8, aj, bF, aW, d9 int32
	var ak, bG, al, am, n, D, bH, h, bI, E, ea, bJ, bK, bL, eb, ec int32
	var ed, an, bM, bN, ao, bO, bP, ap, bQ, bR, bS, bT, aX, ee, ef, F int32
	var bU, bV, aY, d, aZ, bW, bX, bY, eg, G, a0, bZ, b0, eh, a1, b1 int32
	var J, i, j, a2, g, b2, ei, c, b3, b4, ej, ek, b5, b6, aq, b7 int32
	var el, b8, a3, b9, ca, K, em, en, eo, ep, cb, cc, cd, eq, er, es int32
	var ar, ce, a4, cf, a5, cg, ch, L, N, ci, cj, f, ck, cl, et, a6 int32
	var H, O, eu, ev, cm, cn, co, cp, cq, e, p, cr, cs, ct, cu, cv int32
	var ew, ex, k, cw, cx, a7, cy, cz, cA, cB, ey, a8, ez, P, cC, cD int32
	var eA, eB, eC, cE, o, eD, eE, a9, ba, cF, cG, cH, cI, cJ, Q, I int32
	var cK, l, cL, cM, cN, cO, as, eF, eG, eH, eI, cP, cQ, cR, cS, R int32
	var eJ, eK, q, eL, eM, bb, bc, cT, cU, cV, cW, S, cX, bd, cY, eN int32
	var eO, T, cZ, c0, U, c1, c2, c3, c4, at, c5, eP, eQ, c6, eR, eS int32
	var be, bf, bg, bh, c7, c8, eT, eU, c9, da, db, bi, t, u, dc, dd int32
	var de, df, dg, dh, di, dj, dk, eV, dl, dm, eW, eX, eY, dn, do, dp int32
	var r, v, w, x, y, dq, dr, V, z, au, av, aw, A, ax, ay, B int32
	var ds, dt, du, dv, dw, dx, dy, dz, az, aA, aB, aC, aD, dA, W, X int32
	var Y, Z, aa, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, s, aE, dL int32
	var dM, aF, dN, dO, aG, dP, dQ, aH, dR, dS, ab int32
	var dT, eZ, e0 int64
	_, _, _, _, _, _ = d5, ea, ed, ep, es, eY
	dU = m.G0
	b = dU - 160
	m.G0 = b
	dT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dT
	aI = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dV
	eZ = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e0
	if l3 == 0 {
		goto B
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aJ < 0 {
		goto h
	}
	if aJ == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	case 4:
		goto ai
	default:
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 7657
	ea = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ak
	}
	bJ = E + 7868
al:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bJ
	if l2 < 1 {
		goto am
	}
	bK = 4
an:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bK
	if l2 < 1 {
		goto ao
	}
	bL = E + 29262
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bL
	eb = m.G16
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_Format(m, ec, E+106450, b)
	a = m.M
d:
	an = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if an == 0 {
		goto i
	}
	bM = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bM {
		goto i
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = bN
	if bN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
i:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ao == 0 {
		goto j
	}
	bO = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bO {
		goto j
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bP
	if bP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
j:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ap == 0 {
		goto k
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bQ {
		goto k
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bR
	if bR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
k:
	bS = m.G1
	Fn10304(m, bS+7633, 532, bS+2132)
	a = m.M
	ab = 0
e:
	m.G0 = b + 160
	return ab
b:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aE == 0 {
		goto l
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dL {
		goto l
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dM
	if dM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
l:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aF == 0 {
		goto m
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dN {
		goto m
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dO
	if dO != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
m:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aG == 0 {
		goto n
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dP {
		goto n
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dQ
	if dQ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
n:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aH == 0 {
		ab = s
		goto e
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dR {
		ab = s
		goto e
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dS
	if dS != 0 {
		ab = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	ab = s
	goto e
aq:
	bT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bT {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bT + 1
ar:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aX
	ee = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = D
	F = m.Env.PyObject_VectorcallMethod(m, ef, b+112, int32(-2147483647), aX)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bU {
		goto G
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bV
	if bV != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	if F != 0 {
		goto as
	}
	aY = 0
	az = aY
	aA = aY
	aB = aX
	aC = 535
	aD = aY
o:
	dA = m.G1
	Fn10304(m, dA+7633, aC, dA+2132)
	a = m.M
	W = 0
	X = az
	Y = aA
	Z = aB
	aa = aD
at:
	dB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dB {
		goto H
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dC
	if dC != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	if Z == 0 {
		goto p
	}
	dD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dD {
		goto p
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dE
	if dE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
p:
	if X == 0 {
		goto q
	}
	dF = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dF {
		goto q
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dG
	if dG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
q:
	if Y == 0 {
		goto r
	}
	dH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dH {
		goto r
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dI
	if dI != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
r:
	if aa == 0 {
		s = W
		goto b
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dJ {
		s = W
		goto b
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dK
	if dK != 0 {
		s = W
		goto b
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	s = W
	goto b
f:
	D = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bH = 0
	h = m.Env.PyList_New(m, bH)
	a = m.M
	if h != 0 {
		goto aq
	}
	bI = m.G1
	Fn10304(m, bI+7633, 534, bI+2132)
	a = m.M
	s = bH
	goto b
B:
	C = 0
	switch l2 + -1 {
	case 0:
		aR = C
		aS = C
		aT = C
		goto I
	case 1:
		bz = C
		bA = C
		goto J
	case 2:
		bx = C
		goto K
	case 3:
		goto au
	default:
		goto aj
	}
h:
	af = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if af == 0 {
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bu {
		goto d
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bv
	if bv != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto d
C:
	dW = m.G1
	dX = Fn10396(m, l3, l1+l2<<2, b+112, b+144, l2, aJ, dW+7657)
	a = m.M
	if dX < 0 {
		goto h
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bn != 0 {
		aO = bn
		goto av
	}
	dY = m.G5
	bo = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < bo {
		goto aw
	}
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dZ))) = bo + 1
aw:
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bp
	aO = bp
av:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bq != 0 {
		aP = bq
		goto ax
	}
	d0 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[87])))
	br = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < br {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = br + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ac
	aP = ac
ax:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bs != 0 {
		aQ = bs
		goto az
	}
	d1 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[88])))
	bt = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bt {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bt + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ad
	aQ = ad
az:
	if l2 != 0 {
		al = aO
		am = aP
		n = aQ
		goto f
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if d2 != 0 {
		al = aO
		am = aP
		n = aQ
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ae + 7657
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ae + 107070
	d3 = m.G16
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_Format(m, d4, ae+106450, b+80)
	a = m.M
	goto h
D:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bm {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bm + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aN
	goto C
E:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bl {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bl + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aM
	goto D
F:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bk {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bk + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aL
	goto E
ai:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bj {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bj + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aK
	goto F
I:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	bC = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bC {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bC + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aU
	if aR != 0 {
		aV = aR
		goto aG
	}
	d6 = m.G5
	bD = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < bD {
		goto aH
	}
	d7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d7))) = bD + 1
aH:
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bE
	aV = bE
aG:
	if aS != 0 {
		aW = aS
		goto aI
	}
	d8 = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[87])))
	bF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bF {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bF + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aj
	aW = aj
aI:
	if aT != 0 {
		al = aV
		am = aW
		n = aT
		goto f
	}
	d9 = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[88])))
	bG = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bG {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bG + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ak
	al = aV
	am = aW
	n = ak
	goto f
J:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bB {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bB + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ai
	aR = ai
	aS = bz
	aT = bA
	goto I
K:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	by = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < by {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = by + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ah
	bz = ah
	bA = bx
	goto J
au:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bw {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bw + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ag
	bx = ag
	goto K
ak:
	bJ = E + 8549
	goto al
am:
	bK = 1
	goto an
ao:
	bL = E + 107070
	goto ap
as:
	d = m.Env.PySequence_List(m, F)
	a = m.M
	if d != 0 {
		goto aO
	}
	aZ = 0
	r = F
	v = aZ
	w = aZ
	x = 535
	y = aZ
c:
	dq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dq {
		goto L
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dr
	if dr != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
L:
	V = 0
	if d == V {
		az = v
		aA = w
		aB = V
		aC = x
		aD = y
		goto o
	}
	z = V
	au = d
	av = v
	aw = w
	A = V
	ax = x
	ay = y
	B = V
s:
	ds = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ds {
		goto M
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dt
	if dt != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	if B == 0 {
		goto t
	}
	du = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < du {
		goto t
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dv
	if dv != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	if z == 0 {
		goto u
	}
	dw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dw {
		goto u
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dx
	if dx != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
u:
	if A == 0 {
		goto v
	}
	dy = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dy {
		goto v
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dz
	if dz != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	az = av
	aA = aw
	aB = au
	aC = ax
	aD = ay
	goto o
aO:
	bW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bW {
		goto N
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bX
	if bX != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
N:
	bY = 0
	eg = m.Env.PyList_Sort(m, d)
	a = m.M
	if !(bY <= eg) {
		G = 0
		z = G
		au = G
		av = G
		aw = G
		A = bY
		ax = 535
		ay = G
		B = G
		goto s
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		b0 = a0
		goto aP
	}
	bZ = a0 + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	b0 = bZ
aP:
	eh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= eh {
		goto aQ
	}
	a1 = 0
	be = b0
	bf = a1
	bg = a1
	bh = a1
aR:
	if 1073741823 < be {
		goto O
	}
	c7 = be + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c7
	if c7 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	c8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c8 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = c8 + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = n
	c9 = m.Env.PyObject_VectorcallMethod(m, eU, b+112, int32(-2147483646), int32(0))
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < da {
		goto P
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = db
	if db != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	if c9 == 0 {
		goto aT
	}
	W = c9
	X = bh
	Y = bf
	Z = d
	aa = bg
	goto at
Q:
	z = dn
	au = d
	av = i
	aw = j
	A = do
	ax = dp
	ay = g
	B = H
	goto s
R:
	dj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dj {
		goto S
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dk
	if dk != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
S:
	eV = Fn10416(m)
	a = m.M
	if eV != 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = di
	dl = m.G1
	if H != 0 {
		goto aV
	}
	dm = 29262
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dl + dm
	eW = m.G34
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = m.Env.PyErr_Format(m, eX, dl+55352, b+64)
	a = m.M
aU:
	dn = 0
	do = 0
	dp = 536
	goto Q
T:
	z = dd
	au = d
	av = p
	aw = e
	A = de
	ax = df
	ay = dg
	B = dh
	goto s
a:
	dc = 0
	dd = dc
	de = t
	df = u
	dg = k
	dh = dc
	goto T
w:
	t = bi
	u = 538
	goto a
aQ:
	b1 = b + 116
	J = 0
	i = J
	j = J
	a2 = J
	g = J
	b2 = J
aX:
	ei = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = *(*int32)(unsafe.Add(a, uint32(ei+a2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b3 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b3 + 1
aY:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ej = m.G13
	if b4 == ej {
		goto aZ
	}
	ek = m.G11
	if b4 != ek {
		goto a0
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b5 != 2 {
		K = b5
		goto U
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < b7 {
		b8 = b6
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = b7 + 1
	el = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b8 = el
a1:
	a3 = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if b9 <= 1073741823 {
		a5 = a3
		cg = b9
		ch = aq
		goto V
	}
	L = a3
	N = aq
W:
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ci {
		e = L
		p = N
		goto g
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cj
	if cj == 0 {
		co = c
		cp = L
		cq = N
		goto X
	}
	e = L
	p = N
g:
	if i == 0 {
		goto x
	}
	cr = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cr {
		goto x
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cs
	if cs != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	if j == 0 {
		goto y
	}
	ct = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ct {
		goto y
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cu
	if cu != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cv {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cv + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = al
	ew = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	k = m.Env.PyObject_VectorcallMethod(m, ex, b+112, int32(-2147483645), int32(0))
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cw {
		goto Y
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cx
	if cx != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Y:
	a7 = 0
	if k != 0 {
		goto a3
	}
	cy = 0
	dd = cy
	de = a7
	df = 537
	dg = g
	dh = cy
	goto T
a4:
	eS = *(*int32)(unsafe.Add(a, uint32(d)))
	be = eS
	bf = e
	bg = k
	bh = p
	goto aR
X:
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
	e = cp
	p = cq
	goto g
a0:
	f = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if f != 0 {
		goto a5
	}
	r = c
	v = i
	w = j
	x = 536
	y = g
	goto c
V:
	*(*int32)(unsafe.Add(a, uint32(a5))) = cg + 1
	L = a5
	N = ch
	goto W
a6:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ce {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = ce + 1
a7:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cf = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741824 <= cf {
		L = a4
		N = ar
		goto W
	}
	a5 = a4
	cg = cf
	ch = ar
	goto V
U:
	if K < 3 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	em = m.G1
	en = m.G34
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = m.Env.PyErr_Format(m, eo, em+106534, b+32)
	a = m.M
	r = c
	v = i
	w = j
	x = 536
	y = g
	goto c
aZ:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ca == 2 {
		goto a6
	}
	K = ca
	goto U
a8:
	cb = 536
	if K < 0 {
		r = c
		v = i
		w = j
		x = cb
		y = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K
	cc = m.G1
	if K == 1 {
		goto a9
	}
	cd = 29262
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cc + cd
	eq = m.G34
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = m.Env.PyErr_Format(m, er, cc+55352, b+48)
	a = m.M
	r = c
	v = i
	w = j
	x = cb
	y = g
	goto c
a9:
	cd = 107070
	goto ba
a5:
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ck {
		goto Z
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cl
	if cl != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	et = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(et)+112))
	H = m.T0[a6].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if H == 0 {
		di = 0
		goto R
	}
	O = m.T0[a6].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if O == 0 {
		di = 1
		goto R
	}
	eu = m.T0[a6].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	ev = Fn10411(m, eu, 2)
	a = m.M
	if !(0 <= ev) {
		dn = O
		do = f
		dp = 536
		goto Q
	}
	cm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cm {
		e = O
		p = H
		goto g
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cn
	if cn != 0 {
		e = O
		p = H
		goto g
	}
	co = f
	cp = O
	cq = H
	goto X
a3:
	if g == 0 {
		goto z
	}
	cz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cz {
		goto z
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cA
	if cA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	cB = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[77])))
	a8 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[78])))
	ez = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, ey, a8, ez)
	a = m.M
	if P == 0 {
		goto bb
	}
	cC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cC {
		o = P
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cC + 1
	o = P
aa:
	eD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eE = m.G32
	if eD == eE {
		goto bc
	}
	cJ = -2147483647
	Q = o
	I = 0
	cK = b1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	l = Fn10296(m, Q, cK, cJ)
	a = m.M
	if I == 0 {
		goto A
	}
	cL = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cL {
		goto A
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cM
	if cM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
A:
	cN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cN {
		goto ab
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cO
	if cO != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ab:
	as = 0
	if l == as {
		bi = as
		goto w
	}
	eF = m.G26
	if l == eF {
		goto ac
	}
	eG = m.G14
	if l == eG {
		goto ac
	}
	eH = m.G5
	if l != eH {
		goto be
	}
ac:
	eI = m.G26
	cQ = base.B2i32(l == eI)
bf:
	cR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cR {
		goto ad
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cS
	if cS != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ad:
	if cQ == 0 {
		goto bg
	}
	R = 539
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[75])))
	q = Fn10294(m, eK)
	a = m.M
	if q == 0 {
		t = as
		u = R
		goto a
	}
	eL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eM = m.G32
	if eL == eM {
		goto bh
	}
	S = q
	cX = -2147483647
	bd = 0
	cY = b1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bd
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eO
	T = Fn10296(m, S, cY, cX)
	a = m.M
	Fn10278(m, bd)
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cZ {
		goto ae
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = c0
	if c0 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ae:
	U = 0
	if T == U {
		t = U
		u = R
		goto a
	}
	c1 = 0
	Fn10335(m, T, c1, c1)
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c2 {
		t = U
		u = R
		goto a
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c3
	if c3 != 0 {
		t = U
		u = R
		goto a
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	t = U
	u = R
	goto a
bb:
	cD = m.Env.PyErr_Occurred(m)
	a = m.M
	if cD == 0 {
		goto bj
	}
	eA = m.G20
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_GivenExceptionMatches(m, cD, eB)
	a = m.M
	if eC == 0 {
		bi = a7
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bj:
	cE = Fn10297(m, a8)
	a = m.M
	if cE == 0 {
		bi = a7
		goto w
	}
	o = cE
	goto aa
bc:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cF {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cF + 1
bk:
	cG = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cG {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cG + 1
bl:
	cH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cH {
		goto af
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cI
	if cI != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
af:
	cJ = 2
	Q = a9
	I = ba
	cK = b + 112
	goto bd
be:
	cP = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= cP {
		cQ = cP
		goto bf
	}
	r = l
	v = p
	w = e
	x = 538
	y = k
	goto c
bg:
	c4 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	at = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if c4 <= at {
		goto ag
	}
	if at <= c4>>1 {
		goto ag
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c5 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = c5 + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = at + 1
	eP = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(eP+at<<2))) = k
bn:
	c6 = b2 + 1
	eR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if c6 < eR {
		i = p
		j = e
		a2 = a2 + 4
		g = k
		b2 = c6
		goto aX
	}
	goto a4
bh:
	bb = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cT {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cT + 1
bo:
	cU = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cU {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cU + 1
bp:
	cV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cV {
		goto ah
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cW
	if cW != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ah:
	S = bb
	cX = 2
	bd = bc
	cY = b + 112
	goto bi
ag:
	eQ = m.Env.PyList_Append(m, h, k)
	a = m.M
	if eQ != -1 {
		goto bn
	}
	t = as
	u = 540
	goto a
aT:
	az = bh
	aA = bf
	aB = d
	aC = 541
	aD = bg
	goto o
aV:
	dm = 107070
	goto aW
}
func Fn11436(m *base.Module, l0 int32) int32 {
	a := m.M
	var cR, e, cS, aG, cT, cU, cV, aH, aI, Q, ac, aJ, aK, aL, aM, aN int32
	var aO, ad, cW, cX, cY, cZ, ae, aP, af, aQ, c0, aR, ag, c1, aS, c2 int32
	var aT, aU, aV, aW, aX, aY, aZ, ah, i, E, a0, a1, ai, c3, c4, A int32
	var R, w, c5, c6, a2, a3, c7, a4, a5, aj, F, c8, c9, ak, S, al int32
	var am, T, U, an, V, ao, ap, da, db, a6, a7, W, dc, X, a8, a9 int32
	var dd, ba, bb, de, x, bc, df, bd, dg, be, dh, bf, di, bg, dj, bh int32
	var dk, bi, bj, bk, aq, dl, dm, dn, bl, do, bm, G, bn, bo, bp, bq int32
	var dp, dq, br, dr, ds, dt, ar, du, bs, dv, dw, dx, as, dy, dz, dA int32
	var dB, at, dC, dD, bt, dE, dF, k, au, dG, bu, bv, dH, dI, dJ, dK int32
	var dL, dM, bw, dN, l, bx, by, Y, bz, B, dO, dP, dQ, bA, bB, C int32
	var dR, dS, dT, bC, bD, bE, bF, bG, dU, H, dV, y, bH, dW, bI, D int32
	var dX, dY, dZ, bJ, bK, bL, bM, I, d0, d1, d2, d3, o, d4, d5, av int32
	var bN, bO, bP, d6, d7, d8, bQ, bR, J, d9, ea, eb, ec, j, ed, Z int32
	var ee, ef, bS, aw, eg, bT, eh, ei, ax, bU, ej, ek, el, bV, bW, ay int32
	var em, en, eo, b, bX, K, ep, eq, er, es, n, et, eu, az, bY, ev int32
	var ew, ex, bZ, ey, ez, b0, b1, b2, b3, L, eA, eB, eC, eD, p, eE int32
	var eF, eG, eH, b4, eI, eJ, b5, b6, b7, b8, N, eK, eL, eM, eN, q int32
	var eO, eP, eQ, eR, b9, eS, eT, ca, cb, cc, cd, O, eU, eV, eW, eX int32
	var r, eY, eZ, e0, e1, ce, e2, e3, cf, cg, ch, ci, P, e4, e5, e6 int32
	var e7, s, e8, e9, fa, fb, cj, fc, fd, ck, cl, cm, cn, co, fe, ff int32
	var z, fg, cp, fh, fi, fj, cq, cr, cs, ct, t, cu, cv, cw, fk, fl int32
	var fm, cx, cy, fn, fo, fp, cz, cA, u, v, f, g, h, cB, cC, aa int32
	var cD, cE, cF, aA, aB, cG, cH, fq, fr, fs, aC, aD, cI, cJ, cK, cL int32
	var c, d, ft, cM, fu, fv, aE, cN, ab, fw, cO, cP, fx, fy, fz, fA int32
	var fB, fC, cQ, aF int32
	var fD, fE int64
	_, _, _, _, _, _, _, _, _ = c0, d4, ed, et, eE, eO, eY, e8, fg
	cR = m.G0
	e = cR - 256
	m.G0 = e
	cS = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[92])))
	if aG == 0 {
		goto C
	}
	if aG != l0 {
		goto D
	}
	aF = 0
h:
	m.G0 = e + 256
	return aF
C:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aH {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aH + 1
E:
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[92]))) = l0
	Q = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[93]))) = Q
	ac = 0
	if Q != 0 {
		goto F
	}
	c = ac
	d = 1
a:
	ft = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[92])))
	if cM == 0 {
		goto G
	}
	fu = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[93])))
	if c^1|base.B2i32(fv == 0) != 0 {
		ab = cM
		goto H
	}
	aE = m.G1
	Fn11450(m, aE+21808, d, aE+1690)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[92])))
	if cN == 0 {
		goto d
	}
	ab = cN
H:
	fw = m.G1
	*(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[92]))) = 0
	cO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cO {
		goto d
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cP
	if cP != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
d:
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[92])))
	if fC != 0 {
		goto I
	}
	cQ = -1
J:
	aF = cQ
	goto h
D:
	cT = m.G1
	cU = m.G6
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	m.Env.PyErr_SetString(m, cV, cT+101941)
	a = m.M
	aF = -1
	goto h
F:
	aJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aJ {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aJ + 1
K:
	aK = m.G1
	aL = m.Env.PyImport_AddModuleRef(m, aK+21121)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[94]))) = aL
	if aL == 0 {
		c = ac
		d = 1
		goto a
	}
	aM = m.G1
	aN = m.Env.PyImport_AddModuleRef(m, aM+68504)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[95]))) = aN
	if aN == 0 {
		c = ac
		d = 1
		goto a
	}
	aO = 0
	ad = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[92])))
	cX = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[94])))
	cY = m.Env.PyObject_SetAttrString(m, cW, ad+88218, cX)
	a = m.M
	if !(aO <= cY) {
		c = aO
		d = 1
		goto a
	}
	cZ = m.G7
	ae = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if ae&-65536 == 51314688 {
		goto L
	}
	aP = 16
	*(*int32)(unsafe.Add(a, uint32(e+32))) = int32(uint32(ae) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+36))) = int32(uint32(ae)>>(uint(aP)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 64424509443
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = af + 21813
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = af + 57751
	aQ = e + 48
	c0 = m.Env.PyOS_snprintf(m, aQ, int32(200), af+79204, e+aP)
	a = m.M
	aR = 1
	ag = 0
	c1 = m.Env.PyErr_WarnEx(m, ag, aQ, aR)
	a = m.M
	if c1 < ag {
		c = ag
		d = aR
		goto a
	}
L:
	aS = 0
	c2 = m.G1
	aT = m.Env.PyTuple_New(m, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[96]))) = aT
	if aT == 0 {
		c = aS
		d = 1
		goto a
	}
	aU = 0
	aV = m.G1
	aW = m.Env.PyBytes_FromStringAndSize(m, aV+107070, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[97]))) = aW
	if aW == 0 {
		c = aU
		d = 1
		goto a
	}
	aX = 0
	aY = m.G1
	aZ = m.Env.PyUnicode_FromStringAndSize(m, aY+107070, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[98]))) = aZ
	if aZ == 0 {
		c = aX
		d = 1
		goto a
	}
	ah = 0
	i = m.Env.PyBytes_FromStringAndSize(m, ah, int32(3361))
	a = m.M
	if i == ah {
		c = ah
		d = 1
		goto a
	}
	E = i + 16
	a0 = 0
	a1 = a0
	ai = a0
M:
	c3 = m.G1
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c3+635728+ai))))
	A = a1
	R = c4 | 65280
	w = ai + 1
N:
	if R&1 == 0 {
		goto O
	}
	c5 = m.G1
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(c5+635728+w))))
	*(*uint8)(unsafe.Add(a, uint32(E+A))) = uint8(c6)
	a2 = 1
	T = A + a2
	U = w + a2
P:
	if 3361 <= uint32(T) {
		goto Q
	}
	if R&512 == 0 {
		a1 = T
		ai = U
		goto M
	}
	A = T
	R = int32(uint32(R) >> 1)
	w = U
	goto N
Q:
	if U != 1960 {
		goto R
	}
	an = 0
	V = an
	ao = an
	ap = an
S:
	da = m.G1
	db = int32(*(*uint16)(unsafe.Add(a, uint32(da+635408+V))))
	a6 = db & 2047
	a7 = 0
	W = m.Env.PyUnicode_DecodeUTF8(m, E+ao, a6, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = W
	if W == a7 {
		X = W
		goto i
	}
	if uint32(ap) < 10 {
		X = W
		goto i
	}
	m.Env.PyUnicode_InternInPlace(m, e+48)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(e)+48))
	X = dc
i:
	if X != 0 {
		goto T
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a8 {
		goto g
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a9
	if a9 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	c = 0
	d = 1
	goto a
O:
	a3 = w + 2
	c7 = m.G1
	a4 = c7 + 635728 + w
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(a4))))
	aj = a5 & 255
	F = int32(*(*uint8)(unsafe.Add(a, uint32(a4+1))))
	if a5 <= -1 {
		goto U
	}
	ak = a3
	S = F
	al = aj
j:
	am = S + 3
	if am == 0 {
		goto V
	}
	base.MemoryCopy(m, E+A, E+(A-(al+S))+-3, am)
V:
	T = am + A
	U = ak
	goto P
U:
	if !(base.I32_extend8_s(F) < 0) {
		ak = a3
		S = F & 31
		al = F<<2&384 + aj
		goto j
	}
	c8 = m.G1
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(c8+635728+w+2))))
	ak = w + 3
	S = c9
	al = F<<7&16256 + aj
	goto j
k:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	c = cK
	d = cL
	goto a
R:
	fq = m.G1
	fr = m.G6
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	m.Env.PyErr_SetString(m, fs, fq+77708)
	a = m.M
	aC = 0
	aD = 1
	cI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cI {
		c = aC
		d = aD
		goto a
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cJ
	if cJ != 0 {
		c = aC
		d = aD
		goto a
	}
	cK = aC
	cL = aD
	goto k
W:
	de = m.G1
	x = E + ba
	bc = m.Env.PyBytes_FromStringAndSize(m, x, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[99]))) = bc
	if bc == 0 {
		goto f
	}
	df = m.G1
	bd = m.Env.PyBytes_FromStringAndSize(m, x+2, int32(64))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[100]))) = bd
	if bd == 0 {
		goto f
	}
	dg = m.G1
	be = m.Env.PyBytes_FromStringAndSize(m, x+66, int32(35))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[101]))) = be
	if be == 0 {
		goto f
	}
	dh = m.G1
	bf = m.Env.PyBytes_FromStringAndSize(m, x+101, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[102]))) = bf
	if bf == 0 {
		goto f
	}
	di = m.G1
	bg = m.Env.PyBytes_FromStringAndSize(m, x+105, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[103]))) = bg
	if bg == 0 {
		goto f
	}
	dj = m.G1
	bh = m.Env.PyBytes_FromStringAndSize(m, x+110, int32(80))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[104]))) = bh
	if bh == 0 {
		goto f
	}
	dk = m.G1
	bi = m.Env.PyBytes_FromStringAndSize(m, x+190, int32(45))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[105]))) = bi
	if bi == 0 {
		goto f
	}
	bj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bj {
		goto l
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bk
	if bk != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	aq = 152
X:
	dl = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(dl+1022756+aq)))
	dn = m.Env.PyObject_Hash(m, dm)
	a = m.M
	if dn == -1 {
		goto g
	}
	bl = aq + 4
	if bl != 488 {
		aq = bl
		goto X
	}
	do = m.G8
	*(*int32)(unsafe.Add(a, uint32(e))) = do
	bm = 1
	G = m.Env.PyTuple_Pack(m, bm, e)
	a = m.M
	if G == 0 {
		goto Y
	}
	bn = m.G1
	bo = Fn11437(m, 0, bn+888632, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[106]))) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bp {
		br = bo
		goto Z
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bq
	if bq != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aa:
	dp = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[106])))
	br = dq
Z:
	if br != 0 {
		goto m
	}
Y:
	dr = m.Env.PyErr_Occurred(m)
	a = m.M
	if dr == 0 {
		goto m
	}
	c = 1
	d = bm
	goto a
T:
	dd = m.G1
	*(*int32)(unsafe.Add(a, uint32(dd+1022756+V+152))) = X
	ba = ao + a6
	bb = ap + 1
	if bb != 77 {
		V = V + 4
		ao = ba
		ap = bb
		goto S
	}
	goto W
f:
	aA = 0
	aB = 1
	cG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cG {
		c = aA
		d = aB
		goto a
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cH
	if cH == 0 {
		cK = aA
		cL = aB
		goto k
	}
	c = aA
	d = aB
	goto a
m:
	ds = m.Env.PyErr_Occurred(m)
	a = m.M
	if ds != 0 {
		goto c
	}
	dt = m.Env.PyErr_Occurred(m)
	a = m.M
	if dt != 0 {
		goto c
	}
	ar = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[106])))
	bs = Fn11437(m, du, ar+888712, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[107]))) = bs
	if bs != 0 {
		goto ab
	}
	dv = m.Env.PyErr_Occurred(m)
	a = m.M
	if dv != 0 {
		goto c
	}
ab:
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[108])))
	if dx == 0 {
		goto ac
	}
	as = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[92])))
	dz = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[109])))
	dA = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[110])))
	dB = m.Env.PyObject_SetAttr(m, dy, dz, dA)
	a = m.M
	if dB < 0 {
		goto c
	}
ac:
	at = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if at == 0 {
		goto c
	}
	dC = m.G1
	dD = m.Env.PyDict_GetItemString(m, at, dC+21813)
	a = m.M
	if dD != 0 {
		goto ad
	}
	bt = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[92])))
	dF = m.Env.PyDict_SetItemString(m, at, bt+21813, dE)
	a = m.M
	if dF < 0 {
		goto c
	}
ad:
	k = m.G1
	au = m.G9
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[111]))) = au
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[112]))) = au
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[113]))) = au
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[114]))) = k + 1023208
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[115]))) = k + 1023164
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[116]))) = k + 1023132
	dG = m.G5
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = dG
	bu = 1
	bv = m.Env.PyTuple_FromArray(m, e+48, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[117]))) = bv
	if bv != 0 {
		goto ae
	}
	c = 1
	d = bu
	goto a
c:
	cF = 1
	c = cF
	d = cF
	goto a
ae:
	dH = Fn11438(m)
	a = m.M
	if dH < 0 {
		goto c
	}
	dI = Fn11439(m)
	a = m.M
	if dI < 0 {
		goto c
	}
	dJ = Fn11440(m)
	a = m.M
	if dJ < 0 {
		goto c
	}
	dK = Fn11441(m)
	a = m.M
	if dK < 0 {
		goto c
	}
	dL = Fn11442(m)
	a = m.M
	if dL < 0 {
		goto c
	}
	dM = Fn11443(m)
	a = m.M
	if dM < 0 {
		goto c
	}
	bw = m.G1
	fD = *(*int64)(unsafe.Add(a, uint32(bw)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = fD
	dN = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[119])))
	l = Fn11444(m, dN, e+48, 2)
	a = m.M
	if l == 0 {
		goto c
	}
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[120])))
	Y = 1
	bz = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[118])))
	B = Fn11445(m, l, bz)
	a = m.M
	if B == 0 {
		u = Y
		v = l
		goto e
	}
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[93])))
	dQ = m.Env.PyDict_SetItem(m, dP, bz, B)
	a = m.M
	if dQ < 0 {
		f = Y
		g = B
		h = l
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bA {
		goto n
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bB
	if bB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	C = Fn11445(m, l, by)
	a = m.M
	if C == 0 {
		u = Y
		v = l
		goto e
	}
	dR = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[93])))
	dT = m.Env.PyDict_SetItem(m, dS, by, C)
	a = m.M
	if dT < 0 {
		f = Y
		g = C
		h = l
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bC {
		goto o
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bD
	if bD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
o:
	bE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bE {
		goto p
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bF
	if bF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	bG = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = dU
	H = 1
	dV = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[122])))
	y = Fn11444(m, dV, e+48, H)
	a = m.M
	if y != 0 {
		goto af
	}
	c = H
	d = 2
	goto a
b:
	cB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cB {
		goto q
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cC
	if cC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	aa = 1
	if g == 0 {
		c = aa
		d = f
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cD {
		c = aa
		d = f
		goto a
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cE
	if cE != 0 {
		c = aa
		d = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = aa
	d = f
	goto a
e:
	f = u
	g = 0
	h = v
	goto b
af:
	bH = 2
	dW = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[121])))
	D = Fn11445(m, y, bI)
	a = m.M
	if D == 0 {
		u = bH
		v = y
		goto e
	}
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[93])))
	dZ = m.Env.PyDict_SetItem(m, dY, bI, D)
	a = m.M
	if dZ < 0 {
		f = bH
		g = D
		h = y
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bJ {
		goto r
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bK
	if bK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
r:
	bL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bL {
		goto s
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bM
	if bM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	I = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[123])))
	d1 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[124])))
	d2 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[93])))
	d3 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[125])))
	o = Fn11446(m, I+888512, d0, d1, d2, d3)
	a = m.M
	if o == 0 {
		c = H
		d = 5
		goto a
	}
	d4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, o)
	a = m.M
	d5 = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(o)+64)) = av
	bN = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bN {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bN + 1
ag:
	bO = 0
	bP = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[93])))
	d7 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[123])))
	d8 = m.Env.PyDict_SetItem(m, d6, d7, o)
	a = m.M
	if !(bO <= d8) {
		f = 5
		g = bO
		h = o
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bQ {
		goto t
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bR
	if bR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	J = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[126])))
	ea = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[124])))
	eb = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[93])))
	ec = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[127])))
	j = Fn11446(m, J+888528, d9, ea, eb, ec)
	a = m.M
	if j == 0 {
		c = H
		d = 24
		goto a
	}
	ed = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, j)
	a = m.M
	Z = 0
	ee = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[128])))
	bS = m.Env.PyObject_CallObject(m, ef, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = bS
	aw = 24
	if bS == Z {
		f = aw
		g = Z
		h = j
		goto b
	}
	eg = m.G1
	fE = *(*int64)(unsafe.Add(a, uint32(eg)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = fE
	bT = m.Env.PyTuple_FromArray(m, e+48, int32(2))
	a = m.M
	if bT == 0 {
		f = aw
		g = Z
		h = j
		goto b
	}
	eh = *(*int32)(unsafe.Add(a, uint32(j)+56))
	*(*int32)(unsafe.Add(a, uint32(eh)+8)) = bT
	ei = m.G2
	*(*int32)(unsafe.Add(a, uint32(j)+72)) = ei + 6523
	ax = 0
	bU = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[93])))
	ek = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[126])))
	el = m.Env.PyDict_SetItem(m, ej, ek, j)
	a = m.M
	if el < ax {
		f = aw
		g = ax
		h = j
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bV {
		goto u
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bW
	if bW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	ay = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[130])))
	en = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[124])))
	eo = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[131])))
	b = Fn11448(m, em, en, eo)
	a = m.M
	if b == 0 {
		c = H
		d = 78
		goto a
	}
	bX = 114
	K = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[132])))
	eq = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[124])))
	er = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[93])))
	es = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[133])))
	n = Fn11446(m, K+888552, ep, eq, er, es)
	a = m.M
	if n == 0 {
		f = bX
		g = ax
		h = b
		goto b
	}
	et = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, n)
	a = m.M
	eu = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = az
	bY = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bY {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bY + 1
ah:
	ev = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ew = m.G9
	ex = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[134])))
	if ev != ew {
		goto ai
	}
	ey = m.Env.PyDict_SetItem(m, b, bZ, n)
	a = m.M
	b0 = ey
aj:
	if 0 <= b0 {
		goto ak
	}
	f = bX
	g = n
	h = b
	goto b
ai:
	ez = m.Env.PyObject_SetItem(m, b, bZ, n)
	a = m.M
	b0 = ez
	goto aj
ak:
	b1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b1 {
		goto v
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b2
	if b2 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	b3 = 120
	L = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[135])))
	eB = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[124])))
	eC = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[93])))
	eD = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[136])))
	p = Fn11446(m, L+888568, eA, eB, eC, eD)
	a = m.M
	if p == 0 {
		u = b3
		v = b
		goto e
	}
	eE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, p)
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eG = m.G9
	eH = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[137])))
	if eF != eG {
		goto al
	}
	eI = m.Env.PyDict_SetItem(m, b, b4, p)
	a = m.M
	b5 = eI
am:
	if b5 < 0 {
		f = b3
		g = p
		h = b
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b6 {
		goto w
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b7
	if b7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	b8 = 133
	N = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[138])))
	eL = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[124])))
	eM = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[93])))
	eN = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[139])))
	q = Fn11446(m, N+888584, eK, eL, eM, eN)
	a = m.M
	if q == 0 {
		u = b8
		v = b
		goto e
	}
	eO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, q)
	a = m.M
	eP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eQ = m.G9
	eR = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[140])))
	if eP != eQ {
		goto an
	}
	eS = m.Env.PyDict_SetItem(m, b, b9, q)
	a = m.M
	ca = eS
ao:
	if ca < 0 {
		f = b8
		g = q
		h = b
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cb {
		goto x
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cc
	if cc != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	cd = 159
	O = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[141])))
	eV = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[124])))
	eW = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[93])))
	eX = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[142])))
	r = Fn11446(m, O+888600, eU, eV, eW, eX)
	a = m.M
	if r == 0 {
		u = cd
		v = b
		goto e
	}
	eY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, r)
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e0 = m.G9
	e1 = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[143])))
	if eZ != e0 {
		goto ap
	}
	e2 = m.Env.PyDict_SetItem(m, b, ce, r)
	a = m.M
	cf = e2
aq:
	if cf < 0 {
		f = cd
		g = r
		h = b
		goto b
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
	ci = 167
	P = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[144])))
	e5 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[124])))
	e6 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[93])))
	e7 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[145])))
	s = Fn11446(m, P+888616, e4, e5, e6, e7)
	a = m.M
	if s == 0 {
		u = ci
		v = b
		goto e
	}
	e8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fa = m.G9
	fb = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[146])))
	if e9 != fa {
		goto ar
	}
	fc = m.Env.PyDict_SetItem(m, b, cj, s)
	a = m.M
	ck = fc
as:
	if ck < 0 {
		f = ci
		g = s
		h = b
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cl {
		goto z
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cm
	if cm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	cn = 78
	co = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[130])))
	ff = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[96])))
	z = Fn11449(m, fe, ff, b)
	a = m.M
	if z == 0 {
		u = cn
		v = b
		goto e
	}
	fg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	cp = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[93])))
	fi = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[130])))
	fj = m.Env.PyDict_SetItem(m, fh, fi, z)
	a = m.M
	if fj < 0 {
		f = cn
		g = z
		h = b
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cq {
		goto A
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cr
	if cr != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	cs = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cs {
		goto B
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ct
	if ct != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
B:
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		goto c
	}
	cu = 0
	cv = 1
	cw = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[147])))
	fl = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[148])))
	fm = m.Env.PyDict_SetItem(m, t, fk, fl)
	a = m.M
	if fm < cu {
		f = cv
		g = cu
		h = t
		goto b
	}
	cx = 0
	cy = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[93])))
	fo = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[149])))
	fp = m.Env.PyDict_SetItem(m, fn, fo, t)
	a = m.M
	if fp < cx {
		f = cv
		g = cx
		h = t
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cz {
		goto d
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cA
	if cA != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
al:
	eJ = m.Env.PyObject_SetItem(m, b, b4, p)
	a = m.M
	b5 = eJ
	goto am
an:
	eT = m.Env.PyObject_SetItem(m, b, b9, q)
	a = m.M
	ca = eT
	goto ao
ap:
	e3 = m.Env.PyObject_SetItem(m, b, ce, r)
	a = m.M
	cf = e3
	goto aq
ar:
	fd = m.Env.PyObject_SetItem(m, b, cj, s)
	a = m.M
	ck = fd
	goto as
G:
	fx = m.Env.PyErr_Occurred(m)
	a = m.M
	if fx != 0 {
		goto d
	}
	fy = m.G1
	fz = m.G3
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	m.Env.PyErr_SetString(m, fA, fy+21808)
	a = m.M
	goto d
I:
	cQ = 0
	goto J
}
func Fn12131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, di, b, aK, as, at, aL, au, aM, av, aN, dj, dk, aO, dl, V int32
	var aP, aw, aQ, dm, aR, dn, aS, ax, do, W, dp, dq, dr, X, aT, aU int32
	var Y, aV, aW, Z, aX, ay, az, aA, aY, ds, aa, aZ, aB, dt, a0, du int32
	var a1, d, A, c, a2, dv, a3, dw, a4, dx, B, dy, a5, a6, a7, dz int32
	var dA, dB, ab, a8, a9, ac, ba, bb, bc, dC, k, dD, bd, be, dE, dF int32
	var dG, dH, bf, ad, bg, bh, bi, dI, dJ, bj, dK, bk, dL, dM, u, bl int32
	var bm, bn, bo, dN, dO, bp, dP, dQ, G, aC, bq, br, bs, dR, bt, bu int32
	var dS, dT, dU, dV, dW, bv, aD, bw, dX, dY, bx, dZ, d0, H, aE, by int32
	var bz, bA, d1, bB, d2, bC, d3, d4, v, ae, bD, bE, bF, bG, l, d5 int32
	var bH, d6, bI, d7, d8, w, n, bJ, bK, bL, d9, ea, bM, eb, bN, ec int32
	var bO, ed, ee, x, ef, eg, eh, o, bP, bQ, bR, ei, ej, ek, q, bS int32
	var el, em, bT, en, eo, bU, bV, bW, bX, bY, I, bZ, b0, b1, b2, ep int32
	var eq, J, b3, b4, af, aF, b5, b6, b7, er, b8, es, b9, et, eu, g int32
	var ev, ew, ca, cb, cc, ex, ag, aG, cd, f, ey, ce, ez, cf, eA, eB int32
	var h, cg, eC, eD, ch, ci, cj, eE, ah, aH, ck, r, e, cl, cm, eF int32
	var cn, eG, co, eH, cp, cq, cr, eI, cs, ct, cu, eJ, cv, eK, cw, cx int32
	var cy, cz, cA, eL, cB, eM, cC, eN, cD, eO, eP, eQ, eR, eS, eT, eU int32
	var eV, eW, eX, eY, ai, C, aj, ak, K, al, cE, cF, cG, cH, cI, cJ int32
	var s, cK, cL, cM, cN, y, cO, eZ, e0, cP, cQ, cR, cS, cT, z, cU int32
	var D, L, N, O, cV, cW, P, Q, R, cX, cY, E, F, am, an, cZ int32
	var c0, ao, c1, aI, c2, c3, c4, c5, i, j, c6, S, aJ, c7, c8, c9 int32
	var p, t, da, db, ap, dc, dd, aq, de, df, ar, dg, dh, T int32
	var e1, e2 int64
	var e3, e4 float64
	_, _, _, _ = dr, dy, dB, eW
	U = 0
	di = m.G0
	b = di - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aK = m.G1
	e1 = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e2
	if l3 == U {
		goto z
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if as < 0 {
		goto k
	}
	if as == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto ah
	default:
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 13123
	dy = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aj
	}
	a5 = B + 7868
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a5
	if l2 < 1 {
		goto al
	}
	a6 = 3
am:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a6
	if l2 < 1 {
		goto an
	}
	a7 = B + 29262
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a7
	dz = m.G16
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, B+106450, b)
	a = m.M
f:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab == 0 {
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a8 {
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = a9
	if a9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
l:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ac == 0 {
		goto m
	}
	ba = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ba {
		goto m
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bb
	if bb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
m:
	bc = m.G1
	Fn11792(m, bc+13100, 974, bc+1278)
	a = m.M
	T = 0
g:
	m.G0 = b + 112
	return T
D:
	if k != 0 {
		goto ap
	}
	i = 995
	j = d
a:
	c6 = m.G1
	Fn11792(m, c6+13100, i, c6+1278)
	a = m.M
	p = 0
	t = j
d:
	da = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < da {
		goto E
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = db
	if db != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
E:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ap == 0 {
		goto n
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dc {
		goto n
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dd
	if dd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
n:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aq == 0 {
		goto o
	}
	de = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < de {
		goto o
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = df
	if df != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
o:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ar == 0 {
		T = p
		goto g
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dg {
		T = p
		goto g
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dh
	if dh != 0 {
		T = p
		goto g
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	T = p
	goto g
aq:
	dC = m.Env.PyObject_GetAttr(m, c, a3)
	a = m.M
	k = dC
	goto D
h:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a2 + 1
ar:
	dv = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[153])))
	dw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(dw)+72))
	if a4 == 0 {
		goto aq
	}
	dx = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, c, a3)
	a = m.M
	k = dx
	goto D
z:
	switch l2 + -1 {
	case 0:
		ay = 0
		az = U
		goto F
	case 1:
		aW = U
		goto G
	case 2:
		goto as
	default:
		goto ai
	}
k:
	X = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if X == 0 {
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aT {
		goto f
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = aU
	if aU != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto f
A:
	dj = m.G1
	dk = Fn11978(m, l3, l1+l2<<2, b+96, b+72, l2, as, dj+13123)
	a = m.M
	if dk < 0 {
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aO != 0 {
		aw = aO
		goto at
	}
	dl = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[152])))
	aP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aP {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aP + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = V
	aw = V
at:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aQ != 0 {
		ax = aQ
		goto av
	}
	dm = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < aR {
		goto aw
	}
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(dn))) = aR + 1
aw:
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aS
	ax = aS
av:
	if l2 != 0 {
		d = aw
		A = ax
		goto h
	}
	do = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if do != 0 {
		d = aw
		A = ax
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = W + 13123
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W + 107070
	dp = m.G16
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, W+106450, b+48)
	a = m.M
	goto k
B:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aN {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aN + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	goto A
C:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aM {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aM + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	goto B
ah:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aL {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aL + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = at
	goto C
F:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aY {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = aY + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	if ay != 0 {
		aB = ay
		goto aB
	}
	ds = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[152])))
	aZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aZ {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aZ + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	aB = aa
aB:
	if az != 0 {
		d = aB
		A = az
		goto h
	}
	dt = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < a0 {
		goto aD
	}
	du = m.G5
	*(*int32)(unsafe.Add(a, uint32(du))) = a0 + 1
aD:
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a1
	d = aB
	A = a1
	goto h
G:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aX {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aX + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Z
	ay = Z
	az = aW
	goto F
as:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aV {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aV + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Y
	aW = Y
	goto G
aj:
	a5 = B + 8549
	goto ak
al:
	a6 = 1
	goto am
an:
	a7 = B + 107070
	goto ao
p:
	c7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c7 {
		goto H
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = c8
	if c8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
H:
	c9 = m.G1
	Fn11792(m, c9+13100, aJ, c9+1278)
	a = m.M
	p = 0
	t = d
	goto d
ap:
	dD = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[154])))
	if k != bd {
		goto aG
	}
	ad = 1
q:
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bg {
		goto I
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bh
	if bh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
I:
	if ad == 0 {
		goto aH
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		p = c
		t = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bi + 1
	p = c
	t = d
	goto d
aG:
	be = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dE = m.G27
	if be == dE {
		dF = *(*int32)(unsafe.Add(a, uint32(k)+8))
		ad = dF & 1
		goto q
	}
	dG = m.G25
	if be == dG {
		e3 = *(*float64)(unsafe.Add(a, uint32(k)+8))
		ad = base.F64_eq(e3, float64(0))
		goto q
	}
	dH = m.Env.PyObject_RichCompare(m, k, bd, int32(2))
	a = m.M
	bf = Fn12007(m, dH)
	a = m.M
	if 0 <= bf {
		ad = bf
		goto q
	}
	S = k
	aJ = 995
	goto p
aH:
	dI = m.G5
	if A != dI {
		goto aI
	}
	l = d
r:
	d5 = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[155])))
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(d6)+72))
	if bI == 0 {
		goto aJ
	}
	d7 = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, c, bH)
	a = m.M
	w = d7
aK:
	if w != 0 {
		goto aL
	}
	i = 1005
	j = l
	goto a
J:
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
	i = c4
	j = d
	goto a
aI:
	dJ = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[153])))
	dK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(dK)+72))
	if bk == 0 {
		goto aM
	}
	dL = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, c, bj)
	a = m.M
	u = dL
aN:
	if u != 0 {
		goto aO
	}
	i = 999
	j = d
	goto a
aM:
	dM = m.Env.PyObject_GetAttr(m, c, bj)
	a = m.M
	u = dM
	goto aN
aO:
	bl = Fn12023(m, A, u)
	a = m.M
	if !(0 <= bl) {
		S = u
		aJ = 999
		goto p
	}
	bm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bm {
		goto K
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bn
	if bn != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
K:
	if bl == 0 {
		goto aP
	}
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bo
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dO
	bp = 1000
	dP = m.G34
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	G = Fn11785(m, dQ, b+100, -2147483647)
	a = m.M
	if G == bo {
		i = bp
		j = d
		goto a
	}
	aC = 0
	Fn11826(m, G, aC, aC, aC)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bq {
		i = bp
		j = d
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = br
	bs = 1000
	if br != 0 {
		i = bs
		j = d
		goto a
	}
	c4 = bs
	c5 = G
	goto J
aP:
	dR = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[152])))
	if d == bt {
		goto L
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dS = m.G27
	if bu != dS {
		goto aQ
	}
	dT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dT&-6 != 8 {
		goto aR
	}
	dU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aD = base.B2i32(dU != 1)
M:
	if aD == 0 {
		goto L
	}
aR:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bw
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dY
	bx = 1002
	dZ = m.G34
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	H = Fn11785(m, d0, b+100, -2147483647)
	a = m.M
	if H == bw {
		i = bx
		j = d
		goto a
	}
	aE = 0
	Fn11826(m, H, aE, aE, aE)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < by {
		i = bx
		j = d
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bz
	bA = 1002
	if bz == 0 {
		c4 = bA
		c5 = H
		goto J
	}
	i = bA
	j = d
	goto a
L:
	d1 = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[153])))
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(d2)+72))
	if bC == 0 {
		goto aS
	}
	d3 = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, c, bB)
	a = m.M
	v = d3
aT:
	if v != 0 {
		goto aU
	}
	i = 1003
	j = d
	goto a
aQ:
	dV = m.G25
	if bu == dV {
		e4 = *(*float64)(unsafe.Add(a, uint32(d)+8))
		aD = base.F64_ne(e4, float64(1))
		goto M
	}
	dW = m.Env.PyObject_RichCompare(m, d, bt, int32(3))
	a = m.M
	bv = Fn12007(m, dW)
	a = m.M
	if 0 <= bv {
		aD = bv
		goto M
	}
	i = 1001
	j = d
	goto a
aS:
	d4 = m.Env.PyObject_GetAttr(m, c, bB)
	a = m.M
	v = d4
	goto aT
aU:
	ae = Fn12025(m, v, A)
	a = m.M
	if ae == 0 {
		S = v
		aJ = 1003
		goto p
	}
	bD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bD {
		goto N
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bE
	if bE != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
N:
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bF {
		l = ae
		goto r
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bG
	if bG != 0 {
		l = ae
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = ae
	goto r
aJ:
	d8 = m.Env.PyObject_GetAttr(m, c, bH)
	a = m.M
	w = d8
	goto aK
aL:
	n = Fn12025(m, w, l)
	a = m.M
	if n != 0 {
		goto aV
	}
	bJ = 0
	aj = bJ
	ak = bJ
	K = w
	al = 1005
O:
	cE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cE {
		goto P
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cF
	if cF != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
P:
	if aj == 0 {
		E = ak
		F = al
		goto i
	}
	cG = aj
	cH = ak
	cI = al
aW:
	D = cG
	L = cH
	N = 0
	O = cI
s:
	cV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cV {
		goto Q
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cW
	if cW != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Q:
	if N == 0 {
		E = L
		F = O
		goto i
	}
	P = L
	Q = N
	R = O
R:
	cX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cX {
		E = P
		F = R
		goto i
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cY
	if cY != 0 {
		E = P
		F = R
		goto i
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	E = P
	F = R
i:
	if E == 0 {
		ao = F
		goto t
	}
	am = E
	an = F
aX:
	cZ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cZ {
		ao = an
		goto t
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c0
	if c0 != 0 {
		ao = an
		goto t
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	ao = an
t:
	c1 = m.G1
	Fn11792(m, c1+13100, ao, c1+1278)
	a = m.M
	if n != 0 {
		aI = 0
		goto u
	}
	p = 0
	t = l
	goto d
u:
	c2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c2 {
		goto S
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c3
	if c3 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
S:
	p = aI
	t = l
	goto d
b:
	cU = m.G1
	Fn11792(m, cU+13100, z, cU+1278)
	a = m.M
	aI = 0
	goto u
c:
	cK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cK {
		goto T
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cL
	if cL != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
T:
	cM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cM {
		goto U
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cN
	if cN != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
U:
	y = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if y != 0 {
		goto aY
	}
	P = c
	Q = s
	R = 1011
	goto R
V:
	*(*int32)(unsafe.Add(a, uint32(e))) = cJ + 1
	s = e
	goto c
aV:
	bK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bK {
		goto W
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bL
	if bL != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
W:
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[154])))
	bM = Fn12062(m, n, ea)
	a = m.M
	if !(0 <= bM) {
		z = 1006
		goto b
	}
	if bM == 0 {
		goto aZ
	}
	eb = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[155])))
	ec = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(ec)+72))
	if bO == 0 {
		goto a0
	}
	ed = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, c, bN)
	a = m.M
	x = ed
a1:
	if x != 0 {
		goto a2
	}
	z = 1009
	goto b
aZ:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b7 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b7 + 1
a3:
	er = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[156])))
	es = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(es)+72))
	if b9 == 0 {
		goto a4
	}
	et = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, c, b8)
	a = m.M
	g = et
a5:
	if g != 0 {
		goto a6
	}
	am = c
	an = 1011
	goto aX
a0:
	ee = m.Env.PyObject_GetAttr(m, c, bN)
	a = m.M
	x = ee
	goto a1
a2:
	ef = m.G1
	eg = Fn12105(m, x)
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[160])))
	o = Fn11979(m, eg, eh)
	a = m.M
	if o == 0 {
		bP = 0
		D = x
		L = bP
		N = bP
		O = 1009
		goto s
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bQ {
		goto X
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bR
	if bR != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
X:
	ei = m.G1
	ej = Fn12105(m, l)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[160])))
	q = Fn11979(m, ej, ek)
	a = m.M
	if q == 0 {
		P = 0
		Q = o
		R = 1009
		goto R
	}
	bS = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = el
	em = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = o
	bT = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	en = *(*int32)(unsafe.Add(a, uint32(o)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bV = 25
	bW = 31
	bX = 2
	bY = 7
	I = Fn12022(m, b+96, 4, en+eo+55, bU<<(uint(bV)%32)>>(uint(bW)%32)+int32(uint32(bU)>>(uint(bX)%32))&bY|(bT<<(uint(bV)%32)>>(uint(bW)%32)+int32(uint32(bT)>>(uint(bX)%32))&bY))
	a = m.M
	if I == 0 {
		D = q
		L = 0
		N = o
		O = 1008
		goto s
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bZ {
		goto Y
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b0
	if b0 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Y:
	b1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b1 {
		goto Z
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b2
	if b2 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = I
	ep = m.G34
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	J = Fn11785(m, eq, b+92, -2147483647)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b3 {
		goto aa
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b4
	if b4 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aa:
	af = 1007
	if J == 0 {
		z = af
		goto b
	}
	aF = 0
	Fn11826(m, J, aF, aF, aF)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b5 {
		z = af
		goto b
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b6
	if b6 != 0 {
		z = af
		goto b
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	z = af
	goto b
a4:
	eu = m.Env.PyObject_GetAttr(m, c, b8)
	a = m.M
	g = eu
	goto a5
a6:
	ev = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ew = m.G27
	if ev != ew {
		goto a7
	}
	ca = *(*int32)(unsafe.Add(a, uint32(g)))
	if ca <= 1073741823 {
		goto a8
	}
	f = g
v:
	ey = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[157])))
	ez = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(ez)+72))
	if cf == 0 {
		goto a9
	}
	eA = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, c, ce)
	a = m.M
	h = eA
ba:
	cg = 1011
	if h == 0 {
		cG = f
		cH = c
		cI = cg
		goto aW
	}
	eC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eD = m.G27
	if eC != eD {
		goto bb
	}
	ch = *(*int32)(unsafe.Add(a, uint32(h)))
	if ch <= 1073741823 {
		goto bc
	}
	r = h
w:
	e = m.Env.PyNumber_Lshift(m, r, l)
	a = m.M
	if e == 0 {
		D = f
		L = c
		N = r
		O = cg
		goto s
	}
	cl = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cl {
		goto ab
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cm
	if cm != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ab:
	eF = m.G5
	if f == eF {
		goto bd
	}
	cn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eG = m.G27
	if cn != eG {
		goto x
	}
	co = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(co) {
		goto be
	}
	eH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cp = eH * (1 - co&3)
	if cp != 0 {
		goto bf
	}
	cq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cq {
		ai = f
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cq + 1
	if f != 0 {
		s = f
		goto c
	}
	C = e
e:
	aj = f
	ak = c
	K = C
	al = 1011
	goto O
ac:
	if 1073741823 < aG {
		f = ag
		goto v
	}
	cd = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cd
	if cd != 0 {
		f = ag
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	f = ag
	goto v
a7:
	cc = m.Env.PyNumber_Long(m, g)
	a = m.M
	if cc != 0 {
		goto bg
	}
	aj = 0
	ak = c
	K = g
	al = 1011
	goto O
a8:
	cb = ca + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cb
	ag = g
	aG = cb
	goto ac
bg:
	ex = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = cc
	aG = ex
	goto ac
a9:
	eB = m.Env.PyObject_GetAttr(m, c, ce)
	a = m.M
	h = eB
	goto ba
ad:
	if 1073741823 < aH {
		r = ah
		goto w
	}
	ck = aH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ck
	if ck != 0 {
		r = ah
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	r = ah
	goto w
bb:
	cj = m.Env.PyNumber_Long(m, h)
	a = m.M
	if cj == 0 {
		C = h
		goto e
	}
	eE = *(*int32)(unsafe.Add(a, uint32(h)))
	ah = cj
	aH = eE
	goto ad
bc:
	ci = ch + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ci
	ah = h
	aH = ci
	goto ad
y:
	if ai != 0 {
		s = ai
		goto c
	}
	C = e
	goto e
bd:
	eX = m.G5
	eY = m.Env.PyNumber_And(m, eX, e)
	a = m.M
	ai = eY
	goto y
x:
	cz = *(*int32)(unsafe.Add(a, uint32(cn)+48))
	if cz == 0 {
		goto j
	}
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+52))
	if cA == 0 {
		goto j
	}
	eL = m.G39
	cB = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, f, e)
	a = m.M
	if eL != cB {
		ai = cB
		goto y
	}
	eM = m.G39
	cC = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < cC {
		goto j
	}
	eN = m.G39
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = cD
	if cD != 0 {
		goto j
	}
	eO = m.G39
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 38
	eP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+12))
	eR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eS
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eQ
	eT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 96
	eU = m.G16
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_Format(m, eV, eT+106850, b+32)
	a = m.M
	C = e
	goto e
ae:
	eK = m.G27
	cw = *(*int32)(unsafe.Add(a, uint32(eK)+48))
	if cw == 0 {
		goto x
	}
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+52))
	if cx == 0 {
		goto x
	}
	cy = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, f, e)
	a = m.M
	if cy != 0 {
		s = cy
		goto c
	}
	C = e
	goto e
be:
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if eJ&1 == 0 {
		goto ae
	}
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	if cv < 1073741824 {
		cJ = cv
		goto V
	}
	s = e
	goto c
bf:
	cr = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(cr) {
		goto ae
	}
	eI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cs = eI * (1 - cr&3)
	if cs != 0 {
		goto bh
	}
	ct = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= ct {
		s = e
		goto c
	}
	cJ = ct
	goto V
bh:
	cu = m.Env.PyLong_FromSsize_t(m, cs&cp)
	a = m.M
	if cu != 0 {
		s = cu
		goto c
	}
	C = e
	goto e
aY:
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = s
	cO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cO {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cO + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	eZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	cP = m.Env.PyObject_VectorcallMethod(m, e0, b+96, int32(-2147483646), int32(0))
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cQ {
		goto af
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cR
	if cR != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	cS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cS {
		goto ag
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cT
	if cT != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ag:
	if cP != 0 {
		aI = cP
		goto u
	}
	z = 1010
	goto b
}
func Fn12450(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, dr, b, a0, aw, ax, a1, ay, a2, az, a3, ds, dt, a4, du, T int32
	var a5, U, dv, aA, dw, V, a6, aB, aC, a7, aD, a8, dx, W, a9, y int32
	var dy, ba, bb, dz, dA, dB, z, bc, p, A, X, dC, aE, q, dD, bd int32
	var aF, be, aG, bf, dE, u, g, h, bg, dF, dG, c, bh, bi, bj, dH int32
	var dI, bk, bl, Y, bm, dJ, bn, Z, bo, bp, B, dK, dL, dM, dN, bq int32
	var br, dO, dP, dQ, C, bs, D, bt, aH, aI, bu, bv, d, bw, bx, aJ int32
	var dR, aK, i, E, by, bz, bA, dS, bB, bC, dT, dU, dV, aL, dW, dX int32
	var F, G, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, l, n, bN, bO int32
	var bP, bQ, bR, bS, bT, H, bU, bV, bW, bX, bY, bZ, dY, aa, r, o int32
	var dZ, b0, d0, d1, d2, d3, d4, aM, b1, aN, b2, d5, b3, aO, b4, d6 int32
	var d7, aP, b5, j, b6, b7, d8, aQ, d9, I, b8, b9, ea, eb, ec, ca int32
	var e, cb, ed, ab, cc, ee, cd, ce, ef, eg, aR, v, eh, ei, aS, aT int32
	var cf, cg, ch, ci, J, cj, w, ck, ej, ek, K, cl, cm, cn, co, cp int32
	var cq, L, el, cr, cs, f, N, ac, ct, cu, cv, k, cw, em, cx, cy int32
	var cz, aU, cA, O, cB, aV, cC, P, Q, cD, cE, cF, cG, ad, cH, cI int32
	var cJ, cK, cL, cM, x, ae, af, en, eo, ag, cN, cO, cP, cQ, cR, cS int32
	var aW, R, cT, ah, cU, cV, cW, cX, cY, cZ, c0, aX, aY, c1, ai, c2 int32
	var c3, aj, c4, c5, ak, c6, c7, c8, aZ, al, am, an, c9, da, s, t int32
	var db, dc, ao, dd, de, ap, df, dg, aq, dh, di, dj, ar, ep, eq, er int32
	var as, dk, dl, at, dm, dn, au, do, dp, dq, S int32
	var es, et int64
	_, _, _, _, _, _, _ = dy, dB, dN, dQ, dV, eo, er
	av = 0
	dr = m.G0
	b = dr - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	a0 = m.G1
	es = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = es
	et = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = et
	if l3 == av {
		goto L
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aw < 0 {
		goto j
	}
	if aw == 0 {
		goto L
	}
	switch l2 {
	case 0:
		goto M
	case 1:
		goto N
	case 2:
		goto O
	case 3:
		goto ak
	default:
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 73118
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 29262
	dy = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto am
	}
	ba = y + 7868
an:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ba
	if l2 < 2 {
		goto ao
	}
	bb = 3
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bb
	dz = m.G16
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, y+106450, b)
	a = m.M
d:
	at = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if at == 0 {
		goto k
	}
	dm = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dm {
		goto k
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dn
	if dn != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
k:
	au = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if au == 0 {
		goto l
	}
	do = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < do {
		goto l
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dp
	if dp != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
l:
	dq = m.G1
	Fn12340(m, dq+73093, 364, dq+2383)
	a = m.M
	S = 0
e:
	m.G0 = b + 176
	return S
j:
	as = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if as == 0 {
		goto d
	}
	dk = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dk {
		goto d
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dl
	if dl != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	goto d
P:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar + 73118
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ar + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ar + 29262
	ep = m.G16
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_Format(m, eq, ar+106450, b+80)
	a = m.M
	goto j
b:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+116))
	p = *(*int32)(unsafe.Add(a, uint32(b)+112))
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = A
	X = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(X)+92))
	aE = dC
aq:
	q = *(*int32)(unsafe.Add(a, uint32(aE)))
	if q == 0 {
		goto ar
	}
	dD = m.G5
	if q != dD {
		goto as
	}
ar:
	bd = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if bd != 0 {
		aE = bd
		goto aq
	}
	aF = 0
	u = aF
	g = aF
	h = aF
at:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = p
	bg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bg {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bg + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bc
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = p
	c = m.Env.PyObject_VectorcallMethod(m, dG, b+128, int32(-2147483645), int32(0))
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bh {
		goto Q
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bi
	if bi != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Q:
	if c == 0 {
		goto f
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dH = m.G13
	if bj == dH {
		goto av
	}
	dI = m.G11
	if bj != dI {
		goto aw
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bk != 2 {
		B = bk
		goto R
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bm {
		bn = bl
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bm + 1
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bn = dJ
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bo {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bo + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = Z
	aH = Z
	aI = Y
S:
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bu {
		goto T
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bv
	if bv != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	l = aH
	n = aI
m:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bN
	if g == bN {
		goto n
	}
	bO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bO {
		goto n
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bP
	if bP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if u == 0 {
		goto o
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bQ {
		goto o
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bR
	if bR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	if h == 0 {
		goto p
	}
	bS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bS {
		goto p
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bT
	if bT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	H = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = H
	if H != 0 {
		goto az
	}
	aX = l
	aY = n
	c1 = 377
aA:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ai == 0 {
		goto q
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c2 {
		goto q
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c3
	if c3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
q:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aj == 0 {
		goto r
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c4 {
		goto r
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c5
	if c5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
r:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ak == 0 {
		goto s
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c6 {
		goto s
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = c7
	if c7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
s:
	c8 = m.G1
	Fn12340(m, c8+73093, c1, c8+2383)
	a = m.M
	aZ = 0
	if aY == aZ {
		s = aZ
		t = aX
		goto t
	}
	al = aZ
	am = aX
	an = aY
aB:
	c9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c9 {
		s = al
		t = am
		goto t
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = da
	if da != 0 {
		s = al
		t = am
		goto t
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	s = al
	t = am
t:
	if t == 0 {
		goto u
	}
	db = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < db {
		goto u
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dc
	if dc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ao == 0 {
		goto v
	}
	dd = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dd {
		goto v
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = de
	if de != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
v:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ap == 0 {
		goto w
	}
	df = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < df {
		goto w
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dg
	if dg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
w:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aq == 0 {
		S = s
		goto e
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dh {
		S = s
		goto e
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = di
	if di != 0 {
		S = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	S = s
	goto e
L:
	switch l2 + -2 {
	case 0:
		aB = av
		goto U
	case 1:
		goto aC
	default:
		goto al
	}
M:
	ds = m.G1
	dt = Fn12418(m, l3, l1+l2<<2, b+128, b+112, l2, aw, ds+73118)
	a = m.M
	if dt < 0 {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a4 != 0 {
		U = a4
		goto aD
	}
	du = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[167])))
	a5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a5 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = a5 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = T
	U = T
aD:
	if 1 < uint32(l2) {
		z = U
		goto b
	}
	dv = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if dv == 0 {
		dj = l2
		goto P
	}
	aA = l2 + 1
	if aA == 2 {
		z = U
		goto b
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b+112+aA<<2)))
	if dw == 0 {
		dj = aA
		goto P
	}
	z = U
	goto b
N:
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a3 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a3 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = az
	goto M
O:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a2 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a2 + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ay
	goto N
ak:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a1 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a1 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ax
	goto O
U:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a7 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a7 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a8 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a8 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aD
	if aB != 0 {
		z = aB
		goto b
	}
	dx = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[167])))
	a9 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a9 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = a9 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = W
	z = W
	goto b
aC:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < a6 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = a6 + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = V
	aB = V
	goto U
am:
	ba = y + 8549
	goto an
ao:
	bb = 2
	goto ap
as:
	be = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < be {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = be + 1
aM:
	aG = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bf {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bf + 1
aN:
	dE = m.Env.PyException_GetTraceback(m, q)
	a = m.M
	u = q
	g = aG
	h = dE
	goto at
c:
	bZ = *(*int32)(unsafe.Add(a, uint32(X)+88))
	dY = m.G15
	aa = 374
	if bZ == 0 {
		R = aa
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	o = *(*int32)(unsafe.Add(a, uint32(dY)))
	if r == o {
		goto x
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(dZ)+84))
	if b0&67108864 == 0 {
		goto aO
	}
	d0 = Fn12360(m, r, o)
	a = m.M
	aP = d0
V:
	if aP == 0 {
		R = aa
		goto g
	}
x:
	b5 = m.G1
	Fn12340(m, b5+73093, 374, b5+2383)
	a = m.M
	Fn12341(m, X, b+172, b+164, b+168)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+164))
	b6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b6 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = b6 + 1
aP:
	b7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[168])))
	aQ = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[169])))
	d9 = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, d8, aQ, d9)
	a = m.M
	if I == 0 {
		goto aQ
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b8 {
		e = I
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = b8 + 1
	e = I
W:
	cb = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ed = m.G15
	if cb != ed {
		goto aR
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)+36))
	cc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cc {
		v = ab
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cc + 1
	v = ab
X:
	eh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ei = m.G32
	if eh == ei {
		goto aS
	}
	J = e
	cj = b + 128 | 4
	w = 0
	ck = -2147483645
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bc
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ek
	K = Fn12352(m, J, cj, ck)
	a = m.M
	if w == 0 {
		goto y
	}
	cl = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cl {
		goto y
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cm
	if cm != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	cn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cn {
		goto Y
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = co
	if co != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Y:
	cp = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cp {
		goto Z
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cq
	if cq != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Z:
	L = 0
	if K == L {
		f = L
		goto a
	}
	el = m.G5
	Fn12427(m, K, el)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cr {
		f = L
		goto a
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cs
	if cs != 0 {
		f = L
		goto a
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	f = L
a:
	N = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ac
	if f == ac {
		goto z
	}
	ct = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ct {
		goto z
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cu
	if cu != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	cv = *(*int32)(unsafe.Add(a, uint32(N)+92))
	k = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(cv))) = cw
	if k == cw {
		goto aU
	}
	em = m.G5
	if k != em {
		goto aV
	}
aU:
	cx = 0
	if k == cx {
		goto A
	}
	cy = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cy {
		goto A
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cz
	if cz != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	cC = 0
	P = cC
	Q = cC
	cD = cx
aW:
	Fn12341(m, N, b+160, b+156, b+152)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cE {
		goto aa
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cF
	if cF != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aa:
	cG = *(*int32)(unsafe.Add(a, uint32(N)+92))
	ad = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cD
	if ad == 0 {
		goto B
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cH {
		goto B
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cI
	if cI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
B:
	if Q == 0 {
		goto C
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cJ {
		goto C
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cK
	if cK != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
C:
	if P == 0 {
		goto D
	}
	cL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cL {
		goto D
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cM
	if cM != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
D:
	x = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+160))
	af = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if af == 0 {
		goto ab
	}
	en = *(*int32)(unsafe.Add(a, uint32(af)+20))
	if en == x {
		goto ab
	}
	eo = m.Env.PyException_SetTraceback(m, af, x)
	a = m.M
ab:
	ag = *(*int32)(unsafe.Add(a, uint32(N)+88))
	*(*int32)(unsafe.Add(a, uint32(N)+88)) = af
	if ag == 0 {
		goto E
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cN {
		goto E
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cO
	if cO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
E:
	if ae == 0 {
		goto F
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cP {
		goto F
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cQ
	if cQ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
F:
	if x == 0 {
		goto G
	}
	cR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cR {
		goto G
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cS
	if cS != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
G:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aW
	R = 376
g:
	cT = *(*int32)(unsafe.Add(a, uint32(X)+92))
	ah = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = u
	if ah == 0 {
		goto H
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cU {
		goto H
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cV
	if cV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
H:
	if g == 0 {
		goto I
	}
	cW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cW {
		goto I
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cX
	if cX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	cY = 0
	if h == cY {
		goto J
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cZ {
		goto J
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c0
	if c0 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	aX = 0
	aY = cY
	c1 = R
	goto aA
ac:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bY
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	goto ac
h:
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		goto f
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bX
	if bX != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
aw:
	d = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if d == 0 {
		goto h
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		goto ad
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bx
	if bx != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ad:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aJ
	dR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(dR)+112))
	i = m.T0[aK].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if i == aJ {
		by = aJ
		goto aX
	}
	E = m.T0[aK].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if E != 0 {
		goto aY
	}
	by = 1
aX:
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bz {
		goto ae
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bA
	if bA != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ae:
	dS = Fn12430(m)
	a = m.M
	if dS != 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = by
	bB = m.G1
	if i != 0 {
		goto a0
	}
	bC = 29262
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bB + bC
	dT = m.G34
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_Format(m, dU, bB+55352, b+64)
	a = m.M
aZ:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aL
	if i != 0 {
		F = aL
		G = aL
		goto af
	}
	goto ac
a2:
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = C
	bs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bs {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bs + 1
a3:
	D = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = D
	bt = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bt {
		aH = D
		aI = C
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bt + 1
	aH = D
	aI = C
	goto S
R:
	if B < 3 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	dK = m.G1
	dL = m.G34
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_Format(m, dM, dK+106534, b+32)
	a = m.M
	goto h
av:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bp == 2 {
		goto a2
	}
	B = bp
	goto R
a4:
	if B < 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B
	bq = m.G1
	if B != 0 {
		goto a5
	}
	br = 29262
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bq + br
	dO = m.G34
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_Format(m, dP, bq+55352, b+48)
	a = m.M
	goto h
a5:
	br = 107070
	goto a6
a7:
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bL {
		l = E
		n = i
		goto m
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bM
	if bM != 0 {
		l = E
		n = i
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = E
	n = i
	goto m
af:
	bD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bD {
		goto ag
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bE
	if bE != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ag:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bF
	if F == bF {
		goto K
	}
	bG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bG {
		goto K
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bH
	if bH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
K:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bI
	if G == bI {
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bJ {
		goto c
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bK
	if bK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto c
aY:
	dW = m.T0[aK].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	dX = Fn12431(m, dW)
	a = m.M
	if -1 < dX {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	F = E
	G = d
	goto af
a0:
	bC = 107070
	goto a1
az:
	bU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bU {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bU + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = n
	bV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bV {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bV + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	al = H
	am = l
	an = n
	goto aB
aO:
	d1 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+84))
	if -1 < d2 {
		goto i
	}
	if -1 < b0 {
		goto i
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(r)+84))
	if d3&1073741824 == 0 {
		goto i
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if d4&64 == 0 {
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(r)+172))
	if aM == 0 {
		goto ba
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	if b1 < 1 {
		R = aa
		goto g
	}
	aN = aM + 16
	b2 = b1
bb:
	d5 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if d5 == o {
		goto x
	}
	b3 = b2 + -1
	if b3 == 0 {
		R = aa
		goto g
	}
	aN = aN + 4
	b2 = b3
	goto bb
i:
	d7 = m.Env.PyErr_GivenExceptionMatches(m, r, o)
	a = m.M
	aP = d7
	goto V
ba:
	aO = r
bc:
	if aO == 0 {
		goto bd
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aO)+128))
	if b4 != o {
		aO = b4
		goto bc
	}
	goto x
bd:
	d6 = m.G23
	aP = base.B2i32(o == d6)
	goto V
aQ:
	b9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b9 == 0 {
		goto ah
	}
	ea = m.G20
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_GivenExceptionMatches(m, b9, eb)
	a = m.M
	if ec != 0 {
		goto be
	}
	f = 0
	goto a
ah:
	ca = Fn12362(m, aQ)
	a = m.M
	if ca != 0 {
		e = ca
		goto W
	}
	f = 0
	goto a
be:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
aR:
	ee = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[171])))
	ce = *(*int32)(unsafe.Add(a, uint32(cb)+72))
	if ce == 0 {
		goto bf
	}
	ef = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, j, cd)
	a = m.M
	aR = ef
bg:
	if aR == 0 {
		f = e
		goto a
	}
	v = aR
	goto X
bf:
	eg = m.Env.PyObject_GetAttr(m, j, cd)
	a = m.M
	aR = eg
	goto bg
aS:
	aS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cf {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cf + 1
bh:
	cg = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cg {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = cg + 1
bi:
	ch = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ch {
		goto ai
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ci
	if ci != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ai:
	J = aS
	cj = b + 128
	w = aT
	ck = 4
	goto aT
aV:
	aU = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cA {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cA + 1
bj:
	O = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if O != 0 {
		goto bk
	}
	aV = 0
aj:
	P = aV
	Q = aU
	cD = k
	goto aW
bk:
	cB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cB {
		aV = O
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cB + 1
	aV = O
	goto aj
}
