//go:build !arm64 && !amd64

package p109

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p108"
	"unsafe"
)

func Fn699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 85769
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 98896
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, u+98279, b)
	a = m.M
b:
	aG = m.G1
	Fn393(m, aG+85750, 1945, aG+1936)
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
	Fn393(m, aC+85750, d, aC+1936)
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
	aK = Fn529(m, l3, l1+l2<<2, b+64, B, b+60, l2, z, aJ+85769, B)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 85769
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 98896
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, s+98279, b+32)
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
	n = Fn404(m, bi, b+68, -2147483647)
	a = m.M
	if n == ao {
		d = ap
		goto a
	}
	aq = 0
	Fn406(m, n, aq, aq)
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
	Y = Fn415(m, C)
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
	o = Fn404(m, bm, b+68, -2147483647)
	a = m.M
	if o == au {
		d = av
		goto a
	}
	aw = 0
	Fn406(m, o, aw, aw)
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
func Fn700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 88703
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 98896
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, u+98279, b)
	a = m.M
b:
	aG = m.G1
	Fn393(m, aG+88684, 1960, aG+1936)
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
	Fn393(m, aC+88684, d, aC+1936)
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
	aK = Fn529(m, l3, l1+l2<<2, b+64, B, b+60, l2, z, aJ+88703, B)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 88703
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 98896
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, s+98279, b+32)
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
	n = Fn404(m, bi, b+68, -2147483647)
	a = m.M
	if n == ao {
		d = ap
		goto a
	}
	aq = 0
	Fn406(m, n, aq, aq)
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
	Y = Fn415(m, C)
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
	o = Fn404(m, bm, b+68, -2147483647)
	a = m.M
	if o == au {
		d = av
		goto a
	}
	aw = 0
	Fn406(m, o, aw, aw)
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
func Fn1124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 42404
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 24710
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, r+98279, b)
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
	Fn941(m, aG+42384, 137, aG+825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 42404
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 24710
	a6 = m.G10
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, w+98279, b+32)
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
	s = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[12])))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[13])))
	if Y < 1 {
		goto m
	}
	aV = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if aV != 40 {
		goto m
	}
	Z = m.G1
	aa = Y + -1
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[13]))) = aa
	e = *(*int32)(unsafe.Add(a, uint32(Z+779428+aa<<2)+1324))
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
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[14])))
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[15])))
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[16])))
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[17])))
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[18])))
	k = Fn1082(m, aZ, aY+432, a0, f, a1, a2, a3)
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
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[19])))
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
	aP = Fn1073(m, l3, J, b+56, b+72, l2, q, aO+42404)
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
	aK = Fn1073(m, l3, J, b+56, b+72, l2, q, aJ+42404)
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
	Fn941(m, aw+42384, 138, aw+825)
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
	Fn941(m, ap+28523, 138, ap+825)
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
func Fn1348(m *base.Module) int32 {
	a := m.M
	var am, b, u, an, v, n, ao, ap, w, e, aq, ar, as, at, x, o int32
	var au, av, y, p, aw, ax, z, f, ay, az, aA, aB, A, B, aC, C int32
	var D, aD, E, F, aE, G, i, aF, aG, aH, H, q, aI, aJ, I, j int32
	var aK, aL, aM, J, r, aN, aO, K, k, aP, aQ, aR, L, g, aS, aT int32
	var aU, aV, N, O, aW, P, h, aX, aY, aZ, a0, Q, s, a1, a2, R int32
	var S, a3, T, U, a4, V, l, a5, a6, a7, W, X, Y, Z, a8, aa int32
	var d, a9, ba, bb, bc, bd, ab, be, ac, bf, ad, ae, bg, af, c, bh int32
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, ag, ah, bs, ai, t, aj int32
	var bt, bu, ak, al int32
	var bv, bw, bx, by int64
	am = m.G0
	b = am - 64
	m.G0 = b
	u = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	v = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[21]))) = v
	if v == 0 {
		goto a
	}
	n = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	w = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[24]))) = w
	if w == 0 {
		goto a
	}
	e = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = as
	at = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = at
	x = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[28]))) = x
	if x == 0 {
		goto a
	}
	o = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	av = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av
	y = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[31]))) = y
	if y == 0 {
		goto a
	}
	p = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	z = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[34]))) = z
	if z == 0 {
		goto a
	}
	f = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	az = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aB
	A = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[37]))) = A
	if A == 0 {
		goto a
	}
	B = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	C = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[39]))) = C
	if C == 0 {
		goto a
	}
	D = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aD
	E = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[41]))) = E
	if E == 0 {
		goto a
	}
	F = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	G = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[43]))) = G
	if G == 0 {
		goto a
	}
	i = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aH
	H = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[47]))) = H
	if H == 0 {
		goto a
	}
	q = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	I = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[50]))) = I
	if I == 0 {
		goto a
	}
	j = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aM
	J = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[54]))) = J
	if J == 0 {
		goto a
	}
	r = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	K = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[57]))) = K
	if K == 0 {
		goto a
	}
	k = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aR
	L = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[59]))) = L
	if L == 0 {
		goto a
	}
	g = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aV
	N = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[63]))) = N
	if N == 0 {
		goto a
	}
	O = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aW
	P = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[65]))) = P
	if P == 0 {
		goto a
	}
	h = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a0
	Q = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[66]))) = Q
	if Q == 0 {
		goto a
	}
	s = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a2
	R = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[68]))) = R
	if R == 0 {
		goto a
	}
	S = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a3
	T = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[69]))) = T
	if T == 0 {
		goto a
	}
	U = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a4
	V = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[71]))) = V
	if V == 0 {
		goto a
	}
	l = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a7
	W = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[75]))) = W
	if W == 0 {
		goto a
	}
	X = m.G1
	bv = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bv
	Y = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[77]))) = Y
	if Y == 0 {
		goto a
	}
	Z = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a8
	aa = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[79]))) = aa
	if aa == 0 {
		goto a
	}
	d = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bd
	ab = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[81]))) = ab
	if ab == 0 {
		goto a
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = be
	ac = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bf
	ad = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[83]))) = ad
	if ad == 0 {
		goto a
	}
	ae = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bg
	af = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[84]))) = af
	if af == 0 {
		goto a
	}
	c = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bh
	bw = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = bw
	bi = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = br
	ag = m.Env.PyTuple_FromArray(m, b, int32(13))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[97]))) = ag
	if ag == 0 {
		goto a
	}
	ah = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bs
	ai = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[99]))) = ai
	if ai == 0 {
		goto a
	}
	t = m.G1
	bx = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b))) = by
	aj = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[102]))) = aj
	if aj == 0 {
		goto a
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = bt
	bu = m.G1
	ak = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[103]))) = ak
	if ak != 0 {
		al = 0
		goto b
	}
a:
	al = -1
b:
	m.G0 = b + 64
	return al
}
func Fn2313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aG = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aG
	bd = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[105])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 50907
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 24710
	aJ = m.G10
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, q+98279, b)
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
	Fn1958(m, aE+50880, 303, aE+1003)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 50907
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 24710
	ba = m.G10
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, u+98279, b+32)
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
	T = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[106])))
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
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[107])))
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
	ad = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[106])))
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
	ah = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[108])))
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
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[109])))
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
	Fn1958(m, av+50880, f, av+1003)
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
	aN = Fn2256(m, l3, I, b+56, C, b+72, l2, p, aM+50907, C)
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
	aI = Fn2256(m, l3, I, b+56, z, b+72, l2, p, aH+50907, z)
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
func Fn2346(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aF
	ba = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[113])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 7144
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 24710
	a1 = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto y
	}
	ac = e + 5792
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
	a4 = m.Env.PyErr_Format(m, a3, e+98279, b)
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
	Fn1958(m, aD+7110, 503, aD+1003)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 7144
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 24710
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, p+98279, b+32)
	a = m.M
	goto d
a:
	a5 = m.G57
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	i = 0
	Fn2007(m, a6, i, i, i)
	a = m.M
	ae = m.G1
	Fn1958(m, ae+7110, 506, ae+1003)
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
	aH = Fn2256(m, l3, l1+l2<<2, b+64, B, b+96, l2, w, aG+7144, B)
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
	ac = e + 6863
	goto z
A:
	ad = 3
	goto B
}
func Fn2384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, aH, b, aI, A, B, K, C, aJ, aK, h, s, aL, aM, aN, t int32
	var L, f, aO, N, aP, O, aQ, u, aR, aS, aT, P, Q, aU, i, R int32
	var S, aV, T, U, V, W, aW, D, aX, l, X, Y, aY, aZ, a0, Z int32
	var c, a1, aa, a2, ab, a3, a4, d, v, ac, a5, a6, E, F, ad, ae int32
	var af, ag, n, j, ah, ai, G, o, aj, ak, al, am, a7, an, a8, ao int32
	var a9, ba, g, ap, w, aq, H, bb, bc, x, bd, be, p, I, ar, as int32
	var q, at, au, av, aw, ax, ay, az, aA, k, aB, aC, y, aD, e, z int32
	var aE, aF, aG, r int32
	var bf int64
	_, _ = aN, aT
	J = 0
	aH = m.G0
	b = aH - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	aI = m.G1
	bf = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bf
	if l3 == J {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto a
	}
	if A == 0 {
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
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 74333
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 98896
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, u+98279, b)
	a = m.M
a:
	aG = m.G1
	Fn1958(m, aG+74299, 858, aG+1003)
	a = m.M
	r = 0
c:
	m.G0 = b + 64
	return r
k:
	if i != 0 {
		goto w
	}
	y = 867
f:
	aD = m.G1
	Fn1958(m, aD+74299, y, aD+1003)
	a = m.M
x:
	e = 0
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if z == 0 {
		r = e
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aE {
		r = e
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aF
	if aF != 0 {
		r = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	r = e
	goto c
y:
	aU = m.Env.PyObject_GetAttr(m, f, N)
	a = m.M
	i = aU
	goto k
z:
	if h == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
g:
	aO = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[115])))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if O == 0 {
		goto y
	}
	aQ = m.T0[O].(func(*base.Module, int32, int32) int32)(m, f, N)
	a = m.M
	i = aQ
	goto k
i:
	if l2 != 1 {
		goto v
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < L {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = L + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	f = t
	goto g
j:
	C = 0
	aJ = m.G1
	aK = Fn2256(m, l3, l1+l2<<2, b+56, C, b+52, l2, A, aJ+74333, C)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aK < C {
		goto z
	}
	if l2 != 0 {
		f = h
		goto g
	}
	if h != 0 {
		f = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 74333
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 98896
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, s+98279, b+32)
	a = m.M
	goto a
u:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	goto j
w:
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < R {
		goto l
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	if S != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	aV = m.G5
	if i != aV {
		goto C
	}
	T = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		e = T
		goto b
	}
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(V))) = U + 1
	e = V
	goto b
C:
	W = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[116])))
	D = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[117])))
	aX = *(*int32)(unsafe.Add(a, uint32(D)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aW, D, aX)
	a = m.M
	if l == 0 {
		goto D
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		c = l
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = X + 1
	c = l
m:
	a1 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[118])))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if ab == 0 {
		goto E
	}
	a3 = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, c, aa)
	a = m.M
	d = a3
F:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto G
	}
	if 1073741823 < v {
		goto n
	}
	ac = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a6 = m.G43
	if a5 == a6 {
		goto H
	}
	n = d
	j = 0
	ah = b + 60
	ai = -2147483648
I:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	o = Fn1968(m, n, ah, ai, G)
	a = m.M
	if j == G {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		goto h
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	if ak != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto o
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if o != 0 {
		goto J
	}
	y = 869
	goto f
D:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto p
	}
	aY = m.G11
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_GivenExceptionMatches(m, Y, aZ)
	a = m.M
	if a0 != 0 {
		goto K
	}
	y = 869
	goto f
p:
	Z = Fn1978(m, D)
	a = m.M
	if Z != 0 {
		c = Z
		goto m
	}
	y = 869
	goto f
K:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
E:
	a4 = m.Env.PyObject_GetAttr(m, c, aa)
	a = m.M
	d = a4
	goto F
d:
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aB {
		e = k
		goto b
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aC
	if aC != 0 {
		e = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	e = k
	goto b
G:
	if 1073741823 < v {
		goto q
	}
	az = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	aA = m.G1
	Fn1958(m, aA+74299, 869, aA+1003)
	a = m.M
	goto x
H:
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ad {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ad + 1
L:
	ae = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ae {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ae + 1
M:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto r
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	n = E
	j = F
	ah = b + 56
	ai = 1
	goto I
J:
	a7 = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[115])))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if ao == 0 {
		goto N
	}
	a9 = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, f, an)
	a = m.M
	g = a9
O:
	if g != 0 {
		goto P
	}
	q = 870
e:
	at = m.G1
	Fn1958(m, at+74299, q, at+1003)
	a = m.M
	k = 0
	goto d
N:
	ba = m.Env.PyObject_GetAttr(m, f, an)
	a = m.M
	g = ba
	goto O
Q:
	if 1073741823 < w {
		goto s
	}
	ax = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	ay = m.G1
	Fn1958(m, ay+74299, 870, ay+1003)
	a = m.M
	k = 0
	goto d
R:
	au = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < av {
		k = au
		goto d
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = av + 1
	k = aw
	goto d
P:
	ap = Fn2272(m, o, g)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if ap < 0 {
		goto Q
	}
	if 1073741823 < w {
		goto t
	}
	aq = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	if aq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	if ap == 0 {
		goto R
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bc
	x = 871
	bd = m.G6
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	p = Fn1968(m, be, b+60, -2147483647, H)
	a = m.M
	if p == H {
		q = x
		goto e
	}
	I = 0
	Fn2007(m, p, I, I, I)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ar {
		q = x
		goto e
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = as
	if as != 0 {
		q = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	q = x
	goto e
}
func Fn2387(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aQ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ
	br = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[121])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 29605
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 24710
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, s+98279, b)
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
	Fn1958(m, aO+29571, 905, aO+1003)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 29605
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 24710
	bo = m.G10
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, w+98279, b+32)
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
	a3 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[116])))
	J = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[122])))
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
	af = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[123])))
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
	Fn1958(m, aE+29571, c, aE+1003)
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
	aX = Fn2256(m, l3, R, b+56, E, b+72, l2, r, aW+29605, E)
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
	aS = Fn2256(m, l3, R, b+56, B, b+72, l2, r, aR+29605, B)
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
	ae = Fn1978(m, J)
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
	aj = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[124])))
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
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bh
	ap = 907
	bi = m.G10
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	l = Fn1968(m, bj, b+60, -2147483647, K)
	a = m.M
	if l == K {
		c = ap
		goto a
	}
	L = 0
	Fn2007(m, l, L, L, L)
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
	at = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[126])))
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
func Fn2475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aM, b, K, aN, p, L, z, N, A, O, B, aO, aP, C, P, D int32
	var Q, q, aQ, aR, aS, E, aT, aU, R, F, G, S, aV, T, U, H int32
	var g, h, aW, aX, aY, aZ, V, a0, W, i, I, a1, X, a2, a3, d int32
	var a4, a5, a6, a7, Y, Z, aa, ab, a8, ac, a9, ad, ba, bb, c, ae int32
	var af, bc, bd, j, J, ag, ah, ai, be, bf, bg, bh, bi, bj, bk, bl int32
	var aj, ak, bm, k, e, al, am, bn, an, bo, ao, bp, bq, ap, r, aq int32
	var ar, as, at, au, av, s, t, aw, ax, ay, az, f, aA, l, u, aB int32
	var aC, v, aD, aE, n, w, br, bs, bt, x, aF, aG, y, aH, aI, aJ int32
	var o int32
	var bu, bv, bw, aK, aL int64
	var bx float64
	_, _ = aS, bt
	aM = m.G0
	b = aM - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	K = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aN
	bu = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bu
	if l3 == 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto d
	}
	if p == 0 {
		goto k
	}
	L = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto l
	case 2:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 73459
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 24710
	aQ = m.G10
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, q+98279, b)
	a = m.M
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aH {
		goto h
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aI
	if aI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	aJ = m.G1
	Fn1958(m, aJ+73425, 1985, aJ+1003)
	a = m.M
	o = 0
f:
	m.G0 = b + 80
	return o
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aF {
		goto e
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aG
	if aG != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 73459
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 24710
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, w+98279, b+32)
	a = m.M
	goto d
x:
	n = g + 2
	goto b
y:
	n = g + 3
	goto b
g:
	a0 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[129])))
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	a1 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	X = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if X == 0 {
		goto z
	}
	a2 = m.T0[X].(func(*base.Module, int32, int32) int32)(m, I, W)
	a = m.M
	d = a2
A:
	if d != 0 {
		goto B
	}
	f = 1987
a:
	aA = m.G1
	Fn1958(m, aA+73425, f, aA+1003)
	a = m.M
	l = 0
m:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		goto i
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	if aC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		o = l
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		o = l
		goto f
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		o = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	o = l
	goto f
n:
	R = (2 - l2) & 3
	if R == 0 {
		H = l2
		goto C
	}
	F = l2
	G = b + 72 + l2<<2
	S = R
D:
	aV = *(*int32)(unsafe.Add(a, uint32(G)))
	if aV == 0 {
		n = F
		goto b
	}
	T = F + 1
	U = S + -1
	if U != 0 {
		F = T
		G = G + 4
		S = U
		goto D
	}
	H = T
C:
	if uint32(l2+1) < 3 {
		goto g
	}
	g = H
	h = b + 72 + H<<2
E:
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	if aW == 0 {
		n = g
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aX != 0 {
		goto F
	}
	n = g + 1
	goto b
u:
	E = 0
	aT = m.G1
	aU = Fn2256(m, l3, L, b+56, E, b+72, l2, p, aT+73459, E)
	a = m.M
	if aU < E {
		goto d
	}
	goto n
k:
	if l2 != 2 {
		goto w
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto g
l:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = 0
	aO = m.G1
	aP = Fn2256(m, l3, L, b+56, B, b+72, l2, p, aO+73459, B)
	a = m.M
	if aP < B {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto n
v:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto l
F:
	aY = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aY == 0 {
		goto x
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aZ == 0 {
		goto y
	}
	V = g + 4
	if V != 2 {
		g = V
		h = h + 16
		goto E
	}
	goto g
z:
	a3 = m.Env.PyObject_GetAttr(m, I, W)
	a = m.M
	d = a3
	goto A
B:
	a4 = m.G31
	if d == a4 {
		goto o
	}
	a5 = m.G30
	if d == a5 {
		goto o
	}
	a6 = m.G5
	if d != a6 {
		goto K
	}
o:
	a7 = m.G31
	Z = base.B2i32(d == a7)
L:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if Z == 0 {
		goto j
	}
	a8 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[130])))
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if ad == 0 {
		goto M
	}
	ba = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, i, ac)
	a = m.M
	c = ba
N:
	ae = 1988
	if c == 0 {
		f = ae
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = m.G36
	bd = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[131])))
	if af != bc {
		goto O
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if J&1 == 0 {
		goto P
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		e = j
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ag + 1
	e = j
q:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto r
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	bn = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[130])))
	bo = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bo)+76))
	if ao == 0 {
		goto Q
	}
	bp = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, i, an, e)
	a = m.M
	ap = bp
R:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if ap < 0 {
		goto S
	}
	if 1073741823 < r {
		goto j
	}
	aq = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		l = ar
		goto m
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	l = at
	goto m
s:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	f = az
	goto a
t:
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aw {
		f = t
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ax
	if ax != 0 {
		f = t
		goto a
	}
	ay = s
	az = t
	goto s
K:
	Y = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= Y {
		Z = Y
		goto L
	}
	s = d
	t = 1987
	goto t
S:
	if 1073741823 < r {
		f = ae
		goto a
	}
	au = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	av = 1988
	if au != 0 {
		f = av
		goto a
	}
	ay = e
	az = av
	goto s
M:
	bb = m.Env.PyObject_GetAttr(m, i, ac)
	a = m.M
	c = bb
	goto N
c:
	if k != 0 {
		e = k
		goto q
	}
	s = c
	t = 1988
	goto t
T:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ah != 0 {
		goto U
	}
	ak = aj
V:
	bm = m.Env.PyLong_FromLong(m, ak+1)
	a = m.M
	k = bm
	goto c
O:
	bj = m.G35
	if af != bj {
		goto W
	}
	bx = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bk = m.Env.PyFloat_FromDouble(m, base.F64_add(bx, float64(1)))
	a = m.M
	k = bk
	goto c
P:
	ah = J & 2
	ai = int32(uint32(J) >> 3)
	if ai == 1 {
		goto T
	}
	if ai != 2 {
		goto X
	}
	bv = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	bw = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	aK = bv<<30 | bw
	if ah != 0 {
		goto Y
	}
	aL = aK
Z:
	be = m.Env.PyLong_FromLongLong(m, aL+1)
	a = m.M
	k = be
	goto c
X:
	bf = m.G36
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+48))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, c, j)
	a = m.M
	k = bi
	goto c
Y:
	aL = 0 - aK
	goto Z
W:
	bl = m.Env.PyNumber_InPlaceAdd(m, c, j)
	a = m.M
	k = bl
	goto c
U:
	ak = 0 - aj
	goto V
Q:
	bq = m.Env.PyObject_SetAttr(m, i, an, e)
	a = m.M
	ap = bq
	goto R
}
func Fn2993(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, aF, b, K, o, L, w, N, x, O, y, P, aG, aH, z, Q int32
	var A, R, B, S, p, aI, aJ, aK, aL, aM, T, U, C, D, aN, E int32
	var F, g, h, aO, aP, aQ, aR, V, i, k, d, e, aS, aT, aU, W int32
	var X, Y, q, G, aV, aW, aX, Z, aa, aY, aZ, c, ab, ac, ad, a0 int32
	var a1, r, ae, H, af, ag, ah, ai, aj, a2, ak, a3, al, a4, a5, am int32
	var an, ao, ap, aq, ar, I, j, as, at, f, au, av, aw, ax, l, s int32
	var a6, a7, a8, t, ay, az, u, aA, aB, v, aC, aD, aE, n int32
	var a9, ba int64
	_, _ = aK, a8
	J = 0
	aF = m.G0
	b = aF - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	K = m.G1
	a9 = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ba
	if l3 == J {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto b
	}
	if o == 0 {
		goto l
	}
	L = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 24710
	aI = m.G10
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, p+98279, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto f
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		goto g
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	aE = m.G1
	Fn2946(m, aE+79771, 53, aE+1275)
	a = m.M
	n = 0
d:
	m.G0 = b + 96
	return n
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ay {
		goto c
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = az
	if az != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 24710
	a6 = m.G10
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, s+98279, b+32)
	a = m.M
	goto b
w:
	l = h + 2
	goto a
x:
	l = h + 3
	goto a
y:
	l = l2 + D
	goto a
e:
	i = *(*int32)(unsafe.Add(a, uint32(b)+88))
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto z
	}
	aS = m.G1
	aT = m.G6
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	m.Env.PyErr_SetString(m, aU, aS+46286)
	a = m.M
o:
	ar = m.G1
	Fn2946(m, ar+79771, 54, ar+1275)
	a = m.M
	I = 0
	if d == I {
		f = I
		goto h
	}
	j = I
i:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		f = j
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		f = j
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = j
h:
	if k == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < au {
		goto j
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	if av != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	if i == 0 {
		n = f
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		n = f
		goto d
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	if ax != 0 {
		n = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	n = f
	goto d
p:
	T = 3
	U = l2 & T
	if U == T {
		F = l2
		goto A
	}
	C = b + 80 + l2<<2
	D = 0
B:
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	if aN == 0 {
		goto y
	}
	E = D + 1
	if U^E != 3 {
		C = C + 4
		D = E
		goto B
	}
	F = l2 + E
A:
	if uint32(l2) < 3 {
		goto e
	}
	g = b + 80 + F<<2
	h = F
C:
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	if aO == 0 {
		l = h
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aP != 0 {
		goto D
	}
	l = h + 1
	goto a
t:
	aL = m.G1
	aM = Fn2987(m, l3, L, b+64, b+80, l2, o, aL+81865)
	a = m.M
	if aM < 0 {
		goto b
	}
	goto p
l:
	if l2 != 3 {
		goto v
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	goto e
m:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	aG = m.G1
	aH = Fn2987(m, l3, L, b+64, b+80, l2, o, aG+81865)
	a = m.M
	if aH < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto p
n:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = O + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	goto m
u:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < N {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = N + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto n
D:
	aQ = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aQ == 0 {
		goto w
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aR == 0 {
		goto x
	}
	V = h + 4
	if V != 3 {
		g = g + 16
		h = V
		goto C
	}
	goto e
z:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = W + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	X = b + 68
	Y = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[134])))
	G = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[135])))
	if G != aV {
		goto L
	}
	Z = 24
M:
	aa = *(*int32)(unsafe.Add(a, uint32(q+Z)))
	if aa == 0 {
		goto q
	}
	aY = m.T0[aa].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, X, -2147483646, 0)
	a = m.M
	c = aY
N:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto r
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	if c == 0 {
		goto o
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	r = m.Env.PyObject_VectorcallMethod(m, a1, b+64, int32(-2147483646), int32(0))
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto k
	}
	H = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		ag = H
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto k
	}
	ag = af
P:
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if r == 0 {
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ai {
		goto s
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aj
	if aj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	a2 = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[137])))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	al = *(*int32)(unsafe.Add(a, uint32(a3)+76))
	if al == 0 {
		goto Q
	}
	a4 = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, d, ak, i)
	a = m.M
	am = a4
R:
	if -1 < am {
		goto S
	}
	an = m.G1
	Fn2946(m, an+79771, 55, an+1275)
	a = m.M
	j = 0
	goto i
q:
	aZ = m.Env.PyObject_VectorcallDict(m, q, X, int32(-2147483646), int32(0))
	a = m.M
	c = aZ
	goto N
L:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(G)+85)))
	if aW&8 == 0 {
		goto q
	}
	aX = *(*int32)(unsafe.Add(a, uint32(G)+28))
	Z = aX
	goto M
Q:
	a5 = m.Env.PyObject_SetAttr(m, d, ak, i)
	a = m.M
	am = a5
	goto R
S:
	ao = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		j = ao
		goto i
	}
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap + 1
	j = aq
	goto i
}
func Fn3280(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn3044(m, l0)
	a = m.M
	goto e
a:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bt == 0 {
		goto b
	}
	aN = m.G1
	Fn3213(m)
	a = m.M
	Fn3033(m, aN+49184, b, aN+1449)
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
	ac = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[143])))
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
	m.Env.PyErr_SetString(m, aU, aS+64609)
	a = m.M
	b = I
	goto a
E:
	aV = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[138])))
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
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[139])))
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[140])))
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[141])))
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[142])))
	k = Fn3026(m, j+665232, N, aZ, u, a0, a1, a2)
	a = m.M
	if k == N {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[144])))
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
	U = Fn3212(m, l0, l, d+12)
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
	a9 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[141])))
	A = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[145])))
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
	ai = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[146])))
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
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[147])))
	h = Fn3028(m, bj)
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
	ah = Fn3040(m, A)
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
	aq = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[148])))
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
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = br
	p = Fn3032(m, o, ay, az)
	a = m.M
	Fn2999(m, D)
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
	Fn3066(m, p, aC, aC)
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
func Fn3584(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, b, H, aH, p, I, y, J, z, K, aI, aJ, A, L, B, N int32
	var q, aK, aL, aM, aN, aO, O, C, D, P, aP, Q, R, E, g, h int32
	var aQ, aR, aS, aT, S, aU, e, aV, aW, T, f, U, V, W, X, aX int32
	var aY, c, Y, Z, aa, ab, ac, ad, aZ, a0, d, ae, af, r, a1, a2 int32
	var a3, a4, ag, ah, ai, aj, ak, a5, a6, a7, s, al, am, an, ao, k int32
	var ap, aq, ar, as, at, l, F, G, au, i, j, av, aw, t, ax, ay int32
	var u, az, aA, n, v, a8, a9, ba, w, aB, aC, x, aD, aE, aF, o int32
	var bb int64
	_, _ = aM, ba
	aG = m.G0
	b = aG - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	bb = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bb
	if l3 == 0 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto l
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto m
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 5207
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 24710
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, q+98279, b)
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
	Fn3470(m, aF+5186, 71, aF+1529)
	a = m.M
	o = 0
e:
	m.G0 = b + 80
	return o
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 5207
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 24710
	a8 = m.G10
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, v+98279, b+32)
	a = m.M
	goto c
z:
	n = g + 2
	goto a
A:
	n = g + 3
	goto a
f:
	aU = m.G5
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aV = m.G30
	aW = m.G31
	T = base.B2i32(e == aW)
	f = 0
B:
	if T|(base.B2i32(e == aV)|base.B2i32(e == aU)) != 0 {
		V = T
		goto n
	}
	U = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= U {
		V = U
		goto n
	}
	F = f
	G = 73
o:
	au = m.G1
	Fn3470(m, au+5186, G, au+1529)
	a = m.M
	i = F
	j = 0
p:
	if i == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		goto i
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	if aw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		o = j
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < az {
		o = j
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aA
	if aA != 0 {
		o = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	o = j
	goto e
q:
	O = (2 - l2) & 3
	if O == 0 {
		E = l2
		goto C
	}
	C = l2
	D = b + 72 + l2<<2
	P = O
D:
	aP = *(*int32)(unsafe.Add(a, uint32(D)))
	if aP == 0 {
		n = C
		goto a
	}
	Q = C + 1
	R = P + -1
	if R != 0 {
		C = Q
		D = D + 4
		P = R
		goto D
	}
	E = Q
C:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = E
	h = b + 72 + E<<2
E:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if aQ == 0 {
		n = g
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aR != 0 {
		goto F
	}
	n = g + 1
	goto a
w:
	aN = m.G1
	aO = Fn3576(m, l3, I, b+56, b+72, l2, p, aN+5207)
	a = m.M
	if aO < 0 {
		goto c
	}
	goto q
l:
	if l2 != 2 {
		goto y
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto f
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	aI = m.G1
	aJ = Fn3576(m, l3, I, b+56, b+72, l2, p, aI+5207)
	a = m.M
	if aJ < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
x:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto m
F:
	aS = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aS == 0 {
		goto z
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aT == 0 {
		goto A
	}
	S = g + 4
	if S != 2 {
		g = S
		h = h + 16
		goto E
	}
	goto f
b:
	F = c
	G = l
	goto o
K:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		l = r
		goto b
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		l = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = r
	goto b
g:
	ap = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if aq <= 1073741823 {
		goto L
	}
	i = k
	j = ap
	goto p
M:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ak + 1
N:
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a5
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	s = m.Env.PyObject_VectorcallMethod(m, a7, b+56, int32(-2147483646), int32(0))
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto r
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if s != 0 {
		goto O
	}
	l = 76
	goto b
n:
	if V == 0 {
		k = f
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = W + 1
P:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	c = m.Env.PyObject_VectorcallMethod(m, aY, b+56, int32(-2147483647), X)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto s
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	if c == 0 {
		F = f
		G = 74
		goto o
	}
	if f == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto k
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
Q:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, a0, b+56, int32(-2147483647), ad)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto t
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	r = 75
	if d == 0 {
		l = r
		goto b
	}
	a1 = m.G31
	if d == a1 {
		goto u
	}
	a2 = m.G30
	if d == a2 {
		goto u
	}
	a3 = m.G5
	if d != a3 {
		goto R
	}
u:
	a4 = m.G31
	ah = base.B2i32(d == a4)
S:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto v
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	if ah != 0 {
		f = c
		goto B
	}
	goto M
R:
	ag = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ag < 0 {
		goto K
	}
	ah = ag
	goto S
O:
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		k = c
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ao
	if ao != 0 {
		k = c
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = c
	goto g
L:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq + 1
	i = k
	j = ar
	goto p
}
func Fn4214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, aQ, b, I, w, x, J, y, K, z, L, aR, aS, N, aT, O int32
	var aU, P, A, Q, aV, R, aW, S, B, aX, k, aY, aZ, a0, l, T int32
	var U, n, V, W, o, X, C, D, E, Y, a1, Z, a2, aa, F, a3 int32
	var ab, a4, ac, f, p, a5, ad, e, a6, ae, a7, g, a8, af, ag, ah int32
	var a9, ba, bb, q, ai, aj, r, ak, al, am, bc, c, an, ao, bd, be int32
	var s, ap, G, aq, ar, as, at, au, bf, av, bg, aw, bh, bi, d, ax int32
	var ay, az, bj, bk, t, aA, H, aB, aC, aD, aE, aF, aG, aH, aI, u int32
	var aJ, h, aK, aL, aM, aN, v, aO, aP, i int32
	var bl, bm int64
	_, _, _ = a0, a8, bb
	j = 0
	aQ = m.G0
	b = aQ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	I = m.G1
	bl = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bm
	if l3 == j {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto e
	}
	if w == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 18550
	a8 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto x
	}
	af = g + 5792
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	if l2 < 1 {
		goto z
	}
	ag = 3
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag
	if l2 < 1 {
		goto B
	}
	ah = g + 24710
C:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, g+98279, b)
	a = m.M
a:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	am = m.G1
	Fn4117(m, am+18392, 146, am+1880)
	a = m.M
	i = 0
b:
	m.G0 = b + 96
	return i
n:
	an = 165
	if c == 0 {
		u = an
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ao + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	s = m.Env.PyObject_VectorcallMethod(m, be, b+64, int32(-2147483645), int32(0))
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto h
	}
	G = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		ar = G
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto h
	}
	ar = aq
E:
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	if s == 0 {
		u = an
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	bf = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[157])))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if aw == 0 {
		goto F
	}
	bh = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, e, av)
	a = m.M
	d = bh
G:
	ax = 166
	if d == 0 {
		u = ax
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ay + 1
H:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	t = m.Env.PyObject_VectorcallMethod(m, bk, b+64, int32(-2147483647), az)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto i
	}
	H = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		aC = H
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto i
	}
	aC = aB
I:
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if t == 0 {
		u = ax
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aE {
		goto p
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aF
	if aF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
p:
	aG = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aH {
		h = aG
		goto q
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH + 1
	h = aI
q:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto r
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		goto s
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		i = h
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		i = h
		goto b
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		i = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	i = h
	goto b
J:
	bc = m.Env.PyObject_GetAttr(m, e, ad)
	a = m.M
	c = bc
	goto n
d:
	a5 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[157])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if ae == 0 {
		goto J
	}
	a7 = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, e, ad)
	a = m.M
	c = a7
	goto n
j:
	switch l2 + -1 {
	case 0:
		C = 0
		D = j
		goto t
	case 1:
		W = j
		goto u
	case 2:
		goto K
	default:
		goto w
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if l == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
k:
	aR = m.G1
	aS = Fn4188(m, l3, l1+l2<<2, b+64, b+80, l2, w, aR+18550)
	a = m.M
	if aS < 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if N != 0 {
		A = N
		goto L
	}
	aT = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < O {
		goto M
	}
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(aU))) = O + 1
M:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	A = P
L:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Q != 0 {
		B = Q
		goto N
	}
	aV = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < R {
		goto O
	}
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(aW))) = R + 1
O:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	B = S
N:
	if l2 != 0 {
		f = A
		p = B
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aX != 0 {
		f = A
		p = B
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 18550
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 98896
	aY = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, k+98279, b+32)
	a = m.M
	goto e
l:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	goto k
m:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	goto l
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto m
t:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Y {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Y + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	if C != 0 {
		F = C
		goto T
	}
	a1 = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < Z {
		goto U
	}
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a2))) = Z + 1
U:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa
	F = aa
T:
	if D != 0 {
		f = F
		p = D
		goto d
	}
	a3 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ab {
		goto V
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = ab + 1
V:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ac
	f = F
	p = ac
	goto d
u:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = X + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	C = o
	D = W
	goto t
K:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = V + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	W = n
	goto u
x:
	af = g + 6863
	goto y
z:
	ag = 1
	goto A
B:
	ah = g + 98896
	goto C
c:
	aJ = m.G1
	Fn4117(m, aJ+18392, u, aJ+1880)
	a = m.M
	h = 0
	goto q
F:
	bi = m.Env.PyObject_GetAttr(m, e, av)
	a = m.M
	d = bi
	goto G
}
func Fn4217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, aQ, b, I, w, x, J, y, K, z, L, aR, aS, N, aT, O int32
	var aU, P, A, Q, aV, R, aW, S, B, aX, k, aY, aZ, a0, l, T int32
	var U, n, V, W, o, X, C, D, E, Y, a1, Z, a2, aa, F, a3 int32
	var ab, a4, ac, f, p, a5, ad, e, a6, ae, a7, g, a8, af, ag, ah int32
	var a9, ba, bb, q, ai, aj, r, ak, al, am, bc, c, an, ao, bd, be int32
	var s, ap, G, aq, ar, as, at, au, bf, av, bg, aw, bh, bi, d, ax int32
	var ay, az, bj, bk, t, aA, H, aB, aC, aD, aE, aF, aG, aH, aI, u int32
	var aJ, h, aK, aL, aM, aN, v, aO, aP, i int32
	var bl, bm int64
	_, _, _ = a0, a8, bb
	j = 0
	aQ = m.G0
	b = aQ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	I = m.G1
	bl = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bm
	if l3 == j {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto e
	}
	if w == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 18848
	a8 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto x
	}
	af = g + 5792
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	if l2 < 1 {
		goto z
	}
	ag = 3
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag
	if l2 < 1 {
		goto B
	}
	ah = g + 24710
C:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, g+98279, b)
	a = m.M
a:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	am = m.G1
	Fn4117(m, am+18809, 176, am+1880)
	a = m.M
	i = 0
b:
	m.G0 = b + 96
	return i
n:
	an = 195
	if c == 0 {
		u = an
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ao + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	s = m.Env.PyObject_VectorcallMethod(m, be, b+64, int32(-2147483645), int32(0))
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto h
	}
	G = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		ar = G
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto h
	}
	ar = aq
E:
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	if s == 0 {
		u = an
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	bf = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[157])))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if aw == 0 {
		goto F
	}
	bh = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, e, av)
	a = m.M
	d = bh
G:
	ax = 196
	if d == 0 {
		u = ax
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ay + 1
H:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	t = m.Env.PyObject_VectorcallMethod(m, bk, b+64, int32(-2147483647), az)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto i
	}
	H = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		aC = H
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto i
	}
	aC = aB
I:
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if t == 0 {
		u = ax
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aE {
		goto p
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aF
	if aF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
p:
	aG = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aH {
		h = aG
		goto q
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH + 1
	h = aI
q:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto r
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		goto s
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		i = h
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		i = h
		goto b
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		i = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	i = h
	goto b
J:
	bc = m.Env.PyObject_GetAttr(m, e, ad)
	a = m.M
	c = bc
	goto n
d:
	a5 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[157])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if ae == 0 {
		goto J
	}
	a7 = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, e, ad)
	a = m.M
	c = a7
	goto n
j:
	switch l2 + -1 {
	case 0:
		C = 0
		D = j
		goto t
	case 1:
		W = j
		goto u
	case 2:
		goto K
	default:
		goto w
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if l == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
k:
	aR = m.G1
	aS = Fn4188(m, l3, l1+l2<<2, b+64, b+80, l2, w, aR+18848)
	a = m.M
	if aS < 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if N != 0 {
		A = N
		goto L
	}
	aT = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < O {
		goto M
	}
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(aU))) = O + 1
M:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	A = P
L:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Q != 0 {
		B = Q
		goto N
	}
	aV = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < R {
		goto O
	}
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(aW))) = R + 1
O:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	B = S
N:
	if l2 != 0 {
		f = A
		p = B
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aX != 0 {
		f = A
		p = B
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 18848
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 98896
	aY = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, k+98279, b+32)
	a = m.M
	goto e
l:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	goto k
m:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	goto l
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto m
t:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Y {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Y + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	if C != 0 {
		F = C
		goto T
	}
	a1 = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < Z {
		goto U
	}
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a2))) = Z + 1
U:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa
	F = aa
T:
	if D != 0 {
		f = F
		p = D
		goto d
	}
	a3 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ab {
		goto V
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = ab + 1
V:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ac
	f = F
	p = ac
	goto d
u:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = X + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	C = o
	D = W
	goto t
K:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = V + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	W = n
	goto u
x:
	af = g + 6863
	goto y
z:
	ag = 1
	goto A
B:
	ah = g + 98896
	goto C
c:
	aJ = m.G1
	Fn4117(m, aJ+18809, u, aJ+1880)
	a = m.M
	h = 0
	goto q
F:
	bi = m.Env.PyObject_GetAttr(m, e, av)
	a = m.M
	d = bi
	goto G
}
func Fn4312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, N, b, O, n, o, q, P, Q, e, i, R, S, T, j, r int32
	var d, U, V, W, s, X, t, Y, k, Z, aa, ab, u, v, ac, c int32
	var g, ad, ae, af, ag, w, x, y, z, ah, ai, aj, A, ak, B, al int32
	var am, an, ao, C, D, E, F, G, H, f, I, h, J, K, L, l int32
	var ap int64
	_, _ = T, ab
	p = 0
	N = m.G0
	b = N - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	O = m.G1
	ap = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	if l3 == p {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto a
	}
	if n == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 51960
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 98896
	Z = m.G10
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+98279, b)
	a = m.M
a:
	L = m.G1
	Fn4117(m, L+51931, 909, L+1880)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
e:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		l = h
		goto d
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		l = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = h
	goto d
b:
	I = m.G1
	Fn4117(m, I+51931, f, I+1880)
	a = m.M
	h = 0
	goto e
n:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		f = g
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		f = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = g
	goto b
h:
	aj = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[164])))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B = *(*int32)(unsafe.Add(a, uint32(ak)+76))
	if B == 0 {
		goto o
	}
	al = m.G31
	am = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, d, A, al)
	a = m.M
	C = am
p:
	if 0 <= C {
		goto q
	}
	f = 914
	goto b
i:
	g = 913
	if c == 0 {
		f = g
		goto b
	}
	ad = m.G31
	if c == ad {
		goto j
	}
	ae = m.G30
	if c == ae {
		goto j
	}
	af = m.G5
	if c != af {
		goto r
	}
j:
	ag = m.G31
	x = base.B2i32(c == ag)
s:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto k
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if x == 0 {
		goto h
	}
	ah = m.G23
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	Fn4189(m, ai)
	a = m.M
	f = g
	goto b
t:
	ac = m.Env.PyObject_GetAttr(m, d, s)
	a = m.M
	c = ac
	goto i
u:
	if e == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
c:
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[163])))
	if V == 0 {
		goto h
	}
	W = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[164])))
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = *(*int32)(unsafe.Add(a, uint32(X)+72))
	if t == 0 {
		goto t
	}
	Y = m.T0[t].(func(*base.Module, int32, int32) int32)(m, d, s)
	a = m.M
	c = Y
	goto i
f:
	if l2 != 1 {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		d = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = r + 1
	d = j
	goto c
g:
	P = m.G1
	Q = Fn4188(m, l3, l1+l2<<2, b+64, b+76, l2, n, P+51960)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Q < 0 {
		goto u
	}
	if l2 != 0 {
		d = e
		goto c
	}
	if e != 0 {
		d = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 51960
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 98896
	R = m.G10
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = m.Env.PyErr_Format(m, S, i+98279, b+32)
	a = m.M
	goto a
l:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < q {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = q + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto g
r:
	w = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if w < 0 {
		goto n
	}
	x = w
	goto s
o:
	an = m.G31
	ao = m.Env.PyObject_SetAttr(m, d, A, an)
	a = m.M
	C = ao
	goto p
q:
	D = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < E {
		h = D
		goto e
	}
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(F))) = E + 1
	h = F
	goto e
}
func Fn4918(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 48614
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 98896
	aQ = m.G10
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, u+98279, b)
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
	Fn4709(m, aG+48513, 398, aG+1425)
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
	Fn4709(m, ax+48513, 404, ax+1425)
	a = m.M
	w = 0
	goto n
o:
	k = 0
	goto d
f:
	aw = m.G1
	Fn4709(m, aw+48513, 403, aw+1425)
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
	h = Fn4697(m, n, X, Y, E)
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
	P = Fn4712(m, B)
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
	aK = Fn4877(m, l3, l1+l2<<2, b+56, e, b+52, l2, y, aJ+48614, 1)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 48614
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 98896
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, s+98279, b+32)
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
	Fn4709(m, av+48513, 403, av+1425)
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
func Fn4946(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, aB, b, aC, u, v, F, w, aD, aE, h, o, aF, aG, aH, p int32
	var G, c, aI, H, aJ, I, aK, q, aL, aM, aN, J, K, aO, g, aP int32
	var aQ, aR, aS, L, N, O, P, aT, aU, x, aV, aW, aX, Q, aY, R int32
	var aZ, a0, i, a1, a2, S, T, U, a3, a4, y, a5, V, a6, W, a7 int32
	var a8, d, X, a9, ba, Y, z, bb, Z, aa, bc, bd, be, bf, bg, bh int32
	var bi, bj, ab, ac, bk, e, ad, ae, bl, af, bm, ag, bn, bo, ah, r int32
	var ai, aj, bp, bq, j, ak, br, bs, al, am, an, ao, ap, aq, A, B int32
	var k, l, ar, as, C, at, f, au, D, av, s, t, aw, ax, ay, n int32
	var bt, bu, bv, az, aA int64
	var bw float64
	_, _ = aH, aN
	E = 0
	aB = m.G0
	b = aB - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	aC = m.G1
	bt = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bt
	if l3 == E {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto b
	}
	if u == 0 {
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 77097
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 98896
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, q+98279, b)
	a = m.M
b:
	ay = m.G1
	Fn4709(m, ay+77020, 604, ay+1425)
	a = m.M
	n = 0
d:
	m.G0 = b + 64
	return n
i:
	if g != 0 {
		goto u
	}
	f = 605
a:
	au = m.G1
	Fn4709(m, au+77020, f, au+1425)
	a = m.M
	D = 0
	av = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if av == D {
		n = D
		goto d
	}
	s = av
	t = D
v:
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aw {
		n = t
		goto d
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ax
	if ax != 0 {
		n = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	n = t
	goto d
w:
	aO = m.Env.PyObject_GetAttr(m, c, H)
	a = m.M
	g = aO
	goto i
x:
	if h == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
e:
	aI = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[171])))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aJ)+72))
	if I == 0 {
		goto w
	}
	aK = m.T0[I].(func(*base.Module, int32, int32) int32)(m, c, H)
	a = m.M
	g = aK
	goto i
g:
	if l2 != 1 {
		goto t
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < G {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = G + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	c = p
	goto e
h:
	w = 0
	aD = m.G1
	aE = Fn4877(m, l3, l1+l2<<2, b+56, w, b+52, l2, u, aD+77097, w)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aE < w {
		goto x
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 77097
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 98896
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, o+98279, b+32)
	a = m.M
	goto b
s:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	goto h
u:
	aP = m.G31
	if g == aP {
		goto j
	}
	aQ = m.G30
	if g == aQ {
		goto j
	}
	aR = m.G5
	if g != aR {
		goto A
	}
j:
	aS = m.G31
	N = base.B2i32(g == aS)
B:
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if N != 0 {
		goto C
	}
	aT = m.G22
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	x = 0
	Fn4743(m, aU, x, x, x)
	a = m.M
	f = 606
	goto a
D:
	C = 608
	if 1073741823 < r {
		f = C
		goto a
	}
	at = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		f = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = C
	goto a
f:
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		f = k
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		f = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	f = k
	goto a
l:
	if B == 0 {
		f = A
		goto a
	}
	k = A
	l = B
	goto f
A:
	L = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= L {
		N = L
		goto B
	}
	A = 605
	B = g
	goto l
C:
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[172])))
	if aW == 0 {
		goto m
	}
	aX = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[171])))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if R == 0 {
		goto E
	}
	aZ = m.T0[R].(func(*base.Module, int32, int32) int32)(m, c, Q)
	a = m.M
	i = aZ
F:
	if i != 0 {
		goto G
	}
	f = 607
	goto a
m:
	a5 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[171])))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if W == 0 {
		goto H
	}
	a7 = m.T0[W].(func(*base.Module, int32, int32) int32)(m, c, V)
	a = m.M
	d = a7
I:
	if d != 0 {
		goto J
	}
	f = 608
	goto a
E:
	a0 = m.Env.PyObject_GetAttr(m, c, Q)
	a = m.M
	i = a0
	goto F
G:
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[176])))
	S = Fn4909(m, i, a2)
	a = m.M
	if !(0 <= S) {
		k = 607
		l = i
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if S != 0 {
		goto m
	}
	a3 = m.G23
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	y = 0
	Fn4743(m, a4, y, y, y)
	a = m.M
	f = 607
	goto a
H:
	a8 = m.Env.PyObject_GetAttr(m, c, V)
	a = m.M
	d = a8
	goto I
J:
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a9 = m.G36
	ba = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[173])))
	if X != a9 {
		goto K
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if z&1 == 0 {
		goto L
	}
	bb = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	e = bb
c:
	if e != 0 {
		goto M
	}
	k = 608
	l = d
	goto f
N:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Z != 0 {
		goto O
	}
	ac = ab
P:
	bk = m.Env.PyLong_FromLong(m, ac+-1)
	a = m.M
	e = bk
	goto c
K:
	bh = m.G35
	if X != bh {
		goto Q
	}
	bw = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bi = m.Env.PyFloat_FromDouble(m, base.F64_add(bw, float64(-1)))
	a = m.M
	e = bi
	goto c
L:
	Z = z & 2
	aa = int32(uint32(z) >> 3)
	if aa == 1 {
		goto N
	}
	if aa != 2 {
		goto R
	}
	bu = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	bv = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	az = bu<<30 | bv
	if Z != 0 {
		goto S
	}
	aA = az
T:
	bc = m.Env.PyLong_FromLongLong(m, aA+-1)
	a = m.M
	e = bc
	goto c
R:
	bd = m.G36
	be = *(*int32)(unsafe.Add(a, uint32(bd)+48))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+4))
	bg = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, d, Y)
	a = m.M
	e = bg
	goto c
S:
	aA = 0 - az
	goto T
Q:
	bj = m.Env.PyNumber_InPlaceSubtract(m, d, Y)
	a = m.M
	e = bj
	goto c
O:
	ac = 0 - ab
	goto P
M:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	bl = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[171])))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bm)+76))
	if ag == 0 {
		goto U
	}
	bn = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, c, af, e)
	a = m.M
	ah = bn
V:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if ah < 0 {
		goto D
	}
	if 1073741823 < r {
		goto p
	}
	ai = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
W:
	bp = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	bq = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[174])))
	if j != 0 {
		goto X
	}
	aq = c
Y:
	A = 609
	B = aq
	goto l
U:
	bo = m.Env.PyObject_SetAttr(m, c, af, e)
	a = m.M
	ah = bo
	goto V
X:
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ak + 1
Z:
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[175])))
	al = m.Env.PyObject_VectorcallMethod(m, bs, b+56, int32(-2147483647), j)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ao {
		goto r
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	if al != 0 {
		s = c
		t = al
		goto v
	}
	aq = 0
	goto Y
}
func Fn5199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aH = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	br = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[178])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 24710
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, r+98279, b)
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
	Fn5106(m, aF+78646, 32, aF+883)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 24710
	bo = m.G10
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, v+98279, b+32)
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
	aU = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[179])))
	F = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[180])))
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
	Y = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[181])))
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
	ab = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[182])))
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
	af = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[183])))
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
	Fn5106(m, aw+78646, n, aw+883)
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
	aO = Fn5200(m, l3, I, b+56, b+72, l2, q, aN+81865)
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
	aJ = Fn5200(m, l3, I, b+56, b+72, l2, q, aI+81865)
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
	Fn5106(m, av+78646, 39, av+883)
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
	X = Fn5109(m, F)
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
	ai = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[184])))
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
	al = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[185])))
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
func Fn5350(m *base.Module) int32 {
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
	Z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[189])))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[190])))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[191])))
	A = Fn5358(m, b+76, b+80, ac, ad, ae, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[192]))) = A
	if A == 0 {
		goto a
	}
	k = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[189])))
	ai = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[194])))
	aj = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[195])))
	B = Fn5358(m, b+72, b+80, ah, ai, aj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[196]))) = B
	if B == 0 {
		goto a
	}
	l = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al
	am = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[189])))
	an = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[198])))
	ao = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[195])))
	C = Fn5358(m, b+68, b+80, am, an, ao, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[199]))) = C
	if C == 0 {
		goto a
	}
	n = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[189])))
	as = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[201])))
	at = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[195])))
	D = Fn5358(m, b+64, b+80, ar, as, at, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[202]))) = D
	if D == 0 {
		goto a
	}
	d = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = au
	av = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[189])))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[207])))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[208])))
	E = Fn5358(m, b+60, b+80, az, aA, aB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[209]))) = E
	if E == 0 {
		goto a
	}
	o = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[189])))
	aF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[211])))
	aG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[212])))
	F = Fn5358(m, b+56, b+80, aE, aF, aG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[213]))) = F
	if F == 0 {
		goto a
	}
	p = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[189])))
	aK = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[215])))
	aL = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[216])))
	G = Fn5358(m, b+52, b+80, aJ, aK, aL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[217]))) = G
	if G == 0 {
		goto a
	}
	q = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[189])))
	aP = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[219])))
	aQ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[220])))
	H = Fn5358(m, b+48, b+80, aO, aP, aQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[221]))) = H
	if H == 0 {
		goto a
	}
	r = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[189])))
	aU = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[223])))
	aV = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[224])))
	I = Fn5358(m, b+44, b+80, aT, aU, aV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[225]))) = I
	if I == 0 {
		goto a
	}
	h = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[189])))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[228])))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[229])))
	J = Fn5358(m, b+40, b+80, aZ, a0, a1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[230]))) = J
	if J == 0 {
		goto a
	}
	e = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[189])))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[234])))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[235])))
	K = Fn5358(m, b+36, b+80, a6, a7, a8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[236]))) = K
	if K == 0 {
		goto a
	}
	f = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[189])))
	be = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[238])))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[239])))
	L = Fn5358(m, b+32, b+80, bd, be, bf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[240]))) = L
	if L == 0 {
		goto a
	}
	s = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[189])))
	bj = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[242])))
	bk = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[243])))
	N = Fn5358(m, b+28, b+80, bi, bj, bk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[244]))) = N
	if N == 0 {
		goto a
	}
	t = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[189])))
	bo = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[246])))
	bp = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[243])))
	O = Fn5358(m, b+24, b+80, bn, bo, bp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[247]))) = O
	if O == 0 {
		goto a
	}
	u = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[189])))
	bt = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[249])))
	bu = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[250])))
	P = Fn5358(m, b+20, b+80, bs, bt, bu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[251]))) = P
	if P == 0 {
		goto a
	}
	i = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[189])))
	bz = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[254])))
	bA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[255])))
	Q = Fn5358(m, b+16, b+80, by, bz, bA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[256]))) = Q
	if Q == 0 {
		goto a
	}
	v = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[189])))
	bE = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[258])))
	bF = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[259])))
	R = Fn5358(m, b+12, b+80, bD, bE, bF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[260]))) = R
	if R == 0 {
		goto a
	}
	j = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[189])))
	bK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[263])))
	bL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[264])))
	S = Fn5358(m, b+8, b+80, bJ, bK, bL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[265]))) = S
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
func Fn5590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, b, T, aS, t, U, E, V, F, W, G, aT, aU, H, X, I int32
	var Y, u, aV, aW, aX, J, aY, aZ, Z, K, L, aa, a0, ab, ac, N int32
	var g, h, a1, a2, a3, a4, ad, i, p, ae, a5, a6, af, ag, v, a7 int32
	var ah, d, ai, O, e, f, a8, a9, aj, ba, P, ak, Q, al, R, am int32
	var S, an, ao, bb, bc, bd, ap, aq, ar, as, at, c, q, au, av, be int32
	var bf, bg, bh, aw, ax, ay, bi, bj, w, az, aA, aB, aC, j, k, l int32
	var aD, aE, x, y, aF, n, o, aG, aH, z, aI, aJ, A, aK, aL, r int32
	var B, bk, bl, bm, C, aM, aN, D, aO, aP, aQ, s int32
	var bn int64
	_, _ = aX, bm
	aR = m.G0
	b = aR - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	T = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aS
	bn = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bn
	if l3 == 0 {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto b
	}
	if t == 0 {
		goto n
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto o
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 76011
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 24710
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, u+98279, b)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aO {
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aP
	if aP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	aQ = m.G1
	Fn5456(m, aQ+75903, 84, aQ+939)
	a = m.M
	s = 0
d:
	m.G0 = b + 80
	return s
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aM {
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aN
	if aN != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 76011
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 24710
	bk = m.G10
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, B+98279, b+32)
	a = m.M
	goto b
z:
	r = g + 2
	goto a
A:
	r = g + 3
	goto a
e:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ae = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a5 = m.G20
	if ae == a5 {
		goto B
	}
	a6 = m.G21
	if ae != a6 {
		goto C
	}
B:
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		ag = 0
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = af + 1
	ag = 0
D:
	d = p
	ai = 0
	O = ag
E:
	e = 0
	f = ai
f:
	if O != 0 {
		goto F
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a9 = m.G20
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a8 != a9 {
		goto G
	}
	if aj <= f {
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = *(*int32)(unsafe.Add(a, uint32(ba+f<<2)))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if ak < 1073741824 {
		R = P
		am = ak
		goto p
	}
	S = P
q:
	c = S
	q = f + 1
H:
	if e == 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto i
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	be = m.G31
	if c == be {
		goto r
	}
	bf = m.G30
	if c == bf {
		goto r
	}
	bg = m.G5
	if c != bg {
		goto I
	}
r:
	bh = m.G31
	ax = base.B2i32(c == bh)
J:
	if ax == 0 {
		e = c
		f = q
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ay {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ay + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	w = m.Env.PyObject_VectorcallMethod(m, bj, b+56, int32(-2147483646), int32(0))
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < az {
		goto s
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aA
	if aA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	if w != 0 {
		goto L
	}
	j = c
	k = d
	l = 89
j:
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		x = j
		y = l
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aE
	if aE != 0 {
		x = j
		y = l
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	x = j
	y = l
k:
	aF = m.G1
	Fn5456(m, aF+75903, y, aF+939)
	a = m.M
	n = x
	o = 0
t:
	if n == 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aG {
		goto l
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aH
	if aH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto m
	}
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aI {
		goto m
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aJ
	if aJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		s = o
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		s = o
		goto d
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		s = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	s = o
	goto d
u:
	Z = (2 - l2) & 3
	if Z == 0 {
		N = l2
		goto M
	}
	K = l2
	L = b + 72 + l2<<2
	aa = Z
N:
	a0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if a0 == 0 {
		r = K
		goto a
	}
	ab = K + 1
	ac = aa + -1
	if ac != 0 {
		K = ab
		L = L + 4
		aa = ac
		goto N
	}
	N = ab
M:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = N
	h = b + 72 + N<<2
O:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a1 == 0 {
		r = g
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if a2 != 0 {
		goto P
	}
	r = g + 1
	goto a
w:
	J = 0
	aY = m.G1
	aZ = Fn5575(m, l3, U, b+56, J, b+72, l2, t, aY+76011, J)
	a = m.M
	if aZ < J {
		goto b
	}
	goto u
n:
	if l2 != 2 {
		goto y
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	goto e
o:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	G = 0
	aT = m.G1
	aU = Fn5575(m, l3, U, b+56, G, b+72, l2, t, aT+76011, G)
	a = m.M
	if aU < G {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto u
x:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto o
P:
	a3 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if a3 == 0 {
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if a4 == 0 {
		goto A
	}
	ad = g + 4
	if ad != 2 {
		g = ad
		h = h + 16
		goto O
	}
	goto e
C:
	v = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if v == 0 {
		x = 0
		y = 85
		goto k
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(a7)+112))
	if ah != 0 {
		d = v
		ai = -1
		O = ah
		goto E
	}
	j = 0
	k = v
	l = 85
	goto j
g:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto v
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		n = e
		o = ar
		goto t
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	n = e
	o = at
	goto t
F:
	an = m.T0[O].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if an != 0 {
		c = an
		q = f
		goto H
	}
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto g
	}
	bb = m.G22
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = Fn5489(m, ao, bc)
	a = m.M
	if bd != 0 {
		goto U
	}
	j = e
	k = d
	l = 85
	goto j
p:
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
	S = R
	goto q
G:
	if aj <= f {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d+16+f<<2)))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		S = Q
		goto q
	}
	R = Q
	am = al
	goto p
U:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
I:
	aw = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aw {
		ax = aw
		goto J
	}
	j = c
	k = d
	l = 86
	goto j
L:
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		e = c
		f = q
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		e = c
		f = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	e = c
	f = q
	goto f
}
func Fn6349(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aH, b, H, aI, o, I, w, J, x, K, aJ, L, aK, y, N, z int32
	var O, p, aL, aM, aN, aO, P, aP, Q, A, B, R, aQ, S, T, C int32
	var h, i, aR, aS, aT, aU, U, k, e, f, aV, aW, aX, V, W, X int32
	var q, D, aY, aZ, a0, Y, Z, a1, a2, c, aa, ab, ac, a3, a4, r int32
	var ad, E, ae, af, ag, ah, ai, a5, aj, a6, ak, a7, a8, d, al, am int32
	var a9, ba, s, an, F, ao, ap, aq, ar, as, at, au, av, aw, ax, G int32
	var j, ay, az, g, aA, aB, l, t, bb, bc, bd, u, aC, aD, v, aE int32
	var aF, aG, n int32
	var be int64
	_, _ = aN, bd
	aH = m.G0
	b = aH - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	H = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aI
	be = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = be
	if l3 == 0 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto b
	}
	if o == 0 {
		goto k
	}
	I = l1 + l2<<2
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 11685
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 24710
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, p+98279, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		goto f
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	aG = m.G1
	Fn6214(m, aG+11483, 93, aG+2050)
	a = m.M
	n = 0
d:
	m.G0 = b + 80
	return n
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == 0 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		goto c
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	if aD != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 11685
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 24710
	bb = m.G10
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, t+98279, b+32)
	a = m.M
	goto b
w:
	l = h + 2
	goto a
x:
	l = h + 3
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto y
	}
	aV = m.G1
	aW = m.G6
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	m.Env.PyErr_SetString(m, aX, aV+46286)
	a = m.M
m:
	ax = m.G1
	Fn6214(m, ax+11483, 94, ax+2050)
	a = m.M
	G = 0
	if e == G {
		g = G
		goto g
	}
	j = G
h:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		g = j
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		g = j
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = j
g:
	if k == 0 {
		n = g
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		n = g
		goto d
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	if aB != 0 {
		n = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	n = g
	goto d
n:
	Q = (2 - l2) & 3
	if Q == 0 {
		C = l2
		goto z
	}
	A = l2
	B = b + 56 + l2<<2
	R = Q
A:
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if aQ == 0 {
		l = A
		goto a
	}
	S = A + 1
	T = R + -1
	if T != 0 {
		A = S
		B = B + 4
		R = T
		goto A
	}
	C = S
z:
	if uint32(l2+1) < 3 {
		goto e
	}
	h = C
	i = b + 56 + C<<2
B:
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if aR == 0 {
		l = h
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aS != 0 {
		goto C
	}
	l = h + 1
	goto a
t:
	aO = m.G1
	P = 0
	aP = Fn6335(m, l3, I, b+64, b+56, l2, o, aO+11685, P)
	a = m.M
	if aP < P {
		goto b
	}
	goto n
k:
	if l2 != 2 {
		goto v
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto e
l:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	aJ = m.G1
	L = 0
	aK = Fn6335(m, l3, I, b+64, b+56, l2, o, aJ+11685, L)
	a = m.M
	if aK < L {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
u:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	goto l
C:
	aT = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aT == 0 {
		goto w
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aU == 0 {
		goto x
	}
	U = h + 4
	if U != 2 {
		h = U
		i = i + 16
		goto B
	}
	goto e
y:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = V + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	W = b + 68
	X = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[271])))
	D = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[272])))
	if D != aY {
		goto I
	}
	Y = 24
J:
	Z = *(*int32)(unsafe.Add(a, uint32(q+Y)))
	if Z == 0 {
		goto o
	}
	a1 = m.T0[Z].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, W, -2147483646, 0)
	a = m.M
	c = a1
K:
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
	if c == 0 {
		goto m
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	r = m.Env.PyObject_VectorcallMethod(m, a4, b+64, int32(-2147483646), int32(0))
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto i
	}
	E = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		af = E
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto i
	}
	af = ae
M:
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if r == 0 {
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	a5 = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[274])))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if ak == 0 {
		goto N
	}
	a7 = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, e, aj)
	a = m.M
	d = a7
O:
	if d == 0 {
		goto r
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = al + 1
P:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	s = m.Env.PyObject_VectorcallMethod(m, ba, b+64, int32(-2147483647), am)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto j
	}
	F = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		ap = F
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto j
	}
	ap = ao
Q:
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if s == 0 {
		goto r
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		goto s
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		j = at
		goto h
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	j = av
	goto h
o:
	a2 = m.Env.PyObject_VectorcallDict(m, q, W, int32(-2147483646), int32(0))
	a = m.M
	c = a2
	goto K
I:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(D)+85)))
	if aZ&8 == 0 {
		goto o
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(D)+28))
	Y = a0
	goto J
N:
	a8 = m.Env.PyObject_GetAttr(m, e, aj)
	a = m.M
	d = a8
	goto O
r:
	aw = m.G1
	Fn6214(m, aw+11483, 95, aw+2050)
	a = m.M
	j = 0
	goto h
}
func Fn6350(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aH, b, H, aI, o, I, w, J, x, K, aJ, L, aK, y, N, z int32
	var O, p, aL, aM, aN, aO, P, aP, Q, A, B, R, aQ, S, T, C int32
	var h, i, aR, aS, aT, aU, U, k, e, f, aV, aW, aX, V, W, X int32
	var q, D, aY, aZ, a0, Y, Z, a1, a2, c, aa, ab, ac, a3, a4, r int32
	var ad, E, ae, af, ag, ah, ai, a5, aj, a6, ak, a7, a8, d, al, am int32
	var a9, ba, s, an, F, ao, ap, aq, ar, as, at, au, av, aw, ax, G int32
	var j, ay, az, g, aA, aB, l, t, bb, bc, bd, u, aC, aD, v, aE int32
	var aF, aG, n int32
	var be int64
	_, _ = aN, bd
	aH = m.G0
	b = aH - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	H = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aI
	be = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = be
	if l3 == 0 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto b
	}
	if o == 0 {
		goto k
	}
	I = l1 + l2<<2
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 40939
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 24710
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, p+98279, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		goto f
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	aG = m.G1
	Fn6214(m, aG+40728, 97, aG+2050)
	a = m.M
	n = 0
d:
	m.G0 = b + 80
	return n
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == 0 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		goto c
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	if aD != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 40939
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 24710
	bb = m.G10
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, t+98279, b+32)
	a = m.M
	goto b
w:
	l = h + 2
	goto a
x:
	l = h + 3
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto y
	}
	aV = m.G1
	aW = m.G6
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	m.Env.PyErr_SetString(m, aX, aV+46286)
	a = m.M
m:
	ax = m.G1
	Fn6214(m, ax+40728, 98, ax+2050)
	a = m.M
	G = 0
	if e == G {
		g = G
		goto g
	}
	j = G
h:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		g = j
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		g = j
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = j
g:
	if k == 0 {
		n = g
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		n = g
		goto d
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	if aB != 0 {
		n = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	n = g
	goto d
n:
	Q = (2 - l2) & 3
	if Q == 0 {
		C = l2
		goto z
	}
	A = l2
	B = b + 56 + l2<<2
	R = Q
A:
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if aQ == 0 {
		l = A
		goto a
	}
	S = A + 1
	T = R + -1
	if T != 0 {
		A = S
		B = B + 4
		R = T
		goto A
	}
	C = S
z:
	if uint32(l2+1) < 3 {
		goto e
	}
	h = C
	i = b + 56 + C<<2
B:
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if aR == 0 {
		l = h
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aS != 0 {
		goto C
	}
	l = h + 1
	goto a
t:
	aO = m.G1
	P = 0
	aP = Fn6335(m, l3, I, b+64, b+56, l2, o, aO+40939, P)
	a = m.M
	if aP < P {
		goto b
	}
	goto n
k:
	if l2 != 2 {
		goto v
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto e
l:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	aJ = m.G1
	L = 0
	aK = Fn6335(m, l3, I, b+64, b+56, l2, o, aJ+40939, L)
	a = m.M
	if aK < L {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
u:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	goto l
C:
	aT = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aT == 0 {
		goto w
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aU == 0 {
		goto x
	}
	U = h + 4
	if U != 2 {
		h = U
		i = i + 16
		goto B
	}
	goto e
y:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = V + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	W = b + 68
	X = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[271])))
	D = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[272])))
	if D != aY {
		goto I
	}
	Y = 24
J:
	Z = *(*int32)(unsafe.Add(a, uint32(q+Y)))
	if Z == 0 {
		goto o
	}
	a1 = m.T0[Z].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, W, -2147483646, 0)
	a = m.M
	c = a1
K:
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
	if c == 0 {
		goto m
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	r = m.Env.PyObject_VectorcallMethod(m, a4, b+64, int32(-2147483646), int32(0))
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto i
	}
	E = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		af = E
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto i
	}
	af = ae
M:
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if r == 0 {
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	a5 = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[274])))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if ak == 0 {
		goto N
	}
	a7 = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, e, aj)
	a = m.M
	d = a7
O:
	if d == 0 {
		goto r
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = al + 1
P:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	s = m.Env.PyObject_VectorcallMethod(m, ba, b+64, int32(-2147483647), am)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto j
	}
	F = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		ap = F
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto j
	}
	ap = ao
Q:
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if s == 0 {
		goto r
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		goto s
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		j = at
		goto h
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	j = av
	goto h
o:
	a2 = m.Env.PyObject_VectorcallDict(m, q, W, int32(-2147483646), int32(0))
	a = m.M
	c = a2
	goto K
I:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(D)+85)))
	if aZ&8 == 0 {
		goto o
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(D)+28))
	Y = a0
	goto J
N:
	a8 = m.Env.PyObject_GetAttr(m, e, aj)
	a = m.M
	d = a8
	goto O
r:
	aw = m.G1
	Fn6214(m, aw+40728, 99, aw+2050)
	a = m.M
	j = 0
	goto h
}
func Fn6351(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aH, b, H, aI, o, I, w, J, x, K, aJ, L, aK, y, N, z int32
	var O, p, aL, aM, aN, aO, P, aP, Q, A, B, R, aQ, S, T, C int32
	var h, i, aR, aS, aT, aU, U, k, e, f, aV, aW, aX, V, W, X int32
	var q, D, aY, aZ, a0, Y, Z, a1, a2, c, aa, ab, ac, a3, a4, r int32
	var ad, E, ae, af, ag, ah, ai, a5, aj, a6, ak, a7, a8, d, al, am int32
	var a9, ba, s, an, F, ao, ap, aq, ar, as, at, au, av, aw, ax, G int32
	var j, ay, az, g, aA, aB, l, t, bb, bc, bd, u, aC, aD, v, aE int32
	var aF, aG, n int32
	var be int64
	_, _ = aN, bd
	aH = m.G0
	b = aH - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	H = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aI
	be = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = be
	if l3 == 0 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto b
	}
	if o == 0 {
		goto k
	}
	I = l1 + l2<<2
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 73694
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 24710
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, p+98279, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		goto f
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	aG = m.G1
	Fn6214(m, aG+73483, 101, aG+2050)
	a = m.M
	n = 0
d:
	m.G0 = b + 80
	return n
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == 0 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		goto c
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	if aD != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 73694
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 24710
	bb = m.G10
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, t+98279, b+32)
	a = m.M
	goto b
w:
	l = h + 2
	goto a
x:
	l = h + 3
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto y
	}
	aV = m.G1
	aW = m.G6
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	m.Env.PyErr_SetString(m, aX, aV+46286)
	a = m.M
m:
	ax = m.G1
	Fn6214(m, ax+73483, 102, ax+2050)
	a = m.M
	G = 0
	if e == G {
		g = G
		goto g
	}
	j = G
h:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		g = j
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		g = j
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = j
g:
	if k == 0 {
		n = g
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		n = g
		goto d
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	if aB != 0 {
		n = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	n = g
	goto d
n:
	Q = (2 - l2) & 3
	if Q == 0 {
		C = l2
		goto z
	}
	A = l2
	B = b + 56 + l2<<2
	R = Q
A:
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if aQ == 0 {
		l = A
		goto a
	}
	S = A + 1
	T = R + -1
	if T != 0 {
		A = S
		B = B + 4
		R = T
		goto A
	}
	C = S
z:
	if uint32(l2+1) < 3 {
		goto e
	}
	h = C
	i = b + 56 + C<<2
B:
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if aR == 0 {
		l = h
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aS != 0 {
		goto C
	}
	l = h + 1
	goto a
t:
	aO = m.G1
	P = 0
	aP = Fn6335(m, l3, I, b+64, b+56, l2, o, aO+73694, P)
	a = m.M
	if aP < P {
		goto b
	}
	goto n
k:
	if l2 != 2 {
		goto v
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto e
l:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	aJ = m.G1
	L = 0
	aK = Fn6335(m, l3, I, b+64, b+56, l2, o, aJ+73694, L)
	a = m.M
	if aK < L {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
u:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	goto l
C:
	aT = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aT == 0 {
		goto w
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aU == 0 {
		goto x
	}
	U = h + 4
	if U != 2 {
		h = U
		i = i + 16
		goto B
	}
	goto e
y:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = V + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	W = b + 68
	X = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[271])))
	D = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[272])))
	if D != aY {
		goto I
	}
	Y = 24
J:
	Z = *(*int32)(unsafe.Add(a, uint32(q+Y)))
	if Z == 0 {
		goto o
	}
	a1 = m.T0[Z].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, W, -2147483646, 0)
	a = m.M
	c = a1
K:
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
	if c == 0 {
		goto m
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	r = m.Env.PyObject_VectorcallMethod(m, a4, b+64, int32(-2147483646), int32(0))
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto i
	}
	E = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		af = E
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto i
	}
	af = ae
M:
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if r == 0 {
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	a5 = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[274])))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if ak == 0 {
		goto N
	}
	a7 = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, e, aj)
	a = m.M
	d = a7
O:
	if d == 0 {
		goto r
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = al + 1
P:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	s = m.Env.PyObject_VectorcallMethod(m, ba, b+64, int32(-2147483647), am)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto j
	}
	F = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		ap = F
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto j
	}
	ap = ao
Q:
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if s == 0 {
		goto r
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		goto s
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		j = at
		goto h
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	j = av
	goto h
o:
	a2 = m.Env.PyObject_VectorcallDict(m, q, W, int32(-2147483646), int32(0))
	a = m.M
	c = a2
	goto K
I:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(D)+85)))
	if aZ&8 == 0 {
		goto o
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(D)+28))
	Y = a0
	goto J
N:
	a8 = m.Env.PyObject_GetAttr(m, e, aj)
	a = m.M
	d = a8
	goto O
r:
	aw = m.G1
	Fn6214(m, aw+73483, 103, aw+2050)
	a = m.M
	j = 0
	goto h
}
func Fn6359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bx = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[278])))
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
	a6 = Fn6335(m, l3, l1+l2<<2, b+56, b+52, V, H, a5+78436, W)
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
	ai = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[279])))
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
	Fn6214(m, aT+78076, t, aT+2050)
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
	Fn6214(m, a2+78076, 145, a2+2050)
	a = m.M
	v = G
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 78436
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 98896
	bu = m.G10
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, F+98279, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 78436
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 98896
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, x+98279, b)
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
	aD = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[280])))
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
	bn = Fn6237(m, av, bm)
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
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[281])))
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
func Fn7155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	be = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[282])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[283])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l + 32680
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l + 24710
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, l+98279, b+48)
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
	Fn6817(m, ay+32570, 553, ay+2180)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r + 32680
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r + 24710
	bb = m.G10
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, r+98279, b+80)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 50395
	aN = m.G15
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, W+63452, b)
	a = m.M
	d = 0
a:
	Fn6772(m, d)
	a = m.M
	al = m.G1
	Fn6817(m, al+32570, 554, al+2180)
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
	aG = Fn7073(m, l3, L, b+112, C, b+128, l2, k, aF+32680, C)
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
	aB = Fn7073(m, l3, L, b+112, y, b+128, l2, k, aA+32680, y)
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
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y + 22016
		aQ = m.G15
		aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
		aS = m.Env.PyErr_Format(m, aR, Y+63452, b+16)
		a = m.M
		d = 0
		goto a
	}
	aT = m.G5
	if X == aT {
		aU = m.G1
		aV = m.G10
		aW = *(*int32)(unsafe.Add(a, uint32(aV)))
		m.Env.PyErr_SetString(m, aW, aU+67271)
		a = m.M
		d = 0
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if H == 0 {
		Z = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z + 24105
		aX = m.G15
		aY = *(*int32)(unsafe.Add(a, uint32(aX)))
		aZ = m.Env.PyErr_Format(m, aY, Z+63452, b+32)
		a = m.M
		d = 0
		goto a
	}
	a0 = m.G5
	if H == a0 {
		a1 = m.G1
		a2 = m.G10
		a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
		m.Env.PyErr_SetString(m, a3, a1+63402)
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
	a6 = m.Env.Py_EnterRecursiveCall(m, a5+15237)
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
	m.Env.PyErr_SetString(m, ba, a8+46857)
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
func Fn7157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, aM, b, aN, z, A, K, B, aO, aP, i, s, aQ, aR, aS, t int32
	var L, d, C, N, aT, f, aU, aV, u, aW, aX, aY, O, P, D, E int32
	var Q, R, S, T, U, o, l, V, W, c, X, Y, Z, aa, aZ, ab int32
	var a0, ac, a1, a2, g, a3, ad, a4, ae, a5, a6, af, ag, ah, ai, a7 int32
	var F, a8, p, aj, ak, a9, ba, bb, al, am, e, bc, bd, G, H, an int32
	var ao, ap, aq, ar, q, n, as, at, j, au, av, aw, ax, be, ay, bf int32
	var az, bg, bh, aA, aB, aC, aD, aE, v, w, aF, aG, k, aH, bi, I int32
	var x, aI, h, y, aJ, aK, aL, r int32
	var bj int64
	_, _ = aS, aY
	J = 0
	aM = m.G0
	b = aM - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	aN = m.G1
	bj = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[284])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bj
	if l3 == J {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto a
	}
	if z == 0 {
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
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 46849
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 98896
	aW = m.G10
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, u+98279, b)
	a = m.M
a:
	aL = m.G1
	Fn6817(m, aL+46823, 560, aL+2180)
	a = m.M
	r = 0
c:
	m.G0 = b + 64
	return r
k:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	c = Fn6815(m, o, U, V)
	a = m.M
	if l == W {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		goto l
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	if aa != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	if c == 0 {
		goto v
	}
	aZ = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[285])))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if ac == 0 {
		goto w
	}
	a1 = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, d, ab)
	a = m.M
	g = a1
x:
	if g != 0 {
		goto y
	}
	k = 563
b:
	aH = m.G1
	Fn6817(m, aH+46823, k, aH+2180)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	I = bi
	x = 0
z:
	if 1073741823 < I {
		h = x
		goto d
	}
	aI = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		h = x
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = x
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if y == 0 {
		r = h
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aJ {
		r = h
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aK
	if aK != 0 {
		r = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	r = h
	goto c
A:
	D = *(*int32)(unsafe.Add(a, uint32(f)+8))
	E = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Q {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Q + 1
B:
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
C:
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto m
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	U = b + 56
	o = D
	l = E
	V = 1
	goto k
D:
	if i == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
f:
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < N {
		f = C
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = N + 1
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = aT
E:
	aU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aV = m.G43
	if aU == aV {
		goto A
	}
	U = b + 60
	o = f
	l = 0
	V = -2147483648
	goto k
i:
	if l2 != 1 {
		goto u
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	d = t
	goto f
j:
	B = 0
	aO = m.G1
	aP = Fn7073(m, l3, l1+l2<<2, b+56, B, b+52, l2, z, aO+46849, B)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aP < B {
		goto D
	}
	if l2 != 0 {
		d = i
		goto f
	}
	if i != 0 {
		d = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 46849
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 98896
	aQ = m.G10
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, s+98279, b+32)
	a = m.M
	goto a
t:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	goto j
n:
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		k = w
		goto b
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aG
	if aG != 0 {
		k = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	k = w
	goto b
g:
	bc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bd = m.G43
	if bc == bd {
		goto H
	}
	ar = b + 60
	q = e
	n = 0
	as = -2147483648
I:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	j = Fn6815(m, q, ar, as)
	a = m.M
	if n == at {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < au {
		goto h
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	if av != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aw {
		goto o
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ax
	if ax != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	if j != 0 {
		goto J
	}
	k = 564
	goto b
v:
	am = m.G1
	Fn6817(m, am+46823, 562, am+2180)
	a = m.M
	h = 0
	goto d
w:
	a2 = m.Env.PyObject_GetAttr(m, d, ab)
	a = m.M
	g = a2
	goto x
y:
	a3 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[285])))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(a4)+76))
	if ae == 0 {
		goto K
	}
	a5 = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, c, ad, g)
	a = m.M
	af = a5
L:
	if 0 <= af {
		goto M
	}
	v = g
	w = 563
	goto n
K:
	a6 = m.Env.PyObject_SetAttr(m, c, ad, g)
	a = m.M
	af = a6
	goto L
M:
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	if ah != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	ai = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[286])))
	F = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[287])))
	a8 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, a7, F, a8)
	a = m.M
	if p == 0 {
		goto N
	}
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aj {
		e = p
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aj + 1
	e = p
	goto g
N:
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto q
	}
	a9 = m.G11
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_GivenExceptionMatches(m, ak, ba)
	a = m.M
	if bb != 0 {
		goto O
	}
	k = 564
	goto b
q:
	al = Fn6820(m, F)
	a = m.M
	if al != 0 {
		e = al
		goto g
	}
	k = 564
	goto b
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
H:
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	an = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < an {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = an + 1
P:
	ao = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ao {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ao + 1
Q:
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		goto r
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	ar = b + 56
	q = G
	n = H
	as = 1
	goto I
J:
	be = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[285])))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bf)+76))
	if az == 0 {
		goto R
	}
	bg = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, d, ay, j)
	a = m.M
	aA = bg
S:
	if 0 <= aA {
		goto T
	}
	v = j
	w = 564
	goto n
R:
	bh = m.Env.PyObject_SetAttr(m, d, ay, j)
	a = m.M
	aA = bh
	goto S
T:
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(aD <= 1073741823) {
		h = c
		goto d
	}
	aE = aD + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	I = aE
	x = c
	goto z
}
func Fn7897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aC, b, J, aD, r, K, B, L, C, N, aE, aF, D, O, E, P int32
	var s, aG, aH, aI, aJ, aK, Q, F, G, R, aL, S, T, H, i, j int32
	var aM, aN, aO, aP, U, aQ, V, c, d, aR, W, aS, aT, g, X, Y int32
	var Z, aU, aV, aa, aW, aX, aY, t, aZ, k, a0, ab, ac, a1, l, ad int32
	var a2, a3, e, ae, af, ag, a4, a5, ah, a6, a7, a8, a9, ba, ai, aj int32
	var ak, al, am, an, ao, bb, bc, bd, be, u, n, o, ap, aq, f, ar int32
	var I, as, v, w, at, au, h, x, av, aw, p, y, bf, bg, bh, z int32
	var ax, ay, A, az, aA, aB, q int32
	var bi int64
	_, _, _ = aI, a9, bh
	aC = m.G0
	b = aC - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	J = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aD
	bi = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[289])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bi
	if l3 == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto d
	}
	if r == 0 {
		goto j
	}
	K = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto k
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s + 89660
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s + 24710
	aG = m.G10
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, s+98279, b+16)
	a = m.M
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if A == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < az {
		goto h
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aA
	if aA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	aB = m.G1
	Fn7806(m, aB+89629, 77, aB+1614)
	a = m.M
	q = 0
f:
	m.G0 = b + 96
	return q
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ax {
		goto e
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ay
	if ay != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y + 89660
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y + 24710
	bf = m.G10
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, y+98279, b+48)
	a = m.M
	goto d
y:
	p = i + 2
	goto b
z:
	p = i + 3
	goto b
g:
	aQ = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[290])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+92))
	d = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aR)+72))
	if W == 0 {
		goto A
	}
	aS = m.T0[W].(func(*base.Module, int32, int32) int32)(m, d, V)
	a = m.M
	g = aS
B:
	if g != 0 {
		goto C
	}
	f = 78
a:
	ar = m.G1
	Fn7806(m, ar+89629, f, ar+1614)
	a = m.M
	I = 0
	as = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if as == I {
		h = I
		goto i
	}
	v = as
	w = I
D:
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < at {
		h = w
		goto i
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = au
	if au != 0 {
		h = w
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	h = w
i:
	x = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if x == 0 {
		q = h
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < av {
		q = h
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aw
	if aw != 0 {
		q = h
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	q = h
	goto f
l:
	Q = (2 - l2) & 3
	if Q == 0 {
		H = l2
		goto E
	}
	F = l2
	G = b + 88 + l2<<2
	R = Q
F:
	aL = *(*int32)(unsafe.Add(a, uint32(G)))
	if aL == 0 {
		p = F
		goto b
	}
	S = F + 1
	T = R + -1
	if T != 0 {
		F = S
		G = G + 4
		R = T
		goto F
	}
	H = S
E:
	if uint32(l2+1) < 3 {
		goto g
	}
	i = H
	j = b + 88 + H<<2
G:
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	if aM == 0 {
		p = i
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aN != 0 {
		goto H
	}
	p = i + 1
	goto b
v:
	aJ = m.G1
	aK = Fn7891(m, l3, K, b+72, b+88, l2, r, aJ+89660)
	a = m.M
	if aK < 0 {
		goto d
	}
	goto l
j:
	if l2 != 2 {
		goto x
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = O + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < P {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = P + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	goto g
k:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < N {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = N + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	aE = m.G1
	aF = Fn7891(m, l3, K, b+72, b+88, l2, r, aE+89660)
	a = m.M
	if aF < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto l
w:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = B
	goto k
H:
	aO = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aO == 0 {
		goto y
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if aP == 0 {
		goto z
	}
	U = i + 4
	if U != 2 {
		i = U
		j = j + 16
		goto G
	}
	goto g
A:
	aT = m.Env.PyObject_GetAttr(m, d, V)
	a = m.M
	g = aT
	goto B
C:
	X = m.Env.PySequence_Contains(m, g, c)
	a = m.M
	if 0 <= X {
		goto M
	}
	n = 78
	o = g
m:
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		f = n
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aq
	if aq != 0 {
		f = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	f = n
	goto a
M:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		goto n
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if X != 1 {
		goto N
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+87)))
	if aV&1 == 0 {
		goto O
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aa) {
		goto P
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = aW * (1 - aa&3)
o:
	if t != -1 {
		goto p
	}
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto p
	}
	f = 79
	goto a
q:
	n = 81
	o = e
	goto m
c:
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+52))
	an = *(*int32)(unsafe.Add(a, uint32(al)+56))
	if an == 0 {
		goto r
	}
	ao = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if ao == 0 {
		goto r
	}
	bb = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	u = bb
s:
	if u != 0 {
		v = d
		w = u
		goto D
	}
	f = 82
	goto a
t:
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto c
N:
	a1 = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[291])))
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ad + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	e = m.Env.PyObject_VectorcallMethod(m, a3, b+72, int32(-2147483646), int32(0))
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		goto u
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	if af != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	if e != 0 {
		goto R
	}
	f = 81
	goto a
O:
	aY = Fn7898(m, c)
	a = m.M
	t = aY
	goto o
P:
	aX = m.Env.PyLong_AsLong(m, c)
	a = m.M
	t = aX
	goto o
p:
	k = m.Env.PyUnicode_FromOrdinal(m, t)
	a = m.M
	if k == 0 {
		f = 79
		goto a
	}
	a0 = m.Env.PyObject_SetItem(m, d, c, k)
	a = m.M
	if !(0 <= a0) {
		n = 79
		o = k
		goto m
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	if ac == 0 {
		ak = k
		goto t
	}
	goto c
R:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a4 = m.G17
	if ag == a4 {
		goto S
	}
	a5 = m.G5
	if e != a5 {
		ah = m.G1
		a6 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = ah + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6
		a7 = m.G10
		a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
		a9 = m.Env.PyErr_Format(m, a8, ah+24481, b)
		a = m.M
		goto q
	}
S:
	ba = m.Env.PyObject_SetItem(m, d, c, e)
	a = m.M
	if ba < 0 {
		goto q
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto c
	}
	ak = e
	goto t
r:
	if am == 0 {
		goto T
	}
	bc = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if bc != 0 {
		bd = Fn7899(m, d, c)
		a = m.M
		u = bd
		goto s
	}
T:
	be = Fn7900(m, d, c)
	a = m.M
	u = be
	goto s
}
func Fn8146(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, aI, b, aJ, C, D, R, E, aK, aL, r, v, aM, aN, aO, w int32
	var S, l, F, e, T, aP, aQ, U, x, aR, aS, aT, V, W, X, Y int32
	var y, aU, Z, G, d, z, h, f, aV, aW, aa, aX, H, ab, I, ac int32
	var J, ad, K, ae, af, aY, aZ, a0, ag, ah, ai, aj, L, A, c, ak int32
	var al, a1, am, a2, an, a3, a4, g, a5, s, a6, a7, N, a8, a9, ba int32
	var i, bb, bc, bd, be, bf, O, ao, ap, bg, t, aq, ar, bh, as, bi int32
	var at, bj, bk, n, bl, P, bm, bn, au, av, o, p, aw, ax, j, k int32
	var ay, az, aA, aB, aC, aD, aE, q, B, aF, aG, aH, u int32
	var bo int64
	_, _ = aO, aT
	Q = 0
	aI = m.G0
	b = aI - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	aJ = m.G1
	bo = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bo
	if l3 == Q {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto a
	}
	if C == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 17289
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 98896
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, x+98279, b)
	a = m.M
a:
	aH = m.G1
	Fn7966(m, aH+17107, 210, aH+1698)
	a = m.M
	u = 0
f:
	m.G0 = b + 80
	return u
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		u = q
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aF {
		u = q
		goto f
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aG
	if aG != 0 {
		u = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	u = q
	goto f
d:
	aE = m.G1
	Fn7966(m, aE+17107, 212, aE+1698)
	a = m.M
	q = F
	goto c
b:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto q
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	if k == 0 {
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		goto j
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	if aB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	if j == 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto d
k:
	h = G
	f = 0
l:
	if z != 0 {
		goto B
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aW = m.G20
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aV != aW {
		goto C
	}
	if aa <= h {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = *(*int32)(unsafe.Add(a, uint32(aX+h<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if ab < 1073741824 {
		J = H
		ad = ab
		goto r
	}
	K = H
s:
	A = h + 1
	c = K
D:
	if f == 0 {
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto m
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	a1 = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[294])))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if an == 0 {
		goto E
	}
	a3 = m.T0[an].(func(*base.Module, int32, int32) int32)(m, c, am)
	a = m.M
	g = a3
F:
	if g != 0 {
		goto G
	}
	o = c
	p = 0
e:
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aw {
		j = p
		k = d
		goto b
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ax
	if ax != 0 {
		j = p
		k = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	j = p
	k = d
	goto b
H:
	Y = 0
	y = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if y != 0 {
		goto I
	}
	j = Y
	k = 0
	goto b
J:
	*(*int32)(unsafe.Add(a, uint32(l))) = U + 1
	X = 0
	G = X
	d = l
	z = X
	goto k
K:
	if r == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < V {
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = W
	if W != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto a
n:
	F = 0
	e = m.Env.PyList_New(m, F)
	a = m.M
	if e == F {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aP = m.G20
	if T == aP {
		goto L
	}
	aQ = m.G21
	if T != aQ {
		goto H
	}
L:
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if U <= 1073741823 {
		goto J
	}
	G = 0
	d = l
	z = 0
	goto k
o:
	if l2 != 1 {
		goto A
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < S {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = S + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	l = w
	goto n
p:
	E = 0
	aK = m.G1
	aL = Fn8112(m, l3, l1+l2<<2, b+64, E, b+76, l2, C, aK+17289, E)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aL < E {
		goto K
	}
	if l2 != 0 {
		l = r
		goto n
	}
	if r != 0 {
		l = r
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 17289
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 98896
	aM = m.G10
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, v+98279, b+32)
	a = m.M
	goto a
z:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto p
I:
	aU = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(aU)+112))
	if Z == 0 {
		j = Y
		k = y
		goto b
	}
	G = -1
	d = y
	z = Z
	goto k
t:
	o = c
	p = n
	goto e
O:
	L = 0
	if f == L {
		j = L
		k = d
		goto b
	}
	o = f
	p = L
	goto e
g:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto u
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	if f != 0 {
		goto P
	}
	q = e
	goto c
B:
	ae = m.T0[z].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if ae != 0 {
		A = h
		c = ae
		goto D
	}
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto g
	}
	aY = m.G22
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = Fn7990(m, af, aZ)
	a = m.M
	if a0 == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
r:
	*(*int32)(unsafe.Add(a, uint32(J))) = ad + 1
	K = J
	goto s
C:
	if aa <= h {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(d+16+h<<2)))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		K = I
		goto s
	}
	J = I
	ad = ac
	goto r
P:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(ai <= 1073741823) {
		q = e
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		q = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = e
	goto c
E:
	a4 = m.Env.PyObject_GetAttr(m, c, am)
	a = m.M
	g = a4
	goto F
G:
	a5 = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[295])))
	a6 = m.G5
	if s != a6 {
		goto Q
	}
	a7 = m.G5
	if g != a7 {
		goto h
	}
	t = 1
i:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto v
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	if t == 0 {
		h = A
		f = c
		goto l
	}
	bh = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[296])))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if at == 0 {
		goto R
	}
	bj = m.T0[at].(func(*base.Module, int32, int32) int32)(m, c, as)
	a = m.M
	n = bj
S:
	if n != 0 {
		goto T
	}
	o = c
	p = 0
	goto e
U:
	bg = m.Env.PyUnicode_Equal(m, g, s)
	a = m.M
	t = base.B2i32(bg != 0)
	goto i
h:
	i = m.Env.PyObject_RichCompare(m, g, s, int32(2))
	a = m.M
	if i == 0 {
		o = c
		p = g
		goto e
	}
	bb = m.G31
	if i == bb {
		goto w
	}
	bc = m.G30
	if i == bc {
		goto w
	}
	bd = m.G5
	if i != bd {
		goto V
	}
w:
	be = m.G31
	O = base.B2i32(i == be)
W:
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		goto x
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	if ap != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	if 0 <= O {
		t = O
		goto i
	}
	o = c
	p = g
	goto e
Q:
	N = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a8 = m.G35
	if N == a8 {
		goto h
	}
	a9 = m.G36
	if N != a9 {
		goto X
	}
	if g != s {
		goto h
	}
	t = 1
	goto i
X:
	ba = m.G17
	if N != ba {
		goto h
	}
	if g != s {
		goto U
	}
	t = 1
	goto i
V:
	bf = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	O = bf
	goto W
R:
	bk = m.Env.PyObject_GetAttr(m, c, as)
	a = m.M
	n = bk
	goto S
T:
	bl = *(*int32)(unsafe.Add(a, uint32(e)+16))
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if !(bl <= P) {
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = P + 1
		bm = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(bm+P<<2))) = n
		h = A
		f = c
		goto l
	}
	bn = m.Env.PyList_Append(m, e, n)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < au {
		goto y
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	if av != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	if bn == 0 {
		h = A
		f = c
		goto l
	}
	goto t
	goto t
}
func Fn8157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aH, b, Q, aI, t, R, B, S, C, T, D, aJ, aK, E, U, F int32
	var V, u, aL, aM, aN, G, aO, aP, W, H, I, X, aQ, Y, Z, J int32
	var h, i, aR, aS, aT, aU, aa, aV, ab, c, aW, ac, aX, aY, d, K int32
	var L, aZ, p, a0, a1, N, a2, a3, a4, f, a5, a6, a7, a8, a9, O int32
	var ad, ae, af, ba, q, ag, ah, ai, bb, aj, ak, bc, al, am, P, g int32
	var an, ao, bd, be, j, ap, aq, ar, bf, bg, k, as, at, au, bh, bi int32
	var v, av, aw, l, n, o, ax, e, w, ay, az, x, aA, aB, r, y int32
	var bj, bk, bl, z, aC, aD, A, aE, aF, aG, s int32
	var bm int64
	_, _ = aN, bl
	aH = m.G0
	b = aH - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	Q = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	bm = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bm
	if l3 == 0 {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto d
	}
	if t == 0 {
		goto n
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto o
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 58411
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 24710
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, u+98279, b)
	a = m.M
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aE {
		goto j
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aF
	if aF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	aG = m.G1
	Fn7966(m, aG+58353, 296, aG+1698)
	a = m.M
	s = 0
f:
	m.G0 = b + 80
	return s
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aC {
		goto e
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aD
	if aD != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 58411
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 24710
	bj = m.G10
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, y+98279, b+32)
	a = m.M
	goto d
y:
	r = h + 2
	goto c
z:
	r = h + 3
	goto c
g:
	aV = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[294])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	if ac == 0 {
		goto A
	}
	aX = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, c, ab)
	a = m.M
	d = aX
B:
	K = 0
	L = 297
	if d == K {
		P = L
		goto k
	}
	aZ = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[295])))
	a0 = m.G5
	if p != a0 {
		goto C
	}
	a1 = m.G5
	if d != a1 {
		goto h
	}
	q = 1
i:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if q == 0 {
		goto D
	}
	bb = m.G17
	if ai != bb {
		goto E
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
	e = c
a:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto l
	}
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ay {
		goto l
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = az
	if az != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		s = e
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aA {
		s = e
		goto f
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aB
	if aB != 0 {
		s = e
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	s = e
	goto f
q:
	W = (2 - l2) & 3
	if W == 0 {
		J = l2
		goto F
	}
	H = l2
	I = b + 72 + l2<<2
	X = W
G:
	aQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if aQ == 0 {
		r = H
		goto c
	}
	Y = H + 1
	Z = X + -1
	if Z != 0 {
		H = Y
		I = I + 4
		X = Z
		goto G
	}
	J = Y
F:
	if uint32(l2+1) < 3 {
		goto g
	}
	h = J
	i = b + 72 + J<<2
H:
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if aR == 0 {
		r = h
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aS != 0 {
		goto I
	}
	r = h + 1
	goto c
v:
	G = 0
	aO = m.G1
	aP = Fn8112(m, l3, R, b+56, G, b+72, l2, t, aO+58411, G)
	a = m.M
	if aP < G {
		goto d
	}
	goto q
n:
	if l2 != 2 {
		goto x
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto g
o:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = 0
	aJ = m.G1
	aK = Fn8112(m, l3, R, b+56, D, b+72, l2, t, aJ+58411, D)
	a = m.M
	if aK < D {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto q
w:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto o
I:
	aT = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aT == 0 {
		goto y
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aU == 0 {
		goto z
	}
	aa = h + 4
	if aa != 2 {
		h = aa
		i = i + 16
		goto H
	}
	goto g
A:
	aY = m.Env.PyObject_GetAttr(m, c, ab)
	a = m.M
	d = aY
	goto B
b:
	Fn7932(m, o)
	a = m.M
	Fn7932(m, l)
	a = m.M
	ax = m.G1
	Fn7966(m, ax+58353, n, ax+1698)
	a = m.M
	e = 0
	goto a
m:
	an = 299
	ao = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[299])))
	be = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[300])))
	j = m.Env.PyUnicode_Replace(m, g, bd, be, int32(-1))
	a = m.M
	if j != 0 {
		goto N
	}
	l = 0
	n = an
	o = g
	goto b
k:
	l = 0
	n = P
	o = K
	goto b
O:
	ba = m.Env.PyUnicode_Equal(m, d, p)
	a = m.M
	q = base.B2i32(ba != 0)
	goto i
h:
	f = m.Env.PyObject_RichCompare(m, d, p, int32(2))
	a = m.M
	if f != 0 {
		goto P
	}
	l = 0
	n = L
	o = d
	goto b
C:
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a2 = m.G35
	if N == a2 {
		goto h
	}
	a3 = m.G36
	if N != a3 {
		goto Q
	}
	if d != p {
		goto h
	}
	q = 1
	goto i
Q:
	a4 = m.G17
	if N != a4 {
		goto h
	}
	if d != p {
		goto O
	}
	q = 1
	goto i
P:
	a5 = m.G31
	if f == a5 {
		goto r
	}
	a6 = m.G30
	if f == a6 {
		goto r
	}
	a7 = m.G5
	if f != a7 {
		goto R
	}
r:
	a8 = m.G31
	O = base.B2i32(f == a8)
S:
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto s
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	af = 0
	if af <= O {
		q = O
		goto i
	}
	l = af
	n = L
	o = d
	goto b
R:
	a9 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	O = a9
	goto S
D:
	bc = m.G17
	if ai != bc {
		goto T
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		g = c
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = al + 1
	g = c
	goto m
E:
	ak = m.Env.PyObject_Str(m, c)
	a = m.M
	if ak != 0 {
		e = ak
		goto a
	}
	P = 298
	goto k
T:
	am = m.Env.PyObject_Str(m, c)
	a = m.M
	if am != 0 {
		g = am
		goto m
	}
	P = 299
	goto k
N:
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto t
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	if aq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	ar = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[301])))
	bg = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[302])))
	k = m.Env.PyUnicode_Replace(m, j, bf, bg, int32(-1))
	a = m.M
	if k == 0 {
		l = j
		n = an
		o = K
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		goto u
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	au = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[303])))
	bi = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[304])))
	v = m.Env.PyUnicode_Replace(m, k, bh, bi, int32(-1))
	a = m.M
	if v == 0 {
		l = 0
		n = 300
		o = k
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < av {
		e = v
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aw
	if aw != 0 {
		e = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = v
	goto a
}
func Fn8168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, ay, b, az, C, D, Q, E, aA, aB, o, y, aC, aD, aE, z int32
	var R, l, F, G, n, A, aF, aG, aH, S, T, aI, U, aJ, V, aK int32
	var aL, c, W, X, aM, t, aN, aO, H, aP, aQ, aR, j, aS, aT, aU int32
	var aV, aW, I, Y, Z, aa, aX, u, ab, ac, p, h, ad, J, aY, B int32
	var aZ, ae, a0, af, a1, a2, d, ag, ah, a3, v, a4, a5, K, a6, a7 int32
	var a8, k, a9, ba, bb, bc, bd, L, ai, aj, ak, be, w, al, am, s int32
	var i, an, N, bf, ao, bg, ap, bh, aq, bi, bj, O, ar, as, at, au int32
	var e, f, g, av, bk, q, r, aw, ax, x int32
	var bl int64
	_, _ = aE, aH
	P = 0
	ay = m.G0
	b = ay - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	az = m.G1
	bl = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
	if l3 == P {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto b
	}
	if C == 0 {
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
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 22485
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 98896
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, A+98279, b)
	a = m.M
b:
	at = m.G1
	Fn7966(m, at+22403, 347, at+1698)
	a = m.M
	x = 0
c:
	m.G0 = b + 80
	return x
d:
	if q == 0 {
		x = r
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aw {
		x = r
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ax
	if ax != 0 {
		x = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	x = r
	goto c
a:
	Fn7932(m, e)
	a = m.M
	Fn7932(m, f)
	a = m.M
	av = m.G1
	Fn7966(m, av+22403, g, av+1698)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(b)+76))
	q = bk
	r = F
	goto d
l:
	e = 0
	f = au
	g = G
	goto a
x:
	aI = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[294])))
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aJ)+72))
	if V == 0 {
		goto y
	}
	aK = m.T0[V].(func(*base.Module, int32, int32) int32)(m, n, U)
	a = m.M
	c = aK
z:
	if c != 0 {
		goto A
	}
	e = n
	f = 0
	g = G
	goto a
B:
	if o == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
i:
	F = 0
	G = 349
	n = Fn8133(m, l, F, F)
	a = m.M
	if n != 0 {
		goto x
	}
	au = 0
	goto l
j:
	if l2 != 1 {
		goto w
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	l = z
	goto i
k:
	E = 0
	aA = m.G1
	aB = Fn8112(m, l3, l1+l2<<2, b+64, E, b+76, l2, C, aA+22485, E)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aB < E {
		goto B
	}
	if l2 != 0 {
		l = o
		goto i
	}
	if o != 0 {
		l = o
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 22485
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 98896
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, y+98279, b+32)
	a = m.M
	goto b
v:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto k
y:
	aL = m.Env.PyObject_GetAttr(m, n, U)
	a = m.M
	c = aL
	goto z
A:
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		goto m
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	if X != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	aM = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[305])))
	aN = m.G5
	if t != aN {
		goto E
	}
	aO = m.G5
	if c != aO {
		goto e
	}
	u = 1
f:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	p = 0
	h = Fn8133(m, l, p, p)
	a = m.M
	if u == p {
		goto F
	}
	ad = 350
	if h != 0 {
		goto G
	}
	e = p
	f = 0
	g = ad
	goto a
H:
	aX = m.Env.PyUnicode_Equal(m, c, t)
	a = m.M
	u = base.B2i32(aX != 0)
	goto f
e:
	j = m.Env.PyObject_RichCompare(m, c, t, int32(2))
	a = m.M
	if j == 0 {
		au = c
		goto l
	}
	aS = m.G31
	if j == aS {
		goto o
	}
	aT = m.G30
	if j == aT {
		goto o
	}
	aU = m.G5
	if j != aU {
		goto I
	}
o:
	aV = m.G31
	I = base.B2i32(j == aV)
J:
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		goto p
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	aa = 0
	if I < aa {
		e = aa
		f = c
		g = G
		goto a
	}
	u = I
	goto f
E:
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = m.G35
	if H == aP {
		goto e
	}
	aQ = m.G36
	if H != aQ {
		goto K
	}
	if c != t {
		goto e
	}
	u = 1
	goto f
K:
	aR = m.G17
	if H != aR {
		goto e
	}
	if c != t {
		goto H
	}
	u = 1
	goto f
I:
	aW = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	I = aW
	goto J
F:
	B = 351
	if h != 0 {
		goto L
	}
	e = p
	f = 0
	g = B
	goto a
G:
	J = m.Env.PyList_New(m, int32(1))
	a = m.M
	if J == 0 {
		e = p
		f = h
		g = ad
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(aY))) = h
	q = l
	r = J
	goto d
L:
	aZ = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[294])))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if af == 0 {
		goto M
	}
	a1 = m.T0[af].(func(*base.Module, int32, int32) int32)(m, h, ae)
	a = m.M
	d = a1
N:
	if d != 0 {
		goto O
	}
	e = h
	f = 0
	g = B
	goto a
M:
	a2 = m.Env.PyObject_GetAttr(m, h, ae)
	a = m.M
	d = a2
	goto N
O:
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	a3 = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[306])))
	a4 = m.G5
	if v != a4 {
		goto P
	}
	a5 = m.G5
	if d != a5 {
		goto g
	}
	w = 1
h:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto r
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	s = 0
	i = Fn8133(m, l, s, s)
	a = m.M
	if w == s {
		goto Q
	}
	an = 352
	if i != 0 {
		goto R
	}
	e = s
	f = 0
	g = an
	goto a
S:
	be = m.Env.PyUnicode_Equal(m, d, v)
	a = m.M
	w = base.B2i32(be != 0)
	goto h
g:
	k = m.Env.PyObject_RichCompare(m, d, v, int32(2))
	a = m.M
	if k == 0 {
		e = p
		f = d
		g = B
		goto a
	}
	a9 = m.G31
	if k == a9 {
		goto s
	}
	ba = m.G30
	if k == ba {
		goto s
	}
	bb = m.G5
	if k != bb {
		goto T
	}
s:
	bc = m.G31
	L = base.B2i32(k == bc)
U:
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ai {
		goto t
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aj
	if aj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	ak = 0
	if L < ak {
		e = ak
		f = d
		g = B
		goto a
	}
	w = L
	goto h
P:
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a6 = m.G35
	if K == a6 {
		goto g
	}
	a7 = m.G36
	if K != a7 {
		goto V
	}
	if d != v {
		goto g
	}
	w = 1
	goto h
V:
	a8 = m.G17
	if K != a8 {
		goto g
	}
	if d != v {
		goto S
	}
	w = 1
	goto h
T:
	bd = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	L = bd
	goto U
Q:
	ao = 353
	if i != 0 {
		goto W
	}
	e = s
	f = 0
	g = ao
	goto a
R:
	N = m.Env.PyList_New(m, int32(1))
	a = m.M
	if N == 0 {
		e = s
		f = i
		g = an
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(N)+12))
	*(*int32)(unsafe.Add(a, uint32(bf))) = i
	q = l
	r = N
	goto d
W:
	bg = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[307])))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if aq == 0 {
		goto X
	}
	bi = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, i, ap)
	a = m.M
	O = bi
Y:
	if O != 0 {
		goto Z
	}
	e = i
	f = 0
	g = ao
	goto a
X:
	bj = m.Env.PyObject_GetAttr(m, i, ap)
	a = m.M
	O = bj
	goto Y
Z:
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ar {
		goto u
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = as
	if as != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	q = l
	r = O
	goto d
}
func Fn8186(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, aI, b, aJ, C, D, R, E, aK, aL, r, v, aM, aN, aO, w int32
	var S, l, F, e, T, aP, aQ, U, x, aR, aS, aT, V, W, X, Y int32
	var y, aU, Z, G, d, z, h, f, aV, aW, aa, aX, H, ab, I, ac int32
	var J, ad, K, ae, af, aY, aZ, a0, ag, ah, ai, aj, L, A, c, ak int32
	var al, a1, am, a2, an, a3, a4, g, a5, s, a6, a7, N, a8, a9, ba int32
	var i, bb, bc, bd, be, bf, O, ao, ap, bg, t, aq, ar, bh, as, bi int32
	var at, bj, bk, n, bl, P, bm, bn, au, av, o, p, aw, ax, j, k int32
	var ay, az, aA, aB, aC, aD, aE, q, B, aF, aG, aH, u int32
	var bo int64
	_, _ = aO, aT
	Q = 0
	aI = m.G0
	b = aI - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	aJ = m.G1
	bo = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bo
	if l3 == Q {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto a
	}
	if C == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 20537
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 98896
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, x+98279, b)
	a = m.M
a:
	aH = m.G1
	Fn7966(m, aH+20501, 473, aH+1698)
	a = m.M
	u = 0
f:
	m.G0 = b + 80
	return u
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		u = q
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aF {
		u = q
		goto f
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aG
	if aG != 0 {
		u = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	u = q
	goto f
d:
	aE = m.G1
	Fn7966(m, aE+20501, 475, aE+1698)
	a = m.M
	q = F
	goto c
b:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto q
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	if k == 0 {
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		goto j
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	if aB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	if j == 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto d
k:
	h = G
	f = 0
l:
	if z != 0 {
		goto B
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aW = m.G20
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aV != aW {
		goto C
	}
	if aa <= h {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = *(*int32)(unsafe.Add(a, uint32(aX+h<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if ab < 1073741824 {
		J = H
		ad = ab
		goto r
	}
	K = H
s:
	A = h + 1
	c = K
D:
	if f == 0 {
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto m
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	a1 = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[294])))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if an == 0 {
		goto E
	}
	a3 = m.T0[an].(func(*base.Module, int32, int32) int32)(m, c, am)
	a = m.M
	g = a3
F:
	if g != 0 {
		goto G
	}
	o = c
	p = 0
e:
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aw {
		j = p
		k = d
		goto b
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ax
	if ax != 0 {
		j = p
		k = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	j = p
	k = d
	goto b
H:
	Y = 0
	y = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if y != 0 {
		goto I
	}
	j = Y
	k = 0
	goto b
J:
	*(*int32)(unsafe.Add(a, uint32(l))) = U + 1
	X = 0
	G = X
	d = l
	z = X
	goto k
K:
	if r == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < V {
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = W
	if W != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto a
n:
	F = 0
	e = m.Env.PyList_New(m, F)
	a = m.M
	if e == F {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aP = m.G20
	if T == aP {
		goto L
	}
	aQ = m.G21
	if T != aQ {
		goto H
	}
L:
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if U <= 1073741823 {
		goto J
	}
	G = 0
	d = l
	z = 0
	goto k
o:
	if l2 != 1 {
		goto A
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < S {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = S + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	l = w
	goto n
p:
	E = 0
	aK = m.G1
	aL = Fn8112(m, l3, l1+l2<<2, b+64, E, b+76, l2, C, aK+20537, E)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aL < E {
		goto K
	}
	if l2 != 0 {
		l = r
		goto n
	}
	if r != 0 {
		l = r
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 20537
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 98896
	aM = m.G10
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, v+98279, b+32)
	a = m.M
	goto a
z:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto p
I:
	aU = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(aU)+112))
	if Z == 0 {
		j = Y
		k = y
		goto b
	}
	G = -1
	d = y
	z = Z
	goto k
t:
	o = c
	p = n
	goto e
O:
	L = 0
	if f == L {
		j = L
		k = d
		goto b
	}
	o = f
	p = L
	goto e
g:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto u
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	if f != 0 {
		goto P
	}
	q = e
	goto c
B:
	ae = m.T0[z].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if ae != 0 {
		A = h
		c = ae
		goto D
	}
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto g
	}
	aY = m.G22
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = Fn7990(m, af, aZ)
	a = m.M
	if a0 == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
r:
	*(*int32)(unsafe.Add(a, uint32(J))) = ad + 1
	K = J
	goto s
C:
	if aa <= h {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(d+16+h<<2)))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		K = I
		goto s
	}
	J = I
	ad = ac
	goto r
P:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(ai <= 1073741823) {
		q = e
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		q = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = e
	goto c
E:
	a4 = m.Env.PyObject_GetAttr(m, c, am)
	a = m.M
	g = a4
	goto F
G:
	a5 = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[308])))
	a6 = m.G5
	if s != a6 {
		goto Q
	}
	a7 = m.G5
	if g != a7 {
		goto h
	}
	t = 1
i:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto v
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	if t == 0 {
		h = A
		f = c
		goto l
	}
	bh = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[308])))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if at == 0 {
		goto R
	}
	bj = m.T0[at].(func(*base.Module, int32, int32) int32)(m, c, as)
	a = m.M
	n = bj
S:
	if n != 0 {
		goto T
	}
	o = c
	p = 0
	goto e
U:
	bg = m.Env.PyUnicode_Equal(m, g, s)
	a = m.M
	t = base.B2i32(bg != 0)
	goto i
h:
	i = m.Env.PyObject_RichCompare(m, g, s, int32(2))
	a = m.M
	if i == 0 {
		o = c
		p = g
		goto e
	}
	bb = m.G31
	if i == bb {
		goto w
	}
	bc = m.G30
	if i == bc {
		goto w
	}
	bd = m.G5
	if i != bd {
		goto V
	}
w:
	be = m.G31
	O = base.B2i32(i == be)
W:
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		goto x
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	if ap != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	if 0 <= O {
		t = O
		goto i
	}
	o = c
	p = g
	goto e
Q:
	N = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a8 = m.G35
	if N == a8 {
		goto h
	}
	a9 = m.G36
	if N != a9 {
		goto X
	}
	if g != s {
		goto h
	}
	t = 1
	goto i
X:
	ba = m.G17
	if N != ba {
		goto h
	}
	if g != s {
		goto U
	}
	t = 1
	goto i
V:
	bf = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	O = bf
	goto W
R:
	bk = m.Env.PyObject_GetAttr(m, c, as)
	a = m.M
	n = bk
	goto S
T:
	bl = *(*int32)(unsafe.Add(a, uint32(e)+16))
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if !(bl <= P) {
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = P + 1
		bm = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(bm+P<<2))) = n
		h = A
		f = c
		goto l
	}
	bn = m.Env.PyList_Append(m, e, n)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < au {
		goto y
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	if av != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	if bn == 0 {
		h = A
		f = c
		goto l
	}
	goto t
	goto t
}
func Fn8231(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, aU, b, aV, K, L, aa, N, aW, aX, i, z, aY, aZ, a0, A int32
	var ab, O, ac, a1, a2, f, B, a3, a4, a5, ad, ae, af, a6, a7, ag int32
	var ah, ai, aj, ak, C, a8, al, a9, D, P, E, F, am, G, c, s int32
	var j, h, ba, bb, an, bc, Q, ao, R, ap, S, aq, T, ar, as, bd int32
	var be, bf, at, au, av, aw, d, ax, ay, bg, az, bh, aA, bi, bj, e int32
	var bk, t, bl, bm, U, bn, bo, bp, aB, g, bq, br, bs, bt, bu, V int32
	var aC, aD, bv, u, aE, aF, bw, aG, bx, aH, by, bz, W, aI, aJ, l int32
	var v, w, x, aK, aL, n, o, p, aM, aN, q, r, aO, X, Y, H int32
	var I, aP, aQ, k, J, aR, aS, aT, y int32
	var bA int64
	_, _ = a0, a5
	Z = 0
	aU = m.G0
	b = aU - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	aV = m.G1
	bA = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bA
	if l3 == Z {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto a
	}
	if K == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 21137
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 98896
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, B+98279, b)
	a = m.M
a:
	aT = m.G1
	Fn7966(m, aT+21085, 846, aT+1698)
	a = m.M
	y = 0
c:
	m.G0 = b + 64
	return y
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if J == 0 {
		y = k
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aR {
		y = k
		goto c
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aS
	if aS != 0 {
		y = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	y = k
	goto c
o:
	aP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aP {
		k = I
		goto d
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aQ
	if aQ != 0 {
		k = I
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	k = I
	goto d
p:
	if X == 0 {
		k = Y
		goto d
	}
	H = X
	I = Y
	goto o
b:
	aO = m.G1
	Fn7966(m, aO+21085, r, aO+1698)
	a = m.M
	X = q
	Y = ac
	goto p
B:
	af = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a6 = m.G20
	if af == a6 {
		goto C
	}
	a7 = m.G21
	if af != a7 {
		goto D
	}
C:
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if ag <= 1073741823 {
		goto E
	}
	G = 0
	c = f
	s = 0
i:
	j = G
	h = 0
F:
	if s != 0 {
		goto G
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = m.G20
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ba != bb {
		goto H
	}
	if an <= j {
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(bc+j<<2)))
	ao = *(*int32)(unsafe.Add(a, uint32(Q)))
	if ao < 1073741824 {
		S = Q
		aq = ao
		goto q
	}
	T = Q
r:
	aw = j + 1
	d = T
I:
	if h == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	if ay != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	bg = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[294])))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if aA == 0 {
		goto J
	}
	bi = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, d, az)
	a = m.M
	e = bi
K:
	if e != 0 {
		goto L
	}
	n = d
	o = c
	p = 849
k:
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aM {
		q = n
		r = p
		goto b
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aN
	if aN != 0 {
		q = n
		r = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	q = n
	r = p
	goto b
M:
	if i == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	if ae != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[309])))
	f = Fn7958(m, a2, b+60, -2147483647)
	a = m.M
	if f != 0 {
		goto B
	}
	q = 0
	r = 848
	goto b
m:
	if l2 != 1 {
		goto A
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ab {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ab + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	O = A
	goto l
n:
	N = 0
	aW = m.G1
	aX = Fn8112(m, l3, l1+l2<<2, b+56, N, b+52, l2, K, aW+21137, N)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aX < N {
		goto M
	}
	if l2 != 0 {
		O = i
		goto l
	}
	if i != 0 {
		O = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 21137
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 98896
	aY = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, z+98279, b+32)
	a = m.M
	goto a
z:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aa {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aa + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	goto n
f:
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aK {
		goto s
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aL
	if aL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	if w == 0 {
		q = v
		r = x
		goto b
	}
	n = v
	o = w
	p = x
	goto k
t:
	if 1073741823 < P {
		G = D
		c = E
		s = F
		goto i
	}
	am = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		G = D
		c = E
		s = F
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	G = D
	c = E
	s = F
	goto i
D:
	aj = 0
	ak = 848
	C = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if C != 0 {
		goto P
	}
	l = f
	v = aj
	w = 0
	x = ak
	goto f
E:
	ah = ag + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	ai = 0
	D = ai
	P = ah
	E = f
	F = ai
	goto t
P:
	a8 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	al = *(*int32)(unsafe.Add(a, uint32(a8)+112))
	if al == 0 {
		l = f
		v = aj
		w = C
		x = ak
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	D = -1
	P = a9
	E = C
	F = al
	goto t
Q:
	bw = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[310])))
	bx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if aH == 0 {
		goto R
	}
	by = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, d, aG)
	a = m.M
	W = by
S:
	if W != 0 {
		goto T
	}
	n = d
	o = c
	p = 850
	goto k
e:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto u
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	av = m.Env.PyDict_New(m)
	a = m.M
	if av == 0 {
		goto U
	}
	X = h
	Y = av
	goto p
G:
	ar = m.T0[s].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if ar != 0 {
		aw = j
		d = ar
		goto I
	}
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto e
	}
	bd = m.G22
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = Fn7990(m, as, be)
	a = m.M
	if bf != 0 {
		goto V
	}
	n = h
	o = c
	p = 848
	goto k
q:
	*(*int32)(unsafe.Add(a, uint32(S))) = aq + 1
	T = S
	goto r
H:
	if an <= j {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+16+j<<2)))
	ap = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ap {
		T = R
		goto r
	}
	S = R
	aq = ap
	goto q
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
U:
	q = h
	r = 851
	goto b
J:
	bj = m.Env.PyObject_GetAttr(m, d, az)
	a = m.M
	e = bj
	goto K
L:
	bk = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[311])))
	bl = m.G5
	if t != bl {
		goto W
	}
	bm = m.G5
	if e != bm {
		goto g
	}
	u = 1
h:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if u == 0 {
		j = aw
		h = d
		goto F
	}
	goto Q
X:
	bv = m.Env.PyUnicode_Equal(m, e, t)
	a = m.M
	u = base.B2i32(bv != 0)
	goto h
g:
	aB = 849
	g = m.Env.PyObject_RichCompare(m, e, t, int32(2))
	a = m.M
	if g != 0 {
		goto Y
	}
	l = e
	v = d
	w = c
	x = aB
	goto f
W:
	U = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bn = m.G35
	if U == bn {
		goto g
	}
	bo = m.G36
	if U != bo {
		goto Z
	}
	if e != t {
		goto g
	}
	u = 1
	goto h
Z:
	bp = m.G17
	if U != bp {
		goto g
	}
	if e != t {
		goto X
	}
	u = 1
	goto h
Y:
	bq = m.G31
	if g == bq {
		goto w
	}
	br = m.G30
	if g == br {
		goto w
	}
	bs = m.G5
	if g != bs {
		goto aa
	}
w:
	bt = m.G31
	V = base.B2i32(g == bt)
ab:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto x
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	if 0 <= V {
		u = V
		goto h
	}
	l = e
	v = d
	w = c
	x = aB
	goto f
aa:
	bu = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	V = bu
	goto ab
R:
	bz = m.Env.PyObject_GetAttr(m, d, aG)
	a = m.M
	W = bz
	goto S
T:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto y
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	H = d
	I = W
	goto o
}
func Fn8470(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, aE, b, aF, D, E, I, aG, aH, k, u, aI, aJ, aK, v, J int32
	var f, K, L, c, d, aL, N, aM, O, aN, aO, g, r, aP, P, aQ int32
	var Q, aR, aS, l, F, R, S, T, q, U, V, W, X, Y, Z, aa int32
	var aT, aU, e, ab, ac, ad, ae, aV, aW, aX, aY, af, ag, ah, ai, w int32
	var aj, ak, aZ, a0, a1, s, al, x, am, a2, a3, a4, a5, an, y, ao int32
	var ap, aq, n, ar, as, at, au, h, i, av, a6, G, z, A, aw, o int32
	var p, ax, ay, j, B, az, aA, aB, aC, C, a7, a8, a9, aD, t int32
	var ba int64
	_, _ = aK, a9
	H = 0
	aE = m.G0
	b = aE - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	aF = m.G1
	ba = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ba
	if l3 == H {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto c
	}
	if D == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 6580
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 98896
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, C+98279, b)
	a = m.M
c:
	aD = m.G1
	Fn8378(m, aD+6549, 260, aD+1789)
	a = m.M
	t = 0
d:
	m.G0 = b + 64
	return t
w:
	if k == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aB {
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aC
	if aC != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto c
f:
	K = 0
	L = m.Env.PyList_New(m, K)
	a = m.M
	if L == K {
		goto x
	}
	c = L
	d = 0
b:
	aL = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[313])))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aM)+72))
	if O == 0 {
		goto y
	}
	aN = m.T0[O].(func(*base.Module, int32, int32) int32)(m, f, N)
	a = m.M
	g = aN
z:
	r = 266
	if g == 0 {
		h = d
		i = r
		goto a
	}
	aP = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[314])))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if Q == 0 {
		goto A
	}
	aR = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, f, P)
	a = m.M
	l = aR
B:
	F = 0
	if l == F {
		n = F
		goto g
	}
	R = m.Env.PyObject_Size(m, l)
	a = m.M
	if R != -1 {
		goto C
	}
	n = l
g:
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
	if n == 0 {
		h = d
		i = r
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		h = d
		i = r
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = au
	if au != 0 {
		h = d
		i = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	h = d
	i = r
a:
	av = m.G1
	Fn8378(m, av+6549, i, av+1789)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	G = a6
	z = 0
	A = h
D:
	if 1073741823 < G {
		o = z
		p = A
		goto h
	}
	aw = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		o = z
		p = A
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = z
	p = A
h:
	if p == 0 {
		j = o
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ax {
		j = o
		goto e
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ay
	if ay != 0 {
		j = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = o
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if B == 0 {
		t = j
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < az {
		t = j
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aA
	if aA != 0 {
		t = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	t = j
	goto d
k:
	if l2 != 1 {
		goto v
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	f = v
	goto f
l:
	aG = m.G1
	aH = Fn8419(m, l3, l1+l2<<2, b+56, b+52, l2, D, aG+6580)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aH < 0 {
		goto w
	}
	if l2 != 0 {
		f = k
		goto f
	}
	if k != 0 {
		f = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 6580
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 98896
	aI = m.G10
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, u+98279, b+32)
	a = m.M
	goto c
u:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < I {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = I + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	goto l
x:
	aq = m.G1
	Fn8378(m, aq+6549, 265, aq+1789)
	a = m.M
	j = 0
	goto e
y:
	aO = m.Env.PyObject_GetAttr(m, f, N)
	a = m.M
	g = aO
	goto z
A:
	aS = m.Env.PyObject_GetAttr(m, f, P)
	a = m.M
	l = aS
	goto B
C:
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		goto n
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	q = m.Env.PyLong_FromSsize_t(m, R)
	a = m.M
	if q == 0 {
		n = F
		goto g
	}
	U = Fn8448(m, g, q)
	a = m.M
	if !(0 <= U) {
		n = q
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < X {
		goto p
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Y
	if Y != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	if U == 0 {
		goto G
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = Z + 1
H:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	e = m.Env.PyObject_VectorcallMethod(m, aU, b+56, int32(-2147483647), aa)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		goto q
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if e != 0 {
		goto I
	}
	h = d
	i = 267
	goto a
r:
	if ai == 0 {
		goto J
	}
	w = Fn8436(m, c, e, 1)
	a = m.M
	if w != 0 {
		goto K
	}
	h = e
	i = 269
	goto a
G:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag <= 1073741823 {
		goto L
	}
	o = c
	p = d
	goto h
I:
	if d == 0 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto i
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	aV = m.G31
	if e == aV {
		goto s
	}
	aW = m.G30
	if e == aW {
		goto s
	}
	aX = m.G5
	if e != aX {
		goto M
	}
s:
	aY = m.G31
	ai = base.B2i32(e == aY)
	goto r
M:
	af = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= af {
		ai = af
		goto r
	}
	h = e
	i = 268
	goto a
L:
	ah = ag + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	G = ah
	z = c
	A = d
	goto D
J:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = m.G20
	a1 = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[316])))
	if aZ != a0 {
		goto N
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+16))
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if al <= x {
		goto t
	}
	if x <= al>>1 {
		goto t
	}
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < am {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = am + 1
O:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x + 1
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(a2+x<<2))) = s
P:
	d = e
	goto b
K:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		c = w
		d = e
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		c = w
		d = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	c = w
	d = e
	goto b
j:
	h = e
	i = 271
	goto a
N:
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	an = 0
	y = m.Env.PyObject_VectorcallMethod(m, a5, b+56, int32(-2147483646), an)
	a = m.M
	if y == an {
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ao {
		d = e
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ap
	if ap != 0 {
		d = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto P
t:
	a3 = m.Env.PyList_Append(m, c, s)
	a = m.M
	if 0 <= a3 {
		d = e
		goto b
	}
	goto j
	goto j
}
func Fn9417(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bw, d, c, bx, by, bz, bA, bB, h, ak, bC, bD, bE, z, bF, bG int32
	var al, am, A, bH, an, B, C, V, ao, ap, bI, i, W, f, bJ, aq int32
	var bK, X, ar, Y, as, Z, at, aa, au, p, ab, av, aw, bL, bM, bN int32
	var q, ax, ay, az, aA, aB, aC, b, g, aD, aE, bO, bP, aF, aG, D int32
	var aH, bQ, aI, ac, aJ, aK, r, bR, bS, bT, bU, ad, aL, aM, bV, bW int32
	var bX, E, aN, ae, aO, aP, af, aQ, s, t, aR, aS, e, aT, aU, bY int32
	var ag, j, u, aV, bZ, b0, aW, aX, aY, aZ, a0, v, w, F, a1, a2 int32
	var G, a3, a4, ah, b1, a5, b2, a6, a7, H, a8, a9, x, y, ba, bb int32
	var bc, bd, b3, be, bf, b4, b5, b6, bg, bh, bi, bj, I, bk, J, K int32
	var L, N, O, P, Q, R, S, T, bl, bm, k, l, n, o, bn, bo int32
	var bp, bq, br, bs, bt, bu, ai, b7, bv, U, aj int32
	_, _, _, _ = bE, bU, bX, b6
	bw = m.G0
	d = bw - 64
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bx {
	case 0:
		goto E
	case 1:
		goto F
	default:
		aj = 0
	}
p:
	m.G0 = d + 64
	return aj
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9265(m, l0)
	a = m.M
	aj = U
	goto p
a:
	ai = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if b7 == ai {
		U = ai
		goto c
	}
	bv = m.G1
	Fn9408(m)
	a = m.M
	Fn9254(m, bv+29334, 565, bv+1766)
	a = m.M
	U = ai
	goto c
d:
	if k == 0 {
		goto h
	}
	bn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bn {
		goto h
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bo
	if bo != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	if l == 0 {
		goto i
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bp {
		goto i
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bq
	if bq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	if n == 0 {
		goto j
	}
	br = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < br {
		goto j
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bs
	if bs != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	if o == 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bt {
		goto a
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bu
	if bu != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto a
q:
	bl = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bl {
		k = P
		l = R
		n = S
		o = T
		goto d
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bm
	if bm != 0 {
		k = P
		l = R
		n = S
		o = T
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	k = P
	l = R
	n = S
	o = T
	goto d
k:
	if K == 0 {
		k = J
		l = L
		n = N
		o = O
		goto d
	}
	P = J
	Q = K
	R = L
	S = N
	T = O
	goto q
e:
	bk = 0
	J = b
	K = g
	L = bk
	N = bk
	O = I
	goto k
r:
	J = 0
	K = bg
	L = bh
	N = bi
	O = bj
	goto k
s:
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bc {
		goto t
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bd
	if bd != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	b3 = Fn9347(m)
	a = m.M
	if b3 != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bb
	be = m.G1
	if j != 0 {
		goto H
	}
	bf = 24710
I:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = be + bf
	b4 = m.G25
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, be+49421, d+48)
	a = m.M
G:
	bg = g
	bh = j
	bi = 0
	bj = 0
	goto r
b:
	ba = 0
	bg = x
	bh = ba
	bi = ba
	bj = y
	goto r
u:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bO = m.G21
	if aE == bO {
		goto J
	}
	bP = m.G20
	if aE != bP {
		goto K
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aF != 2 {
		r = aF
		goto v
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	D = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aH {
		aI = aG
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aH + 1
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aI = bQ
L:
	ac = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aJ <= 1073741823 {
		aP = D
		af = ac
		aQ = aJ
		goto w
	}
	s = D
	t = ac
x:
	aR = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aR {
		v = s
		w = t
		goto f
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aS
	if aS == 0 {
		aY = b
		aZ = s
		a0 = t
		goto y
	}
	v = s
	w = t
f:
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	if F == 0 {
		goto l
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto l
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a2
	if a2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w
	if G == 0 {
		goto m
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a3 {
		goto m
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a4
	if a4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	ah = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a5 = m.Env.PyObject_Size(m, b1)
	a = m.M
	if a5 == -1 {
		x = g
		y = ah
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a6 = m.Env.PyObject_Size(m, b2)
	a = m.M
	if a6 == -1 {
		x = g
		y = ah
		goto b
	}
	a7 = m.Env.PyLong_FromSsize_t(m, a6+a5)
	a = m.M
	if a7 == 0 {
		x = g
		y = ah
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aC
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if H == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a8 {
		goto n
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a9
	if a9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aj = a7
	goto p
g:
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		goto z
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ay
	if ay != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	az = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aA {
		U = az
		goto c
	}
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA + 1
	U = aB
	goto c
A:
	av = m.T0[ab].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if av != 0 {
		aC = au
		b = av
		g = p
		aD = ab
		goto u
	}
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		q = p
		goto g
	}
	bL = m.G22
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = Fn9276(m, aw, bM)
	a = m.M
	if bN != 0 {
		goto M
	}
	x = p
	y = 0
	goto b
o:
	bJ = m.G20
	aq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if W != bJ {
		goto N
	}
	if aq <= i {
		q = f
		goto g
	}
	bK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	X = *(*int32)(unsafe.Add(a, uint32(bK+i<<2)))
	ar = *(*int32)(unsafe.Add(a, uint32(X)))
	if ar < 1073741824 {
		Z = X
		at = ar
		goto B
	}
	aa = X
C:
	aC = i + 1
	b = aa
	g = f
	aD = 0
	goto u
F:
	C = *(*int32)(unsafe.Add(a, uint32(c)+20))
	V = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = V
	if l2 == V {
		x = C
		y = V
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ap != 0 {
		au = ao
		p = C
		ab = ap
		goto A
	}
	bI = *(*int32)(unsafe.Add(a, uint32(C)+4))
	i = ao
	W = bI
	f = C
	goto o
E:
	by = m.G5
	if l2 == by {
		goto O
	}
	if l2 == 0 {
		goto a
	}
	bz = m.G1
	bA = m.G10
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	m.Env.PyErr_SetString(m, bB, bz+30419)
	a = m.M
	goto a
O:
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h == 0 {
		ak = m.G1
		*(*int32)(unsafe.Add(a, uint32(d))) = ak + 91938
		bC = m.G27
		bD = *(*int32)(unsafe.Add(a, uint32(bC)))
		bE = m.Env.PyErr_Format(m, bD, ak+11032, d)
		a = m.M
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bF = m.G20
	if z == bF {
		goto P
	}
	bG = m.G21
	if z != bG {
		goto Q
	}
P:
	al = 0
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		i = al
		W = z
		f = h
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = am + 1
	i = al
	W = z
	f = h
	goto o
Q:
	A = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if A == 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(A)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bH)+112))
	if an != 0 {
		au = -1
		p = A
		ab = an
		goto A
	}
	B = 0
	P = B
	Q = A
	R = B
	S = B
	T = B
	goto q
B:
	*(*int32)(unsafe.Add(a, uint32(Z))) = at + 1
	aa = Z
	goto C
N:
	if aq <= i {
		q = f
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f+i<<2+16)))
	as = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < as {
		aa = Y
		goto C
	}
	Z = Y
	at = as
	goto B
M:
	m.Env.PyErr_Clear(m)
	a = m.M
	q = p
	goto g
y:
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	v = aZ
	w = a0
	goto f
K:
	e = m.Env.PyObject_GetIter(m, b)
	a = m.M
	if e != 0 {
		goto R
	}
	I = 0
	goto e
w:
	*(*int32)(unsafe.Add(a, uint32(af))) = aQ + 1
	s = aP
	t = af
	goto x
S:
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aN {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aN + 1
T:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741824 <= aO {
		s = E
		t = ae
		goto x
	}
	aP = E
	af = ae
	aQ = aO
	goto w
v:
	if r < 3 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 2
	bR = m.G1
	bS = m.G25
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, bR+98363, d+16)
	a = m.M
	I = 0
	goto e
J:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aK == 2 {
		goto S
	}
	r = aK
	goto v
U:
	ad = 0
	if r < ad {
		I = ad
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = r
	aL = m.G1
	if r == 1 {
		goto V
	}
	aM = 24710
W:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aL + aM
	bV = m.G25
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, aL+49421, d+32)
	a = m.M
	I = ad
	goto e
V:
	aM = 98896
	goto W
R:
	aT = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aT {
		goto D
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aU
	if aU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
D:
	bY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bY)+112))
	j = m.T0[ag].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if j == 0 {
		bb = 0
		goto s
	}
	u = m.T0[ag].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if u == 0 {
		bb = 1
		goto s
	}
	aV = 0
	bZ = m.T0[ag].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b0 = Fn9348(m, bZ, 2)
	a = m.M
	if b0 < aV {
		J = aV
		K = g
		L = j
		N = u
		O = e
		goto k
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aW {
		v = j
		w = u
		goto f
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aX
	if aX != 0 {
		v = j
		w = u
		goto f
	}
	aY = e
	aZ = j
	a0 = u
	goto y
H:
	bf = 98896
	goto I
}
