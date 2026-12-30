//go:build !arm64 && !amd64

package p136

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p135"
	"unsafe"
)

func Fn538(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, b, u, T, f, v, n, w, o, x, U, y, V, p, z, q int32
	var A, g, W, X, Y, Z, B, aa, C, r, s, D, ab, E, F, t int32
	var c, d, ac, ad, ae, af, G, ag, ah, H, h, I, J, i, K, L int32
	var e, j, ai, aj, ak, k, N, O, l, P, Q, R int32
	var al int64
	_, _ = Y, ak
	S = m.G0
	b = S - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	u = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	al = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	if l3 == 0 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f < 0 {
		goto c
	}
	if f == 0 {
		goto h
	}
	v = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 100348
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27185
	W = m.G10
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, g+122245, b)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		goto f
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	if Q != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	R = m.G1
	Fn487(m, R+100310, 14, R+1194)
	a = m.M
e:
	m.G0 = b + 80
	return 0
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	if O != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 100348
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 27185
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, j+122245, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ag = m.G17
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	Fn533(m, ah)
	a = m.M
	H = m.G1
	Fn487(m, H+100310, 15, H+1194)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if h == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		goto g
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if J != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if i == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < K {
		goto e
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = L
	if L != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto e
j:
	C = (2 - l2) & 3
	if C == 0 {
		t = l2
		goto p
	}
	r = l2
	s = b + 72 + l2<<2
	D = C
q:
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	if ab == 0 {
		e = r
		goto a
	}
	E = r + 1
	F = D + -1
	if F != 0 {
		r = E
		s = s + 4
		D = F
		goto q
	}
	t = E
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = t
	d = b + 72 + t<<2
r:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if ac == 0 {
		e = c
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ad != 0 {
		goto s
	}
	e = c + 1
	goto a
k:
	Z = m.G1
	B = 0
	aa = Fn532(m, l3, v, b+56, b+72, l2, f, Z+100348, B)
	a = m.M
	if aa < B {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = z + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < A {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = A + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto b
i:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	U = m.G1
	y = 0
	V = Fn532(m, l3, v, b+56, b+72, l2, f, U+100348, y)
	a = m.M
	if V < y {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < w {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = w + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto i
s:
	ae = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ae == 0 {
		goto n
	}
	af = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if af == 0 {
		goto o
	}
	G = c + 4
	if G != 2 {
		c = G
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, b, u, T, f, v, n, w, o, x, U, y, V, p, z, q int32
	var A, g, W, X, Y, Z, B, aa, C, r, s, D, ab, E, F, t int32
	var c, d, ac, ad, ae, af, G, ag, ah, H, h, I, J, i, K, L int32
	var e, j, ai, aj, ak, k, N, O, l, P, Q, R int32
	var al int64
	_, _ = Y, ak
	S = m.G0
	b = S - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	u = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	al = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	if l3 == 0 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f < 0 {
		goto c
	}
	if f == 0 {
		goto h
	}
	v = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 97886
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27185
	W = m.G10
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, g+122245, b)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		goto f
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	if Q != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	R = m.G1
	Fn487(m, R+97848, 32, R+1194)
	a = m.M
e:
	m.G0 = b + 80
	return 0
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	if O != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 97886
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 27185
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, j+122245, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ag = m.G17
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	Fn533(m, ah)
	a = m.M
	H = m.G1
	Fn487(m, H+97848, 33, H+1194)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if h == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		goto g
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if J != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if i == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < K {
		goto e
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = L
	if L != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto e
j:
	C = (2 - l2) & 3
	if C == 0 {
		t = l2
		goto p
	}
	r = l2
	s = b + 72 + l2<<2
	D = C
q:
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	if ab == 0 {
		e = r
		goto a
	}
	E = r + 1
	F = D + -1
	if F != 0 {
		r = E
		s = s + 4
		D = F
		goto q
	}
	t = E
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = t
	d = b + 72 + t<<2
r:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if ac == 0 {
		e = c
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ad != 0 {
		goto s
	}
	e = c + 1
	goto a
k:
	Z = m.G1
	B = 0
	aa = Fn532(m, l3, v, b+56, b+72, l2, f, Z+97886, B)
	a = m.M
	if aa < B {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = z + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < A {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = A + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto b
i:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	U = m.G1
	y = 0
	V = Fn532(m, l3, v, b+56, b+72, l2, f, U+97886, y)
	a = m.M
	if V < y {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < w {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = w + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto i
s:
	ae = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ae == 0 {
		goto n
	}
	af = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if af == 0 {
		goto o
	}
	G = c + 4
	if G != 2 {
		c = G
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn1681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, V, b, W, r, s, w, X, Y, g, l, Z, aa, ab, n, x int32
	var c, ac, y, ad, z, ae, o, af, ag, ah, A, B, ai, e, aj, C int32
	var ak, D, al, am, d, t, E, f, an, F, G, ao, H, I, p, J int32
	var K, q, L, N, h, O, P, Q, u, R, i, j, S, T, U, k int32
	var ap int64
	_, _ = ab, ah
	v = 0
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	W = m.G1
	ap = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	if l3 == v {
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
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 26556
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 122704
	af = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, o+122245, b)
	a = m.M
a:
	U = m.G1
	Fn1574(m, U+26252, 119, U+1087)
	a = m.M
	k = 0
b:
	m.G0 = b + 80
	return k
i:
	if e == 0 {
		goto c
	}
	aj = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[6])))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(ak)+72))
	if D == 0 {
		goto o
	}
	al = m.T0[D].(func(*base.Module, int32, int32) int32)(m, c, C)
	a = m.M
	d = al
p:
	t = 0
	if d == t {
		p = t
		goto j
	}
	E = 0
	f = m.Env.PySet_New(m, E)
	a = m.M
	if f == E {
		p = t
		goto j
	}
	an = m.Env.PySet_Add(m, f, e)
	a = m.M
	if 0 <= an {
		goto q
	}
	p = f
j:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto k
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	if d == 0 {
		h = p
		goto d
	}
	q = p
r:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		h = q
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		h = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = q
d:
	if h == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
c:
	Q = m.G1
	Fn1574(m, Q+26252, 126, Q+1087)
	a = m.M
	u = 0
	R = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if R == u {
		k = u
		goto b
	}
	i = u
	j = R
e:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		k = i
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		k = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	k = i
	goto b
s:
	ai = m.Env.PyObject_GetAttr(m, c, y)
	a = m.M
	e = ai
	goto i
t:
	if g == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	if B != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
f:
	ac = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[5])))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = *(*int32)(unsafe.Add(a, uint32(ad)+72))
	if z == 0 {
		goto s
	}
	ae = m.T0[z].(func(*base.Module, int32, int32) int32)(m, c, y)
	a = m.M
	e = ae
	goto i
g:
	if l2 != 1 {
		goto n
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < x {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = x + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	c = n
	goto f
h:
	X = m.G1
	Y = Fn1657(m, l3, l1+l2<<2, b+64, b+76, l2, r, X+26556)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y < 0 {
		goto t
	}
	if l2 != 0 {
		c = g
		goto f
	}
	if g != 0 {
		c = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 26556
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 122704
	Z = m.G10
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, l+122245, b+32)
	a = m.M
	goto a
m:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < w {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = w + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto h
o:
	am = m.Env.PyObject_GetAttr(m, c, C)
	a = m.M
	d = am
	goto p
q:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto l
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	ao = m.Env.PySet_Add(m, f, d)
	a = m.M
	if !(0 <= ao) {
		q = f
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		i = f
		j = c
		goto e
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		i = f
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = f
	j = c
	goto e
}
func Fn1847(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, K, s, L, N, O, j, P, Q, R, t, S, T, U, V, u int32
	var W, g, k, X, v, l, w, x, y, z, h, A, n, o, p, Y int32
	var Z, q, B, aa, r, ab, ac, ad, C, ae, af, ag, ah, ai, aj, D int32
	var ak, al, am, E, an, F, ao, ap, aq, ar, as, G, at, au, av, aw int32
	var ax, ay, az, aA, i, H, I, aB, aC, c, J, b int32
	var aD, aE, d, e float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = m.G25
	if f != K {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = m.G25
	if s != L {
		goto j
	}
	aD = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aE = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	N = m.G22
	if base.F64_lt(aE, aD) == 0 {
		goto a
	}
	b = N
b:
	return b
e:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		b = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
	return c
d:
	aC = m.G21
	c = aC
	goto e
g:
	aB = m.G22
	if I < 0 {
		c = aB
		goto e
	}
	goto d
f:
	if i == 0 {
		goto d
	}
	if g&2 != 0 {
		goto k
	}
	H = i
l:
	I = H
	goto g
a:
	aA = m.G21
	return aA
m:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	az = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = ay - az
	goto f
c:
	ax = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	b = ax
	goto b
i:
	V = m.G24
	if f != V {
		goto n
	}
	if l0 == l1 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = m.G24
	if u != W {
		goto o
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g != k {
		goto p
	}
	h = int32(uint32(g) >> 3)
q:
	if h == 0 {
		goto d
	}
	if h == 1 {
		goto m
	}
	A = h<<2 + 8
	n = l0 + A
	o = l1 + A
	p = h
r:
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	q = Y - Z
	if uint32(p) < 2 {
		i = q
		goto f
	}
	B = -4
	if q == 0 {
		n = n + B
		o = o + B
		p = p + -1
		goto r
	}
	i = q
	goto f
j:
	O = m.G24
	if s != O {
		goto c
	}
	d = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(j) {
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = m.G22
	if base.F64_lt(d, base.F64_convert_i32_s(P*(1-j&3))) == 0 {
		goto a
	}
	b = Q
	goto b
s:
	if uint64(base.I64_reinterpret_f64(d)<<1) < 18437736874454810624 {
		goto t
	}
	R = m.G22
	if base.F64_lt(d, float64(0)) == 0 {
		goto a
	}
	b = R
	goto b
t:
	t = j & 3
	if base.F64_ge(d, float64(0)) == 0 {
		goto u
	}
	if 1 < uint32(t) {
		goto a
	}
	S = m.G22
	if base.F64_lt(d, float64(1.073741824e+09)) != 0 {
		b = S
		goto b
	}
v:
	U = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	return U
u:
	T = m.G22
	if t == 0 {
		b = T
		goto b
	}
	if base.F64_gt(d, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto v
n:
	ah = m.G26
	if f != ah {
		goto w
	}
	if l0 == l1 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = m.G26
	if ai != aj {
		goto c
	}
	D = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if D != -1 {
		goto h
	}
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto h
	}
	return 0
o:
	aa = m.G25
	if u != aa {
		goto c
	}
	e = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(r) {
		goto x
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ac = m.G22
	if base.F64_gt(e, base.F64_convert_i32_s(ab*(1-r&3))) != 0 {
		b = ac
		goto b
	}
	goto a
p:
	X = m.G22
	v = 3
	l = g & v
	w = k & v
	if uint32(w) < uint32(l) {
		c = X
		goto e
	}
	if uint32(l) < uint32(w) {
		goto d
	}
	x = 3
	y = int32(uint32(g) >> (uint(x) % 32))
	z = (y - int32(uint32(k)>>(uint(x)%32))) * (1 - l)
	if z != 0 {
		I = z
		goto g
	}
	h = y
	goto q
x:
	if uint64(base.I64_reinterpret_f64(e)<<1) < 18437736874454810624 {
		goto y
	}
	ad = m.G22
	if base.F64_gt(e, float64(0)) == 0 {
		goto a
	}
	b = ad
	goto b
y:
	C = r & 3
	if base.F64_ge(e, float64(0)) == 0 {
		goto z
	}
	ae = m.G22
	if 1 < uint32(C) {
		b = ae
		goto b
	}
	if base.F64_lt(e, float64(1.073741824e+09)) != 0 {
		goto a
	}
A:
	ag = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	return ag
z:
	if C == 0 {
		goto a
	}
	af = m.G22
	if base.F64_gt(e, float64(-1.073741824e+09)) != 0 {
		b = af
		goto b
	}
	goto A
w:
	an = m.G30
	if f != an {
		goto B
	}
	if l0 == l1 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = m.G30
	if F != ao {
		goto C
	}
	ap = Fn1849(m, l0, l1)
	a = m.M
	return ap
h:
	al = m.G21
	am = m.G22
	if D < 0 {
		goto D
	}
	E = al
E:
	return E
D:
	E = am
	goto E
B:
	as = m.G31
	if f != as {
		goto c
	}
	if l0 == l1 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = m.G31
	if G != at {
		goto F
	}
	au = Fn1851(m, l0, l1)
	a = m.M
	return au
C:
	aq = m.G31
	if F != aq {
		goto c
	}
	ar = Fn1850(m, l0, l1)
	a = m.M
	return ar
F:
	av = m.G30
	if G != av {
		goto c
	}
	aw = Fn1852(m, l0, l1)
	a = m.M
	return aw
k:
	H = 0 - i
	goto l
}
func Fn2266(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ac, d, j, w, x, y, z, A, ad, ae, af, g, ag, B, C, D int32
	var p, k, E, q, h, ah, ai, i, e, aj, ak, l, r, s, F, G int32
	var t, H, I, al, J, am, u, K, an, L, N, ao, O, ap, aq, ar int32
	var P, as, at, au, av, Q, aw, ax, R, S, ay, az, f, T, U, b int32
	var v, V, W, n, aA, aB, aC, aD, aE, X, Y, o, Z, aa, ab, c int32
	ac = m.G0
	d = ac - 16
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if j == 0 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < w {
		c = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = w + 1
	c = j
a:
	m.G0 = d + 16
	return c
k:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = x
	y = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if y == x {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == 0 {
		goto c
	}
	A = 0
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[7])))
	af = m.Env.PyDict_GetItemRef(m, z, ae, d+4)
	a = m.M
	if af < A {
		c = A
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if g == 0 {
		goto l
	}
	ag = m.G5
	if g != ag {
		goto m
	}
l:
	if g == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if D != 0 {
		k = D
		goto h
	}
	p = m.Env.PyDict_New(m)
	a = m.M
	if p != 0 {
		goto n
	}
	c = 0
	goto a
m:
	q = 0
	h = m.Env.PyLong_FromLong(m, int32(1))
	a = m.M
	if h == q {
		b = q
		goto e
	}
	ah = m.G1
	ai = m.Env.Py_EnterRecursiveCall(m, ah+92766)
	a = m.M
	if ai != 0 {
		b = q
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aj = m.G14
	ak = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[8])))
	if e == aj {
		goto b
	}
	if e == l {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if r != 0 {
		goto o
	}
	s = e
p:
	if s == 0 {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if F != l {
		s = F
		goto p
	}
b:
	L = *(*int32)(unsafe.Add(a, uint32(i)+8))
	N = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if N&8 == 0 {
		goto f
	}
	if N&32 != 0 {
		O = 0
		goto r
	}
	ao = *(*int32)(unsafe.Add(a, uint32(i)+12))
	O = ao
r:
	ap = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aq = m.G1
	ar = m.Env.Py_EnterRecursiveCall(m, aq+12537)
	a = m.M
	if ar == 0 {
		goto s
	}
	f = 0
d:
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < T {
		b = f
		goto e
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		b = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = f
e:
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	V = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < V {
		goto i
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = W
	if W != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	n = 0
	if b == n {
		c = n
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+87)))
	if aB&32 != 0 {
		goto t
	}
	aC = m.G1
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+12119)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < X {
		c = n
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	if Y != 0 {
		c = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = n
	goto a
h:
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < E {
		c = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = E + 1
	c = k
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = p
	k = p
	goto h
f:
	Q = d + 12
	if e != l {
		goto u
	}
	R = 24
v:
	S = *(*int32)(unsafe.Add(a, uint32(i+R)))
	if S == 0 {
		goto j
	}
	ay = m.T0[S].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, Q, -2147483647, 0)
	a = m.M
	f = ay
	goto d
q:
	am = m.G15
	if l == am {
		goto b
	}
	u = e
w:
	if u == 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(u)+128))
	an = m.G14
	if K != an {
		u = K
		goto w
	}
	goto b
o:
	G = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if G < 1 {
		goto f
	}
	t = r + 16
	H = G
x:
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if I == l {
		goto b
	}
	al = m.G14
	if I == al {
		goto b
	}
	J = H + -1
	if J == 0 {
		goto f
	}
	t = t + 4
	H = J
	goto x
s:
	P = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, O, h)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if P != 0 {
		f = P
		goto d
	}
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as != 0 {
		f = 0
		goto d
	}
	at = m.G1
	au = m.G16
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	m.Env.PyErr_SetString(m, av, at+50997)
	a = m.M
	f = 0
	goto d
j:
	az = m.Env.PyObject_VectorcallDict(m, i, Q, int32(-2147483647), int32(0))
	a = m.M
	f = az
	goto d
u:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if aw&8 == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)+28))
	R = ax
	goto v
t:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = b
	if o == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	c = b
	goto a
}
func Fn2597(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, b, y, V, j, z, p, A, q, B, r, W, X, s, C, t int32
	var D, k, Y, Z, aa, u, ab, ac, E, v, w, F, ad, G, H, x int32
	var d, e, ae, af, ag, ah, I, f, g, ai, aj, c, J, K, L, N int32
	var O, h, l, ak, al, am, n, P, Q, o, R, S, T, i int32
	var an int64
	_, _ = aa, am
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	an = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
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
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 84730
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 27185
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, k+122245, b)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < R {
		goto f
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = S
	if S != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	T = m.G1
	Fn2452(m, T+84721, 61, T+2445)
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
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < P {
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	if Q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 84730
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27185
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, l+122245, b+32)
	a = m.M
	goto b
n:
	h = d + 2
	goto a
o:
	h = d + 3
	goto a
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ai = m.G21
	aj = m.G22
	if g == f {
		goto p
	}
	c = ai
q:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
r:
	if g == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < K {
		goto g
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	if L != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	if f == 0 {
		i = c
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		i = c
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		i = c
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = c
	goto d
j:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto s
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
t:
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	if ad == 0 {
		h = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto t
	}
	x = G
s:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = x
	e = b + 72 + x<<2
u:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if ae == 0 {
		h = d
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if af != 0 {
		goto v
	}
	h = d + 1
	goto a
k:
	u = 0
	ab = m.G1
	ac = Fn2566(m, l3, z, b+56, u, b+72, l2, j, ab+84730, u)
	a = m.M
	if ac < u {
		goto b
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto e
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = 0
	W = m.G1
	X = Fn2566(m, l3, z, b+56, r, b+72, l2, j, W+84730, r)
	a = m.M
	if X < r {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
v:
	ag = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ag == 0 {
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ah == 0 {
		goto o
	}
	I = d + 4
	if I != 2 {
		d = I
		e = e + 16
		goto u
	}
	goto e
p:
	c = aj
	goto q
}
func Fn2598(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, b, y, V, j, z, p, A, q, B, r, W, X, s, C, t int32
	var D, k, Y, Z, aa, u, ab, ac, E, v, w, F, ad, G, H, x int32
	var d, e, ae, af, ag, ah, I, f, g, ai, aj, c, J, K, L, N int32
	var O, h, l, ak, al, am, n, P, Q, o, R, S, T, i int32
	var an int64
	_, _ = aa, am
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	an = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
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
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 7160
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 27185
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, k+122245, b)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < R {
		goto f
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = S
	if S != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	T = m.G1
	Fn2452(m, T+7151, 65, T+2445)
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
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < P {
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	if Q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 7160
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27185
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, l+122245, b+32)
	a = m.M
	goto b
n:
	h = d + 2
	goto a
o:
	h = d + 3
	goto a
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ai = m.G22
	aj = m.G21
	if g == f {
		goto p
	}
	c = ai
q:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
r:
	if g == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < K {
		goto g
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	if L != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	if f == 0 {
		i = c
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		i = c
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		i = c
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = c
	goto d
j:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto s
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
t:
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	if ad == 0 {
		h = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto t
	}
	x = G
s:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = x
	e = b + 72 + x<<2
u:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if ae == 0 {
		h = d
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if af != 0 {
		goto v
	}
	h = d + 1
	goto a
k:
	u = 0
	ab = m.G1
	ac = Fn2566(m, l3, z, b+56, u, b+72, l2, j, ab+7160, u)
	a = m.M
	if ac < u {
		goto b
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto e
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = 0
	W = m.G1
	X = Fn2566(m, l3, z, b+56, r, b+72, l2, j, W+7160, r)
	a = m.M
	if X < r {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
v:
	ag = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ag == 0 {
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ah == 0 {
		goto o
	}
	I = d + 4
	if I != 2 {
		d = I
		e = e + 16
		goto u
	}
	goto e
p:
	c = aj
	goto q
}
func Fn2602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, b, y, V, j, z, p, A, q, B, r, W, X, s, C, t int32
	var D, k, Y, Z, aa, u, ab, ac, E, v, w, F, ad, G, H, x int32
	var c, d, ae, af, ag, ah, I, e, f, g, J, K, L, N, O, h int32
	var l, ai, aj, ak, n, P, Q, o, R, S, T, i int32
	var al int64
	_, _ = aa, ak
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	al = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	if l3 == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
		goto h
	}
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 71123
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 27185
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, k+122245, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < R {
		goto f
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = S
	if S != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	T = m.G1
	Fn2452(m, T+70706, 83, T+2445)
	a = m.M
	i = 0
e:
	m.G0 = b + 80
	return i
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 71123
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27185
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, l+122245, b+32)
	a = m.M
	goto c
n:
	h = c + 2
	goto a
o:
	h = c + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = Fn2603(m, e, f, 0)
	a = m.M
	if g != 0 {
		goto p
	}
	J = m.G1
	Fn2452(m, J+70706, 85, J+2445)
	a = m.M
p:
	if e == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto g
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if f == 0 {
		i = g
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		i = g
		goto e
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		i = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = g
	goto e
j:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto q
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
r:
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	if ad == 0 {
		h = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto r
	}
	x = G
q:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = x
	d = b + 72 + x<<2
s:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if ae == 0 {
		h = c
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if af != 0 {
		goto t
	}
	h = c + 1
	goto a
k:
	u = 0
	ab = m.G1
	ac = Fn2566(m, l3, z, b+56, u, b+72, l2, j, ab+71123, u)
	a = m.M
	if ac < u {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = 0
	W = m.G1
	X = Fn2566(m, l3, z, b+56, r, b+72, l2, j, W+71123, r)
	a = m.M
	if X < r {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
t:
	ag = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ag == 0 {
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ah == 0 {
		goto o
	}
	I = c + 4
	if I != 2 {
		c = I
		d = d + 16
		goto s
	}
	goto b
	goto b
}
func Fn2605(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, b, y, V, j, z, p, A, q, B, r, W, X, s, C, t int32
	var D, k, Y, Z, aa, u, ab, ac, E, v, w, F, ad, G, H, x int32
	var c, d, ae, af, ag, ah, I, e, f, g, J, K, L, N, O, h int32
	var l, ai, aj, ak, n, P, Q, o, R, S, T, i int32
	var al int64
	_, _ = aa, ak
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	al = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	if l3 == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
		goto h
	}
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 84767
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 27185
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, k+122245, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < R {
		goto f
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = S
	if S != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	T = m.G1
	Fn2452(m, T+84758, 87, T+2445)
	a = m.M
	i = 0
e:
	m.G0 = b + 80
	return i
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 84767
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27185
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, l+122245, b+32)
	a = m.M
	goto c
n:
	h = c + 2
	goto a
o:
	h = c + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = Fn2606(m, e, f, 0)
	a = m.M
	if g != 0 {
		goto p
	}
	J = m.G1
	Fn2452(m, J+84758, 89, J+2445)
	a = m.M
p:
	if e == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto g
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if f == 0 {
		i = g
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		i = g
		goto e
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		i = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = g
	goto e
j:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto q
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
r:
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	if ad == 0 {
		h = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto r
	}
	x = G
q:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = x
	d = b + 72 + x<<2
s:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if ae == 0 {
		h = c
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if af != 0 {
		goto t
	}
	h = c + 1
	goto a
k:
	u = 0
	ab = m.G1
	ac = Fn2566(m, l3, z, b+56, u, b+72, l2, j, ab+84767, u)
	a = m.M
	if ac < u {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = 0
	W = m.G1
	X = Fn2566(m, l3, z, b+56, r, b+72, l2, j, W+84767, r)
	a = m.M
	if X < r {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
t:
	ag = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ag == 0 {
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ah == 0 {
		goto o
	}
	I = c + 4
	if I != 2 {
		c = I
		d = d + 16
		goto s
	}
	goto b
	goto b
}
func Fn2607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, b, y, V, j, z, p, A, q, B, r, W, X, s, C, t int32
	var D, k, Y, Z, aa, u, ab, ac, E, v, w, F, ad, G, H, x int32
	var c, d, ae, af, ag, ah, I, e, f, g, J, K, L, N, O, h int32
	var l, ai, aj, ak, n, P, Q, o, R, S, T, i int32
	var al int64
	_, _ = aa, ak
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	al = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	if l3 == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
		goto h
	}
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 5605
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 27185
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, k+122245, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < R {
		goto f
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = S
	if S != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	T = m.G1
	Fn2452(m, T+5596, 91, T+2445)
	a = m.M
	i = 0
e:
	m.G0 = b + 80
	return i
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 5605
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27185
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, l+122245, b+32)
	a = m.M
	goto c
n:
	h = c + 2
	goto a
o:
	h = c + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = m.Env.PyNumber_FloorDivide(m, e, f)
	a = m.M
	if g != 0 {
		goto p
	}
	J = m.G1
	Fn2452(m, J+5596, 93, J+2445)
	a = m.M
p:
	if e == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto g
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if f == 0 {
		i = g
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		i = g
		goto e
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		i = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = g
	goto e
j:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto q
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
r:
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	if ad == 0 {
		h = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto r
	}
	x = G
q:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = x
	d = b + 72 + x<<2
s:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if ae == 0 {
		h = c
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if af != 0 {
		goto t
	}
	h = c + 1
	goto a
k:
	u = 0
	ab = m.G1
	ac = Fn2566(m, l3, z, b+56, u, b+72, l2, j, ab+5605, u)
	a = m.M
	if ac < u {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = 0
	W = m.G1
	X = Fn2566(m, l3, z, b+56, r, b+72, l2, j, W+5605, r)
	a = m.M
	if X < r {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
t:
	ag = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ag == 0 {
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ah == 0 {
		goto o
	}
	I = c + 4
	if I != 2 {
		c = I
		d = d + 16
		goto s
	}
	goto b
	goto b
}
func Fn2610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, b, y, V, j, z, p, A, q, B, r, W, X, s, C, t int32
	var D, k, Y, Z, aa, u, ab, ac, E, v, w, F, ad, G, H, x int32
	var c, d, ae, af, ag, ah, I, e, f, g, J, K, L, N, O, h int32
	var l, ai, aj, ak, n, P, Q, o, R, S, T, i int32
	var al int64
	_, _ = aa, ak
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	al = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	if l3 == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
		goto h
	}
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 10497
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 27185
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, k+122245, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < R {
		goto f
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = S
	if S != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	T = m.G1
	Fn2452(m, T+10488, 104, T+2445)
	a = m.M
	i = 0
e:
	m.G0 = b + 80
	return i
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 10497
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27185
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, l+122245, b+32)
	a = m.M
	goto c
n:
	h = c + 2
	goto a
o:
	h = c + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = m.Env.PyNumber_Lshift(m, e, f)
	a = m.M
	if g != 0 {
		goto p
	}
	J = m.G1
	Fn2452(m, J+10488, 106, J+2445)
	a = m.M
p:
	if e == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto g
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if f == 0 {
		i = g
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		i = g
		goto e
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		i = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = g
	goto e
j:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto q
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
r:
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	if ad == 0 {
		h = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto r
	}
	x = G
q:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = x
	d = b + 72 + x<<2
s:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if ae == 0 {
		h = c
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if af != 0 {
		goto t
	}
	h = c + 1
	goto a
k:
	u = 0
	ab = m.G1
	ac = Fn2566(m, l3, z, b+56, u, b+72, l2, j, ab+10497, u)
	a = m.M
	if ac < u {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = 0
	W = m.G1
	X = Fn2566(m, l3, z, b+56, r, b+72, l2, j, W+10497, r)
	a = m.M
	if X < r {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
t:
	ag = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ag == 0 {
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ah == 0 {
		goto o
	}
	I = c + 4
	if I != 2 {
		c = I
		d = d + 16
		goto s
	}
	goto b
	goto b
}
func Fn2611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, b, y, V, j, z, p, A, q, B, r, W, X, s, C, t int32
	var D, k, Y, Z, aa, u, ab, ac, E, v, w, F, ad, G, H, x int32
	var c, d, ae, af, ag, ah, I, e, f, g, J, K, L, N, O, h int32
	var l, ai, aj, ak, n, P, Q, o, R, S, T, i int32
	var al int64
	_, _ = aa, ak
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	al = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	if l3 == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
		goto h
	}
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 67760
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 27185
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, k+122245, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < R {
		goto f
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = S
	if S != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	T = m.G1
	Fn2452(m, T+67751, 108, T+2445)
	a = m.M
	i = 0
e:
	m.G0 = b + 80
	return i
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 67760
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27185
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, l+122245, b+32)
	a = m.M
	goto c
n:
	h = c + 2
	goto a
o:
	h = c + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = m.Env.PyNumber_Remainder(m, e, f)
	a = m.M
	if g != 0 {
		goto p
	}
	J = m.G1
	Fn2452(m, J+67751, 110, J+2445)
	a = m.M
p:
	if e == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto g
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if f == 0 {
		i = g
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		i = g
		goto e
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		i = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = g
	goto e
j:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto q
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
r:
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	if ad == 0 {
		h = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto r
	}
	x = G
q:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = x
	d = b + 72 + x<<2
s:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if ae == 0 {
		h = c
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if af != 0 {
		goto t
	}
	h = c + 1
	goto a
k:
	u = 0
	ab = m.G1
	ac = Fn2566(m, l3, z, b+56, u, b+72, l2, j, ab+67760, u)
	a = m.M
	if ac < u {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = 0
	W = m.G1
	X = Fn2566(m, l3, z, b+56, r, b+72, l2, j, W+67760, r)
	a = m.M
	if X < r {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
t:
	ag = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ag == 0 {
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ah == 0 {
		goto o
	}
	I = c + 4
	if I != 2 {
		c = I
		d = d + 16
		goto s
	}
	goto b
	goto b
}
func Fn2612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, b, y, V, j, z, p, A, q, B, r, W, X, s, C, t int32
	var D, k, Y, Z, aa, u, ab, ac, E, v, w, F, ad, G, H, x int32
	var c, d, ae, af, ag, ah, I, e, f, g, J, K, L, N, O, h int32
	var l, ai, aj, ak, n, P, Q, o, R, S, T, i int32
	var al int64
	_, _ = aa, ak
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	al = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	if l3 == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
		goto h
	}
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 50626
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 27185
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, k+122245, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < R {
		goto f
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = S
	if S != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	T = m.G1
	Fn2452(m, T+50617, 112, T+2445)
	a = m.M
	i = 0
e:
	m.G0 = b + 80
	return i
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 50626
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27185
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, l+122245, b+32)
	a = m.M
	goto c
n:
	h = c + 2
	goto a
o:
	h = c + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = Fn2613(m, e, f, 0)
	a = m.M
	if g != 0 {
		goto p
	}
	J = m.G1
	Fn2452(m, J+50617, 114, J+2445)
	a = m.M
p:
	if e == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto g
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if f == 0 {
		i = g
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		i = g
		goto e
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		i = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = g
	goto e
j:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto q
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
r:
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	if ad == 0 {
		h = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto r
	}
	x = G
q:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = x
	d = b + 72 + x<<2
s:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if ae == 0 {
		h = c
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if af != 0 {
		goto t
	}
	h = c + 1
	goto a
k:
	u = 0
	ab = m.G1
	ac = Fn2566(m, l3, z, b+56, u, b+72, l2, j, ab+50626, u)
	a = m.M
	if ac < u {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = 0
	W = m.G1
	X = Fn2566(m, l3, z, b+56, r, b+72, l2, j, W+50626, r)
	a = m.M
	if X < r {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
t:
	ag = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ag == 0 {
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ah == 0 {
		goto o
	}
	I = c + 4
	if I != 2 {
		c = I
		d = d + 16
		goto s
	}
	goto b
	goto b
}
func Fn2614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, b, y, V, j, z, p, A, q, B, r, W, X, s, C, t int32
	var D, k, Y, Z, aa, u, ab, ac, E, v, w, F, ad, G, H, x int32
	var c, d, ae, af, ag, ah, I, e, f, g, J, K, L, N, O, h int32
	var l, ai, aj, ak, n, P, Q, o, R, S, T, i int32
	var al int64
	_, _ = aa, ak
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	al = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	if l3 == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
		goto h
	}
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 50596
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 27185
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, k+122245, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < R {
		goto f
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = S
	if S != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	T = m.G1
	Fn2452(m, T+50587, 116, T+2445)
	a = m.M
	i = 0
e:
	m.G0 = b + 80
	return i
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 50596
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27185
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, l+122245, b+32)
	a = m.M
	goto c
n:
	h = c + 2
	goto a
o:
	h = c + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = m.Env.PyNumber_MatrixMultiply(m, e, f)
	a = m.M
	if g != 0 {
		goto p
	}
	J = m.G1
	Fn2452(m, J+50587, 118, J+2445)
	a = m.M
p:
	if e == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto g
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if f == 0 {
		i = g
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		i = g
		goto e
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		i = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = g
	goto e
j:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto q
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
r:
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	if ad == 0 {
		h = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto r
	}
	x = G
q:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = x
	d = b + 72 + x<<2
s:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if ae == 0 {
		h = c
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if af != 0 {
		goto t
	}
	h = c + 1
	goto a
k:
	u = 0
	ab = m.G1
	ac = Fn2566(m, l3, z, b+56, u, b+72, l2, j, ab+50596, u)
	a = m.M
	if ac < u {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = 0
	W = m.G1
	X = Fn2566(m, l3, z, b+56, r, b+72, l2, j, W+50596, r)
	a = m.M
	if X < r {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
t:
	ag = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ag == 0 {
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ah == 0 {
		goto o
	}
	I = c + 4
	if I != 2 {
		c = I
		d = d + 16
		goto s
	}
	goto b
	goto b
}
func Fn2616(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, b, y, V, j, z, p, A, q, B, r, W, X, s, C, t int32
	var D, k, Y, Z, aa, u, ab, ac, E, v, w, F, ad, G, H, x int32
	var c, d, ae, af, ag, ah, I, e, f, g, J, K, L, N, O, h int32
	var l, ai, aj, ak, n, P, Q, o, R, S, T, i int32
	var al int64
	_, _ = aa, ak
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	al = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	if l3 == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
		goto h
	}
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 84743
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 27185
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, k+122245, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < R {
		goto f
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = S
	if S != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	T = m.G1
	Fn2452(m, T+84734, 124, T+2445)
	a = m.M
	i = 0
e:
	m.G0 = b + 80
	return i
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 84743
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27185
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, l+122245, b+32)
	a = m.M
	goto c
n:
	h = c + 2
	goto a
o:
	h = c + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = Fn2617(m, e, f, 0)
	a = m.M
	if g != 0 {
		goto p
	}
	J = m.G1
	Fn2452(m, J+84734, 126, J+2445)
	a = m.M
p:
	if e == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto g
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if f == 0 {
		i = g
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		i = g
		goto e
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		i = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = g
	goto e
j:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto q
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
r:
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	if ad == 0 {
		h = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto r
	}
	x = G
q:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = x
	d = b + 72 + x<<2
s:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if ae == 0 {
		h = c
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if af != 0 {
		goto t
	}
	h = c + 1
	goto a
k:
	u = 0
	ab = m.G1
	ac = Fn2566(m, l3, z, b+56, u, b+72, l2, j, ab+84743, u)
	a = m.M
	if ac < u {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = 0
	W = m.G1
	X = Fn2566(m, l3, z, b+56, r, b+72, l2, j, W+84743, r)
	a = m.M
	if X < r {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
t:
	ag = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ag == 0 {
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ah == 0 {
		goto o
	}
	I = c + 4
	if I != 2 {
		c = I
		d = d + 16
		goto s
	}
	goto b
	goto b
}
func Fn2619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, b, y, V, j, z, p, A, q, B, r, W, X, s, C, t int32
	var D, k, Y, Z, aa, u, ab, ac, E, v, w, F, ad, G, H, x int32
	var c, d, ae, af, ag, ah, I, e, f, ai, g, J, K, L, N, O int32
	var h, l, aj, ak, al, n, P, Q, o, R, S, T, i int32
	var am int64
	_, _ = aa, al
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	am = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
	if l3 == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
		goto h
	}
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 5486
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 27185
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, k+122245, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < R {
		goto f
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = S
	if S != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	T = m.G1
	Fn2452(m, T+5477, 132, T+2445)
	a = m.M
	i = 0
e:
	m.G0 = b + 80
	return i
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 5486
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27185
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, l+122245, b+32)
	a = m.M
	goto c
n:
	h = c + 2
	goto a
o:
	h = c + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ai = m.G5
	g = m.Env.PyNumber_Power(m, e, f, ai)
	a = m.M
	if g != 0 {
		goto p
	}
	J = m.G1
	Fn2452(m, J+5477, 134, J+2445)
	a = m.M
p:
	if e == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto g
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if f == 0 {
		i = g
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		i = g
		goto e
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		i = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = g
	goto e
j:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto q
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
r:
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	if ad == 0 {
		h = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto r
	}
	x = G
q:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = x
	d = b + 72 + x<<2
s:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if ae == 0 {
		h = c
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if af != 0 {
		goto t
	}
	h = c + 1
	goto a
k:
	u = 0
	ab = m.G1
	ac = Fn2566(m, l3, z, b+56, u, b+72, l2, j, ab+5486, u)
	a = m.M
	if ac < u {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = 0
	W = m.G1
	X = Fn2566(m, l3, z, b+56, r, b+72, l2, j, W+5486, r)
	a = m.M
	if X < r {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
t:
	ag = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ag == 0 {
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ah == 0 {
		goto o
	}
	I = c + 4
	if I != 2 {
		c = I
		d = d + 16
		goto s
	}
	goto b
	goto b
}
func Fn2620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, b, y, V, j, z, p, A, q, B, r, W, X, s, C, t int32
	var D, k, Y, Z, aa, u, ab, ac, E, v, w, F, ad, G, H, x int32
	var c, d, ae, af, ag, ah, I, e, f, g, J, K, L, N, O, h int32
	var l, ai, aj, ak, n, P, Q, o, R, S, T, i int32
	var al int64
	_, _ = aa, ak
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	al = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	if l3 == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
		goto h
	}
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 10464
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 27185
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, k+122245, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < R {
		goto f
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = S
	if S != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	T = m.G1
	Fn2452(m, T+10455, 136, T+2445)
	a = m.M
	i = 0
e:
	m.G0 = b + 80
	return i
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 10464
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27185
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, l+122245, b+32)
	a = m.M
	goto c
n:
	h = c + 2
	goto a
o:
	h = c + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = m.Env.PyNumber_Rshift(m, e, f)
	a = m.M
	if g != 0 {
		goto p
	}
	J = m.G1
	Fn2452(m, J+10455, 138, J+2445)
	a = m.M
p:
	if e == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto g
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if f == 0 {
		i = g
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		i = g
		goto e
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		i = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = g
	goto e
j:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto q
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
r:
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	if ad == 0 {
		h = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto r
	}
	x = G
q:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = x
	d = b + 72 + x<<2
s:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if ae == 0 {
		h = c
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if af != 0 {
		goto t
	}
	h = c + 1
	goto a
k:
	u = 0
	ab = m.G1
	ac = Fn2566(m, l3, z, b+56, u, b+72, l2, j, ab+10464, u)
	a = m.M
	if ac < u {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = 0
	W = m.G1
	X = Fn2566(m, l3, z, b+56, r, b+72, l2, j, W+10464, r)
	a = m.M
	if X < r {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
t:
	ag = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ag == 0 {
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ah == 0 {
		goto o
	}
	I = c + 4
	if I != 2 {
		c = I
		d = d + 16
		goto s
	}
	goto b
	goto b
}
func Fn2621(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, b, y, V, j, z, p, A, q, B, r, W, X, s, C, t int32
	var D, k, Y, Z, aa, u, ab, ac, E, v, w, F, ad, G, H, x int32
	var c, d, ae, af, ag, ah, I, e, f, g, J, K, L, N, O, h int32
	var l, ai, aj, ak, n, P, Q, o, R, S, T, i int32
	var al int64
	_, _ = aa, ak
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	al = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	if l3 == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
		goto h
	}
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 72691
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 27185
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, k+122245, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < R {
		goto f
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = S
	if S != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	T = m.G1
	Fn2452(m, T+72682, 140, T+2445)
	a = m.M
	i = 0
e:
	m.G0 = b + 80
	return i
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 72691
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27185
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, l+122245, b+32)
	a = m.M
	goto c
n:
	h = c + 2
	goto a
o:
	h = c + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = Fn2622(m, e, f, 0)
	a = m.M
	if g != 0 {
		goto p
	}
	J = m.G1
	Fn2452(m, J+72682, 142, J+2445)
	a = m.M
p:
	if e == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto g
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if f == 0 {
		i = g
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		i = g
		goto e
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		i = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = g
	goto e
j:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto q
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
r:
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	if ad == 0 {
		h = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto r
	}
	x = G
q:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = x
	d = b + 72 + x<<2
s:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if ae == 0 {
		h = c
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if af != 0 {
		goto t
	}
	h = c + 1
	goto a
k:
	u = 0
	ab = m.G1
	ac = Fn2566(m, l3, z, b+56, u, b+72, l2, j, ab+72691, u)
	a = m.M
	if ac < u {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = 0
	W = m.G1
	X = Fn2566(m, l3, z, b+56, r, b+72, l2, j, W+72691, r)
	a = m.M
	if X < r {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
t:
	ag = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ag == 0 {
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ah == 0 {
		goto o
	}
	I = c + 4
	if I != 2 {
		c = I
		d = d + 16
		goto s
	}
	goto b
	goto b
}
func Fn2623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, b, y, V, j, z, p, A, q, B, r, W, X, s, C, t int32
	var D, k, Y, Z, aa, u, ab, ac, E, v, w, F, ad, G, H, x int32
	var c, d, ae, af, ag, ah, I, e, f, g, J, K, L, N, O, h int32
	var l, ai, aj, ak, n, P, Q, o, R, S, T, i int32
	var al int64
	_, _ = aa, ak
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	al = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	if l3 == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
		goto h
	}
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 5641
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 27185
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, k+122245, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < R {
		goto f
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = S
	if S != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	T = m.G1
	Fn2452(m, T+5632, 144, T+2445)
	a = m.M
	i = 0
e:
	m.G0 = b + 80
	return i
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 5641
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27185
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, l+122245, b+32)
	a = m.M
	goto c
n:
	h = c + 2
	goto a
o:
	h = c + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = m.Env.PyNumber_TrueDivide(m, e, f)
	a = m.M
	if g != 0 {
		goto p
	}
	J = m.G1
	Fn2452(m, J+5632, 146, J+2445)
	a = m.M
p:
	if e == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto g
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if f == 0 {
		i = g
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		i = g
		goto e
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		i = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = g
	goto e
j:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto q
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
r:
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	if ad == 0 {
		h = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto r
	}
	x = G
q:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = x
	d = b + 72 + x<<2
s:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if ae == 0 {
		h = c
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if af != 0 {
		goto t
	}
	h = c + 1
	goto a
k:
	u = 0
	ab = m.G1
	ac = Fn2566(m, l3, z, b+56, u, b+72, l2, j, ab+5641, u)
	a = m.M
	if ac < u {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = 0
	W = m.G1
	X = Fn2566(m, l3, z, b+56, r, b+72, l2, j, W+5641, r)
	a = m.M
	if X < r {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
t:
	ag = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ag == 0 {
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ah == 0 {
		goto o
	}
	I = c + 4
	if I != 2 {
		c = I
		d = d + 16
		goto s
	}
	goto b
	goto b
}
func Fn2624(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, b, y, V, j, z, p, A, q, B, r, W, X, s, C, t int32
	var D, k, Y, Z, aa, u, ab, ac, E, v, w, F, ad, G, H, x int32
	var c, d, ae, af, ag, ah, I, e, f, g, J, K, L, N, O, h int32
	var l, ai, aj, ak, n, P, Q, o, R, S, T, i int32
	var al int64
	_, _ = aa, ak
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	al = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	if l3 == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
		goto h
	}
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 35663
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 27185
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, k+122245, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < R {
		goto f
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = S
	if S != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	T = m.G1
	Fn2452(m, T+35654, 148, T+2445)
	a = m.M
	i = 0
e:
	m.G0 = b + 80
	return i
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 35663
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27185
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, l+122245, b+32)
	a = m.M
	goto c
n:
	h = c + 2
	goto a
o:
	h = c + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = Fn2625(m, e, f, 0)
	a = m.M
	if g != 0 {
		goto p
	}
	J = m.G1
	Fn2452(m, J+35654, 150, J+2445)
	a = m.M
p:
	if e == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto g
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if f == 0 {
		i = g
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		i = g
		goto e
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		i = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = g
	goto e
j:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto q
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
r:
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	if ad == 0 {
		h = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto r
	}
	x = G
q:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = x
	d = b + 72 + x<<2
s:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if ae == 0 {
		h = c
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if af != 0 {
		goto t
	}
	h = c + 1
	goto a
k:
	u = 0
	ab = m.G1
	ac = Fn2566(m, l3, z, b+56, u, b+72, l2, j, ab+35663, u)
	a = m.M
	if ac < u {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = 0
	W = m.G1
	X = Fn2566(m, l3, z, b+56, r, b+72, l2, j, W+35663, r)
	a = m.M
	if X < r {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
t:
	ag = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ag == 0 {
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ah == 0 {
		goto o
	}
	I = c + 4
	if I != 2 {
		c = I
		d = d + 16
		goto s
	}
	goto b
	goto b
}
func Fn2915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, V, b, W, o, p, w, q, X, Y, d, j, Z, aa, ab, k int32
	var x, r, y, ac, s, ad, f, z, l, ae, af, ag, A, B, C, ah int32
	var ai, aj, D, c, ak, al, t, u, E, F, G, H, e, g, I, J int32
	var K, L, N, O, P, Q, R, h, n, S, T, U, i int32
	var am int64
	_, _ = ab, ag
	v = 0
	V = m.G0
	b = V - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	W = m.G1
	am = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
	if l3 == v {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto a
	}
	if o == 0 {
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 14539
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 122704
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, l+122245, b)
	a = m.M
a:
	U = m.G1
	Fn2709(m, U+14486, 394, U+4148)
	a = m.M
	i = 0
b:
	m.G0 = b + 64
	return i
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if n == 0 {
		i = h
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		i = h
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = T
	if T != 0 {
		i = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	i = h
	goto b
c:
	R = m.G1
	Fn2709(m, R+14486, 399, R+4148)
	a = m.M
	h = 0
	goto i
d:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = m.G27
	if ak == al {
		goto n
	}
	e = 0
	g = c
	I = b + 60
	J = -2147483647
o:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	K = 0
	L = Fn2720(m, g, I, J, K)
	a = m.M
	if e == K {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		goto e
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto j
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if L != 0 {
		h = L
		goto i
	}
	goto c
p:
	C = m.Env.PyErr_Occurred(m)
	a = m.M
	if C == 0 {
		goto q
	}
	ah = m.G13
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_GivenExceptionMatches(m, C, ai)
	a = m.M
	if aj == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
q:
	D = Fn2728(m, s)
	a = m.M
	if D == 0 {
		goto c
	}
	c = D
	goto d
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
f:
	y = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[12])))
	s = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[13])))
	ad = *(*int32)(unsafe.Add(a, uint32(s)+12))
	f = m.Env.X_PyDict_GetItem_KnownHash(m, ac, s, ad)
	a = m.M
	if f == 0 {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = z + 1
	c = f
	goto d
g:
	if l2 != 1 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = x + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	r = k
	goto f
h:
	q = 0
	X = m.G1
	Y = Fn2835(m, l3, l1+l2<<2, b+56, q, b+52, l2, o, X+14539, q)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Y < q {
		goto r
	}
	if l2 != 0 {
		r = d
		goto f
	}
	if d != 0 {
		r = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 14539
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 122704
	Z = m.G10
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, j+122245, b+32)
	a = m.M
	goto a
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < w {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = w + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	goto h
n:
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
u:
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
v:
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
	e = u
	g = t
	I = b + 56
	J = 2
	goto o
}
func Fn2965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, R, b, S, o, p, u, q, T, U, f, j, V, W, X, k int32
	var v, e, w, Y, r, Z, g, x, l, aa, ab, ac, y, z, A, ad int32
	var ae, af, B, d, ag, C, ah, D, ai, aj, c, n, E, F, ak, al int32
	var G, H, s, I, J, K, L, N, h, O, P, Q, i int32
	var am int64
	_, _ = X, ac
	t = 0
	R = m.G0
	b = R - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	S = m.G1
	am = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
	if l3 == t {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto a
	}
	if o == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 7180
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 122704
	aa = m.G10
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, l+122245, b)
	a = m.M
a:
	Q = m.G1
	Fn2709(m, Q+7167, 896, Q+4148)
	a = m.M
	i = 0
c:
	m.G0 = b + 64
	return i
i:
	if e == 0 {
		i = h
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		i = h
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		i = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = h
	goto c
b:
	N = m.G1
	Fn2709(m, N+7167, 900, N+4148)
	a = m.M
	h = 0
	goto i
e:
	ag = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[15])))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	D = *(*int32)(unsafe.Add(a, uint32(ah)+72))
	if D == 0 {
		goto m
	}
	ai = m.T0[D].(func(*base.Module, int32, int32) int32)(m, d, C)
	a = m.M
	c = ai
n:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto o
	}
	if 1073741823 < n {
		goto j
	}
	E = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	G = m.Env.PyObject_VectorcallMethod(m, al, b+56, int32(-2147483646), int32(0))
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto f
	}
	s = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		J = s
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto f
	}
	J = I
q:
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	if G == 0 {
		goto b
	}
	h = G
	goto i
r:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto s
	}
	ad = m.G13
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_GivenExceptionMatches(m, A, ae)
	a = m.M
	if af == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
s:
	B = Fn2728(m, r)
	a = m.M
	if B == 0 {
		goto b
	}
	d = B
	goto e
t:
	if f == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
d:
	w = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[12])))
	r = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[14])))
	Z = *(*int32)(unsafe.Add(a, uint32(r)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, Y, r, Z)
	a = m.M
	if g == 0 {
		goto r
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x {
		d = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = x + 1
	d = g
	goto e
g:
	if l2 != 1 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < v {
		e = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = v + 1
	e = k
	goto d
h:
	q = 0
	T = m.G1
	U = Fn2835(m, l3, l1+l2<<2, b+56, q, b+52, l2, o, T+7180, q)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if U < q {
		goto t
	}
	if l2 != 0 {
		e = f
		goto d
	}
	if f != 0 {
		e = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 7180
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 122704
	V = m.G10
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, j+122245, b+32)
	a = m.M
	goto a
k:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < u {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = u + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	goto h
m:
	aj = m.Env.PyObject_GetAttr(m, d, C)
	a = m.M
	c = aj
	goto n
o:
	if 1073741823 < n {
		goto b
	}
	L = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
}
func Fn2966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, R, b, S, o, p, u, q, T, U, f, j, V, W, X, k int32
	var v, e, w, Y, r, Z, g, x, l, aa, ab, ac, y, z, A, ad int32
	var ae, af, B, d, ag, C, ah, D, ai, aj, c, n, E, F, ak, al int32
	var G, H, s, I, J, K, L, N, h, O, P, Q, i int32
	var am int64
	_, _ = X, ac
	t = 0
	R = m.G0
	b = R - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	S = m.G1
	am = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
	if l3 == t {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto a
	}
	if o == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 52171
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 122704
	aa = m.G10
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, l+122245, b)
	a = m.M
a:
	Q = m.G1
	Fn2709(m, Q+52158, 902, Q+4148)
	a = m.M
	i = 0
c:
	m.G0 = b + 64
	return i
i:
	if e == 0 {
		i = h
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		i = h
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		i = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = h
	goto c
b:
	N = m.G1
	Fn2709(m, N+52158, 906, N+4148)
	a = m.M
	h = 0
	goto i
e:
	ag = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[15])))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	D = *(*int32)(unsafe.Add(a, uint32(ah)+72))
	if D == 0 {
		goto m
	}
	ai = m.T0[D].(func(*base.Module, int32, int32) int32)(m, d, C)
	a = m.M
	c = ai
n:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto o
	}
	if 1073741823 < n {
		goto j
	}
	E = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	G = m.Env.PyObject_VectorcallMethod(m, al, b+56, int32(-2147483646), int32(0))
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto f
	}
	s = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		J = s
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto f
	}
	J = I
q:
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	if G == 0 {
		goto b
	}
	h = G
	goto i
r:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto s
	}
	ad = m.G13
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_GivenExceptionMatches(m, A, ae)
	a = m.M
	if af == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
s:
	B = Fn2728(m, r)
	a = m.M
	if B == 0 {
		goto b
	}
	d = B
	goto e
t:
	if f == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
d:
	w = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[12])))
	r = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[14])))
	Z = *(*int32)(unsafe.Add(a, uint32(r)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, Y, r, Z)
	a = m.M
	if g == 0 {
		goto r
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x {
		d = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = x + 1
	d = g
	goto e
g:
	if l2 != 1 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < v {
		e = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = v + 1
	e = k
	goto d
h:
	q = 0
	T = m.G1
	U = Fn2835(m, l3, l1+l2<<2, b+56, q, b+52, l2, o, T+52171, q)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if U < q {
		goto t
	}
	if l2 != 0 {
		e = f
		goto d
	}
	if f != 0 {
		e = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 52171
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 122704
	V = m.G10
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, j+122245, b+32)
	a = m.M
	goto a
k:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < u {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = u + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	goto h
m:
	aj = m.Env.PyObject_GetAttr(m, d, C)
	a = m.M
	c = aj
	goto n
o:
	if 1073741823 < n {
		goto b
	}
	L = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
}
func Fn2967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, R, b, S, o, p, u, q, T, U, f, j, V, W, X, k int32
	var v, e, w, Y, r, Z, g, x, l, aa, ab, ac, y, z, A, ad int32
	var ae, af, B, d, ag, C, ah, D, ai, aj, c, n, E, F, ak, al int32
	var G, H, s, I, J, K, L, N, h, O, P, Q, i int32
	var am int64
	_, _ = X, ac
	t = 0
	R = m.G0
	b = R - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	S = m.G1
	am = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
	if l3 == t {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto a
	}
	if o == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 47477
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 122704
	aa = m.G10
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, l+122245, b)
	a = m.M
a:
	Q = m.G1
	Fn2709(m, Q+47464, 908, Q+4148)
	a = m.M
	i = 0
c:
	m.G0 = b + 64
	return i
i:
	if e == 0 {
		i = h
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		i = h
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		i = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = h
	goto c
b:
	N = m.G1
	Fn2709(m, N+47464, 912, N+4148)
	a = m.M
	h = 0
	goto i
e:
	ag = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[15])))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	D = *(*int32)(unsafe.Add(a, uint32(ah)+72))
	if D == 0 {
		goto m
	}
	ai = m.T0[D].(func(*base.Module, int32, int32) int32)(m, d, C)
	a = m.M
	c = ai
n:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto o
	}
	if 1073741823 < n {
		goto j
	}
	E = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	G = m.Env.PyObject_VectorcallMethod(m, al, b+56, int32(-2147483646), int32(0))
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto f
	}
	s = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		J = s
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto f
	}
	J = I
q:
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	if G == 0 {
		goto b
	}
	h = G
	goto i
r:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto s
	}
	ad = m.G13
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_GivenExceptionMatches(m, A, ae)
	a = m.M
	if af == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
s:
	B = Fn2728(m, r)
	a = m.M
	if B == 0 {
		goto b
	}
	d = B
	goto e
t:
	if f == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
d:
	w = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[12])))
	r = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[14])))
	Z = *(*int32)(unsafe.Add(a, uint32(r)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, Y, r, Z)
	a = m.M
	if g == 0 {
		goto r
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x {
		d = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = x + 1
	d = g
	goto e
g:
	if l2 != 1 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < v {
		e = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = v + 1
	e = k
	goto d
h:
	q = 0
	T = m.G1
	U = Fn2835(m, l3, l1+l2<<2, b+56, q, b+52, l2, o, T+47477, q)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if U < q {
		goto t
	}
	if l2 != 0 {
		e = f
		goto d
	}
	if f != 0 {
		e = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 47477
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 122704
	V = m.G10
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, j+122245, b+32)
	a = m.M
	goto a
k:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < u {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = u + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	goto h
m:
	aj = m.Env.PyObject_GetAttr(m, d, C)
	a = m.M
	c = aj
	goto n
o:
	if 1073741823 < n {
		goto b
	}
	L = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
}
func Fn3140(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, b, w, S, i, x, p, y, q, z, T, U, r, A, s, B int32
	var j, V, W, X, Y, Z, C, t, u, D, aa, E, F, v, c, d int32
	var ab, ac, ad, ae, G, e, f, k, H, I, J, K, g, l, af, ag int32
	var ah, n, L, N, o, O, P, Q, h int32
	var ai int64
	_, _ = X, ah
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ai = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	if l3 == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto c
	}
	if i == 0 {
		goto h
	}
	x = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 52621
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 27185
	V = m.G10
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, j+122245, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	Q = m.G1
	Fn3041(m, Q+52609, 113, Q+1693)
	a = m.M
	h = 0
e:
	m.G0 = b + 80
	return h
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 52621
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27185
	af = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, l+122245, b+32)
	a = m.M
	goto c
n:
	g = c + 2
	goto a
o:
	g = c + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	k = Fn3141(m, e, f)
	a = m.M
	if e == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto g
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if f == 0 {
		h = k
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		h = k
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		h = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = k
	goto e
j:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto p
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
q:
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	if aa == 0 {
		g = t
		goto a
	}
	E = t + 1
	F = D + -1
	if F != 0 {
		t = E
		u = u + 4
		D = F
		goto q
	}
	v = E
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = v
	d = b + 72 + v<<2
r:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if ab == 0 {
		g = c
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ac != 0 {
		goto s
	}
	g = c + 1
	goto a
k:
	Y = m.G1
	Z = Fn3122(m, l3, x, b+56, b+72, l2, i, Y+52621)
	a = m.M
	if Z < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	T = m.G1
	U = Fn3122(m, l3, x, b+56, b+72, l2, i, T+52621)
	a = m.M
	if U < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
s:
	ad = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ad == 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ae == 0 {
		goto o
	}
	G = c + 4
	if G != 2 {
		c = G
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn3289(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, Q, b, R, l, n, t, o, S, T, e, g, U, V, W, h int32
	var u, d, X, v, Y, w, Z, i, aa, ab, ac, x, y, ad, c, p int32
	var z, q, ae, af, f, A, ag, ah, B, C, D, E, F, G, H, r int32
	var I, J, K, L, j, N, O, P, k int32
	var ai int64
	_, _ = W, ac
	s = 0
	Q = m.G0
	b = Q - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	R = m.G1
	ai = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	if l3 == s {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 14056
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 122704
	aa = m.G10
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, i+122245, b)
	a = m.M
a:
	P = m.G1
	Fn3186(m, P+14029, 68, P+2222)
	a = m.M
	k = 0
d:
	m.G0 = b + 64
	return k
g:
	if c == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		q = p
		goto m
	}
	z = p + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	q = z
m:
	ae = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	af = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[23])))
	if f == 0 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = A + 1
o:
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[24])))
	B = m.Env.PyObject_VectorcallMethod(m, ah, b+56, int32(-2147483647), f)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		goto h
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto i
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto j
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if B == 0 {
		goto b
	}
	j = B
p:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		k = j
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		k = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = j
	goto d
q:
	ad = m.Env.PyObject_GetAttr(m, d, v)
	a = m.M
	c = ad
	goto g
r:
	if e == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
c:
	X = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[22])))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(Y)+72))
	if w == 0 {
		goto q
	}
	Z = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, v)
	a = m.M
	c = Z
	goto g
e:
	if l2 != 1 {
		goto l
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < u {
		d = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = u + 1
	d = h
	goto c
f:
	o = 0
	S = m.G1
	T = Fn3269(m, l3, l1+l2<<2, b+56, o, b+52, l2, l, S+14056, o)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if T < o {
		goto r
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
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 14056
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 122704
	U = m.G10
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, g+122245, b+32)
	a = m.M
	goto a
k:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < t {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = t + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	goto f
b:
	L = m.G1
	Fn3186(m, L+14029, 70, L+2222)
	a = m.M
	j = 0
	goto p
n:
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		J = r
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto b
	}
	J = I
t:
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
}
func Fn3348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, b, x, U, f, y, n, z, o, A, p, V, W, q, B, r int32
	var C, g, X, Y, Z, s, aa, ab, D, t, u, E, ac, F, G, v int32
	var c, d, ad, ae, af, ag, H, ah, ai, w, I, h, J, K, i, L int32
	var N, e, j, aj, ak, al, k, O, P, l, Q, R, S int32
	var am int64
	_, _ = Z, al
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	am = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
	if l3 == 0 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f < 0 {
		goto c
	}
	if f == 0 {
		goto h
	}
	y = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 98231
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27185
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, g+122245, b)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		goto f
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	S = m.G1
	Fn3186(m, S+98203, 423, S+2222)
	a = m.M
e:
	m.G0 = b + 80
	return 0
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	if P != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 98231
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 27185
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, j+122245, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ah = m.G48
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	w = 0
	Fn3219(m, ai, w, w)
	a = m.M
	I = m.G1
	Fn3186(m, I+98203, 429, I+2222)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if h == w {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if i == 0 {
		goto e
	}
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
	goto e
j:
	D = (2 - l2) & 3
	if D == 0 {
		v = l2
		goto p
	}
	t = l2
	u = b + 72 + l2<<2
	E = D
q:
	ac = *(*int32)(unsafe.Add(a, uint32(u)))
	if ac == 0 {
		e = t
		goto a
	}
	F = t + 1
	G = E + -1
	if G != 0 {
		t = F
		u = u + 4
		E = G
		goto q
	}
	v = F
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = v
	d = b + 72 + v<<2
r:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad == 0 {
		e = c
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ae != 0 {
		goto s
	}
	e = c + 1
	goto a
k:
	s = 0
	aa = m.G1
	ab = Fn3269(m, l3, y, b+56, s, b+72, l2, f, aa+98231, s)
	a = m.M
	if ab < s {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto b
i:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	p = 0
	V = m.G1
	W = Fn3269(m, l3, y, b+56, p, b+72, l2, f, V+98231, p)
	a = m.M
	if W < p {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < z {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = z + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto i
s:
	af = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if af == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ag == 0 {
		goto o
	}
	H = c + 4
	if H != 2 {
		c = H
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn3496(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, c, h, J, d, K, L, N, i, O, j, k, P, Q, R, S int32
	var l, n, T, o, p, U, q, V, r, W, s, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, e, ah, t, u, ai, v, w, aj, ak, al, x int32
	var am, y, z, an, ao, A, ap, aq, B, C, ar, D, as, E, at, F int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, b int32
	var aF, aG, G, f, aH, H, g, aI float64
	_, _ = af, aC
	I = m.G0
	c = I - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = m.G25
	if h != J {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = m.G25
	if d != K {
		goto j
	}
	aF = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aG = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	L = m.Env.PyFloat_FromDouble(m, base.F64_sub(aF, aG))
	a = m.M
	b = L
a:
	m.G0 = c + 32
	return b
i:
	ag = m.G24
	if h != ag {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = m.G24
	if e != ah {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(u) {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = ai * (1 - u&3)
	if v != 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w <= 1073741823 {
		goto o
	}
	b = l0
	goto a
j:
	N = m.G24
	if d != N {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(i) {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = O * (1 - i&3)
	if j != 0 {
		goto r
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto s
	}
	b = l0
	goto a
p:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if R&1 == 0 {
		goto d
	}
	S = m.G25
	l = *(*int32)(unsafe.Add(a, uint32(S)+48))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if n == 0 {
		goto d
	}
	T = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = T
	goto a
e:
	aH = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_sub(aH, f))
	a = m.M
	b = Q
	goto a
r:
	f = base.F64_convert_i32_s(j)
	goto e
q:
	G = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(G, float64(-1)) != 0 {
		f = G
		goto e
	}
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		f = float64(-1)
		goto e
	}
	b = 0
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if p == 0 {
		goto b
	}
	U = m.G32
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if U != q {
		b = q
		goto a
	}
	V = m.G32
	r = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < r {
		goto b
	}
	W = m.G32
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = s
	if s != 0 {
		goto b
	}
	X = m.G32
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 45
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ad = m.G10
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, ac+122549, c)
	a = m.M
	b = 0
	goto a
f:
	aI = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aE = m.Env.PyFloat_FromDouble(m, base.F64_sub(g, aI))
	a = m.M
	b = aE
	goto a
k:
	aD = m.Env.PyNumber_Subtract(m, l0, l1)
	a = m.M
	b = aD
	goto a
g:
	B = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if B == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if C == 0 {
		goto c
	}
	ar = m.G32
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ar != D {
		b = D
		goto a
	}
	as = m.G32
	E = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < E {
		goto c
	}
	at = m.G32
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = F
	if F != 0 {
		goto c
	}
	au = m.G32
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 45
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ay
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aw
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aA = m.G10
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, az+122549, c+16)
	a = m.M
	b = 0
	goto a
l:
	ao = m.G25
	if e != ao {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(A) {
		goto t
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = base.F64_convert_i32_s(ap * (1 - A&3))
	goto f
h:
	am = m.G24
	y = *(*int32)(unsafe.Add(a, uint32(am)+48))
	if y == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if z == 0 {
		goto g
	}
	an = m.T0[z].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = an
	goto a
m:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if al&1 == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x <= 1073741823 {
		goto u
	}
	b = l0
	goto a
n:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ak = m.Env.PyLong_FromSsize_t(m, aj*(1-t&3)-v)
	a = m.M
	b = ak
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = w + 1
	b = l0
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = x + 1
	b = l0
	goto a
t:
	H = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(H, float64(-1)) != 0 {
		g = H
		goto f
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		g = float64(-1)
		goto f
	}
	b = 0
	goto a
}
func Fn3503(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, b, w, S, i, x, p, y, q, z, T, U, r, A, s, B int32
	var j, V, W, X, Y, Z, C, t, u, D, aa, E, F, v, c, d int32
	var ab, ac, ad, ae, G, e, f, k, H, I, J, K, g, l, af, ag int32
	var ah, n, L, N, o, O, P, Q, h int32
	var ai int64
	_, _ = X, ah
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ai = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	if l3 == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto c
	}
	if i == 0 {
		goto h
	}
	x = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 63774
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 27185
	V = m.G10
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, j+122245, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	Q = m.G1
	Fn3370(m, Q+63767, 336, Q+3301)
	a = m.M
	h = 0
e:
	m.G0 = b + 80
	return h
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 63774
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27185
	af = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, l+122245, b+32)
	a = m.M
	goto c
n:
	g = c + 2
	goto a
o:
	g = c + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	k = Fn3504(m, e, f)
	a = m.M
	if e == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto g
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if f == 0 {
		h = k
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		h = k
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		h = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = k
	goto e
j:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto p
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
q:
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	if aa == 0 {
		g = t
		goto a
	}
	E = t + 1
	F = D + -1
	if F != 0 {
		t = E
		u = u + 4
		D = F
		goto q
	}
	v = E
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = v
	d = b + 72 + v<<2
r:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if ab == 0 {
		g = c
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ac != 0 {
		goto s
	}
	g = c + 1
	goto a
k:
	Y = m.G1
	Z = Fn3462(m, l3, x, b+56, b+72, l2, i, Y+63774)
	a = m.M
	if Z < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	T = m.G1
	U = Fn3462(m, l3, x, b+56, b+72, l2, i, T+63774)
	a = m.M
	if U < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
s:
	ad = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ad == 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ae == 0 {
		goto o
	}
	G = c + 4
	if G != 2 {
		c = G
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn3562(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, b, w, S, i, x, p, y, q, z, T, U, r, A, s, B int32
	var j, V, W, X, Y, Z, C, t, u, D, aa, E, F, v, c, d int32
	var ab, ac, ad, ae, G, e, f, k, H, I, J, K, g, l, af, ag int32
	var ah, n, L, N, o, O, P, Q, h int32
	var ai int64
	_, _ = X, ah
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ai = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	if l3 == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto c
	}
	if i == 0 {
		goto h
	}
	x = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 63971
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 27185
	V = m.G10
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, j+122245, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	Q = m.G1
	Fn3370(m, Q+63955, 959, Q+3301)
	a = m.M
	h = 0
e:
	m.G0 = b + 80
	return h
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 63971
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27185
	af = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, l+122245, b+32)
	a = m.M
	goto c
n:
	g = c + 2
	goto a
o:
	g = c + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	k = Fn3563(m, e, f)
	a = m.M
	if e == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto g
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if f == 0 {
		h = k
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		h = k
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		h = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = k
	goto e
j:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto p
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
q:
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	if aa == 0 {
		g = t
		goto a
	}
	E = t + 1
	F = D + -1
	if F != 0 {
		t = E
		u = u + 4
		D = F
		goto q
	}
	v = E
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = v
	d = b + 72 + v<<2
r:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if ab == 0 {
		g = c
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ac != 0 {
		goto s
	}
	g = c + 1
	goto a
k:
	Y = m.G1
	Z = Fn3462(m, l3, x, b+56, b+72, l2, i, Y+63971)
	a = m.M
	if Z < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	T = m.G1
	U = Fn3462(m, l3, x, b+56, b+72, l2, i, T+63971)
	a = m.M
	if U < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
s:
	ad = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ad == 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ae == 0 {
		goto o
	}
	G = c + 4
	if G != 2 {
		c = G
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn3633(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, T, b, U, r, s, v, V, W, e, l, X, Y, Z, n, w int32
	var c, aa, x, ab, y, ac, o, ad, ae, af, z, A, ag, f, h, t int32
	var B, C, d, ah, D, ai, E, aj, ak, g, al, F, G, H, I, J int32
	var K, L, N, p, q, O, P, i, j, Q, R, S, k int32
	var am int64
	_, _ = Z, af
	u = 0
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	U = m.G1
	am = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	if l3 == u {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto a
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 114031
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 122704
	ad = m.G10
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, o+122245, b)
	a = m.M
a:
	S = m.G1
	Fn3370(m, S+114013, 1577, S+3301)
	a = m.M
	k = 0
b:
	m.G0 = b + 80
	return k
g:
	h = 0
	if f == h {
		p = h
		q = h
		goto c
	}
	t = Fn3380(m, f, -1, 1)
	a = m.M
	if t != 0 {
		goto n
	}
	N = f
o:
	p = N
	q = 0
c:
	Fn3355(m, p)
	a = m.M
	Fn3355(m, q)
	a = m.M
	O = m.G1
	Fn3370(m, O+114013, 1578, O+3301)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if P == 0 {
		k = h
		goto b
	}
	i = P
	j = h
h:
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		k = j
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	if R != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = j
	goto b
p:
	ag = m.Env.PyObject_GetAttr(m, c, x)
	a = m.M
	f = ag
	goto g
q:
	if e == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
d:
	aa = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[32])))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(ab)+72))
	if y == 0 {
		goto p
	}
	ac = m.T0[y].(func(*base.Module, int32, int32) int32)(m, c, x)
	a = m.M
	f = ac
	goto g
e:
	if l2 != 1 {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < w {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = w + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	c = n
	goto d
f:
	V = m.G1
	W = Fn3462(m, l3, l1+l2<<2, b+64, b+76, l2, r, V+114031)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if W < 0 {
		goto q
	}
	if l2 != 0 {
		c = e
		goto d
	}
	if e != 0 {
		c = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 114031
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 122704
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, l+122245, b+32)
	a = m.M
	goto a
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < v {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = v + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto f
n:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B {
		goto i
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	d = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if d == 0 {
		p = 0
		q = t
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = t
	ah = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[32])))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = *(*int32)(unsafe.Add(a, uint32(ai)+72))
	if E == 0 {
		goto t
	}
	aj = m.T0[E].(func(*base.Module, int32, int32) int32)(m, c, D)
	a = m.M
	g = aj
u:
	if g == 0 {
		N = d
		goto o
	}
	al = Fn3626(m, g, -1, d)
	a = m.M
	if al < 0 {
		p = d
		q = g
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		goto j
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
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
	J = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
		i = c
		j = J
		goto h
	}
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(L))) = K + 1
	i = c
	j = L
	goto h
t:
	ak = m.Env.PyObject_GetAttr(m, c, D)
	a = m.M
	g = ak
	goto u
}
func Fn3640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, P, b, Q, o, p, r, R, S, e, h, T, U, V, i, s int32
	var c, t, u, W, X, d, v, w, x, j, Y, Z, aa, y, z, ab int32
	var ac, A, k, B, ad, ae, af, C, l, D, E, ag, F, G, H, I int32
	var g, J, K, f, L, N, O, n int32
	var ah int64
	_, _ = V, aa
	q = 0
	P = m.G0
	b = P - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	Q = m.G1
	ah = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	if l3 == q {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto a
	}
	if o == 0 {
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 6839
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 122704
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, j+122245, b)
	a = m.M
a:
	O = m.G1
	Fn3370(m, O+6821, 1606, O+3301)
	a = m.M
	n = 0
e:
	m.G0 = b + 64
	return n
b:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		n = f
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		n = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = f
	goto e
n:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = m.G28
	if ab != ac {
		goto o
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if A <= k {
		goto h
	}
	if k <= A>>1 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = B + 1
p:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k + 1
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ad+k<<2))) = d
c:
	G = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < H {
		g = G
		goto i
	}
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(I))) = H + 1
	g = I
i:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		f = g
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		f = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = g
	goto b
q:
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
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
r:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	W = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, X, b+56, int32(-2147483647), u)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto j
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if d != 0 {
		goto n
	}
	x = m.G1
	Fn3370(m, x+6821, 1607, x+3301)
	a = m.M
	f = 0
	goto b
f:
	if l2 != 1 {
		goto m
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < s {
		c = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = s + 1
	c = i
	goto d
g:
	R = m.G1
	S = Fn3462(m, l3, l1+l2<<2, b+56, b+52, l2, o, R+6839)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if S < 0 {
		goto q
	}
	if l2 != 0 {
		c = e
		goto d
	}
	if e != 0 {
		c = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 6839
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 122704
	T = m.G10
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, h+122245, b+32)
	a = m.M
	goto a
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < r {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = r + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	goto g
k:
	F = m.G1
	Fn3370(m, F+6821, 1608, F+3301)
	a = m.M
	g = 0
	goto i
h:
	ag = m.Env.PyList_Append(m, c, d)
	a = m.M
	if 0 <= ag {
		goto c
	}
	goto k
o:
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	C = 0
	l = m.Env.PyObject_VectorcallMethod(m, af, b+56, int32(-2147483646), C)
	a = m.M
	if l == C {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto c
}
func Fn3667(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, U, b, V, s, t, v, W, X, d, k, Y, Z, aa, l, w int32
	var c, ab, x, ac, y, ad, n, ae, af, ag, z, A, ah, e, ai, B int32
	var aj, C, ak, al, f, o, g, D, E, F, G, am, H, I, J, K int32
	var L, N, p, q, O, i, P, Q, h, r, R, S, T, j int32
	var an int64
	_, _ = aa, ag
	u = 0
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	V = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	if l3 == u {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 57527
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 122704
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, n+122245, b)
	a = m.M
a:
	T = m.G1
	Fn3370(m, T+57509, 1798, T+3301)
	a = m.M
	j = 0
b:
	m.G0 = b + 80
	return j
h:
	if e == 0 {
		goto n
	}
	ai = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[32])))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(aj)+72))
	if C == 0 {
		goto o
	}
	ak = m.T0[C].(func(*base.Module, int32, int32) int32)(m, c, B)
	a = m.M
	f = ak
p:
	o = 0
	if f == o {
		p = o
		q = o
		goto c
	}
	g = Fn3380(m, f, -1, 1)
	a = m.M
	if g != 0 {
		goto q
	}
	p = 0
	q = f
c:
	Fn3355(m, q)
	a = m.M
	Fn3355(m, p)
	a = m.M
	O = m.G1
	Fn3370(m, O+57509, 1800, O+3301)
	a = m.M
	i = o
i:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		h = i
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		h = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = i
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		j = h
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < R {
		j = h
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = S
	if S != 0 {
		j = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = h
	goto b
r:
	ah = m.Env.PyObject_GetAttr(m, c, x)
	a = m.M
	e = ah
	goto h
s:
	if d == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
e:
	ab = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[35])))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(ac)+72))
	if y == 0 {
		goto r
	}
	ad = m.T0[y].(func(*base.Module, int32, int32) int32)(m, c, x)
	a = m.M
	e = ad
	goto h
f:
	if l2 != 1 {
		goto m
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	c = l
	goto e
g:
	W = m.G1
	X = Fn3462(m, l3, l1+l2<<2, b+64, b+76, l2, s, W+57527)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X < 0 {
		goto s
	}
	if l2 != 0 {
		c = d
		goto e
	}
	if d != 0 {
		c = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 57527
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 122704
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, k+122245, b+32)
	a = m.M
	goto a
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < v {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = v + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
n:
	N = m.G1
	Fn3370(m, N+57509, 1799, N+3301)
	a = m.M
	h = 0
	goto d
o:
	al = m.Env.PyObject_GetAttr(m, c, B)
	a = m.M
	f = al
	goto p
q:
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto j
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	F = m.Env.PyObject_Size(m, e)
	a = m.M
	if F == -1 {
		p = g
		q = 0
		goto c
	}
	G = 0
	am = Fn3626(m, e, F, g)
	a = m.M
	if am < G {
		p = g
		q = G
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto k
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	J = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
		i = J
		goto i
	}
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(L))) = K + 1
	i = L
	goto i
}
func Fn4180(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aj, b, j, ak, D, al, E, F, c, am, s, an, G, e, ao, t int32
	var H, ap, h, I, J, o, K, p, q, L, aq, N, ar, as, at, u int32
	var O, P, v, w, Q, au, R, S, k, T, av, x, y, z, U, aw int32
	var V, A, W, ax, X, Y, ay, az, Z, aA, aa, ab, d, aB, B, aC int32
	var ac, l, ad, ae, n, C, af, r, ag, ah, ai, i int32
	var f, g int64
	_, _, _, _ = am, ao, ap, aB
	aj = m.G0
	b = aj - 32
	m.G0 = b
	if l2 == 0 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j != 0 {
		goto j
	}
i:
	ak = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[36])))
	if D < 1 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if al != 64 {
		goto d
	}
	E = m.G1
	F = D + -1
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[36]))) = F
	c = *(*int32)(unsafe.Add(a, uint32(E+932756+F<<2)+996))
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	am = m.Env.PyObject_Init(m, c, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	i = c
a:
	m.G0 = b + 32
	return i
j:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e <= 536870910-j {
		goto k
	}
	ao = m.Env.PyErr_NoMemory(m)
	a = m.M
	i = 0
	goto a
d:
	s = 0
	an = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	G = m.T0[an].(func(*base.Module, int32, int32) int32)(m, l0, s)
	a = m.M
	if G == s {
		i = s
		goto a
	}
	i = G
	goto a
k:
	t = e + j
	if t < 6 {
		h = b
		goto e
	}
	H = m.Env.PyMem_Malloc(m, t<<2)
	a = m.M
	if H != 0 {
		h = H
		goto e
	}
	ap = m.Env.PyErr_NoMemory(m)
	a = m.M
	i = 0
	goto a
e:
	if e < 1 {
		goto f
	}
	I = e & 3
	if uint32(e) < 4 {
		O = 0
		goto l
	}
	J = 0
	o = J
	K = J
m:
	p = h + o
	q = l1 + o
	L = 16
	aq = *(*int32)(unsafe.Add(a, uint32(q+L)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aq
	N = 4
	ar = *(*int32)(unsafe.Add(a, uint32(q+20)))
	*(*int32)(unsafe.Add(a, uint32(p+N))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(q+24)))
	*(*int32)(unsafe.Add(a, uint32(p+8))) = as
	at = *(*int32)(unsafe.Add(a, uint32(q+28)))
	*(*int32)(unsafe.Add(a, uint32(p+12))) = at
	u = K + N
	if e&2147483644 != u {
		o = o + L
		K = u
		goto m
	}
	if I == 0 {
		goto f
	}
	O = u
l:
	P = O << 2
	v = h + P
	w = P + l1 + 16
	Q = I
n:
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = au
	R = 4
	S = Q + -1
	if S != 0 {
		v = v + R
		w = w + R
		Q = S
		goto n
	}
f:
	k = m.Env.PyTuple_New(m, j)
	a = m.M
	if k != 0 {
		goto o
	}
	n = 0
b:
	if j < 1 {
		goto p
	}
	C = h + e<<2
	af = e
q:
	r = *(*int32)(unsafe.Add(a, uint32(C)))
	if r == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
c:
	ai = af + 1
	if ai < t {
		C = C + 4
		af = ai
		goto q
	}
p:
	if h == b {
		i = n
		goto a
	}
	m.Env.PyMem_Free(m, h)
	a = m.M
	i = n
	goto a
o:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = T
	av = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if av == T {
		goto r
	}
	x = k + 16
	y = h + e<<2
s:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < U {
		V = z
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = U + 1
	aw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	V = aw
t:
	*(*int32)(unsafe.Add(a, uint32(y))) = V
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < W {
		X = A
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = W + 1
	ax = *(*int32)(unsafe.Add(a, uint32(b)+24))
	X = ax
u:
	*(*int32)(unsafe.Add(a, uint32(x))) = X
	Y = 4
	ay = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if ay != 0 {
		x = x + Y
		y = y + Y
		goto s
	}
r:
	az = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[36])))
	if Z < 1 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aA != 64 {
		goto g
	}
	aa = m.G1
	ab = Z + -1
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[36]))) = ab
	d = *(*int32)(unsafe.Add(a, uint32(aa+932756+ab<<2)+996))
	g = 0
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(d))) = g
	aB = m.Env.PyObject_Init(m, d, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	l = d
h:
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ad {
		n = l
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	if ae != 0 {
		n = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	n = l
	goto b
g:
	B = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	ac = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, l0, B)
	a = m.M
	if ac == B {
		l = B
		goto h
	}
	l = ac
	goto h
}
func Fn4496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, b, w, S, i, x, p, y, q, z, T, U, r, A, s, B int32
	var j, V, W, X, Y, Z, C, t, u, D, aa, E, F, v, c, d int32
	var ab, ac, ad, ae, G, e, f, k, H, I, J, K, g, l, af, ag int32
	var ah, n, L, N, o, O, P, Q, h int32
	var ai int64
	_, _ = X, ah
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ai = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	if l3 == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto c
	}
	if i == 0 {
		goto h
	}
	x = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 7065
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 27185
	V = m.G10
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, j+122245, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	Q = m.G1
	Fn4444(m, Q+6997, 176, Q+2932)
	a = m.M
	h = 0
e:
	m.G0 = b + 80
	return h
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 7065
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27185
	af = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, l+122245, b+32)
	a = m.M
	goto c
n:
	g = c + 2
	goto a
o:
	g = c + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	k = Fn4497(m, e, f)
	a = m.M
	if e == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto g
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if f == 0 {
		h = k
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		h = k
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		h = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = k
	goto e
j:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto p
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
q:
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	if aa == 0 {
		g = t
		goto a
	}
	E = t + 1
	F = D + -1
	if F != 0 {
		t = E
		u = u + 4
		D = F
		goto q
	}
	v = E
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = v
	d = b + 72 + v<<2
r:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if ab == 0 {
		g = c
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ac != 0 {
		goto s
	}
	g = c + 1
	goto a
k:
	Y = m.G1
	Z = Fn4485(m, l3, x, b+56, b+72, l2, i, Y+7065)
	a = m.M
	if Z < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	T = m.G1
	U = Fn4485(m, l3, x, b+56, b+72, l2, i, T+7065)
	a = m.M
	if U < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
s:
	ad = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ad == 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ae == 0 {
		goto o
	}
	G = c + 4
	if G != 2 {
		c = G
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn4612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, b, v, S, g, w, o, x, p, y, T, U, q, z, r, A int32
	var h, V, W, X, Y, Z, B, s, t, C, aa, D, E, u, c, d int32
	var ab, ac, ad, ae, F, af, G, ag, i, H, I, ah, j, J, ai, K int32
	var aj, ak, e, k, al, am, an, l, L, N, n, O, P, Q, f int32
	var ao int64
	_, _ = X, an
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	v = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ao = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	if l3 == 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto h
	}
	w = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 57349
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 27185
	V = m.G10
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, h+122245, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	Q = m.G1
	Fn4561(m, Q+57296, 47, Q+2802)
	a = m.M
	f = 0
e:
	m.G0 = b + 80
	return f
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 57349
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 27185
	al = m.G10
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, k+122245, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	af = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < G {
		goto p
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = G + 1
p:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < H {
		goto g
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	if I != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	ah = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		f = ah
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	ai = m.G5
	if 1073741823 < J {
		f = ai
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	aj = m.G5
	if K != 0 {
		f = aj
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	ak = m.G5
	f = ak
	goto e
j:
	B = (2 - l2) & 3
	if B == 0 {
		u = l2
		goto q
	}
	s = l2
	t = b + 72 + l2<<2
	C = B
r:
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	if aa == 0 {
		e = s
		goto a
	}
	D = s + 1
	E = C + -1
	if E != 0 {
		s = D
		t = t + 4
		C = E
		goto r
	}
	u = D
q:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = u
	d = b + 72 + u<<2
s:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if ab == 0 {
		e = c
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ac != 0 {
		goto t
	}
	e = c + 1
	goto a
k:
	Y = m.G1
	Z = Fn4602(m, l3, w, b+56, b+72, l2, g, Y+57349)
	a = m.M
	if Z < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto b
i:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	T = m.G1
	U = Fn4602(m, l3, w, b+56, b+72, l2, g, T+57349)
	a = m.M
	if U < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto i
t:
	ad = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ad == 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ae == 0 {
		goto o
	}
	F = c + 4
	if F != 2 {
		c = F
		d = d + 16
		goto s
	}
	goto b
	goto b
}
func Fn5275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, b, w, S, i, x, p, y, q, z, T, U, r, A, s, B int32
	var j, V, W, X, Y, Z, C, t, u, D, aa, E, F, v, c, d int32
	var ab, ac, ad, ae, G, e, f, k, H, I, J, K, g, l, af, ag int32
	var ah, n, L, N, o, O, P, Q, h int32
	var ai int64
	_, _ = X, ah
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ai = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	if l3 == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto c
	}
	if i == 0 {
		goto h
	}
	x = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 79674
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 27185
	V = m.G10
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, j+122245, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	Q = m.G1
	Fn4944(m, Q+79623, 884, Q+3579)
	a = m.M
	h = 0
e:
	m.G0 = b + 80
	return h
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 79674
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27185
	af = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, l+122245, b+32)
	a = m.M
	goto c
n:
	g = c + 2
	goto a
o:
	g = c + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	k = Fn5276(m, e, f)
	a = m.M
	if e == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto g
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if f == 0 {
		h = k
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		h = k
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		h = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = k
	goto e
j:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto p
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
q:
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	if aa == 0 {
		g = t
		goto a
	}
	E = t + 1
	F = D + -1
	if F != 0 {
		t = E
		u = u + 4
		D = F
		goto q
	}
	v = E
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = v
	d = b + 72 + v<<2
r:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if ab == 0 {
		g = c
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ac != 0 {
		goto s
	}
	g = c + 1
	goto a
k:
	Y = m.G1
	Z = Fn5146(m, l3, x, b+56, b+72, l2, i, Y+79674)
	a = m.M
	if Z < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	T = m.G1
	U = Fn5146(m, l3, x, b+56, b+72, l2, i, T+79674)
	a = m.M
	if U < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
s:
	ad = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ad == 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ae == 0 {
		goto o
	}
	G = c + 4
	if G != 2 {
		c = G
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn5326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, b, w, S, i, x, p, y, q, z, T, U, r, A, s, B int32
	var j, V, W, X, Y, Z, C, t, u, D, aa, E, F, v, c, d int32
	var ab, ac, ad, ae, G, e, f, k, H, I, J, K, g, l, af, ag int32
	var ah, n, L, N, o, O, P, Q, h int32
	var ai int64
	_, _ = X, ah
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ai = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	if l3 == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto c
	}
	if i == 0 {
		goto h
	}
	x = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 75914
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 27185
	V = m.G10
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, j+122245, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	Q = m.G1
	Fn4944(m, Q+75863, 1859, Q+3579)
	a = m.M
	h = 0
e:
	m.G0 = b + 80
	return h
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 75914
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27185
	af = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, l+122245, b+32)
	a = m.M
	goto c
n:
	g = c + 2
	goto a
o:
	g = c + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	k = Fn5327(m, e, f)
	a = m.M
	if e == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto g
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if f == 0 {
		h = k
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		h = k
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		h = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = k
	goto e
j:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto p
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
q:
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	if aa == 0 {
		g = t
		goto a
	}
	E = t + 1
	F = D + -1
	if F != 0 {
		t = E
		u = u + 4
		D = F
		goto q
	}
	v = E
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = v
	d = b + 72 + v<<2
r:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if ab == 0 {
		g = c
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ac != 0 {
		goto s
	}
	g = c + 1
	goto a
k:
	Y = m.G1
	Z = Fn5146(m, l3, x, b+56, b+72, l2, i, Y+75914)
	a = m.M
	if Z < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	T = m.G1
	U = Fn5146(m, l3, x, b+56, b+72, l2, i, T+75914)
	a = m.M
	if U < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
s:
	ad = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ad == 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ae == 0 {
		goto o
	}
	G = c + 4
	if G != 2 {
		c = G
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn5390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, S, b, T, q, r, t, U, V, d, i, W, X, Y, j, u int32
	var c, k, e, Z, v, aa, w, ab, l, ac, ad, ae, x, y, af, z int32
	var A, B, f, ag, C, ah, D, ai, aj, E, F, G, H, I, J, K int32
	var n, o, L, N, p, O, g, P, Q, R, h int32
	var ak int64
	_, _ = Y, ae
	s = 0
	S = m.G0
	b = S - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	T = m.G1
	ak = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	if l3 == s {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 122704
	ac = m.G10
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, l+122245, b)
	a = m.M
a:
	R = m.G1
	Fn4944(m, R+86786, 2870, R+3579)
	a = m.M
	h = 0
b:
	m.G0 = b + 80
	return h
c:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		h = g
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		h = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = g
	goto b
d:
	O = m.G1
	Fn4944(m, O+86786, p, O+3579)
	a = m.M
	g = 0
	goto c
h:
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < L {
		p = n
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = N
	if N != 0 {
		p = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	p = n
	goto d
n:
	K = m.G1
	Fn4944(m, K+86786, 2871, K+3579)
	a = m.M
	if c == 0 {
		h = k
		goto b
	}
	g = k
	goto c
i:
	if 0 <= z {
		goto o
	}
	n = 2871
	o = e
	goto h
p:
	af = m.Env.PyObject_SetAttr(m, c, v, e)
	a = m.M
	z = af
	goto i
q:
	if d == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
e:
	k = 0
	e = m.Env.PySet_New(m, k)
	a = m.M
	if e == k {
		goto n
	}
	Z = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[46])))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = *(*int32)(unsafe.Add(a, uint32(aa)+76))
	if w == 0 {
		goto p
	}
	ab = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, c, v, e)
	a = m.M
	z = ab
	goto i
f:
	if l2 != 1 {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < u {
		c = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = u + 1
	c = j
	goto e
g:
	U = m.G1
	V = Fn5146(m, l3, l1+l2<<2, b+64, b+76, l2, q, U+92332)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if V < 0 {
		goto q
	}
	if l2 != 0 {
		c = d
		goto e
	}
	if d != 0 {
		c = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 122704
	W = m.G10
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, i+122245, b+32)
	a = m.M
	goto a
l:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < t {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = t + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto g
o:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto j
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		p = 2872
		goto d
	}
	ag = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[47])))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(ah)+76))
	if D == 0 {
		goto s
	}
	ai = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, c, C, f)
	a = m.M
	E = ai
t:
	if 0 <= E {
		goto u
	}
	n = 2872
	o = f
	goto h
s:
	aj = m.Env.PyObject_SetAttr(m, c, C, f)
	a = m.M
	E = aj
	goto t
u:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto k
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	H = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		g = H
		goto c
	}
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(J))) = I + 1
	g = J
	goto c
}
func Fn5396(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, b, w, S, i, x, p, y, q, z, T, U, r, A, s, B int32
	var j, V, W, X, Y, Z, C, t, u, D, aa, E, F, v, c, d int32
	var ab, ac, ad, ae, G, e, f, k, H, I, J, K, g, l, af, ag int32
	var ah, n, L, N, o, O, P, Q, h int32
	var ai int64
	_, _ = X, ah
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ai = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	if l3 == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto c
	}
	if i == 0 {
		goto h
	}
	x = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 81021
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 27185
	V = m.G10
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, j+122245, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	Q = m.G1
	Fn4944(m, Q+80972, 2920, Q+3579)
	a = m.M
	h = 0
e:
	m.G0 = b + 80
	return h
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 81021
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27185
	af = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, l+122245, b+32)
	a = m.M
	goto c
n:
	g = c + 2
	goto a
o:
	g = c + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	k = Fn5397(m, e, f)
	a = m.M
	if e == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto g
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if f == 0 {
		h = k
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		h = k
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		h = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = k
	goto e
j:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto p
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
q:
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	if aa == 0 {
		g = t
		goto a
	}
	E = t + 1
	F = D + -1
	if F != 0 {
		t = E
		u = u + 4
		D = F
		goto q
	}
	v = E
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = v
	d = b + 72 + v<<2
r:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if ab == 0 {
		g = c
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ac != 0 {
		goto s
	}
	g = c + 1
	goto a
k:
	Y = m.G1
	Z = Fn5146(m, l3, x, b+56, b+72, l2, i, Y+81021)
	a = m.M
	if Z < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	T = m.G1
	U = Fn5146(m, l3, x, b+56, b+72, l2, i, T+81021)
	a = m.M
	if U < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
s:
	ad = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ad == 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ae == 0 {
		goto o
	}
	G = c + 4
	if G != 2 {
		c = G
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn5408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, U, b, V, o, p, u, W, X, g, j, Y, Z, aa, k, v int32
	var c, ab, w, ac, x, ad, l, ae, af, ag, y, z, ah, d, q, A int32
	var ai, aj, ak, al, B, C, D, E, am, F, an, G, ao, ap, h, H int32
	var n, I, J, K, L, N, O, r, s, P, Q, e, f, R, S, T int32
	var i int32
	var aq int64
	_, _ = aa, ag
	t = 0
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	V = m.G1
	aq = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	if l3 == t {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto a
	}
	if o == 0 {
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 11551
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 122704
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, l+122245, b)
	a = m.M
a:
	T = m.G1
	Fn4944(m, T+11499, 3028, T+3579)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
h:
	q = 0
	A = 3029
	if d == q {
		O = A
		goto i
	}
	ai = m.G22
	if d == ai {
		goto j
	}
	aj = m.G21
	if d == aj {
		goto j
	}
	ak = m.G5
	if d != ak {
		goto n
	}
j:
	al = m.G22
	C = base.B2i32(d == al)
o:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		goto k
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if C == 0 {
		goto p
	}
	am = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[50])))
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(an)+72))
	if G == 0 {
		goto q
	}
	ao = m.T0[G].(func(*base.Module, int32, int32) int32)(m, c, F)
	a = m.M
	h = ao
r:
	H = 3030
	if h == 0 {
		O = H
		goto i
	}
	n = Fn5141(m, h, -1, 1)
	a = m.M
	if n == 0 {
		r = h
		s = H
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if I <= 1073741823 {
		goto s
	}
	e = c
	f = n
b:
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		i = f
		goto c
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		i = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = f
	goto c
t:
	ah = m.Env.PyObject_GetAttr(m, c, w)
	a = m.M
	d = ah
	goto h
u:
	if g == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
e:
	ab = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[50])))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(ac)+72))
	if x == 0 {
		goto t
	}
	ad = m.T0[x].(func(*base.Module, int32, int32) int32)(m, c, w)
	a = m.M
	d = ad
	goto h
f:
	if l2 != 1 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < v {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = v + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	c = k
	goto e
g:
	W = m.G1
	X = Fn5146(m, l3, l1+l2<<2, b+64, b+76, l2, o, W+11551)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X < 0 {
		goto u
	}
	if l2 != 0 {
		c = g
		goto e
	}
	if g != 0 {
		c = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 11551
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 122704
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, j+122245, b+32)
	a = m.M
	goto a
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < u {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = u + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto g
d:
	Fn4894(m, r)
	a = m.M
	P = m.G1
	Fn4944(m, P+11499, s, P+3579)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Q == 0 {
		i = q
		goto c
	}
	e = Q
	f = q
	goto b
i:
	r = 0
	s = O
	goto d
n:
	B = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if B < 0 {
		r = d
		s = A
		goto d
	}
	C = B
	goto o
p:
	K = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < L {
		e = c
		f = K
		goto b
	}
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(N))) = L + 1
	e = c
	f = N
	goto b
q:
	ap = m.Env.PyObject_GetAttr(m, c, F)
	a = m.M
	h = ap
	goto r
s:
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if J != 0 {
		e = c
		f = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = c
	f = n
	goto b
}
func Fn5412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, U, b, V, o, p, u, W, X, g, j, Y, Z, aa, k, v int32
	var c, ab, w, ac, x, ad, l, ae, af, ag, y, z, ah, d, q, A int32
	var ai, aj, ak, al, B, C, D, E, am, F, an, G, ao, ap, h, H int32
	var n, I, J, K, L, N, O, r, s, P, Q, e, f, R, S, T int32
	var i int32
	var aq int64
	_, _ = aa, ag
	t = 0
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	V = m.G1
	aq = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	if l3 == t {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto a
	}
	if o == 0 {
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 11551
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 122704
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, l+122245, b)
	a = m.M
a:
	T = m.G1
	Fn4944(m, T+11443, 3049, T+3579)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
h:
	q = 0
	A = 3050
	if d == q {
		O = A
		goto i
	}
	ai = m.G22
	if d == ai {
		goto j
	}
	aj = m.G21
	if d == aj {
		goto j
	}
	ak = m.G5
	if d != ak {
		goto n
	}
j:
	al = m.G22
	C = base.B2i32(d == al)
o:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		goto k
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if C == 0 {
		goto p
	}
	am = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[50])))
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(an)+72))
	if G == 0 {
		goto q
	}
	ao = m.T0[G].(func(*base.Module, int32, int32) int32)(m, c, F)
	a = m.M
	h = ao
r:
	H = 3051
	if h == 0 {
		O = H
		goto i
	}
	n = Fn5141(m, h, -1, 1)
	a = m.M
	if n == 0 {
		r = h
		s = H
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if I <= 1073741823 {
		goto s
	}
	e = c
	f = n
b:
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		i = f
		goto c
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		i = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = f
	goto c
t:
	ah = m.Env.PyObject_GetAttr(m, c, w)
	a = m.M
	d = ah
	goto h
u:
	if g == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
e:
	ab = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[50])))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(ac)+72))
	if x == 0 {
		goto t
	}
	ad = m.T0[x].(func(*base.Module, int32, int32) int32)(m, c, w)
	a = m.M
	d = ad
	goto h
f:
	if l2 != 1 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < v {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = v + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	c = k
	goto e
g:
	W = m.G1
	X = Fn5146(m, l3, l1+l2<<2, b+64, b+76, l2, o, W+11551)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X < 0 {
		goto u
	}
	if l2 != 0 {
		c = g
		goto e
	}
	if g != 0 {
		c = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 11551
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 122704
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, j+122245, b+32)
	a = m.M
	goto a
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < u {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = u + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto g
d:
	Fn4894(m, r)
	a = m.M
	P = m.G1
	Fn4944(m, P+11443, s, P+3579)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Q == 0 {
		i = q
		goto c
	}
	e = Q
	f = q
	goto b
i:
	r = 0
	s = O
	goto d
n:
	B = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if B < 0 {
		r = d
		s = A
		goto d
	}
	C = B
	goto o
p:
	K = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < L {
		e = c
		f = K
		goto b
	}
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(N))) = L + 1
	e = c
	f = N
	goto b
q:
	ap = m.Env.PyObject_GetAttr(m, c, F)
	a = m.M
	h = ap
	goto r
s:
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if J != 0 {
		e = c
		f = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = c
	f = n
	goto b
}
func Fn6882(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, c, h, J, d, K, L, N, i, O, j, k, P, Q, R, S int32
	var l, n, T, o, p, U, q, V, r, W, s, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, e, ah, t, u, ai, v, w, aj, ak, al, x int32
	var am, y, z, an, ao, A, ap, aq, B, C, ar, D, as, E, at, F int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, b int32
	var aF, aG, G, f, aH, H, g, aI float64
	_, _ = af, aC
	I = m.G0
	c = I - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = m.G25
	if h != J {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = m.G25
	if d != K {
		goto j
	}
	aF = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aG = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	L = m.Env.PyFloat_FromDouble(m, base.F64_sub(aF, aG))
	a = m.M
	b = L
a:
	m.G0 = c + 32
	return b
i:
	ag = m.G24
	if h != ag {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = m.G24
	if e != ah {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(u) {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = ai * (1 - u&3)
	if v != 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w <= 1073741823 {
		goto o
	}
	b = l0
	goto a
j:
	N = m.G24
	if d != N {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(i) {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = O * (1 - i&3)
	if j != 0 {
		goto r
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto s
	}
	b = l0
	goto a
p:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if R&1 == 0 {
		goto d
	}
	S = m.G25
	l = *(*int32)(unsafe.Add(a, uint32(S)+48))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if n == 0 {
		goto d
	}
	T = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = T
	goto a
e:
	aH = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_sub(aH, f))
	a = m.M
	b = Q
	goto a
r:
	f = base.F64_convert_i32_s(j)
	goto e
q:
	G = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(G, float64(-1)) != 0 {
		f = G
		goto e
	}
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		f = float64(-1)
		goto e
	}
	b = 0
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if p == 0 {
		goto b
	}
	U = m.G32
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if U != q {
		b = q
		goto a
	}
	V = m.G32
	r = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < r {
		goto b
	}
	W = m.G32
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = s
	if s != 0 {
		goto b
	}
	X = m.G32
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 45
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ad = m.G10
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, ac+122549, c)
	a = m.M
	b = 0
	goto a
f:
	aI = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aE = m.Env.PyFloat_FromDouble(m, base.F64_sub(g, aI))
	a = m.M
	b = aE
	goto a
k:
	aD = m.Env.PyNumber_Subtract(m, l0, l1)
	a = m.M
	b = aD
	goto a
g:
	B = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if B == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if C == 0 {
		goto c
	}
	ar = m.G32
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ar != D {
		b = D
		goto a
	}
	as = m.G32
	E = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < E {
		goto c
	}
	at = m.G32
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = F
	if F != 0 {
		goto c
	}
	au = m.G32
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 45
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ay
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aw
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aA = m.G10
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, az+122549, c+16)
	a = m.M
	b = 0
	goto a
l:
	ao = m.G25
	if e != ao {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(A) {
		goto t
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = base.F64_convert_i32_s(ap * (1 - A&3))
	goto f
h:
	am = m.G24
	y = *(*int32)(unsafe.Add(a, uint32(am)+48))
	if y == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if z == 0 {
		goto g
	}
	an = m.T0[z].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = an
	goto a
m:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if al&1 == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x <= 1073741823 {
		goto u
	}
	b = l0
	goto a
n:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ak = m.Env.PyLong_FromSsize_t(m, aj*(1-t&3)-v)
	a = m.M
	b = ak
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = w + 1
	b = l0
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = x + 1
	b = l0
	goto a
t:
	H = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(H, float64(-1)) != 0 {
		g = H
		goto f
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		g = float64(-1)
		goto f
	}
	b = 0
	goto a
}
func Fn6885(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ai, g, b, aj, ak, q, al, am, an, e, C, ao, ap, aq, D, E int32
	var ar, as, F, G, r, k, at, H, I, s, au, av, l, c, h, f int32
	var aw, ax, J, ay, t, K, u, L, N, v, w, O, P, az, aA, aB int32
	var Q, R, S, T, U, x, V, n, W, X, aC, d, Y, aD, aE, aF int32
	var Z, aG, aa, ab, ac, y, ad, aH, ae, o, af, ag, z, i, j, A int32
	var aI, ah, p, B int32
	_, _ = aq, aF
	ai = m.G0
	g = ai - 32
	m.G0 = g
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aj {
	case 0:
		goto m
	case 1:
		goto n
	default:
		B = 0
	}
h:
	m.G0 = g + 32
	return B
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6737(m, l0)
	a = m.M
	B = p
	goto h
a:
	Fn6709(m, j)
	a = m.M
	Fn6709(m, i)
	a = m.M
	A = 0
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aI == A {
		p = A
		goto b
	}
	ah = m.G1
	Fn6893(m)
	a = m.M
	Fn6726(m, ah+35496, 489, ah+1482)
	a = m.M
	p = A
	goto b
e:
	i = z
	j = 0
	goto a
c:
	f = l
o:
	if h != 0 {
		goto p
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = m.G28
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aw != ax {
		goto q
	}
	if J <= f {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = *(*int32)(unsafe.Add(a, uint32(ay+f<<2)))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if K < 1073741824 {
		N = K
		v = t
		goto i
	}
	w = t
j:
	x = f + 1
	V = w
r:
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	if n == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if d != 0 {
		goto s
	}
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = Y + 46388
	aD = m.G11
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, Y+61685, g+16)
	a = m.M
t:
	i = 0
	j = c
	goto a
n:
	I = *(*int32)(unsafe.Add(a, uint32(b)+20))
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	if l2 == s {
		i = s
		j = I
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+28))
	av = *(*int32)(unsafe.Add(a, uint32(b)+24))
	l = av
	c = I
	h = au
	goto c
m:
	ak = m.G5
	if l2 == ak {
		goto u
	}
	q = 0
	if l2 == q {
		z = q
		goto e
	}
	al = m.G1
	am = m.G10
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	m.Env.PyErr_SetString(m, an, al+36199)
	a = m.M
	z = q
	goto e
u:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e == 0 {
		C = m.G1
		*(*int32)(unsafe.Add(a, uint32(g))) = C + 115234
		ao = m.G41
		ap = *(*int32)(unsafe.Add(a, uint32(ao)))
		aq = m.Env.PyErr_Format(m, ap, C+8717, g)
		a = m.M
		D = 0
		i = D
		j = D
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ar = m.G28
	if E == ar {
		goto v
	}
	as = m.G29
	if E != as {
		goto w
	}
v:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if F <= 1073741823 {
		goto x
	}
	l = 0
	c = e
	h = 0
	goto c
w:
	r = 0
	k = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if k == r {
		z = r
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)+4))
	H = *(*int32)(unsafe.Add(a, uint32(at)+112))
	if H == 0 {
		i = r
		j = k
		goto a
	}
	l = -1
	c = k
	h = H
	goto c
x:
	*(*int32)(unsafe.Add(a, uint32(e))) = F + 1
	G = 0
	l = G
	c = e
	h = G
	goto c
y:
	y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ad {
		ae = y
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ad + 1
	aH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ae = aH
z:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < af {
		goto g
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ag
	if ag != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	B = ae
	goto h
s:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Z + 1
A:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aa = m.Env.PyObject_IsInstance(m, aG, d)
	a = m.M
	if aa == -1 {
		i = d
		j = c
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto k
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if aa == 0 {
		f = x
		goto o
	}
	goto y
d:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	S = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		p = S
		goto b
	}
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(U))) = T + 1
	p = U
	goto b
p:
	O = m.T0[h].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if O != 0 {
		x = f
		V = O
		goto r
	}
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		goto d
	}
	az = m.G18
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = Fn6748(m, P, aA)
	a = m.M
	if aB == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(v))) = N + 1
	w = v
	goto j
q:
	if J <= f {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+16+f<<2)))
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < L {
		w = u
		goto j
	}
	N = L
	v = u
	goto i
}
func Fn7332(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Z, e, d, aa, ab, ac, ad, ae, g, v, af, ag, ah, w, x, o int32
	var y, ai, b, h, aj, ak, p, z, k, A, B, c, C, al, am, D int32
	var q, E, F, G, an, ao, ap, aq, ar, as, at, au, i, f, H, av int32
	var I, aw, ax, r, ay, az, J, aA, K, aB, aC, aD, aE, s, L, N int32
	var l, O, P, Q, R, S, T, U, j, V, W, t, aF, X, n, u int32
	var Y float64
	_ = ah
	Z = m.G0
	e = Z - 16
	m.G0 = e
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aa {
	case 0:
		goto m
	case 1:
		goto n
	default:
		u = 0
	}
h:
	m.G0 = e + 16
	return u
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7175(m, l0)
	a = m.M
	u = n
	goto h
a:
	t = 0
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aF == t {
		n = t
		goto b
	}
	X = m.G1
	Fn7307(m)
	a = m.M
	Fn7159(m, X+35496, 312, X+2508)
	a = m.M
	n = t
	goto b
d:
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
e:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aj <= h {
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = *(*int32)(unsafe.Add(a, uint32(ak+h<<2)))
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < z {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = z + 1
p:
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	if k == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < A {
		goto f
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = B
	if B != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = m.G24
	am = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[51])))
	if C != al {
		goto q
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q&1 == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		f = c
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 1
	f = c
i:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	H = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = av
	I = e + 8
	aw = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[53])))
	ax = m.G24
	r = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if aw != r {
		goto s
	}
	J = 24
t:
	aA = m.G24
	K = *(*int32)(unsafe.Add(a, uint32(aA+J)))
	if K == 0 {
		goto j
	}
	aB = m.G24
	aC = m.T0[K].(func(*base.Module, int32, int32, int32, int32) int32)(m, aB, I, -2147483646, 0)
	a = m.M
	s = aC
u:
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		goto k
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if s == 0 {
		j = b
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto g
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	u = s
	goto h
n:
	o = *(*int32)(unsafe.Add(a, uint32(d)+16))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = y
	if l2 == y {
		goto v
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b = o
	h = ai
	goto e
m:
	ab = m.G5
	if l2 == ab {
		goto w
	}
	if l2 == 0 {
		goto a
	}
	ac = m.G1
	ad = m.G10
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+36199)
	a = m.M
	goto a
w:
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if g == 0 {
		v = m.G1
		*(*int32)(unsafe.Add(a, uint32(e))) = v + 115234
		af = m.G41
		ag = *(*int32)(unsafe.Add(a, uint32(af)))
		ah = m.Env.PyErr_Format(m, ag, v+8717, e)
		a = m.M
		goto a
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x {
		b = g
		h = w
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = x + 1
	b = g
	h = w
	goto e
v:
	if o == 0 {
		goto a
	}
	j = o
	goto d
o:
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	if R != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
l:
	S = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		n = S
		goto b
	}
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(U))) = T + 1
	n = U
	goto b
c:
	if i == 0 {
		j = b
		goto d
	}
	f = i
	goto i
q:
	as = m.G25
	if C != as {
		goto x
	}
	Y = *(*float64)(unsafe.Add(a, uint32(c)+8))
	at = m.Env.PyFloat_FromDouble(m, base.F64_add(Y, Y))
	a = m.M
	i = at
	goto c
r:
	if q&-8 != 8 {
		goto y
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q&2 != 0 {
		goto z
	}
	G = F
A:
	an = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(G)<<1)
	a = m.M
	i = an
	goto c
y:
	ao = m.G24
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+48))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	ar = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, c, D)
	a = m.M
	i = ar
	goto c
z:
	G = 0 - F
	goto A
x:
	au = m.Env.PyNumber_Multiply(m, c, D)
	a = m.M
	i = au
	goto c
j:
	aD = m.G24
	aE = m.Env.PyObject_VectorcallDict(m, aD, I, int32(-2147483646), int32(0))
	a = m.M
	s = aE
	goto u
s:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(r)+85)))
	if ay&8 == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)+28))
	J = az
	goto t
}
func Fn7709(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, X, b, z, A, r, s, B, t, C, u, Y, Z, D, d, E int32
	var e, aa, v, ab, w, F, x, G, f, H, g, ac, ad, ae, h, af int32
	var ag, i, j, I, J, k, K, L, l, N, O, P, n, ah, ai, aj int32
	var o, Q, R, p, S, T, q, U, V, W, c int32
	var ak, al int64
	_, _ = ae, aj
	y = 0
	X = m.G0
	b = X - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	z = m.G1
	ak = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
	A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == y {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto d
	}
	if r == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 58885
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27185
	ac = m.G10
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, g+122245, b)
	a = m.M
a:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < S {
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = T
	if T != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = V
	if V != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	W = m.G1
	Fn7562(m, W+58859, 550, W+2283)
	a = m.M
	c = 0
b:
	m.G0 = b + 96
	return c
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Q {
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	if R != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 58885
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27185
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, n+122245, b+32)
	a = m.M
	goto d
c:
	af = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+84))
	i = Fn7710(m, af, ag, h)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if j == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < I {
		goto g
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	if J != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if k == 0 {
		goto h
	}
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
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if l == 0 {
		c = i
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		c = i
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	if O != 0 {
		c = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	c = i
	goto b
i:
	if l2 != 2 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < F {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = F + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < G {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = G + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	f = *(*int32)(unsafe.Add(a, uint32(A)+8))
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = H + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	h = f
	goto c
j:
	u = 0
	Y = m.G1
	Z = Fn7687(m, l3, l1+l2<<2, b+64, u, b+80, l2, r, Y+58885, u)
	a = m.M
	if Z < u {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if D != 0 {
		e = D
		goto r
	}
	d = *(*int32)(unsafe.Add(a, uint32(A)+8))
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = E + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	e = d
r:
	if 1 < uint32(l2) {
		h = e
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aa == 0 {
		P = l2
		goto l
	}
	v = l2 + 1
	if v == 2 {
		h = e
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b+80+v<<2)))
	if ab == 0 {
		P = v
		goto l
	}
	h = e
	goto c
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	goto j
m:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto k
}
func Fn7937(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, X, b, s, t, c, u, Y, o, p, v, w, Z, aa, x, ab int32
	var y, ac, z, q, ad, ae, A, af, ag, r, B, ah, f, ai, C, aj int32
	var D, g, ak, al, am, h, E, F, i, G, H, j, I, J, K, L int32
	var N, d, an, O, ao, k, P, Q, R, S, l, T, U, V, ap, W int32
	var aq, ar, e int32
	var as int64
	_ = am
	n = 0
	X = m.G0
	b = X - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	s = 1
	if s < l2 {
		goto m
	}
	t = s
n:
	c = m.Env.PyTuple_FromArray(m, l1+4, t+-1)
	a = m.M
	if c == 0 {
		e = n
		goto b
	}
	u = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Y
	as = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = as
	if l3 == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o <= -1 {
		goto a
	}
	if o == 0 {
		goto g
	}
	if l2 == 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < v {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = v + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p
	w = 0
	Z = m.G1
	aa = Fn7913(m, l3, l1+l2<<2, b+32, b+48|4, w, o, Z+38218)
	a = m.M
	if aa < w {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if x != 0 {
		q = x
		goto q
	}
	ab = m.G47
	y = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < y {
		goto r
	}
	ac = m.G47
	*(*int32)(unsafe.Add(a, uint32(ac))) = y + 1
r:
	z = m.G47
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	q = z
q:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ad != 0 {
		d = q
		goto i
	}
	ae = m.G47
	A = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < A {
		goto s
	}
	af = m.G47
	*(*int32)(unsafe.Add(a, uint32(af))) = A + 1
s:
	ag = m.G47
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	d = q
i:
	an = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < O {
		goto t
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = O + 1
t:
	k = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if k == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	if Q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
c:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto j
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	l = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if l == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
d:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = m.G5
	if 1073741824 <= V {
		e = ap
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	aq = m.G5
	if W != 0 {
		e = aq
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ar = m.G5
	e = ar
b:
	m.G0 = b + 64
	return e
m:
	t = l2
	goto n
a:
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if i == 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < G {
		goto e
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	if H != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if j == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < I {
		goto f
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	if J != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= K {
		goto k
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	N = m.G1
	Fn7809(m, N+38187, 400, N+1441)
	a = m.M
	e = n
	goto b
p:
	h = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if h == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	if F != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 38218
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 122704
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, g+122245, b)
	a = m.M
	goto a
g:
	if l2 < 1 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r
	ah = m.G47
	f = *(*int32)(unsafe.Add(a, uint32(ah)))
	if f < 1073741824 {
		goto v
	}
	ai = m.G47
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai
l:
	D = m.G47
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	d = D
	goto i
v:
	C = m.G47
	*(*int32)(unsafe.Add(a, uint32(C))) = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	if f == 1073741823 {
		goto l
	}
	aj = m.G47
	*(*int32)(unsafe.Add(a, uint32(aj))) = f + 2
	goto l
}
func Fn8188(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, b, w, S, i, x, p, y, q, z, T, U, r, A, s, B int32
	var j, V, W, X, Y, Z, C, t, u, D, aa, E, F, v, c, d int32
	var ab, ac, ad, ae, G, e, f, k, H, I, J, K, g, l, af, ag int32
	var ah, n, L, N, o, O, P, Q, h int32
	var ai int64
	_, _ = X, ah
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ai = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	if l3 == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto c
	}
	if i == 0 {
		goto h
	}
	x = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 22225
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 27185
	V = m.G10
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, j+122245, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	Q = m.G1
	Fn8000(m, Q+22170, 474, Q+3548)
	a = m.M
	h = 0
e:
	m.G0 = b + 80
	return h
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 22225
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27185
	af = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, l+122245, b+32)
	a = m.M
	goto c
n:
	g = c + 2
	goto a
o:
	g = c + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	k = Fn8184(m, l0, e, f)
	a = m.M
	if e == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto g
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if f == 0 {
		h = k
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		h = k
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		h = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = k
	goto e
j:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto p
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
q:
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	if aa == 0 {
		g = t
		goto a
	}
	E = t + 1
	F = D + -1
	if F != 0 {
		t = E
		u = u + 4
		D = F
		goto q
	}
	v = E
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = v
	d = b + 72 + v<<2
r:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if ab == 0 {
		g = c
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ac != 0 {
		goto s
	}
	g = c + 1
	goto a
k:
	Y = m.G1
	Z = Fn8137(m, l3, x, b+56, b+72, l2, i, Y+22225)
	a = m.M
	if Z < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	T = m.G1
	U = Fn8137(m, l3, x, b+56, b+72, l2, i, T+22225)
	a = m.M
	if U < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
s:
	ad = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ad == 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ae == 0 {
		goto o
	}
	G = c + 4
	if G != 2 {
		c = G
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn8201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, b, w, T, h, x, p, y, q, z, U, V, r, A, s, B int32
	var i, W, X, Y, Z, aa, C, t, u, D, ab, E, F, v, c, d int32
	var ac, ad, ae, af, G, e, H, j, I, J, k, K, L, f, l, ag int32
	var ah, ai, n, N, O, o, P, Q, R, g int32
	var aj int64
	_, _ = Y, ai
	S = m.G0
	b = S - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	aj = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
	if l3 == 0 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h < 0 {
		goto c
	}
	if h == 0 {
		goto h
	}
	x = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 74023
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 27185
	W = m.G10
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, i+122245, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < P {
		goto f
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Q
	if Q != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	R = m.G1
	Fn8000(m, R+73983, 630, R+3548)
	a = m.M
	g = 0
e:
	m.G0 = b + 80
	return g
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < N {
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = O
	if O != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 74023
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27185
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, l+122245, b+32)
	a = m.M
	goto c
n:
	f = c + 2
	goto a
o:
	f = c + 3
	goto a
b:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto p
	}
	H = m.G1
	Fn8000(m, H+73983, 639, H+3548)
	a = m.M
p:
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if j == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < I {
		goto g
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	if J != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if k == 0 {
		g = e
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		g = e
		goto e
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		g = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = e
	goto e
j:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto q
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
r:
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	if ab == 0 {
		f = t
		goto a
	}
	E = t + 1
	F = D + -1
	if F != 0 {
		t = E
		u = u + 4
		D = F
		goto r
	}
	v = E
q:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = v
	d = b + 72 + v<<2
s:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if ac == 0 {
		f = c
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ad != 0 {
		goto t
	}
	f = c + 1
	goto a
k:
	Z = m.G1
	aa = Fn8137(m, l3, x, b+56, b+72, l2, h, Z+74023)
	a = m.M
	if aa < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	U = m.G1
	V = Fn8137(m, l3, x, b+56, b+72, l2, h, U+74023)
	a = m.M
	if V < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
t:
	ae = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ae == 0 {
		goto n
	}
	af = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if af == 0 {
		goto o
	}
	G = c + 4
	if G != 2 {
		c = G
		d = d + 16
		goto s
	}
	goto b
	goto b
}
func Fn8228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, b, w, T, h, x, p, y, q, z, U, V, r, A, s, B int32
	var i, W, X, Y, Z, aa, C, t, u, D, ab, E, F, v, c, d int32
	var ac, ad, ae, af, G, e, H, j, I, J, k, K, L, f, l, ag int32
	var ah, ai, n, N, O, o, P, Q, R, g int32
	var aj int64
	_, _ = Y, ai
	S = m.G0
	b = S - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	aj = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
	if l3 == 0 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h < 0 {
		goto c
	}
	if h == 0 {
		goto h
	}
	x = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 75844
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 27185
	W = m.G10
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, i+122245, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < P {
		goto f
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Q
	if Q != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	R = m.G1
	Fn8000(m, R+75804, 1015, R+3548)
	a = m.M
	g = 0
e:
	m.G0 = b + 80
	return g
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < N {
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = O
	if O != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 75844
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27185
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, l+122245, b+32)
	a = m.M
	goto c
n:
	f = c + 2
	goto a
o:
	f = c + 3
	goto a
b:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto p
	}
	H = m.G1
	Fn8000(m, H+75804, 1027, H+3548)
	a = m.M
p:
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if j == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < I {
		goto g
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	if J != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if k == 0 {
		g = e
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		g = e
		goto e
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		g = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = e
	goto e
j:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto q
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
r:
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	if ab == 0 {
		f = t
		goto a
	}
	E = t + 1
	F = D + -1
	if F != 0 {
		t = E
		u = u + 4
		D = F
		goto r
	}
	v = E
q:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = v
	d = b + 72 + v<<2
s:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if ac == 0 {
		f = c
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ad != 0 {
		goto t
	}
	f = c + 1
	goto a
k:
	Z = m.G1
	aa = Fn8137(m, l3, x, b+56, b+72, l2, h, Z+75844)
	a = m.M
	if aa < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	U = m.G1
	V = Fn8137(m, l3, x, b+56, b+72, l2, h, U+75844)
	a = m.M
	if V < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
t:
	ae = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ae == 0 {
		goto n
	}
	af = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if af == 0 {
		goto o
	}
	G = c + 4
	if G != 2 {
		c = G
		d = d + 16
		goto s
	}
	goto b
	goto b
}
func Fn8534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, T, b, U, o, p, v, V, W, d, j, X, Y, Z, k, w int32
	var q, x, aa, r, ab, f, y, l, ac, ad, ae, z, A, B, af, ag int32
	var ah, C, c, ai, aj, s, t, D, E, F, G, e, g, H, I, J int32
	var K, L, N, O, P, h, n, Q, R, S, i int32
	var ak int64
	_, _ = Z, ae
	u = 0
	T = m.G0
	b = T - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	U = m.G1
	ak = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	if l3 == u {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto a
	}
	if o == 0 {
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 39416
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 122704
	ac = m.G10
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, l+122245, b)
	a = m.M
a:
	S = m.G1
	Fn8389(m, S+39398, 606, S+1881)
	a = m.M
	i = 0
b:
	m.G0 = b + 64
	return i
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if n == 0 {
		i = h
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		i = h
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		i = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	i = h
	goto b
c:
	P = m.G1
	Fn8389(m, P+39398, 608, P+1881)
	a = m.M
	h = 0
	goto i
d:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = m.G27
	if ai == aj {
		goto n
	}
	e = 0
	g = c
	H = b + 60
	I = -2147483647
o:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	J = Fn8382(m, g, H, I)
	a = m.M
	if e == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto e
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if J != 0 {
		h = J
		goto i
	}
	goto c
p:
	B = m.Env.PyErr_Occurred(m)
	a = m.M
	if B == 0 {
		goto q
	}
	af = m.G13
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_GivenExceptionMatches(m, B, ag)
	a = m.M
	if ah == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
q:
	C = Fn8392(m, r)
	a = m.M
	if C == 0 {
		goto c
	}
	c = C
	goto d
r:
	if d == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
f:
	x = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[63])))
	r = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[64])))
	ab = *(*int32)(unsafe.Add(a, uint32(r)+12))
	f = m.Env.X_PyDict_GetItem_KnownHash(m, aa, r, ab)
	a = m.M
	if f == 0 {
		goto p
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = y + 1
	c = f
	goto d
g:
	if l2 != 1 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < w {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	q = k
	goto f
h:
	V = m.G1
	W = Fn8446(m, l3, l1+l2<<2, b+56, b+52, l2, o, V+39416)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if W < 0 {
		goto r
	}
	if l2 != 0 {
		q = d
		goto f
	}
	if d != 0 {
		q = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 39416
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 122704
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, j+122245, b+32)
	a = m.M
	goto a
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < v {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = v + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	goto h
n:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
u:
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < E {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
v:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto k
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	e = t
	g = s
	H = b + 56
	I = 2
	goto o
}
func Fn8578(m *base.Module) int32 {
	a := m.M
	var B, b, o, c, f, C, D, E, F, G, H, I, J, K, p, h int32
	var L, N, O, P, Q, R, q, i, S, T, U, V, W, X, r, j int32
	var Y, Z, aa, ab, ac, ad, s, d, ae, af, ag, ah, ai, aj, ak, al int32
	var am, t, e, an, ao, ap, aq, ar, as, at, au, av, aw, u, g, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, v, w, x, l, y, n, z, A int32
	var k int32
	var aG, aH, aI, aJ, aK int64
	B = m.G0
	b = B - 80
	m.G0 = b
	o = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		k = o
		goto b
	}
	f = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D
	aG = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aG
	E = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E
	F = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	G = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H
	I = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[72])))
	J = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[73])))
	K = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[74])))
	p = Fn8590(m, b+28, b+32, I, J, K, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[75]))) = p
	if p == 0 {
		goto a
	}
	h = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N
	O = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	P = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[72])))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[78])))
	R = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[79])))
	q = Fn8590(m, b+24, b+32, P, Q, R, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[80]))) = q
	if q == 0 {
		goto a
	}
	i = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T
	U = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = U
	V = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[72])))
	W = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[83])))
	X = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[84])))
	r = Fn8590(m, b+20, b+32, V, W, X, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[85]))) = r
	if r == 0 {
		goto a
	}
	j = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[72])))
	ac = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[88])))
	ad = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[89])))
	s = Fn8590(m, b+16, b+32, ab, ac, ad, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[90]))) = s
	if s == 0 {
		goto a
	}
	d = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ag
	aH = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = aH
	ah = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai
	aI = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = aI
	aj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[97])))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[98])))
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[72])))
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am
	t = Fn8590(m, b+12, b+32, al, ak, aj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[100]))) = t
	if t == 0 {
		goto a
	}
	e = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	aJ = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aJ
	at = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[72])))
	au = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[98])))
	av = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[101])))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aw
	u = Fn8590(m, b+8, b+32, at, au, av, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[103]))) = u
	if u == 0 {
		goto a
	}
	g = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB
	aK = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aK
	aC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[72])))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[98])))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[105])))
	v = Fn8590(m, b+4, b+32, aD, aE, aF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[106]))) = v
	if v == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		k = 0
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	l = 0
	if x == l {
		A = l
		goto c
	}
	k = l
b:
	m.G0 = b + 80
	return k
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = A
	goto b
a:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		k = o
		goto b
	}
	n = -1
	z = y + n
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		k = n
		goto b
	}
	A = n
	goto c
}
func Fn8716(m *base.Module) int32 {
	a := m.M
	var n, b, f, o, g, c, p, q, r, h, e, s, i, d, t, u int32
	var j, v, w, k, l int32
	var x, y int64
	n = m.G0
	b = n - 16
	m.G0 = b
	f = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	g = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[108]))) = g
	if g == 0 {
		goto a
	}
	c = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	r = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	h = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[112]))) = h
	if h == 0 {
		goto a
	}
	e = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	x = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	i = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[115]))) = i
	if i == 0 {
		goto a
	}
	d = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	y = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	j = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[119]))) = j
	if j == 0 {
		goto a
	}
	v = m.G22
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	w = m.G1
	k = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[120]))) = k
	if k != 0 {
		l = 0
		goto b
	}
a:
	l = -1
b:
	m.G0 = b + 16
	return l
}
func Fn9035(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, b, w, T, g, x, p, y, q, z, U, V, r, A, s, B int32
	var h, W, X, Y, Z, aa, C, t, u, D, ab, E, F, v, c, d int32
	var ac, ad, ae, af, G, i, ag, j, ah, ai, aj, e, H, I, J, K int32
	var L, f, k, ak, al, am, l, N, O, n, P, Q, R, o int32
	var an int64
	_, _ = Y, am
	S = m.G0
	b = S - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	an = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
	if l3 == 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto b
	}
	if g == 0 {
		goto g
	}
	x = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto h
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 99132
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 27185
	W = m.G10
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, h+122245, b)
	a = m.M
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	R = m.G1
	Fn8890(m, R+98845, 1539, R+2197)
	a = m.M
	o = 0
f:
	m.G0 = b + 80
	return o
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	if O != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 99132
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 27185
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, k+122245, b+32)
	a = m.M
	goto b
n:
	f = c + 2
	goto a
o:
	f = c + 3
	goto a
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ah = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ai = m.G21
	aj = m.G22
	if ah == ag {
		goto p
	}
	e = ai
q:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = H + 1
r:
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		goto i
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < K {
		o = e
		goto f
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = L
	if L != 0 {
		o = e
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	o = e
	goto f
j:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto s
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
t:
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	if ab == 0 {
		f = t
		goto a
	}
	E = t + 1
	F = D + -1
	if F != 0 {
		t = E
		u = u + 4
		D = F
		goto t
	}
	v = E
s:
	if uint32(l2+1) < 3 {
		goto d
	}
	c = v
	d = b + 72 + v<<2
u:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if ac == 0 {
		f = c
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ad != 0 {
		goto v
	}
	f = c + 1
	goto a
k:
	Z = m.G1
	aa = Fn8994(m, l3, x, b+56, b+72, l2, g, Z+99132)
	a = m.M
	if aa < 0 {
		goto b
	}
	goto j
g:
	if l2 != 2 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto d
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	U = m.G1
	V = Fn8994(m, l3, x, b+56, b+72, l2, g, U+99132)
	a = m.M
	if V < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto h
v:
	ae = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ae == 0 {
		goto n
	}
	af = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if af == 0 {
		goto o
	}
	G = c + 4
	if G != 2 {
		c = G
		d = d + 16
		goto u
	}
	goto d
p:
	e = aj
	goto q
}
func Fn9690(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Z, e, d, aa, ab, ac, ad, ae, g, v, af, ag, ah, w, x, o int32
	var y, ai, b, h, aj, ak, p, z, k, A, B, c, C, al, am, D int32
	var q, E, F, G, an, ao, ap, aq, ar, as, at, au, i, f, H, av int32
	var I, aw, ax, r, ay, az, J, aA, K, aB, aC, aD, aE, s, L, N int32
	var l, O, P, Q, R, S, T, U, j, V, W, t, aF, X, n, u int32
	var Y float64
	_ = ah
	Z = m.G0
	e = Z - 16
	m.G0 = e
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aa {
	case 0:
		goto m
	case 1:
		goto n
	default:
		u = 0
	}
h:
	m.G0 = e + 16
	return u
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9528(m, l0)
	a = m.M
	u = n
	goto h
a:
	t = 0
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aF == t {
		n = t
		goto b
	}
	X = m.G1
	Fn9665(m)
	a = m.M
	Fn9512(m, X+35496, 242, X+2533)
	a = m.M
	n = t
	goto b
d:
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
e:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aj <= h {
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = *(*int32)(unsafe.Add(a, uint32(ak+h<<2)))
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < z {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = z + 1
p:
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	if k == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < A {
		goto f
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = B
	if B != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = m.G24
	am = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[123])))
	if C != al {
		goto q
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q&1 == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		f = c
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 1
	f = c
i:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	H = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = av
	I = e + 8
	aw = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[125])))
	ax = m.G24
	r = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if aw != r {
		goto s
	}
	J = 24
t:
	aA = m.G24
	K = *(*int32)(unsafe.Add(a, uint32(aA+J)))
	if K == 0 {
		goto j
	}
	aB = m.G24
	aC = m.T0[K].(func(*base.Module, int32, int32, int32, int32) int32)(m, aB, I, -2147483646, 0)
	a = m.M
	s = aC
u:
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		goto k
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if s == 0 {
		j = b
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto g
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	u = s
	goto h
n:
	o = *(*int32)(unsafe.Add(a, uint32(d)+16))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = y
	if l2 == y {
		goto v
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b = o
	h = ai
	goto e
m:
	ab = m.G5
	if l2 == ab {
		goto w
	}
	if l2 == 0 {
		goto a
	}
	ac = m.G1
	ad = m.G10
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+36199)
	a = m.M
	goto a
w:
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if g == 0 {
		v = m.G1
		*(*int32)(unsafe.Add(a, uint32(e))) = v + 115234
		af = m.G41
		ag = *(*int32)(unsafe.Add(a, uint32(af)))
		ah = m.Env.PyErr_Format(m, ag, v+8717, e)
		a = m.M
		goto a
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x {
		b = g
		h = w
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = x + 1
	b = g
	h = w
	goto e
v:
	if o == 0 {
		goto a
	}
	j = o
	goto d
o:
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	if R != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
l:
	S = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		n = S
		goto b
	}
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(U))) = T + 1
	n = U
	goto b
c:
	if i == 0 {
		j = b
		goto d
	}
	f = i
	goto i
q:
	as = m.G25
	if C != as {
		goto x
	}
	Y = *(*float64)(unsafe.Add(a, uint32(c)+8))
	at = m.Env.PyFloat_FromDouble(m, base.F64_add(Y, Y))
	a = m.M
	i = at
	goto c
r:
	if q&-8 != 8 {
		goto y
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q&2 != 0 {
		goto z
	}
	G = F
A:
	an = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(G)<<1)
	a = m.M
	i = an
	goto c
y:
	ao = m.G24
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+48))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	ar = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, c, D)
	a = m.M
	i = ar
	goto c
z:
	G = 0 - F
	goto A
x:
	au = m.Env.PyNumber_Multiply(m, c, D)
	a = m.M
	i = au
	goto c
j:
	aD = m.G24
	aE = m.Env.PyObject_VectorcallDict(m, aD, I, int32(-2147483646), int32(0))
	a = m.M
	s = aE
	goto u
s:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(r)+85)))
	if ay&8 == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)+28))
	J = az
	goto t
}
func Fn10408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, b, y, U, i, z, p, A, q, B, r, V, W, s, C, t int32
	var D, j, X, Y, Z, u, aa, ab, E, v, w, F, ac, G, H, x int32
	var c, d, ad, ae, af, ag, I, e, f, k, J, K, L, N, g, l int32
	var ah, ai, aj, n, O, P, o, Q, R, S, h int32
	var ak int64
	_, _ = Z, aj
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	ak = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	if l3 == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto c
	}
	if i == 0 {
		goto h
	}
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 102021
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 27185
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, j+122245, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Q {
		goto f
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	if R != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	S = m.G1
	Fn10279(m, S+101542, 166, S+1946)
	a = m.M
	h = 0
e:
	m.G0 = b + 80
	return h
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 102021
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27185
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, l+122245, b+32)
	a = m.M
	goto c
n:
	g = c + 2
	goto a
o:
	g = c + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	k = Fn10409(m, e, f)
	a = m.M
	if e == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if f == 0 {
		h = k
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		h = k
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		h = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = k
	goto e
j:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto p
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
q:
	ac = *(*int32)(unsafe.Add(a, uint32(w)))
	if ac == 0 {
		g = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto q
	}
	x = G
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = x
	d = b + 72 + x<<2
r:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad == 0 {
		g = c
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ae != 0 {
		goto s
	}
	g = c + 1
	goto a
k:
	u = 0
	aa = m.G1
	ab = Fn10384(m, l3, z, b+56, u, b+72, l2, i, aa+102021, u)
	a = m.M
	if ab < u {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = 0
	V = m.G1
	W = Fn10384(m, l3, z, b+56, r, b+72, l2, i, V+102021, r)
	a = m.M
	if W < r {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
s:
	af = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if af == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ag == 0 {
		goto o
	}
	I = c + 4
	if I != 2 {
		c = I
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn10430(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, b, y, U, i, z, p, A, q, B, r, V, W, s, C, t int32
	var D, j, X, Y, Z, u, aa, ab, E, v, w, F, ac, G, H, x int32
	var c, d, ad, ae, af, ag, I, e, f, k, J, K, L, N, g, l int32
	var ah, ai, aj, n, O, P, o, Q, R, S, h int32
	var ak int64
	_, _ = Z, aj
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	ak = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	if l3 == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto c
	}
	if i == 0 {
		goto h
	}
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 102021
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 27185
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, j+122245, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Q {
		goto f
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	if R != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	S = m.G1
	Fn10279(m, S+101647, 281, S+1946)
	a = m.M
	h = 0
e:
	m.G0 = b + 80
	return h
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 102021
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27185
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, l+122245, b+32)
	a = m.M
	goto c
n:
	g = c + 2
	goto a
o:
	g = c + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	k = Fn10431(m, e, f)
	a = m.M
	if e == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if f == 0 {
		h = k
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		h = k
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		h = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = k
	goto e
j:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto p
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
q:
	ac = *(*int32)(unsafe.Add(a, uint32(w)))
	if ac == 0 {
		g = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto q
	}
	x = G
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = x
	d = b + 72 + x<<2
r:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad == 0 {
		g = c
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ae != 0 {
		goto s
	}
	g = c + 1
	goto a
k:
	u = 0
	aa = m.G1
	ab = Fn10384(m, l3, z, b+56, u, b+72, l2, i, aa+102021, u)
	a = m.M
	if ab < u {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = 0
	V = m.G1
	W = Fn10384(m, l3, z, b+56, r, b+72, l2, i, V+102021, r)
	a = m.M
	if W < r {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
s:
	af = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if af == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ag == 0 {
		goto o
	}
	I = c + 4
	if I != 2 {
		c = I
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn10709(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, X, b, Y, w, x, D, y, Z, aa, d, o, ab, ac, ad, p int32
	var E, c, F, ae, z, af, f, G, q, ag, ah, ai, H, I, J, aj int32
	var ak, al, K, e, am, L, an, N, ao, ap, g, A, O, aq, P, ar int32
	var Q, as, at, r, h, s, R, t, i, j, k, l, S, B, T, u int32
	var v, U, V, W, n int32
	var au int64
	_, _ = ad, ai
	C = 0
	X = m.G0
	b = X - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	Y = m.G1
	au = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	if l3 == C {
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
		goto j
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 104061
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 122704
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, q+122245, b)
	a = m.M
a:
	W = m.G1
	Fn10618(m, W+103884, 129, W+1549)
	a = m.M
	n = 0
c:
	m.G0 = b + 80
	return n
h:
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < U {
		n = u
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = V
	if V != 0 {
		n = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	n = u
	goto c
b:
	Fn10600(m, j)
	a = m.M
	Fn10600(m, i)
	a = m.M
	Fn10600(m, k)
	a = m.M
	Fn10600(m, l)
	a = m.M
	S = m.G1
	Fn10618(m, S+103884, 130, S+1549)
	a = m.M
	B = 0
	T = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if T == B {
		n = B
		goto c
	}
	u = B
	v = T
	goto h
i:
	t = 0
	i = t
	j = t
	k = t
	l = t
	goto b
d:
	am = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[131])))
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(an)+72))
	if N == 0 {
		goto l
	}
	ao = m.T0[N].(func(*base.Module, int32, int32) int32)(m, c, L)
	a = m.M
	g = ao
m:
	A = 0
	if g != 0 {
		goto n
	}
	O = 0
	i = O
	j = e
	k = O
	l = A
	goto b
o:
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto p
	}
	aj = m.G13
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_GivenExceptionMatches(m, J, ak)
	a = m.M
	if al == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
p:
	K = Fn10621(m, z)
	a = m.M
	if K == 0 {
		goto i
	}
	e = K
	goto d
q:
	if d == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
e:
	F = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[129])))
	z = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[130])))
	af = *(*int32)(unsafe.Add(a, uint32(z)+12))
	f = m.Env.X_PyDict_GetItem_KnownHash(m, ae, z, af)
	a = m.M
	if f == 0 {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		e = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = G + 1
	e = f
	goto d
f:
	if l2 != 1 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < E {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = E + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	c = p
	goto e
g:
	y = 0
	Z = m.G1
	aa = Fn10701(m, l3, l1+l2<<2, b+64, y, b+76, l2, w, Z+104061, y)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aa < y {
		goto q
	}
	if l2 != 0 {
		c = d
		goto e
	}
	if d != 0 {
		c = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 104061
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 122704
	ab = m.G10
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, o+122245, b+32)
	a = m.M
	goto a
j:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < D {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = D + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto g
l:
	ap = m.Env.PyObject_GetAttr(m, c, L)
	a = m.M
	g = ap
	goto m
n:
	aq = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[132])))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if Q == 0 {
		goto t
	}
	as = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, c, P)
	a = m.M
	r = as
u:
	if r != 0 {
		goto v
	}
	i = g
	j = e
	k = 0
	l = A
	goto b
t:
	at = m.Env.PyObject_GetAttr(m, c, P)
	a = m.M
	r = at
	goto u
v:
	h = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if h == 0 {
		i = g
		j = e
		k = r
		l = A
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = g
	s = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if s == 0 {
		R = 0
		i = R
		j = e
		k = R
		l = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = e
	u = s
	v = c
	goto h
}
func Fn10766(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, n, e, f, o, p, g, b, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, d, h, i, j, k, l int32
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
	b = m.Env.X_PyDict_NewPresized(m, int32(24))
	a = m.M
	if b == 0 {
		goto a
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[133])))
	s = m.G5
	t = m.Env.PyDict_SetItem(m, b, r, s)
	a = m.M
	if t < 0 {
		goto a
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[134])))
	w = m.G5
	x = m.Env.PyDict_SetItem(m, b, v, w)
	a = m.M
	if x < 0 {
		goto a
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[135])))
	A = m.G5
	B = m.Env.PyDict_SetItem(m, b, z, A)
	a = m.M
	if B < 0 {
		goto a
	}
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[136])))
	E = m.G5
	F = m.Env.PyDict_SetItem(m, b, D, E)
	a = m.M
	if F < 0 {
		goto a
	}
	G = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[137])))
	I = m.G5
	J = m.Env.PyDict_SetItem(m, b, H, I)
	a = m.M
	if J < 0 {
		goto a
	}
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[138])))
	N = m.G5
	O = m.Env.PyDict_SetItem(m, b, L, N)
	a = m.M
	if O < 0 {
		goto a
	}
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[139])))
	R = m.G5
	S = m.Env.PyDict_SetItem(m, b, Q, R)
	a = m.M
	if S < 0 {
		goto a
	}
	T = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[140])))
	V = m.G5
	W = m.Env.PyDict_SetItem(m, b, U, V)
	a = m.M
	if W < 0 {
		goto a
	}
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[141])))
	Z = m.G5
	aa = m.Env.PyDict_SetItem(m, b, Y, Z)
	a = m.M
	if aa < 0 {
		goto a
	}
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[142])))
	ad = m.G5
	ae = m.Env.PyDict_SetItem(m, b, ac, ad)
	a = m.M
	if ae < 0 {
		goto a
	}
	af = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[143])))
	ah = m.G5
	ai = m.Env.PyDict_SetItem(m, b, ag, ah)
	a = m.M
	if ai < 0 {
		goto a
	}
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[144])))
	al = m.G5
	am = m.Env.PyDict_SetItem(m, b, ak, al)
	a = m.M
	if am < 0 {
		goto a
	}
	an = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[145])))
	ap = m.G5
	aq = m.Env.PyDict_SetItem(m, b, ao, ap)
	a = m.M
	if aq < 0 {
		goto a
	}
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[146])))
	at = m.G5
	au = m.Env.PyDict_SetItem(m, b, as, at)
	a = m.M
	if au < 0 {
		goto a
	}
	av = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[147])))
	ax = m.G5
	ay = m.Env.PyDict_SetItem(m, b, aw, ax)
	a = m.M
	if ay < 0 {
		goto a
	}
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[148])))
	aB = m.G5
	aC = m.Env.PyDict_SetItem(m, b, aA, aB)
	a = m.M
	if aC < 0 {
		goto a
	}
	aD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[149])))
	aF = m.G5
	aG = m.Env.PyDict_SetItem(m, b, aE, aF)
	a = m.M
	if aG < 0 {
		goto a
	}
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[150])))
	aJ = m.G5
	aK = m.Env.PyDict_SetItem(m, b, aI, aJ)
	a = m.M
	if aK < 0 {
		goto a
	}
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[151])))
	aN = m.G5
	aO = m.Env.PyDict_SetItem(m, b, aM, aN)
	a = m.M
	if aO < 0 {
		goto a
	}
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[152])))
	aR = m.G5
	aS = m.Env.PyDict_SetItem(m, b, aQ, aR)
	a = m.M
	if aS < 0 {
		goto a
	}
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[153])))
	aV = m.G22
	aW = m.Env.PyDict_SetItem(m, b, aU, aV)
	a = m.M
	if aW < 0 {
		goto a
	}
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[154])))
	aZ = m.G5
	a0 = m.Env.PyDict_SetItem(m, b, aY, aZ)
	a = m.M
	if a0 < 0 {
		goto a
	}
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[155])))
	a3 = m.G5
	a4 = m.Env.PyDict_SetItem(m, b, a2, a3)
	a = m.M
	if a4 < 0 {
		goto a
	}
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[156])))
	a7 = m.G22
	a8 = m.Env.PyDict_SetItem(m, b, a6, a7)
	a = m.M
	if a8 < 0 {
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
	Fn10771(m, l+93194, 221, l+2309)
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
func Fn10897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, b, y, S, i, z, p, A, q, B, r, T, U, s, C, t int32
	var D, j, V, W, X, u, Y, Z, E, v, w, F, aa, G, H, x int32
	var d, e, ab, ac, ad, ae, I, c, f, k, J, K, g, l, af, ag int32
	var ah, n, L, N, o, O, P, Q, h int32
	var ai int64
	_, _ = X, ah
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ai = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	if l3 == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto c
	}
	if i == 0 {
		goto h
	}
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 85054
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 27185
	V = m.G10
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, j+122245, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	Q = m.G1
	Fn10771(m, Q+85021, 79, Q+2309)
	a = m.M
	h = 0
e:
	m.G0 = b + 80
	return h
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 85054
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27185
	af = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, l+122245, b+32)
	a = m.M
	goto c
n:
	g = d + 2
	goto a
o:
	g = d + 3
	goto a
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f + 1
	if f == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if k == 0 {
		h = c
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < J {
		h = c
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	if K != 0 {
		h = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	h = c
	goto e
j:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto p
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
q:
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	if aa == 0 {
		g = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto q
	}
	x = G
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	d = x
	e = b + 72 + x<<2
r:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if ab == 0 {
		g = d
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ac != 0 {
		goto s
	}
	g = d + 1
	goto a
k:
	u = 0
	Y = m.G1
	Z = Fn10889(m, l3, z, b+56, u, b+72, l2, i, Y+85054, u)
	a = m.M
	if Z < u {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = 0
	T = m.G1
	U = Fn10889(m, l3, z, b+56, r, b+72, l2, i, T+85054, r)
	a = m.M
	if U < r {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
s:
	ad = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ad == 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ae == 0 {
		goto o
	}
	I = d + 4
	if I != 2 {
		d = I
		e = e + 16
		goto r
	}
	goto b
	goto b
}
func Fn11002(m *base.Module) int32 {
	a := m.M
	var F, b, q, c, g, G, H, I, J, K, r, h, L, N, O, P int32
	var Q, s, i, R, S, T, U, V, t, j, W, X, Y, Z, aa, u int32
	var k, ab, ac, ad, ae, af, v, l, ag, ah, ai, aj, ak, w, d, al int32
	var am, an, ao, ap, aq, ar, as, at, au, x, e, av, aw, ax, ay, az int32
	var aA, aB, aC, y, f, aD, aE, aF, aG, aH, aI, aJ, aK, z, A, B int32
	var o, C, p, D, E, n int32
	F = m.G0
	b = F - 80
	m.G0 = b
	q = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		n = q
		goto b
	}
	g = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G
	H = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H
	I = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[161])))
	J = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[162])))
	K = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[163])))
	r = Fn11009(m, b+44, b+48, I, J, K, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[164]))) = r
	if r == 0 {
		goto a
	}
	h = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = L
	N = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = N
	O = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[161])))
	P = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[167])))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[168])))
	s = Fn11009(m, b+40, b+48, O, P, Q, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[169]))) = s
	if s == 0 {
		goto a
	}
	i = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S
	T = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[161])))
	U = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[171])))
	V = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[172])))
	t = Fn11009(m, b+36, b+48, T, U, V, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[173]))) = t
	if t == 0 {
		goto a
	}
	j = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = W
	X = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[161])))
	Z = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[171])))
	aa = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[176])))
	u = Fn11009(m, b+32, b+48, Y, Z, aa, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[177]))) = u
	if u == 0 {
		goto a
	}
	k = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[161])))
	ae = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[171])))
	af = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[179])))
	v = Fn11009(m, b+28, b+48, ad, ae, af, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[180]))) = v
	if v == 0 {
		goto a
	}
	l = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[161])))
	aj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[171])))
	ak = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[182])))
	w = Fn11009(m, b+24, b+48, ai, aj, ak, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[183]))) = w
	if w == 0 {
		goto a
	}
	d = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = am
	an = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[161])))
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[191])))
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[192])))
	x = Fn11009(m, b+20, b+48, as, at, au, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[193]))) = x
	if x == 0 {
		goto a
	}
	e = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[161])))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[196])))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[197])))
	y = Fn11009(m, b+16, b+48, aA, aB, aC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[198]))) = y
	if y == 0 {
		goto a
	}
	f = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[161])))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[203])))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[204])))
	z = Fn11009(m, b+12, b+48, aI, aJ, aK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[205]))) = z
	if z == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		n = 0
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	o = 0
	if B == o {
		E = o
		goto c
	}
	n = o
b:
	m.G0 = b + 80
	return n
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = E
	goto b
a:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		n = q
		goto b
	}
	p = -1
	D = C + p
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		n = p
		goto b
	}
	E = p
	goto c
}
