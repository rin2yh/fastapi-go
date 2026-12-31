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
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab + 29282
	dF = m.G16
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_Format(m, dG, ab+107209, b+64)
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
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw + 29282
	eX = m.G16
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = m.Env.PyErr_Format(m, eY, aw+107209, b+96)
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
	cL = 29282
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cK + cL
	eD = m.G34
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_Format(m, eE, cK+56032, b+48)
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
	ep = m.Env.PyErr_Format(m, eo, em+107293, b+16)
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
	ci = 29282
be:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ch + ci
	eq = m.G34
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = m.Env.PyErr_Format(m, er, ch+56032, b+32)
	a = m.M
	u = f
	v = aS
	w = cg
	goto e
bd:
	ci = 107829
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
	cL = 107829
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
	eU = m.Env.PyErr_Format(m, eT, eR+72129, b)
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
func Fn3198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, co, b, aI, an, ao, aJ, ap, aK, aq, aL, cp, cq, aM, cr, aN int32
	var cs, aO, ar, aP, ct, aQ, cu, aR, as, cv, J, cw, cx, cy, K, aS int32
	var aT, L, aU, aV, N, aW, at, au, av, aX, cz, aY, cA, aZ, aw, cB int32
	var a0, cC, a1, d, f, g, a2, a3, a4, cD, ax, cE, F, a5, u, cF int32
	var a6, a7, a8, cG, cH, cI, O, a9, ba, P, bb, bc, bd, be, cJ, cK int32
	var cL, bf, k, cM, bg, cN, bh, cO, cP, c, bi, bj, bk, cQ, cR, cS int32
	var cT, bl, bm, bn, bo, cU, ay, bp, cV, cW, l, bq, cX, o, br, cY int32
	var cZ, e, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, c0, c1, bC, c2 int32
	var bD, c3, c4, c5, az, bE, c6, c7, Q, c8, bF, c9, bG, da, h, db int32
	var bH, R, dc, dd, de, bI, i, df, S, T, dg, dh, di, bJ, j, dj int32
	var U, dk, dl, dm, bK, n, dn, bL, bM, bN, do, dp, dq, V, aA, aB int32
	var aC, bO, W, bP, bQ, bR, bS, bT, bU, aD, bV, bW, X, bX, bY, bZ int32
	var b0, v, w, b1, b2, b3, b4, b5, b6, b7, b8, b9, x, y, z, A int32
	var B, Y, Z, aa, ab, ac, ca, cb, p, q, r, s, cc, cd, C, D int32
	var E, ad, ae, af, ce, G, ag, ah, dr, aE, aF, aG, aH, cf, ai, aj int32
	var cg, ch, t, ak, ci, cj, al, ck, cl, am, cm, cn, H int32
	var ds, dt int64
	_, _, _ = cy, cF, cI
	I = 0
	co = m.G0
	b = co - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aI = m.G1
	ds = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dt
	if l3 == I {
		goto s
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if an < 0 {
		goto k
	}
	if an == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 98965
	cF = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto U
	}
	a6 = u + 7868
V:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6
	if l2 < 1 {
		goto W
	}
	a7 = 3
X:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a7
	if l2 < 1 {
		goto Y
	}
	a8 = u + 29282
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a8
	cG = m.G16
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_Format(m, cH, u+107209, b)
	a = m.M
c:
	O = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if O == 0 {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a9 {
		goto l
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ba
	if ba != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P == 0 {
		goto m
	}
	bb = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bb {
		goto m
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bc
	if bc != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
m:
	bd = m.G1
	Fn3061(m, bd+98953, 380, bd+1860)
	a = m.M
	H = 0
d:
	m.G0 = b + 112
	return H
e:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ak == 0 {
		goto n
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ci {
		goto n
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cj
	if cj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
n:
	al = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if al == 0 {
		goto o
	}
	ck = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ck {
		goto o
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cl
	if cl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
o:
	am = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if am == 0 {
		H = t
		goto d
	}
	cm = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cm {
		H = t
		goto d
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cn
	if cn != 0 {
		H = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	H = t
	goto d
w:
	cg = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cg {
		t = aj
		goto e
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ch
	if ch != 0 {
		t = aj
		goto e
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	t = aj
	goto e
x:
	if 1073741823 < aF {
		goto y
	}
	cf = aF + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cf
	if cf != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
y:
	if aG == 0 {
		t = aH
		goto e
	}
	ai = aG
	aj = aH
	goto w
f:
	dr = *(*int32)(unsafe.Add(a, uint32(G)))
	aE = G
	aF = dr
	aG = ag
	aH = ah
	goto x
g:
	ce = m.G1
	Fn3061(m, ce+98953, af, ce+1860)
	a = m.M
	G = ad
	ag = ae
	ah = 0
	goto f
p:
	cM = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[14])))
	cN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if bh == 0 {
		goto aa
	}
	cO = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, k, bg)
	a = m.M
	c = cO
ab:
	if c == 0 {
		X = k
		goto z
	}
	bi = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bi {
		goto A
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bj
	if bj != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bk {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bk + 1
ac:
	cQ = m.G26
	if f == cQ {
		goto B
	}
	cR = m.G14
	if f == cR {
		goto B
	}
	cS = m.G5
	if f != cS {
		goto ad
	}
B:
	cT = m.G26
	bn = base.B2i32(f == cT)
ae:
	if bn == 0 {
		goto af
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		l = f
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bo + 1
	l = f
q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	bq = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cX
	o = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[17])))
	if o == 0 {
		aD = l
		goto C
	}
	br = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < br {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = br + 1
ag:
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[18])))
	e = m.Env.PyObject_VectorcallMethod(m, cZ, b+80, int32(-2147483646), o)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bs {
		goto D
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bt
	if bt != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	bu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bu {
		goto E
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bv
	if bv != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	bw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bw {
		goto F
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bx
	if bx != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		goto G
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bz
	if bz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	if e != 0 {
		goto ah
	}
	ad = g
	ae = d
	af = 387
	goto g
ai:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto H
	}
	cJ = m.G20
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_GivenExceptionMatches(m, be, cK)
	a = m.M
	if cL != 0 {
		goto aj
	}
	ad = g
	ae = d
	af = 387
	goto g
h:
	g = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a2 + 1
ak:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a3 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a3 + 1
al:
	a4 = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[12])))
	ax = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[13])))
	cE = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, cD, ax, cE)
	a = m.M
	if F == 0 {
		goto ai
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a5 {
		k = F
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a5 + 1
	k = F
	goto p
s:
	switch l2 + -1 {
	case 0:
		at = I
		au = 0
		goto I
	case 1:
		aV = I
		goto J
	case 2:
		goto am
	default:
		goto T
	}
k:
	K = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if K == 0 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aS {
		goto c
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aT
	if aT != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto c
t:
	cp = m.G1
	cq = Fn3150(m, l3, l1+l2<<2, b+80, b+64, l2, an, cp+98965)
	a = m.M
	if cq < 0 {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aM != 0 {
		ar = aM
		goto an
	}
	cr = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < aN {
		goto ao
	}
	cs = m.G5
	*(*int32)(unsafe.Add(a, uint32(cs))) = aN + 1
ao:
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	ar = aO
an:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aP != 0 {
		as = aP
		goto ap
	}
	ct = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < aQ {
		goto aq
	}
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(cu))) = aQ + 1
aq:
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	as = aR
ap:
	if l2 != 0 {
		d = as
		f = ar
		goto h
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cv != 0 {
		d = as
		f = ar
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 98965
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 107829
	cw = m.G16
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_Format(m, cx, J+107209, b+32)
	a = m.M
	goto k
u:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aL {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aL + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq
	goto t
v:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aK {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aK + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap
	goto u
S:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aJ {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aJ + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	goto v
I:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aX {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aX + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	if au != 0 {
		aw = au
		goto av
	}
	cz = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < aY {
		goto aw
	}
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(cA))) = aY + 1
aw:
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aZ
	aw = aZ
av:
	if at != 0 {
		d = at
		f = aw
		goto h
	}
	cB = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < a0 {
		goto ax
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = a0 + 1
ax:
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a1
	d = a1
	f = aw
	goto h
J:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aW {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aW + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	at = aV
	au = N
	goto I
am:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aU {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aU + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	aV = L
	goto J
U:
	a6 = u + 8549
	goto V
W:
	a7 = 1
	goto X
Y:
	a8 = u + 107829
	goto Z
H:
	bf = Fn3064(m, ax)
	a = m.M
	if bf != 0 {
		k = bf
		goto p
	}
	ad = g
	ae = d
	af = 387
	goto g
aj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
aa:
	cP = m.Env.PyObject_GetAttr(m, k, bg)
	a = m.M
	c = cP
	goto ab
a:
	ad = E
	ae = C
	af = D
	goto g
i:
	if s == 0 {
		C = p
		D = q
		E = r
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cc {
		C = p
		D = q
		E = r
		goto a
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cd
	if cd != 0 {
		C = p
		D = q
		E = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	C = p
	D = q
	E = r
	goto a
K:
	ca = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ca {
		p = Z
		q = aa
		r = ab
		s = ac
		goto i
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cb
	if cb != 0 {
		p = Z
		q = aa
		r = ab
		s = ac
		goto i
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	p = Z
	q = aa
	r = ab
	s = ac
	goto i
b:
	if x == 0 {
		p = y
		q = z
		r = A
		s = B
		goto i
	}
	Y = x
	Z = y
	aa = z
	ab = A
	ac = B
	goto K
L:
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	x = b5
	y = b6
	z = b7
	A = b8
	B = b9
	goto b
j:
	b1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if b1 <= 1073741823 {
		goto aA
	}
	x = v
	y = h
	z = 392
	A = e
	B = w
	goto b
M:
	v = 0
	w = S
	goto j
z:
	bX = *(*int32)(unsafe.Add(a, uint32(X)))
	if bX <= 1073741823 {
		goto aB
	}
	x = c
	y = d
	z = 387
	A = g
	B = 0
	goto b
C:
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bV {
		goto N
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bW
	if bW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	if aD != 0 {
		X = aD
		goto z
	}
	Y = c
	Z = d
	aa = 387
	ab = g
	ac = 0
	goto K
ad:
	bl = 0
	bm = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if bm < bl {
		aD = bl
		goto C
	}
	bn = bm
	goto ae
af:
	cU = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[15])))
	bp = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bp {
		l = ay
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bp + 1
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[15])))
	l = cW
	goto q
ah:
	bA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bA {
		goto O
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bB
	if bB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	c0 = m.G5
	if f != c0 {
		goto P
	}
	c1 = m.G5
	if d != c1 {
		goto P
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e)))
	c2 = m.G5
	if bC <= 1073741823 {
		goto aC
	}
	ai = c2
	aj = e
	goto w
P:
	c4 = m.G5
	if d != c4 {
		h = d
		goto r
	}
	c5 = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[16])))
	bE = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bE {
		Q = az
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bE + 1
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[16])))
	Q = c7
aD:
	c8 = m.G5
	bF = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < bF {
		h = Q
		goto r
	}
	c9 = m.G5
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = bG
	if bG != 0 {
		h = Q
		goto r
	}
	da = m.G5
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
	h = Q
r:
	db = m.G1
	bH = 392
	R = m.Env.PyObject_Str(m, f)
	a = m.M
	if R == 0 {
		C = h
		D = bH
		E = e
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[19])))
	dd = *(*int32)(unsafe.Add(a, uint32(R)+4))
	de = m.G33
	if dd == de {
		i = R
		goto aE
	}
	bI = Fn3161(m, R, dc)
	a = m.M
	if bI == 0 {
		C = h
		D = bH
		E = e
		goto a
	}
	i = bI
aE:
	df = m.G1
	S = 0
	T = m.Env.PyObject_Str(m, h)
	a = m.M
	if T == S {
		goto M
	}
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[19])))
	dh = *(*int32)(unsafe.Add(a, uint32(T)+4))
	di = m.G33
	if dh == di {
		j = T
		goto aF
	}
	bJ = Fn3161(m, T, dg)
	a = m.M
	if bJ == 0 {
		goto M
	}
	j = bJ
aF:
	dj = m.G1
	U = m.Env.PyObject_Str(m, e)
	a = m.M
	if U == 0 {
		v = j
		w = S
		goto j
	}
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[19])))
	dl = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dm = m.G33
	if dl == dm {
		n = U
		goto aG
	}
	bK = Fn3161(m, U, dk)
	a = m.M
	if bK == 0 {
		v = j
		w = S
		goto j
	}
	n = bK
aG:
	dn = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	bM = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	bN = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = n
	do = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(j)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(n)+8))
	V = 2
	aA = 25
	aB = 31
	aC = 7
	bO = *(*int32)(unsafe.Add(a, uint32(n)+16))
	W = Fn3162(m, b+80, 5, do+dp+dq+V, bN<<(uint(aA)%32)>>(uint(aB)%32)+int32(uint32(bN)>>(uint(V)%32))&aC|(bM<<(uint(aA)%32)>>(uint(aB)%32)+int32(uint32(bM)>>(uint(V)%32))&aC)|(bO<<(uint(aA)%32)>>(uint(aB)%32)+int32(uint32(bO)>>(uint(V)%32))&aC))
	a = m.M
	if W != 0 {
		goto aH
	}
	v = j
	w = n
	goto j
aC:
	bD = bC + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bD
	c3 = m.G5
	aE = e
	aF = bD
	aG = c3
	aH = e
	goto x
aH:
	bP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bP {
		goto Q
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bQ
	if bQ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Q:
	bR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bR {
		goto R
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bS
	if bS != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
R:
	bT = *(*int32)(unsafe.Add(a, uint32(n)))
	if !(bT <= 1073741823) {
		G = e
		ag = h
		ah = W
		goto f
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bU
	if bU != 0 {
		G = e
		ag = h
		ah = W
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	G = e
	ag = h
	ah = W
	goto f
aB:
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bY
	bZ = 0
	b0 = 387
	if bY != 0 {
		x = c
		y = d
		z = b0
		A = g
		B = bZ
		goto b
	}
	b4 = X
	b5 = c
	b6 = d
	b7 = b0
	b8 = g
	b9 = bZ
	goto L
aA:
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b2
	b3 = 392
	if b2 != 0 {
		x = v
		y = h
		z = b3
		A = e
		B = w
		goto b
	}
	b4 = i
	b5 = v
	b6 = h
	b7 = b3
	b8 = e
	b9 = w
	goto L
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
	fe = *(*int64)(unsafe.Add(a, uint32(dK)+uint32(_consts[21])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 49297
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq + 107829
	dS = m.G16
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, aq+107209, b)
	a = m.M
c:
	dH = m.G1
	Fn3396(m, dH+49274, 156, dH+2957)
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
	Fn3396(m, dA+49274, d, dA+2957)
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
	dQ = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[22])))
	aH = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[23])))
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
	dM = Fn3498(m, l3, l1+l2<<2, b+56, b+52, l2, aF, dL+49297)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao + 49297
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao + 107829
	dN = m.G16
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_Format(m, dO, ao+107209, b+32)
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
	d0 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[22])))
	aK = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[24])))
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
	ec = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[22])))
	aQ = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[25])))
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
	eG = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[22])))
	a3 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[26])))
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
	d6 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[22])))
	aN = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[27])))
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
	ev = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[22])))
	a0 = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[28])))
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
	eR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[22])))
	a7 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[25])))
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
	aw = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[29])))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[30])))
	if c5 < 1 {
		goto am
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	if eY != 16 {
		goto am
	}
	c6 = m.G1
	c7 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[30]))) = c7
	ad = *(*int32)(unsafe.Add(a, uint32(c6+938180+c7<<2)+832))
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
	e2 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[31])))
	e3 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[32])))
	e4 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[33])))
	e5 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[34])))
	e6 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[35])))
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
	m.Env.PyErr_SetString(m, fb, e9+58629)
	a = m.M
	goto I
y:
	ax = 166
	di = m.G1
	Fn3396(m, di+35610, ax, di+2957)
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
	fe = *(*int64)(unsafe.Add(a, uint32(dK)+uint32(_consts[21])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 49349
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq + 107829
	dS = m.G16
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, aq+107209, b)
	a = m.M
c:
	dH = m.G1
	Fn3396(m, dH+49326, 171, dH+2957)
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
	Fn3396(m, dA+49326, d, dA+2957)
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
	dQ = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[22])))
	aH = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[23])))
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
	dM = Fn3498(m, l3, l1+l2<<2, b+56, b+52, l2, aF, dL+49349)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao + 49349
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao + 107829
	dN = m.G16
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_Format(m, dO, ao+107209, b+32)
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
	d0 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[22])))
	aK = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[24])))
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
	ec = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[22])))
	aQ = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[25])))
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
	eG = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[22])))
	a3 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[26])))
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
	d6 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[22])))
	aN = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[27])))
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
	ev = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[22])))
	a0 = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[36])))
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
	eR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[22])))
	a7 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[25])))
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
	aw = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[37])))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[38])))
	if c5 < 1 {
		goto am
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	if eY != 16 {
		goto am
	}
	c6 = m.G1
	c7 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[38]))) = c7
	ad = *(*int32)(unsafe.Add(a, uint32(c6+938180+c7<<2)+868))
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
	e2 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[31])))
	e3 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[39])))
	e4 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[33])))
	e5 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[40])))
	e6 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[35])))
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
	m.Env.PyErr_SetString(m, fb, e9+58629)
	a = m.M
	goto I
y:
	ax = 181
	di = m.G1
	Fn3396(m, di+35670, ax, di+2957)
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
func Fn5936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, ca, b, cb, c, w, x, at, cc, cd, ce, cf, au, cg, ch, ci int32
	var y, av, cj, z, aw, ck, A, ax, cl, B, ay, cm, C, az, cn, D int32
	var aA, co, E, aB, cp, cq, aC, cr, cs, ct, cu, aD, cv, cw, cx, cy int32
	var aE, cz, cA, cB, cC, aF, cD, cE, cF, cG, aG, cH, cI, cJ, cK, aH int32
	var cL, cM, cN, cO, aI, cP, cQ, cR, cS, aJ, cT, cU, cV, F, aK, cW int32
	var G, aL, cX, H, aM, cY, I, aN, cZ, J, aO, c0, K, aP, c1, L int32
	var aQ, c2, N, aR, c3, O, aS, c4, P, aT, c5, Q, aU, c6, c7, aV int32
	var c8, c9, da, R, aW, db, dc, aX, dd, de, aY, o, aZ, p, a0, df int32
	var a1, a2, a3, S, T, a4, dg, U, a5, dh, V, a6, di, W, a7, dj int32
	var X, a8, dk, Y, a9, dl, Z, ba, dm, dn, bb, do, dp, dq, dr, bc int32
	var ds, dt, du, dv, bd, dw, dx, dy, dz, be, dA, dB, dC, dD, bf, dE int32
	var dF, dG, dH, bg, dI, dJ, dK, dL, bh, dM, dN, dO, dP, bi, dQ, dR int32
	var dS, aa, bj, dT, ab, bk, dU, ac, bl, dV, ad, bm, dW, ae, bn, dX int32
	var af, bo, dY, ag, bp, dZ, ah, bq, d0, ai, br, d1, aj, bs, d2, ak int32
	var bt, d3, d4, bu, d5, d6, d7, al, bv, d8, d9, bw, ea, eb, bx, q int32
	var by, i, ec, bz, bA, ed, ee, ef, am, r, bB, bC, bD, bE, j, an int32
	var bF, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu int32
	var ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK int32
	var ao, eL, k, bG, bH, eM, eN, eO, bI, e, eP, bJ, eQ, bK, eR, eS int32
	var g, s, bL, eT, eU, l, n, bM, bN, ap, aq, bO, bP, f, d, t int32
	var u, eV, h, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, b5, ar, v, b6, b7, b8, b9 int32
	_ = ef
	as = 0
	ca = m.G0
	b = ca - 288
	m.G0 = b
	base.MemoryFill(m, b+32, as, int32(124))
	cb = m.G1
	base.MemoryCopy(m, b+160, cb+798064, int32(128))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == as {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto k
	}
	if w == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 57537
	ec = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ec
	if -1 < l2 {
		goto v
	}
	bz = i + 8549
w:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bz
	if -1 < l2 {
		goto x
	}
	bA = i + 29282
y:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bA
	ed = m.G16
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_Format(m, ee, i+107209, b)
	a = m.M
k:
	am = 0
z:
	r = *(*int32)(unsafe.Add(a, uint32(b+32+am)))
	if r == 0 {
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bB {
		goto c
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bC
	if bC != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
c:
	bD = am + 4
	if bD != 124 {
		am = bD
		goto z
	}
	bE = m.G1
	Fn5882(m, bE+57513, 14, bE+1538)
	a = m.M
	b9 = 0
A:
	m.G0 = b + 288
	return b9
d:
	bF = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(b)+148))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+144))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+132))
	el = *(*int32)(unsafe.Add(a, uint32(b)+128))
	em = *(*int32)(unsafe.Add(a, uint32(b)+124))
	en = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+112))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	er = *(*int32)(unsafe.Add(a, uint32(b)+104))
	es = *(*int32)(unsafe.Add(a, uint32(b)+100))
	et = *(*int32)(unsafe.Add(a, uint32(b)+96))
	eu = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ev = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+72))
	eA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	eB = *(*int32)(unsafe.Add(a, uint32(b)+64))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	eF = *(*int32)(unsafe.Add(a, uint32(b)+48))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+36))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	eK = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[41])))
	ao = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[42])))
	eL = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, eK, ao, eL)
	a = m.M
	if k == 0 {
		goto B
	}
	bG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bG {
		e = k
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bG + 1
	e = k
m:
	eP = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[43])))
	eQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(eQ)+72))
	if bK == 0 {
		goto C
	}
	eR = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, e, bJ)
	a = m.M
	g = eR
D:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto E
	}
	if 1073741823 < s {
		goto n
	}
	bL = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bL
	if bL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	eT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eU = m.G32
	if eT == eU {
		goto F
	}
	f = g
	d = 0
	t = b + 160 | 4
	u = -2147483648
e:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = el
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ev
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ew
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eD
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eF
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eJ
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d
	eV = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[44])))
	if h == 0 {
		goto G
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bQ {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bQ + 1
H:
	bR = m.Env.PyObject_Vectorcall(m, f, t, u, h)
	a = m.M
	if d == 0 {
		goto f
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bS {
		goto f
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bT
	if bT != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	bU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bU {
		goto o
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bV
	if bV != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bW {
		goto p
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bX
	if bX != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if bR == 0 {
		goto a
	}
	b5 = bR
I:
	ar = 0
J:
	v = *(*int32)(unsafe.Add(a, uint32(b+32+ar)))
	if v == 0 {
		goto g
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b6 {
		goto g
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b7
	if b7 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	b8 = ar + 4
	if b8 != 124 {
		ar = b8
		goto J
	}
	b9 = b5
	goto A
b:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = j
	an = j
	goto d
j:
	switch l2 {
	case 0:
		goto K
	case 1:
		goto L
	default:
		goto u
	}
l:
	cc = m.G1
	cd = Fn5937(m, l3, l1+l2<<2, b+160, b+32, l2, w, cc+57537)
	a = m.M
	if cd < 0 {
		goto k
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ce != 0 {
		goto M
	}
	cf = m.G62
	au = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < au {
		goto N
	}
	cg = m.G62
	*(*int32)(unsafe.Add(a, uint32(cg))) = au + 1
N:
	ch = m.G62
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ch
M:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ci != 0 {
		goto O
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < av {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = av + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
O:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cj != 0 {
		goto Q
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aw {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aw + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
Q:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ck != 0 {
		goto S
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ax {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ax + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
S:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cl != 0 {
		goto U
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ay {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ay + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B
U:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cm != 0 {
		goto W
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+24))
	az = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < az {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = az + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
W:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cn != 0 {
		goto Y
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aA = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aA {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aA + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
Y:
	co = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if co != 0 {
		goto aa
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aB {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aB + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
aa:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cp != 0 {
		goto ac
	}
	cq = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < aC {
		goto ad
	}
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(cr))) = aC + 1
ad:
	cs = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cs
ac:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ct != 0 {
		goto ae
	}
	cu = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < aD {
		goto af
	}
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(cv))) = aD + 1
af:
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cw
ae:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cx != 0 {
		goto ag
	}
	cy = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < aE {
		goto ah
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = aE + 1
ah:
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cA
ag:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cB != 0 {
		goto ai
	}
	cC = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < aF {
		goto aj
	}
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(cD))) = aF + 1
aj:
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cE
ai:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cF != 0 {
		goto ak
	}
	cG = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < aG {
		goto al
	}
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(cH))) = aG + 1
al:
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cI
ak:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cJ != 0 {
		goto am
	}
	cK = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < aH {
		goto an
	}
	cL = m.G5
	*(*int32)(unsafe.Add(a, uint32(cL))) = aH + 1
an:
	cM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cM
am:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cN != 0 {
		goto ao
	}
	cO = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < aI {
		goto ap
	}
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(cP))) = aI + 1
ap:
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cQ
ao:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cR != 0 {
		goto aq
	}
	cS = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < aJ {
		goto ar
	}
	cT = m.G5
	*(*int32)(unsafe.Add(a, uint32(cT))) = aJ + 1
ar:
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cU
aq:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cV != 0 {
		goto as
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aK {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aK + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
as:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cW != 0 {
		goto au
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aL {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aL + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
au:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cX != 0 {
		goto aw
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aM = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aM {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aM + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
aw:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cY != 0 {
		goto ay
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aN = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aN {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aN + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
ay:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cZ != 0 {
		goto aA
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aO {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aO + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
aA:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if c0 != 0 {
		goto aC
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aP {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aP + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
aC:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if c1 != 0 {
		goto aE
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aQ {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aQ + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = L
aE:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if c2 != 0 {
		goto aG
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aR = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aR {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aR + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = N
aG:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if c3 != 0 {
		goto aI
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aS {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aS + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = O
aI:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if c4 != 0 {
		goto aK
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aT {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aT + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = P
aK:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if c5 != 0 {
		goto aM
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aU {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aU + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Q
aM:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if c6 != 0 {
		goto aO
	}
	c7 = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < aV {
		goto aP
	}
	c8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c8))) = aV + 1
aP:
	c9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c9
aO:
	da = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if da != 0 {
		goto aQ
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+80))
	aW = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aW {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aW + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = R
aQ:
	db = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if db != 0 {
		goto aS
	}
	dc = m.G26
	aX = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < aX {
		goto aT
	}
	dd = m.G26
	*(*int32)(unsafe.Add(a, uint32(dd))) = aX + 1
aT:
	de = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = de
aS:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aY != 0 {
		an = aY
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+84))
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aZ {
		j = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aZ + 1
	j = o
	goto b
t:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < at {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = at + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
	goto l
q:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if dg != 0 {
		goto aV
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a5 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = a5 + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = U
aV:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if dh != 0 {
		goto aX
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < a6 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = a6 + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V
aX:
	di = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if di != 0 {
		goto aZ
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a7 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = a7 + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = W
aZ:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if dj != 0 {
		goto a1
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a8 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a8 + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X
a1:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if dk != 0 {
		goto a3
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a9 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a9 + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
a3:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dl != 0 {
		goto a5
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ba = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ba {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ba + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
a5:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dm != 0 {
		goto a7
	}
	dn = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < bb {
		goto a8
	}
	do = m.G5
	*(*int32)(unsafe.Add(a, uint32(do))) = bb + 1
a8:
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dp
a7:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dq != 0 {
		goto a9
	}
	dr = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < bc {
		goto ba
	}
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(ds))) = bc + 1
ba:
	dt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dt
a9:
	du = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if du != 0 {
		goto bb
	}
	dv = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < bd {
		goto bc
	}
	dw = m.G5
	*(*int32)(unsafe.Add(a, uint32(dw))) = bd + 1
bc:
	dx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dx
bb:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if dy != 0 {
		goto bd
	}
	dz = m.G5
	be = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < be {
		goto be
	}
	dA = m.G5
	*(*int32)(unsafe.Add(a, uint32(dA))) = be + 1
be:
	dB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dB
bd:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dC != 0 {
		goto bf
	}
	dD = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < bf {
		goto bg
	}
	dE = m.G5
	*(*int32)(unsafe.Add(a, uint32(dE))) = bf + 1
bg:
	dF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dF
bf:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if dG != 0 {
		goto bh
	}
	dH = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < bg {
		goto bi
	}
	dI = m.G5
	*(*int32)(unsafe.Add(a, uint32(dI))) = bg + 1
bi:
	dJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dJ
bh:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dK != 0 {
		goto bj
	}
	dL = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < bh {
		goto bk
	}
	dM = m.G5
	*(*int32)(unsafe.Add(a, uint32(dM))) = bh + 1
bk:
	dN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dN
bj:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if dO != 0 {
		goto bl
	}
	dP = m.G5
	bi = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < bi {
		goto bm
	}
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bi + 1
bm:
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dR
bl:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dS != 0 {
		goto bn
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bj = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bj {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bj + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa
bn:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if dT != 0 {
		goto bp
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bk = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bk {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bk + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ab
bp:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dU != 0 {
		goto br
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bl = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bl {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bl + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ac
br:
	dV = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if dV != 0 {
		goto bt
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bm = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bm {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bm + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
bt:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dW != 0 {
		goto bv
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bn = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bn {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bn + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ae
bv:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dX != 0 {
		goto bx
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bo = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bo {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bo + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = af
bx:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if dY != 0 {
		goto bz
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bp = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bp {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bp + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ag
bz:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dZ != 0 {
		goto bB
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bq = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bq {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bq + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ah
bB:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if d0 != 0 {
		goto bD
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+68))
	br = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < br {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = br + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ai
bD:
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if d1 != 0 {
		goto bF
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bs = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bs {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bs + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aj
bF:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if d2 != 0 {
		goto bH
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bt = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bt {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bt + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ak
bH:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if d3 != 0 {
		goto bJ
	}
	d4 = m.G5
	bu = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < bu {
		goto bK
	}
	d5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d5))) = bu + 1
bK:
	d6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d6
bJ:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if d7 != 0 {
		goto bL
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bv = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bv {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bv + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = al
bL:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if d8 != 0 {
		goto bN
	}
	d9 = m.G26
	bw = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < bw {
		goto bO
	}
	ea = m.G26
	*(*int32)(unsafe.Add(a, uint32(ea))) = bw + 1
bO:
	eb = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eb
bN:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bx != 0 {
		an = bx
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+84))
	by = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < by {
		j = q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = by + 1
	j = q
	goto b
r:
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a4 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = a4 + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T
	goto q
h:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S
	goto r
K:
	a1 = m.G62
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < a2 {
		S = a1
		goto h
	}
	a3 = m.G62
	*(*int32)(unsafe.Add(a, uint32(a3))) = a2 + 1
	S = a3
	goto h
L:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741824 <= a0 {
		S = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = a0 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	df = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if df == 0 {
		goto r
	}
	goto q
v:
	bz = i + 7868
	goto w
x:
	bA = i + 107829
	goto y
a:
	b4 = m.G1
	Fn5882(m, b4+57513, 340, b4+1538)
	a = m.M
	b5 = 0
	goto I
B:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto bQ
	}
	eM = m.G20
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_GivenExceptionMatches(m, bH, eN)
	a = m.M
	if eO == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bQ:
	bI = Fn5889(m, ao)
	a = m.M
	if bI == 0 {
		goto a
	}
	e = bI
	goto m
C:
	eS = m.Env.PyObject_GetAttr(m, e, bJ)
	a = m.M
	g = eS
	goto D
s:
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
	goto a
E:
	if 1073741823 < s {
		goto a
	}
	b2 = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b2
	if b2 != 0 {
		goto a
	}
	b3 = e
	goto s
F:
	l = *(*int32)(unsafe.Add(a, uint32(g)+8))
	n = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bM {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bM + 1
bR:
	bN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bN {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bN + 1
bS:
	ap = 1
	aq = b + 160
	bO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bO {
		f = l
		d = n
		t = aq
		u = ap
		goto e
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bP
	if bP != 0 {
		f = l
		d = n
		t = aq
		u = ap
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	f = l
	d = n
	t = aq
	u = ap
	goto e
G:
	if d == 0 {
		goto i
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bY {
		goto i
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	if bZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	b0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b0 {
		goto a
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b1
	if b1 == 0 {
		b3 = f
		goto s
	}
	goto a
	goto a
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
	base.MemoryCopy(m, b+160, cd+798064, int32(128))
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
	bC = i + 29282
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bC
	ec = m.G16
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_Format(m, ed, i+107209, b)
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
	eJ = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[41])))
	ar = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[42])))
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
	bL = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[45])))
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
	h = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[44])))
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
	bC = i + 107829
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
	base.MemoryCopy(m, b+160, cd+798064, int32(128))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 72434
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
	bC = i + 29282
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bC
	ec = m.G16
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_Format(m, ed, i+107209, b)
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
	Fn5882(m, bG+72410, 1066, bG+1538)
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
	eJ = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[41])))
	ar = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[42])))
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
	bL = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[46])))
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
	h = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[44])))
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
	cf = Fn5937(m, l3, l1+l2<<2, b+160, b+32, l2, v, ce+72434)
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
	bC = i + 107829
	goto x
a:
	b6 = m.G1
	Fn5882(m, b6+72410, 1351, b6+1538)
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
func Fn8458(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, ek, b, c, el, em, aS, bw, en, eo, ep, bx, eq, aT, B, er int32
	var by, aU, bz, aV, bA, es, i, j, k, bB, et, aW, eu, X, bC, bD int32
	var ev, ew, ex, aX, C, bE, ey, bF, ez, eA, eB, am, bG, eC, eD, eE int32
	var bH, eF, eG, w, eH, eI, Y, Z, bI, bJ, aY, aZ, bK, bL, x, an int32
	var ao, D, eJ, bM, K, bN, bO, bP, bQ, eK, eL, eM, L, aa, bR, bS int32
	var a0, a1, bT, bU, y, ap, aq, E, eN, eO, bV, N, bW, bX, bY, bZ int32
	var b0, b1, b2, b3, b4, b5, eP, ar, b6, b7, a2, a3, a4, b8, b9, a5 int32
	var a6, O, P, ca, as, cb, cc, cd, ce, cf, cg, ch, at, ci, cj, l int32
	var n, o, au, ck, cl, f, g, h, av, cm, cn, z, a7, co, Q, cp int32
	var R, cq, q, d, cr, eQ, a8, eR, ab, cs, ct, eS, eT, eU, cu, r int32
	var eV, cv, eW, cw, eX, eY, e, cx, cy, eZ, e0, e1, e2, cz, e3, cA int32
	var a9, cB, ba, bb, cC, cD, bc, cE, e4, ac, cF, bd, be, cG, e5, cH int32
	var bf, S, e6, e7, e8, aw, bg, cI, bh, cJ, e9, cK, bi, cL, fa, cM int32
	var ad, bj, fb, ax, cN, cO, fc, fd, ay, cP, cQ, cR, cS, cT, cU, az int32
	var cV, ae, cW, cX, fe, bk, ff, af, cY, cZ, fg, fh, fi, c0, s, fj int32
	var c1, fk, c2, fl, fm, p, c3, c4, c5, fn, fo, fp, fq, bl, ag, c6 int32
	var bm, c7, c8, c9, da, db, dc, fr, fs, ft, fu, dd, de, df, dg, fv int32
	var dh, di, dj, dk, aA, aB, ah, ai, dl, dm, dn, do, bn, dp, dq, bo int32
	var dr, ds, dt, du, aC, dv, dw, dx, dy, dz, dA, bp, bq, br, F, aD int32
	var aE, aF, T, aG, dB, dC, dD, t, dE, fw, dF, dG, dH, bs, dI, aj int32
	var dJ, bt, dK, ak, al, dL, bu, dM, dN, dO, dP, aH, dQ, dR, dS, dT int32
	var dU, dV, U, aI, aJ, fx, fy, aK, dW, dX, dY, dZ, d0, d1, aL, A int32
	var aM, G, H, I, J, d2, aN, d3, d4, d5, d6, d7, d8, V, u, W int32
	var aO, d9, ea, eb, ec, aP, ed, ee, aQ, ef, eg, fz, eh, aR, fA, ei int32
	var ej int32
	var bv int64
	_, _, _, _ = eB, eE, fd, fy
	v = 0
	ek = m.G0
	b = ek - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v
	el = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch el {
	case 0:
		goto ao
	case 1:
		goto ap
	case 2:
		goto aq
	default:
		ei = b
		ej = v
	}
ar:
	m.G0 = ei + 64
	return ej
j:
	fA = *(*int32)(unsafe.Add(a, uint32(aR)+60))
	ei = aR
	ej = fA
	goto ar
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8177(m, l0)
	a = m.M
	aR = b
	goto j
d:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aO == 0 {
		goto k
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < d9 {
		goto k
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ea
	if ea != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
k:
	if u == 0 {
		goto l
	}
	eb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eb {
		goto l
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ec
	if ec != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aP == 0 {
		goto m
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ed {
		goto m
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ee
	if ee != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
m:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aQ == 0 {
		goto n
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ef {
		goto n
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eg
	if eg != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
n:
	fz = *(*int32)(unsafe.Add(a, uint32(V)+88))
	if fz == 0 {
		goto a
	}
	eh = m.G1
	Fn8396(m)
	a = m.M
	Fn8166(m, eh+43392, W, eh+1010)
	a = m.M
	goto a
h:
	d2 = *(*int32)(unsafe.Add(a, uint32(A)+92))
	aN = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = aM
	if aN == 0 {
		goto o
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d3 {
		goto o
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = d4
	if d4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
o:
	if I == 0 {
		goto p
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d5 {
		goto p
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d6
	if d6 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
p:
	if J == 0 {
		V = A
		u = G
		W = H
		goto d
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < d7 {
		V = A
		u = G
		W = H
		goto d
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = d8
	if d8 != 0 {
		V = A
		u = G
		W = H
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	V = A
	u = G
	W = H
	goto d
R:
	A = l1
	aM = f
	G = 0
	H = 390
	I = g
	J = h
	goto h
i:
	T = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aG
	if F == aG {
		goto q
	}
	dB = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dB {
		goto q
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dC
	if dC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
q:
	dD = *(*int32)(unsafe.Add(a, uint32(T)+92))
	t = *(*int32)(unsafe.Add(a, uint32(dD)))
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(dD))) = dE
	if t == dE {
		goto as
	}
	fw = m.G5
	if t != fw {
		goto at
	}
as:
	dF = 0
	if t == dF {
		goto r
	}
	dG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dG {
		goto r
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dH
	if dH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	dK = 0
	ak = dK
	al = dK
	dL = dF
au:
	Fn8381(m, T, b+44, b+40, b+36)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dM {
		goto S
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = dN
	if dN != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
S:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(T)+92))
	aH = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dL
	if aH == dO {
		goto s
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dQ {
		goto s
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dR
	if dR != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
s:
	if al == 0 {
		goto t
	}
	dS = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dS {
		goto t
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dT
	if dT != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
t:
	if ak == 0 {
		goto u
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dU {
		goto u
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dV
	if dV != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
u:
	U = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aJ == 0 {
		goto T
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aJ)+20))
	if fx == U {
		goto T
	}
	fy = m.Env.PyException_SetTraceback(m, aJ, U)
	a = m.M
T:
	aK = *(*int32)(unsafe.Add(a, uint32(T)+88))
	*(*int32)(unsafe.Add(a, uint32(T)+88)) = aJ
	if aK == 0 {
		goto v
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dW {
		goto v
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dX
	if dX != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
v:
	if aI == 0 {
		goto w
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dY {
		goto w
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dZ
	if dZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
w:
	if U == 0 {
		goto x
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < d0 {
		goto x
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = d1
	if d1 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
x:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aL
	A = T
	aM = aD
	G = aL
	H = 391
	I = aE
	J = aF
	goto h
y:
	F = 0
	aD = bp
	aE = bq
	aF = br
	goto i
U:
	dl = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dl {
		goto V
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dm
	if dm != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	dn = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dn {
		goto W
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = do
	if do != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	bn = *(*int32)(unsafe.Add(a, uint32(b)+48))
	dp = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < dp {
		goto X
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = dq
	if dq != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	bo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dr {
		goto Y
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = ds
	if ds != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
Y:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aC = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dk
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dj
	if aC == dt {
		goto z
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dv {
		goto z
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dw
	if dw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
z:
	if ah == 0 {
		goto A
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dx {
		goto A
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dy
	if dy != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
A:
	if ai == 0 {
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dz {
		goto a
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dA
	if dA != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto a
aq:
	dd = *(*int32)(unsafe.Add(a, uint32(c)+28))
	de = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bv
	df = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dg = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bv
	fv = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dh = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dh
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fv
	if l2 == 0 {
		bp = dd
		bq = de
		br = df
		goto y
	}
	di = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < di {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = di + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l2
	dj = l2
	dk = dd
	aA = dh
	aB = dg
	ah = de
	ai = df
	goto U
c:
	av = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if av == 0 {
		goto B
	}
	cm = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cm {
		goto B
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cn
	if cn != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
B:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	if z != 0 {
		goto aw
	}
	co = 0
	q = co
	d = co
C:
	cr = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[47])))
	a8 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[48])))
	eR = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, eQ, a8, eR)
	a = m.M
	if ab == 0 {
		goto ax
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cs {
		r = ab
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cs + 1
	r = ab
Z:
	eV = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[49])))
	eW = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(eW)+72))
	if cw == 0 {
		goto ay
	}
	eX = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, r, cv)
	a = m.M
	e = eX
az:
	if e != 0 {
		goto aA
	}
	A = l1
	aM = f
	G = r
	H = 390
	I = g
	J = h
	goto h
b:
	au = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if au == 0 {
		f = l
		g = n
		h = o
		goto c
	}
	ck = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ck {
		f = l
		g = n
		h = o
		goto c
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cl
	if cl != 0 {
		f = l
		g = n
		h = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	f = l
	g = n
	h = o
	goto c
aB:
	at = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if at == 0 {
		l = i
		n = j
		o = k
		goto b
	}
	ci = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ci {
		l = i
		n = j
		o = k
		goto b
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cj
	if cj != 0 {
		l = i
		n = j
		o = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	l = i
	n = j
	o = k
	goto b
D:
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	as = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = a6
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a5
	if as == cb {
		goto E
	}
	cc = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cc {
		goto E
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cd
	if cd != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
E:
	if O == 0 {
		goto F
	}
	ce = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ce {
		goto F
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cf
	if cf != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
F:
	if P == 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cg {
		goto a
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ch
	if ch != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto a
ap:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = b8
	if l2 == b8 {
		l = a2
		n = a3
		o = a4
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < b9 {
		a5 = l2
		a6 = a2
		O = a3
		P = a4
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = b9 + 1
	a5 = l2
	a6 = a2
	O = a3
	P = a4
	goto D
ao:
	em = m.G5
	if l2 == em {
		goto aC
	}
	aS = 0
	bw = 387
	if l2 == aS {
		V = l1
		u = aS
		W = bw
		goto d
	}
	en = m.G1
	eo = m.G16
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	m.Env.PyErr_SetString(m, ep, en+68759)
	a = m.M
	V = l1
	u = aS
	W = bw
	goto d
aC:
	bx = b + 28
	eq = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aT = eq
aD:
	B = *(*int32)(unsafe.Add(a, uint32(aT)))
	if B == 0 {
		goto aE
	}
	er = m.G5
	if B != er {
		goto aF
	}
aE:
	by = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if by != 0 {
		aT = by
		goto aD
	}
	aU = 0
	i = aU
	j = aU
	k = aU
aG:
	bB = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[47])))
	aW = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[50])))
	eu = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, et, aW, eu)
	a = m.M
	if X == 0 {
		goto aH
	}
	bC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bC {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bC + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X
	C = X
aJ:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	if ey != 0 {
		goto aK
	}
	bF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bF + 50821
	ez = m.G17
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = m.Env.PyErr_Format(m, eA, bF+68169, b)
	a = m.M
	l = i
	n = j
	o = k
	goto b
aF:
	bz = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bz {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bz + 1
aL:
	aV = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bA {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bA + 1
aM:
	es = m.Env.PyException_GetTraceback(m, B)
	a = m.M
	i = B
	j = aV
	k = es
	goto aG
aH:
	bD = m.Env.PyErr_Occurred(m)
	a = m.M
	if bD == 0 {
		goto aa
	}
	ev = m.G20
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_GivenExceptionMatches(m, bD, ew)
	a = m.M
	if ex != 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	f = i
	g = j
	h = k
	goto c
aa:
	aX = Fn8169(m, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aX
	if aX == 0 {
		f = i
		g = j
		h = k
		goto c
	}
	C = aX
	goto aJ
aN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
aK:
	am = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	if am == 0 {
		bG = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = bG + 75041
		eC = m.G17
		eD = *(*int32)(unsafe.Add(a, uint32(eC)))
		eE = m.Env.PyErr_Format(m, eD, bG+68169, b+16)
		a = m.M
		l = i
		n = j
		o = k
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bH {
		w = am
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bH + 1
	eF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+8))
	w = eG
aO:
	eH = *(*int32)(unsafe.Add(a, uint32(w)+4))
	eI = m.G32
	if eH == eI {
		goto aP
	}
	x = 0
	an = bx
	ao = -2147483647
	D = w
G:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eJ
	bM = 0
	K = Fn8159(m, D, an, ao, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K
	if x == bM {
		goto H
	}
	bN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bN {
		goto H
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bO
	if bO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
H:
	bP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bP {
		goto ab
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bQ
	if bQ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ab:
	if K == 0 {
		goto aB
	}
	eK = *(*int32)(unsafe.Add(a, uint32(C)+4))
	eL = m.G32
	if eK == eL {
		goto aQ
	}
	eM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	y = 0
	ap = -2147483646
	aq = bx
	E = eM
I:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K
	eN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eO
	bV = 0
	N = Fn8159(m, E, aq, ap, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	if y == bV {
		goto J
	}
	bW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bW {
		goto J
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bX
	if bX != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
J:
	bY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bY {
		goto ac
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bZ
	if bZ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b0 {
		goto ad
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b1
	if b1 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ad:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b2
	if N == b2 {
		f = i
		g = j
		h = k
		goto c
	}
	b3 = Fn8395(m, l0, N, b+60)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b4 {
		goto ae
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b5
	if b5 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	if b3 == 1 {
		goto aR
	}
	if b3 != 0 {
		l = i
		n = j
		o = k
		goto b
	}
	eP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	a5 = eP
	a6 = i
	O = j
	P = k
	goto D
aP:
	Y = *(*int32)(unsafe.Add(a, uint32(w)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bI {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bI + 1
aS:
	bJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bJ {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bJ + 1
aT:
	aY = 2
	aZ = b + 24
	bK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bK {
		x = Z
		an = aZ
		ao = aY
		D = Y
		goto G
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bL
	if bL != 0 {
		x = Z
		an = aZ
		ao = aY
		D = Y
		goto G
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	x = Z
	an = aZ
	ao = aY
	D = Y
	goto G
aQ:
	L = *(*int32)(unsafe.Add(a, uint32(C)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bR {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bR + 1
aU:
	bS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bS {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bS + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	a0 = 3
	a1 = b + 24
	bT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bT {
		y = aa
		ap = a0
		aq = a1
		E = L
		goto I
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bU
	if bU != 0 {
		y = aa
		ap = a0
		aq = a1
		E = L
		goto I
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	y = aa
	ap = a0
	aq = a1
	E = L
	goto I
aR:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ar == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < b6 {
		goto K
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = b7
	if b7 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aR = b
	goto j
aw:
	Q = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	cp = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cp {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cp + 1
aW:
	R = *(*int32)(unsafe.Add(a, uint32(z)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R
	if R == 0 {
		q = 0
		d = Q
		goto C
	}
	cq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cq {
		q = R
		d = Q
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cq + 1
	q = R
	d = Q
	goto C
ax:
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct == 0 {
		goto aX
	}
	eS = m.G20
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = m.Env.PyErr_GivenExceptionMatches(m, ct, eT)
	a = m.M
	if eU == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	cu = Fn8169(m, a8)
	a = m.M
	if cu == 0 {
		goto R
	}
	r = cu
	goto Z
ay:
	eY = m.Env.PyObject_GetAttr(m, r, cv)
	a = m.M
	e = eY
	goto az
aA:
	cx = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cx {
		goto af
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cy
	if cy != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
af:
	if d == e {
		ax = 1
		goto L
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+84))
	if -1 < e0 {
		goto M
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if e1&64 == 0 {
		goto M
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(e2)+84))
	if -1 < cz {
		goto ag
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if e3&64 == 0 {
		goto ag
	}
	cA = 1
	if d == e {
		ac = cA
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if a9 == 0 {
		goto aY
	}
	cB = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	if 1 <= cB {
		goto aZ
	}
	cF = 0
a0:
	ax = cF
L:
	cN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cN {
		goto ah
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cO
	if cO != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ah:
	if z == 0 {
		goto ai
	}
	fc = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if fc == q {
		goto ai
	}
	fd = m.Env.PyException_SetTraceback(m, z, q)
	a = m.M
ai:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = z
	if ay == 0 {
		goto N
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cP {
		goto N
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cQ
	if cQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
N:
	if d == 0 {
		goto O
	}
	cR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cR {
		goto O
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cS
	if cS != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	if q == 0 {
		goto P
	}
	cT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cT {
		goto P
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cU
	if cU != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
P:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = az
	if ax != 0 {
		goto a1
	}
	A = l1
	aM = f
	G = az
	H = 389
	I = g
	J = h
	goto h
M:
	fb = m.Env.PyErr_GivenExceptionMatches(m, d, e)
	a = m.M
	ax = fb
	goto L
ag:
	if cz&67108864 == 0 {
		goto M
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= bd {
		goto a2
	}
	bj = 0
aj:
	ax = bj
	goto L
e:
	cF = ac
	goto a0
aY:
	bc = d
a3:
	if bc == 0 {
		goto a4
	}
	cE = *(*int32)(unsafe.Add(a, uint32(bc)+128))
	if cE != e {
		bc = cE
		goto a3
	}
	ac = cA
	goto e
aZ:
	ba = a9 + 16
	bb = cB + -1
a5:
	cC = *(*int32)(unsafe.Add(a, uint32(ba)))
	cD = base.B2i32(cC == e)
	if cC == e {
		ac = cD
		goto e
	}
	if bb != 0 {
		ba = ba + 4
		bb = bb + -1
		goto a5
	}
	ac = cD
	goto e
a4:
	e4 = m.G23
	ac = base.B2i32(e == e4)
	goto e
a2:
	be = e + 16
	cG = bd
a6:
	e5 = *(*int32)(unsafe.Add(a, uint32(be)))
	if d == e5 {
		goto a7
	}
	cH = cG + -1
	if cH != 0 {
		be = be + 4
		cG = cH
		goto a6
	}
	bf = 0
a8:
	S = *(*int32)(unsafe.Add(a, uint32(e+16+bf<<2)))
	e6 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+84))
	if -1 < e7 {
		goto f
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+87)))
	if e8&64 == 0 {
		goto f
	}
	aw = 1
	if d == S {
		ad = aw
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if bg == 0 {
		goto a9
	}
	cI = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	if cI < 1 {
		goto f
	}
	bh = bg + 16
	cJ = cI
ba:
	e9 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if e9 == S {
		ad = aw
		goto g
	}
	cK = cJ + -1
	if cK == 0 {
		goto f
	}
	bh = bh + 4
	cJ = cK
	goto ba
a7:
	bj = 1
	goto aj
g:
	bj = ad
	goto aj
bb:
	ad = 0
	goto g
f:
	cM = bf + 1
	if cM != bd {
		bf = cM
		goto a8
	}
	goto bb
a9:
	bi = d
bc:
	if bi == 0 {
		goto bd
	}
	cL = *(*int32)(unsafe.Add(a, uint32(bi)+128))
	if cL != S {
		bi = cL
		goto bc
	}
	ad = aw
	goto g
bd:
	fa = m.G23
	if S == fa {
		ad = aw
		goto g
	}
	goto f
a1:
	cV = m.G1
	Fn8166(m, cV+43315, 389, cV+1010)
	a = m.M
	Fn8381(m, l1, b+48, b+52, b+56)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cW = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cW {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cW + 1
be:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ae
	cX = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[47])))
	bk = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[48])))
	ff = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, fe, bk, ff)
	a = m.M
	if af == 0 {
		goto bf
	}
	cY = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cY {
		s = af
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cY + 1
	s = af
ak:
	fj = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[51])))
	fk = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(fk)+72))
	if c2 == 0 {
		goto bg
	}
	fl = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, s, c1)
	a = m.M
	p = fl
bh:
	if p == 0 {
		F = s
		aD = f
		aE = g
		aF = h
		goto i
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c3 {
		goto al
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c4
	if c4 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
al:
	c5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c5 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = c5 + 1
bi:
	fn = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fo
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	bl = 0
	ag = m.Env.PyObject_VectorcallMethod(m, fq, b+24, int32(-2147483645), bl)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c6 {
		goto Q
	}
	bm = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bm
	if bm != 0 {
		c8 = bm
		goto bj
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c7 {
		goto Q
	}
	c8 = c7
bj:
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c9
	if c9 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Q:
	if ag == 0 {
		F = bl
		aD = f
		aE = g
		aF = h
		goto i
	}
	da = Fn8395(m, l0, ag, b+60)
	a = m.M
	db = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < db {
		goto am
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dc
	if dc != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
am:
	if da == 1 {
		goto bk
	}
	if da != 0 {
		F = bl
		aD = f
		aE = g
		aF = h
		goto i
	}
	fr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fs = *(*int32)(unsafe.Add(a, uint32(b)+60))
	dj = fs
	dk = f
	aA = ae
	aB = fr
	ah = g
	ai = h
	goto U
bf:
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ == 0 {
		goto bl
	}
	fg = m.G20
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = m.Env.PyErr_GivenExceptionMatches(m, cZ, fh)
	a = m.M
	if fi == 0 {
		bp = f
		bq = g
		br = h
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bl:
	c0 = Fn8169(m, bk)
	a = m.M
	if c0 == 0 {
		bp = f
		bq = g
		br = h
		goto y
	}
	s = c0
	goto ak
bg:
	fm = m.Env.PyObject_GetAttr(m, s, c1)
	a = m.M
	p = fm
	goto bh
bk:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ae
	ft = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = fu
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	aR = b
	goto j
at:
	bs = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dI {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = dI + 1
bm:
	aj = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if aj != 0 {
		goto bn
	}
	bt = 0
an:
	ak = bt
	al = bs
	dL = t
	goto au
bn:
	dJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dJ {
		bt = aj
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = dJ + 1
	bt = aj
	goto an
}
func Fn11495(m *base.Module, l0 int32) int32 {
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
	aG = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[53])))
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
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[53]))) = l0
	Q = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[54]))) = Q
	ac = 0
	if Q != 0 {
		goto F
	}
	c = ac
	d = 1
a:
	ft = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[53])))
	if cM == 0 {
		goto G
	}
	fu = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[54])))
	if c^1|base.B2i32(fv == 0) != 0 {
		ab = cM
		goto H
	}
	aE = m.G1
	Fn11509(m, aE+21828, d, aE+1690)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[53])))
	if cN == 0 {
		goto d
	}
	ab = cN
H:
	fw = m.G1
	*(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[53]))) = 0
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
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[53])))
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
	m.Env.PyErr_SetString(m, cV, cT+102700)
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
	aL = m.Env.PyImport_AddModuleRef(m, aK+21141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[55]))) = aL
	if aL == 0 {
		c = ac
		d = 1
		goto a
	}
	aM = m.G1
	aN = m.Env.PyImport_AddModuleRef(m, aM+69227)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[56]))) = aN
	if aN == 0 {
		c = ac
		d = 1
		goto a
	}
	aO = 0
	ad = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[53])))
	cX = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[55])))
	cY = m.Env.PyObject_SetAttrString(m, cW, ad+88977, cX)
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
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = af + 21833
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = af + 58431
	aQ = e + 48
	c0 = m.Env.PyOS_snprintf(m, aQ, int32(200), af+79963, e+aP)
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
	*(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[57]))) = aT
	if aT == 0 {
		c = aS
		d = 1
		goto a
	}
	aU = 0
	aV = m.G1
	aW = m.Env.PyBytes_FromStringAndSize(m, aV+107829, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[58]))) = aW
	if aW == 0 {
		c = aU
		d = 1
		goto a
	}
	aX = 0
	aY = m.G1
	aZ = m.Env.PyUnicode_FromStringAndSize(m, aY+107829, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[59]))) = aZ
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
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c3+638480+ai))))
	A = a1
	R = c4 | 65280
	w = ai + 1
N:
	if R&1 == 0 {
		goto O
	}
	c5 = m.G1
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(c5+638480+w))))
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
	db = int32(*(*uint16)(unsafe.Add(a, uint32(da+638160+V))))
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
	a4 = c7 + 638480 + w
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
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(c8+638480+w+2))))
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
	m.Env.PyErr_SetString(m, fs, fq+78467)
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
	*(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[60]))) = bc
	if bc == 0 {
		goto f
	}
	df = m.G1
	bd = m.Env.PyBytes_FromStringAndSize(m, x+2, int32(64))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[61]))) = bd
	if bd == 0 {
		goto f
	}
	dg = m.G1
	be = m.Env.PyBytes_FromStringAndSize(m, x+66, int32(35))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[62]))) = be
	if be == 0 {
		goto f
	}
	dh = m.G1
	bf = m.Env.PyBytes_FromStringAndSize(m, x+101, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[63]))) = bf
	if bf == 0 {
		goto f
	}
	di = m.G1
	bg = m.Env.PyBytes_FromStringAndSize(m, x+105, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[64]))) = bg
	if bg == 0 {
		goto f
	}
	dj = m.G1
	bh = m.Env.PyBytes_FromStringAndSize(m, x+110, int32(80))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[65]))) = bh
	if bh == 0 {
		goto f
	}
	dk = m.G1
	bi = m.Env.PyBytes_FromStringAndSize(m, x+190, int32(45))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[66]))) = bi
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
	dm = *(*int32)(unsafe.Add(a, uint32(dl+1028132+aq)))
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
	bo = Fn11496(m, 0, bn+893368, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[67]))) = bo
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
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[67])))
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
	*(*int32)(unsafe.Add(a, uint32(dd+1028132+V+152))) = X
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
	du = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[67])))
	bs = Fn11496(m, du, ar+893448, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[68]))) = bs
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
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[69])))
	if dx == 0 {
		goto ac
	}
	as = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[53])))
	dz = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[70])))
	dA = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[71])))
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
	dD = m.Env.PyDict_GetItemString(m, at, dC+21833)
	a = m.M
	if dD != 0 {
		goto ad
	}
	bt = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[53])))
	dF = m.Env.PyDict_SetItemString(m, at, bt+21833, dE)
	a = m.M
	if dF < 0 {
		goto c
	}
ad:
	k = m.G1
	au = m.G9
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[72]))) = au
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[73]))) = au
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[74]))) = au
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[75]))) = k + 1028584
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[76]))) = k + 1028540
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[77]))) = k + 1028508
	dG = m.G5
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = dG
	bu = 1
	bv = m.Env.PyTuple_FromArray(m, e+48, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[78]))) = bv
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
	dH = Fn11497(m)
	a = m.M
	if dH < 0 {
		goto c
	}
	dI = Fn11498(m)
	a = m.M
	if dI < 0 {
		goto c
	}
	dJ = Fn11499(m)
	a = m.M
	if dJ < 0 {
		goto c
	}
	dK = Fn11500(m)
	a = m.M
	if dK < 0 {
		goto c
	}
	dL = Fn11501(m)
	a = m.M
	if dL < 0 {
		goto c
	}
	dM = Fn11502(m)
	a = m.M
	if dM < 0 {
		goto c
	}
	bw = m.G1
	fD = *(*int64)(unsafe.Add(a, uint32(bw)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = fD
	dN = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[80])))
	l = Fn11503(m, dN, e+48, 2)
	a = m.M
	if l == 0 {
		goto c
	}
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[81])))
	Y = 1
	bz = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[79])))
	B = Fn11504(m, l, bz)
	a = m.M
	if B == 0 {
		u = Y
		v = l
		goto e
	}
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[54])))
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
	C = Fn11504(m, l, by)
	a = m.M
	if C == 0 {
		u = Y
		v = l
		goto e
	}
	dR = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[54])))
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
	dU = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = dU
	H = 1
	dV = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[83])))
	y = Fn11503(m, dV, e+48, H)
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
	bI = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[82])))
	D = Fn11504(m, y, bI)
	a = m.M
	if D == 0 {
		u = bH
		v = y
		goto e
	}
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[54])))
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
	d0 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[84])))
	d1 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[85])))
	d2 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[54])))
	d3 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[86])))
	o = Fn11505(m, I+893248, d0, d1, d2, d3)
	a = m.M
	if o == 0 {
		c = H
		d = 5
		goto a
	}
	d4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, o)
	a = m.M
	d5 = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(o)+64)) = av
	bN = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bN {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bN + 1
ag:
	bO = 0
	bP = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[54])))
	d7 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[84])))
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
	d9 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[87])))
	ea = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[85])))
	eb = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[54])))
	ec = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[88])))
	j = Fn11505(m, J+893264, d9, ea, eb, ec)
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
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[89])))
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
	fE = *(*int64)(unsafe.Add(a, uint32(eg)+uint32(_consts[90])))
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
	*(*int32)(unsafe.Add(a, uint32(j)+72)) = ei + 6573
	ax = 0
	bU = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[54])))
	ek = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[87])))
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
	em = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[91])))
	en = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[85])))
	eo = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[92])))
	b = Fn11507(m, em, en, eo)
	a = m.M
	if b == 0 {
		c = H
		d = 78
		goto a
	}
	bX = 114
	K = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[93])))
	eq = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[85])))
	er = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[54])))
	es = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[94])))
	n = Fn11505(m, K+893288, ep, eq, er, es)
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
	az = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[78])))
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
	bZ = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[95])))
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
	eA = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[96])))
	eB = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[85])))
	eC = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[54])))
	eD = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[97])))
	p = Fn11505(m, L+893304, eA, eB, eC, eD)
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
	b4 = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[98])))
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
	eK = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[99])))
	eL = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[85])))
	eM = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[54])))
	eN = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[100])))
	q = Fn11505(m, N+893320, eK, eL, eM, eN)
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
	b9 = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[101])))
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
	eU = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[102])))
	eV = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[85])))
	eW = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[54])))
	eX = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[103])))
	r = Fn11505(m, O+893336, eU, eV, eW, eX)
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
	ce = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[104])))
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
	e4 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[105])))
	e5 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[85])))
	e6 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[54])))
	e7 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[106])))
	s = Fn11505(m, P+893352, e4, e5, e6, e7)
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
	cj = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[107])))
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
	fe = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[91])))
	ff = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[57])))
	z = Fn11508(m, fe, ff, b)
	a = m.M
	if z == 0 {
		u = cn
		v = b
		goto e
	}
	fg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	cp = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[54])))
	fi = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[91])))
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
	fk = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[108])))
	fl = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[109])))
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
	fn = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[54])))
	fo = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[110])))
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
	m.Env.PyErr_SetString(m, fA, fy+21828)
	a = m.M
	goto d
I:
	cQ = 0
	goto J
}
func Fn12036(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bH, eN, b, eO, aQ, aR, bI, eP, eQ, H, at, eR, eS, eT, au, bJ int32
	var R, bK, q, eU, aS, I, eV, bL, aT, av, eW, eX, eY, bM, bN, bO int32
	var aU, bP, eZ, aw, i, j, bQ, bR, e0, aV, e1, S, bS, bT, e2, e3 int32
	var e4, bU, y, e5, e6, ax, aW, bV, bW, bX, bY, bZ, T, b0, b1, U int32
	var ay, b2, b3, b4, b5, b6, az, b7, b8, b9, ca, cb, cc, aA, cd, ce int32
	var F, cf, cg, V, ch, K, ci, c, z, cj, e7, aX, e8, W, ck, cl int32
	var e9, fa, fb, cm, g, cn, fc, aY, fd, X, co, cp, fe, ff, fg, cq int32
	var e, aZ, fh, fi, fj, Y, a0, a1, cr, cs, a2, a3, ct, a4, fk, a5 int32
	var cu, fl, cv, a6, cw, a7, a8, cx, cy, a9, cz, fm, n, aB, fn, fo int32
	var Z, cA, cB, cC, cD, fp, fq, aC, cE, cF, cG, cH, cI, cJ, ba, cK int32
	var aD, cL, cM, cN, cO, aE, cP, cQ, cR, cS, cT, cU, r, fr, bb, J int32
	var fs, cV, bc, cW, bd, cX, ft, aF, k, l, cY, fu, be, fv, aa, cZ int32
	var c0, fw, fx, fy, c1, A, fz, fA, bf, bg, c2, c3, c4, c5, L, ab int32
	var c6, c7, fB, c8, c9, da, db, ac, dc, aG, dd, de, df, dg, dh, di int32
	var G, dj, dk, N, dl, ad, dm, s, d, dn, fC, bh, fD, ae, do, dp int32
	var fE, fF, fG, dq, h, dr, fH, bi, fI, af, ds, dt, fJ, fK, fL, du int32
	var f, bj, fM, fN, fO, ag, bk, bl, dv, dw, bm, bn, dx, bo, fP, bp int32
	var dy, fQ, dz, bq, dA, br, bs, dB, dC, bt, dD, fR, o, aH, fS, fT int32
	var ah, dE, dF, dG, dH, fU, fV, aI, dI, dJ, dK, dL, dM, dN, bu, dO int32
	var aJ, dP, dQ, dR, dS, aK, dT, dU, dV, dW, dX, dY, fW, aL, fX, fY int32
	var fZ, dZ, bv, f0, f1, ai, bw, bx, d0, d1, by, f2, f3, aj, d2, d3 int32
	var d4, O, d5, d6, d7, P, bz, ak, al, am, an, d8, aM, d9, ea, eb int32
	var ec, bA, ed, ee, ef, bB, ao, ap, aq, ar, eg, aN, eh, ei, ej, ek int32
	var bC, el, em, en, eo, ep, eq, er, es, et, t, u, v, w, x, eu int32
	var ev, ew, ex, ey, ez, eA, bD, bE, bF, bG, B, C, D, E, aO, eB int32
	var eC, eD, eE, eF, eG, eH, eI, Q, eJ, p, aP, eK, eL, eM, as int32
	var f4 int64
	_, _, _, _ = eT, eY, fq, fV
	bH = 0
	eN = m.G0
	b = eN - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bH
	eO = m.G1
	f4 = *(*int64)(unsafe.Add(a, uint32(eO)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f4
	if l3 == bH {
		goto U
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aQ < 0 {
		goto d
	}
	if aQ == 0 {
		goto U
	}
	switch l2 {
	case 0:
		goto V
	case 1:
		goto au
	default:
	}
av:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 18581
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = av + 107829
	eW = m.G16
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = m.Env.PyErr_Format(m, eX, av+107209, b)
	a = m.M
d:
	eM = m.G1
	Fn11851(m, eM+18571, 25, eM+1278)
	a = m.M
	as = 0
i:
	m.G0 = b + 80
	return as
W:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bQ
	bR = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[112])))
	aV = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[113])))
	e1 = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, e0, aV, e1)
	a = m.M
	if S == bQ {
		goto aw
	}
	bS = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bS {
		y = S
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bS + 1
	y = S
X:
	e5 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	e6 = m.G32
	if e5 == e6 {
		goto ax
	}
	bZ = 0
	T = y
	b0 = bK
	b1 = -2147483647
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bZ
	U = Fn11844(m, T, b0, b1)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ay == 0 {
		goto l
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < b2 {
		goto l
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = b3
	if b3 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b4 {
		goto Y
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b5
	if b5 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Y:
	if U == 0 {
		goto az
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(q)+92))
	az = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = aw
	if az == 0 {
		goto m
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < b7 {
		goto m
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = b8
	if b8 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
m:
	if j == 0 {
		goto n
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b9 {
		goto n
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ca
	if ca != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if i == 0 {
		p = U
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cb {
		p = U
		goto c
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cc
	if cc != 0 {
		p = U
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	p = U
c:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aP == 0 {
		as = p
		goto i
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eK {
		as = p
		goto i
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eL
	if eL != 0 {
		as = p
		goto i
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	as = p
	goto i
aA:
	bO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bO {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bO + 1
aB:
	aU = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bP {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bP + 1
aC:
	eZ = m.Env.PyException_GetTraceback(m, I)
	a = m.M
	aw = I
	i = eZ
	j = aU
	goto W
aD:
	if H == 0 {
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bM {
		goto d
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bN
	if bN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto d
o:
	bK = b + 68
	q = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(q)+92))
	aS = eU
aE:
	I = *(*int32)(unsafe.Add(a, uint32(aS)))
	if I == 0 {
		goto aF
	}
	eV = m.G5
	if I != eV {
		goto aA
	}
aF:
	bL = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if bL != 0 {
		aS = bL
		goto aE
	}
	aT = 0
	aw = aT
	i = aT
	j = aT
	goto W
U:
	if l2 != 1 {
		goto av
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	bJ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bJ {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bJ + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = au
	R = au
	goto o
V:
	eP = m.G1
	eQ = Fn12037(m, l3, l1+l2<<2, b+64, b+60, l2, aQ, eP+18581)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if eQ < 0 {
		goto aD
	}
	if l2 != 0 {
		R = H
		goto o
	}
	if H != 0 {
		R = H
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at + 18581
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at + 107829
	eR = m.G16
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = m.Env.PyErr_Format(m, eS, at+107209, b+32)
	a = m.M
	goto d
au:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bI {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bI + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aR
	goto V
e:
	F = *(*int32)(unsafe.Add(a, uint32(q)+88))
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cf
	if F != 0 {
		goto aI
	}
	cg = 0
	c = cg
	z = cg
p:
	cj = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[112])))
	aX = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[114])))
	e8 = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, e7, aX, e8)
	a = m.M
	if W == 0 {
		goto aJ
	}
	ck = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ck {
		g = W
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ck + 1
	g = W
Z:
	cn = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[112])))
	aY = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[115])))
	fd = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, fc, aY, fd)
	a = m.M
	if X == 0 {
		goto aK
	}
	co = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < co {
		e = X
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = co + 1
	e = X
aa:
	aZ = 0
	if c == g {
		Z = aZ
		goto j
	}
	if c == e {
		Z = aZ
		goto j
	}
	fh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+84))
	if -1 < fi {
		goto ab
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if fj&64 == 0 {
		goto ab
	}
	if g == 0 {
		goto aL
	}
	Y = 1
	if c == g {
		n = Y
		goto a
	}
	if c == e {
		n = Y
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if a0 != 0 {
		goto aM
	}
	a1 = c
aN:
	if a1 == 0 {
		goto aO
	}
	cr = *(*int32)(unsafe.Add(a, uint32(a1)+128))
	if cr != g {
		a1 = cr
		goto aN
	}
	n = Y
a:
	aB = n
q:
	Z = base.B2i32(aB == 0)
j:
	cA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cA {
		goto ac
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cB
	if cB != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ac:
	cC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cC {
		goto ad
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cD
	if cD != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ad:
	if F == 0 {
		goto ae
	}
	fp = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if fp == z {
		goto ae
	}
	fq = m.Env.PyException_SetTraceback(m, F, z)
	a = m.M
ae:
	aC = *(*int32)(unsafe.Add(a, uint32(q)+88))
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = F
	if aC == 0 {
		goto r
	}
	cE = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cE {
		goto r
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cF
	if cF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
r:
	if c == 0 {
		goto s
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cG {
		goto s
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cH
	if cH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if z == 0 {
		goto t
	}
	cI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cI {
		goto t
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cJ
	if cJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ba
	if Z == ba {
		goto aP
	}
	cK = 0
	ao = cK
	ap = ba
	aq = cK
	ar = 42
aQ:
	eg = *(*int32)(unsafe.Add(a, uint32(q)+92))
	aN = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = aw
	if aN == 0 {
		goto u
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eh {
		goto u
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ei
	if ei != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
u:
	if j == 0 {
		goto v
	}
	ej = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ej {
		goto v
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ek
	if ek != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	bC = 0
	if i == bC {
		t = ao
		u = ap
		v = bC
		w = aq
		x = ar
		goto f
	}
	el = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < el {
		t = ao
		u = ap
		v = bC
		w = aq
		x = ar
		goto f
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = em
	en = 0
	if em != 0 {
		t = ao
		u = ap
		v = en
		w = aq
		x = ar
		goto f
	}
	eo = ao
	ep = ap
	eq = en
	er = i
	es = aq
	et = ar
aR:
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
	t = eo
	u = ep
	v = eq
	w = es
	x = et
f:
	if u == 0 {
		bD = t
		bE = v
		bF = w
		bG = x
		goto af
	}
	eu = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eu {
		bD = t
		bE = v
		bF = w
		bG = x
		goto af
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ev
	if ev != 0 {
		B = v
		C = t
		D = w
		E = x
		goto g
	}
	ew = t
	ex = u
	ey = v
	ez = w
	eA = x
aS:
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
	bD = ew
	bE = ey
	bF = ez
	bG = eA
af:
	B = bE
	C = bD
	D = bF
	E = bG
g:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aO == 0 {
		goto w
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eB {
		goto w
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eC
	if eC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
w:
	if C == 0 {
		goto x
	}
	eD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eD {
		goto x
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eE
	if eE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
x:
	if D == 0 {
		goto y
	}
	eF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eF {
		goto y
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eG
	if eG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
y:
	if B == 0 {
		Q = E
		goto h
	}
	eH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eH {
		Q = E
		goto h
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eI
	if eI != 0 {
		Q = E
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	Q = E
h:
	eJ = m.G1
	Fn11851(m, eJ+18571, Q, eJ+1278)
	a = m.M
	p = 0
	goto c
aw:
	bT = m.Env.PyErr_Occurred(m)
	a = m.M
	if bT == 0 {
		goto aT
	}
	e2 = m.G20
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = m.Env.PyErr_GivenExceptionMatches(m, bT, e3)
	a = m.M
	if e4 == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aT:
	bU = Fn11858(m, aV)
	a = m.M
	if bU == 0 {
		goto e
	}
	y = bU
	goto X
ax:
	ax = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ax
	aW = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bV {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bV + 1
aU:
	bW = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bW {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bW + 1
aV:
	bX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bX {
		goto ag
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bY
	if bY != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ag:
	bZ = ax
	T = aW
	b0 = b + 64
	b1 = 2
	goto ay
az:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aA == 0 {
		goto e
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cd {
		goto e
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ce
	if ce != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	goto e
aI:
	V = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ch {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ch + 1
aW:
	K = *(*int32)(unsafe.Add(a, uint32(F)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	if K == 0 {
		c = V
		z = 0
		goto p
	}
	ci = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ci {
		c = V
		z = K
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ci + 1
	c = V
	z = K
	goto p
z:
	ao = F
	ap = c
	aq = bB
	ar = 43
	goto aQ
ah:
	bB = 0
	goto z
aJ:
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto aX
	}
	e9 = m.G20
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = m.Env.PyErr_GivenExceptionMatches(m, cl, fa)
	a = m.M
	if fb == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	cm = Fn11858(m, aX)
	a = m.M
	if cm == 0 {
		goto ah
	}
	g = cm
	goto Z
aK:
	cp = m.Env.PyErr_Occurred(m)
	a = m.M
	if cp == 0 {
		goto aY
	}
	fe = m.G20
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.Env.PyErr_GivenExceptionMatches(m, cp, ff)
	a = m.M
	if fg == 0 {
		bB = g
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	cq = Fn11858(m, aY)
	a = m.M
	if cq == 0 {
		bB = g
		goto z
	}
	e = cq
	goto aa
ab:
	fn = m.Env.PyErr_GivenExceptionMatches(m, c, g)
	a = m.M
	if fn != 0 {
		Z = aZ
		goto j
	}
	fo = m.Env.PyErr_GivenExceptionMatches(m, c, e)
	a = m.M
	Z = base.B2i32(fo == 0)
	goto j
aL:
	cv = 1
	if c == e {
		n = cv
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if a6 == 0 {
		goto aZ
	}
	cw = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	if 1 <= cw {
		goto a0
	}
	aB = 0
	goto q
aO:
	fk = m.G23
	if g == fk {
		n = Y
		goto a
	}
	a5 = c
a1:
	if a5 == 0 {
		goto a2
	}
	cu = *(*int32)(unsafe.Add(a, uint32(a5)+128))
	if cu != e {
		a5 = cu
		goto a1
	}
	n = Y
	goto a
aM:
	cs = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	if !(1 <= cs) {
		aB = 0
		goto q
	}
	a2 = a0 + 16
	a3 = cs + -1
a3:
	ct = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = base.B2i32(ct == g) | base.B2i32(ct == e)
	if a4 != 0 {
		n = a4
		goto a
	}
	if a3 != 0 {
		a2 = a2 + 4
		a3 = a3 + -1
		goto a3
	}
	n = a4
	goto a
a2:
	fl = m.G23
	aB = base.B2i32(e == fl)
	goto q
aZ:
	a9 = c
a4:
	if a9 == 0 {
		goto a5
	}
	cz = *(*int32)(unsafe.Add(a, uint32(a9)+128))
	if cz != e {
		a9 = cz
		goto a4
	}
	n = cv
	goto a
a0:
	a7 = a6 + 16
	a8 = cw + -1
a6:
	cx = *(*int32)(unsafe.Add(a, uint32(a7)))
	cy = base.B2i32(cx == e)
	if cx == e {
		n = cy
		goto a
	}
	if a8 != 0 {
		a7 = a7 + 4
		a8 = a8 + -1
		goto a6
	}
	n = cy
	goto a
a5:
	fm = m.G23
	n = base.B2i32(e == fm)
	goto a
aP:
	aD = *(*int32)(unsafe.Add(a, uint32(q)+88))
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = cL
	if aD == cL {
		goto A
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cM {
		goto A
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cN
	if cN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
A:
	cO = *(*int32)(unsafe.Add(a, uint32(q)+92))
	aE = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = aw
	if aE == 0 {
		goto B
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cP {
		goto B
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cQ
	if cQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
B:
	if j == 0 {
		goto C
	}
	cR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cR {
		goto C
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cS
	if cS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	if i == 0 {
		goto D
	}
	cT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cT {
		goto D
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cU
	if cU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	r = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fr = *(*int32)(unsafe.Add(a, uint32(r)+92))
	bb = fr
a7:
	J = *(*int32)(unsafe.Add(a, uint32(bb)))
	if J == 0 {
		goto a8
	}
	fs = m.G5
	if J != fs {
		goto a9
	}
a8:
	cV = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if cV != 0 {
		bb = cV
		goto a7
	}
	bc = 0
	aF = bc
	k = bc
	l = bc
ba:
	cY = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[112])))
	be = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[116])))
	fv = *(*int32)(unsafe.Add(a, uint32(be)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, fu, be, fv)
	a = m.M
	if aa == 0 {
		goto bb
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cZ {
		A = aa
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cZ + 1
	A = aa
ai:
	fz = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fA = m.G32
	if fz == fA {
		goto bc
	}
	L = 0
	ab = A
	c6 = -2147483647
	c7 = bK
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	fB = Fn11844(m, ab, c7, c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fB
	if L == 0 {
		goto E
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c8 {
		goto E
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = c9
	if c9 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
E:
	da = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < da {
		goto aj
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = db
	if db != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aj:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac == 0 {
		goto F
	}
	dc = *(*int32)(unsafe.Add(a, uint32(r)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = aF
	if aG == 0 {
		goto G
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dd {
		goto G
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = de
	if de != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
G:
	if l == 0 {
		goto H
	}
	df = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < df {
		goto H
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dg
	if dg != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	if k == 0 {
		p = ac
		goto c
	}
	dh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dh {
		p = ac
		goto c
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = di
	if di != 0 {
		p = ac
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	p = ac
	goto c
a9:
	cW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cW {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cW + 1
be:
	bd = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cX {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cX + 1
bf:
	ft = m.Env.PyException_GetTraceback(m, J)
	a = m.M
	aF = J
	k = ft
	l = bd
	goto ba
F:
	G = *(*int32)(unsafe.Add(a, uint32(r)+88))
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dj
	if G != 0 {
		goto bg
	}
	dk = 0
	s = dk
	d = dk
I:
	dn = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[112])))
	bh = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[114])))
	fD = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, fC, bh, fD)
	a = m.M
	if ae == 0 {
		goto bh
	}
	do = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < do {
		h = ae
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = do + 1
	h = ae
ak:
	dr = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[112])))
	bi = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[115])))
	fI = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, fH, bi, fI)
	a = m.M
	if af == 0 {
		goto bi
	}
	ds = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ds {
		f = af
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = ds + 1
	f = af
al:
	bj = 0
	if d == h {
		ah = bj
		goto k
	}
	if d == f {
		ah = bj
		goto k
	}
	fM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+84))
	if -1 < fN {
		goto am
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if fO&64 == 0 {
		goto am
	}
	if h == 0 {
		goto bj
	}
	ag = 1
	if d == h {
		o = ag
		goto b
	}
	if d == f {
		o = ag
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if bk != 0 {
		goto bk
	}
	bl = d
bl:
	if bl == 0 {
		goto bm
	}
	dv = *(*int32)(unsafe.Add(a, uint32(bl)+128))
	if dv != h {
		bl = dv
		goto bl
	}
	o = ag
b:
	aH = o
J:
	ah = base.B2i32(aH == 0)
k:
	dE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dE {
		goto an
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dF
	if dF != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
an:
	dG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dG {
		goto ao
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dH
	if dH != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ao:
	if G == 0 {
		goto ap
	}
	fU = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if fU == s {
		goto ap
	}
	fV = m.Env.PyException_SetTraceback(m, G, s)
	a = m.M
ap:
	aI = *(*int32)(unsafe.Add(a, uint32(r)+88))
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = G
	if aI == 0 {
		goto K
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dI {
		goto K
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dJ
	if dJ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
K:
	if d == 0 {
		goto L
	}
	dK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dK {
		goto L
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dL
	if dL != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
L:
	if s == 0 {
		goto M
	}
	dM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dM {
		goto M
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dN
	if dN != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
M:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bu
	if ah == bu {
		goto bn
	}
	dO = 0
	ak = dO
	al = bu
	am = dO
	an = 47
bo:
	d8 = *(*int32)(unsafe.Add(a, uint32(r)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = aF
	if aM == 0 {
		goto N
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d9 {
		goto N
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ea
	if ea != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
N:
	if l == 0 {
		goto O
	}
	eb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eb {
		goto O
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ec
	if ec != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
O:
	bA = 0
	if k == bA {
		t = ak
		u = al
		v = am
		w = bA
		x = an
		goto f
	}
	ed = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ed {
		t = ak
		u = al
		v = am
		w = bA
		x = an
		goto f
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ee
	ef = 0
	if ee != 0 {
		t = ak
		u = al
		v = am
		w = ef
		x = an
		goto f
	}
	eo = ak
	ep = al
	eq = am
	er = k
	es = ef
	et = an
	goto aR
bb:
	c0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c0 == 0 {
		goto bp
	}
	fw = m.G20
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = m.Env.PyErr_GivenExceptionMatches(m, c0, fx)
	a = m.M
	if fy == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bp:
	c1 = Fn11858(m, be)
	a = m.M
	if c1 == 0 {
		goto F
	}
	A = c1
	goto ai
bc:
	bf = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(A)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < c2 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = c2 + 1
bq:
	c3 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < c3 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = c3 + 1
br:
	c4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c4 {
		goto aq
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c5
	if c5 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aq:
	L = bg
	ab = bf
	c6 = 2
	c7 = b + 64
	goto bd
bg:
	N = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	dl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dl {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = dl + 1
bs:
	ad = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if ad == 0 {
		s = 0
		d = N
		goto I
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dm {
		s = ad
		d = N
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = dm + 1
	s = ad
	d = N
	goto I
P:
	ak = s
	al = G
	am = bz
	an = 48
	goto bo
ar:
	bz = 0
	goto P
bh:
	dp = m.Env.PyErr_Occurred(m)
	a = m.M
	if dp == 0 {
		goto bt
	}
	fE = m.G20
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_GivenExceptionMatches(m, dp, fF)
	a = m.M
	if fG == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bt:
	dq = Fn11858(m, bh)
	a = m.M
	if dq == 0 {
		goto ar
	}
	h = dq
	goto ak
bi:
	dt = m.Env.PyErr_Occurred(m)
	a = m.M
	if dt == 0 {
		goto bu
	}
	fJ = m.G20
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_GivenExceptionMatches(m, dt, fK)
	a = m.M
	if fL == 0 {
		bz = h
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bu:
	du = Fn11858(m, bi)
	a = m.M
	if du == 0 {
		bz = h
		goto P
	}
	f = du
	goto al
am:
	fS = m.Env.PyErr_GivenExceptionMatches(m, d, h)
	a = m.M
	if fS != 0 {
		ah = bj
		goto k
	}
	fT = m.Env.PyErr_GivenExceptionMatches(m, d, f)
	a = m.M
	ah = base.B2i32(fT == 0)
	goto k
bj:
	dz = 1
	if d == f {
		o = dz
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if bq == 0 {
		goto bv
	}
	dA = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	if 1 <= dA {
		goto bw
	}
	aH = 0
	goto J
bm:
	fP = m.G23
	if h == fP {
		o = ag
		goto b
	}
	bp = d
bx:
	if bp == 0 {
		goto by
	}
	dy = *(*int32)(unsafe.Add(a, uint32(bp)+128))
	if dy != f {
		bp = dy
		goto bx
	}
	o = ag
	goto b
bk:
	dw = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	if !(1 <= dw) {
		aH = 0
		goto J
	}
	bm = bk + 16
	bn = dw + -1
bz:
	dx = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = base.B2i32(dx == h) | base.B2i32(dx == f)
	if bo != 0 {
		o = bo
		goto b
	}
	if bn != 0 {
		bm = bm + 4
		bn = bn + -1
		goto bz
	}
	o = bo
	goto b
by:
	fQ = m.G23
	aH = base.B2i32(f == fQ)
	goto J
bv:
	bt = d
bA:
	if bt == 0 {
		goto bB
	}
	dD = *(*int32)(unsafe.Add(a, uint32(bt)+128))
	if dD != f {
		bt = dD
		goto bA
	}
	o = dz
	goto b
bw:
	br = bq + 16
	bs = dA + -1
bC:
	dB = *(*int32)(unsafe.Add(a, uint32(br)))
	dC = base.B2i32(dB == f)
	if dB == f {
		o = dC
		goto b
	}
	if bs != 0 {
		br = br + 4
		bs = bs + -1
		goto bC
	}
	o = dC
	goto b
bB:
	fR = m.G23
	o = base.B2i32(f == fR)
	goto b
bn:
	aJ = *(*int32)(unsafe.Add(a, uint32(r)+88))
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = dP
	if aJ == dP {
		goto Q
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dQ {
		goto Q
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dR
	if dR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
Q:
	dS = *(*int32)(unsafe.Add(a, uint32(r)+92))
	aK = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = aF
	if aK == 0 {
		goto R
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dT {
		goto R
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dU
	if dU != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
R:
	if l == 0 {
		goto S
	}
	dV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dV {
		goto S
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dW
	if dW != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
S:
	if k == 0 {
		goto T
	}
	dX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dX {
		goto T
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dY
	if dY != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
T:
	fW = m.G1
	aL = m.Env.PyObject_Repr(m, R)
	a = m.M
	if aL == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
		Q = 51
		goto h
	}
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[117])))
	fY = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	fZ = m.G33
	if fY != fZ {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aL
bE:
	bv = 51
	f0 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[118])))
	ai = Fn12039(m, b+76, f1)
	a = m.M
	if ai != 0 {
		goto bF
	}
	bw = 0
	B = bw
	C = bw
	D = bw
	E = bv
	goto g
bD:
	dZ = Fn12038(m, aL, fX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dZ
	if dZ != 0 {
		goto bE
	}
	Q = 51
	goto h
bF:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d0 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < d0 {
		goto as
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = d1
	if d1 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
as:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	f2 = m.G34
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	aj = Fn11844(m, f3, b+68, -2147483647)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < d2 {
		goto at
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = d3
	if d3 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
at:
	if aj == 0 {
		d4 = 0
		B = by
		C = d4
		D = d4
		E = bv
		goto g
	}
	O = 0
	Fn11885(m, aj, O, O, O)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < d5 {
		B = O
		C = O
		D = O
		E = bv
		goto g
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = d6
	d7 = 51
	P = 0
	if d6 != 0 {
		B = P
		C = P
		D = P
		E = d7
		goto g
	}
	ew = P
	ex = aj
	ey = P
	ez = P
	eA = d7
	goto aS
}
func Fn12047(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bH, eN, b, eO, aQ, aR, bI, eP, eQ, H, at, eR, eS, eT, au, bJ int32
	var R, bK, q, eU, aS, I, eV, bL, aT, av, eW, eX, eY, bM, bN, bO int32
	var aU, bP, eZ, aw, i, j, bQ, bR, e0, aV, e1, S, bS, bT, e2, e3 int32
	var e4, bU, y, e5, e6, ax, aW, bV, bW, bX, bY, bZ, T, b0, b1, U int32
	var ay, b2, b3, b4, b5, b6, az, b7, b8, b9, ca, cb, cc, aA, cd, ce int32
	var F, cf, cg, V, ch, K, ci, c, z, cj, e7, aX, e8, W, ck, cl int32
	var e9, fa, fb, cm, g, cn, fc, aY, fd, X, co, cp, fe, ff, fg, cq int32
	var e, aZ, fh, fi, fj, Y, a0, a1, cr, cs, a2, a3, ct, a4, fk, a5 int32
	var cu, fl, cv, a6, cw, a7, a8, cx, cy, a9, cz, fm, n, aB, fn, fo int32
	var Z, cA, cB, cC, cD, fp, fq, aC, cE, cF, cG, cH, cI, cJ, ba, cK int32
	var aD, cL, cM, cN, cO, aE, cP, cQ, cR, cS, cT, cU, r, fr, bb, J int32
	var fs, cV, bc, cW, bd, cX, ft, aF, k, l, cY, fu, be, fv, aa, cZ int32
	var c0, fw, fx, fy, c1, A, fz, fA, bf, bg, c2, c3, c4, c5, L, ab int32
	var c6, c7, fB, c8, c9, da, db, ac, dc, aG, dd, de, df, dg, dh, di int32
	var G, dj, dk, N, dl, ad, dm, s, d, dn, fC, bh, fD, ae, do, dp int32
	var fE, fF, fG, dq, h, dr, fH, bi, fI, af, ds, dt, fJ, fK, fL, du int32
	var f, bj, fM, fN, fO, ag, bk, bl, dv, dw, bm, bn, dx, bo, fP, bp int32
	var dy, fQ, dz, bq, dA, br, bs, dB, dC, bt, dD, fR, o, aH, fS, fT int32
	var ah, dE, dF, dG, dH, fU, fV, aI, dI, dJ, dK, dL, dM, dN, bu, dO int32
	var aJ, dP, dQ, dR, dS, aK, dT, dU, dV, dW, dX, dY, fW, aL, fX, fY int32
	var fZ, dZ, bv, f0, f1, ai, bw, bx, d0, d1, by, f2, f3, aj, d2, d3 int32
	var d4, O, d5, d6, d7, P, bz, ak, al, am, an, d8, aM, d9, ea, eb int32
	var ec, bA, ed, ee, ef, bB, ao, ap, aq, ar, eg, aN, eh, ei, ej, ek int32
	var bC, el, em, en, eo, ep, eq, er, es, et, t, u, v, w, x, eu int32
	var ev, ew, ex, ey, ez, eA, bD, bE, bF, bG, B, C, D, E, aO, eB int32
	var eC, eD, eE, eF, eG, eH, eI, Q, eJ, p, aP, eK, eL, eM, as int32
	var f4 int64
	_, _, _, _ = eT, eY, fq, fV
	bH = 0
	eN = m.G0
	b = eN - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bH
	eO = m.G1
	f4 = *(*int64)(unsafe.Add(a, uint32(eO)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f4
	if l3 == bH {
		goto U
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aQ < 0 {
		goto d
	}
	if aQ == 0 {
		goto U
	}
	switch l2 {
	case 0:
		goto V
	case 1:
		goto au
	default:
	}
av:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 74998
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = av + 107829
	eW = m.G16
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = m.Env.PyErr_Format(m, eX, av+107209, b)
	a = m.M
d:
	eM = m.G1
	Fn11851(m, eM+74988, 83, eM+1278)
	a = m.M
	as = 0
i:
	m.G0 = b + 80
	return as
W:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bQ
	bR = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[112])))
	aV = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[119])))
	e1 = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, e0, aV, e1)
	a = m.M
	if S == bQ {
		goto aw
	}
	bS = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bS {
		y = S
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bS + 1
	y = S
X:
	e5 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	e6 = m.G32
	if e5 == e6 {
		goto ax
	}
	bZ = 0
	T = y
	b0 = bK
	b1 = -2147483647
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bZ
	U = Fn11844(m, T, b0, b1)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ay == 0 {
		goto l
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < b2 {
		goto l
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = b3
	if b3 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b4 {
		goto Y
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b5
	if b5 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Y:
	if U == 0 {
		goto az
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(q)+92))
	az = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = aw
	if az == 0 {
		goto m
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < b7 {
		goto m
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = b8
	if b8 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
m:
	if j == 0 {
		goto n
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b9 {
		goto n
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ca
	if ca != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if i == 0 {
		p = U
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cb {
		p = U
		goto c
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cc
	if cc != 0 {
		p = U
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	p = U
c:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aP == 0 {
		as = p
		goto i
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eK {
		as = p
		goto i
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eL
	if eL != 0 {
		as = p
		goto i
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	as = p
	goto i
aA:
	bO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bO {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bO + 1
aB:
	aU = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bP {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bP + 1
aC:
	eZ = m.Env.PyException_GetTraceback(m, I)
	a = m.M
	aw = I
	i = eZ
	j = aU
	goto W
aD:
	if H == 0 {
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bM {
		goto d
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bN
	if bN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto d
o:
	bK = b + 68
	q = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(q)+92))
	aS = eU
aE:
	I = *(*int32)(unsafe.Add(a, uint32(aS)))
	if I == 0 {
		goto aF
	}
	eV = m.G5
	if I != eV {
		goto aA
	}
aF:
	bL = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if bL != 0 {
		aS = bL
		goto aE
	}
	aT = 0
	aw = aT
	i = aT
	j = aT
	goto W
U:
	if l2 != 1 {
		goto av
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	bJ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bJ {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bJ + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = au
	R = au
	goto o
V:
	eP = m.G1
	eQ = Fn12037(m, l3, l1+l2<<2, b+64, b+60, l2, aQ, eP+74998)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if eQ < 0 {
		goto aD
	}
	if l2 != 0 {
		R = H
		goto o
	}
	if H != 0 {
		R = H
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at + 74998
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at + 107829
	eR = m.G16
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = m.Env.PyErr_Format(m, eS, at+107209, b+32)
	a = m.M
	goto d
au:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bI {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bI + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aR
	goto V
e:
	F = *(*int32)(unsafe.Add(a, uint32(q)+88))
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cf
	if F != 0 {
		goto aI
	}
	cg = 0
	c = cg
	z = cg
p:
	cj = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[112])))
	aX = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[114])))
	e8 = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, e7, aX, e8)
	a = m.M
	if W == 0 {
		goto aJ
	}
	ck = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ck {
		g = W
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ck + 1
	g = W
Z:
	cn = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[112])))
	aY = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[115])))
	fd = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, fc, aY, fd)
	a = m.M
	if X == 0 {
		goto aK
	}
	co = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < co {
		e = X
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = co + 1
	e = X
aa:
	aZ = 0
	if c == g {
		Z = aZ
		goto j
	}
	if c == e {
		Z = aZ
		goto j
	}
	fh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+84))
	if -1 < fi {
		goto ab
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if fj&64 == 0 {
		goto ab
	}
	if g == 0 {
		goto aL
	}
	Y = 1
	if c == g {
		n = Y
		goto a
	}
	if c == e {
		n = Y
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if a0 != 0 {
		goto aM
	}
	a1 = c
aN:
	if a1 == 0 {
		goto aO
	}
	cr = *(*int32)(unsafe.Add(a, uint32(a1)+128))
	if cr != g {
		a1 = cr
		goto aN
	}
	n = Y
a:
	aB = n
q:
	Z = base.B2i32(aB == 0)
j:
	cA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cA {
		goto ac
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cB
	if cB != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ac:
	cC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cC {
		goto ad
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cD
	if cD != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ad:
	if F == 0 {
		goto ae
	}
	fp = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if fp == z {
		goto ae
	}
	fq = m.Env.PyException_SetTraceback(m, F, z)
	a = m.M
ae:
	aC = *(*int32)(unsafe.Add(a, uint32(q)+88))
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = F
	if aC == 0 {
		goto r
	}
	cE = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cE {
		goto r
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cF
	if cF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
r:
	if c == 0 {
		goto s
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cG {
		goto s
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cH
	if cH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if z == 0 {
		goto t
	}
	cI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cI {
		goto t
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cJ
	if cJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ba
	if Z == ba {
		goto aP
	}
	cK = 0
	ao = cK
	ap = ba
	aq = cK
	ar = 105
aQ:
	eg = *(*int32)(unsafe.Add(a, uint32(q)+92))
	aN = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = aw
	if aN == 0 {
		goto u
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eh {
		goto u
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ei
	if ei != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
u:
	if j == 0 {
		goto v
	}
	ej = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ej {
		goto v
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ek
	if ek != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	bC = 0
	if i == bC {
		t = ao
		u = ap
		v = bC
		w = aq
		x = ar
		goto f
	}
	el = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < el {
		t = ao
		u = ap
		v = bC
		w = aq
		x = ar
		goto f
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = em
	en = 0
	if em != 0 {
		t = ao
		u = ap
		v = en
		w = aq
		x = ar
		goto f
	}
	eo = ao
	ep = ap
	eq = en
	er = i
	es = aq
	et = ar
aR:
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
	t = eo
	u = ep
	v = eq
	w = es
	x = et
f:
	if u == 0 {
		bD = t
		bE = v
		bF = w
		bG = x
		goto af
	}
	eu = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eu {
		bD = t
		bE = v
		bF = w
		bG = x
		goto af
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ev
	if ev != 0 {
		B = v
		C = t
		D = w
		E = x
		goto g
	}
	ew = t
	ex = u
	ey = v
	ez = w
	eA = x
aS:
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
	bD = ew
	bE = ey
	bF = ez
	bG = eA
af:
	B = bE
	C = bD
	D = bF
	E = bG
g:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aO == 0 {
		goto w
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eB {
		goto w
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eC
	if eC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
w:
	if C == 0 {
		goto x
	}
	eD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eD {
		goto x
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eE
	if eE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
x:
	if D == 0 {
		goto y
	}
	eF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eF {
		goto y
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eG
	if eG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
y:
	if B == 0 {
		Q = E
		goto h
	}
	eH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eH {
		Q = E
		goto h
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eI
	if eI != 0 {
		Q = E
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	Q = E
h:
	eJ = m.G1
	Fn11851(m, eJ+74988, Q, eJ+1278)
	a = m.M
	p = 0
	goto c
aw:
	bT = m.Env.PyErr_Occurred(m)
	a = m.M
	if bT == 0 {
		goto aT
	}
	e2 = m.G20
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = m.Env.PyErr_GivenExceptionMatches(m, bT, e3)
	a = m.M
	if e4 == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aT:
	bU = Fn11858(m, aV)
	a = m.M
	if bU == 0 {
		goto e
	}
	y = bU
	goto X
ax:
	ax = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ax
	aW = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bV {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bV + 1
aU:
	bW = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bW {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bW + 1
aV:
	bX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bX {
		goto ag
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bY
	if bY != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ag:
	bZ = ax
	T = aW
	b0 = b + 64
	b1 = 2
	goto ay
az:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aA == 0 {
		goto e
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cd {
		goto e
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ce
	if ce != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	goto e
aI:
	V = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ch {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ch + 1
aW:
	K = *(*int32)(unsafe.Add(a, uint32(F)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	if K == 0 {
		c = V
		z = 0
		goto p
	}
	ci = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ci {
		c = V
		z = K
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ci + 1
	c = V
	z = K
	goto p
z:
	ao = F
	ap = c
	aq = bB
	ar = 106
	goto aQ
ah:
	bB = 0
	goto z
aJ:
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto aX
	}
	e9 = m.G20
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = m.Env.PyErr_GivenExceptionMatches(m, cl, fa)
	a = m.M
	if fb == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	cm = Fn11858(m, aX)
	a = m.M
	if cm == 0 {
		goto ah
	}
	g = cm
	goto Z
aK:
	cp = m.Env.PyErr_Occurred(m)
	a = m.M
	if cp == 0 {
		goto aY
	}
	fe = m.G20
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.Env.PyErr_GivenExceptionMatches(m, cp, ff)
	a = m.M
	if fg == 0 {
		bB = g
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	cq = Fn11858(m, aY)
	a = m.M
	if cq == 0 {
		bB = g
		goto z
	}
	e = cq
	goto aa
ab:
	fn = m.Env.PyErr_GivenExceptionMatches(m, c, g)
	a = m.M
	if fn != 0 {
		Z = aZ
		goto j
	}
	fo = m.Env.PyErr_GivenExceptionMatches(m, c, e)
	a = m.M
	Z = base.B2i32(fo == 0)
	goto j
aL:
	cv = 1
	if c == e {
		n = cv
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if a6 == 0 {
		goto aZ
	}
	cw = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	if 1 <= cw {
		goto a0
	}
	aB = 0
	goto q
aO:
	fk = m.G23
	if g == fk {
		n = Y
		goto a
	}
	a5 = c
a1:
	if a5 == 0 {
		goto a2
	}
	cu = *(*int32)(unsafe.Add(a, uint32(a5)+128))
	if cu != e {
		a5 = cu
		goto a1
	}
	n = Y
	goto a
aM:
	cs = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	if !(1 <= cs) {
		aB = 0
		goto q
	}
	a2 = a0 + 16
	a3 = cs + -1
a3:
	ct = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = base.B2i32(ct == g) | base.B2i32(ct == e)
	if a4 != 0 {
		n = a4
		goto a
	}
	if a3 != 0 {
		a2 = a2 + 4
		a3 = a3 + -1
		goto a3
	}
	n = a4
	goto a
a2:
	fl = m.G23
	aB = base.B2i32(e == fl)
	goto q
aZ:
	a9 = c
a4:
	if a9 == 0 {
		goto a5
	}
	cz = *(*int32)(unsafe.Add(a, uint32(a9)+128))
	if cz != e {
		a9 = cz
		goto a4
	}
	n = cv
	goto a
a0:
	a7 = a6 + 16
	a8 = cw + -1
a6:
	cx = *(*int32)(unsafe.Add(a, uint32(a7)))
	cy = base.B2i32(cx == e)
	if cx == e {
		n = cy
		goto a
	}
	if a8 != 0 {
		a7 = a7 + 4
		a8 = a8 + -1
		goto a6
	}
	n = cy
	goto a
a5:
	fm = m.G23
	n = base.B2i32(e == fm)
	goto a
aP:
	aD = *(*int32)(unsafe.Add(a, uint32(q)+88))
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = cL
	if aD == cL {
		goto A
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cM {
		goto A
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cN
	if cN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
A:
	cO = *(*int32)(unsafe.Add(a, uint32(q)+92))
	aE = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = aw
	if aE == 0 {
		goto B
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cP {
		goto B
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cQ
	if cQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
B:
	if j == 0 {
		goto C
	}
	cR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cR {
		goto C
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cS
	if cS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	if i == 0 {
		goto D
	}
	cT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cT {
		goto D
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cU
	if cU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	r = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fr = *(*int32)(unsafe.Add(a, uint32(r)+92))
	bb = fr
a7:
	J = *(*int32)(unsafe.Add(a, uint32(bb)))
	if J == 0 {
		goto a8
	}
	fs = m.G5
	if J != fs {
		goto a9
	}
a8:
	cV = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if cV != 0 {
		bb = cV
		goto a7
	}
	bc = 0
	aF = bc
	k = bc
	l = bc
ba:
	cY = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[112])))
	be = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[120])))
	fv = *(*int32)(unsafe.Add(a, uint32(be)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, fu, be, fv)
	a = m.M
	if aa == 0 {
		goto bb
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cZ {
		A = aa
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cZ + 1
	A = aa
ai:
	fz = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fA = m.G32
	if fz == fA {
		goto bc
	}
	L = 0
	ab = A
	c6 = -2147483647
	c7 = bK
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	fB = Fn11844(m, ab, c7, c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fB
	if L == 0 {
		goto E
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c8 {
		goto E
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = c9
	if c9 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
E:
	da = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < da {
		goto aj
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = db
	if db != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aj:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac == 0 {
		goto F
	}
	dc = *(*int32)(unsafe.Add(a, uint32(r)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = aF
	if aG == 0 {
		goto G
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dd {
		goto G
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = de
	if de != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
G:
	if l == 0 {
		goto H
	}
	df = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < df {
		goto H
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dg
	if dg != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	if k == 0 {
		p = ac
		goto c
	}
	dh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dh {
		p = ac
		goto c
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = di
	if di != 0 {
		p = ac
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	p = ac
	goto c
a9:
	cW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cW {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cW + 1
be:
	bd = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cX {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cX + 1
bf:
	ft = m.Env.PyException_GetTraceback(m, J)
	a = m.M
	aF = J
	k = ft
	l = bd
	goto ba
F:
	G = *(*int32)(unsafe.Add(a, uint32(r)+88))
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dj
	if G != 0 {
		goto bg
	}
	dk = 0
	s = dk
	d = dk
I:
	dn = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[112])))
	bh = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[114])))
	fD = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, fC, bh, fD)
	a = m.M
	if ae == 0 {
		goto bh
	}
	do = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < do {
		h = ae
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = do + 1
	h = ae
ak:
	dr = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[112])))
	bi = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[115])))
	fI = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, fH, bi, fI)
	a = m.M
	if af == 0 {
		goto bi
	}
	ds = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ds {
		f = af
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = ds + 1
	f = af
al:
	bj = 0
	if d == h {
		ah = bj
		goto k
	}
	if d == f {
		ah = bj
		goto k
	}
	fM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+84))
	if -1 < fN {
		goto am
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if fO&64 == 0 {
		goto am
	}
	if h == 0 {
		goto bj
	}
	ag = 1
	if d == h {
		o = ag
		goto b
	}
	if d == f {
		o = ag
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if bk != 0 {
		goto bk
	}
	bl = d
bl:
	if bl == 0 {
		goto bm
	}
	dv = *(*int32)(unsafe.Add(a, uint32(bl)+128))
	if dv != h {
		bl = dv
		goto bl
	}
	o = ag
b:
	aH = o
J:
	ah = base.B2i32(aH == 0)
k:
	dE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dE {
		goto an
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dF
	if dF != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
an:
	dG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dG {
		goto ao
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dH
	if dH != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ao:
	if G == 0 {
		goto ap
	}
	fU = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if fU == s {
		goto ap
	}
	fV = m.Env.PyException_SetTraceback(m, G, s)
	a = m.M
ap:
	aI = *(*int32)(unsafe.Add(a, uint32(r)+88))
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = G
	if aI == 0 {
		goto K
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dI {
		goto K
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dJ
	if dJ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
K:
	if d == 0 {
		goto L
	}
	dK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dK {
		goto L
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dL
	if dL != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
L:
	if s == 0 {
		goto M
	}
	dM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dM {
		goto M
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dN
	if dN != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
M:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bu
	if ah == bu {
		goto bn
	}
	dO = 0
	ak = dO
	al = bu
	am = dO
	an = 110
bo:
	d8 = *(*int32)(unsafe.Add(a, uint32(r)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = aF
	if aM == 0 {
		goto N
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d9 {
		goto N
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ea
	if ea != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
N:
	if l == 0 {
		goto O
	}
	eb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eb {
		goto O
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ec
	if ec != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
O:
	bA = 0
	if k == bA {
		t = ak
		u = al
		v = am
		w = bA
		x = an
		goto f
	}
	ed = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ed {
		t = ak
		u = al
		v = am
		w = bA
		x = an
		goto f
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ee
	ef = 0
	if ee != 0 {
		t = ak
		u = al
		v = am
		w = ef
		x = an
		goto f
	}
	eo = ak
	ep = al
	eq = am
	er = k
	es = ef
	et = an
	goto aR
bb:
	c0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c0 == 0 {
		goto bp
	}
	fw = m.G20
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = m.Env.PyErr_GivenExceptionMatches(m, c0, fx)
	a = m.M
	if fy == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bp:
	c1 = Fn11858(m, be)
	a = m.M
	if c1 == 0 {
		goto F
	}
	A = c1
	goto ai
bc:
	bf = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(A)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < c2 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = c2 + 1
bq:
	c3 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < c3 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = c3 + 1
br:
	c4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c4 {
		goto aq
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c5
	if c5 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aq:
	L = bg
	ab = bf
	c6 = 2
	c7 = b + 64
	goto bd
bg:
	N = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	dl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dl {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = dl + 1
bs:
	ad = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if ad == 0 {
		s = 0
		d = N
		goto I
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dm {
		s = ad
		d = N
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = dm + 1
	s = ad
	d = N
	goto I
P:
	ak = s
	al = G
	am = bz
	an = 111
	goto bo
ar:
	bz = 0
	goto P
bh:
	dp = m.Env.PyErr_Occurred(m)
	a = m.M
	if dp == 0 {
		goto bt
	}
	fE = m.G20
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_GivenExceptionMatches(m, dp, fF)
	a = m.M
	if fG == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bt:
	dq = Fn11858(m, bh)
	a = m.M
	if dq == 0 {
		goto ar
	}
	h = dq
	goto ak
bi:
	dt = m.Env.PyErr_Occurred(m)
	a = m.M
	if dt == 0 {
		goto bu
	}
	fJ = m.G20
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_GivenExceptionMatches(m, dt, fK)
	a = m.M
	if fL == 0 {
		bz = h
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bu:
	du = Fn11858(m, bi)
	a = m.M
	if du == 0 {
		bz = h
		goto P
	}
	f = du
	goto al
am:
	fS = m.Env.PyErr_GivenExceptionMatches(m, d, h)
	a = m.M
	if fS != 0 {
		ah = bj
		goto k
	}
	fT = m.Env.PyErr_GivenExceptionMatches(m, d, f)
	a = m.M
	ah = base.B2i32(fT == 0)
	goto k
bj:
	dz = 1
	if d == f {
		o = dz
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if bq == 0 {
		goto bv
	}
	dA = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	if 1 <= dA {
		goto bw
	}
	aH = 0
	goto J
bm:
	fP = m.G23
	if h == fP {
		o = ag
		goto b
	}
	bp = d
bx:
	if bp == 0 {
		goto by
	}
	dy = *(*int32)(unsafe.Add(a, uint32(bp)+128))
	if dy != f {
		bp = dy
		goto bx
	}
	o = ag
	goto b
bk:
	dw = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	if !(1 <= dw) {
		aH = 0
		goto J
	}
	bm = bk + 16
	bn = dw + -1
bz:
	dx = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = base.B2i32(dx == h) | base.B2i32(dx == f)
	if bo != 0 {
		o = bo
		goto b
	}
	if bn != 0 {
		bm = bm + 4
		bn = bn + -1
		goto bz
	}
	o = bo
	goto b
by:
	fQ = m.G23
	aH = base.B2i32(f == fQ)
	goto J
bv:
	bt = d
bA:
	if bt == 0 {
		goto bB
	}
	dD = *(*int32)(unsafe.Add(a, uint32(bt)+128))
	if dD != f {
		bt = dD
		goto bA
	}
	o = dz
	goto b
bw:
	br = bq + 16
	bs = dA + -1
bC:
	dB = *(*int32)(unsafe.Add(a, uint32(br)))
	dC = base.B2i32(dB == f)
	if dB == f {
		o = dC
		goto b
	}
	if bs != 0 {
		br = br + 4
		bs = bs + -1
		goto bC
	}
	o = dC
	goto b
bB:
	fR = m.G23
	o = base.B2i32(f == fR)
	goto b
bn:
	aJ = *(*int32)(unsafe.Add(a, uint32(r)+88))
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = dP
	if aJ == dP {
		goto Q
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dQ {
		goto Q
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dR
	if dR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
Q:
	dS = *(*int32)(unsafe.Add(a, uint32(r)+92))
	aK = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = aF
	if aK == 0 {
		goto R
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dT {
		goto R
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dU
	if dU != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
R:
	if l == 0 {
		goto S
	}
	dV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dV {
		goto S
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dW
	if dW != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
S:
	if k == 0 {
		goto T
	}
	dX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dX {
		goto T
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dY
	if dY != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
T:
	fW = m.G1
	aL = m.Env.PyObject_Repr(m, R)
	a = m.M
	if aL == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
		Q = 114
		goto h
	}
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[117])))
	fY = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	fZ = m.G33
	if fY != fZ {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aL
bE:
	bv = 114
	f0 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[121])))
	ai = Fn12039(m, b+76, f1)
	a = m.M
	if ai != 0 {
		goto bF
	}
	bw = 0
	B = bw
	C = bw
	D = bw
	E = bv
	goto g
bD:
	dZ = Fn12038(m, aL, fX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dZ
	if dZ != 0 {
		goto bE
	}
	Q = 114
	goto h
bF:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d0 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < d0 {
		goto as
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = d1
	if d1 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
as:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	f2 = m.G34
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	aj = Fn11844(m, f3, b+68, -2147483647)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < d2 {
		goto at
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = d3
	if d3 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
at:
	if aj == 0 {
		d4 = 0
		B = by
		C = d4
		D = d4
		E = bv
		goto g
	}
	O = 0
	Fn11885(m, aj, O, O, O)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < d5 {
		B = O
		C = O
		D = O
		E = bv
		goto g
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = d6
	d7 = 114
	P = 0
	if d6 != 0 {
		B = P
		C = P
		D = P
		E = d7
		goto g
	}
	ew = P
	ex = aj
	ey = P
	ez = P
	eA = d7
	goto aS
}
func Fn12189(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var dr, d, b, ds, dt, aU, du, dv, dw, dx, aV, ao, dy, aW, dz, dA int32
	var p, dB, aX, ap, dC, aY, dD, dE, u, aZ, aq, a0, a1, a2, a3, a4 int32
	var ar, a5, dF, a6, W, a7, a8, a9, ba, bb, dG, dH, dI, bc, as, dJ int32
	var bd, dK, dL, v, at, dM, be, bf, bg, bh, dN, dO, X, dP, dQ, O int32
	var au, bi, bj, dR, C, bk, bl, dS, dT, dU, dV, dW, bm, bn, bo, dX int32
	var av, bp, dY, dZ, Y, d0, d1, P, aw, bq, br, d2, bs, ax, d3, bt int32
	var d4, d5, w, d6, bu, bv, bw, ay, bx, by, d7, d8, d9, bz, bA, ea int32
	var eb, Z, ec, ed, Q, az, bB, bC, ee, bD, aA, ef, bE, eg, eh, x int32
	var bF, ei, bG, bH, bI, ej, bJ, aB, ek, bK, el, em, y, R, en, bL int32
	var bM, bN, eo, ep, eq, er, o, es, aC, bO, et, aa, eu, ev, ew, bP int32
	var q, bQ, ex, ey, bR, ez, eA, bS, bT, bU, bV, bW, S, D, E, bX int32
	var bY, bZ, b0, b1, b2, b3, b4, eB, eC, T, b5, b6, ab, aD, b7, b8 int32
	var eD, b9, aE, eE, ca, eF, eG, g, eH, eI, cb, cc, cd, eJ, aF, ac int32
	var ce, ad, eK, cf, aG, eL, cg, eM, eN, h, eO, eP, ch, ci, cj, eQ int32
	var ae, aH, ck, e, cl, eR, eS, F, aI, cm, cn, co, eT, eU, eV, eW int32
	var eX, eY, eZ, e0, cp, cq, e1, G, aJ, cr, cs, e2, ct, aK, e3, cu int32
	var e4, e5, i, e6, e7, cv, cw, cx, e8, af, aL, cy, f, cz, e9, fa int32
	var H, aM, cA, cB, cC, fb, fc, fd, fe, ff, fg, fh, fi, cD, cE, fj int32
	var I, z, cF, cG, fk, aN, cH, cI, fl, fm, cJ, fn, fo, fp, aO, fq int32
	var fr, cK, fs, cL, ft, fu, fv, fw, r, aP, J, fx, ag, cM, cN, j int32
	var U, cO, cP, fy, fz, fA, ah, cQ, cR, A, cS, B, aQ, cT, fB, cU int32
	var aR, cV, fC, cW, fD, fE, cX, cY, cZ, c0, c1, ai, c2, c3, aS, c4 int32
	var fF, c5, aj, c6, c7, c8, c9, da, db, dc, dd, de, df, V, ak, al int32
	var am, dg, dh, k, l, n, di, dj, s, t, K, L, dk, dl, c, aT int32
	var fG, dm, N, an int32
	var fH, fI, fJ float64
	var fK, fL, dn, do, fM, fN, dp, dq int64
	dr = m.G0
	d = dr - 32
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ds {
	case 0:
		goto V
	case 1:
		goto W
	case 2:
		goto X
	default:
		an = 0
	}
j:
	m.G0 = d + 32
	return an
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11862(m, l0)
	a = m.M
	an = N
	goto j
a:
	aT = 0
	fG = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if fG == aT {
		N = aT
		goto d
	}
	dm = m.G1
	Fn12059(m)
	a = m.M
	Fn11851(m, dm+18138, c, dm+1278)
	a = m.M
	N = aT
	goto d
g:
	dk = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dk {
		c = K
		goto a
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dl
	if dl != 0 {
		c = K
		goto a
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	c = K
	goto a
c:
	if t == 0 {
		c = s
		goto a
	}
	K = s
	L = t
	goto g
b:
	di = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < di {
		s = l
		t = n
		goto c
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dj
	if dj != 0 {
		s = l
		t = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	s = l
	t = n
	goto c
k:
	dg = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dg {
		goto t
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dh
	if dh != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
t:
	if ak == 0 {
		s = al
		t = am
		goto c
	}
	k = ak
	l = al
	n = am
	goto b
u:
	V = dd
	ak = 0
	al = de
	am = df
	goto k
h:
	cO = m.T0[U].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if cO != 0 {
		goto Y
	}
	cP = m.Env.PyErr_Occurred(m)
	a = m.M
	if cP == 0 {
		goto v
	}
	fy = m.G15
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = Fn11874(m, cP, fz)
	a = m.M
	if fA != 0 {
		goto Z
	}
	s = 970
	t = j
	goto c
i:
	d7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d9 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[124])))
	bz = Fn12121(m, d8, d9)
	a = m.M
	if 0 <= bz {
		goto aa
	}
	c = 958
	goto a
w:
	d2 = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[122])))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+32))
	d3 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(d3)+72))
	if bt == 0 {
		goto ab
	}
	d4 = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, ax, bs)
	a = m.M
	w = d4
ac:
	if w != 0 {
		goto ad
	}
	c = 956
	goto a
x:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bp
	dY = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dZ
	Y = 955
	d0 = m.G34
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	P = Fn11844(m, d1, d+20, -2147483647)
	a = m.M
	if P == bp {
		c = Y
		goto a
	}
	aw = 0
	Fn11885(m, P, aw, aw, aw)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bq {
		c = Y
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = br
	if br != 0 {
		c = Y
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	c = Y
	goto a
l:
	if av == 0 {
		goto w
	}
	goto x
X:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bo
	if l2 == bo {
		goto ae
	}
	dX = *(*int32)(unsafe.Add(a, uint32(b)+48))
	j = bn
	U = dX
	goto h
af:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dH = m.G5
	if dG == dH {
		goto i
	}
	dI = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[122])))
	as = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dJ = *(*int32)(unsafe.Add(a, uint32(as)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(dJ)+72))
	if bd == 0 {
		goto ag
	}
	dK = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, as, bc)
	a = m.M
	v = dK
ah:
	if v != 0 {
		goto ai
	}
	c = 952
	goto a
W:
	if l2 != 0 {
		goto aj
	}
	c = 948
	goto a
V:
	dt = m.G5
	if l2 == dt {
		goto ak
	}
	aU = 921
	if l2 == 0 {
		c = aU
		goto a
	}
	du = m.G1
	dv = m.G16
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	m.Env.PyErr_SetString(m, dw, du+38944)
	a = m.M
	c = aU
	goto a
ak:
	dx = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[122])))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dy = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(dy)+72))
	if aW == 0 {
		goto al
	}
	dz = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, ao, aV)
	a = m.M
	p = dz
am:
	if p != 0 {
		goto an
	}
	c = 947
	goto a
al:
	dA = m.Env.PyObject_GetAttr(m, ao, aV)
	a = m.M
	p = dA
	goto am
an:
	dB = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[123])))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dC = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(dC)+72))
	if aY == 0 {
		goto ao
	}
	dD = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, ap, aX)
	a = m.M
	u = dD
ap:
	aZ = 947
	aq = 0
	if u == aq {
		dd = p
		de = aZ
		df = aq
		goto u
	}
	a0 = Fn12080(m, p, u)
	a = m.M
	if a0 < 0 {
		V = p
		ak = u
		al = aZ
		am = aq
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a1 {
		goto y
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a2
	if a2 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
y:
	a3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a3 {
		goto z
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a4
	if a4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
z:
	if a0 == 0 {
		goto af
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+32))
	a5 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < a5 {
		a6 = ar
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = a5 + 1
	dF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	a6 = dF
aq:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if W == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a7 {
		goto m
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = a8
	if a8 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	an = a6
	goto j
ao:
	dE = m.Env.PyObject_GetAttr(m, ap, aX)
	a = m.M
	u = dE
	goto ap
aj:
	a9 = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ba {
		N = a9
		goto d
	}
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(bb))) = ba + 1
	N = bb
	goto d
ag:
	dL = m.Env.PyObject_GetAttr(m, as, bc)
	a = m.M
	v = dL
	goto ah
ai:
	at = 0
	dM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	be = Fn12069(m, dM, v)
	a = m.M
	if !(at <= be) {
		k = v
		l = 952
		n = at
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bf {
		goto A
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bg
	if bg != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	if be == 0 {
		goto ar
	}
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bh
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dO
	X = 953
	dP = m.G34
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	O = Fn11844(m, dQ, d+20, -2147483647)
	a = m.M
	if O == bh {
		c = X
		goto a
	}
	au = 0
	Fn11885(m, O, au, au, au)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bi {
		c = X
		goto a
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bj
	if bj != 0 {
		c = X
		goto a
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	c = X
	goto a
ar:
	dR = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bk = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[127])))
	if C == bk {
		goto w
	}
	bl = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dS = m.G27
	if bl != dS {
		goto as
	}
	dT = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if dT&-6 != 8 {
		goto x
	}
	dU = *(*int32)(unsafe.Add(a, uint32(C)+12))
	av = base.B2i32(dU != 1)
	goto l
as:
	dV = m.G25
	if bl == dV {
		fH = *(*float64)(unsafe.Add(a, uint32(C)+8))
		av = base.F64_ne(fH, float64(1))
		goto l
	}
	dW = m.Env.PyObject_RichCompare(m, C, bk, int32(3))
	a = m.M
	bm = Fn12066(m, dW)
	a = m.M
	if 0 <= bm {
		av = bm
		goto l
	}
	c = 954
	goto a
ae:
	s = 972
	t = bn
	goto c
ab:
	d5 = m.Env.PyObject_GetAttr(m, ax, bs)
	a = m.M
	w = d5
	goto ac
ad:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bu = Fn12084(m, d6, w)
	a = m.M
	if bu == 0 {
		k = w
		l = 956
		n = at
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bv {
		goto B
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bw
	if bw != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
B:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bu
	bx = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bx {
		goto i
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = by
	if by != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto i
aa:
	if bz == 0 {
		goto at
	}
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bA
	ea = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = eb
	Z = 959
	ec = m.G34
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	Q = Fn11844(m, ed, d+20, -2147483647)
	a = m.M
	if Q == bA {
		c = Z
		goto a
	}
	az = 0
	Fn11885(m, Q, az, az, az)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bB {
		c = Z
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bC
	if bC != 0 {
		c = Z
		goto a
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	c = Z
	goto a
at:
	ee = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[122])))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ef = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(ef)+72))
	if bE == 0 {
		goto au
	}
	eg = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, aA, bD)
	a = m.M
	x = eg
av:
	if x != 0 {
		goto aw
	}
	c = 960
	goto a
au:
	eh = m.Env.PyObject_GetAttr(m, aA, bD)
	a = m.M
	x = eh
	goto av
aw:
	bF = 0
	ei = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bG = Fn12079(m, x, ei, bF)
	a = m.M
	if bG == 0 {
		dd = x
		de = 960
		df = bF
		goto u
	}
	bH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bH {
		goto C
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bI
	if bI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bG
	ej = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[123])))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ek = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(ek)+72))
	if bK == 0 {
		goto ax
	}
	el = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, aB, bJ)
	a = m.M
	y = el
ay:
	if y != 0 {
		goto az
	}
	c = 962
	goto a
ax:
	em = m.Env.PyObject_GetAttr(m, aB, bJ)
	a = m.M
	y = em
	goto ay
az:
	R = 0
	en = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bL = Fn12082(m, en, y)
	a = m.M
	if !(R <= bL) {
		k = y
		l = 962
		n = R
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bM {
		goto D
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bN
	if bN != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
D:
	if bL == 0 {
		goto aA
	}
	eo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(b)+24))
	eq = Fn12164(m, ep)
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[129])))
	o = Fn12038(m, eq, er)
	a = m.M
	if o != 0 {
		goto aB
	}
	c = 965
	goto a
aA:
	eD = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[130])))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+32))
	eE = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(eE)+72))
	if ca == 0 {
		goto aC
	}
	eF = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, aE, b9)
	a = m.M
	g = eF
aD:
	if g != 0 {
		goto aE
	}
	c = 967
	goto a
aB:
	es = m.G1
	aC = 0
	bO = 965
	et = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aa = m.Env.PyObject_Str(m, et)
	a = m.M
	if aa == aC {
		D = bO
		E = aC
		goto E
	}
	eu = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[117])))
	ev = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ew = m.G33
	if ev == ew {
		q = aa
		goto aF
	}
	bP = Fn12038(m, aa, eu)
	a = m.M
	if bP == 0 {
		D = bO
		E = aC
		goto E
	}
	q = bP
aF:
	bQ = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ey
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	bR = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = q
	ez = *(*int32)(unsafe.Add(a, uint32(o)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bT = 25
	bU = 31
	bV = 2
	bW = 7
	S = Fn12081(m, d+16, 4, ez+eA+44, bS<<(uint(bT)%32)>>(uint(bU)%32)+int32(uint32(bS)>>(uint(bV)%32))&bW|(bR<<(uint(bT)%32)>>(uint(bU)%32)+int32(uint32(bR)>>(uint(bV)%32))&bW))
	a = m.M
	if S != 0 {
		goto aG
	}
	D = 964
	E = q
E:
	bX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bX {
		goto F
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bY
	if bY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	if E == 0 {
		c = D
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bZ {
		c = D
		goto a
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b0
	if b0 != 0 {
		c = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	c = D
	goto a
aG:
	b1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b1 {
		goto G
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b2
	if b2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	b3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b3 {
		goto H
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b4
	if b4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = S
	eB = m.G34
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	T = Fn11844(m, eC, d+12, -2147483647)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b5 {
		goto I
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b6
	if b6 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
I:
	ab = 963
	if T == 0 {
		c = ab
		goto a
	}
	aD = 0
	Fn11885(m, T, aD, aD, aD)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b7 {
		c = ab
		goto a
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b8
	if b8 != 0 {
		c = ab
		goto a
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	c = ab
	goto a
aC:
	eG = m.Env.PyObject_GetAttr(m, aE, b9)
	a = m.M
	g = eG
	goto aD
aE:
	eH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eI = m.G27
	if eH != eI {
		goto aH
	}
	cb = *(*int32)(unsafe.Add(a, uint32(g)))
	if cb <= 1073741823 {
		goto aI
	}
	ad = g
n:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad
	eK = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[133])))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+32))
	eL = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(eL)+72))
	if cg == 0 {
		goto aJ
	}
	eM = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, aG, cf)
	a = m.M
	h = eM
aK:
	if h != 0 {
		goto aL
	}
	c = 968
	goto a
J:
	if 1073741823 < aF {
		ad = ac
		goto n
	}
	ce = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ce
	if ce != 0 {
		ad = ac
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	ad = ac
	goto n
aH:
	cd = m.Env.PyNumber_Long(m, g)
	a = m.M
	if cd != 0 {
		goto aM
	}
	k = g
	l = 967
	n = R
	goto b
aI:
	cc = cb + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cc
	aF = cc
	ac = g
	goto J
aM:
	eJ = *(*int32)(unsafe.Add(a, uint32(g)))
	aF = eJ
	ac = cd
	goto J
aJ:
	eN = m.Env.PyObject_GetAttr(m, aG, cf)
	a = m.M
	h = eN
	goto aK
aL:
	eO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eP = m.G27
	if eO != eP {
		goto aN
	}
	ch = *(*int32)(unsafe.Add(a, uint32(h)))
	if ch <= 1073741823 {
		goto aO
	}
	e = h
o:
	cl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eR = m.G27
	eS = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[127])))
	if cl != eR {
		goto aP
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aI&1 == 0 {
		goto aQ
	}
	cm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cm {
		aJ = F
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = cm + 1
	aJ = F
K:
	cr = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cr {
		goto L
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cs
	if cs != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aJ
	e2 = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[134])))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+32))
	e3 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(e3)+72))
	if cu == 0 {
		goto aR
	}
	e4 = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, aK, ct)
	a = m.M
	i = e4
aS:
	if i != 0 {
		goto aT
	}
	c = 969
	goto a
M:
	if 1073741823 < aH {
		e = ae
		goto o
	}
	ck = aH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ck
	if ck != 0 {
		e = ae
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = ae
	goto o
aN:
	cj = m.Env.PyNumber_Long(m, h)
	a = m.M
	if cj != 0 {
		goto aU
	}
	K = 968
	L = h
	goto g
aO:
	ci = ch + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ci
	ae = h
	aH = ci
	goto M
aU:
	eQ = *(*int32)(unsafe.Add(a, uint32(h)))
	ae = cj
	aH = eQ
	goto M
e:
	if G != 0 {
		aJ = G
		goto K
	}
	k = e
	l = 968
	n = R
	goto b
aV:
	cp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if cn != 0 {
		goto aW
	}
	cq = cp
aX:
	e1 = m.Env.PyLong_FromLong(m, cq+1)
	a = m.M
	G = e1
	goto e
aP:
	eY = m.G25
	if cl != eY {
		goto aY
	}
	fI = *(*float64)(unsafe.Add(a, uint32(e)+8))
	eZ = m.Env.PyFloat_FromDouble(m, base.F64_add(fI, float64(1)))
	a = m.M
	G = eZ
	goto e
aQ:
	cn = aI & 2
	co = int32(uint32(aI) >> 3)
	if co == 1 {
		goto aV
	}
	if co != 2 {
		goto aZ
	}
	fK = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	fL = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	dn = fK<<30 | fL
	if cn != 0 {
		goto a0
	}
	do = dn
a1:
	eT = m.Env.PyLong_FromLongLong(m, do+1)
	a = m.M
	G = eT
	goto e
aZ:
	eU = m.G27
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+48))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = m.T0[eW].(func(*base.Module, int32, int32) int32)(m, e, F)
	a = m.M
	G = eX
	goto e
a0:
	do = 0 - dn
	goto a1
aY:
	e0 = m.Env.PyNumber_Add(m, e, F)
	a = m.M
	G = e0
	goto e
aW:
	cq = 0 - cp
	goto aX
aR:
	e5 = m.Env.PyObject_GetAttr(m, aK, ct)
	a = m.M
	i = e5
	goto aS
aT:
	e6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e7 = m.G27
	if e6 != e7 {
		goto a2
	}
	cv = *(*int32)(unsafe.Add(a, uint32(i)))
	if cv <= 1073741823 {
		goto a3
	}
	f = i
p:
	cz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e9 = m.G27
	fa = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[127])))
	if cz != e9 {
		goto a4
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aM&1 == 0 {
		goto a5
	}
	cA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cA {
		z = H
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = cA + 1
	z = H
N:
	cF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cF {
		goto O
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cG
	if cG != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	fk = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aN = m.Env.PyNumber_Rshift(m, z, fk)
	a = m.M
	if aN != 0 {
		goto a6
	}
	K = 969
	L = z
	goto g
P:
	if 1073741823 < aL {
		f = af
		goto p
	}
	cy = aL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cy
	if cy != 0 {
		f = af
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	f = af
	goto p
a2:
	cx = m.Env.PyNumber_Long(m, i)
	a = m.M
	if cx != 0 {
		goto a7
	}
	K = 969
	L = i
	goto g
a3:
	cw = cv + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = cw
	af = i
	aL = cw
	goto P
a7:
	e8 = *(*int32)(unsafe.Add(a, uint32(i)))
	af = cx
	aL = e8
	goto P
f:
	if I != 0 {
		z = I
		goto N
	}
	k = f
	l = 969
	n = R
	goto b
a8:
	cD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if cB != 0 {
		goto a9
	}
	cE = cD
ba:
	fj = m.Env.PyLong_FromLong(m, cE+1)
	a = m.M
	I = fj
	goto f
a4:
	fg = m.G25
	if cz != fg {
		goto bb
	}
	fJ = *(*float64)(unsafe.Add(a, uint32(f)+8))
	fh = m.Env.PyFloat_FromDouble(m, base.F64_add(fJ, float64(1)))
	a = m.M
	I = fh
	goto f
a5:
	cB = aM & 2
	cC = int32(uint32(aM) >> 3)
	if cC == 1 {
		goto a8
	}
	if cC != 2 {
		goto bc
	}
	fM = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	fN = int64(*(*uint32)(unsafe.Add(a, uint32(f)+12)))
	dp = fM<<30 | fN
	if cB != 0 {
		goto bd
	}
	dq = dp
be:
	fb = m.Env.PyLong_FromLongLong(m, dq+1)
	a = m.M
	I = fb
	goto f
bc:
	fc = m.G27
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+48))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = m.T0[fe].(func(*base.Module, int32, int32) int32)(m, f, H)
	a = m.M
	I = ff
	goto f
bd:
	dq = 0 - dp
	goto be
bb:
	fi = m.Env.PyNumber_Add(m, f, H)
	a = m.M
	I = fi
	goto f
a9:
	cE = 0 - cD
	goto ba
a6:
	cH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cH {
		goto Q
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cI
	if cI != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aN
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	fl = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aN
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = fm
	cJ = d + 16 | 4
	fn = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[135])))
	fp = m.G41
	aO = *(*int32)(unsafe.Add(a, uint32(fp)+4))
	if fo != aO {
		goto bf
	}
	cK = 24
bg:
	fs = m.G41
	cL = *(*int32)(unsafe.Add(a, uint32(fs+cK)))
	if cL == 0 {
		goto R
	}
	ft = m.G41
	fu = m.T0[cL].(func(*base.Module, int32, int32, int32, int32) int32)(m, ft, cJ, -2147483645, 0)
	a = m.M
	r = fu
bh:
	aP = 970
	if r == 0 {
		c = aP
		goto a
	}
	J = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if J != 0 {
		goto bi
	}
	k = r
	l = aP
	n = 0
	goto b
R:
	fv = m.G41
	fw = m.Env.PyObject_VectorcallDict(m, fv, cJ, int32(-2147483645), int32(0))
	a = m.M
	r = fw
	goto bh
bf:
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+85)))
	if fq&8 == 0 {
		goto R
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aO)+28))
	cK = fr
	goto bg
bi:
	fx = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(fx)+112))
	if ag == 0 {
		k = r
		l = aP
		n = J
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cM {
		j = J
		U = ag
		goto h
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cN
	if cN != 0 {
		j = J
		U = ag
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = J
	U = ag
	goto h
v:
	c8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c8 {
		goto S
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c9
	if c9 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
S:
	da = m.G5
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < db {
		N = da
		goto d
	}
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(dc))) = db + 1
	N = dc
	goto d
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
Y:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cO
	if ah == 0 {
		goto q
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cQ {
		goto q
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cR
	if cR != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
q:
	A = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cS {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cS + 1
bj:
	B = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if B == 0 {
		V = A
		ak = 0
		al = 971
		am = j
		goto k
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cT {
		cU = aQ
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cT + 1
	fB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cU = fB
bk:
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = cU
	aR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cV = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cV {
		cW = aR
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cV + 1
	fC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cW = fC
bl:
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = cW
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = B
	fD = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = A
	cX = m.Env.PyObject_VectorcallMethod(m, fE, d+16, int32(-2147483646), int32(0))
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cY {
		goto T
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cZ
	if cZ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
T:
	c0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c0 {
		goto U
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c1
	if c1 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
U:
	if cX == 0 {
		s = 971
		t = j
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cX
	if ai == 0 {
		goto r
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c2 {
		goto r
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c3
	if c3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
r:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < c4 {
		c5 = aS
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = c4 + 1
	fF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c5 = fF
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aj == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	c6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c6 {
		goto s
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c7
	if c7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	an = c5
	goto j
}
func Fn12211(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dG, b, a0, dH, aa, a1, ax, a2, ay, a3, dI, dJ, az, a4, aA, a5 int32
	var ab, dK, dL, dM, dN, dO, a6, aB, aC, a7, dP, a8, a9, aD, C, D int32
	var dQ, dR, dS, dT, ba, e, c, aE, dU, bb, dV, bc, dW, dX, y, bd int32
	var be, bf, bg, bh, aF, dY, dZ, bi, bj, d0, d1, bk, d2, bl, d3, bm int32
	var d4, d5, q, bn, bo, bp, bq, br, d6, d7, bs, K, bt, bu, bv, bw int32
	var r, d8, aG, z, d9, bx, aH, by, aI, bz, ea, h, A, i, bA, eb int32
	var ec, L, bB, bC, bD, bE, bF, bG, bH, bI, bJ, s, aJ, bK, E, bL int32
	var F, bM, p, f, bN, ed, aK, ee, N, bO, bP, ef, eg, eh, bQ, g int32
	var ei, ej, ek, el, bR, em, bS, aL, bT, aM, aN, bU, bV, aO, bW, en int32
	var O, bX, aP, aQ, bY, eo, bZ, aR, G, ep, eq, er, ac, aS, b0, aT int32
	var b1, es, b2, aU, b3, et, b4, P, aV, eu, ad, b5, b6, ev, ew, ae int32
	var b7, b8, b9, ca, cb, cc, aW, cd, ce, ex, ey, Q, cf, cg, af, ch int32
	var ci, cj, ag, ck, cl, cm, ah, cn, co, cp, ai, cq, cr, cs, ct, cu int32
	var cv, cw, cx, d, cy, cz, ez, aX, eA, R, cA, cB, eB, eC, eD, cC int32
	var aY, cD, t, cE, eE, eF, cF, S, cG, cH, cI, eG, eH, aj, ak, cJ int32
	var cK, cL, cM, T, cN, H, cO, j, cP, cQ, cR, cS, cT, cU, u, cV int32
	var cW, eI, cX, eJ, cY, eK, eL, B, cZ, eM, c0, c1, c2, c3, I, J int32
	var eN, c4, eO, c5, eP, eQ, o, c6, c7, c8, c9, eR, eS, eT, eU, U int32
	var da, db, dc, aZ, dd, al, de, df, dg, dh, di, dj, dk, k, l, n int32
	var dl, am, an, ao, ap, dm, dn, v, w, x, aq, do, dp, ar, dq, dr int32
	var ds, V, W, X, dt, du, dv, dw, as, dx, dy, at, dz, dA, Y, au int32
	var eV, eW, eX, av, dB, dC, aw, dD, dE, dF, Z int32
	var eY int64
	_, _, _ = dM, ew, eX
	dG = m.G0
	b = dG - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	a0 = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dH
	eY = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eY
	if l3 == 0 {
		goto K
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto h
	}
	if aa == 0 {
		goto K
	}
	a1 = l1 + l2<<2
	switch l2 {
	case 0:
		goto aj
	case 1:
		goto L
	case 2:
		goto ak
	default:
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 55291
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab + 29282
	dK = m.G16
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_Format(m, dL, ab+107209, b)
	a = m.M
i:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aw == 0 {
		goto m
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dD {
		goto m
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dE
	if dE != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
m:
	dF = m.G1
	Fn11851(m, dF+55273, 1153, dF+1278)
	a = m.M
	Z = 0
j:
	m.G0 = b + 96
	return Z
h:
	av = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if av == 0 {
		goto i
	}
	dB = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dB {
		goto i
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dC
	if dC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = au + 55291
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = au + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = au + 29282
	eV = m.G16
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = m.Env.PyErr_Format(m, eW, au+107209, b+32)
	a = m.M
	goto h
am:
	Y = C + 2
	goto d
an:
	Y = C + 3
	goto d
k:
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aE
	dU = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[139])))
	dV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if bc == aE {
		goto ao
	}
	dW = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, c, bb)
	a = m.M
	y = dW
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = y
	if y != 0 {
		goto aq
	}
	bd = 0
	v = bd
	w = bd
	x = 1162
c:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aq == 0 {
		goto n
	}
	do = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < do {
		goto n
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dp
	if dp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
n:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ar == 0 {
		goto o
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dq {
		goto o
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dr
	if dr != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
o:
	ds = m.G1
	Fn11851(m, ds+55273, x, ds+1278)
	a = m.M
	V = 0
	W = v
	X = w
ar:
	if X == 0 {
		goto p
	}
	dt = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dt {
		goto p
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = du
	if du != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
p:
	if W == 0 {
		goto q
	}
	dv = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dv {
		goto q
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dw
	if dw != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
q:
	as = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if as == 0 {
		goto r
	}
	dx = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dx {
		goto r
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dy
	if dy != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
r:
	at = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if at == 0 {
		Z = V
		goto j
	}
	dz = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dz {
		Z = V
		goto j
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dA
	if dA != 0 {
		Z = V
		goto j
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	Z = V
	goto j
M:
	a6 = (2 - l2) & 3
	if a6 == 0 {
		aD = l2
		goto as
	}
	aB = l2
	aC = b + 72 + l2<<2
	a7 = a6
at:
	dP = *(*int32)(unsafe.Add(a, uint32(aC)))
	if dP == 0 {
		Y = aB
		goto d
	}
	a8 = aB + 1
	a9 = a7 + -1
	if a9 != 0 {
		aB = a8
		aC = aC + 4
		a7 = a9
		goto at
	}
	aD = a8
as:
	if uint32(l2+1) < 3 {
		goto k
	}
	C = aD
	D = b + 72 + aD<<2
au:
	dQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if dQ == 0 {
		Y = C
		goto d
	}
	dR = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if dR != 0 {
		goto av
	}
	Y = C + 1
	goto d
aj:
	dN = m.G1
	dO = Fn12037(m, l3, a1, b+56, b+72, l2, aa, dN+55291)
	a = m.M
	if dO < 0 {
		goto h
	}
	goto M
K:
	if l2 != 2 {
		goto al
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a4 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a4 + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a5 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a5 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aA
	goto k
L:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a3 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a3 + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ay
	dI = m.G1
	dJ = Fn12037(m, l3, a1, b+56, b+72, l2, aa, dI+55291)
	a = m.M
	if dJ < 0 {
		goto h
	}
	if 1 < uint32(l2) {
		goto k
	}
	goto M
ak:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a2 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a2 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ax
	goto L
av:
	dS = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if dS == 0 {
		goto am
	}
	dT = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if dT == 0 {
		goto an
	}
	ba = C + 4
	if ba != 2 {
		C = ba
		D = D + 16
		goto au
	}
	goto k
ao:
	dX = m.Env.PyObject_GetAttr(m, c, bb)
	a = m.M
	y = dX
	goto ap
aq:
	be = 0
	bf = m.Env.PySequence_Contains(m, y, e)
	a = m.M
	if be <= bf {
		goto aA
	}
	k = be
	l = 0
	n = 1162
a:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if dl == 0 {
		v = k
		w = l
		x = n
		goto c
	}
	am = dl
	an = k
	ao = l
	ap = n
aB:
	dm = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dm {
		v = an
		w = ao
		x = ap
		goto c
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dn
	if dn != 0 {
		v = an
		w = ao
		x = ap
		goto c
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	v = an
	w = ao
	x = ap
	goto c
aA:
	bg = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bg {
		goto N
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bh
	if bh != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
N:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aF
	if bf != 0 {
		I = aF
		J = aF
		goto l
	}
	dY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(dY)+87)))
	if dZ&1 == 0 {
		goto aC
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bi {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bi + 1
aD:
	bj = 0
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[124])))
	bk = Fn12130(m, d1, e)
	a = m.M
	if bj <= bk {
		goto aE
	}
	k = bj
	l = e
	n = 1165
	goto a
s:
	dd = *(*int32)(unsafe.Add(a, uint32(r)+92))
	al = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = A
	if al == 0 {
		goto t
	}
	de = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < de {
		goto t
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = df
	if df != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
t:
	if h == 0 {
		goto u
	}
	dg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dg {
		goto u
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dh
	if dh != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	di = 0
	if i == di {
		goto v
	}
	dj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dj {
		goto v
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dk
	if dk != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	k = di
	l = 0
	n = aZ
	goto a
l:
	eN = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[139])))
	eO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(eO)+72))
	if c5 == 0 {
		goto aF
	}
	eP = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, c, c4)
	a = m.M
	o = eP
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = o
	if o != 0 {
		goto aH
	}
	v = I
	w = J
	x = 1177
	goto c
b:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cy
	cz = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[112])))
	aX = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[113])))
	eA = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, ez, aX, eA)
	a = m.M
	if R == cy {
		goto aI
	}
	cA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cA {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cA + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	t = R
aK:
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cE {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cE + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	eE = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	cF = 0
	S = m.Env.PyObject_VectorcallMethod(m, eF, b+56, int32(-2147483646), cF)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cG {
		goto O
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cH
	if cH != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	cI = 1175
	if S == 0 {
		k = cF
		l = d
		n = cI
		goto a
	}
	eG = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eH = m.G32
	if eG == eH {
		goto aM
	}
	T = t
	cN = b + 60
	H = 0
	cO = -2147483647
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	j = Fn11844(m, T, cN, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	if H == 0 {
		goto w
	}
	cP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cP {
		goto w
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cQ
	if cQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	cR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cR {
		goto P
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cS
	if cS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
P:
	cT = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cT {
		goto Q
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cU
	if cU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if j != 0 {
		goto aO
	}
	k = 0
	l = d
	n = cI
	goto a
aC:
	r = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, uint32(r)+92))
	aG = d8
aP:
	z = *(*int32)(unsafe.Add(a, uint32(aG)))
	if z == 0 {
		goto aQ
	}
	d9 = m.G5
	if z != d9 {
		goto aR
	}
aQ:
	bx = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if bx != 0 {
		aG = bx
		goto aP
	}
	aH = 0
	h = aH
	A = aH
	i = aH
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bA + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	eb = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	L = m.Env.PyObject_VectorcallMethod(m, ec, b+56, int32(-2147483646), int32(0))
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		goto R
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bC
	if bC != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	if L == 0 {
		goto aU
	}
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bD
	if h == bD {
		goto x
	}
	bE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bE {
		goto x
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bF
	if bF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	if A == 0 {
		goto y
	}
	bG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bG {
		goto y
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bH
	if bH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
y:
	if i == 0 {
		d = L
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bI {
		d = L
		goto b
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bJ
	if bJ == 0 {
		cx = L
		goto S
	}
	d = L
	goto b
aE:
	if bk == 0 {
		goto T
	}
	d2 = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[123])))
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(d3)+72))
	if bm == 0 {
		goto aV
	}
	d4 = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, c, bl)
	a = m.M
	q = d4
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	if q != 0 {
		goto aX
	}
	v = 0
	w = e
	x = 1165
	goto c
T:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = br + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	bs = 0
	K = m.Env.PyObject_VectorcallMethod(m, d7, b+56, int32(-2147483646), bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = K
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bt {
		goto U
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bu
	if bu != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if K != 0 {
		goto aZ
	}
	k = bs
	l = e
	n = 1166
	goto a
aV:
	d5 = m.Env.PyObject_GetAttr(m, c, bl)
	a = m.M
	q = d5
	goto aW
aX:
	bn = 0
	bo = Fn12083(m, e, q)
	a = m.M
	if !(bn <= bo) {
		am = q
		an = bn
		ao = e
		ap = 1165
		goto aB
	}
	bp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bp {
		goto V
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bq
	if bq != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if bo != 0 {
		d = e
		goto b
	}
	goto T
aZ:
	bv = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bv {
		goto W
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bw
	if bw != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	d = e
	goto b
aR:
	by = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < by {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = by + 1
a0:
	aI = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bz {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bz + 1
a1:
	ea = m.Env.PyException_GetTraceback(m, z)
	a = m.M
	h = aI
	A = z
	i = ea
	goto aS
S:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = cx
	goto b
aU:
	s = *(*int32)(unsafe.Add(a, uint32(r)+88))
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	if s != 0 {
		goto a2
	}
	bK = 0
	p = bK
	f = bK
z:
	bN = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[112])))
	aK = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[115])))
	ee = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, ed, aK, ee)
	a = m.M
	if N == 0 {
		goto a3
	}
	bO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bO {
		g = N
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bO + 1
	g = N
X:
	if f == g {
		ad = 1
		goto A
	}
	ei = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+84))
	if -1 < ej {
		goto B
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if ek&64 == 0 {
		goto B
	}
	el = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(el)+84))
	if -1 < bR {
		goto Y
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if em&64 == 0 {
		goto Y
	}
	bS = 1
	if f == g {
		O = bS
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if aL == 0 {
		goto a4
	}
	bT = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if 1 <= bT {
		goto a5
	}
	bX = 0
a6:
	ad = bX
A:
	b5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b5 {
		goto Z
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b6
	if b6 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Z:
	if s == 0 {
		goto aa
	}
	ev = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if ev == p {
		goto aa
	}
	ew = m.Env.PyException_SetTraceback(m, s, p)
	a = m.M
aa:
	ae = *(*int32)(unsafe.Add(a, uint32(r)+88))
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = s
	if ae == 0 {
		goto C
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b7 {
		goto C
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = b8
	if b8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
C:
	if f == 0 {
		goto D
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b9 {
		goto D
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ca
	if ca != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	if p == 0 {
		goto E
	}
	cb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cb {
		goto E
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cc
	if cc != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
E:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aW
	if ad != 0 {
		goto a7
	}
	aZ = 1170
	goto s
a2:
	E = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	bL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bL {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bL + 1
a8:
	F = *(*int32)(unsafe.Add(a, uint32(s)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	if F == 0 {
		p = 0
		f = E
		goto z
	}
	bM = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bM {
		p = F
		f = E
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bM + 1
	p = F
	f = E
	goto z
a3:
	bP = m.Env.PyErr_Occurred(m)
	a = m.M
	if bP == 0 {
		goto a9
	}
	ef = m.G20
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_GivenExceptionMatches(m, bP, eg)
	a = m.M
	if eh == 0 {
		goto ba
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a9:
	bQ = Fn11858(m, aK)
	a = m.M
	if bQ != 0 {
		g = bQ
		goto X
	}
ba:
	aZ = 1171
	goto s
B:
	eu = m.Env.PyErr_GivenExceptionMatches(m, f, g)
	a = m.M
	ad = eu
	goto A
Y:
	if bR&67108864 == 0 {
		goto B
	}
	aP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 <= aP {
		goto bb
	}
	aV = 0
ab:
	ad = aV
	goto A
e:
	bX = O
	goto a6
a4:
	aO = f
bc:
	if aO == 0 {
		goto bd
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aO)+128))
	if bW != g {
		aO = bW
		goto bc
	}
	O = bS
	goto e
a5:
	aM = aL + 16
	aN = bT + -1
be:
	bU = *(*int32)(unsafe.Add(a, uint32(aM)))
	bV = base.B2i32(bU == g)
	if bU == g {
		O = bV
		goto e
	}
	if aN != 0 {
		aM = aM + 4
		aN = aN + -1
		goto be
	}
	O = bV
	goto e
bd:
	en = m.G23
	O = base.B2i32(g == en)
	goto e
bb:
	aQ = g + 16
	bY = aP
bf:
	eo = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if f == eo {
		goto bg
	}
	bZ = bY + -1
	if bZ != 0 {
		aQ = aQ + 4
		bY = bZ
		goto bf
	}
	aR = 0
bh:
	G = *(*int32)(unsafe.Add(a, uint32(g+16+aR<<2)))
	ep = *(*int32)(unsafe.Add(a, uint32(G)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+84))
	if -1 < eq {
		goto f
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(G)+87)))
	if er&64 == 0 {
		goto f
	}
	ac = 1
	if f == G {
		P = ac
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if aS == 0 {
		goto bi
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	if b0 < 1 {
		goto f
	}
	aT = aS + 16
	b1 = b0
bj:
	es = *(*int32)(unsafe.Add(a, uint32(aT)))
	if es == G {
		P = ac
		goto g
	}
	b2 = b1 + -1
	if b2 == 0 {
		goto f
	}
	aT = aT + 4
	b1 = b2
	goto bj
bg:
	aV = 1
	goto ab
g:
	aV = P
	goto ab
bk:
	P = 0
	goto g
f:
	b4 = aR + 1
	if b4 != aP {
		aR = b4
		goto bh
	}
	goto bk
bi:
	aU = f
bl:
	if aU == 0 {
		goto bm
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aU)+128))
	if b3 != G {
		aU = b3
		goto bl
	}
	P = ac
	goto g
bm:
	et = m.G23
	if G == et {
		P = ac
		goto g
	}
	goto f
a7:
	cd = m.G1
	Fn11851(m, cd+55273, 1170, cd+1278)
	a = m.M
	Fn12050(m, r, b+84, b+88, b+92)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ce {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ce + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, ey, b+56, int32(-2147483646), int32(0))
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cf {
		goto ac
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cg
	if cg != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ac:
	if Q == 0 {
		aZ = 1174
		goto s
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if af == 0 {
		goto F
	}
	ch = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ch {
		goto F
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ci
	if ci != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
F:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cj
	ag = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ag == cj {
		goto G
	}
	ck = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ck {
		goto G
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cl
	if cl != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
G:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cm
	ah = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ah == cm {
		goto H
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cn {
		goto H
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = co
	if co != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
H:
	cp = *(*int32)(unsafe.Add(a, uint32(r)+92))
	ai = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = A
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cq
	if ai == cq {
		goto I
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cr {
		goto I
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cs
	if cs != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
I:
	if h == 0 {
		goto J
	}
	ct = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ct {
		goto J
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cu
	if cu != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	if i == 0 {
		d = Q
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cv {
		d = Q
		goto b
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cw
	if cw != 0 {
		d = Q
		goto b
	}
	cx = Q
	goto S
aI:
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB == 0 {
		goto ad
	}
	eB = m.G20
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_GivenExceptionMatches(m, cB, eC)
	a = m.M
	if eD != 0 {
		goto bo
	}
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cC
	cD = cC
bp:
	k = cD
	l = d
	n = 1175
	goto a
ad:
	aY = Fn11858(m, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aY
	if aY != 0 {
		t = aY
		goto aK
	}
	cD = 0
	goto bp
bo:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
aM:
	aj = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cJ {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cJ + 1
bq:
	cK = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cK {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cK + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	cL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cL {
		goto ae
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cM
	if cM != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ae:
	T = ak
	cN = b + 56
	H = aj
	cO = 2
	goto aN
aO:
	u = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
	if u == 0 {
		v = j
		w = d
		x = 1176
		goto c
	}
	cV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cV {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cV + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = j
	cW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cW {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cW + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = d
	eI = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[139])))
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(eJ)+72))
	if cY == 0 {
		goto bu
	}
	eK = m.T0[cY].(func(*base.Module, int32, int32) int32)(m, c, cX)
	a = m.M
	B = eK
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	cZ = 1176
	if B == 0 {
		k = j
		l = d
		n = cZ
		goto a
	}
	eM = m.Env.PyObject_SetItem(m, B, e, u)
	a = m.M
	if eM < 0 {
		k = j
		l = d
		n = cZ
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c0 {
		goto af
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c1
	if c1 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	c2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c2 {
		I = j
		J = d
		goto l
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c3
	if c3 != 0 {
		I = j
		J = d
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	I = j
	J = d
	goto l
bu:
	eL = m.Env.PyObject_GetAttr(m, c, cX)
	a = m.M
	B = eL
	goto bv
aF:
	eQ = m.Env.PyObject_GetAttr(m, c, c4)
	a = m.M
	o = eQ
	goto aG
aH:
	c6 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+52))
	c8 = *(*int32)(unsafe.Add(a, uint32(c6)+56))
	if c8 == 0 {
		goto ag
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	if c9 == 0 {
		goto ag
	}
	eR = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, o, e)
	a = m.M
	U = eR
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = U
	if U != 0 {
		goto bw
	}
	k = I
	l = J
	n = 1177
	goto a
ag:
	if c7 == 0 {
		goto bx
	}
	eS = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	if eS != 0 {
		eT = Fn12212(m, o, e)
		a = m.M
		U = eT
		goto ah
	}
bx:
	eU = Fn12213(m, o, e)
	a = m.M
	U = eU
	goto ah
bw:
	da = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < da {
		goto ai
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = db
	if db != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ai:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dc
	V = U
	W = I
	X = J
	goto ar
}
