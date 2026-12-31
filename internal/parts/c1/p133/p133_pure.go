//go:build !arm64 && !amd64

package p133

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p132"
	"unsafe"
)

func Fn730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ah, b, ai, r, s, z, aj, ak, f, l, al, am, an, n, A int32
	var t, B, ao, u, ap, h, C, o, aq, ar, as, D, E, F, at, au int32
	var av, G, c, aw, H, ax, I, ay, az, e, p, J, aA, aB, v, w int32
	var K, L, N, O, g, i, P, Q, d, R, S, T, U, V, W, aC int32
	var aD, X, Y, x, Z, aa, ab, ac, ad, j, q, ae, af, ag, k int32
	var aE int64
	_, _ = an, as
	y = 0
	ah = m.G0
	b = ah - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	ai = m.G1
	aE = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aE
	if l3 == y {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto b
	}
	if r == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 80201
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 107070
	aq = m.G16
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, o+106450, b)
	a = m.M
b:
	ag = m.G1
	Fn619(m, ag+80180, 138, ag+2155)
	a = m.M
	k = 0
c:
	m.G0 = b + 64
	return k
j:
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if q == 0 {
		k = j
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		k = j
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		k = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	k = j
	goto c
a:
	ad = m.G1
	Fn619(m, ad+80180, 139, ad+2155)
	a = m.M
	j = 0
	goto j
d:
	aw = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[3])))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	if I == 0 {
		goto p
	}
	ay = m.T0[I].(func(*base.Module, int32, int32) int32)(m, c, H)
	a = m.M
	e = ay
q:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == 0 {
		goto r
	}
	if 1073741823 < p {
		goto k
	}
	J = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	aA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aB = m.G32
	if aA == aB {
		goto s
	}
	g = 0
	i = e
	P = b + 60
	Q = -2147483647
t:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	d = Fn611(m, i, P, Q)
	a = m.M
	if g == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	if d == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = V + 1
u:
	W = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	X = m.Env.PyObject_VectorcallMethod(m, aD, b+56, int32(-2147483646), int32(0))
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto f
	}
	x = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		aa = x
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z
v:
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	if X == 0 {
		goto a
	}
	j = X
	goto j
w:
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		goto x
	}
	at = m.G20
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_GivenExceptionMatches(m, F, au)
	a = m.M
	if av == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
x:
	G = Fn622(m, u)
	a = m.M
	if G == 0 {
		goto a
	}
	c = G
	goto d
y:
	if f == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
g:
	B = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[1])))
	u = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[2])))
	ap = *(*int32)(unsafe.Add(a, uint32(u)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, ao, u, ap)
	a = m.M
	if h == 0 {
		goto w
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		c = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = C + 1
	c = h
	goto d
h:
	if l2 != 1 {
		goto o
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < A {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = A + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	t = n
	goto g
i:
	aj = m.G1
	ak = Fn705(m, l3, l1+l2<<2, b+56, b+52, l2, r, aj+80201)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ak < 0 {
		goto y
	}
	if l2 != 0 {
		t = f
		goto g
	}
	if f != 0 {
		t = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 80201
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 107070
	al = m.G16
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+106450, b+32)
	a = m.M
	goto b
n:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < z {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = z + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	goto i
p:
	az = m.Env.PyObject_GetAttr(m, c, H)
	a = m.M
	e = az
	goto q
r:
	if 1073741823 < p {
		goto a
	}
	ac = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
s:
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
B:
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < L {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = L + 1
C:
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		goto m
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	g = w
	i = v
	P = b + 56
	Q = 2
	goto t
}
func Fn977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, aq, b, ar, u, v, C, w, as, at, d, n, au, av, aw, o int32
	var D, g, E, p, F, ax, G, H, e, ay, q, az, aA, aB, I, J int32
	var aC, K, L, N, O, P, f, Q, aD, i, aE, aF, aG, aH, aI, c int32
	var j, R, S, T, U, V, W, X, Y, k, Z, aa, r, x, aJ, aK int32
	var aL, ab, ac, aM, aN, y, ad, ae, af, ag, ah, ai, aj, ak, al, h int32
	var am, z, an, s, t, ao, ap, l int32
	var aO, A int64
	_, _, _ = aw, ay, aB
	B = 0
	aq = m.G0
	b = aq - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	ar = m.G1
	aO = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aO
	if l3 == B {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto a
	}
	if u == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 24030
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 107070
	az = m.G16
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, q+106450, b)
	a = m.M
a:
	P = m.G1
	Fn780(m, P+23856, 319, P+2244)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
h:
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		l = t
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		l = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = t
	goto c
b:
	am = m.G1
	Fn780(m, am+23856, h, am+2244)
	a = m.M
	z = 0
	an = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if an == z {
		l = z
		goto c
	}
	s = an
	t = z
	goto h
i:
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	h = al
	goto b
r:
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto j
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	Y = 0
	k = m.Env.PyList_New(m, Y)
	a = m.M
	if k == Y {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	Z = b + 68
	aa = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[14])))
	x = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[15])))
	if x != aJ {
		goto t
	}
	ab = 24
u:
	ac = *(*int32)(unsafe.Add(a, uint32(r+ab)))
	if ac == 0 {
		goto k
	}
	aM = m.T0[ac].(func(*base.Module, int32, int32, int32, int32) int32)(m, r, Z, -2147483646, 0)
	a = m.M
	y = aM
v:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto l
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < af {
		goto m
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ag
	if ag != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	if y != 0 {
		s = g
		t = y
		goto h
	}
	h = 321
	goto b
d:
	R = 321
	S = m.G1
	Fn780(m, S+34732, R, S+2244)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		h = R
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	V = 321
	if U == 0 {
		ak = j
		al = V
		goto i
	}
	h = V
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
w:
	aD = m.G2
	i = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[9])))
	aF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[10])))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[11])))
	aH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[12])))
	aI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[13])))
	c = Fn939(m, aE, aD+318, aF, f, aG, aH, aI)
	a = m.M
	if c != 0 {
		goto r
	}
	j = f
	goto d
o:
	aC = *(*int32)(unsafe.Add(a, uint32(p)+152))
	K = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if K != 0 {
		f = K
		goto n
	}
	L = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < N {
		j = L
		goto d
	}
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(O))) = N + 1
	j = O
	goto d
x:
	if d == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
e:
	E = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[7])))
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[8])))
	if F < 1 {
		goto o
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if ax != 28 {
		goto o
	}
	G = m.G1
	H = F + -1
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[8]))) = H
	e = *(*int32)(unsafe.Add(a, uint32(G+909828+H<<2)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	A = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(e))) = A
	ay = m.Env.PyObject_Init(m, e, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	f = e
	goto n
f:
	if l2 != 1 {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < D {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = D + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	g = o
	goto e
g:
	w = 0
	as = m.G1
	at = Fn927(m, l3, l1+l2<<2, b+64, w, b+60, l2, u, as+24030, w)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if at < w {
		goto x
	}
	if l2 != 0 {
		g = d
		goto e
	}
	if d != 0 {
		g = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 24030
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 107070
	au = m.G16
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, n+106450, b+32)
	a = m.M
	goto a
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < C {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = C + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto g
s:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if ah <= 1073741823 {
		goto A
	}
	h = 322
	goto b
k:
	aN = m.Env.PyObject_VectorcallDict(m, r, Z, int32(-2147483646), int32(0))
	a = m.M
	y = aN
	goto v
t:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(x)+85)))
	if aK&8 == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)+28))
	ab = aL
	goto u
A:
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	aj = 322
	if ai != 0 {
		h = aj
		goto b
	}
	ak = c
	al = aj
	goto i
}
func Fn978(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aw, o, d, ax, ay, O, u, az, aA, aB, i, P, aC, aD, aE, Q int32
	var R, aF, aG, S, T, U, v, p, aH, V, W, w, aI, aJ, q, b int32
	var k, j, aK, aL, X, aM, x, Y, y, Z, aa, z, A, ab, ac, aN int32
	var aO, aP, ad, ae, af, ag, ah, B, ai, r, aj, ak, aQ, al, C, aR int32
	var am, aS, aT, c, D, E, aU, l, aV, aW, F, aX, aY, aZ, e, a0 int32
	var a1, a2, a3, a4, G, an, ao, a5, n, ap, aq, a6, ar, H, a7, as int32
	var a8, a9, I, s, at, au, J, K, f, g, h, L, ba, av, t, N int32
	_ = aE
	aw = m.G0
	o = aw - 16
	m.G0 = o
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ax {
	case 0:
		goto q
	case 1:
		goto r
	default:
		N = 0
	}
j:
	m.G0 = o + 16
	return N
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn791(m, l0)
	a = m.M
	N = t
	goto j
a:
	Fn746(m, h)
	a = m.M
	Fn746(m, g)
	a = m.M
	L = 0
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ba == L {
		t = L
		goto b
	}
	av = m.G1
	Fn940(m)
	a = m.M
	Fn780(m, av+37198, f, av+2244)
	a = m.M
	t = L
	goto b
g:
	f = J
	g = K
	h = 0
	goto a
c:
	j = q
s:
	if k != 0 {
		goto t
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aL = m.G11
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aK != aL {
		goto u
	}
	if X <= j {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = *(*int32)(unsafe.Add(a, uint32(aM+j<<2)))
	Y = *(*int32)(unsafe.Add(a, uint32(x)))
	if Y < 1073741824 {
		aa = Y
		z = x
		goto k
	}
	A = x
l:
	B = j + 1
	ai = A
v:
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ai
	if r == 0 {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aj {
		goto h
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	if ak != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	aQ = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[17])))
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(C)+4))
	am = *(*int32)(unsafe.Add(a, uint32(aR)+72))
	if am == 0 {
		goto w
	}
	aS = m.T0[am].(func(*base.Module, int32, int32) int32)(m, C, al)
	a = m.M
	c = aS
x:
	D = 322
	E = 0
	if c == E {
		f = D
		g = E
		h = b
		goto a
	}
	aU = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[18])))
	aV = m.G5
	if l != aV {
		goto y
	}
	aW = m.G5
	if c != aW {
		goto e
	}
	n = 1
f:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto m
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if n == 0 {
		j = B
		goto s
	}
	a6 = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[19])))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	as = *(*int32)(unsafe.Add(a, uint32(a7)+72))
	if as == 0 {
		goto z
	}
	a8 = m.T0[as].(func(*base.Module, int32, int32) int32)(m, H, ar)
	a = m.M
	I = a8
A:
	if I != 0 {
		goto B
	}
	f = 321
	g = E
	h = b
	goto a
r:
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = w
	if l2 == w {
		goto C
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	q = aJ
	b = W
	k = aI
	goto c
q:
	ay = m.G5
	if l2 == ay {
		goto D
	}
	O = 321
	u = 0
	if l2 == u {
		J = O
		K = u
		goto g
	}
	az = m.G1
	aA = m.G16
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	m.Env.PyErr_SetString(m, aB, az+38840)
	a = m.M
	J = O
	K = u
	goto g
D:
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i == 0 {
		P = m.G1
		*(*int32)(unsafe.Add(a, uint32(o))) = P + 98260
		aC = m.G43
		aD = *(*int32)(unsafe.Add(a, uint32(aC)))
		aE = m.Env.PyErr_Format(m, aD, P+10711, o)
		a = m.M
		Q = 0
		f = 322
		g = Q
		h = Q
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aF = m.G11
	if R == aF {
		goto E
	}
	aG = m.G13
	if R != aG {
		goto F
	}
E:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if S <= 1073741823 {
		goto G
	}
	q = 0
	b = i
	k = 0
	goto c
F:
	U = 322
	v = 0
	p = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if p == v {
		J = U
		K = v
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(p)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aH)+112))
	if V == 0 {
		f = U
		g = v
		h = p
		goto a
	}
	q = -1
	b = p
	k = V
	goto c
G:
	*(*int32)(unsafe.Add(a, uint32(i))) = S + 1
	T = 0
	q = T
	b = i
	k = T
	goto c
C:
	f = 321
	g = w
	h = W
	goto a
d:
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	if ae != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
n:
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		t = af
		goto b
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	t = ah
	goto b
t:
	ab = m.T0[k].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if ab != 0 {
		B = j
		ai = ab
		goto v
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto d
	}
	aN = m.G15
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = Fn804(m, ac, aO)
	a = m.M
	if aP != 0 {
		goto H
	}
	f = 322
	g = 0
	h = b
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(z))) = aa + 1
	A = z
	goto l
u:
	if X <= j {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+16+j<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Z {
		A = y
		goto l
	}
	aa = Z
	z = y
	goto k
H:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
w:
	aT = m.Env.PyObject_GetAttr(m, C, al)
	a = m.M
	c = aT
	goto x
I:
	a5 = m.Env.PyUnicode_Equal(m, c, l)
	a = m.M
	n = base.B2i32(a5 != 0)
	goto f
e:
	e = m.Env.PyObject_RichCompare(m, c, l, int32(2))
	a = m.M
	if e != 0 {
		goto J
	}
	f = D
	g = c
	h = b
	goto a
y:
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = m.G25
	if F == aX {
		goto e
	}
	aY = m.G27
	if F != aY {
		goto K
	}
	if c != l {
		goto e
	}
	n = 1
	goto f
K:
	aZ = m.G33
	if F != aZ {
		goto e
	}
	if c != l {
		goto I
	}
	n = 1
	goto f
J:
	a0 = m.G26
	if e == a0 {
		goto o
	}
	a1 = m.G14
	if e == a1 {
		goto o
	}
	a2 = m.G5
	if e != a2 {
		goto L
	}
o:
	a3 = m.G26
	G = base.B2i32(e == a3)
M:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if 0 <= G {
		n = G
		goto f
	}
	f = D
	g = c
	h = b
	goto a
L:
	a4 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	G = a4
	goto M
z:
	a9 = m.Env.PyObject_GetAttr(m, H, ar)
	a = m.M
	I = a9
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = B
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto i
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	N = I
	goto j
}
func Fn979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, aq, b, ar, u, v, C, w, as, at, d, n, au, av, aw, o int32
	var D, g, E, p, F, ax, G, H, e, ay, q, az, aA, aB, I, J int32
	var aC, K, L, N, O, P, f, Q, aD, i, aE, aF, aG, aH, aI, c int32
	var j, R, S, T, U, V, W, X, Y, k, Z, aa, r, x, aJ, aK int32
	var aL, ab, ac, aM, aN, y, ad, ae, af, ag, ah, ai, aj, ak, al, h int32
	var am, z, an, s, t, ao, ap, l int32
	var aO, A int64
	_, _, _ = aw, ay, aB
	B = 0
	aq = m.G0
	b = aq - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	ar = m.G1
	aO = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aO
	if l3 == B {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto a
	}
	if u == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 23793
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 107070
	az = m.G16
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, q+106450, b)
	a = m.M
a:
	P = m.G1
	Fn780(m, P+23607, 324, P+2244)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
h:
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		l = t
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		l = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = t
	goto c
b:
	am = m.G1
	Fn780(m, am+23607, h, am+2244)
	a = m.M
	z = 0
	an = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if an == z {
		l = z
		goto c
	}
	s = an
	t = z
	goto h
i:
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	h = al
	goto b
r:
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto j
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	Y = 0
	k = m.Env.PyList_New(m, Y)
	a = m.M
	if k == Y {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	Z = b + 68
	aa = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[14])))
	x = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[15])))
	if x != aJ {
		goto t
	}
	ab = 24
u:
	ac = *(*int32)(unsafe.Add(a, uint32(r+ab)))
	if ac == 0 {
		goto k
	}
	aM = m.T0[ac].(func(*base.Module, int32, int32, int32, int32) int32)(m, r, Z, -2147483646, 0)
	a = m.M
	y = aM
v:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto l
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < af {
		goto m
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ag
	if ag != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	if y != 0 {
		s = g
		t = y
		goto h
	}
	h = 326
	goto b
d:
	R = 326
	S = m.G1
	Fn780(m, S+34671, R, S+2244)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		h = R
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	V = 326
	if U == 0 {
		ak = j
		al = V
		goto i
	}
	h = V
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
w:
	aD = m.G2
	i = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[9])))
	aF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[22])))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[11])))
	aH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[23])))
	aI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[13])))
	c = Fn939(m, aE, aD+319, aF, f, aG, aH, aI)
	a = m.M
	if c != 0 {
		goto r
	}
	j = f
	goto d
o:
	aC = *(*int32)(unsafe.Add(a, uint32(p)+152))
	K = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if K != 0 {
		f = K
		goto n
	}
	L = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < N {
		j = L
		goto d
	}
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(O))) = N + 1
	j = O
	goto d
x:
	if d == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
e:
	E = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[20])))
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[21])))
	if F < 1 {
		goto o
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if ax != 28 {
		goto o
	}
	G = m.G1
	H = F + -1
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[21]))) = H
	e = *(*int32)(unsafe.Add(a, uint32(G+909828+H<<2)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	A = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(e))) = A
	ay = m.Env.PyObject_Init(m, e, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	f = e
	goto n
f:
	if l2 != 1 {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < D {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = D + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	g = o
	goto e
g:
	w = 0
	as = m.G1
	at = Fn927(m, l3, l1+l2<<2, b+64, w, b+60, l2, u, as+23793, w)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if at < w {
		goto x
	}
	if l2 != 0 {
		g = d
		goto e
	}
	if d != 0 {
		g = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 23793
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 107070
	au = m.G16
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, n+106450, b+32)
	a = m.M
	goto a
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < C {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = C + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto g
s:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if ah <= 1073741823 {
		goto A
	}
	h = 327
	goto b
k:
	aN = m.Env.PyObject_VectorcallDict(m, r, Z, int32(-2147483646), int32(0))
	a = m.M
	y = aN
	goto v
t:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(x)+85)))
	if aK&8 == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)+28))
	ab = aL
	goto u
A:
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	aj = 327
	if ai != 0 {
		h = aj
		goto b
	}
	ak = c
	al = aj
	goto i
}
func Fn980(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aw, o, d, ax, ay, O, u, az, aA, aB, i, P, aC, aD, aE, Q int32
	var R, aF, aG, S, T, U, v, p, aH, V, W, w, aI, aJ, q, b int32
	var k, j, aK, aL, X, aM, x, Y, y, Z, aa, z, A, ab, ac, aN int32
	var aO, aP, ad, ae, af, ag, ah, B, ai, r, aj, ak, aQ, al, C, aR int32
	var am, aS, aT, c, D, E, aU, l, aV, aW, F, aX, aY, aZ, e, a0 int32
	var a1, a2, a3, a4, G, an, ao, a5, n, ap, aq, a6, ar, H, a7, as int32
	var a8, a9, I, s, at, au, J, K, f, g, h, L, ba, av, t, N int32
	_ = aE
	aw = m.G0
	o = aw - 16
	m.G0 = o
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ax {
	case 0:
		goto q
	case 1:
		goto r
	default:
		N = 0
	}
j:
	m.G0 = o + 16
	return N
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn791(m, l0)
	a = m.M
	N = t
	goto j
a:
	Fn746(m, h)
	a = m.M
	Fn746(m, g)
	a = m.M
	L = 0
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ba == L {
		t = L
		goto b
	}
	av = m.G1
	Fn940(m)
	a = m.M
	Fn780(m, av+37198, f, av+2244)
	a = m.M
	t = L
	goto b
g:
	f = J
	g = K
	h = 0
	goto a
c:
	j = q
s:
	if k != 0 {
		goto t
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aL = m.G11
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aK != aL {
		goto u
	}
	if X <= j {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = *(*int32)(unsafe.Add(a, uint32(aM+j<<2)))
	Y = *(*int32)(unsafe.Add(a, uint32(x)))
	if Y < 1073741824 {
		aa = Y
		z = x
		goto k
	}
	A = x
l:
	B = j + 1
	ai = A
v:
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ai
	if r == 0 {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aj {
		goto h
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	if ak != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	aQ = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[17])))
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(C)+4))
	am = *(*int32)(unsafe.Add(a, uint32(aR)+72))
	if am == 0 {
		goto w
	}
	aS = m.T0[am].(func(*base.Module, int32, int32) int32)(m, C, al)
	a = m.M
	c = aS
x:
	D = 327
	E = 0
	if c == E {
		f = D
		g = E
		h = b
		goto a
	}
	aU = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[18])))
	aV = m.G5
	if l != aV {
		goto y
	}
	aW = m.G5
	if c != aW {
		goto e
	}
	n = 1
f:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto m
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if n == 0 {
		j = B
		goto s
	}
	a6 = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[25])))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	as = *(*int32)(unsafe.Add(a, uint32(a7)+72))
	if as == 0 {
		goto z
	}
	a8 = m.T0[as].(func(*base.Module, int32, int32) int32)(m, H, ar)
	a = m.M
	I = a8
A:
	if I != 0 {
		goto B
	}
	f = 326
	g = E
	h = b
	goto a
r:
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = w
	if l2 == w {
		goto C
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	q = aJ
	b = W
	k = aI
	goto c
q:
	ay = m.G5
	if l2 == ay {
		goto D
	}
	O = 326
	u = 0
	if l2 == u {
		J = O
		K = u
		goto g
	}
	az = m.G1
	aA = m.G16
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	m.Env.PyErr_SetString(m, aB, az+38840)
	a = m.M
	J = O
	K = u
	goto g
D:
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i == 0 {
		P = m.G1
		*(*int32)(unsafe.Add(a, uint32(o))) = P + 98260
		aC = m.G43
		aD = *(*int32)(unsafe.Add(a, uint32(aC)))
		aE = m.Env.PyErr_Format(m, aD, P+10711, o)
		a = m.M
		Q = 0
		f = 327
		g = Q
		h = Q
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aF = m.G11
	if R == aF {
		goto E
	}
	aG = m.G13
	if R != aG {
		goto F
	}
E:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if S <= 1073741823 {
		goto G
	}
	q = 0
	b = i
	k = 0
	goto c
F:
	U = 327
	v = 0
	p = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if p == v {
		J = U
		K = v
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(p)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aH)+112))
	if V == 0 {
		f = U
		g = v
		h = p
		goto a
	}
	q = -1
	b = p
	k = V
	goto c
G:
	*(*int32)(unsafe.Add(a, uint32(i))) = S + 1
	T = 0
	q = T
	b = i
	k = T
	goto c
C:
	f = 326
	g = w
	h = W
	goto a
d:
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	if ae != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
n:
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		t = af
		goto b
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	t = ah
	goto b
t:
	ab = m.T0[k].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if ab != 0 {
		B = j
		ai = ab
		goto v
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto d
	}
	aN = m.G15
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = Fn804(m, ac, aO)
	a = m.M
	if aP != 0 {
		goto H
	}
	f = 327
	g = 0
	h = b
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(z))) = aa + 1
	A = z
	goto l
u:
	if X <= j {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+16+j<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Z {
		A = y
		goto l
	}
	aa = Z
	z = y
	goto k
H:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
w:
	aT = m.Env.PyObject_GetAttr(m, C, al)
	a = m.M
	c = aT
	goto x
I:
	a5 = m.Env.PyUnicode_Equal(m, c, l)
	a = m.M
	n = base.B2i32(a5 != 0)
	goto f
e:
	e = m.Env.PyObject_RichCompare(m, c, l, int32(2))
	a = m.M
	if e != 0 {
		goto J
	}
	f = D
	g = c
	h = b
	goto a
y:
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = m.G25
	if F == aX {
		goto e
	}
	aY = m.G27
	if F != aY {
		goto K
	}
	if c != l {
		goto e
	}
	n = 1
	goto f
K:
	aZ = m.G33
	if F != aZ {
		goto e
	}
	if c != l {
		goto I
	}
	n = 1
	goto f
J:
	a0 = m.G26
	if e == a0 {
		goto o
	}
	a1 = m.G14
	if e == a1 {
		goto o
	}
	a2 = m.G5
	if e != a2 {
		goto L
	}
o:
	a3 = m.G26
	G = base.B2i32(e == a3)
M:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if 0 <= G {
		n = G
		goto f
	}
	f = D
	g = c
	h = b
	goto a
L:
	a4 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	G = a4
	goto M
z:
	a9 = m.Env.PyObject_GetAttr(m, H, ar)
	a = m.M
	I = a9
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = B
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto i
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	N = I
	goto j
}
func Fn986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, ai, b, aj, y, z, G, A, ak, al, j, t, am, an, ao, u int32
	var H, c, ap, aq, ar, as, v, at, au, av, I, J, K, L, N, O int32
	var w, x, f, aw, P, ax, Q, ay, az, d, R, S, aA, o, aB, aC int32
	var B, aD, aE, aF, e, aG, aH, aI, aJ, aK, C, T, U, V, aL, p int32
	var W, X, Y, Z, aa, q, g, aM, ab, aN, ac, aO, aP, r, ad, ae int32
	var D, E, k, l, n, af, aQ, h, i, ag, ah, s int32
	var aR int64
	_, _ = ao, av
	F = 0
	ai = m.G0
	b = ai - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	aj = m.G1
	aR = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	if l3 == F {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto a
	}
	if y == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 24030
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 107070
	at = m.G16
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, v+106450, b)
	a = m.M
a:
	N = m.G1
	Fn780(m, N+23905, 373, N+2244)
	a = m.M
	s = 0
d:
	m.G0 = b + 80
	return s
c:
	if i == 0 {
		s = h
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		s = h
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	if ah != 0 {
		s = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	s = h
	goto d
b:
	Fn746(m, k)
	a = m.M
	Fn746(m, l)
	a = m.M
	af = m.G1
	Fn780(m, af+23905, n, af+2244)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	h = 0
	i = aQ
	goto c
g:
	k = D
	l = 0
	n = E
	goto b
k:
	if O == 0 {
		goto l
	}
	w = 375
	x = 0
	f = Fn948(m, c, x, x)
	a = m.M
	if f != 0 {
		goto t
	}
	k = 0
	l = x
	n = w
	goto b
u:
	K = 0
	L = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if K <= L {
		O = L
		goto k
	}
	D = K
	E = 375
	goto g
v:
	if j == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	if J != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
h:
	ap = m.G26
	if c == ap {
		goto m
	}
	aq = m.G14
	if c == aq {
		goto m
	}
	ar = m.G5
	if c != ar {
		goto u
	}
m:
	as = m.G26
	O = base.B2i32(c == as)
	goto k
i:
	if l2 != 1 {
		goto s
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	c = u
	goto h
j:
	A = 0
	ak = m.G1
	al = Fn927(m, l3, l1+l2<<2, b+64, A, b+76, l2, y, ak+24030, A)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if al < A {
		goto v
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 24030
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 107070
	am = m.G16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, t+106450, b+32)
	a = m.M
	goto a
r:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < G {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = G + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto j
y:
	aa = 377
	q = 0
	g = Fn948(m, c, q, q)
	a = m.M
	if g == q {
		D = q
		E = aa
		goto g
	}
	aM = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[19])))
	aN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	if ac == 0 {
		goto z
	}
	aO = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, g, ab)
	a = m.M
	r = aO
A:
	if r == 0 {
		k = q
		l = g
		n = aa
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ad {
		h = r
		i = c
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	if ae != 0 {
		h = r
		i = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = r
	i = c
	goto c
l:
	Y = 0
	Z = m.Env.PyList_New(m, Y)
	a = m.M
	if Z != 0 {
		h = Z
		i = c
		goto c
	}
	D = Y
	E = 376
	goto g
t:
	aw = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[17])))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	if Q == 0 {
		goto B
	}
	ay = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, f, P)
	a = m.M
	d = ay
C:
	if d == 0 {
		k = f
		l = x
		n = w
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto n
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	aA = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[26])))
	aB = m.G5
	if o != aB {
		goto D
	}
	aC = m.G5
	if d != aC {
		goto e
	}
	p = 0
f:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto o
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	if p == 0 {
		goto y
	}
	goto l
B:
	az = m.Env.PyObject_GetAttr(m, f, P)
	a = m.M
	d = az
	goto C
E:
	aL = m.Env.PyUnicode_Equal(m, d, o)
	a = m.M
	p = base.B2i32(aL == 0)
	goto f
e:
	e = m.Env.PyObject_RichCompare(m, d, o, int32(3))
	a = m.M
	if e != 0 {
		goto F
	}
	k = 0
	l = d
	n = w
	goto b
D:
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aD = m.G25
	if B == aD {
		goto e
	}
	aE = m.G27
	if B != aE {
		goto G
	}
	if d != o {
		goto e
	}
	p = 0
	goto f
G:
	aF = m.G33
	if B != aF {
		goto e
	}
	if d != o {
		goto E
	}
	p = 0
	goto f
F:
	aG = m.G26
	if e == aG {
		goto p
	}
	aH = m.G14
	if e == aH {
		goto p
	}
	aI = m.G5
	if e != aI {
		goto H
	}
p:
	aJ = m.G26
	C = base.B2i32(e == aJ)
I:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto q
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	V = 0
	if V <= C {
		p = C
		goto f
	}
	k = V
	l = d
	n = w
	goto b
H:
	aK = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	C = aK
	goto I
z:
	aP = m.Env.PyObject_GetAttr(m, g, ab)
	a = m.M
	r = aP
	goto A
}
func Fn987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, ai, b, aj, y, z, G, A, ak, al, j, t, am, an, ao, u int32
	var H, c, ap, aq, ar, as, v, at, au, av, I, J, K, L, N, O int32
	var w, x, f, aw, P, ax, Q, ay, az, d, R, S, aA, o, aB, aC int32
	var B, aD, aE, aF, e, aG, aH, aI, aJ, aK, C, T, U, V, aL, p int32
	var W, X, Y, Z, aa, q, g, aM, ab, aN, ac, aO, aP, r, ad, ae int32
	var D, E, k, l, n, af, aQ, h, i, ag, ah, s int32
	var aR int64
	_, _ = ao, av
	F = 0
	ai = m.G0
	b = ai - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	aj = m.G1
	aR = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	if l3 == F {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto a
	}
	if y == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 23793
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 107070
	at = m.G16
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, v+106450, b)
	a = m.M
a:
	N = m.G1
	Fn780(m, N+23660, 379, N+2244)
	a = m.M
	s = 0
d:
	m.G0 = b + 80
	return s
c:
	if i == 0 {
		s = h
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		s = h
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	if ah != 0 {
		s = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	s = h
	goto d
b:
	Fn746(m, k)
	a = m.M
	Fn746(m, l)
	a = m.M
	af = m.G1
	Fn780(m, af+23660, n, af+2244)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	h = 0
	i = aQ
	goto c
g:
	k = D
	l = 0
	n = E
	goto b
k:
	if O == 0 {
		goto l
	}
	w = 381
	x = 0
	f = Fn948(m, c, x, x)
	a = m.M
	if f != 0 {
		goto t
	}
	k = 0
	l = x
	n = w
	goto b
u:
	K = 0
	L = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if K <= L {
		O = L
		goto k
	}
	D = K
	E = 381
	goto g
v:
	if j == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	if J != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
h:
	ap = m.G26
	if c == ap {
		goto m
	}
	aq = m.G14
	if c == aq {
		goto m
	}
	ar = m.G5
	if c != ar {
		goto u
	}
m:
	as = m.G26
	O = base.B2i32(c == as)
	goto k
i:
	if l2 != 1 {
		goto s
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	c = u
	goto h
j:
	A = 0
	ak = m.G1
	al = Fn927(m, l3, l1+l2<<2, b+64, A, b+76, l2, y, ak+23793, A)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if al < A {
		goto v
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 23793
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 107070
	am = m.G16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, t+106450, b+32)
	a = m.M
	goto a
r:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < G {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = G + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto j
y:
	aa = 383
	q = 0
	g = Fn948(m, c, q, q)
	a = m.M
	if g == q {
		D = q
		E = aa
		goto g
	}
	aM = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[25])))
	aN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	if ac == 0 {
		goto z
	}
	aO = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, g, ab)
	a = m.M
	r = aO
A:
	if r == 0 {
		k = q
		l = g
		n = aa
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ad {
		h = r
		i = c
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	if ae != 0 {
		h = r
		i = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = r
	i = c
	goto c
l:
	Y = 0
	Z = m.Env.PyList_New(m, Y)
	a = m.M
	if Z != 0 {
		h = Z
		i = c
		goto c
	}
	D = Y
	E = 382
	goto g
t:
	aw = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[17])))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	if Q == 0 {
		goto B
	}
	ay = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, f, P)
	a = m.M
	d = ay
C:
	if d == 0 {
		k = f
		l = x
		n = w
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto n
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	aA = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[26])))
	aB = m.G5
	if o != aB {
		goto D
	}
	aC = m.G5
	if d != aC {
		goto e
	}
	p = 0
f:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto o
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	if p == 0 {
		goto y
	}
	goto l
B:
	az = m.Env.PyObject_GetAttr(m, f, P)
	a = m.M
	d = az
	goto C
E:
	aL = m.Env.PyUnicode_Equal(m, d, o)
	a = m.M
	p = base.B2i32(aL == 0)
	goto f
e:
	e = m.Env.PyObject_RichCompare(m, d, o, int32(3))
	a = m.M
	if e != 0 {
		goto F
	}
	k = 0
	l = d
	n = w
	goto b
D:
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aD = m.G25
	if B == aD {
		goto e
	}
	aE = m.G27
	if B != aE {
		goto G
	}
	if d != o {
		goto e
	}
	p = 0
	goto f
G:
	aF = m.G33
	if B != aF {
		goto e
	}
	if d != o {
		goto E
	}
	p = 0
	goto f
F:
	aG = m.G26
	if e == aG {
		goto p
	}
	aH = m.G14
	if e == aH {
		goto p
	}
	aI = m.G5
	if e != aI {
		goto H
	}
p:
	aJ = m.G26
	C = base.B2i32(e == aJ)
I:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto q
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	V = 0
	if V <= C {
		p = C
		goto f
	}
	k = V
	l = d
	n = w
	goto b
H:
	aK = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	C = aK
	goto I
z:
	aP = m.Env.PyObject_GetAttr(m, g, ab)
	a = m.M
	r = aP
	goto A
}
func Fn1047(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, b, F, ao, n, G, u, H, v, I, w, ap, aq, x, J, y int32
	var K, o, ar, as, at, z, au, av, L, A, B, N, aw, O, P, C int32
	var g, h, ax, ay, az, aA, Q, D, c, aB, aC, R, S, d, aD, T int32
	var aE, U, aF, aG, e, V, p, W, X, Y, Z, aa, ab, ac, E, ad int32
	var i, j, ae, af, f, q, ag, ah, k, r, aH, aI, aJ, s, ai, aj int32
	var t, ak, al, am, l int32
	var aK int64
	_, _ = at, aJ
	an = m.G0
	b = an - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	aK = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
	if l3 == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto i
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto j
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 75733
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29262
	ar = m.G16
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, o+106450, b)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ak {
		goto f
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = al
	if al != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	am = m.G1
	Fn780(m, am+75668, 878, am+2244)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ai {
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aj
	if aj != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 75733
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 29262
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, r+106450, b+32)
	a = m.M
	goto b
q:
	k = g + 2
	goto a
r:
	k = g + 3
	goto a
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = m.G33
	if aB != aC {
		goto s
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		d = c
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
	d = c
k:
	aD = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[29])))
	aE = *(*int32)(unsafe.Add(a, uint32(D)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aE)+72))
	if U == 0 {
		goto t
	}
	aF = m.T0[U].(func(*base.Module, int32, int32) int32)(m, D, T)
	a = m.M
	e = aF
u:
	if e != 0 {
		goto v
	}
	V = d
w:
	aa = 0
	ab = V
x:
	Fn746(m, ab)
	a = m.M
	Fn746(m, aa)
	a = m.M
	ac = m.G1
	Fn780(m, ac+75668, 880, ac+2244)
	a = m.M
	E = 0
	ad = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ad == E {
		f = E
		goto g
	}
	i = E
	j = ad
h:
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ae {
		f = i
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = af
	if af != 0 {
		f = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = i
g:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		l = f
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		l = f
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		l = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	l = f
	goto d
l:
	L = (2 - l2) & 3
	if L == 0 {
		C = l2
		goto y
	}
	A = l2
	B = b + 72 + l2<<2
	N = L
z:
	aw = *(*int32)(unsafe.Add(a, uint32(B)))
	if aw == 0 {
		k = A
		goto a
	}
	O = A + 1
	P = N + -1
	if P != 0 {
		A = O
		B = B + 4
		N = P
		goto z
	}
	C = O
y:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = C
	h = b + 72 + C<<2
A:
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if ax == 0 {
		k = g
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if ay != 0 {
		goto B
	}
	k = g + 1
	goto a
n:
	z = 0
	au = m.G1
	av = Fn927(m, l3, G, b+56, z, b+72, l2, n, au+75733, z)
	a = m.M
	if av < z {
		goto b
	}
	goto l
i:
	if l2 != 2 {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
j:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = 0
	ap = m.G1
	aq = Fn927(m, l3, G, b+56, w, b+72, l2, n, ap+75733, w)
	a = m.M
	if aq < w {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto l
o:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto j
B:
	az = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if az == 0 {
		goto q
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aA == 0 {
		goto r
	}
	Q = g + 4
	if Q != 2 {
		g = Q
		h = h + 16
		goto A
	}
	goto e
v:
	p = m.Env.PyNumber_Add(m, d, e)
	a = m.M
	if p == 0 {
		aa = e
		ab = d
		goto x
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto m
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		i = p
		j = c
		goto h
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		i = p
		j = c
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = p
	j = c
	goto h
s:
	S = m.Env.PyObject_Str(m, c)
	a = m.M
	if S != 0 {
		d = S
		goto k
	}
	V = 0
	goto w
t:
	aG = m.Env.PyObject_GetAttr(m, D, T)
	a = m.M
	e = aG
	goto u
}
func Fn1051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, aj, b, ak, u, v, A, w, al, am, e, o, an, ao, ap, p int32
	var B, c, aq, C, ar, D, as, q, at, au, av, E, F, aw, d, ax int32
	var G, ay, H, az, aA, f, x, I, J, aB, aC, g, K, L, aD, N int32
	var aE, O, aF, aG, h, i, j, r, P, Q, s, R, S, T, U, V int32
	var W, aH, aI, t, X, Y, Z, aa, ab, ac, ad, ae, y, af, k, l int32
	var ag, ah, ai, n int32
	var aJ int64
	_, _ = ap, av
	z = 0
	aj = m.G0
	b = aj - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	ak = m.G1
	aJ = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aJ
	if l3 == z {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto a
	}
	if u == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 9357
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 107070
	at = m.G16
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, q+106450, b)
	a = m.M
a:
	ai = m.G1
	Fn780(m, ai+9321, 920, ai+2244)
	a = m.M
	n = 0
c:
	m.G0 = b + 64
	return n
h:
	if d == 0 {
		goto b
	}
	ax = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[31])))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(ay)+72))
	if H == 0 {
		goto s
	}
	az = m.T0[H].(func(*base.Module, int32, int32) int32)(m, d, G)
	a = m.M
	f = az
t:
	x = 0
	if f == x {
		j = d
		r = x
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto i
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[32])))
	g = m.Env.PyNumber_Add(m, f, aC)
	a = m.M
	if g != 0 {
		goto u
	}
	s = f
v:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < R {
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = S
	if S != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
b:
	ae = m.G1
	Fn780(m, ae+9321, 921, ae+2244)
	a = m.M
	y = 0
	af = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if af == y {
		n = y
		goto c
	}
	k = af
	l = y
j:
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ag {
		n = l
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ah
	if ah != 0 {
		n = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	n = l
	goto c
w:
	aw = m.Env.PyObject_GetAttr(m, c, C)
	a = m.M
	d = aw
	goto h
x:
	if e == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
e:
	aq = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[30])))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if D == 0 {
		goto w
	}
	as = m.T0[D].(func(*base.Module, int32, int32) int32)(m, c, C)
	a = m.M
	d = as
	goto h
f:
	if l2 != 1 {
		goto r
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	c = p
	goto e
g:
	w = 0
	al = m.G1
	am = Fn927(m, l3, l1+l2<<2, b+56, w, b+52, l2, u, al+9357, w)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if am < w {
		goto x
	}
	if l2 != 0 {
		c = e
		goto e
	}
	if e != 0 {
		c = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 9357
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 107070
	an = m.G16
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, o+106450, b+32)
	a = m.M
	goto a
q:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < A {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = A + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	goto g
s:
	aA = m.Env.PyObject_GetAttr(m, d, G)
	a = m.M
	f = aA
	goto t
A:
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		goto k
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		goto l
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	t = Fn772(m, aI, b+60, -2147483647)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < X {
		goto m
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Y
	if Y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	if t == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Z {
		goto n
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aa
	if aa != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	ab = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ac {
		k = c
		l = ab
		goto j
	}
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac + 1
	k = c
	l = ad
	goto j
d:
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < P {
		goto o
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	if Q != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	if r == 0 {
		goto b
	}
	s = r
	goto v
u:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto p
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	aD = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[17])))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aE)+72))
	if O == 0 {
		goto B
	}
	aF = m.T0[O].(func(*base.Module, int32, int32) int32)(m, c, N)
	a = m.M
	h = aF
C:
	if h == 0 {
		j = g
		r = x
		goto d
	}
	i = Fn1000(m, g, h, 0)
	a = m.M
	if i != 0 {
		goto A
	}
	j = g
	r = h
	goto d
B:
	aG = m.Env.PyObject_GetAttr(m, c, N)
	a = m.M
	h = aG
	goto C
}
func Fn1444(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ah, b, E, k, F, r, G, s, H, t, I, u, ai, aj, v int32
	var J, w, K, x, L, l, ak, al, am, y, an, ao, N, O, z, A int32
	var ap, B, C, d, e, aq, ar, as, at, P, f, g, c, Q, au, av int32
	var h, R, S, T, U, V, W, X, Y, Z, i, n, aw, ax, ay, o int32
	var aa, ab, p, ac, ad, q, ae, af, ag, j int32
	var az, aA int64
	_, _ = am, ay
	D = 0
	ah = m.G0
	b = ah - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	E = m.G1
	az = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	if l3 == D {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto c
	}
	if k == 0 {
		goto i
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 63925
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29262
	ak = m.G16
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, l+106450, b)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ag = m.G1
	Fn1332(m, ag+63898, 329, ag+2799)
	a = m.M
	j = 0
e:
	m.G0 = b + 96
	return j
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 63925
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 29262
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+106450, b+32)
	a = m.M
	goto c
r:
	i = e + 2
	goto a
s:
	i = e + 3
	goto a
t:
	i = l2 + A
	goto a
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)+88))
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	h = m.Env.PyObject_VectorcallMethod(m, av, b+64, int32(-2147483645), int32(0))
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto l
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if h != 0 {
		goto v
	}
	T = m.G1
	Fn1332(m, T+63898, 334, T+2799)
	a = m.M
v:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto m
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if g == 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < W {
		goto h
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	if X != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	if f == 0 {
		j = h
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		j = h
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		j = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = h
	goto e
n:
	N = 3
	O = l2 & N
	if O == N {
		C = l2
		goto w
	}
	z = b + 80 + l2<<2
	A = 0
x:
	ap = *(*int32)(unsafe.Add(a, uint32(z)))
	if ap == 0 {
		goto t
	}
	B = A + 1
	if O^B != 3 {
		z = z + 4
		A = B
		goto x
	}
	C = l2 + B
w:
	if uint32(l2) < 3 {
		goto b
	}
	d = b + 80 + C<<2
	e = C
y:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if aq == 0 {
		i = e
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ar != 0 {
		goto z
	}
	i = e + 1
	goto a
o:
	y = 0
	an = m.G1
	ao = Fn1408(m, l3, F, b+64, y, b+80, l2, k, an+63925, y)
	a = m.M
	if ao < y {
		goto c
	}
	goto n
i:
	if l2 != 3 {
		goto q
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto b
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	u = 0
	ai = m.G1
	aj = Fn1408(m, l3, F, b+64, u, b+80, l2, k, ai+63925, u)
	a = m.M
	if aj < u {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto n
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto j
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	goto k
z:
	as = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if as == 0 {
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if at == 0 {
		goto s
	}
	P = e + 4
	if P != 3 {
		d = d + 16
		e = P
		goto y
	}
	goto b
	goto b
}
func Fn1965(m *base.Module, l0 int32) {
	a := m.M
	var ao, ap, aq, ar, as, at, au, b, x, y, c, z, A, d, B, C int32
	var e, D, E, f, F, G, g, H, I, h, J, K, i, L, N, j int32
	var O, P, k, Q, R, l, S, T, n, U, V, o, W, X, p, Y int32
	var Z, q, aa, ab, r, ac, ad, s, ae, af, t, ag, ah, u, ai, aj int32
	var v, ak, al, av, am, w, aw, an, ax int32
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+196))
	if ap == 0 {
		goto a
	}
	aq = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if aq != 0 {
		goto a
	}
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+24))
	if at != ar+926 {
		goto a
	}
	au = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if au != 0 {
		goto v
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto d
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto e
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto g
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		goto h
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if i == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		goto i
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if j == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		goto j
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if k == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Q {
		goto k
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	if R != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		goto l
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		goto m
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if o == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if p == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if q == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if r == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ac {
		goto q
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ad
	if ad != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if s == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ae {
		goto r
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = af
	if af != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if t == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ag {
		goto s
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ah
	if ah != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if u == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ai {
		goto t
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aj
	if aj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if v == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ak {
		goto u
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = al
	if al != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	av = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[37])))
	if 7 < w {
		goto w
	}
	aw = *(*int32)(unsafe.Add(a, uint32(am)+16))
	if aw != 104 {
		goto w
	}
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[37]))) = w + 1
	*(*int32)(unsafe.Add(a, uint32(an+921268+w<<2+1176))) = l0
	return
v:
	return
w:
	ax = *(*int32)(unsafe.Add(a, uint32(am)+160))
	m.T0[ax].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto v
}
func Fn2022(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, z, ai, k, A, r, B, s, C, aj, ak, t, D, u, E int32
	var l, al, am, an, ao, ap, F, v, w, G, aq, H, I, x, d, e int32
	var ar, as, at, au, J, av, K, h, f, aw, L, ax, ay, c, N, az int32
	var aA, n, O, y, P, Q, R, S, T, U, V, W, X, g, Y, Z int32
	var aa, ab, i, o, aB, aC, aD, p, ac, ad, q, ae, af, ag, j int32
	var aE int64
	_, _ = an, aD
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aE = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aE
	if l3 == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto h
	}
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto i
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 26082
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29262
	al = m.G16
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+106450, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	ag = m.G1
	Fn1914(m, ag+26049, 123, ag+2217)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 26082
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 29262
	aB = m.G16
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, o+106450, b+32)
	a = m.M
	goto b
r:
	i = d + 2
	goto a
s:
	i = d + 3
	goto a
e:
	av = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[40])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aw)+72))
	if L == 0 {
		goto t
	}
	ax = m.T0[L].(func(*base.Module, int32, int32) int32)(m, f, K)
	a = m.M
	c = ax
u:
	if c == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	n = m.Env.PyObject_VectorcallMethod(m, aA, b+56, int32(-2147483646), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto g
	}
	y = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		Q = y
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto g
	}
	Q = P
w:
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if n == 0 {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	U = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < V {
		g = U
		goto l
	}
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(W))) = V + 1
	g = W
l:
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if h == 0 {
		j = g
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		j = g
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		j = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = g
	goto d
n:
	F = (2 - l2) & 3
	if F == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 72 + l2<<2
	G = F
y:
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if aq == 0 {
		i = v
		goto a
	}
	H = v + 1
	I = G + -1
	if I != 0 {
		v = H
		w = w + 4
		G = I
		goto y
	}
	x = H
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = x
	e = b + 72 + x<<2
z:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if ar == 0 {
		i = d
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if as != 0 {
		goto A
	}
	i = d + 1
	goto a
o:
	ao = m.G1
	ap = Fn2001(m, l3, A, b+56, b+72, l2, k, ao+26082)
	a = m.M
	if ap < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto q
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	aj = m.G1
	ak = Fn2001(m, l3, A, b+56, b+72, l2, k, aj+26082)
	a = m.M
	if ak < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
A:
	at = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if at == 0 {
		goto r
	}
	au = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if au == 0 {
		goto s
	}
	J = d + 4
	if J != 2 {
		d = J
		e = e + 16
		goto z
	}
	goto e
t:
	ay = m.Env.PyObject_GetAttr(m, f, K)
	a = m.M
	c = ay
	goto u
j:
	X = m.G1
	Fn1914(m, X+26049, 124, X+2217)
	a = m.M
	g = 0
	goto l
}
func Fn2203(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, b, C, aj, o, D, u, E, v, F, ak, al, w, G, x, H int32
	var p, am, an, ao, ap, aq, I, y, z, J, ar, K, L, A, g, h int32
	var as, at, au, av, N, i, d, aw, ax, O, P, Q, c, ay, az, aA int32
	var B, aB, aC, aD, aE, aF, aG, aH, aI, R, S, T, U, V, W, e int32
	var X, Y, j, k, Z, aa, f, q, ab, ac, l, r, aJ, aK, aL, s int32
	var ad, ae, t, af, ag, ah, n int32
	var aM int64
	_, _ = ao, aL
	ai = m.G0
	b = ai - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	C = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	aM = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aM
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
	D = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto l
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 91714
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 29262
	am = m.G16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, p+106450, b)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < af {
		goto h
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ag
	if ag != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	ah = m.G1
	Fn2071(m, ah+91442, 264, ah+2406)
	a = m.M
	n = 0
d:
	m.G0 = b + 80
	return n
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ad {
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ae
	if ae != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 91714
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 29262
	aJ = m.G16
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, r+106450, b+32)
	a = m.M
	goto b
s:
	l = g + 2
	goto a
t:
	l = g + 3
	goto a
e:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ax = m.G33
	if aw != ax {
		goto u
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		c = d
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 1
	c = d
m:
	ay = m.G5
	if c != ay {
		goto v
	}
	az = m.G5
	aA = m.G26
	if i != az {
		goto f
	}
	e = aA
g:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		j = e
		k = d
		goto i
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		j = e
		k = d
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = e
	k = d
i:
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		f = j
		goto j
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aa
	if aa != 0 {
		f = j
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	f = j
j:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		n = f
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ab {
		n = f
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ac
	if ac != 0 {
		n = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	n = f
	goto d
n:
	I = (2 - l2) & 3
	if I == 0 {
		A = l2
		goto w
	}
	y = l2
	z = b + 72 + l2<<2
	J = I
x:
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	if ar == 0 {
		l = y
		goto a
	}
	K = y + 1
	L = J + -1
	if L != 0 {
		y = K
		z = z + 4
		J = L
		goto x
	}
	A = K
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = A
	h = b + 72 + A<<2
y:
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if as == 0 {
		l = g
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if at != 0 {
		goto z
	}
	l = g + 1
	goto a
p:
	ap = m.G1
	aq = Fn2161(m, l3, D, b+56, b+72, l2, o, ap+91714)
	a = m.M
	if aq < 0 {
		goto b
	}
	goto n
k:
	if l2 != 2 {
		goto r
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto e
l:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	ak = m.G1
	al = Fn2161(m, l3, D, b+56, b+72, l2, o, ak+91714)
	a = m.M
	if al < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
q:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto l
z:
	au = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if au == 0 {
		goto s
	}
	av = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if av == 0 {
		goto t
	}
	N = g + 4
	if N != 2 {
		g = N
		h = h + 16
		goto y
	}
	goto e
o:
	Fn2049(m, T)
	a = m.M
	U = m.G1
	Fn2071(m, U+91442, 268, U+2406)
	a = m.M
	V = 0
	W = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if W != 0 {
		j = V
		k = W
		goto i
	}
	f = V
	goto j
u:
	P = 0
	Q = m.Env.PyObject_Str(m, d)
	a = m.M
	if Q == P {
		T = P
		goto o
	}
	c = Q
	goto m
f:
	S = m.Env.PyObject_RichCompare(m, i, c, int32(2))
	a = m.M
	if S != 0 {
		e = S
		goto g
	}
	T = c
	goto o
v:
	B = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aB = m.G25
	if B == aB {
		goto f
	}
	aC = m.G27
	if B != aC {
		goto E
	}
	aD = m.G26
	if i == c {
		e = aD
		goto g
	}
	goto f
E:
	aE = m.G33
	if B != aE {
		goto f
	}
	aF = m.G26
	if i == c {
		e = aF
		goto g
	}
	aG = m.G14
	aH = m.G26
	aI = m.Env.PyUnicode_Equal(m, i, c)
	a = m.M
	if aI != 0 {
		goto F
	}
	R = aG
G:
	e = R
	goto g
F:
	R = aH
	goto G
}
func Fn3514(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ay, e, az, o, h, B, aA, aB, aC, C, aD, aE, D, E, p, aF int32
	var F, b, s, G, f, aG, aH, H, aI, t, I, u, J, v, K, w int32
	var L, N, aJ, aK, aL, O, P, Q, R, S, T, U, q, V, W, X int32
	var aM, x, aN, j, Y, Z, aO, aP, aQ, aa, d, aR, aS, y, z, ab int32
	var ac, ad, ae, k, af, i, ag, aT, c, ah, ai, aj, ak, aU, aV, aW int32
	var aX, al, am, an, ao, aY, ap, aZ, aq, a0, ar, a1, a2, l, n, r int32
	var as, at, au, av, A, a3, aw, g, ax int32
	_ = aC
	ay = m.G0
	e = ay - 16
	m.G0 = e
	az = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if az != 0 {
		ax = 0
		goto q
	}
	if l2 == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if h != 0 {
		goto r
	}
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 98260
	aA = m.G43
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, B+10711, e)
	a = m.M
a:
	A = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a3 == A {
		g = A
		goto b
	}
	aw = m.G1
	Fn3495(m)
	a = m.M
	Fn3396(m, aw+37198, 95, aw+2957)
	a = m.M
	g = A
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3409(m, l0)
	a = m.M
	ax = g
q:
	m.G0 = e + 16
	return ax
r:
	C = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aD = m.G11
	if C == aD {
		goto s
	}
	aE = m.G13
	if C != aE {
		goto t
	}
s:
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		E = 0
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = D + 1
	E = 0
u:
	b = h
	s = E
	G = 0
v:
	f = G
w:
	if s != 0 {
		goto x
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aH = m.G11
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aG != aH {
		goto y
	}
	if H <= f {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = *(*int32)(unsafe.Add(a, uint32(aI+f<<2)))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if I < 1073741824 {
		v = t
		K = I
		goto g
	}
	w = t
h:
	T = w
	U = f + 1
z:
	q = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = T
	if q == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < V {
		goto e
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = W
	if W != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	X = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[44])))
	x = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[45])))
	aN = *(*int32)(unsafe.Add(a, uint32(x)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aM, x, aN)
	a = m.M
	if j == 0 {
		goto A
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		d = j
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Y + 1
	d = j
i:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aS = m.G32
	if aR == aS {
		goto B
	}
	k = d
	af = -2147483647
	i = 0
	ag = e + 12
C:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	aT = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aT
	c = Fn3393(m, k, ag, af)
	a = m.M
	if i == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aj {
		goto j
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ak
	if ak != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	if c == 0 {
		l = b
		goto c
	}
	aU = m.G26
	if c == aU {
		goto k
	}
	aV = m.G14
	if c == aV {
		goto k
	}
	aW = m.G5
	if c != aW {
		goto D
	}
k:
	aX = m.G26
	am = base.B2i32(c == aX)
E:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto l
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if am == 0 {
		f = U
		goto w
	}
	aY = m.G26
	ap = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ap {
		goto F
	}
	aZ = m.G26
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ap + 1
F:
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	a0 = m.G26
	if 1073741823 < aq {
		g = a0
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	a1 = m.G26
	if ar != 0 {
		g = a1
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	a2 = m.G26
	g = a2
	goto b
m:
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		goto n
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	if at != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	if n == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < au {
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	if av != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
c:
	n = 0
	r = l
	goto m
t:
	p = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if p == 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(p)+4))
	F = *(*int32)(unsafe.Add(a, uint32(aF)+112))
	if F == 0 {
		l = p
		goto c
	}
	b = p
	s = F
	G = -1
	goto v
d:
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < O {
		goto o
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if P != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
o:
	Q = m.G14
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		g = Q
		goto b
	}
	S = m.G14
	*(*int32)(unsafe.Add(a, uint32(S))) = R + 1
	g = S
	goto b
x:
	L = m.T0[s].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if L != 0 {
		T = L
		U = f
		goto z
	}
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto d
	}
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = Fn3420(m, N, aK)
	a = m.M
	if aL == 0 {
		l = b
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
	w = v
	goto h
y:
	if H <= f {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(b+16+f<<2)))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		w = u
		goto h
	}
	v = u
	K = J
	goto g
A:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto G
	}
	aO = m.G20
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_GivenExceptionMatches(m, Z, aP)
	a = m.M
	if aQ == 0 {
		l = b
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
G:
	aa = Fn3399(m, x)
	a = m.M
	if aa == 0 {
		l = b
		goto c
	}
	d = aa
	goto i
B:
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ab {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ab + 1
H:
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ac {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ac + 1
I:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto p
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	k = y
	af = 2
	i = z
	ag = e + 8
	goto C
D:
	al = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if al < 0 {
		n = c
		r = b
		goto m
	}
	am = al
	goto E
}
func Fn5049(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var az, e, aA, o, h, A, aB, aC, aD, B, aE, aF, C, D, p, aG int32
	var E, b, s, F, f, aH, aI, G, aJ, t, H, u, I, v, J, w int32
	var K, L, aK, aL, aM, N, O, P, Q, R, S, T, q, U, V, W int32
	var aN, x, aO, j, X, Y, aP, aQ, aR, Z, d, aS, aT, y, z, aa int32
	var ab, ac, ad, k, ae, i, af, aU, ag, c, ah, ai, aj, ak, aV, aW int32
	var aX, aY, al, am, an, ao, aZ, ap, a0, aq, a1, ar, a2, a3, l, n int32
	var r, as, at, au, av, a4, aw, ax, g, ay int32
	_ = aD
	az = m.G0
	e = az - 16
	m.G0 = e
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if aA != 0 {
		ay = 0
		goto q
	}
	if l2 == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if h != 0 {
		goto r
	}
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 98260
	aB = m.G43
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, A+10711, e)
	a = m.M
a:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a4 != 0 {
		goto s
	}
	g = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4670(m, l0)
	a = m.M
	ay = g
q:
	m.G0 = e + 16
	return ay
r:
	B = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aE = m.G11
	if B == aE {
		goto t
	}
	aF = m.G13
	if B != aF {
		goto u
	}
t:
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		D = 0
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = C + 1
	D = 0
v:
	b = h
	s = D
	F = 0
w:
	f = F
x:
	if s != 0 {
		goto y
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aI = m.G11
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aH != aI {
		goto z
	}
	if G <= f {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = *(*int32)(unsafe.Add(a, uint32(aJ+f<<2)))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if H < 1073741824 {
		v = t
		J = H
		goto g
	}
	w = t
h:
	S = w
	T = f + 1
A:
	q = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = S
	if q == 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < U {
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = V
	if V != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	W = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[46])))
	x = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[47])))
	aO = *(*int32)(unsafe.Add(a, uint32(x)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aN, x, aO)
	a = m.M
	if j == 0 {
		goto B
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		d = j
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = X + 1
	d = j
i:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aT = m.G32
	if aS == aT {
		goto C
	}
	k = d
	ae = -2147483647
	i = 0
	af = e + 12
D:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	aU = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aU
	ag = 0
	c = Fn4655(m, k, af, ae, ag)
	a = m.M
	if i == ag {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aj {
		goto j
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ak
	if ak != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	if c == 0 {
		l = b
		goto c
	}
	aV = m.G26
	if c == aV {
		goto k
	}
	aW = m.G14
	if c == aW {
		goto k
	}
	aX = m.G5
	if c != aX {
		goto E
	}
k:
	aY = m.G26
	am = base.B2i32(c == aY)
F:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto l
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if am == 0 {
		f = T
		goto x
	}
	aZ = m.G26
	ap = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ap {
		goto G
	}
	a0 = m.G26
	*(*int32)(unsafe.Add(a, uint32(a0))) = ap + 1
G:
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	a1 = m.G26
	if 1073741823 < aq {
		g = a1
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	a2 = m.G26
	if ar != 0 {
		g = a2
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	a3 = m.G26
	g = a3
	goto b
m:
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		goto n
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	if at != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	if n == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < au {
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	if av != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
c:
	n = 0
	r = l
	goto m
u:
	p = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if p == 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	E = *(*int32)(unsafe.Add(a, uint32(aG)+112))
	if E == 0 {
		l = p
		goto c
	}
	b = p
	s = E
	F = -1
	goto w
d:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		goto o
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
o:
	P = m.G14
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		g = P
		goto b
	}
	R = m.G14
	*(*int32)(unsafe.Add(a, uint32(R))) = Q + 1
	g = R
	goto b
y:
	K = m.T0[s].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if K != 0 {
		S = K
		T = f
		goto A
	}
	L = m.Env.PyErr_Occurred(m)
	a = m.M
	if L == 0 {
		goto d
	}
	aK = m.G15
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = Fn4694(m, L, aL)
	a = m.M
	if aM == 0 {
		l = b
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
	w = v
	goto h
z:
	if G <= f {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(b+16+f<<2)))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		w = u
		goto h
	}
	v = u
	J = I
	goto g
B:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto H
	}
	aP = m.G20
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_GivenExceptionMatches(m, Y, aQ)
	a = m.M
	if aR == 0 {
		l = b
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
H:
	Z = Fn4666(m, x)
	a = m.M
	if Z == 0 {
		l = b
		goto c
	}
	d = Z
	goto i
C:
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aa {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aa + 1
I:
	ab = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ab {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ab + 1
J:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	k = y
	ae = 2
	i = z
	af = e + 8
	goto D
E:
	al = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if al < 0 {
		n = c
		r = b
		goto m
	}
	am = al
	goto F
s:
	aw = 0
	Fn4949(m, aw)
	a = m.M
	ax = m.G1
	Fn4659(m, ax+37198, 1505, ax+1823)
	a = m.M
	g = aw
	goto b
}
func Fn5694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ah, b, D, i, E, s, F, t, G, u, H, ai, aj, v, I int32
	var w, J, x, K, j, ak, al, am, an, ao, L, N, y, z, ap, A int32
	var B, d, e, aq, ar, as, at, O, c, P, au, av, aw, Q, ax, ay int32
	var az, R, S, T, f, k, U, V, l, W, X, n, Y, Z, g, o int32
	var aA, aB, aC, p, aa, ab, q, ac, ad, r, ae, af, ag, h int32
	var aD, aE int64
	_, _ = am, aC
	C = 0
	ah = m.G0
	b = ah - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	D = m.G1
	aD = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	if l3 == C {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto c
	}
	if i == 0 {
		goto k
	}
	E = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 96382
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 29262
	ak = m.G16
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, j+106450, b)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	if ad != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	ag = m.G1
	Fn5594(m, ag+96287, 42, ag+1976)
	a = m.M
	h = 0
e:
	m.G0 = b + 96
	return h
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	if ab != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 96382
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 29262
	aA = m.G16
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, o+106450, b+32)
	a = m.M
	goto c
r:
	g = e + 2
	goto a
s:
	g = e + 3
	goto a
t:
	g = l2 + z
	goto a
b:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		goto h
	}
	P = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[50])))
	av = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[51])))
	aw = m.Env.PyDict_SetItem(m, c, au, av)
	a = m.M
	if aw < 0 {
		goto u
	}
	Q = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[52])))
	ay = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[53])))
	az = m.Env.PyDict_SetItem(m, c, ax, ay)
	a = m.M
	if -1 < az {
		f = c
		goto v
	}
u:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto h
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	T = m.G1
	Fn5594(m, T+96287, 46, T+1976)
	a = m.M
	f = 0
v:
	k = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if k == 0 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < U {
		goto i
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = V
	if V != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	l = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if l == 0 {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		goto j
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	n = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if n == 0 {
		h = f
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		h = f
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Z
	if Z != 0 {
		h = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	h = f
	goto e
n:
	L = 3
	N = l2 & L
	if N == L {
		B = l2
		goto w
	}
	y = b + 80 + l2<<2
	z = 0
x:
	ap = *(*int32)(unsafe.Add(a, uint32(y)))
	if ap == 0 {
		goto t
	}
	A = z + 1
	if N^A != 3 {
		y = y + 4
		z = A
		goto x
	}
	B = l2 + A
w:
	if uint32(l2) < 3 {
		goto b
	}
	d = b + 80 + B<<2
	e = B
y:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if aq == 0 {
		g = e
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ar != 0 {
		goto z
	}
	g = e + 1
	goto a
o:
	an = m.G1
	ao = Fn5685(m, l3, E, b+64, b+80, l2, i, an+96382)
	a = m.M
	if ao < 0 {
		goto c
	}
	goto n
k:
	if l2 != 3 {
		goto q
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto b
l:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	ai = m.G1
	aj = Fn5685(m, l3, E, b+64, b+80, l2, i, ai+96382)
	a = m.M
	if aj < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto n
m:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	goto l
p:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	goto m
z:
	as = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if as == 0 {
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if at == 0 {
		goto s
	}
	O = e + 4
	if O != 3 {
		d = d + 16
		e = O
		goto y
	}
	goto b
	goto b
}
func Fn5877(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, n, e, f, o, p, g, b, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, d, h, i, j, k, l int32
	c = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(n)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f {
		g = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	g = p
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	b = m.Env.X_PyDict_NewPresized(m, int32(31))
	a = m.M
	if b == 0 {
		goto a
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[54])))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	u = m.Env.PyDict_SetItem(m, b, r, t)
	a = m.M
	if u < 0 {
		goto a
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[55])))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	z = m.Env.PyDict_SetItem(m, b, w, y)
	a = m.M
	if z < 0 {
		goto a
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[56])))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	D = *(*int32)(unsafe.Add(a, uint32(C)+20))
	E = m.Env.PyDict_SetItem(m, b, B, D)
	a = m.M
	if E < 0 {
		goto a
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[57])))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	I = *(*int32)(unsafe.Add(a, uint32(H)+24))
	J = m.Env.PyDict_SetItem(m, b, G, I)
	a = m.M
	if J < 0 {
		goto a
	}
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[58])))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	O = *(*int32)(unsafe.Add(a, uint32(N)+28))
	P = m.Env.PyDict_SetItem(m, b, L, O)
	a = m.M
	if P < 0 {
		goto a
	}
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[59])))
	S = m.G26
	T = m.Env.PyDict_SetItem(m, b, R, S)
	a = m.M
	if T < 0 {
		goto a
	}
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[60])))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	X = *(*int32)(unsafe.Add(a, uint32(W)+32))
	Y = m.Env.PyDict_SetItem(m, b, V, X)
	a = m.M
	if Y < 0 {
		goto a
	}
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[61])))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+36))
	ad = m.Env.PyDict_SetItem(m, b, aa, ac)
	a = m.M
	if ad < 0 {
		goto a
	}
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[62])))
	ag = m.G5
	ah = m.Env.PyDict_SetItem(m, b, af, ag)
	a = m.M
	if ah < 0 {
		goto a
	}
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[63])))
	ak = m.G5
	al = m.Env.PyDict_SetItem(m, b, aj, ak)
	a = m.M
	if al < 0 {
		goto a
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[64])))
	ao = m.G5
	ap = m.Env.PyDict_SetItem(m, b, an, ao)
	a = m.M
	if ap < 0 {
		goto a
	}
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[65])))
	as = m.G5
	at = m.Env.PyDict_SetItem(m, b, ar, as)
	a = m.M
	if at < 0 {
		goto a
	}
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[66])))
	aw = m.G5
	ax = m.Env.PyDict_SetItem(m, b, av, aw)
	a = m.M
	if ax < 0 {
		goto a
	}
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[67])))
	aA = m.G5
	aB = m.Env.PyDict_SetItem(m, b, az, aA)
	a = m.M
	if aB < 0 {
		goto a
	}
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[68])))
	aE = m.G5
	aF = m.Env.PyDict_SetItem(m, b, aD, aE)
	a = m.M
	if aF < 0 {
		goto a
	}
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[69])))
	aI = m.G5
	aJ = m.Env.PyDict_SetItem(m, b, aH, aI)
	a = m.M
	if aJ < 0 {
		goto a
	}
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[70])))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+40))
	aO = m.Env.PyDict_SetItem(m, b, aL, aN)
	a = m.M
	if aO < 0 {
		goto a
	}
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[71])))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+44))
	aT = m.Env.PyDict_SetItem(m, b, aQ, aS)
	a = m.M
	if aT < 0 {
		goto a
	}
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[72])))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+48))
	aY = m.Env.PyDict_SetItem(m, b, aV, aX)
	a = m.M
	if aY < 0 {
		goto a
	}
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[73])))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+52))
	a3 = m.Env.PyDict_SetItem(m, b, a0, a2)
	a = m.M
	if a3 < 0 {
		goto a
	}
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[74])))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+56))
	a8 = m.Env.PyDict_SetItem(m, b, a5, a7)
	a = m.M
	if a8 < 0 {
		goto a
	}
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[75])))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+60))
	bd = m.Env.PyDict_SetItem(m, b, ba, bc)
	a = m.M
	if bd < 0 {
		goto a
	}
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[76])))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+64))
	bi = m.Env.PyDict_SetItem(m, b, bf, bh)
	a = m.M
	if bi < 0 {
		goto a
	}
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[77])))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+68))
	bn = m.Env.PyDict_SetItem(m, b, bk, bm)
	a = m.M
	if bn < 0 {
		goto a
	}
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[78])))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	bs = m.Env.PyDict_SetItem(m, b, bp, br)
	a = m.M
	if bs < 0 {
		goto a
	}
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[79])))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+76))
	bx = m.Env.PyDict_SetItem(m, b, bu, bw)
	a = m.M
	if bx < 0 {
		goto a
	}
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[80])))
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+80))
	bC = m.Env.PyDict_SetItem(m, b, bz, bB)
	a = m.M
	if bC < 0 {
		goto a
	}
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[81])))
	bF = m.G5
	bG = m.Env.PyDict_SetItem(m, b, bE, bF)
	a = m.M
	if bG < 0 {
		goto a
	}
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[82])))
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+84))
	bL = m.Env.PyDict_SetItem(m, b, bI, bK)
	a = m.M
	if bL < 0 {
		goto a
	}
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[83])))
	bO = m.G26
	bP = m.Env.PyDict_SetItem(m, b, bN, bO)
	a = m.M
	if bP < 0 {
		goto a
	}
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[84])))
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+88))
	bU = m.Env.PyDict_SetItem(m, b, bR, bT)
	a = m.M
	if bU < 0 {
		goto a
	}
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	return d
b:
	l = m.G1
	Fn5882(m, l+87467, 734, l+1538)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn5879(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, o, e, f, p, q, g, b, r, s, t, u, v, w, x, y int32
	var z, h, A, B, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, d, i, j, k int32
	var l, n int32
	c = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if c == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(o)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f {
		g = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f + 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	g = q
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	b = m.Env.X_PyDict_NewPresized(m, int32(32))
	a = m.M
	if b == 0 {
		goto a
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[54])))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	v = m.Env.PyDict_SetItem(m, b, s, u)
	a = m.M
	if v < 0 {
		goto a
	}
	w = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[85])))
	y = m.G5
	z = m.Env.PyDict_SetItem(m, b, x, y)
	a = m.M
	if z < 0 {
		goto a
	}
	h = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[86])))
	B = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[87])))
	C = m.Env.PyDict_SetItem(m, b, A, B)
	a = m.M
	if C < 0 {
		goto a
	}
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[55])))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	G = *(*int32)(unsafe.Add(a, uint32(F)+16))
	H = m.Env.PyDict_SetItem(m, b, E, G)
	a = m.M
	if H < 0 {
		goto a
	}
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[56])))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	L = *(*int32)(unsafe.Add(a, uint32(K)+20))
	N = m.Env.PyDict_SetItem(m, b, J, L)
	a = m.M
	if N < 0 {
		goto a
	}
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[57])))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	S = m.Env.PyDict_SetItem(m, b, P, R)
	a = m.M
	if S < 0 {
		goto a
	}
	T = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[58])))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	W = *(*int32)(unsafe.Add(a, uint32(V)+28))
	X = m.Env.PyDict_SetItem(m, b, U, W)
	a = m.M
	if X < 0 {
		goto a
	}
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[60])))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	ac = m.Env.PyDict_SetItem(m, b, Z, ab)
	a = m.M
	if ac < 0 {
		goto a
	}
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[61])))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+36))
	ah = m.Env.PyDict_SetItem(m, b, ae, ag)
	a = m.M
	if ah < 0 {
		goto a
	}
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[62])))
	ak = m.G5
	al = m.Env.PyDict_SetItem(m, b, aj, ak)
	a = m.M
	if al < 0 {
		goto a
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[63])))
	ao = m.G5
	ap = m.Env.PyDict_SetItem(m, b, an, ao)
	a = m.M
	if ap < 0 {
		goto a
	}
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[64])))
	as = m.G5
	at = m.Env.PyDict_SetItem(m, b, ar, as)
	a = m.M
	if at < 0 {
		goto a
	}
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[65])))
	aw = m.G5
	ax = m.Env.PyDict_SetItem(m, b, av, aw)
	a = m.M
	if ax < 0 {
		goto a
	}
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[66])))
	aA = m.G5
	aB = m.Env.PyDict_SetItem(m, b, az, aA)
	a = m.M
	if aB < 0 {
		goto a
	}
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[67])))
	aE = m.G5
	aF = m.Env.PyDict_SetItem(m, b, aD, aE)
	a = m.M
	if aF < 0 {
		goto a
	}
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[68])))
	aI = m.G5
	aJ = m.Env.PyDict_SetItem(m, b, aH, aI)
	a = m.M
	if aJ < 0 {
		goto a
	}
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[69])))
	aM = m.G5
	aN = m.Env.PyDict_SetItem(m, b, aL, aM)
	a = m.M
	if aN < 0 {
		goto a
	}
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[70])))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+40))
	aS = m.Env.PyDict_SetItem(m, b, aP, aR)
	a = m.M
	if aS < 0 {
		goto a
	}
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[71])))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+44))
	aX = m.Env.PyDict_SetItem(m, b, aU, aW)
	a = m.M
	if aX < 0 {
		goto a
	}
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[72])))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+48))
	a2 = m.Env.PyDict_SetItem(m, b, aZ, a1)
	a = m.M
	if a2 < 0 {
		goto a
	}
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[73])))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+52))
	a7 = m.Env.PyDict_SetItem(m, b, a4, a6)
	a = m.M
	if a7 < 0 {
		goto a
	}
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[74])))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+56))
	bc = m.Env.PyDict_SetItem(m, b, a9, bb)
	a = m.M
	if bc < 0 {
		goto a
	}
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[75])))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+60))
	bh = m.Env.PyDict_SetItem(m, b, be, bg)
	a = m.M
	if bh < 0 {
		goto a
	}
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[76])))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+64))
	bm = m.Env.PyDict_SetItem(m, b, bj, bl)
	a = m.M
	if bm < 0 {
		goto a
	}
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[77])))
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+68))
	br = m.Env.PyDict_SetItem(m, b, bo, bq)
	a = m.M
	if br < 0 {
		goto a
	}
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[78])))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	bw = m.Env.PyDict_SetItem(m, b, bt, bv)
	a = m.M
	if bw < 0 {
		goto a
	}
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[79])))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+76))
	bB = m.Env.PyDict_SetItem(m, b, by, bA)
	a = m.M
	if bB < 0 {
		goto a
	}
	bC = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[80])))
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+80))
	bG = m.Env.PyDict_SetItem(m, b, bD, bF)
	a = m.M
	if bG < 0 {
		goto a
	}
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[81])))
	bJ = m.G5
	bK = m.Env.PyDict_SetItem(m, b, bI, bJ)
	a = m.M
	if bK < 0 {
		goto a
	}
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[82])))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+84))
	bP = m.Env.PyDict_SetItem(m, b, bM, bO)
	a = m.M
	if bP < 0 {
		goto a
	}
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[83])))
	bS = m.G26
	bT = m.Env.PyDict_SetItem(m, b, bR, bS)
	a = m.M
	if bT < 0 {
		goto a
	}
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[84])))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+88))
	bY = m.Env.PyDict_SetItem(m, b, bV, bX)
	a = m.M
	if bY < 0 {
		goto a
	}
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	return d
b:
	n = m.G1
	Fn5882(m, n+87467, 1386, n+1538)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		goto b
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn5880(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, o, e, f, p, q, g, b, r, s, t, u, v, h, w, x int32
	var y, z, A, B, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, d, i, j, k, l, n int32
	c = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if c == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(o)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f {
		g = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f + 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	g = q
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	b = m.Env.X_PyDict_NewPresized(m, int32(31))
	a = m.M
	if b == 0 {
		goto a
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[54])))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	v = m.Env.PyDict_SetItem(m, b, s, u)
	a = m.M
	if v < 0 {
		goto a
	}
	h = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[86])))
	x = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[88])))
	y = m.Env.PyDict_SetItem(m, b, w, x)
	a = m.M
	if y < 0 {
		goto a
	}
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[55])))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	C = *(*int32)(unsafe.Add(a, uint32(B)+16))
	D = m.Env.PyDict_SetItem(m, b, A, C)
	a = m.M
	if D < 0 {
		goto a
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[56])))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	H = *(*int32)(unsafe.Add(a, uint32(G)+20))
	I = m.Env.PyDict_SetItem(m, b, F, H)
	a = m.M
	if I < 0 {
		goto a
	}
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[57])))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	N = *(*int32)(unsafe.Add(a, uint32(L)+24))
	O = m.Env.PyDict_SetItem(m, b, K, N)
	a = m.M
	if O < 0 {
		goto a
	}
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[58])))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	S = *(*int32)(unsafe.Add(a, uint32(R)+28))
	T = m.Env.PyDict_SetItem(m, b, Q, S)
	a = m.M
	if T < 0 {
		goto a
	}
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[60])))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	X = *(*int32)(unsafe.Add(a, uint32(W)+32))
	Y = m.Env.PyDict_SetItem(m, b, V, X)
	a = m.M
	if Y < 0 {
		goto a
	}
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[61])))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+36))
	ad = m.Env.PyDict_SetItem(m, b, aa, ac)
	a = m.M
	if ad < 0 {
		goto a
	}
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[62])))
	ag = m.G5
	ah = m.Env.PyDict_SetItem(m, b, af, ag)
	a = m.M
	if ah < 0 {
		goto a
	}
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[63])))
	ak = m.G5
	al = m.Env.PyDict_SetItem(m, b, aj, ak)
	a = m.M
	if al < 0 {
		goto a
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[64])))
	ao = m.G5
	ap = m.Env.PyDict_SetItem(m, b, an, ao)
	a = m.M
	if ap < 0 {
		goto a
	}
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[65])))
	as = m.G5
	at = m.Env.PyDict_SetItem(m, b, ar, as)
	a = m.M
	if at < 0 {
		goto a
	}
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[66])))
	aw = m.G5
	ax = m.Env.PyDict_SetItem(m, b, av, aw)
	a = m.M
	if ax < 0 {
		goto a
	}
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[67])))
	aA = m.G5
	aB = m.Env.PyDict_SetItem(m, b, az, aA)
	a = m.M
	if aB < 0 {
		goto a
	}
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[68])))
	aE = m.G5
	aF = m.Env.PyDict_SetItem(m, b, aD, aE)
	a = m.M
	if aF < 0 {
		goto a
	}
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[69])))
	aI = m.G5
	aJ = m.Env.PyDict_SetItem(m, b, aH, aI)
	a = m.M
	if aJ < 0 {
		goto a
	}
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[70])))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+40))
	aO = m.Env.PyDict_SetItem(m, b, aL, aN)
	a = m.M
	if aO < 0 {
		goto a
	}
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[71])))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+44))
	aT = m.Env.PyDict_SetItem(m, b, aQ, aS)
	a = m.M
	if aT < 0 {
		goto a
	}
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[72])))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+48))
	aY = m.Env.PyDict_SetItem(m, b, aV, aX)
	a = m.M
	if aY < 0 {
		goto a
	}
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[73])))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+52))
	a3 = m.Env.PyDict_SetItem(m, b, a0, a2)
	a = m.M
	if a3 < 0 {
		goto a
	}
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[74])))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+56))
	a8 = m.Env.PyDict_SetItem(m, b, a5, a7)
	a = m.M
	if a8 < 0 {
		goto a
	}
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[75])))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+60))
	bd = m.Env.PyDict_SetItem(m, b, ba, bc)
	a = m.M
	if bd < 0 {
		goto a
	}
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[76])))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+64))
	bi = m.Env.PyDict_SetItem(m, b, bf, bh)
	a = m.M
	if bi < 0 {
		goto a
	}
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[77])))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+68))
	bn = m.Env.PyDict_SetItem(m, b, bk, bm)
	a = m.M
	if bn < 0 {
		goto a
	}
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[78])))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	bs = m.Env.PyDict_SetItem(m, b, bp, br)
	a = m.M
	if bs < 0 {
		goto a
	}
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[79])))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+76))
	bx = m.Env.PyDict_SetItem(m, b, bu, bw)
	a = m.M
	if bx < 0 {
		goto a
	}
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[80])))
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+80))
	bC = m.Env.PyDict_SetItem(m, b, bz, bB)
	a = m.M
	if bC < 0 {
		goto a
	}
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[81])))
	bF = m.G5
	bG = m.Env.PyDict_SetItem(m, b, bE, bF)
	a = m.M
	if bG < 0 {
		goto a
	}
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[82])))
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+84))
	bL = m.Env.PyDict_SetItem(m, b, bI, bK)
	a = m.M
	if bL < 0 {
		goto a
	}
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[83])))
	bO = m.G26
	bP = m.Env.PyDict_SetItem(m, b, bN, bO)
	a = m.M
	if bP < 0 {
		goto a
	}
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[84])))
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+88))
	bU = m.Env.PyDict_SetItem(m, b, bR, bT)
	a = m.M
	if bU < 0 {
		goto a
	}
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	return d
b:
	n = m.G1
	Fn5882(m, n+87467, 1731, n+1538)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		goto b
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn5881(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, o, e, f, p, q, g, b, r, s, t, u, v, h, w, x int32
	var y, z, A, B, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, d, i, j, k, l, n int32
	c = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if c == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(o)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f {
		g = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f + 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	g = q
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	b = m.Env.X_PyDict_NewPresized(m, int32(31))
	a = m.M
	if b == 0 {
		goto a
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[54])))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	v = m.Env.PyDict_SetItem(m, b, s, u)
	a = m.M
	if v < 0 {
		goto a
	}
	h = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[86])))
	x = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[89])))
	y = m.Env.PyDict_SetItem(m, b, w, x)
	a = m.M
	if y < 0 {
		goto a
	}
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[55])))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	C = *(*int32)(unsafe.Add(a, uint32(B)+16))
	D = m.Env.PyDict_SetItem(m, b, A, C)
	a = m.M
	if D < 0 {
		goto a
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[56])))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	H = *(*int32)(unsafe.Add(a, uint32(G)+20))
	I = m.Env.PyDict_SetItem(m, b, F, H)
	a = m.M
	if I < 0 {
		goto a
	}
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[57])))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	N = *(*int32)(unsafe.Add(a, uint32(L)+24))
	O = m.Env.PyDict_SetItem(m, b, K, N)
	a = m.M
	if O < 0 {
		goto a
	}
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[58])))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	S = *(*int32)(unsafe.Add(a, uint32(R)+28))
	T = m.Env.PyDict_SetItem(m, b, Q, S)
	a = m.M
	if T < 0 {
		goto a
	}
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[60])))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	X = *(*int32)(unsafe.Add(a, uint32(W)+32))
	Y = m.Env.PyDict_SetItem(m, b, V, X)
	a = m.M
	if Y < 0 {
		goto a
	}
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[61])))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+36))
	ad = m.Env.PyDict_SetItem(m, b, aa, ac)
	a = m.M
	if ad < 0 {
		goto a
	}
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[62])))
	ag = m.G5
	ah = m.Env.PyDict_SetItem(m, b, af, ag)
	a = m.M
	if ah < 0 {
		goto a
	}
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[63])))
	ak = m.G5
	al = m.Env.PyDict_SetItem(m, b, aj, ak)
	a = m.M
	if al < 0 {
		goto a
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[64])))
	ao = m.G5
	ap = m.Env.PyDict_SetItem(m, b, an, ao)
	a = m.M
	if ap < 0 {
		goto a
	}
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[65])))
	as = m.G5
	at = m.Env.PyDict_SetItem(m, b, ar, as)
	a = m.M
	if at < 0 {
		goto a
	}
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[66])))
	aw = m.G5
	ax = m.Env.PyDict_SetItem(m, b, av, aw)
	a = m.M
	if ax < 0 {
		goto a
	}
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[67])))
	aA = m.G5
	aB = m.Env.PyDict_SetItem(m, b, az, aA)
	a = m.M
	if aB < 0 {
		goto a
	}
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[68])))
	aE = m.G5
	aF = m.Env.PyDict_SetItem(m, b, aD, aE)
	a = m.M
	if aF < 0 {
		goto a
	}
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[69])))
	aI = m.G5
	aJ = m.Env.PyDict_SetItem(m, b, aH, aI)
	a = m.M
	if aJ < 0 {
		goto a
	}
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[70])))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+40))
	aO = m.Env.PyDict_SetItem(m, b, aL, aN)
	a = m.M
	if aO < 0 {
		goto a
	}
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[71])))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+44))
	aT = m.Env.PyDict_SetItem(m, b, aQ, aS)
	a = m.M
	if aT < 0 {
		goto a
	}
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[72])))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+48))
	aY = m.Env.PyDict_SetItem(m, b, aV, aX)
	a = m.M
	if aY < 0 {
		goto a
	}
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[73])))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+52))
	a3 = m.Env.PyDict_SetItem(m, b, a0, a2)
	a = m.M
	if a3 < 0 {
		goto a
	}
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[74])))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+56))
	a8 = m.Env.PyDict_SetItem(m, b, a5, a7)
	a = m.M
	if a8 < 0 {
		goto a
	}
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[75])))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+60))
	bd = m.Env.PyDict_SetItem(m, b, ba, bc)
	a = m.M
	if bd < 0 {
		goto a
	}
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[76])))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+64))
	bi = m.Env.PyDict_SetItem(m, b, bf, bh)
	a = m.M
	if bi < 0 {
		goto a
	}
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[77])))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+68))
	bn = m.Env.PyDict_SetItem(m, b, bk, bm)
	a = m.M
	if bn < 0 {
		goto a
	}
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[78])))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	bs = m.Env.PyDict_SetItem(m, b, bp, br)
	a = m.M
	if bs < 0 {
		goto a
	}
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[79])))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+76))
	bx = m.Env.PyDict_SetItem(m, b, bu, bw)
	a = m.M
	if bx < 0 {
		goto a
	}
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[80])))
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+80))
	bC = m.Env.PyDict_SetItem(m, b, bz, bB)
	a = m.M
	if bC < 0 {
		goto a
	}
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[81])))
	bF = m.G5
	bG = m.Env.PyDict_SetItem(m, b, bE, bF)
	a = m.M
	if bG < 0 {
		goto a
	}
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[82])))
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+84))
	bL = m.Env.PyDict_SetItem(m, b, bI, bK)
	a = m.M
	if bL < 0 {
		goto a
	}
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[83])))
	bO = m.G26
	bP = m.Env.PyDict_SetItem(m, b, bN, bO)
	a = m.M
	if bP < 0 {
		goto a
	}
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[84])))
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+88))
	bU = m.Env.PyDict_SetItem(m, b, bR, bT)
	a = m.M
	if bU < 0 {
		goto a
	}
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	return d
b:
	n = m.G1
	Fn5882(m, n+87467, 2061, n+1538)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		goto b
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn5969(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, n, e, f, o, p, g, b, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, d, h, i, j, k, l int32
	c = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(n)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f {
		g = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	g = p
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	b = m.Env.X_PyDict_NewPresized(m, int32(31))
	a = m.M
	if b == 0 {
		goto a
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[90])))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	u = m.Env.PyDict_SetItem(m, b, r, t)
	a = m.M
	if u < 0 {
		goto a
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[91])))
	x = m.G5
	y = m.Env.PyDict_SetItem(m, b, w, x)
	a = m.M
	if y < 0 {
		goto a
	}
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[92])))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	C = *(*int32)(unsafe.Add(a, uint32(B)+16))
	D = m.Env.PyDict_SetItem(m, b, A, C)
	a = m.M
	if D < 0 {
		goto a
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[93])))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	H = *(*int32)(unsafe.Add(a, uint32(G)+20))
	I = m.Env.PyDict_SetItem(m, b, F, H)
	a = m.M
	if I < 0 {
		goto a
	}
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[94])))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	N = *(*int32)(unsafe.Add(a, uint32(L)+24))
	O = m.Env.PyDict_SetItem(m, b, K, N)
	a = m.M
	if O < 0 {
		goto a
	}
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[95])))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	S = *(*int32)(unsafe.Add(a, uint32(R)+28))
	T = m.Env.PyDict_SetItem(m, b, Q, S)
	a = m.M
	if T < 0 {
		goto a
	}
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[96])))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	X = *(*int32)(unsafe.Add(a, uint32(W)+32))
	Y = m.Env.PyDict_SetItem(m, b, V, X)
	a = m.M
	if Y < 0 {
		goto a
	}
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[97])))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+36))
	ad = m.Env.PyDict_SetItem(m, b, aa, ac)
	a = m.M
	if ad < 0 {
		goto a
	}
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[98])))
	ag = m.G5
	ah = m.Env.PyDict_SetItem(m, b, af, ag)
	a = m.M
	if ah < 0 {
		goto a
	}
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[99])))
	ak = m.G5
	al = m.Env.PyDict_SetItem(m, b, aj, ak)
	a = m.M
	if al < 0 {
		goto a
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[100])))
	ao = m.G5
	ap = m.Env.PyDict_SetItem(m, b, an, ao)
	a = m.M
	if ap < 0 {
		goto a
	}
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[101])))
	as = m.G5
	at = m.Env.PyDict_SetItem(m, b, ar, as)
	a = m.M
	if at < 0 {
		goto a
	}
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[102])))
	aw = m.G5
	ax = m.Env.PyDict_SetItem(m, b, av, aw)
	a = m.M
	if ax < 0 {
		goto a
	}
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[103])))
	aA = m.G5
	aB = m.Env.PyDict_SetItem(m, b, az, aA)
	a = m.M
	if aB < 0 {
		goto a
	}
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[104])))
	aE = m.G5
	aF = m.Env.PyDict_SetItem(m, b, aD, aE)
	a = m.M
	if aF < 0 {
		goto a
	}
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[105])))
	aI = m.G5
	aJ = m.Env.PyDict_SetItem(m, b, aH, aI)
	a = m.M
	if aJ < 0 {
		goto a
	}
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[106])))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+40))
	aO = m.Env.PyDict_SetItem(m, b, aL, aN)
	a = m.M
	if aO < 0 {
		goto a
	}
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[107])))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+44))
	aT = m.Env.PyDict_SetItem(m, b, aQ, aS)
	a = m.M
	if aT < 0 {
		goto a
	}
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[108])))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+48))
	aY = m.Env.PyDict_SetItem(m, b, aV, aX)
	a = m.M
	if aY < 0 {
		goto a
	}
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[109])))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+52))
	a3 = m.Env.PyDict_SetItem(m, b, a0, a2)
	a = m.M
	if a3 < 0 {
		goto a
	}
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[110])))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+56))
	a8 = m.Env.PyDict_SetItem(m, b, a5, a7)
	a = m.M
	if a8 < 0 {
		goto a
	}
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[111])))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+60))
	bd = m.Env.PyDict_SetItem(m, b, ba, bc)
	a = m.M
	if bd < 0 {
		goto a
	}
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[112])))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+64))
	bi = m.Env.PyDict_SetItem(m, b, bf, bh)
	a = m.M
	if bi < 0 {
		goto a
	}
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[113])))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+68))
	bn = m.Env.PyDict_SetItem(m, b, bk, bm)
	a = m.M
	if bn < 0 {
		goto a
	}
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[114])))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	bs = m.Env.PyDict_SetItem(m, b, bp, br)
	a = m.M
	if bs < 0 {
		goto a
	}
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[115])))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+76))
	bx = m.Env.PyDict_SetItem(m, b, bu, bw)
	a = m.M
	if bx < 0 {
		goto a
	}
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[116])))
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+80))
	bC = m.Env.PyDict_SetItem(m, b, bz, bB)
	a = m.M
	if bC < 0 {
		goto a
	}
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[117])))
	bF = m.G5
	bG = m.Env.PyDict_SetItem(m, b, bE, bF)
	a = m.M
	if bG < 0 {
		goto a
	}
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[118])))
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+84))
	bL = m.Env.PyDict_SetItem(m, b, bI, bK)
	a = m.M
	if bL < 0 {
		goto a
	}
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[119])))
	bO = m.G26
	bP = m.Env.PyDict_SetItem(m, b, bN, bO)
	a = m.M
	if bP < 0 {
		goto a
	}
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[120])))
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+88))
	bU = m.Env.PyDict_SetItem(m, b, bR, bT)
	a = m.M
	if bU < 0 {
		goto a
	}
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	return d
b:
	l = m.G1
	Fn5981(m, l+87561, 31, l+1665)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn5972(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, n, e, f, o, p, g, b, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, d, h, i, j, k, l int32
	c = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(n)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f {
		g = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	g = p
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	b = m.Env.X_PyDict_NewPresized(m, int32(31))
	a = m.M
	if b == 0 {
		goto a
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[90])))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	u = m.Env.PyDict_SetItem(m, b, r, t)
	a = m.M
	if u < 0 {
		goto a
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[91])))
	x = m.G5
	y = m.Env.PyDict_SetItem(m, b, w, x)
	a = m.M
	if y < 0 {
		goto a
	}
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[92])))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	C = *(*int32)(unsafe.Add(a, uint32(B)+16))
	D = m.Env.PyDict_SetItem(m, b, A, C)
	a = m.M
	if D < 0 {
		goto a
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[93])))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	H = *(*int32)(unsafe.Add(a, uint32(G)+20))
	I = m.Env.PyDict_SetItem(m, b, F, H)
	a = m.M
	if I < 0 {
		goto a
	}
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[94])))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	N = *(*int32)(unsafe.Add(a, uint32(L)+24))
	O = m.Env.PyDict_SetItem(m, b, K, N)
	a = m.M
	if O < 0 {
		goto a
	}
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[95])))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	S = *(*int32)(unsafe.Add(a, uint32(R)+28))
	T = m.Env.PyDict_SetItem(m, b, Q, S)
	a = m.M
	if T < 0 {
		goto a
	}
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[96])))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	X = *(*int32)(unsafe.Add(a, uint32(W)+32))
	Y = m.Env.PyDict_SetItem(m, b, V, X)
	a = m.M
	if Y < 0 {
		goto a
	}
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[97])))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+36))
	ad = m.Env.PyDict_SetItem(m, b, aa, ac)
	a = m.M
	if ad < 0 {
		goto a
	}
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[98])))
	ag = m.G5
	ah = m.Env.PyDict_SetItem(m, b, af, ag)
	a = m.M
	if ah < 0 {
		goto a
	}
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[99])))
	ak = m.G5
	al = m.Env.PyDict_SetItem(m, b, aj, ak)
	a = m.M
	if al < 0 {
		goto a
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[100])))
	ao = m.G5
	ap = m.Env.PyDict_SetItem(m, b, an, ao)
	a = m.M
	if ap < 0 {
		goto a
	}
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[101])))
	as = m.G5
	at = m.Env.PyDict_SetItem(m, b, ar, as)
	a = m.M
	if at < 0 {
		goto a
	}
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[102])))
	aw = m.G5
	ax = m.Env.PyDict_SetItem(m, b, av, aw)
	a = m.M
	if ax < 0 {
		goto a
	}
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[103])))
	aA = m.G5
	aB = m.Env.PyDict_SetItem(m, b, az, aA)
	a = m.M
	if aB < 0 {
		goto a
	}
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[104])))
	aE = m.G5
	aF = m.Env.PyDict_SetItem(m, b, aD, aE)
	a = m.M
	if aF < 0 {
		goto a
	}
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[105])))
	aI = m.G5
	aJ = m.Env.PyDict_SetItem(m, b, aH, aI)
	a = m.M
	if aJ < 0 {
		goto a
	}
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[106])))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+40))
	aO = m.Env.PyDict_SetItem(m, b, aL, aN)
	a = m.M
	if aO < 0 {
		goto a
	}
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[107])))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+44))
	aT = m.Env.PyDict_SetItem(m, b, aQ, aS)
	a = m.M
	if aT < 0 {
		goto a
	}
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[108])))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+48))
	aY = m.Env.PyDict_SetItem(m, b, aV, aX)
	a = m.M
	if aY < 0 {
		goto a
	}
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[109])))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+52))
	a3 = m.Env.PyDict_SetItem(m, b, a0, a2)
	a = m.M
	if a3 < 0 {
		goto a
	}
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[110])))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+56))
	a8 = m.Env.PyDict_SetItem(m, b, a5, a7)
	a = m.M
	if a8 < 0 {
		goto a
	}
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[111])))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+60))
	bd = m.Env.PyDict_SetItem(m, b, ba, bc)
	a = m.M
	if bd < 0 {
		goto a
	}
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[112])))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+64))
	bi = m.Env.PyDict_SetItem(m, b, bf, bh)
	a = m.M
	if bi < 0 {
		goto a
	}
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[113])))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+68))
	bn = m.Env.PyDict_SetItem(m, b, bk, bm)
	a = m.M
	if bn < 0 {
		goto a
	}
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[114])))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	bs = m.Env.PyDict_SetItem(m, b, bp, br)
	a = m.M
	if bs < 0 {
		goto a
	}
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[115])))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+76))
	bx = m.Env.PyDict_SetItem(m, b, bu, bw)
	a = m.M
	if bx < 0 {
		goto a
	}
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[116])))
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+80))
	bC = m.Env.PyDict_SetItem(m, b, bz, bB)
	a = m.M
	if bC < 0 {
		goto a
	}
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[117])))
	bF = m.G5
	bG = m.Env.PyDict_SetItem(m, b, bE, bF)
	a = m.M
	if bG < 0 {
		goto a
	}
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[118])))
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+84))
	bL = m.Env.PyDict_SetItem(m, b, bI, bK)
	a = m.M
	if bL < 0 {
		goto a
	}
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[119])))
	bO = m.G26
	bP = m.Env.PyDict_SetItem(m, b, bN, bO)
	a = m.M
	if bP < 0 {
		goto a
	}
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[120])))
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+88))
	bU = m.Env.PyDict_SetItem(m, b, bR, bT)
	a = m.M
	if bU < 0 {
		goto a
	}
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	return d
b:
	l = m.G1
	Fn5981(m, l+87561, 236, l+1665)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn5974(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, n, e, f, o, p, g, b, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, d, h, i, j, k, l int32
	c = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(n)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f {
		g = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	g = p
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	b = m.Env.X_PyDict_NewPresized(m, int32(31))
	a = m.M
	if b == 0 {
		goto a
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[90])))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	u = m.Env.PyDict_SetItem(m, b, r, t)
	a = m.M
	if u < 0 {
		goto a
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[91])))
	x = m.G5
	y = m.Env.PyDict_SetItem(m, b, w, x)
	a = m.M
	if y < 0 {
		goto a
	}
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[92])))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	C = *(*int32)(unsafe.Add(a, uint32(B)+16))
	D = m.Env.PyDict_SetItem(m, b, A, C)
	a = m.M
	if D < 0 {
		goto a
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[93])))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	H = *(*int32)(unsafe.Add(a, uint32(G)+20))
	I = m.Env.PyDict_SetItem(m, b, F, H)
	a = m.M
	if I < 0 {
		goto a
	}
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[94])))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	N = *(*int32)(unsafe.Add(a, uint32(L)+24))
	O = m.Env.PyDict_SetItem(m, b, K, N)
	a = m.M
	if O < 0 {
		goto a
	}
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[95])))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	S = *(*int32)(unsafe.Add(a, uint32(R)+28))
	T = m.Env.PyDict_SetItem(m, b, Q, S)
	a = m.M
	if T < 0 {
		goto a
	}
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[96])))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	X = *(*int32)(unsafe.Add(a, uint32(W)+32))
	Y = m.Env.PyDict_SetItem(m, b, V, X)
	a = m.M
	if Y < 0 {
		goto a
	}
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[97])))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+36))
	ad = m.Env.PyDict_SetItem(m, b, aa, ac)
	a = m.M
	if ad < 0 {
		goto a
	}
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[98])))
	ag = m.G5
	ah = m.Env.PyDict_SetItem(m, b, af, ag)
	a = m.M
	if ah < 0 {
		goto a
	}
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[99])))
	ak = m.G5
	al = m.Env.PyDict_SetItem(m, b, aj, ak)
	a = m.M
	if al < 0 {
		goto a
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[100])))
	ao = m.G5
	ap = m.Env.PyDict_SetItem(m, b, an, ao)
	a = m.M
	if ap < 0 {
		goto a
	}
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[101])))
	as = m.G5
	at = m.Env.PyDict_SetItem(m, b, ar, as)
	a = m.M
	if at < 0 {
		goto a
	}
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[102])))
	aw = m.G5
	ax = m.Env.PyDict_SetItem(m, b, av, aw)
	a = m.M
	if ax < 0 {
		goto a
	}
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[103])))
	aA = m.G5
	aB = m.Env.PyDict_SetItem(m, b, az, aA)
	a = m.M
	if aB < 0 {
		goto a
	}
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[104])))
	aE = m.G5
	aF = m.Env.PyDict_SetItem(m, b, aD, aE)
	a = m.M
	if aF < 0 {
		goto a
	}
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[105])))
	aI = m.G5
	aJ = m.Env.PyDict_SetItem(m, b, aH, aI)
	a = m.M
	if aJ < 0 {
		goto a
	}
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[106])))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+40))
	aO = m.Env.PyDict_SetItem(m, b, aL, aN)
	a = m.M
	if aO < 0 {
		goto a
	}
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[107])))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+44))
	aT = m.Env.PyDict_SetItem(m, b, aQ, aS)
	a = m.M
	if aT < 0 {
		goto a
	}
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[108])))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+48))
	aY = m.Env.PyDict_SetItem(m, b, aV, aX)
	a = m.M
	if aY < 0 {
		goto a
	}
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[109])))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+52))
	a3 = m.Env.PyDict_SetItem(m, b, a0, a2)
	a = m.M
	if a3 < 0 {
		goto a
	}
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[110])))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+56))
	a8 = m.Env.PyDict_SetItem(m, b, a5, a7)
	a = m.M
	if a8 < 0 {
		goto a
	}
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[111])))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+60))
	bd = m.Env.PyDict_SetItem(m, b, ba, bc)
	a = m.M
	if bd < 0 {
		goto a
	}
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[112])))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+64))
	bi = m.Env.PyDict_SetItem(m, b, bf, bh)
	a = m.M
	if bi < 0 {
		goto a
	}
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[113])))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+68))
	bn = m.Env.PyDict_SetItem(m, b, bk, bm)
	a = m.M
	if bn < 0 {
		goto a
	}
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[114])))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	bs = m.Env.PyDict_SetItem(m, b, bp, br)
	a = m.M
	if bs < 0 {
		goto a
	}
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[115])))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+76))
	bx = m.Env.PyDict_SetItem(m, b, bu, bw)
	a = m.M
	if bx < 0 {
		goto a
	}
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[116])))
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+80))
	bC = m.Env.PyDict_SetItem(m, b, bz, bB)
	a = m.M
	if bC < 0 {
		goto a
	}
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[117])))
	bF = m.G5
	bG = m.Env.PyDict_SetItem(m, b, bE, bF)
	a = m.M
	if bG < 0 {
		goto a
	}
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[118])))
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+84))
	bL = m.Env.PyDict_SetItem(m, b, bI, bK)
	a = m.M
	if bL < 0 {
		goto a
	}
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[119])))
	bO = m.G26
	bP = m.Env.PyDict_SetItem(m, b, bN, bO)
	a = m.M
	if bP < 0 {
		goto a
	}
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[120])))
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+88))
	bU = m.Env.PyDict_SetItem(m, b, bR, bT)
	a = m.M
	if bU < 0 {
		goto a
	}
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	return d
b:
	l = m.G1
	Fn5981(m, l+87561, 414, l+1665)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn5976(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, o, e, f, p, q, g, b, r, s, t, u, v, w, x, y int32
	var z, h, A, B, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, d, i, j, k int32
	var l, n int32
	c = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if c == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(o)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f {
		g = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f + 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	g = q
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	b = m.Env.X_PyDict_NewPresized(m, int32(32))
	a = m.M
	if b == 0 {
		goto a
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[90])))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	v = m.Env.PyDict_SetItem(m, b, s, u)
	a = m.M
	if v < 0 {
		goto a
	}
	w = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[91])))
	y = m.G5
	z = m.Env.PyDict_SetItem(m, b, x, y)
	a = m.M
	if z < 0 {
		goto a
	}
	h = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[121])))
	B = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[122])))
	C = m.Env.PyDict_SetItem(m, b, A, B)
	a = m.M
	if C < 0 {
		goto a
	}
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[92])))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	G = *(*int32)(unsafe.Add(a, uint32(F)+16))
	H = m.Env.PyDict_SetItem(m, b, E, G)
	a = m.M
	if H < 0 {
		goto a
	}
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[93])))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	L = *(*int32)(unsafe.Add(a, uint32(K)+20))
	N = m.Env.PyDict_SetItem(m, b, J, L)
	a = m.M
	if N < 0 {
		goto a
	}
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[94])))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	S = m.Env.PyDict_SetItem(m, b, P, R)
	a = m.M
	if S < 0 {
		goto a
	}
	T = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[95])))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	W = *(*int32)(unsafe.Add(a, uint32(V)+28))
	X = m.Env.PyDict_SetItem(m, b, U, W)
	a = m.M
	if X < 0 {
		goto a
	}
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[96])))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	ac = m.Env.PyDict_SetItem(m, b, Z, ab)
	a = m.M
	if ac < 0 {
		goto a
	}
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[97])))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+36))
	ah = m.Env.PyDict_SetItem(m, b, ae, ag)
	a = m.M
	if ah < 0 {
		goto a
	}
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[98])))
	ak = m.G5
	al = m.Env.PyDict_SetItem(m, b, aj, ak)
	a = m.M
	if al < 0 {
		goto a
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[99])))
	ao = m.G5
	ap = m.Env.PyDict_SetItem(m, b, an, ao)
	a = m.M
	if ap < 0 {
		goto a
	}
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[100])))
	as = m.G5
	at = m.Env.PyDict_SetItem(m, b, ar, as)
	a = m.M
	if at < 0 {
		goto a
	}
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[101])))
	aw = m.G5
	ax = m.Env.PyDict_SetItem(m, b, av, aw)
	a = m.M
	if ax < 0 {
		goto a
	}
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[102])))
	aA = m.G5
	aB = m.Env.PyDict_SetItem(m, b, az, aA)
	a = m.M
	if aB < 0 {
		goto a
	}
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[103])))
	aE = m.G5
	aF = m.Env.PyDict_SetItem(m, b, aD, aE)
	a = m.M
	if aF < 0 {
		goto a
	}
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[104])))
	aI = m.G5
	aJ = m.Env.PyDict_SetItem(m, b, aH, aI)
	a = m.M
	if aJ < 0 {
		goto a
	}
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[105])))
	aM = m.G5
	aN = m.Env.PyDict_SetItem(m, b, aL, aM)
	a = m.M
	if aN < 0 {
		goto a
	}
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[106])))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+40))
	aS = m.Env.PyDict_SetItem(m, b, aP, aR)
	a = m.M
	if aS < 0 {
		goto a
	}
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[107])))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+44))
	aX = m.Env.PyDict_SetItem(m, b, aU, aW)
	a = m.M
	if aX < 0 {
		goto a
	}
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[108])))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+48))
	a2 = m.Env.PyDict_SetItem(m, b, aZ, a1)
	a = m.M
	if a2 < 0 {
		goto a
	}
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[109])))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+52))
	a7 = m.Env.PyDict_SetItem(m, b, a4, a6)
	a = m.M
	if a7 < 0 {
		goto a
	}
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[110])))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+56))
	bc = m.Env.PyDict_SetItem(m, b, a9, bb)
	a = m.M
	if bc < 0 {
		goto a
	}
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[111])))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+60))
	bh = m.Env.PyDict_SetItem(m, b, be, bg)
	a = m.M
	if bh < 0 {
		goto a
	}
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[112])))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+64))
	bm = m.Env.PyDict_SetItem(m, b, bj, bl)
	a = m.M
	if bm < 0 {
		goto a
	}
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[113])))
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+68))
	br = m.Env.PyDict_SetItem(m, b, bo, bq)
	a = m.M
	if br < 0 {
		goto a
	}
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[114])))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	bw = m.Env.PyDict_SetItem(m, b, bt, bv)
	a = m.M
	if bw < 0 {
		goto a
	}
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[115])))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+76))
	bB = m.Env.PyDict_SetItem(m, b, by, bA)
	a = m.M
	if bB < 0 {
		goto a
	}
	bC = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[116])))
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+80))
	bG = m.Env.PyDict_SetItem(m, b, bD, bF)
	a = m.M
	if bG < 0 {
		goto a
	}
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[117])))
	bJ = m.G5
	bK = m.Env.PyDict_SetItem(m, b, bI, bJ)
	a = m.M
	if bK < 0 {
		goto a
	}
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[118])))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+84))
	bP = m.Env.PyDict_SetItem(m, b, bM, bO)
	a = m.M
	if bP < 0 {
		goto a
	}
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[119])))
	bS = m.G26
	bT = m.Env.PyDict_SetItem(m, b, bR, bS)
	a = m.M
	if bT < 0 {
		goto a
	}
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[120])))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+88))
	bY = m.Env.PyDict_SetItem(m, b, bV, bX)
	a = m.M
	if bY < 0 {
		goto a
	}
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	return d
b:
	n = m.G1
	Fn5981(m, n+87561, 616, n+1665)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		goto b
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn5977(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, o, e, f, p, q, g, b, r, s, t, u, v, w, x, y int32
	var z, h, A, B, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, d, i, j, k int32
	var l, n int32
	c = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if c == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(o)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f {
		g = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f + 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	g = q
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	b = m.Env.X_PyDict_NewPresized(m, int32(32))
	a = m.M
	if b == 0 {
		goto a
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[90])))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	v = m.Env.PyDict_SetItem(m, b, s, u)
	a = m.M
	if v < 0 {
		goto a
	}
	w = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[91])))
	y = m.G5
	z = m.Env.PyDict_SetItem(m, b, x, y)
	a = m.M
	if z < 0 {
		goto a
	}
	h = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[121])))
	B = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[123])))
	C = m.Env.PyDict_SetItem(m, b, A, B)
	a = m.M
	if C < 0 {
		goto a
	}
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[92])))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	G = *(*int32)(unsafe.Add(a, uint32(F)+16))
	H = m.Env.PyDict_SetItem(m, b, E, G)
	a = m.M
	if H < 0 {
		goto a
	}
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[93])))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	L = *(*int32)(unsafe.Add(a, uint32(K)+20))
	N = m.Env.PyDict_SetItem(m, b, J, L)
	a = m.M
	if N < 0 {
		goto a
	}
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[94])))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	S = m.Env.PyDict_SetItem(m, b, P, R)
	a = m.M
	if S < 0 {
		goto a
	}
	T = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[95])))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	W = *(*int32)(unsafe.Add(a, uint32(V)+28))
	X = m.Env.PyDict_SetItem(m, b, U, W)
	a = m.M
	if X < 0 {
		goto a
	}
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[96])))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	ac = m.Env.PyDict_SetItem(m, b, Z, ab)
	a = m.M
	if ac < 0 {
		goto a
	}
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[97])))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+36))
	ah = m.Env.PyDict_SetItem(m, b, ae, ag)
	a = m.M
	if ah < 0 {
		goto a
	}
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[98])))
	ak = m.G5
	al = m.Env.PyDict_SetItem(m, b, aj, ak)
	a = m.M
	if al < 0 {
		goto a
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[99])))
	ao = m.G5
	ap = m.Env.PyDict_SetItem(m, b, an, ao)
	a = m.M
	if ap < 0 {
		goto a
	}
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[100])))
	as = m.G5
	at = m.Env.PyDict_SetItem(m, b, ar, as)
	a = m.M
	if at < 0 {
		goto a
	}
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[101])))
	aw = m.G5
	ax = m.Env.PyDict_SetItem(m, b, av, aw)
	a = m.M
	if ax < 0 {
		goto a
	}
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[102])))
	aA = m.G5
	aB = m.Env.PyDict_SetItem(m, b, az, aA)
	a = m.M
	if aB < 0 {
		goto a
	}
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[103])))
	aE = m.G5
	aF = m.Env.PyDict_SetItem(m, b, aD, aE)
	a = m.M
	if aF < 0 {
		goto a
	}
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[104])))
	aI = m.G5
	aJ = m.Env.PyDict_SetItem(m, b, aH, aI)
	a = m.M
	if aJ < 0 {
		goto a
	}
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[105])))
	aM = m.G5
	aN = m.Env.PyDict_SetItem(m, b, aL, aM)
	a = m.M
	if aN < 0 {
		goto a
	}
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[106])))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+40))
	aS = m.Env.PyDict_SetItem(m, b, aP, aR)
	a = m.M
	if aS < 0 {
		goto a
	}
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[107])))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+44))
	aX = m.Env.PyDict_SetItem(m, b, aU, aW)
	a = m.M
	if aX < 0 {
		goto a
	}
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[108])))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+48))
	a2 = m.Env.PyDict_SetItem(m, b, aZ, a1)
	a = m.M
	if a2 < 0 {
		goto a
	}
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[109])))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+52))
	a7 = m.Env.PyDict_SetItem(m, b, a4, a6)
	a = m.M
	if a7 < 0 {
		goto a
	}
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[110])))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+56))
	bc = m.Env.PyDict_SetItem(m, b, a9, bb)
	a = m.M
	if bc < 0 {
		goto a
	}
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[111])))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+60))
	bh = m.Env.PyDict_SetItem(m, b, be, bg)
	a = m.M
	if bh < 0 {
		goto a
	}
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[112])))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+64))
	bm = m.Env.PyDict_SetItem(m, b, bj, bl)
	a = m.M
	if bm < 0 {
		goto a
	}
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[113])))
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+68))
	br = m.Env.PyDict_SetItem(m, b, bo, bq)
	a = m.M
	if br < 0 {
		goto a
	}
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[114])))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	bw = m.Env.PyDict_SetItem(m, b, bt, bv)
	a = m.M
	if bw < 0 {
		goto a
	}
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[115])))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+76))
	bB = m.Env.PyDict_SetItem(m, b, by, bA)
	a = m.M
	if bB < 0 {
		goto a
	}
	bC = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[116])))
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+80))
	bG = m.Env.PyDict_SetItem(m, b, bD, bF)
	a = m.M
	if bG < 0 {
		goto a
	}
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[117])))
	bJ = m.G5
	bK = m.Env.PyDict_SetItem(m, b, bI, bJ)
	a = m.M
	if bK < 0 {
		goto a
	}
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[118])))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+84))
	bP = m.Env.PyDict_SetItem(m, b, bM, bO)
	a = m.M
	if bP < 0 {
		goto a
	}
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[119])))
	bS = m.G26
	bT = m.Env.PyDict_SetItem(m, b, bR, bS)
	a = m.M
	if bT < 0 {
		goto a
	}
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[120])))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+88))
	bY = m.Env.PyDict_SetItem(m, b, bV, bX)
	a = m.M
	if bY < 0 {
		goto a
	}
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	return d
b:
	n = m.G1
	Fn5981(m, n+87561, 704, n+1665)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		goto b
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn6465(m *base.Module, l0 int32) {
	a := m.M
	var ao, ap, aq, ar, as, at, au, b, x, y, c, z, A, d, B, C int32
	var e, D, E, f, F, G, g, H, I, h, J, K, i, L, N, j int32
	var O, P, k, Q, R, l, S, T, n, U, V, o, W, X, p, Y int32
	var Z, q, aa, ab, r, ac, ad, s, ae, af, t, ag, ah, u, ai, aj int32
	var v, ak, al, av, am, w, aw, an, ax int32
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+196))
	if ap == 0 {
		goto a
	}
	aq = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if aq != 0 {
		goto a
	}
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+24))
	if at != ar+3434 {
		goto a
	}
	au = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if au != 0 {
		goto v
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto d
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto e
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto g
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		goto h
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if i == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		goto i
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		goto j
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if k == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Q {
		goto k
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	if R != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		goto l
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		goto m
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if o == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if p == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if q == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if r == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ac {
		goto q
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ad
	if ad != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if s == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ae {
		goto r
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = af
	if af != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if t == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ag {
		goto s
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ah
	if ah != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if u == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ai {
		goto t
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aj
	if aj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if v == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ak {
		goto u
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = al
	if al != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	av = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[124])))
	if 7 < w {
		goto w
	}
	aw = *(*int32)(unsafe.Add(a, uint32(am)+16))
	if aw != 88 {
		goto w
	}
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[124]))) = w + 1
	*(*int32)(unsafe.Add(a, uint32(an+958836+w<<2)+uint32(_consts[125]))) = l0
	return
v:
	return
w:
	ax = *(*int32)(unsafe.Add(a, uint32(am)+160))
	m.T0[ax].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto v
}
func Fn6717(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, c, x, e, y, i, z, A, B, C, j, f, D, k, E, F int32
	var b, l, n, G, H, I, o, p, g, q, r, s, d, J, t, u int32
	var h, v int32
	var K int64
	w = m.G0
	c = w - 16
	m.G0 = c
	x = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if x != 0 {
		v = 0
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = m.G5
	if l2 == y {
		goto e
	}
	i = 249
	if l2 == 0 {
		d = i
		goto a
	}
	z = m.G1
	A = m.G16
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	m.Env.PyErr_SetString(m, B, z+68036)
	a = m.M
	d = i
a:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if J != 0 {
		goto f
	}
	h = 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6268(m, l0)
	a = m.M
	v = h
d:
	m.G0 = c + 16
	return v
e:
	C = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[126])))
	f = *(*int32)(unsafe.Add(a, uint32(e)+16))
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k = *(*int32)(unsafe.Add(a, uint32(D)+72))
	if k == 0 {
		goto g
	}
	E = m.T0[k].(func(*base.Module, int32, int32) int32)(m, f, j)
	a = m.M
	b = E
h:
	l = 255
	if b == 0 {
		d = l
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 1
i:
	K = *(*int64)(unsafe.Add(a, uint32(e)+8))
	G = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = K
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	o = m.Env.PyObject_VectorcallMethod(m, I, c, int32(-2147483644), int32(0))
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		goto b
	}
	g = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		r = g
		goto j
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto b
	}
	r = q
j:
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	if o != 0 {
		h = o
		goto c
	}
	d = l
	goto a
g:
	F = m.Env.PyObject_GetAttr(m, f, j)
	a = m.M
	b = F
	goto h
f:
	t = 0
	Fn6696(m, t)
	a = m.M
	u = m.G1
	Fn6255(m, u+82275, d, u+2714)
	a = m.M
	h = t
	goto c
}
func Fn6820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var am, b, F, an, j, G, u, H, v, I, w, ao, ap, x, J, y int32
	var K, k, aq, ar, as, z, at, au, L, A, B, N, av, O, P, C int32
	var f, g, aw, ax, ay, az, Q, aA, R, D, l, aB, S, aC, aD, c int32
	var n, aE, T, aF, U, aG, aH, d, V, W, E, X, Y, Z, aa, ab int32
	var ac, o, p, ad, ae, e, q, af, ag, h, r, aI, aJ, aK, s, ah int32
	var ai, t, aj, ak, al, i int32
	var aL int64
	_, _ = as, aK
	am = m.G0
	b = am - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	aL = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aL
	if l3 == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto h
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto i
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 39986
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 29262
	aq = m.G16
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, k+106450, b)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aj {
		goto f
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ak
	if ak != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	al = m.G1
	Fn6255(m, al+39948, 1530, al+2714)
	a = m.M
	i = 0
d:
	m.G0 = b + 80
	return i
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ah {
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ai
	if ai != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 39986
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 29262
	aI = m.G16
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, r+106450, b+32)
	a = m.M
	goto b
r:
	h = f + 2
	goto a
s:
	h = f + 3
	goto a
e:
	aA = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[130])))
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if S == 0 {
		goto t
	}
	aC = m.T0[S].(func(*base.Module, int32, int32) int32)(m, l, R)
	a = m.M
	c = aC
u:
	n = 0
	if c == n {
		E = n
		goto j
	}
	aE = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[131])))
	aF = *(*int32)(unsafe.Add(a, uint32(D)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if U == 0 {
		goto v
	}
	aG = m.T0[U].(func(*base.Module, int32, int32) int32)(m, D, T)
	a = m.M
	d = aG
w:
	V = 0
	if d == V {
		E = V
		goto j
	}
	W = Fn6818(m, c, d, 0)
	a = m.M
	if W != 0 {
		goto x
	}
	E = d
j:
	Fn6160(m, c)
	a = m.M
	Fn6160(m, E)
	a = m.M
	X = m.G1
	Fn6255(m, X+39948, 1531, X+2714)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Y != 0 {
		o = n
		p = Y
		goto k
	}
	e = n
g:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		i = e
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < af {
		i = e
		goto d
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ag
	if ag != 0 {
		i = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	i = e
	goto d
l:
	L = (2 - l2) & 3
	if L == 0 {
		C = l2
		goto y
	}
	A = l2
	B = b + 72 + l2<<2
	N = L
z:
	av = *(*int32)(unsafe.Add(a, uint32(B)))
	if av == 0 {
		h = A
		goto a
	}
	O = A + 1
	P = N + -1
	if P != 0 {
		A = O
		B = B + 4
		N = P
		goto z
	}
	C = O
y:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = C
	g = b + 72 + C<<2
A:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if aw == 0 {
		h = f
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if ax != 0 {
		goto B
	}
	h = f + 1
	goto a
o:
	z = 0
	at = m.G1
	au = Fn6687(m, l3, G, b+56, z, b+72, l2, j, at+39986, z)
	a = m.M
	if au < z {
		goto b
	}
	goto l
h:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
i:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = 0
	ao = m.G1
	ap = Fn6687(m, l3, G, b+56, w, b+72, l2, j, ao+39986, w)
	a = m.M
	if ap < w {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto l
p:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto i
B:
	ay = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if ay == 0 {
		goto r
	}
	az = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if az == 0 {
		goto s
	}
	Q = f + 4
	if Q != 2 {
		f = Q
		g = g + 16
		goto A
	}
	goto e
t:
	aD = m.Env.PyObject_GetAttr(m, l, R)
	a = m.M
	c = aD
	goto u
k:
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ad {
		e = o
		goto g
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ae
	if ae != 0 {
		e = o
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	e = o
	goto g
x:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto m
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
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
	o = W
	p = l
	goto k
v:
	aH = m.Env.PyObject_GetAttr(m, D, T)
	a = m.M
	d = aH
	goto w
}
func Fn6838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, ai, b, aj, t, u, A, v, ak, al, g, n, am, an, ao, o int32
	var B, c, ap, C, aq, D, ar, p, as, at, au, E, F, av, h, G int32
	var H, aw, ax, q, ay, I, az, aA, d, J, aB, K, aC, L, aD, aE int32
	var i, N, O, P, Q, aF, aG, r, aH, s, aI, aJ, e, R, aK, S int32
	var aL, T, aM, aN, k, U, V, aO, aP, w, aQ, W, aR, aS, x, l int32
	var X, Y, Z, aa, ab, ac, ad, ae, j, f, af, ag, ah, y int32
	var aT int64
	_, _ = ao, au
	z = 0
	ai = m.G0
	b = ai - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	aj = m.G1
	aT = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	if l3 == z {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto a
	}
	if t == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 62192
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 107070
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, p+106450, b)
	a = m.M
a:
	ah = m.G1
	Fn6255(m, ah+62163, 1758, ah+2714)
	a = m.M
	y = 0
g:
	m.G0 = b + 80
	return y
h:
	if h != 0 {
		goto o
	}
	l = 1760
c:
	X = 0
	Y = l
p:
	Z = 0
	aa = X
	ab = Y
q:
	Fn6160(m, Z)
	a = m.M
	Fn6160(m, aa)
	a = m.M
	ac = m.G1
	Fn6255(m, ac+62163, ab, ac+2714)
	a = m.M
	ad = 0
	ae = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ae == ad {
		y = 0
		goto g
	}
	j = ad
	f = ae
b:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto i
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	y = j
	goto g
r:
	av = m.Env.PyObject_GetAttr(m, c, C)
	a = m.M
	h = av
	goto h
s:
	if g == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
d:
	ap = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[133])))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	if D == 0 {
		goto r
	}
	ar = m.T0[D].(func(*base.Module, int32, int32) int32)(m, c, C)
	a = m.M
	h = ar
	goto h
e:
	if l2 != 1 {
		goto n
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = B + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	c = o
	goto d
f:
	v = 0
	ak = m.G1
	al = Fn6687(m, l3, l1+l2<<2, b+64, v, b+76, l2, t, ak+62192, v)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if al < v {
		goto s
	}
	if l2 != 0 {
		c = g
		goto d
	}
	if g != 0 {
		c = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 62192
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 107070
	am = m.G16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, n+106450, b+32)
	a = m.M
	goto a
m:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < A {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = A + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto f
o:
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto j
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	aw = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	if h == aw {
		goto v
	}
	ay = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[133])))
	if q == 0 {
		goto w
	}
	az = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, I)
	a = m.M
	d = az
x:
	J = 1761
	if d == 0 {
		l = J
		goto c
	}
	aB = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[135])))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	if L == 0 {
		goto y
	}
	aD = m.T0[L].(func(*base.Module, int32, int32) int32)(m, d, K)
	a = m.M
	i = aD
z:
	if i != 0 {
		goto A
	}
	Z = d
	aa = 0
	ab = J
	goto q
v:
	aQ = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[134])))
	if q == 0 {
		goto B
	}
	aR = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, W)
	a = m.M
	x = aR
C:
	if x != 0 {
		j = x
		f = c
		goto b
	}
	l = 1764
	goto c
w:
	aA = m.Env.PyObject_GetAttr(m, c, I)
	a = m.M
	d = aA
	goto x
y:
	aE = m.Env.PyObject_GetAttr(m, d, K)
	a = m.M
	i = aE
	goto z
A:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto k
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		goto l
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	aF = m.G5
	aG = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[133])))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(aH)+72))
	if i == aF {
		goto D
	}
	if s == 0 {
		goto E
	}
	aI = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c, r)
	a = m.M
	e = aI
F:
	R = 1762
	if e == 0 {
		l = R
		goto c
	}
	aK = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[135])))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	if T == 0 {
		goto G
	}
	aM = m.T0[T].(func(*base.Module, int32, int32) int32)(m, e, S)
	a = m.M
	k = aM
H:
	if k == 0 {
		X = e
		Y = R
		goto p
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		j = k
		f = c
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		j = k
		f = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = k
	f = c
	goto b
D:
	if s == 0 {
		goto I
	}
	aO = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c, r)
	a = m.M
	w = aO
J:
	if w != 0 {
		j = w
		f = c
		goto b
	}
	l = 1763
	goto c
E:
	aJ = m.Env.PyObject_GetAttr(m, c, r)
	a = m.M
	e = aJ
	goto F
G:
	aN = m.Env.PyObject_GetAttr(m, e, S)
	a = m.M
	k = aN
	goto H
I:
	aP = m.Env.PyObject_GetAttr(m, c, r)
	a = m.M
	w = aP
	goto J
B:
	aS = m.Env.PyObject_GetAttr(m, c, W)
	a = m.M
	x = aS
	goto C
}
func Fn6890(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, al, b, am, s, t, B, u, an, ao, f, o, ap, aq, ar, p int32
	var C, d, as, at, au, D, av, E, aw, q, ax, ay, az, F, G, aA int32
	var g, H, I, J, aB, aC, aD, v, K, aE, w, aF, j, L, N, aG int32
	var aH, aI, O, c, aJ, P, aK, Q, aL, aM, h, aN, aO, x, y, R int32
	var S, T, U, i, k, V, W, X, Y, Z, aa, ab, ac, ad, ae, z int32
	var af, ag, e, ah, l, r, ai, aj, ak, n int32
	var aP int64
	_, _ = ar, az
	A = 0
	al = m.G0
	b = al - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	am = m.G1
	aP = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aP
	if l3 == A {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto b
	}
	if s == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 408
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 107070
	ax = m.G16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, q+106450, b)
	a = m.M
b:
	ak = m.G1
	Fn6255(m, ak+371, 2304, ak+2714)
	a = m.M
	n = 0
c:
	m.G0 = b + 64
	return n
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if r == 0 {
		n = l
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ai {
		n = l
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aj
	if aj != 0 {
		n = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	n = l
	goto c
a:
	ah = m.G1
	Fn6255(m, ah+371, e, ah+2714)
	a = m.M
	l = 0
	goto h
i:
	K = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[137])))
	w = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[138])))
	aF = *(*int32)(unsafe.Add(a, uint32(w)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aE, w, aF)
	a = m.M
	if j == 0 {
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < L {
		c = j
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = L + 1
	c = j
j:
	aJ = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[139])))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aK)+72))
	if Q == 0 {
		goto t
	}
	aL = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, d, P)
	a = m.M
	h = aL
u:
	if h == 0 {
		goto v
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = m.G32
	if aN == aO {
		goto w
	}
	i = 0
	k = c
	V = b + 60
	W = -2147483647
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	X = 0
	Y = Fn6235(m, k, V, W, X)
	a = m.M
	if i == X {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Z {
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	if aa != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
d:
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto k
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ad {
		goto l
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	if ae != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	if Y != 0 {
		l = Y
		goto h
	}
	e = 2306
	goto a
m:
	H = 2305
	if g == 0 {
		e = H
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto n
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	aB = m.G5
	if g != aB {
		goto i
	}
	aC = m.G12
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	v = 0
	Fn6291(m, aD, v, v, v)
	a = m.M
	e = H
	goto a
y:
	aA = m.Env.PyObject_GetAttr(m, d, D)
	a = m.M
	g = aA
	goto m
z:
	if f == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
e:
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[136])))
	if at == 0 {
		goto i
	}
	au = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[139])))
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = *(*int32)(unsafe.Add(a, uint32(av)+72))
	if E == 0 {
		goto y
	}
	aw = m.T0[E].(func(*base.Module, int32, int32) int32)(m, d, D)
	a = m.M
	g = aw
	goto m
f:
	if l2 != 1 {
		goto r
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	d = p
	goto e
g:
	u = 0
	an = m.G1
	ao = Fn6687(m, l3, l1+l2<<2, b+56, u, b+52, l2, s, an+408, u)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ao < u {
		goto z
	}
	if l2 != 0 {
		d = f
		goto e
	}
	if f != 0 {
		d = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 408
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 107070
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, o+106450, b+32)
	a = m.M
	goto b
q:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < B {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = B + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	goto g
s:
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto o
	}
	aG = m.G20
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_GivenExceptionMatches(m, N, aH)
	a = m.M
	if aI != 0 {
		goto C
	}
	e = 2306
	goto a
o:
	O = Fn6258(m, w)
	a = m.M
	if O != 0 {
		c = O
		goto j
	}
	e = 2306
	goto a
C:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
t:
	aM = m.Env.PyObject_GetAttr(m, d, P)
	a = m.M
	h = aM
	goto u
v:
	z = 2306
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		e = z
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		e = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = z
	goto a
w:
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < R {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = R + 1
D:
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < S {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = S + 1
E:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto p
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	i = y
	k = x
	V = b + 56
	W = 2
	goto x
}
func Fn6913(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, b, z, ag, k, A, q, B, r, C, s, ah, ai, t, D, u int32
	var E, l, aj, ak, al, v, am, an, F, w, x, G, ao, H, I, y int32
	var d, e, ap, aq, ar, as, J, c, K, g, at, L, au, N, av, aw int32
	var f, ax, ay, O, P, Q, R, S, T, U, V, h, W, X, Y, Z int32
	var i, n, az, aA, aB, o, aa, ab, p, ac, ad, ae, j int32
	var aC int64
	_, _ = al, aB
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	z = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	aC = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	if l3 == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto h
	}
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto i
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 27500
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29262
	aj = m.G16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, l+106450, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if p == 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto g
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	ae = m.G1
	Fn6255(m, ae+27436, 2442, ae+2714)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if o == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 27500
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 29262
	az = m.G16
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, n+106450, b+32)
	a = m.M
	goto b
q:
	i = d + 2
	goto a
r:
	i = d + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
s:
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	at = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[131])))
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(au)+72))
	if N == 0 {
		goto t
	}
	av = m.T0[N].(func(*base.Module, int32, int32) int32)(m, c, L)
	a = m.M
	f = av
u:
	if f == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	O = m.Env.PyObject_VectorcallMethod(m, ay, b+64, int32(-2147483645), int32(0))
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto j
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if O == 0 {
		goto f
	}
	h = O
w:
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
	if g == 0 {
		j = h
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		j = h
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = h
	goto d
m:
	F = (2 - l2) & 3
	if F == 0 {
		y = l2
		goto x
	}
	w = l2
	x = b + 56 + l2<<2
	G = F
y:
	ao = *(*int32)(unsafe.Add(a, uint32(x)))
	if ao == 0 {
		i = w
		goto a
	}
	H = w + 1
	I = G + -1
	if I != 0 {
		w = H
		x = x + 4
		G = I
		goto y
	}
	y = H
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = y
	e = b + 56 + y<<2
z:
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if ap == 0 {
		i = d
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aq != 0 {
		goto A
	}
	i = d + 1
	goto a
n:
	v = 0
	am = m.G1
	an = Fn6687(m, l3, A, b+64, v, b+56, l2, k, am+27500, v)
	a = m.M
	if an < v {
		goto b
	}
	goto m
h:
	if l2 != 2 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto e
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	s = 0
	ah = m.G1
	ai = Fn6687(m, l3, A, b+64, s, b+56, l2, k, ah+27500, s)
	a = m.M
	if ai < s {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto m
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	goto i
A:
	ar = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ar == 0 {
		goto q
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if as == 0 {
		goto r
	}
	J = d + 4
	if J != 2 {
		d = J
		e = e + 16
		goto z
	}
	goto e
t:
	aw = m.Env.PyObject_GetAttr(m, c, L)
	a = m.M
	f = aw
	goto u
f:
	V = m.G1
	Fn6255(m, V+27436, 2443, V+2714)
	a = m.M
	h = 0
	goto w
v:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto f
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
}
func Fn6956(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, Y, b, Z, q, r, v, s, aa, ab, e, k, ac, ad, ae, l int32
	var w, c, i, d, x, af, ag, ah, n, ai, aj, ak, y, z, A, B int32
	var C, al, am, an, D, E, ao, ap, aq, F, G, ar, as, at, H, I int32
	var au, av, aw, ax, f, J, ay, az, o, K, L, N, O, P, Q, R int32
	var S, g, T, U, j, V, aA, t, p, W, X, h int32
	var aB int64
	_, _, _, _, _, _, _ = ae, ah, ak, an, aq, at, aw
	u = 0
	Y = m.G0
	b = Y - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = u
	Z = m.G1
	aB = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aB
	if l3 == u {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto a
	}
	if q == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n + 38350
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n + 107070
	ai = m.G16
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, n+106450, b+80)
	a = m.M
a:
	X = m.G1
	Fn6255(m, X+38268, 3389, X+2714)
	a = m.M
	h = 0
b:
	m.G0 = b + 176
	return h
h:
	if 1073741823 < t {
		h = p
		goto b
	}
	W = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		h = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = p
	goto b
c:
	V = m.G1
	Fn6255(m, V+38268, j, V+2714)
	a = m.M
	if c != 0 {
		goto n
	}
	h = 0
	goto b
o:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = A + 1
p:
	B = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if B != 0 {
		goto q
	}
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C + 56828
	al = m.G17
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, C+67446, b+16)
	a = m.M
	g = 3391
d:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		j = g
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		j = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = g
	goto c
r:
	if e == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	d = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if d != 0 {
		goto o
	}
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 59187
	af = m.G17
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, x+67446, b)
	a = m.M
	j = 3390
	goto c
f:
	if l2 != 1 {
		goto m
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		c = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
	c = l
	goto e
g:
	s = 0
	aa = m.G1
	ab = Fn6687(m, l3, l1+l2<<2, b+144, s, b+140, l2, q, aa+38350, s)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ab < s {
		goto r
	}
	if l2 != 0 {
		c = e
		goto e
	}
	if e != 0 {
		c = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k + 38350
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = k + 107070
	ac = m.G16
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, k+106450, b+112)
	a = m.M
	goto a
l:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < v {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = v + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = r
	goto g
q:
	D = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if D == 0 {
		E = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 27833
		ao = m.G17
		ap = *(*int32)(unsafe.Add(a, uint32(ao)))
		aq = m.Env.PyErr_Format(m, ap, E+67446, b+32)
		a = m.M
		g = 3393
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if F == 0 {
		G = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = G + 69944
		ar = m.G17
		as = *(*int32)(unsafe.Add(a, uint32(ar)))
		at = m.Env.PyErr_Format(m, as, G+67446, b+48)
		a = m.M
		g = 3394
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if H == 0 {
		I = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = I + 80826
		au = m.G17
		av = *(*int32)(unsafe.Add(a, uint32(au)))
		aw = m.Env.PyErr_Format(m, av, I+67446, b+64)
		a = m.M
		g = 3395
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d
	ax = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[144])))
	if f == 0 {
		goto t
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = J + 1
u:
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[145])))
	o = m.Env.PyObject_VectorcallMethod(m, az, b+144, int32(-2147483645), f)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto i
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if o != 0 {
		goto v
	}
	j = 3390
	goto c
t:
	g = 3390
	goto d
v:
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(R <= 1073741823) {
		h = c
		goto b
	}
	S = R + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	t = S
	p = c
	goto h
n:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	t = aA
	p = 0
	goto h
}
func Fn8752(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, ar, b, d, as, at, D, au, av, aw, E, F, ax, ay, az, o int32
	var aA, G, H, I, aB, c, w, k, J, aC, aD, aE, K, aF, aG, aH int32
	var aI, x, p, L, N, aJ, aK, O, aL, aM, aN, e, P, aO, aP, h int32
	var y, Q, R, S, aQ, aR, aS, aT, aU, aV, aW, aX, T, U, aY, g int32
	var V, W, X, Y, Z, l, aZ, aa, ab, z, a0, ac, a1, a2, n, a3 int32
	var ad, ae, af, ag, ah, q, ai, aj, a4, a5, a6, a7, a8, r, i, j int32
	var s, t, ak, al, f, u, am, an, A, a9, ao, v, B int32
	var ba, bb, ap, aq int64
	var bc float64
	_, _, _ = az, aN, a8
	C = 0
	ar = m.G0
	b = ar - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	as = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch as {
	case 0:
		goto s
	case 1:
		goto t
	default:
		B = C
	}
j:
	m.G0 = b + 48
	return B
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8590(m, l0)
	a = m.M
	B = v
	goto j
a:
	u = *(*int32)(unsafe.Add(a, uint32(b)+44))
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
	A = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a9 == A {
		v = A
		goto d
	}
	ao = m.G1
	Fn8757(m)
	a = m.M
	Fn8579(m, ao+37198, f, ao+1614)
	a = m.M
	v = A
	goto d
k:
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ak {
		f = s
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = al
	if al != 0 {
		f = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	f = s
	goto a
b:
	if j == 0 {
		f = i
		goto a
	}
	s = i
	t = j
	goto k
e:
	i = 564
	j = r
	goto b
l:
	k = m.T0[w].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	if k != 0 {
		goto u
	}
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto m
	}
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = Fn8586(m, J, aD)
	a = m.M
	if aE != 0 {
		goto v
	}
	i = 565
	j = c
	goto b
t:
	H = *(*int32)(unsafe.Add(a, uint32(d)+20))
	I = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = I
	if l2 == I {
		r = H
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+24))
	c = H
	w = aB
	goto l
s:
	at = m.G5
	if l2 == at {
		goto w
	}
	D = 564
	if l2 == 0 {
		f = D
		goto a
	}
	au = m.G1
	av = m.G16
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	m.Env.PyErr_SetString(m, aw, au+38840)
	a = m.M
	f = D
	goto a
w:
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if E == 0 {
		F = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = F + 98260
		ax = m.G43
		ay = *(*int32)(unsafe.Add(a, uint32(ax)))
		az = m.Env.PyErr_Format(m, ay, F+10711, b)
		a = m.M
		f = 565
		goto a
	}
	o = m.Env.PyObject_GetIter(m, E)
	a = m.M
	if o == 0 {
		f = 565
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	G = *(*int32)(unsafe.Add(a, uint32(aA)+112))
	if G != 0 {
		c = o
		w = G
		goto l
	}
	s = 565
	t = o
	goto k
n:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	z = *(*int32)(unsafe.Add(a, uint32(ab)+56))
	if z == 0 {
		goto o
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if a0 == 0 {
		goto o
	}
	ac = 564
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a2 = m.G5
	n = m.Env.PySlice_New(m, a1, l, a2)
	a = m.M
	if n == 0 {
		i = ac
		j = c
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ad = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, aa, n)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto p
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	if ad == 0 {
		i = ac
		j = c
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = w
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	B = ad
	goto j
m:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto r
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		v = X
		goto d
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	v = Z
	goto d
v:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
u:
	K = m.G5
	if k == K {
		x = K
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aG = m.G27
	if aF == aG {
		x = k
		goto h
	}
	aH = Fn8747(m, b+44)
	a = m.M
	if 0 <= aH {
		goto x
	}
	i = 565
	j = c
	goto b
h:
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = x
	if p == 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < L {
		goto i
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = N
	if N != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if aK != 0 {
		goto y
	}
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O + 9141
	aL = m.G17
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, O+67446, b+16)
	a = m.M
	r = c
	goto e
x:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	x = aI
	goto h
y:
	e = *(*int32)(unsafe.Add(a, uint32(d)+16))
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aO = m.G27
	aP = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[146])))
	if P != aO {
		goto z
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if y&1 == 0 {
		goto A
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Q + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	l = h
	goto n
c:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	if g != 0 {
		l = g
		goto n
	}
	r = c
	goto e
C:
	T = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if R != 0 {
		goto D
	}
	U = T
E:
	aY = m.Env.PyLong_FromLong(m, U+3)
	a = m.M
	g = aY
	goto c
z:
	aV = m.G25
	if P != aV {
		goto F
	}
	bc = *(*float64)(unsafe.Add(a, uint32(e)+8))
	aW = m.Env.PyFloat_FromDouble(m, base.F64_add(bc, float64(3)))
	a = m.M
	g = aW
	goto c
A:
	R = y & 2
	S = int32(uint32(y) >> 3)
	if S == 1 {
		goto C
	}
	if S != 2 {
		goto G
	}
	ba = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	bb = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	ap = ba<<30 | bb
	if R != 0 {
		goto H
	}
	aq = ap
I:
	aQ = m.Env.PyLong_FromLongLong(m, aq+3)
	a = m.M
	g = aQ
	goto c
G:
	aR = m.G27
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+48))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, e, h)
	a = m.M
	g = aU
	goto c
H:
	aq = 0 - ap
	goto I
F:
	aX = m.Env.PyNumber_Add(m, e, h)
	a = m.M
	g = aX
	goto c
D:
	U = 0 - T
	goto E
o:
	a4 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a4
	a5 = m.G1
	a6 = m.G16
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, a5+71406, b+32)
	a = m.M
	r = c
	goto e
}
func Fn8791(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, ah, b, ai, r, s, x, aj, ak, f, n, al, am, an, o, y int32
	var e, z, ao, t, ap, i, A, p, aq, ar, as, B, C, D, at, au int32
	var av, E, c, aw, F, ax, G, ay, az, d, aA, H, aB, I, aC, aD int32
	var g, aE, aF, u, v, J, K, L, N, j, h, O, P, Q, R, S int32
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, k, q, ae, af, ag int32
	var l int32
	var aG int64
	_, _ = an, as
	w = 0
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	ai = m.G1
	aG = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	if l3 == w {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto b
	}
	if r == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 95010
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 107070
	aq = m.G16
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, p+106450, b)
	a = m.M
b:
	ag = m.G1
	Fn8579(m, ag+94809, 996, ag+1614)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
i:
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if q == 0 {
		l = k
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		l = k
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		l = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	l = k
	goto c
a:
	ad = m.G1
	Fn8579(m, ad+94809, 998, ad+1614)
	a = m.M
	k = 0
	goto i
d:
	aw = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[150])))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+4))
	G = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	if G == 0 {
		goto r
	}
	ay = m.T0[G].(func(*base.Module, int32, int32) int32)(m, e, F)
	a = m.M
	d = ay
s:
	if d == 0 {
		goto j
	}
	aA = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[151])))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if I == 0 {
		goto t
	}
	aC = m.T0[I].(func(*base.Module, int32, int32) int32)(m, e, H)
	a = m.M
	g = aC
u:
	if g == 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = m.G32
	if aE == aF {
		goto v
	}
	j = c
	h = 0
	O = b + 68
	P = -2147483646
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	Q = Fn8565(m, j, O, P)
	a = m.M
	if h == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	if S != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
e:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto k
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto l
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		goto m
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	if Y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	if Q == 0 {
		goto a
	}
	k = Q
	goto i
x:
	D = m.Env.PyErr_Occurred(m)
	a = m.M
	if D == 0 {
		goto y
	}
	at = m.G20
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_GivenExceptionMatches(m, D, au)
	a = m.M
	if av == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
y:
	E = Fn8575(m, t)
	a = m.M
	if E == 0 {
		goto a
	}
	c = E
	goto d
z:
	if f == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B {
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
f:
	z = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[148])))
	t = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[149])))
	ap = *(*int32)(unsafe.Add(a, uint32(t)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, ao, t, ap)
	a = m.M
	if i == 0 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < A {
		c = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = A + 1
	c = i
	goto d
g:
	if l2 != 1 {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < y {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = y + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	e = o
	goto f
h:
	aj = m.G1
	ak = Fn8680(m, l3, l1+l2<<2, b+64, b+60, l2, r, aj+95010)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ak < 0 {
		goto z
	}
	if l2 != 0 {
		e = f
		goto f
	}
	if f != 0 {
		e = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 95010
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 107070
	al = m.G16
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, n+106450, b+32)
	a = m.M
	goto b
p:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < x {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = x + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	goto h
r:
	az = m.Env.PyObject_GetAttr(m, e, F)
	a = m.M
	d = az
	goto s
j:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto n
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if d == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
t:
	aD = m.Env.PyObject_GetAttr(m, e, H)
	a = m.M
	g = aD
	goto u
v:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
C:
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < K {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = K + 1
D:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto o
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	j = u
	h = v
	O = b + 64
	P = 3
	goto w
}
func Fn8941(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, q, r, av, s, t, c, u, v, aw, w, x, d, y, z, ax int32
	var A, B, e, C, D, ay, E, F, f, G, H, az, I, J, g, K int32
	var L, aA, N, O, h, P, Q, aB, R, S, i, T, U, aC, V, W int32
	var j, X, Y, aD, Z, aa, k, ab, ac, aE, ad, ae, l, af, ag, aF int32
	var ah, ai, n, aj, ak, aG, al, am, o, an, ao, aH, ap, aq, p, ar int32
	var as, aI, at, au int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	q = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = q
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < r {
	} else {
		av = m.G5
		*(*int32)(unsafe.Add(a, uint32(av))) = r + 1
	}
	if b == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	u = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = u
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < v {
	} else {
		aw = m.G5
		*(*int32)(unsafe.Add(a, uint32(aw))) = v + 1
	}
	if c == 0 {
	} else {
		w = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	y = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = y
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < z {
	} else {
		ax = m.G5
		*(*int32)(unsafe.Add(a, uint32(ax))) = z + 1
	}
	if d == 0 {
	} else {
		A = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	C = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = C
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < D {
	} else {
		ay = m.G5
		*(*int32)(unsafe.Add(a, uint32(ay))) = D + 1
	}
	if e == 0 {
	} else {
		E = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = G
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < H {
	} else {
		az = m.G5
		*(*int32)(unsafe.Add(a, uint32(az))) = H + 1
	}
	if f == 0 {
	} else {
		I = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = J
			if J != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = K
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < L {
	} else {
		aA = m.G5
		*(*int32)(unsafe.Add(a, uint32(aA))) = L + 1
	}
	if g == 0 {
	} else {
		N = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < N {
		} else {
			O = N + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = O
			if O != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
	} else {
		aB = m.G5
		*(*int32)(unsafe.Add(a, uint32(aB))) = Q + 1
	}
	if h == 0 {
	} else {
		R = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < R {
		} else {
			S = R + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = S
			if S != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = T
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
	} else {
		aC = m.G5
		*(*int32)(unsafe.Add(a, uint32(aC))) = U + 1
	}
	if i == 0 {
	} else {
		V = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < V {
		} else {
			W = V + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = W
			if W != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
	} else {
		aD = m.G5
		*(*int32)(unsafe.Add(a, uint32(aD))) = Y + 1
	}
	if j == 0 {
	} else {
		Z = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < Z {
		} else {
			aa = Z + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = aa
			if aa != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ac {
	} else {
		aE = m.G5
		*(*int32)(unsafe.Add(a, uint32(aE))) = ac + 1
	}
	if k == 0 {
	} else {
		ad = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < ad {
		} else {
			ae = ad + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = ae
			if ae != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
	} else {
		aF = m.G5
		*(*int32)(unsafe.Add(a, uint32(aF))) = ag + 1
	}
	if l == 0 {
	} else {
		ah = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < ah {
		} else {
			ai = ah + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = ai
			if ai != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ak {
	} else {
		aG = m.G5
		*(*int32)(unsafe.Add(a, uint32(aG))) = ak + 1
	}
	if n == 0 {
	} else {
		al = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < al {
		} else {
			am = al + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = am
			if am != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ao {
	} else {
		aH = m.G5
		*(*int32)(unsafe.Add(a, uint32(aH))) = ao + 1
	}
	if o == 0 {
	} else {
		ap = *(*int32)(unsafe.Add(a, uint32(o)))
		if 1073741823 < ap {
		} else {
			aq = ap + -1
			*(*int32)(unsafe.Add(a, uint32(o))) = aq
			if aq != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, o)
				a = m.M
			}
		}
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
	} else {
		aI = m.G5
		*(*int32)(unsafe.Add(a, uint32(aI))) = as + 1
	}
	if p == 0 {
	} else {
		at = *(*int32)(unsafe.Add(a, uint32(p)))
		if 1073741823 < at {
		} else {
			au = at + -1
			*(*int32)(unsafe.Add(a, uint32(p))) = au
			if au != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, p)
				a = m.M
			}
		}
	}
	return 0
}
func Fn9147(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var am, b, w, C, an, ao, ap, D, E, p, F, y, aq, i, G, ar int32
	var as, at, z, au, H, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, q, e, I, aH, J, aI, K, aJ, aK, j, k, L, N, O, P int32
	var aL, aM, aN, c, Q, R, d, aO, S, aP, aQ, T, aR, aS, aT, aU int32
	var U, x, V, W, X, Y, r, aV, aW, s, A, Z, aa, B, aX, aY int32
	var t, ab, ac, n, ad, ae, u, v, af, ag, f, g, h, aZ, ah, o int32
	var ai, aj, ak, al, l int32
	_, _ = at, aN
	am = m.G0
	b = am - 32
	m.G0 = b
	if l2 == 0 {
		goto f
	}
	w = 0
	C = m.Env.PyDict_Size(m, l2)
	a = m.M
	if C < w {
		l = w
		goto b
	}
	if C == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an)+87)))
	if ao&4 != 0 {
		goto o
	}
	ap = m.Env.PyArg_ValidateKeywordArguments(m, l2)
	a = m.M
	if ap == 0 {
		l = w
		goto b
	}
o:
	D = m.Env.PyDict_Copy(m, l2)
	a = m.M
	if D == 0 {
		l = w
		goto b
	}
	p = D
p:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < F {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = F + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aq != 0 {
		goto r
	}
	i = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if i != 0 {
		goto s
	}
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 69028
	ar = m.G17
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, G+67446, b)
	a = m.M
t:
	af = 1001
u:
	ag = 0
	f = ag
	g = ag
	h = af
a:
	Fn8814(m, g)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn8814(m, aZ)
	a = m.M
	Fn8814(m, f)
	a = m.M
	ah = m.G1
	Fn8855(m, ah+41806, h, ah+1770)
	a = m.M
	o = 0
e:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
g:
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		l = o
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	if al != 0 {
		l = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	l = o
b:
	m.G0 = b + 32
	return l
f:
	E = m.Env.PyDict_New(m)
	a = m.M
	if E != 0 {
		p = E
		goto p
	}
	l = 0
	goto b
c:
	f = u
	g = 0
	h = v
	goto a
h:
	r = 1001
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[153])))
	s = Fn9148(m, b+28, aW)
	a = m.M
	if s == 0 {
		af = r
		goto u
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Z = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Z {
		goto i
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aa
	if aa != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	aX = m.G16
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	t = Fn8843(m, aY, b+24, -2147483647)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ab {
		goto j
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ac
	if ac != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	if t == 0 {
		u = B
		v = r
		goto c
	}
	n = 0
	Fn8888(m, t, n, n, n)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ad {
		u = n
		v = r
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ae
	if ae != 0 {
		u = n
		v = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	u = n
	v = r
	goto c
r:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = I + 1
v:
	aH = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[152])))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aI)+72))
	if K == 0 {
		goto w
	}
	aJ = m.T0[K].(func(*base.Module, int32, int32) int32)(m, e, J)
	a = m.M
	j = aJ
x:
	k = 1003
	if j != 0 {
		goto y
	}
	f = 0
	g = e
	h = k
	goto a
s:
	z = *(*int32)(unsafe.Add(a, uint32(i)+4))
	au = m.G33
	if z != au {
		goto z
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if H < 1073741824 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	if q != 0 {
		goto h
	}
	goto t
z:
	aw = m.G27
	if z != aw {
		goto B
	}
	ax = m.G27
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+44))
	az = m.T0[ay].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	q = az
	goto d
A:
	*(*int32)(unsafe.Add(a, uint32(i))) = H + 1
	av = *(*int32)(unsafe.Add(a, uint32(y)+24))
	q = av
	goto d
B:
	aA = m.G25
	if z == aA {
		aB = m.G25
		aC = *(*int32)(unsafe.Add(a, uint32(aB)+44))
		aD = m.T0[aC].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		q = aD
		goto d
	}
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[154])))
	aG = m.Env.PyObject_Format(m, i, aF)
	a = m.M
	q = aG
	goto d
w:
	aK = m.Env.PyObject_GetAttr(m, e, J)
	a = m.M
	j = aK
	goto x
y:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		goto k
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	O = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if O == 0 {
		P = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = P + 57390
		aL = m.G17
		aM = *(*int32)(unsafe.Add(a, uint32(aL)))
		aN = m.Env.PyErr_Format(m, aM, P+67446, b+16)
		a = m.M
		f = j
		g = 0
		h = k
		goto a
	}
	c = Fn9139(m, O, j)
	a = m.M
	if c == 0 {
		u = j
		v = k
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	d = m.Env.PyDict_Copy(m, p)
	a = m.M
	if d == 0 {
		f = 0
		g = c
		h = k
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aO)+64))
	if S == 0 {
		goto C
	}
	aP = m.G1
	aQ = m.Env.Py_EnterRecursiveCall(m, aP+14230)
	a = m.M
	if aQ != 0 {
		f = d
		g = c
		h = k
		goto a
	}
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, c, l1, d)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if T != 0 {
		x = T
		goto m
	}
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR != 0 {
		f = d
		g = c
		h = k
		goto a
	}
	aS = m.G1
	aT = m.G24
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	m.Env.PyErr_SetString(m, aU, aS+53042)
	a = m.M
	f = d
	g = c
	h = k
	goto a
m:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto n
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		o = x
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		o = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = x
	goto e
C:
	U = m.Env.PyObject_Call(m, c, l1, d)
	a = m.M
	if U == 0 {
		f = d
		g = c
		h = k
		goto a
	}
	x = U
	goto m
}
func Fn10246(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, am, b, an, s, t, A, u, ao, ap, e, o, aq, ar, as, p int32
	var B, d, at, C, au, D, av, q, aw, ax, ay, E, F, az, h, G int32
	var H, aA, I, aB, v, aC, k, J, K, aD, aE, aF, L, N, O, P int32
	var c, aG, Q, aH, R, aI, aJ, i, aK, aL, w, x, S, T, U, V int32
	var l, W, j, X, Y, Z, aa, ab, ac, ad, ae, af, y, ag, ah, f int32
	var ai, g, r, aj, ak, al, n int32
	var aM int64
	_, _ = as, ay
	z = 0
	am = m.G0
	b = am - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	an = m.G1
	aM = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aM
	if l3 == z {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 19909
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 107070
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, q+106450, b)
	a = m.M
a:
	al = m.G1
	Fn10023(m, al+19882, 1046, al+1036)
	a = m.M
	n = 0
c:
	m.G0 = b + 64
	return n
i:
	if h != 0 {
		goto r
	}
	f = 1056
b:
	ai = m.G1
	Fn10023(m, ai+19882, f, ai+1036)
	a = m.M
	g = 0
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if r == 0 {
		n = g
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aj {
		n = g
		goto c
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	if ak != 0 {
		n = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	n = g
	goto c
s:
	az = m.Env.PyObject_GetAttr(m, d, C)
	a = m.M
	h = az
	goto i
t:
	if e == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
e:
	at = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[156])))
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	D = *(*int32)(unsafe.Add(a, uint32(au)+72))
	if D == 0 {
		goto s
	}
	av = m.T0[D].(func(*base.Module, int32, int32) int32)(m, d, C)
	a = m.M
	h = av
	goto i
g:
	if l2 != 1 {
		goto q
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	d = p
	goto e
h:
	u = 0
	ao = m.G1
	ap = Fn10124(m, l3, l1+l2<<2, b+56, u, b+52, l2, s, ao+19909, u)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ap < u {
		goto t
	}
	if l2 != 0 {
		d = e
		goto e
	}
	if e != 0 {
		d = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 19909
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 107070
	aq = m.G16
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, o+106450, b+32)
	a = m.M
	goto a
p:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < A {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = A + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	goto h
r:
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto j
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	aA = m.G5
	if h == aA {
		goto w
	}
	I = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[157])))
	v = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[158])))
	aC = *(*int32)(unsafe.Add(a, uint32(v)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aB, v, aC)
	a = m.M
	if k == 0 {
		goto x
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < J {
		c = k
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = J + 1
	c = k
k:
	aG = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[156])))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aH)+72))
	if R == 0 {
		goto y
	}
	aI = m.T0[R].(func(*base.Module, int32, int32) int32)(m, d, Q)
	a = m.M
	i = aI
z:
	if i == 0 {
		goto A
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = m.G32
	if aK == aL {
		goto B
	}
	l = c
	W = b + 60
	j = 0
	X = -2147483647
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	Y = 0
	Z = Fn10007(m, l, W, X, Y)
	a = m.M
	if j == Y {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto l
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		goto m
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	if af != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if Z != 0 {
		g = Z
		goto d
	}
	f = 1055
	goto b
w:
	N = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		g = N
		goto d
	}
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(P))) = O + 1
	g = P
	goto d
x:
	K = m.Env.PyErr_Occurred(m)
	a = m.M
	if K == 0 {
		goto n
	}
	aD = m.G20
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_GivenExceptionMatches(m, K, aE)
	a = m.M
	if aF != 0 {
		goto D
	}
	f = 1055
	goto b
n:
	L = Fn10026(m, v)
	a = m.M
	if L != 0 {
		c = L
		goto k
	}
	f = 1055
	goto b
D:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
y:
	aJ = m.Env.PyObject_GetAttr(m, d, Q)
	a = m.M
	i = aJ
	goto z
A:
	y = 1055
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		f = y
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		f = y
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = y
	goto b
B:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < S {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = S + 1
E:
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < T {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = T + 1
F:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto o
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	l = w
	W = b + 56
	j = x
	X = 2
	goto C
}
func Fn10595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, b, E, ak, g, o, F, p, G, al, am, q, H, r, s, t int32
	var u, I, v, J, w, an, K, L, N, x, O, ao, y, P, Q, ap int32
	var R, z, A, S, aq, T, U, B, c, d, ar, as, at, au, V, C int32
	var W, D, X, h, av, aw, ax, ay, Y, az, i, Z, aa, aA, j, ab int32
	var aB, ac, aC, aD, e, k, aE, aF, aG, ad, aH, aI, aJ, l, ae, af int32
	var n, ag, ah, ai, f int32
	var aK int64
	_, _, _ = ax, aG, aJ
	aj = m.G0
	b = aj - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	E = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	aK = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aK
	if l3 == 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto a
	}
	if g == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 70084
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 29262
	av = m.G16
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, h+106450, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if n == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ag {
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ah
	if ah != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	ai = m.G1
	Fn10556(m, ai+70062, 10, ai+2990)
	a = m.M
	f = 0
e:
	m.G0 = b + 112
	return f
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if l == 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		goto d
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	if af != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad + 70084
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, ad+107026, b+64)
	a = m.M
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 70084
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 29262
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, k+106450, b+32)
	a = m.M
	goto a
n:
	e = c + 2
	goto b
o:
	e = c + 3
	goto b
c:
	ay = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < Y {
		goto p
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = Y + 1
p:
	i = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if i == 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Z {
		goto g
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	if aa != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	aA = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if j == 0 {
		f = aA
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	aB = m.G5
	if 1073741823 < ab {
		f = aB
		goto e
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	aC = m.G5
	if ac != 0 {
		f = aC
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aD = m.G5
	f = aD
	goto e
q:
	if N != -1 {
		goto m
	}
	goto a
h:
	if l2 != 2 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	goto c
i:
	al = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al)+87)))
	if am&4 == 0 {
		goto t
	}
	q = l2 << 2
	H = l1 + q
	r = b + 80 + q
	s = 0
u:
	t = s << 2
	u = *(*int32)(unsafe.Add(a, uint32(l3+16+t)))
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if I == 0 {
		goto v
	}
	v = r + 4
	J = I
	w = b + 96 + q
w:
	an = *(*int32)(unsafe.Add(a, uint32(J)))
	if an == u {
		goto x
	}
	K = 4
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	if L != 0 {
		v = v + K
		J = L
		w = w + K
		goto w
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	N = Fn10596(m, u, b+80, r, b+108)
	a = m.M
	if N != 1 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(H+t)))
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < O {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = O + 1
y:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b+96+ao<<2))) = x
z:
	Q = s + 1
	if Q != g {
		s = Q
		goto u
	}
A:
	if 1 < l2 {
		goto c
	}
	R = (2 - l2) & 3
	if R == 0 {
		B = l2
		goto B
	}
	z = l2
	A = b + 96 + l2<<2
	S = R
C:
	aq = *(*int32)(unsafe.Add(a, uint32(A)))
	if aq == 0 {
		e = z
		goto b
	}
	T = z + 1
	U = S + -1
	if U != 0 {
		z = T
		A = A + 4
		S = U
		goto C
	}
	B = T
B:
	if uint32(l2+1) < 3 {
		goto c
	}
	c = B
	d = b + 96 + B<<2
D:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if ar == 0 {
		e = c
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if as != 0 {
		goto E
	}
	e = c + 1
	goto b
j:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < G {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = G + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = p
	goto i
k:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < F {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = F + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = o
	goto j
t:
	ap = Fn10597(m, l3, b+80, b+96, l2, g)
	a = m.M
	if ap < 0 {
		goto a
	}
	goto A
x:
	y = *(*int32)(unsafe.Add(a, uint32(H+t)))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
H:
	*(*int32)(unsafe.Add(a, uint32(w))) = y
	goto z
E:
	at = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if at == 0 {
		goto n
	}
	au = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if au == 0 {
		goto o
	}
	V = c + 4
	if V != 2 {
		c = V
		d = d + 16
		goto D
	}
	goto c
	goto c
}
func Fn10965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, ah, b, F, g, G, q, H, r, I, s, J, t, ai, aj, u int32
	var K, v, L, w, N, h, ak, al, am, x, an, ao, O, P, y, z int32
	var ap, A, B, c, d, aq, ar, as, at, Q, C, au, av, aw, ax, e int32
	var D, R, S, T, i, U, V, j, W, X, k, Y, Z, f, l, ay int32
	var az, aA, n, aa, ab, o, ac, ad, p, ae, af, ag int32
	var aB, aC int64
	_, _ = am, aA
	E = 0
	ah = m.G0
	b = ah - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	F = m.G1
	aB = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	if l3 == E {
		goto k
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto k
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 88664
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 29262
	ak = m.G16
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, h+106450, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if o == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ac {
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	if ad != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	ag = m.G1
	Fn10735(m, ag+88592, 304, ag+3421)
	a = m.M
e:
	m.G0 = b + 96
	return 0
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 88664
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 29262
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, l+106450, b+32)
	a = m.M
	goto c
r:
	f = d + 2
	goto a
s:
	f = d + 3
	goto a
t:
	f = l2 + z
	goto a
b:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av
	aw = m.G4
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	e = Fn10727(m, ax, b+68, -2147483647, C)
	a = m.M
	if e == C {
		goto h
	}
	D = 0
	Fn10769(m, e, D, D, D)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto h
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	T = m.G1
	Fn10735(m, T+88592, 305, T+3421)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i == 0 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		goto i
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if j == 0 {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto j
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Y {
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Z
	if Z != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto e
n:
	O = 3
	P = l2 & O
	if P == O {
		B = l2
		goto u
	}
	y = b + 80 + l2<<2
	z = 0
v:
	ap = *(*int32)(unsafe.Add(a, uint32(y)))
	if ap == 0 {
		goto t
	}
	A = z + 1
	if P^A != 3 {
		y = y + 4
		z = A
		goto v
	}
	B = l2 + A
u:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + B<<2
	d = B
w:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if aq == 0 {
		f = d
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if ar != 0 {
		goto x
	}
	f = d + 1
	goto a
o:
	x = 0
	an = m.G1
	ao = Fn10924(m, l3, G, b+64, x, b+80, l2, g, an+88664, x)
	a = m.M
	if ao < x {
		goto c
	}
	goto n
k:
	if l2 != 3 {
		goto q
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < K {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = K + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < L {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = L + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < N {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = N + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto b
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	t = 0
	ai = m.G1
	aj = Fn10924(m, l3, G, b+64, t, b+80, l2, g, ai+88664, t)
	a = m.M
	if aj < t {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto n
m:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	goto l
p:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	goto m
x:
	as = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if as == 0 {
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if at == 0 {
		goto s
	}
	Q = d + 4
	if Q != 3 {
		c = c + 16
		d = Q
		goto w
	}
	goto b
	goto b
}
func Fn10974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, am, b, an, w, x, B, y, ao, ap, g, q, aq, ar, as, r int32
	var C, c, at, D, au, E, av, s, aw, ax, ay, F, G, az, d, j int32
	var aA, H, aB, I, aC, aD, h, J, K, L, aE, t, aF, aG, aH, N int32
	var e, O, P, aI, aJ, Q, R, i, aK, u, aL, aM, aN, S, f, T int32
	var U, V, aO, aP, W, aQ, aR, z, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, k, l, n, ai, o, v, aj, ak, al, p int32
	var aS int64
	_, _ = as, ay
	A = 0
	am = m.G0
	b = am - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	an = m.G1
	aS = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	if l3 == A {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 90405
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 107070
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, s+106450, b)
	a = m.M
a:
	al = m.G1
	Fn10735(m, al+89814, 333, al+3421)
	a = m.M
	p = 0
b:
	m.G0 = b + 80
	return p
g:
	j = 0
	if d == j {
		k = j
		l = j
		n = j
		goto c
	}
	aA = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[166])))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if I == 0 {
		goto r
	}
	aC = m.T0[I].(func(*base.Module, int32, int32) int32)(m, d, H)
	a = m.M
	h = aC
s:
	if h != 0 {
		goto t
	}
	J = 0
	k = J
	l = d
	n = J
c:
	Fn10692(m, l)
	a = m.M
	Fn10692(m, n)
	a = m.M
	Fn10692(m, k)
	a = m.M
	ai = m.G1
	Fn10735(m, ai+89814, 338, ai+3421)
	a = m.M
	o = j
u:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		p = o
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aj {
		p = o
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ak
	if ak != 0 {
		p = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = o
	goto b
v:
	az = m.Env.PyObject_GetAttr(m, c, D)
	a = m.M
	d = az
	goto g
w:
	if g == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
d:
	at = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[165])))
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = *(*int32)(unsafe.Add(a, uint32(au)+72))
	if E == 0 {
		goto v
	}
	av = m.T0[E].(func(*base.Module, int32, int32) int32)(m, c, D)
	a = m.M
	d = av
	goto g
e:
	if l2 != 1 {
		goto q
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	c = r
	goto d
f:
	y = 0
	ao = m.G1
	ap = Fn10924(m, l3, l1+l2<<2, b+64, y, b+60, l2, w, ao+90405, y)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ap < y {
		goto w
	}
	if l2 != 0 {
		c = g
		goto d
	}
	if g != 0 {
		c = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 90405
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 107070
	aq = m.G16
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, q+106450, b+32)
	a = m.M
	goto a
p:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto f
r:
	aD = m.Env.PyObject_GetAttr(m, d, H)
	a = m.M
	h = aD
	goto s
t:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto h
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	aE = m.G1
	t = m.Env.PyObject_Str(m, h)
	a = m.M
	if t == 0 {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[167])))
	aG = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aH = m.G33
	if aG == aH {
		e = t
		goto z
	}
	N = Fn10967(m, t, aF)
	a = m.M
	if N == 0 {
		goto i
	}
	e = N
z:
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		goto j
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = m.G13
	if aI != aJ {
		goto A
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		i = c
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 1
	i = c
k:
	aK = m.G1
	u = m.Env.PyObject_Repr(m, i)
	a = m.M
	if u == 0 {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[167])))
	aM = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aN = m.G33
	if aM == aN {
		f = u
		goto B
	}
	S = Fn10967(m, u, aL)
	a = m.M
	if S == 0 {
		goto l
	}
	f = S
B:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	V = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	W = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	z = 2
	X = *(*int32)(unsafe.Add(a, uint32(f)+16))
	Y = 25
	Z = 31
	aa = 7
	ab = Fn10968(m, b+64, 4, aQ+aR+z, X<<(uint(Y)%32)>>(uint(Z)%32)+int32(uint32(X)>>(uint(z)%32))&aa|(W<<(uint(Y)%32)>>(uint(Z)%32)+int32(uint32(W)>>(uint(z)%32))&aa))
	a = m.M
	if ab != 0 {
		goto C
	}
	ac = f
D:
	k = ac
	l = e
	n = 0
	goto c
i:
	ah = 0
	k = ah
	l = ah
	n = h
	goto c
l:
	k = 0
	l = e
	n = i
	goto c
C:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto o
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	o = ab
	goto u
A:
	R = m.Env.PySequence_Tuple(m, c)
	a = m.M
	if R != 0 {
		i = R
		goto k
	}
	ac = 0
	goto D
}
func Fn11006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, aj, b, ak, s, t, z, u, al, am, e, n, an, ao, ap, o int32
	var A, h, B, aq, v, ar, i, C, p, as, at, au, D, E, F, av int32
	var aw, ax, G, d, ay, H, az, I, aA, aB, c, q, J, aC, K, aD int32
	var L, aE, aF, f, aG, aH, w, x, N, O, P, Q, g, j, R, S int32
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, k, r, ag int32
	var ah, ai, l int32
	var aI int64
	_, _ = ap, au
	y = 0
	aj = m.G0
	b = aj - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	ak = m.G1
	aI = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aI
	if l3 == y {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto b
	}
	if s == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 69754
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 107070
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, p+106450, b)
	a = m.M
b:
	ai = m.G1
	Fn10735(m, ai+69722, 563, ai+3421)
	a = m.M
	l = 0
c:
	m.G0 = b + 64
	return l
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if r == 0 {
		l = k
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		l = k
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		l = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = k
	goto c
a:
	af = m.G1
	Fn10735(m, af+69722, 566, af+3421)
	a = m.M
	k = 0
	goto i
d:
	ay = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[172])))
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = *(*int32)(unsafe.Add(a, uint32(az)+72))
	if I == 0 {
		goto q
	}
	aA = m.T0[I].(func(*base.Module, int32, int32) int32)(m, d, H)
	a = m.M
	c = aA
r:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto s
	}
	if 1073741823 < q {
		goto j
	}
	J = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	aC = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[173])))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aD)+72))
	if L == 0 {
		goto t
	}
	aE = m.T0[L].(func(*base.Module, int32, int32) int32)(m, h, K)
	a = m.M
	f = aE
u:
	if f == 0 {
		goto v
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = m.G32
	if aG == aH {
		goto w
	}
	g = 0
	j = c
	R = b + 60
	S = -2147483647
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	T = 0
	U = Fn10727(m, j, R, S, T)
	a = m.M
	if g == T {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto e
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto k
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		goto l
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	if U == 0 {
		goto a
	}
	k = U
	goto i
y:
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		goto z
	}
	av = m.G20
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_GivenExceptionMatches(m, F, aw)
	a = m.M
	if ax == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
z:
	G = Fn10742(m, v)
	a = m.M
	if G == 0 {
		goto a
	}
	d = G
	goto d
A:
	if e == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
f:
	B = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[170])))
	v = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[171])))
	ar = *(*int32)(unsafe.Add(a, uint32(v)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aq, v, ar)
	a = m.M
	if i == 0 {
		goto y
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < C {
		d = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = C + 1
	d = i
	goto d
g:
	if l2 != 1 {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	h = o
	goto f
h:
	u = 0
	al = m.G1
	am = Fn10924(m, l3, l1+l2<<2, b+56, u, b+52, l2, s, al+69754, u)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if am < u {
		goto A
	}
	if l2 != 0 {
		h = e
		goto f
	}
	if e != 0 {
		h = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 69754
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 107070
	an = m.G16
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, n+106450, b+32)
	a = m.M
	goto b
o:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < z {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = z + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	goto h
q:
	aB = m.Env.PyObject_GetAttr(m, d, H)
	a = m.M
	c = aB
	goto r
m:
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto a
v:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto a
	}
	ae = c
	goto m
s:
	if 1073741823 < q {
		goto a
	}
	ab = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab == 0 {
		ae = d
		goto m
	}
	goto a
t:
	aF = m.Env.PyObject_GetAttr(m, h, K)
	a = m.M
	f = aF
	goto u
w:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
D:
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
E:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto n
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	g = x
	j = w
	R = b + 56
	S = 2
	goto x
}
func Fn11064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, F, am, k, G, u, H, v, I, w, an, ao, x, J, y int32
	var K, l, ap, aq, ar, z, as, at, L, A, B, N, au, O, P, C int32
	var f, g, av, aw, ax, ay, Q, az, R, aA, n, aB, S, aC, aD, c int32
	var h, aE, T, aF, U, aG, aH, d, V, W, X, D, E, Y, Z, aa int32
	var ab, o, p, ac, ad, e, q, ae, af, i, r, aI, aJ, aK, s, ag int32
	var ah, t, ai, aj, ak, j int32
	var aL int64
	_, _ = ar, aK
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	aL = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aL
	if l3 == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto h
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto i
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 70407
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29262
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, l+106450, b)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	ak = m.G1
	Fn10735(m, ak+70327, 1034, ak+3421)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ag {
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ah
	if ah != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 70407
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 29262
	aI = m.G16
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, r+106450, b+32)
	a = m.M
	goto b
r:
	i = f + 2
	goto a
s:
	i = f + 3
	goto a
e:
	az = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[176])))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aB = *(*int32)(unsafe.Add(a, uint32(n)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if S == 0 {
		goto t
	}
	aC = m.T0[S].(func(*base.Module, int32, int32) int32)(m, n, R)
	a = m.M
	c = aC
u:
	h = 0
	if c == h {
		D = h
		E = h
		goto j
	}
	aE = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[177])))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if U == 0 {
		goto v
	}
	aG = m.T0[U].(func(*base.Module, int32, int32) int32)(m, c, T)
	a = m.M
	d = aG
w:
	if d != 0 {
		goto x
	}
	D = 0
	E = c
j:
	Fn10692(m, E)
	a = m.M
	Fn10692(m, D)
	a = m.M
	Y = m.G1
	Fn10735(m, Y+70327, 1035, Y+3421)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Z != 0 {
		o = h
		p = Z
		goto k
	}
	e = h
g:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = e
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		j = e
		goto d
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		j = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = e
	goto d
l:
	L = (2 - l2) & 3
	if L == 0 {
		C = l2
		goto y
	}
	A = l2
	B = b + 72 + l2<<2
	N = L
z:
	au = *(*int32)(unsafe.Add(a, uint32(B)))
	if au == 0 {
		i = A
		goto a
	}
	O = A + 1
	P = N + -1
	if P != 0 {
		A = O
		B = B + 4
		N = P
		goto z
	}
	C = O
y:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = C
	g = b + 72 + C<<2
A:
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if av == 0 {
		i = f
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aw != 0 {
		goto B
	}
	i = f + 1
	goto a
o:
	z = 0
	as = m.G1
	at = Fn10924(m, l3, G, b+56, z, b+72, l2, k, as+70407, z)
	a = m.M
	if at < z {
		goto b
	}
	goto l
h:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
i:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = 0
	an = m.G1
	ao = Fn10924(m, l3, G, b+56, w, b+72, l2, k, an+70407, w)
	a = m.M
	if ao < w {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto l
p:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto i
B:
	ax = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if ax == 0 {
		goto r
	}
	ay = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if ay == 0 {
		goto s
	}
	Q = f + 4
	if Q != 2 {
		f = Q
		g = g + 16
		goto A
	}
	goto e
t:
	aD = m.Env.PyObject_GetAttr(m, n, R)
	a = m.M
	c = aD
	goto u
k:
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		e = o
		goto g
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		e = o
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	e = o
	goto g
G:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto m
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	o = X
	p = n
	goto k
v:
	aH = m.Env.PyObject_GetAttr(m, c, T)
	a = m.M
	d = aH
	goto w
x:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto n
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	X = m.Env.PyNumber_TrueDivide(m, d, aA)
	a = m.M
	if X != 0 {
		goto G
	}
	D = d
	E = 0
	goto j
}
func Fn11069(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, ai, b, aj, t, u, B, v, ak, al, f, n, am, an, ao, o int32
	var C, w, D, ap, x, aq, i, E, p, ar, as, at, F, G, H, au int32
	var av, aw, I, c, ax, J, ay, K, az, aA, d, q, L, aB, aC, y int32
	var z, N, O, P, Q, h, j, R, S, T, e, U, V, W, X, aD int32
	var Y, aE, Z, aF, aG, k, r, aa, ab, ac, ad, ae, g, s, af, ag int32
	var ah, l int32
	var aH int64
	_, _ = ao, at
	A = 0
	ai = m.G0
	b = ai - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	aj = m.G1
	aH = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	if l3 == A {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto b
	}
	if t == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 80407
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 107070
	ar = m.G16
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, p+106450, b)
	a = m.M
b:
	ah = m.G1
	Fn10735(m, ah+80388, 1084, ah+3421)
	a = m.M
	l = 0
c:
	m.G0 = b + 64
	return l
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if s == 0 {
		l = g
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < af {
		l = g
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ag
	if ag != 0 {
		l = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = g
	goto c
a:
	ae = m.G1
	Fn10735(m, ae+80388, 1091, ae+3421)
	a = m.M
	g = 0
	goto d
e:
	ax = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[180])))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ay)+72))
	if K == 0 {
		goto p
	}
	az = m.T0[K].(func(*base.Module, int32, int32) int32)(m, c, J)
	a = m.M
	d = az
q:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto r
	}
	if 1073741823 < q {
		goto j
	}
	L = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aC = m.G32
	if aB == aC {
		goto s
	}
	h = 0
	j = d
	R = b + 60
	S = -2147483647
t:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	T = 0
	e = Fn10727(m, j, R, S, T)
	a = m.M
	if h == T {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto k
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	if e == 0 {
		goto a
	}
	aD = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[181])))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(aE)+72))
	if Z == 0 {
		goto u
	}
	aF = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, e, Y)
	a = m.M
	k = aF
v:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto w
	}
	if 1073741823 < r {
		g = k
		goto d
	}
	aa = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		g = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = k
	goto d
x:
	H = m.Env.PyErr_Occurred(m)
	a = m.M
	if H == 0 {
		goto y
	}
	au = m.G20
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_GivenExceptionMatches(m, H, av)
	a = m.M
	if aw == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
y:
	I = Fn10742(m, x)
	a = m.M
	if I == 0 {
		goto a
	}
	c = I
	goto e
z:
	if f == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
g:
	D = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[170])))
	x = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[179])))
	aq = *(*int32)(unsafe.Add(a, uint32(x)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, ap, x, aq)
	a = m.M
	if i == 0 {
		goto x
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < E {
		c = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = E + 1
	c = i
	goto e
h:
	if l2 != 1 {
		goto o
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < C {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = C + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	w = o
	goto g
i:
	v = 0
	ak = m.G1
	al = Fn10924(m, l3, l1+l2<<2, b+56, v, b+52, l2, t, ak+80407, v)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if al < v {
		goto z
	}
	if l2 != 0 {
		w = f
		goto g
	}
	if f != 0 {
		w = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 80407
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 107070
	am = m.G16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, n+106450, b+32)
	a = m.M
	goto b
n:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < B {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = B + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	goto i
p:
	aA = m.Env.PyObject_GetAttr(m, c, J)
	a = m.M
	d = aA
	goto q
l:
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto a
r:
	if 1073741823 < q {
		goto a
	}
	ac = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto a
	}
	ad = c
	goto l
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
C:
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < O {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = O + 1
D:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto m
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	h = z
	j = y
	R = b + 56
	S = 2
	goto t
u:
	aG = m.Env.PyObject_GetAttr(m, e, Y)
	a = m.M
	k = aG
	goto v
w:
	if 1073741823 < r {
		goto a
	}
	ab = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab == 0 {
		ad = e
		goto l
	}
	goto a
	goto a
}
func Fn12095(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, al, b, am, w, x, A, an, ao, g, q, ap, aq, ar, r, B int32
	var c, as, C, at, D, au, s, av, aw, ax, E, F, ay, d, j, az int32
	var G, aA, H, aB, aC, h, I, J, K, aD, t, aE, aF, aG, L, e int32
	var N, O, aH, aI, P, Q, i, aJ, u, aK, aL, aM, R, f, S, T int32
	var U, aN, aO, V, aP, aQ, y, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, k, l, n, ah, o, v, ai, aj, ak, p int32
	var aR int64
	_, _ = ar, ax
	z = 0
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	am = m.G1
	aR = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	if l3 == z {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 90405
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 107070
	av = m.G16
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, s+106450, b)
	a = m.M
a:
	ak = m.G1
	Fn11792(m, ak+89854, 598, ak+1278)
	a = m.M
	p = 0
b:
	m.G0 = b + 80
	return p
g:
	j = 0
	if d == j {
		k = j
		l = j
		n = j
		goto c
	}
	az = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[184])))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	if H == 0 {
		goto r
	}
	aB = m.T0[H].(func(*base.Module, int32, int32) int32)(m, d, G)
	a = m.M
	h = aB
s:
	if h != 0 {
		goto t
	}
	I = 0
	k = I
	l = d
	n = I
c:
	Fn11751(m, l)
	a = m.M
	Fn11751(m, n)
	a = m.M
	Fn11751(m, k)
	a = m.M
	ah = m.G1
	Fn11792(m, ah+89854, 599, ah+1278)
	a = m.M
	o = j
u:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		p = o
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ai {
		p = o
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aj
	if aj != 0 {
		p = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = o
	goto b
v:
	ay = m.Env.PyObject_GetAttr(m, c, C)
	a = m.M
	d = ay
	goto g
w:
	if g == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
d:
	as = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[183])))
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(at)+72))
	if D == 0 {
		goto v
	}
	au = m.T0[D].(func(*base.Module, int32, int32) int32)(m, c, C)
	a = m.M
	d = au
	goto g
e:
	if l2 != 1 {
		goto q
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	c = r
	goto d
f:
	an = m.G1
	ao = Fn11978(m, l3, l1+l2<<2, b+64, b+60, l2, w, an+90405)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ao < 0 {
		goto w
	}
	if l2 != 0 {
		c = g
		goto d
	}
	if g != 0 {
		c = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 90405
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 107070
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, q+106450, b+32)
	a = m.M
	goto a
p:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = A + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto f
r:
	aC = m.Env.PyObject_GetAttr(m, d, G)
	a = m.M
	h = aC
	goto s
t:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto h
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	aD = m.G1
	t = m.Env.PyObject_Str(m, h)
	a = m.M
	if t == 0 {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[185])))
	aF = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aG = m.G33
	if aF == aG {
		e = t
		goto z
	}
	L = Fn11979(m, t, aE)
	a = m.M
	if L == 0 {
		goto i
	}
	e = L
z:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = m.G33
	if aH != aI {
		goto A
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		i = c
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = P + 1
	i = c
k:
	aJ = m.G1
	u = m.Env.PyObject_Repr(m, i)
	a = m.M
	if u == 0 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[185])))
	aL = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aM = m.G33
	if aL == aM {
		f = u
		goto B
	}
	R = Fn11979(m, u, aK)
	a = m.M
	if R == 0 {
		goto l
	}
	f = R
B:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto m
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	U = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	V = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	aP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	y = 2
	W = *(*int32)(unsafe.Add(a, uint32(f)+16))
	X = 25
	Y = 31
	Z = 7
	aa = Fn12022(m, b+64, 4, aP+aQ+y, W<<(uint(X)%32)>>(uint(Y)%32)+int32(uint32(W)>>(uint(y)%32))&Z|(V<<(uint(X)%32)>>(uint(Y)%32)+int32(uint32(V)>>(uint(y)%32))&Z))
	a = m.M
	if aa != 0 {
		goto C
	}
	ab = f
D:
	k = ab
	l = e
	n = 0
	goto c
i:
	ag = 0
	k = ag
	l = ag
	n = h
	goto c
l:
	k = 0
	l = e
	n = i
	goto c
C:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	o = aa
	goto u
A:
	Q = m.Env.PyObject_Str(m, c)
	a = m.M
	if Q != 0 {
		i = Q
		goto k
	}
	ab = 0
	goto D
}
func Fn12102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, al, b, am, w, x, A, an, ao, g, q, ap, aq, ar, r, B int32
	var c, as, C, at, D, au, s, av, aw, ax, E, F, ay, d, j, az int32
	var G, aA, H, aB, aC, h, I, J, K, aD, t, aE, aF, aG, L, e int32
	var N, O, aH, aI, P, Q, i, aJ, u, aK, aL, aM, R, f, S, T int32
	var U, aN, aO, V, aP, aQ, y, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, k, l, n, ah, o, v, ai, aj, ak, p int32
	var aR int64
	_, _ = ar, ax
	z = 0
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	am = m.G1
	aR = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	if l3 == z {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 90405
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 107070
	av = m.G16
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, s+106450, b)
	a = m.M
a:
	ak = m.G1
	Fn11792(m, ak+90114, 671, ak+1278)
	a = m.M
	p = 0
b:
	m.G0 = b + 80
	return p
g:
	j = 0
	if d == j {
		k = j
		l = j
		n = j
		goto c
	}
	az = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[184])))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	if H == 0 {
		goto r
	}
	aB = m.T0[H].(func(*base.Module, int32, int32) int32)(m, d, G)
	a = m.M
	h = aB
s:
	if h != 0 {
		goto t
	}
	I = 0
	k = I
	l = d
	n = I
c:
	Fn11751(m, l)
	a = m.M
	Fn11751(m, n)
	a = m.M
	Fn11751(m, k)
	a = m.M
	ah = m.G1
	Fn11792(m, ah+90114, 672, ah+1278)
	a = m.M
	o = j
u:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		p = o
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ai {
		p = o
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aj
	if aj != 0 {
		p = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = o
	goto b
v:
	ay = m.Env.PyObject_GetAttr(m, c, C)
	a = m.M
	d = ay
	goto g
w:
	if g == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
d:
	as = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[183])))
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(at)+72))
	if D == 0 {
		goto v
	}
	au = m.T0[D].(func(*base.Module, int32, int32) int32)(m, c, C)
	a = m.M
	d = au
	goto g
e:
	if l2 != 1 {
		goto q
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	c = r
	goto d
f:
	an = m.G1
	ao = Fn11978(m, l3, l1+l2<<2, b+64, b+60, l2, w, an+90405)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ao < 0 {
		goto w
	}
	if l2 != 0 {
		c = g
		goto d
	}
	if g != 0 {
		c = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 90405
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 107070
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, q+106450, b+32)
	a = m.M
	goto a
p:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = A + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto f
r:
	aC = m.Env.PyObject_GetAttr(m, d, G)
	a = m.M
	h = aC
	goto s
t:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto h
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	aD = m.G1
	t = m.Env.PyObject_Str(m, h)
	a = m.M
	if t == 0 {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[185])))
	aF = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aG = m.G33
	if aF == aG {
		e = t
		goto z
	}
	L = Fn11979(m, t, aE)
	a = m.M
	if L == 0 {
		goto i
	}
	e = L
z:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = m.G33
	if aH != aI {
		goto A
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		i = c
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = P + 1
	i = c
k:
	aJ = m.G1
	u = m.Env.PyObject_Repr(m, i)
	a = m.M
	if u == 0 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[185])))
	aL = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aM = m.G33
	if aL == aM {
		f = u
		goto B
	}
	R = Fn11979(m, u, aK)
	a = m.M
	if R == 0 {
		goto l
	}
	f = R
B:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto m
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	U = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	V = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	aP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	y = 2
	W = *(*int32)(unsafe.Add(a, uint32(f)+16))
	X = 25
	Y = 31
	Z = 7
	aa = Fn12022(m, b+64, 4, aP+aQ+y, W<<(uint(X)%32)>>(uint(Y)%32)+int32(uint32(W)>>(uint(y)%32))&Z|(V<<(uint(X)%32)>>(uint(Y)%32)+int32(uint32(V)>>(uint(y)%32))&Z))
	a = m.M
	if aa != 0 {
		goto C
	}
	ab = f
D:
	k = ab
	l = e
	n = 0
	goto c
i:
	ag = 0
	k = ag
	l = ag
	n = h
	goto c
l:
	k = 0
	l = e
	n = i
	goto c
C:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	o = aa
	goto u
A:
	Q = m.Env.PyObject_Str(m, c)
	a = m.M
	if Q != 0 {
		i = Q
		goto k
	}
	ab = 0
	goto D
}
func Fn12184(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ad, b, ae, v, w, z, af, ag, h, q, ah, ai, aj, r, A int32
	var e, ak, B, al, C, am, s, an, ao, ap, D, E, aq, d, k, ar int32
	var F, as, G, at, au, av, aw, H, ax, ay, az, I, J, c, K, L int32
	var aA, aB, aC, aD, N, O, P, i, Q, aE, R, aF, S, aG, aH, f int32
	var T, aI, U, aJ, V, aK, aL, g, W, X, l, x, j, n, o, Y int32
	var Z, t, u, aa, ab, ac, p int32
	var aM int64
	var aN float64
	_, _ = aj, ap
	y = 0
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	ae = m.G1
	aM = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	if l3 == y {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto b
	}
	if v == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 78293
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 107070
	an = m.G16
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, s+106450, b)
	a = m.M
b:
	ac = m.G1
	Fn11792(m, ac+78269, 1479, ac+1278)
	a = m.M
	p = 0
c:
	m.G0 = b + 80
	return p
i:
	k = 0
	if d == k {
		n = k
		o = k
		goto d
	}
	ar = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[189])))
	as = m.G26
	if d == F {
		c = as
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	at = m.G27
	if G != at {
		goto q
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	av = m.G14
	aw = m.G26
	if au&1 != 0 {
		goto r
	}
	H = av
s:
	c = H
e:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	aA = m.G26
	if c == aA {
		goto k
	}
	aB = m.G14
	if c == aB {
		goto k
	}
	aC = m.G5
	if c != aC {
		goto t
	}
k:
	aD = m.G26
	P = base.B2i32(c == aD)
u:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if P == 0 {
		goto v
	}
	if 1073741823 < i {
		goto l
	}
	Q = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	aE = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[190])))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if S == 0 {
		goto w
	}
	aG = m.T0[S].(func(*base.Module, int32, int32) int32)(m, e, R)
	a = m.M
	f = aG
x:
	T = 0
	if f != 0 {
		goto y
	}
	n = T
	o = T
d:
	Fn11751(m, o)
	a = m.M
	Fn11751(m, n)
	a = m.M
	Y = m.G1
	Fn11792(m, Y+78269, 1481, Y+1278)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z == 0 {
		p = k
		goto c
	}
	t = Z
	u = k
z:
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aa {
		p = u
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ab
	if ab != 0 {
		p = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	p = u
	goto c
A:
	aq = m.Env.PyObject_GetAttr(m, e, B)
	a = m.M
	d = aq
	goto i
B:
	if h == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	if E != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
f:
	ak = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[188])))
	al = *(*int32)(unsafe.Add(a, uint32(e)+4))
	C = *(*int32)(unsafe.Add(a, uint32(al)+72))
	if C == 0 {
		goto A
	}
	am = m.T0[C].(func(*base.Module, int32, int32) int32)(m, e, B)
	a = m.M
	d = am
	goto i
g:
	if l2 != 1 {
		goto p
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	e = r
	goto f
h:
	af = m.G1
	ag = Fn11978(m, l3, l1+l2<<2, b+64, b+76, l2, v, af+78293)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ag < 0 {
		goto B
	}
	if l2 != 0 {
		e = h
		goto f
	}
	if h != 0 {
		e = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 78293
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 107070
	ah = m.G16
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, q+106450, b+32)
	a = m.M
	goto b
o:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < z {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = z + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto h
q:
	ax = m.G25
	if G != ax {
		goto E
	}
	aN = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ay = m.G14
	az = m.G26
	if base.F64_eq(aN, float64(0)) != 0 {
		goto F
	}
	I = ay
G:
	c = I
	goto e
r:
	H = aw
	goto s
E:
	J = m.Env.PyObject_RichCompare(m, d, F, int32(2))
	a = m.M
	if J != 0 {
		c = J
		goto e
	}
	n = 0
	o = d
	goto d
F:
	I = az
	goto G
t:
	N = 0
	O = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if O < N {
		n = c
		o = N
		goto d
	}
	P = O
	goto u
a:
	t = e
	u = j
	goto z
m:
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	j = x
	goto a
y:
	aI = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[191])))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aJ)+72))
	if V == 0 {
		goto H
	}
	aK = m.T0[V].(func(*base.Module, int32, int32) int32)(m, f, U)
	a = m.M
	g = aK
I:
	if g != 0 {
		goto J
	}
	n = f
	o = 0
	goto d
v:
	if 1073741823 < i {
		j = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i + 1
	if i == 1073741823 {
		j = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i == 0 {
		x = c
		goto m
	}
	j = c
	goto a
w:
	aH = m.Env.PyObject_GetAttr(m, e, R)
	a = m.M
	f = aH
	goto x
H:
	aL = m.Env.PyObject_GetAttr(m, f, U)
	a = m.M
	g = aL
	goto I
J:
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < l {
		j = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l + 1
	if l == 1073741823 {
		j = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	if l != 0 {
		j = g
		goto a
	}
	x = g
	goto m
}
func Fn12238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ad, b, ae, v, w, z, af, ag, h, q, ah, ai, aj, r, A int32
	var e, ak, B, al, C, am, s, an, ao, ap, D, E, aq, d, k, ar int32
	var F, as, G, at, au, av, aw, H, ax, ay, az, I, J, c, K, L int32
	var aA, aB, aC, aD, N, O, P, i, Q, aE, R, aF, S, aG, aH, f int32
	var T, aI, U, aJ, V, aK, aL, g, W, X, l, x, j, n, o, Y int32
	var Z, t, u, aa, ab, ac, p int32
	var aM int64
	var aN float64
	_, _ = aj, ap
	y = 0
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	ae = m.G1
	aM = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	if l3 == y {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto b
	}
	if v == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 78293
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 107070
	an = m.G16
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, s+106450, b)
	a = m.M
b:
	ac = m.G1
	Fn11792(m, ac+78230, 2273, ac+1278)
	a = m.M
	p = 0
c:
	m.G0 = b + 80
	return p
i:
	k = 0
	if d == k {
		n = k
		o = k
		goto d
	}
	ar = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[189])))
	as = m.G26
	if d == F {
		c = as
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	at = m.G27
	if G != at {
		goto q
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	av = m.G14
	aw = m.G26
	if au&1 != 0 {
		goto r
	}
	H = av
s:
	c = H
e:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	aA = m.G26
	if c == aA {
		goto k
	}
	aB = m.G14
	if c == aB {
		goto k
	}
	aC = m.G5
	if c != aC {
		goto t
	}
k:
	aD = m.G26
	P = base.B2i32(c == aD)
u:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if P == 0 {
		goto v
	}
	if 1073741823 < i {
		goto l
	}
	Q = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	aE = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[190])))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if S == 0 {
		goto w
	}
	aG = m.T0[S].(func(*base.Module, int32, int32) int32)(m, e, R)
	a = m.M
	f = aG
x:
	T = 0
	if f != 0 {
		goto y
	}
	n = T
	o = T
d:
	Fn11751(m, o)
	a = m.M
	Fn11751(m, n)
	a = m.M
	Y = m.G1
	Fn11792(m, Y+78230, 2275, Y+1278)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z == 0 {
		p = k
		goto c
	}
	t = Z
	u = k
z:
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aa {
		p = u
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ab
	if ab != 0 {
		p = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	p = u
	goto c
A:
	aq = m.Env.PyObject_GetAttr(m, e, B)
	a = m.M
	d = aq
	goto i
B:
	if h == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	if E != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
f:
	ak = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[188])))
	al = *(*int32)(unsafe.Add(a, uint32(e)+4))
	C = *(*int32)(unsafe.Add(a, uint32(al)+72))
	if C == 0 {
		goto A
	}
	am = m.T0[C].(func(*base.Module, int32, int32) int32)(m, e, B)
	a = m.M
	d = am
	goto i
g:
	if l2 != 1 {
		goto p
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	e = r
	goto f
h:
	af = m.G1
	ag = Fn11978(m, l3, l1+l2<<2, b+64, b+76, l2, v, af+78293)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ag < 0 {
		goto B
	}
	if l2 != 0 {
		e = h
		goto f
	}
	if h != 0 {
		e = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 78293
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 107070
	ah = m.G16
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, q+106450, b+32)
	a = m.M
	goto b
o:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < z {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = z + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto h
q:
	ax = m.G25
	if G != ax {
		goto E
	}
	aN = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ay = m.G14
	az = m.G26
	if base.F64_eq(aN, float64(0)) != 0 {
		goto F
	}
	I = ay
G:
	c = I
	goto e
r:
	H = aw
	goto s
E:
	J = m.Env.PyObject_RichCompare(m, d, F, int32(2))
	a = m.M
	if J != 0 {
		c = J
		goto e
	}
	n = 0
	o = d
	goto d
F:
	I = az
	goto G
t:
	N = 0
	O = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if O < N {
		n = c
		o = N
		goto d
	}
	P = O
	goto u
a:
	t = e
	u = j
	goto z
m:
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	j = x
	goto a
y:
	aI = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[191])))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aJ)+72))
	if V == 0 {
		goto H
	}
	aK = m.T0[V].(func(*base.Module, int32, int32) int32)(m, f, U)
	a = m.M
	g = aK
I:
	if g != 0 {
		goto J
	}
	n = f
	o = 0
	goto d
v:
	if 1073741823 < i {
		j = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i + 1
	if i == 1073741823 {
		j = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i == 0 {
		x = c
		goto m
	}
	j = c
	goto a
w:
	aH = m.Env.PyObject_GetAttr(m, e, R)
	a = m.M
	f = aH
	goto x
H:
	aL = m.Env.PyObject_GetAttr(m, f, U)
	a = m.M
	g = aL
	goto I
J:
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < l {
		j = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l + 1
	if l == 1073741823 {
		j = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	if l != 0 {
		j = g
		goto a
	}
	x = g
	goto m
}
