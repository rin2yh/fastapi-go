//go:build !arm64 && !amd64

package p114

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p113"
	"unsafe"
)

func Fn580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, ad, b, ae, s, t, y, af, ag, e, l, ah, ai, aj, n, z int32
	var f, A, ak, u, al, i, B, o, am, an, ao, C, D, E, ap, aq int32
	var ar, F, c, as, G, at, H, au, av, d, p, I, aw, ax, v, w int32
	var J, K, L, N, j, g, O, P, Q, q, R, S, T, U, V, W int32
	var X, Y, Z, h, r, aa, ab, ac, k int32
	var ay int64
	_, _ = aj, ao
	x = 0
	ad = m.G0
	b = ad - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	ae = m.G1
	ay = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	if l3 == x {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 57184
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 89434
	am = m.G13
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, o+88888, b)
	a = m.M
a:
	ac = m.G1
	Fn363(m, ac+57166, 146, ac+1587)
	a = m.M
	k = 0
c:
	m.G0 = b + 64
	return k
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if r == 0 {
		k = h
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aa {
		k = h
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ab
	if ab != 0 {
		k = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = h
	goto c
b:
	Z = m.G1
	Fn363(m, Z+57166, 153, Z+1587)
	a = m.M
	h = 0
	goto d
e:
	as = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[3])))
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = *(*int32)(unsafe.Add(a, uint32(at)+72))
	if H == 0 {
		goto p
	}
	au = m.T0[H].(func(*base.Module, int32, int32) int32)(m, c, G)
	a = m.M
	d = au
q:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto r
	}
	if 1073741823 < p {
		goto j
	}
	I = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ax = m.G28
	if aw == ax {
		goto s
	}
	j = d
	g = 0
	O = b + 60
	P = -2147483647
t:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	Q = 0
	q = Fn352(m, j, O, P, Q)
	a = m.M
	if g == Q {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		goto f
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		goto k
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	if q == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < V {
		goto l
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = W
	if W != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		h = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = X + 1
	h = f
	goto d
u:
	E = m.Env.PyErr_Occurred(m)
	a = m.M
	if E == 0 {
		goto v
	}
	ap = m.G15
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_GivenExceptionMatches(m, E, aq)
	a = m.M
	if ar == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
v:
	F = Fn366(m, u)
	a = m.M
	if F == 0 {
		goto b
	}
	c = F
	goto e
w:
	if e == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
g:
	A = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[1])))
	u = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[2])))
	al = *(*int32)(unsafe.Add(a, uint32(u)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, ak, u, al)
	a = m.M
	if i == 0 {
		goto u
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < B {
		c = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = B + 1
	c = i
	goto e
h:
	if l2 != 1 {
		goto o
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < z {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = z + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	f = n
	goto g
i:
	af = m.G1
	ag = Fn574(m, l3, l1+l2<<2, b+56, b+52, l2, s, af+57184)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ag < 0 {
		goto w
	}
	if l2 != 0 {
		f = e
		goto g
	}
	if e != 0 {
		f = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 57184
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 89434
	ah = m.G13
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, l+88888, b+32)
	a = m.M
	goto a
n:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < y {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = y + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	goto i
p:
	av = m.Env.PyObject_GetAttr(m, c, G)
	a = m.M
	d = av
	goto q
r:
	if 1073741823 < p {
		goto b
	}
	Y = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
s:
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
z:
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
A:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto m
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	j = v
	g = w
	O = b + 56
	P = 2
	goto t
}
func Fn1176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, b, A, ad, l, B, r, C, s, D, t, ae, af, u, E, v int32
	var F, n, ag, ah, ai, w, aj, ak, G, x, y, H, al, I, J, z int32
	var d, e, am, an, ao, ap, K, aq, L, h, f, ar, N, as, at, c int32
	var O, P, Q, au, av, i, R, S, g, T, U, V, W, j, o, aw int32
	var ax, ay, p, X, Y, q, Z, aa, ab, k int32
	var az int64
	_, _ = ai, ay
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	az = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	if l3 == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto g
	}
	B = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto h
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 57714
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 18628
	ag = m.G13
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, n+88888, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	ab = m.G1
	Fn956(m, ab+57685, 506, ab+1451)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	if Y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 57714
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 18628
	aw = m.G13
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, o+88888, b+32)
	a = m.M
	goto b
q:
	j = d + 2
	goto a
r:
	j = d + 3
	goto a
e:
	aq = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[6])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+4))
	N = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if N == 0 {
		goto s
	}
	as = m.T0[N].(func(*base.Module, int32, int32) int32)(m, f, L)
	a = m.M
	c = as
t:
	if c == 0 {
		goto i
	}
	O = m.Env.PySequence_Contains(m, c, h)
	a = m.M
	if O < 0 {
		goto i
	}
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
	au = m.G12
	av = m.G11
	if O == 1 {
		goto u
	}
	i = au
v:
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < R {
		g = i
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = R + 1
	g = i
k:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if h == 0 {
		k = g
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		k = g
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		k = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = g
	goto d
m:
	G = (2 - l2) & 3
	if G == 0 {
		z = l2
		goto w
	}
	x = l2
	y = b + 72 + l2<<2
	H = G
x:
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	if al == 0 {
		j = x
		goto a
	}
	I = x + 1
	J = H + -1
	if J != 0 {
		x = I
		y = y + 4
		H = J
		goto x
	}
	z = I
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = z
	e = b + 72 + z<<2
y:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if am == 0 {
		j = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if an != 0 {
		goto z
	}
	j = d + 1
	goto a
n:
	w = 0
	aj = m.G1
	ak = Fn1094(m, l3, B, b+56, w, b+72, l2, l, aj+57714, w)
	a = m.M
	if ak < w {
		goto b
	}
	goto m
g:
	if l2 != 2 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto e
h:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = 0
	ae = m.G1
	af = Fn1094(m, l3, B, b+56, t, b+72, l2, l, ae+57714, t)
	a = m.M
	if af < t {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto m
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto h
z:
	ao = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ao == 0 {
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ap == 0 {
		goto r
	}
	K = d + 4
	if K != 2 {
		d = K
		e = e + 16
		goto y
	}
	goto e
s:
	at = m.Env.PyObject_GetAttr(m, f, L)
	a = m.M
	c = at
	goto t
i:
	Fn926(m, c)
	a = m.M
	S = m.G1
	Fn956(m, S+57685, 512, S+1451)
	a = m.M
	g = 0
	goto k
u:
	i = av
	goto v
}
func Fn1361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, af, b, ag, r, s, C, ah, ai, g, l, aj, ak, al, n, D int32
	var c, t, am, E, o, an, ao, ap, F, G, H, aq, ar, as, at, I int32
	var h, au, av, d, aw, J, ax, K, ay, az, e, p, L, aA, aB, u int32
	var v, N, O, P, Q, j, R, w, S, k, T, U, V, W, X, Y int32
	var Z, f, aa, x, ab, ac, y, aC, z, q, A, ad, ae, i int32
	var aD int64
	_, _ = al, ap
	B = 0
	af = m.G0
	b = af - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	ag = m.G1
	aD = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	if l3 == B {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto b
	}
	if r == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 23716
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 89434
	an = m.G13
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, o+88888, b)
	a = m.M
b:
	ae = m.G1
	Fn1227(m, ae+23693, 94, ae+1069)
	a = m.M
	i = 0
c:
	m.G0 = b + 64
	return i
g:
	if 1073741823 < z {
		i = q
		goto c
	}
	ad = z + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ad
	if ad != 0 {
		i = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	i = q
	goto c
n:
	aq = m.G41
	if t == aq {
		goto o
	}
	ar = m.G41
	as = m.Env.PyType_IsSubtype(m, t, ar)
	a = m.M
	if as == 0 {
		goto p
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	at = m.G32
	I = Fn1223(m, at, b+60, -2147483647)
	a = m.M
	if I != 0 {
		ac = I
		y = c
		goto q
	}
	f = 98
a:
	aa = m.G1
	Fn1227(m, aa+23693, f, aa+1069)
	a = m.M
	x = 0
	ab = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ab == x {
		i = x
		goto c
	}
	ac = x
	y = ab
q:
	aC = *(*int32)(unsafe.Add(a, uint32(y)))
	z = aC
	q = ac
	A = y
	goto g
r:
	H = E + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	z = H
	q = c
	A = c
	goto g
s:
	if g == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(t)+87)))
	if am&8 == 0 {
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if E <= 1073741823 {
		goto r
	}
	i = c
	goto c
e:
	if l2 != 1 {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < D {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = D + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	c = n
	goto d
f:
	ah = m.G1
	ai = Fn1354(m, l3, l1+l2<<2, b+56, b+52, l2, r, ah+23716)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ai < 0 {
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 23716
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 89434
	aj = m.G13
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, l+88888, b+32)
	a = m.M
	goto b
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	goto f
p:
	h = 100
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[8])))
	d = Fn1220(m, av)
	a = m.M
	if d == 0 {
		f = h
		goto a
	}
	aw = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[9])))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	if K == 0 {
		goto v
	}
	ay = m.T0[K].(func(*base.Module, int32, int32) int32)(m, d, J)
	a = m.M
	e = ay
w:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto x
	}
	if 1073741823 < p {
		goto h
	}
	L = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	aA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aB = m.G28
	if aA == aB {
		goto y
	}
	j = e
	R = b + 60
	w = 0
	S = -2147483648
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	k = Fn1223(m, j, R, S)
	a = m.M
	Fn1203(m, w)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		goto i
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	if k == 0 {
		f = h
		goto a
	}
	V = 0
	Fn1264(m, k, V, V)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < W {
		f = h
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	if X == 0 {
		Z = k
		goto j
	}
	f = h
	goto a
v:
	az = m.Env.PyObject_GetAttr(m, d, J)
	a = m.M
	e = az
	goto w
j:
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	f = h
	goto a
x:
	if 1073741823 < p {
		f = h
		goto a
	}
	Y = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		f = h
		goto a
	}
	Z = d
	goto j
y:
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	v = *(*int32)(unsafe.Add(a, uint32(e)+12))
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < N {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = N + 1
A:
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < O {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = O + 1
B:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	j = u
	R = b + 56
	w = v
	S = 1
	goto z
}
func Fn1914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ag, b, ah, t, u, z, v, ai, aj, d, l, ak, al, am, n int32
	var A, o, B, an, w, ao, g, C, p, ap, aq, ar, D, E, F, as int32
	var at, au, G, c, av, aw, q, e, H, I, J, K, ax, L, x, ay int32
	var N, h, f, i, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var r, aa, ab, ac, j, s, ad, ae, af, k int32
	var az int64
	_, _ = am, ar
	y = 0
	ag = m.G0
	b = ag - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	ah = m.G1
	az = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	if l3 == y {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto a
	}
	if t == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 60761
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 89434
	ap = m.G13
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, p+88888, b)
	a = m.M
a:
	af = m.G1
	Fn1783(m, af+60735, 281, af+2303)
	a = m.M
	k = 0
c:
	m.G0 = b + 64
	return k
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if s == 0 {
		k = j
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ad {
		k = j
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ae
	if ae != 0 {
		k = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = j
	goto c
b:
	ac = m.G1
	Fn1783(m, ac+60735, 291, ac+2303)
	a = m.M
	j = 0
	goto i
d:
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = m.G28
	if av != aw {
		goto q
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = H + 1
r:
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < I {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = I + 1
s:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto j
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	ax = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[13])))
	if L == 0 {
		goto t
	}
	h = q
	f = L
	i = e
	O = b + 56
	P = 1
u:
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = Q + 1
v:
	R = m.Env.PyObject_Vectorcall(m, h, O, P, f)
	a = m.M
	if i == 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		goto k
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	if V != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < W {
		goto l
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	if R == 0 {
		goto b
	}
	j = R
	goto i
w:
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		goto x
	}
	as = m.G15
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_GivenExceptionMatches(m, F, at)
	a = m.M
	if au == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
x:
	G = Fn1799(m, w)
	a = m.M
	if G == 0 {
		goto b
	}
	c = G
	goto d
y:
	if d == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
f:
	B = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[11])))
	w = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[12])))
	ao = *(*int32)(unsafe.Add(a, uint32(w)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, an, w, ao)
	a = m.M
	if g == 0 {
		goto w
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		c = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = C + 1
	c = g
	goto d
g:
	if l2 != 1 {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < A {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = A + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	o = n
	goto f
h:
	v = 0
	ai = m.G1
	aj = Fn1888(m, l3, l1+l2<<2, b+56, v, b+52, l2, t, ai+60761, v)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aj < v {
		goto y
	}
	if l2 != 0 {
		o = d
		goto f
	}
	if d != 0 {
		o = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 60761
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 89434
	ak = m.G13
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, l+88888, b+32)
	a = m.M
	goto a
o:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < z {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = z + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	goto h
m:
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aa {
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ab
	if ab != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto b
t:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto n
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	r = q
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	ay = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[13])))
	if N == x {
		r = c
		goto m
	}
	h = c
	f = N
	i = x
	O = b + 60
	P = -2147483648
	goto u
}
func Fn2012(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, af, b, ag, v, w, A, x, ah, ai, f, l, aj, ak, al, n int32
	var B, i, C, o, D, am, E, F, g, an, p, ao, ap, aq, G, H int32
	var ar, I, J, K, L, N, d, O, q, r, h, s, as, c, at, P int32
	var t, Q, R, j, S, T, U, V, W, X, Y, Z, aa, ab, e, u int32
	var ac, ad, k int32
	var au, y, ae int64
	_, _, _ = al, an, aq
	z = 0
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	ag = m.G1
	au = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	if l3 == z {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto a
	}
	if v == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 17663
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 89434
	ao = m.G13
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, p+88888, b)
	a = m.M
a:
	N = m.G1
	Fn1783(m, N+17637, 5017, N+2303)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		k = e
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ac {
		k = e
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ad
	if ad != 0 {
		k = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	k = e
	goto c
i:
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	e = ab
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = h
	if r == 0 {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < W {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = W + 1
j:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = r
	if s == 0 {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < X {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = X + 1
k:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = s
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		e = c
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		e = c
		goto b
	}
	aa = d
	ab = c
	goto i
p:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	goto d
e:
	S = m.G1
	Fn1783(m, S+17637, 5017, S+2303)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		e = 0
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	V = 0
	if U != 0 {
		e = V
		goto b
	}
	aa = j
	ab = V
	goto i
l:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = O + 1
q:
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[17])))
	h = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[18])))
	s = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[19])))
	as = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[20])))
	c = m.Env.X_PyObject_GC_New(m, as)
	a = m.M
	if c == 0 {
		j = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	at = m.G2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = at + 927
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = P + 1
r:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = t
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(t)
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ae
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = t
	if h == t {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Q + 1
s:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = h
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < R {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = R + 1
	goto d
m:
	ar = *(*int32)(unsafe.Add(a, uint32(o)+152))
	I = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if I != 0 {
		d = I
		goto l
	}
	J = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
		j = J
		goto e
	}
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(L))) = K + 1
	j = L
	goto e
t:
	if f == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
f:
	C = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[15])))
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[16])))
	if D < 1 {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if am != 28 {
		goto m
	}
	E = m.G1
	F = D + -1
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[16]))) = F
	g = *(*int32)(unsafe.Add(a, uint32(E+767428+F<<2)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 0
	y = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(g))) = y
	an = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	d = g
	goto l
g:
	if l2 != 1 {
		goto o
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	i = n
	goto f
h:
	x = 0
	ah = m.G1
	ai = Fn1888(m, l3, l1+l2<<2, b+64, x, b+76, l2, v, ah+17663, x)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ai < x {
		goto t
	}
	if l2 != 0 {
		i = f
		goto f
	}
	if f != 0 {
		i = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 17663
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 89434
	aj = m.G13
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, l+88888, b+32)
	a = m.M
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < A {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = A + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto h
}
func Fn2117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, b, w, ag, j, x, p, y, q, z, ah, ai, r, A, s, B int32
	var k, aj, ak, al, am, an, C, t, u, D, ao, E, F, v, d, e int32
	var ap, aq, ar, as, G, H, I, J, f, c, at, K, au, av, L, N int32
	var aw, O, ax, P, ay, az, Q, R, S, T, U, V, g, W, X, Y int32
	var Z, h, l, aA, aB, aC, n, aa, ab, o, ac, ad, ae, i int32
	var aD int64
	_, _ = al, aC
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	aD = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	if l3 == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto g
	}
	x = l1 + l2<<2
	switch l2 {
	case 0:
		goto l
	case 1:
		goto h
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 18628
	aj = m.G13
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, k+88888, b)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	ae = m.G1
	Fn2054(m, ae+65354, 128, ae+1208)
	a = m.M
	i = 0
d:
	m.G0 = b + 80
	return i
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 18628
	aA = m.G13
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, l+88888, b+32)
	a = m.M
	goto b
o:
	h = d + 2
	goto a
p:
	h = d + 3
	goto a
e:
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[24])))
	J = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[25])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = *(*int32)(unsafe.Add(a, uint32(at)+76))
	if K == 0 {
		goto q
	}
	au = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, c, J, I)
	a = m.M
	L = au
r:
	N = 0
	if N <= L {
		goto s
	}
	U = 129
t:
	V = m.G1
	Fn2054(m, V+65354, U, V+1208)
	a = m.M
	g = N
i:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto j
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if f == 0 {
		i = g
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		i = g
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		i = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = g
	goto d
k:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto u
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
v:
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if ao == 0 {
		h = t
		goto a
	}
	E = t + 1
	F = D + -1
	if F != 0 {
		t = E
		u = u + 4
		D = F
		goto v
	}
	v = E
u:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = v
	e = b + 72 + v<<2
w:
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if ap == 0 {
		h = d
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aq != 0 {
		goto x
	}
	h = d + 1
	goto a
l:
	am = m.G1
	an = Fn2100(m, l3, x, b+56, b+72, l2, j, am+68419)
	a = m.M
	if an < 0 {
		goto b
	}
	goto k
g:
	if l2 != 2 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto e
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	ah = m.G1
	ai = Fn2100(m, l3, x, b+56, b+72, l2, j, ah+68419)
	a = m.M
	if ai < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto h
x:
	ar = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ar == 0 {
		goto o
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if as == 0 {
		goto p
	}
	G = d + 4
	if G != 2 {
		d = G
		e = e + 16
		goto w
	}
	goto e
q:
	av = m.Env.PyObject_SetAttr(m, c, J, I)
	a = m.M
	L = av
	goto r
s:
	aw = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[26])))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(ax)+76))
	if P == 0 {
		goto C
	}
	ay = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, c, O, f)
	a = m.M
	Q = ay
D:
	if 0 <= Q {
		goto E
	}
	U = 130
	goto t
C:
	az = m.Env.PyObject_SetAttr(m, c, O, f)
	a = m.M
	Q = az
	goto D
E:
	R = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		g = R
		goto i
	}
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(T))) = S + 1
	g = T
	goto i
}
func Fn2419(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ab, b, C, j, D, r, E, s, F, t, G, ac, ad, u, H int32
	var v, I, w, J, k, ae, af, ag, ah, ai, K, L, x, y, aj, z int32
	var A, c, d, ak, al, am, an, N, e, f, g, l, O, P, Q, R int32
	var S, T, h, n, ao, ap, aq, o, U, V, p, W, X, q, Y, Z int32
	var aa, i int32
	var ar, as int64
	_, _ = ag, aq
	B = 0
	ab = m.G0
	b = ab - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	C = m.G1
	ar = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	if l3 == B {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
		goto j
	}
	D = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 42833
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 18628
	ae = m.G13
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+88888, b)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	aa = m.G1
	Fn2215(m, aa+42788, 881, aa+741)
	a = m.M
	i = 0
e:
	m.G0 = b + 96
	return i
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 42833
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 18628
	ao = m.G13
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, n+88888, b+32)
	a = m.M
	goto c
q:
	h = d + 2
	goto a
r:
	h = d + 3
	goto a
s:
	h = l2 + y
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	l = Fn2420(m, e, f, g)
	a = m.M
	if e == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto h
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if f == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto i
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if g == 0 {
		i = l
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		i = l
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		i = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = l
	goto e
m:
	K = 3
	L = l2 & K
	if L == K {
		A = l2
		goto t
	}
	x = b + 80 + l2<<2
	y = 0
u:
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	if aj == 0 {
		goto s
	}
	z = y + 1
	if L^z != 3 {
		x = x + 4
		y = z
		goto u
	}
	A = l2 + z
t:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + A<<2
	d = A
v:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak == 0 {
		h = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if al != 0 {
		goto w
	}
	h = d + 1
	goto a
n:
	ah = m.G1
	ai = Fn2322(m, l3, D, b+64, b+80, l2, j, ah+42833)
	a = m.M
	if ai < 0 {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto b
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	ac = m.G1
	ad = Fn2322(m, l3, D, b+64, b+80, l2, j, ac+42833)
	a = m.M
	if ad < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto k
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	goto l
w:
	am = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if am == 0 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if an == 0 {
		goto r
	}
	N = d + 4
	if N != 3 {
		c = c + 16
		d = N
		goto v
	}
	goto b
	goto b
}
func Fn2441(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ab, b, C, j, D, r, E, s, F, t, G, ac, ad, u, H int32
	var v, I, w, J, k, ae, af, ag, ah, ai, K, L, x, y, aj, z int32
	var A, c, d, ak, al, am, an, N, e, f, g, l, O, P, Q, R int32
	var S, T, h, n, ao, ap, aq, o, U, V, p, W, X, q, Y, Z int32
	var aa, i int32
	var ar, as int64
	_, _ = ag, aq
	B = 0
	ab = m.G0
	b = ab - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	C = m.G1
	ar = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	if l3 == B {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
		goto j
	}
	D = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 42833
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 18628
	ae = m.G13
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+88888, b)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	aa = m.G1
	Fn2215(m, aa+42729, 1151, aa+741)
	a = m.M
	i = 0
e:
	m.G0 = b + 96
	return i
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 42833
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 18628
	ao = m.G13
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, n+88888, b+32)
	a = m.M
	goto c
q:
	h = d + 2
	goto a
r:
	h = d + 3
	goto a
s:
	h = l2 + y
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	l = Fn2442(m, e, f, g)
	a = m.M
	if e == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto h
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if f == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto i
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if g == 0 {
		i = l
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		i = l
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		i = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = l
	goto e
m:
	K = 3
	L = l2 & K
	if L == K {
		A = l2
		goto t
	}
	x = b + 80 + l2<<2
	y = 0
u:
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	if aj == 0 {
		goto s
	}
	z = y + 1
	if L^z != 3 {
		x = x + 4
		y = z
		goto u
	}
	A = l2 + z
t:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + A<<2
	d = A
v:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak == 0 {
		h = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if al != 0 {
		goto w
	}
	h = d + 1
	goto a
n:
	ah = m.G1
	ai = Fn2322(m, l3, D, b+64, b+80, l2, j, ah+42833)
	a = m.M
	if ai < 0 {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto b
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	ac = m.G1
	ad = Fn2322(m, l3, D, b+64, b+80, l2, j, ac+42833)
	a = m.M
	if ad < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto k
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	goto l
w:
	am = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if am == 0 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if an == 0 {
		goto r
	}
	N = d + 4
	if N != 3 {
		c = c + 16
		d = N
		goto v
	}
	goto b
	goto b
}
func Fn2486(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, ab, b, ac, r, s, v, ad, ae, f, k, af, ag, ah, l, w int32
	var c, ai, x, aj, y, ak, n, al, am, an, z, A, ao, h, i, B int32
	var C, ap, aq, D, ar, E, as, at, e, au, av, F, o, G, aw, H int32
	var ax, I, ay, az, d, J, K, L, aA, aB, p, N, t, O, P, Q int32
	var R, S, T, U, V, W, g, X, j, Y, Z, aa, q int32
	var aC int64
	_, _ = ah, an
	u = 0
	ab = m.G0
	b = ab - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	ac = m.G1
	aC = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	if l3 == u {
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
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 41148
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 89434
	al = m.G13
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, n+88888, b)
	a = m.M
b:
	aa = m.G1
	Fn2215(m, aa+40765, 2132, aa+741)
	a = m.M
	q = 0
e:
	m.G0 = b + 64
	return q
i:
	i = 2134
	if h == 0 {
		g = i
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < B {
		goto j
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = C
	if C != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	ap = m.G5
	if h == ap {
		goto c
	}
	aq = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[30])))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if E == 0 {
		goto o
	}
	as = m.T0[E].(func(*base.Module, int32, int32) int32)(m, c, D)
	a = m.M
	e = as
p:
	if e == 0 {
		g = i
		goto a
	}
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[31])))
	F = m.Env.PyObject_HasAttrWithError(m, e, av)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if F == -1 {
		goto q
	}
	if 1073741823 < o {
		goto k
	}
	G = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	if F == 0 {
		goto c
	}
	aw = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[30])))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	if I == 0 {
		goto r
	}
	ay = m.T0[I].(func(*base.Module, int32, int32) int32)(m, c, H)
	a = m.M
	d = ay
s:
	J = 2135
	if d == 0 {
		g = J
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = K + 1
t:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	p = m.Env.PyObject_VectorcallMethod(m, aB, b+56, int32(-2147483647), L)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto f
	}
	t = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		P = t
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto f
	}
	P = O
u:
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	if p == 0 {
		g = J
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < R {
		goto c
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = S
	if S != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
c:
	T = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		j = T
		goto l
	}
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(V))) = U + 1
	j = V
l:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		q = j
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		q = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = j
	goto e
v:
	ao = m.Env.PyObject_GetAttr(m, c, x)
	a = m.M
	h = ao
	goto i
w:
	if f == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
d:
	ai = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[30])))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(aj)+72))
	if y == 0 {
		goto v
	}
	ak = m.T0[y].(func(*base.Module, int32, int32) int32)(m, c, x)
	a = m.M
	h = ak
	goto i
g:
	if l2 != 1 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		c = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
	c = l
	goto d
h:
	ad = m.G1
	ae = Fn2322(m, l3, l1+l2<<2, b+56, b+52, l2, r, ad+41148)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ae < 0 {
		goto w
	}
	if l2 != 0 {
		c = f
		goto d
	}
	if f != 0 {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 41148
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 89434
	af = m.G13
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, k+88888, b+32)
	a = m.M
	goto b
m:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < v {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = v + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	goto h
a:
	X = m.G1
	Fn2215(m, X+40765, g, X+741)
	a = m.M
	j = 0
	goto l
q:
	if 1073741823 < o {
		g = i
		goto a
	}
	W = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
		g = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = i
	goto a
o:
	at = m.Env.PyObject_GetAttr(m, c, D)
	a = m.M
	e = at
	goto p
r:
	az = m.Env.PyObject_GetAttr(m, c, H)
	a = m.M
	d = az
	goto s
}
func Fn2487(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, ab, b, ac, r, s, v, ad, ae, f, k, af, ag, ah, l, w int32
	var c, ai, x, aj, y, ak, n, al, am, an, z, A, ao, h, i, B int32
	var C, ap, aq, D, ar, E, as, at, e, au, av, F, o, G, aw, H int32
	var ax, I, ay, az, d, J, K, L, aA, aB, p, N, t, O, P, Q int32
	var R, S, T, U, V, W, g, X, j, Y, Z, aa, q int32
	var aC int64
	_, _ = ah, an
	u = 0
	ab = m.G0
	b = ab - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	ac = m.G1
	aC = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	if l3 == u {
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
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 46041
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 89434
	al = m.G13
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, n+88888, b)
	a = m.M
b:
	aa = m.G1
	Fn2215(m, aa+45409, 2137, aa+741)
	a = m.M
	q = 0
e:
	m.G0 = b + 64
	return q
i:
	i = 2139
	if h == 0 {
		g = i
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < B {
		goto j
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = C
	if C != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	ap = m.G5
	if h == ap {
		goto c
	}
	aq = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[30])))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if E == 0 {
		goto o
	}
	as = m.T0[E].(func(*base.Module, int32, int32) int32)(m, c, D)
	a = m.M
	e = as
p:
	if e == 0 {
		g = i
		goto a
	}
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[32])))
	F = m.Env.PyObject_HasAttrWithError(m, e, av)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if F == -1 {
		goto q
	}
	if 1073741823 < o {
		goto k
	}
	G = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	if F == 0 {
		goto c
	}
	aw = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[30])))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	if I == 0 {
		goto r
	}
	ay = m.T0[I].(func(*base.Module, int32, int32) int32)(m, c, H)
	a = m.M
	d = ay
s:
	J = 2140
	if d == 0 {
		g = J
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = K + 1
t:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	p = m.Env.PyObject_VectorcallMethod(m, aB, b+56, int32(-2147483647), L)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto f
	}
	t = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		P = t
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto f
	}
	P = O
u:
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	if p == 0 {
		g = J
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < R {
		goto c
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = S
	if S != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
c:
	T = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		j = T
		goto l
	}
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(V))) = U + 1
	j = V
l:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		q = j
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		q = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = j
	goto e
v:
	ao = m.Env.PyObject_GetAttr(m, c, x)
	a = m.M
	h = ao
	goto i
w:
	if f == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
d:
	ai = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[30])))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(aj)+72))
	if y == 0 {
		goto v
	}
	ak = m.T0[y].(func(*base.Module, int32, int32) int32)(m, c, x)
	a = m.M
	h = ak
	goto i
g:
	if l2 != 1 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		c = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
	c = l
	goto d
h:
	ad = m.G1
	ae = Fn2322(m, l3, l1+l2<<2, b+56, b+52, l2, r, ad+46041)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ae < 0 {
		goto w
	}
	if l2 != 0 {
		c = f
		goto d
	}
	if f != 0 {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 46041
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 89434
	af = m.G13
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, k+88888, b+32)
	a = m.M
	goto b
m:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < v {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = v + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	goto h
a:
	X = m.G1
	Fn2215(m, X+45409, g, X+741)
	a = m.M
	j = 0
	goto l
q:
	if 1073741823 < o {
		g = i
		goto a
	}
	W = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
		g = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = i
	goto a
o:
	at = m.Env.PyObject_GetAttr(m, c, D)
	a = m.M
	e = at
	goto p
r:
	az = m.Env.PyObject_GetAttr(m, c, H)
	a = m.M
	d = az
	goto s
}
func Fn2870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, b, x, ae, j, y, q, z, r, A, af, B, ag, s, C, t int32
	var D, k, ah, ai, aj, ak, E, al, F, u, v, G, am, H, I, w int32
	var d, e, an, ao, ap, aq, J, g, c, K, ar, as, l, L, N, O int32
	var P, Q, R, S, T, f, U, V, W, X, h, n, at, au, av, o int32
	var Y, Z, p, aa, ab, ac, i int32
	var aw int64
	_, _ = aj, av
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	aw = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aw
	if l3 == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto g
	}
	y = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto h
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 80291
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 18628
	ah = m.G13
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, k+88888, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	if ab != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ac = m.G1
	Fn2755(m, ac+80210, 216, ac+1948)
	a = m.M
	i = 0
d:
	m.G0 = b + 80
	return i
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	if Z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 80291
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 18628
	at = m.G13
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, n+88888, b+32)
	a = m.M
	goto b
q:
	h = d + 2
	goto a
r:
	h = d + 3
	goto a
e:
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	l = m.Env.PyObject_VectorcallMethod(m, as, b+56, int32(-2147483646), int32(0))
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto i
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if l == 0 {
		goto t
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto j
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	Q = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		f = Q
		goto k
	}
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(S))) = R + 1
	f = S
k:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto l
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if g == 0 {
		i = f
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < W {
		i = f
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	if X != 0 {
		i = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = f
	goto d
m:
	F = (2 - l2) & 3
	if F == 0 {
		w = l2
		goto u
	}
	u = l2
	v = b + 72 + l2<<2
	G = F
v:
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if am == 0 {
		h = u
		goto a
	}
	H = u + 1
	I = G + -1
	if I != 0 {
		u = H
		v = v + 4
		G = I
		goto v
	}
	w = H
u:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = w
	e = b + 72 + w<<2
w:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if an == 0 {
		h = d
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ao != 0 {
		goto x
	}
	h = d + 1
	goto a
n:
	ak = m.G1
	E = 0
	al = Fn2840(m, l3, y, b+56, b+72, l2, j, ak+80291, E)
	a = m.M
	if al < E {
		goto b
	}
	goto m
g:
	if l2 != 2 {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto e
h:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	af = m.G1
	B = 0
	ag = Fn2840(m, l3, y, b+56, b+72, l2, j, af+80291, B)
	a = m.M
	if ag < B {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto m
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto h
x:
	ap = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ap == 0 {
		goto q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aq == 0 {
		goto r
	}
	J = d + 4
	if J != 2 {
		d = J
		e = e + 16
		goto w
	}
	goto e
t:
	T = m.G1
	Fn2755(m, T+80210, 217, T+1948)
	a = m.M
	f = 0
	goto k
}
func Fn2942(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ad, b, C, j, D, r, E, s, F, t, G, ae, H, af, u int32
	var I, v, J, w, K, k, ag, ah, ai, aj, L, ak, N, O, x, y int32
	var al, z, A, c, d, am, an, ao, ap, P, e, f, g, l, Q, R int32
	var S, T, U, V, h, n, aq, ar, as, o, W, X, p, Y, Z, q int32
	var aa, ab, ac, i int32
	var at, au int64
	_, _ = ai, as
	B = 0
	ad = m.G0
	b = ad - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	C = m.G1
	at = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = at
	au = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	if l3 == B {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
		goto j
	}
	D = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 43958
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 18628
	ag = m.G13
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, k+88888, b)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ac = m.G1
	Fn2755(m, ac+43944, 667, ac+1948)
	a = m.M
	i = 0
e:
	m.G0 = b + 96
	return i
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	if X != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 43958
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 18628
	aq = m.G13
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, n+88888, b+32)
	a = m.M
	goto c
q:
	h = d + 2
	goto a
r:
	h = d + 3
	goto a
s:
	h = l2 + y
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	l = Fn2943(m, e, f, g)
	a = m.M
	if e == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto h
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if f == 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto i
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if g == 0 {
		i = l
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		i = l
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		i = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = l
	goto e
m:
	N = 3
	O = l2 & N
	if O == N {
		A = l2
		goto t
	}
	x = b + 80 + l2<<2
	y = 0
u:
	al = *(*int32)(unsafe.Add(a, uint32(x)))
	if al == 0 {
		goto s
	}
	z = y + 1
	if O^z != 3 {
		x = x + 4
		y = z
		goto u
	}
	A = l2 + z
t:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + A<<2
	d = A
v:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am == 0 {
		h = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if an != 0 {
		goto w
	}
	h = d + 1
	goto a
n:
	aj = m.G1
	L = 0
	ak = Fn2840(m, l3, D, b+64, b+80, l2, j, aj+43958, L)
	a = m.M
	if ak < L {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto b
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	ae = m.G1
	H = 0
	af = Fn2840(m, l3, D, b+64, b+80, l2, j, ae+43958, H)
	a = m.M
	if af < H {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto k
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	goto l
w:
	ao = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if ao == 0 {
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if ap == 0 {
		goto r
	}
	P = d + 4
	if P != 3 {
		c = c + 16
		d = P
		goto v
	}
	goto b
	goto b
}
func Fn3688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ad, b, C, j, D, r, E, s, F, t, G, ae, H, af, u int32
	var I, v, J, w, K, k, ag, ah, ai, aj, L, ak, N, O, x, y int32
	var al, z, A, c, d, am, an, ao, ap, P, e, f, g, l, Q, R int32
	var S, T, U, V, h, n, aq, ar, as, o, W, X, p, Y, Z, q int32
	var aa, ab, ac, i int32
	var at, au int64
	_, _ = ai, as
	B = 0
	ad = m.G0
	b = ad - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	C = m.G1
	at = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = at
	au = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	if l3 == B {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
		goto j
	}
	D = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 52608
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 18628
	ag = m.G13
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, k+88888, b)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ac = m.G1
	Fn3477(m, ac+52601, 669, ac+1979)
	a = m.M
	i = 0
e:
	m.G0 = b + 96
	return i
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	if X != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 52608
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 18628
	aq = m.G13
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, n+88888, b+32)
	a = m.M
	goto c
q:
	h = d + 2
	goto a
r:
	h = d + 3
	goto a
s:
	h = l2 + y
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	l = Fn3689(m, e, f, g)
	a = m.M
	if e == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto h
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if f == 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto i
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if g == 0 {
		i = l
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		i = l
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		i = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = l
	goto e
m:
	N = 3
	O = l2 & N
	if O == N {
		A = l2
		goto t
	}
	x = b + 80 + l2<<2
	y = 0
u:
	al = *(*int32)(unsafe.Add(a, uint32(x)))
	if al == 0 {
		goto s
	}
	z = y + 1
	if O^z != 3 {
		x = x + 4
		y = z
		goto u
	}
	A = l2 + z
t:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + A<<2
	d = A
v:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am == 0 {
		h = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if an != 0 {
		goto w
	}
	h = d + 1
	goto a
n:
	aj = m.G1
	L = 0
	ak = Fn3620(m, l3, D, b+64, b+80, l2, j, aj+52608, L)
	a = m.M
	if ak < L {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto b
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	ae = m.G1
	H = 0
	af = Fn3620(m, l3, D, b+64, b+80, l2, j, ae+52608, H)
	a = m.M
	if af < H {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto k
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	goto l
w:
	ao = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if ao == 0 {
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if ap == 0 {
		goto r
	}
	P = d + 4
	if P != 3 {
		c = c + 16
		d = P
		goto v
	}
	goto b
	goto b
}
func Fn3718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, U, c, V, q, r, x, W, y, X, d, f, Y, Z, aa, g int32
	var z, b, ab, h, i, j, ac, ad, ae, A, B, af, ag, C, ah, D int32
	var ai, aj, E, ak, s, al, F, am, G, an, ao, H, ap, k, aq, ar int32
	var I, as, J, at, au, K, av, t, aw, L, ax, N, ay, az, O, P int32
	var Q, l, R, S, n, o, u, aA, aB, aC, aD, v, p, T, e int32
	var aE int64
	_, _, _ = aa, ae, aC
	w = 0
	U = m.G0
	c = U - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = w
	V = m.G1
	aE = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = aE
	if l3 == w {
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
	*(*int32)(unsafe.Add(a, uint32(c+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j + 56677
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j + 2681
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = j + 89434
	ac = m.G13
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, j+88888, c+16)
	a = m.M
a:
	S = m.G1
	Fn3477(m, S+56656, 1052, S+1979)
	a = m.M
	e = 0
b:
	m.G0 = c + 96
	return e
h:
	if 1073741823 < v {
		e = p
		goto b
	}
	T = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		e = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = p
	goto b
i:
	aD = *(*int32)(unsafe.Add(a, uint32(b)))
	v = aD
	p = 0
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	u = m.G1
	aA = m.G19
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, u+48262, c)
	a = m.M
	Fn3477(m, u+56656, n, u+1979)
	a = m.M
	if b != 0 {
		goto i
	}
	e = 0
	goto b
n:
	af = m.G5
	if i == af {
		goto j
	}
	ag = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[43])))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
	D = *(*int32)(unsafe.Add(a, uint32(ah)+76))
	if D == 0 {
		goto o
	}
	ai = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, b, C, i)
	a = m.M
	E = ai
p:
	if 0 <= E {
		goto q
	}
	l = 1054
e:
	R = m.G1
	Fn3477(m, R+56656, l, R+1979)
	a = m.M
	goto i
r:
	if d == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
d:
	ab = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if i != 0 {
		goto n
	}
	n = 1053
	o = ab + 56686
	goto c
f:
	if l2 != 1 {
		goto m
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < z {
		b = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = z + 1
	b = g
	goto d
g:
	W = m.G1
	y = 0
	X = Fn3620(m, l3, l1+l2<<2, c+80, c+92, l2, q, W+56677, y)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if X < y {
		goto r
	}
	if l2 != 0 {
		b = d
		goto d
	}
	if d != 0 {
		b = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = f + 56677
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = f + 2681
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = f + 89434
	Y = m.G13
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, f+88888, c+48)
	a = m.M
	goto a
l:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < x {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = x + 1
s:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = r
	goto g
j:
	ap = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if k != 0 {
		goto t
	}
	n = 1056
	o = ap + 56567
	goto c
o:
	aj = m.Env.PyObject_SetAttr(m, b, C, i)
	a = m.M
	E = aj
	goto p
q:
	ak = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if s == 0 {
		n = 1055
		o = ak + 28830
		goto c
	}
	al = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[44])))
	am = *(*int32)(unsafe.Add(a, uint32(b)+4))
	G = *(*int32)(unsafe.Add(a, uint32(am)+76))
	if G == 0 {
		goto u
	}
	an = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, b, F, s)
	a = m.M
	H = an
v:
	if 0 <= H {
		goto j
	}
	l = 1055
	goto e
u:
	ao = m.Env.PyObject_SetAttr(m, b, F, s)
	a = m.M
	H = ao
	goto v
t:
	aq = m.G5
	if k == aq {
		goto k
	}
	ar = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[41])))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	J = *(*int32)(unsafe.Add(a, uint32(as)+76))
	if J == 0 {
		goto w
	}
	at = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, b, I, k)
	a = m.M
	K = at
x:
	if 0 <= K {
		goto y
	}
	l = 1057
	goto e
k:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if P <= 1073741823 {
		goto z
	}
	e = b
	goto b
w:
	au = m.Env.PyObject_SetAttr(m, b, I, k)
	a = m.M
	K = au
	goto x
y:
	av = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if t == 0 {
		n = 1058
		o = av + 27612
		goto c
	}
	aw = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[42])))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+4))
	N = *(*int32)(unsafe.Add(a, uint32(ax)+76))
	if N == 0 {
		goto A
	}
	ay = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, b, L, t)
	a = m.M
	O = ay
B:
	if 0 <= O {
		goto k
	}
	l = 1058
	goto e
A:
	az = m.Env.PyObject_SetAttr(m, b, L, t)
	a = m.M
	O = az
	goto B
z:
	Q = P + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	v = Q
	p = b
	goto h
}
func Fn3753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, an, b, E, F, u, v, G, w, H, x, I, ao, J, ap, K int32
	var f, L, y, N, aq, O, ar, P, z, as, g, at, au, av, h, Q int32
	var R, i, S, T, j, U, A, B, C, V, k, W, D, aw, X, ax int32
	var Y, l, n, ay, o, p, Z, aa, q, ab, ac, r, ad, ae, c, az int32
	var af, ag, ah, aA, aB, aC, s, ai, aj, t, ak, al, am, d int32
	var aD, aE int64
	_, _, _ = av, az, aC
	e = 0
	an = m.G0
	b = an - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	E = m.G1
	aD = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	F = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == e {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto d
	}
	if u == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 38979
	az = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto q
	}
	af = c + 4318
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	if l2 < 1 {
		goto s
	}
	ag = 3
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag
	if l2 < 1 {
		goto u
	}
	ah = c + 18628
v:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah
	aA = m.G13
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, c+88888, b)
	a = m.M
a:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ai {
		goto e
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aj
	if aj != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	Fn3477(m, am+38972, 1571, am+1979)
	a = m.M
	d = 0
b:
	m.G0 = b + 96
	return d
c:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+80))
	o = Fn3754(m, ay, l, n)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto g
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ab {
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ac
	if ac != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		d = o
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ad {
		d = o
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ae
	if ae != 0 {
		d = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	d = o
	goto b
i:
	switch l2 + -1 {
	case 0:
		A = 0
		B = e
		goto m
	case 1:
		T = e
		goto n
	case 2:
		goto w
	default:
		goto p
	}
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if h == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
j:
	ao = m.G1
	J = 0
	ap = Fn3620(m, l3, l1+l2<<2, b+64, b+80, l2, u, ao+38979, J)
	a = m.M
	if ap < J {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if K != 0 {
		y = K
		goto x
	}
	f = *(*int32)(unsafe.Add(a, uint32(F)+8))
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = L + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	y = f
x:
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if N != 0 {
		z = N
		goto z
	}
	aq = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < O {
		goto A
	}
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = O + 1
A:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	z = P
z:
	if l2 != 0 {
		l = y
		n = z
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if as != 0 {
		l = y
		n = z
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 38979
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 89434
	at = m.G13
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, g+88888, b+32)
	a = m.M
	goto d
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	goto j
l:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	goto k
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto l
m:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	if A != 0 {
		D = A
		goto F
	}
	k = *(*int32)(unsafe.Add(a, uint32(F)+8))
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < W {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = W + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	D = k
F:
	if B != 0 {
		l = D
		n = B
		goto c
	}
	aw = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < X {
		goto H
	}
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(ax))) = X + 1
H:
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Y
	l = D
	n = Y
	goto c
n:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = U + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	A = j
	B = T
	goto m
w:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = S + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	T = i
	goto n
q:
	af = c + 5029
	goto r
s:
	ag = 1
	goto t
u:
	ah = c + 89434
	goto v
}
func Fn3987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, ai, b, s, t, f, aj, q, r, u, v, w, ak, al, e, x int32
	var y, z, A, B, C, D, E, F, G, j, H, k, am, an, ao, c int32
	var ap, I, aq, J, ar, as, d, l, at, au, av, aw, K, L, N, O int32
	var P, Q, ax, ay, n, R, S, T, U, V, W, X, Y, Z, g, aa int32
	var h, ab, ac, ad, ae, o, az, aA, aB, af, ag, ah, i int32
	var aC int64
	_, _ = ao, aB
	p = 0
	ai = m.G0
	b = ai - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	s = 1
	if s < l2 {
		goto n
	}
	t = s
o:
	f = m.Env.PyTuple_FromArray(m, l1+4, t+-1)
	a = m.M
	if f == 0 {
		i = p
		goto b
	}
	aj = m.G1
	aC = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	if l3 == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto a
	}
	if q == 0 {
		goto f
	}
	if l2 == 0 {
		goto p
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < u {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = u + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
p:
	v = 1
	if l2 < v {
		goto r
	}
	w = v
s:
	ak = m.G1
	al = Fn3974(m, l3, l1+l2<<2, b+56, b+52, w, q, ak+63478)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if al < 0 {
		goto t
	}
	if 0 < l2 {
		c = e
		goto c
	}
	x = (1 - l2) & 7
	if x == 0 {
		C = l2
		goto u
	}
	y = l2
	z = x
v:
	if e == 0 {
		goto g
	}
	A = y + 1
	B = z + -1
	if B != 0 {
		y = A
		z = B
		goto v
	}
	C = A
u:
	if uint32(l2+6) < 7 {
		c = e
		goto c
	}
	D = C + -1
w:
	if e == 0 {
		goto g
	}
	E = D + 8
	if E != 0 {
		D = E
		goto w
	}
	c = e
c:
	ap = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[48])))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	if J == 0 {
		goto x
	}
	ar = m.T0[J].(func(*base.Module, int32, int32) int32)(m, c, I)
	a = m.M
	d = ar
y:
	l = 245
	if d == 0 {
		g = l
		goto d
	}
	at = m.G11
	if d == at {
		goto h
	}
	au = m.G12
	if d == au {
		goto h
	}
	av = m.G5
	if d != av {
		goto z
	}
h:
	aw = m.G11
	L = base.B2i32(d == aw)
A:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto i
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if L != 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = P + 1
B:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	n = m.Env.PyObject_VectorcallMethod(m, ay, b+56, int32(-2147483647), Q)
	a = m.M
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
	if n != 0 {
		goto C
	}
	g = 246
d:
	aa = m.G1
	Fn3895(m, aa+63220, g, aa+820)
	a = m.M
	h = 0
k:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto l
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		i = h
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		i = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = h
b:
	m.G0 = b + 64
	return i
n:
	t = l2
	goto o
a:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto m
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	ah = m.G1
	Fn3895(m, ah+63220, 244, ah+820)
	a = m.M
	i = p
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 63478
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 89434
	az = m.G13
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, o+88888, b+32)
	a = m.M
	goto a
f:
	if l2 < 1 {
		goto D
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < H {
		c = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = H + 1
	c = j
	goto c
r:
	w = l2
	goto s
t:
	if e == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 63478
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 89434
	am = m.G13
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, k+88888, b)
	a = m.M
	goto a
x:
	as = m.Env.PyObject_GetAttr(m, c, I)
	a = m.M
	d = as
	goto y
E:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		g = l
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		g = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = l
	goto d
z:
	K = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if K < 0 {
		goto E
	}
	L = K
	goto A
e:
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		h = V
		goto k
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	h = X
	goto k
C:
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < T {
		goto e
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = U
	if U != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto e
}
func Fn3991(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, Y, b, Z, q, r, u, aa, ab, f, j, ac, ad, ae, k, v int32
	var g, af, w, ag, x, ah, l, ai, aj, ak, y, z, al, c, am, A int32
	var an, B, ao, ap, d, C, D, aq, n, ar, as, at, E, e, F, G int32
	var H, au, av, aw, I, h, J, K, ax, ay, i, L, N, O, P, Q int32
	var R, o, S, T, s, U, p, V, W, X int32
	var az int64
	_, _ = ae, ak
	t = 0
	Y = m.G0
	b = Y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	Z = m.G1
	az = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	if l3 == t {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto b
	}
	if q == 0 {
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 80450
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 89434
	ai = m.G13
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, l+88888, b)
	a = m.M
b:
	X = m.G1
	Fn3895(m, X+80304, 278, X+820)
	a = m.M
c:
	m.G0 = b + 80
	return 0
g:
	if c == 0 {
		goto a
	}
	am = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[51])))
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int32)(unsafe.Add(a, uint32(an)+72))
	if B == 0 {
		goto p
	}
	ao = m.T0[B].(func(*base.Module, int32, int32) int32)(m, c, A)
	a = m.M
	d = ao
q:
	if d != 0 {
		goto r
	}
	o = c
s:
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		goto a
	}
	s = o
h:
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a:
	U = m.G1
	Fn3895(m, U+80304, 279, U+820)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if p == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < V {
		goto c
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = W
	if W != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
t:
	al = m.Env.PyObject_GetAttr(m, g, w)
	a = m.M
	c = al
	goto g
u:
	if f == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
d:
	af = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[50])))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+4))
	x = *(*int32)(unsafe.Add(a, uint32(ag)+72))
	if x == 0 {
		goto t
	}
	ah = m.T0[x].(func(*base.Module, int32, int32) int32)(m, g, w)
	a = m.M
	c = ah
	goto g
e:
	if l2 != 1 {
		goto o
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < v {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = v + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	g = k
	goto d
f:
	aa = m.G1
	ab = Fn3974(m, l3, l1+l2<<2, b+64, b+52, l2, q, aa+80450)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ab < 0 {
		goto u
	}
	if l2 != 0 {
		g = f
		goto d
	}
	if f != 0 {
		g = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 80450
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 89434
	ac = m.G13
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, j+88888, b+32)
	a = m.M
	goto b
n:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < u {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = u + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	goto f
p:
	ap = m.Env.PyObject_GetAttr(m, c, A)
	a = m.M
	d = ap
	goto q
r:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		goto i
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	aq = m.G1
	n = m.Env.PyObject_Repr(m, d)
	a = m.M
	if n == 0 {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[52])))
	as = *(*int32)(unsafe.Add(a, uint32(n)+4))
	at = m.G10
	if as == at {
		e = n
		goto x
	}
	E = Fn3992(m, n, ar)
	a = m.M
	if E == 0 {
		goto j
	}
	e = E
x:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto k
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	H = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	av = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	aw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = *(*int32)(unsafe.Add(a, uint32(e)+16))
	h = Fn3993(m, b+64, 3, aw+21, I<<25>>31+int32(uint32(I)>>2)&7)
	a = m.M
	if h != 0 {
		goto y
	}
	o = e
	goto s
j:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		goto a
	}
	s = d
	goto h
y:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto l
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	ax = m.G13
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	i = Fn3901(m, ay, b+60, -2147483647)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		goto m
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if i == 0 {
		goto a
	}
	Fn3994(m, i, 0)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P == 0 {
		s = i
		goto h
	}
	goto a
	goto a
}
func Fn4043(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, aw, b, P, i, E, F, Q, G, R, H, S, ax, ay, c, j int32
	var T, k, U, l, V, n, W, az, o, X, p, Y, Z, q, aa, I int32
	var J, d, ab, r, ac, ad, ae, s, af, t, u, K, aA, v, ag, e int32
	var aB, ah, ai, aC, aD, aE, aj, ak, w, al, am, x, an, ao, ap, y int32
	var z, f, L, N, O, A, B, aq, ar, C, as, at, D, au, av, g int32
	var aF, aG int64
	_, _ = aB, aE
	h = 0
	aw = m.G0
	b = aw - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	P = m.G1
	aF = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aG
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == h {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E <= -1 {
		goto a
	}
	if E == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 26263
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 18628
	aB = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto s
	}
	ah = e + 4318
t:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	if l2 < 0 {
		goto u
	}
	ai = 3
v:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	aC = m.G13
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, e+88888, b)
	a = m.M
a:
	w = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if w == 0 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < al {
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = am
	if am != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < an {
		goto e
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ao
	if ao != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
e:
	ap = m.G1
	Fn3895(m, ap+26256, 613, ap+820)
	a = m.M
	g = 0
b:
	m.G0 = b + 64
	return g
f:
	A = Fn4044(m, L, N, O)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if B == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if C == 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < as {
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = at
	if at != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D == 0 {
		g = A
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < au {
		g = A
		goto b
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = av
	if av != 0 {
		g = A
		goto b
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	g = A
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	L = y
	N = z
	O = f
	goto f
w:
	if c == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
i:
	switch l2 {
	case 0:
		goto x
	case 1:
		I = 0
		J = h
		goto m
	case 2:
		Z = h
		goto n
	case 3:
		goto y
	default:
		goto r
	}
j:
	ax = m.G1
	ay = Fn3974(m, l3, l1+l2<<2, b+32, b+48, l2, E, ax+26263)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ay < 0 {
		goto w
	}
	if c != 0 {
		k = c
		goto z
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = T + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	k = j
z:
	U = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if U != 0 {
		n = U
		goto B
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)+12))
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = V + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	n = l
B:
	W = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if W != 0 {
		L = k
		N = n
		O = W
		goto f
	}
	az = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[57])))
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		y = k
		z = n
		f = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = X + 1
	y = k
	z = n
	f = o
	goto c
k:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < S {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = S + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H
	goto j
l:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < R {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = R + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	goto k
q:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Q {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Q + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	goto l
o:
	if K != 0 {
		L = t
		N = u
		O = K
		goto f
	}
	aA = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[57])))
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ag {
		y = t
		z = u
		f = v
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ag + 1
	y = t
	z = u
	f = v
	goto c
p:
	s = *(*int32)(unsafe.Add(a, uint32(i)+12))
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < af {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = af + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	t = ad
	u = s
	K = ae
	goto o
x:
	r = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ac {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ac + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r
	ad = r
	ae = 0
	goto p
m:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ab + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	if I == 0 {
		ad = d
		ae = J
		goto p
	}
	t = d
	u = I
	K = J
	goto o
n:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aa + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	I = q
	J = Z
	goto m
y:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	Z = p
	goto n
s:
	ah = e + 5029
	goto t
u:
	ai = 0
	goto v
}
func Fn4842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, b, A, ad, l, B, r, C, s, D, t, ae, af, u, E, v int32
	var F, n, ag, ah, ai, w, aj, ak, G, x, y, H, al, I, J, z int32
	var d, e, am, an, ao, ap, K, aq, L, h, f, ar, N, as, at, c int32
	var O, P, Q, au, av, i, R, S, g, T, U, V, W, j, o, aw int32
	var ax, ay, p, X, Y, q, Z, aa, ab, k int32
	var az int64
	_, _ = ai, ay
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	az = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	if l3 == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto g
	}
	B = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto h
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 71509
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 18628
	ag = m.G13
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, n+88888, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	ab = m.G1
	Fn4649(m, ab+71419, 326, ab+1526)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	if Y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 71509
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 18628
	aw = m.G13
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, o+88888, b+32)
	a = m.M
	goto b
q:
	j = d + 2
	goto a
r:
	j = d + 3
	goto a
e:
	aq = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[60])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+4))
	N = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if N == 0 {
		goto s
	}
	as = m.T0[N].(func(*base.Module, int32, int32) int32)(m, f, L)
	a = m.M
	c = as
t:
	if c == 0 {
		goto i
	}
	O = m.Env.PySequence_Contains(m, c, h)
	a = m.M
	if O < 0 {
		goto i
	}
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
	au = m.G12
	av = m.G11
	if O == 1 {
		goto u
	}
	i = au
v:
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < R {
		g = i
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = R + 1
	g = i
k:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if h == 0 {
		k = g
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		k = g
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		k = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = g
	goto d
m:
	G = (2 - l2) & 3
	if G == 0 {
		z = l2
		goto w
	}
	x = l2
	y = b + 72 + l2<<2
	H = G
x:
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	if al == 0 {
		j = x
		goto a
	}
	I = x + 1
	J = H + -1
	if J != 0 {
		x = I
		y = y + 4
		H = J
		goto x
	}
	z = I
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = z
	e = b + 72 + z<<2
y:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if am == 0 {
		j = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if an != 0 {
		goto z
	}
	j = d + 1
	goto a
n:
	w = 0
	aj = m.G1
	ak = Fn4767(m, l3, B, b+56, w, b+72, l2, l, aj+71509, w)
	a = m.M
	if ak < w {
		goto b
	}
	goto m
g:
	if l2 != 2 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto e
h:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = 0
	ae = m.G1
	af = Fn4767(m, l3, B, b+56, t, b+72, l2, l, ae+71509, t)
	a = m.M
	if af < t {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto m
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto h
z:
	ao = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ao == 0 {
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ap == 0 {
		goto r
	}
	K = d + 4
	if K != 2 {
		d = K
		e = e + 16
		goto y
	}
	goto e
s:
	at = m.Env.PyObject_GetAttr(m, f, L)
	a = m.M
	c = at
	goto t
i:
	Fn4624(m, c)
	a = m.M
	S = m.G1
	Fn4649(m, S+71419, 327, S+1526)
	a = m.M
	g = 0
	goto k
u:
	i = av
	goto v
}
func Fn4920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, b, z, ad, k, A, q, B, r, C, s, ae, af, t, D, u int32
	var E, l, ag, ah, ai, v, aj, ak, F, w, x, G, al, H, I, y int32
	var d, e, am, an, ao, ap, J, aq, K, h, f, ar, L, as, at, c int32
	var au, N, O, P, Q, R, S, g, T, U, V, W, i, n, av, aw int32
	var ax, o, X, Y, p, Z, aa, ab, j int32
	var ay int64
	_, _ = ai, ax
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	ay = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	if l3 == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto g
	}
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto h
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 72065
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 18628
	ag = m.G13
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, l+88888, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ab = m.G1
	Fn4649(m, ab+72034, 709, ab+1526)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto c
	}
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
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 72065
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 18628
	av = m.G13
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, n+88888, b+32)
	a = m.M
	goto b
q:
	i = d + 2
	goto a
r:
	i = d + 3
	goto a
e:
	aq = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[61])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+4))
	L = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if L == 0 {
		goto s
	}
	as = m.T0[L].(func(*base.Module, int32, int32) int32)(m, f, K)
	a = m.M
	c = as
t:
	if c == 0 {
		goto i
	}
	au = m.Env.PyObject_DelItem(m, c, h)
	a = m.M
	if au < 0 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	P = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		g = P
		goto k
	}
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(R))) = Q + 1
	g = R
k:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if h == 0 {
		j = g
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		j = g
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		j = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = g
	goto d
m:
	F = (2 - l2) & 3
	if F == 0 {
		y = l2
		goto u
	}
	w = l2
	x = b + 72 + l2<<2
	G = F
v:
	al = *(*int32)(unsafe.Add(a, uint32(x)))
	if al == 0 {
		i = w
		goto a
	}
	H = w + 1
	I = G + -1
	if I != 0 {
		w = H
		x = x + 4
		G = I
		goto v
	}
	y = H
u:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = y
	e = b + 72 + y<<2
w:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if am == 0 {
		i = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if an != 0 {
		goto x
	}
	i = d + 1
	goto a
n:
	v = 0
	aj = m.G1
	ak = Fn4767(m, l3, A, b+56, v, b+72, l2, k, aj+72065, v)
	a = m.M
	if ak < v {
		goto b
	}
	goto m
g:
	if l2 != 2 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
h:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = 0
	ae = m.G1
	af = Fn4767(m, l3, A, b+56, s, b+72, l2, k, ae+72065, s)
	a = m.M
	if af < s {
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
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto h
x:
	ao = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ao == 0 {
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ap == 0 {
		goto r
	}
	J = d + 4
	if J != 2 {
		d = J
		e = e + 16
		goto w
	}
	goto e
s:
	at = m.Env.PyObject_GetAttr(m, f, K)
	a = m.M
	c = at
	goto t
i:
	Fn4624(m, c)
	a = m.M
	S = m.G1
	Fn4649(m, S+72034, 710, S+1526)
	a = m.M
	g = 0
	goto k
}
func Fn4923(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, b, z, ad, k, A, q, B, r, C, s, ae, af, t, D, u int32
	var E, l, ag, ah, ai, v, aj, ak, F, w, x, G, al, H, I, y int32
	var d, e, am, an, ao, ap, J, aq, K, h, f, ar, L, as, at, c int32
	var au, N, O, P, Q, R, S, g, T, U, V, W, i, n, av, aw int32
	var ax, o, X, Y, p, Z, aa, ab, j int32
	var ay int64
	_, _ = ai, ax
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	ay = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	if l3 == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto g
	}
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto h
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 77831
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 18628
	ag = m.G13
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, l+88888, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ab = m.G1
	Fn4649(m, ab+77800, 718, ab+1526)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto c
	}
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
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 77831
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 18628
	av = m.G13
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, n+88888, b+32)
	a = m.M
	goto b
q:
	i = d + 2
	goto a
r:
	i = d + 3
	goto a
e:
	aq = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[61])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+4))
	L = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if L == 0 {
		goto s
	}
	as = m.T0[L].(func(*base.Module, int32, int32) int32)(m, f, K)
	a = m.M
	c = as
t:
	if c == 0 {
		goto i
	}
	au = m.Env.PyObject_DelItem(m, c, h)
	a = m.M
	if au < 0 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	P = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		g = P
		goto k
	}
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(R))) = Q + 1
	g = R
k:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if h == 0 {
		j = g
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		j = g
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		j = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = g
	goto d
m:
	F = (2 - l2) & 3
	if F == 0 {
		y = l2
		goto u
	}
	w = l2
	x = b + 72 + l2<<2
	G = F
v:
	al = *(*int32)(unsafe.Add(a, uint32(x)))
	if al == 0 {
		i = w
		goto a
	}
	H = w + 1
	I = G + -1
	if I != 0 {
		w = H
		x = x + 4
		G = I
		goto v
	}
	y = H
u:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = y
	e = b + 72 + y<<2
w:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if am == 0 {
		i = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if an != 0 {
		goto x
	}
	i = d + 1
	goto a
n:
	v = 0
	aj = m.G1
	ak = Fn4767(m, l3, A, b+56, v, b+72, l2, k, aj+77831, v)
	a = m.M
	if ak < v {
		goto b
	}
	goto m
g:
	if l2 != 2 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
h:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = 0
	ae = m.G1
	af = Fn4767(m, l3, A, b+56, s, b+72, l2, k, ae+77831, s)
	a = m.M
	if af < s {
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
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto h
x:
	ao = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ao == 0 {
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ap == 0 {
		goto r
	}
	J = d + 4
	if J != 2 {
		d = J
		e = e + 16
		goto w
	}
	goto e
s:
	at = m.Env.PyObject_GetAttr(m, f, K)
	a = m.M
	c = at
	goto t
i:
	Fn4624(m, c)
	a = m.M
	S = m.G1
	Fn4649(m, S+77800, 719, S+1526)
	a = m.M
	g = 0
	goto k
}
func Fn5388(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, aa, z, ab, ac, q, A, ad, B, C, ae, D, af, i, r, E int32
	var s, F, G, H, I, j, t, J, u, v, w, ag, ah, x, K, ai int32
	var y, L, aj, N, O, c, ak, al, am, an, ao, l, P, Q, ap, aq int32
	var ar, R, S, as, at, T, au, av, aw, ax, ay, U, az, aA, aB, aC int32
	var d, aD, aE, aF, aG, aH, n, V, W, aI, aJ, k, X, o, e, aK int32
	var aL, aM, aN, aO, p, Y, Z, b int32
	var aP, aQ, f, g float64
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = m.G27
	if h != aa {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G27
	if z != ab {
		goto k
	}
	aP = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aQ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_gt(aP, aQ) == 0 {
		goto b
	}
	return 1
a:
	return b
f:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	a = m.M
	if e != 0 {
		goto l
	}
	return -1
d:
	return base.B2i32(0 < o)
e:
	if k == 0 {
		b = t
		goto a
	}
	if i&2 != 0 {
		goto m
	}
	X = k
n:
	o = X
	goto d
b:
	return 0
o:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = aI - aJ
	goto e
c:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	a = m.M
	if d != 0 {
		goto p
	}
	return -1
j:
	ae = m.G26
	if h != ae {
		goto q
	}
	if l0 == l1 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = m.G26
	if D != af {
		goto r
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i != r {
		goto s
	}
	j = int32(uint32(i) >> 3)
t:
	t = 0
	if j == t {
		b = t
		goto a
	}
	if j == 1 {
		goto o
	}
	J = j<<2 + 8
	u = l0 + J
	v = l1 + J
	w = j
u:
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	ah = *(*int32)(unsafe.Add(a, uint32(v)))
	x = ag - ah
	if uint32(w) < 2 {
		k = x
		goto e
	}
	K = -4
	if x == 0 {
		u = u + K
		v = v + K
		w = w + -1
		goto u
	}
	k = x
	goto e
k:
	ac = m.G26
	if z != ac {
		goto c
	}
	f = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(q) {
		goto v
	}
	A = 1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_gt(f, base.F64_convert_i32_s(ad*(A-q&3))) == 0 {
		goto b
	}
	b = A
	goto a
v:
	if uint64(base.I64_reinterpret_f64(f)<<1) < 18437736874454810624 {
		goto w
	}
	if base.F64_gt(f, float64(0)) == 0 {
		goto b
	}
	return 1
w:
	B = q & 3
	if base.F64_ge(f, float64(0)) == 0 {
		goto x
	}
	C = 1
	if uint32(C) < uint32(B) {
		b = C
		goto a
	}
	if base.F64_lt(f, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto f
x:
	if B == 0 {
		goto b
	}
	if base.F64_gt(f, float64(-1.073741824e+09)) == 0 {
		goto f
	}
	return 1
q:
	ap = m.G10
	if h != ap {
		goto y
	}
	if l0 == l1 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = m.G10
	if aq != ar {
		goto c
	}
	R = -1
	S = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if S != R {
		goto z
	}
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as != 0 {
		b = R
		goto a
	}
z:
	return base.B2i32(0 < S)
r:
	ai = m.G27
	if D != ai {
		goto c
	}
	g = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(y) {
		goto A
	}
	L = 1
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_lt(g, base.F64_convert_i32_s(aj*(L-y&3))) != 0 {
		b = L
		goto a
	}
	goto b
s:
	E = 3
	s = i & E
	F = r & E
	if !(uint32(s) <= uint32(F)) {
		o = -1
		goto d
	}
	if !(uint32(F) <= uint32(s)) {
		o = 1
		goto d
	}
	G = 3
	H = int32(uint32(i) >> (uint(G) % 32))
	I = (H - int32(uint32(r)>>(uint(G)%32))) * (1 - s)
	if I != 0 {
		o = I
		goto d
	}
	j = H
	goto t
A:
	if uint64(base.I64_reinterpret_f64(g)<<1) < 18437736874454810624 {
		goto B
	}
	if base.F64_lt(g, float64(0)) == 0 {
		goto b
	}
	return 1
B:
	N = y & 3
	if base.F64_ge(g, float64(0)) == 0 {
		goto C
	}
	O = 1
	if uint32(O) < uint32(N) {
		goto b
	}
	if base.F64_lt(g, float64(1.073741824e+09)) != 0 {
		b = O
		goto a
	}
D:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	a = m.M
	if c != 0 {
		goto E
	}
	return -1
C:
	if N == 0 {
		return 1
	}
	if base.F64_gt(g, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto D
E:
	ak = m.G11
	if c == ak {
		goto g
	}
	al = m.G12
	if c == al {
		goto g
	}
	am = m.G5
	if c != am {
		goto F
	}
g:
	an = m.G11
	l = base.B2i32(c == an)
G:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		b = l
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return l
F:
	ao = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	l = ao
	goto G
y:
	at = m.G32
	if h != at {
		goto H
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = m.G32
	if T != au {
		goto I
	}
	av = Fn5392(m, l0, l1)
	a = m.M
	return av
H:
	ay = m.G41
	if h != ay {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = m.G41
	if U != az {
		goto J
	}
	aA = Fn5394(m, l0, l1)
	a = m.M
	return aA
I:
	aw = m.G41
	if T != aw {
		goto c
	}
	ax = Fn5393(m, l0, l1)
	a = m.M
	return ax
J:
	aB = m.G32
	if U != aB {
		goto c
	}
	aC = Fn5395(m, l0, l1)
	a = m.M
	return aC
p:
	aD = m.G11
	if d == aD {
		goto h
	}
	aE = m.G12
	if d == aE {
		goto h
	}
	aF = m.G5
	if d != aF {
		goto K
	}
h:
	aG = m.G11
	n = base.B2i32(d == aG)
L:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		b = n
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = n
	goto a
K:
	aH = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	n = aH
	goto L
m:
	X = 0 - k
	goto n
l:
	aK = m.G11
	if e == aK {
		goto i
	}
	aL = m.G12
	if e == aL {
		goto i
	}
	aM = m.G5
	if e != aM {
		goto M
	}
i:
	aN = m.G11
	p = base.B2i32(e == aN)
N:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		b = p
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	return p
M:
	aO = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	p = aO
	goto N
}
func Fn5411(m *base.Module) int32 {
	a := m.M
	var C, b, o, e, f, D, E, F, G, H, I, J, K, L, N, O int32
	var P, p, g, Q, R, S, T, U, V, W, X, Y, q, h, Z, aa int32
	var r, ab, ac, ad, ae, af, ag, s, c, ah, ai, aj, ak, al, am, an int32
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, t, i int32
	var aC, aD, aE, aF, aG, aH, u, d, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, v, j, aX, aY, aZ, a0, a1, a2, w int32
	var x, y, l, z, n, A, B, k int32
	C = m.G0
	b = C - 112
	m.G0 = b
	o = -1
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		k = o
		goto b
	}
	f = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	E = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E
	F = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G
	H = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H
	I = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	J = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	K = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	L = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[70])))
	N = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[71])))
	O = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[72])))
	P = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P
	p = Fn5423(m, b+28, b+32, L, N, O, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[74]))) = p
	if p == 0 {
		goto a
	}
	g = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R
	S = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = S
	T = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T
	U = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = V
	W = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[70])))
	X = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[77])))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[78])))
	q = Fn5423(m, b+24, b+32, W, X, Y, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[79]))) = q
	if q == 0 {
		goto a
	}
	h = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa
	r = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	ab = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[70])))
	ag = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[82])))
	s = Fn5423(m, b+20, b+32, af, r, ag, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[83]))) = s
	if s == 0 {
		goto a
	}
	c = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al
	am = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = am
	an = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = as
	at = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = at
	au = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = au
	av = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[70])))
	az = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[100])))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[101])))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aB
	t = Fn5423(m, b+16, b+32, ay, az, aA, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[103]))) = t
	if t == 0 {
		goto a
	}
	i = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[70])))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[105])))
	aH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[106])))
	u = Fn5423(m, b+12, b+32, aF, aG, aH, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[107]))) = u
	if u == 0 {
		goto a
	}
	d = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[70])))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[116])))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[117])))
	v = Fn5423(m, b+8, b+32, aU, aV, aW, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[118]))) = v
	if v == 0 {
		goto a
	}
	j = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[70])))
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[120])))
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[121])))
	w = Fn5423(m, b+4, b+32, a0, a1, a2, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[122]))) = w
	if w == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		k = 0
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	l = 0
	if y == l {
		B = l
		goto c
	}
	k = l
b:
	m.G0 = b + 112
	return k
c:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	k = B
	goto b
a:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		k = o
		goto b
	}
	n = -1
	A = z + n
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		k = n
		goto b
	}
	B = n
	goto c
}
func Fn5844(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, ah, c, l, ai, aj, v, ak, al, am, an, ao, j, ap, aq, f int32
	var ar, w, n, x, as, at, y, e, z, au, A, q, av, B, aw, ax int32
	var d, r, ay, C, s, az, D, aA, aB, g, aC, h, E, aD, aE, k int32
	var F, G, H, I, J, K, L, N, O, P, Q, R, t, S, T, o int32
	var U, V, W, i, X, Y, Z, aa, p, ab, ac, b, aF, ad, ae, af int32
	var aG, aH, ag int32
	u = 0
	ah = m.G0
	c = ah - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ai {
	case 0:
		goto o
	case 1:
		goto p
	default:
		ag = u
	}
q:
	m.G0 = c + 16
	return ag
g:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = aH
	goto q
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5731(m, l0)
	a = m.M
	goto g
c:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < af {
		goto b
	}
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(aG))) = af + 1
	goto b
a:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aF == 0 {
		goto b
	}
	ad = m.G1
	Fn5837(m)
	a = m.M
	Fn5721(m, ad+31671, b, ad+1313)
	a = m.M
	goto b
d:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto h
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if d == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto e
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	p = 73
	if i == 0 {
		b = p
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		b = p
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b = p
	goto a
r:
	i = g
	goto d
s:
	if 1073741823 < n {
		b = j
		goto a
	}
	W = n + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = j
	goto a
p:
	if l2 != 0 {
		goto c
	}
	b = 73
	goto a
o:
	aj = m.G5
	if l2 == aj {
		goto t
	}
	v = 71
	if l2 == 0 {
		b = v
		goto a
	}
	ak = m.G1
	al = m.G13
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetString(m, am, ak+48817)
	a = m.M
	b = v
	goto a
t:
	an = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[123])))
	if ao == 0 {
		goto u
	}
	j = 72
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[126])))
	f = Fn5830(m, aq)
	a = m.M
	if f == 0 {
		b = j
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l)+8))
	w = m.Env.PyObject_IsInstance(m, ar, f)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if w == -1 {
		goto s
	}
	if 1073741823 < n {
		goto i
	}
	x = n + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if w == 0 {
		as = m.G50
		at = *(*int32)(unsafe.Add(a, uint32(as)))
		y = 0
		Fn5753(m, at, y, y)
		a = m.M
		b = j
		goto a
	}
u:
	e = *(*int32)(unsafe.Add(a, uint32(l)+16))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
v:
	au = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[124])))
	q = *(*int32)(unsafe.Add(a, uint32(l)+8))
	av = *(*int32)(unsafe.Add(a, uint32(q)+4))
	B = *(*int32)(unsafe.Add(a, uint32(av)+72))
	if B == 0 {
		goto w
	}
	aw = m.T0[B].(func(*base.Module, int32, int32) int32)(m, q, A)
	a = m.M
	d = aw
x:
	r = 0
	if d == r {
		i = r
		goto d
	}
	ay = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[125])))
	s = *(*int32)(unsafe.Add(a, uint32(l)+8))
	az = *(*int32)(unsafe.Add(a, uint32(s)+4))
	D = *(*int32)(unsafe.Add(a, uint32(az)+72))
	if D == 0 {
		goto y
	}
	aA = m.T0[D].(func(*base.Module, int32, int32) int32)(m, s, C)
	a = m.M
	g = aA
z:
	if g == 0 {
		i = r
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	aC = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[127])))
	if h == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < E {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = E + 1
A:
	aD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[128])))
	k = m.Env.PyObject_VectorcallMethod(m, aE, c, int32(-2147483647), h)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto j
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto k
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto l
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		goto m
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	O = 73
	if k == 0 {
		b = O
		goto a
	}
	P = Fn5836(m, l0, k, c+12)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Q {
		goto n
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	if R != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if P == 1 {
		goto B
	}
	if P != 0 {
		b = O
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < S {
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = T
	if T != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
w:
	ax = m.Env.PyObject_GetAttr(m, q, A)
	a = m.M
	d = ax
	goto x
y:
	aB = m.Env.PyObject_GetAttr(m, s, C)
	a = m.M
	g = aB
	goto z
B:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto g
}
func Fn6542(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, ac, b, ad, x, y, B, z, ae, af, g, r, ag, ah, ai, s int32
	var C, k, D, t, E, aj, F, G, l, ak, u, al, am, an, H, I int32
	var ao, J, K, L, N, O, P, d, Q, v, c, R, ap, aq, ar, S int32
	var as, at, au, T, av, aw, ax, U, ay, az, aA, n, aB, aC, aD, aE int32
	var e, o, p, V, W, i, j, X, f, h, Y, Z, w, aa, ab, q int32
	var aF int64
	_, _, _ = ai, ak, an
	A = 0
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	ad = m.G1
	aF = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	if l3 == A {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto a
	}
	if x == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 33593
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 89434
	al = m.G13
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, u+88888, b)
	a = m.M
a:
	P = m.G1
	Fn6328(m, P+33575, 70, P+2057)
	a = m.M
	q = 0
e:
	m.G0 = b + 80
	return q
c:
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		goto j
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		q = f
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aa {
		q = f
		goto e
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ab
	if ab != 0 {
		q = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = f
	goto e
b:
	X = m.G1
	Fn6328(m, X+33575, j, X+2057)
	a = m.M
	f = 0
	h = i
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Q {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Q + 1
o:
	v = 78
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		i = d
		j = v
		goto b
	}
	R = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[132])))
	aq = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[133])))
	ar = m.Env.PyDict_SetItem(m, c, ap, aq)
	a = m.M
	if ar < 0 {
		goto d
	}
	S = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[134])))
	at = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[135])))
	au = m.Env.PyDict_SetItem(m, c, as, at)
	a = m.M
	if au < 0 {
		goto d
	}
	T = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[136])))
	aw = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[137])))
	ax = m.Env.PyDict_SetItem(m, c, av, aw)
	a = m.M
	if ax < 0 {
		goto d
	}
	U = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[138])))
	az = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[139])))
	aA = m.Env.PyDict_SetItem(m, c, ay, az)
	a = m.M
	if aA < 0 {
		goto d
	}
	n = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[140])))
	aC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[141])))
	aD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[142])))
	aE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[143])))
	e = Fn6322(m, n+694616, 8, aB, d, aC, aD, aE)
	a = m.M
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = c
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
	if o == 1073741823 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= p {
		f = e
		h = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = p + 1
	if p == 1073741823 {
		f = e
		h = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		f = e
		h = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = e
	h = d
	goto c
l:
	ao = *(*int32)(unsafe.Add(a, uint32(t)+152))
	J = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, t, 0)
	a = m.M
	if J != 0 {
		d = J
		goto k
	}
	K = 70
	L = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < N {
		i = L
		j = K
		goto b
	}
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(O))) = N + 1
	i = O
	j = K
	goto b
p:
	if g == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
g:
	D = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[130])))
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[131])))
	if E < 1 {
		goto l
	}
	aj = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if aj != 12 {
		goto l
	}
	F = m.G1
	G = E + -1
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[131]))) = G
	l = *(*int32)(unsafe.Add(a, uint32(F+806180+G<<2)+2576))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	ak = m.Env.PyObject_Init(m, l, t)
	a = m.M
	m.Env.PyObject_GC_Track(m, l)
	a = m.M
	d = l
	goto k
h:
	if l2 != 1 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	k = s
	goto g
i:
	z = 0
	ae = m.G1
	af = Fn6525(m, l3, l1+l2<<2, b+64, z, b+76, l2, x, ae+33593, z)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if af < z {
		goto p
	}
	if l2 != 0 {
		k = g
		goto g
	}
	if g != 0 {
		k = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 33593
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 89434
	ag = m.G13
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, r+88888, b+32)
	a = m.M
	goto a
m:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < B {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = B + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto i
d:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		i = d
		j = v
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		i = d
		j = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = d
	j = v
	goto b
}
func Fn7314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ae, b, E, j, F, r, G, s, H, t, I, u, af, ag, v int32
	var J, w, K, x, L, k, ah, ai, aj, y, ak, al, N, O, z, A int32
	var am, B, C, c, d, an, ao, ap, aq, P, e, f, g, Q, l, R int32
	var S, T, U, V, W, h, n, ar, as, at, o, X, Y, p, Z, aa int32
	var q, ab, ac, ad, i int32
	var au, av int64
	_, _ = aj, at
	D = 0
	ae = m.G0
	b = ae - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	E = m.G1
	au = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = au
	av = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	if l3 == D {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 56208
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 18628
	ah = m.G13
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, k+88888, b)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ab {
		goto g
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ac
	if ac != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ad = m.G1
	Fn7211(m, ad+56191, 281, ad+2436)
	a = m.M
	i = 0
e:
	m.G0 = b + 96
	return i
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 56208
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 18628
	ar = m.G13
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, n+88888, b+32)
	a = m.M
	goto c
q:
	h = d + 2
	goto a
r:
	h = d + 3
	goto a
s:
	h = l2 + A
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+84))
	f = *(*int32)(unsafe.Add(a, uint32(b)+88))
	g = m.Env.PyObject_Format(m, e, f)
	a = m.M
	if g != 0 {
		goto t
	}
	Q = m.G1
	Fn7211(m, Q+56191, 282, Q+2436)
	a = m.M
t:
	l = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if l == 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < R {
		goto h
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = S
	if S != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	if e == 0 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto i
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if f == 0 {
		i = g
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		i = g
		goto e
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		i = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = g
	goto e
m:
	N = 3
	O = l2 & N
	if O == N {
		C = l2
		goto u
	}
	z = b + 80 + l2<<2
	A = 0
v:
	am = *(*int32)(unsafe.Add(a, uint32(z)))
	if am == 0 {
		goto s
	}
	B = A + 1
	if O^B != 3 {
		z = z + 4
		A = B
		goto v
	}
	C = l2 + B
u:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + C<<2
	d = C
w:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if an == 0 {
		h = d
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if ao != 0 {
		goto x
	}
	h = d + 1
	goto a
n:
	y = 0
	ak = m.G1
	al = Fn7273(m, l3, F, b+64, y, b+80, l2, j, ak+56208, y)
	a = m.M
	if al < y {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto b
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	u = 0
	af = m.G1
	ag = Fn7273(m, l3, F, b+64, u, b+80, l2, j, af+56208, u)
	a = m.M
	if ag < u {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto k
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	goto l
x:
	ap = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if ap == 0 {
		goto q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aq == 0 {
		goto r
	}
	P = d + 4
	if P != 3 {
		c = c + 16
		d = P
		goto w
	}
	goto b
	goto b
}
func Fn7649(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, aa, z, ab, ac, q, A, ad, B, C, c, ae, af, ag, ah, ai int32
	var l, D, E, aj, F, ak, i, r, G, s, H, I, J, K, j, t int32
	var L, u, v, w, al, am, x, N, an, y, O, ao, P, Q, ap, aq int32
	var ar, R, S, as, at, T, au, av, aw, ax, ay, U, az, aA, aB, aC int32
	var d, aD, aE, aF, aG, aH, n, V, W, aI, aJ, e, aK, aL, aM, aN int32
	var aO, o, X, Y, k, Z, p, b int32
	var aP, aQ, f, g float64
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = m.G27
	if h != aa {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G27
	if z != ab {
		goto k
	}
	aP = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aQ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_lt(aP, aQ) == 0 {
		goto b
	}
	return 1
a:
	return b
d:
	return int32(uint32(p) >> 31)
e:
	if k == 0 {
		b = t
		goto a
	}
	if i&2 != 0 {
		goto l
	}
	Z = k
m:
	p = Z
	goto d
b:
	return 0
f:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	if e != 0 {
		goto n
	}
	return -1
o:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = aI - aJ
	goto e
c:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	if d != 0 {
		goto p
	}
	return -1
j:
	aj = m.G26
	if h != aj {
		goto q
	}
	if l0 == l1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = m.G26
	if F != ak {
		goto r
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i != r {
		goto s
	}
	j = int32(uint32(i) >> 3)
t:
	t = 0
	if j == t {
		b = t
		goto a
	}
	if j == 1 {
		goto o
	}
	L = j<<2 + 8
	u = l0 + L
	v = l1 + L
	w = j
u:
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	x = al - am
	if uint32(w) < 2 {
		k = x
		goto e
	}
	N = -4
	if x == 0 {
		u = u + N
		v = v + N
		w = w + -1
		goto u
	}
	k = x
	goto e
k:
	ac = m.G26
	if z != ac {
		goto c
	}
	f = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(q) {
		goto v
	}
	A = 1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_lt(f, base.F64_convert_i32_s(ad*(A-q&3))) == 0 {
		goto b
	}
	b = A
	goto a
v:
	if uint64(base.I64_reinterpret_f64(f)<<1) < 18437736874454810624 {
		goto w
	}
	if base.F64_lt(f, float64(0)) == 0 {
		goto b
	}
	return 1
w:
	B = q & 3
	if base.F64_ge(f, float64(0)) == 0 {
		goto x
	}
	C = 1
	if uint32(C) < uint32(B) {
		goto b
	}
	if base.F64_lt(f, float64(1.073741824e+09)) != 0 {
		b = C
		goto a
	}
y:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	if c != 0 {
		goto z
	}
	return -1
x:
	if B == 0 {
		return 1
	}
	if base.F64_gt(f, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto y
z:
	ae = m.G11
	if c == ae {
		goto g
	}
	af = m.G12
	if c == af {
		goto g
	}
	ag = m.G5
	if c != ag {
		goto A
	}
g:
	ah = m.G11
	l = base.B2i32(c == ah)
B:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		b = l
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return l
A:
	ai = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	l = ai
	goto B
q:
	ap = m.G10
	if h != ap {
		goto C
	}
	if l0 == l1 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = m.G10
	if aq != ar {
		goto c
	}
	R = -1
	S = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if S != R {
		goto D
	}
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as != 0 {
		b = R
		goto a
	}
D:
	return int32(uint32(S) >> 31)
r:
	an = m.G27
	if F != an {
		goto c
	}
	g = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(y) {
		goto E
	}
	O = 1
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_gt(g, base.F64_convert_i32_s(ao*(O-y&3))) != 0 {
		b = O
		goto a
	}
	goto b
s:
	G = 3
	s = i & G
	H = r & G
	if !(uint32(s) <= uint32(H)) {
		p = -1
		goto d
	}
	if !(uint32(H) <= uint32(s)) {
		p = 1
		goto d
	}
	I = 3
	J = int32(uint32(i) >> (uint(I) % 32))
	K = (J - int32(uint32(r)>>(uint(I)%32))) * (1 - s)
	if K != 0 {
		p = K
		goto d
	}
	j = J
	goto t
E:
	if uint64(base.I64_reinterpret_f64(g)<<1) < 18437736874454810624 {
		goto F
	}
	if base.F64_gt(g, float64(0)) == 0 {
		goto b
	}
	return 1
F:
	P = y & 3
	if base.F64_ge(g, float64(0)) == 0 {
		goto G
	}
	Q = 1
	if uint32(Q) < uint32(P) {
		b = Q
		goto a
	}
	if base.F64_lt(g, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto f
G:
	if P == 0 {
		goto b
	}
	if base.F64_gt(g, float64(-1.073741824e+09)) == 0 {
		goto f
	}
	return 1
C:
	at = m.G32
	if h != at {
		goto H
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = m.G32
	if T != au {
		goto I
	}
	av = Fn7650(m, l0, l1)
	a = m.M
	return av
H:
	ay = m.G41
	if h != ay {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = m.G41
	if U != az {
		goto J
	}
	aA = Fn7652(m, l0, l1)
	a = m.M
	return aA
I:
	aw = m.G41
	if T != aw {
		goto c
	}
	ax = Fn7651(m, l0, l1)
	a = m.M
	return ax
J:
	aB = m.G32
	if U != aB {
		goto c
	}
	aC = Fn7653(m, l0, l1)
	a = m.M
	return aC
p:
	aD = m.G11
	if d == aD {
		goto h
	}
	aE = m.G12
	if d == aE {
		goto h
	}
	aF = m.G5
	if d != aF {
		goto K
	}
h:
	aG = m.G11
	n = base.B2i32(d == aG)
L:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		b = n
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = n
	goto a
K:
	aH = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	n = aH
	goto L
n:
	aK = m.G11
	if e == aK {
		goto i
	}
	aL = m.G12
	if e == aL {
		goto i
	}
	aM = m.G5
	if e != aM {
		goto M
	}
i:
	aN = m.G11
	o = base.B2i32(e == aN)
N:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		b = o
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		b = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	return o
M:
	aO = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	o = aO
	goto N
l:
	Z = 0 - k
	goto m
}
func Fn7682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, af, b, ag, w, x, A, ah, ai, f, l, aj, ak, al, n, B int32
	var h, C, o, D, am, E, F, g, an, p, ao, ap, aq, G, H, ar int32
	var I, J, K, L, N, d, O, i, q, r, s, t, as, c, at, P int32
	var u, Q, R, S, T, U, V, j, W, X, Y, Z, aa, ab, e, v int32
	var ac, ad, k int32
	var au, y, ae int64
	_, _, _ = al, an, aq
	z = 0
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	ag = m.G1
	au = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	if l3 == z {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 76087
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 89434
	ao = m.G13
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, p+88888, b)
	a = m.M
a:
	N = m.G1
	Fn7499(m, N+75827, 603, N+2191)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		k = e
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ac {
		k = e
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ad
	if ad != 0 {
		k = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	k = e
	goto c
h:
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	e = ab
	goto b
d:
	W = m.G1
	Fn7499(m, W+75827, 603, W+2191)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		e = 0
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	Z = 0
	if Y != 0 {
		e = Z
		goto b
	}
	aa = j
	ab = Z
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = O + 1
q:
	i = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[149])))
	r = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[150])))
	s = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[151])))
	t = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[152])))
	as = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[153])))
	c = m.Env.X_PyObject_GC_New(m, as)
	a = m.M
	if c == 0 {
		j = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	at = m.G2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = at + 4115
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = P + 1
r:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = u
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(u)
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ae
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u
	if r == u {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Q {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = Q + 1
j:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = r
	if s == 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < R {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = R + 1
k:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = s
	if q == 0 {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < S {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = S + 1
l:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = q
	if t == 0 {
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = T + 1
m:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = t
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		e = c
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V == 0 {
		aa = d
		ab = c
		goto h
	}
	e = c
	goto b
n:
	ar = *(*int32)(unsafe.Add(a, uint32(o)+152))
	I = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if I != 0 {
		d = I
		goto i
	}
	J = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
		j = J
		goto d
	}
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(L))) = K + 1
	j = L
	goto d
s:
	if f == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
e:
	C = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[147])))
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[148])))
	if D < 1 {
		goto n
	}
	am = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if am != 28 {
		goto n
	}
	E = m.G1
	F = D + -1
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[148]))) = F
	g = *(*int32)(unsafe.Add(a, uint32(E+817380+F<<2)+2384))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 0
	y = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(g))) = y
	an = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	d = g
	goto i
f:
	if l2 != 1 {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < B {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = B + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	h = n
	goto e
g:
	ah = m.G1
	ai = Fn7624(m, l3, l1+l2<<2, b+64, b+76, l2, w, ah+76087)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ai < 0 {
		goto s
	}
	if l2 != 0 {
		h = f
		goto e
	}
	if f != 0 {
		h = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 76087
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 89434
	aj = m.G13
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, l+88888, b+32)
	a = m.M
	goto a
o:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < A {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = A + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto g
}
func Fn7693(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, aa, z, ab, ac, q, A, ad, B, C, ae, D, af, i, r, E int32
	var s, F, G, H, I, j, t, J, u, v, w, ag, ah, x, K, ai int32
	var y, L, aj, N, O, c, ak, al, am, an, ao, l, P, Q, ap, aq int32
	var ar, R, S, as, at, T, au, av, aw, ax, ay, U, az, aA, aB, aC int32
	var d, aD, aE, aF, aG, aH, n, V, W, aI, aJ, k, X, o, e, aK int32
	var aL, aM, aN, aO, p, Y, Z, b int32
	var aP, aQ, f, g float64
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = m.G27
	if h != aa {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G27
	if z != ab {
		goto k
	}
	aP = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aQ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_gt(aP, aQ) == 0 {
		goto b
	}
	return 1
a:
	return b
f:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	a = m.M
	if e != 0 {
		goto l
	}
	return -1
d:
	return base.B2i32(0 < o)
e:
	if k == 0 {
		b = t
		goto a
	}
	if i&2 != 0 {
		goto m
	}
	X = k
n:
	o = X
	goto d
b:
	return 0
o:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = aI - aJ
	goto e
c:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	a = m.M
	if d != 0 {
		goto p
	}
	return -1
j:
	ae = m.G26
	if h != ae {
		goto q
	}
	if l0 == l1 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = m.G26
	if D != af {
		goto r
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i != r {
		goto s
	}
	j = int32(uint32(i) >> 3)
t:
	t = 0
	if j == t {
		b = t
		goto a
	}
	if j == 1 {
		goto o
	}
	J = j<<2 + 8
	u = l0 + J
	v = l1 + J
	w = j
u:
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	ah = *(*int32)(unsafe.Add(a, uint32(v)))
	x = ag - ah
	if uint32(w) < 2 {
		k = x
		goto e
	}
	K = -4
	if x == 0 {
		u = u + K
		v = v + K
		w = w + -1
		goto u
	}
	k = x
	goto e
k:
	ac = m.G26
	if z != ac {
		goto c
	}
	f = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(q) {
		goto v
	}
	A = 1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_gt(f, base.F64_convert_i32_s(ad*(A-q&3))) == 0 {
		goto b
	}
	b = A
	goto a
v:
	if uint64(base.I64_reinterpret_f64(f)<<1) < 18437736874454810624 {
		goto w
	}
	if base.F64_gt(f, float64(0)) == 0 {
		goto b
	}
	return 1
w:
	B = q & 3
	if base.F64_ge(f, float64(0)) == 0 {
		goto x
	}
	C = 1
	if uint32(C) < uint32(B) {
		b = C
		goto a
	}
	if base.F64_lt(f, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto f
x:
	if B == 0 {
		goto b
	}
	if base.F64_gt(f, float64(-1.073741824e+09)) == 0 {
		goto f
	}
	return 1
q:
	ap = m.G10
	if h != ap {
		goto y
	}
	if l0 == l1 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = m.G10
	if aq != ar {
		goto c
	}
	R = -1
	S = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if S != R {
		goto z
	}
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as != 0 {
		b = R
		goto a
	}
z:
	return base.B2i32(0 < S)
r:
	ai = m.G27
	if D != ai {
		goto c
	}
	g = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(y) {
		goto A
	}
	L = 1
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_lt(g, base.F64_convert_i32_s(aj*(L-y&3))) != 0 {
		b = L
		goto a
	}
	goto b
s:
	E = 3
	s = i & E
	F = r & E
	if !(uint32(s) <= uint32(F)) {
		o = -1
		goto d
	}
	if !(uint32(F) <= uint32(s)) {
		o = 1
		goto d
	}
	G = 3
	H = int32(uint32(i) >> (uint(G) % 32))
	I = (H - int32(uint32(r)>>(uint(G)%32))) * (1 - s)
	if I != 0 {
		o = I
		goto d
	}
	j = H
	goto t
A:
	if uint64(base.I64_reinterpret_f64(g)<<1) < 18437736874454810624 {
		goto B
	}
	if base.F64_lt(g, float64(0)) == 0 {
		goto b
	}
	return 1
B:
	N = y & 3
	if base.F64_ge(g, float64(0)) == 0 {
		goto C
	}
	O = 1
	if uint32(O) < uint32(N) {
		goto b
	}
	if base.F64_lt(g, float64(1.073741824e+09)) != 0 {
		b = O
		goto a
	}
D:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	a = m.M
	if c != 0 {
		goto E
	}
	return -1
C:
	if N == 0 {
		return 1
	}
	if base.F64_gt(g, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto D
E:
	ak = m.G11
	if c == ak {
		goto g
	}
	al = m.G12
	if c == al {
		goto g
	}
	am = m.G5
	if c != am {
		goto F
	}
g:
	an = m.G11
	l = base.B2i32(c == an)
G:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		b = l
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return l
F:
	ao = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	l = ao
	goto G
y:
	at = m.G32
	if h != at {
		goto H
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = m.G32
	if T != au {
		goto I
	}
	av = Fn7694(m, l0, l1)
	a = m.M
	return av
H:
	ay = m.G41
	if h != ay {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = m.G41
	if U != az {
		goto J
	}
	aA = Fn7696(m, l0, l1)
	a = m.M
	return aA
I:
	aw = m.G41
	if T != aw {
		goto c
	}
	ax = Fn7695(m, l0, l1)
	a = m.M
	return ax
J:
	aB = m.G32
	if U != aB {
		goto c
	}
	aC = Fn7697(m, l0, l1)
	a = m.M
	return aC
p:
	aD = m.G11
	if d == aD {
		goto h
	}
	aE = m.G12
	if d == aE {
		goto h
	}
	aF = m.G5
	if d != aF {
		goto K
	}
h:
	aG = m.G11
	n = base.B2i32(d == aG)
L:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		b = n
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = n
	goto a
K:
	aH = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	n = aH
	goto L
m:
	X = 0 - k
	goto n
l:
	aK = m.G11
	if e == aK {
		goto i
	}
	aL = m.G12
	if e == aL {
		goto i
	}
	aM = m.G5
	if e != aM {
		goto M
	}
i:
	aN = m.G11
	p = base.B2i32(e == aN)
N:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		b = p
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	return p
M:
	aO = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	p = aO
	goto N
}
func Fn7711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ac, b, ad, t, u, z, ae, af, f, l, ag, ah, ai, n, A int32
	var c, g, aj, v, h, ak, B, w, o, al, am, an, C, D, E, x int32
	var F, ao, p, i, j, ap, G, aq, H, ar, as, d, at, I, au, J int32
	var av, aw, k, K, L, N, q, O, P, Q, R, S, T, ax, ay, az int32
	var r, U, V, W, aA, X, aB, aC, Y, e, Z, aa, ab, s int32
	var aD int64
	_, _ = ai, an
	y = 0
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	ad = m.G1
	aD = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	if l3 == y {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto a
	}
	if t == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 50378
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 89434
	al = m.G13
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, o+88888, b)
	a = m.M
a:
	ab = m.G1
	Fn7499(m, ab+50278, 867, ab+2191)
	a = m.M
	s = 0
d:
	m.G0 = b + 80
	return s
j:
	ap = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[154])))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	if H == 0 {
		goto o
	}
	ar = m.T0[H].(func(*base.Module, int32, int32) int32)(m, c, G)
	a = m.M
	d = ar
p:
	if d == 0 {
		goto k
	}
	at = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[155])))
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	J = *(*int32)(unsafe.Add(a, uint32(au)+72))
	if J == 0 {
		goto q
	}
	av = m.T0[J].(func(*base.Module, int32, int32) int32)(m, d, I)
	a = m.M
	k = av
r:
	if k == 0 {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto l
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	N = *(*int32)(unsafe.Add(a, uint32(g)+92))
	q = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = p
	if q == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < O {
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = P
	if P != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	if i == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		goto f
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	if R != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	if j == 0 {
		e = k
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		e = k
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		e = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	e = k
b:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		s = e
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		s = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	s = e
	goto d
s:
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < E {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = E + 1
t:
	x = *(*int32)(unsafe.Add(a, uint32(h)+4))
	F = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < F {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = F + 1
u:
	ao = m.Env.PyException_GetTraceback(m, h)
	a = m.M
	p = h
	i = x
	j = ao
	goto j
v:
	if f == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
c:
	g = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(g)+92))
	v = aj
w:
	h = *(*int32)(unsafe.Add(a, uint32(v)))
	if h == 0 {
		goto x
	}
	ak = m.G5
	if h != ak {
		goto s
	}
x:
	B = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if B != 0 {
		v = B
		goto w
	}
	w = 0
	p = w
	i = w
	j = w
	goto j
h:
	if l2 != 1 {
		goto n
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < A {
		c = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = A + 1
	c = n
	goto c
i:
	ae = m.G1
	af = Fn7624(m, l3, l1+l2<<2, b+64, b+76, l2, t, ae+50378)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if af < 0 {
		goto v
	}
	if l2 != 0 {
		c = f
		goto c
	}
	if f != 0 {
		c = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 50378
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 89434
	ag = m.G13
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, l+88888, b+32)
	a = m.M
	goto a
m:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto i
o:
	as = m.Env.PyObject_GetAttr(m, c, G)
	a = m.M
	d = as
	goto p
k:
	Fn7474(m, d)
	a = m.M
	ax = m.G4
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = Fn7498(m, g, ay)
	a = m.M
	if az == 0 {
		goto z
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+88))
	U = 0
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = U
	if r == U {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < V {
		goto g
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = W
	if W != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	aA = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < X {
		goto A
	}
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB))) = X + 1
A:
	Fn7501(m, g, i, p, j)
	a = m.M
	aC = m.G5
	e = aC
	goto b
q:
	aw = m.Env.PyObject_GetAttr(m, d, I)
	a = m.M
	k = aw
	goto r
z:
	Fn7501(m, g, i, p, j)
	a = m.M
	Y = m.G1
	Fn7499(m, Y+50278, 870, Y+2191)
	a = m.M
	e = 0
	goto b
}
func Fn7714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, aj, b, x, y, d, ak, t, u, z, A, B, al, am, e, C int32
	var D, E, F, G, H, I, J, K, L, n, N, o, an, ao, ap, g int32
	var aq, O, ar, P, as, at, f, k, au, Q, av, R, aw, ax, c, S int32
	var T, ay, U, az, aA, v, V, aB, aC, aD, aE, w, W, X, Y, Z int32
	var h, i, aa, ab, p, q, ac, ad, j, ae, af, r, aF, aG, aH, ag int32
	var ah, ai, l int32
	var aI int64
	_, _ = ap, aH
	s = 0
	aj = m.G0
	b = aj - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	x = 1
	if x < l2 {
		goto l
	}
	y = x
m:
	d = m.Env.PyTuple_FromArray(m, l1+4, y+-1)
	a = m.M
	if d == 0 {
		l = s
		goto c
	}
	ak = m.G1
	aI = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	if l3 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto a
	}
	if t == 0 {
		goto f
	}
	if l2 == 0 {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < z {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = z + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
n:
	A = 1
	if l2 < A {
		goto p
	}
	B = A
q:
	al = m.G1
	am = Fn7624(m, l3, l1+l2<<2, b+64, b+76, B, t, al+58093)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if am < 0 {
		goto r
	}
	if 0 < l2 {
		g = e
		goto d
	}
	C = (1 - l2) & 7
	if C == 0 {
		H = l2
		goto s
	}
	D = l2
	E = C
t:
	if e == 0 {
		goto g
	}
	F = D + 1
	G = E + -1
	if G != 0 {
		D = F
		E = G
		goto t
	}
	H = F
s:
	if uint32(l2+6) < 7 {
		g = e
		goto d
	}
	I = H + -1
u:
	if e == 0 {
		goto g
	}
	J = I + 8
	if J != 0 {
		I = J
		goto u
	}
	g = e
d:
	aq = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[154])))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+4))
	P = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if P == 0 {
		goto v
	}
	as = m.T0[P].(func(*base.Module, int32, int32) int32)(m, g, O)
	a = m.M
	f = as
w:
	k = 0
	if f == k {
		h = k
		i = k
		goto b
	}
	au = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[156])))
	av = *(*int32)(unsafe.Add(a, uint32(f)+4))
	R = *(*int32)(unsafe.Add(a, uint32(av)+72))
	if R == 0 {
		goto x
	}
	aw = m.T0[R].(func(*base.Module, int32, int32) int32)(m, f, Q)
	a = m.M
	c = aw
y:
	if c != 0 {
		goto z
	}
	h = 0
	i = f
b:
	Fn7474(m, i)
	a = m.M
	Fn7474(m, h)
	a = m.M
	aa = m.G1
	Fn7499(m, aa+57907, 882, aa+2191)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab == 0 {
		j = k
		goto e
	}
	p = ab
	q = k
A:
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		j = q
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		j = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = q
e:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		l = j
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		l = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = j
c:
	m.G0 = b + 80
	return l
l:
	y = l2
	goto m
a:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto h
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	ai = m.G1
	Fn7499(m, ai+57907, 881, ai+2191)
	a = m.M
	l = s
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 58093
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 89434
	aF = m.G13
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, r+88888, b+32)
	a = m.M
	goto a
f:
	if l2 < 1 {
		goto B
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < N {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = N + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	g = n
	goto d
p:
	B = l2
	goto q
r:
	if e == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 58093
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 89434
	an = m.G13
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, o+88888, b)
	a = m.M
	goto a
v:
	at = m.Env.PyObject_GetAttr(m, g, O)
	a = m.M
	f = at
	goto w
x:
	ax = m.Env.PyObject_GetAttr(m, f, Q)
	a = m.M
	c = ax
	goto y
z:
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto i
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(ay)+64))
	if U == 0 {
		goto D
	}
	az = m.G1
	aA = m.Env.Py_EnterRecursiveCall(m, az+9520)
	a = m.M
	if aA == 0 {
		goto E
	}
	h = c
	i = 0
	goto b
j:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto k
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	p = g
	q = X
	goto A
D:
	w = 0
	W = m.Env.PyObject_Call(m, c, d, w)
	a = m.M
	if W == w {
		h = c
		i = w
		goto b
	}
	X = W
	goto j
E:
	v = 0
	V = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, c, d, v)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if V != 0 {
		X = V
		goto j
	}
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB != 0 {
		h = c
		i = v
		goto b
	}
	aC = m.G1
	aD = m.G16
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+36487)
	a = m.M
	h = c
	i = v
	goto b
}
func Fn7715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, aj, b, x, y, d, ak, t, u, z, A, B, al, am, e, C int32
	var D, E, F, G, H, I, J, K, L, n, N, o, an, ao, ap, g int32
	var aq, O, ar, P, as, at, f, k, au, Q, av, R, aw, ax, c, S int32
	var T, ay, U, az, aA, v, V, aB, aC, aD, aE, w, W, X, Y, Z int32
	var h, i, aa, ab, p, q, ac, ad, j, ae, af, r, aF, aG, aH, ag int32
	var ah, ai, l int32
	var aI int64
	_, _ = ap, aH
	s = 0
	aj = m.G0
	b = aj - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	x = 1
	if x < l2 {
		goto l
	}
	y = x
m:
	d = m.Env.PyTuple_FromArray(m, l1+4, y+-1)
	a = m.M
	if d == 0 {
		l = s
		goto c
	}
	ak = m.G1
	aI = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	if l3 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto a
	}
	if t == 0 {
		goto f
	}
	if l2 == 0 {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < z {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = z + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
n:
	A = 1
	if l2 < A {
		goto p
	}
	B = A
q:
	al = m.G1
	am = Fn7624(m, l3, l1+l2<<2, b+64, b+76, B, t, al+82569)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if am < 0 {
		goto r
	}
	if 0 < l2 {
		g = e
		goto d
	}
	C = (1 - l2) & 7
	if C == 0 {
		H = l2
		goto s
	}
	D = l2
	E = C
t:
	if e == 0 {
		goto g
	}
	F = D + 1
	G = E + -1
	if G != 0 {
		D = F
		E = G
		goto t
	}
	H = F
s:
	if uint32(l2+6) < 7 {
		g = e
		goto d
	}
	I = H + -1
u:
	if e == 0 {
		goto g
	}
	J = I + 8
	if J != 0 {
		I = J
		goto u
	}
	g = e
d:
	aq = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[154])))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+4))
	P = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if P == 0 {
		goto v
	}
	as = m.T0[P].(func(*base.Module, int32, int32) int32)(m, g, O)
	a = m.M
	f = as
w:
	k = 0
	if f == k {
		h = k
		i = k
		goto b
	}
	au = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[157])))
	av = *(*int32)(unsafe.Add(a, uint32(f)+4))
	R = *(*int32)(unsafe.Add(a, uint32(av)+72))
	if R == 0 {
		goto x
	}
	aw = m.T0[R].(func(*base.Module, int32, int32) int32)(m, f, Q)
	a = m.M
	c = aw
y:
	if c != 0 {
		goto z
	}
	h = 0
	i = f
b:
	Fn7474(m, i)
	a = m.M
	Fn7474(m, h)
	a = m.M
	aa = m.G1
	Fn7499(m, aa+82514, 885, aa+2191)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab == 0 {
		j = k
		goto e
	}
	p = ab
	q = k
A:
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		j = q
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		j = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = q
e:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		l = j
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		l = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = j
c:
	m.G0 = b + 80
	return l
l:
	y = l2
	goto m
a:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto h
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	ai = m.G1
	Fn7499(m, ai+82514, 884, ai+2191)
	a = m.M
	l = s
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 82569
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 89434
	aF = m.G13
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, r+88888, b+32)
	a = m.M
	goto a
f:
	if l2 < 1 {
		goto B
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < N {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = N + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	g = n
	goto d
p:
	B = l2
	goto q
r:
	if e == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 82569
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 89434
	an = m.G13
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, o+88888, b)
	a = m.M
	goto a
v:
	at = m.Env.PyObject_GetAttr(m, g, O)
	a = m.M
	f = at
	goto w
x:
	ax = m.Env.PyObject_GetAttr(m, f, Q)
	a = m.M
	c = ax
	goto y
z:
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto i
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(ay)+64))
	if U == 0 {
		goto D
	}
	az = m.G1
	aA = m.Env.Py_EnterRecursiveCall(m, az+9520)
	a = m.M
	if aA == 0 {
		goto E
	}
	h = c
	i = 0
	goto b
j:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto k
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	p = g
	q = X
	goto A
D:
	w = 0
	W = m.Env.PyObject_Call(m, c, d, w)
	a = m.M
	if W == w {
		h = c
		i = w
		goto b
	}
	X = W
	goto j
E:
	v = 0
	V = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, c, d, v)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if V != 0 {
		X = V
		goto j
	}
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB != 0 {
		h = c
		i = v
		goto b
	}
	aC = m.G1
	aD = m.G16
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+36487)
	a = m.M
	h = c
	i = v
	goto b
}
func Fn7718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, aj, b, x, y, d, ak, t, u, z, A, B, al, am, e, C int32
	var D, E, F, G, H, I, J, K, L, n, N, o, an, ao, ap, g int32
	var aq, O, ar, P, as, at, f, k, au, Q, av, R, aw, ax, c, S int32
	var T, ay, U, az, aA, v, V, aB, aC, aD, aE, w, W, X, Y, Z int32
	var h, i, aa, ab, p, q, ac, ad, j, ae, af, r, aF, aG, aH, ag int32
	var ah, ai, l int32
	var aI int64
	_, _ = ap, aH
	s = 0
	aj = m.G0
	b = aj - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	x = 1
	if x < l2 {
		goto l
	}
	y = x
m:
	d = m.Env.PyTuple_FromArray(m, l1+4, y+-1)
	a = m.M
	if d == 0 {
		l = s
		goto c
	}
	ak = m.G1
	aI = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	if l3 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto a
	}
	if t == 0 {
		goto f
	}
	if l2 == 0 {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < z {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = z + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
n:
	A = 1
	if l2 < A {
		goto p
	}
	B = A
q:
	al = m.G1
	am = Fn7624(m, l3, l1+l2<<2, b+64, b+76, B, t, al+49035)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if am < 0 {
		goto r
	}
	if 0 < l2 {
		g = e
		goto d
	}
	C = (1 - l2) & 7
	if C == 0 {
		H = l2
		goto s
	}
	D = l2
	E = C
t:
	if e == 0 {
		goto g
	}
	F = D + 1
	G = E + -1
	if G != 0 {
		D = F
		E = G
		goto t
	}
	H = F
s:
	if uint32(l2+6) < 7 {
		g = e
		goto d
	}
	I = H + -1
u:
	if e == 0 {
		goto g
	}
	J = I + 8
	if J != 0 {
		I = J
		goto u
	}
	g = e
d:
	aq = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[154])))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+4))
	P = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if P == 0 {
		goto v
	}
	as = m.T0[P].(func(*base.Module, int32, int32) int32)(m, g, O)
	a = m.M
	f = as
w:
	k = 0
	if f == k {
		h = k
		i = k
		goto b
	}
	au = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[158])))
	av = *(*int32)(unsafe.Add(a, uint32(f)+4))
	R = *(*int32)(unsafe.Add(a, uint32(av)+72))
	if R == 0 {
		goto x
	}
	aw = m.T0[R].(func(*base.Module, int32, int32) int32)(m, f, Q)
	a = m.M
	c = aw
y:
	if c != 0 {
		goto z
	}
	h = 0
	i = f
b:
	Fn7474(m, i)
	a = m.M
	Fn7474(m, h)
	a = m.M
	aa = m.G1
	Fn7499(m, aa+48977, 894, aa+2191)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab == 0 {
		j = k
		goto e
	}
	p = ab
	q = k
A:
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		j = q
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		j = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = q
e:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		l = j
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		l = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = j
c:
	m.G0 = b + 80
	return l
l:
	y = l2
	goto m
a:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto h
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	ai = m.G1
	Fn7499(m, ai+48977, 893, ai+2191)
	a = m.M
	l = s
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 49035
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 89434
	aF = m.G13
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, r+88888, b+32)
	a = m.M
	goto a
f:
	if l2 < 1 {
		goto B
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < N {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = N + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	g = n
	goto d
p:
	B = l2
	goto q
r:
	if e == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 49035
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 89434
	an = m.G13
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, o+88888, b)
	a = m.M
	goto a
v:
	at = m.Env.PyObject_GetAttr(m, g, O)
	a = m.M
	f = at
	goto w
x:
	ax = m.Env.PyObject_GetAttr(m, f, Q)
	a = m.M
	c = ax
	goto y
z:
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto i
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(ay)+64))
	if U == 0 {
		goto D
	}
	az = m.G1
	aA = m.Env.Py_EnterRecursiveCall(m, az+9520)
	a = m.M
	if aA == 0 {
		goto E
	}
	h = c
	i = 0
	goto b
j:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto k
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	p = g
	q = X
	goto A
D:
	w = 0
	W = m.Env.PyObject_Call(m, c, d, w)
	a = m.M
	if W == w {
		h = c
		i = w
		goto b
	}
	X = W
	goto j
E:
	v = 0
	V = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, c, d, v)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if V != 0 {
		X = V
		goto j
	}
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB != 0 {
		h = c
		i = v
		goto b
	}
	aC = m.G1
	aD = m.G16
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+36487)
	a = m.M
	h = c
	i = v
	goto b
}
func Fn7719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, aj, b, x, y, d, ak, t, u, z, A, B, al, am, e, C int32
	var D, E, F, G, H, I, J, K, L, n, N, o, an, ao, ap, g int32
	var aq, O, ar, P, as, at, f, k, au, Q, av, R, aw, ax, c, S int32
	var T, ay, U, az, aA, v, V, aB, aC, aD, aE, w, W, X, Y, Z int32
	var h, i, aa, ab, p, q, ac, ad, j, ae, af, r, aF, aG, aH, ag int32
	var ah, ai, l int32
	var aI int64
	_, _ = ap, aH
	s = 0
	aj = m.G0
	b = aj - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	x = 1
	if x < l2 {
		goto l
	}
	y = x
m:
	d = m.Env.PyTuple_FromArray(m, l1+4, y+-1)
	a = m.M
	if d == 0 {
		l = s
		goto c
	}
	ak = m.G1
	aI = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	if l3 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto a
	}
	if t == 0 {
		goto f
	}
	if l2 == 0 {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < z {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = z + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
n:
	A = 1
	if l2 < A {
		goto p
	}
	B = A
q:
	al = m.G1
	am = Fn7624(m, l3, l1+l2<<2, b+64, b+76, B, t, al+17073)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if am < 0 {
		goto r
	}
	if 0 < l2 {
		g = e
		goto d
	}
	C = (1 - l2) & 7
	if C == 0 {
		H = l2
		goto s
	}
	D = l2
	E = C
t:
	if e == 0 {
		goto g
	}
	F = D + 1
	G = E + -1
	if G != 0 {
		D = F
		E = G
		goto t
	}
	H = F
s:
	if uint32(l2+6) < 7 {
		g = e
		goto d
	}
	I = H + -1
u:
	if e == 0 {
		goto g
	}
	J = I + 8
	if J != 0 {
		I = J
		goto u
	}
	g = e
d:
	aq = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[154])))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+4))
	P = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if P == 0 {
		goto v
	}
	as = m.T0[P].(func(*base.Module, int32, int32) int32)(m, g, O)
	a = m.M
	f = as
w:
	k = 0
	if f == k {
		h = k
		i = k
		goto b
	}
	au = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[159])))
	av = *(*int32)(unsafe.Add(a, uint32(f)+4))
	R = *(*int32)(unsafe.Add(a, uint32(av)+72))
	if R == 0 {
		goto x
	}
	aw = m.T0[R].(func(*base.Module, int32, int32) int32)(m, f, Q)
	a = m.M
	c = aw
y:
	if c != 0 {
		goto z
	}
	h = 0
	i = f
b:
	Fn7474(m, i)
	a = m.M
	Fn7474(m, h)
	a = m.M
	aa = m.G1
	Fn7499(m, aa+17043, 897, aa+2191)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab == 0 {
		j = k
		goto e
	}
	p = ab
	q = k
A:
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		j = q
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		j = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = q
e:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		l = j
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		l = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = j
c:
	m.G0 = b + 80
	return l
l:
	y = l2
	goto m
a:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto h
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	ai = m.G1
	Fn7499(m, ai+17043, 896, ai+2191)
	a = m.M
	l = s
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 17073
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 89434
	aF = m.G13
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, r+88888, b+32)
	a = m.M
	goto a
f:
	if l2 < 1 {
		goto B
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < N {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = N + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	g = n
	goto d
p:
	B = l2
	goto q
r:
	if e == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 17073
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 89434
	an = m.G13
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, o+88888, b)
	a = m.M
	goto a
v:
	at = m.Env.PyObject_GetAttr(m, g, O)
	a = m.M
	f = at
	goto w
x:
	ax = m.Env.PyObject_GetAttr(m, f, Q)
	a = m.M
	c = ax
	goto y
z:
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto i
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(ay)+64))
	if U == 0 {
		goto D
	}
	az = m.G1
	aA = m.Env.Py_EnterRecursiveCall(m, az+9520)
	a = m.M
	if aA == 0 {
		goto E
	}
	h = c
	i = 0
	goto b
j:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto k
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	p = g
	q = X
	goto A
D:
	w = 0
	W = m.Env.PyObject_Call(m, c, d, w)
	a = m.M
	if W == w {
		h = c
		i = w
		goto b
	}
	X = W
	goto j
E:
	v = 0
	V = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, c, d, v)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if V != 0 {
		X = V
		goto j
	}
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB != 0 {
		h = c
		i = v
		goto b
	}
	aC = m.G1
	aD = m.G16
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+36487)
	a = m.M
	h = c
	i = v
	goto b
}
func Fn7721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, aj, b, x, y, d, ak, t, u, z, A, B, al, am, e, C int32
	var D, E, F, G, H, I, J, K, L, n, N, o, an, ao, ap, g int32
	var aq, O, ar, P, as, at, f, k, au, Q, av, R, aw, ax, c, S int32
	var T, ay, U, az, aA, v, V, aB, aC, aD, aE, w, W, X, Y, Z int32
	var h, i, aa, ab, p, q, ac, ad, j, ae, af, r, aF, aG, aH, ag int32
	var ah, ai, l int32
	var aI int64
	_, _ = ap, aH
	s = 0
	aj = m.G0
	b = aj - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	x = 1
	if x < l2 {
		goto l
	}
	y = x
m:
	d = m.Env.PyTuple_FromArray(m, l1+4, y+-1)
	a = m.M
	if d == 0 {
		l = s
		goto c
	}
	ak = m.G1
	aI = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	if l3 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto a
	}
	if t == 0 {
		goto f
	}
	if l2 == 0 {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < z {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = z + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
n:
	A = 1
	if l2 < A {
		goto p
	}
	B = A
q:
	al = m.G1
	am = Fn7624(m, l3, l1+l2<<2, b+64, b+76, B, t, al+37643)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if am < 0 {
		goto r
	}
	if 0 < l2 {
		g = e
		goto d
	}
	C = (1 - l2) & 7
	if C == 0 {
		H = l2
		goto s
	}
	D = l2
	E = C
t:
	if e == 0 {
		goto g
	}
	F = D + 1
	G = E + -1
	if G != 0 {
		D = F
		E = G
		goto t
	}
	H = F
s:
	if uint32(l2+6) < 7 {
		g = e
		goto d
	}
	I = H + -1
u:
	if e == 0 {
		goto g
	}
	J = I + 8
	if J != 0 {
		I = J
		goto u
	}
	g = e
d:
	aq = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[154])))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+4))
	P = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if P == 0 {
		goto v
	}
	as = m.T0[P].(func(*base.Module, int32, int32) int32)(m, g, O)
	a = m.M
	f = as
w:
	k = 0
	if f == k {
		h = k
		i = k
		goto b
	}
	au = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[160])))
	av = *(*int32)(unsafe.Add(a, uint32(f)+4))
	R = *(*int32)(unsafe.Add(a, uint32(av)+72))
	if R == 0 {
		goto x
	}
	aw = m.T0[R].(func(*base.Module, int32, int32) int32)(m, f, Q)
	a = m.M
	c = aw
y:
	if c != 0 {
		goto z
	}
	h = 0
	i = f
b:
	Fn7474(m, i)
	a = m.M
	Fn7474(m, h)
	a = m.M
	aa = m.G1
	Fn7499(m, aa+37523, 903, aa+2191)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab == 0 {
		j = k
		goto e
	}
	p = ab
	q = k
A:
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		j = q
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		j = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = q
e:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		l = j
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		l = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = j
c:
	m.G0 = b + 80
	return l
l:
	y = l2
	goto m
a:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto h
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	ai = m.G1
	Fn7499(m, ai+37523, 902, ai+2191)
	a = m.M
	l = s
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 37643
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 89434
	aF = m.G13
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, r+88888, b+32)
	a = m.M
	goto a
f:
	if l2 < 1 {
		goto B
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < N {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = N + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	g = n
	goto d
p:
	B = l2
	goto q
r:
	if e == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 37643
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 89434
	an = m.G13
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, o+88888, b)
	a = m.M
	goto a
v:
	at = m.Env.PyObject_GetAttr(m, g, O)
	a = m.M
	f = at
	goto w
x:
	ax = m.Env.PyObject_GetAttr(m, f, Q)
	a = m.M
	c = ax
	goto y
z:
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto i
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(ay)+64))
	if U == 0 {
		goto D
	}
	az = m.G1
	aA = m.Env.Py_EnterRecursiveCall(m, az+9520)
	a = m.M
	if aA == 0 {
		goto E
	}
	h = c
	i = 0
	goto b
j:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto k
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	p = g
	q = X
	goto A
D:
	w = 0
	W = m.Env.PyObject_Call(m, c, d, w)
	a = m.M
	if W == w {
		h = c
		i = w
		goto b
	}
	X = W
	goto j
E:
	v = 0
	V = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, c, d, v)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if V != 0 {
		X = V
		goto j
	}
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB != 0 {
		h = c
		i = v
		goto b
	}
	aC = m.G1
	aD = m.G16
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+36487)
	a = m.M
	h = c
	i = v
	goto b
}
func Fn8072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, ak, b, x, y, d, al, t, u, z, A, B, am, C, an, e int32
	var D, E, F, G, H, I, J, K, L, N, n, O, o, ao, ap, aq int32
	var g, ar, P, as, Q, at, au, f, k, av, R, aw, S, ax, ay, c int32
	var T, U, az, V, aA, aB, v, W, aC, aD, aE, aF, w, X, Y, Z int32
	var aa, h, i, ab, ac, p, q, ad, ae, j, af, ag, r, aG, aH, aI int32
	var ah, ai, aj, l int32
	var aJ int64
	_, _ = aq, aI
	s = 0
	ak = m.G0
	b = ak - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	x = 1
	if x < l2 {
		goto l
	}
	y = x
m:
	d = m.Env.PyTuple_FromArray(m, l1+4, y+-1)
	a = m.M
	if d == 0 {
		l = s
		goto c
	}
	al = m.G1
	aJ = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	if l3 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto a
	}
	if t == 0 {
		goto f
	}
	if l2 == 0 {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < z {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = z + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
n:
	A = 1
	if l2 < A {
		goto p
	}
	B = A
q:
	am = m.G1
	C = 0
	an = Fn8017(m, l3, l1+l2<<2, b+64, 0, b+76, B, t, am+63478, C)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if an < C {
		goto r
	}
	if 0 < l2 {
		g = e
		goto d
	}
	D = (1 - l2) & 7
	if D == 0 {
		I = l2
		goto s
	}
	E = l2
	F = D
t:
	if e == 0 {
		goto g
	}
	G = E + 1
	H = F + -1
	if H != 0 {
		E = G
		F = H
		goto t
	}
	I = G
s:
	if uint32(l2+6) < 7 {
		g = e
		goto d
	}
	J = I + -1
u:
	if e == 0 {
		goto g
	}
	K = J + 8
	if K != 0 {
		J = K
		goto u
	}
	g = e
d:
	ar = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[162])))
	as = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(as)+72))
	if Q == 0 {
		goto v
	}
	at = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, g, P)
	a = m.M
	f = at
w:
	k = 0
	if f == k {
		h = k
		i = k
		goto b
	}
	av = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[163])))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aw)+72))
	if S == 0 {
		goto x
	}
	ax = m.T0[S].(func(*base.Module, int32, int32) int32)(m, f, R)
	a = m.M
	c = ax
y:
	if c != 0 {
		goto z
	}
	h = 0
	i = f
b:
	Fn7909(m, i)
	a = m.M
	Fn7909(m, h)
	a = m.M
	ab = m.G1
	Fn7925(m, ab+63315, 311, ab+2114)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac == 0 {
		j = k
		goto e
	}
	p = ac
	q = k
A:
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ad {
		j = q
		goto e
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ae
	if ae != 0 {
		j = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = q
e:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		l = j
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		l = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = j
c:
	m.G0 = b + 80
	return l
l:
	y = l2
	goto m
a:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	aj = m.G1
	Fn7925(m, aj+63315, 310, aj+2114)
	a = m.M
	l = s
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 63478
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 89434
	aG = m.G13
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, r+88888, b+32)
	a = m.M
	goto a
f:
	if l2 < 1 {
		goto B
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = O + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	g = n
	goto d
p:
	B = l2
	goto q
r:
	if e == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 63478
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 89434
	ao = m.G13
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, o+88888, b)
	a = m.M
	goto a
v:
	au = m.Env.PyObject_GetAttr(m, g, P)
	a = m.M
	f = au
	goto w
x:
	ay = m.Env.PyObject_GetAttr(m, f, R)
	a = m.M
	c = ay
	goto y
z:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto i
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = *(*int32)(unsafe.Add(a, uint32(az)+64))
	if V == 0 {
		goto D
	}
	aA = m.G1
	aB = m.Env.Py_EnterRecursiveCall(m, aA+9520)
	a = m.M
	if aB == 0 {
		goto E
	}
	h = c
	i = 0
	goto b
j:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto k
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	p = g
	q = Y
	goto A
D:
	w = 0
	X = m.Env.PyObject_Call(m, c, d, w)
	a = m.M
	if X == w {
		h = c
		i = w
		goto b
	}
	Y = X
	goto j
E:
	v = 0
	W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, c, d, v)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if W != 0 {
		Y = W
		goto j
	}
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC != 0 {
		h = c
		i = v
		goto b
	}
	aD = m.G1
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	m.Env.PyErr_SetString(m, aF, aD+36487)
	a = m.M
	h = c
	i = v
	goto b
}
func Fn8149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, ae, b, af, r, s, y, t, ag, ah, e, l, ai, aj, ak, n int32
	var z, h, A, al, u, am, i, B, o, an, ao, ap, C, D, E, aq int32
	var ar, as, F, c, at, au, v, w, G, H, I, J, f, j, K, L int32
	var N, d, O, P, Q, R, av, S, aw, T, ax, ay, U, p, V, W int32
	var X, Y, Z, aa, g, q, ab, ac, ad, k int32
	var az int64
	_, _ = ak, ap
	x = 0
	ae = m.G0
	b = ae - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	af = m.G1
	az = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	if l3 == x {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto a
	}
	if r == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 6685
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 89434
	an = m.G13
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, o+88888, b)
	a = m.M
a:
	ad = m.G1
	Fn7925(m, ad+6668, 1187, ad+2114)
	a = m.M
	k = 0
c:
	m.G0 = b + 64
	return k
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if q == 0 {
		k = g
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ab {
		k = g
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ac
	if ac != 0 {
		k = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	k = g
	goto c
b:
	aa = m.G1
	Fn7925(m, aa+6668, 1188, aa+2114)
	a = m.M
	g = 0
	goto d
e:
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = m.G28
	if at == au {
		goto o
	}
	f = 0
	j = c
	K = b + 60
	L = -2147483648
p:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	d = Fn7937(m, j, K, L)
	a = m.M
	if f == N {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto j
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	if d == 0 {
		goto b
	}
	av = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[166])))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aw)+76))
	if T == 0 {
		goto q
	}
	ax = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, h, S, d)
	a = m.M
	U = ax
r:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if U < 0 {
		goto s
	}
	if 1073741823 < p {
		goto k
	}
	V = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		g = W
		goto d
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	g = Y
	goto d
t:
	E = m.Env.PyErr_Occurred(m)
	a = m.M
	if E == 0 {
		goto u
	}
	aq = m.G15
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_GivenExceptionMatches(m, E, ar)
	a = m.M
	if as == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
u:
	F = Fn7944(m, u)
	a = m.M
	if F == 0 {
		goto b
	}
	c = F
	goto e
v:
	if e == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
g:
	A = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[164])))
	u = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[165])))
	am = *(*int32)(unsafe.Add(a, uint32(u)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, al, u, am)
	a = m.M
	if i == 0 {
		goto t
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < B {
		c = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = B + 1
	c = i
	goto e
h:
	if l2 != 1 {
		goto n
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < z {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = z + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	h = n
	goto g
i:
	t = 0
	ag = m.G1
	ah = Fn8017(m, l3, l1+l2<<2, b+56, t, b+52, l2, r, ag+6685, t)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ah < t {
		goto v
	}
	if l2 != 0 {
		h = e
		goto g
	}
	if e != 0 {
		h = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 6685
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 89434
	ai = m.G13
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, l+88888, b+32)
	a = m.M
	goto a
m:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < y {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = y + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	goto i
o:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
y:
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
z:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto l
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	f = w
	j = v
	K = b + 56
	L = 1
	goto p
q:
	ay = m.Env.PyObject_SetAttr(m, h, S, d)
	a = m.M
	U = ay
	goto r
s:
	if 1073741823 < p {
		goto b
	}
	Z = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
}
func Fn8150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, ae, b, af, r, s, y, t, ag, ah, e, l, ai, aj, ak, n int32
	var z, h, A, al, u, am, i, B, o, an, ao, ap, C, D, E, aq int32
	var ar, as, F, c, at, au, v, w, G, H, I, J, f, j, K, L int32
	var N, d, O, P, Q, R, av, S, aw, T, ax, ay, U, p, V, W int32
	var X, Y, Z, aa, g, q, ab, ac, ad, k int32
	var az int64
	_, _ = ak, ap
	x = 0
	ae = m.G0
	b = ae - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	af = m.G1
	az = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	if l3 == x {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto a
	}
	if r == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 56707
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 89434
	an = m.G13
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, o+88888, b)
	a = m.M
a:
	ad = m.G1
	Fn7925(m, ad+56690, 1191, ad+2114)
	a = m.M
	k = 0
c:
	m.G0 = b + 64
	return k
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if q == 0 {
		k = g
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ab {
		k = g
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ac
	if ac != 0 {
		k = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	k = g
	goto c
b:
	aa = m.G1
	Fn7925(m, aa+56690, 1192, aa+2114)
	a = m.M
	g = 0
	goto d
e:
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = m.G28
	if at == au {
		goto o
	}
	f = 0
	j = c
	K = b + 60
	L = -2147483648
p:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	d = Fn7937(m, j, K, L)
	a = m.M
	if f == N {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto j
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	if d == 0 {
		goto b
	}
	av = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[168])))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aw)+76))
	if T == 0 {
		goto q
	}
	ax = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, h, S, d)
	a = m.M
	U = ax
r:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if U < 0 {
		goto s
	}
	if 1073741823 < p {
		goto k
	}
	V = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		g = W
		goto d
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	g = Y
	goto d
t:
	E = m.Env.PyErr_Occurred(m)
	a = m.M
	if E == 0 {
		goto u
	}
	aq = m.G15
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_GivenExceptionMatches(m, E, ar)
	a = m.M
	if as == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
u:
	F = Fn7944(m, u)
	a = m.M
	if F == 0 {
		goto b
	}
	c = F
	goto e
v:
	if e == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
g:
	A = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[164])))
	u = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[167])))
	am = *(*int32)(unsafe.Add(a, uint32(u)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, al, u, am)
	a = m.M
	if i == 0 {
		goto t
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < B {
		c = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = B + 1
	c = i
	goto e
h:
	if l2 != 1 {
		goto n
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < z {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = z + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	h = n
	goto g
i:
	t = 0
	ag = m.G1
	ah = Fn8017(m, l3, l1+l2<<2, b+56, t, b+52, l2, r, ag+56707, t)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ah < t {
		goto v
	}
	if l2 != 0 {
		h = e
		goto g
	}
	if e != 0 {
		h = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 56707
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 89434
	ai = m.G13
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, l+88888, b+32)
	a = m.M
	goto a
m:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < y {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = y + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	goto i
o:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
y:
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
z:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto l
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	f = w
	j = v
	K = b + 56
	L = 1
	goto p
q:
	ay = m.Env.PyObject_SetAttr(m, h, S, d)
	a = m.M
	U = ay
	goto r
s:
	if 1073741823 < p {
		goto b
	}
	Z = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
}
func Fn8181(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, Z, c, aa, ab, b, o, v, p, ac, ad, q, ae, af, e, w int32
	var ag, ah, k, x, y, z, A, B, C, D, ai, r, aj, h, E, F int32
	var ak, al, am, G, s, H, I, d, an, ao, t, u, J, K, L, N int32
	var O, i, g, P, Q, R, S, T, U, V, f, W, l, X, Y, n int32
	j = 0
	Z = m.G0
	c = Z - 16
	m.G0 = c
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[169])))
	b = Fn7921(m, ab, j, j)
	a = m.M
	if b == j {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		p = o
		goto l
	}
	v = o + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	p = v
l:
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	ac = m.G44
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	q = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = af
	e = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[172])))
	if e == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = w + 1
n:
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[173])))
	k = m.Env.PyObject_VectorcallMethod(m, ah, c, int32(-2147483645), e)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		goto e
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
e:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto f
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if k != 0 {
		goto o
	}
	f = 1626
a:
	W = m.G1
	Fn7925(m, W+57832, f, W+2114)
	a = m.M
	l = 0
p:
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < X {
		n = l
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	if Y != 0 {
		n = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	n = l
b:
	m.G0 = c + 16
	return n
c:
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ao = m.G28
	if an == ao {
		goto q
	}
	O = c + 4
	i = d
	g = 0
	P = -2147483648
r:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	R = Fn7937(m, i, O, P)
	a = m.M
	if g == Q {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
d:
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	if R != 0 {
		l = R
		goto p
	}
	f = 1628
	goto a
k:
	I = m.G1
	Fn7925(m, I+57832, 1625, I+2114)
	a = m.M
	n = j
	goto b
m:
	s = 1626
	if 1073741823 < p {
		f = s
		goto a
	}
	H = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H != 0 {
		f = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	f = s
	goto a
o:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < B {
		goto h
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	if C != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	D = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[164])))
	r = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[174])))
	aj = *(*int32)(unsafe.Add(a, uint32(r)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, ai, r, aj)
	a = m.M
	if h == 0 {
		goto s
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < E {
		d = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = E + 1
	d = h
	goto c
s:
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		goto i
	}
	ak = m.G15
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_GivenExceptionMatches(m, F, al)
	a = m.M
	if am != 0 {
		goto t
	}
	f = 1628
	goto a
i:
	G = Fn7944(m, r)
	a = m.M
	if G != 0 {
		d = G
		goto c
	}
	f = 1628
	goto a
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
q:
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
u:
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
v:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto j
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	O = c
	i = t
	g = u
	P = 1
	goto r
}
func Fn8701(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aF, c, b, aG, aH, L, aI, aJ, aK, g, N, aL, aM, aN, n, aO int32
	var aP, O, P, o, aQ, Q, p, y, R, S, aR, h, z, e, aS, T int32
	var aT, A, U, B, V, W, C, D, X, E, k, Y, Z, aU, aV, aW int32
	var l, aa, ab, ac, ad, ae, af, ag, q, r, s, ah, ai, aX, d, aY int32
	var aj, aZ, ak, al, a0, am, a1, a2, an, ao, ap, aq, ar, as, F, t int32
	var at, au, av, aw, ax, a3, a4, a5, a6, ay, az, G, H, I, u, v int32
	var w, aA, aB, i, j, aC, aD, f, J, a7, aE, x, K int32
	_, _ = aN, a6
	aF = m.G0
	c = aF - 32
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aG {
	case 0:
		goto u
	case 1:
		goto v
	default:
		K = 0
	}
h:
	m.G0 = c + 32
	return K
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8566(m, l0)
	a = m.M
	K = x
	goto h
a:
	J = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a7 == J {
		x = J
		goto b
	}
	aE = m.G1
	Fn8695(m)
	a = m.M
	Fn8555(m, aE+22065, f, aE+2168)
	a = m.M
	x = J
	goto b
c:
	if j == 0 {
		f = i
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		f = i
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		f = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = i
	goto a
i:
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		i = u
		j = w
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		i = u
		j = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	i = u
	j = w
	goto c
j:
	if H == 0 {
		i = G
		j = I
		goto c
	}
	u = G
	v = H
	w = I
	goto i
k:
	G = 149
	H = ay
	I = az
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ax
	a3 = m.G1
	a4 = m.G19
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, a3+48262, c+16)
	a = m.M
	ay = q
	az = d
	goto k
m:
	G = av
	H = aw
	I = 0
	goto j
n:
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	if s == 0 {
		d = r
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ah {
		d = r
		goto o
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ai
	if ai != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = aX
o:
	aY = m.G5
	if d == aY {
		goto x
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aj + 1
y:
	aZ = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(b)+8))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if al != 0 {
		goto z
	}
	ax = aZ + 39957
	goto l
d:
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		x = ac
		goto b
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	x = ae
	goto b
q:
	Y = m.T0[E].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if Y != 0 {
		af = X
		ag = E
		q = k
		r = Y
		goto n
	}
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		l = k
		goto d
	}
	aU = m.G37
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = Fn8577(m, Z, aV)
	a = m.M
	if aW != 0 {
		goto A
	}
	av = 151
	aw = k
	goto m
e:
	aS = m.G20
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if z != aS {
		goto B
	}
	if T <= h {
		l = e
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	A = *(*int32)(unsafe.Add(a, uint32(aT+h<<2)))
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	if U < 1073741824 {
		W = U
		C = A
		goto r
	}
	D = A
s:
	af = h + 1
	ag = 0
	q = e
	r = D
	goto n
v:
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	if l2 == y {
		ay = p
		az = y
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	S = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if S != 0 {
		X = R
		E = S
		k = p
		goto q
	}
	aR = *(*int32)(unsafe.Add(a, uint32(p)+4))
	h = R
	z = aR
	e = p
	goto e
u:
	aH = m.G5
	if l2 == aH {
		goto C
	}
	L = 149
	if l2 == 0 {
		f = L
		goto a
	}
	aI = m.G1
	aJ = m.G13
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	m.Env.PyErr_SetString(m, aK, aI+22475)
	a = m.M
	f = L
	goto a
C:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		N = m.G1
		*(*int32)(unsafe.Add(a, uint32(c))) = N + 82728
		aL = m.G42
		aM = *(*int32)(unsafe.Add(a, uint32(aL)))
		aN = m.Env.PyErr_Format(m, aM, N+6390, c)
		a = m.M
		f = 151
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aO = m.G20
	if n == aO {
		goto D
	}
	aP = m.G21
	if n != aP {
		goto E
	}
D:
	O = 0
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		h = O
		z = n
		e = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = P + 1
	h = O
	z = n
	e = g
	goto e
E:
	o = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if o == 0 {
		f = 151
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aQ)+112))
	if Q != 0 {
		X = -1
		E = Q
		k = o
		goto q
	}
	u = 151
	v = o
	w = 0
	goto i
r:
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
	D = C
	goto s
B:
	if T <= h {
		l = e
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(e+h<<2+16)))
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < V {
		D = B
		goto s
	}
	W = V
	C = B
	goto r
A:
	m.Env.PyErr_Clear(m)
	a = m.M
	l = k
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = af
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto g
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	K = F
	goto h
x:
	aq = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
		F = aq
		goto f
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	F = as
	goto f
z:
	a0 = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if am == 0 {
		ax = a0 + 12304
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = al
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	an = m.Env.PyObject_VectorcallMethod(m, a2, c+20, int32(-2147483645), int32(0))
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto t
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if an != 0 {
		F = an
		goto f
	}
	av = 149
	aw = q
	goto m
}
func Fn8707(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aF, c, b, aG, aH, L, aI, aJ, aK, g, N, aL, aM, aN, n, aO int32
	var aP, O, P, o, aQ, Q, p, y, R, S, aR, h, z, e, aS, T int32
	var aT, A, U, B, V, W, C, D, X, E, k, Y, Z, aU, aV, aW int32
	var l, aa, ab, ac, ad, ae, af, ag, q, r, s, ah, ai, aX, d, aY int32
	var aj, aZ, ak, al, a0, am, a1, a2, an, ao, ap, aq, ar, as, F, t int32
	var at, au, av, aw, ax, a3, a4, a5, a6, ay, az, G, H, I, u, v int32
	var w, aA, aB, i, j, aC, aD, f, J, a7, aE, x, K int32
	_, _ = aN, a6
	aF = m.G0
	c = aF - 32
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aG {
	case 0:
		goto u
	case 1:
		goto v
	default:
		K = 0
	}
h:
	m.G0 = c + 32
	return K
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8566(m, l0)
	a = m.M
	K = x
	goto h
a:
	J = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a7 == J {
		x = J
		goto b
	}
	aE = m.G1
	Fn8695(m)
	a = m.M
	Fn8555(m, aE+22065, f, aE+2168)
	a = m.M
	x = J
	goto b
c:
	if j == 0 {
		f = i
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		f = i
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		f = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = i
	goto a
i:
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		i = u
		j = w
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		i = u
		j = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	i = u
	j = w
	goto c
j:
	if H == 0 {
		i = G
		j = I
		goto c
	}
	u = G
	v = H
	w = I
	goto i
k:
	G = 164
	H = ay
	I = az
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ax
	a3 = m.G1
	a4 = m.G19
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, a3+48262, c+16)
	a = m.M
	ay = q
	az = d
	goto k
m:
	G = av
	H = aw
	I = 0
	goto j
n:
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	if s == 0 {
		d = r
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ah {
		d = r
		goto o
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ai
	if ai != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = aX
o:
	aY = m.G5
	if d == aY {
		goto x
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aj + 1
y:
	aZ = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(b)+8))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if al != 0 {
		goto z
	}
	ax = aZ + 39957
	goto l
d:
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		x = ac
		goto b
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	x = ae
	goto b
q:
	Y = m.T0[E].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if Y != 0 {
		af = X
		ag = E
		q = k
		r = Y
		goto n
	}
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		l = k
		goto d
	}
	aU = m.G37
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = Fn8577(m, Z, aV)
	a = m.M
	if aW != 0 {
		goto A
	}
	av = 166
	aw = k
	goto m
e:
	aS = m.G20
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if z != aS {
		goto B
	}
	if T <= h {
		l = e
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	A = *(*int32)(unsafe.Add(a, uint32(aT+h<<2)))
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	if U < 1073741824 {
		W = U
		C = A
		goto r
	}
	D = A
s:
	af = h + 1
	ag = 0
	q = e
	r = D
	goto n
v:
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	if l2 == y {
		ay = p
		az = y
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	S = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if S != 0 {
		X = R
		E = S
		k = p
		goto q
	}
	aR = *(*int32)(unsafe.Add(a, uint32(p)+4))
	h = R
	z = aR
	e = p
	goto e
u:
	aH = m.G5
	if l2 == aH {
		goto C
	}
	L = 164
	if l2 == 0 {
		f = L
		goto a
	}
	aI = m.G1
	aJ = m.G13
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	m.Env.PyErr_SetString(m, aK, aI+22475)
	a = m.M
	f = L
	goto a
C:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		N = m.G1
		*(*int32)(unsafe.Add(a, uint32(c))) = N + 82728
		aL = m.G42
		aM = *(*int32)(unsafe.Add(a, uint32(aL)))
		aN = m.Env.PyErr_Format(m, aM, N+6390, c)
		a = m.M
		f = 166
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aO = m.G20
	if n == aO {
		goto D
	}
	aP = m.G21
	if n != aP {
		goto E
	}
D:
	O = 0
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		h = O
		z = n
		e = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = P + 1
	h = O
	z = n
	e = g
	goto e
E:
	o = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if o == 0 {
		f = 166
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aQ)+112))
	if Q != 0 {
		X = -1
		E = Q
		k = o
		goto q
	}
	u = 166
	v = o
	w = 0
	goto i
r:
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
	D = C
	goto s
B:
	if T <= h {
		l = e
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(e+h<<2+16)))
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < V {
		D = B
		goto s
	}
	W = V
	C = B
	goto r
A:
	m.Env.PyErr_Clear(m)
	a = m.M
	l = k
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = af
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto g
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	K = F
	goto h
x:
	aq = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
		F = aq
		goto f
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	F = as
	goto f
z:
	a0 = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if am == 0 {
		ax = a0 + 12304
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = al
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	an = m.Env.PyObject_VectorcallMethod(m, a2, c+20, int32(-2147483645), int32(0))
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto t
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if an != 0 {
		F = an
		goto f
	}
	av = 164
	aw = q
	goto m
}
func Fn9037(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, ae, b, af, t, u, F, ag, ah, e, k, ai, aj, ak, l, G int32
	var c, al, H, am, I, an, n, ao, ap, aq, J, K, ar, o, L, v int32
	var as, N, at, O, au, av, f, aw, P, ax, Q, ay, az, h, aA, R int32
	var aB, S, aC, aD, g, T, aE, U, aF, V, aG, aH, i, aI, W, aJ int32
	var X, aK, aL, p, w, x, d, Y, q, y, z, A, B, C, D, Z int32
	var aa, r, s, ab, ac, ad, j int32
	var aM int64
	_, _ = ak, aq
	E = 0
	ae = m.G0
	b = ae - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	af = m.G1
	aM = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	if l3 == E {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto a
	}
	if t == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 17843
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 89434
	ao = m.G13
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, n+88888, b)
	a = m.M
a:
	ad = m.G1
	Fn8860(m, ad+17833, 345, ad+2241)
	a = m.M
	j = 0
b:
	m.G0 = b + 80
	return j
f:
	L = 347
	v = 0
	if o == v {
		goto g
	}
	as = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[179])))
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(at)+72))
	if O == 0 {
		goto m
	}
	au = m.T0[O].(func(*base.Module, int32, int32) int32)(m, c, N)
	a = m.M
	f = au
n:
	if f == 0 {
		goto g
	}
	aw = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[180])))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	if Q == 0 {
		goto o
	}
	ay = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, c, P)
	a = m.M
	h = ay
p:
	if h == 0 {
		Y = f
		goto h
	}
	aA = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[181])))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if S == 0 {
		goto q
	}
	aC = m.T0[S].(func(*base.Module, int32, int32) int32)(m, c, R)
	a = m.M
	g = aC
r:
	if g != 0 {
		goto s
	}
	T = 0
	w = T
	x = T
i:
	y = f
	z = h
	A = 348
	B = w
	C = x
	D = 0
j:
	Fn8835(m, o)
	a = m.M
	Fn8835(m, y)
	a = m.M
	Fn8835(m, z)
	a = m.M
	Fn8835(m, B)
	a = m.M
	Fn8835(m, C)
	a = m.M
	Fn8835(m, D)
	a = m.M
	Z = m.G1
	Fn8860(m, Z+17833, A, Z+2241)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aa == 0 {
		j = v
		goto b
	}
	r = v
	s = aa
t:
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ab {
		j = r
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ac
	if ac != 0 {
		j = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	j = r
	goto b
u:
	ar = m.Env.PyObject_GetAttr(m, c, H)
	a = m.M
	o = ar
	goto f
v:
	if e == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
c:
	al = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[178])))
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(am)+72))
	if I == 0 {
		goto u
	}
	an = m.T0[I].(func(*base.Module, int32, int32) int32)(m, c, H)
	a = m.M
	o = an
	goto f
d:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	c = l
	goto c
e:
	ag = m.G1
	ah = Fn8960(m, l3, l1+l2<<2, b+64, b+76, l2, t, ag+17843)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ah < 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 17843
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 89434
	ai = m.G13
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, k+88888, b+32)
	a = m.M
	goto a
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
h:
	q = 0
	y = Y
	z = q
	A = L
	B = q
	C = q
	D = q
	goto j
g:
	Y = 0
	goto h
m:
	av = m.Env.PyObject_GetAttr(m, c, N)
	a = m.M
	f = av
	goto n
o:
	az = m.Env.PyObject_GetAttr(m, c, P)
	a = m.M
	h = az
	goto p
q:
	aD = m.Env.PyObject_GetAttr(m, c, R)
	a = m.M
	g = aD
	goto r
y:
	d = m.Env.PyTuple_New(m, int32(6))
	a = m.M
	if d == 0 {
		y = f
		z = h
		A = L
		B = g
		C = i
		D = p
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	r = d
	s = c
	goto t
s:
	aE = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[182])))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if V == 0 {
		goto z
	}
	aG = m.T0[V].(func(*base.Module, int32, int32) int32)(m, c, U)
	a = m.M
	i = aG
A:
	if i != 0 {
		goto B
	}
	w = g
	x = 0
	goto i
z:
	aH = m.Env.PyObject_GetAttr(m, c, U)
	a = m.M
	i = aH
	goto A
B:
	aI = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[183])))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aJ)+72))
	if X == 0 {
		goto C
	}
	aK = m.T0[X].(func(*base.Module, int32, int32) int32)(m, c, W)
	a = m.M
	p = aK
D:
	if p != 0 {
		goto y
	}
	w = g
	x = i
	goto i
C:
	aL = m.Env.PyObject_GetAttr(m, c, W)
	a = m.M
	p = aL
	goto D
}
func Fn9041(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, ab, b, ac, q, r, A, ad, ae, e, j, af, ag, ah, k, B int32
	var g, ai, C, aj, D, ak, l, al, am, an, E, F, ao, c, n, ap int32
	var aq, ar, G, s, H, I, J, K, as, at, au, av, aw, L, N, ax int32
	var ay, h, az, o, t, O, d, aA, aB, P, Q, R, S, T, aC, aD int32
	var aE, aF, u, v, w, U, aG, x, V, W, f, p, X, Y, Z, i int32
	var aH, aI, aJ, aa, y int64
	_, _ = ah, an
	z = 0
	ab = m.G0
	b = ab - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	ac = m.G1
	aH = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aH
	if l3 == z {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto a
	}
	if q == 0 {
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 6745
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 89434
	al = m.G13
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+88888, b)
	a = m.M
a:
	Z = m.G1
	Fn8860(m, Z+6735, 362, Z+2241)
	a = m.M
	i = 0
b:
	m.G0 = b + 80
	return i
j:
	n = 0
	if c == n {
		v = n
		w = n
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = m.G26
	ar = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[185])))
	if ap != aq {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s&1 == 0 {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if H <= 1073741823 {
		goto s
	}
	d = c
f:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aB = m.G26
	if aA != aB {
		goto t
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if P&1 == 0 {
		goto u
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if Q <= 1073741823 {
		goto v
	}
	f = d
k:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		i = f
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		i = f
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	if Y != 0 {
		i = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	i = f
	goto b
w:
	ao = m.Env.PyObject_GetAttr(m, g, C)
	a = m.M
	c = ao
	goto j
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
g:
	ai = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[184])))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	D = *(*int32)(unsafe.Add(a, uint32(aj)+72))
	if D == 0 {
		goto w
	}
	ak = m.T0[D].(func(*base.Module, int32, int32) int32)(m, g, C)
	a = m.M
	c = ak
	goto j
h:
	if l2 != 1 {
		goto q
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	g = k
	goto g
i:
	ad = m.G1
	ae = Fn8960(m, l3, l1+l2<<2, b+64, b+76, l2, q, ad+6745)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ae < 0 {
		goto x
	}
	if l2 != 0 {
		g = e
		goto g
	}
	if e != 0 {
		g = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 6745
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 89434
	af = m.G13
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, j+88888, b+32)
	a = m.M
	goto a
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
l:
	if 1073741823 < x {
		goto m
	}
	W = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	f = V
	goto k
A:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	x = aG
	V = u
	goto l
d:
	Fn8835(m, w)
	a = m.M
	Fn8835(m, v)
	a = m.M
	U = m.G1
	Fn8860(m, U+6735, 364, U+2241)
	a = m.M
	f = n
	goto k
n:
	if 1073741823 < t {
		d = o
		goto f
	}
	O = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		d = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = o
	goto f
c:
	if h != 0 {
		goto B
	}
	v = 0
	w = c
	goto d
C:
	ay = m.Env.PyLong_FromLong(m, int32(0))
	a = m.M
	h = ay
	goto c
e:
	ax = m.Env.PyNumber_Rshift(m, c, G)
	a = m.M
	h = ax
	goto c
r:
	J = s & 2
	K = int32(uint32(s) >> 3)
	if K == 1 {
		goto D
	}
	if K != 2 {
		goto E
	}
	aI = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	aJ = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	aa = aI<<30 | aJ
	if J != 0 {
		goto F
	}
	y = aa
G:
	if y < 0 {
		goto e
	}
	as = m.Env.PyLong_FromLongLong(m, int64(uint64(y)>>56))
	a = m.M
	h = as
	goto c
s:
	I = H + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	o = c
	t = I
	goto n
D:
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if J != 0 {
		goto H
	}
	N = L
I:
	if 0 <= N {
		goto C
	}
	goto e
E:
	at = m.G26
	au = *(*int32)(unsafe.Add(a, uint32(at)+48))
	av = *(*int32)(unsafe.Add(a, uint32(au)+48))
	aw = m.T0[av].(func(*base.Module, int32, int32) int32)(m, c, G)
	a = m.M
	h = aw
	goto c
F:
	y = 0 - aa
	goto G
H:
	N = 0 - L
	goto I
B:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	o = h
	t = az
	goto n
o:
	if u != 0 {
		goto A
	}
	v = d
	w = 0
	goto d
t:
	aD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[186])))
	aF = m.Env.PyNumber_And(m, d, aE)
	a = m.M
	u = aF
	goto o
u:
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if P&2 == 0 {
		T = S
		goto J
	}
	T = 1073741824 - S
J:
	aC = m.Env.PyLong_FromLong(m, T&255)
	a = m.M
	u = aC
	goto o
v:
	R = Q + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	x = R
	V = d
	goto l
}
func Fn9042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, ab, b, ac, q, r, A, ad, ae, e, j, af, ag, ah, k, B int32
	var g, ai, C, aj, D, ak, l, al, am, an, E, F, ao, c, n, ap int32
	var aq, ar, G, s, H, I, J, K, as, at, au, av, aw, L, N, ax int32
	var ay, h, az, o, t, O, d, aA, aB, P, Q, R, S, T, aC, aD int32
	var aE, aF, u, v, w, U, aG, x, V, W, f, p, X, Y, Z, i int32
	var aH, aI, aJ, aa, y int64
	_, _ = ah, an
	z = 0
	ab = m.G0
	b = ab - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	ac = m.G1
	aH = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aH
	if l3 == z {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto a
	}
	if q == 0 {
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 3369
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 89434
	al = m.G13
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+88888, b)
	a = m.M
a:
	Z = m.G1
	Fn8860(m, Z+3359, 366, Z+2241)
	a = m.M
	i = 0
b:
	m.G0 = b + 80
	return i
j:
	n = 0
	if c == n {
		v = n
		w = n
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = m.G26
	ar = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[187])))
	if ap != aq {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s&1 == 0 {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if H <= 1073741823 {
		goto s
	}
	d = c
f:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aB = m.G26
	if aA != aB {
		goto t
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if P&1 == 0 {
		goto u
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if Q <= 1073741823 {
		goto v
	}
	f = d
k:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		i = f
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		i = f
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	if Y != 0 {
		i = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	i = f
	goto b
w:
	ao = m.Env.PyObject_GetAttr(m, g, C)
	a = m.M
	c = ao
	goto j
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
g:
	ai = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[184])))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	D = *(*int32)(unsafe.Add(a, uint32(aj)+72))
	if D == 0 {
		goto w
	}
	ak = m.T0[D].(func(*base.Module, int32, int32) int32)(m, g, C)
	a = m.M
	c = ak
	goto j
h:
	if l2 != 1 {
		goto q
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	g = k
	goto g
i:
	ad = m.G1
	ae = Fn8960(m, l3, l1+l2<<2, b+64, b+76, l2, q, ad+3369)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ae < 0 {
		goto x
	}
	if l2 != 0 {
		g = e
		goto g
	}
	if e != 0 {
		g = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 3369
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 89434
	af = m.G13
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, j+88888, b+32)
	a = m.M
	goto a
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
l:
	if 1073741823 < x {
		goto m
	}
	W = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	f = V
	goto k
A:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	x = aG
	V = u
	goto l
d:
	Fn8835(m, w)
	a = m.M
	Fn8835(m, v)
	a = m.M
	U = m.G1
	Fn8860(m, U+3359, 368, U+2241)
	a = m.M
	f = n
	goto k
n:
	if 1073741823 < t {
		d = o
		goto f
	}
	O = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		d = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = o
	goto f
c:
	if h != 0 {
		goto B
	}
	v = 0
	w = c
	goto d
C:
	ay = m.Env.PyLong_FromLong(m, int32(0))
	a = m.M
	h = ay
	goto c
e:
	ax = m.Env.PyNumber_Rshift(m, c, G)
	a = m.M
	h = ax
	goto c
r:
	J = s & 2
	K = int32(uint32(s) >> 3)
	if K == 1 {
		goto D
	}
	if K != 2 {
		goto E
	}
	aI = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	aJ = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	aa = aI<<30 | aJ
	if J != 0 {
		goto F
	}
	y = aa
G:
	if y < 0 {
		goto e
	}
	as = m.Env.PyLong_FromLongLong(m, int64(uint64(y)>>48))
	a = m.M
	h = as
	goto c
s:
	I = H + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	o = c
	t = I
	goto n
D:
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if J != 0 {
		goto H
	}
	N = L
I:
	if 0 <= N {
		goto C
	}
	goto e
E:
	at = m.G26
	au = *(*int32)(unsafe.Add(a, uint32(at)+48))
	av = *(*int32)(unsafe.Add(a, uint32(au)+48))
	aw = m.T0[av].(func(*base.Module, int32, int32) int32)(m, c, G)
	a = m.M
	h = aw
	goto c
F:
	y = 0 - aa
	goto G
H:
	N = 0 - L
	goto I
B:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	o = h
	t = az
	goto n
o:
	if u != 0 {
		goto A
	}
	v = d
	w = 0
	goto d
t:
	aD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[186])))
	aF = m.Env.PyNumber_And(m, d, aE)
	a = m.M
	u = aF
	goto o
u:
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if P&2 == 0 {
		T = S
		goto J
	}
	T = 1073741824 - S
J:
	aC = m.Env.PyLong_FromLong(m, T&255)
	a = m.M
	u = aC
	goto o
v:
	R = Q + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	x = R
	V = d
	goto l
}
func Fn9366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, b, z, ad, k, A, q, B, r, C, s, ae, af, t, D, u int32
	var E, l, ag, ah, ai, v, aj, ak, F, w, x, G, al, H, I, y int32
	var d, e, am, an, ao, ap, J, aq, K, h, f, ar, L, as, at, c int32
	var au, N, O, P, Q, R, S, g, T, U, V, W, i, n, av, aw int32
	var ax, o, X, Y, p, Z, aa, ab, j int32
	var ay int64
	_, _ = ai, ax
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	ay = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[189])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	if l3 == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto g
	}
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto h
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 77831
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 18628
	ag = m.G13
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, l+88888, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ab = m.G1
	Fn9206(m, ab+77661, 122, ab+2134)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto c
	}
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
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 77831
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 18628
	av = m.G13
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, n+88888, b+32)
	a = m.M
	goto b
q:
	i = d + 2
	goto a
r:
	i = d + 3
	goto a
e:
	aq = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[190])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+4))
	L = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if L == 0 {
		goto s
	}
	as = m.T0[L].(func(*base.Module, int32, int32) int32)(m, f, K)
	a = m.M
	c = as
t:
	if c == 0 {
		goto i
	}
	au = m.Env.PyObject_DelItem(m, c, h)
	a = m.M
	if au < 0 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	P = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		g = P
		goto k
	}
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(R))) = Q + 1
	g = R
k:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if h == 0 {
		j = g
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		j = g
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		j = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = g
	goto d
m:
	F = (2 - l2) & 3
	if F == 0 {
		y = l2
		goto u
	}
	w = l2
	x = b + 72 + l2<<2
	G = F
v:
	al = *(*int32)(unsafe.Add(a, uint32(x)))
	if al == 0 {
		i = w
		goto a
	}
	H = w + 1
	I = G + -1
	if I != 0 {
		w = H
		x = x + 4
		G = I
		goto v
	}
	y = H
u:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = y
	e = b + 72 + y<<2
w:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if am == 0 {
		i = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if an != 0 {
		goto x
	}
	i = d + 1
	goto a
n:
	v = 0
	aj = m.G1
	ak = Fn9333(m, l3, A, b+56, v, b+72, l2, k, aj+77831, v)
	a = m.M
	if ak < v {
		goto b
	}
	goto m
g:
	if l2 != 2 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
h:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = 0
	ae = m.G1
	af = Fn9333(m, l3, A, b+56, s, b+72, l2, k, ae+77831, s)
	a = m.M
	if af < s {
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
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto h
x:
	ao = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ao == 0 {
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ap == 0 {
		goto r
	}
	J = d + 4
	if J != 2 {
		d = J
		e = e + 16
		goto w
	}
	goto e
s:
	at = m.Env.PyObject_GetAttr(m, f, K)
	a = m.M
	c = at
	goto t
i:
	Fn9176(m, c)
	a = m.M
	S = m.G1
	Fn9206(m, S+77661, 123, S+2134)
	a = m.M
	g = 0
	goto k
}
func Fn9395(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, b, B, ae, j, C, r, D, s, E, t, af, ag, u, F, v int32
	var G, k, ah, ai, aj, w, ak, al, H, x, y, I, am, J, K, z int32
	var e, f, an, ao, ap, aq, L, g, c, N, ar, as, l, O, P, Q int32
	var R, S, T, U, at, A, n, V, d, W, X, h, o, au, av, aw int32
	var p, Y, Z, q, aa, ab, ac, i int32
	var ax int64
	_, _ = aj, aw
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	B = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	ax = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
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
	C = l1 + l2<<2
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 74858
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 18628
	ah = m.G13
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, k+88888, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	if ab != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	ac = m.G1
	Fn9206(m, ac+74782, 257, ac+2134)
	a = m.M
	i = 0
d:
	m.G0 = b + 80
	return i
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 74858
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 18628
	au = m.G13
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, o+88888, b+32)
	a = m.M
	goto b
q:
	h = e + 2
	goto a
r:
	h = e + 3
	goto a
e:
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	l = m.Env.PyObject_VectorcallMethod(m, as, b+56, int32(-2147483646), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto j
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if l == 0 {
		goto t
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		goto k
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if S <= 1073741823 {
		goto u
	}
	d = c
g:
	if g == 0 {
		i = d
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < W {
		i = d
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	if X != 0 {
		i = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = d
	goto d
l:
	H = (2 - l2) & 3
	if H == 0 {
		z = l2
		goto v
	}
	x = l2
	y = b + 72 + l2<<2
	I = H
w:
	am = *(*int32)(unsafe.Add(a, uint32(y)))
	if am == 0 {
		h = x
		goto a
	}
	J = x + 1
	K = I + -1
	if K != 0 {
		x = J
		y = y + 4
		I = K
		goto w
	}
	z = J
v:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = z
	f = b + 72 + z<<2
x:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if an == 0 {
		h = e
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if ao != 0 {
		goto y
	}
	h = e + 1
	goto a
n:
	w = 0
	ak = m.G1
	al = Fn9333(m, l3, C, b+56, w, b+72, l2, j, ak+74858, w)
	a = m.M
	if al < w {
		goto b
	}
	goto l
h:
	if l2 != 2 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < E {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = 0
	af = m.G1
	ag = Fn9333(m, l3, C, b+56, t, b+72, l2, j, af+74858, t)
	a = m.M
	if ag < t {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto l
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
y:
	ap = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ap == 0 {
		goto q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aq == 0 {
		goto r
	}
	L = e + 4
	if L != 2 {
		e = L
		f = f + 16
		goto x
	}
	goto e
m:
	if 1073741823 < A {
		d = n
		goto g
	}
	V = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		d = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = n
	goto g
t:
	U = m.G1
	Fn9206(m, U+74782, 258, U+2134)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	A = at
	n = 0
	goto m
u:
	T = S + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	A = T
	n = c
	goto m
}
func Fn9423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, b, B, ae, j, C, r, D, s, E, t, af, ag, u, F, v int32
	var G, k, ah, ai, aj, w, ak, al, H, x, y, I, am, J, K, z int32
	var e, f, an, ao, ap, aq, L, g, c, N, ar, as, l, O, P, Q int32
	var R, S, T, U, at, A, n, V, d, W, X, h, o, au, av, aw int32
	var p, Y, Z, q, aa, ab, ac, i int32
	var ax int64
	_, _ = aj, aw
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	B = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	ax = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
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
	C = l1 + l2<<2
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 74858
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 18628
	ah = m.G13
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, k+88888, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	if ab != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	ac = m.G1
	Fn9206(m, ac+74748, 422, ac+2134)
	a = m.M
	i = 0
d:
	m.G0 = b + 80
	return i
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 74858
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 18628
	au = m.G13
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, o+88888, b+32)
	a = m.M
	goto b
q:
	h = e + 2
	goto a
r:
	h = e + 3
	goto a
e:
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	l = m.Env.PyObject_VectorcallMethod(m, as, b+56, int32(-2147483646), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto j
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if l == 0 {
		goto t
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		goto k
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if S <= 1073741823 {
		goto u
	}
	d = c
g:
	if g == 0 {
		i = d
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < W {
		i = d
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	if X != 0 {
		i = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = d
	goto d
l:
	H = (2 - l2) & 3
	if H == 0 {
		z = l2
		goto v
	}
	x = l2
	y = b + 72 + l2<<2
	I = H
w:
	am = *(*int32)(unsafe.Add(a, uint32(y)))
	if am == 0 {
		h = x
		goto a
	}
	J = x + 1
	K = I + -1
	if K != 0 {
		x = J
		y = y + 4
		I = K
		goto w
	}
	z = J
v:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = z
	f = b + 72 + z<<2
x:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if an == 0 {
		h = e
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if ao != 0 {
		goto y
	}
	h = e + 1
	goto a
n:
	w = 0
	ak = m.G1
	al = Fn9333(m, l3, C, b+56, w, b+72, l2, j, ak+74858, w)
	a = m.M
	if al < w {
		goto b
	}
	goto l
h:
	if l2 != 2 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < E {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = 0
	af = m.G1
	ag = Fn9333(m, l3, C, b+56, t, b+72, l2, j, af+74858, t)
	a = m.M
	if ag < t {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto l
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
y:
	ap = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ap == 0 {
		goto q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aq == 0 {
		goto r
	}
	L = e + 4
	if L != 2 {
		e = L
		f = f + 16
		goto x
	}
	goto e
m:
	if 1073741823 < A {
		d = n
		goto g
	}
	V = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		d = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = n
	goto g
t:
	U = m.G1
	Fn9206(m, U+74748, 423, U+2134)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	A = at
	n = 0
	goto m
u:
	T = S + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	A = T
	n = c
	goto m
}
func Fn9671(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ab, b, C, j, D, r, E, s, F, t, G, ac, ad, u, H int32
	var v, I, w, J, k, ae, af, ag, ah, ai, K, L, x, y, aj, z int32
	var A, c, d, ak, al, am, an, N, e, f, g, l, O, P, Q, R int32
	var S, T, h, n, ao, ap, aq, o, U, V, p, W, X, q, Y, Z int32
	var aa, i int32
	var ar, as int64
	_, _ = ag, aq
	B = 0
	ab = m.G0
	b = ab - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	C = m.G1
	ar = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[194])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	if l3 == B {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
		goto j
	}
	D = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 82053
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 18628
	ae = m.G13
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+88888, b)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	aa = m.G1
	Fn9467(m, aa+82045, 285, aa+2593)
	a = m.M
	i = 0
e:
	m.G0 = b + 96
	return i
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 82053
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 18628
	ao = m.G13
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, n+88888, b+32)
	a = m.M
	goto c
q:
	h = d + 2
	goto a
r:
	h = d + 3
	goto a
s:
	h = l2 + y
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	l = Fn9672(m, e, f, g)
	a = m.M
	if e == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto h
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if f == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto i
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if g == 0 {
		i = l
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		i = l
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		i = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = l
	goto e
m:
	K = 3
	L = l2 & K
	if L == K {
		A = l2
		goto t
	}
	x = b + 80 + l2<<2
	y = 0
u:
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	if aj == 0 {
		goto s
	}
	z = y + 1
	if L^z != 3 {
		x = x + 4
		y = z
		goto u
	}
	A = l2 + z
t:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + A<<2
	d = A
v:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak == 0 {
		h = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if al != 0 {
		goto w
	}
	h = d + 1
	goto a
n:
	ah = m.G1
	ai = Fn9620(m, l3, D, b+64, b+80, l2, j, ah+82053)
	a = m.M
	if ai < 0 {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto b
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	ac = m.G1
	ad = Fn9620(m, l3, D, b+64, b+80, l2, j, ac+82053)
	a = m.M
	if ad < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto k
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	goto l
w:
	am = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if am == 0 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if an == 0 {
		goto r
	}
	N = d + 4
	if N != 3 {
		c = c + 16
		d = N
		goto v
	}
	goto b
	goto b
}
func Fn9751(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, b, w, ag, j, x, p, y, q, z, ah, ai, r, A, s, B int32
	var k, aj, ak, al, am, an, C, t, u, D, ao, E, F, v, d, e int32
	var ap, aq, ar, as, G, at, H, f, c, au, I, av, aw, J, K, L int32
	var N, O, ax, P, ay, az, Q, R, S, T, U, V, g, W, X, Y int32
	var Z, h, l, aA, aB, aC, n, aa, ab, o, ac, ad, ae, i int32
	var aD int64
	_, _ = al, aC
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	aD = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	if l3 == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto g
	}
	x = l1 + l2<<2
	switch l2 {
	case 0:
		goto l
	case 1:
		goto h
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 18628
	aj = m.G13
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, k+88888, b)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	ae = m.G1
	Fn9467(m, ae+67583, 945, ae+2593)
	a = m.M
	i = 0
d:
	m.G0 = b + 80
	return i
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 18628
	aA = m.G13
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, l+88888, b+32)
	a = m.M
	goto b
o:
	h = d + 2
	goto a
p:
	h = d + 3
	goto a
e:
	at = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[198])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(au)+76))
	if I == 0 {
		goto q
	}
	av = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, c, H, f)
	a = m.M
	J = av
r:
	K = 0
	if K <= J {
		goto s
	}
	U = 946
t:
	V = m.G1
	Fn9467(m, V+67583, U, V+2593)
	a = m.M
	g = K
i:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto j
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if f == 0 {
		i = g
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		i = g
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		i = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = g
	goto d
k:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto u
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
v:
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if ao == 0 {
		h = t
		goto a
	}
	E = t + 1
	F = D + -1
	if F != 0 {
		t = E
		u = u + 4
		D = F
		goto v
	}
	v = E
u:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = v
	e = b + 72 + v<<2
w:
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if ap == 0 {
		h = d
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aq != 0 {
		goto x
	}
	h = d + 1
	goto a
l:
	am = m.G1
	an = Fn9620(m, l3, x, b+56, b+72, l2, j, am+68419)
	a = m.M
	if an < 0 {
		goto b
	}
	goto k
g:
	if l2 != 2 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto e
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	ah = m.G1
	ai = Fn9620(m, l3, x, b+56, b+72, l2, j, ah+68419)
	a = m.M
	if ai < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto h
x:
	ar = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ar == 0 {
		goto o
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if as == 0 {
		goto p
	}
	G = d + 4
	if G != 2 {
		d = G
		e = e + 16
		goto w
	}
	goto e
q:
	aw = m.Env.PyObject_SetAttr(m, c, H, f)
	a = m.M
	J = aw
	goto r
s:
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[199])))
	O = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[200])))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(ax)+76))
	if P == 0 {
		goto C
	}
	ay = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, c, O, N)
	a = m.M
	Q = ay
D:
	if 0 <= Q {
		goto E
	}
	U = 947
	goto t
C:
	az = m.Env.PyObject_SetAttr(m, c, O, N)
	a = m.M
	Q = az
	goto D
E:
	R = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		g = R
		goto i
	}
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(T))) = S + 1
	g = T
	goto i
}
func Fn9848(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ab, b, C, j, D, r, E, s, F, t, G, ac, ad, u, H int32
	var v, I, w, J, k, ae, af, ag, ah, ai, K, L, x, y, aj, z int32
	var A, c, d, ak, al, am, an, N, e, f, g, l, O, P, Q, R int32
	var S, T, h, n, ao, ap, aq, o, U, V, p, W, X, q, Y, Z int32
	var aa, i int32
	var ar, as int64
	_, _ = ag, aq
	B = 0
	ab = m.G0
	b = ab - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	C = m.G1
	ar = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	if l3 == B {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
		goto j
	}
	D = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 29988
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 18628
	ae = m.G13
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+88888, b)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	aa = m.G1
	Fn9467(m, aa+29975, 2418, aa+2593)
	a = m.M
	i = 0
e:
	m.G0 = b + 96
	return i
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 29988
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 18628
	ao = m.G13
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, n+88888, b+32)
	a = m.M
	goto c
q:
	h = d + 2
	goto a
r:
	h = d + 3
	goto a
s:
	h = l2 + y
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	l = Fn9847(m, l0, e, f, g)
	a = m.M
	if e == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto h
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if f == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto i
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if g == 0 {
		i = l
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		i = l
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		i = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = l
	goto e
m:
	K = 3
	L = l2 & K
	if L == K {
		A = l2
		goto t
	}
	x = b + 80 + l2<<2
	y = 0
u:
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	if aj == 0 {
		goto s
	}
	z = y + 1
	if L^z != 3 {
		x = x + 4
		y = z
		goto u
	}
	A = l2 + z
t:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + A<<2
	d = A
v:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak == 0 {
		h = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if al != 0 {
		goto w
	}
	h = d + 1
	goto a
n:
	ah = m.G1
	ai = Fn9620(m, l3, D, b+64, b+80, l2, j, ah+29988)
	a = m.M
	if ai < 0 {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto b
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	ac = m.G1
	ad = Fn9620(m, l3, D, b+64, b+80, l2, j, ac+29988)
	a = m.M
	if ad < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto k
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	goto l
w:
	am = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if am == 0 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if an == 0 {
		goto r
	}
	N = d + 4
	if N != 3 {
		c = c + 16
		d = N
		goto v
	}
	goto b
	goto b
}
func Fn10009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, U, b, V, p, q, t, r, W, X, g, j, Y, Z, aa, k int32
	var u, c, v, w, ab, ac, d, x, y, ad, ae, af, ag, l, ah, ai int32
	var aj, z, A, B, C, h, D, E, F, ak, al, e, G, H, am, an int32
	var ao, ap, I, J, K, L, aq, ar, i, N, n, O, P, Q, f, R int32
	var S, T, o int32
	var as int64
	_, _ = aa, aj
	s = 0
	U = m.G0
	b = U - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	V = m.G1
	as = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	if l3 == s {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto b
	}
	if p == 0 {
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 50997
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 89434
	ah = m.G13
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, l+88888, b)
	a = m.M
b:
	T = m.G1
	Fn9872(m, T+50978, 398, T+2403)
	a = m.M
	o = 0
e:
	m.G0 = b + 64
	return o
a:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		o = f
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		o = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = f
	goto e
c:
	Q = m.G1
	Fn9872(m, Q+50978, 399, Q+2403)
	a = m.M
	f = 0
	goto a
h:
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
i:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if C == 0 {
		goto r
	}
	if 1073741823 < h {
		goto j
	}
	D = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 1
s:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	e = m.Env.PyObject_VectorcallMethod(m, al, b+56, int32(-2147483647), F)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto k
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if e == 0 {
		goto c
	}
	am = m.G11
	if e == am {
		goto l
	}
	an = m.G12
	if e == an {
		goto l
	}
	ao = m.G5
	if e != ao {
		goto t
	}
l:
	ap = m.G11
	J = base.B2i32(e == ap)
u:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto m
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	aq = m.G11
	ar = m.G12
	if J != 0 {
		goto v
	}
	i = aq
w:
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		f = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = N + 1
	f = i
	goto a
x:
	B = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if B < 0 {
		n = d
		goto h
	}
	C = B
	goto i
y:
	if g == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < z {
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = A
	if A != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
z:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, ac, b+56, int32(-2147483647), w)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		goto n
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if d == 0 {
		goto c
	}
	ad = m.G11
	if d == ad {
		goto o
	}
	ae = m.G12
	if d == ae {
		goto o
	}
	af = m.G5
	if d != af {
		goto x
	}
o:
	ag = m.G11
	C = base.B2i32(d == ag)
	goto i
f:
	if l2 != 1 {
		goto q
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		c = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
	c = k
	goto d
g:
	r = 0
	W = m.G1
	X = Fn9955(m, l3, l1+l2<<2, b+56, r, b+52, l2, p, W+50997, r)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if X < r {
		goto y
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 50997
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 89434
	Y = m.G13
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, j+88888, b+32)
	a = m.M
	goto b
p:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < t {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = t + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	goto g
t:
	I = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if I < 0 {
		n = e
		goto h
	}
	J = I
	goto u
r:
	if 1073741823 < h {
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = h + 1
	if h == 1073741823 {
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h != 0 {
		f = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = d
	goto a
v:
	i = ar
	goto w
}
