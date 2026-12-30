//go:build !arm64 && !amd64

package p107

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p106"
	"math"
	"unsafe"
)

func Fn666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, aE, b, aF, A, B, I, C, aG, aH, j, r, aI, aJ, aK, s int32
	var J, c, K, k, aL, aM, h, L, N, t, aN, aO, aP, O, P, aQ int32
	var aR, aS, aT, Q, R, S, T, U, V, aU, aV, i, W, X, aW, aX int32
	var aY, aZ, Y, a0, a1, Z, aa, ab, ac, ad, D, a2, a3, u, a4, a5 int32
	var l, n, ae, af, a6, ag, a7, ah, a8, a9, f, v, ba, bb, bc, bd int32
	var w, ai, aj, ak, al, am, E, an, ao, F, ap, aq, ar, as, be, g int32
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, at, au, av, x, y, aw, ax int32
	var d, e, ay, o, p, az, aA, z, aB, aC, aD, q int32
	var bo int64
	var bp, bq, G float64
	_, _ = aK, aP
	H = 0
	aE = m.G0
	b = aE - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	aF = m.G1
	bo = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bo
	if l3 == H {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto b
	}
	if A == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 82130
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 98896
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, t+98279, b)
	a = m.M
b:
	aD = m.G1
	Fn393(m, aD+82111, 1662, aD+1936)
	a = m.M
	q = 0
d:
	m.G0 = b + 64
	return q
i:
	if o == 0 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < az {
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aA
	if aA != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if z == 0 {
		q = p
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aB {
		q = p
		goto d
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aC
	if aC != 0 {
		q = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	q = p
	goto d
a:
	ay = m.G1
	Fn393(m, ay+82111, e, ay+1936)
	a = m.M
	o = d
	p = 0
	goto i
w:
	aQ = m.G31
	if h == aQ {
		goto j
	}
	aR = m.G30
	if h == aR {
		goto j
	}
	aS = m.G5
	if h != aS {
		goto x
	}
j:
	aT = m.G31
	R = base.B2i32(h == aT)
y:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if R == 0 {
		goto z
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 1
A:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	i = m.Env.PyObject_VectorcallMethod(m, aV, b+56, int32(-2147483647), V)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto l
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if i != 0 {
		goto B
	}
	d = 0
	e = 1665
	goto a
C:
	if j == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
f:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
D:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	h = m.Env.PyObject_VectorcallMethod(m, aM, b+56, int32(-2147483647), k)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto m
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if h != 0 {
		goto w
	}
	d = k
	e = 1664
	goto a
g:
	if l2 != 1 {
		goto v
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < J {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = J + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	c = s
	goto f
h:
	C = 0
	aG = m.G1
	aH = Fn529(m, l3, l1+l2<<2, b+56, C, b+52, l2, A, aG+82130, C)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aH < C {
		goto C
	}
	if l2 != 0 {
		c = j
		goto f
	}
	if j != 0 {
		c = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 82130
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 98896
	aI = m.G10
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, r+98279, b+32)
	a = m.M
	goto b
u:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < I {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = I + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	goto h
n:
	aw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aw {
		d = k
		e = y
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ax
	if ax != 0 {
		d = k
		e = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	d = k
	e = y
	goto a
x:
	Q = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= Q {
		R = Q
		goto y
	}
	x = h
	y = 1664
	goto n
o:
	d = g
	e = 1670
	goto a
G:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		d = w
		e = v
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	if av != 0 {
		d = w
		e = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = w
	e = v
	goto a
c:
	bf = m.G5
	if g != bf {
		goto H
	}
	bg = m.G1
	bh = m.G10
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	m.Env.PyErr_SetString(m, bi, bg+98739)
	a = m.M
	bj = m.G5
	d = bj
	e = 1670
	goto a
p:
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto q
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	if ab == 0 {
		goto I
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a3
	u = 1666
	a4 = m.G25
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	l = Fn404(m, a5, b+60, -2147483647)
	a = m.M
	if l == D {
		d = D
		e = u
		goto a
	}
	n = 0
	Fn406(m, l, n, n)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		d = n
		e = u
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	if af != 0 {
		d = n
		e = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	d = n
	e = u
	goto a
z:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = m.G17
	if a0 != a1 {
		goto J
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		g = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + 1
	g = c
	goto c
B:
	aW = m.G31
	if i == aW {
		goto r
	}
	aX = m.G30
	if i == aX {
		goto r
	}
	aY = m.G5
	if i != aY {
		goto K
	}
r:
	aZ = m.G31
	ab = base.B2i32(i == aZ)
	goto p
K:
	Y = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= Y {
		ab = Y
		goto p
	}
	x = i
	y = 1665
	goto n
J:
	aa = m.Env.PyObject_Str(m, c)
	a = m.M
	if aa != 0 {
		g = aa
		goto c
	}
	d = k
	e = 1669
	goto a
I:
	a6 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[4])))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(a7)+72))
	if ah == 0 {
		goto L
	}
	a8 = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, ag)
	a = m.M
	f = a8
M:
	v = 1667
	if f != 0 {
		goto N
	}
	d = 0
	e = v
	goto a
L:
	a9 = m.Env.PyObject_GetAttr(m, c, ag)
	a = m.M
	f = a9
	goto M
N:
	ba = m.G31
	if f == ba {
		goto s
	}
	bb = m.G30
	if f == bb {
		goto s
	}
	bc = m.G5
	if f != bc {
		goto O
	}
s:
	bd = m.G31
	aj = base.B2i32(f == bd)
P:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto t
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	if aj == 0 {
		goto Q
	}
	am = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[5])))
	an = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741824 <= an {
		g = E
		goto c
	}
	aq = am + 773848
	ar = an
	as = E
R:
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	be = *(*int32)(unsafe.Add(a, uint32(aq)))
	g = be
	goto c
O:
	w = 0
	ai = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if ai < w {
		goto G
	}
	aj = ai
	goto P
Q:
	ao = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[6])))
	ap = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ap {
		g = F
		goto c
	}
	aq = ao + 777488
	ar = ap
	as = F
	goto R
H:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if bk&64 == 0 {
		goto S
	}
	bl = m.Env.PyUnicode_AsUTF8AndSize(m, g, b+56)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bp = Fn667(m, g, bl, bm)
	a = m.M
	G = bp
T:
	if base.F64_ne(G, float64(-1)) != 0 {
		goto U
	}
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn != 0 {
		goto o
	}
U:
	at = m.Env.PyFloat_FromDouble(m, G)
	a = m.M
	if at == 0 {
		goto o
	}
	o = g
	p = at
	goto i
S:
	bq = Fn668(m, g)
	a = m.M
	G = bq
	goto T
}
func Fn668(m *base.Module, l0 int32) float64 {
	a := m.M
	var a6, h, y, i, ah, a7, b, j, r, z, A, a8, a9, ba, k, bb int32
	var bc, bd, ai, B, C, d, D, l, E, F, be, bf, bg, n, bh, bi int32
	var bj, aj, ak, al, am, G, H, an, ao, ap, aq, ar, as, I, bk, at int32
	var au, av, aw, bl, ax, ay, az, aA, bm, J, K, c, o, L, aB, N int32
	var bn, bo, aC, bp, bq, aD, br, bs, O, P, Q, bt, bu, aE, bv, bw int32
	var aF, bx, by, R, S, aG, T, bz, s, aH, t, bA, bB, bC, bD, aI int32
	var bE, u, aJ, v, bF, bG, bH, bI, aK, bJ, w, aL, x, bK, bL, bM int32
	var bN, U, V, aM, aN, W, aO, X, Y, Z, aP, bO, bP, bQ, f, aQ int32
	var aa, aR, aS, bR, aT, p, ab, ac, ad, ae, aU, bS, bT, bU, g, aV int32
	var af, aW, aX, bV, bW, q, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, ag, e float64
	a6 = m.G0
	h = a6 - 48
	m.G0 = h
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = int32(uint32(y)>>2) & 7
	if y&32 == 0 {
		goto p
	}
	if y&64 != 0 {
		goto q
	}
	ah = 28
r:
	b = l0 + ah
s:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = 0
	z = -4
	A = -2
t:
	switch i + -1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+z+4)))
	k = ba
d:
	if 127 < uint32(k) {
		goto w
	}
	bb = m.G51
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb+k))))
	ai = bc
x:
	B = A + 2
	C = z + 4
	d = r + 1
	if ai != 0 {
		r = d
		z = C
		A = B
		goto t
	}
	D = r + 0
	if j+-1 <= D {
		am = j
		goto e
	}
	l = j
	E = j<<1 + b + -2
	F = j<<2 + b + -4
y:
	switch i + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	n = bg
f:
	if 127 < uint32(n) {
		goto B
	}
	bh = m.G51
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh+n))))
	aj = bi
C:
	if aj == 0 {
		am = l
		goto e
	}
	ak = -2
	al = l + -1
	if l+ak <= D {
		G = al
		goto g
	}
	l = al
	E = E + ak
	F = F + -4
	goto y
p:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = a7
	goto s
q:
	ah = 20
	goto r
v:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(b+A+2))))
	k = a9
	goto d
u:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+r))))
	k = a8
	goto d
w:
	bd = m.Env.X_PyUnicode_IsWhitespace(m, k)
	a = m.M
	ai = bd
	goto x
g:
	H = G - d
	an = 1
	ao = H + an
	if ao < an {
		goto a
	}
	switch i + -1 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b+C)))
	ay = base.B2i32(ax == 45)
	az = ay | base.B2i32(ax == 43)
	aA = az + d + -1
	bm = *(*int32)(unsafe.Add(a, uint32(b+aA<<2)))
	J = az
	K = bm
	c = aA
	o = ay
h:
	L = G - J
	aB = L + -2
	switch K + -46 {
	case 0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto F
	default:
	case 27, 59:
		goto G
	case 32, 64:
		goto H
	}
a:
	q = m.Env.PyFloat_FromString(m, l0)
	a = m.M
	if q != 0 {
		goto I
	}
	e = float64(-1)
b:
	m.G0 = h + 48
	return e
e:
	G = am
	goto g
A:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	n = bf
	goto f
z:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b+-1+l))))
	n = be
	goto f
B:
	bj = m.Env.X_PyUnicode_IsWhitespace(m, n)
	a = m.M
	aj = bj
	goto C
E:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(b+B))))
	au = base.B2i32(at == 45)
	av = au | base.B2i32(at == 43)
	aw = av + d + -1
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(b+aw<<1))))
	J = av
	K = bl
	c = aw
	o = au
	goto h
D:
	ap = -1
	aq = b + d + ap
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	as = base.B2i32(ar == 45)
	I = as | base.B2i32(ar == 43)
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aq+I))))
	J = I
	K = bk
	c = I + d + ap
	o = as
	goto h
F:
	aM = b + B
	aN = b + C
	if 39 < uint32(ao) {
		goto J
	}
	W = D + b
	aO = H + 2
	X = h
	Y = aN
	Z = aM
	aP = 1
K:
	switch i + -1 {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	f = bQ
i:
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(f)
	if 127 < uint32(f) {
		goto a
	}
	aQ = base.B2i32(f == 95) | base.B2i32(f == 46)
	if aP&aQ != 0 {
		goto a
	}
	aa = X + base.B2i32(f != 95)
	aR = aO + -1
	if aR != 0 {
		W = W + 1
		aO = aR
		X = aa
		Y = Y + 4
		Z = Z + 2
		aP = aQ
		goto K
	}
	if f == 46 {
		goto a
	}
	if f == 95 {
		goto a
	}
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(aS)
	a3 = m.Env.PyOS_string_to_double(m, h, h+44, aS)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if bR != aa {
		a5 = a3
		goto j
	}
	e = a3
	goto b
G:
	if uint32(L-d+1) < 3 {
		goto a
	}
	Q = c + 1
	switch i + -1 {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
	aF = 2
	bx = *(*int32)(unsafe.Add(a, uint32(b+Q<<(uint(aF)%32))))
	by = *(*int32)(unsafe.Add(a, uint32(b+c<<(uint(aF)%32)+8)))
	R = by
	S = base.B2i32(bx&-33 == 78)
k:
	aG = S & base.B2i32(R&-33 == 70)
	if aB != d {
		goto l
	}
	if aG == 0 {
		goto l
	}
	if o != 0 {
		goto P
	}
	a1 = math.Float64frombits(uint64(0x7ff0000000000000))
Q:
	e = a1
	goto b
H:
	if aB != d {
		goto a
	}
	N = c + 1
	switch i + -1 {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
	aD = 2
	br = *(*int32)(unsafe.Add(a, uint32(b+N<<(uint(aD)%32))))
	bs = *(*int32)(unsafe.Add(a, uint32(b+c<<(uint(aD)%32)+8)))
	O = base.B2i32(br&-33 != 65)
	P = bs
m:
	if O != 0 {
		goto a
	}
	if P&-33 != 78 {
		goto a
	}
	if o != 0 {
		goto T
	}
	a0 = math.Float64frombits(uint64(0x7ff8000000000000))
U:
	e = a0
	goto b
S:
	aC = 1
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(b+N<<(uint(aC)%32)))))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<(uint(aC)%32)+4))))
	O = base.B2i32(bp&65503 != 65)
	P = bq
	goto m
R:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b+N))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+2))))
	O = base.B2i32(bn&223 != 65)
	P = bo
	goto m
T:
	a0 = math.Float64frombits(uint64(0xfff8000000000000))
	goto U
O:
	aE = 1
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(b+Q<<(uint(aE)%32)))))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<(uint(aE)%32)+4))))
	R = bw
	S = base.B2i32(bv&65503 == 78)
	goto k
N:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b+Q))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+2))))
	R = bu
	S = base.B2i32(bt&223 == 78)
	goto k
l:
	if L+-7 != d {
		goto a
	}
	T = c + 3
	switch i + -1 {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
	aK = 2
	bJ = *(*int32)(unsafe.Add(a, uint32(b+T<<(uint(aK)%32))))
	w = -33
	aL = 73
	x = b + c<<(uint(aK)%32)
	bK = *(*int32)(unsafe.Add(a, uint32(x+16)))
	bL = *(*int32)(unsafe.Add(a, uint32(x+20)))
	bM = *(*int32)(unsafe.Add(a, uint32(x+24)))
	bN = *(*int32)(unsafe.Add(a, uint32(x+28)))
	U = base.B2i32(bJ&w == aL) & base.B2i32(bK&w == 78) & base.B2i32(bL&w == aL) & base.B2i32(bM&w == 84)
	V = bN
n:
	if aG&(U&base.B2i32(V&-33 == 89)) != 1 {
		goto a
	}
	if o != 0 {
		goto X
	}
	a2 = math.Float64frombits(uint64(0x7ff0000000000000))
Y:
	e = a2
	goto b
P:
	a1 = math.Float64frombits(uint64(0xfff0000000000000))
	goto Q
W:
	aI = 1
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(b+T<<(uint(aI)%32)))))
	u = 65503
	aJ = 73
	v = b + c<<(uint(aI)%32)
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(v+8))))
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(v+10))))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(v+12))))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(v+14))))
	U = base.B2i32(bE&u == aJ) & base.B2i32(bF&u == 78) & base.B2i32(bG&u == aJ) & base.B2i32(bH&u == 84)
	V = bI
	goto n
V:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b+T))))
	s = 223
	aH = 73
	t = b + c
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(t+4))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(t+5))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(t+6))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(t+7))))
	U = base.B2i32(bz&s == aH) & base.B2i32(bA&s == 78) & base.B2i32(bB&s == aH) & base.B2i32(bC&s == 84)
	V = bD
	goto n
X:
	a2 = math.Float64frombits(uint64(0xfff0000000000000))
	goto Y
j:
	if base.F64_ne(a5, float64(-1)) != 0 {
		goto a
	}
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW != 0 {
		e = float64(-1)
		goto b
	}
	goto a
J:
	aT = H + 2
	p = m.Env.PyMem_Malloc(m, aT)
	a = m.M
	if p == 0 {
		goto a
	}
	ab = 0
	ac = p
	ad = aN
	ae = aM
	aU = 1
Z:
	switch i + -1 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ad)))
	g = bU
o:
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(g)
	if 127 < uint32(g) {
		goto c
	}
	aV = base.B2i32(g == 95) | base.B2i32(g == 46)
	if aU&aV != 0 {
		goto c
	}
	af = ac + base.B2i32(g != 95)
	aW = ab + 1
	if aT != aW {
		ab = aW
		ac = af
		ad = ad + 4
		ae = ae + 2
		aU = aV
		goto Z
	}
	if g == 95 {
		goto c
	}
	if g != 46 {
		goto ac
	}
c:
	m.Env.PyMem_Free(m, p)
	a = m.M
	goto a
M:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	f = bP
	goto i
L:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	f = bO
	goto i
ac:
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(aX)
	a4 = m.Env.PyOS_string_to_double(m, p, h+44, aX)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(h)+44))
	m.Env.PyMem_Free(m, p)
	a = m.M
	if bV == af {
		e = a4
		goto b
	}
	a5 = a4
	goto j
ab:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	g = bT
	goto o
aa:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(b+d+ab+-1))))
	g = bS
	goto o
I:
	ag = *(*float64)(unsafe.Add(a, uint32(q)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		e = ag
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	if aZ != 0 {
		e = ag
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	e = ag
	goto b
}
func Fn831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, b, P, aS, s, Q, C, R, D, S, E, aT, aU, F, T, G int32
	var U, t, aV, aW, aX, H, aY, aZ, V, I, J, W, a0, X, Y, K int32
	var j, k, a1, a2, a3, a4, Z, c, aa, ab, a5, L, a6, l, ac, ad int32
	var a7, a8, a9, ae, d, ba, bb, u, f, af, ag, ah, ai, bc, bd, aj int32
	var be, N, bf, ak, n, g, o, al, am, an, e, ao, ap, aq, ar, as int32
	var at, au, av, aw, ax, bg, bh, ay, az, aA, aB, aC, v, O, aD, aE int32
	var h, i, aF, w, p, aG, aH, x, aI, aJ, y, aK, aL, q, z, bi int32
	var bj, bk, A, aM, aN, B, aO, aP, aQ, r int32
	var bl int64
	_, _ = aX, bk
	aR = m.G0
	b = aR - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	P = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	bl = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
	if l3 == 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto j
	}
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto k
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 24399
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 24710
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, t+98279, b)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	aQ = m.G1
	Fn393(m, aQ+24352, 4378, aQ+1936)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aM {
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aN
	if aN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 24399
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 24710
	bi = m.G10
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, z+98279, b+32)
	a = m.M
	goto c
z:
	q = j + 2
	goto b
A:
	q = j + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 1
B:
	ab = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[9])))
	L = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[10])))
	a6 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, a5, L, a6)
	a = m.M
	if l == 0 {
		goto C
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		d = l
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ac + 1
	d = l
l:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = m.G43
	if ba != bb {
		goto D
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = af + 1
E:
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ag {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ag + 1
F:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto m
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	bc = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bd = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[11])))
	if aj == 0 {
		goto G
	}
	n = u
	g = aj
	o = f
	al = b + 64
	am = 2
H:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = an + 1
I:
	e = m.Env.PyObject_Vectorcall(m, n, al, am, g)
	a = m.M
	if o == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	if ap != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto n
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto o
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if e != 0 {
		goto J
	}
	h = c
	i = 4388
a:
	aF = m.G1
	Fn393(m, aF+24352, i, aF+1936)
	a = m.M
	w = h
	p = 0
K:
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		goto p
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aH
	if aH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ
	if aJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		r = p
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		r = p
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		r = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	r = p
	goto e
q:
	V = (2 - l2) & 3
	if V == 0 {
		K = l2
		goto L
	}
	I = l2
	J = b + 56 + l2<<2
	W = V
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a0 == 0 {
		q = I
		goto b
	}
	X = I + 1
	Y = W + -1
	if Y != 0 {
		I = X
		J = J + 4
		W = Y
		goto M
	}
	K = X
L:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = K
	k = b + 56 + K<<2
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a1 == 0 {
		q = j
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if a2 != 0 {
		goto O
	}
	q = j + 1
	goto b
w:
	H = 0
	aY = m.G1
	aZ = Fn529(m, l3, Q, b+64, H, b+56, l2, s, aY+24399, H)
	a = m.M
	if aZ < H {
		goto c
	}
	goto q
j:
	if l2 != 2 {
		goto y
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	goto f
k:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	E = 0
	aT = m.G1
	aU = Fn529(m, l3, Q, b+64, E, b+56, l2, s, aT+24399, E)
	a = m.M
	if aU < E {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
x:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto k
O:
	a3 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if a3 == 0 {
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if a4 == 0 {
		goto A
	}
	Z = j + 4
	if Z != 2 {
		j = Z
		k = k + 16
		goto N
	}
	goto f
C:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto r
	}
	a7 = m.G11
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, ad, a8)
	a = m.M
	if a9 != 0 {
		goto T
	}
	h = c
	i = 4388
	goto a
r:
	ae = Fn415(m, L)
	a = m.M
	if ae != 0 {
		d = ae
		goto l
	}
	h = c
	i = 4388
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
s:
	O = 4388
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		h = c
		i = O
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		h = c
		i = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	h = c
	i = O
	goto a
G:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	v = u
	goto s
D:
	be = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	bf = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[11])))
	if ak == N {
		v = d
		goto s
	}
	n = d
	g = ak
	o = N
	al = b + 68
	am = -2147483647
	goto H
J:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aw + 1
U:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ay = m.Env.PyObject_VectorcallMethod(m, bh, b+64, int32(-2147483647), ax)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto v
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if ay != 0 {
		w = e
		p = ay
		goto K
	}
	h = e
	i = 4389
	goto a
}
func Fn833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, b, P, aS, s, Q, C, R, D, S, E, aT, aU, F, T, G int32
	var U, t, aV, aW, aX, H, aY, aZ, V, I, J, W, a0, X, Y, K int32
	var j, k, a1, a2, a3, a4, Z, c, aa, ab, a5, L, a6, l, ac, ad int32
	var a7, a8, a9, ae, d, ba, bb, u, f, af, ag, ah, ai, bc, bd, aj int32
	var be, N, bf, ak, n, g, o, al, am, an, e, ao, ap, aq, ar, as int32
	var at, au, av, aw, ax, bg, bh, ay, az, aA, aB, aC, v, O, aD, aE int32
	var h, i, aF, w, p, aG, aH, x, aI, aJ, y, aK, aL, q, z, bi int32
	var bj, bk, A, aM, aN, B, aO, aP, aQ, r int32
	var bl int64
	_, _ = aX, bk
	aR = m.G0
	b = aR - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	P = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	bl = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
	if l3 == 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto j
	}
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto k
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 59479
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 24710
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, t+98279, b)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	aQ = m.G1
	Fn393(m, aQ+59429, 4404, aQ+1936)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aM {
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aN
	if aN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 59479
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 24710
	bi = m.G10
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, z+98279, b+32)
	a = m.M
	goto c
z:
	q = j + 2
	goto b
A:
	q = j + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 1
B:
	ab = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[9])))
	L = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[10])))
	a6 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, a5, L, a6)
	a = m.M
	if l == 0 {
		goto C
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		d = l
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ac + 1
	d = l
l:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = m.G43
	if ba != bb {
		goto D
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = af + 1
E:
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ag {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ag + 1
F:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto m
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	bc = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bd = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[11])))
	if aj == 0 {
		goto G
	}
	n = u
	g = aj
	o = f
	al = b + 64
	am = 2
H:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = an + 1
I:
	e = m.Env.PyObject_Vectorcall(m, n, al, am, g)
	a = m.M
	if o == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	if ap != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto n
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto o
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if e != 0 {
		goto J
	}
	h = c
	i = 4414
a:
	aF = m.G1
	Fn393(m, aF+59429, i, aF+1936)
	a = m.M
	w = h
	p = 0
K:
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		goto p
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aH
	if aH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ
	if aJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		r = p
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		r = p
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		r = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	r = p
	goto e
q:
	V = (2 - l2) & 3
	if V == 0 {
		K = l2
		goto L
	}
	I = l2
	J = b + 56 + l2<<2
	W = V
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a0 == 0 {
		q = I
		goto b
	}
	X = I + 1
	Y = W + -1
	if Y != 0 {
		I = X
		J = J + 4
		W = Y
		goto M
	}
	K = X
L:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = K
	k = b + 56 + K<<2
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a1 == 0 {
		q = j
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if a2 != 0 {
		goto O
	}
	q = j + 1
	goto b
w:
	H = 0
	aY = m.G1
	aZ = Fn529(m, l3, Q, b+64, H, b+56, l2, s, aY+59479, H)
	a = m.M
	if aZ < H {
		goto c
	}
	goto q
j:
	if l2 != 2 {
		goto y
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	goto f
k:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	E = 0
	aT = m.G1
	aU = Fn529(m, l3, Q, b+64, E, b+56, l2, s, aT+59479, E)
	a = m.M
	if aU < E {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
x:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto k
O:
	a3 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if a3 == 0 {
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if a4 == 0 {
		goto A
	}
	Z = j + 4
	if Z != 2 {
		j = Z
		k = k + 16
		goto N
	}
	goto f
C:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto r
	}
	a7 = m.G11
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, ad, a8)
	a = m.M
	if a9 != 0 {
		goto T
	}
	h = c
	i = 4414
	goto a
r:
	ae = Fn415(m, L)
	a = m.M
	if ae != 0 {
		d = ae
		goto l
	}
	h = c
	i = 4414
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
s:
	O = 4414
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		h = c
		i = O
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		h = c
		i = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	h = c
	i = O
	goto a
G:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	v = u
	goto s
D:
	be = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	bf = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[11])))
	if ak == N {
		v = d
		goto s
	}
	n = d
	g = ak
	o = N
	al = b + 68
	am = -2147483647
	goto H
J:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aw + 1
U:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ay = m.Env.PyObject_VectorcallMethod(m, bh, b+64, int32(-2147483647), ax)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto v
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if ay != 0 {
		w = e
		p = ay
		goto K
	}
	h = e
	i = 4415
	goto a
}
func Fn841(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, b, P, aS, s, Q, C, R, D, S, E, aT, aU, F, T, G int32
	var U, t, aV, aW, aX, H, aY, aZ, V, I, J, W, a0, X, Y, K int32
	var j, k, a1, a2, a3, a4, Z, c, aa, ab, a5, L, a6, l, ac, ad int32
	var a7, a8, a9, ae, d, ba, bb, u, f, af, ag, ah, ai, bc, bd, aj int32
	var be, N, bf, ak, n, g, o, al, am, an, e, ao, ap, aq, ar, as int32
	var at, au, av, aw, ax, bg, bh, ay, az, aA, aB, aC, v, O, aD, aE int32
	var h, i, aF, w, p, aG, aH, x, aI, aJ, y, aK, aL, q, z, bi int32
	var bj, bk, A, aM, aN, B, aO, aP, aQ, r int32
	var bl int64
	_, _ = aX, bk
	aR = m.G0
	b = aR - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	P = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	bl = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
	if l3 == 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto j
	}
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto k
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 58813
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 24710
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, t+98279, b)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	aQ = m.G1
	Fn393(m, aQ+58765, 4582, aQ+1936)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aM {
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aN
	if aN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 58813
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 24710
	bi = m.G10
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, z+98279, b+32)
	a = m.M
	goto c
z:
	q = j + 2
	goto b
A:
	q = j + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 1
B:
	ab = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[9])))
	L = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[10])))
	a6 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, a5, L, a6)
	a = m.M
	if l == 0 {
		goto C
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		d = l
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ac + 1
	d = l
l:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = m.G43
	if ba != bb {
		goto D
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = af + 1
E:
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ag {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ag + 1
F:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto m
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	bc = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bd = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[11])))
	if aj == 0 {
		goto G
	}
	n = u
	g = aj
	o = f
	al = b + 64
	am = 2
H:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = an + 1
I:
	e = m.Env.PyObject_Vectorcall(m, n, al, am, g)
	a = m.M
	if o == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	if ap != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto n
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto o
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if e != 0 {
		goto J
	}
	h = c
	i = 4601
a:
	aF = m.G1
	Fn393(m, aF+58765, i, aF+1936)
	a = m.M
	w = h
	p = 0
K:
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		goto p
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aH
	if aH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ
	if aJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		r = p
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		r = p
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		r = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	r = p
	goto e
q:
	V = (2 - l2) & 3
	if V == 0 {
		K = l2
		goto L
	}
	I = l2
	J = b + 56 + l2<<2
	W = V
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a0 == 0 {
		q = I
		goto b
	}
	X = I + 1
	Y = W + -1
	if Y != 0 {
		I = X
		J = J + 4
		W = Y
		goto M
	}
	K = X
L:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = K
	k = b + 56 + K<<2
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a1 == 0 {
		q = j
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if a2 != 0 {
		goto O
	}
	q = j + 1
	goto b
w:
	H = 0
	aY = m.G1
	aZ = Fn529(m, l3, Q, b+64, H, b+56, l2, s, aY+58813, H)
	a = m.M
	if aZ < H {
		goto c
	}
	goto q
j:
	if l2 != 2 {
		goto y
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	goto f
k:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	E = 0
	aT = m.G1
	aU = Fn529(m, l3, Q, b+64, E, b+56, l2, s, aT+58813, E)
	a = m.M
	if aU < E {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
x:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto k
O:
	a3 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if a3 == 0 {
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if a4 == 0 {
		goto A
	}
	Z = j + 4
	if Z != 2 {
		j = Z
		k = k + 16
		goto N
	}
	goto f
C:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto r
	}
	a7 = m.G11
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, ad, a8)
	a = m.M
	if a9 != 0 {
		goto T
	}
	h = c
	i = 4601
	goto a
r:
	ae = Fn415(m, L)
	a = m.M
	if ae != 0 {
		d = ae
		goto l
	}
	h = c
	i = 4601
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
s:
	O = 4601
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		h = c
		i = O
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		h = c
		i = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	h = c
	i = O
	goto a
G:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	v = u
	goto s
D:
	be = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	bf = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[11])))
	if ak == N {
		v = d
		goto s
	}
	n = d
	g = ak
	o = N
	al = b + 68
	am = -2147483647
	goto H
J:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aw + 1
U:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ay = m.Env.PyObject_VectorcallMethod(m, bh, b+64, int32(-2147483647), ax)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto v
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if ay != 0 {
		w = e
		p = ay
		goto K
	}
	h = e
	i = 4602
	goto a
}
func Fn842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, b, P, aS, s, Q, C, R, D, S, E, aT, aU, F, T, G int32
	var U, t, aV, aW, aX, H, aY, aZ, V, I, J, W, a0, X, Y, K int32
	var j, k, a1, a2, a3, a4, Z, c, aa, ab, a5, L, a6, l, ac, ad int32
	var a7, a8, a9, ae, d, ba, bb, u, f, af, ag, ah, ai, bc, bd, aj int32
	var be, N, bf, ak, n, g, o, al, am, an, e, ao, ap, aq, ar, as int32
	var at, au, av, aw, ax, bg, bh, ay, az, aA, aB, aC, v, O, aD, aE int32
	var h, i, aF, w, p, aG, aH, x, aI, aJ, y, aK, aL, q, z, bi int32
	var bj, bk, A, aM, aN, B, aO, aP, aQ, r int32
	var bl int64
	_, _ = aX, bk
	aR = m.G0
	b = aR - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	P = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	bl = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
	if l3 == 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto j
	}
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto k
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 58753
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 24710
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, t+98279, b)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	aQ = m.G1
	Fn393(m, aQ+58703, 4604, aQ+1936)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aM {
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aN
	if aN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 58753
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 24710
	bi = m.G10
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, z+98279, b+32)
	a = m.M
	goto c
z:
	q = j + 2
	goto b
A:
	q = j + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 1
B:
	ab = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[9])))
	L = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[10])))
	a6 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, a5, L, a6)
	a = m.M
	if l == 0 {
		goto C
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		d = l
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ac + 1
	d = l
l:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = m.G43
	if ba != bb {
		goto D
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = af + 1
E:
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ag {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ag + 1
F:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto m
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	bc = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bd = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[11])))
	if aj == 0 {
		goto G
	}
	n = u
	g = aj
	o = f
	al = b + 64
	am = 2
H:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = an + 1
I:
	e = m.Env.PyObject_Vectorcall(m, n, al, am, g)
	a = m.M
	if o == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	if ap != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto n
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto o
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if e != 0 {
		goto J
	}
	h = c
	i = 4616
a:
	aF = m.G1
	Fn393(m, aF+58703, i, aF+1936)
	a = m.M
	w = h
	p = 0
K:
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		goto p
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aH
	if aH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ
	if aJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		r = p
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		r = p
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		r = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	r = p
	goto e
q:
	V = (2 - l2) & 3
	if V == 0 {
		K = l2
		goto L
	}
	I = l2
	J = b + 56 + l2<<2
	W = V
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a0 == 0 {
		q = I
		goto b
	}
	X = I + 1
	Y = W + -1
	if Y != 0 {
		I = X
		J = J + 4
		W = Y
		goto M
	}
	K = X
L:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = K
	k = b + 56 + K<<2
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a1 == 0 {
		q = j
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if a2 != 0 {
		goto O
	}
	q = j + 1
	goto b
w:
	H = 0
	aY = m.G1
	aZ = Fn529(m, l3, Q, b+64, H, b+56, l2, s, aY+58753, H)
	a = m.M
	if aZ < H {
		goto c
	}
	goto q
j:
	if l2 != 2 {
		goto y
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	goto f
k:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	E = 0
	aT = m.G1
	aU = Fn529(m, l3, Q, b+64, E, b+56, l2, s, aT+58753, E)
	a = m.M
	if aU < E {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
x:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto k
O:
	a3 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if a3 == 0 {
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if a4 == 0 {
		goto A
	}
	Z = j + 4
	if Z != 2 {
		j = Z
		k = k + 16
		goto N
	}
	goto f
C:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto r
	}
	a7 = m.G11
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, ad, a8)
	a = m.M
	if a9 != 0 {
		goto T
	}
	h = c
	i = 4616
	goto a
r:
	ae = Fn415(m, L)
	a = m.M
	if ae != 0 {
		d = ae
		goto l
	}
	h = c
	i = 4616
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
s:
	O = 4616
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		h = c
		i = O
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		h = c
		i = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	h = c
	i = O
	goto a
G:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	v = u
	goto s
D:
	be = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	bf = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[11])))
	if ak == N {
		v = d
		goto s
	}
	n = d
	g = ak
	o = N
	al = b + 68
	am = -2147483647
	goto H
J:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aw + 1
U:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ay = m.Env.PyObject_VectorcallMethod(m, bh, b+64, int32(-2147483647), ax)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto v
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if ay != 0 {
		w = e
		p = ay
		goto K
	}
	h = e
	i = 4617
	goto a
}
func Fn843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, b, P, aS, s, Q, C, R, D, S, E, aT, aU, F, T, G int32
	var U, t, aV, aW, aX, H, aY, aZ, V, I, J, W, a0, X, Y, K int32
	var j, k, a1, a2, a3, a4, Z, c, aa, ab, a5, L, a6, l, ac, ad int32
	var a7, a8, a9, ae, d, ba, bb, u, f, af, ag, ah, ai, bc, bd, aj int32
	var be, N, bf, ak, n, g, o, al, am, an, e, ao, ap, aq, ar, as int32
	var at, au, av, aw, ax, bg, bh, ay, az, aA, aB, aC, v, O, aD, aE int32
	var h, i, aF, w, p, aG, aH, x, aI, aJ, y, aK, aL, q, z, bi int32
	var bj, bk, A, aM, aN, B, aO, aP, aQ, r int32
	var bl int64
	_, _ = aX, bk
	aR = m.G0
	b = aR - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	P = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	bl = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
	if l3 == 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto j
	}
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto k
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 43858
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 24710
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, t+98279, b)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	aQ = m.G1
	Fn393(m, aQ+43813, 4619, aQ+1936)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aM {
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aN
	if aN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 43858
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 24710
	bi = m.G10
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, z+98279, b+32)
	a = m.M
	goto c
z:
	q = j + 2
	goto b
A:
	q = j + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 1
B:
	ab = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[9])))
	L = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[10])))
	a6 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, a5, L, a6)
	a = m.M
	if l == 0 {
		goto C
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		d = l
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ac + 1
	d = l
l:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = m.G43
	if ba != bb {
		goto D
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = af + 1
E:
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ag {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ag + 1
F:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto m
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	bc = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bd = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[11])))
	if aj == 0 {
		goto G
	}
	n = u
	g = aj
	o = f
	al = b + 64
	am = 2
H:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = an + 1
I:
	e = m.Env.PyObject_Vectorcall(m, n, al, am, g)
	a = m.M
	if o == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	if ap != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto n
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto o
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if e != 0 {
		goto J
	}
	h = c
	i = 4632
a:
	aF = m.G1
	Fn393(m, aF+43813, i, aF+1936)
	a = m.M
	w = h
	p = 0
K:
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		goto p
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aH
	if aH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ
	if aJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		r = p
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		r = p
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		r = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	r = p
	goto e
q:
	V = (2 - l2) & 3
	if V == 0 {
		K = l2
		goto L
	}
	I = l2
	J = b + 56 + l2<<2
	W = V
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a0 == 0 {
		q = I
		goto b
	}
	X = I + 1
	Y = W + -1
	if Y != 0 {
		I = X
		J = J + 4
		W = Y
		goto M
	}
	K = X
L:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = K
	k = b + 56 + K<<2
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a1 == 0 {
		q = j
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if a2 != 0 {
		goto O
	}
	q = j + 1
	goto b
w:
	H = 0
	aY = m.G1
	aZ = Fn529(m, l3, Q, b+64, H, b+56, l2, s, aY+43858, H)
	a = m.M
	if aZ < H {
		goto c
	}
	goto q
j:
	if l2 != 2 {
		goto y
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	goto f
k:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	E = 0
	aT = m.G1
	aU = Fn529(m, l3, Q, b+64, E, b+56, l2, s, aT+43858, E)
	a = m.M
	if aU < E {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
x:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto k
O:
	a3 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if a3 == 0 {
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if a4 == 0 {
		goto A
	}
	Z = j + 4
	if Z != 2 {
		j = Z
		k = k + 16
		goto N
	}
	goto f
C:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto r
	}
	a7 = m.G11
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, ad, a8)
	a = m.M
	if a9 != 0 {
		goto T
	}
	h = c
	i = 4632
	goto a
r:
	ae = Fn415(m, L)
	a = m.M
	if ae != 0 {
		d = ae
		goto l
	}
	h = c
	i = 4632
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
s:
	O = 4632
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		h = c
		i = O
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		h = c
		i = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	h = c
	i = O
	goto a
G:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	v = u
	goto s
D:
	be = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	bf = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[11])))
	if ak == N {
		v = d
		goto s
	}
	n = d
	g = ak
	o = N
	al = b + 68
	am = -2147483647
	goto H
J:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aw + 1
U:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ay = m.Env.PyObject_VectorcallMethod(m, bh, b+64, int32(-2147483647), ax)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto v
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if ay != 0 {
		w = e
		p = ay
		goto K
	}
	h = e
	i = 4633
	goto a
}
func Fn845(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, b, P, aS, s, Q, C, R, D, S, E, aT, aU, F, T, G int32
	var U, t, aV, aW, aX, H, aY, aZ, V, I, J, W, a0, X, Y, K int32
	var j, k, a1, a2, a3, a4, Z, c, aa, ab, a5, L, a6, l, ac, ad int32
	var a7, a8, a9, ae, d, ba, bb, u, f, af, ag, ah, ai, bc, bd, aj int32
	var be, N, bf, ak, n, g, o, al, am, an, e, ao, ap, aq, ar, as int32
	var at, au, av, aw, ax, bg, bh, ay, az, aA, aB, aC, v, O, aD, aE int32
	var h, i, aF, w, p, aG, aH, x, aI, aJ, y, aK, aL, q, z, bi int32
	var bj, bk, A, aM, aN, B, aO, aP, aQ, r int32
	var bl int64
	_, _ = aX, bk
	aR = m.G0
	b = aR - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	P = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	bl = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
	if l3 == 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto j
	}
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto k
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 43777
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 24710
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, t+98279, b)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	aQ = m.G1
	Fn393(m, aQ+43731, 4658, aQ+1936)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aM {
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aN
	if aN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 43777
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 24710
	bi = m.G10
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, z+98279, b+32)
	a = m.M
	goto c
z:
	q = j + 2
	goto b
A:
	q = j + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 1
B:
	ab = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[9])))
	L = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[10])))
	a6 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, a5, L, a6)
	a = m.M
	if l == 0 {
		goto C
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		d = l
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ac + 1
	d = l
l:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = m.G43
	if ba != bb {
		goto D
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = af + 1
E:
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ag {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ag + 1
F:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto m
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	bc = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bd = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[11])))
	if aj == 0 {
		goto G
	}
	n = u
	g = aj
	o = f
	al = b + 64
	am = 2
H:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = an + 1
I:
	e = m.Env.PyObject_Vectorcall(m, n, al, am, g)
	a = m.M
	if o == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	if ap != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto n
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto o
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if e != 0 {
		goto J
	}
	h = c
	i = 4670
a:
	aF = m.G1
	Fn393(m, aF+43731, i, aF+1936)
	a = m.M
	w = h
	p = 0
K:
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		goto p
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aH
	if aH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ
	if aJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		r = p
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		r = p
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		r = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	r = p
	goto e
q:
	V = (2 - l2) & 3
	if V == 0 {
		K = l2
		goto L
	}
	I = l2
	J = b + 56 + l2<<2
	W = V
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a0 == 0 {
		q = I
		goto b
	}
	X = I + 1
	Y = W + -1
	if Y != 0 {
		I = X
		J = J + 4
		W = Y
		goto M
	}
	K = X
L:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = K
	k = b + 56 + K<<2
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a1 == 0 {
		q = j
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if a2 != 0 {
		goto O
	}
	q = j + 1
	goto b
w:
	H = 0
	aY = m.G1
	aZ = Fn529(m, l3, Q, b+64, H, b+56, l2, s, aY+43777, H)
	a = m.M
	if aZ < H {
		goto c
	}
	goto q
j:
	if l2 != 2 {
		goto y
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	goto f
k:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	E = 0
	aT = m.G1
	aU = Fn529(m, l3, Q, b+64, E, b+56, l2, s, aT+43777, E)
	a = m.M
	if aU < E {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
x:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto k
O:
	a3 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if a3 == 0 {
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if a4 == 0 {
		goto A
	}
	Z = j + 4
	if Z != 2 {
		j = Z
		k = k + 16
		goto N
	}
	goto f
C:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto r
	}
	a7 = m.G11
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, ad, a8)
	a = m.M
	if a9 != 0 {
		goto T
	}
	h = c
	i = 4670
	goto a
r:
	ae = Fn415(m, L)
	a = m.M
	if ae != 0 {
		d = ae
		goto l
	}
	h = c
	i = 4670
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
s:
	O = 4670
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		h = c
		i = O
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		h = c
		i = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	h = c
	i = O
	goto a
G:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	v = u
	goto s
D:
	be = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	bf = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[11])))
	if ak == N {
		v = d
		goto s
	}
	n = d
	g = ak
	o = N
	al = b + 68
	am = -2147483647
	goto H
J:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aw + 1
U:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ay = m.Env.PyObject_VectorcallMethod(m, bh, b+64, int32(-2147483647), ax)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto v
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if ay != 0 {
		w = e
		p = ay
		goto K
	}
	h = e
	i = 4671
	goto a
}
func Fn846(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, b, P, aS, s, Q, C, R, D, S, E, aT, aU, F, T, G int32
	var U, t, aV, aW, aX, H, aY, aZ, V, I, J, W, a0, X, Y, K int32
	var j, k, a1, a2, a3, a4, Z, c, aa, ab, a5, L, a6, l, ac, ad int32
	var a7, a8, a9, ae, d, ba, bb, u, f, af, ag, ah, ai, bc, bd, aj int32
	var be, N, bf, ak, n, g, o, al, am, an, e, ao, ap, aq, ar, as int32
	var at, au, av, aw, ax, bg, bh, ay, az, aA, aB, aC, v, O, aD, aE int32
	var h, i, aF, w, p, aG, aH, x, aI, aJ, y, aK, aL, q, z, bi int32
	var bj, bk, A, aM, aN, B, aO, aP, aQ, r int32
	var bl int64
	_, _ = aX, bk
	aR = m.G0
	b = aR - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	P = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	bl = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
	if l3 == 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto j
	}
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto k
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 73415
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 24710
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, t+98279, b)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	aQ = m.G1
	Fn393(m, aQ+73367, 4673, aQ+1936)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aM {
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aN
	if aN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 73415
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 24710
	bi = m.G10
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, z+98279, b+32)
	a = m.M
	goto c
z:
	q = j + 2
	goto b
A:
	q = j + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 1
B:
	ab = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[9])))
	L = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[10])))
	a6 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, a5, L, a6)
	a = m.M
	if l == 0 {
		goto C
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		d = l
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ac + 1
	d = l
l:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = m.G43
	if ba != bb {
		goto D
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = af + 1
E:
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ag {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ag + 1
F:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto m
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	bc = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bd = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[11])))
	if aj == 0 {
		goto G
	}
	n = u
	g = aj
	o = f
	al = b + 64
	am = 2
H:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = an + 1
I:
	e = m.Env.PyObject_Vectorcall(m, n, al, am, g)
	a = m.M
	if o == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	if ap != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto n
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto o
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if e != 0 {
		goto J
	}
	h = c
	i = 4687
a:
	aF = m.G1
	Fn393(m, aF+73367, i, aF+1936)
	a = m.M
	w = h
	p = 0
K:
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		goto p
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aH
	if aH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ
	if aJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		r = p
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		r = p
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		r = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	r = p
	goto e
q:
	V = (2 - l2) & 3
	if V == 0 {
		K = l2
		goto L
	}
	I = l2
	J = b + 56 + l2<<2
	W = V
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a0 == 0 {
		q = I
		goto b
	}
	X = I + 1
	Y = W + -1
	if Y != 0 {
		I = X
		J = J + 4
		W = Y
		goto M
	}
	K = X
L:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = K
	k = b + 56 + K<<2
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a1 == 0 {
		q = j
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if a2 != 0 {
		goto O
	}
	q = j + 1
	goto b
w:
	H = 0
	aY = m.G1
	aZ = Fn529(m, l3, Q, b+64, H, b+56, l2, s, aY+73415, H)
	a = m.M
	if aZ < H {
		goto c
	}
	goto q
j:
	if l2 != 2 {
		goto y
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	goto f
k:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	E = 0
	aT = m.G1
	aU = Fn529(m, l3, Q, b+64, E, b+56, l2, s, aT+73415, E)
	a = m.M
	if aU < E {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
x:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto k
O:
	a3 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if a3 == 0 {
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if a4 == 0 {
		goto A
	}
	Z = j + 4
	if Z != 2 {
		j = Z
		k = k + 16
		goto N
	}
	goto f
C:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto r
	}
	a7 = m.G11
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, ad, a8)
	a = m.M
	if a9 != 0 {
		goto T
	}
	h = c
	i = 4687
	goto a
r:
	ae = Fn415(m, L)
	a = m.M
	if ae != 0 {
		d = ae
		goto l
	}
	h = c
	i = 4687
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
s:
	O = 4687
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		h = c
		i = O
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		h = c
		i = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	h = c
	i = O
	goto a
G:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	v = u
	goto s
D:
	be = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	bf = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[11])))
	if ak == N {
		v = d
		goto s
	}
	n = d
	g = ak
	o = N
	al = b + 68
	am = -2147483647
	goto H
J:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aw + 1
U:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ay = m.Env.PyObject_VectorcallMethod(m, bh, b+64, int32(-2147483647), ax)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto v
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if ay != 0 {
		w = e
		p = ay
		goto K
	}
	h = e
	i = 4688
	goto a
}
func Fn847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, b, P, aS, s, Q, C, R, D, S, E, aT, aU, F, T, G int32
	var U, t, aV, aW, aX, H, aY, aZ, V, I, J, W, a0, X, Y, K int32
	var j, k, a1, a2, a3, a4, Z, c, aa, ab, a5, L, a6, l, ac, ad int32
	var a7, a8, a9, ae, d, ba, bb, u, f, af, ag, ah, ai, bc, bd, aj int32
	var be, N, bf, ak, n, g, o, al, am, an, e, ao, ap, aq, ar, as int32
	var at, au, av, aw, ax, bg, bh, ay, az, aA, aB, aC, v, O, aD, aE int32
	var h, i, aF, w, p, aG, aH, x, aI, aJ, y, aK, aL, q, z, bi int32
	var bj, bk, A, aM, aN, B, aO, aP, aQ, r int32
	var bl int64
	_, _ = aX, bk
	aR = m.G0
	b = aR - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	P = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	bl = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
	if l3 == 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto j
	}
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto k
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 43723
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 24710
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, t+98279, b)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	aQ = m.G1
	Fn393(m, aQ+43677, 4690, aQ+1936)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aM {
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aN
	if aN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 43723
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 24710
	bi = m.G10
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, z+98279, b+32)
	a = m.M
	goto c
z:
	q = j + 2
	goto b
A:
	q = j + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 1
B:
	ab = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[9])))
	L = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[10])))
	a6 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, a5, L, a6)
	a = m.M
	if l == 0 {
		goto C
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		d = l
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ac + 1
	d = l
l:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = m.G43
	if ba != bb {
		goto D
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = af + 1
E:
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ag {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ag + 1
F:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto m
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	bc = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bd = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[11])))
	if aj == 0 {
		goto G
	}
	n = u
	g = aj
	o = f
	al = b + 64
	am = 2
H:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = an + 1
I:
	e = m.Env.PyObject_Vectorcall(m, n, al, am, g)
	a = m.M
	if o == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	if ap != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto n
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto o
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if e != 0 {
		goto J
	}
	h = c
	i = 4703
a:
	aF = m.G1
	Fn393(m, aF+43677, i, aF+1936)
	a = m.M
	w = h
	p = 0
K:
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		goto p
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aH
	if aH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ
	if aJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		r = p
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		r = p
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		r = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	r = p
	goto e
q:
	V = (2 - l2) & 3
	if V == 0 {
		K = l2
		goto L
	}
	I = l2
	J = b + 56 + l2<<2
	W = V
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a0 == 0 {
		q = I
		goto b
	}
	X = I + 1
	Y = W + -1
	if Y != 0 {
		I = X
		J = J + 4
		W = Y
		goto M
	}
	K = X
L:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = K
	k = b + 56 + K<<2
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a1 == 0 {
		q = j
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if a2 != 0 {
		goto O
	}
	q = j + 1
	goto b
w:
	H = 0
	aY = m.G1
	aZ = Fn529(m, l3, Q, b+64, H, b+56, l2, s, aY+43723, H)
	a = m.M
	if aZ < H {
		goto c
	}
	goto q
j:
	if l2 != 2 {
		goto y
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	goto f
k:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	E = 0
	aT = m.G1
	aU = Fn529(m, l3, Q, b+64, E, b+56, l2, s, aT+43723, E)
	a = m.M
	if aU < E {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
x:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto k
O:
	a3 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if a3 == 0 {
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if a4 == 0 {
		goto A
	}
	Z = j + 4
	if Z != 2 {
		j = Z
		k = k + 16
		goto N
	}
	goto f
C:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto r
	}
	a7 = m.G11
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, ad, a8)
	a = m.M
	if a9 != 0 {
		goto T
	}
	h = c
	i = 4703
	goto a
r:
	ae = Fn415(m, L)
	a = m.M
	if ae != 0 {
		d = ae
		goto l
	}
	h = c
	i = 4703
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
s:
	O = 4703
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		h = c
		i = O
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		h = c
		i = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	h = c
	i = O
	goto a
G:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	v = u
	goto s
D:
	be = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	bf = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[11])))
	if ak == N {
		v = d
		goto s
	}
	n = d
	g = ak
	o = N
	al = b + 68
	am = -2147483647
	goto H
J:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aw + 1
U:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ay = m.Env.PyObject_VectorcallMethod(m, bh, b+64, int32(-2147483647), ax)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto v
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if ay != 0 {
		w = e
		p = ay
		goto K
	}
	h = e
	i = 4704
	goto a
}
func Fn849(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, b, P, aS, s, Q, C, R, D, S, E, aT, aU, F, T, G int32
	var U, t, aV, aW, aX, H, aY, aZ, V, I, J, W, a0, X, Y, K int32
	var j, k, a1, a2, a3, a4, Z, c, aa, ab, a5, L, a6, l, ac, ad int32
	var a7, a8, a9, ae, d, ba, bb, u, f, af, ag, ah, ai, bc, bd, aj int32
	var be, N, bf, ak, n, g, o, al, am, an, e, ao, ap, aq, ar, as int32
	var at, au, av, aw, ax, bg, bh, ay, az, aA, aB, aC, v, O, aD, aE int32
	var h, i, aF, w, p, aG, aH, x, aI, aJ, y, aK, aL, q, z, bi int32
	var bj, bk, A, aM, aN, B, aO, aP, aQ, r int32
	var bl int64
	_, _ = aX, bk
	aR = m.G0
	b = aR - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	P = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	bl = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
	if l3 == 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto j
	}
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto k
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 39225
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 24710
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, t+98279, b)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	aQ = m.G1
	Fn393(m, aQ+39179, 4728, aQ+1936)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aM {
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aN
	if aN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 39225
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 24710
	bi = m.G10
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, z+98279, b+32)
	a = m.M
	goto c
z:
	q = j + 2
	goto b
A:
	q = j + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 1
B:
	ab = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[9])))
	L = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[10])))
	a6 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, a5, L, a6)
	a = m.M
	if l == 0 {
		goto C
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		d = l
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ac + 1
	d = l
l:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = m.G43
	if ba != bb {
		goto D
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = af + 1
E:
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ag {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ag + 1
F:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto m
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	bc = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bd = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[11])))
	if aj == 0 {
		goto G
	}
	n = u
	g = aj
	o = f
	al = b + 64
	am = 2
H:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = an + 1
I:
	e = m.Env.PyObject_Vectorcall(m, n, al, am, g)
	a = m.M
	if o == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	if ap != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto n
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto o
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if e != 0 {
		goto J
	}
	h = c
	i = 4742
a:
	aF = m.G1
	Fn393(m, aF+39179, i, aF+1936)
	a = m.M
	w = h
	p = 0
K:
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		goto p
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aH
	if aH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ
	if aJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		r = p
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		r = p
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		r = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	r = p
	goto e
q:
	V = (2 - l2) & 3
	if V == 0 {
		K = l2
		goto L
	}
	I = l2
	J = b + 56 + l2<<2
	W = V
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a0 == 0 {
		q = I
		goto b
	}
	X = I + 1
	Y = W + -1
	if Y != 0 {
		I = X
		J = J + 4
		W = Y
		goto M
	}
	K = X
L:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = K
	k = b + 56 + K<<2
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a1 == 0 {
		q = j
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if a2 != 0 {
		goto O
	}
	q = j + 1
	goto b
w:
	H = 0
	aY = m.G1
	aZ = Fn529(m, l3, Q, b+64, H, b+56, l2, s, aY+39225, H)
	a = m.M
	if aZ < H {
		goto c
	}
	goto q
j:
	if l2 != 2 {
		goto y
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	goto f
k:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	E = 0
	aT = m.G1
	aU = Fn529(m, l3, Q, b+64, E, b+56, l2, s, aT+39225, E)
	a = m.M
	if aU < E {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
x:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto k
O:
	a3 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if a3 == 0 {
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if a4 == 0 {
		goto A
	}
	Z = j + 4
	if Z != 2 {
		j = Z
		k = k + 16
		goto N
	}
	goto f
C:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto r
	}
	a7 = m.G11
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, ad, a8)
	a = m.M
	if a9 != 0 {
		goto T
	}
	h = c
	i = 4742
	goto a
r:
	ae = Fn415(m, L)
	a = m.M
	if ae != 0 {
		d = ae
		goto l
	}
	h = c
	i = 4742
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
s:
	O = 4742
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		h = c
		i = O
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		h = c
		i = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	h = c
	i = O
	goto a
G:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	v = u
	goto s
D:
	be = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	bf = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[11])))
	if ak == N {
		v = d
		goto s
	}
	n = d
	g = ak
	o = N
	al = b + 68
	am = -2147483647
	goto H
J:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aw + 1
U:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ay = m.Env.PyObject_VectorcallMethod(m, bh, b+64, int32(-2147483647), ax)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto v
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if ay != 0 {
		w = e
		p = ay
		goto K
	}
	h = e
	i = 4743
	goto a
}
func Fn1108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, P, aU, s, Q, G, R, H, S, aV, aW, I, T, J, U int32
	var t, aX, aY, aZ, a0, a1, V, K, L, W, a2, X, Y, N, g, h int32
	var a3, a4, a5, a6, Z, aa, u, O, v, ab, a7, ac, ad, k, a8, a9 int32
	var ae, af, ag, ah, ai, c, aj, w, ak, d, al, x, am, ba, an, ao int32
	var f, bb, bc, ap, aq, ar, as, e, at, au, bd, l, be, bf, bg, bh int32
	var bi, n, av, aw, bj, bk, ax, ay, az, aA, aB, o, y, aC, aD, aE int32
	var aF, aG, i, j, aH, z, p, aI, aJ, A, aK, aL, B, aM, aN, q int32
	var C, bl, bm, bn, D, aO, aP, E, aQ, aR, aS, r int32
	var bo, F int64
	_, _, _, _ = aZ, a8, bb, bn
	aT = m.G0
	b = aT - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	P = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aU
	bo = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bo
	if l3 == 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto j
	}
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto k
	case 2:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 41676
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 24710
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, t+98279, b)
	a = m.M
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	aS = m.G1
	Fn941(m, aS+41656, 93, aS+825)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aO {
		goto d
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aP
	if aP != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 41676
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 24710
	bl = m.G10
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, C+98279, b+32)
	a = m.M
	goto c
x:
	q = g + 2
	goto a
y:
	q = g + 3
	goto a
f:
	aa = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[22])))
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[23])))
	if ab < 1 {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if a7 != 12 {
		goto l
	}
	ac = m.G1
	ad = ab + -1
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[23]))) = ad
	k = *(*int32)(unsafe.Add(a, uint32(ac+779428+ad<<2)+1072))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	a8 = m.Env.PyObject_Init(m, k, u)
	a = m.M
	m.Env.PyObject_GC_Track(m, k)
	a = m.M
	c = k
z:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	aj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aj {
		d = v
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aj + 1
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ak {
		d = w
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ak + 1
	d = w
m:
	al = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[24])))
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[25])))
	if am < 1 {
		goto n
	}
	ba = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if ba != 32 {
		goto n
	}
	an = m.G1
	ao = am + -1
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[25]))) = ao
	f = *(*int32)(unsafe.Add(a, uint32(an+779428+ao<<2)+1108))
	F = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = F
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(f))) = F
	bb = m.Env.PyObject_Init(m, f, x)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	e = f
A:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = at + 1
B:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = O
	au = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < au {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = au + 1
C:
	bd = m.G2
	l = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[26])))
	bf = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[27])))
	bg = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[28])))
	bh = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[29])))
	bi = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[30])))
	n = Fn1082(m, be, bd+427, bf, e, bg, bh, bi)
	a = m.M
	if n == 0 {
		o = e
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto o
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	ax = m.Env.PyObject_VectorcallMethod(m, bk, b+56, int32(-2147483646), int32(0))
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto p
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aA {
		goto q
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aB
	if aB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	if ax != 0 {
		z = c
		p = ax
		goto D
	}
	i = c
	j = 94
b:
	aH = m.G1
	Fn941(m, aH+41656, j, aH+825)
	a = m.M
	z = i
	p = 0
D:
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aI {
		goto r
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aJ
	if aJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
r:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		goto i
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		r = p
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aM {
		r = p
		goto e
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aN
	if aN != 0 {
		r = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	r = p
	goto e
s:
	V = (2 - l2) & 3
	if V == 0 {
		N = l2
		goto E
	}
	K = l2
	L = b + 72 + l2<<2
	W = V
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(L)))
	if a2 == 0 {
		q = K
		goto a
	}
	X = K + 1
	Y = W + -1
	if Y != 0 {
		K = X
		L = L + 4
		W = Y
		goto F
	}
	N = X
E:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = N
	h = b + 72 + N<<2
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a3 == 0 {
		q = g
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if a4 != 0 {
		goto H
	}
	q = g + 1
	goto a
u:
	a0 = m.G1
	a1 = Fn1073(m, l3, Q, b+56, b+72, l2, s, a0+41676)
	a = m.M
	if a1 < 0 {
		goto c
	}
	goto s
j:
	if l2 != 2 {
		goto w
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < T {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = T + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < U {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = U + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	goto f
k:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	aV = m.G1
	aW = Fn1073(m, l3, Q, b+56, b+72, l2, s, aV+41676)
	a = m.M
	if aW < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
v:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < R {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = R + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto k
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if a5 == 0 {
		goto x
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if a6 == 0 {
		goto y
	}
	Z = g + 4
	if Z != 2 {
		g = Z
		h = h + 16
		goto G
	}
	goto f
l:
	a9 = *(*int32)(unsafe.Add(a, uint32(u)+152))
	ae = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, u, 0)
	a = m.M
	if ae != 0 {
		c = ae
		goto z
	}
	af = 93
	ag = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ah {
		i = ag
		j = af
		goto b
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah + 1
	i = ai
	j = af
	goto b
h:
	y = 94
	aC = m.G1
	Fn941(m, aC+28422, y, aC+825)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto t
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aE
	if aE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		i = c
		j = y
		goto b
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		i = c
		j = y
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = c
	j = y
	goto b
n:
	bc = *(*int32)(unsafe.Add(a, uint32(x)+152))
	ap = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, x, 0)
	a = m.M
	if ap != 0 {
		e = ap
		goto A
	}
	aq = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
		o = aq
		goto h
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	o = as
	goto h
}
func Fn2561(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aP, b, aQ, G, H, Q, aR, aS, i, v, aT, aU, aV, w, R int32
	var l, S, aW, I, aX, r, T, x, aY, aZ, a0, U, V, W, a1, a2 int32
	var a3, X, g, a4, a5, J, K, Y, Z, aa, ab, s, ac, n, ad, o int32
	var ae, af, ag, ah, ai, a6, a7, d, aj, ak, a8, al, a9, am, ba, bb int32
	var h, bc, an, bd, ao, be, bf, c, ap, aq, L, bg, ar, as, bh, bi int32
	var bj, bk, bl, bm, bn, bo, bp, bq, br, y, bs, z, N, at, e, bt int32
	var bu, bv, f, au, O, bw, bx, by, av, bz, bA, aw, ax, ay, az, aA int32
	var A, aB, aC, aD, aE, t, B, C, aF, aG, D, E, aH, aI, p, q int32
	var aJ, j, k, aK, aL, F, aM, aN, aO, u int32
	var bB int64
	_, _ = aV, a0
	P = 0
	aP = m.G0
	b = aP - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	aQ = m.G1
	bB = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bB
	if l3 == P {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto a
	}
	if G == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 29472
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 98896
	aY = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, x+98279, b)
	a = m.M
a:
	aO = m.G1
	Fn2500(m, aO+29451, 64, aO+1554)
	a = m.M
	u = 0
c:
	m.G0 = b + 96
	return u
d:
	if j == 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	if aL != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F == 0 {
		u = k
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aM {
		u = k
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aN
	if aN != 0 {
		u = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	u = k
	goto c
b:
	aJ = m.G1
	Fn2500(m, aJ+29451, q, aJ+1554)
	a = m.M
	j = p
	k = 0
	goto d
f:
	p = 0
	q = 66
	goto b
g:
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a5 = m.G43
	if a4 == a5 {
		goto x
	}
	s = g
	ac = b + 68
	n = 0
	ad = -2147483647
y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	o = Fn2499(m, s, ac, ad)
	a = m.M
	if n == 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto h
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ag {
		goto m
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ah
	if ah != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	if o == 0 {
		goto f
	}
	ai = 0
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[35])))
	d = m.Env.PyUnicode_Join(m, a7, o)
	a = m.M
	if d != 0 {
		goto z
	}
	t = o
	B = 66
	C = ai
n:
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aF {
		goto o
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aG
	if aG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	if C == 0 {
		p = d
		q = B
		goto b
	}
	D = B
	E = C
A:
	aH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aH {
		p = d
		q = D
		goto b
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aI
	if aI != 0 {
		p = d
		q = D
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	p = d
	q = D
	goto b
B:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto C
	}
	a1 = m.G11
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_GivenExceptionMatches(m, W, a2)
	a = m.M
	if a3 == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
C:
	X = Fn2506(m, I)
	a = m.M
	if X == 0 {
		goto f
	}
	g = X
	goto g
D:
	if i == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
i:
	S = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[33])))
	I = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[34])))
	aX = *(*int32)(unsafe.Add(a, uint32(I)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, aW, I, aX)
	a = m.M
	if r == 0 {
		goto B
	}
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < T {
		g = r
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = T + 1
	g = r
	goto g
k:
	if l2 != 1 {
		goto w
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < R {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = R + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	l = w
	goto i
l:
	aR = m.G1
	aS = Fn2540(m, l3, l1+l2<<2, b+64, b+60, l2, G, aR+29472)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aS < 0 {
		goto D
	}
	if l2 != 0 {
		l = i
		goto i
	}
	if i != 0 {
		l = i
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 29472
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 98896
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, v+98279, b+32)
	a = m.M
	goto a
v:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Q {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Q + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto l
x:
	J = *(*int32)(unsafe.Add(a, uint32(g)+8))
	K = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Y {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Y + 1
G:
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Z {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
H:
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	s = J
	ac = b + 64
	n = K
	ad = 2
	goto y
z:
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aj {
		goto q
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ak
	if ak != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	a8 = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[36])))
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	am = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if am == 0 {
		goto I
	}
	ba = m.T0[am].(func(*base.Module, int32, int32) int32)(m, l, al)
	a = m.M
	h = ba
J:
	if h != 0 {
		goto K
	}
	p = d
	q = 67
	goto b
I:
	bb = m.Env.PyObject_GetAttr(m, l, al)
	a = m.M
	h = bb
	goto J
K:
	bc = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[37])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if ao == 0 {
		goto L
	}
	be = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, h, an)
	a = m.M
	c = be
M:
	if c != 0 {
		goto N
	}
	D = 67
	E = h
	goto A
L:
	bf = m.Env.PyObject_GetAttr(m, h, an)
	a = m.M
	c = bf
	goto M
N:
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		goto r
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bg = m.G17
	if L != bg {
		goto O
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if ar <= 1073741823 {
		goto P
	}
	e = c
j:
	bt = m.G5
	if d != bt {
		f = d
		goto Q
	}
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[38])))
	f = bv
Q:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = au + 1
R:
	O = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	av = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	bz = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aw = 25
	ax = 31
	ay = 2
	az = 7
	aA = *(*int32)(unsafe.Add(a, uint32(e)+16))
	A = Fn2550(m, b+64, 5, bz+bA+3, av<<(uint(aw)%32)>>(uint(ax)%32)+int32(uint32(av)>>(uint(ay)%32))&az|(aA<<(uint(aw)%32)>>(uint(ax)%32)+int32(uint32(aA)>>(uint(ay)%32))&az))
	a = m.M
	if A != 0 {
		goto S
	}
	t = f
	B = 67
	C = e
	goto n
s:
	if 1073741823 < N {
		e = z
		goto j
	}
	at = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		e = z
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = z
	goto j
O:
	bh = m.G36
	if L != bh {
		goto T
	}
	bi = m.G36
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+44))
	bk = m.T0[bj].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	y = bk
t:
	if y != 0 {
		goto U
	}
	t = c
	B = 67
	C = ai
	goto n
P:
	as = ar + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	z = c
	N = as
	goto s
T:
	bl = m.G35
	if L == bl {
		bm = m.G35
		bn = *(*int32)(unsafe.Add(a, uint32(bm)+44))
		bo = m.T0[bn].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		y = bo
		goto t
	}
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[41])))
	br = m.Env.PyObject_Format(m, c, bq)
	a = m.M
	y = br
	goto t
U:
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	z = y
	N = bs
	goto s
S:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto u
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		j = d
		k = A
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		j = d
		k = A
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = d
	k = A
	goto d
}
func Fn2757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, aK, b, K, o, L, x, N, y, O, z, P, A, aL, aM, B int32
	var Q, C, R, D, S, p, aN, aO, aP, E, aQ, aR, T, U, F, G int32
	var aS, H, I, e, f, aT, aU, aV, aW, V, c, W, j, k, aX, X int32
	var aY, Y, aZ, a0, d, a1, Z, a2, aa, a3, a4, g, ab, ac, a5, a6 int32
	var q, ad, ae, af, ag, ah, ai, aj, ak, a7, a8, r, al, am, an, ao int32
	var ap, aq, ar, as, at, s, au, av, h, aw, i, ax, ay, az, aA, aB int32
	var aC, l, t, a9, ba, bb, u, aD, aE, v, aF, aG, w, aH, aI, aJ int32
	var n int32
	var bc, bd int64
	_, _ = aP, bb
	J = 0
	aK = m.G0
	b = aK - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	K = m.G1
	bc = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bd
	if l3 == J {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
		goto j
	}
	L = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 6185
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 24710
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, p+98279, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if v == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		goto g
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aG
	if aG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		goto h
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aI
	if aI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aJ = m.G1
	Fn2586(m, aJ+6137, 234, aJ+1061)
	a = m.M
	n = 0
e:
	m.G0 = b + 96
	return n
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if u == 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aD {
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aE
	if aE != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 6185
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 24710
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, t+98279, b+32)
	a = m.M
	goto c
A:
	l = f + 2
	goto a
B:
	l = f + 3
	goto a
C:
	l = l2 + G
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = W + 1
D:
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	k = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aX = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[44])))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if Y == 0 {
		goto E
	}
	aZ = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, c, X)
	a = m.M
	d = aZ
F:
	if d == 0 {
		goto m
	}
	a1 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[45])))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if aa == 0 {
		goto G
	}
	a3 = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, d, Z)
	a = m.M
	g = a3
H:
	if g == 0 {
		goto m
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	q = m.Env.PyObject_VectorcallMethod(m, a6, b+80, int32(-2147483644), int32(0))
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if q != 0 {
		goto I
	}
	h = 235
b:
	aw = m.G1
	Fn2586(m, aw+6137, h, aw+1061)
	a = m.M
	i = 0
q:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto r
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if k == 0 {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if j == 0 {
		n = i
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		n = i
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		n = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	n = i
	goto e
s:
	T = 3
	U = l2 & T
	if U == T {
		I = l2
		goto J
	}
	F = b + 64 + l2<<2
	G = 0
K:
	aS = *(*int32)(unsafe.Add(a, uint32(F)))
	if aS == 0 {
		goto C
	}
	H = G + 1
	if U^H != 3 {
		F = F + 4
		G = H
		goto K
	}
	I = l2 + H
J:
	if uint32(l2) < 3 {
		goto f
	}
	e = b + 64 + I<<2
	f = I
L:
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if aT == 0 {
		l = f
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aU != 0 {
		goto M
	}
	l = f + 1
	goto a
x:
	E = 0
	aQ = m.G1
	aR = Fn2696(m, l3, L, b+80, E, b+64, l2, o, aQ+6185, E)
	a = m.M
	if aR < E {
		goto c
	}
	goto s
j:
	if l2 != 3 {
		goto z
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	goto f
k:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	A = 0
	aL = m.G1
	aM = Fn2696(m, l3, L, b+80, A, b+64, l2, o, aL+6185, A)
	a = m.M
	if aM < A {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto s
l:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < O {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = O + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	goto k
y:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	goto l
M:
	aV = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aV == 0 {
		goto A
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aW == 0 {
		goto B
	}
	V = f + 4
	if V != 3 {
		e = e + 16
		f = V
		goto L
	}
	goto f
E:
	a0 = m.Env.PyObject_GetAttr(m, c, X)
	a = m.M
	d = a0
	goto F
m:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	s = 235
	if d == 0 {
		h = s
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		h = s
		goto b
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		h = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = s
	goto b
G:
	a4 = m.Env.PyObject_GetAttr(m, d, Z)
	a = m.M
	g = a4
	goto H
I:
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		goto u
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
T:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	a7 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	r = m.Env.PyObject_VectorcallMethod(m, a8, b+80, int32(-2147483647), ak)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto v
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if r == 0 {
		h = 236
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		goto w
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	ap = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aq {
		i = ap
		goto q
	}
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq + 1
	i = ar
	goto q
}
func Fn2834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, aP, b, aQ, G, H, R, aR, aS, i, v, aT, aU, aV, w, S int32
	var l, T, aW, I, aX, r, U, x, aY, aZ, a0, V, W, X, a1, a2 int32
	var a3, Y, g, a4, a5, J, K, Z, aa, ab, ac, s, ad, n, ae, o int32
	var af, ag, ah, ai, aj, a6, a7, d, ak, al, a8, am, a9, an, ba, bb int32
	var h, bc, ao, bd, ap, be, bf, c, aq, ar, L, bg, as, at, bh, bi int32
	var bj, bk, bl, bm, bn, bo, bp, bq, br, y, bs, z, N, au, e, bt int32
	var bu, bv, f, av, O, bw, bx, by, aw, P, bz, bA, ax, ay, az, aA int32
	var A, aB, aC, aD, aE, t, B, C, aF, aG, D, E, aH, aI, p, q int32
	var aJ, j, k, aK, aL, F, aM, aN, aO, u int32
	var bB int64
	_, _ = aV, a0
	Q = 0
	aP = m.G0
	b = aP - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	aQ = m.G1
	bB = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bB
	if l3 == Q {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto a
	}
	if G == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 29440
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 98896
	aY = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, x+98279, b)
	a = m.M
a:
	aO = m.G1
	Fn2786(m, aO+29421, 28, aO+1396)
	a = m.M
	u = 0
c:
	m.G0 = b + 96
	return u
d:
	if j == 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	if aL != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F == 0 {
		u = k
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aM {
		u = k
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aN
	if aN != 0 {
		u = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	u = k
	goto c
b:
	aJ = m.G1
	Fn2786(m, aJ+29421, q, aJ+1396)
	a = m.M
	j = p
	k = 0
	goto d
f:
	p = 0
	q = 30
	goto b
g:
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a5 = m.G43
	if a4 == a5 {
		goto x
	}
	s = g
	ad = b + 68
	n = 0
	ae = -2147483647
y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	o = Fn2785(m, s, ad, ae)
	a = m.M
	if n == 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		goto h
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ag
	if ag != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ah {
		goto m
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ai
	if ai != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	if o == 0 {
		goto f
	}
	aj = 0
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[51])))
	d = m.Env.PyUnicode_Join(m, a7, o)
	a = m.M
	if d != 0 {
		goto z
	}
	t = o
	B = 30
	C = aj
n:
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aF {
		goto o
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aG
	if aG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	if C == 0 {
		p = d
		q = B
		goto b
	}
	D = B
	E = C
A:
	aH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aH {
		p = d
		q = D
		goto b
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aI
	if aI != 0 {
		p = d
		q = D
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	p = d
	q = D
	goto b
B:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto C
	}
	a1 = m.G11
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_GivenExceptionMatches(m, X, a2)
	a = m.M
	if a3 == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
C:
	Y = Fn2792(m, I)
	a = m.M
	if Y == 0 {
		goto f
	}
	g = Y
	goto g
D:
	if i == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	if W != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
i:
	T = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[49])))
	I = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[50])))
	aX = *(*int32)(unsafe.Add(a, uint32(I)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, aW, I, aX)
	a = m.M
	if r == 0 {
		goto B
	}
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < U {
		g = r
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = U + 1
	g = r
	goto g
k:
	if l2 != 1 {
		goto w
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < S {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = S + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	l = w
	goto i
l:
	aR = m.G1
	aS = Fn2826(m, l3, l1+l2<<2, b+64, b+60, l2, G, aR+29440)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aS < 0 {
		goto D
	}
	if l2 != 0 {
		l = i
		goto i
	}
	if i != 0 {
		l = i
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 29440
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 98896
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, v+98279, b+32)
	a = m.M
	goto a
v:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < R {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = R + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto l
x:
	J = *(*int32)(unsafe.Add(a, uint32(g)+8))
	K = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Z {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Z + 1
G:
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
H:
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto p
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	s = J
	ad = b + 64
	n = K
	ae = 2
	goto y
z:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto q
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	a8 = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[52])))
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	an = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if an == 0 {
		goto I
	}
	ba = m.T0[an].(func(*base.Module, int32, int32) int32)(m, l, am)
	a = m.M
	h = ba
J:
	if h != 0 {
		goto K
	}
	p = d
	q = 31
	goto b
I:
	bb = m.Env.PyObject_GetAttr(m, l, am)
	a = m.M
	h = bb
	goto J
K:
	bc = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[53])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if ap == 0 {
		goto L
	}
	be = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, h, ao)
	a = m.M
	c = be
M:
	if c != 0 {
		goto N
	}
	D = 31
	E = h
	goto A
L:
	bf = m.Env.PyObject_GetAttr(m, h, ao)
	a = m.M
	c = bf
	goto M
N:
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aq {
		goto r
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ar
	if ar != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bg = m.G17
	if L != bg {
		goto O
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if as <= 1073741823 {
		goto P
	}
	e = c
j:
	bt = m.G5
	if d != bt {
		f = d
		goto Q
	}
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[54])))
	f = bv
Q:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = av + 1
R:
	O = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	aw = *(*int32)(unsafe.Add(a, uint32(f)+16))
	P = 31
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	bz = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ax = 25
	ay = 2
	az = 7
	aA = *(*int32)(unsafe.Add(a, uint32(e)+16))
	A = Fn2829(m, b+64, 5, bz+bA+3, aw<<(uint(ax)%32)>>(uint(P)%32)+int32(uint32(aw)>>(uint(ay)%32))&az|(aA<<(uint(ax)%32)>>(uint(P)%32)+int32(uint32(aA)>>(uint(ay)%32))&az))
	a = m.M
	if A != 0 {
		goto S
	}
	t = f
	B = P
	C = e
	goto n
s:
	if 1073741823 < N {
		e = z
		goto j
	}
	au = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		e = z
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = z
	goto j
O:
	bh = m.G36
	if L != bh {
		goto T
	}
	bi = m.G36
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+44))
	bk = m.T0[bj].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	y = bk
t:
	if y != 0 {
		goto U
	}
	t = c
	B = 31
	C = aj
	goto n
P:
	at = as + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	z = c
	N = at
	goto s
T:
	bl = m.G35
	if L == bl {
		bm = m.G35
		bn = *(*int32)(unsafe.Add(a, uint32(bm)+44))
		bo = m.T0[bn].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		y = bo
		goto t
	}
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[57])))
	br = m.Env.PyObject_Format(m, c, bq)
	a = m.M
	y = br
	goto t
U:
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	z = y
	N = bs
	goto s
S:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto u
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		j = d
		k = A
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		j = d
		k = A
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = d
	k = A
	goto d
}
func Fn4009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aN, b, x, aO, y, z, L, A, N, B, O, C, P, aP, aQ, Q int32
	var aR, R, aS, S, g, aT, D, aU, E, aV, k, T, F, G, U, H int32
	var V, I, W, aW, X, aX, aY, aZ, a0, h, a1, Y, Z, a2, a3, a4 int32
	var d, a5, aa, ab, ac, ad, a6, a7, c, ae, af, l, a8, a9, ba, bb int32
	var ag, ah, ai, aj, e, J, ak, bc, bd, n, al, am, an, ao, ap, aq int32
	var ar, as, at, i, au, f, o, av, aw, p, ax, ay, q, az, aA, r int32
	var aB, aC, K, s, be, bf, bg, t, aD, aE, u, aF, aG, v, aH, aI int32
	var w, aJ, aK, aL, j int32
	var aM, bh, bi int64
	_, _, _ = a1, a4, bg
	aN = m.G0
	b = aN - 112
	m.G0 = b
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aM
	x = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aO
	bh = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bi
	if l3 == 0 {
		goto p
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto f
	}
	if y == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 64122
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 24710
	a1 = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto B
	}
	Y = h + 5792
C:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	if l2 < 3 {
		goto D
	}
	Z = 4
E:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	a2 = m.G10
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, h+98279, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if u == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aF {
		goto g
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aG
	if aG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if v == 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		goto h
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if w == 0 {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aJ {
		goto i
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aK
	if aK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	aL = m.G1
	Fn3792(m, aL+64076, 393, aL+969)
	a = m.M
	j = 0
d:
	m.G0 = b + 112
	return j
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if t == 0 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aD {
		goto c
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aE
	if aE != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 64122
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 24710
	be = m.G10
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, s+98279, b+32)
	a = m.M
	goto f
k:
	o = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if o == 0 {
		goto l
	}
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto l
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	p = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if p == 0 {
		goto m
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ax {
		goto m
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ay
	if ay != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if q == 0 {
		goto n
	}
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < az {
		goto n
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aA
	if aA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	r = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if r == 0 {
		j = f
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		j = f
		goto d
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	if aC != 0 {
		j = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = f
	goto d
a:
	au = m.G1
	Fn3792(m, au+64076, i, au+969)
	a = m.M
	f = 0
	goto k
F:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		i = l
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		i = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = l
	goto a
e:
	ap = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aq {
		f = ap
		goto k
	}
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq + 1
	f = ar
	goto k
o:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ak + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	n = m.Env.PyObject_VectorcallMethod(m, bd, b+64, int32(-2147483646), int32(0))
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto u
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if n != 0 {
		goto H
	}
	i = 395
	goto a
b:
	a5 = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if d == a5 {
		e = ab
		J = aa
		goto o
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ac + 1
I:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	c = m.Env.PyObject_VectorcallMethod(m, a7, b+64, int32(-2147483647), ad)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto v
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	l = 394
	if c == 0 {
		i = l
		goto a
	}
	a8 = m.G31
	if c == a8 {
		goto w
	}
	a9 = m.G30
	if c == a9 {
		goto w
	}
	ba = m.G5
	if c != ba {
		goto J
	}
w:
	bb = m.G31
	ah = base.B2i32(c == bb)
K:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto x
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if ah != 0 {
		goto e
	}
	e = ab
	J = aa
	goto o
p:
	switch l2 + -3 {
	case 0:
		F = 0
		goto y
	case 1:
		goto L
	default:
		goto A
	}
q:
	aP = m.G1
	aQ = Fn3958(m, l3, l1+l2<<2, b+64, b+96, l2, y, aP+64122)
	a = m.M
	if aQ < 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Q != 0 {
		g = Q
		goto M
	}
	aR = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < R {
		goto N
	}
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(aS))) = R + 1
N:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	g = S
M:
	if 2 < uint32(l2) {
		d = g
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aT != 0 {
		goto O
	}
	K = l2
	goto j
r:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	goto q
s:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	goto r
t:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	goto s
z:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
	goto t
O:
	D = l2 + 1
	if D == 3 {
		d = g
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b+96+D<<2)))
	if aU == 0 {
		K = D
		goto j
	}
	E = l2 + 2
	if E == 3 {
		d = g
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b+96+E<<2)))
	if aV == 0 {
		K = E
		goto j
	}
	d = g
	goto b
y:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < V {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = V + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	if F != 0 {
		d = F
		goto b
	}
	aW = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < X {
		goto W
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = X + 1
W:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	e = aZ
	J = a0
	goto o
L:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = T + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	F = k
	goto y
B:
	Y = h + 6863
	goto C
D:
	Z = 3
	goto E
J:
	ag = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if ag < 0 {
		goto F
	}
	ah = ag
	goto K
H:
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < an {
		goto e
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	if ao != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto e
}
func Fn4035(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aN, b, x, aO, y, z, L, A, N, B, O, C, P, aP, aQ, Q int32
	var aR, R, aS, S, g, aT, D, aU, E, aV, k, T, F, G, U, H int32
	var V, I, W, aW, X, aX, aY, aZ, a0, h, a1, Y, Z, a2, a3, a4 int32
	var d, a5, aa, ab, ac, ad, a6, a7, c, ae, af, l, a8, a9, ba, bb int32
	var ag, ah, ai, aj, e, J, ak, bc, bd, n, al, am, an, ao, ap, aq int32
	var ar, as, at, i, au, f, o, av, aw, p, ax, ay, q, az, aA, r int32
	var aB, aC, K, s, be, bf, bg, t, aD, aE, u, aF, aG, v, aH, aI int32
	var w, aJ, aK, aL, j int32
	var aM, bh, bi int64
	_, _, _ = a1, a4, bg
	aN = m.G0
	b = aN - 112
	m.G0 = b
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aM
	x = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aO
	bh = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bi
	if l3 == 0 {
		goto p
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto f
	}
	if y == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 64059
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 24710
	a1 = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto B
	}
	Y = h + 5792
C:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	if l2 < 3 {
		goto D
	}
	Z = 4
E:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	a2 = m.G10
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, h+98279, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if u == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aF {
		goto g
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aG
	if aG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if v == 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		goto h
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if w == 0 {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aJ {
		goto i
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aK
	if aK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	aL = m.G1
	Fn3792(m, aL+64013, 674, aL+969)
	a = m.M
	j = 0
d:
	m.G0 = b + 112
	return j
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if t == 0 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aD {
		goto c
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aE
	if aE != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 64059
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 24710
	be = m.G10
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, s+98279, b+32)
	a = m.M
	goto f
k:
	o = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if o == 0 {
		goto l
	}
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto l
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	p = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if p == 0 {
		goto m
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ax {
		goto m
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ay
	if ay != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if q == 0 {
		goto n
	}
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < az {
		goto n
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aA
	if aA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	r = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if r == 0 {
		j = f
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		j = f
		goto d
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	if aC != 0 {
		j = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = f
	goto d
a:
	au = m.G1
	Fn3792(m, au+64013, i, au+969)
	a = m.M
	f = 0
	goto k
F:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		i = l
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		i = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = l
	goto a
e:
	ap = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aq {
		f = ap
		goto k
	}
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq + 1
	f = ar
	goto k
o:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ak + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	n = m.Env.PyObject_VectorcallMethod(m, bd, b+64, int32(-2147483646), int32(0))
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto u
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if n != 0 {
		goto H
	}
	i = 676
	goto a
b:
	a5 = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if d == a5 {
		e = ab
		J = aa
		goto o
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ac + 1
I:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	c = m.Env.PyObject_VectorcallMethod(m, a7, b+64, int32(-2147483647), ad)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto v
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	l = 675
	if c == 0 {
		i = l
		goto a
	}
	a8 = m.G31
	if c == a8 {
		goto w
	}
	a9 = m.G30
	if c == a9 {
		goto w
	}
	ba = m.G5
	if c != ba {
		goto J
	}
w:
	bb = m.G31
	ah = base.B2i32(c == bb)
K:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto x
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if ah != 0 {
		goto e
	}
	e = ab
	J = aa
	goto o
p:
	switch l2 + -3 {
	case 0:
		F = 0
		goto y
	case 1:
		goto L
	default:
		goto A
	}
q:
	aP = m.G1
	aQ = Fn3958(m, l3, l1+l2<<2, b+64, b+96, l2, y, aP+64059)
	a = m.M
	if aQ < 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Q != 0 {
		g = Q
		goto M
	}
	aR = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < R {
		goto N
	}
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(aS))) = R + 1
N:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	g = S
M:
	if 2 < uint32(l2) {
		d = g
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aT != 0 {
		goto O
	}
	K = l2
	goto j
r:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	goto q
s:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	goto r
t:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	goto s
z:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
	goto t
O:
	D = l2 + 1
	if D == 3 {
		d = g
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b+96+D<<2)))
	if aU == 0 {
		K = D
		goto j
	}
	E = l2 + 2
	if E == 3 {
		d = g
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b+96+E<<2)))
	if aV == 0 {
		K = E
		goto j
	}
	d = g
	goto b
y:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < V {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = V + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	if F != 0 {
		d = F
		goto b
	}
	aW = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < X {
		goto W
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = X + 1
W:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	e = aZ
	J = a0
	goto o
L:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = T + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	F = k
	goto y
B:
	Y = h + 6863
	goto C
D:
	Z = 3
	goto E
J:
	ag = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if ag < 0 {
		goto F
	}
	ah = ag
	goto K
H:
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < an {
		goto e
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	if ao != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto e
}
func Fn4038(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, aM, b, g, aN, aO, G, aP, aQ, aR, H, aS, y, aT, n, I int32
	var J, aU, aV, aW, K, L, e, aX, N, aY, O, aZ, a0, h, r, P int32
	var a1, a2, z, A, Q, R, S, T, o, i, U, V, a3, s, W, X int32
	var Y, Z, aa, ab, a4, ac, B, a5, ad, a6, a7, d, p, a8, a9, ba int32
	var bb, ae, af, ag, ah, j, ai, aj, bc, bd, f, ak, al, be, am, an int32
	var bf, bg, bh, bi, ao, t, ap, aq, ar, bj, bk, u, bl, bm, q, C int32
	var as, at, k, au, av, bn, bo, D, aw, ax, l, ay, bp, az, bq, br int32
	var bs, v, aA, aB, aC, aD, bt, aE, w, aF, aG, x, aH, aI, E, aJ int32
	var c, bu, aK, bv, aL int32
	var bw float64
	F = 0
	aM = m.G0
	b = aM - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aN {
	case 0:
		goto v
	case 1:
		goto w
	default:
		aL = F
	}
x:
	m.G0 = b + 16
	return aL
g:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aL = bv
	goto x
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3821(m, l0)
	a = m.M
	goto g
a:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bu == 0 {
		goto b
	}
	aK = m.G1
	Fn3993(m)
	a = m.M
	Fn3792(m, aK+9690, c, aK+969)
	a = m.M
	goto b
c:
	aX = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[66])))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if O == 0 {
		goto y
	}
	aZ = m.T0[O].(func(*base.Module, int32, int32) int32)(m, e, N)
	a = m.M
	h = aZ
z:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if h == 0 {
		goto A
	}
	if 1073741823 < r {
		goto h
	}
	P = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a2 = m.G43
	if a1 == a2 {
		goto B
	}
	o = h
	i = 0
	U = -2147483647
	V = b + 4
C:
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a3
	s = Fn3797(m, o, V, U)
	a = m.M
	if i == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
d:
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		goto i
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	if Z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	if s != 0 {
		goto D
	}
	c = 708
	goto a
w:
	if l2 != 0 {
		goto E
	}
	c = 713
	goto a
v:
	aO = m.G5
	if l2 == aO {
		goto F
	}
	G = 699
	if l2 == 0 {
		c = G
		goto a
	}
	aP = m.G1
	aQ = m.G10
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m.Env.PyErr_SetString(m, aR, aP+64609)
	a = m.M
	c = G
	goto a
F:
	H = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[64])))
	y = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[65])))
	aT = *(*int32)(unsafe.Add(a, uint32(y)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aS, y, aT)
	a = m.M
	if n == 0 {
		goto G
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < I {
		e = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = I + 1
	e = n
	goto c
G:
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto j
	}
	aU = m.G11
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_GivenExceptionMatches(m, J, aV)
	a = m.M
	if aW != 0 {
		goto H
	}
	c = 708
	goto a
j:
	K = Fn3813(m, y)
	a = m.M
	if K != 0 {
		e = K
		goto c
	}
	c = 708
	goto a
H:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
E:
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < L {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = L + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	goto b
y:
	a0 = m.Env.PyObject_GetAttr(m, e, N)
	a = m.M
	h = a0
	goto z
A:
	E = 708
	if 1073741823 < r {
		c = E
		goto a
	}
	aJ = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ != 0 {
		c = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = E
	goto a
B:
	z = *(*int32)(unsafe.Add(a, uint32(h)+8))
	A = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
J:
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
K:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	o = z
	i = A
	U = 2
	V = b
	goto C
D:
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aa {
		goto l
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ab
	if ab != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	a4 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[67])))
	B = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if ad == 0 {
		goto L
	}
	a6 = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, B, ac)
	a = m.M
	d = a6
M:
	p = 709
	if d == 0 {
		c = p
		goto a
	}
	a8 = m.G31
	if d == a8 {
		goto m
	}
	a9 = m.G30
	if d == a9 {
		goto m
	}
	ba = m.G5
	if d != ba {
		goto N
	}
m:
	bb = m.G31
	af = base.B2i32(d == bb)
O:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto n
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if af == 0 {
		goto o
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ai {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ai + 1
P:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	f = m.Env.PyObject_VectorcallMethod(m, bd, b, int32(-2147483647), aj)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	if f == 0 {
		c = p
		goto a
	}
	be = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[69])))
	if f != am {
		goto Q
	}
	t = 0
e:
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if t == 0 {
		goto o
	}
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bk
	u = 710
	bl = m.G25
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	q = Fn3797(m, bm, b+4, -2147483647)
	a = m.M
	if q == ar {
		c = u
		goto a
	}
	C = 0
	Fn3842(m, q, C, C, C)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		c = u
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = at
	if at != 0 {
		c = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	c = u
	goto a
L:
	a7 = m.Env.PyObject_GetAttr(m, B, ac)
	a = m.M
	d = a7
	goto M
r:
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		c = p
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		c = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	c = p
	goto a
N:
	ae = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ae < 0 {
		x = d
		goto r
	}
	af = ae
	goto O
o:
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < au {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = au + 1
R:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	D = m.Env.PyObject_VectorcallMethod(m, bo, b, int32(-2147483647), av)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	if D != 0 {
		goto S
	}
	c = 711
	goto a
Q:
	an = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bf = m.G36
	if an == bf {
		bg = *(*int32)(unsafe.Add(a, uint32(f)+8))
		t = (bg ^ -1) & 1
		goto e
	}
	bh = m.G35
	if an == bh {
		bw = *(*float64)(unsafe.Add(a, uint32(f)+8))
		t = base.F64_ne(bw, float64(0))
		goto e
	}
	bi = m.Env.PyObject_RichCompare(m, f, am, int32(3))
	a = m.M
	ao = Fn3988(m, bi)
	a = m.M
	if ao < 0 {
		x = f
		goto r
	}
	t = ao
	goto e
S:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = D
	l = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ay {
		az = D
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ay + 1
	bp = *(*int32)(unsafe.Add(a, uint32(g)+8))
	az = bp
T:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	bq = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bq
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	v = m.Env.PyObject_VectorcallMethod(m, bs, b, int32(-2147483645), int32(0))
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		goto t
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	if v == 0 {
		c = 712
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	bt = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aE = Fn3992(m, l0, bt, b+12)
	a = m.M
	if aE == 1 {
		goto U
	}
	if aE == 0 {
		goto b
	}
	c = 713
	goto a
U:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		goto f
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aG
	if aG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto g
}
func Fn4489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aP, b, aQ, E, F, Q, G, aR, aS, j, u, aT, aU, aV, v int32
	var R, i, aW, S, aX, T, aY, w, aZ, a0, a1, U, V, a2, g, p int32
	var a3, W, a4, X, a5, a6, c, Y, Z, aa, H, a7, ab, ac, a8, a9 int32
	var ba, bb, bc, bd, be, bf, bg, bh, bi, x, ad, bj, I, y, ae, e int32
	var bk, af, bl, ag, bm, bn, d, ah, J, bo, ai, aj, bp, bq, br, bs int32
	var bt, bu, bv, bw, bx, by, bz, z, bA, K, A, ak, f, B, bB, bC int32
	var bD, al, bE, bF, am, an, ao, ap, aq, ar, as, at, L, bG, h, C int32
	var au, av, bH, aw, ax, ay, k, N, q, r, O, az, bI, aA, aB, aC int32
	var bJ, aD, aE, aF, aG, aH, aI, bK, bL, bM, aJ, aK, l, n, o, aL int32
	var s, D, aM, aN, aO, t int32
	var bN int64
	_, _ = aV, a1
	P = 0
	aP = m.G0
	b = aP - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	aQ = m.G1
	bN = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bN
	if l3 == P {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto a
	}
	if E == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 85637
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 98896
	aZ = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, w+98279, b)
	a = m.M
a:
	aO = m.G1
	Fn4344(m, aO+84621, 128, aO+1095)
	a = m.M
	t = 0
c:
	m.G0 = b + 96
	return t
k:
	p = 0
	if g == p {
		l = p
		n = p
		o = p
		goto b
	}
	a3 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[74])))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	X = *(*int32)(unsafe.Add(a, uint32(a4)+72))
	if X == 0 {
		goto w
	}
	a5 = m.T0[X].(func(*base.Module, int32, int32) int32)(m, g, W)
	a = m.M
	c = a5
x:
	if c != 0 {
		goto y
	}
	Y = 0
	l = Y
	n = Y
	o = g
b:
	Fn4317(m, o)
	a = m.M
	Fn4317(m, l)
	a = m.M
	Fn4317(m, n)
	a = m.M
	aL = m.G1
	Fn4344(m, aL+84621, 129, aL+1095)
	a = m.M
	s = p
z:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		t = s
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aM {
		t = s
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aN
	if aN != 0 {
		t = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	t = s
	goto c
A:
	a2 = m.Env.PyObject_GetAttr(m, i, S)
	a = m.M
	g = a2
	goto k
B:
	if j == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
e:
	aW = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[75])))
	aX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if T == 0 {
		goto A
	}
	aY = m.T0[T].(func(*base.Module, int32, int32) int32)(m, i, S)
	a = m.M
	g = aY
	goto k
i:
	if l2 != 1 {
		goto v
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < R {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = R + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	i = v
	goto e
j:
	G = 0
	aR = m.G1
	aS = Fn4471(m, l3, l1+l2<<2, b+64, G, b+60, l2, E, aR+85637, G)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aS < G {
		goto B
	}
	if l2 != 0 {
		i = j
		goto e
	}
	if j != 0 {
		i = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 85637
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 98896
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, u+98279, b+32)
	a = m.M
	goto a
u:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Q {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Q + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto j
w:
	a6 = m.Env.PyObject_GetAttr(m, g, W)
	a = m.M
	c = a6
	goto x
y:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto l
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = m.G17
	if H != a7 {
		goto E
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if ab <= 1073741823 {
		goto F
	}
	e = c
f:
	bk = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[76])))
	bl = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if ag == 0 {
		goto G
	}
	bm = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, i, af)
	a = m.M
	d = bm
H:
	if d != 0 {
		goto I
	}
	ah = 0
	l = ah
	n = ah
	o = e
	goto b
m:
	if 1073741823 < I {
		e = y
		goto f
	}
	ae = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		e = y
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = y
	goto f
E:
	a8 = m.G36
	if H != a8 {
		goto J
	}
	a9 = m.G36
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+44))
	bb = m.T0[ba].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	x = bb
n:
	if x != 0 {
		goto K
	}
	ad = 0
	l = c
	n = ad
	o = ad
	goto b
F:
	ac = ab + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	I = ac
	y = c
	goto m
J:
	bc = m.G35
	if H == bc {
		bd = m.G35
		be = *(*int32)(unsafe.Add(a, uint32(bd)+44))
		bf = m.T0[be].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		x = bf
		goto n
	}
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[77])))
	bi = m.Env.PyObject_Format(m, c, bh)
	a = m.M
	x = bi
	goto n
K:
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	I = bj
	y = x
	goto m
G:
	bn = m.Env.PyObject_GetAttr(m, i, af)
	a = m.M
	d = bn
	goto H
I:
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bo = m.G17
	if J != bo {
		goto L
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if ai <= 1073741823 {
		goto M
	}
	f = d
g:
	B = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	al = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	bE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = bE + bF + 3
	an = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ao = 25
	ap = 31
	aq = 2
	ar = 7
	as = an<<(uint(ao)%32)>>(uint(ap)%32) + int32(uint32(an)>>(uint(aq)%32))&ar | (al<<(uint(ao)%32)>>(uint(ap)%32) + int32(uint32(al)>>(uint(aq)%32))&ar)
	at = 4
	if as < at {
		goto N
	}
	L = at
O:
	bG = *(*int32)(unsafe.Add(a, uint32(B+354816+L<<2)))
	h = m.Env.PyUnicode_New(m, am, bG)
	a = m.M
	if h == 0 {
		goto d
	}
	C = L >> 1
	au = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if au&32 == 0 {
		goto P
	}
	if au&64 != 0 {
		goto Q
	}
	av = 28
R:
	aw = h + av
S:
	ax = int32(base.Ui32(int32(2147483647)) >> (uint(C) % 32))
	if ax < am {
		goto o
	}
	ay = 0
	k = ay
	N = ay
T:
	q = *(*int32)(unsafe.Add(a, uint32(b+64+N)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if r == 0 {
		aD = k
		goto U
	}
	if ax-r < k {
		goto o
	}
	O = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if O&32 == 0 {
		goto V
	}
	if O&64 != 0 {
		goto W
	}
	az = 28
X:
	aA = q + az
Y:
	if int32(uint32(O)>>2)&7 != int32(1)<<(uint(C)%32) {
		goto Z
	}
	aB = r << (uint(C) % 32)
	if aB == 0 {
		goto h
	}
	base.MemoryCopy(m, int32(int64(aw)+int64(k<<(uint(C)%32))), aA, aB)
h:
	aD = r + k
U:
	aE = N + 4
	if aE != 20 {
		k = aD
		N = aE
		goto T
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		goto p
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto q
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	s = h
	goto z
r:
	if 1073741823 < K {
		f = A
		goto g
	}
	ak = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		f = A
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = A
	goto g
L:
	bp = m.G36
	if J != bp {
		goto aa
	}
	bq = m.G36
	br = *(*int32)(unsafe.Add(a, uint32(bq)+44))
	bs = m.T0[br].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	z = bs
s:
	if z != 0 {
		goto ab
	}
	l = d
	n = 0
	o = e
	goto b
M:
	aj = ai + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	K = aj
	A = d
	goto r
aa:
	bt = m.G35
	if J == bt {
		bu = m.G35
		bv = *(*int32)(unsafe.Add(a, uint32(bu)+44))
		bw = m.T0[bv].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		z = bw
		goto s
	}
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[77])))
	bz = m.Env.PyObject_Format(m, d, by)
	a = m.M
	z = bz
	goto s
ab:
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	K = bA
	A = z
	goto r
d:
	l = 0
	n = f
	o = e
	goto b
N:
	L = as
	goto O
P:
	bH = *(*int32)(unsafe.Add(a, uint32(h)+28))
	aw = bH
	goto S
Q:
	av = 20
	goto R
t:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aJ {
		goto d
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aK
	if aK != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto d
o:
	bK = m.G1
	bL = m.G44
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	m.Env.PyErr_SetString(m, bM, bK+52967)
	a = m.M
	goto t
V:
	bI = *(*int32)(unsafe.Add(a, uint32(q)+28))
	aA = bI
	goto Y
W:
	az = 20
	goto X
Z:
	aC = 0
	bJ = m.Env.PyUnicode_CopyCharacters(m, h, k, q, aC, r)
	a = m.M
	if bJ < aC {
		goto t
	}
	goto h
	goto h
}
func Fn4876(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, a1, b, a2, B, C, R, D, a3, a4, j, E, S, F, T, k int32
	var a5, U, V, a6, a7, a8, W, X, G, Y, w, H, o, p, Z, a9 int32
	var aa, ba, I, bb, q, ab, ac, bc, bd, be, bf, bg, ad, e, bh, ae int32
	var bi, af, bj, bk, g, x, ag, bl, bm, J, K, ah, ai, aj, ak, al int32
	var r, l, am, L, an, ao, ap, aq, ar, bn, bo, as, bp, at, bq, h int32
	var au, br, N, bs, s, av, aw, bt, bu, bv, ax, bw, ay, az, aA, f int32
	var bx, aB, by, aC, bz, bA, i, y, aD, bB, bC, O, P, aE, aF, aG int32
	var aH, t, aI, n, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var c, d, aV, z, u, aW, aX, A, aY, aZ, a0, v int32
	var bD int64
	_ = a8
	Q = 0
	a1 = m.G0
	b = a1 - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q
	a2 = m.G1
	bD = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bD
	if l3 == Q {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B <= -1 {
		goto b
	}
	if B == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 48307
	a5 = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a5
	if -1 < l2 {
		goto A
	}
	U = k + 6863
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	if -1 < l2 {
		goto C
	}
	V = k + 24710
D:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	a6 = m.G10
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, k+98279, b)
	a = m.M
b:
	a0 = m.G1
	Fn4709(m, a0+48293, 37, a0+1425)
	a = m.M
	v = 0
c:
	m.G0 = b + 32
	return v
k:
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Z + 1
E:
	a9 = m.G5
	if p != a9 {
		h = p
		goto l
	}
	aa = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[82])))
	I = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[85])))
	bb = *(*int32)(unsafe.Add(a, uint32(I)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, ba, I, bb)
	a = m.M
	if q == 0 {
		goto F
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ab {
		e = q
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ab + 1
	e = q
m:
	bh = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[86])))
	bi = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if af == 0 {
		goto G
	}
	bj = m.T0[af].(func(*base.Module, int32, int32) int32)(m, e, ae)
	a = m.M
	g = bj
H:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto I
	}
	if 1073741823 < x {
		goto n
	}
	ag = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	bl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bm = m.G43
	if bl == bm {
		goto J
	}
	al = b + 28
	r = g
	l = 0
	am = -2147483648
K:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	an = Fn4697(m, r, al, am, L)
	a = m.M
	if l == L {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		goto e
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto o
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	bn = m.G5
	if an != 0 {
		goto L
	}
	c = 40
	d = bn
a:
	aV = m.G1
	Fn4709(m, aV+48293, c, aV+1425)
	a = m.M
	z = d
	u = 0
M:
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto p
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
p:
	A = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if A == 0 {
		v = u
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aY {
		v = u
		goto c
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aZ
	if aZ != 0 {
		v = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	v = u
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	p = o
	goto k
f:
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
	o = w
	goto d
N:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741824 <= Y {
		o = G
		goto d
	}
	w = G
	H = Y
	goto f
O:
	if j == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
i:
	switch l2 {
	case 0:
		goto P
	case 1:
		goto N
	default:
		goto z
	}
j:
	D = 0
	a3 = m.G1
	a4 = Fn4877(m, l3, l1+l2<<2, b+24, D, b+20, l2, B, a3+48307, D)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if a4 < D {
		goto O
	}
	if j != 0 {
		p = j
		goto k
	}
	E = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if S < 1073741824 {
		w = E
		H = S
		goto f
	}
	o = E
	goto d
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	goto j
P:
	F = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if T < 1073741824 {
		w = F
		H = T
		goto f
	}
	o = F
	goto d
A:
	U = k + 5792
	goto B
C:
	V = k + 98896
	goto D
q:
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	c = aS
	d = aT
	goto a
g:
	bx = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[84])))
	by = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if aC == 0 {
		goto R
	}
	bz = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, f, aB)
	a = m.M
	i = bz
S:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if i == 0 {
		goto T
	}
	if 1073741823 < y {
		goto r
	}
	aD = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	bB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bC = m.G43
	if bB == bC {
		goto U
	}
	t = i
	aI = b + 28
	n = 0
	aJ = -2147483647
V:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	aK = 0
	aL = Fn4697(m, t, aI, aJ, aK)
	a = m.M
	if n == aK {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aM {
		goto h
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aN
	if aN != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	aO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aO {
		goto s
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aP
	if aP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	if aL != 0 {
		z = h
		u = aL
		goto M
	}
	c = 41
	d = h
	goto a
I:
	bw = m.G5
	if x <= 1073741823 {
		goto W
	}
	c = 40
	d = bw
	goto a
l:
	au = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[82])))
	N = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[83])))
	bs = *(*int32)(unsafe.Add(a, uint32(N)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, br, N, bs)
	a = m.M
	if s == 0 {
		goto X
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		f = s
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = av + 1
	f = s
	goto g
F:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto t
	}
	bc = m.G11
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.G5
	bf = m.Env.PyErr_GivenExceptionMatches(m, ac, bd)
	a = m.M
	if bf != 0 {
		goto Y
	}
	c = 40
	d = be
	goto a
t:
	bg = m.G5
	ad = Fn4712(m, I)
	a = m.M
	if ad != 0 {
		e = ad
		goto m
	}
	c = 40
	d = bg
	goto a
Y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
G:
	bk = m.Env.PyObject_GetAttr(m, e, ae)
	a = m.M
	g = bk
	goto H
J:
	J = *(*int32)(unsafe.Add(a, uint32(g)+8))
	K = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ah {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ah + 1
Z:
	ai = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ai {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ai + 1
aa:
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aj {
		goto u
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	al = b + 24
	r = J
	l = K
	am = 1
	goto K
L:
	bo = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < as {
		goto v
	}
	bp = m.G5
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = at
	if at != 0 {
		goto v
	}
	bq = m.G5
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
v:
	h = an
	goto l
X:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto w
	}
	bt = m.G11
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_GivenExceptionMatches(m, aw, bu)
	a = m.M
	if bv != 0 {
		goto ab
	}
	c = 41
	d = h
	goto a
w:
	ax = Fn4712(m, N)
	a = m.M
	if ax != 0 {
		f = ax
		goto g
	}
	c = 41
	d = h
	goto a
ab:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
W:
	ay = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	az = m.G5
	aA = 40
	if ay != 0 {
		c = aA
		d = az
		goto a
	}
	aS = aA
	aT = az
	aU = e
	goto q
R:
	bA = m.Env.PyObject_GetAttr(m, f, aB)
	a = m.M
	i = bA
	goto S
T:
	if y <= 1073741823 {
		goto ac
	}
	c = 41
	d = h
	goto a
U:
	O = *(*int32)(unsafe.Add(a, uint32(i)+8))
	P = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aE {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aE + 1
ad:
	aF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aF {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aF + 1
ae:
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto x
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aH
	if aH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	t = O
	aI = b + 24
	n = P
	aJ = 2
	goto V
ac:
	aQ = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	aR = 41
	if aQ != 0 {
		c = aR
		d = h
		goto a
	}
	aS = aR
	aT = h
	aU = f
	goto q
}
func Fn4935(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, b, A, aX, l, T, B, U, C, V, D, W, E, X, F, aY int32
	var aZ, G, Y, H, Z, I, aa, J, ab, n, a0, a1, a2, K, a3, a4 int32
	var ac, ad, L, ae, N, a5, af, ag, O, g, h, a6, a7, a8, a9, ah int32
	var ai, aj, o, P, Q, R, S, ak, ba, al, am, c, bb, bc, an, ao int32
	var ap, aq, d, ar, as, at, au, bd, p, be, bf, av, bg, q, aw, ax int32
	var i, ay, az, aA, aB, aC, aD, e, r, aE, aF, s, aG, aH, t, aI int32
	var aJ, u, aK, aL, j, v, bh, bi, bj, w, aM, aN, x, aO, aP, y int32
	var aQ, aR, z, aS, aT, aU, k int32
	var aV, bk, bl, f int64
	_, _, _ = a2, bb, bj
	aW = m.G0
	b = aW - 112
	m.G0 = b
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aV
	A = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aX
	bk = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
	if l3 == 0 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto n
	}
	T = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 13394
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 24710
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, n+98279, b)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aQ {
		goto h
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aR
	if aR != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aS {
		goto i
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aT
	if aT != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	aU = m.G1
	Fn4709(m, aU+13352, 497, aU+1425)
	a = m.M
	k = 0
d:
	m.G0 = b + 112
	return k
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aM {
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aN
	if aN != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 13394
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 24710
	bh = m.G10
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, v+98279, b+32)
	a = m.M
	goto b
x:
	j = h + 2
	goto a
y:
	j = h + 3
	goto a
e:
	aj = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[90])))
	P = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	R = *(*int32)(unsafe.Add(a, uint32(b)+100))
	S = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[91])))
	if ak < 1 {
		goto r
	}
	ba = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if ba != 56 {
		goto r
	}
	al = m.G1
	am = ak + -1
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[91]))) = am
	c = *(*int32)(unsafe.Add(a, uint32(al+810052+am<<2)+2240))
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	bb = m.Env.PyObject_Init(m, c, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
z:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = S
	ar = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ar {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ar + 1
A:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = R
	as = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < as {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = as + 1
B:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = Q
	at = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < at {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = at + 1
C:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = P
	au = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < au {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = au + 1
D:
	bd = m.G2
	p = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[92])))
	bf = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[93])))
	av = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[94])))
	bg = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[95])))
	q = Fn4921(m, be, bd+2697, bf, d, av, av, bg)
	a = m.M
	if q == 0 {
		i = d
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		e = q
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax == 0 {
		aC = d
		aD = q
		goto s
	}
	e = q
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if r == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if s == 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		goto l
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	t = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if t == 0 {
		goto m
	}
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aI {
		goto m
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aJ
	if aJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if u == 0 {
		k = e
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aK {
		k = e
		goto d
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aL
	if aL != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	k = e
	goto d
t:
	ac = 0
	ad = (ac - l2) & 3
	if ad == ac {
		O = l2
		goto E
	}
	L = b + 96 + l2<<2
	ae = ad
	N = l2
F:
	a5 = *(*int32)(unsafe.Add(a, uint32(L)))
	if a5 == 0 {
		j = N
		goto a
	}
	af = N + 1
	ag = ae + -1
	if ag != 0 {
		L = L + 4
		ae = ag
		N = af
		goto F
	}
	O = af
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	g = b + 96 + O<<2
	h = O
G:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a6 == 0 {
		j = h
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if a7 != 0 {
		goto H
	}
	j = h + 1
	goto a
u:
	K = 0
	a3 = m.G1
	a4 = Fn4877(m, l3, T, b+64, K, b+96, l2, l, a3+13394, K)
	a = m.M
	if a4 < K {
		goto b
	}
	goto t
n:
	if l2 != 4 {
		goto w
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J
	goto e
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	F = 0
	aY = m.G1
	aZ = Fn4877(m, l3, T, b+64, F, b+96, l2, l, aY+13394, F)
	a = m.M
	if aZ < F {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
p:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < W {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	goto o
q:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	goto p
v:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	goto q
H:
	a8 = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if a8 == 0 {
		goto x
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if a9 == 0 {
		goto y
	}
	ah = 4
	ai = h + ah
	if ai != ah {
		g = g + 16
		h = ai
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	e = aD
	goto f
j:
	ay = m.G1
	Fn4709(m, ay+13352, 497, ay+1425)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < az {
		e = 0
		goto f
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aA
	aB = 0
	if aA != 0 {
		e = aB
		goto f
	}
	aC = i
	aD = aB
	goto s
r:
	bc = *(*int32)(unsafe.Add(a, uint32(o)+152))
	an = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if an != 0 {
		d = an
		goto z
	}
	ao = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		i = ao
		goto j
	}
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap + 1
	i = aq
	goto j
}
func Fn4973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, aO, b, e, J, A, B, K, C, L, aP, aQ, N, aR, O, aS int32
	var P, n, aT, D, aU, E, Q, F, R, aV, S, aW, T, o, aX, aY int32
	var aZ, p, U, q, V, a0, a1, a2, W, a3, c, a4, a5, d, X, Y int32
	var a6, a7, a8, Z, a9, ba, bb, G, bc, bd, be, bf, bg, bh, aa, ab int32
	var bi, bj, H, I, ac, ad, ae, af, h, i, ag, ah, ai, aj, ak, al int32
	var am, an, ao, f, g, ap, aq, ar, as, r, at, au, j, av, s, t int32
	var aw, ax, u, ay, az, v, aA, aB, aC, aD, aE, w, bk, bl, bm, x int32
	var aF, aG, y, aH, aI, z, aJ, aK, aL, aM, aN, k int32
	var bn, bo int64
	_, _, _ = aZ, a2, bm
	l = 0
	aO = m.G0
	b = aO - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == l {
		k = l
		goto a
	}
	J = m.G1
	bn = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bo
	if l3 == 0 {
		goto o
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto f
	}
	if A == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o + 471
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o + 24710
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, o+98279, b+16)
	a = m.M
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if y == 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aH {
		goto g
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aI
	if aI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if z == 0 {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aJ {
		goto h
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aK
	if aK != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= aL {
		goto r
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	aN = m.G1
	Fn4709(m, aN+431, 1062, aN+1425)
	a = m.M
	k = l
a:
	m.G0 = b + 112
	return k
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if x == 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aF {
		goto b
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aG
	if aG != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w + 471
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w + 24710
	bk = m.G10
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, w+98279, b+48)
	a = m.M
	goto f
c:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	q = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if q != 0 {
		goto z
	}
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = V + 29927
	a0 = m.G15
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, V+63452, b)
	a = m.M
A:
	j = 1063
d:
	av = m.G1
	Fn4709(m, av+431, j, av+1425)
	a = m.M
	s = 0
B:
	t = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if t == 0 {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		goto i
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if u == 0 {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		goto j
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	if az != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if v == 0 {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		goto k
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= aC {
		k = s
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		k = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	k = s
	goto a
o:
	if l2 != 2 {
		goto y
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Q {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Q + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < R {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = R + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	aV = m.G31
	S = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < S {
		goto E
	}
	aW = m.G31
	*(*int32)(unsafe.Add(a, uint32(aW))) = S + 1
E:
	T = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	p = T
	goto c
p:
	aP = m.G1
	aQ = Fn4877(m, l3, l1+l2<<2, b+80, e, b+96, l2, A, aP+471, 1)
	a = m.M
	if aQ < 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if N != 0 {
		n = N
		goto F
	}
	aR = m.G31
	O = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < O {
		goto G
	}
	aS = m.G31
	*(*int32)(unsafe.Add(a, uint32(aS))) = O + 1
G:
	P = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	n = P
F:
	if 1 < uint32(l2) {
		p = n
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aT == 0 {
		aE = l2
		goto s
	}
	D = l2 + 1
	if D == 2 {
		p = n
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b+96+D<<2)))
	if aU == 0 {
		aE = D
		goto s
	}
	p = n
	goto c
q:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < L {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = L + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	goto p
x:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < K {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = K + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	goto q
e:
	if c == 0 {
		goto l
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto l
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if g == 0 {
		goto m
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		goto m
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	r = 1064
	if f == 0 {
		j = r
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		j = r
		goto d
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		j = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = r
	goto d
z:
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < W {
		c = q
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = W + 1
	a3 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	c = a3
J:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		X = 0
		f = X
		g = X
		goto e
	}
	Y = 0
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[98])))
	a8 = m.Env.PyDict_SetItem(m, d, a7, a5)
	a = m.M
	if !(Y <= a8) {
		f = d
		g = Y
		goto e
	}
	Z = 0
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[99])))
	bb = m.Env.PyDict_SetItem(m, d, ba, p)
	a = m.M
	if !(Z <= bb) {
		f = d
		g = Z
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(G)+84))
	bd = m.G28
	if G == bd {
		goto t
	}
	if bc&536870912 != 0 {
		goto t
	}
	be = m.G28
	bf = m.Env.PyType_IsSubtype(m, G, be)
	a = m.M
	if bf == 0 {
		goto K
	}
t:
	bg = Fn4974(m, d, e)
	a = m.M
	aa = bg
L:
	ab = 0
	if ab <= aa {
		goto M
	}
	f = ab
	g = d
	goto e
K:
	bh = Fn4975(m, d, e)
	a = m.M
	aa = bh
	goto L
M:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = m.G43
	if bi == bj {
		goto N
	}
	h = 0
	i = c
	ag = b + 84
	ah = -2147483647
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	ai = m.Env.PyObject_VectorcallDict(m, i, ag, ah, d)
	a = m.M
	if h == 0 {
		goto n
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto n
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto u
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto v
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	if ao != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	if ai != 0 {
		s = ai
		goto B
	}
	goto A
N:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
P:
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ad {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
Q:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto w
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	h = I
	i = H
	ag = b + 80
	ah = 2
	goto O
}
func Fn5081(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, a5, b, d, P, Q, f, R, S, T, A, B, U, a6, a7, C int32
	var V, D, p, g, E, F, W, G, a8, X, Y, a9, ba, Z, aa, bb int32
	var H, ab, q, ac, n, bc, ad, bd, I, ae, af, ag, J, ah, be, ai int32
	var aj, bf, ak, bg, al, am, an, bh, bi, K, ao, L, ap, aq, bj, N int32
	var ar, as, r, O, at, bk, au, av, h, bl, s, bm, bn, bo, t, aw int32
	var ax, bp, ay, az, aA, aB, aC, aD, aE, aF, aG, e, aH, aI, aJ, u int32
	var v, i, w, bq, c, br, aK, x, aL, aM, o, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, j, y, aX, aY, aZ, a0, a1, a2, a3, k int32
	var z, a4 int64
	_, _ = bl, bo
	l = 0
	a5 = m.G0
	b = a5 - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == l {
		k = l
		goto a
	}
	P = 1
	if P < l2 {
		goto u
	}
	Q = P
v:
	f = m.Env.PyTuple_FromArray(m, l1+4, Q+-1)
	a = m.M
	if f != 0 {
		goto w
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		k = l
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S == 0 {
		a3 = l
		goto i
	}
	k = l
a:
	m.G0 = b + 32
	return k
i:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = a3
	goto a
w:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = T
	if l3 == T {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto b
	}
	if A == 0 {
		goto j
	}
	if l2 == 0 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+87)))
	if a7&4 == 0 {
		goto y
	}
	C = l1 + l2<<2
	V = b + 24
	D = 0
z:
	p = D << 2
	g = *(*int32)(unsafe.Add(a, uint32(l3+16+p)))
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if E == 0 {
		goto A
	}
	F = V
	W = E
	G = b + 24
B:
	a8 = *(*int32)(unsafe.Add(a, uint32(W)))
	if a8 == g {
		goto C
	}
	X = 4
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if Y != 0 {
		F = F + X
		W = Y
		G = G + X
		goto B
	}
A:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ba = m.G17
	if a9 != ba {
		goto D
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if Z != -1 {
		H = E
		ab = Z
		goto E
	}
	aa = m.Env.PyObject_Hash(m, g)
	a = m.M
	if aa == -1 {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+20))
	H = bb
	ab = aa
E:
	if H == 0 {
		goto f
	}
	q = 0
	ac = H
F:
	n = *(*int32)(unsafe.Add(a, uint32(ac)))
	bc = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if ab != bc {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ad != bd {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ae = 2
	af = 7
	ag = int32(uint32(I)>>(uint(ae)%32)) & af
	J = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if ag != int32(uint32(J)>>(uint(ae)%32))&af {
		goto c
	}
	if I&32 == 0 {
		goto G
	}
	if I&64 != 0 {
		goto H
	}
	ah = 28
I:
	ai = n + ah
J:
	if J&32 == 0 {
		goto K
	}
	if J&64 != 0 {
		goto L
	}
	aj = 28
M:
	ak = g + aj
N:
	bg = m.Env.Memcmp(m, ai, ak, ag*ad)
	a = m.M
	if bg != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q >> 2
O:
	K = *(*int32)(unsafe.Add(a, uint32(C+p)))
	ao = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ao {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ao + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
l:
	aq = D + 1
	if aq != A {
		D = aq
		goto z
	}
m:
	as = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[100])))
	O = *(*int32)(unsafe.Add(a, uint32(b)+24))
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[101])))
	if at < 1 {
		goto n
	}
	bk = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if bk != 32 {
		goto n
	}
	au = m.G1
	av = at + -1
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[101]))) = av
	h = *(*int32)(unsafe.Add(a, uint32(au+812740+av<<2)+304))
	z = 0
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(h))) = z
	bl = m.Env.PyObject_Init(m, h, r)
	a = m.M
	m.Env.PyObject_GC_Track(m, h)
	a = m.M
	e = h
Q:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = O
	aH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aH {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aH + 1
R:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aI + 1
S:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = d
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ + 1
T:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[102])))
	i = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[103])))
	w = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[104])))
	bq = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[105])))
	c = m.Env.X_PyObject_GC_New(m, bq)
	a = m.M
	if c == 0 {
		o = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	br = m.G2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = br + 2873
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aK + 1
U:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = x
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(x)
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a4
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a4
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = x
	if i == x {
		goto V
	}
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aL {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aL + 1
W:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = i
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aM {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aM + 1
o:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = i
	if v == 0 {
		goto p
	}
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aR {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aR + 1
p:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = v
	if w == 0 {
		goto q
	}
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aS + 1
q:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = w
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aT {
		j = c
		goto d
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	if aU != 0 {
		j = c
		goto d
	}
	aV = e
	aW = c
X:
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	j = aW
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if y == 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aX {
		goto h
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aY
	if aY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aZ {
		goto r
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a0
	if a0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		k = j
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	if a2 != 0 {
		k = j
		goto a
	}
	a3 = j
	goto i
u:
	Q = l2
	goto v
V:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	goto o
g:
	aN = m.G1
	Fn4996(m, aN+74222, 12, aN+1645)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aO {
		j = 0
		goto d
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aP
	aQ = 0
	if aP != 0 {
		j = aQ
		goto d
	}
	aV = o
	aW = aQ
	goto X
e:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto s
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto t
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	aG = m.G1
	Fn4996(m, aG+74222, 12, aG+1645)
	a = m.M
	k = 0
	goto a
n:
	bp = *(*int32)(unsafe.Add(a, uint32(r)+152))
	ay = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, r, 0)
	a = m.M
	if ay != 0 {
		e = ay
		goto Q
	}
	az = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aA {
		o = az
		goto g
	}
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA + 1
	o = aB
	goto g
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if t == 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		goto e
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto e
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 74238
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 98896
	bm = m.G10
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, s+98279, b)
	a = m.M
	goto b
j:
	if l2 < 1 {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ar {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ar + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N
	goto m
y:
	bj = Fn5083(m, l3, b+20, d, b+24, 0)
	a = m.M
	if -1 < bj {
		goto m
	}
	goto b
C:
	L = *(*int32)(unsafe.Add(a, uint32(C+p)))
	ap = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ap {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ap + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(G))) = L
	goto l
f:
	bh = *(*int32)(unsafe.Add(a, uint32(C+p)))
	bi = m.Env.PyDict_SetItem(m, d, g, bh)
	a = m.M
	if bi != 0 {
		goto b
	}
	goto l
D:
	am = b + 20
	an = Fn5082(m, g, am, am, b+28)
	a = m.M
	if an == 1 {
		goto O
	}
	if an == -1 {
		goto b
	}
	goto f
c:
	al = *(*int32)(unsafe.Add(a, uint32(V+q)))
	if al != 0 {
		q = q + 4
		ac = al
		goto F
	}
	goto f
G:
	be = *(*int32)(unsafe.Add(a, uint32(n)+28))
	ai = be
	goto J
H:
	ah = 20
	goto I
K:
	bf = *(*int32)(unsafe.Add(a, uint32(g)+28))
	ak = bf
	goto N
L:
	aj = 20
	goto M
}
func Fn5807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, aT, b, P, C, D, Q, E, R, aU, aV, S, aW, T, aX, U int32
	var F, V, aY, o, W, G, aZ, p, a0, a1, a2, q, X, Y, r, Z int32
	var H, I, aa, a3, ab, a4, ac, ad, a5, s, ae, J, K, af, a6, a7 int32
	var L, a8, i, ag, h, a9, ah, ai, aj, ba, bb, bc, t, ak, al, u int32
	var am, an, ao, ap, bd, be, bf, aq, d, bg, ar, bh, as, bi, bj, f int32
	var v, at, bk, bl, j, k, au, av, N, O, aw, ax, c, e, w, x int32
	var bm, g, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, l, y, aN, aO, z, aP, aQ, A, aR, aS, n int32
	var bn, bo int64
	_, _, _ = a2, a9, bc
	B = 0
	aT = m.G0
	b = aT - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	P = m.G1
	bn = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bo
	if l3 == B {
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto d
	}
	if C == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 68541
	a9 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto y
	}
	ah = h + 5792
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	if l2 < 1 {
		goto A
	}
	ai = 2
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	if l2 < 1 {
		goto C
	}
	aj = h + 24710
D:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj
	ba = m.G10
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, h+98279, b)
	a = m.M
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if t == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ak {
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = al
	if al != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < am {
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = an
	if an != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	ao = m.G1
	Fn5725(m, ao+68534, 361, ao+2436)
	a = m.M
	n = 0
c:
	m.G0 = b + 96
	return n
q:
	y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if y == 0 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		goto g
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	if aO != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if z == 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aP {
		goto h
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ
	if aQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		n = l
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aR {
		n = l
		goto c
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aS
	if aS != 0 {
		n = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	n = l
	goto c
a:
	aM = m.G1
	Fn5725(m, aM+68534, 372, aM+2436)
	a = m.M
	l = 0
	goto q
i:
	bg = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[111])))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if as == 0 {
		goto E
	}
	bi = m.T0[as].(func(*base.Module, int32, int32) int32)(m, d, ar)
	a = m.M
	f = bi
F:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto G
	}
	if 1073741823 < v {
		goto r
	}
	at = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	bk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bl = m.G43
	if bk == bl {
		goto H
	}
	c = 0
	e = f
	w = b + 80 | 4
	x = -2147483647
j:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bm = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[112])))
	if g == 0 {
		goto I
	}
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ay {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ay + 1
J:
	az = m.Env.PyObject_Vectorcall(m, e, w, x, g)
	a = m.M
	if c == 0 {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto k
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto s
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto t
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	if az == 0 {
		goto a
	}
	l = az
	goto q
K:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto L
	}
	bd = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, ap, be)
	a = m.M
	if bf == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	aq = Fn5731(m, L)
	a = m.M
	if aq == 0 {
		goto a
	}
	d = aq
	goto i
l:
	af = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a7 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[109])))
	L = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[110])))
	a8 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, a7, L, a8)
	a = m.M
	if i == 0 {
		goto K
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		d = i
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ag + 1
	d = i
	goto i
n:
	switch l2 + -1 {
	case 0:
		H = B
		goto u
	case 1:
		goto M
	default:
		goto x
	}
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if q == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < X {
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Y
	if Y != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
o:
	aU = m.G1
	aV = Fn5771(m, l3, l1+l2<<2, b+80, b+64, l2, C, aU+68541)
	a = m.M
	if aV < 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if S != 0 {
		F = S
		goto N
	}
	aW = m.G30
	T = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < T {
		goto O
	}
	aX = m.G30
	*(*int32)(unsafe.Add(a, uint32(aX))) = T + 1
O:
	U = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	F = U
N:
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if V != 0 {
		G = V
		goto P
	}
	aY = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[108])))
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = W + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	G = o
P:
	if l2 != 0 {
		J = F
		K = G
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aZ != 0 {
		J = F
		K = G
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 68541
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 98896
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, p+98279, b+32)
	a = m.M
	goto d
p:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	goto o
w:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	goto p
u:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	if H != 0 {
		ad = H
		goto U
	}
	a3 = m.G30
	ab = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ab {
		goto V
	}
	a4 = m.G30
	*(*int32)(unsafe.Add(a, uint32(a4))) = ab + 1
V:
	ac = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	ad = ac
U:
	a5 = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[108])))
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ae {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ae + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	J = ad
	K = s
	goto l
M:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Z {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = Z + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	H = r
	goto u
y:
	ah = h + 6863
	goto z
A:
	ai = 1
	goto B
C:
	aj = h + 98896
	goto D
E:
	bj = m.Env.PyObject_GetAttr(m, d, ar)
	a = m.M
	f = bj
	goto F
v:
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	goto a
G:
	if 1073741823 < v {
		goto a
	}
	aK = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		goto a
	}
	aL = d
	goto v
H:
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < au {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = au + 1
Y:
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = av + 1
Z:
	N = 2
	O = b + 80
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		c = k
		e = j
		w = O
		x = N
		goto j
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		c = k
		e = j
		w = O
		x = N
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = k
	e = j
	w = O
	x = N
	goto j
I:
	if c == 0 {
		goto m
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto m
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ == 0 {
		aL = e
		goto v
	}
	goto a
	goto a
}
func Fn6343(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aP, b, aQ, z, A, J, aR, K, aS, h, r, aT, aU, aV, s int32
	var L, i, N, aW, B, aX, n, O, t, aY, aZ, a0, P, Q, R, a1 int32
	var a2, a3, S, T, j, U, V, u, C, a4, a5, a6, W, X, a7, a8 int32
	var c, Y, Z, aa, ab, ac, a9, ba, v, ad, D, ae, af, ag, ah, ai int32
	var aj, bb, E, bc, o, ak, al, bd, be, bf, am, d, bg, an, bh, ao int32
	var bi, bj, f, w, ap, bk, bl, F, G, aq, ar, as, at, p, au, k int32
	var av, aw, g, ax, ay, az, aA, H, bm, aB, bn, aC, bo, bp, aD, x int32
	var aE, aF, aG, aH, aI, aJ, aK, aL, e, aM, l, y, aN, aO, q int32
	var bq int64
	_, _ = aV, a0
	I = 0
	aP = m.G0
	b = aP - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	aQ = m.G1
	bq = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bq
	if l3 == I {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto b
	}
	if z == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 98896
	aY = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, t+98279, b)
	a = m.M
b:
	T = m.G1
	Fn6214(m, T+80052, 71, T+2050)
	a = m.M
	q = 0
c:
	m.G0 = b + 80
	return q
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		q = l
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		q = l
		goto c
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	if aO != 0 {
		q = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	q = l
	goto c
a:
	aM = m.G1
	Fn6214(m, aM+80052, e, aM+2050)
	a = m.M
	l = 0
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	U = b + 68
	V = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[116])))
	C = *(*int32)(unsafe.Add(a, uint32(u)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[117])))
	if C != a4 {
		goto x
	}
	W = 24
y:
	X = *(*int32)(unsafe.Add(a, uint32(u+W)))
	if X == 0 {
		goto l
	}
	a7 = m.T0[X].(func(*base.Module, int32, int32, int32, int32) int32)(m, u, U, -2147483646, 0)
	a = m.M
	c = a7
z:
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	aa = 72
	if c == 0 {
		e = aa
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + 1
A:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	v = m.Env.PyObject_VectorcallMethod(m, ba, b+64, int32(-2147483647), ac)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto f
	}
	D = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		af = D
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto f
	}
	af = ae
B:
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	if v == 0 {
		e = aa
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ah {
		goto n
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ai
	if ai != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
n:
	aj = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[114])))
	E = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[119])))
	bc = *(*int32)(unsafe.Add(a, uint32(E)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bb, E, bc)
	a = m.M
	if o == 0 {
		goto C
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		d = o
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ak + 1
	d = o
o:
	bg = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[120])))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if ao == 0 {
		goto D
	}
	bi = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, d, an)
	a = m.M
	f = bi
E:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto F
	}
	if 1073741823 < w {
		goto p
	}
	ap = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	bk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bl = m.G43
	if bk == bl {
		goto G
	}
	p = f
	au = b + 68
	k = 0
	av = -2147483648
H:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	g = Fn6204(m, p, au, av)
	a = m.M
	if k == aw {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ax {
		goto g
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ay
	if ay != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < az {
		goto q
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aA
	if aA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	H = 73
	if g == 0 {
		e = H
		goto a
	}
	bm = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[121])))
	bn = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bn)+76))
	if aC == 0 {
		goto I
	}
	bo = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, i, aB, g)
	a = m.M
	aD = bo
J:
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if aD < 0 {
		goto K
	}
	if 1073741823 < x {
		goto r
	}
	aE = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	aF = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < aG {
		l = aF
		goto d
	}
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG + 1
	l = aH
	goto d
L:
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto s
	}
	a1 = m.G11
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_GivenExceptionMatches(m, R, a2)
	a = m.M
	if a3 != 0 {
		goto M
	}
	e = 72
	goto a
N:
	if h == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
h:
	N = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[114])))
	B = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[115])))
	aX = *(*int32)(unsafe.Add(a, uint32(B)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aW, B, aX)
	a = m.M
	if n == 0 {
		goto L
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		j = n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = O + 1
	j = n
	goto e
j:
	if l2 != 1 {
		goto w
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < L {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = L + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	i = s
	goto h
k:
	aR = m.G1
	K = 0
	aS = Fn6335(m, l3, l1+l2<<2, b+64, b+60, l2, z, aR+81865, K)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aS < K {
		goto N
	}
	if l2 != 0 {
		i = h
		goto h
	}
	if h != 0 {
		i = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 98896
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, r+98279, b+32)
	a = m.M
	goto b
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < J {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = J + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	goto k
s:
	S = Fn6217(m, B)
	a = m.M
	if S != 0 {
		j = S
		goto e
	}
	e = 72
	goto a
M:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
l:
	a8 = m.Env.PyObject_VectorcallDict(m, u, U, int32(-2147483646), int32(0))
	a = m.M
	c = a8
	goto z
x:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+85)))
	if a5&8 == 0 {
		goto l
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(C)+28))
	W = a6
	goto y
i:
	e = 73
	goto a
C:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto Q
	}
	bd = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, al, be)
	a = m.M
	if bf == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	am = Fn6217(m, E)
	a = m.M
	if am == 0 {
		goto i
	}
	d = am
	goto o
D:
	bj = m.Env.PyObject_GetAttr(m, d, an)
	a = m.M
	f = bj
	goto E
t:
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	goto i
F:
	aJ = 73
	if 1073741823 < w {
		e = aJ
		goto a
	}
	aK = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		e = aJ
		goto a
	}
	aL = d
	goto t
G:
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aq {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aq + 1
R:
	ar = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ar {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ar + 1
S:
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < as {
		goto u
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	p = F
	au = b + 64
	k = G
	av = 1
	goto H
I:
	bp = m.Env.PyObject_SetAttr(m, i, aB, g)
	a = m.M
	aD = bp
	goto J
K:
	if 1073741823 < x {
		e = H
		goto a
	}
	aI = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	if aI == 0 {
		aL = g
		goto t
	}
	e = H
	goto a
}
func Fn7141(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aT, b, aU, A, B, L, C, aV, aW, j, u, aX, aY, aZ, v int32
	var N, c, a0, O, a1, P, a2, w, a3, a4, a5, Q, R, a6, d, r int32
	var S, T, a7, D, a8, s, U, V, a9, ba, bb, W, f, bc, X, bd int32
	var Y, be, bf, g, bg, bh, bi, Z, bj, bk, e, aa, ab, ac, ad, bl int32
	var bm, ae, x, af, bn, ag, bo, bp, bq, ah, y, ai, aj, ak, al, am int32
	var an, ao, br, E, bs, t, ap, aq, bt, bu, bv, ar, h, bw, as, bx int32
	var at, by, bz, i, F, au, bA, av, bB, aw, bC, bD, k, ax, bE, ay int32
	var az, aA, aB, aC, aD, bF, aE, bG, aF, bH, bI, G, H, I, aG, aH int32
	var aI, aJ, aK, aL, l, n, o, p, q, aM, aN, aO, aP, z, aQ, aR int32
	var aS, J int32
	var bJ int64
	_, _ = aZ, a5
	K = 0
	aT = m.G0
	b = aT - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	aU = m.G1
	bJ = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bJ
	if l3 == K {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto a
	}
	if A == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 87037
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 98896
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, w+98279, b)
	a = m.M
a:
	aS = m.G1
	Fn6817(m, aS+86950, 464, aS+2180)
	a = m.M
	J = 0
h:
	m.G0 = b + 64
	return J
i:
	r = 465
	S = 0
	if d == S {
		H = r
		goto d
	}
	T = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[124])))
	D = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[125])))
	a8 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, a7, D, a8)
	a = m.M
	if s == 0 {
		goto B
	}
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < U {
		f = s
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = U + 1
	f = s
j:
	bc = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[126])))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if Y == 0 {
		goto C
	}
	be = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, c, X)
	a = m.M
	g = be
D:
	if g == 0 {
		aK = f
		goto k
	}
	bg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+87)))
	if bh&16 == 0 {
		goto l
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if Z == 0 {
		goto l
	}
	bj = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, f, g)
	a = m.M
	e = bj
E:
	if e != 0 {
		goto F
	}
	l = 0
	n = d
	o = g
	p = f
	q = r
b:
	Fn6772(m, n)
	a = m.M
	Fn6772(m, p)
	a = m.M
	Fn6772(m, o)
	a = m.M
	Fn6772(m, l)
	a = m.M
	aM = m.G1
	Fn6817(m, aM+86950, q, aM+2180)
	a = m.M
	aN = 0
	aO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aO == aN {
		J = S
		goto h
	}
	aP = aN
	z = aO
G:
	aQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aQ {
		goto m
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aR
	if aR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	J = aP
	goto h
H:
	a6 = m.Env.PyObject_GetAttr(m, c, O)
	a = m.M
	d = a6
	goto i
I:
	if j == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
e:
	a0 = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[123])))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if P == 0 {
		goto H
	}
	a2 = m.T0[P].(func(*base.Module, int32, int32) int32)(m, c, O)
	a = m.M
	d = a2
	goto i
f:
	if l2 != 1 {
		goto A
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < N {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = N + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	c = v
	goto e
g:
	C = 0
	aV = m.G1
	aW = Fn7073(m, l3, l1+l2<<2, b+56, C, b+52, l2, A, aV+87037, C)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aW < C {
		goto I
	}
	if l2 != 0 {
		c = j
		goto e
	}
	if j != 0 {
		c = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 87037
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 98896
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, u+98279, b+32)
	a = m.M
	goto a
z:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	goto g
k:
	aL = 0
	l = aL
	n = d
	o = aL
	p = aK
	q = r
	goto b
n:
	aK = 0
	goto k
o:
	l = aG
	n = 0
	o = aH
	p = aI
	q = aJ
	goto b
d:
	I = 0
	aG = I
	aH = I
	aI = I
	aJ = H
	goto o
B:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto L
	}
	a9 = m.G11
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_GivenExceptionMatches(m, V, ba)
	a = m.M
	if bb == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	W = Fn6820(m, D)
	a = m.M
	if W == 0 {
		goto n
	}
	f = W
	goto j
C:
	bf = m.Env.PyObject_GetAttr(m, c, X)
	a = m.M
	g = bf
	goto D
l:
	bk = m.Env.PyObject_GetAttr(m, f, g)
	a = m.M
	e = bk
	goto E
F:
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto q
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	bl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bm = m.G20
	if bl != bm {
		goto M
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ae <= x {
		goto r
	}
	if x <= ae>>1 {
		goto r
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = af + 1
N:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = x + 1
	bn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(bn+x<<2))) = e
c:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto s
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto t
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	ao = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[124])))
	E = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[125])))
	bs = *(*int32)(unsafe.Add(a, uint32(E)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, br, E, bs)
	a = m.M
	if t == 0 {
		goto O
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		h = t
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ap + 1
	h = t
u:
	bw = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[126])))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if at == 0 {
		goto P
	}
	by = m.T0[at].(func(*base.Module, int32, int32) int32)(m, c, as)
	a = m.M
	i = by
Q:
	F = 466
	if i != 0 {
		goto R
	}
	au = 0
	aG = h
	aH = au
	aI = au
	aJ = F
	goto o
M:
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	ah = 0
	y = m.Env.PyObject_VectorcallMethod(m, bq, b+56, int32(-2147483646), ah)
	a = m.M
	if y != 0 {
		goto S
	}
	l = e
	n = d
	o = 0
	p = ah
	q = r
	goto b
r:
	ag = 0
	bo = m.Env.PyList_Append(m, d, e)
	a = m.M
	if ag <= bo {
		goto c
	}
	l = e
	n = d
	o = 0
	p = ag
	q = r
	goto b
S:
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ai {
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aj
	if aj != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
v:
	H = 466
	goto d
O:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto T
	}
	bt = m.G11
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_GivenExceptionMatches(m, aq, bu)
	a = m.M
	if bv == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
T:
	ar = Fn6820(m, E)
	a = m.M
	if ar == 0 {
		goto v
	}
	h = ar
	goto u
P:
	bz = m.Env.PyObject_GetAttr(m, c, as)
	a = m.M
	i = bz
	goto Q
R:
	bA = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[128])))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if aw == 0 {
		goto U
	}
	bC = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, c, av)
	a = m.M
	k = bC
V:
	if k != 0 {
		goto W
	}
	ax = 0
	l = h
	n = i
	o = ax
	p = ax
	q = F
	goto b
U:
	bD = m.Env.PyObject_GetAttr(m, c, av)
	a = m.M
	k = bD
	goto V
W:
	bE = m.Env.PyObject_SetAttr(m, h, i, k)
	a = m.M
	if bE == -1 {
		l = h
		n = i
		o = k
		p = 0
		q = F
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ay {
		goto w
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = az
	if az != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aA {
		goto x
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	if aB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aC {
		goto y
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aD
	if aD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	bF = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[128])))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bG)+72))
	if aF == 0 {
		goto X
	}
	bH = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, c, aE)
	a = m.M
	G = bH
Y:
	if G != 0 {
		aP = G
		z = c
		goto G
	}
	H = 467
	goto d
X:
	bI = m.Env.PyObject_GetAttr(m, c, aE)
	a = m.M
	G = bI
	goto Y
}
func Fn8591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, aI, b, aJ, A, B, I, C, aK, aL, g, q, aM, aN, aO, r int32
	var J, s, K, aP, D, aQ, k, L, t, aR, aS, aT, N, O, P, aU int32
	var aV, aW, Q, R, e, aX, S, aY, T, aZ, a0, f, u, U, a1, a2 int32
	var E, F, V, W, X, Y, i, l, Z, aa, ab, d, ac, ad, ae, af int32
	var ag, a3, a4, a5, a6, ah, ai, aj, ak, a7, G, v, a8, a9, ba, al int32
	var h, bb, bc, n, w, am, an, bd, be, o, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, x, y, c, aF, j int32
	var z, aG, aH, p int32
	var bf int64
	_, _ = aO, aT
	H = 0
	aI = m.G0
	b = aI - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	aJ = m.G1
	bf = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bf
	if l3 == H {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto b
	}
	if A == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 65914
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 98896
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, t+98279, b)
	a = m.M
b:
	R = m.G1
	Fn8517(m, R+65896, 21, R+2022)
	a = m.M
	p = 0
c:
	m.G0 = b + 64
	return p
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if z == 0 {
		p = j
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aG {
		p = j
		goto c
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aH
	if aH != 0 {
		p = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	p = j
	goto c
a:
	aF = m.G1
	Fn8517(m, aF+65896, c, aF+2022)
	a = m.M
	j = 0
	goto e
f:
	aX = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[132])))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if T == 0 {
		goto u
	}
	aZ = m.T0[T].(func(*base.Module, int32, int32) int32)(m, e, S)
	a = m.M
	f = aZ
v:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto w
	}
	if 1073741823 < u {
		goto k
	}
	U = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a2 = m.G43
	if a1 == a2 {
		goto x
	}
	i = 0
	l = f
	Z = b + 60
	aa = -2147483647
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	ab = 0
	d = Fn8511(m, l, Z, aa, ab)
	a = m.M
	if i == ab {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto g
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		goto l
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	if af != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	ag = 23
	if d == 0 {
		c = ag
		goto a
	}
	a3 = m.G31
	if d == a3 {
		goto m
	}
	a4 = m.G30
	if d == a4 {
		goto m
	}
	a5 = m.G5
	if d != a5 {
		goto z
	}
m:
	a6 = m.G31
	ai = base.B2i32(d == a6)
A:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto n
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if ai != 0 {
		goto B
	}
	a7 = m.G1
	G = 25
	v = m.Env.PyObject_Repr(m, s)
	a = m.M
	if v == 0 {
		c = G
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[133])))
	a9 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ba = m.G17
	if a9 == ba {
		h = v
		goto C
	}
	al = Fn8593(m, v, a8)
	a = m.M
	if al == 0 {
		c = G
		goto a
	}
	h = al
C:
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[134])))
	n = m.Env.PyUnicode_Concat(m, bc, h)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if n == 0 {
		goto D
	}
	if 1073741823 < w {
		goto o
	}
	am = w + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	if am != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	bd = m.G25
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	o = Fn8511(m, be, b+60, -2147483647, an)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	aq = 24
	if o == 0 {
		c = aq
		goto a
	}
	ar = 0
	Fn8549(m, o, ar, ar)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < as {
		c = aq
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = at
	au = 24
	if at == 0 {
		x = au
		y = o
		goto d
	}
	c = au
	goto a
E:
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		goto q
	}
	aU = m.G11
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_GivenExceptionMatches(m, P, aV)
	a = m.M
	if aW != 0 {
		goto F
	}
	c = 23
	goto a
G:
	if g == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
h:
	K = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[130])))
	D = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[131])))
	aQ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aP, D, aQ)
	a = m.M
	if k == 0 {
		goto E
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < L {
		e = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = L + 1
	e = k
	goto f
i:
	if l2 != 1 {
		goto t
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < J {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = J + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	s = r
	goto h
j:
	C = 0
	aK = m.G1
	aL = Fn8592(m, l3, l1+l2<<2, b+56, C, b+52, l2, A, aK+65914, C)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aL < C {
		goto G
	}
	if l2 != 0 {
		s = g
		goto h
	}
	if g != 0 {
		s = g
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 65914
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 98896
	aM = m.G10
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, q+98279, b+32)
	a = m.M
	goto b
s:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < I {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = I + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	goto j
q:
	Q = Fn8519(m, D)
	a = m.M
	if Q != 0 {
		e = Q
		goto f
	}
	c = 23
	goto a
F:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
u:
	a0 = m.Env.PyObject_GetAttr(m, e, S)
	a = m.M
	f = a0
	goto v
d:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	c = x
	goto a
w:
	if u <= 1073741823 {
		goto J
	}
	c = 23
	goto a
x:
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	F = *(*int32)(unsafe.Add(a, uint32(f)+12))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
K:
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
L:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto r
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	i = F
	l = E
	Z = b + 56
	aa = 2
	goto y
D:
	if 1073741823 < w {
		c = G
		goto a
	}
	aB = w + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	aC = 25
	if aB == 0 {
		x = aC
		y = h
		goto d
	}
	c = aC
	goto a
M:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		c = ag
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	aA = 23
	if az == 0 {
		x = aA
		y = d
		goto d
	}
	c = aA
	goto a
z:
	ah = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ah < 0 {
		goto M
	}
	ai = ah
	goto A
B:
	av = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aw {
		j = av
		goto e
	}
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw + 1
	j = ax
	goto e
J:
	aD = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	aE = 23
	if aD != 0 {
		c = aE
		goto a
	}
	x = aE
	y = e
	goto d
}
func Fn8913(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aN, b, O, aO, C, D, P, E, Q, F, aP, aQ, R, aR, t, S int32
	var G, aS, u, aT, aU, aV, v, T, U, w, V, H, I, W, aW, x int32
	var X, y, d, J, Y, K, aX, aY, g, Z, aZ, a0, e, aa, ab, ac int32
	var ad, a1, ae, a2, af, a3, l, a4, ag, ah, ai, a5, a6, a7, z, aj int32
	var ak, al, a8, c, a9, am, ba, an, L, bb, bc, N, ao, bd, be, bf int32
	var bg, ap, aq, n, ar, as, at, bh, h, au, bi, bj, av, aw, ax, ay int32
	var az, i, j, k, aA, aB, aC, aD, o, p, aE, q, r, aF, aG, aH int32
	var aI, f, A, aJ, aK, B, aL, aM, s int32
	var bk int64
	_, _, _ = aV, a4, a7
	aN = m.G0
	b = aN - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	O = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aO
	bk = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	if l3 == 0 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto h
	}
	if C == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 10297
	a4 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto z
	}
	ag = l + 5792
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	if l2 < 1 {
		goto B
	}
	ah = 2
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	if l2 < 1 {
		goto D
	}
	ai = l + 24710
E:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	a5 = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, l+98279, b)
	a = m.M
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	al = m.G1
	Fn8843(m, al+10276, 65, al+1735)
	a = m.M
	s = 0
d:
	m.G0 = b + 80
	return s
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		s = f
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aL {
		s = f
		goto d
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aM
	if aM != 0 {
		s = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	s = f
	goto d
n:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		goto o
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if q == 0 {
		f = r
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aH {
		f = r
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aI
	if aI != 0 {
		f = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	f = r
	goto a
b:
	aE = m.G1
	Fn8843(m, aE+10276, p, aE+1735)
	a = m.M
	q = o
	r = 0
	goto n
F:
	o = n
	p = 68
	goto b
e:
	aD = m.G1
	Fn8843(m, aD+10276, 66, aD+1735)
	a = m.M
	f = 0
	goto a
G:
	if 1073741823 < K {
		goto e
	}
	aC = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto e
p:
	if c != 0 {
		goto H
	}
	o = 0
	p = 67
	goto b
I:
	a8 = m.Env.PyObject_GetAttr(m, d, ae)
	a = m.M
	c = a8
	goto p
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		K = J
		goto J
	}
	Y = J + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	K = Y
J:
	aX = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	aY = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[138])))
	if g == 0 {
		goto G
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Z + 1
K:
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[139])))
	e = m.Env.PyObject_VectorcallMethod(m, a0, b+64, int32(-2147483647), g)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto q
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto r
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if e == 0 {
		goto e
	}
	a1 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[140])))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if af == 0 {
		goto I
	}
	a3 = m.T0[af].(func(*base.Module, int32, int32) int32)(m, d, ae)
	a = m.M
	c = a3
	goto p
k:
	switch l2 + -1 {
	case 0:
		H = 0
		goto s
	case 1:
		goto L
	default:
		goto y
	}
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if v == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
l:
	F = 0
	aP = m.G1
	aQ = Fn8889(m, l3, l1+l2<<2, b+64, F, b+56, l2, C, aP+10297, F)
	a = m.M
	if aQ < F {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if R != 0 {
		G = R
		goto M
	}
	aR = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[137])))
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < S {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = S + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	G = t
M:
	if l2 != 0 {
		y = G
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aS != 0 {
		y = G
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 10297
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 98896
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, u+98279, b+32)
	a = m.M
	goto h
m:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Q {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Q + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	goto l
x:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto m
s:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	if H != 0 {
		y = H
		goto f
	}
	aW = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[137])))
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < X {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = X + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	y = x
	goto f
L:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < V {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = V + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	H = w
	goto s
z:
	ag = l + 6863
	goto A
B:
	ah = 1
	goto C
D:
	ai = l + 98896
	goto E
H:
	a9 = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[141])))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(ba)+64))
	if an == 0 {
		goto T
	}
	L = 67
	bb = m.G1
	bc = m.Env.Py_EnterRecursiveCall(m, bb+15237)
	a = m.M
	if bc == 0 {
		goto U
	}
	i = c
	j = L
	k = 0
g:
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	if aA <= 1073741823 {
		goto V
	}
	o = k
	p = j
	goto b
t:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto u
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = at + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	bh = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[142])))
	if h == 0 {
		goto X
	}
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = au + 1
Y:
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[143])))
	av = m.Env.PyObject_VectorcallMethod(m, bj, b+64, int32(-2147483646), h)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto v
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ay {
		goto w
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = az
	if az != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	if av == 0 {
		goto F
	}
	q = n
	r = av
	goto n
T:
	ap = 0
	aq = m.Env.PyObject_Call(m, c, am, ap)
	a = m.M
	if aq != 0 {
		n = aq
		goto t
	}
	i = c
	j = 67
	k = ap
	goto g
U:
	N = 0
	ao = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, c, am, N)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ao != 0 {
		n = ao
		goto t
	}
	bd = m.Env.PyErr_Occurred(m)
	a = m.M
	if bd != 0 {
		i = c
		j = L
		k = N
		goto g
	}
	be = m.G1
	bf = m.G12
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	m.Env.PyErr_SetString(m, bg, be+46857)
	a = m.M
	i = c
	j = L
	k = N
	goto g
X:
	i = e
	j = 68
	k = n
	goto g
V:
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	if aB != 0 {
		o = k
		p = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	o = k
	p = j
	goto b
}
func Fn9584(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, aW, b, d, H, I, f, J, K, aX, C, D, L, N, O, aY int32
	var aZ, g, P, Q, R, S, T, U, V, W, X, Y, v, Z, w, a0 int32
	var a1, a2, h, a3, aa, a4, a5, a6, l, a7, ab, a8, ac, a9, ba, ad int32
	var ae, af, ag, n, bb, bc, bd, ah, ai, aj, x, E, be, bf, bg, ak int32
	var al, bh, bi, i, am, an, bj, ao, bk, ap, bl, bm, c, aq, ar, e int32
	var bn, as, F, bo, bp, at, bq, br, bs, bt, au, y, av, aw, ax, ay int32
	var az, aA, aB, aC, aD, j, o, p, aE, aF, z, A, aG, aH, q, aI int32
	var G, aJ, t, u, aK, aL, s, aM, aN, aO, aP, aQ, B, bu, bv, bw int32
	var aR, aS, aT, aU, aV, r int32
	var bx int64
	_, _ = a2, bw
	k = 0
	aW = m.G0
	b = aW - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == k {
		r = k
		goto b
	}
	H = 1
	if H < l2 {
		goto x
	}
	I = H
y:
	f = m.Env.PyTuple_FromArray(m, l1+4, I+-1)
	a = m.M
	if f != 0 {
		goto z
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		r = k
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K == 0 {
		aQ = k
		goto g
	}
	r = k
b:
	m.G0 = b + 80
	return r
a:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto h
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto i
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	aV = m.G1
	Fn9448(m, aV+12362, 311, aV+741)
	a = m.M
	r = k
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 12525
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 98896
	bu = m.G10
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, B+98279, b+32)
	a = m.M
	goto a
g:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = aQ
	goto b
z:
	aX = m.G1
	bx = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	if l3 == 0 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto a
	}
	if C == 0 {
		goto k
	}
	if l2 == 0 {
		goto A
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < L {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = L + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
A:
	N = 1
	if l2 < N {
		goto C
	}
	O = N
D:
	aY = m.G1
	aZ = Fn9537(m, l3, l1+l2<<2, b+64, d, b+60, O, C, aY+12525, 1)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aZ < 0 {
		goto E
	}
	if 0 < l2 {
		h = g
		goto e
	}
	P = (1 - l2) & 7
	if P == 0 {
		U = l2
		goto F
	}
	Q = l2
	R = P
G:
	if g == 0 {
		goto j
	}
	S = Q + 1
	T = R + -1
	if T != 0 {
		Q = S
		R = T
		goto G
	}
	U = S
F:
	if uint32(l2+6) < 7 {
		h = g
		goto e
	}
	V = U + -1
H:
	if g == 0 {
		goto j
	}
	W = V + 8
	if W != 0 {
		V = W
		goto H
	}
	h = g
e:
	a3 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[145])))
	a4 = m.Env.PyDict_Pop(m, d, aa, b+64)
	a = m.M
	if a4 != 0 {
		goto I
	}
	a5 = m.G54
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	m.Env.PyErr_SetObject(m, a6, aa)
	a = m.M
	q = 312
c:
	aI = m.G1
	Fn9448(m, aI+12362, q, aI+741)
	a = m.M
	G = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aJ == G {
		s = G
		goto f
	}
	t = aJ
	u = G
l:
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aK {
		s = u
		goto f
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aL
	if aL != 0 {
		s = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	s = u
f:
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		goto m
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		r = s
		goto b
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		r = s
		goto b
	}
	aQ = s
	goto g
x:
	I = l2
	goto y
k:
	if l2 < 1 {
		goto J
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Z {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = Z + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	h = v
	goto e
C:
	O = l2
	goto D
E:
	if g == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 12525
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 98896
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, w+98279, b)
	a = m.M
	goto a
I:
	l = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if l == 0 {
		q = 312
		goto c
	}
	a7 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[146])))
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(a8)+76))
	if ac == 0 {
		goto L
	}
	a9 = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, h, ab, l)
	a = m.M
	ad = a9
M:
	ae = 0
	if ae <= ad {
		goto N
	}
	j = l
	o = ae
	p = 312
d:
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aE {
		goto n
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aF
	if aF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if o == 0 {
		q = p
		goto c
	}
	z = o
	A = p
O:
	aG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aG {
		q = A
		goto c
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aH
	if aH != 0 {
		q = A
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	q = A
	goto c
L:
	ba = m.Env.PyObject_SetAttr(m, h, ab, l)
	a = m.M
	ad = ba
	goto M
o:
	q = 313
	goto c
N:
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n == 0 {
		bb = m.G1
		bc = m.G6
		bd = *(*int32)(unsafe.Add(a, uint32(bc)))
		m.Env.PyErr_SetString(m, bd, bb+46286)
		a = m.M
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ah + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ai = b + 68
	aj = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[147])))
	E = *(*int32)(unsafe.Add(a, uint32(x)+4))
	be = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[148])))
	if E != be {
		goto Q
	}
	ak = 24
R:
	al = *(*int32)(unsafe.Add(a, uint32(x+ak)))
	if al == 0 {
		goto q
	}
	bh = m.T0[al].(func(*base.Module, int32, int32, int32, int32) int32)(m, x, ai, -2147483646, 0)
	a = m.M
	i = bh
S:
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	if i == 0 {
		goto o
	}
	bj = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[149])))
	bk = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if ap == 0 {
		goto T
	}
	bl = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, i, ao)
	a = m.M
	c = bl
U:
	if c != 0 {
		goto V
	}
	j = i
	o = 0
	p = 313
	goto d
q:
	bi = m.Env.PyObject_VectorcallDict(m, x, ai, int32(-2147483646), int32(0))
	a = m.M
	i = bi
	goto S
Q:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(E)+85)))
	if bf&8 == 0 {
		goto q
	}
	bg = *(*int32)(unsafe.Add(a, uint32(E)+28))
	ak = bg
	goto R
T:
	bm = m.Env.PyObject_GetAttr(m, i, ao)
	a = m.M
	c = bm
	goto U
V:
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		goto s
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	if ar != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	e = m.Env.PyDict_Copy(m, d)
	a = m.M
	if e == 0 {
		z = c
		A = 313
		goto O
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bn)+64))
	if as == 0 {
		goto W
	}
	F = 313
	bo = m.G1
	bp = m.Env.Py_EnterRecursiveCall(m, bo+15237)
	a = m.M
	if bp != 0 {
		j = e
		o = c
		p = F
		goto d
	}
	at = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, c, f, e)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if at != 0 {
		y = at
		goto t
	}
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq != 0 {
		j = e
		o = c
		p = F
		goto d
	}
	br = m.G1
	bs = m.G12
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	m.Env.PyErr_SetString(m, bt, br+46857)
	a = m.M
	j = e
	o = c
	p = F
	goto d
t:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto u
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto v
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < az {
		goto w
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aA
	if aA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	aB = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aC {
		t = h
		u = aB
		goto l
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC + 1
	t = h
	u = aD
	goto l
W:
	au = m.Env.PyObject_Call(m, c, f, e)
	a = m.M
	if au != 0 {
		y = au
		goto t
	}
	j = e
	o = c
	p = 313
	goto d
}
func Fn9599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, aW, b, d, H, I, f, J, K, aX, C, D, L, N, O, aY int32
	var aZ, g, P, Q, R, S, T, U, V, W, X, Y, v, Z, w, a0 int32
	var a1, a2, h, a3, aa, a4, a5, a6, l, a7, ab, a8, ac, a9, ba, ad int32
	var ae, af, ag, n, bb, bc, bd, ah, ai, aj, x, E, be, bf, bg, ak int32
	var al, bh, bi, i, am, an, bj, ao, bk, ap, bl, bm, c, aq, ar, e int32
	var bn, as, F, bo, bp, at, bq, br, bs, bt, au, y, av, aw, ax, ay int32
	var az, aA, aB, aC, aD, j, o, p, aE, aF, z, A, aG, aH, q, aI int32
	var G, aJ, t, u, aK, aL, s, aM, aN, aO, aP, aQ, B, bu, bv, bw int32
	var aR, aS, aT, aU, aV, r int32
	var bx int64
	_, _ = a2, bw
	k = 0
	aW = m.G0
	b = aW - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == k {
		r = k
		goto b
	}
	H = 1
	if H < l2 {
		goto x
	}
	I = H
y:
	f = m.Env.PyTuple_FromArray(m, l1+4, I+-1)
	a = m.M
	if f != 0 {
		goto z
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		r = k
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K == 0 {
		aQ = k
		goto g
	}
	r = k
b:
	m.G0 = b + 80
	return r
a:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto h
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto i
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	aV = m.G1
	Fn9448(m, aV+12480, 457, aV+741)
	a = m.M
	r = k
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 12525
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 98896
	bu = m.G10
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, B+98279, b+32)
	a = m.M
	goto a
g:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = aQ
	goto b
z:
	aX = m.G1
	bx = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	if l3 == 0 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto a
	}
	if C == 0 {
		goto k
	}
	if l2 == 0 {
		goto A
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < L {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = L + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
A:
	N = 1
	if l2 < N {
		goto C
	}
	O = N
D:
	aY = m.G1
	aZ = Fn9537(m, l3, l1+l2<<2, b+64, d, b+60, O, C, aY+12525, 1)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aZ < 0 {
		goto E
	}
	if 0 < l2 {
		h = g
		goto e
	}
	P = (1 - l2) & 7
	if P == 0 {
		U = l2
		goto F
	}
	Q = l2
	R = P
G:
	if g == 0 {
		goto j
	}
	S = Q + 1
	T = R + -1
	if T != 0 {
		Q = S
		R = T
		goto G
	}
	U = S
F:
	if uint32(l2+6) < 7 {
		h = g
		goto e
	}
	V = U + -1
H:
	if g == 0 {
		goto j
	}
	W = V + 8
	if W != 0 {
		V = W
		goto H
	}
	h = g
e:
	a3 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[150])))
	a4 = m.Env.PyDict_Pop(m, d, aa, b+64)
	a = m.M
	if a4 != 0 {
		goto I
	}
	a5 = m.G54
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	m.Env.PyErr_SetObject(m, a6, aa)
	a = m.M
	q = 458
c:
	aI = m.G1
	Fn9448(m, aI+12480, q, aI+741)
	a = m.M
	G = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aJ == G {
		s = G
		goto f
	}
	t = aJ
	u = G
l:
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aK {
		s = u
		goto f
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aL
	if aL != 0 {
		s = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	s = u
f:
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		goto m
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		r = s
		goto b
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		r = s
		goto b
	}
	aQ = s
	goto g
x:
	I = l2
	goto y
k:
	if l2 < 1 {
		goto J
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Z {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = Z + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	h = v
	goto e
C:
	O = l2
	goto D
E:
	if g == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 12525
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 98896
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, w+98279, b)
	a = m.M
	goto a
I:
	l = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if l == 0 {
		q = 458
		goto c
	}
	a7 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[151])))
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(a8)+76))
	if ac == 0 {
		goto L
	}
	a9 = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, h, ab, l)
	a = m.M
	ad = a9
M:
	ae = 0
	if ae <= ad {
		goto N
	}
	j = l
	o = ae
	p = 458
d:
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aE {
		goto n
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aF
	if aF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if o == 0 {
		q = p
		goto c
	}
	z = o
	A = p
O:
	aG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aG {
		q = A
		goto c
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aH
	if aH != 0 {
		q = A
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	q = A
	goto c
L:
	ba = m.Env.PyObject_SetAttr(m, h, ab, l)
	a = m.M
	ad = ba
	goto M
o:
	q = 459
	goto c
N:
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n == 0 {
		bb = m.G1
		bc = m.G6
		bd = *(*int32)(unsafe.Add(a, uint32(bc)))
		m.Env.PyErr_SetString(m, bd, bb+46286)
		a = m.M
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ah + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ai = b + 68
	aj = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[147])))
	E = *(*int32)(unsafe.Add(a, uint32(x)+4))
	be = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[148])))
	if E != be {
		goto Q
	}
	ak = 24
R:
	al = *(*int32)(unsafe.Add(a, uint32(x+ak)))
	if al == 0 {
		goto q
	}
	bh = m.T0[al].(func(*base.Module, int32, int32, int32, int32) int32)(m, x, ai, -2147483646, 0)
	a = m.M
	i = bh
S:
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	if i == 0 {
		goto o
	}
	bj = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[149])))
	bk = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if ap == 0 {
		goto T
	}
	bl = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, i, ao)
	a = m.M
	c = bl
U:
	if c != 0 {
		goto V
	}
	j = i
	o = 0
	p = 459
	goto d
q:
	bi = m.Env.PyObject_VectorcallDict(m, x, ai, int32(-2147483646), int32(0))
	a = m.M
	i = bi
	goto S
Q:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(E)+85)))
	if bf&8 == 0 {
		goto q
	}
	bg = *(*int32)(unsafe.Add(a, uint32(E)+28))
	ak = bg
	goto R
T:
	bm = m.Env.PyObject_GetAttr(m, i, ao)
	a = m.M
	c = bm
	goto U
V:
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		goto s
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	if ar != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	e = m.Env.PyDict_Copy(m, d)
	a = m.M
	if e == 0 {
		z = c
		A = 459
		goto O
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bn)+64))
	if as == 0 {
		goto W
	}
	F = 459
	bo = m.G1
	bp = m.Env.Py_EnterRecursiveCall(m, bo+15237)
	a = m.M
	if bp != 0 {
		j = e
		o = c
		p = F
		goto d
	}
	at = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, c, f, e)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if at != 0 {
		y = at
		goto t
	}
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq != 0 {
		j = e
		o = c
		p = F
		goto d
	}
	br = m.G1
	bs = m.G12
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	m.Env.PyErr_SetString(m, bt, br+46857)
	a = m.M
	j = e
	o = c
	p = F
	goto d
t:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto u
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto v
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < az {
		goto w
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aA
	if aA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	aB = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aC {
		t = h
		u = aB
		goto l
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC + 1
	t = h
	u = aD
	goto l
W:
	au = m.Env.PyObject_Call(m, c, f, e)
	a = m.M
	if au != 0 {
		y = au
		goto t
	}
	j = e
	o = c
	p = 459
	goto d
}
func Fn9938(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bu, f, c, bv, bw, ah, bx, by, bz, bA, ai, R, bB, aj, bC, bD int32
	var d, ak, bE, bF, al, am, an, G, bG, ao, bH, H, I, J, S, ap int32
	var aq, T, bI, bJ, w, o, g, p, i, bK, bL, ar, bM, U, as, V int32
	var at, W, au, X, av, aw, bN, bO, bP, q, ax, ay, az, aA, aB, aC int32
	var b, aD, h, aE, bQ, bR, aF, aG, K, aH, bS, aI, Y, aJ, aK, x int32
	var bT, bU, bV, bW, aL, aM, bX, bY, bZ, L, aN, Z, aO, aP, aQ, aa int32
	var y, z, aR, aS, e, aT, aU, b0, ab, j, A, b1, b2, aV, aW, aX int32
	var aY, aZ, B, C, N, a0, a1, O, a2, a3, ac, a4, b3, a5, P, a6 int32
	var a7, a8, a9, ba, bb, bc, b4, bd, be, b5, b6, b7, k, l, ad, ae int32
	var bf, bg, D, E, F, bh, bi, bj, bk, r, s, t, u, v, bl, bm int32
	var bn, bo, bp, bq, br, bs, n, af, b8, bt, Q, ag int32
	_, _, _ = bW, bZ, b7
	bu = m.G0
	f = bu - 48
	m.G0 = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bv {
	case 0:
		goto D
	case 1:
		goto E
	default:
		ag = 0
	}
o:
	m.G0 = f + 48
	return ag
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9782(m, l0)
	a = m.M
	ag = Q
	goto o
a:
	af = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if b8 == af {
		Q = af
		goto d
	}
	bt = m.G1
	Fn9940(m)
	a = m.M
	Fn9771(m, bt+87610, n, bt+2156)
	a = m.M
	Q = af
	goto d
h:
	if s == 0 {
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bl {
		goto i
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bm
	if bm != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	if t == 0 {
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bn {
		goto j
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bo
	if bo != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	if u == 0 {
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bp {
		goto k
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bq
	if bq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	if v == 0 {
		n = r
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < br {
		n = r
		goto a
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bs
	if bs != 0 {
		n = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	n = r
	goto a
p:
	r = bh
	s = bi
	t = bj
	u = bk
	v = 0
	goto h
c:
	bh = D
	bi = E
	bj = F
	bk = 0
	goto p
b:
	ad = 471
	ae = 0
	bf = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bf {
		D = ad
		E = l
		F = ae
		goto c
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bg
	if bg != 0 {
		D = ad
		E = l
		F = ae
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	D = ad
	E = l
	F = ae
	goto c
q:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bQ = m.G21
	if aE == bQ {
		goto F
	}
	bR = m.G20
	if aE != bR {
		goto G
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aF != 2 {
		x = aF
		goto r
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	K = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aH {
		aI = aG
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aH + 1
	bS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aI = bS
H:
	Y = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aJ <= 1073741823 {
		aP = aJ
		aQ = K
		aa = Y
		goto s
	}
	y = K
	z = Y
t:
	aR = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aR {
		B = y
		C = z
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aS
	if aS == 0 {
		aX = b
		aY = y
		aZ = z
		goto u
	}
	B = y
	C = z
e:
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	if N == 0 {
		goto l
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a0 {
		goto l
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = a1
	if a1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
l:
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C
	if O == 0 {
		goto m
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a2 {
		goto m
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = a3
	if a3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
m:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a4 {
		a5 = ac
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = a4 + 1
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a5 = b3
I:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aC
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if P == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a6 {
		goto n
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = a7
	if a7 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ag = a5
	goto o
f:
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		goto v
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ay
	if ay != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	az = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aA {
		Q = az
		goto d
	}
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA + 1
	Q = aB
	goto d
J:
	av = m.T0[o].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if av != 0 {
		aC = w
		b = av
		aD = o
		h = g
		goto q
	}
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		q = g
		goto f
	}
	bN = m.G22
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = Fn9795(m, aw, bO)
	a = m.M
	if bP != 0 {
		goto K
	}
	D = 471
	E = g
	F = 0
	goto c
w:
	bK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bL = m.G20
	ar = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if bK != bL {
		goto L
	}
	if ar <= p {
		q = i
		goto f
	}
	bM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	U = *(*int32)(unsafe.Add(a, uint32(bM+p<<2)))
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	if as < 1073741824 {
		W = U
		au = as
		goto x
	}
	X = U
y:
	aC = p + 1
	b = X
	aD = 0
	h = i
	goto q
g:
	if o != 0 {
		goto J
	}
	p = w
	i = g
	goto w
E:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	T = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = T
	if l2 == T {
		goto M
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	w = bJ
	o = bI
	g = aq
	goto g
D:
	bw = m.G5
	if l2 == bw {
		goto N
	}
	ah = 470
	if l2 == 0 {
		n = ah
		goto a
	}
	bx = m.G1
	by = m.G10
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	m.Env.PyErr_SetString(m, bz, bx+30419)
	a = m.M
	n = ah
	goto a
N:
	bA = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[152])))
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if aj == 0 {
		goto O
	}
	bC = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, R, ai)
	a = m.M
	d = bC
P:
	if d != 0 {
		goto Q
	}
	n = 471
	goto a
O:
	bD = m.Env.PyObject_GetAttr(m, R, ai)
	a = m.M
	d = bD
	goto P
Q:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bE = m.G20
	if ak == bE {
		goto R
	}
	bF = m.G21
	if ak != bF {
		goto S
	}
R:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if al <= 1073741823 {
		goto T
	}
	p = 0
	i = d
	goto w
z:
	if 1073741823 < S {
		w = H
		o = I
		g = J
		goto g
	}
	ap = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		w = H
		o = I
		g = J
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	w = H
	o = I
	g = J
	goto g
S:
	G = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if G != 0 {
		goto U
	}
	k = d
	l = 0
	goto b
T:
	am = al + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	an = 0
	H = an
	I = an
	J = d
	S = am
	goto z
U:
	bG = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bG)+112))
	if ao == 0 {
		k = d
		l = G
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	H = -1
	I = ao
	J = G
	S = bH
	goto z
M:
	D = 472
	E = aq
	F = T
	goto c
x:
	*(*int32)(unsafe.Add(a, uint32(W))) = au + 1
	X = W
	goto y
L:
	if ar <= p {
		q = i
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(i+p<<2+16)))
	at = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < at {
		X = V
		goto y
	}
	W = V
	au = at
	goto x
K:
	m.Env.PyErr_Clear(m)
	a = m.M
	q = g
	goto f
A:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a9 {
		goto B
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ba
	if ba != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	bb = 471
	bc = 0
	b4 = Fn9908(m)
	a = m.M
	if b4 != 0 {
		bh = bb
		bi = h
		bj = j
		bk = bc
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = a8
	bd = m.G1
	if j != 0 {
		goto V
	}
	be = 24710
W:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = bd + be
	b5 = m.G25
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, bd+49421, f+32)
	a = m.M
	r = bb
	s = h
	t = j
	u = bc
	v = 0
	goto h
u:
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	B = aY
	C = aZ
	goto e
G:
	e = m.Env.PyObject_GetIter(m, b)
	a = m.M
	if e == 0 {
		k = b
		l = h
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aT {
		goto C
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aU
	if aU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
C:
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(b0)+112))
	j = m.T0[ab].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if j != 0 {
		goto X
	}
	a8 = 0
	goto A
s:
	*(*int32)(unsafe.Add(a, uint32(aa))) = aP + 1
	y = aQ
	z = aa
	goto t
Y:
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aN {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aN + 1
Z:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741824 <= aO {
		y = L
		z = Z
		goto t
	}
	aP = aO
	aQ = L
	aa = Z
	goto s
r:
	if x < 3 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 2
	bT = m.G1
	bU = m.G25
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, bT+98363, f)
	a = m.M
	k = b
	l = h
	goto b
F:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aK == 2 {
		goto Y
	}
	x = aK
	goto r
aa:
	if x < 0 {
		k = b
		l = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = x
	aL = m.G1
	if x == 1 {
		goto ab
	}
	aM = 24710
ac:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aL + aM
	bX = m.G25
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, aL+49421, f+16)
	a = m.M
	k = b
	l = h
	goto b
ab:
	aM = 98896
	goto ac
X:
	A = m.T0[ab].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if A == 0 {
		a8 = 1
		goto A
	}
	b1 = m.T0[ab].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b2 = Fn9907(m, b1, 2)
	a = m.M
	if !(0 <= b2) {
		r = 471
		s = h
		t = j
		u = A
		v = e
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aV {
		B = j
		C = A
		goto e
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	if aW != 0 {
		B = j
		C = A
		goto e
	}
	aX = e
	aY = j
	aZ = A
	goto u
V:
	be = 98896
	goto W
}
func Fn9970(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aO, b, L, aP, C, D, N, E, O, F, aQ, aR, P, aS, Q, aT int32
	var R, G, aU, q, aV, aW, aX, r, S, T, s, U, H, I, V, aY int32
	var W, aZ, X, f, a0, Y, a1, Z, a2, a3, e, a4, a5, a6, d, n int32
	var aa, ab, ac, a7, ad, a8, ae, a9, i, g, h, ba, bb, bc, j, bd int32
	var af, ag, ah, be, bf, bg, t, ai, aj, ak, al, am, an, u, J, bh int32
	var bi, bj, ao, ap, bk, bl, c, aq, ar, as, at, bm, bn, v, au, K int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, bo, aE, bp, bq, w, x, y int32
	var z, aF, k, l, o, aG, aH, aI, aJ, A, aK, aL, B, aM, aN, p int32
	var br int64
	_, _, _ = aX, bd, bg
	aO = m.G0
	b = aO - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	L = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aP
	br = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = br
	if l3 == 0 {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto f
	}
	if C == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 81865
	bd = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto y
	}
	af = j + 5792
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	if l2 < 1 {
		goto A
	}
	ag = 2
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag
	if l2 < 1 {
		goto C
	}
	ah = j + 24710
D:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah
	be = m.G10
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, j+98279, b)
	a = m.M
a:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	ak = m.G1
	Fn9771(m, ak+79186, 991, ak+2156)
	a = m.M
	p = 0
b:
	m.G0 = b + 80
	return p
h:
	if l == 0 {
		goto i
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aG {
		goto i
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aH
	if aH != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aI {
		goto p
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aJ
	if aJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		goto j
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		p = k
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aM {
		p = k
		goto b
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aN
	if aN != 0 {
		p = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	p = k
	goto b
c:
	aF = m.G1
	Fn9771(m, aF+79186, x, aF+2156)
	a = m.M
	k = 0
	l = y
	o = z
	goto h
d:
	x = 993
	y = 0
	z = w
	goto c
E:
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	bo = m.G5
	if 1073741823 < aD {
		w = bo
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	bp = m.G5
	if aE != 0 {
		w = bp
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	bq = m.G5
	w = bq
	goto d
F:
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < al {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = al + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	am = b + 68
	an = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[155])))
	J = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[156])))
	if J != bh {
		goto H
	}
	ao = 24
I:
	ap = *(*int32)(unsafe.Add(a, uint32(u+ao)))
	if ap == 0 {
		goto q
	}
	bk = m.T0[ap].(func(*base.Module, int32, int32, int32, int32) int32)(m, u, am, -2147483646, 0)
	a = m.M
	c = bk
J:
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aq {
		goto r
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ar
	if ar != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	as = 995
	if c == 0 {
		x = as
		y = i
		z = g
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = at + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	v = m.Env.PyObject_VectorcallMethod(m, bn, b+64, int32(-2147483646), int32(0))
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto k
	}
	K = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		aw = K
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto k
	}
	aw = av
L:
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if v == 0 {
		x = as
		y = i
		z = g
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ay {
		goto s
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = az
	if az != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	aA = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
		k = aA
		l = i
		o = g
		goto h
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB + 1
	k = aC
	l = i
	o = g
	goto h
e:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = Y + 1
M:
	a1 = m.G5
	if f != a1 {
		i = 0
		g = f
		goto N
	}
	Z = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[159])))
	e = Fn9760(m, a3, b+64, 1)
	a = m.M
	a4 = m.G5
	if e == 0 {
		w = a4
		goto d
	}
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[158])))
	d = Fn9761(m, e, a6)
	a = m.M
	if d == 0 {
		goto E
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = n + 1
	if n == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto t
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ac + 1
O:
	a7 = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ad {
		goto u
	}
	a8 = m.G5
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = ae
	if ae != 0 {
		goto u
	}
	a9 = m.G5
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
u:
	i = d
	g = d
N:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto F
	}
	ba = m.G1
	bb = m.G6
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	m.Env.PyErr_SetString(m, bc, ba+46286)
	a = m.M
	x = 995
	y = i
	z = g
	goto c
m:
	switch l2 + -1 {
	case 0:
		H = 0
		goto v
	case 1:
		goto P
	default:
		goto x
	}
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if r == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < S {
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = T
	if T != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto a
n:
	F = 0
	aQ = m.G1
	aR = Fn9873(m, l3, l1+l2<<2, b+64, F, b+56, l2, C, aQ+81865, F)
	a = m.M
	if aR < F {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P != 0 {
		G = P
		goto Q
	}
	aS = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < Q {
		goto R
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = Q + 1
R:
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	G = R
Q:
	if l2 != 0 {
		f = G
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aU != 0 {
		f = G
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 98896
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, q+98279, b+32)
	a = m.M
	goto f
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < O {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = O + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	goto n
w:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < N {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = N + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto o
v:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < V {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = V + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	if H != 0 {
		f = H
		goto e
	}
	aY = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < W {
		goto V
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = W + 1
V:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	f = X
	goto e
P:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < U {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = U + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	H = s
	goto v
y:
	af = j + 6863
	goto z
A:
	ag = 1
	goto B
C:
	ah = j + 98896
	goto D
q:
	bl = m.Env.PyObject_VectorcallDict(m, u, am, int32(-2147483646), int32(0))
	a = m.M
	c = bl
	goto J
H:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(J)+85)))
	if bi&8 == 0 {
		goto q
	}
	bj = *(*int32)(unsafe.Add(a, uint32(J)+28))
	ao = bj
	goto I
}
