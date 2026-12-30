//go:build !arm64 && !amd64

package p105

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p104"
	"unsafe"
)

func Fn694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, aH, b, aI, z, A, G, B, aJ, aK, h, s, aL, aM, aN, t int32
	var H, c, aO, I, aP, J, aQ, u, aR, aS, aT, K, L, aU, e, aV int32
	var aW, aX, aY, N, O, P, Q, v, R, aZ, a0, g, S, T, a1, a2 int32
	var a3, a4, U, V, a5, C, a6, l, W, X, a7, a8, a9, Y, k, Z int32
	var ba, bb, f, aa, ab, ac, ad, bc, bd, ae, af, ag, be, D, w, ah int32
	var ai, aj, ak, al, am, an, ao, bf, bg, ap, bh, bi, n, aq, ar, as int32
	var at, au, bj, bk, av, bl, bm, o, aw, ax, ay, az, p, q, aA, aB int32
	var x, y, d, aC, E, aD, i, j, aE, aF, aG, r int32
	var bn int64
	_, _ = aN, aT
	F = 0
	aH = m.G0
	b = aH - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	aI = m.G1
	bn = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bn
	if l3 == F {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto b
	}
	if z == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 106154
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 122975
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, u+122397, b)
	a = m.M
b:
	aG = m.G1
	Fn388(m, aG+106135, 1945, aG+2351)
	a = m.M
	r = 0
c:
	m.G0 = b + 80
	return r
j:
	if e != 0 {
		goto x
	}
	d = 1953
a:
	aC = m.G1
	Fn388(m, aC+106135, d, aC+2351)
	a = m.M
	E = 0
	aD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aD == E {
		r = E
		goto c
	}
	i = E
	j = aD
d:
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aE {
		r = i
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aF
	if aF != 0 {
		r = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	r = i
	goto c
y:
	aU = m.Env.PyObject_GetAttr(m, c, I)
	a = m.M
	e = aU
	goto j
z:
	if h == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
f:
	aO = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[1])))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if J == 0 {
		goto y
	}
	aQ = m.T0[J].(func(*base.Module, int32, int32) int32)(m, c, I)
	a = m.M
	e = aQ
	goto j
h:
	if l2 != 1 {
		goto w
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < H {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	c = t
	goto f
i:
	B = 0
	aJ = m.G1
	aK = Fn524(m, l3, l1+l2<<2, b+64, B, b+60, l2, z, aJ+106154, B)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aK < B {
		goto z
	}
	if l2 != 0 {
		c = h
		goto f
	}
	if h != 0 {
		c = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 106154
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 122975
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, s+122397, b+32)
	a = m.M
	goto b
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < G {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = G + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	goto i
x:
	aV = m.G31
	if e == aV {
		goto k
	}
	aW = m.G30
	if e == aW {
		goto k
	}
	aX = m.G5
	if e != aX {
		goto C
	}
k:
	aY = m.G31
	O = base.B2i32(e == aY)
D:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		goto l
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if O == 0 {
		goto E
	}
	if 1073741823 < v {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
F:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	g = m.Env.PyObject_VectorcallMethod(m, a0, b+64, int32(-2147483647), R)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto m
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if g != 0 {
		goto G
	}
	d = 1954
	goto a
e:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	d = x
	goto a
g:
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aA {
		d = p
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	if aB != 0 {
		d = p
		goto a
	}
	x = p
	y = q
	goto e
C:
	N = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= N {
		O = N
		goto D
	}
	p = 1953
	q = e
	goto g
n:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto o
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	if al == 0 {
		goto H
	}
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg
	ap = 1955
	bh = m.G25
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	n = Fn399(m, bi, b+68, -2147483647)
	a = m.M
	if n == ao {
		d = ap
		goto a
	}
	aq = 0
	Fn401(m, n, aq, aq)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ar {
		d = ap
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = as
	at = 1955
	if as == 0 {
		x = at
		y = n
		goto e
	}
	d = at
	goto a
E:
	if 1073741823 < v {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
I:
	V = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[2])))
	C = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[3])))
	a6 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, a5, C, a6)
	a = m.M
	if l == 0 {
		goto J
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		k = l
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = W + 1
	k = l
p:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	Z = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	f = m.Env.PyObject_VectorcallMethod(m, bb, b+64, int32(-2147483645), int32(0))
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto q
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		goto r
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	if ad != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	if f != 0 {
		goto K
	}
	d = 1958
	goto a
G:
	a1 = m.G31
	if g == a1 {
		goto s
	}
	a2 = m.G30
	if g == a2 {
		goto s
	}
	a3 = m.G5
	if g != a3 {
		goto L
	}
s:
	a4 = m.G31
	al = base.B2i32(g == a4)
	goto n
L:
	U = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= U {
		al = U
		goto n
	}
	p = 1954
	q = g
	goto g
t:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if ai <= 1073741823 {
		goto M
	}
	d = 1958
	goto a
J:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto N
	}
	a7 = m.G11
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, X, a8)
	a = m.M
	if a9 == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	Y = Fn410(m, C)
	a = m.M
	if Y == 0 {
		goto t
	}
	k = Y
	goto p
K:
	bc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bd = m.G36
	if bc != bd {
		goto O
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if ae <= 1073741823 {
		goto P
	}
	i = f
	j = c
	goto d
u:
	if 1073741823 < D {
		i = w
		j = c
		goto d
	}
	ah = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		i = w
		j = c
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = w
	j = c
	goto d
O:
	ag = m.Env.PyNumber_Long(m, f)
	a = m.M
	if ag != 0 {
		goto Q
	}
	p = 1958
	q = f
	goto g
P:
	af = ae + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	D = af
	w = f
	goto u
Q:
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	D = be
	w = ag
	goto u
M:
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	ak = 1958
	if aj != 0 {
		d = ak
		goto a
	}
	x = ak
	y = c
	goto e
H:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bk
	av = 1957
	bl = m.G44
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	o = Fn399(m, bm, b+68, -2147483647)
	a = m.M
	if o == au {
		d = av
		goto a
	}
	aw = 0
	Fn401(m, o, aw, aw)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ax {
		d = av
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ay
	az = 1957
	if ay == 0 {
		x = az
		y = o
		goto e
	}
	d = az
	goto a
}
func Fn695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, aH, b, aI, z, A, G, B, aJ, aK, h, s, aL, aM, aN, t int32
	var H, c, aO, I, aP, J, aQ, u, aR, aS, aT, K, L, aU, e, aV int32
	var aW, aX, aY, N, O, P, Q, v, R, aZ, a0, g, S, T, a1, a2 int32
	var a3, a4, U, V, a5, C, a6, l, W, X, a7, a8, a9, Y, k, Z int32
	var ba, bb, f, aa, ab, ac, ad, bc, bd, ae, af, ag, be, D, w, ah int32
	var ai, aj, ak, al, am, an, ao, bf, bg, ap, bh, bi, n, aq, ar, as int32
	var at, au, bj, bk, av, bl, bm, o, aw, ax, ay, az, p, q, aA, aB int32
	var x, y, d, aC, E, aD, i, j, aE, aF, aG, r int32
	var bn int64
	_, _ = aN, aT
	F = 0
	aH = m.G0
	b = aH - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	aI = m.G1
	bn = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bn
	if l3 == F {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto b
	}
	if z == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 111099
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 122975
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, u+122397, b)
	a = m.M
b:
	aG = m.G1
	Fn388(m, aG+111080, 1960, aG+2351)
	a = m.M
	r = 0
c:
	m.G0 = b + 80
	return r
j:
	if e != 0 {
		goto x
	}
	d = 1968
a:
	aC = m.G1
	Fn388(m, aC+111080, d, aC+2351)
	a = m.M
	E = 0
	aD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aD == E {
		r = E
		goto c
	}
	i = E
	j = aD
d:
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aE {
		r = i
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aF
	if aF != 0 {
		r = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	r = i
	goto c
y:
	aU = m.Env.PyObject_GetAttr(m, c, I)
	a = m.M
	e = aU
	goto j
z:
	if h == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
f:
	aO = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[1])))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if J == 0 {
		goto y
	}
	aQ = m.T0[J].(func(*base.Module, int32, int32) int32)(m, c, I)
	a = m.M
	e = aQ
	goto j
h:
	if l2 != 1 {
		goto w
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < H {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	c = t
	goto f
i:
	B = 0
	aJ = m.G1
	aK = Fn524(m, l3, l1+l2<<2, b+64, B, b+60, l2, z, aJ+111099, B)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aK < B {
		goto z
	}
	if l2 != 0 {
		c = h
		goto f
	}
	if h != 0 {
		c = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 111099
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 122975
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, s+122397, b+32)
	a = m.M
	goto b
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < G {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = G + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	goto i
x:
	aV = m.G31
	if e == aV {
		goto k
	}
	aW = m.G30
	if e == aW {
		goto k
	}
	aX = m.G5
	if e != aX {
		goto C
	}
k:
	aY = m.G31
	O = base.B2i32(e == aY)
D:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		goto l
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if O == 0 {
		goto E
	}
	if 1073741823 < v {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
F:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	g = m.Env.PyObject_VectorcallMethod(m, a0, b+64, int32(-2147483647), R)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto m
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if g != 0 {
		goto G
	}
	d = 1969
	goto a
e:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	d = x
	goto a
g:
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aA {
		d = p
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	if aB != 0 {
		d = p
		goto a
	}
	x = p
	y = q
	goto e
C:
	N = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= N {
		O = N
		goto D
	}
	p = 1968
	q = e
	goto g
n:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto o
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	if al == 0 {
		goto H
	}
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg
	ap = 1970
	bh = m.G25
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	n = Fn399(m, bi, b+68, -2147483647)
	a = m.M
	if n == ao {
		d = ap
		goto a
	}
	aq = 0
	Fn401(m, n, aq, aq)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ar {
		d = ap
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = as
	at = 1970
	if as == 0 {
		x = at
		y = n
		goto e
	}
	d = at
	goto a
E:
	if 1073741823 < v {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
I:
	V = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[2])))
	C = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[9])))
	a6 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, a5, C, a6)
	a = m.M
	if l == 0 {
		goto J
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		k = l
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = W + 1
	k = l
p:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	Z = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	f = m.Env.PyObject_VectorcallMethod(m, bb, b+64, int32(-2147483645), int32(0))
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto q
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		goto r
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	if ad != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	if f != 0 {
		goto K
	}
	d = 1973
	goto a
G:
	a1 = m.G31
	if g == a1 {
		goto s
	}
	a2 = m.G30
	if g == a2 {
		goto s
	}
	a3 = m.G5
	if g != a3 {
		goto L
	}
s:
	a4 = m.G31
	al = base.B2i32(g == a4)
	goto n
L:
	U = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= U {
		al = U
		goto n
	}
	p = 1969
	q = g
	goto g
t:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if ai <= 1073741823 {
		goto M
	}
	d = 1973
	goto a
J:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto N
	}
	a7 = m.G11
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, X, a8)
	a = m.M
	if a9 == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	Y = Fn410(m, C)
	a = m.M
	if Y == 0 {
		goto t
	}
	k = Y
	goto p
K:
	bc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bd = m.G36
	if bc != bd {
		goto O
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if ae <= 1073741823 {
		goto P
	}
	i = f
	j = c
	goto d
u:
	if 1073741823 < D {
		i = w
		j = c
		goto d
	}
	ah = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		i = w
		j = c
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = w
	j = c
	goto d
O:
	ag = m.Env.PyNumber_Long(m, f)
	a = m.M
	if ag != 0 {
		goto Q
	}
	p = 1973
	q = f
	goto g
P:
	af = ae + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	D = af
	w = f
	goto u
Q:
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	D = be
	w = ag
	goto u
M:
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	ak = 1973
	if aj != 0 {
		d = ak
		goto a
	}
	x = ak
	y = c
	goto e
H:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bk
	av = 1972
	bl = m.G44
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	o = Fn399(m, bm, b+68, -2147483647)
	a = m.M
	if o == au {
		d = av
		goto a
	}
	aw = 0
	Fn401(m, o, aw, aw)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ax {
		d = av
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ay
	az = 1972
	if ay == 0 {
		x = az
		y = o
		goto e
	}
	d = az
	goto a
}
func Fn1108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aI, b, J, aJ, o, K, y, L, z, N, aK, aL, A, O, B, P int32
	var p, aM, aN, aO, aP, aQ, Q, C, D, R, aR, S, T, E, g, h int32
	var aS, aT, aU, aV, U, aW, V, F, q, aX, W, aY, aZ, c, X, Y int32
	var r, Z, a0, aa, ab, d, a1, a2, ac, ad, ae, af, e, ag, a3, i int32
	var a4, a5, a6, a7, a8, j, ah, ai, a9, ba, aj, ak, al, am, an, ao int32
	var ap, k, aq, ar, as, at, G, au, av, aw, ax, H, ay, s, t, az int32
	var aA, f, u, aB, aC, l, v, bb, bc, bd, w, aD, aE, x, aF, aG int32
	var aH, n int32
	var be, I int64
	_, _, _ = aO, a1, bd
	aI = m.G0
	b = aI - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	J = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aJ
	be = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = be
	if l3 == 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
		goto j
	}
	K = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto k
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 14535
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 30144
	aM = m.G10
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, p+122397, b)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aF {
		goto g
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aG
	if aG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	aH = m.G1
	Fn936(m, aH+14515, 103, aH+740)
	a = m.M
	n = 0
e:
	m.G0 = b + 80
	return n
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aD {
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aE
	if aE != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 14535
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 30144
	bb = m.G10
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, v+122397, b+32)
	a = m.M
	goto c
v:
	l = g + 2
	goto b
w:
	l = g + 3
	goto b
f:
	aW = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[12])))
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aX = *(*int32)(unsafe.Add(a, uint32(q)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if W == 0 {
		goto x
	}
	aY = m.T0[W].(func(*base.Module, int32, int32) int32)(m, q, V)
	a = m.M
	c = aY
y:
	if c == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = X + 1
z:
	Y = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[13])))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[14])))
	if Z < 1 {
		goto l
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if a0 != 28 {
		goto l
	}
	aa = m.G1
	ab = Z + -1
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[14]))) = ab
	d = *(*int32)(unsafe.Add(a, uint32(aa+895588+ab<<2)+1180))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	I = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(d))) = I
	a1 = m.Env.PyObject_Init(m, d, r)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	e = d
A:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	ag = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ag {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ag + 1
B:
	a3 = m.G2
	i = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[15])))
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[16])))
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[17])))
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[18])))
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[19])))
	j = Fn1077(m, a4, a3+429, a5, e, a6, a7, a8)
	a = m.M
	if j == 0 {
		k = e
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto m
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aj = m.Env.PyObject_VectorcallMethod(m, ba, b+56, int32(-2147483646), int32(0))
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto o
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if aj == 0 {
		goto a
	}
	s = q
	t = aj
C:
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		f = t
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aA
	if aA != 0 {
		f = t
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	f = t
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		n = f
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		n = f
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	if aC != 0 {
		n = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	n = f
	goto e
q:
	Q = (2 - l2) & 3
	if Q == 0 {
		E = l2
		goto D
	}
	C = l2
	D = b + 72 + l2<<2
	R = Q
E:
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	if aR == 0 {
		l = C
		goto b
	}
	S = C + 1
	T = R + -1
	if T != 0 {
		C = S
		D = D + 4
		R = T
		goto E
	}
	E = S
D:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = E
	h = b + 72 + E<<2
F:
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	if aS == 0 {
		l = g
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aT != 0 {
		goto G
	}
	l = g + 1
	goto b
s:
	aP = m.G1
	aQ = Fn1068(m, l3, K, b+56, b+72, l2, o, aP+14535)
	a = m.M
	if aQ < 0 {
		goto c
	}
	goto q
j:
	if l2 != 2 {
		goto u
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto f
k:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	aK = m.G1
	aL = Fn1068(m, l3, K, b+56, b+72, l2, o, aK+14535)
	a = m.M
	if aL < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
t:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto k
G:
	aU = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aU == 0 {
		goto v
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aV == 0 {
		goto w
	}
	U = g + 4
	if U != 2 {
		g = U
		h = h + 16
		goto F
	}
	goto f
x:
	aZ = m.Env.PyObject_GetAttr(m, q, V)
	a = m.M
	c = aZ
	goto y
a:
	ax = m.G1
	Fn936(m, ax+14515, 104, ax+740)
	a = m.M
	H = 0
	ay = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ay == H {
		f = H
		goto i
	}
	s = ay
	t = H
	goto C
h:
	aq = m.G1
	Fn936(m, aq+32187, 104, aq+740)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto r
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto a
	}
	G = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		av = G
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto a
	}
	av = au
L:
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
l:
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+152))
	ac = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, r, 0)
	a = m.M
	if ac != 0 {
		e = ac
		goto A
	}
	ad = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		k = ad
		goto h
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	k = af
	goto h
}
func Fn1111(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aI, b, J, aJ, o, K, y, L, z, N, aK, aL, A, O, B, P int32
	var p, aM, aN, aO, aP, aQ, Q, C, D, R, aR, S, T, E, g, h int32
	var aS, aT, aU, aV, U, aW, V, F, q, aX, W, aY, aZ, c, X, Y int32
	var r, Z, a0, aa, ab, d, a1, a2, ac, ad, ae, af, e, ag, a3, i int32
	var a4, a5, a6, a7, a8, j, ah, ai, a9, ba, aj, ak, al, am, an, ao int32
	var ap, k, aq, ar, as, at, G, au, av, aw, ax, H, ay, s, t, az int32
	var aA, f, u, aB, aC, l, v, bb, bc, bd, w, aD, aE, x, aF, aG int32
	var aH, n int32
	var be, I int64
	_, _, _ = aO, a1, bd
	aI = m.G0
	b = aI - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	J = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aJ
	be = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = be
	if l3 == 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
		goto j
	}
	K = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto k
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 14389
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 30144
	aM = m.G10
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, p+122397, b)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aF {
		goto g
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aG
	if aG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	aH = m.G1
	Fn936(m, aH+14369, 110, aH+740)
	a = m.M
	n = 0
e:
	m.G0 = b + 80
	return n
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aD {
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aE
	if aE != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 14389
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 30144
	bb = m.G10
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, v+122397, b+32)
	a = m.M
	goto c
v:
	l = g + 2
	goto b
w:
	l = g + 3
	goto b
f:
	aW = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[12])))
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aX = *(*int32)(unsafe.Add(a, uint32(q)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if W == 0 {
		goto x
	}
	aY = m.T0[W].(func(*base.Module, int32, int32) int32)(m, q, V)
	a = m.M
	c = aY
y:
	if c == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = X + 1
z:
	Y = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[21])))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[22])))
	if Z < 1 {
		goto l
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if a0 != 28 {
		goto l
	}
	aa = m.G1
	ab = Z + -1
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[22]))) = ab
	d = *(*int32)(unsafe.Add(a, uint32(aa+895588+ab<<2)+1216))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	I = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(d))) = I
	a1 = m.Env.PyObject_Init(m, d, r)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	e = d
A:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	ag = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ag {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ag + 1
B:
	a3 = m.G2
	i = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[15])))
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[23])))
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[17])))
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[24])))
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[19])))
	j = Fn1077(m, a4, a3+430, a5, e, a6, a7, a8)
	a = m.M
	if j == 0 {
		k = e
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto m
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aj = m.Env.PyObject_VectorcallMethod(m, ba, b+56, int32(-2147483646), int32(0))
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto o
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if aj == 0 {
		goto a
	}
	s = q
	t = aj
C:
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		f = t
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aA
	if aA != 0 {
		f = t
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	f = t
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		n = f
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		n = f
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	if aC != 0 {
		n = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	n = f
	goto e
q:
	Q = (2 - l2) & 3
	if Q == 0 {
		E = l2
		goto D
	}
	C = l2
	D = b + 72 + l2<<2
	R = Q
E:
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	if aR == 0 {
		l = C
		goto b
	}
	S = C + 1
	T = R + -1
	if T != 0 {
		C = S
		D = D + 4
		R = T
		goto E
	}
	E = S
D:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = E
	h = b + 72 + E<<2
F:
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	if aS == 0 {
		l = g
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aT != 0 {
		goto G
	}
	l = g + 1
	goto b
s:
	aP = m.G1
	aQ = Fn1068(m, l3, K, b+56, b+72, l2, o, aP+14389)
	a = m.M
	if aQ < 0 {
		goto c
	}
	goto q
j:
	if l2 != 2 {
		goto u
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto f
k:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	aK = m.G1
	aL = Fn1068(m, l3, K, b+56, b+72, l2, o, aK+14389)
	a = m.M
	if aL < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
t:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto k
G:
	aU = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aU == 0 {
		goto v
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aV == 0 {
		goto w
	}
	U = g + 4
	if U != 2 {
		g = U
		h = h + 16
		goto F
	}
	goto f
x:
	aZ = m.Env.PyObject_GetAttr(m, q, V)
	a = m.M
	c = aZ
	goto y
a:
	ax = m.G1
	Fn936(m, ax+14369, 111, ax+740)
	a = m.M
	H = 0
	ay = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ay == H {
		f = H
		goto i
	}
	s = ay
	t = H
	goto C
h:
	aq = m.G1
	Fn936(m, aq+32148, 111, aq+740)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto r
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto a
	}
	G = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		av = G
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto a
	}
	av = au
L:
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
l:
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+152))
	ac = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, r, 0)
	a = m.M
	if ac != 0 {
		e = ac
		goto A
	}
	ad = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		k = ad
		goto h
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	k = af
	goto h
}
func Fn1119(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aH, b, I, aI, q, J, z, K, A, L, aJ, aK, B, N, C, O int32
	var r, aL, aM, aN, aO, aP, P, D, E, Q, aQ, R, S, F, h, i int32
	var aR, aS, aT, aU, T, c, U, G, d, V, W, X, s, Y, aV, Z int32
	var aa, e, aW, aX, ab, ac, ad, ae, f, af, aY, j, aZ, a0, a1, a2 int32
	var a3, k, ag, ah, ai, aj, a4, a5, ak, al, am, an, ao, l, ap, aq int32
	var ar, as, at, au, av, aw, H, ax, t, u, ay, az, g, v, aA, aB int32
	var n, w, a6, a7, a8, x, aC, aD, y, aE, aF, aG, o int32
	var a9, p int64
	_, _, _ = aN, aW, a8
	aH = m.G0
	b = aH - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	I = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	a9 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a9
	if l3 == 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
		goto k
	}
	J = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto l
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 50543
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 30144
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, r+122397, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aE {
		goto h
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aF
	if aF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	aG = m.G1
	Fn936(m, aG+50523, 137, aG+740)
	a = m.M
	o = 0
e:
	m.G0 = b + 80
	return o
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aC {
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aD
	if aD != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 50543
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 30144
	a6 = m.G10
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, w+122397, b+32)
	a = m.M
	goto c
w:
	n = h + 2
	goto a
x:
	n = h + 3
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 1
y:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = V + 1
z:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
A:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = G
	X = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[26])))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[27])))
	if Y < 1 {
		goto m
	}
	aV = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if aV != 40 {
		goto m
	}
	Z = m.G1
	aa = Y + -1
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[27]))) = aa
	e = *(*int32)(unsafe.Add(a, uint32(Z+895588+aa<<2)+1324))
	p = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(e))) = p
	aW = m.Env.PyObject_Init(m, e, s)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	f = e
B:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = af + 1
C:
	aY = m.G2
	j = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[15])))
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[28])))
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[17])))
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[29])))
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[19])))
	k = Fn1077(m, aZ, aY+432, a0, f, a1, a2, a3)
	a = m.M
	if k == 0 {
		l = f
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		goto n
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto o
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	ak = m.Env.PyObject_VectorcallMethod(m, a5, b+56, int32(-2147483646), int32(0))
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto p
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto q
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	if ak == 0 {
		goto b
	}
	t = c
	u = ak
D:
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ay {
		g = u
		goto j
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = az
	if az != 0 {
		g = u
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	g = u
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		o = g
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		o = g
		goto e
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		o = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	o = g
	goto e
r:
	P = (2 - l2) & 3
	if P == 0 {
		F = l2
		goto E
	}
	D = l2
	E = b + 72 + l2<<2
	Q = P
F:
	aQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if aQ == 0 {
		n = D
		goto a
	}
	R = D + 1
	S = Q + -1
	if S != 0 {
		D = R
		E = E + 4
		Q = S
		goto F
	}
	F = R
E:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = F
	i = b + 72 + F<<2
G:
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if aR == 0 {
		n = h
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aS != 0 {
		goto H
	}
	n = h + 1
	goto a
t:
	aO = m.G1
	aP = Fn1068(m, l3, J, b+56, b+72, l2, q, aO+50543)
	a = m.M
	if aP < 0 {
		goto c
	}
	goto r
k:
	if l2 != 2 {
		goto v
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto f
l:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	aJ = m.G1
	aK = Fn1068(m, l3, J, b+56, b+72, l2, q, aJ+50543)
	a = m.M
	if aK < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto r
u:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto l
H:
	aT = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aT == 0 {
		goto w
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aU == 0 {
		goto x
	}
	T = h + 4
	if T != 2 {
		h = T
		i = i + 16
		goto G
	}
	goto f
b:
	aw = m.G1
	Fn936(m, aw+50523, 138, aw+740)
	a = m.M
	H = 0
	ax = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ax == H {
		g = H
		goto j
	}
	t = ax
	u = H
	goto D
g:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if d == 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto b
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
i:
	ap = m.G1
	Fn936(m, ap+32764, 138, ap+740)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto g
m:
	aX = *(*int32)(unsafe.Add(a, uint32(s)+152))
	ab = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, s, 0)
	a = m.M
	if ab != 0 {
		f = ab
		goto B
	}
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		l = ac
		goto i
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	l = ae
	goto i
}
func Fn1584(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aH, b, aI, C, D, N, E, aJ, aK, j, q, aL, aM, aN, r int32
	var O, e, aO, P, aP, Q, aQ, s, aR, aS, aT, R, S, aU, c, T int32
	var F, aV, U, V, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, t int32
	var a7, u, G, W, g, X, a8, a9, ba, Y, f, Z, aa, bb, ab, bc int32
	var ac, bd, be, d, ad, ae, bf, bg, k, H, af, ag, ah, bh, bi, bj int32
	var bk, bl, bm, bn, bo, ai, aj, bp, l, i, ak, al, bq, am, br, an int32
	var bs, bt, ao, ap, aq, ar, as, v, w, at, au, x, y, z, av, aw int32
	var ax, ay, az, o, n, aA, I, bu, J, A, K, aB, h, B, aC, aD int32
	var aE, p int32
	var bv, bw, bx, aF, aG int64
	var by float64
	_, _ = aN, aT
	L = 0
	aH = m.G0
	b = aH - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	aI = m.G1
	bv = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	if l3 == L {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto a
	}
	if C == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 78934
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 122975
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, s+122397, b)
	a = m.M
a:
	aE = m.G1
	Fn1370(m, aE+78903, 719, aE+2711)
	a = m.M
	p = 0
d:
	m.G0 = b + 80
	return p
j:
	if c != 0 {
		goto w
	}
	T = m.G1
	Fn1370(m, T+78903, 720, T+2711)
	a = m.M
	h = 0
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		p = h
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aC {
		p = h
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aD
	if aD != 0 {
		p = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	p = h
	goto d
x:
	aU = m.Env.PyObject_GetAttr(m, e, P)
	a = m.M
	c = aU
	goto j
y:
	if j == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < R {
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = S
	if S != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
f:
	aO = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[32])))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if Q == 0 {
		goto x
	}
	aQ = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, e, P)
	a = m.M
	c = aQ
	goto j
h:
	if l2 != 1 {
		goto v
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < O {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = O + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	e = r
	goto f
i:
	E = 0
	aJ = m.G1
	aK = Fn1495(m, l3, l1+l2<<2, b+64, E, b+60, l2, C, aJ+78934, E)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aK < E {
		goto y
	}
	if l2 != 0 {
		e = j
		goto f
	}
	if j != 0 {
		e = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 78934
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 122975
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, q+122397, b+32)
	a = m.M
	goto a
u:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < N {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = N + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto i
w:
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = m.G17
	if F != aV {
		goto B
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U <= 1073741823 {
		goto C
	}
	g = c
g:
	X = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	ba = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+16))
	f = Fn1544(m, b+64, 3, ba+23, Y<<25>>31+int32(uint32(Y)>>2)&7)
	a = m.M
	if f != 0 {
		goto D
	}
	v = 720
	w = g
E:
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < at {
		o = v
		n = f
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = au
	if au == 0 {
		ax = v
		ay = w
		az = f
		goto k
	}
	o = v
	n = f
e:
	aA = m.G1
	Fn1370(m, aA+78903, o, aA+2711)
	a = m.M
	if n != 0 {
		I = n
		goto l
	}
	h = 0
	goto b
m:
	if 1073741823 < J {
		h = A
		goto b
	}
	aB = J + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aB
	if aB != 0 {
		h = A
		goto b
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	h = A
	goto b
l:
	bu = *(*int32)(unsafe.Add(a, uint32(I)))
	J = bu
	A = 0
	K = I
	goto m
k:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	o = ax
	n = az
	goto e
n:
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < av {
		o = x
		n = z
		goto e
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aw
	if aw != 0 {
		o = x
		n = z
		goto e
	}
	ax = x
	ay = y
	az = z
	goto k
o:
	if 1073741823 < G {
		g = u
		goto g
	}
	W = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		g = u
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = u
	goto g
B:
	aW = m.G36
	if F != aW {
		goto F
	}
	aX = m.G36
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+44))
	aZ = m.T0[aY].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	t = aZ
p:
	if t != 0 {
		goto G
	}
	x = 720
	y = c
	z = 0
	goto n
C:
	V = U + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	u = c
	G = V
	goto o
F:
	a0 = m.G35
	if F == a0 {
		a1 = m.G35
		a2 = *(*int32)(unsafe.Add(a, uint32(a1)+44))
		a3 = m.T0[a2].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		t = a3
		goto p
	}
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[33])))
	a6 = m.Env.PyObject_Format(m, c, a5)
	a = m.M
	t = a6
	goto p
G:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	u = t
	G = a7
	goto o
D:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto q
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	bb = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[32])))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if ac == 0 {
		goto H
	}
	bd = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, e, ab)
	a = m.M
	d = bd
I:
	if d != 0 {
		goto J
	}
	ad = m.G1
	Fn1370(m, ad+78903, 721, ad+2711)
	a = m.M
	I = f
	goto l
H:
	be = m.Env.PyObject_GetAttr(m, e, ab)
	a = m.M
	d = be
	goto I
J:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bf = m.G36
	bg = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[36])))
	if ae != bf {
		goto K
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if H&1 == 0 {
		goto L
	}
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < af {
		i = k
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = af + 1
	i = k
r:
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
	bq = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[32])))
	br = *(*int32)(unsafe.Add(a, uint32(e)+4))
	an = *(*int32)(unsafe.Add(a, uint32(br)+76))
	if an == 0 {
		goto M
	}
	bs = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, e, am, i)
	a = m.M
	ao = bs
N:
	if 0 <= ao {
		goto O
	}
	v = 721
	w = i
	goto E
c:
	if l != 0 {
		i = l
		goto r
	}
	x = 721
	y = d
	z = f
	goto n
P:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ag != 0 {
		goto Q
	}
	aj = ai
R:
	bp = m.Env.PyLong_FromLong(m, aj+1)
	a = m.M
	l = bp
	goto c
K:
	bm = m.G35
	if ae != bm {
		goto S
	}
	by = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bn = m.Env.PyFloat_FromDouble(m, base.F64_add(by, float64(1)))
	a = m.M
	l = bn
	goto c
L:
	ag = H & 2
	ah = int32(uint32(H) >> 3)
	if ah == 1 {
		goto P
	}
	if ah != 2 {
		goto T
	}
	bw = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	bx = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	aF = bw<<30 | bx
	if ag != 0 {
		goto U
	}
	aG = aF
V:
	bh = m.Env.PyLong_FromLongLong(m, aG+1)
	a = m.M
	l = bh
	goto c
T:
	bi = m.G36
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+48))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, d, k)
	a = m.M
	l = bl
	goto c
U:
	aG = 0 - aF
	goto V
S:
	bo = m.Env.PyNumber_InPlaceAdd(m, d, k)
	a = m.M
	l = bo
	goto c
Q:
	aj = 0 - ai
	goto R
M:
	bt = m.Env.PyObject_SetAttr(m, e, am, i)
	a = m.M
	ao = bt
	goto N
O:
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ap {
		goto t
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aq
	if aq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(ar <= 1073741823) {
		h = f
		goto b
	}
	as = ar + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	J = as
	A = f
	K = f
	goto m
}
func Fn2942(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aK, b, K, aL, r, L, B, N, C, O, aM, aN, D, P, E, Q int32
	var s, aO, aP, aQ, aR, aS, R, F, G, S, aT, T, U, H, i, j int32
	var aU, aV, aW, aX, V, k, I, W, aY, c, X, aZ, Y, Z, a0, a1 int32
	var d, a2, a3, t, e, aa, ab, ac, ad, a4, ae, J, a5, af, l, f int32
	var n, ag, ah, ai, g, aj, ak, al, am, an, ao, ap, aq, u, v, ar int32
	var as, at, au, o, av, aw, ax, ay, az, aA, h, w, aB, aC, x, aD int32
	var aE, p, y, a6, a7, a8, z, aF, aG, A, aH, aI, aJ, q int32
	var a9 int64
	_, _ = aQ, a8
	aK = m.G0
	b = aK - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	K = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	a9 = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	if l3 == 0 {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto c
	}
	if r == 0 {
		goto l
	}
	L = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto m
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 94203
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 30144
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, s+122397, b)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		goto g
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aI
	if aI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	aJ = m.G1
	Fn2373(m, aJ+94178, 420, aJ+2228)
	a = m.M
	q = 0
e:
	m.G0 = b + 80
	return q
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if z == 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aF {
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aG
	if aG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 94203
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 30144
	a6 = m.G10
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, y+122397, b+32)
	a = m.M
	goto c
y:
	p = i + 2
	goto b
z:
	p = i + 3
	goto b
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)+56))
	I = *(*int32)(unsafe.Add(a, uint32(k)+4))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		c = I
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
	aY = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = aY
A:
	X = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aZ = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[39])))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if Z == 0 {
		goto B
	}
	a0 = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, k, Y)
	a = m.M
	d = a0
C:
	if d == 0 {
		o = c
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = m.G43
	if a2 != a3 {
		goto D
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aa + 1
E:
	ab = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ab {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ab + 1
F:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	a4 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[40])))
	if ae == 0 {
		goto G
	}
	l = t
	f = ae
	n = e
	ag = b + 64
	ah = 2
H:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
I:
	g = m.Env.PyObject_Vectorcall(m, l, ag, ah, f)
	a = m.M
	if n == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto o
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	if g == 0 {
		goto a
	}
	u = m.Env.PyNumber_TrueDivide(m, g, k)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if u == 0 {
		goto J
	}
	if 1073741823 < v {
		h = u
		goto j
	}
	ar = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		h = u
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = u
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		q = h
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		q = h
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aE
	if aE != 0 {
		q = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	q = h
	goto e
r:
	R = (2 - l2) & 3
	if R == 0 {
		H = l2
		goto K
	}
	F = l2
	G = b + 56 + l2<<2
	S = R
L:
	aT = *(*int32)(unsafe.Add(a, uint32(G)))
	if aT == 0 {
		p = F
		goto b
	}
	T = F + 1
	U = S + -1
	if U != 0 {
		F = T
		G = G + 4
		S = U
		goto L
	}
	H = T
K:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = H
	j = b + 56 + H<<2
M:
	aU = *(*int32)(unsafe.Add(a, uint32(j)))
	if aU == 0 {
		p = i
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aV != 0 {
		goto N
	}
	p = i + 1
	goto b
v:
	aR = m.G1
	aS = Fn2868(m, l3, L, b+64, b+56, l2, r, aR+94203)
	a = m.M
	if aS < 0 {
		goto c
	}
	goto r
l:
	if l2 != 2 {
		goto x
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Q {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Q + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	goto f
m:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	aM = m.G1
	aN = Fn2868(m, l3, L, b+64, b+56, l2, r, aM+94203)
	a = m.M
	if aN < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto r
w:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto m
N:
	aW = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aW == 0 {
		goto y
	}
	aX = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if aX == 0 {
		goto z
	}
	V = i + 4
	if V != 2 {
		i = V
		j = j + 16
		goto M
	}
	goto f
B:
	a1 = m.Env.PyObject_GetAttr(m, k, Y)
	a = m.M
	d = a1
	goto C
a:
	aA = m.G1
	Fn2373(m, aA+94178, 421, aA+2228)
	a = m.M
	h = 0
	goto j
s:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	goto a
h:
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto t
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	if d == 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto a
	}
	az = d
	goto s
G:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		goto u
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	o = t
	goto h
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	a5 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[40])))
	if af == J {
		o = c
		goto h
	}
	l = c
	f = af
	n = J
	ag = b + 68
	ah = -2147483647
	goto H
J:
	if 1073741823 < v {
		goto a
	}
	as = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as == 0 {
		az = g
		goto s
	}
	goto a
	goto a
}
func Fn4348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, aF, b, aG, x, y, F, aH, aI, k, s, aJ, aK, aL, t, G int32
	var c, aM, H, aN, I, aO, u, aP, aQ, aR, J, K, aS, o, L, N int32
	var aT, O, aU, z, aV, q, P, Q, aW, aX, aY, R, aZ, S, a0, T int32
	var a1, a2, d, U, V, W, a3, a4, X, Y, A, Z, aa, ab, e, a5 int32
	var ac, a6, ad, a7, a8, f, a9, ba, B, C, ae, af, ag, ah, i, g int32
	var ai, aj, D, ak, bb, l, al, am, an, ao, ap, aq, ar, as, at, au int32
	var v, av, aw, n, j, ax, ay, az, aA, h, aB, p, w, aC, aD, aE int32
	var r int32
	var bc int64
	_, _ = aL, aR
	E = 0
	aF = m.G0
	b = aF - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	aG = m.G1
	bc = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	if l3 == E {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto b
	}
	if x == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 29799
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 122975
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, u+122397, b)
	a = m.M
b:
	aE = m.G1
	Fn3995(m, aE+29267, 736, aE+2258)
	a = m.M
	r = 0
c:
	m.G0 = b + 96
	return r
j:
	if o != 0 {
		goto v
	}
	h = 737
a:
	aB = m.G1
	Fn3995(m, aB+29267, h, aB+2258)
	a = m.M
	p = 0
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		r = p
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aC {
		r = p
		goto c
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aD
	if aD != 0 {
		r = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	r = p
	goto c
w:
	aS = m.Env.PyObject_GetAttr(m, c, H)
	a = m.M
	o = aS
	goto j
x:
	if k == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	if K != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
e:
	aM = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[42])))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	if I == 0 {
		goto w
	}
	aO = m.T0[I].(func(*base.Module, int32, int32) int32)(m, c, H)
	a = m.M
	o = aO
	goto j
h:
	if l2 != 1 {
		goto u
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	c = t
	goto e
i:
	aH = m.G1
	aI = Fn4207(m, l3, l1+l2<<2, b+64, b+60, l2, x, aH+29799)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aI < 0 {
		goto x
	}
	if l2 != 0 {
		c = k
		goto e
	}
	if k != 0 {
		c = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 29799
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 122975
	aJ = m.G10
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, s+122397, b+32)
	a = m.M
	goto b
t:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < F {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = F + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto i
v:
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < L {
		goto l
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = N
	if N != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	aT = m.G5
	if o != aT {
		goto A
	}
	O = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[44])))
	z = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[45])))
	aV = *(*int32)(unsafe.Add(a, uint32(z)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, aU, z, aV)
	a = m.M
	if q == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		e = q
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = P + 1
	e = q
m:
	a5 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[46])))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if ad == 0 {
		goto C
	}
	a7 = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, c, ac)
	a = m.M
	f = a7
D:
	if f != 0 {
		goto E
	}
	n = e
	j = 740
d:
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ax {
		goto n
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ay
	if ay != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	if f == 0 {
		h = j
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		h = j
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	if aA != 0 {
		h = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = j
	goto a
A:
	aZ = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[42])))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if T == 0 {
		goto F
	}
	a1 = m.T0[T].(func(*base.Module, int32, int32) int32)(m, c, S)
	a = m.M
	d = a1
G:
	U = 745
	if d == 0 {
		h = U
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = V + 1
H:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	X = m.Env.PyObject_VectorcallMethod(m, a4, b+64, int32(-2147483647), W)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto f
	}
	A = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		aa = A
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z
I:
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	if X == 0 {
		h = U
		goto a
	}
	p = X
	goto k
B:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto o
	}
	aW = m.G11
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, Q, aX)
	a = m.M
	if aY != 0 {
		goto J
	}
	h = 738
	goto a
o:
	R = Fn3998(m, z)
	a = m.M
	if R != 0 {
		e = R
		goto m
	}
	h = 738
	goto a
J:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
F:
	a2 = m.Env.PyObject_GetAttr(m, c, S)
	a = m.M
	d = a2
	goto G
C:
	a8 = m.Env.PyObject_GetAttr(m, c, ac)
	a = m.M
	f = a8
	goto D
E:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ba = m.G43
	if a9 == ba {
		goto K
	}
	i = e
	g = 0
	ai = b + 64 | 4
	aj = -2147483648
L:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	D = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ak
	bb = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bb
	l = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[49])))
	if l == 0 {
		goto M
	}
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < al {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = al + 1
N:
	am = m.Env.PyObject_Vectorcall(m, i, ai, aj, l)
	a = m.M
	if g == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ap {
		goto p
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	if aq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		goto q
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		goto r
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if am != 0 {
		p = am
		goto k
	}
	h = 738
	goto a
K:
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ae {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ae + 1
O:
	af = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < af {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = af + 1
P:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto s
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	i = B
	g = C
	ai = b + 64
	aj = 1
	goto L
M:
	v = 738
	if g == 0 {
		n = i
		j = v
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < av {
		n = i
		j = v
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	if aw != 0 {
		n = i
		j = v
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = i
	j = v
	goto d
}
func Fn5560(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, g, w, h, i, c, j, k, x, l, n, d, o, p, y int32
	var q, r, e, s, t, z, u, v int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < g {
	} else {
		w = m.G5
		*(*int32)(unsafe.Add(a, uint32(w))) = g + 1
	}
	if b == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < k {
	} else {
		x = m.G5
		*(*int32)(unsafe.Add(a, uint32(x))) = k + 1
	}
	if c == 0 {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = n
			if n != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < p {
	} else {
		y = m.G5
		*(*int32)(unsafe.Add(a, uint32(y))) = p + 1
	}
	if d == 0 {
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < t {
	} else {
		z = m.G5
		*(*int32)(unsafe.Add(a, uint32(z))) = t + 1
	}
	if e == 0 {
	} else {
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	return 0
}
func Fn6474(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aJ, b, aK, B, C, Q, aL, aM, e, q, aN, aO, aP, r, R int32
	var f, aQ, S, s, aR, aS, aT, T, U, j, aU, D, g, aV, V, E int32
	var W, F, X, aW, t, h, i, Y, aX, G, aY, k, Z, aa, aZ, a0 int32
	var a1, ab, c, a2, ac, a3, ad, a4, a5, H, ae, af, ag, u, ah, ai int32
	var aj, ak, al, am, a6, an, a7, a8, a9, I, ba, d, bb, bc, J, K int32
	var ao, ap, aq, ar, as, l, at, L, bd, be, n, au, av, aw, bf, ax int32
	var ay, v, w, az, aA, o, x, aB, aC, y, aD, aE, aF, bg, N, O int32
	var z, A, aG, aH, aI, p int32
	var bh int64
	_, _ = aP, aT
	P = 0
	aJ = m.G0
	b = aJ - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	aK = m.G1
	bh = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bh
	if l3 == P {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto a
	}
	if B == 0 {
		goto k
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 34220
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 122975
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, s+122397, b)
	a = m.M
a:
	aI = m.G1
	Fn6319(m, aI+34202, 55, aI+2662)
	a = m.M
	p = 0
b:
	m.G0 = b + 80
	return p
m:
	aG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aG {
		p = z
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aH
	if aH != 0 {
		p = z
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	p = z
	goto b
n:
	if O == 0 {
		p = N
		goto b
	}
	z = N
	A = O
	goto m
v:
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(j)+92))
	D = aU
w:
	g = *(*int32)(unsafe.Add(a, uint32(D)))
	if g == 0 {
		goto x
	}
	aV = m.G5
	if g != aV {
		goto y
	}
x:
	V = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if V != 0 {
		D = V
		goto w
	}
	E = 0
	t = E
	h = E
	i = E
z:
	Y = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[51])))
	G = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[52])))
	aY = *(*int32)(unsafe.Add(a, uint32(G)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aX, G, aY)
	a = m.M
	if k == 0 {
		goto A
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		c = k
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Z + 1
	c = k
o:
	a2 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[53])))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(a3)+72))
	if ad == 0 {
		goto B
	}
	a4 = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, c, ac)
	a = m.M
	H = a4
C:
	if H == 0 {
		an = c
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	ag = *(*int32)(unsafe.Add(a, uint32(j)+92))
	u = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = t
	if u == 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ah {
		goto e
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ai
	if ai != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
e:
	if h == 0 {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto f
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	if i == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		goto g
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	if am != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	a6 = m.G5
	z = H
	A = a6
	goto m
D:
	if e == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	aQ = m.G5
	if f == aQ {
		goto v
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = S + 1
E:
	N = f
	O = f
	goto n
k:
	if l2 != 1 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < R {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = R + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	f = r
	goto h
l:
	aL = m.G1
	aM = Fn6475(m, l3, l1+l2<<2, b+56, b+52, l2, B, aL+34220)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aM < 0 {
		goto D
	}
	if l2 != 0 {
		f = e
		goto h
	}
	if e != 0 {
		f = e
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 34220
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 122975
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, q+122397, b+32)
	a = m.M
	goto a
t:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	goto l
y:
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < W {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = W + 1
H:
	F = *(*int32)(unsafe.Add(a, uint32(g)+4))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
I:
	aW = m.Env.PyException_GetTraceback(m, g)
	a = m.M
	t = g
	h = F
	i = aW
	goto z
p:
	Fn6288(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	a7 = m.G4
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = Fn6476(m, j, a8)
	a = m.M
	if a9 != 0 {
		goto J
	}
	Fn6477(m, j, h, t, i)
	a = m.M
	o = 60
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aB {
		goto i
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aC
	if aC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if y == 0 {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aD {
		goto j
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aE
	if aE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	aF = m.G1
	Fn6319(m, aF+34202, o, aF+2662)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	N = 0
	O = bg
	goto n
A:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto K
	}
	aZ = m.G11
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_GivenExceptionMatches(m, aa, a0)
	a = m.M
	if a1 == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	ab = Fn6322(m, G)
	a = m.M
	if ab != 0 {
		c = ab
		goto o
	}
L:
	an = 0
	goto p
B:
	a5 = m.Env.PyObject_GetAttr(m, c, ac)
	a = m.M
	H = a5
	goto C
J:
	I = m.G1
	Fn6319(m, I+34202, 60, I+2662)
	a = m.M
	Fn6478(m, j, b+72, b+76, b+68)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[54])))
	d = Fn6310(m, ba)
	a = m.M
	if d == 0 {
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bc = m.G43
	if bb == bc {
		goto M
	}
	as = -2147483647
	l = d
	at = b + 60
	L = 0
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = be
	n = Fn6312(m, l, at, as)
	a = m.M
	Fn6288(m, L)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < au {
		goto r
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = av
	if av != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	if n == 0 {
		goto d
	}
	aw = 0
	bf = m.G5
	Fn6354(m, n, aw, aw, bf)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ax {
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ay
	if ay != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn6477(m, j, h, t, i)
	a = m.M
	w = 62
	if v == 0 {
		o = w
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		o = w
		goto c
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		o = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	o = w
	goto c
M:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ao {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ao + 1
O:
	ap = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ap {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ap + 1
P:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto s
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	as = 2
	l = J
	at = b + 56
	L = K
	goto N
}
func Fn6525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, aQ, b, L, N, c, O, A, B, P, C, Q, R, S, aR, aS int32
	var T, aT, U, aU, V, o, W, D, E, X, aV, Y, Z, F, f, g int32
	var aW, aX, aY, aZ, aa, G, ab, H, ac, a0, ad, a1, ae, h, af, p int32
	var I, J, ag, a2, ah, ai, i, a3, q, a4, a5, a6, a7, aj, ak, al int32
	var am, d, an, ao, ap, aq, a8, j, a9, ba, bb, bc, bd, r, ar, as int32
	var k, at, au, av, aw, ax, ay, e, s, az, aA, t, aB, aC, u, aD int32
	var aE, aF, aG, l, v, be, bf, bg, w, aH, aI, x, aJ, aK, y, aL int32
	var aM, aN, aO, aP, n int32
	var bh, bi, K int64
	_, _, _ = a3, a6, bg
	z = 0
	aQ = m.G0
	b = aQ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	L = 2
	if L < l2 {
		goto r
	}
	N = L
s:
	c = m.Env.PyTuple_FromArray(m, l1+8, N+-2)
	a = m.M
	if c == 0 {
		n = z
		goto b
	}
	O = m.G1
	bh = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bi
	if l3 == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto m
	}
	if A == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
u:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
t:
	R = 2
	if l2 < R {
		goto x
	}
	S = R
y:
	aR = m.G1
	aS = Fn6475(m, l3, l1+l2<<2, b+64, b+80, S, A, aR+91335)
	a = m.M
	if aS < 0 {
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if T != 0 {
		o = T
		goto z
	}
	aT = m.G30
	U = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < U {
		goto A
	}
	aU = m.G30
	*(*int32)(unsafe.Add(a, uint32(aU))) = U + 1
A:
	V = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	o = V
z:
	if 1 < l2 {
		h = o
		goto c
	}
	W = (2 - l2) & 3
	if W == 0 {
		F = l2
		goto B
	}
	D = b + 80 + l2<<2
	E = l2
	X = W
C:
	aV = *(*int32)(unsafe.Add(a, uint32(D)))
	if aV == 0 {
		l = E
		goto d
	}
	Y = E + 1
	Z = X + -1
	if Z != 0 {
		D = D + 4
		E = Y
		X = Z
		goto C
	}
	F = Y
B:
	if uint32(l2+1) < 3 {
		h = o
		goto c
	}
	f = b + 80 + F<<2
	g = F
D:
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if aW == 0 {
		l = g
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aX != 0 {
		goto E
	}
	l = g + 1
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 91335
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 30144
	be = m.G10
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, v+122397, b+32)
	a = m.M
m:
	w = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if w == 0 {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		goto e
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aI
	if aI != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if x == 0 {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aJ {
		goto f
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aK
	if aK != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if y == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aN {
		goto n
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aP = m.G1
	Fn6319(m, aP+91302, 349, aP+2662)
	a = m.M
	n = z
b:
	m.G0 = b + 96
	return n
r:
	N = l2
	goto s
F:
	l = g + 2
	goto d
G:
	l = g + 3
	goto d
a:
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if s == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		goto h
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aA
	if aA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if t == 0 {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aB {
		goto i
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aC
	if aC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u == 0 {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aD {
		goto j
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aE
	if aE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aF {
		n = e
		goto b
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		n = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = e
	goto b
o:
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	e = ay
	goto a
k:
	at = m.G1
	Fn6319(m, at+91302, 349, at+2662)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < au {
		e = 0
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	aw = 0
	if av != 0 {
		e = aw
		goto a
	}
	ax = k
	ay = aw
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = J
	an = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < an {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = an + 1
H:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = I
	ao = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ao {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ao + 1
I:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ap + 1
J:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aq + 1
K:
	a8 = m.G2
	j = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[58])))
	ba = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[59])))
	bb = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[60])))
	bc = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[61])))
	bd = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[62])))
	r = Fn6493(m, a9, a8+3994, ba, d, bb, bc, bd)
	a = m.M
	if r == 0 {
		k = d
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		e = r
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as == 0 {
		ax = d
		ay = r
		goto o
	}
	e = r
	goto a
q:
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+152))
	aj = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if aj != 0 {
		d = aj
		goto p
	}
	ak = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < al {
		k = ak
		goto k
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = al + 1
	k = am
	goto k
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 91335
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 30144
	a4 = m.G10
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, q+122397, b)
	a = m.M
	goto e
c:
	af = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[63])))
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
	J = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[64])))
	if ag < 1 {
		goto q
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if a2 != 24 {
		goto q
	}
	ah = m.G1
	ai = ag + -1
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[64]))) = ai
	i = *(*int32)(unsafe.Add(a, uint32(ah+933348+ai<<2)+1968))
	K = 0
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = K
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(i))) = K
	a3 = m.Env.PyObject_Init(m, i, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, i)
	a = m.M
	d = i
	goto p
l:
	if l2 < 2 {
		goto L
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ac {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ac + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	a0 = m.G30
	ad = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ad {
		goto O
	}
	a1 = m.G30
	*(*int32)(unsafe.Add(a, uint32(a1))) = ad + 1
O:
	ae = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	h = ae
	goto c
x:
	S = l2
	goto y
E:
	aY = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aY == 0 {
		goto F
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aZ == 0 {
		goto G
	}
	aa = g + 4
	if aa != 2 {
		f = f + 16
		g = aa
		goto D
	}
	h = o
	goto c
}
func Fn6527(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, aQ, b, L, N, c, O, A, B, P, C, Q, R, S, aR, aS int32
	var T, aT, U, aU, V, o, W, D, E, X, aV, Y, Z, F, f, g int32
	var aW, aX, aY, aZ, aa, G, ab, H, ac, a0, ad, a1, ae, h, af, p int32
	var I, J, ag, a2, ah, ai, i, a3, q, a4, a5, a6, a7, aj, ak, al int32
	var am, d, an, ao, ap, aq, a8, j, a9, ba, bb, bc, bd, r, ar, as int32
	var k, at, au, av, aw, ax, ay, e, s, az, aA, t, aB, aC, u, aD int32
	var aE, aF, aG, l, v, be, bf, bg, w, aH, aI, x, aJ, aK, y, aL int32
	var aM, aN, aO, aP, n int32
	var bh, bi, K int64
	_, _, _ = a3, a6, bg
	z = 0
	aQ = m.G0
	b = aQ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	L = 2
	if L < l2 {
		goto r
	}
	N = L
s:
	c = m.Env.PyTuple_FromArray(m, l1+8, N+-2)
	a = m.M
	if c == 0 {
		n = z
		goto b
	}
	O = m.G1
	bh = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bi
	if l3 == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto m
	}
	if A == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
u:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
t:
	R = 2
	if l2 < R {
		goto x
	}
	S = R
y:
	aR = m.G1
	aS = Fn6475(m, l3, l1+l2<<2, b+64, b+80, S, A, aR+91335)
	a = m.M
	if aS < 0 {
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if T != 0 {
		o = T
		goto z
	}
	aT = m.G30
	U = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < U {
		goto A
	}
	aU = m.G30
	*(*int32)(unsafe.Add(a, uint32(aU))) = U + 1
A:
	V = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	o = V
z:
	if 1 < l2 {
		h = o
		goto c
	}
	W = (2 - l2) & 3
	if W == 0 {
		F = l2
		goto B
	}
	D = b + 80 + l2<<2
	E = l2
	X = W
C:
	aV = *(*int32)(unsafe.Add(a, uint32(D)))
	if aV == 0 {
		l = E
		goto d
	}
	Y = E + 1
	Z = X + -1
	if Z != 0 {
		D = D + 4
		E = Y
		X = Z
		goto C
	}
	F = Y
B:
	if uint32(l2+1) < 3 {
		h = o
		goto c
	}
	f = b + 80 + F<<2
	g = F
D:
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if aW == 0 {
		l = g
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aX != 0 {
		goto E
	}
	l = g + 1
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 91335
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 30144
	be = m.G10
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, v+122397, b+32)
	a = m.M
m:
	w = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if w == 0 {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		goto e
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aI
	if aI != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if x == 0 {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aJ {
		goto f
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aK
	if aK != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if y == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aN {
		goto n
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aP = m.G1
	Fn6319(m, aP+91302, 357, aP+2662)
	a = m.M
	n = z
b:
	m.G0 = b + 96
	return n
r:
	N = l2
	goto s
F:
	l = g + 2
	goto d
G:
	l = g + 3
	goto d
a:
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if s == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		goto h
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aA
	if aA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if t == 0 {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aB {
		goto i
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aC
	if aC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u == 0 {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aD {
		goto j
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aE
	if aE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aF {
		n = e
		goto b
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		n = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = e
	goto b
o:
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	e = ay
	goto a
k:
	at = m.G1
	Fn6319(m, at+91302, 357, at+2662)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < au {
		e = 0
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	aw = 0
	if av != 0 {
		e = aw
		goto a
	}
	ax = k
	ay = aw
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = J
	an = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < an {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = an + 1
H:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = I
	ao = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ao {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ao + 1
I:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ap + 1
J:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aq + 1
K:
	a8 = m.G2
	j = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[58])))
	ba = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[65])))
	bb = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[60])))
	bc = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[61])))
	bd = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[62])))
	r = Fn6493(m, a9, a8+3995, ba, d, bb, bc, bd)
	a = m.M
	if r == 0 {
		k = d
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		e = r
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as == 0 {
		ax = d
		ay = r
		goto o
	}
	e = r
	goto a
q:
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+152))
	aj = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if aj != 0 {
		d = aj
		goto p
	}
	ak = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < al {
		k = ak
		goto k
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = al + 1
	k = am
	goto k
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 91335
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 30144
	a4 = m.G10
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, q+122397, b)
	a = m.M
	goto e
c:
	af = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[66])))
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
	J = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[67])))
	if ag < 1 {
		goto q
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if a2 != 24 {
		goto q
	}
	ah = m.G1
	ai = ag + -1
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[67]))) = ai
	i = *(*int32)(unsafe.Add(a, uint32(ah+933348+ai<<2)+2004))
	K = 0
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = K
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(i))) = K
	a3 = m.Env.PyObject_Init(m, i, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, i)
	a = m.M
	d = i
	goto p
l:
	if l2 < 2 {
		goto L
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ac {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ac + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	a0 = m.G30
	ad = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ad {
		goto O
	}
	a1 = m.G30
	*(*int32)(unsafe.Add(a, uint32(a1))) = ad + 1
O:
	ae = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	h = ae
	goto c
x:
	S = l2
	goto y
E:
	aY = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aY == 0 {
		goto F
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aZ == 0 {
		goto G
	}
	aa = g + 4
	if aa != 2 {
		f = f + 16
		g = aa
		goto D
	}
	h = o
	goto c
}
func Fn8151(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, aK, c, j, aL, aM, O, aN, aO, aP, aQ, f, aR, h, P, aS int32
	var B, aT, Q, g, aU, aV, aW, aX, aY, u, R, S, aZ, n, C, T int32
	var D, U, V, W, X, o, Y, E, F, G, a0, a1, H, Z, a2, a3 int32
	var p, aa, a4, a5, q, ab, v, ac, e, ad, a6, w, a7, ae, a8, af int32
	var a9, ba, d, bb, ag, bc, ah, bd, be, k, ai, aj, bf, bg, bh, r int32
	var ak, al, am, an, ao, ap, aq, ar, bi, x, as, at, i, bj, bk, bl int32
	var bm, au, av, aw, y, ax, ay, az, z, bn, bo, s, I, aA, aB, J int32
	var aC, bp, aD, aE, bq, br, A, bs, bt, t, K, aF, aG, b, bu, aH int32
	var L, bv, aI, aJ int32
	var l float64
	N = 0
	aK = m.G0
	c = aK - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aL {
	case 0:
		goto v
	case 1:
		goto w
	default:
		aI = c
		aJ = N
	}
x:
	m.G0 = aI + 16
	return aJ
j:
	bv = *(*int32)(unsafe.Add(a, uint32(L)+12))
	aI = L
	aJ = bv
	goto x
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7970(m, l0)
	a = m.M
	L = c
	goto j
a:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bu == 0 {
		goto f
	}
	aH = m.G1
	Fn8134(m)
	a = m.M
	Fn7957(m, aH+68878, b, aH+1407)
	a = m.M
	goto f
c:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = br
	A = 266
	bs = m.G25
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	t = Fn7949(m, bt, c+4, -2147483647)
	a = m.M
	if t == aE {
		b = A
		goto a
	}
	K = 0
	Fn7992(m, t, K, K, K)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aF {
		b = A
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aG
	if aG != 0 {
		b = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	b = A
	goto a
k:
	if az != 0 {
		goto y
	}
	z = 270
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[69])))
	s = Fn7947(m, bo)
	a = m.M
	if s == 0 {
		b = z
		goto a
	}
	I = 0
	Fn7992(m, s, I, I, I)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aA {
		b = z
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aB
	if aB != 0 {
		b = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	b = z
	goto a
l:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto m
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	y = 268
	if d == 0 {
		b = y
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		b = y
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		b = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = y
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = i
	bj = m.G31
	if i == bj {
		goto n
	}
	bk = m.G30
	if i == bk {
		goto n
	}
	bl = m.G5
	if i != bl {
		goto z
	}
n:
	bm = m.G31
	az = base.B2i32(i == bm)
	goto k
b:
	e = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		w = e
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ad + 1
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	w = a6
A:
	a7 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[70])))
	a8 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if af == 0 {
		goto B
	}
	a9 = m.T0[af].(func(*base.Module, int32, int32) int32)(m, w, ae)
	a = m.M
	d = a9
C:
	if d == 0 {
		goto l
	}
	bb = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[71])))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if ah == 0 {
		goto D
	}
	bd = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, d, ag)
	a = m.M
	k = bd
E:
	if k == 0 {
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto o
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	bf = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bf
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	r = m.Env.PyObject_VectorcallMethod(m, bh, c, int32(-2147483645), int32(0))
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	ao = 268
	if r == 0 {
		b = ao
		goto a
	}
	ap = Fn8133(m, l0, r, c+12)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto r
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	if ap == 1 {
		goto F
	}
	if ap != 0 {
		b = ao
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	i = bi
	goto g
s:
	if ac != 0 {
		goto c
	}
	goto b
d:
	ac = int32(uint32(v) >> 31)
	goto s
h:
	if q == 0 {
		goto b
	}
	if n&2 != 0 {
		goto G
	}
	ab = q
H:
	v = ab
	goto d
I:
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	q = a4 - a5
	goto h
w:
	if l2 != 0 {
		goto J
	}
	b = 268
	goto a
v:
	aM = m.G5
	if l2 == aM {
		goto K
	}
	O = 264
	if l2 == 0 {
		b = O
		goto a
	}
	aN = m.G1
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	m.Env.PyErr_SetString(m, aP, aN+77816)
	a = m.M
	b = O
	goto a
K:
	aQ = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[73])))
	aR = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if f == aR {
		goto t
	}
	if h == f {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aS = m.G35
	if P != aS {
		goto L
	}
	l = *(*float64)(unsafe.Add(a, uint32(h)+8))
	B = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(B) {
		goto M
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if base.F64_lt(l, base.F64_convert_i32_s(aT*(1-B&3))) == 0 {
		goto b
	}
	goto c
e:
	if 0 <= p {
		ac = p
		goto s
	}
	b = 265
	goto a
t:
	a2 = m.Env.PyObject_RichCompare(m, h, f, int32(0))
	a = m.M
	a3 = Fn7948(m, a2)
	a = m.M
	p = a3
	goto e
L:
	aZ = m.G36
	if P != aZ {
		goto t
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	C = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if n != C {
		goto N
	}
	o = int32(uint32(n) >> 3)
O:
	if o == 0 {
		goto b
	}
	if o == 1 {
		goto I
	}
	Y = o<<2 + 8
	E = o
	F = h + Y
	G = f + Y
P:
	a0 = *(*int32)(unsafe.Add(a, uint32(F)))
	a1 = *(*int32)(unsafe.Add(a, uint32(G)))
	H = a0 - a1
	if uint32(E) < 2 {
		q = H
		goto h
	}
	Z = -4
	if H == 0 {
		E = E + -1
		F = F + Z
		G = G + Z
		goto P
	}
	q = H
	goto h
M:
	if uint64(base.I64_reinterpret_f64(l)<<1) < 18437736874454810624 {
		goto Q
	}
	if base.F64_lt(l, float64(0)) != 0 {
		goto c
	}
	goto b
Q:
	Q = B & 3
	if base.F64_ge(l, float64(0)) == 0 {
		goto R
	}
	if 1 < uint32(Q) {
		goto b
	}
	if base.F64_lt(l, float64(1.073741824e+09)) != 0 {
		goto c
	}
S:
	g = m.Env.PyObject_RichCompare(m, h, f, int32(0))
	a = m.M
	if g != 0 {
		goto T
	}
	b = 265
	goto a
R:
	if Q == 0 {
		goto c
	}
	if base.F64_gt(l, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto S
T:
	aU = m.G31
	if g == aU {
		goto u
	}
	aV = m.G30
	if g == aV {
		goto u
	}
	aW = m.G5
	if g != aW {
		goto U
	}
u:
	aX = m.G31
	u = base.B2i32(g == aX)
V:
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		p = u
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		p = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	p = u
	goto e
U:
	aY = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	u = aY
	goto V
N:
	T = 3
	D = n & T
	U = C & T
	if !(uint32(D) <= uint32(U)) {
		v = -1
		goto d
	}
	if !(uint32(U) <= uint32(D)) {
		v = 1
		goto d
	}
	V = 3
	W = int32(uint32(n) >> (uint(V) % 32))
	X = (W - int32(uint32(C)>>(uint(V)%32))) * (1 - D)
	if X != 0 {
		v = X
		goto d
	}
	o = W
	goto O
J:
	aa = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aa {
		i = l2
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aa + 1
	i = l2
	goto g
G:
	ab = 0 - q
	goto H
B:
	ba = m.Env.PyObject_GetAttr(m, w, ae)
	a = m.M
	d = ba
	goto C
D:
	be = m.Env.PyObject_GetAttr(m, d, ag)
	a = m.M
	k = be
	goto E
F:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if x == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	as = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < as {
		goto i
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = at
	if at != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	L = c
	goto j
z:
	au = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= au {
		az = au
		goto k
	}
	b = 269
	goto a
y:
	J = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aC {
		aD = J
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aC + 1
	bp = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aD = bp
W:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aD
	goto f
}
func Fn8317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aN, b, J, K, e, L, aO, B, C, N, O, P, aP, aQ, Q int32
	var aR, R, aS, S, o, T, D, E, U, aT, V, W, F, h, i, aU int32
	var aV, aW, aX, X, G, Y, aY, Z, aZ, aa, j, ab, p, H, ac, a0 int32
	var ad, ae, q, a1, r, a2, a3, a4, a5, af, ag, ah, ai, d, aj, ak int32
	var al, s, t, f, u, a6, c, a7, am, v, an, ao, k, ap, aq, ar int32
	var as, at, au, av, aw, ax, ay, g, w, az, aA, x, aB, aC, aD, aE int32
	var l, y, a8, a9, ba, z, aF, aG, A, aH, aI, aJ, aK, aL, n int32
	var bb, aM int64
	_, _, _ = a1, a4, ba
	I = 0
	aN = m.G0
	b = aN - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	J = 1
	if J < l2 {
		goto s
	}
	K = J
t:
	e = m.Env.PyTuple_FromArray(m, l1+4, K+-1)
	a = m.M
	if e == 0 {
		n = I
		goto b
	}
	L = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	bb = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bb
	if l3 == 0 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto l
	}
	if B == 0 {
		goto k
	}
	if l2 == 0 {
		goto u
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < N {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = N + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
u:
	O = 1
	if l2 < O {
		goto w
	}
	P = O
x:
	aP = m.G1
	aQ = Fn8286(m, l3, l1+l2<<2, b+56, b+72, P, B, aP+91586)
	a = m.M
	if aQ < 0 {
		goto l
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Q != 0 {
		o = Q
		goto y
	}
	aR = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < R {
		goto z
	}
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(aS))) = R + 1
z:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	o = S
y:
	if 0 < l2 {
		j = o
		goto c
	}
	T = (1 - l2) & 3
	if T == 0 {
		F = l2
		goto A
	}
	D = l2
	E = b + 72 + l2<<2
	U = T
B:
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if aT == 0 {
		l = D
		goto d
	}
	V = D + 1
	W = U + -1
	if W != 0 {
		D = V
		E = E + 4
		U = W
		goto B
	}
	F = V
A:
	if uint32(l2+2) < 3 {
		j = o
		goto c
	}
	h = F
	i = b + 72 + F<<2
C:
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	if aU == 0 {
		l = h
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aV != 0 {
		goto D
	}
	l = h + 1
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 91586
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 122975
	a8 = m.G10
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, y+122397, b+32)
	a = m.M
l:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aF {
		goto e
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aG
	if aG != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		goto f
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aI
	if aI != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= aJ {
		goto m
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	aL = m.G1
	Fn8197(m, aL+91513, 174, aL+2042)
	a = m.M
	n = I
b:
	m.G0 = b + 80
	return n
s:
	K = l2
	goto t
E:
	l = h + 2
	goto d
F:
	l = h + 3
	goto d
a:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		goto g
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aA
	if aA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aB {
		goto h
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aC
	if aC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= aD {
		n = g
		goto b
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	if aE != 0 {
		n = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	n = g
	goto b
n:
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	g = ay
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f
	if t == 0 {
		goto o
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = at + 1
o:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = t
	if u == 0 {
		goto p
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = au + 1
p:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = u
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		g = c
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		g = c
		goto a
	}
	ax = d
	ay = c
	goto n
G:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	goto i
j:
	ap = m.G1
	Fn8197(m, ap+91513, 174, ap+2042)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		g = 0
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	as = 0
	if ar != 0 {
		g = as
		goto a
	}
	ax = k
	ay = as
	goto n
q:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = H
	aj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aj {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aj + 1
H:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = j
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ak + 1
I:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = al + 1
J:
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[76])))
	f = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[77])))
	u = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[78])))
	a6 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[79])))
	c = m.Env.X_PyObject_GC_New(m, a6)
	a = m.M
	if c == 0 {
		k = d
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	a7 = m.G2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a7 + 5153
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = am + 1
K:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = v
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(v)
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aM
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = v
	if f == v {
		goto G
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = an + 1
L:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = f
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ao + 1
	goto i
r:
	a5 = *(*int32)(unsafe.Add(a, uint32(p)+152))
	af = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if af != 0 {
		d = af
		goto q
	}
	ag = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ah {
		k = ag
		goto j
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah + 1
	k = ai
	goto j
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 91586
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 122975
	a2 = m.G10
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, r+122397, b)
	a = m.M
	goto e
c:
	ab = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[80])))
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[81])))
	if ac < 1 {
		goto r
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if a0 != 76 {
		goto r
	}
	ad = m.G1
	ae = ac + -1
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[81]))) = ae
	q = *(*int32)(unsafe.Add(a, uint32(ad+946804+ae<<2)+876))
	base.MemoryFill(m, q, int32(0), int32(76))
	a1 = m.Env.PyObject_Init(m, q, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, q)
	a = m.M
	d = q
	goto q
k:
	if l2 < 1 {
		goto M
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	aY = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < Z {
		goto O
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = Z + 1
O:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	j = aa
	goto c
w:
	P = l2
	goto x
D:
	aW = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aW == 0 {
		goto E
	}
	aX = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aX == 0 {
		goto F
	}
	X = h + 4
	if X != 1 {
		h = X
		i = i + 16
		goto C
	}
	j = o
	goto c
}
func Fn8448(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, aR, b, J, K, c, L, C, D, N, O, P, aS, aT, Q, aU int32
	var R, aV, S, n, T, aW, U, aX, V, o, W, E, F, X, aY, Y int32
	var Z, G, f, g, aZ, a0, a1, a2, aa, H, ab, a3, ac, a4, a5, a6 int32
	var ad, a7, ae, a8, h, i, af, p, I, ag, a9, ah, ai, q, ba, r int32
	var bb, bc, bd, be, aj, ak, al, am, d, an, ao, ap, aq, bf, s, bg int32
	var bh, ar, bi, t, as, at, j, au, av, aw, ax, ay, az, e, u, aA int32
	var aB, v, aC, aD, w, aE, aF, aG, aH, k, x, bj, bk, bl, y, aI int32
	var aJ, z, aK, aL, A, aM, aN, aO, aP, aQ, l int32
	var bm, bn int64
	_, _, _ = ba, bd, bl
	B = 0
	aR = m.G0
	b = aR - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	J = 1
	if J < l2 {
		goto r
	}
	K = J
s:
	c = m.Env.PyTuple_FromArray(m, l1+4, K+-1)
	a = m.M
	if c == 0 {
		l = B
		goto b
	}
	L = m.G1
	bm = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bn
	if l3 == 0 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto m
	}
	if C == 0 {
		goto l
	}
	if l2 == 0 {
		goto t
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < N {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = N + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
t:
	O = 1
	if l2 < O {
		goto v
	}
	P = O
w:
	aS = m.G1
	aT = Fn8449(m, l3, l1+l2<<2, b+64, b+80, P, C, aS+91586)
	a = m.M
	if aT < 0 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Q != 0 {
		n = Q
		goto x
	}
	aU = m.G30
	R = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < R {
		goto y
	}
	aV = m.G30
	*(*int32)(unsafe.Add(a, uint32(aV))) = R + 1
y:
	S = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	n = S
x:
	T = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if T != 0 {
		o = T
		goto z
	}
	aW = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < U {
		goto A
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = U + 1
A:
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	o = V
z:
	if 0 < l2 {
		h = o
		i = n
		goto c
	}
	W = (1 - l2) & 3
	if W == 0 {
		G = l2
		goto B
	}
	E = l2
	F = b + 80 + l2<<2
	X = W
C:
	aY = *(*int32)(unsafe.Add(a, uint32(F)))
	if aY == 0 {
		k = E
		goto d
	}
	Y = E + 1
	Z = X + -1
	if Z != 0 {
		E = Y
		F = F + 4
		X = Z
		goto C
	}
	G = Y
B:
	if uint32(l2+2) < 3 {
		h = o
		i = n
		goto c
	}
	f = G
	g = b + 80 + G<<2
D:
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if aZ == 0 {
		k = f
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if a0 != 0 {
		goto E
	}
	k = f + 1
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 91586
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 122975
	bj = m.G10
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, x+122397, b+32)
	a = m.M
m:
	y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if y == 0 {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aI {
		goto e
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aJ
	if aJ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if z == 0 {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aK {
		goto f
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aL
	if aL != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if A == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aN
	if aN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aO {
		goto n
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aQ = m.G1
	Fn8352(m, aQ+91487, 45, aQ+1099)
	a = m.M
	l = B
b:
	m.G0 = b + 96
	return l
r:
	K = l2
	goto s
F:
	k = f + 2
	goto d
G:
	k = f + 3
	goto d
a:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		goto i
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aE {
		goto j
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aF
	if aF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aG {
		l = e
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		l = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = e
	goto b
o:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	e = az
	goto a
k:
	au = m.G1
	Fn8352(m, au+91487, 45, au+1099)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		e = 0
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	ax = 0
	if aw != 0 {
		e = ax
		goto a
	}
	ay = j
	az = ax
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = I
	an = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < an {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = an + 1
H:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = i
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ao + 1
I:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = h
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ap + 1
J:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aq + 1
K:
	bf = m.G2
	s = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[84])))
	bh = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[85])))
	ar = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[86])))
	bi = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[87])))
	t = Fn8451(m, bg, bf+5232, bh, d, ar, ar, bi)
	a = m.M
	if t == 0 {
		j = d
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		e = t
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at == 0 {
		ay = d
		az = t
		goto o
	}
	e = t
	goto a
q:
	be = *(*int32)(unsafe.Add(a, uint32(p)+152))
	aj = m.T0[be].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if aj != 0 {
		d = aj
		goto p
	}
	ak = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < al {
		j = ak
		goto k
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = al + 1
	j = am
	goto k
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 91586
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 122975
	bb = m.G10
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, r+122397, b)
	a = m.M
	goto e
c:
	af = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[88])))
	I = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[89])))
	if ag < 1 {
		goto q
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if a9 != 144 {
		goto q
	}
	ah = m.G1
	ai = ag + -1
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[89]))) = ai
	q = *(*int32)(unsafe.Add(a, uint32(ah+947764+ai<<2)+952))
	base.MemoryFill(m, q, int32(0), int32(144))
	ba = m.Env.PyObject_Init(m, q, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, q)
	a = m.M
	d = q
	goto p
l:
	if l2 < 1 {
		goto L
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ab {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ab + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	a3 = m.G30
	ac = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ac {
		goto N
	}
	a4 = m.G30
	*(*int32)(unsafe.Add(a, uint32(a4))) = ac + 1
N:
	a5 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a5
	a6 = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ad {
		goto O
	}
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a7))) = ad + 1
O:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	a8 = m.G30
	h = ae
	i = a8
	goto c
v:
	P = l2
	goto w
E:
	a1 = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if a1 == 0 {
		goto F
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if a2 == 0 {
		goto G
	}
	aa = f + 4
	if aa != 1 {
		f = aa
		g = g + 16
		goto D
	}
	h = o
	i = n
	goto c
}
func Fn9302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aF, b, H, aG, p, I, x, J, y, K, z, aH, aI, A, L, B int32
	var N, q, aJ, aK, aL, C, aM, aN, O, D, E, P, aO, Q, R, F int32
	var g, h, aP, aQ, aR, aS, S, aT, T, k, c, aU, U, aV, aW, d int32
	var V, W, aX, aY, r, X, G, Y, Z, aa, ab, ac, aZ, ad, a0, ae int32
	var a1, a2, e, l, af, s, ag, a3, ah, a4, ai, a5, a6, i, aj, ak int32
	var a7, al, am, a8, a9, t, an, ao, ap, aq, ar, as, at, au, f, av int32
	var j, aw, ax, ay, az, n, u, ba, bb, bc, v, aA, aB, w, aC, aD int32
	var aE, o int32
	var bd int64
	_, _ = aL, bc
	aF = m.G0
	b = aF - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aG
	bd = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bd
	if l3 == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto d
	}
	if p == 0 {
		goto j
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto k
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 60716
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 30144
	aJ = m.G10
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, q+122397, b)
	a = m.M
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aC {
		goto h
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aD
	if aD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aE = m.G1
	Fn8947(m, aE+60689, 303, aE+918)
	a = m.M
	o = 0
f:
	m.G0 = b + 80
	return o
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		goto e
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 60716
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 30144
	ba = m.G10
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, u+122397, b+32)
	a = m.M
	goto d
v:
	n = g + 2
	goto b
w:
	n = g + 3
	goto b
g:
	aT = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[92])))
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if U == 0 {
		goto x
	}
	aV = m.T0[U].(func(*base.Module, int32, int32) int32)(m, c, T)
	a = m.M
	d = aV
y:
	V = 304
	if d == 0 {
		f = V
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = W + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	r = m.Env.PyObject_VectorcallMethod(m, aY, b+56, int32(-2147483646), int32(0))
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto i
	}
	G = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		Z = G
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto i
	}
	Z = Y
A:
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if r == 0 {
		f = V
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ab {
		goto l
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ac
	if ac != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	aZ = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[92])))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if ae == 0 {
		goto B
	}
	a1 = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, c, ad)
	a = m.M
	e = a1
C:
	l = 305
	if e == 0 {
		f = l
		goto a
	}
	af = m.Env.PyObject_Size(m, e)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if af == -1 {
		goto D
	}
	if 1073741823 < s {
		goto m
	}
	ag = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if af != 0 {
		goto c
	}
	a3 = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[94])))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(a4)+72))
	if ai == 0 {
		goto E
	}
	a5 = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, c, ah)
	a = m.M
	i = a5
F:
	if i == 0 {
		f = l
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		goto n
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	a7 = m.G5
	if i != a7 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = al + 1
G:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	t = m.Env.PyObject_VectorcallMethod(m, a9, b+56, int32(-2147483647), am)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto o
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if t != 0 {
		goto H
	}
	f = 306
a:
	av = m.G1
	Fn8947(m, av+60689, f, av+918)
	a = m.M
	j = 0
p:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto q
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if k == 0 {
		o = j
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ay {
		o = j
		goto f
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = az
	if az != 0 {
		o = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	o = j
	goto f
r:
	O = (2 - l2) & 3
	if O == 0 {
		F = l2
		goto I
	}
	D = l2
	E = b + 72 + l2<<2
	P = O
J:
	aO = *(*int32)(unsafe.Add(a, uint32(E)))
	if aO == 0 {
		n = D
		goto b
	}
	Q = D + 1
	R = P + -1
	if R != 0 {
		D = Q
		E = E + 4
		P = R
		goto J
	}
	F = Q
I:
	if uint32(l2+1) < 3 {
		goto g
	}
	g = F
	h = b + 72 + F<<2
K:
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if aP == 0 {
		n = g
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aQ != 0 {
		goto L
	}
	n = g + 1
	goto b
s:
	C = 0
	aM = m.G1
	aN = Fn9245(m, l3, I, b+56, C, b+72, l2, p, aM+60716, C)
	a = m.M
	if aN < C {
		goto d
	}
	goto r
j:
	if l2 != 2 {
		goto u
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto g
k:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = 0
	aH = m.G1
	aI = Fn9245(m, l3, I, b+56, z, b+72, l2, p, aH+60716, z)
	a = m.M
	if aI < z {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto r
t:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto k
L:
	aR = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aR == 0 {
		goto v
	}
	aS = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aS == 0 {
		goto w
	}
	S = g + 4
	if S != 2 {
		g = S
		h = h + 16
		goto K
	}
	goto g
x:
	aW = m.Env.PyObject_GetAttr(m, c, T)
	a = m.M
	d = aW
	goto y
B:
	a2 = m.Env.PyObject_GetAttr(m, c, ad)
	a = m.M
	e = a2
	goto C
D:
	if 1073741823 < s {
		f = l
		goto a
	}
	au = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au != 0 {
		f = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = l
	goto a
c:
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		j = ar
		goto p
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	j = at
	goto p
E:
	a6 = m.Env.PyObject_GetAttr(m, c, ah)
	a = m.M
	i = a6
	goto F
H:
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
}
func Fn9335(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, b, f, aF, w, x, K, y, L, z, N, A, O, B, aG, aH int32
	var P, aI, Q, aJ, R, d, aK, aL, S, aM, aN, aO, aP, T, aQ, aR int32
	var aS, C, aT, D, aU, g, U, E, F, V, G, W, H, X, aV, Y int32
	var aW, Z, aa, aX, h, aY, ab, aZ, a0, e, a1, ac, ad, a2, a3, a4 int32
	var c, a5, a6, i, ae, j, af, ag, k, ah, ai, l, aj, ak, al, am int32
	var n, an, ao, o, ap, aq, I, p, a7, a8, a9, q, ar, as, r, at int32
	var au, s, av, aw, t, ax, ay, u, az, aA, v, aB, aC, aD int32
	var J, ba, bb, bc int64
	_, _, _ = a1, a4, a9
	aE = m.G0
	b = aE - 128
	m.G0 = b
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	f = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aF
	ba = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	if l3 == 0 {
		goto o
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto d
	}
	if w == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 7412
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 30144
	a1 = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto y
	}
	ac = e + 6181
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac
	if l2 < 3 {
		goto A
	}
	ad = 4
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ad
	a2 = m.G10
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, e+122397, b)
	a = m.M
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto g
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if u == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < az {
		goto h
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aA
	if aA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if v == 0 {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		goto i
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	aD = m.G1
	Fn8947(m, aD+7378, 503, aD+918)
	a = m.M
c:
	m.G0 = b + 128
	return 0
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ar {
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = as
	if as != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 7412
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 30144
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, p+122397, b+32)
	a = m.M
	goto d
a:
	a5 = m.G57
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	i = 0
	Fn8996(m, a6, i, i, i)
	a = m.M
	ae = m.G1
	Fn8947(m, ae+7378, 506, ae+918)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if j == i {
		goto k
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < af {
		goto k
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ag
	if ag != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	k = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if k == 0 {
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		goto l
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ai
	if ai != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	l = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if l == 0 {
		goto m
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aj {
		goto m
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ak
	if ak != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto t
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	n = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if n == 0 {
		goto n
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < an {
		goto n
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	if ao != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	o = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if o == 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aq
	if aq != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
o:
	switch l2 + -3 {
	case 0:
		E = 0
		goto u
	case 1:
		goto C
	default:
		goto x
	}
p:
	B = 0
	aG = m.G1
	aH = Fn9245(m, l3, l1+l2<<2, b+64, B, b+96, l2, w, aG+7412, B)
	a = m.M
	if aH < B {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if P != 0 {
		d = P
		goto D
	}
	aI = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < Q {
		goto E
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = Q + 1
E:
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	d = R
D:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aK != 0 {
		goto F
	}
	aL = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < S {
		goto G
	}
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = S + 1
G:
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aN
F:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aO != 0 {
		goto H
	}
	aP = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < T {
		goto I
	}
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aQ))) = T + 1
I:
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aR
H:
	if 2 < uint32(l2) {
		c = d
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aS != 0 {
		goto J
	}
	I = l2
	goto j
q:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	goto p
r:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	goto q
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	goto r
w:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	goto s
J:
	C = l2 + 1
	if C == 3 {
		c = d
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b+96+C<<2)))
	if aT == 0 {
		I = C
		goto j
	}
	D = l2 + 2
	if D == 3 {
		c = d
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b+96+D<<2)))
	if aU == 0 {
		I = D
		goto j
	}
	c = d
	goto a
u:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	if E != 0 {
		aa = E
		goto R
	}
	aV = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < Y {
		goto S
	}
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(aW))) = Y + 1
S:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z
	aa = Z
R:
	aX = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(aX)))
	if h < 1073741824 {
		goto T
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aY
v:
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a0
	c = aa
	goto a
C:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = U + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g
	E = g
	goto u
T:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(ab))) = h + 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ab
	if h == 1073741823 {
		goto v
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = h + 2
	goto v
y:
	ac = e + 7131
	goto z
A:
	ad = 3
	goto B
}
func Fn9355(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, aL, b, aM, y, z, K, A, aN, aO, h, r, aP, aQ, aR, s int32
	var L, g, N, O, aS, aT, d, P, Q, R, aU, aV, aW, aX, t, aY int32
	var aZ, a0, S, T, U, V, W, X, B, a1, a2, Y, a3, a4, k, C int32
	var Z, aa, ab, ac, a5, D, a6, l, ad, ae, a7, a8, a9, af, ag, ah int32
	var ai, e, ba, aj, bb, ak, bc, bd, f, u, al, be, bf, E, F, am int32
	var an, ao, ap, n, aq, i, ar, G, o, as, at, au, av, aw, ax, bg int32
	var H, bh, bi, ay, bj, bk, p, I, az, aA, aB, aC, aD, aE, aF, aG int32
	var v, w, c, aH, j, x, aI, aJ, aK, q int32
	var bl int64
	_, _ = aR, a0
	J = 0
	aL = m.G0
	b = aL - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	aM = m.G1
	bl = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bl
	if l3 == J {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto b
	}
	if y == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 63029
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 122975
	aY = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, t+122397, b)
	a = m.M
b:
	aK = m.G1
	Fn8947(m, aK+62947, 634, aK+918)
	a = m.M
	q = 0
c:
	m.G0 = b + 64
	return q
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if x == 0 {
		q = j
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		q = j
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ
	if aJ != 0 {
		q = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	q = j
	goto c
a:
	aH = m.G1
	Fn8947(m, aH+62947, c, aH+918)
	a = m.M
	j = 0
	goto e
d:
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	c = v
	goto a
f:
	ba = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[104])))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if ak == 0 {
		goto v
	}
	bc = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, e, aj)
	a = m.M
	f = bc
w:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto x
	}
	if 1073741823 < u {
		goto k
	}
	al = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	be = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bf = m.G43
	if be == bf {
		goto y
	}
	n = f
	aq = b + 60
	i = 0
	ar = -2147483648
z:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	o = Fn8957(m, n, aq, ar, G)
	a = m.M
	if i == G {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < as {
		goto g
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	if at != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < au {
		goto l
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	if av != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	if o != 0 {
		goto A
	}
	c = 637
	goto a
B:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		c = R
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	ai = 635
	if ah == 0 {
		v = ai
		w = d
		goto d
	}
	c = ai
	goto a
m:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if V == 0 {
		goto C
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a2
	Y = 636
	a3 = m.G6
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	k = Fn8957(m, a4, b+60, -2147483647, B)
	a = m.M
	if k == B {
		c = Y
		goto a
	}
	C = 0
	Fn8996(m, k, C, C, C)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		c = Y
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aa
	ab = 636
	if aa == 0 {
		v = ab
		w = k
		goto d
	}
	c = ab
	goto a
D:
	U = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if U < 0 {
		goto B
	}
	V = U
	goto m
E:
	if h == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
h:
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = N + 1
F:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	d = m.Env.PyObject_VectorcallMethod(m, aT, b+56, int32(-2147483647), O)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto o
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	R = 635
	if d == 0 {
		c = R
		goto a
	}
	aU = m.G31
	if d == aU {
		goto p
	}
	aV = m.G30
	if d == aV {
		goto p
	}
	aW = m.G5
	if d != aW {
		goto D
	}
p:
	aX = m.G31
	V = base.B2i32(d == aX)
	goto m
i:
	if l2 != 1 {
		goto u
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < L {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = L + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	g = s
	goto h
j:
	A = 0
	aN = m.G1
	aO = Fn9245(m, l3, l1+l2<<2, b+56, A, b+52, l2, y, aN+63029, A)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aO < A {
		goto E
	}
	if l2 != 0 {
		g = h
		goto h
	}
	if h != 0 {
		g = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 63029
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 122975
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, r+122397, b+32)
	a = m.M
	goto b
t:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	goto j
C:
	ac = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[102])))
	D = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[103])))
	a6 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, a5, D, a6)
	a = m.M
	if l == 0 {
		goto I
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		e = l
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ad + 1
	e = l
	goto f
I:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto q
	}
	a7 = m.G11
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, ae, a8)
	a = m.M
	if a9 != 0 {
		goto J
	}
	c = 637
	goto a
q:
	af = Fn8967(m, D)
	a = m.M
	if af != 0 {
		e = af
		goto f
	}
	c = 637
	goto a
J:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
v:
	bd = m.Env.PyObject_GetAttr(m, e, aj)
	a = m.M
	f = bd
	goto w
x:
	if u <= 1073741823 {
		goto K
	}
	c = 637
	goto a
y:
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	F = *(*int32)(unsafe.Add(a, uint32(f)+12))
	am = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < am {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = am + 1
L:
	an = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < an {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = an + 1
M:
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto r
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	n = E
	aq = b + 56
	i = F
	ar = 1
	goto z
A:
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	bg = m.G5
	if o == bg {
		goto N
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bi
	ay = 638
	bj = m.G6
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	p = Fn8957(m, bk, b+60, -2147483647, H)
	a = m.M
	if p == H {
		c = ay
		goto a
	}
	I = 0
	Fn8996(m, p, I, I, I)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < az {
		c = ay
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aA
	aB = 638
	if aA == 0 {
		v = aB
		w = p
		goto d
	}
	c = aB
	goto a
N:
	aC = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aD {
		j = aC
		goto e
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD + 1
	j = aE
	goto e
K:
	aF = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	aG = 637
	if aF != 0 {
		c = aG
		goto a
	}
	v = aG
	w = e
	goto d
}
func Fn9376(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aP, b, Q, aQ, r, R, z, S, A, T, B, aR, aS, C, U, D int32
	var V, s, aT, aU, aV, E, aW, aX, W, F, G, X, aY, Y, Z, H int32
	var h, i, aZ, a0, a1, a2, aa, ab, I, j, a3, J, a4, k, ac, ad int32
	var a5, a6, a7, ae, e, a8, af, a9, ag, ba, bb, d, ah, ai, bc, aj int32
	var bd, ak, be, bf, f, t, al, am, an, ao, K, bg, bh, ap, bi, bj int32
	var l, L, aq, ar, as, bk, at, bl, au, bm, bn, av, aw, ax, ay, az int32
	var aA, u, aB, aC, aD, N, O, c, aE, P, aF, n, o, aG, aH, g int32
	var v, aI, aJ, p, w, bo, bp, bq, x, aK, aL, y, aM, aN, aO, q int32
	var br int64
	_, _ = aV, bq
	aP = m.G0
	b = aP - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	Q = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ
	br = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = br
	if l3 == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto c
	}
	if r == 0 {
		goto j
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto k
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 33422
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 30144
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, s+122397, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aN
	if aN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	aO = m.G1
	Fn8947(m, aO+33388, 905, aO+918)
	a = m.M
	q = 0
e:
	m.G0 = b + 80
	return q
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aK {
		goto d
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aL
	if aL != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 33422
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 30144
	bo = m.G10
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, w+122397, b+32)
	a = m.M
	goto c
v:
	p = h + 2
	goto b
w:
	p = h + 3
	goto b
f:
	ab = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a3 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[102])))
	J = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[109])))
	a4 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, a3, J, a4)
	a = m.M
	if k == 0 {
		goto x
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		e = k
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ac + 1
	e = k
l:
	a8 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[110])))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if ag == 0 {
		goto y
	}
	ba = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, e, af)
	a = m.M
	d = ba
z:
	if d != 0 {
		goto A
	}
	u = e
B:
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if aB <= 1073741823 {
		goto C
	}
	c = 906
a:
	aE = m.G1
	Fn8947(m, aE+33388, c, aE+918)
	a = m.M
	P = 0
	aF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aF == P {
		g = P
		goto h
	}
	n = P
	o = aF
m:
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aG {
		g = n
		goto h
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aH
	if aH != 0 {
		g = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		q = g
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aI {
		q = g
		goto e
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		q = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	q = g
	goto e
n:
	W = (2 - l2) & 3
	if W == 0 {
		H = l2
		goto D
	}
	F = l2
	G = b + 72 + l2<<2
	X = W
E:
	aY = *(*int32)(unsafe.Add(a, uint32(G)))
	if aY == 0 {
		p = F
		goto b
	}
	Y = F + 1
	Z = X + -1
	if Z != 0 {
		F = Y
		G = G + 4
		X = Z
		goto E
	}
	H = Y
D:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = H
	i = b + 72 + H<<2
F:
	aZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if aZ == 0 {
		p = h
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if a0 != 0 {
		goto G
	}
	p = h + 1
	goto b
s:
	E = 0
	aW = m.G1
	aX = Fn9245(m, l3, R, b+56, E, b+72, l2, r, aW+33422, E)
	a = m.M
	if aX < E {
		goto c
	}
	goto n
j:
	if l2 != 2 {
		goto u
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto f
k:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = 0
	aR = m.G1
	aS = Fn9245(m, l3, R, b+56, B, b+72, l2, r, aR+33422, B)
	a = m.M
	if aS < B {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
t:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto k
G:
	a1 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if a1 == 0 {
		goto v
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if a2 == 0 {
		goto w
	}
	aa = h + 4
	if aa != 2 {
		h = aa
		i = i + 16
		goto F
	}
	goto f
x:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto o
	}
	a5 = m.G11
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_GivenExceptionMatches(m, ad, a6)
	a = m.M
	if a7 != 0 {
		goto L
	}
	c = 906
	goto a
o:
	ae = Fn8967(m, J)
	a = m.M
	if ae != 0 {
		e = ae
		goto l
	}
	c = 906
	goto a
L:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
y:
	bb = m.Env.PyObject_GetAttr(m, e, af)
	a = m.M
	d = bb
	goto z
i:
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	c = O
	goto a
A:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto p
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	bc = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[111])))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if ak == 0 {
		goto M
	}
	be = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, d, aj)
	a = m.M
	f = be
N:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto O
	}
	if 1073741823 < t {
		goto q
	}
	al = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	am = m.Env.PyObject_IsInstance(m, I, f)
	a = m.M
	if am != -1 {
		goto P
	}
	u = f
	goto B
M:
	bf = m.Env.PyObject_GetAttr(m, d, aj)
	a = m.M
	f = bf
	goto N
O:
	if t <= 1073741823 {
		goto Q
	}
	c = 906
	goto a
P:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto r
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	if am != 0 {
		goto R
	}
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bh
	ap = 907
	bi = m.G10
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	l = Fn8957(m, bj, b+60, -2147483647, K)
	a = m.M
	if l == K {
		c = ap
		goto a
	}
	L = 0
	Fn8996(m, l, L, L, L)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aq {
		c = ap
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ar
	as = 907
	if ar == 0 {
		N = l
		O = as
		goto i
	}
	c = as
	goto a
R:
	bk = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[113])))
	bl = *(*int32)(unsafe.Add(a, uint32(j)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bl)+76))
	if au == 0 {
		goto S
	}
	bm = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, j, at, I)
	a = m.M
	av = bm
T:
	if 0 <= av {
		goto U
	}
	c = 908
	goto a
S:
	bn = m.Env.PyObject_SetAttr(m, j, at, I)
	a = m.M
	av = bn
	goto T
U:
	aw = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ax {
		n = aw
		o = j
		goto m
	}
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(ay))) = ax + 1
	n = ay
	o = j
	goto m
Q:
	az = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	aA = 906
	if az != 0 {
		c = aA
		goto a
	}
	N = d
	O = aA
	goto i
C:
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	aD = 906
	if aC != 0 {
		c = aD
		goto a
	}
	N = u
	O = aD
	goto i
}
func Fn9476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aF, b, C, aG, n, D, t, E, u, F, v, aH, aI, w, G, x int32
	var H, o, aJ, aK, aL, y, aM, aN, I, z, A, J, aO, K, L, B int32
	var g, h, aP, aQ, aR, aS, N, aT, O, f, c, aU, P, aV, aW, Q int32
	var R, S, T, aX, aY, d, U, V, W, aZ, a0, a1, a2, X, Y, Z int32
	var aa, ab, a3, ac, a4, ad, a5, a6, i, a7, a8, p, ae, af, ag, ah int32
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, e, av, j int32
	var aw, ax, ay, az, k, q, a9, ba, bb, r, aA, aB, s, aC, aD, aE int32
	var l int32
	var bc int64
	_, _ = aL, bb
	aF = m.G0
	b = aF - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	C = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aG
	bc = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	if l3 == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
		goto i
	}
	D = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto j
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 60758
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 30144
	aJ = m.G10
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, o+122397, b)
	a = m.M
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if s == 0 {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aC {
		goto h
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aD
	if aD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	aE = m.G1
	Fn8947(m, aE+60724, 2094, aE+918)
	a = m.M
	l = 0
e:
	m.G0 = b + 80
	return l
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if r == 0 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aA {
		goto d
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aB
	if aB != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 60758
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 30144
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, q+122397, b+32)
	a = m.M
	goto c
w:
	k = g + 2
	goto b
x:
	k = g + 3
	goto b
f:
	aT = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[116])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aU)+76))
	if P == 0 {
		goto y
	}
	aV = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, c, O, f)
	a = m.M
	Q = aV
z:
	R = 0
	if R <= Q {
		goto A
	}
	e = 2095
a:
	av = m.G1
	Fn8947(m, av+60724, e, av+918)
	a = m.M
	j = R
k:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto l
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if f == 0 {
		l = j
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		l = j
		goto e
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		l = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = j
	goto e
m:
	I = (2 - l2) & 3
	if I == 0 {
		B = l2
		goto B
	}
	z = l2
	A = b + 56 + l2<<2
	J = I
C:
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	if aO == 0 {
		k = z
		goto b
	}
	K = z + 1
	L = J + -1
	if L != 0 {
		z = K
		A = A + 4
		J = L
		goto C
	}
	B = K
B:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = B
	h = b + 56 + B<<2
D:
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if aP == 0 {
		k = g
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aQ != 0 {
		goto E
	}
	k = g + 1
	goto b
t:
	y = 0
	aM = m.G1
	aN = Fn9245(m, l3, D, b+64, y, b+56, l2, n, aM+60758, y)
	a = m.M
	if aN < y {
		goto c
	}
	goto m
i:
	if l2 != 2 {
		goto v
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto f
j:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	v = 0
	aH = m.G1
	aI = Fn9245(m, l3, D, b+64, v, b+56, l2, n, aH+60758, v)
	a = m.M
	if aI < v {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto m
u:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	goto j
E:
	aR = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aR == 0 {
		goto w
	}
	aS = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aS == 0 {
		goto x
	}
	N = g + 4
	if N != 2 {
		g = N
		h = h + 16
		goto D
	}
	goto f
y:
	aW = m.Env.PyObject_SetAttr(m, c, O, f)
	a = m.M
	Q = aW
	goto z
A:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = S + 1
J:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	d = m.Env.PyObject_VectorcallMethod(m, aY, b+64, int32(-2147483647), T)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto n
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	W = 2097
	if d == 0 {
		e = W
		goto a
	}
	aZ = m.G31
	if d == aZ {
		goto o
	}
	a0 = m.G30
	if d == a0 {
		goto o
	}
	a1 = m.G5
	if d != a1 {
		goto K
	}
o:
	a2 = m.G31
	Y = base.B2i32(d == a2)
L:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto p
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if Y == 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + 1
M:
	a3 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[117])))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(a4)+72))
	if ad == 0 {
		goto N
	}
	a5 = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, c, ac)
	a = m.M
	i = a5
O:
	if i == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	a7 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	p = m.Env.PyObject_VectorcallMethod(m, a8, b+64, int32(-2147483645), int32(0))
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		goto r
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	if ah != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if p != 0 {
		goto Q
	}
	e = 2098
	goto a
s:
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	e = au
	goto a
P:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if aq <= 1073741823 {
		goto R
	}
	e = 2098
	goto a
S:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		e = W
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	ap = 2097
	if ao == 0 {
		at = d
		au = ap
		goto s
	}
	e = ap
	goto a
K:
	X = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if X < 0 {
		goto S
	}
	Y = X
	goto L
g:
	ak = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < al {
		j = ak
		goto k
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = al + 1
	j = am
	goto k
N:
	a6 = m.Env.PyObject_GetAttr(m, c, ac)
	a = m.M
	i = a6
	goto O
Q:
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto g
R:
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	as = 2098
	if ar != 0 {
		e = as
		goto a
	}
	at = c
	au = as
	goto s
}
func Fn10269(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, aP, d, u, aQ, aR, I, aS, aT, aU, aV, J, v, aW, K, aX int32
	var aY, c, w, L, j, N, aZ, a0, a1, a2, k, a3, a4, l, O, P int32
	var Q, R, S, T, U, V, W, x, X, Y, q, Z, aa, ab, y, a5 int32
	var ac, z, a6, ad, a7, a8, e, ae, a9, A, ba, n, af, ag, bb, bc int32
	var bd, ah, f, be, ai, bf, aj, bg, bh, i, ak, al, am, an, ao, ap int32
	var bi, bj, h, bk, aq, bl, ar, bm, bn, g, as, at, bo, bp, B, C int32
	var au, av, aw, ax, D, o, ay, az, bq, br, p, aA, aB, r, aC, aD int32
	var aE, aF, aG, bs, E, aH, aI, aJ, s, t, aK, aL, F, G, aM, b int32
	var bt, aN, bu, aO int32
	H = 0
	aP = m.G0
	d = aP - 16
	m.G0 = d
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = H
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aQ {
	case 0:
		goto w
	case 1:
		goto x
	default:
		aO = H
	}
y:
	m.G0 = d + 16
	return aO
e:
	bu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aO = bu
	goto y
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10033(m, l0)
	a = m.M
	goto e
a:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bt == 0 {
		goto b
	}
	aN = m.G1
	Fn10202(m)
	a = m.M
	Fn10022(m, aN+58702, b, aN+1667)
	a = m.M
	goto b
f:
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aM
	if aM != 0 {
		b = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	b = G
	goto a
c:
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		b = t
		goto a
	}
	aL = aK
	F = s
	G = t
	goto f
g:
	a5 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[124])))
	z = *(*int32)(unsafe.Add(a, uint32(u)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if ad == 0 {
		goto z
	}
	a7 = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, z, ac)
	a = m.M
	e = a7
A:
	if e != 0 {
		goto B
	}
	b = 547
	goto a
C:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if ab <= 1073741823 {
		goto D
	}
	b = 541
	goto a
x:
	if l2 != 0 {
		goto g
	}
	b = 540
	goto a
w:
	aR = m.G5
	if l2 == aR {
		goto E
	}
	I = 534
	if l2 == 0 {
		b = I
		goto a
	}
	aS = m.G1
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	m.Env.PyErr_SetString(m, aU, aS+77816)
	a = m.M
	b = I
	goto a
E:
	aV = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[119])))
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(v)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	if K == 0 {
		goto F
	}
	aX = m.T0[K].(func(*base.Module, int32, int32) int32)(m, v, J)
	a = m.M
	c = aX
G:
	w = 540
	if c == 0 {
		b = w
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
H:
	j = m.G1
	N = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[120])))
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[121])))
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[122])))
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[123])))
	k = Fn10015(m, j+821568, N, aZ, u, a0, a1, a2)
	a = m.M
	if k == N {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	l = m.Env.PyObject_VectorcallMethod(m, a4, d+4, int32(-2147483646), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto h
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Q {
		goto i
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	if R != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto j
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if l == 0 {
		b = w
		goto a
	}
	U = Fn10201(m, l0, l, d+12)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		goto k
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	if W != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	if U == 1 {
		goto I
	}
	if U != 0 {
		b = w
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = Y
	if Y != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	goto g
F:
	aY = m.Env.PyObject_GetAttr(m, v, J)
	a = m.M
	c = aY
	goto G
I:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Z {
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aa
	if aa != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto e
D:
	y = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		aL = y
		F = c
		G = 541
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	s = c
	t = 541
	goto c
z:
	a8 = m.Env.PyObject_GetAttr(m, z, ac)
	a = m.M
	e = a8
	goto A
B:
	ae = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[122])))
	A = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[126])))
	ba = *(*int32)(unsafe.Add(a, uint32(A)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, a9, A, ba)
	a = m.M
	if n == 0 {
		goto J
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		f = n
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 1
	f = n
m:
	be = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[127])))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if aj == 0 {
		goto K
	}
	bg = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, f, ai)
	a = m.M
	i = bg
L:
	if i == 0 {
		E = f
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto o
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		goto q
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	if ap != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	if e != i {
		goto M
	}
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[128])))
	h = Fn10017(m, bj)
	a = m.M
	if h != 0 {
		goto N
	}
	b = 548
	goto a
n:
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto r
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	aJ = 547
	if E == 0 {
		b = aJ
		goto a
	}
	s = E
	t = aJ
	goto c
s:
	E = 0
	goto n
J:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto O
	}
	bb = m.G11
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_GivenExceptionMatches(m, ag, bc)
	a = m.M
	if bd == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	ah = Fn10029(m, A)
	a = m.M
	if ah == 0 {
		goto s
	}
	f = ah
	goto m
K:
	bh = m.Env.PyObject_GetAttr(m, f, ai)
	a = m.M
	i = bh
	goto L
M:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < aG {
		goto b
	}
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(bs))) = aG + 1
	goto b
N:
	bk = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[129])))
	bl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if ar == 0 {
		goto P
	}
	bm = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, h, aq)
	a = m.M
	g = bm
Q:
	if g != 0 {
		goto R
	}
	s = h
	t = 548
	goto c
P:
	bn = m.Env.PyObject_GetAttr(m, h, aq)
	a = m.M
	g = bn
	goto Q
R:
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	if at != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	bo = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bp = m.G43
	if bo == bp {
		goto S
	}
	D = 0
	o = g
	ay = d + 8
	az = -2147483647
T:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = D
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = br
	p = Fn10021(m, o, ay, az)
	a = m.M
	Fn9988(m, D)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aA {
		goto u
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aB
	if aB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
u:
	r = 548
	if p == 0 {
		b = r
		goto a
	}
	aC = 0
	Fn10055(m, p, aC, aC)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aD {
		b = r
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aE
	if aE != 0 {
		b = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	b = r
	goto a
S:
	B = *(*int32)(unsafe.Add(a, uint32(g)+8))
	C = *(*int32)(unsafe.Add(a, uint32(g)+12))
	au = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < au {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = au + 1
U:
	av = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < av {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = av + 1
V:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto v
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	if ax != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	D = C
	o = B
	ay = d + 4
	az = 2
	goto T
}
func Fn10574(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, az, b, aA, E, F, R, aB, aC, l, u, aD, aE, aF, v, S int32
	var n, aG, T, G, aH, U, aI, w, aJ, aK, aL, V, W, aM, d, p int32
	var H, aN, X, Y, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, x int32
	var I, aZ, J, y, Z, c, a0, a1, z, q, aa, a2, a3, f, ab, ac int32
	var ad, a4, ae, a5, af, a6, a7, o, e, ag, ah, K, a8, ai, aj, a9 int32
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, A, bk, B, L, ak, g int32
	var C, bl, bm, bn, bo, al, r, bp, bq, br, N, O, P, am, an, ao int32
	var ap, aq, ar, as, at, au, h, i, j, k, av, s, D, aw, ax, ay int32
	var t int32
	var bs int64
	_, _ = aF, aL
	Q = 0
	az = m.G0
	b = az - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	aA = m.G1
	bs = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	if l3 == Q {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto b
	}
	if E == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 106022
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 122975
	aJ = m.G10
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, w+122397, b)
	a = m.M
b:
	ay = m.G1
	Fn10459(m, ay+105794, 79, ay+1733)
	a = m.M
	t = 0
c:
	m.G0 = b + 96
	return t
i:
	p = 0
	if d == p {
		h = p
		i = p
		j = p
		k = p
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aN = m.G17
	if H != aN {
		goto u
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if X <= 1073741823 {
		goto v
	}
	c = d
d:
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	q = Fn10456(m, a1, b+68, -2147483647)
	a = m.M
	if q != 0 {
		goto w
	}
	aa = 0
	h = aa
	i = c
	j = aa
	k = z
a:
	Fn10436(m, k)
	a = m.M
	Fn10436(m, i)
	a = m.M
	Fn10436(m, h)
	a = m.M
	Fn10436(m, j)
	a = m.M
	av = m.G1
	Fn10459(m, av+105794, 80, av+1733)
	a = m.M
	s = p
x:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		t = s
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aw {
		t = s
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ax
	if ax != 0 {
		t = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	t = s
	goto c
y:
	aM = m.Env.PyObject_GetAttr(m, G, T)
	a = m.M
	d = aM
	goto i
z:
	if l == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	if W != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
e:
	aG = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[132])))
	G = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(G)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aH)+72))
	if U == 0 {
		goto y
	}
	aI = m.T0[U].(func(*base.Module, int32, int32) int32)(m, G, T)
	a = m.M
	d = aI
	goto i
g:
	if l2 != 1 {
		goto t
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < S {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = S + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	n = v
	goto e
h:
	aB = m.G1
	aC = Fn10565(m, l3, l1+l2<<2, b+64, b+60, l2, E, aB+106022)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aC < 0 {
		goto z
	}
	if l2 != 0 {
		n = l
		goto e
	}
	if l != 0 {
		n = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 106022
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 122975
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, u+122397, b+32)
	a = m.M
	goto b
s:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < R {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = R + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto h
j:
	if 1073741823 < J {
		c = y
		goto d
	}
	Z = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		c = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = y
	goto d
u:
	aO = m.G36
	if H != aO {
		goto C
	}
	aP = m.G36
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+44))
	aR = m.T0[aQ].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	x = aR
k:
	if x != 0 {
		goto D
	}
	I = 0
	h = I
	i = I
	j = I
	k = d
	goto a
v:
	Y = X + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	J = Y
	y = d
	goto j
C:
	aS = m.G35
	if H == aS {
		aT = m.G35
		aU = *(*int32)(unsafe.Add(a, uint32(aT)+44))
		aV = m.T0[aU].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		x = aV
		goto k
	}
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[133])))
	aY = m.Env.PyObject_Format(m, d, aX)
	a = m.M
	x = aY
	goto k
D:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	J = aZ
	y = x
	goto j
w:
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[135])))
	f = m.Env.PyObject_Format(m, q, a3)
	a = m.M
	if f == 0 {
		ab = 0
		h = ab
		i = c
		j = ab
		k = q
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto l
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	if ad != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	a4 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[136])))
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if af == 0 {
		goto E
	}
	a6 = m.T0[af].(func(*base.Module, int32, int32) int32)(m, n, ae)
	a = m.M
	o = a6
F:
	if o != 0 {
		goto G
	}
	h = f
	i = c
	j = 0
	k = z
	goto a
E:
	a7 = m.Env.PyObject_GetAttr(m, n, ae)
	a = m.M
	o = a7
	goto F
G:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	e = Fn10456(m, o, b+64|4, -2147483648)
	a = m.M
	if e == 0 {
		h = f
		i = c
		j = 0
		k = o
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		goto m
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ah
	if ah != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a8 = m.G17
	if K != a8 {
		goto H
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if ai <= 1073741823 {
		goto I
	}
	g = e
f:
	C = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	al = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	r = 7
	bp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	br = *(*int32)(unsafe.Add(a, uint32(g)+8))
	N = 25
	O = 31
	P = 2
	am = *(*int32)(unsafe.Add(a, uint32(c)+16))
	an = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ao = Fn10575(m, b+64, r, bp+bq+br+r, al<<(uint(N)%32)>>(uint(O)%32)+int32(uint32(al)>>(uint(P)%32))&r|(am<<(uint(N)%32)>>(uint(O)%32)+int32(uint32(am)>>(uint(P)%32))&r)|(an<<(uint(N)%32)>>(uint(O)%32)+int32(uint32(an)>>(uint(P)%32))&r))
	a = m.M
	if ao != 0 {
		goto J
	}
	h = f
	i = c
	j = 0
	k = g
	goto a
n:
	if 1073741823 < L {
		g = B
		goto f
	}
	ak = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		g = B
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = B
	goto f
H:
	a9 = m.G36
	if K != a9 {
		goto K
	}
	ba = m.G36
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+44))
	bc = m.T0[bb].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	A = bc
o:
	if A == 0 {
		h = f
		i = c
		j = e
		k = z
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	B = A
	L = bk
	goto n
I:
	aj = ai + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	B = e
	L = aj
	goto n
K:
	bd = m.G35
	if K == bd {
		be = m.G35
		bf = *(*int32)(unsafe.Add(a, uint32(be)+44))
		bg = m.T0[bf].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		A = bg
		goto o
	}
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[133])))
	bj = m.Env.PyObject_Format(m, e, bi)
	a = m.M
	A = bj
	goto o
J:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto p
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto q
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if as != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto r
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	s = ao
	goto x
}
func Fn11077(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, aG, b, aH, v, w, D, aI, aJ, h, n, aK, aL, aM, o, E int32
	var c, aN, F, aO, G, aP, p, aQ, aR, aS, H, I, aT, j, J, K int32
	var aU, L, aV, aW, N, aX, aY, k, x, O, P, Q, aZ, R, a0, S int32
	var a1, a2, e, T, U, V, a3, a4, i, W, y, X, Y, Z, a5, aa int32
	var a6, ab, a7, a8, ac, ad, ae, a9, af, ba, ag, bb, bc, f, bd, be int32
	var bf, bg, ah, ai, aj, ak, bh, al, bi, am, bj, bk, g, an, ao, bl int32
	var bm, bn, q, ap, z, aq, ar, as, at, au, bo, av, bp, aw, bq, br int32
	var A, r, s, ax, ay, az, aA, d, aB, B, aC, t, u, aD, aE, aF int32
	var l int32
	var bs int64
	_, _ = aM, aS
	C = 0
	aG = m.G0
	b = aG - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	aH = m.G1
	bs = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bs
	if l3 == C {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto b
	}
	if v == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 37052
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 122975
	aQ = m.G10
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, p+122397, b)
	a = m.M
b:
	aF = m.G1
	Fn10781(m, aF+37003, 1230, aF+884)
	a = m.M
	l = 0
c:
	m.G0 = b + 64
	return l
j:
	if j != 0 {
		goto q
	}
	d = 1231
a:
	aB = m.G1
	Fn10781(m, aB+37003, d, aB+884)
	a = m.M
	B = 0
	aC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aC == B {
		l = B
		goto c
	}
	t = B
	u = aC
r:
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aD {
		l = t
		goto c
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aE
	if aE != 0 {
		l = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	l = t
	goto c
s:
	aT = m.Env.PyObject_GetAttr(m, c, F)
	a = m.M
	j = aT
	goto j
t:
	if h == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
d:
	aN = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[142])))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(aO)+72))
	if G == 0 {
		goto s
	}
	aP = m.T0[G].(func(*base.Module, int32, int32) int32)(m, c, F)
	a = m.M
	j = aP
	goto j
h:
	if l2 != 1 {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	c = o
	goto d
i:
	aI = m.G1
	aJ = Fn10947(m, l3, l1+l2<<2, b+56, b+52, l2, v, aI+37052)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aJ < 0 {
		goto t
	}
	if l2 != 0 {
		c = h
		goto d
	}
	if h != 0 {
		c = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 37052
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 122975
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, n+122397, b+32)
	a = m.M
	goto b
o:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < D {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = D + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	goto i
q:
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < J {
		goto k
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	if K != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	aU = m.G5
	if j == aU {
		goto w
	}
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aW
	N = 1232
	aX = m.G6
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	k = Fn10786(m, aY, b+60, -2147483647)
	a = m.M
	if k == L {
		d = N
		goto a
	}
	x = 0
	Fn10831(m, k, x, x, x)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < O {
		d = N
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	Q = 1232
	if P != 0 {
		d = Q
		goto a
	}
	az = k
	aA = Q
x:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	d = aA
	goto a
w:
	aZ = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[143])))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if S == 0 {
		goto y
	}
	a1 = m.T0[S].(func(*base.Module, int32, int32) int32)(m, c, R)
	a = m.M
	e = a1
z:
	T = 1233
	if e == 0 {
		d = T
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
A:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	i = m.Env.PyObject_VectorcallMethod(m, a4, b+56, int32(-2147483647), V)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto e
	}
	y = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		Y = y
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto e
	}
	Y = X
B:
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	if i == 0 {
		d = T
		goto a
	}
	a5 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[142])))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(a6)+76))
	if ab == 0 {
		goto C
	}
	a7 = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, c, aa, i)
	a = m.M
	ac = a7
D:
	if 0 <= ac {
		goto E
	}
	r = i
	s = 1233
F:
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ax {
		d = s
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ay
	if ay != 0 {
		d = s
		goto a
	}
	az = r
	aA = s
	goto x
y:
	a2 = m.Env.PyObject_GetAttr(m, c, R)
	a = m.M
	e = a2
	goto z
C:
	a8 = m.Env.PyObject_SetAttr(m, c, aa, i)
	a = m.M
	ac = a8
	goto D
E:
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		goto l
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	if ae != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	a9 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[146])))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	if ag == 0 {
		goto G
	}
	bb = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, c, af)
	a = m.M
	f = bb
H:
	if f != 0 {
		goto I
	}
	d = 1234
	goto a
G:
	bc = m.Env.PyObject_GetAttr(m, c, af)
	a = m.M
	f = bc
	goto H
I:
	bd = m.G31
	if f == bd {
		goto m
	}
	be = m.G30
	if f == be {
		goto m
	}
	bf = m.G5
	if f != bf {
		goto J
	}
m:
	bg = m.G31
	ai = base.B2i32(f == bg)
K:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto n
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if ai != 0 {
		goto f
	}
	bh = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[142])))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if am == 0 {
		goto L
	}
	bj = m.T0[am].(func(*base.Module, int32, int32) int32)(m, c, al)
	a = m.M
	g = bj
M:
	an = 1235
	if g == 0 {
		d = an
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ao + 1
N:
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bl
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	q = m.Env.PyObject_VectorcallMethod(m, bn, b+56, int32(-2147483646), int32(0))
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto g
	}
	z = ap + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
		ar = z
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq
O:
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	if q == 0 {
		d = an
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < at {
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = au
	if au != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	bo = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[142])))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if aw == 0 {
		goto P
	}
	bq = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, c, av)
	a = m.M
	A = bq
Q:
	if A != 0 {
		t = A
		u = c
		goto r
	}
	d = 1236
	goto a
J:
	ah = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= ah {
		ai = ah
		goto K
	}
	r = f
	s = 1234
	goto F
L:
	bk = m.Env.PyObject_GetAttr(m, c, al)
	a = m.M
	g = bk
	goto M
P:
	br = m.Env.PyObject_GetAttr(m, c, av)
	a = m.M
	A = br
	goto Q
}
func Fn11627(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, at, c, au, p, q, t, r, av, aw, e, i, ax, ay, az, j int32
	var u, b, aA, v, aB, w, aC, aD, k, aE, aF, aG, x, y, aH, aI int32
	var z, A, aJ, B, aK, C, aL, aM, aN, aO, D, aP, E, aQ, F, aR int32
	var aS, aT, aU, G, aV, H, aW, I, aX, aY, aZ, a0, J, a1, K, a2 int32
	var L, a3, a4, a5, a6, N, a7, O, a8, P, a9, ba, bb, bc, Q, f int32
	var bd, R, be, S, bf, bg, T, U, V, g, bh, W, bi, X, bj, bk int32
	var Y, Z, aa, bl, ab, bm, ac, bn, bo, bp, bq, ad, br, ae, bs, af int32
	var bt, bu, bv, bw, ag, bx, ah, by, ai, bz, bA, bB, bC, aj, ak, al int32
	var am, l, n, an, ao, d, ap, h, aq, ar, as, o int32
	var bD int64
	_, _ = az, aG
	s = 0
	at = m.G0
	c = at - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = s
	au = m.G1
	bD = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bD
	if l3 == s {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto b
	}
	if p == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 102489
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k + 3117
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k + 122975
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, k+122397, c)
	a = m.M
b:
	as = m.G1
	Fn11527(m, as+100613, 29, as+1191)
	a = m.M
	o = 0
d:
	m.G0 = c + 80
	return o
g:
	A = 0
	if A <= z {
		goto m
	}
	d = 30
a:
	ap = m.G1
	Fn11527(m, ap+100613, d, ap+1191)
	a = m.M
	h = A
h:
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aq {
		o = h
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	if ar != 0 {
		o = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	o = h
	goto d
n:
	aH = m.G30
	aI = m.Env.PyObject_SetAttr(m, b, v, aH)
	a = m.M
	z = aI
	goto g
o:
	if e == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
c:
	aA = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[149])))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w = *(*int32)(unsafe.Add(a, uint32(aB)+76))
	if w == 0 {
		goto n
	}
	aC = m.G30
	aD = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, b, v, aC)
	a = m.M
	z = aD
	goto g
e:
	if l2 != 1 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < u {
		b = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = u + 1
	b = j
	goto c
f:
	r = 0
	av = m.G1
	aw = Fn11628(m, l3, l1+l2<<2, c+64, r, c+76, l2, p, av+102489, r)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if aw < r {
		goto o
	}
	if l2 != 0 {
		b = e
		goto c
	}
	if e != 0 {
		b = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i + 102489
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = i + 3117
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = i + 122975
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, i+122397, c+32)
	a = m.M
	goto b
k:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < t {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = t + 1
p:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = q
	goto f
m:
	aJ = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[150])))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = *(*int32)(unsafe.Add(a, uint32(aK)+76))
	if C == 0 {
		goto q
	}
	aL = m.G30
	aM = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, b, B, aL)
	a = m.M
	D = aM
r:
	if 0 <= D {
		goto s
	}
	d = 31
	goto a
q:
	aN = m.G30
	aO = m.Env.PyObject_SetAttr(m, b, B, aN)
	a = m.M
	D = aO
	goto r
s:
	aP = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[151])))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	F = *(*int32)(unsafe.Add(a, uint32(aQ)+76))
	if F == 0 {
		goto t
	}
	aR = m.G30
	aS = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, b, E, aR)
	a = m.M
	G = aS
u:
	if 0 <= G {
		goto v
	}
	d = 32
	goto a
t:
	aT = m.G30
	aU = m.Env.PyObject_SetAttr(m, b, E, aT)
	a = m.M
	G = aU
	goto u
v:
	aV = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[152])))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aW)+76))
	if I == 0 {
		goto w
	}
	aX = m.G5
	aY = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, b, H, aX)
	a = m.M
	J = aY
x:
	if 0 <= J {
		goto y
	}
	d = 33
	goto a
w:
	aZ = m.G5
	a0 = m.Env.PyObject_SetAttr(m, b, H, aZ)
	a = m.M
	J = a0
	goto x
y:
	a1 = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[153])))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	L = *(*int32)(unsafe.Add(a, uint32(a2)+76))
	if L == 0 {
		goto z
	}
	a3 = m.G5
	a4 = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, b, K, a3)
	a = m.M
	N = a4
A:
	if 0 <= N {
		goto B
	}
	d = 34
	goto a
z:
	a5 = m.G5
	a6 = m.Env.PyObject_SetAttr(m, b, K, a5)
	a = m.M
	N = a6
	goto A
B:
	a7 = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[154])))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(a8)+76))
	if P == 0 {
		goto C
	}
	a9 = m.G30
	ba = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, b, O, a9)
	a = m.M
	Q = ba
D:
	if 0 <= Q {
		goto E
	}
	d = 35
	goto a
C:
	bb = m.G30
	bc = m.Env.PyObject_SetAttr(m, b, O, bb)
	a = m.M
	Q = bc
	goto D
E:
	f = m.Env.PySet_New(m, int32(0))
	a = m.M
	if f == 0 {
		d = 36
		goto a
	}
	bd = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[155])))
	be = *(*int32)(unsafe.Add(a, uint32(b)+4))
	S = *(*int32)(unsafe.Add(a, uint32(be)+76))
	if S == 0 {
		goto F
	}
	bf = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, b, R, f)
	a = m.M
	T = bf
G:
	if 0 <= T {
		goto H
	}
	l = f
	n = 36
I:
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		d = n
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		d = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	d = n
	goto a
F:
	bg = m.Env.PyObject_SetAttr(m, b, R, f)
	a = m.M
	T = bg
	goto G
H:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		goto i
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	if V != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	g = m.Env.PyList_New(m, int32(0))
	a = m.M
	if g == 0 {
		d = 37
		goto a
	}
	bh = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[156])))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	X = *(*int32)(unsafe.Add(a, uint32(bi)+76))
	if X == 0 {
		goto J
	}
	bj = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, b, W, g)
	a = m.M
	Y = bj
K:
	if 0 <= Y {
		goto L
	}
	l = g
	n = 37
	goto I
J:
	bk = m.Env.PyObject_SetAttr(m, b, W, g)
	a = m.M
	Y = bk
	goto K
L:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto j
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	bl = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[157])))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(bm)+76))
	if ac == 0 {
		goto M
	}
	bn = m.G5
	bo = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, b, ab, bn)
	a = m.M
	ad = bo
N:
	if 0 <= ad {
		goto O
	}
	d = 38
	goto a
M:
	bp = m.G5
	bq = m.Env.PyObject_SetAttr(m, b, ab, bp)
	a = m.M
	ad = bq
	goto N
O:
	br = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[158])))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bs)+76))
	if af == 0 {
		goto P
	}
	bt = m.G5
	bu = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, b, ae, bt)
	a = m.M
	ag = bu
Q:
	if 0 <= ag {
		goto R
	}
	d = 39
	goto a
P:
	bv = m.G5
	bw = m.Env.PyObject_SetAttr(m, b, ae, bv)
	a = m.M
	ag = bw
	goto Q
R:
	bx = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[159])))
	by = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(by)+76))
	if ai == 0 {
		goto S
	}
	bz = m.G30
	bA = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, b, ah, bz)
	a = m.M
	aj = bA
T:
	if 0 <= aj {
		goto U
	}
	d = 40
	goto a
S:
	bB = m.G30
	bC = m.Env.PyObject_SetAttr(m, b, ah, bB)
	a = m.M
	aj = bC
	goto T
U:
	ak = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < al {
		h = ak
		goto h
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = al + 1
	h = am
	goto h
}
func Fn11897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, aA, b, aB, v, w, C, x, aC, aD, h, k, aE, aF, aG, l int32
	var D, c, aH, E, aI, F, aJ, n, aK, aL, aM, G, H, aN, i, aO int32
	var aP, I, J, K, aQ, L, aR, N, aS, aT, d, O, aU, aV, P, y int32
	var aW, Q, R, aX, aY, aZ, a0, a1, a2, a3, a4, S, T, a5, e, U int32
	var V, a6, W, a7, X, a8, a9, Y, Z, aa, ba, ab, bb, ac, bc, bd int32
	var f, be, ad, ae, bf, bg, bh, bi, af, o, ag, ah, bj, ai, bk, aj int32
	var bl, bm, bn, bo, ak, bp, al, bq, am, br, bs, z, p, q, an, ao int32
	var r, s, ap, aq, ar, as, g, at, A, au, t, u, av, aw, ax, j int32
	var bt, bu, bv, ay, az int64
	var bw, bx float64
	_, _ = aG, aM
	B = 0
	aA = m.G0
	b = aA - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	aB = m.G1
	bt = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	if l3 == B {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto b
	}
	if v == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 55536
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 122975
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, n+122397, b)
	a = m.M
b:
	ax = m.G1
	Fn11698(m, ax+55517, 242, ax+1643)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
j:
	if i != 0 {
		goto r
	}
	g = 250
a:
	at = m.G1
	Fn11698(m, at+55517, g, at+1643)
	a = m.M
	A = 0
	au = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if au == A {
		j = A
		goto d
	}
	t = au
	u = A
s:
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		j = u
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	if aw != 0 {
		j = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	j = u
	goto d
t:
	aN = m.Env.PyObject_GetAttr(m, c, E)
	a = m.M
	i = aN
	goto j
u:
	if h == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
e:
	aH = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[161])))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = *(*int32)(unsafe.Add(a, uint32(aI)+72))
	if F == 0 {
		goto t
	}
	aJ = m.T0[F].(func(*base.Module, int32, int32) int32)(m, c, E)
	a = m.M
	i = aJ
	goto j
h:
	if l2 != 1 {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < D {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = D + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	c = l
	goto e
i:
	x = 0
	aC = m.G1
	aD = Fn11866(m, l3, l1+l2<<2, b+64, x, b+76, l2, v, aC+55536, x)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aD < x {
		goto u
	}
	if l2 != 0 {
		c = h
		goto e
	}
	if h != 0 {
		c = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 55536
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 122975
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, k+122397, b+32)
	a = m.M
	goto b
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < C {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = C + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto i
r:
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[162])))
	I = Fn11898(m, i, aP)
	a = m.M
	if 0 <= I {
		goto x
	}
	r = 250
	s = i
y:
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		g = r
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		g = r
		goto a
	}
	ar = r
	as = s
z:
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	g = ar
	goto a
x:
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto k
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if I == 0 {
		goto f
	}
	aQ = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[161])))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aR)+72))
	if N == 0 {
		goto A
	}
	aS = m.T0[N].(func(*base.Module, int32, int32) int32)(m, c, L)
	a = m.M
	d = aS
B:
	if d != 0 {
		goto C
	}
	g = 251
	goto a
l:
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		g = p
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ao
	if ao != 0 {
		g = p
		goto a
	}
	ar = p
	as = q
	goto z
f:
	bp = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[161])))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	if am == 0 {
		goto D
	}
	br = m.T0[am].(func(*base.Module, int32, int32) int32)(m, c, al)
	a = m.M
	z = br
E:
	if z != 0 {
		t = c
		u = z
		goto s
	}
	g = 254
	goto a
A:
	aT = m.Env.PyObject_GetAttr(m, c, L)
	a = m.M
	d = aT
	goto B
C:
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = m.G36
	aV = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[163])))
	if O != aU {
		goto F
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if y&1 == 0 {
		goto G
	}
	aW = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	e = aW
c:
	if e != 0 {
		goto H
	}
	r = 251
	s = d
	goto y
I:
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Q != 0 {
		goto J
	}
	T = S
K:
	a5 = m.Env.PyLong_FromLong(m, T+-1)
	a = m.M
	e = a5
	goto c
F:
	a2 = m.G35
	if O != a2 {
		goto L
	}
	bw = *(*float64)(unsafe.Add(a, uint32(d)+8))
	a3 = m.Env.PyFloat_FromDouble(m, base.F64_add(bw, float64(-1)))
	a = m.M
	e = a3
	goto c
G:
	Q = y & 2
	R = int32(uint32(y) >> 3)
	if R == 1 {
		goto I
	}
	if R != 2 {
		goto M
	}
	bu = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	bv = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	ay = bu<<30 | bv
	if Q != 0 {
		goto N
	}
	az = ay
O:
	aX = m.Env.PyLong_FromLongLong(m, az+-1)
	a = m.M
	e = aX
	goto c
M:
	aY = m.G36
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+48))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	a1 = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, d, P)
	a = m.M
	e = a1
	goto c
N:
	az = 0 - ay
	goto O
L:
	a4 = m.Env.PyNumber_InPlaceSubtract(m, d, P)
	a = m.M
	e = a4
	goto c
J:
	T = 0 - S
	goto K
H:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		goto m
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	a6 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[161])))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(a7)+76))
	if X == 0 {
		goto P
	}
	a8 = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, c, W, e)
	a = m.M
	Y = a8
Q:
	if 0 <= Y {
		goto R
	}
	p = 251
	q = e
	goto l
P:
	a9 = m.Env.PyObject_SetAttr(m, c, W, e)
	a = m.M
	Y = a9
	goto Q
R:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto n
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	ba = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[161])))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if ac == 0 {
		goto S
	}
	bc = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, c, ab)
	a = m.M
	f = bc
T:
	if f != 0 {
		goto U
	}
	g = 252
	goto a
S:
	bd = m.Env.PyObject_GetAttr(m, c, ab)
	a = m.M
	f = bd
	goto T
U:
	be = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[162])))
	if f != ad {
		goto V
	}
	o = 1
g:
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		goto o
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if o == 0 {
		goto f
	}
	bj = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[164])))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bk)+76))
	if aj == 0 {
		goto W
	}
	bl = m.G30
	bm = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, c, ai, bl)
	a = m.M
	ak = bm
X:
	if 0 <= ak {
		goto f
	}
	g = 253
	goto a
V:
	ae = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bf = m.G36
	if ae == bf {
		bg = *(*int32)(unsafe.Add(a, uint32(f)+8))
		o = bg & 1
		goto g
	}
	bh = m.G35
	if ae == bh {
		bx = *(*float64)(unsafe.Add(a, uint32(f)+8))
		o = base.F64_eq(bx, float64(0))
		goto g
	}
	bi = m.Env.PyObject_RichCompare(m, f, ad, int32(2))
	a = m.M
	af = Fn11885(m, bi)
	a = m.M
	if 0 <= af {
		o = af
		goto g
	}
	p = 252
	q = f
	goto l
W:
	bn = m.G30
	bo = m.Env.PyObject_SetAttr(m, c, ai, bn)
	a = m.M
	ak = bo
	goto X
D:
	bs = m.Env.PyObject_GetAttr(m, c, al)
	a = m.M
	z = bs
	goto E
}
func Fn11907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, aH, b, e, aI, y, z, H, aJ, aK, g, s, aL, aM, aN, t int32
	var I, A, J, aO, B, aP, l, K, u, aQ, aR, aS, L, N, O, aT int32
	var aU, aV, P, d, aW, Q, aX, R, aY, aZ, f, v, S, a0, a1, C int32
	var D, T, U, V, W, X, i, n, Y, E, h, Z, aa, ab, ac, a2 int32
	var ad, a3, ae, a4, a5, c, o, a6, a7, F, G, af, ag, ah, ai, p int32
	var j, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax int32
	var w, ay, az, k, x, aA, aB, aC, aD, aE, aF, aG, q int32
	var a8 int64
	_, _ = aN, aS
	r = 0
	aH = m.G0
	b = aH - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == r {
		q = r
		goto c
	}
	aI = m.G1
	a8 = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a8
	if l3 == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto a
	}
	if y == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 57720
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 122975
	aQ = m.G10
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, u+122397, b)
	a = m.M
a:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto m
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	aG = m.G1
	Fn11698(m, aG+57580, 398, aG+1643)
	a = m.M
	q = r
c:
	m.G0 = b + 64
	return q
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if x == 0 {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aA {
		goto e
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aB
	if aB != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
e:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		q = k
		goto c
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		q = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	q = k
	goto c
n:
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ay {
		k = w
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = az
	if az != 0 {
		k = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = w
	goto d
b:
	ax = m.G1
	Fn11698(m, ax+57580, 404, ax+1643)
	a = m.M
	w = 0
	goto n
o:
	k = 0
	goto d
f:
	aw = m.G1
	Fn11698(m, aw+57580, 403, aw+1643)
	a = m.M
	goto o
g:
	aW = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[168])))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if R == 0 {
		goto y
	}
	aY = m.T0[R].(func(*base.Module, int32, int32) int32)(m, d, Q)
	a = m.M
	f = aY
z:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto A
	}
	if 1073741823 < v {
		goto p
	}
	S = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a1 = m.G43
	if a0 == a1 {
		goto B
	}
	X = b + 60
	i = 0
	n = f
	Y = -2147483648
C:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	h = Fn11686(m, n, X, Y, E)
	a = m.M
	if i == E {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Z {
		goto h
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	if aa != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ab {
		goto q
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ac
	if ac != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	if h == 0 {
		goto f
	}
	a2 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[169])))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(a3)+72))
	if ae == 0 {
		goto D
	}
	a4 = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, h, ad)
	a = m.M
	c = a4
E:
	if c == 0 {
		goto b
	}
	o = m.Env.PyDict_Copy(m, e)
	a = m.M
	if o == 0 {
		goto F
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = m.G43
	if a6 == a7 {
		goto G
	}
	p = c
	j = 0
	aj = b + 60
	ak = -2147483647
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	al = m.Env.PyObject_VectorcallDict(m, p, aj, ak, o)
	a = m.M
	if j == 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto r
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aq {
		goto s
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ar
	if ar != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	if al != 0 {
		w = al
		goto n
	}
	goto b
I:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto J
	}
	aT = m.G11
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, O, aU)
	a = m.M
	if aV == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
J:
	P = Fn11701(m, B)
	a = m.M
	if P == 0 {
		goto f
	}
	d = P
	goto g
K:
	if g == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
j:
	J = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[166])))
	B = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[167])))
	aP = *(*int32)(unsafe.Add(a, uint32(B)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aO, B, aP)
	a = m.M
	if l == 0 {
		goto I
	}
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < K {
		d = l
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = K + 1
	d = l
	goto g
k:
	if l2 != 1 {
		goto x
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	A = t
	goto j
l:
	aJ = m.G1
	aK = Fn11866(m, l3, l1+l2<<2, b+56, e, b+52, l2, y, aJ+57720, 1)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aK < 0 {
		goto K
	}
	if l2 != 0 {
		A = g
		goto j
	}
	if g != 0 {
		A = g
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 57720
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 122975
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, s+122397, b+32)
	a = m.M
	goto a
w:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < H {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = H + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	goto l
y:
	aZ = m.Env.PyObject_GetAttr(m, d, Q)
	a = m.M
	f = aZ
	goto z
A:
	if 1073741823 < v {
		goto t
	}
	au = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	av = m.G1
	Fn11698(m, av+57580, 403, av+1643)
	a = m.M
	goto o
B:
	C = *(*int32)(unsafe.Add(a, uint32(f)+8))
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
N:
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
O:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto u
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	X = b + 56
	i = D
	n = C
	Y = 1
	goto C
D:
	a5 = m.Env.PyObject_GetAttr(m, h, ad)
	a = m.M
	c = a5
	goto E
F:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto b
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
G:
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < af {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = af + 1
P:
	ag = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ag + 1
Q:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto v
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	p = F
	j = G
	aj = b + 56
	ak = 2
	goto H
}
func Fn12188(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, b, H, aH, q, I, y, J, z, K, aI, aJ, A, L, B, N int32
	var r, aK, aL, aM, aN, aO, O, C, D, P, aP, Q, R, E, g, h int32
	var aQ, aR, aS, aT, S, T, U, c, aU, F, aV, l, V, W, aW, aX int32
	var aY, X, d, aZ, Y, a0, Z, a1, a2, e, s, aa, a3, ab, a4, ac int32
	var a5, a6, ad, t, ae, a7, af, a8, ag, a9, ba, bb, bc, ah, bd, ai int32
	var be, aj, bf, bg, bh, bi, ak, bj, al, bk, am, bl, bm, an, ao, ap int32
	var aq, ar, as, at, au, bn, i, av, G, n, aw, j, k, ax, ay, f int32
	var u, az, aA, o, v, bo, bp, bq, w, aB, aC, x, aD, aE, aF, p int32
	var br int64
	_, _ = aM, bq
	aG = m.G0
	b = aG - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	br = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = br
	if l3 == 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
		goto k
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
	case 1:
		goto l
	case 2:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 30144
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, r+122397, b)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		goto h
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aE
	if aE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	aF = m.G1
	Fn12095(m, aF+98516, 32, aF+798)
	a = m.M
	p = 0
e:
	m.G0 = b + 80
	return p
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto d
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 30144
	bo = m.G10
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, v+122397, b+32)
	a = m.M
	goto c
u:
	o = g + 2
	goto a
v:
	o = g + 3
	goto a
f:
	T = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aU = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[172])))
	F = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[173])))
	aV = *(*int32)(unsafe.Add(a, uint32(F)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aU, F, aV)
	a = m.M
	if l == 0 {
		goto w
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		d = l
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = V + 1
	d = l
m:
	aZ = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[174])))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if Z == 0 {
		goto x
	}
	a1 = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, d, Y)
	a = m.M
	e = a1
y:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto z
	}
	if 1073741823 < s {
		goto n
	}
	aa = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	a3 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[175])))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(a4)+76))
	if ac == 0 {
		goto A
	}
	a5 = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, c, ab, e)
	a = m.M
	ad = a5
B:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if ad < 0 {
		goto C
	}
	if 1073741823 < t {
		goto o
	}
	ae = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	a7 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[176])))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(a8)+76))
	if ag == 0 {
		goto D
	}
	a9 = m.G5
	ba = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, c, af, a9)
	a = m.M
	ah = ba
E:
	if 0 <= ah {
		goto F
	}
	n = 41
g:
	aw = m.G1
	Fn12095(m, aw+98516, n, aw+798)
	a = m.M
	j = 0
	k = c
i:
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ax {
		f = j
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ay
	if ay != 0 {
		f = j
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	f = j
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		p = f
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < az {
		p = f
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aA
	if aA != 0 {
		p = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	p = f
	goto e
p:
	O = (2 - l2) & 3
	if O == 0 {
		E = l2
		goto G
	}
	C = l2
	D = b + 72 + l2<<2
	P = O
H:
	aP = *(*int32)(unsafe.Add(a, uint32(D)))
	if aP == 0 {
		o = C
		goto a
	}
	Q = C + 1
	R = P + -1
	if R != 0 {
		C = Q
		D = D + 4
		P = R
		goto H
	}
	E = Q
G:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = E
	h = b + 72 + E<<2
I:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if aQ == 0 {
		o = g
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aR != 0 {
		goto J
	}
	o = g + 1
	goto a
r:
	aN = m.G1
	aO = Fn12189(m, l3, I, b+56, b+72, l2, q, aN+102489)
	a = m.M
	if aO < 0 {
		goto c
	}
	goto p
k:
	if l2 != 2 {
		goto t
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto f
l:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	aI = m.G1
	aJ = Fn12189(m, l3, I, b+56, b+72, l2, q, aI+102489)
	a = m.M
	if aJ < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto l
J:
	aS = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aS == 0 {
		goto u
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aT == 0 {
		goto v
	}
	S = g + 4
	if S != 2 {
		g = S
		h = h + 16
		goto I
	}
	goto f
b:
	av = m.G1
	Fn12095(m, av+98516, 39, av+798)
	a = m.M
	G = 0
	if i == G {
		f = G
		goto j
	}
	j = G
	k = i
	goto i
w:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto O
	}
	aW = m.G11
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, W, aX)
	a = m.M
	if aY == 0 {
		i = c
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	X = Fn12098(m, F)
	a = m.M
	if X == 0 {
		i = c
		goto b
	}
	d = X
	goto m
x:
	a2 = m.Env.PyObject_GetAttr(m, d, Y)
	a = m.M
	e = a2
	goto y
q:
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(b)+72))
	i = bn
	goto b
C:
	as = 39
	if 1073741823 < t {
		n = as
		goto g
	}
	at = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		n = as
		goto g
	}
	au = e
	goto q
z:
	if 1073741823 < s {
		i = c
		goto b
	}
	ar = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar == 0 {
		au = d
		goto q
	}
	i = c
	goto b
A:
	a6 = m.Env.PyObject_SetAttr(m, c, ab, e)
	a = m.M
	ad = a6
	goto B
D:
	bb = m.G5
	bc = m.Env.PyObject_SetAttr(m, c, af, bb)
	a = m.M
	ah = bc
	goto E
F:
	bd = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[177])))
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(be)+76))
	if aj == 0 {
		goto P
	}
	bf = m.G5
	bg = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, c, ai, bf)
	a = m.M
	ak = bg
Q:
	if 0 <= ak {
		goto R
	}
	n = 42
	goto g
P:
	bh = m.G5
	bi = m.Env.PyObject_SetAttr(m, c, ai, bh)
	a = m.M
	ak = bi
	goto Q
R:
	bj = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[178])))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bk)+76))
	if am == 0 {
		goto S
	}
	bl = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, c, al, U)
	a = m.M
	an = bl
T:
	if 0 <= an {
		goto U
	}
	n = 43
	goto g
S:
	bm = m.Env.PyObject_SetAttr(m, c, al, U)
	a = m.M
	an = bm
	goto T
U:
	ao = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		j = ao
		k = c
		goto i
	}
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap + 1
	j = aq
	k = c
	goto i
}
func Fn12339(m *base.Module) int32 {
	a := m.M
	var Y, b, z, c, g, Z, aa, ab, ac, ad, ae, A, k, af, ag, ah int32
	var ai, aj, B, l, ak, al, am, an, ao, C, n, ap, aq, ar, as, at int32
	var D, d, au, av, aw, ax, ay, az, aA, aB, E, o, aC, aD, aE, aF int32
	var aG, F, p, aH, aI, aJ, aK, aL, G, q, aM, aN, aO, aP, aQ, H int32
	var r, aR, aS, aT, aU, aV, I, h, aW, aX, aY, aZ, a0, a1, J, e int32
	var a2, a3, a4, a5, a6, a7, a8, K, f, a9, ba, bb, bc, bd, be, bf int32
	var L, s, bg, bh, bi, bj, bk, N, t, bl, bm, bn, bo, bp, O, u int32
	var bq, br, bs, bt, bu, P, i, bv, bw, bx, by, bz, bA, Q, v, bB int32
	var bC, bD, bE, bF, R, j, bG, bH, bI, bJ, bK, bL, S, T, U, x int32
	var V, y, W, X, w int32
	Y = m.G0
	b = Y - 96
	m.G0 = b
	z = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		w = z
		goto b
	}
	g = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[182])))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[183])))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[184])))
	A = Fn12347(m, b+76, b+80, ac, ad, ae, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[185]))) = A
	if A == 0 {
		goto a
	}
	k = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[182])))
	ai = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[187])))
	aj = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[188])))
	B = Fn12347(m, b+72, b+80, ah, ai, aj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[189]))) = B
	if B == 0 {
		goto a
	}
	l = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al
	am = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[182])))
	an = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[191])))
	ao = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[188])))
	C = Fn12347(m, b+68, b+80, am, an, ao, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[192]))) = C
	if C == 0 {
		goto a
	}
	n = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[182])))
	as = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[194])))
	at = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[188])))
	D = Fn12347(m, b+64, b+80, ar, as, at, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[195]))) = D
	if D == 0 {
		goto a
	}
	d = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = au
	av = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[182])))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[200])))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[201])))
	E = Fn12347(m, b+60, b+80, az, aA, aB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[202]))) = E
	if E == 0 {
		goto a
	}
	o = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[182])))
	aF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[204])))
	aG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[205])))
	F = Fn12347(m, b+56, b+80, aE, aF, aG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[206]))) = F
	if F == 0 {
		goto a
	}
	p = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[182])))
	aK = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[208])))
	aL = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[209])))
	G = Fn12347(m, b+52, b+80, aJ, aK, aL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[210]))) = G
	if G == 0 {
		goto a
	}
	q = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[182])))
	aP = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[212])))
	aQ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[213])))
	H = Fn12347(m, b+48, b+80, aO, aP, aQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[214]))) = H
	if H == 0 {
		goto a
	}
	r = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[182])))
	aU = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[216])))
	aV = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[217])))
	I = Fn12347(m, b+44, b+80, aT, aU, aV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[218]))) = I
	if I == 0 {
		goto a
	}
	h = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[182])))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[221])))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[222])))
	J = Fn12347(m, b+40, b+80, aZ, a0, a1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[223]))) = J
	if J == 0 {
		goto a
	}
	e = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[182])))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[227])))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[228])))
	K = Fn12347(m, b+36, b+80, a6, a7, a8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[229]))) = K
	if K == 0 {
		goto a
	}
	f = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[182])))
	be = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[231])))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[232])))
	L = Fn12347(m, b+32, b+80, bd, be, bf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[233]))) = L
	if L == 0 {
		goto a
	}
	s = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[182])))
	bj = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[235])))
	bk = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[236])))
	N = Fn12347(m, b+28, b+80, bi, bj, bk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[237]))) = N
	if N == 0 {
		goto a
	}
	t = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[182])))
	bo = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[239])))
	bp = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[236])))
	O = Fn12347(m, b+24, b+80, bn, bo, bp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[240]))) = O
	if O == 0 {
		goto a
	}
	u = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[182])))
	bt = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[242])))
	bu = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[243])))
	P = Fn12347(m, b+20, b+80, bs, bt, bu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[244]))) = P
	if P == 0 {
		goto a
	}
	i = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[182])))
	bz = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[247])))
	bA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[248])))
	Q = Fn12347(m, b+16, b+80, by, bz, bA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[249]))) = Q
	if Q == 0 {
		goto a
	}
	v = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[182])))
	bE = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[251])))
	bF = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[252])))
	R = Fn12347(m, b+12, b+80, bD, bE, bF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[253]))) = R
	if R == 0 {
		goto a
	}
	j = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[182])))
	bK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[256])))
	bL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[257])))
	S = Fn12347(m, b+8, b+80, bJ, bK, bL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[258]))) = S
	if S == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		w = 0
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	x = 0
	if U == x {
		X = x
		goto c
	}
	w = x
b:
	m.G0 = b + 96
	return w
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	w = X
	goto b
a:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		w = z
		goto b
	}
	y = -1
	W = V + y
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		w = y
		goto b
	}
	X = y
	goto c
}
func Fn12700(m *base.Module) int32 {
	a := m.M
	var an, b, w, ao, x, y, d, ap, aq, ar, as, z, i, at, au, av int32
	var A, c, aw, ax, ay, az, aA, B, e, aB, aC, aD, aE, C, D, aF int32
	var E, j, aG, aH, aI, F, p, aJ, aK, G, q, aL, aM, H, k, aN int32
	var aO, aP, I, l, aQ, aR, aS, J, f, aT, aU, aV, aW, K, r, aX int32
	var aY, L, N, aZ, O, P, a0, Q, g, a1, a2, a3, a4, R, h, a5 int32
	var a6, a7, a8, S, s, a9, ba, T, t, bb, bc, U, n, bd, be, bf int32
	var V, o, bg, bh, bi, W, X, bj, Y, Z, bk, aa, ab, u, bl, ac int32
	var bm, bn, ad, ae, af, ag, bo, ah, ai, aj, v, bp, bq, ak, br, bs int32
	var al, am int32
	var bt, bu, bv int64
	an = m.G0
	b = an - 32
	m.G0 = b
	w = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[259])))
	x = m.G5
	y = m.Env.PySlice_New(m, x, ao, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[260]))) = y
	if y == 0 {
		goto a
	}
	d = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = as
	z = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[265]))) = z
	if z == 0 {
		goto a
	}
	i = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	au = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au
	av = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = av
	A = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[266]))) = A
	if A == 0 {
		goto a
	}
	c = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aA
	B = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[270]))) = B
	if B == 0 {
		goto a
	}
	e = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aE
	C = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[271]))) = C
	if C == 0 {
		goto a
	}
	D = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	E = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[273]))) = E
	if E == 0 {
		goto a
	}
	j = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aI
	F = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[274]))) = F
	if F == 0 {
		goto a
	}
	p = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aK
	G = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[275]))) = G
	if G == 0 {
		goto a
	}
	q = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aM
	H = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[276]))) = H
	if H == 0 {
		goto a
	}
	k = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aP
	I = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[277]))) = I
	if I == 0 {
		goto a
	}
	l = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aS
	J = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[278]))) = J
	if J == 0 {
		goto a
	}
	f = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aW
	K = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[279]))) = K
	if K == 0 {
		goto a
	}
	r = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY
	L = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[282]))) = L
	if L == 0 {
		goto a
	}
	N = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ
	O = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[284]))) = O
	if O == 0 {
		goto a
	}
	P = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a0
	Q = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[285]))) = Q
	if Q == 0 {
		goto a
	}
	g = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a4
	R = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[289]))) = R
	if R == 0 {
		goto a
	}
	h = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a8
	S = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[290]))) = S
	if S == 0 {
		goto a
	}
	s = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ba
	T = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[291]))) = T
	if T == 0 {
		goto a
	}
	t = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bc
	U = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[292]))) = U
	if U == 0 {
		goto a
	}
	n = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bd
	be = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bf
	V = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[293]))) = V
	if V == 0 {
		goto a
	}
	o = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bi
	W = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[294]))) = W
	if W == 0 {
		goto a
	}
	X = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bj
	Y = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[295]))) = Y
	if Y == 0 {
		goto a
	}
	Z = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[296])))
	aa = m.G5
	ab = m.Env.PySlice_New(m, bk, aa, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[297]))) = ab
	if ab == 0 {
		goto a
	}
	u = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bl
	bt = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bt
	ac = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[300]))) = ac
	if ac == 0 {
		goto a
	}
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = bm
	bn = m.G1
	ad = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[301]))) = ad
	if ad == 0 {
		goto a
	}
	ae = m.G1
	bu = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[302])))
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_rotl(bu, int64(32))
	af = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[303]))) = af
	if af == 0 {
		goto a
	}
	ag = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bo
	ah = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[305]))) = ah
	if ah == 0 {
		goto a
	}
	ai = m.G1
	bv = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[306])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bv
	aj = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[307]))) = aj
	if aj == 0 {
		goto a
	}
	v = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bq
	ak = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[309]))) = ak
	if ak == 0 {
		goto a
	}
	br = m.G30
	*(*int32)(unsafe.Add(a, uint32(b))) = br
	bs = m.G1
	al = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[310]))) = al
	if al != 0 {
		am = 0
		goto b
	}
a:
	am = -1
b:
	m.G0 = b + 32
	return am
}
func Fn12786(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aJ, b, L, A, B, N, aK, aL, O, aM, P, aN, Q, C, R int32
	var aO, n, S, D, aP, o, aQ, aR, aS, p, T, U, E, V, aT, W int32
	var aU, aV, aW, q, X, aX, F, G, Y, aY, aZ, H, a0, h, Z, r int32
	var a1, a2, a3, s, aa, ab, t, ac, ad, ae, af, a4, a5, a6, ag, d int32
	var a7, ah, a8, ai, a9, ba, f, u, aj, bb, bc, i, j, ak, al, I int32
	var J, am, an, c, e, v, w, bd, g, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, k, x, aD, aE, y, aF, aG, z int32
	var aH, aI, l int32
	var be, bf int64
	_, _ = aS, a3
	K = 0
	aJ = m.G0
	b = aJ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	L = m.G1
	be = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[311])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bf
	if l3 == K {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto d
	}
	if A == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 82369
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 122975
	a1 = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, r+122397, b)
	a = m.M
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if s == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aa {
		goto e
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ab
	if ab != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ac {
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ad
	if ad != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	ae = m.G1
	Fn12714(m, ae+82362, 231, ae+2921)
	a = m.M
	l = 0
c:
	m.G0 = b + 96
	return l
p:
	x = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if x == 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		goto g
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aE
	if aE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if y == 0 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aF {
		goto h
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aG
	if aG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		l = k
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aH {
		l = k
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aI
	if aI != 0 {
		l = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	l = k
	goto c
a:
	aC = m.G1
	Fn12714(m, aC+82362, 232, aC+2921)
	a = m.M
	k = 0
	goto p
i:
	a7 = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[316])))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if ai == 0 {
		goto w
	}
	a9 = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, d, ah)
	a = m.M
	f = a9
x:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto y
	}
	if 1073741823 < u {
		goto q
	}
	aj = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	bb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bc = m.G43
	if bb == bc {
		goto z
	}
	c = 0
	e = f
	v = b + 80 | 4
	w = -2147483647
j:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bd = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[276])))
	if g == 0 {
		goto A
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ao + 1
B:
	ap = m.Env.PyObject_Vectorcall(m, e, v, w, g)
	a = m.M
	if c == 0 {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto k
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto s
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	if ap == 0 {
		goto a
	}
	k = ap
	goto p
C:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto D
	}
	a4 = m.G11
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_GivenExceptionMatches(m, af, a5)
	a = m.M
	if a6 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	ag = Fn12720(m, H)
	a = m.M
	if ag == 0 {
		goto a
	}
	d = ag
	goto i
l:
	Y = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aZ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[314])))
	H = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[315])))
	a0 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, aZ, H, a0)
	a = m.M
	if h == 0 {
		goto C
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		d = h
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Z + 1
	d = h
	goto i
n:
	if l2 != 1 {
		goto v
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	aT = m.G31
	W = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < W {
		goto F
	}
	aU = m.G31
	*(*int32)(unsafe.Add(a, uint32(aU))) = W + 1
F:
	aV = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aV
	aW = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[313])))
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < X {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = X + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	aX = m.G31
	F = q
	G = aX
	goto l
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if p == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < T {
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = U
	if U != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
o:
	aK = m.G1
	aL = Fn12760(m, l3, l1+l2<<2, b+80, b+64, l2, A, aK+82369)
	a = m.M
	if aL < 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if O != 0 {
		C = O
		goto H
	}
	aM = m.G31
	P = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < P {
		goto I
	}
	aN = m.G31
	*(*int32)(unsafe.Add(a, uint32(aN))) = P + 1
I:
	Q = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	C = Q
H:
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if R != 0 {
		D = R
		goto J
	}
	aO = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[313])))
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	D = n
J:
	if l2 != 0 {
		F = D
		G = C
		goto l
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aP != 0 {
		F = D
		G = C
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 82369
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 122975
	aQ = m.G10
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, o+122397, b+32)
	a = m.M
	goto d
u:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	goto o
w:
	ba = m.Env.PyObject_GetAttr(m, d, ah)
	a = m.M
	f = ba
	goto x
t:
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	goto a
y:
	if 1073741823 < u {
		goto a
	}
	aA = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto a
	}
	aB = d
	goto t
z:
	i = *(*int32)(unsafe.Add(a, uint32(f)+8))
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ak + 1
M:
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = al + 1
N:
	I = 2
	J = b + 80
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		c = j
		e = i
		v = J
		w = I
		goto j
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		c = j
		e = i
		v = J
		w = I
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = j
	e = i
	v = J
	w = I
	goto j
A:
	if c == 0 {
		goto m
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto m
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az == 0 {
		aB = e
		goto t
	}
	goto a
	goto a
}
func Fn12797(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aK, b, L, A, B, N, aL, aM, O, aN, n, P, C, Q, aO int32
	var R, aP, S, D, aQ, o, aR, aS, aT, p, T, U, E, V, aU, q int32
	var W, aV, X, aW, Y, F, G, Z, aX, aY, H, aZ, h, aa, r, a0 int32
	var a1, a2, s, ab, ac, t, ad, ae, af, ag, a3, a4, a5, ah, d, a6 int32
	var ai, a7, aj, a8, a9, f, u, ak, ba, bb, i, j, al, am, I, J int32
	var an, ao, c, e, v, w, bc, g, ap, aq, ar, as, at, au, av, aw int32
	var ax, ay, az, aA, aB, aC, aD, k, x, aE, aF, y, aG, aH, z, aI int32
	var aJ, l int32
	var bd, be int64
	_, _ = aT, a2
	K = 0
	aK = m.G0
	b = aK - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	L = m.G1
	bd = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[318])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = be
	if l3 == K {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto d
	}
	if A == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 82454
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 122975
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, r+122397, b)
	a = m.M
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if s == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ab {
		goto e
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ac
	if ac != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ad {
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ae
	if ae != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	af = m.G1
	Fn12714(m, af+82447, 374, af+2921)
	a = m.M
	l = 0
c:
	m.G0 = b + 96
	return l
p:
	x = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if x == 0 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if y == 0 {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aG {
		goto h
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aH
	if aH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		l = k
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aI {
		l = k
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aJ
	if aJ != 0 {
		l = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	l = k
	goto c
a:
	aD = m.G1
	Fn12714(m, aD+82447, 381, aD+2921)
	a = m.M
	k = 0
	goto p
i:
	a6 = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[320])))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(a7)+72))
	if aj == 0 {
		goto w
	}
	a8 = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, d, ai)
	a = m.M
	f = a8
x:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto y
	}
	if 1073741823 < u {
		goto q
	}
	ak = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	ba = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bb = m.G43
	if ba == bb {
		goto z
	}
	c = 0
	e = f
	v = b + 80 | 4
	w = -2147483647
j:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bc = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[292])))
	if g == 0 {
		goto A
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ap + 1
B:
	aq = m.Env.PyObject_Vectorcall(m, e, v, w, g)
	a = m.M
	if c == 0 {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto k
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto r
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto s
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	if aq == 0 {
		goto a
	}
	k = aq
	goto p
C:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto D
	}
	a3 = m.G11
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_GivenExceptionMatches(m, ag, a4)
	a = m.M
	if a5 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	ah = Fn12720(m, H)
	a = m.M
	if ah == 0 {
		goto a
	}
	d = ah
	goto i
l:
	Z = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aY = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[314])))
	H = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[315])))
	aZ = *(*int32)(unsafe.Add(a, uint32(H)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, aY, H, aZ)
	a = m.M
	if h == 0 {
		goto C
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		d = h
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aa + 1
	d = h
	goto i
n:
	if l2 != 1 {
		goto v
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	aU = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[319])))
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < W {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = W + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	aV = m.G30
	X = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < X {
		goto G
	}
	aW = m.G30
	*(*int32)(unsafe.Add(a, uint32(aW))) = X + 1
G:
	Y = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	F = q
	G = Y
	goto l
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if p == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < T {
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = U
	if U != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
o:
	aL = m.G1
	aM = Fn12760(m, l3, l1+l2<<2, b+80, b+64, l2, A, aL+82454)
	a = m.M
	if aM < 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if O != 0 {
		C = O
		goto H
	}
	aN = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[319])))
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < P {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = P + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	C = n
H:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Q != 0 {
		D = Q
		goto J
	}
	aO = m.G30
	R = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < R {
		goto K
	}
	aP = m.G30
	*(*int32)(unsafe.Add(a, uint32(aP))) = R + 1
K:
	S = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	D = S
J:
	if l2 != 0 {
		F = C
		G = D
		goto l
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aQ != 0 {
		F = C
		G = D
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 82454
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 122975
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, o+122397, b+32)
	a = m.M
	goto d
u:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	goto o
w:
	a9 = m.Env.PyObject_GetAttr(m, d, ai)
	a = m.M
	f = a9
	goto x
t:
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	goto a
y:
	if 1073741823 < u {
		goto a
	}
	aB = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		goto a
	}
	aC = d
	goto t
z:
	i = *(*int32)(unsafe.Add(a, uint32(f)+8))
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < al {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = al + 1
M:
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = am + 1
N:
	I = 2
	J = b + 80
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		c = j
		e = i
		v = J
		w = I
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		c = j
		e = i
		v = J
		w = I
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = j
	e = i
	v = J
	w = I
	goto j
A:
	if c == 0 {
		goto m
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto m
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA == 0 {
		aC = e
		goto t
	}
	goto a
	goto a
}
func Fn13348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, a3, b, R, S, j, a4, H, I, T, U, V, a5, W, a6, g int32
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, w, ah, x, a7, a8, a9 int32
	var k, ba, ai, bb, aj, bc, bd, c, ak, be, bf, al, am, an, q, bg int32
	var ao, bh, J, y, z, A, ap, B, d, r, f, h, bi, bj, aq, bk int32
	var K, ar, L, as, N, at, O, au, av, bl, bm, bn, aw, ax, ay, az int32
	var aA, i, C, aB, aC, bo, aD, bp, aE, bq, br, e, aF, aG, aH, bs int32
	var bt, D, aI, P, aJ, aK, aL, aM, aN, aO, aP, Q, aQ, l, n, o int32
	var aR, aS, s, t, aT, p, u, aU, aV, E, aW, aX, aY, aZ, F, bu int32
	var bv, bw, a0, a1, a2, v int32
	var bx int64
	_, _ = a9, bw
	G = 0
	a3 = m.G0
	b = a3 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	R = 1
	if R < l2 {
		goto w
	}
	S = R
x:
	j = m.Env.PyTuple_FromArray(m, l1+4, S+-1)
	a = m.M
	if j == 0 {
		v = G
		goto b
	}
	a4 = m.G1
	bx = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bx
	if l3 == 0 {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto a
	}
	if H == 0 {
		goto m
	}
	if l2 == 0 {
		goto y
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < T {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = T + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
y:
	U = 1
	if l2 < U {
		goto A
	}
	V = U
B:
	a5 = m.G1
	W = 0
	a6 = Fn13324(m, l3, l1+l2<<2, b+56, b+52, V, H, a5+98082, W)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a6 < W {
		goto C
	}
	if 0 < l2 {
		k = g
		goto e
	}
	X = (1 - l2) & 7
	if X == 0 {
		ac = l2
		goto D
	}
	Y = l2
	Z = X
E:
	if g == 0 {
		goto n
	}
	aa = Y + 1
	ab = Z + -1
	if ab != 0 {
		Y = aa
		Z = ab
		goto E
	}
	ac = aa
D:
	if uint32(l2+6) < 7 {
		k = g
		goto e
	}
	ad = ac + -1
F:
	if g == 0 {
		goto n
	}
	ae = ad + 8
	if ae != 0 {
		ad = ae
		goto F
	}
	k = g
e:
	ba = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[322])))
	bb = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if aj == 0 {
		goto G
	}
	bc = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, k, ai)
	a = m.M
	c = bc
H:
	if c != 0 {
		goto I
	}
	s = 0
	t = 146
c:
	aT = m.G1
	Fn13203(m, aT+97322, t, aT+2479)
	a = m.M
	p = s
	u = 0
o:
	if p == 0 {
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aU {
		goto f
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aV
	if aV != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if E == 0 {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aW {
		goto g
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aX
	if aX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aY {
		v = u
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ
	if aZ != 0 {
		v = u
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	v = u
b:
	m.G0 = b + 64
	return v
w:
	S = l2
	goto x
a:
	a0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a0 {
		goto p
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a1
	if a1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	a2 = m.G1
	Fn13203(m, a2+97322, 145, a2+2479)
	a = m.M
	v = G
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 98082
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 122975
	bu = m.G10
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, F+122397, b+32)
	a = m.M
	goto a
m:
	if l2 < 1 {
		goto J
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ah {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ah + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	k = w
	goto e
A:
	V = l2
	goto B
C:
	if g == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 98082
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 122975
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, x+122397, b)
	a = m.M
	goto a
G:
	bd = m.Env.PyObject_GetAttr(m, k, ai)
	a = m.M
	c = bd
	goto H
I:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = m.G20
	if ak == be {
		goto L
	}
	bf = m.G21
	if ak != bf {
		goto M
	}
L:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if al <= 1073741823 {
		goto N
	}
	B = 0
	d = c
	r = 0
h:
	f = 0
	h = B
i:
	if r != 0 {
		goto O
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bj = m.G20
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bi != bj {
		goto P
	}
	if aq <= h {
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(bk+h<<2)))
	ar = *(*int32)(unsafe.Add(a, uint32(K)))
	if ar < 1073741824 {
		N = K
		at = ar
		goto q
	}
	O = K
r:
	i = O
	C = h + 1
Q:
	if f == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto j
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	bo = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[323])))
	bp = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if aE == 0 {
		goto R
	}
	bq = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, i, aD)
	a = m.M
	e = bq
S:
	aF = 147
	if e != 0 {
		goto T
	}
	l = i
	n = d
	o = aF
k:
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aR {
		s = l
		t = o
		goto c
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aS
	if aS != 0 {
		s = l
		t = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	s = l
	t = o
	goto c
s:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto t
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	Q = 0
	aQ = 146
	if q == Q {
		s = Q
		t = aQ
		goto c
	}
	l = Q
	n = q
	o = aQ
	goto k
u:
	if 1073741823 < J {
		B = y
		d = z
		r = A
		goto h
	}
	ap = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		B = y
		d = z
		r = A
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	B = y
	d = z
	r = A
	goto h
M:
	q = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if q == 0 {
		goto s
	}
	bg = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bg)+112))
	if ao == 0 {
		goto s
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	J = bh
	y = -1
	z = q
	A = ao
	goto u
N:
	am = al + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	an = 0
	J = am
	y = an
	z = c
	A = an
	goto u
d:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto v
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	ay = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < az {
		p = f
		u = ay
		goto o
	}
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = az + 1
	p = f
	u = aA
	goto o
O:
	au = m.T0[r].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if au != 0 {
		i = au
		C = h
		goto Q
	}
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto d
	}
	bl = m.G22
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = Fn13226(m, av, bm)
	a = m.M
	if bn != 0 {
		goto U
	}
	l = f
	n = d
	o = 146
	goto k
q:
	*(*int32)(unsafe.Add(a, uint32(N))) = at + 1
	O = N
	goto r
P:
	if aq <= h {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(d+16+h<<2)))
	as = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < as {
		O = L
		goto r
	}
	N = L
	at = as
	goto q
U:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
R:
	br = m.Env.PyObject_GetAttr(m, i, aD)
	a = m.M
	e = br
	goto S
T:
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aG + 1
V:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	D = m.Env.PyObject_VectorcallMethod(m, bt, b+56, int32(-2147483647), aH)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto l
	}
	P = aI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		aK = P
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto l
	}
	aK = aJ
W:
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if D == 0 {
		l = i
		n = d
		o = aF
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aM {
		f = i
		h = C
		goto i
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aN
	if aN != 0 {
		f = i
		h = C
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	f = i
	h = C
	goto i
}
func Fn13702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aK, b, aL, A, B, L, aM, aN, j, t, aO, aP, aQ, u, N int32
	var c, O, P, aR, C, aS, l, Q, v, aT, aU, aV, R, S, T, U int32
	var aW, aX, aY, D, aZ, E, n, V, W, a0, F, a1, o, X, Y, a2 int32
	var a3, a4, Z, g, a5, aa, a6, ab, a7, a8, G, w, ac, ad, ae, f int32
	var af, a9, H, ba, p, ag, ah, bb, bc, bd, ai, aj, ak, h, be, al int32
	var bf, am, bg, bh, i, x, an, bi, bj, I, J, ao, ap, aq, ar, q int32
	var k, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, d, e, aE int32
	var y, r, aF, aG, z, aH, aI, aJ, s int32
	var bk int64
	_, _ = aQ, aV
	K = 0
	aK = m.G0
	b = aK - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	aL = m.G1
	bk = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[325])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bk
	if l3 == K {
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
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 84561
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 122975
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, v+122397, b)
	a = m.M
b:
	aJ = m.G1
	Fn13657(m, aJ+84529, 52, aJ+1691)
	a = m.M
	s = 0
c:
	m.G0 = b + 64
	return s
k:
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aF {
		goto l
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aG
	if aG != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if z == 0 {
		s = r
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aH {
		s = r
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aI
	if aI != 0 {
		s = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	s = r
	goto c
a:
	aE = m.G1
	Fn13657(m, aE+84529, d, aE+1691)
	a = m.M
	y = e
	r = 0
	goto k
m:
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	d = aB
	e = aD
	goto a
e:
	be = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[329])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if am == 0 {
		goto A
	}
	bg = m.T0[am].(func(*base.Module, int32, int32) int32)(m, h, al)
	a = m.M
	i = bg
B:
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if i == 0 {
		goto C
	}
	if 1073741823 < x {
		goto n
	}
	an = x + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	bi = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bj = m.G43
	if bi == bj {
		goto D
	}
	q = i
	k = 0
	as = b + 60
	at = -2147483647
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	au = Fn13652(m, q, as, at)
	a = m.M
	if k == 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < av {
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aw
	if aw != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		goto o
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ay
	if ay != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	if au != 0 {
		y = f
		r = au
		goto k
	}
	d = 55
	e = f
	goto a
F:
	if w <= 1073741823 {
		goto G
	}
	d = 54
	e = c
	goto a
d:
	af = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[326])))
	H = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[328])))
	ba = *(*int32)(unsafe.Add(a, uint32(H)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, a9, H, ba)
	a = m.M
	if p == 0 {
		goto H
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		h = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ag + 1
	h = p
	goto e
g:
	W = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[326])))
	F = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[328])))
	a1 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, a0, F, a1)
	a = m.M
	if o == 0 {
		goto I
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		g = o
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = X + 1
	g = o
p:
	a5 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[327])))
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if ab == 0 {
		goto J
	}
	a7 = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, g, aa)
	a = m.M
	G = a7
K:
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if G == 0 {
		goto F
	}
	if 1073741823 < w {
		goto q
	}
	ac = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto r
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	f = G
	goto d
s:
	if 1073741823 < E {
		goto t
	}
	V = E + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	if c == n {
		goto g
	}
	f = c
	goto d
L:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto u
	}
	aW = m.G11
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, U, aX)
	a = m.M
	if aY != 0 {
		goto M
	}
	d = 53
	e = c
	goto a
N:
	T = Q + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	E = T
	n = l
	goto s
O:
	if j == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < R {
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = S
	if S != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
h:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = O + 1
P:
	P = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[326])))
	C = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[327])))
	aS = *(*int32)(unsafe.Add(a, uint32(C)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aR, C, aS)
	a = m.M
	if l == 0 {
		goto L
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if Q < 1073741824 {
		goto N
	}
	if c == l {
		goto g
	}
	f = c
	goto d
i:
	if l2 != 1 {
		goto z
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	c = u
	goto h
j:
	aM = m.G1
	aN = Fn13703(m, l3, l1+l2<<2, b+56, b+52, l2, A, aM+84561)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aN < 0 {
		goto O
	}
	if l2 != 0 {
		c = j
		goto h
	}
	if j != 0 {
		c = j
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 84561
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 122975
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, t+122397, b+32)
	a = m.M
	goto b
y:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	goto j
u:
	D = Fn13659(m, C)
	a = m.M
	if D != 0 {
		goto S
	}
	d = 53
	e = c
	goto a
M:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
S:
	aZ = *(*int32)(unsafe.Add(a, uint32(D)))
	E = aZ
	n = D
	goto s
t:
	if c != n {
		f = c
		goto d
	}
	goto g
I:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto v
	}
	a2 = m.G11
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_GivenExceptionMatches(m, Y, a3)
	a = m.M
	if a4 != 0 {
		goto T
	}
	d = 54
	e = c
	goto a
v:
	Z = Fn13659(m, F)
	a = m.M
	if Z != 0 {
		g = Z
		goto p
	}
	d = 54
	e = c
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
J:
	a8 = m.Env.PyObject_GetAttr(m, g, aa)
	a = m.M
	G = a8
	goto K
H:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto w
	}
	bb = m.G11
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_GivenExceptionMatches(m, ah, bc)
	a = m.M
	if bd != 0 {
		goto U
	}
	d = 55
	e = f
	goto a
w:
	ai = Fn13659(m, H)
	a = m.M
	if ai != 0 {
		h = ai
		goto e
	}
	d = 55
	e = f
	goto a
U:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
G:
	aj = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	ak = 54
	if aj == 0 {
		aB = ak
		aC = g
		aD = c
		goto m
	}
	d = ak
	e = c
	goto a
A:
	bh = m.Env.PyObject_GetAttr(m, h, al)
	a = m.M
	i = bh
	goto B
C:
	if x <= 1073741823 {
		goto V
	}
	d = 55
	e = f
	goto a
D:
	I = *(*int32)(unsafe.Add(a, uint32(i)+8))
	J = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ao {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ao + 1
W:
	ap = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ap {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ap + 1
X:
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		goto x
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	if ar != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	q = I
	k = J
	as = b + 56
	at = 2
	goto E
V:
	az = x + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = az
	aA = 55
	if az != 0 {
		d = aA
		e = f
		goto a
	}
	aB = aA
	aC = h
	aD = f
	goto m
}
func Fn13738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aJ, b, aK, C, D, Q, aL, aM, h, t, aN, aO, aP, u, R int32
	var i, aQ, S, E, aR, T, aS, v, aT, aU, aV, U, V, aW, c, k int32
	var F, aX, W, X, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, w int32
	var Y, a9, G, x, Z, e, ba, aa, bb, ab, bc, bd, d, ac, H, be int32
	var ad, ae, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, y, bq, I int32
	var z, af, f, J, br, bs, ag, bt, bu, K, ah, ai, aj, ak, al, am int32
	var an, L, bv, g, A, ao, ap, bw, aq, ar, as, j, N, l, n, O int32
	var at, bx, au, av, aw, by, ax, ay, az, aA, aB, aC, bz, bA, bB, aD int32
	var aE, o, p, q, aF, r, B, aG, aH, aI, s int32
	var bC int64
	_, _ = aP, aV
	P = 0
	aJ = m.G0
	b = aJ - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	aK = m.G1
	bC = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bC
	if l3 == P {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto a
	}
	if C == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 106022
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 122975
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, v+122397, b)
	a = m.M
a:
	aI = m.G1
	Fn13657(m, aI+105747, 125, aI+1691)
	a = m.M
	s = 0
b:
	m.G0 = b + 80
	return s
k:
	k = 0
	if c == k {
		o = k
		p = k
		q = k
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = m.G17
	if F != aX {
		goto v
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if W <= 1073741823 {
		goto w
	}
	e = c
e:
	ba = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[331])))
	bb = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if ab == 0 {
		goto x
	}
	bc = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, i, aa)
	a = m.M
	d = bc
y:
	if d != 0 {
		goto z
	}
	ac = 0
	o = ac
	p = ac
	q = e
c:
	Fn13634(m, o)
	a = m.M
	Fn13634(m, q)
	a = m.M
	Fn13634(m, p)
	a = m.M
	aF = m.G1
	Fn13657(m, aF+105747, 126, aF+1691)
	a = m.M
	r = k
A:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		s = r
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aG {
		s = r
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aH
	if aH != 0 {
		s = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	s = r
	goto b
B:
	aW = m.Env.PyObject_GetAttr(m, E, S)
	a = m.M
	c = aW
	goto k
C:
	if h == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
f:
	aQ = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[332])))
	E = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(E)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aR)+72))
	if T == 0 {
		goto B
	}
	aS = m.T0[T].(func(*base.Module, int32, int32) int32)(m, E, S)
	a = m.M
	c = aS
	goto k
i:
	if l2 != 1 {
		goto u
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < R {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = R + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	i = u
	goto f
j:
	aL = m.G1
	aM = Fn13703(m, l3, l1+l2<<2, b+64, b+60, l2, C, aL+106022)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aM < 0 {
		goto C
	}
	if l2 != 0 {
		i = h
		goto f
	}
	if h != 0 {
		i = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 106022
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 122975
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, t+122397, b+32)
	a = m.M
	goto a
t:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto j
l:
	if 1073741823 < G {
		e = x
		goto e
	}
	Z = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		e = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = x
	goto e
v:
	aY = m.G36
	if F != aY {
		goto F
	}
	aZ = m.G36
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+44))
	a1 = m.T0[a0].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	w = a1
m:
	if w != 0 {
		goto G
	}
	Y = 0
	o = c
	p = Y
	q = Y
	goto c
w:
	X = W + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	G = X
	x = c
	goto l
F:
	a2 = m.G35
	if F == a2 {
		a3 = m.G35
		a4 = *(*int32)(unsafe.Add(a, uint32(a3)+44))
		a5 = m.T0[a4].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		w = a5
		goto m
	}
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[333])))
	a8 = m.Env.PyObject_Format(m, c, a7)
	a = m.M
	w = a8
	goto m
G:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	G = a9
	x = w
	goto l
x:
	bd = m.Env.PyObject_GetAttr(m, i, aa)
	a = m.M
	d = bd
	goto y
z:
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	be = m.G17
	if H != be {
		goto H
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad <= 1073741823 {
		goto I
	}
	f = d
g:
	J = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ag = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	bt = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(f)+8))
	K = 2
	ah = bt + bu + K
	ai = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aj = 25
	ak = 31
	al = 7
	am = ai<<(uint(aj)%32)>>(uint(ak)%32) + int32(uint32(ai)>>(uint(K)%32))&al | (ag<<(uint(aj)%32)>>(uint(ak)%32) + int32(uint32(ag)>>(uint(K)%32))&al)
	an = 4
	if am < an {
		goto J
	}
	L = an
K:
	bv = *(*int32)(unsafe.Add(a, uint32(J+622064+L<<2)))
	g = m.Env.PyUnicode_New(m, ah, bv)
	a = m.M
	if g == 0 {
		goto d
	}
	A = L >> 1
	ao = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if ao&32 == 0 {
		goto L
	}
	if ao&64 != 0 {
		goto M
	}
	ap = 28
N:
	aq = g + ap
O:
	ar = int32(base.Ui32(int32(2147483647)) >> (uint(A) % 32))
	if ar < ah {
		goto n
	}
	as = 0
	j = as
	N = as
P:
	l = *(*int32)(unsafe.Add(a, uint32(b+64+N)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if n == 0 {
		ax = j
		goto Q
	}
	if ar-n < j {
		goto n
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if O&32 == 0 {
		goto R
	}
	if O&64 != 0 {
		goto S
	}
	at = 28
T:
	au = l + at
U:
	if int32(uint32(O)>>2)&7 != int32(1)<<(uint(A)%32) {
		goto V
	}
	av = n << (uint(A) % 32)
	if av == 0 {
		goto h
	}
	base.MemoryCopy(m, int32(int64(aq)+int64(j<<(uint(A)%32))), au, av)
h:
	ax = n + j
Q:
	ay = N + 4
	if ay != 16 {
		j = ax
		N = ay
		goto P
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto o
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto p
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	r = g
	goto A
q:
	if 1073741823 < I {
		f = z
		goto g
	}
	af = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		f = z
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = z
	goto g
H:
	bf = m.G36
	if H != bf {
		goto W
	}
	bg = m.G36
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+44))
	bi = m.T0[bh].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	y = bi
r:
	if y != 0 {
		goto X
	}
	o = d
	p = 0
	q = e
	goto c
I:
	ae = ad + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	I = ae
	z = d
	goto q
W:
	bj = m.G35
	if H == bj {
		bk = m.G35
		bl = *(*int32)(unsafe.Add(a, uint32(bk)+44))
		bm = m.T0[bl].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		y = bm
		goto r
	}
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[333])))
	bp = m.Env.PyObject_Format(m, d, bo)
	a = m.M
	y = bp
	goto r
X:
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	I = bq
	z = y
	goto q
d:
	o = 0
	p = f
	q = e
	goto c
J:
	L = am
	goto K
L:
	bw = *(*int32)(unsafe.Add(a, uint32(g)+28))
	aq = bw
	goto O
M:
	ap = 20
	goto N
s:
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto d
n:
	bz = m.G1
	bA = m.G44
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	m.Env.PyErr_SetString(m, bB, bz+62629)
	a = m.M
	goto s
R:
	bx = *(*int32)(unsafe.Add(a, uint32(l)+28))
	au = bx
	goto U
S:
	at = 20
	goto T
V:
	aw = 0
	by = m.Env.PyUnicode_CopyCharacters(m, g, j, l, aw, n)
	a = m.M
	if by < aw {
		goto s
	}
	goto h
	goto h
}
func Fn14144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, az, b, K, k, L, v, N, w, O, x, P, y, aA, aB, z int32
	var Q, A, R, B, S, l, aC, aD, aE, C, aF, aG, T, U, D, E int32
	var aH, F, G, e, f, aI, aJ, aK, aL, V, h, aM, W, aN, aO, aP int32
	var X, Y, aQ, aR, aS, aT, aU, aV, aW, H, Z, aX, aY, aZ, a0, a1 int32
	var a2, a3, c, aa, I, a4, ab, a5, a6, ac, a7, a8, a9, ba, ad, n int32
	var ae, af, ag, ah, ai, aj, ak, d, al, g, o, am, an, p, ao, ap int32
	var q, aq, ar, i, r, bb, bc, bd, s, as, at, t, au, av, u, aw int32
	var ax, ay, j int32
	var be, bf int64
	_, _, _, _, _ = aE, aP, aS, aZ, bd
	J = 0
	az = m.G0
	b = az - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	K = m.G1
	be = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[337])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bf
	if l3 == J {
		goto k
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto c
	}
	if k == 0 {
		goto k
	}
	L = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l + 37524
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l + 30144
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, l+122397, b+48)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if t == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < au {
		goto g
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = av
	if av != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if u == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto h
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	ay = m.G1
	Fn13806(m, ay+37414, 553, ay+2690)
	a = m.M
	j = 0
e:
	m.G0 = b + 144
	return j
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if s == 0 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		goto d
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	if at != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r + 37524
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r + 30144
	bb = m.G10
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, r+122397, b+80)
	a = m.M
	goto c
v:
	i = f + 2
	goto b
w:
	i = f + 3
	goto b
x:
	i = l2 + E
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aM != 0 {
		goto y
	}
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 60159
	aN = m.G15
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, W+76502, b)
	a = m.M
	d = 0
a:
	Fn13761(m, d)
	a = m.M
	al = m.G1
	Fn13806(m, al+37414, 554, al+2690)
	a = m.M
	g = 0
n:
	o = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if o == 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = an
	if an != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	p = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if p == 0 {
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ao {
		goto j
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ap
	if ap != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	q = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if q == 0 {
		j = g
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aq {
		j = g
		goto e
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ar
	if ar != 0 {
		j = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = g
	goto e
o:
	T = 3
	U = l2 & T
	if U == T {
		G = l2
		goto z
	}
	D = b + 128 + l2<<2
	E = 0
A:
	aH = *(*int32)(unsafe.Add(a, uint32(D)))
	if aH == 0 {
		goto x
	}
	F = E + 1
	if U^F != 3 {
		D = D + 4
		E = F
		goto A
	}
	G = l2 + F
z:
	if uint32(l2) < 3 {
		goto f
	}
	e = b + 128 + G<<2
	f = G
B:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if aI == 0 {
		i = f
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aJ != 0 {
		goto C
	}
	i = f + 1
	goto b
s:
	C = 0
	aF = m.G1
	aG = Fn14062(m, l3, L, b+112, C, b+128, l2, k, aF+37524, C)
	a = m.M
	if aG < C {
		goto c
	}
	goto o
k:
	if l2 != 3 {
		goto u
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = B
	goto f
l:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = x
	y = 0
	aA = m.G1
	aB = Fn14062(m, l3, L, b+112, y, b+128, l2, k, aA+37524, y)
	a = m.M
	if aB < y {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto o
m:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < O {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = w
	goto l
t:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < N {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = N + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = v
	goto m
C:
	aK = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aK == 0 {
		goto v
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aL == 0 {
		goto w
	}
	V = f + 4
	if V != 3 {
		e = e + 16
		f = V
		goto B
	}
	goto f
y:
	X = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if X == 0 {
		Y = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y + 26100
		aQ = m.G15
		aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
		aS = m.Env.PyErr_Format(m, aR, Y+76502, b+16)
		a = m.M
		d = 0
		goto a
	}
	aT = m.G5
	if X == aT {
		aU = m.G1
		aV = m.G10
		aW = *(*int32)(unsafe.Add(a, uint32(aV)))
		m.Env.PyErr_SetString(m, aW, aU+81099)
		a = m.M
		d = 0
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if H == 0 {
		Z = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z + 28765
		aX = m.G15
		aY = *(*int32)(unsafe.Add(a, uint32(aX)))
		aZ = m.Env.PyErr_Format(m, aY, Z+76502, b+32)
		a = m.M
		d = 0
		goto a
	}
	a0 = m.G5
	if H == a0 {
		a1 = m.G1
		a2 = m.G10
		a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
		m.Env.PyErr_SetString(m, a3, a1+76398)
		a = m.M
		d = 0
		goto a
	}
	c = m.Env.PyDict_Copy(m, H)
	a = m.M
	if c == 0 {
		d = 0
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)+8))
	I = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(a4)+64))
	if ab == 0 {
		goto J
	}
	a5 = m.G1
	a6 = m.Env.Py_EnterRecursiveCall(m, a5+19140)
	a = m.M
	if a6 != 0 {
		d = c
		goto a
	}
	ac = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, I, aa, c)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ac != 0 {
		n = ac
		goto p
	}
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 != 0 {
		d = c
		goto a
	}
	a8 = m.G1
	a9 = m.G12
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	m.Env.PyErr_SetString(m, ba, a8+55227)
	a = m.M
	d = c
	goto a
p:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ag {
		goto r
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ah
	if ah != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	ai = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aj {
		g = ai
		goto n
	}
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj + 1
	g = ak
	goto n
J:
	ad = m.Env.PyObject_Call(m, I, aa, c)
	a = m.M
	if ad == 0 {
		d = c
		goto a
	}
	n = ad
	goto p
}
