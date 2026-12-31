//go:build !arm64 && !amd64

package p134

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p133"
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 80673
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 107542
	aq = m.G16
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, o+106922, b)
	a = m.M
b:
	ag = m.G1
	Fn619(m, ag+80652, 138, ag+2155)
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
	Fn619(m, ad+80652, 139, ad+2155)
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
	ak = Fn705(m, l3, l1+l2<<2, b+56, b+52, l2, r, aj+80673)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 80673
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 107542
	al = m.G16
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+106922, b+32)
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
func Fn956(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, B, ai, s, t, C, u, D, v, aj, ak, E, al, j, F int32
	var w, am, k, an, ao, ap, l, G, H, n, I, x, y, J, aq, o int32
	var K, d, c, z, L, A, ar, e, N, as, at, f, O, P, Q, R int32
	var au, av, p, q, S, h, aw, T, U, V, ax, ay, az, r, W, X int32
	var Y, Z, aa, ab, ac, g, ad, ae, af, ag, i int32
	var aA int64
	_, _, _ = ap, aw, az
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	B = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aA = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aA
	if l3 == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto f
	}
	if s == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 29388
	aw = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	T = h + 7868
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	if l2 < 1 {
		goto t
	}
	U = 2
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	if l2 < 1 {
		goto v
	}
	V = h + 29282
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	ax = m.G16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, h+106922, b)
	a = m.M
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < W {
		goto g
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = X
	if X != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	Y = m.G1
	Fn780(m, Y+29351, 183, Y+2244)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
d:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto k
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if d == 0 {
		i = g
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		i = g
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		i = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = g
	goto c
a:
	ac = m.G1
	Fn780(m, ac+29351, 184, ac+2244)
	a = m.M
	g = 0
	goto d
l:
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto a
x:
	if 1073741823 < A {
		goto a
	}
	aa = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto a
	}
	ab = c
	goto l
y:
	if 1073741823 < q {
		goto a
	}
	Z = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z == 0 {
		ab = f
		goto l
	}
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		A = z
		goto z
	}
	L = z + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	A = L
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	ar = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[9])))
	if e == 0 {
		goto x
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = N + 1
A:
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[10])))
	f = m.Env.PyObject_VectorcallMethod(m, at, b+56, int32(-2147483647), e)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto m
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto n
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if f == 0 {
		goto a
	}
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[11])))
	p = m.Env.PyUnicode_Join(m, av, f)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if p == 0 {
		goto y
	}
	if 1073741823 < q {
		g = p
		goto d
	}
	S = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		g = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = p
	goto d
h:
	switch l2 + -1 {
	case 0:
		x = 0
		goto o
	case 1:
		goto B
	default:
		goto q
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = H
	if H != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
i:
	v = 0
	aj = m.G1
	ak = Fn927(m, l3, l1+l2<<2, b+56, v, b+72, l2, s, aj+29388, v)
	a = m.M
	if ak < v {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E != 0 {
		w = E
		goto C
	}
	al = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[8])))
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < F {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = F + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	w = j
C:
	if l2 != 0 {
		d = w
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if am != 0 {
		d = w
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 29388
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 107542
	an = m.G16
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, k+106922, b+32)
	a = m.M
	goto f
j:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	goto i
p:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto j
o:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	if x != 0 {
		d = x
		goto e
	}
	aq = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[8])))
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < K {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = K + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	d = o
	goto e
B:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < I {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = I + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	x = n
	goto o
r:
	T = h + 8549
	goto s
t:
	U = 1
	goto u
v:
	V = h + 107542
	goto w
}
func Fn981(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, af, b, ag, w, x, E, y, ah, ai, j, s, aj, ak, al, t int32
	var F, d, z, A, h, u, am, an, ao, G, H, ap, I, aq, J, ar int32
	var as, c, K, L, at, k, au, av, B, aw, ax, ay, e, N, az, aA int32
	var aB, aC, aD, C, O, P, Q, aE, l, R, S, T, v, i, aF, U int32
	var aG, V, aH, aI, n, W, X, Y, Z, aa, o, p, q, ab, aJ, f int32
	var g, ac, ad, ae, r int32
	var aK int64
	_, _ = al, ao
	D = 0
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	ag = m.G1
	aK = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	if l3 == D {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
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
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 69920
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 107542
	am = m.G16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, u+106922, b)
	a = m.M
a:
	ae = m.G1
	Fn780(m, ae+69698, 334, ae+2244)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
b:
	if f == 0 {
		r = g
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		r = g
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		r = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	r = g
	goto e
c:
	Fn746(m, o)
	a = m.M
	Fn746(m, p)
	a = m.M
	ab = m.G1
	Fn780(m, ab+69698, q, ab+2244)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = aJ
	g = A
	goto b
d:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto j
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if l == 0 {
		goto q
	}
	T = 337
	v = 0
	i = Fn948(m, d, v, v)
	a = m.M
	if i != 0 {
		goto r
	}
	o = v
	p = 0
	q = T
	goto c
s:
	aE = m.Env.PyUnicode_Equal(m, c, k)
	a = m.M
	l = base.B2i32(aE != 0)
	goto d
t:
	az = m.G26
	if e == az {
		goto k
	}
	aA = m.G14
	if e == aA {
		goto k
	}
	aB = m.G5
	if e != aB {
		goto u
	}
k:
	aC = m.G26
	C = base.B2i32(e == aC)
v:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto l
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	Q = 0
	if C < Q {
		o = Q
		p = c
		q = z
		goto c
	}
	l = C
	goto d
m:
	o = 0
	p = N
	q = z
	goto c
w:
	ap = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[13])))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	if J == 0 {
		goto x
	}
	ar = m.T0[J].(func(*base.Module, int32, int32) int32)(m, h, I)
	a = m.M
	c = ar
y:
	if c != 0 {
		goto z
	}
	o = h
	p = 0
	q = z
	goto c
A:
	if j == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
f:
	z = 336
	A = 0
	h = Fn948(m, d, A, A)
	a = m.M
	if h != 0 {
		goto w
	}
	N = 0
	goto m
h:
	if l2 != 1 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	d = t
	goto f
i:
	y = 0
	ah = m.G1
	ai = Fn927(m, l3, l1+l2<<2, b+64, y, b+76, l2, w, ah+69920, y)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ai < y {
		goto A
	}
	if l2 != 0 {
		d = j
		goto f
	}
	if j != 0 {
		d = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 69920
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 107542
	aj = m.G16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, s+106922, b+32)
	a = m.M
	goto a
o:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto i
x:
	as = m.Env.PyObject_GetAttr(m, h, I)
	a = m.M
	c = as
	goto y
z:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		goto n
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	at = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[14])))
	au = m.G5
	if k != au {
		goto D
	}
	av = m.G5
	if c == av {
		l = 1
		goto d
	}
g:
	e = m.Env.PyObject_RichCompare(m, c, k, int32(2))
	a = m.M
	if e != 0 {
		goto t
	}
	N = c
	goto m
D:
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = m.G25
	if B == aw {
		goto g
	}
	ax = m.G27
	if B != ax {
		goto E
	}
	if c != k {
		goto g
	}
	l = 1
	goto d
E:
	ay = m.G33
	if B != ay {
		goto g
	}
	if c != k {
		goto s
	}
	l = 1
	goto d
u:
	aD = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	C = aD
	goto v
q:
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		f = d
		g = Y
		goto b
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	f = d
	g = aa
	goto b
r:
	aF = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[15])))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if V == 0 {
		goto F
	}
	aH = m.T0[V].(func(*base.Module, int32, int32) int32)(m, i, U)
	a = m.M
	n = aH
G:
	if n == 0 {
		o = v
		p = i
		q = T
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if W <= 1073741823 {
		goto H
	}
	f = d
	g = n
	goto b
F:
	aI = m.Env.PyObject_GetAttr(m, i, U)
	a = m.M
	n = aI
	goto G
H:
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		f = d
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	f = d
	g = n
	goto b
}
func Fn1002(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, af, b, ag, w, x, E, y, ah, ai, j, s, aj, ak, al, t int32
	var F, d, z, A, h, u, am, an, ao, G, H, ap, I, aq, J, ar int32
	var as, c, K, L, at, k, au, av, B, aw, ax, ay, e, N, az, aA int32
	var aB, aC, aD, C, O, P, Q, aE, l, R, S, T, v, i, aF, U int32
	var aG, V, aH, aI, n, W, X, Y, Z, aa, o, p, q, ab, aJ, f int32
	var g, ac, ad, ae, r int32
	var aK int64
	_, _ = al, ao
	D = 0
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	ag = m.G1
	aK = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	if l3 == D {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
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
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 69920
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 107542
	am = m.G16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, u+106922, b)
	a = m.M
a:
	ae = m.G1
	Fn780(m, ae+69608, 482, ae+2244)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
b:
	if f == 0 {
		r = g
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		r = g
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		r = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	r = g
	goto e
c:
	Fn746(m, o)
	a = m.M
	Fn746(m, p)
	a = m.M
	ab = m.G1
	Fn780(m, ab+69608, q, ab+2244)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = aJ
	g = A
	goto b
d:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto j
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if l == 0 {
		goto q
	}
	T = 485
	v = 0
	i = Fn948(m, d, v, v)
	a = m.M
	if i != 0 {
		goto r
	}
	o = v
	p = 0
	q = T
	goto c
s:
	aE = m.Env.PyUnicode_Equal(m, c, k)
	a = m.M
	l = base.B2i32(aE != 0)
	goto d
t:
	az = m.G26
	if e == az {
		goto k
	}
	aA = m.G14
	if e == aA {
		goto k
	}
	aB = m.G5
	if e != aB {
		goto u
	}
k:
	aC = m.G26
	C = base.B2i32(e == aC)
v:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto l
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	Q = 0
	if C < Q {
		o = Q
		p = c
		q = z
		goto c
	}
	l = C
	goto d
m:
	o = 0
	p = N
	q = z
	goto c
w:
	ap = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[13])))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	if J == 0 {
		goto x
	}
	ar = m.T0[J].(func(*base.Module, int32, int32) int32)(m, h, I)
	a = m.M
	c = ar
y:
	if c != 0 {
		goto z
	}
	o = h
	p = 0
	q = z
	goto c
A:
	if j == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
f:
	z = 484
	A = 0
	h = Fn948(m, d, A, A)
	a = m.M
	if h != 0 {
		goto w
	}
	N = 0
	goto m
h:
	if l2 != 1 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	d = t
	goto f
i:
	y = 0
	ah = m.G1
	ai = Fn927(m, l3, l1+l2<<2, b+64, y, b+76, l2, w, ah+69920, y)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ai < y {
		goto A
	}
	if l2 != 0 {
		d = j
		goto f
	}
	if j != 0 {
		d = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 69920
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 107542
	aj = m.G16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, s+106922, b+32)
	a = m.M
	goto a
o:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto i
x:
	as = m.Env.PyObject_GetAttr(m, h, I)
	a = m.M
	c = as
	goto y
z:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		goto n
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	at = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[16])))
	au = m.G5
	if k != au {
		goto D
	}
	av = m.G5
	if c == av {
		l = 1
		goto d
	}
g:
	e = m.Env.PyObject_RichCompare(m, c, k, int32(2))
	a = m.M
	if e != 0 {
		goto t
	}
	N = c
	goto m
D:
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = m.G25
	if B == aw {
		goto g
	}
	ax = m.G27
	if B != ax {
		goto E
	}
	if c != k {
		goto g
	}
	l = 1
	goto d
E:
	ay = m.G33
	if B != ay {
		goto g
	}
	if c != k {
		goto s
	}
	l = 1
	goto d
u:
	aD = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	C = aD
	goto v
q:
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		f = d
		g = Y
		goto b
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	f = d
	g = aa
	goto b
r:
	aF = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[15])))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if V == 0 {
		goto F
	}
	aH = m.T0[V].(func(*base.Module, int32, int32) int32)(m, i, U)
	a = m.M
	n = aH
G:
	if n == 0 {
		o = v
		p = i
		q = T
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if W <= 1073741823 {
		goto H
	}
	f = d
	g = n
	goto b
F:
	aI = m.Env.PyObject_GetAttr(m, i, U)
	a = m.M
	n = aI
	goto G
H:
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		f = d
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	f = d
	g = n
	goto b
}
func Fn1005(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, af, b, ag, w, x, E, y, ah, ai, j, s, aj, ak, al, t int32
	var F, d, z, A, h, u, am, an, ao, G, H, ap, I, aq, J, ar int32
	var as, c, K, L, at, k, au, av, B, aw, ax, ay, e, N, az, aA int32
	var aB, aC, aD, C, O, P, Q, aE, l, R, S, T, v, i, aF, U int32
	var aG, V, aH, aI, n, W, X, Y, Z, aa, o, p, q, ab, aJ, f int32
	var g, ac, ad, ae, r int32
	var aK int64
	_, _ = al, ao
	D = 0
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	ag = m.G1
	aK = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	if l3 == D {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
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
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 62925
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 107542
	am = m.G16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, u+106922, b)
	a = m.M
a:
	ae = m.G1
	Fn780(m, ae+62773, 495, ae+2244)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
b:
	if f == 0 {
		r = g
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		r = g
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		r = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	r = g
	goto e
c:
	Fn746(m, o)
	a = m.M
	Fn746(m, p)
	a = m.M
	ab = m.G1
	Fn780(m, ab+62773, q, ab+2244)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = aJ
	g = A
	goto b
d:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto j
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if l == 0 {
		goto q
	}
	T = 498
	v = 0
	i = Fn948(m, d, v, v)
	a = m.M
	if i != 0 {
		goto r
	}
	o = v
	p = 0
	q = T
	goto c
s:
	aE = m.Env.PyUnicode_Equal(m, c, k)
	a = m.M
	l = base.B2i32(aE != 0)
	goto d
t:
	az = m.G26
	if e == az {
		goto k
	}
	aA = m.G14
	if e == aA {
		goto k
	}
	aB = m.G5
	if e != aB {
		goto u
	}
k:
	aC = m.G26
	C = base.B2i32(e == aC)
v:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto l
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	Q = 0
	if C < Q {
		o = Q
		p = c
		q = z
		goto c
	}
	l = C
	goto d
m:
	o = 0
	p = N
	q = z
	goto c
w:
	ap = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[13])))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	if J == 0 {
		goto x
	}
	ar = m.T0[J].(func(*base.Module, int32, int32) int32)(m, h, I)
	a = m.M
	c = ar
y:
	if c != 0 {
		goto z
	}
	o = h
	p = 0
	q = z
	goto c
A:
	if j == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
f:
	z = 497
	A = 0
	h = Fn948(m, d, A, A)
	a = m.M
	if h != 0 {
		goto w
	}
	N = 0
	goto m
h:
	if l2 != 1 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	d = t
	goto f
i:
	y = 0
	ah = m.G1
	ai = Fn927(m, l3, l1+l2<<2, b+64, y, b+76, l2, w, ah+62925, y)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ai < y {
		goto A
	}
	if l2 != 0 {
		d = j
		goto f
	}
	if j != 0 {
		d = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 62925
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 107542
	aj = m.G16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, s+106922, b+32)
	a = m.M
	goto a
o:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto i
x:
	as = m.Env.PyObject_GetAttr(m, h, I)
	a = m.M
	c = as
	goto y
z:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		goto n
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	at = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[16])))
	au = m.G5
	if k != au {
		goto D
	}
	av = m.G5
	if c == av {
		l = 1
		goto d
	}
g:
	e = m.Env.PyObject_RichCompare(m, c, k, int32(2))
	a = m.M
	if e != 0 {
		goto t
	}
	N = c
	goto m
D:
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = m.G25
	if B == aw {
		goto g
	}
	ax = m.G27
	if B != ax {
		goto E
	}
	if c != k {
		goto g
	}
	l = 1
	goto d
E:
	ay = m.G33
	if B != ay {
		goto g
	}
	if c != k {
		goto s
	}
	l = 1
	goto d
u:
	aD = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	C = aD
	goto v
q:
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		f = d
		g = Y
		goto b
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	f = d
	g = aa
	goto b
r:
	aF = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[17])))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if V == 0 {
		goto F
	}
	aH = m.T0[V].(func(*base.Module, int32, int32) int32)(m, i, U)
	a = m.M
	n = aH
G:
	if n == 0 {
		o = v
		p = i
		q = T
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if W <= 1073741823 {
		goto H
	}
	f = d
	g = n
	goto b
F:
	aI = m.Env.PyObject_GetAttr(m, i, U)
	a = m.M
	n = aI
	goto G
H:
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		f = d
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	f = d
	g = n
	goto b
}
func Fn1008(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, aa, b, ab, s, t, y, u, ac, ad, f, k, ae, af, ag, l int32
	var z, e, g, ah, ai, aj, n, ak, al, am, A, B, C, D, E, o int32
	var v, an, ao, ap, F, G, aq, ar, d, H, I, as, J, at, K, au int32
	var av, c, p, L, N, O, aw, ax, h, P, w, Q, R, S, ay, az int32
	var q, r, T, U, V, W, i, X, Y, Z, j int32
	var aA int64
	_, _ = ag, am
	x = 0
	aa = m.G0
	b = aa - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	ab = m.G1
	aA = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	if l3 == x {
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
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 50374
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 107542
	ak = m.G16
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, n+106922, b)
	a = m.M
b:
	Z = m.G1
	Fn780(m, Z+50249, 521, Z+2244)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
d:
	if e == 0 {
		j = i
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		j = i
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = i
	goto c
a:
	W = m.G1
	Fn780(m, W+50249, 523, W+2244)
	a = m.M
	i = 0
	goto d
n:
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = C + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	D = b + 68
	E = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[18])))
	v = *(*int32)(unsafe.Add(a, uint32(o)+4))
	an = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[19])))
	if v != an {
		goto p
	}
	F = 24
q:
	G = *(*int32)(unsafe.Add(a, uint32(o+F)))
	if G == 0 {
		goto i
	}
	aq = m.T0[G].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, D, -2147483646, 0)
	a = m.M
	d = aq
r:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto j
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if d == 0 {
		goto a
	}
	as = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[20])))
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	K = *(*int32)(unsafe.Add(a, uint32(at)+72))
	if K == 0 {
		goto s
	}
	au = m.T0[K].(func(*base.Module, int32, int32) int32)(m, d, J)
	a = m.M
	c = au
t:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto u
	}
	if 1073741823 < p {
		goto k
	}
	L = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
v:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	h = m.Env.PyObject_VectorcallMethod(m, ax, b+64, int32(-2147483647), O)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto f
	}
	w = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		R = w
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto f
	}
	R = Q
w:
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	if h == 0 {
		goto a
	}
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[8])))
	q = m.Env.PyUnicode_Join(m, az, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if q == 0 {
		goto x
	}
	if 1073741823 < r {
		i = q
		goto d
	}
	T = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T != 0 {
		i = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = q
	goto d
y:
	if f == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto n
	}
	ah = m.G1
	ai = m.G6
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+53058)
	a = m.M
	goto a
g:
	if l2 != 1 {
		goto m
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto e
h:
	u = 0
	ac = m.G1
	ad = Fn927(m, l3, l1+l2<<2, b+64, u, b+60, l2, s, ac+50374, u)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ad < u {
		goto y
	}
	if l2 != 0 {
		e = f
		goto e
	}
	if f != 0 {
		e = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 50374
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 107542
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+106922, b+32)
	a = m.M
	goto b
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < y {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = y + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	goto h
i:
	ar = m.Env.PyObject_VectorcallDict(m, o, D, int32(-2147483646), int32(0))
	a = m.M
	d = ar
	goto r
p:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(v)+85)))
	if ao&8 == 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(v)+28))
	F = ap
	goto q
s:
	av = m.Env.PyObject_GetAttr(m, d, J)
	a = m.M
	c = av
	goto t
u:
	if 1073741823 < p {
		goto a
	}
	V = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
x:
	if 1073741823 < r {
		goto a
	}
	U = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
}
func Fn1027(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, aa, b, ab, s, t, y, u, ac, ad, f, k, ae, af, ag, l int32
	var z, e, g, ah, ai, aj, n, ak, al, am, A, B, C, D, E, o int32
	var v, an, ao, ap, F, G, aq, ar, d, H, I, as, J, at, K, au int32
	var av, c, p, L, N, O, aw, ax, h, P, w, Q, R, S, ay, az int32
	var q, r, T, U, V, W, i, X, Y, Z, j int32
	var aA int64
	_, _ = ag, am
	x = 0
	aa = m.G0
	b = aa - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	ab = m.G1
	aA = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	if l3 == x {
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
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 50374
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 107542
	ak = m.G16
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, n+106922, b)
	a = m.M
b:
	Z = m.G1
	Fn780(m, Z+50290, 668, Z+2244)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
d:
	if e == 0 {
		j = i
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		j = i
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = i
	goto c
a:
	W = m.G1
	Fn780(m, W+50290, 670, W+2244)
	a = m.M
	i = 0
	goto d
n:
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = C + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	D = b + 68
	E = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[18])))
	v = *(*int32)(unsafe.Add(a, uint32(o)+4))
	an = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[19])))
	if v != an {
		goto p
	}
	F = 24
q:
	G = *(*int32)(unsafe.Add(a, uint32(o+F)))
	if G == 0 {
		goto i
	}
	aq = m.T0[G].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, D, -2147483646, 0)
	a = m.M
	d = aq
r:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto j
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if d == 0 {
		goto a
	}
	as = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[20])))
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	K = *(*int32)(unsafe.Add(a, uint32(at)+72))
	if K == 0 {
		goto s
	}
	au = m.T0[K].(func(*base.Module, int32, int32) int32)(m, d, J)
	a = m.M
	c = au
t:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto u
	}
	if 1073741823 < p {
		goto k
	}
	L = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
v:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	h = m.Env.PyObject_VectorcallMethod(m, ax, b+64, int32(-2147483647), O)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto f
	}
	w = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		R = w
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto f
	}
	R = Q
w:
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	if h == 0 {
		goto a
	}
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[8])))
	q = m.Env.PyUnicode_Join(m, az, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if q == 0 {
		goto x
	}
	if 1073741823 < r {
		i = q
		goto d
	}
	T = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T != 0 {
		i = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = q
	goto d
y:
	if f == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto n
	}
	ah = m.G1
	ai = m.G6
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+53058)
	a = m.M
	goto a
g:
	if l2 != 1 {
		goto m
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto e
h:
	u = 0
	ac = m.G1
	ad = Fn927(m, l3, l1+l2<<2, b+64, u, b+60, l2, s, ac+50374, u)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ad < u {
		goto y
	}
	if l2 != 0 {
		e = f
		goto e
	}
	if f != 0 {
		e = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 50374
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 107542
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+106922, b+32)
	a = m.M
	goto b
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < y {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = y + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	goto h
i:
	ar = m.Env.PyObject_VectorcallDict(m, o, D, int32(-2147483646), int32(0))
	a = m.M
	d = ar
	goto r
p:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(v)+85)))
	if ao&8 == 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(v)+28))
	F = ap
	goto q
s:
	av = m.Env.PyObject_GetAttr(m, d, J)
	a = m.M
	c = av
	goto t
u:
	if 1073741823 < p {
		goto a
	}
	V = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
x:
	if 1073741823 < r {
		goto a
	}
	U = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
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
	ao = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	aK = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[23])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 76205
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29282
	ar = m.G16
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, o+106922, b)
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
	Fn780(m, am+76140, 878, am+2244)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 76205
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 29282
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, r+106922, b+32)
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
	T = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[24])))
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
	Fn780(m, ac+76140, 880, ac+2244)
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
	av = Fn927(m, l3, G, b+56, z, b+72, l2, n, au+76205, z)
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
	aq = Fn927(m, l3, G, b+56, w, b+72, l2, n, ap+76205, w)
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
	aJ = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[12])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 107542
	at = m.G16
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, q+106922, b)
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
	G = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[26])))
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
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[27])))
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
	C = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[25])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 107542
	an = m.G16
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, o+106922, b+32)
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
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[28])))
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
	N = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[13])))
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
	w = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[29])))
	if 7 < w {
		goto w
	}
	aw = *(*int32)(unsafe.Add(a, uint32(am)+16))
	if aw != 104 {
		goto w
	}
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[29]))) = w + 1
	*(*int32)(unsafe.Add(a, uint32(an+924516+w<<2+1176))) = l0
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
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aE = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[31])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 26102
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29282
	al = m.G16
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+106922, b)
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
	Fn1914(m, ag+26069, 123, ag+2217)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 26102
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 29282
	aB = m.G16
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, o+106922, b+32)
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
	K = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[32])))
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
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[33])))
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
	ap = Fn2001(m, l3, A, b+56, b+72, l2, k, ao+26102)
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
	ak = Fn2001(m, l3, A, b+56, b+72, l2, k, aj+26102)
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
	Fn1914(m, X+26069, 124, X+2217)
	a = m.M
	g = 0
	goto l
}
func Fn2038(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ar, b, u, v, w, as, at, d, x, y, l, au, av, aw, ax, z int32
	var A, B, C, D, E, F, G, ay, p, az, i, H, I, aA, aB, aC int32
	var J, f, aD, K, aE, L, aF, aG, c, N, O, g, P, aH, aI, aJ int32
	var Q, R, S, T, j, aK, aL, q, r, U, V, W, X, h, k, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, aM, aN, aO, s, ak int32
	var al, n, am, an, t, ao, ap, e, aq, o int32
	_, _ = aJ, aO
	ar = m.G0
	b = ar - 32
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < v {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
q:
	w = *(*int32)(unsafe.Add(a, uint32(u)+88))
	if w == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	d = m.Env.PyObject_VectorcallMethod(m, at, b+20, int32(-2147483646), int32(0))
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < x {
		goto f
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	if y != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
f:
	l = 333
	if d == 0 {
		e = l
		goto a
	}
	au = m.G26
	if d == au {
		goto g
	}
	av = m.G14
	if d == av {
		goto g
	}
	aw = m.G5
	if d != aw {
		goto s
	}
g:
	ax = m.G26
	A = base.B2i32(d == ax)
t:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto h
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	if A != 0 {
		goto u
	}
	D = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < E {
		o = D
		goto c
	}
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(F))) = E + 1
	o = F
c:
	m.G0 = b + 32
	return o
a:
	aq = m.G1
	Fn1914(m, aq+57895, e, aq+2217)
	a = m.M
	o = 0
	goto c
d:
	t = 335
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		e = t
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		e = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = t
	goto a
b:
	e = 335
	goto a
i:
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < am {
		goto j
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = an
	if an != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	if c != 0 {
		goto d
	}
	goto b
r:
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 39125
	aM = m.G17
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, aj+67918, b)
	a = m.M
	s = 333
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ak {
		e = s
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = al
	if al != 0 {
		e = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	e = s
	goto a
v:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		e = l
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		e = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = l
	goto a
s:
	z = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if z < 0 {
		goto v
	}
	A = z
	goto t
u:
	G = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[35])))
	p = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[36])))
	az = *(*int32)(unsafe.Add(a, uint32(p)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, ay, p, az)
	a = m.M
	if i == 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < H {
		f = i
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = H + 1
	f = i
k:
	aD = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[37])))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aE)+72))
	if L == 0 {
		goto x
	}
	aF = m.T0[L].(func(*base.Module, int32, int32) int32)(m, f, K)
	a = m.M
	c = aF
y:
	if c == 0 {
		n = f
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		goto l
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	g = *(*int32)(unsafe.Add(a, uint32(u)+88))
	if g != 0 {
		goto z
	}
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = P + 39125
	aH = m.G17
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, P+67918, b+16)
	a = m.M
	goto d
w:
	I = m.Env.PyErr_Occurred(m)
	a = m.M
	if I == 0 {
		goto A
	}
	aA = m.G20
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_GivenExceptionMatches(m, I, aB)
	a = m.M
	if aC == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
A:
	J = Fn1917(m, p)
	a = m.M
	if J == 0 {
		goto b
	}
	f = J
	goto k
x:
	aG = m.Env.PyObject_GetAttr(m, f, K)
	a = m.M
	c = aG
	goto y
z:
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
B:
	R = m.Env.PyObject_Size(m, g)
	a = m.M
	if R == -1 {
		n = g
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		goto m
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	j = m.Env.PyLong_FromSsize_t(m, R)
	a = m.M
	if j == 0 {
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = m.G32
	if aK == aL {
		goto C
	}
	h = 0
	k = c
	Y = b + 24
	Z = -2147483646
D:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	aa = Fn1906(m, k, Y, Z)
	a = m.M
	if h == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto e
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
e:
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	if ae != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < af {
		goto o
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ag
	if ag != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	if aa == 0 {
		goto b
	}
	o = aa
	goto c
C:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < U {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = U + 1
E:
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < V {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = V + 1
F:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto p
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	h = r
	k = q
	Y = b + 20
	Z = 3
	goto D
}
func Fn3197(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, Z, b, aa, r, s, v, ab, ac, e, k, ad, ae, af, l, w int32
	var c, x, y, ag, t, ah, i, z, n, ai, aj, ak, A, B, C, al int32
	var am, an, D, g, E, ao, ap, d, F, G, H, I, J, h, aq, o int32
	var ar, K, as, at, L, au, N, O, P, Q, R, S, T, U, av, j int32
	var p, V, f, W, X, Y, q int32
	var aw int64
	_, _ = af, ak
	u = 0
	Z = m.G0
	b = Z - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	aa = m.G1
	aw = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	if l3 == u {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto a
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 98705
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 107542
	ai = m.G16
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, n+106922, b)
	a = m.M
a:
	Y = m.G1
	Fn3061(m, Y+98693, 372, Y+1860)
	a = m.M
	q = 0
d:
	m.G0 = b + 80
	return q
b:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		q = f
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		q = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = f
	goto d
e:
	if 1073741823 < p {
		f = j
		goto b
	}
	V = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		f = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = j
	goto b
i:
	U = m.G1
	Fn3061(m, U+98693, T, U+1860)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	j = 0
	p = av
	goto e
j:
	f = 0
	goto b
r:
	S = m.G1
	Fn3061(m, S+98693, 374, S+1860)
	a = m.M
	goto j
k:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto l
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	R = m.G1
	Fn3061(m, R+98693, 374, R+1860)
	a = m.M
	goto j
f:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	E = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	d = m.Env.PyObject_VectorcallMethod(m, ap, b+64, int32(-2147483645), int32(0))
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto m
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto n
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if d == 0 {
		goto r
	}
	J = m.Env.PyObject_Size(m, d)
	a = m.M
	if J != -1 {
		goto s
	}
	T = 375
	goto i
t:
	C = m.Env.PyErr_Occurred(m)
	a = m.M
	if C == 0 {
		goto u
	}
	al = m.G20
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_GivenExceptionMatches(m, C, am)
	a = m.M
	if an == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
u:
	D = Fn3064(m, t)
	a = m.M
	if D == 0 {
		goto k
	}
	g = D
	goto f
v:
	if e == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
c:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = x + 1
w:
	y = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[39])))
	t = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[40])))
	ah = *(*int32)(unsafe.Add(a, uint32(t)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, ag, t, ah)
	a = m.M
	if i == 0 {
		goto t
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		g = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
	g = i
	goto f
g:
	if l2 != 1 {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		c = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
	c = l
	goto c
h:
	ab = m.G1
	ac = Fn3150(m, l3, l1+l2<<2, b+64, b+60, l2, r, ab+98705)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ac < 0 {
		goto v
	}
	if l2 != 0 {
		c = e
		goto c
	}
	if e != 0 {
		c = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 98705
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 107542
	ad = m.G16
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, k+106922, b+32)
	a = m.M
	goto a
p:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < v {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = v + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	goto h
s:
	if 2 < J {
		goto y
	}
	h = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if h != 0 {
		goto z
	}
	T = 376
	goto i
y:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if N <= 1073741823 {
		goto A
	}
	f = d
	goto b
z:
	aq = m.G5
	o = *(*int32)(unsafe.Add(a, uint32(aq)))
	if o < 1073741824 {
		goto B
	}
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ar
o:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = at
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
C:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = c
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	j = h
	p = au
	goto e
B:
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(K))) = o + 1
	if o == 1073741823 {
		goto o
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = o + 2
	goto o
A:
	O = N + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	j = d
	p = O
	goto e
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
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 98732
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
	Fn3396(m, aw+37302, 95, aw+2957)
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
	aM = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[43])))
	x = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[44])))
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
func Fn3533(m *base.Module) int32 {
	a := m.M
	var Y, b, n, o, p, Z, q, r, aa, s, g, ab, t, u, ac, v int32
	var w, ad, x, y, ae, z, h, af, ag, A, c, ah, ai, aj, ak, al int32
	var am, an, B, d, ao, ap, aq, ar, as, at, C, D, au, E, i, av int32
	var aw, F, G, ax, H, I, ay, J, e, az, aA, aB, K, L, aC, N int32
	var j, aD, aE, O, k, aF, aG, P, Q, aH, R, f, aI, aJ, aK, S int32
	var l, aL, aM, T, U, V, aN, aO, W, X int32
	var aP, aQ, aR int64
	Y = m.G0
	b = Y - 32
	m.G0 = b
	n = m.G1
	aP = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b))) = aP
	o = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[46]))) = o
	if o == 0 {
		goto a
	}
	p = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	q = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[48]))) = q
	if q == 0 {
		goto a
	}
	r = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	s = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[50]))) = s
	if s == 0 {
		goto a
	}
	g = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	aQ = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b))) = aQ
	t = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[53]))) = t
	if t == 0 {
		goto a
	}
	u = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	v = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[55]))) = v
	if v == 0 {
		goto a
	}
	w = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	x = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[57]))) = x
	if x == 0 {
		goto a
	}
	y = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	z = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[59]))) = z
	if z == 0 {
		goto a
	}
	h = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	ag = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	A = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[62]))) = A
	if A == 0 {
		goto a
	}
	c = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = am
	an = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = an
	B = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[70]))) = B
	if B == 0 {
		goto a
	}
	d = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = as
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = at
	C = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71]))) = C
	if C == 0 {
		goto a
	}
	D = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	E = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[73]))) = E
	if E == 0 {
		goto a
	}
	i = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	aw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	F = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[76]))) = F
	if F == 0 {
		goto a
	}
	G = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	H = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[78]))) = H
	if H == 0 {
		goto a
	}
	I = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	J = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[80]))) = J
	if J == 0 {
		goto a
	}
	e = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b))) = az
	aA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	K = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[83]))) = K
	if K == 0 {
		goto a
	}
	L = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	N = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[85]))) = N
	if N == 0 {
		goto a
	}
	j = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE
	O = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[88]))) = O
	if O == 0 {
		goto a
	}
	k = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	P = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[91]))) = P
	if P == 0 {
		goto a
	}
	Q = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	R = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[93]))) = R
	if R == 0 {
		goto a
	}
	f = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aK
	S = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[94]))) = S
	if S == 0 {
		goto a
	}
	l = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aM
	T = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[97]))) = T
	if T == 0 {
		goto a
	}
	U = m.G1
	aR = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b))) = aR
	V = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[99]))) = V
	if V == 0 {
		goto a
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = aN
	aO = m.G1
	W = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[100]))) = W
	if W != 0 {
		X = 0
		goto b
	}
a:
	X = -1
b:
	m.G0 = b + 32
	return X
}
func Fn4026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, aa, b, ab, o, p, v, q, ac, ad, e, h, ae, af, ag, i int32
	var w, d, r, j, x, ah, ai, aj, k, ak, al, am, y, z, an, A int32
	var ao, B, ap, aq, c, C, D, E, ar, as, at, F, G, au, av, aw int32
	var ax, f, H, ay, az, l, I, J, K, L, N, O, P, Q, R, S int32
	var T, s, U, V, W, X, aA, t, n, Y, Z, g int32
	var aB int64
	_, _, _, _, _ = ag, aj, am, at, aw
	u = 0
	aa = m.G0
	b = aa - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	ab = m.G1
	aB = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aB
	if l3 == u {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto b
	}
	if o == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k + 38454
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k + 107542
	ak = m.G16
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, k+106922, b+48)
	a = m.M
b:
	Z = m.G1
	Fn3811(m, Z+38222, 5034, Z+1634)
	a = m.M
	g = 0
c:
	m.G0 = b + 128
	return g
g:
	if 1073741823 < t {
		g = n
		goto c
	}
	Y = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		g = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = n
	goto c
a:
	X = m.G1
	Fn3811(m, X+38222, 5035, X+1634)
	a = m.M
	if d != 0 {
		goto o
	}
	g = 0
	goto c
p:
	an = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[102])))
	ao = *(*int32)(unsafe.Add(a, uint32(j)+4))
	B = *(*int32)(unsafe.Add(a, uint32(ao)+72))
	if B == 0 {
		goto q
	}
	ap = m.T0[B].(func(*base.Module, int32, int32) int32)(m, j, A)
	a = m.M
	c = ap
r:
	if c == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = C + 1
s:
	D = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if D != 0 {
		goto t
	}
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E + 57257
	ar = m.G17
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, E+67918, b+16)
	a = m.M
h:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto a
	}
	s = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		V = s
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto a
	}
	V = U
u:
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
v:
	if e == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
d:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	j = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if j != 0 {
		goto p
	}
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 59616
	ah = m.G17
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, x+67918, b)
	a = m.M
	goto a
e:
	if l2 != 1 {
		goto n
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < w {
		d = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = w + 1
	d = i
	goto d
f:
	q = 0
	ac = m.G1
	ad = Fn3972(m, l3, l1+l2<<2, b+112, q, b+108, l2, o, ac+38454, q)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ad < q {
		goto v
	}
	if l2 != 0 {
		d = e
		goto d
	}
	if e != 0 {
		d = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h + 38454
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h + 107542
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, h+106922, b+80)
	a = m.M
	goto b
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < v {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = v + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	goto f
q:
	aq = m.Env.PyObject_GetAttr(m, j, A)
	a = m.M
	c = aq
	goto r
t:
	F = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if F == 0 {
		G = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 70416
		au = m.G17
		av = *(*int32)(unsafe.Add(a, uint32(au)))
		aw = m.Env.PyErr_Format(m, av, G+67918, b+32)
		a = m.M
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	ax = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[103])))
	if f == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = H + 1
x:
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[104])))
	l = m.Env.PyObject_VectorcallMethod(m, az, b+112, int32(-2147483645), f)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto i
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto k
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if l == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		goto l
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	if Q != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(R <= 1073741823) {
		g = d
		goto c
	}
	S = R + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	t = S
	n = d
	goto g
o:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	t = aA
	n = 0
	goto g
}
func Fn4987(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, g, j, B, k, l, c, C, D, n, o, p, q, b, r, E int32
	var d, F, G, H, I, J, h, s, t, e, u, v, w, x, y, z int32
	var f int32
	var A int64
	_ = C
	i = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[105])))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[106])))
	if j < 1 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if B != 16 {
		goto c
	}
	k = m.G1
	l = j + -1
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[106]))) = l
	c = *(*int32)(unsafe.Add(a, uint32(k+946612+l<<2)+3572))
	A = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(c))) = A
	C = m.Env.PyObject_Init(m, c, g)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	b = c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < r {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = r + 1
f:
	E = m.G2
	d = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[107])))
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[108])))
	H = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[109])))
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[110])))
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[111])))
	h = Fn4943(m, F, E+2552, G, b, H, I, J)
	a = m.M
	if h == 0 {
		e = b
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		f = h
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t == 0 {
		y = h
		z = b
		goto d
	}
	f = h
a:
	return f
d:
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	f = y
	goto a
b:
	u = m.G1
	Fn4659(m, u+35784, 642, u+1823)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		f = 0
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	x = 0
	if w != 0 {
		f = x
		goto a
	}
	y = x
	z = e
	goto d
c:
	D = *(*int32)(unsafe.Add(a, uint32(g)+152))
	n = m.T0[D].(func(*base.Module, int32, int32) int32)(m, g, 0)
	a = m.M
	if n != 0 {
		b = n
		goto e
	}
	o = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < p {
		e = o
		goto b
	}
	q = m.G5
	*(*int32)(unsafe.Add(a, uint32(q))) = p + 1
	e = q
	goto b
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
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 98732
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
	aN = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[112])))
	x = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[113])))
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
	Fn4659(m, ax+37302, 1505, ax+1823)
	a = m.M
	g = aw
	goto b
}
func Fn5053(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aw, q, ax, n, r, e, F, ay, az, aA, s, G, aB, aC, H, I int32
	var o, t, u, aD, J, x, b, v, f, aE, aF, K, aG, y, L, z int32
	var N, O, A, B, P, Q, aH, aI, aJ, R, S, T, U, V, W, X int32
	var w, Y, Z, aK, aa, C, aL, ab, aM, aN, d, D, ac, aO, E, aP int32
	var p, ad, ae, aQ, aR, aS, af, c, aT, ag, aU, ah, aV, aW, g, ai int32
	var aj, ak, al, am, an, ao, aX, ap, aY, aq, aZ, ar, a0, a1, as, h int32
	var i, j, k, a2, at, au, l, av int32
	_ = aA
	aw = m.G0
	q = aw - 16
	m.G0 = q
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if ax != 0 {
		av = 0
		goto p
	}
	n = 0
	if l2 == n {
		h = n
		i = n
		j = n
		k = n
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if e != 0 {
		goto q
	}
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(q))) = F + 98732
	ay = m.G43
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, F+10711, q)
	a = m.M
	s = 0
	h = s
	i = s
	j = s
	k = s
a:
	Fn4616(m, k)
	a = m.M
	Fn4616(m, j)
	a = m.M
	Fn4616(m, i)
	a = m.M
	Fn4616(m, h)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a2 == 0 {
		l = n
		goto b
	}
	at = 0
	Fn4949(m, at)
	a = m.M
	au = m.G1
	Fn4659(m, au+37302, 1543, au+1823)
	a = m.M
	l = at
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4670(m, l0)
	a = m.M
	av = l
p:
	m.G0 = q + 16
	return av
q:
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aB = m.G11
	if G == aB {
		goto r
	}
	aC = m.G13
	if G != aC {
		goto s
	}
r:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if H <= 1073741823 {
		goto t
	}
	x = 0
	b = e
	v = 0
e:
	f = x
u:
	if v != 0 {
		goto v
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aF = m.G11
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aE != aF {
		goto w
	}
	if K <= f {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = *(*int32)(unsafe.Add(a, uint32(aG+f<<2)))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if L < 1073741824 {
		O = L
		A = y
		goto f
	}
	B = y
g:
	W = f + 1
	X = B
x:
	w = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = X
	if w == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Y {
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = Z
	if Z != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
d:
	aK = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[114])))
	C = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	if ab == 0 {
		goto y
	}
	aM = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, C, aa)
	a = m.M
	d = aM
z:
	if d != 0 {
		goto A
	}
B:
	D = 0
	h = D
	i = D
	j = D
	k = b
	goto a
s:
	o = 0
	t = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if t == o {
		h = o
		i = o
		j = o
		k = o
		goto a
	}
	u = 0
	aD = *(*int32)(unsafe.Add(a, uint32(t)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aD)+112))
	if J == u {
		h = u
		i = u
		j = u
		k = t
		goto a
	}
	x = -1
	b = t
	v = J
	goto e
t:
	*(*int32)(unsafe.Add(a, uint32(e))) = H + 1
	I = 0
	x = I
	b = e
	v = I
	goto e
h:
	h = as
	i = 0
	j = d
	k = b
	goto a
i:
	as = 0
	goto h
j:
	aX = m.G26
	ap = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ap {
		goto C
	}
	aY = m.G26
	*(*int32)(unsafe.Add(a, uint32(aY))) = ap + 1
C:
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	aZ = m.G26
	if 1073741823 < aq {
		l = aZ
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	a0 = m.G26
	if ar != 0 {
		l = a0
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	a1 = m.G26
	l = a1
	goto b
A:
	ac = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[112])))
	E = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[115])))
	aP = *(*int32)(unsafe.Add(a, uint32(E)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, aO, E, aP)
	a = m.M
	if p == 0 {
		goto D
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ad {
		c = p
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ad + 1
	c = p
k:
	aT = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[116])))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if ah == 0 {
		goto E
	}
	aV = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, ag)
	a = m.M
	g = aV
F:
	if g != 0 {
		goto G
	}
	h = 0
	i = c
	j = d
	k = b
	goto a
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < R {
		goto l
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	if S != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
l:
	T = m.G14
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		l = T
		goto b
	}
	V = m.G14
	*(*int32)(unsafe.Add(a, uint32(V))) = U + 1
	l = V
	goto b
v:
	P = m.T0[v].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if P != 0 {
		W = f
		X = P
		goto x
	}
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto c
	}
	aH = m.G15
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = Fn4694(m, Q, aI)
	a = m.M
	if aJ == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
	B = A
	goto g
w:
	if K <= f {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+16+f<<2)))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		B = z
		goto g
	}
	O = N
	A = z
	goto f
y:
	aN = m.Env.PyObject_GetAttr(m, C, aa)
	a = m.M
	d = aN
	goto z
D:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto H
	}
	aQ = m.G20
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_GivenExceptionMatches(m, ae, aR)
	a = m.M
	if aS == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
H:
	af = Fn4666(m, E)
	a = m.M
	if af == 0 {
		goto i
	}
	c = af
	goto k
E:
	aW = m.Env.PyObject_GetAttr(m, c, ag)
	a = m.M
	g = aW
	goto F
G:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto m
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	ak = m.Env.PyObject_IsInstance(m, d, g)
	a = m.M
	if ak == -1 {
		as = g
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto n
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto o
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	if ak == 0 {
		f = W
		goto u
	}
	goto j
	goto j
}
func Fn5054(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aw, q, ax, n, r, e, F, ay, az, aA, s, G, aB, aC, H, I int32
	var o, t, u, aD, J, x, b, v, f, aE, aF, K, aG, y, L, z int32
	var N, O, A, B, P, Q, aH, aI, aJ, R, S, T, U, V, W, X int32
	var w, Y, Z, aK, aa, C, aL, ab, aM, aN, d, D, ac, aO, E, aP int32
	var p, ad, ae, aQ, aR, aS, af, c, aT, ag, aU, ah, aV, aW, g, ai int32
	var aj, ak, al, am, an, ao, aX, ap, aY, aq, aZ, ar, a0, a1, as, h int32
	var i, j, k, a2, at, au, l, av int32
	_ = aA
	aw = m.G0
	q = aw - 16
	m.G0 = q
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if ax != 0 {
		av = 0
		goto p
	}
	n = 0
	if l2 == n {
		h = n
		i = n
		j = n
		k = n
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if e != 0 {
		goto q
	}
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(q))) = F + 98732
	ay = m.G43
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, F+10711, q)
	a = m.M
	s = 0
	h = s
	i = s
	j = s
	k = s
a:
	Fn4616(m, k)
	a = m.M
	Fn4616(m, j)
	a = m.M
	Fn4616(m, i)
	a = m.M
	Fn4616(m, h)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a2 == 0 {
		l = n
		goto b
	}
	at = 0
	Fn4949(m, at)
	a = m.M
	au = m.G1
	Fn4659(m, au+37302, 1545, au+1823)
	a = m.M
	l = at
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4670(m, l0)
	a = m.M
	av = l
p:
	m.G0 = q + 16
	return av
q:
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aB = m.G11
	if G == aB {
		goto r
	}
	aC = m.G13
	if G != aC {
		goto s
	}
r:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if H <= 1073741823 {
		goto t
	}
	x = 0
	b = e
	v = 0
e:
	f = x
u:
	if v != 0 {
		goto v
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aF = m.G11
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aE != aF {
		goto w
	}
	if K <= f {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = *(*int32)(unsafe.Add(a, uint32(aG+f<<2)))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if L < 1073741824 {
		O = L
		A = y
		goto f
	}
	B = y
g:
	W = f + 1
	X = B
x:
	w = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = X
	if w == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Y {
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = Z
	if Z != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
d:
	aK = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[114])))
	C = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	if ab == 0 {
		goto y
	}
	aM = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, C, aa)
	a = m.M
	d = aM
z:
	if d != 0 {
		goto A
	}
B:
	D = 0
	h = D
	i = D
	j = D
	k = b
	goto a
s:
	o = 0
	t = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if t == o {
		h = o
		i = o
		j = o
		k = o
		goto a
	}
	u = 0
	aD = *(*int32)(unsafe.Add(a, uint32(t)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aD)+112))
	if J == u {
		h = u
		i = u
		j = u
		k = t
		goto a
	}
	x = -1
	b = t
	v = J
	goto e
t:
	*(*int32)(unsafe.Add(a, uint32(e))) = H + 1
	I = 0
	x = I
	b = e
	v = I
	goto e
h:
	h = as
	i = 0
	j = d
	k = b
	goto a
i:
	as = 0
	goto h
j:
	aX = m.G26
	ap = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ap {
		goto C
	}
	aY = m.G26
	*(*int32)(unsafe.Add(a, uint32(aY))) = ap + 1
C:
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	aZ = m.G26
	if 1073741823 < aq {
		l = aZ
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	a0 = m.G26
	if ar != 0 {
		l = a0
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	a1 = m.G26
	l = a1
	goto b
A:
	ac = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[112])))
	E = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[115])))
	aP = *(*int32)(unsafe.Add(a, uint32(E)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, aO, E, aP)
	a = m.M
	if p == 0 {
		goto D
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ad {
		c = p
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ad + 1
	c = p
k:
	aT = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[117])))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if ah == 0 {
		goto E
	}
	aV = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, ag)
	a = m.M
	g = aV
F:
	if g != 0 {
		goto G
	}
	h = 0
	i = c
	j = d
	k = b
	goto a
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < R {
		goto l
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	if S != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
l:
	T = m.G14
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		l = T
		goto b
	}
	V = m.G14
	*(*int32)(unsafe.Add(a, uint32(V))) = U + 1
	l = V
	goto b
v:
	P = m.T0[v].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if P != 0 {
		W = f
		X = P
		goto x
	}
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto c
	}
	aH = m.G15
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = Fn4694(m, Q, aI)
	a = m.M
	if aJ == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
	B = A
	goto g
w:
	if K <= f {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+16+f<<2)))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		B = z
		goto g
	}
	O = N
	A = z
	goto f
y:
	aN = m.Env.PyObject_GetAttr(m, C, aa)
	a = m.M
	d = aN
	goto z
D:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto H
	}
	aQ = m.G20
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_GivenExceptionMatches(m, ae, aR)
	a = m.M
	if aS == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
H:
	af = Fn4666(m, E)
	a = m.M
	if af == 0 {
		goto i
	}
	c = af
	goto k
E:
	aW = m.Env.PyObject_GetAttr(m, c, ag)
	a = m.M
	g = aW
	goto F
G:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto m
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	ak = m.Env.PyObject_IsInstance(m, d, g)
	a = m.M
	if ak == -1 {
		as = g
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto n
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto o
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	if ak == 0 {
		f = W
		goto u
	}
	goto j
	goto j
}
func Fn5876(m *base.Module, l0 int32) int32 {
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
	var bN, bO, bP, bQ, d, h, i, j, k, l int32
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
	b = m.Env.X_PyDict_NewPresized(m, int32(30))
	a = m.M
	if b == 0 {
		goto a
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[118])))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	u = m.Env.PyDict_SetItem(m, b, r, t)
	a = m.M
	if u < 0 {
		goto a
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[119])))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	z = m.Env.PyDict_SetItem(m, b, w, y)
	a = m.M
	if z < 0 {
		goto a
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[120])))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	D = *(*int32)(unsafe.Add(a, uint32(C)+20))
	E = m.Env.PyDict_SetItem(m, b, B, D)
	a = m.M
	if E < 0 {
		goto a
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[121])))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	I = *(*int32)(unsafe.Add(a, uint32(H)+24))
	J = m.Env.PyDict_SetItem(m, b, G, I)
	a = m.M
	if J < 0 {
		goto a
	}
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[122])))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	O = *(*int32)(unsafe.Add(a, uint32(N)+28))
	P = m.Env.PyDict_SetItem(m, b, L, O)
	a = m.M
	if P < 0 {
		goto a
	}
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[123])))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	T = *(*int32)(unsafe.Add(a, uint32(S)+32))
	U = m.Env.PyDict_SetItem(m, b, R, T)
	a = m.M
	if U < 0 {
		goto a
	}
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[124])))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+36))
	Z = m.Env.PyDict_SetItem(m, b, W, Y)
	a = m.M
	if Z < 0 {
		goto a
	}
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[125])))
	ac = m.G5
	ad = m.Env.PyDict_SetItem(m, b, ab, ac)
	a = m.M
	if ad < 0 {
		goto a
	}
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[126])))
	ag = m.G5
	ah = m.Env.PyDict_SetItem(m, b, af, ag)
	a = m.M
	if ah < 0 {
		goto a
	}
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[127])))
	ak = m.G5
	al = m.Env.PyDict_SetItem(m, b, aj, ak)
	a = m.M
	if al < 0 {
		goto a
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[128])))
	ao = m.G5
	ap = m.Env.PyDict_SetItem(m, b, an, ao)
	a = m.M
	if ap < 0 {
		goto a
	}
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[129])))
	as = m.G5
	at = m.Env.PyDict_SetItem(m, b, ar, as)
	a = m.M
	if at < 0 {
		goto a
	}
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[130])))
	aw = m.G5
	ax = m.Env.PyDict_SetItem(m, b, av, aw)
	a = m.M
	if ax < 0 {
		goto a
	}
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[131])))
	aA = m.G5
	aB = m.Env.PyDict_SetItem(m, b, az, aA)
	a = m.M
	if aB < 0 {
		goto a
	}
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[132])))
	aE = m.G5
	aF = m.Env.PyDict_SetItem(m, b, aD, aE)
	a = m.M
	if aF < 0 {
		goto a
	}
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[133])))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+40))
	aK = m.Env.PyDict_SetItem(m, b, aH, aJ)
	a = m.M
	if aK < 0 {
		goto a
	}
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[134])))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+44))
	aP = m.Env.PyDict_SetItem(m, b, aM, aO)
	a = m.M
	if aP < 0 {
		goto a
	}
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[135])))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+48))
	aU = m.Env.PyDict_SetItem(m, b, aR, aT)
	a = m.M
	if aU < 0 {
		goto a
	}
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[136])))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+52))
	aZ = m.Env.PyDict_SetItem(m, b, aW, aY)
	a = m.M
	if aZ < 0 {
		goto a
	}
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[137])))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+56))
	a4 = m.Env.PyDict_SetItem(m, b, a1, a3)
	a = m.M
	if a4 < 0 {
		goto a
	}
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[138])))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+60))
	a9 = m.Env.PyDict_SetItem(m, b, a6, a8)
	a = m.M
	if a9 < 0 {
		goto a
	}
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[139])))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+64))
	be = m.Env.PyDict_SetItem(m, b, bb, bd)
	a = m.M
	if be < 0 {
		goto a
	}
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[140])))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+68))
	bj = m.Env.PyDict_SetItem(m, b, bg, bi)
	a = m.M
	if bj < 0 {
		goto a
	}
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[141])))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	bo = m.Env.PyDict_SetItem(m, b, bl, bn)
	a = m.M
	if bo < 0 {
		goto a
	}
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[142])))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+76))
	bt = m.Env.PyDict_SetItem(m, b, bq, bs)
	a = m.M
	if bt < 0 {
		goto a
	}
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[143])))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+80))
	by = m.Env.PyDict_SetItem(m, b, bv, bx)
	a = m.M
	if by < 0 {
		goto a
	}
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[144])))
	bB = m.G5
	bC = m.Env.PyDict_SetItem(m, b, bA, bB)
	a = m.M
	if bC < 0 {
		goto a
	}
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[145])))
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+84))
	bH = m.Env.PyDict_SetItem(m, b, bE, bG)
	a = m.M
	if bH < 0 {
		goto a
	}
	bI = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[146])))
	bK = m.G26
	bL = m.Env.PyDict_SetItem(m, b, bJ, bK)
	a = m.M
	if bL < 0 {
		goto a
	}
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[147])))
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+88))
	bQ = m.Env.PyDict_SetItem(m, b, bN, bP)
	a = m.M
	if bQ < 0 {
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
	Fn5882(m, l+87939, 375, l+1538)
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
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[118])))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	u = m.Env.PyDict_SetItem(m, b, r, t)
	a = m.M
	if u < 0 {
		goto a
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[119])))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	z = m.Env.PyDict_SetItem(m, b, w, y)
	a = m.M
	if z < 0 {
		goto a
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[120])))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	D = *(*int32)(unsafe.Add(a, uint32(C)+20))
	E = m.Env.PyDict_SetItem(m, b, B, D)
	a = m.M
	if E < 0 {
		goto a
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[121])))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	I = *(*int32)(unsafe.Add(a, uint32(H)+24))
	J = m.Env.PyDict_SetItem(m, b, G, I)
	a = m.M
	if J < 0 {
		goto a
	}
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[122])))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	O = *(*int32)(unsafe.Add(a, uint32(N)+28))
	P = m.Env.PyDict_SetItem(m, b, L, O)
	a = m.M
	if P < 0 {
		goto a
	}
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[148])))
	S = m.G26
	T = m.Env.PyDict_SetItem(m, b, R, S)
	a = m.M
	if T < 0 {
		goto a
	}
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[123])))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	X = *(*int32)(unsafe.Add(a, uint32(W)+32))
	Y = m.Env.PyDict_SetItem(m, b, V, X)
	a = m.M
	if Y < 0 {
		goto a
	}
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[124])))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+36))
	ad = m.Env.PyDict_SetItem(m, b, aa, ac)
	a = m.M
	if ad < 0 {
		goto a
	}
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[125])))
	ag = m.G5
	ah = m.Env.PyDict_SetItem(m, b, af, ag)
	a = m.M
	if ah < 0 {
		goto a
	}
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[126])))
	ak = m.G5
	al = m.Env.PyDict_SetItem(m, b, aj, ak)
	a = m.M
	if al < 0 {
		goto a
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[127])))
	ao = m.G5
	ap = m.Env.PyDict_SetItem(m, b, an, ao)
	a = m.M
	if ap < 0 {
		goto a
	}
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[128])))
	as = m.G5
	at = m.Env.PyDict_SetItem(m, b, ar, as)
	a = m.M
	if at < 0 {
		goto a
	}
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[129])))
	aw = m.G5
	ax = m.Env.PyDict_SetItem(m, b, av, aw)
	a = m.M
	if ax < 0 {
		goto a
	}
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[130])))
	aA = m.G5
	aB = m.Env.PyDict_SetItem(m, b, az, aA)
	a = m.M
	if aB < 0 {
		goto a
	}
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[131])))
	aE = m.G5
	aF = m.Env.PyDict_SetItem(m, b, aD, aE)
	a = m.M
	if aF < 0 {
		goto a
	}
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[132])))
	aI = m.G5
	aJ = m.Env.PyDict_SetItem(m, b, aH, aI)
	a = m.M
	if aJ < 0 {
		goto a
	}
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[133])))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+40))
	aO = m.Env.PyDict_SetItem(m, b, aL, aN)
	a = m.M
	if aO < 0 {
		goto a
	}
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[134])))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+44))
	aT = m.Env.PyDict_SetItem(m, b, aQ, aS)
	a = m.M
	if aT < 0 {
		goto a
	}
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[135])))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+48))
	aY = m.Env.PyDict_SetItem(m, b, aV, aX)
	a = m.M
	if aY < 0 {
		goto a
	}
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[136])))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+52))
	a3 = m.Env.PyDict_SetItem(m, b, a0, a2)
	a = m.M
	if a3 < 0 {
		goto a
	}
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[137])))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+56))
	a8 = m.Env.PyDict_SetItem(m, b, a5, a7)
	a = m.M
	if a8 < 0 {
		goto a
	}
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[138])))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+60))
	bd = m.Env.PyDict_SetItem(m, b, ba, bc)
	a = m.M
	if bd < 0 {
		goto a
	}
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[139])))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+64))
	bi = m.Env.PyDict_SetItem(m, b, bf, bh)
	a = m.M
	if bi < 0 {
		goto a
	}
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[140])))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+68))
	bn = m.Env.PyDict_SetItem(m, b, bk, bm)
	a = m.M
	if bn < 0 {
		goto a
	}
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[141])))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	bs = m.Env.PyDict_SetItem(m, b, bp, br)
	a = m.M
	if bs < 0 {
		goto a
	}
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[142])))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+76))
	bx = m.Env.PyDict_SetItem(m, b, bu, bw)
	a = m.M
	if bx < 0 {
		goto a
	}
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[143])))
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+80))
	bC = m.Env.PyDict_SetItem(m, b, bz, bB)
	a = m.M
	if bC < 0 {
		goto a
	}
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[144])))
	bF = m.G5
	bG = m.Env.PyDict_SetItem(m, b, bE, bF)
	a = m.M
	if bG < 0 {
		goto a
	}
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[145])))
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+84))
	bL = m.Env.PyDict_SetItem(m, b, bI, bK)
	a = m.M
	if bL < 0 {
		goto a
	}
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[146])))
	bO = m.G26
	bP = m.Env.PyDict_SetItem(m, b, bN, bO)
	a = m.M
	if bP < 0 {
		goto a
	}
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[147])))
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
	Fn5882(m, l+87939, 734, l+1538)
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
func Fn5878(m *base.Module, l0 int32) int32 {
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
	var bN, bO, bP, bQ, d, h, i, j, k, l int32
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
	b = m.Env.X_PyDict_NewPresized(m, int32(30))
	a = m.M
	if b == 0 {
		goto a
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[118])))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	u = m.Env.PyDict_SetItem(m, b, r, t)
	a = m.M
	if u < 0 {
		goto a
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[119])))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	z = m.Env.PyDict_SetItem(m, b, w, y)
	a = m.M
	if z < 0 {
		goto a
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[120])))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	D = *(*int32)(unsafe.Add(a, uint32(C)+20))
	E = m.Env.PyDict_SetItem(m, b, B, D)
	a = m.M
	if E < 0 {
		goto a
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[121])))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	I = *(*int32)(unsafe.Add(a, uint32(H)+24))
	J = m.Env.PyDict_SetItem(m, b, G, I)
	a = m.M
	if J < 0 {
		goto a
	}
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[122])))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	O = *(*int32)(unsafe.Add(a, uint32(N)+28))
	P = m.Env.PyDict_SetItem(m, b, L, O)
	a = m.M
	if P < 0 {
		goto a
	}
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[123])))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	T = *(*int32)(unsafe.Add(a, uint32(S)+32))
	U = m.Env.PyDict_SetItem(m, b, R, T)
	a = m.M
	if U < 0 {
		goto a
	}
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[124])))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+36))
	Z = m.Env.PyDict_SetItem(m, b, W, Y)
	a = m.M
	if Z < 0 {
		goto a
	}
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[125])))
	ac = m.G5
	ad = m.Env.PyDict_SetItem(m, b, ab, ac)
	a = m.M
	if ad < 0 {
		goto a
	}
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[126])))
	ag = m.G5
	ah = m.Env.PyDict_SetItem(m, b, af, ag)
	a = m.M
	if ah < 0 {
		goto a
	}
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[127])))
	ak = m.G5
	al = m.Env.PyDict_SetItem(m, b, aj, ak)
	a = m.M
	if al < 0 {
		goto a
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[128])))
	ao = m.G5
	ap = m.Env.PyDict_SetItem(m, b, an, ao)
	a = m.M
	if ap < 0 {
		goto a
	}
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[129])))
	as = m.G5
	at = m.Env.PyDict_SetItem(m, b, ar, as)
	a = m.M
	if at < 0 {
		goto a
	}
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[130])))
	aw = m.G5
	ax = m.Env.PyDict_SetItem(m, b, av, aw)
	a = m.M
	if ax < 0 {
		goto a
	}
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[131])))
	aA = m.G5
	aB = m.Env.PyDict_SetItem(m, b, az, aA)
	a = m.M
	if aB < 0 {
		goto a
	}
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[132])))
	aE = m.G5
	aF = m.Env.PyDict_SetItem(m, b, aD, aE)
	a = m.M
	if aF < 0 {
		goto a
	}
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[133])))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+40))
	aK = m.Env.PyDict_SetItem(m, b, aH, aJ)
	a = m.M
	if aK < 0 {
		goto a
	}
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[134])))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+44))
	aP = m.Env.PyDict_SetItem(m, b, aM, aO)
	a = m.M
	if aP < 0 {
		goto a
	}
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[135])))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+48))
	aU = m.Env.PyDict_SetItem(m, b, aR, aT)
	a = m.M
	if aU < 0 {
		goto a
	}
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[136])))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+52))
	aZ = m.Env.PyDict_SetItem(m, b, aW, aY)
	a = m.M
	if aZ < 0 {
		goto a
	}
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[137])))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+56))
	a4 = m.Env.PyDict_SetItem(m, b, a1, a3)
	a = m.M
	if a4 < 0 {
		goto a
	}
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[138])))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+60))
	a9 = m.Env.PyDict_SetItem(m, b, a6, a8)
	a = m.M
	if a9 < 0 {
		goto a
	}
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[139])))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+64))
	be = m.Env.PyDict_SetItem(m, b, bb, bd)
	a = m.M
	if be < 0 {
		goto a
	}
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[140])))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+68))
	bj = m.Env.PyDict_SetItem(m, b, bg, bi)
	a = m.M
	if bj < 0 {
		goto a
	}
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[141])))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	bo = m.Env.PyDict_SetItem(m, b, bl, bn)
	a = m.M
	if bo < 0 {
		goto a
	}
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[142])))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+76))
	bt = m.Env.PyDict_SetItem(m, b, bq, bs)
	a = m.M
	if bt < 0 {
		goto a
	}
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[143])))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+80))
	by = m.Env.PyDict_SetItem(m, b, bv, bx)
	a = m.M
	if by < 0 {
		goto a
	}
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[144])))
	bB = m.G5
	bC = m.Env.PyDict_SetItem(m, b, bA, bB)
	a = m.M
	if bC < 0 {
		goto a
	}
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[145])))
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+84))
	bH = m.Env.PyDict_SetItem(m, b, bE, bG)
	a = m.M
	if bH < 0 {
		goto a
	}
	bI = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[146])))
	bK = m.G26
	bL = m.Env.PyDict_SetItem(m, b, bJ, bK)
	a = m.M
	if bL < 0 {
		goto a
	}
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[147])))
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+88))
	bQ = m.Env.PyDict_SetItem(m, b, bN, bP)
	a = m.M
	if bQ < 0 {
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
	Fn5882(m, l+87939, 1066, l+1538)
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
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[118])))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	v = m.Env.PyDict_SetItem(m, b, s, u)
	a = m.M
	if v < 0 {
		goto a
	}
	h = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[149])))
	x = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[150])))
	y = m.Env.PyDict_SetItem(m, b, w, x)
	a = m.M
	if y < 0 {
		goto a
	}
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[119])))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	C = *(*int32)(unsafe.Add(a, uint32(B)+16))
	D = m.Env.PyDict_SetItem(m, b, A, C)
	a = m.M
	if D < 0 {
		goto a
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[120])))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	H = *(*int32)(unsafe.Add(a, uint32(G)+20))
	I = m.Env.PyDict_SetItem(m, b, F, H)
	a = m.M
	if I < 0 {
		goto a
	}
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[121])))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	N = *(*int32)(unsafe.Add(a, uint32(L)+24))
	O = m.Env.PyDict_SetItem(m, b, K, N)
	a = m.M
	if O < 0 {
		goto a
	}
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[122])))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	S = *(*int32)(unsafe.Add(a, uint32(R)+28))
	T = m.Env.PyDict_SetItem(m, b, Q, S)
	a = m.M
	if T < 0 {
		goto a
	}
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[123])))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	X = *(*int32)(unsafe.Add(a, uint32(W)+32))
	Y = m.Env.PyDict_SetItem(m, b, V, X)
	a = m.M
	if Y < 0 {
		goto a
	}
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[124])))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+36))
	ad = m.Env.PyDict_SetItem(m, b, aa, ac)
	a = m.M
	if ad < 0 {
		goto a
	}
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[125])))
	ag = m.G5
	ah = m.Env.PyDict_SetItem(m, b, af, ag)
	a = m.M
	if ah < 0 {
		goto a
	}
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[126])))
	ak = m.G5
	al = m.Env.PyDict_SetItem(m, b, aj, ak)
	a = m.M
	if al < 0 {
		goto a
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[127])))
	ao = m.G5
	ap = m.Env.PyDict_SetItem(m, b, an, ao)
	a = m.M
	if ap < 0 {
		goto a
	}
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[128])))
	as = m.G5
	at = m.Env.PyDict_SetItem(m, b, ar, as)
	a = m.M
	if at < 0 {
		goto a
	}
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[129])))
	aw = m.G5
	ax = m.Env.PyDict_SetItem(m, b, av, aw)
	a = m.M
	if ax < 0 {
		goto a
	}
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[130])))
	aA = m.G5
	aB = m.Env.PyDict_SetItem(m, b, az, aA)
	a = m.M
	if aB < 0 {
		goto a
	}
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[131])))
	aE = m.G5
	aF = m.Env.PyDict_SetItem(m, b, aD, aE)
	a = m.M
	if aF < 0 {
		goto a
	}
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[132])))
	aI = m.G5
	aJ = m.Env.PyDict_SetItem(m, b, aH, aI)
	a = m.M
	if aJ < 0 {
		goto a
	}
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[133])))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+40))
	aO = m.Env.PyDict_SetItem(m, b, aL, aN)
	a = m.M
	if aO < 0 {
		goto a
	}
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[134])))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+44))
	aT = m.Env.PyDict_SetItem(m, b, aQ, aS)
	a = m.M
	if aT < 0 {
		goto a
	}
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[135])))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+48))
	aY = m.Env.PyDict_SetItem(m, b, aV, aX)
	a = m.M
	if aY < 0 {
		goto a
	}
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[136])))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+52))
	a3 = m.Env.PyDict_SetItem(m, b, a0, a2)
	a = m.M
	if a3 < 0 {
		goto a
	}
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[137])))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+56))
	a8 = m.Env.PyDict_SetItem(m, b, a5, a7)
	a = m.M
	if a8 < 0 {
		goto a
	}
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[138])))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+60))
	bd = m.Env.PyDict_SetItem(m, b, ba, bc)
	a = m.M
	if bd < 0 {
		goto a
	}
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[139])))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+64))
	bi = m.Env.PyDict_SetItem(m, b, bf, bh)
	a = m.M
	if bi < 0 {
		goto a
	}
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[140])))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+68))
	bn = m.Env.PyDict_SetItem(m, b, bk, bm)
	a = m.M
	if bn < 0 {
		goto a
	}
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[141])))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	bs = m.Env.PyDict_SetItem(m, b, bp, br)
	a = m.M
	if bs < 0 {
		goto a
	}
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[142])))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+76))
	bx = m.Env.PyDict_SetItem(m, b, bu, bw)
	a = m.M
	if bx < 0 {
		goto a
	}
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[143])))
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+80))
	bC = m.Env.PyDict_SetItem(m, b, bz, bB)
	a = m.M
	if bC < 0 {
		goto a
	}
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[144])))
	bF = m.G5
	bG = m.Env.PyDict_SetItem(m, b, bE, bF)
	a = m.M
	if bG < 0 {
		goto a
	}
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[145])))
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+84))
	bL = m.Env.PyDict_SetItem(m, b, bI, bK)
	a = m.M
	if bL < 0 {
		goto a
	}
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[146])))
	bO = m.G26
	bP = m.Env.PyDict_SetItem(m, b, bN, bO)
	a = m.M
	if bP < 0 {
		goto a
	}
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[147])))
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
	Fn5882(m, n+87939, 1731, n+1538)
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
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[118])))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	v = m.Env.PyDict_SetItem(m, b, s, u)
	a = m.M
	if v < 0 {
		goto a
	}
	h = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[149])))
	x = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[151])))
	y = m.Env.PyDict_SetItem(m, b, w, x)
	a = m.M
	if y < 0 {
		goto a
	}
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[119])))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	C = *(*int32)(unsafe.Add(a, uint32(B)+16))
	D = m.Env.PyDict_SetItem(m, b, A, C)
	a = m.M
	if D < 0 {
		goto a
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[120])))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	H = *(*int32)(unsafe.Add(a, uint32(G)+20))
	I = m.Env.PyDict_SetItem(m, b, F, H)
	a = m.M
	if I < 0 {
		goto a
	}
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[121])))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	N = *(*int32)(unsafe.Add(a, uint32(L)+24))
	O = m.Env.PyDict_SetItem(m, b, K, N)
	a = m.M
	if O < 0 {
		goto a
	}
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[122])))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	S = *(*int32)(unsafe.Add(a, uint32(R)+28))
	T = m.Env.PyDict_SetItem(m, b, Q, S)
	a = m.M
	if T < 0 {
		goto a
	}
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[123])))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	X = *(*int32)(unsafe.Add(a, uint32(W)+32))
	Y = m.Env.PyDict_SetItem(m, b, V, X)
	a = m.M
	if Y < 0 {
		goto a
	}
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[124])))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+36))
	ad = m.Env.PyDict_SetItem(m, b, aa, ac)
	a = m.M
	if ad < 0 {
		goto a
	}
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[125])))
	ag = m.G5
	ah = m.Env.PyDict_SetItem(m, b, af, ag)
	a = m.M
	if ah < 0 {
		goto a
	}
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[126])))
	ak = m.G5
	al = m.Env.PyDict_SetItem(m, b, aj, ak)
	a = m.M
	if al < 0 {
		goto a
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[127])))
	ao = m.G5
	ap = m.Env.PyDict_SetItem(m, b, an, ao)
	a = m.M
	if ap < 0 {
		goto a
	}
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[128])))
	as = m.G5
	at = m.Env.PyDict_SetItem(m, b, ar, as)
	a = m.M
	if at < 0 {
		goto a
	}
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[129])))
	aw = m.G5
	ax = m.Env.PyDict_SetItem(m, b, av, aw)
	a = m.M
	if ax < 0 {
		goto a
	}
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[130])))
	aA = m.G5
	aB = m.Env.PyDict_SetItem(m, b, az, aA)
	a = m.M
	if aB < 0 {
		goto a
	}
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[131])))
	aE = m.G5
	aF = m.Env.PyDict_SetItem(m, b, aD, aE)
	a = m.M
	if aF < 0 {
		goto a
	}
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[132])))
	aI = m.G5
	aJ = m.Env.PyDict_SetItem(m, b, aH, aI)
	a = m.M
	if aJ < 0 {
		goto a
	}
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[133])))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+40))
	aO = m.Env.PyDict_SetItem(m, b, aL, aN)
	a = m.M
	if aO < 0 {
		goto a
	}
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[134])))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+44))
	aT = m.Env.PyDict_SetItem(m, b, aQ, aS)
	a = m.M
	if aT < 0 {
		goto a
	}
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[135])))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+48))
	aY = m.Env.PyDict_SetItem(m, b, aV, aX)
	a = m.M
	if aY < 0 {
		goto a
	}
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[136])))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+52))
	a3 = m.Env.PyDict_SetItem(m, b, a0, a2)
	a = m.M
	if a3 < 0 {
		goto a
	}
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[137])))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+56))
	a8 = m.Env.PyDict_SetItem(m, b, a5, a7)
	a = m.M
	if a8 < 0 {
		goto a
	}
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[138])))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+60))
	bd = m.Env.PyDict_SetItem(m, b, ba, bc)
	a = m.M
	if bd < 0 {
		goto a
	}
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[139])))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+64))
	bi = m.Env.PyDict_SetItem(m, b, bf, bh)
	a = m.M
	if bi < 0 {
		goto a
	}
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[140])))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+68))
	bn = m.Env.PyDict_SetItem(m, b, bk, bm)
	a = m.M
	if bn < 0 {
		goto a
	}
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[141])))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	bs = m.Env.PyDict_SetItem(m, b, bp, br)
	a = m.M
	if bs < 0 {
		goto a
	}
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[142])))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+76))
	bx = m.Env.PyDict_SetItem(m, b, bu, bw)
	a = m.M
	if bx < 0 {
		goto a
	}
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[143])))
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+80))
	bC = m.Env.PyDict_SetItem(m, b, bz, bB)
	a = m.M
	if bC < 0 {
		goto a
	}
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[144])))
	bF = m.G5
	bG = m.Env.PyDict_SetItem(m, b, bE, bF)
	a = m.M
	if bG < 0 {
		goto a
	}
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[145])))
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+84))
	bL = m.Env.PyDict_SetItem(m, b, bI, bK)
	a = m.M
	if bL < 0 {
		goto a
	}
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[146])))
	bO = m.G26
	bP = m.Env.PyDict_SetItem(m, b, bN, bO)
	a = m.M
	if bP < 0 {
		goto a
	}
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[147])))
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
	Fn5882(m, n+87939, 2061, n+1538)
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
func Fn5900(m *base.Module, l0 int32) {
	a := m.M
	var ao, ap, aq, ar, as, at, au, b, x, y, c, z, A, d, B, C int32
	var e, D, E, f, F, G, g, H, I, h, J, K, i, L, N, j int32
	var O, P, k, Q, R, l, S, T, n, U, V, o, W, X, p, Y int32
	var Z, q, aa, ab, r, ac, ad, s, ae, af, t, ag, ah, u, ai, aj int32
	var v, ak, al, w, am, an, av, aw int32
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
	if at != ar+3219 {
		goto a
	}
	au = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if au != 0 {
		goto w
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
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if w == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < am {
		goto v
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = an
	if an != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+160))
	m.T0[aw].(func(*base.Module, int32))(m, l0)
	a = m.M
w:
	return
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
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[152])))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	u = m.Env.PyDict_SetItem(m, b, r, t)
	a = m.M
	if u < 0 {
		goto a
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[153])))
	x = m.G5
	y = m.Env.PyDict_SetItem(m, b, w, x)
	a = m.M
	if y < 0 {
		goto a
	}
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[154])))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	C = *(*int32)(unsafe.Add(a, uint32(B)+16))
	D = m.Env.PyDict_SetItem(m, b, A, C)
	a = m.M
	if D < 0 {
		goto a
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[155])))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	H = *(*int32)(unsafe.Add(a, uint32(G)+20))
	I = m.Env.PyDict_SetItem(m, b, F, H)
	a = m.M
	if I < 0 {
		goto a
	}
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[156])))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	N = *(*int32)(unsafe.Add(a, uint32(L)+24))
	O = m.Env.PyDict_SetItem(m, b, K, N)
	a = m.M
	if O < 0 {
		goto a
	}
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[157])))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	S = *(*int32)(unsafe.Add(a, uint32(R)+28))
	T = m.Env.PyDict_SetItem(m, b, Q, S)
	a = m.M
	if T < 0 {
		goto a
	}
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[158])))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	X = *(*int32)(unsafe.Add(a, uint32(W)+32))
	Y = m.Env.PyDict_SetItem(m, b, V, X)
	a = m.M
	if Y < 0 {
		goto a
	}
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[159])))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+36))
	ad = m.Env.PyDict_SetItem(m, b, aa, ac)
	a = m.M
	if ad < 0 {
		goto a
	}
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[160])))
	ag = m.G5
	ah = m.Env.PyDict_SetItem(m, b, af, ag)
	a = m.M
	if ah < 0 {
		goto a
	}
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[161])))
	ak = m.G5
	al = m.Env.PyDict_SetItem(m, b, aj, ak)
	a = m.M
	if al < 0 {
		goto a
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[162])))
	ao = m.G5
	ap = m.Env.PyDict_SetItem(m, b, an, ao)
	a = m.M
	if ap < 0 {
		goto a
	}
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[163])))
	as = m.G5
	at = m.Env.PyDict_SetItem(m, b, ar, as)
	a = m.M
	if at < 0 {
		goto a
	}
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[164])))
	aw = m.G5
	ax = m.Env.PyDict_SetItem(m, b, av, aw)
	a = m.M
	if ax < 0 {
		goto a
	}
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[165])))
	aA = m.G5
	aB = m.Env.PyDict_SetItem(m, b, az, aA)
	a = m.M
	if aB < 0 {
		goto a
	}
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[166])))
	aE = m.G5
	aF = m.Env.PyDict_SetItem(m, b, aD, aE)
	a = m.M
	if aF < 0 {
		goto a
	}
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[167])))
	aI = m.G5
	aJ = m.Env.PyDict_SetItem(m, b, aH, aI)
	a = m.M
	if aJ < 0 {
		goto a
	}
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[168])))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+40))
	aO = m.Env.PyDict_SetItem(m, b, aL, aN)
	a = m.M
	if aO < 0 {
		goto a
	}
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[169])))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+44))
	aT = m.Env.PyDict_SetItem(m, b, aQ, aS)
	a = m.M
	if aT < 0 {
		goto a
	}
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[170])))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+48))
	aY = m.Env.PyDict_SetItem(m, b, aV, aX)
	a = m.M
	if aY < 0 {
		goto a
	}
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[171])))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+52))
	a3 = m.Env.PyDict_SetItem(m, b, a0, a2)
	a = m.M
	if a3 < 0 {
		goto a
	}
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[172])))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+56))
	a8 = m.Env.PyDict_SetItem(m, b, a5, a7)
	a = m.M
	if a8 < 0 {
		goto a
	}
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[173])))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+60))
	bd = m.Env.PyDict_SetItem(m, b, ba, bc)
	a = m.M
	if bd < 0 {
		goto a
	}
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[174])))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+64))
	bi = m.Env.PyDict_SetItem(m, b, bf, bh)
	a = m.M
	if bi < 0 {
		goto a
	}
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[175])))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+68))
	bn = m.Env.PyDict_SetItem(m, b, bk, bm)
	a = m.M
	if bn < 0 {
		goto a
	}
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[176])))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	bs = m.Env.PyDict_SetItem(m, b, bp, br)
	a = m.M
	if bs < 0 {
		goto a
	}
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[177])))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+76))
	bx = m.Env.PyDict_SetItem(m, b, bu, bw)
	a = m.M
	if bx < 0 {
		goto a
	}
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[178])))
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+80))
	bC = m.Env.PyDict_SetItem(m, b, bz, bB)
	a = m.M
	if bC < 0 {
		goto a
	}
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[179])))
	bF = m.G5
	bG = m.Env.PyDict_SetItem(m, b, bE, bF)
	a = m.M
	if bG < 0 {
		goto a
	}
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[180])))
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+84))
	bL = m.Env.PyDict_SetItem(m, b, bI, bK)
	a = m.M
	if bL < 0 {
		goto a
	}
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[181])))
	bO = m.G26
	bP = m.Env.PyDict_SetItem(m, b, bN, bO)
	a = m.M
	if bP < 0 {
		goto a
	}
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[182])))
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
	Fn5981(m, l+88033, 31, l+1665)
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
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[152])))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	u = m.Env.PyDict_SetItem(m, b, r, t)
	a = m.M
	if u < 0 {
		goto a
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[153])))
	x = m.G5
	y = m.Env.PyDict_SetItem(m, b, w, x)
	a = m.M
	if y < 0 {
		goto a
	}
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[154])))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	C = *(*int32)(unsafe.Add(a, uint32(B)+16))
	D = m.Env.PyDict_SetItem(m, b, A, C)
	a = m.M
	if D < 0 {
		goto a
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[155])))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	H = *(*int32)(unsafe.Add(a, uint32(G)+20))
	I = m.Env.PyDict_SetItem(m, b, F, H)
	a = m.M
	if I < 0 {
		goto a
	}
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[156])))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	N = *(*int32)(unsafe.Add(a, uint32(L)+24))
	O = m.Env.PyDict_SetItem(m, b, K, N)
	a = m.M
	if O < 0 {
		goto a
	}
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[157])))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	S = *(*int32)(unsafe.Add(a, uint32(R)+28))
	T = m.Env.PyDict_SetItem(m, b, Q, S)
	a = m.M
	if T < 0 {
		goto a
	}
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[158])))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	X = *(*int32)(unsafe.Add(a, uint32(W)+32))
	Y = m.Env.PyDict_SetItem(m, b, V, X)
	a = m.M
	if Y < 0 {
		goto a
	}
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[159])))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+36))
	ad = m.Env.PyDict_SetItem(m, b, aa, ac)
	a = m.M
	if ad < 0 {
		goto a
	}
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[160])))
	ag = m.G5
	ah = m.Env.PyDict_SetItem(m, b, af, ag)
	a = m.M
	if ah < 0 {
		goto a
	}
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[161])))
	ak = m.G5
	al = m.Env.PyDict_SetItem(m, b, aj, ak)
	a = m.M
	if al < 0 {
		goto a
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[162])))
	ao = m.G5
	ap = m.Env.PyDict_SetItem(m, b, an, ao)
	a = m.M
	if ap < 0 {
		goto a
	}
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[163])))
	as = m.G5
	at = m.Env.PyDict_SetItem(m, b, ar, as)
	a = m.M
	if at < 0 {
		goto a
	}
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[164])))
	aw = m.G5
	ax = m.Env.PyDict_SetItem(m, b, av, aw)
	a = m.M
	if ax < 0 {
		goto a
	}
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[165])))
	aA = m.G5
	aB = m.Env.PyDict_SetItem(m, b, az, aA)
	a = m.M
	if aB < 0 {
		goto a
	}
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[166])))
	aE = m.G5
	aF = m.Env.PyDict_SetItem(m, b, aD, aE)
	a = m.M
	if aF < 0 {
		goto a
	}
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[167])))
	aI = m.G5
	aJ = m.Env.PyDict_SetItem(m, b, aH, aI)
	a = m.M
	if aJ < 0 {
		goto a
	}
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[168])))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+40))
	aO = m.Env.PyDict_SetItem(m, b, aL, aN)
	a = m.M
	if aO < 0 {
		goto a
	}
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[169])))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+44))
	aT = m.Env.PyDict_SetItem(m, b, aQ, aS)
	a = m.M
	if aT < 0 {
		goto a
	}
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[170])))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+48))
	aY = m.Env.PyDict_SetItem(m, b, aV, aX)
	a = m.M
	if aY < 0 {
		goto a
	}
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[171])))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+52))
	a3 = m.Env.PyDict_SetItem(m, b, a0, a2)
	a = m.M
	if a3 < 0 {
		goto a
	}
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[172])))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+56))
	a8 = m.Env.PyDict_SetItem(m, b, a5, a7)
	a = m.M
	if a8 < 0 {
		goto a
	}
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[173])))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+60))
	bd = m.Env.PyDict_SetItem(m, b, ba, bc)
	a = m.M
	if bd < 0 {
		goto a
	}
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[174])))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+64))
	bi = m.Env.PyDict_SetItem(m, b, bf, bh)
	a = m.M
	if bi < 0 {
		goto a
	}
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[175])))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+68))
	bn = m.Env.PyDict_SetItem(m, b, bk, bm)
	a = m.M
	if bn < 0 {
		goto a
	}
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[176])))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	bs = m.Env.PyDict_SetItem(m, b, bp, br)
	a = m.M
	if bs < 0 {
		goto a
	}
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[177])))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+76))
	bx = m.Env.PyDict_SetItem(m, b, bu, bw)
	a = m.M
	if bx < 0 {
		goto a
	}
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[178])))
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+80))
	bC = m.Env.PyDict_SetItem(m, b, bz, bB)
	a = m.M
	if bC < 0 {
		goto a
	}
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[179])))
	bF = m.G5
	bG = m.Env.PyDict_SetItem(m, b, bE, bF)
	a = m.M
	if bG < 0 {
		goto a
	}
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[180])))
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+84))
	bL = m.Env.PyDict_SetItem(m, b, bI, bK)
	a = m.M
	if bL < 0 {
		goto a
	}
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[181])))
	bO = m.G26
	bP = m.Env.PyDict_SetItem(m, b, bN, bO)
	a = m.M
	if bP < 0 {
		goto a
	}
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[182])))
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
	Fn5981(m, l+88033, 236, l+1665)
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
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[152])))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	u = m.Env.PyDict_SetItem(m, b, r, t)
	a = m.M
	if u < 0 {
		goto a
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[153])))
	x = m.G5
	y = m.Env.PyDict_SetItem(m, b, w, x)
	a = m.M
	if y < 0 {
		goto a
	}
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[154])))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	C = *(*int32)(unsafe.Add(a, uint32(B)+16))
	D = m.Env.PyDict_SetItem(m, b, A, C)
	a = m.M
	if D < 0 {
		goto a
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[155])))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	H = *(*int32)(unsafe.Add(a, uint32(G)+20))
	I = m.Env.PyDict_SetItem(m, b, F, H)
	a = m.M
	if I < 0 {
		goto a
	}
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[156])))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	N = *(*int32)(unsafe.Add(a, uint32(L)+24))
	O = m.Env.PyDict_SetItem(m, b, K, N)
	a = m.M
	if O < 0 {
		goto a
	}
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[157])))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	S = *(*int32)(unsafe.Add(a, uint32(R)+28))
	T = m.Env.PyDict_SetItem(m, b, Q, S)
	a = m.M
	if T < 0 {
		goto a
	}
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[158])))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	X = *(*int32)(unsafe.Add(a, uint32(W)+32))
	Y = m.Env.PyDict_SetItem(m, b, V, X)
	a = m.M
	if Y < 0 {
		goto a
	}
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[159])))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+36))
	ad = m.Env.PyDict_SetItem(m, b, aa, ac)
	a = m.M
	if ad < 0 {
		goto a
	}
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[160])))
	ag = m.G5
	ah = m.Env.PyDict_SetItem(m, b, af, ag)
	a = m.M
	if ah < 0 {
		goto a
	}
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[161])))
	ak = m.G5
	al = m.Env.PyDict_SetItem(m, b, aj, ak)
	a = m.M
	if al < 0 {
		goto a
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[162])))
	ao = m.G5
	ap = m.Env.PyDict_SetItem(m, b, an, ao)
	a = m.M
	if ap < 0 {
		goto a
	}
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[163])))
	as = m.G5
	at = m.Env.PyDict_SetItem(m, b, ar, as)
	a = m.M
	if at < 0 {
		goto a
	}
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[164])))
	aw = m.G5
	ax = m.Env.PyDict_SetItem(m, b, av, aw)
	a = m.M
	if ax < 0 {
		goto a
	}
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[165])))
	aA = m.G5
	aB = m.Env.PyDict_SetItem(m, b, az, aA)
	a = m.M
	if aB < 0 {
		goto a
	}
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[166])))
	aE = m.G5
	aF = m.Env.PyDict_SetItem(m, b, aD, aE)
	a = m.M
	if aF < 0 {
		goto a
	}
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[167])))
	aI = m.G5
	aJ = m.Env.PyDict_SetItem(m, b, aH, aI)
	a = m.M
	if aJ < 0 {
		goto a
	}
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[168])))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+40))
	aO = m.Env.PyDict_SetItem(m, b, aL, aN)
	a = m.M
	if aO < 0 {
		goto a
	}
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[169])))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+44))
	aT = m.Env.PyDict_SetItem(m, b, aQ, aS)
	a = m.M
	if aT < 0 {
		goto a
	}
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[170])))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+48))
	aY = m.Env.PyDict_SetItem(m, b, aV, aX)
	a = m.M
	if aY < 0 {
		goto a
	}
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[171])))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+52))
	a3 = m.Env.PyDict_SetItem(m, b, a0, a2)
	a = m.M
	if a3 < 0 {
		goto a
	}
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[172])))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+56))
	a8 = m.Env.PyDict_SetItem(m, b, a5, a7)
	a = m.M
	if a8 < 0 {
		goto a
	}
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[173])))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+60))
	bd = m.Env.PyDict_SetItem(m, b, ba, bc)
	a = m.M
	if bd < 0 {
		goto a
	}
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[174])))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+64))
	bi = m.Env.PyDict_SetItem(m, b, bf, bh)
	a = m.M
	if bi < 0 {
		goto a
	}
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[175])))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+68))
	bn = m.Env.PyDict_SetItem(m, b, bk, bm)
	a = m.M
	if bn < 0 {
		goto a
	}
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[176])))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	bs = m.Env.PyDict_SetItem(m, b, bp, br)
	a = m.M
	if bs < 0 {
		goto a
	}
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[177])))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+76))
	bx = m.Env.PyDict_SetItem(m, b, bu, bw)
	a = m.M
	if bx < 0 {
		goto a
	}
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[178])))
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+80))
	bC = m.Env.PyDict_SetItem(m, b, bz, bB)
	a = m.M
	if bC < 0 {
		goto a
	}
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[179])))
	bF = m.G5
	bG = m.Env.PyDict_SetItem(m, b, bE, bF)
	a = m.M
	if bG < 0 {
		goto a
	}
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[180])))
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+84))
	bL = m.Env.PyDict_SetItem(m, b, bI, bK)
	a = m.M
	if bL < 0 {
		goto a
	}
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[181])))
	bO = m.G26
	bP = m.Env.PyDict_SetItem(m, b, bN, bO)
	a = m.M
	if bP < 0 {
		goto a
	}
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[182])))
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
	Fn5981(m, l+88033, 414, l+1665)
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
func Fn5993(m *base.Module, l0 int32) {
	a := m.M
	var ao, ap, aq, ar, as, at, au, b, x, y, c, z, A, d, B, C int32
	var e, D, E, f, F, G, g, H, I, h, J, K, i, L, N, j int32
	var O, P, k, Q, R, l, S, T, n, U, V, o, W, X, p, Y int32
	var Z, q, aa, ab, r, ac, ad, s, ae, af, t, ag, ah, u, ai, aj int32
	var v, ak, al, w, am, an, av, aw int32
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
	if at != ar+3278 {
		goto a
	}
	au = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if au != 0 {
		goto w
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
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if w == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < am {
		goto v
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = an
	if an != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+160))
	m.T0[aw].(func(*base.Module, int32))(m, l0)
	a = m.M
w:
	return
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
	w = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[183])))
	if 7 < w {
		goto w
	}
	aw = *(*int32)(unsafe.Add(a, uint32(am)+16))
	if aw != 88 {
		goto w
	}
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[183]))) = w + 1
	*(*int32)(unsafe.Add(a, uint32(an+962084+w<<2)+uint32(_consts[184]))) = l0
	return
v:
	return
w:
	ax = *(*int32)(unsafe.Add(a, uint32(am)+160))
	m.T0[ax].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto v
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
	an = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	aL = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[186])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 40090
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 29282
	aq = m.G16
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, k+106922, b)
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
	Fn6255(m, al+40052, 1530, al+2714)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 40090
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 29282
	aI = m.G16
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, r+106922, b+32)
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
	R = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[187])))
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
	T = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[188])))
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
	Fn6255(m, X+40052, 1531, X+2714)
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
	au = Fn6687(m, l3, G, b+56, z, b+72, l2, j, at+40090, z)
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
	ap = Fn6687(m, l3, G, b+56, w, b+72, l2, j, ao+40090, w)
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
	ag = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	aC = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[190])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 27520
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29282
	aj = m.G16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, l+106922, b)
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
	Fn6255(m, ae+27456, 2442, ae+2714)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 27520
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 29282
	az = m.G16
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, n+106922, b+32)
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
	L = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[188])))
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
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[191])))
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
	an = Fn6687(m, l3, A, b+64, v, b+56, l2, k, am+27520, v)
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
	ai = Fn6687(m, l3, A, b+64, s, b+56, l2, k, ah+27520, s)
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
	Fn6255(m, V+27456, 2443, V+2714)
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
	aB = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[192])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n + 38454
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n + 107542
	ai = m.G16
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, n+106922, b+80)
	a = m.M
a:
	X = m.G1
	Fn6255(m, X+38372, 3389, X+2714)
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
	Fn6255(m, V+38372, j, V+2714)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C + 57257
	al = m.G17
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, C+67918, b+16)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 59616
	af = m.G17
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, x+67918, b)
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
	ab = Fn6687(m, l3, l1+l2<<2, b+144, s, b+140, l2, q, aa+38454, s)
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
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k + 38454
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = k + 107542
	ac = m.G16
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, k+106922, b+112)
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
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 27853
		ao = m.G17
		ap = *(*int32)(unsafe.Add(a, uint32(ao)))
		aq = m.Env.PyErr_Format(m, ap, E+67918, b+32)
		a = m.M
		g = 3393
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if F == 0 {
		G = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = G + 70416
		ar = m.G17
		as = *(*int32)(unsafe.Add(a, uint32(ar)))
		at = m.Env.PyErr_Format(m, as, G+67918, b+48)
		a = m.M
		g = 3394
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if H == 0 {
		I = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = I + 81298
		au = m.G17
		av = *(*int32)(unsafe.Add(a, uint32(au)))
		aw = m.Env.PyErr_Format(m, av, I+67918, b+64)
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
	f = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[193])))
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
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[194])))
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
func Fn8411(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, ad, b, l, ae, af, q, ag, ah, ai, aj, d, r, ak, al, am int32
	var s, e, t, an, ao, ap, aq, ar, h, u, v, w, x, y, z, as int32
	var f, A, at, au, av, B, C, aw, ax, g, D, E, F, G, H, I int32
	var n, J, K, i, L, N, O, P, j, Q, R, ay, S, T, az, aA int32
	var aB, U, k, V, W, o, X, Y, Z, aa, aC, c, aD, ab, aE, ac int32
	_, _, _ = am, av, aB
	p = 0
	ad = m.G0
	b = ad - 48
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ae {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	default:
		ac = p
	}
s:
	m.G0 = b + 48
	return ac
d:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ac = aE
	goto s
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8175(m, l0)
	a = m.M
	goto d
a:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aD == 0 {
		goto b
	}
	ab = m.G1
	Fn8383(m)
	a = m.M
	Fn8164(m, ab+47527, c, ab+1010)
	a = m.M
	goto b
c:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aa {
		goto b
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = aa + 1
	goto b
g:
	ay = *(*int32)(unsafe.Add(a, uint32(l)+8))
	S = *(*int32)(unsafe.Add(a, uint32(ay)+40))
	if S != 0 {
		goto t
	}
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 54630
	az = m.G17
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, T+67918, b+32)
	a = m.M
	c = 230
	goto a
h:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto i
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	j = 228
	if e == 0 {
		c = j
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		c = j
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		c = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = j
	goto a
r:
	if l2 != 0 {
		goto c
	}
	c = 230
	goto a
q:
	if l2 != 0 {
		goto g
	}
	c = 229
	goto a
p:
	af = m.G5
	if l2 == af {
		goto u
	}
	q = 227
	if l2 == 0 {
		c = q
		goto a
	}
	ag = m.G1
	ah = m.G16
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.Env.PyErr_SetString(m, ai, ag+68508)
	a = m.M
	c = q
	goto a
u:
	aj = *(*int32)(unsafe.Add(a, uint32(l)+8))
	d = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if d == 0 {
		r = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = r + 4667
		ak = m.G17
		al = *(*int32)(unsafe.Add(a, uint32(ak)))
		am = m.Env.PyErr_Format(m, al, r+67918, b)
		a = m.M
		c = 228
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = s + 1
v:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		goto h
	}
	t = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[195])))
	ao = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[196])))
	ap = m.Env.PyDict_SetItem(m, e, an, ao)
	a = m.M
	if ap < 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	h = m.Env.PyObject_VectorcallMethod(m, ar, b+36, int32(-2147483646), int32(0))
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto j
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto k
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	if h == 0 {
		c = 228
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < y {
		goto l
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	if z != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	as = *(*int32)(unsafe.Add(a, uint32(l)+8))
	f = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if f == 0 {
		A = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = A + 79134
		at = m.G17
		au = *(*int32)(unsafe.Add(a, uint32(at)))
		av = m.Env.PyErr_Format(m, au, A+67918, b+16)
		a = m.M
		c = 229
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = B + 1
w:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	g = m.Env.PyObject_VectorcallMethod(m, ax, b+36, int32(-2147483647), C)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto m
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	F = 229
	if g == 0 {
		c = F
		goto a
	}
	G = Fn8382(m, l0, g, b+44)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto n
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if G == 1 {
		goto x
	}
	if G != 0 {
		c = F
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+44))
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < J {
		goto o
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = K
	if K != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto g
x:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto d
t:
	U = Fn8382(m, l0, S, b+44)
	a = m.M
	if U == 1 {
		goto y
	}
	if U != 0 {
		c = 230
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+44))
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
y:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto d
}
func Fn8430(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ap, c, v, l, aq, p, ar, j, w, x, as, at, au, y, d, av int32
	var z, aw, A, ax, ay, e, n, B, az, aA, q, r, C, D, E, F int32
	var G, k, i, H, s, b, I, J, K, L, N, O, P, aB, aC, aD int32
	var f, Q, R, aE, aF, aG, aH, g, S, aI, aJ, T, U, V, W, X int32
	var Y, Z, aa, ab, o, ac, ad, ae, af, ag, ah, h, ai, t, aj, ak int32
	var al, am, an, ao, u int32
	_, _ = aD, aG
	ap = m.G0
	c = ap - 32
	m.G0 = c
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aq = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[199])))
	p = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[200])))
	ar = *(*int32)(unsafe.Add(a, uint32(p)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aq, p, ar)
	a = m.M
	if j == 0 {
		goto o
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < w {
		d = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = w + 1
	d = j
f:
	av = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[201])))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	A = *(*int32)(unsafe.Add(a, uint32(aw)+72))
	if A == 0 {
		goto p
	}
	ax = m.T0[A].(func(*base.Module, int32, int32) int32)(m, d, z)
	a = m.M
	e = ax
q:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto r
	}
	if 1073741823 < n {
		goto g
	}
	B = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	az = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aA = m.G32
	if az == aA {
		goto s
	}
	G = c + 24
	k = e
	i = 0
	H = -2147483648
t:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	b = Fn8157(m, k, G, H, s)
	a = m.M
	if i == s {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
b:
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto h
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	if b == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 1
u:
	O = *(*int32)(unsafe.Add(a, uint32(l)+48))
	if O != 0 {
		goto v
	}
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = P + 7417
	aB = m.G17
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, P+67918, c)
	a = m.M
	h = 0
c:
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ai {
		goto d
	}
	t = ai + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		ak = t
		goto w
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aj {
		goto d
	}
	ak = aj
w:
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = al
	if al != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	if h == 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		goto a
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a:
	ao = m.G1
	Fn8164(m, ao+7277, 324, ao+1010)
	a = m.M
	u = 0
i:
	m.G0 = c + 32
	return u
o:
	x = m.Env.PyErr_Occurred(m)
	a = m.M
	if x == 0 {
		goto x
	}
	as = m.G20
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_GivenExceptionMatches(m, x, at)
	a = m.M
	if au == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
x:
	y = Fn8167(m, p)
	a = m.M
	if y == 0 {
		goto a
	}
	d = y
	goto f
p:
	ay = m.Env.PyObject_GetAttr(m, d, z)
	a = m.M
	e = ay
	goto q
r:
	if 1073741823 < n {
		goto a
	}
	ah = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
s:
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
y:
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < D {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = D + 1
z:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto j
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	G = c + 20
	k = q
	i = r
	H = 1
	goto t
v:
	f = Fn8428(m, O)
	a = m.M
	if f == 0 {
		h = 0
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if Q == 0 {
		R = m.G1
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = R + 6617
		aE = m.G17
		aF = *(*int32)(unsafe.Add(a, uint32(aE)))
		aG = m.Env.PyErr_Format(m, aF, R+67918, c+16)
		a = m.M
		h = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	aH = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[202])))
	if g == 0 {
		h = f
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = S + 1
A:
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[203])))
	T = m.Env.PyObject_VectorcallMethod(m, aJ, c+20, int32(-2147483646), g)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		goto k
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
k:
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto l
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aa {
		goto n
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
n:
	if T == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l)+56))
	*(*int32)(unsafe.Add(a, uint32(l)+56)) = T
	if o == 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ac {
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	if ad != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	ae = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < af {
		u = ae
		goto i
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = af + 1
	u = ag
	goto i
}
func Fn8471(m *base.Module) int32 {
	a := m.M
	var G, b, q, d, l, H, I, J, K, L, r, j, N, O, P, Q int32
	var R, S, s, k, T, U, V, W, t, f, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, u, g, ag, ah, ai, aj, ak, al, am, an, ao, v, h int32
	var ap, aq, ar, as, at, au, av, w, i, aw, ax, ay, az, aA, aB, aC int32
	var x, c, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var y, aR, aS, aT, aU, z, e, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var a4, a5, a6, a7, A, B, C, o, D, p, E, F, n int32
	var a8, a9 int64
	G = m.G0
	b = G - 112
	m.G0 = b
	q = -1
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		n = q
		goto b
	}
	l = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[206])))
	K = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[207])))
	L = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[208])))
	r = Fn8480(m, b+44, b+48, J, K, L, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[209]))) = r
	if r == 0 {
		goto a
	}
	j = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N
	O = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	P = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[206])))
	R = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[213])))
	S = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[214])))
	s = Fn8480(m, b+40, b+48, Q, R, S, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[215]))) = s
	if s == 0 {
		goto a
	}
	k = m.G1
	a8 = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a8
	T = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T
	a9 = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_rotl(a9, int64(32))
	U = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[206])))
	V = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[218])))
	W = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[219])))
	t = Fn8480(m, b+36, b+48, U, V, W, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[220]))) = t
	if t == 0 {
		goto a
	}
	f = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[206])))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[225])))
	af = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[226])))
	u = Fn8480(m, b+32, b+48, ad, ae, af, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[227]))) = u
	if u == 0 {
		goto a
	}
	g = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = al
	am = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[206])))
	an = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[229])))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[230])))
	v = Fn8480(m, b+28, b+48, am, an, ao, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[231]))) = v
	if v == 0 {
		goto a
	}
	h = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = as
	at = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[206])))
	au = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[233])))
	av = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[234])))
	w = Fn8480(m, b+24, b+48, at, au, av, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[235]))) = w
	if w == 0 {
		goto a
	}
	i = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[206])))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[239])))
	aC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[240])))
	x = Fn8480(m, b+20, b+48, aA, aB, aC, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[241]))) = x
	if x == 0 {
		goto a
	}
	c = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aQ
	y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	aR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[206])))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[254])))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[255])))
	z = Fn8480(m, b+16, b+48, aS, aT, aU, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[256]))) = z
	if z == 0 {
		goto a
	}
	e = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[206])))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[262])))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[263])))
	A = Fn8480(m, b+12, b+48, a5, a6, a7, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[264]))) = A
	if A == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		n = 0
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	o = 0
	if C == o {
		F = o
		goto c
	}
	n = o
b:
	m.G0 = b + 112
	return n
c:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = F
	goto b
a:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		n = q
		goto b
	}
	p = -1
	E = D + p
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		n = p
		goto b
	}
	F = p
	goto c
}
func Fn8830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aG = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[265])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 95482
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 107542
	aq = m.G16
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, p+106922, b)
	a = m.M
b:
	ag = m.G1
	Fn8618(m, ag+95281, 996, ag+1614)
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
	Fn8618(m, ad+95281, 998, ad+1614)
	a = m.M
	k = 0
	goto i
d:
	aw = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[268])))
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
	H = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[269])))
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
	Q = Fn8604(m, j, O, P)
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
	E = Fn8614(m, t)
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
	ao = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[266])))
	t = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[267])))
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
	ak = Fn8719(m, l3, l1+l2<<2, b+64, b+60, l2, r, aj+95482)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 95482
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 107542
	al = m.G16
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, n+106922, b+32)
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
func Fn9186(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 69500
	ar = m.G17
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, G+67918, b)
	a = m.M
t:
	af = 1001
u:
	ag = 0
	f = ag
	g = ag
	h = af
a:
	Fn8853(m, g)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn8853(m, aZ)
	a = m.M
	Fn8853(m, f)
	a = m.M
	ah = m.G1
	Fn8894(m, ah+41918, h, ah+1770)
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
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[271])))
	s = Fn9187(m, b+28, aW)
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
	t = Fn8882(m, aY, b+24, -2147483647)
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
	Fn8927(m, t, n, n, n)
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
	J = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[270])))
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
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[272])))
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
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = P + 57819
		aL = m.G17
		aM = *(*int32)(unsafe.Add(a, uint32(aL)))
		aN = m.Env.PyErr_Format(m, aM, P+67918, b+16)
		a = m.M
		f = j
		g = 0
		h = k
		goto a
	}
	c = Fn9178(m, O, j)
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
	m.Env.PyErr_SetString(m, aU, aS+53211)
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
func Fn11004(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aB = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[273])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[274])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 89136
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 29282
	ak = m.G16
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, h+106922, b)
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
	Fn10774(m, ag+89064, 304, ag+3421)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 89136
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 29282
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, l+106922, b+32)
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
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av
	aw = m.G4
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	e = Fn10766(m, ax, b+68, -2147483647, C)
	a = m.M
	if e == C {
		goto h
	}
	D = 0
	Fn10808(m, e, D, D, D)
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
	Fn10774(m, T+89064, 305, T+3421)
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
	ao = Fn10963(m, l3, G, b+64, x, b+80, l2, g, an+89136, x)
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
	aj = Fn10963(m, l3, G, b+64, t, b+80, l2, g, ai+89136, t)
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
func Fn11045(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aI = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[276])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 70226
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 107542
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, p+106922, b)
	a = m.M
b:
	ai = m.G1
	Fn10774(m, ai+70194, 563, ai+3421)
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
	Fn10774(m, af+70194, 566, af+3421)
	a = m.M
	k = 0
	goto i
d:
	ay = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[279])))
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
	K = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[280])))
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
	U = Fn10766(m, j, R, S, T)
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
	G = Fn10781(m, v)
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
	aq = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[277])))
	v = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[278])))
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
	am = Fn10963(m, l3, l1+l2<<2, b+56, u, b+52, l2, s, al+70226, u)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 70226
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 107542
	an = m.G16
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, n+106922, b+32)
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
func Fn11103(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	am = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	aL = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[282])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 70879
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29282
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, l+106922, b)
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
	Fn10774(m, ak+70799, 1034, ak+3421)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 70879
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 29282
	aI = m.G16
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, r+106922, b+32)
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
	R = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[283])))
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
	T = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[284])))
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
	Fn10731(m, E)
	a = m.M
	Fn10731(m, D)
	a = m.M
	Y = m.G1
	Fn10774(m, Y+70799, 1035, Y+3421)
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
	at = Fn10963(m, l3, G, b+56, z, b+72, l2, k, as+70879, z)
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
	ao = Fn10963(m, l3, G, b+56, w, b+72, l2, k, an+70879, w)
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
func Fn11108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aH = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[285])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 80879
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 107542
	ar = m.G16
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, p+106922, b)
	a = m.M
b:
	ah = m.G1
	Fn10774(m, ah+80860, 1084, ah+3421)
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
	Fn10774(m, ae+80860, 1091, ae+3421)
	a = m.M
	g = 0
	goto d
e:
	ax = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[287])))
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
	e = Fn10766(m, j, R, S, T)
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
	Y = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[288])))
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
	I = Fn10781(m, x)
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
	ap = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[277])))
	x = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[286])))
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
	al = Fn10963(m, l3, l1+l2<<2, b+56, v, b+52, l2, t, ak+80879, v)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 80879
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 107542
	am = m.G16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, n+106922, b+32)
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
func Fn11116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, af, b, ag, s, t, y, u, ah, ai, g, k, aj, ak, al, l int32
	var z, e, am, A, an, B, ao, n, ap, aq, ar, C, D, as, f, c int32
	var o, E, at, au, d, j, F, G, av, H, I, J, v, K, L, aw int32
	var ax, ay, p, N, O, P, Q, az, aA, aB, R, aC, S, aD, aE, aF int32
	var T, U, V, W, X, Y, q, w, Z, h, aa, ab, i, ac, ad, ae int32
	var r int32
	var aG int64
	_, _, _ = al, ar, aB
	x = 0
	af = m.G0
	b = af - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = x
	ag = m.G1
	aG = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[289])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aG
	if l3 == x {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto b
	}
	if s == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n + 7859
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + 107542
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, n+106922, b+16)
	a = m.M
b:
	ae = m.G1
	Fn10774(m, ae+7840, 1168, ae+3421)
	a = m.M
	r = 0
e:
	m.G0 = b + 96
	return r
j:
	if f == 0 {
		goto a
	}
	c = m.Env.PyObject_GetIter(m, f)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if c == 0 {
		goto r
	}
	if 1073741823 < o {
		goto k
	}
	E = o + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at)+112))
	d = m.T0[au].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if d == 0 {
		goto s
	}
	j = m.Env.PySequence_List(m, c)
	a = m.M
	if j == 0 {
		goto t
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto l
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	av = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if av == 0 {
		goto u
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if H <= 1073741823 {
		goto v
	}
	h = d
f:
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		i = h
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		i = h
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	i = h
g:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		r = i
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		r = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	r = i
	goto e
w:
	as = m.Env.PyObject_GetAttr(m, e, A)
	a = m.M
	f = as
	goto j
x:
	if g == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	am = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[290])))
	an = *(*int32)(unsafe.Add(a, uint32(e)+4))
	B = *(*int32)(unsafe.Add(a, uint32(an)+72))
	if B == 0 {
		goto w
	}
	ao = m.T0[B].(func(*base.Module, int32, int32) int32)(m, e, A)
	a = m.M
	f = ao
	goto j
h:
	if l2 != 1 {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
i:
	u = 0
	ah = m.G1
	ai = Fn10963(m, l3, l1+l2<<2, b+80, u, b+92, l2, s, ah+7859, u)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ai < u {
		goto x
	}
	if l2 != 0 {
		e = g
		goto d
	}
	if g != 0 {
		e = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k + 7859
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k + 107542
	aj = m.G16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, k+106922, b+48)
	a = m.M
	goto b
p:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < y {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = y + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	goto i
m:
	if 1073741823 < w {
		h = q
		goto f
	}
	Z = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		h = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = q
	goto f
a:
	Y = m.G1
	Fn10774(m, Y+7840, 1172, Y+3421)
	a = m.M
	i = 0
	goto g
t:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		goto n
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
r:
	if 1073741823 < o {
		goto a
	}
	T = o + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
u:
	aC = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < S {
		goto z
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = S + 1
z:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	aF = m.G5
	q = aF
	w = aE
	goto m
v:
	R = H + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	q = d
	w = R
	goto m
s:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto o
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	v = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(v)+88))
	if K == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if L == 0 {
		goto c
	}
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = Fn10797(m, L, ax)
	a = m.M
	if ay == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(v)+88))
	N = 0
	*(*int32)(unsafe.Add(a, uint32(v)+88)) = N
	if p == N {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < O {
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = P
	if P != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q + 29282
	az = m.G34
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, Q+55781, b)
	a = m.M
	goto a
}
func Fn11127(m *base.Module) int32 {
	a := m.M
	var L, b, s, c, l, N, O, P, Q, R, t, j, S, T, U, V int32
	var W, X, u, f, Y, Z, aa, ab, ac, ad, ae, v, e, af, ag, ah int32
	var ai, aj, ak, al, am, w, g, an, ao, ap, aq, ar, as, at, x, h int32
	var au, av, aw, ax, ay, az, aA, y, n, aB, aC, aD, aE, aF, z, i int32
	var aG, aH, aI, aJ, aK, aL, aM, A, d, aN, B, aO, aP, aQ, aR, aS int32
	var aT, aU, C, o, aV, aW, aX, aY, aZ, D, k, a0, E, a1, a2, a3 int32
	var a4, F, G, H, q, I, r, J, K, p int32
	L = m.G0
	b = L - 80
	m.G0 = b
	s = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		p = s
		goto b
	}
	l = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[293])))
	Q = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[294])))
	R = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[295])))
	t = Fn11143(m, b+44, b+48, P, Q, R, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[296]))) = t
	if t == 0 {
		goto a
	}
	j = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = S
	T = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T
	U = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = U
	V = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[293])))
	W = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[300])))
	X = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[301])))
	u = Fn11143(m, b+40, b+48, V, W, X, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[302]))) = u
	if u == 0 {
		goto a
	}
	f = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[293])))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[306])))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[307])))
	v = Fn11143(m, b+36, b+48, ac, ad, ae, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[308]))) = v
	if v == 0 {
		goto a
	}
	e = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[293])))
	al = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[313])))
	am = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[314])))
	w = Fn11143(m, b+32, b+48, ak, al, am, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[315]))) = w
	if w == 0 {
		goto a
	}
	g = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[293])))
	as = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[320])))
	at = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[321])))
	x = Fn11143(m, b+28, b+48, ar, as, at, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[322]))) = x
	if x == 0 {
		goto a
	}
	h = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = au
	av = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[293])))
	az = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[326])))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[327])))
	y = Fn11143(m, b+24, b+48, ay, az, aA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[328]))) = y
	if y == 0 {
		goto a
	}
	n = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[293])))
	aE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[330])))
	aF = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[331])))
	z = Fn11143(m, b+20, b+48, aD, aE, aF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[332]))) = z
	if z == 0 {
		goto a
	}
	i = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[293])))
	aL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[335])))
	aM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[336])))
	A = Fn11143(m, b+16, b+48, aK, aL, aM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[337]))) = A
	if A == 0 {
		goto a
	}
	d = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aN
	B = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	aO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[293])))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[340])))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[341])))
	C = Fn11143(m, b+12, b+48, aS, aT, aU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[342]))) = C
	if C == 0 {
		goto a
	}
	o = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[293])))
	aY = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[344])))
	aZ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[345])))
	D = Fn11143(m, b+8, b+48, aX, aY, aZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[346]))) = D
	if D == 0 {
		goto a
	}
	k = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a0
	E = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[293])))
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[348])))
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[349])))
	F = Fn11143(m, b+4, b+48, a2, a3, a4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[350]))) = F
	if F == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		p = 0
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	q = 0
	if H == q {
		K = q
		goto c
	}
	p = q
b:
	m.G0 = b + 80
	return p
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = K
	goto b
a:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		p = s
		goto b
	}
	r = -1
	J = I + r
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		p = r
		goto b
	}
	K = r
	goto c
}
func Fn12218(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ai, b, aj, w, x, E, ak, al, g, q, am, an, ao, r, F int32
	var c, ap, G, aq, H, ar, s, as, at, au, I, J, av, h, i, aw int32
	var K, ax, L, ay, az, o, y, aA, N, aB, O, aC, aD, e, aE, P int32
	var aF, Q, aG, aH, d, R, S, aI, aJ, T, U, V, aK, t, z, W int32
	var p, f, X, A, Y, Z, u, aa, B, j, k, l, n, ab, ac, ad int32
	var v, ae, af, ag, ah, C int32
	var aL int64
	_, _ = ao, au
	D = 0
	ai = m.G0
	b = ai - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	aj = m.G1
	aL = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	if l3 == D {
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
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 95482
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 107542
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, s+106922, b)
	a = m.M
a:
	ah = m.G1
	Fn11831(m, ah+95419, 1455, ah+1278)
	a = m.M
	C = 0
g:
	m.G0 = b + 80
	return C
h:
	i = 0
	if h == i {
		j = i
		k = i
		l = i
		n = i
		goto b
	}
	aw = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[353])))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	if L == 0 {
		goto p
	}
	ay = m.T0[L].(func(*base.Module, int32, int32) int32)(m, c, K)
	a = m.M
	o = ay
q:
	if o != 0 {
		goto r
	}
	y = 0
	j = y
	k = y
	l = y
	n = h
b:
	Fn11790(m, n)
	a = m.M
	Fn11790(m, l)
	a = m.M
	Fn11790(m, j)
	a = m.M
	Fn11790(m, k)
	a = m.M
	ab = m.G1
	Fn11831(m, ab+95419, 1456, ab+1278)
	a = m.M
	ac = 0
	ad = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ad == ac {
		C = i
		goto g
	}
	v = ad
	ae = ac
s:
	af = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < af {
		goto i
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ag
	if ag != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	C = ae
	goto g
t:
	av = m.Env.PyObject_GetAttr(m, c, G)
	a = m.M
	h = av
	goto h
u:
	if g == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
c:
	ap = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[352])))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	if H == 0 {
		goto t
	}
	ar = m.T0[H].(func(*base.Module, int32, int32) int32)(m, c, G)
	a = m.M
	h = ar
	goto h
e:
	if l2 != 1 {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < F {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = F + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	c = r
	goto c
f:
	ak = m.G1
	al = Fn12017(m, l3, l1+l2<<2, b+64, b+76, l2, w, ak+95482)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if al < 0 {
		goto u
	}
	if l2 != 0 {
		c = g
		goto c
	}
	if g != 0 {
		c = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 95482
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 107542
	am = m.G16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, q+106922, b+32)
	a = m.M
	goto a
n:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < E {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = E + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto f
p:
	az = m.Env.PyObject_GetAttr(m, c, K)
	a = m.M
	o = az
	goto q
r:
	aA = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[354])))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if O == 0 {
		goto x
	}
	aC = m.T0[O].(func(*base.Module, int32, int32) int32)(m, c, N)
	a = m.M
	e = aC
y:
	if e != 0 {
		goto z
	}
	B = 0
j:
	j = B
	k = 0
	l = o
	n = h
	goto b
x:
	aD = m.Env.PyObject_GetAttr(m, c, N)
	a = m.M
	e = aD
	goto y
z:
	aE = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[355])))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if Q == 0 {
		goto A
	}
	aG = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, e, P)
	a = m.M
	d = aG
B:
	if d == 0 {
		B = e
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aJ = m.G27
	if aI != aJ {
		goto C
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if T <= 1073741823 {
		goto D
	}
	p = d
d:
	f = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if f == 0 {
		B = p
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
	X = m.Env.PyObject_Hash(m, f)
	a = m.M
	if X != -1 {
		goto E
	}
	A = 0
	j = A
	k = f
	l = A
	n = A
	goto b
A:
	aH = m.Env.PyObject_GetAttr(m, e, P)
	a = m.M
	d = aH
	goto B
l:
	if 1073741823 < z {
		p = t
		goto d
	}
	W = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		p = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	p = t
	goto d
C:
	V = m.Env.PyNumber_Long(m, d)
	a = m.M
	if V != 0 {
		goto F
	}
	j = 0
	k = d
	l = o
	n = h
	goto b
D:
	U = T + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	t = d
	z = U
	goto l
F:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	t = V
	z = aK
	goto l
E:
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
	u = 0
	aa = m.Env.PyLong_FromSsize_t(m, X)
	a = m.M
	if aa != 0 {
		v = c
		ae = aa
		goto s
	}
	j = u
	k = u
	l = u
	n = u
	goto b
}
func Fn12272(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ai, b, aj, w, x, E, ak, al, g, q, am, an, ao, r, F int32
	var c, ap, G, aq, H, ar, s, as, at, au, I, J, av, h, i, aw int32
	var K, ax, L, ay, az, o, y, aA, N, aB, O, aC, aD, e, aE, P int32
	var aF, Q, aG, aH, d, R, S, aI, aJ, T, U, V, aK, t, z, W int32
	var p, f, X, A, Y, Z, u, aa, B, j, k, l, n, ab, ac, ad int32
	var v, ae, af, ag, ah, C int32
	var aL int64
	_, _ = ao, au
	D = 0
	ai = m.G0
	b = ai - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	aj = m.G1
	aL = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	if l3 == D {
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
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 95482
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 107542
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, s+106922, b)
	a = m.M
a:
	ah = m.G1
	Fn11831(m, ah+95386, 2249, ah+1278)
	a = m.M
	C = 0
g:
	m.G0 = b + 80
	return C
h:
	i = 0
	if h == i {
		j = i
		k = i
		l = i
		n = i
		goto b
	}
	aw = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[353])))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	if L == 0 {
		goto p
	}
	ay = m.T0[L].(func(*base.Module, int32, int32) int32)(m, c, K)
	a = m.M
	o = ay
q:
	if o != 0 {
		goto r
	}
	y = 0
	j = y
	k = y
	l = y
	n = h
b:
	Fn11790(m, n)
	a = m.M
	Fn11790(m, l)
	a = m.M
	Fn11790(m, j)
	a = m.M
	Fn11790(m, k)
	a = m.M
	ab = m.G1
	Fn11831(m, ab+95386, 2250, ab+1278)
	a = m.M
	ac = 0
	ad = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ad == ac {
		C = i
		goto g
	}
	v = ad
	ae = ac
s:
	af = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < af {
		goto i
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ag
	if ag != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	C = ae
	goto g
t:
	av = m.Env.PyObject_GetAttr(m, c, G)
	a = m.M
	h = av
	goto h
u:
	if g == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
c:
	ap = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[352])))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	if H == 0 {
		goto t
	}
	ar = m.T0[H].(func(*base.Module, int32, int32) int32)(m, c, G)
	a = m.M
	h = ar
	goto h
e:
	if l2 != 1 {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < F {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = F + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	c = r
	goto c
f:
	ak = m.G1
	al = Fn12017(m, l3, l1+l2<<2, b+64, b+76, l2, w, ak+95482)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if al < 0 {
		goto u
	}
	if l2 != 0 {
		c = g
		goto c
	}
	if g != 0 {
		c = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 95482
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 107542
	am = m.G16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, q+106922, b+32)
	a = m.M
	goto a
n:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < E {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = E + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto f
p:
	az = m.Env.PyObject_GetAttr(m, c, K)
	a = m.M
	o = az
	goto q
r:
	aA = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[354])))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if O == 0 {
		goto x
	}
	aC = m.T0[O].(func(*base.Module, int32, int32) int32)(m, c, N)
	a = m.M
	e = aC
y:
	if e != 0 {
		goto z
	}
	B = 0
j:
	j = B
	k = 0
	l = o
	n = h
	goto b
x:
	aD = m.Env.PyObject_GetAttr(m, c, N)
	a = m.M
	e = aD
	goto y
z:
	aE = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[355])))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if Q == 0 {
		goto A
	}
	aG = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, e, P)
	a = m.M
	d = aG
B:
	if d == 0 {
		B = e
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aJ = m.G27
	if aI != aJ {
		goto C
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if T <= 1073741823 {
		goto D
	}
	p = d
d:
	f = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if f == 0 {
		B = p
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
	X = m.Env.PyObject_Hash(m, f)
	a = m.M
	if X != -1 {
		goto E
	}
	A = 0
	j = A
	k = f
	l = A
	n = A
	goto b
A:
	aH = m.Env.PyObject_GetAttr(m, e, P)
	a = m.M
	d = aH
	goto B
l:
	if 1073741823 < z {
		p = t
		goto d
	}
	W = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		p = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	p = t
	goto d
C:
	V = m.Env.PyNumber_Long(m, d)
	a = m.M
	if V != 0 {
		goto F
	}
	j = 0
	k = d
	l = o
	n = h
	goto b
D:
	U = T + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	t = d
	z = U
	goto l
F:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	t = V
	z = aK
	goto l
E:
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
	u = 0
	aa = m.Env.PyLong_FromSsize_t(m, X)
	a = m.M
	if aa != 0 {
		v = c
		ae = aa
		goto s
	}
	j = u
	k = u
	l = u
	n = u
	goto b
}
func Fn12277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aM = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[351])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 78765
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 107542
	an = m.G16
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, s+106922, b)
	a = m.M
b:
	ac = m.G1
	Fn11831(m, ac+78702, 2273, ac+1278)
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
	F = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[356])))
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
	R = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[354])))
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
	Fn11790(m, o)
	a = m.M
	Fn11790(m, n)
	a = m.M
	Y = m.G1
	Fn11831(m, Y+78702, 2275, Y+1278)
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
	B = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[352])))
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
	ag = Fn12017(m, l3, l1+l2<<2, b+64, b+76, l2, v, af+78765)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 78765
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 107542
	ah = m.G16
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, q+106922, b+32)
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
	U = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[357])))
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
