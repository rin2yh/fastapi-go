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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad + 41320
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad + 107829
	dz = m.G16
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, ad+107209, b+64)
	a = m.M
d:
	dp = m.G1
	Fn780(m, dp+41293, 2300, dp+2244)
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
	Fn780(m, dg+41293, B, dg+2244)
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
	Fn780(m, c6+41293, q, c6+2244)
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
	Fn780(m, c5+41293, 2307, c5+2244)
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
	dt = Fn927(m, l3, l1+l2<<2, b+128, az, b+124, l2, ax, ds+41320, az)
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ab + 41320
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ab + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab + 107829
	du = m.G16
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_Format(m, dv, ab+107209, b+96)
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
	cF = 29282
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cE + cF
	eB = m.G34
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, cE+56032, b+48)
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
	en = m.Env.PyErr_Format(m, em, ek+107293, b+16)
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
	cc = 29282
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cb + cc
	eo = m.G34
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_Format(m, ep, cb+56032, b+32)
	a = m.M
	v = f
	w = aK
	x = ca
	goto f
bh:
	cc = 107829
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
	cF = 107829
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
	eS = m.Env.PyErr_Format(m, eR, eP+72129, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aL + 60161
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aL + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aL + 107829
	er = m.G16
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = m.Env.PyErr_Format(m, es, aL+107209, b+48)
	a = m.M
c:
	ej = m.G1
	Fn2071(m, ej+60141, 398, ej+2406)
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
	Fn2071(m, dK+60141, dF, dK+2406)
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
	Fn2071(m, bF+60141, 401, bF+2406)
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
	en = Fn2161(m, l3, l1+l2<<2, b+104, b+100, l2, bf, em+60161)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aJ + 60161
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aJ + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aJ + 107829
	eo = m.G16
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_Format(m, ep, aJ+107209, b+80)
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
	Fn2071(m, d6+60141, ae, d6+2406)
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
	dV = 29282
au:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dU + dV
	fC = m.G34
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_Format(m, fD, dU+56032, b+32)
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
	fd = m.Env.PyErr_Format(m, fc, fa+107293, b)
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
	cP = 29282
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cO + cP
	fe = m.G34
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.Env.PyErr_Format(m, ff, cO+56032, b+16)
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
	cP = 107829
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
	dV = 107829
	goto au
}
func Fn2781(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, el, b, aS, aT, aU, bs, aV, bt, aW, bu, aX, bv, aY, bw, aZ int32
	var em, en, bx, eo, by, ep, bz, af, bA, eq, ag, bB, ah, bC, er, bD int32
	var es, bE, ai, et, a0, eu, a1, aj, bF, bG, ak, bH, bI, bJ, al, bK int32
	var a2, a3, a4, a5, bL, a6, bM, ev, bN, ew, bO, a7, ex, am, bP, a8 int32
	var ey, bQ, ez, bR, O, eA, bS, bT, eB, eC, eD, n, x, i, y, bU int32
	var r, bV, bW, bX, eE, eF, bY, j, bZ, b0, b1, eG, eH, b2, b3, b4 int32
	var b5, b6, an, a9, eI, b7, b8, eJ, ba, ao, ap, aq, b9, ar, c, P int32
	var ca, g, s, h, eK, eL, cb, eM, bb, cc, bc, cd, bd, ce, be, cf int32
	var cg, eN, eO, eP, bf, ch, ci, cj, d, ck, cl, eQ, eR, cm, cn, as int32
	var co, eS, cp, bg, cq, cr, Q, eT, eU, eV, eW, bh, cs, ct, cu, eX int32
	var eY, eZ, at, cv, bi, cw, cx, cy, bj, R, S, cz, cA, k, cB, cC int32
	var e0, bk, p, T, e1, e2, cD, cE, cF, cG, cH, e, f, cI, cJ, cK int32
	var cL, cM, cN, e3, e4, z, cO, cP, cQ, cR, e5, e6, A, cS, cT, cU int32
	var cV, cW, cX, cY, cZ, e7, e8, e9, fa, c0, c1, c2, c3, fb, bl, fc int32
	var U, c4, c5, fd, fe, ff, c6, o, fg, fh, bm, bn, c7, c8, c9, da int32
	var V, db, B, dc, au, dd, de, df, dg, dh, di, dj, dk, dl, dm, bo int32
	var dn, do, dp, dq, dr, ds, dt, du, dv, fi, dw, dx, fj, fk, fl, q int32
	var C, D, E, F, G, dy, dz, dA, dB, dC, dD, dE, dF, W, X, Y int32
	var Z, aa, ab, ac, av, aw, ax, ay, az, aA, aB, dG, dH, t, u, v int32
	var aC, aD, aE, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, bp int32
	var bq, br, H, I, J, K, dU, dV, aF, w, aG, dW, dX, l, L, aH int32
	var dY, dZ, aI, d0, d1, aJ, d2, d3, aK, d4, d5, aL, d6, d7, d8, aM int32
	var fm, fn, fo, aN, d9, ea, aO, eb, ec, aP, ed, ee, aQ, ef, eg, aR int32
	var eh, ei, ej, ad, ae int32
	var ek, fp, fq, fr int64
	_, _, _, _, _, _ = eA, eD, eW, eZ, fl, fo
	N = 0
	el = m.G0
	b = el - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = N
	ek = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ek
	aS = m.G1
	fp = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fr
	if l3 == N {
		goto C
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aT < 0 {
		goto g
	}
	if aT == 0 {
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
		goto G
	case 4:
		goto H
	case 5:
		goto al
	default:
	}
am:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 52283
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 29282
	eA = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto an
	}
	bS = O + 7868
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bS
	if l2 < 2 {
		goto ap
	}
	bT = 5
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bT
	eB = m.G16
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, O+107209, b)
	a = m.M
c:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aO == 0 {
		goto h
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eb {
		goto h
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ec
	if ec != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
h:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aP == 0 {
		goto i
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ed {
		goto i
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ee
	if ee != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
i:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aQ == 0 {
		goto j
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ef {
		goto j
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eg
	if eg != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
j:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aR == 0 {
		goto k
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eh {
		goto k
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ei
	if ei != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
k:
	ej = m.G1
	Fn2591(m, ej+52261, 711, ej+2886)
	a = m.M
	ad = b
	ae = 0
d:
	m.G0 = ad + 176
	return ae
g:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aN == 0 {
		goto c
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d9 {
		goto c
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ea
	if ea != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	goto c
I:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	aM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aM + 52283
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aM + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aM + 29282
	fm = m.G16
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = m.Env.PyErr_Format(m, fn, aM+107209, b+80)
	a = m.M
	goto g
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+148))
	bU = 0
	r = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bV = m.Env.PySequence_Contains(m, r, x)
	a = m.M
	if bU <= bV {
		goto ar
	}
	dO = 0
	dP = 735
as:
	dQ = dO
	dR = 0
	dS = dP
at:
	dT = m.G1
	Fn2591(m, dT+52261, dS, dT+2886)
	a = m.M
	bp = dQ
	bq = dR
	br = bU
au:
	if bp == 0 {
		aF = b
		w = bq
		aG = br
		goto l
	}
	H = bp
	I = b
	J = bq
	K = br
m:
	dU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dU {
		aF = I
		w = J
		aG = K
		goto l
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dV
	if dV != 0 {
		aF = I
		w = J
		aG = K
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	aF = I
	w = J
	aG = K
l:
	if w == 0 {
		goto n
	}
	dW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dW {
		goto n
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dX
	if dX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	l = aF
	L = aG
J:
	aH = *(*int32)(unsafe.Add(a, uint32(l)+144))
	if aH == 0 {
		goto o
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dY {
		goto o
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dZ
	if dZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
o:
	aI = *(*int32)(unsafe.Add(a, uint32(l)+148))
	if aI == 0 {
		goto p
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d0 {
		goto p
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = d1
	if d1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
p:
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+152))
	if aJ == 0 {
		goto q
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < d2 {
		goto q
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d3
	if d3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
q:
	aK = *(*int32)(unsafe.Add(a, uint32(l)+156))
	if aK == 0 {
		goto r
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < d4 {
		goto r
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = d5
	if d5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
r:
	aL = *(*int32)(unsafe.Add(a, uint32(l)+160))
	if aL == 0 {
		ad = l
		ae = L
		goto d
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < d6 {
		ad = l
		ae = L
		goto d
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = d7
	if d7 != 0 {
		ad = l
		ae = L
		goto d
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	ad = l
	ae = L
	goto d
C:
	a1 = 0
	switch l2 + -2 {
	case 0:
		a2 = N
		a3 = a1
		a4 = a1
		goto K
	case 1:
		bI = a1
		bJ = N
		goto L
	case 2:
		bG = N
		goto M
	case 3:
		goto av
	default:
		goto am
	}
D:
	aZ = 0
	em = m.G1
	en = Fn2694(m, l3, l1+l2<<2, b+112, aZ, b+144, l2, aT, em+52283, aZ)
	a = m.M
	if en < aZ {
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bx != 0 {
		af = bx
		goto aw
	}
	eo = m.G5
	by = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < by {
		goto ax
	}
	ep = m.G5
	*(*int32)(unsafe.Add(a, uint32(ep))) = by + 1
ax:
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bz
	af = bz
aw:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bA != 0 {
		ah = bA
		goto ay
	}
	eq = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[18])))
	bB = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bB {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bB + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ag
	ah = ag
ay:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bC != 0 {
		ai = bC
		goto aA
	}
	er = m.G26
	bD = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < bD {
		goto aB
	}
	es = m.G26
	*(*int32)(unsafe.Add(a, uint32(es))) = bD + 1
aB:
	bE = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bE
	ai = bE
aA:
	if 1 < uint32(l2) {
		n = ai
		x = ah
		i = af
		goto b
	}
	et = *(*int32)(unsafe.Add(a, uint32(b+144+l2<<2)))
	if et == 0 {
		d8 = l2
		goto I
	}
	a0 = l2 + 1
	if a0 == 2 {
		n = ai
		x = ah
		i = af
		goto b
	}
	eu = *(*int32)(unsafe.Add(a, uint32(b+144+a0<<2)))
	if eu == 0 {
		d8 = a0
		goto I
	}
	n = ai
	x = ah
	i = af
	goto b
E:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	bw = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bw {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bw + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aY
	goto D
F:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bv {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bv + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aX
	goto E
G:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bu {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bu + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aW
	goto F
H:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bt {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bt + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aV
	goto G
al:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bs {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bs + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aU
	goto H
K:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bL {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bL + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bM = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bM {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bM + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a6
	if a4 != 0 {
		a7 = a4
		goto aJ
	}
	ev = m.G5
	bN = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < bN {
		goto aK
	}
	ew = m.G5
	*(*int32)(unsafe.Add(a, uint32(ew))) = bN + 1
aK:
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bO
	a7 = bO
aJ:
	if a3 != 0 {
		a8 = a3
		goto aL
	}
	ex = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[18])))
	bP = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bP {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bP + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = am
	a8 = am
aL:
	if a2 != 0 {
		n = a2
		x = a8
		i = a7
		goto b
	}
	ey = m.G26
	bQ = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < bQ {
		goto aN
	}
	ez = m.G26
	*(*int32)(unsafe.Add(a, uint32(ez))) = bQ + 1
aN:
	bR = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bR
	n = bR
	x = a8
	i = a7
	goto b
L:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bK {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bK + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = al
	a2 = bJ
	a3 = bI
	a4 = al
	goto K
M:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bH {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bH + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ak
	bI = ak
	bJ = bG
	goto L
av:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bF {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bF + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aj
	bG = aj
	goto M
an:
	bS = O + 8549
	goto ao
ap:
	bT = 2
	goto aq
ar:
	if bV != 0 {
		goto aR
	}
	bW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bW {
		l = b
		L = i
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bW + 1
	l = b
	L = i
	goto J
aR:
	bX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bX {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bX + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	eE = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	bY = 0
	j = m.Env.PyObject_VectorcallMethod(m, eF, b+112, int32(-2147483645), bY)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bZ {
		goto N
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b0
	if b0 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
N:
	if j == 0 {
		dO = bY
		dP = 737
		goto as
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eG = m.G11
	if b1 == eG {
		goto aT
	}
	eH = m.G13
	if b1 != eH {
		goto aU
	}
aT:
	b2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if b2 <= 1073741823 {
		goto aV
	}
	ar = 0
	c = j
	P = 0
s:
	ca = 0
	g = ca
	s = ar
	h = ca
aW:
	if P != 0 {
		goto aX
	}
	eK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eL = m.G11
	cb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eK != eL {
		goto aY
	}
	if cb <= s {
		goto e
	}
	eM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(eM+s<<2)))
	cc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if cc < 1073741824 {
		bd = bb
		ce = cc
		goto O
	}
	be = bb
P:
	d = be
	ck = s + 1
aZ:
	cl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eQ = m.G13
	if cl == eQ {
		goto a0
	}
	eR = m.G11
	if cl != eR {
		goto a1
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cm != 2 {
		Q = cm
		goto Q
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	as = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < co {
		cp = cn
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = co + 1
	eS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cp = eS
a2:
	bg = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(bg)))
	if cq <= 1073741823 {
		cx = as
		cy = cq
		bj = bg
		goto R
	}
	R = as
	S = bg
S:
	cz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cz {
		e = R
		f = S
		goto f
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cA
	if cA == 0 {
		cF = d
		cG = R
		cH = S
		goto T
	}
	e = R
	f = S
f:
	if g == 0 {
		goto t
	}
	cI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cI {
		goto t
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cJ
	if cJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	if h == 0 {
		goto u
	}
	cK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cK {
		goto u
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cL
	if cL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	cM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cM {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cM + 1
a3:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cN
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	z = m.Env.PyObject_VectorcallMethod(m, e4, b+112, int32(-2147483647), cN)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cO {
		goto U
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cP
	if cP != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
U:
	if z != 0 {
		goto a4
	}
	dn = 738
a5:
	do = 0
	dp = dn
a6:
	dq = 0
	W = dq
	X = do
	Y = dq
	Z = dp
	aa = c
	ab = e
	ac = f
v:
	if aa == 0 {
		t = W
		u = X
		v = Y
		aC = Z
		aD = ab
		aE = ac
		goto w
	}
	av = W
	aw = X
	ax = Y
	ay = Z
	az = aa
	aA = ab
	aB = ac
a7:
	dG = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dG {
		t = av
		u = aw
		v = ax
		aC = ay
		aD = aA
		aE = aB
		goto w
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dH
	if dH != 0 {
		t = av
		u = aw
		v = ax
		aC = ay
		aD = aA
		aE = aB
		goto w
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	t = av
	u = aw
	v = ax
	aC = ay
	aD = aA
	aE = aB
w:
	if t == 0 {
		goto x
	}
	dI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dI {
		goto x
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dJ
	if dJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	if v == 0 {
		goto y
	}
	dK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dK {
		goto y
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dL
	if dL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	if u == 0 {
		goto z
	}
	dM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dM {
		goto z
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dN
	if dN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
z:
	dQ = aD
	dR = aE
	dS = aC
	goto at
V:
	W = dA
	X = 0
	Y = dB
	Z = dC
	aa = dD
	ab = dE
	ac = dF
	goto v
a:
	dy = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dy {
		goto W
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dz
	if dz != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
W:
	dA = 0
	dB = C
	dC = D
	dD = E
	dE = F
	dF = G
	goto V
X:
	if 1073741823 < ba {
		ar = ao
		c = ap
		P = aq
		goto s
	}
	b9 = ba + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b9
	if b9 != 0 {
		ar = ao
		c = ap
		P = aq
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	ar = ao
	c = ap
	P = aq
	goto s
aU:
	b5 = 737
	b6 = 0
	an = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if an != 0 {
		goto a8
	}
	a9 = 0
	q = j
	C = a9
	D = b5
	E = a9
	F = b6
	G = a9
	goto a
aV:
	b3 = b2 + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = b3
	b4 = 0
	ba = b3
	ao = b4
	ap = j
	aq = b4
	goto X
a8:
	eI = *(*int32)(unsafe.Add(a, uint32(an)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(eI)+112))
	if b7 == 0 {
		b8 = 0
		q = j
		C = b8
		D = b5
		E = an
		F = b6
		G = b8
		goto a
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(j)))
	ba = eJ
	ao = -1
	ap = an
	aq = b7
	goto X
Y:
	ds = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ds {
		goto Z
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dt
	if dt != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Z:
	du = 737
	dv = 0
	fi = Fn2729(m)
	a = m.M
	if fi != 0 {
		dA = p
		dB = dv
		dC = du
		dD = c
		dE = g
		dF = h
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dr
	dw = m.G1
	if p != 0 {
		goto a9
	}
	dx = 29282
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dw + dx
	fj = m.G34
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = m.Env.PyErr_Format(m, fk, dw+56032, b+64)
	a = m.M
	W = p
	X = 0
	Y = dv
	Z = du
	aa = c
	ab = g
	ac = h
	goto v
bb:
	e7 = m.G26
	if n == e7 {
		goto aa
	}
	e8 = m.G14
	if n == e8 {
		goto aa
	}
	e9 = m.G5
	if n != e9 {
		goto bc
	}
aa:
	fa = m.G26
	c2 = base.B2i32(n == fa)
bd:
	if c2 == 0 {
		goto be
	}
	c3 = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[21])))
	bl = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[22])))
	fc = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, fb, bl, fc)
	a = m.M
	if U == 0 {
		goto bf
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c4 {
		o = U
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = c4 + 1
	o = U
ab:
	fg = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fh = m.G32
	if fg == fh {
		goto bg
	}
	V = o
	db = -2147483647
	B = 0
	dc = b + 116
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = B
	au = Fn2583(m, V, dc, db)
	a = m.M
	if B == 0 {
		goto A
	}
	dd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dd {
		goto A
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = de
	if de != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	df = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < df {
		goto ac
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dg
	if dg != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ac:
	if au == 0 {
		goto B
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dh {
		bo = au
		goto ad
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = di
	if di != 0 {
		bo = au
		goto ad
	}
	dm = au
bi:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bo = dm
ad:
	H = e
	I = b
	J = f
	K = bo
	goto m
e:
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ch {
		goto ae
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ci
	if ci != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ae:
	cj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cj {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cj + 1
bj:
	bp = g
	bq = h
	br = i
	goto au
aX:
	cf = m.T0[P].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if cf != 0 {
		d = cf
		ck = s
		goto aZ
	}
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto e
	}
	eN = m.G15
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = Fn2615(m, cg, eO)
	a = m.M
	if eP != 0 {
		goto bk
	}
	bf = 0
	av = bf
	aw = bf
	ax = bf
	ay = 737
	az = c
	aA = g
	aB = h
	goto a7
O:
	*(*int32)(unsafe.Add(a, uint32(bd))) = ce + 1
	be = bd
	goto P
aY:
	if cb <= s {
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c+16+s<<2)))
	cd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cd {
		be = bc
		goto P
	}
	bd = bc
	ce = cd
	goto O
bk:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
T:
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
	e = cG
	f = cH
	goto f
bl:
	cB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cB {
		goto af
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cC
	if cC != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
af:
	e0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(e0)+112))
	p = m.T0[bk].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if p != 0 {
		goto bm
	}
	dr = 0
	goto Y
ag:
	q = d
	C = 0
	D = 737
	E = c
	F = g
	G = h
	goto a
a1:
	k = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if k != 0 {
		goto bl
	}
	goto ag
R:
	*(*int32)(unsafe.Add(a, uint32(bj))) = cy + 1
	R = cx
	S = bj
	goto S
bn:
	at = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cv = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cv {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cv + 1
bo:
	bi = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cw = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741824 <= cw {
		R = at
		S = bi
		goto S
	}
	cx = at
	cy = cw
	bj = bi
	goto R
Q:
	if Q < 3 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	eT = m.G1
	eU = m.G34
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_Format(m, eV, eT+107293, b+32)
	a = m.M
	goto ag
a0:
	cr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cr == 2 {
		goto bn
	}
	Q = cr
	goto Q
bp:
	bh = 0
	cs = 737
	if Q < bh {
		q = d
		C = bh
		D = cs
		E = c
		F = g
		G = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q
	ct = m.G1
	if Q == 1 {
		goto bq
	}
	cu = 29282
br:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ct + cu
	eX = m.G34
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = m.Env.PyErr_Format(m, eY, ct+56032, b+48)
	a = m.M
	q = d
	C = bh
	D = cs
	E = c
	F = g
	G = h
	goto a
bq:
	cu = 107829
	goto br
bm:
	T = m.T0[bk].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if T == 0 {
		dr = 1
		goto Y
	}
	e1 = m.T0[bk].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	e2 = Fn2728(m, e1, 2)
	a = m.M
	if !(0 <= e2) {
		W = p
		X = k
		Y = T
		Z = 737
		aa = c
		ab = g
		ac = h
		goto v
	}
	cD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cD {
		e = p
		f = T
		goto f
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cE
	if cE != 0 {
		e = p
		f = T
		goto f
	}
	cF = k
	cG = p
	cH = T
	goto T
a4:
	cQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cQ {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = cQ + 1
bs:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cR
	e5 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	A = m.Env.PyObject_VectorcallMethod(m, e6, b+112, int32(-2147483647), cR)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cS {
		goto ah
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cT
	if cT != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ah:
	if A != 0 {
		goto bt
	}
	cV = 0
bu:
	q = z
	C = cV
	D = 738
	E = c
	F = e
	G = f
	goto a
bv:
	cW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cW {
		goto ai
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cX
	if cX != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ai:
	cY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cY {
		goto aj
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cZ
	if cZ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aj:
	if cU == 0 {
		g = e
		s = ck
		h = f
		goto aW
	}
	goto bb
bt:
	cU = Fn2716(m, z, A)
	a = m.M
	if 0 <= cU {
		goto bv
	}
	cV = A
	goto bu
bc:
	c0 = 0
	c1 = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if c0 <= c1 {
		c2 = c1
		goto bd
	}
	do = c0
	dp = 739
	goto a6
B:
	dn = 740
	goto a5
be:
	dj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dj {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dj + 1
bw:
	dk = *(*int32)(unsafe.Add(a, uint32(c)))
	if dk <= 1073741823 {
		goto bx
	}
	H = e
	I = b
	J = f
	K = f
	goto m
bf:
	c5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c5 == 0 {
		goto by
	}
	fd = m.G20
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = m.Env.PyErr_GivenExceptionMatches(m, c5, fe)
	a = m.M
	if ff == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
by:
	c6 = Fn2594(m, bl)
	a = m.M
	if c6 == 0 {
		goto B
	}
	o = c6
	goto ab
bg:
	bm = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(o)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < c7 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = c7 + 1
bz:
	c8 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < c8 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = c8 + 1
bA:
	c9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c9 {
		goto ak
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = da
	if da != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ak:
	V = bm
	db = 2
	B = bn
	dc = b + 112
	goto bh
bx:
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dl
	if dl == 0 {
		dm = f
		goto bi
	}
	H = e
	I = b
	J = f
	K = f
	goto m
a9:
	dx = 107829
	goto ba
}
func Fn3704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c4, b, aJ, c5, S, aK, ah, aL, ai, aM, c6, c7, aj, aN, ak, aO int32
	var T, c8, c9, da, db, dc, aP, al, am, aQ, dd, aR, aS, an, t, u int32
	var de, df, dg, dh, aT, di, aU, c, ao, dj, aV, dk, dl, k, aW, dm int32
	var aX, dn, aY, do, dp, d, aZ, a0, a1, dq, ap, dr, A, a2, a3, ds int32
	var dt, du, a4, f, a5, dv, aq, dw, B, a6, a7, dx, dy, dz, a8, v int32
	var dA, dB, ar, as, a9, ba, bb, bc, C, bd, w, be, bf, g, bg, bh int32
	var bi, bj, bk, bl, dC, dD, dE, dF, bm, bn, bo, bp, bq, U, dG, dH int32
	var V, br, bs, bt, bu, bv, dI, at, dJ, D, bw, bx, dK, dL, dM, by int32
	var bz, dN, au, dO, E, bA, bB, dP, dQ, dR, bC, h, bD, dS, av, dT int32
	var F, bE, bF, dU, dV, dW, bG, x, dX, dY, aw, ax, bH, bI, bJ, bK int32
	var G, bL, y, bM, bN, i, bO, bP, bQ, bR, bS, bT, dZ, d0, d1, d2 int32
	var bU, bV, bW, bX, bY, d3, d4, W, bZ, b0, b1, b2, b3, d5, ay, d6 int32
	var H, b4, b5, d7, d8, d9, b6, j, ea, eb, X, I, b7, b8, b9, ca int32
	var ec, cb, az, ed, cc, J, cd, p, K, ce, cf, Y, cg, ch, ci, cj int32
	var ck, cl, cm, cn, L, aA, aB, co, cp, l, ee, ef, aC, aD, cq, cr int32
	var cs, ct, q, cu, cv, z, eg, r, cw, Z, cx, cy, cz, cA, cB, cC int32
	var cD, cE, cF, cG, cH, aE, cI, aF, aG, aH, cJ, aa, cK, cL, cM, N int32
	var O, P, cN, cO, ab, s, cP, cQ, cR, aI, e, cS, n, cT, cU, o int32
	var ac, cV, cW, ad, cX, cY, Q, ae, eh, ei, ej, af, cZ, c0, ag, c1 int32
	var c2, c3, R int32
	var ek int64
	_, _ = da, ej
	c4 = m.G0
	b = c4 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aJ = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c5
	ek = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ek
	if l3 == 0 {
		goto u
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto e
	}
	if S == 0 {
		goto u
	}
	aK = l1 + l2<<2
	switch l2 {
	case 0:
		goto ag
	case 1:
		goto v
	case 2:
		goto ah
	default:
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 76721
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 29282
	c8 = m.G16
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, T+107209, b)
	a = m.M
f:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ag == 0 {
		goto j
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c1 {
		goto j
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c2
	if c2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
j:
	c3 = m.G1
	Fn3552(m, c3+76702, 525, c3+3459)
	a = m.M
	R = 0
g:
	m.G0 = b + 80
	return R
e:
	af = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if af == 0 {
		goto f
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cZ {
		goto f
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = c0
	if c0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae + 76721
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ae + 29282
	eh = m.G16
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_Format(m, ei, ae+107209, b+32)
	a = m.M
	goto e
aj:
	Q = t + 2
	goto d
ak:
	Q = t + 3
	goto d
h:
	di = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[25])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dj = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(dj)+72))
	if aV == 0 {
		goto al
	}
	dk = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, ao, aU)
	a = m.M
	k = dk
am:
	if k != 0 {
		goto an
	}
	aW = m.G1
	Fn3552(m, aW+76702, 528, aW+3459)
	a = m.M
	o = 0
i:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ac == 0 {
		goto k
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cV {
		goto k
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cW
	if cW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
k:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ad == 0 {
		R = o
		goto g
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cX {
		R = o
		goto g
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cY
	if cY != 0 {
		R = o
		goto g
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	R = o
	goto g
w:
	aP = (2 - l2) & 3
	if aP == 0 {
		an = l2
		goto ao
	}
	al = l2
	am = b + 56 + l2<<2
	aQ = aP
ap:
	dd = *(*int32)(unsafe.Add(a, uint32(am)))
	if dd == 0 {
		Q = al
		goto d
	}
	aR = al + 1
	aS = aQ + -1
	if aS != 0 {
		al = aR
		am = am + 4
		aQ = aS
		goto ap
	}
	an = aR
ao:
	if uint32(l2+1) < 3 {
		goto h
	}
	t = an
	u = b + 56 + an<<2
aq:
	de = *(*int32)(unsafe.Add(a, uint32(u)))
	if de == 0 {
		Q = t
		goto d
	}
	df = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if df != 0 {
		goto ar
	}
	Q = t + 1
	goto d
ag:
	db = m.G1
	dc = Fn3650(m, l3, aK, b+64, b+56, l2, S, db+76721)
	a = m.M
	if dc < 0 {
		goto e
	}
	goto w
u:
	if l2 != 2 {
		goto ai
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aN {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aN + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aO {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aO + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	goto h
v:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aM {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aM + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai
	c6 = m.G1
	c7 = Fn3650(m, l3, aK, b+64, b+56, l2, S, c6+76721)
	a = m.M
	if c7 < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto w
ah:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aL {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aL + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	goto v
ar:
	dg = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if dg == 0 {
		goto aj
	}
	dh = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if dh == 0 {
		goto ak
	}
	aT = t + 4
	if aT != 2 {
		t = aT
		u = u + 16
		goto aq
	}
	goto h
al:
	dl = m.Env.PyObject_GetAttr(m, ao, aU)
	a = m.M
	k = dl
	goto am
an:
	dm = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[26])))
	dn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(dn)+72))
	if aY == 0 {
		goto aw
	}
	do = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, k, aX)
	a = m.M
	d = do
ax:
	if d != 0 {
		goto ay
	}
	L = k
	aA = 528
	aB = 0
x:
	co = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < co {
		goto y
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cp
	if cp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
y:
	aF = aB
	aG = aA
	aH = 0
az:
	if aF == 0 {
		ab = aG
		s = aH
		goto l
	}
	N = aF
	O = aG
	P = aH
z:
	cN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cN {
		ab = O
		s = P
		goto l
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cO
	if cO != 0 {
		ab = O
		s = P
		goto l
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	ab = O
	s = P
l:
	if s == 0 {
		goto m
	}
	cP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cP {
		goto m
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cQ
	if cQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	cR = m.G1
	Fn3552(m, cR+76702, ab, cR+3459)
	a = m.M
	aI = 0
	if d == aI {
		o = aI
		goto i
	}
	n = aI
c:
	cT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cT {
		o = n
		goto i
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cU
	if cU != 0 {
		o = n
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = n
	goto i
aw:
	dp = m.Env.PyObject_GetAttr(m, k, aX)
	a = m.M
	d = dp
	goto ax
a:
	cS = m.G1
	Fn3552(m, cS+76702, e, cS+3459)
	a = m.M
	n = 0
	goto c
n:
	e = 529
	goto a
A:
	N = f
	O = 529
	P = 0
	goto z
B:
	cK = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cK {
		goto C
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cL
	if cL != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
C:
	cM = m.G1
	Fn3552(m, cM+76702, cJ, cM+3459)
	a = m.M
	n = 0
	goto c
b:
	cI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cI {
		n = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cI + 1
	n = c
	goto c
o:
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	goto b
p:
	ee = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ef = m.G32
	if ee == ef {
		goto aA
	}
	q = 0
	cu = b + 68
	cv = -2147483647
	z = l
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	eg = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[27])))
	if r == 0 {
		cE = q
		cF = z
		goto aC
	}
	cw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cw {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = cw + 1
aD:
	Z = m.Env.PyObject_Vectorcall(m, z, cu, cv, r)
	a = m.M
	if q == 0 {
		goto q
	}
	cx = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cx {
		goto q
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cy
	if cy != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	cz = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cz {
		goto D
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cA
	if cA != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
D:
	cB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cB {
		goto E
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cC
	if cC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
E:
	if Z != 0 {
		goto aE
	}
	cD = 0
	cE = cD
	cF = cD
aC:
	aF = cE
	aG = 533
	aH = cF
	goto az
ay:
	aZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aZ {
		goto F
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a0
	if a0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
F:
	a1 = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[28])))
	ap = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[29])))
	dr = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, dq, ap, dr)
	a = m.M
	if A == 0 {
		goto aF
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a2 {
		f = A
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a2 + 1
	f = A
G:
	a5 = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[28])))
	aq = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[30])))
	dw = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, dv, aq, dw)
	a = m.M
	if B == 0 {
		goto aG
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a6 {
		v = B
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a6 + 1
	v = B
H:
	dA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dB = m.G32
	if dA == dB {
		goto aH
	}
	C = f
	bd = b + 68
	w = 0
	be = -2147483646
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	bf = 0
	g = Fn3548(m, C, bd, be, bf)
	a = m.M
	if w == bf {
		goto r
	}
	bg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bg {
		goto r
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bh
	if bh != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	bi = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bi {
		goto I
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bj
	if bj != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
I:
	bk = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bk {
		goto J
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bl
	if bl != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
J:
	if g == 0 {
		goto n
	}
	dC = m.G26
	if g == dC {
		goto K
	}
	dD = m.G14
	if g == dD {
		goto K
	}
	dE = m.G5
	if g != dE {
		goto aJ
	}
K:
	dF = m.G26
	bn = base.B2i32(g == dF)
aK:
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bo {
		goto L
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bp
	if bp != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	if bn == 0 {
		goto aL
	}
	bq = m.Env.PySequence_Contains(m, c, d)
	a = m.M
	if 0 <= bq {
		goto aM
	}
	e = 530
	goto a
aF:
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 == 0 {
		goto aN
	}
	ds = m.G20
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_GivenExceptionMatches(m, a3, dt)
	a = m.M
	if du == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	a4 = Fn3555(m, ap)
	a = m.M
	if a4 == 0 {
		goto n
	}
	f = a4
	goto G
aG:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto aO
	}
	dx = m.G20
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_GivenExceptionMatches(m, a7, dy)
	a = m.M
	if dz == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aO:
	a8 = Fn3555(m, aq)
	a = m.M
	if a8 == 0 {
		goto A
	}
	v = a8
	goto H
aH:
	ar = *(*int32)(unsafe.Add(a, uint32(f)+8))
	as = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a9 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a9 + 1
aP:
	ba = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ba {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = ba + 1
aQ:
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bb {
		goto M
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bc
	if bc != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
M:
	C = ar
	bd = b + 64
	w = as
	be = 3
	goto aI
aJ:
	bm = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= bm {
		bn = bm
		goto aK
	}
	cJ = 529
	aa = g
	goto B
aL:
	bz = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[28])))
	au = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[29])))
	dO = *(*int32)(unsafe.Add(a, uint32(au)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, dN, au, dO)
	a = m.M
	if E == 0 {
		goto aR
	}
	bA = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bA {
		h = E
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bA + 1
	h = E
N:
	bD = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[28])))
	av = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[31])))
	dT = *(*int32)(unsafe.Add(a, uint32(av)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, dS, av, dT)
	a = m.M
	if F == 0 {
		goto aS
	}
	bE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bE {
		x = F
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bE + 1
	x = F
O:
	dX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dY = m.G32
	if dX == dY {
		goto aT
	}
	G = h
	bL = b + 68
	y = 0
	bM = -2147483646
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	bN = 0
	i = Fn3548(m, G, bL, bM, bN)
	a = m.M
	if y == bN {
		goto s
	}
	bO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bO {
		goto s
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bP
	if bP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	bQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bQ {
		goto P
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bR
	if bR != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
P:
	bS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bS {
		goto Q
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bT
	if bT != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
Q:
	if i != 0 {
		goto aV
	}
	e = 534
	goto a
aM:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if bq != 1 {
		goto aW
	}
	if 1073741823 < U {
		n = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 1
	n = c
	goto c
aW:
	if 1073741823 < U {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	dG = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	V = m.Env.PyObject_VectorcallMethod(m, dH, b+64, int32(-2147483646), int32(0))
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		goto R
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bs
	if bs != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	if V == 0 {
		e = 532
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bt {
		goto S
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bu
	if bu != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
S:
	bv = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[28])))
	at = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[33])))
	dJ = *(*int32)(unsafe.Add(a, uint32(at)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, dI, at, dJ)
	a = m.M
	if D == 0 {
		goto aY
	}
	bw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bw {
		l = D
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bw + 1
	l = D
	goto p
aY:
	bx = m.Env.PyErr_Occurred(m)
	a = m.M
	if bx == 0 {
		goto T
	}
	dK = m.G20
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_GivenExceptionMatches(m, bx, dL)
	a = m.M
	if dM != 0 {
		goto aZ
	}
	e = 533
	goto a
T:
	by = Fn3555(m, at)
	a = m.M
	if by != 0 {
		l = by
		goto p
	}
	e = 533
	goto a
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
aR:
	bB = m.Env.PyErr_Occurred(m)
	a = m.M
	if bB == 0 {
		goto U
	}
	dP = m.G20
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_GivenExceptionMatches(m, bB, dQ)
	a = m.M
	if dR != 0 {
		goto a0
	}
	e = 534
	goto a
U:
	bC = Fn3555(m, au)
	a = m.M
	if bC != 0 {
		h = bC
		goto N
	}
	e = 534
	goto a
a0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
V:
	L = h
	aA = 534
	aB = 0
	goto x
aS:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto a1
	}
	dU = m.G20
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_GivenExceptionMatches(m, bF, dV)
	a = m.M
	if dW == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a1:
	bG = Fn3555(m, av)
	a = m.M
	if bG == 0 {
		goto V
	}
	x = bG
	goto O
aT:
	aw = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bH {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bH + 1
a2:
	bI = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bI {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bI + 1
a3:
	bJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bJ {
		goto W
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bK
	if bK != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
W:
	G = aw
	bL = b + 64
	y = ax
	bM = 3
	goto aU
aV:
	dZ = m.G26
	if i == dZ {
		goto X
	}
	d0 = m.G14
	if i == d0 {
		goto X
	}
	d1 = m.G5
	if i != d1 {
		goto a4
	}
X:
	d2 = m.G26
	bV = base.B2i32(i == d2)
a5:
	bW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bW {
		goto Y
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bX
	if bX != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Y:
	if bV == 0 {
		goto a6
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bY {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bY + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	W = m.Env.PyObject_VectorcallMethod(m, d4, b+64, int32(-2147483646), int32(0))
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		goto Z
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b0
	if b0 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	if W != 0 {
		goto a8
	}
	e = 535
	goto a
a4:
	bU = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= bU {
		bV = bU
		goto a5
	}
	cJ = 534
	aa = i
	goto B
a6:
	b3 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[28])))
	ay = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[34])))
	d6 = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, d5, ay, d6)
	a = m.M
	if H == 0 {
		goto a9
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b4 {
		j = H
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = b4 + 1
	j = H
aa:
	ea = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eb = m.G32
	if ea != eb {
		goto ba
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)+8))
	I = *(*int32)(unsafe.Add(a, uint32(j)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b7 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = b7 + 1
bb:
	b8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b8 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = b8 + 1
bc:
	b9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b9 {
		goto ab
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ca
	if ca != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	ec = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[27])))
	if cb == 0 {
		goto bd
	}
	J = I
	cd = b + 64
	p = cb
	K = X
	ce = 2
be:
	cf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cf {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cf + 1
bf:
	Y = m.Env.PyObject_Vectorcall(m, K, cd, ce, p)
	a = m.M
	if J == 0 {
		goto t
	}
	cg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cg {
		goto t
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ch
	if ch != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
t:
	ci = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ci {
		goto ac
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cj
	if cj != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ac:
	ck = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ck {
		goto ad
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cl
	if cl != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ad:
	if Y != 0 {
		goto bg
	}
	e = 537
	goto a
a8:
	b1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b1 {
		goto b
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b2
	if b2 == 0 {
		aE = W
		goto o
	}
	goto b
a9:
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto ae
	}
	d7 = m.G20
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_GivenExceptionMatches(m, b5, d8)
	a = m.M
	if d9 != 0 {
		goto bh
	}
	e = 537
	goto a
ae:
	b6 = Fn3555(m, ay)
	a = m.M
	if b6 != 0 {
		j = b6
		goto aa
	}
	e = 537
	goto a
bh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ae
bi:
	N = j
	O = 537
	P = 0
	goto z
bd:
	L = I
	aA = 537
	aB = X
	goto x
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	ed = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[27])))
	if cc == az {
		goto bi
	}
	J = az
	cd = b + 68
	p = cc
	K = j
	ce = -2147483647
	goto be
bg:
	cm = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cm {
		goto b
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cn
	if cn != 0 {
		goto b
	}
	aE = Y
	goto o
aA:
	aC = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cq {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cq + 1
bj:
	cr = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cr {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cr + 1
bk:
	cs = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cs {
		goto af
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ct
	if ct != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
af:
	q = aD
	cu = b + 64
	cv = 2
	z = aC
	goto aB
aE:
	cG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cG {
		goto b
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cH
	if cH != 0 {
		goto b
	}
	aE = Z
	goto o
}
func Fn5046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, F, b, p, j, q, G, H, c, d, e, k, r, I, J, K int32
	var L, N, s, t, l, O, P, Q, R, n, u, v, w, x, y, z int32
	var f, S, T, U, g, A, B, h, C, D, E, i int32
	var V, W int64
	_, _, _ = N, R, U
	o = 0
	F = m.G0
	b = F - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	p = m.G1
	V = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	W = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	if l3 == o {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto e
	}
	if l2 != 0 {
		goto f
	}
	q = 0
	G = m.G1
	H = Fn4926(m, l3, l1+l2<<2, b+64, b+80, q, j, G+76597)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if H < q {
		goto j
	}
	if c != 0 {
		goto k
	}
	k = b + 64
g:
	r = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r + 76597
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	K = m.G16
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, r+97321, b+48)
	a = m.M
j:
	if c == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a:
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if g == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < A {
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	if B != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
b:
	h = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if h == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		goto c
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	if D != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
c:
	E = m.G1
	Fn4659(m, E+76570, 1480, E+1823)
	a = m.M
	i = 0
d:
	m.G0 = b + 96
	return i
f:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f + 76597
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f + 29282
	S = m.G16
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = m.Env.PyErr_Format(m, T, f+107209, b+16)
	a = m.M
	goto a
l:
	n = Fn5047(m, c, d, e)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto h
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		goto i
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		i = n
		goto d
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		i = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = n
	goto d
e:
	if l2 != 0 {
		goto f
	}
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 76597
	O = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	P = m.G16
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_Format(m, Q, l+97321, b)
	a = m.M
	goto a
k:
	d = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if d == 0 {
		k = b + 64 | 4
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if e != 0 {
		goto l
	}
	k = b + 64 | 8
	goto g
}
func Fn6773(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ac, dK, b, c, dL, dM, be, dN, dO, dP, dQ, aM, bf, dR, dS, dT int32
	var dU, bg, bh, E, dV, bi, bj, bk, x, dW, dX, bl, bm, bn, F, bo int32
	var bp, bq, am, dY, G, br, dZ, an, aN, bs, bt, bu, bv, ad, O, bw int32
	var bx, aO, P, by, bz, bA, bB, bC, bD, bE, bF, bG, d0, ao, bH, bI int32
	var aP, bJ, bK, bL, Q, aQ, ap, bM, aq, R, d1, aR, H, d2, bN, aS int32
	var bO, aT, bP, d3, ar, as, at, d4, d5, I, bQ, d6, d7, d8, d9, aU int32
	var ea, bR, bS, bT, eb, ae, y, t, z, S, A, B, af, bU, ag, ec int32
	var bV, ed, ee, ef, eg, eh, bW, bX, aV, bY, bZ, b0, b1, ei, ej, ek int32
	var el, em, b2, b3, en, aW, eo, aX, aY, ep, b4, b5, b6, eq, er, J int32
	var aZ, b7, b8, es, et, b9, ca, cb, cc, cd, ce, cf, h, l, n, o int32
	var p, cg, ch, a0, T, U, ci, cj, ck, eu, au, cl, cm, ev, cn, co int32
	var u, cp, ew, ex, ey, V, cq, ah, ez, cr, eA, eB, eC, eD, eE, cs int32
	var eF, ct, eG, cu, cv, eH, eI, eJ, eK, W, a1, eL, eM, X, cw, cx int32
	var cy, cz, a2, cA, cB, cC, cD, a3, cE, cF, av, cG, cH, a4, a5, a6 int32
	var a7, a8, a9, i, d, g, e, f, j, k, eN, cI, eO, cJ, eP, eQ int32
	var eR, ai, aj, cK, cL, cM, cN, cO, cP, cQ, eS, cR, cS, eT, eU, eV int32
	var s, ak, Y, C, D, eW, eX, eY, eZ, e0, ba, cT, cU, e1, e2, e3 int32
	var e4, bb, Z, v, w, cV, aw, cW, cX, cY, cZ, ax, c0, c1, ay, c2 int32
	var c3, c4, az, c5, c6, c7, aA, c8, c9, da, aB, db, dc, dd, de, df int32
	var dg, dh, aa, aC, aD, aE, aF, di, dj, r, e5, dk, e6, dl, e7, e8 int32
	var e9, dm, fa, fb, fc, fd, K, dn, do, dp, dq, dr, ds, dt, fe, aG int32
	var du, dv, bc, bd, dw, ab, L, dx, dy, ff, q, aH, dz, dA, aI, dB int32
	var dC, aJ, dD, dE, fg, dF, al, aK, N, fh, dG, dH int32
	var dI, dJ, aL int64
	_, _, _, _, _ = dT, d8, em, ey, eJ
	ac = 0
	dK = m.G0
	b = dK - 96
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dL {
	case 0:
		goto ac
	case 1:
		goto ad
	case 2:
		goto ae
	case 3:
		goto af
	case 4:
		goto ag
	case 5:
		goto ah
	default:
		dG = b
		dH = ac
	}
ai:
	m.G0 = dG + 96
	return dH
c:
	fh = *(*int32)(unsafe.Add(a, uint32(N)+92))
	dG = N
	dH = fh
	goto ai
h:
	*(*int32)(unsafe.Add(a, uint32(al)+56)) = -1
	Fn6268(m, al)
	a = m.M
	N = aK
	goto c
b:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aH == 0 {
		goto l
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dz {
		goto l
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dA
	if dA != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
l:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aI == 0 {
		goto m
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dB {
		goto m
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dC
	if dC != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
m:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aJ == 0 {
		goto n
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dD {
		goto n
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dE
	if dE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
n:
	fg = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if fg == 0 {
		al = l0
		aK = b
		goto h
	}
	Fn6696(m, 0)
	a = m.M
	dF = m.G1
	Fn6255(m, dF+44589, q, dF+2714)
	a = m.M
	al = l0
	aK = b
	goto h
e:
	dx = m.G5
	*(*int32)(unsafe.Add(a, uint32(L)+92)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < dy {
		al = ab
		aK = L
		goto h
	}
	ff = m.G5
	*(*int32)(unsafe.Add(a, uint32(ff))) = dy + 1
	al = ab
	aK = L
	goto h
C:
	if 1073741823 < bd {
		ab = l0
		L = b
		goto e
	}
	dw = bd + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = dw
	if dw != 0 {
		ab = l0
		L = b
		goto e
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	ab = l0
	L = b
	goto e
f:
	if r == 0 {
		ab = l0
		L = b
		goto e
	}
	e5 = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[38])))
	e6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(e6)+64))
	if dl != 0 {
		goto aj
	}
	e7 = m.Env.PyObject_Call(m, r, dk, int32(0))
	a = m.M
	K = e7
D:
	dn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dn {
		goto E
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = do
	if do != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	dp = 666
	if K == 0 {
		q = dp
		goto b
	}
	dq = Fn6701(m, l0, K, b+92)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dr {
		goto F
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ds
	if ds != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
F:
	if dq == 1 {
		goto ak
	}
	if dq != 0 {
		q = dp
		goto b
	}
	dt = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	fe = *(*int32)(unsafe.Add(a, uint32(dt)))
	bc = dt
	bd = fe
	goto C
i:
	m.Env.PyErr_Clear(m)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < di {
		goto G
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dj
	if dj != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	Fn6160(m, aE)
	a = m.M
	Fn6160(m, aC)
	a = m.M
	Fn6160(m, aF)
	a = m.M
	r = aD
	goto f
al:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ay == 0 {
		goto o
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c2 {
		goto o
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = c3
	if c3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
o:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c4
	az = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if az == c4 {
		goto p
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < c5 {
		goto p
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = c6
	if c6 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
p:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c7
	aA = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aA == c7 {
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
	da = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aB = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(da))) = ak
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = db
	if aB == db {
		goto r
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dc {
		goto r
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dd
	if dd != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
r:
	if C == 0 {
		goto s
	}
	de = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < de {
		goto s
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = df
	if df != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
s:
	if D == 0 {
		r = Y
		goto f
	}
	dg = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dg {
		r = Y
		goto f
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dh
	if dh != 0 {
		r = Y
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	r = Y
	goto f
d:
	cV = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aw = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = Z
	if aw == 0 {
		goto t
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cW {
		goto t
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cX
	if cX != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
t:
	if v == 0 {
		goto u
	}
	cY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cY {
		goto u
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cZ
	if cZ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	ax = 666
	if w == 0 {
		q = ax
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c0 {
		q = ax
		goto b
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c1
	if c1 != 0 {
		q = ax
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = ax
	goto b
v:
	eW = m.G26
	if s == eW {
		goto H
	}
	eX = m.G14
	if s == eX {
		goto H
	}
	eY = m.G5
	if s != eY {
		goto am
	}
H:
	eZ = m.G26
	ba = base.B2i32(s == eZ)
an:
	cT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cT {
		goto I
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cU
	if cU != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
I:
	if ba < 0 {
		Z = ak
		v = C
		w = D
		goto d
	}
	if ba != 0 {
		goto al
	}
	e1 = m.Env.PyThreadState_Get(m)
	a = m.M
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn6286(m, e1, e2, e3, e4)
	a = m.M
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bb
	Z = ak
	v = C
	w = D
	goto d
a:
	eN = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn6160(m, eN)
	a = m.M
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cI
	Fn6160(m, i)
	a = m.M
	Fn6160(m, j)
	a = m.M
	eO = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn6160(m, eO)
	a = m.M
	cJ = m.G1
	Fn6255(m, cJ+44532, k, cJ+2714)
	a = m.M
	Fn6697(m, l1, b+88, b+84, b+80)
	a = m.M
	eP = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eR
	ai = m.Env.PyTuple_FromArray(m, b+68, int32(3))
	a = m.M
	if ai == cI {
		Z = d
		v = e
		w = f
		goto d
	}
	aj = Fn6295(m, g, ai, 0)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cK {
		goto J
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cL
	if cL != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	cM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cM {
		goto K
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cN
	if cN != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
K:
	if aj == 0 {
		Z = d
		v = e
		w = f
		goto d
	}
	cO = Fn6701(m, l0, aj, b+92)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cP {
		goto L
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cQ
	if cQ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
L:
	if cO == 1 {
		goto ao
	}
	if cO != 0 {
		Z = d
		v = e
		w = f
		goto d
	}
	eS = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cR
	s = eS
	ak = d
	Y = cR
	C = e
	D = f
	goto v
w:
	i = a4
	d = a5
	g = a6
	e = a7
	f = a8
	j = 0
	k = a9
	goto a
M:
	ch = cf
	a0 = cg
N:
	switch a0 {
	case 0:
		goto ap
	default:
	}
	ev = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ch
	Fn6160(m, ev)
	a = m.M
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(co)+32))
	if u != 0 {
		goto aq
	}
	cp = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cp + 52464
	ew = m.G17
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_Format(m, ex, cp+68169, b+32)
	a = m.M
	i = h
	d = l
	g = n
	e = o
	f = p
	j = cn
	k = 668
	goto a
O:
	cf = b9
	h = ca
	l = cb
	n = cc
	o = cd
	p = ce
	cg = 0
	goto M
j:
	q = 666
	goto b
ar:
	es = m.G4
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	m.Env.PyErr_SetObject(m, et, bh)
	a = m.M
	goto j
g:
	aZ = 666
	b7 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b7 {
		q = aZ
		goto b
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b8
	if b8 != 0 {
		q = aZ
		goto b
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	q = aZ
	goto b
as:
	eq = m.G4
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	m.Env.PyErr_SetObject(m, er, bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	J = x
	goto g
ah:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	if l2 == 0 {
		goto j
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < b5 {
		ab = l0
		L = b
		goto e
	}
	b6 = b5 + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = b6
	bc = l2
	bd = b6
	goto C
ag:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	en = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aL
	aW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eo = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aL
	aX = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aL
	ep = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ep
	if l2 == 0 {
		Z = aY
		v = aW
		w = aX
		goto d
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < b4 {
		s = l2
		ak = aY
		Y = b3
		C = aW
		D = aX
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = b4 + 1
	s = l2
	ak = aY
	Y = b3
	C = aW
	D = aX
	goto v
P:
	ei = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ei
	ej = m.G1
	ek = m.G16
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_Format(m, el, ej+29139, b+64)
	a = m.M
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b2
	a4 = b2
	a5 = ar
	a6 = R
	a7 = as
	a8 = at
	a9 = 667
	goto w
af:
	bX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dJ = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dJ
	bY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aV
	if l2 != 0 {
		b9 = l2
		ca = aV
		cb = b1
		cc = bX
		cd = bY
		ce = b0
		goto O
	}
	i = aV
	d = b1
	g = bX
	e = bY
	f = b0
	j = bZ
	k = 668
	goto a
ae:
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dI = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dI
	z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	S = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = S
	A = *(*int32)(unsafe.Add(a, uint32(c)+32))
	B = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = dI
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	if l2 != 0 {
		goto at
	}
	af = 667
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bU == 0 {
		i = t
		d = B
		g = y
		e = z
		f = A
		j = S
		k = af
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	if ag == 0 {
		i = t
		d = B
		g = y
		e = z
		f = A
		j = S
		k = af
		goto a
	}
	ec = m.G63
	bV = *(*int32)(unsafe.Add(a, uint32(ec)))
	if ag == bV {
		aa = t
		aC = B
		aD = y
		aE = z
		aF = A
		goto i
	}
	ed = m.G15
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.G35
	if ag == ee {
		i = t
		d = B
		g = y
		e = z
		f = A
		j = S
		k = af
		goto a
	}
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	if ag == eg {
		i = t
		d = B
		g = y
		e = z
		f = A
		j = S
		k = af
		goto a
	}
	eh = Fn6292(m, ag, bV)
	a = m.M
	if eh == 0 {
		i = t
		d = B
		g = y
		e = z
		f = A
		j = S
		k = af
		goto a
	}
	aa = t
	aC = B
	aD = y
	aE = z
	aF = A
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	d1 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aR = d1
au:
	H = *(*int32)(unsafe.Add(a, uint32(aR)))
	if H == 0 {
		goto av
	}
	d2 = m.G5
	if H != d2 {
		goto aw
	}
av:
	bN = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if bN != 0 {
		aR = bN
		goto au
	}
	aS = 0
	ar = aS
	as = aS
	at = aS
ax:
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+8))
	I = *(*int32)(unsafe.Add(a, uint32(d5)+132))
	if I != 0 {
		goto ay
	}
	bQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bQ + 41242
	d6 = m.G17
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, bQ+68169, b+16)
	a = m.M
az:
	a4 = 0
	a5 = ar
	a6 = R
	a7 = as
	a8 = at
	a9 = 667
	goto w
Q:
	if 1073741823 < aQ {
		aq = Q
		R = ap
		goto k
	}
	bM = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bM
	if bM != 0 {
		aq = Q
		R = ap
		goto k
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	aq = Q
	R = ap
	goto k
ad:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bJ
	if l2 == bJ {
		J = aP
		goto g
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bK {
		aq = l2
		R = aP
		goto k
	}
	bL = bK + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = bL
	Q = l2
	aQ = bL
	ap = aP
	goto Q
ac:
	dM = m.G5
	if l2 == dM {
		goto aA
	}
	be = 665
	if l2 == 0 {
		q = be
		goto b
	}
	dN = m.G1
	dO = m.G16
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	m.Env.PyErr_SetString(m, dP, dN+68759)
	a = m.M
	q = be
	goto b
aA:
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(dQ)+32))
	if aM == 0 {
		bf = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = bf + 52464
		dR = m.G17
		dS = *(*int32)(unsafe.Add(a, uint32(dR)))
		dT = m.Env.PyErr_Format(m, dS, bf+68169, b)
		a = m.M
		goto j
	}
	dU = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[39])))
	E = m.Env.X_PyType_Lookup(m, bg, bh)
	a = m.M
	if E == 0 {
		goto ar
	}
	dV = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(dV)+136))
	if bi != 0 {
		goto aB
	}
	bj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bj {
		x = E
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bj + 1
	x = E
R:
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(dX)+32))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[40])))
	F = m.Env.X_PyType_Lookup(m, bm, bn)
	a = m.M
	if F == 0 {
		goto as
	}
	bo = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+136))
	if bp != 0 {
		goto aC
	}
	bq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bq {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bq + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	G = F
	br = bo
aE:
	dZ = m.G32
	if br == dZ {
		goto aF
	}
	ad = G
	O = 0
	bw = b + 72
	bx = -2147483648
aG:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	P = Fn6235(m, ad, bw, bx, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	if O == aO {
		goto x
	}
	by = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < by {
		goto x
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bz
	if bz != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
x:
	bA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bA {
		goto S
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bB
	if bB != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
S:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bC
	if P == bC {
		J = x
		goto g
	}
	bD = Fn6701(m, l0, P, b+92)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bE {
		goto T
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bF
	if bF != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if bD == 1 {
		goto aH
	}
	if bD != 0 {
		J = x
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	d0 = *(*int32)(unsafe.Add(a, uint32(bG)))
	Q = bG
	aQ = d0
	ap = x
	goto Q
aB:
	bk = m.T0[bi].(func(*base.Module, int32, int32, int32) int32)(m, E, aM, bg)
	a = m.M
	if bk == 0 {
		goto j
	}
	x = bk
	goto R
aC:
	am = m.T0[bp].(func(*base.Module, int32, int32, int32) int32)(m, F, bl, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = am
	if am == 0 {
		J = x
		goto g
	}
	dY = *(*int32)(unsafe.Add(a, uint32(am)+4))
	G = am
	br = dY
	goto aE
aF:
	an = *(*int32)(unsafe.Add(a, uint32(G)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(G)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bs {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bs + 1
aI:
	bt = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bt {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bt + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	bu = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bu {
		goto U
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bv
	if bv != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
U:
	ad = an
	O = aN
	bw = b + 68
	bx = 1
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = x
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ao == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bH {
		goto y
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bI
	if bI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	N = b
	goto c
aw:
	bO = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bO {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bO + 1
aK:
	aT = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bP {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bP + 1
aL:
	d3 = m.Env.PyException_GetTraceback(m, H)
	a = m.M
	ar = H
	as = aT
	at = d3
	goto ax
ay:
	d9 = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[41])))
	if aU != ea {
		goto aM
	}
	bR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bR {
		ae = I
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bR + 1
	ae = I
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	if ae != 0 {
		b9 = aq
		ca = ae
		cb = ar
		cc = R
		cd = as
		ce = at
		goto O
	}
	goto az
aM:
	bS = *(*int32)(unsafe.Add(a, uint32(aU)+40))
	if bS == 0 {
		goto P
	}
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	if bT == 0 {
		goto P
	}
	eb = m.T0[bT].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	ae = eb
	goto V
at:
	bW = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bW {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bW + 1
aN:
	cf = l2
	h = t
	l = B
	n = y
	o = z
	p = A
	cg = 1
	goto M
aO:
	ch = eu
	a0 = 1
	goto N
aq:
	cs = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cs {
		ct = co
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cs + 1
	eF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ct = eF
aP:
	eG = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(eG)+28))
	if cu != 0 {
		goto aQ
	}
	cv = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cv + 52018
	eH = m.G17
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_Format(m, eI, cv+68169, b+48)
	a = m.M
	i = h
	d = l
	g = n
	e = o
	f = p
	j = u
	k = 668
	goto a
aR:
	V = 0
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cq == V {
		i = h
		d = l
		g = n
		e = o
		f = p
		j = V
		k = U
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	if ah == 0 {
		i = h
		d = l
		g = n
		e = o
		f = p
		j = V
		k = U
		goto a
	}
	ez = m.G63
	cr = *(*int32)(unsafe.Add(a, uint32(ez)))
	if ah == cr {
		aa = h
		aC = l
		aD = n
		aE = o
		aF = p
		goto i
	}
	eA = m.G15
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.G35
	if ah == eB {
		i = h
		d = l
		g = n
		e = o
		f = p
		j = V
		k = U
		goto a
	}
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	if ah == eD {
		i = h
		d = l
		g = n
		e = o
		f = p
		j = V
		k = U
		goto a
	}
	eE = Fn6292(m, ah, cr)
	a = m.M
	if eE != 0 {
		aa = h
		aC = l
		aD = n
		aE = o
		aF = p
		goto i
	}
	i = h
	d = l
	g = n
	e = o
	f = p
	j = V
	k = U
	goto a
ap:
	T = Fn6774(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T
	U = 667
	if T == 0 {
		a4 = h
		a5 = l
		a6 = n
		a7 = o
		a8 = p
		a9 = U
		goto w
	}
	ci = Fn6701(m, l0, T, b+92)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cj {
		goto W
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ck
	if ck != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if ci == 1 {
		goto aS
	}
	if ci != 0 {
		goto aR
	}
	eu = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto aO
aS:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	au = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if au == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cl = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cl {
		goto z
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cm
	if cm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	N = b
	goto c
aQ:
	eK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	W = Fn6769(m, cu, eK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W
	a1 = 668
	if W == 0 {
		i = h
		d = l
		g = n
		e = o
		f = p
		j = u
		k = a1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	eL = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	X = m.Env.PyObject_VectorcallMethod(m, eM, b+68, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X
	cw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cw {
		goto X
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cx
	if cx != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
X:
	cy = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cy {
		goto Y
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cz
	if cz != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
Y:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a2
	if X == a2 {
		i = h
		d = l
		g = n
		e = o
		f = p
		j = a2
		k = a1
		goto a
	}
	cA = Fn6701(m, l0, X, b+92)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cB {
		goto Z
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cC
	if cC != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
Z:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cD
	if cA == 1 {
		goto aT
	}
	if cA != 0 {
		i = h
		d = l
		g = n
		e = o
		f = p
		j = cD
		k = a1
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cE = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cE {
		goto aa
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = cF
	if cF != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	a0 = 0
	goto N
aT:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	av = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if av == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cG = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cG {
		goto A
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cH
	if cH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	N = b
	goto c
ao:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cS
	eT = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = eT
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	eU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = eU
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cS
	eV = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = eV
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	N = b
	goto c
am:
	e0 = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	ba = e0
	goto an
aj:
	e8 = m.G1
	e9 = m.Env.Py_EnterRecursiveCall(m, e8+14230)
	a = m.M
	if e9 != 0 {
		goto ab
	}
	dm = m.T0[dl].(func(*base.Module, int32, int32, int32) int32)(m, r, dk, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dm != 0 {
		K = dm
		goto D
	}
	fa = m.Env.PyErr_Occurred(m)
	a = m.M
	if fa != 0 {
		goto ab
	}
	fb = m.G1
	fc = m.G24
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	m.Env.PyErr_SetString(m, fd, fb+53462)
	a = m.M
ab:
	K = 0
	goto D
ak:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aG == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	du = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < du {
		goto B
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dv
	if dv != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	N = b
	goto c
}
func Fn7801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, da, b, aw, an, db, dc, dd, ax, de, ay, df, az, E, p, d int32
	var aA, aB, dg, dh, di, dj, dk, O, aC, aD, ao, dl, dm, dn, do, aE int32
	var aF, aG, dp, dq, c, aH, aI, aJ, dr, ap, ds, P, aK, aL, dt, du int32
	var dv, aM, Y, dw, dx, dy, aN, s, aO, aP, aQ, aR, aS, dz, aT, aU int32
	var aV, dA, dB, dC, dD, aW, aX, aY, aZ, dE, dF, o, a0, a1, a2, a3 int32
	var dG, a4, dH, a5, dI, dJ, t, u, a6, a7, dK, a8, dL, a9, dM, dN int32
	var ba, bb, bc, dO, bd, dP, be, dQ, dR, v, dS, dT, w, bf, bg, dU int32
	var bh, dV, bi, dW, dX, bj, bk, bl, bm, bn, bo, bp, bq, dY, br, dZ int32
	var bs, d0, d1, x, bt, y, bu, bv, bw, d2, bx, d3, by, d4, d5, bz int32
	var bA, bB, bC, bD, h, d6, bE, d7, bF, d8, d9, F, bG, bH, ea, eb int32
	var bI, ec, bJ, ed, ee, i, bK, ef, bL, eg, bM, eh, ei, G, bN, ej int32
	var ek, Z, bO, bP, bQ, bR, bS, bT, bU, bV, el, bW, em, bX, en, eo int32
	var e, bY, bZ, ep, b0, eq, b1, er, es, f, b2, b3, aq, et, b4, b5 int32
	var eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, aa, eF, ar, ab, b6 int32
	var j, eG, b7, eH, b8, eI, eJ, g, as, eK, b9, ca, eL, eM, eN, eO int32
	var eP, eQ, eR, eS, eT, eU, eV, ac, cb, cc, cd, eW, at, ad, ce, k int32
	var eX, eY, cf, eZ, e0, cg, ch, ci, cj, ck, Q, cl, cm, cn, co, e1 int32
	var e2, ae, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC int32
	var cD, af, cE, cF, cG, cH, cI, l, n, cJ, H, I, z, J, K, L int32
	var cK, cL, au, R, S, T, U, V, W, cM, cN, ag, A, ah, B, C int32
	var cO, cP, cQ, cR, cS, cT, cU, q, r, cV, cW, N, D, cX, cY, ai int32
	var cZ, c0, aj, c1, c2, ak, c3, c4, al, c5, c6, am, c7, c8, c9, X int32
	var e3, e4 int64
	_, _, _ = dk, do, dy
	av = 0
	da = m.G0
	b = da - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	aw = m.G1
	e3 = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e4
	if l3 == av {
		goto u
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if an < 0 {
		goto b
	}
	if an == 0 {
		goto u
	}
	if l2 != 0 {
		goto v
	}
	db = m.G1
	dc = Fn7780(m, l3, l1+l2<<2, b+64, b+88, 0, an, db+77611)
	a = m.M
	if -1 < dc {
		goto ad
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)+88))
	O = dd
ae:
	if O == 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aC {
		goto b
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aD
	if aD != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
b:
	al = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if al == 0 {
		goto j
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c5 {
		goto j
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c6
	if c6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
j:
	am = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if am == 0 {
		goto k
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c7 {
		goto k
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c8
	if c8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
k:
	c9 = m.G1
	Fn7703(m, c9+77588, 254, c9+2629)
	a = m.M
	X = 0
f:
	m.G0 = b + 112
	return X
g:
	cX = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cX {
		goto w
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cY
	if cY != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
w:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ai == 0 {
		goto l
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cZ {
		goto l
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c0
	if c0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
l:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aj == 0 {
		goto m
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c1 {
		goto m
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c2
	if c2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
m:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ak == 0 {
		X = D
		goto f
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c3 {
		X = D
		goto f
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = c4
	if c4 != 0 {
		X = D
		goto f
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	X = D
	goto f
c:
	cV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cV {
		N = q
		D = r
		goto g
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cW
	if cW != 0 {
		N = q
		D = r
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	N = q
	D = r
	goto g
h:
	if A == 0 {
		goto n
	}
	cO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cO {
		goto n
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cP
	if cP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	if B == 0 {
		goto o
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cQ {
		goto o
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cR
	if cR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	if C == 0 {
		goto p
	}
	cS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cS {
		goto p
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cT
	if cT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
p:
	cU = m.G1
	Fn7703(m, cU+77588, ah, cU+2629)
	a = m.M
	q = ag
	r = 0
	goto c
q:
	cM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cM {
		ag = S
		A = T
		ah = U
		B = V
		C = W
		goto h
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cN
	if cN != 0 {
		ag = S
		A = T
		ah = U
		B = V
		C = W
		goto h
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	ag = S
	A = T
	ah = U
	B = V
	C = W
	goto h
d:
	cK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cK {
		goto x
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cL
	if cL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
x:
	au = 0
	if H == au {
		ag = I
		A = J
		ah = K
		B = L
		C = au
		goto h
	}
	R = H
	S = I
	T = J
	U = K
	V = L
	W = au
	goto q
a:
	cJ = m.G1
	Fn7703(m, cJ+77588, n, cJ+2629)
	a = m.M
	q = l
	r = 0
	goto c
r:
	aO = 0
	aP = m.Env.PyObject_IsInstance(m, c, s)
	a = m.M
	if aP != -1 {
		goto af
	}
	aQ = 0
	H = aQ
	I = d
	z = s
	J = aO
	K = 258
	L = aQ
	goto d
y:
	l = d
	n = 258
	goto a
ag:
	aN = m.G1
	Fn7703(m, aN+77588, 257, aN+2629)
	a = m.M
	N = d
	D = 0
	goto g
v:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y + 77611
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Y + 29282
	dw = m.G16
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_Format(m, dx, Y+107209, b+16)
	a = m.M
	goto b
ah:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= aE {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aE + 1
ai:
	aF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aF {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aF + 1
aj:
	aG = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	c = m.Env.PyObject_VectorcallMethod(m, dq, b+64, int32(-2147483646), int32(0))
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aH {
		goto z
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aI
	if aI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
z:
	if c == 0 {
		goto ag
	}
	aJ = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[48])))
	ap = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[49])))
	ds = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, dr, ap, ds)
	a = m.M
	if P == 0 {
		goto ak
	}
	aK = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aK {
		s = P
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aK + 1
	s = P
	goto r
u:
	if l2 != 0 {
		goto v
	}
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao + 77611
	dl = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dl
	dm = m.G16
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_Format(m, dn, ao+97321, b)
	a = m.M
	goto b
ad:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ax != 0 {
		E = ax
		goto al
	}
	de = m.G14
	ay = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < ay {
		goto am
	}
	df = m.G14
	*(*int32)(unsafe.Add(a, uint32(df))) = ay + 1
am:
	az = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = az
	E = az
al:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p != 0 {
		goto an
	}
	aA = b + 64
ao:
	aB = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(aA)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB + 77611
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dh
	di = m.G16
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_Format(m, dj, aB+97321, b+48)
	a = m.M
	O = p
	goto ae
an:
	d = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if d != 0 {
		goto ah
	}
	aA = b + 64 | 4
	goto ao
ak:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto ap
	}
	dt = m.G20
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_GivenExceptionMatches(m, aL, du)
	a = m.M
	if dv == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ap:
	aM = Fn7705(m, ap)
	a = m.M
	if aM != 0 {
		s = aM
		goto r
	}
	goto y
af:
	aR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aR {
		goto A
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aS
	if aS != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
A:
	dz = m.G5
	if d == dz {
		goto aq
	}
	if aP != 0 {
		goto ar
	}
aq:
	aT = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < aU {
		q = d
		r = aT
		goto c
	}
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(aV))) = aU + 1
	q = d
	r = aV
	goto c
ar:
	dA = m.G26
	if E == dA {
		goto B
	}
	dB = m.G14
	if E == dB {
		goto B
	}
	dC = m.G5
	if E != dC {
		goto as
	}
B:
	dD = m.G26
	aX = base.B2i32(E == dD)
at:
	if aX == 0 {
		goto au
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aY {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aY + 1
av:
	aZ = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	o = m.Env.PyObject_VectorcallMethod(m, dF, b+64, int32(-2147483646), int32(0))
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		goto C
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	if o != 0 {
		goto aw
	}
	l = d
	n = 262
	goto a
as:
	aW = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if 0 <= aW {
		aX = aW
		goto at
	}
	l = d
	n = 261
	goto a
D:
	cG = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cG {
		goto E
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cH
	if cH != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
E:
	cI = m.G1
	Fn7703(m, cI+77588, cF, cI+2629)
	a = m.M
	q = cE
	r = 0
	goto c
F:
	af = cC
	cE = o
	cF = cD
	goto D
e:
	d6 = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[52])))
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if bF == 0 {
		goto ax
	}
	d8 = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, c, bE)
	a = m.M
	F = d8
ay:
	if F != 0 {
		goto az
	}
	l = h
	n = 267
	goto a
G:
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	h = bD
	goto e
au:
	dY = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[53])))
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(dZ)+72))
	if bs == 0 {
		goto aA
	}
	d0 = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, c, br)
	a = m.M
	x = d0
aB:
	if x != 0 {
		goto aC
	}
	l = d
	n = 266
	goto a
aw:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto H
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	if a3 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	dG = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[53])))
	dH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(dH)+72))
	if a5 == 0 {
		goto aD
	}
	dI = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, c, a4)
	a = m.M
	t = dI
aE:
	if t != 0 {
		goto aF
	}
	l = o
	n = 263
	goto a
aD:
	dJ = m.Env.PyObject_GetAttr(m, c, a4)
	a = m.M
	t = dJ
	goto aE
aF:
	u = Fn7802(m, t, o, 1)
	a = m.M
	if u != 0 {
		goto aG
	}
	bl = 0
	bm = t
	bn = 263
aH:
	bo = 0
	H = bl
	I = o
	z = bm
	J = bo
	K = bn
	L = bo
	goto d
aI:
	bp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bp {
		h = o
		goto e
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bq
	if bq == 0 {
		bC = w
		bD = o
		goto G
	}
	h = o
	goto e
aG:
	a6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a6 {
		goto I
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a7
	if a7 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
I:
	dK = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[53])))
	dL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(dL)+76))
	if a9 == 0 {
		goto aJ
	}
	dM = m.T0[a9].(func(*base.Module, int32, int32, int32) int32)(m, c, a8, u)
	a = m.M
	ba = dM
aK:
	if 0 <= ba {
		goto aL
	}
	cC = u
	cD = 263
	goto F
aJ:
	dN = m.Env.PyObject_SetAttr(m, c, a8, u)
	a = m.M
	ba = dN
	goto aK
aL:
	bb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bb {
		goto J
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bc
	if bc != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
J:
	dO = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[53])))
	dP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = *(*int32)(unsafe.Add(a, uint32(dP)+72))
	if be == 0 {
		goto aM
	}
	dQ = m.T0[be].(func(*base.Module, int32, int32) int32)(m, c, bd)
	a = m.M
	v = dQ
aN:
	if v != 0 {
		goto aO
	}
	l = o
	n = 264
	goto a
aM:
	dR = m.Env.PyObject_GetAttr(m, c, bd)
	a = m.M
	v = dR
	goto aN
aO:
	dS = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[50])))
	w = m.Env.PyNumber_Add(m, v, dT)
	a = m.M
	if w == 0 {
		cC = v
		cD = 264
		goto F
	}
	bf = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bf {
		goto K
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bg
	if bg != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
K:
	dU = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[54])))
	dV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(dV)+76))
	if bi == 0 {
		goto aP
	}
	dW = m.T0[bi].(func(*base.Module, int32, int32, int32) int32)(m, c, bh, w)
	a = m.M
	bj = dW
aQ:
	bk = 0
	if bk <= bj {
		goto aI
	}
	bl = bk
	bm = w
	bn = 264
	goto aH
aP:
	dX = m.Env.PyObject_SetAttr(m, c, bh, w)
	a = m.M
	bj = dX
	goto aQ
aA:
	d1 = m.Env.PyObject_GetAttr(m, c, br)
	a = m.M
	x = d1
	goto aB
aC:
	bt = 0
	y = Fn7802(m, x, d, bt)
	a = m.M
	if y == 0 {
		bu = 0
		H = bt
		I = d
		z = x
		J = bu
		K = 266
		L = bu
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bv {
		goto L
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bw
	if bw != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
L:
	d2 = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[54])))
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = *(*int32)(unsafe.Add(a, uint32(d3)+76))
	if by == 0 {
		goto aR
	}
	d4 = m.T0[by].(func(*base.Module, int32, int32, int32) int32)(m, c, bx, y)
	a = m.M
	bz = d4
aS:
	if 0 <= bz {
		goto aT
	}
	af = y
	cE = d
	cF = 266
	goto D
aR:
	d5 = m.Env.PyObject_SetAttr(m, c, bx, y)
	a = m.M
	bz = d5
	goto aS
aT:
	bA = *(*int32)(unsafe.Add(a, uint32(y)))
	if !(bA <= 1073741823) {
		h = d
		goto e
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bB
	if bB != 0 {
		h = d
		goto e
	}
	bC = y
	bD = d
	goto G
ax:
	d9 = m.Env.PyObject_GetAttr(m, c, bE)
	a = m.M
	F = d9
	goto ay
az:
	bG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bG {
		goto M
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bH
	if bH != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
M:
	ea = m.G5
	if F == ea {
		goto i
	}
	eb = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[52])))
	ec = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(ec)+72))
	if bJ == 0 {
		goto aU
	}
	ed = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, c, bI)
	a = m.M
	i = ed
aV:
	if i == 0 {
		goto N
	}
	bK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bK {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bK + 1
aW:
	ef = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[54])))
	eg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(eg)+72))
	if bM == 0 {
		goto aX
	}
	eh = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, c, bL)
	a = m.M
	G = eh
aY:
	if G != 0 {
		goto aZ
	}
	H = i
	I = h
	z = i
	J = aO
	K = 268
	L = 0
	goto d
N:
	l = h
	n = 268
	goto a
O:
	R = e
	S = h
	T = e
	U = b3
	V = j
	W = cB
	goto q
i:
	cx = m.G5
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < cy {
		cA = cx
		goto a0
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = cy + 1
	cA = cz
a0:
	q = h
	r = cA
	goto c
aU:
	ee = m.Env.PyObject_GetAttr(m, c, bI)
	a = m.M
	i = ee
	goto aV
aX:
	ei = m.Env.PyObject_GetAttr(m, c, bL)
	a = m.M
	G = ei
	goto aY
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	bN = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	Z = m.Env.PyObject_VectorcallMethod(m, ek, b+64, int32(-2147483645), int32(0))
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bO {
		goto P
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bP
	if bP != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	bQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bQ {
		goto Q
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bR
	if bR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
Q:
	bS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bS {
		goto R
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bT
	if bT != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
R:
	if Z == 0 {
		goto N
	}
	bU = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bU {
		goto S
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bV
	if bV != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
S:
	el = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[52])))
	em = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(em)+72))
	if bX == 0 {
		goto a1
	}
	en = m.T0[bX].(func(*base.Module, int32, int32) int32)(m, c, bW)
	a = m.M
	e = en
a2:
	bY = 269
	if e != 0 {
		goto a3
	}
	l = h
	n = bY
	goto a
a1:
	eo = m.Env.PyObject_GetAttr(m, c, bW)
	a = m.M
	e = eo
	goto a2
a3:
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bZ {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bZ + 1
a4:
	ep = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[57])))
	eq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(eq)+72))
	if b1 == 0 {
		goto a5
	}
	er = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, c, b0)
	a = m.M
	f = er
a6:
	b2 = 0
	b3 = 270
	if f != 0 {
		goto a7
	}
	R = e
	S = h
	T = e
	U = b3
	V = 0
	W = b2
	goto q
a5:
	es = m.Env.PyObject_GetAttr(m, c, b0)
	a = m.M
	f = es
	goto a6
a7:
	aq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	et = m.G33
	if aq != et {
		goto a8
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if b4 <= 1073741823 {
		goto a9
	}
	j = f
s:
	eG = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[54])))
	eH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(eH)+72))
	if b8 == 0 {
		goto ba
	}
	eI = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, c, b7)
	a = m.M
	g = eI
bb:
	if g == 0 {
		cB = b2
		goto O
	}
	as = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eK = m.G33
	if as != eK {
		goto bc
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if b9 <= 1073741823 {
		goto bd
	}
	k = g
t:
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eY
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	cf = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	eZ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ch = 25
	ci = 31
	cj = 2
	ck = 7
	Q = Fn7788(m, b+64, eZ+e0+1, cg<<(uint(ch)%32)>>(uint(ci)%32)+int32(uint32(cg)>>(uint(cj)%32))&ck|(cf<<(uint(ch)%32)>>(uint(ci)%32)+int32(uint32(cf)>>(uint(cj)%32))&ck))
	a = m.M
	if Q == 0 {
		cB = k
		goto O
	}
	cl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cl {
		goto T
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cm
	if cm != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
T:
	cn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cn {
		goto U
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = co
	if co != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	e1 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	ae = m.Env.PyObject_VectorcallMethod(m, e2, b+104, int32(-2147483646), int32(0))
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cp {
		goto V
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cq
	if cq != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
V:
	cr = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cr {
		goto W
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cs
	if cs != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
W:
	ct = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ct {
		goto X
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cu
	if cu != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
X:
	if ae != 0 {
		goto be
	}
	l = h
	n = bY
	goto a
Y:
	if 1073741823 < at {
		k = ad
		goto t
	}
	ce = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ce
	if ce != 0 {
		k = ad
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = ad
	goto t
bf:
	eW = *(*int32)(unsafe.Add(a, uint32(g)))
	at = eW
	ad = ac
	goto Y
Z:
	H = e
	I = h
	z = cb
	J = e
	K = cc
	L = cd
	goto d
aa:
	if 1073741823 < ar {
		j = ab
		goto s
	}
	b6 = ar + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b6
	if b6 != 0 {
		j = ab
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = ab
	goto s
a8:
	eu = m.G27
	if aq != eu {
		goto bg
	}
	ev = m.G27
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+44))
	ex = m.T0[ew].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	aa = ex
ab:
	if aa != 0 {
		goto bh
	}
	cb = f
	cc = 270
	cd = 0
	goto Z
a9:
	b5 = b4 + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = b5
	ar = b5
	ab = f
	goto aa
bg:
	ey = m.G25
	if aq == ey {
		ez = m.G25
		eA = *(*int32)(unsafe.Add(a, uint32(ez)+44))
		eB = m.T0[eA].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		aa = eB
		goto ab
	}
	eC = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[60])))
	eE = m.Env.PyObject_Format(m, f, eD)
	a = m.M
	aa = eE
	goto ab
bh:
	eF = *(*int32)(unsafe.Add(a, uint32(f)))
	ar = eF
	ab = aa
	goto aa
ba:
	eJ = m.Env.PyObject_GetAttr(m, c, b7)
	a = m.M
	g = eJ
	goto bb
bc:
	eL = m.G27
	if as != eL {
		goto bi
	}
	eM = m.G27
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+44))
	eO = m.T0[eN].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	ac = eO
ac:
	if ac != 0 {
		goto bf
	}
	cb = g
	cc = 270
	cd = j
	goto Z
bd:
	ca = b9 + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ca
	at = ca
	ad = g
	goto Y
bi:
	eP = m.G25
	if as == eP {
		eQ = m.G25
		eR = *(*int32)(unsafe.Add(a, uint32(eQ)+44))
		eS = m.T0[eR].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		ac = eS
		goto ac
	}
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[60])))
	eV = m.Env.PyObject_Format(m, g, eU)
	a = m.M
	ac = eV
	goto ac
be:
	cv = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cv {
		goto i
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cw
	if cw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto i
}
func Fn8435(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, dl, b, t, dm, dn, aT, do, dp, dq, aU, dr, at, ds, L, aV int32
	var aW, dt, du, dv, aX, aY, i, dw, aZ, dx, a0, dy, dz, j, a1, a2 int32
	var a3, dA, dB, au, av, a4, a5, a6, a7, N, a8, a9, B, aw, h, ba int32
	var bb, bc, bd, C, be, bf, dC, dD, g, bg, ax, bh, bi, bj, bk, dE int32
	var ay, dF, O, bl, bm, dG, dH, dI, bn, z, dJ, dK, bo, bp, bq, br int32
	var bs, bt, dL, az, dM, P, bu, Q, bv, bw, bx, by, bz, dN, dO, dP int32
	var bA, e, D, f, R, dQ, dR, dS, dT, bB, dU, aA, dV, S, bC, bD int32
	var dW, dX, dY, bE, k, dZ, bF, d0, bG, d1, d2, l, bH, bI, d3, d4 int32
	var aB, aC, bJ, bK, bL, bM, E, bN, bO, T, aD, F, bP, bQ, bR, bS int32
	var bT, d5, d6, d7, bU, bV, bW, d8, aE, d9, U, bX, bY, ea, eb, ec int32
	var bZ, n, ed, b0, ee, b1, ef, eg, o, ab, b2, b3, eh, ei, aF, aG int32
	var b4, b5, b6, b7, G, V, b8, b9, aH, H, ca, cb, cc, cd, ce, ej int32
	var ek, el, cf, cg, em, en, aI, aJ, ch, ci, cj, ck, W, cl, cm, aK int32
	var eo, ep, eq, er, ac, cn, co, cp, cq, cr, cs, es, ct, et, aL, cu int32
	var cv, eu, aM, ev, X, cw, cx, ew, ex, ey, cy, ad, A, ez, eA, u int32
	var eB, cz, eC, cA, eD, eE, p, cB, cC, eF, eG, aN, aO, cD, cE, cF int32
	var cG, cH, Y, aP, cI, eH, eI, ae, cJ, cK, aQ, eJ, eK, eL, eM, I int32
	var eN, eO, cL, cM, eP, eQ, eR, eS, eT, eU, q, eV, cN, eW, cO, eX int32
	var eY, r, cP, cQ, eZ, e0, aR, aS, cR, cS, cT, cU, J, Z, cV, cW int32
	var e1, e2, cX, af, cY, cZ, c0, c1, c2, c3, e3, c4, c5, c6, c7, c8 int32
	var ag, ah, ai, aj, ak, aa, al, am, an, ao, K, c9, da, db, dc, ap int32
	var aq, ar, as, dd, de, v, w, x, y, df, dg, dh, di, c, d, e4 int32
	var dj, e5, dk int32
	s = 0
	dl = m.G0
	b = dl - 48
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dm {
	case 0:
		goto af
	case 1:
		goto ag
	default:
		dk = s
	}
ah:
	m.G0 = b + 48
	return dk
r:
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dk = e5
	goto ah
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8177(m, l0)
	a = m.M
	goto r
a:
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if e4 == 0 {
		goto f
	}
	dj = m.G1
	Fn8396(m)
	a = m.M
	Fn8166(m, dj+72962, d, dj+1010)
	a = m.M
	goto f
b:
	if y == 0 {
		goto g
	}
	df = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < df {
		goto g
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dg
	if dg != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	if x == 0 {
		c = v
		d = w
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dh {
		c = v
		d = w
		goto a
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = di
	if di != 0 {
		c = v
		d = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	c = v
	d = w
	goto a
s:
	dd = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dd {
		v = l1
		w = aq
		x = ar
		y = as
		goto b
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = de
	if de != 0 {
		v = l1
		w = aq
		x = ar
		y = as
		goto b
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	v = l1
	w = aq
	x = ar
	y = as
	goto b
h:
	c9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c9 {
		goto t
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = da
	if da != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
t:
	if K == 0 {
		goto i
	}
	db = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < db {
		goto i
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dc
	if dc != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
i:
	if al == 0 {
		v = l1
		w = am
		x = an
		y = ao
		goto b
	}
	ap = al
	aq = am
	ar = an
	as = ao
	goto s
c:
	aa = ag
	al = ah
	am = ai
	an = aj
	ao = ak
	K = 0
	goto h
u:
	c8 = 0
	ag = c5
	ah = c8
	ai = c6
	aj = c7
	ak = c8
	goto c
d:
	c4 = 0
	ag = e
	ah = c4
	ai = D
	aj = c4
	ak = f
	goto c
j:
	eV = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[65])))
	eW = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(eW)+72))
	if cO == 0 {
		goto ai
	}
	eX = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, q, cN)
	a = m.M
	r = eX
aj:
	if r != 0 {
		goto ak
	}
	c5 = q
	c6 = 292
	c7 = 0
	goto u
v:
	ad = 0
	A = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ad
	Fn8390(m, A, b+28, b+24, b+20)
	a = m.M
	Fn8381(m, A, b+40, b+36, b+32)
	a = m.M
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[66])))
	u = Fn8158(m, eA)
	a = m.M
	if u == ad {
		aQ = ad
		goto w
	}
	eB = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[65])))
	eC = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(eC)+72))
	if cA == 0 {
		goto al
	}
	eD = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, u, cz)
	a = m.M
	p = eD
am:
	if p != 0 {
		goto an
	}
	aQ = u
w:
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	eK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	eL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn8384(m, A, eJ, eK, eL)
	a = m.M
	eM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn8127(m, eM)
	a = m.M
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = I
	eN = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn8127(m, eN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I
	eO = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn8127(m, eO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I
	v = A
	w = 292
	x = ad
	y = aQ
	goto b
k:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aL
	cv = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[61])))
	aM = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[66])))
	ev = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, eu, aM, ev)
	a = m.M
	if X == cu {
		goto ao
	}
	cw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cw {
		q = X
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cw + 1
	q = X
	goto j
l:
	dw = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[63])))
	dx = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(dx)+72))
	if a0 == 0 {
		goto ap
	}
	dy = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, i, aZ)
	a = m.M
	j = dy
aq:
	if j != 0 {
		goto ar
	}
	a1 = 0
	ap = i
	aq = 287
	ar = a1
	as = a1
	goto s
ag:
	if l2 == 0 {
		goto v
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aY {
		aL = l2
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aY + 1
	aL = l2
	goto k
af:
	dn = m.G5
	if l2 == dn {
		goto as
	}
	aT = 286
	if l2 == 0 {
		c = l1
		d = aT
		goto a
	}
	do = m.G1
	dp = m.G16
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	m.Env.PyErr_SetString(m, dq, do+68759)
	a = m.M
	c = l1
	d = aT
	goto a
as:
	aU = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[61])))
	at = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[62])))
	ds = *(*int32)(unsafe.Add(a, uint32(at)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dr, at, ds)
	a = m.M
	if L == 0 {
		goto at
	}
	aV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aV {
		i = L
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aV + 1
	i = L
	goto l
at:
	aW = m.Env.PyErr_Occurred(m)
	a = m.M
	if aW == 0 {
		goto x
	}
	dt = m.G20
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_GivenExceptionMatches(m, aW, du)
	a = m.M
	if dv != 0 {
		goto au
	}
	c = l1
	d = 287
	goto a
x:
	aX = Fn8169(m, at)
	a = m.M
	if aX != 0 {
		i = aX
		goto l
	}
	c = l1
	d = 287
	goto a
au:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
ap:
	dz = m.Env.PyObject_GetAttr(m, i, aZ)
	a = m.M
	j = dz
	goto aq
ar:
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		goto y
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	dA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dB = m.G32
	if dA == dB {
		goto av
	}
	N = j
	a8 = b + 4
	a9 = -2147483648
	B = 0
aw:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	h = Fn8159(m, N, a8, a9, aw)
	a = m.M
	if B == aw {
		goto m
	}
	ba = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ba {
		goto m
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bb
	if bb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
m:
	bc = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bc {
		goto z
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bd
	if bd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
z:
	C = 287
	if h == 0 {
		c = l1
		d = C
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < be {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = be + 1
ax:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bf
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	g = m.Env.PyObject_VectorcallMethod(m, dD, b, int32(-2147483647), bf)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bg {
		goto n
	}
	ax = bg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
	if ax != 0 {
		bi = ax
		goto ay
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bh {
		goto n
	}
	bi = bh
ay:
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bj
	if bj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	if g == 0 {
		c = l1
		d = C
		goto a
	}
	bk = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[61])))
	ay = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[66])))
	dF = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, dE, ay, dF)
	a = m.M
	if O == 0 {
		goto az
	}
	bl = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bl {
		z = O
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bl + 1
	z = O
A:
	dJ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dK = m.Env.PyObject_SetItem(m, z, dJ, g)
	a = m.M
	if dK < 0 {
		Q = z
		goto B
	}
	bo = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bo {
		goto C
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bp
	if bp != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
C:
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bq {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bq + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = g
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < br {
		goto D
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bs
	if bs != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	bt = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[61])))
	az = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[67])))
	dM = *(*int32)(unsafe.Add(a, uint32(az)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, dL, az, dM)
	a = m.M
	if P == 0 {
		goto aB
	}
	bu = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bu {
		e = P
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bu + 1
	e = P
E:
	D = 288
	f = m.Env.PyDict_New(m)
	a = m.M
	if f != 0 {
		goto aC
	}
	c5 = e
	c6 = D
	c7 = 0
	goto u
av:
	au = *(*int32)(unsafe.Add(a, uint32(j)+8))
	av = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a4 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a4 + 1
aD:
	a5 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a5 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a5 + 1
aE:
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a6 {
		goto F
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a7
	if a7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	N = au
	a8 = b
	a9 = 1
	B = av
	goto aw
aB:
	bz = m.Env.PyErr_Occurred(m)
	a = m.M
	if bz == 0 {
		goto G
	}
	dN = m.G20
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_GivenExceptionMatches(m, bz, dO)
	a = m.M
	if dP != 0 {
		goto aF
	}
	c = l1
	d = 288
	goto a
B:
	bv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bv {
		goto H
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bw
	if bw != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	if Q == 0 {
		c = l1
		d = C
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bx {
		c = l1
		d = C
		goto a
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = by
	if by != 0 {
		c = l1
		d = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	c = l1
	d = C
	goto a
az:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto aG
	}
	dG = m.G20
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_GivenExceptionMatches(m, bm, dH)
	a = m.M
	if dI == 0 {
		goto aH
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aG:
	bn = Fn8169(m, ay)
	a = m.M
	if bn != 0 {
		z = bn
		goto A
	}
aH:
	Q = 0
	goto B
G:
	bA = Fn8169(m, az)
	a = m.M
	if bA != 0 {
		e = bA
		goto E
	}
	c = l1
	d = 288
	goto a
aF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
aC:
	R = 0
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[68])))
	dS = *(*int32)(unsafe.Add(a, uint32(t)+16))
	dT = m.Env.PyDict_SetItem(m, f, dR, dS)
	a = m.M
	if dT < R {
		ab = R
		goto e
	}
	bB = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[61])))
	aA = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[69])))
	dV = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, dU, aA, dV)
	a = m.M
	if S == 0 {
		goto aI
	}
	bC = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bC {
		k = S
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bC + 1
	k = S
I:
	dZ = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[70])))
	d0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(d0)+72))
	if bG == 0 {
		goto aJ
	}
	d1 = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, k, bF)
	a = m.M
	l = d1
aK:
	if l == 0 {
		ag = e
		ah = R
		ai = D
		aj = k
		ak = f
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bH {
		goto J
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bI
	if bI != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
J:
	d3 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d4 = m.G32
	if d3 == d4 {
		goto aL
	}
	E = 0
	bN = b + 4
	bO = -2147483648
	T = l
aM:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	F = Fn8159(m, T, bN, bO, aD)
	a = m.M
	if E == aD {
		goto o
	}
	bP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bP {
		goto o
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bQ
	if bQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
o:
	bR = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bR {
		goto K
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bS
	if bS != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
K:
	if F == 0 {
		goto d
	}
	bT = 0
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[71])))
	d7 = m.Env.PyDict_SetItem(m, f, d6, F)
	a = m.M
	if bT <= d7 {
		goto aN
	}
	aa = e
	al = 0
	am = D
	an = bT
	ao = f
	K = F
	goto h
aO:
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
	eh = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ei = m.G32
	if eh == ei {
		goto aP
	}
	G = 0
	V = o
	b8 = b + 4
	b9 = -2147483648
aQ:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	H = Fn8159(m, V, b8, b9, aH)
	a = m.M
	if G == aH {
		goto p
	}
	ca = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ca {
		goto p
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cb
	if cb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
p:
	cc = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cc {
		goto M
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cd
	if cd != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
M:
	if H == 0 {
		goto d
	}
	ce = 0
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[72])))
	el = m.Env.PyDict_SetItem(m, f, ek, H)
	a = m.M
	if ce <= el {
		goto aR
	}
	aa = e
	al = 0
	am = D
	an = ce
	ao = f
	K = H
	goto h
e:
	ag = e
	ah = ab
	ai = D
	aj = 0
	ak = f
	goto c
aI:
	bD = m.Env.PyErr_Occurred(m)
	a = m.M
	if bD == 0 {
		goto aS
	}
	dW = m.G20
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = m.Env.PyErr_GivenExceptionMatches(m, bD, dX)
	a = m.M
	if dY == 0 {
		ab = R
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	bE = Fn8169(m, aA)
	a = m.M
	if bE == 0 {
		ab = R
		goto e
	}
	k = bE
	goto I
aJ:
	d2 = m.Env.PyObject_GetAttr(m, k, bF)
	a = m.M
	l = d2
	goto aK
aL:
	aB = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bJ {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bJ + 1
aT:
	bK = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bK {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bK + 1
aU:
	bL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bL {
		goto N
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bM
	if bM != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	E = aC
	bN = b
	bO = 1
	T = aB
	goto aM
aN:
	bU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bU {
		goto O
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bV
	if bV != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
O:
	bW = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[61])))
	aE = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[73])))
	d9 = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, d8, aE, d9)
	a = m.M
	if U == 0 {
		goto aV
	}
	bX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bX {
		n = U
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bX + 1
	n = U
P:
	ed = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[70])))
	ee = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(ee)+72))
	if b1 == 0 {
		goto aW
	}
	ef = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, n, b0)
	a = m.M
	o = ef
aX:
	if o != 0 {
		goto aO
	}
	ab = n
	goto e
aV:
	bY = m.Env.PyErr_Occurred(m)
	a = m.M
	if bY == 0 {
		goto aY
	}
	ea = m.G20
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_GivenExceptionMatches(m, bY, eb)
	a = m.M
	if ec == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	bZ = Fn8169(m, aE)
	a = m.M
	if bZ == 0 {
		goto d
	}
	n = bZ
	goto P
aW:
	eg = m.Env.PyObject_GetAttr(m, n, b0)
	a = m.M
	o = eg
	goto aX
aP:
	aF = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(o)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < b4 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = b4 + 1
aZ:
	b5 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < b5 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = b5 + 1
a0:
	b6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b6 {
		goto Q
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b7
	if b7 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Q:
	G = aG
	V = aF
	b8 = b
	b9 = 1
	goto aQ
aR:
	cf = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cf {
		goto R
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cg
	if cg != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
R:
	em = *(*int32)(unsafe.Add(a, uint32(e)+4))
	en = m.G32
	if em == en {
		goto a1
	}
	W = e
	cl = b | 4
	cm = -2147483644
	aK = 0
a2:
	eo = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eo
	*(*int32)(unsafe.Add(a, uint32(b))) = aK
	ep = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	er = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = er
	ac = Fn8159(m, W, cl, cm, 0)
	a = m.M
	Fn8127(m, aK)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cn {
		goto S
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = co
	if co != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
S:
	cp = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cp {
		goto T
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cq
	if cq != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
T:
	if ac != 0 {
		goto a3
	}
	c = l1
	d = 288
	goto a
a1:
	aI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ch {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ch + 1
a4:
	ci = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ci {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = ci + 1
a5:
	cj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cj {
		goto U
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ck
	if ck != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
U:
	W = aI
	cl = b
	cm = 5
	aK = aJ
	goto a2
a3:
	cr = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cr {
		goto V
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cs
	if cs != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
V:
	es = *(*int32)(unsafe.Add(a, uint32(t)+20))
	ct = Fn8395(m, l0, es, b+44)
	a = m.M
	if ct == 1 {
		goto a6
	}
	if ct != 0 {
		goto v
	}
	et = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aL = et
	goto k
a6:
	Fn8187(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto r
ao:
	cx = m.Env.PyErr_Occurred(m)
	a = m.M
	if cx == 0 {
		goto W
	}
	ew = m.G20
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_GivenExceptionMatches(m, cx, ex)
	a = m.M
	if ey != 0 {
		goto a7
	}
	c = l1
	d = 292
	goto a
W:
	cy = Fn8169(m, aM)
	a = m.M
	if cy != 0 {
		q = cy
		goto j
	}
	c = l1
	d = 292
	goto a
a7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
a8:
	cL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cL {
		goto X
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cM
	if cM != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
X:
	eP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn8384(m, A, eP, eQ, eR)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eT = *(*int32)(unsafe.Add(a, uint32(b)+36))
	eU = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn8194(m, A, eS, eT, eU)
	a = m.M
	c = A
	d = 290
	goto a
al:
	eE = m.Env.PyObject_GetAttr(m, u, cz)
	a = m.M
	p = eE
	goto am
an:
	cB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cB {
		goto Y
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cC
	if cC != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Y:
	eF = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eG = m.G32
	if eF == eG {
		goto a9
	}
	cH = b + 4
	Y = p
	aP = 0
	cI = -2147483646
ba:
	*(*int32)(unsafe.Add(a, uint32(b))) = aP
	eH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eI
	ae = Fn8159(m, Y, cH, cI, 0)
	a = m.M
	Fn8127(m, aP)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cJ {
		goto Z
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cK
	if cK != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
Z:
	if ae != 0 {
		goto a8
	}
	aQ = 0
	goto w
a9:
	aN = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cD {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cD + 1
bb:
	cE = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cE {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cE + 1
bc:
	cF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cF {
		goto aa
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cG
	if cG != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aa:
	cH = b
	Y = aN
	aP = aO
	cI = 3
	goto ba
ai:
	eY = m.Env.PyObject_GetAttr(m, q, cN)
	a = m.M
	r = eY
	goto aj
ak:
	cP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cP {
		goto ab
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cQ
	if cQ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ab:
	eZ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	e0 = m.G32
	if eZ == e0 {
		goto bd
	}
	J = 0
	Z = r
	cV = -2147483646
	cW = b + 4
be:
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	e1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e2
	cX = 0
	af = Fn8159(m, Z, cW, cV, cX)
	a = m.M
	if J == cX {
		goto q
	}
	cY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cY {
		goto q
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cZ
	if cZ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
q:
	c0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c0 {
		goto ac
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c1
	if c1 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ac:
	if af != 0 {
		goto bf
	}
	c = l1
	d = 292
	goto a
bd:
	aR = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cR {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = cR + 1
bg:
	cS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cS {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cS + 1
bh:
	cT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cT {
		goto ad
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cU
	if cU != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ad:
	J = aS
	Z = aR
	cV = 3
	cW = b
	goto be
bf:
	c2 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < c2 {
		goto ae
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = c3
	if c3 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ae:
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e3
	goto f
}
func Fn8460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dH, b, bj, dI, ac, bk, aJ, bl, aK, bm, dJ, dK, aL, bn, aM, bo int32
	var ad, dL, dM, dN, dO, dP, bp, aN, aO, bq, dQ, br, bs, aP, K, L int32
	var dR, dS, dT, dU, bt, T, l, bu, bv, bw, dV, dW, bx, by, ae, bz int32
	var dX, bA, aQ, bB, d, aR, bC, af, ag, ah, h, c, p, o, dY, dZ int32
	var bD, d0, aS, bE, aT, bF, aU, bG, aV, bH, bI, d1, d2, d3, bJ, bK int32
	var bL, bM, e, x, bN, bO, bP, d4, aW, d5, U, bQ, bR, d6, d7, d8 int32
	var bS, q, d9, bT, ea, bU, eb, ec, y, bV, bW, bX, bY, bZ, b0, N int32
	var V, g, b1, ed, b2, aX, ee, b3, ef, eg, i, eh, b4, ei, ej, ek int32
	var b5, el, em, b6, en, b7, b8, b9, z, ca, cb, eo, ep, aY, aZ, cc int32
	var cd, eq, ai, aj, W, a0, a1, v, er, a2, A, es, ce, a3, cf, a4 int32
	var cg, et, B, C, D, ch, ci, cj, ck, eu, ev, ew, ex, E, ey, cl int32
	var ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, ak, cm, cn, co, cp, cq int32
	var cr, cs, ct, cu, cv, cw, cx, cy, cz, O, cA, cB, cC, cD, a5, j int32
	var k, al, eJ, r, cE, cF, F, cG, cH, cI, eK, cJ, eL, cK, eM, eN int32
	var f, eO, eP, eQ, eR, cL, cM, G, cN, cO, X, eS, a6, cP, cQ, cR int32
	var cS, cT, cU, cV, cW, cX, cY, a7, cZ, c0, c1, c2, c3, w, c4, eT int32
	var eU, eV, c5, eW, eX, Y, c6, c7, c8, c9, da, db, dc, am, an, dd int32
	var de, H, df, dg, P, Q, R, a8, a9, ao, ap, aq, ar, as, at, I int32
	var J, au, S, av, aw, ax, dh, di, dj, dk, dl, dm, ba, bb, dn, bc int32
	var ay, do, dp, az, dq, dr, ds, bd, be, aA, bf, bg, eY, aB, bh, bi int32
	var aC, aD, dt, s, n, t, u, du, dv, dw, dx, aE, dy, dz, aF, dA int32
	var dB, Z, aG, eZ, e0, e1, aH, dC, dD, aI, dE, dF, dG, aa, ab int32
	var e2 int64
	_, _, _ = dN, ek, e1
	dH = m.G0
	b = dH - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	bj = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dI
	e2 = *(*int64)(unsafe.Add(a, uint32(bj)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e2
	if l3 == 0 {
		goto K
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ac < 0 {
		goto d
	}
	if ac == 0 {
		goto K
	}
	bk = l1 + l2<<2
	switch l2 {
	case 0:
		goto ao
	case 1:
		goto L
	case 2:
		goto ap
	default:
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ad + 14795
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ad + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad + 29282
	dL = m.G16
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_Format(m, dM, ad+107209, b+16)
	a = m.M
e:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aI == 0 {
		goto l
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dE {
		goto l
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dF
	if dF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
l:
	dG = m.G1
	Fn8166(m, dG+14779, 417, dG+1010)
	a = m.M
	aa = b
	ab = 0
f:
	m.G0 = aa + 112
	return ab
d:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aH == 0 {
		goto e
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dC {
		goto e
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dD
	if dD != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aG + 14795
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aG + 29282
	eZ = m.G16
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_Format(m, e0, aG+107209, b+48)
	a = m.M
	goto d
ar:
	Z = K + 2
	goto a
as:
	Z = K + 3
	goto a
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+92))
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bv {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bv + 1
at:
	bw = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dV = m.G11
	if bw == dV {
		goto au
	}
	dW = m.G13
	if bw != dW {
		goto av
	}
au:
	bx = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bx {
		by = 0
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bx + 1
	by = 0
aw:
	bB = 0
	d = T
	aR = by
ax:
	bC = 0
	af = bB
	ag = bC
	ah = l
	h = bC
m:
	c = ah
	p = af
	o = ag
n:
	if aR != 0 {
		goto ay
	}
	dY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dZ = m.G11
	bD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dY != dZ {
		goto az
	}
	if bD <= p {
		goto h
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(d0+p<<2)))
	bE = *(*int32)(unsafe.Add(a, uint32(aS)))
	if bE < 1073741824 {
		aU = aS
		bG = bE
		goto M
	}
	aV = aS
N:
	e = aV
	x = p + 1
aA:
	if o == 0 {
		goto o
	}
	bN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bN {
		goto o
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bO
	if bO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	bP = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[61])))
	aW = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[77])))
	d5 = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, d4, aW, d5)
	a = m.M
	if U == 0 {
		goto aB
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bQ {
		q = U
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bQ + 1
	q = U
O:
	d9 = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[78])))
	ea = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(ea)+72))
	if bU == 0 {
		goto aC
	}
	eb = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, q, bT)
	a = m.M
	y = eb
aD:
	bV = 421
	if y != 0 {
		goto aE
	}
	P = 0
	Q = q
	R = bV
b:
	I = P
	J = Q
	au = e
	S = d
	av = c
	aw = R
	ax = h
p:
	dh = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dh {
		goto P
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = di
	if di != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
P:
	if J == 0 {
		goto q
	}
	dj = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dj {
		goto q
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dk
	if dk != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
q:
	if I == 0 {
		goto r
	}
	dl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dl {
		goto r
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dm
	if dm != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
r:
	ba = au
	bb = av
	dn = aw
	bc = ax
aF:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ay == 0 {
		goto s
	}
	do = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < do {
		goto s
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dp
	if dp != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
s:
	az = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if az == 0 {
		goto t
	}
	dq = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dq {
		goto t
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dr
	if dr != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
t:
	ds = m.G1
	Fn8166(m, ds+14779, dn, ds+1010)
	a = m.M
	bd = 0
	if bb == bd {
		s = ba
		n = b
		t = bd
		u = bc
		goto c
	}
	be = ba
	aA = bb
	bf = bd
	bg = bc
Q:
	eY = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = be
	bh = eY
	bi = aA
	aC = bf
	aD = bg
aG:
	if 1073741823 < bh {
		s = aB
		n = b
		t = aC
		u = aD
		goto c
	}
	dt = bh + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = dt
	if dt != 0 {
		s = aB
		n = b
		t = aC
		u = aD
		goto c
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	s = aB
	n = b
	t = aC
	u = aD
c:
	if s == 0 {
		goto u
	}
	du = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < du {
		goto u
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dv
	if dv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	if u == 0 {
		goto v
	}
	dw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dw {
		goto v
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dx
	if dx != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	aE = *(*int32)(unsafe.Add(a, uint32(n)+88))
	if aE == 0 {
		goto w
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dy {
		goto w
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dz
	if dz != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
w:
	aF = *(*int32)(unsafe.Add(a, uint32(n)+92))
	if aF == 0 {
		aa = n
		ab = t
		goto f
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dA {
		aa = n
		ab = t
		goto f
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dB
	if dB != 0 {
		aa = n
		ab = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	aa = n
	ab = t
	goto f
R:
	bp = (2 - l2) & 3
	if bp == 0 {
		aP = l2
		goto aH
	}
	aN = l2
	aO = b + 88 + l2<<2
	bq = bp
aI:
	dQ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if dQ == 0 {
		Z = aN
		goto a
	}
	br = aN + 1
	bs = bq + -1
	if bs != 0 {
		aN = br
		aO = aO + 4
		bq = bs
		goto aI
	}
	aP = br
aH:
	if uint32(l2+1) < 3 {
		goto g
	}
	K = aP
	L = b + 88 + aP<<2
aJ:
	dR = *(*int32)(unsafe.Add(a, uint32(L)))
	if dR == 0 {
		Z = K
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if dS != 0 {
		goto aK
	}
	Z = K + 1
	goto a
ao:
	dO = m.G1
	dP = Fn8371(m, l3, bk, b+72, b+88, l2, ac, dO+14795)
	a = m.M
	if dP < 0 {
		goto d
	}
	goto R
K:
	if l2 != 2 {
		goto aq
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bn {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bn + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bo {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bo + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aM
	goto g
L:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bm {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bm + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aK
	dJ = m.G1
	dK = Fn8371(m, l3, bk, b+72, b+88, l2, ac, dJ+14795)
	a = m.M
	if dK < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto R
ap:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bl {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bl + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aJ
	goto L
aK:
	dT = *(*int32)(unsafe.Add(a, uint32(L+8)))
	if dT == 0 {
		goto ar
	}
	dU = *(*int32)(unsafe.Add(a, uint32(L+12)))
	if dU == 0 {
		goto as
	}
	bt = K + 4
	if bt != 2 {
		K = bt
		L = L + 16
		goto aJ
	}
	goto g
i:
	I = 0
	J = ao
	au = ap
	S = aq
	av = ar
	aw = as
	ax = at
	goto p
av:
	ae = m.Env.PyObject_GetIter(m, T)
	a = m.M
	if ae == 0 {
		bz = 0
		ba = bz
		bb = l
		dn = 420
		bc = bz
		goto aF
	}
	dX = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dX)+112))
	if bA != 0 {
		bB = -1
		d = ae
		aR = bA
		goto ax
	}
	aQ = 0
	ao = aQ
	ap = aQ
	aq = ae
	ar = l
	as = 420
	at = aQ
	goto i
x:
	ao = a8
	ap = e
	aq = d
	ar = c
	as = a9
	at = h
	goto i
S:
	a8 = 0
	a9 = 421
	goto x
j:
	if H == 0 {
		goto y
	}
	df = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < df {
		goto y
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dg
	if dg != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
y:
	I = g
	J = O
	au = e
	S = d
	av = c
	aw = N
	ax = h
	goto p
T:
	dd = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dd {
		H = am
		goto j
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = de
	if de != 0 {
		H = am
		goto j
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	H = am
	goto j
aP:
	am = r
	an = F
	goto T
z:
	goto aP
U:
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
	af = x
	ag = e
	ah = dc
	h = da
	goto m
V:
	cC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cC {
		goto W
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cD
	if cD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
W:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a5
	j = a5
	k = a5
	al = b + 100
A:
	*(*int32)(unsafe.Add(a, uint32(al))) = 0
	eJ = Fn8446(m, O, cA, b+108, b+100, b+104, cB)
	a = m.M
	switch eJ + 1 {
	case 0:
		goto aQ
	case 1:
		goto aR
	default:
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if j == 0 {
		goto B
	}
	cE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cE {
		goto B
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cF
	if cF != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	F = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if k == 0 {
		goto C
	}
	cG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cG {
		goto C
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cH
	if cH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cI
	eK = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[79])))
	eL = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(eL)+72))
	if cK == cI {
		goto aS
	}
	eM = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, F, cJ)
	a = m.M
	f = eM
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	if f == 0 {
		goto z
	}
	eO = m.G26
	if f == eO {
		goto X
	}
	eP = m.G14
	if f == eP {
		goto X
	}
	eQ = m.G5
	if f != eQ {
		goto aU
	}
X:
	eR = m.G26
	cM = base.B2i32(f == eR)
aV:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if cM != 0 {
		goto aW
	}
	if 1073741823 < G {
		goto Y
	}
	cN = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cN
	if cN != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	cO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cO {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = cO + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = r
	X = r
aY:
	eS = m.Env.PyDict_SetItem(m, g, X, r)
	a = m.M
	if eS != 0 {
		goto z
	}
	a6 = b + 104
	cP = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cP {
		j = r
		k = F
		al = a6
		goto A
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cQ
	if cQ != 0 {
		j = r
		k = F
		al = a6
		goto A
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	j = r
	k = F
	al = a6
	goto A
Z:
	O = z
	cA = 0
	cB = 0
	goto V
aZ:
	Fn8384(m, v, C, B, D)
	a = m.M
	a8 = 0
	a9 = 428
	goto x
a0:
	da = h
	db = D
	dc = E
	goto U
h:
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bJ {
		goto aa
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bK
	if bK != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aa:
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if bL <= 1073741823 {
		goto a1
	}
	s = o
	n = b
	t = c
	u = h
	goto c
ay:
	bH = m.T0[aR].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if bH != 0 {
		e = bH
		x = p
		goto aA
	}
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI == 0 {
		goto h
	}
	d1 = m.G15
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = Fn8200(m, bI, d2)
	a = m.M
	if d3 != 0 {
		goto a2
	}
	ao = 0
	ap = o
	aq = d
	ar = c
	as = 420
	at = h
	goto i
M:
	*(*int32)(unsafe.Add(a, uint32(aU))) = bG + 1
	aV = aU
	goto N
az:
	if bD <= p {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d+16+p<<2)))
	bF = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bF {
		aV = aT
		goto N
	}
	aU = aT
	bG = bF
	goto M
a2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
a1:
	bM = bL + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bM
	aB = o
	bh = bM
	bi = c
	aC = c
	aD = h
	goto aG
aB:
	bR = m.Env.PyErr_Occurred(m)
	a = m.M
	if bR == 0 {
		goto a3
	}
	d6 = m.G20
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_GivenExceptionMatches(m, bR, d7)
	a = m.M
	if d8 == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	bS = Fn8169(m, aW)
	a = m.M
	if bS == 0 {
		goto S
	}
	q = bS
	goto O
aC:
	ec = m.Env.PyObject_GetAttr(m, q, bT)
	a = m.M
	y = ec
	goto aD
aE:
	bW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bW {
		goto ab
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bX
	if bX != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ab:
	bY = m.Env.PyObject_IsInstance(m, c, y)
	a = m.M
	if bY == -1 {
		P = y
		Q = 0
		R = bV
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bZ {
		goto ac
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b0
	if b0 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ac:
	if bY == 0 {
		goto a4
	}
	N = 422
	V = 0
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == V {
		a8 = V
		a9 = N
		goto x
	}
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b1
	ed = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[80])))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(ee)+72))
	if b3 == b1 {
		goto a5
	}
	ef = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, aX, b2)
	a = m.M
	i = ef
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	if i == 0 {
		P = g
		Q = V
		R = N
		goto b
	}
	eh = m.G5
	if i != eh {
		goto a7
	}
	b4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b4 + 21364
	ei = m.G4
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_Format(m, ej, b4+107469, b)
	a = m.M
	P = g
	Q = V
	R = N
	goto b
a4:
	v = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(v)+92))
	a2 = er
a8:
	A = *(*int32)(unsafe.Add(a, uint32(a2)))
	if A == 0 {
		goto a9
	}
	es = m.G5
	if A != es {
		goto ba
	}
a9:
	ce = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if ce != 0 {
		a2 = ce
		goto a8
	}
	a3 = 0
	B = a3
	C = a3
	D = a3
bb:
	ch = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+52))
	cj = *(*int32)(unsafe.Add(a, uint32(ch)+56))
	if cj == 0 {
		goto ad
	}
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	if ck == 0 {
		goto ad
	}
	eu = m.T0[ck].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	E = eu
ae:
	if E != 0 {
		goto bc
	}
	ey = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn8127(m, ey)
	a = m.M
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cl
	ez = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn8127(m, ez)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cl
	eA = m.G21
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = Fn8383(m, v, eB)
	a = m.M
	if eC != 0 {
		goto af
	}
	eD = m.G19
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = Fn8383(m, v, eE)
	a = m.M
	if eF != 0 {
		goto af
	}
	eG = m.G16
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = Fn8383(m, v, eH)
	a = m.M
	if eI == 0 {
		goto aZ
	}
af:
	ak = *(*int32)(unsafe.Add(a, uint32(v)+88))
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(v)+88)) = cm
	if ak == cm {
		goto D
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cn {
		goto D
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = co
	if co != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
D:
	cp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cp {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cp + 1
bd:
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cq {
		goto ag
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cr
	if cr != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ag:
	Fn8384(m, v, C, B, D)
	a = m.M
	be = e
	aA = c
	bf = l
	bg = h
	goto Q
a5:
	eg = m.Env.PyObject_GetAttr(m, aX, b2)
	a = m.M
	i = eg
	goto a6
a7:
	b5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	el = m.G9
	em = m.G1
	if b5 == el {
		goto be
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[81])))
	en = m.G10
	if b5 != en {
		goto bf
	}
be:
	b7 = m.Env.PyDict_Size(m, i)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if b8 <= 1073741823 {
		goto bg
	}
	W = i
	a0 = b7
	a1 = 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	if W == 0 {
		P = g
		Q = V
		R = N
		goto b
	}
	O = W
	cA = a0
	cB = a1
	goto V
bf:
	if b6 == 0 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	z = m.Env.PyObject_VectorcallMethod(m, b6, b+72, int32(-2147483647), int32(0))
	a = m.M
	if z != 0 {
		goto bi
	}
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ca
	P = g
	Q = ca
	R = N
	goto b
bg:
	b9 = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = b8 + b9
	W = i
	a0 = b7
	a1 = b9
	goto ah
k:
	W = ai
	a0 = aj
	a1 = 0
	goto ah
bh:
	eq = m.Env.PyObject_GetIter(m, i)
	a = m.M
	ai = eq
	aj = 0
	goto k
bi:
	cb = *(*int32)(unsafe.Add(a, uint32(z)+4))
	eo = m.G13
	if cb == eo {
		goto Z
	}
	ep = m.G11
	if cb == ep {
		goto Z
	}
	aY = m.Env.PyObject_GetIter(m, z)
	a = m.M
	aZ = 0
	cc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cc {
		ai = aY
		aj = aZ
		goto k
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cd
	if cd != 0 {
		ai = aY
		aj = aZ
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	ai = aY
	aj = aZ
	goto k
ba:
	cf = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cf {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cf + 1
bj:
	a4 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < cg {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = cg + 1
bk:
	et = m.Env.PyException_GetTraceback(m, A)
	a = m.M
	B = A
	C = a4
	D = et
	goto bb
ad:
	if ci == 0 {
		goto bl
	}
	ev = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	if ev != 0 {
		ew = Fn8461(m, c, e)
		a = m.M
		E = ew
		goto ae
	}
bl:
	ex = Fn8462(m, c, e)
	a = m.M
	E = ex
	goto ae
bc:
	cs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cs {
		goto ai
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ct
	if ct != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ai:
	if C == 0 {
		goto E
	}
	cu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cu {
		goto E
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cv
	if cv != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
E:
	if B == 0 {
		goto F
	}
	cw = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cw {
		goto F
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cx
	if cx != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
F:
	if D == 0 {
		c = E
		p = x
		o = e
		goto n
	}
	cy = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cy {
		c = E
		p = x
		o = e
		goto n
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cz
	if cz != 0 {
		c = E
		p = x
		o = e
		goto n
	}
	goto a0
bm:
	eT = *(*int32)(unsafe.Add(a, uint32(w)+4))
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(eT)+87)))
	if eU&16 == 0 {
		goto aj
	}
	eV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(eV)+72))
	if c5 == 0 {
		goto aj
	}
	eW = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, c, w)
	a = m.M
	Y = eW
bn:
	if Y != 0 {
		goto bo
	}
	I = w
	J = a7
	au = e
	S = d
	av = c
	aw = c3
	ax = g
	goto p
ak:
	ao = a7
	ap = e
	aq = d
	ar = c
	as = c4
	at = g
	goto i
bp:
	if cZ != 0 {
		goto bq
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c0 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = c0 + 1
br:
	c1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c1 {
		goto al
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c2
	if c2 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
al:
	if c != 0 {
		be = e
		aA = c
		bf = l
		bg = g
		goto Q
	}
	s = e
	n = b
	t = l
	u = g
	goto c
aQ:
	if k == 0 {
		H = j
		goto j
	}
	am = j
	an = k
	goto T
aR:
	cR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cR {
		goto am
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cS
	if cS != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
am:
	if k == 0 {
		goto G
	}
	cT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cT {
		goto G
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cU
	if cU != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	if j == 0 {
		goto H
	}
	cV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cV {
		goto H
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cW
	if cW != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	if h == 0 {
		goto I
	}
	cX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cX {
		goto I
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cY
	if cY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	a7 = 0
	cZ = m.Env.PyDict_Contains(m, g, e)
	a = m.M
	if a7 <= cZ {
		goto bp
	}
	c4 = 423
	goto ak
aS:
	eN = m.Env.PyObject_GetAttr(m, F, cJ)
	a = m.M
	f = eN
	goto aT
aU:
	cL = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if cL < 0 {
		goto z
	}
	cM = cL
	goto aV
aW:
	if G < 1073741824 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	X = f
	goto aY
bs:
	*(*int32)(unsafe.Add(a, uint32(f))) = G + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	if G == 1073741823 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto J
bq:
	c3 = 425
	w = Fn8403(m, g, e)
	a = m.M
	if w != 0 {
		goto bm
	}
	c4 = c3
	goto ak
aj:
	eX = m.Env.PyObject_GetAttr(m, c, w)
	a = m.M
	Y = eX
	goto bn
bo:
	c6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c6 {
		goto an
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c7
	if c7 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
an:
	c8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c8 {
		af = x
		ag = e
		ah = Y
		h = g
		goto m
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c9
	if c9 != 0 {
		af = x
		ag = e
		ah = Y
		h = g
		goto m
	}
	da = g
	db = c
	dc = Y
	goto U
}
func Fn8754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dM = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dM
	dF = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[84])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 10572
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 29282
	dW = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto ar
	}
	bw = D + 7868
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
	dZ = m.Env.PyErr_Format(m, dY, D+107209, b)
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
	Fn8638(m, dE+10562, 73, dE+1614)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ay + 10572
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ay + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ay + 29282
	fa = m.G16
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = m.Env.PyErr_Format(m, fb, ay+107209, b+80)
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
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[85])))
	bB = Fn8745(m, aQ, d1)
	a = m.M
	if bA <= bB {
		goto ax
	}
	ar = 87
	as = g
	at = h
q:
	dj = m.G1
	Fn8638(m, dj+10562, ar, dj+1614)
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
	dO = Fn8739(m, l3, l1+l2<<2, b+112, b+144, l2, aF, dN+10572)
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
	bw = D + 8549
	goto as
at:
	bx = 3
	goto au
ax:
	if bB == 0 {
		goto aL
	}
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[86])))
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
	Fn8638(m, di+10562, da, di+1614)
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
	Fn8638(m, c2+10562, ap, c2+1614)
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
	bP = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[87])))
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
	z = Fn8756(m, i, p)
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
	cl = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[85])))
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
	cu = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[85])))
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
	cA = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[88])))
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
	cM = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[85])))
	if cL == 0 {
		goto a1
	}
	cN = Fn8757(m, f, cM)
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
	Fn8638(m, cR+10562, K, cR+1614)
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
	ai = Fn8755(m, g, w, 1)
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
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[86])))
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
	aj = Fn8755(m, h, y, 1)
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
	e6 = Fn8637(m)
	a = m.M
	if e6 != 0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cS
	cV = m.G1
	if o != 0 {
		goto bc
	}
	cW = 29282
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cV + cW
	e7 = m.G34
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = m.Env.PyErr_Format(m, e8, cV+56032, b+64)
	a = m.M
bb:
	if o != 0 {
		cY = o
		goto S
	}
	cX = m.G1
	Fn8638(m, cX+10562, 94, cX+1614)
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
	eo = m.Env.PyErr_Format(m, en, el+107293, b+32)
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
	b7 = 29282
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b6 + b7
	ep = m.G34
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_Format(m, eq, b6+56032, b+48)
	a = m.M
	a5 = e
	a6 = b5
	a7 = aV
	goto D
bi:
	b7 = 107829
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
	eu = Fn8632(m, et, 2)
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
	co = Fn8746(m, ez)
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
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[87])))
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
	cx = Fn8746(m, eK)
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
	cO = Fn8757(m, i, cM)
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
	e4 = Fn8741(m, f)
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
	cW = 107829
	goto bd
}
func Fn9215(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn8914(m, df+94455, 1090, df+1770)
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
	di = Fn9075(m, l3, l1+l2<<2, b+32, h, b+28, aK, am, dh+95317, 1)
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
	aO = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[95])))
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
	Fn8914(m, cX+94455, u, cX+1770)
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
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[94])))
	Q = Fn9207(m, b+44, fe)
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
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[96])))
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
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[97])))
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
	br = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[95])))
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
	aS = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[89])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 95317
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab + 107829
	do = m.G16
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_Format(m, dp, ab+107209, b)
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
	aU = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[90])))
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
	dz = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[91])))
	dA = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[92])))
	n = Fn9081(m, w, dz, dA)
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
	Fn8914(m, a3+94455, 1094, a3+1770)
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
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[93])))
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
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[98])))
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
		dQ = Fn9106(m, e, t)
		a = m.M
		ae = dQ
		goto M
	}
aO:
	dR = Fn9107(m, e, t)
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
	bb = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[99])))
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
	Fn8914(m, cz+94455, cx, cz+1770)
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
	e8 = m.Env.Py_EnterRecursiveCall(m, e7+14230)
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
	m.Env.PyErr_SetString(m, fc, fa+53462)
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
	bD = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[100])))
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
	bt = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[101])))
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
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[96])))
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
	bF = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[102])))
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
	eA = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[103])))
	ar = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[104])))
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
	bU = Fn8912(m, ar)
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
	bY = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[95])))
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
	b0 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[101])))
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
	e1 = m.Env.Py_EnterRecursiveCall(m, e0+14230)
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
	m.Env.PyErr_SetString(m, e5, e3+53462)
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
	R = Fn8902(m, fg, b+36, -2147483647)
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
	Fn8947(m, R, H, H, H)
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
func Fn9980(m *base.Module) int32 {
	a := m.M
	var bJ, b, ax, bK, ay, c, bL, bM, bN, az, ai, bO, aA, d, bP, bQ int32
	var bR, aB, e, bS, bT, bU, aC, f, bV, bW, bX, aD, g, bY, bZ, b0 int32
	var aE, h, b1, b2, b3, aF, i, b4, b5, b6, aG, j, b7, b8, b9, aH int32
	var k, ca, cb, cc, aI, aj, cd, aJ, l, ce, cf, cg, aK, n, ch, ci int32
	var cj, aL, o, ck, cl, cm, aM, p, cn, co, cp, aN, q, cq, cr, cs int32
	var aO, r, ct, cu, cv, aP, s, cw, cx, cy, aQ, t, cz, cA, cB, aR int32
	var u, cC, cD, cE, aS, v, cF, cG, cH, aT, w, cI, cJ, cK, aU, ak int32
	var cL, aV, x, cM, cN, cO, aW, y, cP, cQ, cR, aX, z, cS, cT, cU int32
	var aY, A, cV, cW, cX, aZ, B, cY, cZ, c0, a0, C, c1, c2, c3, a1 int32
	var D, c4, c5, c6, a2, E, c7, c8, c9, a3, F, da, db, dc, a4, G int32
	var dd, de, df, a5, H, dg, dh, di, a6, I, dj, dk, dl, a7, al, dm int32
	var a8, am, dn, a9, J, do, dp, dq, ba, K, dr, ds, dt, bb, an, du int32
	var bc, L, dv, dw, dx, bd, N, dy, dz, dA, be, O, dB, dC, dD, bf int32
	var P, dE, dF, dG, bg, Q, dH, dI, dJ, bh, R, dK, dL, dM, bi, S int32
	var dN, dO, dP, bj, T, dQ, dR, dS, bk, U, dT, dU, dV, bl, V, dW int32
	var dX, dY, bm, W, dZ, d0, d1, bn, X, d2, d3, d4, bo, Y, d5, d6 int32
	var d7, bp, Z, d8, d9, ea, bq, aa, eb, ec, ed, br, ab, ee, ef, eg int32
	var bs, ac, eh, ei, ej, bt, ad, ek, el, em, bu, ae, en, eo, ep, bv int32
	var af, eq, er, es, bw, ag, et, eu, ev, bx, ah, ew, ex, ey, by, ao int32
	var ez, eA, bz, ap, eB, eC, bA, aq, eD, eE, bB, ar, eF, eG, bC, as int32
	var eH, eI, bD, at, eJ, eK, bE, au, eL, eM, bF, av, eN, eO, bG, aw int32
	var eP, eQ, bH, bI int32
	var eR, eS, eT, eU, eV, eW int64
	bJ = m.G0
	b = bJ - 16
	m.G0 = b
	ax = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bK
	ay = m.Env.PyTuple_FromArray(m, b+4, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[106]))) = ay
	if ay == 0 {
		goto a
	}
	c = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bN
	az = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[110]))) = az
	if az == 0 {
		goto a
	}
	ai = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bO
	eR = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eR
	aA = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[113]))) = aA
	if aA == 0 {
		goto a
	}
	d = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bR
	aB = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[117]))) = aB
	if aB == 0 {
		goto a
	}
	e = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bU
	aC = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[121]))) = aC
	if aC == 0 {
		goto a
	}
	f = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bX
	aD = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[125]))) = aD
	if aD == 0 {
		goto a
	}
	g = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b0
	aE = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[129]))) = aE
	if aE == 0 {
		goto a
	}
	h = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b3
	aF = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[133]))) = aF
	if aF == 0 {
		goto a
	}
	i = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b6
	aG = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[137]))) = aG
	if aG == 0 {
		goto a
	}
	j = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b9
	aH = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[141]))) = aH
	if aH == 0 {
		goto a
	}
	k = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cc
	aI = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[145]))) = aI
	if aI == 0 {
		goto a
	}
	aj = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cd
	eS = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eS
	aJ = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[148]))) = aJ
	if aJ == 0 {
		goto a
	}
	l = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cg
	aK = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[152]))) = aK
	if aK == 0 {
		goto a
	}
	n = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cj
	aL = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[156]))) = aL
	if aL == 0 {
		goto a
	}
	o = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cm
	aM = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[160]))) = aM
	if aM == 0 {
		goto a
	}
	p = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cp
	aN = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[164]))) = aN
	if aN == 0 {
		goto a
	}
	q = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cs
	aO = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[168]))) = aO
	if aO == 0 {
		goto a
	}
	r = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cv
	aP = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[172]))) = aP
	if aP == 0 {
		goto a
	}
	s = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cy
	aQ = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[176]))) = aQ
	if aQ == 0 {
		goto a
	}
	t = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cB
	aR = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[180]))) = aR
	if aR == 0 {
		goto a
	}
	u = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cE
	aS = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[184]))) = aS
	if aS == 0 {
		goto a
	}
	v = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cH
	aT = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[187]))) = aT
	if aT == 0 {
		goto a
	}
	w = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cK
	aU = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[190]))) = aU
	if aU == 0 {
		goto a
	}
	ak = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cL
	eT = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eT
	aV = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[193]))) = aV
	if aV == 0 {
		goto a
	}
	x = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cO
	aW = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[197]))) = aW
	if aW == 0 {
		goto a
	}
	y = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cR
	aX = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[201]))) = aX
	if aX == 0 {
		goto a
	}
	z = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cU
	aY = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[205]))) = aY
	if aY == 0 {
		goto a
	}
	A = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cX
	aZ = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[209]))) = aZ
	if aZ == 0 {
		goto a
	}
	B = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c0
	a0 = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[213]))) = a0
	if a0 == 0 {
		goto a
	}
	C = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c3
	a1 = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[217]))) = a1
	if a1 == 0 {
		goto a
	}
	D = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c6
	a2 = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[221]))) = a2
	if a2 == 0 {
		goto a
	}
	E = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c9
	a3 = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[225]))) = a3
	if a3 == 0 {
		goto a
	}
	F = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = da
	db = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dc
	a4 = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[229]))) = a4
	if a4 == 0 {
		goto a
	}
	G = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = de
	df = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = df
	a5 = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[233]))) = a5
	if a5 == 0 {
		goto a
	}
	H = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = di
	a6 = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[237]))) = a6
	if a6 == 0 {
		goto a
	}
	I = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dl
	a7 = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[241]))) = a7
	if a7 == 0 {
		goto a
	}
	al = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dm
	eU = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eU
	a8 = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[244]))) = a8
	if a8 == 0 {
		goto a
	}
	am = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dn
	eV = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[246])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eV
	a9 = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[247]))) = a9
	if a9 == 0 {
		goto a
	}
	J = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dq
	ba = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[251]))) = ba
	if ba == 0 {
		goto a
	}
	K = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dt
	bb = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[255]))) = bb
	if bb == 0 {
		goto a
	}
	an = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = du
	eW = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_rotl(eW, int64(32))
	bc = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[258]))) = bc
	if bc == 0 {
		goto a
	}
	L = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dx
	bd = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[262]))) = bd
	if bd == 0 {
		goto a
	}
	N = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dA
	be = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[266]))) = be
	if be == 0 {
		goto a
	}
	O = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dD
	bf = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[270]))) = bf
	if bf == 0 {
		goto a
	}
	P = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dG
	bg = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[274]))) = bg
	if bg == 0 {
		goto a
	}
	Q = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dJ
	bh = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[278]))) = bh
	if bh == 0 {
		goto a
	}
	R = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dM
	bi = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[282]))) = bi
	if bi == 0 {
		goto a
	}
	S = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dP
	bj = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[286]))) = bj
	if bj == 0 {
		goto a
	}
	T = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dS
	bk = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[290]))) = bk
	if bk == 0 {
		goto a
	}
	U = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dV
	bl = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[294]))) = bl
	if bl == 0 {
		goto a
	}
	V = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dY
	bm = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[298]))) = bm
	if bm == 0 {
		goto a
	}
	W = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d1
	bn = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[302]))) = bn
	if bn == 0 {
		goto a
	}
	X = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d4
	bo = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[306]))) = bo
	if bo == 0 {
		goto a
	}
	Y = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d7
	bp = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[310]))) = bp
	if bp == 0 {
		goto a
	}
	Z = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ea
	bq = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[314]))) = bq
	if bq == 0 {
		goto a
	}
	aa = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ed
	br = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[318]))) = br
	if br == 0 {
		goto a
	}
	ab = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eg
	bs = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[322]))) = bs
	if bs == 0 {
		goto a
	}
	ac = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ej
	bt = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[326]))) = bt
	if bt == 0 {
		goto a
	}
	ad = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = el
	em = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = em
	bu = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[330]))) = bu
	if bu == 0 {
		goto a
	}
	ae = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ep
	bv = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[334]))) = bv
	if bv == 0 {
		goto a
	}
	af = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = er
	es = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = es
	bw = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[338]))) = bw
	if bw == 0 {
		goto a
	}
	ag = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ev
	bx = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[342]))) = bx
	if bx == 0 {
		goto a
	}
	ah = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ey
	by = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[346]))) = by
	if by == 0 {
		goto a
	}
	ao = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eA
	bz = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[349]))) = bz
	if bz == 0 {
		goto a
	}
	ap = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eC
	bA = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[352]))) = bA
	if bA == 0 {
		goto a
	}
	aq = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eE
	bB = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[355]))) = bB
	if bB == 0 {
		goto a
	}
	ar = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eG
	bC = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[358]))) = bC
	if bC == 0 {
		goto a
	}
	as = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eI
	bD = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[361]))) = bD
	if bD == 0 {
		goto a
	}
	at = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eK
	bE = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[364]))) = bE
	if bE == 0 {
		goto a
	}
	au = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eM
	bF = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[367]))) = bF
	if bF == 0 {
		goto a
	}
	av = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eO
	bG = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[370]))) = bG
	if bG == 0 {
		goto a
	}
	aw = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eQ
	bH = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[373]))) = bH
	if bH != 0 {
		bI = 0
		goto b
	}
a:
	bI = -1
b:
	m.G0 = b + 16
	return bI
}
func Fn10244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	c1 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = c1
	eQ = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[375])))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = V + 46898
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = V + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = V + 29282
	c4 = m.G16
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_Format(m, c5, V+107209, c)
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
	Fn10082(m, cZ+46873, 527, cZ+1036)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ag + 46898
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ag + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ag + 29282
	eN = m.G16
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = m.Env.PyErr_Format(m, eO, ag+107209, c+32)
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
	aQ = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[376])))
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
	Fn10082(m, cO+46873, s, cO+1036)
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
	c8 = Fn10183(m, l3, aF, c+56, ao, c+72, l2, U, c7+46898, ao)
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
	c3 = Fn10183(m, l3, aF, c+56, al, c+72, l2, U, c2+46898, al)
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
	as = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[377])))
	aU = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aU {
		i = as
		l = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aU + 1
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[377])))
	i = dl
	l = d
	goto c
au:
	dm = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[378])))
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
	G = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[379])))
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
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[380])))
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
	Fn10082(m, cM+46873, k, cM+1036)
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
	ba = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[381])))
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
	av = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[377])))
	a9 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a9 {
		i = av
		l = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a9 + 1
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[377])))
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
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[382])))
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
	bl = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[383])))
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
	br = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[383])))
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
	bv = Fn10204(m, v, w)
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
	bQ = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[376])))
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
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[384])))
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
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[380])))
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
	bA = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[383])))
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
	aw = Fn10245(m, I)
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
	b8 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[383])))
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
	cc = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[383])))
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
	y = Fn10246(m, x, f, 1)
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
	cg = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[383])))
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
	cl = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[383])))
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
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[380])))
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
func Fn10512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eb = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eb
	fn = *(*int64)(unsafe.Add(a, uint32(bk)+uint32(_consts[386])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 7521
	eo = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ak
	}
	by = S + 7868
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
	bA = S + 29282
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bA
	ep = m.G16
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_Format(m, eq, S+107209, b)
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
	Fn10363(m, bD+7497, 552, bD+2132)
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
	Fn10363(m, d5+7497, d4, d5+2132)
	a = m.M
	r = 0
	l = b
	goto a
B:
	d4 = 554
	goto A
l:
	ev = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[387])))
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
	Fn10363(m, dV+7497, aQ, dV+2132)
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
	bF = Fn10356(m, aZ)
	a = m.M
	if bF == 0 {
		goto B
	}
	n = bF
	goto l
g:
	bw = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(b)+104))
	em = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[388])))
	aZ = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[389])))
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
	ed = Fn10455(m, l3, l1+l2<<2, b+112, b+104, l2, aT, ec+7521)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aE + 7521
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aE + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aE + 107829
	eh = m.G16
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_Format(m, ei, aE+107209, b+80)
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
	by = S + 8549
	goto al
am:
	bz = 1
	goto an
ao:
	bA = S + 107829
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
	Fn10363(m, dM+7497, dI, dM+2132)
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
	fj = Fn10475(m)
	a = m.M
	if fj != 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ds
	dv = m.G1
	if C != 0 {
		goto aG
	}
	dw = 29282
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dv + dw
	fk = m.G34
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = m.Env.PyErr_Format(m, fl, dv+56032, b+64)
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
	ez = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[388])))
	a0 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[389])))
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
	bP = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[390])))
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
	bO = Fn10356(m, a0)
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
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[391])))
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
	eM = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eN
	B = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[394])))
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
	Fn10363(m, ca+7497, 554, ca+2132)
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
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[395])))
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
	fc = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[388])))
	bf = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[396])))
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
	da = Fn10355(m, as, c8, c9)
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
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[397])))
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
	eZ = m.Env.PyErr_Format(m, eY, eW+107293, b+32)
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
	cz = 29282
be:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cy + cz
	e0 = m.G34
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_Format(m, e1, cy+56032, b+48)
	a = m.M
	u = d
	v = j
	w = i
	x = cx
	goto b
bd:
	cz = 107829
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
	e5 = Fn10470(m, e4, 2)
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
	c3 = Fn10356(m, bf)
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
	dw = 107829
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
