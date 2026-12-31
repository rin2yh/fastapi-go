//go:build !arm64 && !amd64

package p89

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p88"
	"unsafe"
)

func Fn1131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aZ, dq, b, dr, ax, ay, a0, az, ds, dt, y, ab, du, dv, dw, ac int32
	var a1, D, a2, a3, dx, aA, dy, I, a4, ad, dz, dA, dB, a5, a6, a7 int32
	var dC, dD, dE, a8, n, dF, dG, aB, aC, a9, ba, bb, bc, E, J, bd int32
	var be, bf, d, bg, bh, bi, bj, bk, c, e, dH, dI, dJ, dK, bl, bm int32
	var bn, g, bo, dL, bp, dM, dN, dO, dP, K, aD, bq, br, dQ, bs, dR int32
	var dS, dT, dU, dV, bt, dW, bu, dX, L, bv, dY, bw, ae, bx, by, bz int32
	var z, bA, dZ, aE, d0, N, bB, bC, d1, d2, d3, bD, A, bE, bF, bG int32
	var bH, bI, bJ, d4, bK, d5, aF, d6, O, bL, bM, d7, d8, d9, bN, ea int32
	var aG, eb, P, bO, bP, ec, ed, ee, bQ, af, bR, bS, o, ef, eg, aH int32
	var aI, bT, bU, bV, bW, Q, bX, F, bY, f, bZ, b0, b1, b2, b3, eh int32
	var ei, b4, b5, ag, b6, ej, b7, aJ, b8, b9, R, ek, el, em, en, aK int32
	var ca, cb, cc, eo, ep, eq, ah, cd, aL, ce, cf, aM, cg, S, T, ch int32
	var ci, i, cj, ck, er, aN, u, U, cl, es, et, cm, cn, co, cp, cq int32
	var k, h, cr, cs, ct, cu, eu, ev, cv, ai, cw, ew, ex, ey, ez, cx int32
	var aj, cy, cz, cA, cB, cC, cD, eA, cE, cF, eB, eC, eD, l, aO, V int32
	var eE, eF, aP, aQ, cG, cH, cI, cJ, G, cK, W, cL, eG, eH, j, cM int32
	var cN, cO, cP, cQ, cR, eI, eJ, cS, ak, cT, eK, cU, eL, eM, eN, cV int32
	var al, cW, cX, cY, cZ, c0, c1, c2, eO, eP, eQ, eR, eS, eT, eU, am int32
	var c3, c4, c5, p, q, r, c6, c7, aR, aS, aT, aU, an, aV, aW, aX int32
	var aY, c8, c9, ao, ap, aq, ar, da, db, X, Y, Z, v, w, x, dc int32
	var dd, s, t, de, df, B, dg, as, at, H, dh, di, dj, dk, au, av int32
	var dl, dm, C, aw, dn, do, dp, aa int32
	var eV int64
	_, _, _, _, _, _ = dw, dB, en, eq, eD, eS
	aZ = 0
	dq = m.G0
	b = dq - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aZ
	dr = m.G1
	eV = *(*int64)(unsafe.Add(a, uint32(dr)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eV
	if l3 == aZ {
		goto z
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ax < 0 {
		goto d
	}
	if ax == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto al
	default:
	}
am:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad + 41177
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad + 107136
	dz = m.G16
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, ad+106516, b+64)
	a = m.M
d:
	dp = m.G1
	Fn780(m, dp+41150, 2300, dp+2244)
	a = m.M
	aa = 0
g:
	m.G0 = b + 144
	return aa
h:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aw == 0 {
		aa = C
		goto g
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dn {
		aa = C
		goto g
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = do
	if do != 0 {
		aa = C
		goto g
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	aa = C
	goto g
B:
	dl = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dl {
		C = av
		goto h
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dm
	if dm != 0 {
		C = av
		goto h
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	C = av
	goto h
m:
	dh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dh {
		goto C
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = di
	if di != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	if H == 0 {
		goto n
	}
	dj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dj {
		goto n
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dk
	if dk != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
n:
	if as == 0 {
		C = at
		goto h
	}
	au = as
	av = at
	goto B
c:
	dg = m.G1
	Fn780(m, dg+41150, B, dg+2244)
	a = m.M
	as = c
	at = 0
	H = e
	goto m
e:
	if s == 0 {
		B = t
		goto c
	}
	de = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < de {
		B = t
		goto c
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = df
	if df != 0 {
		B = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	B = t
	goto c
f:
	dc = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dc {
		s = w
		t = x
		goto e
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dd
	if dd != 0 {
		s = w
		t = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	s = w
	t = x
	goto e
i:
	if X == 0 {
		s = Y
		t = Z
		goto e
	}
	v = X
	w = Y
	x = Z
	goto f
D:
	da = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < da {
		X = ao
		Y = aq
		Z = ar
		goto i
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = db
	if db != 0 {
		X = ao
		Y = aq
		Z = ar
		goto i
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	X = ao
	Y = aq
	Z = ar
	goto i
E:
	c8 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c8 {
		goto F
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c9
	if c9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
F:
	if aW == 0 {
		X = aV
		Y = aX
		Z = aY
		goto i
	}
	ao = aV
	ap = aW
	aq = aX
	ar = aY
	goto D
o:
	an = aR
	aV = aS
	aW = aT
	aX = 0
	aY = aU
	goto E
G:
	c7 = 0
	aR = z
	aS = c7
	aT = c7
	aU = 2309
	goto o
a:
	c6 = m.G1
	Fn780(m, c6+41150, q, c6+2244)
	a = m.M
	as = p
	at = 0
	H = r
	goto m
H:
	p = c
	q = 2312
	r = e
	goto a
p:
	c5 = m.G1
	Fn780(m, c5+41150, 2307, c5+2244)
	a = m.M
	au = D
	av = 0
	goto B
q:
	dF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dG = m.G32
	if dF == dG {
		goto an
	}
	E = 0
	J = n
	bd = b + 132
	be = -2147483648
ao:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = E
	d = Fn772(m, J, bd, be)
	a = m.M
	if E == bf {
		goto r
	}
	bg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bg {
		goto r
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bh
	if bh != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
r:
	bi = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bi {
		goto I
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bj
	if bj != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
I:
	if d == 0 {
		goto p
	}
	bk = b + 132
	c = D
	e = 0
b:
	dH = m.G26
	if c == dH {
		goto J
	}
	dI = m.G14
	if c == dI {
		goto J
	}
	dJ = m.G5
	if c != dJ {
		goto ap
	}
J:
	dK = m.G26
	bm = base.B2i32(c == dK)
aq:
	if bm == 0 {
		goto K
	}
	bn = 0
	g = Fn948(m, c, bn, bn)
	a = m.M
	if g != 0 {
		goto ar
	}
	p = c
	q = 2308
	r = e
	goto a
as:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto at
	}
	dC = m.G20
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_GivenExceptionMatches(m, a7, dD)
	a = m.M
	if dE == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	a8 = Fn783(m, aA)
	a = m.M
	if a8 == 0 {
		goto p
	}
	n = a8
	goto q
au:
	if y == 0 {
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a5 {
		goto d
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a6
	if a6 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
s:
	a2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a2 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a2 + 1
av:
	a3 = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[1])))
	aA = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[2])))
	dy = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dx, aA, dy)
	a = m.M
	if I == 0 {
		goto as
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a4 {
		n = I
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = a4 + 1
	n = I
	goto q
z:
	if l2 != 1 {
		goto am
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a1 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = a1 + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ac
	D = ac
	goto s
A:
	az = 0
	ds = m.G1
	dt = Fn927(m, l3, l1+l2<<2, b+128, az, b+124, l2, ax, ds+41177, az)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dt < az {
		goto au
	}
	if l2 != 0 {
		D = y
		goto s
	}
	if y != 0 {
		D = y
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ab + 41177
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ab + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab + 107136
	du = m.G16
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_Format(m, dv, ab+106516, b+96)
	a = m.M
	goto d
al:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a0 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ay
	goto A
an:
	aB = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a9 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a9 + 1
ay:
	ba = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ba {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = ba + 1
az:
	bb = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bb {
		goto L
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bc
	if bc != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
L:
	E = aC
	J = aB
	bd = b + 128
	be = 1
	goto ao
ap:
	bl = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= bl {
		bm = bl
		goto aq
	}
	p = c
	q = 2308
	r = e
	goto a
t:
	aO = 0
	V = Fn948(m, c, aO, aO)
	a = m.M
	if V != 0 {
		goto aA
	}
	ao = 0
	ap = l
	aq = aO
	ar = 2310
	goto D
u:
	ef = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eg = m.G32
	if ef == eg {
		goto aB
	}
	Q = o
	bX = -2147483647
	F = 0
	bY = bk
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = F
	f = Fn772(m, Q, bY, bX)
	a = m.M
	if F == 0 {
		goto v
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bZ {
		goto v
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b0
	if b0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
v:
	b1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b1 {
		goto M
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b2
	if b2 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
M:
	if f != 0 {
		goto aD
	}
	p = c
	q = 2314
	r = e
	goto a
K:
	af = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if af != 0 {
		goto aE
	}
	p = c
	q = 2316
	r = e
	goto a
ar:
	bo = 0
	dL = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[3])))
	if g == bp {
		ae = bo
		goto w
	}
	dM = m.G5
	if g == dM {
		goto N
	}
	dN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dO = m.G33
	if dN != dO {
		goto aF
	}
	dP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dP != 1 {
		goto N
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aD = K & 32
	bq = int32(uint32(K)>>2) & 7
	if bq == 1 {
		goto aG
	}
	if bq != 2 {
		goto aH
	}
	if aD == 0 {
		goto aI
	}
	if K&64 != 0 {
		goto aJ
	}
	br = 28
aK:
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(g+br))))
	L = dQ
j:
	if L == 59 {
		ae = bo
		goto w
	}
N:
	ae = 1
w:
	bx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bx {
		goto O
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = by
	if by != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	if ae == 0 {
		goto K
	}
	bz = 0
	z = Fn948(m, c, bz, bz)
	a = m.M
	if z != 0 {
		goto aL
	}
	p = c
	q = 2309
	r = e
	goto a
aF:
	bv = 0
	dY = m.Env.PyObject_RichCompare(m, g, bp, int32(3))
	a = m.M
	bw = Fn963(m, dY)
	a = m.M
	if bv <= bw {
		ae = bw
		goto w
	}
	aR = g
	aS = 0
	aT = bv
	aU = 2308
	goto o
aH:
	if aD == 0 {
		goto aM
	}
	if K&64 != 0 {
		goto aN
	}
	bt = 28
aO:
	bu = g + bt
aP:
	dX = *(*int32)(unsafe.Add(a, uint32(bu)))
	L = dX
	goto j
aI:
	dU = *(*int32)(unsafe.Add(a, uint32(g)+28))
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(dU))))
	L = dV
	goto j
aG:
	if aD == 0 {
		goto aQ
	}
	if K&64 != 0 {
		goto aR
	}
	bs = 28
aS:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(g+bs))))
	L = dR
	goto j
aJ:
	br = 20
	goto aK
aQ:
	dS = *(*int32)(unsafe.Add(a, uint32(g)+28))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	L = dT
	goto j
aR:
	bs = 20
	goto aS
aM:
	dW = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bu = dW
	goto aP
aN:
	bt = 20
	goto aO
aL:
	bA = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[1])))
	aE = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[4])))
	d0 = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dZ, aE, d0)
	a = m.M
	if N == 0 {
		goto aT
	}
	bB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bB {
		A = N
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bB + 1
	A = N
P:
	bE = 0
	bF = m.Env.PySequence_Contains(m, A, z)
	a = m.M
	if bE <= bF {
		goto aU
	}
	aR = z
	aS = A
	aT = bE
	aU = 2309
	goto o
aT:
	bC = m.Env.PyErr_Occurred(m)
	a = m.M
	if bC == 0 {
		goto aV
	}
	d1 = m.G20
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_GivenExceptionMatches(m, bC, d2)
	a = m.M
	if d3 == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aV:
	bD = Fn783(m, aE)
	a = m.M
	if bD == 0 {
		goto G
	}
	A = bD
	goto P
aU:
	bG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bG {
		goto Q
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bH
	if bH != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Q:
	bI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bI {
		goto R
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bJ
	if bJ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
R:
	d4 = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[1])))
	if bF != 1 {
		goto aW
	}
	d5 = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[5])))
	d6 = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, bK, aF, d6)
	a = m.M
	if O == 0 {
		goto aX
	}
	bL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bL {
		l = O
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bL + 1
	l = O
	goto t
aW:
	ea = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[6])))
	eb = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, bK, aG, eb)
	a = m.M
	if P == 0 {
		goto aY
	}
	bO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bO {
		o = P
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bO + 1
	o = P
	goto u
aX:
	bM = m.Env.PyErr_Occurred(m)
	a = m.M
	if bM == 0 {
		goto S
	}
	d7 = m.G20
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_GivenExceptionMatches(m, bM, d8)
	a = m.M
	if d9 != 0 {
		goto aZ
	}
	B = 2310
	goto c
S:
	bN = Fn783(m, aF)
	a = m.M
	if bN != 0 {
		l = bN
		goto t
	}
	B = 2310
	goto c
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
aY:
	bP = m.Env.PyErr_Occurred(m)
	a = m.M
	if bP == 0 {
		goto T
	}
	ec = m.G20
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_GivenExceptionMatches(m, bP, ed)
	a = m.M
	if ee != 0 {
		goto a0
	}
	p = c
	q = 2314
	r = e
	goto a
T:
	bQ = Fn783(m, aG)
	a = m.M
	if bQ != 0 {
		o = bQ
		goto u
	}
	p = c
	q = 2314
	r = e
	goto a
a0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
aE:
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bR {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bR + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = d
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bS {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bS + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = c
	as = c
	at = af
	H = e
	goto m
aB:
	aH = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bT {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bT + 1
a3:
	bU = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bU {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bU + 1
a4:
	bV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bV {
		goto U
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bW
	if bW != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
U:
	Q = aH
	bX = 2
	F = aI
	bY = b + 128
	goto aC
aD:
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eh = m.G13
	if b3 == eh {
		goto a5
	}
	ei = m.G11
	if b3 != ei {
		goto a6
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if b4 != 2 {
		R = b4
		goto V
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < b6 {
		b7 = b5
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = b6 + 1
	ej = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b7 = ej
a7:
	aJ = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if b8 <= 1073741823 {
		cf = b8
		aM = aJ
		cg = ag
		goto W
	}
	S = aJ
	T = ag
X:
	ch = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ch {
		k = S
		h = T
		goto k
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ci
	if ci == 0 {
		co = f
		cp = S
		cq = T
		goto Y
	}
	k = S
	h = T
k:
	if e == 0 {
		goto x
	}
	cr = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cr {
		goto x
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cs
	if cs != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	ct = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ct {
		goto Z
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cu
	if cu != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	eu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ev = m.G11
	if eu != ev {
		goto a8
	}
	cv = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cv <= ai {
		goto aa
	}
	if ai <= cv>>1 {
		goto aa
	}
	cw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cw {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cw + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ai + 1
	ew = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(ew+ai<<2))) = h
	c = k
	e = h
	goto b
ab:
	cB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cB {
		goto ac
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cC
	if cC != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ac:
	cD = 2314
	eA = Fn1035(m)
	a = m.M
	if eA != 0 {
		s = u
		t = cD
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cA
	cE = m.G1
	if u != 0 {
		goto ba
	}
	cF = 29060
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cE + cF
	eB = m.G34
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, cE+55638, b+48)
	a = m.M
	s = u
	t = cD
	goto e
Y:
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
	k = cp
	h = cq
	goto k
bc:
	cj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cj {
		goto ad
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ck
	if ck != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ad:
	er = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(er)+112))
	u = m.T0[aN].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if u != 0 {
		goto bd
	}
	cA = 0
	goto ab
ae:
	v = f
	w = 0
	x = 2314
	goto f
a6:
	i = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if i != 0 {
		goto bc
	}
	goto ae
W:
	*(*int32)(unsafe.Add(a, uint32(aM))) = cf + 1
	S = aM
	T = cg
	goto X
be:
	ah = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cd {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cd + 1
bf:
	aL = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741824 <= ce {
		S = aL
		T = ah
		goto X
	}
	cf = ce
	aM = aL
	cg = ah
	goto W
V:
	if R < 3 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	ek = m.G1
	el = m.G34
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_Format(m, em, ek+106600, b+16)
	a = m.M
	goto ae
a5:
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if b9 == 2 {
		goto be
	}
	R = b9
	goto V
bg:
	aK = 0
	ca = 2314
	if R < aK {
		v = f
		w = aK
		x = ca
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R
	cb = m.G1
	if R == 1 {
		goto bh
	}
	cc = 29060
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cb + cc
	eo = m.G34
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_Format(m, ep, cb+55638, b+32)
	a = m.M
	v = f
	w = aK
	x = ca
	goto f
bh:
	cc = 107136
	goto bi
bd:
	U = m.T0[aN].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if U == 0 {
		cA = 1
		goto ab
	}
	cl = 0
	es = m.T0[aN].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	et = Fn1038(m, es, 2)
	a = m.M
	if !(cl <= et) {
		an = i
		aV = cl
		aW = U
		aX = u
		aY = 2314
		goto E
	}
	cm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cm {
		k = U
		h = u
		goto k
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cn
	if cn != 0 {
		k = U
		h = u
		goto k
	}
	co = i
	cp = U
	cq = u
	goto Y
af:
	p = k
	q = 2315
	r = h
	goto a
a8:
	ey = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	cx = 0
	aj = m.Env.PyObject_VectorcallMethod(m, ez, b+128, int32(-2147483646), cx)
	a = m.M
	if aj == cx {
		goto af
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cy {
		c = k
		e = h
		goto b
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cz
	if cz != 0 {
		c = k
		e = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	c = k
	e = h
	goto b
aa:
	ex = m.Env.PyList_Append(m, d, h)
	a = m.M
	if 0 <= ex {
		c = k
		e = h
		goto b
	}
	goto af
ba:
	cF = 107136
	goto bb
aA:
	eE = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eF = m.G32
	if eE == eF {
		goto bj
	}
	G = 0
	cK = -2147483646
	W = l
	cL = bk
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = G
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eH
	j = Fn772(m, W, cL, cK)
	a = m.M
	if G == 0 {
		goto y
	}
	cM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cM {
		goto y
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cN
	if cN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
y:
	cO = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cO {
		goto ag
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cP
	if cP != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ag:
	cQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cQ {
		goto ah
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cR
	if cR != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ah:
	if j != 0 {
		goto bl
	}
	B = 2310
	goto c
bj:
	aP = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cG {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cG + 1
bm:
	cH = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cH {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cH + 1
bn:
	cI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cI {
		goto ai
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cJ
	if cJ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ai:
	G = aQ
	cK = 3
	W = aP
	cL = b + 128
	goto bk
bl:
	eI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eJ = m.G11
	if eI != eJ {
		goto bo
	}
	cS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cS <= ak {
		goto aj
	}
	if ak <= cS>>1 {
		goto aj
	}
	cT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cT {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cT + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ak + 1
	eK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(eK+ak<<2))) = j
l:
	cY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cY {
		goto ak
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cZ
	if cZ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ak:
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+56))
	if c1 == 0 {
		goto bq
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	if c2 != 0 {
		goto br
	}
bq:
	eO = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = eO
	eP = m.G1
	eQ = m.G16
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = m.Env.PyErr_Format(m, eR, eP+71579, b)
	a = m.M
	goto H
bo:
	eM = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	cV = 0
	al = m.Env.PyObject_VectorcallMethod(m, eN, b+128, int32(-2147483646), cV)
	a = m.M
	if al != 0 {
		goto bs
	}
	v = j
	w = cV
	x = 2310
	goto f
aj:
	cU = 0
	eL = m.Env.PyList_Append(m, d, j)
	a = m.M
	if cU <= eL {
		goto l
	}
	v = j
	w = cU
	x = 2310
	goto f
bs:
	cW = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cW {
		goto l
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cX
	if cX != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto l
br:
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[9])))
	am = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, c, eU)
	a = m.M
	if am == 0 {
		goto H
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c3 {
		c = am
		goto b
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c4
	if c4 != 0 {
		c = am
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	c = am
	goto b
}
func Fn2209(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bB, ek, b, el, bf, bg, bC, em, en, F, aJ, eo, ep, eq, aK, bD int32
	var w, bE, e, bF, aL, er, es, et, bG, bH, eu, bI, ev, bJ, ew, ap int32
	var ex, bK, ey, bL, ez, eA, l, eB, bM, bN, bO, bP, bQ, eC, eD, bR int32
	var bS, bT, bU, bV, eE, aM, bW, eF, bX, eG, eH, aN, bh, aO, aP, bY int32
	var aQ, f, aq, bZ, eI, b0, aR, c, d, aS, aT, x, g, h, eJ, eK int32
	var b1, eL, bi, b2, bj, b3, b4, bk, bl, b5, b6, eM, eN, eO, b7, b8 int32
	var eP, b9, eQ, bm, eR, ar, ca, cb, eS, eT, eU, cc, r, eV, cd, eW int32
	var ce, eX, eY, s, cf, cg, eZ, e0, bn, bo, ch, ci, cj, ck, cl, as int32
	var al, cm, bp, cn, co, cp, cq, o, cr, cs, aU, ct, e1, e2, cu, cv int32
	var e3, cw, e4, cx, e5, e6, cy, cz, cA, cB, cC, cD, cE, cF, am, j int32
	var cG, e7, e8, cH, cI, aV, cJ, e9, cK, bq, cL, cM, at, fa, fb, fc int32
	var fd, cN, cO, cP, fe, ff, fg, aW, cQ, br, cR, cS, bs, cT, au, av int32
	var cU, cV, n, cW, cX, fh, bt, G, aw, fi, fj, cY, cZ, c0, c1, c2 int32
	var i, k, c3, c4, c5, c6, c7, c8, c9, aX, da, fk, fl, fm, db, fn int32
	var bu, fo, ax, dc, dd, fp, fq, fr, de, t, fs, df, ft, dg, fu, fv int32
	var u, dh, di, dj, fw, fx, bv, bw, dk, dl, dm, dn, do, ay, an, dp int32
	var bx, dq, dr, ds, dt, by, p, du, dv, aY, dw, fy, fz, dx, dy, az int32
	var dz, fA, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN int32
	var dO, dP, bz, dQ, dR, dS, dT, fB, dU, dV, fC, fD, fE, q, y, z int32
	var A, B, C, D, dW, dX, aZ, a0, a1, a2, a3, a4, a5, a6, bA, H int32
	var I, J, K, L, N, O, P, Q, dY, dZ, aA, aB, aC, aD, aE, aF int32
	var aG, R, d0, d1, a7, a8, a9, ba, bb, bc, bd, d2, d3, S, T, U int32
	var V, W, X, d4, d5, Y, Z, aa, ab, ac, ad, ae, d6, af, ag, ah int32
	var ao, ai, aj, ak, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, v, E int32
	var be, eh, ei, ej, aH, aI int32
	var fF int64
	_, _, _, _, _ = eq, et, fd, fg, fE
	bB = 0
	ek = m.G0
	b = ek - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bB
	el = m.G1
	fF = *(*int64)(unsafe.Add(a, uint32(el)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fF
	if l3 == bB {
		goto A
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bf < 0 {
		goto c
	}
	if bf == 0 {
		goto A
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto ai
	default:
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aL + 59611
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aL + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aL + 107136
	er = m.G16
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = m.Env.PyErr_Format(m, es, aL+106516, b+48)
	a = m.M
c:
	ej = m.G1
	Fn2071(m, ej+59591, 398, ej+2406)
	a = m.M
	aH = b
	aI = 0
f:
	m.G0 = aH + 112
	return aI
d:
	be = *(*int32)(unsafe.Add(a, uint32(v)+100))
	if be == 0 {
		aH = v
		aI = E
		goto f
	}
	eh = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < eh {
		aH = v
		aI = E
		goto f
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ei
	if ei != 0 {
		aH = v
		aI = E
		goto f
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	aH = v
	aI = E
	goto f
ak:
	eu = m.G5
	bI = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < bI {
		goto al
	}
	ev = m.G5
	*(*int32)(unsafe.Add(a, uint32(ev))) = bI + 1
al:
	bJ = 0
	ew = m.G5
	ap = m.Env.PyList_New(m, bJ)
	a = m.M
	if ap != 0 {
		goto am
	}
	bM = 403
	bN = 0
	bO = ew
an:
	bP = 0
	dF = bM
	dG = bN
	dH = bO
	dI = bP
	dJ = bP
ao:
	dK = m.G1
	Fn2071(m, dK+59591, dF, dK+2406)
	a = m.M
	af = b
	ag = dG
	ah = bJ
	ao = e
	ai = dH
	aj = dI
	ak = dJ
m:
	d7 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < d7 {
		goto C
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = d8
	if d8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
C:
	if ai == 0 {
		goto n
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < d9 {
		goto n
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ea
	if ea != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
n:
	if ag == 0 {
		goto o
	}
	eb = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eb {
		goto o
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ec
	if ec != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
o:
	if aj == 0 {
		goto p
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ed {
		goto p
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ee
	if ee != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
p:
	if ak == 0 {
		v = af
		E = ah
		goto d
	}
	ef = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ef {
		v = af
		E = ah
		goto d
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eg
	if eg != 0 {
		v = af
		E = ah
		goto d
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	v = af
	E = ah
	goto d
ap:
	if F == 0 {
		goto c
	}
	bG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bG {
		goto c
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bH
	if bH != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto c
q:
	bE = 0
	e = m.Env.PyList_New(m, bE)
	a = m.M
	if e != 0 {
		goto ak
	}
	bF = m.G1
	Fn2071(m, bF+59591, 401, bF+2406)
	a = m.M
	v = b
	E = bE
	goto d
A:
	if l2 != 1 {
		goto aj
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bD = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bD {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bD + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aK
	w = aK
	goto q
B:
	em = m.G1
	en = Fn2161(m, l3, l1+l2<<2, b+104, b+100, l2, bf, em+59611)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if en < 0 {
		goto ap
	}
	if l2 != 0 {
		w = F
		goto q
	}
	if F != 0 {
		w = F
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aJ + 59611
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aJ + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aJ + 107136
	eo = m.G16
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_Format(m, ep, aJ+106516, b+80)
	a = m.M
	goto c
ai:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	bC = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < bC {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = bC + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bg
	goto B
b:
	d6 = m.G1
	Fn2071(m, d6+59591, ae, d6+2406)
	a = m.M
	af = Y
	ag = Z
	ah = 0
	ao = aa
	ai = ab
	aj = ac
	ak = ad
	goto m
g:
	if X == 0 {
		Y = b
		Z = S
		aa = e
		ab = T
		ac = U
		ad = V
		ae = W
		goto b
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < d4 {
		Y = b
		Z = S
		aa = e
		ab = T
		ac = U
		ad = V
		ae = W
		goto b
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = d5
	if d5 != 0 {
		Y = b
		Z = S
		aa = e
		ab = T
		ac = U
		ad = V
		ae = W
		goto b
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	Y = b
	Z = S
	aa = e
	ab = T
	ac = U
	ad = V
	ae = W
	goto b
D:
	d2 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < d2 {
		S = a8
		T = a9
		U = ba
		V = bb
		W = bc
		X = bd
		goto g
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = d3
	if d3 != 0 {
		S = a8
		T = a9
		U = ba
		V = bb
		W = bc
		X = bd
		goto g
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	S = a8
	T = a9
	U = ba
	V = bb
	W = bc
	X = bd
	goto g
h:
	if R == 0 {
		goto r
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < d0 {
		goto r
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = d1
	if d1 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
r:
	if aA == 0 {
		S = aB
		T = aC
		U = aD
		V = aE
		W = aF
		X = aG
		goto g
	}
	a7 = aA
	a8 = aB
	a9 = aC
	ba = aD
	bb = aE
	bc = aF
	bd = aG
	goto D
e:
	dY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dY {
		aA = H
		aB = I
		aC = K
		aD = L
		aE = N
		aF = O
		aG = P
		R = Q
		goto h
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dZ
	if dZ != 0 {
		aA = H
		aB = I
		aC = K
		aD = L
		aE = N
		aF = O
		aG = P
		R = Q
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	aA = H
	aB = I
	aC = K
	aD = L
	aE = N
	aF = O
	aG = P
	R = Q
	goto h
s:
	bA = 0
	if a0 == bA {
		aA = bA
		aB = aZ
		aC = a1
		aD = a2
		aE = a3
		aF = a4
		aG = a5
		R = a6
		goto h
	}
	H = bA
	I = aZ
	J = a0
	K = a1
	L = a2
	N = a3
	O = a4
	P = a5
	Q = a6
	goto e
a:
	dW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dW {
		goto E
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dX
	if dX != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
E:
	aZ = y
	a0 = z
	a1 = A
	a2 = B
	a3 = C
	a4 = D
	a5 = 0
	a6 = 0
	goto s
F:
	dS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dS {
		goto G
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dT
	if dT != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	fB = Fn2165(m)
	a = m.M
	if fB != 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dR
	dU = m.G1
	if G != 0 {
		goto at
	}
	dV = 29060
au:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dU + dV
	fC = m.G34
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_Format(m, fD, dU+55638, b+32)
	a = m.M
as:
	H = 0
	I = c
	J = f
	K = d
	L = g
	N = h
	O = 404
	P = 0
	Q = G
	goto e
t:
	dQ = 0
	H = dQ
	I = c
	J = f
	K = d
	L = i
	N = k
	O = bz
	P = c7
	Q = dQ
	goto e
H:
	bz = 409
	goto t
I:
	aZ = c
	a0 = f
	a1 = d
	a2 = i
	a3 = k
	a4 = dN
	a5 = dO
	a6 = dP
	goto s
J:
	aZ = c
	a0 = f
	a1 = d
	a2 = i
	a3 = k
	a4 = dL
	a5 = 0
	a6 = dM
	goto s
av:
	bQ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eC = m.G11
	if bQ == eC {
		goto aw
	}
	eD = m.G13
	if bQ != eD {
		goto ax
	}
aw:
	bR = *(*int32)(unsafe.Add(a, uint32(l)))
	if bR <= 1073741823 {
		goto ay
	}
	aQ = 0
	f = l
	aq = 0
u:
	bZ = b + 108
	eI = m.G5
	b0 = 0
	aR = aQ
	c = ap
	d = eI
	aS = b0
	aT = b0
v:
	x = aR
	g = aS
	h = aT
K:
	if aq != 0 {
		goto az
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eK = m.G11
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if eJ != eK {
		goto aA
	}
	if b1 <= x {
		goto i
	}
	eL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(eL+x<<2)))
	b2 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if b2 < 1073741824 {
		b4 = b2
		bk = bi
		goto L
	}
	bl = bi
M:
	am = x + 1
	j = bl
aB:
	cG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e7 = m.G13
	if cG == e7 {
		goto aC
	}
	e8 = m.G11
	if cG != e8 {
		goto aD
	}
	cH = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if cH != 2 {
		at = cH
		goto N
	}
	cI = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cJ {
		cK = cI
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cJ + 1
	e9 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cK = e9
aE:
	bq = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(bq)))
	if cL <= 1073741823 {
		cS = aV
		bs = bq
		cT = cL
		goto O
	}
	au = aV
	av = bq
P:
	cU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cU {
		i = au
		k = av
		goto j
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cV
	if cV == 0 {
		c0 = au
		c1 = j
		c2 = av
		goto Q
	}
	i = au
	k = av
j:
	if g == 0 {
		goto w
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c3 {
		goto w
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c4
	if c4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	if h == 0 {
		goto x
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c5 {
		goto x
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c6
	if c6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	c7 = 0
	c8 = Fn2198(m, k, d)
	a = m.M
	if c7 <= c8 {
		goto aF
	}
	bz = 405
	goto t
am:
	ex = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[11])))
	ey = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(ey)+72))
	if bL == 0 {
		goto aG
	}
	ez = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, w, bK)
	a = m.M
	l = ez
aH:
	eB = m.G5
	if l != 0 {
		goto av
	}
	bM = 404
	bN = ap
	bO = eB
	goto an
aG:
	eA = m.Env.PyObject_GetAttr(m, w, bK)
	a = m.M
	l = eA
	goto aH
R:
	if 1073741823 < bh {
		aQ = aN
		f = aO
		aq = aP
		goto u
	}
	bY = bh + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bY
	if bY != 0 {
		aQ = aN
		f = aO
		aq = aP
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	aQ = aN
	f = aO
	aq = aP
	goto u
ax:
	bU = 404
	bV = 0
	eE = m.G5
	aM = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if aM != 0 {
		goto aI
	}
	bW = 0
	q = l
	y = ap
	z = bW
	A = eE
	B = bV
	C = bW
	D = bU
	goto a
ay:
	bS = bR + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = bS
	bT = 0
	aN = bT
	bh = bS
	aO = l
	aP = bT
	goto R
aI:
	eF = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(eF)+112))
	eG = m.G5
	if bX == 0 {
		q = l
		y = ap
		z = aM
		A = eG
		B = bV
		C = 0
		D = bU
		goto a
	}
	eH = *(*int32)(unsafe.Add(a, uint32(l)))
	aN = -1
	bh = eH
	aO = aM
	aP = bX
	goto R
aJ:
	fm = m.G5
	if d == fm {
		goto k
	}
	db = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[12])))
	bu = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[13])))
	fo = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, fn, bu, fo)
	a = m.M
	if ax == 0 {
		goto aK
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dc {
		t = ax
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dc + 1
	t = ax
S:
	fs = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[14])))
	ft = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(ft)+72))
	if dg == 0 {
		goto aL
	}
	fu = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, t, df)
	a = m.M
	u = fu
aM:
	dh = 409
	if u != 0 {
		goto aN
	}
	dN = dh
	dO = 0
	dP = t
	goto I
aO:
	bz = 406
	goto t
T:
	cF = 0
	H = cF
	I = c
	J = cC
	K = d
	L = g
	N = h
	O = cD
	P = cE
	Q = cF
	goto e
i:
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b7 {
		goto U
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b8
	if b8 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
U:
	eP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eP == 0 {
		goto l
	}
	b9 = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[12])))
	bm = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[13])))
	eR = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, eQ, bm, eR)
	a = m.M
	if ar == 0 {
		goto aP
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ca {
		r = ar
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = ca + 1
	r = ar
V:
	eV = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[14])))
	eW = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(eW)+72))
	if ce == 0 {
		goto aQ
	}
	eX = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, r, cd)
	a = m.M
	s = eX
aR:
	if s != 0 {
		goto aS
	}
	q = r
	y = c
	z = 0
	A = d
	B = g
	C = h
	D = 413
	goto a
az:
	b5 = m.T0[aq].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if b5 != 0 {
		am = x
		j = b5
		goto aB
	}
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 == 0 {
		goto i
	}
	eM = m.G15
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = Fn2093(m, b6, eN)
	a = m.M
	if eO != 0 {
		goto aT
	}
	cC = f
	cD = 404
	cE = 0
	goto T
L:
	*(*int32)(unsafe.Add(a, uint32(bk))) = b4 + 1
	bl = bk
	goto M
aA:
	if b1 <= x {
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(f+16+x<<2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < b3 {
		bl = bj
		goto M
	}
	b4 = b3
	bk = bj
	goto L
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
l:
	e3 = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[11])))
	e4 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(e4)+76))
	if cx == 0 {
		goto aU
	}
	e5 = m.T0[cx].(func(*base.Module, int32, int32, int32) int32)(m, w, cw, e)
	a = m.M
	cy = e5
aV:
	if 0 <= cy {
		goto aW
	}
	dF = 414
	dG = c
	dH = d
	dI = g
	dJ = h
	goto ao
aP:
	cb = m.Env.PyErr_Occurred(m)
	a = m.M
	if cb == 0 {
		goto W
	}
	eS = m.G20
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = m.Env.PyErr_GivenExceptionMatches(m, cb, eT)
	a = m.M
	if eU != 0 {
		goto aX
	}
	Y = b
	Z = c
	aa = e
	ab = d
	ac = g
	ad = h
	ae = 413
	goto b
W:
	cc = Fn2074(m, bm)
	a = m.M
	if cc != 0 {
		r = cc
		goto V
	}
	Y = b
	Z = c
	aa = e
	ab = d
	ac = g
	ad = h
	ae = 413
	goto b
aX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
aQ:
	eY = m.Env.PyObject_GetAttr(m, r, cd)
	a = m.M
	s = eY
	goto aR
aS:
	cf = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cf {
		goto X
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cg
	if cg != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
X:
	eZ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e0 = m.G32
	if eZ == e0 {
		goto aY
	}
	cl = -2147483647
	as = s
	al = 0
	cm = bZ
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = al
	bp = Fn2063(m, as, cm, cl)
	a = m.M
	if al == 0 {
		goto y
	}
	cn = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cn {
		goto y
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = co
	if co != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
y:
	cp = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cp {
		goto Y
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cq
	if cq != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
Y:
	if bp != 0 {
		goto a0
	}
	Y = b
	Z = c
	aa = e
	ab = d
	ac = g
	ad = h
	ae = 413
	goto b
aY:
	bn = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ch {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = ch + 1
a1:
	ci = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ci {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = ci + 1
a2:
	cj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cj {
		goto Z
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ck
	if ck != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Z:
	cl = 2
	as = bn
	al = bo
	cm = b + 104
	goto aZ
a0:
	o = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if o == 0 {
		cC = bp
		cD = 413
		cE = 0
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = bp
	cr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cr {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cr + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = d
	cs = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cs <= aU {
		goto aa
	}
	if aU <= cs>>1 {
		goto aa
	}
	ct = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ct {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ct + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aU + 1
	e1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e1+aU<<2))) = o
a5:
	cu = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cu {
		goto l
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cv
	if cv != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto l
aa:
	e2 = m.Env.PyList_Append(m, e, o)
	a = m.M
	if e2 != -1 {
		goto a5
	}
	a7 = o
	a8 = c
	a9 = d
	ba = g
	bb = h
	bc = 413
	bd = 0
	goto D
aU:
	e6 = m.Env.PyObject_SetAttr(m, w, cw, e)
	a = m.M
	cy = e6
	goto aV
aW:
	cz = m.G5
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < cA {
		af = b
		ag = c
		ah = cz
		ao = e
		ai = d
		aj = g
		ak = h
		goto m
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = cA + 1
	af = b
	ag = c
	ah = cB
	ao = e
	ai = d
	aj = g
	ak = h
	goto m
Q:
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
	i = c0
	k = c2
	goto j
aD:
	n = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if n != 0 {
		goto a6
	}
	q = j
	y = c
	z = f
	A = d
	B = g
	C = h
	D = 404
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(bs))) = cT + 1
	au = cS
	av = bs
	goto P
a7:
	aW = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cQ {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cQ + 1
a8:
	br = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cR = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741824 <= cR {
		au = aW
		av = br
		goto P
	}
	cS = aW
	bs = br
	cT = cR
	goto O
N:
	if at < 3 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fa = m.G1
	fb = m.G34
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = m.Env.PyErr_Format(m, fc, fa+106600, b)
	a = m.M
	q = j
	y = c
	z = f
	A = d
	B = g
	C = h
	D = 404
	goto a
aC:
	cM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if cM == 2 {
		goto a7
	}
	at = cM
	goto N
a9:
	cN = 404
	if at < 0 {
		q = j
		y = c
		z = f
		A = d
		B = g
		C = h
		D = cN
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = at
	cO = m.G1
	if at == 1 {
		goto ba
	}
	cP = 29060
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cO + cP
	fe = m.G34
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.Env.PyErr_Format(m, ff, cO+55638, b+16)
	a = m.M
	q = j
	y = c
	z = f
	A = d
	B = g
	C = h
	D = cN
	goto a
ba:
	cP = 107136
	goto bb
a6:
	cW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cW {
		goto ab
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cX
	if cX != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ab:
	fh = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(fh)+112))
	G = m.T0[bt].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if G == 0 {
		dR = 0
		goto F
	}
	aw = m.T0[bt].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if aw == 0 {
		dR = 1
		goto F
	}
	fi = m.T0[bt].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	fj = Fn2166(m, fi, 2)
	a = m.M
	if !(0 <= fj) {
		H = aw
		I = c
		J = f
		K = d
		L = g
		N = h
		O = 404
		P = n
		Q = G
		goto e
	}
	cY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cY {
		i = G
		k = aw
		goto j
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cZ
	if cZ != 0 {
		i = G
		k = aw
		goto j
	}
	c0 = G
	c1 = n
	c2 = aw
	goto Q
aF:
	if c8 == 0 {
		goto aJ
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if c9 <= aX {
		goto ac
	}
	if aX <= c9>>1 {
		goto ac
	}
	da = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < da {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = da + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aX + 1
	fk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(fk+aX<<2))) = i
	x = am
	g = i
	h = k
	goto K
ac:
	fl = m.Env.PyList_Append(m, c, i)
	a = m.M
	if fl != -1 {
		x = am
		g = i
		h = k
		goto K
	}
	goto aO
k:
	az = m.Env.PyList_New(m, int32(1))
	a = m.M
	if az != 0 {
		goto bd
	}
	dL = 410
	dM = 0
	goto J
aK:
	dd = m.Env.PyErr_Occurred(m)
	a = m.M
	if dd == 0 {
		goto be
	}
	fp = m.G20
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = m.Env.PyErr_GivenExceptionMatches(m, dd, fq)
	a = m.M
	if fr == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	de = Fn2074(m, bu)
	a = m.M
	if de == 0 {
		goto H
	}
	t = de
	goto S
aL:
	fv = m.Env.PyObject_GetAttr(m, t, df)
	a = m.M
	u = fv
	goto aM
aN:
	di = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < di {
		goto ad
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dj
	if dj != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ad:
	fw = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fx = m.G32
	if fw == fx {
		goto bf
	}
	do = -2147483647
	ay = u
	an = 0
	dp = bZ
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = an
	bx = Fn2063(m, ay, dp, do)
	a = m.M
	if an == 0 {
		goto z
	}
	dq = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dq {
		goto z
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dr
	if dr != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
z:
	ds = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ds {
		goto ae
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dt
	if dt != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ae:
	by = 0
	if bx == by {
		dL = dh
		dM = by
		goto J
	}
	p = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if p != 0 {
		goto bh
	}
	q = bx
	y = c
	z = f
	A = d
	B = i
	C = k
	D = 409
	goto a
bf:
	bv = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < dk {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = dk + 1
bi:
	dl = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dl {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = dl + 1
bj:
	dm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dm {
		goto af
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dn
	if dn != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
af:
	do = 2
	ay = bv
	an = bw
	dp = b + 104
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = bx
	du = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < du {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = du + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = d
	dv = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dv <= aY {
		goto ag
	}
	if aY <= dv>>1 {
		goto ag
	}
	dw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dw {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = dw + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aY + 1
	fy = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(fy+aY<<2))) = p
bm:
	dx = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dx {
		goto k
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dy
	if dy != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto k
ag:
	fz = m.Env.PyList_Append(m, e, p)
	a = m.M
	if fz != -1 {
		goto bm
	}
	dN = 409
	dO = p
	dP = by
	goto I
bd:
	dz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dz {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dz + 1
bn:
	fA = *(*int32)(unsafe.Add(a, uint32(az)+12))
	*(*int32)(unsafe.Add(a, uint32(fA))) = i
	dA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dA {
		goto ah
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dB
	if dB != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ah:
	dC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dC {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dC + 1
bo:
	dD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dD {
		aR = am
		c = az
		d = k
		aS = i
		aT = k
		goto v
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dE
	if dE != 0 {
		aR = am
		c = az
		d = k
		aS = i
		aT = k
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aR = am
	c = az
	d = k
	aS = i
	aT = k
	goto v
at:
	dV = 107136
	goto au
}
func Fn2213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, cY, c, cZ, ak, al, aB, c0, c1, I, Y, c2, c3, c4, Z, aC int32
	var b, c5, aD, c6, aE, c7, aa, c8, c9, da, aF, aG, db, h, aH, dc int32
	var dd, aI, de, aJ, df, dg, dh, di, g, am, aK, aL, aM, dj, dk, v int32
	var dl, dm, dn, do, dp, an, aN, aO, dq, aP, dr, aQ, ds, dt, w, du int32
	var aR, dv, aS, dw, dx, i, aT, aU, aV, dy, dz, aW, aX, ao, s, dA int32
	var aY, aZ, dB, dC, a0, a1, a2, dD, dE, dF, dG, a3, a4, ab, a5, a6 int32
	var a7, a8, a9, ba, dH, bb, dI, bc, dJ, dK, J, bd, be, bf, dL, bg int32
	var dM, bh, dN, dO, n, ap, bi, bj, dP, dQ, t, bk, aq, bl, bm, bn int32
	var dR, dS, dT, dU, bo, bp, bq, br, bs, dV, bt, dW, bu, dX, dY, o int32
	var dZ, d0, d1, d2, bv, bw, bx, by, bz, d3, bA, d4, bB, d5, d6, d int32
	var B, d7, bC, d8, bD, d9, ea, j, ar, bE, eb, ec, bF, bG, bH, ed int32
	var as, ac, bI, C, e, bJ, bK, bL, bM, S, ee, bN, bO, ef, bP, at int32
	var bQ, bR, eg, eh, ei, ej, U, au, bS, bT, ek, bU, bV, bW, V, av int32
	var bX, bY, ad, el, bZ, b0, b1, b2, em, en, eo, aw, ep, eq, b3, b4 int32
	var er, W, ax, b5, b6, p, b7, es, b8, et, b9, eu, ev, f, ew, ca int32
	var ex, cb, ey, ez, k, cc, eA, eB, cd, ce, cf, eC, ae, ay, cg, l int32
	var eD, eE, ch, af, ci, eF, eG, eH, eI, ag, cj, ck, cl, cm, cn, co int32
	var cp, cq, cr, cs, ct, eJ, cu, eK, cv, eL, eM, q, cw, cx, cy, eN int32
	var eO, ah, cz, az, cA, cB, cC, cD, cE, cF, cG, cH, x, u, y, z int32
	var A, cI, cJ, D, E, F, G, cK, cL, K, L, N, O, P, Q, cM int32
	var cN, R, ai, cO, cP, cQ, cR, r, cS, T, cT, cU, H, aj, cV, cW int32
	var cX, X int32
	var eP int64
	_, _ = c4, da
	aA = 0
	cY = m.G0
	c = cY - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aA
	cZ = m.G1
	eP = *(*int64)(unsafe.Add(a, uint32(cZ)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = eP
	if l3 == aA {
		goto y
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ak < 0 {
		goto d
	}
	if ak == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto ad
	default:
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 68398
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aa + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa + 107136
	c8 = m.G16
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, aa+106516, c)
	a = m.M
d:
	cX = m.G1
	Fn2071(m, cX+68369, 433, cX+2406)
	a = m.M
	X = 0
h:
	m.G0 = c + 64
	return X
A:
	if h != 0 {
		goto af
	}
	aH = m.G1
	Fn2071(m, aH+68369, 434, aH+2406)
	a = m.M
	H = 0
i:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if aj == 0 {
		X = H
		goto h
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cV {
		X = H
		goto h
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cW
	if cW != 0 {
		X = H
		goto h
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	X = H
	goto h
ag:
	db = m.Env.PyObject_GetAttr(m, b, aD)
	a = m.M
	h = db
	goto A
ah:
	if I == 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aF {
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aG
	if aG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto d
p:
	c5 = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[15])))
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if aE == 0 {
		goto ag
	}
	c7 = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, b, aD)
	a = m.M
	h = c7
	goto A
y:
	if l2 != 1 {
		goto ae
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aC {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aC + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = Z
	b = Z
	goto p
z:
	c0 = m.G1
	c1 = Fn2161(m, l3, l1+l2<<2, c+56, c+52, l2, ak, c0+68398)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if c1 < 0 {
		goto ah
	}
	if l2 != 0 {
		b = I
		goto p
	}
	if I != 0 {
		b = I
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Y + 68398
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = Y + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = Y + 107136
	c2 = m.G16
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_Format(m, c3, Y+106516, c+32)
	a = m.M
	goto d
ad:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aB {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aB + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = al
	goto z
af:
	dc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dd = m.G11
	if dc != dd {
		goto ak
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h)+8))
	de = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if aI <= de>>1 {
		goto al
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aJ
	df = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(df+aJ<<2)))
	g = dg
B:
	if g != 0 {
		goto am
	}
	am = 0
	x = am
	u = h
	y = am
	z = am
	A = 434
c:
	cI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cI {
		goto C
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cJ
	if cJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	if y == 0 {
		K = x
		L = z
		N = A
		goto f
	}
	D = x
	E = y
	F = z
	G = A
g:
	cK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cK {
		K = D
		L = F
		N = G
		goto f
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cL
	if cL != 0 {
		K = D
		L = F
		N = G
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	K = D
	L = F
	N = G
f:
	if K == 0 {
		R = L
		ai = N
		goto q
	}
	O = K
	P = L
	Q = N
j:
	cM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cM {
		R = P
		ai = Q
		goto q
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cN
	if cN != 0 {
		R = P
		ai = Q
		goto q
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	R = P
	ai = Q
q:
	if R == 0 {
		goto r
	}
	cO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cO {
		goto r
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cP
	if cP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
r:
	cQ = m.G1
	Fn2071(m, cQ+68369, ai, cQ+2406)
	a = m.M
	cR = 0
	if g != 0 {
		T = cR
		goto k
	}
	H = cR
	goto i
ak:
	di = Fn2215(m, h)
	a = m.M
	g = di
	goto B
al:
	dh = Fn2214(m, h)
	a = m.M
	g = dh
	goto B
k:
	cT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cT {
		H = T
		goto i
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cU
	if cU != 0 {
		H = T
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	H = T
	goto i
a:
	cS = m.G1
	Fn2071(m, cS+68369, r, cS+2406)
	a = m.M
	T = 0
	goto k
am:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto D
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	aM = 435
	dj = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[16])))
	v = m.Env.PyObject_RichCompare(m, g, dk, int32(3))
	a = m.M
	if v == 0 {
		r = aM
		goto a
	}
	dl = m.G26
	if v == dl {
		goto E
	}
	dm = m.G14
	if v == dm {
		goto E
	}
	dn = m.G5
	if v != dn {
		goto an
	}
E:
	do = m.G26
	an = base.B2i32(v == do)
ao:
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aN {
		goto F
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aO
	if aO != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	if an < 0 {
		r = aM
		goto a
	}
	if an == 0 {
		goto l
	}
	dq = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[15])))
	dr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(dr)+72))
	if aQ == 0 {
		goto ap
	}
	ds = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, b, aP)
	a = m.M
	w = ds
aq:
	if w != 0 {
		goto ar
	}
	r = 436
	goto a
an:
	dp = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	an = dp
	goto ao
l:
	dH = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[15])))
	dI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(dI)+72))
	if bc == 0 {
		goto as
	}
	dJ = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, b, bb)
	a = m.M
	J = dJ
at:
	if J != 0 {
		goto au
	}
	r = 437
	goto a
ap:
	dt = m.Env.PyObject_GetAttr(m, b, aP)
	a = m.M
	w = dt
	goto aq
ar:
	du = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[17])))
	dv = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(dv)+72))
	if aS == 0 {
		goto av
	}
	dw = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, w, aR)
	a = m.M
	i = dw
aw:
	if i != 0 {
		goto ax
	}
	aT = 0
	D = aT
	E = w
	F = aT
	G = 436
	goto g
av:
	dx = m.Env.PyObject_GetAttr(m, w, aR)
	a = m.M
	i = dx
	goto aw
ax:
	aU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aU {
		goto G
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aV
	if aV != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
G:
	dy = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dz = m.G13
	if dy != dz {
		goto ay
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aW {
		s = g
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aW + 1
	s = g
H:
	dA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(dA)+64))
	if aY == 0 {
		goto az
	}
	aZ = 436
	dB = m.G1
	dC = m.Env.Py_EnterRecursiveCall(m, dB+14034)
	a = m.M
	if dC == 0 {
		goto aA
	}
	a0 = 0
	x = a0
	u = i
	y = s
	z = a0
	A = aZ
	goto c
ay:
	aX = m.Env.PySequence_Tuple(m, g)
	a = m.M
	if aX != 0 {
		s = aX
		goto H
	}
	ao = 0
	x = ao
	u = i
	y = ao
	z = ao
	A = 436
	goto c
I:
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a5 {
		goto J
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a6
	if a6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
J:
	a7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a7 {
		goto K
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a8
	if a8 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
K:
	a9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a9 {
		goto l
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ba
	if ba != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto l
az:
	a3 = 0
	a4 = m.Env.PyObject_Call(m, i, s, a3)
	a = m.M
	if a4 != 0 {
		ab = a4
		goto I
	}
	x = a3
	u = i
	y = s
	z = 0
	A = 436
	goto c
aA:
	a1 = 0
	a2 = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, i, s, a1)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a2 != 0 {
		ab = a2
		goto I
	}
	dD = m.Env.PyErr_Occurred(m)
	a = m.M
	if dD != 0 {
		goto aB
	}
	dE = m.G1
	dF = m.G24
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	m.Env.PyErr_SetString(m, dG, dE+53068)
	a = m.M
aB:
	x = a1
	u = i
	y = s
	z = 0
	A = aZ
	goto c
as:
	dK = m.Env.PyObject_GetAttr(m, b, bb)
	a = m.M
	J = dK
	goto at
au:
	bd = m.Env.PyObject_Size(m, J)
	a = m.M
	if bd == -1 {
		O = J
		P = 0
		Q = 437
		goto j
	}
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < be {
		goto L
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bf
	if bf != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
L:
	if bd < 1 {
		goto e
	}
	dL = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[15])))
	dM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(dM)+72))
	if bh == 0 {
		goto aC
	}
	dN = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, b, bg)
	a = m.M
	n = dN
aD:
	ap = 438
	if n == 0 {
		r = ap
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bi {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bi + 1
aE:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bj
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = n
	t = m.Env.PyObject_VectorcallMethod(m, dQ, c+56, int32(-2147483647), bj)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bk {
		goto s
	}
	aq = bk + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	if aq != 0 {
		bm = aq
		goto aF
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bl {
		goto s
	}
	bm = bl
aF:
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bn
	if bn != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	if t == 0 {
		r = ap
		goto a
	}
	dR = m.G26
	if t == dR {
		goto M
	}
	dS = m.G14
	if t == dS {
		goto M
	}
	dT = m.G5
	if t != dT {
		goto aG
	}
M:
	dU = m.G26
	bq = base.B2i32(t == dU)
aH:
	br = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < br {
		goto N
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bs
	if bs != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
N:
	if bq == 0 {
		goto O
	}
	dV = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[19])))
	dW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dW)+72))
	if bu == 0 {
		goto aI
	}
	dX = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, b, bt)
	a = m.M
	o = dX
aJ:
	if o == 0 {
		r = ap
		goto a
	}
	dZ = m.G26
	if o == dZ {
		goto P
	}
	d0 = m.G14
	if o == d0 {
		goto P
	}
	d1 = m.G5
	if o != d1 {
		goto aK
	}
P:
	d2 = m.G26
	bx = base.B2i32(o == d2)
aL:
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < by {
		goto Q
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bz
	if bz != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Q:
	if bx == 0 {
		goto O
	}
	d3 = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[19])))
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(d4)+72))
	if bB == 0 {
		goto aM
	}
	d5 = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, b, bA)
	a = m.M
	d = d5
aN:
	if d != 0 {
		goto aO
	}
	r = 439
	goto a
e:
	eJ = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[15])))
	eK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(eK)+72))
	if cv == 0 {
		goto aP
	}
	eL = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, b, cu)
	a = m.M
	q = eL
aQ:
	cw = 442
	if q == 0 {
		r = cw
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cx {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = cx + 1
aR:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cy
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = q
	ah = m.Env.PyObject_VectorcallMethod(m, eO, c+56, int32(-2147483647), cy)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cz {
		goto t
	}
	az = cz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = az
	if az != 0 {
		cB = az
		goto aS
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cA {
		goto t
	}
	cB = cA
aS:
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cC
	if cC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	if ah == 0 {
		r = cw
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cD {
		goto R
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cE
	if cE != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
R:
	cF = m.G5
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < cG {
		T = cF
		goto k
	}
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(cH))) = cG + 1
	T = cH
	goto k
aC:
	dO = m.Env.PyObject_GetAttr(m, b, bg)
	a = m.M
	n = dO
	goto aD
aG:
	bo = 0
	bp = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if bo <= bp {
		bq = bp
		goto aH
	}
	K = t
	L = bo
	N = 438
	goto f
S:
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
	goto e
m:
	cp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cp {
		goto T
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cq
	if cq != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
T:
	cr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cr {
		goto e
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cs
	if cs != 0 {
		goto e
	}
	ct = d
	goto S
u:
	D = d
	E = e
	F = 0
	G = 439
	goto g
O:
	es = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[19])))
	et = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(et)+72))
	if b9 == 0 {
		goto aT
	}
	eu = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, b, b8)
	a = m.M
	f = eu
aU:
	if f != 0 {
		goto aV
	}
	r = 441
	goto a
aI:
	dY = m.Env.PyObject_GetAttr(m, b, bt)
	a = m.M
	o = dY
	goto aJ
aK:
	bv = 0
	bw = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if bv <= bw {
		bx = bw
		goto aL
	}
	K = o
	L = bv
	N = 438
	goto f
aM:
	d6 = m.Env.PyObject_GetAttr(m, b, bA)
	a = m.M
	d = d6
	goto aN
aO:
	B = Fn2168(m, d, -1, 1)
	a = m.M
	if B == 0 {
		O = d
		P = 0
		Q = 439
		goto j
	}
	d7 = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[15])))
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(d8)+72))
	if bD == 0 {
		goto aW
	}
	d9 = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, b, bC)
	a = m.M
	j = d9
aX:
	ar = 439
	bE = 0
	if j != 0 {
		goto aY
	}
	x = d
	u = B
	y = 0
	z = bE
	A = ar
	goto c
aW:
	ea = m.Env.PyObject_GetAttr(m, b, bC)
	a = m.M
	j = ea
	goto aX
aY:
	eb = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ec = m.G33
	if eb != ec {
		goto aZ
	}
	bF = *(*int32)(unsafe.Add(a, uint32(j)))
	if bF <= 1073741823 {
		goto a0
	}
	C = j
v:
	e = m.Env.PyNumber_InPlaceAdd(m, B, C)
	a = m.M
	if e != 0 {
		goto a1
	}
	x = d
	u = B
	y = 0
	z = C
	A = ar
	goto c
U:
	if 1073741823 < as {
		C = ac
		goto v
	}
	bI = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bI
	if bI != 0 {
		C = ac
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	C = ac
	goto v
aZ:
	bH = m.Env.PyObject_Str(m, j)
	a = m.M
	if bH == 0 {
		x = d
		u = B
		y = j
		z = bE
		A = ar
		goto c
	}
	ed = *(*int32)(unsafe.Add(a, uint32(j)))
	as = ed
	ac = bH
	goto U
a0:
	bG = bF + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = bG
	as = bG
	ac = j
	goto U
a1:
	bJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bJ {
		goto V
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bK
	if bK != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
V:
	bL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bL {
		goto W
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bM
	if bM != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
W:
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ee = m.G11
	if S != ee {
		goto a2
	}
	bN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bN == 0 {
		goto n
	}
	bO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bO {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bO + 1
a3:
	ef = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bP = ef + bN<<2 + -4
	at = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = e
	bQ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bQ {
		goto m
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = bR
	if bR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	goto m
b:
	b7 = 0
	if b7 <= p {
		goto m
	}
	D = d
	E = e
	F = b7
	G = 439
	goto g
n:
	W = m.Env.PyLong_FromSsize_t(m, int32(-1))
	a = m.M
	if W == 0 {
		goto u
	}
	ax = m.Env.PyObject_SetItem(m, d, W, e)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b5 {
		p = ax
		goto b
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b6
	if b6 != 0 {
		p = ax
		goto b
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	p = ax
	goto b
a2:
	eg = m.G9
	if S != eg {
		goto a4
	}
	eh = m.G9
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+56))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+8))
	U = m.Env.PyLong_FromSsize_t(m, int32(-1))
	a = m.M
	if U == 0 {
		goto u
	}
	au = m.T0[ej].(func(*base.Module, int32, int32, int32) int32)(m, d, U, e)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bS {
		p = au
		goto b
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bT
	if bT != 0 {
		p = au
		goto b
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	p = au
	goto b
a4:
	ek = *(*int32)(unsafe.Add(a, uint32(S)+84))
	bU = ek & 96
	if bU == 32 {
		goto w
	}
	bV = *(*int32)(unsafe.Add(a, uint32(S)+56))
	if bV == 0 {
		goto w
	}
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	if bW == 0 {
		goto w
	}
	V = m.Env.PyLong_FromSsize_t(m, int32(-1))
	a = m.M
	if V == 0 {
		goto u
	}
	av = m.T0[bW].(func(*base.Module, int32, int32, int32) int32)(m, d, V, e)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bX {
		p = av
		goto b
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bY
	if bY != 0 {
		p = av
		goto b
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	p = av
	goto b
w:
	ad = *(*int32)(unsafe.Add(a, uint32(S)+52))
	if ad == 0 {
		goto X
	}
	el = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	if el == 0 {
		goto X
	}
	bZ = -1
	b0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if b0 == 0 {
		aw = bZ
		goto Y
	}
	b1 = 0
	b2 = m.T0[b0].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if b2 < b1 {
		goto a5
	}
	aw = b2 + -1
Y:
	ep = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	eq = m.T0[ep].(func(*base.Module, int32, int32, int32) int32)(m, d, aw, e)
	a = m.M
	p = eq
	goto b
X:
	if bU != 32 {
		goto n
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(S)+56))
	if b3 == 0 {
		goto n
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	if b4 == 0 {
		goto n
	}
	er = Fn2216(m, d, b4, -1, e)
	a = m.M
	p = er
	goto b
a5:
	em = m.G40
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_ExceptionMatches(m, en)
	a = m.M
	if eo == 0 {
		D = d
		E = e
		F = b1
		G = 439
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	aw = bZ
	goto Y
aT:
	ev = m.Env.PyObject_GetAttr(m, b, b8)
	a = m.M
	f = ev
	goto aU
aV:
	ew = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[15])))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(ex)+72))
	if cb == 0 {
		goto a6
	}
	ey = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, b, ca)
	a = m.M
	k = ey
a7:
	cc = 441
	if k != 0 {
		goto a8
	}
	O = f
	P = 0
	Q = cc
	goto j
a6:
	ez = m.Env.PyObject_GetAttr(m, b, ca)
	a = m.M
	k = ez
	goto a7
a8:
	eA = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eB = m.G33
	if eA != eB {
		goto a9
	}
	cd = *(*int32)(unsafe.Add(a, uint32(k)))
	if cd <= 1073741823 {
		goto ba
	}
	l = k
x:
	eD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eE = m.G11
	if eD != eE {
		goto bb
	}
	ch = *(*int32)(unsafe.Add(a, uint32(f)+16))
	af = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ch <= af {
		goto Z
	}
	if af <= ch>>1 {
		goto Z
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ci {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ci + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = af + 1
	eF = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(eF+af<<2))) = l
o:
	cl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cl {
		goto aa
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cm
	if cm != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aa:
	cn = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cn {
		goto e
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = co
	if co != 0 {
		goto e
	}
	ct = l
	goto S
ab:
	if 1073741823 < ay {
		l = ae
		goto x
	}
	cg = ay + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cg
	if cg != 0 {
		l = ae
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	l = ae
	goto x
a9:
	cf = m.Env.PyObject_Str(m, k)
	a = m.M
	if cf != 0 {
		goto bd
	}
	D = f
	E = k
	F = 0
	G = 441
	goto g
ba:
	ce = cd + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = ce
	ae = k
	ay = ce
	goto ab
bd:
	eC = *(*int32)(unsafe.Add(a, uint32(k)))
	ae = cf
	ay = eC
	goto ab
be:
	cj = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cj {
		goto o
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ck
	if ck != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto o
ac:
	O = f
	P = l
	Q = cc
	goto j
bb:
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = f
	ag = m.Env.PyObject_VectorcallMethod(m, eI, c+56, int32(-2147483646), int32(0))
	a = m.M
	if ag != 0 {
		goto be
	}
	goto ac
Z:
	eG = m.Env.PyList_Append(m, f, l)
	a = m.M
	if eG < 0 {
		goto ac
	}
	goto o
aP:
	eM = m.Env.PyObject_GetAttr(m, b, cu)
	a = m.M
	q = eM
	goto aQ
}
func Fn3697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, dD, b, dE, aL, aM, ba, dF, dG, G, ag, dH, dI, dJ, ah, bb int32
	var o, ai, e, aj, dK, dL, dM, bc, bd, be, dN, bf, dO, bg, dP, dQ int32
	var d, ak, al, dR, bh, dS, dT, dU, bi, dV, dW, bj, dX, bk, bl, bm int32
	var bn, H, bo, bp, dY, dZ, aN, aO, bq, br, d0, am, an, aP, aQ, V int32
	var I, bs, bt, p, bu, bv, bw, f, q, r, h, c, bx, d1, aR, by int32
	var bz, bA, N, bB, bC, d2, bD, d3, bE, d4, d5, J, bF, bG, bH, aS int32
	var bI, d6, aT, d7, W, bJ, bK, d8, d9, ea, bL, g, bM, eb, aU, ec int32
	var X, bN, bO, ed, ee, ef, bP, ao, Y, K, eg, bQ, eh, ei, ej, ek int32
	var ap, aV, bR, bS, bT, bU, Z, bV, bW, bX, bY, el, aq, bZ, b0, b1 int32
	var b2, b3, b4, aW, i, em, en, eo, ep, b5, b6, b7, b8, b9, ca, cb int32
	var cc, cd, ce, eq, aX, er, aa, cf, cg, es, et, eu, ch, j, ev, ew int32
	var aY, aZ, ci, cj, ck, cl, ab, O, cm, cn, co, ex, cp, cq, cr, cs int32
	var a0, k, ey, ez, eA, eB, ct, cu, cv, cw, eC, cx, eD, cy, eE, eF int32
	var ar, cz, cA, a1, a2, cB, eG, cC, eH, eI, cD, eJ, cE, eK, eL, l int32
	var cF, eM, a3, eN, ac, cG, cH, eO, eP, eQ, cI, n, eR, eS, a4, a5 int32
	var cJ, cK, cL, cM, P, L, cN, cO, eT, ad, cP, eU, cQ, cR, a6, cS int32
	var cT, cU, cV, s, cW, cX, cY, cZ, as, c0, eV, eW, a7, c1, c2, c3 int32
	var c4, c5, c6, c7, t, u, v, w, x, c8, c9, da, db, dc, dd, at int32
	var au, av, aw, ax, ay, az, aA, de, df, aB, aC, Q, R, y, z, S int32
	var T, ae, U, A, aD, dg, dh, aE, di, dj, dk, dl, dm, dn, do, dp int32
	var dq, eX, aF, a8, aG, aH, aI, aJ, dr, B, C, D, E, F, ds, dt int32
	var du, dv, dw, dx, dy, dz, aK, dA, dB, dC, af int32
	var eY int64
	_, _, _ = dJ, dM, dU
	a9 = 0
	dD = m.G0
	b = dD - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a9
	dE = m.G1
	eY = *(*int64)(unsafe.Add(a, uint32(dE)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eY
	if l3 == a9 {
		goto B
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aL < 0 {
		goto b
	}
	if aL == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto ag
	default:
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj + 27956
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aj + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aj + 107136
	dK = m.G16
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_Format(m, dL, aj+106516, b+16)
	a = m.M
b:
	dC = m.G1
	Fn3552(m, dC+27937, 458, dC+3459)
	a = m.M
	af = 0
f:
	m.G0 = b + 112
	return af
c:
	if B == 0 {
		goto i
	}
	ds = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ds {
		goto i
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dt
	if dt != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	if D == 0 {
		goto j
	}
	du = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < du {
		goto j
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dv
	if dv != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	if E == 0 {
		goto k
	}
	dw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dw {
		goto k
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dx
	if dx != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	if F == 0 {
		goto l
	}
	dy = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dy {
		goto l
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dz
	if dz != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aK == 0 {
		af = C
		goto f
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dA {
		af = C
		goto f
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dB
	if dB != 0 {
		af = C
		goto f
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	af = C
	goto f
D:
	if 1073741823 < a8 {
		B = aF
		C = aG
		D = aH
		E = aI
		F = aJ
		goto c
	}
	dr = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dr
	if dr != 0 {
		B = aF
		C = aG
		D = aH
		E = aI
		F = aJ
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	B = aF
	C = aG
	D = aH
	E = aI
	F = aJ
	goto c
d:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aD == 0 {
		goto m
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dg {
		goto m
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dh
	if dh != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
m:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aE == 0 {
		goto n
	}
	di = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < di {
		goto n
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dj
	if dj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
n:
	if y == 0 {
		goto o
	}
	dk = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dk {
		goto o
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dl
	if dl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	if z == 0 {
		goto p
	}
	dm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dm {
		goto p
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dn
	if dn != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
p:
	if A == 0 {
		goto q
	}
	do = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < do {
		goto q
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dp
	if dp != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	dq = m.G1
	Fn3552(m, dq+27937, ae, dq+3459)
	a = m.M
	if e != 0 {
		goto ai
	}
	B = R
	C = 0
	D = S
	E = T
	F = U
	goto c
g:
	Q = 0
	R = aB
	y = Q
	z = Q
	S = Q
	T = Q
	ae = aC
	U = Q
	A = Q
	goto d
aj:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = be
	dN = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[23])))
	dO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if bg == be {
		goto ak
	}
	dP = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, o, bf)
	a = m.M
	d = dP
al:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	ak = 460
	al = 0
	if d == al {
		aB = al
		aC = ak
		goto g
	}
	dR = m.G5
	if d != dR {
		goto am
	}
	bh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bh + 21168
	dS = m.G4
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, bh+106776, b)
	a = m.M
	aB = al
	aC = ak
	goto g
an:
	if G == 0 {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bc {
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bd
	if bd != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto b
r:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ai
	e = m.Env.PyList_New(m, ai)
	a = m.M
	if e != 0 {
		goto aj
	}
	aB = ai
	aC = 459
	goto g
B:
	if l2 != 1 {
		goto ah
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	bb = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bb {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bb + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	o = ah
	goto r
C:
	dF = m.G1
	dG = Fn3650(m, l3, l1+l2<<2, b+80, b+76, l2, aL, dF+27956)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if dG < 0 {
		goto an
	}
	if l2 != 0 {
		o = G
		goto r
	}
	if G != 0 {
		o = G
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag + 27956
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ag + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag + 107136
	dH = m.G16
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_Format(m, dI, ag+106516, b+48)
	a = m.M
	goto b
ag:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ba {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = ba + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aM
	goto C
ak:
	dQ = m.Env.PyObject_GetAttr(m, o, bf)
	a = m.M
	d = dQ
	goto al
am:
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dV = m.G9
	dW = m.G1
	if bi == dV {
		goto aq
	}
	bj = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[24])))
	dX = m.G10
	if bi != dX {
		goto ar
	}
aq:
	bk = m.Env.PyDict_Size(m, d)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if bl <= 1073741823 {
		goto as
	}
	aP = bk
	aQ = 1
	V = d
E:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = V
	I = 0
	if V == I {
		R = al
		y = I
		z = I
		S = I
		T = I
		ae = ak
		U = I
		A = I
		goto d
	}
	bs = aP
	bt = aQ
	p = V
at:
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bu {
		goto F
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bv
	if bv != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	bw = b + 84
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	q = f
	r = f
	h = f
	c = f
au:
	bx = 0
	d1 = Fn3677(m, p, bs, b+108, b+100, b+104, bt)
	a = m.M
	switch d1 + 1 {
	case 0:
		at = q
		au = bx
		av = bx
		aw = r
		ax = h
		ay = 460
		az = c
		aA = f
		goto av
	case 1:
		goto aw
	default:
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if q == 0 {
		goto s
	}
	by = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < by {
		goto s
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bz
	if bz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bA
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r == bA {
		goto t
	}
	bB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bB {
		goto t
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bC
	if bC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	d2 = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[25])))
	d3 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(d3)+72))
	if bE == 0 {
		goto ax
	}
	d4 = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, N, bD)
	a = m.M
	J = d4
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	if J != 0 {
		goto az
	}
	bF = 0
	c8 = bF
	c9 = bF
	da = h
	db = 461
	dc = c
	dd = f
aA:
	at = aR
	au = c8
	av = c9
	aw = N
	ax = da
	ay = db
	az = dc
	aA = dd
av:
	de = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < de {
		R = at
		y = au
		z = av
		S = aw
		T = ax
		ae = ay
		U = az
		A = aA
		goto d
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = df
	if df != 0 {
		R = at
		y = au
		z = av
		S = aw
		T = ax
		ae = ay
		U = az
		A = aA
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	R = at
	y = au
	z = av
	S = aw
	T = ax
	ae = ay
	U = az
	A = aA
	goto d
G:
	bs = 0
	bt = bn
	p = H
	goto at
ar:
	if bj == 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	bn = 0
	H = m.Env.PyObject_VectorcallMethod(m, bj, b+80, int32(-2147483647), bn)
	a = m.M
	if H != 0 {
		goto aC
	}
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bo
	aB = bo
	aC = ak
	goto g
as:
	bm = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bl + bm
	aP = bk
	aQ = bm
	V = d
	goto E
h:
	aP = am
	aQ = 0
	V = an
	goto E
aB:
	d0 = m.Env.PyObject_GetIter(m, d)
	a = m.M
	am = 0
	an = d0
	goto h
aC:
	bp = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dY = m.G13
	if bp == dY {
		goto G
	}
	dZ = m.G11
	if bp == dZ {
		goto G
	}
	aN = m.Env.PyObject_GetIter(m, H)
	a = m.M
	aO = 0
	bq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bq {
		am = aO
		an = aN
		goto h
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = br
	if br != 0 {
		am = aO
		an = aN
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	am = aO
	an = aN
	goto h
a:
	c8 = t
	c9 = u
	da = J
	db = v
	dc = w
	dd = x
	goto aA
H:
	c7 = 0
	t = c7
	u = c7
	v = c5
	w = c
	x = c6
	goto a
I:
	c5 = 462
	c6 = f
	goto H
J:
	t = g
	u = 0
	v = 462
	w = c
	x = f
	goto a
u:
	c4 = 0
	t = aW
	u = c4
	v = Y
	w = c
	x = c4
	goto a
aD:
	c3 = 0
	t = aW
	u = c3
	v = 467
	w = l
	x = c3
	goto a
e:
	cF = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[26])))
	a3 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[27])))
	eN = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, eM, a3, eN)
	a = m.M
	if ac == 0 {
		goto aE
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cG {
		n = ac
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cG + 1
	n = ac
K:
	eR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eS = m.G32
	if eR == eS {
		goto aF
	}
	P = n
	L = 0
	cN = -2147483648
	cO = b + 80 | 4
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	eT = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	if ad != 0 {
		goto aH
	}
	cX = P
	cY = L
aI:
	t = cX
	u = 0
	v = 467
	w = l
	x = cY
	goto a
L:
	eG = m.G5
	cC = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < cC {
		goto aJ
	}
	eH = m.G5
	*(*int32)(unsafe.Add(a, uint32(eH))) = cC + 1
aJ:
	eI = m.G5
	if c == 0 {
		l = eI
		goto e
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	eJ = m.G5
	if 1073741823 < cD {
		l = eJ
		goto e
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cE
	eK = m.G5
	if cE != 0 {
		l = eK
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	eL = m.G5
	l = eL
	goto e
v:
	cB = 0
	t = cB
	u = a1
	v = a2
	w = c
	x = cB
	goto a
M:
	cc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cc {
		goto N
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cd
	if cd != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if cb != 0 {
		goto L
	}
	ce = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[26])))
	aX = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[29])))
	er = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, eq, aX, er)
	a = m.M
	if aa == 0 {
		goto aK
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cf {
		j = aa
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cf + 1
	j = aa
O:
	ev = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ew = m.G32
	if ev == ew {
		goto aL
	}
	ab = j
	O = 0
	cm = -2147483647
	cn = bw
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O
	co = 0
	ex = Fn3548(m, ab, cn, cm, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ex
	if O == co {
		goto w
	}
	cp = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cp {
		goto w
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cq
	if cq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
w:
	cr = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cr {
		goto P
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cs
	if cs != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
P:
	a0 = 0
	k = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if k == a0 {
		a1 = a0
		a2 = Y
		goto v
	}
	ey = m.G26
	if k == ey {
		goto Q
	}
	ez = m.G14
	if k == ez {
		goto Q
	}
	eA = m.G5
	if k != eA {
		goto aN
	}
Q:
	eB = m.G26
	cu = base.B2i32(k == eB)
aO:
	cv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cv {
		goto R
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cw
	if cw != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if cu != 0 {
		goto L
	}
	eC = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[30])))
	eD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(eD)+72))
	if cy == 0 {
		goto aP
	}
	eE = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, o, cx)
	a = m.M
	ar = eE
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ar
	if ar != 0 {
		goto aR
	}
	a1 = a0
	a2 = 465
	goto v
aw:
	b7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b7 {
		goto S
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b8
	if b8 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
S:
	b9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if b9 <= 1073741823 {
		goto aS
	}
	B = q
	C = e
	D = r
	E = h
	F = c
	goto c
ax:
	d5 = m.Env.PyObject_GetAttr(m, N, bD)
	a = m.M
	J = d5
	goto ay
az:
	if h == 0 {
		goto x
	}
	bG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bG {
		goto x
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bH
	if bH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aS
	bI = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[26])))
	aT = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[31])))
	d7 = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, d6, aT, d7)
	a = m.M
	if W == aS {
		goto aT
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bJ {
		g = W
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bJ + 1
	g = W
T:
	bM = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[26])))
	aU = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[32])))
	ec = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, eb, aU, ec)
	a = m.M
	if X == 0 {
		goto aU
	}
	bN = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bN {
		ao = X
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bN + 1
	ao = X
U:
	Y = 462
	K = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if K == 0 {
		t = g
		u = ao
		v = Y
		w = c
		x = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = ao
	eg = m.G9
	bQ = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < bQ {
		goto aV
	}
	eh = m.G9
	*(*int32)(unsafe.Add(a, uint32(eh))) = bQ + 1
aV:
	ei = m.G9
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ek = m.G32
	if ej == ek {
		goto aW
	}
	Z = g
	bV = 0
	bW = -2147483646
	bX = bw
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bV
	bY = 0
	el = Fn3548(m, Z, bX, bW, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = el
	aq = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aq == bY {
		goto y
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bZ {
		goto y
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = b0
	if b0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b1 {
		goto V
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b2
	if b2 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
V:
	b3 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b3 {
		goto W
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b4
	if b4 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
W:
	aW = 0
	i = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if i == aW {
		goto u
	}
	em = m.G26
	if i == em {
		goto X
	}
	en = m.G14
	if i == en {
		goto X
	}
	eo = m.G5
	if i != eo {
		goto aY
	}
X:
	ep = m.G26
	cb = base.B2i32(i == ep)
	goto M
aT:
	bK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bK == 0 {
		goto aZ
	}
	d8 = m.G20
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_GivenExceptionMatches(m, bK, d9)
	a = m.M
	if ea == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	bL = Fn3555(m, aT)
	a = m.M
	if bL == 0 {
		goto I
	}
	g = bL
	goto T
aU:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto a0
	}
	ed = m.G20
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_GivenExceptionMatches(m, bO, ee)
	a = m.M
	if ef == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a0:
	bP = Fn3555(m, aU)
	a = m.M
	if bP == 0 {
		goto J
	}
	ao = bP
	goto U
aW:
	ap = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ap
	aV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bR {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bR + 1
a1:
	bS = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bS {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bS + 1
a2:
	bT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bT {
		goto Y
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bU
	if bU != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	Z = aV
	bV = ap
	bW = 3
	bX = b + 80
	goto aX
aY:
	b5 = 0
	b6 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if b5 <= b6 {
		cb = b6
		goto M
	}
	a1 = b5
	a2 = Y
	goto v
aS:
	ca = b9 + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ca
	aF = q
	a8 = ca
	aG = e
	aH = r
	aI = h
	aJ = c
	goto D
aK:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto a3
	}
	es = m.G20
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = m.Env.PyErr_GivenExceptionMatches(m, cg, et)
	a = m.M
	if eu == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	ch = Fn3555(m, aX)
	a = m.M
	if ch == 0 {
		goto u
	}
	j = ch
	goto O
aL:
	aY = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ci {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ci + 1
a4:
	cj = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cj {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cj + 1
a5:
	ck = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ck {
		goto Z
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cl
	if cl != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Z:
	ab = aY
	O = aZ
	cm = 2
	cn = b + 80
	goto aM
aN:
	ct = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= ct {
		cu = ct
		goto aO
	}
	c5 = Y
	c6 = 0
	goto H
aP:
	eF = m.Env.PyObject_GetAttr(m, o, cx)
	a = m.M
	ar = eF
	goto aQ
aR:
	if c == 0 {
		goto z
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cz {
		goto z
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cA
	if cA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	l = ar
	goto e
aa:
	goto aD
aE:
	cH = m.Env.PyErr_Occurred(m)
	a = m.M
	if cH == 0 {
		goto a6
	}
	eO = m.G20
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_GivenExceptionMatches(m, cH, eP)
	a = m.M
	if eQ == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a6:
	cI = Fn3555(m, a3)
	a = m.M
	if cI == 0 {
		goto aa
	}
	n = cI
	goto K
aF:
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cJ {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cJ + 1
a7:
	cK = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < cK {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = cK + 1
a8:
	cL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cL {
		goto ab
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cM
	if cM != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ab:
	P = a4
	L = a5
	cN = 1
	cO = b + 80
	goto aG
a9:
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	as = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cZ <= as {
		goto ac
	}
	if as <= cZ>>1 {
		goto ac
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = c0 + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = as + 1
	eV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(eV+as<<2))) = s
bb:
	c1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c1 {
		goto ad
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c2
	if c2 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	q = aR
	r = N
	h = J
	c = l
	goto au
aH:
	cP = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cP {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cP + 1
bc:
	eU = m.Env.PyObject_Vectorcall(m, P, cO, cN, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eU
	if L == 0 {
		goto A
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cQ {
		goto A
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cR
	if cR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
A:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cS = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cS {
		goto ae
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = cT
	if cT != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	cU = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cU {
		goto af
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cV
	if cV != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
af:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s != 0 {
		goto a9
	}
	cW = 0
	cX = cW
	cY = cW
	goto aI
ac:
	eW = m.Env.PyList_Append(m, e, s)
	a = m.M
	if eW != -1 {
		goto bb
	}
	a7 = 0
	t = a7
	u = a7
	v = 466
	w = l
	x = a7
	goto a
ai:
	eX = *(*int32)(unsafe.Add(a, uint32(e)))
	aF = R
	a8 = eX
	aG = 0
	aH = S
	aI = T
	aJ = U
	goto D
}
func Fn5002(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dk, b, aF, dl, aG, aY, dm, dn, d, c, aZ, aH, am, a0, do, dp int32
	var dq, dr, ds, a1, a2, aI, dt, du, dv, dw, a3, a4, dx, dy, dz, a5 int32
	var dA, a6, dB, dC, g, a7, dD, aJ, dE, V, a8, a9, dF, dG, dH, ba int32
	var n, dI, bb, dJ, bc, dK, dL, o, an, bd, be, bf, dM, aK, dN, W int32
	var bg, bh, dO, dP, dQ, bi, ao, dR, dS, dT, p, dU, bj, dV, bk, dW int32
	var dX, A, bl, bm, bn, dY, ap, bo, bp, bq, br, bs, bt, aq, bu, dZ int32
	var aL, d0, X, bv, bw, bx, d1, d2, d3, aM, d4, aN, Y, by, d5, bz int32
	var d6, bA, d7, d8, h, bB, bC, bD, d9, ea, k, bE, aO, bF, bG, bH int32
	var eb, ec, ed, ee, bI, bJ, bK, bL, bM, ef, bN, eg, aP, eh, Z, bO int32
	var bP, ei, ej, ek, bQ, el, aQ, em, aa, bR, bS, en, eo, ep, bT, l int32
	var eq, bU, er, bV, es, et, B, bW, eu, ev, aR, aS, bX, bY, bZ, b0 int32
	var ab, b1, C, b2, b3, i, b4, b5, b6, b7, b8, b9, ca, cb, ew, cc int32
	var ex, cd, ey, ez, q, eA, ce, eB, cf, eC, eD, j, cg, ch, eE, eF int32
	var eG, eH, ci, cj, ck, cl, cm, D, cn, eI, eJ, s, co, eK, t, cp int32
	var aT, ar, cq, cr, eL, eM, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB int32
	var r, eN, eO, aU, aV, cC, cD, cE, cF, cG, cH, u, E, eP, v, cI int32
	var aW, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, as, eQ, at, eR, cS, eS int32
	var eT, ac, ad, ae, af, F, G, H, I, J, aX, cT, cU, K, L, N int32
	var O, P, ag, ah, ai, aj, ak, cV, cW, Q, R, S, T, au, av, aw int32
	var ax, cX, cY, w, x, y, cZ, c0, e, f, c1, U, z, c2, c3, ay int32
	var c4, c5, az, c6, c7, aA, c8, c9, aB, da, db, aC, dc, dd, aD, de int32
	var df, aE, dg, dh, di, al int32
	var dj, eU, eV int64
	_, _, _ = ds, dw, dT
	dk = m.G0
	b = dk - 112
	m.G0 = b
	dj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dj
	aF = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dl
	eU = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eV
	if l3 == 0 {
		goto z
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aG < 0 {
		goto b
	}
	if aG == 0 {
		goto z
	}
	if l2 != 0 {
		goto A
	}
	aY = 0
	dm = m.G1
	dn = Fn4926(m, l3, l1+l2<<2, b+80, b+64, aY, aG, dm+76180)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dn < aY {
		goto af
	}
	if d != 0 {
		goto ag
	}
	am = b + 80
k:
	a0 = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(am)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a0 + 76180
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dp
	dq = m.G16
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.Env.PyErr_Format(m, dr, a0+96628, b+48)
	a = m.M
af:
	if d == 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		goto b
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	if a2 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
b:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aC == 0 {
		goto l
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dc {
		goto l
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dd
	if dd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
l:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aD == 0 {
		goto m
	}
	de = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < de {
		goto m
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = df
	if df != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
m:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aE == 0 {
		goto n
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dg {
		goto n
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dh
	if dh != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
n:
	di = m.G1
	Fn4659(m, di+76153, 925, di+1823)
	a = m.M
	al = 0
f:
	m.G0 = b + 112
	return al
g:
	c2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c2 {
		goto B
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = c3
	if c3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
B:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ay == 0 {
		goto o
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c4 {
		goto o
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = c5
	if c5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
o:
	az = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if az == 0 {
		goto p
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < c6 {
		goto p
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = c7
	if c7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
p:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aA == 0 {
		goto q
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < c8 {
		goto q
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = c9
	if c9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
q:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aB == 0 {
		al = z
		goto f
	}
	da = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < da {
		al = z
		goto f
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = db
	if db != 0 {
		al = z
		goto f
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	al = z
	goto f
a:
	c1 = m.G1
	Fn4659(m, c1+76153, f, c1+1823)
	a = m.M
	U = e
	z = 0
	goto g
h:
	if x == 0 {
		e = w
		f = y
		goto a
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cZ {
		e = w
		f = y
		goto a
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c0
	if c0 != 0 {
		e = w
		f = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	e = w
	f = y
	goto a
C:
	cX = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cX {
		w = au
		x = av
		y = aw
		goto h
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cY
	if cY != 0 {
		w = au
		x = av
		y = aw
		goto h
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	w = au
	x = av
	y = aw
	goto h
c:
	if T == 0 {
		w = Q
		x = R
		y = S
		goto h
	}
	au = Q
	av = R
	aw = S
	ax = T
	goto C
r:
	cV = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cV {
		Q = ag
		R = ai
		S = aj
		T = ak
		goto c
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cW
	if cW != 0 {
		Q = ag
		R = ai
		S = aj
		T = ak
		goto c
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	Q = ag
	R = ai
	S = aj
	T = ak
	goto c
d:
	if L == 0 {
		Q = K
		R = N
		S = O
		T = P
		goto c
	}
	ag = K
	ah = L
	ai = N
	aj = O
	ak = P
	goto r
i:
	aX = 0
	cT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cT {
		K = F
		L = G
		N = aX
		O = I
		P = J
		goto d
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cU
	if cU != 0 {
		K = F
		L = G
		N = aX
		O = I
		P = J
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	K = F
	L = G
	N = aX
	O = I
	P = J
	goto d
e:
	F = ac
	G = ad
	H = ae
	I = af
	J = 0
	goto i
D:
	ac = c
	ad = 0
	ae = g
	af = 929
	goto e
j:
	bu = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[37])))
	aL = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[38])))
	d0 = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, dZ, aL, d0)
	a = m.M
	if X == 0 {
		goto ah
	}
	bv = *(*int32)(unsafe.Add(a, uint32(X)))
	if bv < 1073741824 {
		goto ai
	}
	if c == X {
		goto s
	}
	D = c
t:
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cn {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cn + 1
aj:
	eI = m.G14
	eJ = m.G26
	if aq != 0 {
		goto ak
	}
	s = eI
al:
	co = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < co {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = co + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	eK = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[39])))
	if t != 0 {
		goto an
	}
	cA = d
	cB = s
ao:
	K = D
	L = cA
	N = cB
	O = 937
	P = 0
	goto d
u:
	dU = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[40])))
	dV = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if bk == 0 {
		goto ap
	}
	dW = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, p, bj)
	a = m.M
	A = dW
aq:
	if A == 0 {
		F = c
		G = p
		H = g
		I = an
		J = o
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bl {
		goto E
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bm
	if bm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
E:
	bn = m.Env.PyObject_IsInstance(m, g, o)
	a = m.M
	if bn != 0 {
		ap = bn
		goto ar
	}
	dY = m.Env.PyObject_IsInstance(m, g, A)
	a = m.M
	ap = dY
ar:
	bo = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bo {
		goto F
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bp
	if bp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	bq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bq {
		goto G
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = br
	if br != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bs {
		aq = ap
		goto j
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bt
	if bt != 0 {
		aq = ap
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aq = ap
	goto j
A:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ao + 76180
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ao + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ao + 29060
	dR = m.G16
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = m.Env.PyErr_Format(m, dS, ao+106516, b+16)
	a = m.M
	goto b
as:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= a3 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a3 + 1
at:
	a4 = 0
	dx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(dx)+87)))
	if dy&16 == a4 {
		aq = a4
		goto j
	}
	dz = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[41])))
	dA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(dA)+72))
	if a6 == 0 {
		goto au
	}
	dB = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, d, a5)
	a = m.M
	g = dB
av:
	if g != 0 {
		goto aw
	}
	e = c
	f = 929
	goto a
z:
	if l2 != 0 {
		goto A
	}
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aI + 76180
	dt = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dt
	du = m.G16
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_Format(m, dv, aI+96628, b)
	a = m.M
	goto b
ag:
	c = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if c == 0 {
		am = b + 80 | 4
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aZ == 0 {
		am = b + 80 | 8
		goto k
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aH != 0 {
		goto as
	}
	am = b + 80 | 12
	goto k
au:
	dC = m.Env.PyObject_GetAttr(m, d, a5)
	a = m.M
	g = dC
	goto av
aw:
	a7 = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[37])))
	aJ = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[42])))
	dE = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, dD, aJ, dE)
	a = m.M
	if V == 0 {
		goto ax
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < a8 {
		n = V
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = a8 + 1
	n = V
H:
	dI = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[43])))
	dJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(dJ)+72))
	if bc == 0 {
		goto ay
	}
	dK = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, n, bb)
	a = m.M
	o = dK
az:
	an = 929
	if o == 0 {
		ac = c
		ad = n
		ae = g
		af = an
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bd {
		goto I
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = be
	if be != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
I:
	bf = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[37])))
	aK = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[42])))
	dN = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, dM, aK, dN)
	a = m.M
	if W == 0 {
		goto aA
	}
	bg = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bg {
		p = W
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bg + 1
	p = W
	goto u
ax:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto aB
	}
	dF = m.G20
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_GivenExceptionMatches(m, a9, dG)
	a = m.M
	if dH == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	ba = Fn4666(m, aJ)
	a = m.M
	if ba == 0 {
		goto D
	}
	n = ba
	goto H
ay:
	dL = m.Env.PyObject_GetAttr(m, n, bb)
	a = m.M
	o = dL
	goto az
aA:
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto J
	}
	dO = m.G20
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_GivenExceptionMatches(m, bh, dP)
	a = m.M
	if dQ != 0 {
		goto aC
	}
	F = c
	G = 0
	H = g
	I = an
	J = o
	goto i
J:
	bi = Fn4666(m, aK)
	a = m.M
	if bi != 0 {
		p = bi
		goto u
	}
	F = c
	G = 0
	H = g
	I = an
	J = o
	goto i
aC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
ap:
	dX = m.Env.PyObject_GetAttr(m, p, bj)
	a = m.M
	A = dX
	goto aq
v:
	eN = *(*int32)(unsafe.Add(a, uint32(r)+4))
	eO = m.G32
	if eN == eO {
		goto aD
	}
	cG = -2147483648
	cH = b + 84
	u = 0
	E = r
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	eP = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[44])))
	if v == 0 {
		cQ = u
		cR = E
		goto aF
	}
	cI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cI {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cI + 1
aG:
	aW = m.Env.PyObject_Vectorcall(m, E, cH, cG, v)
	a = m.M
	if u == 0 {
		goto w
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cJ {
		goto w
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cK
	if cK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
w:
	cL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cL {
		goto K
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cM
	if cM != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
K:
	cN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cN {
		goto L
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cO
	if cO != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
L:
	if aW != 0 {
		goto aH
	}
	cP = 0
	cQ = cP
	cR = cP
aF:
	Q = c
	R = cQ
	S = 933
	T = cR
	goto c
an:
	cr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cr {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cr + 1
aI:
	eL = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[45])))
	cs = m.Env.PyObject_VectorcallMethod(m, eM, b+80, int32(-2147483645), t)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ct {
		goto M
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cu
	if cu != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	cv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cv {
		goto N
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cw
	if cw != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
N:
	cx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cx {
		goto O
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cy
	if cy != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
O:
	if cs != 0 {
		U = D
		z = cs
		goto g
	}
	cz = 0
	cA = cz
	cB = cz
	goto ao
aJ:
	cp = 0
	aT = m.Env.PyList_New(m, cp)
	a = m.M
	if aT != 0 {
		goto aK
	}
	e = i
	f = 936
	goto a
s:
	d5 = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[41])))
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(d6)+72))
	if bA == 0 {
		goto aL
	}
	d7 = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, d, bz)
	a = m.M
	h = d7
aM:
	bB = 932
	if h == 0 {
		e = c
		f = bB
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bC {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bC + 1
aN:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bD
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	k = m.Env.PyObject_VectorcallMethod(m, ea, b+80, int32(-2147483647), bD)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bE {
		goto x
	}
	aO = bE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aO
	if aO != 0 {
		bG = aO
		goto aO
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bF {
		goto x
	}
	bG = bF
aO:
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bH
	if bH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	if k == 0 {
		e = c
		f = bB
		goto a
	}
	eb = m.G26
	if k == eb {
		goto P
	}
	ec = m.G14
	if k == ec {
		goto P
	}
	ed = m.G5
	if k != ed {
		goto aP
	}
P:
	ee = m.G26
	bK = base.B2i32(k == ee)
aQ:
	bL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bL {
		goto Q
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bM
	if bM != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	ef = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[37])))
	if bK == 0 {
		goto aR
	}
	eg = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[47])))
	eh = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, bN, aP, eh)
	a = m.M
	if Z == 0 {
		goto aS
	}
	bO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bO {
		r = Z
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bO + 1
	r = Z
	goto v
R:
	if 1073741823 < aN {
		goto S
	}
	by = aN + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = by
	if by != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	if c == Y {
		goto s
	}
	D = c
	goto t
ah:
	bx = m.Env.PyErr_Occurred(m)
	a = m.M
	if bx == 0 {
		goto T
	}
	d1 = m.G20
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_GivenExceptionMatches(m, bx, d2)
	a = m.M
	if d3 != 0 {
		goto aT
	}
	e = c
	f = 931
	goto a
ai:
	bw = bv + 1
	*(*int32)(unsafe.Add(a, uint32(X))) = bw
	aN = bw
	Y = X
	goto R
T:
	aM = Fn4666(m, aL)
	a = m.M
	if aM != 0 {
		goto aU
	}
	e = c
	f = 931
	goto a
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
aU:
	d4 = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = d4
	Y = aM
	goto R
S:
	if c != Y {
		D = c
		goto t
	}
	goto s
aL:
	d8 = m.Env.PyObject_GetAttr(m, d, bz)
	a = m.M
	h = d8
	goto aM
aP:
	bI = 0
	bJ = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if bI <= bJ {
		bK = bJ
		goto aQ
	}
	ac = c
	ad = bI
	ae = k
	af = 932
	goto e
aR:
	el = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[48])))
	em = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, bN, aQ, em)
	a = m.M
	if aa == 0 {
		goto aV
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bR {
		l = aa
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bR + 1
	l = aa
U:
	eq = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[49])))
	er = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(er)+72))
	if bV == 0 {
		goto aW
	}
	es = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, d, bU)
	a = m.M
	B = es
aX:
	if B != 0 {
		goto aY
	}
	bW = 0
	ag = c
	ah = l
	ai = bW
	aj = 934
	ak = bW
	goto r
aS:
	bP = m.Env.PyErr_Occurred(m)
	a = m.M
	if bP == 0 {
		goto V
	}
	ei = m.G20
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_GivenExceptionMatches(m, bP, ej)
	a = m.M
	if ek != 0 {
		goto aZ
	}
	e = c
	f = 933
	goto a
V:
	bQ = Fn4666(m, aP)
	a = m.M
	if bQ != 0 {
		r = bQ
		goto v
	}
	e = c
	f = 933
	goto a
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
aV:
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS == 0 {
		goto W
	}
	en = m.G20
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = m.Env.PyErr_GivenExceptionMatches(m, bS, eo)
	a = m.M
	if ep != 0 {
		goto a0
	}
	e = c
	f = 934
	goto a
W:
	bT = Fn4666(m, aQ)
	a = m.M
	if bT != 0 {
		l = bT
		goto U
	}
	e = c
	f = 934
	goto a
a0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
aW:
	et = m.Env.PyObject_GetAttr(m, d, bU)
	a = m.M
	B = et
	goto aX
aY:
	eu = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ev = m.G32
	if eu == ev {
		goto a1
	}
	ab = l
	b1 = -2147483647
	C = 0
	b2 = b + 84
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	b3 = 0
	i = Fn4655(m, ab, b2, b1, b3)
	a = m.M
	if C == b3 {
		goto y
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b4 {
		goto y
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b5
	if b5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
y:
	b6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b6 {
		goto X
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b7
	if b7 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
X:
	b8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b8 {
		goto Y
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b9
	if b9 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
Y:
	if i != 0 {
		goto a3
	}
	e = c
	f = 934
	goto a
a1:
	aR = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bX {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bX + 1
a4:
	bY = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bY {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bY + 1
a5:
	bZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bZ {
		goto Z
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b0
	if b0 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Z:
	ab = aR
	b1 = 2
	C = aS
	b2 = b + 80
	goto a2
a3:
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ca {
		goto aa
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cb
	if cb != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	ew = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[41])))
	ex = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(ex)+72))
	if cd == 0 {
		goto a6
	}
	ey = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, d, cc)
	a = m.M
	q = ey
a7:
	if q != 0 {
		goto a8
	}
	e = i
	f = 935
	goto a
a6:
	ez = m.Env.PyObject_GetAttr(m, d, cc)
	a = m.M
	q = ez
	goto a7
a8:
	eA = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[50])))
	eB = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(eB)+72))
	if cf == 0 {
		goto a9
	}
	eC = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, q, ce)
	a = m.M
	j = eC
ba:
	if j != 0 {
		goto bb
	}
	ac = i
	ad = 0
	ae = q
	af = 935
	goto e
a9:
	eD = m.Env.PyObject_GetAttr(m, q, ce)
	a = m.M
	j = eD
	goto ba
bb:
	cg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cg {
		goto ab
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ch
	if ch != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ab:
	eE = m.G26
	if j == eE {
		goto ac
	}
	eF = m.G14
	if j == eF {
		goto ac
	}
	eG = m.G5
	if j != eG {
		goto bc
	}
ac:
	eH = m.G26
	ck = base.B2i32(j == eH)
bd:
	cl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cl {
		goto ad
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cm
	if cm != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ad:
	if ck == 0 {
		goto aJ
	}
	D = i
	goto t
bc:
	ci = 0
	cj = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if ci <= cj {
		ck = cj
		goto bd
	}
	K = i
	L = j
	N = 0
	O = 935
	P = ci
	goto d
ak:
	s = eJ
	goto al
aK:
	ar = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ar == 0 {
		ag = i
		ah = aT
		ai = cp
		aj = 936
		ak = 0
		goto r
	}
	cq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cq {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cq + 1
be:
	*(*int32)(unsafe.Add(a, uint32(ar)+20)) = aT
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = i
	U = i
	z = ar
	goto g
aD:
	aU = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cC {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cC + 1
bf:
	cD = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cD {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cD + 1
bg:
	cE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cE {
		goto ae
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cF
	if cF != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ae:
	cG = 1
	cH = b + 80
	u = aV
	E = aU
	goto aE
aH:
	as = m.Env.PyList_New(m, int32(1))
	a = m.M
	if as == 0 {
		ac = c
		ad = 0
		ae = aW
		af = 933
		goto e
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(as)+12))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = aW
	at = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if at == 0 {
		au = c
		av = 0
		aw = 933
		ax = as
		goto C
	}
	eR = m.G5
	cS = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < cS {
		goto bh
	}
	eS = m.G5
	*(*int32)(unsafe.Add(a, uint32(eS))) = cS + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(at)+20)) = as
	eT = m.G5
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = eT
	U = c
	z = at
	goto g
}
func Fn6795(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var br, dX, b, bs, a0, az, dY, dZ, w, bt, W, a1, bu, d0, d1, d2 int32
	var d3, d4, bv, bw, a2, d5, d6, d7, d8, bx, d9, a3, ea, X, by, bz int32
	var eb, ec, ed, bA, k, ee, ef, a4, a5, bB, bC, bD, bE, bF, s, x int32
	var bG, bH, eg, y, bI, c, bJ, bK, bL, bM, bN, bO, bP, eh, a6, bQ int32
	var bR, bS, bT, ei, ej, ek, el, d, a7, bU, em, en, bV, bW, bX, P int32
	var eo, bY, ep, a8, aA, aB, aC, bZ, f, aD, Y, a9, g, l, eq, er int32
	var b0, es, ba, b1, bb, b2, b3, bc, bd, b4, b5, et, eu, ev, b6, b7 int32
	var b8, ew, be, ex, Z, b9, ca, ey, ez, eA, cb, n, eB, eC, aa, ab int32
	var cc, cd, bf, bg, ce, cf, t, aE, z, aF, cg, j, ch, ci, cj, ck int32
	var aG, cl, eD, bh, eE, ac, cm, cn, eF, eG, eH, co, o, eI, eJ, ad int32
	var ae, cp, cq, bi, bj, cr, cs, u, aH, A, aI, ct, Q, cu, cv, cw int32
	var cx, af, cy, cz, cA, cB, v, aJ, cC, cD, eK, cE, eL, cF, eM, eN int32
	var e, cG, cH, eO, bk, eP, ag, cI, cJ, eQ, eR, eS, cK, p, eT, eU int32
	var bl, bm, cL, cM, cN, cO, cP, R, B, cQ, eV, C, cR, ah, cS, cT int32
	var cU, cV, cW, cX, cY, cZ, c0, c1, eW, eX, aK, c2, c3, c4, c5, c6 int32
	var c7, c8, c9, da, aL, eY, eZ, e0, db, i, dc, aM, dd, de, q, df int32
	var ai, aj, ak, al, am, an, ao, ap, dg, dh, di, dj, dk, dl, dm, dn int32
	var do, dp, aN, aO, aP, aQ, aR, aS, aT, dq, dr, ds, dt, D, E, F int32
	var G, H, I, J, du, dv, K, aq, L, ar, aU, N, dw, dx, dy, dz int32
	var dA, dB, dC, O, S, T, U, V, dD, bn, bo, bp, as, bq, dE, dF int32
	var at, au, av, aw, dG, dH, dI, dJ, dK, dL, r, h, aV, dM, dN, aW int32
	var dO, dP, aX, dQ, dR, aY, dS, dT, aZ, dU, dV, dW, ax, ay int32
	var e1, e2 int64
	_, _, _ = d4, d8, e0
	br = 0
	dX = m.G0
	b = dX - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bs = m.G1
	e1 = *(*int64)(unsafe.Add(a, uint32(bs)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(bs)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e2
	if l3 == br {
		goto C
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a0 < 0 {
		goto a
	}
	if a0 == 0 {
		goto C
	}
	if l2 != 0 {
		goto D
	}
	az = 0
	dY = m.G1
	dZ = Fn6687(m, l3, l1+l2<<2, b+80, az, b+64, az, a0, dY+26555, az)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dZ < az {
		goto al
	}
	if w != 0 {
		goto am
	}
	a1 = b + 80
E:
	bu = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(a1)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bu + 26555
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d1
	d2 = m.G16
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_Format(m, d3, bu+96628, b+48)
	a = m.M
al:
	if w == 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bv {
		goto a
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bw
	if bw != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
a:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aY == 0 {
		goto h
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < dS {
		goto h
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = dT
	if dT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
h:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aZ == 0 {
		goto i
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dU {
		goto i
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dV
	if dV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
i:
	dW = m.G1
	Fn6255(m, dW+26539, 956, dW+2714)
	a = m.M
	ax = 0
	ay = b
e:
	m.G0 = ay + 96
	return ax
b:
	aV = *(*int32)(unsafe.Add(a, uint32(h)+64))
	if aV == 0 {
		goto j
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dM {
		goto j
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = dN
	if dN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
j:
	aW = *(*int32)(unsafe.Add(a, uint32(h)+68))
	if aW == 0 {
		goto k
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dO {
		goto k
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = dP
	if dP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
k:
	aX = *(*int32)(unsafe.Add(a, uint32(h)+72))
	if aX == 0 {
		ax = r
		ay = h
		goto e
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dQ {
		ax = r
		ay = h
		goto e
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = dR
	if dR != 0 {
		ax = r
		ay = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	ax = r
	ay = h
	goto e
F:
	if aw == 0 {
		goto l
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dG {
		goto l
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dH
	if dH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
l:
	if au == 0 {
		goto m
	}
	dI = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dI {
		goto m
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dJ
	if dJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
m:
	if at == 0 {
		r = av
		h = b
		goto b
	}
	dK = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dK {
		r = av
		h = b
		goto b
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dL
	if dL != 0 {
		r = av
		h = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	r = av
	h = b
	goto b
n:
	dE = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dE {
		goto G
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dF
	if dF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
G:
	at = bp
	au = bn
	av = bq
	aw = bo
	goto F
c:
	dD = m.G1
	Fn6255(m, dD+26539, S, dD+2714)
	a = m.M
	bn = T
	bo = U
	bp = V
	as = c
	bq = 0
	goto n
f:
	if K == 0 {
		goto o
	}
	dw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dw {
		goto o
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dx
	if dx != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
o:
	if N == 0 {
		goto p
	}
	dy = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dy {
		goto p
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dz
	if dz != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
p:
	if L == 0 {
		goto q
	}
	dA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dA {
		goto q
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dB
	if dB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
q:
	dC = m.G1
	Fn6255(m, dC+26539, aU, dC+2714)
	a = m.M
	O = 0
	if ar == O {
		at = O
		au = O
		av = O
		aw = aq
		goto F
	}
	bn = O
	bo = aq
	bp = O
	as = ar
	bq = O
	goto n
d:
	du = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < du {
		K = D
		aq = E
		L = G
		ar = H
		aU = I
		N = J
		goto f
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dv
	if dv != 0 {
		K = D
		aq = E
		L = G
		ar = H
		aU = I
		N = J
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	K = D
	aq = E
	L = G
	ar = H
	aU = I
	N = J
	goto f
H:
	dt = 0
	D = dq
	E = dr
	F = f
	G = dt
	H = c
	I = ds
	J = dt
	goto d
I:
	dq = 0
	dr = v
	ds = 964
	goto H
r:
	if aP == 0 {
		K = aN
		aq = aO
		L = aQ
		ar = aR
		aU = aS
		N = aT
		goto f
	}
	D = aN
	E = aO
	F = aP
	G = aQ
	H = aR
	I = aS
	J = aT
	goto d
J:
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
	aN = dp
	aO = dl
	aP = dk
	aQ = di
	aR = dm
	aS = dn
	aT = do
	goto r
s:
	dg = *(*int32)(unsafe.Add(a, uint32(aj)))
	if dg <= 1073741823 {
		goto an
	}
	D = ap
	E = al
	F = ak
	G = ai
	H = an
	I = ao
	J = am
	goto d
K:
	df = 0
	ai = df
	aj = e
	ak = f
	al = v
	am = df
	an = c
	ao = 966
	ap = e
	goto s
L:
	dc = *(*int32)(unsafe.Add(a, uint32(d)))
	if dc <= 1073741823 {
		goto ao
	}
	aM = 0
	aN = aM
	aO = aM
	aP = P
	aQ = aM
	aR = c
	aS = 963
	aT = aM
	goto r
ap:
	db = 962
	i = 0
	if s == i {
		D = i
		E = i
		F = x
		G = i
		H = i
		I = db
		J = i
		goto d
	}
	ai = i
	aj = s
	ak = x
	al = i
	am = i
	an = i
	ao = db
	ap = i
	goto s
D:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aL + 26555
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aL + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aL + 29060
	eY = m.G16
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = m.Env.PyErr_Format(m, eZ, aL+106516, b+16)
	a = m.M
	goto a
aq:
	bx = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[53])))
	a3 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[54])))
	ea = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, d9, a3, ea)
	a = m.M
	if X == 0 {
		goto ar
	}
	by = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < by {
		k = X
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = by + 1
	k = X
M:
	ee = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ef = m.G32
	if ee == ef {
		goto as
	}
	bF = b + 80 | 4
	s = 0
	x = k
	bG = -2147483648
at:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	bH = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eg
	y = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[56])))
	if y == 0 {
		goto ap
	}
	bI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bI {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bI + 1
au:
	c = m.Env.PyObject_Vectorcall(m, x, bF, bG, y)
	a = m.M
	if s == 0 {
		goto t
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bJ {
		goto t
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bK
	if bK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	bL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bL {
		goto N
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bM
	if bM != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
N:
	bN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bN {
		goto O
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bO
	if bO != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
O:
	if c != 0 {
		goto av
	}
	bP = m.G1
	Fn6255(m, bP+26539, 962, bP+2714)
	a = m.M
	r = 0
	h = b
	goto b
C:
	if l2 != 0 {
		goto D
	}
	a2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a2 + 26555
	d5 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d5
	d6 = m.G16
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, a2+96628, b)
	a = m.M
	goto a
am:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bt == 0 {
		a1 = b + 80 | 4
		goto E
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if W != 0 {
		goto aq
	}
	a1 = b + 80 | 8
	goto E
P:
	da = m.G1
	Fn6255(m, da+26539, 962, da+2714)
	a = m.M
	r = 0
	h = b
	goto b
ar:
	bz = m.Env.PyErr_Occurred(m)
	a = m.M
	if bz == 0 {
		goto aw
	}
	eb = m.G20
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_GivenExceptionMatches(m, bz, ec)
	a = m.M
	if ed == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	bA = Fn6258(m, a3)
	a = m.M
	if bA == 0 {
		goto P
	}
	k = bA
	goto M
as:
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bB {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bB + 1
ax:
	bC = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bC {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bC + 1
ay:
	bD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bD {
		goto Q
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bE
	if bE != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	bF = b + 80
	s = a5
	x = a4
	bG = 1
	goto at
av:
	eh = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[58])))
	bQ = *(*int32)(unsafe.Add(a, uint32(W)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+52))
	bS = *(*int32)(unsafe.Add(a, uint32(bQ)+56))
	if bS == 0 {
		goto R
	}
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	if bT == 0 {
		goto R
	}
	ei = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, W, a6)
	a = m.M
	d = ei
S:
	if d != 0 {
		goto az
	}
	a7 = 0
	S = 963
	T = a7
	U = a7
	V = a7
	goto c
R:
	if bR == 0 {
		goto aA
	}
	ej = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	if ej != 0 {
		ek = Fn6259(m, W, a6)
		a = m.M
		d = ek
		goto S
	}
aA:
	el = Fn6260(m, W, a6)
	a = m.M
	d = el
	goto S
az:
	bU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	em = m.G11
	if bU == em {
		goto aB
	}
	en = m.G13
	if bU != en {
		goto aC
	}
aB:
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	if bV <= 1073741823 {
		goto aD
	}
	f = d
	aD = 0
	Y = 0
u:
	a9 = b + 84
	g = 0
	l = aD
v:
	if Y != 0 {
		goto aE
	}
	eq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	er = m.G11
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if eq != er {
		goto aF
	}
	if b0 <= l {
		goto g
	}
	es = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(es+l<<2)))
	b1 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if b1 < 1073741824 {
		b3 = b1
		bc = ba
		goto T
	}
	bd = ba
U:
	v = bd
	aJ = l + 1
aG:
	if g == 0 {
		goto w
	}
	cC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cC {
		goto w
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cD
	if cD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	eK = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[59])))
	eL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(eL)+72))
	if cF == 0 {
		goto aH
	}
	eM = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, c, cE)
	a = m.M
	e = eM
aI:
	if e == 0 {
		goto I
	}
	cG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cG {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cG + 1
aJ:
	cH = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[53])))
	bk = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[60])))
	eP = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, eO, bk, eP)
	a = m.M
	if ag == 0 {
		goto aK
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cI {
		p = ag
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cI + 1
	p = ag
V:
	eT = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eU = m.G32
	if eT == eU {
		goto aL
	}
	cP = -2147483648
	R = p
	B = 0
	cQ = a9
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	eV = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[61])))
	if C == 0 {
		cZ = R
		c0 = B
		goto aN
	}
	cR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cR {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cR + 1
aO:
	ah = m.Env.PyObject_Vectorcall(m, R, cQ, cP, C)
	a = m.M
	if B == 0 {
		goto x
	}
	cS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cS {
		goto x
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cT
	if cT != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
x:
	cU = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cU {
		goto W
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cV
	if cV != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
W:
	cW = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cW {
		goto X
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cX
	if cX != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
X:
	if ah != 0 {
		goto aP
	}
	cY = 0
	cZ = cY
	c0 = cY
aN:
	ai = cZ
	aj = e
	ak = f
	al = v
	am = c0
	an = c
	ao = 966
	ap = e
	goto s
Y:
	if 1073741823 < a8 {
		f = aA
		aD = aB
		Y = aC
		goto u
	}
	bZ = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	if bZ != 0 {
		f = aA
		aD = aB
		Y = aC
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = aA
	aD = aB
	Y = aC
	goto u
aC:
	P = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if P == 0 {
		goto L
	}
	eo = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(eo)+112))
	if bY == 0 {
		goto L
	}
	ep = *(*int32)(unsafe.Add(a, uint32(d)))
	a8 = ep
	aA = P
	aB = -1
	aC = bY
	goto Y
aD:
	bW = bV + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bW
	bX = 0
	a8 = bW
	aA = d
	aB = bX
	aC = bX
	goto Y
g:
	b6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b6 {
		goto Z
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b7
	if b7 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Z:
	b8 = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[53])))
	be = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[62])))
	ex = *(*int32)(unsafe.Add(a, uint32(be)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, ew, be, ex)
	a = m.M
	if Z == 0 {
		goto aQ
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b9 {
		n = Z
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = b9 + 1
	n = Z
aa:
	eB = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eC = m.G32
	if eB == eC {
		goto aR
	}
	t = 0
	aE = -2147483647
	z = n
	aF = a9
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	cg = 0
	j = Fn6235(m, z, aF, aE, cg)
	a = m.M
	if t == cg {
		goto z
	}
	ch = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ch {
		goto z
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ci
	if ci != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	cj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cj {
		goto ab
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ck
	if ck != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ab:
	aG = 0
	if j == aG {
		cB = aG
		goto ac
	}
	cl = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[53])))
	bh = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[63])))
	eE = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, eD, bh, eE)
	a = m.M
	if ac == 0 {
		goto aS
	}
	cm = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cm {
		o = ac
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cm + 1
	o = ac
ad:
	eI = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eJ = m.G32
	if eI == eJ {
		goto aT
	}
	u = 0
	aH = -2147483647
	A = o
	aI = a9
A:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	ct = 0
	Q = Fn6235(m, A, aI, aH, ct)
	a = m.M
	if u == ct {
		goto B
	}
	cu = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cu {
		goto B
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cv
	if cv != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	cw = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cw {
		goto ae
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cx
	if cx != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ae:
	if Q != 0 {
		goto aU
	}
	S = 969
	T = j
	U = g
	V = 0
	goto c
aE:
	b4 = m.T0[Y].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if b4 != 0 {
		v = b4
		aJ = l
		goto aG
	}
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto g
	}
	et = m.G15
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = Fn6292(m, b5, eu)
	a = m.M
	if ev != 0 {
		goto aV
	}
	dq = 0
	dr = g
	ds = 963
	goto H
T:
	*(*int32)(unsafe.Add(a, uint32(bc))) = b3 + 1
	bd = bc
	goto U
aF:
	if b0 <= l {
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(f+16+l<<2)))
	b2 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < b2 {
		bd = bb
		goto U
	}
	b3 = b2
	bc = bb
	goto T
aV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
ac:
	S = 968
	T = 0
	U = g
	V = cB
	goto c
af:
	cB = 0
	goto ac
aQ:
	ca = m.Env.PyErr_Occurred(m)
	a = m.M
	if ca == 0 {
		goto aW
	}
	ey = m.G20
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_GivenExceptionMatches(m, ca, ez)
	a = m.M
	if eA == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	cb = Fn6258(m, be)
	a = m.M
	if cb == 0 {
		goto af
	}
	n = cb
	goto aa
aR:
	aa = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cc {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cc + 1
aX:
	cd = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cd {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cd + 1
aY:
	bf = 2
	bg = b + 80
	ce = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ce {
		t = ab
		aE = bf
		z = aa
		aF = bg
		goto y
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cf
	if cf != 0 {
		t = ab
		aE = bf
		z = aa
		aF = bg
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	t = ab
	aE = bf
	z = aa
	aF = bg
	goto y
aS:
	cn = m.Env.PyErr_Occurred(m)
	a = m.M
	if cn == 0 {
		goto ag
	}
	eF = m.G20
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_GivenExceptionMatches(m, cn, eG)
	a = m.M
	if eH != 0 {
		goto aZ
	}
	S = 969
	T = j
	U = g
	V = aG
	goto c
ag:
	co = Fn6258(m, bh)
	a = m.M
	if co != 0 {
		o = co
		goto ad
	}
	S = 969
	T = j
	U = g
	V = aG
	goto c
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
aT:
	ad = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cp {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cp + 1
a0:
	cq = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cq {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cq + 1
a1:
	bi = 2
	bj = b + 80
	cr = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cr {
		u = ae
		aH = bi
		A = ad
		aI = bj
		goto A
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cs
	if cs != 0 {
		u = ae
		aH = bi
		A = ad
		aI = bj
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	u = ae
	aH = bi
	A = ad
	aI = bj
	goto A
aU:
	af = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if af == 0 {
		S = 970
		T = j
		U = g
		V = Q
		goto c
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cy {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cy + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = c
	cz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cz {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cz + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = j
	cA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cA {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cA + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(af)+24)) = Q
	bn = j
	bo = g
	bp = Q
	as = c
	bq = af
	goto n
aH:
	eN = m.Env.PyObject_GetAttr(m, c, cE)
	a = m.M
	e = eN
	goto aI
aK:
	cJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cJ == 0 {
		goto a5
	}
	eQ = m.G20
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = m.Env.PyErr_GivenExceptionMatches(m, cJ, eR)
	a = m.M
	if eS == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a5:
	cK = Fn6258(m, bk)
	a = m.M
	if cK == 0 {
		goto K
	}
	p = cK
	goto V
aL:
	bl = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cL {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cL + 1
a6:
	cM = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cM {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cM + 1
a7:
	cN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cN {
		goto ah
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cO
	if cO != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ah:
	cP = 1
	R = bl
	B = bm
	cQ = b + 80
	goto aM
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ah
	c1 = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	aK = m.Env.PyObject_VectorcallMethod(m, eX, b+80, int32(-2147483645), int32(0))
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c2 {
		goto ai
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c3
	if c3 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ai:
	c4 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c4 {
		goto aj
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = c5
	if c5 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aj:
	c6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c6 {
		goto ak
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c7
	if c7 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ak:
	if aK == 0 {
		goto I
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < c8 {
		g = v
		l = aJ
		goto v
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = c9
	if c9 != 0 {
		g = v
		l = aJ
		goto v
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	g = v
	l = aJ
	goto v
ao:
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dd
	de = 963
	q = 0
	if dd == q {
		di = q
		dj = d
		dk = P
		dl = q
		dm = c
		dn = de
		do = q
		dp = q
		goto J
	}
	aN = q
	aO = q
	aP = P
	aQ = q
	aR = c
	aS = de
	aT = q
	goto r
an:
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dh
	if dh != 0 {
		D = ap
		E = al
		F = ak
		G = ai
		H = an
		I = ao
		J = am
		goto d
	}
	di = ai
	dj = aj
	dk = ak
	dl = al
	dm = an
	dn = ao
	do = am
	dp = ap
	goto J
}
func Fn6833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bf, dE, b, bg, aq, bh, aT, bi, aU, bj, aV, bk, aW, dF, dG, aX int32
	var bl, aY, bm, aZ, bn, ar, dH, dI, dJ, a0, dK, dL, bo, bp, a1, a2 int32
	var dM, a3, a4, K, L, dN, dO, dP, dQ, bq, l, o, z, br, bs, dR int32
	var dS, h, bt, bu, bv, bw, dT, bx, dU, dV, dW, by, dX, dY, bz, dZ int32
	var bA, bB, bC, bD, A, bE, bF, bG, d0, d1, a5, a6, bH, bI, d2, as int32
	var at, X, a7, a8, bJ, p, bK, bL, N, c, d, au, d3, v, bM, bN int32
	var bO, Y, bP, bQ, bR, d4, bS, d5, bT, d6, d7, n, a9, bU, bV, bW int32
	var bX, d8, d9, ea, eb, i, bY, bZ, b0, ec, ed, O, b1, ba, b2, b3 int32
	var b4, b5, ee, b6, b7, b8, b9, ca, cb, cc, bb, Z, cd, ef, eg, aa int32
	var ce, cf, cg, ch, av, aw, ax, ci, P, eh, f, cj, ck, ay, cl, cm int32
	var e, ei, cn, ej, co, ek, el, B, bc, cp, cq, em, en, eo, cr, cs int32
	var ct, ep, eq, er, es, cu, et, cv, eu, ev, g, bd, ew, ex, ey, ez int32
	var cw, cx, cy, cz, eA, eB, cA, eC, eD, eE, C, cB, cC, cD, cE, eF int32
	var eG, w, cF, eH, cG, eI, cH, eJ, eK, az, cI, cJ, cK, aA, eL, eM int32
	var x, eN, cL, eO, cM, eP, eQ, aB, cN, cO, cP, aC, cQ, cR, cS, cT int32
	var aD, ab, ac, ad, ae, af, cU, cV, cW, cX, cY, cZ, c0, c1, c2, Q int32
	var R, S, T, U, V, W, c3, ag, D, ah, ai, aj, ak, al, am, an int32
	var c4, c5, j, q, r, s, t, u, y, k, aE, c6, c7, aF, c8, c9 int32
	var da, db, dc, dd, de, be, aG, aH, aI, aJ, aK, aL, df, dg, E, F int32
	var G, H, I, J, dh, di, dj, dk, dl, dm, dn, do, dp, dq, aM, dr int32
	var ds, aN, dt, du, aO, dv, dw, ao, aP, eR, eS, eT, aQ, dx, dy, aR int32
	var dz, dA, aS, dB, dC, dD, ap int32
	var eU, eV int64
	_, _, _ = dJ, dW, eT
	bf = 0
	dE = m.G0
	b = dE - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	bg = m.G1
	eU = *(*int64)(unsafe.Add(a, uint32(bg)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(bg)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eV
	if l3 == bf {
		goto E
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto e
	}
	if aq == 0 {
		goto E
	}
	bh = l1 + l2<<2
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ar + 62018
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ar + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ar + 29060
	dH = m.G16
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_Format(m, dI, ar+106516, b+16)
	a = m.M
f:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aR == 0 {
		goto k
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dz {
		goto k
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dA
	if dA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
k:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aS == 0 {
		goto l
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dB {
		goto l
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dC
	if dC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
l:
	dD = m.G1
	Fn6255(m, dD+62002, 1718, dD+2714)
	a = m.M
	ap = 0
g:
	m.G0 = b + 128
	return ap
e:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aQ == 0 {
		goto f
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dx {
		goto f
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dy
	if dy != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	aP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aP + 62018
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aP + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aP + 29060
	eR = m.G16
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = m.Env.PyErr_Format(m, eS, aP+106516, b+48)
	a = m.M
	goto e
ag:
	ao = L + 2
	goto c
ah:
	ao = L + 3
	goto c
ai:
	ao = l2 + a2
	goto c
h:
	l = *(*int32)(unsafe.Add(a, uint32(b)+108))
	o = *(*int32)(unsafe.Add(a, uint32(b)+104))
	z = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	br = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < br {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = br + 1
aj:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bs
	dR = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	h = m.Env.PyObject_VectorcallMethod(m, dS, b+80, int32(-2147483647), bs)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bt {
		goto H
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bu
	if bu != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
H:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bv
	if h != 0 {
		goto ak
	}
	av = bv
	aw = 0
	ax = 1721
m:
	ci = 0
	ab = av
	ac = aw
	ad = ci
	ae = ax
	af = ci
i:
	cU = 0
	cV = cU
	cW = cU
	cX = ab
	cY = ac
	cZ = ad
	c0 = ae
	c1 = af
al:
	j = cV
	q = cW
	r = cX
	s = cY
	t = 0
	u = cZ
	y = c0
	k = c1
a:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aE == 0 {
		goto n
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < c6 {
		goto n
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = c7
	if c7 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
n:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aF == 0 {
		goto o
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < c8 {
		goto o
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = c9
	if c9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
o:
	if j == 0 {
		goto p
	}
	da = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < da {
		goto p
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = db
	if db != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	if k == 0 {
		goto q
	}
	dc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dc {
		goto q
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dd
	if dd != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	de = m.G1
	Fn6255(m, de+62002, y, de+2714)
	a = m.M
	be = 0
	if h == be {
		E = be
		F = q
		G = r
		H = s
		I = t
		J = u
		goto r
	}
	aG = be
	aH = q
	aI = r
	aJ = s
	aK = t
	aL = u
am:
	df = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < df {
		E = aG
		F = aH
		G = aI
		H = aJ
		I = aK
		J = aL
		goto r
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dg
	if dg != 0 {
		E = aG
		F = aH
		G = aI
		H = aJ
		I = aK
		J = aL
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	E = aG
	F = aH
	G = aI
	H = aJ
	I = aK
	J = aL
r:
	if G == 0 {
		goto s
	}
	dh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dh {
		goto s
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = di
	if di != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
s:
	if H == 0 {
		goto t
	}
	dj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dj {
		goto t
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dk
	if dk != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
t:
	if J == 0 {
		goto u
	}
	dl = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dl {
		goto u
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dm
	if dm != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
u:
	if F == 0 {
		goto v
	}
	dn = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dn {
		goto v
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = do
	if do != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
v:
	if I == 0 {
		goto w
	}
	dp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dp {
		goto w
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dq
	if dq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
w:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aM == 0 {
		goto x
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dr {
		goto x
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ds
	if ds != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
x:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aN == 0 {
		goto y
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dt {
		goto y
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = du
	if du != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
y:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aO == 0 {
		ap = E
		goto g
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dv {
		ap = E
		goto g
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dw
	if dw != 0 {
		ap = E
		goto g
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	ap = E
	goto g
I:
	bo = 3
	bp = l2 & bo
	if bp == bo {
		a4 = l2
		goto an
	}
	a1 = b + 104 + l2<<2
	a2 = 0
ao:
	dM = *(*int32)(unsafe.Add(a, uint32(a1)))
	if dM == 0 {
		goto ai
	}
	a3 = a2 + 1
	if bp^a3 != 3 {
		a1 = a1 + 4
		a2 = a3
		goto ao
	}
	a4 = l2 + a3
an:
	if uint32(l2) < 3 {
		goto h
	}
	K = b + 104 + a4<<2
	L = a4
ap:
	dN = *(*int32)(unsafe.Add(a, uint32(K)))
	if dN == 0 {
		ao = L
		goto c
	}
	dO = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if dO != 0 {
		goto aq
	}
	ao = L + 1
	goto c
ad:
	a0 = 0
	dK = m.G1
	dL = Fn6687(m, l3, bh, b+80, a0, b+104, l2, aq, dK+62018, a0)
	a = m.M
	if dL < a0 {
		goto e
	}
	goto I
E:
	if l2 != 3 {
		goto af
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bl = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bl {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bl + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bm {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bm + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bn {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bn + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aZ
	goto h
F:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	bk = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bk {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bk + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aV
	aW = 0
	dF = m.G1
	dG = Fn6687(m, l3, bh, b+80, aW, b+104, l2, aq, dF+62018, aW)
	a = m.M
	if dG < aW {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto I
G:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bj {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bj + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aU
	goto F
ae:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bi {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bi + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aT
	goto G
aq:
	dP = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if dP == 0 {
		goto ag
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(K+12)))
	if dQ == 0 {
		goto ah
	}
	bq = L + 4
	if bq != 3 {
		K = K + 16
		L = bq
		goto ap
	}
	goto h
d:
	c4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c4 {
		goto J
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = c5
	if c5 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
J:
	j = ag
	q = an
	r = ah
	s = ai
	t = aj
	u = ak
	y = al
	k = am
	goto a
b:
	c3 = 0
	ag = Q
	D = R
	ah = S
	ai = T
	aj = c3
	ak = U
	al = V
	am = W
	an = c3
	goto d
K:
	c2 = 0
	Q = c2
	R = p
	S = v
	T = Y
	U = N
	V = a9
	W = c2
	goto b
ax:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa
	eh = m.G9
	f = Fn6235(m, eh, b+84, -2147483647, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = P
	cj = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cj {
		goto L
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ck
	if ck != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
L:
	if f != 0 {
		goto ay
	}
	ab = c
	ac = d
	ad = 0
	ae = bb
	af = P
	goto i
ak:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bw
	dT = m.G5
	if h != dT {
		goto az
	}
	bx = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bx + 21168
	dU = m.G4
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_Format(m, dV, bx+106776, b)
	a = m.M
	bF = bw
aA:
	av = bF
	aw = 0
	ax = 1722
	goto m
M:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = N
	c = N
	d = N
aB:
	au = 0
	d3 = Fn6736(m, p, bK, b+120, b+124, b+116, bL)
	a = m.M
	switch d3 + 1 {
	case 0:
		ag = au
		D = p
		ah = c
		ai = d
		aj = au
		ak = N
		al = 1722
		am = au
		an = au
		goto d
	case 1:
		goto aC
	default:
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if c == 0 {
		goto z
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bM {
		goto z
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bN
	if bN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bO
	Y = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if d == bO {
		goto A
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bP {
		goto A
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bQ
	if bQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bR
	d4 = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[69])))
	d5 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(d5)+72))
	if bT == bR {
		goto aD
	}
	d6 = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, o, bS)
	a = m.M
	n = d6
aE:
	a9 = 1723
	if n == 0 {
		goto K
	}
	bU = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+52))
	bW = *(*int32)(unsafe.Add(a, uint32(bU)+56))
	if bW == 0 {
		goto N
	}
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	if bX == 0 {
		goto N
	}
	d8 = m.T0[bX].(func(*base.Module, int32, int32) int32)(m, n, v)
	a = m.M
	i = d8
O:
	if i != 0 {
		goto aF
	}
	Q = n
	R = p
	S = v
	T = Y
	U = N
	V = a9
	W = 0
	goto b
P:
	p = A
	bK = 0
	bL = bD
	goto M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = X
	if X != 0 {
		p = X
		bK = a7
		bL = a8
		goto M
	}
	bJ = 0
	av = bJ
	aw = bJ
	ax = 1722
	goto m
j:
	X = as
	a7 = at
	a8 = 0
	goto B
aG:
	d2 = m.Env.PyObject_GetIter(m, h)
	a = m.M
	as = d2
	at = 0
	goto j
aH:
	bG = *(*int32)(unsafe.Add(a, uint32(A)+4))
	d0 = m.G13
	if bG == d0 {
		goto P
	}
	d1 = m.G11
	if bG == d1 {
		goto P
	}
	a5 = m.Env.PyObject_GetIter(m, A)
	a = m.M
	a6 = 0
	bH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bH {
		as = a5
		at = a6
		goto j
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bI
	if bI != 0 {
		as = a5
		at = a6
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	as = a5
	at = a6
	goto j
az:
	by = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dX = m.G9
	dY = m.G1
	if by == dX {
		goto aI
	}
	bz = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[70])))
	dZ = m.G10
	if by != dZ {
		goto aJ
	}
aI:
	bA = m.Env.PyDict_Size(m, h)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(h)))
	if bB <= 1073741823 {
		goto aK
	}
	X = h
	a7 = bA
	a8 = 1
	goto B
aJ:
	if bz == 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	bD = 0
	A = m.Env.PyObject_VectorcallMethod(m, bz, b+80, int32(-2147483647), bD)
	a = m.M
	if A != 0 {
		goto aH
	}
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bE
	bF = bE
	goto aA
aK:
	bC = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bB + bC
	X = h
	a7 = bA
	a8 = bC
	goto B
aC:
	b9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b9 {
		goto Q
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ca
	if ca != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Q:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l
	cc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cc {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cc + 1
aL:
	bb = 1724
	Z = m.Env.PyDict_New(m)
	a = m.M
	if Z != 0 {
		goto aM
	}
	ab = c
	ac = d
	ad = cb
	ae = bb
	af = 0
	goto i
aD:
	d7 = m.Env.PyObject_GetAttr(m, o, bS)
	a = m.M
	n = d7
	goto aE
N:
	if bV == 0 {
		goto aN
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	if d9 != 0 {
		ea = Fn6259(m, n, v)
		a = m.M
		i = ea
		goto O
	}
aN:
	eb = Fn6260(m, n, v)
	a = m.M
	i = eb
	goto O
aF:
	bY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bY {
		goto R
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bZ
	if bZ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	b0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = b0 + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	O = m.Env.PyObject_VectorcallMethod(m, ed, b+80, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = O
	b1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if b1 < 1073741824 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
C:
	if O == 0 {
		goto K
	}
	b5 = 0
	ee = m.Env.PyObject_SetItem(m, h, v, O)
	a = m.M
	if b5 <= ee {
		goto aQ
	}
	b6 = 0
	Q = b6
	R = p
	S = v
	T = Y
	U = b6
	V = a9
	W = b5
	goto b
aP:
	ba = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ba
	if ba == 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	b3 = ba
aS:
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b4
	if b4 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto C
aR:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b2 {
		goto C
	}
	b3 = b2
	goto aS
aQ:
	b7 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b7 {
		goto S
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b8
	if b8 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	c = v
	d = Y
	goto aB
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	cd = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	aa = m.Env.PyObject_VectorcallMethod(m, eg, b+80, int32(-2147483645), int32(0))
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ce {
		goto T
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cf
	if cf != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	cg = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cg {
		goto U
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ch
	if ch != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
U:
	if aa != 0 {
		goto ax
	}
	av = c
	aw = d
	ax = bb
	goto m
ay:
	ay = Fn6834(m, f, h)
	a = m.M
	if ay == 0 {
		ab = c
		ac = d
		ad = f
		ae = 1725
		af = P
		goto i
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cl {
		goto V
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cm
	if cm != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
V:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		ab = c
		ac = d
		ad = f
		ae = 1726
		af = P
		goto i
	}
	ei = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[74])))
	ej = *(*int32)(unsafe.Add(a, uint32(o)+4))
	co = *(*int32)(unsafe.Add(a, uint32(ej)+72))
	if co == 0 {
		goto aT
	}
	ek = m.T0[co].(func(*base.Module, int32, int32) int32)(m, o, cn)
	a = m.M
	B = ek
aU:
	bc = 1726
	if B != 0 {
		goto aV
	}
	cp = 0
	Q = cp
	R = e
	S = c
	T = d
	U = f
	V = bc
	W = cp
	goto b
aT:
	el = m.Env.PyObject_GetAttr(m, o, cn)
	a = m.M
	B = el
	goto aU
aV:
	cq = 0
	em = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[74])))
	eo = m.Env.PyDict_SetItem(m, e, en, B)
	a = m.M
	if eo < cq {
		Q = cq
		R = e
		S = c
		T = d
		U = f
		V = bc
		W = B
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cr {
		goto W
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cs
	if cs != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
W:
	ct = 0
	ep = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[72])))
	er = m.Env.PyDict_SetItem(m, e, eq, f)
	a = m.M
	if !(ct <= er) {
		Q = 0
		R = e
		S = c
		T = d
		U = f
		V = bc
		W = ct
		goto b
	}
	es = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[75])))
	et = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(et)+72))
	if cv == 0 {
		goto aW
	}
	eu = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, o, cu)
	a = m.M
	g = eu
aX:
	bd = 0
	if g != 0 {
		goto aY
	}
	cV = 0
	cW = e
	cX = c
	cY = d
	cZ = f
	c0 = 1727
	c1 = bd
	goto al
aW:
	ev = m.Env.PyObject_GetAttr(m, o, cu)
	a = m.M
	g = ev
	goto aX
aY:
	ew = m.G26
	if g == ew {
		goto X
	}
	ex = m.G14
	if g == ex {
		goto X
	}
	ey = m.G5
	if g != ey {
		goto aZ
	}
X:
	ez = m.G26
	cy = base.B2i32(g == ez)
a0:
	if cy == 0 {
		goto Y
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eA = m.G9
	eB = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[76])))
	if cz == eA {
		goto a1
	}
	eC = m.G10
	if cz != eC {
		goto a2
	}
a1:
	eD = Fn6799(m, l, cA)
	a = m.M
	C = eD
a3:
	if C != 0 {
		goto a4
	}
	j = 0
	q = e
	r = c
	s = d
	t = g
	u = f
	y = 1728
	k = bd
	goto a
aZ:
	cw = 0
	cx = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if cw <= cx {
		cy = cx
		goto a0
	}
	j = cw
	q = e
	r = c
	s = d
	t = g
	u = f
	y = 1728
	k = 0
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(aD)+20)) = e
	aG = aD
	aH = e
	aI = c
	aJ = d
	aK = g
	aL = f
	goto am
Z:
	*(*int32)(unsafe.Add(a, uint32(e))) = cT + 1
	aD = cS
	goto D
a5:
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = az
	cR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= cR {
		aD = aA
		goto D
	}
	cS = aA
	cT = cR
	goto Z
Y:
	eL = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[77])))
	x = Fn6228(m, eM)
	a = m.M
	if x != 0 {
		goto a6
	}
	j = 0
	q = e
	r = c
	s = d
	t = g
	u = f
	y = 1730
	k = bd
	goto a
a2:
	eE = m.Env.PyObject_GetItem(m, l, cA)
	a = m.M
	C = eE
	goto a3
a4:
	cB = 0
	cC = m.Env.PySequence_Contains(m, g, C)
	a = m.M
	if !(cB <= cC) {
		ag = 0
		D = C
		ah = c
		ai = d
		aj = g
		ak = f
		al = 1728
		am = cB
		an = e
		goto d
	}
	cD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cD {
		goto aa
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cE
	if cE != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aa:
	if cC != 0 {
		goto Y
	}
	eF = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[77])))
	w = Fn6228(m, eG)
	a = m.M
	if w == 0 {
		cF = 0
		j = cF
		q = e
		r = c
		s = d
		t = g
		u = f
		y = 1729
		k = cF
		goto a
	}
	eH = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[78])))
	eI = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(eI)+72))
	if cH == 0 {
		goto a7
	}
	eJ = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, w, cG)
	a = m.M
	az = eJ
a8:
	if az != 0 {
		goto a9
	}
	cI = 0
	ag = cI
	D = w
	ah = c
	ai = d
	aj = g
	ak = f
	al = 1729
	am = cI
	an = e
	goto d
a7:
	eK = m.Env.PyObject_GetAttr(m, w, cG)
	a = m.M
	az = eK
	goto a8
a9:
	cJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cJ {
		goto ab
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cK
	if cK != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ab:
	aA = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aA != 0 {
		goto a5
	}
	j = 0
	q = e
	r = c
	s = d
	t = g
	u = f
	y = 1729
	k = az
	goto a
a6:
	eN = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[79])))
	eO = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(eO)+72))
	if cM == 0 {
		goto ba
	}
	eP = m.T0[cM].(func(*base.Module, int32, int32) int32)(m, x, cL)
	a = m.M
	aB = eP
bb:
	if aB != 0 {
		goto bc
	}
	cN = 0
	ag = cN
	D = x
	ah = c
	ai = d
	aj = g
	ak = f
	al = 1730
	am = cN
	an = e
	goto d
ba:
	eQ = m.Env.PyObject_GetAttr(m, x, cL)
	a = m.M
	aB = eQ
	goto bb
bc:
	cO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cO {
		goto ac
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cP
	if cP != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ac:
	aC = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aC == 0 {
		j = 0
		q = e
		r = c
		s = d
		t = g
		u = f
		y = 1730
		k = aB
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = aB
	cQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if cQ < 1073741824 {
		cS = aC
		cT = cQ
		goto Z
	}
	aD = aC
	goto D
}
func Fn7786(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, dq, b, dr, aq, ar, aX, ds, dt, x, af, du, dv, dw, ag, aY int32
	var d, aZ, dx, as, dy, W, a0, ah, dz, dA, dB, a1, a2, a3, dC, dD int32
	var dE, a4, j, dF, dG, at, au, a5, a6, a7, a8, X, a9, O, ba, av int32
	var c, bb, bc, bd, be, P, dH, bf, bg, aw, bh, dI, bi, dJ, bj, dK int32
	var dL, Q, bk, bl, dM, bm, dN, ax, dO, Y, bn, bo, dP, dQ, dR, bp int32
	var y, bq, br, bs, dS, bt, dT, bu, dU, dV, k, dW, bv, dX, bw, dY int32
	var dZ, l, bx, by, bz, bA, d0, bB, d1, bC, d2, d3, bD, bE, bF, bG int32
	var bH, bI, bJ, bK, d4, d5, r, bL, bM, d6, bN, d7, bO, d8, d9, n int32
	var ay, ea, bP, eb, bQ, ec, ed, bR, bS, bT, bU, bV, bW, ee, bX, ef int32
	var bY, eg, eh, R, bZ, b0, ei, e, b1, ai, ej, ek, S, b2, b3, az int32
	var b4, b5, b6, T, b7, el, em, en, b8, b9, eo, ca, ep, cb, eq, er int32
	var U, cc, cd, es, et, ce, eu, cf, ev, ew, z, cg, ex, ey, ez, ch int32
	var ci, eA, cj, eB, ck, eC, eD, i, cl, cm, cn, eE, aA, eF, Z, co int32
	var cp, eG, eH, eI, cq, o, eJ, eK, aB, aC, cr, cs, ct, cu, aa, cv int32
	var V, cw, aD, s, cx, cy, cz, cA, aE, cB, cC, eL, aF, eM, ab, cD int32
	var cE, eN, eO, eP, cF, p, eQ, cG, eR, cH, eS, eT, A, cI, cJ, aj int32
	var eU, eV, eW, B, cK, eX, eY, ak, cL, cM, cN, cO, cP, cQ, cR, cS int32
	var cT, cU, cV, cW, ac, cX, cY, cZ, aG, C, D, E, F, c0, aH, q int32
	var t, u, v, c1, c2, c3, c4, c5, c6, c7, c8, aI, aJ, aK, aL, aM int32
	var aN, c9, aO, aP, aQ, aR, aS, da, aT, db, G, H, I, J, K, dc int32
	var dd, de, df, dg, dh, di, f, g, h, dj, al, am, ad, eZ, an, ao int32
	var aU, aV, dk, L, N, dl, dm, w, ap, dn, do, dp, ae int32
	var e0 int64
	_, _ = dw, dB
	aW = 0
	dq = m.G0
	b = dq - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aW
	dr = m.G1
	e0 = *(*int64)(unsafe.Add(a, uint32(dr)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e0
	if l3 == aW {
		goto t
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto b
	}
	if aq == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto ad
	default:
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ah + 77788
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah + 107136
	dz = m.G16
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, ah+106516, b)
	a = m.M
b:
	dp = m.G1
	Fn7703(m, dp+77765, 158, dp+2629)
	a = m.M
	ae = 0
f:
	m.G0 = b + 96
	return ae
d:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ap == 0 {
		ae = w
		goto f
	}
	dn = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dn {
		ae = w
		goto f
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = do
	if do != 0 {
		ae = w
		goto f
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	ae = w
	goto f
g:
	if N == 0 {
		w = L
		goto d
	}
	dl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dl {
		w = L
		goto d
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dm
	if dm != 0 {
		w = L
		goto d
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	w = L
	goto d
v:
	if 1073741823 < aV {
		L = an
		N = ao
		goto g
	}
	dk = aV + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = dk
	if dk != 0 {
		L = an
		N = ao
		goto g
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	L = an
	N = ao
	goto g
l:
	if ad == 0 {
		L = al
		N = am
		goto g
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	an = al
	ao = am
	aU = ad
	aV = eZ
	goto v
a:
	dj = m.G1
	Fn7703(m, dj+77765, h, dj+2629)
	a = m.M
	al = 0
	am = f
	ad = g
	goto l
w:
	f = di
	g = 0
	h = 161
	goto a
x:
	di = 0
	goto w
m:
	dF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dG = m.G32
	if dF == dG {
		goto af
	}
	X = j
	a9 = b + 68
	O = 0
	ba = -2147483648
ag:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	c = Fn7697(m, X, a9, ba, av)
	a = m.M
	if O == av {
		goto n
	}
	bb = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bb {
		goto n
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bc
	if bc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
n:
	bd = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bd {
		goto y
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = be
	if be != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
y:
	P = 0
	if c == P {
		di = P
		goto w
	}
	dH = m.G5
	if c != dH {
		goto ah
	}
	bf = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < bg {
		w = bf
		goto d
	}
	aw = m.G5
	bh = bg + 1
	*(*int32)(unsafe.Add(a, uint32(aw))) = bh
	an = aw
	ao = 0
	aU = aw
	aV = bh
	goto v
ai:
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 == 0 {
		goto aj
	}
	dC = m.G20
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_GivenExceptionMatches(m, a3, dD)
	a = m.M
	if dE == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aj:
	a4 = Fn7705(m, as)
	a = m.M
	if a4 == 0 {
		goto x
	}
	j = a4
	goto m
ak:
	if x == 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a1 {
		goto b
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a2
	if a2 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto b
o:
	aZ = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[81])))
	as = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[82])))
	dy = *(*int32)(unsafe.Add(a, uint32(as)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, dx, as, dy)
	a = m.M
	if W == 0 {
		goto ai
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a0 {
		j = W
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = a0 + 1
	j = W
	goto m
t:
	if l2 != 1 {
		goto ae
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aY {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aY + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	d = ag
	goto o
u:
	ds = m.G1
	dt = Fn7780(m, l3, l1+l2<<2, b+64, b+60, l2, aq, ds+77788)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dt < 0 {
		goto ak
	}
	if l2 != 0 {
		d = x
		goto o
	}
	if x != 0 {
		d = x
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 77788
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af + 107136
	du = m.G16
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_Format(m, dv, af+106516, b+32)
	a = m.M
	goto b
ad:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aX {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aX + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar
	goto u
af:
	at = *(*int32)(unsafe.Add(a, uint32(j)+8))
	au = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a5 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a5 + 1
an:
	a6 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a6 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a6 + 1
ao:
	a7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a7 {
		goto z
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a8
	if a8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	X = at
	a9 = b + 64
	O = au
	ba = 1
	goto ag
ah:
	dI = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[83])))
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(dJ)+72))
	if bj == 0 {
		goto ap
	}
	dK = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, c, bi)
	a = m.M
	Q = dK
aq:
	if Q != 0 {
		goto ar
	}
	f = P
	g = c
	h = 164
	goto a
ap:
	dL = m.Env.PyObject_GetAttr(m, c, bi)
	a = m.M
	Q = dL
	goto aq
ar:
	bk = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bk {
		goto A
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bl
	if bl != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
A:
	dM = m.G5
	if Q == dM {
		goto h
	}
	bm = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[81])))
	ax = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[84])))
	dO = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, dN, ax, dO)
	a = m.M
	if Y == 0 {
		goto as
	}
	bn = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bn {
		y = Y
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bn + 1
	y = Y
B:
	bq = m.Env.PyObject_IsInstance(m, d, y)
	a = m.M
	if bq != -1 {
		goto at
	}
	by = y
	bz = 165
au:
	bA = 0
	q = by
	t = bA
	u = bz
	v = bA
c:
	c1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c1 {
		goto C
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c2
	if c2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	if t != 0 {
		goto av
	}
	f = v
	g = c
	h = u
	goto a
i:
	if I == 0 {
		goto p
	}
	dc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dc {
		goto p
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dd
	if dd != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
p:
	if K == 0 {
		goto q
	}
	de = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < de {
		goto q
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = df
	if df != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
q:
	if G == 0 {
		f = H
		g = c
		h = J
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dg {
		f = H
		g = c
		h = J
		goto a
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dh
	if dh != 0 {
		f = H
		g = c
		h = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	f = H
	g = c
	h = J
	goto a
D:
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = db
	if db != 0 {
		G = aO
		H = aP
		I = aQ
		J = aS
		K = aT
		goto i
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	G = aO
	H = aP
	I = aQ
	J = aS
	K = aT
	goto i
E:
	c9 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < c9 {
		G = aI
		H = aJ
		I = aK
		J = aM
		K = aN
		goto i
	}
	aO = aI
	aP = aJ
	aQ = aK
	aR = aL
	aS = aM
	da = c9
	aT = aN
	goto D
F:
	aI = c4
	aJ = c5
	aK = 0
	aL = c6
	aM = c7
	aN = c8
	goto E
h:
	ee = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[85])))
	ef = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(ef)+72))
	if bY == 0 {
		goto aw
	}
	eg = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, c, bX)
	a = m.M
	R = eg
ax:
	if R != 0 {
		goto ay
	}
	f = P
	g = c
	h = 168
	goto a
as:
	bo = m.Env.PyErr_Occurred(m)
	a = m.M
	if bo == 0 {
		goto G
	}
	dP = m.G20
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_GivenExceptionMatches(m, bo, dQ)
	a = m.M
	if dR != 0 {
		goto az
	}
	f = P
	g = c
	h = 165
	goto a
G:
	bp = Fn7705(m, ax)
	a = m.M
	if bp != 0 {
		y = bp
		goto B
	}
	f = P
	g = c
	h = 165
	goto a
az:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
j:
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bJ {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bJ + 1
aA:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bK
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	r = m.Env.PyObject_VectorcallMethod(m, d5, b+64, int32(-2147483647), bK)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bL {
		goto H
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bM
	if bM != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	if r != 0 {
		goto aB
	}
	f = 0
	g = c
	h = 167
	goto a
aC:
	d0 = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[87])))
	d1 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(d1)+76))
	if bC == 0 {
		goto aD
	}
	d2 = m.T0[bC].(func(*base.Module, int32, int32, int32) int32)(m, l, bB, k)
	a = m.M
	bD = d2
aE:
	bE = 0
	if bD < bE {
		q = k
		t = l
		u = bx
		v = bE
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bF {
		goto I
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bG
	if bG != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
I:
	bH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bH {
		goto j
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bI
	if bI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto j
at:
	br = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < br {
		goto J
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bs
	if bs != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
J:
	if bq == 0 {
		goto j
	}
	dS = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[87])))
	dT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dT)+72))
	if bu == 0 {
		goto aF
	}
	dU = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, d, bt)
	a = m.M
	k = dU
aG:
	if k != 0 {
		goto aH
	}
	f = 0
	g = c
	h = 166
	goto a
aF:
	dV = m.Env.PyObject_GetAttr(m, d, bt)
	a = m.M
	k = dV
	goto aG
aH:
	dW = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[83])))
	dX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(dX)+72))
	if bw == 0 {
		goto aI
	}
	dY = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, c, bv)
	a = m.M
	l = dY
aJ:
	bx = 166
	if l != 0 {
		goto aC
	}
	by = k
	bz = bx
	goto au
aI:
	dZ = m.Env.PyObject_GetAttr(m, c, bv)
	a = m.M
	l = dZ
	goto aJ
aD:
	d3 = m.Env.PyObject_SetAttr(m, l, bB, k)
	a = m.M
	bD = d3
	goto aE
aB:
	d6 = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[83])))
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if bO == 0 {
		goto aK
	}
	d8 = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, c, bN)
	a = m.M
	n = d8
aL:
	if n != 0 {
		goto aM
	}
	ay = 0
	c4 = ay
	c5 = ay
	c6 = r
	c7 = 167
	c8 = ay
	goto F
aK:
	d9 = m.Env.PyObject_GetAttr(m, c, bN)
	a = m.M
	n = d9
	goto aL
aM:
	ea = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[86])))
	eb = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(eb)+76))
	if bQ == 0 {
		goto aN
	}
	ec = m.T0[bQ].(func(*base.Module, int32, int32, int32) int32)(m, n, bP, r)
	a = m.M
	bR = ec
aO:
	bS = 0
	if bS <= bR {
		goto aP
	}
	q = n
	t = r
	u = 167
	v = bS
	goto c
aN:
	ed = m.Env.PyObject_SetAttr(m, n, bP, r)
	a = m.M
	bR = ed
	goto aO
aP:
	bT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bT {
		goto K
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bU
	if bU != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
K:
	bV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bV {
		goto h
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bW
	if bW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto h
aw:
	eh = m.Env.PyObject_GetAttr(m, c, bX)
	a = m.M
	R = eh
	goto ax
ay:
	bZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bZ {
		goto L
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b0
	if b0 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
L:
	ei = m.G5
	if R != ei {
		goto aQ
	}
	ac = 0
r:
	cX = m.G5
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < cY {
		al = cX
		am = ac
		ad = c
		goto l
	}
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cZ))) = cY + 1
	al = cZ
	am = ac
	ad = c
	goto l
M:
	q = e
	t = 0
	u = az
	v = ai
	goto c
e:
	c0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c0 {
		G = C
		H = e
		I = D
		J = E
		K = F
		goto i
	}
	aH = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aH
	if aH != 0 {
		aO = C
		aP = e
		aQ = D
		aR = i
		aS = E
		da = aH
		aT = F
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aI = C
	aJ = e
	aK = D
	aL = i
	aM = E
	aN = F
	goto E
N:
	aG = 0
	C = aG
	D = aG
	E = 176
	F = aG
	goto e
O:
	C = 0
	D = s
	E = 177
	F = aE
	goto e
aR:
	C = 0
	D = s
	E = 174
	F = A
	goto e
aQ:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		f = 0
		g = c
		h = 170
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b1 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b1 + 1
aS:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	S = m.Env.PyObject_VectorcallMethod(m, ek, b+64, int32(-2147483647), ai)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b2 {
		goto P
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b3
	if b3 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	az = 170
	if S == 0 {
		goto M
	}
	b4 = m.Env.PyObject_Size(m, S)
	a = m.M
	if b4 == -1 {
		q = e
		t = S
		u = az
		v = ai
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b5 {
		goto Q
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b6
	if b6 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Q:
	T = m.Env.PyLong_FromSsize_t(m, b4)
	a = m.M
	if T == 0 {
		goto M
	}
	b7 = 0
	el = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[88])))
	en = m.Env.PyDict_SetItem(m, e, em, T)
	a = m.M
	if !(b7 <= en) {
		q = e
		t = T
		u = az
		v = b7
		goto c
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b8 {
		goto R
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b9
	if b9 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
R:
	eo = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[89])))
	ep = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(ep)+72))
	if cb == 0 {
		goto aT
	}
	eq = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, c, ca)
	a = m.M
	U = eq
aU:
	if U != 0 {
		goto aV
	}
	f = e
	g = c
	h = 172
	goto a
aT:
	er = m.Env.PyObject_GetAttr(m, c, ca)
	a = m.M
	U = er
	goto aU
aV:
	cc = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cc {
		goto S
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cd
	if cd != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
S:
	es = m.G5
	if U == es {
		goto k
	}
	et = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[89])))
	eu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(eu)+72))
	if cf == 0 {
		goto aW
	}
	ev = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, c, ce)
	a = m.M
	z = ev
aX:
	if z != 0 {
		goto aY
	}
	f = e
	g = c
	h = 173
	goto a
k:
	eA = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[85])))
	eB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(eB)+72))
	if ck == 0 {
		goto aZ
	}
	eC = m.T0[ck].(func(*base.Module, int32, int32) int32)(m, c, cj)
	a = m.M
	i = eC
a0:
	cl = 174
	if i == 0 {
		f = e
		g = c
		h = cl
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cm {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cm + 1
a1:
	cn = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[81])))
	aA = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[90])))
	eF = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, eE, aA, eF)
	a = m.M
	if Z == 0 {
		goto a2
	}
	co = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < co {
		o = Z
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = co + 1
	o = Z
T:
	eJ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eK = m.G32
	if eJ == eK {
		goto a3
	}
	aa = o
	cv = b + 68
	V = 0
	cw = -2147483648
a4:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	s = Fn7697(m, aa, cv, cw, aD)
	a = m.M
	if V == aD {
		goto s
	}
	cx = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cx {
		goto s
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cy
	if cy != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
s:
	cz = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cz {
		goto U
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cA
	if cA != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
U:
	aE = 0
	if s != 0 {
		goto a5
	}
	cB = 0
	C = cB
	D = cB
	E = 176
	F = aE
	goto e
aW:
	ew = m.Env.PyObject_GetAttr(m, c, ce)
	a = m.M
	z = ew
	goto aX
aY:
	cg = 0
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[91])))
	ez = m.Env.PyDict_SetItem(m, e, ey, z)
	a = m.M
	if !(cg <= ez) {
		q = z
		t = cg
		u = 173
		v = e
		goto c
	}
	ch = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ch {
		goto k
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ci
	if ci != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto k
aZ:
	eD = m.Env.PyObject_GetAttr(m, c, cj)
	a = m.M
	i = eD
	goto a0
a2:
	cp = m.Env.PyErr_Occurred(m)
	a = m.M
	if cp == 0 {
		goto a6
	}
	eG = m.G20
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.Env.PyErr_GivenExceptionMatches(m, cp, eH)
	a = m.M
	if eI == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a6:
	cq = Fn7705(m, aA)
	a = m.M
	if cq == 0 {
		goto N
	}
	o = cq
	goto T
a3:
	aB = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cr {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cr + 1
a7:
	cs = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cs {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cs + 1
a8:
	ct = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ct {
		goto V
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cu
	if cu != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
V:
	aa = aB
	cv = b + 64
	V = aC
	cw = 1
	goto a4
a5:
	cC = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[81])))
	aF = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[92])))
	eM = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, eL, aF, eM)
	a = m.M
	if ab == 0 {
		goto a9
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cD {
		p = ab
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cD + 1
	p = ab
W:
	eQ = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[93])))
	eR = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(eR)+72))
	if cH == 0 {
		goto ba
	}
	eS = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, p, cG)
	a = m.M
	A = eS
bb:
	if A != 0 {
		goto bc
	}
	C = p
	D = s
	E = 177
	F = aE
	goto e
a9:
	cE = m.Env.PyErr_Occurred(m)
	a = m.M
	if cE == 0 {
		goto bd
	}
	eN = m.G20
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = m.Env.PyErr_GivenExceptionMatches(m, cE, eO)
	a = m.M
	if eP == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bd:
	cF = Fn7705(m, aF)
	a = m.M
	if cF == 0 {
		goto O
	}
	p = cF
	goto W
ba:
	eT = m.Env.PyObject_GetAttr(m, p, cG)
	a = m.M
	A = eT
	goto bb
bc:
	cI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cI {
		goto X
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cJ
	if cJ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	aj = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eW
	B = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[96])))
	if B == 0 {
		goto aR
	}
	cK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cK {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cK + 1
be:
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[97])))
	ak = m.Env.PyObject_VectorcallMethod(m, eY, b+64, int32(-2147483647), B)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cL {
		goto Y
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cM
	if cM != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Y:
	cN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cN {
		goto Z
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cO
	if cO != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Z:
	cP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cP {
		goto aa
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cQ
	if cQ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aa:
	cR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cR {
		goto ab
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cS
	if cS != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ab:
	cT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cT {
		goto ac
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cU
	if cU != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ac:
	if ak == 0 {
		f = e
		g = c
		h = cl
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cV {
		ac = e
		goto r
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cW
	if cW != 0 {
		ac = e
		goto r
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	ac = e
	goto r
av:
	c3 = 0
	c4 = c3
	c5 = v
	c6 = t
	c7 = u
	c8 = c3
	goto F
}
func Fn8702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bf, dF, dG, dH, dI, bg, aD, dJ, dK, bh, bi int64
	var dL, b, aE, dM, aF, aG, bj, aH, bk, aI, bl, aJ, bm, dN, dO, bn int32
	var dP, bo, dQ, bp, C, dR, aK, dS, aL, dT, ah, bq, aM, aN, br, aO int32
	var bs, aP, bt, dU, bu, dV, bv, D, dW, bw, bx, dX, dY, dZ, n, g int32
	var h, by, aQ, bz, bA, d0, d1, bB, d2, d3, d4, w, ai, bC, bD, bE int32
	var bF, x, d5, d6, d7, y, aR, bG, bH, aj, bI, bJ, bK, bL, bM, bN int32
	var bO, c, i, d8, d9, ea, bP, aS, bQ, bR, bS, eb, ec, ed, ee, ef int32
	var bT, aT, eg, eh, E, p, z, bU, bV, e, bW, bX, bY, ei, ej, bZ int32
	var b0, ak, b1, ek, b2, aU, b3, b4, F, el, em, en, eo, aV, b5, b6 int32
	var b7, ep, eq, er, al, b8, aW, b9, ca, cb, aX, G, H, cc, cd, k int32
	var ce, cf, es, aY, o, I, et, eu, cg, ch, ci, cj, ck, d, j, ev int32
	var cl, cm, ew, ex, ey, cn, ez, co, aZ, eA, eB, cp, cq, cr, cs, eC int32
	var eD, eE, eF, a0, ct, l, eG, cu, cv, eH, eI, eJ, cw, eK, cx, am int32
	var cy, cz, eL, eM, eN, cA, a1, cB, cC, cD, cE, eO, eP, eQ, eR, eS int32
	var eT, cF, cG, eU, J, eV, cH, a2, cI, f, eW, eX, eY, eZ, cJ, cK int32
	var cL, e0, cM, cN, cO, q, e1, e2, e3, cP, e4, e5, a3, an, ao, cQ int32
	var K, L, N, cR, cS, cT, cU, e6, cV, cW, e7, e8, e9, cX, cY, a4 int32
	var a5, a6, a7, cZ, A, O, P, ap, Q, R, S, c0, c1, c2, a8, T int32
	var U, V, W, X, Y, c3, c4, r, s, t, u, v, c5, c6, c7, c8 int32
	var Z, aa, ab, a9, ba, bb, bc, bd, aq, c9, da, db, ac, ad, dc, dd int32
	var de, df, dg, dh, di, ar, as, at, dj, ae, af, B, dk, dl, dm, dn int32
	var au, do, dp, av, dq, dr, aw, ds, dt, ax, du, dv, be, ay, fa, fb int32
	var fc, az, dw, dx, aA, dy, dz, aB, dA, dB, aC, dC, dD, dE, ag int32
	var fd, fe float64
	_, _, _, _, _, _ = dW, dZ, eo, er, e9, fc
	bf = 0
	dL = m.G0
	b = dL - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bf
	aE = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dM
	dF = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dG
	if l3 == 0 {
		goto E
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aF < 0 {
		goto l
	}
	if aF == 0 {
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
		goto I
	case 4:
		goto ap
	default:
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 10400
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 29060
	dW = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto ar
	}
	bw = D + 7696
as:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bw
	if l2 < 3 {
		goto at
	}
	bx = 4
au:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bx
	dX = m.G16
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_Format(m, dY, D+106516, b)
	a = m.M
d:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aA == 0 {
		goto m
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dy {
		goto m
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dz
	if dz != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
m:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aB == 0 {
		goto n
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dA {
		goto n
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dB
	if dB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
n:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aC == 0 {
		goto o
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dC {
		goto o
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dD
	if dD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
o:
	dE = m.G1
	Fn8586(m, dE+10390, 73, dE+1614)
	a = m.M
	ag = 0
e:
	m.G0 = b + 160
	return ag
l:
	az = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if az == 0 {
		goto d
	}
	dw = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dw {
		goto d
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dx
	if dx != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	goto d
p:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = be
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ay + 10400
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ay + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ay + 29060
	fa = m.G16
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = m.Env.PyErr_Format(m, fb, ay+106516, b+80)
	a = m.M
	goto l
a:
	g = *(*int32)(unsafe.Add(a, uint32(b)+148))
	h = *(*int32)(unsafe.Add(a, uint32(b)+144))
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < by {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = by + 1
av:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bz {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bz + 1
aw:
	bA = 0
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[101])))
	bB = Fn8693(m, aQ, d1)
	a = m.M
	if bA <= bB {
		goto ax
	}
	ar = 87
	as = g
	at = h
q:
	dj = m.G1
	Fn8586(m, dj+10390, ar, dj+1614)
	a = m.M
	ae = as
	af = at
	B = bA
J:
	dk = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dk {
		goto K
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dl
	if dl != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
K:
	dm = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dm {
		goto L
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dn
	if dn != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
L:
	au = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if au == 0 {
		goto r
	}
	do = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < do {
		goto r
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dp
	if dp != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
r:
	av = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if av == 0 {
		goto s
	}
	dq = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dq {
		goto s
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dr
	if dr != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
s:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aw == 0 {
		goto t
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ds {
		goto t
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dt
	if dt != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
t:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ax == 0 {
		ag = B
		goto e
	}
	du = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < du {
		ag = B
		goto e
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dv
	if dv != 0 {
		ag = B
		goto e
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	ag = B
	goto e
E:
	switch l2 + -3 {
	case 0:
		aM = 0
		goto M
	case 1:
		goto ay
	default:
		goto aq
	}
F:
	dN = m.G1
	dO = Fn8687(m, l3, l1+l2<<2, b+112, b+144, l2, aF, dN+10400)
	a = m.M
	if dO < 0 {
		goto l
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bn != 0 {
		C = bn
		goto az
	}
	dP = m.G14
	bo = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < bo {
		goto aA
	}
	dQ = m.G14
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bo + 1
aA:
	bp = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bp
	C = bp
az:
	if 2 < uint32(l2) {
		n = C
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(b+144+l2<<2)))
	if dR != 0 {
		goto aB
	}
	be = l2
	goto p
G:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bm {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bm + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aJ
	goto F
H:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bl {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bl + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aI
	goto G
I:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bk {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bk + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aH
	goto H
ap:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bj {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bj + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aG
	goto I
aB:
	aK = l2 + 1
	if aK == 3 {
		n = C
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(b+144+aK<<2)))
	if dS == 0 {
		be = aK
		goto p
	}
	aL = l2 + 2
	if aL == 3 {
		n = C
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, uint32(b+144+aL<<2)))
	if dT == 0 {
		be = aL
		goto p
	}
	n = C
	goto a
M:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	br = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < br {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = br + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bs {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bs + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bt {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bt + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aP
	if aM != 0 {
		n = aM
		goto a
	}
	dU = m.G14
	bu = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < bu {
		goto aJ
	}
	dV = m.G14
	*(*int32)(unsafe.Add(a, uint32(dV))) = bu + 1
aJ:
	bv = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bv
	n = bv
	goto a
ay:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bq {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bq + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ah
	aM = ah
	goto M
ar:
	bw = D + 8377
	goto as
at:
	bx = 3
	goto au
ax:
	if bB == 0 {
		goto aL
	}
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[102])))
	d4 = m.G5
	w = m.Env.PyNumber_Power(m, d3, aQ, d4)
	a = m.M
	if w != 0 {
		goto aM
	}
	ar = 88
	as = g
	at = h
	goto q
N:
	dc = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dc {
		goto O
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dd
	if dd != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
O:
	if ad == 0 {
		goto u
	}
	de = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < de {
		goto u
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = df
	if df != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
u:
	if ac == 0 {
		goto v
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dg {
		goto v
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dh
	if dh != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
v:
	di = m.G1
	Fn8586(m, di+10390, da, di+1614)
	a = m.M
	ae = c9
	af = db
	B = 0
	goto J
w:
	aq = a9
	c9 = ba
	da = bb
	db = bc
	ac = bd
	ad = 0
	goto N
b:
	ae = Z
	af = aa
	B = ab
	goto J
f:
	if v == 0 {
		goto x
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c5 {
		goto x
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c6
	if c6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
x:
	if u == 0 {
		Z = r
		aa = s
		ab = t
		goto b
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c7 {
		Z = r
		aa = s
		ab = t
		goto b
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c8
	if c8 != 0 {
		Z = r
		aa = s
		ab = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	Z = r
	aa = s
	ab = t
	goto b
y:
	c3 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c3 {
		r = U
		s = V
		t = W
		u = X
		v = Y
		goto f
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c4
	if c4 != 0 {
		r = U
		s = V
		t = W
		u = X
		v = Y
		goto f
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	r = U
	s = V
	t = W
	u = X
	v = Y
	goto f
g:
	c0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c0 {
		goto P
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c1
	if c1 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
P:
	c2 = m.G1
	Fn8586(m, c2+10390, ap, c2+1614)
	a = m.M
	a8 = 0
	if O == a8 {
		r = P
		s = Q
		t = a8
		u = R
		v = S
		goto f
	}
	T = O
	U = P
	V = Q
	W = a8
	X = R
	Y = S
	goto y
c:
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d9 = m.G27
	ea = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[103])))
	if d8 != d9 {
		goto z
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aS&1 == 0 {
		goto aN
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bQ {
		p = c
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ + 1
	p = c
Q:
	z = Fn8704(m, i, p)
	a = m.M
	if z == 0 {
		a4 = p
		goto A
	}
	bU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bU {
		goto R
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bV
	if bV != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
R:
	e = m.Env.PyNumber_Divmod(m, z, c)
	a = m.M
	if e == 0 {
		cY = z
		goto S
	}
	bW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bW {
		goto T
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bX
	if bX != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
T:
	bY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ei = m.G13
	if bY == ei {
		goto aO
	}
	ej = m.G11
	if bY != ej {
		goto aP
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bZ != 2 {
		F = bZ
		goto U
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < b1 {
		b2 = b0
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = b1 + 1
	ek = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b2 = ek
aQ:
	aU = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if b3 <= 1073741823 {
		ca = ak
		cb = b3
		aX = aU
		goto V
	}
	G = ak
	H = aU
W:
	cc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cc {
		d = G
		j = H
		goto h
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cd
	if cd == 0 {
		ci = e
		cj = G
		ck = H
		goto X
	}
	d = G
	j = H
h:
	ev = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[101])))
	if j == cl {
		goto aR
	}
	cm = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ew = m.G27
	if cm != ew {
		goto aS
	}
	ex = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aZ = ex & 1
Y:
	if aZ == 0 {
		f = d
		goto B
	}
aR:
	eA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eB = m.G27
	if eA != eB {
		goto aT
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cp&1 == 0 {
		goto aU
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cq {
		l = c
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cq + 1
	l = c
Z:
	eG = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[101])))
	if l != cu {
		goto aV
	}
	am = 1
C:
	cy = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cy {
		goto aa
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cz
	if cz != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aa:
	if am == 0 {
		f = d
		goto B
	}
	eL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eM = m.G27
	eN = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[104])))
	if eL != eM {
		goto aW
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a1&1 == 0 {
		goto aX
	}
	cB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cB {
		f = d
		goto B
	}
	cC = cB + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cC
	cH = d
	a2 = cC
aY:
	if 1073741823 < a2 {
		goto ab
	}
	cI = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cI
	if cI != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ab:
	f = cH
B:
	eW = m.G26
	if n == eW {
		goto ac
	}
	eX = m.G14
	if n == eX {
		goto ac
	}
	eY = m.G5
	if n != eY {
		goto aZ
	}
ac:
	eZ = m.G26
	cL = base.B2i32(n == eZ)
a0:
	e0 = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[101])))
	if cL == 0 {
		goto a1
	}
	cN = Fn8705(m, f, cM)
	a = m.M
	if cN != 0 {
		q = cN
		goto ad
	}
a2:
	K = 98
	L = f
	N = 0
i:
	cR = m.G1
	Fn8586(m, cR+10390, K, cR+1614)
	a = m.M
	T = L
	U = c
	V = i
	W = 0
	X = N
	Y = j
	goto y
ae:
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	c = bN
	i = bO
	goto c
aL:
	x = m.Env.PyNumber_Negative(m, aQ)
	a = m.M
	if x != 0 {
		goto a3
	}
	ar = 90
	as = g
	at = h
	goto q
aM:
	ai = Fn8703(m, g, w, 1)
	a = m.M
	if ai == 0 {
		a9 = w
		ba = g
		bb = 88
		bc = h
		bd = 0
		goto w
	}
	bC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bC {
		goto af
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bD
	if bD != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
af:
	bE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bE {
		c = ai
		i = h
		goto c
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bF
	if bF == 0 {
		bM = g
		bN = ai
		bO = h
		goto ae
	}
	c = ai
	i = h
	goto c
a3:
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[102])))
	d7 = m.G5
	y = m.Env.PyNumber_Power(m, d6, x, d7)
	a = m.M
	if y == 0 {
		aR = 0
		A = x
		O = aR
		P = g
		ap = 90
		Q = h
		R = aR
		S = aR
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bG {
		goto ag
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bH
	if bH != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ag:
	aj = Fn8703(m, h, y, 1)
	a = m.M
	if aj == 0 {
		a9 = y
		ba = g
		bb = 90
		bc = h
		bd = 0
		goto w
	}
	bI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bI {
		goto ah
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bJ
	if bJ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ah:
	bK = *(*int32)(unsafe.Add(a, uint32(h)))
	if !(bK <= 1073741823) {
		c = g
		i = aj
		goto c
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bL
	if bL != 0 {
		c = g
		i = aj
		goto c
	}
	bM = h
	bN = g
	bO = aj
	goto ae
j:
	if E != 0 {
		p = E
		goto Q
	}
	ar = 94
	as = c
	at = i
	goto q
a4:
	eh = m.Env.PyLong_FromLong(m, int32(uint32(aT)>>1))
	a = m.M
	E = eh
	goto j
z:
	eg = m.Env.PyNumber_Rshift(m, c, bP)
	a = m.M
	E = eg
	goto j
aN:
	bR = aS & 2
	bS = int32(uint32(aS) >> 3)
	if bS == 1 {
		goto a5
	}
	if bS != 2 {
		goto a6
	}
	dH = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	dI = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	bg = dH<<30 | dI
	if bR != 0 {
		goto a7
	}
	aD = bg
a8:
	if aD < 0 {
		goto z
	}
	eb = m.Env.PyLong_FromLongLong(m, int64(uint64(aD)>>1))
	a = m.M
	E = eb
	goto j
a5:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bR != 0 {
		goto a9
	}
	aT = bT
ba:
	if 0 <= aT {
		goto a4
	}
	goto z
a6:
	ec = m.G27
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+48))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+48))
	ef = m.T0[ee].(func(*base.Module, int32, int32) int32)(m, c, bP)
	a = m.M
	E = ef
	goto j
a7:
	aD = 0 - bg
	goto a8
a9:
	aT = 0 - bT
	goto ba
D:
	cZ = 0
	A = a5
	O = cZ
	P = c
	ap = a6
	Q = i
	R = a7
	S = cZ
	goto g
A:
	a5 = a4
	a6 = 94
	a7 = 0
	goto D
S:
	a9 = cY
	ba = c
	bb = 94
	bc = i
	bd = 0
	goto w
ai:
	cT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cT {
		goto aj
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cU
	if cU != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aj:
	e6 = Fn8585(m)
	a = m.M
	if e6 != 0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cS
	cV = m.G1
	if o != 0 {
		goto bc
	}
	cW = 29060
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cV + cW
	e7 = m.G34
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = m.Env.PyErr_Format(m, e8, cV+55638, b+64)
	a = m.M
bb:
	if o != 0 {
		cY = o
		goto S
	}
	cX = m.G1
	Fn8586(m, cX+10390, 94, cX+1614)
	a = m.M
	Z = c
	aa = i
	ab = 0
	goto b
X:
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
	d = cj
	j = ck
	goto h
aP:
	k = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if k == 0 {
		a4 = e
		goto A
	}
	ce = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ce {
		goto ak
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cf
	if cf != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ak:
	es = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(es)+112))
	o = m.T0[aY].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if o != 0 {
		goto be
	}
	cS = 0
	goto ai
V:
	*(*int32)(unsafe.Add(a, uint32(aX))) = cb + 1
	G = ca
	H = aX
	goto W
bf:
	al = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < b8 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = b8 + 1
bg:
	aW = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b9 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741824 <= b9 {
		G = al
		H = aW
		goto W
	}
	ca = al
	cb = b9
	aX = aW
	goto V
U:
	if F < 3 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	el = m.G1
	em = m.G34
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_Format(m, en, el+106600, b+32)
	a = m.M
	a4 = e
	goto A
aO:
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b4 == 2 {
		goto bf
	}
	F = b4
	goto U
bh:
	aV = 0
	b5 = 94
	if F < aV {
		a5 = e
		a6 = b5
		a7 = aV
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F
	b6 = m.G1
	if F == 1 {
		goto bi
	}
	b7 = 29060
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b6 + b7
	ep = m.G34
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_Format(m, eq, b6+55638, b+48)
	a = m.M
	a5 = e
	a6 = b5
	a7 = aV
	goto D
bi:
	b7 = 107136
	goto bj
be:
	I = m.T0[aY].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if I == 0 {
		cS = 1
		goto ai
	}
	et = m.T0[aY].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	eu = Fn8580(m, et, 2)
	a = m.M
	if !(0 <= eu) {
		aq = o
		c9 = c
		da = 94
		db = i
		ac = k
		ad = I
		goto N
	}
	cg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cg {
		d = o
		j = I
		goto h
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ch
	if ch != 0 {
		d = o
		j = I
		goto h
	}
	ci = k
	cj = o
	ck = I
	goto X
al:
	K = 95
	L = d
	N = ct
	goto i
aS:
	ey = m.G25
	if cm == ey {
		fd = *(*float64)(unsafe.Add(a, uint32(j)+8))
		aZ = base.F64_eq(fd, float64(0))
		goto Y
	}
	cn = 0
	ez = m.Env.PyObject_RichCompare(m, j, cl, int32(2))
	a = m.M
	co = Fn8694(m, ez)
	a = m.M
	if co < cn {
		ct = cn
		goto al
	}
	aZ = co
	goto Y
am:
	if a0 != 0 {
		l = a0
		goto Z
	}
	ct = 0
	goto al
aT:
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[103])))
	eF = m.Env.PyNumber_And(m, c, eE)
	a = m.M
	a0 = eF
	goto am
aU:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cp&2 == 0 {
		cs = cr
		goto bk
	}
	cs = 1073741824 - cr
bk:
	eC = m.Env.PyLong_FromLong(m, cs&1)
	a = m.M
	a0 = eC
	goto am
aV:
	cv = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eH = m.G27
	if cv == eH {
		eI = *(*int32)(unsafe.Add(a, uint32(l)+8))
		am = eI & 1
		goto C
	}
	eJ = m.G25
	if cv == eJ {
		fe = *(*float64)(unsafe.Add(a, uint32(l)+8))
		am = base.F64_eq(fe, float64(0))
		goto C
	}
	cw = 0
	eK = m.Env.PyObject_RichCompare(m, l, cu, int32(2))
	a = m.M
	cx = Fn8694(m, eK)
	a = m.M
	if cw <= cx {
		am = cx
		goto C
	}
	A = l
	O = d
	P = c
	ap = 95
	Q = i
	R = cw
	S = j
	goto g
k:
	if J != 0 {
		goto bl
	}
	K = 96
	L = d
	N = 0
	goto i
bm:
	cF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cD != 0 {
		goto bn
	}
	cG = cF
bo:
	eU = m.Env.PyLong_FromLong(m, cG&-2)
	a = m.M
	J = eU
	goto k
aW:
	eT = m.Env.PyNumber_InPlaceAnd(m, d, cA)
	a = m.M
	J = eT
	goto k
aX:
	cD = a1 & 2
	cE = int32(uint32(a1) >> 3)
	if cE == 1 {
		goto bm
	}
	if cE != 2 {
		goto bp
	}
	dJ = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	dK = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	bh = dJ<<30 | dK
	if cD != 0 {
		goto bq
	}
	bi = bh
br:
	eO = m.Env.PyLong_FromLongLong(m, bi&-2)
	a = m.M
	J = eO
	goto k
bp:
	eP = m.G27
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+48))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+52))
	eS = m.T0[eR].(func(*base.Module, int32, int32) int32)(m, d, cA)
	a = m.M
	J = eS
	goto k
bq:
	bi = 0 - bh
	goto br
bn:
	cG = 0 - cF
	goto bo
bl:
	eV = *(*int32)(unsafe.Add(a, uint32(d)))
	cH = J
	a2 = eV
	goto aY
aZ:
	cJ = 0
	cK = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if cJ <= cK {
		cL = cK
		goto a0
	}
	K = 98
	L = f
	N = cJ
	goto i
ad:
	e1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e2 = m.G27
	if e1 != e2 {
		goto bs
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if e3&2 != 0 {
		goto bt
	}
	cP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cP {
		an = f
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cP + 1
	an = f
an:
	ao = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ao != 0 {
		goto bu
	}
	A = an
	O = f
	P = c
	ap = 99
	Q = i
	R = q
	S = j
	goto g
a1:
	cO = Fn8705(m, i, cM)
	a = m.M
	if cO == 0 {
		goto a2
	}
	q = cO
	goto ad
ao:
	if a3 != 0 {
		an = a3
		goto an
	}
	K = 99
	L = f
	N = q
	goto i
bs:
	e5 = m.Env.PyNumber_Absolute(m, f)
	a = m.M
	a3 = e5
	goto ao
bt:
	e4 = Fn8689(m, f)
	a = m.M
	a3 = e4
	goto ao
bu:
	cQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cQ {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = cQ + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = an
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = q
	T = f
	U = c
	V = i
	W = ao
	X = q
	Y = j
	goto y
bc:
	cW = 107136
	goto bd
}
func Fn9163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, dg, b, h, aE, aF, e, aG, aH, aI, am, an, aJ, aK, dh, di int32
	var dj, aa, aL, c, aM, dk, aN, dl, aO, dm, aP, dn, ab, do, dp, dq int32
	var ac, aQ, aR, dr, aS, ds, aT, dt, du, s, dv, aU, dw, aV, dx, dy int32
	var w, ao, aW, aX, aY, dz, dA, n, aZ, a0, a1, ap, dB, a2, dC, dD int32
	var dE, dF, dG, dH, dI, dJ, dK, dL, dM, ad, a3, a4, dN, t, a5, a6 int32
	var a7, a8, dO, dP, dQ, dR, ae, a9, ba, dS, bb, E, dT, bc, dU, dV int32
	var F, bd, be, bf, bg, bh, bi, dW, dX, d, bj, bk, bl, bm, bn, bo int32
	var x, dY, dZ, d0, d1, bp, d2, d3, d4, d5, bq, d6, br, d7, bs, d8 int32
	var d9, i, ea, eb, bt, ec, bu, ed, ee, ef, eg, eh, ei, bv, ej, ek int32
	var el, bw, em, bx, y, by, bz, en, bA, eo, bB, ep, j, bC, eq, bD int32
	var er, bE, es, et, z, eu, bF, ev, bG, ew, ex, af, bH, ey, ez, f int32
	var bI, bJ, bK, bL, aq, bM, bN, bO, bP, bQ, bR, eA, ar, eB, O, bS int32
	var bT, eC, eD, eE, bU, A, bV, bW, bX, eF, bY, eG, bZ, eH, eI, k int32
	var eJ, b0, eK, b1, eL, eM, eN, eO, eP, eQ, b2, eR, eS, eT, b3, ag int32
	var b4, b5, b6, eU, b7, b8, g, eV, eW, eX, eY, b9, ca, cb, G, as int32
	var o, cc, cd, ce, cf, v, cg, eZ, ch, e0, e1, ci, e2, e3, e4, e5 int32
	var cj, ck, at, cl, cm, cn, co, e6, cp, e7, e8, cq, e9, fa, fb, fc int32
	var cr, cs, ct, cu, P, cv, au, av, aw, cw, cx, cy, cz, cA, cB, cC int32
	var cD, fd, fe, Q, ax, cE, cF, ay, ff, fg, R, cG, cH, H, cI, cJ int32
	var S, cK, cL, cM, cN, cO, B, T, U, V, W, cP, cQ, az, aA, X int32
	var aB, aC, cR, cS, p, l, q, u, r, ah, cT, cU, cV, cW, cX, ai int32
	var aj, ak, cY, cZ, Y, Z, aD, I, J, K, c0, c1, L, C, c2, c3 int32
	var al, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, D int32
	var fh, fi float64
	_ = dq
	N = 0
	dg = m.G0
	b = dg - 48
	m.G0 = b
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == N {
		D = N
		goto b
	}
	aE = 1
	if aE < l2 {
		goto ai
	}
	aF = aE
aj:
	e = m.Env.PyTuple_FromArray(m, l1+4, aF+-1)
	a = m.M
	if e != 0 {
		goto ak
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		D = N
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH == 0 {
		da = N
		goto t
	}
	D = N
b:
	m.G0 = b + 48
	return D
c:
	db = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < db {
		goto u
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dc
	if dc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	dd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dd {
		goto v
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = de
	if de != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	df = m.G1
	Fn8862(m, df+93762, 1090, df+1770)
	a = m.M
	D = 0
	goto b
t:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	D = da
	goto b
ak:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aI
	if l3 == aI {
		goto w
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am <= -1 {
		goto c
	}
	if am == 0 {
		goto w
	}
	if l2 == 0 {
		goto x
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aJ {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aJ + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = an
	aK = 0
	dh = m.G1
	di = Fn9023(m, l3, l1+l2<<2, b+32, h, b+28, aK, am, dh+94624, 1)
	a = m.M
	if di < aK {
		goto am
	}
	dj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c = dj
an:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aM
	dk = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dk == aM {
		goto ao
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aN + 1
ap:
	dl = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[111])))
	dm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(dm)+72))
	if aP == 0 {
		goto aq
	}
	dn = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, c, aO)
	a = m.M
	t = dn
ar:
	if t != 0 {
		goto as
	}
	be = 0
	bf = 1096
at:
	cA = c
	cB = be
	cC = bf
au:
	cD = 0
	p = cD
	l = cA
	q = cB
	u = cC
	r = cD
a:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ah == 0 {
		goto i
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cT {
		goto i
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cU
	if cU != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
i:
	if l == 0 {
		goto j
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cV {
		goto j
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cW
	if cW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	cX = m.G1
	Fn8862(m, cX+93762, u, cX+1770)
	a = m.M
	if r == 0 {
		Y = p
		Z = q
		goto k
	}
	ai = p
	aj = q
	ak = r
av:
	cY = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cY {
		Y = ai
		Z = aj
		goto k
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cZ
	if cZ != 0 {
		Y = ai
		Z = aj
		goto k
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	Y = ai
	Z = aj
k:
	aD = 0
	if Y == aD {
		L = aD
		C = Z
		goto l
	}
	I = Y
	J = aD
	K = Z
m:
	c0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c0 {
		L = J
		C = K
		goto l
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c1
	if c1 != 0 {
		L = J
		C = K
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	L = J
	C = K
l:
	if C == 0 {
		goto n
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c2 {
		goto n
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c3
	if c3 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
n:
	al = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if al == 0 {
		goto o
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c4 {
		goto o
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c5
	if c5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
o:
	c6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c6 {
		goto y
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c7
	if c7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	c8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c8 {
		D = L
		goto b
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c9
	if c9 != 0 {
		D = L
		goto b
	}
	da = L
	goto t
ai:
	aF = l2
	goto aj
p:
	cR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cR {
		goto z
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cS
	if cS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
z:
	p = az
	l = aA
	q = aC
	u = aB
	r = 0
	goto a
d:
	cP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cP {
		goto A
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cQ
	if cQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	p = W
	l = T
	q = U
	u = V
	r = 0
	goto a
B:
	B = cL
	T = cM
	U = cN
	V = cO
	W = 0
	goto d
C:
	fd = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[110])))
	Q = Fn9155(m, b+44, fe)
	a = m.M
	if Q != 0 {
		goto aw
	}
	S = 0
f:
	cK = 0
	p = cK
	l = S
	q = cK
	u = 1094
	r = n
	goto a
ax:
	x = 0
	dY = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[112])))
	d0 = m.Env.PyObject_HasAttrWithError(m, d, dZ)
	a = m.M
	switch d0 + 1 {
	case 0:
		p = d
		l = x
		q = x
		u = 1098
		r = x
		goto a
	case 1:
		G = d
		as = x
		goto D
	default:
	}
	d1 = m.G14
	bp = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < bp {
		goto ay
	}
	d2 = m.G14
	*(*int32)(unsafe.Add(a, uint32(d2))) = bp + 1
ay:
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[113])))
	d5 = m.Env.PyObject_IsInstance(m, d, d4)
	a = m.M
	bq = m.G14
	switch d5 + 1 {
	case 0:
		p = d
		l = 0
		q = bq
		u = 1103
		r = x
		goto a
	case 1:
		j = bq
		goto g
	default:
	}
	d6 = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[111])))
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if bs == 0 {
		goto az
	}
	d8 = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, c, br)
	a = m.M
	i = d8
aA:
	ea = m.G14
	if i != 0 {
		goto aB
	}
	p = d
	l = 0
	q = ea
	u = 1104
	r = x
	goto a
E:
	bo = 0
	cA = bo
	cB = bo
	cC = bn
	goto au
aq:
	dN = m.Env.PyObject_GetAttr(m, c, aO)
	a = m.M
	t = dN
	goto ar
ao:
	dr = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[105])))
	ds = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(ds)+72))
	if aT == 0 {
		goto aC
	}
	dt = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, c, aS)
	a = m.M
	s = dt
aD:
	if s != 0 {
		goto aE
	}
	bn = 1092
	goto E
am:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ac == 0 {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aQ {
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = aR
	if aR != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto c
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 94624
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab + 107136
	do = m.G16
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_Format(m, dp, ab+106516, b)
	a = m.M
	goto c
w:
	if l2 < 1 {
		goto x
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aL {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aL + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aa
	c = aa
	goto an
aC:
	du = m.Env.PyObject_GetAttr(m, c, aS)
	a = m.M
	s = du
	goto aD
aE:
	dv = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[106])))
	dw = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(dw)+72))
	if aV == 0 {
		goto aG
	}
	dx = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, s, aU)
	a = m.M
	w = dx
aH:
	if w != 0 {
		goto aI
	}
	ao = 0
	az = ao
	aA = ao
	X = s
	aB = 1092
	aC = ao
	goto p
aG:
	dy = m.Env.PyObject_GetAttr(m, s, aU)
	a = m.M
	w = dy
	goto aH
aI:
	aW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aW {
		goto F
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aX
	if aX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
F:
	aY = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[107])))
	dA = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[108])))
	n = Fn9029(m, w, dz, dA)
	a = m.M
	if n == 0 {
		aZ = 0
		cL = w
		cM = aZ
		cN = aZ
		cO = 1092
		goto B
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a0 {
		goto G
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a1
	if a1 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
G:
	ap = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dB = m.G33
	if ap != dB {
		goto aJ
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a2 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a2 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	goto C
aJ:
	dC = m.G27
	if ap != dC {
		goto aL
	}
	dD = m.G27
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+44))
	dF = m.T0[dE].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	ad = dF
H:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad
	if ad != 0 {
		goto C
	}
	a3 = m.G1
	Fn8862(m, a3+93762, 1094, a3+1770)
	a = m.M
	a4 = 0
	ai = a4
	aj = a4
	ak = n
	goto av
aL:
	dG = m.G25
	if ap == dG {
		dH = m.G25
		dI = *(*int32)(unsafe.Add(a, uint32(dH)+44))
		dJ = m.T0[dI].(func(*base.Module, int32) int32)(m, n)
		a = m.M
		ad = dJ
		goto H
	}
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[109])))
	dM = m.Env.PyObject_Format(m, n, dL)
	a = m.M
	ad = dM
	goto H
aM:
	bg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bg {
		goto I
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bh
	if bh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
I:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	d = m.Env.PyObject_VectorcallMethod(m, dX, b+32, int32(-2147483646), bi)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		goto J
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	if bk != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	bl = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bl {
		goto K
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bm
	if bm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
K:
	if d != 0 {
		goto ax
	}
	bn = bd
	goto E
as:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+52))
	a7 = *(*int32)(unsafe.Add(a, uint32(a5)+56))
	if a7 == 0 {
		goto L
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if a8 == 0 {
		goto L
	}
	dO = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, e, t)
	a = m.M
	ae = dO
M:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ae
	if ae != 0 {
		goto aN
	}
	cL = t
	cM = c
	cN = 0
	cO = 1096
	goto B
L:
	if a6 == 0 {
		goto aO
	}
	dP = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	if dP != 0 {
		dQ = Fn9054(m, e, t)
		a = m.M
		ae = dQ
		goto M
	}
aO:
	dR = Fn9055(m, e, t)
	a = m.M
	ae = dR
	goto M
aN:
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a9 {
		goto N
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ba
	if ba != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
N:
	dS = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[115])))
	E = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dT = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(dT)+72))
	if bc == 0 {
		goto aP
	}
	dU = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, E, bb)
	a = m.M
	F = dU
aQ:
	bd = 1096
	if F != 0 {
		goto aM
	}
	be = 0
	bf = bd
	goto at
aP:
	dV = m.Env.PyObject_GetAttr(m, E, bb)
	a = m.M
	F = dV
	goto aQ
O:
	cz = m.G1
	Fn8862(m, cz+93762, cx, cz+1770)
	a = m.M
	I = cw
	J = bO
	K = cy
	goto m
q:
	p = f
	l = au
	q = av
	u = aw
	r = 0
	goto a
P:
	au = 0
	av = j
	aw = cv
	goto q
Q:
	cv = 1107
	goto P
r:
	I = f
	J = ck
	K = g
	goto m
e:
	p = G
	l = P
	q = as
	u = 1112
	r = x
	goto a
aR:
	e6 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(e6)+64))
	if cp == 0 {
		goto aS
	}
	e7 = m.G1
	e8 = m.Env.Py_EnterRecursiveCall(m, e7+14034)
	a = m.M
	if e8 != 0 {
		P = o
		goto e
	}
	cq = m.T0[cp].(func(*base.Module, int32, int32, int32) int32)(m, G, e, o)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cq != 0 {
		cs = cq
		goto R
	}
	e9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e9 != 0 {
		P = o
		goto e
	}
	fa = m.G1
	fb = m.G24
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	m.Env.PyErr_SetString(m, fc, fa+53068)
	a = m.M
	P = o
	goto e
aT:
	cc = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cd = 1
	if cd < cc {
		goto aU
	}
	ce = cd
aV:
	cf = m.Env.PyTuple_FromArray(m, e+20, ce+-1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cf
	if cf != 0 {
		goto aW
	}
	cw = f
	cx = 1111
	cy = g
	goto O
D:
	o = m.Env.PyDict_Copy(m, h)
	a = m.M
	if o != 0 {
		goto aR
	}
	P = 0
	goto e
g:
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bC {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bC + 1
aX:
	eq = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[116])))
	er = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(er)+72))
	if bE == 0 {
		goto aY
	}
	es = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, c, bD)
	a = m.M
	z = es
aZ:
	if z != 0 {
		goto a0
	}
	bH = 0
a1:
	az = d
	aA = bH
	X = d
	aB = 1106
	aC = j
	goto p
az:
	d9 = m.Env.PyObject_GetAttr(m, c, br)
	a = m.M
	i = d9
	goto aA
aB:
	eb = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[117])))
	ec = m.G26
	if i == bt {
		y = ec
		goto h
	}
	bu = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ed = m.G27
	if bu != ed {
		goto a2
	}
	ee = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ef = m.G14
	if ee&-6 != 8 {
		y = ef
		goto h
	}
	eg = *(*int32)(unsafe.Add(a, uint32(i)+12))
	eh = m.G14
	ei = m.G26
	if eg == 1 {
		goto a3
	}
	bv = eh
a4:
	y = bv
h:
	by = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < by {
		goto S
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bz
	if bz != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	en = m.G14
	bA = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < bA {
		j = y
		goto g
	}
	eo = m.G14
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = bB
	if bB != 0 {
		j = y
		goto g
	}
	ep = m.G14
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
	j = y
	goto g
a2:
	ej = m.G25
	if bu != ej {
		goto a5
	}
	fh = *(*float64)(unsafe.Add(a, uint32(i)+8))
	ek = m.G14
	el = m.G26
	if base.F64_eq(fh, float64(1)) != 0 {
		goto a6
	}
	bw = ek
a7:
	y = bw
	goto h
a3:
	bv = ei
	goto a4
a5:
	em = m.G14
	bx = m.Env.PyObject_RichCompare(m, i, bt, int32(2))
	a = m.M
	if bx != 0 {
		y = bx
		goto h
	}
	az = d
	aA = 0
	X = i
	aB = 1104
	aC = em
	goto p
a6:
	bw = el
	goto a7
aY:
	et = m.Env.PyObject_GetAttr(m, c, bD)
	a = m.M
	z = et
	goto aZ
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	ey = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	f = m.Env.PyObject_VectorcallMethod(m, ez, b+32, int32(-2147483645), int32(0))
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bI {
		goto T
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bJ
	if bJ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
T:
	bK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bK {
		goto U
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bL
	if bL != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
U:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bM = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bM {
		goto V
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bN
	if bN != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
V:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bO
	if f != 0 {
		goto a9
	}
	cw = d
	cx = 1106
	cy = j
	goto O
a0:
	eu = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[118])))
	ev = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(ev)+72))
	if bG == 0 {
		goto ba
	}
	ew = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, c, bF)
	a = m.M
	af = ew
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af
	if af != 0 {
		goto a8
	}
	bH = z
	goto a1
ba:
	ex = m.Env.PyObject_GetAttr(m, c, bF)
	a = m.M
	af = ex
	goto bb
a9:
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bP {
		goto W
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bQ
	if bQ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	bR = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[119])))
	ar = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[120])))
	eB = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, eA, ar, eB)
	a = m.M
	if O == 0 {
		goto bc
	}
	bS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bS {
		A = O
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bS + 1
	A = O
X:
	bV = m.Env.PyObject_IsInstance(m, f, A)
	a = m.M
	if bV != -1 {
		goto bd
	}
	B = A
	T = 0
	U = j
	V = 1107
	W = f
	goto d
bc:
	bT = m.Env.PyErr_Occurred(m)
	a = m.M
	if bT == 0 {
		goto be
	}
	eC = m.G20
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_GivenExceptionMatches(m, bT, eD)
	a = m.M
	if eE == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	bU = Fn8860(m, ar)
	a = m.M
	if bU == 0 {
		goto Q
	}
	A = bU
	goto X
bd:
	bW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bW {
		goto Y
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bX
	if bX != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Y:
	if bV != 0 {
		goto bf
	}
	g = j
bg:
	eV = m.G26
	if g == eV {
		goto Z
	}
	eW = m.G14
	if g == eW {
		goto Z
	}
	eX = m.G5
	if g != eX {
		goto bh
	}
Z:
	eY = m.G26
	cb = base.B2i32(g == eY)
bi:
	if cb != 0 {
		goto aT
	}
	G = f
	as = g
	goto D
bf:
	eF = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[111])))
	eG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(eG)+72))
	if bZ == 0 {
		goto bj
	}
	eH = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, c, bY)
	a = m.M
	k = eH
bk:
	if k != 0 {
		goto bl
	}
	cv = 1108
	goto P
bj:
	eI = m.Env.PyObject_GetAttr(m, c, bY)
	a = m.M
	k = eI
	goto bk
bl:
	eJ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[117])))
	eK = m.G26
	if k == b0 {
		ag = eK
		goto s
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eL = m.G27
	if b1 != eL {
		goto bm
	}
	eM = *(*int32)(unsafe.Add(a, uint32(k)+8))
	eN = m.G14
	if eM&-6 != 8 {
		ag = eN
		goto s
	}
	eO = *(*int32)(unsafe.Add(a, uint32(k)+12))
	eP = m.G14
	eQ = m.G26
	if eO == 1 {
		goto bn
	}
	b2 = eP
bo:
	ag = b2
s:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag
bp:
	b5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b5 {
		goto aa
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b6
	if b6 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aa:
	eU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	b7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b7 {
		goto ab
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b8
	if b8 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	g = eU
	goto bg
bq:
	b4 = m.Env.PyObject_RichCompare(m, k, b0, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b4
	if b4 != 0 {
		goto bp
	}
	B = k
	T = 0
	U = j
	V = 1108
	W = f
	goto d
bm:
	eR = m.G25
	if b1 != eR {
		goto bq
	}
	fi = *(*float64)(unsafe.Add(a, uint32(k)+8))
	eS = m.G14
	eT = m.G26
	if base.F64_eq(fi, float64(1)) != 0 {
		goto br
	}
	b3 = eS
bs:
	ag = b3
	goto s
bn:
	b2 = eQ
	goto bo
br:
	b3 = eT
	goto bs
bh:
	b9 = 0
	ca = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if b9 <= ca {
		cb = ca
		goto bi
	}
	au = b9
	av = g
	aw = 1110
	goto q
aU:
	ce = cc
	goto aV
aW:
	v = m.Env.PyDict_Copy(m, h)
	a = m.M
	if v == 0 {
		au = 0
		av = g
		aw = 1111
		goto q
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(eZ)+64))
	if ch == 0 {
		goto bt
	}
	e0 = m.G1
	e1 = m.Env.Py_EnterRecursiveCall(m, e0+14034)
	a = m.M
	if e1 != 0 {
		goto ac
	}
	ci = m.T0[ch].(func(*base.Module, int32, int32, int32) int32)(m, f, cg, v)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ci != 0 {
		ck = ci
		goto ad
	}
	e2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e2 != 0 {
		goto ac
	}
	e3 = m.G1
	e4 = m.G24
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	m.Env.PyErr_SetString(m, e5, e3+53068)
	a = m.M
ac:
	B = v
	T = 0
	U = g
	V = 1111
	W = f
	goto d
ad:
	at = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cl = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cl {
		goto ae
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cm
	if cm != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	cn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cn {
		goto r
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = co
	if co != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto r
bt:
	cj = m.Env.PyObject_Call(m, f, cg, v)
	a = m.M
	if cj != 0 {
		ck = cj
		goto ad
	}
	B = v
	T = 0
	U = g
	V = 1111
	W = f
	goto d
R:
	ct = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ct {
		goto af
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cu
	if cu != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
af:
	I = G
	J = cs
	K = as
	goto m
aS:
	cr = m.Env.PyObject_Call(m, G, e, o)
	a = m.M
	if cr == 0 {
		P = o
		goto e
	}
	cs = cr
	goto R
aw:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cE = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cE {
		goto ag
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cF
	if cF != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ag:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q
	ff = m.G16
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	R = Fn8850(m, fg, b+36, -2147483647)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cG {
		goto ah
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cH
	if cH != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ah:
	if R == 0 {
		S = ay
		goto f
	}
	H = 0
	Fn8895(m, R, H, H, H)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cI {
		S = H
		goto f
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cJ
	if cJ != 0 {
		S = H
		goto f
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	S = H
	goto f
}
func Fn9992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, av, b, F, l, G, t, H, u, I, v, J, aw, ax, w, K int32
	var x, L, y, N, n, ay, az, aA, aB, aC, O, P, z, A, aD, B int32
	var C, f, g, aE, aF, aG, aH, Q, aI, h, e, i, R, aJ, aK, aL int32
	var S, c, T, aM, U, aN, aO, V, aP, W, aQ, aR, X, Y, aS, Z int32
	var aT, aa, aU, aV, ab, ac, ad, ae, af, ag, aW, o, D, ah, d, ai int32
	var aj, ak, al, am, an, j, p, aX, aY, aZ, q, ao, ap, r, aq, ar int32
	var s, as, at, au, k int32
	var a0, a1 int64
	_, _ = aA, aZ
	E = 0
	av = m.G0
	b = av - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	F = m.G1
	a0 = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a1
	if l3 == E {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto k
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 81697
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29060
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, n+106516, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	if at != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	au = m.G1
	Fn9939(m, au+81681, 196, au+3230)
	a = m.M
	k = 0
d:
	m.G0 = b + 96
	return k
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 81697
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 29060
	aX = m.G16
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, p+106516, b+32)
	a = m.M
	goto b
s:
	j = g + 2
	goto a
t:
	j = g + 3
	goto a
u:
	j = l2 + A
	goto a
e:
	aI = m.G33
	h = *(*int32)(unsafe.Add(a, uint32(b)+88))
	e = *(*int32)(unsafe.Add(a, uint32(b)+84))
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	R = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < R {
		goto v
	}
	aJ = m.G33
	*(*int32)(unsafe.Add(a, uint32(aJ))) = R + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[123])))
	S = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	c = m.Env.PyObject_VectorcallMethod(m, aL, b+64, int32(-2147483645), int32(0))
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		goto n
	}
	aM = m.G33
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = U
	if U != 0 {
		goto n
	}
	aN = m.G33
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
n:
	if c == 0 {
		goto w
	}
	aO = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[124])))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aP)+76))
	if W == 0 {
		goto x
	}
	aQ = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, c, V, e)
	a = m.M
	X = aQ
y:
	Y = 0
	if Y <= X {
		goto z
	}
	af = 198
A:
	ag = m.G1
	Fn9939(m, ag+81681, af, ag+3230)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	o = Y
	D = aW
B:
	if 1073741823 < D {
		d = o
		goto f
	}
	ah = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		d = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = o
f:
	if i == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	if e == 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto j
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	if h == 0 {
		k = d
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		k = d
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = d
	goto d
o:
	O = 3
	P = l2 & O
	if P == O {
		C = l2
		goto C
	}
	z = b + 80 + l2<<2
	A = 0
D:
	aD = *(*int32)(unsafe.Add(a, uint32(z)))
	if aD == 0 {
		goto u
	}
	B = A + 1
	if P^B != 3 {
		z = z + 4
		A = B
		goto D
	}
	C = l2 + B
C:
	if uint32(l2) < 3 {
		goto e
	}
	f = b + 80 + C<<2
	g = C
E:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if aE == 0 {
		j = g
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aF != 0 {
		goto F
	}
	j = g + 1
	goto a
p:
	aB = m.G1
	aC = Fn9979(m, l3, G, b+64, b+80, l2, l, aB+81697)
	a = m.M
	if aC < 0 {
		goto b
	}
	goto o
k:
	if l2 != 3 {
		goto r
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto e
l:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	aw = m.G1
	ax = Fn9979(m, l3, G, b+64, b+80, l2, l, aw+81697)
	a = m.M
	if ax < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto o
m:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	goto l
q:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < H {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	goto m
F:
	aG = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aG == 0 {
		goto s
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aH == 0 {
		goto t
	}
	Q = g + 4
	if Q != 3 {
		f = f + 16
		g = Q
		goto E
	}
	goto e
M:
	ae = ac + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	o = c
	D = ae
	goto B
w:
	ad = m.G1
	Fn9939(m, ad+81681, 197, ad+3230)
	a = m.M
	d = 0
	goto f
x:
	aR = m.Env.PyObject_SetAttr(m, c, V, e)
	a = m.M
	X = aR
	goto y
z:
	aS = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[125])))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(aT)+76))
	if aa == 0 {
		goto N
	}
	aU = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, c, Z, h)
	a = m.M
	ab = aU
O:
	if 0 <= ab {
		goto P
	}
	af = 199
	goto A
N:
	aV = m.Env.PyObject_SetAttr(m, c, Z, h)
	a = m.M
	ab = aV
	goto O
P:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if ac <= 1073741823 {
		goto M
	}
	d = c
	goto f
}
func Fn10192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c0, c, aE, c1, U, aF, aj, aG, ak, aH, al, c2, c3, am, aI, an int32
	var aJ, V, c4, c5, c6, ao, c7, c8, aK, ap, aq, aL, c9, aM, aN, ar int32
	var z, A, da, db, dc, dd, aO, b, d, aP, de, aQ, df, aR, dg, dh int32
	var B, aS, aT, di, dj, as, aU, dk, dl, dm, aV, dn, aW, do, dp, j int32
	var dq, G, dr, ds, at, dt, du, dv, aX, t, dw, dx, dy, dz, dA, au int32
	var aY, aZ, a0, dB, H, a1, a2, a3, a4, dC, dD, W, a5, a6, a7, a8 int32
	var dE, av, a9, dF, dG, dH, ba, dI, bb, dJ, dK, o, dL, dM, dN, dO int32
	var bc, bd, be, bf, bg, bh, dP, dQ, bi, bj, bk, dR, bl, dS, bm, dT int32
	var dU, C, bn, bo, dV, bp, bq, v, dW, br, dX, bs, dY, dZ, w, bt int32
	var bu, bv, bw, bx, by, bz, u, d0, bA, d1, bB, d2, d3, n, bC, d4 int32
	var d5, d6, bD, bE, bF, bG, d7, I, aw, bH, bI, D, d8, X, bJ, bK int32
	var ax, bL, bM, bN, bO, bP, e, d9, bQ, ea, bR, eb, ec, p, bS, bT int32
	var ed, ee, f, bU, ay, bV, bW, bX, ef, eg, eh, ei, bY, bZ, ej, ek int32
	var el, em, b0, b1, b2, b3, en, eo, Y, b4, b5, b6, b7, ep, b8, eq int32
	var b9, er, es, E, ca, cb, et, eu, cc, ev, cd, ew, ex, x, y, ce int32
	var cf, ey, cg, ez, ch, eA, eB, ci, cj, ck, eC, cl, eD, cm, eE, eF int32
	var q, eG, eH, eI, eJ, cn, co, cp, cq, cr, cs, eK, eL, Z, ct, cu int32
	var cv, cw, cx, cy, cz, aa, ab, cA, cB, cC, cD, az, aA, aB, F, J int32
	var K, L, N, cE, cF, O, P, Q, R, cG, cH, cI, cJ, cK, cL, g int32
	var h, k, cM, eM, ac, aC, aD, ad, cN, r, s, cO, i, l, cP, cQ int32
	var ae, cR, cS, af, cT, cU, S, ag, eN, eO, eP, ah, cV, cW, ai, cX int32
	var cY, cZ, T int32
	var eQ int64
	_, _ = c6, eP
	c0 = m.G0
	c = c0 - 80
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 0
	aE = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = c1
	eQ = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = eQ
	if l3 == 0 {
		goto u
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto f
	}
	if U == 0 {
		goto u
	}
	aF = l1 + l2<<2
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto v
	case 2:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = V + 46552
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = V + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = V + 29060
	c4 = m.G16
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_Format(m, c5, V+106516, c)
	a = m.M
g:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if ai == 0 {
		goto n
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cX {
		goto n
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cY
	if cY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
n:
	cZ = m.G1
	Fn10030(m, cZ+46527, 527, cZ+1036)
	a = m.M
	T = 0
h:
	m.G0 = c + 80
	return T
f:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if ah == 0 {
		goto g
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cV {
		goto g
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cW
	if cW != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = S
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 2
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ag + 46552
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ag + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ag + 29060
	eN = m.G16
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = m.Env.PyErr_Format(m, eO, ag+106516, c+32)
	a = m.M
	goto f
ag:
	S = z + 2
	goto e
ah:
	S = z + 3
	goto e
i:
	b = *(*int32)(unsafe.Add(a, uint32(c)+72))
	d = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aP + 1
ai:
	de = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[128])))
	df = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(df)+72))
	if aR == 0 {
		goto aj
	}
	dg = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, b, aQ)
	a = m.M
	B = dg
ak:
	if B != 0 {
		goto al
	}
	r = d
	s = 532
b:
	cO = m.G1
	Fn10030(m, cO+46527, s, cO+1036)
	a = m.M
	i = 0
	l = r
c:
	cP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cP {
		goto w
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cQ
	if cQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if ae == 0 {
		goto o
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cR {
		goto o
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cS
	if cS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
o:
	af = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if af == 0 {
		T = i
		goto h
	}
	cT = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cT {
		T = i
		goto h
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cU
	if cU != 0 {
		T = i
		goto h
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	T = i
	goto h
x:
	aK = (2 - l2) & 3
	if aK == 0 {
		ar = l2
		goto am
	}
	ap = l2
	aq = c + 72 + l2<<2
	aL = aK
an:
	c9 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if c9 == 0 {
		S = ap
		goto e
	}
	aM = ap + 1
	aN = aL + -1
	if aN != 0 {
		ap = aM
		aq = aq + 4
		aL = aN
		goto an
	}
	ar = aM
am:
	if uint32(l2+1) < 3 {
		goto i
	}
	z = ar
	A = c + 72 + ar<<2
ao:
	da = *(*int32)(unsafe.Add(a, uint32(A)))
	if da == 0 {
		S = z
		goto e
	}
	db = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if db != 0 {
		goto ap
	}
	S = z + 1
	goto e
ad:
	ao = 0
	c7 = m.G1
	c8 = Fn10131(m, l3, aF, c+56, ao, c+72, l2, U, c7+46552, ao)
	a = m.M
	if c8 < ao {
		goto f
	}
	goto x
u:
	if l2 != 2 {
		goto af
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aI {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aI + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aJ {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aJ + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = an
	goto i
v:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aH {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aH + 1
as:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ak
	al = 0
	c2 = m.G1
	c3 = Fn10131(m, l3, aF, c+56, al, c+72, l2, U, c2+46552, al)
	a = m.M
	if c3 < al {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto x
ae:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aG {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aG + 1
at:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aj
	goto v
ap:
	dc = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if dc == 0 {
		goto ag
	}
	dd = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if dd == 0 {
		goto ah
	}
	aO = z + 4
	if aO != 2 {
		z = aO
		A = A + 16
		goto ao
	}
	goto i
aj:
	dh = m.Env.PyObject_GetAttr(m, b, aQ)
	a = m.M
	B = dh
	goto ak
al:
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aS {
		goto y
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aT
	if aT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
y:
	di = m.G5
	if B != di {
		goto au
	}
	dj = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[129])))
	aU = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aU {
		i = as
		l = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aU + 1
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[129])))
	i = dl
	l = d
	goto c
au:
	dm = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[130])))
	dn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(dn)+72))
	if aW == 0 {
		goto av
	}
	do = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, b, aV)
	a = m.M
	j = do
aw:
	if j != 0 {
		goto ax
	}
	r = d
	s = 535
	goto b
av:
	dp = m.Env.PyObject_GetAttr(m, b, aV)
	a = m.M
	j = dp
	goto aw
ax:
	dq = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[131])))
	dr = m.G5
	if G != dr {
		goto ay
	}
	ds = m.G5
	if j != ds {
		goto j
	}
	H = 1
k:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a1 {
		goto z
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a2
	if a2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	if H == 0 {
		goto az
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a3 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = a3 + 1
aA:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = a4
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	W = m.Env.PyObject_VectorcallMethod(m, dD, c+56, int32(-2147483647), a4)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a5 {
		goto A
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a6
	if a6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
A:
	if W != 0 {
		goto aB
	}
	r = d
	s = 536
	goto b
B:
	if 1073741823 < aD {
		i = ac
		l = ad
		goto c
	}
	cN = aD + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cN
	if cN != 0 {
		i = ac
		l = ad
		goto c
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	i = ac
	l = ad
	goto c
a:
	cM = m.G1
	Fn10030(m, cM+46527, k, cM+1036)
	a = m.M
	if g != 0 {
		goto aC
	}
	i = 0
	l = h
	goto c
C:
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
	g = cI
	h = cJ
	k = cL
	goto a
p:
	cG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cG {
		g = O
		h = P
		k = R
		goto a
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cH
	if cH != 0 {
		g = O
		h = P
		k = R
		goto a
	}
	cI = O
	cJ = P
	cK = Q
	cL = R
	goto C
l:
	cE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cE {
		goto D
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cF
	if cF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
D:
	if L == 0 {
		g = J
		h = K
		k = N
		goto a
	}
	O = J
	P = K
	Q = L
	R = N
	goto p
q:
	F = az
	J = aA
	K = d
	L = 0
	N = aB
	goto l
E:
	az = cC
	aA = 0
	aB = cD
	goto q
aD:
	dB = m.Env.PyUnicode_Equal(m, j, G)
	a = m.M
	H = base.B2i32(dB != 0)
	goto k
j:
	aX = 535
	t = m.Env.PyObject_RichCompare(m, j, G, int32(2))
	a = m.M
	if t == 0 {
		cC = j
		cD = aX
		goto E
	}
	dw = m.G26
	if t == dw {
		goto F
	}
	dx = m.G14
	if t == dx {
		goto F
	}
	dy = m.G5
	if t != dy {
		goto aE
	}
F:
	dz = m.G26
	au = base.B2i32(t == dz)
aF:
	aY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aY {
		goto G
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aZ
	if aZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
G:
	a0 = 0
	if au < a0 {
		az = j
		aA = a0
		aB = aX
		goto q
	}
	H = au
	goto k
ay:
	at = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dt = m.G25
	if at == dt {
		goto j
	}
	du = m.G27
	if at != du {
		goto aG
	}
	if j != G {
		goto j
	}
	H = 1
	goto k
aG:
	dv = m.G33
	if at != dv {
		goto j
	}
	if j != G {
		goto aD
	}
	H = 1
	goto k
aE:
	dA = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	au = dA
	goto aF
az:
	dH = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[133])))
	dI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(dI)+72))
	if bb == 0 {
		goto aH
	}
	dJ = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, b, ba)
	a = m.M
	o = dJ
aI:
	if o != 0 {
		goto aJ
	}
	r = d
	s = 539
	goto b
aB:
	a7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a7 {
		goto H
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = a8
	if a8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
H:
	dE = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[129])))
	a9 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a9 {
		i = av
		l = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a9 + 1
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[129])))
	i = dG
	l = d
	goto c
aH:
	dK = m.Env.PyObject_GetAttr(m, b, ba)
	a = m.M
	o = dK
	goto aI
aJ:
	dL = m.G26
	if o == dL {
		goto I
	}
	dM = m.G14
	if o == dM {
		goto I
	}
	dN = m.G5
	if o != dN {
		goto aK
	}
I:
	dO = m.G26
	be = base.B2i32(o == dO)
aL:
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bf {
		goto J
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bg
	if bg != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
J:
	if be == 0 {
		goto aM
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bh {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bh + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = d
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	bi = m.Env.PyObject_VectorcallMethod(m, dQ, c+56, int32(-2147483646), int32(0))
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bj {
		goto K
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bk
	if bk != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
K:
	if bi != 0 {
		i = bi
		l = d
		goto c
	}
	r = d
	s = 540
	goto b
aK:
	bc = 0
	bd = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if bc <= bd {
		be = bd
		goto aL
	}
	az = o
	aA = bc
	aB = 539
	goto q
aM:
	dR = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[135])))
	dS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(dS)+72))
	if bm == 0 {
		goto aO
	}
	dT = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, b, bl)
	a = m.M
	C = dT
aP:
	if C != 0 {
		goto aQ
	}
	r = d
	s = 542
	goto b
aO:
	dU = m.Env.PyObject_GetAttr(m, b, bl)
	a = m.M
	C = dU
	goto aP
aQ:
	bn = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bn {
		goto L
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bo
	if bo != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
L:
	dV = m.G5
	if C == dV {
		e = d
		goto r
	}
	bp = 543
	bq = m.Env.PyObject_Size(m, d)
	a = m.M
	if bq == -1 {
		r = d
		s = bp
		goto b
	}
	v = m.Env.PyLong_FromSsize_t(m, bq)
	a = m.M
	if v == 0 {
		r = d
		s = bp
		goto b
	}
	dW = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[135])))
	dX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(dX)+72))
	if bs == 0 {
		goto aR
	}
	dY = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, b, br)
	a = m.M
	w = dY
aS:
	bt = 543
	if w == 0 {
		cC = v
		cD = bt
		goto E
	}
	bu = 0
	bv = Fn10152(m, v, w)
	a = m.M
	if bv < bu {
		F = v
		J = bu
		K = d
		L = w
		N = bt
		goto l
	}
	bw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bw {
		goto M
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bx
	if bx != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
M:
	by = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < by {
		goto N
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bz
	if bz != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
N:
	if bv == 0 {
		e = d
		goto r
	}
	u = m.Env.PyMemoryView_FromObject(m, d)
	a = m.M
	if u != 0 {
		goto aT
	}
	r = d
	s = 545
	goto b
r:
	d9 = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[128])))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(ea)+72))
	if bR == 0 {
		goto aU
	}
	eb = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, b, bQ)
	a = m.M
	p = eb
aV:
	bS = 550
	if p == 0 {
		r = e
		s = bS
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bT {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bT + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = e
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = p
	f = m.Env.PyObject_VectorcallMethod(m, ee, c+56, int32(-2147483646), int32(0))
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bU {
		goto s
	}
	ay = bU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ay
	if ay != 0 {
		bW = ay
		goto aX
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bV {
		goto s
	}
	bW = bV
aX:
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bX
	if bX != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	if f == 0 {
		r = e
		s = bS
		goto b
	}
	ef = m.G26
	if f == ef {
		goto O
	}
	eg = m.G14
	if f == eg {
		goto O
	}
	eh = m.G5
	if f != eh {
		goto aY
	}
O:
	ei = m.G26
	bZ = base.B2i32(f == ei)
aZ:
	if bZ != 0 {
		goto P
	}
	ej = m.G26
	if e == ej {
		goto Q
	}
	ek = m.G14
	if e == ek {
		goto Q
	}
	el = m.G5
	if e != el {
		goto a0
	}
Q:
	em = m.G26
	b1 = base.B2i32(e == em)
a1:
	if b1 == 0 {
		goto P
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < b2 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = b2 + 1
a2:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = b3
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	Y = m.Env.PyObject_VectorcallMethod(m, eo, c+56, int32(-2147483647), b3)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < b4 {
		goto R
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = b5
	if b5 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
R:
	if Y != 0 {
		goto a3
	}
	g = f
	h = e
	k = 554
	goto a
aR:
	dZ = m.Env.PyObject_GetAttr(m, b, br)
	a = m.M
	w = dZ
	goto aS
aT:
	d0 = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[135])))
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(d1)+72))
	if bB == 0 {
		goto a4
	}
	d2 = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, b, bA)
	a = m.M
	n = d2
a5:
	bC = 545
	if n != 0 {
		goto a6
	}
	O = 0
	P = d
	Q = u
	R = bC
	goto p
a4:
	d3 = m.Env.PyObject_GetAttr(m, b, bA)
	a = m.M
	n = d3
	goto a5
a6:
	d4 = m.G5
	if n != d4 {
		goto a7
	}
	X = 2147483647
t:
	bJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bJ {
		goto S
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bK
	if bK != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
S:
	ax = 0
	bL = m.Env.PySequence_GetSlice(m, u, ax, X)
	a = m.M
	if bL == ax {
		O = ax
		P = d
		Q = u
		R = bC
		goto p
	}
	bM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bM {
		goto T
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bN
	if bN != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
T:
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bO {
		goto U
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bP
	if bP != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
U:
	e = bL
	goto r
a7:
	d5 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(d5)+87)))
	if d6&1 == 0 {
		goto a8
	}
	bD = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bE = int32(uint32(bD) >> 3)
	switch bE {
	case 0:
		X = bE
		goto t
	case 1:
		goto a9
	default:
	}
	d7 = m.Env.PyLong_AsSsize_t(m, n)
	a = m.M
	D = d7
m:
	if D != -1 {
		X = D
		goto t
	}
ba:
	d8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d8 == 0 {
		goto bb
	}
	F = n
	J = 0
	K = d
	L = u
	N = 545
	goto l
a8:
	I = m.Env.PyNumber_Index(m, n)
	a = m.M
	if I == 0 {
		goto ba
	}
	aw = Fn10193(m, I)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bH {
		D = aw
		goto m
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bI
	if bI != 0 {
		D = aw
		goto m
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	D = aw
	goto m
a9:
	bF = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if bD&2 != 0 {
		goto bc
	}
	bG = bF
bd:
	D = bG
	goto m
bc:
	bG = 0 - bF
	goto bd
bb:
	X = -1
	goto t
aU:
	ec = m.Env.PyObject_GetAttr(m, b, bQ)
	a = m.M
	p = ec
	goto aV
aY:
	bY = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= bY {
		bZ = bY
		goto aZ
	}
	g = f
	h = e
	k = 551
	goto a
V:
	cA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cA {
		g = f
		h = e
		k = ab
		goto a
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cB
	if cB != 0 {
		g = f
		h = e
		k = ab
		goto a
	}
	cI = f
	cJ = e
	cK = aa
	cL = ab
	goto C
d:
	cy = *(*int32)(unsafe.Add(a, uint32(f)))
	if cy <= 1073741823 {
		goto be
	}
	i = f
	l = e
	goto c
W:
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
	goto d
P:
	ep = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[135])))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(eq)+72))
	if b9 == 0 {
		goto bf
	}
	er = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, b, b8)
	a = m.M
	E = er
bg:
	if E != 0 {
		goto bh
	}
	g = f
	h = e
	k = 555
	goto a
a0:
	b0 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= b0 {
		b1 = b0
		goto a1
	}
	g = f
	h = e
	k = 551
	goto a
a3:
	b6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b6 {
		goto d
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b7
	if b7 == 0 {
		cx = Y
		goto W
	}
	goto d
bf:
	es = m.Env.PyObject_GetAttr(m, b, b8)
	a = m.M
	E = es
	goto bg
bh:
	ca = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ca {
		goto X
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cb
	if cb != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
X:
	et = m.G5
	if E == et {
		goto d
	}
	eu = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[135])))
	ev = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(ev)+72))
	if cd == 0 {
		goto bi
	}
	ew = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, b, cc)
	a = m.M
	x = ew
bj:
	if x != 0 {
		goto bk
	}
	g = f
	h = e
	k = 556
	goto a
bi:
	ex = m.Env.PyObject_GetAttr(m, b, cc)
	a = m.M
	x = ex
	goto bj
bk:
	y = Fn10194(m, x, f, 1)
	a = m.M
	if y == 0 {
		F = x
		J = f
		K = e
		L = 0
		N = 556
		goto l
	}
	ce = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ce {
		goto Y
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cf
	if cf != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Y:
	ey = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[135])))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(ez)+76))
	if ch == 0 {
		goto bl
	}
	eA = m.T0[ch].(func(*base.Module, int32, int32, int32) int32)(m, b, cg, y)
	a = m.M
	ci = eA
bm:
	if 0 <= ci {
		goto bn
	}
	aa = y
	ab = 556
	goto V
bl:
	eB = m.Env.PyObject_SetAttr(m, b, cg, y)
	a = m.M
	ci = eB
	goto bm
bn:
	cj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cj {
		goto Z
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ck
	if ck != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Z:
	eC = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[135])))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(eD)+72))
	if cm == 0 {
		goto bo
	}
	eE = m.T0[cm].(func(*base.Module, int32, int32) int32)(m, b, cl)
	a = m.M
	q = eE
bp:
	if q != 0 {
		goto bq
	}
	g = f
	h = e
	k = 557
	goto a
bo:
	eF = m.Env.PyObject_GetAttr(m, b, cl)
	a = m.M
	q = eF
	goto bp
bq:
	eG = m.G26
	if q == eG {
		goto aa
	}
	eH = m.G14
	if q == eH {
		goto aa
	}
	eI = m.G5
	if q != eI {
		goto br
	}
aa:
	eJ = m.G26
	co = base.B2i32(q == eJ)
bs:
	cp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cp {
		goto ab
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cq
	if cq != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ab:
	if co != 0 {
		goto d
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cr {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = cr + 1
bt:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cs
	eK = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	Z = m.Env.PyObject_VectorcallMethod(m, eL, c+56, int32(-2147483647), cs)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ct {
		goto ac
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cu
	if cu != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ac:
	if Z != 0 {
		goto bu
	}
	g = f
	h = e
	k = 558
	goto a
br:
	cn = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= cn {
		co = cn
		goto bs
	}
	aa = q
	ab = 557
	goto V
bu:
	cv = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cv {
		goto d
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cw
	if cw != 0 {
		goto d
	}
	cx = Z
	goto W
be:
	cz = cy + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cz
	ac = f
	aC = f
	aD = cz
	ad = e
	goto B
aC:
	eM = *(*int32)(unsafe.Add(a, uint32(g)))
	ac = 0
	aC = g
	aD = eM
	ad = h
	goto B
}
func Fn10460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ea, b, bk, eb, aT, aU, bl, aV, bm, ec, ed, bn, ee, bo, ef, bp int32
	var aW, eg, aE, eh, ei, ej, aF, bq, br, aG, bs, aX, aY, bt, ek, bu int32
	var el, bv, aH, bw, R, em, aZ, en, ak, bx, S, eo, by, bz, bA, ep int32
	var eq, er, aI, bB, bC, bD, bE, es, et, eu, bF, n, ev, bG, ew, bH int32
	var ex, ey, h, bI, al, bJ, bK, bL, ez, a0, eA, am, bM, bN, eB, eC int32
	var eD, bO, o, eE, bP, eF, bQ, eG, eH, y, aJ, bR, bS, eI, eJ, z int32
	var bT, bU, eK, eL, a1, a2, bV, bW, bX, bY, bZ, b0, A, s, a3, eM int32
	var eN, B, b1, aK, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, e int32
	var cd, a4, eO, eP, T, ce, cf, cg, c, ch, ci, cj, ck, eQ, a5, a6 int32
	var cl, cm, eR, cn, aL, i, a7, co, j, eS, d, cp, cq, eT, eU, cr int32
	var cs, aM, ct, eV, cu, a8, cv, cw, an, eW, eX, eY, eZ, cx, cy, cz int32
	var e0, e1, e2, aN, cA, a9, cB, ba, cC, cD, ao, ap, cE, cF, g, cG int32
	var cH, e3, bb, C, aq, e4, e5, cI, cJ, cK, cL, cM, f, t, cN, cO int32
	var cP, cQ, cR, e6, e7, p, cS, cT, cU, aO, cV, e8, e9, cW, cX, cY int32
	var fa, fb, bc, bd, be, cZ, c0, fc, bf, fd, ar, c1, c2, fe, ff, fg int32
	var c3, q, fh, fi, bg, bh, c4, c5, c6, c7, c8, as, U, c9, da, db int32
	var dc, dd, de, df, k, dg, dh, di, dj, dk, aP, dl, dm, dn, do, dp int32
	var V, W, X, Y, Z, aa, ab, ac, dq, dr, ds, dt, du, fj, dv, dw int32
	var fk, fl, fm, u, v, w, x, dx, dy, dz, dA, dB, dC, dD, dE, dF int32
	var dG, dH, ad, ae, af, ag, ah, ai, aj, dI, dJ, dK, dL, dM, dN, dO int32
	var dP, dQ, bi, D, E, F, G, H, I, J, dR, dS, at, au, av, aw int32
	var aQ, K, dT, dU, dV, bj, ax, ay, az, aA, aB, dW, dX, L, N, O int32
	var P, Q, dY, dZ, d0, d1, d2, d3, d4, d5, r, l, aR, d6, d7, aS int32
	var d8, d9, aC, aD int32
	var fn int64
	_, _, _, _, _, _ = ej, eo, er, eZ, e2, fm
	ea = m.G0
	b = ea - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	bk = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eb
	fn = *(*int64)(unsafe.Add(a, uint32(bk)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fn
	if l3 == 0 {
		goto x
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aT < 0 {
		goto i
	}
	if aT == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto ai
	default:
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 7349
	eo = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ak
	}
	by = S + 7696
al:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = by
	if l2 < 1 {
		goto am
	}
	bz = 2
an:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bz
	if l2 < 1 {
		goto ao
	}
	bA = S + 29060
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bA
	ep = m.G16
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_Format(m, eq, S+106516, b)
	a = m.M
c:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aI == 0 {
		goto j
	}
	bB = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bB {
		goto j
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = bC
	if bC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
j:
	bD = m.G1
	Fn10311(m, bD+7325, 552, bD+2132)
	a = m.M
	aC = 0
	aD = b
d:
	m.G0 = aD + 128
	return aC
a:
	aR = *(*int32)(unsafe.Add(a, uint32(l)+104))
	if aR == 0 {
		goto k
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < d6 {
		goto k
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = d7
	if d7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
k:
	aS = *(*int32)(unsafe.Add(a, uint32(l)+108))
	if aS == 0 {
		aC = r
		aD = l
		goto d
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < d8 {
		aC = r
		aD = l
		goto d
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = d9
	if d9 != 0 {
		aC = r
		aD = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	aC = r
	aD = l
	goto d
A:
	d5 = m.G1
	Fn10311(m, d5+7325, d4, d5+2132)
	a = m.M
	r = 0
	l = b
	goto a
B:
	d4 = 554
	goto A
l:
	ev = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[139])))
	ew = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(ew)+72))
	if bH == 0 {
		goto aq
	}
	ex = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, n, bG)
	a = m.M
	h = ex
ar:
	bI = 0
	if h != 0 {
		goto as
	}
	al = 0
	V = bI
	W = n
	X = al
	Y = al
	Z = al
	aa = 554
	ab = al
	ac = al
m:
	dq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dq {
		ad = V
		ae = X
		af = Y
		ag = Z
		ah = aa
		ai = ab
		aj = ac
		goto e
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dr
	if dr != 0 {
		ad = V
		ae = X
		af = Y
		ag = Z
		ah = aa
		ai = ab
		aj = ac
		goto e
	}
	dA = V
	dB = W
	dC = X
	dD = Y
	dE = Z
	dF = aa
	dG = ab
	dH = ac
at:
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
	ad = dA
	ae = dC
	af = dD
	ag = dE
	ah = dF
	ai = dG
	aj = dH
e:
	if ai == 0 {
		at = ad
		au = ae
		av = af
		aw = ag
		aQ = ah
		K = aj
		goto n
	}
	D = ad
	E = ae
	F = af
	G = ag
	H = ah
	I = ai
	J = aj
f:
	dR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dR {
		at = D
		au = E
		av = F
		aw = G
		aQ = H
		K = J
		goto n
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dS
	if dS != 0 {
		at = D
		au = E
		av = F
		aw = G
		aQ = H
		K = J
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	at = D
	au = E
	av = F
	aw = G
	aQ = H
	K = J
n:
	if K == 0 {
		goto o
	}
	dT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dT {
		goto o
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dU
	if dU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
o:
	dV = m.G1
	Fn10311(m, dV+7325, aQ, dV+2132)
	a = m.M
	bj = 0
	if at == bj {
		L = bj
		N = b
		O = au
		P = av
		Q = aw
		goto p
	}
	ax = at
	ay = bj
	az = au
	aA = av
	aB = aw
C:
	dW = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dW {
		L = ay
		N = b
		O = az
		P = aA
		Q = aB
		goto p
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dX
	if dX != 0 {
		L = ay
		N = b
		O = az
		P = aA
		Q = aB
		goto p
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	L = ay
	N = b
	O = az
	P = aA
	Q = aB
p:
	if Q == 0 {
		goto q
	}
	dY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dY {
		goto q
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dZ
	if dZ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
q:
	if O == 0 {
		goto r
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < d0 {
		goto r
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = d1
	if d1 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
r:
	if P == 0 {
		r = L
		l = N
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d2 {
		r = L
		l = N
		goto a
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d3
	if d3 != 0 {
		r = L
		l = N
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	r = L
	l = N
	goto a
au:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto av
	}
	es = m.G20
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = m.Env.PyErr_GivenExceptionMatches(m, bE, et)
	a = m.M
	if eu == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	bF = Fn10304(m, aZ)
	a = m.M
	if bF == 0 {
		goto B
	}
	n = bF
	goto l
g:
	bw = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(b)+104))
	em = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[140])))
	aZ = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[141])))
	en = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, em, aZ, en)
	a = m.M
	if ak == 0 {
		goto au
	}
	bx = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bx {
		n = ak
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bx + 1
	n = ak
	goto l
x:
	switch l2 + -1 {
	case 0:
		aX = 0
		goto D
	case 1:
		goto aw
	default:
		goto aj
	}
i:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aF == 0 {
		goto c
	}
	bq = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bq {
		goto c
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = br
	if br != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	goto c
y:
	ec = m.G1
	ed = Fn10403(m, l3, l1+l2<<2, b+112, b+104, l2, aT, ec+7349)
	a = m.M
	if ed < 0 {
		goto i
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bn != 0 {
		aW = bn
		goto ax
	}
	ee = m.G5
	bo = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < bo {
		goto ay
	}
	ef = m.G5
	*(*int32)(unsafe.Add(a, uint32(ef))) = bo + 1
ay:
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp
	aW = bp
ax:
	if l2 != 0 {
		aH = aW
		goto g
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if eg != 0 {
		aH = aW
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aE + 7349
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aE + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aE + 107136
	eh = m.G16
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_Format(m, ei, aE+106516, b+80)
	a = m.M
	goto i
z:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bm {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bm + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aV
	goto y
ai:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bl {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bl + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aU
	goto z
D:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bt {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bt + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aY
	if aX != 0 {
		aH = aX
		goto g
	}
	ek = m.G5
	bu = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < bu {
		goto aC
	}
	el = m.G5
	*(*int32)(unsafe.Add(a, uint32(el))) = bu + 1
aC:
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bv
	aH = bv
	goto g
aw:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bs {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bs + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aG
	aX = aG
	goto D
ak:
	by = S + 8377
	goto al
am:
	bz = 1
	goto an
ao:
	bA = S + 107136
	goto ap
aq:
	ey = m.Env.PyObject_GetAttr(m, n, bG)
	a = m.M
	h = ey
	goto ar
E:
	bi = 0
	D = bi
	E = bi
	F = dO
	G = bi
	H = dP
	I = h
	J = dQ
	goto f
F:
	dN = 0
	dO = dN
	dP = 556
	dQ = dN
	goto E
G:
	dM = m.G1
	Fn10311(m, dM+7325, dI, dM+2132)
	a = m.M
	ax = e
	ay = 0
	az = dJ
	aA = dK
	aB = dL
	goto C
b:
	dx = *(*int32)(unsafe.Add(a, uint32(u)))
	if dx <= 1073741823 {
		goto aE
	}
	ad = e
	ae = v
	af = w
	ag = c
	ah = x
	ai = c
	aj = 0
	goto e
H:
	dt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dt {
		goto I
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = du
	if du != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	fj = Fn10423(m)
	a = m.M
	if fj != 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ds
	dv = m.G1
	if C != 0 {
		goto aG
	}
	dw = 29060
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dv + dw
	fk = m.G34
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = m.Env.PyErr_Format(m, fl, dv+55638, b+64)
	a = m.M
aF:
	D = e
	E = j
	F = i
	G = c
	H = 561
	I = c
	J = C
	goto f
s:
	dI = 563
	dJ = be
	dK = bd
	dL = c
	goto G
as:
	bJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bJ {
		goto J
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bK
	if bK != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	bL = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[140])))
	a0 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[141])))
	eA = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, ez, a0, eA)
	a = m.M
	if am == 0 {
		goto aI
	}
	bM = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bM {
		o = am
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bM + 1
	o = am
K:
	eE = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[142])))
	eF = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(eF)+72))
	if bQ == 0 {
		goto aJ
	}
	eG = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, o, bP)
	a = m.M
	y = eG
aK:
	if y != 0 {
		goto aL
	}
	aJ = 0
	V = bI
	W = o
	X = aJ
	Y = aJ
	Z = aJ
	aa = 556
	ab = h
	ac = aJ
	goto m
aI:
	bN = m.Env.PyErr_Occurred(m)
	a = m.M
	if bN == 0 {
		goto aM
	}
	eB = m.G20
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_GivenExceptionMatches(m, bN, eC)
	a = m.M
	if eD == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aM:
	bO = Fn10304(m, a0)
	a = m.M
	if bO == 0 {
		goto F
	}
	o = bO
	goto K
aJ:
	eH = m.Env.PyObject_GetAttr(m, o, bP)
	a = m.M
	y = eH
	goto aK
aL:
	bR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bR {
		goto L
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bS
	if bS != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
L:
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[143])))
	z = m.Env.PyNumber_Add(m, y, eJ)
	a = m.M
	if z == 0 {
		dO = 0
		dP = 556
		dQ = y
		goto E
	}
	bT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bT {
		goto M
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bU
	if bU != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
M:
	eK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eL = m.G32
	if eK == eL {
		goto aN
	}
	bZ = b + 112 | 4
	b0 = -2147483647
	A = h
	s = 0
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = z
	a3 = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eN
	B = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[146])))
	if B == 0 {
		goto aP
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b1 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = b1 + 1
aQ:
	aK = m.Env.PyObject_Vectorcall(m, A, bZ, b0, B)
	a = m.M
	if s == 0 {
		goto t
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b2 {
		goto t
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b3
	if b3 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	b4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b4 {
		goto N
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b5
	if b5 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
N:
	b6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b6 {
		goto O
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b7
	if b7 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
O:
	b8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b8 {
		goto P
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b9
	if b9 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
P:
	if aK != 0 {
		goto aR
	}
	ca = m.G1
	Fn10311(m, ca+7325, 554, ca+2132)
	a = m.M
	r = 0
	l = b
	goto a
aN:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bV {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bV + 1
aS:
	bW = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bW {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bW + 1
aT:
	bX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bX {
		goto Q
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bY
	if bY != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	bZ = b + 112
	b0 = 2
	A = a1
	s = a2
	goto aO
R:
	do = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < do {
		goto S
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dp
	if dp != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
S:
	V = dn
	W = dg
	X = dl
	Y = dh
	Z = dm
	aa = di
	ab = dj
	ac = dk
	goto m
aP:
	df = 554
	k = 0
	if s == k {
		V = k
		W = z
		X = k
		Y = k
		Z = k
		aa = df
		ab = A
		ac = k
		goto m
	}
	dg = z
	dh = k
	di = df
	dj = A
	dk = k
	aP = s
	dl = k
	dm = k
	dn = k
	goto R
aR:
	cb = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cb {
		goto T
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = cc
	if cc != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
T:
	e = m.Env.PyList_New(m, int32(0))
	a = m.M
	if e == 0 {
		d4 = 559
		goto A
	}
	cd = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cd {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cd + 1
aU:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a4
	eO = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = R
	T = m.Env.PyObject_VectorcallMethod(m, eP, b+112, int32(-2147483647), a4)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ce {
		goto U
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cf
	if cf != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
U:
	if T == 0 {
		cg = 0
		dI = 560
		dJ = cg
		dK = cg
		dL = a4
		goto G
	}
	c = m.Env.PySequence_List(m, T)
	a = m.M
	if c == 0 {
		ch = 0
		u = T
		v = ch
		w = ch
		x = 560
		goto b
	}
	ci = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ci {
		goto V
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cj
	if cj != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
V:
	ck = 0
	eQ = m.Env.PyList_Sort(m, c)
	a = m.M
	if !(ck <= eQ) {
		a5 = 0
		D = e
		E = a5
		F = a5
		G = a5
		H = 560
		I = c
		J = ck
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		cm = a6
		goto aV
	}
	cl = a6 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cl
	cm = cl
aV:
	eR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= eR {
		goto aW
	}
	cn = 0
	bc = cm
	bd = cn
	be = cn
aX:
	if 1073741823 < bc {
		goto W
	}
	cZ = bc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cZ
	if cZ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
W:
	c0 = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[140])))
	bf = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[148])))
	fd = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, fc, bf, fd)
	a = m.M
	if ar == 0 {
		goto aY
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < c1 {
		q = ar
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = c1 + 1
	q = ar
X:
	fh = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fi = m.G32
	if fh == fi {
		goto aZ
	}
	c8 = b + 116
	as = q
	U = 0
	c9 = -2147483647
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	da = Fn10303(m, as, c8, c9)
	a = m.M
	if U == 0 {
		goto u
	}
	db = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < db {
		goto u
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dc
	if dc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
u:
	dd = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dd {
		goto Y
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = de
	if de != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
Y:
	if da == 0 {
		goto s
	}
	ax = e
	ay = da
	az = be
	aA = bd
	aB = c
	goto C
aW:
	aL = 0
	i = aL
	a7 = aL
	co = aL
	j = aL
a1:
	eS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = *(*int32)(unsafe.Add(a, uint32(eS+a7)))
	cp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cp {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cp + 1
a2:
	cq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eT = m.G13
	if cq == eT {
		goto a3
	}
	eU = m.G11
	if cq != eU {
		goto a4
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cr != 2 {
		an = cr
		goto Z
	}
	cs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ct {
		cu = cs
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = ct + 1
	eV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cu = eV
a5:
	a8 = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(a8)))
	if cv <= 1073741823 {
		ba = a8
		cC = cv
		cD = aM
		goto aa
	}
	ao = a8
	ap = aM
ab:
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cE {
		f = ao
		t = ap
		goto h
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cF
	if cF == 0 {
		cK = d
		cL = ao
		cM = ap
		goto ac
	}
	f = ao
	t = ap
h:
	if j == 0 {
		goto v
	}
	cN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cN {
		goto v
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cO
	if cO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	if i == 0 {
		goto w
	}
	cP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cP {
		goto w
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cQ
	if cQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	cR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cR {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cR + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aH
	e6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	p = m.Env.PyObject_VectorcallMethod(m, e7, b+112, int32(-2147483646), int32(0))
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cS {
		goto ad
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cT
	if cT != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ad:
	if p != 0 {
		goto a7
	}
	D = e
	E = t
	F = f
	G = c
	H = 562
	I = c
	J = 0
	goto f
a8:
	fb = *(*int32)(unsafe.Add(a, uint32(c)))
	bc = fb
	bd = f
	be = t
	goto aX
ac:
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
	f = cL
	t = cM
	goto h
a4:
	g = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if g != 0 {
		goto a9
	}
	u = d
	v = j
	w = i
	x = 561
	goto b
aa:
	*(*int32)(unsafe.Add(a, uint32(ba))) = cC + 1
	ao = ba
	ap = cD
	goto ab
ba:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cA = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cA {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cA + 1
bb:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cB = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741824 <= cB {
		ao = a9
		ap = aN
		goto ab
	}
	ba = a9
	cC = cB
	cD = aN
	goto aa
Z:
	if an < 3 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	eW = m.G1
	eX = m.G34
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = m.Env.PyErr_Format(m, eY, eW+106600, b+32)
	a = m.M
	u = d
	v = j
	w = i
	x = 561
	goto b
a3:
	cw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cw == 2 {
		goto ba
	}
	an = cw
	goto Z
bc:
	cx = 561
	if an < 0 {
		u = d
		v = j
		w = i
		x = cx
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an
	cy = m.G1
	if an == 1 {
		goto bd
	}
	cz = 29060
be:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cy + cz
	e0 = m.G34
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_Format(m, e1, cy+55638, b+48)
	a = m.M
	u = d
	v = j
	w = i
	x = cx
	goto b
bd:
	cz = 107136
	goto be
a9:
	cG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cG {
		goto ae
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cH
	if cH != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ae:
	e3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(e3)+112))
	C = m.T0[bb].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if C == 0 {
		ds = 0
		goto H
	}
	aq = m.T0[bb].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if aq == 0 {
		ds = 1
		goto H
	}
	e4 = m.T0[bb].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	e5 = Fn10418(m, e4, 2)
	a = m.M
	if !(0 <= e5) {
		dg = aq
		dh = i
		di = 561
		dj = c
		dk = C
		aP = g
		dl = j
		dm = c
		dn = e
		goto R
	}
	cI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cI {
		f = aq
		t = C
		goto h
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cJ
	if cJ != 0 {
		f = aq
		t = C
		goto h
	}
	cK = g
	cL = aq
	cM = C
	goto ac
a7:
	cU = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cU <= aO {
		goto af
	}
	if aO <= cU>>1 {
		goto af
	}
	cV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cV {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cV + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aO + 1
	e8 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e8+aO<<2))) = p
bg:
	cW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cW {
		goto ag
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cX
	if cX != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ag:
	cY = co + 1
	fa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cY < fa {
		i = f
		a7 = a7 + 4
		co = cY
		j = t
		goto a1
	}
	goto a8
af:
	e9 = m.Env.PyList_Append(m, e, p)
	a = m.M
	if e9 != -1 {
		goto bg
	}
	u = p
	v = t
	w = f
	x = 562
	goto b
aY:
	c2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c2 == 0 {
		goto bh
	}
	fe = m.G20
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.Env.PyErr_GivenExceptionMatches(m, c2, ff)
	a = m.M
	if fg == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bh:
	c3 = Fn10304(m, bf)
	a = m.M
	if c3 == 0 {
		goto s
	}
	q = c3
	goto X
aZ:
	bg = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(q)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < c4 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = c4 + 1
bi:
	c5 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < c5 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = c5 + 1
bj:
	c6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c6 {
		goto ah
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c7
	if c7 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ah:
	c8 = b + 112
	as = bg
	U = bh
	c9 = 2
	goto a0
aG:
	dw = 107136
	goto aH
aE:
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dy
	dz = 0
	if dy != 0 {
		ad = e
		ae = v
		af = w
		ag = c
		ah = x
		ai = c
		aj = dz
		goto e
	}
	dA = e
	dB = u
	dC = v
	dD = w
	dE = c
	dF = x
	dG = c
	dH = dz
	goto at
}
func Fn12456(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eo = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[151])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 73381
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 29060
	dq = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ad
	}
	bd = E + 7696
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
	dt = m.Env.PyErr_Format(m, ds, E+106516, b)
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
	Fn12347(m, dk+73332, 353, dk+2383)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap + 73381
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ap + 29060
	el = m.G16
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_Format(m, em, ap+106516, b+80)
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
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dx
	j = Fn12359(m, y, ab, ac)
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
	Fn12347(m, c6+73332, 358, c6+2383)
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
	dn = Fn12425(m, l3, l1+l2<<2, b+128, b+112, l2, au, dm+73381)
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
	bd = E + 8377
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
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[153])))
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
	z = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[154])))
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
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[155])))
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
	l = Fn12359(m, N, b4, b5)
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
	Fn12347(m, cK+73332, p, cK+2383)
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
	eh = Fn12437(m)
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
	cY = 29060
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cX + cY
	ei = m.G34
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_Format(m, ej, cX+55638, b+64)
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
	Fn12347(m, cP+73332, aY, cP+2383)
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
	dJ = m.Env.PyErr_Format(m, dI, dG+106600, b+32)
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
	bK = 29060
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bJ + bK
	dK = m.G34
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_Format(m, dL, bJ+55638, b+48)
	a = m.M
aR:
	ai = 0
	T = e
	aj = bI
	aY = 358
	goto u
aS:
	bK = 107136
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
	dP = Fn12438(m, dO)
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
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[153])))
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
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[156])))
	u = Fn12351(m, eb)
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
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ef
	S = Fn12359(m, R, cE, cF)
	a = m.M
	Fn12334(m, aX)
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
	Fn12434(m, S, 0)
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
	d7 = Fn12439(m, d6)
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
	cY = 107136
	goto aL
}
