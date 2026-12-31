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
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab + 29060
	dF = m.G16
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_Format(m, dG, ab+106516, b+64)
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
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw + 29060
	eX = m.G16
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = m.Env.PyErr_Format(m, eY, aw+106516, b+96)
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
	cL = 29060
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cK + cL
	eD = m.G34
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_Format(m, eE, cK+55638, b+48)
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
	ep = m.Env.PyErr_Format(m, eo, em+106600, b+16)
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
	ci = 29060
be:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ch + ci
	eq = m.G34
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = m.Env.PyErr_Format(m, er, ch+55638, b+32)
	a = m.M
	u = f
	v = aS
	w = cg
	goto e
bd:
	ci = 107136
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
	cL = 107136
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
	eU = m.Env.PyErr_Format(m, eT, eR+71579, b)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 86993
	dM = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ae
	}
	bf = p + 7696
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
	bh = p + 29060
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bh
	dN = m.G16
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_Format(m, dO, p+106516, b)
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
	Fn2071(m, bu+84808, 185, bu+2406)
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
	Fn2071(m, cG+84808, g, cG+2406)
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
	c1 = Fn2161(m, l3, l1+l2<<2, b+64, b+96, l2, ad, c0+86993)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 86993
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 107136
	dm = m.G16
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_Format(m, dn, F+106516, b+32)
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
	bf = p + 8377
	goto af
ag:
	bg = 1
	goto ah
ai:
	bh = p + 107136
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
func Fn2412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, bX, b, am, G, an, U, ao, V, ap, W, aq, X, bY, bZ, Y int32
	var ar, Z, as, aa, at, H, b0, b1, b2, ab, b3, b4, au, av, ac, ad int32
	var b5, ae, af, p, q, b6, b7, b8, b9, aw, ca, r, ax, e, cb, cc int32
	var c, ay, az, aA, cd, ce, cf, B, cg, ch, aB, aC, j, ci, cj, ck int32
	var aD, aE, aF, cl, cm, aG, cn, co, cp, d, aH, aI, cq, aJ, cr, aK int32
	var cs, ct, s, cu, cv, I, aL, aM, aN, aO, aP, aQ, aR, aS, cw, aT int32
	var cx, aU, cy, cz, t, aV, aW, aX, cA, aY, aZ, a0, cB, a1, cC, a2 int32
	var cD, cE, ag, k, cF, cG, cH, a3, a4, cI, a5, cJ, a6, cK, cL, l int32
	var cM, cN, cO, a7, a8, cP, a9, cQ, ba, cR, cS, u, bb, bc, cT, cU int32
	var g, bd, be, cV, cW, bf, cX, cY, cZ, n, bg, bh, c0, c1, bi, c2 int32
	var c3, c4, v, c5, c6, h, bj, bk, bl, bm, bn, bo, bp, c7, c8, bq int32
	var c9, da, db, dc, dd, de, df, br, bs, dg, dh, di, dj, bt, ah, J int32
	var K, L, bu, ai, bv, aj, ak, bw, w, x, bx, by, C, bz, bA, bB int32
	var bC, y, D, o, bD, bE, bF, bG, f, bH, z, A, bI, bJ, i, N int32
	var bK, bL, O, bM, bN, P, bO, bP, E, Q, dk, dl, dm, R, bQ, bR int32
	var S, bS, bT, T, bU, bV, bW, F int32
	var dn, do int64
	_, _, _ = b2, dc, dm
	al = 0
	bX = m.G0
	b = bX - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	am = m.G1
	dn = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = do
	if l3 == al {
		goto s
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto d
	}
	if G == 0 {
		goto s
	}
	an = l1 + l2<<2
	switch l2 {
	case 0:
		goto P
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H + 64873
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H + 29060
	b0 = m.G16
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, H+106516, b+16)
	a = m.M
e:
	S = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if S == 0 {
		goto l
	}
	bS = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bS {
		goto l
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bT
	if bT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
l:
	T = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if T == 0 {
		goto m
	}
	bU = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bU {
		goto m
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bV
	if bV != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
m:
	bW = m.G1
	Fn2266(m, bW+64599, 406, bW+777)
	a = m.M
	F = 0
f:
	m.G0 = b + 112
	return F
d:
	R = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if R == 0 {
		goto e
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bQ {
		goto e
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bR
	if bR != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q + 64873
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q + 29060
	dk = m.G16
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_Format(m, dl, Q+106516, b+48)
	a = m.M
	goto d
S:
	E = q + 2
	goto b
T:
	E = q + 3
	goto b
U:
	E = l2 + ad
	goto b
g:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+100))
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ax {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ax + 1
V:
	e = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ca
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	c = m.Env.PyObject_VectorcallMethod(m, cc, b+80, int32(-2147483646), int32(0))
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		goto v
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	if az != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	if c != 0 {
		goto W
	}
	aA = m.G1
	Fn2266(m, aA+64599, 408, aA+777)
	a = m.M
	i = 0
h:
	N = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if N == 0 {
		goto n
	}
	bK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bK {
		goto n
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bL
	if bL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
n:
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if O == 0 {
		goto o
	}
	bM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bM {
		goto o
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bN
	if bN != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
o:
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if P == 0 {
		F = i
		goto f
	}
	bO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bO {
		F = i
		goto f
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bP
	if bP != 0 {
		F = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	F = i
	goto f
w:
	au = 3
	av = l2 & au
	if av == au {
		af = l2
		goto X
	}
	ac = b + 96 + l2<<2
	ad = 0
Y:
	b5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if b5 == 0 {
		goto U
	}
	ae = ad + 1
	if av^ae != 3 {
		ac = ac + 4
		ad = ae
		goto Y
	}
	af = l2 + ae
X:
	if uint32(l2) < 3 {
		goto g
	}
	p = b + 96 + af<<2
	q = af
Z:
	b6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if b6 == 0 {
		E = q
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if b7 != 0 {
		goto aa
	}
	E = q + 1
	goto b
P:
	ab = 0
	b3 = m.G1
	b4 = Fn2356(m, l3, an, b+80, ab, b+96, l2, G, b3+64873, ab)
	a = m.M
	if b4 < ab {
		goto d
	}
	goto w
s:
	if l2 != 3 {
		goto R
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ar {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ar + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < as {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = as + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < at {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = at + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aa
	goto g
t:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aq {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aq + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = W
	X = 0
	bY = m.G1
	bZ = Fn2356(m, l3, an, b+80, X, b+96, l2, G, bY+64873, X)
	a = m.M
	if bZ < X {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto w
u:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ap {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ap + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = V
	goto t
Q:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ao {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ao + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	goto u
aa:
	b8 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if b8 == 0 {
		goto S
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if b9 == 0 {
		goto T
	}
	aw = q + 4
	if aw != 3 {
		p = p + 16
		q = aw
		goto Z
	}
	goto g
W:
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[30])))
	cf = m.Env.PyObject_SetItem(m, e, ce, c)
	a = m.M
	if 0 <= cf {
		goto ah
	}
	y = 0
	D = 408
	o = c
i:
	bD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bD {
		goto x
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bE
	if bE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	bF = m.G1
	Fn2266(m, bF+64599, D, bF+777)
	a = m.M
	bG = 0
	if y != 0 {
		z = y
		A = bG
		goto j
	}
	i = bG
	goto h
j:
	bI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bI {
		i = A
		goto h
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bJ
	if bJ != 0 {
		i = A
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	i = A
	goto h
y:
	z = c
	A = 0
	goto j
a:
	bH = m.G1
	Fn2266(m, bH+64599, f, bH+777)
	a = m.M
	goto y
ah:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
	if B == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	cg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ch = m.G33
	if cg != ch {
		goto ai
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		j = c
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aB + 1
	j = c
z:
	ci = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[31])))
	ck = m.Env.PyObject_SetItem(m, e, cj, j)
	a = m.M
	if 0 <= ck {
		goto aj
	}
	y = c
	D = 409
	o = j
	goto i
ai:
	aC = m.Env.PyObject_Str(m, c)
	a = m.M
	if aC != 0 {
		j = aC
		goto z
	}
	f = 409
	goto a
aj:
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aD {
		goto A
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aE
	if aE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cl = m.G9
	cm = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[32])))
	if aF == cl {
		goto ak
	}
	cn = m.G10
	if aF != cn {
		goto al
	}
ak:
	co = Fn2392(m, e, aG)
	a = m.M
	d = co
am:
	aH = 410
	if d == 0 {
		f = aH
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aI + 1
an:
	cq = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[33])))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if aK == 0 {
		goto ao
	}
	cs = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, c, aJ)
	a = m.M
	s = cs
ap:
	if s == 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	I = m.Env.PyObject_VectorcallMethod(m, cv, b+80, int32(-2147483646), int32(0))
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		goto B
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	if aM != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aN {
		goto C
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aO
	if aO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto D
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	if I == 0 {
		f = aH
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aR {
		goto E
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aS
	if aS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
E:
	cw = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[35])))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if aU == 0 {
		goto ar
	}
	cy = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, c, aT)
	a = m.M
	t = cy
as:
	aV = 411
	if t == 0 {
		f = aV
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aW {
		goto F
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aX
	if aX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	cA = m.G5
	if t != cA {
		goto at
	}
	aY = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < aZ {
		k = aY
		goto G
	}
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a0))) = aZ + 1
	k = a0
G:
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[36])))
	cH = m.Env.PyObject_SetItem(m, e, cG, k)
	a = m.M
	if 0 <= cH {
		goto au
	}
	y = c
	D = 411
	o = k
	goto i
al:
	cp = m.Env.PyObject_GetItem(m, e, aG)
	a = m.M
	d = cp
	goto am
ao:
	ct = m.Env.PyObject_GetAttr(m, c, aJ)
	a = m.M
	s = ct
	goto ap
H:
	y = c
	D = 414
	o = h
	goto i
k:
	bA = m.G5
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < bB {
		z = c
		A = bA
		goto j
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = bB + 1
	z = c
	A = bC
	goto j
c:
	bz = m.G1
	Fn2266(m, bz+64599, C, bz+777)
	a = m.M
	goto y
q:
	if w == 0 {
		C = x
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bx {
		C = x
		goto c
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = by
	if by != 0 {
		C = x
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	C = x
	goto c
I:
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bw
	if bw != 0 {
		w = aj
		x = ak
		goto q
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	w = aj
	x = ak
	goto q
r:
	bu = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bu {
		w = K
		x = L
		goto q
	}
	ai = J
	bv = bu
	aj = K
	ak = L
	goto I
aq:
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bt {
		C = 410
		goto c
	}
	ah = bt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah == 0 {
		goto av
	}
	ai = d
	bv = ah
	aj = 0
	ak = 410
	goto I
ar:
	cz = m.Env.PyObject_GetAttr(m, c, aT)
	a = m.M
	t = cz
	goto as
at:
	cB = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[36])))
	cC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cC)+72))
	if a2 == 0 {
		goto aw
	}
	cD = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, c, a1)
	a = m.M
	ag = cD
ax:
	if ag == 0 {
		f = aV
		goto a
	}
	k = ag
	goto G
aw:
	cE = m.Env.PyObject_GetAttr(m, c, a1)
	a = m.M
	ag = cE
	goto ax
au:
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a3 {
		goto J
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a4
	if a4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
J:
	cI = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[35])))
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	if a6 == 0 {
		goto ay
	}
	cK = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, c, a5)
	a = m.M
	l = cK
az:
	if l != 0 {
		goto aA
	}
	f = 412
	goto a
ay:
	cL = m.Env.PyObject_GetAttr(m, c, a5)
	a = m.M
	l = cL
	goto az
aA:
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[35])))
	cO = m.Env.PyObject_SetItem(m, e, cN, l)
	a = m.M
	if !(0 <= cO) {
		y = c
		D = 412
		o = l
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a7 {
		goto K
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a8
	if a8 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	cP = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[35])))
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cQ)+72))
	if ba == 0 {
		goto aB
	}
	cR = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, c, a9)
	a = m.M
	u = cR
aC:
	if u != 0 {
		goto aD
	}
	f = 413
	goto a
aB:
	cS = m.Env.PyObject_GetAttr(m, c, a9)
	a = m.M
	u = cS
	goto aC
aD:
	bb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bb {
		goto L
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bc
	if bc != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
L:
	cT = m.G5
	if u == cT {
		goto aE
	}
	cU = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[37])))
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bd {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bd + 1
aF:
	be = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cV = m.G9
	cW = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[36])))
	if be == cV {
		goto aG
	}
	cX = m.G10
	if be != cX {
		goto aH
	}
aG:
	cY = Fn2392(m, e, bf)
	a = m.M
	n = cY
aI:
	bg = 414
	if n != 0 {
		goto aJ
	}
	J = g
	K = 0
	L = bg
	goto r
aE:
	dg = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[38])))
	di = m.G5
	dj = m.Env.PyObject_SetItem(m, e, dh, di)
	a = m.M
	if 0 <= dj {
		goto k
	}
	f = 416
	goto a
aH:
	cZ = m.Env.PyObject_GetItem(m, e, bf)
	a = m.M
	n = cZ
	goto aI
aJ:
	bh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c0 = m.G9
	c1 = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[35])))
	if bh == c0 {
		goto aK
	}
	c2 = m.G10
	if bh != c2 {
		goto aL
	}
aK:
	c3 = Fn2392(m, e, bi)
	a = m.M
	v = c3
aM:
	if v == 0 {
		J = g
		K = n
		L = bg
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	h = m.Env.PyObject_VectorcallMethod(m, c6, b+80, int32(-2147483645), int32(0))
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bj {
		goto M
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bk
	if bk != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
M:
	bl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bl {
		goto N
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bm
	if bm != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
N:
	bn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bn {
		goto O
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bo
	if bo != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
O:
	if h != 0 {
		goto aN
	}
	f = 414
	goto a
aL:
	c4 = m.Env.PyObject_GetItem(m, e, bi)
	a = m.M
	v = c4
	goto aM
aN:
	bp = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c7 = m.G33
	if bp == c7 {
		goto aO
	}
	c8 = m.G5
	if h != c8 {
		bq = m.G1
		c9 = *(*int32)(unsafe.Add(a, uint32(bp)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = bq + 29334
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = c9
		da = m.G16
		db = *(*int32)(unsafe.Add(a, uint32(da)))
		dc = m.Env.PyErr_Format(m, db, bq+28825, b)
		a = m.M
		goto H
	}
aO:
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[38])))
	df = m.Env.PyObject_SetItem(m, e, de, h)
	a = m.M
	if df < 0 {
		goto H
	}
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < br {
		goto k
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bs
	if bs != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto k
av:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	J = d
	K = 0
	L = 410
	goto r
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
	fe = *(*int64)(unsafe.Add(a, uint32(dK)+uint32(_consts[40])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 48931
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq + 107136
	dS = m.G16
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, aq+106516, b)
	a = m.M
c:
	dH = m.G1
	Fn3396(m, dH+48908, 156, dH+2957)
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
	Fn3396(m, dA+48908, d, dA+2957)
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
	dQ = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[41])))
	aH = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[42])))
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
	dM = Fn3498(m, l3, l1+l2<<2, b+56, b+52, l2, aF, dL+48931)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao + 48931
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao + 107136
	dN = m.G16
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_Format(m, dO, ao+106516, b+32)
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
	d0 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[41])))
	aK = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[43])))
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
	ec = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[41])))
	aQ = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[44])))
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
	eG = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[41])))
	a3 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[45])))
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
	d6 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[41])))
	aN = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[46])))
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
	ev = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[41])))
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
	eR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[41])))
	a7 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[44])))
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
	ad = *(*int32)(unsafe.Add(a, uint32(c6+934708+c7<<2)+832))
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
	e2 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[50])))
	e3 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[51])))
	e4 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[52])))
	e5 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[53])))
	e6 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[54])))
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
	m.Env.PyErr_SetString(m, fb, e9+58079)
	a = m.M
	goto I
y:
	ax = 166
	di = m.G1
	Fn3396(m, di+35467, ax, di+2957)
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
	fe = *(*int64)(unsafe.Add(a, uint32(dK)+uint32(_consts[40])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 48983
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq + 107136
	dS = m.G16
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, aq+106516, b)
	a = m.M
c:
	dH = m.G1
	Fn3396(m, dH+48960, 171, dH+2957)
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
	Fn3396(m, dA+48960, d, dA+2957)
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
	dQ = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[41])))
	aH = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[42])))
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
	dM = Fn3498(m, l3, l1+l2<<2, b+56, b+52, l2, aF, dL+48983)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao + 48983
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao + 107136
	dN = m.G16
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_Format(m, dO, ao+106516, b+32)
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
	d0 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[41])))
	aK = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[43])))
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
	ec = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[41])))
	aQ = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[44])))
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
	eG = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[41])))
	a3 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[45])))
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
	d6 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[41])))
	aN = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[46])))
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
	ev = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[41])))
	a0 = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[55])))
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
	eR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[41])))
	a7 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[44])))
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
	aw = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[56])))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[57])))
	if c5 < 1 {
		goto am
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	if eY != 16 {
		goto am
	}
	c6 = m.G1
	c7 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[57]))) = c7
	ad = *(*int32)(unsafe.Add(a, uint32(c6+934708+c7<<2)+868))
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
	e2 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[50])))
	e3 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[58])))
	e4 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[52])))
	e5 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[59])))
	e6 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[54])))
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
	m.Env.PyErr_SetString(m, fb, e9+58079)
	a = m.M
	goto I
y:
	ax = 181
	di = m.G1
	Fn3396(m, di+35527, ax, di+2957)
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
func Fn5485(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var T, dV, b, c, dW, dX, a8, dY, dZ, d0, a9, d1, aB, d2, U, ba int32
	var bb, d3, d4, d5, aC, aD, aE, bc, bd, be, bf, bg, d6, d7, bh, d8 int32
	var aF, aG, aH, bi, bj, bk, t, d9, ea, ag, aI, bl, bm, bn, bo, I int32
	var V, bp, bq, br, y, bs, bt, bu, bv, bw, aJ, eb, bx, by, z, ec int32
	var bz, bA, bB, u, ed, bC, bD, A, bE, bF, bG, ah, ee, bH, B, ef int32
	var ai, aK, bI, bJ, bK, bL, J, W, bM, bN, bO, K, bP, bQ, bR, bS int32
	var bT, bU, bV, bW, eg, eh, aj, bX, bY, aL, X, l, bZ, b0, ei, aM int32
	var C, ej, b1, aN, b2, aO, b3, ek, o, p, q, b4, el, b5, aP, em int32
	var b6, en, eo, v, ak, ep, eq, er, al, b7, D, b8, es, et, eu, L int32
	var b9, ca, cb, cc, cd, ce, cf, aQ, cg, ch, Y, Z, aa, ab, ci, cj int32
	var ck, cl, cm, cn, am, co, cp, cq, i, j, f, k, E, cr, ev, ew int32
	var ex, N, ey, cs, ez, eA, eB, ct, eC, eD, eE, eF, F, cu, cv, cw int32
	var cx, cy, cz, cA, eG, cB, eH, cC, eI, eJ, n, w, ac, O, x, eK int32
	var eL, eM, eN, eO, aR, cD, cE, eP, eQ, eR, eS, aS, r, P, s, cF int32
	var an, cG, cH, cI, cJ, ao, cK, cL, ap, cM, cN, cO, aq, cP, cQ, cR int32
	var ar, cS, cT, cU, as, cV, cW, cX, cY, cZ, c0, c1, c2, c3, e, eT int32
	var c4, eU, c5, eV, eW, eX, c6, eY, eZ, e0, e1, G, c7, c8, c9, da int32
	var db, dc, dd, e2, at, de, df, aT, aU, dg, dh, di, e3, e4, e5, H int32
	var aV, dj, dk, e6, e7, d, au, dl, dm, av, dn, do, aw, dp, dq, e8 int32
	var dr, ds, e9, g, fa, h, fb, fc, fd, fe, dt, ff, du, aW, dv, aX int32
	var aY, dw, dx, aZ, dy, fg, ad, dz, a0, a1, dA, fh, dB, a2, Q, fi int32
	var fj, fk, ax, a3, dC, a4, dD, fl, dE, a5, dF, fm, dG, ae, a6, fn int32
	var a7, ay, dH, dI, az, dJ, dK, dL, fo, fp, R, af, dM, dN, fq, fr int32
	var dO, dP, dQ, dR, S, fs, dS, dT int32
	var dU, aA, ft int64
	T = 0
	dV = m.G0
	b = dV - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = T
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dW {
	case 0:
		goto an
	case 1:
		goto ao
	case 2:
		goto ap
	case 3:
		goto aq
	case 4:
		goto ar
	default:
		dS = b
		dT = T
	}
as:
	m.G0 = dS + 64
	return dT
f:
	fs = *(*int32)(unsafe.Add(a, uint32(S)+52))
	dS = S
	dT = fs
	goto as
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5400(m, l0)
	a = m.M
	S = b
	goto f
a:
	au = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if au == 0 {
		goto m
	}
	dl = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dl {
		goto m
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dm
	if dm != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
m:
	av = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if av == 0 {
		goto n
	}
	dn = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dn {
		goto n
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = do
	if do != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
n:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aw == 0 {
		goto o
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dp {
		goto o
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dq
	if dq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
o:
	e8 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if e8 == 0 {
		goto l
	}
	dr = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+88))
	if ds != 0 {
		goto at
	}
	g = 0
au:
	fa = m.G15
	h = *(*int32)(unsafe.Add(a, uint32(fa)))
	if g == h {
		goto av
	}
	fb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+84))
	if -1 < fc {
		goto p
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if fd&64 == 0 {
		goto p
	}
	fe = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(fe)+84))
	if -1 < dt {
		goto I
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ff&64 == 0 {
		goto I
	}
	du = 1
	if g == h {
		ad = du
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if aW == 0 {
		goto aw
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	if 1 <= dv {
		goto ax
	}
	dz = 0
ay:
	a7 = dz
J:
	if a7 == 0 {
		goto d
	}
av:
	Fn5487(m, dr, b+16, b+60, b+56)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ay == 0 {
		goto q
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dH {
		goto q
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dI
	if dI != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
q:
	az = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if az == 0 {
		goto r
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dJ {
		goto r
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dK
	if dK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
r:
	dL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = dL + 49121
	fo = m.G6
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	R = m.Env.PyObject_CallFunction(m, fp, dL+29060, b)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if R != 0 {
		goto az
	}
	if af == 0 {
		goto d
	}
	dM = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dM {
		goto d
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dN
	if dN == 0 {
		dQ = af
		goto K
	}
d:
	dR = m.G1
	Fn5391(m, dR+94624, d, dR+2585)
	a = m.M
	goto l
aA:
	e6 = m.G4
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	m.Env.PyErr_SetObject(m, e7, by)
	a = m.M
	d = aJ
	goto a
h:
	aV = 16
	dj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dj {
		d = aV
		goto a
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dk
	if dk != 0 {
		d = aV
		goto a
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	d = aV
	goto a
aB:
	e4 = m.G4
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	m.Env.PyErr_SetObject(m, e5, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	H = u
	goto h
i:
	dh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < di {
		goto l
	}
	e3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e3))) = di + 1
	goto l
L:
	if 1073741823 < aU {
		goto i
	}
	dg = aU + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dg
	if dg != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	goto i
b:
	if e == 0 {
		goto i
	}
	eT = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[60])))
	eU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(eU)+64))
	if c5 != 0 {
		goto aC
	}
	eV = m.Env.PyObject_Call(m, e, c4, int32(0))
	a = m.M
	G = eV
M:
	c7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c7 {
		goto N
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c8
	if c8 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
N:
	c9 = 16
	if G == 0 {
		d = c9
		goto a
	}
	da = Fn5486(m, l0, G, b+52)
	a = m.M
	db = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < db {
		goto O
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dc
	if dc != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
O:
	if da == 1 {
		goto aD
	}
	if da != 0 {
		d = c9
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	e2 = *(*int32)(unsafe.Add(a, uint32(dd)))
	aT = dd
	aU = e2
	goto L
P:
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
	e = c2
	goto b
aE:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ap == 0 {
		goto s
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cM {
		goto s
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cN
	if cN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
s:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cO
	aq = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aq == cO {
		goto t
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cP {
		goto t
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cQ
	if cQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
t:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cR
	ar = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ar == cR {
		goto u
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cS {
		goto u
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cT
	if cT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
u:
	cU = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	as = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = ac
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cV
	if as == cV {
		goto v
	}
	cW = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cW {
		goto v
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cX
	if cX != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
v:
	if w == 0 {
		goto w
	}
	cY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cY {
		goto w
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cZ
	if cZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
w:
	if x == 0 {
		e = O
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c0 {
		e = O
		goto b
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c1
	if c1 != 0 {
		e = O
		goto b
	}
	c2 = O
	c3 = x
	goto P
e:
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	an = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = P
	if an == 0 {
		goto x
	}
	cG = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cG {
		goto x
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cH
	if cH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
x:
	if r == 0 {
		goto y
	}
	cI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cI {
		goto y
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cJ
	if cJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	ao = 16
	if s == 0 {
		d = ao
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cK {
		d = ao
		goto a
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cL
	if cL != 0 {
		d = ao
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	d = ao
	goto a
z:
	eK = m.G26
	if n == eK {
		goto Q
	}
	eL = m.G14
	if n == eL {
		goto Q
	}
	eM = m.G5
	if n != eM {
		goto aF
	}
Q:
	eN = m.G26
	aR = base.B2i32(n == eN)
aG:
	cD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cD {
		goto R
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cE
	if cE != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	if aR < 0 {
		r = w
		P = ac
		s = x
		goto e
	}
	if aR != 0 {
		goto aE
	}
	eP = m.Env.PyThreadState_Get(m)
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+48))
	eS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn5417(m, eP, eQ, eR, eS)
	a = m.M
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aS
	r = w
	P = ac
	s = x
	goto e
c:
	cr = m.G1
	Fn5391(m, cr+94399, E, cr+2585)
	a = m.M
	Fn5487(m, l1, b+40, b+48, b+44)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ex
	N = m.Env.PyTuple_FromArray(m, b+16, int32(3))
	a = m.M
	if N == 0 {
		r = i
		P = j
		s = k
		goto e
	}
	ey = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(ey)+64))
	if cs != 0 {
		goto aH
	}
	ez = m.Env.PyObject_Call(m, f, N, int32(0))
	a = m.M
	F = ez
S:
	cu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cu {
		goto T
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cv
	if cv != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
T:
	cw = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cw {
		goto U
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cx
	if cx != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
U:
	if F == 0 {
		r = i
		P = j
		s = k
		goto e
	}
	cy = Fn5486(m, l0, F, b+52)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cz {
		goto V
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cA
	if cA != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
V:
	if cy == 1 {
		goto aI
	}
	if cy != 0 {
		r = i
		P = j
		s = k
		goto e
	}
	eG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cB
	n = eG
	w = i
	ac = j
	O = cB
	x = k
	goto z
aJ:
	if 1073741823 < al {
		i = o
		j = p
		f = l
		k = q
		E = ak
		goto c
	}
	cq = al + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cq
	if cq != 0 {
		i = o
		j = p
		f = l
		k = q
		E = ak
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	i = o
	j = p
	f = l
	k = q
	E = ak
	goto c
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if am == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	co = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < co {
		goto A
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cp
	if cp != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	S = b
	goto f
W:
	if Y == 0 {
		goto B
	}
	ci = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ci {
		goto B
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cj
	if cj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
B:
	if Z == 0 {
		goto C
	}
	ck = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ck {
		goto C
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cl
	if cl != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
C:
	if ab == 0 {
		e = aa
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cm {
		e = aa
		goto b
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cn
	if cn == 0 {
		c2 = aa
		c3 = ab
		goto P
	}
	e = aa
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bZ {
		goto X
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b0
	if b0 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	ei = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aM = ei
aL:
	C = *(*int32)(unsafe.Add(a, uint32(aM)))
	if C == 0 {
		goto aM
	}
	ej = m.G5
	if C != ej {
		goto aN
	}
aM:
	b1 = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	if b1 != 0 {
		aM = b1
		goto aL
	}
	aN = 0
	o = aN
	p = aN
	q = aN
aO:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aL
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b4
	el = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[61])))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	em = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(em)+72))
	if b6 == b4 {
		goto aP
	}
	en = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, aP, b5)
	a = m.M
	v = en
aQ:
	ak = 17
	if v == 0 {
		i = o
		j = p
		f = l
		k = q
		E = ak
		goto c
	}
	ep = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	er = m.Env.PyObject_SetItem(m, ep, v, eq)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	if er < 0 {
		goto aJ
	}
	if 1073741823 < al {
		goto Y
	}
	b7 = al + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b7
	if b7 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Y:
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D
	b8 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b8 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = b8 + 1
aR:
	ft = *(*int64)(unsafe.Add(a, uint32(c)+8))
	es = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = base.I64_rotl(ft, int64(32))
	et = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	L = m.Env.PyObject_VectorcallMethod(m, eu, b+16, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = L
	b9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b9 {
		goto Z
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ca
	if ca != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Z:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cb
	cc = 18
	if L == cb {
		i = o
		j = p
		f = l
		k = q
		E = cc
		goto c
	}
	cd = Fn5486(m, l0, L, b+52)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ce {
		goto aa
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cf
	if cf != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if cd == 1 {
		goto aK
	}
	if cd != 0 {
		i = o
		j = p
		f = l
		k = q
		E = cc
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cg = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cg {
		goto ab
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ch
	if ch != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	Y = o
	Z = p
	aa = l
	ab = q
	goto W
ac:
	d9 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ea = m.G32
	if d9 == ea {
		goto aS
	}
	I = 0
	V = t
	bp = b + 20
	bq = -2147483648
aT:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	y = Fn5416(m, V, bp, bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y
	if I == br {
		goto E
	}
	bs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bs {
		goto E
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bt
	if bt != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
E:
	bu = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bu {
		goto ad
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bv
	if bv != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ad:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bw
	aJ = 16
	if y == bw {
		d = aJ
		goto a
	}
	eb = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(y)+4))
	by = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[63])))
	z = m.Env.X_PyType_Lookup(m, bx, by)
	a = m.M
	if z == 0 {
		goto aA
	}
	ec = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(ec)+136))
	if bz != 0 {
		goto aU
	}
	bA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bA {
		u = z
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bA + 1
	u = z
ae:
	ed = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[64])))
	A = m.Env.X_PyType_Lookup(m, bC, bD)
	a = m.M
	if A == 0 {
		goto aB
	}
	bE = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+136))
	if bF != 0 {
		goto aV
	}
	bG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bG {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bG + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	bH = bE
	B = A
aX:
	ef = m.G32
	if bH == ef {
		goto aY
	}
	J = 0
	W = B
	bM = b + 20
	bN = -2147483648
aZ:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	K = Fn5416(m, W, bM, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K
	if J == bO {
		goto F
	}
	bP = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bP {
		goto F
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bQ
	if bQ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
F:
	bR = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bR {
		goto af
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bS
	if bS != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
af:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bT
	if K == bT {
		H = u
		goto h
	}
	bU = Fn5486(m, l0, K, b+52)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bV {
		goto ag
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bW
	if bW != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	if bU == 1 {
		goto a0
	}
	if bU != 0 {
		H = u
		goto h
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	eh = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aL = eg
	X = eh
	l = u
	goto D
ar:
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 0
	if l2 != 0 {
		goto a1
	}
	d = 16
	goto a
aq:
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = aA
	bh = *(*int32)(unsafe.Add(a, uint32(c)+36))
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = aA
	aF = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = aA
	aH = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d7
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d6
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d8
	if l2 == 0 {
		r = aG
		P = aF
		s = aH
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bi {
		n = l2
		w = aG
		ac = aF
		O = bh
		x = aH
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bi + 1
	n = l2
	w = aG
	ac = aF
	O = bh
	x = aH
	goto z
ap:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+32))
	be = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dU = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = dU
	bf = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = dU
	if l2 != 0 {
		Y = bd
		Z = bg
		aa = be
		ab = bf
		goto W
	}
	i = bd
	j = bg
	f = be
	k = bf
	E = 18
	goto c
ao:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE
	if l2 == 0 {
		H = aD
		goto h
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bc {
		aL = l2
		X = aE
		l = aD
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bc + 1
	aL = l2
	X = aE
	l = aD
	goto D
an:
	dX = m.G5
	if l2 == dX {
		goto a2
	}
	a8 = 15
	if l2 == 0 {
		d = a8
		goto a
	}
	dY = m.G1
	dZ = m.G16
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	m.Env.PyErr_SetString(m, d0, dY+68209)
	a = m.M
	d = a8
	goto a
a2:
	a9 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[65])))
	aB = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[66])))
	d2 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, d1, aB, d2)
	a = m.M
	if U == 0 {
		goto a3
	}
	ba = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ba {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ba + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U
	t = U
	goto ac
a3:
	bb = m.Env.PyErr_Occurred(m)
	a = m.M
	if bb == 0 {
		goto ah
	}
	d3 = m.G20
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_GivenExceptionMatches(m, bb, d4)
	a = m.M
	if d5 != 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	d = 16
	goto a
ah:
	aC = Fn5432(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aC
	if aC != 0 {
		t = aC
		goto ac
	}
	d = 16
	goto a
a5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
a1:
	bj = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bj {
		goto i
	}
	bk = bj + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = bk
	aT = l2
	aU = bk
	goto L
aS:
	ag = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bl {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bl + 1
a6:
	bm = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bm {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bm + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag
	bn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bn {
		goto ai
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bo
	if bo != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ai:
	I = aI
	V = ag
	bp = b + 16
	bq = 1
	goto aT
aU:
	bB = m.T0[bz].(func(*base.Module, int32, int32, int32) int32)(m, z, y, bx)
	a = m.M
	if bB == 0 {
		d = aJ
		goto a
	}
	u = bB
	goto ae
aV:
	ah = m.T0[bF].(func(*base.Module, int32, int32, int32) int32)(m, A, y, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ah
	if ah == 0 {
		H = u
		goto h
	}
	ee = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	bH = ee
	B = ah
	goto aX
aY:
	ai = *(*int32)(unsafe.Add(a, uint32(B)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bI {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bI + 1
a8:
	bJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bJ {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bJ + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ai
	bK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bK {
		goto aj
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bL
	if bL != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aj:
	J = aK
	W = ai
	bM = b + 16
	bN = 1
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = y
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aj == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bX = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bX {
		goto G
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bY
	if bY != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	S = b
	goto f
aN:
	b2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b2 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = b2 + 1
ba:
	aO = *(*int32)(unsafe.Add(a, uint32(C)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < b3 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = b3 + 1
bb:
	ek = m.Env.PyException_GetTraceback(m, C)
	a = m.M
	o = aO
	p = C
	q = ek
	goto aO
aP:
	eo = m.Env.PyObject_GetAttr(m, aP, b5)
	a = m.M
	v = eo
	goto aQ
aH:
	eA = m.G1
	eB = m.Env.Py_EnterRecursiveCall(m, eA+14034)
	a = m.M
	if eB != 0 {
		goto ak
	}
	ct = m.T0[cs].(func(*base.Module, int32, int32, int32) int32)(m, f, N, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ct != 0 {
		F = ct
		goto S
	}
	eC = m.Env.PyErr_Occurred(m)
	a = m.M
	if eC != 0 {
		goto ak
	}
	eD = m.G1
	eE = m.G24
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	m.Env.PyErr_SetString(m, eF, eD+53068)
	a = m.M
ak:
	F = 0
	goto S
aI:
	eH = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = eH
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cC
	eI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = eI
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cC
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = i
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = eJ
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	S = b
	goto f
aF:
	eO = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	aR = eO
	goto aG
aC:
	eW = m.G1
	eX = m.Env.Py_EnterRecursiveCall(m, eW+14034)
	a = m.M
	if eX != 0 {
		goto al
	}
	c6 = m.T0[c5].(func(*base.Module, int32, int32, int32) int32)(m, e, c4, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c6 != 0 {
		G = c6
		goto M
	}
	eY = m.Env.PyErr_Occurred(m)
	a = m.M
	if eY != 0 {
		goto al
	}
	eZ = m.G1
	e0 = m.G24
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	m.Env.PyErr_SetString(m, e1, eZ+53068)
	a = m.M
al:
	G = 0
	goto M
aD:
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if at == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	de = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < de {
		goto H
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = df
	if df != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	S = b
	goto f
at:
	e9 = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	g = e9
	goto au
p:
	fn = m.Env.PyErr_GivenExceptionMatches(m, g, h)
	a = m.M
	a7 = fn
	goto J
I:
	if dt&67108864 == 0 {
		goto p
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 <= a0 {
		goto bc
	}
	a6 = 0
am:
	a7 = a6
	goto J
g:
	dz = ad
	goto ay
aw:
	aZ = g
bd:
	if aZ == 0 {
		goto be
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aZ)+128))
	if dy != h {
		aZ = dy
		goto bd
	}
	ad = du
	goto g
ax:
	aX = aW + 16
	aY = dv + -1
bf:
	dw = *(*int32)(unsafe.Add(a, uint32(aX)))
	dx = base.B2i32(dw == h)
	if dw == h {
		ad = dx
		goto g
	}
	if aY != 0 {
		aX = aX + 4
		aY = aY + -1
		goto bf
	}
	ad = dx
	goto g
be:
	fg = m.G23
	ad = base.B2i32(h == fg)
	goto g
bc:
	a1 = h + 16
	dA = a0
bg:
	fh = *(*int32)(unsafe.Add(a, uint32(a1)))
	if g == fh {
		goto bh
	}
	dB = dA + -1
	if dB != 0 {
		a1 = a1 + 4
		dA = dB
		goto bg
	}
	a2 = 0
bi:
	Q = *(*int32)(unsafe.Add(a, uint32(h+16+a2<<2)))
	fi = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+84))
	if -1 < fj {
		goto j
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+87)))
	if fk&64 == 0 {
		goto j
	}
	ax = 1
	if g == Q {
		ae = ax
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if a3 == 0 {
		goto bj
	}
	dC = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	if dC < 1 {
		goto j
	}
	a4 = a3 + 16
	dD = dC
bk:
	fl = *(*int32)(unsafe.Add(a, uint32(a4)))
	if fl == Q {
		ae = ax
		goto k
	}
	dE = dD + -1
	if dE == 0 {
		goto j
	}
	a4 = a4 + 4
	dD = dE
	goto bk
bh:
	a6 = 1
	goto am
k:
	a6 = ae
	goto am
bl:
	ae = 0
	goto k
j:
	dG = a2 + 1
	if dG != a0 {
		a2 = dG
		goto bi
	}
	goto bl
bj:
	a5 = g
bm:
	if a5 == 0 {
		goto bn
	}
	dF = *(*int32)(unsafe.Add(a, uint32(a5)+128))
	if dF != Q {
		a5 = dF
		goto bm
	}
	ae = ax
	goto k
bn:
	fm = m.G23
	if Q == fm {
		ae = ax
		goto k
	}
	goto j
K:
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
	goto d
az:
	m.Env.PyException_SetCause(m, R, af)
	a = m.M
	fq = m.G6
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	m.Env.PyErr_SetObject(m, fr, R)
	a = m.M
	dO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dO {
		goto d
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dP
	if dP != 0 {
		goto d
	}
	dQ = R
	goto K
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
	base.MemoryCopy(m, b+160, cd+796032, int32(128))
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
	bB = i + 8377
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bB
	if -1 < l2 {
		goto w
	}
	bC = i + 29060
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bC
	ec = m.G16
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_Format(m, ed, i+106516, b)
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
	eJ = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[67])))
	ar = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[68])))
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
	bL = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[69])))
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
	h = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[70])))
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
	bB = i + 7696
	goto v
w:
	bC = i + 107136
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
	base.MemoryCopy(m, b+160, cd+796032, int32(128))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 71857
	eb = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eb
	if -1 < l2 {
		goto u
	}
	bB = i + 8377
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bB
	if -1 < l2 {
		goto w
	}
	bC = i + 29060
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bC
	ec = m.G16
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_Format(m, ed, i+106516, b)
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
	Fn5882(m, bG+71833, 1066, bG+1538)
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
	eJ = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[67])))
	ar = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[68])))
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
	bL = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[71])))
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
	h = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[70])))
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
	cf = Fn5937(m, l3, l1+l2<<2, b+160, b+32, l2, v, ce+71857)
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
	bB = i + 7696
	goto v
w:
	bC = i + 107136
	goto x
a:
	b6 = m.G1
	Fn5882(m, b6+71833, 1351, b6+1538)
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
func Fn10196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eJ = *(*int64)(unsafe.Add(a, uint32(c7)+uint32(_consts[72])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aa + 59504
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aa + 107136
	dg = m.G16
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_Format(m, dh, aa+106516, b+16)
	a = m.M
b:
	c3 = m.G1
	Fn10030(m, c3+59479, 561, c3+1036)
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
	Fn10030(m, eI+59479, F, E)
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
	aV = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[73])))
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
	c9 = Fn10131(m, l3, l1+l2<<2, b+72, as, b+68, l2, aq, c8+59504, as)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y + 59504
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y + 107136
	da = m.G16
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, Y+106516, b+48)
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
	dl = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[74])))
	aw = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[75])))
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
	G = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[76])))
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
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[77])))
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
	a3 = Fn10033(m, aw)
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
	dJ = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[74])))
	aA = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[75])))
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
	bu = Fn10152(m, H, Q)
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
	aB = Fn10033(m, aA)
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
	dR = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[78])))
	p = Fn10011(m, dR)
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
	dY = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[80])))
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
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dV
	bI = 0
	I = Fn10014(m, R, bG, bH, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	Fn9997(m, aD)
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
	Fn10067(m, I, ac, ac, ac)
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
	d1 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[82])))
	bW = Fn10183(m, f, d1)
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
	ee = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ee
	b8 = b + 76
	ef = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[84])))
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
	d9 = m.Env.PyErr_Format(m, d8, d6+71579, b)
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
	es = Fn10041(m, B, t)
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
	Fn10030(m, eB+59479, af, ag)
	a = m.M
	Fn10132(m, T, b+88, b+84, b+92)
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
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[85])))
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
func Fn10458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dV = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dV
	eZ = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[88])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 7485
	ea = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ak
	}
	bJ = E + 7696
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
	bL = E + 29060
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bL
	eb = m.G16
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_Format(m, ec, E+106516, b)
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
	Fn10311(m, bS+7461, 532, bS+2132)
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
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[89])))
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
	Fn10311(m, dA+7461, aC, dA+2132)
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
	Fn10311(m, bI+7461, 534, bI+2132)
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
	dX = Fn10403(m, l3, l1+l2<<2, b+112, b+144, l2, aJ, dW+7485)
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
	ac = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[90])))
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
	ad = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[91])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ae + 7485
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ae + 107136
	d3 = m.G16
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_Format(m, d4, ae+106516, b+80)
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
	aj = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[90])))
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
	ak = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[91])))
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
	bJ = E + 8377
	goto al
am:
	bK = 1
	goto an
ao:
	bL = E + 107136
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
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[92])))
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
	eV = Fn10423(m)
	a = m.M
	if eV != 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = di
	dl = m.G1
	if H != 0 {
		goto aV
	}
	dm = 29060
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dl + dm
	eW = m.G34
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = m.Env.PyErr_Format(m, eX, dl+55638, b+64)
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
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[93])))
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
	ep = m.Env.PyErr_Format(m, eo, em+106600, b+32)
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
	cd = 29060
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cc + cd
	eq = m.G34
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = m.Env.PyErr_Format(m, er, cc+55638, b+48)
	a = m.M
	r = c
	v = i
	w = j
	x = cb
	y = g
	goto c
a9:
	cd = 107136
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
	ev = Fn10418(m, eu, 2)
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
	ey = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[94])))
	a8 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[95])))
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
	l = Fn10303(m, Q, cK, cJ)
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
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[96])))
	q = Fn10301(m, eK)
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
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eO
	T = Fn10303(m, S, cY, cX)
	a = m.M
	Fn10285(m, bd)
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
	Fn10342(m, T, c1, c1)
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
	cE = Fn10304(m, a8)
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
	dm = 107136
	goto aW
}
func Fn11443(m *base.Module, l0 int32) int32 {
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
	aG = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[98])))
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
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[98]))) = l0
	Q = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[99]))) = Q
	ac = 0
	if Q != 0 {
		goto F
	}
	c = ac
	d = 1
a:
	ft = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[98])))
	if cM == 0 {
		goto G
	}
	fu = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[99])))
	if c^1|base.B2i32(fv == 0) != 0 {
		ab = cM
		goto H
	}
	aE = m.G1
	Fn11457(m, aE+21632, d, aE+1690)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[98])))
	if cN == 0 {
		goto d
	}
	ab = cN
H:
	fw = m.G1
	*(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[98]))) = 0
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
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[98])))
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
	m.Env.PyErr_SetString(m, cV, cT+102007)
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
	aL = m.Env.PyImport_AddModuleRef(m, aK+20945)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[100]))) = aL
	if aL == 0 {
		c = ac
		d = 1
		goto a
	}
	aM = m.G1
	aN = m.Env.PyImport_AddModuleRef(m, aM+68677)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[101]))) = aN
	if aN == 0 {
		c = ac
		d = 1
		goto a
	}
	aO = 0
	ad = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[98])))
	cX = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[100])))
	cY = m.Env.PyObject_SetAttrString(m, cW, ad+88284, cX)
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
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = af + 21637
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = af + 57881
	aQ = e + 48
	c0 = m.Env.PyOS_snprintf(m, aQ, int32(200), af+79303, e+aP)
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
	*(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[102]))) = aT
	if aT == 0 {
		c = aS
		d = 1
		goto a
	}
	aU = 0
	aV = m.G1
	aW = m.Env.PyBytes_FromStringAndSize(m, aV+107136, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[103]))) = aW
	if aW == 0 {
		c = aU
		d = 1
		goto a
	}
	aX = 0
	aY = m.G1
	aZ = m.Env.PyUnicode_FromStringAndSize(m, aY+107136, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[104]))) = aZ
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
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c3+636448+ai))))
	A = a1
	R = c4 | 65280
	w = ai + 1
N:
	if R&1 == 0 {
		goto O
	}
	c5 = m.G1
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(c5+636448+w))))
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
	db = int32(*(*uint16)(unsafe.Add(a, uint32(da+636128+V))))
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
	a4 = c7 + 636448 + w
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
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(c8+636448+w+2))))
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
	m.Env.PyErr_SetString(m, fs, fq+77807)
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
	*(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[105]))) = bc
	if bc == 0 {
		goto f
	}
	df = m.G1
	bd = m.Env.PyBytes_FromStringAndSize(m, x+2, int32(64))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[106]))) = bd
	if bd == 0 {
		goto f
	}
	dg = m.G1
	be = m.Env.PyBytes_FromStringAndSize(m, x+66, int32(35))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[107]))) = be
	if be == 0 {
		goto f
	}
	dh = m.G1
	bf = m.Env.PyBytes_FromStringAndSize(m, x+101, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[108]))) = bf
	if bf == 0 {
		goto f
	}
	di = m.G1
	bg = m.Env.PyBytes_FromStringAndSize(m, x+105, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[109]))) = bg
	if bg == 0 {
		goto f
	}
	dj = m.G1
	bh = m.Env.PyBytes_FromStringAndSize(m, x+110, int32(80))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[110]))) = bh
	if bh == 0 {
		goto f
	}
	dk = m.G1
	bi = m.Env.PyBytes_FromStringAndSize(m, x+190, int32(45))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[111]))) = bi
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
	dm = *(*int32)(unsafe.Add(a, uint32(dl+1024116+aq)))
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
	bo = Fn11444(m, 0, bn+889896, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[112]))) = bo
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
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[112])))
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
	*(*int32)(unsafe.Add(a, uint32(dd+1024116+V+152))) = X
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
	du = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[112])))
	bs = Fn11444(m, du, ar+889976, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[113]))) = bs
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
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[114])))
	if dx == 0 {
		goto ac
	}
	as = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[98])))
	dz = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[115])))
	dA = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[116])))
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
	dD = m.Env.PyDict_GetItemString(m, at, dC+21637)
	a = m.M
	if dD != 0 {
		goto ad
	}
	bt = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[98])))
	dF = m.Env.PyDict_SetItemString(m, at, bt+21637, dE)
	a = m.M
	if dF < 0 {
		goto c
	}
ad:
	k = m.G1
	au = m.G9
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[117]))) = au
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[118]))) = au
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[119]))) = au
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[120]))) = k + 1024568
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[121]))) = k + 1024524
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[122]))) = k + 1024492
	dG = m.G5
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = dG
	bu = 1
	bv = m.Env.PyTuple_FromArray(m, e+48, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[123]))) = bv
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
	dH = Fn11445(m)
	a = m.M
	if dH < 0 {
		goto c
	}
	dI = Fn11446(m)
	a = m.M
	if dI < 0 {
		goto c
	}
	dJ = Fn11447(m)
	a = m.M
	if dJ < 0 {
		goto c
	}
	dK = Fn11448(m)
	a = m.M
	if dK < 0 {
		goto c
	}
	dL = Fn11449(m)
	a = m.M
	if dL < 0 {
		goto c
	}
	dM = Fn11450(m)
	a = m.M
	if dM < 0 {
		goto c
	}
	bw = m.G1
	fD = *(*int64)(unsafe.Add(a, uint32(bw)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = fD
	dN = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[125])))
	l = Fn11451(m, dN, e+48, 2)
	a = m.M
	if l == 0 {
		goto c
	}
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[126])))
	Y = 1
	bz = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[124])))
	B = Fn11452(m, l, bz)
	a = m.M
	if B == 0 {
		u = Y
		v = l
		goto e
	}
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[99])))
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
	C = Fn11452(m, l, by)
	a = m.M
	if C == 0 {
		u = Y
		v = l
		goto e
	}
	dR = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[99])))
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
	dU = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = dU
	H = 1
	dV = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[128])))
	y = Fn11451(m, dV, e+48, H)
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
	bI = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[127])))
	D = Fn11452(m, y, bI)
	a = m.M
	if D == 0 {
		u = bH
		v = y
		goto e
	}
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[99])))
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
	d0 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[129])))
	d1 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[130])))
	d2 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[99])))
	d3 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[131])))
	o = Fn11453(m, I+889776, d0, d1, d2, d3)
	a = m.M
	if o == 0 {
		c = H
		d = 5
		goto a
	}
	d4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, o)
	a = m.M
	d5 = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(o)+64)) = av
	bN = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bN {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bN + 1
ag:
	bO = 0
	bP = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[99])))
	d7 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[129])))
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
	d9 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[132])))
	ea = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[130])))
	eb = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[99])))
	ec = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[133])))
	j = Fn11453(m, J+889792, d9, ea, eb, ec)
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
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[134])))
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
	fE = *(*int64)(unsafe.Add(a, uint32(eg)+uint32(_consts[135])))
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
	*(*int32)(unsafe.Add(a, uint32(j)+72)) = ei + 6528
	ax = 0
	bU = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[99])))
	ek = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[132])))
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
	em = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[136])))
	en = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[130])))
	eo = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[137])))
	b = Fn11455(m, em, en, eo)
	a = m.M
	if b == 0 {
		c = H
		d = 78
		goto a
	}
	bX = 114
	K = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[138])))
	eq = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[130])))
	er = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[99])))
	es = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[139])))
	n = Fn11453(m, K+889816, ep, eq, er, es)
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
	az = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[123])))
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
	bZ = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[140])))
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
	eA = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[141])))
	eB = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[130])))
	eC = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[99])))
	eD = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[142])))
	p = Fn11453(m, L+889832, eA, eB, eC, eD)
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
	b4 = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[143])))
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
	eK = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[144])))
	eL = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[130])))
	eM = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[99])))
	eN = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[145])))
	q = Fn11453(m, N+889848, eK, eL, eM, eN)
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
	b9 = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[146])))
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
	eU = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[147])))
	eV = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[130])))
	eW = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[99])))
	eX = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[148])))
	r = Fn11453(m, O+889864, eU, eV, eW, eX)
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
	ce = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[149])))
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
	e4 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[150])))
	e5 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[130])))
	e6 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[99])))
	e7 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[151])))
	s = Fn11453(m, P+889880, e4, e5, e6, e7)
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
	cj = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[152])))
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
	fe = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[136])))
	ff = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[102])))
	z = Fn11456(m, fe, ff, b)
	a = m.M
	if z == 0 {
		u = cn
		v = b
		goto e
	}
	fg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	cp = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[99])))
	fi = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[136])))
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
	fk = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[153])))
	fl = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[154])))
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
	fn = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[99])))
	fo = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[155])))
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
	m.Env.PyErr_SetString(m, fA, fy+21632)
	a = m.M
	goto d
I:
	cQ = 0
	goto J
}
func Fn12137(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn11810(m, l0)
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
	Fn12007(m)
	a = m.M
	Fn11799(m, dm+17942, c, dm+1278)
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
	fA = Fn11822(m, cP, fz)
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
	d9 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[158])))
	bz = Fn12069(m, d8, d9)
	a = m.M
	if 0 <= bz {
		goto aa
	}
	c = 958
	goto a
w:
	d2 = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[156])))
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
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dZ
	Y = 955
	d0 = m.G34
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	P = Fn11792(m, d1, d+20, -2147483647)
	a = m.M
	if P == bp {
		c = Y
		goto a
	}
	aw = 0
	Fn11833(m, P, aw, aw, aw)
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
	bc = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[156])))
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
	m.Env.PyErr_SetString(m, dw, du+38801)
	a = m.M
	c = aU
	goto a
ak:
	dx = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[156])))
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
	aX = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[157])))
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
	a0 = Fn12028(m, p, u)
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
	be = Fn12017(m, dM, v)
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
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dO
	X = 953
	dP = m.G34
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	O = Fn11792(m, dQ, d+20, -2147483647)
	a = m.M
	if O == bh {
		c = X
		goto a
	}
	au = 0
	Fn11833(m, O, au, au, au)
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
	bk = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[161])))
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
	bm = Fn12014(m, dW)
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
	bu = Fn12032(m, d6, w)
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
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = eb
	Z = 959
	ec = m.G34
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	Q = Fn11792(m, ed, d+20, -2147483647)
	a = m.M
	if Q == bA {
		c = Z
		goto a
	}
	az = 0
	Fn11833(m, Q, az, az, az)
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
	bD = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[156])))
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
	bG = Fn12027(m, x, ei, bF)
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
	bJ = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[157])))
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
	bL = Fn12030(m, en, y)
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
	eq = Fn12112(m, ep)
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[163])))
	o = Fn11986(m, eq, er)
	a = m.M
	if o != 0 {
		goto aB
	}
	c = 965
	goto a
aA:
	eD = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[164])))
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
	eu = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[165])))
	ev = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ew = m.G33
	if ev == ew {
		q = aa
		goto aF
	}
	bP = Fn11986(m, aa, eu)
	a = m.M
	if bP == 0 {
		D = bO
		E = aC
		goto E
	}
	q = bP
aF:
	bQ = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[167])))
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
	S = Fn12029(m, d+16, 4, ez+eA+44, bS<<(uint(bT)%32)>>(uint(bU)%32)+int32(uint32(bS)>>(uint(bV)%32))&bW|(bR<<(uint(bT)%32)>>(uint(bU)%32)+int32(uint32(bR)>>(uint(bV)%32))&bW))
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
	T = Fn11792(m, eC, d+12, -2147483647)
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
	Fn11833(m, T, aD, aD, aD)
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
	cf = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[168])))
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
	F = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[161])))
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
	ct = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[169])))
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
	H = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[161])))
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
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[170])))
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
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[171])))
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
func Fn12457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	es = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = es
	et = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[173])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 73217
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 29060
	dy = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto am
	}
	ba = y + 7696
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
	dB = m.Env.PyErr_Format(m, dA, y+106516, b)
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
	Fn12347(m, dq+73192, 364, dq+2383)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar + 73217
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ar + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ar + 29060
	ep = m.G16
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_Format(m, eq, ar+106516, b+80)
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
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[174])))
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
	Fn12347(m, c8+73192, c1, c8+2383)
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
	dt = Fn12425(m, l3, l1+l2<<2, b+128, b+112, l2, aw, ds+73217)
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
	T = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[175])))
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
	W = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[175])))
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
	ba = y + 8377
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
	d0 = Fn12367(m, r, o)
	a = m.M
	aP = d0
V:
	if aP == 0 {
		R = aa
		goto g
	}
x:
	b5 = m.G1
	Fn12347(m, b5+73192, 374, b5+2383)
	a = m.M
	Fn12348(m, X, b+172, b+164, b+168)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+164))
	b6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b6 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = b6 + 1
aP:
	b7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[176])))
	aQ = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[177])))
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
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ek
	K = Fn12359(m, J, cj, ck)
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
	Fn12434(m, K, el)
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
	Fn12348(m, N, b+160, b+156, b+152)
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
	dS = Fn12437(m)
	a = m.M
	if dS != 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = by
	bB = m.G1
	if i != 0 {
		goto a0
	}
	bC = 29060
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bB + bC
	dT = m.G34
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_Format(m, dU, bB+55638, b+64)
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
	dN = m.Env.PyErr_Format(m, dM, dK+106600, b+32)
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
	br = 29060
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bq + br
	dO = m.G34
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_Format(m, dP, bq+55638, b+48)
	a = m.M
	goto h
a5:
	br = 107136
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
	dX = Fn12438(m, dW)
	a = m.M
	if -1 < dX {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	F = E
	G = d
	goto af
a0:
	bC = 107136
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
	ca = Fn12369(m, aQ)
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
	cd = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[179])))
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
