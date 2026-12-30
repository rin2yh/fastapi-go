//go:build !arm64 && !amd64

package p88

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p87"
	"unsafe"
)

func Fn434(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, d, c, H, p, q, r, I, g, s, J, t, u, v, h, w int32
	var K, L, N, O, e, j, x, y, P, Q, R, S, f, k, z, A int32
	var T, B, C, D, U, i, l, V, W, X, n, o, Y, E, F, Z int32
	var aa, b int32
	G = m.G0
	d = G - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G11
	if c != H {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2&int32(uint32(l1)>>31) != 0 {
		goto g
	}
	q = 0
h:
	r = q + l1
	if uint32(p) <= uint32(r) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(I+r<<2)))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		b = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 1
	b = g
a:
	m.G0 = d + 16
	return b
b:
	aa = Fn437(m, l0, l1)
	a = m.M
	b = aa
	goto a
f:
	J = m.G13
	if c != J {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2&int32(uint32(l1)>>31) != 0 {
		goto j
	}
	u = 0
k:
	v = u + l1
	if uint32(t) <= uint32(v) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+v<<2+16)))
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < w {
		b = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = w + 1
	b = h
	goto a
g:
	q = p
	goto h
i:
	K = m.G9
	if c != K {
		goto l
	}
	L = m.G9
	N = *(*int32)(unsafe.Add(a, uint32(L)+56))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	e = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if e != 0 {
		goto m
	}
	b = 0
	goto a
j:
	u = t
	goto k
l:
	P = m.G10
	if c != P {
		goto n
	}
	Q = m.G10
	R = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	f = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if f != 0 {
		goto o
	}
	b = 0
	goto a
m:
	j = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		b = j
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = j
	goto a
n:
	T = *(*int32)(unsafe.Add(a, uint32(c)+84))
	B = T & 96
	if B == 32 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if C == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if D == 0 {
		goto c
	}
	U = Fn435(m, l0, D, l1)
	a = m.M
	b = U
	goto a
o:
	k = m.T0[S].(func(*base.Module, int32, int32) int32)(m, l0, f)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		b = k
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		b = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = k
	goto a
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if i == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if l == 0 {
		goto e
	}
	if -1 < l1 {
		n = l1
		o = l
		goto d
	}
	if l2 == 0 {
		n = l1
		o = l
		goto d
	}
	V = Fn436(m, l0, i, d+12)
	a = m.M
	if V != -1 {
		goto p
	}
	b = 0
	goto a
e:
	if B != 32 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if E == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if F == 0 {
		goto b
	}
	Z = Fn435(m, l0, F, l1)
	a = m.M
	b = Z
	goto a
d:
	Y = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, n)
	a = m.M
	b = Y
	goto a
p:
	W = *(*int32)(unsafe.Add(a, uint32(i)+12))
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = X
	o = W
	goto d
}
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad + 41065
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad + 106664
	dz = m.G16
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, ad+106044, b+64)
	a = m.M
d:
	dp = m.G1
	Fn780(m, dp+41038, 2300, dp+2244)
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
	Fn780(m, dg+41038, B, dg+2244)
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
	Fn780(m, c6+41038, q, c6+2244)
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
	Fn780(m, c5+41038, 2307, c5+2244)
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
	dt = Fn927(m, l3, l1+l2<<2, b+128, az, b+124, l2, ax, ds+41065, az)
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ab + 41065
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ab + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab + 106664
	du = m.G16
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_Format(m, dv, ab+106044, b+96)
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
	cF = 29040
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cE + cF
	eB = m.G34
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, cE+55209, b+48)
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
	en = m.Env.PyErr_Format(m, em, ek+106128, b+16)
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
	cc = 29040
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cb + cc
	eo = m.G34
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_Format(m, ep, cb+55209, b+32)
	a = m.M
	v = f
	w = aK
	x = ca
	goto f
bh:
	cc = 106664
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
	cF = 106664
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
	eS = m.Env.PyErr_Format(m, eR, eP+71107, b)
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
func Fn2195(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ea, b, aL, eb, aM, aN, bl, aO, bm, aP, bn, aQ, bo, ec, ed, bp int32
	var ee, bq, ef, br, aR, bs, eg, bt, eh, bu, aS, bv, ei, ak, bw, aT int32
	var ej, al, ek, el, em, am, bx, by, I, an, bz, bA, ao, bB, bC, bD int32
	var ap, bE, aU, aV, aW, aX, bF, en, bG, eo, bH, aY, ep, bI, eq, bJ int32
	var aZ, er, aq, bK, ar, as, at, bL, N, es, a0, et, O, bM, J, eu int32
	var bN, bO, bP, ev, ew, ex, au, bQ, bR, av, bS, bT, aw, bU, bV, bW int32
	var bX, ey, ez, eA, bY, l, eB, eC, a1, a2, bZ, b0, b1, b2, K, b3 int32
	var A, b4, eD, B, b5, e, b6, b7, b8, b9, ca, cb, cc, cd, ce, P int32
	var cf, eE, eF, cg, ch, ax, ci, cj, eG, ck, cl, cm, cn, c, a3, co int32
	var f, n, g, eH, eI, cp, eJ, a4, cq, a5, cr, a6, cs, a7, ct, cu int32
	var eK, eL, eM, cv, cw, cx, cy, d, ay, cz, eN, eO, cA, cB, az, cC int32
	var eP, cD, a8, cE, cF, Q, eQ, eR, eS, eT, a9, cG, cH, cI, eU, eV int32
	var eW, aA, cJ, ba, cK, cL, bb, cM, R, S, cN, cO, bc, i, cP, cQ int32
	var eX, bd, C, T, cR, eY, eZ, cS, cT, cU, cV, cW, k, h, cX, cY int32
	var cZ, c0, c1, c2, e0, be, e1, U, c3, c4, e2, e3, e4, c5, D, c6 int32
	var c7, c8, c9, e5, bf, e6, V, da, db, e7, e8, e9, dc, o, fa, fb int32
	var bg, bh, dd, de, df, dg, W, dh, L, di, aB, dj, dk, dl, dm, dn int32
	var do, p, dp, fc, fd, aC, dq, dr, ds, dt, du, dv, dw, dx, dy, dz int32
	var fe, dA, dB, ff, fg, fh, dC, dD, dE, dF, dG, dH, q, r, s, t int32
	var u, v, dI, X, Y, Z, aa, ab, ac, ad, ae, dJ, dK, E, af, F int32
	var ag, G, ah, H, aD, dL, dM, dN, dO, dP, dQ, dR, dS, dT, bi, dU int32
	var dV, fi, aE, bj, bk, aF, aG, dW, w, x, y, dX, dY, dZ, d0, z int32
	var j, aH, d1, d2, aI, d3, d4, aJ, d5, d6, aK, d7, d8, ai, aj int32
	var d9, fj, fk int64
	_, _, _, _, _, _ = em, eu, ex, eT, eW, fh
	ea = m.G0
	b = ea - 160
	m.G0 = b
	d9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d9
	aL = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eb
	fj = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fk
	if l3 == 0 {
		goto E
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aM < 0 {
		goto k
	}
	if aM == 0 {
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
		goto am
	default:
	}
an:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 43890
	eu = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ao
	}
	bN = J + 7696
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bN
	if l2 < 1 {
		goto aq
	}
	bO = 4
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bO
	if l2 < 1 {
		goto as
	}
	bP = J + 29040
at:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bP
	ev = m.G16
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_Format(m, ew, J+106044, b)
	a = m.M
e:
	au = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if au == 0 {
		goto l
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bQ {
		goto l
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = bR
	if bR != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
l:
	av = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if av == 0 {
		goto m
	}
	bS = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bS {
		goto m
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = bT
	if bT != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
m:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aw == 0 {
		goto n
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bU {
		goto n
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = bV
	if bV != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
n:
	bW = m.G1
	Fn2071(m, bW+43877, 159, bW+2406)
	a = m.M
	ai = 0
	aj = b
f:
	m.G0 = aj + 160
	return ai
b:
	aH = *(*int32)(unsafe.Add(a, uint32(j)+144))
	if aH == 0 {
		goto o
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < d1 {
		goto o
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = d2
	if d2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
o:
	aI = *(*int32)(unsafe.Add(a, uint32(j)+148))
	if aI == 0 {
		goto p
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d3 {
		goto p
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = d4
	if d4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
p:
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+152))
	if aJ == 0 {
		goto q
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < d5 {
		goto q
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d6
	if d6 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
q:
	aK = *(*int32)(unsafe.Add(a, uint32(j)+156))
	if aK == 0 {
		ai = z
		aj = j
		goto f
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < d7 {
		ai = z
		aj = j
		goto f
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = d8
	if d8 != 0 {
		ai = z
		aj = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	ai = z
	aj = j
	goto f
c:
	if y == 0 {
		goto r
	}
	dX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dX {
		goto r
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dY
	if dY != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	if x == 0 {
		z = w
		j = b
		goto b
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dZ {
		z = w
		j = b
		goto b
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d0
	if d0 != 0 {
		z = w
		j = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	z = w
	j = b
	goto b
J:
	if 1073741823 < bk {
		w = aE
		x = aF
		y = aG
		goto c
	}
	dW = bk + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = dW
	if dW != 0 {
		w = aE
		x = aF
		y = aG
		goto c
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	w = aE
	x = aF
	y = aG
	goto c
K:
	fi = *(*int32)(unsafe.Add(a, uint32(bi)))
	aE = 0
	bj = bi
	bk = fi
	aF = dU
	aG = dV
	goto J
g:
	if G == 0 {
		goto s
	}
	dL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dL {
		goto s
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dM
	if dM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
s:
	if E == 0 {
		goto t
	}
	dN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dN {
		goto t
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dO
	if dO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
t:
	if F == 0 {
		goto u
	}
	dP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dP {
		goto u
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dQ
	if dQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
u:
	if H == 0 {
		goto v
	}
	dR = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dR {
		goto v
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dS
	if dS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
v:
	dT = m.G1
	Fn2071(m, dT+43877, aD, dT+2406)
	a = m.M
	if af != 0 {
		bi = af
		dU = ag
		dV = ah
		goto K
	}
	w = 0
	x = ag
	y = ah
	goto c
w:
	dJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dJ {
		E = X
		af = e
		F = Y
		ag = Z
		G = aa
		ah = ac
		H = ad
		aD = ae
		goto g
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dK
	if dK != 0 {
		E = X
		af = e
		F = Y
		ag = Z
		G = aa
		ah = ac
		H = ad
		aD = ae
		goto g
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	E = X
	af = e
	F = Y
	ag = Z
	G = aa
	ah = ac
	H = ad
	aD = ae
	goto g
a:
	dI = 0
	X = q
	Y = dI
	Z = r
	aa = s
	ab = t
	ac = u
	ad = dI
	ae = v
	goto w
L:
	dH = 0
	q = dH
	r = dD
	s = dH
	t = dE
	u = dF
	v = dG
	goto a
M:
	co = 0
	f = co
	n = cn
	g = co
x:
	if a3 != 0 {
		goto au
	}
	eH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eI = m.G11
	cp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eH != eI {
		goto av
	}
	if cp <= n {
		goto h
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(eJ+n<<2)))
	cq = *(*int32)(unsafe.Add(a, uint32(a4)))
	if cq < 1073741824 {
		a6 = a4
		cs = cq
		goto N
	}
	a7 = a4
O:
	d = a7
	ay = n + 1
aw:
	cz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eN = m.G13
	if cz == eN {
		goto ax
	}
	eO = m.G11
	if cz != eO {
		goto ay
	}
	cA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cA != 2 {
		Q = cA
		goto P
	}
	cB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	az = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cC {
		cD = cB
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cC + 1
	eP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cD = eP
az:
	a8 = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(a8)))
	if cE <= 1073741823 {
		cL = az
		bb = a8
		cM = cE
		goto Q
	}
	R = az
	S = a8
R:
	cN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cN {
		k = R
		h = S
		goto i
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cO
	if cO == 0 {
		cU = d
		cV = R
		cW = S
		goto S
	}
	k = R
	h = S
i:
	if g == 0 {
		goto y
	}
	cX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cX {
		goto y
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cY
	if cY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	if f == 0 {
		goto z
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cZ {
		goto z
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c0
	if c0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	c1 = m.G5
	if h == c1 {
		p = c1
		goto d
	}
	c2 = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[13])))
	be = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[14])))
	e1 = *(*int32)(unsafe.Add(a, uint32(be)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, e0, be, e1)
	a = m.M
	if U == 0 {
		goto aA
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c3 {
		D = U
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = c3 + 1
	D = U
T:
	c6 = m.Env.PyObject_IsInstance(m, h, D)
	a = m.M
	if c6 != -1 {
		goto aB
	}
	q = D
	r = h
	s = 0
	t = c
	u = k
	v = 178
	goto a
U:
	cm = m.G1
	Fn2071(m, cm+43877, 174, cm+2406)
	a = m.M
	z = 0
	j = b
	goto b
A:
	eB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eC = m.G32
	if eB == eC {
		goto aC
	}
	K = l
	b3 = b + 112 | 4
	A = 0
	b4 = -2147483648
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	eD = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[15])))
	if B == 0 {
		cd = K
		ce = A
		goto aE
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b5 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = b5 + 1
aF:
	e = m.Env.PyObject_Vectorcall(m, K, b3, b4, B)
	a = m.M
	if A == 0 {
		goto B
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b6 {
		goto B
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b7
	if b7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
B:
	b8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b8 {
		goto V
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b9
	if b9 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
V:
	ca = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ca {
		goto W
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cb
	if cb != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
W:
	if e != 0 {
		goto aG
	}
	cc = 0
	cd = cc
	ce = cc
aE:
	P = 0
	E = cd
	af = P
	F = P
	ag = P
	G = ce
	ah = P
	H = P
	aD = 174
	goto g
aH:
	bX = m.Env.PyErr_Occurred(m)
	a = m.M
	if bX == 0 {
		goto aI
	}
	ey = m.G20
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_GivenExceptionMatches(m, bX, ez)
	a = m.M
	if eA == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	bY = Fn2074(m, a0)
	a = m.M
	if bY == 0 {
		goto U
	}
	l = bY
	goto A
j:
	bL = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(b)+144))
	es = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[13])))
	a0 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[16])))
	et = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, es, a0, et)
	a = m.M
	if O == 0 {
		goto aH
	}
	bM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bM {
		l = O
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bM + 1
	l = O
	goto A
E:
	I = 0
	switch l2 + -1 {
	case 0:
		aU = I
		aV = I
		aW = I
		goto X
	case 1:
		bC = I
		bD = I
		goto Y
	case 2:
		bA = I
		goto Z
	case 3:
		goto aJ
	default:
		goto an
	}
k:
	am = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if am == 0 {
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bx {
		goto e
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = by
	if by != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	goto e
F:
	ec = m.G1
	ed = Fn2161(m, l3, l1+l2<<2, b+112, b+144, l2, aM, ec+43890)
	a = m.M
	if ed < 0 {
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bp != 0 {
		aR = bp
		goto aK
	}
	ee = m.G5
	bq = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < bq {
		goto aL
	}
	ef = m.G5
	*(*int32)(unsafe.Add(a, uint32(ef))) = bq + 1
aL:
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = br
	aR = br
aK:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bs != 0 {
		aS = bs
		goto aM
	}
	eg = m.G5
	bt = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < bt {
		goto aN
	}
	eh = m.G5
	*(*int32)(unsafe.Add(a, uint32(eh))) = bt + 1
aN:
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bu
	aS = bu
aM:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bv != 0 {
		aT = bv
		goto aO
	}
	ei = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[17])))
	bw = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bw {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bw + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ak
	aT = ak
aO:
	if l2 != 0 {
		ar = aT
		as = aR
		at = aS
		goto j
	}
	ej = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ej != 0 {
		ar = aT
		as = aR
		at = aS
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = al + 43890
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = al + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = al + 106664
	ek = m.G16
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_Format(m, el, al+106044, b+80)
	a = m.M
	goto k
G:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bo {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bo + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aQ
	goto F
H:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bn {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bn + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aP
	goto G
I:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bm {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bm + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aO
	goto H
am:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bl {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bl + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aN
	goto I
X:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bF = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bF {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bF + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aX
	if aV != 0 {
		aY = aV
		goto aV
	}
	en = m.G5
	bG = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < bG {
		goto aW
	}
	eo = m.G5
	*(*int32)(unsafe.Add(a, uint32(eo))) = bG + 1
aW:
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bH
	aY = bH
aV:
	if aW != 0 {
		aZ = aW
		goto aX
	}
	ep = m.G5
	bI = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < bI {
		goto aY
	}
	eq = m.G5
	*(*int32)(unsafe.Add(a, uint32(eq))) = bI + 1
aY:
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bJ
	aZ = bJ
aX:
	if aU != 0 {
		ar = aU
		as = aY
		at = aZ
		goto j
	}
	er = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[17])))
	bK = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bK {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bK + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aq
	ar = aq
	as = aY
	at = aZ
	goto j
Y:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bE {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bE + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ap
	aU = bC
	aV = ap
	aW = bD
	goto X
Z:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bB {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bB + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ao
	bC = bA
	bD = ao
	goto Y
aJ:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bz {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bz + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = an
	bA = an
	goto Z
ao:
	bN = J + 8377
	goto ap
aq:
	bO = 1
	goto ar
as:
	bP = J + 106664
	goto at
aC:
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bZ {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bZ + 1
a3:
	b0 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < b0 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = b0 + 1
a4:
	b1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b1 {
		goto aa
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b2
	if b2 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aa:
	K = a1
	b3 = b + 112
	A = a2
	b4 = 1
	goto aD
aG:
	cf = *(*int32)(unsafe.Add(a, uint32(N)+4))
	eE = m.G11
	if cf == eE {
		goto a5
	}
	eF = m.G13
	if cf != eF {
		goto a6
	}
a5:
	cg = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cg {
		ch = 0
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cg + 1
	ch = 0
a7:
	cn = 0
	c = N
	a3 = ch
	goto M
a6:
	ax = m.Env.PyObject_GetIter(m, N)
	a = m.M
	if ax == 0 {
		ci = m.G1
		Fn2071(m, ci+43877, 176, ci+2406)
		a = m.M
		cj = 0
		bi = e
		dU = cj
		dV = cj
		goto K
	}
	eG = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(eG)+112))
	if ck != 0 {
		cn = -1
		c = ax
		a3 = ck
		goto M
	}
	cl = 0
	dD = cl
	dE = ax
	dF = cl
	dG = 176
	goto L
ab:
	dy = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dy {
		goto ac
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dz
	if dz != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ac:
	fe = Fn2165(m)
	a = m.M
	if fe != 0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dx
	dA = m.G1
	if C != 0 {
		goto a9
	}
	dB = 29040
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dA + dB
	ff = m.G34
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = m.Env.PyErr_Format(m, fg, dA+55209, b+64)
	a = m.M
a8:
	dC = 0
	X = dC
	Y = C
	Z = f
	aa = 0
	ab = c
	ac = g
	ad = dC
	ae = bc
	goto w
ad:
	dw = 0
	q = dw
	r = h
	s = dw
	t = c
	u = k
	v = dv
	goto a
ae:
	dv = 178
	goto ad
bb:
	dv = 179
	goto ad
h:
	cv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cv {
		goto af
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cw
	if cw != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	cx = *(*int32)(unsafe.Add(a, uint32(e)))
	if cx <= 1073741823 {
		goto bc
	}
	w = e
	x = f
	y = g
	goto c
au:
	ct = m.T0[a3].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if ct != 0 {
		d = ct
		ay = n
		goto aw
	}
	cu = m.Env.PyErr_Occurred(m)
	a = m.M
	if cu == 0 {
		goto h
	}
	eK = m.G15
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = Fn2093(m, cu, eL)
	a = m.M
	if eM != 0 {
		goto bd
	}
	dD = f
	dE = c
	dF = g
	dG = 176
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(a6))) = cs + 1
	a7 = a6
	goto O
av:
	if cp <= n {
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c+16+n<<2)))
	cr = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cr {
		a7 = a5
		goto O
	}
	a6 = a5
	cs = cr
	goto N
bd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
bc:
	cy = cx + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = cy
	aE = e
	bj = e
	bk = cy
	aF = f
	aG = g
	goto J
S:
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
	k = cV
	h = cW
	goto i
ay:
	bc = 176
	i = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if i != 0 {
		goto be
	}
	q = d
	r = f
	s = 0
	t = c
	u = g
	v = bc
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(bb))) = cM + 1
	R = cL
	S = bb
	goto R
bf:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cJ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cJ {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cJ + 1
bg:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cK = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741824 <= cK {
		R = aA
		S = ba
		goto R
	}
	cL = aA
	bb = ba
	cM = cK
	goto Q
P:
	if Q < 3 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	eQ = m.G1
	eR = m.G34
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = m.Env.PyErr_Format(m, eS, eQ+106128, b+32)
	a = m.M
	q = d
	r = f
	s = 0
	t = c
	u = g
	v = 176
	goto a
ax:
	cF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cF == 2 {
		goto bf
	}
	Q = cF
	goto P
bh:
	a9 = 0
	cG = 176
	if Q < a9 {
		q = d
		r = f
		s = a9
		t = c
		u = g
		v = cG
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q
	cH = m.G1
	if Q == 1 {
		goto bi
	}
	cI = 29040
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cH + cI
	eU = m.G34
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_Format(m, eV, cH+55209, b+48)
	a = m.M
	q = d
	r = f
	s = a9
	t = c
	u = g
	v = cG
	goto a
bi:
	cI = 106664
	goto bj
be:
	cP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cP {
		goto ag
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cQ
	if cQ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ag:
	eX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(eX)+112))
	C = m.T0[bd].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if C == 0 {
		dx = 0
		goto ab
	}
	T = m.T0[bd].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if T == 0 {
		dx = 1
		goto ab
	}
	cR = 0
	eY = m.T0[bd].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	eZ = Fn2166(m, eY, 2)
	a = m.M
	if !(cR <= eZ) {
		X = cR
		Y = C
		Z = f
		aa = T
		ab = c
		ac = g
		ad = i
		ae = bc
		goto w
	}
	cS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cS {
		k = C
		h = T
		goto i
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cT
	if cT != 0 {
		k = C
		h = T
		goto i
	}
	cU = i
	cV = C
	cW = T
	goto S
C:
	goto bb
d:
	dp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dp {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dp + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k
	fc = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	aC = m.Env.PyObject_VectorcallMethod(m, fd, b+112, int32(-2147483645), int32(0))
	a = m.M
	dq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dq {
		goto ah
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dr
	if dr != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ah:
	if aC != 0 {
		goto bl
	}
	ds = 0
	q = ds
	r = p
	s = ds
	t = c
	u = k
	v = 180
	goto a
aA:
	c4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c4 == 0 {
		goto bm
	}
	e2 = m.G20
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = m.Env.PyErr_GivenExceptionMatches(m, c4, e3)
	a = m.M
	if e4 == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bm:
	c5 = Fn2074(m, be)
	a = m.M
	if c5 == 0 {
		goto ae
	}
	D = c5
	goto T
aB:
	c7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c7 {
		goto ai
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = c8
	if c8 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ai:
	if c6 != 0 {
		p = h
		goto d
	}
	c9 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[13])))
	bf = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[14])))
	e6 = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, e5, bf, e6)
	a = m.M
	if V == 0 {
		goto bn
	}
	da = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < da {
		o = V
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = da + 1
	o = V
aj:
	fa = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fb = m.G32
	if fa == fb {
		goto bo
	}
	W = o
	dh = -2147483647
	L = 0
	di = b + 116
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	aB = Fn2063(m, W, di, dh)
	a = m.M
	if L == 0 {
		goto D
	}
	dj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dj {
		goto D
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dk
	if dk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
D:
	dl = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dl {
		goto ak
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dm
	if dm != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ak:
	if aB == 0 {
		goto C
	}
	dn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dn {
		p = aB
		goto d
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = do
	if do != 0 {
		p = aB
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	p = aB
	goto d
bn:
	db = m.Env.PyErr_Occurred(m)
	a = m.M
	if db == 0 {
		goto bq
	}
	e7 = m.G20
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = m.Env.PyErr_GivenExceptionMatches(m, db, e8)
	a = m.M
	if e9 == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	dc = Fn2074(m, bf)
	a = m.M
	if dc == 0 {
		goto C
	}
	o = dc
	goto aj
bo:
	bg = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < dd {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = dd + 1
br:
	de = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < de {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = de + 1
bs:
	df = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < df {
		goto al
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dg
	if dg != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
al:
	W = bg
	dh = 2
	L = bh
	di = b + 112
	goto bp
bl:
	dt = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dt {
		f = p
		n = ay
		g = k
		goto x
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = du
	if du != 0 {
		f = p
		n = ay
		g = k
		goto x
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	f = p
	n = ay
	g = k
	goto x
a9:
	dB = 106664
	goto ba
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
	fF = *(*int64)(unsafe.Add(a, uint32(el)+uint32(_consts[19])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aL + 59182
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aL + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aL + 106664
	er = m.G16
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = m.Env.PyErr_Format(m, es, aL+106044, b+48)
	a = m.M
c:
	ej = m.G1
	Fn2071(m, ej+59162, 398, ej+2406)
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
	Fn2071(m, dK+59162, dF, dK+2406)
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
	Fn2071(m, bF+59162, 401, bF+2406)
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
	en = Fn2161(m, l3, l1+l2<<2, b+104, b+100, l2, bf, em+59182)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aJ + 59182
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aJ + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aJ + 106664
	eo = m.G16
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_Format(m, ep, aJ+106044, b+80)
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
	Fn2071(m, d6+59162, ae, d6+2406)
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
	dV = 29040
au:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dU + dV
	fC = m.G34
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_Format(m, fD, dU+55209, b+32)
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
	bK = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[20])))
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
	fn = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[13])))
	bu = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[21])))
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
	df = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[22])))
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
	eQ = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[13])))
	bm = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[21])))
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
	cd = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[22])))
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
	cw = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[20])))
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
	fd = m.Env.PyErr_Format(m, fc, fa+106128, b)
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
	cP = 29040
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cO + cP
	fe = m.G34
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.Env.PyErr_Format(m, ff, cO+55209, b+16)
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
	cP = 106664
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
	dV = 106664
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
	fp = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[25])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 51720
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 29040
	eA = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto an
	}
	bS = O + 7696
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
	eD = m.Env.PyErr_Format(m, eC, O+106044, b)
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
	Fn2591(m, ej+51698, 711, ej+2886)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aM + 51720
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aM + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aM + 29040
	fm = m.G16
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = m.Env.PyErr_Format(m, fn, aM+106044, b+80)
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
	Fn2591(m, dT+51698, dS, dT+2886)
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
	en = Fn2694(m, l3, l1+l2<<2, b+112, aZ, b+144, l2, aT, em+51720, aZ)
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
	ag = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[26])))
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
	am = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[26])))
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
	bS = O + 8377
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
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[27])))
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
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[28])))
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
	dx = 29040
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dw + dx
	fj = m.G34
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = m.Env.PyErr_Format(m, fk, dw+55209, b+64)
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
	fb = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[29])))
	bl = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[30])))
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
	eW = m.Env.PyErr_Format(m, eV, eT+106128, b+32)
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
	cu = 29040
br:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ct + cu
	eX = m.G34
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = m.Env.PyErr_Format(m, eY, ct+55209, b+48)
	a = m.M
	q = d
	C = bh
	D = cs
	E = c
	F = g
	G = h
	goto a
bq:
	cu = 106664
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
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[28])))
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
	dx = 106664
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
	c5 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c5
	ek = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[32])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 75589
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 29040
	c8 = m.G16
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, T+106044, b)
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
	Fn3552(m, c3+75570, 525, c3+3459)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae + 75589
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ae + 29040
	eh = m.G16
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_Format(m, ei, ae+106044, b+32)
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
	aU = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[33])))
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
	Fn3552(m, aW+75570, 528, aW+3459)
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
	dc = Fn3650(m, l3, aK, b+64, b+56, l2, S, db+75589)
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
	c7 = Fn3650(m, l3, aK, b+64, b+56, l2, S, c6+75589)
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
	aX = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[34])))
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
	Fn3552(m, cR+75570, ab, cR+3459)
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
	Fn3552(m, cS+75570, e, cS+3459)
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
	Fn3552(m, cM+75570, cJ, cM+3459)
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
	r = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[35])))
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
	dq = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[36])))
	ap = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[37])))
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
	dv = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[36])))
	aq = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[38])))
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
	dN = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[36])))
	au = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[37])))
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
	dS = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[36])))
	av = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[39])))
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
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[40])))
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
	dI = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[36])))
	at = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[41])))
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
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[40])))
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
	d5 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[36])))
	ay = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[42])))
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
	cb = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[35])))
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
	cc = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[35])))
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
	Fn6255(m, dF+44153, q, dF+2714)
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
	dk = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[43])))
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
	Fn6255(m, cJ+44096, k, cJ+2714)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cp + 51901
	ew = m.G17
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_Format(m, ex, cp+67147, b+32)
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
	em = m.Env.PyErr_Format(m, el, ej+28897, b+64)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bQ + 40987
	d6 = m.G17
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, bQ+67147, b+16)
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
	m.Env.PyErr_SetString(m, dP, dN+67737)
	a = m.M
	q = be
	goto b
aA:
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(dQ)+32))
	if aM == 0 {
		bf = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = bf + 51901
		dR = m.G17
		dS = *(*int32)(unsafe.Add(a, uint32(dR)))
		dT = m.Env.PyErr_Format(m, dS, bf+67147, b)
		a = m.M
		goto j
	}
	dU = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[44])))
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
	bn = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[45])))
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
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[46])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cv + 51455
	eH = m.G17
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_Format(m, eI, cv+67147, b+48)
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
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[47])))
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
	e9 = m.Env.Py_EnterRecursiveCall(m, e8+14034)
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
	m.Env.PyErr_SetString(m, fd, fb+52899)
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
	e3 = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[49])))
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
	dc = Fn7780(m, l3, l1+l2<<2, b+64, b+88, 0, an, db+76479)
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
	Fn7703(m, c9+76456, 254, c9+2629)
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
	Fn7703(m, cU+76456, ah, cU+2629)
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
	Fn7703(m, cJ+76456, n, cJ+2629)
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
	Fn7703(m, aN+76456, 257, aN+2629)
	a = m.M
	N = d
	D = 0
	goto g
v:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y + 76479
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Y + 29040
	dw = m.G16
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_Format(m, dx, Y+106044, b+16)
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
	dp = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[52])))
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
	dr = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[53])))
	ap = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[54])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ao + 76479
	dl = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dl
	dm = m.G16
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_Format(m, dn, ao+96156, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB + 76479
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dh
	di = m.G16
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_Format(m, dj, aB+96156, b+48)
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
	dE = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[56])))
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
	Fn7703(m, cI+76456, cF, cI+2629)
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
	bE = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[57])))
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
	br = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[58])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[58])))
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
	a8 = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[58])))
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
	bd = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[58])))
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
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[55])))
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
	bh = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[59])))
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
	bx = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[59])))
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
	bI = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[57])))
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
	bL = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[59])))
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
	ej = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[61])))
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
	bW = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[57])))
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
	b0 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[62])))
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
	b7 = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[59])))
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
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[63])))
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
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[64])))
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
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[65])))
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
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[65])))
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
func Fn9125(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn8824(m, df+93290, 1090, df+1770)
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
	di = Fn8985(m, l3, l1+l2<<2, b+32, h, b+28, aK, am, dh+94152, 1)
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
	aO = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[72])))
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
	Fn8824(m, cX+93290, u, cX+1770)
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
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[71])))
	Q = Fn9117(m, b+44, fe)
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
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[73])))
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
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[74])))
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
	br = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[72])))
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
	aS = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[66])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 94152
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab + 106664
	do = m.G16
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_Format(m, dp, ab+106044, b)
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
	aU = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[67])))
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
	dz = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[68])))
	dA = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[69])))
	n = Fn8991(m, w, dz, dA)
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
	Fn8824(m, a3+93290, 1094, a3+1770)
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
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[70])))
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
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[75])))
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
		dQ = Fn9016(m, e, t)
		a = m.M
		ae = dQ
		goto M
	}
aO:
	dR = Fn9017(m, e, t)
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
	bb = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[76])))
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
	Fn8824(m, cz+93290, cx, cz+1770)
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
	m.Env.PyErr_SetString(m, fc, fa+52899)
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
	bD = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[77])))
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
	bt = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[78])))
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
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[73])))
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
	bF = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[79])))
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
	eA = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[80])))
	ar = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[81])))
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
	bU = Fn8822(m, ar)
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
	bY = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[72])))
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
	b0 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[78])))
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
	m.Env.PyErr_SetString(m, e5, e3+52899)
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
	R = Fn8812(m, fg, b+36, -2147483647)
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
	Fn8857(m, R, H, H, H)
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
func Fn9890(m *base.Module) int32 {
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
	bK = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bK
	ay = m.Env.PyTuple_FromArray(m, b+4, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[83]))) = ay
	if ay == 0 {
		goto a
	}
	c = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bN
	az = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[87]))) = az
	if az == 0 {
		goto a
	}
	ai = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bO
	eR = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eR
	aA = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[90]))) = aA
	if aA == 0 {
		goto a
	}
	d = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bR
	aB = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[94]))) = aB
	if aB == 0 {
		goto a
	}
	e = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bU
	aC = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[98]))) = aC
	if aC == 0 {
		goto a
	}
	f = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bX
	aD = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[102]))) = aD
	if aD == 0 {
		goto a
	}
	g = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b0
	aE = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[106]))) = aE
	if aE == 0 {
		goto a
	}
	h = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b3
	aF = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[110]))) = aF
	if aF == 0 {
		goto a
	}
	i = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b6
	aG = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[114]))) = aG
	if aG == 0 {
		goto a
	}
	j = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b9
	aH = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[118]))) = aH
	if aH == 0 {
		goto a
	}
	k = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cc
	aI = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[122]))) = aI
	if aI == 0 {
		goto a
	}
	aj = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cd
	eS = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eS
	aJ = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[125]))) = aJ
	if aJ == 0 {
		goto a
	}
	l = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cg
	aK = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[129]))) = aK
	if aK == 0 {
		goto a
	}
	n = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cj
	aL = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[133]))) = aL
	if aL == 0 {
		goto a
	}
	o = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cm
	aM = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[137]))) = aM
	if aM == 0 {
		goto a
	}
	p = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cp
	aN = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[141]))) = aN
	if aN == 0 {
		goto a
	}
	q = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cs
	aO = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[145]))) = aO
	if aO == 0 {
		goto a
	}
	r = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cv
	aP = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[149]))) = aP
	if aP == 0 {
		goto a
	}
	s = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cy
	aQ = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[153]))) = aQ
	if aQ == 0 {
		goto a
	}
	t = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cB
	aR = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[157]))) = aR
	if aR == 0 {
		goto a
	}
	u = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cE
	aS = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[161]))) = aS
	if aS == 0 {
		goto a
	}
	v = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cH
	aT = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[164]))) = aT
	if aT == 0 {
		goto a
	}
	w = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cK
	aU = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[167]))) = aU
	if aU == 0 {
		goto a
	}
	ak = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cL
	eT = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eT
	aV = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[170]))) = aV
	if aV == 0 {
		goto a
	}
	x = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cO
	aW = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[174]))) = aW
	if aW == 0 {
		goto a
	}
	y = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cR
	aX = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[178]))) = aX
	if aX == 0 {
		goto a
	}
	z = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cU
	aY = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[182]))) = aY
	if aY == 0 {
		goto a
	}
	A = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cX
	aZ = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[186]))) = aZ
	if aZ == 0 {
		goto a
	}
	B = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c0
	a0 = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[190]))) = a0
	if a0 == 0 {
		goto a
	}
	C = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c3
	a1 = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[194]))) = a1
	if a1 == 0 {
		goto a
	}
	D = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c6
	a2 = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[198]))) = a2
	if a2 == 0 {
		goto a
	}
	E = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c9
	a3 = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[202]))) = a3
	if a3 == 0 {
		goto a
	}
	F = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = da
	db = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dc
	a4 = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[206]))) = a4
	if a4 == 0 {
		goto a
	}
	G = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = de
	df = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = df
	a5 = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[210]))) = a5
	if a5 == 0 {
		goto a
	}
	H = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = di
	a6 = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[214]))) = a6
	if a6 == 0 {
		goto a
	}
	I = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dl
	a7 = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[218]))) = a7
	if a7 == 0 {
		goto a
	}
	al = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dm
	eU = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eU
	a8 = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[221]))) = a8
	if a8 == 0 {
		goto a
	}
	am = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dn
	eV = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eV
	a9 = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[224]))) = a9
	if a9 == 0 {
		goto a
	}
	J = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dq
	ba = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[228]))) = ba
	if ba == 0 {
		goto a
	}
	K = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dt
	bb = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[232]))) = bb
	if bb == 0 {
		goto a
	}
	an = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = du
	eW = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_rotl(eW, int64(32))
	bc = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[235]))) = bc
	if bc == 0 {
		goto a
	}
	L = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dx
	bd = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[239]))) = bd
	if bd == 0 {
		goto a
	}
	N = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dA
	be = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[243]))) = be
	if be == 0 {
		goto a
	}
	O = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dD
	bf = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[247]))) = bf
	if bf == 0 {
		goto a
	}
	P = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dG
	bg = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[251]))) = bg
	if bg == 0 {
		goto a
	}
	Q = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dJ
	bh = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[255]))) = bh
	if bh == 0 {
		goto a
	}
	R = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dM
	bi = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[259]))) = bi
	if bi == 0 {
		goto a
	}
	S = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dP
	bj = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[263]))) = bj
	if bj == 0 {
		goto a
	}
	T = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dS
	bk = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[267]))) = bk
	if bk == 0 {
		goto a
	}
	U = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dV
	bl = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[271]))) = bl
	if bl == 0 {
		goto a
	}
	V = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dY
	bm = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[275]))) = bm
	if bm == 0 {
		goto a
	}
	W = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d1
	bn = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[279]))) = bn
	if bn == 0 {
		goto a
	}
	X = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d4
	bo = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[283]))) = bo
	if bo == 0 {
		goto a
	}
	Y = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d7
	bp = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[287]))) = bp
	if bp == 0 {
		goto a
	}
	Z = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ea
	bq = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[291]))) = bq
	if bq == 0 {
		goto a
	}
	aa = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ed
	br = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[295]))) = br
	if br == 0 {
		goto a
	}
	ab = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eg
	bs = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[299]))) = bs
	if bs == 0 {
		goto a
	}
	ac = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ej
	bt = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[303]))) = bt
	if bt == 0 {
		goto a
	}
	ad = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = el
	em = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = em
	bu = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[307]))) = bu
	if bu == 0 {
		goto a
	}
	ae = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ep
	bv = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[311]))) = bv
	if bv == 0 {
		goto a
	}
	af = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = er
	es = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = es
	bw = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[315]))) = bw
	if bw == 0 {
		goto a
	}
	ag = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ev
	bx = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[319]))) = bx
	if bx == 0 {
		goto a
	}
	ah = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ey
	by = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[323]))) = by
	if by == 0 {
		goto a
	}
	ao = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eA
	bz = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[326]))) = bz
	if bz == 0 {
		goto a
	}
	ap = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eC
	bA = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[329]))) = bA
	if bA == 0 {
		goto a
	}
	aq = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eE
	bB = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[332]))) = bB
	if bB == 0 {
		goto a
	}
	ar = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eG
	bC = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[335]))) = bC
	if bC == 0 {
		goto a
	}
	as = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eI
	bD = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[338]))) = bD
	if bD == 0 {
		goto a
	}
	at = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eK
	bE = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[341]))) = bE
	if bE == 0 {
		goto a
	}
	au = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eM
	bF = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[344]))) = bF
	if bF == 0 {
		goto a
	}
	av = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eO
	bG = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[347]))) = bG
	if bG == 0 {
		goto a
	}
	aw = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eQ
	bH = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[350]))) = bH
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
func Fn10154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	c1 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = c1
	eQ = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[352])))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = V + 46440
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = V + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = V + 29040
	c4 = m.G16
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_Format(m, c5, V+106044, c)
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
	Fn9992(m, cZ+46415, 527, cZ+1036)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ag + 46440
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ag + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ag + 29040
	eN = m.G16
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = m.Env.PyErr_Format(m, eO, ag+106044, c+32)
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
	aQ = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[353])))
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
	Fn9992(m, cO+46415, s, cO+1036)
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
	c8 = Fn10093(m, l3, aF, c+56, ao, c+72, l2, U, c7+46440, ao)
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
	c3 = Fn10093(m, l3, aF, c+56, al, c+72, l2, U, c2+46440, al)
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
	as = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[354])))
	aU = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aU {
		i = as
		l = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aU + 1
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[354])))
	i = dl
	l = d
	goto c
au:
	dm = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[355])))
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
	G = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[356])))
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
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[357])))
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
	Fn9992(m, cM+46415, k, cM+1036)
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
	ba = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[358])))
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
	av = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[354])))
	a9 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a9 {
		i = av
		l = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a9 + 1
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[354])))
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
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[359])))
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
	bl = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[360])))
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
	br = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[360])))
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
	bv = Fn10114(m, v, w)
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
	bQ = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[353])))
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
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[361])))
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
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[357])))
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
	bA = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[360])))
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
	aw = Fn10155(m, I)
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
	b8 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[360])))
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
	cc = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[360])))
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
	y = Fn10156(m, x, f, 1)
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
	cg = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[360])))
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
	cl = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[360])))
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
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[357])))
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
func Fn10422(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eb = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eb
	fn = *(*int64)(unsafe.Add(a, uint32(bk)+uint32(_consts[363])))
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
	bA = S + 29040
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bA
	ep = m.G16
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_Format(m, eq, S+106044, b)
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
	Fn10273(m, bD+7325, 552, bD+2132)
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
	Fn10273(m, d5+7325, d4, d5+2132)
	a = m.M
	r = 0
	l = b
	goto a
B:
	d4 = 554
	goto A
l:
	ev = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[364])))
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
	Fn10273(m, dV+7325, aQ, dV+2132)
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
	bF = Fn10266(m, aZ)
	a = m.M
	if bF == 0 {
		goto B
	}
	n = bF
	goto l
g:
	bw = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(b)+104))
	em = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[365])))
	aZ = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[366])))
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
	ed = Fn10365(m, l3, l1+l2<<2, b+112, b+104, l2, aT, ec+7349)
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
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aE + 106664
	eh = m.G16
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_Format(m, ei, aE+106044, b+80)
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
	bA = S + 106664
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
	Fn10273(m, dM+7325, dI, dM+2132)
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
	fj = Fn10385(m)
	a = m.M
	if fj != 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ds
	dv = m.G1
	if C != 0 {
		goto aG
	}
	dw = 29040
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dv + dw
	fk = m.G34
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = m.Env.PyErr_Format(m, fl, dv+55209, b+64)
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
	ez = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[365])))
	a0 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[366])))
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
	bP = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[367])))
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
	bO = Fn10266(m, a0)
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
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[368])))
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
	eM = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eN
	B = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[371])))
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
	Fn10273(m, ca+7325, 554, ca+2132)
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
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[372])))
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
	fc = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[365])))
	bf = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[373])))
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
	da = Fn10265(m, as, c8, c9)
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
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[374])))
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
	eZ = m.Env.PyErr_Format(m, eY, eW+106128, b+32)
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
	cz = 29040
be:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cy + cz
	e0 = m.G34
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_Format(m, e1, cy+55209, b+48)
	a = m.M
	u = d
	v = j
	w = i
	x = cx
	goto b
bd:
	cz = 106664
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
	e5 = Fn10380(m, e4, 2)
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
	c3 = Fn10266(m, bf)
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
	dw = 106664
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
func Fn11014(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, db, b, dc, ao, ap, aH, aq, dd, de, q, Q, df, dg, dh, R int32
	var aI, l, S, aJ, di, ar, dj, G, aK, T, dk, dl, dm, aL, aM, aN int32
	var dn, do, dp, aO, aP, j, dq, dr, U, as, aQ, aR, aS, aT, aU, aV int32
	var H, aW, ds, dt, aX, du, V, aY, aZ, a0, a1, n, dv, a2, a3, r int32
	var dw, a4, a5, a6, c, a7, dx, a8, a9, s, ba, bb, bc, W, dy, t int32
	var bd, dz, X, Y, be, bf, bg, bh, I, y, bi, bj, at, Z, bk, bl int32
	var bm, bn, bo, bp, bq, br, bs, J, dA, au, u, dB, bt, av, bu, aw int32
	var bv, dC, aa, d, e, bw, dD, ax, dE, K, bx, by, dF, dG, dH, ay int32
	var v, dI, bz, dJ, bA, dK, dL, i, bB, bC, dM, bD, dN, bE, dO, dP int32
	var w, dQ, dR, z, L, bF, bG, az, aA, bH, bI, o, x, ab, ac, bJ int32
	var p, bK, bL, bM, bN, bO, bP, bQ, dS, bR, dT, bS, dU, dV, A, bT int32
	var bU, bV, ad, aB, bW, bX, bY, bZ, b0, b1, dW, b2, dX, b3, dY, dZ int32
	var d0, b4, d1, d2, d3, d4, B, b5, b6, b7, b8, d5, d6, aC, b9, ca int32
	var d7, d8, ae, cb, cc, af, cd, ce, ag, cf, cg, ch, C, D, E, F int32
	var d9, ci, ea, eb, ec, cj, ed, ee, ef, eg, h, ck, cl, cm, cn, eh int32
	var ei, ej, ek, el, aD, co, cp, em, aE, cq, cr, cs, ct, cu, cv, cw int32
	var cx, cy, ah, cz, cA, cB, cC, cD, cE, cF, en, cG, eo, cH, ep, eq int32
	var g, cI, cJ, cK, er, es, N, cL, aF, cM, cN, cO, cP, cQ, cR, cS int32
	var cT, cU, cV, ai, cW, cX, cY, cZ, aj, c0, c1, f, ak, c2, c3, O int32
	var al, c4, c5, am, c6, c7, c8, k, an, c9, da, P int32
	var et int64
	_, _ = dh, dm
	aG = 0
	db = m.G0
	b = db - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG
	dc = m.G1
	et = *(*int64)(unsafe.Add(a, uint32(dc)+uint32(_consts[375])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = et
	if l3 == aG {
		goto G
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao < 0 {
		goto b
	}
	if ao == 0 {
		goto G
	}
	switch l2 {
	case 0:
		goto H
	case 1:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 68286
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 106664
	dk = m.G16
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_Format(m, dl, T+106044, b)
	a = m.M
b:
	aP = m.G1
	Fn10704(m, aP+68258, 865, aP+3421)
	a = m.M
	P = 0
g:
	m.G0 = b + 80
	return P
c:
	an = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if an == 0 {
		P = k
		goto g
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c9 {
		P = k
		goto g
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = da
	if da != 0 {
		P = k
		goto g
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	P = k
	goto g
e:
	al = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if al == 0 {
		goto h
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c4 {
		goto h
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c5
	if c5 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
h:
	am = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if am == 0 {
		goto i
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c6 {
		goto i
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c7
	if c7 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
i:
	c8 = m.G1
	Fn10704(m, c8+68258, O, c8+3421)
	a = m.M
	k = 0
	goto c
a:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ak == 0 {
		O = f
		goto e
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c2 {
		O = f
		goto e
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = c3
	if c3 != 0 {
		O = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	O = f
	goto e
d:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ae == 0 {
		goto j
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cb {
		goto j
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cc
	if cc != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
j:
	af = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if af == 0 {
		goto k
	}
	cd = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cd {
		goto k
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ce
	if ce != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
k:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ag == 0 {
		goto l
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cf {
		goto l
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cg
	if cg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
l:
	ch = m.G1
	Fn10704(m, ch+68258, 868, ch+3421)
	a = m.M
	Fn10906(m, J, b+72, b+76, b+68)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	E = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	F = m.Env.PyTuple_FromArray(m, b+56, int32(3))
	a = m.M
	if F == 0 {
		goto m
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(d9)+64))
	if ci != 0 {
		goto ag
	}
	ea = m.Env.PyObject_Call(m, c, F, int32(0))
	a = m.M
	h = ea
I:
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ck {
		goto J
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cl
	if cl != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	cm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cm {
		goto K
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cn
	if cn != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
K:
	if h == 0 {
		goto m
	}
	eh = m.G26
	if h == eh {
		goto L
	}
	ei = m.G14
	if h == ei {
		goto L
	}
	ej = m.G5
	if h != ej {
		goto ah
	}
L:
	ek = m.G26
	aD = base.B2i32(h == ek)
ai:
	co = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < co {
		goto M
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cp
	if cp != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	if aD < 0 {
		goto m
	}
	if aD != 0 {
		goto aj
	}
	em = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn10728(m, em, C, D, E)
	a = m.M
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
m:
	cV = *(*int32)(unsafe.Add(a, uint32(J)+92))
	ai = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = aa
	if ai == 0 {
		goto n
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cW {
		goto n
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cX
	if cX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
n:
	if d == 0 {
		goto o
	}
	cY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cY {
		goto o
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cZ
	if cZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	aj = 867
	if e == 0 {
		f = aj
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c0 {
		f = aj
		goto a
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c1
	if c1 != 0 {
		f = aj
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = aj
	goto a
f:
	f = 867
	goto a
p:
	dq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dr = m.G32
	if dq == dr {
		goto ak
	}
	aU = b + 60
	aV = 0
	H = j
	aW = -2147483647
al:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aV
	ds = m.G71
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dt
	aX = 0
	du = Fn10696(m, H, aU, aW, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = du
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if V == aX {
		goto q
	}
	aY = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aY {
		goto q
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = aZ
	if aZ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a0 {
		goto N
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a1
	if a1 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
N:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n != 0 {
		goto am
	}
	O = 867
	goto e
an:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto ao
	}
	dn = m.G20
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_GivenExceptionMatches(m, aN, do)
	a = m.M
	if dp == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ao:
	aO = Fn10711(m, ar)
	a = m.M
	if aO != 0 {
		j = aO
		goto p
	}
	goto f
ap:
	if q == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aL {
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aM
	if aM != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
r:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	aJ = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[376])))
	ar = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[377])))
	dj = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, di, ar, dj)
	a = m.M
	if G == S {
		goto an
	}
	aK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aK {
		j = G
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aK + 1
	j = G
	goto p
G:
	if l2 != 1 {
		goto af
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aI {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aI + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	l = R
	goto r
H:
	aq = 0
	dd = m.G1
	de = Fn10893(m, l3, l1+l2<<2, b+56, aq, b+52, l2, ao, dd+68286, aq)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if de < aq {
		goto ap
	}
	if l2 != 0 {
		l = q
		goto r
	}
	if q != 0 {
		l = q
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 68286
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 106664
	df = m.G16
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_Format(m, dg, Q+106044, b+32)
	a = m.M
	goto b
ae:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aH {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aH + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	goto H
ak:
	U = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	as = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aQ {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aQ + 1
as:
	aR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aR {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aR + 1
at:
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aS {
		goto O
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aT
	if aT != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	aU = b + 56
	aV = U
	H = as
	aW = 2
	goto al
am:
	dv = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[378])))
	r = m.Env.X_PyType_Lookup(m, a2, a3)
	a = m.M
	if r == 0 {
		goto au
	}
	dw = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(dw)+136))
	if a4 != 0 {
		goto av
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a5 {
		c = r
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a5 + 1
	c = r
P:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a7
	dx = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[379])))
	s = m.Env.X_PyType_Lookup(m, a8, a9)
	a = m.M
	if s == a7 {
		goto aw
	}
	ba = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+136))
	if bb != 0 {
		goto ax
	}
	bc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bc {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bc + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	t = s
	bd = ba
az:
	dz = m.G32
	if bd == dz {
		goto aA
	}
	I = t
	y = 0
	bi = b + 60
	bj = -2147483648
aB:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	Z = Fn10696(m, I, bi, bj, at)
	a = m.M
	if y == at {
		goto s
	}
	bk = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bk {
		goto s
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bl
	if bl != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	bm = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bm {
		goto Q
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bn
	if bn != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Q:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bo
	if Z == bo {
		goto t
	}
	bp = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bp {
		goto R
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bq
	if bq != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
R:
	br = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < br {
		goto S
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bs
	if bs != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	J = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(J)+92))
	au = dA
aC:
	u = *(*int32)(unsafe.Add(a, uint32(au)))
	if u == 0 {
		goto aD
	}
	dB = m.G5
	if u != dB {
		goto aE
	}
aD:
	bt = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if bt != 0 {
		au = bt
		goto aC
	}
	av = 0
	aa = av
	d = av
	e = av
aF:
	bw = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[376])))
	ax = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[380])))
	dE = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dD, ax, dE)
	a = m.M
	if K == 0 {
		goto aG
	}
	bx = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bx {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bx + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	v = K
aI:
	dI = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[381])))
	dJ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dJ)+72))
	if bA == 0 {
		goto aJ
	}
	dK = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, v, bz)
	a = m.M
	i = dK
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	if i == 0 {
		goto d
	}
	bB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bB {
		goto T
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bC
	if bC != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
T:
	dM = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[382])))
	dN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(dN)+72))
	if bE == 0 {
		goto aL
	}
	dO = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, l, bD)
	a = m.M
	w = dO
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	if w == 0 {
		goto d
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dR = m.G32
	if dQ == dR {
		goto aN
	}
	o = 0
	x = i
	ab = b + 60
	ac = -2147483647
u:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	bJ = 0
	p = Fn10696(m, x, ab, ac, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	if o == bJ {
		goto v
	}
	bK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bK {
		goto v
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bL
	if bL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	bM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bM {
		goto U
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bN
	if bN != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	bO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bO {
		goto V
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bP
	if bP != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
V:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bQ
	if p == bQ {
		goto d
	}
	dS = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[383])))
	dT = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(dT)+72))
	if bS == 0 {
		goto aO
	}
	dU = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, p, bR)
	a = m.M
	A = dU
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	if A == 0 {
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bT {
		goto W
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bU
	if bU != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
W:
	bV = *(*int32)(unsafe.Add(a, uint32(J)+92))
	ad = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = aa
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aB
	if ad == aB {
		goto w
	}
	bW = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bW {
		goto w
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bX
	if bX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
w:
	if d == 0 {
		goto x
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bY {
		goto x
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	if bZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	if e == 0 {
		goto y
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b0 {
		goto y
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b1
	if b1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	dW = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[384])))
	dX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(dX)+64))
	if b3 != 0 {
		goto aQ
	}
	dY = m.Env.PyObject_Call(m, c, b2, int32(0))
	a = m.M
	B = dY
X:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b5 {
		goto Y
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b6
	if b6 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Y:
	if B == 0 {
		goto f
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b7 {
		k = A
		goto c
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b8
	if b8 != 0 {
		k = A
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	k = A
	goto c
au:
	d7 = m.G4
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	m.Env.PyErr_SetObject(m, d8, a3)
	a = m.M
	goto f
av:
	a6 = m.T0[a4].(func(*base.Module, int32, int32, int32) int32)(m, r, n, a2)
	a = m.M
	if a6 == 0 {
		goto f
	}
	c = a6
	goto P
t:
	aC = 867
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b9 {
		f = aC
		goto a
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ca
	if ca != 0 {
		f = aC
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = aC
	goto a
aw:
	d5 = m.G4
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	m.Env.PyErr_SetObject(m, d6, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto t
ax:
	W = m.T0[bb].(func(*base.Module, int32, int32, int32) int32)(m, s, n, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	if W == 0 {
		goto t
	}
	dy = *(*int32)(unsafe.Add(a, uint32(W)+4))
	t = W
	bd = dy
	goto az
aA:
	X = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(t)+8))
	be = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < be {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = be + 1
aR:
	bf = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bf {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bf + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	bg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bg {
		goto Z
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bh
	if bh != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Z:
	I = Y
	y = X
	bi = b + 56
	bj = 1
	goto aB
aE:
	bu = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bu {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bu + 1
aT:
	aw = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bv {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bv + 1
aU:
	dC = m.Env.PyException_GetTraceback(m, u)
	a = m.M
	aa = u
	d = aw
	e = dC
	goto aF
aG:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto aa
	}
	dF = m.G20
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_GivenExceptionMatches(m, by, dG)
	a = m.M
	if dH != 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto d
aa:
	ay = Fn10711(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	if ay == 0 {
		goto d
	}
	v = ay
	goto aI
aV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
aJ:
	dL = m.Env.PyObject_GetAttr(m, v, bz)
	a = m.M
	i = dL
	goto aK
aL:
	dP = m.Env.PyObject_GetAttr(m, l, bD)
	a = m.M
	w = dP
	goto aM
aN:
	z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	L = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bF {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bF + 1
aW:
	bG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bG {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bG + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	az = 2
	aA = b + 56
	bH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bH {
		o = L
		x = z
		ab = aA
		ac = az
		goto u
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bI
	if bI != 0 {
		o = L
		x = z
		ab = aA
		ac = az
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	o = L
	x = z
	ab = aA
	ac = az
	goto u
aO:
	dV = m.Env.PyObject_GetAttr(m, p, bR)
	a = m.M
	A = dV
	goto aP
aQ:
	dZ = m.G1
	d0 = m.Env.Py_EnterRecursiveCall(m, dZ+14034)
	a = m.M
	if d0 != 0 {
		goto ab
	}
	b4 = m.T0[b3].(func(*base.Module, int32, int32, int32) int32)(m, c, b2, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if b4 != 0 {
		B = b4
		goto X
	}
	d1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d1 != 0 {
		goto ab
	}
	d2 = m.G1
	d3 = m.G24
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	m.Env.PyErr_SetString(m, d4, d2+52899)
	a = m.M
ab:
	B = 0
	goto X
ag:
	eb = m.G1
	ec = m.Env.Py_EnterRecursiveCall(m, eb+14034)
	a = m.M
	if ec != 0 {
		goto ac
	}
	cj = m.T0[ci].(func(*base.Module, int32, int32, int32) int32)(m, c, F, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cj != 0 {
		h = cj
		goto I
	}
	ed = m.Env.PyErr_Occurred(m)
	a = m.M
	if ed != 0 {
		goto ac
	}
	ee = m.G1
	ef = m.G24
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	m.Env.PyErr_SetString(m, eg, ee+52899)
	a = m.M
ac:
	h = 0
	goto I
ah:
	el = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	aD = el
	goto ai
aj:
	if C == 0 {
		goto z
	}
	cq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cq {
		goto z
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cr
	if cr != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
z:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cs
	if D == cs {
		goto A
	}
	ct = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ct {
		goto A
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cu
	if cu != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
A:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cv
	if E == cv {
		goto B
	}
	cw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cw {
		goto B
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cx
	if cx != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
B:
	cy = *(*int32)(unsafe.Add(a, uint32(J)+92))
	ah = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = aa
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cz
	if ah == cz {
		goto C
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cA {
		goto C
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cB
	if cB != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
C:
	if d == 0 {
		goto D
	}
	cC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cC {
		goto D
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cD
	if cD != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	if e == 0 {
		goto E
	}
	cE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cE {
		goto E
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cF
	if cF != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	en = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[385])))
	eo = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(eo)+72))
	if cH == 0 {
		goto aY
	}
	ep = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, l, cG)
	a = m.M
	g = ep
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	cI = 869
	if g == 0 {
		f = cI
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cJ {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cJ + 1
a0:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cK
	er = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	N = m.Env.PyObject_VectorcallMethod(m, es, b+56, int32(-2147483647), cK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	cL = *(*int32)(unsafe.Add(a, uint32(g)))
	if cL < 1073741824 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
F:
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cP
	if N == cP {
		f = cI
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cQ {
		goto ad
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cR
	if cR != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ad:
	cS = m.G5
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < cT {
		k = cS
		goto c
	}
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(cU))) = cT + 1
	k = cU
	goto c
aY:
	eq = m.Env.PyObject_GetAttr(m, l, cG)
	a = m.M
	g = eq
	goto aZ
a1:
	aF = cL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF == 0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	cN = aF
a3:
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cO
	if cO != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto F
a2:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	cM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cM {
		goto F
	}
	cN = cM
	goto a3
}
func Fn12268(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, cX, b, g, B, S, as, at, aP, au, aQ, cY, cZ, aR, c0, aS int32
	var c1, aT, T, aU, c2, aV, c3, aW, U, aX, c4, aY, c5, aZ, V, a0 int32
	var c6, a1, c7, a2, W, a3, c8, a4, c9, a5, X, a6, da, a7, db, a8 int32
	var Y, a9, dc, ba, dd, bb, Z, bc, de, bd, df, be, aa, bf, dg, bg int32
	var dh, bh, ab, di, av, dj, aw, bi, ax, bj, dk, bk, dl, dm, dn, C int32
	var do, bl, dp, bm, dq, dr, ds, D, dt, bn, bo, du, bp, dv, dw, bq int32
	var ay, dx, dy, dz, dA, br, dB, az, aA, ac, ad, dC, dD, dE, o, h int32
	var p, q, r, I, s, J, K, E, bs, bt, dF, dG, dH, dI, bu, bv int32
	var dJ, dK, dL, dM, bw, bx, dN, dO, dP, dQ, by, bz, dR, dS, dT, dU int32
	var bA, bB, dV, dW, dX, dY, dZ, d0, d1, d2, bC, d3, d4, bD, d5, d6 int32
	var d7, d8, x, d9, bE, ea, bF, eb, ec, t, ed, bG, bH, ee, ef, aB int32
	var aC, bI, bJ, bK, bL, L, bM, bN, aD, bO, bP, bQ, bR, bS, eg, aE int32
	var eh, N, bT, bU, ei, ej, ek, el, em, bV, aF, en, bW, eo, bX, ep int32
	var d, c, y, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC int32
	var eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, aG, eO, eP, eQ, eR int32
	var eS, eT, bY, eU, eV, k, bZ, b0, b1, eW, eX, b2, b3, aH, b4, b5 int32
	var b6, O, l, b7, eY, eZ, b8, b9, ca, ae, e0, cb, aI, i, af, u int32
	var n, e1, e2, cc, e3, aJ, cd, aK, ce, cf, aL, aM, cg, ch, e4, e5 int32
	var e6, ci, cj, ck, cl, cm, ag, F, cn, co, cp, e7, e8, ah, cq, cr int32
	var cs, ct, cu, cv, ai, aj, ak, cw, cx, al, am, cy, G, H, cz, cA int32
	var cB, cC, an, cD, cE, e, f, cF, v, w, j, cG, cH, cI, z, A int32
	var cJ, cK, aN, ao, cL, cM, cN, cO, cP, cQ, ap, e9, fa, fb, aq, aO int32
	var ar, cR, cS, cT, cU, cV, cW, P int32
	var Q, fc, fd, fe, ff, fg, fh int64
	_, _ = dE, fb
	R = 0
	cX = m.G0
	b = cX - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = R
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == R {
		P = R
		goto e
	}
	B = m.G1
	fc = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[387])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[388])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[389])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[390])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[391])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fh
	if l3 == 0 {
		goto p
	}
	S = 0
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if as < S {
		aq = S
		goto h
	}
	if as == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad + 45987
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad + 29040
	dC = m.G16
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_Format(m, dD, ad+106044, b)
	a = m.M
	aq = 0
h:
	aO = aq
Y:
	ar = *(*int32)(unsafe.Add(a, uint32(b+112+aO)))
	if ar == 0 {
		goto i
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cR {
		goto i
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cS
	if cS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
i:
	cT = aO + 4
	if cT != 44 {
		aO = cT
		goto Y
	}
	cU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cU {
		goto s
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cV
	if cV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	cW = m.G1
	Fn12229(m, cW+45982, 119, cW+3254)
	a = m.M
	P = R
e:
	m.G0 = b + 160
	return P
t:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ap + 45987
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ap + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ap + 29040
	e9 = m.G16
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = m.Env.PyErr_Format(m, fa, ap+106044, b+32)
	a = m.M
	aq = S
	goto h
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bt {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bt + 1
Z:
	dF = m.G26
	if o == dF {
		goto u
	}
	dG = m.G14
	if o == dG {
		goto u
	}
	dH = m.G5
	if o != dH {
		goto aa
	}
u:
	dI = m.G26
	bv = base.B2i32(o == dI)
ab:
	if bv != 0 {
		goto c
	}
	dJ = m.G26
	if q == dJ {
		goto v
	}
	dK = m.G14
	if q == dK {
		goto v
	}
	dL = m.G5
	if q != dL {
		goto ac
	}
v:
	dM = m.G26
	bx = base.B2i32(q == dM)
ad:
	if bx == 0 {
		goto c
	}
	dN = m.G26
	if r == dN {
		goto w
	}
	dO = m.G14
	if r == dO {
		goto w
	}
	dP = m.G5
	if r != dP {
		goto ae
	}
w:
	dQ = m.G26
	bz = base.B2i32(r == dQ)
af:
	if bz == 0 {
		goto c
	}
	dR = m.G26
	if p == dR {
		goto x
	}
	dS = m.G14
	if p == dS {
		goto x
	}
	dT = m.G5
	if p != dT {
		goto ag
	}
x:
	dU = m.G26
	bB = base.B2i32(p == dU)
ah:
	dV = m.G5
	if K != dV {
		goto c
	}
	dW = m.G5
	if J != dW {
		goto c
	}
	dX = m.G5
	if I != dX {
		goto c
	}
	dY = m.G5
	if h != dY {
		goto c
	}
	if bB == 0 {
		goto c
	}
	dZ = m.G26
	if s == dZ {
		goto y
	}
	d0 = m.G14
	if s == d0 {
		goto y
	}
	d1 = m.G5
	if s != d1 {
		goto ai
	}
y:
	d2 = m.G26
	bD = base.B2i32(s == d2)
aj:
	if bD != 0 {
		goto j
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if d5 != 0 {
		goto j
	}
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[393])))
	d8 = m.G5
	x = Fn12226(m, d7)
	a = m.M
	if x != 0 {
		goto ak
	}
	e = 170
	f = d8
a:
	cF = m.G1
	Fn12229(m, cF+45982, e, cF+3254)
	a = m.M
	z = f
	A = 0
d:
	cJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cJ {
		goto z
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cK
	if cK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
z:
	aN = 0
al:
	ao = *(*int32)(unsafe.Add(a, uint32(b+112+aN)))
	if ao == 0 {
		goto k
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cL {
		goto k
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cM
	if cM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
k:
	cN = aN + 4
	if cN != 44 {
		aN = cN
		goto al
	}
	cO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cO {
		P = A
		goto e
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cP
	if cP != 0 {
		P = A
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	P = A
	goto e
p:
	if l2 != 2 {
		goto X
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bi {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bi + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bj {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bj + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ax
	dk = m.G14
	bk = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < bk {
		goto ao
	}
	dl = m.G14
	*(*int32)(unsafe.Add(a, uint32(dl))) = bk + 1
ao:
	dm = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dm
	dn = m.G26
	C = *(*int32)(unsafe.Add(a, uint32(dn)))
	if C < 1073741824 {
		goto ap
	}
	do = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = do
aq:
	dp = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dp
A:
	dr = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dr
	ds = m.G5
	D = *(*int32)(unsafe.Add(a, uint32(ds)))
	if D < 1073741824 {
		goto ar
	}
	dt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dt
as:
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bo
	du = *(*int32)(unsafe.Add(a, uint32(bo)))
	ay = du
at:
	dx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dx
	if 1073741823 < ay {
		goto B
	}
	dy = m.G5
	*(*int32)(unsafe.Add(a, uint32(dy))) = ay + 1
B:
	dz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dz
	dA = m.G14
	br = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < br {
		goto au
	}
	dB = m.G14
	*(*int32)(unsafe.Add(a, uint32(dB))) = br + 1
au:
	az = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = az
	aA = m.G26
	ac = m.G5
	o = az
	h = ac
	p = aA
	q = aA
	r = aA
	I = ac
	s = az
	J = ac
	K = ac
	goto f
q:
	cY = m.G1
	cZ = Fn12269(m, l3, l1+l2<<2, b+64, g, b+112, l2, as, cY+45987, 1)
	a = m.M
	if cZ < 0 {
		aq = S
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aR != 0 {
		T = aR
		goto av
	}
	c0 = m.G14
	aS = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < aS {
		goto aw
	}
	c1 = m.G14
	*(*int32)(unsafe.Add(a, uint32(c1))) = aS + 1
aw:
	aT = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aT
	T = aT
av:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aU != 0 {
		U = aU
		goto ax
	}
	c2 = m.G26
	aV = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < aV {
		goto ay
	}
	c3 = m.G26
	*(*int32)(unsafe.Add(a, uint32(c3))) = aV + 1
ay:
	aW = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aW
	U = aW
ax:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aX != 0 {
		V = aX
		goto az
	}
	c4 = m.G26
	aY = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < aY {
		goto aA
	}
	c5 = m.G26
	*(*int32)(unsafe.Add(a, uint32(c5))) = aY + 1
aA:
	aZ = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aZ
	V = aZ
az:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if a0 != 0 {
		W = a0
		goto aB
	}
	c6 = m.G26
	a1 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < a1 {
		goto aC
	}
	c7 = m.G26
	*(*int32)(unsafe.Add(a, uint32(c7))) = a1 + 1
aC:
	a2 = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a2
	W = a2
aB:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if a3 != 0 {
		X = a3
		goto aD
	}
	c8 = m.G5
	a4 = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < a4 {
		goto aE
	}
	c9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c9))) = a4 + 1
aE:
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a5
	X = a5
aD:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if a6 != 0 {
		Y = a6
		goto aF
	}
	da = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < a7 {
		goto aG
	}
	db = m.G5
	*(*int32)(unsafe.Add(a, uint32(db))) = a7 + 1
aG:
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a8
	Y = a8
aF:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if a9 != 0 {
		Z = a9
		goto aH
	}
	dc = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < ba {
		goto aI
	}
	dd = m.G5
	*(*int32)(unsafe.Add(a, uint32(dd))) = ba + 1
aI:
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bb
	Z = bb
aH:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bc != 0 {
		aa = bc
		goto aJ
	}
	de = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < bd {
		goto aK
	}
	df = m.G5
	*(*int32)(unsafe.Add(a, uint32(df))) = bd + 1
aK:
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = be
	aa = be
aJ:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bf != 0 {
		ab = bf
		goto aL
	}
	dg = m.G14
	bg = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < bg {
		goto aM
	}
	dh = m.G14
	*(*int32)(unsafe.Add(a, uint32(dh))) = bg + 1
aM:
	bh = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bh
	ab = bh
aL:
	if 1 < uint32(l2) {
		o = T
		h = X
		p = W
		q = U
		r = V
		I = Y
		s = ab
		J = Z
		K = aa
		goto f
	}
	di = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if di == 0 {
		cQ = l2
		goto t
	}
	av = l2 + 1
	if av == 2 {
		o = T
		h = X
		p = W
		q = U
		r = V
		I = Y
		s = ab
		J = Z
		K = aa
		goto f
	}
	dj = *(*int32)(unsafe.Add(a, uint32(b+112+av<<2)))
	if dj == 0 {
		cQ = av
		goto t
	}
	o = T
	h = X
	p = W
	q = U
	r = V
	I = Y
	s = ab
	J = Z
	K = aa
	goto f
r:
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aQ {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aQ + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = au
	goto q
W:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aP {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aP + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = at
	goto r
aP:
	bm = m.G26
	*(*int32)(unsafe.Add(a, uint32(bm))) = C + 2
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bm
	if 1073741821 < C {
		goto A
	}
	dq = m.G26
	*(*int32)(unsafe.Add(a, uint32(dq))) = C + 3
	goto A
ap:
	bl = m.G26
	*(*int32)(unsafe.Add(a, uint32(bl))) = C + 1
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bl
	if C != 1073741823 {
		goto aP
	}
	goto aq
aQ:
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(bp))) = D + 2
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bp
	if D < 1073741822 {
		goto aR
	}
	dv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dv
	goto B
ar:
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = D + 1
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bn
	if D != 1073741823 {
		goto aQ
	}
	goto as
aR:
	dw = m.G5
	bq = D + 3
	*(*int32)(unsafe.Add(a, uint32(dw))) = bq
	ay = bq
	goto at
b:
	cG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cG {
		goto C
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cH
	if cH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	cI = m.G1
	Fn12229(m, cI+45982, w, cI+3254)
	a = m.M
	z = v
	A = 0
	goto d
aa:
	bu = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= bu {
		bv = bu
		goto ab
	}
	e = 166
	f = h
	goto a
D:
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cD {
		e = an
		f = d
		goto a
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cE
	if cE != 0 {
		e = an
		f = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = an
	f = d
	goto a
E:
	b7 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eY = m.G11
	if b7 == eY {
		goto aS
	}
	eZ = m.G13
	if b7 != eZ {
		goto aT
	}
aS:
	b8 = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b9 {
		aI = b8
		i = l
		af = b8
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = b9 + 1
	ca = 0
	aI = ca
	i = l
	af = ca
F:
	u = aI
	n = 0
l:
	if af != 0 {
		goto aU
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e2 = m.G11
	cc = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if e1 != e2 {
		goto aV
	}
	if cc <= u {
		goto g
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(e3+u<<2)))
	cd = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if cd < 1073741824 {
		cf = cd
		aL = aJ
		goto G
	}
	aM = aJ
H:
	ag = u + 1
	F = aM
aW:
	if n == 0 {
		goto m
	}
	cn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cn {
		goto m
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = co
	if co != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	cp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cp {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cp + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	e7 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	ah = m.Env.PyObject_VectorcallMethod(m, e8, b+64, int32(-2147483646), int32(0))
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cq {
		goto I
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cr
	if cr != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
I:
	if ah != 0 {
		goto aY
	}
	ai = 181
	aj = F
	ak = i
aZ:
	cw = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cw {
		al = ai
		am = aj
		goto n
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cx
	if cx != 0 {
		al = ai
		am = aj
		goto n
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	al = ai
	am = aj
n:
	cy = m.G1
	Fn12229(m, cy+45982, al, cy+3254)
	a = m.M
	G = 0
	H = am
J:
	cz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cz {
		goto K
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cA
	if cA != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	if H == 0 {
		z = O
		A = G
		goto d
	}
	cB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cB {
		z = O
		A = G
		goto d
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cC
	if cC != 0 {
		z = O
		A = G
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	z = O
	A = G
	goto d
L:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c != 0 {
		goto a0
	}
	e = 174
	f = d
	goto a
j:
	bS = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[395])))
	aE = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[396])))
	eh = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, eg, aE, eh)
	a = m.M
	if N == 0 {
		goto a1
	}
	bT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bT {
		aF = N
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bT + 1
	aF = N
M:
	en = m.G5
	bW = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < bW {
		goto N
	}
	eo = m.G5
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = bX
	if bX != 0 {
		goto N
	}
	ep = m.G5
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
N:
	d = aF
	goto L
c:
	d4 = m.G5
	if h != d4 {
		d = h
		goto L
	}
	goto j
ac:
	bw = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= bw {
		bx = bw
		goto ad
	}
	e = 166
	f = h
	goto a
ae:
	by = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if 0 <= by {
		bz = by
		goto af
	}
	e = 167
	f = h
	goto a
ag:
	bA = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= bA {
		bB = bA
		goto ah
	}
	e = 167
	f = h
	goto a
ai:
	bC = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	d3 = m.G5
	if 0 <= bC {
		bD = bC
		goto aj
	}
	e = 169
	f = d3
	goto a
ak:
	d9 = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[397])))
	ea = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(ea)+72))
	if bF == 0 {
		goto a2
	}
	eb = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, x, bE)
	a = m.M
	t = eb
a3:
	ed = m.G5
	if t != 0 {
		goto a4
	}
	v = ed
	w = 170
	j = x
	goto b
a2:
	ec = m.Env.PyObject_GetAttr(m, x, bE)
	a = m.M
	t = ec
	goto a3
a4:
	bG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bG {
		goto O
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bH
	if bH != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
O:
	ee = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ef = m.G32
	if ee == ef {
		goto a5
	}
	L = t
	bM = b + 68
	bN = -2147483647
	aD = 0
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	bO = Fn12228(m, L, bM, bN, 0)
	a = m.M
	Fn12217(m, aD)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bP {
		goto P
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bQ
	if bQ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
P:
	bR = m.G5
	if bO != 0 {
		O = bR
		l = bO
		goto E
	}
	e = 170
	f = bR
	goto a
a5:
	aB = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bI {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bI + 1
a7:
	bJ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bJ {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bJ + 1
a8:
	bK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bK {
		goto Q
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bL
	if bL != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Q:
	L = aB
	bM = b + 64
	bN = 2
	aD = aC
	goto a6
a1:
	bU = m.Env.PyErr_Occurred(m)
	a = m.M
	if bU == 0 {
		goto R
	}
	ei = m.G20
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.G5
	el = m.Env.PyErr_GivenExceptionMatches(m, bU, ej)
	a = m.M
	if el != 0 {
		goto a9
	}
	e = 173
	f = ek
	goto a
R:
	em = m.G5
	bV = Fn12231(m, aE)
	a = m.M
	if bV != 0 {
		aF = bV
		goto M
	}
	e = 173
	f = em
	goto a
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
a0:
	y = 174
	eq = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[398])))
	es = m.Env.PyDict_SetItem(m, c, er, o)
	a = m.M
	if es < 0 {
		v = d
		w = y
		j = c
		goto b
	}
	et = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[399])))
	ev = m.Env.PyDict_SetItem(m, c, eu, q)
	a = m.M
	if ev < 0 {
		v = d
		w = y
		j = c
		goto b
	}
	ew = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[400])))
	ey = m.Env.PyDict_SetItem(m, c, ex, r)
	a = m.M
	if ey < 0 {
		v = d
		w = y
		j = c
		goto b
	}
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[401])))
	eB = m.Env.PyDict_SetItem(m, c, eA, p)
	a = m.M
	if eB < 0 {
		v = d
		w = y
		j = c
		goto b
	}
	eC = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[402])))
	eE = m.Env.PyDict_SetItem(m, c, eD, I)
	a = m.M
	if eE < 0 {
		v = d
		w = y
		j = c
		goto b
	}
	eF = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[403])))
	eH = m.Env.PyDict_SetItem(m, c, eG, J)
	a = m.M
	if eH < 0 {
		v = d
		w = y
		j = c
		goto b
	}
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[404])))
	eK = m.Env.PyDict_SetItem(m, c, eJ, K)
	a = m.M
	if eK < 0 {
		v = d
		w = y
		j = c
		goto b
	}
	eL = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[405])))
	eN = m.Env.PyDict_SetItem(m, c, eM, s)
	a = m.M
	if eN < 0 {
		v = d
		w = y
		j = c
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(aG)+84))
	eP = m.G10
	if aG == eP {
		goto S
	}
	if eO&536870912 != 0 {
		goto S
	}
	eQ = m.G10
	eR = m.Env.PyType_IsSubtype(m, aG, eQ)
	a = m.M
	if eR == 0 {
		goto ba
	}
S:
	eS = Fn12270(m, c, g)
	a = m.M
	bY = eS
bb:
	if 0 <= bY {
		goto bc
	}
	an = 177
	goto D
ba:
	eT = Fn12271(m, c, g)
	a = m.M
	bY = eT
	goto bb
bc:
	eU = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[406])))
	k = Fn12272(m, d, eV, c)
	a = m.M
	if k == 0 {
		an = 174
		goto D
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		goto T
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b0
	if b0 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	b1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b1 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = b1 + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bs
	eW = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	b2 = m.Env.PyObject_VectorcallMethod(m, eX, b+64, int32(-2147483646), int32(0))
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b3 {
		goto o
	}
	aH = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aH
	if aH != 0 {
		b5 = aH
		goto be
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b4 {
		goto o
	}
	b5 = b4
be:
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b6
	if b6 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	if b2 != 0 {
		O = d
		l = b2
		goto E
	}
	e = 177
	f = d
	goto a
U:
	ai = 180
	aj = cu
	ak = cv
	goto aZ
aT:
	ae = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if ae == 0 {
		al = 180
		am = 0
		goto n
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(e0)+112))
	if cb != 0 {
		aI = -1
		i = ae
		af = cb
		goto F
	}
	cu = 0
	cv = ae
	goto U
g:
	ci = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ci {
		goto V
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cj
	if cj != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
V:
	ck = m.G5
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < cl {
		G = ck
		H = n
		goto J
	}
	cm = m.G5
	*(*int32)(unsafe.Add(a, uint32(cm))) = cl + 1
	G = cm
	H = n
	goto J
aU:
	cg = m.T0[af].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if cg != 0 {
		ag = u
		F = cg
		goto aW
	}
	ch = m.Env.PyErr_Occurred(m)
	a = m.M
	if ch == 0 {
		goto g
	}
	e4 = m.G15
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = Fn12273(m, ch, e5)
	a = m.M
	if e6 == 0 {
		cu = n
		cv = i
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
G:
	*(*int32)(unsafe.Add(a, uint32(aL))) = cf + 1
	aM = aL
	goto H
aV:
	if cc <= u {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(i+16+u<<2)))
	ce = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ce {
		aM = aK
		goto H
	}
	cf = ce
	aL = aK
	goto G
aY:
	cs = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cs {
		u = ag
		n = F
		goto l
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ct
	if ct != 0 {
		u = ag
		n = F
		goto l
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	u = ag
	n = F
	goto l
}
